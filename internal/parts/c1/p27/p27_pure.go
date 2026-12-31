//go:build !arm64 && !amd64

package p27

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p26"
	"unsafe"
)

func Fn1829(m *base.Module, l0 int32) int32 {
	a := m.M
	var o8, b, o9, e0, pa, pb, pc, e1, e2, c9, dH, e3, e4, e5, e6, e7 int32
	var e8, dI, pd, pe, pf, pg, dJ, e9, dK, fa, ph, fb, dL, pi, fc, pj int32
	var fd, fe, ff, fg, fh, fi, fj, dM, ad, cG, fk, fl, dN, pk, pl, ce int32
	var da, bN, pm, pn, fm, fn, po, fo, fp, dO, cH, pp, pq, dP, db, dQ int32
	var dR, dc, dd, dS, de, dT, dU, pr, ps, fq, fr, df, pt, dg, fs, ft int32
	var pu, fu, fv, pv, dh, fw, pw, fx, px, fy, py, fz, fA, fB, dV, pz int32
	var pA, pB, fC, pC, fD, cI, fE, fF, fG, fH, pD, pE, fI, pF, pG, pH int32
	var pI, dW, pJ, pK, pL, pM, dX, pN, pO, fJ, pP, pQ, pR, pS, fK, pT int32
	var fL, pU, pV, pW, pX, bO, G, fM, di, ae, fN, fO, dY, aL, dZ, fP int32
	var pY, pZ, ba, fQ, p0, p1, fR, fS, p2, p3, bP, p4, fT, fU, p5, p6 int32
	var p7, fV, fW, fX, fY, fZ, f0, f1, f2, p8, p9, cf, H, f3, f4, f5 int32
	var f6, d0, af, f7, f8, f9, aM, d1, ga, qa, qb, bb, gb, qc, qd, gc int32
	var gd, ge, qe, qf, bQ, qg, gf, gg, qh, qi, qj, gh, gi, gj, gk, gl int32
	var gm, gn, gp, qk, ql, cg, w, gq, gr, gs, ag, gt, gu, cJ, d2, aN int32
	var d3, gv, qm, qn, bc, gw, qo, qp, gx, gy, qq, qr, bR, qs, gz, gA int32
	var qt, qu, qv, gB, gC, gD, gE, gF, gG, gH, gI, qw, qx, ch, gJ, d4 int32
	var x, gK, gL, gM, ah, gN, gO, aO, gP, dj, d5, gQ, qy, qz, bd, gR int32
	var qA, qB, gS, gT, qC, qD, bS, qE, gU, gV, qF, qG, qH, gW, gX, gY int32
	var gZ, g0, g1, g2, g3, qI, qJ, ci, qK, qL, I, g4, g5, g6, dk, ai int32
	var g7, g8, d6, aP, d7, g9, qM, qN, be, ha, qO, qP, hb, hc, qQ, qR int32
	var bT, qS, hd, he, qT, qU, qV, hf, hg, hh, hi, hj, hk, hl, hm, qW int32
	var qX, cj, J, hn, ho, hp, hq, d8, aj, hr, hs, ht, aQ, d9, hu, qY int32
	var qZ, bf, hv, q0, q1, hw, hx, hy, q2, q3, bU, q4, hz, hA, q5, q6 int32
	var q7, hB, hC, hD, hE, hF, hG, hH, hI, q8, q9, ck, y, hJ, hK, hL int32
	var ak, hM, hN, cK, ea, aR, eb, hO, ra, rb, bg, hP, rc, rd, hQ, hR int32
	var re, rf, bV, rg, hS, hT, rh, ri, rj, hU, hV, hW, hX, hY, hZ, h0 int32
	var h1, rk, rl, z, h2, dl, K, ec, h3, h4, ed, al, ee, h5, rm, rn int32
	var aa, h6, ro, rp, h7, h8, h9, bh, ia, cL, rq, rr, rs, rt, aS, ru int32
	var rv, rw, ef, ib, rx, ry, rz, ic, rA, rB, id, ie, ig, rC, rD, bC int32
	var rE, ih, ii, ij, rF, rG, rH, ik, il, im, in, io, ip, iq, ir, rI int32
	var rJ, cl, is, eg, L, it, iu, iv, am, iw, ix, aT, dm, eh, iy, rK int32
	var rL, bi, rM, rN, iz, iA, rO, rP, bW, rQ, iB, rR, rS, rT, iC, iD int32
	var iE, iF, iG, iH, iI, iJ, rU, rV, cm, N, iK, iL, iM, iN, dn, an int32
	var iO, iP, aU, ei, iQ, rW, rX, bj, rY, rZ, iR, iS, r0, r1, bX, r2 int32
	var iT, r3, r4, r5, iU, iV, iW, iX, iY, iZ, i0, i1, r6, r7, cn, O int32
	var i2, i3, i4, ej, ao, i5, i6, aV, ek, i7, r8, r9, bk, sa, sb, i8 int32
	var i9, ja, sc, sd, bY, se, jb, sf, sg, sh, jc, jd, je, jf, jg, jh int32
	var ji, jj, si, sj, co, jk, A, jl, jm, jn, ap, jo, jp, cM, aW, el int32
	var jq, sk, sl, bl, sm, sn, jr, js, so, sp, bZ, sq, jt, sr, ss, st int32
	var ju, jv, jw, jx, jy, jz, jA, jB, su, sv, cp, jC, em, P, jD, jE int32
	var jF, aq, jG, jH, aX, do, en, jI, sw, sx, bm, sy, sz, jJ, jK, sA int32
	var sB, b0, sC, jL, sD, sE, sF, jM, jN, jO, jP, jQ, jR, jS, jT, sG int32
	var sH, cq, Q, jU, jV, jW, jX, dp, ar, jY, jZ, aY, eo, j0, sI, sJ int32
	var bn, sK, sL, j1, j2, sM, sN, b1, sO, j3, sP, sQ, sR, j4, j5, j6 int32
	var j7, j8, j9, ka, kb, sS, sT, cr, kc, sU, sV, sW, kd, ke, sX, sY int32
	var cs, R, kf, kg, kh, ep, as, ki, kj, aZ, eq, kk, sZ, s0, bo, s1 int32
	var s2, kl, km, kn, s3, s4, b2, s5, ko, s6, s7, s8, kp, kq, kr, ks int32
	var kt, ku, kv, kw, s9, ta, ct, kx, B, ky, kz, kA, at, kB, kC, cN int32
	var a0, er, kD, tb, tc, bp, td, te, kE, kF, tf, tg, b3, th, kG, ti int32
	var tj, tk, kH, kI, kJ, kK, kL, kM, kN, kO, tl, tm, cu, kP, es, S int32
	var kQ, kR, kS, au, kT, kU, a1, dq, et, kV, tn, to, bq, tp, tq, kW int32
	var kX, tr, ts, b4, tt, kY, tu, tv, tw, kZ, k0, k1, k2, k3, k4, k5 int32
	var k6, tx, ty, cv, T, k7, k8, k9, la, dr, av, lb, lc, a2, eu, ld int32
	var tz, tA, br, tB, tC, le, lf, tD, tE, b5, tF, lg, tG, tH, tI, lh int32
	var li, lj, lk, ll, lm, ln, lo, tJ, tK, cw, U, lp, lq, lr, ev, aw int32
	var ls, lt, a3, ew, lu, tL, tM, bs, tN, tO, lv, lw, lx, tP, tQ, b6 int32
	var tR, ly, tS, tT, tU, lz, lA, lB, lC, lD, lE, lF, lG, tV, tW, cx int32
	var lH, C, lI, lJ, lK, ax, lL, lM, cO, a4, ex, lN, tX, tY, bt, tZ int32
	var t0, lO, lP, t1, t2, b7, t3, lQ, t4, t5, t6, lR, lS, lT, lU, lV int32
	var lW, lX, lY, t7, t8, cy, lZ, ey, V, l1, l2, l3, W, l4, l5, ay int32
	var ds, ez, l6, t9, ua, ab, ub, uc, l7, l8, bu, cP, ud, ue, uf, ug int32
	var bv, uh, ui, uj, uk, ul, l9, um, un, ma, mb, mc, uo, up, bD, uq int32
	var md, me, mf, mg, ur, us, ut, mh, mi, mj, mk, ml, mm, mn, mo, uu int32
	var uv, cz, X, mp, mq, mr, ms, eA, az, mt, mu, mv, a5, eB, mw, uw int32
	var ux, bw, mx, uy, uz, my, mz, mA, uA, uB, b8, uC, mB, mC, uD, uE int32
	var uF, mD, mE, mF, mG, mH, mI, mJ, mK, uG, uH, cA, D, mL, mM, mN int32
	var aA, mO, mP, cQ, eC, a6, eD, mQ, uI, uJ, bx, mR, uK, uL, mS, mT int32
	var uM, uN, b9, uO, mU, mV, uP, uQ, uR, mW, mX, mY, mZ, m0, m1, m2 int32
	var m3, uS, uT, cB, m4, eE, E, m5, m6, m7, v, m8, m9, ac, cR, eF int32
	var na, uU, uV, u, nb, uW, uX, nc, nd, eG, aH, cS, uY, uZ, u0, u1 int32
	var by, u2, u3, u4, u5, u6, ne, u7, u8, nf, ng, nh, cT, u9, va, vb int32
	var vc, bE, vd, ve, vf, vg, ni, vh, vi, nj, nk, nl, vj, vk, bF, vl int32
	var nm, nn, no, np, vm, vn, vo, nq, nr, ns, nt, nu, nv, nw, nx, vp int32
	var vq, cC, Y, ny, nz, nA, dt, aB, nB, nC, eH, a7, eI, nD, vr, vs int32
	var bz, nE, vt, vu, nF, nG, vv, vw, ca, vx, nH, nI, vy, vz, vA, nJ int32
	var nK, nL, nM, nN, nO, nP, nQ, vB, vC, cD, Z, nR, nS, nT, nU, eJ int32
	var aC, nV, nW, nX, a8, eK, nY, vD, vE, bA, nZ, vF, vG, n0, n1, n2 int32
	var vH, vI, cb, vJ, n3, n4, vK, vL, vM, n5, n6, n7, n8, n9, oa, ob int32
	var oc, vN, vO, cE, F, od, oe, of, aD, og, oh, cU, eL, a9, eM, oi int32
	var vP, vQ, bB, oj, vR, vS, ok, ol, vT, vU, cc, vV, om, on, vW, vX int32
	var vY, oo, op, oq, or, os, ot, ou, ov, cF, ow, ox, vZ, v0, v1, oy int32
	var oz, eN, eO, eP, eQ, oA, bG, bH, bI, bJ, oB, eR, du, dv, cV, dw int32
	var aI, aJ, aK, oC, oD, oE, eS, oF, oG, oH, dx, dy, dz, dA, oI, cW int32
	var cX, cY, cZ, oJ, cd, bK, oK, dB, eT, dC, dD, dE, dF, oL, h, i int32
	var j, k, l, n, oM, oN, c, d, e, f, g, oO, oP, c0, c1, c2 int32
	var c3, q, r, s, t, oQ, oR, c4, c5, c6, aE, aF, aG, oS, oT, c7 int32
	var c8, bL, bM, oU, oV, oW, eU, eV, oX, oY, v2, v3, v4, eW, eX, oZ int32
	var o0, o1, o2, o, p, v5, o3, v6, v7, eY, o4, dG, v8, o5, o6, v9 int32
	var wa, wb, wc, wd, we, o7, eZ int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ph, p4, qg, qs, qE, qS, q4, rg, ru, rv, rE, rQ, r2, se, sq, sC
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = sO, s5, th, tt, tF, tR, t3, uh, ui, uq, uC, uO, u2, u3, vd, vl
	_, _, _ = vx, vJ, vV
	o8 = m.G0
	b = o8 - 256
	m.G0 = b
	o9 = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[0])))
	if e0 == 0 {
		goto cZ
	}
	if e0 != l0 {
		goto c0
	}
	eZ = 0
x:
	m.G0 = b + 256
	return eZ
cZ:
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < e1 {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e1 + 1
c1:
	e2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[0]))) = l0
	c9 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[1]))) = c9
	dH = 0
	if c9 != 0 {
		goto c2
	}
	o = dH
	p = 1
c:
	v5 = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[0])))
	if o3 == 0 {
		goto c3
	}
	v6 = m.G1
	v7 = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[1])))
	if o^1|base.B2i32(v7 == 0) != 0 {
		dG = o3
		goto c4
	}
	eY = m.G1
	Fn1841(m, eY+18772, p, eY+1324)
	a = m.M
	o4 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[0])))
	if o4 == 0 {
		goto g
	}
	dG = o4
c4:
	v8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(v8)+uint32(_consts[0]))) = 0
	o5 = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < o5 {
		goto g
	}
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = o6
	if o6 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
g:
	wd = m.G1
	we = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[0])))
	if we != 0 {
		goto c5
	}
	o7 = -1
c6:
	eZ = o7
	goto x
c0:
	pa = m.G1
	pb = m.G6
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	m.Env.PyErr_SetString(m, pc, pa+100910)
	a = m.M
	eZ = -1
	goto x
c2:
	e3 = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < e3 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = e3 + 1
c7:
	e4 = m.G1
	e5 = m.Env.PyImport_AddModuleRef(m, e4+20925)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[2]))) = e5
	if e5 == 0 {
		o = dH
		p = 1
		goto c
	}
	e6 = m.G1
	e7 = m.Env.PyImport_AddModuleRef(m, e6+68456)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[3]))) = e7
	if e7 == 0 {
		o = dH
		p = 1
		goto c
	}
	e8 = 0
	dI = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[0])))
	pe = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[2])))
	pf = m.Env.PyObject_SetAttrString(m, pd, dI+88099, pe)
	a = m.M
	if !(e8 <= pf) {
		o = e8
		p = 1
		goto c
	}
	pg = m.G7
	dJ = *(*int32)(unsafe.Add(a, uint32(pg)))
	if dJ&-65536 == 51314688 {
		goto c8
	}
	e9 = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(dJ) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(dJ)>>(uint(e9)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	dK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dK + 18777
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dK + 57703
	fa = b + 48
	ph = m.Env.PyOS_snprintf(m, fa, int32(200), dK+79118, b+e9)
	a = m.M
	fb = 1
	dL = 0
	pi = m.Env.PyErr_WarnEx(m, dL, fa, fb)
	a = m.M
	if pi < dL {
		o = dL
		p = fb
		goto c
	}
c8:
	fc = 0
	pj = m.G1
	fd = m.Env.PyTuple_New(m, fc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[4]))) = fd
	if fd == 0 {
		o = fc
		p = 1
		goto c
	}
	fe = 0
	ff = m.G1
	fg = m.Env.PyBytes_FromStringAndSize(m, ff+106951, fe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[5]))) = fg
	if fg == 0 {
		o = fe
		p = 1
		goto c
	}
	fh = 0
	fi = m.G1
	fj = m.Env.PyUnicode_FromStringAndSize(m, fi+106951, fh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[6]))) = fj
	if fj == 0 {
		o = fh
		p = 1
		goto c
	}
	dM = 0
	ad = m.Env.PyBytes_FromStringAndSize(m, dM, int32(2473))
	a = m.M
	if ad == dM {
		o = dM
		p = 1
		goto c
	}
	cG = ad + 16
	fk = 0
	fl = fk
	dN = fk
c9:
	pk = m.G1
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(pk+199328+dN))))
	ce = fl
	da = pl | 65280
	bN = dN + 1
da:
	if da&1 == 0 {
		goto db
	}
	pm = m.G1
	pn = int32(*(*uint8)(unsafe.Add(a, uint32(pm+199328+bN))))
	*(*uint8)(unsafe.Add(a, uint32(cG+ce))) = uint8(pn)
	fm = 1
	dc = ce + fm
	dd = bN + fm
dc:
	if 2473 <= uint32(dc) {
		goto dd
	}
	if da&512 == 0 {
		fl = dc
		dN = dd
		goto c9
	}
	ce = dc
	da = int32(uint32(da) >> 1)
	bN = dd
	goto da
dd:
	if dd != 1598 {
		goto de
	}
	dS = 0
	de = dS
	dT = dS
	dU = dS
df:
	pr = m.G1
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(pr+198960+de))))
	fq = ps & 127
	fr = 0
	df = m.Env.PyUnicode_DecodeUTF8(m, cG+dT, fq, fr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = df
	if df == fr {
		dg = df
		goto y
	}
	if uint32(dU) < 30 {
		dg = df
		goto y
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	pt = *(*int32)(unsafe.Add(a, uint32(b)+48))
	dg = pt
y:
	if dg != 0 {
		goto dg
	}
	fs = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fs {
		goto q
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ft
	if ft != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
q:
	o = 0
	p = 1
	goto c
db:
	fn = bN + 2
	po = m.G1
	fo = po + 199328 + bN
	fp = int32(*(*int8)(unsafe.Add(a, uint32(fo))))
	dO = fp & 255
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(fo+1))))
	if fp <= -1 {
		goto dh
	}
	dP = fn
	db = cH
	dQ = dO
z:
	dR = db + 3
	if dR == 0 {
		goto di
	}
	base.MemoryCopy(m, cG+ce, cG+(ce-(dQ+db))+-3, dR)
di:
	dc = dR + ce
	dd = dP
	goto dc
dh:
	if !(base.I32_extend8_s(cH) < 0) {
		dP = fn
		db = cH & 31
		dQ = cH<<2&384 + dO
		goto z
	}
	pp = m.G1
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(pp+199328+bN+2))))
	dP = bN + 3
	db = pq
	dQ = cH<<7&16256 + dO
	goto z
A:
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	o = o1
	p = o2
	goto c
de:
	v2 = m.G1
	v3 = m.G6
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)))
	m.Env.PyErr_SetString(m, v4, v2+77622)
	a = m.M
	eW = 1
	eX = 0
	oZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < oZ {
		o = eX
		p = eW
		goto c
	}
	o0 = oZ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = o0
	if o0 != 0 {
		o = eX
		p = eW
		goto c
	}
	o1 = eX
	o2 = eW
	goto A
dj:
	pv = m.G1
	dh = cG + fu
	fw = m.Env.PyBytes_FromStringAndSize(m, dh, int32(21))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[7]))) = fw
	if fw == 0 {
		goto m
	}
	pw = m.G1
	fx = m.Env.PyBytes_FromStringAndSize(m, dh+21, int32(15))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[8]))) = fx
	if fx == 0 {
		goto m
	}
	px = m.G1
	fy = m.Env.PyBytes_FromStringAndSize(m, dh+36, int32(16))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[9]))) = fy
	if fy == 0 {
		goto m
	}
	py = m.G1
	fz = m.Env.PyBytes_FromStringAndSize(m, dh+52, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[10]))) = fz
	if fz == 0 {
		goto m
	}
	fA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fA {
		goto B
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fB
	if fB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
B:
	dV = 104
dk:
	pz = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(pz+920708+dV)))
	pB = m.Env.PyObject_Hash(m, pA)
	a = m.M
	if pB == -1 {
		goto q
	}
	fC = dV + 4
	if fC != 484 {
		dV = fC
		goto dk
	}
	pC = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = pC
	fD = 1
	cI = m.Env.PyTuple_Pack(m, fD, b)
	a = m.M
	if cI == 0 {
		goto dl
	}
	fE = m.G1
	fF = Fn1830(m, 0, fE+728144, cI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[11]))) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < fG {
		fI = fF
		goto dm
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = fH
	if fH != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
dn:
	pD = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[11])))
	fI = pE
dm:
	if fI != 0 {
		goto C
	}
dl:
	pF = m.Env.PyErr_Occurred(m)
	a = m.M
	if pF == 0 {
		goto C
	}
	o = fD
	p = 1
	goto c
dg:
	pu = m.G1
	*(*int32)(unsafe.Add(a, uint32(pu+920708+de+104))) = dg
	fu = dT + fq
	fv = dU + 1
	if fv != 91 {
		de = de + 4
		dT = fu
		dU = fv
		goto df
	}
	goto dj
m:
	eU = 1
	eV = 0
	oX = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < oX {
		o = eV
		p = eU
		goto c
	}
	oY = oX + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = oY
	if oY == 0 {
		o1 = eV
		o2 = eU
		goto A
	}
	o = eV
	p = eU
	goto c
C:
	pG = m.Env.PyErr_Occurred(m)
	a = m.M
	if pG != 0 {
		goto h
	}
	pH = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[12])))
	if pI == 0 {
		goto do
	}
	dW = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[0])))
	pK = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[13])))
	pL = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[14])))
	pM = m.Env.PyObject_SetAttr(m, pJ, pK, pL)
	a = m.M
	if pM < 0 {
		goto h
	}
do:
	dX = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if dX == 0 {
		goto h
	}
	pN = m.G1
	pO = m.Env.PyDict_GetItemString(m, dX, pN+18777)
	a = m.M
	if pO != 0 {
		goto dp
	}
	fJ = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[0])))
	pQ = m.Env.PyDict_SetItemString(m, dX, fJ+18777, pP)
	a = m.M
	if pQ < 0 {
		goto h
	}
dp:
	pR = Fn1831(m)
	a = m.M
	if pR < 0 {
		goto h
	}
	pS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pS
	fK = 1
	pT = m.G1
	fL = m.Env.PyTuple_FromArray(m, b+48, fK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[15]))) = fL
	if fL != 0 {
		goto dq
	}
	o = fK
	p = 1
	goto c
h:
	oW = 1
	o = oW
	p = oW
	goto c
dq:
	pU = Fn1832(m)
	a = m.M
	if pU < 0 {
		goto h
	}
	pV = Fn1833(m)
	a = m.M
	if pV < 0 {
		goto h
	}
	pW = m.G20
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pX
	bO = 1
	G = m.Env.PyTuple_FromArray(m, b+48, bO)
	a = m.M
	if G == 0 {
		o = bO
		p = 8
		goto c
	}
	fM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fM {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = fM + 1
dr:
	di = 8
	ae = Fn1834(m, G)
	a = m.M
	if ae == 0 {
		dB = G
		eT = di
		goto r
	}
	fN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fN {
		goto D
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fO
	if fO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
D:
	dY = 0
	aL = Fn1835(m, ae)
	a = m.M
	if aL == dY {
		bG = G
		bH = di
		bI = ae
		bJ = dY
		goto i
	}
	dZ = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[16])))
	pY = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[17])))
	pZ = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[18])))
	ba = Fn1836(m, aL, ae, fP, fP, pY, pZ)
	a = m.M
	if ba != 0 {
		goto ds
	}
	h = G
	i = di
	j = aL
	k = ae
	l = 0
	n = dY
b:
	oM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < oM {
		goto E
	}
	oN = oM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = oN
	if oN != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	if j == 0 {
		c0 = i
		c1 = k
		c2 = l
		c3 = n
		goto s
	}
	c = i
	d = j
	e = k
	f = l
	g = n
a:
	oO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < oO {
		c0 = c
		c1 = e
		c2 = f
		c3 = g
		goto s
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = oP
	if oP != 0 {
		c0 = c
		c1 = e
		c2 = f
		c3 = g
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c0 = c
	c1 = e
	c2 = f
	c3 = g
s:
	if c1 == 0 {
		c4 = c0
		c5 = c2
		c6 = c3
		goto t
	}
	q = c0
	r = c1
	s = c2
	t = c3
d:
	oQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < oQ {
		c4 = q
		c5 = s
		c6 = t
		goto t
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = oR
	if oR != 0 {
		c4 = q
		c5 = s
		c6 = t
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	c4 = q
	c5 = s
	c6 = t
t:
	if c5 == 0 {
		c7 = c4
		c8 = c6
		goto u
	}
	aE = c4
	aF = c5
	aG = c6
f:
	oS = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < oS {
		c7 = aE
		c8 = aG
		goto u
	}
	oT = oS + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = oT
	if oT != 0 {
		c7 = aE
		c8 = aG
		goto u
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	c7 = aE
	c8 = aG
u:
	if c8 == 0 {
		o = bO
		p = c7
		goto c
	}
	bL = c7
	bM = c8
k:
	oU = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < oU {
		o = bO
		p = bL
		goto c
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = oV
	if oV != 0 {
		o = bO
		p = bL
		goto c
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	o = bO
	p = bL
	goto c
n:
	oL = 0
	h = dC
	i = dD
	j = dE
	k = dF
	l = oL
	n = oL
	goto b
r:
	dC = dB
	dD = eT
	dE = dB
	dF = 0
	goto n
j:
	oK = 0
	c = cd
	d = bK
	e = bK
	f = oK
	g = oK
	goto a
l:
	oJ = 0
	h = cW
	i = cX
	j = oJ
	k = cY
	l = cZ
	n = oJ
	goto b
o:
	oI = 0
	h = dx
	i = dy
	j = dz
	k = oI
	l = dA
	n = oI
	goto b
F:
	dC = oF
	dD = oG
	dE = 0
	dF = oH
	goto n
G:
	eS = 0
	c = oD
	d = oE
	e = eS
	f = eS
	g = eS
	goto a
e:
	oC = 0
	c = aI
	d = aJ
	e = oC
	f = oC
	g = aK
	goto a
p:
	c = dv
	d = cV
	e = 0
	f = cV
	g = dw
	goto a
v:
	q = eR
	r = du
	s = 0
	t = du
	goto d
i:
	oB = 0
	h = bG
	i = bH
	j = oB
	k = bI
	l = oB
	n = bJ
	goto b
ds:
	if ae == G {
		goto dt
	}
	fQ = 0
	p0 = m.G1
	p1 = m.Env.PyDict_SetItemString(m, ba, p0+88431, G)
	a = m.M
	if p1 < fQ {
		h = G
		i = di
		j = aL
		k = ae
		l = ba
		n = fQ
		goto b
	}
dt:
	fR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fR {
		goto H
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fS
	if fS != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
H:
	p2 = m.G1
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[16])))
	bP = Fn1837(m, aL, p3, ae, ba)
	a = m.M
	if bP == 0 {
		c = 8
		d = aL
		e = ae
		f = ba
		g = 0
		goto a
	}
	p4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bP)
	a = m.M
	fT = 0
	fU = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[1])))
	p6 = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[16])))
	p7 = m.Env.PyDict_SetItem(m, p5, p6, bP)
	a = m.M
	if !(fT <= p7) {
		h = bP
		i = 8
		j = aL
		k = ae
		l = ba
		n = fT
		goto b
	}
	fV = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < fV {
		goto I
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = fW
	if fW != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
I:
	fX = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fX {
		goto J
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fY
	if fY != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
J:
	fZ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fZ {
		goto K
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = f0
	if f0 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
K:
	f1 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < f1 {
		goto L
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = f2
	if f2 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
L:
	p8 = m.G1
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[16])))
	cf = Fn1838(m, p9)
	a = m.M
	if cf == 0 {
		o = bO
		p = 12
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cf
	H = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if H == 0 {
		f3 = 0
		q = 12
		r = cf
		s = f3
		t = f3
		goto d
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < f4 {
		goto M
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = f5
	if f5 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
M:
	f6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < f6 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = f6 + 1
du:
	d0 = 12
	af = Fn1834(m, H)
	a = m.M
	if af == 0 {
		cd = d0
		bK = H
		goto j
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < f7 {
		goto N
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = f8
	if f8 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
N:
	f9 = 0
	aM = Fn1835(m, af)
	a = m.M
	if aM == 0 {
		c = d0
		d = H
		e = 0
		f = af
		g = f9
		goto a
	}
	d1 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[19])))
	qa = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[17])))
	qb = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[20])))
	bb = Fn1836(m, aM, af, ga, ga, qa, qb)
	a = m.M
	if bb == 0 {
		c = d0
		d = H
		e = aM
		f = af
		g = f9
		goto a
	}
	if af == H {
		goto dv
	}
	gb = 0
	qc = m.G1
	qd = m.Env.PyDict_SetItemString(m, bb, qc+88431, H)
	a = m.M
	if !(gb <= qd) {
		h = bb
		i = 12
		j = H
		k = aM
		l = af
		n = gb
		goto b
	}
dv:
	gc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gc {
		goto O
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gd
	if gd != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
O:
	ge = 12
	qe = m.G1
	qf = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[19])))
	bQ = Fn1837(m, aM, qf, af, bb)
	a = m.M
	if bQ == 0 {
		cW = bb
		cX = ge
		cY = aM
		cZ = af
		goto l
	}
	qg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bQ)
	a = m.M
	gf = 0
	gg = m.G1
	qh = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[1])))
	qi = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[19])))
	qj = m.Env.PyDict_SetItem(m, qh, qi, bQ)
	a = m.M
	if qj < gf {
		h = bb
		i = ge
		j = bQ
		k = aM
		l = af
		n = gf
		goto b
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < gh {
		goto P
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = gi
	if gi != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
P:
	gj = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gj {
		goto Q
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gk
	if gk != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
Q:
	gl = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gl {
		goto R
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gm
	if gm != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
R:
	gn = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gn {
		goto S
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gp
	if gp != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
S:
	qk = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[19])))
	cg = Fn1838(m, ql)
	a = m.M
	if cg == 0 {
		o = 1
		p = 16
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cg
	w = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if w == 0 {
		aE = 16
		aF = cg
		aG = 0
		goto f
	}
	gq = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < gq {
		goto T
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = gr
	if gr != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
T:
	gs = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gs {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = gs + 1
dw:
	ag = Fn1834(m, w)
	a = m.M
	if ag == 0 {
		q = 16
		r = w
		s = w
		t = 0
		goto d
	}
	gt = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gt {
		goto U
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gu
	if gu != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
U:
	cJ = 16
	d2 = 0
	aN = Fn1835(m, ag)
	a = m.M
	if aN == d2 {
		bG = ag
		bH = cJ
		bI = w
		bJ = d2
		goto i
	}
	d3 = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[21])))
	qm = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[17])))
	qn = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[22])))
	bc = Fn1836(m, aN, ag, gv, gv, qm, qn)
	a = m.M
	if bc == 0 {
		h = ag
		i = cJ
		j = 0
		k = w
		l = aN
		n = d2
		goto b
	}
	if ag == w {
		goto dx
	}
	gw = 0
	qo = m.G1
	qp = m.Env.PyDict_SetItemString(m, bc, qo+88431, w)
	a = m.M
	if qp < gw {
		h = ag
		i = cJ
		j = bc
		k = w
		l = aN
		n = gw
		goto b
	}
dx:
	gx = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gx {
		goto V
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gy
	if gy != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
V:
	qq = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[21])))
	bR = Fn1837(m, aN, qr, ag, bc)
	a = m.M
	if bR == 0 {
		dx = ag
		dy = cJ
		dz = bc
		dA = aN
		goto o
	}
	qs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bR)
	a = m.M
	gz = 0
	gA = m.G1
	qt = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[1])))
	qu = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[21])))
	qv = m.Env.PyDict_SetItem(m, qt, qu, bR)
	a = m.M
	if qv < gz {
		h = ag
		i = cJ
		j = bc
		k = bR
		l = aN
		n = gz
		goto b
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < gB {
		goto W
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = gC
	if gC != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
W:
	gD = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gD {
		goto X
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gE
	if gE != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
X:
	gF = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gF {
		goto Y
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gG
	if gG != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
Y:
	gH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gH {
		goto Z
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gI
	if gI != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
Z:
	qw = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[19])))
	ch = Fn1838(m, qx)
	a = m.M
	if ch == 0 {
		o = 1
		p = 20
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ch
	gJ = 20
	d4 = 0
	x = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if x == d4 {
		oF = ch
		oG = gJ
		oH = d4
		goto F
	}
	gK = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < gK {
		goto aa
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = gL
	if gL != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
aa:
	gM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gM {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = gM + 1
dy:
	ah = Fn1834(m, x)
	a = m.M
	if ah == 0 {
		cW = x
		cX = gJ
		cY = d4
		cZ = x
		goto l
	}
	gN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gN {
		goto ab
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gO
	if gO != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ab:
	aO = Fn1835(m, ah)
	a = m.M
	if aO == 0 {
		gP = 0
		c = 20
		d = ah
		e = gP
		f = x
		g = gP
		goto a
	}
	dj = 20
	d5 = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[23])))
	qy = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[17])))
	qz = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[24])))
	bd = Fn1836(m, aO, ah, gQ, gQ, qy, qz)
	a = m.M
	if bd == 0 {
		dx = aO
		dy = dj
		dz = ah
		dA = x
		goto o
	}
	if ah == x {
		goto dz
	}
	gR = 0
	qA = m.G1
	qB = m.Env.PyDict_SetItemString(m, bd, qA+88431, x)
	a = m.M
	if qB < gR {
		h = aO
		i = dj
		j = ah
		k = bd
		l = x
		n = gR
		goto b
	}
dz:
	gS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gS {
		goto ac
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gT
	if gT != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ac:
	qC = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[23])))
	bS = Fn1837(m, aO, qD, ah, bd)
	a = m.M
	if bS == 0 {
		dC = aO
		dD = dj
		dE = ah
		dF = bd
		goto n
	}
	qE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bS)
	a = m.M
	gU = 0
	gV = m.G1
	qF = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[1])))
	qG = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[23])))
	qH = m.Env.PyDict_SetItem(m, qF, qG, bS)
	a = m.M
	if qH < gU {
		h = aO
		i = dj
		j = ah
		k = bd
		l = bS
		n = gU
		goto b
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < gW {
		goto ad
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = gX
	if gX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
ad:
	gY = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gY {
		goto ae
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gZ
	if gZ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
ae:
	g0 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < g0 {
		goto af
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = g1
	if g1 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
af:
	g2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < g2 {
		goto ag
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = g3
	if g3 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ag:
	qI = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[16])))
	ci = Fn1838(m, qJ)
	a = m.M
	if ci == 0 {
		o = 1
		p = 24
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ci
	qK = m.G16
	qL = *(*int32)(unsafe.Add(a, uint32(qK)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qL
	I = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if I == 0 {
		oD = 24
		oE = ci
		goto G
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < g4 {
		goto ah
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = g5
	if g5 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
ah:
	g6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < g6 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = g6 + 1
dA:
	dk = 24
	ai = Fn1834(m, I)
	a = m.M
	if ai == 0 {
		dB = I
		eT = dk
		goto r
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < g7 {
		goto ai
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = g8
	if g8 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ai:
	d6 = 0
	aP = Fn1835(m, ai)
	a = m.M
	if aP == d6 {
		bG = I
		bH = dk
		bI = ai
		bJ = d6
		goto i
	}
	d7 = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[25])))
	qM = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[17])))
	qN = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[26])))
	be = Fn1836(m, aP, ai, g9, g9, qM, qN)
	a = m.M
	if be == 0 {
		h = I
		i = dk
		j = aP
		k = ai
		l = 0
		n = d6
		goto b
	}
	if ai == I {
		goto dB
	}
	ha = 0
	qO = m.G1
	qP = m.Env.PyDict_SetItemString(m, be, qO+88431, I)
	a = m.M
	if qP < ha {
		h = I
		i = dk
		j = aP
		k = ai
		l = be
		n = ha
		goto b
	}
dB:
	hb = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hb {
		goto aj
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hc
	if hc != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aj:
	qQ = m.G1
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[25])))
	bT = Fn1837(m, aP, qR, ai, be)
	a = m.M
	if bT == 0 {
		c = 24
		d = aP
		e = ai
		f = be
		g = 0
		goto a
	}
	qS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bT)
	a = m.M
	hd = 0
	he = m.G1
	qT = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[1])))
	qU = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[25])))
	qV = m.Env.PyDict_SetItem(m, qT, qU, bT)
	a = m.M
	if !(hd <= qV) {
		h = bT
		i = 24
		j = aP
		k = ai
		l = be
		n = hd
		goto b
	}
	hf = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hf {
		goto ak
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hg
	if hg != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
ak:
	hh = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < hh {
		goto al
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = hi
	if hi != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
al:
	hj = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hj {
		goto am
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hk
	if hk != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
am:
	hl = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hl {
		goto an
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hm
	if hm != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
an:
	qW = m.G1
	qX = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[16])))
	cj = Fn1838(m, qX)
	a = m.M
	if cj == 0 {
		o = 1
		p = 28
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cj
	J = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if J == 0 {
		hn = 0
		q = 28
		r = cj
		s = hn
		t = hn
		goto d
	}
	ho = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ho {
		goto ao
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = hp
	if hp != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
ao:
	hq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hq {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = hq + 1
dC:
	d8 = 28
	aj = Fn1834(m, J)
	a = m.M
	if aj == 0 {
		cd = d8
		bK = J
		goto j
	}
	hr = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hr {
		goto ap
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hs
	if hs != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ap:
	ht = 0
	aQ = Fn1835(m, aj)
	a = m.M
	if aQ == 0 {
		c = d8
		d = J
		e = 0
		f = aj
		g = ht
		goto a
	}
	d9 = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[27])))
	qY = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[17])))
	qZ = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[28])))
	bf = Fn1836(m, aQ, aj, hu, hu, qY, qZ)
	a = m.M
	if bf == 0 {
		c = d8
		d = J
		e = aQ
		f = aj
		g = ht
		goto a
	}
	if aj == J {
		goto dD
	}
	hv = 0
	q0 = m.G1
	q1 = m.Env.PyDict_SetItemString(m, bf, q0+88431, J)
	a = m.M
	if !(hv <= q1) {
		h = bf
		i = 28
		j = J
		k = aQ
		l = aj
		n = hv
		goto b
	}
dD:
	hw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hw {
		goto aq
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hx
	if hx != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aq:
	hy = 28
	q2 = m.G1
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[27])))
	bU = Fn1837(m, aQ, q3, aj, bf)
	a = m.M
	if bU == 0 {
		cW = bf
		cX = hy
		cY = aQ
		cZ = aj
		goto l
	}
	q4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bU)
	a = m.M
	hz = 0
	hA = m.G1
	q5 = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[1])))
	q6 = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[27])))
	q7 = m.Env.PyDict_SetItem(m, q5, q6, bU)
	a = m.M
	if q7 < hz {
		h = bf
		i = hy
		j = bU
		k = aQ
		l = aj
		n = hz
		goto b
	}
	hB = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hB {
		goto ar
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = hC
	if hC != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
ar:
	hD = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hD {
		goto as
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hE
	if hE != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
as:
	hF = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < hF {
		goto at
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = hG
	if hG != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
at:
	hH = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hH {
		goto au
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hI
	if hI != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
au:
	q8 = m.G1
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)+uint32(_consts[16])))
	ck = Fn1838(m, q9)
	a = m.M
	if ck == 0 {
		o = 1
		p = 32
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ck
	y = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if y == 0 {
		aE = 32
		aF = ck
		aG = 0
		goto f
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < hJ {
		goto av
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = hK
	if hK != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
av:
	hL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hL {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = hL + 1
dE:
	ak = Fn1834(m, y)
	a = m.M
	if ak == 0 {
		q = 32
		r = y
		s = y
		t = 0
		goto d
	}
	hM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hM {
		goto aw
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hN
	if hN != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aw:
	cK = 32
	ea = 0
	aR = Fn1835(m, ak)
	a = m.M
	if aR == ea {
		bG = ak
		bH = cK
		bI = y
		bJ = ea
		goto i
	}
	eb = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[29])))
	ra = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[17])))
	rb = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[30])))
	bg = Fn1836(m, aR, ak, hO, hO, ra, rb)
	a = m.M
	if bg == 0 {
		h = ak
		i = cK
		j = 0
		k = y
		l = aR
		n = ea
		goto b
	}
	if ak == y {
		goto dF
	}
	hP = 0
	rc = m.G1
	rd = m.Env.PyDict_SetItemString(m, bg, rc+88431, y)
	a = m.M
	if rd < hP {
		h = ak
		i = cK
		j = bg
		k = y
		l = aR
		n = hP
		goto b
	}
dF:
	hQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hQ {
		goto ax
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hR
	if hR != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ax:
	re = m.G1
	rf = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[29])))
	bV = Fn1837(m, aR, rf, ak, bg)
	a = m.M
	if bV == 0 {
		dx = ak
		dy = cK
		dz = bg
		dA = aR
		goto o
	}
	rg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bV)
	a = m.M
	hS = 0
	hT = m.G1
	rh = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[1])))
	ri = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[29])))
	rj = m.Env.PyDict_SetItem(m, rh, ri, bV)
	a = m.M
	if rj < hS {
		h = ak
		i = cK
		j = bg
		k = bV
		l = aR
		n = hS
		goto b
	}
	hU = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hU {
		goto ay
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = hV
	if hV != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
ay:
	hW = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hW {
		goto az
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = hX
	if hX != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
az:
	hY = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hY {
		goto aA
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = hZ
	if hZ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aA:
	h0 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < h0 {
		goto aB
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = h1
	if h1 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aB:
	rk = m.G34
	rl = *(*int32)(unsafe.Add(a, uint32(rk)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rl
	z = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if z == 0 {
		o = 1
		p = 37
		goto c
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < h2 {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = h2 + 1
dG:
	dl = 37
	K = Fn1834(m, z)
	a = m.M
	if K == 0 {
		ec = 0
		h = z
		i = dl
		j = ec
		k = ec
		l = z
		n = ec
		goto b
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < h3 {
		goto aC
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = h4
	if h4 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aC:
	ed = 0
	al = Fn1835(m, K)
	a = m.M
	if al == ed {
		eN = z
		eO = dl
		eP = K
		eQ = ed
		goto w
	}
	ee = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[31])))
	rm = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[17])))
	rn = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[32])))
	aa = Fn1836(m, al, K, h5, h5, rm, rn)
	a = m.M
	if aa != 0 {
		goto dH
	}
	h = z
	i = dl
	j = K
	k = 0
	l = al
	n = ed
	goto b
w:
	oA = 0
	h = eN
	i = eO
	j = eP
	k = oA
	l = oA
	n = eQ
	goto b
dH:
	if K == z {
		goto dI
	}
	h6 = 0
	ro = m.G1
	rp = m.Env.PyDict_SetItemString(m, aa, ro+88431, z)
	a = m.M
	if rp < h6 {
		h = z
		i = dl
		j = K
		k = aa
		l = al
		n = h6
		goto b
	}
dI:
	h7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < h7 {
		goto aD
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = h8
	if h8 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aD:
	h9 = 0
	bh = m.Env.PyList_New(m, h9)
	a = m.M
	if bh == 0 {
		c = 37
		d = K
		e = aa
		f = al
		g = h9
		goto a
	}
	ia = 40
	cL = m.G1
	rq = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[33])))
	rr = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[17])))
	rs = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[1])))
	rt = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[34])))
	aS = Fn1839(m, cL+728080, rq, rr, rs, rt)
	a = m.M
	if aS == 0 {
		h = bh
		i = ia
		j = K
		k = aa
		l = al
		n = 0
		goto b
	}
	ru = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aS)
	a = m.M
	rv = m.Env.PyList_Append(m, bh, aS)
	a = m.M
	rw = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(aS)+64)) = ef
	ib = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < ib {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = ib + 1
dJ:
	rx = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ry = m.G9
	rz = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[35])))
	if rx != ry {
		goto dK
	}
	rA = m.Env.PyDict_SetItem(m, aa, ic, aS)
	a = m.M
	id = rA
dL:
	if id < 0 {
		h = bh
		i = ia
		j = K
		k = aa
		l = al
		n = aS
		goto b
	}
	ie = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ie {
		goto aE
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ig
	if ig != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aE:
	rC = m.G1
	rD = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[31])))
	bC = Fn1837(m, al, rD, K, aa)
	a = m.M
	if bC != 0 {
		goto dM
	}
	h = bh
	i = 37
	j = K
	k = aa
	l = al
	n = 0
	goto b
dK:
	rB = m.Env.PyObject_SetItem(m, aa, ic, aS)
	a = m.M
	id = rB
	goto dL
dM:
	rE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bC)
	a = m.M
	Fn1840(m, bh, bC)
	a = m.M
	ih = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ih {
		goto aF
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = ii
	if ii != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aF:
	ij = m.G1
	rF = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[1])))
	rG = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[31])))
	rH = m.Env.PyDict_SetItem(m, rF, rG, bC)
	a = m.M
	if !(0 <= rH) {
		c = 37
		d = K
		e = aa
		f = al
		g = bC
		goto a
	}
	ik = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ik {
		goto aG
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = il
	if il != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
aG:
	im = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < im {
		goto aH
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = in
	if in != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aH:
	io = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < io {
		goto aI
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ip
	if ip != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aI:
	iq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < iq {
		goto aJ
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ir
	if ir != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aJ:
	rI = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[31])))
	cl = Fn1838(m, rJ)
	a = m.M
	if cl == 0 {
		o = 1
		p = 45
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cl
	is = 45
	eg = 0
	L = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if L == eg {
		aI = is
		aJ = cl
		aK = eg
		goto e
	}
	it = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < it {
		goto aK
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = iu
	if iu != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
aK:
	iv = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < iv {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = iv + 1
dN:
	am = Fn1834(m, L)
	a = m.M
	if am == 0 {
		dv = is
		cV = L
		dw = eg
		goto p
	}
	iw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < iw {
		goto aL
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ix
	if ix != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aL:
	aT = Fn1835(m, am)
	a = m.M
	if aT == 0 {
		q = 45
		r = am
		s = L
		t = 0
		goto d
	}
	dm = 45
	eh = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[36])))
	rK = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[17])))
	rL = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[37])))
	bi = Fn1836(m, aT, am, iy, iy, rK, rL)
	a = m.M
	if bi == 0 {
		c = dm
		d = aT
		e = am
		f = L
		g = 0
		goto a
	}
	if am == L {
		goto dO
	}
	rM = m.G1
	rN = m.Env.PyDict_SetItemString(m, bi, rM+88431, L)
	a = m.M
	if rN < 0 {
		c = dm
		d = aT
		e = am
		f = L
		g = bi
		goto a
	}
dO:
	iz = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < iz {
		goto aM
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = iA
	if iA != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aM:
	rO = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[36])))
	bW = Fn1837(m, aT, rP, am, bi)
	a = m.M
	if bW == 0 {
		c = dm
		d = aT
		e = am
		f = 0
		g = bi
		goto a
	}
	rQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bW)
	a = m.M
	iB = m.G1
	rR = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[1])))
	rS = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[36])))
	rT = m.Env.PyDict_SetItem(m, rR, rS, bW)
	a = m.M
	if rT < 0 {
		c = dm
		d = aT
		e = am
		f = bW
		g = bi
		goto a
	}
	iC = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < iC {
		goto aN
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = iD
	if iD != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
aN:
	iE = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < iE {
		goto aO
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = iF
	if iF != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aO:
	iG = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < iG {
		goto aP
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = iH
	if iH != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aP:
	iI = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < iI {
		goto aQ
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = iJ
	if iJ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aQ:
	rU = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[31])))
	cm = Fn1838(m, rV)
	a = m.M
	if cm == 0 {
		o = 1
		p = 48
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cm
	N = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if N == 0 {
		iK = 0
		q = 48
		r = cm
		s = iK
		t = iK
		goto d
	}
	iL = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < iL {
		goto aR
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = iM
	if iM != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
aR:
	iN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < iN {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = iN + 1
dP:
	dn = 48
	an = Fn1834(m, N)
	a = m.M
	if an == 0 {
		cd = dn
		bK = N
		goto j
	}
	iO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < iO {
		goto aS
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = iP
	if iP != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aS:
	aU = Fn1835(m, an)
	a = m.M
	if aU == 0 {
		aI = dn
		aJ = N
		aK = an
		goto e
	}
	ei = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[38])))
	rW = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[17])))
	rX = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[39])))
	bj = Fn1836(m, aU, an, iQ, iQ, rW, rX)
	a = m.M
	if bj == 0 {
		c = dn
		d = N
		e = aU
		f = 0
		g = an
		goto a
	}
	if an == N {
		goto dQ
	}
	rY = m.G1
	rZ = m.Env.PyDict_SetItemString(m, bj, rY+88431, N)
	a = m.M
	if rZ < 0 {
		c = dn
		d = N
		e = aU
		f = bj
		g = an
		goto a
	}
dQ:
	iR = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < iR {
		goto aT
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = iS
	if iS != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aT:
	r0 = m.G1
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[38])))
	bX = Fn1837(m, aU, r1, an, bj)
	a = m.M
	if bX == 0 {
		q = 48
		r = aU
		s = bj
		t = an
		goto d
	}
	r2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bX)
	a = m.M
	iT = m.G1
	r3 = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[1])))
	r4 = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[38])))
	r5 = m.Env.PyDict_SetItem(m, r3, r4, bX)
	a = m.M
	if !(0 <= r5) {
		c = 48
		d = bX
		e = aU
		f = bj
		g = an
		goto a
	}
	iU = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < iU {
		goto aU
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = iV
	if iV != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
aU:
	iW = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < iW {
		goto aV
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = iX
	if iX != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aV:
	iY = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < iY {
		goto aW
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = iZ
	if iZ != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aW:
	i0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < i0 {
		goto aX
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = i1
	if i1 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aX:
	r6 = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[31])))
	cn = Fn1838(m, r7)
	a = m.M
	if cn == 0 {
		o = 1
		p = 51
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cn
	O = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if O == 0 {
		bL = 51
		bM = cn
		goto k
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < i2 {
		goto aY
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = i3
	if i3 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
aY:
	i4 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < i4 {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = i4 + 1
dR:
	ej = 51
	ao = Fn1834(m, O)
	a = m.M
	if ao == 0 {
		eR = ej
		du = O
		goto v
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < i5 {
		goto aZ
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = i6
	if i6 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aZ:
	aV = Fn1835(m, ao)
	a = m.M
	if aV == 0 {
		q = ej
		r = O
		s = ao
		t = 0
		goto d
	}
	ek = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[40])))
	r8 = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[17])))
	r9 = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[41])))
	bk = Fn1836(m, aV, ao, i7, i7, r8, r9)
	a = m.M
	if bk == 0 {
		q = ej
		r = O
		s = ao
		t = aV
		goto d
	}
	if ao == O {
		goto dS
	}
	sa = m.G1
	sb = m.Env.PyDict_SetItemString(m, bk, sa+88431, O)
	a = m.M
	if !(0 <= sb) {
		c = 51
		d = bk
		e = O
		f = ao
		g = aV
		goto a
	}
dS:
	i8 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < i8 {
		goto a0
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = i9
	if i9 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a0:
	ja = 51
	sc = m.G1
	sd = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[40])))
	bY = Fn1837(m, aV, sd, ao, bk)
	a = m.M
	if bY == 0 {
		c = ja
		d = bk
		e = 0
		f = ao
		g = aV
		goto a
	}
	se = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bY)
	a = m.M
	jb = m.G1
	sf = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[1])))
	sg = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[40])))
	sh = m.Env.PyDict_SetItem(m, sf, sg, bY)
	a = m.M
	if sh < 0 {
		c = ja
		d = bk
		e = bY
		f = ao
		g = aV
		goto a
	}
	jc = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < jc {
		goto a1
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = jd
	if jd != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
a1:
	je = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < je {
		goto a2
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = jf
	if jf != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
a2:
	jg = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < jg {
		goto a3
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = jh
	if jh != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
a3:
	ji = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ji {
		goto a4
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = jj
	if jj != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
a4:
	si = m.G1
	sj = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[31])))
	co = Fn1838(m, sj)
	a = m.M
	if co == 0 {
		o = 1
		p = 54
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = co
	jk = 54
	A = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if A == 0 {
		aE = jk
		aF = co
		aG = 0
		goto f
	}
	jl = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < jl {
		goto a5
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = jm
	if jm != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
a5:
	jn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jn {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = jn + 1
dT:
	ap = Fn1834(m, A)
	a = m.M
	if ap == 0 {
		aE = jk
		aF = A
		aG = A
		goto f
	}
	jo = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jo {
		goto a6
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jp
	if jp != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
a6:
	cM = 54
	aW = Fn1835(m, ap)
	a = m.M
	if aW == 0 {
		aI = cM
		aJ = ap
		aK = A
		goto e
	}
	el = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[42])))
	sk = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[17])))
	sl = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[43])))
	bl = Fn1836(m, aW, ap, jq, jq, sk, sl)
	a = m.M
	if bl == 0 {
		c = cM
		d = ap
		e = 0
		f = aW
		g = A
		goto a
	}
	if ap == A {
		goto dU
	}
	sm = m.G1
	sn = m.Env.PyDict_SetItemString(m, bl, sm+88431, A)
	a = m.M
	if sn < 0 {
		c = cM
		d = ap
		e = bl
		f = aW
		g = A
		goto a
	}
dU:
	jr = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jr {
		goto a7
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = js
	if js != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
a7:
	so = m.G1
	sp = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[42])))
	bZ = Fn1837(m, aW, sp, ap, bl)
	a = m.M
	if bZ == 0 {
		c = cM
		d = ap
		e = bl
		f = aW
		g = 0
		goto a
	}
	sq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bZ)
	a = m.M
	jt = m.G1
	sr = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[1])))
	ss = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[42])))
	st = m.Env.PyDict_SetItem(m, sr, ss, bZ)
	a = m.M
	if st < 0 {
		c = cM
		d = ap
		e = bl
		f = aW
		g = bZ
		goto a
	}
	ju = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ju {
		goto a8
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = jv
	if jv != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
a8:
	jw = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < jw {
		goto a9
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = jx
	if jx != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
a9:
	jy = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < jy {
		goto ba
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = jz
	if jz != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ba:
	jA = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < jA {
		goto bb
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = jB
	if jB != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bb:
	su = m.G1
	sv = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[31])))
	cp = Fn1838(m, sv)
	a = m.M
	if cp == 0 {
		o = 1
		p = 57
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cp
	jC = 57
	em = 0
	P = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if P == em {
		aI = jC
		aJ = cp
		aK = em
		goto e
	}
	jD = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < jD {
		goto bc
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = jE
	if jE != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
bc:
	jF = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < jF {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = jF + 1
dV:
	aq = Fn1834(m, P)
	a = m.M
	if aq == 0 {
		dv = jC
		cV = P
		dw = em
		goto p
	}
	jG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < jG {
		goto bd
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = jH
	if jH != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bd:
	aX = Fn1835(m, aq)
	a = m.M
	if aX == 0 {
		q = 57
		r = aq
		s = P
		t = 0
		goto d
	}
	do = 57
	en = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[44])))
	sw = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[17])))
	sx = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[45])))
	bm = Fn1836(m, aX, aq, jI, jI, sw, sx)
	a = m.M
	if bm == 0 {
		c = do
		d = aX
		e = aq
		f = P
		g = 0
		goto a
	}
	if aq == P {
		goto dW
	}
	sy = m.G1
	sz = m.Env.PyDict_SetItemString(m, bm, sy+88431, P)
	a = m.M
	if sz < 0 {
		c = do
		d = aX
		e = aq
		f = P
		g = bm
		goto a
	}
dW:
	jJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < jJ {
		goto be
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = jK
	if jK != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
be:
	sA = m.G1
	sB = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[44])))
	b0 = Fn1837(m, aX, sB, aq, bm)
	a = m.M
	if b0 == 0 {
		c = do
		d = aX
		e = aq
		f = 0
		g = bm
		goto a
	}
	sC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b0)
	a = m.M
	jL = m.G1
	sD = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[1])))
	sE = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[44])))
	sF = m.Env.PyDict_SetItem(m, sD, sE, b0)
	a = m.M
	if sF < 0 {
		c = do
		d = aX
		e = aq
		f = b0
		g = bm
		goto a
	}
	jM = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < jM {
		goto bf
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = jN
	if jN != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
bf:
	jO = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < jO {
		goto bg
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = jP
	if jP != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bg:
	jQ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < jQ {
		goto bh
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = jR
	if jR != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bh:
	jS = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < jS {
		goto bi
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = jT
	if jT != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bi:
	sG = m.G1
	sH = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[31])))
	cq = Fn1838(m, sH)
	a = m.M
	if cq == 0 {
		o = 1
		p = 60
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cq
	Q = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if Q == 0 {
		jU = 0
		q = 60
		r = cq
		s = jU
		t = jU
		goto d
	}
	jV = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < jV {
		goto bj
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = jW
	if jW != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
bj:
	jX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < jX {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = jX + 1
dX:
	dp = 60
	ar = Fn1834(m, Q)
	a = m.M
	if ar == 0 {
		cd = dp
		bK = Q
		goto j
	}
	jY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < jY {
		goto bk
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = jZ
	if jZ != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bk:
	aY = Fn1835(m, ar)
	a = m.M
	if aY == 0 {
		aI = dp
		aJ = Q
		aK = ar
		goto e
	}
	eo = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[46])))
	sI = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[17])))
	sJ = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[47])))
	bn = Fn1836(m, aY, ar, j0, j0, sI, sJ)
	a = m.M
	if bn == 0 {
		c = dp
		d = Q
		e = aY
		f = 0
		g = ar
		goto a
	}
	if ar == Q {
		goto dY
	}
	sK = m.G1
	sL = m.Env.PyDict_SetItemString(m, bn, sK+88431, Q)
	a = m.M
	if sL < 0 {
		c = dp
		d = Q
		e = aY
		f = bn
		g = ar
		goto a
	}
dY:
	j1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < j1 {
		goto bl
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = j2
	if j2 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bl:
	sM = m.G1
	sN = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[46])))
	b1 = Fn1837(m, aY, sN, ar, bn)
	a = m.M
	if b1 == 0 {
		q = 60
		r = aY
		s = bn
		t = ar
		goto d
	}
	sO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b1)
	a = m.M
	j3 = m.G1
	sP = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[1])))
	sQ = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[46])))
	sR = m.Env.PyDict_SetItem(m, sP, sQ, b1)
	a = m.M
	if !(0 <= sR) {
		c = 60
		d = b1
		e = aY
		f = bn
		g = ar
		goto a
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < j4 {
		goto bm
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = j5
	if j5 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
bm:
	j6 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < j6 {
		goto bn
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = j7
	if j7 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bn:
	j8 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < j8 {
		goto bo
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = j9
	if j9 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bo:
	ka = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ka {
		goto bp
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = kb
	if kb != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bp:
	sS = m.G1
	sT = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[46])))
	cr = Fn1838(m, sT)
	a = m.M
	if cr == 0 {
		o = 1
		p = 63
		goto c
	}
	kc = m.G1
	sU = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[1])))
	sV = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[48])))
	sW = m.Env.PyDict_SetItem(m, sU, sV, cr)
	a = m.M
	if !(0 <= sW) {
		bL = 63
		bM = cr
		goto k
	}
	kd = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < kd {
		goto bq
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = ke
	if ke != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
bq:
	sX = m.G1
	sY = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[31])))
	cs = Fn1838(m, sY)
	a = m.M
	if cs == 0 {
		o = 1
		p = 65
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cs
	R = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if R == 0 {
		bL = 65
		bM = cs
		goto k
	}
	kf = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < kf {
		goto br
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = kg
	if kg != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
br:
	kh = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < kh {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = kh + 1
dZ:
	ep = 65
	as = Fn1834(m, R)
	a = m.M
	if as == 0 {
		eR = ep
		du = R
		goto v
	}
	ki = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ki {
		goto bs
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = kj
	if kj != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bs:
	aZ = Fn1835(m, as)
	a = m.M
	if aZ == 0 {
		q = ep
		r = R
		s = as
		t = 0
		goto d
	}
	eq = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[49])))
	sZ = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[17])))
	s0 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[50])))
	bo = Fn1836(m, aZ, as, kk, kk, sZ, s0)
	a = m.M
	if bo == 0 {
		q = ep
		r = R
		s = as
		t = aZ
		goto d
	}
	if as == R {
		goto d0
	}
	s1 = m.G1
	s2 = m.Env.PyDict_SetItemString(m, bo, s1+88431, R)
	a = m.M
	if !(0 <= s2) {
		c = 65
		d = bo
		e = R
		f = as
		g = aZ
		goto a
	}
d0:
	kl = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < kl {
		goto bt
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = km
	if km != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bt:
	kn = 65
	s3 = m.G1
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[49])))
	b2 = Fn1837(m, aZ, s4, as, bo)
	a = m.M
	if b2 == 0 {
		c = kn
		d = bo
		e = 0
		f = as
		g = aZ
		goto a
	}
	s5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b2)
	a = m.M
	ko = m.G1
	s6 = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[1])))
	s7 = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[49])))
	s8 = m.Env.PyDict_SetItem(m, s6, s7, b2)
	a = m.M
	if s8 < 0 {
		c = kn
		d = bo
		e = b2
		f = as
		g = aZ
		goto a
	}
	kp = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < kp {
		goto bu
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = kq
	if kq != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
bu:
	kr = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < kr {
		goto bv
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = ks
	if ks != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bv:
	kt = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < kt {
		goto bw
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ku
	if ku != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bw:
	kv = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < kv {
		goto bx
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = kw
	if kw != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bx:
	s9 = m.G1
	ta = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[31])))
	ct = Fn1838(m, ta)
	a = m.M
	if ct == 0 {
		o = 1
		p = 68
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ct
	kx = 68
	B = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if B == 0 {
		aE = kx
		aF = ct
		aG = 0
		goto f
	}
	ky = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < ky {
		goto by
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = kz
	if kz != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
by:
	kA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < kA {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = kA + 1
d1:
	at = Fn1834(m, B)
	a = m.M
	if at == 0 {
		aE = kx
		aF = B
		aG = B
		goto f
	}
	kB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < kB {
		goto bz
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = kC
	if kC != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bz:
	cN = 68
	a0 = Fn1835(m, at)
	a = m.M
	if a0 == 0 {
		aI = cN
		aJ = at
		aK = B
		goto e
	}
	er = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[51])))
	tb = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[17])))
	tc = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[52])))
	bp = Fn1836(m, a0, at, kD, kD, tb, tc)
	a = m.M
	if bp == 0 {
		c = cN
		d = at
		e = 0
		f = a0
		g = B
		goto a
	}
	if at == B {
		goto d2
	}
	td = m.G1
	te = m.Env.PyDict_SetItemString(m, bp, td+88431, B)
	a = m.M
	if te < 0 {
		c = cN
		d = at
		e = bp
		f = a0
		g = B
		goto a
	}
d2:
	kE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < kE {
		goto bA
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = kF
	if kF != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bA:
	tf = m.G1
	tg = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[51])))
	b3 = Fn1837(m, a0, tg, at, bp)
	a = m.M
	if b3 == 0 {
		c = cN
		d = at
		e = bp
		f = a0
		g = 0
		goto a
	}
	th = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b3)
	a = m.M
	kG = m.G1
	ti = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[1])))
	tj = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[51])))
	tk = m.Env.PyDict_SetItem(m, ti, tj, b3)
	a = m.M
	if tk < 0 {
		c = cN
		d = at
		e = bp
		f = a0
		g = b3
		goto a
	}
	kH = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < kH {
		goto bB
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = kI
	if kI != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
bB:
	kJ = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < kJ {
		goto bC
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = kK
	if kK != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bC:
	kL = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < kL {
		goto bD
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = kM
	if kM != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bD:
	kN = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < kN {
		goto bE
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = kO
	if kO != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bE:
	tl = m.G1
	tm = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[31])))
	cu = Fn1838(m, tm)
	a = m.M
	if cu == 0 {
		o = 1
		p = 71
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cu
	kP = 71
	es = 0
	S = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if S == es {
		aI = kP
		aJ = cu
		aK = es
		goto e
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < kQ {
		goto bF
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = kR
	if kR != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
bF:
	kS = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < kS {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = kS + 1
d3:
	au = Fn1834(m, S)
	a = m.M
	if au == 0 {
		dv = kP
		cV = S
		dw = es
		goto p
	}
	kT = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < kT {
		goto bG
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = kU
	if kU != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bG:
	a1 = Fn1835(m, au)
	a = m.M
	if a1 == 0 {
		q = 71
		r = au
		s = S
		t = 0
		goto d
	}
	dq = 71
	et = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[53])))
	tn = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[17])))
	to = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[54])))
	bq = Fn1836(m, a1, au, kV, kV, tn, to)
	a = m.M
	if bq == 0 {
		c = dq
		d = a1
		e = au
		f = S
		g = 0
		goto a
	}
	if au == S {
		goto d4
	}
	tp = m.G1
	tq = m.Env.PyDict_SetItemString(m, bq, tp+88431, S)
	a = m.M
	if tq < 0 {
		c = dq
		d = a1
		e = au
		f = S
		g = bq
		goto a
	}
d4:
	kW = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < kW {
		goto bH
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = kX
	if kX != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bH:
	tr = m.G1
	ts = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[53])))
	b4 = Fn1837(m, a1, ts, au, bq)
	a = m.M
	if b4 == 0 {
		c = dq
		d = a1
		e = au
		f = 0
		g = bq
		goto a
	}
	tt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b4)
	a = m.M
	kY = m.G1
	tu = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[1])))
	tv = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[53])))
	tw = m.Env.PyDict_SetItem(m, tu, tv, b4)
	a = m.M
	if tw < 0 {
		c = dq
		d = a1
		e = au
		f = b4
		g = bq
		goto a
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < kZ {
		goto bI
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = k0
	if k0 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
bI:
	k1 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < k1 {
		goto bJ
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = k2
	if k2 != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
bJ:
	k3 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < k3 {
		goto bK
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = k4
	if k4 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bK:
	k5 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < k5 {
		goto bL
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = k6
	if k6 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bL:
	tx = m.G1
	ty = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[31])))
	cv = Fn1838(m, ty)
	a = m.M
	if cv == 0 {
		o = 1
		p = 74
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cv
	T = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if T == 0 {
		k7 = 0
		q = 74
		r = cv
		s = k7
		t = k7
		goto d
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < k8 {
		goto bM
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = k9
	if k9 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
bM:
	la = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < la {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = la + 1
d5:
	dr = 74
	av = Fn1834(m, T)
	a = m.M
	if av == 0 {
		cd = dr
		bK = T
		goto j
	}
	lb = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < lb {
		goto bN
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = lc
	if lc != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bN:
	a2 = Fn1835(m, av)
	a = m.M
	if a2 == 0 {
		aI = dr
		aJ = T
		aK = av
		goto e
	}
	eu = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[55])))
	tz = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[17])))
	tA = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[56])))
	br = Fn1836(m, a2, av, ld, ld, tz, tA)
	a = m.M
	if br == 0 {
		c = dr
		d = T
		e = a2
		f = 0
		g = av
		goto a
	}
	if av == T {
		goto d6
	}
	tB = m.G1
	tC = m.Env.PyDict_SetItemString(m, br, tB+88431, T)
	a = m.M
	if tC < 0 {
		c = dr
		d = T
		e = a2
		f = br
		g = av
		goto a
	}
d6:
	le = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < le {
		goto bO
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = lf
	if lf != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bO:
	tD = m.G1
	tE = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[55])))
	b5 = Fn1837(m, a2, tE, av, br)
	a = m.M
	if b5 == 0 {
		q = 74
		r = a2
		s = br
		t = av
		goto d
	}
	tF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b5)
	a = m.M
	lg = m.G1
	tG = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[1])))
	tH = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[55])))
	tI = m.Env.PyDict_SetItem(m, tG, tH, b5)
	a = m.M
	if !(0 <= tI) {
		c = 74
		d = b5
		e = a2
		f = br
		g = av
		goto a
	}
	lh = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < lh {
		goto bP
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = li
	if li != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
bP:
	lj = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < lj {
		goto bQ
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = lk
	if lk != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bQ:
	ll = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ll {
		goto bR
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = lm
	if lm != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bR:
	ln = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ln {
		goto bS
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = lo
	if lo != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bS:
	tJ = m.G1
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[31])))
	cw = Fn1838(m, tK)
	a = m.M
	if cw == 0 {
		o = 1
		p = 77
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cw
	U = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if U == 0 {
		bL = 77
		bM = cw
		goto k
	}
	lp = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < lp {
		goto bT
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = lq
	if lq != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
bT:
	lr = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < lr {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = lr + 1
d7:
	ev = 77
	aw = Fn1834(m, U)
	a = m.M
	if aw == 0 {
		eR = ev
		du = U
		goto v
	}
	ls = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ls {
		goto bU
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = lt
	if lt != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bU:
	a3 = Fn1835(m, aw)
	a = m.M
	if a3 == 0 {
		q = ev
		r = U
		s = aw
		t = 0
		goto d
	}
	ew = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[57])))
	tL = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[17])))
	tM = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[58])))
	bs = Fn1836(m, a3, aw, lu, lu, tL, tM)
	a = m.M
	if bs == 0 {
		q = ev
		r = U
		s = aw
		t = a3
		goto d
	}
	if aw == U {
		goto d8
	}
	tN = m.G1
	tO = m.Env.PyDict_SetItemString(m, bs, tN+88431, U)
	a = m.M
	if !(0 <= tO) {
		c = 77
		d = bs
		e = U
		f = aw
		g = a3
		goto a
	}
d8:
	lv = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < lv {
		goto bV
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = lw
	if lw != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bV:
	lx = 77
	tP = m.G1
	tQ = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[57])))
	b6 = Fn1837(m, a3, tQ, aw, bs)
	a = m.M
	if b6 == 0 {
		c = lx
		d = bs
		e = 0
		f = aw
		g = a3
		goto a
	}
	tR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b6)
	a = m.M
	ly = m.G1
	tS = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[1])))
	tT = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[57])))
	tU = m.Env.PyDict_SetItem(m, tS, tT, b6)
	a = m.M
	if tU < 0 {
		c = lx
		d = bs
		e = b6
		f = aw
		g = a3
		goto a
	}
	lz = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < lz {
		goto bW
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = lA
	if lA != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
bW:
	lB = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < lB {
		goto bX
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = lC
	if lC != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bX:
	lD = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < lD {
		goto bY
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = lE
	if lE != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bY:
	lF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < lF {
		goto bZ
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = lG
	if lG != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bZ:
	tV = m.G1
	tW = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[31])))
	cx = Fn1838(m, tW)
	a = m.M
	if cx == 0 {
		o = 1
		p = 80
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cx
	lH = 80
	C = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if C == 0 {
		aE = lH
		aF = cx
		aG = 0
		goto f
	}
	lI = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < lI {
		goto b0
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = lJ
	if lJ != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
b0:
	lK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < lK {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = lK + 1
d9:
	ax = Fn1834(m, C)
	a = m.M
	if ax == 0 {
		aE = lH
		aF = C
		aG = C
		goto f
	}
	lL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < lL {
		goto b1
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = lM
	if lM != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
b1:
	cO = 80
	a4 = Fn1835(m, ax)
	a = m.M
	if a4 == 0 {
		aI = cO
		aJ = ax
		aK = C
		goto e
	}
	ex = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[59])))
	tX = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[17])))
	tY = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[60])))
	bt = Fn1836(m, a4, ax, lN, lN, tX, tY)
	a = m.M
	if bt == 0 {
		c = cO
		d = ax
		e = 0
		f = a4
		g = C
		goto a
	}
	if ax == C {
		goto ea
	}
	tZ = m.G1
	t0 = m.Env.PyDict_SetItemString(m, bt, tZ+88431, C)
	a = m.M
	if t0 < 0 {
		c = cO
		d = ax
		e = bt
		f = a4
		g = C
		goto a
	}
ea:
	lO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < lO {
		goto b2
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = lP
	if lP != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
b2:
	t1 = m.G1
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[59])))
	b7 = Fn1837(m, a4, t2, ax, bt)
	a = m.M
	if b7 == 0 {
		c = cO
		d = ax
		e = bt
		f = a4
		g = 0
		goto a
	}
	t3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b7)
	a = m.M
	lQ = m.G1
	t4 = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[1])))
	t5 = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[59])))
	t6 = m.Env.PyDict_SetItem(m, t4, t5, b7)
	a = m.M
	if t6 < 0 {
		c = cO
		d = ax
		e = bt
		f = a4
		g = b7
		goto a
	}
	lR = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < lR {
		goto b3
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = lS
	if lS != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
b3:
	lT = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < lT {
		goto b4
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = lU
	if lU != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
b4:
	lV = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < lV {
		goto b5
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = lW
	if lW != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
b5:
	lX = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < lX {
		goto b6
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = lY
	if lY != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
b6:
	t7 = m.G1
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[31])))
	cy = Fn1838(m, t8)
	a = m.M
	if cy == 0 {
		o = 1
		p = 85
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cy
	lZ = 85
	ey = 0
	V = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if V == ey {
		aI = lZ
		aJ = cy
		aK = ey
		goto e
	}
	l1 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < l1 {
		goto b7
	}
	l2 = l1 + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = l2
	if l2 != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
b7:
	l3 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < l3 {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = l3 + 1
eb:
	W = Fn1834(m, V)
	a = m.M
	if W == 0 {
		dv = lZ
		cV = V
		dw = ey
		goto p
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < l4 {
		goto b8
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = l5
	if l5 != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
b8:
	ay = Fn1835(m, W)
	a = m.M
	if ay == 0 {
		q = 85
		r = W
		s = V
		t = 0
		goto d
	}
	ds = 85
	ez = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[61])))
	t9 = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[17])))
	ua = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[62])))
	ab = Fn1836(m, ay, W, l6, l6, t9, ua)
	a = m.M
	if ab == 0 {
		c = ds
		d = ay
		e = W
		f = V
		g = 0
		goto a
	}
	if W == V {
		goto ec
	}
	ub = m.G1
	uc = m.Env.PyDict_SetItemString(m, ab, ub+88431, V)
	a = m.M
	if uc < 0 {
		c = ds
		d = ay
		e = W
		f = V
		g = ab
		goto a
	}
ec:
	l7 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < l7 {
		goto b9
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = l8
	if l8 != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
b9:
	bu = m.Env.PyList_New(m, int32(0))
	a = m.M
	if bu == 0 {
		c = ds
		d = ay
		e = W
		f = 0
		g = ab
		goto a
	}
	cP = m.G1
	ud = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[63])))
	ue = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[17])))
	uf = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[1])))
	ug = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[64])))
	bv = Fn1839(m, cP+728096, ud, ue, uf, ug)
	a = m.M
	if bv == 0 {
		c = 88
		d = ay
		e = W
		f = bu
		g = ab
		goto a
	}
	uh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bv)
	a = m.M
	ui = m.Env.PyList_Append(m, bu, bv)
	a = m.M
	uj = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	uk = m.G9
	ul = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[35])))
	if uj != uk {
		goto ed
	}
	um = m.Env.PyDict_SetItem(m, ab, l9, bv)
	a = m.M
	ma = um
ee:
	if 0 <= ma {
		goto ef
	}
	h = bv
	i = 88
	j = ay
	k = W
	l = bu
	n = ab
	goto b
ed:
	un = m.Env.PyObject_SetItem(m, ab, l9, bv)
	a = m.M
	ma = un
	goto ee
ef:
	mb = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < mb {
		goto ca
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = mc
	if mc != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
ca:
	uo = m.G1
	up = *(*int32)(unsafe.Add(a, uint32(uo)+uint32(_consts[61])))
	bD = Fn1837(m, ay, up, W, ab)
	a = m.M
	if bD == 0 {
		c = ds
		d = ay
		e = W
		f = bu
		g = ab
		goto a
	}
	uq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bD)
	a = m.M
	Fn1840(m, bu, bD)
	a = m.M
	md = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < md {
		goto cb
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = me
	if me != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
cb:
	mf = 0
	mg = m.G1
	ur = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[1])))
	us = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[61])))
	ut = m.Env.PyDict_SetItem(m, ur, us, bD)
	a = m.M
	if !(mf <= ut) {
		h = bD
		i = 85
		j = ay
		k = W
		l = mf
		n = ab
		goto b
	}
	mh = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < mh {
		goto cc
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = mi
	if mi != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
cc:
	mj = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < mj {
		goto cd
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = mk
	if mk != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
cd:
	ml = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ml {
		goto ce
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = mm
	if mm != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ce:
	mn = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < mn {
		goto cf
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = mo
	if mo != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
cf:
	uu = m.G1
	uv = *(*int32)(unsafe.Add(a, uint32(uu)+uint32(_consts[61])))
	cz = Fn1838(m, uv)
	a = m.M
	if cz == 0 {
		o = 1
		p = 91
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cz
	X = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if X == 0 {
		mp = 0
		q = 91
		r = cz
		s = mp
		t = mp
		goto d
	}
	mq = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < mq {
		goto cg
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = mr
	if mr != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
cg:
	ms = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ms {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ms + 1
eg:
	eA = 91
	az = Fn1834(m, X)
	a = m.M
	if az == 0 {
		cd = eA
		bK = X
		goto j
	}
	mt = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < mt {
		goto ch
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = mu
	if mu != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ch:
	mv = 0
	a5 = Fn1835(m, az)
	a = m.M
	if a5 == 0 {
		c = eA
		d = X
		e = 0
		f = mv
		g = az
		goto a
	}
	eB = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[65])))
	uw = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[17])))
	ux = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[66])))
	bw = Fn1836(m, a5, az, mw, mw, uw, ux)
	a = m.M
	if bw == 0 {
		c = eA
		d = X
		e = a5
		f = mv
		g = az
		goto a
	}
	if az == X {
		goto eh
	}
	mx = 0
	uy = m.G1
	uz = m.Env.PyDict_SetItemString(m, bw, uy+88431, X)
	a = m.M
	if !(mx <= uz) {
		h = bw
		i = 91
		j = X
		k = a5
		l = mx
		n = az
		goto b
	}
eh:
	my = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < my {
		goto ci
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = mz
	if mz != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ci:
	mA = 91
	uA = m.G1
	uB = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[65])))
	b8 = Fn1837(m, a5, uB, az, bw)
	a = m.M
	if b8 == 0 {
		bG = bw
		bH = mA
		bI = a5
		bJ = az
		goto i
	}
	uC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b8)
	a = m.M
	mB = 0
	mC = m.G1
	uD = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[1])))
	uE = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[65])))
	uF = m.Env.PyDict_SetItem(m, uD, uE, b8)
	a = m.M
	if uF < mB {
		h = bw
		i = mA
		j = b8
		k = a5
		l = mB
		n = az
		goto b
	}
	mD = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < mD {
		goto cj
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = mE
	if mE != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
cj:
	mF = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < mF {
		goto ck
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = mG
	if mG != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
ck:
	mH = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < mH {
		goto cl
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = mI
	if mI != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
cl:
	mJ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < mJ {
		goto cm
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = mK
	if mK != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
cm:
	uG = m.G1
	uH = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[61])))
	cA = Fn1838(m, uH)
	a = m.M
	if cA == 0 {
		o = 1
		p = 94
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cA
	D = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if D == 0 {
		bL = 94
		bM = cA
		goto k
	}
	mL = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < mL {
		goto cn
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = mM
	if mM != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
cn:
	mN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < mN {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = mN + 1
ei:
	aA = Fn1834(m, D)
	a = m.M
	if aA == 0 {
		q = 94
		r = D
		s = 0
		t = D
		goto d
	}
	mO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < mO {
		goto co
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = mP
	if mP != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
co:
	cQ = 94
	eC = 0
	a6 = Fn1835(m, aA)
	a = m.M
	if a6 == eC {
		cW = aA
		cX = cQ
		cY = D
		cZ = eC
		goto l
	}
	eD = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[67])))
	uI = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[17])))
	uJ = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[68])))
	bx = Fn1836(m, a6, aA, mQ, mQ, uI, uJ)
	a = m.M
	if bx == 0 {
		h = aA
		i = cQ
		j = 0
		k = D
		l = eC
		n = a6
		goto b
	}
	if aA == D {
		goto ej
	}
	mR = 0
	uK = m.G1
	uL = m.Env.PyDict_SetItemString(m, bx, uK+88431, D)
	a = m.M
	if uL < mR {
		h = aA
		i = cQ
		j = bx
		k = D
		l = mR
		n = a6
		goto b
	}
ej:
	mS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < mS {
		goto cp
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = mT
	if mT != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
cp:
	uM = m.G1
	uN = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[67])))
	b9 = Fn1837(m, a6, uN, aA, bx)
	a = m.M
	if b9 == 0 {
		eN = aA
		eO = cQ
		eP = bx
		eQ = a6
		goto w
	}
	uO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b9)
	a = m.M
	mU = 0
	mV = m.G1
	uP = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[1])))
	uQ = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[67])))
	uR = m.Env.PyDict_SetItem(m, uP, uQ, b9)
	a = m.M
	if uR < mU {
		h = aA
		i = cQ
		j = bx
		k = b9
		l = mU
		n = a6
		goto b
	}
	mW = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < mW {
		goto cq
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = mX
	if mX != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
cq:
	mY = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < mY {
		goto cr
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = mZ
	if mZ != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
cr:
	m0 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < m0 {
		goto cs
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = m1
	if m1 != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
cs:
	m2 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < m2 {
		goto ct
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = m3
	if m3 != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ct:
	uS = m.G1
	uT = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[61])))
	cB = Fn1838(m, uT)
	a = m.M
	if cB == 0 {
		o = 1
		p = 97
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cB
	m4 = 97
	eE = 0
	E = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if E == eE {
		oF = cB
		oG = m4
		oH = eE
		goto F
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < m5 {
		goto cu
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = m6
	if m6 != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
cu:
	m7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < m7 {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = m7 + 1
ek:
	v = Fn1834(m, E)
	a = m.M
	if v == 0 {
		bG = E
		bH = m4
		bI = eE
		bJ = E
		goto i
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < m8 {
		goto cv
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = m9
	if m9 != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
cv:
	ac = Fn1835(m, v)
	a = m.M
	if ac == 0 {
		aI = 97
		aJ = v
		aK = E
		goto e
	}
	cR = 97
	eF = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[69])))
	uU = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[17])))
	uV = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[70])))
	u = Fn1836(m, ac, v, na, na, uU, uV)
	a = m.M
	if u == 0 {
		eN = ac
		eO = cR
		eP = v
		eQ = E
		goto w
	}
	if v == E {
		goto el
	}
	nb = 0
	uW = m.G1
	uX = m.Env.PyDict_SetItemString(m, u, uW+88431, E)
	a = m.M
	if uX < nb {
		h = ac
		i = cR
		j = v
		k = u
		l = nb
		n = E
		goto b
	}
el:
	nc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < nc {
		goto cw
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = nd
	if nd != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
cw:
	eG = 0
	aH = m.Env.PyList_New(m, eG)
	a = m.M
	if aH == 0 {
		h = ac
		i = cR
		j = v
		k = u
		l = eG
		n = 0
		goto b
	}
	cS = m.G1
	uY = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[71])))
	uZ = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[17])))
	u0 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[1])))
	u1 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[72])))
	by = Fn1839(m, cS+728112, uY, uZ, u0, u1)
	a = m.M
	if by == 0 {
		h = ac
		i = 100
		j = v
		k = u
		l = eG
		n = aH
		goto b
	}
	u2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, by)
	a = m.M
	u3 = m.Env.PyList_Append(m, aH, by)
	a = m.M
	u4 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	u5 = m.G9
	u6 = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[35])))
	if u4 != u5 {
		goto em
	}
	u7 = m.Env.PyDict_SetItem(m, u, ne, by)
	a = m.M
	nf = u7
en:
	if 0 <= nf {
		goto eo
	}
	h = ac
	i = 100
	j = v
	k = u
	l = by
	n = aH
	goto b
em:
	u8 = m.Env.PyObject_SetItem(m, u, ne, by)
	a = m.M
	nf = u8
	goto en
eo:
	ng = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ng {
		goto cx
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = nh
	if nh != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
cx:
	cT = m.G1
	u9 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[73])))
	va = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[17])))
	vb = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[1])))
	vc = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[74])))
	bE = Fn1839(m, cT+728128, u9, va, vb, vc)
	a = m.M
	if bE == 0 {
		h = ac
		i = 104
		j = v
		k = u
		l = 0
		n = aH
		goto b
	}
	vd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bE)
	a = m.M
	ve = *(*int32)(unsafe.Add(a, uint32(u)+4))
	vf = m.G9
	vg = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[75])))
	if ve != vf {
		goto ep
	}
	vh = m.Env.PyDict_SetItem(m, u, ni, bE)
	a = m.M
	nj = vh
eq:
	if 0 <= nj {
		goto er
	}
	h = ac
	i = 104
	j = v
	k = u
	l = bE
	n = aH
	goto b
ep:
	vi = m.Env.PyObject_SetItem(m, u, ni, bE)
	a = m.M
	nj = vi
	goto eq
er:
	nk = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < nk {
		goto cy
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = nl
	if nl != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
cy:
	vj = m.G1
	vk = *(*int32)(unsafe.Add(a, uint32(vj)+uint32(_consts[69])))
	bF = Fn1837(m, ac, vk, v, u)
	a = m.M
	if bF == 0 {
		h = ac
		i = cR
		j = v
		k = u
		l = 0
		n = aH
		goto b
	}
	vl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bF)
	a = m.M
	Fn1840(m, aH, bF)
	a = m.M
	nm = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < nm {
		goto cz
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = nn
	if nn != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
cz:
	no = 0
	np = m.G1
	vm = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[1])))
	vn = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[69])))
	vo = m.Env.PyDict_SetItem(m, vm, vn, bF)
	a = m.M
	if vo < no {
		h = ac
		i = cR
		j = v
		k = u
		l = bF
		n = no
		goto b
	}
	nq = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < nq {
		goto cA
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = nr
	if nr != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
cA:
	ns = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ns {
		goto cB
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = nt
	if nt != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
cB:
	nu = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < nu {
		goto cC
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = nv
	if nv != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
cC:
	nw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < nw {
		goto cD
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = nx
	if nx != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
cD:
	vp = m.G1
	vq = *(*int32)(unsafe.Add(a, uint32(vp)+uint32(_consts[61])))
	cC = Fn1838(m, vq)
	a = m.M
	if cC == 0 {
		o = 1
		p = 108
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cC
	Y = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if Y == 0 {
		oD = 108
		oE = cC
		goto G
	}
	ny = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < ny {
		goto cE
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = nz
	if nz != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
cE:
	nA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < nA {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = nA + 1
es:
	dt = 108
	aB = Fn1834(m, Y)
	a = m.M
	if aB == 0 {
		dB = Y
		eT = dt
		goto r
	}
	nB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < nB {
		goto cF
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = nC
	if nC != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
cF:
	eH = 0
	a7 = Fn1835(m, aB)
	a = m.M
	if a7 == eH {
		bG = Y
		bH = dt
		bI = aB
		bJ = eH
		goto i
	}
	eI = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[76])))
	vr = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[17])))
	vs = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[77])))
	bz = Fn1836(m, a7, aB, nD, nD, vr, vs)
	a = m.M
	if bz == 0 {
		h = Y
		i = dt
		j = a7
		k = aB
		l = 0
		n = eH
		goto b
	}
	if aB == Y {
		goto et
	}
	nE = 0
	vt = m.G1
	vu = m.Env.PyDict_SetItemString(m, bz, vt+88431, Y)
	a = m.M
	if vu < nE {
		h = Y
		i = dt
		j = a7
		k = aB
		l = bz
		n = nE
		goto b
	}
et:
	nF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < nF {
		goto cG
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = nG
	if nG != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
cG:
	vv = m.G1
	vw = *(*int32)(unsafe.Add(a, uint32(vv)+uint32(_consts[76])))
	ca = Fn1837(m, a7, vw, aB, bz)
	a = m.M
	if ca == 0 {
		c = 108
		d = a7
		e = aB
		f = bz
		g = 0
		goto a
	}
	vx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ca)
	a = m.M
	nH = 0
	nI = m.G1
	vy = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[1])))
	vz = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[76])))
	vA = m.Env.PyDict_SetItem(m, vy, vz, ca)
	a = m.M
	if !(nH <= vA) {
		h = ca
		i = 108
		j = a7
		k = aB
		l = bz
		n = nH
		goto b
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < nJ {
		goto cH
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = nK
	if nK != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
cH:
	nL = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < nL {
		goto cI
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = nM
	if nM != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
cI:
	nN = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < nN {
		goto cJ
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = nO
	if nO != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
cJ:
	nP = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < nP {
		goto cK
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = nQ
	if nQ != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
cK:
	vB = m.G1
	vC = *(*int32)(unsafe.Add(a, uint32(vB)+uint32(_consts[61])))
	cD = Fn1838(m, vC)
	a = m.M
	if cD == 0 {
		o = 1
		p = 111
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cD
	Z = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if Z == 0 {
		nR = 0
		q = 111
		r = cD
		s = nR
		t = nR
		goto d
	}
	nS = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < nS {
		goto cL
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = nT
	if nT != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
cL:
	nU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < nU {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = nU + 1
eu:
	eJ = 111
	aC = Fn1834(m, Z)
	a = m.M
	if aC == 0 {
		cd = eJ
		bK = Z
		goto j
	}
	nV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < nV {
		goto cM
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = nW
	if nW != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
cM:
	nX = 0
	a8 = Fn1835(m, aC)
	a = m.M
	if a8 == 0 {
		c = eJ
		d = Z
		e = 0
		f = aC
		g = nX
		goto a
	}
	eK = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[78])))
	vD = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[17])))
	vE = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[79])))
	bA = Fn1836(m, a8, aC, nY, nY, vD, vE)
	a = m.M
	if bA == 0 {
		c = eJ
		d = Z
		e = a8
		f = aC
		g = nX
		goto a
	}
	if aC == Z {
		goto ev
	}
	nZ = 0
	vF = m.G1
	vG = m.Env.PyDict_SetItemString(m, bA, vF+88431, Z)
	a = m.M
	if !(nZ <= vG) {
		h = bA
		i = 111
		j = Z
		k = a8
		l = aC
		n = nZ
		goto b
	}
ev:
	n0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < n0 {
		goto cN
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = n1
	if n1 != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
cN:
	n2 = 111
	vH = m.G1
	vI = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[78])))
	cb = Fn1837(m, a8, vI, aC, bA)
	a = m.M
	if cb == 0 {
		cW = bA
		cX = n2
		cY = a8
		cZ = aC
		goto l
	}
	vJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cb)
	a = m.M
	n3 = 0
	n4 = m.G1
	vK = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[1])))
	vL = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[78])))
	vM = m.Env.PyDict_SetItem(m, vK, vL, cb)
	a = m.M
	if vM < n3 {
		h = bA
		i = n2
		j = cb
		k = a8
		l = aC
		n = n3
		goto b
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < n5 {
		goto cO
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = n6
	if n6 != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
cO:
	n7 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < n7 {
		goto cP
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = n8
	if n8 != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
cP:
	n9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < n9 {
		goto cQ
	}
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = oa
	if oa != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
cQ:
	ob = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ob {
		goto cR
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = oc
	if oc != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
cR:
	vN = m.G1
	vO = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[61])))
	cE = Fn1838(m, vO)
	a = m.M
	if cE == 0 {
		o = 1
		p = 116
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cE
	F = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if F == 0 {
		aE = 116
		aF = cE
		aG = 0
		goto f
	}
	od = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < od {
		goto cS
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = oe
	if oe != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
cS:
	of = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < of {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = of + 1
ew:
	aD = Fn1834(m, F)
	a = m.M
	if aD == 0 {
		q = 116
		r = F
		s = F
		t = 0
		goto d
	}
	og = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < og {
		goto cT
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = oh
	if oh != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
cT:
	cU = 116
	eL = 0
	a9 = Fn1835(m, aD)
	a = m.M
	if a9 == eL {
		bG = aD
		bH = cU
		bI = F
		bJ = eL
		goto i
	}
	eM = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[80])))
	vP = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[17])))
	vQ = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[81])))
	bB = Fn1836(m, a9, aD, oi, oi, vP, vQ)
	a = m.M
	if bB == 0 {
		h = aD
		i = cU
		j = 0
		k = F
		l = a9
		n = eL
		goto b
	}
	if aD == F {
		goto ex
	}
	oj = 0
	vR = m.G1
	vS = m.Env.PyDict_SetItemString(m, bB, vR+88431, F)
	a = m.M
	if vS < oj {
		h = aD
		i = cU
		j = bB
		k = F
		l = a9
		n = oj
		goto b
	}
ex:
	ok = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ok {
		goto cU
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ol
	if ol != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
cU:
	vT = m.G1
	vU = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[80])))
	cc = Fn1837(m, a9, vU, aD, bB)
	a = m.M
	if cc == 0 {
		dx = aD
		dy = cU
		dz = bB
		dA = a9
		goto o
	}
	vV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cc)
	a = m.M
	om = 0
	on = m.G1
	vW = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[1])))
	vX = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[80])))
	vY = m.Env.PyDict_SetItem(m, vW, vX, cc)
	a = m.M
	if vY < om {
		h = aD
		i = cU
		j = bB
		k = cc
		l = a9
		n = om
		goto b
	}
	oo = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < oo {
		goto cV
	}
	op = oo + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = op
	if op != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
cV:
	oq = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < oq {
		goto cW
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = or
	if or != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
cW:
	os = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < os {
		goto cX
	}
	ot = os + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ot
	if ot != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
cX:
	ou = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ou {
		goto cY
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ov
	if ov != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
cY:
	cF = m.Env.PyDict_New(m)
	a = m.M
	if cF == 0 {
		goto h
	}
	ow = 0
	ox = m.G1
	vZ = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[1])))
	v0 = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[82])))
	v1 = m.Env.PyDict_SetItem(m, vZ, v0, cF)
	a = m.M
	if !(ow <= v1) {
		dC = cF
		dD = 1
		dE = ow
		dF = 0
		goto n
	}
	oy = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < oy {
		goto g
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = oz
	if oz != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
	goto g
c3:
	v9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if v9 != 0 {
		goto g
	}
	wa = m.G1
	wb = m.G3
	wc = *(*int32)(unsafe.Add(a, uint32(wb)))
	m.Env.PyErr_SetString(m, wc, wa+18772)
	a = m.M
	goto g
c5:
	o7 = 0
	goto c6
}
func Fn2162(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, sX, b, sY, sZ, s0, i3, w, s1, i4, s2, i5, s3, s4, ab, fP int32
	var ej, i6, s5, s6, i7, ek, s7, i8, t, i9, s8, el, em, en, eo, ja int32
	var jb, cM, ep, A, fQ, S, T, bH, s9, ta, jc, tb, fR, jd, fS, je int32
	var fT, jf, eq, fU, jg, tc, td, te, jh, ji, jj, jk, jl, jm, an, jn int32
	var jo, tf, tg, jp, jq, cN, jr, th, js, fV, jt, ju, cO, ti, tj, tk int32
	var tl, fW, jv, jw, tm, tn, to, cP, jx, fX, jy, jz, fY, jA, cQ, cR int32
	var fZ, jB, jC, f0, jD, jE, f1, jF, tp, f2, b9, tq, cS, jG, f3, jH int32
	var jI, f4, tr, jJ, jK, ts, tt, tu, tv, tw, tx, f5, jL, jM, jN, jO int32
	var jP, jQ, jR, jS, jT, bI, x, cT, jU, jV, jW, jX, jY, jZ, j0, ty int32
	var f6, tz, cU, j1, j2, tA, tB, tC, j3, f7, bJ, tD, j4, tE, j5, tF int32
	var tG, f8, ca, f9, j6, j7, tH, tI, j8, ga, cV, gb, tJ, tK, gc, cW int32
	var j9, ka, gd, ge, gf, kb, kc, aS, er, es, tL, tM, kd, ke, kf, kg int32
	var gg, kh, ki, cb, tN, tO, tP, kj, kk, ao, tQ, tR, kl, tS, gh, tT int32
	var tU, km, kn, ko, tV, gi, tW, cX, kp, kq, tX, tY, tZ, gj, gk, bK int32
	var t0, kr, t1, ks, t2, t3, gl, kt, ku, kv, gm, t4, t5, gn, cY, kw int32
	var kx, gp, gq, gr, ky, kz, aT, et, eu, t6, ac, kA, kB, gs, kC, kD int32
	var gt, kE, t7, t8, t9, ua, kF, kG, kH, kI, kJ, kK, cZ, kL, ub, kM int32
	var uc, ud, gu, ue, uf, kN, c, kO, kP, ug, uh, gv, kQ, kR, ui, aU int32
	var kS, gw, kT, uj, uk, kU, kV, ev, ul, kW, kX, gx, B, gy, kY, kZ int32
	var k0, bL, n, h, k, C, D, l, bM, um, un, k1, uo, gz, k2, gA int32
	var k3, k4, gB, ew, gC, k5, up, uq, ur, k6, k7, k8, e, us, gD, k9 int32
	var ut, uu, gE, la, uv, ex, uw, lb, ey, c0, gF, c1, gG, gH, gI, lc int32
	var gJ, ld, gK, d, gL, ux, aV, le, lf, lg, lh, li, lj, lk, uy, uz int32
	var c2, gM, ll, lm, ln, uA, uB, uC, uD, uE, uF, uG, uH, lo, lp, uI int32
	var cc, aW, lq, lr, gN, gO, U, uJ, uK, ls, c3, aX, uL, uM, uN, uO int32
	var lt, lu, uP, ez, lv, lw, lx, ly, uQ, uR, lz, gP, uS, lA, lB, uT int32
	var uU, uV, uW, uX, uY, uZ, u0, lC, lD, u1, ad, lE, lF, lG, lH, u2 int32
	var u3, u4, u5, aY, gQ, lI, lJ, eA, lK, lL, lM, u6, cd, u7, u8, u9 int32
	var lN, lO, va, eB, lP, lQ, lR, lS, vb, vc, lT, gR, vd, lU, lV, ve int32
	var vf, vg, vh, vi, vj, vk, vl, lW, lX, vm, E, gS, lY, lZ, l1, l2 int32
	var vn, vo, vp, vq, aZ, l3, l4, gT, V, l5, l6, l7, l8, vr, vs, l9 int32
	var ma, gU, mb, mc, md, vt, a0, c4, vu, vv, vw, vx, me, mf, vy, eC int32
	var mg, mh, mi, mj, vz, vA, mk, gV, vB, ml, mm, vC, vD, vE, vF, vG int32
	var vH, vI, vJ, mn, mo, vK, W, mp, mq, eD, mr, vL, vM, gW, ms, mt int32
	var mu, gX, vN, F, G, eE, eF, mv, mw, mx, my, mz, gY, eG, ce, gZ int32
	var vO, vP, bN, mA, mB, mC, g0, vQ, cf, H, mD, mE, mF, i, g1, mG int32
	var mH, vR, g2, c5, bO, bP, bQ, p, mI, g3, bR, vS, I, mJ, mK, vT int32
	var vU, mL, mM, g4, mN, vV, g5, g6, mO, vW, mP, g7, mQ, mR, c6, vX int32
	var vY, vZ, v0, g8, mS, mT, mU, v1, v2, v3, g9, mV, ha, mW, hb, mX int32
	var hc, mY, hd, he, mZ, m0, eH, J, hf, m1, m2, m3, v4, eI, m4, v5 int32
	var m5, v6, v7, c7, m6, v8, v9, m7, m8, m9, q, u, na, nb, nc, f int32
	var nd, ne, nf, ng, nh, wa, hg, ni, nj, wb, nk, wc, hh, nl, wd, hi int32
	var we, wf, hj, nm, nn, wg, no, wh, wi, wj, c8, hk, np, nq, wk, nr int32
	var wl, wm, wn, wo, wp, ns, wq, nt, wr, c9, nu, nv, ws, nw, nx, wt int32
	var wu, a1, hl, hm, wv, ny, ww, nz, wx, wy, hn, nA, nB, eJ, nC, wz int32
	var wA, wB, ho, nD, nE, hp, cg, hq, hr, nF, wC, hs, nG, wD, ht, wE int32
	var hu, nH, nI, wF, nJ, wG, wH, wI, da, hv, nK, nL, wJ, nM, wK, wL int32
	var wM, wN, wO, nN, wP, nO, wQ, db, nP, nQ, wR, nR, nS, hw, nT, eK int32
	var wS, wT, nU, wU, wV, ch, nV, wW, wX, wY, eL, wZ, nW, w0, hx, hy int32
	var nX, nY, hz, w1, w2, hA, nZ, hB, n0, n1, w3, n2, n3, eM, ci, w4 int32
	var w5, a2, w6, w7, n4, w8, n5, w9, xa, ap, n6, n7, n8, xb, n9, xc int32
	var xd, oa, xe, xf, ob, oc, eN, bS, hC, hD, od, oe, xg, hE, of, xh int32
	var hF, xi, hG, og, oh, hH, xj, xk, xl, hI, xm, xn, hJ, hK, eO, xo int32
	var xp, xq, hL, oi, oj, ok, ol, hM, hN, om, on, a3, a4, hO, hP, xr int32
	var bT, xs, dc, hQ, oo, eP, op, oq, xt, xu, a5, xv, or, xw, os, xx int32
	var xy, cj, ot, ou, xz, xA, ov, ow, xB, xC, dd, hR, de, xD, a6, xE int32
	var xF, hS, hT, ox, oy, oz, oA, oB, oC, hU, df, xG, xH, dg, oD, oE int32
	var dh, oF, oG, oH, ae, af, ag, xI, xJ, xK, hV, oI, oJ, hW, oK, oL int32
	var hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, eQ, eR, h7, eS, oM, xL int32
	var xM, eT, a7, a8, eU, h8, a9, oN, h9, L, eV, xN, eW, xO, xP, ia int32
	var oO, oP, xQ, oQ, oR, oS, v, eX, eY, oT, r, ib, xR, X, oU, oV int32
	var xS, xT, oW, oX, ic, oY, xU, oZ, id, o0, o1, di, xV, xW, xX, xY int32
	var ie, o2, o3, o4, xZ, x0, x1, ig, o5, ih, o6, ii, o7, o8, eZ, N int32
	var ij, o9, pa, ik, x2, il, im, pb, pc, pd, pe, in, x3, x4, x5, pf int32
	var pg, bU, ph, s, x6, x7, e0, x8, x9, ya, yb, pi, pj, pk, o, yc int32
	var pl, yd, pm, ye, pn, yf, po, pp, pq, e1, pr, io, ps, pt, yg, ip int32
	var pu, yh, iq, yi, ir, pv, pw, px, py, pz, pA, pB, pC, yj, yk, yl int32
	var is, it, ym, iu, iv, yn, iw, pD, pE, ix, pF, yo, iy, pG, pH, yp int32
	var pI, pJ, yq, iz, pK, pL, pM, pN, yr, ys, yt, bV, bW, bX, bY, bZ int32
	var ba, bb, pO, yu, yv, b0, e2, e3, b1, iA, pP, bc, pQ, pR, yw, pS int32
	var pT, pU, pV, ck, cl, iB, iC, pW, pX, pY, yx, yy, yz, yA, yB, cm int32
	var cn, dj, dk, dl, dm, dn, do, pZ, p0, ah, ai, e4, e5, e6, bd, p1 int32
	var be, p2, p3, p4, p5, yC, iD, yD, dp, p6, p7, yE, yF, yG, p8, iE int32
	var b2, yH, p9, yI, qa, yJ, yK, iF, qb, qc, qd, qe, iG, yL, yM, iH int32
	var dq, qf, qg, iI, iJ, iK, qh, qi, bf, e7, e8, yN, yO, qj, qk, iL int32
	var ql, qm, qn, j, qo, qp, qq, yP, yQ, yR, iM, qr, qs, bg, aq, aj int32
	var qt, bh, qu, qv, qw, qx, yS, yT, yU, iN, yV, yW, yX, yY, yZ, y0 int32
	var y1, K, iO, qy, qz, qA, qB, y2, qC, iP, y3, y4, qD, e9, qE, qF int32
	var y5, iQ, qG, O, qH, qI, z, y6, y7, y8, y9, qJ, qK, qL, iR, qM int32
	var qN, za, ar, zb, fa, zc, qO, zd, ze, qP, fb, qQ, zf, zg, iS, qR int32
	var qS, qT, qU, qV, zh, zi, zj, iT, zk, zl, zm, zn, zo, zp, zq, ak int32
	var qW, qX, zr, qY, iU, zs, zt, zu, fc, qZ, q0, q1, q2, bi, q3, q4 int32
	var zv, zw, zx, iV, zy, zz, zA, zB, zC, zD, zE, al, q5, q6, zF, zG int32
	var zH, q7, q8, iW, q9, ra, fd, b3, rb, rc, zI, zJ, zK, iX, zL, zM int32
	var zN, zO, zP, zQ, zR, as, P, rd, re, iY, iZ, rf, zS, i0, rg, zT int32
	var i1, rh, zU, co, ri, fe, rj, zV, zW, i2, rk, rl, Q, rm, R, rn int32
	var ro, ff, fg, fh, fi, fj, Y, dr, ds, dt, du, dv, dw, dx, dy, dz int32
	var dA, dB, dC, dD, dE, dF, dG, dH, dI, bj, bk, bl, b4, rp, rq, rr int32
	var rs, rt, ru, rv, rw, rx, ry, fk, rz, rA, rB, rC, rD, rE, rF, rG int32
	var rH, rI, rJ, rK, rL, rM, b5, bm, bn, at, rN, fl, fm, fn, fo, rO int32
	var rP, b6, b7, b8, dJ, rQ, rR, dK, dL, dM, dN, dO, y, cp, cq, cr int32
	var cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH int32
	var cI, cJ, cK, fp, fq, fr, cL, rS, rT, rU, rV, rW, rX, rY, rZ, r0 int32
	var dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, am, fs, ft, fu, fv, fw int32
	var fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, r1 int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, r2, r3, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, Z, aa, fM, r4, r5 int32
	var r6, r7, fN, r8, r9, sa, sb, fO, sc, sd, se, dZ, d0, d1, d2, d3 int32
	var d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, sf int32
	var sg, sh, si, sj, sk, sl, sm, sn, so, sp, sq, sr, ss, st, su, sv int32
	var sw, sx, sy, sz, sA, sB, sC, sD, sE, sF, sG, sH, sI, sJ, sK, sL int32
	var sM, sN, sO, aQ, aR int32
	var zX, zY, sP, sQ, zZ, z0, sR, sS, z1, z2, sT, sU, z3, z4, sV, sW int64
	var z5, z6, z7, z8 float64
	_, _, _, _, _, _, _, _, _ = tl, to, tu, v0, v3, xY, x1, yt, yB
	g = 0
	sX = m.G0
	b = sX - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = g
	sY = m.G1
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[83])))
	s0 = m.Env.PyObject_HasAttrWithError(m, l0, sZ)
	a = m.M
	switch s0 + 1 {
	case 0:
		bo = g
		bp = 80
		bq = g
		br = g
		bs = g
		bt = g
		bu = g
		bv = g
		bw = g
		bx = g
		by = g
		bz = g
		bA = g
		bB = g
		bC = g
		bD = g
		bE = g
		bF = g
		bG = g
		Z = g
		aa = g
		goto g
	case 1:
		goto cG
	default:
	}
	i3 = 0
	w = m.Env.PyList_New(m, i3)
	a = m.M
	if w != 0 {
		goto cH
	}
	bj = i3
	bk = 81
	bl = 0
h:
	b4 = 0
	rp = bj
	rq = bk
	rr = bl
	rs = b4
	rt = b4
	ru = b4
	rv = b4
	rw = b4
	rx = b4
	ry = b4
cI:
	fk = 0
	rz = rp
	rA = rq
	rB = rr
	rC = rs
	rD = rt
	rE = ru
	rF = rv
	rG = rw
	rH = rx
	rI = ry
	rJ = fk
	rK = fk
	rL = fk
	rM = fk
cJ:
	b5 = 0
	bo = rz
	bp = rA
	bq = rB
	br = rC
	bs = rD
	bt = rE
	bu = rF
	bv = rG
	bw = rH
	bx = rI
	by = rJ
	bz = rK
	bA = rL
	bB = rM
	bC = b5
	bD = b5
	bE = b5
	bF = b5
	bG = b5
	Z = b5
	aa = b5
g:
	fM = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if fM == 0 {
		goto I
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < r4 {
		goto I
	}
	r5 = r4 + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = r5
	if r5 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
I:
	if Z == 0 {
		goto J
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r6 {
		goto J
	}
	r7 = r6 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = r7
	if r7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
J:
	fN = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if fN == 0 {
		goto K
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < r8 {
		goto K
	}
	r9 = r8 + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = r9
	if r9 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
K:
	if aa == 0 {
		goto L
	}
	sa = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < sa {
		goto L
	}
	sb = sa + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = sb
	if sb != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
L:
	fO = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if fO == 0 {
		goto M
	}
	sc = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < sc {
		goto M
	}
	sd = sc + -1
	*(*int32)(unsafe.Add(a, uint32(fO))) = sd
	if sd != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, fO)
	a = m.M
M:
	se = m.G1
	Fn2071(m, se+44083, bp, se+2406)
	a = m.M
	dZ = b
	d0 = bo
	d1 = bq
	d2 = br
	d3 = bs
	d4 = bt
	d5 = bu
	d6 = bv
	d7 = bw
	d8 = bx
	d9 = by
	ea = bz
	eb = bA
	ec = bB
	ed = bC
	ee = bD
	ef = bE
	eg = bF
	eh = bG
	ei = 0
cK:
	if d0 == 0 {
		goto N
	}
	sf = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < sf {
		goto N
	}
	sg = sf + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = sg
	if sg != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
N:
	if d1 == 0 {
		goto O
	}
	sh = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < sh {
		goto O
	}
	si = sh + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = si
	if si != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
O:
	if d2 == 0 {
		goto P
	}
	sj = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < sj {
		goto P
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = sk
	if sk != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
P:
	if d3 == 0 {
		goto Q
	}
	sl = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < sl {
		goto Q
	}
	sm = sl + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = sm
	if sm != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
Q:
	if d4 == 0 {
		goto R
	}
	sn = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < sn {
		goto R
	}
	so = sn + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = so
	if so != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
R:
	if d5 == 0 {
		goto S
	}
	sp = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < sp {
		goto S
	}
	sq = sp + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = sq
	if sq != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
S:
	if d6 == 0 {
		goto T
	}
	sr = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < sr {
		goto T
	}
	ss = sr + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = ss
	if ss != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
T:
	if d7 == 0 {
		goto U
	}
	st = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < st {
		goto U
	}
	su = st + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = su
	if su != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
U:
	if d8 == 0 {
		goto V
	}
	sv = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < sv {
		goto V
	}
	sw = sv + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = sw
	if sw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
V:
	if d9 == 0 {
		goto W
	}
	sx = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < sx {
		goto W
	}
	sy = sx + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = sy
	if sy != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
W:
	if ea == 0 {
		goto X
	}
	sz = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < sz {
		goto X
	}
	sA = sz + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = sA
	if sA != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
X:
	if eb == 0 {
		goto Y
	}
	sB = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < sB {
		goto Y
	}
	sC = sB + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = sC
	if sC != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
Y:
	if ec == 0 {
		goto Z
	}
	sD = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < sD {
		goto Z
	}
	sE = sD + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = sE
	if sE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
Z:
	if ed == 0 {
		goto aa
	}
	sF = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < sF {
		goto aa
	}
	sG = sF + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = sG
	if sG != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
aa:
	if ee == 0 {
		goto ab
	}
	sH = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < sH {
		goto ab
	}
	sI = sH + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = sI
	if sI != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
ab:
	if ef == 0 {
		goto ac
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < sJ {
		goto ac
	}
	sK = sJ + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = sK
	if sK != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
ac:
	if eg == 0 {
		goto ad
	}
	sL = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < sL {
		goto ad
	}
	sM = sL + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = sM
	if sM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
ad:
	if eh == 0 {
		aQ = dZ
		aR = ei
		goto c
	}
	sN = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < sN {
		aQ = dZ
		aR = ei
		goto c
	}
	sO = sN + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = sO
	if sO != 0 {
		aQ = dZ
		aR = ei
		goto c
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
	aQ = dZ
	aR = ei
c:
	m.G0 = aQ + 176
	return aR
i:
	r2 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < r2 {
		bo = au
		bp = av
		bq = aw
		br = ax
		bs = ay
		bt = az
		bu = aA
		bv = aB
		bw = aC
		bx = aD
		by = aE
		bz = aF
		bA = aG
		bB = aH
		bC = aI
		bD = aJ
		bE = aK
		bF = aL
		bG = aM
		Z = aN
		aa = aO
		goto g
	}
	r3 = r2 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = r3
	if r3 != 0 {
		bo = au
		bp = av
		bq = aw
		br = ax
		bs = ay
		bt = az
		bu = aA
		bv = aB
		bw = aC
		bx = aD
		by = aE
		bz = aF
		bA = aG
		bB = aH
		bC = aI
		bD = aJ
		bE = aK
		bF = aL
		bG = aM
		Z = aN
		aa = aO
		goto g
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	bo = au
	bp = av
	bq = aw
	br = ax
	bs = ay
	bt = az
	bu = aA
	bv = aB
	bw = aC
	bx = aD
	by = aE
	bz = aF
	bA = aG
	bB = aH
	bC = aI
	bD = aJ
	bE = aK
	bF = aL
	bG = aM
	Z = aN
	aa = aO
	goto g
x:
	r1 = 0
	au = fs
	av = ft
	aw = fu
	ax = fv
	ay = fw
	az = fx
	aA = fy
	aB = fz
	aC = fA
	aD = fB
	aE = fC
	aF = fD
	aG = fE
	aH = fF
	aI = fG
	aJ = fH
	aK = fI
	aL = fJ
	aM = fK
	aN = r1
	aO = r1
	aP = fL
	goto i
n:
	am = 0
	fs = dP
	ft = dQ
	fu = dR
	fv = dS
	fw = dT
	fx = dU
	fy = dV
	fz = dW
	fA = dX
	fB = am
	fC = am
	fD = am
	fE = am
	fF = am
	fG = am
	fH = am
	fI = am
	fJ = am
	fK = am
	fL = dY
	goto x
aI:
	dP = rS
	dQ = rT
	dR = rU
	dS = rV
	dT = rW
	dU = rX
	dV = rY
	dW = rZ
	dX = 0
	dY = r0
	goto n
y:
	cL = 0
	rS = fp
	rT = fq
	rU = cL
	rV = cL
	rW = cL
	rX = cL
	rY = cL
	rZ = cL
	r0 = fr
	goto aI
o:
	if cK == 0 {
		bo = cp
		bp = cq
		bq = cr
		br = cs
		bs = ct
		bt = cu
		bu = cv
		bv = cw
		bw = cx
		bx = cy
		by = cz
		bz = cA
		bA = cB
		bB = cC
		bC = cD
		bD = cE
		bE = cF
		bF = cG
		bG = cH
		Z = cI
		aa = cJ
		goto g
	}
	au = cp
	av = cq
	aw = cr
	ax = cs
	ay = ct
	az = cu
	aA = cv
	aB = cw
	aC = cx
	aD = cy
	aE = cz
	aF = cA
	aG = cB
	aH = cC
	aI = cD
	aJ = cE
	aK = cF
	aL = cG
	aM = cH
	aN = cI
	aO = cJ
	aP = cK
	goto i
p:
	y = 0
	cp = y
	cq = dK
	cr = y
	cs = y
	ct = y
	cu = y
	cv = y
	cw = y
	cx = y
	cy = y
	cz = y
	cA = y
	cB = y
	cC = y
	cD = y
	cE = y
	cF = y
	cG = y
	cH = dL
	cI = dM
	cJ = dN
	cK = dO
	goto o
z:
	dJ = 0
	if b6 == dJ {
		dK = b7
		dL = dJ
		dM = A
		dN = b8
		dO = w
		goto p
	}
	rQ = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < rQ {
		dK = b7
		dL = dJ
		dM = A
		dN = b8
		dO = w
		goto p
	}
	rR = rQ + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = rR
	if rR != 0 {
		dK = b7
		dL = dJ
		dM = A
		dN = b8
		dO = w
		goto p
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	dK = b7
	dL = dJ
	dM = A
	dN = b8
	dO = w
	goto p
aJ:
	rO = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < rO {
		b6 = fl
		b7 = fn
		b8 = fo
		goto z
	}
	rP = rO + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = rP
	if rP != 0 {
		b6 = fl
		b7 = fn
		b8 = fo
		goto z
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
	b6 = fl
	b7 = fn
	b8 = fo
	goto z
d:
	rN = 82
	if T == 0 {
		b6 = S
		b7 = rN
		b8 = at
		goto z
	}
	fl = S
	fm = T
	fn = rN
	fo = at
	goto aJ
e:
	fl = bI
	fm = x
	fn = bm
	fo = bn
	goto aJ
cG:
	ko = m.G1
	tV = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[84])))
	gi = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[85])))
	tW = *(*int32)(unsafe.Add(a, uint32(gi)+12))
	cX = m.Env.X_PyDict_GetItem_KnownHash(m, tV, gi, tW)
	a = m.M
	if cX == 0 {
		goto cL
	}
	kp = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < kp {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = kp + 1
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cX
	bK = cX
cN:
	t0 = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[86])))
	t1 = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	ks = *(*int32)(unsafe.Add(a, uint32(t1)+72))
	if ks == 0 {
		goto cO
	}
	t2 = m.T0[ks].(func(*base.Module, int32, int32) int32)(m, bK, kr)
	a = m.M
	gl = t2
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gl
	if gl == 0 {
		kE = g
		goto cQ
	}
	kt = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < kt {
		goto aK
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = ku
	if ku != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aK:
	kv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = kv
	gm = *(*int32)(unsafe.Add(a, uint32(b)+164))
	t4 = *(*int32)(unsafe.Add(a, uint32(gm)+4))
	t5 = m.G32
	if t4 == t5 {
		goto cR
	}
	aT = kv
	et = b + 144
	eu = -2147483647
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aT
	t6 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ac = Fn2063(m, t6, et, eu)
	a = m.M
	if aT == 0 {
		goto af
	}
	kA = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < kA {
		goto af
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = kB
	if kB != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
af:
	gs = *(*int32)(unsafe.Add(a, uint32(b)+164))
	kC = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < kC {
		goto aL
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = kD
	if kD != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
aL:
	gt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gt
	if ac != 0 {
		goto cS
	}
	kE = gt
cQ:
	bj = kE
	bk = 84
	bl = 0
	goto h
cH:
	s1 = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[83])))
	s2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i5 = *(*int32)(unsafe.Add(a, uint32(s2)+72))
	if i5 == 0 {
		goto cT
	}
	s3 = m.T0[i5].(func(*base.Module, int32, int32) int32)(m, l0, i4)
	a = m.M
	ab = s3
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ab
	fP = 82
	ej = 0
	if ab == ej {
		fp = ej
		fq = fP
		fr = w
		goto y
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	s5 = m.G11
	if i6 == s5 {
		goto cV
	}
	s6 = m.G13
	if i6 != s6 {
		goto cW
	}
cV:
	i7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if i7 <= 1073741823 {
		goto cX
	}
	cM = 0
	ep = 0
	A = ab
ag:
	fQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fQ
	S = fQ
	T = fQ
	bH = ep
cY:
	if cM != 0 {
		goto cZ
	}
	s9 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ta = m.G11
	jc = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if s9 != ta {
		goto c0
	}
	if jc <= bH {
		goto A
	}
	tb = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fR = *(*int32)(unsafe.Add(a, uint32(tb+bH<<2)))
	jd = *(*int32)(unsafe.Add(a, uint32(fR)))
	if jd < 1073741824 {
		fT = fR
		jf = jd
		goto aM
	}
	eq = fR
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eq
	an = eq
	jn = bH + 1
c1:
	jo = *(*int32)(unsafe.Add(a, uint32(an)+4))
	tf = m.G13
	if jo == tf {
		goto c2
	}
	tg = m.G11
	if jo != tg {
		goto c3
	}
	jp = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if jp != 2 {
		cO = jp
		goto aO
	}
	jq = *(*int32)(unsafe.Add(a, uint32(an)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(jq)))
	jr = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < jr {
		js = jq
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = jr + 1
	th = *(*int32)(unsafe.Add(a, uint32(an)+12))
	js = th
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cN
	fV = *(*int32)(unsafe.Add(a, uint32(js)+4))
	jt = *(*int32)(unsafe.Add(a, uint32(fV)))
	if jt <= 1073741823 {
		jz = cN
		fY = fV
		jA = jt
		goto aP
	}
	cQ = cN
	cR = fV
aQ:
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	jB = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if jB <= 1073741823 {
		goto c5
	}
	bI = cQ
	x = cR
	cT = b + 172
B:
	jU = 0
	*(*int32)(unsafe.Add(a, uint32(cT))) = jU
	if S == jU {
		goto ah
	}
	jV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jV {
		goto ah
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = jW
	if jW != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ah:
	jX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = jX
	if T == jX {
		goto ai
	}
	jY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jY {
		goto ai
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = jZ
	if jZ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ai:
	j0 = m.G1
	ty = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[84])))
	f6 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[87])))
	tz = *(*int32)(unsafe.Add(a, uint32(f6)+12))
	cU = m.Env.X_PyDict_GetItem_KnownHash(m, ty, f6, tz)
	a = m.M
	if cU == 0 {
		goto c6
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < j1 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = j1 + 1
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cU
	bJ = cU
c8:
	tD = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[88])))
	tE = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	j5 = *(*int32)(unsafe.Add(a, uint32(tE)+72))
	if j5 == 0 {
		goto c9
	}
	tF = m.T0[j5].(func(*base.Module, int32, int32) int32)(m, bJ, j4)
	a = m.M
	f8 = tF
da:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f8
	ca = 81
	f9 = 0
	if f8 == f9 {
		bm = ca
		bn = f9
		goto e
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < j6 {
		goto aR
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = j7
	if j7 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	tH = *(*int32)(unsafe.Add(a, uint32(x)+4))
	tI = m.G33
	if tH != tI {
		goto db
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < j8 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = j8 + 1
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = x
	cV = x
dd:
	gb = *(*int32)(unsafe.Add(a, uint32(b)+164))
	tJ = *(*int32)(unsafe.Add(a, uint32(gb)+4))
	tK = m.G32
	if tJ == tK {
		goto de
	}
	aS = 0
	er = b + 144
	es = -2147483646
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aS
	tL = *(*int32)(unsafe.Add(a, uint32(b)+164))
	tM = Fn2063(m, tL, er, es)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = tM
	if aS == 0 {
		goto ak
	}
	kd = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < kd {
		goto ak
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ke
	if ke != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ak:
	kf = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < kf {
		goto aS
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = kg
	if kg != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	gg = *(*int32)(unsafe.Add(a, uint32(b)+164))
	kh = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < kh {
		goto aT
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = ki
	if ki != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
aT:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cb
	tN = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if tN == cb {
		bm = ca
		bn = cb
		goto e
	}
	tO = *(*int32)(unsafe.Add(a, uint32(x)+4))
	tP = m.G33
	if tO != tP {
		goto df
	}
	kj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < kj {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = kj + 1
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = x
dh:
	ao = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ao
	if ao == 0 {
		bm = ca
		bn = cb
		goto e
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = tQ
	tR = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = tR
	kl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = kl
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = kl
	tS = *(*int32)(unsafe.Add(a, uint32(w)+16))
	gh = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if tS <= gh {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = gh + 1
	tT = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(tT+gh<<2))) = ao
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	S = bI
	T = x
	bH = jn
	goto cY
cT:
	s4 = m.Env.PyObject_GetAttr(m, l0, i4)
	a = m.M
	ab = s4
	goto cU
aU:
	ja = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < ja {
		cM = em
		ep = en
		A = eo
		goto ag
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = jb
	if jb != 0 {
		cM = em
		ep = en
		A = eo
		goto ag
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
	cM = em
	ep = en
	A = eo
	goto ag
cX:
	*(*int32)(unsafe.Add(a, uint32(ab))) = i7 + 1
	i9 = 0
	s8 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	el = s8
	em = i9
	en = i9
	eo = ab
	goto aU
cW:
	ek = m.Env.PyObject_GetIter(m, ab)
	a = m.M
	if ek == 0 {
		fp = ej
		fq = fP
		fr = w
		goto y
	}
	s7 = *(*int32)(unsafe.Add(a, uint32(ek)+4))
	i8 = *(*int32)(unsafe.Add(a, uint32(s7)+112))
	if i8 != 0 {
		el = ab
		em = i8
		en = -1
		eo = ek
		goto aU
	}
	t = 0
	au = ej
	av = fP
	aw = t
	ax = t
	ay = t
	az = t
	aA = t
	aB = t
	aC = t
	aD = t
	aE = t
	aF = t
	aG = t
	aH = t
	aI = t
	aJ = t
	aK = t
	aL = t
	aM = t
	aN = ek
	aO = t
	aP = w
	goto i
A:
	jh = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jh {
		goto aV
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ji
	if ji != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aV:
	if T == 0 {
		goto al
	}
	jj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jj {
		goto al
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = jk
	if jk != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
al:
	if S == 0 {
		aQ = b
		aR = w
		goto c
	}
	jl = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jl {
		aQ = b
		aR = w
		goto c
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = jm
	if jm != 0 {
		aQ = b
		aR = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	aQ = b
	aR = w
	goto c
cZ:
	fU = m.T0[cM].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fU
	if fU != 0 {
		an = fU
		jn = bH
		goto c1
	}
	jg = m.Env.PyErr_Occurred(m)
	a = m.M
	if jg == 0 {
		goto A
	}
	tc = m.G15
	td = *(*int32)(unsafe.Add(a, uint32(tc)))
	te = Fn2093(m, jg, td)
	a = m.M
	if te != 0 {
		goto dk
	}
	at = 0
	goto d
aM:
	*(*int32)(unsafe.Add(a, uint32(fT))) = jf + 1
	eq = fT
	goto aN
c0:
	if jc <= bH {
		goto A
	}
	fS = *(*int32)(unsafe.Add(a, uint32(A+16+bH<<2)))
	je = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < je {
		eq = fS
		goto aN
	}
	fT = fS
	jf = je
	goto aM
dk:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
aW:
	m.Env.X_Py_Dealloc(m, jR)
	a = m.M
	bI = jQ
	x = jS
	cT = jT
	goto B
c5:
	jO = jB + -1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = jO
	jP = b + 172
	if jO != 0 {
		bI = cQ
		x = cR
		cT = jP
		goto B
	}
	jQ = cQ
	jR = fZ
	jS = cR
	jT = jP
	goto aW
c3:
	jC = m.Env.PyObject_GetIter(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = jC
	if jC != 0 {
		goto dl
	}
	at = 0
	goto d
aP:
	*(*int32)(unsafe.Add(a, uint32(fY))) = jA + 1
	cQ = jz
	cR = fY
	goto aQ
dm:
	cP = *(*int32)(unsafe.Add(a, uint32(an)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cP
	jx = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < jx {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = jx + 1
dn:
	fX = *(*int32)(unsafe.Add(a, uint32(an)+20))
	jy = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741824 <= jy {
		cQ = cP
		cR = fX
		goto aQ
	}
	jz = cP
	fY = fX
	jA = jy
	goto aP
aO:
	if cO < 3 {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	ti = m.G1
	tj = m.G34
	tk = *(*int32)(unsafe.Add(a, uint32(tj)))
	tl = m.Env.PyErr_Format(m, tk, ti+106415, b)
	a = m.M
	at = 0
	goto d
c2:
	ju = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if ju == 2 {
		goto dm
	}
	cO = ju
	goto aO
do:
	fW = 0
	if cO < fW {
		at = fW
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cO
	jv = m.G1
	if cO == 1 {
		goto dp
	}
	jw = 29040
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jv + jw
	tm = m.G34
	tn = *(*int32)(unsafe.Add(a, uint32(tm)))
	to = m.Env.PyErr_Format(m, tn, jv+55460, b+16)
	a = m.M
	at = fW
	goto d
dp:
	jw = 106951
	goto dq
dl:
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	jD = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < jD {
		goto aX
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(f0))) = jE
	if jE != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
aX:
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = f1
	jF = *(*int32)(unsafe.Add(a, uint32(b)+164))
	tp = *(*int32)(unsafe.Add(a, uint32(jF)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(tp)+112))
	b9 = m.T0[f2].(func(*base.Module, int32) int32)(m, jF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b9
	if b9 == f1 {
		jG = f1
		goto dr
	}
	tq = *(*int32)(unsafe.Add(a, uint32(b)+164))
	cS = m.T0[f2].(func(*base.Module, int32) int32)(m, tq)
	a = m.M
	if cS != 0 {
		goto ds
	}
	jG = 1
dr:
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	jH = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < jH {
		goto aY
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(f3))) = jI
	if jI != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, f3)
	a = m.M
aY:
	f4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f4
	tr = Fn2165(m)
	a = m.M
	if tr != 0 {
		at = f4
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jG
	jJ = m.G1
	if b9 != 0 {
		goto dt
	}
	jK = 29040
du:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jJ + jK
	ts = m.G34
	tt = *(*int32)(unsafe.Add(a, uint32(ts)))
	tu = m.Env.PyErr_Format(m, tt, jJ+55460, b+32)
	a = m.M
	at = f4
	goto d
ds:
	tv = *(*int32)(unsafe.Add(a, uint32(b)+164))
	tw = m.T0[f2].(func(*base.Module, int32) int32)(m, tv)
	a = m.M
	tx = Fn2166(m, tw, 2)
	a = m.M
	if 0 <= tx {
		goto dv
	}
	at = cS
	goto d
dt:
	jK = 106951
	goto du
dv:
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	jL = *(*int32)(unsafe.Add(a, uint32(f5)))
	if !(jL <= 1073741823) {
		bI = b9
		x = cS
		cT = b + 164
		goto B
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(f5))) = jM
	jN = b + 164
	if jM == 0 {
		jQ = b9
		jR = f5
		jS = cS
		jT = jN
		goto aW
	}
	bI = b9
	x = cS
	cT = jN
	goto B
c6:
	j2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j2 == 0 {
		goto aZ
	}
	tA = m.G20
	tB = *(*int32)(unsafe.Add(a, uint32(tA)))
	tC = m.Env.PyErr_GivenExceptionMatches(m, j2, tB)
	a = m.M
	if tC != 0 {
		goto dw
	}
	j3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = j3
	bm = 81
	bn = j3
	goto e
aZ:
	f7 = Fn2074(m, f6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = f7
	if f7 != 0 {
		bJ = f7
		goto c8
	}
	bm = 81
	bn = 0
	goto e
dw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aZ
c9:
	tG = m.Env.PyObject_GetAttr(m, bJ, j4)
	a = m.M
	f8 = tG
	goto da
db:
	ga = m.Env.PyObject_Str(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ga
	if ga == 0 {
		bm = ca
		bn = f9
		goto e
	}
	cV = ga
	goto dd
de:
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(gb)+12))
	j9 = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < j9 {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = j9 + 1
dx:
	ka = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < ka {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(gc))) = ka + 1
dy:
	gd = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gc
	ge = 3
	gf = b + 140
	kb = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < kb {
		aS = cW
		er = gf
		es = ge
		goto aj
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = kc
	if kc != 0 {
		aS = cW
		er = gf
		es = ge
		goto aj
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
	aS = cW
	er = gf
	es = ge
	goto aj
df:
	kk = m.Env.PyObject_Str(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = kk
	if kk == 0 {
		bm = ca
		bn = cb
		goto e
	}
	goto dh
di:
	tU = m.Env.PyList_Append(m, w, ao)
	a = m.M
	km = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < km {
		goto a0
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = kn
	if kn != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
a0:
	if tU != 0 {
		bm = ca
		bn = cb
		goto e
	}
	goto dj
cL:
	kq = m.Env.PyErr_Occurred(m)
	a = m.M
	if kq == 0 {
		goto a1
	}
	tX = m.G20
	tY = *(*int32)(unsafe.Add(a, uint32(tX)))
	tZ = m.Env.PyErr_GivenExceptionMatches(m, kq, tY)
	a = m.M
	if tZ != 0 {
		goto dz
	}
	gj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gj
	bj = gj
	bk = 84
	bl = gj
	goto h
a1:
	gk = Fn2074(m, gi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gk
	if gk != 0 {
		bK = gk
		goto cN
	}
	bj = g
	bk = 84
	bl = 0
	goto h
dz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a1
cO:
	t3 = m.Env.PyObject_GetAttr(m, bK, kr)
	a = m.M
	gl = t3
	goto cP
cS:
	t7 = m.G26
	if ac == t7 {
		goto a2
	}
	t8 = m.G14
	if ac == t8 {
		goto a2
	}
	t9 = m.G5
	if ac != t9 {
		goto dA
	}
a2:
	ua = m.G26
	kI = base.B2i32(ac == ua)
dB:
	kJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < kJ {
		goto a3
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = kK
	if kK != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a3:
	if kI != 0 {
		goto dC
	}
	cZ = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if cZ != 0 {
		goto dD
	}
	bj = gt
	bk = 85
	bl = 0
	goto h
cR:
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(gm)+12))
	kw = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < kw {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = kw + 1
dE:
	kx = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < kx {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(gn))) = kx + 1
dF:
	gp = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gn
	gq = 2
	gr = b + 140
	ky = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < ky {
		aT = cY
		et = gr
		eu = gq
		goto ae
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(gp))) = kz
	if kz != 0 {
		aT = cY
		et = gr
		eu = gq
		goto ae
	}
	m.Env.X_Py_Dealloc(m, gp)
	a = m.M
	aT = cY
	et = gr
	eu = gq
	goto ae
dA:
	kF = 0
	kG = m.Env.PyObject_IsTrue(m, ac)
	a = m.M
	if kF <= kG {
		kI = kG
		goto dB
	}
	kH = 0
	dK = 84
	dL = kH
	dM = kH
	dN = kF
	dO = ac
	goto p
dC:
	kN = 0
	c = m.Env.PyList_New(m, kN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c
	if c != 0 {
		goto dG
	}
	bj = 0
	bk = 89
	bl = kN
	goto h
dD:
	kL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kL {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = kL + 1
dH:
	*(*int32)(unsafe.Add(a, uint32(cZ)+16)) = l0
	ub = m.G5
	kM = *(*int32)(unsafe.Add(a, uint32(ub)))
	if 1073741823 < kM {
		goto dI
	}
	uc = m.G5
	*(*int32)(unsafe.Add(a, uint32(uc))) = kM + 1
dI:
	ud = m.G5
	*(*int32)(unsafe.Add(a, uint32(cZ)+20)) = ud
	gu = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gu
	if gu == 0 {
		fp = 0
		fq = 85
		fr = cZ
		goto y
	}
	ue = *(*int32)(unsafe.Add(a, uint32(gu)+12))
	*(*int32)(unsafe.Add(a, uint32(ue))) = cZ
	uf = *(*int32)(unsafe.Add(a, uint32(b)+164))
	aQ = b
	aR = uf
	goto c
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	kO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kO {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = kO + 1
dJ:
	kP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = kP
	ug = m.G1
	uh = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l0
	gv = m.Env.PyObject_VectorcallMethod(m, uh, b+140, int32(-2147483647), kP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gv
	kQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kQ {
		aU = gv
		goto a4
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = kR
	if kR != 0 {
		aU = gv
		goto a4
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
	ui = *(*int32)(unsafe.Add(a, uint32(b)+164))
	aU = ui
a4:
	kS = 90
	gw = 0
	if aU == gw {
		bj = c
		bk = kS
		bl = gw
		goto h
	}
	kT = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	uj = m.G11
	if kT == uj {
		goto dK
	}
	uk = m.G13
	if kT != uk {
		goto dL
	}
dK:
	kU = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < kU {
		kV = 0
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = kU + 1
	kV = 0
dM:
	kX = 0
	gx = kV
	B = aU
dN:
	gy = *(*int32)(unsafe.Add(a, uint32(b)+164))
	kY = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < kY {
		goto a5
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(gy))) = kZ
	if kZ != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, gy)
	a = m.M
a5:
	k0 = b + 144
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bL
	n = bL
	h = bL
	k = bL
	C = bL
	D = bL
	l = bL
	bM = kX
dO:
	if gx != 0 {
		goto dP
	}
	um = *(*int32)(unsafe.Add(a, uint32(B)+4))
	un = m.G11
	k1 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if um != un {
		goto dQ
	}
	if k1 <= bM {
		goto C
	}
	uo = *(*int32)(unsafe.Add(a, uint32(B)+12))
	gz = *(*int32)(unsafe.Add(a, uint32(uo+bM<<2)))
	k2 = *(*int32)(unsafe.Add(a, uint32(gz)))
	if k2 < 1073741824 {
		k4 = k2
		gB = gz
		goto a6
	}
	ew = gz
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ew
	p1 = bM + 1
	be = ew
dR:
	if n == 0 {
		goto am
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < p2 {
		goto am
	}
	p3 = p2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = p3
	if p3 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
am:
	p4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = p4
	p5 = m.G1
	yC = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[84])))
	iD = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[85])))
	yD = *(*int32)(unsafe.Add(a, uint32(iD)+12))
	dp = m.Env.X_PyDict_GetItem_KnownHash(m, yC, iD, yD)
	a = m.M
	if dp == p4 {
		goto dS
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < p6 {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = p6 + 1
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dp
	b2 = dp
dU:
	yH = m.G1
	p9 = *(*int32)(unsafe.Add(a, uint32(yH)+uint32(_consts[90])))
	yI = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	qa = *(*int32)(unsafe.Add(a, uint32(yI)+72))
	if qa == 0 {
		goto dV
	}
	yJ = m.T0[qa].(func(*base.Module, int32, int32) int32)(m, b2, p9)
	a = m.M
	iF = yJ
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = iF
	qb = 91
	if iF != 0 {
		goto dX
	}
	dP = c
	dQ = qb
	dR = be
	dS = h
	dT = k
	dU = C
	dV = D
	dW = l
	dX = 0
	dY = B
	goto n
dL:
	ev = m.Env.PyObject_GetIter(m, aU)
	a = m.M
	if ev == 0 {
		bj = c
		bk = kS
		bl = gw
		goto h
	}
	ul = *(*int32)(unsafe.Add(a, uint32(ev)+4))
	kW = *(*int32)(unsafe.Add(a, uint32(ul)+112))
	if kW != 0 {
		kX = -1
		gx = kW
		B = ev
		goto dN
	}
	fp = c
	fq = 90
	fr = ev
	goto y
q:
	cp = c
	cq = dr
	cr = be
	cs = j
	ct = ds
	cu = dt
	cv = du
	cw = dv
	cx = dw
	cy = dx
	cz = dy
	cA = dz
	cB = dA
	cC = dB
	cD = dC
	cE = dD
	cF = dE
	cG = dF
	cH = dG
	cI = dH
	cJ = dI
	cK = B
	goto o
D:
	Y = 0
	dr = fg
	ds = fh
	dt = bg
	du = aq
	dv = aj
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
	dH = fi
	dI = fj
	goto q
E:
	fg = ff
	fh = z
	fi = 0
	fj = iO
	goto D
a8:
	fg = rn
	fh = z
	fi = ro
	fj = 0
	goto D
a9:
	R = 0
	dr = 102
	ds = z
	dt = bi
	du = aq
	dv = aj
	dw = R
	dx = R
	dy = R
	dz = R
	dA = R
	dB = R
	dC = R
	dD = R
	dE = R
	dF = R
	dG = R
	dH = R
	dI = rm
	goto q
dY:
	Q = 0
	dr = 104
	ds = z
	dt = bi
	du = b3
	dv = as
	dw = Q
	dx = Q
	dy = Q
	dz = Q
	dA = Q
	dB = Q
	dC = Q
	dD = Q
	dE = Q
	dF = Q
	dG = Q
	dH = Q
	dI = iY
	goto q
C:
	k6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < k6 {
		goto ba
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = k7
	if k7 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ba:
	k8 = 0
	e = m.Env.PyList_New(m, k8)
	a = m.M
	if e != 0 {
		goto dZ
	}
	rp = c
	rq = 107
	rr = n
	rs = h
	rt = k
	ru = C
	rv = D
	rw = l
	rx = 0
	ry = k8
	goto cI
dP:
	gC = m.T0[gx].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gC
	if gC != 0 {
		p1 = bM
		be = gC
		goto dR
	}
	k5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k5 == 0 {
		goto C
	}
	up = m.G15
	uq = *(*int32)(unsafe.Add(a, uint32(up)))
	ur = Fn2093(m, k5, uq)
	a = m.M
	if ur != 0 {
		goto d0
	}
	rS = c
	rT = 90
	rU = n
	rV = h
	rW = k
	rX = C
	rY = D
	rZ = l
	r0 = B
	goto aI
a6:
	*(*int32)(unsafe.Add(a, uint32(gB))) = k4 + 1
	ew = gB
	goto a7
dQ:
	if k1 <= bM {
		goto C
	}
	gA = *(*int32)(unsafe.Add(a, uint32(B+16+bM<<2)))
	k3 = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < k3 {
		ew = gA
		goto a7
	}
	k4 = k3
	gB = gA
	goto a6
d0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
dZ:
	us = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[91])))
	k9 = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < k9 {
		gE = gD
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(gD))) = k9 + 1
	ut = m.G1
	uu = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[91])))
	gE = uu
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c
	la = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < la {
		ex = c
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = la + 1
	uv = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ex = uv
d2:
	uw = *(*int32)(unsafe.Add(a, uint32(ex)+8))
	if 1 <= uw {
		goto d3
	}
	lb = 0
	F = lb
	G = lb
	eE = ex
	eF = gE
d4:
	mv = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < mv {
		goto bb
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = mw
	if mw != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	mx = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < mx {
		goto bc
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = my
	if my != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
bc:
	mz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < mz {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = mz + 1
d5:
	gY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= gY {
		goto d6
	}
	H = 0
bd:
	mD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < mD {
		goto be
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = mE
	if mE != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
be:
	mF = 0
	i = m.Env.PyList_New(m, mF)
	a = m.M
	if i != 0 {
		goto d7
	}
	rz = c
	rA = 117
	rB = n
	rC = h
	rD = k
	rE = C
	rF = D
	rG = l
	rH = e
	rI = F
	rJ = G
	rK = H
	rL = 0
	rM = mF
	goto cJ
F:
	bd = 0
	cp = c
	cq = e4
	cr = n
	cs = h
	ct = k
	cu = C
	cv = D
	cw = l
	cx = e
	cy = d
	cz = aV
	cA = bd
	cB = bd
	cC = bd
	cD = bd
	cE = bd
	cF = bd
	cG = bd
	cH = bd
	cI = e5
	cJ = e6
	cK = gN
	goto o
a:
	e4 = ah
	e5 = 0
	e6 = ai
	goto F
bf:
	e4 = U
	e5 = p0
	e6 = 0
	goto F
d3:
	ey = 0
	gF = ey
	gG = ey
	gI = ey
	gJ = ey
	gK = ex
	gL = gE
	c0 = gF
	c1 = gG
	gH = gI
	lc = gJ
	ld = gK
	d = gL
d8:
	ux = *(*int32)(unsafe.Add(a, uint32(ld)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(ux+gH)))
	le = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < le {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = le + 1
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aV
	if c1 == 0 {
		goto an
	}
	lf = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < lf {
		goto an
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = lg
	if lg != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	lh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < lh {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = lh + 1
ea:
	if c0 == 0 {
		goto ao
	}
	li = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < li {
		goto ao
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = lj
	if lj != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
ao:
	lk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	uy = m.G27
	uz = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[92])))
	if lk != uy {
		goto eb
	}
	gM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gM&1 == 0 {
		goto ec
	}
	ll = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < ll {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = ll + 1
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c2
ee:
	lq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < lq {
		goto bg
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = lr
	if lr != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bg:
	gN = *(*int32)(unsafe.Add(a, uint32(b)+172))
	gO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gO
	U = 109
	uJ = m.G1
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)+uint32(_consts[92])))
	ls = Fn2167(m, d, uK)
	a = m.M
	if ls < gO {
		ah = U
		ai = gO
		goto a
	}
	if ls == 0 {
		goto r
	}
	c3 = 0
	aX = Fn2168(m, aV, 1, c3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aX
	if aX == c3 {
		ah = U
		ai = c3
		goto a
	}
	uL = m.G26
	if aX == uL {
		goto bh
	}
	uM = m.G14
	if aX == uM {
		goto bh
	}
	uN = m.G5
	if aX != uN {
		goto ef
	}
bh:
	uO = m.G26
	ez = aX
	lv = base.B2i32(aX != uO)
eg:
	lw = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < lw {
		goto bi
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = lx
	if lx != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	if lv != 0 {
		goto r
	}
	ly = *(*int32)(unsafe.Add(a, uint32(d)+4))
	uQ = m.G27
	uR = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(uR)+uint32(_consts[93])))
	if ly != uQ {
		goto eh
	}
	gP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gP&1 == 0 {
		goto ei
	}
	uS = m.Env.PyLong_FromLong(m, int32(-2))
	a = m.M
	ad = uS
s:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ad
	if ad == 0 {
		ah = U
		ai = c3
		goto a
	}
	lE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lF = *(*int32)(unsafe.Add(a, uint32(lE)+52))
	lG = *(*int32)(unsafe.Add(a, uint32(lE)+56))
	if lG == 0 {
		goto bj
	}
	lH = *(*int32)(unsafe.Add(a, uint32(lG)+4))
	if lH == 0 {
		goto bj
	}
	u2 = m.T0[lH].(func(*base.Module, int32, int32) int32)(m, c, ad)
	a = m.M
	aY = u2
bk:
	if aY == 0 {
		ah = U
		ai = c3
		goto a
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	lI = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < lI {
		goto bl
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(gQ))) = lJ
	if lJ != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, gQ)
	a = m.M
bl:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eA
	lK = Fn2168(m, aY, 1, eA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = lK
	if lK == eA {
		e4 = U
		e5 = aY
		e6 = eA
		goto F
	}
	lL = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < lL {
		goto bm
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = lM
	if lM != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bm:
	u6 = m.G26
	cd = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if u6 == cd {
		goto bn
	}
	u7 = m.G14
	if cd == u7 {
		goto bn
	}
	u8 = m.G5
	if cd != u8 {
		goto ej
	}
bn:
	u9 = m.G26
	eB = cd
	lP = base.B2i32(cd != u9)
ek:
	lQ = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < lQ {
		goto bo
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = lR
	if lR != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	if lP != 0 {
		goto r
	}
	lS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	vb = m.G27
	vc = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[92])))
	if lS != vb {
		goto el
	}
	gR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gR&1 == 0 {
		goto em
	}
	vd = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	E = vd
t:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = E
	gS = 0
	if E == gS {
		ah = U
		ai = gS
		goto a
	}
	lY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)+52))
	l1 = *(*int32)(unsafe.Add(a, uint32(lY)+56))
	if l1 == 0 {
		goto bp
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l2 == 0 {
		goto bp
	}
	vn = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, c, E)
	a = m.M
	aZ = vn
bq:
	if aZ == 0 {
		ah = U
		ai = gS
		goto a
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < l3 {
		goto br
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = l4
	if l4 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
br:
	gT = 0
	V = Fn2168(m, aZ, gT, gT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = V
	if V != 0 {
		goto en
	}
	e4 = U
	e5 = gT
	e6 = aZ
	goto F
eo:
	F = d
	G = aV
	eE = gX
	eF = gN
	goto d4
u:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cc
	if cc != 0 {
		goto ee
	}
	aW = 0
	fs = c
	ft = 108
	fu = n
	fv = h
	fw = k
	fx = C
	fy = D
	fz = l
	fA = e
	fB = d
	fC = aV
	fD = aW
	fE = aW
	fF = aW
	fG = aW
	fH = aW
	fI = aW
	fJ = aW
	fK = aW
	fL = d
	goto x
ep:
	lo = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if lm != 0 {
		goto eq
	}
	lp = lo
er:
	uI = m.Env.PyLong_FromLong(m, lp+1)
	a = m.M
	cc = uI
	goto u
eb:
	uF = m.G25
	if lk != uF {
		goto es
	}
	z5 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	uG = m.Env.PyFloat_FromDouble(m, base.F64_add(z5, float64(1)))
	a = m.M
	cc = uG
	goto u
ec:
	lm = gM & 2
	ln = int32(uint32(gM) >> 3)
	if ln == 1 {
		goto ep
	}
	if ln != 2 {
		goto et
	}
	zX = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	zY = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	sP = zX<<30 | zY
	if lm != 0 {
		goto eu
	}
	sQ = sP
ev:
	uA = m.Env.PyLong_FromLongLong(m, sQ+1)
	a = m.M
	cc = uA
	goto u
et:
	uB = m.G27
	uC = *(*int32)(unsafe.Add(a, uint32(uB)+48))
	uD = *(*int32)(unsafe.Add(a, uint32(uC)))
	uE = m.T0[uD].(func(*base.Module, int32, int32) int32)(m, d, c2)
	a = m.M
	cc = uE
	goto u
eu:
	sQ = 0 - sP
	goto ev
es:
	uH = m.Env.PyNumber_Add(m, d, c2)
	a = m.M
	cc = uH
	goto u
eq:
	lp = 0 - lo
	goto er
r:
	mu = lc + 1
	gX = *(*int32)(unsafe.Add(a, uint32(b)+164))
	vN = *(*int32)(unsafe.Add(a, uint32(gX)+8))
	if mu < vN {
		gF = d
		gG = aV
		gI = gH + 4
		gJ = mu
		gK = gX
		gL = gN
		c0 = gF
		c1 = gG
		gH = gI
		lc = gJ
		ld = gK
		d = gL
		goto d8
	}
	goto eo
ef:
	lt = 0
	lu = m.Env.PyObject_IsTrue(m, aX)
	a = m.M
	if lu < lt {
		p0 = lt
		goto bf
	}
	uP = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ez = uP
	lv = base.B2i32(lu == 0)
	goto eg
ew:
	lC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if lA != 0 {
		goto ex
	}
	lD = lC
ey:
	u1 = m.Env.PyLong_FromLong(m, lD+-2)
	a = m.M
	ad = u1
	goto s
eh:
	uY = m.G25
	if ly != uY {
		goto ez
	}
	z6 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	uZ = m.Env.PyFloat_FromDouble(m, base.F64_add(z6, float64(-2)))
	a = m.M
	ad = uZ
	goto s
ei:
	lA = gP & 2
	lB = int32(uint32(gP) >> 3)
	if lB == 1 {
		goto ew
	}
	if lB != 2 {
		goto eA
	}
	zZ = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	z0 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	sR = zZ<<30 | z0
	if lA != 0 {
		goto eB
	}
	sS = sR
eC:
	uT = m.Env.PyLong_FromLongLong(m, sS+-2)
	a = m.M
	ad = uT
	goto s
eA:
	uU = m.G27
	uV = *(*int32)(unsafe.Add(a, uint32(uU)+48))
	uW = *(*int32)(unsafe.Add(a, uint32(uV)+4))
	uX = m.T0[uW].(func(*base.Module, int32, int32) int32)(m, d, lz)
	a = m.M
	ad = uX
	goto s
eB:
	sS = 0 - sR
	goto eC
ez:
	u0 = m.Env.PyNumber_Subtract(m, d, lz)
	a = m.M
	ad = u0
	goto s
ex:
	lD = 0 - lC
	goto ey
bj:
	if lF == 0 {
		goto eD
	}
	u3 = *(*int32)(unsafe.Add(a, uint32(lF)+12))
	if u3 != 0 {
		u4 = Fn2169(m, c, ad)
		a = m.M
		aY = u4
		goto bk
	}
eD:
	u5 = Fn2170(m, c, ad)
	a = m.M
	aY = u5
	goto bk
ej:
	lN = 0
	lO = m.Env.PyObject_IsTrue(m, cd)
	a = m.M
	if lO < lN {
		ah = U
		ai = lN
		goto a
	}
	va = *(*int32)(unsafe.Add(a, uint32(b)+172))
	eB = va
	lP = base.B2i32(lO == 0)
	goto ek
eE:
	lW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if lU != 0 {
		goto eF
	}
	lX = lW
eG:
	vm = m.Env.PyLong_FromLong(m, lX+-1)
	a = m.M
	E = vm
	goto t
el:
	vj = m.G25
	if lS != vj {
		goto eH
	}
	z7 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	vk = m.Env.PyFloat_FromDouble(m, base.F64_add(z7, float64(-1)))
	a = m.M
	E = vk
	goto t
em:
	lU = gR & 2
	lV = int32(uint32(gR) >> 3)
	if lV == 1 {
		goto eE
	}
	if lV != 2 {
		goto eI
	}
	z1 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	z2 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	sT = z1<<30 | z2
	if lU != 0 {
		goto eJ
	}
	sU = sT
eK:
	ve = m.Env.PyLong_FromLongLong(m, sU+-1)
	a = m.M
	E = ve
	goto t
eI:
	vf = m.G27
	vg = *(*int32)(unsafe.Add(a, uint32(vf)+48))
	vh = *(*int32)(unsafe.Add(a, uint32(vg)+4))
	vi = m.T0[vh].(func(*base.Module, int32, int32) int32)(m, d, lT)
	a = m.M
	E = vi
	goto t
eJ:
	sU = 0 - sT
	goto eK
eH:
	vl = m.Env.PyNumber_Subtract(m, d, lT)
	a = m.M
	E = vl
	goto t
eF:
	lX = 0 - lW
	goto eG
bp:
	if lZ == 0 {
		goto eL
	}
	vo = *(*int32)(unsafe.Add(a, uint32(lZ)+12))
	if vo != 0 {
		vp = Fn2169(m, c, E)
		a = m.M
		aZ = vp
		goto bq
	}
eL:
	vq = Fn2170(m, c, E)
	a = m.M
	aZ = vq
	goto bq
en:
	l5 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < l5 {
		goto bs
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = l6
	if l6 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bs:
	l7 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < l7 {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = l7 + 1
eM:
	l8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l8
	vr = m.G1
	vs = *(*int32)(unsafe.Add(a, uint32(vr)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = V
	l9 = m.Env.PyObject_VectorcallMethod(m, vs, b+140, int32(-2147483647), l8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = l9
	ma = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ma {
		a0 = l9
		goto eN
	}
	gU = ma + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gU
	if gU != 0 {
		mc = gU
		goto eO
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	mb = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < mb {
		goto bt
	}
	mc = mb
eO:
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = md
	if md != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bt:
	vt = *(*int32)(unsafe.Add(a, uint32(b)+172))
	a0 = vt
eN:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c4
	if a0 == c4 {
		ah = U
		ai = c4
		goto a
	}
	vu = m.G26
	if a0 == vu {
		goto bu
	}
	vv = m.G14
	if a0 == vv {
		goto bu
	}
	vw = m.G5
	if a0 != vw {
		goto eP
	}
bu:
	vx = m.G26
	eC = a0
	mg = base.B2i32(a0 != vx)
eQ:
	mh = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < mh {
		goto bv
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = mi
	if mi != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	if mg != 0 {
		goto r
	}
	mj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	vz = m.G27
	vA = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[92])))
	if mj != vz {
		goto eR
	}
	gV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gV&1 == 0 {
		goto eS
	}
	vB = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	W = vB
v:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = W
	mp = 110
	if W == 0 {
		ah = mp
		ai = c4
		goto a
	}
	mq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	eD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if mq <= eD {
		goto bw
	}
	if eD <= mq>>1 {
		goto bw
	}
	mr = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < mr {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = mr + 1
eT:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = eD + 1
	vL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(vL+eD<<2))) = W
eU:
	gW = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ms = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < ms {
		goto bx
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(gW))) = mt
	if mt != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	goto r
eP:
	me = 0
	mf = m.Env.PyObject_IsTrue(m, a0)
	a = m.M
	if mf < me {
		p0 = me
		goto bf
	}
	vy = *(*int32)(unsafe.Add(a, uint32(b)+172))
	eC = vy
	mg = base.B2i32(mf == 0)
	goto eQ
eV:
	mn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ml != 0 {
		goto eW
	}
	mo = mn
eX:
	vK = m.Env.PyLong_FromLong(m, mo+-1)
	a = m.M
	W = vK
	goto v
eR:
	vH = m.G25
	if mj != vH {
		goto eY
	}
	z8 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	vI = m.Env.PyFloat_FromDouble(m, base.F64_add(z8, float64(-1)))
	a = m.M
	W = vI
	goto v
eS:
	ml = gV & 2
	mm = int32(uint32(gV) >> 3)
	if mm == 1 {
		goto eV
	}
	if mm != 2 {
		goto eZ
	}
	z3 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	z4 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	sV = z3<<30 | z4
	if ml != 0 {
		goto e0
	}
	sW = sV
e1:
	vC = m.Env.PyLong_FromLongLong(m, sW+-1)
	a = m.M
	W = vC
	goto v
eZ:
	vD = m.G27
	vE = *(*int32)(unsafe.Add(a, uint32(vD)+48))
	vF = *(*int32)(unsafe.Add(a, uint32(vE)+4))
	vG = m.T0[vF].(func(*base.Module, int32, int32) int32)(m, d, mk)
	a = m.M
	W = vG
	goto v
e0:
	sW = 0 - sV
	goto e1
eY:
	vJ = m.Env.PyNumber_Subtract(m, d, mk)
	a = m.M
	W = vJ
	goto v
eW:
	mo = 0 - mn
	goto eX
bw:
	vM = m.Env.PyList_Append(m, e, W)
	a = m.M
	if vM == -1 {
		ah = mp
		ai = c4
		goto a
	}
	goto eU
d6:
	eG = gY
	ce = 0
	gZ = gY<<2 + -4
e2:
	vO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eG <= vO {
		goto e3
	}
	H = ce
	goto bd
e4:
	cf = 0
	fs = c
	ft = 112
	fu = n
	fv = h
	fw = k
	fx = C
	fy = D
	fz = l
	fA = e
	fB = F
	fC = G
	fD = bN
	fE = g0
	fF = cf
	fG = cf
	fH = cf
	fI = cf
	fJ = cf
	fK = cf
	fL = e
	goto x
e3:
	vP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(vP+gZ)))
	mA = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < mA {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = mA + 1
e5:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bN
	if ce == 0 {
		goto ap
	}
	mB = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < mB {
		goto ap
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = mC
	if mC != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
ap:
	g0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = g0
	vQ = m.Env.PyObject_DelItem(m, c, bN)
	a = m.M
	if vQ < g0 {
		goto e4
	}
	if eG < 2 {
		H = bN
		goto bd
	}
	eG = eG + -1
	ce = bN
	gZ = gZ + -4
	goto e2
d7:
	g1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g1 {
		mH = g1
		goto e6
	}
	mG = g1 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = mG
	mH = mG
e6:
	vR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= vR {
		goto e7
	}
	g2 = 0
	eT = C
	a7 = D
	a8 = g2
	eU = g2
	h8 = mH
	a9 = g2
e8:
	if 1073741823 < h8 {
		goto by
	}
	oN = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = oN
	if oN != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
by:
	h9 = 0
	L = m.Env.PyList_New(m, h9)
	a = m.M
	if L != 0 {
		goto e9
	}
	eV = 0
	bo = c
	bp = 139
	bq = n
	br = h
	bs = k
	bt = eT
	bu = a7
	bv = l
	bw = e
	bx = F
	by = G
	bz = H
	bA = i
	bB = a8
	bC = eU
	bD = a9
	bE = eV
	bF = eV
	bG = eV
	Z = h9
	aa = eV
	goto g
w:
	pZ = 0
	fs = c
	ft = dj
	fu = n
	fv = h
	fw = k
	fx = dk
	fy = dl
	fz = l
	fA = e
	fB = F
	fC = G
	fD = H
	fE = i
	fF = dm
	fG = dn
	fH = bR
	fI = do
	fJ = pZ
	fK = pZ
	fL = c
	goto x
k:
	dj = cm
	dk = bO
	dl = bP
	dm = bQ
	dn = p
	do = cn
	goto w
aq:
	pW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < pW {
		goto bz
	}
	pX = pW + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = pX
	if pX != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bz:
	pY = 0
	yx = Fn2165(m)
	a = m.M
	if yx != 0 {
		cm = eH
		cn = pY
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = iB
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = iC
	yy = m.G1
	yz = m.G34
	yA = *(*int32)(unsafe.Add(a, uint32(yz)))
	yB = m.Env.PyErr_Format(m, yA, yy+55460, b+128)
	a = m.M
	cm = eH
	cn = pY
	goto k
bA:
	dj = 124
	dk = q
	dl = f
	dm = u
	dn = cg
	do = hq
	goto w
e7:
	c5 = 0
	bO = C
	bP = D
	bQ = c5
	p = c5
	mI = c5
	g3 = c5
	bR = c5
fa:
	vS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = *(*int32)(unsafe.Add(a, uint32(vS+g3)))
	mJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < mJ {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = mJ + 1
fb:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = I
	mK = *(*int32)(unsafe.Add(a, uint32(I)+4))
	vT = m.G13
	if mK == vT {
		goto fc
	}
	vU = m.G11
	if mK != vU {
		goto fd
	}
	mL = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if mL != 3 {
		c6 = mL
		goto bB
	}
	mM = *(*int32)(unsafe.Add(a, uint32(I)+12))
	g4 = *(*int32)(unsafe.Add(a, uint32(mM)))
	mN = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < mN {
		g5 = mM
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(g4))) = mN + 1
	vV = *(*int32)(unsafe.Add(a, uint32(I)+12))
	g5 = vV
fe:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = g4
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)+4))
	mO = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < mO {
		mP = g5
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(g6))) = mO + 1
	vW = *(*int32)(unsafe.Add(a, uint32(I)+12))
	mP = vW
ff:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(mP)+8))
	mQ = *(*int32)(unsafe.Add(a, uint32(g7)))
	if mQ <= 1073741823 {
		hc = g7
		mY = mQ
		goto bC
	}
	hd = g7
bD:
	he = *(*int32)(unsafe.Add(a, uint32(b)+164))
	mZ = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < mZ {
		goto bE
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(he))) = m0
	if m0 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, he)
	a = m.M
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	q = hd
ar:
	u = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bQ == 0 {
		goto as
	}
	na = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < na {
		goto as
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = nb
	if nb != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
as:
	nc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = nc
	f = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bP == nc {
		goto at
	}
	nd = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < nd {
		goto at
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = ne
	if ne != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
at:
	nf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = nf
	if bO == nf {
		goto au
	}
	ng = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ng {
		goto au
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = nh
	if nh != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
au:
	wa = m.G5
	if f != wa {
		goto fg
	}
	hg = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hg
	ni = 121
	nj = 0
	wb = m.G5
	if hg != 0 {
		goto fh
	}
	dj = ni
	dk = q
	dl = wb
	dm = u
	dn = p
	do = nj
	goto w
fi:
	xM = *(*int32)(unsafe.Add(a, uint32(c)))
	eT = q
	a7 = f
	a8 = eQ
	eU = eR
	h8 = xM
	a9 = eS
	goto e8
fd:
	eH = 118
	J = m.Env.PyObject_GetIter(m, I)
	a = m.M
	if J != 0 {
		goto fj
	}
	cm = eH
	cn = 0
	goto k
bC:
	*(*int32)(unsafe.Add(a, uint32(hc))) = mY + 1
	hd = hc
	goto bD
fk:
	g9 = *(*int32)(unsafe.Add(a, uint32(I)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = g9
	mV = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < mV {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(g9))) = mV + 1
fl:
	ha = *(*int32)(unsafe.Add(a, uint32(I)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ha
	mW = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < mW {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(ha))) = mW + 1
fm:
	hb = *(*int32)(unsafe.Add(a, uint32(I)+24))
	mX = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741824 <= mX {
		hd = hb
		goto bD
	}
	hc = hb
	mY = mX
	goto bC
bB:
	if c6 < 4 {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 3
	vX = m.G1
	vY = m.G34
	vZ = *(*int32)(unsafe.Add(a, uint32(vY)))
	v0 = m.Env.PyErr_Format(m, vZ, vX+106415, b+96)
	a = m.M
	cm = 118
	cn = 0
	goto k
fc:
	mR = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if mR == 3 {
		goto fk
	}
	c6 = mR
	goto bB
fn:
	g8 = 0
	mS = 118
	if c6 < g8 {
		cm = mS
		cn = g8
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c6
	mT = m.G1
	if c6 == 1 {
		goto fo
	}
	mU = 29040
fp:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = mT + mU
	v1 = m.G34
	v2 = *(*int32)(unsafe.Add(a, uint32(v1)))
	v3 = m.Env.PyErr_Format(m, v2, mT+55460, b+112)
	a = m.M
	cm = mS
	cn = g8
	goto k
fo:
	mU = 106951
	goto fp
fj:
	hf = *(*int32)(unsafe.Add(a, uint32(b)+164))
	m1 = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < m1 {
		goto bF
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(hf))) = m2
	if m2 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, hf)
	a = m.M
bF:
	m3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = m3
	v4 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(v4)+112))
	m4 = m.T0[eI].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = m4
	v5 = m.G1
	if m4 == 0 {
		iB = m3
		iC = v5 + 29040
		goto aq
	}
	m5 = m.T0[eI].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = m5
	v6 = m.G1
	if m5 == 0 {
		iB = 1
		iC = v6 + 106951
		goto aq
	}
	v7 = m.G1
	c7 = m.T0[eI].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if c7 == 0 {
		iB = 2
		iC = v7 + 29040
		goto aq
	}
	m6 = 0
	v8 = m.T0[eI].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	v9 = Fn2166(m, v8, 3)
	a = m.M
	if !(m6 <= v9) {
		m7 = 0
		au = c
		av = eH
		aw = n
		ax = h
		ay = k
		az = bO
		aA = bP
		aB = l
		aC = e
		aD = F
		aE = G
		aF = H
		aG = i
		aH = bQ
		aI = p
		aJ = bR
		aK = m6
		aL = m7
		aM = m7
		aN = c7
		aO = J
		aP = c
		goto i
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < m8 {
		q = c7
		goto ar
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = m9
	if m9 != 0 {
		q = c7
		goto ar
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	q = c7
	goto ar
av:
	*(*int32)(unsafe.Add(a, uint32(h7))) = 0
	oM = mI + 1
	xL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if oM < xL {
		bO = q
		bP = f
		bQ = eQ
		p = eR
		mI = oM
		g3 = g3 + 4
		bR = eS
		goto fa
	}
	goto fi
fg:
	wg = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[95])))
	if f == no {
		goto fq
	}
	wh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	wi = m.G33
	if wh != wi {
		goto fr
	}
	wj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if wj != 1 {
		goto fs
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	hk = c8 & 32
	np = int32(uint32(c8)>>2) & 7
	if np == 1 {
		goto ft
	}
	if np != 2 {
		goto fu
	}
	if hk == 0 {
		goto fv
	}
	if c8&64 != 0 {
		goto fw
	}
	nq = 28
fx:
	wk = int32(*(*uint16)(unsafe.Add(a, uint32(f+nq))))
	c9 = wk
G:
	if c9 == 113 {
		nu = 1
		goto fy
	}
fs:
	nu = 0
fy:
	nx = nu
fz:
	if nx == 0 {
		goto fA
	}
fq:
	wt = m.G1
	wu = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[96])))
	a1 = Fn2062(m, wu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a1
	hl = 123
	hm = 0
	if a1 == hm {
		a3 = hl
		a4 = hm
		goto f
	}
	wv = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(wv)+uint32(_consts[97])))
	ww = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	nz = *(*int32)(unsafe.Add(a, uint32(ww)+72))
	if nz == 0 {
		goto fB
	}
	wx = m.T0[nz].(func(*base.Module, int32, int32) int32)(m, a1, ny)
	a = m.M
	hn = wx
fC:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hn
	if hn == 0 {
		a3 = hl
		a4 = hm
		goto f
	}
	nA = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < nA {
		goto bG
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = nB
	if nB != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	nC = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < nC {
		goto fD
	}
	*(*int32)(unsafe.Add(a, uint32(eJ))) = nC + 1
fD:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eJ
	wz = m.G1
	wA = *(*int32)(unsafe.Add(a, uint32(wz)+uint32(_consts[98])))
	wB = m.Env.PyObject_VectorcallMethod(m, wA, b+140, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = wB
	Fn2049(m, eJ)
	a = m.M
	ho = *(*int32)(unsafe.Add(a, uint32(b)+172))
	nD = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < nD {
		goto bH
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(ho))) = nE
	if nE != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, ho)
	a = m.M
bH:
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hp
	cg = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if cg == hp {
		a3 = hl
		a4 = hp
		goto f
	}
	Fn2049(m, p)
	a = m.M
	hq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hq
	hr = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hr
	if hr == hq {
		goto bA
	}
	nF = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < nF {
		hs = hr
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = nF + 1
	wC = *(*int32)(unsafe.Add(a, uint32(b)+164))
	hs = wC
fE:
	*(*int32)(unsafe.Add(a, uint32(hs)+16)) = cg
	nG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < nG {
		ht = hs
		goto fF
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = nG + 1
	wD = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ht = wD
fF:
	*(*int32)(unsafe.Add(a, uint32(ht)+20)) = q
	wE = Fn2171(m, i, ht)
	a = m.M
	if wE == -1 {
		goto bA
	}
	hu = *(*int32)(unsafe.Add(a, uint32(b)+164))
	nH = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < nH {
		goto bI
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(hu))) = nI
	if nI != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, hu)
	a = m.M
bI:
	eQ = u
	eR = cg
	h7 = b + 164
	eS = bR
	goto av
fh:
	nk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < nk {
		hh = hg
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = nk + 1
	wc = *(*int32)(unsafe.Add(a, uint32(b)+164))
	hh = wc
fG:
	*(*int32)(unsafe.Add(a, uint32(hh)+16)) = u
	nl = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < nl {
		hi = hh
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = nl + 1
	wd = *(*int32)(unsafe.Add(a, uint32(b)+164))
	hi = wd
fH:
	*(*int32)(unsafe.Add(a, uint32(hi)+20)) = q
	we = Fn2171(m, i, hi)
	a = m.M
	wf = m.G5
	if we == -1 {
		dj = ni
		dk = q
		dl = wf
		dm = u
		dn = p
		do = nj
		goto w
	}
	hj = *(*int32)(unsafe.Add(a, uint32(b)+164))
	nm = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < nm {
		goto bJ
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(hj))) = nn
	if nn != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, hj)
	a = m.M
bJ:
	eQ = u
	eR = p
	h7 = b + 164
	eS = bR
	goto av
aw:
	cp = c
	cq = hY
	cr = n
	cs = h
	ct = k
	cu = q
	cv = f
	cw = l
	cx = e
	cy = F
	cz = G
	cA = H
	cB = i
	cC = hZ
	cD = h0
	cE = h1
	cF = h2
	cG = h3
	cH = h4
	cI = h5
	cJ = h6
	cK = c
	goto o
bK:
	hX = 0
	hY = 126
	hZ = u
	h0 = p
	h1 = bR
	h2 = hX
	h3 = hX
	h4 = hX
	h5 = oK
	h6 = oL
	goto aw
bL:
	oK = 0
	oL = hw
	goto bK
bM:
	hW = 0
	hY = 128
	hZ = u
	h0 = p
	h1 = ch
	h2 = hW
	h3 = hW
	h4 = hW
	h5 = oI
	h6 = oJ
	goto aw
bN:
	oI = 0
	oJ = hw
	goto bM
bO:
	oI = hz
	oJ = 0
	goto bM
b:
	xI = *(*int32)(unsafe.Add(a, uint32(b)+160))
	xJ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	xK = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn2180(m, ci, xI, xJ, xK)
	a = m.M
	hV = 0
	hY = ae
	hZ = eM
	h0 = af
	h1 = ch
	h2 = hV
	h3 = hV
	h4 = hV
	h5 = ag
	h6 = hw
	goto aw
ax:
	xr = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn2049(m, xr)
	a = m.M
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bT
	Fn2049(m, hO)
	a = m.M
	Fn2049(m, hP)
	a = m.M
	Fn2049(m, bT)
	a = m.M
	xs = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn2049(m, xs)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(ci)+88))
	*(*int32)(unsafe.Add(a, uint32(ci)+88)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dc
	if dc == bT {
		goto ay
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hQ
	oo = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if 1073741823 < oo {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(hQ))) = oo + 1
fI:
	eP = *(*int32)(unsafe.Add(a, uint32(dc)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eP
	if eP == 0 {
		goto ay
	}
	op = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < op {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(eP))) = op + 1
ay:
	oq = 131
	xt = m.G1
	xu = *(*int32)(unsafe.Add(a, uint32(xt)+uint32(_consts[99])))
	a5 = Fn2062(m, xu)
	a = m.M
	if a5 == 0 {
		ae = oq
		af = p
		ag = bT
		goto b
	}
	xv = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(xv)+uint32(_consts[100])))
	xw = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	os = *(*int32)(unsafe.Add(a, uint32(xw)+72))
	if os == 0 {
		goto fJ
	}
	xx = m.T0[os].(func(*base.Module, int32, int32) int32)(m, a5, or)
	a = m.M
	cj = xx
fK:
	if cj != 0 {
		goto fL
	}
	ae = oq
	af = p
	ag = a5
	goto b
f:
	dj = a3
	dk = q
	dl = f
	dm = u
	dn = p
	do = a4
	goto w
fA:
	wF = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(wF)+uint32(_consts[101])))
	if f == nJ {
		goto fM
	}
	wG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	wH = m.G33
	if wG != wH {
		goto fN
	}
	wI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if wI != 1 {
		goto fO
	}
	da = *(*int32)(unsafe.Add(a, uint32(f)+16))
	hv = da & 32
	nK = int32(uint32(da)>>2) & 7
	if nK == 1 {
		goto fP
	}
	if nK != 2 {
		goto fQ
	}
	if hv == 0 {
		goto fR
	}
	if da&64 != 0 {
		goto fS
	}
	nL = 28
fT:
	wJ = int32(*(*uint16)(unsafe.Add(a, uint32(f+nL))))
	db = wJ
H:
	if db == 98 {
		nP = 1
		goto fU
	}
fO:
	nP = 0
fU:
	nS = nP
fV:
	if nS == 0 {
		goto fW
	}
fM:
	hw = 0
	nT = m.Env.PyObject_Size(m, u)
	a = m.M
	if nT == -1 {
		goto bL
	}
	eK = m.Env.PyLong_FromSsize_t(m, nT&3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eK
	if eK == 0 {
		goto bL
	}
	wS = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	wT = m.G27
	if wS == wT {
		ch = eK
		goto bP
	}
	nU = 0
	wU = Fn2174(m, b+164)
	a = m.M
	if nU <= wU {
		goto fX
	}
	oK = nU
	oL = 0
	goto bK
fr:
	nv = 0
	ws = m.Env.PyObject_RichCompare(m, f, no, int32(2))
	a = m.M
	nw = Fn2173(m, ws)
	a = m.M
	if nv <= nw {
		nx = nw
		goto fz
	}
	a3 = 122
	a4 = nv
	goto f
fu:
	if hk == 0 {
		goto fY
	}
	if c8&64 != 0 {
		goto fZ
	}
	ns = 28
f0:
	nt = f + ns
f1:
	wr = *(*int32)(unsafe.Add(a, uint32(nt)))
	c9 = wr
	goto G
fv:
	wo = *(*int32)(unsafe.Add(a, uint32(f)+28))
	wp = int32(*(*uint16)(unsafe.Add(a, uint32(wo))))
	c9 = wp
	goto G
ft:
	if hk == 0 {
		goto f2
	}
	if c8&64 != 0 {
		goto f3
	}
	nr = 28
f4:
	wl = int32(*(*uint8)(unsafe.Add(a, uint32(f+nr))))
	c9 = wl
	goto G
fw:
	nq = 20
	goto fx
f2:
	wm = *(*int32)(unsafe.Add(a, uint32(f)+28))
	wn = int32(*(*uint8)(unsafe.Add(a, uint32(wm))))
	c9 = wn
	goto G
f3:
	nr = 20
	goto f4
fY:
	wq = *(*int32)(unsafe.Add(a, uint32(f)+28))
	nt = wq
	goto f1
fZ:
	ns = 20
	goto f0
fB:
	wy = m.Env.PyObject_GetAttr(m, a1, ny)
	a = m.M
	hn = wy
	goto fC
fW:
	hI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hI
	xm = m.G1
	xn = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[102])))
	hJ = m.Env.PyNumber_Add(m, xn, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hJ
	hK = 136
	if hJ == hI {
		a3 = hK
		a4 = hI
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = hJ
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eO
	xo = m.G12
	xp = *(*int32)(unsafe.Add(a, uint32(xo)))
	xq = Fn2063(m, xp, b+144, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = xq
	Fn2049(m, eO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eO
	hL = *(*int32)(unsafe.Add(a, uint32(b)+164))
	oi = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < oi {
		goto bQ
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(hL))) = oj
	if oj != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, hL)
	a = m.M
bQ:
	ok = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ok
	ol = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ol == ok {
		a3 = hK
		a4 = eO
		goto f
	}
	hM = 0
	Fn2104(m, ol, hM, hM)
	a = m.M
	hN = *(*int32)(unsafe.Add(a, uint32(b)+172))
	om = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < om {
		goto bR
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(hN))) = on
	if on != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, hN)
	a = m.M
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	a3 = hK
	a4 = hM
	goto f
fN:
	nQ = 0
	wR = m.Env.PyObject_RichCompare(m, f, nJ, int32(2))
	a = m.M
	nR = Fn2173(m, wR)
	a = m.M
	if nQ <= nR {
		nS = nR
		goto fV
	}
	a3 = 125
	a4 = nQ
	goto f
fQ:
	if hv == 0 {
		goto f5
	}
	if da&64 != 0 {
		goto f6
	}
	nN = 28
f7:
	nO = f + nN
f8:
	wQ = *(*int32)(unsafe.Add(a, uint32(nO)))
	db = wQ
	goto H
fR:
	wN = *(*int32)(unsafe.Add(a, uint32(f)+28))
	wO = int32(*(*uint16)(unsafe.Add(a, uint32(wN))))
	db = wO
	goto H
fP:
	if hv == 0 {
		goto f9
	}
	if da&64 != 0 {
		goto ga
	}
	nM = 28
gb:
	wK = int32(*(*uint8)(unsafe.Add(a, uint32(f+nM))))
	db = wK
	goto H
fS:
	nL = 20
	goto fT
f9:
	wL = *(*int32)(unsafe.Add(a, uint32(f)+28))
	wM = int32(*(*uint8)(unsafe.Add(a, uint32(wL))))
	db = wM
	goto H
ga:
	nM = 20
	goto gb
f5:
	wP = *(*int32)(unsafe.Add(a, uint32(f)+28))
	nO = wP
	goto f8
f6:
	nN = 20
	goto f7
bP:
	Fn2049(m, bR)
	a = m.M
	nV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = nV
	wW = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+8)))
	if wW&1 == nV {
		goto gc
	}
	eM = u
gd:
	ci = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn2178(m, ci, b+160, b+156, b+152)
	a = m.M
	w4 = m.G1
	w5 = *(*int32)(unsafe.Add(a, uint32(w4)+uint32(_consts[96])))
	a2 = Fn2062(m, w5)
	a = m.M
	if a2 != 0 {
		goto ge
	}
	w6 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	hO = 0
	hP = w6
	goto ax
fX:
	wV = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ch = wV
	goto bP
gc:
	wX = m.G1
	wY = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[103])))
	eL = Fn2175(m, wY, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eL
	if eL == 0 {
		goto bN
	}
	wZ = m.G5
	if eL != wZ {
		goto gf
	}
	hx = 2147483647
bS:
	hy = *(*int32)(unsafe.Add(a, uint32(b)+164))
	nX = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < nX {
		goto bT
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(hy))) = nY
	if nY != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, hy)
	a = m.M
bT:
	hz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hz
	w1 = m.G1
	w2 = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[104])))
	hA = Fn2177(m, w2, hx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hA
	if hA == hz {
		goto bO
	}
	nZ = m.Env.PyNumber_InPlaceAdd(m, u, hA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = nZ
	if nZ == 0 {
		goto bO
	}
	hB = *(*int32)(unsafe.Add(a, uint32(b)+164))
	n0 = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < n0 {
		goto bU
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(hB))) = n1
	if n1 != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, hB)
	a = m.M
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	w3 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	n2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < n2 {
		goto bV
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = n3
	if n3 != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	eM = w3
	goto gd
gf:
	nW = Fn2176(m, eL)
	a = m.M
	if nW != -1 {
		hx = nW
		goto bS
	}
	w0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if w0 != 0 {
		goto bN
	}
	hx = -1
	goto bS
ge:
	w7 = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(w7)+uint32(_consts[105])))
	w8 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	n5 = *(*int32)(unsafe.Add(a, uint32(w8)+72))
	if n5 == 0 {
		goto gg
	}
	w9 = m.T0[n5].(func(*base.Module, int32, int32) int32)(m, a2, n4)
	a = m.M
	ap = w9
gh:
	if ap != 0 {
		goto gi
	}
	hO = a2
	hP = 0
	goto ax
gg:
	xa = m.Env.PyObject_GetAttr(m, a2, n4)
	a = m.M
	ap = xa
	goto gh
gi:
	n6 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < n6 {
		goto bW
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = n7
	if n7 != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ap
	n8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < n8 {
		n9 = ap
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = n8 + 1
	xb = *(*int32)(unsafe.Add(a, uint32(b)+164))
	n9 = xb
gj:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = n9
	xc = m.G1
	xd = *(*int32)(unsafe.Add(a, uint32(xc)+uint32(_consts[106])))
	oa = 0
	xe = m.Env.PyObject_VectorcallMethod(m, xd, b+140, int32(-2147483646), oa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = xe
	xf = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn2049(m, xf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = oa
	ob = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ob {
		goto bX
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = oc
	if oc != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bX:
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eN
	bS = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bS == eN {
		hO = eN
		hP = eN
		goto ax
	}
	Fn2049(m, p)
	a = m.M
	hC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hC
	hD = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hD
	od = 134
	if hD == 0 {
		ae = od
		af = bS
		ag = hC
		goto b
	}
	oe = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < oe {
		hE = hD
		goto gk
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = oe + 1
	xg = *(*int32)(unsafe.Add(a, uint32(b)+172))
	hE = xg
gk:
	*(*int32)(unsafe.Add(a, uint32(hE)+16)) = bS
	of = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < of {
		hF = hE
		goto gl
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = of + 1
	xh = *(*int32)(unsafe.Add(a, uint32(b)+172))
	hF = xh
gl:
	*(*int32)(unsafe.Add(a, uint32(hF)+20)) = q
	xi = Fn2171(m, i, hF)
	a = m.M
	if xi == -1 {
		ae = od
		af = bS
		ag = hC
		goto b
	}
	hG = *(*int32)(unsafe.Add(a, uint32(b)+172))
	og = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < og {
		goto bY
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(hG))) = oh
	if oh != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, hG)
	a = m.M
bY:
	hH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hH
	xj = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn2049(m, xj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = hH
	xk = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn2049(m, xk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hH
	xl = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn2049(m, xl)
	a = m.M
	eQ = eM
	eR = bS
	h7 = b + 152
	eS = ch
	goto av
fJ:
	xy = m.Env.PyObject_GetAttr(m, a5, or)
	a = m.M
	cj = xy
	goto fK
fL:
	ot = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ot {
		goto bZ
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ou
	if ou != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bZ:
	xz = *(*int32)(unsafe.Add(a, uint32(b)+172))
	xA = Fn2093(m, xz, cj)
	a = m.M
	ov = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ov {
		goto b0
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = ow
	if ow != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
b0:
	xB = *(*int32)(unsafe.Add(a, uint32(b)+172))
	xC = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn2094(m, ci, xB, dc, xC)
	a = m.M
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dd
	if xA == 0 {
		ae = 130
		af = p
		ag = dd
		goto b
	}
	hR = m.G1
	Fn2071(m, hR+44083, 130, hR+2406)
	a = m.M
	Fn2179(m, ci, b+164, b+168, b+172)
	a = m.M
	de = 132
	xD = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[107])))
	a6 = Fn2062(m, xD)
	a = m.M
	if a6 == 0 {
		ae = de
		af = p
		ag = dd
		goto b
	}
	xE = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	xF = m.G32
	if xE == xF {
		goto gm
	}
	oB = -2147483647
	oC = k0
	hU = 0
	df = a6
gn:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hU
	xG = m.G1
	xH = *(*int32)(unsafe.Add(a, uint32(xG)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = xH
	dg = Fn2063(m, df, oC, oB)
	a = m.M
	Fn2049(m, hU)
	a = m.M
	oD = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < oD {
		goto b1
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = oE
	if oE != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
b1:
	dh = 0
	if dg == dh {
		ae = de
		af = p
		ag = dh
		goto b
	}
	oF = 0
	Fn2104(m, dg, oF, oF)
	a = m.M
	oG = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < oG {
		ae = de
		af = p
		ag = dh
		goto b
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = oH
	if oH != 0 {
		ae = de
		af = p
		ag = dh
		goto b
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
	ae = de
	af = p
	ag = dh
	goto b
gm:
	hS = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	hT = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	ox = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < ox {
		goto gp
	}
	*(*int32)(unsafe.Add(a, uint32(hT))) = ox + 1
gp:
	oy = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741823 < oy {
		goto gq
	}
	*(*int32)(unsafe.Add(a, uint32(hS))) = oy + 1
gq:
	oz = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < oz {
		goto b2
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = oA
	if oA != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
b2:
	oB = 2
	oC = b + 140
	hU = hT
	df = hS
	goto gn
e9:
	xN = m.G5
	eW = *(*int32)(unsafe.Add(a, uint32(xN)))
	if 1073741823 < eW {
		goto b3
	}
	xO = m.G5
	*(*int32)(unsafe.Add(a, uint32(xO))) = eW + 1
	if eW == 1073741823 {
		goto b3
	}
	xP = m.G5
	*(*int32)(unsafe.Add(a, uint32(xP))) = eW + 2
b3:
	ia = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ia {
		oP = ia
		goto gr
	}
	oO = ia + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = oO
	oP = oO
gr:
	xQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	oQ = m.G5
	if 1 <= xQ {
		goto gs
	}
	b0 = oQ
	e2 = eT
	e3 = eU
	b1 = oQ
	iA = oP
gt:
	if 1073741823 < iA {
		goto b4
	}
	pP = iA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = pP
	if pP != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
b4:
	bc = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bc != 0 {
		goto gu
	}
	bo = c
	bp = 155
	bq = n
	br = h
	bs = k
	bt = e2
	bu = a7
	bv = l
	bw = e
	bx = F
	by = G
	bz = H
	bA = i
	bB = a8
	bC = e3
	bD = a9
	bE = L
	bF = b1
	bG = b0
	Z = h9
	aa = 0
	goto g
l:
	au = c
	av = ck
	aw = n
	ax = h
	ay = k
	az = eX
	aA = a7
	aB = l
	aC = e
	aD = F
	aE = G
	aF = H
	aG = i
	aH = a8
	aI = eY
	aJ = a9
	aK = L
	aL = r
	aM = v
	aN = cl
	aO = 0
	aP = i
	goto i
gs:
	oR = 0
	oS = m.G5
	v = oS
	eX = eT
	eY = eU
	oT = oR
	r = oS
	ib = oR
gv:
	xR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	X = *(*int32)(unsafe.Add(a, uint32(xR+ib)))
	oU = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < oU {
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = oU + 1
gw:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = X
	oV = *(*int32)(unsafe.Add(a, uint32(X)+4))
	xS = m.G13
	if oV == xS {
		goto gx
	}
	xT = m.G11
	if oV != xT {
		goto gy
	}
	oW = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if oW != 2 {
		di = oW
		goto b5
	}
	oX = *(*int32)(unsafe.Add(a, uint32(X)+12))
	ic = *(*int32)(unsafe.Add(a, uint32(oX)))
	oY = *(*int32)(unsafe.Add(a, uint32(ic)))
	if 1073741823 < oY {
		oZ = oX
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(ic))) = oY + 1
	xU = *(*int32)(unsafe.Add(a, uint32(X)+12))
	oZ = xU
gz:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(oZ)+4))
	o0 = *(*int32)(unsafe.Add(a, uint32(id)))
	if 1073741823 < o0 {
		goto gA
	}
	*(*int32)(unsafe.Add(a, uint32(id))) = o0 + 1
gA:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = id
b6:
	ii = *(*int32)(unsafe.Add(a, uint32(b)+172))
	o7 = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < o7 {
		goto b7
	}
	o8 = o7 + -1
	*(*int32)(unsafe.Add(a, uint32(ii))) = o8
	if o8 != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, ii)
	a = m.M
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
az:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn2049(m, eY)
	a = m.M
	ph = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ph
	s = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn2049(m, eX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ph
	x6 = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	x7 = int32(*(*uint8)(unsafe.Add(a, uint32(x6)+87)))
	if x7&16 != 0 {
		goto gB
	}
	o = bU
gC:
	yc = m.G5
	if r != yc {
		goto gD
	}
	pl = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < pl {
		goto gE
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = pl + 1
gE:
	yd = m.G5
	pm = *(*int32)(unsafe.Add(a, uint32(yd)))
	if 1073741823 < pm {
		goto b8
	}
	ye = m.G5
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(ye))) = pn
	if pn != 0 {
		goto b8
	}
	yf = m.G5
	m.Env.X_Py_Dealloc(m, yf)
	a = m.M
b8:
	po = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < po {
		goto gF
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = po + 1
gF:
	pp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < pp {
		ba = s
		bb = o
		goto m
	}
	pq = pp + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = pq
	if pq != 0 {
		ba = s
		bb = o
		goto m
	}
gG:
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	ba = s
	bb = o
m:
	pO = oT + 1
	yu = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if pO < yu {
		v = ba
		eX = s
		eY = o
		oT = pO
		r = bb
		ib = ib + 4
		goto gv
	}
	yv = *(*int32)(unsafe.Add(a, uint32(i)))
	b0 = ba
	e2 = s
	e3 = o
	b1 = bb
	iA = yv
	goto gt
b9:
	cp = c
	cq = 148
	cr = n
	cs = h
	ct = k
	cu = s
	cv = a7
	cw = l
	cx = e
	cy = F
	cz = G
	cA = H
	cB = i
	cC = a8
	cD = o
	cE = a9
	cF = L
	cG = r
	cH = v
	cI = 0
	cJ = ps
	cK = i
	goto o
j:
	au = c
	av = bV
	aw = n
	ax = h
	ay = k
	az = bW
	aA = a7
	aB = l
	aC = e
	aD = F
	aE = G
	aF = H
	aG = i
	aH = a8
	aI = bX
	aJ = a9
	aK = L
	aL = r
	aM = bY
	aN = 0
	aO = bZ
	aP = i
	goto i
gH:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = pc
	pM = m.G1
	if im != 0 {
		goto gI
	}
	pN = 29040
gJ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = pM + pN
	yr = m.G34
	ys = *(*int32)(unsafe.Add(a, uint32(yr)))
	yt = m.Env.PyErr_Format(m, ys, pM+55460, b+80)
	a = m.M
	ck = eZ
	cl = in
	goto l
gy:
	eZ = 141
	N = m.Env.PyObject_GetIter(m, X)
	a = m.M
	if N != 0 {
		goto gK
	}
	ck = eZ
	cl = 0
	goto l
gL:
	ig = *(*int32)(unsafe.Add(a, uint32(X)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ig
	o5 = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < o5 {
		goto gM
	}
	*(*int32)(unsafe.Add(a, uint32(ig))) = o5 + 1
gM:
	ih = *(*int32)(unsafe.Add(a, uint32(X)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ih
	o6 = *(*int32)(unsafe.Add(a, uint32(ih)))
	if 1073741823 < o6 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(ih))) = o6 + 1
	goto b6
b5:
	if di < 3 {
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	xV = m.G1
	xW = m.G34
	xX = *(*int32)(unsafe.Add(a, uint32(xW)))
	xY = m.Env.PyErr_Format(m, xX, xV+106415, b+48)
	a = m.M
	ck = 141
	cl = 0
	goto l
gx:
	o1 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if o1 == 2 {
		goto gL
	}
	di = o1
	goto b5
gN:
	ie = 0
	o2 = 141
	if di < ie {
		ck = o2
		cl = ie
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = di
	o3 = m.G1
	if di == 1 {
		goto gO
	}
	o4 = 29040
gP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o3 + o4
	xZ = m.G34
	x0 = *(*int32)(unsafe.Add(a, uint32(xZ)))
	x1 = m.Env.PyErr_Format(m, x0, o3+55460, b+64)
	a = m.M
	ck = o2
	cl = ie
	goto l
gO:
	o4 = 106951
	goto gP
gK:
	ij = *(*int32)(unsafe.Add(a, uint32(b)+172))
	o9 = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < o9 {
		goto ca
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(ij))) = pa
	if pa != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, ij)
	a = m.M
ca:
	ik = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ik
	x2 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	il = *(*int32)(unsafe.Add(a, uint32(x2)+112))
	im = m.T0[il].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = im
	if im == ik {
		pc = ik
		goto gQ
	}
	pb = m.T0[il].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = pb
	if pb != 0 {
		goto gR
	}
	pc = 1
gQ:
	pd = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < pd {
		goto cb
	}
	pe = pd + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = pe
	if pe != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
cb:
	in = 0
	x3 = Fn2165(m)
	a = m.M
	if x3 == in {
		goto gH
	}
	ck = eZ
	cl = in
	goto l
gR:
	x4 = m.T0[il].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	x5 = Fn2166(m, x4, 2)
	a = m.M
	if !(0 <= x5) {
		bV = eZ
		bW = eX
		bX = eY
		bY = v
		bZ = N
		goto j
	}
	pf = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < pf {
		goto az
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = pg
	if pg != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto az
gB:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bU
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e0
	x8 = m.G1
	x9 = *(*int32)(unsafe.Add(a, uint32(x8)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = x9
	ya = m.G42
	yb = Fn2063(m, ya, b+144, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = yb
	Fn2049(m, e0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = e0
	pi = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if pi == 0 {
		bV = 143
		bW = s
		bX = bU
		bY = v
		bZ = e0
		goto j
	}
	pj = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < pj {
		goto cc
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = pk
	if pk != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	o = pi
	goto gC
gD:
	e1 = 0
	pr = Fn2181(m, s, v)
	a = m.M
	if !(e1 <= pr) {
		bV = 147
		bW = s
		bX = o
		bY = v
		bZ = e1
		goto j
	}
	if pr == 0 {
		goto gS
	}
	io = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = io
	ps = 0
	if io == ps {
		goto b9
	}
	pt = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < pt {
		ip = io
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = pt + 1
	yg = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ip = yg
gT:
	*(*int32)(unsafe.Add(a, uint32(ip)+16)) = r
	pu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < pu {
		iq = ip
		goto gU
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = pu + 1
	yh = *(*int32)(unsafe.Add(a, uint32(b)+172))
	iq = yh
gU:
	*(*int32)(unsafe.Add(a, uint32(iq)+20)) = v
	yi = Fn2171(m, L, iq)
	a = m.M
	if yi == -1 {
		goto b9
	}
	ir = *(*int32)(unsafe.Add(a, uint32(b)+172))
	pv = *(*int32)(unsafe.Add(a, uint32(ir)))
	if 1073741823 < pv {
		goto cd
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(ir))) = pw
	if pw != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, ir)
	a = m.M
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	px = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < px {
		goto gV
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = px + 1
gV:
	py = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < py {
		goto ce
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = pz
	if pz != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ce:
	pA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < pA {
		goto gW
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = pA + 1
gW:
	pB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < pB {
		ba = s
		bb = o
		goto m
	}
	pC = pB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = pC
	if pC == 0 {
		goto gG
	}
	ba = s
	bb = o
	goto m
gS:
	yj = m.G5
	if v != yj {
		goto gX
	}
	yk = m.G1
	yl = *(*int32)(unsafe.Add(a, uint32(yk)+uint32(_consts[110])))
	is = Fn2062(m, yl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = is
	it = 152
	ym = m.G5
	if is == 0 {
		bV = it
		bW = s
		bX = o
		bY = ym
		bZ = e1
		goto j
	}
	iu = 0
	iv = Fn2182(m, is, o, iu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = iv
	yn = m.G5
	if iv == iu {
		bV = it
		bW = s
		bX = o
		bY = yn
		bZ = iu
		goto j
	}
	iw = *(*int32)(unsafe.Add(a, uint32(b)+172))
	pD = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < pD {
		goto cf
	}
	pE = pD + -1
	*(*int32)(unsafe.Add(a, uint32(iw))) = pE
	if pE != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, iw)
	a = m.M
cf:
	ix = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ix
	pF = Fn2182(m, r, iv, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = pF
	yo = m.G5
	if pF == ix {
		bV = it
		bW = s
		bX = o
		bY = yo
		bZ = ix
		goto j
	}
	iy = *(*int32)(unsafe.Add(a, uint32(b)+168))
	pG = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < pG {
		goto cg
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(iy))) = pH
	if pH != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, iy)
	a = m.M
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	yp = *(*int32)(unsafe.Add(a, uint32(b)+172))
	pI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < pI {
		goto ch
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = pJ
	if pJ != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	yq = m.G5
	ba = yq
	bb = yp
	goto m
gX:
	iz = Fn2182(m, r, o, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = iz
	if iz == 0 {
		bV = 154
		bW = s
		bX = o
		bY = v
		bZ = e1
		goto j
	}
	pK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < pK {
		goto ci
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = pL
	if pL != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	ba = v
	bb = iz
	goto m
gI:
	pN = 106951
	goto gJ
gu:
	pQ = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < pQ {
		goto gY
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = pQ + 1
gY:
	*(*int32)(unsafe.Add(a, uint32(bc)+16)) = b1
	pR = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < pR {
		goto gZ
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = pR + 1
gZ:
	*(*int32)(unsafe.Add(a, uint32(bc)+20)) = b0
	yw = Fn2171(m, L, bc)
	a = m.M
	if yw == -1 {
		pS = 0
		au = c
		av = 155
		aw = n
		ax = h
		ay = k
		az = e2
		aA = a7
		aB = l
		aC = e
		aD = F
		aE = G
		aF = H
		aG = i
		aH = a8
		aI = e3
		aJ = a9
		aK = L
		aL = b1
		aM = b0
		aN = pS
		aO = pS
		aP = bc
		goto i
	}
	pT = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < pT {
		goto cj
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = pU
	if pU != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
cj:
	pV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < pV {
		goto g0
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = pV + 1
g0:
	dZ = b
	d0 = c
	d1 = n
	d2 = h
	d3 = k
	d4 = e2
	d5 = a7
	d6 = l
	d7 = e
	d8 = F
	d9 = G
	ea = H
	eb = i
	ec = a8
	ed = e3
	ee = a9
	ef = L
	eg = b1
	eh = b0
	ei = L
	goto cK
dS:
	p7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if p7 == 0 {
		goto ck
	}
	yE = m.G20
	yF = *(*int32)(unsafe.Add(a, uint32(yE)))
	yG = m.Env.PyErr_GivenExceptionMatches(m, p7, yF)
	a = m.M
	if yG != 0 {
		goto g1
	}
	p8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = p8
	dP = c
	dQ = 91
	dR = be
	dS = h
	dT = k
	dU = C
	dV = D
	dW = l
	dX = p8
	dY = B
	goto n
ck:
	iE = Fn2074(m, iD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = iE
	if iE != 0 {
		b2 = iE
		goto dU
	}
	dP = c
	dQ = 91
	dR = be
	dS = h
	dT = k
	dU = C
	dV = D
	dW = l
	dX = 0
	dY = B
	goto n
g1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ck
dV:
	yK = m.Env.PyObject_GetAttr(m, b2, p9)
	a = m.M
	iF = yK
	goto dW
dX:
	qc = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < qc {
		goto cl
	}
	qd = qc + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = qd
	if qd != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
cl:
	qe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = qe
	iG = *(*int32)(unsafe.Add(a, uint32(b)+172))
	yL = *(*int32)(unsafe.Add(a, uint32(iG)+4))
	yM = m.G32
	if yL != yM {
		bf = qe
		e7 = -2147483647
		e8 = k0
		goto aA
	}
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(iG)+12))
	qf = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < qf {
		goto g2
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = qf + 1
g2:
	qg = *(*int32)(unsafe.Add(a, uint32(iH)))
	if 1073741823 < qg {
		goto g3
	}
	*(*int32)(unsafe.Add(a, uint32(iH))) = qg + 1
g3:
	iI = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = iH
	iJ = 2
	iK = b + 140
	qh = *(*int32)(unsafe.Add(a, uint32(iI)))
	if 1073741823 < qh {
		bf = dq
		e7 = iJ
		e8 = iK
		goto aA
	}
	qi = qh + -1
	*(*int32)(unsafe.Add(a, uint32(iI))) = qi
	if qi != 0 {
		bf = dq
		e7 = iJ
		e8 = iK
		goto aA
	}
	m.Env.X_Py_Dealloc(m, iI)
	a = m.M
	bf = dq
	e7 = iJ
	e8 = iK
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bf
	yN = *(*int32)(unsafe.Add(a, uint32(b)+172))
	yO = Fn2063(m, yN, e8, e7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = yO
	if bf == 0 {
		goto aB
	}
	qj = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < qj {
		goto aB
	}
	qk = qj + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = qk
	if qk != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aB:
	iL = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ql = *(*int32)(unsafe.Add(a, uint32(iL)))
	if 1073741823 < ql {
		goto cm
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(iL))) = qm
	if qm != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, iL)
	a = m.M
cm:
	qn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = qn
	j = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if j == 0 {
		dP = c
		dQ = qb
		dR = be
		dS = h
		dT = k
		dU = C
		dV = D
		dW = l
		dX = qn
		dY = B
		goto n
	}
	if h == 0 {
		goto aC
	}
	qo = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < qo {
		goto aC
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = qp
	if qp != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aC:
	qq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = qq
	yP = m.G5
	yQ = m.G14
	yR = m.G26
	iM = base.B2i32(j == yR)
	qr = iM | (base.B2i32(j == yQ) | base.B2i32(j == yP))
	qs = k
	bg = C
	aq = D
	aj = l
	qt = qq
g4:
	bh = qs
	qu = qt
g5:
	if qr != 0 {
		qx = iM
		goto cn
	}
	qv = 0
	qw = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if qv <= qw {
		qx = qw
		goto cn
	}
	fg = 93
	fh = bh
	fi = 0
	fj = qv
	goto D
g6:
	zh = *(*int32)(unsafe.Add(a, uint32(j)+4))
	zi = m.G11
	zj = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(zj)+uint32(_consts[91])))
	if zh != zi {
		goto g7
	}
	zk = Fn2183(m, j, iT)
	a = m.M
	ak = zk
co:
	qW = 101
	if ak == 0 {
		ff = qW
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ak
	qX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < qX {
		qY = ak
		goto g8
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = qX + 1
	zr = *(*int32)(unsafe.Add(a, uint32(b)+172))
	qY = zr
g8:
	iU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = iU
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = qY
	zs = m.G1
	zt = *(*int32)(unsafe.Add(a, uint32(zs)+uint32(_consts[111])))
	zu = m.Env.PyObject_VectorcallMethod(m, zt, b+140, int32(-2147483647), iU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = zu
	fc = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if fc == iU {
		goto aD
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < qZ {
		goto aD
	}
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = q0
	if q0 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	q1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < q1 {
		goto cp
	}
	q2 = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = q2
	if q2 != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
cp:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bi == 0 {
		ff = qW
		goto E
	}
	if bg == 0 {
		goto aE
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < q3 {
		goto aE
	}
	q4 = q3 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = q4
	if q4 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	zv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	zw = m.G11
	zx = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(zx)+uint32(_consts[91])))
	if zv != zw {
		goto g9
	}
	zy = Fn2183(m, j, iV)
	a = m.M
	al = zy
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = al
	if al == 0 {
		rm = iO
		goto a9
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < q5 {
		goto ha
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = q5 + 1
ha:
	q6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = q6
	zF = m.G1
	zG = *(*int32)(unsafe.Add(a, uint32(zF)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = al
	zH = m.Env.PyObject_VectorcallMethod(m, zG, b+140, int32(-2147483647), q6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = zH
	q7 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < q7 {
		goto cr
	}
	q8 = q7 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = q8
	if q8 != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
cr:
	iW = *(*int32)(unsafe.Add(a, uint32(b)+172))
	q9 = *(*int32)(unsafe.Add(a, uint32(iW)))
	if 1073741823 < q9 {
		goto cs
	}
	ra = q9 + -1
	*(*int32)(unsafe.Add(a, uint32(iW))) = ra
	if ra != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, iW)
	a = m.M
cs:
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fd
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if b3 == fd {
		rm = fd
		goto a9
	}
	if aq == 0 {
		goto aF
	}
	rb = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < rb {
		goto aF
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = rc
	if rc != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	zI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	zJ = m.G11
	zK = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(zK)+uint32(_consts[91])))
	if zI != zJ {
		goto hb
	}
	zL = Fn2183(m, j, iX)
	a = m.M
	as = zL
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = as
	if as != 0 {
		goto hc
	}
	P = 0
	dr = 103
	ds = z
	dt = bi
	du = b3
	dv = aj
	dw = P
	dx = P
	dy = P
	dz = P
	dA = P
	dB = P
	dC = P
	dD = P
	dE = P
	dF = P
	dG = P
	dH = P
	dI = fd
	goto q
cn:
	if qx == 0 {
		n = be
		h = j
		k = bh
		C = bg
		D = aq
		l = aj
		bM = p1
		goto dO
	}
	yS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	yT = m.G11
	yU = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(yU)+uint32(_consts[91])))
	if yS != yT {
		goto hd
	}
	yV = Fn2183(m, j, iN)
	a = m.M
	K = yV
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = K
	iO = 0
	if K != 0 {
		goto he
	}
	fg = 94
	fh = bh
	fi = 0
	fj = iO
	goto D
hd:
	yW = m.G5
	if iN == yW {
		yX = m.Env.PyLong_FromSsize_t(m, int32(0))
		a = m.M
		yY = Fn2184(m, j, yX)
		a = m.M
		K = yY
		goto cu
	}
	yZ = m.G1
	y0 = *(*int32)(unsafe.Add(a, uint32(yZ)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = iN
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = j
	y1 = m.Env.PyObject_VectorcallMethod(m, y0, b+140, int32(-2147483646), int32(0))
	a = m.M
	K = y1
	goto cu
he:
	if bh == 0 {
		goto aG
	}
	qy = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < qy {
		goto aG
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = qz
	if qz != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aG:
	qA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = qA
	if qu&1 == qA {
		goto hf
	}
	z = K
hg:
	y6 = m.G26
	if z == y6 {
		goto cv
	}
	y7 = m.G14
	if z == y7 {
		goto cv
	}
	y8 = m.G5
	if z != y8 {
		goto hh
	}
cv:
	y9 = m.G26
	qL = base.B2i32(z == y9)
hi:
	if qL == 0 {
		goto hj
	}
	iR = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = iR
	qM = 99
	if iR == 0 {
		ff = qM
		goto E
	}
	qN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < qN {
		ar = iR
		goto hk
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = qN + 1
	za = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ar = za
hk:
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = z
	zb = m.G5
	fa = *(*int32)(unsafe.Add(a, uint32(zb)))
	if fa < 1073741824 {
		goto hl
	}
	zc = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar)+20)) = zc
cw:
	ze = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar)+24)) = ze
	qP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if qP <= fb {
		goto cx
	}
	if fb <= qP>>1 {
		goto cx
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < qQ {
		goto hm
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = qQ + 1
hm:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fb + 1
	zf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(zf+fb<<2))) = ar
hn:
	iS = *(*int32)(unsafe.Add(a, uint32(b)+164))
	qR = *(*int32)(unsafe.Add(a, uint32(iS)))
	if 1073741823 < qR {
		goto cy
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(iS))) = qS
	if qS != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, iS)
	a = m.M
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
hj:
	if qr != 0 {
		qV = iM
		goto cz
	}
	qT = 0
	qU = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if qT <= qU {
		qV = qU
		goto cz
	}
	rn = 100
	ro = qT
	goto a8
hf:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = K
	qB = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < qB {
		qC = K
		goto ho
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = qB + 1
	y2 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	qC = y2
ho:
	iP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = iP
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = qC
	y3 = m.G1
	y4 = *(*int32)(unsafe.Add(a, uint32(y3)+uint32(_consts[113])))
	qD = m.Env.PyObject_VectorcallMethod(m, y4, b+140, int32(-2147483647), iP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = qD
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if e9 == iP {
		iQ = qD
		goto hp
	}
	qE = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < qE {
		goto cA
	}
	qF = qE + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = qF
	if qF != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
cA:
	y5 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	iQ = y5
hp:
	qG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = qG
	if iQ == 0 {
		O = 0
		dr = 96
		ds = K
		dt = bg
		du = aq
		dv = aj
		dw = O
		dx = O
		dy = O
		dz = O
		dA = O
		dB = O
		dC = O
		dD = O
		dE = O
		dF = O
		dG = O
		dH = qG
		dI = O
		goto q
	}
	qH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < qH {
		goto cB
	}
	qI = qH + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = qI
	if qI != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	z = iQ
	goto hg
hh:
	qJ = 0
	qK = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if qJ <= qK {
		qL = qK
		goto hi
	}
	rn = 98
	ro = qJ
	goto a8
hl:
	qO = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar)+20)) = qO
	*(*int32)(unsafe.Add(a, uint32(qO))) = fa + 1
	if fa == 1073741823 {
		goto cw
	}
	zd = m.G5
	*(*int32)(unsafe.Add(a, uint32(zd))) = fa + 2
	goto cw
cx:
	zg = m.Env.PyList_Append(m, c, ar)
	a = m.M
	if zg == -1 {
		ff = qM
		goto E
	}
	goto hn
cz:
	if qV == 0 {
		bh = z
		qu = 1
		goto g5
	}
	goto g6
g7:
	zl = m.G5
	if iT == zl {
		zm = m.Env.PyLong_FromSsize_t(m, int32(0))
		a = m.M
		zn = Fn2184(m, j, zm)
		a = m.M
		ak = zn
		goto co
	}
	zo = m.G1
	zp = *(*int32)(unsafe.Add(a, uint32(zo)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = iT
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = j
	zq = m.Env.PyObject_VectorcallMethod(m, zp, b+140, int32(-2147483646), int32(0))
	a = m.M
	ak = zq
	goto co
g9:
	zz = m.G5
	if iV == zz {
		zA = m.Env.PyLong_FromSsize_t(m, int32(0))
		a = m.M
		zB = Fn2184(m, j, zA)
		a = m.M
		al = zB
		goto cq
	}
	zC = m.G1
	zD = *(*int32)(unsafe.Add(a, uint32(zC)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = iV
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = j
	zE = m.Env.PyObject_VectorcallMethod(m, zD, b+140, int32(-2147483646), int32(0))
	a = m.M
	al = zE
	goto cq
hb:
	zM = m.G5
	if iX == zM {
		zN = m.Env.PyLong_FromSsize_t(m, int32(0))
		a = m.M
		zO = Fn2184(m, j, zN)
		a = m.M
		as = zO
		goto ct
	}
	zP = m.G1
	zQ = *(*int32)(unsafe.Add(a, uint32(zP)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = iX
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = j
	zR = m.Env.PyObject_VectorcallMethod(m, zQ, b+140, int32(-2147483646), int32(0))
	a = m.M
	as = zR
	goto ct
hc:
	if aj == 0 {
		goto aH
	}
	rd = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < rd {
		goto aH
	}
	re = rd + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = re
	if re != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aH:
	iY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = iY
	iZ = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = iZ
	if iZ == iY {
		goto cC
	}
	rf = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < rf {
		i0 = iZ
		goto hq
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = rf + 1
	zS = *(*int32)(unsafe.Add(a, uint32(b)+164))
	i0 = zS
hq:
	*(*int32)(unsafe.Add(a, uint32(i0)+16)) = as
	rg = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < rg {
		i1 = i0
		goto hr
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = rg + 1
	zT = *(*int32)(unsafe.Add(a, uint32(b)+164))
	i1 = zT
hr:
	*(*int32)(unsafe.Add(a, uint32(i1)+20)) = b3
	rh = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < rh {
		co = i1
		goto hs
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = rh + 1
	zU = *(*int32)(unsafe.Add(a, uint32(b)+164))
	co = zU
hs:
	*(*int32)(unsafe.Add(a, uint32(co)+24)) = bi
	ri = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fe = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ri <= fe {
		goto cD
	}
	if fe <= ri>>1 {
		goto cD
	}
	rj = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < rj {
		goto ht
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = rj + 1
ht:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fe + 1
	zV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(zV+fe<<2))) = co
cE:
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	rk = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < rk {
		goto cF
	}
	rl = rk + -1
	*(*int32)(unsafe.Add(a, uint32(i2))) = rl
	if rl != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, i2)
	a = m.M
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	qs = z
	bg = bi
	aq = b3
	aj = as
	qt = 1
	goto g4
cC:
	goto dY
cD:
	zW = m.Env.PyList_Append(m, c, co)
	a = m.M
	if zW == -1 {
		goto cC
	}
	goto cE
	goto cE
}
func Fn2407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, a6, b, d, K, L, i, N, O, a7, E, F, P, Q, R, a8 int32
	var a9, j, S, T, U, V, W, X, Y, Z, aa, ab, u, ac, v, ba int32
	var bb, bc, g, bd, ad, be, bf, bg, w, e, bh, bi, ae, af, ag, G int32
	var x, H, ah, k, bj, ai, bk, aj, bl, bm, ak, al, am, an, bn, ao int32
	var bo, ap, bp, bq, br, bs, aq, p, bt, bu, bv, ar, as, at, y, I int32
	var bw, bx, by, au, av, bz, bA, l, aw, ax, bB, ay, bC, az, bD, bE int32
	var c, aA, aB, h, bF, aC, J, bG, bH, aD, bI, bJ, bK, bL, aE, z int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, n, q, r, aP, aQ, A int32
	var B, aR, aS, f, aT, t, C, aU, aV, aW, aX, aY, aZ, a0, D, bM int32
	var bN, bO, a1, a2, a3, a4, a5, s int32
	var bP int64
	_, _ = bc, bO
	o = 0
	a6 = m.G0
	b = a6 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == o {
		s = o
		goto c
	}
	K = 1
	if K < l2 {
		goto y
	}
	L = K
z:
	i = m.Env.PyTuple_FromArray(m, l1+4, L+-1)
	a = m.M
	if i != 0 {
		goto A
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		s = o
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O == 0 {
		a0 = o
		goto h
	}
	s = o
c:
	m.G0 = b + 80
	return s
b:
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a1 {
		goto i
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a2
	if a2 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		goto j
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a4
	if a4 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	a5 = m.G1
	Fn2266(m, a5+11471, 363, a5+777)
	a = m.M
	s = o
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 11825
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 106951
	bM = m.G16
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, D+106331, b+32)
	a = m.M
	goto b
h:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	s = a0
	goto c
A:
	a7 = m.G1
	bP = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bP
	if l3 == 0 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto b
	}
	if E == 0 {
		goto l
	}
	if l2 == 0 {
		goto B
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < P {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = P + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
B:
	Q = 1
	if l2 < Q {
		goto D
	}
	R = Q
E:
	a8 = m.G1
	a9 = Fn2356(m, l3, l1+l2<<2, b+64, d, b+60, R, E, a8+11825, 1)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a9 < 0 {
		goto F
	}
	if 0 < l2 {
		g = j
		goto e
	}
	S = (1 - l2) & 7
	if S == 0 {
		X = l2
		goto G
	}
	T = l2
	U = S
H:
	if j == 0 {
		goto k
	}
	V = T + 1
	W = U + -1
	if W != 0 {
		T = V
		U = W
		goto H
	}
	X = V
G:
	if uint32(l2+6) < 7 {
		g = j
		goto e
	}
	Y = X + -1
I:
	if j == 0 {
		goto k
	}
	Z = Y + 8
	if Z != 0 {
		Y = Z
		goto I
	}
	g = j
e:
	bd = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[115])))
	be = m.Env.PyDict_Pop(m, d, ad, b+64)
	a = m.M
	if be != 0 {
		goto J
	}
	bf = m.G21
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	m.Env.PyErr_SetObject(m, bg, ad)
	a = m.M
	f = 364
a:
	aT = m.G1
	Fn2266(m, aT+11471, f, aT+777)
	a = m.M
	t = 0
m:
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aU {
		goto f
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aV
	if aV != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
f:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aW {
		goto n
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aY {
		s = t
		goto c
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	if aZ != 0 {
		s = t
		goto c
	}
	a0 = t
	goto h
y:
	L = l2
	goto z
l:
	if l2 < 1 {
		goto K
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ac {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ac + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	g = u
	goto e
D:
	R = l2
	goto E
F:
	if j == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 11825
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 106951
	ba = m.G16
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, v+106331, b)
	a = m.M
	goto b
J:
	w = 364
	e = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if e == 0 {
		f = w
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bi = m.G13
	if bh != bi {
		goto M
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if ae <= 1073741823 {
		goto N
	}
	k = e
g:
	bj = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[116])))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bk)+76))
	if aj == 0 {
		goto O
	}
	bl = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, g, ai, k)
	a = m.M
	ak = bl
P:
	al = 0
	if al <= ak {
		goto Q
	}
	n = k
	q = al
	r = 364
d:
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aP {
		goto o
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aQ
	if aQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if q == 0 {
		f = r
		goto a
	}
	A = q
	B = r
R:
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aR {
		f = B
		goto a
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aS
	if aS != 0 {
		f = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	f = B
	goto a
S:
	if 1073741823 < G {
		f = w
		goto a
	}
	aO = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	if aO != 0 {
		f = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = w
	goto a
p:
	if 1073741823 < H {
		k = x
		goto g
	}
	ah = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		k = x
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = x
	goto g
M:
	ag = m.Env.PySequence_Tuple(m, e)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if ag == 0 {
		goto S
	}
	x = ag
	H = G
	goto p
N:
	af = ae + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	x = e
	H = af
	goto p
O:
	bm = m.Env.PyObject_SetAttr(m, g, ai, k)
	a = m.M
	ak = bm
	goto P
Q:
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	bn = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[117])))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bo)+76))
	if ap == 0 {
		goto T
	}
	bp = m.G5
	bq = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, g, ao, bp)
	a = m.M
	aq = bq
U:
	if 0 <= aq {
		goto V
	}
	f = 365
	goto a
T:
	br = m.G5
	bs = m.Env.PyObject_SetAttr(m, g, ao, br)
	a = m.M
	aq = bs
	goto U
V:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p == 0 {
		bt = m.G1
		bu = m.G6
		bv = *(*int32)(unsafe.Add(a, uint32(bu)))
		m.Env.PyErr_SetString(m, bv, bt+52997)
		a = m.M
		f = 366
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ar {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ar + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	as = b + 68
	at = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[118])))
	I = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[119])))
	if I != bw {
		goto X
	}
	au = 24
Y:
	av = *(*int32)(unsafe.Add(a, uint32(y+au)))
	if av == 0 {
		goto r
	}
	bz = m.T0[av].(func(*base.Module, int32, int32, int32, int32) int32)(m, y, as, -2147483646, 0)
	a = m.M
	l = bz
Z:
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	if l != 0 {
		goto aa
	}
	f = 366
	goto a
r:
	bA = m.Env.PyObject_VectorcallDict(m, y, as, int32(-2147483646), int32(0))
	a = m.M
	l = bA
	goto Z
X:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(I)+85)))
	if bx&8 == 0 {
		goto r
	}
	by = *(*int32)(unsafe.Add(a, uint32(I)+28))
	au = by
	goto Y
aa:
	bB = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[120])))
	bC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if az == 0 {
		goto ab
	}
	bD = m.T0[az].(func(*base.Module, int32, int32) int32)(m, l, ay)
	a = m.M
	c = bD
ac:
	if c != 0 {
		goto ad
	}
	n = l
	q = 0
	r = 366
	goto d
ab:
	bE = m.Env.PyObject_GetAttr(m, l, ay)
	a = m.M
	c = bE
	goto ac
ad:
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		goto t
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	h = m.Env.PyDict_Copy(m, d)
	a = m.M
	if h == 0 {
		A = c
		B = 366
		goto R
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bF)+64))
	if aC == 0 {
		goto ae
	}
	J = 366
	bG = m.G1
	bH = m.Env.Py_EnterRecursiveCall(m, bG+14034)
	a = m.M
	if bH != 0 {
		n = h
		q = c
		r = J
		goto d
	}
	aD = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, c, i, h)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aD != 0 {
		z = aD
		goto u
	}
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI != 0 {
		n = h
		q = c
		r = J
		goto d
	}
	bJ = m.G1
	bK = m.G24
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	m.Env.PyErr_SetString(m, bL, bJ+53150)
	a = m.M
	n = h
	q = c
	r = J
	goto d
u:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto v
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aH {
		goto w
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	if aI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		goto x
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aK
	if aK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
x:
	aL = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < aM {
		t = aL
		goto m
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM + 1
	t = aN
	goto m
ae:
	aE = m.Env.PyObject_Call(m, c, i, h)
	a = m.M
	if aE != 0 {
		z = aE
		goto u
	}
	n = h
	q = c
	r = 366
	goto d
}
func Fn5040(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var R, rA, b, c, dH, g2, rB, rC, g3, dI, rD, rE, rF, g4, dJ, g5 int32
	var rG, rH, a2, rI, rJ, rK, rL, g6, g7, g8, g9, aF, a3, ha, a4, rM int32
	var hb, rN, rO, rP, rQ, dK, rR, hc, hd, dL, rS, rT, he, hf, rU, rV int32
	var dM, rW, rX, hg, rY, rZ, dN, hh, a5, r0, r1, r2, r3, hi, hj, hk int32
	var dO, hl, hm, hn, r4, dP, r5, a6, ho, hp, r6, r7, r8, hq, H, r9 int32
	var sa, dQ, dR, hr, hs, ht, hu, a7, hv, hw, sb, sc, hx, sd, ce, hy int32
	var hz, hA, hB, an, dS, se, sf, sg, sh, hC, hD, si, cf, hE, hF, hG int32
	var hH, dT, hI, sj, sk, hJ, hK, aG, sl, aH, dU, sm, sn, dV, a8, hL int32
	var hM, dW, dX, dY, hN, hO, cg, ch, a9, so, sp, hP, hQ, hR, dZ, hS int32
	var hT, ao, sq, sr, ss, st, hU, hV, su, ci, hW, hX, hY, sv, sw, cj int32
	var hZ, ba, ck, bb, aI, sx, h0, d0, h1, sy, h2, h3, h4, sz, d1, sA int32
	var bc, h5, h6, sB, sC, sD, h7, S, sE, h8, h9, ia, ib, v, bd, ic int32
	var sF, sG, id, ie, ig, d2, ih, d3, sH, ii, d4, cl, ij, I, be, sI int32
	var sJ, ik, sK, d5, il, d6, im, d7, in, cm, d8, io, sL, sM, sN, d9 int32
	var ip, iq, ir, is, ea, it, iu, sO, sP, iv, iw, sQ, eb, sR, bf, ix int32
	var iy, sS, sT, sU, iz, ec, cn, sV, sW, ed, ee, iA, iB, ef, eg, eh int32
	var iC, iD, co, cp, sX, sY, sZ, s0, iE, x, cq, iF, iG, ei, iH, iI int32
	var iJ, s1, ej, s2, iK, iL, iM, s3, s4, s5, s6, s7, iN, iO, iP, iQ int32
	var iR, cr, cs, iS, iT, ek, iU, s8, el, s9, bg, iV, iW, ta, tb, tc int32
	var iX, J, td, te, ct, em, iY, iZ, i0, i1, bh, i2, i3, i4, tf, i5 int32
	var tg, cu, i6, i7, i8, i9, ja, ap, th, ti, tj, tk, jb, jc, tl, cv int32
	var jd, je, jf, jg, cw, tm, en, jh, tn, to, eo, ep, k, cx, aJ, aq int32
	var tp, bi, ji, jj, jk, tq, tr, cy, jl, jm, jn, ts, tt, jo, jp, eq int32
	var jq, tu, er, es, jr, tv, js, cz, jt, ju, bj, tw, jv, tx, ty, tz int32
	var tA, et, tB, tC, jw, bk, tD, tE, tF, tG, eu, jx, jy, jz, tH, tI int32
	var tJ, ev, jA, cA, jB, bl, jC, bm, bn, jD, jE, w, jF, jG, tK, cB int32
	var jH, tL, jI, tM, aK, bo, tN, jJ, tO, tP, jK, jL, ew, jM, jN, bp int32
	var bq, br, cC, tQ, jO, jP, cD, jQ, jR, jS, cE, jT, jU, cF, tR, tS int32
	var tT, tU, tV, tW, A, ex, jV, tX, jW, ey, jX, tY, jY, tZ, jZ, ez int32
	var t0, j0, t1, t2, ar, j1, j2, t3, t4, j3, j4, j5, j6, cG, eA, cH int32
	var eB, j7, j8, j9, eC, t5, t6, t7, t8, t9, ka, cI, kb, kc, eD, bs int32
	var ua, ub, uc, ud, kd, ke, kf, ue, eE, kg, uf, ug, kh, ki, uh, eF int32
	var ui, bt, kj, kk, uj, uk, ul, kl, eG, aL, km, um, un, kn, ko, kp int32
	var kq, cJ, kr, ks, uo, kt, eH, eI, eJ, ku, kv, d, kw, cK, as, eK int32
	var aM, kx, at, up, uq, ky, ur, eL, kz, eM, kA, eN, kB, cL, eO, kC int32
	var us, ut, uu, kD, kE, cM, eP, kF, uv, kG, eQ, kH, uw, kI, ux, kJ int32
	var E, cN, kK, kL, eR, kM, kN, uy, eS, uz, bu, kO, kP, uA, uB, uC int32
	var kQ, eT, kR, cO, uD, uE, eU, bv, kS, kT, eV, eW, eX, kU, kV, cP int32
	var cQ, T, uF, uG, kW, F, kX, kY, eY, kZ, k0, aN, k1, k2, uH, uI int32
	var k3, k4, k5, k6, eZ, uJ, k7, uK, e0, cR, cS, k8, cT, bw, K, U int32
	var bx, uL, uM, k9, uN, e1, la, e2, lb, e3, lc, e4, ld, le, lf, uO int32
	var uP, uQ, e5, lg, lh, cU, uR, li, lj, lk, ll, e6, uS, uT, e7, lm int32
	var ln, lo, e8, uU, e9, lp, uV, uW, uX, cV, lq, uY, cW, lr, ls, lt int32
	var lu, lv, uZ, fa, u0, by, lw, lx, u1, u2, u3, ly, fb, lz, lA, cX int32
	var lB, lC, lD, lE, u4, fc, u5, bz, lF, lG, u6, u7, u8, lH, fd, lI int32
	var fe, cY, u9, lJ, ff, lK, lL, lM, lN, lO, va, fg, vb, bA, lP, lQ int32
	var vc, vd, ve, fh, fi, V, vf, vg, fj, aO, lR, lS, fk, fl, lT, lU int32
	var cZ, c0, au, vh, vi, lV, vj, c1, lW, lX, lY, lZ, fm, c2, l3, vk int32
	var l4, c3, l5, l6, vl, aP, vm, vn, vo, l7, l8, vp, c4, l9, ma, mb int32
	var mc, md, vq, fn, vr, bB, me, mf, vs, vt, vu, mg, fo, c5, vv, mh int32
	var vw, vx, vy, vz, vA, aQ, fp, mi, mj, fq, fr, fs, mk, ml, c6, c7 int32
	var W, vB, vC, mm, vD, mn, mo, mp, ft, mq, mr, ms, mt, fu, mu, mv int32
	var mw, c8, mx, my, mz, mA, vE, fv, vF, bC, mB, mC, vG, vH, vI, mD int32
	var fw, mE, mF, vJ, mG, fx, mH, mI, mJ, vK, mK, fy, vL, mL, vM, vN int32
	var fz, mM, fA, vO, vP, fB, mN, fC, mO, mP, vQ, fD, vR, bD, mQ, mR int32
	var vS, vT, vU, mS, fE, mT, L, X, vV, vW, vX, mU, vY, l, mV, fF int32
	var mW, mX, mY, mZ, m0, vZ, v0, m1, m2, fG, m3, v1, m4, fH, m5, m6 int32
	var m7, bE, v2, v3, v4, v5, fI, m8, m9, v6, v7, v8, c9, na, fJ, nb int32
	var bF, nc, nd, ne, nf, ng, nh, fK, ni, v9, fL, Y, wa, nj, nk, fM int32
	var nl, nm, fN, wb, nn, no, wc, wd, we, np, wf, wg, wh, fO, nq, nr int32
	var ns, nt, nu, nv, bG, bH, nw, da, nx, ny, fP, wi, nz, nA, nB, bI int32
	var wj, fQ, nC, wk, wl, nD, fR, nE, wm, nF, fS, nG, nH, nI, wn, fT int32
	var wo, bJ, fU, nJ, nK, wp, wq, wr, fV, db, ws, bK, dc, wt, nL, wu int32
	var wv, ww, G, nM, nN, fW, nO, wx, wy, dd, nP, de, nQ, nR, Z, nS int32
	var nT, wz, fX, wA, bL, nU, nV, wB, wC, wD, fY, nW, nX, nY, wE, wF int32
	var wG, wH, nZ, n0, fZ, n1, n2, df, n3, f0, n4, n5, n6, n7, wI, f1 int32
	var wJ, bM, n8, n9, wK, wL, wM, f2, bN, wN, oa, ob, f3, wO, f4, oc int32
	var wP, wQ, wR, f5, od, f6, oe, wS, wT, f7, of, f8, og, oh, oi, oj int32
	var wU, f9, wV, wW, ok, ol, om, aR, bO, aS, wX, wY, wZ, w0, w1, w2 int32
	var ga, gb, w3, aa, w4, w5, gc, gd, on, oo, op, oq, bP, or, ge, os int32
	var w6, aT, ot, ou, gf, w7, w8, ov, ow, gg, ox, oy, gh, oz, oA, oB int32
	var w9, xa, xb, xc, oC, oD, xd, xe, xf, oE, gi, n, gj, oF, xg, xh int32
	var oG, oH, dg, oI, xi, oJ, gk, oK, oL, bQ, xj, xk, xl, xm, gl, oM int32
	var oN, oO, xn, xo, xp, dh, oP, gm, oQ, oR, gn, oS, bR, bS, oT, oU int32
	var y, oV, oW, xq, gp, ab, bT, oX, oY, oZ, o0, xr, o1, o2, xs, xt int32
	var xu, xv, xw, o3, o4, o5, o6, o7, av, bU, di, o8, o9, dj, pa, pb int32
	var dk, bV, xx, gq, pc, xy, xz, pd, gr, pe, pf, xA, gs, pg, xB, xC int32
	var ph, gt, pi, pj, N, O, pk, pl, xD, gu, xE, bW, pm, pn, xF, xG int32
	var xH, gv, gw, ac, xI, xJ, gx, aU, po, pp, gy, gz, pq, pr, dl, dm int32
	var aw, xK, xL, xM, xN, ax, ps, xO, dn, pt, pu, pv, pw, px, py, pz int32
	var P, pA, xP, xQ, pB, pC, bX, pD, xR, pE, gA, pF, pG, bY, xS, xT int32
	var xU, xV, gB, pH, pI, pJ, xW, xX, xY, bZ, pK, gC, pL, pM, gD, pN int32
	var b0, b1, gE, pO, pP, pQ, pR, pS, gF, pT, pU, gG, pV, xZ, gH, aV int32
	var x0, b2, pW, gI, pX, pY, gJ, pZ, x1, p0, p1, x2, x3, x4, p2, x5 int32
	var x6, x7, gK, p3, p4, p5, p6, p7, p8, p9, b3, b4, b5, qa, do, qb int32
	var qc, dp, qd, qe, qf, b6, x8, x9, ya, yb, qg, qh, qi, yc, yd, ye int32
	var yf, qj, gL, yg, qk, yh, yi, dq, ql, qm, yj, yk, yl, gM, qn, qo int32
	var qp, qq, ad, ym, yn, dr, gN, qr, qs, qt, qu, ay, qv, qw, qx, yo int32
	var yp, yq, yr, ys, az, qy, yt, qz, qA, qB, qC, gO, qD, qE, qF, Q int32
	var qG, qH, yu, yv, qI, qJ, b7, qK, yw, qL, gP, qM, qN, b8, yx, yy int32
	var yz, yA, gQ, qO, qP, qQ, yB, yC, yD, b9, qR, gR, qS, qT, gS, qU int32
	var gT, gU, gV, qV, qW, gW, z, gX, qX, qY, gY, yE, gZ, aW, ca, qZ int32
	var q0, q1, q2, yF, q3, q4, yG, yH, yI, q5, yJ, yK, q6, q7, ds, dt int32
	var du, q8, dv, yL, q9, g0, yM, ra, yN, yO, aA, rb, yP, yQ, yR, rc int32
	var rd, dw, yS, g1, re, yT, rf, yU, rg, rh, aB, aC, aD, dx, B, C int32
	var D, ri, aX, dy, dz, dA, dB, rj, rk, e, f, aY, aZ, a0, g, h int32
	var i, j, dC, rl, rm, p, q, o, r, s, t, u, dD, rn, ro, ae int32
	var af, ag, ah, ai, aj, ak, rp, rq, a1, cb, aE, cc, al, am, dE, rr int32
	var rs, rt, ru, rv, rw, yV, rx, cd, dF, dG, yW, ry, rz int32
	var yX, yY int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = s7, tG, tJ, t9, vy, v5, v8, we, xm, xp, xu, xV, xY, x4, yA, yD
	_ = yI
	R = 0
	rA = m.G0
	b = rA - 320
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = R
	dH = b + 276
	g2 = b + 272 | 4
	rB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch rB {
	case 0:
		goto cy
	case 1:
		goto cz
	case 2:
		goto cA
	default:
		ry = b
		rz = R
	}
cB:
	m.G0 = ry + 320
	return rz
x:
	yW = *(*int32)(unsafe.Add(a, uint32(dG)+316))
	ry = dG
	rz = yW
	goto cB
k:
	*(*int32)(unsafe.Add(a, uint32(cd)+56)) = -1
	Fn4670(m, cd)
	a = m.M
	dG = dF
	goto x
h:
	dE = *(*int32)(unsafe.Add(a, uint32(aE)+304))
	if dE == 0 {
		goto y
	}
	rr = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < rr {
		goto y
	}
	rs = rr + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = rs
	if rs != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
y:
	if al == 0 {
		goto z
	}
	rt = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < rt {
		goto z
	}
	ru = rt + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ru
	if ru != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
z:
	if am == 0 {
		goto A
	}
	rv = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < rv {
		goto A
	}
	rw = rv + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = rw
	if rw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
A:
	yV = *(*int32)(unsafe.Add(a, uint32(cb)+88))
	if yV == 0 {
		cd = a1
		dF = aE
		goto k
	}
	Fn4949(m, 0)
	a = m.M
	rx = m.G1
	Fn4659(m, rx+22953, cc, rx+1823)
	a = m.M
	cd = a1
	dF = aE
	goto k
i:
	if ai == 0 {
		a1 = ae
		cb = af
		aE = ag
		cc = ah
		al = aj
		am = ak
		goto h
	}
	rp = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < rp {
		a1 = ae
		cb = af
		aE = ag
		cc = ah
		al = aj
		am = ak
		goto h
	}
	rq = rp + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = rq
	if rq != 0 {
		a1 = ae
		cb = af
		aE = ag
		cc = ah
		al = aj
		am = ak
		goto h
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	a1 = ae
	cb = af
	aE = ag
	cc = ah
	al = aj
	am = ak
	goto h
c:
	dD = *(*int32)(unsafe.Add(a, uint32(o)+308))
	if dD == 0 {
		ae = p
		af = q
		ag = o
		ah = r
		ai = s
		aj = t
		ak = u
		goto i
	}
	rn = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < rn {
		ae = p
		af = q
		ag = o
		ah = r
		ai = s
		aj = t
		ak = u
		goto i
	}
	ro = rn + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = ro
	if ro != 0 {
		ae = p
		af = q
		ag = o
		ah = r
		ai = s
		aj = t
		ak = u
		goto i
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
	ae = p
	af = q
	ag = o
	ah = r
	ai = s
	aj = t
	ak = u
	goto i
b:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if dC == 0 {
		goto B
	}
	rl = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < rl {
		goto B
	}
	rm = rl + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = rm
	if rm != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
B:
	p = l0
	q = l1
	o = b
	r = g
	s = h
	t = i
	u = j
	goto c
f:
	g = aY
	h = aZ
	i = a0
	j = 0
	goto b
a:
	aY = e
	aZ = f
	a0 = 0
	goto f
as:
	e = 1311
	f = 0
	goto a
at:
	e = 1318
	f = aI
	goto a
l:
	rj = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < rj {
		goto au
	}
	rk = rj + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = rk
	if rk != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
au:
	g = dy
	h = dz
	i = dA
	j = dB
	goto b
d:
	ri = 0
	aX = B
	dy = C
	dz = D
	dA = ri
	dB = ri
	goto l
g:
	dx = 0
	if aB != 0 {
		aX = aB
		dy = aC
		dz = aD
		dA = dx
		dB = dx
		goto l
	}
	g = aC
	h = aD
	i = dx
	j = dx
	goto b
C:
	aB = v
	aC = 1320
	aD = 0
	goto g
av:
	B = rh
	C = 1324
	D = 0
	goto d
aw:
	ym = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	yn = m.G32
	if ym == yn {
		goto cC
	}
	ay = 0
	qv = ad
	qw = b + 272 | 4
	qx = -2147483648
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ay
	yo = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = yo
	yp = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = yp
	yq = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = yq
	yr = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = yr
	ys = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ys)+uint32(_consts[121])))
	if az == 0 {
		qG = ay
		goto cE
	}
	qy = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < qy {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = qy + 1
cF:
	yt = m.Env.PyObject_Vectorcall(m, qv, qw, qx, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = yt
	if ay == 0 {
		goto D
	}
	qz = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < qz {
		goto D
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = qA
	if qA != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
D:
	qB = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < qB {
		goto ax
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = qC
	if qC != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ax:
	gO = *(*int32)(unsafe.Add(a, uint32(b)+304))
	qD = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < qD {
		goto ay
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = qE
	if qE != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
ay:
	qF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = qF
	Q = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if Q != 0 {
		goto cG
	}
	qG = qF
cE:
	aB = qG
	aC = 1335
	aD = 0
	goto g
az:
	g = 1348
	h = qp
	i = qq
	j = 0
	goto b
aA:
	as = ku
	eK = kv
	aM = kw
aB:
	switch eK {
	case 0:
		goto cH
	default:
	}
	gr = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = as
	pe = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < pe {
		goto aC
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(gr))) = pf
	if pf != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, gr)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 0
	xA = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(xA)+uint32(_consts[122])))
	pg = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < pg {
		ph = gs
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(gs))) = pg + 1
	xB = m.G1
	xC = *(*int32)(unsafe.Add(a, uint32(xB)+uint32(_consts[122])))
	ph = xC
cI:
	gt = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ph
	pi = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < pi {
		N = as
		O = aM
		goto e
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(gt))) = pj
	if pj != 0 {
		N = as
		O = aM
		goto e
	}
	m.Env.X_Py_Dealloc(m, gt)
	a = m.M
	N = as
	O = aM
e:
	pk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = pk
	pl = m.G1
	xD = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[123])))
	gu = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[124])))
	xE = *(*int32)(unsafe.Add(a, uint32(gu)+12))
	bW = m.Env.X_PyDict_GetItem_KnownHash(m, xD, gu, xE)
	a = m.M
	if bW == pk {
		goto cJ
	}
	pm = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < pm {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = pm + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bW
	ac = bW
cL:
	xI = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	xJ = m.G32
	if xI == xJ {
		goto cM
	}
	dl = -2147483648
	dm = g2
	aw = ac
E:
	xK = *(*int32)(unsafe.Add(a, uint32(b)+312))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = xK
	xL = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = xL
	yY = *(*int64)(unsafe.Add(a, uint32(c)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = yY
	xM = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = xM
	xN = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(xN)+uint32(_consts[121])))
	if ax == 0 {
		goto F
	}
	ps = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ps {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = ps + 1
cN:
	xO = m.Env.PyObject_Vectorcall(m, aw, dm, dl, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = xO
	dn = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if dn == 0 {
		goto G
	}
	pt = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < pt {
		goto G
	}
	pu = pt + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = pu
	if pu != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 0
	pv = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < pv {
		goto aD
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = pw
	if pw != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aD:
	px = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < px {
		goto aE
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = py
	if py != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aE:
	pz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = pz
	P = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if P == pz {
		goto F
	}
	pA = *(*int32)(unsafe.Add(a, uint32(P)+4))
	xP = m.G13
	if pA == xP {
		goto cO
	}
	xQ = m.G11
	if pA != xQ {
		goto cP
	}
	pB = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if pB != 2 {
		bY = pB
		goto aF
	}
	pC = *(*int32)(unsafe.Add(a, uint32(P)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(pC)))
	pD = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < pD {
		pE = pC
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = pD + 1
	xR = *(*int32)(unsafe.Add(a, uint32(P)+12))
	pE = xR
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bX
	gA = *(*int32)(unsafe.Add(a, uint32(pE)+4))
	pF = *(*int32)(unsafe.Add(a, uint32(gA)))
	if pF <= 1073741823 {
		pM = pF
		gD = gA
		pN = bX
		goto aG
	}
	b0 = gA
	b1 = bX
aH:
	gE = *(*int32)(unsafe.Add(a, uint32(b)+308))
	pO = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < pO {
		b3 = b + 308
		b4 = b0
		b5 = b1
		goto m
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(gE))) = pP
	pQ = b + 308
	if pP == 0 {
		p6 = pQ
		p7 = b0
		p8 = gE
		p9 = b1
		goto aI
	}
	b3 = pQ
	b4 = b0
	b5 = b1
m:
	qa = 0
	*(*int32)(unsafe.Add(a, uint32(b3))) = qa
	do = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = b5
	if do == qa {
		goto H
	}
	qb = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < qb {
		goto H
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = qc
	if qc != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
H:
	dp = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = b4
	qd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = qd
	if dp == qd {
		goto I
	}
	qe = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < qe {
		goto I
	}
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = qf
	if qf != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
I:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	x8 = m.G26
	if b6 == x8 {
		goto aJ
	}
	x9 = m.G14
	if b6 == x9 {
		goto aJ
	}
	ya = m.G5
	if b6 != ya {
		goto cR
	}
aJ:
	yb = m.G26
	qi = base.B2i32(b6 == yb)
cS:
	if qi == 0 {
		goto cT
	}
	yc = *(*int32)(unsafe.Add(a, uint32(c)+36))
	yd = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ye = m.Env.PyList_Extend(m, yc, yd)
	a = m.M
	if ye != -1 {
		goto aK
	}
	e = 1370
	f = d
	goto a
J:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+76))
	ua = m.G26
	if bs == ua {
		goto aL
	}
	ub = m.G14
	if bs == ub {
		goto aL
	}
	uc = m.G5
	if bs != uc {
		goto cU
	}
aL:
	ud = m.G26
	kf = base.B2i32(bs == ud)
cV:
	if kf == 0 {
		goto cW
	}
	ue = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[122])))
	kg = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < kg {
		kh = eE
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(eE))) = kg + 1
	uf = m.G1
	ug = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[122])))
	kh = ug
cX:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = kh
	ki = m.G1
	uh = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[123])))
	eF = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[124])))
	ui = *(*int32)(unsafe.Add(a, uint32(eF)+12))
	bt = m.Env.X_PyDict_GetItem_KnownHash(m, uh, eF, ui)
	a = m.M
	if bt == 0 {
		goto cY
	}
	kj = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < kj {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = kj + 1
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bt
	ad = bt
	goto aw
aM:
	kb = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < kb {
		goto aN
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = kc
	if kc != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 0
	eD = ka
	goto J
K:
	k = eo
	cx = ep
L:
	switch cx {
	case 0:
		goto c0
	case 1:
		goto c1
	default:
	}
	jn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ts = m.G13
	if jn == ts {
		goto c2
	}
	tt = m.G11
	if jn != tt {
		goto c3
	}
	jo = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if jo != 3 {
		bk = jo
		goto aO
	}
	jp = *(*int32)(unsafe.Add(a, uint32(k)+12))
	eq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jq = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < jq {
		er = jp
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(eq))) = jq + 1
	tu = *(*int32)(unsafe.Add(a, uint32(k)+12))
	er = tu
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = eq
	es = *(*int32)(unsafe.Add(a, uint32(er)+4))
	jr = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < jr {
		js = er
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = jr + 1
	tv = *(*int32)(unsafe.Add(a, uint32(k)+12))
	js = tv
c5:
	cz = *(*int32)(unsafe.Add(a, uint32(js)+8))
	jt = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < jt {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = jt + 1
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cz
	bm = cz
	bn = es
aP:
	jD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < jD {
		bp = k
		bq = bm
		br = bn
		goto n
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = jE
	if jE == 0 {
		ew = k
		jM = bm
		jN = bn
		goto aQ
	}
	bp = k
	bq = bm
	br = bn
n:
	cC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	tQ = *(*int32)(unsafe.Add(a, uint32(b)+312))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = tQ
	if cC == 0 {
		goto M
	}
	jO = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < jO {
		goto M
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = jP
	if jP != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
M:
	cD = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = br
	jQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = jQ
	if cD == jQ {
		goto N
	}
	jR = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < jR {
		goto N
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = jS
	if jS != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
N:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bq
	if cE == 0 {
		goto O
	}
	jT = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < jT {
		goto O
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = jU
	if jU != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
O:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cF
	tR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	tS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	tT = *(*int32)(unsafe.Add(a, uint32(c)+84))
	tU = m.Env.PyObject_SetItem(m, tR, tS, tT)
	a = m.M
	if cF <= tU {
		goto c7
	}
	e = 1328
	f = cF
	goto a
aR:
	hg = 0
	rY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	rZ = m.Env.PyObject_Size(m, rY)
	a = m.M
	switch rZ + 1 {
	case 0:
		g = 1309
		h = dJ
		i = hg
		j = hg
		goto b
	default:
	case 2:
		goto c8
	}
	dN = m.G14
	hh = *(*int32)(unsafe.Add(a, uint32(dN)))
	if hh < 1073741824 {
		ba = dN
		ck = hh
		goto o
	}
	bb = dN
p:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bb
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aI
	sx = *(*int32)(unsafe.Add(a, uint32(c)+24))
	h0 = Fn4965(m, sx, aI, aI)
	a = m.M
	if h0 != 0 {
		goto c9
	}
	e = 1314
	f = aI
	goto a
aS:
	if hf != 0 {
		goto aR
	}
	rU = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[125])))
	dM = 0
	rW = m.G12
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	Fn4693(m, rX, rV, dM, dM)
	a = m.M
	e = 1307
	f = dM
	goto a
cA:
	hd = *(*int32)(unsafe.Add(a, uint32(c)+92))
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = dL
	if l2 == dL {
		qp = hd
		qq = dL
		goto az
	}
	rS = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = l2
	rT = *(*int32)(unsafe.Add(a, uint32(c)+100))
	he = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < he {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = he + 1
da:
	ku = l2
	kv = 1
	d = hd
	kw = rS
	cK = rT
	goto aA
cz:
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = g9
	if l2 != 0 {
		goto db
	}
	a3 = 1324
	ha = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ha == 0 {
		e = a3
		f = aF
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(ha)+4))
	if a4 == 0 {
		e = a3
		f = aF
		goto a
	}
	rM = m.G63
	hb = *(*int32)(unsafe.Add(a, uint32(rM)))
	if a4 == hb {
		goto dc
	}
	rN = m.G15
	rO = *(*int32)(unsafe.Add(a, uint32(rN)))
	rP = m.G35
	if a4 == rO {
		e = a3
		f = aF
		goto a
	}
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)))
	if a4 == rQ {
		e = a3
		f = aF
		goto a
	}
	dK = 0
	rR = Fn4694(m, a4, hb)
	a = m.M
	if rR == dK {
		g = a3
		h = aF
		i = dK
		j = dK
		goto b
	}
dc:
	m.Env.PyErr_Clear(m)
	a = m.M
	ka = l2
	cI = g9
	goto aM
cy:
	rC = m.G5
	if l2 == rC {
		goto dd
	}
	g3 = 1300
	dI = 0
	if l2 == dI {
		e = g3
		f = dI
		goto a
	}
	rD = m.G1
	rE = m.G16
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	m.Env.PyErr_SetString(m, rF, rD+67988)
	a = m.M
	e = g3
	f = dI
	goto a
dd:
	g4 = m.Env.PyDict_New(m)
	a = m.M
	if g4 == 0 {
		e = 1305
		f = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = g4
	dJ = 0
	g5 = m.Env.PyList_New(m, dJ)
	a = m.M
	if g5 == 0 {
		e = 1306
		f = dJ
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g5
	rG = m.G1
	rH = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[126])))
	if rH == 0 {
		goto aR
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	rI = m.G26
	if a2 == rI {
		goto aT
	}
	rJ = m.G14
	if a2 == rJ {
		goto aT
	}
	rK = m.G5
	if a2 != rK {
		goto de
	}
aT:
	rL = m.G26
	hf = base.B2i32(a2 == rL)
	goto aS
de:
	g6 = 0
	g7 = m.Env.PyObject_IsTrue(m, a2)
	a = m.M
	if g6 <= g7 {
		hf = g7
		goto aS
	}
	g8 = 0
	g = 1307
	h = g8
	i = g6
	j = g8
	goto b
db:
	hc = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < hc {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = hc + 1
df:
	eo = l2
	ep = 2
	goto K
o:
	*(*int32)(unsafe.Add(a, uint32(ba))) = ck + 1
	bb = ba
	goto p
c8:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	r0 = m.G26
	if a5 == r0 {
		goto aU
	}
	r1 = m.G14
	if a5 == r1 {
		goto aU
	}
	r2 = m.G5
	if a5 != r2 {
		goto dg
	}
aU:
	r3 = m.G26
	hk = base.B2i32(a5 == r3)
dh:
	if hk == 0 {
		goto di
	}
	dO = m.G14
	hl = *(*int32)(unsafe.Add(a, uint32(dO)))
	if hl < 1073741824 {
		ba = dO
		ck = hl
		goto o
	}
	bb = dO
	goto p
dg:
	hi = 0
	hj = m.Env.PyObject_IsTrue(m, a5)
	a = m.M
	if hi <= hj {
		hk = hj
		goto dh
	}
	e = 1310
	f = hi
	goto a
di:
	hm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = hm
	hn = m.G1
	r4 = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[123])))
	dP = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[127])))
	r5 = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, r4, dP, r5)
	a = m.M
	if a6 == hm {
		goto dj
	}
	ho = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ho {
		H = a6
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = ho + 1
	H = a6
aV:
	r9 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	sa = m.G32
	if r9 == sa {
		goto dk
	}
	a7 = H
	hv = -2147483647
	hw = b + 276
dl:
	sb = *(*int32)(unsafe.Add(a, uint32(b)+308))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = sb
	sc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = sc
	hx = 0
	sd = Fn4655(m, a7, hw, hv, hx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = sd
	ce = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if ce == hx {
		goto P
	}
	hy = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < hy {
		goto P
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = hz
	if hz != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 0
	hA = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < hA {
		goto aW
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = hB
	if hB != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aW:
	an = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if an != 0 {
		goto dm
	}
	dS = 0
	p = l0
	q = l1
	o = b
	r = 1311
	s = dS
	t = dS
	u = dS
	goto c
dj:
	hp = m.Env.PyErr_Occurred(m)
	a = m.M
	if hp == 0 {
		goto dn
	}
	r6 = m.G20
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)))
	r8 = m.Env.PyErr_GivenExceptionMatches(m, hp, r7)
	a = m.M
	if r8 == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dn:
	hq = Fn4666(m, dP)
	a = m.M
	if hq == 0 {
		goto as
	}
	H = hq
	goto aV
dk:
	dQ = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(H)+8))
	hr = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < hr {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = hr + 1
do:
	hs = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < hs {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = hs + 1
dp:
	ht = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ht {
		goto aX
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hu
	if hu != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aX:
	a7 = dR
	hv = 2
	hw = b + 272
	goto dl
dm:
	se = m.G26
	if an == se {
		goto aY
	}
	sf = m.G14
	if an == sf {
		goto aY
	}
	sg = m.G5
	if an != sg {
		goto dq
	}
aY:
	sh = m.G26
	cf = an
	hE = base.B2i32(an != sh)
dr:
	hF = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < hF {
		goto aZ
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = hG
	if hG != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
aZ:
	hH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = hH
	if hE != 0 {
		goto ds
	}
	dT = m.G14
	hI = *(*int32)(unsafe.Add(a, uint32(dT)))
	if hI < 1073741824 {
		ba = dT
		ck = hI
		goto o
	}
	bb = dT
	goto p
dq:
	hC = 0
	hD = m.Env.PyObject_IsTrue(m, an)
	a = m.M
	if !(hC <= hD) {
		e = 1311
		f = hC
		goto a
	}
	si = *(*int32)(unsafe.Add(a, uint32(b)+312))
	cf = si
	hE = base.B2i32(hD == 0)
	goto dr
ds:
	sj = m.G1
	sk = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[128])))
	hJ = Fn4654(m, sk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = hJ
	hK = 1312
	if hJ == 0 {
		e = hK
		f = hH
		goto a
	}
	aG = 0
	sl = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aH = Fn4965(m, sl, aG, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aH
	if aH == aG {
		g = hK
		h = aG
		i = aG
		j = aG
		goto b
	}
	dU = *(*int32)(unsafe.Add(a, uint32(b)+308))
	sm = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	sn = m.G32
	if sm == sn {
		goto dt
	}
	cg = b + 276
	ch = -2147483647
	a9 = 0
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aH
	so = *(*int32)(unsafe.Add(a, uint32(b)+308))
	sp = Fn4655(m, so, cg, ch, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = sp
	Fn4616(m, a9)
	a = m.M
	hP = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hP {
		goto a0
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hQ
	if hQ != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
a0:
	hR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = hR
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+308))
	hS = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < hS {
		goto a1
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = hT
	if hT != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if ao != 0 {
		goto du
	}
	a1 = l0
	cb = l1
	aE = b
	cc = 1312
	al = 0
	am = hR
	goto h
dt:
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(dU)+12))
	hL = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < hL {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = hL + 1
dv:
	hM = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < hM {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = hM + 1
dw:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+308))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = dV
	dX = 2
	dY = b + 272
	hN = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < hN {
		cg = dY
		ch = dX
		a9 = a8
		goto Q
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = hO
	if hO != 0 {
		cg = dY
		ch = dX
		a9 = a8
		goto Q
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
	cg = dY
	ch = dX
	a9 = a8
	goto Q
du:
	sq = m.G26
	if ao == sq {
		goto a2
	}
	sr = m.G14
	if ao == sr {
		goto a2
	}
	ss = m.G5
	if ao != ss {
		goto dx
	}
a2:
	st = m.G26
	ci = ao
	hW = base.B2i32(ao != st)
dy:
	hX = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < hX {
		goto a3
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = hY
	if hY != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
a3:
	sv = m.G14
	sw = m.G26
	if hW != 0 {
		goto dz
	}
	cj = sv
dA:
	hZ = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < hZ {
		bb = cj
		goto p
	}
	ba = cj
	ck = hZ
	goto o
dx:
	hU = 0
	hV = m.Env.PyObject_IsTrue(m, ao)
	a = m.M
	if !(hU <= hV) {
		e = 1312
		f = hU
		goto a
	}
	su = *(*int32)(unsafe.Add(a, uint32(b)+312))
	ci = su
	hW = base.B2i32(hV == 0)
	goto dy
dz:
	cj = sw
	goto dA
c9:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = h0
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	h1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < h1 {
		h2 = d0
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = h1 + 1
	sy = *(*int32)(unsafe.Add(a, uint32(c)+72))
	h2 = sy
dB:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h2
	h3 = m.Env.PyDict_New(m)
	a = m.M
	if h3 == 0 {
		e = 1316
		f = aI
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = h3
	h4 = m.G1
	sz = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[123])))
	d1 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[129])))
	sA = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	bc = m.Env.X_PyDict_GetItem_KnownHash(m, sz, d1, sA)
	a = m.M
	if bc == 0 {
		goto dC
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < h5 {
		S = bc
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = h5 + 1
	S = bc
a4:
	sE = *(*int32)(unsafe.Add(a, uint32(c)+72))
	h8 = m.Env.PyObject_IsInstance(m, sE, S)
	a = m.M
	if h8 != -1 {
		goto dD
	}
	B = S
	C = 1318
	D = 0
	goto d
dC:
	h6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h6 == 0 {
		goto dE
	}
	sB = m.G20
	sC = *(*int32)(unsafe.Add(a, uint32(sB)))
	sD = m.Env.PyErr_GivenExceptionMatches(m, h6, sC)
	a = m.M
	if sD == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dE:
	h7 = Fn4666(m, d1)
	a = m.M
	if h7 == 0 {
		goto at
	}
	S = h7
	goto a4
dD:
	h9 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < h9 {
		goto a5
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ia
	if ia != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a5:
	if h8 == 0 {
		eD = S
		goto J
	}
	ib = 0
	v = m.Env.PyList_New(m, ib)
	a = m.M
	if v == 0 {
		e = 1319
		f = ib
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ic = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	sF = m.G11
	if ic == sF {
		goto dF
	}
	sG = m.G13
	if ic != sG {
		goto dG
	}
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bd
	id = 0
	ie = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ie {
		d4 = id
		cl = id
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = ie + 1
	ig = 0
	d4 = ig
	cl = ig
a6:
	ij = b + 276
	I = d4
R:
	be = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if cl != 0 {
		goto dH
	}
	sI = *(*int32)(unsafe.Add(a, uint32(be)+4))
	sJ = m.G11
	ik = *(*int32)(unsafe.Add(a, uint32(be)+8))
	if sI != sJ {
		goto dI
	}
	if ik <= I {
		goto q
	}
	sK = *(*int32)(unsafe.Add(a, uint32(be)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(sK+I<<2)))
	il = *(*int32)(unsafe.Add(a, uint32(d5)))
	if il < 1073741824 {
		d7 = d5
		in = il
		goto a7
	}
	cm = d5
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cm
	iR = cm
	cr = I + 1
dJ:
	cs = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = iR
	if cs == 0 {
		goto S
	}
	iS = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < iS {
		goto S
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = iT
	if iT != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
S:
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ek
	iU = m.G1
	s8 = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[123])))
	el = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[128])))
	s9 = *(*int32)(unsafe.Add(a, uint32(el)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, s8, el, s9)
	a = m.M
	if bg == ek {
		goto dK
	}
	iV = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < iV {
		J = bg
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = iV + 1
	J = bg
a9:
	td = *(*int32)(unsafe.Add(a, uint32(J)+4))
	te = m.G32
	if td == te {
		goto dL
	}
	bh = J
	i2 = ij
	i3 = 0
	i4 = -2147483647
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = i3
	tf = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = tf
	i5 = 0
	tg = Fn4655(m, bh, i2, i4, i5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = tg
	cu = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if cu == i5 {
		goto T
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < i6 {
		goto T
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = i7
	if i7 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	i8 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < i8 {
		goto ba
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = i9
	if i9 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
ba:
	ja = 1320
	ap = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if ap != 0 {
		goto dN
	}
	aB = v
	aC = ja
	aD = 0
	goto g
dG:
	d2 = m.Env.PyObject_GetIter(m, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = d2
	ih = 1320
	d3 = 0
	if d2 == d3 {
		B = v
		C = ih
		D = d3
		goto d
	}
	sH = *(*int32)(unsafe.Add(a, uint32(d2)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(sH)+112))
	if ii == 0 {
		B = v
		C = ih
		D = d3
		goto d
	}
	d4 = -1
	cl = ii
	goto a6
dO:
	B = v
	C = 1319
	D = 0
	goto d
q:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+312))
	ip = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < ip {
		goto bb
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = iq
	if iq != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = v
	ir = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = ir
	is = m.Env.PyDict_New(m)
	a = m.M
	if is != 0 {
		goto dP
	}
	e = 1322
	f = ir
	goto a
dH:
	d8 = m.T0[cl].(func(*base.Module, int32) int32)(m, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = d8
	if d8 != 0 {
		iR = d8
		cr = I
		goto dJ
	}
	io = m.Env.PyErr_Occurred(m)
	a = m.M
	if io == 0 {
		goto q
	}
	sL = m.G15
	sM = *(*int32)(unsafe.Add(a, uint32(sL)))
	sN = Fn4694(m, io, sM)
	a = m.M
	if sN == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
a7:
	*(*int32)(unsafe.Add(a, uint32(d7))) = in + 1
	cm = d7
	goto a8
dI:
	if ik <= I {
		goto q
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(be+I<<2+16)))
	im = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < im {
		cm = d6
		goto a8
	}
	d7 = d6
	in = im
	goto a7
dP:
	ea = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = is
	it = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < it {
		goto bc
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = iu
	if iu != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
bc:
	sO = *(*int32)(unsafe.Add(a, uint32(c)+52))
	sP = *(*int32)(unsafe.Add(a, uint32(sO)+8))
	if sP == 0 {
		eD = v
		goto J
	}
	iv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = iv
	iw = m.G1
	sQ = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[123])))
	eb = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[130])))
	sR = *(*int32)(unsafe.Add(a, uint32(eb)+12))
	bf = m.Env.X_PyDict_GetItem_KnownHash(m, sQ, eb, sR)
	a = m.M
	if bf == iv {
		goto dQ
	}
	ix = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ix {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = ix + 1
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bf
	cn = bf
dS:
	sV = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	sW = m.G32
	if sV != sW {
		co = -2147483646
		cp = ij
		goto U
	}
	ed = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	iA = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < iA {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = iA + 1
dT:
	iB = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < iB {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(ee))) = iB + 1
dU:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+308))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ee
	eg = 3
	eh = b + 272
	iC = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < iC {
		co = eg
		cp = eh
		goto U
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = iD
	if iD != 0 {
		co = eg
		cp = eh
		goto U
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
	co = eg
	cp = eh
U:
	sX = *(*int32)(unsafe.Add(a, uint32(b)+312))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = sX
	sY = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = sY
	sZ = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = sZ
	s0 = *(*int32)(unsafe.Add(a, uint32(b)+308))
	iE = 0
	x = Fn4655(m, s0, cp, co, iE)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if cq == iE {
		goto V
	}
	iF = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < iF {
		goto V
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = iG
	if iG != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 0
	ei = *(*int32)(unsafe.Add(a, uint32(b)+308))
	iH = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < iH {
		goto bd
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = iI
	if iI != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
bd:
	iJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = iJ
	if x != 0 {
		goto dV
	}
	e = 1324
	f = iJ
	goto a
dQ:
	iy = m.Env.PyErr_Occurred(m)
	a = m.M
	if iy == 0 {
		goto be
	}
	sS = m.G20
	sT = *(*int32)(unsafe.Add(a, uint32(sS)))
	sU = m.Env.PyErr_GivenExceptionMatches(m, iy, sT)
	a = m.M
	if sU != 0 {
		goto dW
	}
	iz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = iz
	e = 1324
	f = iz
	goto a
be:
	ec = Fn4666(m, eb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ec
	if ec != 0 {
		cn = ec
		goto dS
	}
	e = 1324
	f = 0
	goto a
dW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto be
dV:
	s1 = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(x)+4))
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[131])))
	if ej != s2 {
		goto dX
	}
	iK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < iK {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = iK + 1
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = x
dZ:
	iP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < iP {
		goto bf
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = iQ
	if iQ != 0 {
		goto bf
	}
	eo = x
	ep = 0
	goto K
dX:
	iL = *(*int32)(unsafe.Add(a, uint32(ej)+40))
	if iL == 0 {
		goto d0
	}
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+4))
	if iM != 0 {
		goto d1
	}
d0:
	s3 = *(*int32)(unsafe.Add(a, uint32(ej)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = s3
	s4 = m.G1
	s5 = m.G16
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)))
	s7 = m.Env.PyErr_Format(m, s6, s4+28897, b+256)
	a = m.M
	iN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = iN
	B = x
	C = 1324
	D = iN
	goto d
d1:
	iO = m.T0[iM].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = iO
	if iO == 0 {
		rh = x
		goto av
	}
	goto dZ
bf:
	eo = x
	ep = 1
	goto K
dK:
	iW = m.Env.PyErr_Occurred(m)
	a = m.M
	if iW == 0 {
		goto d2
	}
	ta = m.G20
	tb = *(*int32)(unsafe.Add(a, uint32(ta)))
	tc = m.Env.PyErr_GivenExceptionMatches(m, iW, tb)
	a = m.M
	if tc == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d2:
	iX = Fn4666(m, el)
	a = m.M
	if iX == 0 {
		goto C
	}
	J = iX
	goto a9
dL:
	ct = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ct
	em = *(*int32)(unsafe.Add(a, uint32(J)+8))
	iY = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < iY {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = iY + 1
d3:
	iZ = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < iZ {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(em))) = iZ + 1
d4:
	i0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < i0 {
		goto bg
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = i1
	if i1 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bg:
	bh = em
	i2 = b + 272
	i3 = ct
	i4 = 2
	goto dM
dN:
	th = m.G26
	if ap == th {
		goto bh
	}
	ti = m.G14
	if ap == ti {
		goto bh
	}
	tj = m.G5
	if ap != tj {
		goto d5
	}
bh:
	tk = m.G26
	cv = ap
	jd = base.B2i32(ap != tk)
d6:
	je = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < je {
		goto bi
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = jf
	if jf != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
bi:
	jg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = jg
	if jd == jg {
		I = cr
		goto R
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	tm = *(*int32)(unsafe.Add(a, uint32(v)+16))
	en = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if tm <= en {
		goto d7
	}
	jh = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < jh {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = jh + 1
d8:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = en + 1
	tn = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(tn+en<<2))) = cw
	I = cr
	goto R
d5:
	jb = 0
	jc = m.Env.PyObject_IsTrue(m, ap)
	a = m.M
	if jc < jb {
		aB = v
		aC = ja
		aD = jb
		goto g
	}
	tl = *(*int32)(unsafe.Add(a, uint32(b)+308))
	cv = tl
	jd = base.B2i32(jc == 0)
	goto d6
d7:
	to = m.Env.PyList_Append(m, v, cw)
	a = m.M
	if to == 0 {
		I = cr
		goto R
	}
	goto dO
W:
	j7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < j7 {
		goto bj
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = j8
	if j8 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bj:
	j9 = 1324
	eC = 0
	t5 = Fn4931(m)
	a = m.M
	if t5 == eC {
		goto d9
	}
	g = j9
	h = cH
	i = eC
	j = 0
	goto b
ea:
	k = tq
	cx = 2
	goto L
eb:
	k = A
	cx = 0
	goto L
r:
	k = cG
	cx = 1
	goto L
aQ:
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
	bp = ew
	bq = jM
	br = jN
	goto n
c3:
	w = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if w == 0 {
		rh = k
		goto av
	}
	jF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < jF {
		goto bk
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = jG
	if jG != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bk:
	tK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(tK)+112))
	jH = m.T0[cB].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = jH
	tL = m.G1
	jI = 0
	if jH != 0 {
		goto ec
	}
	eA = tL + 29040
	cH = jI
	eB = 0
	goto W
ed:
	ev = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = ev
	jA = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < jA {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = jA + 1
ee:
	cA = *(*int32)(unsafe.Add(a, uint32(k)+20))
	jB = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < jB {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = jB + 1
ef:
	bl = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bl
	jC = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < jC {
		bm = bl
		bn = cA
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = jC + 1
	bm = bl
	bn = cA
	goto aP
aO:
	if bk < 4 {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 3
	tD = m.G1
	tE = m.G34
	tF = *(*int32)(unsafe.Add(a, uint32(tE)))
	tG = m.Env.PyErr_Format(m, tF, tD+106415, b+208)
	a = m.M
	B = k
	C = 1324
	D = 0
	goto d
c2:
	jw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if jw == 3 {
		goto ed
	}
	bk = jw
	goto aO
eh:
	ju = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ju == 0 {
		e = aJ
		f = aq
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(ju)+4))
	if bj == 0 {
		e = aJ
		f = aq
		goto a
	}
	tw = m.G63
	jv = *(*int32)(unsafe.Add(a, uint32(tw)))
	if bj == jv {
		goto ei
	}
	tx = m.G15
	ty = *(*int32)(unsafe.Add(a, uint32(tx)))
	tz = m.G35
	if bj == ty {
		e = aJ
		f = aq
		goto a
	}
	tA = *(*int32)(unsafe.Add(a, uint32(tz)))
	if bj == tA {
		e = aJ
		f = aq
		goto a
	}
	et = 0
	tB = Fn4694(m, bj, jv)
	a = m.M
	if tB == et {
		g = aJ
		h = aq
		i = et
		j = et
		goto b
	}
ei:
	m.Env.PyErr_Clear(m)
	a = m.M
	tC = *(*int32)(unsafe.Add(a, uint32(b)+308))
	ka = k
	cI = tC
	goto aM
c1:
	aJ = 1324
	aq = 0
	tp = *(*int32)(unsafe.Add(a, uint32(b)+308))
	bi = Fn5038(m, tp)
	a = m.M
	if bi == aq {
		e = aJ
		f = aq
		goto a
	}
	ji = Fn4994(m, l0, bi, b+316)
	a = m.M
	jj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < jj {
		goto bl
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = jk
	if jk != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bl:
	if ji == 1 {
		goto ej
	}
	if ji != 0 {
		goto eh
	}
	tq = *(*int32)(unsafe.Add(a, uint32(b)+316))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = 0
	goto ea
c0:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	cG = k
	goto r
ej:
	tr = *(*int32)(unsafe.Add(a, uint32(b)+308))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = tr
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cy == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	jl = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < jl {
		goto X
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = jm
	if jm != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	dG = b
	goto x
eg:
	eu = 0
	jx = 1324
	if bk < eu {
		B = k
		C = jx
		D = eu
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bk
	jy = m.G1
	if bk == 1 {
		goto ek
	}
	jz = 29040
el:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = jy + jz
	tH = m.G34
	tI = *(*int32)(unsafe.Add(a, uint32(tH)))
	tJ = m.Env.PyErr_Format(m, tI, jy+55460, b+224)
	a = m.M
	B = k
	C = jx
	D = eu
	goto d
ek:
	jz = 106951
	goto el
ec:
	tM = m.G1
	aK = m.T0[cB].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if aK == 0 {
		eA = tM + 106951
		cH = jI
		eB = 1
		goto W
	}
	bo = m.T0[cB].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bo
	tN = m.G1
	if bo == 0 {
		eA = tN + 29040
		cH = aK
		eB = 2
		goto W
	}
	jJ = 0
	tO = m.T0[cB].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	tP = Fn4934(m, tO, 3)
	a = m.M
	if !(jJ <= tP) {
		g = 1324
		h = aK
		i = w
		j = jJ
		goto b
	}
	jK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jK {
		bp = k
		bq = bo
		br = aK
		goto n
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jL
	if jL != 0 {
		bp = w
		bq = bo
		br = aK
		goto n
	}
	ew = w
	jM = bo
	jN = aK
	goto aQ
c7:
	tV = *(*int32)(unsafe.Add(a, uint32(c)+48))
	tW = m.G5
	if tV == tW {
		cG = bp
		goto r
	}
	A = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if A == 0 {
		e = 1331
		f = cF
		goto a
	}
	ex = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jV = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < jV {
		jW = ex
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = jV + 1
	tX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jW = tX
em:
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = jW
	ey = *(*int32)(unsafe.Add(a, uint32(c)+84))
	jX = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < jX {
		jY = ey
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(ey))) = jX + 1
	tY = *(*int32)(unsafe.Add(a, uint32(c)+84))
	jY = tY
en:
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = jY
	tZ = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[132])))
	ez = *(*int32)(unsafe.Add(a, uint32(c)+48))
	t0 = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	j0 = *(*int32)(unsafe.Add(a, uint32(t0)+72))
	if j0 == 0 {
		goto eo
	}
	t1 = m.T0[j0].(func(*base.Module, int32, int32) int32)(m, ez, jZ)
	a = m.M
	ar = t1
ep:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ar
	j1 = 1331
	if ar != 0 {
		goto eq
	}
	B = A
	C = j1
	D = 0
	goto d
eo:
	t2 = m.Env.PyObject_GetAttr(m, ez, jZ)
	a = m.M
	ar = t2
	goto ep
eq:
	j2 = 0
	t3 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	t4 = m.Env.PyDict_SetItem(m, t3, ar, A)
	a = m.M
	if t4 < j2 {
		B = A
		C = j1
		D = j2
		goto d
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < j3 {
		goto bm
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = j4
	if j4 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	j5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < j5 {
		cG = A
		goto r
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = j6
	if j6 == 0 {
		goto eb
	}
	cG = A
	goto r
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eA
	t6 = m.G1
	t7 = m.G34
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)))
	t9 = m.Env.PyErr_Format(m, t8, t6+55460, b+240)
	a = m.M
	g = j9
	h = cH
	i = eC
	j = 0
	goto b
cU:
	kd = 0
	ke = m.Env.PyObject_IsTrue(m, bs)
	a = m.M
	if kd <= ke {
		kf = ke
		goto cV
	}
	e = 1333
	f = kd
	goto a
cW:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	km = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	um = m.G11
	if km == um {
		goto er
	}
	un = m.G13
	if km != un {
		goto es
	}
er:
	kn = *(*int32)(unsafe.Add(a, uint32(aL)))
	if kn <= 1073741823 {
		goto et
	}
	eH = aL
	eI = 0
	eJ = 0
bn:
	ku = eD
	kv = 0
	d = eH
	kw = eI
	cK = eJ
	goto aA
cY:
	kk = m.Env.PyErr_Occurred(m)
	a = m.M
	if kk == 0 {
		goto bo
	}
	uj = m.G20
	uk = *(*int32)(unsafe.Add(a, uint32(uj)))
	ul = m.Env.PyErr_GivenExceptionMatches(m, kk, uk)
	a = m.M
	if ul != 0 {
		goto eu
	}
	kl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = kl
	e = 1335
	f = kl
	goto a
bo:
	eG = Fn4666(m, eF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = eG
	if eG != 0 {
		ad = eG
		goto aw
	}
	e = 1335
	f = 0
	goto a
eu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bo
es:
	kp = 1342
	kq = 0
	cJ = m.Env.PyObject_GetIter(m, aL)
	a = m.M
	if cJ != 0 {
		goto ev
	}
	kr = 0
	g = kp
	h = kr
	i = kq
	j = kr
	goto b
et:
	*(*int32)(unsafe.Add(a, uint32(aL))) = kn + 1
	ko = 0
	eH = aL
	eI = ko
	eJ = ko
	goto bn
ev:
	ks = 0
	uo = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	kt = *(*int32)(unsafe.Add(a, uint32(uo)+112))
	if kt == ks {
		g = kp
		h = cJ
		i = kq
		j = ks
		goto b
	}
	eH = cJ
	eI = -1
	eJ = kt
	goto bn
ew:
	e = 1366
	f = d
	goto a
cH:
	kx = as
	at = aM
ex:
	if cK != 0 {
		goto ey
	}
	up = *(*int32)(unsafe.Add(a, uint32(d)+4))
	uq = m.G11
	ky = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if up != uq {
		goto ez
	}
	if ky <= at {
		goto s
	}
	ur = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eL = *(*int32)(unsafe.Add(a, uint32(ur+at<<2)))
	kz = *(*int32)(unsafe.Add(a, uint32(eL)))
	if kz < 1073741824 {
		eN = eL
		kB = kz
		goto bp
	}
	cL = eL
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cL
	kJ = cL
	E = at + 1
eA:
	cN = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = kJ
	if cN == 0 {
		goto Y
	}
	kK = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < kK {
		goto Y
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = kL
	if kL != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
Y:
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = eR
	kM = m.Env.PyList_New(m, eR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = kM
	if kM != 0 {
		goto eB
	}
	g = 1343
	h = d
	i = eR
	j = 0
	goto b
eC:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	aX = ab
	dy = 1343
	dz = d
	dA = bT
	dB = y
	goto l
t:
	e = 1343
	f = d
	goto a
br:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = pd
	goto t
eD:
	pd = 0
	goto br
s:
	kD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kD {
		goto bs
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = kE
	if kE != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bs:
	cM = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if cM != 0 {
		goto eE
	}
	e = 1373
	f = 0
	goto a
ey:
	eO = m.T0[cK].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = eO
	if eO != 0 {
		kJ = eO
		E = at
		goto eA
	}
	kC = m.Env.PyErr_Occurred(m)
	a = m.M
	if kC == 0 {
		goto s
	}
	us = m.G15
	ut = *(*int32)(unsafe.Add(a, uint32(us)))
	uu = Fn4694(m, kC, ut)
	a = m.M
	if uu != 0 {
		goto eF
	}
	e = 1342
	f = d
	goto a
bp:
	*(*int32)(unsafe.Add(a, uint32(eN))) = kB + 1
	cL = eN
	goto bq
ez:
	if ky <= at {
		goto s
	}
	eM = *(*int32)(unsafe.Add(a, uint32(d+16+at<<2)))
	kA = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < kA {
		cL = eM
		goto bq
	}
	eN = eM
	kB = kA
	goto bp
eF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
eE:
	eP = *(*int32)(unsafe.Add(a, uint32(c)+88))
	kF = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < kF {
		kG = eP
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(eP))) = kF + 1
	uv = *(*int32)(unsafe.Add(a, uint32(c)+88))
	kG = uv
eG:
	*(*int32)(unsafe.Add(a, uint32(cM)+16)) = kG
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	kH = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < kH {
		kI = eQ
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(eQ))) = kH + 1
	uw = *(*int32)(unsafe.Add(a, uint32(c)+36))
	kI = uw
eH:
	*(*int32)(unsafe.Add(a, uint32(cM)+20)) = kI
	ux = *(*int32)(unsafe.Add(a, uint32(b)+316))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = cM
	Fn4616(m, ux)
	a = m.M
	cd = l0
	dF = b
	goto k
eB:
	kN = m.G1
	uy = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[123])))
	eS = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[133])))
	uz = *(*int32)(unsafe.Add(a, uint32(eS)+12))
	bu = m.Env.X_PyDict_GetItem_KnownHash(m, uy, eS, uz)
	a = m.M
	if bu == 0 {
		goto eI
	}
	kO = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < kO {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = kO + 1
eJ:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bu
	cO = bu
eK:
	uD = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	uE = m.G32
	if uD == uE {
		goto eL
	}
	cP = -2147483647
	cQ = dH
	T = 0
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = T
	uF = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = uF
	uG = *(*int32)(unsafe.Add(a, uint32(b)+312))
	kW = 0
	F = Fn4655(m, uG, cQ, cP, kW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = F
	if T == kW {
		goto aa
	}
	kX = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < kX {
		goto aa
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = kY
	if kY != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aa:
	eY = *(*int32)(unsafe.Add(a, uint32(b)+312))
	kZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < kZ {
		goto bt
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = k0
	if k0 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
bt:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aN
	k1 = 1343
	if F != 0 {
		goto eM
	}
	p = l0
	q = l1
	o = b
	r = k1
	s = d
	t = 0
	u = aN
	goto c
eI:
	kP = m.Env.PyErr_Occurred(m)
	a = m.M
	if kP == 0 {
		goto bu
	}
	uA = m.G20
	uB = *(*int32)(unsafe.Add(a, uint32(uA)))
	uC = m.Env.PyErr_GivenExceptionMatches(m, kP, uB)
	a = m.M
	if uC != 0 {
		goto eN
	}
	kQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = kQ
	kR = kQ
eO:
	p = l0
	q = l1
	o = b
	r = 1343
	s = d
	t = 0
	u = kR
	goto c
bu:
	eT = Fn4666(m, eS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = eT
	if eT != 0 {
		cO = eT
		goto eK
	}
	kR = 0
	goto eO
eN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bu
eL:
	eU = *(*int32)(unsafe.Add(a, uint32(cO)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	kS = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < kS {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = kS + 1
eP:
	kT = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < kT {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(eU))) = kT + 1
eQ:
	eV = *(*int32)(unsafe.Add(a, uint32(b)+312))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = eU
	eW = 2
	eX = b + 272
	kU = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < kU {
		cP = eW
		cQ = eX
		T = bv
		goto Z
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = kV
	if kV != 0 {
		cP = eW
		cQ = eX
		T = bv
		goto Z
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
	cP = eW
	cQ = eX
	T = bv
	goto Z
eM:
	k2 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	uH = m.G11
	if k2 == uH {
		goto eR
	}
	uI = m.G13
	if k2 != uI {
		goto eS
	}
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = F
	k3 = 0
	k4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < k4 {
		cT = k3
		bw = k3
		goto ab
	}
	k5 = k4 + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = k5
	k6 = 0
	e0 = k5
	cR = k6
	cS = k6
eT:
	if 1073741823 < e0 {
		cT = cR
		bw = cS
		goto ab
	}
	k8 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = k8
	if k8 != 0 {
		cT = cR
		bw = cS
		goto ab
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	cT = cR
	bw = cS
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	K = kx
	U = cT
bv:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if bw != 0 {
		goto eU
	}
	uL = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	uM = m.G11
	k9 = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	if uL != uM {
		goto eV
	}
	if k9 <= U {
		goto bw
	}
	uN = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	e1 = *(*int32)(unsafe.Add(a, uint32(uN+U<<2)))
	la = *(*int32)(unsafe.Add(a, uint32(e1)))
	if la < 1073741824 {
		e3 = e1
		lc = la
		goto bx
	}
	e4 = e1
by:
	n = e4
	gj = U + 1
eW:
	oF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	xg = m.G13
	if oF == xg {
		goto eX
	}
	xh = m.G11
	if oF != xh {
		goto eY
	}
	oG = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if oG != 2 {
		bQ = oG
		goto bz
	}
	oH = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(oH)))
	oI = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < oI {
		oJ = oH
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = oI + 1
	xi = *(*int32)(unsafe.Add(a, uint32(n)+12))
	oJ = xi
eZ:
	gk = *(*int32)(unsafe.Add(a, uint32(oJ)+4))
	oK = *(*int32)(unsafe.Add(a, uint32(gk)))
	if oK <= 1073741823 {
		oR = dg
		gn = gk
		oS = oK
		goto bA
	}
	bR = dg
	bS = gk
bB:
	oT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < oT {
		av = bR
		bU = bS
		goto u
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = oU
	if oU == 0 {
		o5 = bR
		o6 = n
		o7 = bS
		goto bC
	}
	av = bR
	bU = bS
u:
	di = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = av
	if di == 0 {
		goto ac
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < o8 {
		goto ac
	}
	o9 = o8 + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = o9
	if o9 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
ac:
	dj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bU
	if dj == 0 {
		goto ad
	}
	pa = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < pa {
		goto ad
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = pb
	if pb != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
ad:
	dk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+308))
	xx = *(*int32)(unsafe.Add(a, uint32(bV)+16))
	gq = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	if xx <= gq {
		goto e0
	}
	pc = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < pc {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = pc + 1
e1:
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = gq + 1
	xy = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	*(*int32)(unsafe.Add(a, uint32(xy+gq<<2))) = dk
	K = av
	U = gj
	goto bv
eS:
	eZ = m.Env.PyObject_GetIter(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = eZ
	if eZ == 0 {
		p = l0
		q = l1
		o = b
		r = k1
		s = d
		t = 0
		u = aN
		goto c
	}
	uJ = *(*int32)(unsafe.Add(a, uint32(eZ)+4))
	k7 = *(*int32)(unsafe.Add(a, uint32(uJ)+112))
	if k7 == 0 {
		goto t
	}
	uK = *(*int32)(unsafe.Add(a, uint32(F)))
	e0 = uK
	cR = -1
	cS = k7
	goto eT
ae:
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+312))
	lg = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < lg {
		goto bD
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = lh
	if lh != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
bD:
	cU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	uR = *(*int32)(unsafe.Add(a, uint32(b)+308))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = uR
	li = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = li
	if cU == li {
		goto af
	}
	lj = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < lj {
		goto af
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = lk
	if lk != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
af:
	ll = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ll
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	uS = *(*int32)(unsafe.Add(a, uint32(e6)+8))
	if uS == ll {
		goto e2
	}
	uT = *(*int32)(unsafe.Add(a, uint32(e6)+12))
	e7 = *(*int32)(unsafe.Add(a, uint32(uT)))
	lm = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < lm {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(e7))) = lm + 1
e3:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = e7
e4:
	e8 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = e8
	if e8 != 0 {
		goto e5
	}
	p = l0
	q = l1
	o = b
	r = 1344
	s = d
	t = 0
	u = aN
	goto c
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	goto ae
eU:
	ld = m.T0[bw].(func(*base.Module, int32) int32)(m, bx)
	a = m.M
	if ld != 0 {
		n = ld
		gj = U
		goto eW
	}
	le = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = le
	lf = m.Env.PyErr_Occurred(m)
	a = m.M
	if lf == le {
		goto ae
	}
	uO = m.G15
	uP = *(*int32)(unsafe.Add(a, uint32(uO)))
	uQ = Fn4694(m, lf, uP)
	a = m.M
	if uQ == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ae
bx:
	*(*int32)(unsafe.Add(a, uint32(e3))) = lc + 1
	e4 = e3
	goto by
eV:
	if k9 <= U {
		goto bw
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(bx+U<<2+16)))
	lb = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < lb {
		e4 = e2
		goto by
	}
	e3 = e2
	lc = lb
	goto bx
e2:
	ln = 0
	lo = Fn4968(m, e6, ln)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = lo
	if lo != 0 {
		goto e4
	}
	g = 1344
	h = d
	i = ln
	j = 0
	goto b
e5:
	uU = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[134])))
	lp = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < lp {
		cV = e8
		lq = e9
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(e9))) = lp + 1
	uV = m.G1
	uW = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[134])))
	uX = *(*int32)(unsafe.Add(a, uint32(b)+312))
	cV = uX
	lq = uW
e6:
	*(*int32)(unsafe.Add(a, uint32(cV)+16)) = lq
	uY = *(*int32)(unsafe.Add(a, uint32(b)+308))
	*(*int32)(unsafe.Add(a, uint32(cV)+20)) = uY
	cW = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cV
	lr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = lr
	if cW == lr {
		goto ag
	}
	ls = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < ls {
		goto ag
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = lt
	if lt != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
ag:
	lu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = lu
	lv = m.G1
	uZ = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[123])))
	fa = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[135])))
	u0 = *(*int32)(unsafe.Add(a, uint32(fa)+12))
	by = m.Env.X_PyDict_GetItem_KnownHash(m, uZ, fa, u0)
	a = m.M
	if by == lu {
		goto e7
	}
	lw = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < lw {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = lw + 1
e8:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = by
	lA = by
e9:
	cX = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = lA
	if cX == 0 {
		goto ah
	}
	lB = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < lB {
		goto ah
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = lC
	if lC != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
ah:
	lD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = lD
	lE = m.G1
	u4 = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[123])))
	fc = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[129])))
	u5 = *(*int32)(unsafe.Add(a, uint32(fc)+12))
	bz = m.Env.X_PyDict_GetItem_KnownHash(m, u4, fc, u5)
	a = m.M
	if bz == lD {
		goto fa
	}
	lF = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < lF {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = lF + 1
fb:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bz
	lI = bz
fc:
	fe = 1346
	cY = 0
	u9 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	lJ = m.Env.PyObject_IsInstance(m, u9, lI)
	a = m.M
	if lJ != -1 {
		goto fd
	}
	g = fe
	h = d
	i = 0
	j = cY
	goto b
e7:
	lx = m.Env.PyErr_Occurred(m)
	a = m.M
	if lx == 0 {
		goto bE
	}
	u1 = m.G20
	u2 = *(*int32)(unsafe.Add(a, uint32(u1)))
	u3 = m.Env.PyErr_GivenExceptionMatches(m, lx, u2)
	a = m.M
	if u3 != 0 {
		goto fe
	}
	ly = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = ly
	lz = ly
ff:
	p = l0
	q = l1
	o = b
	r = 1345
	s = d
	t = 0
	u = lz
	goto c
bE:
	fb = Fn4666(m, fa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = fb
	if fb != 0 {
		lA = fb
		goto e9
	}
	lz = aN
	goto ff
fe:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bE
ai:
	p = l0
	q = l1
	o = b
	r = 1346
	s = d
	t = 0
	u = gi
	goto c
fa:
	lG = m.Env.PyErr_Occurred(m)
	a = m.M
	if lG == 0 {
		goto bF
	}
	u6 = m.G20
	u7 = *(*int32)(unsafe.Add(a, uint32(u6)))
	u8 = m.Env.PyErr_GivenExceptionMatches(m, lG, u7)
	a = m.M
	if u8 != 0 {
		goto fg
	}
	lH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = lH
	gi = lH
	goto ai
bF:
	fd = Fn4666(m, fc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = fd
	if fd == 0 {
		gi = aN
		goto ai
	}
	lI = fd
	goto fc
fg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bF
fd:
	ff = *(*int32)(unsafe.Add(a, uint32(b)+312))
	lK = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < lK {
		goto bG
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = lL
	if lL != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
bG:
	lM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = lM
	if lJ == lM {
		goto bH
	}
	lN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = lN
	lO = m.G1
	va = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[123])))
	fg = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[128])))
	vb = *(*int32)(unsafe.Add(a, uint32(fg)+12))
	bA = m.Env.X_PyDict_GetItem_KnownHash(m, va, fg, vb)
	a = m.M
	if bA == lN {
		goto fh
	}
	lP = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < lP {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = lP + 1
fi:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bA
	V = bA
fj:
	vf = *(*int32)(unsafe.Add(a, uint32(V)+4))
	vg = m.G32
	if vf == vg {
		goto fk
	}
	cZ = dH
	c0 = -2147483647
	au = V
aj:
	vh = *(*int32)(unsafe.Add(a, uint32(b)+308))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = vh
	vi = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = vi
	lV = 0
	vj = Fn4655(m, au, cZ, c0, lV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = vj
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if c1 == lV {
		goto ak
	}
	lW = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < lW {
		goto ak
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = lX
	if lX != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 0
	lY = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < lY {
		goto bI
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = lZ
	if lZ != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bI:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = fm
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if c2 == fm {
		gi = fm
		goto ai
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < l3 {
		l4 = c2
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = l3 + 1
	vk = *(*int32)(unsafe.Add(a, uint32(b)+312))
	l4 = vk
fl:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l4
	if c3 == 0 {
		goto al
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < l5 {
		goto al
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = l6
	if l6 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
al:
	vl = m.G26
	aP = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if vl == aP {
		goto bJ
	}
	vm = m.G14
	if aP == vm {
		goto bJ
	}
	vn = m.G5
	if aP != vn {
		goto fm
	}
bJ:
	vo = m.G26
	c4 = aP
	l9 = base.B2i32(aP != vo)
fn:
	ma = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < ma {
		goto bK
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = mb
	if mb != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 0
	if l9 != 0 {
		goto bH
	}
	mc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = mc
	md = m.G1
	vq = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[123])))
	fn = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[136])))
	vr = *(*int32)(unsafe.Add(a, uint32(fn)+12))
	bB = m.Env.X_PyDict_GetItem_KnownHash(m, vq, fn, vr)
	a = m.M
	if bB == mc {
		goto fo
	}
	me = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < me {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = me + 1
fp:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bB
	c5 = bB
fq:
	vv = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if vv != 0 {
		goto fr
	}
	mh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = mh + 22211
	vw = m.G43
	vx = *(*int32)(unsafe.Add(a, uint32(vw)))
	vy = m.Env.PyErr_Format(m, vx, mh+10539, b+144)
	a = m.M
	e = 1348
	f = d
	goto a
bH:
	mA = m.G1
	vE = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[123])))
	fv = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[129])))
	vF = *(*int32)(unsafe.Add(a, uint32(fv)+12))
	bC = m.Env.X_PyDict_GetItem_KnownHash(m, vE, fv, vF)
	a = m.M
	if bC == 0 {
		goto fs
	}
	mB = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < mB {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = mB + 1
ft:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bC
	mF = bC
fu:
	vJ = *(*int32)(unsafe.Add(a, uint32(c)+72))
	mG = m.Env.PyObject_IsInstance(m, vJ, mF)
	a = m.M
	if mG != -1 {
		goto fv
	}
	g = 1350
	h = d
	i = 0
	j = cY
	goto b
fh:
	lQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if lQ == 0 {
		goto bL
	}
	vc = m.G20
	vd = *(*int32)(unsafe.Add(a, uint32(vc)))
	ve = m.Env.PyErr_GivenExceptionMatches(m, lQ, vd)
	a = m.M
	if ve != 0 {
		goto fw
	}
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = fh
	g = fe
	h = d
	i = fh
	j = fh
	goto b
bL:
	fi = Fn4666(m, fg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = fi
	if fi != 0 {
		V = fi
		goto fj
	}
	g = fe
	h = d
	i = 0
	j = cY
	goto b
fw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bL
fk:
	fj = *(*int32)(unsafe.Add(a, uint32(V)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = fj
	aO = *(*int32)(unsafe.Add(a, uint32(V)+8))
	lR = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < lR {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(fj))) = lR + 1
fx:
	lS = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < lS {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = lS + 1
fy:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aO
	fk = 2
	fl = b + 272
	lT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < lT {
		cZ = fl
		c0 = fk
		au = aO
		goto aj
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = lU
	if lU != 0 {
		cZ = fl
		c0 = fk
		au = aO
		goto aj
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	cZ = fl
	c0 = fk
	au = aO
	goto aj
fm:
	l7 = 0
	l8 = m.Env.PyObject_IsTrue(m, aP)
	a = m.M
	if !(l7 <= l8) {
		g = 1346
		h = d
		i = l7
		j = 0
		goto b
	}
	vp = *(*int32)(unsafe.Add(a, uint32(b)+312))
	c4 = vp
	l9 = base.B2i32(l8 == 0)
	goto fn
fr:
	vz = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	vA = m.G32
	if vz != vA {
		c6 = -2147483645
		c7 = g2
		W = 0
		goto am
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aQ
	fp = *(*int32)(unsafe.Add(a, uint32(c5)+8))
	mi = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < mi {
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = mi + 1
fz:
	mj = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < mj {
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(fp))) = mj + 1
fA:
	fq = *(*int32)(unsafe.Add(a, uint32(b)+308))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = fp
	fr = 4
	fs = b + 272
	mk = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < mk {
		c6 = fr
		c7 = fs
		W = aQ
		goto am
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = ml
	if ml != 0 {
		c6 = fr
		c7 = fs
		W = aQ
		goto am
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
	c6 = fr
	c7 = fs
	W = aQ
am:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = W
	vB = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = vB
	yX = *(*int64)(unsafe.Add(a, uint32(c)+68))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = yX
	vC = *(*int32)(unsafe.Add(a, uint32(b)+308))
	mm = 0
	vD = Fn4655(m, vC, c7, c6, mm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = vD
	if W == mm {
		goto an
	}
	mn = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < mn {
		goto an
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = mo
	if mo != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
an:
	mp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = mp
	ft = *(*int32)(unsafe.Add(a, uint32(b)+308))
	mq = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < mq {
		goto bM
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = mr
	if mr != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 0
	ms = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if ms != 0 {
		goto fB
	}
	ae = l0
	af = l1
	ag = b
	ah = 1348
	ai = d
	aj = mp
	ak = 0
	goto i
fC:
	e = 1348
	f = d
	goto a
fo:
	mf = m.Env.PyErr_Occurred(m)
	a = m.M
	if mf == 0 {
		goto bN
	}
	vs = m.G20
	vt = *(*int32)(unsafe.Add(a, uint32(vs)))
	vu = m.Env.PyErr_GivenExceptionMatches(m, mf, vt)
	a = m.M
	if vu != 0 {
		goto fD
	}
	mg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = mg
	qp = d
	qq = mg
	goto az
bN:
	fo = Fn4666(m, fn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = fo
	if fo == 0 {
		goto fC
	}
	c5 = fo
	goto fq
fD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bN
fB:
	mt = Fn4994(m, l0, ms, b+316)
	a = m.M
	fu = *(*int32)(unsafe.Add(a, uint32(b)+312))
	mu = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < mu {
		goto bO
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = mv
	if mv != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
bO:
	mw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = mw
	if mt == 1 {
		goto fE
	}
	if mt != 0 {
		p = l0
		q = l1
		o = b
		r = 1348
		s = d
		t = 0
		u = mw
		goto c
	}
	mz = *(*int32)(unsafe.Add(a, uint32(b)+316))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = mz
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = 0
	as = mz
	eK = 1
	aM = E
	goto aB
fE:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = cK
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c8 == 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	mx = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < mx {
		goto ao
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = my
	if my != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	dG = b
	goto x
fs:
	mC = m.Env.PyErr_Occurred(m)
	a = m.M
	if mC == 0 {
		goto bP
	}
	vG = m.G20
	vH = *(*int32)(unsafe.Add(a, uint32(vG)))
	vI = m.Env.PyErr_GivenExceptionMatches(m, mC, vH)
	a = m.M
	if vI != 0 {
		goto fF
	}
	mD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = mD
	mE = mD
fG:
	p = l0
	q = l1
	o = b
	r = 1350
	s = d
	t = 0
	u = mE
	goto c
bP:
	fw = Fn4666(m, fv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = fw
	if fw != 0 {
		mF = fw
		goto fu
	}
	mE = 0
	goto fG
fF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bP
fv:
	fx = *(*int32)(unsafe.Add(a, uint32(b)+312))
	mH = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < mH {
		goto bQ
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = mI
	if mI != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
bQ:
	mJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = mJ
	if mG == mJ {
		goto fH
	}
	vK = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(vK)+uint32(_consts[132])))
	fy = *(*int32)(unsafe.Add(a, uint32(c)+48))
	vL = *(*int32)(unsafe.Add(a, uint32(fy)+4))
	mL = *(*int32)(unsafe.Add(a, uint32(vL)+72))
	if mL == 0 {
		goto fI
	}
	vM = m.T0[mL].(func(*base.Module, int32, int32) int32)(m, fy, mK)
	a = m.M
	fz = vM
fJ:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = fz
	if fz != 0 {
		goto fK
	}
	mM = 0
	p = l0
	q = l1
	o = b
	r = 1351
	s = d
	t = mM
	u = mM
	goto c
bR:
	g = 1351
	h = d
	i = oE
	j = 0
	goto b
fH:
	nI = m.G1
	wn = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[123])))
	fT = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[135])))
	wo = *(*int32)(unsafe.Add(a, uint32(fT)+12))
	bJ = m.Env.X_PyDict_GetItem_KnownHash(m, wn, fT, wo)
	a = m.M
	if bJ == 0 {
		goto fL
	}
	fU = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < fU {
		bK = bJ
		dc = fU
		goto bS
	}
	nJ = fU + 1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = nJ
	bK = bJ
	dc = nJ
bS:
	wt = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if 1073741823 < dc {
		goto bT
	}
	nL = dc + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = nL
	if nL != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
bT:
	if wt == bK {
		N = K
		O = E
		goto e
	}
	wu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	wv = *(*int32)(unsafe.Add(a, uint32(wu)+4))
	ww = int32(*(*uint8)(unsafe.Add(a, uint32(wv)+87)))
	if ww&8 != 0 {
		N = K
		O = E
		goto e
	}
	Fn4922(m, l1, b+300, b+296, b+292)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = G
	nM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < nM {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = nM + 1
fM:
	nN = -1
	fW = 0
fN:
	nO = nN + 1
	wx = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if wx <= nO {
		goto fO
	}
	wy = *(*int32)(unsafe.Add(a, uint32(G)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(wy+fW)))
	nP = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < nP {
		goto fP
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = nP + 1
fP:
	de = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = dd
	if de == 0 {
		goto ap
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < nQ {
		goto ap
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = nR
	if nR != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	nS = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < nS {
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = nS + 1
fQ:
	nT = m.G1
	wz = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[123])))
	fX = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[135])))
	wA = *(*int32)(unsafe.Add(a, uint32(fX)+12))
	bL = m.Env.X_PyDict_GetItem_KnownHash(m, wz, fX, wA)
	a = m.M
	if bL == 0 {
		goto fR
	}
	nU = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < nU {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = nU + 1
fS:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bL
	nY = bL
fT:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = nY
	wE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = wE
	wF = m.G1
	wG = *(*int32)(unsafe.Add(a, uint32(wF)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = Z
	wH = m.Env.PyObject_VectorcallMethod(m, wG, b+272, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = wH
	nZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < nZ {
		goto bU
	}
	n0 = nZ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = n0
	if n0 != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bU:
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+308))
	n1 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < n1 {
		goto bV
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = n2
	if n2 != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, fZ)
	a = m.M
bV:
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = df
	n3 = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if n3 != 0 {
		goto fU
	}
	aR = 1358
	bO = df
v:
	Fn4616(m, bO)
	a = m.M
	aS = 0
	Fn4616(m, aS)
	a = m.M
	wX = *(*int32)(unsafe.Add(a, uint32(b)+312))
	Fn4616(m, wX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = aS
	wY = *(*int32)(unsafe.Add(a, uint32(b)+308))
	Fn4616(m, wY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = aS
	wZ = *(*int32)(unsafe.Add(a, uint32(b)+304))
	Fn4616(m, wZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aS
	w0 = m.G4
	w1 = *(*int32)(unsafe.Add(a, uint32(w0)))
	w2 = Fn4923(m, l1, w1)
	a = m.M
	if w2 == aS {
		gf = aR
		goto bW
	}
	ga = m.G1
	Fn4659(m, ga+22926, aR, ga+1823)
	a = m.M
	Fn4920(m, l1, b+304, b+312, b+308)
	a = m.M
	gb = 1364
	w3 = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[138])))
	aa = Fn4654(m, w3)
	a = m.M
	if aa == 0 {
		gf = gb
		goto bW
	}
	w4 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	w5 = m.G32
	if w4 == w5 {
		goto fV
	}
	bP = aa
	or = -2147483647
	ge = 0
	os = dH
fW:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ge
	w6 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = w6
	aT = Fn4655(m, bP, os, or, 0)
	a = m.M
	Fn4616(m, ge)
	a = m.M
	ot = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ot {
		goto bX
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = ou
	if ou != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
bX:
	if aT != 0 {
		goto fX
	}
	gf = gb
bW:
	oC = gf
	oD = 0
fY:
	xd = *(*int32)(unsafe.Add(a, uint32(b)+300))
	xe = *(*int32)(unsafe.Add(a, uint32(b)+296))
	xf = *(*int32)(unsafe.Add(a, uint32(b)+292))
	Fn4924(m, l1, xd, xe, xf)
	a = m.M
	g = oC
	h = d
	i = oD
	j = aS
	goto b
fI:
	vN = m.Env.PyObject_GetAttr(m, fy, mK)
	a = m.M
	fz = vN
	goto fJ
fK:
	fA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	vO = *(*int32)(unsafe.Add(a, uint32(fA)+8))
	if vO == 0 {
		goto fZ
	}
	vP = *(*int32)(unsafe.Add(a, uint32(fA)+12))
	fB = *(*int32)(unsafe.Add(a, uint32(vP)))
	mN = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < mN {
		goto f0
	}
	*(*int32)(unsafe.Add(a, uint32(fB))) = mN + 1
f0:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = fB
f1:
	mP = m.G1
	vQ = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[123])))
	fD = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[135])))
	vR = *(*int32)(unsafe.Add(a, uint32(fD)+12))
	bD = m.Env.X_PyDict_GetItem_KnownHash(m, vQ, fD, vR)
	a = m.M
	if bD == 0 {
		goto f2
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < mQ {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = mQ + 1
f3:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bD
	mT = bD
f4:
	L = 1351
	X = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if X == 0 {
		e = L
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = mT
	vV = *(*int32)(unsafe.Add(a, uint32(b)+308))
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = vV
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 0
	vW = *(*int32)(unsafe.Add(a, uint32(c)+60))
	vX = *(*int32)(unsafe.Add(a, uint32(b)+312))
	mU = m.Env.PyDict_GetItemWithError(m, vW, vX)
	a = m.M
	if mU != 0 {
		l = mU
		goto f5
	}
	vY = m.Env.PyErr_Occurred(m)
	a = m.M
	if vY != 0 {
		goto f6
	}
	l = X
f5:
	mV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < mV {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = mV + 1
f7:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = l
	fF = *(*int32)(unsafe.Add(a, uint32(b)+312))
	mW = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < mW {
		goto bY
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = mX
	if mX != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 0
	mY = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < mY {
		goto bZ
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = mZ
	if mZ != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bZ:
	m0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	vZ = m.G13
	if m0 == vZ {
		goto f8
	}
	v0 = m.G11
	if m0 != v0 {
		goto f9
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if m1 != 2 {
		bE = m1
		goto b0
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	fG = *(*int32)(unsafe.Add(a, uint32(m2)))
	m3 = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < m3 {
		m4 = m2
		goto ga
	}
	*(*int32)(unsafe.Add(a, uint32(fG))) = m3 + 1
	v1 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m4 = v1
ga:
	fH = *(*int32)(unsafe.Add(a, uint32(m4)+4))
	m5 = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < m5 {
		goto gb
	}
	*(*int32)(unsafe.Add(a, uint32(fH))) = m5 + 1
gb:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = fH
	bF = fG
b1:
	nc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < nc {
		bG = bF
		bH = b + 304
		goto w
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = nd
	ne = b + 304
	if nd == 0 {
		nt = l
		nu = bF
		nv = ne
		goto b2
	}
	bG = bF
	bH = ne
w:
	nw = 0
	*(*int32)(unsafe.Add(a, uint32(bH))) = nw
	da = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bG
	if da == nw {
		goto aq
	}
	nx = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < nx {
		goto aq
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = ny
	if ny != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
aq:
	fP = *(*int32)(unsafe.Add(a, uint32(c)+84))
	wi = *(*int32)(unsafe.Add(a, uint32(b)+312))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = wi
	nz = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < nz {
		goto b3
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(fP))) = nA
	if nA != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
b3:
	nB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = nB
	bI = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bI
	if bI != 0 {
		goto gc
	}
	g = 1352
	h = d
	i = nB
	j = 0
	goto b
fZ:
	fC = 0
	mO = Fn4968(m, fA, fC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = mO
	if mO == fC {
		oE = fC
		goto bR
	}
	goto f1
b2:
	m.Env.X_Py_Dealloc(m, nt)
	a = m.M
	bG = nu
	bH = nv
	goto w
f9:
	nf = m.Env.PyObject_GetIter(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = nf
	if nf == 0 {
		e = L
		f = d
		goto a
	}
	ng = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ng {
		goto b4
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = nh
	if nh != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
b4:
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = fK
	ni = *(*int32)(unsafe.Add(a, uint32(b)+308))
	v9 = *(*int32)(unsafe.Add(a, uint32(ni)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(v9)+112))
	Y = m.T0[fL].(func(*base.Module, int32) int32)(m, ni)
	a = m.M
	if Y == fK {
		nk = fK
		goto gd
	}
	wa = *(*int32)(unsafe.Add(a, uint32(b)+308))
	nj = m.T0[fL].(func(*base.Module, int32) int32)(m, wa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = nj
	if nj != 0 {
		goto ge
	}
	nk = 1
gd:
	fM = *(*int32)(unsafe.Add(a, uint32(b)+308))
	nl = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < nl {
		goto b5
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = nm
	if nm != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
b5:
	fN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = fN
	wb = Fn4931(m)
	a = m.M
	if wb != 0 {
		g = L
		h = d
		i = Y
		j = fN
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = nk
	nn = m.G1
	if Y != 0 {
		goto gf
	}
	no = 29040
gg:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = nn + no
	wc = m.G34
	wd = *(*int32)(unsafe.Add(a, uint32(wc)))
	we = m.Env.PyErr_Format(m, wd, nn+55460, b+128)
	a = m.M
	g = L
	h = d
	i = Y
	j = fN
	goto b
gh:
	c9 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	na = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < na {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = na + 1
gi:
	fJ = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = fJ
	nb = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < nb {
		bF = c9
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(fJ))) = nb + 1
	bF = c9
	goto b1
b0:
	if bE < 3 {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	v2 = m.G1
	v3 = m.G34
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)))
	v5 = m.Env.PyErr_Format(m, v4, v2+106415, b+96)
	a = m.M
	e = L
	f = d
	goto a
f8:
	m7 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if m7 == 2 {
		goto gh
	}
	bE = m7
	goto b0
f6:
	m6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = m6
	g = L
	h = d
	i = X
	j = m6
	goto b
gk:
	e = 1351
	f = d
	goto a
f2:
	mR = m.Env.PyErr_Occurred(m)
	a = m.M
	if mR == 0 {
		goto b6
	}
	vS = m.G20
	vT = *(*int32)(unsafe.Add(a, uint32(vS)))
	vU = m.Env.PyErr_GivenExceptionMatches(m, mR, vT)
	a = m.M
	if vU != 0 {
		goto gl
	}
	mS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = mS
	oE = mS
	goto bR
b6:
	fE = Fn4666(m, fD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = fE
	if fE == 0 {
		goto gk
	}
	mT = fE
	goto f4
gl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b6
gj:
	fI = 0
	if bE < fI {
		aY = L
		aZ = d
		a0 = fI
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bE
	m8 = m.G1
	if bE == 1 {
		goto gm
	}
	m9 = 29040
gn:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = m8 + m9
	v6 = m.G34
	v7 = *(*int32)(unsafe.Add(a, uint32(v6)))
	v8 = m.Env.PyErr_Format(m, v7, m8+55460, b+112)
	a = m.M
	g = L
	h = d
	i = fI
	j = 0
	goto b
gm:
	m9 = 106951
	goto gn
ge:
	np = 0
	wf = *(*int32)(unsafe.Add(a, uint32(b)+308))
	wg = m.T0[fL].(func(*base.Module, int32) int32)(m, wf)
	a = m.M
	wh = Fn4934(m, wg, 2)
	a = m.M
	if wh < np {
		g = L
		h = d
		i = Y
		j = np
		goto b
	}
	fO = *(*int32)(unsafe.Add(a, uint32(b)+308))
	nq = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < nq {
		bG = Y
		bH = b + 308
		goto w
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(fO))) = nr
	ns = b + 308
	if nr != 0 {
		bG = Y
		bH = ns
		goto w
	}
	nt = fO
	nu = Y
	nv = ns
	goto b2
gf:
	no = 106951
	goto gg
gc:
	wj = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(wj)+uint32(_consts[134])))
	nC = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < nC {
		nD = fQ
		goto gp
	}
	*(*int32)(unsafe.Add(a, uint32(fQ))) = nC + 1
	wk = m.G1
	wl = *(*int32)(unsafe.Add(a, uint32(wk)+uint32(_consts[134])))
	nD = wl
gp:
	*(*int32)(unsafe.Add(a, uint32(bI)+16)) = nD
	fR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	nE = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < nE {
		nF = fR
		goto gq
	}
	*(*int32)(unsafe.Add(a, uint32(fR))) = nE + 1
	wm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	nF = wm
gq:
	*(*int32)(unsafe.Add(a, uint32(bI)+20)) = nF
	fS = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bI
	nG = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < nG {
		N = K
		O = E
		goto e
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = nH
	if nH != 0 {
		N = K
		O = E
		goto e
	}
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
	N = K
	O = E
	goto e
fL:
	nK = m.Env.PyErr_Occurred(m)
	a = m.M
	if nK == 0 {
		goto b7
	}
	wp = m.G20
	wq = *(*int32)(unsafe.Add(a, uint32(wp)))
	wr = m.Env.PyErr_GivenExceptionMatches(m, nK, wq)
	a = m.M
	if wr != 0 {
		goto gr
	}
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = fV
	g = 1353
	h = d
	i = fV
	j = fV
	goto b
b7:
	db = Fn4666(m, fT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = db
	if db != 0 {
		goto gs
	}
	g = 1353
	h = d
	i = 0
	j = cY
	goto b
gr:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b7
gs:
	ws = *(*int32)(unsafe.Add(a, uint32(db)))
	bK = db
	dc = ws
	goto bS
b8:
	*(*int32)(unsafe.Add(a, uint32(ok))) = 0
	aR = ol
	bO = om
	goto v
j:
	wU = *(*int32)(unsafe.Add(a, uint32(b)+300))
	Fn4616(m, wU)
	a = m.M
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = f9
	wV = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Fn4616(m, wV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = f9
	wW = *(*int32)(unsafe.Add(a, uint32(b)+292))
	Fn4616(m, wW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f9
	N = K
	O = E
	goto e
b9:
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto j
gt:
	f3 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = f3
	if f3 != 0 {
		goto gu
	}
	aR = 1360
	bO = df
	goto v
fO:
	nW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < nW {
		goto j
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = nX
	if nX != 0 {
		goto j
	}
	goto b9
fR:
	nV = m.Env.PyErr_Occurred(m)
	a = m.M
	if nV == 0 {
		goto ca
	}
	wB = m.G20
	wC = *(*int32)(unsafe.Add(a, uint32(wB)))
	wD = m.Env.PyErr_GivenExceptionMatches(m, nV, wC)
	a = m.M
	if wD != 0 {
		goto gv
	}
	ok = b + 308
	ol = 1358
	om = Z
	goto b8
ca:
	fY = Fn4666(m, fX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = fY
	if fY != 0 {
		nY = fY
		goto fT
	}
	aR = 1358
	bO = Z
	goto v
gv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ca
fU:
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = n3
	n4 = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < n4 {
		goto cb
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(f0))) = n5
	if n5 != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
cb:
	n6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = n6
	n7 = m.G1
	wI = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[123])))
	f1 = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[135])))
	wJ = *(*int32)(unsafe.Add(a, uint32(f1)+12))
	bM = m.Env.X_PyDict_GetItem_KnownHash(m, wI, f1, wJ)
	a = m.M
	if bM == n6 {
		goto gw
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < n8 {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = n8 + 1
gx:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bM
	bN = bM
gy:
	wN = *(*int32)(unsafe.Add(a, uint32(c)+84))
	oa = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < oa {
		goto cc
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = ob
	if ob != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 0
	if wN == bN {
		nN = nO
		fW = fW + 4
		goto fN
	}
	goto gt
gw:
	n9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if n9 == 0 {
		goto cd
	}
	wK = m.G20
	wL = *(*int32)(unsafe.Add(a, uint32(wK)))
	wM = m.Env.PyErr_GivenExceptionMatches(m, n9, wL)
	a = m.M
	if wM != 0 {
		goto gz
	}
	ok = b + 312
	ol = 1359
	om = 0
	goto b8
cd:
	f2 = Fn4666(m, f1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = f2
	if f2 != 0 {
		bN = f2
		goto gy
	}
	aR = 1359
	bO = df
	goto v
gz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cd
gu:
	wO = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(wO)+uint32(_consts[134])))
	oc = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < oc {
		f5 = f3
		od = f4
		goto gA
	}
	*(*int32)(unsafe.Add(a, uint32(f4))) = oc + 1
	wP = m.G1
	wQ = *(*int32)(unsafe.Add(a, uint32(wP)+uint32(_consts[134])))
	wR = *(*int32)(unsafe.Add(a, uint32(b)+312))
	f5 = wR
	od = wQ
gA:
	*(*int32)(unsafe.Add(a, uint32(f5)+16)) = od
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	oe = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < oe {
		f7 = f5
		of = f6
		goto gB
	}
	*(*int32)(unsafe.Add(a, uint32(f6))) = oe + 1
	wS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	wT = *(*int32)(unsafe.Add(a, uint32(b)+312))
	f7 = wT
	of = wS
gB:
	*(*int32)(unsafe.Add(a, uint32(f7)+20)) = of
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = f7
	og = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < og {
		goto ce
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(f8))) = oh
	if oh != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, f8)
	a = m.M
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 0
	oi = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < oi {
		goto j
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = oj
	if oj != 0 {
		goto j
	}
	goto b9
fX:
	w7 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	w8 = Fn4952(m, w7, aT)
	a = m.M
	if w8 == -1 {
		oC = gb
		oD = aT
		goto fY
	}
	ov = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ov {
		goto cf
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ow
	if ow != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
cf:
	gg = *(*int32)(unsafe.Add(a, uint32(b)+304))
	ox = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < ox {
		goto cg
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = oy
	if oy != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	gh = *(*int32)(unsafe.Add(a, uint32(b)+312))
	oz = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < oz {
		goto ch
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(gh))) = oA
	if oA != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, gh)
	a = m.M
ch:
	oB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = oB
	w9 = *(*int32)(unsafe.Add(a, uint32(b)+308))
	Fn4616(m, w9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = oB
	xa = *(*int32)(unsafe.Add(a, uint32(b)+300))
	xb = *(*int32)(unsafe.Add(a, uint32(b)+296))
	xc = *(*int32)(unsafe.Add(a, uint32(b)+292))
	Fn4924(m, l1, xa, xb, xc)
	a = m.M
	kx = K
	at = E
	goto ex
fV:
	gc = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	gd = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	on = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < on {
		goto gC
	}
	*(*int32)(unsafe.Add(a, uint32(gd))) = on + 1
gC:
	oo = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < oo {
		goto gD
	}
	*(*int32)(unsafe.Add(a, uint32(gc))) = oo + 1
gD:
	op = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < op {
		goto ci
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = oq
	if oq != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ci:
	bP = gc
	or = 2
	ge = gd
	os = b + 272
	goto fW
bC:
	m.Env.X_Py_Dealloc(m, o6)
	a = m.M
	av = o5
	bU = o7
	goto u
eY:
	y = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if y == 0 {
		pd = n
		goto br
	}
	oV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < oV {
		goto cj
	}
	oW = oV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = oW
	if oW != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
cj:
	xq = *(*int32)(unsafe.Add(a, uint32(y)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(xq)+112))
	ab = m.T0[gp].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if ab != 0 {
		goto gE
	}
	oX = 0
gF:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 0
	oY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < oY {
		goto ck
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = oZ
	if oZ != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ck:
	o0 = 1343
	xr = Fn4931(m)
	a = m.M
	if xr != 0 {
		aB = ab
		aC = o0
		aD = d
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = oX
	o1 = m.G1
	if ab != 0 {
		goto gG
	}
	o2 = 29040
gH:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o1 + o2
	xs = m.G34
	xt = *(*int32)(unsafe.Add(a, uint32(xs)))
	xu = m.Env.PyErr_Format(m, xt, o1+55460, b+32)
	a = m.M
	aB = ab
	aC = o0
	aD = d
	goto g
bA:
	*(*int32)(unsafe.Add(a, uint32(gn))) = oS + 1
	bR = oR
	bS = gn
	goto bB
gI:
	dh = *(*int32)(unsafe.Add(a, uint32(n)+16))
	oP = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < oP {
		goto gJ
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = oP + 1
gJ:
	gm = *(*int32)(unsafe.Add(a, uint32(n)+20))
	oQ = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741824 <= oQ {
		bR = dh
		bS = gm
		goto bB
	}
	oR = dh
	gn = gm
	oS = oQ
	goto bA
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = n
	if bQ < 3 {
		goto gK
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	xj = m.G1
	xk = m.G34
	xl = *(*int32)(unsafe.Add(a, uint32(xk)))
	xm = m.Env.PyErr_Format(m, xl, xj+106415, b)
	a = m.M
	goto t
eX:
	oL = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if oL == 2 {
		goto gI
	}
	bQ = oL
	goto bz
gK:
	gl = 0
	oM = 1343
	if bQ < gl {
		aY = oM
		aZ = d
		a0 = gl
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bQ
	oN = m.G1
	if bQ == 1 {
		goto gL
	}
	oO = 29040
gM:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = oN + oO
	xn = m.G34
	xo = *(*int32)(unsafe.Add(a, uint32(xn)))
	xp = m.Env.PyErr_Format(m, xo, oN+55460, b+16)
	a = m.M
	g = oM
	h = d
	i = gl
	j = 0
	goto b
gL:
	oO = 106951
	goto gM
gN:
	xv = m.T0[gp].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	xw = Fn4934(m, xv, 2)
	a = m.M
	if xw < 0 {
		goto eC
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < o3 {
		av = ab
		bU = bT
		goto u
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = o4
	if o4 != 0 {
		av = ab
		bU = bT
		goto u
	}
	o5 = ab
	o6 = y
	o7 = bT
	goto bC
gE:
	bT = m.T0[gp].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if bT != 0 {
		goto gN
	}
	oX = 1
	goto gF
gG:
	o2 = 106951
	goto gH
e0:
	xz = m.Env.PyList_Append(m, bV, dk)
	a = m.M
	if xz == 0 {
		K = av
		U = gj
		goto bv
	}
	goto eD
F:
	goto ew
cJ:
	pn = m.Env.PyErr_Occurred(m)
	a = m.M
	if pn == 0 {
		goto cl
	}
	xF = m.G20
	xG = *(*int32)(unsafe.Add(a, uint32(xF)))
	xH = m.Env.PyErr_GivenExceptionMatches(m, pn, xG)
	a = m.M
	if xH != 0 {
		goto gO
	}
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = gv
	g = 1366
	h = d
	i = gv
	j = gv
	goto b
cl:
	gw = Fn4666(m, gu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = gw
	if gw == 0 {
		goto F
	}
	ac = gw
	goto cL
gO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cl
cM:
	gx = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = gx
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	po = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < po {
		goto gP
	}
	*(*int32)(unsafe.Add(a, uint32(gx))) = po + 1
gP:
	pp = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < pp {
		goto gQ
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = pp + 1
gQ:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aU
	gy = 1
	gz = b + 272
	pq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < pq {
		dl = gy
		dm = gz
		aw = aU
		goto E
	}
	pr = pq + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = pr
	if pr != 0 {
		dl = gy
		dm = gz
		aw = aU
		goto E
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	dl = gy
	dm = gz
	aw = aU
	goto E
aI:
	m.Env.X_Py_Dealloc(m, p8)
	a = m.M
	b3 = p6
	b4 = p7
	b5 = p9
	goto m
cP:
	pR = m.Env.PyObject_GetIter(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = pR
	if pR != 0 {
		goto gR
	}
	pS = 0
	p = l0
	q = l1
	o = b
	r = 1366
	s = d
	t = pS
	u = pS
	goto c
aG:
	*(*int32)(unsafe.Add(a, uint32(gD))) = pM + 1
	b0 = gD
	b1 = pN
	goto aH
gS:
	bZ = *(*int32)(unsafe.Add(a, uint32(P)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bZ
	pK = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < pK {
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = pK + 1
gT:
	gC = *(*int32)(unsafe.Add(a, uint32(P)+20))
	pL = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741824 <= pL {
		b0 = gC
		b1 = bZ
		goto aH
	}
	pM = pL
	gD = gC
	pN = bZ
	goto aG
aF:
	if bY < 3 {
		goto gU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	xS = m.G1
	xT = m.G34
	xU = *(*int32)(unsafe.Add(a, uint32(xT)))
	xV = m.Env.PyErr_Format(m, xU, xS+106415, b+48)
	a = m.M
	e = 1366
	f = d
	goto a
cO:
	pG = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if pG == 2 {
		goto gS
	}
	bY = pG
	goto aF
gU:
	gB = 0
	pH = 1366
	if bY < gB {
		aY = pH
		aZ = d
		a0 = gB
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bY
	pI = m.G1
	if bY == 1 {
		goto gV
	}
	pJ = 29040
gW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pI + pJ
	xW = m.G34
	xX = *(*int32)(unsafe.Add(a, uint32(xW)))
	xY = m.Env.PyErr_Format(m, xX, pI+55460, b+64)
	a = m.M
	g = pH
	h = d
	i = gB
	j = 0
	goto b
gV:
	pJ = 106951
	goto gW
gR:
	gF = *(*int32)(unsafe.Add(a, uint32(b)+308))
	pT = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < pT {
		goto cm
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = pU
	if pU != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, gF)
	a = m.M
cm:
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = gG
	pV = *(*int32)(unsafe.Add(a, uint32(b)+312))
	xZ = *(*int32)(unsafe.Add(a, uint32(pV)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(xZ)+112))
	aV = m.T0[gH].(func(*base.Module, int32) int32)(m, pV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aV
	if aV == gG {
		pW = gG
		goto gX
	}
	x0 = *(*int32)(unsafe.Add(a, uint32(b)+312))
	b2 = m.T0[gH].(func(*base.Module, int32) int32)(m, x0)
	a = m.M
	if b2 != 0 {
		goto gY
	}
	pW = 1
gX:
	gI = *(*int32)(unsafe.Add(a, uint32(b)+312))
	pX = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < pX {
		goto cn
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(gI))) = pY
	if pY != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, gI)
	a = m.M
cn:
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = gJ
	pZ = 1366
	x1 = Fn4931(m)
	a = m.M
	if x1 != 0 {
		aY = pZ
		aZ = d
		a0 = gJ
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = pW
	p0 = m.G1
	if aV != 0 {
		goto gZ
	}
	p1 = 29040
g0:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p0 + p1
	x2 = m.G34
	x3 = *(*int32)(unsafe.Add(a, uint32(x2)))
	x4 = m.Env.PyErr_Format(m, x3, p0+55460, b+80)
	a = m.M
	g = pZ
	h = d
	i = gJ
	j = 0
	goto b
gY:
	p2 = 0
	x5 = *(*int32)(unsafe.Add(a, uint32(b)+312))
	x6 = m.T0[gH].(func(*base.Module, int32) int32)(m, x5)
	a = m.M
	x7 = Fn4934(m, x6, 2)
	a = m.M
	if p2 <= x7 {
		goto g1
	}
	g = 1366
	h = d
	i = b2
	j = p2
	goto b
gZ:
	p1 = 106951
	goto g0
g1:
	gK = *(*int32)(unsafe.Add(a, uint32(b)+312))
	p3 = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < p3 {
		b3 = b + 312
		b4 = b2
		b5 = aV
		goto m
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(gK))) = p4
	p5 = b + 312
	if p4 != 0 {
		b3 = p5
		b4 = b2
		b5 = aV
		goto m
	}
	p6 = p5
	p7 = b2
	p8 = gK
	p9 = aV
	goto aI
aK:
	as = N
	eK = 0
	aM = O
	goto aB
cT:
	yf = m.G1
	qj = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[132])))
	gL = *(*int32)(unsafe.Add(a, uint32(c)+48))
	yg = *(*int32)(unsafe.Add(a, uint32(gL)+4))
	qk = *(*int32)(unsafe.Add(a, uint32(yg)+72))
	if qk == 0 {
		goto g2
	}
	yh = m.T0[qk].(func(*base.Module, int32, int32) int32)(m, gL, qj)
	a = m.M
	dq = yh
g3:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = dq
	ql = 1372
	if dq == 0 {
		e = ql
		f = d
		goto a
	}
	qm = 0
	yj = *(*int32)(unsafe.Add(a, uint32(c)+88))
	yk = *(*int32)(unsafe.Add(a, uint32(c)+80))
	yl = m.Env.PyDict_SetItem(m, yj, dq, yk)
	a = m.M
	if yl < qm {
		aY = ql
		aZ = d
		a0 = qm
		goto f
	}
	gM = *(*int32)(unsafe.Add(a, uint32(b)+308))
	qn = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < qn {
		goto co
	}
	qo = qn + -1
	*(*int32)(unsafe.Add(a, uint32(gM))) = qo
	if qo != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, gM)
	a = m.M
co:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 0
	goto aK
g4:
	g = 1369
	h = d
	i = qg
	j = 0
	goto b
cR:
	qg = 0
	qh = m.Env.PyObject_IsTrue(m, b6)
	a = m.M
	if qh < qg {
		goto g4
	}
	qi = qh
	goto cS
g2:
	yi = m.Env.PyObject_GetAttr(m, gL, qj)
	a = m.M
	dq = yi
	goto g3
cC:
	dr = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	gN = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	qr = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < qr {
		goto g5
	}
	*(*int32)(unsafe.Add(a, uint32(gN))) = qr + 1
g5:
	qs = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < qs {
		goto g6
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = qs + 1
g6:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = dr
	qt = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < qt {
		goto cp
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = qu
	if qu != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
cp:
	ay = gN
	qv = dr
	qw = b + 272
	qx = 1
	goto cD
cG:
	qH = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	yu = m.G13
	if qH == yu {
		goto g7
	}
	yv = m.G11
	if qH != yv {
		goto g8
	}
	qI = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if qI != 2 {
		b8 = qI
		goto cq
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(qJ)))
	qK = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < qK {
		qL = qJ
		goto g9
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = qK + 1
	yw = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	qL = yw
g9:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = b7
	gP = *(*int32)(unsafe.Add(a, uint32(qL)+4))
	qM = *(*int32)(unsafe.Add(a, uint32(gP)))
	if qM <= 1073741823 {
		qT = qM
		gS = gP
		qU = b7
		goto cr
	}
	gT = gP
	gU = b7
cs:
	gV = *(*int32)(unsafe.Add(a, uint32(b)+308))
	qV = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < qV {
		goto ct
	}
	qW = qV + -1
	*(*int32)(unsafe.Add(a, uint32(gV))) = qW
	if qW != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, gV)
	a = m.M
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 0
	ds = gT
	dt = gU
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = dt
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ds
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = du
	q8 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = q8
	dv = 1341
	if q8 == du {
		e = dv
		f = du
		goto a
	}
	yL = m.G1
	q9 = *(*int32)(unsafe.Add(a, uint32(yL)+uint32(_consts[132])))
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	yM = *(*int32)(unsafe.Add(a, uint32(g0)+4))
	ra = *(*int32)(unsafe.Add(a, uint32(yM)+72))
	if ra == 0 {
		goto ha
	}
	yN = m.T0[ra].(func(*base.Module, int32, int32) int32)(m, g0, q9)
	a = m.M
	aA = yN
hb:
	if aA == 0 {
		e = dv
		f = du
		goto a
	}
	rb = 0
	yP = *(*int32)(unsafe.Add(a, uint32(b)+308))
	yQ = *(*int32)(unsafe.Add(a, uint32(c)+80))
	yR = m.Env.PyDict_SetItem(m, yP, aA, yQ)
	a = m.M
	if rb <= yR {
		goto hc
	}
	g = dv
	h = aA
	i = rb
	j = 0
	goto b
cu:
	e = rg
	f = 0
	goto a
g8:
	gW = 1335
	z = m.Env.PyObject_GetIter(m, Q)
	a = m.M
	if z == 0 {
		rg = gW
		goto cu
	}
	gX = *(*int32)(unsafe.Add(a, uint32(b)+308))
	qX = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < qX {
		goto cv
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(gX))) = qY
	if qY != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, gX)
	a = m.M
cv:
	gY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = gY
	yE = *(*int32)(unsafe.Add(a, uint32(z)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(yE)+112))
	aW = m.T0[gZ].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aW
	if aW == gY {
		qZ = gY
		goto hd
	}
	ca = m.T0[gZ].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if ca != 0 {
		goto he
	}
	qZ = 1
hd:
	q0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < q0 {
		goto cw
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = q1
	if q1 != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
cw:
	q2 = 0
	yF = Fn4931(m)
	a = m.M
	if yF != 0 {
		e = gW
		f = q2
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = qZ
	q3 = m.G1
	if aW != 0 {
		goto hf
	}
	q4 = 29040
hg:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = q3 + q4
	yG = m.G34
	yH = *(*int32)(unsafe.Add(a, uint32(yG)))
	yI = m.Env.PyErr_Format(m, yH, q3+55460, b+192)
	a = m.M
	e = gW
	f = q2
	goto a
cr:
	*(*int32)(unsafe.Add(a, uint32(gS))) = qT + 1
	gT = gS
	gU = qU
	goto cs
hh:
	b9 = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = b9
	qR = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < qR {
		goto hi
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = qR + 1
hi:
	gR = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	qS = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741824 <= qS {
		gT = gR
		gU = b9
		goto cs
	}
	qT = qS
	gS = gR
	qU = b9
	goto cr
cq:
	if b8 < 3 {
		goto hj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 2
	yx = m.G1
	yy = m.G34
	yz = *(*int32)(unsafe.Add(a, uint32(yy)))
	yA = m.Env.PyErr_Format(m, yz, yx+106415, b+160)
	a = m.M
	e = 1335
	f = 0
	goto a
g7:
	qN = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if qN == 2 {
		goto hh
	}
	b8 = qN
	goto cq
hj:
	gQ = 0
	qO = 1335
	if b8 < gQ {
		e = qO
		f = gQ
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b8
	qP = m.G1
	if b8 == 1 {
		goto hk
	}
	qQ = 29040
hl:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = qP + qQ
	yB = m.G34
	yC = *(*int32)(unsafe.Add(a, uint32(yB)))
	yD = m.Env.PyErr_Format(m, yC, qP+55460, b+176)
	a = m.M
	e = qO
	f = gQ
	goto a
hk:
	qQ = 106951
	goto hl
he:
	q5 = 0
	yJ = m.T0[gZ].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	yK = Fn4934(m, yJ, 2)
	a = m.M
	if q5 <= yK {
		goto hm
	}
	aX = z
	dy = 1335
	dz = ca
	dA = q5
	dB = 0
	goto l
hf:
	q4 = 106951
	goto hg
hm:
	q6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < q6 {
		ds = ca
		dt = aW
		goto ar
	}
	q7 = q6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = q7
	if q7 != 0 {
		ds = ca
		dt = aW
		goto ar
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	ds = ca
	dt = aW
	goto ar
ha:
	yO = m.Env.PyObject_GetAttr(m, g0, q9)
	a = m.M
	aA = yO
	goto hb
hc:
	rc = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < rc {
		goto cx
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = rd
	if rd != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
cx:
	dw = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if dw == 0 {
		rg = dv
		goto cu
	}
	yS = *(*int32)(unsafe.Add(a, uint32(b)+308))
	*(*int32)(unsafe.Add(a, uint32(dw)+16)) = yS
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	re = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < re {
		rf = g1
		goto hn
	}
	*(*int32)(unsafe.Add(a, uint32(g1))) = re + 1
	yT = *(*int32)(unsafe.Add(a, uint32(c)+40))
	rf = yT
hn:
	*(*int32)(unsafe.Add(a, uint32(dw)+20)) = rf
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 0
	yU = *(*int32)(unsafe.Add(a, uint32(b)+316))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = dw
	Fn4616(m, yU)
	a = m.M
	cd = l0
	dF = b
	goto k
}
