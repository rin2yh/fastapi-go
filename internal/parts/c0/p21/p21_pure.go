//go:build !arm64 && !amd64

package p21

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p20"
	"unsafe"
)

func Fn2165(m *base.Module, l0 int32) int32 {
	a := m.M
	var oo, b, op, eV, oq, or, os, eW, eX, cY, du, eY, eZ, e0, e1, e2 int32
	var e3, dv, ot, ou, ov, ow, dw, e4, dx, e5, ox, e6, dy, oy, e7, oz int32
	var e8, e9, fa, fb, fc, fd, fe, dz, am, cf, ff, fg, dA, oA, oB, b0 int32
	var cZ, bx, oC, oD, fh, fi, oE, fj, fk, dB, cg, oF, oG, dC, c0, dD int32
	var dE, c1, c2, dF, c3, dG, dH, oH, oI, fl, fm, c4, oJ, c5, fn, fo int32
	var oK, fp, fq, oL, b1, fr, oM, fs, oN, ft, oO, fu, oP, fv, oQ, fw int32
	var fx, fy, dI, dJ, dK, oR, oS, oT, fz, oU, fA, oV, fB, oW, fC, ch int32
	var fD, fE, fF, fG, oX, oY, dL, oZ, o0, o1, fH, fI, fJ, o2, o3, o4 int32
	var o5, dM, o6, o7, o8, o9, dN, pa, pb, fK, pc, pd, pe, pf, pg, ph int32
	var b2, pi, pj, pk, fL, b3, dO, fM, pl, pm, pn, fN, fO, fP, fQ, po int32
	var pp, by, fR, pq, fS, b4, fT, fU, pr, ps, pt, fV, fW, fX, fY, fZ int32
	var pu, pv, bz, f0, pw, f1, b5, f2, px, py, pz, f3, f4, f5, f6, f7 int32
	var pA, pB, bA, f8, pC, f9, b6, ga, pD, pE, pF, gb, gc, gd, ge, pG int32
	var pH, bl, pI, gf, pJ, gg, pK, pL, bB, gh, gi, c6, pM, pN, pO, gj int32
	var gk, gl, gm, pP, pQ, bC, pR, gn, b7, gp, pS, pT, pU, gq, gr, gs int32
	var gt, pV, pW, N, gu, an, gv, gw, aH, c7, dP, gx, pX, pY, a2, gy int32
	var pZ, p0, gz, gA, p1, p2, bD, p3, gB, gC, p4, p5, p6, gD, gE, gF int32
	var gG, gH, gI, gJ, gK, p7, p8, O, gL, ao, gM, gN, aI, gO, c8, dQ int32
	var gP, p9, qa, a3, gQ, qb, qc, gR, gS, qd, qe, bE, qf, gT, gU, qg int32
	var qh, qi, gV, gW, gX, gY, gZ, g0, g1, g2, qj, qk, B, g3, y, g4 int32
	var g5, g6, ac, ci, dR, g7, ql, qm, x, g8, qn, qo, g9, ha, c9, aA int32
	var bm, hb, hc, qp, qq, qr, cj, qs, qt, qu, qv, aJ, qw, qx, ck, qy int32
	var qz, qA, hd, qB, qC, he, hf, hg, hh, a4, hi, dS, hj, qD, qE, qF int32
	var cl, qG, qH, qI, qJ, aK, qK, qL, cm, qM, qN, qO, hk, qP, qQ, hl int32
	var hm, hn, ho, qR, qS, bn, qT, hp, hq, hr, hs, qU, qV, qW, ht, hu int32
	var hv, hw, hx, hy, hz, hA, qX, qY, P, hB, C, hC, hD, ak, cn, dT int32
	var hE, qZ, q0, Q, hF, q1, q2, hG, hH, dU, aL, hI, bo, hJ, hK, q3 int32
	var q4, q5, co, q6, q7, q8, q9, aM, ra, rb, cp, rc, rd, re, hL, rf int32
	var rg, hM, hN, hO, hP, rh, ri, bp, rj, hQ, hR, hS, hT, rk, rl, rm int32
	var hU, hV, hW, hX, hY, hZ, h0, h1, rn, ro, R, h2, ap, h3, h4, aN int32
	var h5, da, dV, h6, rp, rq, a5, h7, rr, rs, h8, h9, rt, ru, bF, rv int32
	var ia, ib, rw, rx, ry, ic, id, ie, ig, ih, ii, ij, ik, rz, rA, D int32
	var il, im, aq, in, io, aO, db, dW, ip, rB, rC, a6, iq, ir, is, it int32
	var iu, iv, iw, rD, rE, ix, iy, rF, rG, bG, rH, iz, iA, rI, rJ, rK int32
	var iB, iC, iD, iE, iF, iG, iH, iI, aB, dX, iJ, rL, rM, rN, iK, rO int32
	var rP, rQ, cq, rR, rS, rT, rU, bq, rV, cr, cs, iL, rW, rX, rY, iM int32
	var iN, iO, rZ, r0, S, iP, dc, z, iQ, iR, ad, dY, iS, r1, r2, E int32
	var iT, r3, r4, iU, iV, iW, aC, ct, aD, iX, iY, r5, r6, r7, dZ, iZ int32
	var r8, r9, sa, cu, sb, sc, sd, se, aP, sf, sg, cv, sh, si, sj, i0 int32
	var sk, sl, i1, i2, i3, i4, sm, sn, br, so, i5, i6, i7, sp, sq, sr int32
	var i8, i9, ja, jb, jc, jd, je, jf, ss, st, F, jg, dd, ar, jh, ji int32
	var jj, aQ, jk, d0, jl, su, sv, a7, sw, sx, jm, jn, sy, sz, bH, sA int32
	var jo, sB, sC, sD, jp, jq, jr, js, jt, ju, jv, jw, sE, sF, G, jx int32
	var A, jy, jz, jA, ae, d1, jB, sG, sH, H, sI, sJ, jC, jD, aE, a8 int32
	var jE, jF, sK, sL, sM, cw, sN, sO, sP, sQ, aR, sR, sS, cx, sT, sU int32
	var sV, jG, sW, sX, jH, jI, jJ, sY, sZ, bs, s0, jK, jL, jM, jN, s1 int32
	var s2, s3, jO, jP, jQ, jR, jS, jT, jU, jV, s4, s5, T, jW, as, jX int32
	var jY, jZ, j0, aS, d2, j1, s6, s7, a9, j2, s8, s9, j3, j4, j5, ta int32
	var tb, bI, tc, j6, j7, td, te, tf, j8, j9, ka, kb, kc, kd, ke, kf int32
	var tg, th, U, kg, at, kh, ki, cy, kj, aT, kk, d3, kl, ti, tj, ba int32
	var km, tk, tl, kn, ko, tm, tn, bJ, kp, to, kq, kr, tp, tq, tr, ks int32
	var kt, ku, kv, kw, kx, ky, kz, ts, tt, V, kA, de, au, kB, kC, kD int32
	var aU, kE, d4, kF, tu, tv, bb, kG, tw, tx, kH, kI, ty, tz, bK, tA int32
	var kJ, kK, tB, tC, tD, kL, kM, kN, kO, kP, kQ, kR, kS, tE, tF, W int32
	var kT, I, kU, kV, kW, kX, al, d5, kY, tG, tH, X, kZ, tI, tJ, k0 int32
	var k1, k2, d6, aV, bt, k3, tK, tL, tM, cz, tN, tO, tP, tQ, aW, tR int32
	var tS, cA, tT, tU, tV, k4, tW, tX, k5, k6, k7, k8, tY, tZ, bu, t0 int32
	var k9, la, lb, lc, t1, t2, t3, ld, le, lf, lg, lh, li, lj, lk, t4 int32
	var t5, Y, ll, aF, lm, ln, lo, d7, bv, d8, lp, t6, t7, bL, lq, t8 int32
	var t9, lr, ls, lt, ua, ub, bM, lu, uc, lv, lw, ud, ue, uf, d9, ea int32
	var eb, lx, ly, lz, lA, lB, lC, lD, lE, ug, uh, b8, lF, lG, J, lH int32
	var lI, lJ, av, lK, lL, cB, lM, aX, ec, lN, ui, uj, bc, lO, uk, ul int32
	var lP, lQ, um, un, bN, uo, lR, lS, up, uq, ur, lT, lU, lV, lW, lX int32
	var lY, lZ, l1, us, ut, K, l2, df, aw, l3, l4, l5, ed, aY, ee, l6 int32
	var uu, uv, bd, l7, uw, ux, l8, l9, uy, uz, bO, uA, ma, mb, uB, uC int32
	var uD, mc, md, me, mf, mg, mh, mi, mj, uE, uF, L, mk, ax, ml, mm int32
	var aZ, mn, ef, mo, uG, uH, be, mp, uI, uJ, mq, mr, ms, uK, uL, bP int32
	var uM, mt, mu, uN, uO, uP, mv, mw, mx, my, mz, mA, mB, mC, uQ, uR int32
	var b9, Z, mD, mE, mF, ay, mG, mH, cC, eg, a0, eh, mI, uS, uT, bf int32
	var mJ, uU, uV, mK, mL, uW, uX, bQ, uY, mM, mN, uZ, u0, u1, mO, mP int32
	var mQ, mR, mS, mT, mU, mV, u2, u3, aa, mW, dg, az, mX, mY, ei, a1 int32
	var ej, mZ, u4, u5, bg, m0, m1, u6, u7, m2, m3, u8, u9, bR, va, m4 int32
	var m5, vb, vc, vd, m6, m7, m8, m9, na, nb, nc, nd, ve, vf, ab, ne int32
	var aG, nf, ng, nh, ek, bw, el, ni, vg, vh, bS, nj, vi, vj, nk, nl int32
	var nm, vk, vl, bT, nn, vm, no, np, vn, vo, vp, em, en, eo, nq, nr int32
	var ns, nt, nu, nv, nw, nx, ca, ny, nz, vq, vr, vs, nA, nB, ep, eq int32
	var er, es, et, nC, nD, nE, nF, nG, bh, bi, bj, bk, nH, nI, eu, ev int32
	var ew, dh, ex, cD, cE, cF, cG, nJ, nK, ey, nL, nM, ez, nN, nO, eA int32
	var nP, nQ, nR, nS, eB, eC, eD, eE, eF, nT, di, dj, dk, dl, dm, nU int32
	var dn, do, eG, eH, eI, eJ, nV, eK, nW, dp, dq, dr, ds, cb, cc, cd int32
	var ce, nX, eL, nY, eM, eN, eO, af, ag, ah, ai, aj, nZ, e, f, g int32
	var h, i, j, k, n0, n1, l, n, o, p, q, r, n2, n3, cH, cI int32
	var cJ, cK, cL, s, t, u, v, w, n4, n5, cM, cN, cO, cP, bU, bV int32
	var bW, bX, n6, n7, cQ, cR, cS, cT, cU, cV, n8, n9, cW, cX, bY, bZ int32
	var oa, ob, oc, eP, eQ, od, oe, vt, vu, vv, eR, eS, of, og, oh, oi int32
	var c, d, vw, oj, vx, vy, eT, ok, dt, vz, ol, om, vA, vB, vC, vD int32
	var vE, vF, on, eU int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ox, p3, qf, qw, qx, qK, qL, qT, ra, rb, rj, rv, rH, rV, sf, sg
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = so, sA, sR, sS, s0, tc, to, tA, tR, tS, t0, uc, uo, uA, uM, uY
	_, _ = va, vm
	oo = m.G0
	b = oo - 256
	m.G0 = b
	op = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[0])))
	if eV == 0 {
		goto cA
	}
	if eV != l0 {
		goto cB
	}
	eU = 0
G:
	m.G0 = b + 256
	return eU
cA:
	eW = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eW {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = eW + 1
cC:
	eX = m.G1
	*(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[0]))) = l0
	cY = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[1]))) = cY
	du = 0
	if cY != 0 {
		goto cD
	}
	c = du
	d = 1
a:
	vw = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[0])))
	if oj == 0 {
		goto cE
	}
	vx = m.G1
	vy = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[1])))
	if c^1|base.B2i32(vy == 0) != 0 {
		dt = oj
		goto cF
	}
	eT = m.G1
	Fn2182(m, eT+24044, d, eT+1220)
	a = m.M
	ok = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[0])))
	if ok == 0 {
		goto g
	}
	dt = ok
cF:
	vz = m.G1
	*(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[0]))) = 0
	ol = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < ol {
		goto g
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = om
	if om != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
g:
	vE = m.G1
	vF = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[0])))
	if vF != 0 {
		goto cG
	}
	on = -1
cH:
	eU = on
	goto G
cB:
	oq = m.G1
	or = m.G6
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	m.Env.PyErr_SetString(m, os, oq+118164)
	a = m.M
	eU = -1
	goto G
cD:
	eY = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < eY {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = eY + 1
cI:
	eZ = m.G1
	e0 = m.Env.PyImport_AddModuleRef(m, eZ+24444)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[2]))) = e0
	if e0 == 0 {
		c = du
		d = 1
		goto a
	}
	e1 = m.G1
	e2 = m.Env.PyImport_AddModuleRef(m, e1+78359)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[3]))) = e2
	if e2 == 0 {
		c = du
		d = 1
		goto a
	}
	e3 = 0
	dv = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[0])))
	ou = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[2])))
	ov = m.Env.PyObject_SetAttrString(m, ot, dv+104043, ou)
	a = m.M
	if !(e3 <= ov) {
		c = e3
		d = 1
		goto a
	}
	ow = m.G7
	dw = *(*int32)(unsafe.Add(a, uint32(ow)))
	if dw&-65536 == 51314688 {
		goto cJ
	}
	e4 = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(dw) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(dw)>>(uint(e4)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	dx = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dx + 24049
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dx + 60639
	e5 = b + 48
	ox = m.Env.PyOS_snprintf(m, e5, int32(200), dx+90976, b+e4)
	a = m.M
	e6 = 1
	dy = 0
	oy = m.Env.PyErr_WarnEx(m, dy, e5, e6)
	a = m.M
	if oy < dy {
		c = dy
		d = e6
		goto a
	}
cJ:
	e7 = 0
	oz = m.G1
	e8 = m.Env.PyTuple_New(m, e7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[4]))) = e8
	if e8 == 0 {
		c = e7
		d = 1
		goto a
	}
	e9 = 0
	fa = m.G1
	fb = m.Env.PyBytes_FromStringAndSize(m, fa+122975, e9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[5]))) = fb
	if fb == 0 {
		c = e9
		d = 1
		goto a
	}
	fc = 0
	fd = m.G1
	fe = m.Env.PyUnicode_FromStringAndSize(m, fd+122975, fc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[6]))) = fe
	if fe == 0 {
		c = fc
		d = 1
		goto a
	}
	dz = 0
	am = m.Env.PyBytes_FromStringAndSize(m, dz, int32(4384))
	a = m.M
	if am == dz {
		c = dz
		d = 1
		goto a
	}
	cf = am + 16
	ff = 0
	fg = ff
	dA = ff
cK:
	oA = m.G1
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(oA+286480+dA))))
	b0 = fg
	cZ = oB | 65280
	bx = dA + 1
cL:
	if cZ&1 == 0 {
		goto cM
	}
	oC = m.G1
	oD = int32(*(*uint8)(unsafe.Add(a, uint32(oC+286480+bx))))
	*(*uint8)(unsafe.Add(a, uint32(cf+b0))) = uint8(oD)
	fh = 1
	c1 = b0 + fh
	c2 = bx + fh
cN:
	if 4384 <= uint32(c1) {
		goto cO
	}
	if cZ&512 == 0 {
		fg = c1
		dA = c2
		goto cK
	}
	b0 = c1
	cZ = int32(uint32(cZ) >> 1)
	bx = c2
	goto cL
cO:
	if c2 != 2283 {
		goto cP
	}
	dF = 0
	c3 = dF
	dG = dF
	dH = dF
cQ:
	oH = m.G1
	oI = int32(*(*uint16)(unsafe.Add(a, uint32(oH+286000+c3))))
	fl = oI & 511
	fm = 0
	c4 = m.Env.PyUnicode_DecodeUTF8(m, cf+dG, fl, fm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c4
	if c4 == fm {
		c5 = c4
		goto H
	}
	if uint32(dH) < 37 {
		c5 = c4
		goto H
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	oJ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	c5 = oJ
H:
	if c5 != 0 {
		goto cR
	}
	fn = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fn {
		goto I
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fo
	if fo != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
I:
	c = 0
	d = 1
	goto a
cM:
	fi = bx + 2
	oE = m.G1
	fj = oE + 286480 + bx
	fk = int32(*(*int8)(unsafe.Add(a, uint32(fj))))
	dB = fk & 255
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(fj+1))))
	if fk <= -1 {
		goto cS
	}
	dC = fi
	c0 = cg
	dD = dB
J:
	dE = c0 + 3
	if dE == 0 {
		goto cT
	}
	base.MemoryCopy(m, cf+b0, cf+(b0-(dD+c0))+-3, dE)
cT:
	c1 = dE + b0
	c2 = dC
	goto cN
cS:
	if !(base.I32_extend8_s(cg) < 0) {
		dC = fi
		c0 = cg & 31
		dD = cg<<2&384 + dB
		goto J
	}
	oF = m.G1
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(oF+286480+bx+2))))
	dC = bx + 3
	c0 = oG
	dD = cg<<7&16256 + dB
	goto J
K:
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	c = oh
	d = oi
	goto a
cP:
	vt = m.G1
	vu = m.G6
	vv = *(*int32)(unsafe.Add(a, uint32(vu)))
	m.Env.PyErr_SetString(m, vv, vt+89267)
	a = m.M
	eR = 0
	eS = 1
	of = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < of {
		c = eR
		d = eS
		goto a
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = og
	if og != 0 {
		c = eR
		d = eS
		goto a
	}
	oh = eR
	oi = eS
	goto K
cU:
	oL = m.G1
	b1 = cf + fp
	fr = m.Env.PyBytes_FromStringAndSize(m, b1, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[7]))) = fr
	if fr == 0 {
		goto i
	}
	oM = m.G1
	fs = m.Env.PyBytes_FromStringAndSize(m, b1+8, int32(64))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[8]))) = fs
	if fs == 0 {
		goto i
	}
	oN = m.G1
	ft = m.Env.PyBytes_FromStringAndSize(m, b1+72, int32(17))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[9]))) = ft
	if ft == 0 {
		goto i
	}
	oO = m.G1
	fu = m.Env.PyBytes_FromStringAndSize(m, b1+89, int32(21))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[10]))) = fu
	if fu == 0 {
		goto i
	}
	oP = m.G1
	fv = m.Env.PyBytes_FromStringAndSize(m, b1+110, int32(84))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[11]))) = fv
	if fv == 0 {
		goto i
	}
	oQ = m.G1
	fw = m.Env.PyBytes_FromStringAndSize(m, b1+194, int32(23))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[12]))) = fw
	if fw == 0 {
		goto i
	}
	fx = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fx {
		goto L
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fy
	if fy != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
L:
	dI = 124
cV:
	dJ = 0
	dK = 1
	oR = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(oR+905188+dI)))
	oT = m.Env.PyObject_Hash(m, oS)
	a = m.M
	if oT == -1 {
		c = dJ
		d = dK
		goto a
	}
	fz = dI + 4
	if fz != 624 {
		dI = fz
		goto cV
	}
	oU = m.G1
	fA = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[13]))) = fA
	if fA == 0 {
		c = dJ
		d = dK
		goto a
	}
	oV = m.G1
	fB = m.Env.PyLong_FromLong(m, int32(11))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[14]))) = fB
	if fB == 0 {
		c = dJ
		d = dK
		goto a
	}
	oW = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = oW
	fC = 1
	ch = m.Env.PyTuple_Pack(m, fC, b)
	a = m.M
	if ch == 0 {
		goto cW
	}
	fD = m.G1
	fE = Fn2166(m, 0, fD+665552, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[15]))) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < fF {
		dL = fE
		goto cX
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = fG
	if fG != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
cY:
	oX = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[15])))
	dL = oY
cX:
	if dL != 0 {
		fH = dL
		goto M
	}
cW:
	oZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if oZ == 0 {
		goto cZ
	}
	c = 1
	d = fC
	goto a
cR:
	oK = m.G1
	*(*int32)(unsafe.Add(a, uint32(oK+905188+c3+124))) = c5
	fp = dG + fl
	fq = dH + 1
	if fq != 119 {
		c3 = c3 + 4
		dG = fp
		dH = fq
		goto cQ
	}
	goto cU
i:
	eP = 0
	eQ = 1
	od = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < od {
		c = eP
		d = eQ
		goto a
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = oe
	if oe == 0 {
		oh = eP
		oi = eQ
		goto K
	}
	c = eP
	d = eQ
	goto a
M:
	fI = m.G1
	fJ = Fn2166(m, fH, fI+665640, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[16]))) = fJ
	if fJ != 0 {
		goto c0
	}
	o2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if o2 != 0 {
		goto f
	}
c0:
	o3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if o3 != 0 {
		goto f
	}
	o4 = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[17])))
	if o5 == 0 {
		goto c1
	}
	dM = m.G1
	o6 = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[0])))
	o7 = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[18])))
	o8 = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[19])))
	o9 = m.Env.PyObject_SetAttr(m, o6, o7, o8)
	a = m.M
	if o9 < 0 {
		goto f
	}
c1:
	dN = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if dN == 0 {
		goto f
	}
	pa = m.G1
	pb = m.Env.PyDict_GetItemString(m, dN, pa+24049)
	a = m.M
	if pb != 0 {
		goto c2
	}
	fK = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[0])))
	pd = m.Env.PyDict_SetItemString(m, dN, fK+24049, pc)
	a = m.M
	if pd < 0 {
		goto f
	}
c2:
	pe = Fn2167(m)
	a = m.M
	if pe < 0 {
		goto f
	}
	pf = Fn2168(m)
	a = m.M
	if pf < 0 {
		goto f
	}
	pg = Fn2169(m)
	a = m.M
	if pg < 0 {
		goto f
	}
	ph = Fn2170(m)
	a = m.M
	if ph < 0 {
		goto f
	}
	b2 = 1
	pi = Fn2171(m)
	a = m.M
	if 0 <= pi {
		goto c3
	}
	c = b2
	d = 1
	goto a
cZ:
	o0 = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[15])))
	fH = o1
	goto M
f:
	oc = 1
	c = oc
	d = oc
	goto a
c3:
	pj = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[20])))
	fL = 0
	b3 = Fn2172(m, pk, fL, fL)
	a = m.M
	if b3 == 0 {
		c = b2
		d = 3
		goto a
	}
	dO = 0
	fM = m.G1
	pl = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[1])))
	pm = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[20])))
	pn = m.Env.PyDict_SetItem(m, pl, pm, b3)
	a = m.M
	if dO <= pn {
		goto c4
	}
	fN = 0
	af = b3
	ag = 3
	ah = fN
	ai = dO
	aj = fN
e:
	nZ = 0
	e = af
	f = ag
	g = ah
	h = nZ
	i = ai
	j = aj
	k = nZ
b:
	n0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < n0 {
		goto N
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = n1
	if n1 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
N:
	if i == 0 {
		cH = f
		cI = g
		cJ = h
		cK = j
		cL = k
		goto r
	}
	l = f
	n = g
	o = h
	p = i
	q = j
	r = k
c:
	n2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < n2 {
		cH = l
		cI = n
		cJ = o
		cK = q
		cL = r
		goto r
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = n3
	if n3 != 0 {
		cH = l
		cI = n
		cJ = o
		cK = q
		cL = r
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	cH = l
	cI = n
	cJ = o
	cK = q
	cL = r
r:
	if cI == 0 {
		cM = cH
		cN = cJ
		cO = cK
		cP = cL
		goto s
	}
	s = cH
	t = cI
	u = cJ
	v = cK
	w = cL
d:
	n4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < n4 {
		cM = s
		cN = u
		cO = v
		cP = w
		goto s
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = n5
	if n5 != 0 {
		cM = s
		cN = u
		cO = v
		cP = w
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	cM = s
	cN = u
	cO = v
	cP = w
s:
	if cO == 0 {
		cQ = cM
		cR = cN
		cS = cP
		goto t
	}
	bU = cM
	bV = cN
	bW = cO
	bX = cP
l:
	n6 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < n6 {
		cQ = bU
		cR = bV
		cS = bX
		goto t
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = n7
	if n7 != 0 {
		cQ = bU
		cR = bV
		cS = bX
		goto t
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
	cQ = bU
	cR = bV
	cS = bX
t:
	if cS == 0 {
		cW = cQ
		cX = cR
		goto u
	}
	cT = cQ
	cU = cR
	cV = cS
O:
	n8 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < n8 {
		cW = cT
		cX = cU
		goto u
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = n9
	if n9 != 0 {
		cW = cT
		cX = cU
		goto u
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
	cW = cT
	cX = cU
u:
	if cX == 0 {
		c = b2
		d = cW
		goto a
	}
	bY = cW
	bZ = cX
m:
	oa = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < oa {
		c = b2
		d = bY
		goto a
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ob
	if ob != 0 {
		c = b2
		d = bY
		goto a
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	c = b2
	d = bY
	goto a
c4:
	fO = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < fO {
		goto P
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = fP
	if fP != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
P:
	fQ = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = po
	pp = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[22])))
	by = Fn2172(m, pp, b+48, 1)
	a = m.M
	if by == 0 {
		c = 1
		d = 4
		goto a
	}
	fR = 4
	pq = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[21])))
	b4 = Fn2173(m, by, fS)
	a = m.M
	if b4 == 0 {
		fT = 0
		af = by
		ag = fR
		ah = fT
		ai = dO
		aj = fT
		goto e
	}
	fU = 0
	pr = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[1])))
	pt = m.Env.PyDict_SetItem(m, ps, fS, b4)
	a = m.M
	if !(fU <= pt) {
		af = by
		ag = fR
		ah = fU
		ai = b4
		aj = 0
		goto e
	}
	fV = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < fV {
		goto Q
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = fW
	if fW != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
Q:
	fX = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fX {
		goto R
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = fY
	if fY != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
R:
	fZ = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pu
	pv = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[24])))
	bz = Fn2172(m, pv, b+48, 1)
	a = m.M
	if bz == 0 {
		c = 1
		d = 5
		goto a
	}
	f0 = 5
	pw = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[23])))
	b5 = Fn2173(m, bz, f1)
	a = m.M
	if b5 == 0 {
		eM = bz
		eN = f0
		goto v
	}
	f2 = 0
	px = m.G1
	py = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[1])))
	pz = m.Env.PyDict_SetItem(m, py, f1, b5)
	a = m.M
	if pz < f2 {
		cb = bz
		cc = f0
		cd = f2
		ce = b5
		goto j
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < f3 {
		goto S
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = f4
	if f4 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
S:
	f5 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < f5 {
		goto T
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = f6
	if f6 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
T:
	f7 = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pA
	pB = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[26])))
	bA = Fn2172(m, pB, b+48, 1)
	a = m.M
	if bA != 0 {
		goto c5
	}
	c = 1
	d = 6
	goto a
v:
	eO = 0
	af = eM
	ag = eN
	ah = eO
	ai = eO
	aj = eO
	goto e
U:
	nY = 0
	af = eL
	ag = nX
	ah = nY
	ai = eL
	aj = nY
	goto e
j:
	af = cb
	ag = cc
	ah = cd
	ai = ce
	aj = 0
	goto e
c5:
	f8 = 6
	pC = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[25])))
	b6 = Fn2173(m, bA, f9)
	a = m.M
	if b6 == 0 {
		eM = bA
		eN = f8
		goto v
	}
	ga = 0
	pD = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[1])))
	pF = m.Env.PyDict_SetItem(m, pE, f9, b6)
	a = m.M
	if pF < ga {
		cb = bA
		cc = f8
		cd = ga
		ce = b6
		goto j
	}
	gb = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < gb {
		goto V
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = gc
	if gc != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
V:
	gd = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gd {
		goto W
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = ge
	if ge != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
W:
	pG = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[20])))
	bl = Fn2174(m, pH)
	a = m.M
	if bl == 0 {
		c = 1
		d = 8
		goto a
	}
	pI = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[27])))
	pJ = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(pJ)+72))
	if gg == 0 {
		goto c6
	}
	pK = m.T0[gg].(func(*base.Module, int32, int32) int32)(m, bl, gf)
	a = m.M
	bB = pK
c7:
	if bB != 0 {
		goto c8
	}
	eM = bl
	eN = 8
	goto v
c6:
	pL = m.Env.PyObject_GetAttr(m, bl, gf)
	a = m.M
	bB = pL
	goto c7
c8:
	gh = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gh {
		goto X
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gi
	if gi != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
X:
	c6 = 0
	pM = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[28])))
	pO = m.Env.PyObject_RichCompare(m, bB, pN, c6)
	a = m.M
	gj = Fn2175(m, pO)
	a = m.M
	if c6 <= gj {
		goto c9
	}
	bh = 8
	bi = c6
	bj = bB
	bk = 0
h:
	nH = 0
	l = bh
	n = bi
	o = nH
	p = bj
	q = bk
	r = nH
	goto c
n:
	af = dp
	ag = dq
	ah = dr
	ai = 0
	aj = ds
	goto e
Y:
	nW = 0
	af = eK
	ag = nV
	ah = eK
	ai = nW
	aj = nW
	goto e
w:
	af = eG
	ag = eH
	ah = 0
	ai = eI
	aj = eJ
	goto e
Z:
	e = ac
	f = 32
	g = x
	h = hb
	i = y
	j = aA
	k = bm
	goto b
o:
	e = ac
	f = 44
	g = x
	h = dn
	i = y
	j = aA
	k = do
	goto b
aa:
	e = ak
	f = 67
	g = C
	h = hJ
	i = aL
	j = bo
	k = Q
	goto b
p:
	nU = 0
	e = di
	f = dj
	g = dk
	h = nU
	i = dl
	j = nU
	k = dm
	goto b
x:
	nT = 0
	e = eB
	f = eC
	g = eD
	h = eE
	i = eF
	j = nT
	k = nT
	goto b
ab:
	eB = nP
	eC = nQ
	eD = nR
	eE = nS
	eF = 0
	goto x
ac:
	eA = 0
	e = ez
	f = nN
	g = eA
	h = ez
	i = nO
	j = eA
	k = eA
	goto b
ad:
	nM = 0
	e = aC
	f = nL
	g = z
	h = ad
	i = nM
	j = nM
	k = E
	goto b
ae:
	bU = nK
	bV = ey
	bW = ey
	bX = 0
	goto l
k:
	nJ = 0
	l = cD
	n = cE
	o = cF
	p = cG
	q = nJ
	r = nJ
	goto c
y:
	s = ew
	t = dh
	u = dh
	v = 0
	w = ex
	goto d
af:
	ev = 0
	l = nI
	n = ev
	o = eu
	p = eu
	q = ev
	r = ev
	goto c
ag:
	l = 153
	n = I
	o = al
	p = X
	q = aV
	r = bt
	goto c
c9:
	gk = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gk {
		goto ah
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gl
	if gl != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
ah:
	if gj == 0 {
		goto q
	}
	gm = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pP
	pQ = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[30])))
	bC = Fn2172(m, pQ, b+48, 1)
	a = m.M
	if bC != 0 {
		goto da
	}
	c = 1
	d = 9
	goto a
q:
	pV = m.G11
	pW = *(*int32)(unsafe.Add(a, uint32(pV)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pW
	N = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if N != 0 {
		goto db
	}
	c = 1
	d = 12
	goto a
da:
	pR = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[29])))
	b7 = Fn2173(m, bC, gn)
	a = m.M
	if b7 == 0 {
		bh = 9
		bi = c6
		bj = bC
		bk = 0
		goto h
	}
	gp = 0
	pS = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[1])))
	pU = m.Env.PyDict_SetItem(m, pT, gn, b7)
	a = m.M
	if !(gp <= pU) {
		af = b7
		ag = 9
		ah = gp
		ai = bC
		aj = 0
		goto e
	}
	gq = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < gq {
		goto ai
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = gr
	if gr != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
ai:
	gs = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gs {
		goto q
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gt
	if gt != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	goto q
db:
	gu = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gu {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = gu + 1
dc:
	an = Fn2176(m, N)
	a = m.M
	if an == 0 {
		nX = 12
		eL = N
		goto U
	}
	gv = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gv {
		goto aj
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gw
	if gw != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aj:
	aH = Fn2177(m, an)
	a = m.M
	if aH == 0 {
		bh = 12
		bi = an
		bj = N
		bk = 0
		goto h
	}
	c7 = 12
	dP = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[31])))
	pX = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[32])))
	pY = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[33])))
	a2 = Fn2178(m, aH, an, gx, gx, pX, pY)
	a = m.M
	if a2 == 0 {
		cb = aH
		cc = c7
		cd = an
		ce = N
		goto j
	}
	if an == N {
		goto dd
	}
	gy = 0
	pZ = m.G1
	p0 = m.Env.PyDict_SetItemString(m, a2, pZ+104136, N)
	a = m.M
	if !(gy <= p0) {
		e = aH
		f = c7
		g = an
		h = 0
		i = N
		j = a2
		k = gy
		goto b
	}
dd:
	gz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gz {
		goto ak
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gA
	if gA != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ak:
	p1 = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[31])))
	bD = Fn2179(m, aH, p2, an, a2)
	a = m.M
	if bD == 0 {
		dp = aH
		dq = c7
		dr = an
		ds = a2
		goto n
	}
	p3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bD)
	a = m.M
	gB = 0
	gC = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[1])))
	p5 = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[31])))
	p6 = m.Env.PyDict_SetItem(m, p4, p5, bD)
	a = m.M
	if !(gB <= p6) {
		e = aH
		f = c7
		g = an
		h = 0
		i = bD
		j = a2
		k = gB
		goto b
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gD {
		goto al
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gE
	if gE != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
al:
	gF = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gF {
		goto am
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gG
	if gG != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
am:
	gH = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gH {
		goto an
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gI
	if gI != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
an:
	gJ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gJ {
		goto ao
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gK
	if gK != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ao:
	p7 = m.G11
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p8
	O = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if O == 0 {
		c = 1
		d = 19
		goto a
	}
	gL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gL {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = gL + 1
de:
	ao = Fn2176(m, O)
	a = m.M
	if ao == 0 {
		nV = 19
		eK = O
		goto Y
	}
	gM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gM {
		goto ap
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gN
	if gN != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ap:
	aI = Fn2177(m, ao)
	a = m.M
	if aI == 0 {
		gO = 0
		s = 19
		t = O
		u = gO
		v = ao
		w = gO
		goto d
	}
	c8 = 19
	dQ = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[34])))
	p9 = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[32])))
	qa = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[35])))
	a3 = Fn2178(m, aI, ao, gP, gP, p9, qa)
	a = m.M
	if a3 == 0 {
		dp = aI
		dq = c8
		dr = O
		ds = ao
		goto n
	}
	if ao == O {
		goto df
	}
	gQ = 0
	qb = m.G1
	qc = m.Env.PyDict_SetItemString(m, a3, qb+104136, O)
	a = m.M
	if !(gQ <= qc) {
		e = aI
		f = c8
		g = O
		h = 0
		i = a3
		j = ao
		k = gQ
		goto b
	}
df:
	gR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gR {
		goto aq
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gS
	if gS != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aq:
	qd = m.G1
	qe = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[34])))
	bE = Fn2179(m, aI, qe, ao, a3)
	a = m.M
	if bE == 0 {
		eG = aI
		eH = c8
		eI = a3
		eJ = ao
		goto w
	}
	qf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bE)
	a = m.M
	gT = 0
	gU = m.G1
	qg = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[1])))
	qh = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[34])))
	qi = m.Env.PyDict_SetItem(m, qg, qh, bE)
	a = m.M
	if !(gT <= qi) {
		e = aI
		f = c8
		g = bE
		h = 0
		i = a3
		j = ao
		k = gT
		goto b
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gV {
		goto ar
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gW
	if gW != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
ar:
	gX = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gX {
		goto as
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gY
	if gY != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
as:
	gZ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gZ {
		goto at
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = g0
	if g0 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
at:
	g1 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < g1 {
		goto au
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = g2
	if g2 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
au:
	qj = m.G11
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qk
	B = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if B == 0 {
		c = 1
		d = 26
		goto a
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < g3 {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = g3 + 1
dg:
	y = Fn2176(m, B)
	a = m.M
	if y == 0 {
		g4 = 0
		af = B
		ag = 26
		ah = g4
		ai = g4
		aj = B
		goto e
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < g5 {
		goto av
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = g6
	if g6 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
av:
	ac = Fn2177(m, y)
	a = m.M
	if ac == 0 {
		bh = 26
		bi = 0
		bj = y
		bk = B
		goto h
	}
	ci = 26
	dR = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[36])))
	ql = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[32])))
	qm = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[37])))
	x = Fn2178(m, ac, y, g7, g7, ql, qm)
	a = m.M
	if x == 0 {
		eG = ac
		eH = ci
		eI = y
		eJ = B
		goto w
	}
	if y == B {
		goto dh
	}
	g8 = 0
	qn = m.G1
	qo = m.Env.PyDict_SetItemString(m, x, qn+104136, B)
	a = m.M
	if !(g8 <= qo) {
		e = ac
		f = ci
		g = x
		h = 0
		i = y
		j = B
		k = g8
		goto b
	}
dh:
	g9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < g9 {
		goto aw
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ha
	if ha != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aw:
	c9 = 0
	aA = m.Env.PyList_New(m, c9)
	a = m.M
	if aA == c9 {
		di = ac
		dj = ci
		dk = x
		dl = y
		dm = c9
		goto p
	}
	bm = m.Env.PyDict_New(m)
	a = m.M
	if bm == 0 {
		e = ac
		f = 32
		g = x
		h = 0
		i = y
		j = aA
		k = c9
		goto b
	}
	hb = 0
	hc = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[38])))
	qq = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[25])))
	qr = m.Env.PyDict_SetItem(m, bm, qp, qq)
	a = m.M
	if qr < hb {
		goto Z
	}
	cj = m.G1
	qs = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[39])))
	qt = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[32])))
	qu = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[1])))
	qv = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[40])))
	aJ = Fn2180(m, cj+665440, qs, qt, qu, qv)
	a = m.M
	if aJ == 0 {
		goto Z
	}
	qw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	qx = m.Env.PyList_Append(m, aA, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+76)) = bm
	ck = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ck {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = ck + 1
	if ck == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = ck
	if ck != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
z:
	qy = *(*int32)(unsafe.Add(a, uint32(x)+4))
	qz = m.G9
	qA = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[41])))
	if qy != qz {
		goto di
	}
	qB = m.Env.PyDict_SetItem(m, x, hd, aJ)
	a = m.M
	he = qB
dj:
	hf = 0
	if hf <= he {
		goto dk
	}
	e = ac
	f = 32
	g = x
	h = aJ
	i = y
	j = aA
	k = hf
	goto b
di:
	qC = m.Env.PyObject_SetItem(m, x, hd, aJ)
	a = m.M
	he = qC
	goto dj
dk:
	hg = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < hg {
		goto ax
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hh
	if hh != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ax:
	a4 = m.Env.PyDict_New(m)
	a = m.M
	if a4 == 0 {
		hi = 0
		dn = hi
		do = hi
		goto o
	}
	dS = 0
	hj = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[42])))
	qE = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[43])))
	qF = m.Env.PyDict_SetItem(m, a4, qD, qE)
	a = m.M
	if qF < dS {
		dn = a4
		do = dS
		goto o
	}
	cl = m.G1
	qG = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[44])))
	qH = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[32])))
	qI = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[1])))
	qJ = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[45])))
	aK = Fn2180(m, cl+665456, qG, qH, qI, qJ)
	a = m.M
	if aK == 0 {
		dn = a4
		do = dS
		goto o
	}
	qK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	qL = m.Env.PyList_Append(m, aA, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+76)) = a4
	cm = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < cm {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = cm + 1
	if cm == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = cm
	if cm != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
A:
	qM = *(*int32)(unsafe.Add(a, uint32(x)+4))
	qN = m.G9
	qO = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[46])))
	if qM != qN {
		goto dl
	}
	qP = m.Env.PyDict_SetItem(m, x, hk, aK)
	a = m.M
	hl = qP
dm:
	hm = 0
	if hm <= hl {
		goto dn
	}
	dn = hm
	do = aK
	goto o
dl:
	qQ = m.Env.PyObject_SetItem(m, x, hk, aK)
	a = m.M
	hl = qQ
	goto dm
dn:
	hn = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hn {
		goto ay
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ho
	if ho != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ay:
	qR = m.G1
	qS = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[36])))
	bn = Fn2179(m, ac, qS, y, x)
	a = m.M
	if bn == 0 {
		af = ac
		ag = ci
		ah = x
		ai = y
		aj = aA
		goto e
	}
	qT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bn)
	a = m.M
	Fn2181(m, aA, bn)
	a = m.M
	hp = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hp {
		goto az
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hq
	if hq != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
az:
	hr = 0
	hs = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[1])))
	qV = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[36])))
	qW = m.Env.PyDict_SetItem(m, qU, qV, bn)
	a = m.M
	if !(hr <= qW) {
		e = ac
		f = ci
		g = x
		h = 0
		i = y
		j = hr
		k = bn
		goto b
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ht {
		goto aA
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = hu
	if hu != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
aA:
	hv = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hv {
		goto aB
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hw
	if hw != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aB:
	hx = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hx {
		goto aC
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hy
	if hy != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aC:
	hz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hz {
		goto aD
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hA
	if hA != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aD:
	qX = m.G11
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qY
	P = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if P == 0 {
		c = 1
		d = 61
		goto a
	}
	hB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hB {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = hB + 1
do:
	C = Fn2176(m, P)
	a = m.M
	if C == 0 {
		nX = 61
		eL = P
		goto U
	}
	hC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hC {
		goto aE
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hD
	if hD != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aE:
	ak = Fn2177(m, C)
	a = m.M
	if ak == 0 {
		bh = 61
		bi = C
		bj = P
		bk = 0
		goto h
	}
	cn = 61
	dT = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[47])))
	qZ = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[32])))
	q0 = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[48])))
	Q = Fn2178(m, ak, C, hE, hE, qZ, q0)
	a = m.M
	if Q == 0 {
		cb = ak
		cc = cn
		cd = C
		ce = P
		goto j
	}
	if C == P {
		goto dp
	}
	hF = 0
	q1 = m.G1
	q2 = m.Env.PyDict_SetItemString(m, Q, q1+104136, P)
	a = m.M
	if !(hF <= q2) {
		e = ak
		f = cn
		g = C
		h = 0
		i = P
		j = hF
		k = Q
		goto b
	}
dp:
	hG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hG {
		goto aF
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hH
	if hH != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aF:
	dU = 0
	aL = m.Env.PyList_New(m, dU)
	a = m.M
	if aL == 0 {
		hI = 0
		e = ak
		f = cn
		g = C
		h = hI
		i = hI
		j = dU
		k = Q
		goto b
	}
	bo = m.Env.PyDict_New(m)
	a = m.M
	if bo == 0 {
		e = ak
		f = 67
		g = C
		h = 0
		i = aL
		j = dU
		k = Q
		goto b
	}
	hJ = 0
	hK = m.G1
	q3 = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[49])))
	q4 = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[43])))
	q5 = m.Env.PyDict_SetItem(m, bo, q3, q4)
	a = m.M
	if q5 < hJ {
		goto aa
	}
	co = m.G1
	q6 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[50])))
	q7 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[32])))
	q8 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[1])))
	q9 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[51])))
	aM = Fn2180(m, co+665472, q6, q7, q8, q9)
	a = m.M
	if aM == 0 {
		goto aa
	}
	ra = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	rb = m.Env.PyList_Append(m, aL, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+76)) = bo
	cp = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cp {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cp + 1
	if cp == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cp
	if cp != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
B:
	rc = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	rd = m.G9
	re = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[41])))
	if rc != rd {
		goto dq
	}
	rf = m.Env.PyDict_SetItem(m, Q, hL, aM)
	a = m.M
	hM = rf
dr:
	hN = 0
	if hN <= hM {
		goto ds
	}
	e = ak
	f = 67
	g = C
	h = aM
	i = aL
	j = hN
	k = Q
	goto b
dq:
	rg = m.Env.PyObject_SetItem(m, Q, hL, aM)
	a = m.M
	hM = rg
	goto dr
ds:
	hO = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hO {
		goto aG
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = hP
	if hP != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aG:
	rh = m.G1
	ri = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[47])))
	bp = Fn2179(m, ak, ri, C, Q)
	a = m.M
	if bp == 0 {
		di = ak
		dj = cn
		dk = C
		dl = aL
		dm = Q
		goto p
	}
	rj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bp)
	a = m.M
	Fn2181(m, aL, bp)
	a = m.M
	hQ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hQ {
		goto aH
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = hR
	if hR != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aH:
	hS = 0
	hT = m.G1
	rk = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[1])))
	rl = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[47])))
	rm = m.Env.PyDict_SetItem(m, rk, rl, bp)
	a = m.M
	if !(hS <= rm) {
		e = ak
		f = cn
		g = C
		h = bp
		i = hS
		j = 0
		k = Q
		goto b
	}
	hU = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < hU {
		goto aI
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = hV
	if hV != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aI:
	hW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hW {
		goto aJ
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hX
	if hX != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aJ:
	hY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hY {
		goto aK
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hZ
	if hZ != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aK:
	h0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < h0 {
		goto aL
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = h1
	if h1 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aL:
	rn = m.G11
	ro = *(*int32)(unsafe.Add(a, uint32(rn)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ro
	R = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if R == 0 {
		c = 1
		d = 71
		goto a
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < h2 {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = h2 + 1
dt:
	ap = Fn2176(m, R)
	a = m.M
	if ap == 0 {
		nV = 71
		eK = R
		goto Y
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < h3 {
		goto aM
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = h4
	if h4 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aM:
	aN = Fn2177(m, ap)
	a = m.M
	if aN == 0 {
		h5 = 0
		s = 71
		t = R
		u = h5
		v = h5
		w = ap
		goto d
	}
	da = 71
	dV = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[52])))
	rp = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[32])))
	rq = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[53])))
	a5 = Fn2178(m, aN, ap, h6, h6, rp, rq)
	a = m.M
	if a5 == 0 {
		di = aN
		dj = da
		dk = R
		dl = 0
		dm = ap
		goto p
	}
	if ap == R {
		goto du
	}
	h7 = 0
	rr = m.G1
	rs = m.Env.PyDict_SetItemString(m, a5, rr+104136, R)
	a = m.M
	if !(h7 <= rs) {
		e = aN
		f = da
		g = R
		h = a5
		i = h7
		j = 0
		k = ap
		goto b
	}
du:
	h8 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < h8 {
		goto aN
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = h9
	if h9 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aN:
	rt = m.G1
	ru = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[52])))
	bF = Fn2179(m, aN, ru, ap, a5)
	a = m.M
	if bF != 0 {
		goto dv
	}
	iq = aN
	ir = da
	is = a5
	it = 0
	iu = ap
dw:
	iv = 0
	e = iq
	f = ir
	g = iv
	h = is
	i = it
	j = iv
	k = iu
	goto b
dx:
	if aq == D {
		goto aO
	}
	iw = 0
	rD = m.G1
	rE = m.Env.PyDict_SetItemString(m, a6, rD+104136, D)
	a = m.M
	if iw <= rE {
		goto aO
	}
	e = aO
	f = db
	g = a6
	h = aq
	i = iw
	j = 0
	k = D
	goto b
dv:
	rv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bF)
	a = m.M
	ia = 0
	ib = m.G1
	rw = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[1])))
	rx = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[52])))
	ry = m.Env.PyDict_SetItem(m, rw, rx, bF)
	a = m.M
	if !(ia <= ry) {
		e = aN
		f = da
		g = bF
		h = a5
		i = ia
		j = 0
		k = ap
		goto b
	}
	ic = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ic {
		goto aP
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = id
	if id != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aP:
	ie = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ie {
		goto aQ
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ig
	if ig != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aQ:
	ih = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ih {
		goto aR
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ii
	if ii != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aR:
	ij = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ij {
		goto aS
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ik
	if ik != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aS:
	rz = m.G67
	rA = *(*int32)(unsafe.Add(a, uint32(rz)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rA
	D = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if D == 0 {
		c = 1
		d = 75
		goto a
	}
	il = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < il {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = il + 1
dy:
	im = 0
	aq = Fn2176(m, D)
	a = m.M
	if aq == 0 {
		di = D
		dj = 75
		dk = 0
		dl = im
		dm = D
		goto p
	}
	in = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < in {
		goto aT
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = io
	if io != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aT:
	aO = Fn2177(m, aq)
	a = m.M
	if aO == 0 {
		cT = 75
		cU = aq
		cV = D
		goto O
	}
	db = 75
	dW = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[54])))
	rB = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[32])))
	rC = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[55])))
	a6 = Fn2178(m, aO, aq, ip, ip, rB, rC)
	a = m.M
	if a6 != 0 {
		goto dx
	}
	iq = aO
	ir = db
	is = aq
	it = im
	iu = D
	goto dw
aO:
	ix = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ix {
		goto aU
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = iy
	if iy != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aU:
	rF = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[54])))
	bG = Fn2179(m, aO, rG, aq, a6)
	a = m.M
	if bG == 0 {
		nP = aO
		nQ = db
		nR = a6
		nS = aq
		goto ab
	}
	rH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bG)
	a = m.M
	iz = 0
	iA = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[1])))
	rJ = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[54])))
	rK = m.Env.PyDict_SetItem(m, rI, rJ, bG)
	a = m.M
	if !(iz <= rK) {
		e = aO
		f = db
		g = a6
		h = aq
		i = iz
		j = 0
		k = bG
		goto b
	}
	iB = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < iB {
		goto aV
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = iC
	if iC != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
aV:
	iD = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < iD {
		goto aW
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = iE
	if iE != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aW:
	iF = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < iF {
		goto aX
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = iG
	if iG != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aX:
	iH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < iH {
		goto aY
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = iI
	if iI != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aY:
	aB = m.Env.PyDict_New(m)
	a = m.M
	if aB == 0 {
		c = 1
		d = 83
		goto a
	}
	dX = 83
	iJ = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[56])))
	rM = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[57])))
	rN = m.Env.PyDict_SetItem(m, aB, rL, rM)
	a = m.M
	if rN < 0 {
		bY = dX
		bZ = aB
		goto m
	}
	iK = m.G1
	rO = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[42])))
	rP = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[58])))
	rQ = m.Env.PyDict_SetItem(m, aB, rO, rP)
	a = m.M
	if rQ < 0 {
		bY = dX
		bZ = aB
		goto m
	}
	cq = m.G1
	rR = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[59])))
	rS = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[32])))
	rT = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[1])))
	rU = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[60])))
	bq = Fn2180(m, cq+665488, rR, rS, rT, rU)
	a = m.M
	if bq == 0 {
		bY = dX
		bZ = aB
		goto m
	}
	rV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bq)+76)) = aB
	cr = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cr {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cr + 1
	if cr == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cr
	if cr != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
C:
	cs = 0
	iL = m.G1
	rW = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[1])))
	rX = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[59])))
	rY = m.Env.PyDict_SetItem(m, rW, rX, bq)
	a = m.M
	if !(cs <= rY) {
		iM = 0
		af = bq
		ag = 83
		ah = iM
		ai = cs
		aj = iM
		goto e
	}
	iN = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < iN {
		goto aZ
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = iO
	if iO != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aZ:
	rZ = m.G11
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r0
	S = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if S == 0 {
		c = 1
		d = 93
		goto a
	}
	iP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < iP {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = iP + 1
dz:
	dc = 93
	z = Fn2176(m, S)
	a = m.M
	if z == 0 {
		ez = S
		nN = dc
		nO = cs
		goto ac
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < iQ {
		goto a0
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = iR
	if iR != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a0:
	ad = Fn2177(m, z)
	a = m.M
	if ad == 0 {
		cb = S
		cc = dc
		cd = z
		ce = cs
		goto j
	}
	dY = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[61])))
	r1 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[32])))
	r2 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[62])))
	E = Fn2178(m, ad, z, iS, iS, r1, r2)
	a = m.M
	if E == 0 {
		eB = S
		eC = dc
		eD = z
		eE = ad
		eF = cs
		goto x
	}
	if z == S {
		goto dA
	}
	iT = 0
	r3 = m.G1
	r4 = m.Env.PyDict_SetItemString(m, E, r3+104136, S)
	a = m.M
	if !(iT <= r4) {
		e = S
		f = dc
		g = z
		h = ad
		i = iT
		j = 0
		k = E
		goto b
	}
dA:
	iU = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < iU {
		goto a1
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = iV
	if iV != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a1:
	iW = 0
	aC = m.Env.PyList_New(m, iW)
	a = m.M
	if aC == 0 {
		s = 93
		t = z
		u = ad
		v = iW
		w = E
		goto d
	}
	ct = 100
	aD = m.Env.PyDict_New(m)
	a = m.M
	if aD == 0 {
		nL = ct
		goto ad
	}
	iX = 0
	iY = m.G1
	r5 = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[63])))
	r6 = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[64])))
	r7 = m.Env.PyDict_SetItem(m, aD, r5, r6)
	a = m.M
	if r7 < iX {
		e = aC
		f = ct
		g = z
		h = ad
		i = aD
		j = iX
		k = E
		goto b
	}
	dZ = 0
	iZ = m.G1
	r8 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[42])))
	r9 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[65])))
	sa = m.Env.PyDict_SetItem(m, aD, r8, r9)
	a = m.M
	if sa < dZ {
		e = aC
		f = ct
		g = z
		h = ad
		i = aD
		j = dZ
		k = E
		goto b
	}
	cu = m.G1
	sb = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[66])))
	sc = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[32])))
	sd = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[1])))
	se = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[67])))
	aP = Fn2180(m, cu+665504, sb, sc, sd, se)
	a = m.M
	if aP == 0 {
		e = aC
		f = ct
		g = z
		h = ad
		i = aD
		j = dZ
		k = E
		goto b
	}
	sf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	sg = m.Env.PyList_Append(m, aC, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+76)) = aD
	cv = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cv {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cv + 1
	if cv == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cv
	if cv != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
D:
	sh = *(*int32)(unsafe.Add(a, uint32(E)+4))
	si = m.G9
	sj = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[41])))
	if sh != si {
		goto dB
	}
	sk = m.Env.PyDict_SetItem(m, E, i0, aP)
	a = m.M
	i1 = sk
dC:
	i2 = 0
	if i2 <= i1 {
		goto dD
	}
	e = aC
	f = ct
	g = z
	h = ad
	i = i2
	j = aP
	k = E
	goto b
dB:
	sl = m.Env.PyObject_SetItem(m, E, i0, aP)
	a = m.M
	i1 = sl
	goto dC
dD:
	i3 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < i3 {
		goto a2
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = i4
	if i4 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
a2:
	sm = m.G1
	sn = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[61])))
	br = Fn2179(m, ad, sn, z, E)
	a = m.M
	if br == 0 {
		nL = 93
		goto ad
	}
	so = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, br)
	a = m.M
	Fn2181(m, aC, br)
	a = m.M
	i5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < i5 {
		goto a3
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = i6
	if i6 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
a3:
	i7 = m.G1
	sp = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[1])))
	sq = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[61])))
	sr = m.Env.PyDict_SetItem(m, sp, sq, br)
	a = m.M
	if !(0 <= sr) {
		s = 93
		t = z
		u = ad
		v = br
		w = E
		goto d
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < i8 {
		goto a4
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = i9
	if i9 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
a4:
	ja = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ja {
		goto a5
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = jb
	if jb != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a5:
	jc = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < jc {
		goto a6
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = jd
	if jd != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
a6:
	je = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < je {
		goto a7
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = jf
	if jf != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a7:
	ss = m.G11
	st = *(*int32)(unsafe.Add(a, uint32(ss)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = st
	F = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if F == 0 {
		c = 1
		d = 106
		goto a
	}
	jg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < jg {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = jg + 1
dE:
	dd = 106
	ar = Fn2176(m, F)
	a = m.M
	if ar == 0 {
		jh = 0
		s = dd
		t = F
		u = F
		v = jh
		w = jh
		goto d
	}
	ji = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ji {
		goto a8
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = jj
	if jj != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
a8:
	aQ = Fn2177(m, ar)
	a = m.M
	if aQ == 0 {
		jk = 0
		s = dd
		t = F
		u = jk
		v = jk
		w = ar
		goto d
	}
	d0 = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[68])))
	su = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[32])))
	sv = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[69])))
	a7 = Fn2178(m, aQ, ar, jl, jl, su, sv)
	a = m.M
	if a7 == 0 {
		s = dd
		t = F
		u = aQ
		v = 0
		w = ar
		goto d
	}
	if ar == F {
		goto dF
	}
	sw = m.G1
	sx = m.Env.PyDict_SetItemString(m, a7, sw+104136, F)
	a = m.M
	if sx < 0 {
		s = dd
		t = F
		u = aQ
		v = a7
		w = ar
		goto d
	}
dF:
	jm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < jm {
		goto a9
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = jn
	if jn != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
a9:
	sy = m.G1
	sz = *(*int32)(unsafe.Add(a, uint32(sy)+uint32(_consts[68])))
	bH = Fn2179(m, aQ, sz, ar, a7)
	a = m.M
	if bH == 0 {
		bU = 106
		bV = aQ
		bW = a7
		bX = ar
		goto l
	}
	sA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bH)
	a = m.M
	jo = m.G1
	sB = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[1])))
	sC = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[68])))
	sD = m.Env.PyDict_SetItem(m, sB, sC, bH)
	a = m.M
	if !(0 <= sD) {
		s = 106
		t = bH
		u = aQ
		v = a7
		w = ar
		goto d
	}
	jp = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < jp {
		goto ba
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = jq
	if jq != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
ba:
	jr = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < jr {
		goto bb
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = js
	if js != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bb:
	jt = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < jt {
		goto bc
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ju
	if ju != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bc:
	jv = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < jv {
		goto bd
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = jw
	if jw != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bd:
	sE = m.G11
	sF = *(*int32)(unsafe.Add(a, uint32(sE)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sF
	G = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if G == 0 {
		c = 1
		d = 112
		goto a
	}
	jx = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jx {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = jx + 1
dG:
	A = Fn2176(m, G)
	a = m.M
	if A == 0 {
		cT = 112
		cU = G
		cV = G
		goto O
	}
	jy = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jy {
		goto be
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jz
	if jz != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
be:
	jA = 112
	ae = Fn2177(m, A)
	a = m.M
	if ae == 0 {
		bU = jA
		bV = 0
		bW = A
		bX = G
		goto l
	}
	d1 = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[70])))
	sG = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[32])))
	sH = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[71])))
	H = Fn2178(m, ae, A, jB, jB, sG, sH)
	a = m.M
	if H == 0 {
		bU = jA
		bV = ae
		bW = A
		bX = G
		goto l
	}
	if A == G {
		goto dH
	}
	sI = m.G1
	sJ = m.Env.PyDict_SetItemString(m, H, sI+104136, G)
	a = m.M
	if !(0 <= sJ) {
		s = 112
		t = H
		u = ae
		v = A
		w = G
		goto d
	}
dH:
	jC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jC {
		goto bf
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jD
	if jD != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bf:
	aE = m.Env.PyList_New(m, int32(0))
	a = m.M
	if aE == 0 {
		s = 112
		t = H
		u = ae
		v = A
		w = 0
		goto d
	}
	a8 = m.Env.PyDict_New(m)
	a = m.M
	if a8 == 0 {
		s = 120
		t = H
		u = ae
		v = A
		w = aE
		goto d
	}
	jE = 120
	jF = m.G1
	sK = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[42])))
	sL = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[65])))
	sM = m.Env.PyDict_SetItem(m, a8, sK, sL)
	a = m.M
	if !(0 <= sM) {
		e = a8
		f = jE
		g = H
		h = ae
		i = 0
		j = A
		k = aE
		goto b
	}
	cw = m.G1
	sN = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[72])))
	sO = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[32])))
	sP = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[1])))
	sQ = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[73])))
	aR = Fn2180(m, cw+665520, sN, sO, sP, sQ)
	a = m.M
	if aR == 0 {
		e = a8
		f = jE
		g = H
		h = ae
		i = 0
		j = A
		k = aE
		goto b
	}
	sR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	sS = m.Env.PyList_Append(m, aE, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+76)) = a8
	cx = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cx {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cx + 1
	if cx == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cx
	if cx != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
E:
	sT = *(*int32)(unsafe.Add(a, uint32(H)+4))
	sU = m.G9
	sV = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(sV)+uint32(_consts[41])))
	if sT != sU {
		goto dI
	}
	sW = m.Env.PyDict_SetItem(m, H, jG, aR)
	a = m.M
	jH = sW
dJ:
	if 0 <= jH {
		goto dK
	}
	l = 120
	n = H
	o = ae
	p = aR
	q = A
	r = aE
	goto c
dI:
	sX = m.Env.PyObject_SetItem(m, H, jG, aR)
	a = m.M
	jH = sX
	goto dJ
dK:
	jI = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < jI {
		goto bg
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = jJ
	if jJ != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bg:
	sY = m.G1
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[70])))
	bs = Fn2179(m, ae, sZ, A, H)
	a = m.M
	if bs == 0 {
		s = 112
		t = H
		u = ae
		v = A
		w = aE
		goto d
	}
	s0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bs)
	a = m.M
	Fn2181(m, aE, bs)
	a = m.M
	jK = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jK {
		goto bh
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = jL
	if jL != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bh:
	jM = 0
	jN = m.G1
	s1 = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[1])))
	s2 = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[70])))
	s3 = m.Env.PyDict_SetItem(m, s1, s2, bs)
	a = m.M
	if !(jM <= s3) {
		l = 112
		n = H
		o = ae
		p = bs
		q = A
		r = jM
		goto c
	}
	jO = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < jO {
		goto bi
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = jP
	if jP != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bi:
	jQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jQ {
		goto bj
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = jR
	if jR != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bj:
	jS = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < jS {
		goto bk
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = jT
	if jT != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bk:
	jU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jU {
		goto bl
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jV
	if jV != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bl:
	s4 = m.G48
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s5
	T = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if T == 0 {
		c = 1
		d = 126
		goto a
	}
	jW = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jW {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = jW + 1
dL:
	as = Fn2176(m, T)
	a = m.M
	if as == 0 {
		nK = 126
		ey = T
		goto ae
	}
	jX = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jX {
		goto bm
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = jY
	if jY != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bm:
	jZ = 0
	j0 = 126
	aS = Fn2177(m, as)
	a = m.M
	if aS == 0 {
		s = j0
		t = as
		u = 0
		v = T
		w = jZ
		goto d
	}
	d2 = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[74])))
	s6 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[32])))
	s7 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[75])))
	a9 = Fn2178(m, aS, as, j1, j1, s6, s7)
	a = m.M
	if a9 == 0 {
		s = j0
		t = as
		u = aS
		v = T
		w = jZ
		goto d
	}
	if as == T {
		goto dM
	}
	j2 = 0
	s8 = m.G1
	s9 = m.Env.PyDict_SetItemString(m, a9, s8+104136, T)
	a = m.M
	if !(j2 <= s9) {
		l = 126
		n = as
		o = aS
		p = a9
		q = T
		r = j2
		goto c
	}
dM:
	j3 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < j3 {
		goto bn
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = j4
	if j4 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bn:
	j5 = 126
	ta = m.G1
	tb = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[74])))
	bI = Fn2179(m, aS, tb, as, a9)
	a = m.M
	if bI == 0 {
		cD = j5
		cE = as
		cF = aS
		cG = a9
		goto k
	}
	tc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bI)
	a = m.M
	j6 = 0
	j7 = m.G1
	td = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[1])))
	te = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[74])))
	tf = m.Env.PyDict_SetItem(m, td, te, bI)
	a = m.M
	if tf < j6 {
		l = j5
		n = as
		o = aS
		p = a9
		q = bI
		r = j6
		goto c
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < j8 {
		goto bo
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = j9
	if j9 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
bo:
	ka = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ka {
		goto bp
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = kb
	if kb != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bp:
	kc = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < kc {
		goto bq
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = kd
	if kd != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bq:
	ke = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ke {
		goto br
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = kf
	if kf != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
br:
	tg = m.G11
	th = *(*int32)(unsafe.Add(a, uint32(tg)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = th
	U = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if U == 0 {
		c = 1
		d = 133
		goto a
	}
	kg = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < kg {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = kg + 1
dN:
	at = Fn2176(m, U)
	a = m.M
	if at == 0 {
		ew = 133
		dh = U
		ex = 0
		goto y
	}
	kh = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < kh {
		goto bs
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ki
	if ki != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bs:
	cy = 133
	kj = 0
	aT = Fn2177(m, at)
	a = m.M
	if aT == 0 {
		kk = 0
		l = cy
		n = U
		o = kk
		p = at
		q = kk
		r = kj
		goto c
	}
	d3 = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[76])))
	ti = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[32])))
	tj = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[77])))
	ba = Fn2178(m, aT, at, kl, kl, ti, tj)
	a = m.M
	if ba == 0 {
		l = cy
		n = U
		o = aT
		p = at
		q = 0
		r = kj
		goto c
	}
	if at == U {
		goto dO
	}
	km = 0
	tk = m.G1
	tl = m.Env.PyDict_SetItemString(m, ba, tk+104136, U)
	a = m.M
	if !(km <= tl) {
		l = cy
		n = U
		o = aT
		p = at
		q = ba
		r = km
		goto c
	}
dO:
	kn = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < kn {
		goto bt
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ko
	if ko != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bt:
	tm = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[76])))
	bJ = Fn2179(m, aT, tn, at, ba)
	a = m.M
	if bJ == 0 {
		kp = 0
		l = cy
		n = kp
		o = aT
		p = at
		q = ba
		r = kp
		goto c
	}
	to = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bJ)
	a = m.M
	kq = 0
	kr = m.G1
	tp = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[1])))
	tq = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[76])))
	tr = m.Env.PyDict_SetItem(m, tp, tq, bJ)
	a = m.M
	if !(kq <= tr) {
		l = cy
		n = bJ
		o = aT
		p = at
		q = ba
		r = kq
		goto c
	}
	ks = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ks {
		goto bu
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = kt
	if kt != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
bu:
	ku = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ku {
		goto bv
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = kv
	if kv != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bv:
	kw = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < kw {
		goto bw
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = kx
	if kx != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bw:
	ky = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ky {
		goto bx
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = kz
	if kz != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bx:
	ts = m.G6
	tt = *(*int32)(unsafe.Add(a, uint32(ts)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tt
	V = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if V == 0 {
		c = 1
		d = 137
		goto a
	}
	kA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < kA {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = kA + 1
dP:
	de = 137
	au = Fn2176(m, V)
	a = m.M
	if au == 0 {
		nI = de
		eu = V
		goto af
	}
	kB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < kB {
		goto by
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = kC
	if kC != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
by:
	kD = 0
	aU = Fn2177(m, au)
	a = m.M
	if aU == 0 {
		kE = 0
		l = de
		n = kE
		o = kE
		p = V
		q = au
		r = kD
		goto c
	}
	d4 = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[78])))
	tu = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[32])))
	tv = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[79])))
	bb = Fn2178(m, aU, au, kF, kF, tu, tv)
	a = m.M
	if bb == 0 {
		l = de
		n = 0
		o = aU
		p = V
		q = au
		r = kD
		goto c
	}
	if au == V {
		goto dQ
	}
	kG = 0
	tw = m.G1
	tx = m.Env.PyDict_SetItemString(m, bb, tw+104136, V)
	a = m.M
	if tx < kG {
		l = de
		n = bb
		o = aU
		p = V
		q = au
		r = kG
		goto c
	}
dQ:
	kH = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < kH {
		goto bz
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = kI
	if kI != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bz:
	ty = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[78])))
	bK = Fn2179(m, aU, tz, au, bb)
	a = m.M
	if bK == 0 {
		s = 137
		t = bb
		u = aU
		v = au
		w = 0
		goto d
	}
	tA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bK)
	a = m.M
	kJ = 0
	kK = m.G1
	tB = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[1])))
	tC = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[78])))
	tD = m.Env.PyDict_SetItem(m, tB, tC, bK)
	a = m.M
	if !(kJ <= tD) {
		l = 137
		n = bb
		o = aU
		p = bK
		q = au
		r = kJ
		goto c
	}
	kL = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < kL {
		goto bA
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = kM
	if kM != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
bA:
	kN = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < kN {
		goto bB
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = kO
	if kO != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bB:
	kP = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < kP {
		goto bC
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = kQ
	if kQ != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bC:
	kR = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < kR {
		goto bD
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = kS
	if kS != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bD:
	tE = m.G6
	tF = *(*int32)(unsafe.Add(a, uint32(tE)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tF
	W = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if W == 0 {
		c = 1
		d = 147
		goto a
	}
	kT = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < kT {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = kT + 1
dR:
	I = Fn2176(m, W)
	a = m.M
	if I == 0 {
		nK = 147
		ey = W
		goto ae
	}
	kU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < kU {
		goto bE
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = kV
	if kV != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bE:
	kW = 0
	kX = 147
	al = Fn2177(m, I)
	a = m.M
	if al == 0 {
		s = kX
		t = I
		u = 0
		v = W
		w = kW
		goto d
	}
	d5 = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[80])))
	tG = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[32])))
	tH = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[81])))
	X = Fn2178(m, al, I, kY, kY, tG, tH)
	a = m.M
	if X == 0 {
		s = kX
		t = I
		u = al
		v = W
		w = kW
		goto d
	}
	if I == W {
		goto dS
	}
	kZ = 0
	tI = m.G1
	tJ = m.Env.PyDict_SetItemString(m, X, tI+104136, W)
	a = m.M
	if !(kZ <= tJ) {
		l = 147
		n = I
		o = al
		p = X
		q = W
		r = kZ
		goto c
	}
dS:
	k0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < k0 {
		goto bF
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = k1
	if k1 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bF:
	k2 = 147
	d6 = 0
	aV = m.Env.PyList_New(m, d6)
	a = m.M
	if aV == 0 {
		l = k2
		n = I
		o = al
		p = X
		q = 0
		r = d6
		goto c
	}
	bt = m.Env.PyDict_New(m)
	a = m.M
	if bt == 0 {
		l = 153
		n = I
		o = al
		p = X
		q = aV
		r = d6
		goto c
	}
	k3 = m.G1
	tK = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[42])))
	tL = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[65])))
	tM = m.Env.PyDict_SetItem(m, bt, tK, tL)
	a = m.M
	if tM < 0 {
		goto ag
	}
	cz = m.G1
	tN = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[82])))
	tO = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[32])))
	tP = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[1])))
	tQ = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[83])))
	aW = Fn2180(m, cz+665536, tN, tO, tP, tQ)
	a = m.M
	if aW == 0 {
		goto ag
	}
	tR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	tS = m.Env.PyList_Append(m, aV, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+76)) = bt
	cA = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cA {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cA + 1
	if cA == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cA
	if cA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
F:
	tT = *(*int32)(unsafe.Add(a, uint32(X)+4))
	tU = m.G9
	tV = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[41])))
	if tT != tU {
		goto dT
	}
	tW = m.Env.PyDict_SetItem(m, X, k4, aW)
	a = m.M
	k5 = tW
dU:
	k6 = 0
	if k6 <= k5 {
		goto dV
	}
	e = aW
	f = 153
	g = I
	h = al
	i = X
	j = aV
	k = k6
	goto b
dT:
	tX = m.Env.PyObject_SetItem(m, X, k4, aW)
	a = m.M
	k5 = tX
	goto dU
dV:
	k7 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < k7 {
		goto bG
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = k8
	if k8 != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bG:
	tY = m.G1
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)+uint32(_consts[80])))
	bu = Fn2179(m, al, tZ, I, X)
	a = m.M
	if bu == 0 {
		l = k2
		n = I
		o = al
		p = X
		q = aV
		r = 0
		goto c
	}
	t0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bu)
	a = m.M
	Fn2181(m, aV, bu)
	a = m.M
	k9 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < k9 {
		goto bH
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = la
	if la != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bH:
	lb = 0
	lc = m.G1
	t1 = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[1])))
	t2 = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[80])))
	t3 = m.Env.PyDict_SetItem(m, t1, t2, bu)
	a = m.M
	if !(lb <= t3) {
		e = bu
		f = 147
		g = I
		h = al
		i = X
		j = lb
		k = 0
		goto b
	}
	ld = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ld {
		goto bI
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = le
	if le != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bI:
	lf = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < lf {
		goto bJ
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = lg
	if lg != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bJ:
	lh = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < lh {
		goto bK
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = li
	if li != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bK:
	lj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < lj {
		goto bL
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = lk
	if lk != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bL:
	t4 = m.G11
	t5 = *(*int32)(unsafe.Add(a, uint32(t4)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t5
	Y = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if Y == 0 {
		c = 1
		d = 159
		goto a
	}
	ll = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ll {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ll + 1
dW:
	aF = Fn2176(m, Y)
	a = m.M
	if aF == 0 {
		ew = 159
		dh = Y
		ex = 0
		goto y
	}
	lm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < lm {
		goto bM
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ln
	if ln != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bM:
	lo = 159
	d7 = 0
	bv = Fn2177(m, aF)
	a = m.M
	if bv == d7 {
		nD = lo
		nE = Y
		nF = aF
		nG = d7
		goto bN
	}
	d8 = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[84])))
	t6 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[32])))
	t7 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[85])))
	bL = Fn2178(m, bv, aF, lp, lp, t6, t7)
	a = m.M
	if bL != 0 {
		goto dX
	}
	l = lo
	n = Y
	o = bv
	p = aF
	q = d7
	r = 0
	goto c
bN:
	bh = nD
	bi = nE
	bj = nF
	bk = nG
	goto h
dX:
	if aF == Y {
		goto bO
	}
	lq = 0
	t8 = m.G1
	t9 = m.Env.PyDict_SetItemString(m, bL, t8+104136, Y)
	a = m.M
	if lq <= t9 {
		goto bO
	}
	d9 = 159
	ea = Y
	eb = lq
bP:
	e = bL
	f = d9
	g = ea
	h = bv
	i = aF
	j = eb
	k = 0
	goto b
dY:
	lx = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < lx {
		goto bQ
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = ly
	if ly != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
bQ:
	lz = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < lz {
		goto bR
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = lA
	if lA != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
bR:
	lB = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < lB {
		goto bS
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = lC
	if lC != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bS:
	lD = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < lD {
		goto bT
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = lE
	if lE != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bT:
	ug = m.G1
	uh = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[84])))
	b8 = Fn2174(m, uh)
	a = m.M
	if b8 != 0 {
		goto dZ
	}
	c = 1
	d = 166
	goto a
bO:
	lr = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < lr {
		goto bU
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ls
	if ls != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bU:
	lt = 159
	ua = m.G1
	ub = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[84])))
	bM = Fn2179(m, bv, ub, aF, bL)
	a = m.M
	if bM == 0 {
		lu = 0
		d9 = lt
		ea = lu
		eb = lu
		goto bP
	}
	uc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bM)
	a = m.M
	lv = 0
	lw = m.G1
	ud = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[1])))
	ue = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[84])))
	uf = m.Env.PyDict_SetItem(m, ud, ue, bM)
	a = m.M
	if lv <= uf {
		goto dY
	}
	d9 = lt
	ea = bM
	eb = lv
	goto bP
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b8
	lF = 166
	lG = 0
	J = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if J == 0 {
		bh = lF
		bi = lG
		bj = b8
		bk = 0
		goto h
	}
	lH = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < lH {
		goto bV
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = lI
	if lI != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
bV:
	lJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < lJ {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = lJ + 1
d0:
	av = Fn2176(m, J)
	a = m.M
	if av == 0 {
		cD = lF
		cE = lG
		cF = J
		cG = J
		goto k
	}
	lK = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < lK {
		goto bW
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = lL
	if lL != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bW:
	cB = 166
	lM = 0
	aX = Fn2177(m, av)
	a = m.M
	if aX != 0 {
		goto d1
	}
	ep = av
	eq = cB
	er = J
	es = 0
	et = lM
bX:
	nC = 0
	e = ep
	f = eq
	g = nC
	h = er
	i = es
	j = et
	k = nC
	goto b
d1:
	ec = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[86])))
	ui = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[32])))
	uj = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[87])))
	bc = Fn2178(m, aX, av, lN, lN, ui, uj)
	a = m.M
	if bc == 0 {
		ep = av
		eq = cB
		er = J
		es = aX
		et = lM
		goto bX
	}
	if av == J {
		goto d2
	}
	lO = 0
	uk = m.G1
	ul = m.Env.PyDict_SetItemString(m, bc, uk+104136, J)
	a = m.M
	if !(lO <= ul) {
		e = av
		f = cB
		g = bc
		h = J
		i = aX
		j = lO
		k = 0
		goto b
	}
d2:
	lP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < lP {
		goto bY
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = lQ
	if lQ != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bY:
	um = m.G1
	un = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[86])))
	bN = Fn2179(m, aX, un, av, bc)
	a = m.M
	if bN == 0 {
		cb = av
		cc = cB
		cd = bc
		ce = aX
		goto j
	}
	uo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bN)
	a = m.M
	lR = 0
	lS = m.G1
	up = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[1])))
	uq = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[86])))
	ur = m.Env.PyDict_SetItem(m, up, uq, bN)
	a = m.M
	if !(lR <= ur) {
		e = av
		f = cB
		g = bc
		h = bN
		i = aX
		j = lR
		k = 0
		goto b
	}
	lT = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < lT {
		goto bZ
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = lU
	if lU != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
bZ:
	lV = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < lV {
		goto b0
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = lW
	if lW != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
b0:
	lX = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < lX {
		goto b1
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = lY
	if lY != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
b1:
	lZ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < lZ {
		goto b2
	}
	l1 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = l1
	if l1 != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
b2:
	us = m.G11
	ut = *(*int32)(unsafe.Add(a, uint32(us)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ut
	K = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if K == 0 {
		c = 1
		d = 173
		goto a
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < l2 {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = l2 + 1
d3:
	df = 173
	aw = Fn2176(m, K)
	a = m.M
	if aw == 0 {
		l3 = 0
		af = K
		ag = df
		ah = l3
		ai = K
		aj = l3
		goto e
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < l4 {
		goto b3
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = l5
	if l5 != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
b3:
	ed = 0
	aY = Fn2177(m, aw)
	a = m.M
	if aY == ed {
		dp = K
		dq = df
		dr = aw
		ds = ed
		goto n
	}
	ee = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[88])))
	uu = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[32])))
	uv = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[89])))
	bd = Fn2178(m, aY, aw, l6, l6, uu, uv)
	a = m.M
	if bd == 0 {
		af = K
		ag = df
		ah = aw
		ai = aY
		aj = ed
		goto e
	}
	if aw == K {
		goto d4
	}
	l7 = 0
	uw = m.G1
	ux = m.Env.PyDict_SetItemString(m, bd, uw+104136, K)
	a = m.M
	if !(l7 <= ux) {
		e = K
		f = df
		g = aw
		h = bd
		i = aY
		j = l7
		k = 0
		goto b
	}
d4:
	l8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < l8 {
		goto b4
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = l9
	if l9 != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
b4:
	uy = m.G1
	uz = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[88])))
	bO = Fn2179(m, aY, uz, aw, bd)
	a = m.M
	if bO == 0 {
		cD = 173
		cE = aw
		cF = bd
		cG = aY
		goto k
	}
	uA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bO)
	a = m.M
	ma = 0
	mb = m.G1
	uB = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[1])))
	uC = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[88])))
	uD = m.Env.PyDict_SetItem(m, uB, uC, bO)
	a = m.M
	if !(ma <= uD) {
		e = bO
		f = 173
		g = aw
		h = bd
		i = aY
		j = ma
		k = 0
		goto b
	}
	mc = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < mc {
		goto b5
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = md
	if md != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
b5:
	me = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < me {
		goto b6
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = mf
	if mf != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
b6:
	mg = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < mg {
		goto b7
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = mh
	if mh != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
b7:
	mi = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < mi {
		goto b8
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = mj
	if mj != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
b8:
	uE = m.G11
	uF = *(*int32)(unsafe.Add(a, uint32(uE)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = uF
	L = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if L == 0 {
		c = 1
		d = 180
		goto a
	}
	mk = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < mk {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = mk + 1
d5:
	ax = Fn2176(m, L)
	a = m.M
	if ax == 0 {
		bh = 180
		bi = L
		bj = L
		bk = 0
		goto h
	}
	ml = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ml {
		goto b9
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = mm
	if mm != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
b9:
	aZ = Fn2177(m, ax)
	a = m.M
	if aZ == 0 {
		mn = 0
		s = 180
		t = L
		u = ax
		v = mn
		w = mn
		goto d
	}
	ef = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[90])))
	uG = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[32])))
	uH = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[91])))
	be = Fn2178(m, aZ, ax, mo, mo, uG, uH)
	a = m.M
	if be == 0 {
		cD = 180
		cE = L
		cF = ax
		cG = aZ
		goto k
	}
	if ax == L {
		goto d6
	}
	mp = 0
	uI = m.G1
	uJ = m.Env.PyDict_SetItemString(m, be, uI+104136, L)
	a = m.M
	if !(mp <= uJ) {
		e = be
		f = 180
		g = L
		h = ax
		i = aZ
		j = mp
		k = 0
		goto b
	}
d6:
	mq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < mq {
		goto ca
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = mr
	if mr != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ca:
	ms = 180
	uK = m.G1
	uL = *(*int32)(unsafe.Add(a, uint32(uK)+uint32(_consts[90])))
	bP = Fn2179(m, aZ, uL, ax, be)
	a = m.M
	if bP == 0 {
		eB = be
		eC = ms
		eD = 0
		eE = ax
		eF = aZ
		goto x
	}
	uM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bP)
	a = m.M
	mt = 0
	mu = m.G1
	uN = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[1])))
	uO = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[90])))
	uP = m.Env.PyDict_SetItem(m, uN, uO, bP)
	a = m.M
	if !(mt <= uP) {
		e = be
		f = ms
		g = bP
		h = ax
		i = aZ
		j = mt
		k = 0
		goto b
	}
	mv = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < mv {
		goto cb
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = mw
	if mw != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
cb:
	mx = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < mx {
		goto cc
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = my
	if my != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
cc:
	mz = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < mz {
		goto cd
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = mA
	if mA != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
cd:
	mB = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < mB {
		goto ce
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = mC
	if mC != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ce:
	uQ = m.G1
	uR = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[90])))
	b9 = Fn2174(m, uR)
	a = m.M
	if b9 == 0 {
		c = 1
		d = 187
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b9
	Z = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if Z == 0 {
		bY = 187
		bZ = b9
		goto m
	}
	mD = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < mD {
		goto cf
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = mE
	if mE != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
cf:
	mF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < mF {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = mF + 1
d7:
	ay = Fn2176(m, Z)
	a = m.M
	if ay == 0 {
		nI = 187
		eu = Z
		goto af
	}
	mG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < mG {
		goto cg
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = mH
	if mH != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
cg:
	cC = 187
	eg = 0
	a0 = Fn2177(m, ay)
	a = m.M
	if a0 == eg {
		eG = ay
		eH = cC
		eI = Z
		eJ = eg
		goto w
	}
	eh = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[92])))
	uS = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[32])))
	uT = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[93])))
	bf = Fn2178(m, a0, ay, mI, mI, uS, uT)
	a = m.M
	if bf == 0 {
		ep = ay
		eq = cC
		er = a0
		es = Z
		et = eg
		goto bX
	}
	if ay == Z {
		goto d8
	}
	mJ = 0
	uU = m.G1
	uV = m.Env.PyDict_SetItemString(m, bf, uU+104136, Z)
	a = m.M
	if !(mJ <= uV) {
		e = ay
		f = cC
		g = bf
		h = a0
		i = Z
		j = mJ
		k = 0
		goto b
	}
d8:
	mK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < mK {
		goto ch
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = mL
	if mL != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ch:
	uW = m.G1
	uX = *(*int32)(unsafe.Add(a, uint32(uW)+uint32(_consts[92])))
	bQ = Fn2179(m, a0, uX, ay, bf)
	a = m.M
	if bQ == 0 {
		nP = ay
		nQ = cC
		nR = bf
		nS = a0
		goto ab
	}
	uY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bQ)
	a = m.M
	mM = 0
	mN = m.G1
	uZ = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[1])))
	u0 = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[92])))
	u1 = m.Env.PyDict_SetItem(m, uZ, u0, bQ)
	a = m.M
	if !(mM <= u1) {
		e = ay
		f = cC
		g = bf
		h = a0
		i = bQ
		j = mM
		k = 0
		goto b
	}
	mO = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < mO {
		goto ci
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = mP
	if mP != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
ci:
	mQ = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < mQ {
		goto cj
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = mR
	if mR != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
cj:
	mS = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < mS {
		goto ck
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = mT
	if mT != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ck:
	mU = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < mU {
		goto cl
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = mV
	if mV != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
cl:
	u2 = m.G11
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u3
	aa = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aa == 0 {
		c = 1
		d = 194
		goto a
	}
	mW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < mW {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = mW + 1
d9:
	dg = 194
	az = Fn2176(m, aa)
	a = m.M
	if az == 0 {
		ez = aa
		nN = dg
		nO = 0
		goto ac
	}
	mX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < mX {
		goto cm
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = mY
	if mY != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
cm:
	ei = 0
	a1 = Fn2177(m, az)
	a = m.M
	if a1 == ei {
		dp = aa
		dq = dg
		dr = az
		ds = ei
		goto n
	}
	ej = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[94])))
	u4 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[32])))
	u5 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[95])))
	bg = Fn2178(m, a1, az, mZ, mZ, u4, u5)
	a = m.M
	if bg == 0 {
		m0 = 0
		e = aa
		f = dg
		g = az
		h = a1
		i = m0
		j = ei
		k = m0
		goto b
	}
	if az == aa {
		goto ea
	}
	m1 = 0
	u6 = m.G1
	u7 = m.Env.PyDict_SetItemString(m, bg, u6+104136, aa)
	a = m.M
	if !(m1 <= u7) {
		e = aa
		f = dg
		g = az
		h = a1
		i = bg
		j = m1
		k = 0
		goto b
	}
ea:
	m2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < m2 {
		goto cn
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = m3
	if m3 != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
cn:
	u8 = m.G1
	u9 = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[94])))
	bR = Fn2179(m, a1, u9, az, bg)
	a = m.M
	if bR == 0 {
		cD = 194
		cE = az
		cF = a1
		cG = bg
		goto k
	}
	va = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bR)
	a = m.M
	m4 = 0
	m5 = m.G1
	vb = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[1])))
	vc = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[94])))
	vd = m.Env.PyDict_SetItem(m, vb, vc, bR)
	a = m.M
	if !(m4 <= vd) {
		e = bR
		f = 194
		g = az
		h = a1
		i = bg
		j = m4
		k = 0
		goto b
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < m6 {
		goto co
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = m7
	if m7 != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
co:
	m8 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < m8 {
		goto cp
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = m9
	if m9 != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
cp:
	na = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < na {
		goto cq
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = nb
	if nb != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
cq:
	nc = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < nc {
		goto cr
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = nd
	if nd != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
cr:
	ve = m.G11
	vf = *(*int32)(unsafe.Add(a, uint32(ve)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vf
	ab = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if ab == 0 {
		c = 1
		d = 201
		goto a
	}
	ne = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ne {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ne + 1
eb:
	aG = Fn2176(m, ab)
	a = m.M
	if aG == 0 {
		ew = 201
		dh = ab
		ex = 0
		goto y
	}
	nf = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < nf {
		goto cs
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ng
	if ng != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
cs:
	nh = 201
	ek = 0
	bw = Fn2177(m, aG)
	a = m.M
	if bw == ek {
		nD = nh
		nE = ab
		nF = aG
		nG = ek
		goto bN
	}
	el = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[96])))
	vg = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[32])))
	vh = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[97])))
	bS = Fn2178(m, bw, aG, ni, ni, vg, vh)
	a = m.M
	if bS == 0 {
		l = nh
		n = ab
		o = bw
		p = aG
		q = ek
		r = 0
		goto c
	}
	if aG == ab {
		goto ct
	}
	nj = 0
	vi = m.G1
	vj = m.Env.PyDict_SetItemString(m, bS, vi+104136, ab)
	a = m.M
	if nj <= vj {
		goto ct
	}
	em = 201
	en = ab
	eo = nj
cu:
	e = bS
	f = em
	g = en
	h = bw
	i = aG
	j = eo
	k = 0
	goto b
ec:
	nq = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < nq {
		goto cv
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = nr
	if nr != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
cv:
	ns = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ns {
		goto cw
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = nt
	if nt != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
cw:
	nu = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < nu {
		goto cx
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = nv
	if nv != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
cx:
	nw = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < nw {
		goto cy
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = nx
	if nx != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
cy:
	ca = m.Env.PyDict_New(m)
	a = m.M
	if ca == 0 {
		goto f
	}
	ny = 0
	nz = m.G1
	vq = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[1])))
	vr = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[98])))
	vs = m.Env.PyDict_SetItem(m, vq, vr, ca)
	a = m.M
	if ny <= vs {
		goto ed
	}
	bh = 1
	bi = ny
	bj = ca
	bk = 0
	goto h
ct:
	nk = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < nk {
		goto cz
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = nl
	if nl != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
cz:
	nm = 201
	vk = m.G1
	vl = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[96])))
	bT = Fn2179(m, bw, vl, aG, bS)
	a = m.M
	if bT == 0 {
		nn = 0
		em = nm
		en = nn
		eo = nn
		goto cu
	}
	vm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bT)
	a = m.M
	no = 0
	np = m.G1
	vn = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[1])))
	vo = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[96])))
	vp = m.Env.PyDict_SetItem(m, vn, vo, bT)
	a = m.M
	if no <= vp {
		goto ec
	}
	em = nm
	en = bT
	eo = no
	goto cu
ed:
	nA = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < nA {
		goto g
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = nB
	if nB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	goto g
cE:
	vA = m.Env.PyErr_Occurred(m)
	a = m.M
	if vA != 0 {
		goto g
	}
	vB = m.G1
	vC = m.G3
	vD = *(*int32)(unsafe.Add(a, uint32(vC)))
	m.Env.PyErr_SetString(m, vD, vB+24044)
	a = m.M
	goto g
cG:
	on = 0
	goto cH
}
func Fn2740(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g == 0 {
		goto d
	}
	h = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, g, l2)
	a = m.M
	if h != 0 {
		b = h
		goto a
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == 0 {
		goto e
	}
	j = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, i, l2)
	a = m.M
	if j != 0 {
		b = j
		goto a
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k == 0 {
		goto f
	}
	l = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, k, l2)
	a = m.M
	if l != 0 {
		b = l
		goto a
	}
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n == 0 {
		goto g
	}
	o = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, n, l2)
	a = m.M
	if o != 0 {
		b = o
		goto a
	}
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if p == 0 {
		goto h
	}
	q = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, p, l2)
	a = m.M
	if q != 0 {
		b = q
		goto a
	}
h:
	b = 0
a:
	return b
}
func Fn11905(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, r3, b, gq, gr, r4, gs, r5, gt, r6, r7, t, eh, ei, w, r8 int32
	var ej, aB, r9, gu, ek, gv, el, gw, sa, gx, sb, cC, sc, sd, se, gy int32
	var gz, gA, sf, em, sg, sh, gB, gC, gD, si, en, d, bb, sj, sk, sl int32
	var sm, gE, sn, c, cD, so, gF, sp, eo, sq, bQ, gG, gH, sr, ss, st int32
	var cE, ep, eq, aC, su, gI, sv, gJ, sw, sx, T, er, gK, gL, sy, sz int32
	var bc, bR, gM, gN, es, et, gO, gP, ao, cF, aD, cG, gQ, sA, gR, gS int32
	var gT, gU, cH, sB, sC, gV, sD, gW, sE, sF, aE, cI, gX, gY, gZ, g0 int32
	var bd, sG, eu, cJ, sH, sI, sJ, g1, ap, sK, bS, g2, sL, sM, sN, ev int32
	var g3, sO, sP, sQ, g4, g5, g6, g7, cK, sR, ew, cL, sS, sT, sU, g8 int32
	var be, sV, sW, bT, g9, ha, sX, sY, sZ, hb, L, cM, hc, hd, he, hf int32
	var ex, hg, s0, hh, s1, hi, s2, s3, F, bf, ey, hj, s4, hk, s5, hl int32
	var s6, s7, aq, s8, hm, s9, hn, ta, tb, aF, tc, aG, ho, td, te, bU int32
	var hp, hq, hr, hs, ht, hu, hv, hw, ez, hx, hy, cN, hz, hA, hB, tf int32
	var eA, tg, bV, hC, hD, th, ti, tj, hE, ae, tk, hF, tl, hG, tm, tn int32
	var U, hH, eB, eC, hI, hJ, hK, to, tp, eD, bg, hL, hM, eE, eF, hN int32
	var hO, aH, cO, cP, tq, hP, bW, cQ, hQ, hR, hS, hT, eG, hU, hV, hW int32
	var tr, hX, ts, hY, tt, tu, tv, tw, hZ, bX, h0, h1, tx, h2, ty, h3 int32
	var tz, tA, eH, h4, tB, h5, tC, h6, tD, tE, aI, tF, tG, aJ, h7, tH int32
	var tI, h8, eI, h9, ia, ib, ic, id, ie, ig, eJ, ih, ii, ij, tJ, ik int32
	var tK, il, tL, tM, im, eK, in, tN, io, tO, ip, tP, tQ, N, iq, tR int32
	var tS, tT, tU, ir, is, it, iu, iv, eL, tV, iw, tW, ix, tX, tY, z int32
	var iy, cR, iz, iA, tZ, iB, t0, iC, t1, t2, cS, t3, ar, iD, t4, t5 int32
	var V, iE, iF, eM, iG, iH, iI, iJ, iK, iL, cT, eN, t6, t7, t8, t9 int32
	var iM, iN, iO, iP, iQ, eO, ua, iR, ub, iS, uc, ud, ue, uf, iT, iU int32
	var iV, ug, bY, iW, uh, ui, uj, eP, aK, uk, bZ, iX, ul, um, un, eQ int32
	var cU, iY, uo, up, iZ, uq, ur, i0, i1, i2, i3, i4, b0, eR, i5, i6 int32
	var eS, i7, i8, eT, us, ut, af, i9, ja, eU, jb, uu, jc, uv, jd, uw int32
	var ux, x, cV, je, jf, uy, jg, uz, jh, uA, uB, eV, uC, ji, uD, jj int32
	var uE, uF, aL, uG, uH, aM, jk, uI, uJ, b1, jl, jm, eW, jn, jo, jp int32
	var jq, jr, js, jt, ju, eX, jv, jw, eY, jx, eZ, aN, e0, uK, uL, uM int32
	var jy, uN, uO, jz, jA, jB, jC, jD, b2, jE, jF, jG, jH, e1, uP, uQ int32
	var uR, W, cW, jI, jJ, jK, jL, e2, jM, jN, jO, uS, jP, uT, jQ, uU int32
	var uV, O, b3, e3, jR, uW, jS, uX, jT, uY, uZ, aO, u0, jU, u1, jV int32
	var u2, u3, aP, u4, aQ, jW, u5, u6, b4, jX, jY, jZ, j0, j1, j2, j3 int32
	var j4, e4, j5, j6, cX, j7, j8, u7, u8, j9, u9, ka, va, vb, y, kb int32
	var kc, e5, kd, vc, ke, vd, kf, ve, vf, aR, vg, vh, kg, vi, kh, vj int32
	var vk, cY, vl, vm, aS, ki, vn, vo, b5, kj, kk, kl, km, e6, kn, ko int32
	var kp, kq, kr, ks, kt, vp, ku, vq, kv, e7, kw, kx, vr, e8, vs, b6 int32
	var ky, kz, vt, vu, vv, vw, vx, kA, ag, vy, kB, vz, kC, vA, vB, e9 int32
	var vC, fa, kD, kE, fb, vD, vE, fc, b7, kF, kG, fd, fe, ff, kH, kI int32
	var as, cZ, c0, vF, kJ, X, kK, kL, fg, kM, kN, fh, vG, vH, vI, vJ int32
	var vK, kO, kP, vL, kQ, kR, kS, P, vM, c1, vN, vO, c2, vP, vQ, vR int32
	var kT, Y, vS, c3, vT, vU, vV, vW, vX, kU, at, kV, vY, vZ, kW, v0 int32
	var v1, kX, kY, kZ, k0, k1, bh, v2, k2, k3, k4, k5, v3, v4, v5, k6 int32
	var Z, c4, k7, k8, k9, la, lb, v6, lc, ld, v7, le, v8, lf, v9, wa int32
	var aa, wb, b8, lg, lh, wc, li, wd, lj, we, wf, au, wg, wh, lk, wi int32
	var ll, wj, wk, aT, wl, wm, aU, lm, wn, wo, b9, ln, lo, lp, lq, lr int32
	var ls, lt, lu, fi, lv, lw, fj, lx, ly, wp, lz, wq, lA, lB, wr, c5 int32
	var ws, wt, c6, wu, wv, ww, lC, bi, wx, wy, wz, ca, lD, lE, wA, wB int32
	var wC, lF, ab, c7, lG, lH, lI, lJ, wD, lK, wE, lL, wF, lM, wG, wH int32
	var G, wI, lN, lO, wJ, lP, wK, lQ, wL, wM, av, wN, wO, lR, wP, lS int32
	var wQ, wR, aV, wS, wT, aw, lT, wU, wV, cb, lU, lV, lW, lX, lY, lZ int32
	var l3, l4, l5, fk, l6, l7, fl, l8, l9, ma, wW, mb, wX, mc, md, bj int32
	var bk, bl, A, B, c8, c9, da, me, mf, mg, db, mh, mi, mj, dc, mk int32
	var ml, cc, cd, ce, mm, dd, de, df, dg, dh, di, mn, dj, dk, dl, dm int32
	var mo, dn, do, dp, dq, mp, H, I, J, mq, mr, ms, fm, n, o, p int32
	var q, r, bm, mt, mu, wY, dr, aW, ax, wZ, mv, w0, w1, w2, w3, w4 int32
	var fn, mw, fo, mx, w5, my, fp, mz, w6, w7, fq, mA, fr, mB, w8, ac int32
	var mC, mD, w9, mE, xa, mF, xb, xc, Q, mG, xd, xe, xf, xg, mH, mI int32
	var ds, fs, mJ, bn, mK, bo, mL, ad, s, mM, xh, ft, xi, cf, mN, mO int32
	var xj, xk, xl, mP, ah, xm, mQ, xn, mR, xo, xp, u, mS, mT, xq, xr int32
	var xs, xt, mU, xu, mV, fu, mW, fv, fw, mX, mY, fx, mZ, xv, cg, m0 int32
	var fy, fz, m1, xw, m2, fA, bp, xx, xy, xz, dt, fB, m3, fC, m4, xA int32
	var m5, fD, m6, xB, m7, ch, fE, xC, du, m8, m9, dv, xD, xE, dw, na int32
	var nb, nc, nd, ne, nf, ci, ng, fF, nh, xF, ai, ni, nj, xG, nk, xH int32
	var nl, xI, xJ, nm, aX, xK, xL, xM, nn, no, np, dx, fG, xN, xO, xP int32
	var nq, nr, xQ, xR, R, ns, nt, nu, nv, nw, xS, xT, dy, nx, fH, ny int32
	var nz, nA, nB, nC, nD, nE, xU, nF, xV, xW, nG, xX, v, xY, aY, xZ int32
	var S, x0, x1, x2, cj, fI, fJ, nH, nI, fK, fL, nJ, fM, x3, fN, nK int32
	var x4, nL, fO, nM, fP, fQ, nN, nO, fR, nP, x5, K, dz, x6, x7, nQ int32
	var nR, fS, nS, x8, ck, nT, nU, aZ, x9, ya, yb, nV, nW, nX, dA, fT int32
	var yc, yd, ye, nY, nZ, yf, yg, aj, n0, n1, n2, n3, yh, yi, dB, n4 int32
	var n5, n6, n7, yj, yk, yl, ym, fU, a0, cl, n8, ak, fV, yn, n9, oa int32
	var fW, ob, cm, oc, fX, yo, yp, yq, od, fY, oe, yr, ay, of, og, a1 int32
	var ys, yt, yu, oh, oi, yv, yw, az, oj, ok, ol, yx, yy, dC, om, on int32
	var oo, op, oq, or, yz, os, yA, yB, dD, dE, ot, ou, yC, yD, yE, yF int32
	var yG, yH, bq, ov, fZ, br, bs, ow, ox, oy, dF, oz, oA, oB, oC, oD int32
	var oE, bt, dG, dH, yI, yJ, dI, oF, oG, oH, oI, oJ, oK, dJ, cn, oL int32
	var al, oM, yK, oN, oO, oP, f0, oQ, co, oR, f1, oS, bu, bv, f2, oT int32
	var oU, oV, dK, oW, oX, oY, oZ, o0, o1, bw, dL, dM, yL, yM, dN, o2 int32
	var o3, o4, o5, o6, o7, a2, o8, o9, pa, pb, pc, dO, pd, pe, pf, yN int32
	var pg, yO, ph, yP, yQ, yR, yS, pi, f3, a3, yT, yU, yV, pj, pk, pl int32
	var dP, f4, yW, yX, yY, pm, pn, yZ, y0, C, po, pp, pq, pr, ps, y1 int32
	var pt, y2, pu, y3, y4, a4, y5, a5, pv, y6, y7, dQ, pw, px, py, pz int32
	var pA, pB, pC, pD, pE, dR, f5, pF, pG, a6, y8, y9, za, pH, pI, pJ int32
	var dS, f6, zb, zc, zd, pK, pL, ze, zf, D, pM, pN, pO, f7, pP, zg int32
	var pQ, zh, pR, zi, zj, bx, pS, zk, zl, dT, pT, pU, pV, pW, pX, pY int32
	var f8, pZ, p0, p1, p2, p3, p4, dU, p5, p6, p7, dV, p8, p9, qa, dW int32
	var qb, qc, qd, dX, zm, qe, dY, dZ, qf, qg, qh, qi, qj, qk, ql, f9 int32
	var ga, gb, gc, gd, zn, qm, zo, qn, qo, ge, qp, gf, cp, cq, cr, qq int32
	var qr, qs, qt, qu, by, bz, bA, bB, bC, bD, cs, a7, qv, qw, qx, qy int32
	var qz, qA, qB, qC, qD, qE, qF, am, zp, zq, qG, qH, qI, gg, qJ, ct int32
	var qK, gh, qL, bE, bF, gi, qM, qN, qO, d0, qP, qQ, qR, qS, qT, qU int32
	var bG, d1, d2, zr, zs, d3, qV, qW, qX, qY, qZ, q0, aA, a8, gj, gk int32
	var bH, e, f, g, h, i, j, k, l, q1, d4, zt, d5, d6, q2, q3 int32
	var q4, q5, q6, q7, cu, a9, d7, q8, q9, ra, rb, rc, rd, re, rf, rg int32
	var d8, rh, ri, rj, d9, rk, rl, rm, an, zu, rn, zv, ro, rp, rq, gl int32
	var rr, cv, rs, gm, rt, bI, gn, bJ, zw, ru, zx, rv, rw, rx, ea, ry int32
	var rz, rA, rB, rC, rD, bK, eb, ec, zy, zz, ed, rE, rF, rG, rH, rI int32
	var rJ, ba, zA, ee, rK, zB, rL, zC, zD, cw, cx, cy, cz, cA, cB, ef int32
	var rM, rN, eg, rO, rP, rQ, bL, bM, bN, bO, gp, bP, rR, rS, rT, rU int32
	var rV, rW, rX, rY, rZ, r0, r1, r2 int32
	_, _, _, _, _ = xE, yJ, yM, zs, zz
	E = 0
	r3 = m.G0
	b = r3 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	gq = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < gq {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = gq + 1
dg:
	gr = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < gr {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = gr + 1
dh:
	r4 = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[99])))
	r5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gt = *(*int32)(unsafe.Add(a, uint32(r5)+72))
	if gt == 0 {
		goto di
	}
	r6 = m.T0[gt].(func(*base.Module, int32, int32) int32)(m, l1, gs)
	a = m.M
	t = r6
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	if t != 0 {
		goto dk
	}
	eh = 0
	cw = eh
	cx = l1
	cy = l2
	cz = eh
	cA = 293
	cB = eh
o:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ef == 0 {
		goto v
	}
	rM = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < rM {
		goto v
	}
	rN = rM + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = rN
	if rN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
v:
	eg = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if eg == 0 {
		goto w
	}
	rO = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < rO {
		goto w
	}
	rP = rO + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = rP
	if rP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
w:
	rQ = m.G1
	Fn11698(m, rQ+11358, cA, rQ+1643)
	a = m.M
	bL = cw
	bM = cx
	bN = cy
	bO = cz
	gp = 0
	bP = cB
a0:
	if t == 0 {
		goto x
	}
	rR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < rR {
		goto x
	}
	rS = rR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = rS
	if rS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	if bO == 0 {
		goto y
	}
	rT = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < rT {
		goto y
	}
	rU = rT + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = rU
	if rU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
y:
	if bP == 0 {
		goto z
	}
	rV = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < rV {
		goto z
	}
	rW = rV + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = rW
	if rW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
z:
	if bL == 0 {
		goto A
	}
	rX = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < rX {
		goto A
	}
	rY = rX + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = rY
	if rY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
A:
	if bM == 0 {
		goto B
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < rZ {
		goto B
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = r0
	if r0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
B:
	if bN == 0 {
		goto C
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < r1 {
		goto C
	}
	r2 = r1 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = r2
	if r2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
C:
	m.G0 = b + 96
	return gp
di:
	r7 = m.Env.PyObject_GetAttr(m, l1, gs)
	a = m.M
	t = r7
	goto dj
dk:
	ei = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	r8 = *(*int32)(unsafe.Add(a, uint32(w)+92))
	ej = r8
dl:
	aB = *(*int32)(unsafe.Add(a, uint32(ej)))
	if aB == 0 {
		goto dm
	}
	r9 = m.G5
	if aB != r9 {
		goto dn
	}
dm:
	gu = *(*int32)(unsafe.Add(a, uint32(ej)+4))
	if gu != 0 {
		ej = gu
		goto dl
	}
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ek
	gx = ek
do:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gx
	sb = m.G5
	cC = *(*int32)(unsafe.Add(a, uint32(t)))
	if l2 != sb {
		goto dp
	}
	if 1073741823 < cC {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cC + 1
dq:
	sc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = sc
	sd = m.G1
	se = *(*int32)(unsafe.Add(a, uint32(sd)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t
	gy = m.Env.PyObject_VectorcallMethod(m, se, b+48, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gz {
		em = gy
		goto dr
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gA
	if gA != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ds:
	sf = *(*int32)(unsafe.Add(a, uint32(b)+92))
	em = sf
dr:
	if em != 0 {
		d = em
		goto a1
	}
	bm = 298
dt:
	mt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = mt
	mu = *(*int32)(unsafe.Add(a, uint32(w)+88))
	wY = m.G22
	if mu != 0 {
		goto du
	}
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dr
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dr
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dr
	ad = mt
	s = dr
p:
	mM = m.G1
	xh = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[101])))
	ft = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[102])))
	xi = *(*int32)(unsafe.Add(a, uint32(ft)+12))
	cf = m.Env.X_PyDict_GetItem_KnownHash(m, xh, ft, xi)
	a = m.M
	if cf == 0 {
		goto dv
	}
	mN = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < mN {
		ah = cf
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = mN + 1
	ah = cf
a2:
	xm = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[103])))
	xn = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	mR = *(*int32)(unsafe.Add(a, uint32(xn)+72))
	if mR == 0 {
		goto dw
	}
	xo = m.T0[mR].(func(*base.Module, int32, int32) int32)(m, ah, mQ)
	a = m.M
	u = xo
dx:
	if u != 0 {
		goto dy
	}
	pa = ah
	pb = 308
	pc = 0
dz:
	dO = 0
	e = dO
	f = l2
	g = dO
	h = pa
	i = pb
	j = dO
	k = pc
	l = dO
a:
	q1 = *(*int32)(unsafe.Add(a, uint32(w)+92))
	d4 = *(*int32)(unsafe.Add(a, uint32(q1)))
	zt = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(q1))) = zt
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if d4 == 0 {
		goto D
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < q2 {
		goto D
	}
	q3 = q2 + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = q3
	if q3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
D:
	if d6 == 0 {
		goto E
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < q4 {
		goto E
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = q5
	if q5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
E:
	if d5 == 0 {
		goto F
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < q6 {
		goto F
	}
	q7 = q6 + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = q7
	if q7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
F:
	cu = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a9
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if d7 == a9 {
		goto G
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < q8 {
		goto G
	}
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = q9
	if q9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
G:
	ra = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ra
	if k == ra {
		goto H
	}
	rb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < rb {
		goto H
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = rc
	if rc != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	if h == 0 {
		goto I
	}
	rd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < rd {
		goto I
	}
	re = rd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = re
	if re != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	if l == 0 {
		goto J
	}
	rf = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < rf {
		goto J
	}
	rg = rf + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = rg
	if rg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if d8 == 0 {
		goto K
	}
	rh = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < rh {
		goto K
	}
	ri = rh + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = ri
	if ri != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
K:
	rj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = rj
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if d9 == rj {
		goto L
	}
	rk = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < rk {
		goto L
	}
	rl = rk + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = rl
	if rl != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
L:
	rm = *(*int32)(unsafe.Add(a, uint32(cu)+92))
	an = *(*int32)(unsafe.Add(a, uint32(rm)))
	zu = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(rm))) = zu
	rn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = rn
	if an == rn {
		goto dA
	}
	zv = m.G5
	if an != zv {
		goto dB
	}
dA:
	ro = 0
	if an == ro {
		goto M
	}
	rp = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < rp {
		goto M
	}
	rq = rp + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = rq
	if rq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
M:
	rt = 0
	bI = rt
	gn = ro
	bJ = rt
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gn
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bI
	Fn11877(m, cu, b+80, b+84, b+88)
	a = m.M
	zw = m.G5
	ru = *(*int32)(unsafe.Add(a, uint32(zw)))
	if 1073741823 < ru {
		goto dD
	}
	zx = m.G5
	*(*int32)(unsafe.Add(a, uint32(zx))) = ru + 1
dD:
	rv = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < rv {
		goto a3
	}
	rw = rv + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = rw
	if rw != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
a3:
	rx = *(*int32)(unsafe.Add(a, uint32(cu)+92))
	ea = *(*int32)(unsafe.Add(a, uint32(rx)))
	*(*int32)(unsafe.Add(a, uint32(rx))) = gn
	if ea == 0 {
		goto N
	}
	ry = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < ry {
		goto N
	}
	rz = ry + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = rz
	if rz != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
N:
	if bJ == 0 {
		goto O
	}
	rA = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < rA {
		goto O
	}
	rB = rA + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = rB
	if rB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
O:
	if bI == 0 {
		goto P
	}
	rC = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < rC {
		goto P
	}
	rD = rC + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = rD
	if rD != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
P:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+88))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ec == 0 {
		goto a4
	}
	zy = *(*int32)(unsafe.Add(a, uint32(ec)+20))
	if zy == bK {
		goto a4
	}
	zz = m.Env.PyException_SetTraceback(m, ec, bK)
	a = m.M
a4:
	ed = *(*int32)(unsafe.Add(a, uint32(cu)+88))
	*(*int32)(unsafe.Add(a, uint32(cu)+88)) = ec
	if ed == 0 {
		goto Q
	}
	rE = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < rE {
		goto Q
	}
	rF = rE + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = rF
	if rF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
Q:
	if eb == 0 {
		goto R
	}
	rG = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < rG {
		goto R
	}
	rH = rG + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = rH
	if rH != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
R:
	if bK == 0 {
		goto S
	}
	rI = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < rI {
		goto S
	}
	rJ = rI + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = rJ
	if rJ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
S:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ba
	zA = m.G5
	ee = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ee == ba {
		cw = e
		cx = zA
		cy = f
		cz = g
		cA = i
		cB = j
		goto o
	}
	rK = *(*int32)(unsafe.Add(a, uint32(ee)))
	zB = m.G5
	if 1073741823 < rK {
		cw = e
		cx = zB
		cy = f
		cz = g
		cA = i
		cB = j
		goto o
	}
	rL = rK + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = rL
	zC = m.G5
	if rL != 0 {
		cw = e
		cx = zC
		cy = f
		cz = g
		cA = i
		cB = j
		goto o
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
	zD = m.G5
	cw = e
	cx = zD
	cy = f
	cz = g
	cA = i
	cB = j
	goto o
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	gv = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gv {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = gv + 1
dE:
	el = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = el
	gw = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < gw {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(el))) = gw + 1
dF:
	sa = m.Env.PyException_GetTraceback(m, aB)
	a = m.M
	gx = sa
	goto do
T:
	bH = 0
	e = bH
	f = bH
	g = bH
	h = gj
	i = gk
	j = bH
	k = bH
	l = bH
	goto a
f:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a8
	gj = a8
	gk = aA
	goto T
U:
	cs = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a7
	if by == a7 {
		goto V
	}
	qv = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < qv {
		goto V
	}
	qw = qv + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = qw
	if qw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
V:
	if bA == 0 {
		goto W
	}
	qx = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < qx {
		goto W
	}
	qy = qx + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = qy
	if qy != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
W:
	if bz == 0 {
		goto X
	}
	qz = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < qz {
		goto X
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = qA
	if qA != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
X:
	if bC == 0 {
		goto Y
	}
	qB = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < qB {
		goto Y
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = qC
	if qC != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
Y:
	if bD == 0 {
		goto Z
	}
	qD = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < qD {
		goto Z
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = qE
	if qE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
Z:
	qF = *(*int32)(unsafe.Add(a, uint32(cs)+92))
	am = *(*int32)(unsafe.Add(a, uint32(qF)))
	zp = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(qF))) = zp
	if am == 0 {
		goto dG
	}
	zq = m.G5
	if am != zq {
		goto dH
	}
dG:
	qG = 0
	if am == qG {
		goto aa
	}
	qH = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < qH {
		goto aa
	}
	qI = qH + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = qI
	if qI != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aa:
	qL = 0
	bE = qL
	bF = qL
	gi = qG
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gi
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bF
	Fn11877(m, cs, b+44, b+40, b+36)
	a = m.M
	qM = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < qM {
		goto a5
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = qN
	if qN != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a5:
	qO = *(*int32)(unsafe.Add(a, uint32(cs)+92))
	d0 = *(*int32)(unsafe.Add(a, uint32(qO)))
	*(*int32)(unsafe.Add(a, uint32(qO))) = gi
	if d0 == 0 {
		goto ab
	}
	qP = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < qP {
		goto ab
	}
	qQ = qP + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = qQ
	if qQ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
ab:
	if bE == 0 {
		goto ac
	}
	qR = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < qR {
		goto ac
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = qS
	if qS != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
ac:
	if bF == 0 {
		goto ad
	}
	qT = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < qT {
		goto ad
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = qU
	if qU != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
ad:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+36))
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if d2 == 0 {
		goto a6
	}
	zr = *(*int32)(unsafe.Add(a, uint32(d2)+20))
	if zr == bG {
		goto a6
	}
	zs = m.Env.PyException_SetTraceback(m, d2, bG)
	a = m.M
a6:
	d3 = *(*int32)(unsafe.Add(a, uint32(cs)+88))
	*(*int32)(unsafe.Add(a, uint32(cs)+88)) = d2
	if d3 == 0 {
		goto ae
	}
	qV = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < qV {
		goto ae
	}
	qW = qV + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = qW
	if qW != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
ae:
	if d1 == 0 {
		goto af
	}
	qX = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < qX {
		goto af
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = qY
	if qY != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
af:
	if bG == 0 {
		aA = bB
		goto f
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < qZ {
		aA = bB
		goto f
	}
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = q0
	if q0 != 0 {
		aA = bB
		goto f
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	aA = bB
	goto f
a7:
	qu = 0
	by = qu
	bz = qq
	bA = qr
	bB = qs
	bC = qt
	bD = qu
	goto U
i:
	qq = cp
	qr = 0
	qs = cq
	qt = cr
	goto a7
a8:
	zn = m.G5
	qm = *(*int32)(unsafe.Add(a, uint32(zn)))
	if 1073741823 < qm {
		goto dJ
	}
	zo = m.G5
	*(*int32)(unsafe.Add(a, uint32(zo))) = qm + 1
dJ:
	qn = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < qn {
		goto a9
	}
	qo = qn + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = qo
	if qo != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
a9:
	ge = m.G5
	qp = *(*int32)(unsafe.Add(a, uint32(ge)))
	if qp <= 1073741823 {
		goto dK
	}
	bL = ga
	bM = ge
	bN = gb
	bO = gc
	gp = ge
	bP = gd
	goto a0
a1:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bb
	sj = m.G1
	sk = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[104])))
	sl = m.Env.PyObject_GetOptionalAttr(m, d, sk, b+48)
	a = m.M
	if sl != 0 {
		goto dL
	}
	sm = m.G5
	gE = *(*int32)(unsafe.Add(a, uint32(sm)))
	if 1073741823 < gE {
		goto dM
	}
	sn = m.G5
	*(*int32)(unsafe.Add(a, uint32(sn))) = gE + 1
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
dN:
	u7 = m.G5
	if d != u7 {
		goto dO
	}
	u8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[105])))
	u9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ka = *(*int32)(unsafe.Add(a, uint32(u9)+72))
	if ka == 0 {
		goto dP
	}
	va = m.T0[ka].(func(*base.Module, int32, int32) int32)(m, l1, j9)
	a = m.M
	y = va
dQ:
	kb = m.G5
	kc = 352
	if y != 0 {
		goto dR
	}
	e5 = 0
	e = bb
	f = l2
	g = kb
	h = e5
	i = kc
	j = kb
	k = e5
	l = e5
	goto a
dp:
	if 1073741823 < cC {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cC + 1
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l2
	sg = m.G1
	sh = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t
	gB = m.Env.PyObject_VectorcallMethod(m, sh, b+48, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gC {
		en = gB
		goto dT
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gD
	if gD != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
dU:
	si = *(*int32)(unsafe.Add(a, uint32(b)+92))
	en = si
dT:
	if en != 0 {
		d = en
		goto a1
	}
	bm = 300
	goto dt
b:
	e = 0
	f = l2
	g = d
	h = n
	i = o
	j = p
	k = q
	l = r
	goto a
ba:
	fm = 0
	n = fm
	o = mr
	p = ms
	q = fm
	r = fm
	goto b
d:
	mq = 0
	n = H
	o = I
	p = J
	q = mq
	r = mq
	goto b
q:
	mp = 0
	e = dn
	f = l2
	g = d
	h = do
	i = dp
	j = dq
	k = mp
	l = mp
	goto a
r:
	mo = 0
	e = dj
	f = l2
	g = d
	h = mo
	i = dk
	j = dl
	k = dm
	l = mo
	goto a
s:
	mn = 0
	e = df
	f = l2
	g = d
	h = mn
	i = dg
	j = dh
	k = mn
	l = di
	goto a
ag:
	e = bb
	f = l2
	g = dd
	h = 0
	i = kc
	j = dd
	k = de
	l = de
	goto a
bb:
	dn = bb
	do = 0
	dp = 353
	dq = mm
	goto q
j:
	dn = cc
	do = 0
	dp = cd
	dq = ce
	goto q
t:
	da = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if da == 0 {
		goto ah
	}
	me = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < me {
		goto ah
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = mf
	if mf != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
ah:
	mg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = mg
	db = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if db == mg {
		goto ai
	}
	mh = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < mh {
		goto ai
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = mi
	if mi != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
ai:
	mj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mj
	dc = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dc == mj {
		goto aj
	}
	mk = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < mk {
		goto aj
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = ml
	if ml != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	ga = c8
	gb = l2
	gc = d
	gd = c9
	goto a8
c:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	c8 = A
	c9 = B
	goto t
g:
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	A = bj
	B = bk
	goto c
dL:
	c = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	if c == 0 {
		cD = 0
		e = bb
		f = l2
		g = d
		h = cD
		i = 318
		j = cD
		k = cD
		l = cD
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	so = m.G5
	if c == so {
		goto dN
	}
	gF = m.G1
	sp = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[101])))
	eo = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[107])))
	sq = *(*int32)(unsafe.Add(a, uint32(eo)+12))
	bQ = m.Env.X_PyDict_GetItem_KnownHash(m, sp, eo, sq)
	a = m.M
	if bQ == 0 {
		goto dV
	}
	gG = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < gG {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = gG + 1
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bQ
	aC = bQ
dX:
	su = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[108])))
	sv = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(sv)+72))
	if gJ == 0 {
		goto dY
	}
	sw = m.T0[gJ].(func(*base.Module, int32, int32) int32)(m, aC, gI)
	a = m.M
	T = sw
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	er = 321
	if T == 0 {
		mr = er
		ms = c
		goto ba
	}
	gK = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gK {
		goto bc
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gL
	if gL != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	sy = *(*int32)(unsafe.Add(a, uint32(T)+4))
	sz = m.G43
	if sy == sz {
		goto d0
	}
	ao = 0
	cF = ei
	aD = T
	cG = -2147483647
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ao
	gQ = 0
	sA = Fn11686(m, aD, cF, cG, gQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = sA
	if ao == gQ {
		goto al
	}
	gR = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gR {
		goto al
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gS
	if gS != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
al:
	gT = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gT {
		goto bd
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gU
	if gU != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bd:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cH
	sB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if sB == cH {
		H = cH
		I = er
		J = c
		goto d
	}
	sC = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[105])))
	sD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gW = *(*int32)(unsafe.Add(a, uint32(sD)+72))
	if gW == 0 {
		goto d1
	}
	sE = m.T0[gW].(func(*base.Module, int32, int32) int32)(m, l1, gV)
	a = m.M
	aE = sE
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	if aE == 0 {
		H = cH
		I = er
		J = c
		goto d
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)+92))
	gX = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < gX {
		goto be
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = gY
	if gY != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	gZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gZ {
		goto bf
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = g0
	if g0 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	if cI == aE {
		goto d3
	}
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bd
	sG = m.G1
	eu = 323
	cJ = m.Env.PyObject_Repr(m, l1)
	a = m.M
	if cJ == bd {
		H = bd
		I = eu
		J = c
		goto d
	}
	sH = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[109])))
	sI = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	sJ = m.G17
	if sI == sJ {
		ap = cJ
		goto d4
	}
	g1 = Fn11876(m, cJ, sH)
	a = m.M
	if g1 == 0 {
		H = bd
		I = eu
		J = c
		goto d
	}
	ap = g1
d4:
	sK = m.G1
	bS = m.Env.PyObject_Repr(m, d)
	a = m.M
	if bS != 0 {
		goto d5
	}
	g2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g2
	g3 = g2
d6:
	jM = g3
	jN = 324
d7:
	n = jM
	o = jN
	p = c
	q = 0
	r = ap
	goto b
dV:
	gH = m.Env.PyErr_Occurred(m)
	a = m.M
	if gH == 0 {
		goto bg
	}
	sr = m.G11
	ss = *(*int32)(unsafe.Add(a, uint32(sr)))
	st = m.Env.PyErr_GivenExceptionMatches(m, gH, ss)
	a = m.M
	if st != 0 {
		goto d8
	}
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cE
	n = cE
	o = 321
	p = c
	q = cE
	r = cE
	goto b
bg:
	ep = Fn11701(m, eo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ep
	if ep != 0 {
		aC = ep
		goto dX
	}
	eq = 0
	n = eq
	o = 321
	p = c
	q = eq
	r = eq
	goto b
d8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bg
dY:
	sx = m.Env.PyObject_GetAttr(m, aC, gI)
	a = m.M
	T = sx
	goto dZ
d0:
	bc = *(*int32)(unsafe.Add(a, uint32(T)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(T)+12))
	gM = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < gM {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = gM + 1
d9:
	gN = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gN {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = gN + 1
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	es = 2
	et = b + 48
	gO = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gO {
		ao = bR
		cF = et
		aD = bc
		cG = es
		goto ak
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gP
	if gP != 0 {
		ao = bR
		cF = et
		aD = bc
		cG = es
		goto ak
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	ao = bR
	cF = et
	aD = bc
	cG = es
	goto ak
d1:
	sF = m.Env.PyObject_GetAttr(m, l1, gV)
	a = m.M
	aE = sF
	goto d2
eb:
	jO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jO
	uS = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[105])))
	uT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jQ = *(*int32)(unsafe.Add(a, uint32(uT)+72))
	if jQ == jO {
		goto ec
	}
	uU = m.T0[jQ].(func(*base.Module, int32, int32) int32)(m, l1, jP)
	a = m.M
	O = uU
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O
	b3 = 0
	e3 = 325
	if O == b3 {
		dn = W
		do = b3
		dp = e3
		dq = c
		goto q
	}
	jR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < jR {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = jR + 1
ee:
	uW = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(uW)+uint32(_consts[110])))
	uX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jT = *(*int32)(unsafe.Add(a, uint32(uX)+72))
	if jT == 0 {
		goto ef
	}
	uY = m.T0[jT].(func(*base.Module, int32, int32) int32)(m, l1, jS)
	a = m.M
	aO = uY
eg:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aO
	if aO == 0 {
		goto bh
	}
	u0 = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(u0)+uint32(_consts[111])))
	u1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jV = *(*int32)(unsafe.Add(a, uint32(u1)+72))
	if jV == 0 {
		goto eh
	}
	u2 = m.T0[jV].(func(*base.Module, int32, int32) int32)(m, l1, jU)
	a = m.M
	aP = u2
ei:
	if aP == 0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	u4 = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[112])))
	if aQ == 0 {
		e = W
		f = l2
		g = d
		h = b3
		i = e3
		j = c
		k = O
		l = aP
		goto a
	}
	jW = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < jW {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = jW + 1
ej:
	u5 = m.G1
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[113])))
	b4 = m.Env.PyObject_VectorcallMethod(m, u6, b, int32(-2147483645), aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b4
	jX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < jX {
		goto bi
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = jY
	if jY != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bi:
	jZ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < jZ {
		goto bj
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = j0
	if j0 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	j1 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < j1 {
		goto bk
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = j2
	if j2 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bk:
	j3 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < j3 {
		goto bl
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = j4
	if j4 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bl:
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	j5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < j5 {
		goto bm
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = j6
	if j6 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
bm:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cX
	if b4 == cX {
		e = W
		f = l2
		g = d
		h = b3
		i = e3
		j = c
		k = cX
		l = cX
		goto a
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < j7 {
		A = W
		B = c
		goto c
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = j8
	if j8 == 0 {
		bj = W
		bk = c
		bl = b4
		goto g
	}
	A = W
	B = c
	goto c
bn:
	e0 = m.G1
	uK = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = uK
	uL = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = uL
	uM = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = uM
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	jy = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aN
	uN = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	uO = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	jz = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	jA = 25
	jB = 31
	jC = 2
	jD = 7
	b2 = Fn11903(m, b+48, 5, uN+uO+46, jz<<(uint(jA)%32)>>(uint(jB)%32)+int32(uint32(jz)>>(uint(jC)%32))&jD|(jy<<(uint(jA)%32)>>(uint(jB)%32)+int32(uint32(jy)>>(uint(jC)%32))&jD))
	a = m.M
	if b2 == 0 {
		jM = bd
		jN = eu
		goto d7
	}
	jE = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < jE {
		goto bo
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = jF
	if jF != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bo:
	jG = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < jG {
		goto bp
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = jH
	if jH != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bp:
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b2
	uP = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b))) = uP
	uQ = m.G6
	uR = *(*int32)(unsafe.Add(a, uint32(uQ)))
	W = Fn11686(m, uR, b+4, -2147483647, e1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	cW = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cW == e1 {
		goto am
	}
	jI = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < jI {
		goto am
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = jJ
	if jJ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	jK = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < jK {
		goto bq
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = jL
	if jL != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
bq:
	if W != 0 {
		goto eb
	}
	e2 = 0
	n = e2
	o = 322
	p = c
	q = e2
	r = e2
	goto b
d3:
	sO = m.G31
	if c == sO {
		goto ek
	}
	sP = m.G30
	if c != sP {
		goto el
	}
ek:
	sQ = m.G31
	g7 = base.B2i32(c == sQ)
em:
	if g7 == 0 {
		goto en
	}
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cK
	if d != l1 {
		goto eo
	}
	sR = m.G1
	ew = 330
	cL = m.Env.PyObject_Repr(m, l1)
	a = m.M
	if cL == 0 {
		eB = ew
		eC = cK
		goto an
	}
	sS = *(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[109])))
	sT = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	sU = m.G17
	if sT == sU {
		be = cL
		goto ep
	}
	g8 = Fn11876(m, cL, sS)
	a = m.M
	if g8 == 0 {
		eB = ew
		eC = cK
		goto an
	}
	be = g8
ep:
	sV = m.G1
	sW = *(*int32)(unsafe.Add(a, uint32(sV)+uint32(_consts[117])))
	bT = m.Env.PyUnicode_Concat(m, sW, be)
	a = m.M
	if bT != 0 {
		goto eq
	}
	n = be
	o = ew
	p = c
	q = cK
	r = 0
	goto b
d5:
	sL = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[109])))
	sM = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	sN = m.G17
	if sM == sN {
		*(*int32)(unsafe.Add(a, uint32(b)+76)) = bS
		aN = bS
		goto bn
	}
	ev = Fn11876(m, bS, sL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ev
	if ev != 0 {
		aN = ev
		goto bn
	}
	g3 = bd
	goto d6
el:
	g4 = 0
	g5 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if g4 <= g5 {
		g7 = g5
		goto em
	}
	g6 = 0
	n = g4
	o = 327
	p = c
	q = g6
	r = g6
	goto b
br:
	eZ = 0
	n = eZ
	o = 334
	p = c
	q = eZ
	r = eZ
	goto b
en:
	ug = m.G1
	bY = m.Env.PyObject_Repr(m, l1)
	a = m.M
	if bY != 0 {
		goto er
	}
	iW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = iW
	eY = iW
bs:
	jx = 0
	n = eY
	o = 346
	p = c
	q = jx
	r = jx
	goto b
es:
	hJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hJ {
		goto bt
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hK
	if hK != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bt:
	to = *(*int32)(unsafe.Add(a, uint32(U)+4))
	tp = m.G43
	if to == tp {
		goto et
	}
	aH = U
	cO = -2147483646
	cP = ei
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	tq = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tq
	hP = 0
	bW = Fn11686(m, aH, cP, cO, hP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bW
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cQ == hP {
		goto ap
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < hQ {
		goto ap
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = hR
	if hR != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	hS = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hS {
		goto bu
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hT
	if hT != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bu:
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eG
	if bW == eG {
		H = eG
		I = hH
		J = c
		goto d
	}
	hU = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < hU {
		goto bv
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = hV
	if hV != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
bv:
	hW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hW
	tr = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[104])))
	ts = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(ts)+76))
	if hY == hW {
		goto eu
	}
	tt = m.G30
	tu = m.T0[hY].(func(*base.Module, int32, int32, int32) int32)(m, d, hX, tt)
	a = m.M
	hZ = tu
ev:
	bX = 0
	if bX <= hZ {
		goto ew
	}
	h0 = 0
	n = bX
	o = 335
	p = c
	q = h0
	r = h0
	goto b
an:
	hI = 0
	n = hI
	o = eB
	p = c
	q = eC
	r = hI
	goto b
eo:
	hB = m.G1
	tf = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[101])))
	eA = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[107])))
	tg = *(*int32)(unsafe.Add(a, uint32(eA)+12))
	bV = m.Env.X_PyDict_GetItem_KnownHash(m, tf, eA, tg)
	a = m.M
	if bV == 0 {
		goto ex
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hC {
		ae = bV
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = hC + 1
	ae = bV
bw:
	tk = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[118])))
	tl = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(tl)+72))
	if hG == 0 {
		goto ey
	}
	tm = m.T0[hG].(func(*base.Module, int32, int32) int32)(m, ae, hF)
	a = m.M
	U = tm
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	hH = 334
	if U != 0 {
		goto es
	}
	eB = hH
	eC = ae
	goto an
eq:
	g9 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < g9 {
		goto bx
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ha
	if ha != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bT
	sX = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sX
	sY = m.G6
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)))
	hb = 0
	L = Fn11686(m, sZ, b+52, -2147483647, hb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	cM = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cM == hb {
		goto aq
	}
	hc = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < hc {
		goto aq
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = hd
	if hd != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	he = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < he {
		goto by
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hf
	if hf != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
by:
	if L == 0 {
		ex = 0
		n = ex
		o = 329
		p = c
		q = ex
		r = ex
		goto b
	}
	hg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hg
	s0 = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[105])))
	s1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(s1)+72))
	if hi == hg {
		goto eA
	}
	s2 = m.T0[hi].(func(*base.Module, int32, int32) int32)(m, l1, hh)
	a = m.M
	F = s2
eB:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = F
	bf = 0
	ey = 331
	if F == bf {
		dj = L
		dk = ey
		dl = c
		dm = bf
		goto r
	}
	hj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hj {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = hj + 1
eC:
	s4 = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[110])))
	s5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(s5)+72))
	if hl == 0 {
		goto eD
	}
	s6 = m.T0[hl].(func(*base.Module, int32, int32) int32)(m, l1, hk)
	a = m.M
	aq = s6
eE:
	if aq != 0 {
		goto eF
	}
	e = L
	f = l2
	g = d
	h = 0
	i = 332
	j = c
	k = bf
	l = F
	goto a
eA:
	s3 = m.Env.PyObject_GetAttr(m, l1, hh)
	a = m.M
	F = s3
	goto eB
eD:
	s7 = m.Env.PyObject_GetAttr(m, l1, hk)
	a = m.M
	aq = s7
	goto eE
eF:
	s8 = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[111])))
	s9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(s9)+72))
	if hn == 0 {
		goto eG
	}
	ta = m.T0[hn].(func(*base.Module, int32, int32) int32)(m, l1, hm)
	a = m.M
	aF = ta
eH:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aF
	if aF != 0 {
		goto eI
	}
	e = L
	f = l2
	g = d
	h = aq
	i = 332
	j = c
	k = bf
	l = F
	goto a
eG:
	tb = m.Env.PyObject_GetAttr(m, l1, hm)
	a = m.M
	aF = tb
	goto eH
eI:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F
	tc = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[112])))
	if aG == 0 {
		e = L
		f = l2
		g = d
		h = aq
		i = ey
		j = c
		k = bf
		l = F
		goto a
	}
	ho = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ho {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = ho + 1
eJ:
	td = m.G1
	te = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[113])))
	bU = m.Env.PyObject_VectorcallMethod(m, te, b+48, int32(-2147483645), aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bU
	hp = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hp {
		goto bz
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hq
	if hq != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bz:
	hr = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hr {
		goto bA
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hs
	if hs != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bA:
	ht = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ht {
		goto bB
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = hu
	if hu != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	hv = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hv {
		goto bC
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = hw
	if hw != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bC:
	ez = *(*int32)(unsafe.Add(a, uint32(b)+92))
	hx = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < hx {
		goto bD
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = hy
	if hy != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
bD:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cN
	if bU == cN {
		e = L
		f = l2
		g = d
		h = cN
		i = ey
		j = c
		k = bf
		l = cN
		goto a
	}
	hz = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hz {
		A = L
		B = c
		goto c
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = hA
	if hA == 0 {
		bj = L
		bk = c
		bl = bU
		goto g
	}
	A = L
	B = c
	goto c
ex:
	hD = m.Env.PyErr_Occurred(m)
	a = m.M
	if hD == 0 {
		goto eK
	}
	th = m.G11
	ti = *(*int32)(unsafe.Add(a, uint32(th)))
	tj = m.Env.PyErr_GivenExceptionMatches(m, hD, ti)
	a = m.M
	if tj == 0 {
		goto br
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eK:
	hE = Fn11701(m, eA)
	a = m.M
	if hE == 0 {
		goto br
	}
	ae = hE
	goto bw
ey:
	tn = m.Env.PyObject_GetAttr(m, ae, hF)
	a = m.M
	U = tn
	goto ez
et:
	eD = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eD
	bg = *(*int32)(unsafe.Add(a, uint32(U)+8))
	hL = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < hL {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(eD))) = hL + 1
eL:
	hM = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hM {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = hM + 1
eM:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bg
	eE = 3
	eF = b + 48
	hN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hN {
		aH = bg
		cO = eE
		cP = eF
		goto ao
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hO
	if hO != 0 {
		aH = bg
		cO = eE
		cP = eF
		goto ao
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	aH = bg
	cO = eE
	cP = eF
	goto ao
eu:
	tv = m.G30
	tw = m.Env.PyObject_SetAttr(m, d, hX, tv)
	a = m.M
	hZ = tw
	goto ev
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	h1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h1 {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = h1 + 1
eN:
	tx = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[119])))
	ty = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h3 = *(*int32)(unsafe.Add(a, uint32(ty)+72))
	if h3 == 0 {
		goto eO
	}
	tz = m.T0[h3].(func(*base.Module, int32, int32) int32)(m, l1, h2)
	a = m.M
	eH = tz
eP:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eH
	h4 = 337
	if eH == 0 {
		H = bX
		I = h4
		J = c
		goto d
	}
	tB = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[111])))
	tC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h6 = *(*int32)(unsafe.Add(a, uint32(tC)+72))
	if h6 == 0 {
		goto eQ
	}
	tD = m.T0[h6].(func(*base.Module, int32, int32) int32)(m, l1, h5)
	a = m.M
	aI = tD
eR:
	if aI == 0 {
		H = bX
		I = h4
		J = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aI
	tF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = tF
	tG = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[112])))
	if aJ == 0 {
		ig = aI
		goto eS
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < h7 {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = h7 + 1
eT:
	tH = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[120])))
	h8 = m.Env.PyObject_VectorcallMethod(m, tI, b+48, int32(-2147483646), aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h8
	Fn11661(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	eI = *(*int32)(unsafe.Add(a, uint32(b)+92))
	h9 = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < h9 {
		goto bE
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = ia
	if ia != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ib = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ib {
		goto bF
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ic
	if ic != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bF:
	id = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < id {
		goto bG
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ie
	if ie != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bG:
	if h8 != 0 {
		goto eU
	}
	ig = 0
eS:
	n = bX
	o = 336
	p = c
	q = ig
	r = 0
	goto b
eO:
	tA = m.Env.PyObject_GetAttr(m, l1, h2)
	a = m.M
	eH = tA
	goto eP
eQ:
	tE = m.Env.PyObject_GetAttr(m, l1, h5)
	a = m.M
	aI = tE
	goto eR
eU:
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ih = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < ih {
		goto bH
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = ii
	if ii != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
bH:
	ij = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ij
	tJ = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[121])))
	tK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	il = *(*int32)(unsafe.Add(a, uint32(tK)+76))
	if il == ij {
		goto eV
	}
	tL = m.T0[il].(func(*base.Module, int32, int32, int32) int32)(m, l1, ik, d)
	a = m.M
	im = tL
eW:
	eK = 0
	if eK <= im {
		goto eX
	}
	in = 0
	n = eK
	o = 338
	p = c
	q = in
	r = in
	goto b
eV:
	tM = m.Env.PyObject_SetAttr(m, l1, ik, d)
	a = m.M
	im = tM
	goto eW
eX:
	tN = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[122])))
	tO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(tO)+72))
	if ip == 0 {
		goto eY
	}
	tP = m.T0[ip].(func(*base.Module, int32, int32) int32)(m, l1, io)
	a = m.M
	N = tP
eZ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	iq = 339
	if N == 0 {
		H = eK
		I = iq
		J = c
		goto d
	}
	tR = m.G31
	if N == tR {
		goto bI
	}
	tS = m.G30
	if N == tS {
		goto bI
	}
	tT = m.G5
	if N != tT {
		goto e0
	}
bI:
	tU = m.G31
	it = base.B2i32(N == tU)
e1:
	iu = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < iu {
		goto bJ
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = iv
	if iv != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bJ:
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eL
	if it == eL {
		c8 = eL
		c9 = c
		goto t
	}
	tV = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[121])))
	tW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ix = *(*int32)(unsafe.Add(a, uint32(tW)+72))
	if ix == 0 {
		goto e2
	}
	tX = m.T0[ix].(func(*base.Module, int32, int32) int32)(m, l1, iw)
	a = m.M
	z = tX
e3:
	iy = 0
	cR = 340
	if z != 0 {
		goto e4
	}
	iz = 0
	n = iz
	o = cR
	p = c
	q = iz
	r = iy
	goto b
eY:
	tQ = m.Env.PyObject_GetAttr(m, l1, io)
	a = m.M
	N = tQ
	goto eZ
e0:
	ir = 0
	is = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	if is < ir {
		H = ir
		I = iq
		J = c
		goto d
	}
	it = is
	goto e1
e2:
	tY = m.Env.PyObject_GetAttr(m, l1, iw)
	a = m.M
	z = tY
	goto e3
e4:
	iA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iA {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = iA + 1
e5:
	tZ = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[123])))
	t0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	iC = *(*int32)(unsafe.Add(a, uint32(t0)+72))
	if iC == 0 {
		goto e6
	}
	t1 = m.T0[iC].(func(*base.Module, int32, int32) int32)(m, l1, iB)
	a = m.M
	cS = t1
e7:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cS
	if cS != 0 {
		goto e8
	}
	cT = z
	eN = 341
bK:
	n = cT
	o = eN
	p = c
	q = cT
	r = iy
	goto b
e6:
	t2 = m.Env.PyObject_GetAttr(m, l1, iB)
	a = m.M
	cS = t2
	goto e7
e9:
	t6 = m.G31
	if V == t6 {
		goto bL
	}
	t7 = m.G30
	if V == t7 {
		goto bL
	}
	t8 = m.G5
	if V != t8 {
		goto fa
	}
bL:
	t9 = m.G31
	iO = base.B2i32(V == t9)
fb:
	iP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < iP {
		goto bM
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = iQ
	if iQ != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bM:
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eO
	if iO == eO {
		c8 = eO
		c9 = c
		goto t
	}
	ua = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[122])))
	ub = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	iS = *(*int32)(unsafe.Add(a, uint32(ub)+76))
	if iS == 0 {
		goto fc
	}
	uc = m.G30
	ud = m.T0[iS].(func(*base.Module, int32, int32, int32) int32)(m, l1, iR, uc)
	a = m.M
	iT = ud
fd:
	iU = 0
	if iT < iU {
		goto fe
	}
	c8 = 0
	c9 = c
	goto t
e8:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	t3 = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	if ar == 0 {
		cT = z
		eN = cR
		goto bK
	}
	iD = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < iD {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = iD + 1
ff:
	t4 = m.G1
	t5 = *(*int32)(unsafe.Add(a, uint32(t4)+uint32(_consts[125])))
	V = m.Env.PyObject_VectorcallMethod(m, t5, b+48, int32(-2147483647), ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	iE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iE {
		goto bN
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = iF
	if iF != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bN:
	eM = *(*int32)(unsafe.Add(a, uint32(b)+92))
	iG = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < iG {
		goto bO
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = iH
	if iH != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	iI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < iI {
		goto bP
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = iJ
	if iJ != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	iK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iK {
		goto bQ
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = iL
	if iL != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bQ:
	if V != 0 {
		goto e9
	}
	cT = 0
	eN = cR
	goto bK
fa:
	iM = 0
	iN = m.Env.PyObject_IsTrue(m, V)
	a = m.M
	if iN < iM {
		H = iM
		I = cR
		J = c
		goto d
	}
	iO = iN
	goto fb
fc:
	ue = m.G30
	uf = m.Env.PyObject_SetAttr(m, l1, iR, ue)
	a = m.M
	iT = uf
	goto fd
fe:
	iV = 0
	n = iU
	o = 342
	p = c
	q = iV
	r = iV
	goto b
er:
	uh = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[109])))
	ui = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	uj = m.G17
	if ui != uj {
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bY
	aK = bY
fh:
	uk = m.G1
	bZ = m.Env.PyObject_Repr(m, d)
	a = m.M
	if bZ != 0 {
		goto fi
	}
	iX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = iX
	eY = iX
	goto bs
bR:
	eY = 0
	goto bs
fg:
	eP = Fn11876(m, bY, uh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eP
	if eP == 0 {
		goto bR
	}
	aK = eP
	goto fh
fi:
	ul = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[109])))
	um = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	un = m.G17
	if um != un {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bZ
	cU = bZ
fk:
	iY = m.G1
	uo = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = uo
	up = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = up
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aK
	iZ = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cU
	uq = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	ur = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	i0 = *(*int32)(unsafe.Add(a, uint32(cU)+16))
	i1 = 25
	i2 = 31
	i3 = 2
	i4 = 7
	b0 = Fn11903(m, b+48, 4, uq+ur+51, i0<<(uint(i1)%32)>>(uint(i2)%32)+int32(uint32(i0)>>(uint(i3)%32))&i4|(iZ<<(uint(i1)%32)>>(uint(i2)%32)+int32(uint32(iZ)>>(uint(i3)%32))&i4))
	a = m.M
	if b0 != 0 {
		goto fl
	}
	eR = 0
	n = eR
	o = 345
	p = c
	q = eR
	r = eR
	goto b
fj:
	eQ = Fn11876(m, bZ, ul)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eQ
	if eQ == 0 {
		goto bR
	}
	cU = eQ
	goto fk
fl:
	i5 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < i5 {
		goto bS
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = i6
	if i6 != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	eS = *(*int32)(unsafe.Add(a, uint32(b)+92))
	i7 = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < i7 {
		goto bT
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = i8
	if i8 != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
bT:
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eT
	*(*int32)(unsafe.Add(a, uint32(b))) = eT
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b0
	us = m.G6
	ut = *(*int32)(unsafe.Add(a, uint32(us)))
	af = Fn11686(m, ut, b+4, -2147483647, eT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	i9 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < i9 {
		goto bU
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = ja
	if ja != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
bU:
	if af == 0 {
		eU = 0
		n = eU
		o = 344
		p = c
		q = eU
		r = eU
		goto b
	}
	jb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jb
	uu = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(uu)+uint32(_consts[105])))
	uv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jd = *(*int32)(unsafe.Add(a, uint32(uv)+72))
	if jd == jb {
		goto fm
	}
	uw = m.T0[jd].(func(*base.Module, int32, int32) int32)(m, l1, jc)
	a = m.M
	x = uw
fn:
	cV = 0
	je = 347
	if x == cV {
		df = af
		dg = je
		dh = c
		di = cV
		goto s
	}
	jf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jf {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = jf + 1
fo:
	uy = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[110])))
	uz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jh = *(*int32)(unsafe.Add(a, uint32(uz)+72))
	if jh == 0 {
		goto fp
	}
	uA = m.T0[jh].(func(*base.Module, int32, int32) int32)(m, l1, jg)
	a = m.M
	eV = uA
fq:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eV
	if eV == 0 {
		goto bV
	}
	uC = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[111])))
	uD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jj = *(*int32)(unsafe.Add(a, uint32(uD)+72))
	if jj == 0 {
		goto fr
	}
	uE = m.T0[jj].(func(*base.Module, int32, int32) int32)(m, l1, ji)
	a = m.M
	aL = uE
fs:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aL
	if aL == 0 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = af
	uG = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = uG
	uH = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[112])))
	if aM == 0 {
		eX = x
		goto ft
	}
	jk = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jk {
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = jk + 1
fu:
	uI = m.G1
	uJ = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[113])))
	b1 = m.Env.PyObject_VectorcallMethod(m, uJ, b, int32(-2147483645), aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b1
	jl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jl {
		goto bW
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jm
	if jm != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bW:
	eW = *(*int32)(unsafe.Add(a, uint32(b)+92))
	jn = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < jn {
		goto bX
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = jo
	if jo != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	jp = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < jp {
		goto bY
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = jq
	if jq != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	jr = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jr {
		goto bZ
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = js
	if js != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bZ:
	jt = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jt {
		goto b0
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ju
	if ju != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
b0:
	if b1 != 0 {
		goto fv
	}
	eX = 0
ft:
	e = af
	f = l2
	g = d
	h = eX
	i = je
	j = c
	k = eX
	l = cV
	goto a
fm:
	ux = m.Env.PyObject_GetAttr(m, l1, jc)
	a = m.M
	x = ux
	goto fn
fp:
	uB = m.Env.PyObject_GetAttr(m, l1, jg)
	a = m.M
	eV = uB
	goto fq
bV:
	e = af
	f = l2
	g = d
	h = x
	i = 348
	j = c
	k = x
	l = cV
	goto a
fr:
	uF = m.Env.PyObject_GetAttr(m, l1, ji)
	a = m.M
	aL = uF
	goto fs
fv:
	jv = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < jv {
		A = af
		B = c
		goto c
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = jw
	if jw == 0 {
		bj = af
		bk = c
		bl = b1
		goto g
	}
	A = af
	B = c
	goto c
ec:
	uV = m.Env.PyObject_GetAttr(m, l1, jP)
	a = m.M
	O = uV
	goto ed
ef:
	uZ = m.Env.PyObject_GetAttr(m, l1, jS)
	a = m.M
	aO = uZ
	goto eg
bh:
	e = W
	f = l2
	g = d
	h = b3
	i = 326
	j = c
	k = O
	l = 0
	goto a
eh:
	u3 = m.Env.PyObject_GetAttr(m, l1, jU)
	a = m.M
	aP = u3
	goto ei
dO:
	kx = m.G1
	vr = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[101])))
	e8 = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[128])))
	vs = *(*int32)(unsafe.Add(a, uint32(e8)+12))
	b6 = m.Env.X_PyDict_GetItem_KnownHash(m, vr, e8, vs)
	a = m.M
	if b6 == 0 {
		goto fw
	}
	ky = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ky {
		ag = b6
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = ky + 1
	ag = b6
b1:
	vy = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[129])))
	vz = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	kC = *(*int32)(unsafe.Add(a, uint32(vz)+72))
	if kC == 0 {
		goto fx
	}
	vA = m.T0[kC].(func(*base.Module, int32, int32) int32)(m, ag, kB)
	a = m.M
	e9 = vA
fy:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e9
	vC = m.G5
	fa = 353
	if e9 == 0 {
		dn = bb
		do = ag
		dp = fa
		dq = vC
		goto q
	}
	kD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < kD {
		goto b2
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = kE
	if kE != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
b2:
	fb = *(*int32)(unsafe.Add(a, uint32(b)+92))
	vD = *(*int32)(unsafe.Add(a, uint32(fb)+4))
	vE = m.G43
	if vD != vE {
		as = 0
		cZ = -2147483647
		c0 = ei
		goto ar
	}
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(fb)+12))
	kF = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < kF {
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = kF + 1
fz:
	kG = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < kG {
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(fc))) = kG + 1
fA:
	fd = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fc
	fe = 2
	ff = b + 48
	kH = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < kH {
		as = b7
		cZ = fe
		c0 = ff
		goto ar
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = kI
	if kI != 0 {
		as = b7
		cZ = fe
		c0 = ff
		goto ar
	}
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
	as = b7
	cZ = fe
	c0 = ff
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as
	vF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	kJ = 0
	X = Fn11686(m, vF, c0, cZ, kJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	if as == kJ {
		goto as
	}
	kK = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < kK {
		goto as
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = kL
	if kL != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
as:
	fg = *(*int32)(unsafe.Add(a, uint32(b)+92))
	kM = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < kM {
		goto b3
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = kN
	if kN != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
b3:
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fh
	vG = m.G5
	if X == fh {
		H = fh
		I = fa
		J = vG
		goto d
	}
	vH = m.G31
	if X == vH {
		goto b4
	}
	vI = m.G30
	if X == vI {
		goto b4
	}
	vJ = m.G5
	if X != vJ {
		goto fB
	}
b4:
	vK = m.G31
	kQ = base.B2i32(X == vK)
fC:
	kR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < kR {
		goto b5
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = kS
	if kS != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
b5:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	if kQ == P {
		goto fD
	}
	vM = m.G1
	c1 = m.Env.PyObject_Repr(m, l1)
	a = m.M
	vN = *(*int32)(unsafe.Add(a, uint32(vM)+uint32(_consts[109])))
	vO = m.G5
	c2 = 357
	if c1 == 0 {
		cc = P
		cd = c2
		ce = vO
		goto j
	}
	vP = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	vQ = m.G17
	if vP == vQ {
		Y = c1
		goto fE
	}
	vR = m.G5
	kT = Fn11876(m, c1, vN)
	a = m.M
	if kT == 0 {
		cc = P
		cd = c2
		ce = vR
		goto j
	}
	Y = kT
fE:
	vS = m.G1
	c3 = m.Env.PyObject_Repr(m, d)
	a = m.M
	vT = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[109])))
	vU = m.G5
	if c3 == 0 {
		df = P
		dg = c2
		dh = vU
		di = Y
		goto s
	}
	vV = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	vW = m.G17
	if vV == vW {
		at = c3
		goto fF
	}
	vX = m.G5
	kU = Fn11876(m, c3, vT)
	a = m.M
	if kU == 0 {
		df = P
		dg = c2
		dh = vX
		di = Y
		goto s
	}
	at = kU
fF:
	kV = m.G1
	vY = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vY
	vZ = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = vZ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	kW = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	v0 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	v1 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	kX = *(*int32)(unsafe.Add(a, uint32(at)+16))
	kY = 25
	kZ = 31
	k0 = 2
	k1 = 7
	bh = Fn11903(m, b+48, 4, v0+v1+65, kX<<(uint(kY)%32)>>(uint(kZ)%32)+int32(uint32(kX)>>(uint(k0)%32))&k1|(kW<<(uint(kY)%32)>>(uint(kZ)%32)+int32(uint32(kW)>>(uint(k0)%32))&k1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bh
	v2 = m.G5
	if bh != 0 {
		goto fG
	}
	e = P
	f = l2
	g = d
	h = at
	i = 356
	j = v2
	k = 0
	l = Y
	goto a
dP:
	vb = m.Env.PyObject_GetAttr(m, l1, j9)
	a = m.M
	y = vb
	goto dQ
dR:
	kd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < kd {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = kd + 1
fH:
	vc = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[110])))
	vd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	kf = *(*int32)(unsafe.Add(a, uint32(vd)+72))
	if kf == 0 {
		goto fI
	}
	ve = m.T0[kf].(func(*base.Module, int32, int32) int32)(m, l1, ke)
	a = m.M
	aR = ve
fJ:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aR
	vg = m.G5
	if aR == 0 {
		dd = vg
		de = y
		goto ag
	}
	vh = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(vh)+uint32(_consts[111])))
	vi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	kh = *(*int32)(unsafe.Add(a, uint32(vi)+72))
	if kh == 0 {
		goto fK
	}
	vj = m.T0[kh].(func(*base.Module, int32, int32) int32)(m, l1, kg)
	a = m.M
	cY = vj
fL:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cY
	vl = m.G5
	if cY == 0 {
		dd = vl
		de = y
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y
	vm = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[112])))
	if aS == 0 {
		kt = y
		goto fM
	}
	ki = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ki {
		goto fN
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = ki + 1
fN:
	vn = m.G1
	vo = *(*int32)(unsafe.Add(a, uint32(vn)+uint32(_consts[113])))
	b5 = m.Env.PyObject_VectorcallMethod(m, vo, b+48, int32(-2147483646), aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b5
	kj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < kj {
		goto b6
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = kk
	if kk != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
b6:
	kl = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < kl {
		goto b7
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = km
	if km != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	kn = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < kn {
		goto b8
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = ko
	if ko != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	kp = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < kp {
		goto b9
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = kq
	if kq != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
b9:
	kr = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < kr {
		goto ca
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ks
	if ks != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ca:
	if b5 != 0 {
		goto fO
	}
	kt = 0
fM:
	vp = m.G5
	dd = vp
	de = kt
	goto ag
fI:
	vf = m.Env.PyObject_GetAttr(m, l1, ke)
	a = m.M
	aR = vf
	goto fJ
fK:
	vk = m.Env.PyObject_GetAttr(m, l1, kg)
	a = m.M
	cY = vk
	goto fL
fO:
	ku = *(*int32)(unsafe.Add(a, uint32(b5)))
	vq = m.G5
	if 1073741823 < ku {
		A = 0
		B = vq
		goto c
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = kv
	e7 = 0
	kw = m.G5
	if kv == e7 {
		bj = e7
		bk = kw
		bl = b5
		goto g
	}
	A = e7
	B = kw
	goto c
fw:
	kz = m.Env.PyErr_Occurred(m)
	a = m.M
	if kz == 0 {
		goto fP
	}
	vt = m.G11
	vu = *(*int32)(unsafe.Add(a, uint32(vt)))
	vv = m.G5
	vw = m.Env.PyErr_GivenExceptionMatches(m, kz, vu)
	a = m.M
	if vw == 0 {
		mm = vv
		goto bb
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fP:
	vx = m.G5
	kA = Fn11701(m, e8)
	a = m.M
	if kA == 0 {
		mm = vx
		goto bb
	}
	ag = kA
	goto b1
fx:
	vB = m.Env.PyObject_GetAttr(m, ag, kB)
	a = m.M
	e9 = vB
	goto fy
fB:
	kO = 0
	kP = m.Env.PyObject_IsTrue(m, X)
	a = m.M
	vL = m.G5
	if kP < kO {
		H = kO
		I = fa
		J = vL
		goto d
	}
	kQ = kP
	goto fC
fD:
	wr = m.G1
	c5 = m.Env.PyObject_Repr(m, d)
	a = m.M
	ws = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[109])))
	wt = m.G5
	c6 = 362
	if c5 == 0 {
		cc = P
		cd = c6
		ce = wt
		goto j
	}
	wu = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	wv = m.G17
	if wu == wv {
		bi = c5
		goto fQ
	}
	ww = m.G5
	lC = Fn11876(m, c5, ws)
	a = m.M
	if lC == 0 {
		cc = P
		cd = c6
		ce = ww
		goto j
	}
	bi = lC
fQ:
	wx = m.G1
	wy = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[131])))
	wz = m.G5
	ca = m.Env.PyUnicode_Concat(m, wy, bi)
	a = m.M
	if ca == 0 {
		dj = P
		dk = c6
		dl = wz
		dm = bi
		goto r
	}
	lD = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < lD {
		goto cb
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = lE
	if lE != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ca
	wA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = wA
	wB = m.G6
	wC = *(*int32)(unsafe.Add(a, uint32(wB)))
	lF = 0
	ab = Fn11686(m, wC, b+52, -2147483647, lF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if c7 == lF {
		goto at
	}
	lG = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < lG {
		goto at
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = lH
	if lH != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	lI = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < lI {
		goto cc
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = lJ
	if lJ != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
cc:
	wD = m.G5
	if ab == 0 {
		mr = c6
		ms = wD
		goto ba
	}
	lK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lK
	wE = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[105])))
	wF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	lM = *(*int32)(unsafe.Add(a, uint32(wF)+72))
	if lM == lK {
		goto fR
	}
	wG = m.T0[lM].(func(*base.Module, int32, int32) int32)(m, l1, lL)
	a = m.M
	G = wG
fS:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G
	wI = m.G5
	lN = 363
	if G == 0 {
		cc = ab
		cd = lN
		ce = wI
		goto j
	}
	lO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < lO {
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = lO + 1
fT:
	wJ = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[110])))
	wK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	lQ = *(*int32)(unsafe.Add(a, uint32(wK)+72))
	if lQ == 0 {
		goto fU
	}
	wL = m.T0[lQ].(func(*base.Module, int32, int32) int32)(m, l1, lP)
	a = m.M
	av = wL
fV:
	wN = m.G5
	if av != 0 {
		goto fW
	}
	df = ab
	dg = 364
	dh = wN
	di = G
	goto s
fG:
	k2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < k2 {
		goto cd
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = k3
	if k3 != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
cd:
	k4 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < k4 {
		goto ce
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = k5
	if k5 != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bh
	v3 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b))) = v3
	v4 = m.G6
	v5 = *(*int32)(unsafe.Add(a, uint32(v4)))
	k6 = 0
	Z = Fn11686(m, v5, b+4, -2147483647, k6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if c4 == k6 {
		goto au
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < k7 {
		goto au
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = k8
	if k8 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	k9 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < k9 {
		goto cf
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = la
	if la != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
cf:
	lb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = lb
	v6 = m.G5
	if Z == 0 {
		lc = 0
		n = lb
		o = 355
		p = v6
		q = lc
		r = lc
		goto b
	}
	ld = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ld
	v7 = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[105])))
	v8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	lf = *(*int32)(unsafe.Add(a, uint32(v8)+72))
	if lf == ld {
		goto fX
	}
	v9 = m.T0[lf].(func(*base.Module, int32, int32) int32)(m, l1, le)
	a = m.M
	aa = v9
fY:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aa
	wb = m.G5
	b8 = 0
	lg = 358
	if aa == b8 {
		dj = Z
		dk = lg
		dl = wb
		dm = b8
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	lh = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < lh {
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = lh + 1
fZ:
	wc = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(wc)+uint32(_consts[110])))
	wd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	lj = *(*int32)(unsafe.Add(a, uint32(wd)+72))
	if lj == 0 {
		goto f0
	}
	we = m.T0[lj].(func(*base.Module, int32, int32) int32)(m, l1, li)
	a = m.M
	au = we
f1:
	wg = m.G5
	if au != 0 {
		goto f2
	}
	dj = Z
	dk = 359
	dl = wg
	dm = b8
	goto r
fX:
	wa = m.Env.PyObject_GetAttr(m, l1, le)
	a = m.M
	aa = wa
	goto fY
f0:
	wf = m.Env.PyObject_GetAttr(m, l1, li)
	a = m.M
	au = wf
	goto f1
f2:
	wh = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(wh)+uint32(_consts[111])))
	wi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ll = *(*int32)(unsafe.Add(a, uint32(wi)+72))
	if ll == 0 {
		goto f3
	}
	wj = m.T0[ll].(func(*base.Module, int32, int32) int32)(m, l1, lk)
	a = m.M
	aT = wj
f4:
	wl = m.G5
	if aT != 0 {
		goto f5
	}
	e = Z
	f = l2
	g = d
	h = au
	i = 359
	j = wl
	k = b8
	l = 0
	goto a
f3:
	wk = m.Env.PyObject_GetAttr(m, l1, lk)
	a = m.M
	aT = wk
	goto f4
f5:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	wm = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(wm)+uint32(_consts[112])))
	if aU == 0 {
		lx = au
		ly = aT
		goto f6
	}
	lm = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < lm {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = lm + 1
f7:
	wn = m.G1
	wo = *(*int32)(unsafe.Add(a, uint32(wn)+uint32(_consts[113])))
	b9 = m.Env.PyObject_VectorcallMethod(m, wo, b, int32(-2147483645), aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b9
	ln = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ln {
		goto cg
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = lo
	if lo != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	lp = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < lp {
		goto ch
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = lq
	if lq != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ch:
	lr = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < lr {
		goto ci
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ls
	if ls != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ci:
	lt = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < lt {
		goto cj
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = lu
	if lu != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
cj:
	fi = *(*int32)(unsafe.Add(a, uint32(b)+92))
	lv = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < lv {
		goto ck
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = lw
	if lw != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
ck:
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fj
	if b9 != 0 {
		goto f8
	}
	lx = fj
	ly = fj
f6:
	wp = m.G5
	e = Z
	f = l2
	g = d
	h = lx
	i = lg
	j = wp
	k = b8
	l = ly
	goto a
f8:
	lz = *(*int32)(unsafe.Add(a, uint32(b9)))
	wq = m.G5
	if 1073741823 < lz {
		A = Z
		B = wq
		goto c
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = lA
	lB = m.G5
	if lA == 0 {
		bj = Z
		bk = lB
		bl = b9
		goto g
	}
	A = Z
	B = lB
	goto c
fR:
	wH = m.Env.PyObject_GetAttr(m, l1, lL)
	a = m.M
	G = wH
	goto fS
fU:
	wM = m.Env.PyObject_GetAttr(m, l1, lP)
	a = m.M
	av = wM
	goto fV
fW:
	wO = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(wO)+uint32(_consts[111])))
	wP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	lS = *(*int32)(unsafe.Add(a, uint32(wP)+72))
	if lS == 0 {
		goto f9
	}
	wQ = m.T0[lS].(func(*base.Module, int32, int32) int32)(m, l1, lR)
	a = m.M
	aV = wQ
ga:
	wS = m.G5
	if aV != 0 {
		goto gb
	}
	e = ab
	f = l2
	g = d
	h = 0
	i = 364
	j = wS
	k = av
	l = G
	goto a
f9:
	wR = m.Env.PyObject_GetAttr(m, l1, lR)
	a = m.M
	aV = wR
	goto ga
gb:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G
	wT = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aw
	if aw == 0 {
		l8 = aV
		l9 = av
		ma = G
		goto gc
	}
	lT = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < lT {
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = lT + 1
gd:
	wU = m.G1
	wV = *(*int32)(unsafe.Add(a, uint32(wU)+uint32(_consts[113])))
	cb = m.Env.PyObject_VectorcallMethod(m, wV, b+48, int32(-2147483645), aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cb
	lU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < lU {
		goto cl
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = lV
	if lV != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
cl:
	lW = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < lW {
		goto cm
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = lX
	if lX != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
cm:
	lY = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < lY {
		goto cn
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = lZ
	if lZ != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
cn:
	l3 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < l3 {
		goto co
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = l4
	if l4 != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
co:
	l5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l5
	fk = *(*int32)(unsafe.Add(a, uint32(b)+92))
	l6 = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < l6 {
		goto cp
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = l7
	if l7 != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
cp:
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fl
	if cb != 0 {
		goto ge
	}
	l8 = l5
	l9 = fl
	ma = fl
gc:
	wW = m.G5
	e = ab
	f = l2
	g = d
	h = l8
	i = lN
	j = wW
	k = l9
	l = ma
	goto a
ge:
	mb = *(*int32)(unsafe.Add(a, uint32(cb)))
	wX = m.G5
	if 1073741823 < mb {
		A = ab
		B = wX
		goto c
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = mc
	md = m.G5
	if mc != 0 {
		A = ab
		B = md
		goto c
	}
	bj = ab
	bk = md
	bl = cb
	goto g
h:
	qd = *(*int32)(unsafe.Add(a, uint32(w)+92))
	dX = *(*int32)(unsafe.Add(a, uint32(qd)))
	zm = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(qd))) = zm
	qe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = qe
	dY = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dX == qe {
		goto av
	}
	qf = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < qf {
		goto av
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = qg
	if qg != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
av:
	if dZ == 0 {
		goto aw
	}
	qh = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < qh {
		goto aw
	}
	qi = qh + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = qi
	if qi != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
aw:
	qj = 0
	if dY == qj {
		goto ax
	}
	qk = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < qk {
		goto ax
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = ql
	if ql != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
ax:
	f9 = 0
	ga = qj
	gb = f9
	gc = f9
	gd = f9
	goto a8
k:
	p3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < p3 {
		goto cq
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = p4
	if p4 != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
cq:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dU == 0 {
		goto ay
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < p5 {
		goto ay
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = p6
	if p6 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
ay:
	p7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p7
	dV = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if dV == p7 {
		goto az
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < p8 {
		goto az
	}
	p9 = p8 + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = p9
	if p9 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
az:
	qa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = qa
	dW = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dW == qa {
		goto h
	}
	qb = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < qb {
		goto h
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = qc
	if qc != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
	goto h
cr:
	m.Env.X_Py_Dealloc(m, p2)
	a = m.M
	goto k
gf:
	p0 = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < p0 {
		goto k
	}
	p1 = p0 + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = p1
	if p1 != 0 {
		goto k
	}
	p2 = dT
	goto cr
aA:
	pZ = 0
	cp = pZ
	cq = f8
	cr = pZ
	goto i
cs:
	pe = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < pe {
		goto ct
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = pf
	if pf != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ct:
	if pd == 0 {
		goto gg
	}
	yN = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(yN)+uint32(_consts[122])))
	yO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ph = *(*int32)(unsafe.Add(a, uint32(yO)+76))
	if ph == 0 {
		goto gh
	}
	yP = m.G30
	yQ = m.T0[ph].(func(*base.Module, int32, int32, int32) int32)(m, l1, pg, yP)
	a = m.M
	pi = yQ
gi:
	f3 = 0
	if f3 <= pi {
		goto gj
	}
	cp = 0
	cq = 304
	cr = f3
	goto i
du:
	aW = *(*int32)(unsafe.Add(a, uint32(mu)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(wY)))
	if aW == ax {
		goto aB
	}
	wZ = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	mv = *(*int32)(unsafe.Add(a, uint32(wZ)+84))
	if mv&67108864 == 0 {
		goto gk
	}
	w0 = Fn11706(m, aW, ax)
	a = m.M
	fq = w0
cu:
	if fq == 0 {
		goto aC
	}
aB:
	mA = m.G1
	Fn11698(m, mA+11358, bm, mA+1643)
	a = m.M
	Fn11877(m, w, b+72, b+92, b+76)
	a = m.M
	fr = *(*int32)(unsafe.Add(a, uint32(b)+92))
	mB = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < mB {
		ac = fr
		goto gl
	}
	*(*int32)(unsafe.Add(a, uint32(fr))) = mB + 1
	w8 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ac = w8
gl:
	mC = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < mC {
		goto cv
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = mD
	if mD != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
cv:
	w9 = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(w9)+uint32(_consts[122])))
	xa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	mF = *(*int32)(unsafe.Add(a, uint32(xa)+72))
	if mF == 0 {
		goto gm
	}
	xb = m.T0[mF].(func(*base.Module, int32, int32) int32)(m, l1, mE)
	a = m.M
	Q = xb
gn:
	mG = 302
	if Q == 0 {
		f8 = mG
		goto aA
	}
	xd = m.G31
	if Q == xd {
		goto cw
	}
	xe = m.G30
	if Q == xe {
		goto cw
	}
	xf = m.G5
	if Q != xf {
		goto gp
	}
cw:
	xg = m.G31
	pd = base.B2i32(Q == xg)
	goto cs
aC:
	ds = *(*int32)(unsafe.Add(a, uint32(w)+88))
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(w)+88)) = fs
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fs
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fs
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ds
	if ds != 0 {
		goto gq
	}
	mJ = 0
	ad = mJ
	s = mJ
	goto p
gk:
	w1 = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	w2 = *(*int32)(unsafe.Add(a, uint32(w1)+84))
	if -1 < w2 {
		goto u
	}
	if -1 < mv {
		goto u
	}
	w3 = *(*int32)(unsafe.Add(a, uint32(aW)+84))
	if w3&1073741824 == 0 {
		goto u
	}
	w4 = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+87)))
	if w4&64 == 0 {
		goto u
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aW)+172))
	if fn == 0 {
		goto gr
	}
	mw = *(*int32)(unsafe.Add(a, uint32(fn)+8))
	if mw < 1 {
		goto aC
	}
	fo = fn + 16
	mx = mw
gs:
	w5 = *(*int32)(unsafe.Add(a, uint32(fo)))
	if w5 == ax {
		goto aB
	}
	my = mx + -1
	if my == 0 {
		goto aC
	}
	fo = fo + 4
	mx = my
	goto gs
u:
	w7 = m.Env.PyErr_GivenExceptionMatches(m, aW, ax)
	a = m.M
	fq = w7
	goto cu
gr:
	fp = aW
gt:
	if fp == 0 {
		goto gu
	}
	mz = *(*int32)(unsafe.Add(a, uint32(fp)+128))
	if mz != ax {
		fp = mz
		goto gt
	}
	goto aB
gu:
	w6 = m.G14
	fq = base.B2i32(ax == w6)
	goto cu
gm:
	xc = m.Env.PyObject_GetAttr(m, l1, mE)
	a = m.M
	Q = xc
	goto gn
gp:
	mH = 0
	mI = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	if mH <= mI {
		pd = mI
		goto cs
	}
	qq = mH
	qr = Q
	qs = mG
	qt = 0
	goto a7
gq:
	bn = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bn
	mK = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < mK {
		goto gv
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = mK + 1
gv:
	bo = *(*int32)(unsafe.Add(a, uint32(ds)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bo
	if bo == 0 {
		ad = 0
		s = bn
		goto p
	}
	mL = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < mL {
		ad = bo
		s = bn
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = mL + 1
	ad = bo
	s = bn
	goto p
cx:
	pa = o8
	pb = o9
	pc = 0
	goto dz
cy:
	o8 = 0
	o9 = 308
	goto cx
dv:
	mO = m.Env.PyErr_Occurred(m)
	a = m.M
	if mO == 0 {
		goto gw
	}
	xj = m.G11
	xk = *(*int32)(unsafe.Add(a, uint32(xj)))
	xl = m.Env.PyErr_GivenExceptionMatches(m, mO, xk)
	a = m.M
	if xl == 0 {
		goto cy
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gw:
	mP = Fn11701(m, ft)
	a = m.M
	if mP == 0 {
		goto cy
	}
	ah = mP
	goto a2
dw:
	xp = m.Env.PyObject_GetAttr(m, ah, mQ)
	a = m.M
	u = xp
	goto dx
dy:
	mS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < mS {
		goto cz
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = mT
	if mT != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
cz:
	if s == u {
		du = 1
		goto aD
	}
	xq = *(*int32)(unsafe.Add(a, uint32(s)+4))
	xr = *(*int32)(unsafe.Add(a, uint32(xq)+84))
	if -1 < xr {
		goto aE
	}
	xs = int32(*(*uint8)(unsafe.Add(a, uint32(s)+87)))
	if xs&64 == 0 {
		goto aE
	}
	xt = *(*int32)(unsafe.Add(a, uint32(u)+4))
	mU = *(*int32)(unsafe.Add(a, uint32(xt)+84))
	if -1 < mU {
		goto cA
	}
	xu = int32(*(*uint8)(unsafe.Add(a, uint32(u)+87)))
	if xu&64 == 0 {
		goto cA
	}
	mV = 1
	if s == u {
		cg = mV
		goto l
	}
	fu = *(*int32)(unsafe.Add(a, uint32(s)+172))
	if fu == 0 {
		goto gx
	}
	mW = *(*int32)(unsafe.Add(a, uint32(fu)+8))
	if 1 <= mW {
		goto gy
	}
	m0 = 0
gz:
	du = m0
aD:
	m8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < m8 {
		goto cB
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = m9
	if m9 != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
cB:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if dv == 0 {
		goto cC
	}
	xD = *(*int32)(unsafe.Add(a, uint32(dv)+20))
	if xD == ad {
		goto cC
	}
	xE = m.Env.PyException_SetTraceback(m, dv, ad)
	a = m.M
cC:
	dw = *(*int32)(unsafe.Add(a, uint32(w)+88))
	*(*int32)(unsafe.Add(a, uint32(w)+88)) = dv
	if dw == 0 {
		goto aF
	}
	na = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < na {
		goto aF
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = nb
	if nb != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
aF:
	if s == 0 {
		goto aG
	}
	nc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < nc {
		goto aG
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = nd
	if nd != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aG:
	if ad == 0 {
		goto aH
	}
	ne = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ne {
		goto aH
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = nf
	if nf != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aH:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ci
	if du == ci {
		goto gA
	}
	ng = m.G1
	Fn11698(m, ng+11358, bm, ng+1643)
	a = m.M
	Fn11877(m, w, b+72, b+92, b+76)
	a = m.M
	fF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	nh = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < nh {
		ai = fF
		goto gB
	}
	*(*int32)(unsafe.Add(a, uint32(fF))) = nh + 1
	xF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ai = xF
gB:
	ni = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ni {
		goto cD
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = nj
	if nj != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
cD:
	xG = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(xG)+uint32(_consts[132])))
	xH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	nl = *(*int32)(unsafe.Add(a, uint32(xH)+76))
	if nl == 0 {
		goto gC
	}
	xI = m.T0[nl].(func(*base.Module, int32, int32, int32) int32)(m, l1, nk, ai)
	a = m.M
	nm = xI
gD:
	if 0 <= nm {
		goto gE
	}
	dJ = 310
aI:
	cn = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	oL = *(*int32)(unsafe.Add(a, uint32(cn)+92))
	al = *(*int32)(unsafe.Add(a, uint32(oL)))
	oM = 0
	*(*int32)(unsafe.Add(a, uint32(oL))) = oM
	if al == oM {
		goto gF
	}
	yK = m.G5
	if al != yK {
		goto gG
	}
gF:
	oN = 0
	if al == oN {
		goto aJ
	}
	oO = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < oO {
		goto aJ
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = oP
	if oP != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aJ:
	oS = 0
	bu = oS
	bv = oS
	f2 = oN
gH:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bv
	Fn11877(m, cn, b+24, b+28, b+32)
	a = m.M
	oT = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < oT {
		goto cE
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = oU
	if oU != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
cE:
	oV = *(*int32)(unsafe.Add(a, uint32(cn)+92))
	dK = *(*int32)(unsafe.Add(a, uint32(oV)))
	*(*int32)(unsafe.Add(a, uint32(oV))) = f2
	if dK == 0 {
		goto aK
	}
	oW = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < oW {
		goto aK
	}
	oX = oW + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = oX
	if oX != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
aK:
	if bu == 0 {
		goto aL
	}
	oY = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < oY {
		goto aL
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = oZ
	if oZ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aL:
	if bv == 0 {
		goto aM
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < o0 {
		goto aM
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = o1
	if o1 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
aM:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if dM == 0 {
		goto cF
	}
	yL = *(*int32)(unsafe.Add(a, uint32(dM)+20))
	if yL == bw {
		goto cF
	}
	yM = m.Env.PyException_SetTraceback(m, dM, bw)
	a = m.M
cF:
	dN = *(*int32)(unsafe.Add(a, uint32(cn)+88))
	*(*int32)(unsafe.Add(a, uint32(cn)+88)) = dM
	if dN == 0 {
		goto aN
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < o2 {
		goto aN
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = o3
	if o3 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
aN:
	if dL == 0 {
		goto aO
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < o4 {
		goto aO
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = o5
	if o5 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
aO:
	if bw == 0 {
		goto aP
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < o6 {
		goto aP
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = o7
	if o7 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
aP:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a2
	gj = a2
	gk = dJ
	goto T
aE:
	xC = m.Env.PyErr_GivenExceptionMatches(m, s, u)
	a = m.M
	du = xC
	goto aD
cA:
	if mU&67108864 == 0 {
		goto aE
	}
	fy = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= fy {
		goto gI
	}
	fE = 0
cG:
	du = fE
	goto aD
l:
	m0 = cg
	goto gz
gx:
	fx = s
gJ:
	if fx == 0 {
		goto gK
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(fx)+128))
	if mZ != u {
		fx = mZ
		goto gJ
	}
	cg = mV
	goto l
gy:
	fv = fu + 16
	fw = mW + -1
gL:
	mX = *(*int32)(unsafe.Add(a, uint32(fv)))
	mY = base.B2i32(mX == u)
	if mX == u {
		cg = mY
		goto l
	}
	if fw != 0 {
		fv = fv + 4
		fw = fw + -1
		goto gL
	}
	cg = mY
	goto l
gK:
	xv = m.G14
	cg = base.B2i32(u == xv)
	goto l
gI:
	fz = u + 16
	m1 = fy
gM:
	xw = *(*int32)(unsafe.Add(a, uint32(fz)))
	if s == xw {
		goto gN
	}
	m2 = m1 + -1
	if m2 != 0 {
		fz = fz + 4
		m1 = m2
		goto gM
	}
	fA = 0
gO:
	bp = *(*int32)(unsafe.Add(a, uint32(u+16+fA<<2)))
	xx = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	xy = *(*int32)(unsafe.Add(a, uint32(xx)+84))
	if -1 < xy {
		goto m
	}
	xz = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+87)))
	if xz&64 == 0 {
		goto m
	}
	dt = 1
	if s == bp {
		ch = dt
		goto n
	}
	fB = *(*int32)(unsafe.Add(a, uint32(s)+172))
	if fB == 0 {
		goto gP
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(fB)+8))
	if m3 < 1 {
		goto m
	}
	fC = fB + 16
	m4 = m3
gQ:
	xA = *(*int32)(unsafe.Add(a, uint32(fC)))
	if xA == bp {
		ch = dt
		goto n
	}
	m5 = m4 + -1
	if m5 == 0 {
		goto m
	}
	fC = fC + 4
	m4 = m5
	goto gQ
gN:
	fE = 1
	goto cG
n:
	fE = ch
	goto cG
gR:
	ch = 0
	goto n
m:
	m7 = fA + 1
	if m7 != fy {
		fA = m7
		goto gO
	}
	goto gR
gP:
	fD = s
gS:
	if fD == 0 {
		goto gT
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(fD)+128))
	if m6 != bp {
		fD = m6
		goto gS
	}
	ch = dt
	goto n
gT:
	xB = m.G14
	if bp == xB {
		ch = dt
		goto n
	}
	goto m
gA:
	nG = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if nG == 0 {
		v = ci
		goto gU
	}
	xX = *(*int32)(unsafe.Add(a, uint32(nG)+4))
	v = xX
gU:
	xY = m.G75
	aY = *(*int32)(unsafe.Add(a, uint32(xY)))
	xZ = m.G74
	if v == aY {
		goto aQ
	}
	S = *(*int32)(unsafe.Add(a, uint32(xZ)))
	if v == S {
		goto aQ
	}
	x0 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	x1 = *(*int32)(unsafe.Add(a, uint32(x0)+84))
	if -1 < x1 {
		goto cH
	}
	x2 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if x2&64 == 0 {
		goto cH
	}
	if aY == 0 {
		goto gV
	}
	cj = 1
	if v == aY {
		K = cj
		goto e
	}
	if v == S {
		K = cj
		goto e
	}
	fI = *(*int32)(unsafe.Add(a, uint32(v)+172))
	if fI != 0 {
		goto gW
	}
	fJ = v
gX:
	if fJ == 0 {
		goto gY
	}
	nH = *(*int32)(unsafe.Add(a, uint32(fJ)+128))
	if nH != aY {
		fJ = nH
		goto gX
	}
	K = cj
e:
	dz = K
aR:
	nQ = dz
gZ:
	if nQ == 0 {
		goto g0
	}
aQ:
	nR = m.G1
	Fn11698(m, nR+11358, bm, nR+1643)
	a = m.M
	Fn11877(m, w, b+76, b+92, b+72)
	a = m.M
	fS = *(*int32)(unsafe.Add(a, uint32(b)+92))
	nS = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < nS {
		ck = fS
		goto g1
	}
	*(*int32)(unsafe.Add(a, uint32(fS))) = nS + 1
	x8 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ck = x8
g1:
	nT = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < nT {
		goto cI
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = nU
	if nU != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
cI:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aZ != 0 {
		goto g2
	}
	x9 = m.G1
	ya = m.G6
	yb = *(*int32)(unsafe.Add(a, uint32(ya)))
	m.Env.PyErr_SetString(m, yb, x9+54429)
	a = m.M
	a0 = 313
aS:
	cl = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	n8 = *(*int32)(unsafe.Add(a, uint32(cl)+92))
	ak = *(*int32)(unsafe.Add(a, uint32(n8)))
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(n8))) = fV
	if ak == fV {
		goto g3
	}
	yn = m.G5
	if ak != yn {
		goto g4
	}
g3:
	if ak == 0 {
		goto aT
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < n9 {
		goto aT
	}
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = oa
	if oa != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aT:
	ov = 0
	fZ = fV
	br = ov
	bs = ov
g5:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fZ
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = br
	Fn11877(m, cl, b+44, b+40, b+36)
	a = m.M
	ow = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ow {
		goto cJ
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = ox
	if ox != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
cJ:
	oy = *(*int32)(unsafe.Add(a, uint32(cl)+92))
	dF = *(*int32)(unsafe.Add(a, uint32(oy)))
	*(*int32)(unsafe.Add(a, uint32(oy))) = fZ
	if dF == 0 {
		goto aU
	}
	oz = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < oz {
		goto aU
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = oA
	if oA != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
aU:
	if bs == 0 {
		goto aV
	}
	oB = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < oB {
		goto aV
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = oC
	if oC != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aV:
	if br == 0 {
		goto aW
	}
	oD = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < oD {
		goto aW
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = oE
	if oE != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aW:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if dH == 0 {
		goto cK
	}
	yI = *(*int32)(unsafe.Add(a, uint32(dH)+20))
	if yI == bt {
		goto cK
	}
	yJ = m.Env.PyException_SetTraceback(m, dH, bt)
	a = m.M
cK:
	dI = *(*int32)(unsafe.Add(a, uint32(cl)+88))
	*(*int32)(unsafe.Add(a, uint32(cl)+88)) = dH
	if dI == 0 {
		goto aX
	}
	oF = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < oF {
		goto aX
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = oG
	if oG != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
aX:
	if dG == 0 {
		goto aY
	}
	oH = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < oH {
		goto aY
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = oI
	if oI != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
aY:
	if bt == 0 {
		aA = a0
		goto f
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < oJ {
		aA = a0
		goto f
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = oK
	if oK != 0 {
		aA = a0
		goto f
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	aA = a0
	goto f
gC:
	xJ = m.Env.PyObject_SetAttr(m, l1, nk, ai)
	a = m.M
	nm = xJ
	goto gD
gE:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aX == 0 {
		xK = m.G1
		xL = m.G6
		xM = *(*int32)(unsafe.Add(a, uint32(xL)))
		m.Env.PyErr_SetString(m, xM, xK+54429)
		a = m.M
		dJ = 311
		goto aI
	}
	nn = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < nn {
		goto g6
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = nn + 1
g6:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	no = b + 52
	np = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[133])))
	fG = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	xN = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[134])))
	if fG != xN {
		goto g7
	}
	nq = 24
g8:
	nr = *(*int32)(unsafe.Add(a, uint32(dx+nq)))
	if nr == 0 {
		goto cL
	}
	xQ = m.T0[nr].(func(*base.Module, int32, int32, int32, int32) int32)(m, dx, no, -2147483646, 0)
	a = m.M
	R = xQ
g9:
	ns = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ns {
		goto cM
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = nt
	if nt != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
cM:
	nu = 311
	if R == 0 {
		dJ = nu
		goto aI
	}
	nv = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < nv {
		goto ha
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = nv + 1
ha:
	nw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nw
	xS = m.G1
	xT = *(*int32)(unsafe.Add(a, uint32(xS)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R
	dy = m.Env.PyObject_VectorcallMethod(m, xT, b+48, int32(-2147483647), nw)
	a = m.M
	nx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < nx {
		goto aZ
	}
	fH = nx + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fH
	if fH != 0 {
		nz = fH
		goto hb
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	ny = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ny {
		goto aZ
	}
	nz = ny
hb:
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = nA
	if nA != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aZ:
	if dy == 0 {
		dJ = nu
		goto aI
	}
	nB = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < nB {
		goto cN
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = nC
	if nC != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
cN:
	nD = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < nD {
		goto cO
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = nE
	if nE != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
cO:
	xU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn11661(m, xU)
	a = m.M
	nF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = nF
	xV = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn11661(m, xV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = nF
	xW = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn11661(m, xW)
	a = m.M
	goto h
cL:
	xR = m.Env.PyObject_VectorcallDict(m, dx, no, int32(-2147483646), int32(0))
	a = m.M
	R = xR
	goto g9
g7:
	xO = int32(*(*uint8)(unsafe.Add(a, uint32(fG)+85)))
	if xO&8 == 0 {
		goto cL
	}
	xP = *(*int32)(unsafe.Add(a, uint32(fG)+28))
	nq = xP
	goto g8
g0:
	yo = m.G70
	yp = *(*int32)(unsafe.Add(a, uint32(yo)))
	yq = Fn11695(m, w, yp)
	a = m.M
	if yq != 0 {
		goto hc
	}
	o8 = 0
	o9 = bm
	goto cx
cH:
	x6 = m.Env.PyErr_GivenExceptionMatches(m, v, aY)
	a = m.M
	if x6 != 0 {
		goto aQ
	}
	x7 = m.Env.PyErr_GivenExceptionMatches(m, v, S)
	a = m.M
	nQ = x7
	goto gZ
gV:
	nL = 1
	if v == S {
		K = nL
		goto e
	}
	fO = *(*int32)(unsafe.Add(a, uint32(v)+172))
	if fO == 0 {
		goto hd
	}
	nM = *(*int32)(unsafe.Add(a, uint32(fO)+8))
	if 1 <= nM {
		goto he
	}
	dz = 0
	goto aR
gY:
	x3 = m.G14
	if aY == x3 {
		K = cj
		goto e
	}
	fN = v
hf:
	if fN == 0 {
		goto hg
	}
	nK = *(*int32)(unsafe.Add(a, uint32(fN)+128))
	if nK != S {
		fN = nK
		goto hf
	}
	K = cj
	goto e
gW:
	nI = *(*int32)(unsafe.Add(a, uint32(fI)+8))
	if !(1 <= nI) {
		dz = 0
		goto aR
	}
	fK = fI + 16
	fL = nI + -1
hh:
	nJ = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = base.B2i32(nJ == aY) | base.B2i32(nJ == S)
	if fM != 0 {
		K = fM
		goto e
	}
	if fL != 0 {
		fK = fK + 4
		fL = fL + -1
		goto hh
	}
	K = fM
	goto e
hg:
	x4 = m.G14
	dz = base.B2i32(S == x4)
	goto aR
hd:
	fR = v
hi:
	if fR == 0 {
		goto hj
	}
	nP = *(*int32)(unsafe.Add(a, uint32(fR)+128))
	if nP != S {
		fR = nP
		goto hi
	}
	K = nL
	goto e
he:
	fP = fO + 16
	fQ = nM + -1
hk:
	nN = *(*int32)(unsafe.Add(a, uint32(fP)))
	nO = base.B2i32(nN == S)
	if nN == S {
		K = nO
		goto e
	}
	if fQ != 0 {
		fP = fP + 4
		fQ = fQ + -1
		goto hk
	}
	K = nO
	goto e
hj:
	x5 = m.G14
	K = base.B2i32(S == x5)
	goto e
g2:
	nV = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < nV {
		goto hl
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = nV + 1
hl:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	nW = b + 52
	nX = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[133])))
	fT = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	yc = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[134])))
	if fT != yc {
		goto hm
	}
	nY = 24
hn:
	nZ = *(*int32)(unsafe.Add(a, uint32(dA+nY)))
	if nZ == 0 {
		goto cP
	}
	yf = m.T0[nZ].(func(*base.Module, int32, int32, int32, int32) int32)(m, dA, nW, -2147483646, 0)
	a = m.M
	aj = yf
ho:
	n0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < n0 {
		goto cQ
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = n1
	if n1 != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
cQ:
	n2 = 313
	if aj == 0 {
		a0 = n2
		goto aS
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < n3 {
		goto hp
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = n3 + 1
hp:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj
	yh = m.G1
	yi = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[135])))
	dB = m.Env.PyObject_VectorcallMethod(m, yi, b+48, int32(-2147483646), int32(0))
	a = m.M
	Fn11661(m, aj)
	a = m.M
	n4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < n4 {
		goto cR
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = n5
	if n5 != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
cR:
	if dB == 0 {
		a0 = n2
		goto aS
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < n6 {
		goto cS
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = n7
	if n7 != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
cS:
	yj = m.Env.PyThreadState_Get(m)
	a = m.M
	yk = *(*int32)(unsafe.Add(a, uint32(b)+76))
	yl = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ym = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn11708(m, yj, yk, yl, ym)
	a = m.M
	fU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fU
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fU
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fU
	a0 = 314
	goto aS
cP:
	yg = m.Env.PyObject_VectorcallDict(m, dA, nW, int32(-2147483646), int32(0))
	a = m.M
	aj = yg
	goto ho
hm:
	yd = int32(*(*uint8)(unsafe.Add(a, uint32(fT)+85)))
	if yd&8 == 0 {
		goto cP
	}
	ye = *(*int32)(unsafe.Add(a, uint32(fT)+28))
	nY = ye
	goto hn
g4:
	fW = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	ob = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < ob {
		goto hq
	}
	*(*int32)(unsafe.Add(a, uint32(fW))) = ob + 1
hq:
	cm = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	if cm != 0 {
		goto hr
	}
	fX = 0
cT:
	fZ = ak
	br = fX
	bs = fW
	goto g5
hr:
	oc = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < oc {
		fX = cm
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = oc + 1
	fX = cm
	goto cT
hc:
	od = m.G1
	Fn11698(m, od+11358, bm, od+1643)
	a = m.M
	Fn11877(m, w, b+72, b+92, b+76)
	a = m.M
	fY = *(*int32)(unsafe.Add(a, uint32(b)+92))
	oe = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < oe {
		ay = fY
		goto hs
	}
	*(*int32)(unsafe.Add(a, uint32(fY))) = oe + 1
	yr = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ay = yr
hs:
	of = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < of {
		goto cU
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = og
	if og != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
cU:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if a1 != 0 {
		goto ht
	}
	ys = m.G1
	yt = m.G6
	yu = *(*int32)(unsafe.Add(a, uint32(yt)))
	m.Env.PyErr_SetString(m, yu, ys+54429)
	a = m.M
cV:
	dD = 0
	dE = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dD
	Fn11661(m, dD)
	a = m.M
	Fn11661(m, dD)
	a = m.M
	Fn11901(m, dE, b+36, b+40, b+44)
	a = m.M
	Fn11877(m, dE, b+24, b+28, b+32)
	a = m.M
	ot = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ot {
		goto cW
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ou
	if ou != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
cW:
	yC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	yD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	yE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn11696(m, dE, yC, yD, yE)
	a = m.M
	yF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	yG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	yH = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11708(m, dE, yF, yG, yH)
	a = m.M
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bq
	gj = dD
	gk = 316
	goto T
ht:
	oh = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < oh {
		goto hu
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = oh + 1
hu:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	oi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oi
	yv = m.G1
	yw = *(*int32)(unsafe.Add(a, uint32(yv)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a1
	az = Fn11686(m, yw, b+52, -2147483646, oi)
	a = m.M
	oj = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < oj {
		goto cX
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ok
	if ok != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
cX:
	if az == 0 {
		goto cV
	}
	ol = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ol {
		goto hv
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = ol + 1
hv:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = az
	yx = m.G1
	yy = *(*int32)(unsafe.Add(a, uint32(yx)+uint32(_consts[135])))
	dC = m.Env.PyObject_VectorcallMethod(m, yy, b+48, int32(-2147483646), int32(0))
	a = m.M
	Fn11661(m, az)
	a = m.M
	om = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < om {
		goto cY
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = on
	if on != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
cY:
	if dC == 0 {
		goto cV
	}
	oo = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < oo {
		goto cZ
	}
	op = oo + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = op
	if op != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
cZ:
	oq = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < oq {
		goto c0
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = or
	if or != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
c0:
	yz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn11661(m, yz)
	a = m.M
	os = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = os
	yA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn11661(m, yA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = os
	yB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn11661(m, yB)
	a = m.M
	goto h
gG:
	f0 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	oQ = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < oQ {
		goto hw
	}
	*(*int32)(unsafe.Add(a, uint32(f0))) = oQ + 1
hw:
	co = *(*int32)(unsafe.Add(a, uint32(al)+20))
	if co != 0 {
		goto hx
	}
	f1 = 0
c1:
	bu = f0
	bv = f1
	f2 = al
	goto gH
hx:
	oR = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < oR {
		f1 = co
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = oR + 1
	f1 = co
	goto c1
gg:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if a6 != 0 {
		goto hy
	}
	y8 = m.G1
	y9 = m.G6
	za = *(*int32)(unsafe.Add(a, uint32(y9)))
	m.Env.PyErr_SetString(m, za, y8+54429)
	a = m.M
	f8 = 307
	goto aA
gh:
	yR = m.G30
	yS = m.Env.PyObject_SetAttr(m, l1, pg, yR)
	a = m.M
	pi = yS
	goto gi
gj:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if a3 == 0 {
		yT = m.G1
		yU = m.G6
		yV = *(*int32)(unsafe.Add(a, uint32(yU)))
		m.Env.PyErr_SetString(m, yV, yT+54429)
		a = m.M
		cp = 0
		cq = 305
		cr = f3
		goto i
	}
	pj = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < pj {
		goto hz
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = pj + 1
hz:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	pk = b + 52
	pl = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[133])))
	f4 = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	yW = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[134])))
	if f4 != yW {
		goto hA
	}
	pm = 24
hB:
	pn = *(*int32)(unsafe.Add(a, uint32(dP+pm)))
	if pn == 0 {
		goto c2
	}
	yZ = m.T0[pn].(func(*base.Module, int32, int32, int32, int32) int32)(m, dP, pk, -2147483646, 0)
	a = m.M
	C = yZ
hC:
	po = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < po {
		goto c3
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = pp
	if pp != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
c3:
	pq = 0
	pr = 305
	if C != 0 {
		goto hD
	}
	cp = pq
	cq = pr
	cr = 0
	goto i
c2:
	y0 = m.Env.PyObject_VectorcallDict(m, dP, pk, int32(-2147483646), int32(0))
	a = m.M
	C = y0
	goto hC
hA:
	yX = int32(*(*uint8)(unsafe.Add(a, uint32(f4)+85)))
	if yX&8 == 0 {
		goto c2
	}
	yY = *(*int32)(unsafe.Add(a, uint32(f4)+28))
	pm = yY
	goto hB
hD:
	ps = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ps {
		goto hE
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ps + 1
hE:
	y1 = m.G1
	pt = *(*int32)(unsafe.Add(a, uint32(y1)+uint32(_consts[123])))
	y2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	pu = *(*int32)(unsafe.Add(a, uint32(y2)+72))
	if pu == 0 {
		goto hF
	}
	y3 = m.T0[pu].(func(*base.Module, int32, int32) int32)(m, l1, pt)
	a = m.M
	a4 = y3
hG:
	if a4 != 0 {
		goto hH
	}
	dR = C
	f5 = 0
c4:
	by = dR
	bz = pq
	bA = 0
	bB = pr
	bC = f5
	bD = dR
	goto U
hF:
	y4 = m.Env.PyObject_GetAttr(m, l1, pt)
	a = m.M
	a4 = y4
	goto hG
hI:
	pF = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < pF {
		goto k
	}
	pG = pF + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = pG
	if pG == 0 {
		p2 = dQ
		goto cr
	}
	goto k
hH:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C
	y5 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(y5)+uint32(_consts[124])))
	if a5 == 0 {
		dR = C
		f5 = a4
		goto c4
	}
	pv = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < pv {
		goto hJ
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = pv + 1
hJ:
	y6 = m.G1
	y7 = *(*int32)(unsafe.Add(a, uint32(y6)+uint32(_consts[125])))
	dQ = m.Env.PyObject_VectorcallMethod(m, y7, b+48, int32(-2147483647), a5)
	a = m.M
	pw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < pw {
		goto c5
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = px
	if px != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
c5:
	py = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < py {
		goto c6
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = pz
	if pz != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
c6:
	pA = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < pA {
		goto c7
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = pB
	if pB != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
c7:
	pC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < pC {
		goto c8
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = pD
	if pD != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
c8:
	if dQ != 0 {
		goto hI
	}
	pE = 0
	dR = pE
	f5 = pE
	goto c4
hy:
	pH = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < pH {
		goto hK
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = pH + 1
hK:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	pI = b + 52
	pJ = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[133])))
	f6 = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	zb = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[134])))
	if f6 != zb {
		goto hL
	}
	pK = 24
hM:
	pL = *(*int32)(unsafe.Add(a, uint32(dS+pK)))
	if pL == 0 {
		goto c9
	}
	ze = m.T0[pL].(func(*base.Module, int32, int32, int32, int32) int32)(m, dS, pI, -2147483646, 0)
	a = m.M
	D = ze
hN:
	pM = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < pM {
		goto da
	}
	pN = pM + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = pN
	if pN != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
da:
	pO = 0
	f7 = 307
	if D != 0 {
		goto hO
	}
	cp = 0
	cq = f7
	cr = pO
	goto i
c9:
	zf = m.Env.PyObject_VectorcallDict(m, dS, pI, int32(-2147483646), int32(0))
	a = m.M
	D = zf
	goto hN
hL:
	zc = int32(*(*uint8)(unsafe.Add(a, uint32(f6)+85)))
	if zc&8 == 0 {
		goto c9
	}
	zd = *(*int32)(unsafe.Add(a, uint32(f6)+28))
	pK = zd
	goto hM
hO:
	pP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < pP {
		goto hP
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = pP + 1
hP:
	zg = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(zg)+uint32(_consts[136])))
	zh = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	pR = *(*int32)(unsafe.Add(a, uint32(zh)+72))
	if pR == 0 {
		goto hQ
	}
	zi = m.T0[pR].(func(*base.Module, int32, int32) int32)(m, ac, pQ)
	a = m.M
	bx = zi
hR:
	if bx != 0 {
		goto hS
	}
	pS = 0
	by = pS
	bz = D
	bA = pS
	bB = f7
	bC = pO
	bD = D
	goto U
hQ:
	zj = m.Env.PyObject_GetAttr(m, ac, pQ)
	a = m.M
	bx = zj
	goto hR
hS:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bx
	zk = m.G1
	zl = *(*int32)(unsafe.Add(a, uint32(zk)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D
	dT = m.Env.PyObject_VectorcallMethod(m, zl, b+48, int32(-2147483646), int32(0))
	a = m.M
	pT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < pT {
		goto db
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = pU
	if pU != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
db:
	pV = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < pV {
		goto dc
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = pW
	if pW != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
dc:
	pX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < pX {
		goto dd
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = pY
	if pY != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
dd:
	if dT != 0 {
		goto gf
	}
	f8 = f7
	goto aA
dK:
	gf = m.G5
	*(*int32)(unsafe.Add(a, uint32(gf))) = qp + 1
	bL = ga
	bM = gf
	bN = gb
	bO = gc
	gp = gf
	bP = gd
	goto a0
dH:
	gg = *(*int32)(unsafe.Add(a, uint32(am)+4))
	qJ = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < qJ {
		goto hT
	}
	*(*int32)(unsafe.Add(a, uint32(gg))) = qJ + 1
hT:
	ct = *(*int32)(unsafe.Add(a, uint32(am)+20))
	if ct != 0 {
		goto hU
	}
	gh = 0
de:
	bE = gg
	bF = gh
	gi = am
	goto dI
hU:
	qK = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < qK {
		gh = ct
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = qK + 1
	gh = ct
	goto de
dB:
	gl = *(*int32)(unsafe.Add(a, uint32(an)+4))
	rr = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < rr {
		goto hV
	}
	*(*int32)(unsafe.Add(a, uint32(gl))) = rr + 1
hV:
	cv = *(*int32)(unsafe.Add(a, uint32(an)+20))
	if cv != 0 {
		goto hW
	}
	gm = 0
df:
	bI = gm
	gn = an
	bJ = gl
	goto dC
hW:
	rs = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < rs {
		gm = cv
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = rs + 1
	gm = cv
	goto df
}
func Fn13175(m *base.Module, l0 int32) int32 {
	a := m.M
	var oT, u, oU, ev, oV, oW, oX, ew, ex, cS, dg, ey, ez, eA, eB, eC int32
	var eD, dh, oY, oZ, o0, o1, di, eE, dj, eF, o2, eG, dk, o3, eH, o4 int32
	var eI, eJ, eK, eL, eM, eN, eO, dl, ae, bT, eP, eQ, dm, o5, o6, bv int32
	var cT, bf, o7, o8, eR, eS, o9, eT, eU, dn, bU, pa, pb, do, cU, dp int32
	var dq, cV, cW, dr, ds, cX, dt, pc, pd, eV, eW, cY, pe, cZ, eX, eY int32
	var pf, eZ, e0, du, c0, e1, e2, e3, dv, dw, e4, e5, e6, e7, e8, dx int32
	var e9, pg, ph, pi, fa, c1, pj, fb, fc, pk, fd, pl, pm, fe, bV, ff int32
	var fg, fh, fi, pn, po, dy, pp, pq, pr, fj, fk, fl, ps, pt, pu, pv int32
	var dz, pw, px, py, pz, dA, pA, pB, fm, pC, pD, pE, pF, pG, pH, pI int32
	var pJ, pK, pL, pM, pN, pO, pP, pQ, al, dB, pR, pS, pT, pU, dC, pV int32
	var pW, bw, fn, pX, pY, pZ, fo, fp, dD, p0, p1, bx, fq, p2, p3, p4 int32
	var fr, fs, dE, p5, p6, by, ft, p7, p8, p9, fu, fv, dF, qa, qb, bz int32
	var fw, qc, qd, qe, fx, fy, dG, qf, qg, bA, fz, qh, qi, qj, fA, fB int32
	var c2, qk, ql, bB, fC, qm, qn, qo, fD, fE, fF, qp, qq, bg, fG, qr int32
	var fH, bC, fI, qs, qt, qu, fJ, fK, fL, fM, fN, qv, fO, qw, fP, qx int32
	var fQ, qy, fR, qz, fS, qA, fT, qB, fU, qC, fV, qD, fW, qE, fX, qF int32
	var fY, qG, fZ, qH, f0, qI, f1, qJ, f2, qK, f3, qL, f4, qM, G, bD int32
	var qN, qO, bE, f5, f6, qP, qQ, qR, f7, f8, qS, qT, bF, f9, ga, qU int32
	var qV, qW, gb, gc, qX, qY, bG, gd, ge, qZ, q0, q1, gf, gg, q2, q3 int32
	var bH, gh, gi, q4, q5, q6, gj, gk, q7, q8, bI, gl, gm, q9, ra, rb int32
	var gn, gp, gq, gr, rc, rd, re, gs, gt, rf, rg, aF, rh, gu, ri, gv int32
	var rj, rk, bJ, gw, gx, gy, rl, rm, bK, gz, gA, bW, gB, rn, ro, rp int32
	var gC, gD, rq, rr, Y, gE, c3, aj, gF, gG, aq, dH, gH, rs, rt, aG int32
	var gI, ru, rv, gJ, gK, rw, rx, bh, ry, gL, gM, rz, rA, rB, gN, gO int32
	var gP, gQ, gR, gS, gT, gU, gV, gW, gX, rC, rD, bL, gY, dI, Z, gZ int32
	var g0, g1, af, g2, g3, am, dJ, g4, rE, rF, ar, g5, rG, rH, g6, g7 int32
	var g8, rI, rJ, bi, rK, g9, ha, rL, rM, rN, hb, hc, hd, he, hf, hg int32
	var hh, hi, rO, rP, bM, dK, hj, rQ, rR, rS, hk, hl, rT, rU, bN, U int32
	var hm, hn, ho, ag, hp, hq, hr, bX, dL, an, dM, hs, rV, rW, as, ht int32
	var rX, rY, hu, hv, rZ, r0, bj, r1, hw, hx, r2, r3, r4, hy, hz, hA int32
	var hB, hC, hD, hE, hF, r5, r6, H, bY, dN, S, dO, hG, r7, r8, v int32
	var r9, hH, hI, sa, sb, hJ, bZ, sc, sd, se, sf, aH, sg, sh, si, sj int32
	var hK, sk, sl, hL, hM, hN, hO, hP, b0, sm, sn, so, sp, aI, sq, sr int32
	var ss, st, hQ, su, sv, hR, hS, hT, hU, hV, b1, sw, sx, sy, sz, aJ int32
	var sA, sB, sC, sD, hW, sE, sF, hX, hY, hZ, h0, h1, b2, sG, sH, sI int32
	var sJ, aK, sK, sL, sM, sN, h2, sO, sP, h3, h4, h5, h6, sQ, sR, bk int32
	var sS, h7, h8, sT, sU, sV, h9, ia, ib, ic, id, ie, ig, ih, sW, sX int32
	var bO, ii, dP, V, ij, ik, il, I, im, in, io, T, c4, dQ, ip, sY int32
	var sZ, w, iq, s0, s1, ir, is, it, b3, s2, s3, s4, s5, aL, s6, s7 int32
	var s8, s9, iu, ta, tb, iv, iw, ix, iy, iz, b4, tc, td, te, tf, aM int32
	var tg, th, ti, tj, iA, tk, tl, iB, iC, iD, iE, iF, b5, tm, tn, to int32
	var tp, aN, tq, tr, ts, tt, iG, tu, tv, iH, iI, iJ, iK, iL, b6, tw int32
	var tx, ty, tz, aO, tA, tB, tC, tD, iM, tE, tF, iN, iO, iP, iQ, tG int32
	var tH, bl, iR, tI, iS, iT, tJ, tK, tL, iU, iV, iW, iX, iY, iZ, i0 int32
	var i1, tM, tN, bP, aa, i2, i3, i4, c5, P, i5, i6, i7, dR, W, dS int32
	var i8, tO, tP, z, i9, tQ, tR, ja, jb, jc, ad, jd, dT, b7, tS, tT int32
	var tU, tV, at, tW, tX, tY, tZ, t0, je, t1, t2, jf, jg, jh, ji, dU int32
	var b8, t3, t4, t5, t6, au, t7, t8, t9, ua, ub, jj, uc, ud, jk, jl int32
	var jm, jn, dV, b9, ue, uf, ug, uh, av, ui, uj, uk, ul, um, jo, un int32
	var uo, jp, jq, jr, up, uq, aP, ur, js, jt, ju, us, ut, uu, jv, jw int32
	var jx, jy, jz, jA, jB, jC, uv, uw, bQ, jD, dW, ab, jE, jF, jG, A int32
	var jH, jI, J, c6, dX, jJ, ux, uy, t, uz, uA, jK, jL, Q, ca, uB int32
	var uC, uD, uE, aw, uF, uG, uH, uI, uJ, jM, uK, uL, jN, jO, jP, cb int32
	var uM, uN, uO, uP, aQ, uQ, uR, uS, uT, jQ, uU, uV, jR, jS, jT, cc int32
	var uW, uX, uY, uZ, ax, u0, u1, u2, u3, u4, jU, u5, u6, jV, jW, jX int32
	var cd, u7, u8, u9, va, ay, vb, vc, vd, ve, vf, jY, vg, vh, jZ, j0 int32
	var j1, ce, vi, vj, vk, vl, az, vm, vn, vo, vp, vq, j2, vr, vs, j3 int32
	var j4, j5, vt, vu, aR, vv, j6, j7, j8, j9, vw, vx, vy, ka, kb, kc int32
	var kd, ke, kf, kg, kh, vz, vA, R, ac, ki, dY, dZ, kj, vB, vC, B int32
	var vD, kk, kl, vE, vF, km, cf, vG, vH, vI, vJ, aS, vK, vL, vM, vN int32
	var kn, vO, vP, ko, kp, kq, kr, ks, cg, vQ, vR, vS, vT, aT, vU, vV int32
	var vW, vX, kt, vY, vZ, ku, kv, kw, kx, ky, ch, v0, v1, v2, v3, aU int32
	var v4, v5, v6, v7, kz, v8, v9, kA, kB, kC, kD, wa, wb, bm, wc, kE int32
	var kF, wd, we, wf, kG, kH, kI, kJ, kK, kL, kM, kN, kO, ci, wg, wh int32
	var wi, wj, bn, wk, kP, wl, wm, wn, kQ, kR, kS, cj, wo, wp, wq, wr int32
	var bo, ws, kT, wt, wu, wv, kU, kV, ck, ww, wx, wy, wz, aV, wA, wB int32
	var d0, kW, d1, kX, wC, wD, wE, kY, kZ, wF, wG, aW, wH, k0, wI, k1 int32
	var wJ, wK, bp, k2, k3, wL, wM, bR, k4, k5, k6, k7, wN, wO, wP, k8 int32
	var k9, d2, cl, wQ, wR, wS, wT, ak, wU, wV, wW, la, d3, wX, wY, lb int32
	var wZ, w0, lc, ld, w1, w2, w3, le, lf, cm, w4, w5, w6, w7, aX, w8 int32
	var w9, d4, lg, d5, lh, xa, xb, xc, li, lj, xd, xe, q, r, d6, d7 int32
	var lk, xf, xg, b, xh, ll, lm, xi, xj, ln, cn, xk, xl, xm, xn, aY int32
	var xo, xp, xq, xr, lo, xs, xt, lp, lq, lr, ls, lt, co, xu, xv, xw int32
	var xx, aZ, xy, xz, xA, xB, lu, xC, xD, lv, lw, lx, ly, lz, cp, xE int32
	var xF, xG, xH, a0, xI, xJ, xK, xL, lA, xM, xN, lB, lC, lD, lE, lF int32
	var cq, xO, xP, xQ, xR, a1, xS, xT, xU, xV, lG, xW, xX, lH, lI, lJ int32
	var lK, lL, cr, xY, xZ, x0, x1, a2, x2, x3, x4, x5, lM, x6, x7, lN int32
	var lO, lP, lQ, lR, cs, x8, x9, ya, yb, a3, yc, yd, ye, yf, lS, yg int32
	var yh, lT, lU, lV, lW, lX, ct, yi, yj, yk, yl, a4, ym, yn, yo, yp int32
	var lY, yq, yr, lZ, l1, l2, l3, l4, cu, ys, yt, yu, yv, a5, yw, yx int32
	var yy, yz, l5, yA, yB, l6, l7, l8, l9, ma, cv, yC, yD, yE, yF, a6 int32
	var yG, yH, yI, yJ, mb, yK, yL, mc, md, me, mf, mg, cw, yM, yN, yO int32
	var yP, aA, yQ, yR, d8, mh, yS, yT, yU, mi, yV, yW, mj, mk, ml, mm int32
	var mn, cx, yX, yY, yZ, y0, aB, y1, y2, d9, mo, y3, y4, y5, mp, y6 int32
	var y7, mq, mr, ms, mt, mu, cy, y8, y9, za, zb, a7, zc, zd, ze, zf int32
	var mv, zg, zh, mw, mx, my, mz, mA, cz, zi, zj, zk, zl, a8, zm, zn int32
	var zo, zp, mB, zq, zr, mC, mD, mE, mF, mG, cA, zs, zt, zu, zv, a9 int32
	var zw, zx, zy, zz, mH, zA, zB, mI, mJ, mK, mL, mM, cB, zC, zD, zE int32
	var zF, ba, zG, zH, zI, zJ, mN, zK, zL, mO, mP, mQ, mR, zM, zN, bb int32
	var zO, mS, zP, mT, zQ, zR, bq, mU, mV, br, mW, mX, zS, zT, zU, mY int32
	var zV, zW, mZ, m0, m1, m2, zX, zY, bs, zZ, m3, m4, z0, z1, z2, m5 int32
	var m6, m7, m8, m9, na, nb, nc, z3, z4, x, y, nd, ea, eb, ne, z5 int32
	var z6, s, z7, nf, ng, z8, z9, nh, cC, Aa, Ab, Ac, Ad, bc, Ae, Af int32
	var Ag, Ah, ni, Ai, Aj, nj, nk, nl, nm, ah, nn, Ak, Al, Am, An, no int32
	var np, Ao, Ap, Aq, nq, Ar, As, At, Au, cD, Av, Aw, Ax, Ay, aC, Az int32
	var cE, AA, AB, AC, nr, AD, AE, ns, nt, nu, aD, AF, AG, AH, AI, cF int32
	var AJ, AK, AL, AM, ao, AN, AO, ec, nv, cG, AP, AQ, AR, nw, AS, AT int32
	var nx, ny, nz, nA, nB, cH, AU, AV, AW, AX, bd, AY, AZ, A0, A1, nC int32
	var A2, A3, nD, nE, nF, nG, nH, cI, A4, A5, A6, A7, be, A8, A9, Ba int32
	var Bb, nI, Bc, Bd, nJ, nK, nL, nM, Be, Bf, bt, Bg, nN, nO, Bh, Bi int32
	var Bj, nP, nQ, nR, nS, nT, nU, nV, nW, Bk, Bl, X, nX, ai, nY, nZ int32
	var n0, ap, ed, n1, Bm, Bn, aE, n2, Bo, Bp, n3, n4, n5, Bq, Br, bu int32
	var ee, ef, eg, eh, n6, Bs, n7, n8, Bt, Bu, Bv, n9, oa, ob, oc, od int32
	var oe, of, og, bS, oh, Bw, Bx, By, oi, oj, ok, ol, c7, c8, c9, om int32
	var ei, ej, ek, el, em, en, eo, on, C, D, E, F, oo, op, ep, oq int32
	var or, os, ot, ou, ov, eq, ow, ox, d, c, e, f, g, h, oy, oz int32
	var k, l, n, o, p, oA, oB, cJ, cK, cL, cM, K, L, N, O, oC int32
	var oD, cN, cO, cP, da, db, dc, oE, oF, cQ, cR, dd, de, oG, oH, oI int32
	var Bz, BA, BB, er, es, oJ, oK, oL, oM, oN, i, j, BC, oO, BD, BE int32
	var et, oP, df, BF, oQ, oR, BG, BH, BI, BJ, BK, BL, oS, eu int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = o2, ry, rK, r1, sg, sq, sA, sK, sS, s6, tg, tq, tA, tI, tW, tX
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = t7, t8, ui, uj, ur, uF, uG, uQ, u0, u1, vb, vc, vm, vn, vv, vK
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = vU, v4, wc, wk, ws, wA, wU, w8, xo, xy, xI, xS, x2, yc, ym, yw
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = yG, yQ, y1, zc, zm, zw, zG, zZ, Ae, Az, AN, AY, A8, Bg, Bs
	oT = m.G0
	u = oT - 256
	m.G0 = u
	oU = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[138])))
	if ev == 0 {
		goto bX
	}
	if ev != l0 {
		goto bY
	}
	eu = 0
q:
	m.G0 = u + 256
	return eu
bX:
	ew = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ew {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ew + 1
bZ:
	ex = m.G1
	*(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[138]))) = l0
	cS = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[139]))) = cS
	dg = 0
	if cS != 0 {
		goto b0
	}
	i = dg
	j = 1
b:
	BC = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(BC)+uint32(_consts[138])))
	if oO == 0 {
		goto b1
	}
	BD = m.G1
	BE = *(*int32)(unsafe.Add(a, uint32(BD)+uint32(_consts[139])))
	if i^1|base.B2i32(BE == 0) != 0 {
		df = oO
		goto b2
	}
	et = m.G1
	Fn13203(m, et+74446, j, et+2479)
	a = m.M
	oP = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[138])))
	if oP == 0 {
		goto g
	}
	df = oP
b2:
	BF = m.G1
	*(*int32)(unsafe.Add(a, uint32(BF)+uint32(_consts[138]))) = 0
	oQ = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < oQ {
		goto g
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = oR
	if oR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
g:
	BK = m.G1
	BL = *(*int32)(unsafe.Add(a, uint32(BK)+uint32(_consts[138])))
	if BL != 0 {
		goto b3
	}
	oS = -1
b4:
	eu = oS
	goto q
bY:
	oV = m.G1
	oW = m.G6
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	m.Env.PyErr_SetString(m, oX, oV+121272)
	a = m.M
	eu = -1
	goto q
b0:
	ey = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < ey {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = ey + 1
b5:
	ez = m.G1
	eA = m.Env.PyImport_AddModuleRef(m, ez+24444)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[140]))) = eA
	if eA == 0 {
		i = dg
		j = 1
		goto b
	}
	eB = m.G1
	eC = m.Env.PyImport_AddModuleRef(m, eB+78359)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[141]))) = eC
	if eC == 0 {
		i = dg
		j = 1
		goto b
	}
	eD = 0
	dh = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[138])))
	oZ = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[140])))
	o0 = m.Env.PyObject_SetAttrString(m, oY, dh+104043, oZ)
	a = m.M
	if !(eD <= o0) {
		i = eD
		j = 1
		goto b
	}
	o1 = m.G7
	di = *(*int32)(unsafe.Add(a, uint32(o1)))
	if di&-65536 == 51314688 {
		goto b6
	}
	eE = 16
	*(*int32)(unsafe.Add(a, uint32(u+32))) = int32(uint32(di) >> 24)
	*(*int32)(unsafe.Add(a, uint32(u+36))) = int32(uint32(di)>>(uint(eE)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = 64424509443
	dj = m.G1
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = dj + 74451
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = dj + 60639
	eF = u + 48
	o2 = m.Env.PyOS_snprintf(m, eF, int32(200), dj+90976, u+eE)
	a = m.M
	eG = 1
	dk = 0
	o3 = m.Env.PyErr_WarnEx(m, dk, eF, eG)
	a = m.M
	if o3 < dk {
		i = dk
		j = eG
		goto b
	}
b6:
	eH = 0
	o4 = m.G1
	eI = m.Env.PyTuple_New(m, eH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[142]))) = eI
	if eI == 0 {
		i = eH
		j = 1
		goto b
	}
	eJ = 0
	eK = m.G1
	eL = m.Env.PyBytes_FromStringAndSize(m, eK+122975, eJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[143]))) = eL
	if eL == 0 {
		i = eJ
		j = 1
		goto b
	}
	eM = 0
	eN = m.G1
	eO = m.Env.PyUnicode_FromStringAndSize(m, eN+122975, eM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[144]))) = eO
	if eO == 0 {
		i = eM
		j = 1
		goto b
	}
	dl = 0
	ae = m.Env.PyBytes_FromStringAndSize(m, dl, int32(5676))
	a = m.M
	if ae == dl {
		i = dl
		j = 1
		goto b
	}
	bT = ae + 16
	eP = 0
	eQ = eP
	dm = eP
b7:
	o5 = m.G1
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(o5+600432+dm))))
	bv = eQ
	cT = o6 | 65280
	bf = dm + 1
b8:
	if cT&1 == 0 {
		goto b9
	}
	o7 = m.G1
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(o7+600432+bf))))
	*(*uint8)(unsafe.Add(a, uint32(bT+bv))) = uint8(o8)
	eR = 1
	cV = bv + eR
	cW = bf + eR
ca:
	if 5676 <= uint32(cV) {
		goto cb
	}
	if cT&512 == 0 {
		eQ = cV
		dm = cW
		goto b7
	}
	bv = cV
	cT = int32(uint32(cT) >> 1)
	bf = cW
	goto b8
cb:
	if cW != 3540 {
		goto cc
	}
	dr = 0
	ds = dr
	cX = dr
	dt = dr
cd:
	pc = m.G1
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(pc+599280+cX))))
	eV = pd & 127
	eW = 0
	cY = m.Env.PyUnicode_DecodeUTF8(m, bT+ds, eV, eW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = cY
	if cY == eW {
		cZ = cY
		goto r
	}
	if uint32(dt) < 33 {
		cZ = cY
		goto r
	}
	m.Env.PyUnicode_InternInPlace(m, u+48)
	a = m.M
	pe = *(*int32)(unsafe.Add(a, uint32(u)+48))
	cZ = pe
r:
	if cZ != 0 {
		goto ce
	}
	eX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eX {
		goto s
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eY
	if eY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
s:
	oN = 1
cf:
	i = 0
	j = oN
	goto b
b9:
	eS = bf + 2
	o9 = m.G1
	eT = o9 + 600432 + bf
	eU = int32(*(*int8)(unsafe.Add(a, uint32(eT))))
	dn = eU & 255
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(eT+1))))
	if eU <= -1 {
		goto cg
	}
	do = eS
	cU = bU
	dp = dn
t:
	dq = cU + 3
	if dq == 0 {
		goto ch
	}
	base.MemoryCopy(m, bT+bv, bT+(bv-(dp+cU))+-3, dq)
ch:
	cV = dq + bv
	cW = do
	goto ca
cg:
	if !(base.I32_extend8_s(bU) < 0) {
		do = eS
		cU = bU & 31
		dp = bU<<2&384 + dn
		goto t
	}
	pa = m.G1
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(pa+600432+bf+2))))
	do = bf + 3
	cU = pb
	dp = bU<<7&16256 + dn
	goto t
u:
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	i = oL
	j = oM
	goto b
cc:
	Bz = m.G1
	BA = m.G6
	BB = *(*int32)(unsafe.Add(a, uint32(BA)))
	m.Env.PyErr_SetString(m, BB, Bz+89267)
	a = m.M
	er = 1
	es = 0
	oJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < oJ {
		i = es
		j = er
		goto b
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = oK
	if oK != 0 {
		i = es
		j = er
		goto b
	}
	oL = es
	oM = er
	goto u
ci:
	du = eZ
	c0 = -176
cj:
	e1 = m.G1
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(e1+600256+c0+176))))
	e3 = m.Env.PyBytes_FromStringAndSize(m, bT+du, e2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e1+985620+c0+1604))) = e3
	if e3 != 0 {
		goto ck
	}
	dv = 1
	dw = 0
	e4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < e4 {
		i = dw
		j = dv
		goto b
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = e5
	if e5 == 0 {
		oL = dw
		oM = dv
		goto u
	}
	i = dw
	j = dv
	goto b
ce:
	pf = m.G1
	*(*int32)(unsafe.Add(a, uint32(pf+985620+cX+464))) = cZ
	eZ = ds + eV
	e0 = dt + 1
	if e0 != 241 {
		ds = eZ
		cX = cX + 4
		dt = e0
		goto cd
	}
	goto ci
cl:
	e7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < e7 {
		goto v
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = e8
	if e8 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
v:
	dx = 464
cm:
	e9 = 1
	pg = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(pg+985620+dx)))
	pi = m.Env.PyObject_Hash(m, ph)
	a = m.M
	if pi == -1 {
		oN = e9
		goto cf
	}
	fa = dx + 4
	if fa != 1604 {
		dx = fa
		goto cm
	}
	c1 = 0
	pj = m.G1
	fb = m.Env.PyLong_FromLong(m, c1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[145]))) = fb
	if fb == c1 {
		i = c1
		j = e9
		goto b
	}
	fc = 1
	pk = m.G1
	fd = m.Env.PyLong_FromLong(m, fc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[146]))) = fd
	if fd == 0 {
		i = c1
		j = fc
		goto b
	}
	pl = m.Env.PyErr_Occurred(m)
	a = m.M
	if pl != 0 {
		goto e
	}
	pm = m.G8
	*(*int32)(unsafe.Add(a, uint32(u))) = pm
	fe = 1
	bV = m.Env.PyTuple_Pack(m, fe, u)
	a = m.M
	if bV == 0 {
		goto cn
	}
	ff = m.G1
	fg = Fn13176(m, 0, ff+867152, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[147]))) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < fh {
		dy = fg
		goto co
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = fi
	if fi != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
cp:
	pn = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[147])))
	dy = po
co:
	if dy != 0 {
		fj = dy
		goto w
	}
cn:
	pp = m.Env.PyErr_Occurred(m)
	a = m.M
	if pp == 0 {
		goto cq
	}
	i = fe
	j = 1
	goto b
ck:
	e6 = c0 + 4
	if e6 != 0 {
		du = du + e2
		c0 = e6
		goto cj
	}
	goto cl
e:
	oI = 1
	i = oI
	j = oI
	goto b
w:
	fk = m.G1
	fl = Fn13176(m, fj, fk+867240, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[148]))) = fl
	if fl != 0 {
		goto cr
	}
	ps = m.Env.PyErr_Occurred(m)
	a = m.M
	if ps != 0 {
		goto e
	}
cr:
	pt = m.Env.PyErr_Occurred(m)
	a = m.M
	if pt != 0 {
		goto e
	}
	pu = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[149])))
	if pv == 0 {
		goto cs
	}
	dz = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[138])))
	px = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[150])))
	py = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[151])))
	pz = m.Env.PyObject_SetAttr(m, pw, px, py)
	a = m.M
	if pz < 0 {
		goto e
	}
cs:
	dA = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if dA == 0 {
		goto e
	}
	pA = m.G1
	pB = m.Env.PyDict_GetItemString(m, dA, pA+74451)
	a = m.M
	if pB != 0 {
		goto ct
	}
	fm = m.G1
	pC = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[138])))
	pD = m.Env.PyDict_SetItemString(m, dA, fm+74451, pC)
	a = m.M
	if pD < 0 {
		goto e
	}
ct:
	pE = Fn13177(m)
	a = m.M
	if pE < 0 {
		goto e
	}
	pF = Fn13178(m)
	a = m.M
	if pF < 0 {
		goto e
	}
	pG = Fn13179(m)
	a = m.M
	if pG < 0 {
		goto e
	}
	pH = Fn13180(m)
	a = m.M
	if pH < 0 {
		goto e
	}
	pI = Fn13181(m)
	a = m.M
	if pI < 0 {
		goto e
	}
	pJ = Fn13182(m)
	a = m.M
	if pJ < 0 {
		goto e
	}
	pK = Fn13183(m)
	a = m.M
	if pK < 0 {
		goto e
	}
	pL = Fn13184(m)
	a = m.M
	if pL < 0 {
		goto e
	}
	pM = Fn13185(m)
	a = m.M
	if pM < 0 {
		goto e
	}
	pN = Fn13186(m)
	a = m.M
	if pN < 0 {
		goto e
	}
	pO = Fn13187(m)
	a = m.M
	if pO < 0 {
		goto e
	}
	pP = Fn13188(m)
	a = m.M
	if pP < 0 {
		goto e
	}
	pQ = Fn13189(m)
	a = m.M
	if pQ < 0 {
		goto e
	}
	al = 1
	dB = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[139])))
	pS = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[152])))
	pT = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[153])))
	pU = m.Env.PyDict_SetItem(m, pR, pS, pT)
	a = m.M
	if 0 <= pU {
		goto cu
	}
	i = al
	j = 4
	goto b
cq:
	pq = m.G1
	pr = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[147])))
	fj = pr
	goto w
cu:
	dC = 0
	pV = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[154])))
	bw = Fn13190(m, pW, dC, dC)
	a = m.M
	if bw == 0 {
		i = al
		j = 6
		goto b
	}
	fn = m.G1
	pX = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[139])))
	pY = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[154])))
	pZ = m.Env.PyDict_SetItem(m, pX, pY, bw)
	a = m.M
	if 0 <= pZ {
		goto cv
	}
	C = 6
	D = bw
	E = dC
	F = 0
d:
	oo = 0
	d = C
	c = D
	e = E
	f = F
	g = oo
	h = oo
a:
	oy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < oy {
		goto x
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = oz
	if oz != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if e == 0 {
		cJ = d
		cK = f
		cL = g
		cM = h
		goto i
	}
	k = d
	l = e
	n = f
	o = g
	p = h
c:
	oA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < oA {
		cJ = k
		cK = n
		cL = o
		cM = p
		goto i
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = oB
	if oB != 0 {
		cJ = k
		cK = n
		cL = o
		cM = p
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	cJ = k
	cK = n
	cL = o
	cM = p
i:
	if cK == 0 {
		cN = cJ
		cO = cL
		cP = cM
		goto j
	}
	K = cJ
	L = cK
	N = cL
	O = cM
f:
	oC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < oC {
		cN = K
		cO = N
		cP = O
		goto j
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = oD
	if oD != 0 {
		cN = K
		cO = N
		cP = O
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	cN = K
	cO = N
	cP = O
j:
	if cO == 0 {
		cQ = cN
		cR = cP
		goto k
	}
	da = cN
	db = cO
	dc = cP
cw:
	oE = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < oE {
		cQ = da
		cR = dc
		goto k
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = oF
	if oF != 0 {
		cQ = da
		cR = dc
		goto k
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
	cQ = da
	cR = dc
k:
	if cR == 0 {
		i = al
		j = cQ
		goto b
	}
	dd = cQ
	de = cR
cx:
	oG = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < oG {
		i = al
		j = dd
		goto b
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = oH
	if oH != 0 {
		i = al
		j = dd
		goto b
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
	i = al
	j = dd
	goto b
y:
	i = 1
	j = 37
	goto b
z:
	d = ov
	c = eq
	e = ow
	f = ox
	g = eq
	h = 0
	goto a
A:
	ou = 0
	k = or
	l = os
	n = ou
	o = ou
	p = ot
	goto c
B:
	k = op
	l = ep
	n = 0
	o = ep
	p = oq
	goto c
cv:
	fo = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fo {
		goto C
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fp
	if fp != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
C:
	dD = 0
	p0 = m.G1
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[155])))
	bx = Fn13190(m, p1, dD, dD)
	a = m.M
	if bx == 0 {
		i = al
		j = 7
		goto b
	}
	fq = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[139])))
	p3 = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[155])))
	p4 = m.Env.PyDict_SetItem(m, p2, p3, bx)
	a = m.M
	if !(0 <= p4) {
		C = 7
		D = bx
		E = dD
		F = 0
		goto d
	}
	fr = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fr {
		goto D
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = fs
	if fs != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
D:
	dE = 0
	p5 = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[156])))
	by = Fn13190(m, p6, dE, dE)
	a = m.M
	if by == 0 {
		i = al
		j = 8
		goto b
	}
	ft = m.G1
	p7 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[139])))
	p8 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[156])))
	p9 = m.Env.PyDict_SetItem(m, p7, p8, by)
	a = m.M
	if !(0 <= p9) {
		C = 8
		D = by
		E = dE
		F = 0
		goto d
	}
	fu = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fu {
		goto E
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = fv
	if fv != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
E:
	dF = 0
	qa = m.G1
	qb = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[157])))
	bz = Fn13190(m, qb, dF, dF)
	a = m.M
	if bz == 0 {
		i = al
		j = 9
		goto b
	}
	fw = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[139])))
	qd = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[157])))
	qe = m.Env.PyDict_SetItem(m, qc, qd, bz)
	a = m.M
	if !(0 <= qe) {
		C = 9
		D = bz
		E = dF
		F = 0
		goto d
	}
	fx = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < fx {
		goto F
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = fy
	if fy != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
F:
	dG = 0
	qf = m.G1
	qg = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[158])))
	bA = Fn13190(m, qg, dG, dG)
	a = m.M
	if bA == 0 {
		i = al
		j = 10
		goto b
	}
	fz = m.G1
	qh = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[139])))
	qi = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[158])))
	qj = m.Env.PyDict_SetItem(m, qh, qi, bA)
	a = m.M
	if !(0 <= qj) {
		C = 10
		D = bA
		E = dG
		F = 0
		goto d
	}
	fA = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fA {
		goto G
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = fB
	if fB != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
G:
	c2 = 0
	qk = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[159])))
	bB = Fn13190(m, ql, c2, c2)
	a = m.M
	if bB == 0 {
		i = al
		j = 11
		goto b
	}
	fC = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[139])))
	qn = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[159])))
	qo = m.Env.PyDict_SetItem(m, qm, qn, bB)
	a = m.M
	if !(0 <= qo) {
		C = 11
		D = bB
		E = c2
		F = 0
		goto d
	}
	fD = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fD {
		goto H
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = fE
	if fE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
H:
	fF = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = qp
	qq = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[161])))
	bg = Fn13190(m, qq, u+48, 1)
	a = m.M
	if bg == 0 {
		i = 1
		j = 12
		goto b
	}
	fG = 12
	qr = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[160])))
	bC = Fn13191(m, bg, fH)
	a = m.M
	if bC == 0 {
		ei = fG
		ej = bg
		ek = c2
		goto l
	}
	fI = 0
	qs = m.G1
	qt = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[139])))
	qu = m.Env.PyDict_SetItem(m, qt, fH, bC)
	a = m.M
	if fI <= qu {
		goto cy
	}
	C = fG
	D = bg
	E = bC
	F = fI
	goto d
m:
	on = 0
	d = el
	c = em
	e = on
	f = en
	g = eo
	h = on
	goto a
l:
	C = ei
	D = ej
	E = ek
	F = 0
	goto d
cy:
	fJ = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fJ {
		goto I
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = fK
	if fK != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
I:
	fL = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fL {
		goto J
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fM
	if fM != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
J:
	fN = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[139])))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[162])))
	qw = m.Env.PyDict_SetItem(m, qv, fO, fO)
	a = m.M
	if !(0 <= qw) {
		i = 1
		j = 14
		goto b
	}
	fP = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[139])))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[163])))
	qy = m.Env.PyDict_SetItem(m, qx, fQ, fQ)
	a = m.M
	if !(0 <= qy) {
		i = 1
		j = 15
		goto b
	}
	fR = m.G1
	qz = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[139])))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[164])))
	qA = m.Env.PyDict_SetItem(m, qz, fS, fS)
	a = m.M
	if !(0 <= qA) {
		i = 1
		j = 16
		goto b
	}
	fT = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[139])))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[165])))
	qC = m.Env.PyDict_SetItem(m, qB, fU, fU)
	a = m.M
	if !(0 <= qC) {
		i = 1
		j = 17
		goto b
	}
	fV = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[139])))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[166])))
	qE = m.Env.PyDict_SetItem(m, qD, fW, fW)
	a = m.M
	if !(0 <= qE) {
		i = 1
		j = 20
		goto b
	}
	fX = m.G1
	qF = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[139])))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[167])))
	qG = m.Env.PyDict_SetItem(m, qF, fY, fY)
	a = m.M
	if !(0 <= qG) {
		i = 1
		j = 21
		goto b
	}
	fZ = m.G1
	qH = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[139])))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[168])))
	qI = m.Env.PyDict_SetItem(m, qH, f0, f0)
	a = m.M
	if !(0 <= qI) {
		i = 1
		j = 23
		goto b
	}
	f1 = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[139])))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[169])))
	qK = m.Env.PyDict_SetItem(m, qJ, f2, f2)
	a = m.M
	if !(0 <= qK) {
		i = 1
		j = 25
		goto b
	}
	f3 = m.G1
	qL = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[139])))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[170])))
	qM = m.Env.PyDict_SetItem(m, qL, f4, f4)
	a = m.M
	if !(0 <= qM) {
		i = 1
		j = 26
		goto b
	}
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		i = 1
		j = 29
		goto b
	}
	bD = 29
	qN = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(qN)+uint32(_consts[166])))
	bE = Fn13192(m, qO)
	a = m.M
	if bE == 0 {
		f5 = 0
		C = bD
		D = G
		E = f5
		F = f5
		goto d
	}
	f6 = 0
	qP = m.G1
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[171])))
	qR = m.Env.PyDict_SetItem(m, G, bE, qQ)
	a = m.M
	if qR < f6 {
		C = bD
		D = G
		E = bE
		F = f6
		goto d
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < f7 {
		goto K
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = f8
	if f8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
K:
	qS = m.G1
	qT = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[167])))
	bF = Fn13192(m, qT)
	a = m.M
	if bF == 0 {
		f9 = 0
		C = 30
		D = G
		E = f9
		F = f9
		goto d
	}
	ga = 0
	qU = m.G1
	qV = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[172])))
	qW = m.Env.PyDict_SetItem(m, G, bF, qV)
	a = m.M
	if qW < ga {
		C = bD
		D = G
		E = bF
		F = ga
		goto d
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gb {
		goto L
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gc
	if gc != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
L:
	qX = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[168])))
	bG = Fn13192(m, qY)
	a = m.M
	if bG == 0 {
		gd = 0
		C = 31
		D = G
		E = gd
		F = gd
		goto d
	}
	ge = 0
	qZ = m.G1
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[173])))
	q1 = m.Env.PyDict_SetItem(m, G, bG, q0)
	a = m.M
	if q1 < ge {
		C = bD
		D = G
		E = bG
		F = ge
		goto d
	}
	gf = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gf {
		goto M
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gg
	if gg != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
M:
	q2 = m.G1
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[169])))
	bH = Fn13192(m, q3)
	a = m.M
	if bH == 0 {
		gh = 0
		C = 32
		D = G
		E = gh
		F = gh
		goto d
	}
	gi = 0
	q4 = m.G1
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)+uint32(_consts[173])))
	q6 = m.Env.PyDict_SetItem(m, G, bH, q5)
	a = m.M
	if q6 < gi {
		C = bD
		D = G
		E = bH
		F = gi
		goto d
	}
	gj = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gj {
		goto N
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gk
	if gk != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
N:
	q7 = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[170])))
	bI = Fn13192(m, q8)
	a = m.M
	if bI == 0 {
		gl = 0
		C = 33
		D = G
		E = gl
		F = gl
		goto d
	}
	gm = 0
	q9 = m.G1
	ra = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[174])))
	rb = m.Env.PyDict_SetItem(m, G, bI, ra)
	a = m.M
	if rb < gm {
		C = bD
		D = G
		E = bI
		F = gm
		goto d
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gn {
		goto O
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = gp
	if gp != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
O:
	gq = 0
	gr = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[139])))
	rd = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[175])))
	re = m.Env.PyDict_SetItem(m, rc, rd, G)
	a = m.M
	if !(gq <= re) {
		C = 28
		D = G
		E = gq
		F = 0
		goto d
	}
	gs = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gs {
		goto P
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gt
	if gt != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
P:
	rf = m.G1
	rg = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[155])))
	aF = Fn13192(m, rg)
	a = m.M
	if aF == 0 {
		goto y
	}
	rh = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[176])))
	ri = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(ri)+72))
	if gv == 0 {
		goto cz
	}
	rj = m.T0[gv].(func(*base.Module, int32, int32) int32)(m, aF, gu)
	a = m.M
	bJ = rj
cA:
	if bJ != 0 {
		goto cB
	}
	gw = 0
	K = 37
	L = aF
	N = gw
	O = gw
	goto f
cz:
	rk = m.Env.PyObject_GetAttr(m, aF, gu)
	a = m.M
	bJ = rk
	goto cA
cB:
	gx = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gx {
		goto Q
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gy
	if gy != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = 0
	rl = m.G1
	rm = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(u)+52)) = rm
	bK = Fn13193(m, bJ, u+52, -2147483647)
	a = m.M
	gz = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gz {
		goto R
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gA
	if gA != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
R:
	if bK == 0 {
		goto y
	}
	bW = 0
	gB = m.G1
	rn = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[139])))
	ro = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[178])))
	rp = m.Env.PyDict_SetItem(m, rn, ro, bK)
	a = m.M
	if !(bW <= rp) {
		C = 37
		D = bK
		E = 0
		F = bW
		goto d
	}
	gC = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gC {
		goto S
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gD
	if gD != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
S:
	rq = m.G11
	rr = *(*int32)(unsafe.Add(a, uint32(rq)))
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = rr
	Y = m.Env.PyTuple_FromArray(m, u+48, int32(1))
	a = m.M
	if Y == 0 {
		i = 1
		j = 39
		goto b
	}
	gE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gE {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = gE + 1
cC:
	c3 = 39
	aj = Fn13194(m, Y)
	a = m.M
	if aj == 0 {
		ov = c3
		eq = Y
		ow = 0
		ox = bW
		goto z
	}
	gF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gF {
		goto T
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gG
	if gG != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
T:
	aq = Fn13195(m, aj)
	a = m.M
	if aq == 0 {
		C = c3
		D = Y
		E = aj
		F = bW
		goto d
	}
	dH = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[179])))
	rs = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[180])))
	rt = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[181])))
	aG = Fn13196(m, aq, aj, gH, gH, rs, rt)
	a = m.M
	if aG == 0 {
		d = c3
		c = Y
		e = aj
		f = bW
		g = aq
		h = 0
		goto a
	}
	if aj == Y {
		goto cD
	}
	gI = 0
	ru = m.G1
	rv = m.Env.PyDict_SetItemString(m, aG, ru+104136, Y)
	a = m.M
	if rv < gI {
		gN = c3
		gO = Y
		gP = gI
		goto U
	}
cD:
	gJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gJ {
		goto V
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gK
	if gK != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
V:
	rw = m.G1
	rx = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[179])))
	bh = Fn13197(m, aq, rx, aj, aG)
	a = m.M
	if bh != 0 {
		goto cE
	}
	k = 39
	l = aj
	n = aG
	o = aq
	p = 0
	goto c
cF:
	gQ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gQ {
		goto W
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gR
	if gR != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
W:
	gS = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gS {
		goto X
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gT
	if gT != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
X:
	gU = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gU {
		goto Y
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gV
	if gV != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
Y:
	gW = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gW {
		goto Z
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gX
	if gX != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
Z:
	rC = m.G1
	rD = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[179])))
	bL = Fn13192(m, rD)
	a = m.M
	if bL != 0 {
		goto cG
	}
	i = 1
	j = 43
	goto b
U:
	d = gN
	c = gO
	e = aj
	f = aG
	g = aq
	h = gP
	goto a
cE:
	ry = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bh)
	a = m.M
	gL = 0
	gM = m.G1
	rz = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[139])))
	rA = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[179])))
	rB = m.Env.PyDict_SetItem(m, rz, rA, bh)
	a = m.M
	if gL <= rB {
		goto cF
	}
	gN = 39
	gO = bh
	gP = gL
	goto U
cG:
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = bL
	gY = 43
	dI = 0
	Z = m.Env.PyTuple_FromArray(m, u+48, int32(1))
	a = m.M
	if Z == dI {
		or = gY
		os = bL
		ot = dI
		goto A
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gZ {
		goto aa
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = g0
	if g0 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
aa:
	g1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < g1 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = g1 + 1
cH:
	af = Fn13194(m, Z)
	a = m.M
	if af == 0 {
		op = gY
		ep = Z
		oq = dI
		goto B
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < g2 {
		goto ab
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = g3
	if g3 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ab:
	am = Fn13195(m, af)
	a = m.M
	if am == 0 {
		K = 43
		L = af
		N = Z
		O = 0
		goto f
	}
	dJ = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[182])))
	rE = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[180])))
	rF = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[183])))
	ar = Fn13196(m, am, af, g4, g4, rE, rF)
	a = m.M
	if ar == 0 {
		k = 43
		l = am
		n = af
		o = Z
		p = 0
		goto c
	}
	if af == Z {
		goto cI
	}
	g5 = 0
	rG = m.G1
	rH = m.Env.PyDict_SetItemString(m, ar, rG+104136, Z)
	a = m.M
	if !(g5 <= rH) {
		d = 43
		c = ar
		e = am
		f = af
		g = Z
		h = g5
		goto a
	}
cI:
	g6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < g6 {
		goto ac
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = g7
	if g7 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ac:
	g8 = 43
	rI = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[182])))
	bi = Fn13197(m, am, rJ, af, ar)
	a = m.M
	if bi == 0 {
		C = g8
		D = ar
		E = am
		F = af
		goto d
	}
	rK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bi)
	a = m.M
	g9 = 0
	ha = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[139])))
	rM = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[182])))
	rN = m.Env.PyDict_SetItem(m, rL, rM, bi)
	a = m.M
	if rN < g9 {
		d = g8
		c = ar
		e = am
		f = af
		g = bi
		h = g9
		goto a
	}
	hb = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hb {
		goto ad
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hc
	if hc != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
ad:
	hd = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hd {
		goto ae
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = he
	if he != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ae:
	hf = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hf {
		goto af
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hg
	if hg != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
af:
	hh = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hh {
		goto ag
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hi
	if hi != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ag:
	rO = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[184])))
	bM = Fn13192(m, rP)
	a = m.M
	if bM == 0 {
		i = 1
		j = 47
		goto b
	}
	dK = 0
	hj = m.G1
	rQ = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[139])))
	rR = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[184])))
	rS = m.Env.PyDict_SetItem(m, rQ, rR, bM)
	a = m.M
	if !(dK <= rS) {
		K = 47
		L = bM
		N = 0
		O = dK
		goto f
	}
	hk = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hk {
		goto ah
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hl
	if hl != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
ah:
	rT = m.G1
	rU = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[179])))
	bN = Fn13192(m, rU)
	a = m.M
	if bN == 0 {
		i = 1
		j = 49
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = bN
	U = m.Env.PyTuple_FromArray(m, u+48, int32(1))
	a = m.M
	if U == 0 {
		K = 49
		L = bN
		N = 0
		O = dK
		goto f
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hm {
		goto ai
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = hn
	if hn != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
ai:
	ho = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ho {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ho + 1
cJ:
	ag = Fn13194(m, U)
	a = m.M
	if ag == 0 {
		hp = 0
		k = 49
		l = U
		n = U
		o = hp
		p = hp
		goto c
	}
	hq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hq {
		goto aj
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hr
	if hr != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aj:
	bX = 49
	dL = 0
	an = Fn13195(m, ag)
	a = m.M
	if an == dL {
		ee = bX
		ef = ag
		eg = U
		eh = dL
		goto n
	}
	dM = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[185])))
	rV = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[180])))
	rW = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[186])))
	as = Fn13196(m, an, ag, hs, hs, rV, rW)
	a = m.M
	if as != 0 {
		goto cK
	}
	d = bX
	c = ag
	e = U
	f = an
	g = 0
	h = dL
	goto a
h:
	om = 0
	k = c7
	l = c8
	n = c9
	o = om
	p = om
	goto c
ak:
	K = 255
	L = ok
	N = 0
	O = ol
	goto f
cL:
	Bs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bu)
	a = m.M
	n7 = 0
	n8 = m.G1
	Bt = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[139])))
	Bu = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[187])))
	Bv = m.Env.PyDict_SetItem(m, Bt, Bu, bu)
	a = m.M
	if Bv < n7 {
		d = n5
		c = aE
		e = ap
		f = bu
		g = n7
		h = ai
		goto a
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < n9 {
		goto al
	}
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = oa
	if oa != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
al:
	ob = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ob {
		goto am
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = oc
	if oc != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
am:
	od = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < od {
		goto an
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = oe
	if oe != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
an:
	of = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < of {
		goto ao
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = og
	if og != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ao:
	bS = m.Env.PyDict_New(m)
	a = m.M
	if bS == 0 {
		goto e
	}
	oh = m.G1
	Bw = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[139])))
	Bx = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[188])))
	By = m.Env.PyDict_SetItem(m, Bw, Bx, bS)
	a = m.M
	if 0 <= By {
		goto cM
	}
	dd = 1
	de = bS
	goto cx
n:
	n6 = 0
	d = ee
	c = ef
	e = eg
	f = n6
	g = n6
	h = eh
	goto a
cK:
	if ag == U {
		goto cN
	}
	ht = 0
	rX = m.G1
	rY = m.Env.PyDict_SetItemString(m, as, rX+104136, U)
	a = m.M
	if rY < ht {
		d = bX
		c = ag
		e = U
		f = an
		g = as
		h = ht
		goto a
	}
cN:
	hu = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hu {
		goto ap
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hv
	if hv != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ap:
	rZ = m.G1
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[185])))
	bj = Fn13197(m, an, r0, ag, as)
	a = m.M
	if bj == 0 {
		el = bX
		em = ag
		en = an
		eo = as
		goto m
	}
	r1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bj)
	a = m.M
	hw = 0
	hx = m.G1
	r2 = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[139])))
	r3 = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[185])))
	r4 = m.Env.PyDict_SetItem(m, r2, r3, bj)
	a = m.M
	if r4 < hw {
		d = bX
		c = ag
		e = bj
		f = an
		g = as
		h = hw
		goto a
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hy {
		goto aq
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = hz
	if hz != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aq:
	hA = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hA {
		goto ar
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hB
	if hB != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ar:
	hC = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hC {
		goto as
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hD
	if hD != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
as:
	hE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hE {
		goto at
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hF
	if hF != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
at:
	r5 = m.G1
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[189])))
	H = Fn13194(m, r6)
	a = m.M
	if H == 0 {
		i = 1
		j = 53
		goto b
	}
	bY = 53
	dN = 0
	S = Fn13195(m, H)
	a = m.M
	if S == dN {
		ei = bY
		ej = H
		ek = dN
		goto l
	}
	dO = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[190])))
	r7 = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[180])))
	r8 = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[191])))
	v = Fn13196(m, S, H, hG, hG, r7, r8)
	a = m.M
	if v == 0 {
		C = bY
		D = H
		E = dN
		F = S
		goto d
	}
	r9 = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[189])))
	if H == hH {
		goto cO
	}
	hI = 0
	sa = m.G1
	sb = m.Env.PyDict_SetItemString(m, v, sa+104136, hH)
	a = m.M
	if !(hI <= sb) {
		d = bY
		c = H
		e = hI
		f = S
		g = v
		h = 0
		goto a
	}
cO:
	hJ = 0
	bZ = m.G1
	sc = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[192])))
	sd = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[180])))
	se = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[139])))
	sf = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[193])))
	aH = Fn13198(m, bZ+866448, sc, hJ, sd, se, sf)
	a = m.M
	if aH == 0 {
		d = 55
		c = H
		e = 0
		f = S
		g = v
		h = hJ
		goto a
	}
	sg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aH)
	a = m.M
	sh = *(*int32)(unsafe.Add(a, uint32(v)+4))
	si = m.G9
	sj = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[194])))
	if sh != si {
		goto cP
	}
	sk = m.Env.PyDict_SetItem(m, v, hK, aH)
	a = m.M
	hL = sk
cQ:
	hM = 0
	if hM <= hL {
		goto cR
	}
	d = 55
	c = H
	e = aH
	f = S
	g = v
	h = hM
	goto a
cP:
	sl = m.Env.PyObject_SetItem(m, v, hK, aH)
	a = m.M
	hL = sl
	goto cQ
cR:
	hN = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hN {
		goto au
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hO
	if hO != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
au:
	hP = 0
	b0 = m.G1
	sm = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[195])))
	sn = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[180])))
	so = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[139])))
	sp = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[196])))
	aI = Fn13198(m, b0+866464, sm, hP, sn, so, sp)
	a = m.M
	if aI == 0 {
		d = 59
		c = H
		e = 0
		f = S
		g = v
		h = hP
		goto a
	}
	sq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aI)
	a = m.M
	sr = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ss = m.G9
	st = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(st)+uint32(_consts[197])))
	if sr != ss {
		goto cS
	}
	su = m.Env.PyDict_SetItem(m, v, hQ, aI)
	a = m.M
	hR = su
cT:
	hS = 0
	if hS <= hR {
		goto cU
	}
	d = 59
	c = H
	e = aI
	f = S
	g = v
	h = hS
	goto a
cS:
	sv = m.Env.PyObject_SetItem(m, v, hQ, aI)
	a = m.M
	hR = sv
	goto cT
cU:
	hT = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hT {
		goto av
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hU
	if hU != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
av:
	hV = 0
	b1 = m.G1
	sw = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[198])))
	sx = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[180])))
	sy = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[139])))
	sz = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[199])))
	aJ = Fn13198(m, b1+866480, sw, hV, sx, sy, sz)
	a = m.M
	if aJ == 0 {
		d = 62
		c = H
		e = 0
		f = S
		g = v
		h = hV
		goto a
	}
	sA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	sB = *(*int32)(unsafe.Add(a, uint32(v)+4))
	sC = m.G9
	sD = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[200])))
	if sB != sC {
		goto cV
	}
	sE = m.Env.PyDict_SetItem(m, v, hW, aJ)
	a = m.M
	hX = sE
cW:
	hY = 0
	if hY <= hX {
		goto cX
	}
	d = 62
	c = H
	e = aJ
	f = S
	g = v
	h = hY
	goto a
cV:
	sF = m.Env.PyObject_SetItem(m, v, hW, aJ)
	a = m.M
	hX = sF
	goto cW
cX:
	hZ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < hZ {
		goto aw
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = h0
	if h0 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aw:
	h1 = 0
	b2 = m.G1
	sG = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[201])))
	sH = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[180])))
	sI = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[139])))
	sJ = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[202])))
	aK = Fn13198(m, b2+866496, sG, h1, sH, sI, sJ)
	a = m.M
	if aK == 0 {
		d = 65
		c = H
		e = 0
		f = S
		g = v
		h = h1
		goto a
	}
	sK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	sL = *(*int32)(unsafe.Add(a, uint32(v)+4))
	sM = m.G9
	sN = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[203])))
	if sL != sM {
		goto cY
	}
	sO = m.Env.PyDict_SetItem(m, v, h2, aK)
	a = m.M
	h3 = sO
cZ:
	h4 = 0
	if h4 <= h3 {
		goto c0
	}
	d = 65
	c = H
	e = aK
	f = S
	g = v
	h = h4
	goto a
cY:
	sP = m.Env.PyObject_SetItem(m, v, h2, aK)
	a = m.M
	h3 = sP
	goto cZ
c0:
	h5 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < h5 {
		goto ax
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = h6
	if h6 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ax:
	sQ = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[190])))
	bk = Fn13197(m, S, sR, H, v)
	a = m.M
	if bk == 0 {
		el = bY
		em = H
		en = S
		eo = v
		goto m
	}
	sS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bk)
	a = m.M
	h7 = 0
	h8 = m.G1
	sT = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[139])))
	sU = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[190])))
	sV = m.Env.PyDict_SetItem(m, sT, sU, bk)
	a = m.M
	if sV < h7 {
		d = bY
		c = H
		e = bk
		f = S
		g = v
		h = h7
		goto a
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < h9 {
		goto ay
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = ia
	if ia != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
ay:
	ib = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ib {
		goto az
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ic
	if ic != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
az:
	id = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < id {
		goto aA
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ie
	if ie != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aA:
	ig = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ig {
		goto aB
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ih
	if ih != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aB:
	sW = m.G1
	sX = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[190])))
	bO = Fn13192(m, sX)
	a = m.M
	if bO == 0 {
		i = 1
		j = 68
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = bO
	ii = 68
	dP = 0
	V = m.Env.PyTuple_FromArray(m, u+48, int32(1))
	a = m.M
	if V == dP {
		ei = ii
		ej = bO
		ek = dP
		goto l
	}
	ij = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ij {
		goto aC
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = ik
	if ik != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
aC:
	il = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < il {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = il + 1
c1:
	I = Fn13194(m, V)
	a = m.M
	if I == 0 {
		im = 0
		d = ii
		c = V
		e = dP
		f = V
		g = im
		h = im
		goto a
	}
	in = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < in {
		goto aD
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = io
	if io != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aD:
	T = Fn13195(m, I)
	a = m.M
	if T == 0 {
		K = 68
		L = V
		N = I
		O = 0
		goto f
	}
	c4 = 68
	dQ = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[204])))
	sY = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[180])))
	sZ = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[205])))
	w = Fn13196(m, T, I, ip, ip, sY, sZ)
	a = m.M
	if w == 0 {
		el = c4
		em = T
		en = V
		eo = I
		goto m
	}
	if I == V {
		goto c2
	}
	iq = 0
	s0 = m.G1
	s1 = m.Env.PyDict_SetItemString(m, w, s0+104136, V)
	a = m.M
	if s1 < iq {
		d = c4
		c = T
		e = w
		f = V
		g = I
		h = iq
		goto a
	}
c2:
	ir = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ir {
		goto aE
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = is
	if is != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aE:
	it = 0
	b3 = m.G1
	s2 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[206])))
	s3 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[180])))
	s4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[139])))
	s5 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[207])))
	aL = Fn13198(m, b3+866512, s2, it, s3, s4, s5)
	a = m.M
	if aL == 0 {
		d = 71
		c = T
		e = w
		f = it
		g = I
		h = 0
		goto a
	}
	s6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	s7 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	s8 = m.G9
	s9 = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[194])))
	if s7 != s8 {
		goto c3
	}
	ta = m.Env.PyDict_SetItem(m, w, iu, aL)
	a = m.M
	iv = ta
c4:
	iw = 0
	if iw <= iv {
		goto c5
	}
	d = 71
	c = T
	e = w
	f = aL
	g = I
	h = iw
	goto a
c3:
	tb = m.Env.PyObject_SetItem(m, w, iu, aL)
	a = m.M
	iv = tb
	goto c4
c5:
	ix = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ix {
		goto aF
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = iy
	if iy != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aF:
	iz = 0
	b4 = m.G1
	tc = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[208])))
	td = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[180])))
	te = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[139])))
	tf = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[209])))
	aM = Fn13198(m, b4+866528, tc, iz, td, te, tf)
	a = m.M
	if aM == 0 {
		d = 75
		c = T
		e = w
		f = iz
		g = I
		h = 0
		goto a
	}
	tg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	th = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ti = m.G9
	tj = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[197])))
	if th != ti {
		goto c6
	}
	tk = m.Env.PyDict_SetItem(m, w, iA, aM)
	a = m.M
	iB = tk
c7:
	iC = 0
	if iC <= iB {
		goto c8
	}
	d = 75
	c = T
	e = w
	f = aM
	g = I
	h = iC
	goto a
c6:
	tl = m.Env.PyObject_SetItem(m, w, iA, aM)
	a = m.M
	iB = tl
	goto c7
c8:
	iD = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < iD {
		goto aG
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = iE
	if iE != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aG:
	iF = 0
	b5 = m.G1
	tm = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[210])))
	tn = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[180])))
	to = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[139])))
	tp = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[211])))
	aN = Fn13198(m, b5+866544, tm, iF, tn, to, tp)
	a = m.M
	if aN == 0 {
		d = 80
		c = T
		e = w
		f = iF
		g = I
		h = 0
		goto a
	}
	tq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	tr = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ts = m.G9
	tt = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[200])))
	if tr != ts {
		goto c9
	}
	tu = m.Env.PyDict_SetItem(m, w, iG, aN)
	a = m.M
	iH = tu
da:
	iI = 0
	if iI <= iH {
		goto db
	}
	d = 80
	c = T
	e = w
	f = aN
	g = I
	h = iI
	goto a
c9:
	tv = m.Env.PyObject_SetItem(m, w, iG, aN)
	a = m.M
	iH = tv
	goto da
db:
	iJ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < iJ {
		goto aH
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = iK
	if iK != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aH:
	iL = 0
	b6 = m.G1
	tw = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[212])))
	tx = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[180])))
	ty = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[139])))
	tz = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[213])))
	aO = Fn13198(m, b6+866560, tw, iL, tx, ty, tz)
	a = m.M
	if aO == 0 {
		d = 85
		c = T
		e = w
		f = iL
		g = I
		h = 0
		goto a
	}
	tA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	tB = *(*int32)(unsafe.Add(a, uint32(w)+4))
	tC = m.G9
	tD = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[203])))
	if tB != tC {
		goto dc
	}
	tE = m.Env.PyDict_SetItem(m, w, iM, aO)
	a = m.M
	iN = tE
dd:
	iO = 0
	if iO <= iN {
		goto de
	}
	d = 85
	c = T
	e = w
	f = aO
	g = I
	h = iO
	goto a
dc:
	tF = m.Env.PyObject_SetItem(m, w, iM, aO)
	a = m.M
	iN = tF
	goto dd
de:
	iP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < iP {
		goto aI
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = iQ
	if iQ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aI:
	tG = m.G1
	tH = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[204])))
	bl = Fn13197(m, T, tH, I, w)
	a = m.M
	if bl == 0 {
		iR = 0
		d = c4
		c = T
		e = w
		f = iR
		g = I
		h = iR
		goto a
	}
	tI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bl)
	a = m.M
	iS = 0
	iT = m.G1
	tJ = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[139])))
	tK = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[204])))
	tL = m.Env.PyDict_SetItem(m, tJ, tK, bl)
	a = m.M
	if tL < iS {
		d = c4
		c = T
		e = w
		f = bl
		g = I
		h = iS
		goto a
	}
	iU = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < iU {
		goto aJ
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = iV
	if iV != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aJ:
	iW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < iW {
		goto aK
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = iX
	if iX != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aK:
	iY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < iY {
		goto aL
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = iZ
	if iZ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aL:
	i0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < i0 {
		goto aM
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = i1
	if i1 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aM:
	tM = m.G1
	tN = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[190])))
	bP = Fn13192(m, tN)
	a = m.M
	if bP == 0 {
		i = 1
		j = 90
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = bP
	aa = m.Env.PyTuple_FromArray(m, u+48, int32(1))
	a = m.M
	if aa == 0 {
		da = 90
		db = bP
		dc = 0
		goto cw
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < i2 {
		goto aN
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = i3
	if i3 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
aN:
	i4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < i4 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = i4 + 1
df:
	c5 = 90
	P = Fn13194(m, aa)
	a = m.M
	if P == 0 {
		i5 = 0
		ov = c5
		eq = aa
		ow = i5
		ox = i5
		goto z
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < i6 {
		goto aO
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = i7
	if i7 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aO:
	dR = 0
	W = Fn13195(m, P)
	a = m.M
	if W == dR {
		ee = c5
		ef = aa
		eg = P
		eh = dR
		goto n
	}
	dS = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[214])))
	tO = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[180])))
	tP = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[215])))
	z = Fn13196(m, W, P, i8, i8, tO, tP)
	a = m.M
	if z == 0 {
		d = c5
		c = aa
		e = P
		f = 0
		g = W
		h = dR
		goto a
	}
	if P == aa {
		goto dg
	}
	i9 = 0
	tQ = m.G1
	tR = m.Env.PyDict_SetItemString(m, z, tQ+104136, aa)
	a = m.M
	if tR < i9 {
		d = c5
		c = aa
		e = P
		f = z
		g = W
		h = i9
		goto a
	}
dg:
	ja = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ja {
		goto aP
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = jb
	if jb != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aP:
	jc = 0
	ad = m.Env.PyList_New(m, jc)
	a = m.M
	if ad == 0 {
		k = 90
		l = P
		n = z
		o = W
		p = jc
		goto c
	}
	jd = 93
	dT = 0
	b7 = m.G1
	tS = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[216])))
	tT = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[180])))
	tU = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[139])))
	tV = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[217])))
	at = Fn13198(m, b7+866576, tS, dT, tT, tU, tV)
	a = m.M
	if at == dT {
		d = jd
		c = ad
		e = P
		f = z
		g = W
		h = dT
		goto a
	}
	tW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	tX = m.Env.PyList_Append(m, ad, at)
	a = m.M
	tY = *(*int32)(unsafe.Add(a, uint32(z)+4))
	tZ = m.G9
	t0 = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[197])))
	if tY != tZ {
		goto dh
	}
	t1 = m.Env.PyDict_SetItem(m, z, je, at)
	a = m.M
	jf = t1
di:
	if 0 <= jf {
		goto dj
	}
	d = jd
	c = ad
	e = P
	f = z
	g = W
	h = at
	goto a
dh:
	t2 = m.Env.PyObject_SetItem(m, z, je, at)
	a = m.M
	jf = t2
	goto di
dj:
	jg = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jg {
		goto aQ
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = jh
	if jh != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aQ:
	ji = 97
	dU = 0
	b8 = m.G1
	t3 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[218])))
	t4 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[180])))
	t5 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[139])))
	t6 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[219])))
	au = Fn13198(m, b8+866592, t3, dU, t4, t5, t6)
	a = m.M
	if au == dU {
		d = ji
		c = ad
		e = P
		f = z
		g = W
		h = dU
		goto a
	}
	t7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	t8 = m.Env.PyList_Append(m, ad, au)
	a = m.M
	t9 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ua = m.G9
	ub = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[200])))
	if t9 != ua {
		goto dk
	}
	uc = m.Env.PyDict_SetItem(m, z, jj, au)
	a = m.M
	jk = uc
dl:
	if 0 <= jk {
		goto dm
	}
	d = ji
	c = ad
	e = P
	f = z
	g = W
	h = au
	goto a
dk:
	ud = m.Env.PyObject_SetItem(m, z, jj, au)
	a = m.M
	jk = ud
	goto dl
dm:
	jl = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < jl {
		goto aR
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = jm
	if jm != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aR:
	jn = 101
	dV = 0
	b9 = m.G1
	ue = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[220])))
	uf = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[180])))
	ug = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[139])))
	uh = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[221])))
	av = Fn13198(m, b9+866608, ue, dV, uf, ug, uh)
	a = m.M
	if av == dV {
		d = jn
		c = ad
		e = P
		f = z
		g = W
		h = dV
		goto a
	}
	ui = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	uj = m.Env.PyList_Append(m, ad, av)
	a = m.M
	uk = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ul = m.G9
	um = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[203])))
	if uk != ul {
		goto dn
	}
	un = m.Env.PyDict_SetItem(m, z, jo, av)
	a = m.M
	jp = un
do:
	if 0 <= jp {
		goto dp
	}
	d = jn
	c = ad
	e = P
	f = z
	g = W
	h = av
	goto a
dn:
	uo = m.Env.PyObject_SetItem(m, z, jo, av)
	a = m.M
	jp = uo
	goto do
dp:
	jq = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < jq {
		goto aS
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = jr
	if jr != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aS:
	up = m.G1
	uq = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[214])))
	aP = Fn13197(m, W, uq, P, z)
	a = m.M
	if aP == 0 {
		d = 90
		c = ad
		e = P
		f = z
		g = W
		h = 0
		goto a
	}
	ur = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	Fn13199(m, ad, aP)
	a = m.M
	js = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < js {
		goto aT
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = jt
	if jt != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aT:
	ju = m.G1
	us = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[139])))
	ut = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[214])))
	uu = m.Env.PyDict_SetItem(m, us, ut, aP)
	a = m.M
	if !(0 <= uu) {
		k = 90
		l = P
		n = z
		o = W
		p = aP
		goto c
	}
	jv = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < jv {
		goto aU
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = jw
	if jw != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aU:
	jx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < jx {
		goto aV
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = jy
	if jy != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aV:
	jz = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < jz {
		goto aW
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = jA
	if jA != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aW:
	jB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < jB {
		goto aX
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = jC
	if jC != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aX:
	uv = m.G1
	uw = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[190])))
	bQ = Fn13192(m, uw)
	a = m.M
	if bQ == 0 {
		i = 1
		j = 105
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = bQ
	jD = 105
	dW = 0
	ab = m.Env.PyTuple_FromArray(m, u+48, int32(1))
	a = m.M
	if ab == dW {
		or = jD
		os = bQ
		ot = dW
		goto A
	}
	jE = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < jE {
		goto aY
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = jF
	if jF != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aY:
	jG = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < jG {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = jG + 1
dq:
	A = Fn13194(m, ab)
	a = m.M
	if A == 0 {
		op = jD
		ep = ab
		oq = dW
		goto B
	}
	jH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < jH {
		goto aZ
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = jI
	if jI != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aZ:
	J = Fn13195(m, A)
	a = m.M
	if J == 0 {
		K = 105
		L = A
		N = ab
		O = 0
		goto f
	}
	c6 = 105
	dX = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[222])))
	ux = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[180])))
	uy = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[223])))
	t = Fn13196(m, J, A, jJ, jJ, ux, uy)
	a = m.M
	if t == 0 {
		k = c6
		l = J
		n = A
		o = ab
		p = 0
		goto c
	}
	if A == ab {
		goto dr
	}
	uz = m.G1
	uA = m.Env.PyDict_SetItemString(m, t, uz+104136, ab)
	a = m.M
	if uA < 0 {
		k = c6
		l = J
		n = A
		o = ab
		p = t
		goto c
	}
dr:
	jK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < jK {
		goto a0
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = jL
	if jL != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
a0:
	Q = m.Env.PyList_New(m, int32(0))
	a = m.M
	if Q == 0 {
		k = c6
		l = J
		n = A
		o = 0
		p = t
		goto c
	}
	ca = m.G1
	uB = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[224])))
	uC = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[180])))
	uD = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[139])))
	uE = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[225])))
	aw = Fn13198(m, ca+866624, uB, 0, uC, uD, uE)
	a = m.M
	if aw == 0 {
		k = 108
		l = J
		n = A
		o = Q
		p = t
		goto c
	}
	uF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	uG = m.Env.PyList_Append(m, Q, aw)
	a = m.M
	uH = *(*int32)(unsafe.Add(a, uint32(t)+4))
	uI = m.G9
	uJ = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(uJ)+uint32(_consts[194])))
	if uH != uI {
		goto ds
	}
	uK = m.Env.PyDict_SetItem(m, t, jM, aw)
	a = m.M
	jN = uK
dt:
	if 0 <= jN {
		goto du
	}
	d = 108
	c = aw
	e = J
	f = A
	g = Q
	h = t
	goto a
ds:
	uL = m.Env.PyObject_SetItem(m, t, jM, aw)
	a = m.M
	jN = uL
	goto dt
du:
	jO = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < jO {
		goto a1
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = jP
	if jP != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
a1:
	cb = m.G1
	uM = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[226])))
	uN = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[180])))
	uO = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[139])))
	uP = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[227])))
	aQ = Fn13198(m, cb+866640, uM, 0, uN, uO, uP)
	a = m.M
	if aQ == 0 {
		k = 114
		l = J
		n = A
		o = Q
		p = t
		goto c
	}
	uQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	uR = *(*int32)(unsafe.Add(a, uint32(t)+4))
	uS = m.G9
	uT = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(uT)+uint32(_consts[228])))
	if uR != uS {
		goto dv
	}
	uU = m.Env.PyDict_SetItem(m, t, jQ, aQ)
	a = m.M
	jR = uU
dw:
	if 0 <= jR {
		goto dx
	}
	d = 114
	c = aQ
	e = J
	f = A
	g = Q
	h = t
	goto a
dv:
	uV = m.Env.PyObject_SetItem(m, t, jQ, aQ)
	a = m.M
	jR = uV
	goto dw
dx:
	jS = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < jS {
		goto a2
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = jT
	if jT != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
a2:
	cc = m.G1
	uW = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[229])))
	uX = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[180])))
	uY = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[139])))
	uZ = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[230])))
	ax = Fn13198(m, cc+866656, uW, 0, uX, uY, uZ)
	a = m.M
	if ax == 0 {
		k = 120
		l = J
		n = A
		o = Q
		p = t
		goto c
	}
	u0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	u1 = m.Env.PyList_Append(m, Q, ax)
	a = m.M
	u2 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	u3 = m.G9
	u4 = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[197])))
	if u2 != u3 {
		goto dy
	}
	u5 = m.Env.PyDict_SetItem(m, t, jU, ax)
	a = m.M
	jV = u5
dz:
	if 0 <= jV {
		goto dA
	}
	d = 120
	c = ax
	e = J
	f = A
	g = Q
	h = t
	goto a
dy:
	u6 = m.Env.PyObject_SetItem(m, t, jU, ax)
	a = m.M
	jV = u6
	goto dz
dA:
	jW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < jW {
		goto a3
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = jX
	if jX != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
a3:
	cd = m.G1
	u7 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[231])))
	u8 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[180])))
	u9 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[139])))
	va = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[232])))
	ay = Fn13198(m, cd+866672, u7, 0, u8, u9, va)
	a = m.M
	if ay == 0 {
		k = 124
		l = J
		n = A
		o = Q
		p = t
		goto c
	}
	vb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	vc = m.Env.PyList_Append(m, Q, ay)
	a = m.M
	vd = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ve = m.G9
	vf = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(vf)+uint32(_consts[200])))
	if vd != ve {
		goto dB
	}
	vg = m.Env.PyDict_SetItem(m, t, jY, ay)
	a = m.M
	jZ = vg
dC:
	if 0 <= jZ {
		goto dD
	}
	d = 124
	c = ay
	e = J
	f = A
	g = Q
	h = t
	goto a
dB:
	vh = m.Env.PyObject_SetItem(m, t, jY, ay)
	a = m.M
	jZ = vh
	goto dC
dD:
	j0 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < j0 {
		goto a4
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = j1
	if j1 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
a4:
	ce = m.G1
	vi = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[233])))
	vj = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[180])))
	vk = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[139])))
	vl = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[234])))
	az = Fn13198(m, ce+866688, vi, 0, vj, vk, vl)
	a = m.M
	if az == 0 {
		k = 131
		l = J
		n = A
		o = Q
		p = t
		goto c
	}
	vm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	vn = m.Env.PyList_Append(m, Q, az)
	a = m.M
	vo = *(*int32)(unsafe.Add(a, uint32(t)+4))
	vp = m.G9
	vq = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[203])))
	if vo != vp {
		goto dE
	}
	vr = m.Env.PyDict_SetItem(m, t, j2, az)
	a = m.M
	j3 = vr
dF:
	if 0 <= j3 {
		goto dG
	}
	d = 131
	c = az
	e = J
	f = A
	g = Q
	h = t
	goto a
dE:
	vs = m.Env.PyObject_SetItem(m, t, j2, az)
	a = m.M
	j3 = vs
	goto dF
dG:
	j4 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < j4 {
		goto a5
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = j5
	if j5 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
a5:
	vt = m.G1
	vu = *(*int32)(unsafe.Add(a, uint32(vt)+uint32(_consts[222])))
	aR = Fn13197(m, J, vu, A, t)
	a = m.M
	if aR == 0 {
		k = c6
		l = J
		n = A
		o = Q
		p = t
		goto c
	}
	vv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	Fn13199(m, Q, aR)
	a = m.M
	j6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < j6 {
		goto a6
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = j7
	if j7 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a6:
	j8 = 0
	j9 = m.G1
	vw = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[139])))
	vx = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[222])))
	vy = m.Env.PyDict_SetItem(m, vw, vx, aR)
	a = m.M
	if !(j8 <= vy) {
		d = 105
		c = aR
		e = J
		f = A
		g = j8
		h = t
		goto a
	}
	ka = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ka {
		goto a7
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = kb
	if kb != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
a7:
	kc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < kc {
		goto a8
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = kd
	if kd != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
a8:
	ke = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ke {
		goto a9
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = kf
	if kf != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
a9:
	kg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < kg {
		goto ba
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = kh
	if kh != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ba:
	vz = m.G1
	vA = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[235])))
	R = Fn13194(m, vA)
	a = m.M
	if R == 0 {
		i = 1
		j = 135
		goto b
	}
	ac = Fn13195(m, R)
	a = m.M
	if ac == 0 {
		ki = 0
		K = 135
		L = R
		N = ki
		O = ki
		goto f
	}
	dY = 135
	dZ = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[236])))
	vB = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[180])))
	vC = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[237])))
	B = Fn13196(m, ac, R, kj, kj, vB, vC)
	a = m.M
	if B == 0 {
		c7 = dY
		c8 = ac
		c9 = R
		goto h
	}
	vD = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(vD)+uint32(_consts[235])))
	if R == kk {
		goto dH
	}
	kl = 0
	vE = m.G1
	vF = m.Env.PyDict_SetItemString(m, B, vE+104136, kk)
	a = m.M
	if vF < kl {
		k = dY
		l = ac
		n = R
		o = kl
		p = B
		goto c
	}
dH:
	km = 0
	cf = m.G1
	vG = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[238])))
	vH = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[180])))
	vI = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[139])))
	vJ = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[239])))
	aS = Fn13198(m, cf+866704, vG, km, vH, vI, vJ)
	a = m.M
	if aS == 0 {
		k = 138
		l = ac
		n = R
		o = km
		p = B
		goto c
	}
	vK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aS)
	a = m.M
	vL = *(*int32)(unsafe.Add(a, uint32(B)+4))
	vM = m.G9
	vN = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[194])))
	if vL != vM {
		goto dI
	}
	vO = m.Env.PyDict_SetItem(m, B, kn, aS)
	a = m.M
	ko = vO
dJ:
	kp = 0
	if kp <= ko {
		goto dK
	}
	d = 138
	c = aS
	e = ac
	f = R
	g = kp
	h = B
	goto a
dI:
	vP = m.Env.PyObject_SetItem(m, B, kn, aS)
	a = m.M
	ko = vP
	goto dJ
dK:
	kq = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < kq {
		goto bb
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = kr
	if kr != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bb:
	ks = 0
	cg = m.G1
	vQ = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[240])))
	vR = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[180])))
	vS = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[139])))
	vT = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[241])))
	aT = Fn13198(m, cg+866720, vQ, ks, vR, vS, vT)
	a = m.M
	if aT == 0 {
		k = 141
		l = ac
		n = R
		o = ks
		p = B
		goto c
	}
	vU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	vV = *(*int32)(unsafe.Add(a, uint32(B)+4))
	vW = m.G9
	vX = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[242])))
	if vV != vW {
		goto dL
	}
	vY = m.Env.PyDict_SetItem(m, B, kt, aT)
	a = m.M
	ku = vY
dM:
	kv = 0
	if kv <= ku {
		goto dN
	}
	d = 141
	c = aT
	e = ac
	f = R
	g = kv
	h = B
	goto a
dL:
	vZ = m.Env.PyObject_SetItem(m, B, kt, aT)
	a = m.M
	ku = vZ
	goto dM
dN:
	kw = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < kw {
		goto bc
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = kx
	if kx != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bc:
	ky = 0
	ch = m.G1
	v0 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[243])))
	v1 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[180])))
	v2 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[139])))
	v3 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[244])))
	aU = Fn13198(m, ch+866736, v0, ky, v1, v2, v3)
	a = m.M
	if aU == 0 {
		k = 145
		l = ac
		n = R
		o = ky
		p = B
		goto c
	}
	v4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aU)
	a = m.M
	v5 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	v6 = m.G9
	v7 = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[245])))
	if v5 != v6 {
		goto dO
	}
	v8 = m.Env.PyDict_SetItem(m, B, kz, aU)
	a = m.M
	kA = v8
dP:
	kB = 0
	if kB <= kA {
		goto dQ
	}
	d = 145
	c = aU
	e = ac
	f = R
	g = kB
	h = B
	goto a
dO:
	v9 = m.Env.PyObject_SetItem(m, B, kz, aU)
	a = m.M
	kA = v9
	goto dP
dQ:
	kC = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < kC {
		goto bd
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = kD
	if kD != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bd:
	wa = m.G1
	wb = *(*int32)(unsafe.Add(a, uint32(wa)+uint32(_consts[236])))
	bm = Fn13197(m, ac, wb, R, B)
	a = m.M
	if bm == 0 {
		k = dY
		l = ac
		n = R
		o = 0
		p = B
		goto c
	}
	wc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bm)
	a = m.M
	kE = 0
	kF = m.G1
	wd = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[139])))
	we = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[236])))
	wf = m.Env.PyDict_SetItem(m, wd, we, bm)
	a = m.M
	if !(kE <= wf) {
		d = 135
		c = bm
		e = ac
		f = R
		g = kE
		h = B
		goto a
	}
	kG = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < kG {
		goto be
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = kH
	if kH != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
be:
	kI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < kI {
		goto bf
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = kJ
	if kJ != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bf:
	kK = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < kK {
		goto bg
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = kL
	if kL != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bg:
	kM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < kM {
		goto bh
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = kN
	if kN != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bh:
	kO = 0
	ci = m.G1
	wg = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[246])))
	wh = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[180])))
	wi = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[139])))
	wj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[247])))
	bn = Fn13198(m, ci+866752, wg, kO, wh, wi, wj)
	a = m.M
	if bn == 0 {
		i = 1
		j = 149
		goto b
	}
	wk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bn)
	a = m.M
	kP = m.G1
	wl = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[139])))
	wm = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[246])))
	wn = m.Env.PyDict_SetItem(m, wl, wm, bn)
	a = m.M
	if !(0 <= wn) {
		K = 149
		L = bn
		N = 0
		O = kO
		goto f
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < kQ {
		goto bi
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = kR
	if kR != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bi:
	kS = 0
	cj = m.G1
	wo = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[248])))
	wp = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[180])))
	wq = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[139])))
	wr = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[249])))
	bo = Fn13198(m, cj+866768, wo, kS, wp, wq, wr)
	a = m.M
	if bo == 0 {
		i = 1
		j = 171
		goto b
	}
	ws = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bo)
	a = m.M
	kT = m.G1
	wt = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[139])))
	wu = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[248])))
	wv = m.Env.PyDict_SetItem(m, wt, wu, bo)
	a = m.M
	if !(0 <= wv) {
		K = 171
		L = bo
		N = 0
		O = kS
		goto f
	}
	kU = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < kU {
		goto bj
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = kV
	if kV != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bj:
	ck = m.G1
	ww = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[250])))
	wx = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[180])))
	wy = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[139])))
	wz = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[251])))
	aV = Fn13198(m, ck+866784, ww, 0, wx, wy, wz)
	a = m.M
	if aV == 0 {
		i = 1
		j = 193
		goto b
	}
	wA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	wB = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(aV)+64)) = d0
	kW = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < kW {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = kW + 1
dR:
	d1 = 0
	kX = m.G1
	wC = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[139])))
	wD = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[250])))
	wE = m.Env.PyDict_SetItem(m, wC, wD, aV)
	a = m.M
	if !(d1 <= wE) {
		K = 193
		L = aV
		N = 0
		O = d1
		goto f
	}
	kY = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < kY {
		goto bk
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = kZ
	if kZ != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bk:
	wF = m.G1
	wG = *(*int32)(unsafe.Add(a, uint32(wF)+uint32(_consts[154])))
	aW = Fn13192(m, wG)
	a = m.M
	if aW == 0 {
		i = 1
		j = 255
		goto b
	}
	wH = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[253])))
	wI = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	k1 = *(*int32)(unsafe.Add(a, uint32(wI)+72))
	if k1 == 0 {
		goto dS
	}
	wJ = m.T0[k1].(func(*base.Module, int32, int32) int32)(m, aW, k0)
	a = m.M
	bp = wJ
dT:
	if bp == 0 {
		ok = aW
		ol = d1
		goto ak
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < k2 {
		goto bl
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = k3
	if k3 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bl:
	wL = m.G1
	wM = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[254])))
	bR = Fn13200(m, bp, wM)
	a = m.M
	if bR != 0 {
		goto dU
	}
	c7 = 255
	c8 = bp
	c9 = 0
	goto h
dS:
	wK = m.Env.PyObject_GetAttr(m, aW, k0)
	a = m.M
	bp = wK
	goto dT
dU:
	k4 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < k4 {
		goto bm
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = k5
	if k5 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bm:
	k6 = 0
	k7 = m.G1
	wN = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[139])))
	wO = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[255])))
	wP = m.Env.PyDict_SetItem(m, wN, wO, bR)
	a = m.M
	if wP < k6 {
		ok = bR
		ol = k6
		goto ak
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < k8 {
		goto bn
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = k9
	if k9 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
bn:
	d2 = 0
	cl = m.G1
	wQ = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[256])))
	wR = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[180])))
	wS = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[139])))
	wT = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[257])))
	ak = Fn13198(m, cl+866800, wQ, d2, wR, wS, wT)
	a = m.M
	if ak == 0 {
		i = 1
		j = 257
		goto b
	}
	wU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	wV = m.G1
	wW = *(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[258])))
	la = m.Env.PyObject_CallObject(m, wW, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+56)) = la
	d3 = 257
	if la == 0 {
		K = d3
		L = ak
		N = 0
		O = d2
		goto f
	}
	wX = m.G1
	wY = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[164])))
	lb = Fn13192(m, wY)
	a = m.M
	if lb == 0 {
		K = d3
		L = ak
		N = 0
		O = d2
		goto f
	}
	wZ = *(*int32)(unsafe.Add(a, uint32(ak)+56))
	*(*int32)(unsafe.Add(a, uint32(wZ)+8)) = lb
	w0 = m.G2
	*(*int32)(unsafe.Add(a, uint32(ak)+72)) = w0 + 8061
	lc = 0
	ld = m.G1
	w1 = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[139])))
	w2 = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[256])))
	w3 = m.Env.PyDict_SetItem(m, w1, w2, ak)
	a = m.M
	if !(lc <= w3) {
		K = d3
		L = ak
		N = 0
		O = lc
		goto f
	}
	le = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < le {
		goto bo
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = lf
	if lf != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bo:
	cm = m.G1
	w4 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[259])))
	w5 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[180])))
	w6 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[139])))
	w7 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[260])))
	aX = Fn13198(m, cm+866816, w4, 0, w5, w6, w7)
	a = m.M
	if aX == 0 {
		i = 1
		j = 309
		goto b
	}
	w8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aX)
	a = m.M
	w9 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(w9)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(aX)+64)) = d4
	lg = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < lg {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = lg + 1
dV:
	d5 = 0
	lh = m.G1
	xa = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[139])))
	xb = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[259])))
	xc = m.Env.PyDict_SetItem(m, xa, xb, aX)
	a = m.M
	if !(d5 <= xc) {
		K = 309
		L = aX
		N = 0
		O = d5
		goto f
	}
	li = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < li {
		goto bp
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = lj
	if lj != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bp:
	xd = m.G1
	xe = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[261])))
	q = Fn13194(m, xe)
	a = m.M
	if q == 0 {
		i = 1
		j = 320
		goto b
	}
	r = Fn13195(m, q)
	a = m.M
	if r == 0 {
		K = 320
		L = q
		N = 0
		O = d5
		goto f
	}
	d6 = 320
	d7 = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[262])))
	xf = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[180])))
	xg = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[263])))
	b = Fn13196(m, r, q, lk, lk, xf, xg)
	a = m.M
	if b == 0 {
		c7 = d6
		c8 = r
		c9 = q
		goto h
	}
	xh = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[261])))
	if q == ll {
		goto dW
	}
	lm = 0
	xi = m.G1
	xj = m.Env.PyDict_SetItemString(m, b, xi+104136, ll)
	a = m.M
	if xj < lm {
		k = d6
		l = r
		n = q
		o = lm
		p = b
		goto c
	}
dW:
	ln = 0
	cn = m.G1
	xk = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[264])))
	xl = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[180])))
	xm = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[139])))
	xn = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[265])))
	aY = Fn13198(m, cn+866832, xk, ln, xl, xm, xn)
	a = m.M
	if aY == 0 {
		k = 323
		l = r
		n = q
		o = ln
		p = b
		goto c
	}
	xo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	xp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xq = m.G9
	xr = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(xr)+uint32(_consts[194])))
	if xp != xq {
		goto dX
	}
	xs = m.Env.PyDict_SetItem(m, b, lo, aY)
	a = m.M
	lp = xs
dY:
	lq = 0
	if lq <= lp {
		goto dZ
	}
	d = 323
	c = aY
	e = r
	f = q
	g = lq
	h = b
	goto a
dX:
	xt = m.Env.PyObject_SetItem(m, b, lo, aY)
	a = m.M
	lp = xt
	goto dY
dZ:
	lr = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < lr {
		goto bq
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ls
	if ls != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bq:
	lt = 0
	co = m.G1
	xu = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[266])))
	xv = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[180])))
	xw = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[139])))
	xx = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[267])))
	aZ = Fn13198(m, co+866848, xu, lt, xv, xw, xx)
	a = m.M
	if aZ == 0 {
		k = 332
		l = r
		n = q
		o = lt
		p = b
		goto c
	}
	xy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	xz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xA = m.G9
	xB = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(xB)+uint32(_consts[268])))
	if xz != xA {
		goto d0
	}
	xC = m.Env.PyDict_SetItem(m, b, lu, aZ)
	a = m.M
	lv = xC
d1:
	lw = 0
	if lw <= lv {
		goto d2
	}
	d = 332
	c = aZ
	e = r
	f = q
	g = lw
	h = b
	goto a
d0:
	xD = m.Env.PyObject_SetItem(m, b, lu, aZ)
	a = m.M
	lv = xD
	goto d1
d2:
	lx = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < lx {
		goto br
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ly
	if ly != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
br:
	lz = 0
	cp = m.G1
	xE = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[269])))
	xF = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[180])))
	xG = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[139])))
	xH = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[270])))
	a0 = Fn13198(m, cp+866864, xE, lz, xF, xG, xH)
	a = m.M
	if a0 == 0 {
		k = 339
		l = r
		n = q
		o = lz
		p = b
		goto c
	}
	xI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a0)
	a = m.M
	xJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xK = m.G9
	xL = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(xL)+uint32(_consts[271])))
	if xJ != xK {
		goto d3
	}
	xM = m.Env.PyDict_SetItem(m, b, lA, a0)
	a = m.M
	lB = xM
d4:
	lC = 0
	if lC <= lB {
		goto d5
	}
	d = 339
	c = a0
	e = r
	f = q
	g = lC
	h = b
	goto a
d3:
	xN = m.Env.PyObject_SetItem(m, b, lA, a0)
	a = m.M
	lB = xN
	goto d4
d5:
	lD = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < lD {
		goto bs
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = lE
	if lE != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bs:
	lF = 0
	cq = m.G1
	xO = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[272])))
	xP = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[180])))
	xQ = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[139])))
	xR = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[273])))
	a1 = Fn13198(m, cq+866880, xO, lF, xP, xQ, xR)
	a = m.M
	if a1 == 0 {
		k = 359
		l = r
		n = q
		o = lF
		p = b
		goto c
	}
	xS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a1)
	a = m.M
	xT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	xU = m.G9
	xV = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(xV)+uint32(_consts[274])))
	if xT != xU {
		goto d6
	}
	xW = m.Env.PyDict_SetItem(m, b, lG, a1)
	a = m.M
	lH = xW
d7:
	lI = 0
	if lI <= lH {
		goto d8
	}
	d = 359
	c = a1
	e = r
	f = q
	g = lI
	h = b
	goto a
d6:
	xX = m.Env.PyObject_SetItem(m, b, lG, a1)
	a = m.M
	lH = xX
	goto d7
d8:
	lJ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < lJ {
		goto bt
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = lK
	if lK != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bt:
	lL = 0
	cr = m.G1
	xY = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[275])))
	xZ = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[180])))
	x0 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[139])))
	x1 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[276])))
	a2 = Fn13198(m, cr+866896, xY, lL, xZ, x0, x1)
	a = m.M
	if a2 == 0 {
		k = 378
		l = r
		n = q
		o = lL
		p = b
		goto c
	}
	x2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a2)
	a = m.M
	x3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	x4 = m.G9
	x5 = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(x5)+uint32(_consts[173])))
	if x3 != x4 {
		goto d9
	}
	x6 = m.Env.PyDict_SetItem(m, b, lM, a2)
	a = m.M
	lN = x6
ea:
	lO = 0
	if lO <= lN {
		goto eb
	}
	d = 378
	c = a2
	e = r
	f = q
	g = lO
	h = b
	goto a
d9:
	x7 = m.Env.PyObject_SetItem(m, b, lM, a2)
	a = m.M
	lN = x7
	goto ea
eb:
	lP = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < lP {
		goto bu
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = lQ
	if lQ != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bu:
	lR = 0
	cs = m.G1
	x8 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[277])))
	x9 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[180])))
	ya = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[139])))
	yb = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[278])))
	a3 = Fn13198(m, cs+866912, x8, lR, x9, ya, yb)
	a = m.M
	if a3 == 0 {
		k = 383
		l = r
		n = q
		o = lR
		p = b
		goto c
	}
	yc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a3)
	a = m.M
	yd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ye = m.G9
	yf = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[172])))
	if yd != ye {
		goto ec
	}
	yg = m.Env.PyDict_SetItem(m, b, lS, a3)
	a = m.M
	lT = yg
ed:
	lU = 0
	if lU <= lT {
		goto ee
	}
	d = 383
	c = a3
	e = r
	f = q
	g = lU
	h = b
	goto a
ec:
	yh = m.Env.PyObject_SetItem(m, b, lS, a3)
	a = m.M
	lT = yh
	goto ed
ee:
	lV = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < lV {
		goto bv
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = lW
	if lW != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bv:
	lX = 0
	ct = m.G1
	yi = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[279])))
	yj = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[180])))
	yk = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[139])))
	yl = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[280])))
	a4 = Fn13198(m, ct+866928, yi, lX, yj, yk, yl)
	a = m.M
	if a4 == 0 {
		k = 388
		l = r
		n = q
		o = lX
		p = b
		goto c
	}
	ym = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a4)
	a = m.M
	yn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	yo = m.G9
	yp = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(yp)+uint32(_consts[281])))
	if yn != yo {
		goto ef
	}
	yq = m.Env.PyDict_SetItem(m, b, lY, a4)
	a = m.M
	lZ = yq
eg:
	l1 = 0
	if l1 <= lZ {
		goto eh
	}
	d = 388
	c = a4
	e = r
	f = q
	g = l1
	h = b
	goto a
ef:
	yr = m.Env.PyObject_SetItem(m, b, lY, a4)
	a = m.M
	lZ = yr
	goto eg
eh:
	l2 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < l2 {
		goto bw
	}
	l3 = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = l3
	if l3 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bw:
	l4 = 0
	cu = m.G1
	ys = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[282])))
	yt = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[180])))
	yu = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[139])))
	yv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[283])))
	a5 = Fn13198(m, cu+866944, ys, l4, yt, yu, yv)
	a = m.M
	if a5 == 0 {
		k = 393
		l = r
		n = q
		o = l4
		p = b
		goto c
	}
	yw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a5)
	a = m.M
	yx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	yy = m.G9
	yz = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(yz)+uint32(_consts[284])))
	if yx != yy {
		goto ei
	}
	yA = m.Env.PyDict_SetItem(m, b, l5, a5)
	a = m.M
	l6 = yA
ej:
	l7 = 0
	if l7 <= l6 {
		goto ek
	}
	d = 393
	c = a5
	e = r
	f = q
	g = l7
	h = b
	goto a
ei:
	yB = m.Env.PyObject_SetItem(m, b, l5, a5)
	a = m.M
	l6 = yB
	goto ej
ek:
	l8 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < l8 {
		goto bx
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = l9
	if l9 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bx:
	ma = 0
	cv = m.G1
	yC = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[285])))
	yD = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[180])))
	yE = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[139])))
	yF = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[286])))
	a6 = Fn13198(m, cv+866960, yC, ma, yD, yE, yF)
	a = m.M
	if a6 == 0 {
		k = 403
		l = r
		n = q
		o = ma
		p = b
		goto c
	}
	yG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a6)
	a = m.M
	yH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	yI = m.G9
	yJ = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[287])))
	if yH != yI {
		goto el
	}
	yK = m.Env.PyDict_SetItem(m, b, mb, a6)
	a = m.M
	mc = yK
em:
	md = 0
	if md <= mc {
		goto en
	}
	d = 403
	c = a6
	e = r
	f = q
	g = md
	h = b
	goto a
el:
	yL = m.Env.PyObject_SetItem(m, b, mb, a6)
	a = m.M
	mc = yL
	goto em
en:
	me = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < me {
		goto by
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = mf
	if mf != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
by:
	mg = 0
	cw = m.G1
	yM = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[288])))
	yN = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[180])))
	yO = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[139])))
	yP = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[289])))
	aA = Fn13198(m, cw+866976, yM, mg, yN, yO, yP)
	a = m.M
	if aA == 0 {
		k = 424
		l = r
		n = q
		o = mg
		p = b
		goto c
	}
	yQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	yR = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(yR)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(aA)+64)) = d8
	mh = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < mh {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = mh + 1
eo:
	yS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	yT = m.G9
	yU = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(yU)+uint32(_consts[290])))
	if yS != yT {
		goto ep
	}
	yV = m.Env.PyDict_SetItem(m, b, mi, aA)
	a = m.M
	mj = yV
eq:
	mk = 0
	if mk <= mj {
		goto er
	}
	d = 424
	c = aA
	e = r
	f = q
	g = mk
	h = b
	goto a
ep:
	yW = m.Env.PyObject_SetItem(m, b, mi, aA)
	a = m.M
	mj = yW
	goto eq
er:
	ml = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ml {
		goto bz
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = mm
	if mm != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bz:
	mn = 0
	cx = m.G1
	yX = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[291])))
	yY = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[180])))
	yZ = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[139])))
	y0 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[292])))
	aB = Fn13198(m, cx+866992, yX, mn, yY, yZ, y0)
	a = m.M
	if aB == 0 {
		k = 461
		l = r
		n = q
		o = mn
		p = b
		goto c
	}
	y1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	y2 = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(y2)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(aB)+64)) = d9
	mo = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < mo {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = mo + 1
es:
	y3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y4 = m.G9
	y5 = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(y5)+uint32(_consts[293])))
	if y3 != y4 {
		goto et
	}
	y6 = m.Env.PyDict_SetItem(m, b, mp, aB)
	a = m.M
	mq = y6
eu:
	mr = 0
	if mr <= mq {
		goto ev
	}
	d = 461
	c = aB
	e = r
	f = q
	g = mr
	h = b
	goto a
et:
	y7 = m.Env.PyObject_SetItem(m, b, mp, aB)
	a = m.M
	mq = y7
	goto eu
ev:
	ms = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ms {
		goto bA
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = mt
	if mt != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bA:
	mu = 0
	cy = m.G1
	y8 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[294])))
	y9 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[180])))
	za = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[139])))
	zb = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[295])))
	a7 = Fn13198(m, cy+867008, y8, mu, y9, za, zb)
	a = m.M
	if a7 == 0 {
		k = 495
		l = r
		n = q
		o = mu
		p = b
		goto c
	}
	zc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a7)
	a = m.M
	zd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ze = m.G9
	zf = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(zf)+uint32(_consts[296])))
	if zd != ze {
		goto ew
	}
	zg = m.Env.PyDict_SetItem(m, b, mv, a7)
	a = m.M
	mw = zg
ex:
	mx = 0
	if mx <= mw {
		goto ey
	}
	d = 495
	c = a7
	e = r
	f = q
	g = mx
	h = b
	goto a
ew:
	zh = m.Env.PyObject_SetItem(m, b, mv, a7)
	a = m.M
	mw = zh
	goto ex
ey:
	my = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < my {
		goto bB
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = mz
	if mz != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bB:
	mA = 0
	cz = m.G1
	zi = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[297])))
	zj = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[180])))
	zk = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[139])))
	zl = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[298])))
	a8 = Fn13198(m, cz+867024, zi, mA, zj, zk, zl)
	a = m.M
	if a8 == 0 {
		k = 536
		l = r
		n = q
		o = mA
		p = b
		goto c
	}
	zm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a8)
	a = m.M
	zn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	zo = m.G9
	zp = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(zp)+uint32(_consts[299])))
	if zn != zo {
		goto ez
	}
	zq = m.Env.PyDict_SetItem(m, b, mB, a8)
	a = m.M
	mC = zq
eA:
	mD = 0
	if mD <= mC {
		goto eB
	}
	d = 536
	c = a8
	e = r
	f = q
	g = mD
	h = b
	goto a
ez:
	zr = m.Env.PyObject_SetItem(m, b, mB, a8)
	a = m.M
	mC = zr
	goto eA
eB:
	mE = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < mE {
		goto bC
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = mF
	if mF != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bC:
	mG = 0
	cA = m.G1
	zs = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[300])))
	zt = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[180])))
	zu = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[139])))
	zv = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[301])))
	a9 = Fn13198(m, cA+867040, zs, mG, zt, zu, zv)
	a = m.M
	if a9 == 0 {
		k = 551
		l = r
		n = q
		o = mG
		p = b
		goto c
	}
	zw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a9)
	a = m.M
	zx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	zy = m.G9
	zz = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(zz)+uint32(_consts[302])))
	if zx != zy {
		goto eC
	}
	zA = m.Env.PyDict_SetItem(m, b, mH, a9)
	a = m.M
	mI = zA
eD:
	mJ = 0
	if mJ <= mI {
		goto eE
	}
	d = 551
	c = a9
	e = r
	f = q
	g = mJ
	h = b
	goto a
eC:
	zB = m.Env.PyObject_SetItem(m, b, mH, a9)
	a = m.M
	mI = zB
	goto eD
eE:
	mK = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < mK {
		goto bD
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = mL
	if mL != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bD:
	mM = 0
	cB = m.G1
	zC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[303])))
	zD = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[180])))
	zE = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[139])))
	zF = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[304])))
	ba = Fn13198(m, cB+867056, zC, mM, zD, zE, zF)
	a = m.M
	if ba == 0 {
		k = 566
		l = r
		n = q
		o = mM
		p = b
		goto c
	}
	zG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ba)
	a = m.M
	zH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	zI = m.G9
	zJ = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(zJ)+uint32(_consts[305])))
	if zH != zI {
		goto eF
	}
	zK = m.Env.PyDict_SetItem(m, b, mN, ba)
	a = m.M
	mO = zK
eG:
	mP = 0
	if mP <= mO {
		goto eH
	}
	d = 566
	c = ba
	e = r
	f = q
	g = mP
	h = b
	goto a
eF:
	zL = m.Env.PyObject_SetItem(m, b, mN, ba)
	a = m.M
	mO = zL
	goto eG
eH:
	mQ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < mQ {
		goto bE
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = mR
	if mR != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bE:
	zM = m.G1
	zN = *(*int32)(unsafe.Add(a, uint32(zM)+uint32(_consts[158])))
	bb = Fn13192(m, zN)
	a = m.M
	if bb == 0 {
		k = 593
		l = r
		n = q
		o = 0
		p = b
		goto c
	}
	zO = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[306])))
	zP = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	mT = *(*int32)(unsafe.Add(a, uint32(zP)+72))
	if mT == 0 {
		goto eI
	}
	zQ = m.T0[mT].(func(*base.Module, int32, int32) int32)(m, bb, mS)
	a = m.M
	bq = zQ
eJ:
	if bq != 0 {
		goto eK
	}
	d = 593
	c = bb
	e = r
	f = q
	g = 0
	h = b
	goto a
eI:
	zR = m.Env.PyObject_GetAttr(m, bb, mS)
	a = m.M
	bq = zR
	goto eJ
eK:
	mU = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < mU {
		goto bF
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = mV
	if mV != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bF:
	br = Fn13202(m, bq)
	a = m.M
	if br == 0 {
		k = 593
		l = r
		n = q
		o = bq
		p = b
		goto c
	}
	mW = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < mW {
		goto bG
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = mX
	if mX != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
bG:
	zS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	zT = m.G9
	zU = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(zU)+uint32(_consts[307])))
	if zS != zT {
		goto eL
	}
	zV = m.Env.PyDict_SetItem(m, b, mY, br)
	a = m.M
	mZ = zV
eM:
	m0 = 0
	if m0 <= mZ {
		goto eN
	}
	d = 593
	c = br
	e = r
	f = q
	g = m0
	h = b
	goto a
eL:
	zW = m.Env.PyObject_SetItem(m, b, mY, br)
	a = m.M
	mZ = zW
	goto eM
eN:
	m1 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < m1 {
		goto bH
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = m2
	if m2 != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bH:
	zX = m.G1
	zY = *(*int32)(unsafe.Add(a, uint32(zX)+uint32(_consts[262])))
	bs = Fn13197(m, r, zY, q, b)
	a = m.M
	if bs == 0 {
		k = d6
		l = r
		n = q
		o = 0
		p = b
		goto c
	}
	zZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bs)
	a = m.M
	m3 = 0
	m4 = m.G1
	z0 = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[139])))
	z1 = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[262])))
	z2 = m.Env.PyDict_SetItem(m, z0, z1, bs)
	a = m.M
	if !(m3 <= z2) {
		d = 320
		c = bs
		e = r
		f = q
		g = m3
		h = b
		goto a
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < m5 {
		goto bI
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = m6
	if m6 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bI:
	m7 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < m7 {
		goto bJ
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = m8
	if m8 != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
bJ:
	m9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < m9 {
		goto bK
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = na
	if na != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bK:
	nb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < nb {
		goto bL
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = nc
	if nc != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bL:
	z3 = m.G1
	z4 = *(*int32)(unsafe.Add(a, uint32(z3)+uint32(_consts[308])))
	x = Fn13194(m, z4)
	a = m.M
	if x == 0 {
		i = 1
		j = 595
		goto b
	}
	y = Fn13195(m, x)
	a = m.M
	if y == 0 {
		nd = 0
		K = 595
		L = x
		N = nd
		O = nd
		goto f
	}
	ea = 595
	eb = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[309])))
	z5 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[180])))
	z6 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[310])))
	s = Fn13196(m, y, x, ne, ne, z5, z6)
	a = m.M
	if s == 0 {
		c7 = ea
		c8 = y
		c9 = x
		goto h
	}
	z7 = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(z7)+uint32(_consts[308])))
	if x == nf {
		goto eO
	}
	ng = 0
	z8 = m.G1
	z9 = m.Env.PyDict_SetItemString(m, s, z8+104136, nf)
	a = m.M
	if z9 < ng {
		k = ea
		l = y
		n = x
		o = ng
		p = s
		goto c
	}
eO:
	nh = 0
	cC = m.G1
	Aa = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[311])))
	Ab = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[180])))
	Ac = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[139])))
	Ad = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[312])))
	bc = Fn13198(m, cC+867072, Aa, nh, Ab, Ac, Ad)
	a = m.M
	if bc == 0 {
		k = 598
		l = y
		n = x
		o = nh
		p = s
		goto c
	}
	Ae = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bc)
	a = m.M
	Af = *(*int32)(unsafe.Add(a, uint32(s)+4))
	Ag = m.G9
	Ah = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(Ah)+uint32(_consts[313])))
	if Af != Ag {
		goto eP
	}
	Ai = m.Env.PyDict_SetItem(m, s, ni, bc)
	a = m.M
	nj = Ai
eQ:
	nk = 0
	if nk <= nj {
		goto eR
	}
	d = 598
	c = bc
	e = y
	f = x
	g = nk
	h = s
	goto a
eP:
	Aj = m.Env.PyObject_SetItem(m, s, ni, bc)
	a = m.M
	nj = Aj
	goto eQ
eR:
	nl = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < nl {
		goto bM
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = nm
	if nm != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bM:
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		k = 610
		l = y
		n = x
		o = 0
		p = s
		goto c
	}
	nn = 0
	Ak = m.G1
	Al = *(*int32)(unsafe.Add(a, uint32(Ak)+uint32(_consts[314])))
	Am = m.G5
	An = m.Env.PyDict_SetItem(m, ah, Al, Am)
	a = m.M
	if !(nn <= An) {
		d = 610
		c = ah
		e = y
		f = x
		g = nn
		h = s
		goto a
	}
	no = 0
	np = m.G1
	Ao = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[315])))
	Ap = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[146])))
	Aq = m.Env.PyDict_SetItem(m, ah, Ao, Ap)
	a = m.M
	if !(no <= Aq) {
		d = 610
		c = ah
		e = y
		f = x
		g = no
		h = s
		goto a
	}
	nq = 0
	Ar = m.G1
	As = *(*int32)(unsafe.Add(a, uint32(Ar)+uint32(_consts[316])))
	At = m.G5
	Au = m.Env.PyDict_SetItem(m, ah, As, At)
	a = m.M
	if !(nq <= Au) {
		d = 610
		c = ah
		e = y
		f = x
		g = nq
		h = s
		goto a
	}
	cD = m.G1
	Av = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[317])))
	Aw = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[180])))
	Ax = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[139])))
	Ay = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[318])))
	aC = Fn13198(m, cD+867088, Av, 0, Aw, Ax, Ay)
	a = m.M
	if aC == 0 {
		d = 610
		c = ah
		e = y
		f = x
		g = 0
		h = s
		goto a
	}
	Az = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+68)) = ah
	cE = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cE {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cE + 1
	if cE == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cE
	if cE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
o:
	AA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	AB = m.G9
	AC = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(AC)+uint32(_consts[319])))
	if AA != AB {
		goto eS
	}
	AD = m.Env.PyDict_SetItem(m, s, nr, aC)
	a = m.M
	ns = AD
eT:
	if 0 <= ns {
		goto eU
	}
	k = 610
	l = y
	n = x
	o = aC
	p = s
	goto c
eS:
	AE = m.Env.PyObject_SetItem(m, s, nr, aC)
	a = m.M
	ns = AE
	goto eT
eU:
	nt = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < nt {
		goto bN
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = nu
	if nu != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bN:
	aD = m.Env.PyDict_New(m)
	a = m.M
	if aD == 0 {
		k = 680
		l = y
		n = x
		o = 0
		p = s
		goto c
	}
	AF = m.G1
	AG = *(*int32)(unsafe.Add(a, uint32(AF)+uint32(_consts[320])))
	AH = m.G30
	AI = m.Env.PyDict_SetItem(m, aD, AG, AH)
	a = m.M
	if !(0 <= AI) {
		k = 680
		l = y
		n = x
		o = aD
		p = s
		goto c
	}
	cF = m.G1
	AJ = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[321])))
	AK = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[180])))
	AL = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[139])))
	AM = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[322])))
	ao = Fn13198(m, cF+867104, AJ, 0, AK, AL, AM)
	a = m.M
	if ao == 0 {
		k = 680
		l = y
		n = x
		o = aD
		p = s
		goto c
	}
	AN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	AO = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(AO)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(ao)+64)) = ec
	nv = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < nv {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = nv + 1
eV:
	*(*int32)(unsafe.Add(a, uint32(ao)+68)) = aD
	cG = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cG {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cG + 1
	if cG == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cG
	if cG != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
p:
	AP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	AQ = m.G9
	AR = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(AR)+uint32(_consts[324])))
	if AP != AQ {
		goto eW
	}
	AS = m.Env.PyDict_SetItem(m, s, nw, ao)
	a = m.M
	nx = AS
eX:
	ny = 0
	if ny <= nx {
		goto eY
	}
	d = 680
	c = ao
	e = y
	f = x
	g = ny
	h = s
	goto a
eW:
	AT = m.Env.PyObject_SetItem(m, s, nw, ao)
	a = m.M
	nx = AT
	goto eX
eY:
	nz = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < nz {
		goto bO
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = nA
	if nA != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bO:
	nB = 0
	cH = m.G1
	AU = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[325])))
	AV = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[180])))
	AW = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[139])))
	AX = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[326])))
	bd = Fn13198(m, cH+867120, AU, nB, AV, AW, AX)
	a = m.M
	if bd == 0 {
		k = 696
		l = y
		n = x
		o = nB
		p = s
		goto c
	}
	AY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bd)
	a = m.M
	AZ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	A0 = m.G9
	A1 = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(A1)+uint32(_consts[242])))
	if AZ != A0 {
		goto eZ
	}
	A2 = m.Env.PyDict_SetItem(m, s, nC, bd)
	a = m.M
	nD = A2
e0:
	nE = 0
	if nE <= nD {
		goto e1
	}
	d = 696
	c = bd
	e = y
	f = x
	g = nE
	h = s
	goto a
eZ:
	A3 = m.Env.PyObject_SetItem(m, s, nC, bd)
	a = m.M
	nD = A3
	goto e0
e1:
	nF = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < nF {
		goto bP
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = nG
	if nG != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bP:
	nH = 0
	cI = m.G1
	A4 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[327])))
	A5 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[180])))
	A6 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[139])))
	A7 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[328])))
	be = Fn13198(m, cI+867136, A4, nH, A5, A6, A7)
	a = m.M
	if be == 0 {
		k = 699
		l = y
		n = x
		o = nH
		p = s
		goto c
	}
	A8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, be)
	a = m.M
	A9 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	Ba = m.G9
	Bb = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(Bb)+uint32(_consts[245])))
	if A9 != Ba {
		goto e2
	}
	Bc = m.Env.PyDict_SetItem(m, s, nI, be)
	a = m.M
	nJ = Bc
e3:
	nK = 0
	if nK <= nJ {
		goto e4
	}
	d = 699
	c = be
	e = y
	f = x
	g = nK
	h = s
	goto a
e2:
	Bd = m.Env.PyObject_SetItem(m, s, nI, be)
	a = m.M
	nJ = Bd
	goto e3
e4:
	nL = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < nL {
		goto bQ
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = nM
	if nM != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bQ:
	Be = m.G1
	Bf = *(*int32)(unsafe.Add(a, uint32(Be)+uint32(_consts[309])))
	bt = Fn13197(m, y, Bf, x, s)
	a = m.M
	if bt == 0 {
		k = ea
		l = y
		n = x
		o = 0
		p = s
		goto c
	}
	Bg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bt)
	a = m.M
	nN = 0
	nO = m.G1
	Bh = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[139])))
	Bi = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[309])))
	Bj = m.Env.PyDict_SetItem(m, Bh, Bi, bt)
	a = m.M
	if !(nN <= Bj) {
		d = 595
		c = bt
		e = y
		f = x
		g = nN
		h = s
		goto a
	}
	nP = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < nP {
		goto bR
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = nQ
	if nQ != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bR:
	nR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < nR {
		goto bS
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = nS
	if nS != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bS:
	nT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < nT {
		goto bT
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = nU
	if nU != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bT:
	nV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < nV {
		goto bU
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = nW
	if nW != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bU:
	Bk = m.G6
	Bl = *(*int32)(unsafe.Add(a, uint32(Bk)))
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = Bl
	X = m.Env.PyTuple_FromArray(m, u+48, int32(1))
	a = m.M
	if X == 0 {
		i = 1
		j = 704
		goto b
	}
	nX = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < nX {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = nX + 1
e5:
	ai = Fn13194(m, X)
	a = m.M
	if ai == 0 {
		nY = 0
		k = 704
		l = X
		n = X
		o = nY
		p = nY
		goto c
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < nZ {
		goto bV
	}
	n0 = nZ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = n0
	if n0 != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bV:
	ap = Fn13195(m, ai)
	a = m.M
	if ap == 0 {
		K = 704
		L = X
		N = 0
		O = ai
		goto f
	}
	ed = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[187])))
	Bm = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[180])))
	Bn = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[329])))
	aE = Fn13196(m, ap, ai, n1, n1, Bm, Bn)
	a = m.M
	if aE == 0 {
		k = 704
		l = ap
		n = X
		o = 0
		p = ai
		goto c
	}
	if ai == X {
		goto e6
	}
	n2 = 0
	Bo = m.G1
	Bp = m.Env.PyDict_SetItemString(m, aE, Bo+104136, X)
	a = m.M
	if !(n2 <= Bp) {
		d = 704
		c = aE
		e = ap
		f = X
		g = n2
		h = ai
		goto a
	}
e6:
	n3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < n3 {
		goto bW
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = n4
	if n4 != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bW:
	n5 = 704
	Bq = m.G1
	Br = *(*int32)(unsafe.Add(a, uint32(Bq)+uint32(_consts[187])))
	bu = Fn13197(m, ap, Br, ai, aE)
	a = m.M
	if bu != 0 {
		goto cL
	}
	ee = n5
	ef = aE
	eg = ap
	eh = ai
	goto n
cM:
	oi = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < oi {
		goto g
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = oj
	if oj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	goto g
b1:
	BG = m.Env.PyErr_Occurred(m)
	a = m.M
	if BG != 0 {
		goto g
	}
	BH = m.G1
	BI = m.G3
	BJ = *(*int32)(unsafe.Add(a, uint32(BI)))
	m.Env.PyErr_SetString(m, BJ, BH+74446)
	a = m.M
	goto g
b3:
	oS = 0
	goto b4
}
