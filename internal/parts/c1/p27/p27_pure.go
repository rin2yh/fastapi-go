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
	Fn1841(m, eY+18792, p, eY+1324)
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
	m.Env.PyErr_SetString(m, pc, pa+101382)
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
	e5 = m.Env.PyImport_AddModuleRef(m, e4+20945)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[2]))) = e5
	if e5 == 0 {
		o = dH
		p = 1
		goto c
	}
	e6 = m.G1
	e7 = m.Env.PyImport_AddModuleRef(m, e6+68928)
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
	pf = m.Env.PyObject_SetAttrString(m, pd, dI+88571, pe)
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dK + 18797
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dK + 58132
	fa = b + 48
	ph = m.Env.PyOS_snprintf(m, fa, int32(200), dK+79590, b+e9)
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
	fg = m.Env.PyBytes_FromStringAndSize(m, ff+107423, fe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[5]))) = fg
	if fg == 0 {
		o = fe
		p = 1
		goto c
	}
	fh = 0
	fi = m.G1
	fj = m.Env.PyUnicode_FromStringAndSize(m, fi+107423, fh)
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
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(pk+199792+dN))))
	ce = fl
	da = pl | 65280
	bN = dN + 1
da:
	if da&1 == 0 {
		goto db
	}
	pm = m.G1
	pn = int32(*(*uint8)(unsafe.Add(a, uint32(pm+199792+bN))))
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
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(pr+199424+de))))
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
	fo = po + 199792 + bN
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
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(pp+199792+bN+2))))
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
	m.Env.PyErr_SetString(m, v4, v2+78094)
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
	pA = *(*int32)(unsafe.Add(a, uint32(pz+923508+dV)))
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
	fF = Fn1830(m, 0, fE+729936, cI)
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
	*(*int32)(unsafe.Add(a, uint32(pu+923508+de+104))) = dg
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
	pO = m.Env.PyDict_GetItemString(m, dX, pN+18797)
	a = m.M
	if pO != 0 {
		goto dp
	}
	fJ = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[0])))
	pQ = m.Env.PyDict_SetItemString(m, dX, fJ+18797, pP)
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
	p1 = m.Env.PyDict_SetItemString(m, ba, p0+88903, G)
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
	qd = m.Env.PyDict_SetItemString(m, bb, qc+88903, H)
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
	qp = m.Env.PyDict_SetItemString(m, bc, qo+88903, w)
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
	qB = m.Env.PyDict_SetItemString(m, bd, qA+88903, x)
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
	qP = m.Env.PyDict_SetItemString(m, be, qO+88903, I)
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
	q1 = m.Env.PyDict_SetItemString(m, bf, q0+88903, J)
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
	rd = m.Env.PyDict_SetItemString(m, bg, rc+88903, y)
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
	rp = m.Env.PyDict_SetItemString(m, aa, ro+88903, z)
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
	aS = Fn1839(m, cL+729872, rq, rr, rs, rt)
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
	rN = m.Env.PyDict_SetItemString(m, bi, rM+88903, L)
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
	rZ = m.Env.PyDict_SetItemString(m, bj, rY+88903, N)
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
	sb = m.Env.PyDict_SetItemString(m, bk, sa+88903, O)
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
	sn = m.Env.PyDict_SetItemString(m, bl, sm+88903, A)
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
	sz = m.Env.PyDict_SetItemString(m, bm, sy+88903, P)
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
	sL = m.Env.PyDict_SetItemString(m, bn, sK+88903, Q)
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
	s2 = m.Env.PyDict_SetItemString(m, bo, s1+88903, R)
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
	te = m.Env.PyDict_SetItemString(m, bp, td+88903, B)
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
	tq = m.Env.PyDict_SetItemString(m, bq, tp+88903, S)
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
	tC = m.Env.PyDict_SetItemString(m, br, tB+88903, T)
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
	tO = m.Env.PyDict_SetItemString(m, bs, tN+88903, U)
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
	t0 = m.Env.PyDict_SetItemString(m, bt, tZ+88903, C)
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
	uc = m.Env.PyDict_SetItemString(m, ab, ub+88903, V)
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
	bv = Fn1839(m, cP+729888, ud, ue, uf, ug)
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
	uz = m.Env.PyDict_SetItemString(m, bw, uy+88903, X)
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
	uL = m.Env.PyDict_SetItemString(m, bx, uK+88903, D)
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
	uX = m.Env.PyDict_SetItemString(m, u, uW+88903, E)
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
	by = Fn1839(m, cS+729904, uY, uZ, u0, u1)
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
	bE = Fn1839(m, cT+729920, u9, va, vb, vc)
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
	vu = m.Env.PyDict_SetItemString(m, bz, vt+88903, Y)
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
	vG = m.Env.PyDict_SetItemString(m, bA, vF+88903, Z)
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
	vS = m.Env.PyDict_SetItemString(m, bB, vR+88903, F)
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
	m.Env.PyErr_SetString(m, wc, wa+18792)
	a = m.M
	goto g
c5:
	o7 = 0
	goto c6
}
func Fn2725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, bc, b, bd, L, N, ae, O, be, bf, g, A, bg, bh, bi, B int32
	var af, h, bj, bk, n, s, C, bl, bm, bn, ag, ah, ai, D, aj, bo int32
	var P, bp, t, ak, al, bq, br, bs, am, d, bt, an, bu, ao, bv, bw int32
	var c, ap, aq, ar, u, bx, by, Q, R, as, at, au, av, aw, o, v int32
	var ax, S, ay, az, aA, aB, aC, aD, T, w, aE, bz, U, bA, x, aF int32
	var aG, bB, bC, bD, aH, e, bE, aI, bF, aJ, bG, bH, f, V, aK, aL int32
	var bI, bJ, W, X, aM, aN, aO, aP, y, p, aQ, aR, aS, aT, aU, aV int32
	var aW, E, Y, Z, aa, ab, ac, aX, aY, aZ, F, G, H, I, J, a0 int32
	var a1, i, j, k, l, a2, a3, a4, a5, a6, a7, q, a8, r, K, a9 int32
	var ba, bb, z int32
	var bK int64
	_, _ = bi, bn
	ad = 0
	bc = m.G0
	b = bc - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	bd = m.G1
	bK = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bK
	if l3 == ad {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto a
	}
	if L == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 60652
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 107423
	bl = m.G16
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, C+106803, b)
	a = m.M
a:
	bb = m.G1
	Fn2591(m, bb+60638, 99, bb+2886)
	a = m.M
	z = 0
c:
	m.G0 = b + 64
	return z
f:
	K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if K == 0 {
		z = r
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a9 {
		z = r
		goto c
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ba
	if ba != 0 {
		z = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	z = r
	goto c
b:
	a8 = m.G1
	Fn2591(m, a8+60638, q, a8+2886)
	a = m.M
	r = 0
	goto f
d:
	if k == 0 {
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a2 {
		goto g
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a3
	if a3 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if i == 0 {
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a4 {
		goto h
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a5
	if a5 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	if l == 0 {
		q = j
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a6 {
		q = j
		goto b
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a7
	if a7 != 0 {
		q = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	q = j
	goto b
p:
	a0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a0 {
		i = F
		j = H
		k = I
		l = J
		goto d
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a1
	if a1 != 0 {
		i = F
		j = H
		k = I
		l = J
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	i = F
	j = H
	k = I
	l = J
	goto d
q:
	aX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aX {
		goto r
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aY
	if aY != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	aZ = 105
	if D == 0 {
		i = aa
		j = aZ
		k = ab
		l = ac
		goto d
	}
	F = aa
	G = D
	H = aZ
	I = ab
	J = ac
	goto p
i:
	aa = Y
	ab = 0
	ac = Z
	goto q
e:
	Y = 0
	Z = E
	goto i
D:
	aE = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[84])))
	U = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[85])))
	bA = *(*int32)(unsafe.Add(a, uint32(U)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bz, U, bA)
	a = m.M
	if x == 0 {
		goto E
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aF {
		e = x
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aF + 1
	e = x
s:
	bE = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[86])))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if aJ == 0 {
		goto F
	}
	bG = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, e, aI)
	a = m.M
	f = bG
G:
	if f != 0 {
		goto H
	}
	V = 0
	F = V
	G = e
	H = 107
	I = V
	J = V
	goto p
I:
	ai = 0
	D = Fn2708(m, h, 1, ai)
	a = m.M
	if D == ai {
		E = n
		goto e
	}
	aj = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[84])))
	P = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[85])))
	bp = *(*int32)(unsafe.Add(a, uint32(P)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bo, P, bp)
	a = m.M
	if t == 0 {
		goto J
	}
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ak {
		d = t
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ak + 1
	d = t
t:
	bt = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[86])))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if ao == 0 {
		goto K
	}
	bv = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, d, an)
	a = m.M
	c = bv
L:
	if c == 0 {
		Y = d
		Z = n
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto u
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	ar = 0
	u = Fn2708(m, h, 2, ar)
	a = m.M
	if u != 0 {
		goto M
	}
	Y = ar
	Z = c
	goto i
N:
	if g == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ag {
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	if ah != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
j:
	bj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+87)))
	if bk&4 == 0 {
		goto D
	}
	n = 0
	s = Fn2708(m, h, n, n)
	a = m.M
	if s != 0 {
		goto I
	}
	q = 105
	goto b
n:
	if l2 != 1 {
		goto C
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = af + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	h = B
	goto j
o:
	O = 0
	be = m.G1
	bf = Fn2694(m, l3, l1+l2<<2, b+56, O, b+52, l2, L, be+60652, O)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bf < O {
		goto N
	}
	if l2 != 0 {
		h = g
		goto j
	}
	if g != 0 {
		h = g
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 60652
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 107423
	bg = m.G16
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, A+106803, b+32)
	a = m.M
	goto a
B:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	goto o
J:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto Q
	}
	bq = m.G20
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, al, br)
	a = m.M
	if bs == 0 {
		E = n
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	am = Fn2594(m, P)
	a = m.M
	if am == 0 {
		E = n
		goto e
	}
	d = am
	goto t
K:
	bw = m.Env.PyObject_GetAttr(m, d, an)
	a = m.M
	c = bw
	goto L
M:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = m.G32
	if bx == by {
		goto R
	}
	aw = b + 60
	o = 0
	v = c
	ax = -2147483647
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	S = Fn2583(m, v, aw, ax)
	a = m.M
	if o == 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ay {
		goto k
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = az
	if az != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto v
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto w
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
w:
	T = 0
	if S == T {
		E = T
		goto e
	}
	w = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if w != 0 {
		goto T
	}
	aa = 0
	ab = S
	ac = T
	goto q
R:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	as = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < as {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = as + 1
U:
	at = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < at {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = at + 1
V:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto x
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	aw = b + 56
	o = R
	v = Q
	ax = 2
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = s
	r = w
	goto f
l:
	q = 107
	goto b
E:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto W
	}
	bB = m.G20
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_GivenExceptionMatches(m, aG, bC)
	a = m.M
	if bD == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	aH = Fn2594(m, U)
	a = m.M
	if aH == 0 {
		goto l
	}
	e = aH
	goto s
F:
	bH = m.Env.PyObject_GetAttr(m, e, aI)
	a = m.M
	f = bH
	goto G
H:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	bI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bJ = m.G32
	if bI == bJ {
		goto X
	}
	y = f
	p = 0
	aQ = b + 60
	aR = -2147483647
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	aS = Fn2583(m, y, aQ, aR)
	a = m.M
	if p == 0 {
		goto m
	}
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aT {
		goto m
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aU
	if aU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aV {
		goto z
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aW
	if aW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
z:
	if aS != 0 {
		r = aS
		goto f
	}
	goto l
X:
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	X = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aM {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aM + 1
Z:
	aN = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aN {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aN + 1
aa:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aO {
		goto A
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aP
	if aP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	y = W
	p = X
	aQ = b + 56
	aR = 2
	goto Y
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
	Fn4659(m, rx+22973, cc, rx+1823)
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
	az = *(*int32)(unsafe.Add(a, uint32(ys)+uint32(_consts[87])))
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
	gs = *(*int32)(unsafe.Add(a, uint32(xA)+uint32(_consts[88])))
	pg = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < pg {
		ph = gs
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(gs))) = pg + 1
	xB = m.G1
	xC = *(*int32)(unsafe.Add(a, uint32(xB)+uint32(_consts[88])))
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
	xD = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[89])))
	gu = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[90])))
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
	ax = *(*int32)(unsafe.Add(a, uint32(xN)+uint32(_consts[87])))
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
	eE = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[88])))
	kg = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < kg {
		kh = eE
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(eE))) = kg + 1
	uf = m.G1
	ug = *(*int32)(unsafe.Add(a, uint32(uf)+uint32(_consts[88])))
	kh = ug
cX:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = kh
	ki = m.G1
	uh = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[89])))
	eF = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[90])))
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
	rV = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[91])))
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
	m.Env.PyErr_SetString(m, rF, rD+68460)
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
	rH = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[92])))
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
	r4 = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[89])))
	dP = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[93])))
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
	sk = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[94])))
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
	sz = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[89])))
	d1 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[95])))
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
	s8 = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[89])))
	el = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[94])))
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
	sQ = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[89])))
	eb = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[96])))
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
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[97])))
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
	s7 = m.Env.PyErr_Format(m, s6, s4+28917, b+256)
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
	eA = tL + 29060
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
	tG = m.Env.PyErr_Format(m, tF, tD+106887, b+208)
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
	jz = 29060
el:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = jy + jz
	tH = m.G34
	tI = *(*int32)(unsafe.Add(a, uint32(tH)))
	tJ = m.Env.PyErr_Format(m, tI, jy+55889, b+224)
	a = m.M
	B = k
	C = jx
	D = eu
	goto d
ek:
	jz = 107423
	goto el
ec:
	tM = m.G1
	aK = m.T0[cB].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if aK == 0 {
		eA = tM + 107423
		cH = jI
		eB = 1
		goto W
	}
	bo = m.T0[cB].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bo
	tN = m.G1
	if bo == 0 {
		eA = tN + 29060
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
	jZ = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[98])))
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
	t9 = m.Env.PyErr_Format(m, t8, t6+55889, b+240)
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
	uy = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[89])))
	eS = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[99])))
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
	e9 = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[100])))
	lp = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < lp {
		cV = e8
		lq = e9
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(e9))) = lp + 1
	uV = m.G1
	uW = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[100])))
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
	uZ = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[89])))
	fa = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[101])))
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
	u4 = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[89])))
	fc = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[95])))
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
	va = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[89])))
	fg = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[94])))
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
	vq = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[89])))
	fn = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[102])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = mh + 22231
	vw = m.G43
	vx = *(*int32)(unsafe.Add(a, uint32(vw)))
	vy = m.Env.PyErr_Format(m, vx, mh+10539, b+144)
	a = m.M
	e = 1348
	f = d
	goto a
bH:
	mA = m.G1
	vE = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[89])))
	fv = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[95])))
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
	mK = *(*int32)(unsafe.Add(a, uint32(vK)+uint32(_consts[98])))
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
	wn = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[89])))
	fT = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[101])))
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
	wz = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[89])))
	fX = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[101])))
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
	wG = *(*int32)(unsafe.Add(a, uint32(wF)+uint32(_consts[103])))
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
	Fn4659(m, ga+22946, aR, ga+1823)
	a = m.M
	Fn4920(m, l1, b+304, b+312, b+308)
	a = m.M
	gb = 1364
	w3 = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[104])))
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
	vQ = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[89])))
	fD = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[101])))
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
	no = 29060
gg:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = nn + no
	wc = m.G34
	wd = *(*int32)(unsafe.Add(a, uint32(wc)))
	we = m.Env.PyErr_Format(m, wd, nn+55889, b+128)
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
	v5 = m.Env.PyErr_Format(m, v4, v2+106887, b+96)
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
	m9 = 29060
gn:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = m8 + m9
	v6 = m.G34
	v7 = *(*int32)(unsafe.Add(a, uint32(v6)))
	v8 = m.Env.PyErr_Format(m, v7, m8+55889, b+112)
	a = m.M
	g = L
	h = d
	i = fI
	j = 0
	goto b
gm:
	m9 = 107423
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
	no = 107423
	goto gg
gc:
	wj = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(wj)+uint32(_consts[100])))
	nC = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < nC {
		nD = fQ
		goto gp
	}
	*(*int32)(unsafe.Add(a, uint32(fQ))) = nC + 1
	wk = m.G1
	wl = *(*int32)(unsafe.Add(a, uint32(wk)+uint32(_consts[100])))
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
	wI = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[89])))
	f1 = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[101])))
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
	f4 = *(*int32)(unsafe.Add(a, uint32(wO)+uint32(_consts[100])))
	oc = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < oc {
		f5 = f3
		od = f4
		goto gA
	}
	*(*int32)(unsafe.Add(a, uint32(f4))) = oc + 1
	wP = m.G1
	wQ = *(*int32)(unsafe.Add(a, uint32(wP)+uint32(_consts[100])))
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
	o2 = 29060
gH:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o1 + o2
	xs = m.G34
	xt = *(*int32)(unsafe.Add(a, uint32(xs)))
	xu = m.Env.PyErr_Format(m, xt, o1+55889, b+32)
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
	xm = m.Env.PyErr_Format(m, xl, xj+106887, b)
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
	oO = 29060
gM:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = oN + oO
	xn = m.G34
	xo = *(*int32)(unsafe.Add(a, uint32(xn)))
	xp = m.Env.PyErr_Format(m, xo, oN+55889, b+16)
	a = m.M
	g = oM
	h = d
	i = gl
	j = 0
	goto b
gL:
	oO = 107423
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
	o2 = 107423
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
	xV = m.Env.PyErr_Format(m, xU, xS+106887, b+48)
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
	pJ = 29060
gW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pI + pJ
	xW = m.G34
	xX = *(*int32)(unsafe.Add(a, uint32(xW)))
	xY = m.Env.PyErr_Format(m, xX, pI+55889, b+64)
	a = m.M
	g = pH
	h = d
	i = gB
	j = 0
	goto b
gV:
	pJ = 107423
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
	p1 = 29060
g0:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p0 + p1
	x2 = m.G34
	x3 = *(*int32)(unsafe.Add(a, uint32(x2)))
	x4 = m.Env.PyErr_Format(m, x3, p0+55889, b+80)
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
	p1 = 107423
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
	qj = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[98])))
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
	q9 = *(*int32)(unsafe.Add(a, uint32(yL)+uint32(_consts[98])))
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
	q4 = 29060
hg:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = q3 + q4
	yG = m.G34
	yH = *(*int32)(unsafe.Add(a, uint32(yG)))
	yI = m.Env.PyErr_Format(m, yH, q3+55889, b+192)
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
	yA = m.Env.PyErr_Format(m, yz, yx+106887, b+160)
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
	qQ = 29060
hl:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = qP + qQ
	yB = m.G34
	yC = *(*int32)(unsafe.Add(a, uint32(yB)))
	yD = m.Env.PyErr_Format(m, yC, qP+55889, b+176)
	a = m.M
	e = qO
	f = gQ
	goto a
hk:
	qQ = 107423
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
	q4 = 107423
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
func Fn8128(m *base.Module, l0 int32) int32 {
	a := m.M
	var nq, b, nr, ep, ns, nt, nu, eq, er, cO, db, es, et, eu, ev, ew int32
	var ex, dc, nv, nw, nx, ny, dd, ey, de, ez, nz, eA, df, nA, eB, nB int32
	var eC, eD, eE, eF, eG, eH, eI, dg, K, b0, eJ, eK, dh, nC, nD, bl int32
	var cP, aV, nE, nF, eL, eM, nG, eN, eO, di, b1, nH, nI, dj, cQ, dk int32
	var dl, cR, cS, dm, dn, cT, do, nJ, nK, eP, eQ, cU, nL, cV, eR, eS int32
	var nM, eT, eU, dp, cW, eV, nN, eW, eX, dq, dr, eY, eZ, e0, e1, e2 int32
	var ds, ac, ad, nO, nP, nQ, e3, nR, e4, nS, e5, nT, e6, nU, e7, nV int32
	var e8, nW, e9, nX, fa, nY, fb, nZ, fc, b2, fd, fe, ff, fg, n0, n1 int32
	var dt, n2, n3, n4, fh, fi, fj, fk, fl, fm, fn, n5, n6, n7, n8, du int32
	var n9, fo, oa, ob, oc, dv, od, oe, of, og, dw, oh, oi, fp, oj, ok int32
	var ol, om, on, oo, op, oq, or, os, ot, ou, ov, ow, ox, oy, oz, oA int32
	var oB, oC, oD, oE, oF, oG, oH, oI, oJ, fq, bm, fr, fs, oK, oL, oM int32
	var ft, fu, dx, oN, oO, bn, fv, oP, oQ, oR, fw, fx, dy, oS, oT, bo int32
	var fy, oU, oV, oW, fz, fA, dz, oX, oY, bp, fB, oZ, o0, o1, fC, fD int32
	var dA, o2, o3, bq, fE, o4, o5, o6, fF, fG, dB, o7, o8, br, fH, o9 int32
	var pa, pb, fI, fJ, dC, pc, pd, bs, fK, pe, pf, pg, fL, fM, dD, ph int32
	var pi, bt, fN, pj, pk, pl, fO, fP, dE, pm, pn, bu, fQ, po, pp, pq int32
	var fR, fS, dF, pr, ps, bv, fT, pt, pu, pv, fU, fV, dG, pw, px, bw int32
	var fW, py, pz, pA, fX, fY, cX, pB, pC, pD, bx, dH, pE, pF, dI, fZ int32
	var by, pG, pH, pI, f0, f1, f2, f3, f4, dJ, pJ, pK, bz, f5, pL, pM int32
	var pN, f6, f7, dK, pO, pP, bA, f8, pQ, pR, pS, f9, ga, dL, pT, pU int32
	var bB, gb, pV, pW, pX, gc, gd, dM, pY, pZ, bC, ge, p0, p1, p2, gf int32
	var gg, dN, p3, p4, bD, gh, p5, p6, p7, gi, gj, dO, p8, p9, bE, gk int32
	var qa, qb, qc, gl, gm, dP, qd, qe, bF, gn, qf, qg, qh, gp, gq, dQ int32
	var qi, qj, bG, gr, qk, ql, qm, gs, gt, dR, qn, qo, bH, gu, qp, qq int32
	var qr, gv, gw, dS, qs, qt, bI, gx, qu, qv, qw, gy, gz, dT, qx, qy int32
	var bJ, gA, qz, qA, qB, gB, gC, dU, qC, qD, bK, gD, qE, qF, qG, gE int32
	var gF, qH, qI, ak, qJ, gG, qK, gH, qL, qM, bL, gI, gJ, gK, gL, qN int32
	var qO, bM, gM, gN, gO, gP, qP, qQ, qR, gQ, gR, b3, gS, qS, qT, qU int32
	var qV, al, qW, qX, dV, gT, gU, gV, qY, qZ, q0, gW, gX, dW, dX, q1 int32
	var gY, q2, E, gZ, b4, dY, q3, q4, q5, q6, am, q7, q8, q9, ra, g0 int32
	var rb, rc, g1, g2, g3, g4, cY, g5, b5, rd, re, rf, rg, ae, rh, ri int32
	var dZ, g6, rj, rk, rl, g7, rm, rn, g8, g9, ha, hb, cZ, hc, b6, ro int32
	var rp, rq, rr, an, rs, rt, ru, rv, hd, rw, rx, he, hf, hg, hh, hi int32
	var ry, rz, hj, rA, aW, hk, rB, hl, hm, rC, rD, rE, hn, ho, hp, hq int32
	var rF, rG, ao, rH, hr, rI, hs, rJ, rK, aX, ht, hu, hv, H, hw, hx int32
	var hy, c0, C, hz, hA, F, d0, hB, hC, rL, r, hD, rM, rN, hE, hF int32
	var hG, J, c1, hH, b7, rO, rP, rQ, rR, af, rS, rT, rU, rV, rW, hI int32
	var rX, rY, hJ, hK, hL, c2, hM, b8, rZ, r0, r1, r2, ap, r3, r4, r5 int32
	var r6, hN, r7, r8, hO, hP, hQ, c3, hR, b9, r9, sa, sb, sc, aq, sd int32
	var se, sf, sg, hS, sh, si, hT, hU, hV, c4, hW, ca, sj, sk, sl, sm int32
	var ar, sn, so, sp, sq, hX, sr, ss, hY, hZ, h0, st, su, as, sv, h1 int32
	var h2, h3, sw, sx, sy, h4, h5, h6, h7, h8, h9, ia, ib, at, d1, cb int32
	var sz, sA, sB, sC, aY, sD, ic, sE, sF, sG, id, ie, d2, d3, sH, ig int32
	var sI, T, ih, cc, d4, sJ, sK, sL, sM, au, sN, sO, sP, sQ, ii, sR int32
	var sS, ij, ik, il, im, in, sT, sU, io, sV, aZ, sW, ip, iq, sX, sY int32
	var sZ, ir, is, it, iu, d5, d6, s0, iv, s1, o, iw, cd, d7, s2, s3 int32
	var s4, s5, av, s6, s7, s8, s9, ix, ta, tb, iy, iz, iA, iB, iC, c5 int32
	var ce, tc, td, te, tf, aw, tg, th, ti, tj, iD, tk, tl, iE, iF, iG int32
	var iH, iI, d8, cf, tm, tn, to, tp, ax, tq, tr, ts, tt, iJ, tu, tv int32
	var iK, iL, iM, iN, iO, d9, cg, tw, tx, ty, tz, ay, tA, tB, tC, tD int32
	var iP, tE, tF, iQ, iR, iS, iT, iU, ea, ch, tG, tH, tI, tJ, az, tK int32
	var tL, tM, tN, iV, tO, tP, iW, iX, iY, iZ, i0, tQ, tR, i1, tS, a0 int32
	var tT, i2, i3, tU, tV, tW, i4, i5, i6, i7, tX, tY, aA, tZ, i8, t0 int32
	var i9, t1, t2, bN, ja, jb, jc, jd, t3, t4, bO, je, jf, jg, jh, t5 int32
	var t6, t7, ji, jj, t8, t9, aB, ua, jk, ub, jl, uc, ud, bP, jm, jn int32
	var jo, ue, uf, bQ, jp, jq, jr, js, ug, uh, ui, jt, ju, bR, ci, jv int32
	var uj, uk, ul, jw, jx, jy, um, un, G, I, jz, c6, N, jA, jB, Y int32
	var eb, jC, uo, up, ag, uq, ur, jD, jE, us, ut, a1, uu, jF, uv, uw int32
	var ux, jG, jH, jI, jJ, jK, jL, jM, jN, cj, uy, uz, uA, uB, a2, uC int32
	var jO, uD, uE, uF, jP, jQ, ck, jR, uG, uH, uI, uJ, a3, uK, jS, uL int32
	var uM, uN, jT, jU, cl, jV, uO, uP, uQ, uR, a4, uS, jW, uT, uU, uV int32
	var jX, jY, cm, jZ, uW, uX, uY, uZ, a5, u0, j0, u1, u2, u3, j1, j2 int32
	var cn, j3, u4, u5, u6, u7, a6, u8, j4, u9, va, vb, j5, j6, y, vc int32
	var vd, aC, ve, j7, vf, j8, vg, vh, ah, j9, ka, kb, vi, kc, vj, kd int32
	var vk, vl, aD, ke, kf, kg, vm, vn, bS, bT, kh, ki, kj, kk, co, vo int32
	var vp, vq, kl, km, vr, vs, aE, vt, kn, vu, ko, vv, vw, ai, kp, kq int32
	var vx, kr, vy, ks, vz, vA, aF, kt, ku, kv, vB, vC, bU, bV, kw, kx int32
	var ky, kz, ec, vD, vE, vF, kA, kB, vG, vH, a7, kC, vI, vJ, bW, bX int32
	var kD, kE, kF, kG, kH, vK, vL, vM, kI, kJ, kK, vN, vO, vP, kL, kM int32
	var cp, kN, vQ, vR, vS, vT, a8, vU, kO, vV, vW, vX, kP, kQ, cq, kR int32
	var vY, vZ, v0, v1, a9, v2, kS, v3, v4, v5, kT, kU, cr, kV, v6, v7 int32
	var v8, v9, ba, wa, kW, wb, wc, wd, kX, kY, D, cs, we, wf, wg, wh int32
	var wi, wj, wk, wl, wm, wn, wo, wp, wq, wr, ws, wt, wu, wv, bY, ed int32
	var ww, wx, wy, kZ, k0, wz, wA, aG, wB, k1, wC, k2, wD, wE, bb, k3 int32
	var k4, wF, wG, wH, k5, k6, k7, wI, wJ, wK, k8, k9, x, wL, wM, aH int32
	var wN, la, wO, lb, wP, wQ, bc, lc, ld, ee, wR, wS, wT, le, lf, wU int32
	var wV, aI, wW, lg, wX, lh, wY, wZ, bd, li, lj, w0, w1, w2, lk, ll int32
	var w3, w4, aJ, w5, lm, w6, ln, w7, w8, be, lo, lp, ef, w9, xa, xb int32
	var lq, lr, xc, xd, aK, xe, ls, xf, lt, xg, xh, bf, lu, lv, xi, xj int32
	var xk, lw, lx, xl, xm, aL, xn, ly, xo, lz, xp, xq, bg, lA, lB, eg int32
	var xr, xs, xt, lC, lD, xu, xv, aM, xw, lE, xx, lF, xy, xz, bh, lG int32
	var lH, xA, xB, xC, lI, lJ, lK, xD, xE, xF, lL, lM, lN, eh, xG, lO int32
	var xH, f, ct, lP, xI, xJ, xK, xL, aN, xM, xN, xO, xP, lQ, xQ, xR int32
	var lR, lS, lT, cu, lU, xS, xT, xU, xV, aO, xW, xX, xY, xZ, lV, x0 int32
	var x1, lW, lX, lY, cv, lZ, x2, x3, x4, x5, aP, x6, x7, x8, x9, l1 int32
	var ya, yb, l2, l3, l4, cw, l5, yc, yd, ye, yf, aQ, yg, yh, yi, yj int32
	var l6, yk, yl, l7, l8, l9, cx, ma, ym, yn, yo, yp, aR, yq, yr, ys int32
	var yt, mb, yu, yv, mc, md, me, cy, mf, yw, yx, yy, yz, aS, yA, yB int32
	var yC, yD, mg, yE, yF, mh, mi, mj, cz, mk, yG, yH, yI, yJ, aT, yK int32
	var yL, yM, yN, ml, yO, yP, mm, mn, mo, cA, mp, yQ, yR, yS, yT, aU int32
	var yU, yV, yW, yX, mq, yY, yZ, mr, ms, mt, mu, y0, y1, y2, bi, y3 int32
	var mv, y4, y5, y6, mw, mx, my, mz, mA, y7, y8, y9, za, cB, mB, zb int32
	var zc, zd, ze, bj, zf, mC, zg, zh, zi, mD, mE, cC, mF, zj, zk, zl int32
	var zm, bk, zn, mG, zo, zp, zq, mH, mI, mJ, zr, zs, cD, c7, mK, mL int32
	var mM, mN, bZ, mO, zt, zu, zv, mP, mQ, mR, mS, mT, mU, mV, mW, mX int32
	var mY, mZ, m0, m1, c8, c9, m2, m3, m4, m5, Z, aa, ab, m6, ei, ej int32
	var j, k, l, n, m7, L, O, P, Q, R, S, m8, m9, s, t, u int32
	var v, w, na, nb, cE, cF, cG, cH, U, V, W, X, nc, nd, cI, cJ int32
	var cK, z, A, B, ne, nf, cL, cM, cN, g, h, i, ng, nh, p, q int32
	var ni, zw, zx, zy, ek, el, nj, nk, c, d, e, zz, nl, zA, zB, em int32
	var nm, da, zC, nn, no, zD, zE, zF, zG, aj, zH, zI, np, en, eo int32
	var zJ, zK int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nz, qW, q7, rh, rs, rB, rS, rT, r3, sd, sn, sv, sD, sN, sW, s6
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = tg, tq, tA, tK, tT, uu, uC, uK, uS, u0, u8, vU, v2, wa, xM, xW
	_, _, _, _, _, _, _, _, _ = x6, yg, yq, yA, yK, yU, y3, zf, zn
	nq = m.G0
	b = nq - 256
	m.G0 = b
	nr = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[105])))
	if ep == 0 {
		goto bO
	}
	if ep != l0 {
		goto bP
	}
	en = 0
	eo = b
q:
	m.G0 = eo + 256
	return en
bO:
	eq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eq {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = eq + 1
bQ:
	er = m.G1
	*(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[105]))) = l0
	cO = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[106]))) = cO
	db = 0
	if cO != 0 {
		goto bR
	}
	c = b
	d = db
	e = 1
a:
	zz = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(zz)+uint32(_consts[105])))
	if nl == 0 {
		goto bS
	}
	zA = m.G1
	zB = *(*int32)(unsafe.Add(a, uint32(zA)+uint32(_consts[106])))
	if d^1|base.B2i32(zB == 0) != 0 {
		da = nl
		goto bT
	}
	em = m.G1
	Fn8163(m, em+8250, e, em+1010)
	a = m.M
	nm = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[105])))
	if nm == 0 {
		aj = c
		goto k
	}
	da = nm
bT:
	zC = m.G1
	*(*int32)(unsafe.Add(a, uint32(zC)+uint32(_consts[105]))) = 0
	nn = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < nn {
		aj = c
		goto k
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = no
	if no != 0 {
		aj = c
		goto k
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
	aj = c
k:
	zH = m.G1
	zI = *(*int32)(unsafe.Add(a, uint32(zH)+uint32(_consts[105])))
	if zI != 0 {
		goto bU
	}
	np = -1
bV:
	en = np
	eo = aj
	goto q
bP:
	ns = m.G1
	nt = m.G6
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	m.Env.PyErr_SetString(m, nu, ns+100390)
	a = m.M
	en = -1
	eo = b
	goto q
bR:
	es = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < es {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = es + 1
bW:
	et = m.G1
	eu = m.Env.PyImport_AddModuleRef(m, et+20945)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[107]))) = eu
	if eu == 0 {
		c = b
		d = db
		e = 1
		goto a
	}
	ev = m.G1
	ew = m.Env.PyImport_AddModuleRef(m, ev+68928)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[108]))) = ew
	if ew == 0 {
		c = b
		d = db
		e = 1
		goto a
	}
	ex = 0
	dc = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[105])))
	nw = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[107])))
	nx = m.Env.PyObject_SetAttrString(m, nv, dc+88571, nw)
	a = m.M
	if !(ex <= nx) {
		c = b
		d = ex
		e = 1
		goto a
	}
	ny = m.G7
	dd = *(*int32)(unsafe.Add(a, uint32(ny)))
	if dd&-65536 == 51314688 {
		goto bX
	}
	ey = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(dd) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(dd)>>(uint(ey)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	de = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = de + 8255
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = de + 58132
	ez = b + 48
	nz = m.Env.PyOS_snprintf(m, ez, int32(200), de+79590, b+ey)
	a = m.M
	eA = 1
	df = 0
	nA = m.Env.PyErr_WarnEx(m, df, ez, eA)
	a = m.M
	if nA < df {
		c = b
		d = df
		e = eA
		goto a
	}
bX:
	eB = 0
	nB = m.G1
	eC = m.Env.PyTuple_New(m, eB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[109]))) = eC
	if eC == 0 {
		c = b
		d = eB
		e = 1
		goto a
	}
	eD = 0
	eE = m.G1
	eF = m.Env.PyBytes_FromStringAndSize(m, eE+107423, eD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[110]))) = eF
	if eF == 0 {
		c = b
		d = eD
		e = 1
		goto a
	}
	eG = 0
	eH = m.G1
	eI = m.Env.PyUnicode_FromStringAndSize(m, eH+107423, eG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[111]))) = eI
	if eI == 0 {
		c = b
		d = eG
		e = 1
		goto a
	}
	dg = 0
	K = m.Env.PyBytes_FromStringAndSize(m, dg, int32(6580))
	a = m.M
	if K == dg {
		c = b
		d = dg
		e = 1
		goto a
	}
	b0 = K + 16
	eJ = 0
	eK = eJ
	dh = eJ
bY:
	nC = m.G1
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(nC+452672+dh))))
	bl = eK
	cP = nD | 65280
	aV = dh + 1
bZ:
	if cP&1 == 0 {
		goto b0
	}
	nE = m.G1
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(nE+452672+aV))))
	*(*uint8)(unsafe.Add(a, uint32(b0+bl))) = uint8(nF)
	eL = 1
	cR = bl + eL
	cS = aV + eL
b1:
	if 6580 <= uint32(cR) {
		goto b2
	}
	if cP&512 == 0 {
		eK = cR
		dh = cS
		goto bY
	}
	bl = cR
	cP = int32(uint32(cP) >> 1)
	aV = cS
	goto bZ
b2:
	if cS != 4828 {
		goto b3
	}
	dm = 0
	dn = dm
	cT = dm
	do = dm
b4:
	nJ = m.G1
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(nJ+450848+cT))))
	eP = nK & 63
	eQ = 0
	cU = m.Env.PyUnicode_DecodeUTF8(m, b0+dn, eP, eQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cU
	if cU == eQ {
		cV = cU
		goto r
	}
	if uint32(do) < 22 {
		cV = cU
		goto r
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	nL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cV = nL
r:
	if cV != 0 {
		goto b5
	}
	eR = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eR {
		goto s
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eS
	if eS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
s:
	c = b
	d = 0
	e = 1
	goto a
b0:
	eM = aV + 2
	nG = m.G1
	eN = nG + 452672 + aV
	eO = int32(*(*int8)(unsafe.Add(a, uint32(eN))))
	di = eO & 255
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(eN+1))))
	if eO <= -1 {
		goto b6
	}
	dj = eM
	cQ = b1
	dk = di
t:
	dl = cQ + 3
	if dl == 0 {
		goto b7
	}
	base.MemoryCopy(m, b0+bl, b0+(bl-(dk+cQ))+-3, dl)
b7:
	cR = dl + bl
	cS = dj
	goto b1
b6:
	if !(base.I32_extend8_s(b1) < 0) {
		dj = eM
		cQ = b1 & 31
		dk = b1<<2&384 + di
		goto t
	}
	nH = m.G1
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(nH+452672+aV+2))))
	dj = aV + 3
	cQ = nI
	dk = b1<<7&16256 + di
	goto t
b3:
	zw = m.G1
	zx = m.G6
	zy = *(*int32)(unsafe.Add(a, uint32(zx)))
	m.Env.PyErr_SetString(m, zy, zw+78094)
	a = m.M
	ek = 1
	el = 0
	nj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < nj {
		c = b
		d = el
		e = ek
		goto a
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = nk
	if nk != 0 {
		c = b
		d = el
		e = ek
		goto a
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	c = b
	d = el
	e = ek
	goto a
b8:
	dp = eT
	cW = -188
b9:
	eV = m.G1
	nN = int32(*(*uint16)(unsafe.Add(a, uint32(eV+452480+cW+188))))
	eW = nN & 511
	eX = m.Env.PyBytes_FromStringAndSize(m, b0+dp, eW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eV+979972+cW+2288))) = eX
	if eX != 0 {
		goto ca
	}
	dq = 1
	dr = 0
	eY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eY {
		c = b
		d = dr
		e = dq
		goto a
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eZ
	if eZ != 0 {
		c = b
		d = dr
		e = dq
		goto a
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	c = b
	d = dr
	e = dq
	goto a
b5:
	nM = m.G1
	*(*int32)(unsafe.Add(a, uint32(nM+979972+cT+472))) = cV
	eT = dn + eP
	eU = do + 1
	if eU != 407 {
		dn = eT
		cT = cT + 4
		do = eU
		goto b4
	}
	goto b8
cb:
	e1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e1 {
		goto u
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e2
	if e2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
u:
	ds = 472
cc:
	ac = 1
	ad = 0
	nO = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(nO+979972+ds)))
	nQ = m.Env.PyObject_Hash(m, nP)
	a = m.M
	if nQ == -1 {
		c = b
		d = ad
		e = ac
		goto a
	}
	e3 = ds + 4
	if e3 != 2288 {
		ds = e3
		goto cc
	}
	nR = m.G1
	e4 = m.Env.PyFloat_FromDouble(m, float64(0.01))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[112]))) = e4
	if e4 == 0 {
		c = b
		d = ad
		e = ac
		goto a
	}
	nS = m.G1
	e5 = m.Env.PyFloat_FromDouble(m, float64(0.999))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[113]))) = e5
	if e5 == 0 {
		c = b
		d = ad
		e = ac
		goto a
	}
	nT = m.G1
	e6 = m.Env.PyLong_FromLongLong(m, int64(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[114]))) = e6
	if e6 == 0 {
		c = b
		d = ad
		e = ac
		goto a
	}
	nU = m.G1
	e7 = m.Env.PyLong_FromLongLong(m, int64(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[115]))) = e7
	if e7 == 0 {
		c = b
		d = ad
		e = ac
		goto a
	}
	nV = m.G1
	e8 = m.Env.PyLong_FromLongLong(m, int64(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[116]))) = e8
	if e8 == 0 {
		c = b
		d = ad
		e = ac
		goto a
	}
	nW = m.G1
	e9 = m.Env.PyLong_FromLongLong(m, int64(9))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[117]))) = e9
	if e9 == 0 {
		c = b
		d = ad
		e = ac
		goto a
	}
	nX = m.G1
	fa = m.Env.PyLong_FromLongLong(m, int64(1000))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[118]))) = fa
	if fa == 0 {
		c = b
		d = ad
		e = ac
		goto a
	}
	nY = m.G1
	fb = m.Env.PyLong_FromLongLong(m, int64(4294967295))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[119]))) = fb
	if fb == 0 {
		c = b
		d = ad
		e = ac
		goto a
	}
	nZ = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = nZ
	fc = 1
	b2 = m.Env.PyTuple_Pack(m, fc, b)
	a = m.M
	if b2 == 0 {
		goto cd
	}
	fd = m.G1
	fe = Fn8129(m, 0, fd+839072, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[120]))) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ff {
		dt = fe
		goto ce
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = fg
	if fg != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
cf:
	n0 = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[120])))
	dt = n1
ce:
	if dt != 0 {
		fh = dt
		goto v
	}
cd:
	n2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if n2 == 0 {
		goto cg
	}
	c = b
	d = fc
	e = 1
	goto a
ca:
	e0 = cW + 4
	if e0 != 0 {
		dp = dp + eW
		cW = e0
		goto b9
	}
	goto cb
v:
	fi = m.G1
	fj = 0
	fk = Fn8129(m, fh, fi+839160, fj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[121]))) = fk
	if fk == fj {
		goto ch
	}
	fl = m.G1
	fm = 0
	fn = Fn8129(m, fm, fl+839180, fm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[122]))) = fn
	if fn != 0 {
		goto ci
	}
ch:
	n5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if n5 != 0 {
		goto c
	}
ci:
	n6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if n6 != 0 {
		goto c
	}
	n7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if n7 != 0 {
		goto c
	}
	n8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if n8 != 0 {
		goto c
	}
	du = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[120])))
	fo = Fn8129(m, n9, du+839760, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[123]))) = fo
	if fo != 0 {
		goto cj
	}
	oa = m.Env.PyErr_Occurred(m)
	a = m.M
	if oa != 0 {
		goto c
	}
cj:
	ob = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[124])))
	if oc == 0 {
		goto ck
	}
	dv = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[105])))
	oe = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[125])))
	of = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[126])))
	og = m.Env.PyObject_SetAttr(m, od, oe, of)
	a = m.M
	if og < 0 {
		goto c
	}
ck:
	dw = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if dw == 0 {
		goto c
	}
	oh = m.G1
	oi = m.Env.PyDict_GetItemString(m, dw, oh+8255)
	a = m.M
	if oi != 0 {
		goto cl
	}
	fp = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[105])))
	ok = m.Env.PyDict_SetItemString(m, dw, fp+8255, oj)
	a = m.M
	if ok < 0 {
		goto c
	}
cl:
	ol = Fn8130(m)
	a = m.M
	if ol < 0 {
		goto c
	}
	om = Fn8131(m)
	a = m.M
	if om < 0 {
		goto c
	}
	on = Fn8132(m)
	a = m.M
	if on < 0 {
		goto c
	}
	oo = Fn8133(m)
	a = m.M
	if oo < 0 {
		goto c
	}
	op = Fn8134(m)
	a = m.M
	if op < 0 {
		goto c
	}
	oq = Fn8135(m)
	a = m.M
	if oq < 0 {
		goto c
	}
	or = Fn8136(m)
	a = m.M
	if or < 0 {
		goto c
	}
	os = Fn8137(m)
	a = m.M
	if os < 0 {
		goto c
	}
	ot = Fn8138(m)
	a = m.M
	if ot < 0 {
		goto c
	}
	ou = Fn8139(m)
	a = m.M
	if ou < 0 {
		goto c
	}
	ov = Fn8140(m)
	a = m.M
	if ov < 0 {
		goto c
	}
	ow = Fn8141(m)
	a = m.M
	if ow < 0 {
		goto c
	}
	ox = Fn8142(m)
	a = m.M
	if ox < 0 {
		goto c
	}
	oy = Fn8143(m)
	a = m.M
	if oy < 0 {
		goto c
	}
	oz = Fn8144(m)
	a = m.M
	if oz < 0 {
		goto c
	}
	oA = Fn8145(m)
	a = m.M
	if oA < 0 {
		goto c
	}
	oB = Fn8146(m)
	a = m.M
	if oB < 0 {
		goto c
	}
	oC = Fn8147(m)
	a = m.M
	if oC < 0 {
		goto c
	}
	oD = Fn8148(m)
	a = m.M
	if oD < 0 {
		goto c
	}
	oE = Fn8149(m)
	a = m.M
	if oE < 0 {
		goto c
	}
	oF = Fn8150(m)
	a = m.M
	if oF < 0 {
		goto c
	}
	oG = Fn8151(m)
	a = m.M
	if oG < 0 {
		goto c
	}
	oH = Fn8152(m)
	a = m.M
	if oH < 0 {
		goto c
	}
	oI = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[127])))
	fq = 0
	bm = Fn8153(m, oJ, fq, fq)
	a = m.M
	if bm != 0 {
		goto cm
	}
	p = b
	q = 13
e:
	c = p
	d = 1
	e = q
	goto a
cg:
	n3 = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[120])))
	fh = n4
	goto v
c:
	ni = 1
	c = b
	d = ni
	e = ni
	goto a
cm:
	fr = 0
	fs = m.G1
	oK = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[106])))
	oL = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[127])))
	oM = m.Env.PyDict_SetItem(m, oK, oL, bm)
	a = m.M
	if fr <= oM {
		goto cn
	}
	j = bm
	k = 13
	l = fr
	n = 0
d:
	m7 = 0
	L = j
	O = k
	P = l
	Q = m7
	R = m7
	S = n
h:
	m8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < m8 {
		goto w
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = m9
	if m9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
w:
	if Q == 0 {
		cE = O
		cF = P
		cG = R
		cH = S
		goto m
	}
	s = O
	t = P
	u = Q
	v = R
	w = S
f:
	na = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < na {
		cE = s
		cF = t
		cG = v
		cH = w
		goto m
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = nb
	if nb != 0 {
		cE = s
		cF = t
		cG = v
		cH = w
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	cE = s
	cF = t
	cG = v
	cH = w
m:
	if cG == 0 {
		cI = cE
		cJ = cF
		cK = cH
		goto n
	}
	U = cE
	V = cF
	W = cG
	X = cH
j:
	nc = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < nc {
		cI = U
		cJ = V
		cK = X
		goto n
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = nd
	if nd != 0 {
		cI = U
		cJ = V
		cK = X
		goto n
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	cI = U
	cJ = V
	cK = X
n:
	if cK == 0 {
		cL = b
		cM = cI
		cN = cJ
		goto o
	}
	z = cI
	A = cJ
	B = cK
g:
	ne = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ne {
		cL = b
		cM = z
		cN = A
		goto o
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = nf
	if nf != 0 {
		cL = b
		cM = z
		cN = A
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	cL = b
	cM = z
	cN = A
o:
	if cN == 0 {
		p = cL
		q = cM
		goto e
	}
	g = cL
	h = cM
	i = cN
b:
	ng = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ng {
		p = g
		q = h
		goto e
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = nh
	if nh != 0 {
		p = g
		q = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	p = g
	q = h
	goto e
x:
	p = b
	q = 40
	goto e
cn:
	ft = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ft {
		goto y
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fu
	if fu != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
y:
	dx = 0
	oN = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[128])))
	bn = Fn8153(m, oO, dx, dx)
	a = m.M
	if bn == 0 {
		p = b
		q = 14
		goto e
	}
	fv = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[106])))
	oQ = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[128])))
	oR = m.Env.PyDict_SetItem(m, oP, oQ, bn)
	a = m.M
	if !(0 <= oR) {
		j = bn
		k = 14
		l = dx
		n = 0
		goto d
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fw {
		goto z
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fx
	if fx != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
z:
	dy = 0
	oS = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[129])))
	bo = Fn8153(m, oT, dy, dy)
	a = m.M
	if bo == 0 {
		p = b
		q = 15
		goto e
	}
	fy = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[106])))
	oV = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[129])))
	oW = m.Env.PyDict_SetItem(m, oU, oV, bo)
	a = m.M
	if !(0 <= oW) {
		j = bo
		k = 15
		l = dy
		n = 0
		goto d
	}
	fz = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fz {
		goto A
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fA
	if fA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
A:
	dz = 0
	oX = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[130])))
	bp = Fn8153(m, oY, dz, dz)
	a = m.M
	if bp == 0 {
		p = b
		q = 16
		goto e
	}
	fB = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[106])))
	o0 = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[130])))
	o1 = m.Env.PyDict_SetItem(m, oZ, o0, bp)
	a = m.M
	if !(0 <= o1) {
		j = bp
		k = 16
		l = dz
		n = 0
		goto d
	}
	fC = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fC {
		goto B
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fD
	if fD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
B:
	dA = 0
	o2 = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[131])))
	bq = Fn8153(m, o3, dA, dA)
	a = m.M
	if bq == 0 {
		p = b
		q = 17
		goto e
	}
	fE = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[106])))
	o5 = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[131])))
	o6 = m.Env.PyDict_SetItem(m, o4, o5, bq)
	a = m.M
	if !(0 <= o6) {
		j = bq
		k = 17
		l = dA
		n = 0
		goto d
	}
	fF = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fF {
		goto C
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fG
	if fG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
C:
	dB = 0
	o7 = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[132])))
	br = Fn8153(m, o8, dB, dB)
	a = m.M
	if br == 0 {
		p = b
		q = 18
		goto e
	}
	fH = m.G1
	o9 = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[106])))
	pa = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[132])))
	pb = m.Env.PyDict_SetItem(m, o9, pa, br)
	a = m.M
	if !(0 <= pb) {
		j = br
		k = 18
		l = dB
		n = 0
		goto d
	}
	fI = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fI {
		goto D
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fJ
	if fJ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
D:
	dC = 0
	pc = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[133])))
	bs = Fn8153(m, pd, dC, dC)
	a = m.M
	if bs == 0 {
		p = b
		q = 19
		goto e
	}
	fK = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[106])))
	pf = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[133])))
	pg = m.Env.PyDict_SetItem(m, pe, pf, bs)
	a = m.M
	if !(0 <= pg) {
		j = bs
		k = 19
		l = dC
		n = 0
		goto d
	}
	fL = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fL {
		goto E
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fM
	if fM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
E:
	dD = 0
	ph = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[134])))
	bt = Fn8153(m, pi, dD, dD)
	a = m.M
	if bt == 0 {
		p = b
		q = 20
		goto e
	}
	fN = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[106])))
	pk = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[134])))
	pl = m.Env.PyDict_SetItem(m, pj, pk, bt)
	a = m.M
	if !(0 <= pl) {
		j = bt
		k = 20
		l = dD
		n = 0
		goto d
	}
	fO = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fO {
		goto F
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = fP
	if fP != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
F:
	dE = 0
	pm = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[135])))
	bu = Fn8153(m, pn, dE, dE)
	a = m.M
	if bu == 0 {
		p = b
		q = 21
		goto e
	}
	fQ = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[106])))
	pp = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[135])))
	pq = m.Env.PyDict_SetItem(m, po, pp, bu)
	a = m.M
	if !(0 <= pq) {
		j = bu
		k = 21
		l = dE
		n = 0
		goto d
	}
	fR = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fR {
		goto G
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = fS
	if fS != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
G:
	dF = 0
	pr = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[136])))
	bv = Fn8153(m, ps, dF, dF)
	a = m.M
	if bv == 0 {
		p = b
		q = 22
		goto e
	}
	fT = m.G1
	pt = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[106])))
	pu = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[136])))
	pv = m.Env.PyDict_SetItem(m, pt, pu, bv)
	a = m.M
	if !(0 <= pv) {
		j = bv
		k = 22
		l = dF
		n = 0
		goto d
	}
	fU = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fU {
		goto H
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = fV
	if fV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
H:
	dG = 0
	pw = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[137])))
	bw = Fn8153(m, px, dG, dG)
	a = m.M
	if bw == 0 {
		p = b
		q = 23
		goto e
	}
	fW = m.G1
	py = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[106])))
	pz = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[137])))
	pA = m.Env.PyDict_SetItem(m, py, pz, bw)
	a = m.M
	if !(0 <= pA) {
		j = bw
		k = 23
		l = dG
		n = 0
		goto d
	}
	fX = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fX {
		goto I
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fY
	if fY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
I:
	cX = m.G1
	zJ = *(*int64)(unsafe.Add(a, uint32(cX)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = zJ
	pB = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pB
	pC = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = pC
	pD = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[141])))
	bx = Fn8153(m, pD, b+48, 4)
	a = m.M
	if bx == 0 {
		p = b
		q = 25
		goto e
	}
	dH = m.G1
	zK = *(*int64)(unsafe.Add(a, uint32(dH)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = zK
	pE = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pE
	pF = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = pF
	dI = 0
co:
	fZ = *(*int32)(unsafe.Add(a, uint32(b+48+dI)))
	by = Fn8154(m, bx, fZ)
	a = m.M
	if by == 0 {
		goto J
	}
	pG = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[106])))
	pI = m.Env.PyDict_SetItem(m, pH, fZ, by)
	a = m.M
	if pI < 0 {
		goto J
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < f0 {
		goto K
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = f1
	if f1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
K:
	f2 = dI + 4
	if f2 != 16 {
		dI = f2
		goto co
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < f3 {
		goto L
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = f4
	if f4 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
L:
	dJ = 0
	pJ = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[142])))
	bz = Fn8153(m, pK, dJ, dJ)
	a = m.M
	if bz != 0 {
		goto cp
	}
	p = b
	q = 27
	goto e
p:
	j = E
	k = ei
	l = ej
	n = 0
	goto d
i:
	m6 = 0
	s = Z
	t = m6
	u = aa
	v = ab
	w = m6
	goto f
M:
	Z = m4
	aa = m5
	ab = 0
	goto i
N:
	s = 307
	t = y
	u = m2
	v = m3
	w = 0
	goto f
l:
	s = 366
	t = x
	u = c8
	v = c9
	w = 0
	goto f
O:
	s = 367
	t = x
	u = m0
	v = m1
	w = 0
	goto f
P:
	L = mV
	O = mW
	P = mX
	Q = mY
	R = 0
	S = mZ
	goto h
Q:
	mV = mR
	mW = mS
	mX = mT
	mY = mU
	mZ = 0
	goto P
J:
	mR = bx
	mS = 25
	mT = 0
	mU = by
	goto Q
cp:
	f5 = m.G1
	pL = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[106])))
	pM = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[142])))
	pN = m.Env.PyDict_SetItem(m, pL, pM, bz)
	a = m.M
	if !(0 <= pN) {
		j = bz
		k = 27
		l = dJ
		n = 0
		goto d
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < f6 {
		goto R
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = f7
	if f7 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
R:
	dK = 0
	pO = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[143])))
	bA = Fn8153(m, pP, dK, dK)
	a = m.M
	if bA == 0 {
		p = b
		q = 28
		goto e
	}
	f8 = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[106])))
	pR = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[143])))
	pS = m.Env.PyDict_SetItem(m, pQ, pR, bA)
	a = m.M
	if !(0 <= pS) {
		j = bA
		k = 28
		l = dK
		n = 0
		goto d
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < f9 {
		goto S
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = ga
	if ga != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
S:
	dL = 0
	pT = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[144])))
	bB = Fn8153(m, pU, dL, dL)
	a = m.M
	if bB == 0 {
		p = b
		q = 29
		goto e
	}
	gb = m.G1
	pV = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[106])))
	pW = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[143])))
	pX = m.Env.PyDict_SetItem(m, pV, pW, bB)
	a = m.M
	if !(0 <= pX) {
		j = bB
		k = 29
		l = dL
		n = 0
		goto d
	}
	gc = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gc {
		goto T
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gd
	if gd != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
T:
	dM = 0
	pY = m.G1
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[145])))
	bC = Fn8153(m, pZ, dM, dM)
	a = m.M
	if bC == 0 {
		p = b
		q = 30
		goto e
	}
	ge = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[106])))
	p1 = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[143])))
	p2 = m.Env.PyDict_SetItem(m, p0, p1, bC)
	a = m.M
	if !(0 <= p2) {
		j = bC
		k = 30
		l = dM
		n = 0
		goto d
	}
	gf = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gf {
		goto U
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gg
	if gg != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
U:
	dN = 0
	p3 = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[146])))
	bD = Fn8153(m, p4, dN, dN)
	a = m.M
	if bD == 0 {
		p = b
		q = 31
		goto e
	}
	gh = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[106])))
	p6 = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[143])))
	p7 = m.Env.PyDict_SetItem(m, p5, p6, bD)
	a = m.M
	if !(0 <= p7) {
		j = bD
		k = 31
		l = dN
		n = 0
		goto d
	}
	gi = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gi {
		goto V
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gj
	if gj != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
V:
	dO = 0
	p8 = m.G1
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[147])))
	bE = Fn8153(m, p9, dO, dO)
	a = m.M
	if bE == 0 {
		p = b
		q = 32
		goto e
	}
	gk = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[106])))
	qb = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[143])))
	qc = m.Env.PyDict_SetItem(m, qa, qb, bE)
	a = m.M
	if !(0 <= qc) {
		j = bE
		k = 32
		l = dO
		n = 0
		goto d
	}
	gl = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gl {
		goto W
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gm
	if gm != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
W:
	dP = 0
	qd = m.G1
	qe = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[148])))
	bF = Fn8153(m, qe, dP, dP)
	a = m.M
	if bF == 0 {
		p = b
		q = 33
		goto e
	}
	gn = m.G1
	qf = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[106])))
	qg = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[143])))
	qh = m.Env.PyDict_SetItem(m, qf, qg, bF)
	a = m.M
	if !(0 <= qh) {
		j = bF
		k = 33
		l = dP
		n = 0
		goto d
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gp {
		goto X
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gq
	if gq != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
X:
	dQ = 0
	qi = m.G1
	qj = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[149])))
	bG = Fn8153(m, qj, dQ, dQ)
	a = m.M
	if bG == 0 {
		p = b
		q = 34
		goto e
	}
	gr = m.G1
	qk = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[106])))
	ql = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[143])))
	qm = m.Env.PyDict_SetItem(m, qk, ql, bG)
	a = m.M
	if !(0 <= qm) {
		j = bG
		k = 34
		l = dQ
		n = 0
		goto d
	}
	gs = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gs {
		goto Y
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gt
	if gt != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
Y:
	dR = 0
	qn = m.G1
	qo = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[150])))
	bH = Fn8153(m, qo, dR, dR)
	a = m.M
	if bH == 0 {
		p = b
		q = 35
		goto e
	}
	gu = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[106])))
	qq = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[150])))
	qr = m.Env.PyDict_SetItem(m, qp, qq, bH)
	a = m.M
	if !(0 <= qr) {
		j = bH
		k = 35
		l = dR
		n = 0
		goto d
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gv {
		goto Z
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gw
	if gw != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
Z:
	dS = 0
	qs = m.G1
	qt = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[151])))
	bI = Fn8153(m, qt, dS, dS)
	a = m.M
	if bI == 0 {
		p = b
		q = 36
		goto e
	}
	gx = m.G1
	qu = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[106])))
	qv = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[151])))
	qw = m.Env.PyDict_SetItem(m, qu, qv, bI)
	a = m.M
	if !(0 <= qw) {
		j = bI
		k = 36
		l = dS
		n = 0
		goto d
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gy {
		goto aa
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = gz
	if gz != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aa:
	dT = 0
	qx = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[152])))
	bJ = Fn8153(m, qy, dT, dT)
	a = m.M
	if bJ == 0 {
		p = b
		q = 37
		goto e
	}
	gA = m.G1
	qz = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[106])))
	qA = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[153])))
	qB = m.Env.PyDict_SetItem(m, qz, qA, bJ)
	a = m.M
	if !(0 <= qB) {
		j = bJ
		k = 37
		l = dT
		n = 0
		goto d
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gB {
		goto ab
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gC
	if gC != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
ab:
	dU = 0
	qC = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[154])))
	bK = Fn8153(m, qD, dU, dU)
	a = m.M
	if bK == 0 {
		p = b
		q = 38
		goto e
	}
	gD = m.G1
	qE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[106])))
	qF = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[153])))
	qG = m.Env.PyDict_SetItem(m, qE, qF, bK)
	a = m.M
	if !(0 <= qG) {
		j = bK
		k = 38
		l = dU
		n = 0
		goto d
	}
	gE = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gE {
		goto ac
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gF
	if gF != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
ac:
	qH = m.G1
	qI = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[134])))
	ak = Fn8155(m, qI)
	a = m.M
	if ak == 0 {
		goto x
	}
	qJ = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[155])))
	qK = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(qK)+72))
	if gH == 0 {
		goto cq
	}
	qL = m.T0[gH].(func(*base.Module, int32, int32) int32)(m, ak, gG)
	a = m.M
	bL = qL
cr:
	if bL != 0 {
		goto cs
	}
	gI = 0
	U = 40
	V = gI
	W = ak
	X = gI
	goto j
cq:
	qM = m.Env.PyObject_GetAttr(m, ak, gG)
	a = m.M
	bL = qM
	goto cr
cs:
	gJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gJ {
		goto ad
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gK
	if gK != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ad:
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gL
	qN = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(qN)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qO
	bM = Fn8156(m, bL, b+52, -2147483647, gL)
	a = m.M
	gM = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gM {
		goto ae
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gN
	if gN != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
ae:
	if bM == 0 {
		goto x
	}
	gO = 0
	gP = m.G1
	qP = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[106])))
	qQ = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[157])))
	qR = m.Env.PyDict_SetItem(m, qP, qQ, bM)
	a = m.M
	if !(gO <= qR) {
		j = bM
		k = 40
		l = gO
		n = 0
		goto d
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gQ {
		goto af
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = gR
	if gR != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
af:
	b3 = m.G1
	gS = 0
	qS = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[158])))
	qT = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[159])))
	qU = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[106])))
	qV = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[160])))
	al = Fn8157(m, b3+838544, gS, qS, gS, qT, qU, qV)
	a = m.M
	if al == 0 {
		p = b
		q = 43
		goto e
	}
	qW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	qX = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(al)+64)) = dV
	gT = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < gT {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = gT + 1
ct:
	gU = 0
	gV = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[106])))
	qZ = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[158])))
	q0 = m.Env.PyDict_SetItem(m, qY, qZ, al)
	a = m.M
	if !(gU <= q0) {
		j = al
		k = 43
		l = gU
		n = 0
		goto d
	}
	gW = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gW {
		goto ag
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gX
	if gX != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ag:
	dW = 0
	dX = m.G1
	q1 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[109])))
	gY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[162])))
	q2 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[159])))
	E = Fn8158(m, dW, q1, gY, gY, q2, dW)
	a = m.M
	if E == 0 {
		p = b
		q = 48
		goto e
	}
	gZ = 49
	b4 = m.G1
	dY = 0
	q3 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[163])))
	q4 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[159])))
	q5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[106])))
	q6 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[164])))
	am = Fn8157(m, b4+838560, dY, q3, dY, q4, q5, q6)
	a = m.M
	if am == dY {
		ei = gZ
		ej = dW
		goto p
	}
	q7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	q8 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	q9 = m.G9
	ra = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[165])))
	if q8 != q9 {
		goto cu
	}
	rb = m.Env.PyDict_SetItem(m, E, g0, am)
	a = m.M
	g1 = rb
cv:
	g2 = 0
	if g1 < g2 {
		j = E
		k = gZ
		l = g2
		n = am
		goto d
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < g3 {
		goto ah
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = g4
	if g4 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ah:
	cY = 0
	g5 = 52
	b5 = m.G1
	rd = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[166])))
	re = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[159])))
	rf = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[106])))
	rg = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[167])))
	ae = Fn8157(m, b5+838576, cY, rd, cY, re, rf, rg)
	a = m.M
	if ae == cY {
		ei = g5
		ej = cY
		goto p
	}
	rh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	ri = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(ae)+64)) = dZ
	g6 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < g6 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = g6 + 1
cw:
	rj = *(*int32)(unsafe.Add(a, uint32(E)+4))
	rk = m.G9
	rl = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[169])))
	if rj != rk {
		goto cx
	}
	rm = m.Env.PyDict_SetItem(m, E, g7, ae)
	a = m.M
	g8 = rm
cy:
	g9 = 0
	if g8 < g9 {
		j = E
		k = g5
		l = g9
		n = ae
		goto d
	}
	ha = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ha {
		goto ai
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hb
	if hb != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ai:
	cZ = 0
	hc = 68
	b6 = m.G1
	ro = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[170])))
	rp = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[159])))
	rq = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[106])))
	rr = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[171])))
	an = Fn8157(m, b6+838592, cZ, ro, cZ, rp, rq, rr)
	a = m.M
	if an == cZ {
		ei = hc
		ej = cZ
		goto p
	}
	rs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	rt = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ru = m.G9
	rv = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[172])))
	if rt != ru {
		goto cz
	}
	rw = m.Env.PyDict_SetItem(m, E, hd, an)
	a = m.M
	he = rw
cA:
	hf = 0
	if he < hf {
		j = E
		k = hc
		l = hf
		n = an
		goto d
	}
	hg = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hg {
		goto aj
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hh
	if hh != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aj:
	hi = m.G1
	ry = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[109])))
	rz = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[162])))
	hj = 48
	rA = m.G8
	aW = Fn8159(m, rA, rz, ry, E)
	a = m.M
	if aW != 0 {
		goto cB
	}
	hk = 0
	j = E
	k = hj
	l = hk
	n = hk
	goto d
cu:
	rc = m.Env.PyObject_SetItem(m, E, g0, am)
	a = m.M
	g1 = rc
	goto cv
cx:
	rn = m.Env.PyObject_SetItem(m, E, g7, ae)
	a = m.M
	g8 = rn
	goto cy
cz:
	rx = m.Env.PyObject_SetItem(m, E, hd, an)
	a = m.M
	he = rx
	goto cA
cB:
	rB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	hl = 0
	hm = m.G1
	rC = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[106])))
	rD = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[162])))
	rE = m.Env.PyDict_SetItem(m, rC, rD, aW)
	a = m.M
	if rE < hl {
		j = E
		k = hj
		l = hl
		n = aW
		goto d
	}
	hn = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < hn {
		goto ak
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ho
	if ho != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ak:
	hp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hp {
		goto al
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hq
	if hq != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
al:
	rF = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[127])))
	ao = Fn8155(m, rG)
	a = m.M
	if ao == 0 {
		p = b
		q = 72
		goto e
	}
	rH = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[173])))
	rI = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(rI)+72))
	if hs == 0 {
		goto cC
	}
	rJ = m.T0[hs].(func(*base.Module, int32, int32) int32)(m, ao, hr)
	a = m.M
	aX = rJ
cD:
	if aX != 0 {
		goto cE
	}
	ht = 0
	j = ao
	k = 72
	l = ht
	n = ht
	goto d
cC:
	rK = m.Env.PyObject_GetAttr(m, ao, hr)
	a = m.M
	aX = rK
	goto cD
cE:
	hu = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hu {
		goto am
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hv
	if hv != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aX
	H = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if H == 0 {
		z = 72
		A = 0
		B = aX
		goto g
	}
	hw = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < hw {
		goto an
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = hx
	if hx != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
an:
	hy = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hy {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = hy + 1
cF:
	c0 = 72
	C = Fn8160(m, H)
	a = m.M
	if C == 0 {
		j = H
		k = c0
		l = 0
		n = H
		goto d
	}
	hz = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hz {
		goto ao
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hA
	if hA != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ao:
	F = Fn8161(m, C)
	a = m.M
	if F == 0 {
		mR = H
		mS = c0
		mT = 0
		mU = C
		goto Q
	}
	d0 = 0
	hB = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[174])))
	rL = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[159])))
	r = Fn8158(m, F, C, hC, hC, rL, d0)
	a = m.M
	if r == d0 {
		mV = H
		mW = c0
		mX = d0
		mY = C
		mZ = F
		goto P
	}
	if C == H {
		goto cG
	}
	hD = 0
	rM = m.G1
	rN = m.Env.PyDict_SetItemString(m, r, rM+88903, H)
	a = m.M
	if rN < hD {
		L = H
		O = c0
		P = hD
		Q = C
		R = r
		S = F
		goto h
	}
cG:
	hE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hE {
		goto ap
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hF
	if hF != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ap:
	hG = 0
	J = m.Env.PyList_New(m, hG)
	a = m.M
	if J == 0 {
		s = 72
		t = hG
		u = C
		v = r
		w = F
		goto f
	}
	c1 = 0
	hH = 73
	b7 = m.G1
	rO = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[175])))
	rP = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[159])))
	rQ = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[106])))
	rR = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[176])))
	af = Fn8157(m, b7+838608, c1, rO, c1, rP, rQ, rR)
	a = m.M
	if af == c1 {
		L = J
		O = hH
		P = c1
		Q = C
		R = r
		S = F
		goto h
	}
	rS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	rT = m.Env.PyList_Append(m, J, af)
	a = m.M
	rU = *(*int32)(unsafe.Add(a, uint32(r)+4))
	rV = m.G9
	rW = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[165])))
	if rU != rV {
		goto cH
	}
	rX = m.Env.PyDict_SetItem(m, r, hI, af)
	a = m.M
	hJ = rX
cI:
	if 0 <= hJ {
		goto cJ
	}
	L = J
	O = hH
	P = af
	Q = C
	R = r
	S = F
	goto h
cH:
	rY = m.Env.PyObject_SetItem(m, r, hI, af)
	a = m.M
	hJ = rY
	goto cI
cJ:
	hK = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hK {
		goto aq
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hL
	if hL != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aq:
	c2 = 0
	hM = 78
	b8 = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[177])))
	r0 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[159])))
	r1 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[106])))
	r2 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[178])))
	ap = Fn8157(m, b8+838624, c2, rZ, c2, r0, r1, r2)
	a = m.M
	if ap == c2 {
		L = J
		O = hM
		P = c2
		Q = C
		R = r
		S = F
		goto h
	}
	r3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	r4 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	r5 = m.G9
	r6 = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[179])))
	if r4 != r5 {
		goto cK
	}
	r7 = m.Env.PyDict_SetItem(m, r, hN, ap)
	a = m.M
	hO = r7
cL:
	if 0 <= hO {
		goto cM
	}
	L = J
	O = hM
	P = ap
	Q = C
	R = r
	S = F
	goto h
cK:
	r8 = m.Env.PyObject_SetItem(m, r, hN, ap)
	a = m.M
	hO = r8
	goto cL
cM:
	hP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hP {
		goto ar
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hQ
	if hQ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ar:
	c3 = 0
	hR = 82
	b9 = m.G1
	r9 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[180])))
	sa = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[159])))
	sb = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[106])))
	sc = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[181])))
	aq = Fn8157(m, b9+838640, c3, r9, c3, sa, sb, sc)
	a = m.M
	if aq == c3 {
		L = J
		O = hR
		P = c3
		Q = C
		R = r
		S = F
		goto h
	}
	sd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	se = *(*int32)(unsafe.Add(a, uint32(r)+4))
	sf = m.G9
	sg = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[182])))
	if se != sf {
		goto cN
	}
	sh = m.Env.PyDict_SetItem(m, r, hS, aq)
	a = m.M
	hT = sh
cO:
	if 0 <= hT {
		goto cP
	}
	L = J
	O = hR
	P = aq
	Q = C
	R = r
	S = F
	goto h
cN:
	si = m.Env.PyObject_SetItem(m, r, hS, aq)
	a = m.M
	hT = si
	goto cO
cP:
	hU = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hU {
		goto as
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hV
	if hV != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
as:
	c4 = 0
	hW = 85
	ca = m.G1
	sj = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[183])))
	sk = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[159])))
	sl = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[106])))
	sm = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[184])))
	ar = Fn8157(m, ca+838656, c4, sj, c4, sk, sl, sm)
	a = m.M
	if ar == c4 {
		L = J
		O = hW
		P = c4
		Q = C
		R = r
		S = F
		goto h
	}
	sn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	so = *(*int32)(unsafe.Add(a, uint32(r)+4))
	sp = m.G9
	sq = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[185])))
	if so != sp {
		goto cQ
	}
	sr = m.Env.PyDict_SetItem(m, r, hX, ar)
	a = m.M
	hY = sr
cR:
	if 0 <= hY {
		goto cS
	}
	L = J
	O = hW
	P = ar
	Q = C
	R = r
	S = F
	goto h
cQ:
	ss = m.Env.PyObject_SetItem(m, r, hX, ar)
	a = m.M
	hY = ss
	goto cR
cS:
	hZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hZ {
		goto at
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = h0
	if h0 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
at:
	st = m.G1
	su = *(*int32)(unsafe.Add(a, uint32(st)+uint32(_consts[174])))
	as = Fn8159(m, F, su, C, r)
	a = m.M
	if as == 0 {
		L = J
		O = 72
		P = 0
		Q = C
		R = r
		S = F
		goto h
	}
	sv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	Fn8162(m, J, as)
	a = m.M
	h1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < h1 {
		goto au
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = h2
	if h2 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
au:
	h3 = m.G1
	sw = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[106])))
	sx = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[174])))
	sy = m.Env.PyDict_SetItem(m, sw, sx, as)
	a = m.M
	if !(0 <= sy) {
		s = 72
		t = as
		u = C
		v = r
		w = F
		goto f
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < h4 {
		goto av
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = h5
	if h5 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
av:
	h6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < h6 {
		goto aw
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = h7
	if h7 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aw:
	h8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < h8 {
		goto ax
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = h9
	if h9 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ax:
	ia = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ia {
		goto ay
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ib
	if ib != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ay:
	at = 1
	d1 = 0
	cb = m.G1
	sz = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[186])))
	sA = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[159])))
	sB = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[106])))
	sC = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[187])))
	aY = Fn8157(m, cb+838672, d1, sz, d1, sA, sB, sC)
	a = m.M
	if aY == 0 {
		c = b
		d = at
		e = 95
		goto a
	}
	sD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	ic = m.G1
	sE = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[106])))
	sF = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[186])))
	sG = m.Env.PyDict_SetItem(m, sE, sF, aY)
	a = m.M
	if !(0 <= sG) {
		Z = 95
		aa = aY
		ab = d1
		goto i
	}
	id = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < id {
		goto az
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ie
	if ie != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
az:
	d2 = 0
	d3 = m.G1
	sH = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[109])))
	ig = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[188])))
	sI = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[159])))
	T = Fn8158(m, d2, sH, ig, ig, sI, d2)
	a = m.M
	if T == 0 {
		c = b
		d = at
		e = 105
		goto a
	}
	ih = 106
	cc = m.G1
	d4 = 0
	sJ = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[189])))
	sK = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[159])))
	sL = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[106])))
	sM = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[190])))
	au = Fn8157(m, cc+838688, d4, sJ, d4, sK, sL, sM)
	a = m.M
	if au == d4 {
		Z = ih
		aa = T
		ab = d2
		goto i
	}
	sN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	sO = *(*int32)(unsafe.Add(a, uint32(T)+4))
	sP = m.G9
	sQ = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[165])))
	if sO != sP {
		goto cT
	}
	sR = m.Env.PyDict_SetItem(m, T, ii, au)
	a = m.M
	ij = sR
cU:
	ik = 0
	if ik <= ij {
		goto cV
	}
	s = ih
	t = 0
	u = T
	v = ik
	w = au
	goto f
cT:
	sS = m.Env.PyObject_SetItem(m, T, ii, au)
	a = m.M
	ij = sS
	goto cU
cV:
	il = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < il {
		goto aA
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = im
	if im != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aA:
	in = m.G1
	sT = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[109])))
	sU = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[188])))
	io = 105
	sV = m.G8
	aZ = Fn8159(m, sV, sU, sT, T)
	a = m.M
	if aZ == 0 {
		m4 = io
		m5 = T
		goto M
	}
	sW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	ip = 0
	iq = m.G1
	sX = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[106])))
	sY = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[188])))
	sZ = m.Env.PyDict_SetItem(m, sX, sY, aZ)
	a = m.M
	if !(ip <= sZ) {
		s = io
		t = 0
		u = T
		v = ip
		w = aZ
		goto f
	}
	ir = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ir {
		goto aB
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = is
	if is != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aB:
	it = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < it {
		goto aC
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = iu
	if iu != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aC:
	d5 = 0
	d6 = m.G1
	s0 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[109])))
	iv = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[191])))
	s1 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[159])))
	o = Fn8158(m, d5, s0, iv, iv, s1, d5)
	a = m.M
	if o == 0 {
		c = b
		d = at
		e = 111
		goto a
	}
	iw = 112
	cd = m.G1
	d7 = 0
	s2 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[192])))
	s3 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[159])))
	s4 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[106])))
	s5 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[193])))
	av = Fn8157(m, cd+838704, d7, s2, d7, s3, s4, s5)
	a = m.M
	if av == d7 {
		Z = iw
		aa = o
		ab = d5
		goto i
	}
	s6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	s7 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	s8 = m.G9
	s9 = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[165])))
	if s7 != s8 {
		goto cW
	}
	ta = m.Env.PyDict_SetItem(m, o, ix, av)
	a = m.M
	iy = ta
cX:
	iz = 0
	if iz <= iy {
		goto cY
	}
	s = iw
	t = 0
	u = o
	v = iz
	w = av
	goto f
cW:
	tb = m.Env.PyObject_SetItem(m, o, ix, av)
	a = m.M
	iy = tb
	goto cX
cY:
	iA = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < iA {
		goto aD
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = iB
	if iB != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aD:
	iC = 119
	c5 = 0
	ce = m.G1
	tc = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[194])))
	td = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[159])))
	te = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[106])))
	tf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[195])))
	aw = Fn8157(m, ce+838720, c5, tc, c5, td, te, tf)
	a = m.M
	if aw == c5 {
		Z = iC
		aa = o
		ab = c5
		goto i
	}
	tg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	th = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ti = m.G9
	tj = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[196])))
	if th != ti {
		goto cZ
	}
	tk = m.Env.PyDict_SetItem(m, o, iD, aw)
	a = m.M
	iE = tk
c0:
	iF = 0
	if iF <= iE {
		goto c1
	}
	s = iC
	t = 0
	u = o
	v = iF
	w = aw
	goto f
cZ:
	tl = m.Env.PyObject_SetItem(m, o, iD, aw)
	a = m.M
	iE = tl
	goto c0
c1:
	iG = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < iG {
		goto aE
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = iH
	if iH != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aE:
	iI = 143
	d8 = 0
	cf = m.G1
	tm = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[197])))
	tn = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[159])))
	to = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[106])))
	tp = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[198])))
	ax = Fn8157(m, cf+838736, 8, tm, d8, tn, to, tp)
	a = m.M
	if ax == d8 {
		Z = iI
		aa = o
		ab = d8
		goto i
	}
	tq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	tr = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ts = m.G9
	tt = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[199])))
	if tr != ts {
		goto c2
	}
	tu = m.Env.PyDict_SetItem(m, o, iJ, ax)
	a = m.M
	iK = tu
c3:
	iL = 0
	if iL <= iK {
		goto c4
	}
	s = iI
	t = 0
	u = o
	v = iL
	w = ax
	goto f
c2:
	tv = m.Env.PyObject_SetItem(m, o, iJ, ax)
	a = m.M
	iK = tv
	goto c3
c4:
	iM = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < iM {
		goto aF
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = iN
	if iN != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aF:
	iO = 199
	d9 = 0
	cg = m.G1
	tw = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[200])))
	tx = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[159])))
	ty = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[106])))
	tz = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[201])))
	ay = Fn8157(m, cg+838752, 8, tw, d9, tx, ty, tz)
	a = m.M
	if ay == d9 {
		Z = iO
		aa = o
		ab = d9
		goto i
	}
	tA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	tB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	tC = m.G9
	tD = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[202])))
	if tB != tC {
		goto c5
	}
	tE = m.Env.PyDict_SetItem(m, o, iP, ay)
	a = m.M
	iQ = tE
c6:
	iR = 0
	if iR <= iQ {
		goto c7
	}
	s = iO
	t = 0
	u = o
	v = iR
	w = ay
	goto f
c5:
	tF = m.Env.PyObject_SetItem(m, o, iP, ay)
	a = m.M
	iQ = tF
	goto c6
c7:
	iS = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < iS {
		goto aG
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = iT
	if iT != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aG:
	iU = 234
	ea = 0
	ch = m.G1
	tG = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[203])))
	tH = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[159])))
	tI = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[106])))
	tJ = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[204])))
	az = Fn8157(m, ch+838768, 8, tG, ea, tH, tI, tJ)
	a = m.M
	if az == ea {
		Z = iU
		aa = o
		ab = ea
		goto i
	}
	tK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	tL = *(*int32)(unsafe.Add(a, uint32(o)+4))
	tM = m.G9
	tN = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[205])))
	if tL != tM {
		goto c8
	}
	tO = m.Env.PyDict_SetItem(m, o, iV, az)
	a = m.M
	iW = tO
c9:
	iX = 0
	if iX <= iW {
		goto da
	}
	s = iU
	t = 0
	u = o
	v = iX
	w = az
	goto f
c8:
	tP = m.Env.PyObject_SetItem(m, o, iV, az)
	a = m.M
	iW = tP
	goto c9
da:
	iY = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < iY {
		goto aH
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = iZ
	if iZ != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aH:
	i0 = m.G1
	tQ = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[109])))
	tR = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[191])))
	i1 = 111
	tS = m.G8
	a0 = Fn8159(m, tS, tR, tQ, o)
	a = m.M
	if a0 == 0 {
		m4 = i1
		m5 = o
		goto M
	}
	tT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a0)
	a = m.M
	i2 = 0
	i3 = m.G1
	tU = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[106])))
	tV = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[191])))
	tW = m.Env.PyDict_SetItem(m, tU, tV, a0)
	a = m.M
	if !(i2 <= tW) {
		s = i1
		t = 0
		u = o
		v = i2
		w = a0
		goto f
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < i4 {
		goto aI
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = i5
	if i5 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aI:
	i6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < i6 {
		goto aJ
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = i7
	if i7 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aJ:
	tX = m.G1
	tY = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[128])))
	aA = Fn8155(m, tY)
	a = m.M
	if aA == 0 {
		c = b
		d = at
		e = 248
		goto a
	}
	tZ = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[206])))
	t0 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	i9 = *(*int32)(unsafe.Add(a, uint32(t0)+72))
	if i9 == 0 {
		goto db
	}
	t1 = m.T0[i9].(func(*base.Module, int32, int32) int32)(m, aA, i8)
	a = m.M
	bN = t1
dc:
	if bN != 0 {
		goto dd
	}
	ja = 0
	U = 248
	V = ja
	W = aA
	X = ja
	goto j
db:
	t2 = m.Env.PyObject_GetAttr(m, aA, i8)
	a = m.M
	bN = t2
	goto dc
dd:
	jb = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < jb {
		goto aK
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = jc
	if jc != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aK:
	jd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jd
	t3 = m.G1
	t4 = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t4
	bO = Fn8156(m, bN, b+52, -2147483647, jd)
	a = m.M
	je = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < je {
		goto aL
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = jf
	if jf != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
aL:
	if bO == 0 {
		c = b
		d = at
		e = 248
		goto a
	}
	jg = 0
	jh = m.G1
	t5 = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[106])))
	t6 = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[208])))
	t7 = m.Env.PyDict_SetItem(m, t5, t6, bO)
	a = m.M
	if !(jg <= t7) {
		Z = 248
		aa = bO
		ab = jg
		goto i
	}
	ji = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ji {
		goto aM
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = jj
	if jj != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
aM:
	t8 = m.G1
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[130])))
	aB = Fn8155(m, t9)
	a = m.M
	if aB == 0 {
		c = b
		d = at
		e = 249
		goto a
	}
	ua = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[209])))
	ub = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	jl = *(*int32)(unsafe.Add(a, uint32(ub)+72))
	if jl == 0 {
		goto de
	}
	uc = m.T0[jl].(func(*base.Module, int32, int32) int32)(m, aB, jk)
	a = m.M
	bP = uc
df:
	if bP != 0 {
		goto dg
	}
	z = 249
	A = 0
	B = aB
	goto g
de:
	ud = m.Env.PyObject_GetAttr(m, aB, jk)
	a = m.M
	bP = ud
	goto df
dg:
	jm = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < jm {
		goto aN
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = jn
	if jn != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aN:
	jo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jo
	ue = m.G1
	uf = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = uf
	bQ = Fn8156(m, bP, b+52, -2147483647, jo)
	a = m.M
	jp = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < jp {
		goto aO
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = jq
	if jq != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
aO:
	if bQ == 0 {
		c = b
		d = at
		e = 249
		goto a
	}
	jr = 0
	js = m.G1
	ug = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[106])))
	uh = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[210])))
	ui = m.Env.PyDict_SetItem(m, ug, uh, bQ)
	a = m.M
	if !(jr <= ui) {
		Z = 249
		aa = bQ
		ab = jr
		goto i
	}
	jt = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < jt {
		goto aP
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ju
	if ju != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aP:
	bR = m.Env.PyDict_New(m)
	a = m.M
	if bR == 0 {
		c = b
		d = at
		e = 250
		goto a
	}
	ci = 0
	jv = m.G1
	uj = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[106])))
	uk = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[211])))
	ul = m.Env.PyDict_SetItem(m, uj, uk, bR)
	a = m.M
	if !(ci <= ul) {
		jw = 0
		s = 250
		t = jw
		u = bR
		v = jw
		w = ci
		goto f
	}
	jx = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < jx {
		goto aQ
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = jy
	if jy != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
aQ:
	um = m.G20
	un = *(*int32)(unsafe.Add(a, uint32(um)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = un
	G = 1
	I = m.Env.PyTuple_FromArray(m, b+48, G)
	a = m.M
	if I == 0 {
		c = b
		d = G
		e = 253
		goto a
	}
	jz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < jz {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = jz + 1
dh:
	c6 = 253
	N = Fn8160(m, I)
	a = m.M
	if N == 0 {
		s = c6
		t = 0
		u = I
		v = I
		w = ci
		goto f
	}
	jA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < jA {
		goto aR
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = jB
	if jB != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aR:
	Y = Fn8161(m, N)
	a = m.M
	if Y == 0 {
		s = c6
		t = N
		u = I
		v = 0
		w = ci
		goto f
	}
	eb = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[212])))
	uo = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[159])))
	up = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[213])))
	ag = Fn8158(m, Y, N, jC, jC, uo, up)
	a = m.M
	if ag == 0 {
		s = c6
		t = N
		u = I
		v = Y
		w = ci
		goto f
	}
	if N == I {
		goto di
	}
	uq = m.G1
	ur = m.Env.PyDict_SetItemString(m, ag, uq+88903, I)
	a = m.M
	if !(0 <= ur) {
		s = c6
		t = N
		u = I
		v = Y
		w = ag
		goto f
	}
di:
	jD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < jD {
		goto aS
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = jE
	if jE != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aS:
	us = m.G1
	ut = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[212])))
	a1 = Fn8159(m, Y, ut, N, ag)
	a = m.M
	if a1 == 0 {
		U = 253
		V = N
		W = Y
		X = ag
		goto j
	}
	uu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a1)
	a = m.M
	jF = m.G1
	uv = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[106])))
	uw = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[212])))
	ux = m.Env.PyDict_SetItem(m, uv, uw, a1)
	a = m.M
	if !(0 <= ux) {
		s = 253
		t = N
		u = a1
		v = Y
		w = ag
		goto f
	}
	jG = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < jG {
		goto aT
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = jH
	if jH != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aT:
	jI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < jI {
		goto aU
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = jJ
	if jJ != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aU:
	jK = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < jK {
		goto aV
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = jL
	if jL != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aV:
	jM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < jM {
		goto aW
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = jN
	if jN != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aW:
	cj = m.G1
	uy = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[214])))
	uz = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[159])))
	uA = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[106])))
	uB = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[215])))
	a2 = Fn8157(m, cj+838784, 8, uy, 0, uz, uA, uB)
	a = m.M
	if a2 == 0 {
		c = b
		d = G
		e = 257
		goto a
	}
	uC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a2)
	a = m.M
	jO = m.G1
	uD = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[106])))
	uE = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[214])))
	uF = m.Env.PyDict_SetItem(m, uD, uE, a2)
	a = m.M
	if !(0 <= uF) {
		g = b
		h = 257
		i = a2
		goto b
	}
	jP = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < jP {
		goto aX
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = jQ
	if jQ != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aX:
	ck = m.G1
	jR = 0
	uG = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[216])))
	uH = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[159])))
	uI = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[106])))
	uJ = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[217])))
	a3 = Fn8157(m, ck+838800, jR, uG, jR, uH, uI, uJ)
	a = m.M
	if a3 == 0 {
		c = b
		d = G
		e = 276
		goto a
	}
	uK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a3)
	a = m.M
	jS = m.G1
	uL = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[106])))
	uM = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[216])))
	uN = m.Env.PyDict_SetItem(m, uL, uM, a3)
	a = m.M
	if !(0 <= uN) {
		g = b
		h = 276
		i = a3
		goto b
	}
	jT = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < jT {
		goto aY
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = jU
	if jU != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aY:
	cl = m.G1
	jV = 0
	uO = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[218])))
	uP = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[159])))
	uQ = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[106])))
	uR = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[219])))
	a4 = Fn8157(m, cl+838816, jV, uO, jV, uP, uQ, uR)
	a = m.M
	if a4 == 0 {
		c = b
		d = G
		e = 280
		goto a
	}
	uS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a4)
	a = m.M
	jW = m.G1
	uT = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[106])))
	uU = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[218])))
	uV = m.Env.PyDict_SetItem(m, uT, uU, a4)
	a = m.M
	if !(0 <= uV) {
		g = b
		h = 280
		i = a4
		goto b
	}
	jX = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < jX {
		goto aZ
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = jY
	if jY != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aZ:
	cm = m.G1
	jZ = 0
	uW = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[220])))
	uX = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[159])))
	uY = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[106])))
	uZ = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[221])))
	a5 = Fn8157(m, cm+838832, jZ, uW, jZ, uX, uY, uZ)
	a = m.M
	if a5 == 0 {
		c = b
		d = G
		e = 295
		goto a
	}
	u0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a5)
	a = m.M
	j0 = m.G1
	u1 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[106])))
	u2 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[220])))
	u3 = m.Env.PyDict_SetItem(m, u1, u2, a5)
	a = m.M
	if !(0 <= u3) {
		g = b
		h = 295
		i = a5
		goto b
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < j1 {
		goto a0
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = j2
	if j2 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
a0:
	cn = m.G1
	j3 = 0
	u4 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[222])))
	u5 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[159])))
	u6 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[106])))
	u7 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[223])))
	a6 = Fn8157(m, cn+838848, j3, u4, j3, u5, u6, u7)
	a = m.M
	if a6 == 0 {
		c = b
		d = G
		e = 299
		goto a
	}
	u8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a6)
	a = m.M
	j4 = m.G1
	u9 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[106])))
	va = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[222])))
	vb = m.Env.PyDict_SetItem(m, u9, va, a6)
	a = m.M
	if !(0 <= vb) {
		g = b
		h = 299
		i = a6
		goto b
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < j5 {
		goto a1
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = j6
	if j6 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
a1:
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		c = b
		d = G
		e = 307
		goto a
	}
	vc = m.G1
	vd = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[153])))
	aC = Fn8155(m, vd)
	a = m.M
	if aC == 0 {
		g = b
		h = 307
		i = y
		goto b
	}
	ve = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[224])))
	vf = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	j8 = *(*int32)(unsafe.Add(a, uint32(vf)+72))
	if j8 == 0 {
		goto dj
	}
	vg = m.T0[j8].(func(*base.Module, int32, int32) int32)(m, aC, j7)
	a = m.M
	ah = vg
dk:
	j9 = 0
	if ah != 0 {
		goto dl
	}
	U = 307
	V = y
	W = aC
	X = j9
	goto j
dj:
	vh = m.Env.PyObject_GetAttr(m, aC, j7)
	a = m.M
	ah = vh
	goto dk
dl:
	ka = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ka {
		goto a2
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = kb
	if kb != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
a2:
	vi = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[225])))
	vj = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	kd = *(*int32)(unsafe.Add(a, uint32(vj)+72))
	if kd == 0 {
		goto dm
	}
	vk = m.T0[kd].(func(*base.Module, int32, int32) int32)(m, ah, kc)
	a = m.M
	aD = vk
dn:
	if aD != 0 {
		goto do
	}
	z = 307
	A = y
	B = ah
	goto g
dm:
	vl = m.Env.PyObject_GetAttr(m, ah, kc)
	a = m.M
	aD = vl
	goto dn
do:
	ke = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ke {
		goto a3
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = kf
	if kf != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a3:
	kg = 307
	vm = m.G1
	vn = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[216])))
	bS = Fn8155(m, vn)
	a = m.M
	if bS == 0 {
		U = kg
		V = y
		W = aD
		X = j9
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aD
	bT = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if bT == 0 {
		U = kg
		V = y
		W = aD
		X = bS
		goto j
	}
	kh = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < kh {
		goto a4
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ki
	if ki != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
a4:
	kj = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < kj {
		goto a5
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = kk
	if kk != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
a5:
	co = 0
	vo = m.G1
	vp = *(*int32)(unsafe.Add(a, uint32(vo)+uint32(_consts[226])))
	vq = m.Env.PyDict_SetItem(m, y, vp, bT)
	a = m.M
	if vq < co {
		m2 = bT
		m3 = co
		goto N
	}
	kl = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < kl {
		goto a6
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = km
	if km != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
a6:
	vr = m.G1
	vs = *(*int32)(unsafe.Add(a, uint32(vr)+uint32(_consts[143])))
	aE = Fn8155(m, vs)
	a = m.M
	if aE == 0 {
		g = b
		h = 308
		i = y
		goto b
	}
	vt = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(vt)+uint32(_consts[224])))
	vu = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	ko = *(*int32)(unsafe.Add(a, uint32(vu)+72))
	if ko == 0 {
		goto dp
	}
	vv = m.T0[ko].(func(*base.Module, int32, int32) int32)(m, aE, kn)
	a = m.M
	ai = vv
dq:
	if ai != 0 {
		goto dr
	}
	s = 308
	t = y
	u = aE
	v = co
	w = 0
	goto f
dp:
	vw = m.Env.PyObject_GetAttr(m, aE, kn)
	a = m.M
	ai = vw
	goto dq
dr:
	kp = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < kp {
		goto a7
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = kq
	if kq != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
a7:
	vx = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[227])))
	vy = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	ks = *(*int32)(unsafe.Add(a, uint32(vy)+72))
	if ks == 0 {
		goto ds
	}
	vz = m.T0[ks].(func(*base.Module, int32, int32) int32)(m, ai, kr)
	a = m.M
	aF = vz
dt:
	if aF != 0 {
		goto du
	}
	z = 308
	A = y
	B = ai
	goto g
ds:
	vA = m.Env.PyObject_GetAttr(m, ai, kr)
	a = m.M
	aF = vA
	goto dt
du:
	kt = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < kt {
		goto a8
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ku
	if ku != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a8:
	kv = 308
	vB = m.G1
	vC = *(*int32)(unsafe.Add(a, uint32(vB)+uint32(_consts[220])))
	bU = Fn8155(m, vC)
	a = m.M
	if bU == 0 {
		s = kv
		t = y
		u = aF
		v = co
		w = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aF
	bV = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if bV == 0 {
		s = kv
		t = y
		u = aF
		v = co
		w = bU
		goto f
	}
	kw = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < kw {
		goto a9
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = kx
	if kx != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
a9:
	ky = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ky {
		goto ba
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = kz
	if kz != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
ba:
	ec = 0
	vD = m.G1
	vE = *(*int32)(unsafe.Add(a, uint32(vD)+uint32(_consts[228])))
	vF = m.Env.PyDict_SetItem(m, y, vE, bV)
	a = m.M
	if !(ec <= vF) {
		U = 307
		V = y
		W = bV
		X = ec
		goto j
	}
	kA = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < kA {
		goto bb
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = kB
	if kB != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
bb:
	vG = m.G1
	vH = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[212])))
	a7 = Fn8155(m, vH)
	a = m.M
	if a7 == 0 {
		g = b
		h = 309
		i = y
		goto b
	}
	kC = 309
	vI = m.G1
	vJ = *(*int32)(unsafe.Add(a, uint32(vI)+uint32(_consts[222])))
	bW = Fn8155(m, vJ)
	a = m.M
	if bW == 0 {
		U = kC
		V = y
		W = a7
		X = ec
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a7
	bX = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if bX == 0 {
		U = kC
		V = y
		W = a7
		X = bW
		goto j
	}
	kD = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < kD {
		goto bc
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = kE
	if kE != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bc:
	kF = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < kF {
		goto bd
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = kG
	if kG != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
bd:
	kH = 0
	vK = m.G1
	vL = *(*int32)(unsafe.Add(a, uint32(vK)+uint32(_consts[229])))
	vM = m.Env.PyDict_SetItem(m, y, vL, bX)
	a = m.M
	if vM < kH {
		m2 = bX
		m3 = kH
		goto N
	}
	kI = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < kI {
		goto be
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = kJ
	if kJ != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
be:
	kK = m.G1
	vN = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[106])))
	vO = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[230])))
	vP = m.Env.PyDict_SetItem(m, vN, vO, y)
	a = m.M
	if !(0 <= vP) {
		g = b
		h = 306
		i = y
		goto b
	}
	kL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < kL {
		goto bf
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = kM
	if kM != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bf:
	cp = m.G1
	kN = 0
	vQ = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[231])))
	vR = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[159])))
	vS = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[106])))
	vT = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[232])))
	a8 = Fn8157(m, cp+838864, kN, vQ, kN, vR, vS, vT)
	a = m.M
	if a8 == 0 {
		c = b
		d = G
		e = 313
		goto a
	}
	vU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a8)
	a = m.M
	kO = m.G1
	vV = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[106])))
	vW = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[231])))
	vX = m.Env.PyDict_SetItem(m, vV, vW, a8)
	a = m.M
	if !(0 <= vX) {
		g = b
		h = 313
		i = a8
		goto b
	}
	kP = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < kP {
		goto bg
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = kQ
	if kQ != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bg:
	cq = m.G1
	kR = 0
	vY = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[233])))
	vZ = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[159])))
	v0 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[106])))
	v1 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[234])))
	a9 = Fn8157(m, cq+838880, kR, vY, kR, vZ, v0, v1)
	a = m.M
	if a9 == 0 {
		c = b
		d = G
		e = 323
		goto a
	}
	v2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a9)
	a = m.M
	kS = m.G1
	v3 = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[106])))
	v4 = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[233])))
	v5 = m.Env.PyDict_SetItem(m, v3, v4, a9)
	a = m.M
	if !(0 <= v5) {
		g = b
		h = 323
		i = a9
		goto b
	}
	kT = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < kT {
		goto bh
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = kU
	if kU != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bh:
	cr = m.G1
	kV = 0
	v6 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[235])))
	v7 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[159])))
	v8 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[106])))
	v9 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[236])))
	ba = Fn8157(m, cr+838896, kV, v6, kV, v7, v8, v9)
	a = m.M
	if ba == 0 {
		c = b
		d = G
		e = 344
		goto a
	}
	wa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ba)
	a = m.M
	kW = m.G1
	wb = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[106])))
	wc = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[235])))
	wd = m.Env.PyDict_SetItem(m, wb, wc, ba)
	a = m.M
	if !(0 <= wd) {
		g = b
		h = 344
		i = ba
		goto b
	}
	kX = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < kX {
		goto bi
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = kY
	if kY != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bi:
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		c = b
		d = G
		e = 362
		goto a
	}
	cs = 362
	we = m.G1
	wf = *(*int32)(unsafe.Add(a, uint32(we)+uint32(_consts[237])))
	wg = m.G33
	wh = m.Env.PyDict_SetItem(m, D, wf, wg)
	a = m.M
	if wh < 0 {
		g = b
		h = cs
		i = D
		goto b
	}
	wi = m.G1
	wj = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[238])))
	wk = m.G27
	wl = m.Env.PyDict_SetItem(m, D, wj, wk)
	a = m.M
	if wl < 0 {
		g = b
		h = cs
		i = D
		goto b
	}
	wm = m.G1
	wn = *(*int32)(unsafe.Add(a, uint32(wm)+uint32(_consts[239])))
	wo = m.G25
	wp = m.Env.PyDict_SetItem(m, D, wn, wo)
	a = m.M
	if wp < 0 {
		g = b
		h = cs
		i = D
		goto b
	}
	wq = m.G1
	wr = *(*int32)(unsafe.Add(a, uint32(wq)+uint32(_consts[240])))
	ws = m.G58
	wt = m.Env.PyDict_SetItem(m, D, wr, ws)
	a = m.M
	if wt < 0 {
		g = b
		h = cs
		i = D
		goto b
	}
	wu = m.G1
	wv = *(*int32)(unsafe.Add(a, uint32(wu)+uint32(_consts[241])))
	bY = Fn8155(m, wv)
	a = m.M
	if bY == 0 {
		g = b
		h = cs
		i = D
		goto b
	}
	ed = 0
	ww = m.G1
	wx = *(*int32)(unsafe.Add(a, uint32(ww)+uint32(_consts[242])))
	wy = m.Env.PyDict_SetItem(m, D, wx, bY)
	a = m.M
	if !(ed <= wy) {
		s = 362
		t = D
		u = bY
		v = ed
		w = 0
		goto f
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < kZ {
		goto bj
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = k0
	if k0 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
bj:
	wz = m.G1
	wA = *(*int32)(unsafe.Add(a, uint32(wz)+uint32(_consts[150])))
	aG = Fn8155(m, wA)
	a = m.M
	if aG == 0 {
		g = b
		h = 363
		i = D
		goto b
	}
	wB = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[243])))
	wC = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	k2 = *(*int32)(unsafe.Add(a, uint32(wC)+72))
	if k2 == 0 {
		goto dv
	}
	wD = m.T0[k2].(func(*base.Module, int32, int32) int32)(m, aG, k1)
	a = m.M
	bb = wD
dw:
	if bb != 0 {
		goto dx
	}
	s = 363
	t = D
	u = aG
	v = ed
	w = 0
	goto f
dv:
	wE = m.Env.PyObject_GetAttr(m, aG, k1)
	a = m.M
	bb = wE
	goto dw
dx:
	k3 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < k3 {
		goto bk
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = k4
	if k4 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bk:
	wF = m.G1
	wG = *(*int32)(unsafe.Add(a, uint32(wF)+uint32(_consts[244])))
	wH = m.Env.PyDict_SetItem(m, D, wG, bb)
	a = m.M
	if !(0 <= wH) {
		z = 362
		A = D
		B = bb
		goto g
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < k5 {
		goto bl
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = k6
	if k6 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bl:
	k7 = m.G1
	wI = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[106])))
	wJ = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[245])))
	wK = m.Env.PyDict_SetItem(m, wI, wJ, D)
	a = m.M
	if !(0 <= wK) {
		g = b
		h = 361
		i = D
		goto b
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < k8 {
		goto bm
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = k9
	if k9 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bm:
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		c = b
		d = G
		e = 366
		goto a
	}
	wL = m.G1
	wM = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[143])))
	aH = Fn8155(m, wM)
	a = m.M
	if aH == 0 {
		g = b
		h = 366
		i = x
		goto b
	}
	wN = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(wN)+uint32(_consts[246])))
	wO = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	lb = *(*int32)(unsafe.Add(a, uint32(wO)+72))
	if lb == 0 {
		goto dy
	}
	wP = m.T0[lb].(func(*base.Module, int32, int32) int32)(m, aH, la)
	a = m.M
	bc = wP
dz:
	if bc != 0 {
		goto dA
	}
	z = 366
	A = x
	B = aH
	goto g
dy:
	wQ = m.Env.PyObject_GetAttr(m, aH, la)
	a = m.M
	bc = wQ
	goto dz
dA:
	lc = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < lc {
		goto bn
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ld
	if ld != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bn:
	ee = 0
	wR = m.G1
	wS = *(*int32)(unsafe.Add(a, uint32(wR)+uint32(_consts[247])))
	wT = m.Env.PyDict_SetItem(m, x, wS, bc)
	a = m.M
	if wT < ee {
		c8 = bc
		c9 = ee
		goto l
	}
	le = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < le {
		goto bo
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = lf
	if lf != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bo:
	wU = m.G1
	wV = *(*int32)(unsafe.Add(a, uint32(wU)+uint32(_consts[143])))
	aI = Fn8155(m, wV)
	a = m.M
	if aI == 0 {
		g = b
		h = 366
		i = x
		goto b
	}
	wW = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(wW)+uint32(_consts[248])))
	wX = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	lh = *(*int32)(unsafe.Add(a, uint32(wX)+72))
	if lh == 0 {
		goto dB
	}
	wY = m.T0[lh].(func(*base.Module, int32, int32) int32)(m, aI, lg)
	a = m.M
	bd = wY
dC:
	if bd == 0 {
		c8 = aI
		c9 = ee
		goto l
	}
	li = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < li {
		goto bp
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = lj
	if lj != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bp:
	w0 = m.G1
	w1 = *(*int32)(unsafe.Add(a, uint32(w0)+uint32(_consts[249])))
	w2 = m.Env.PyDict_SetItem(m, x, w1, bd)
	a = m.M
	if 0 <= w2 {
		goto dD
	}
	z = 366
	A = x
	B = bd
	goto g
dB:
	wZ = m.Env.PyObject_GetAttr(m, aI, lg)
	a = m.M
	bd = wZ
	goto dC
dD:
	lk = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < lk {
		goto bq
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ll
	if ll != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bq:
	w3 = m.G1
	w4 = *(*int32)(unsafe.Add(a, uint32(w3)+uint32(_consts[143])))
	aJ = Fn8155(m, w4)
	a = m.M
	if aJ == 0 {
		g = b
		h = 366
		i = x
		goto b
	}
	w5 = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(w5)+uint32(_consts[250])))
	w6 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	ln = *(*int32)(unsafe.Add(a, uint32(w6)+72))
	if ln == 0 {
		goto dE
	}
	w7 = m.T0[ln].(func(*base.Module, int32, int32) int32)(m, aJ, lm)
	a = m.M
	be = w7
dF:
	if be != 0 {
		goto dG
	}
	z = 366
	A = x
	B = aJ
	goto g
dE:
	w8 = m.Env.PyObject_GetAttr(m, aJ, lm)
	a = m.M
	be = w8
	goto dF
dG:
	lo = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < lo {
		goto br
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = lp
	if lp != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
br:
	ef = 0
	w9 = m.G1
	xa = *(*int32)(unsafe.Add(a, uint32(w9)+uint32(_consts[251])))
	xb = m.Env.PyDict_SetItem(m, x, xa, be)
	a = m.M
	if xb < ef {
		c8 = be
		c9 = ef
		goto l
	}
	lq = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < lq {
		goto bs
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = lr
	if lr != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bs:
	xc = m.G1
	xd = *(*int32)(unsafe.Add(a, uint32(xc)+uint32(_consts[143])))
	aK = Fn8155(m, xd)
	a = m.M
	if aK == 0 {
		g = b
		h = 367
		i = x
		goto b
	}
	xe = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[252])))
	xf = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	lt = *(*int32)(unsafe.Add(a, uint32(xf)+72))
	if lt == 0 {
		goto dH
	}
	xg = m.T0[lt].(func(*base.Module, int32, int32) int32)(m, aK, ls)
	a = m.M
	bf = xg
dI:
	if bf == 0 {
		m0 = aK
		m1 = ef
		goto O
	}
	lu = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < lu {
		goto bt
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = lv
	if lv != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bt:
	xi = m.G1
	xj = *(*int32)(unsafe.Add(a, uint32(xi)+uint32(_consts[253])))
	xk = m.Env.PyDict_SetItem(m, x, xj, bf)
	a = m.M
	if 0 <= xk {
		goto dJ
	}
	z = 366
	A = x
	B = bf
	goto g
dH:
	xh = m.Env.PyObject_GetAttr(m, aK, ls)
	a = m.M
	bf = xh
	goto dI
dJ:
	lw = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < lw {
		goto bu
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = lx
	if lx != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bu:
	xl = m.G1
	xm = *(*int32)(unsafe.Add(a, uint32(xl)+uint32(_consts[143])))
	aL = Fn8155(m, xm)
	a = m.M
	if aL == 0 {
		g = b
		h = 367
		i = x
		goto b
	}
	xn = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(xn)+uint32(_consts[254])))
	xo = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	lz = *(*int32)(unsafe.Add(a, uint32(xo)+72))
	if lz == 0 {
		goto dK
	}
	xp = m.T0[lz].(func(*base.Module, int32, int32) int32)(m, aL, ly)
	a = m.M
	bg = xp
dL:
	if bg != 0 {
		goto dM
	}
	z = 367
	A = x
	B = aL
	goto g
dK:
	xq = m.Env.PyObject_GetAttr(m, aL, ly)
	a = m.M
	bg = xq
	goto dL
dM:
	lA = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < lA {
		goto bv
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = lB
	if lB != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bv:
	eg = 0
	xr = m.G1
	xs = *(*int32)(unsafe.Add(a, uint32(xr)+uint32(_consts[255])))
	xt = m.Env.PyDict_SetItem(m, x, xs, bg)
	a = m.M
	if xt < eg {
		c8 = bg
		c9 = eg
		goto l
	}
	lC = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < lC {
		goto bw
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = lD
	if lD != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bw:
	xu = m.G1
	xv = *(*int32)(unsafe.Add(a, uint32(xu)+uint32(_consts[143])))
	aM = Fn8155(m, xv)
	a = m.M
	if aM == 0 {
		g = b
		h = 367
		i = x
		goto b
	}
	xw = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(xw)+uint32(_consts[256])))
	xx = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	lF = *(*int32)(unsafe.Add(a, uint32(xx)+72))
	if lF == 0 {
		goto dN
	}
	xy = m.T0[lF].(func(*base.Module, int32, int32) int32)(m, aM, lE)
	a = m.M
	bh = xy
dO:
	if bh == 0 {
		m0 = aM
		m1 = eg
		goto O
	}
	lG = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < lG {
		goto bx
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = lH
	if lH != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bx:
	xA = m.G1
	xB = *(*int32)(unsafe.Add(a, uint32(xA)+uint32(_consts[257])))
	xC = m.Env.PyDict_SetItem(m, x, xB, bh)
	a = m.M
	if 0 <= xC {
		goto dP
	}
	z = 366
	A = x
	B = bh
	goto g
dN:
	xz = m.Env.PyObject_GetAttr(m, aM, lE)
	a = m.M
	bh = xz
	goto dO
dP:
	lI = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < lI {
		goto by
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = lJ
	if lJ != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
by:
	lK = m.G1
	xD = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[106])))
	xE = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[258])))
	xF = m.Env.PyDict_SetItem(m, xD, xE, x)
	a = m.M
	if !(0 <= xF) {
		g = b
		h = 365
		i = x
		goto b
	}
	lL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < lL {
		goto bz
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = lM
	if lM != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bz:
	lN = 0
	eh = m.G1
	xG = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[109])))
	lO = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[259])))
	xH = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[159])))
	f = Fn8158(m, lN, xG, lO, lO, xH, lN)
	a = m.M
	if f == 0 {
		c = b
		d = G
		e = 371
		goto a
	}
	ct = m.G1
	lP = 0
	xI = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[260])))
	xJ = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[159])))
	xK = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[106])))
	xL = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[261])))
	aN = Fn8157(m, ct+838912, lP, xI, lP, xJ, xK, xL)
	a = m.M
	if aN == 0 {
		g = b
		h = 372
		i = f
		goto b
	}
	xM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	xN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	xO = m.G9
	xP = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(xP)+uint32(_consts[165])))
	if xN != xO {
		goto dQ
	}
	xQ = m.Env.PyDict_SetItem(m, f, lQ, aN)
	a = m.M
	lR = xQ
dR:
	if 0 <= lR {
		goto dS
	}
	z = 372
	A = f
	B = aN
	goto g
dQ:
	xR = m.Env.PyObject_SetItem(m, f, lQ, aN)
	a = m.M
	lR = xR
	goto dR
dS:
	lS = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < lS {
		goto bA
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = lT
	if lT != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bA:
	cu = m.G1
	lU = 0
	xS = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[262])))
	xT = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[159])))
	xU = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[106])))
	xV = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[263])))
	aO = Fn8157(m, cu+838928, lU, xS, lU, xT, xU, xV)
	a = m.M
	if aO == 0 {
		g = b
		h = 377
		i = f
		goto b
	}
	xW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	xX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	xY = m.G9
	xZ = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(xZ)+uint32(_consts[264])))
	if xX != xY {
		goto dT
	}
	x0 = m.Env.PyDict_SetItem(m, f, lV, aO)
	a = m.M
	lW = x0
dU:
	if 0 <= lW {
		goto dV
	}
	z = 377
	A = f
	B = aO
	goto g
dT:
	x1 = m.Env.PyObject_SetItem(m, f, lV, aO)
	a = m.M
	lW = x1
	goto dU
dV:
	lX = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < lX {
		goto bB
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = lY
	if lY != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bB:
	cv = m.G1
	lZ = 0
	x2 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[265])))
	x3 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[159])))
	x4 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[106])))
	x5 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[266])))
	aP = Fn8157(m, cv+838944, lZ, x2, lZ, x3, x4, x5)
	a = m.M
	if aP == 0 {
		g = b
		h = 383
		i = f
		goto b
	}
	x6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	x7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	x8 = m.G9
	x9 = m.G1
	l1 = *(*int32)(unsafe.Add(a, uint32(x9)+uint32(_consts[267])))
	if x7 != x8 {
		goto dW
	}
	ya = m.Env.PyDict_SetItem(m, f, l1, aP)
	a = m.M
	l2 = ya
dX:
	if 0 <= l2 {
		goto dY
	}
	z = 383
	A = f
	B = aP
	goto g
dW:
	yb = m.Env.PyObject_SetItem(m, f, l1, aP)
	a = m.M
	l2 = yb
	goto dX
dY:
	l3 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < l3 {
		goto bC
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = l4
	if l4 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bC:
	cw = m.G1
	l5 = 0
	yc = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[268])))
	yd = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[159])))
	ye = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[106])))
	yf = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[269])))
	aQ = Fn8157(m, cw+838960, l5, yc, l5, yd, ye, yf)
	a = m.M
	if aQ == 0 {
		g = b
		h = 397
		i = f
		goto b
	}
	yg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	yh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	yi = m.G9
	yj = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(yj)+uint32(_consts[270])))
	if yh != yi {
		goto dZ
	}
	yk = m.Env.PyDict_SetItem(m, f, l6, aQ)
	a = m.M
	l7 = yk
d0:
	if 0 <= l7 {
		goto d1
	}
	z = 397
	A = f
	B = aQ
	goto g
dZ:
	yl = m.Env.PyObject_SetItem(m, f, l6, aQ)
	a = m.M
	l7 = yl
	goto d0
d1:
	l8 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < l8 {
		goto bD
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = l9
	if l9 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bD:
	cx = m.G1
	ma = 0
	ym = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[271])))
	yn = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[159])))
	yo = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[106])))
	yp = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[272])))
	aR = Fn8157(m, cx+838976, ma, ym, ma, yn, yo, yp)
	a = m.M
	if aR == 0 {
		g = b
		h = 404
		i = f
		goto b
	}
	yq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	yr = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ys = m.G9
	yt = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(yt)+uint32(_consts[273])))
	if yr != ys {
		goto d2
	}
	yu = m.Env.PyDict_SetItem(m, f, mb, aR)
	a = m.M
	mc = yu
d3:
	if 0 <= mc {
		goto d4
	}
	z = 404
	A = f
	B = aR
	goto g
d2:
	yv = m.Env.PyObject_SetItem(m, f, mb, aR)
	a = m.M
	mc = yv
	goto d3
d4:
	md = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < md {
		goto bE
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = me
	if me != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bE:
	cy = m.G1
	mf = 0
	yw = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[274])))
	yx = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[159])))
	yy = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[106])))
	yz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[275])))
	aS = Fn8157(m, cy+838992, mf, yw, mf, yx, yy, yz)
	a = m.M
	if aS == 0 {
		g = b
		h = 418
		i = f
		goto b
	}
	yA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aS)
	a = m.M
	yB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	yC = m.G9
	yD = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(yD)+uint32(_consts[276])))
	if yB != yC {
		goto d5
	}
	yE = m.Env.PyDict_SetItem(m, f, mg, aS)
	a = m.M
	mh = yE
d6:
	if 0 <= mh {
		goto d7
	}
	z = 418
	A = f
	B = aS
	goto g
d5:
	yF = m.Env.PyObject_SetItem(m, f, mg, aS)
	a = m.M
	mh = yF
	goto d6
d7:
	mi = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < mi {
		goto bF
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = mj
	if mj != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bF:
	cz = m.G1
	mk = 0
	yG = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[277])))
	yH = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[159])))
	yI = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[106])))
	yJ = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[278])))
	aT = Fn8157(m, cz+839008, mk, yG, mk, yH, yI, yJ)
	a = m.M
	if aT == 0 {
		g = b
		h = 435
		i = f
		goto b
	}
	yK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	yL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	yM = m.G9
	yN = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(yN)+uint32(_consts[279])))
	if yL != yM {
		goto d8
	}
	yO = m.Env.PyDict_SetItem(m, f, ml, aT)
	a = m.M
	mm = yO
d9:
	if 0 <= mm {
		goto ea
	}
	z = 435
	A = f
	B = aT
	goto g
d8:
	yP = m.Env.PyObject_SetItem(m, f, ml, aT)
	a = m.M
	mm = yP
	goto d9
ea:
	mn = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < mn {
		goto bG
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = mo
	if mo != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bG:
	cA = m.G1
	mp = 0
	yQ = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[280])))
	yR = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[159])))
	yS = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[106])))
	yT = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[281])))
	aU = Fn8157(m, cA+839024, mp, yQ, mp, yR, yS, yT)
	a = m.M
	if aU == 0 {
		g = b
		h = 467
		i = f
		goto b
	}
	yU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aU)
	a = m.M
	yV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	yW = m.G9
	yX = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(yX)+uint32(_consts[282])))
	if yV != yW {
		goto eb
	}
	yY = m.Env.PyDict_SetItem(m, f, mq, aU)
	a = m.M
	mr = yY
ec:
	if 0 <= mr {
		goto ed
	}
	z = 467
	A = f
	B = aU
	goto g
eb:
	yZ = m.Env.PyObject_SetItem(m, f, mq, aU)
	a = m.M
	mr = yZ
	goto ec
ed:
	ms = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ms {
		goto bH
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = mt
	if mt != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bH:
	mu = m.G1
	y0 = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[109])))
	y1 = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[259])))
	y2 = m.G8
	bi = Fn8159(m, y2, y1, y0, f)
	a = m.M
	if bi == 0 {
		g = b
		h = 371
		i = f
		goto b
	}
	y3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bi)
	a = m.M
	mv = m.G1
	y4 = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[106])))
	y5 = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[259])))
	y6 = m.Env.PyDict_SetItem(m, y4, y5, bi)
	a = m.M
	if !(0 <= y6) {
		z = 371
		A = f
		B = bi
		goto g
	}
	mw = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < mw {
		goto bI
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = mx
	if mx != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bI:
	my = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < my {
		goto bJ
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = mz
	if mz != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bJ:
	mA = m.G1
	y7 = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[106])))
	y8 = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[283])))
	y9 = m.G5
	za = m.Env.PyDict_SetItem(m, y7, y8, y9)
	a = m.M
	if !(0 <= za) {
		c = b
		d = G
		e = 493
		goto a
	}
	cB = m.G1
	mB = 0
	zb = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[282])))
	zc = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[159])))
	zd = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[106])))
	ze = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[284])))
	bj = Fn8157(m, cB+839040, mB, zb, mB, zc, zd, ze)
	a = m.M
	if bj == 0 {
		c = b
		d = G
		e = 496
		goto a
	}
	zf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bj)
	a = m.M
	mC = m.G1
	zg = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[106])))
	zh = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[282])))
	zi = m.Env.PyDict_SetItem(m, zg, zh, bj)
	a = m.M
	if !(0 <= zi) {
		g = b
		h = 496
		i = bj
		goto b
	}
	mD = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < mD {
		goto bK
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = mE
	if mE != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bK:
	cC = m.G1
	mF = 0
	zj = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[285])))
	zk = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[159])))
	zl = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[106])))
	zm = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[286])))
	bk = Fn8157(m, cC+839056, mF, zj, mF, zk, zl, zm)
	a = m.M
	if bk == 0 {
		c = b
		d = G
		e = 507
		goto a
	}
	zn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bk)
	a = m.M
	mG = m.G1
	zo = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[106])))
	zp = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[285])))
	zq = m.Env.PyDict_SetItem(m, zo, zp, bk)
	a = m.M
	if !(0 <= zq) {
		g = b
		h = 507
		i = bk
		goto b
	}
	mH = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < mH {
		goto bL
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = mI
	if mI != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bL:
	mJ = 520
	zr = m.G1
	zs = *(*int32)(unsafe.Add(a, uint32(zr)+uint32(_consts[186])))
	cD = Fn8155(m, zs)
	a = m.M
	if cD == 0 {
		c = b
		d = G
		e = mJ
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	c7 = Fn8156(m, cD, b+52, -2147483648, 0)
	a = m.M
	mK = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < mK {
		goto bM
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = mL
	if mL != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
bM:
	if c7 == 0 {
		c = b
		d = G
		e = mJ
		goto a
	}
	mM = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < mM {
		goto bN
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = mN
	if mN != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
bN:
	bZ = m.Env.PyDict_New(m)
	a = m.M
	if bZ == 0 {
		goto c
	}
	mO = m.G1
	zt = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[106])))
	zu = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[287])))
	zv = m.Env.PyDict_SetItem(m, zt, zu, bZ)
	a = m.M
	if !(0 <= zv) {
		g = b
		h = 1
		i = bZ
		goto b
	}
	mP = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < mP {
		aj = b
		goto k
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = mQ
	if mQ != 0 {
		aj = b
		goto k
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	aj = b
	goto k
bS:
	zD = m.Env.PyErr_Occurred(m)
	a = m.M
	if zD != 0 {
		aj = c
		goto k
	}
	zE = m.G1
	zF = m.G3
	zG = *(*int32)(unsafe.Add(a, uint32(zF)))
	m.Env.PyErr_SetString(m, zG, zE+8250)
	a = m.M
	aj = c
	goto k
bU:
	np = 0
	goto bV
}
