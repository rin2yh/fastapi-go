//go:build !arm64 && !amd64

package p43

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p42"
	"unsafe"
)

func Fn7349(m *base.Module, l0 int32) int32 {
	a := m.M
	var kl, e, km, dZ, kn, ko, kp, d0, d1, b4, c0, d2, d3, d4, d5, d6 int32
	var d7, c1, kq, kr, ks, kt, c2, d8, c3, d9, ku, ea, c4, kv, eb, kw int32
	var ec, ed, ee, ef, eg, eh, ei, c5, s, bb, ej, ek, c6, kx, ky, aM int32
	var b5, ay, kz, kA, el, em, kB, en, eo, c7, bc, kC, kD, c8, b6, c9 int32
	var da, b7, b8, db, dc, b9, dd, kE, kF, ep, eq, ca, kG, cb, er, es int32
	var kH, et, eu, de, cc, ev, kI, ew, ex, df, dg, ey, ez, eA, eB, eC int32
	var dh, az, aA, kJ, kK, kL, eD, kM, eE, kN, eF, kO, eG, kP, eH, kQ int32
	var eI, kR, eJ, kS, kT, eK, bd, eL, eM, eN, eO, kU, kV, di, kW, kX int32
	var kY, eP, eQ, eR, eS, eT, eU, eV, kZ, k0, k1, dj, k2, eW, k3, k4 int32
	var k5, dk, k6, k7, k8, k9, dl, la, lb, eX, lc, ld, le, lf, lg, lh int32
	var li, lj, lk, ll, lm, ln, lo, aN, lp, cd, lq, lr, aO, eY, ls, lt int32
	var lu, eZ, e0, e1, lv, lw, aB, e2, lx, e3, aP, e4, ly, lz, lA, e5 int32
	var e6, e7, e8, dm, lB, lC, aQ, e9, lD, lE, lF, fa, fb, ce, lG, lH int32
	var aR, fc, lI, lJ, lK, fd, fe, dn, lL, lM, lN, O, ff, fg, cf, fh int32
	var aS, fi, lO, lP, lQ, fj, fk, aT, fl, lR, lS, lT, fm, fn, fo, fp int32
	var be, lU, lV, lW, lX, i, bf, fq, fr, fs, ft, P, fu, aU, fv, lY int32
	var lZ, l1, fw, fx, aV, fy, l2, l3, l4, fz, fA, aW, fB, l5, l6, l7 int32
	var fC, fD, aX, fE, l8, l9, ma, fF, fG, aY, fH, mb, mc, md, fI, fJ int32
	var fK, fL, do, me, mf, mg, mh, mi, mj, ah, mk, fM, ml, fN, mm, mn int32
	var J, bg, fO, fP, fQ, fR, mo, mp, aZ, fS, dp, fT, fU, fV, fW, fX int32
	var mq, mr, ms, fY, fZ, R, f0, f1, f2, mt, mu, mv, f3, bh, mw, mx int32
	var my, mz, ai, mA, bi, f4, f5, mB, mC, mD, f6, f7, f8, dq, mE, f9 int32
	var mF, f, h, ga, aj, gb, mG, mH, mI, gc, gd, mJ, mK, mL, ge, gf int32
	var mM, mN, mO, gg, gh, mP, mQ, mR, gi, gj, mS, mT, mU, gk, gl, mV int32
	var mW, mX, dr, bj, mY, mZ, m0, m1, t, m2, cg, m3, m4, gm, m5, m6 int32
	var gn, m7, m8, bk, m9, na, nb, gp, nc, nd, gq, gr, gs, gt, n, gu int32
	var bl, gv, ne, nf, ng, gw, gx, nh, ni, nj, gy, gz, nk, nl, nm, ds int32
	var gA, nn, no, np, bm, nq, nr, ns, nt, S, nu, bn, nv, nw, nx, gB int32
	var ny, nz, gC, gD, gE, gF, gG, nA, nB, nC, aC, nD, gH, gI, nE, nF int32
	var nG, gJ, gK, gL, gM, gN, dt, nH, gO, nI, b, T, gP, gQ, gR, nJ int32
	var nK, nL, nM, nN, nO, gS, nP, nQ, gT, gU, gV, gW, j, gX, a0, gY int32
	var nR, nS, nT, gZ, g0, nU, nV, nW, g1, g2, nX, nY, nZ, g3, g4, n0 int32
	var n1, n2, du, bo, n3, n4, n5, n6, u, n7, ch, n8, n9, g5, oa, ob int32
	var g6, oc, od, bp, oe, of, og, g7, oh, oi, g8, g9, ha, hb, o, hc int32
	var bq, hd, oj, ok, ol, he, hf, om, on, oo, hg, hh, op, oq, or, dv int32
	var hi, os, ot, ou, br, ov, ow, ox, oy, U, oz, bs, oA, oB, oC, hj int32
	var oD, oE, hk, hl, hm, hn, K, ho, dw, hp, oF, oG, oH, dx, hq, oI int32
	var oJ, oK, bt, oL, oM, oN, oO, V, oP, bu, oQ, oR, oS, hr, oT, oU int32
	var hs, ht, hu, hv, B, hw, ci, hx, oV, oW, oX, hy, hz, oY, oZ, o0 int32
	var dy, hA, o1, o2, o3, bv, o4, o5, o6, o7, W, o8, bw, o9, pa, pb int32
	var hB, pc, pd, hC, hD, hE, hF, hG, pe, pf, pg, aD, ph, hH, hI, pi int32
	var pj, pk, hJ, hK, hL, hM, pl, pm, a1, k, hN, hO, hP, cj, l, ck int32
	var hQ, hR, hS, C, cl, cm, cn, co, hT, hU, pn, g, hV, po, pp, hW int32
	var hX, hY, D, pq, pr, hZ, h0, h1, ps, pt, h2, dz, cp, v, h3, h4 int32
	var pu, pv, pw, h5, h6, px, py, pz, h7, h8, pA, pB, pC, h9, ia, pD int32
	var pE, pF, ib, ic, pG, pH, pI, id, ie, pJ, pK, pL, dA, bx, pM, pN int32
	var pO, pP, w, pQ, pR, dB, pS, pT, ig, pU, pV, ih, ii, pW, pX, by int32
	var pY, pZ, p0, ij, p1, p2, ik, il, im, in, bz, X, io, ip, p3, p4 int32
	var p5, dC, bA, p6, p7, p8, p9, aE, qa, bB, iq, qb, qc, aF, ir, is int32
	var it, iu, iv, qd, qe, qf, iw, qg, qh, ix, iy, iz, iA, a2, E, iB int32
	var iC, qi, qj, qk, iD, iE, ql, qm, qn, dD, iF, qo, qp, qq, bC, qr int32
	var qs, qt, qu, Y, qv, bD, qw, qx, qy, iG, qz, qA, iH, iI, iJ, iK int32
	var dE, Q, iL, iM, qB, qC, qD, iN, iO, qE, qF, qG, iP, iQ, qH, qI int32
	var qJ, dF, bE, qK, qL, qM, qN, Z, qO, bF, qP, qQ, qR, iR, qS, qT int32
	var iS, iT, iU, iV, qU, qV, ak, qW, iW, iX, iY, iZ, qX, qY, qZ, i0 int32
	var i1, i2, i3, i4, i5, i6, i7, L, i8, dG, i9, q0, q1, q2, dH, ja int32
	var q3, q4, q5, bG, q6, q7, q8, q9, al, ra, bH, jb, jc, rb, rc, rd int32
	var jd, je, N, jf, dI, jg, re, rf, rg, jh, ji, rh, ri, rj, dJ, bI int32
	var rk, rl, rm, rn, am, ro, bJ, jj, jk, rp, rq, rr, jl, jm, a3, jn int32
	var jo, rs, rt, ru, jp, jq, p, q, r, dK, bK, bL, bM, jr, cq, aa int32
	var ab, ac, js, dL, aG, jt, cr, cs, ct, cu, cv, cw, ju, ad, ae, af int32
	var x, y, z, A, a4, a5, a6, a7, a8, jv, jw, jx, jy, jz, jA, jB int32
	var jC, jD, jE, jF, jG, cx, cy, cz, cA, cB, cC, dM, F, G, H, I int32
	var jH, jI, jJ, jK, jL, jM, a9, ba, bN, bO, bP, bQ, jN, jO, jP, jQ int32
	var jR, cD, an, ao, ap, jS, jT, jU, jV, dN, dO, dP, dQ, dR, dS, dT int32
	var dU, jW, ag, aq, ar, as, at, au, av, aw, ax, jX, jY, cE, cF, cG int32
	var cH, cI, cJ, cK, cL, jZ, j0, bR, bS, bT, bU, bV, bW, bX, cM, cN int32
	var cO, cP, cQ, cR, cS, j1, j2, bY, bZ, b0, b1, b2, b3, cT, cU, cV int32
	var cW, cX, cY, j3, j4, aH, aI, aJ, aK, aL, j5, j6, j7, j8, j9, ka int32
	var kb, kc, kd, rv, rw, rx, dV, dW, ke, kf, c, d, ry, kg, rz, rA int32
	var dX, kh, cZ, rB, ki, kj, rC, rD, rE, rF, rG, rH, kk, dY int32
	var rI int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ku, mA, m2, nu, nD, n7, oz, oP, o8, ph, pQ, pR, qa, qv, qO, qW
	_, _ = ra, ro
	kl = m.G0
	e = kl - 256
	m.G0 = e
	km = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[0])))
	if dZ == 0 {
		goto aU
	}
	if dZ != l0 {
		goto aV
	}
	dY = 0
P:
	m.G0 = e + 256
	return dY
aU:
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < d0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d0 + 1
aW:
	d1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[0]))) = l0
	b4 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[1]))) = b4
	c0 = 0
	if b4 != 0 {
		goto aX
	}
	c = c0
	d = 1
a:
	ry = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[0])))
	if kg == 0 {
		goto aY
	}
	rz = m.G1
	rA = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[1])))
	if c^1|base.B2i32(rA == 0) != 0 {
		cZ = kg
		goto aZ
	}
	dX = m.G1
	Fn7376(m, dX+35116, d, dX+1905)
	a = m.M
	kh = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[0])))
	if kh == 0 {
		goto h
	}
	cZ = kh
aZ:
	rB = m.G1
	*(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[0]))) = 0
	ki = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < ki {
		goto h
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = kj
	if kj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
h:
	rG = m.G1
	rH = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[0])))
	if rH != 0 {
		goto a0
	}
	kk = -1
a1:
	dY = kk
	goto P
aV:
	kn = m.G1
	ko = m.G6
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	m.Env.PyErr_SetString(m, kp, kn+101321)
	a = m.M
	dY = -1
	goto P
aX:
	d2 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < d2 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = d2 + 1
a2:
	d3 = m.G1
	d4 = m.Env.PyImport_AddModuleRef(m, d3+15978)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[2]))) = d4
	if d4 == 0 {
		c = c0
		d = 1
		goto a
	}
	d5 = m.G1
	d6 = m.Env.PyImport_AddModuleRef(m, d5+57963)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[3]))) = d6
	if d6 == 0 {
		c = c0
		d = 1
		goto a
	}
	d7 = 0
	c1 = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[0])))
	kr = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[2])))
	ks = m.Env.PyObject_SetAttrString(m, kq, c1+84169, kr)
	a = m.M
	if !(d7 <= ks) {
		c = d7
		d = 1
		goto a
	}
	kt = m.G7
	c2 = *(*int32)(unsafe.Add(a, uint32(kt)))
	if c2&-65536 == 51314688 {
		goto a3
	}
	d8 = 16
	*(*int32)(unsafe.Add(a, uint32(e+32))) = int32(uint32(c2) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+36))) = int32(uint32(c2)>>(uint(d8)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 64424509443
	c3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = c3 + 35121
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = c3 + 46433
	d9 = e + 48
	ku = m.Env.PyOS_snprintf(m, d9, int32(200), c3+68343, e+d8)
	a = m.M
	ea = 1
	c4 = 0
	kv = m.Env.PyErr_WarnEx(m, c4, d9, ea)
	a = m.M
	if kv < c4 {
		c = c4
		d = ea
		goto a
	}
a3:
	eb = 0
	kw = m.G1
	ec = m.Env.PyTuple_New(m, eb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[4]))) = ec
	if ec == 0 {
		c = eb
		d = 1
		goto a
	}
	ed = 0
	ee = m.G1
	ef = m.Env.PyBytes_FromStringAndSize(m, ee+104833, ed)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[5]))) = ef
	if ef == 0 {
		c = ed
		d = 1
		goto a
	}
	eg = 0
	eh = m.G1
	ei = m.Env.PyUnicode_FromStringAndSize(m, eh+104833, eg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[6]))) = ei
	if ei == 0 {
		c = eg
		d = 1
		goto a
	}
	c5 = 0
	s = m.Env.PyBytes_FromStringAndSize(m, c5, int32(2453))
	a = m.M
	if s == c5 {
		c = c5
		d = 1
		goto a
	}
	bb = s + 16
	ej = 0
	ek = ej
	c6 = ej
a4:
	kx = m.G1
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(kx+456624+c6))))
	aM = ek
	b5 = ky | 65280
	ay = c6 + 1
a5:
	if b5&1 == 0 {
		goto a6
	}
	kz = m.G1
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(kz+456624+ay))))
	*(*uint8)(unsafe.Add(a, uint32(bb+aM))) = uint8(kA)
	el = 1
	b7 = aM + el
	b8 = ay + el
a7:
	if 2453 <= uint32(b7) {
		goto a8
	}
	if b5&512 == 0 {
		ek = b7
		c6 = b8
		goto a4
	}
	aM = b7
	b5 = int32(uint32(b5) >> 1)
	ay = b8
	goto a5
a8:
	if b8 != 1628 {
		goto a9
	}
	db = 0
	dc = db
	b9 = db
	dd = db
ba:
	kE = m.G1
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(kE+455888+b9))))
	ep = kF & 63
	eq = 0
	ca = m.Env.PyUnicode_DecodeUTF8(m, bb+dc, ep, eq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ca
	if ca == eq {
		cb = ca
		goto Q
	}
	if uint32(dd) < 40 {
		cb = ca
		goto Q
	}
	m.Env.PyUnicode_InternInPlace(m, e+48)
	a = m.M
	kG = *(*int32)(unsafe.Add(a, uint32(e)+48))
	cb = kG
Q:
	if cb != 0 {
		goto bb
	}
	er = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < er {
		goto R
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = es
	if es != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
R:
	c = 0
	d = 1
	goto a
a6:
	em = ay + 2
	kB = m.G1
	en = kB + 456624 + ay
	eo = int32(*(*int8)(unsafe.Add(a, uint32(en))))
	c7 = eo & 255
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(en+1))))
	if eo <= -1 {
		goto bc
	}
	c8 = em
	b6 = bc
	c9 = c7
S:
	da = b6 + 3
	if da == 0 {
		goto bd
	}
	base.MemoryCopy(m, bb+aM, bb+(aM-(c9+b6))+-3, da)
bd:
	b7 = da + aM
	b8 = c8
	goto a7
bc:
	if !(base.I32_extend8_s(bc) < 0) {
		c8 = em
		b6 = bc & 31
		c9 = bc<<2&384 + c7
		goto S
	}
	kC = m.G1
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(kC+456624+ay+2))))
	c8 = ay + 3
	b6 = kD
	c9 = bc<<7&16256 + c7
	goto S
a9:
	rv = m.G1
	rw = m.G6
	rx = *(*int32)(unsafe.Add(a, uint32(rw)))
	m.Env.PyErr_SetString(m, rx, rv+67512)
	a = m.M
	dV = 0
	dW = 1
	ke = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ke {
		c = dV
		d = dW
		goto a
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = kf
	if kf != 0 {
		c = dV
		d = dW
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	c = dV
	d = dW
	goto a
be:
	de = et
	cc = -52
bf:
	ev = m.G1
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(ev+456560+cc+52))))
	ew = kI & 127
	ex = m.Env.PyBytes_FromStringAndSize(m, bb+de, ew)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ev+936804+cc+1000))) = ex
	if ex != 0 {
		goto bg
	}
	df = 0
	dg = 1
	ey = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ey {
		c = df
		d = dg
		goto a
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ez
	if ez != 0 {
		c = df
		d = dg
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	c = df
	d = dg
	goto a
bb:
	kH = m.G1
	*(*int32)(unsafe.Add(a, uint32(kH+936804+b9+280))) = cb
	et = dc + ep
	eu = dd + 1
	if eu != 167 {
		dc = et
		b9 = b9 + 4
		dd = eu
		goto ba
	}
	goto be
bh:
	eB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eB {
		goto T
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eC
	if eC != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
T:
	dh = 280
bi:
	az = 0
	aA = 1
	kJ = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(kJ+936804+dh)))
	kL = m.Env.PyObject_Hash(m, kK)
	a = m.M
	if kL == -1 {
		c = az
		d = aA
		goto a
	}
	eD = dh + 4
	if eD != 1000 {
		dh = eD
		goto bi
	}
	kM = m.G1
	eE = m.Env.PyLong_FromLong(m, int32(9))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[7]))) = eE
	if eE == 0 {
		c = az
		d = aA
		goto a
	}
	kN = m.G1
	eF = m.Env.PyLong_FromLong(m, int32(16))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[8]))) = eF
	if eF == 0 {
		c = az
		d = aA
		goto a
	}
	kO = m.G1
	eG = m.Env.PyLong_FromLong(m, int32(40))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[9]))) = eG
	if eG == 0 {
		c = az
		d = aA
		goto a
	}
	kP = m.G1
	eH = m.Env.PyLong_FromLong(m, int32(206))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[10]))) = eH
	if eH == 0 {
		c = az
		d = aA
		goto a
	}
	kQ = m.G1
	eI = m.Env.PyLong_FromLong(m, int32(500))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[11]))) = eI
	if eI == 0 {
		c = az
		d = aA
		goto a
	}
	kR = m.G1
	eJ = m.Env.PyLong_FromLong(m, int32(131072))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[12]))) = eJ
	if eJ == 0 {
		c = az
		d = aA
		goto a
	}
	kS = m.Env.PyErr_Occurred(m)
	a = m.M
	if kS != 0 {
		goto b
	}
	kT = m.G8
	*(*int32)(unsafe.Add(a, uint32(e))) = kT
	eK = 1
	bd = m.Env.PyTuple_Pack(m, eK, e)
	a = m.M
	if bd == 0 {
		goto bj
	}
	eL = m.G1
	eM = Fn7350(m, 0, eL+787136, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[13]))) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eN {
		di = eM
		goto bk
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = eO
	if eO != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bl:
	kU = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[13])))
	di = kV
bk:
	if di != 0 {
		eP = di
		goto U
	}
bj:
	kW = m.Env.PyErr_Occurred(m)
	a = m.M
	if kW == 0 {
		goto bm
	}
	c = 1
	d = eK
	goto a
bg:
	eA = cc + 4
	if eA != 0 {
		de = de + ew
		cc = eA
		goto bf
	}
	goto bh
b:
	kd = 1
	c = kd
	d = kd
	goto a
U:
	eQ = m.G1
	eR = 0
	eS = Fn7350(m, eP, eQ+787224, eR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[14]))) = eS
	if eS == eR {
		goto bn
	}
	eT = m.G1
	eU = 0
	eV = Fn7350(m, eU, eT+787244, eU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[15]))) = eV
	if eV != 0 {
		goto bo
	}
bn:
	kZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if kZ != 0 {
		goto b
	}
bo:
	k0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k0 != 0 {
		goto b
	}
	k1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k1 != 0 {
		goto b
	}
	dj = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[13])))
	eW = Fn7350(m, k2, dj+787824, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[16]))) = eW
	if eW != 0 {
		goto bp
	}
	k3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k3 != 0 {
		goto b
	}
bp:
	k4 = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[17])))
	if k5 == 0 {
		goto bq
	}
	dk = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[0])))
	k7 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[18])))
	k8 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[19])))
	k9 = m.Env.PyObject_SetAttr(m, k6, k7, k8)
	a = m.M
	if k9 < 0 {
		goto b
	}
bq:
	dl = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if dl == 0 {
		goto b
	}
	la = m.G1
	lb = m.Env.PyDict_GetItemString(m, dl, la+35121)
	a = m.M
	if lb != 0 {
		goto br
	}
	eX = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[0])))
	ld = m.Env.PyDict_SetItemString(m, dl, eX+35121, lc)
	a = m.M
	if ld < 0 {
		goto b
	}
br:
	le = Fn7351(m)
	a = m.M
	if le < 0 {
		goto b
	}
	lf = Fn7352(m)
	a = m.M
	if lf < 0 {
		goto b
	}
	lg = Fn7353(m)
	a = m.M
	if lg < 0 {
		goto b
	}
	lh = Fn7354(m)
	a = m.M
	if lh < 0 {
		goto b
	}
	li = Fn7355(m)
	a = m.M
	if li < 0 {
		goto b
	}
	lj = Fn7356(m)
	a = m.M
	if lj < 0 {
		goto b
	}
	lk = Fn7357(m)
	a = m.M
	if lk < 0 {
		goto b
	}
	ll = Fn7358(m)
	a = m.M
	if ll < 0 {
		goto b
	}
	lm = Fn7359(m)
	a = m.M
	if lm < 0 {
		goto b
	}
	ln = Fn7360(m)
	a = m.M
	if ln < 0 {
		goto b
	}
	lo = Fn7361(m)
	a = m.M
	if lo < 0 {
		goto b
	}
	aN = 1
	lp = Fn7362(m)
	a = m.M
	if 0 <= lp {
		goto bs
	}
	c = aN
	d = 1
	goto a
bm:
	kX = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[13])))
	eP = kY
	goto U
bs:
	cd = 0
	lq = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[20])))
	aO = Fn7363(m, lr, cd, cd)
	a = m.M
	if aO == 0 {
		c = aN
		d = 3
		goto a
	}
	eY = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[1])))
	lt = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[20])))
	lu = m.Env.PyDict_SetItem(m, ls, lt, aO)
	a = m.M
	if 0 <= lu {
		goto bt
	}
	an = aO
	ao = 3
	ap = cd
i:
	jS = an
	jT = ao
	jU = ap
	jV = 0
bu:
	dN = 0
	dO = jS
	dP = jT
	dQ = dN
	dR = dN
	dS = jU
	dT = jV
	dU = dN
V:
	jW = 0
	ag = dO
	aq = dP
	ar = dQ
	as = jW
	at = dR
	au = dS
	av = dT
	aw = jW
	ax = dU
k:
	jX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < jX {
		goto W
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = jY
	if jY != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
W:
	if as == 0 {
		bR = aq
		bS = ar
		bT = at
		bU = au
		bV = av
		bW = aw
		bX = ax
		goto u
	}
	cE = aq
	cF = ar
	cG = as
	cH = at
	cI = au
	cJ = av
	cK = aw
	cL = ax
bv:
	jZ = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < jZ {
		bR = cE
		bS = cF
		bT = cH
		bU = cI
		bV = cJ
		bW = cK
		bX = cL
		goto u
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = j0
	if j0 != 0 {
		bR = cE
		bS = cF
		bT = cH
		bU = cI
		bV = cJ
		bW = cK
		bX = cL
		goto u
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
	bR = cE
	bS = cF
	bT = cH
	bU = cI
	bV = cJ
	bW = cK
	bX = cL
u:
	if bW == 0 {
		bY = bR
		bZ = bS
		b0 = bT
		b1 = bU
		b2 = bV
		b3 = bX
		goto v
	}
	cM = bR
	cN = bS
	cO = bT
	cP = bU
	cQ = bV
	cR = bW
	cS = bX
bw:
	j1 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < j1 {
		bY = cM
		bZ = cN
		b0 = cO
		b1 = cP
		b2 = cQ
		b3 = cS
		goto v
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = j2
	if j2 != 0 {
		bY = cM
		bZ = cN
		b0 = cO
		b1 = cP
		b2 = cQ
		b3 = cS
		goto v
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
	bY = cM
	bZ = cN
	b0 = cO
	b1 = cP
	b2 = cQ
	b3 = cS
v:
	if b0 == 0 {
		aH = bY
		aI = bZ
		aJ = b1
		aK = b2
		aL = b3
		goto w
	}
	cT = bY
	cU = bZ
	cV = b0
	cW = b1
	cX = b2
	cY = b3
bx:
	j3 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < j3 {
		aH = cT
		aI = cU
		aJ = cW
		aK = cX
		aL = cY
		goto w
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = j4
	if j4 != 0 {
		aH = cT
		aI = cU
		aJ = cW
		aK = cX
		aL = cY
		goto w
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
	aH = cT
	aI = cU
	aJ = cW
	aK = cX
	aL = cY
w:
	if aI == 0 {
		goto x
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < j5 {
		goto x
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = j6
	if j6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
x:
	if aL == 0 {
		goto y
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < j7 {
		goto y
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = j8
	if j8 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
y:
	if aK == 0 {
		goto z
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < j9 {
		goto z
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ka
	if ka != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
z:
	if aJ == 0 {
		c = aN
		d = aH
		goto a
	}
	kb = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < kb {
		c = aN
		d = aH
		goto a
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = kc
	if kc != 0 {
		c = aN
		d = aH
		goto a
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	c = aN
	d = aH
	goto a
bt:
	eZ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eZ {
		goto X
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = e0
	if e0 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
X:
	e1 = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = lv
	lw = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[22])))
	aB = Fn7363(m, lw, e+48, 1)
	a = m.M
	if aB == 0 {
		c = 1
		d = 4
		goto a
	}
	e2 = 4
	lx = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[21])))
	aP = Fn7364(m, aB, e3)
	a = m.M
	if aP == 0 {
		an = aB
		ao = e2
		ap = cd
		goto i
	}
	e4 = 0
	ly = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[1])))
	lA = m.Env.PyDict_SetItem(m, lz, e3, aP)
	a = m.M
	if lA < e4 {
		cl = aB
		cm = e2
		cn = aP
		co = e4
		goto p
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < e5 {
		goto Y
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = e6
	if e6 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
Y:
	e7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < e7 {
		goto Z
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = e8
	if e8 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
Z:
	dm = 0
	lB = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[23])))
	aQ = Fn7363(m, lC, dm, dm)
	a = m.M
	if aQ != 0 {
		goto by
	}
	c = 1
	d = 6
	goto a
aa:
	cD = 0
	ag = jN
	aq = jO
	ar = cD
	as = jP
	at = cD
	au = jQ
	av = jR
	aw = cD
	ax = cD
	goto k
n:
	jN = bN
	jO = bO
	jP = bP
	jQ = bQ
	jR = 0
	goto aa
l:
	an = a9
	ao = ba
	ap = 0
	goto i
ab:
	c = 1
	d = 30
	goto a
ac:
	jM = 0
	dO = jH
	dP = jI
	dQ = jM
	dR = jJ
	dS = jK
	dT = jL
	dU = jM
	goto V
e:
	jH = F
	jI = G
	jJ = H
	jK = I
	jL = 0
	goto ac
q:
	dM = 0
	ag = cx
	aq = cy
	ar = dM
	as = cz
	at = cA
	au = cB
	av = cC
	aw = dM
	ax = dM
	goto k
ad:
	cx = jC
	cy = jD
	cz = jE
	cA = jF
	cB = jG
	cC = 0
	goto q
ae:
	jB = 0
	cE = jv
	cF = jw
	cG = jx
	cH = jy
	cI = jB
	cJ = jB
	cK = jz
	cL = jA
	goto bv
m:
	jv = a4
	jw = a5
	jx = a6
	jy = a7
	jz = a8
	jA = 0
	goto ae
d:
	a4 = x
	a5 = 0
	a6 = y
	a7 = z
	a8 = A
	goto m
f:
	jH = ad
	jI = ae
	jJ = b
	jK = 0
	jL = af
	goto ac
r:
	ju = 0
	ag = ct
	aq = cu
	ar = ju
	as = l
	at = C
	au = cv
	av = cw
	aw = g
	ax = ju
	goto k
s:
	ct = D
	cu = cr
	cv = cs
	cw = 0
	goto r
j:
	jt = 0
	ag = D
	aq = cp
	ar = v
	as = l
	at = C
	au = jt
	av = aG
	aw = g
	ax = jt
	goto k
A:
	cr = dL
	cs = 0
	goto s
g:
	js = 0
	ag = D
	aq = aa
	ar = js
	as = l
	at = C
	au = js
	av = ab
	aw = g
	ax = ac
	goto k
t:
	ct = D
	cu = dE
	cv = Q
	cw = cq
	goto r
o:
	jr = 0
	a4 = bK
	a5 = jr
	a6 = bL
	a7 = jr
	a8 = bM
	goto m
c:
	dK = 0
	cT = p
	cU = q
	cV = r
	cW = dK
	cX = dK
	cY = dK
	goto bx
bz:
	hT = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[24])))
	pn = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[25])))
	g = Fn7367(m, C, l, hU, hU, pn)
	a = m.M
	if g != 0 {
		goto bA
	}
	cx = k
	cy = cj
	cz = l
	cA = C
	cB = 0
	cC = hS
	goto q
p:
	jN = cl
	jO = cm
	jP = cn
	jQ = 0
	jR = co
	goto aa
by:
	e9 = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[1])))
	lE = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[26])))
	lF = m.Env.PyDict_SetItem(m, lD, lE, aQ)
	a = m.M
	if !(0 <= lF) {
		an = aQ
		ao = 6
		ap = dm
		goto i
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fa {
		goto af
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fb
	if fb != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
af:
	ce = 0
	lG = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[27])))
	aR = Fn7363(m, lH, ce, ce)
	a = m.M
	if aR == 0 {
		c = 1
		d = 7
		goto a
	}
	fc = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[1])))
	lJ = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[26])))
	lK = m.Env.PyDict_SetItem(m, lI, lJ, aR)
	a = m.M
	if !(0 <= lK) {
		an = aR
		ao = 7
		ap = ce
		goto i
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fd {
		goto ag
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fe
	if fe != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ag:
	dn = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = lL
	lM = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = lM
	lN = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[30])))
	O = Fn7363(m, lN, e+48, 2)
	a = m.M
	if O == 0 {
		c = 1
		d = 9
		goto a
	}
	ff = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[29])))
	cf = 9
	fh = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[28])))
	aS = Fn7364(m, O, fh)
	a = m.M
	if aS == 0 {
		an = O
		ao = cf
		ap = ce
		goto i
	}
	fi = 0
	lO = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[1])))
	lQ = m.Env.PyDict_SetItem(m, lP, fh, aS)
	a = m.M
	if lQ < fi {
		bN = O
		bO = cf
		bP = aS
		bQ = fi
		goto n
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fj {
		goto ah
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fk
	if fk != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ah:
	aT = Fn7364(m, O, fg)
	a = m.M
	if aT == 0 {
		a9 = O
		ba = cf
		goto l
	}
	fl = 0
	lR = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[1])))
	lT = m.Env.PyDict_SetItem(m, lS, fg, aT)
	a = m.M
	if lT < fl {
		cl = O
		cm = cf
		cn = aT
		co = fl
		goto p
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fm {
		goto ai
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fn
	if fn != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ai:
	fo = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fo {
		goto aj
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fp
	if fp != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aj:
	be = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = lU
	lV = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = lV
	lW = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = lW
	rI = *(*int64)(unsafe.Add(a, uint32(be)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(e)+60)) = rI
	lX = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[35])))
	i = Fn7363(m, lX, e+48, 5)
	a = m.M
	if i == 0 {
		c = 1
		d = 10
		goto a
	}
	bf = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[36])))
	fr = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[34])))
	fs = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[33])))
	ft = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[32])))
	P = 10
	fu = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[31])))
	aU = Fn7364(m, i, fu)
	a = m.M
	if aU == 0 {
		a9 = i
		ba = P
		goto l
	}
	fv = 0
	lY = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[1])))
	l1 = m.Env.PyDict_SetItem(m, lZ, fu, aU)
	a = m.M
	if l1 < fv {
		bN = i
		bO = P
		bP = aU
		bQ = fv
		goto n
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fw {
		goto ak
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fx
	if fx != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
ak:
	aV = Fn7364(m, i, ft)
	a = m.M
	if aV == 0 {
		a9 = i
		ba = P
		goto l
	}
	fy = 0
	l2 = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[1])))
	l4 = m.Env.PyDict_SetItem(m, l3, ft, aV)
	a = m.M
	if l4 < fy {
		bN = i
		bO = P
		bP = aV
		bQ = fy
		goto n
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fz {
		goto al
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fA
	if fA != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
al:
	aW = Fn7364(m, i, fs)
	a = m.M
	if aW == 0 {
		a9 = i
		ba = P
		goto l
	}
	fB = 0
	l5 = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[1])))
	l7 = m.Env.PyDict_SetItem(m, l6, fs, aW)
	a = m.M
	if l7 < fB {
		bN = i
		bO = P
		bP = aW
		bQ = fB
		goto n
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fC {
		goto am
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fD
	if fD != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
am:
	aX = Fn7364(m, i, fr)
	a = m.M
	if aX == 0 {
		a9 = i
		ba = P
		goto l
	}
	fE = 0
	l8 = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[1])))
	ma = m.Env.PyDict_SetItem(m, l9, fr, aX)
	a = m.M
	if ma < fE {
		bN = i
		bO = P
		bP = aX
		bQ = fE
		goto n
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fF {
		goto an
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fG
	if fG != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
an:
	aY = Fn7364(m, i, fq)
	a = m.M
	if aY == 0 {
		a9 = i
		ba = P
		goto l
	}
	fH = 0
	mb = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[1])))
	md = m.Env.PyDict_SetItem(m, mc, fq, aY)
	a = m.M
	if md < fH {
		cl = i
		cm = P
		cn = aY
		co = fH
		goto p
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fI {
		goto ao
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fJ
	if fJ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ao:
	fK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fK {
		goto ap
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fL
	if fL != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ap:
	do = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[1])))
	mf = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[37])))
	mg = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[38])))
	mh = m.Env.PyDict_SetItem(m, me, mf, mg)
	a = m.M
	if !(0 <= mh) {
		c = 1
		d = 13
		goto a
	}
	mi = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[26])))
	ah = Fn7365(m, mj)
	a = m.M
	if ah == 0 {
		goto ab
	}
	mk = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[39])))
	ml = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(ml)+72))
	if fN == 0 {
		goto bB
	}
	mm = m.T0[fN].(func(*base.Module, int32, int32) int32)(m, ah, fM)
	a = m.M
	J = mm
bC:
	if J != 0 {
		goto bD
	}
	bg = 0
	cM = 30
	cN = bg
	cO = bg
	cP = bg
	cQ = bg
	cR = ah
	cS = bg
	goto bw
bB:
	mn = m.Env.PyObject_GetAttr(m, ah, fM)
	a = m.M
	J = mn
	goto bC
bD:
	fO = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fO {
		goto aq
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fP
	if fP != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aq:
	fQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fQ {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = fQ + 1
bE:
	fR = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = mo
	mp = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = J
	aZ = m.Env.PyObject_VectorcallMethod(m, mp, e+48, int32(-2147483646), int32(0))
	a = m.M
	fS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fS {
		goto B
	}
	dp = fS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dp
	if dp != 0 {
		fU = dp
		goto bF
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	fT = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fT {
		goto B
	}
	fU = fT
bF:
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fV
	if fV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
B:
	if aZ == 0 {
		goto ab
	}
	fW = 0
	fX = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[1])))
	mr = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[40])))
	ms = m.Env.PyDict_SetItem(m, mq, mr, aZ)
	a = m.M
	if !(fW <= ms) {
		an = aZ
		ao = 30
		ap = fW
		goto i
	}
	fY = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fY {
		goto ar
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fZ
	if fZ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ar:
	R = m.Env.PyDict_New(m)
	a = m.M
	if R == 0 {
		c = 1
		d = 33
		goto a
	}
	f0 = 0
	f1 = 33
	f2 = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[42])))
	mu = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[43])))
	mv = m.Env.PyDict_SetItem(m, R, mt, mu)
	a = m.M
	if mv < f0 {
		an = R
		ao = f1
		ap = f0
		goto i
	}
	f3 = 0
	bh = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[44])))
	mx = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[25])))
	my = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[1])))
	mz = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[45])))
	ai = Fn7366(m, bh+786928, f3, mw, mx, my, mz)
	a = m.M
	if ai == 0 {
		jS = R
		jT = f1
		jU = 0
		jV = f3
		goto bu
	}
	mA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+76)) = R
	bi = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bi {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bi + 1
	if bi == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bi
	if bi != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
C:
	f4 = 0
	f5 = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[1])))
	mC = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[44])))
	mD = m.Env.PyDict_SetItem(m, mB, mC, ai)
	a = m.M
	if !(f4 <= mD) {
		p = 33
		q = f4
		r = ai
		goto c
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < f6 {
		goto as
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = f7
	if f7 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
as:
	f8 = 0
	dq = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[4])))
	f9 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[46])))
	mF = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[25])))
	f = Fn7367(m, f8, mE, f9, f9, mF)
	a = m.M
	if f == 0 {
		c = 1
		d = 45
		goto a
	}
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		p = 46
		q = f8
		r = f
		goto c
	}
	ga = 0
	aj = 46
	gb = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[47])))
	mH = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[31])))
	mI = m.Env.PyDict_SetItem(m, h, mG, mH)
	a = m.M
	if mI < ga {
		F = h
		G = aj
		H = f
		I = ga
		goto e
	}
	gc = 0
	gd = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[48])))
	mK = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[49])))
	mL = m.Env.PyDict_SetItem(m, h, mJ, mK)
	a = m.M
	if mL < gc {
		F = h
		G = aj
		H = f
		I = gc
		goto e
	}
	ge = 0
	gf = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[50])))
	mN = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[49])))
	mO = m.Env.PyDict_SetItem(m, h, mM, mN)
	a = m.M
	if mO < ge {
		F = h
		G = aj
		H = f
		I = ge
		goto e
	}
	gg = 0
	gh = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[51])))
	mQ = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[49])))
	mR = m.Env.PyDict_SetItem(m, h, mP, mQ)
	a = m.M
	if mR < gg {
		F = h
		G = aj
		H = f
		I = gg
		goto e
	}
	gi = 0
	gj = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[52])))
	mT = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[53])))
	mU = m.Env.PyDict_SetItem(m, h, mS, mT)
	a = m.M
	if mU < gi {
		F = h
		G = aj
		H = f
		I = gi
		goto e
	}
	gk = 0
	gl = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[42])))
	mW = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[54])))
	mX = m.Env.PyDict_SetItem(m, h, mV, mW)
	a = m.M
	if mX < gk {
		F = h
		G = aj
		H = f
		I = gk
		goto e
	}
	dr = 0
	bj = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[55])))
	mZ = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[25])))
	m0 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[1])))
	m1 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[56])))
	t = Fn7366(m, bj+786944, dr, mY, mZ, m0, m1)
	a = m.M
	if t == dr {
		F = h
		G = aj
		H = f
		I = dr
		goto e
	}
	m2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t)
	a = m.M
	cg = 0
	m3 = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[57])))
	gm = m.Env.PyObject_CallObject(m, m4, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+56)) = gm
	if gm == cg {
		jC = h
		jD = aj
		jE = t
		jF = f
		jG = cg
		goto ad
	}
	m5 = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[37])))
	gn = Fn7365(m, m6)
	a = m.M
	if gn == 0 {
		cx = h
		cy = 53
		cz = t
		cA = f
		cB = cg
		cC = 0
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t)+76)) = h
	m7 = *(*int32)(unsafe.Add(a, uint32(t)+56))
	*(*int32)(unsafe.Add(a, uint32(m7)+8)) = gn
	m8 = m.G2
	*(*int32)(unsafe.Add(a, uint32(t)+72)) = m8 + 4034
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bk {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bk + 1
	if bk == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bk
	if bk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	m9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	na = m.G11
	nb = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[58])))
	if m9 != na {
		goto bG
	}
	nc = m.Env.PyDict_SetItem(m, f, gp, t)
	a = m.M
	gq = nc
bH:
	gr = 0
	if gr <= gq {
		goto bI
	}
	a4 = 46
	a5 = 0
	a6 = t
	a7 = f
	a8 = gr
	goto m
bG:
	nd = m.Env.PyObject_SetItem(m, f, gp, t)
	a = m.M
	gq = nd
	goto bH
bI:
	gs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gs {
		goto at
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gt
	if gt != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
at:
	n = m.Env.PyDict_New(m)
	a = m.M
	if n == 0 {
		p = 61
		q = 0
		r = f
		goto c
	}
	gu = 0
	bl = 61
	gv = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[59])))
	nf = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[34])))
	ng = m.Env.PyDict_SetItem(m, n, ne, nf)
	a = m.M
	if ng < gu {
		x = bl
		y = n
		z = f
		A = gu
		goto d
	}
	gw = 0
	gx = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[60])))
	ni = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[33])))
	nj = m.Env.PyDict_SetItem(m, n, nh, ni)
	a = m.M
	if nj < gw {
		x = bl
		y = n
		z = f
		A = gw
		goto d
	}
	gy = 0
	gz = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[61])))
	nl = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[36])))
	nm = m.Env.PyDict_SetItem(m, n, nk, nl)
	a = m.M
	if nm < gy {
		x = bl
		y = n
		z = f
		A = gy
		goto d
	}
	ds = 0
	gA = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[42])))
	no = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[54])))
	np = m.Env.PyDict_SetItem(m, n, nn, no)
	a = m.M
	if np < ds {
		x = bl
		y = n
		z = f
		A = ds
		goto d
	}
	bm = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[62])))
	nr = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[25])))
	ns = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[1])))
	nt = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[63])))
	S = Fn7366(m, bm+786960, 8, nq, nr, ns, nt)
	a = m.M
	if S == 0 {
		x = bl
		y = n
		z = f
		A = ds
		goto d
	}
	nu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+76)) = n
	bn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bn {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bn + 1
	if bn == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bn
	if bn != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	nv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	nw = m.G11
	nx = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[64])))
	if nv != nw {
		goto bJ
	}
	ny = m.Env.PyDict_SetItem(m, f, gB, S)
	a = m.M
	gC = ny
bK:
	gD = 0
	if gD <= gC {
		goto bL
	}
	F = S
	G = 61
	H = f
	I = gD
	goto e
bJ:
	nz = m.Env.PyObject_SetItem(m, f, gB, S)
	a = m.M
	gC = nz
	goto bK
bL:
	gE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gE {
		goto au
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gF
	if gF != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
au:
	gG = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[4])))
	nB = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[46])))
	nC = m.G8
	aC = Fn7369(m, nC, nB, nA, f)
	a = m.M
	if aC == 0 {
		p = 45
		q = 0
		r = f
		goto c
	}
	nD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	gH = 0
	gI = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[1])))
	nF = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[46])))
	nG = m.Env.PyDict_SetItem(m, nE, nF, aC)
	a = m.M
	if !(gH <= nG) {
		F = aC
		G = 45
		H = f
		I = gH
		goto e
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gJ {
		goto av
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gK
	if gK != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
av:
	gL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gL {
		goto aw
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gM
	if gM != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aw:
	gN = 0
	dt = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[4])))
	gO = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[65])))
	nI = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[25])))
	b = Fn7367(m, gN, nH, gO, gO, nI)
	a = m.M
	if b == 0 {
		c = 1
		d = 82
		goto a
	}
	T = m.Env.PyDict_New(m)
	a = m.M
	if T == 0 {
		p = 82
		q = gN
		r = b
		goto c
	}
	gP = 0
	gQ = 82
	gR = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[66])))
	nK = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[67])))
	nL = m.Env.PyDict_SetItem(m, T, nJ, nK)
	a = m.M
	if nL < gP {
		F = T
		G = gQ
		H = b
		I = gP
		goto e
	}
	nM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nN = m.G11
	nO = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[68])))
	if nM != nN {
		goto bM
	}
	nP = m.Env.PyDict_SetItem(m, b, gS, T)
	a = m.M
	gT = nP
bN:
	gU = 0
	if gT < gU {
		ad = T
		ae = gQ
		af = gU
		goto f
	}
	gV = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gV {
		goto ax
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gW
	if gW != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ax:
	j = m.Env.PyDict_New(m)
	a = m.M
	if j != 0 {
		goto bO
	}
	p = 85
	q = 0
	r = b
	goto c
bM:
	nQ = m.Env.PyObject_SetItem(m, b, gS, T)
	a = m.M
	gT = nQ
	goto bN
bO:
	gX = 0
	a0 = 85
	gY = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[47])))
	nS = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[31])))
	nT = m.Env.PyDict_SetItem(m, j, nR, nS)
	a = m.M
	if nT < gX {
		ad = j
		ae = a0
		af = gX
		goto f
	}
	gZ = 0
	g0 = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[48])))
	nV = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[49])))
	nW = m.Env.PyDict_SetItem(m, j, nU, nV)
	a = m.M
	if nW < gZ {
		ad = j
		ae = a0
		af = gZ
		goto f
	}
	g1 = 0
	g2 = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[52])))
	nY = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[53])))
	nZ = m.Env.PyDict_SetItem(m, j, nX, nY)
	a = m.M
	if nZ < g1 {
		ad = j
		ae = a0
		af = g1
		goto f
	}
	g3 = 0
	g4 = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[42])))
	n1 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[54])))
	n2 = m.Env.PyDict_SetItem(m, j, n0, n1)
	a = m.M
	if n2 < g3 {
		ad = j
		ae = a0
		af = g3
		goto f
	}
	du = 0
	bo = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[69])))
	n4 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[25])))
	n5 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[1])))
	n6 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[70])))
	u = Fn7366(m, bo+786976, du, n3, n4, n5, n6)
	a = m.M
	if u == du {
		ad = j
		ae = a0
		af = du
		goto f
	}
	n7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u)
	a = m.M
	ch = 0
	n8 = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[57])))
	g5 = m.Env.PyObject_CallObject(m, n9, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+56)) = g5
	if g5 == ch {
		jC = j
		jD = a0
		jE = u
		jF = b
		jG = ch
		goto ad
	}
	oa = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[37])))
	g6 = Fn7365(m, ob)
	a = m.M
	if g6 == 0 {
		cx = j
		cy = 90
		cz = u
		cA = b
		cB = ch
		cC = 0
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(u)+76)) = j
	oc = *(*int32)(unsafe.Add(a, uint32(u)+56))
	*(*int32)(unsafe.Add(a, uint32(oc)+8)) = g6
	od = m.G2
	*(*int32)(unsafe.Add(a, uint32(u)+72)) = od + 4035
	bp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bp {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bp + 1
	if bp == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bp
	if bp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	oe = *(*int32)(unsafe.Add(a, uint32(b)+4))
	of = m.G11
	og = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[58])))
	if oe != of {
		goto bP
	}
	oh = m.Env.PyDict_SetItem(m, b, g7, u)
	a = m.M
	g8 = oh
bQ:
	g9 = 0
	if g9 <= g8 {
		goto bR
	}
	a4 = 85
	a5 = 0
	a6 = u
	a7 = b
	a8 = g9
	goto m
bP:
	oi = m.Env.PyObject_SetItem(m, b, g7, u)
	a = m.M
	g8 = oi
	goto bQ
bR:
	ha = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ha {
		goto ay
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hb
	if hb != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ay:
	o = m.Env.PyDict_New(m)
	a = m.M
	if o == 0 {
		p = 102
		q = 0
		r = b
		goto c
	}
	hc = 0
	bq = 102
	hd = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[59])))
	ok = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[34])))
	ol = m.Env.PyDict_SetItem(m, o, oj, ok)
	a = m.M
	if ol < hc {
		x = bq
		y = o
		z = b
		A = hc
		goto d
	}
	he = 0
	hf = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[60])))
	on = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[33])))
	oo = m.Env.PyDict_SetItem(m, o, om, on)
	a = m.M
	if oo < he {
		x = bq
		y = o
		z = b
		A = he
		goto d
	}
	hg = 0
	hh = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[61])))
	oq = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[36])))
	or = m.Env.PyDict_SetItem(m, o, op, oq)
	a = m.M
	if or < hg {
		x = bq
		y = o
		z = b
		A = hg
		goto d
	}
	dv = 0
	hi = m.G1
	os = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[42])))
	ot = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[54])))
	ou = m.Env.PyDict_SetItem(m, o, os, ot)
	a = m.M
	if ou < dv {
		x = bq
		y = o
		z = b
		A = dv
		goto d
	}
	br = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[71])))
	ow = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[25])))
	ox = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[1])))
	oy = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[72])))
	U = Fn7366(m, br+786992, 8, ov, ow, ox, oy)
	a = m.M
	if U == 0 {
		x = bq
		y = o
		z = b
		A = dv
		goto d
	}
	oz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+76)) = o
	bs = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bs {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bs + 1
	if bs == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bs
	if bs != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	oA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oB = m.G11
	oC = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[64])))
	if oA != oB {
		goto bS
	}
	oD = m.Env.PyDict_SetItem(m, b, hj, U)
	a = m.M
	hk = oD
bT:
	hl = 0
	if hl <= hk {
		goto bU
	}
	F = U
	G = 102
	H = b
	I = hl
	goto e
bS:
	oE = m.Env.PyObject_SetItem(m, b, hj, U)
	a = m.M
	hk = oE
	goto bT
bU:
	hm = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hm {
		goto az
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hn
	if hn != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
az:
	K = m.Env.PyDict_New(m)
	a = m.M
	if K == 0 {
		p = 106
		q = 0
		r = b
		goto c
	}
	ho = 0
	dw = 106
	hp = m.G1
	oF = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[73])))
	oG = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[32])))
	oH = m.Env.PyDict_SetItem(m, K, oF, oG)
	a = m.M
	if oH < ho {
		ad = K
		ae = dw
		af = ho
		goto f
	}
	dx = 0
	hq = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[42])))
	oJ = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[54])))
	oK = m.Env.PyDict_SetItem(m, K, oI, oJ)
	a = m.M
	if oK < dx {
		ad = K
		ae = dw
		af = dx
		goto f
	}
	bt = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[74])))
	oM = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[25])))
	oN = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[1])))
	oO = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[75])))
	V = Fn7366(m, bt+787008, 8, oL, oM, oN, oO)
	a = m.M
	if V == 0 {
		ad = K
		ae = dw
		af = dx
		goto f
	}
	oP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+76)) = K
	bu = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bu {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bu + 1
	if bu == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bu
	if bu != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
H:
	oQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oR = m.G11
	oS = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[76])))
	if oQ != oR {
		goto bV
	}
	oT = m.Env.PyDict_SetItem(m, b, hr, V)
	a = m.M
	hs = oT
bW:
	ht = 0
	if ht <= hs {
		goto bX
	}
	a4 = 106
	a5 = 0
	a6 = V
	a7 = b
	a8 = ht
	goto m
bV:
	oU = m.Env.PyObject_SetItem(m, b, hr, V)
	a = m.M
	hs = oU
	goto bW
bX:
	hu = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hu {
		goto aA
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hv
	if hv != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aA:
	B = m.Env.PyDict_New(m)
	a = m.M
	if B == 0 {
		p = 179
		q = 0
		r = b
		goto c
	}
	hw = 0
	ci = 179
	hx = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[77])))
	oW = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[78])))
	oX = m.Env.PyDict_SetItem(m, B, oV, oW)
	a = m.M
	if oX < hw {
		x = ci
		y = B
		z = b
		A = hw
		goto d
	}
	hy = 0
	hz = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[79])))
	oZ = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[80])))
	o0 = m.Env.PyDict_SetItem(m, B, oY, oZ)
	a = m.M
	if o0 < hy {
		x = ci
		y = B
		z = b
		A = hy
		goto d
	}
	dy = 0
	hA = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[42])))
	o2 = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[78])))
	o3 = m.Env.PyDict_SetItem(m, B, o1, o2)
	a = m.M
	if o3 < dy {
		x = ci
		y = B
		z = b
		A = dy
		goto d
	}
	bv = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[81])))
	o5 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[25])))
	o6 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[1])))
	o7 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[82])))
	W = Fn7366(m, bv+787024, 8, o4, o5, o6, o7)
	a = m.M
	if W == 0 {
		x = ci
		y = B
		z = b
		A = dy
		goto d
	}
	o8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+76)) = B
	bw = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bw {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bw + 1
	if bw == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bw
	if bw != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
I:
	o9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pa = m.G11
	pb = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[83])))
	if o9 != pa {
		goto bY
	}
	pc = m.Env.PyDict_SetItem(m, b, hB, W)
	a = m.M
	hC = pc
bZ:
	hD = 0
	if hD <= hC {
		goto b0
	}
	F = W
	G = 179
	H = b
	I = hD
	goto e
bY:
	pd = m.Env.PyObject_SetItem(m, b, hB, W)
	a = m.M
	hC = pd
	goto bZ
b0:
	hE = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hE {
		goto aB
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hF
	if hF != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aB:
	hG = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[4])))
	pf = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[65])))
	pg = m.G8
	aD = Fn7369(m, pg, pf, pe, b)
	a = m.M
	if aD == 0 {
		p = 82
		q = 0
		r = b
		goto c
	}
	ph = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	hH = 0
	hI = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[1])))
	pj = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[65])))
	pk = m.Env.PyDict_SetItem(m, pi, pj, aD)
	a = m.M
	if !(hH <= pk) {
		F = aD
		G = 82
		H = b
		I = hH
		goto e
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hJ {
		goto aC
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = hK
	if hK != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aC:
	hL = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < hL {
		goto aD
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = hM
	if hM != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aD:
	pl = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[65])))
	a1 = Fn7365(m, pm)
	a = m.M
	if a1 == 0 {
		c = 1
		d = 188
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = a1
	k = m.Env.PyTuple_FromArray(m, e+48, int32(1))
	a = m.M
	if k == 0 {
		p = 188
		q = 0
		r = a1
		goto c
	}
	hN = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < hN {
		goto aE
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = hO
	if hO != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aE:
	hP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hP {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = hP + 1
b1:
	cj = 188
	l = Fn7371(m, k)
	a = m.M
	if l == 0 {
		ck = 0
		dO = k
		dP = cj
		dQ = ck
		dR = k
		dS = ck
		dT = ck
		dU = ck
		goto V
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hQ {
		goto aF
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hR
	if hR != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aF:
	hS = 0
	C = Fn7372(m, l)
	a = m.M
	if C != 0 {
		goto bz
	}
	cl = k
	cm = cj
	cn = l
	co = hS
	goto p
bA:
	if l == k {
		goto b2
	}
	hV = 0
	po = m.G1
	pp = m.Env.PyDict_SetItemString(m, g, po+84701, k)
	a = m.M
	if pp < hV {
		it = k
		iu = cj
		iv = hV
		goto aG
	}
b2:
	hW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hW {
		goto aH
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hX
	if hX != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aH:
	hY = 0
	D = m.Env.PyList_New(m, hY)
	a = m.M
	if D != 0 {
		goto b3
	}
	a4 = 188
	a5 = hY
	a6 = l
	a7 = C
	a8 = g
	goto m
b4:
	qd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	qe = m.G11
	qf = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[84])))
	if qd != qe {
		goto b5
	}
	qg = m.Env.PyDict_SetItem(m, g, iw, aF)
	a = m.M
	ix = qg
b6:
	iy = 0
	if ix < iy {
		aa = bz
		ab = iy
		ac = aF
		goto g
	}
	iz = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < iz {
		goto aI
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = iA
	if iA != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aI:
	a2 = 212
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		dL = a2
		goto A
	}
	iB = 0
	iC = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[77])))
	qj = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[78])))
	qk = m.Env.PyDict_SetItem(m, E, qi, qj)
	a = m.M
	if qk < iB {
		aa = a2
		ab = iB
		ac = E
		goto g
	}
	iD = 0
	iE = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[79])))
	qm = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[80])))
	qn = m.Env.PyDict_SetItem(m, E, ql, qm)
	a = m.M
	if qn < iD {
		aa = a2
		ab = iD
		ac = E
		goto g
	}
	dD = 0
	iF = m.G1
	qo = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[42])))
	qp = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[78])))
	qq = m.Env.PyDict_SetItem(m, E, qo, qp)
	a = m.M
	if qq < dD {
		aa = a2
		ab = dD
		ac = E
		goto g
	}
	bC = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[85])))
	qs = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[25])))
	qt = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[1])))
	qu = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[86])))
	Y = Fn7366(m, bC+787072, 8, qr, qs, qt, qu)
	a = m.M
	if Y == 0 {
		aa = a2
		ab = dD
		ac = E
		goto g
	}
	qv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+76)) = E
	bD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bD {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bD + 1
	if bD == 1073741823 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bD
	if bD != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
J:
	qw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	qx = m.G11
	qy = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[83])))
	if qw != qx {
		goto b7
	}
	qz = m.Env.PyDict_SetItem(m, g, iG, Y)
	a = m.M
	iH = qz
b8:
	iI = 0
	if iI <= iH {
		goto b9
	}
	ct = D
	cu = a2
	cv = Y
	cw = iI
	goto r
aG:
	ct = it
	cu = iu
	cv = 0
	cw = iv
	goto r
b3:
	pq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	pr = m.G11
	hZ = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[87])))
	h1 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[66])))
	if pq != pr {
		goto ca
	}
	ps = m.Env.PyDict_SetItem(m, g, h1, h0)
	a = m.M
	h2 = ps
cb:
	dz = 0
	if dz <= h2 {
		goto cc
	}
	cr = 189
	cs = dz
	goto s
ca:
	pt = m.Env.PyObject_SetItem(m, g, h1, h0)
	a = m.M
	h2 = pt
	goto cb
cc:
	cp = 191
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		cr = cp
		cs = dz
		goto s
	}
	h3 = 0
	h4 = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[47])))
	pv = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[31])))
	pw = m.Env.PyDict_SetItem(m, v, pu, pv)
	a = m.M
	if pw < h3 {
		aG = h3
		goto j
	}
	h5 = 0
	h6 = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[48])))
	py = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[49])))
	pz = m.Env.PyDict_SetItem(m, v, px, py)
	a = m.M
	if pz < h5 {
		aG = h5
		goto j
	}
	h7 = 0
	h8 = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[50])))
	pB = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[49])))
	pC = m.Env.PyDict_SetItem(m, v, pA, pB)
	a = m.M
	if pC < h7 {
		aG = h7
		goto j
	}
	h9 = 0
	ia = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[51])))
	pE = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[49])))
	pF = m.Env.PyDict_SetItem(m, v, pD, pE)
	a = m.M
	if pF < h9 {
		aG = h9
		goto j
	}
	ib = 0
	ic = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[52])))
	pH = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[53])))
	pI = m.Env.PyDict_SetItem(m, v, pG, pH)
	a = m.M
	if pI < ib {
		aG = ib
		goto j
	}
	id = 0
	ie = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[42])))
	pK = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[54])))
	pL = m.Env.PyDict_SetItem(m, v, pJ, pK)
	a = m.M
	if pL < id {
		aG = id
		goto j
	}
	dA = 0
	bx = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[88])))
	pN = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[25])))
	pO = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[1])))
	pP = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[89])))
	w = Fn7366(m, bx+787040, dA, pM, pN, pO, pP)
	a = m.M
	if w == dA {
		aG = dA
		goto j
	}
	pQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	pR = m.Env.PyList_Append(m, D, w)
	a = m.M
	dB = 0
	pS = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[57])))
	ig = m.Env.PyObject_CallObject(m, pT, dB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+56)) = ig
	if ig == dB {
		ii = cp
		goto cd
	}
	pU = m.G1
	pV = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[37])))
	ih = Fn7365(m, pV)
	a = m.M
	if ih != 0 {
		goto ce
	}
	ii = 198
cd:
	ag = D
	aq = ii
	ar = v
	as = l
	at = C
	au = dB
	av = 0
	aw = g
	ax = w
	goto k
ce:
	*(*int32)(unsafe.Add(a, uint32(w)+76)) = v
	pW = *(*int32)(unsafe.Add(a, uint32(w)+56))
	*(*int32)(unsafe.Add(a, uint32(pW)+8)) = ih
	pX = m.G2
	*(*int32)(unsafe.Add(a, uint32(w)+72)) = pX + 4036
	by = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < by {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = by + 1
	if by == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = by
	if by != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
K:
	pY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	pZ = m.G11
	p0 = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[58])))
	if pY != pZ {
		goto cf
	}
	p1 = m.Env.PyDict_SetItem(m, g, ij, w)
	a = m.M
	ik = p1
cg:
	il = 0
	if ik < il {
		aa = cp
		ab = il
		ac = w
		goto g
	}
	im = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < im {
		goto aJ
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = in
	if in != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aJ:
	bz = 206
	X = m.Env.PyDict_New(m)
	a = m.M
	if X == 0 {
		dL = bz
		goto A
	}
	io = 0
	ip = m.G1
	p3 = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[42])))
	p4 = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[90])))
	p5 = m.Env.PyDict_SetItem(m, X, p3, p4)
	a = m.M
	if p5 < io {
		aa = bz
		ab = X
		ac = io
		goto g
	}
	dC = 0
	bA = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[91])))
	p7 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[25])))
	p8 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[1])))
	p9 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[92])))
	aE = Fn7366(m, bA+787056, dC, p6, p7, p8, p9)
	a = m.M
	if aE == dC {
		aa = bz
		ab = X
		ac = dC
		goto g
	}
	qa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+76)) = X
	bB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bB {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bB + 1
	if bB == 1073741823 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bB
	if bB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
L:
	iq = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = iq
	qb = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = aE
	aF = Fn7374(m, qc, e+52, -2147483647)
	a = m.M
	ir = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ir {
		goto aK
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = is
	if is != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aK:
	if aF != 0 {
		goto b4
	}
	it = D
	iu = bz
	iv = iq
	goto aG
cf:
	p2 = m.Env.PyObject_SetItem(m, g, ij, w)
	a = m.M
	ik = p2
	goto cg
b5:
	qh = m.Env.PyObject_SetItem(m, g, iw, aF)
	a = m.M
	ix = qh
	goto b6
b7:
	qA = m.Env.PyObject_SetItem(m, g, iG, Y)
	a = m.M
	iH = qA
	goto b8
b9:
	iJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < iJ {
		goto aL
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = iK
	if iK != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aL:
	dE = 219
	Q = m.Env.PyDict_New(m)
	a = m.M
	if Q == 0 {
		dL = dE
		goto A
	}
	iL = 0
	iM = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[77])))
	qC = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[78])))
	qD = m.Env.PyDict_SetItem(m, Q, qB, qC)
	a = m.M
	if qD < iL {
		cq = iL
		goto t
	}
	iN = 0
	iO = m.G1
	qE = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[79])))
	qF = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[80])))
	qG = m.Env.PyDict_SetItem(m, Q, qE, qF)
	a = m.M
	if qG < iN {
		cq = iN
		goto t
	}
	iP = 0
	iQ = m.G1
	qH = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[42])))
	qI = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[78])))
	qJ = m.Env.PyDict_SetItem(m, Q, qH, qI)
	a = m.M
	if qJ < iP {
		cq = iP
		goto t
	}
	dF = 0
	bE = m.G1
	qK = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[94])))
	qL = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[25])))
	qM = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[1])))
	qN = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[95])))
	Z = Fn7366(m, bE+787088, dF, qK, qL, qM, qN)
	a = m.M
	if Z == dF {
		cq = dF
		goto t
	}
	qO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+76)) = Q
	bF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bF {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bF + 1
	if bF == 1073741823 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bF
	if bF != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
M:
	qP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	qQ = m.G11
	qR = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[96])))
	if qP != qQ {
		goto ch
	}
	qS = m.Env.PyDict_SetItem(m, g, iR, Z)
	a = m.M
	iS = qS
ci:
	iT = 0
	if iS < iT {
		aa = dE
		ab = iT
		ac = Z
		goto g
	}
	iU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < iU {
		goto aM
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = iV
	if iV != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aM:
	qU = m.G1
	qV = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[24])))
	ak = Fn7369(m, C, qV, l, g)
	a = m.M
	if ak != 0 {
		goto cj
	}
	cr = 188
	cs = 0
	goto s
ch:
	qT = m.Env.PyObject_SetItem(m, g, iR, Z)
	a = m.M
	iS = qT
	goto ci
cj:
	qW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	Fn7375(m, D, ak)
	a = m.M
	iW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < iW {
		goto aN
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = iX
	if iX != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aN:
	iY = 0
	iZ = m.G1
	qX = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[1])))
	qY = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[24])))
	qZ = m.Env.PyDict_SetItem(m, qX, qY, ak)
	a = m.M
	if !(iY <= qZ) {
		jv = 188
		jw = iY
		jx = l
		jy = C
		jz = g
		jA = ak
		goto ae
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < i0 {
		goto aO
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = i1
	if i1 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aO:
	i2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < i2 {
		goto aP
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = i3
	if i3 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aP:
	i4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < i4 {
		goto aQ
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = i5
	if i5 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aQ:
	i6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < i6 {
		goto aR
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = i7
	if i7 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aR:
	L = m.Env.PyDict_New(m)
	a = m.M
	if L == 0 {
		c = 1
		d = 225
		goto a
	}
	i8 = 0
	dG = 225
	i9 = m.G1
	q0 = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[73])))
	q1 = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[32])))
	q2 = m.Env.PyDict_SetItem(m, L, q0, q1)
	a = m.M
	if q2 < i8 {
		bK = dG
		bL = L
		bM = i8
		goto o
	}
	dH = 0
	ja = m.G1
	q3 = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[42])))
	q4 = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[21])))
	q5 = m.Env.PyDict_SetItem(m, L, q3, q4)
	a = m.M
	if q5 < dH {
		bK = dG
		bL = L
		bM = dH
		goto o
	}
	bG = m.G1
	q6 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[97])))
	q7 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[25])))
	q8 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[1])))
	q9 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[98])))
	al = Fn7366(m, bG+787104, 8, q6, q7, q8, q9)
	a = m.M
	if al == 0 {
		bK = dG
		bL = L
		bM = dH
		goto o
	}
	ra = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+76)) = L
	bH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bH {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bH + 1
	if bH == 1073741823 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bH
	if bH != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
N:
	jb = 0
	jc = m.G1
	rb = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[1])))
	rc = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[97])))
	rd = m.Env.PyDict_SetItem(m, rb, rc, al)
	a = m.M
	if !(jb <= rd) {
		p = 225
		q = jb
		r = al
		goto c
	}
	jd = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < jd {
		goto aS
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = je
	if je != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aS:
	N = m.Env.PyDict_New(m)
	a = m.M
	if N == 0 {
		c = 1
		d = 229
		goto a
	}
	jf = 0
	dI = 229
	jg = m.G1
	re = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[99])))
	rf = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[53])))
	rg = m.Env.PyDict_SetItem(m, N, re, rf)
	a = m.M
	if rg < jf {
		p = dI
		q = jf
		r = N
		goto c
	}
	jh = 0
	ji = m.G1
	rh = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[42])))
	ri = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[53])))
	rj = m.Env.PyDict_SetItem(m, N, rh, ri)
	a = m.M
	if rj < jh {
		p = dI
		q = jh
		r = N
		goto c
	}
	dJ = 0
	bI = m.G1
	rk = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[100])))
	rl = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[25])))
	rm = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[1])))
	rn = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[101])))
	am = Fn7366(m, bI+787120, dJ, rk, rl, rm, rn)
	a = m.M
	if am == dJ {
		p = dI
		q = dJ
		r = N
		goto c
	}
	ro = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+76)) = N
	bJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bJ {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bJ + 1
	if bJ == 1073741823 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bJ
	if bJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
O:
	jj = 0
	jk = m.G1
	rp = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[1])))
	rq = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[100])))
	rr = m.Env.PyDict_SetItem(m, rp, rq, am)
	a = m.M
	if !(jj <= rr) {
		bK = 229
		bL = am
		bM = jj
		goto o
	}
	jl = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < jl {
		goto aT
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = jm
	if jm != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aT:
	a3 = m.Env.PyDict_New(m)
	a = m.M
	if a3 == 0 {
		goto b
	}
	jn = 0
	jo = m.G1
	rs = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[1])))
	rt = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[102])))
	ru = m.Env.PyDict_SetItem(m, rs, rt, a3)
	a = m.M
	if !(jn <= ru) {
		bK = 1
		bL = a3
		bM = jn
		goto o
	}
	jp = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < jp {
		goto h
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = jq
	if jq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	goto h
aY:
	rC = m.Env.PyErr_Occurred(m)
	a = m.M
	if rC != 0 {
		goto h
	}
	rD = m.G1
	rE = m.G3
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	m.Env.PyErr_SetString(m, rF, rD+35116)
	a = m.M
	goto h
a0:
	kk = 0
	goto a1
}
func Fn9617(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn9618(m)
	return a
}
func Fn9839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var kn, b, W, ko, cm, cn, co, d2, cp, d3, cq, d4, cr, d5, cs, d6 int32
	var ct, d7, cu, d8, cv, d9, kp, kq, kr, ks, cw, ea, eb, kt, a6, ec int32
	var a7, ed, ku, ee, kv, ef, a8, eg, kw, eh, kx, ei, a9, ej, ky, ek int32
	var kz, el, ba, em, kA, en, kB, eo, bb, ep, kC, eq, kD, er, bc, es int32
	var kE, et, kF, eu, bd, ev, kG, ew, kH, ex, be, ey, kI, ez, kJ, cx int32
	var eA, cy, eB, cz, eC, cA, eD, cB, eE, cC, eF, cD, eG, cE, eH, kK int32
	var cF, eI, eJ, cG, cH, eK, kL, bf, eL, bg, eM, kM, eN, kN, eO, bh int32
	var eP, kO, eQ, kP, eR, bi, eS, kQ, eT, kR, eU, bj, eV, kS, eW, kT int32
	var eX, bk, eY, kU, eZ, kV, e0, bl, e1, kW, e2, kX, e3, bm, e4, kY int32
	var e5, kZ, e6, bn, e7, k0, e8, k1, aq, bo, k2, e9, fa, k3, k4, k5 int32
	var cI, cJ, bp, fb, fc, fd, fe, bq, br, bs, bt, bu, bv, bw, bx, ff int32
	var o, ar, as, at, cK, cL, j, cM, k, fg, cN, fh, by, fi, k6, fj int32
	var fk, J, k7, k8, fl, fm, fn, fo, fp, fq, c, fr, fs, ft, fu, fv int32
	var k9, cO, la, au, fw, fx, lb, lc, ld, fy, q, le, lf, cP, cQ, fz int32
	var fA, fB, fC, fD, av, X, fE, lg, d, fF, fG, fH, fI, C, bz, fJ int32
	var lh, li, fK, fL, cR, fM, lj, cS, cT, fN, lk, cU, bA, fO, ll, fP int32
	var bB, fQ, fR, aw, lm, ln, lo, lp, cV, fS, fT, lq, lr, ls, bC, fU int32
	var bD, fV, ax, fW, ay, fX, cW, cX, cY, cZ, fY, fZ, i, f0, f1, f2 int32
	var lt, lu, az, K, lv, L, lw, aA, lx, aB, f3, ly, lz, f4, f5, bE int32
	var bF, bG, bH, c0, f6, f7, c1, f8, f9, c2, ga, gb, c3, gc, lA, c4 int32
	var lB, aC, gd, ge, lC, lD, lE, gf, c5, c6, gg, lF, c7, lG, aD, gh int32
	var gi, lH, lI, lJ, gj, c8, N, lK, gk, lL, gl, lM, lN, n, aE, gm int32
	var gn, lO, aF, lP, lQ, c9, lR, lS, lT, r, lU, lV, lW, lX, lY, da int32
	var gp, gq, gr, lZ, aG, gs, gt, db, l4, l5, l6, l7, gu, gv, gw, l8 int32
	var l9, ma, mb, gx, gy, gz, gA, mc, dc, md, aH, gB, gC, me, mf, mg int32
	var gD, dd, O, mh, gE, mi, gF, mj, mk, P, gG, de, gH, gI, ml, df int32
	var gJ, gK, dg, gL, gM, mm, mn, gN, gO, gP, mo, dh, mp, aI, gQ, gR int32
	var mq, mr, ms, gS, di, Q, mt, gT, mu, gU, mv, mw, s, gV, gW, gX int32
	var gY, mx, my, bI, dj, gZ, g0, g1, g2, aJ, Y, g3, g4, mz, g5, g6 int32
	var g7, g8, g9, bJ, dk, ha, hb, R, mA, hc, mB, mC, hd, aK, mD, mE int32
	var mF, mG, aL, aM, he, bK, mH, dl, S, mI, hf, dm, hg, dn, hh, mJ int32
	var do, t, u, hi, mK, dp, mL, aN, hj, hk, mM, mN, mO, dq, T, mP int32
	var hl, mQ, hm, mR, mS, p, hn, ho, mT, mU, bL, dr, hp, hq, hr, hs int32
	var U, ht, hu, hv, mV, mW, D, hw, h, hx, hy, hz, hA, hB, ds, hC int32
	var hD, dt, hE, bM, mX, du, V, mY, hF, dv, hG, dw, hH, mZ, dx, v int32
	var w, m0, m1, m2, hI, dy, x, m3, m4, m5, hJ, dz, Z, hK, hL, hM int32
	var m6, hN, hO, m7, hP, m8, m9, hQ, hR, hS, na, dA, nb, aO, hT, hU int32
	var nc, nd, ne, dB, bN, bO, hV, hW, E, nf, ng, bP, bQ, hX, hY, hZ int32
	var h0, aP, h1, h2, h3, nh, ni, bR, h4, h5, h6, h7, h8, h9, ia, bS int32
	var ib, ic, id, ie, ig, ih, ii, ij, bT, ik, il, im, in, io, ip, aa int32
	var ab, dC, bU, iq, ir, bV, is, it, iu, iv, iw, nj, nk, bW, ix, iy int32
	var iz, iA, iB, ac, bX, bY, nl, nm, bZ, iC, iD, iE, iF, iG, iH, dD int32
	var aQ, iI, b0, iJ, iK, iL, iM, aR, iN, iO, F, G, H, I, b1, iP int32
	var iQ, iR, iS, iT, iU, aS, aT, aU, b2, iV, iW, b3, iX, iY, iZ, nn int32
	var no, i0, np, dE, nq, aV, i1, i2, nr, ns, nt, i3, y, nu, i4, nv int32
	var i5, nw, nx, l, aW, i6, i7, ny, aX, nz, nA, dF, nB, nC, nD, z int32
	var nE, nF, nG, nH, nI, dG, i8, i9, ja, nJ, aY, jb, jc, nK, nL, nM int32
	var nN, jd, je, jf, nO, nP, nQ, nR, b4, jg, jh, ji, nS, dH, nT, aZ int32
	var jj, jk, nU, nV, nW, jl, A, nX, jm, nY, jn, nZ, n0, B, jo, jp int32
	var jq, jr, n1, n2, dI, dJ, js, jt, ju, jv, ad, a0, jw, jx, n3, b5 int32
	var jy, jz, jA, jB, jC, jD, jE, ae, b6, b7, n4, n5, b8, jF, jG, jH int32
	var jI, jJ, jK, b9, af, ag, dK, dL, dM, dN, dO, dP, dQ, jL, ca, jM int32
	var jN, jO, jP, jQ, jR, cb, cc, dR, dS, cd, ce, a1, jS, jT, dT, n6 int32
	var n7, n8, n9, oa, e, f, g, dU, ah, ai, aj, ak, al, am, jU, dV int32
	var dW, an, dX, dY, ao, dZ, d0, ap, cf, jV, jW, jX, jY, jZ, j0, cg int32
	var j1, j2, ch, j3, j4, j5, j6, j7, ci, cj, a2, a3, j8, a4, j9, ka int32
	var kb, kc, kd, ke, kf, kg, kh, ki, d1, ck, kj, kk, kl, km int32
	var a5, ob, oc, od, oe, of, cl, og int64
	_, _, _, _, _, _, _, _ = k2, k5, k7, lp, ls, nm, n5, oa
	kn = m.G0
	b = kn - 192
	m.G0 = b
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a5
	W = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ko
	ob = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = oc
	od = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = od
	oe = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = oe
	of = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = of
	if l3 == 0 {
		goto ah
	}
	cm = 0
	cn = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cn < cm {
		cI = cm
		goto ai
	}
	if cn == 0 {
		goto ah
	}
	switch l2 {
	case 0:
		goto aj
	case 1:
		goto ak
	case 2:
		goto al
	case 3:
		goto am
	case 4:
		goto an
	case 5:
		goto ao
	case 6:
		goto ap
	case 7:
		goto aq
	case 8:
		goto bB
	default:
	}
bC:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 60536
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq + 21920
	bo = 0
	k2 = base.B2i32(l2 < bo)
	if l2 < bo {
		goto bD
	}
	e9 = aq + 5130
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e9
	if l2 < bo {
		goto bF
	}
	fa = 8
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fa
	k3 = m.G12
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	k5 = m.Env.PyErr_Format(m, k4, aq+104287, b)
	a = m.M
	cI = bo
ai:
	cJ = cI
bH:
	bp = *(*int32)(unsafe.Add(a, uint32(b+128+cJ)))
	if bp == 0 {
		goto o
	}
	fb = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fb {
		goto o
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fc
	if fc != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
o:
	fd = cJ + 4
	if fd != 40 {
		cJ = fd
		goto bH
	}
	fe = m.G1
	Fn9652(m, fe+60527, 612, fe+2501)
	a = m.M
	km = 0
bI:
	m.G0 = b + 192
	return km
p:
	fg = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cN
	fh = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[109])))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[110])))
	if fi < 1 {
		goto ar
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(by)+16))
	if k6 != 32 {
		goto ar
	}
	fj = m.G1
	fk = fi + -1
	*(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[110]))) = fk
	J = *(*int32)(unsafe.Add(a, uint32(fj+956852+fk<<2)+2420))
	cl = 0
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = cl
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = cl
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = cl
	*(*int64)(unsafe.Add(a, uint32(J))) = cl
	k7 = m.Env.PyObject_Init(m, J, by)
	a = m.M
	m.Env.PyObject_GC_Track(m, J)
	a = m.M
	c = J
bJ:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = as
	fr = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fr {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = fr + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ar
	fs = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fs {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = fs + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = at
	ft = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ft {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = ft + 1
bM:
	fu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fu {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = fu + 1
bN:
	fv = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[111])))
	cO = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[112])))
	la = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, k9, cO, la)
	a = m.M
	if au == 0 {
		goto bO
	}
	fw = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fw {
		q = au
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = fw + 1
	q = au
as:
	le = *(*int32)(unsafe.Add(a, uint32(q)+4))
	lf = m.G21
	if le == lf {
		goto bP
	}
	fD = b + 80 | 4
	av = q
	X = 0
	fE = -2147483645
bQ:
	og = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = og
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	lg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = lg
	d = Fn9646(m, av, fD, fE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d
	if X == 0 {
		goto q
	}
	fF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fF {
		goto q
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fG
	if fG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
q:
	fH = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fH {
		goto at
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fI
	if fI != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
at:
	C = 639
	bz = 0
	if d == bz {
		e = c
		f = bz
		g = C
		goto a
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lh = m.G31
	if fJ == lh {
		goto bR
	}
	li = m.G32
	if fJ != li {
		goto bS
	}
	fK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fK != 4 {
		aw = fK
		goto au
	}
	fL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(fL)))
	fM = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < fM {
		cS = fL
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = fM + 1
	lj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cS = lj
bT:
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < fN {
		cU = cS
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = fN + 1
	lk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cU = lk
bU:
	bA = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	fO = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fO {
		fP = cU
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = fO + 1
	ll = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fP = ll
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(fP)+12))
	fQ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fQ {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = fQ + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bB
	cW = cR
	cX = bA
	cY = cT
	cZ = bB
av:
	fY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fY {
		goto aw
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fZ
	if fZ != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	bE = cW
	bF = cX
	bG = cY
	bH = cZ
r:
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bE
	f6 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < f6 {
		goto ax
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = f7
	if f7 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
ax:
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bG
	f8 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < f8 {
		goto ay
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = f9
	if f9 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
ay:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bF
	ga = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < ga {
		goto az
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = gb
	if gb != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bH
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c3
	gc = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[111])))
	c4 = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[113])))
	lB = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, lA, c4, lB)
	a = m.M
	if aC == c3 {
		goto bX
	}
	gd = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gd {
		c6 = aC
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = gd + 1
	c6 = aC
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c6
	gg = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[111])))
	c7 = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[114])))
	lG = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, lF, c7, lG)
	a = m.M
	if aD == 0 {
		goto bY
	}
	gh = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gh {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = gh + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aD
	N = aD
b0:
	lK = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[115])))
	lL = *(*int32)(unsafe.Add(a, uint32(N)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(lL)+72))
	if gl == 0 {
		goto b1
	}
	lM = m.T0[gl].(func(*base.Module, int32, int32) int32)(m, N, gk)
	a = m.M
	n = lM
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = n
	aE = 645
	if n == 0 {
		dS = aE
		goto s
	}
	gm = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gm {
		goto aB
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gn
	if gn != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	lO = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[116])))
	lP = m.G5
	if aF != lP {
		goto b3
	}
	lQ = m.G5
	if n != lQ {
		goto f
	}
	aG = 1
g:
	gs = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gs {
		goto aC
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gt
	if gt != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aC:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = db
	if aG == db {
		goto t
	}
	l4 = m.G9
	if j == l4 {
		goto aD
	}
	l5 = m.G10
	if j == l5 {
		goto aD
	}
	l6 = m.G5
	if j != l6 {
		goto b4
	}
aD:
	l7 = m.G9
	gw = base.B2i32(j == l7)
b5:
	if gw == 0 {
		goto t
	}
	l8 = m.G9
	if k == l8 {
		goto aE
	}
	l9 = m.G10
	if k == l9 {
		goto aE
	}
	ma = m.G5
	if k != ma {
		goto b6
	}
aE:
	mb = m.G9
	gz = base.B2i32(k == mb)
b7:
	if gz == 0 {
		goto t
	}
	gA = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[111])))
	dc = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[114])))
	md = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, mc, dc, md)
	a = m.M
	if aH == 0 {
		goto b8
	}
	gB = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gB {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = gB + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aH
	O = aH
ca:
	mh = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[117])))
	mi = *(*int32)(unsafe.Add(a, uint32(O)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(mi)+72))
	if gF == 0 {
		goto cb
	}
	mj = m.T0[gF].(func(*base.Module, int32, int32) int32)(m, O, gE)
	a = m.M
	P = mj
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = P
	gG = 646
	de = 0
	if P == de {
		cb = de
		cc = gG
		goto h
	}
	gH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gH {
		goto aF
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gI
	if gI != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aF:
	ml = *(*int32)(unsafe.Add(a, uint32(c)+12))
	df = Fn9645(m, ml, P, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = df
	if df == 0 {
		cb = de
		cc = gG
		goto h
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gJ {
		goto aG
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gK
	if gK != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aG:
	dg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = df
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	gL = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < gL {
		goto aH
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = gM
	if gM != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
t:
	mm = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[118])))
	gN = m.Env.PySequence_Contains(m, fg, mn)
	a = m.M
	if 0 <= gN {
		goto cd
	}
	e = c
	f = db
	g = 648
a:
	dU = 0
	ah = e
	ai = f
	aj = dU
	ak = dU
	al = g
	am = dU
d:
	jU = 0
	dV = ah
	dW = o
	an = ai
	dX = jU
	dY = aj
	ao = ak
	dZ = al
	d0 = jU
	ap = am
aI:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if cf == 0 {
		goto u
	}
	jV = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < jV {
		goto u
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = jW
	if jW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
u:
	if ao == 0 {
		goto v
	}
	jX = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < jX {
		goto v
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = jY
	if jY != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
v:
	if an == 0 {
		goto w
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < jZ {
		goto w
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = j0
	if j0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
w:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cg == 0 {
		goto x
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < j1 {
		goto x
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = j2
	if j2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
x:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if ch == 0 {
		goto y
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < j3 {
		goto y
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = j4
	if j4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
y:
	if ap == 0 {
		goto z
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < j5 {
		goto z
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = j6
	if j6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
z:
	j7 = m.G1
	Fn9652(m, j7+60527, dZ, j7+2501)
	a = m.M
	ci = dV
	cj = dW
	a2 = dX
	a3 = dY
	j8 = 0
	a4 = d0
ce:
	if a4 == 0 {
		goto A
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < j9 {
		goto A
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ka
	if ka != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
A:
	if a2 == 0 {
		goto B
	}
	kb = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < kb {
		goto B
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = kc
	if kc != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
B:
	if a3 == 0 {
		goto C
	}
	kd = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < kd {
		goto C
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = ke
	if ke != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
C:
	kf = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < kf {
		goto aJ
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = kg
	if kg != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
aJ:
	kh = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < kh {
		goto aK
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = ki
	if ki != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
aK:
	d1 = 0
cf:
	ck = *(*int32)(unsafe.Add(a, uint32(b+128+d1)))
	if ck == 0 {
		goto D
	}
	kj = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < kj {
		goto D
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = kk
	if kk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
D:
	kl = d1 + 4
	if kl != 40 {
		d1 = kl
		goto cf
	}
	km = j8
	goto bI
i:
	ff = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ff
	o = bq
	ar = br
	as = bs
	at = bt
	cK = bu
	cL = bv
	j = bw
	cM = bx
	k = ff
	goto p
ah:
	switch l2 {
	case 0:
		goto cg
	case 1:
		goto aL
	case 2:
		goto aM
	case 3:
		goto aN
	case 4:
		goto aO
	case 5:
		goto aP
	case 6:
		goto aQ
	case 7:
		goto aR
	case 8:
		goto ch
	default:
		goto bC
	}
aj:
	kp = m.G1
	kq = Fn9778(m, l3, l1+l2<<2, b+80, b+128, l2, cn, kp+60536)
	a = m.M
	if kq < 0 {
		cI = cm
		goto ai
	}
	kr = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if kr != 0 {
		goto ci
	}
	ks = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[119])))
	ea = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < ea {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = ea + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cw
ci:
	eb = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if eb != 0 {
		a7 = eb
		goto ck
	}
	kt = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[120])))
	ec = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ec {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = ec + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a6
	a7 = a6
ck:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ed != 0 {
		a8 = ed
		goto cm
	}
	ku = m.G5
	ee = *(*int32)(unsafe.Add(a, uint32(ku)))
	if 1073741823 < ee {
		goto cn
	}
	kv = m.G5
	*(*int32)(unsafe.Add(a, uint32(kv))) = ee + 1
cn:
	ef = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ef
	a8 = ef
cm:
	eg = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if eg != 0 {
		a9 = eg
		goto co
	}
	kw = m.G5
	eh = *(*int32)(unsafe.Add(a, uint32(kw)))
	if 1073741823 < eh {
		goto cp
	}
	kx = m.G5
	*(*int32)(unsafe.Add(a, uint32(kx))) = eh + 1
cp:
	ei = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ei
	a9 = ei
co:
	ej = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ej != 0 {
		ba = ej
		goto cq
	}
	ky = m.G5
	ek = *(*int32)(unsafe.Add(a, uint32(ky)))
	if 1073741823 < ek {
		goto cr
	}
	kz = m.G5
	*(*int32)(unsafe.Add(a, uint32(kz))) = ek + 1
cr:
	el = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = el
	ba = el
cq:
	em = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if em != 0 {
		bb = em
		goto cs
	}
	kA = m.G5
	en = *(*int32)(unsafe.Add(a, uint32(kA)))
	if 1073741823 < en {
		goto ct
	}
	kB = m.G5
	*(*int32)(unsafe.Add(a, uint32(kB))) = en + 1
ct:
	eo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eo
	bb = eo
cs:
	ep = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ep != 0 {
		bc = ep
		goto cu
	}
	kC = m.G5
	eq = *(*int32)(unsafe.Add(a, uint32(kC)))
	if 1073741823 < eq {
		goto cv
	}
	kD = m.G5
	*(*int32)(unsafe.Add(a, uint32(kD))) = eq + 1
cv:
	er = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = er
	bc = er
cu:
	es = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if es != 0 {
		bd = es
		goto cw
	}
	kE = m.G9
	et = *(*int32)(unsafe.Add(a, uint32(kE)))
	if 1073741823 < et {
		goto cx
	}
	kF = m.G9
	*(*int32)(unsafe.Add(a, uint32(kF))) = et + 1
cx:
	eu = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eu
	bd = eu
cw:
	ev = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ev != 0 {
		be = ev
		goto cy
	}
	kG = m.G5
	ew = *(*int32)(unsafe.Add(a, uint32(kG)))
	if 1073741823 < ew {
		goto cz
	}
	kH = m.G5
	*(*int32)(unsafe.Add(a, uint32(kH))) = ew + 1
cz:
	ex = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ex
	be = ex
cy:
	ey = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ey != 0 {
		o = a8
		ar = bb
		as = ba
		at = bc
		cK = a7
		cL = a9
		j = bd
		cM = be
		k = ey
		goto p
	}
	kI = m.G9
	ez = *(*int32)(unsafe.Add(a, uint32(kI)))
	if 1073741823 < ez {
		bq = a8
		br = bb
		bs = ba
		bt = bc
		bu = a7
		bv = a9
		bw = bd
		bx = be
		goto i
	}
	kJ = m.G9
	*(*int32)(unsafe.Add(a, uint32(kJ))) = ez + 1
	bq = a8
	br = bb
	bs = ba
	bt = bc
	bu = a7
	bv = a9
	bw = bd
	bx = be
	goto i
ak:
	cv = *(*int32)(unsafe.Add(a, uint32(l1)))
	d9 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < d9 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = d9 + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cv
	goto aj
al:
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < d8 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = d8 + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cu
	goto ak
am:
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d7 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < d7 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = d7 + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ct
	goto al
an:
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d6 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < d6 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = d6 + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cs
	goto am
ao:
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d5 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < d5 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = d5 + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cr
	goto an
ap:
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	d4 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < d4 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = d4 + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cq
	goto ao
aq:
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	d3 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < d3 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = d3 + 1
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cp
	goto ap
bB:
	co = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	d2 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < d2 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = d2 + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = co
	goto aq
E:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cH
	eK = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if eK != 0 {
		bg = eK
		goto cI
	}
	kL = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[120])))
	eL = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eL {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = eL + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bf
	bg = bf
cI:
	eM = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if eM != 0 {
		bh = eM
		goto cK
	}
	kM = m.G5
	eN = *(*int32)(unsafe.Add(a, uint32(kM)))
	if 1073741823 < eN {
		goto cL
	}
	kN = m.G5
	*(*int32)(unsafe.Add(a, uint32(kN))) = eN + 1
cL:
	eO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eO
	bh = eO
cK:
	eP = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if eP != 0 {
		bi = eP
		goto cM
	}
	kO = m.G5
	eQ = *(*int32)(unsafe.Add(a, uint32(kO)))
	if 1073741823 < eQ {
		goto cN
	}
	kP = m.G5
	*(*int32)(unsafe.Add(a, uint32(kP))) = eQ + 1
cN:
	eR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eR
	bi = eR
cM:
	eS = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if eS != 0 {
		bj = eS
		goto cO
	}
	kQ = m.G5
	eT = *(*int32)(unsafe.Add(a, uint32(kQ)))
	if 1073741823 < eT {
		goto cP
	}
	kR = m.G5
	*(*int32)(unsafe.Add(a, uint32(kR))) = eT + 1
cP:
	eU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eU
	bj = eU
cO:
	eV = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if eV != 0 {
		bk = eV
		goto cQ
	}
	kS = m.G5
	eW = *(*int32)(unsafe.Add(a, uint32(kS)))
	if 1073741823 < eW {
		goto cR
	}
	kT = m.G5
	*(*int32)(unsafe.Add(a, uint32(kT))) = eW + 1
cR:
	eX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eX
	bk = eX
cQ:
	eY = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if eY != 0 {
		bl = eY
		goto cS
	}
	kU = m.G5
	eZ = *(*int32)(unsafe.Add(a, uint32(kU)))
	if 1073741823 < eZ {
		goto cT
	}
	kV = m.G5
	*(*int32)(unsafe.Add(a, uint32(kV))) = eZ + 1
cT:
	e0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = e0
	bl = e0
cS:
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if e1 != 0 {
		bm = e1
		goto cU
	}
	kW = m.G9
	e2 = *(*int32)(unsafe.Add(a, uint32(kW)))
	if 1073741823 < e2 {
		goto cV
	}
	kX = m.G9
	*(*int32)(unsafe.Add(a, uint32(kX))) = e2 + 1
cV:
	e3 = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e3
	bm = e3
cU:
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if e4 != 0 {
		bn = e4
		goto cW
	}
	kY = m.G5
	e5 = *(*int32)(unsafe.Add(a, uint32(kY)))
	if 1073741823 < e5 {
		goto cX
	}
	kZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(kZ))) = e5 + 1
cX:
	e6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e6
	bn = e6
cW:
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if e7 != 0 {
		o = bh
		ar = bk
		as = bj
		at = bl
		cK = bg
		cL = bi
		j = bm
		cM = bn
		k = e7
		goto p
	}
	k0 = m.G9
	e8 = *(*int32)(unsafe.Add(a, uint32(k0)))
	if 1073741823 < e8 {
		bq = bh
		br = bk
		bs = bj
		bt = bl
		bu = bg
		bv = bi
		bw = bm
		bx = bn
		goto i
	}
	k1 = m.G9
	*(*int32)(unsafe.Add(a, uint32(k1))) = e8 + 1
	bq = bh
	br = bk
	bs = bj
	bt = bl
	bu = bg
	bv = bi
	bw = bm
	bx = bn
	goto i
aS:
	*(*int32)(unsafe.Add(a, uint32(cG))) = eJ + 1
	cH = cG
	goto E
cg:
	kK = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[119])))
	eI = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < eI {
		cH = cF
		goto E
	}
	eJ = eI
	cG = cF
	goto aS
aL:
	cE = *(*int32)(unsafe.Add(a, uint32(l1)))
	eH = *(*int32)(unsafe.Add(a, uint32(cE)))
	if eH < 1073741824 {
		eJ = eH
		cG = cE
		goto aS
	}
	cH = cE
	goto E
aM:
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < eG {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = eG + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cD
	goto aL
aN:
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < eF {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = eF + 1
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cC
	goto aM
aO:
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eE = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < eE {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = eE + 1
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cB
	goto aN
aP:
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	eD = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < eD {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = eD + 1
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cA
	goto aO
aQ:
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	eC = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < eC {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = eC + 1
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cz
	goto aP
aR:
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	eB = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < eB {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = eB + 1
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cy
	goto aQ
ch:
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	eA = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < eA {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = eA + 1
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cx
	goto aR
bD:
	e9 = aq + 5883
	goto bE
bF:
	fa = 0
	goto bG
ar:
	k8 = *(*int32)(unsafe.Add(a, uint32(by)+152))
	fl = m.T0[k8].(func(*base.Module, int32, int32) int32)(m, by, 0)
	a = m.M
	if fl != 0 {
		c = fl
		goto bJ
	}
	fm = 612
	fn = 0
	fo = m.G5
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < fp {
		e = fo
		f = fn
		g = fm
		goto a
	}
	fq = m.G5
	*(*int32)(unsafe.Add(a, uint32(fq))) = fp + 1
	e = fq
	f = fn
	g = fm
	goto a
aT:
	e = c
	f = 0
	g = 639
	goto a
bO:
	fx = m.Env.PyErr_Occurred(m)
	a = m.M
	if fx == 0 {
		goto c5
	}
	lb = m.G16
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	ld = m.Env.PyErr_GivenExceptionMatches(m, fx, lc)
	a = m.M
	if ld == 0 {
		goto aT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c5:
	fy = Fn9665(m, cO)
	a = m.M
	if fy == 0 {
		goto aT
	}
	q = fy
	goto as
bP:
	cP = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	fz = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < fz {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = fz + 1
c6:
	fA = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < fA {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = fA + 1
c7:
	fB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fB {
		goto aU
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fC
	if fC != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aU:
	fD = b + 80
	av = cP
	X = cQ
	fE = 4
	goto bQ
j:
	jS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jS {
		goto aV
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = jT
	if jT != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aV:
	dT = 0
	n6 = Fn9820(m)
	a = m.M
	if n6 == dT {
		goto c8
	}
	ah = c
	ai = K
	aj = 0
	ak = a1
	al = C
	am = dT
	goto d
bS:
	i = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if i == 0 {
		e = c
		f = bz
		g = C
		goto a
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f0 {
		goto aW
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = f1
	if f1 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aW:
	f2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = f2
	lt = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(i)+4))
	az = *(*int32)(unsafe.Add(a, uint32(lu)+112))
	K = m.T0[az].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if K != 0 {
		goto c9
	}
	cd = lt + 21920
	ce = 0
	a1 = f2
	goto j
da:
	bC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fU = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fU {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = fU + 1
db:
	bD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	fV = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < fV {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = fV + 1
dc:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ax
	fW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fW {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = fW + 1
dd:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ay
	fX = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fX {
		cW = bC
		cX = ax
		cY = bD
		cZ = ay
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = fX + 1
	cW = bC
	cX = ax
	cY = bD
	cZ = ay
	goto av
au:
	if aw < 5 {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 4
	lm = m.G1
	ln = m.G22
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	lp = m.Env.PyErr_Format(m, lo, lm+104371, b+32)
	a = m.M
	e = c
	f = bz
	g = C
	goto a
bR:
	fR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fR == 4 {
		goto da
	}
	aw = fR
	goto au
de:
	cV = 0
	if aw < cV {
		e = c
		f = cV
		g = C
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aw
	fS = m.G1
	if aw == 1 {
		goto df
	}
	fT = 21920
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fS + fT
	lq = m.G22
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	ls = m.Env.PyErr_Format(m, lr, fS+45284, b+48)
	a = m.M
	e = c
	f = cV
	g = C
	goto a
df:
	fT = 104833
	goto dg
c9:
	lv = m.G1
	L = m.T0[az].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if L == 0 {
		cd = lv + 104833
		ce = 1
		a1 = 0
		goto j
	}
	lw = m.G1
	aA = m.T0[az].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if aA == 0 {
		cd = lw + 21920
		ce = 2
		a1 = L
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aA
	lx = m.G1
	aB = m.T0[az].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if aB == 0 {
		cd = lx + 21920
		ce = 3
		a1 = L
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aB
	f3 = 0
	ly = m.T0[az].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	lz = Fn9819(m, ly, 4)
	a = m.M
	if lz < f3 {
		ah = c
		ai = K
		aj = f3
		ak = L
		al = C
		am = i
		goto d
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < f4 {
		bE = K
		bF = aA
		bG = L
		bH = aB
		goto r
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = f5
	if f5 != 0 {
		bE = K
		bF = aA
		bG = L
		bH = aB
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	bE = K
	bF = aA
	bG = L
	bH = aB
	goto r
bX:
	ge = m.Env.PyErr_Occurred(m)
	a = m.M
	if ge == 0 {
		goto aX
	}
	lC = m.G16
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	lE = m.Env.PyErr_GivenExceptionMatches(m, ge, lD)
	a = m.M
	if lE != 0 {
		goto dh
	}
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gf
	e = c
	f = gf
	g = 641
	goto a
aX:
	c5 = Fn9665(m, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c5
	if c5 != 0 {
		c6 = c5
		goto aA
	}
	e = c
	f = 0
	g = 641
	goto a
dh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aX
bY:
	gi = m.Env.PyErr_Occurred(m)
	a = m.M
	if gi == 0 {
		goto aY
	}
	lH = m.G16
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	lJ = m.Env.PyErr_GivenExceptionMatches(m, gi, lI)
	a = m.M
	if lJ != 0 {
		goto di
	}
	gj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gj
	e = c
	f = gj
	g = 645
	goto a
aY:
	c8 = Fn9665(m, c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c8
	if c8 != 0 {
		N = c8
		goto b0
	}
	e = c
	f = 0
	g = 645
	goto a
di:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aY
b1:
	lN = m.Env.PyObject_GetAttr(m, N, gk)
	a = m.M
	n = lN
	goto b2
s:
	e = c
	f = 0
	g = dS
	goto a
dj:
	lZ = m.Env.PyUnicode_Equal(m, n, aF)
	a = m.M
	aG = base.B2i32(lZ != 0)
	goto g
f:
	r = m.Env.PyObject_RichCompare(m, n, aF, int32(2))
	a = m.M
	if r == 0 {
		dS = aE
		goto s
	}
	lU = m.G9
	if r == lU {
		goto aZ
	}
	lV = m.G10
	if r == lV {
		goto aZ
	}
	lW = m.G5
	if r != lW {
		goto dk
	}
aZ:
	lX = m.G9
	da = base.B2i32(r == lX)
dl:
	gp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gp {
		goto a0
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gq
	if gq != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
a0:
	gr = 0
	if da < gr {
		e = c
		f = gr
		g = aE
		goto a
	}
	aG = da
	goto g
b3:
	c9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	lR = m.G29
	if c9 == lR {
		goto f
	}
	lS = m.G28
	if c9 != lS {
		goto dm
	}
	if n != aF {
		goto f
	}
	aG = 1
	goto g
dm:
	lT = m.G27
	if c9 != lT {
		goto f
	}
	if n != aF {
		goto dj
	}
	aG = 1
	goto g
dk:
	lY = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	da = lY
	goto dl
h:
	dR = 0
	ah = c
	ai = dR
	aj = dR
	ak = cb
	al = cc
	am = dR
	goto d
b4:
	gu = 0
	gv = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if gv < gu {
		cb = gu
		cc = aE
		goto h
	}
	gw = gv
	goto b5
b6:
	gx = 0
	gy = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if gy < gx {
		cb = gx
		cc = aE
		goto h
	}
	gz = gy
	goto b7
b8:
	gC = m.Env.PyErr_Occurred(m)
	a = m.M
	if gC == 0 {
		goto a1
	}
	me = m.G16
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	mg = m.Env.PyErr_GivenExceptionMatches(m, gC, mf)
	a = m.M
	if mg != 0 {
		goto dn
	}
	gD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gD
	e = c
	f = gD
	g = 646
	goto a
a1:
	dd = Fn9665(m, dc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dd
	if dd != 0 {
		O = dd
		goto ca
	}
	e = c
	f = 0
	g = 646
	goto a
dn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a1
cb:
	mk = m.Env.PyObject_GetAttr(m, O, gE)
	a = m.M
	P = mk
	goto cc
cd:
	if gN == 0 {
		goto do
	}
	R = o
F:
	mA = m.G5
	hc = *(*int32)(unsafe.Add(a, uint32(mA)))
	if 1073741823 < hc {
		goto dp
	}
	mB = m.G5
	*(*int32)(unsafe.Add(a, uint32(mB))) = hc + 1
dp:
	mC = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = mC
	hd = 0
	aK = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[121])))
	mE = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[122])))
	mF = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[111])))
	mG = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[123])))
	aL = Fn9647(m, aK+831324, hd, mD, c, mE, mF, mG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aL
	if aL != 0 {
		goto dq
	}
	aM = 0
	dV = c
	dW = R
	an = hd
	dX = aM
	dY = aM
	ao = aM
	dZ = 652
	d0 = aM
	ap = aM
	goto aI
do:
	gO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gO
	gP = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[111])))
	dh = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[124])))
	mp = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, mo, dh, mp)
	a = m.M
	if aI == gO {
		goto dr
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gQ {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = gQ + 1
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aI
	Q = aI
dt:
	mt = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[125])))
	mu = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(mu)+72))
	if gU == 0 {
		goto du
	}
	mv = m.T0[gU].(func(*base.Module, int32, int32) int32)(m, Q, gT)
	a = m.M
	s = mv
dv:
	gV = 649
	if s == 0 {
		dS = gV
		goto s
	}
	gW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gW {
		goto a2
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gX
	if gX != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a2:
	gY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = gY
	mx = *(*int32)(unsafe.Add(a, uint32(s)+4))
	my = m.G21
	if mx == my {
		goto dw
	}
	aJ = s
	Y = gY
	g3 = b + 84
	g4 = -2147483647
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Y
	mz = Fn9646(m, aJ, g3, g4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = mz
	if Y == 0 {
		goto G
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < g5 {
		goto G
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = g6
	if g6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
G:
	g7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < g8 {
		goto a3
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = g9
	if g9 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
a3:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bJ != 0 {
		goto dy
	}
	dk = 0
	ah = c
	ai = dk
	aj = g7
	ak = dk
	al = gV
	am = dk
	goto d
dr:
	gR = m.Env.PyErr_Occurred(m)
	a = m.M
	if gR == 0 {
		goto a4
	}
	mq = m.G16
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	ms = m.Env.PyErr_GivenExceptionMatches(m, gR, mr)
	a = m.M
	if ms != 0 {
		goto dz
	}
	gS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = gS
	e = c
	f = gS
	g = 649
	goto a
a4:
	di = Fn9665(m, dh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = di
	if di != 0 {
		Q = di
		goto dt
	}
	e = c
	f = 0
	g = 649
	goto a
dz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a4
du:
	mw = m.Env.PyObject_GetAttr(m, Q, gT)
	a = m.M
	s = mw
	goto dv
dw:
	bI = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bI
	dj = *(*int32)(unsafe.Add(a, uint32(s)+8))
	gZ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gZ {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = gZ + 1
dA:
	g0 = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < g0 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = g0 + 1
dB:
	g1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < g1 {
		goto a5
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = g2
	if g2 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a5:
	aJ = dj
	Y = bI
	g3 = b + 80
	g4 = 2
	goto dx
dy:
	ha = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ha {
		R = bJ
		goto F
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hb
	if hb != 0 {
		R = bJ
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	R = bJ
	goto F
dq:
	he = b + 80 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	bK = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	mH = *(*int32)(unsafe.Add(a, uint32(bK)+92))
	dl = mH
dC:
	S = *(*int32)(unsafe.Add(a, uint32(dl)))
	if S == 0 {
		goto dD
	}
	mI = m.G5
	if S != mI {
		goto dE
	}
dD:
	hf = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	if hf != 0 {
		dl = hf
		goto dC
	}
	dm = 0
	do = dm
	t = dm
	u = dm
dF:
	hi = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[111])))
	dp = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[124])))
	mL = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, mK, dp, mL)
	a = m.M
	if aN == 0 {
		goto dG
	}
	hj = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hj {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = hj + 1
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aN
	T = aN
dI:
	mP = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[126])))
	mQ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	hm = *(*int32)(unsafe.Add(a, uint32(mQ)+72))
	if hm == 0 {
		goto dJ
	}
	mR = m.T0[hm].(func(*base.Module, int32, int32) int32)(m, T, hl)
	a = m.M
	p = mR
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = p
	if p != 0 {
		goto dL
	}
	dt = 0
a6:
	hE = 0
	F = dt
	G = hE
	H = hE
	I = 657
k:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if b1 == 0 {
		goto H
	}
	iP = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < iP {
		goto H
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = iQ
	if iQ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
H:
	iR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = iR
	if F == iR {
		aS = G
		aT = H
		aU = I
		goto l
	}
	iS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < iS {
		aS = G
		aT = H
		aU = I
		goto l
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = iT
	if iT != 0 {
		aS = G
		aT = H
		aU = I
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	aS = G
	aT = H
	aU = I
l:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if b2 == 0 {
		goto I
	}
	iV = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < iV {
		goto I
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = iW
	if iW != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
I:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if b3 == 0 {
		goto J
	}
	iX = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < iX {
		goto J
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = iY
	if iY != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
J:
	iZ = m.G1
	Fn9652(m, iZ+60527, aU, iZ+2501)
	a = m.M
	Fn9653(m, bK, b+184, b+188, b+180)
	a = m.M
	nn = *(*int32)(unsafe.Add(a, uint32(c)+16))
	no = m.G5
	if nn == no {
		goto e
	}
	i0 = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[111])))
	dE = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[114])))
	nq = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	aV = m.Env.X_PyDict_GetItem_KnownHash(m, np, dE, nq)
	a = m.M
	if aV == 0 {
		goto dM
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < i1 {
		y = aV
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = i1 + 1
	y = aV
a7:
	nu = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[115])))
	nv = *(*int32)(unsafe.Add(a, uint32(y)+4))
	i5 = *(*int32)(unsafe.Add(a, uint32(nv)+72))
	if i5 == 0 {
		goto dN
	}
	nw = m.T0[i5].(func(*base.Module, int32, int32) int32)(m, y, i4)
	a = m.M
	l = nw
dO:
	aW = 670
	if l != 0 {
		goto dP
	}
	dK = 0
	dL = y
	dM = aW
a8:
	dN = dK
	dO = dL
	dP = dM
	dQ = 0
a9:
	jL = *(*int32)(unsafe.Add(a, uint32(bK)+92))
	ca = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = do
	if ca == 0 {
		goto K
	}
	jM = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < jM {
		goto K
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = jN
	if jN != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
K:
	if t == 0 {
		goto L
	}
	jO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < jO {
		goto L
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = jP
	if jP != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
L:
	if u == 0 {
		goto M
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < jQ {
		goto M
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jR
	if jR != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
M:
	dV = c
	dW = R
	an = dN
	dX = aS
	dY = aT
	ao = dO
	dZ = dP
	d0 = aL
	ap = dQ
	goto aI
dE:
	hg = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hg {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = hg + 1
dQ:
	dn = *(*int32)(unsafe.Add(a, uint32(S)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < hh {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = hh + 1
dR:
	mJ = m.Env.PyException_GetTraceback(m, S)
	a = m.M
	do = S
	t = dn
	u = mJ
	goto dF
ba:
	iU = 0
	aS = iU
	aT = iU
	aU = 657
	goto l
dG:
	hk = m.Env.PyErr_Occurred(m)
	a = m.M
	if hk == 0 {
		goto dS
	}
	mM = m.G16
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	mO = m.Env.PyErr_GivenExceptionMatches(m, hk, mN)
	a = m.M
	if mO == 0 {
		goto ba
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dS:
	dq = Fn9665(m, dp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dq
	if dq == 0 {
		goto ba
	}
	T = dq
	goto dI
dJ:
	mS = m.Env.PyObject_GetAttr(m, T, hl)
	a = m.M
	p = mS
	goto dK
dT:
	bM = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	mX = *(*int32)(unsafe.Add(a, uint32(bM)+92))
	du = mX
dU:
	V = *(*int32)(unsafe.Add(a, uint32(du)))
	if V == 0 {
		goto dV
	}
	mY = m.G5
	if V != mY {
		goto dW
	}
dV:
	hF = *(*int32)(unsafe.Add(a, uint32(du)+4))
	if hF != 0 {
		du = hF
		goto dU
	}
	dv = 0
	dx = dv
	v = dv
	w = dv
dX:
	m0 = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[127])))
	m2 = m.Env.PyObject_GetOptionalAttr(m, h, m1, b+80)
	a = m.M
	if m2 != 0 {
		goto dY
	}
	hI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hI {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = hI + 1
dZ:
	x = h
d0:
	m3 = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[128])))
	m5 = m.Env.PyObject_GetOptionalAttr(m, x, m4, b+80)
	a = m.M
	if m5 != 0 {
		goto d1
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hJ {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = hJ + 1
d2:
	Z = x
d3:
	hK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hK {
		goto bb
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hL
	if hL != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bb:
	hM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = hM
	m6 = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[115])))
	hO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m7 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	hP = *(*int32)(unsafe.Add(a, uint32(m7)+76))
	if hP == hM {
		goto d4
	}
	m8 = m.T0[hP].(func(*base.Module, int32, int32, int32) int32)(m, Z, hN, hO)
	a = m.M
	hQ = m8
d5:
	if hQ < 0 {
		goto d6
	}
	hR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = hR
	hS = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[111])))
	dA = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[129])))
	nb = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, na, dA, nb)
	a = m.M
	if aO == hR {
		goto d7
	}
	hT = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < hT {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = hT + 1
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aO
	E = aO
d9:
	nf = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ng = m.G21
	if nf == ng {
		goto ea
	}
	aP = E
	h1 = 0
	h2 = -2147483644
	h3 = he
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h1
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	nh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = nh
	ni = Fn9646(m, aP, h3, h2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ni
	bR = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bR == 0 {
		goto N
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < h4 {
		goto N
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = h5
	if h5 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	h6 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < h6 {
		goto bc
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = h7
	if h7 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bc:
	h8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if h9 == h8 {
		goto bd
	}
	ia = *(*int32)(unsafe.Add(a, uint32(bM)+92))
	bS = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = dx
	ib = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ib
	if bS == ib {
		goto O
	}
	ic = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ic {
		goto O
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = id
	if id != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
O:
	if v == 0 {
		goto P
	}
	ie = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ie {
		goto P
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ig
	if ig != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
P:
	if w == 0 {
		goto Q
	}
	ih = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ih {
		goto Q
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ii
	if ii != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Q:
	ij = *(*int32)(unsafe.Add(a, uint32(bK)+92))
	bT = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = do
	if bT == 0 {
		goto R
	}
	ik = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ik {
		goto R
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = il
	if il != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
R:
	if t == 0 {
		goto S
	}
	im = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < im {
		goto S
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = in
	if in != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
S:
	if u == 0 {
		goto T
	}
	io = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < io {
		goto T
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ip
	if ip != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
T:
	ci = c
	cj = R
	a2 = h
	a3 = Z
	j8 = h9
	a4 = aL
	goto ce
dL:
	hn = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hn {
		goto be
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ho
	if ho != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
be:
	mT = *(*int32)(unsafe.Add(a, uint32(p)+4))
	mU = m.G21
	if mT == mU {
		goto ec
	}
	U = 0
	ht = p
	hu = he
	hv = -2147483646
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
	mV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fg
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mV
	mW = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = D
	if D == 0 {
		dt = U
		goto a6
	}
	hw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hw {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = hw + 1
ee:
	h = m.Env.PyObject_Vectorcall(m, ht, hu, hv, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = h
	if U == 0 {
		goto U
	}
	hx = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hx {
		goto U
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hy
	if hy != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
U:
	hz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hz {
		goto bf
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hA
	if hA != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bf:
	hB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = hB
	ds = *(*int32)(unsafe.Add(a, uint32(b)+184))
	hC = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < hC {
		goto bg
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = hD
	if hD != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	if h != 0 {
		goto dT
	}
	dt = hB
	goto a6
ec:
	bL = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(p)+12))
	hp = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < hp {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = hp + 1
ef:
	hq = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hq {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = hq + 1
eg:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bL
	hr = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hr {
		goto bh
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hs
	if hs != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bh:
	U = dr
	ht = bL
	hu = b + 80
	hv = 3
	goto ed
dW:
	hG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hG {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = hG + 1
eh:
	dw = *(*int32)(unsafe.Add(a, uint32(V)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < hH {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = hH + 1
ei:
	mZ = m.Env.PyException_GetTraceback(m, V)
	a = m.M
	dx = V
	v = dw
	w = mZ
	goto dX
V:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bU == 0 {
		goto W
	}
	iq = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < iq {
		goto W
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = ir
	if ir != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
W:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bV == 0 {
		goto X
	}
	is = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < is {
		goto X
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = it
	if it != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
X:
	iu = m.G1
	Fn9652(m, iu+60527, dC, iu+2501)
	a = m.M
	Fn9653(m, bM, b+180, b+188, b+184)
	a = m.M
	iv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < iv {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = iv + 1
ej:
	iw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iw
	nj = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	bW = m.Env.PyObject_VectorcallMethod(m, nk, b+80, int32(-2147483647), iw)
	a = m.M
	ix = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ix {
		goto bi
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = iy
	if iy != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bi:
	if bW != 0 {
		goto ek
	}
	aQ = 666
el:
	iI = *(*int32)(unsafe.Add(a, uint32(bM)+92))
	b0 = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = dx
	if b0 == 0 {
		goto Y
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < iJ {
		goto Y
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = iK
	if iK != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
Y:
	if v == 0 {
		goto Z
	}
	iL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < iL {
		goto Z
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = iM
	if iM != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Z:
	aR = 0
	if w == aR {
		F = aR
		G = h
		H = ab
		I = aQ
		goto k
	}
	iN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < iN {
		F = aR
		G = h
		H = ab
		I = aQ
		goto k
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = iO
	if iO != 0 {
		F = aR
		G = h
		H = ab
		I = aQ
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	F = aR
	G = h
	H = ab
	I = aQ
	goto k
dY:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dy
	if dy != 0 {
		x = dy
		goto d0
	}
	ab = 0
	dC = 661
	goto V
d1:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dz
	if dz != 0 {
		Z = dz
		goto d3
	}
	ab = x
	dC = 662
	goto V
d4:
	m9 = m.Env.PyObject_SetAttr(m, Z, hN, hO)
	a = m.M
	hQ = m9
	goto d5
b:
	ab = Z
	dC = aa
	goto V
bd:
	aa = 664
	goto b
d6:
	bN = 663
	bO = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bO == 0 {
		aa = bN
		goto b
	}
	hV = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hV {
		aa = bN
		goto b
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hW
	if hW != 0 {
		aa = bN
		goto b
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	aa = bN
	goto b
d7:
	hU = m.Env.PyErr_Occurred(m)
	a = m.M
	if hU == 0 {
		goto bj
	}
	nc = m.G16
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	ne = m.Env.PyErr_GivenExceptionMatches(m, hU, nd)
	a = m.M
	if ne != 0 {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	aa = 664
	goto b
bj:
	dB = Fn9665(m, dA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dB
	if dB != 0 {
		E = dB
		goto d9
	}
	goto bd
em:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bj
ea:
	bP = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(E)+8))
	hX = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hX {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = hX + 1
en:
	hY = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hY {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hY + 1
eo:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bQ
	hZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hZ {
		goto bk
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = h0
	if h0 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bk:
	aP = bQ
	h1 = bP
	h2 = 5
	h3 = b + 80
	goto eb
ek:
	iz = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < iz {
		goto bl
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = iA
	if iA != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
bl:
	iB = m.Env.PyThreadState_Get(m)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(b)+184))
	bX = *(*int32)(unsafe.Add(a, uint32(b)+180))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bY == 0 {
		goto bm
	}
	nl = *(*int32)(unsafe.Add(a, uint32(bY)+20))
	if nl == ac {
		goto bm
	}
	nm = m.Env.PyException_SetTraceback(m, bY, ac)
	a = m.M
bm:
	bZ = *(*int32)(unsafe.Add(a, uint32(iB)+88))
	*(*int32)(unsafe.Add(a, uint32(iB)+88)) = bY
	if bZ == 0 {
		goto aa
	}
	iC = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < iC {
		goto aa
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = iD
	if iD != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
aa:
	if bX == 0 {
		goto ab
	}
	iE = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < iE {
		goto ab
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = iF
	if iF != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
ab:
	if ac == 0 {
		goto ac
	}
	iG = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iG {
		goto ac
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = iH
	if iH != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ac:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dD
	aQ = 667
	goto el
c:
	dK = af
	dL = 0
	dM = ag
	goto a8
bn:
	af = 0
	ag = 670
	goto c
bo:
	af = 0
	ag = 671
	goto c
e:
	jE = m.Env.PyThreadState_Get(m)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(b)+180))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if b7 == 0 {
		goto bp
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(b7)+20))
	if n4 == ae {
		goto bp
	}
	n5 = m.Env.PyException_SetTraceback(m, b7, ae)
	a = m.M
bp:
	b8 = *(*int32)(unsafe.Add(a, uint32(jE)+88))
	*(*int32)(unsafe.Add(a, uint32(jE)+88)) = b7
	if b8 == 0 {
		goto ad
	}
	jF = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < jF {
		goto ad
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = jG
	if jG != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
ad:
	if b6 == 0 {
		goto ae
	}
	jH = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < jH {
		goto ae
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = jI
	if jI != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
ae:
	if ae == 0 {
		goto af
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < jJ {
		goto af
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = jK
	if jK != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
af:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b9
	af = b9
	ag = 672
	goto c
dM:
	i2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i2 == 0 {
		goto ep
	}
	nr = m.G16
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	nt = m.Env.PyErr_GivenExceptionMatches(m, i2, ns)
	a = m.M
	if nt == 0 {
		goto bn
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ep:
	i3 = Fn9665(m, dE)
	a = m.M
	if i3 == 0 {
		goto bn
	}
	y = i3
	goto a7
dN:
	nx = m.Env.PyObject_GetAttr(m, y, i4)
	a = m.M
	l = nx
	goto dO
dP:
	i6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < i6 {
		goto bq
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = i7
	if i7 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bq:
	ny = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[116])))
	nz = m.G5
	if aX != nz {
		goto eq
	}
	nA = m.G5
	if l != nA {
		goto m
	}
	aY = 1
n:
	jb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < jb {
		goto br
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = jc
	if jc != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
br:
	if aY == 0 {
		goto bs
	}
	nK = m.G9
	if j == nK {
		goto bt
	}
	nL = m.G10
	if j == nL {
		goto bt
	}
	nM = m.G5
	if j != nM {
		goto er
	}
bt:
	nN = m.G9
	jf = base.B2i32(j == nN)
es:
	if jf == 0 {
		goto bs
	}
	nO = m.G9
	if k == nO {
		goto bu
	}
	nP = m.G10
	if k == nP {
		goto bu
	}
	nQ = m.G5
	if k != nQ {
		goto et
	}
bu:
	nR = m.G9
	jh = base.B2i32(k == nR)
eu:
	if jh != 0 {
		goto e
	}
bs:
	ji = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[111])))
	dH = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[114])))
	nT = *(*int32)(unsafe.Add(a, uint32(dH)+12))
	aZ = m.Env.X_PyDict_GetItem_KnownHash(m, nS, dH, nT)
	a = m.M
	if aZ == 0 {
		goto ev
	}
	jj = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < jj {
		A = aZ
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = jj + 1
	A = aZ
bv:
	nX = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[132])))
	nY = *(*int32)(unsafe.Add(a, uint32(A)+4))
	jn = *(*int32)(unsafe.Add(a, uint32(nY)+72))
	if jn == 0 {
		goto ew
	}
	nZ = m.T0[jn].(func(*base.Module, int32, int32) int32)(m, A, jm)
	a = m.M
	B = nZ
ex:
	jo = 671
	if B != 0 {
		goto ey
	}
	jp = 0
	dN = jp
	dO = jp
	dP = jo
	dQ = A
	goto a9
ez:
	nJ = m.Env.PyUnicode_Equal(m, l, aX)
	a = m.M
	aY = base.B2i32(nJ != 0)
	goto n
m:
	z = m.Env.PyObject_RichCompare(m, l, aX, int32(2))
	a = m.M
	if z == 0 {
		af = l
		ag = aW
		goto c
	}
	nE = m.G9
	if z == nE {
		goto bw
	}
	nF = m.G10
	if z == nF {
		goto bw
	}
	nG = m.G5
	if z != nG {
		goto eA
	}
bw:
	nH = m.G9
	dG = base.B2i32(z == nH)
eB:
	i8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < i8 {
		goto bx
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = i9
	if i9 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bx:
	ja = 0
	if ja <= dG {
		aY = dG
		goto n
	}
	dK = l
	dL = ja
	dM = aW
	goto a8
eq:
	dF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	nB = m.G29
	if dF == nB {
		goto m
	}
	nC = m.G28
	if dF != nC {
		goto eC
	}
	if l != aX {
		goto m
	}
	aY = 1
	goto n
eC:
	nD = m.G27
	if dF != nD {
		goto m
	}
	if l != aX {
		goto ez
	}
	aY = 1
	goto n
eA:
	nI = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	dG = nI
	goto eB
er:
	jd = 0
	je = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if je < jd {
		af = jd
		ag = aW
		goto c
	}
	jf = je
	goto es
et:
	b4 = 0
	jg = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if jg < b4 {
		dN = b4
		dO = b4
		dP = aW
		dQ = b4
		goto a9
	}
	jh = jg
	goto eu
ev:
	jk = m.Env.PyErr_Occurred(m)
	a = m.M
	if jk == 0 {
		goto eD
	}
	nU = m.G16
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	nW = m.Env.PyErr_GivenExceptionMatches(m, jk, nV)
	a = m.M
	if nW == 0 {
		goto bo
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eD:
	jl = Fn9665(m, dH)
	a = m.M
	if jl == 0 {
		goto bo
	}
	A = jl
	goto bv
ew:
	n0 = m.Env.PyObject_GetAttr(m, A, jm)
	a = m.M
	B = n0
	goto ex
ey:
	jq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jq {
		goto by
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jr
	if jr != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
by:
	n1 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	n2 = m.G21
	if n1 == n2 {
		goto eE
	}
	ad = 0
	a0 = B
	jw = -2147483647
	jx = b + 84
eF:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad
	n3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n3
	b5 = Fn9646(m, a0, jx, jw)
	a = m.M
	if ad == 0 {
		goto ag
	}
	jy = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < jy {
		goto ag
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = jz
	if jz != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ag:
	jA = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < jA {
		goto bz
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = jB
	if jB != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bz:
	if b5 != 0 {
		goto eG
	}
	af = 0
	ag = jo
	goto c
eE:
	dI = *(*int32)(unsafe.Add(a, uint32(B)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	js = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < js {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = js + 1
eH:
	jt = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < jt {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = jt + 1
eI:
	ju = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ju {
		goto bA
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = jv
	if jv != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bA:
	ad = dJ
	a0 = dI
	jw = 2
	jx = b + 80
	goto eF
eG:
	jC = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < jC {
		goto e
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = jD
	if jD != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	goto e
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cd
	n7 = m.G1
	n8 = m.G22
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	oa = m.Env.PyErr_Format(m, n9, n7+45284, b+64)
	a = m.M
	ah = c
	ai = K
	aj = 0
	ak = a1
	al = C
	am = dT
	goto d
}
func Fn10069(m *base.Module) int32 {
	a := m.M
	var dH, b, bq, c, br, be, dI, dJ, dK, dL, bs, r, dM, dN, dO, dP int32
	var dQ, dR, dS, bt, e, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, bu int32
	var bv, bf, d3, d4, d5, d6, bw, ai, d7, d8, d9, ea, eb, bx, aj, ec int32
	var ed, ee, ef, eg, by, bz, bg, eh, ei, ej, ek, bA, ak, el, em, en int32
	var eo, ep, bB, al, eq, er, es, et, eu, bC, bD, bh, ev, ew, ex, ey int32
	var bE, bF, bi, ez, eA, eB, eC, bG, am, eD, eE, eF, eG, eH, bH, D int32
	var eI, eJ, eK, eL, eM, eN, bI, an, eO, eP, eQ, eR, eS, bJ, g, eT int32
	var eU, eV, eW, eX, eY, eZ, e0, e1, bK, E, e2, e3, e4, e5, e6, e7 int32
	var bL, n, e8, e9, fa, fb, fc, fd, fe, ff, bM, ao, fg, fh, fi, fj int32
	var fk, bN, F, fl, fm, fn, fo, fp, fq, bO, s, fr, fs, ft, fu, fv int32
	var fw, fx, bP, ap, fy, fz, fA, fB, fC, bQ, aq, fD, fE, fF, fG, fH int32
	var bR, G, fI, fJ, fK, fL, fM, fN, bS, ar, fO, fP, fQ, fR, fS, bT int32
	var as, fT, fU, fV, fW, fX, bU, H, fY, fZ, f0, f1, f2, f3, bV, at int32
	var f4, f5, f6, f7, f8, bW, au, f9, ga, gb, gc, gd, bX, I, ge, gf int32
	var gg, gh, gi, gj, bY, av, gk, gl, gm, gn, gp, bZ, h, gq, gr, gs int32
	var gt, gu, gv, gw, gx, gy, b0, f, gz, gA, gB, gC, gD, gE, gF, gG int32
	var gH, gI, b1, t, gJ, gK, gL, gM, gN, gO, b2, aw, gP, gQ, gR, gS int32
	var gT, b3, J, gU, gV, gW, gX, gY, gZ, b4, K, g0, g1, g2, g3, g4 int32
	var g5, b5, L, g6, g7, g8, g9, ha, hb, b6, i, hc, hd, he, hf, hg int32
	var hh, hi, hj, hk, b7, N, hl, hm, hn, ho, hp, hq, b8, o, hr, hs int32
	var ht, hu, hv, hw, hx, hy, b9, O, hz, hA, hB, hC, hD, hE, ca, P int32
	var hF, hG, hH, hI, hJ, hK, cb, Q, hL, hM, hN, hO, hP, hQ, cc, ax int32
	var hR, hS, hT, hU, hV, cd, u, hW, hX, hY, hZ, h0, h1, h2, ce, ay int32
	var h3, h4, h5, h6, h7, cf, az, h8, h9, ia, ib, ic, cg, R, id, ie int32
	var ig, ih, ii, ij, ch, aA, ik, il, im, in, io, ci, aB, ip, iq, ir int32
	var is, it, cj, v, iu, iv, iw, ix, iy, iz, iA, ck, p, iB, iC, iD int32
	var iE, iF, iG, iH, iI, cl, S, iJ, iK, iL, iM, iN, iO, cm, w, iP int32
	var iQ, iR, iS, iT, iU, iV, cn, aC, iW, iX, iY, iZ, i0, co, aD, i1 int32
	var i2, i3, i4, i5, cp, T, i6, i7, i8, i9, ja, jb, cq, aE, jc, jd int32
	var je, jf, jg, cr, aF, jh, ji, jj, jk, jl, cs, aG, jm, jn, jo, jp int32
	var jq, ct, aH, jr, js, jt, ju, jv, cu, aI, jw, jx, jy, jz, jA, cv int32
	var aJ, jB, jC, jD, jE, jF, cw, aK, jG, jH, jI, jJ, jK, cx, U, jL int32
	var jM, jN, jO, jP, jQ, cy, aL, jR, jS, jT, jU, jV, cz, aM, jW, jX int32
	var jY, jZ, j0, cA, V, j1, j2, j3, j4, j5, j6, cB, W, j7, j8, j9 int32
	var ka, kb, kc, cC, aN, kd, ke, kf, kg, kh, cD, x, ki, kj, cE, kk int32
	var kl, km, kn, cF, j, ko, kp, kq, kr, ks, kt, ku, kv, kw, cG, X int32
	var kx, ky, kz, kA, kB, kC, cH, aO, kD, kE, kF, kG, kH, cI, y, kI int32
	var kJ, kK, kL, kM, kN, kO, cJ, aP, kP, kQ, kR, kS, kT, cK, d, kU int32
	var kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, cL, Y, k7, k8 int32
	var k9, la, lb, lc, cM, Z, ld, le, lf, lg, lh, li, cN, aQ, lj, lk int32
	var ll, lm, ln, cO, aR, lo, lp, lq, lr, ls, cP, aS, lt, lu, lv, lw int32
	var lx, cQ, aT, ly, lz, lA, lB, lC, cR, aU, lD, lE, lF, lG, lH, cS int32
	var aV, lI, lJ, lK, lL, lM, cT, aW, lN, lO, lP, lQ, lR, cU, aX, lS int32
	var lT, lU, lV, lW, cV, aa, lX, lY, lZ, l0, l1, l2, cW, aY, l3, l4 int32
	var l5, l6, l7, cX, aZ, l8, cY, l9, ma, mb, cZ, a0, mc, md, me, mf int32
	var mg, c0, a1, mh, mi, mj, mk, ml, c1, a2, mm, mn, mo, mp, mq, c2 int32
	var a3, mr, ms, mt, mu, mv, c3, ab, mw, mx, my, mz, mA, mB, c4, ac int32
	var mC, mD, mE, mF, mG, mH, c5, z, mI, mJ, mK, mL, mM, mN, mO, c6 int32
	var ad, mP, mQ, mR, mS, mT, mU, c7, A, mV, mW, mX, mY, mZ, m0, m1 int32
	var c8, a4, m2, m3, m4, m5, m6, c9, B, m7, m8, m9, na, nb, nc, nd int32
	var da, q, ne, db, nf, ng, nh, ni, dc, k, nj, nk, nl, nm, nn, no int32
	var np, nq, nr, dd, a5, ns, nt, nu, nv, nw, de, a6, nx, ny, nz, nA int32
	var nB, df, a7, nC, nD, nE, nF, nG, dg, ae, nH, nI, nJ, nK, nL, nM int32
	var dh, af, nN, nO, nP, nQ, nR, di, a8, nS, nT, nU, nV, nW, dj, a9 int32
	var nX, nY, nZ, n0, n1, dk, ag, n2, n3, n4, n5, n6, n7, dl, ah, n8 int32
	var n9, oa, ob, oc, od, dm, dn, bj, oe, of, og, oh, do, ba, oi, oj int32
	var ok, ol, om, dp, dq, bk, on, oo, op, oq, dr, bb, or, os, ot, ou int32
	var ov, ds, dt, bl, ow, ox, oy, oz, du, dv, bm, oA, oB, oC, oD, dw int32
	var C, oE, oF, oG, oH, oI, oJ, oK, dx, bc, oL, oM, oN, oO, oP, dy int32
	var dz, bn, oQ, oR, oS, oT, dA, l, oU, oV, oW, oX, oY, oZ, o0, o1 int32
	var o2, dB, dC, dD, bo, dE, bp, dF, dG, bd int32
	var o3, o4, o5, o6 int64
	dH = m.G0
	b = dH - 544
	m.G0 = b
	bq = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		bd = bq
		goto b
	}
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = br
	be = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[134])))
	dK = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[135])))
	dL = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[136])))
	bs = Fn10095(m, b+492, b+496, dJ, dK, dL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[137]))) = bs
	if bs == br {
		goto a
	}
	r = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[134])))
	dR = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[142])))
	dS = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[143])))
	bt = Fn10095(m, b+488, b+496, dQ, dR, dS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[144]))) = bt
	if bt == 0 {
		goto a
	}
	e = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[134])))
	d1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[151])))
	d2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[152])))
	bu = Fn10095(m, b+484, b+496, d0, d1, d2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[153]))) = bu
	if bu == 0 {
		goto a
	}
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = bv
	bf = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[134])))
	d5 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[135])))
	d6 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[155])))
	bw = Fn10095(m, b+480, b+496, d4, d5, d6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[156]))) = bw
	if bw == bv {
		goto a
	}
	ai = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[134])))
	ea = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[159])))
	eb = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[160])))
	bx = Fn10095(m, b+476, b+496, d9, ea, eb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[161]))) = bx
	if bx == 0 {
		goto a
	}
	aj = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[134])))
	ef = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[163])))
	eg = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[164])))
	by = Fn10095(m, b+472, b+496, ee, ef, eg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[165]))) = by
	if by == 0 {
		goto a
	}
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = bz
	bg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[134])))
	ej = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[167])))
	ek = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[168])))
	bA = Fn10095(m, b+468, b+496, ei, ej, ek, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[169]))) = bA
	if bA == bz {
		goto a
	}
	ak = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = el
	em = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = em
	en = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[134])))
	eo = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[171])))
	ep = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[172])))
	bB = Fn10095(m, b+464, b+496, en, eo, ep, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[173]))) = bB
	if bB == 0 {
		goto a
	}
	al = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = er
	es = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[134])))
	et = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[175])))
	eu = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[176])))
	bC = Fn10095(m, b+460, b+496, es, et, eu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[177]))) = bC
	if bC == 0 {
		goto a
	}
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = bD
	bh = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[134])))
	ex = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[179])))
	ey = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[168])))
	bE = Fn10095(m, b+456, b+496, ew, ex, ey, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[180]))) = bE
	if bE == bD {
		goto a
	}
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = bF
	bi = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[134])))
	eB = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[182])))
	eC = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[183])))
	bG = Fn10095(m, b+452, b+496, eA, eB, eC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[184]))) = bG
	if bG == bF {
		goto a
	}
	am = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[134])))
	eG = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[187])))
	eH = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[188])))
	bH = Fn10095(m, b+448, b+496, eF, eG, eH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[189]))) = bH
	if bH == 0 {
		goto a
	}
	D = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[134])))
	eM = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[192])))
	eN = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[193])))
	bI = Fn10095(m, b+444, b+496, eL, eM, eN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[194]))) = bI
	if bI == 0 {
		goto a
	}
	an = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[134])))
	eR = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[196])))
	eS = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[197])))
	bJ = Fn10095(m, b+440, b+496, eQ, eR, eS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[198]))) = bJ
	if bJ == 0 {
		goto a
	}
	g = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[134])))
	e0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[204])))
	e1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[205])))
	bK = Fn10095(m, b+436, b+496, eZ, e0, e1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[206]))) = bK
	if bK == 0 {
		goto a
	}
	E = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[134])))
	e6 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[209])))
	e7 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[210])))
	bL = Fn10095(m, b+432, b+496, e5, e6, e7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[211]))) = bL
	if bL == 0 {
		goto a
	}
	n = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[134])))
	fe = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[216])))
	ff = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[217])))
	bM = Fn10095(m, b+428, b+496, fd, fe, ff, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[218]))) = bM
	if bM == 0 {
		goto a
	}
	ao = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[134])))
	fj = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[220])))
	fk = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[221])))
	bN = Fn10095(m, b+424, b+496, fi, fj, fk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[222]))) = bN
	if bN == 0 {
		goto a
	}
	F = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[134])))
	fp = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[225])))
	fq = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[226])))
	bO = Fn10095(m, b+420, b+496, fo, fp, fq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[227]))) = bO
	if bO == 0 {
		goto a
	}
	s = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[134])))
	fw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[229])))
	fx = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[230])))
	bP = Fn10095(m, b+416, b+496, fv, fw, fx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[231]))) = bP
	if bP == 0 {
		goto a
	}
	ap = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[134])))
	fB = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[233])))
	fC = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[234])))
	bQ = Fn10095(m, b+412, b+496, fA, fB, fC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[235]))) = bQ
	if bQ == 0 {
		goto a
	}
	aq = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[134])))
	fG = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[237])))
	fH = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[238])))
	bR = Fn10095(m, b+408, b+496, fF, fG, fH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[239]))) = bR
	if bR == 0 {
		goto a
	}
	G = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[134])))
	fM = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[187])))
	fN = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[242])))
	bS = Fn10095(m, b+404, b+496, fL, fM, fN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[243]))) = bS
	if bS == 0 {
		goto a
	}
	ar = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[134])))
	fR = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[196])))
	fS = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[245])))
	bT = Fn10095(m, b+400, b+496, fQ, fR, fS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[246]))) = bT
	if bT == 0 {
		goto a
	}
	as = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[134])))
	fW = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[248])))
	fX = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[249])))
	bU = Fn10095(m, b+396, b+496, fV, fW, fX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[250]))) = bU
	if bU == 0 {
		goto a
	}
	H = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[134])))
	f2 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[216])))
	f3 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[252])))
	bV = Fn10095(m, b+392, b+496, f1, f2, f3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[253]))) = bV
	if bV == 0 {
		goto a
	}
	at = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[134])))
	f7 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[192])))
	f8 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[255])))
	bW = Fn10095(m, b+388, b+496, f6, f7, f8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[256]))) = bW
	if bW == 0 {
		goto a
	}
	au = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[134])))
	gc = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[229])))
	gd = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[258])))
	bX = Fn10095(m, b+384, b+496, gb, gc, gd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[259]))) = bX
	if bX == 0 {
		goto a
	}
	I = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[134])))
	gi = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[225])))
	gj = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[258])))
	bY = Fn10095(m, b+380, b+496, gh, gi, gj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[262]))) = bY
	if bY == 0 {
		goto a
	}
	av = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[134])))
	gn = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[233])))
	gp = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[264])))
	bZ = Fn10095(m, b+376, b+496, gm, gn, gp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[265]))) = bZ
	if bZ == 0 {
		goto a
	}
	h = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[134])))
	gx = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[270])))
	gy = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[271])))
	b0 = Fn10095(m, b+372, b+496, gw, gx, gy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[272]))) = b0
	if b0 == 0 {
		goto a
	}
	f = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[134])))
	gH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[278])))
	gI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[279])))
	b1 = Fn10095(m, b+368, b+496, gG, gH, gI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[280]))) = b1
	if b1 == 0 {
		goto a
	}
	t = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = gL
	o3 = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[266])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = base.I64_rotl(o3, int64(32))
	gM = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[134])))
	gN = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[283])))
	gO = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[284])))
	b2 = Fn10095(m, b+364, b+496, gM, gN, gO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[285]))) = b2
	if b2 == 0 {
		goto a
	}
	aw = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[134])))
	gS = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[287])))
	gT = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[288])))
	b3 = Fn10095(m, b+360, b+496, gR, gS, gT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[289]))) = b3
	if b3 == 0 {
		goto a
	}
	J = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[134])))
	gY = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[292])))
	gZ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[293])))
	b4 = Fn10095(m, b+356, b+496, gX, gY, gZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[294]))) = b4
	if b4 == 0 {
		goto a
	}
	K = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[134])))
	g4 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[187])))
	g5 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[297])))
	b5 = Fn10095(m, b+352, b+496, g3, g4, g5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[298]))) = b5
	if b5 == 0 {
		goto a
	}
	L = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[134])))
	ha = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[192])))
	hb = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[301])))
	b6 = Fn10095(m, b+348, b+496, g9, ha, hb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[302]))) = b6
	if b6 == 0 {
		goto a
	}
	i = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[134])))
	hj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[204])))
	hk = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[304])))
	b7 = Fn10095(m, b+344, b+496, hi, hj, hk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[305]))) = b7
	if b7 == 0 {
		goto a
	}
	N = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[134])))
	hp = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[209])))
	hq = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[307])))
	b8 = Fn10095(m, b+340, b+496, ho, hp, hq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[308]))) = b8
	if b8 == 0 {
		goto a
	}
	o = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[134])))
	hx = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[216])))
	hy = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[217])))
	b9 = Fn10095(m, b+336, b+496, hw, hx, hy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[310]))) = b9
	if b9 == 0 {
		goto a
	}
	O = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[134])))
	hD = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[187])))
	hE = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[312])))
	ca = Fn10095(m, b+332, b+496, hC, hD, hE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[313]))) = ca
	if ca == 0 {
		goto a
	}
	P = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[134])))
	hJ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[192])))
	hK = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[315])))
	cb = Fn10095(m, b+328, b+496, hI, hJ, hK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[316]))) = cb
	if cb == 0 {
		goto a
	}
	Q = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[134])))
	hP = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[209])))
	hQ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[318])))
	cc = Fn10095(m, b+324, b+496, hO, hP, hQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[319]))) = cc
	if cc == 0 {
		goto a
	}
	ax = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[134])))
	hU = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[187])))
	hV = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[321])))
	cd = Fn10095(m, b+320, b+496, hT, hU, hV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[322]))) = cd
	if cd == 0 {
		goto a
	}
	u = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[134])))
	h1 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[192])))
	h2 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[325])))
	ce = Fn10095(m, b+316, b+496, h0, h1, h2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[326]))) = ce
	if ce == 0 {
		goto a
	}
	ay = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[134])))
	h6 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[196])))
	h7 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[328])))
	cf = Fn10095(m, b+312, b+496, h5, h6, h7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[329]))) = cf
	if cf == 0 {
		goto a
	}
	az = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[134])))
	ib = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[331])))
	ic = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[332])))
	cg = Fn10095(m, b+308, b+496, ia, ib, ic, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[333]))) = cg
	if cg == 0 {
		goto a
	}
	R = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[134])))
	ii = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[335])))
	ij = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[336])))
	ch = Fn10095(m, b+304, b+496, ih, ii, ij, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[337]))) = ch
	if ch == 0 {
		goto a
	}
	aA = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = il
	im = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[134])))
	in = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[339])))
	io = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[340])))
	ci = Fn10095(m, b+300, b+496, im, in, io, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[341]))) = ci
	if ci == 0 {
		goto a
	}
	aB = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[134])))
	is = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[343])))
	it = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[344])))
	cj = Fn10095(m, b+296, b+496, ir, is, it, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[345]))) = cj
	if cj == 0 {
		goto a
	}
	v = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = iv
	iw = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ix
	iy = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[134])))
	iz = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[270])))
	iA = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[348])))
	ck = Fn10095(m, b+292, b+496, iy, iz, iA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[349]))) = ck
	if ck == 0 {
		goto a
	}
	p = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = iC
	iD = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = iD
	iE = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[134])))
	iH = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[187])))
	iI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[353])))
	cl = Fn10095(m, b+288, b+496, iG, iH, iI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[354]))) = cl
	if cl == 0 {
		goto a
	}
	S = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = iJ
	iK = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[134])))
	iN = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[192])))
	iO = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[356])))
	cm = Fn10095(m, b+284, b+496, iM, iN, iO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[357]))) = cm
	if cm == 0 {
		goto a
	}
	w = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = iP
	iQ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = iR
	iS = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[134])))
	iU = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[270])))
	iV = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[360])))
	cn = Fn10095(m, b+280, b+496, iT, iU, iV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[361]))) = cn
	if cn == 0 {
		goto a
	}
	aC = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = iW
	iX = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = iX
	iY = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[134])))
	iZ = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[363])))
	i0 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[364])))
	co = Fn10095(m, b+276, b+496, iY, iZ, i0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[365]))) = co
	if co == 0 {
		goto a
	}
	aD = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[134])))
	i4 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[367])))
	i5 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[368])))
	cp = Fn10095(m, b+272, b+496, i3, i4, i5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[369]))) = cp
	if cp == 0 {
		goto a
	}
	T = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = i8
	i9 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[134])))
	ja = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[371])))
	jb = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[372])))
	cq = Fn10095(m, b+268, b+496, i9, ja, jb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[373]))) = cq
	if cq == 0 {
		goto a
	}
	aE = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = jd
	je = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[134])))
	jf = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[375])))
	jg = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[376])))
	cr = Fn10095(m, b+264, b+496, je, jf, jg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[377]))) = cr
	if cr == 0 {
		goto a
	}
	aF = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[134])))
	jk = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[379])))
	jl = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[380])))
	cs = Fn10095(m, b+260, b+496, jj, jk, jl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[381]))) = cs
	if cs == 0 {
		goto a
	}
	aG = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = jm
	jn = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = jn
	jo = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[134])))
	jp = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[383])))
	jq = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[384])))
	ct = Fn10095(m, b+256, b+496, jo, jp, jq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[385]))) = ct
	if ct == 0 {
		goto a
	}
	aH = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = jr
	js = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = js
	jt = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[134])))
	ju = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[387])))
	jv = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[388])))
	cu = Fn10095(m, b+252, b+496, jt, ju, jv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[389]))) = cu
	if cu == 0 {
		goto a
	}
	aI = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = jw
	jx = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[134])))
	jz = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[350])))
	jA = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[391])))
	cv = Fn10095(m, b+248, b+496, jy, jz, jA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[392]))) = cv
	if cv == 0 {
		goto a
	}
	aJ = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = jB
	jC = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = jC
	jD = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[134])))
	jE = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[394])))
	jF = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[395])))
	cw = Fn10095(m, b+244, b+496, jD, jE, jF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[396]))) = cw
	if cw == 0 {
		goto a
	}
	aK = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = jG
	jH = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[134])))
	jJ = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[398])))
	jK = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[399])))
	cx = Fn10095(m, b+240, b+496, jI, jJ, jK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[400]))) = cx
	if cx == 0 {
		goto a
	}
	U = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = jN
	jO = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[134])))
	jP = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[187])))
	jQ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[403])))
	cy = Fn10095(m, b+236, b+496, jO, jP, jQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[404]))) = cy
	if cy == 0 {
		goto a
	}
	aL = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = jR
	jS = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = jS
	jT = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[134])))
	jU = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[406])))
	jV = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[407])))
	cz = Fn10095(m, b+232, b+496, jT, jU, jV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[408]))) = cz
	if cz == 0 {
		goto a
	}
	aM = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = jW
	jX = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[134])))
	jZ = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[410])))
	j0 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[411])))
	cA = Fn10095(m, b+228, b+496, jY, jZ, j0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[412]))) = cA
	if cA == 0 {
		goto a
	}
	V = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = j1
	j2 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = j2
	j3 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = j3
	j4 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[134])))
	j5 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[414])))
	j6 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[415])))
	cB = Fn10095(m, b+224, b+496, j4, j5, j6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[416]))) = cB
	if cB == 0 {
		goto a
	}
	W = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = j7
	j8 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = j8
	j9 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[417])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = j9
	ka = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[134])))
	kb = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[418])))
	kc = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[419])))
	cC = Fn10095(m, b+220, b+496, ka, kb, kc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[420]))) = cC
	if cC == 0 {
		goto a
	}
	aN = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = kd
	ke = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[421])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ke
	kf = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[134])))
	kg = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[422])))
	kh = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[423])))
	cD = Fn10095(m, b+216, b+496, kf, kg, kh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[424]))) = cD
	if cD == 0 {
		goto a
	}
	x = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[425])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = kj
	cE = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = cE
	kk = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = kk
	kl = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[134])))
	km = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[427])))
	kn = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[428])))
	cF = Fn10095(m, b+212, b+496, kl, km, kn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[429]))) = cF
	if cF == 0 {
		goto a
	}
	j = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = ko
	kp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = kp
	kq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = kq
	kr = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = kr
	ks = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[430])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = ks
	kt = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = kt
	ku = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[134])))
	kv = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[432])))
	kw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[433])))
	cG = Fn10095(m, b+208, b+496, ku, kv, kw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[434]))) = cG
	if cG == 0 {
		goto a
	}
	X = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = kx
	ky = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = ky
	kz = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = kz
	kA = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[134])))
	kB = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[187])))
	kC = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[436])))
	cH = Fn10095(m, b+204, b+496, kA, kB, kC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[437]))) = cH
	if cH == 0 {
		goto a
	}
	aO = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = kD
	kE = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = kE
	kF = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[134])))
	kG = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[406])))
	kH = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[407])))
	cI = Fn10095(m, b+200, b+496, kF, kG, kH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[439]))) = cI
	if cI == 0 {
		goto a
	}
	y = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = kI
	kJ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = kJ
	kK = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = kK
	kL = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[441])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = kL
	kM = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[134])))
	kN = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[410])))
	kO = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[442])))
	cJ = Fn10095(m, b+196, b+496, kM, kN, kO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[443]))) = cJ
	if cJ == 0 {
		goto a
	}
	aP = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = kP
	kQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[445])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = kQ
	kR = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[134])))
	kS = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[446])))
	kT = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[447])))
	cK = Fn10095(m, b+192, b+496, kR, kS, kT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[448]))) = cK
	if cK == 0 {
		goto a
	}
	d = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = kU
	kV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[449])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = kV
	kW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = kW
	kX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = kX
	kY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = kY
	kZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = kZ
	k0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[452])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = k0
	k1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[453])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = k1
	k2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[454])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = k2
	k3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[455])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = k3
	k4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[134])))
	k5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[187])))
	k6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[456])))
	cL = Fn10095(m, b+188, b+496, k4, k5, k6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[457]))) = cL
	if cL == 0 {
		goto a
	}
	Y = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = k7
	k8 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[458])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = k8
	k9 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[459])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = k9
	la = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[134])))
	lb = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[460])))
	lc = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[461])))
	cM = Fn10095(m, b+184, b+496, la, lb, lc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[462]))) = cM
	if cM == 0 {
		goto a
	}
	Z = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = ld
	le = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = le
	lf = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[463])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = lf
	lg = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[134])))
	lh = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[192])))
	li = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[464])))
	cN = Fn10095(m, b+180, b+496, lg, lh, li, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[465]))) = cN
	if cN == 0 {
		goto a
	}
	aQ = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = lj
	lk = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[466])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = lk
	ll = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[134])))
	lm = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[467])))
	ln = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[468])))
	cO = Fn10095(m, b+176, b+496, ll, lm, ln, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[469]))) = cO
	if cO == 0 {
		goto a
	}
	aR = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = lo
	lp = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = lp
	lq = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[134])))
	lr = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[471])))
	ls = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[472])))
	cP = Fn10095(m, b+172, b+496, lq, lr, ls, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[473]))) = cP
	if cP == 0 {
		goto a
	}
	aS = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = lt
	lu = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[474])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = lu
	lv = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[134])))
	lw = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[475])))
	lx = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[476])))
	cQ = Fn10095(m, b+168, b+496, lv, lw, lx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[477]))) = cQ
	if cQ == 0 {
		goto a
	}
	aT = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = ly
	lz = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[478])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = lz
	lA = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[134])))
	lB = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[479])))
	lC = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[480])))
	cR = Fn10095(m, b+164, b+496, lA, lB, lC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[481]))) = cR
	if cR == 0 {
		goto a
	}
	aU = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = lD
	lE = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[482])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = lE
	lF = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[134])))
	lG = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[483])))
	lH = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[484])))
	cS = Fn10095(m, b+160, b+496, lF, lG, lH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[485]))) = cS
	if cS == 0 {
		goto a
	}
	aV = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = lI
	lJ = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[486])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = lJ
	lK = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[134])))
	lL = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[487])))
	lM = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[488])))
	cT = Fn10095(m, b+156, b+496, lK, lL, lM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[489]))) = cT
	if cT == 0 {
		goto a
	}
	aW = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = lN
	lO = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[490])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = lO
	lP = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[134])))
	lQ = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[491])))
	lR = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[492])))
	cU = Fn10095(m, b+152, b+496, lP, lQ, lR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[493]))) = cU
	if cU == 0 {
		goto a
	}
	aX = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = lS
	lT = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[494])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = lT
	lU = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[134])))
	lV = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[495])))
	lW = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[496])))
	cV = Fn10095(m, b+148, b+496, lU, lV, lW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[497]))) = cV
	if cV == 0 {
		goto a
	}
	aa = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = lX
	lY = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = lY
	lZ = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[498])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = lZ
	l0 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[134])))
	l1 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[499])))
	l2 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[500])))
	cW = Fn10095(m, b+144, b+496, l0, l1, l2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[501]))) = cW
	if cW == 0 {
		goto a
	}
	aY = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = l3
	l4 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[502])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l4
	l5 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[134])))
	l6 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[451])))
	l7 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[503])))
	cX = Fn10095(m, b+140, b+496, l5, l6, l7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[504]))) = cX
	if cX == 0 {
		goto a
	}
	aZ = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = l8
	cY = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = cY
	l9 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[505])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l9
	ma = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[134])))
	mb = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[506])))
	cZ = Fn10095(m, b+136, b+496, ma, cY, mb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[507]))) = cZ
	if cZ == 0 {
		goto a
	}
	a0 = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = mc
	md = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[508])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = md
	me = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[134])))
	mf = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[509])))
	mg = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[510])))
	c0 = Fn10095(m, b+132, b+496, me, mf, mg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[511]))) = c0
	if c0 == 0 {
		goto a
	}
	a1 = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = mh
	mi = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[512])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = mi
	mj = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[134])))
	mk = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[513])))
	ml = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[514])))
	c1 = Fn10095(m, b+128, b+496, mj, mk, ml, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[515]))) = c1
	if c1 == 0 {
		goto a
	}
	a2 = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = mm
	mn = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[516])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = mn
	mo = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[134])))
	mp = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[517])))
	mq = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[518])))
	c2 = Fn10095(m, b+124, b+496, mo, mp, mq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[519]))) = c2
	if c2 == 0 {
		goto a
	}
	a3 = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = mr
	ms = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[520])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ms
	mt = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[134])))
	mu = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[452])))
	mv = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[521])))
	c3 = Fn10095(m, b+120, b+496, mt, mu, mv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[522]))) = c3
	if c3 == 0 {
		goto a
	}
	ab = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = mw
	mx = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[523])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = mx
	my = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[524])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = my
	mz = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[134])))
	mA = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[452])))
	mB = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[525])))
	c4 = Fn10095(m, b+116, b+496, mz, mA, mB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[526]))) = c4
	if c4 == 0 {
		goto a
	}
	ac = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = mC
	mD = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = mD
	mE = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[527])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = mE
	mF = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[134])))
	mG = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[528])))
	mH = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[529])))
	c5 = Fn10095(m, b+112, b+496, mF, mG, mH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[530]))) = c5
	if c5 == 0 {
		goto a
	}
	z = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = mI
	mJ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[523])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = mJ
	mK = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = mK
	mL = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[531])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = mL
	mM = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[134])))
	mN = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[532])))
	mO = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[533])))
	c6 = Fn10095(m, b+108, b+496, mM, mN, mO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[534]))) = c6
	if c6 == 0 {
		goto a
	}
	ad = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = mP
	mQ = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = mQ
	mR = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[535])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = mR
	mS = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[134])))
	mT = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[536])))
	mU = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[529])))
	c7 = Fn10095(m, b+104, b+496, mS, mT, mU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[537]))) = c7
	if c7 == 0 {
		goto a
	}
	A = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = mV
	mW = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = mW
	mX = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = mX
	mY = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[538])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mY
	mZ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[134])))
	m0 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[539])))
	m1 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[540])))
	c8 = Fn10095(m, b+100, b+496, mZ, m0, m1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[541]))) = c8
	if c8 == 0 {
		goto a
	}
	a4 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = m2
	m3 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[542])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = m3
	m4 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[134])))
	m5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[543])))
	m6 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[544])))
	c9 = Fn10095(m, b+96, b+496, m4, m5, m6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[545]))) = c9
	if c9 == 0 {
		goto a
	}
	B = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = m7
	m8 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = m8
	m9 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = m9
	na = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[546])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = na
	nb = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[134])))
	nc = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[547])))
	nd = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[548])))
	da = Fn10095(m, b+92, b+496, nb, nc, nd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[549]))) = da
	if da == 0 {
		goto a
	}
	q = m.G1
	o4 = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[550])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = o4
	ne = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[551])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = ne
	o5 = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[552])))
	*(*int64)(unsafe.Add(a, uint32(b)+508)) = o5
	db = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = db
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = db
	nf = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[553])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = nf
	ng = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[134])))
	nh = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[554])))
	ni = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[555])))
	dc = Fn10095(m, b+88, b+496, ng, nh, ni, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[556]))) = dc
	if dc == 0 {
		goto a
	}
	k = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = nj
	nk = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[557])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = nk
	nl = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[558])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = nl
	nm = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = nm
	nn = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = nn
	no = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[559])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = no
	np = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[134])))
	nq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[187])))
	nr = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[560])))
	dd = Fn10095(m, b+84, b+496, np, nq, nr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[561]))) = dd
	if dd == 0 {
		goto a
	}
	a5 = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = ns
	nt = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[562])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = nt
	nu = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[134])))
	nv = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[563])))
	nw = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[564])))
	de = Fn10095(m, b+80, b+496, nu, nv, nw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[565]))) = de
	if de == 0 {
		goto a
	}
	a6 = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = nx
	ny = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[566])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ny
	nz = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[134])))
	nA = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[471])))
	nB = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[567])))
	df = Fn10095(m, b+76, b+496, nz, nA, nB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[568]))) = df
	if df == 0 {
		goto a
	}
	a7 = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = nC
	nD = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[569])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = nD
	nE = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[134])))
	nF = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[187])))
	nG = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[570])))
	dg = Fn10095(m, b+72, b+496, nE, nF, nG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[571]))) = dg
	if dg == 0 {
		goto a
	}
	ae = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = nH
	nI = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[572])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = nI
	nJ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[573])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nJ
	nK = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[134])))
	nL = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[187])))
	nM = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[574])))
	dh = Fn10095(m, b+68, b+496, nK, nL, nM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[575]))) = dh
	if dh == 0 {
		goto a
	}
	af = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = nN
	nO = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[576])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = nO
	o6 = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[577])))
	*(*int64)(unsafe.Add(a, uint32(b)+500)) = base.I64_rotl(o6, int64(32))
	nP = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[134])))
	nQ = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[578])))
	nR = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[579])))
	di = Fn10095(m, b+64, b+496, nP, nQ, nR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[580]))) = di
	if di == 0 {
		goto a
	}
	a8 = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = nS
	nT = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[581])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = nT
	nU = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[134])))
	nV = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[187])))
	nW = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[582])))
	dj = Fn10095(m, b+60, b+496, nU, nV, nW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[583]))) = dj
	if dj == 0 {
		goto a
	}
	a9 = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = nX
	nY = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[584])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nY
	nZ = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[134])))
	n0 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[517])))
	n1 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[585])))
	dk = Fn10095(m, b+56, b+496, nZ, n0, n1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[586]))) = dk
	if dk == 0 {
		goto a
	}
	ag = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = n2
	n3 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = n3
	n4 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[587])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n4
	n5 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[134])))
	n6 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[499])))
	n7 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[588])))
	dl = Fn10095(m, b+52, b+496, n5, n6, n7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[589]))) = dl
	if dl == 0 {
		goto a
	}
	ah = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = n8
	n9 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[458])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = n9
	oa = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[590])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oa
	ob = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[134])))
	oc = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[460])))
	od = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[591])))
	dm = Fn10095(m, b+48, b+496, ob, oc, od, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[592]))) = dm
	if dm == 0 {
		goto a
	}
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = dn
	bj = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[593])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = oe
	of = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[134])))
	og = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[594])))
	oh = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[595])))
	do = Fn10095(m, b+44, b+496, of, og, oh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[596]))) = do
	if do == dn {
		goto a
	}
	ba = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = oi
	oj = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[597])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = oj
	ok = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[134])))
	ol = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[598])))
	om = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[599])))
	dp = Fn10095(m, b+40, b+496, ok, ol, om, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[600]))) = dp
	if dp == 0 {
		goto a
	}
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = dq
	bk = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[601])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = on
	oo = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[134])))
	op = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[602])))
	oq = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[603])))
	dr = Fn10095(m, b+36, b+496, oo, op, oq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[604]))) = dr
	if dr == dq {
		goto a
	}
	bb = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = or
	os = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[605])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = os
	ot = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[134])))
	ou = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[606])))
	ov = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[607])))
	ds = Fn10095(m, b+32, b+496, ot, ou, ov, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[608]))) = ds
	if ds == 0 {
		goto a
	}
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = dt
	bl = m.G1
	ow = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[609])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ow
	ox = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[134])))
	oy = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[610])))
	oz = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[611])))
	du = Fn10095(m, b+28, b+496, ox, oy, oz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[612]))) = du
	if du == dt {
		goto a
	}
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = dv
	bm = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[613])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = oA
	oB = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[134])))
	oC = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[614])))
	oD = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[615])))
	dw = Fn10095(m, b+24, b+496, oB, oC, oD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[616]))) = dw
	if dw == dv {
		goto a
	}
	C = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = oE
	oF = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[617])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = oF
	oG = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = oG
	oH = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[618])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = oH
	oI = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[134])))
	oJ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[619])))
	oK = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[620])))
	dx = Fn10095(m, b+20, b+496, oI, oJ, oK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[621]))) = dx
	if dx == 0 {
		goto a
	}
	bc = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[622])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = oL
	oM = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[623])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = oM
	oN = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[134])))
	oO = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[624])))
	oP = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[625])))
	dy = Fn10095(m, b+16, b+496, oN, oO, oP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[626]))) = dy
	if dy == 0 {
		goto a
	}
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = dz
	bn = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[627])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = oQ
	oR = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[134])))
	oS = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[628])))
	oT = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[629])))
	dA = Fn10095(m, b+12, b+496, oR, oS, oT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[630]))) = dA
	if dA == dz {
		goto a
	}
	l = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[631])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = oU
	oV = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[632])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = oV
	oW = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[633])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = oW
	oX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = oX
	oY = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[509])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = oY
	oZ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[634])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = oZ
	o0 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[134])))
	o1 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[460])))
	o2 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[635])))
	dB = Fn10095(m, b+8, b+496, o0, o1, o2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[636]))) = dB
	if dB == 0 {
		goto a
	}
	dC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dC {
		bd = 0
		goto b
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dD
	bo = 0
	if dD == bo {
		dG = bo
		goto c
	}
	bd = bo
b:
	m.G0 = b + 544
	return bd
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bd = dG
	goto b
a:
	dE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dE {
		bd = bq
		goto b
	}
	bp = -1
	dF = dE + bp
	*(*int32)(unsafe.Add(a, uint32(c))) = dF
	if dF != 0 {
		bd = bp
		goto b
	}
	dG = bp
	goto c
}
func Fn10590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dU, kc, b, dV, bA, dW, cr, dX, cs, dY, ct, dZ, kd, ke, cu, d0 int32
	var cv, d1, cw, d2, bB, kf, kg, kh, ki, kj, d3, d4, cx, cy, kk, cz int32
	var cA, aw, ax, kl, km, kn, ko, d5, aM, aN, c, bC, d6, kp, cB, kq int32
	var aO, d7, d8, kr, ks, kt, d9, cC, U, ku, kv, bD, bE, ea, eb, ec int32
	var ed, aP, ee, ay, ef, kw, eg, eh, ei, ej, ek, e, cD, aQ, kx, ky int32
	var kz, kA, el, em, en, eo, ep, kB, cE, kC, aR, eq, er, kD, kE, kF int32
	var es, cF, ae, kG, et, kH, eu, kI, kJ, w, cG, ev, ew, ex, kK, kL int32
	var bF, bG, ey, ez, eA, eB, eC, az, aS, eD, x, eE, eF, eG, eH, eI int32
	var eJ, kM, kN, kO, kP, eK, eL, eM, eN, eO, eP, kQ, eQ, kR, eR, kS int32
	var kT, H, eS, kU, eT, kV, eU, kW, kX, n, kY, kZ, k0, eV, eW, cH int32
	var k1, cI, bH, eX, I, cJ, eY, k2, cK, k3, aT, eZ, e0, k4, k5, k6 int32
	var e1, cL, e2, e3, k7, cM, k8, aU, e4, e5, k9, la, lb, e6, cN, af int32
	var lc, e7, ld, e8, le, lf, y, cO, e9, fa, fb, lg, lh, bI, bJ, fc int32
	var fd, fe, ff, fg, fh, aA, fi, z, fj, fk, cP, cQ, fl, fm, bK, li int32
	var lj, lk, ll, fn, fo, fp, fq, fr, aB, lm, cR, ag, ln, fs, cS, ft int32
	var cT, fu, lo, bL, A, B, lp, fv, lq, fw, lr, ls, aV, aW, lt, lu int32
	var lv, cU, fx, lw, cV, lx, aX, fy, fz, ly, lz, lA, fA, cW, cX, fB int32
	var lB, fC, lC, lD, lE, lF, bM, fD, fE, lG, cY, lH, aY, fF, fG, lI int32
	var lJ, lK, fH, cZ, lL, fI, lM, lN, ah, lO, fJ, lP, fK, lQ, lR, C int32
	var c0, fL, fM, fN, lS, lT, bN, bO, fO, fP, fQ, fR, fS, fT, aC, fU int32
	var D, fV, fW, fX, c1, fY, fZ, f0, lU, lV, lW, lX, f1, f2, f3, f4 int32
	var f5, f6, aD, lY, c2, ai, lZ, f7, c3, f8, c4, f9, l4, bP, aj, ak int32
	var l5, ga, l6, gb, l7, l8, v, aZ, l9, ma, mb, aE, mc, c5, al, md int32
	var gc, c6, gd, c7, ge, me, am, an, ao, mf, gf, mg, gg, mh, mi, J int32
	var gh, gi, gj, gk, mj, mk, ml, mm, bQ, gl, gm, gn, gp, gq, gr, gs int32
	var gt, gu, gv, gw, aF, mn, mo, mp, bR, gx, gy, gz, i, c8, mq, mr int32
	var K, V, ms, mt, bS, bT, gA, gB, gC, gD, gE, a0, c9, gF, mu, mv int32
	var W, gG, f, gH, gI, gJ, gK, gL, gM, mw, mx, gN, gO, a1, gP, my int32
	var gQ, da, gR, gS, a2, mz, mA, mB, mC, db, gT, gU, mD, mE, mF, a3 int32
	var gV, dc, gW, gX, dd, gY, a4, a5, gZ, o, g0, g1, de, mG, df, aG int32
	var a6, g2, g3, g4, dg, mH, g5, g6, mI, mJ, mK, g7, mL, mM, g8, g9 int32
	var ha, hb, hc, hd, he, hf, hg, p, d, a7, dh, mN, mO, mP, mQ, hh int32
	var di, hi, mR, hj, mS, mT, mU, mV, a8, mW, hk, mX, mY, bU, dj, hl int32
	var a9, hm, aH, hn, dk, ho, mZ, dl, hp, m0, dm, dn, hq, ba, hr, hs int32
	var ht, hu, q, r, s, bb, bc, bd, be, hv, bV, hw, hx, hy, hz, hA int32
	var hB, hC, X, m1, m2, bW, bX, hD, hE, hF, hG, bf, aI, hH, hI, m3 int32
	var m4, Y, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, j, hS, m5, m6, hT int32
	var hU, bg, hV, m7, hW, do, hX, hY, bh, m8, m9, na, nb, dp, hZ, h0 int32
	var h1, nc, nd, ne, bi, h2, dq, h3, dr, h4, h5, bj, bk, h6, t, bY int32
	var h7, h8, ds, nf, dt, aJ, bl, h9, ia, ib, du, ng, ic, id, nh, ni int32
	var nj, dv, nk, nl, ie, ig, ih, ii, ij, ik, il, im, in, k, bm, L int32
	var dw, nm, nn, no, np, io, ip, bn, iq, ir, is, dx, it, bo, iu, bZ int32
	var iv, iw, ix, iy, b0, iz, iA, iB, iC, iD, iE, iF, dy, dz, dA, dB int32
	var dC, E, F, dD, dE, dF, iG, b1, iH, iI, iJ, iK, iL, iM, Z, nq int32
	var nr, b2, b3, iN, iO, iP, iQ, bp, aK, iR, iS, ns, nt, aa, iT, iU int32
	var iV, iW, iX, iY, iZ, i0, i1, l, i2, nu, nv, i3, i4, b4, i5, nw int32
	var i6, b5, i7, i8, bq, nx, ny, nz, nA, dG, i9, ja, jb, nB, nC, nD int32
	var br, jc, bs, jd, bt, bu, je, u, b6, jf, jg, dH, nE, dI, aL, bv int32
	var jh, ji, jj, b7, nF, jk, nG, nH, jl, jm, jn, jo, jp, nI, nJ, nK int32
	var jq, jr, js, jt, ju, jv, ab, G, bw, dJ, jw, jx, jy, ap, jz, jA int32
	var bx, jB, jC, dK, ac, ad, jD, dL, dM, g, h, b8, N, O, P, Q int32
	var R, S, T, b9, jE, jF, ca, jG, jH, cb, jI, jJ, cc, jK, jL, jM int32
	var dN, dO, dP, dQ, dR, dS, dT, cd, ce, cf, cg, ch, ci, cj, jN, jO int32
	var aq, ar, as, at, au, av, jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY int32
	var ck, jZ, j0, cl, j1, j2, cm, j3, j4, by, cn, nL, nM, nN, co, j5 int32
	var j6, cp, j7, j8, cq, j9, ka, kb, bz int32
	var nO, nP int64
	_, _, _, _, _, _, _, _, _, _, _ = kh, mC, mF, mK, nb, ne, nj, nA, nD, nK, nN
	dU = 0
	kc = m.G0
	b = kc - 256
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = 0
	dV = m.G1
	nO = *(*int64)(unsafe.Add(a, uint32(dV)+uint32(_consts[637])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = nO
	nP = *(*int64)(unsafe.Add(a, uint32(dV)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = nP
	if l3 == dU {
		goto ad
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bA < 0 {
		goto h
	}
	if bA == 0 {
		goto ad
	}
	dW = l1 + l2<<2
	switch l2 {
	case 0:
		goto bq
	case 1:
		goto ae
	case 2:
		goto af
	case 3:
		goto br
	default:
	}
bs:
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 3
	bB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bB + 32620
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bB + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bB + 21920
	kf = m.G12
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	kh = m.Env.PyErr_Format(m, kg, bB+104287, b+144)
	a = m.M
i:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if cp == 0 {
		goto q
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < j7 {
		goto q
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = j8
	if j8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
q:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if cq == 0 {
		goto r
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < j9 {
		goto r
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = ka
	if ka != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
r:
	kb = m.G1
	Fn10448(m, kb+32588, 528, kb+1987)
	a = m.M
	bz = 0
j:
	m.G0 = b + 256
	return bz
h:
	co = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if co == 0 {
		goto i
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < j5 {
		goto i
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = j6
	if j6 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
	goto i
f:
	*(*int32)(unsafe.Add(a, uint32(b+192))) = by
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 3
	cn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cn + 32620
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cn + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cn + 21920
	nL = m.G12
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	nN = m.Env.PyErr_Format(m, nM, cn+104287, b+176)
	a = m.M
	goto h
bt:
	by = ax + 2
	goto f
bu:
	by = ax + 3
	goto f
bv:
	by = l2 + cy
	goto f
k:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+216))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+212))
	c = *(*int32)(unsafe.Add(a, uint32(b)+208))
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bC
	d6 = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[639])))
	cB = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[640])))
	kq = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, kp, cB, kq)
	a = m.M
	if aO == bC {
		goto bw
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < d7 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = d7 + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aO
	U = aO
by:
	ku = *(*int32)(unsafe.Add(a, uint32(U)+4))
	kv = m.G21
	if ku == kv {
		goto bz
	}
	aP = U
	ee = b + 228
	ay = 0
	ef = -2147483647
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ay
	kw = Fn10443(m, aP, ee, ef)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = kw
	if ay == 0 {
		goto s
	}
	eg = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eg {
		goto s
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eh
	if eh != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
s:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ej {
		goto ag
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ek
	if ek != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if e != 0 {
		goto bB
	}
	cD = ei
ah:
	aQ = 0
	N = aQ
	O = aQ
	P = cD
	Q = aQ
	R = aQ
	S = aQ
	T = 531
d:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if b9 == 0 {
		goto t
	}
	jE = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < jE {
		goto t
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = jF
	if jF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
t:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if ca == 0 {
		goto u
	}
	jG = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < jG {
		goto u
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = jH
	if jH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
u:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cb == 0 {
		goto v
	}
	jI = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < jI {
		goto v
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = jJ
	if jJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
v:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if cc == 0 {
		goto w
	}
	jK = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < jK {
		goto w
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = jL
	if jL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
w:
	jM = m.G1
	Fn10448(m, jM+32588, T, jM+1987)
	a = m.M
	dN = N
	dO = O
	dP = P
	dQ = Q
	dR = R
	dS = S
	dT = 0
bC:
	if dO == 0 {
		aq = dN
		ar = dP
		as = dQ
		at = dR
		au = dS
		av = dT
		goto x
	}
	cd = dN
	ce = dO
	cf = dP
	cg = dQ
	ch = dR
	ci = dS
	cj = dT
bD:
	jN = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < jN {
		aq = cd
		ar = cf
		as = cg
		at = ch
		au = ci
		av = cj
		goto x
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = jO
	if jO != 0 {
		aq = cd
		ar = cf
		as = cg
		at = ch
		au = ci
		av = cj
		goto x
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
	aq = cd
	ar = cf
	as = cg
	at = ch
	au = ci
	av = cj
x:
	if aq == 0 {
		goto y
	}
	jP = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < jP {
		goto y
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = jQ
	if jQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
y:
	if as == 0 {
		goto z
	}
	jR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < jR {
		goto z
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = jS
	if jS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
z:
	if at == 0 {
		goto A
	}
	jT = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jT {
		goto A
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = jU
	if jU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
A:
	if au == 0 {
		goto B
	}
	jV = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < jV {
		goto B
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = jW
	if jW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
B:
	if ar == 0 {
		goto C
	}
	jX = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < jX {
		goto C
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = jY
	if jY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
C:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if ck == 0 {
		goto D
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < jZ {
		goto D
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = j0
	if j0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
D:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if cl == 0 {
		goto E
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < j1 {
		goto E
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = j2
	if j2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
E:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if cm == 0 {
		bz = av
		goto j
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < j3 {
		bz = av
		goto j
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = j4
	if j4 != 0 {
		bz = av
		goto j
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
	bz = av
	goto j
ai:
	d3 = 3
	d4 = l2 & d3
	if d4 == d3 {
		cA = l2
		goto bE
	}
	cx = b + 208 + l2<<2
	cy = 0
bF:
	kk = *(*int32)(unsafe.Add(a, uint32(cx)))
	if kk == 0 {
		goto bv
	}
	cz = cy + 1
	if d4^cz != 3 {
		cx = cx + 4
		cy = cz
		goto bF
	}
	cA = l2 + cz
bE:
	if uint32(l2) < 3 {
		goto k
	}
	aw = b + 208 + cA<<2
	ax = cA
bG:
	kl = *(*int32)(unsafe.Add(a, uint32(aw)))
	if kl == 0 {
		by = ax
		goto f
	}
	km = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	if km != 0 {
		goto bH
	}
	by = ax + 1
	goto f
bq:
	ki = m.G1
	kj = Fn10551(m, l3, dW, b+224, b+208, l2, bA, ki+32620)
	a = m.M
	if kj < 0 {
		goto h
	}
	goto ai
ad:
	if l2 != 3 {
		goto bs
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l1)))
	d0 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < d0 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = d0 + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < d1 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = d1 + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < d2 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = d2 + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cw
	goto k
ae:
	ct = *(*int32)(unsafe.Add(a, uint32(l1)))
	dZ = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < dZ {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = dZ + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ct
	kd = m.G1
	ke = Fn10551(m, l3, dW, b+224, b+208, l2, bA, kd+32620)
	a = m.M
	if ke < 0 {
		goto h
	}
	if 2 < uint32(l2) {
		goto k
	}
	goto ai
af:
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < dY {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = dY + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cs
	goto ae
br:
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < dX {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = dX + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cr
	goto af
bH:
	kn = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	if kn == 0 {
		goto bt
	}
	ko = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	if ko == 0 {
		goto bu
	}
	d5 = ax + 4
	if d5 != 3 {
		aw = aw + 16
		ax = d5
		goto bG
	}
	goto k
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	kx = m.G9
	if aM == kx {
		goto aj
	}
	ky = m.G10
	if aM == ky {
		goto aj
	}
	kz = m.G5
	if aM != kz {
		goto bO
	}
aj:
	kA = m.G9
	en = base.B2i32(aM == kA)
bP:
	if en == 0 {
		goto ak
	}
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eo
	ep = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[639])))
	cE = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[641])))
	kC = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, kB, cE, kC)
	a = m.M
	if aR == eo {
		goto bQ
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eq {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = eq + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aR
	ae = aR
bS:
	kG = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[642])))
	kH = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(kH)+72))
	if eu == 0 {
		goto bT
	}
	kI = m.T0[eu].(func(*base.Module, int32, int32) int32)(m, ae, et)
	a = m.M
	w = kI
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = w
	cG = 532
	if w == 0 {
		dM = cG
		goto F
	}
	ev = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ev {
		goto al
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ew
	if ew != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
al:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ex
	kK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	kL = m.G21
	if kK == kL {
		goto bV
	}
	eC = b + 228
	az = ex
	aS = w
	eD = -2147483647
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = az
	x = Fn10443(m, aS, eC, eD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = x
	if az == 0 {
		goto G
	}
	eE = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eE {
		goto G
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eF
	if eF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
G:
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eH {
		goto am
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eI
	if eI != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
am:
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eJ
	if x == eJ {
		g = eG
		h = cG
		goto a
	}
	kM = m.G9
	if x == kM {
		goto an
	}
	kN = m.G10
	if x == kN {
		goto an
	}
	kO = m.G5
	if x != kO {
		goto bX
	}
an:
	kP = m.G9
	eM = base.B2i32(x == kP)
bY:
	eN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eN {
		goto ao
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eO
	if eO != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ao:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = eP
	if eM == eP {
		goto ak
	}
	kQ = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[643])))
	kR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(kR)+72))
	if eR == 0 {
		goto bZ
	}
	kS = m.T0[eR].(func(*base.Module, int32, int32) int32)(m, c, eQ)
	a = m.M
	H = kS
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = H
	eS = 0
	if H != 0 {
		goto b1
	}
	g = eS
	h = 533
a:
	b8 = 0
	N = b8
	O = e
	P = g
	Q = b8
	R = b8
	S = b8
	T = h
	goto d
bw:
	d8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d8 == 0 {
		goto ap
	}
	kr = m.G16
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	kt = m.Env.PyErr_GivenExceptionMatches(m, d8, ks)
	a = m.M
	if kt != 0 {
		goto b2
	}
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = d9
	cD = d9
	goto ah
ap:
	cC = Fn10451(m, cB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cC
	if cC != 0 {
		U = cC
		goto by
	}
	cD = 0
	goto ah
b2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ap
bz:
	bD = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(U)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ea {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = ea + 1
b3:
	eb = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < eb {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = eb + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bE
	ec = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ec {
		goto aq
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ed
	if ed != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aq:
	aP = bE
	ee = b + 224
	ay = bD
	ef = 2
	goto bA
bO:
	el = 0
	em = m.Env.PyObject_IsTrue(m, aM)
	a = m.M
	if el <= em {
		en = em
		goto bP
	}
	g = el
	h = 532
	goto a
F:
	g = 0
	h = dM
	goto a
ar:
	dL = 0
	N = H
	O = e
	P = eS
	Q = dL
	R = dL
	S = dL
	T = 534
	goto d
e:
	jD = 0
	N = H
	O = e
	P = ac
	Q = I
	R = jD
	S = jD
	T = ad
	goto d
l:
	ac = 0
	ad = 539
	goto e
as:
	nq = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	nr = m.G21
	if nq == nr {
		goto b5
	}
	bp = Z
	aK = 0
	iR = b + 224 | 4
	iS = -2147483647
b6:
	ns = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ns
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aK
	nt = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[644])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aa
	if aa == 0 {
		goto l
	}
	iT = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < iT {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = iT + 1
b7:
	iU = m.Env.PyObject_Vectorcall(m, bp, iR, iS, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = iU
	if aK == 0 {
		goto H
	}
	iV = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < iV {
		goto H
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = iW
	if iW != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	iX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < iX {
		goto at
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = iY
	if iY != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	iZ = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < iZ {
		goto au
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = i0
	if i0 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
au:
	i1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = i1
	if iU == i1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+240))
	i2 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	nu = m.G31
	if i2 == nu {
		goto b8
	}
	nv = m.G32
	if i2 != nv {
		goto b9
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if i3 != 2 {
		bq = i3
		goto av
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < i5 {
		i6 = i4
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = i5 + 1
	nw = *(*int32)(unsafe.Add(a, uint32(l)+12))
	i6 = nw
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(i6)+4))
	i7 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < i7 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = i7 + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b5
	bt = b5
	bu = b4
aw:
	je = *(*int32)(unsafe.Add(a, uint32(l)))
	if je <= 1073741823 {
		goto cc
	}
	ab = bt
	G = bu
	bw = b + 240
m:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(bw))) = dJ
	jw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jw {
		goto ax
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = jx
	if jx != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ax:
	jy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = jy
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = jy
	ap = m.Env.PyNumber_Add(m, ab, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ap
	if ap != 0 {
		goto cd
	}
	N = G
	O = e
	P = dJ
	Q = I
	R = ab
	S = 0
	T = 542
	goto d
ak:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = e2
	e3 = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[639])))
	cM = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[641])))
	k8 = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, k7, cM, k8)
	a = m.M
	if aU == e2 {
		goto ce
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < e4 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = e4 + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aU
	af = aU
cg:
	lc = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[645])))
	ld = *(*int32)(unsafe.Add(a, uint32(af)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(ld)+72))
	if e8 == 0 {
		goto ch
	}
	le = m.T0[e8].(func(*base.Module, int32, int32) int32)(m, af, e7)
	a = m.M
	y = le
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = y
	cO = 544
	if y == 0 {
		dM = cO
		goto F
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < e9 {
		goto ay
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fa
	if fa != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ay:
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fb
	lg = *(*int32)(unsafe.Add(a, uint32(y)+4))
	lh = m.G21
	if lg == lh {
		goto cj
	}
	fg = b + 228
	fh = y
	aA = fb
	fi = -2147483647
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aA
	z = Fn10443(m, fh, fg, fi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = z
	if aA == 0 {
		goto I
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fj {
		goto I
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fk
	if fk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
I:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+252))
	fl = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < fl {
		goto az
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = fm
	if fm != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	if z != 0 {
		goto cl
	}
	bK = 0
	N = bK
	O = e
	P = bK
	Q = bK
	R = cP
	S = bK
	T = cO
	goto d
bQ:
	er = m.Env.PyErr_Occurred(m)
	a = m.M
	if er == 0 {
		goto aA
	}
	kD = m.G16
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	kF = m.Env.PyErr_GivenExceptionMatches(m, er, kE)
	a = m.M
	if kF != 0 {
		goto cm
	}
	es = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = es
	g = es
	h = 532
	goto a
aA:
	cF = Fn10451(m, cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cF
	if cF != 0 {
		ae = cF
		goto bS
	}
	g = 0
	h = 532
	goto a
cm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aA
bT:
	kJ = m.Env.PyObject_GetAttr(m, ae, et)
	a = m.M
	w = kJ
	goto bU
bV:
	bF = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ey {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = ey + 1
cn:
	ez = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ez {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = ez + 1
co:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bG
	eA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eA {
		goto aB
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eB
	if eB != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aB:
	eC = b + 224
	az = bF
	aS = bG
	eD = 2
	goto bW
bX:
	eK = 0
	eL = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if eL < eK {
		g = eK
		h = cG
		goto a
	}
	eM = eL
	goto bY
bZ:
	kT = m.Env.PyObject_GetAttr(m, c, eQ)
	a = m.M
	H = kT
	goto b0
b1:
	kU = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[646])))
	kV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(kV)+72))
	if eU == 0 {
		goto cp
	}
	kW = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, c, eT)
	a = m.M
	n = kW
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = n
	if n == 0 {
		goto ar
	}
	kY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	kZ = m.G32
	if kY != kZ {
		goto aC
	}
	k0 = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, n)
	a = m.M
	if k0 == 0 {
		goto aC
	}
	eV = *(*int32)(unsafe.Add(a, uint32(n)))
	if eV <= 1073741823 {
		goto cr
	}
	I = n
J:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cJ
	eY = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[639])))
	cK = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[647])))
	k3 = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, k2, cK, k3)
	a = m.M
	if aT == cJ {
		goto cs
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eZ {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = eZ + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aT
	Z = aT
	goto as
cp:
	kX = m.Env.PyObject_GetAttr(m, c, eT)
	a = m.M
	n = kX
	goto cq
aD:
	if 1073741823 < cI {
		I = bH
		goto J
	}
	eX = cI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eX
	if eX != 0 {
		I = bH
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	I = bH
	goto J
aC:
	cH = m.Env.PySequence_List(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cH
	if cH == 0 {
		goto ar
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(n)))
	cI = k1
	bH = cH
	goto aD
cr:
	eW = eV + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = eW
	cI = eW
	bH = n
	goto aD
cs:
	e0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e0 == 0 {
		goto aE
	}
	k4 = m.G16
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	k6 = m.Env.PyErr_GivenExceptionMatches(m, e0, k5)
	a = m.M
	if k6 != 0 {
		goto cu
	}
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = e1
	ac = e1
	ad = 539
	goto e
aE:
	cL = Fn10451(m, cK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cL
	if cL != 0 {
		Z = cL
		goto as
	}
	goto l
cu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aE
ce:
	e5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e5 == 0 {
		goto aF
	}
	k9 = m.G16
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	lb = m.Env.PyErr_GivenExceptionMatches(m, e5, la)
	a = m.M
	if lb != 0 {
		goto cv
	}
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = e6
	g = e6
	h = 544
	goto a
aF:
	cN = Fn10451(m, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cN
	if cN != 0 {
		af = cN
		goto cg
	}
	g = 0
	h = 544
	goto a
cv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
ch:
	lf = m.Env.PyObject_GetAttr(m, af, e7)
	a = m.M
	y = lf
	goto ci
cj:
	bI = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < fc {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = fc + 1
cw:
	fd = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < fd {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fd + 1
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bJ
	fe = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fe {
		goto aG
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ff
	if ff != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aG:
	fg = b + 224
	fh = bJ
	aA = bI
	fi = 2
	goto ck
cl:
	li = m.G9
	if z == li {
		goto aH
	}
	lj = m.G10
	if z == lj {
		goto aH
	}
	lk = m.G5
	if z != lk {
		goto cy
	}
aH:
	ll = m.G9
	fp = base.B2i32(z == ll)
cz:
	fq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fq {
		goto aI
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fr
	if fr != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aI:
	if fp == 0 {
		goto cA
	}
	aB = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lm = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	cR = lm
cB:
	ag = *(*int32)(unsafe.Add(a, uint32(cR)))
	if ag == 0 {
		goto cC
	}
	ln = m.G5
	if ag != ln {
		goto cD
	}
cC:
	fs = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	if fs != 0 {
		cR = fs
		goto cB
	}
	cS = 0
	bL = cS
	A = cS
	B = cS
cE:
	lp = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[648])))
	lq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(lq)+72))
	if fw == 0 {
		goto cF
	}
	lr = m.T0[fw].(func(*base.Module, int32, int32) int32)(m, c, fv)
	a = m.M
	aV = lr
cG:
	if aV != 0 {
		goto cH
	}
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aW
	lt = m.G13
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	lv = Fn10561(m, aB, lu)
	a = m.M
	if lv != 0 {
		goto cI
	}
	E = aW
	F = 546
c:
	dD = E
	dE = 0
	dF = F
aJ:
	iG = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	b1 = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = bL
	if b1 == 0 {
		goto K
	}
	iH = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < iH {
		goto K
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = iI
	if iI != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
K:
	if A == 0 {
		goto L
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < iJ {
		goto L
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iK
	if iK != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
L:
	if B == 0 {
		goto M
	}
	iL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iL {
		goto M
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = iM
	if iM != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
M:
	N = 0
	O = e
	P = dD
	Q = dE
	R = cP
	S = aV
	T = dF
	goto d
cy:
	fn = 0
	fo = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if fo < fn {
		g = fn
		h = cO
		goto a
	}
	fp = fo
	goto cz
n:
	E = 0
	F = 551
	goto c
N:
	dN = 0
	dO = e
	dP = dy
	dQ = dz
	dR = dA
	dS = dB
	dT = dC
	goto bC
aK:
	m1 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	m2 = m.G21
	if m1 == m2 {
		goto cJ
	}
	bf = X
	aI = 0
	hH = b + 224 | 4
	hI = -2147483647
cK:
	m3 = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = m3
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aI
	m4 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[644])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = Y
	if Y == 0 {
		goto n
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hJ {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = hJ + 1
cL:
	hK = m.Env.PyObject_Vectorcall(m, bf, hH, hI, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = hK
	if aI == 0 {
		goto O
	}
	hL = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hL {
		goto O
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hM
	if hM != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	hN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hN {
		goto aL
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hO
	if hO != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	hP = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hP {
		goto aM
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hQ
	if hQ != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aM:
	hR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = hR
	if hK == hR {
		goto n
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+240))
	hS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m5 = m.G31
	if hS == m5 {
		goto cM
	}
	m6 = m.G32
	if hS != m6 {
		goto cN
	}
	hT = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if hT != 2 {
		bh = hT
		goto aN
	}
	hU = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(hU)))
	hV = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hV {
		hW = hU
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = hV + 1
	m7 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	hW = m7
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bg
	do = *(*int32)(unsafe.Add(a, uint32(hW)+4))
	hX = *(*int32)(unsafe.Add(a, uint32(do)))
	if hX <= 1073741823 {
		dr = do
		h4 = hX
		h5 = bg
		goto aO
	}
	bj = do
	bk = bg
aP:
	h6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if h6 <= 1073741823 {
		goto cP
	}
	k = bj
	bm = b + 240
	L = bk
o:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(bm))) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dw
	nm = m.G9
	if k == nm {
		goto aQ
	}
	nn = m.G10
	if k == nn {
		goto aQ
	}
	no = m.G5
	if k != no {
		goto cQ
	}
aQ:
	np = m.G9
	ip = base.B2i32(k == np)
cR:
	if ip == 0 {
		goto cS
	}
	bn = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bn
	if bn != 0 {
		goto cT
	}
	bZ = 558
P:
	dD = L
	dE = k
	dF = bZ
	goto aJ
g:
	hv = *(*int32)(unsafe.Add(a, uint32(aD)+92))
	bV = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = bP
	if bV == 0 {
		goto Q
	}
	hw = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hw {
		goto Q
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = hx
	if hx != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
Q:
	if ak == 0 {
		goto R
	}
	hy = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hy {
		goto R
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hz
	if hz != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
R:
	hA = 0
	if aj == hA {
		goto S
	}
	hB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hB {
		goto S
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hC
	if hC != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
S:
	N = 0
	O = e
	P = be
	Q = bb
	R = hA
	S = bc
	T = bd
	goto d
b:
	bb = 0
	bc = q
	bd = r
	be = s
	goto g
T:
	q = i
	r = V
	s = 0
	goto b
aR:
	if hn == 0 {
		goto cU
	}
	dk = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dk
	if dk != 0 {
		goto cV
	}
	bb = d
	bc = i
	bd = 588
	be = p
	goto g
U:
	bU = 0
	dj = m.Env.PyList_New(m, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dj
	hl = 591
	if dj == bU {
		g = bU
		h = hl
		goto a
	}
	a9 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = a9
	if a9 == 0 {
		g = bU
		h = hl
		goto a
	}
	hm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hm {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hm + 1
cW:
	*(*int32)(unsafe.Add(a, uint32(a9)+20)) = dj
	*(*int32)(unsafe.Add(a, uint32(a9)+16)) = c
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aH
	dy = aH
	dz = aH
	dA = aH
	dB = aH
	dC = a9
	goto N
aS:
	lO = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[645])))
	lP = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(lP)+72))
	if fK == 0 {
		goto cX
	}
	lQ = m.T0[fK].(func(*base.Module, int32, int32) int32)(m, ah, fJ)
	a = m.M
	C = lQ
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = C
	c0 = 560
	if C == 0 {
		dM = c0
		goto F
	}
	fL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fL {
		goto aT
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fM
	if fM != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aT:
	fN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fN
	lS = *(*int32)(unsafe.Add(a, uint32(C)+4))
	lT = m.G21
	if lS == lT {
		goto cZ
	}
	fS = b + 228
	fT = C
	aC = fN
	fU = -2147483647
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aC
	D = Fn10443(m, fT, fS, fU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = D
	if aC == 0 {
		goto V
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fV {
		goto V
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fW
	if fW != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
V:
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fX
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	fY = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < fY {
		goto aU
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = fZ
	if fZ != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
aU:
	f0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = f0
	if D == f0 {
		g = fX
		h = c0
		goto a
	}
	lU = m.G9
	if D == lU {
		goto aV
	}
	lV = m.G10
	if D == lV {
		goto aV
	}
	lW = m.G5
	if D != lW {
		goto c1
	}
aV:
	lX = m.G9
	f3 = base.B2i32(D == lX)
c2:
	f4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < f4 {
		goto aW
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = f5
	if f5 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aW:
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = f6
	if f3 == f6 {
		goto U
	}
	aD = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lY = *(*int32)(unsafe.Add(a, uint32(aD)+92))
	c2 = lY
c3:
	ai = *(*int32)(unsafe.Add(a, uint32(c2)))
	if ai == 0 {
		goto c4
	}
	lZ = m.G5
	if ai != lZ {
		goto c5
	}
c4:
	f7 = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	if f7 != 0 {
		c2 = f7
		goto c3
	}
	c3 = 0
	bP = c3
	aj = c3
	ak = c3
c6:
	l5 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[648])))
	l6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(l6)+72))
	if gb == 0 {
		goto c7
	}
	l7 = m.T0[gb].(func(*base.Module, int32, int32) int32)(m, e, ga)
	a = m.M
	v = l7
c8:
	if v != 0 {
		goto c9
	}
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aZ
	l9 = m.G13
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	mb = Fn10561(m, aD, ma)
	a = m.M
	if mb != 0 {
		goto da
	}
	q = 0
	r = 565
	s = aZ
	goto b
db:
	lL = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn10425(m, lL)
	a = m.M
	fI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fI
	lM = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn10425(m, lM)
	a = m.M
	lN = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn10425(m, lN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fI
	Fn10566(m, aB, A, bL, B)
	a = m.M
	goto U
cA:
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fD
	fE = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[639])))
	cY = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[641])))
	lH = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, lG, cY, lH)
	a = m.M
	if aY == fD {
		goto dc
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fF {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = fF + 1
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aY
	ah = aY
	goto aS
cD:
	ft = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ft {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = ft + 1
de:
	cT = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < fu {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = fu + 1
df:
	lo = m.Env.PyException_GetTraceback(m, ag)
	a = m.M
	bL = ag
	A = cT
	B = lo
	goto cE
cF:
	ls = m.Env.PyObject_GetAttr(m, c, fv)
	a = m.M
	aV = ls
	goto cG
cI:
	cX = m.G1
	Fn10448(m, cX+32588, 546, cX+1987)
	a = m.M
	Fn10562(m, aB, b+244, b+240, b+248)
	a = m.M
	fB = 0
	lB = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[649])))
	fC = Fn10568(m, aN, lB)
	a = m.M
	if fB <= fC {
		goto dg
	}
	E = fB
	F = 548
	goto c
cH:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cU
	fx = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[639])))
	cV = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[647])))
	lx = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	aX = m.Env.X_PyDict_GetItem_KnownHash(m, lw, cV, lx)
	a = m.M
	if aX == cU {
		goto dh
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fy {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = fy + 1
di:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aX
	X = aX
	goto aK
dh:
	fz = m.Env.PyErr_Occurred(m)
	a = m.M
	if fz == 0 {
		goto aX
	}
	ly = m.G16
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	lA = m.Env.PyErr_GivenExceptionMatches(m, fz, lz)
	a = m.M
	if lA != 0 {
		goto dj
	}
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fA
	E = fA
	F = 551
	goto c
aX:
	cW = Fn10451(m, cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cW
	if cW != 0 {
		X = cW
		goto aK
	}
	goto n
dj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aX
dg:
	if fC == 0 {
		goto db
	}
	lC = m.Env.PyThreadState_Get(m)
	a = m.M
	lD = *(*int32)(unsafe.Add(a, uint32(b)+244))
	lE = *(*int32)(unsafe.Add(a, uint32(b)+240))
	lF = *(*int32)(unsafe.Add(a, uint32(b)+248))
	Fn10475(m, lC, lD, lE, lF)
	a = m.M
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bM
	E = bM
	F = 549
	goto c
dc:
	fG = m.Env.PyErr_Occurred(m)
	a = m.M
	if fG == 0 {
		goto aY
	}
	lI = m.G16
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	lK = m.Env.PyErr_GivenExceptionMatches(m, fG, lJ)
	a = m.M
	if lK != 0 {
		goto dk
	}
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fH
	g = fH
	h = 560
	goto a
aY:
	cZ = Fn10451(m, cY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cZ
	if cZ != 0 {
		ah = cZ
		goto aS
	}
	g = 0
	h = 560
	goto a
dk:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aY
cX:
	lR = m.Env.PyObject_GetAttr(m, ah, fJ)
	a = m.M
	C = lR
	goto cY
cZ:
	bN = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(C)+8))
	fO = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < fO {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = fO + 1
dl:
	fP = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < fP {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = fP + 1
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bO
	fQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fQ {
		goto aZ
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fR
	if fR != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aZ:
	fS = b + 224
	fT = bO
	aC = bN
	fU = 2
	goto c0
c1:
	f1 = 0
	f2 = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if f2 < f1 {
		g = f1
		h = c0
		goto a
	}
	f3 = f2
	goto c2
c5:
	f8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < f8 {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = f8 + 1
dn:
	c4 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < f9 {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = f9 + 1
do:
	l4 = m.Env.PyException_GetTraceback(m, ai)
	a = m.M
	bP = ai
	aj = l4
	ak = c4
	goto c6
c7:
	l8 = m.Env.PyObject_GetAttr(m, e, ga)
	a = m.M
	v = l8
	goto c8
dp:
	Fn10566(m, aE, an, am, ao)
	a = m.M
	q = v
	r = 579
	s = aF
	goto b
da:
	di = m.G1
	Fn10448(m, di+32588, 565, di+1987)
	a = m.M
	Fn10562(m, aD, b+244, b+252, b+240)
	a = m.M
	hi = 0
	mR = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[649])))
	hj = Fn10568(m, aN, mR)
	a = m.M
	if hi <= hj {
		goto dq
	}
	q = 0
	r = 567
	s = hi
	goto b
c9:
	aE = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	mc = *(*int32)(unsafe.Add(a, uint32(aE)+92))
	c5 = mc
dr:
	al = *(*int32)(unsafe.Add(a, uint32(c5)))
	if al == 0 {
		goto ds
	}
	md = m.G5
	if al != md {
		goto dt
	}
ds:
	gc = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	if gc != 0 {
		c5 = gc
		goto dr
	}
	c6 = 0
	am = c6
	an = c6
	ao = c6
du:
	mf = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[650])))
	mg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(mg)+72))
	if gg == 0 {
		goto dv
	}
	mh = m.T0[gg].(func(*base.Module, int32, int32) int32)(m, c, gf)
	a = m.M
	J = mh
dw:
	if J == 0 {
		goto a0
	}
	gh = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+52))
	gj = *(*int32)(unsafe.Add(a, uint32(gh)+56))
	if gj == 0 {
		goto a1
	}
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+4))
	if gk == 0 {
		goto a1
	}
	mj = m.T0[gk].(func(*base.Module, int32, int32) int32)(m, v, J)
	a = m.M
	bQ = mj
a2:
	if bQ == 0 {
		goto a0
	}
	gl = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gl {
		goto a3
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gm
	if gm != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	gn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gn {
		goto a4
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gp
	if gp != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a4:
	gq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = gq
	if an == gq {
		goto W
	}
	gr = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gr {
		goto W
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gs
	if gs != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
W:
	if am == 0 {
		goto X
	}
	gt = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gt {
		goto X
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gu
	if gu != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
X:
	if ao == 0 {
		goto Y
	}
	gv = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gv {
		goto Y
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gw
	if gw != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
Y:
	i = bQ
dx:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = c8
	mq = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[647])))
	K = Fn10438(m, mr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = K
	V = 584
	if K == c8 {
		q = i
		r = V
		s = c8
		goto b
	}
	ms = *(*int32)(unsafe.Add(a, uint32(K)+4))
	mt = m.G21
	if ms == mt {
		goto dy
	}
	gE = -2147483647
	a0 = K
	c9 = 0
	gF = b + 224 | 4
dz:
	mu = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = mu
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = c9
	mv = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[644])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = W
	if W == 0 {
		goto T
	}
	gG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gG {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = gG + 1
dA:
	f = m.Env.PyObject_Vectorcall(m, a0, gF, gE, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = f
	Fn10425(m, c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	gH = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gH {
		goto a5
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gI
	if gI != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	gJ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gJ {
		goto a6
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gK
	if gK != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
a6:
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gL
	if f == gL {
		goto T
	}
	gM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mw = m.G31
	if gM == mw {
		goto dB
	}
	mx = m.G32
	if gM != mx {
		goto dC
	}
	gN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if gN != 2 {
		a2 = gN
		goto a7
	}
	gO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(gO)))
	gP = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gP {
		gQ = gO
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = gP + 1
	my = *(*int32)(unsafe.Add(a, uint32(f)+12))
	gQ = my
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = a1
	da = *(*int32)(unsafe.Add(a, uint32(gQ)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(da)))
	if gR <= 1073741823 {
		gX = a1
		dd = da
		gY = gR
		goto a8
	}
	a4 = a1
	a5 = da
a9:
	gZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if gZ <= 1073741823 {
		goto dE
	}
	p = a4
	d = a5
	a7 = b + 252
p:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(a7))) = dh
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dh
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dh
	mN = m.G9
	if d == mN {
		goto ba
	}
	mO = m.G10
	if d == mO {
		goto ba
	}
	mP = m.G5
	if d != mP {
		goto dF
	}
ba:
	mQ = m.G9
	hn = base.B2i32(d == mQ)
	goto aR
dt:
	gd = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gd {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = gd + 1
dG:
	c7 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < ge {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = ge + 1
dH:
	me = m.Env.PyException_GetTraceback(m, al)
	a = m.M
	am = al
	an = c7
	ao = me
	goto du
dv:
	mi = m.Env.PyObject_GetAttr(m, c, gf)
	a = m.M
	J = mi
	goto dw
a0:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aF
	Fn10425(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aF
	mn = m.G12
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	mp = Fn10561(m, aE, mo)
	a = m.M
	if mp == aF {
		goto dp
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aE)+88))
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(aE)+88)) = gx
	if bR == gx {
		goto Z
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < gy {
		goto Z
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = gz
	if gz != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
Z:
	Fn10566(m, aE, an, am, ao)
	a = m.M
	i = v
	goto dx
a1:
	if gi == 0 {
		goto dI
	}
	mk = *(*int32)(unsafe.Add(a, uint32(gi)+12))
	if mk != 0 {
		ml = Fn10456(m, v, J)
		a = m.M
		bQ = ml
		goto a2
	}
dI:
	mm = Fn10457(m, v, J)
	a = m.M
	bQ = mm
	goto a2
dy:
	bS = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(K)+8))
	gA = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < gA {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = gA + 1
dJ:
	gB = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < gB {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = gB + 1
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bT
	gC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gC {
		goto bb
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gD
	if gD != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bb:
	gE = 2
	a0 = bT
	c9 = bS
	gF = b + 224
	goto dz
bc:
	m.Env.X_Py_Dealloc(m, hd)
	a = m.M
	p = he
	d = hf
	a7 = hg
	goto p
dE:
	hb = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hb
	hc = b + 252
	if hb != 0 {
		p = a4
		d = a5
		a7 = hc
		goto p
	}
	hd = f
	he = a4
	hf = a5
	hg = hc
	goto bc
dC:
	o = m.Env.PyObject_GetIter(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = o
	if o == 0 {
		goto T
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < g0 {
		goto bd
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = g1
	if g1 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bd:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = de
	mG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	df = *(*int32)(unsafe.Add(a, uint32(mG)+112))
	aG = m.T0[df].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aG
	if aG == de {
		g2 = de
		goto dL
	}
	a6 = m.T0[df].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = a6
	if a6 != 0 {
		goto dM
	}
	g2 = 1
dL:
	g3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < g3 {
		goto be
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = g4
	if g4 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
be:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dg
	mH = Fn10573(m)
	a = m.M
	if mH != 0 {
		q = i
		r = V
		s = dg
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g2
	g5 = m.G1
	if aG != 0 {
		goto dN
	}
	g6 = 21920
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g5 + g6
	mI = m.G22
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	mK = m.Env.PyErr_Format(m, mJ, g5+45284, b+32)
	a = m.M
	q = i
	r = V
	s = dg
	goto b
a8:
	*(*int32)(unsafe.Add(a, uint32(dd))) = gY + 1
	a4 = gX
	a5 = dd
	goto a9
dP:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = a3
	gV = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gV {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = gV + 1
dQ:
	dc = *(*int32)(unsafe.Add(a, uint32(f)+20))
	gW = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741824 <= gW {
		a4 = a3
		a5 = dc
		goto a9
	}
	gX = a3
	dd = dc
	gY = gW
	goto a8
a7:
	if a2 < 3 {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	mz = m.G1
	mA = m.G22
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	mC = m.Env.PyErr_Format(m, mB, mz+104371, b)
	a = m.M
	q = i
	r = V
	s = 0
	goto b
dB:
	gS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if gS == 2 {
		goto dP
	}
	a2 = gS
	goto a7
dR:
	db = 0
	if a2 < db {
		q = i
		r = V
		s = db
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a2
	gT = m.G1
	if a2 != 0 {
		goto dS
	}
	gU = 21920
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gT + gU
	mD = m.G22
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	mF = m.Env.PyErr_Format(m, mE, gT+45284, b+16)
	a = m.M
	q = i
	r = V
	s = db
	goto b
dS:
	gU = 104833
	goto dT
dM:
	g7 = 0
	mL = m.T0[df].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	mM = Fn10572(m, mL)
	a = m.M
	if mM < g7 {
		q = i
		r = V
		s = g7
		goto b
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if g8 <= 1073741823 {
		goto dU
	}
	p = aG
	d = a6
	a7 = b + 248
	goto p
dN:
	g6 = 104833
	goto dO
dU:
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = g9
	ha = b + 248
	if g9 == 0 {
		hd = o
		he = aG
		hf = a6
		hg = ha
		goto bc
	}
	p = aG
	d = a6
	a7 = ha
	goto p
dF:
	hh = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= hh {
		hn = hh
		goto aR
	}
	bb = d
	bc = i
	bd = 587
	be = p
	goto g
dq:
	if hj != 0 {
		mS = m.Env.PyThreadState_Get(m)
		a = m.M
		mT = *(*int32)(unsafe.Add(a, uint32(b)+244))
		mU = *(*int32)(unsafe.Add(a, uint32(b)+252))
		mV = *(*int32)(unsafe.Add(a, uint32(b)+240))
		Fn10475(m, mS, mT, mU, mV)
		a = m.M
		a8 = 0
		*(*int32)(unsafe.Add(a, uint32(b)+252)) = a8
		*(*int32)(unsafe.Add(a, uint32(b)+244)) = a8
		*(*int32)(unsafe.Add(a, uint32(b)+240)) = a8
		q = a8
		r = 568
		s = a8
		goto b
	}
	mW = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn10425(m, mW)
	a = m.M
	hk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = hk
	mX = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn10425(m, mX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = hk
	mY = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn10425(m, mY)
	a = m.M
	Fn10566(m, aD, ak, bP, aj)
	a = m.M
	goto U
bf:
	hu = 0
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu
	Fn10566(m, aD, ak, bP, aj)
	a = m.M
	dy = p
	dz = d
	dA = hu
	dB = i
	dC = ht
	goto N
cU:
	dn = m.Env.PyList_New(m, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dn
	hq = 589
	if dn != 0 {
		goto dV
	}
	bb = d
	bc = i
	bd = hq
	be = p
	goto g
cV:
	ho = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ho {
		dl = dk
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ho + 1
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+252))
	dl = mZ
dW:
	*(*int32)(unsafe.Add(a, uint32(dl)+16)) = p
	hp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hp {
		dm = dl
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hp + 1
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	dm = m0
dX:
	*(*int32)(unsafe.Add(a, uint32(dm)+20)) = d
	hs = b + 252
	ht = dm
	goto bf
dV:
	ba = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ba
	if ba == 0 {
		bb = d
		bc = i
		bd = hq
		be = p
		goto g
	}
	hr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hr {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hr + 1
dY:
	*(*int32)(unsafe.Add(a, uint32(ba)+20)) = dn
	*(*int32)(unsafe.Add(a, uint32(ba)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	hs = b + 244
	ht = ba
	goto bf
cJ:
	bW = *(*int32)(unsafe.Add(a, uint32(X)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(X)+8))
	hD = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < hD {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = hD + 1
dZ:
	hE = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < hE {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = hE + 1
d0:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bX
	hF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hF {
		goto bg
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hG
	if hG != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bg:
	bf = bX
	aI = bW
	hH = b + 224
	hI = 2
	goto cK
bh:
	m.Env.X_Py_Dealloc(m, il)
	a = m.M
	k = ik
	bm = im
	L = in
	goto o
cP:
	ii = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ii
	ij = b + 240
	if ii != 0 {
		k = bj
		bm = ij
		L = bk
		goto o
	}
	ik = bj
	il = j
	im = ij
	in = bk
	goto bh
cN:
	t = m.Env.PyObject_GetIter(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = t
	bY = 551
	if t != 0 {
		goto d1
	}
	E = 0
	F = bY
	goto c
aO:
	*(*int32)(unsafe.Add(a, uint32(dr))) = h4 + 1
	bj = dr
	bk = h5
	goto aP
d2:
	bi = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bi
	h2 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < h2 {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = h2 + 1
d3:
	dq = *(*int32)(unsafe.Add(a, uint32(j)+20))
	h3 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741824 <= h3 {
		bj = dq
		bk = bi
		goto aP
	}
	dr = dq
	h4 = h3
	h5 = bi
	goto aO
aN:
	if bh < 3 {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	m8 = m.G1
	m9 = m.G22
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	nb = m.Env.PyErr_Format(m, na, m8+104371, b+48)
	a = m.M
	goto n
cM:
	hY = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if hY == 2 {
		goto d2
	}
	bh = hY
	goto aN
d4:
	dp = 0
	hZ = 551
	if bh < dp {
		E = dp
		F = hZ
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bh
	h0 = m.G1
	if bh != 0 {
		goto d5
	}
	h1 = 21920
d6:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h0 + h1
	nc = m.G22
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	ne = m.Env.PyErr_Format(m, nd, h0+45284, b+64)
	a = m.M
	E = dp
	F = hZ
	goto c
d5:
	h1 = 104833
	goto d6
d1:
	h7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < h7 {
		goto bi
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = h8
	if h8 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bi:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ds
	nf = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(nf)+112))
	aJ = m.T0[dt].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aJ
	if aJ == ds {
		h9 = ds
		goto d7
	}
	bl = m.T0[dt].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bl
	if bl != 0 {
		goto d8
	}
	h9 = 1
d7:
	ia = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ia {
		goto bj
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ib
	if ib != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bj:
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = du
	ng = Fn10573(m)
	a = m.M
	if ng != 0 {
		E = du
		F = bY
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h9
	ic = m.G1
	if aJ != 0 {
		goto d9
	}
	id = 21920
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ic + id
	nh = m.G22
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	nj = m.Env.PyErr_Format(m, ni, ic+45284, b+80)
	a = m.M
	E = du
	F = bY
	goto c
d8:
	dv = 0
	nk = m.T0[dt].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	nl = Fn10572(m, nk)
	a = m.M
	if nl < dv {
		dD = dv
		dE = dv
		dF = bY
		goto aJ
	}
	ie = *(*int32)(unsafe.Add(a, uint32(t)))
	if ie <= 1073741823 {
		goto eb
	}
	k = bl
	bm = b + 252
	L = aJ
	goto o
d9:
	id = 104833
	goto ea
eb:
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ig
	ih = b + 252
	if ig == 0 {
		ik = bl
		il = t
		im = ih
		in = aJ
		goto bh
	}
	k = bl
	bm = ih
	L = aJ
	goto o
bk:
	ix = 0
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix
	iy = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	b0 = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = bL
	if b0 == ix {
		goto aa
	}
	iz = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < iz {
		goto aa
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = iA
	if iA != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
aa:
	if A == 0 {
		goto ab
	}
	iB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < iB {
		goto ab
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iC
	if iC != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ab:
	iD = 0
	if B == iD {
		goto ac
	}
	iE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iE {
		goto ac
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = iF
	if iF != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ac:
	dy = L
	dz = k
	dA = iD
	dB = aV
	dC = iw
	goto N
cQ:
	io = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= io {
		ip = io
		goto cR
	}
	bZ = 554
	goto P
cS:
	is = 0
	dx = m.Env.PyList_New(m, is)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dx
	it = 559
	if dx == is {
		bZ = it
		goto P
	}
	bo = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bo
	if bo == 0 {
		bZ = it
		goto P
	}
	iu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iu {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iu + 1
ec:
	*(*int32)(unsafe.Add(a, uint32(bo)+20)) = dx
	*(*int32)(unsafe.Add(a, uint32(bo)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	iv = b + 244
	iw = bo
	goto bk
cT:
	iq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < iq {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = iq + 1
ed:
	*(*int32)(unsafe.Add(a, uint32(bn)+16)) = L
	ir = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ir {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ir + 1
ee:
	*(*int32)(unsafe.Add(a, uint32(bn)+20)) = k
	iv = b + 240
	iw = bn
	goto bk
b5:
	b2 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	iN = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < iN {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = iN + 1
ef:
	iO = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < iO {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = iO + 1
eg:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = b3
	iP = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < iP {
		goto bl
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = iQ
	if iQ != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bl:
	bp = b3
	aK = b2
	iR = b + 224
	iS = 2
	goto b6
bm:
	m.Env.X_Py_Dealloc(m, js)
	a = m.M
	ab = jt
	G = ju
	bw = jv
	goto m
cc:
	jq = je + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = jq
	jr = b + 240
	if jq != 0 {
		ab = bt
		G = bu
		bw = jr
		goto m
	}
	js = l
	jt = bt
	ju = bu
	jv = jr
	goto bm
b9:
	u = m.Env.PyObject_GetIter(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = u
	b6 = 539
	if u != 0 {
		goto eh
	}
	ac = 0
	ad = b6
	goto e
ei:
	br = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = br
	jc = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < jc {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = jc + 1
ej:
	bs = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bs
	jd = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < jd {
		bt = bs
		bu = br
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = jd + 1
	bt = bs
	bu = br
	goto aw
av:
	if bq < 3 {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	nx = m.G1
	ny = m.G22
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	nA = m.Env.PyErr_Format(m, nz, nx+104371, b+96)
	a = m.M
	goto l
b8:
	i8 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if i8 == 2 {
		goto ei
	}
	bq = i8
	goto av
ek:
	dG = 0
	i9 = 539
	if bq < dG {
		ac = dG
		ad = i9
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bq
	ja = m.G1
	if bq != 0 {
		goto el
	}
	jb = 21920
em:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ja + jb
	nB = m.G22
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	nD = m.Env.PyErr_Format(m, nC, ja+45284, b+112)
	a = m.M
	ac = dG
	ad = i9
	goto e
el:
	jb = 104833
	goto em
eh:
	jf = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < jf {
		goto bn
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = jg
	if jg != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bn:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dH
	nE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(nE)+112))
	aL = m.T0[dI].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aL
	if aL == dH {
		jh = dH
		goto en
	}
	bv = m.T0[dI].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bv
	if bv != 0 {
		goto eo
	}
	jh = 1
en:
	ji = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ji {
		goto bo
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jj
	if jj != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bo:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = b7
	nF = Fn10573(m)
	a = m.M
	if nF != b7 {
		ac = b7
		ad = b6
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = jh
	jo = m.G1
	if aL != 0 {
		goto ep
	}
	jp = 21920
eq:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = jo + jp
	nI = m.G22
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	nK = m.Env.PyErr_Format(m, nJ, jo+45284, b+128)
	a = m.M
	ac = b7
	ad = b6
	goto e
eo:
	jk = 0
	nG = m.T0[dI].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	nH = Fn10572(m, nG)
	a = m.M
	if nH < jk {
		ac = jk
		ad = b6
		goto e
	}
	jl = *(*int32)(unsafe.Add(a, uint32(u)))
	if !(jl <= 1073741823) {
		ab = bv
		G = aL
		bw = b + 252
		goto m
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jm
	jn = b + 252
	if jm == 0 {
		js = u
		jt = bv
		ju = aL
		jv = jn
		goto bm
	}
	ab = bv
	G = aL
	bw = jn
	goto m
ep:
	jp = 104833
	goto eq
cd:
	jz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < jz {
		goto bp
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = jA
	if jA != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bp:
	bx = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bx
	if bx == 0 {
		N = G
		O = e
		P = dJ
		Q = ap
		R = ab
		S = 0
		T = 543
		goto d
	}
	jB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jB {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = jB + 1
er:
	*(*int32)(unsafe.Add(a, uint32(bx)+16)) = G
	jC = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < jC {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = jC + 1
es:
	*(*int32)(unsafe.Add(a, uint32(bx)+20)) = ap
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dK
	cd = G
	ce = e
	cf = dK
	cg = ap
	ch = ab
	ci = dK
	cj = bx
	goto bD
}
func Fn10951(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bL, km, kn, ko, kp, ea, kq, kr, eb, ec int64
	var ks, b, bc, kt, cS, cT, ed, cU, ee, cV, ef, cW, eg, cX, eh, cY int32
	var ei, cZ, ej, c0, ku, kv, kw, kx, ek, ky, kz, kA, kB, el, kC, kD int32
	var kE, kF, c1, em, kG, kH, c2, en, kI, kJ, eo, kK, kL, kM, kN, c3 int32
	var ep, eq, kO, bM, er, c4, kP, bN, kQ, kR, kS, bO, es, et, c5, eu int32
	var c6, ev, c7, ew, c8, ex, c9, ey, bP, ez, eA, da, eB, kT, eC, kU int32
	var eD, kV, kW, kX, kY, eE, kZ, k0, k1, k2, db, eF, k3, k4, dc, eG int32
	var k5, k6, eH, k7, k8, k9, la, dd, eI, eJ, lb, bQ, eK, bR, f, eL int32
	var de, df, bd, bS, e, dg, eM, bT, eN, lc, eO, eP, be, ld, aG, le int32
	var eQ, eR, eS, lf, lg, lh, bU, eT, eU, bV, eV, eW, bW, eX, eY, bX int32
	var eZ, e0, bY, e1, e2, bZ, e3, e4, b0, e5, e6, e7, li, e8, e9, fa int32
	var fb, fc, fd, d, fe, ff, fg, fh, lj, lk, ll, lm, fi, fj, fk, ln int32
	var fl, b1, lo, lp, lq, lr, aH, fm, b2, fn, fo, ls, lt, lu, lv, fp int32
	var lw, fq, lx, ly, dh, lz, lA, fr, lB, fs, lC, lD, lE, lF, aI, ft int32
	var fu, fv, bf, lG, di, fw, lH, lI, dj, bg, lJ, lK, lL, lM, dk, fx int32
	var lN, fy, dl, lO, lP, bh, lQ, dm, ap, lR, fz, dn, fA, do, fB, lS int32
	var aq, Y, Z, bi, lT, b3, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL int32
	var fM, fN, lU, lV, aa, fO, lW, b4, ar, al, lX, fP, lY, lZ, l4, l5 int32
	var l6, dp, fQ, fR, dq, l7, fS, dr, fT, l8, l9, ds, fU, ma, mb, mc int32
	var fV, fW, fX, md, fY, me, mf, dt, mg, mh, fZ, mi, f0, mj, mk, ml int32
	var mm, aJ, f1, w, f2, f3, bj, mn, du, f4, mo, mp, dv, dw, bk, mq int32
	var mr, ms, mt, dx, f5, s, c, t, x, mu, mv, mw, mx, f6, f7, y int32
	var P, f8, f9, dy, as, ga, my, gb, mz, mA, dz, z, gc, gd, ge, gf int32
	var gg, mB, mC, aK, dA, gh, gi, gj, mD, mE, mF, mG, mH, mI, mJ, mK int32
	var gk, gl, mL, at, bl, gm, gn, b5, gp, b6, mM, mN, mO, mP, aL, gq int32
	var b7, gr, gs, ab, h, gt, mQ, mR, gu, Q, gv, gw, gx, gy, gz, mS int32
	var mT, gA, gB, gC, b8, mU, gD, mV, b9, dB, ca, cb, gE, cc, cd, bm int32
	var bn, gF, gG, gH, gI, dC, gJ, gK, ae, au, af, av, ag, ah, mW, mX int32
	var gL, mY, dD, gM, dE, gN, gO, dF, ce, dG, gP, mZ, m0, m1, aM, gQ int32
	var gR, gS, g, gT, gU, gV, m2, m3, m4, m5, gW, gX, gY, gZ, g0, g1 int32
	var g2, g3, m6, m7, i, g4, g5, am, g6, m8, m9, g7, g8, bo, g9, na int32
	var dH, cf, ha, nb, hb, dI, hc, hd, bp, nc, nd, ne, nf, dJ, he, hf int32
	var ng, nh, ni, bq, hg, cg, hh, dK, hi, dL, hj, hk, hl, dM, dN, dO int32
	var hm, hn, A, ho, hp, hq, nj, ch, br, nk, nl, aN, nm, bs, hr, nn int32
	var no, hs, ht, j, u, ac, hu, hv, hw, hx, hy, hz, hA, np, nq, nr int32
	var ns, hB, hC, hD, hE, hF, hG, nt, dP, ci, hH, nu, nv, nw, hI, aO int32
	var nx, ny, aP, cj, hJ, hK, hL, nz, nA, aQ, hM, hN, hO, ck, hP, hQ int32
	var hR, nB, nC, nD, nE, hS, hT, hU, hV, hW, hX, hY, hZ, an, h0, h1 int32
	var dQ, aw, bt, h2, h3, R, h4, h5, h6, cl, h7, nF, nG, h8, h9, dR int32
	var dS, dT, nH, bu, dU, bv, bw, bx, cm, dV, dW, dX, ia, ib, nI, nJ int32
	var nK, nL, nM, ic, id, ie, ig, ih, ii, ij, by, ik, il, im, cn, in int32
	var io, ip, iq, ir, is, it, ai, dY, dZ, iu, iv, iw, ix, aj, co, cp int32
	var S, iy, ax, nN, nO, ao, nP, iz, nQ, iA, nR, nS, B, iB, iC, iD int32
	var nT, iE, d0, nU, iF, nV, nW, v, iG, d1, nX, iH, iI, nY, nZ, n0 int32
	var n1, n2, n3, n4, n5, n6, n7, n8, cq, n9, d2, cr, iJ, ad, iK, oa int32
	var ob, oc, iL, ay, iM, iN, od, oe, aR, of, og, d3, d4, iO, iP, iQ int32
	var iR, iS, cs, iT, aS, oh, oi, oj, az, iU, ct, iV, iW, iX, iY, iZ int32
	var i0, i1, i2, i3, i4, i5, i6, d5, i7, i8, d6, i9, ja, d7, jb, jc int32
	var jd, aT, cu, cv, ok, ol, cw, je, jf, jg, jh, ji, jj, cx, cy, cz int32
	var d8, bz, d9, T, U, V, W, X, jk, cA, jl, jm, jn, jo, bA, jp int32
	var jq, aA, aB, aC, aD, cB, bB, bC, bD, bE, bF, bG, bH, bI, ak, C int32
	var D, E, F, k, G, l, H, I, n, J, K, L, N, o, p, q int32
	var O, cC, jr, js, cD, jt, ju, cE, jv, jw, jx, jy, jz, jA, jB, jC int32
	var jD, jE, jF, jG, jH, jI, jJ, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW int32
	var jX, jY, jZ, a6, a7, a8, a9, ba, cF, cG, cH, cI, cJ, j0, j1, r int32
	var aE, bb, aF, j2, j3, j4, j5, cK, j6, j7, cL, j8, j9, cM, ka, kb int32
	var cN, kc, kd, cO, ke, kf, cP, kg, kh, cQ, ki, kj, cR, kk, kl, bJ int32
	var bK int32
	var om float64
	_, _, _, _, _, _, _, _ = kS, ld, le, lh, nf, ni, nM, ol
	bL = 0
	ks = m.G0
	b = ks - 224
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bL
	bc = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[651])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = kt
	km = *(*int64)(unsafe.Add(a, uint32(bc)+uint32(_consts[652])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(bc)+uint32(_consts[653])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(bc)+uint32(_consts[654])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(bc)+uint32(_consts[655])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kp
	if l3 == 0 {
		goto at
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cS < 0 {
		goto s
	}
	if cS == 0 {
		goto at
	}
	switch l2 {
	case 0:
		goto au
	case 1:
		goto av
	case 2:
		goto aw
	case 3:
		goto ax
	case 4:
		goto ay
	case 5:
		goto az
	case 6:
		goto aA
	case 7:
		goto bP
	default:
	}
bQ:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aG + 42369
	le = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto bR
	}
	eQ = aG + 5130
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eQ
	if l2 < 1 {
		goto bT
	}
	eR = 7
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eR
	if l2 < 1 {
		goto bV
	}
	eS = aG + 21920
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eS
	lf = m.G12
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	lh = m.Env.PyErr_Format(m, lg, aG+104287, b)
	a = m.M
j:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bU == 0 {
		goto t
	}
	eT = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < eT {
		goto t
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = eU
	if eU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
t:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bV == 0 {
		goto u
	}
	eV = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < eV {
		goto u
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = eW
	if eW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
u:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bW == 0 {
		goto v
	}
	eX = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < eX {
		goto v
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = eY
	if eY != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
v:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bX == 0 {
		goto w
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < eZ {
		goto w
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = e0
	if e0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
w:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bY == 0 {
		goto x
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < e1 {
		goto x
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = e2
	if e2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
x:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bZ == 0 {
		goto y
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < e3 {
		goto y
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = e4
	if e4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
y:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if b0 == 0 {
		goto z
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < e5 {
		goto z
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = e6
	if e6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
z:
	e7 = m.G1
	Fn10711(m, e7+42356, 902, e7+2414)
	a = m.M
	bJ = b
	bK = 0
k:
	m.G0 = bJ + 224
	return bK
l:
	if aE == 0 {
		goto A
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < j2 {
		goto A
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = j3
	if j3 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
A:
	j4 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < j4 {
		goto aB
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = j5
	if j5 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aB:
	cK = *(*int32)(unsafe.Add(a, uint32(r)+160))
	if cK == 0 {
		goto B
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < j6 {
		goto B
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = j7
	if j7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
B:
	cL = *(*int32)(unsafe.Add(a, uint32(r)+164))
	if cL == 0 {
		goto C
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < j8 {
		goto C
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = j9
	if j9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
C:
	cM = *(*int32)(unsafe.Add(a, uint32(r)+168))
	if cM == 0 {
		goto D
	}
	ka = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < ka {
		goto D
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = kb
	if kb != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
D:
	cN = *(*int32)(unsafe.Add(a, uint32(r)+172))
	if cN == 0 {
		goto E
	}
	kc = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < kc {
		goto E
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = kd
	if kd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
E:
	cO = *(*int32)(unsafe.Add(a, uint32(r)+176))
	if cO == 0 {
		goto F
	}
	ke = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < ke {
		goto F
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = kf
	if kf != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
F:
	cP = *(*int32)(unsafe.Add(a, uint32(r)+180))
	if cP == 0 {
		goto G
	}
	kg = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < kg {
		goto G
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = kh
	if kh != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
G:
	cQ = *(*int32)(unsafe.Add(a, uint32(r)+184))
	if cQ == 0 {
		goto H
	}
	ki = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < ki {
		goto H
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = kj
	if kj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
H:
	cR = *(*int32)(unsafe.Add(a, uint32(r)+188))
	if cR == 0 {
		bJ = r
		bK = aF
		goto k
	}
	kk = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < kk {
		bJ = r
		bK = aF
		goto k
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = kl
	if kl != 0 {
		bJ = r
		bK = aF
		goto k
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
	bJ = r
	bK = aF
	goto k
aC:
	j0 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < j0 {
		r = cF
		aE = cG
		bb = cI
		aF = cJ
		goto l
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = j1
	if j1 != 0 {
		r = cF
		aE = cG
		bb = cI
		aF = cJ
		goto l
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
	r = cF
	aE = cG
	bb = cI
	aF = cJ
	goto l
d:
	if a8 == 0 {
		r = a6
		aE = a7
		bb = a9
		aF = ba
		goto l
	}
	cF = a6
	cG = a7
	cH = a8
	cI = a9
	cJ = ba
	goto aC
I:
	if a3 == 0 {
		goto J
	}
	jK = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < jK {
		goto J
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = jL
	if jL != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
J:
	if a2 == 0 {
		goto K
	}
	jM = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < jM {
		goto K
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = jN
	if jN != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
K:
	if a5 == 0 {
		goto L
	}
	jO = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < jO {
		goto L
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = jP
	if jP != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
L:
	if a4 == 0 {
		goto M
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < jQ {
		goto M
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = jR
	if jR != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
M:
	if aW == 0 {
		goto N
	}
	jS = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < jS {
		goto N
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = jT
	if jT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
N:
	if aY == 0 {
		goto O
	}
	jU = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < jU {
		goto O
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = jV
	if jV != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
O:
	if aV == 0 {
		goto P
	}
	jW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < jW {
		goto P
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = jX
	if jX != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
P:
	if aU == 0 {
		a6 = b
		a7 = aX
		a8 = aZ
		a9 = a0
		ba = a1
		goto d
	}
	jY = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < jY {
		a6 = b
		a7 = aX
		a8 = aZ
		a9 = a0
		ba = a1
		goto d
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = jZ
	if jZ != 0 {
		a6 = b
		a7 = aX
		a8 = aZ
		a9 = a0
		ba = a1
		goto d
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	a6 = b
	a7 = aX
	a8 = aZ
	a9 = a0
	ba = a1
	goto d
a:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if cC == 0 {
		goto Q
	}
	jr = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < jr {
		goto Q
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = js
	if js != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
Q:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if cD == 0 {
		goto R
	}
	jt = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < jt {
		goto R
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = ju
	if ju != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
R:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if cE == 0 {
		goto S
	}
	jv = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < jv {
		goto S
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = jw
	if jw != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
S:
	if q == 0 {
		goto T
	}
	jx = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < jx {
		goto T
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = jy
	if jy != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
T:
	if l == 0 {
		goto U
	}
	jz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < jz {
		goto U
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = jA
	if jA != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	if n == 0 {
		goto V
	}
	jB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jB {
		goto V
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jC
	if jC != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
V:
	if p == 0 {
		goto W
	}
	jD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jD {
		goto W
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = jE
	if jE != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
W:
	if o == 0 {
		goto X
	}
	jF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jF {
		goto X
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jG
	if jG != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
X:
	if k == 0 {
		goto Y
	}
	jH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < jH {
		goto Y
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = jI
	if jI != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Y:
	jJ = m.G1
	Fn10711(m, jJ+42356, J, jJ+2414)
	a = m.M
	aU = C
	aV = D
	aW = E
	aX = F
	aY = G
	aZ = H
	a0 = I
	a1 = 0
	a2 = K
	a3 = L
	a4 = N
	a5 = O
	goto I
e:
	ak = 0
	C = ak
	D = ak
	E = ak
	F = f
	k = bB
	G = ak
	l = bC
	H = bD
	I = bE
	n = bF
	J = bG
	K = ak
	L = ak
	N = ak
	o = bH
	p = bI
	q = ak
	O = ak
	goto a
c:
	cB = 0
	bB = aA
	bC = cB
	bD = aB
	bE = aC
	bF = cB
	bG = aD
	bH = cB
	bI = cB
	goto e
aD:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = df
	fe = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < fe {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = fe + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = de
	ff = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < ff {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = ff + 1
bY:
	fg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fg {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fg + 1
bZ:
	fh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fh {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = fh + 1
b0:
	lj = m.G9
	if f == lj {
		goto aE
	}
	lk = m.G10
	if f == lk {
		goto aE
	}
	ll = m.G5
	if f != ll {
		goto b1
	}
aE:
	lm = m.G9
	fk = base.B2i32(f == lm)
b2:
	if fk == 0 {
		goto b3
	}
	ln = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(ln)+84))
	if fl&268435456 != 0 {
		goto b4
	}
	if fl&134217728 != 0 {
		goto b5
	}
b3:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b1
	lo = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[656])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = lp
	lq = m.G22
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	aH = Fn10701(m, lr, b+116, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aH
	fm = 932
	if aH == b1 {
		aA = b1
		aB = e
		aC = d
		aD = fm
		goto c
	}
	b2 = 0
	Fn10744(m, aH, b2, b2, b2)
	a = m.M
	fn = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fn {
		goto aF
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fo
	if fo != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	aA = b2
	aB = e
	aC = d
	aD = fm
	goto c
aG:
	li = *(*int32)(unsafe.Add(a, uint32(bT)+152))
	e8 = m.T0[li].(func(*base.Module, int32, int32) int32)(m, bT, 0)
	a = m.M
	if e8 != 0 {
		d = e8
		goto aD
	}
	e9 = 902
	fa = 0
	fb = m.G5
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < fc {
		aA = fa
		aB = e
		aC = fb
		aD = e9
		goto c
	}
	fd = m.G5
	*(*int32)(unsafe.Add(a, uint32(fd))) = fc + 1
	aA = fa
	aB = e
	aC = fd
	aD = e9
	goto c
m:
	f = *(*int32)(unsafe.Add(a, uint32(b)+184))
	eL = *(*int32)(unsafe.Add(a, uint32(b)+180))
	de = *(*int32)(unsafe.Add(a, uint32(b)+176))
	df = *(*int32)(unsafe.Add(a, uint32(b)+172))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+168))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+164))
	e = *(*int32)(unsafe.Add(a, uint32(b)+160))
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dg
	eM = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[657])))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[658])))
	if eN < 1 {
		goto aG
	}
	lc = *(*int32)(unsafe.Add(a, uint32(bT)+16))
	if lc != 16 {
		goto aG
	}
	eO = m.G1
	eP = eN + -1
	*(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[658]))) = eP
	be = *(*int32)(unsafe.Add(a, uint32(eO+967204+eP<<2)+3156))
	ea = 0
	*(*int64)(unsafe.Add(a, uint32(be)+8)) = ea
	*(*int64)(unsafe.Add(a, uint32(be))) = ea
	ld = m.Env.PyObject_Init(m, be, bT)
	a = m.M
	m.Env.PyObject_GC_Track(m, be)
	a = m.M
	d = be
	goto aD
at:
	switch l2 + -1 {
	case 0:
		eA = 0
		goto aH
	case 1:
		goto aI
	case 2:
		goto aJ
	case 3:
		goto aK
	case 4:
		goto aL
	case 5:
		goto aM
	case 6:
		goto b6
	default:
		goto bQ
	}
s:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bO == 0 {
		goto j
	}
	es = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < es {
		goto j
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = et
	if et != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	goto j
au:
	c0 = 0
	ku = m.G1
	kv = Fn10842(m, l3, l1+l2<<2, b+112, c0, b+160, l2, cS, ku+42369, c0)
	a = m.M
	if kv < c0 {
		goto s
	}
	kw = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if kw != 0 {
		goto b7
	}
	kx = m.G10
	ek = *(*int32)(unsafe.Add(a, uint32(kx)))
	if 1073741823 < ek {
		goto b8
	}
	ky = m.G10
	*(*int32)(unsafe.Add(a, uint32(ky))) = ek + 1
b8:
	kz = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = kz
b7:
	kA = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if kA != 0 {
		goto b9
	}
	kB = m.G10
	el = *(*int32)(unsafe.Add(a, uint32(kB)))
	if 1073741823 < el {
		goto ca
	}
	kC = m.G10
	*(*int32)(unsafe.Add(a, uint32(kC))) = el + 1
ca:
	kD = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = kD
b9:
	kE = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if kE != 0 {
		goto cb
	}
	kF = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[659])))
	em = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < em {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = em + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c1
cb:
	kG = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if kG != 0 {
		goto cd
	}
	kH = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[660])))
	en = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < en {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = en + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c2
cd:
	kI = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if kI != 0 {
		goto cf
	}
	kJ = m.G5
	eo = *(*int32)(unsafe.Add(a, uint32(kJ)))
	if 1073741823 < eo {
		goto cg
	}
	kK = m.G5
	*(*int32)(unsafe.Add(a, uint32(kK))) = eo + 1
cg:
	kL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = kL
cf:
	kM = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if kM != 0 {
		goto ch
	}
	kN = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[661])))
	ep = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < ep {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = ep + 1
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c3
ch:
	eq = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if eq != 0 {
		c4 = eq
		goto cj
	}
	kO = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[662])))
	er = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < er {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = er + 1
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bM
	c4 = bM
cj:
	if l2 != 0 {
		bR = c4
		goto m
	}
	kP = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if kP != 0 {
		bR = c4
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	bN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bN + 42369
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bN + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bN + 104833
	kQ = m.G12
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	kS = m.Env.PyErr_Format(m, kR, bN+104287, b+80)
	a = m.M
	goto s
av:
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	ej = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < ej {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = ej + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cZ
	goto au
aw:
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < ei {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = ei + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cY
	goto av
ax:
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < eh {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = eh + 1
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cX
	goto aw
ay:
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < eg {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = eg + 1
co:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cW
	goto ax
az:
	cV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ef = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < ef {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = ef + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cV
	goto ay
aA:
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ee = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < ee {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = ee + 1
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cU
	goto az
bP:
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ed = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < ed {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = ed + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cT
	goto aA
aH:
	da = *(*int32)(unsafe.Add(a, uint32(l1)))
	eB = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < eB {
		eC = eA
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = eB + 1
	kT = *(*int32)(unsafe.Add(a, uint32(b)+164))
	eC = kT
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = da
	if eC != 0 {
		goto ct
	}
	kU = m.G10
	eD = *(*int32)(unsafe.Add(a, uint32(kU)))
	if 1073741823 < eD {
		goto cu
	}
	kV = m.G10
	*(*int32)(unsafe.Add(a, uint32(kV))) = eD + 1
cu:
	kW = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = kW
ct:
	kX = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if kX != 0 {
		goto cv
	}
	kY = m.G10
	eE = *(*int32)(unsafe.Add(a, uint32(kY)))
	if 1073741823 < eE {
		goto cw
	}
	kZ = m.G10
	*(*int32)(unsafe.Add(a, uint32(kZ))) = eE + 1
cw:
	k0 = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = k0
cv:
	k1 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if k1 != 0 {
		goto cx
	}
	k2 = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[659])))
	eF = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < eF {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = eF + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = db
cx:
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if k3 != 0 {
		goto cz
	}
	k4 = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[660])))
	eG = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < eG {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = eG + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dc
cz:
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if k5 != 0 {
		goto cB
	}
	k6 = m.G5
	eH = *(*int32)(unsafe.Add(a, uint32(k6)))
	if 1073741823 < eH {
		goto cC
	}
	k7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(k7))) = eH + 1
cC:
	k8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = k8
cB:
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if k9 != 0 {
		goto cD
	}
	la = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[661])))
	eI = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < eI {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = eI + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dd
cD:
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if eJ != 0 {
		bR = eJ
		goto m
	}
	lb = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[662])))
	eK = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < eK {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = eK + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bQ
	bR = bQ
	goto m
aI:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ez {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = ez + 1
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bP
	eA = bP
	goto aH
aJ:
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < ey {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = ey + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c9
	goto aI
aK:
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < ex {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = ex + 1
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c8
	goto aJ
aL:
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ew = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < ew {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = ew + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c7
	goto aK
aM:
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ev = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < ev {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = ev + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c6
	goto aL
b6:
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	eu = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < eu {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = eu + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c5
	goto aM
bR:
	eQ = aG + 5883
	goto bS
bT:
	eR = 1
	goto bU
bV:
	eS = aG + 104833
	goto bW
b1:
	fi = 0
	fj = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if fi <= fj {
		fk = fj
		goto b2
	}
	aA = fi
	aB = e
	aC = d
	aD = 931
	goto c
b:
	jk = *(*int32)(unsafe.Add(a, uint32(bh)+92))
	cA = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = aq
	if cA == 0 {
		goto Z
	}
	jl = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < jl {
		goto Z
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = jm
	if jm != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
Z:
	if Y == 0 {
		goto aa
	}
	jn = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < jn {
		goto aa
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = jo
	if jo != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aa:
	bA = 0
	if Z == bA {
		bB = bA
		bC = T
		bD = e
		bE = d
		bF = U
		bG = V
		bH = W
		bI = X
		goto e
	}
	jp = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < jp {
		bB = bA
		bC = T
		bD = e
		bE = d
		bF = U
		bG = V
		bH = W
		bI = X
		goto e
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = jq
	if jq != 0 {
		bB = bA
		bC = T
		bD = e
		bE = d
		bF = U
		bG = V
		bH = W
		bI = X
		goto e
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	bB = bA
	bC = T
	bD = e
	bE = d
	bF = U
	bG = V
	bH = W
	bI = X
	goto e
f:
	d9 = 0
	T = aa
	U = d9
	V = bz
	W = d9
	X = d9
	goto b
n:
	d8 = 0
	T = d8
	U = d8
	V = cy
	W = cz
	X = d8
	goto b
aN:
	if iy != 0 {
		goto cM
	}
	ax = 948
	nN = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[663])))
	ao = Fn10694(m, nO)
	a = m.M
	if ao == 0 {
		bz = ax
		goto f
	}
	nP = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[664])))
	nQ = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	iA = *(*int32)(unsafe.Add(a, uint32(nQ)+72))
	if iA == 0 {
		goto cN
	}
	nR = m.T0[iA].(func(*base.Module, int32, int32) int32)(m, ao, iz)
	a = m.M
	B = nR
cO:
	if B != 0 {
		goto cP
	}
	iB = 0
	T = aa
	U = ao
	V = ax
	W = iB
	X = iB
	goto b
o:
	S = 0
	C = S
	D = S
	E = S
	F = s
	k = co
	G = S
	l = S
	H = c
	I = d
	n = S
	J = cp
	K = t
	L = x
	N = S
	o = S
	p = S
	q = S
	O = S
	goto a
aO:
	if f8 != 0 {
		goto cQ
	}
	f9 = 0
	dy = m.Env.PyList_New(m, f9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dy
	if dy != 0 {
		goto cR
	}
	co = f9
	cp = 961
	goto o
cS:
	P = 0
	C = P
	D = P
	E = P
	F = bj
	k = dw
	G = P
	l = P
	H = b3
	I = d
	n = P
	J = 957
	K = P
	L = dv
	N = P
	o = P
	p = P
	q = P
	O = P
	goto a
cT:
	y = 0
	C = y
	D = y
	E = y
	F = bf
	k = y
	G = y
	l = y
	H = e
	I = d
	n = y
	J = 937
	K = y
	L = dj
	N = y
	o = y
	p = y
	q = y
	O = y
	goto a
aP:
	*(*int32)(unsafe.Add(a, uint32(f5))) = 0
	mu = m.G9
	if c == mu {
		goto aQ
	}
	mv = m.G10
	if c == mv {
		goto aQ
	}
	mw = m.G5
	if c != mw {
		goto cU
	}
aQ:
	mx = m.G9
	f8 = base.B2i32(c == mx)
	goto aO
aR:
	lN = m.G5
	if e != lN {
		goto cV
	}
	fy = 0
	dl = m.Env.PyList_New(m, fy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dl
	lO = m.G5
	if dl != 0 {
		goto cW
	}
	aA = fy
	aB = lO
	aC = d
	aD = 940
	goto c
cX:
	fx = e + 4
	goto aR
p:
	lG = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[665])))
	fw = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < fw {
		dj = di
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = fw + 1
	lH = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[665])))
	dj = lI
cY:
	bg = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[666])))
	lK = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[667])))
	lL = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[668])))
	lM = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[669])))
	dk = Fn10693(m, bg+846708, lJ, d, lK, lL, lM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dk
	if dk == 0 {
		goto cT
	}
	f5 = b + 220
	s = bf
	c = e
	t = dk
	x = dj
	goto aP
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	fp = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[670])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = lw
	fq = b + 116
	lx = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[671])))
	ly = m.G27
	dh = *(*int32)(unsafe.Add(a, uint32(ly)+4))
	if lx != dh {
		goto c0
	}
	fr = 24
c1:
	lB = m.G27
	fs = *(*int32)(unsafe.Add(a, uint32(lB+fr)))
	if fs == 0 {
		goto aS
	}
	lC = m.G27
	lD = m.T0[fs].(func(*base.Module, int32, int32, int32, int32) int32)(m, lC, fq, -2147483646, 0)
	a = m.M
	aI = lD
c2:
	ft = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ft
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aI
	if aI != 0 {
		goto c3
	}
	aA = ft
	aB = e
	aC = d
	aD = 935
	goto c
b4:
	lu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(lu)+87)))
	if lv&16 == 0 {
		goto cX
	}
	bf = f
	goto p
b5:
	ls = *(*int32)(unsafe.Add(a, uint32(e)+4))
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(ls)+87)))
	if lt&16 != 0 {
		goto cZ
	}
	fx = e + 4
	goto aR
aS:
	lE = m.G27
	lF = m.Env.PyObject_VectorcallDict(m, lE, fq, int32(-2147483646), int32(0))
	a = m.M
	aI = lF
	goto c2
c0:
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+85)))
	if lz&8 == 0 {
		goto aS
	}
	lA = *(*int32)(unsafe.Add(a, uint32(dh)+28))
	fr = lA
	goto c1
c3:
	fu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fu {
		bf = aI
		goto p
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fv
	if fv != 0 {
		bf = aI
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	bf = aI
	goto p
cV:
	bh = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lQ = *(*int32)(unsafe.Add(a, uint32(bh)+92))
	dm = lQ
c4:
	ap = *(*int32)(unsafe.Add(a, uint32(dm)))
	if ap == 0 {
		goto c5
	}
	lR = m.G5
	if ap != lR {
		goto c6
	}
c5:
	fz = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	if fz != 0 {
		dm = fz
		goto c4
	}
	dn = 0
	aq = dn
	Y = dn
	Z = dn
c7:
	bi = m.Env.PyMemoryView_FromObject(m, e)
	a = m.M
	if bi == 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bi
	lT = m.G35
	b3 = Fn10701(m, lT, b+116, -2147483647)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fC {
		goto aU
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fD
	if fD != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aU:
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fE
	if b3 == fE {
		goto aT
	}
	fF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fF {
		goto aV
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fG
	if fG != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aV:
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fH
	if Y == fH {
		goto ab
	}
	fI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fI {
		goto ab
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fJ
	if fJ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ab:
	if aq == 0 {
		goto ac
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fK {
		goto ac
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fL
	if fL != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ac:
	if Z == 0 {
		goto ad
	}
	fM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fM {
		goto ad
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fN
	if fN != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ad:
	lU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(lU)+87)))
	if lV&16 != 0 {
		goto c8
	}
	bj = f
ae:
	mn = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[672])))
	f4 = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < f4 {
		dv = du
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = f4 + 1
	mo = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[672])))
	dv = mp
c9:
	dw = 0
	bk = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[666])))
	mr = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[667])))
	ms = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[668])))
	mt = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[673])))
	dx = Fn10693(m, bk+846724, mq, dw, mr, ms, mt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dx
	if dx == dw {
		goto cS
	}
	f5 = b + 216
	s = bj
	c = b3
	t = dx
	x = dv
	goto aP
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	lP = m.G5
	cF = b
	cG = f
	cH = lP
	cI = d
	cJ = dl
	goto aC
c6:
	fA = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fA {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = fA + 1
da:
	do = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < fB {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = fB + 1
db:
	lS = m.Env.PyException_GetTraceback(m, ap)
	a = m.M
	aq = ap
	Y = do
	Z = lS
	goto c7
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	fX = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[670])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = md
	fY = b + 116
	me = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[671])))
	mf = m.G35
	dt = *(*int32)(unsafe.Add(a, uint32(mf)+4))
	if me != dt {
		goto dc
	}
	fZ = 24
dd:
	mi = m.G35
	f0 = *(*int32)(unsafe.Add(a, uint32(mi+fZ)))
	if f0 == 0 {
		goto aW
	}
	mj = m.G35
	mk = m.T0[f0].(func(*base.Module, int32, int32, int32, int32) int32)(m, mj, fY, -2147483646, 0)
	a = m.M
	aJ = mk
de:
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f1
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aJ
	if aJ != 0 {
		goto df
	}
	w = 0
	C = w
	D = w
	E = w
	F = f
	k = f1
	G = w
	l = w
	H = b3
	I = d
	n = w
	J = 955
	K = w
	L = w
	N = w
	o = w
	p = w
	q = w
	O = w
	goto a
aT:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aa
	fO = *(*int32)(unsafe.Add(a, uint32(bh)+88))
	lW = m.G12
	b4 = 945
	if fO == aa {
		bz = b4
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(fO)+4))
	al = *(*int32)(unsafe.Add(a, uint32(lW)))
	if ar == al {
		goto af
	}
	lX = *(*int32)(unsafe.Add(a, uint32(al)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(lX)+84))
	if fP&67108864 == 0 {
		goto dg
	}
	lY = Fn10859(m, ar, al)
	a = m.M
	ds = lY
aX:
	if ds == 0 {
		bz = b4
		goto f
	}
af:
	fU = m.G1
	Fn10711(m, fU+42356, 945, fU+2414)
	a = m.M
	Fn10853(m, bh, b+220, b+212, b+216)
	a = m.M
	ma = m.G9
	if e == ma {
		goto dh
	}
	mb = m.G10
	if e != mb {
		goto di
	}
dh:
	mc = m.G9
	iy = base.B2i32(e == mc)
	goto aN
dg:
	lZ = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	l4 = *(*int32)(unsafe.Add(a, uint32(lZ)+84))
	if -1 < l4 {
		goto q
	}
	if -1 < fP {
		goto q
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(ar)+84))
	if l5&1073741824 == 0 {
		goto q
	}
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(al)+87)))
	if l6&64 == 0 {
		goto q
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ar)+172))
	if dp == 0 {
		goto dj
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(dp)+8))
	if fQ < 1 {
		bz = b4
		goto f
	}
	fR = fQ
	dq = dp + 16
dk:
	l7 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if l7 == al {
		goto af
	}
	fS = fR + -1
	if fS == 0 {
		bz = b4
		goto f
	}
	fR = fS
	dq = dq + 4
	goto dk
q:
	l9 = m.Env.PyErr_GivenExceptionMatches(m, ar, al)
	a = m.M
	ds = l9
	goto aX
dj:
	dr = ar
dl:
	if dr == 0 {
		goto dm
	}
	fT = *(*int32)(unsafe.Add(a, uint32(dr)+128))
	if fT != al {
		dr = fT
		goto dl
	}
	goto af
dm:
	l8 = m.G18
	ds = base.B2i32(al == l8)
	goto aX
di:
	fV = 0
	fW = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if fV <= fW {
		iy = fW
		goto aN
	}
	cy = 947
	cz = fV
	goto n
aW:
	ml = m.G35
	mm = m.Env.PyObject_VectorcallDict(m, ml, fY, int32(-2147483646), int32(0))
	a = m.M
	aJ = mm
	goto de
dc:
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(dt)+85)))
	if mg&8 == 0 {
		goto aW
	}
	mh = *(*int32)(unsafe.Add(a, uint32(dt)+28))
	fZ = mh
	goto dd
df:
	f2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f2 {
		bj = aJ
		goto ae
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = f3
	if f3 != 0 {
		bj = aJ
		goto ae
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	bj = aJ
	goto ae
cU:
	f6 = 0
	f7 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if f6 <= f7 {
		f8 = f7
		goto aO
	}
	co = f6
	cp = 960
	goto o
cQ:
	ga = 0
	my = m.G5
	if eL == my {
		ab = ga
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	gb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gb {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gb + 1
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = s
	mz = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[674])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	dz = 0
	z = m.Env.PyObject_VectorcallMethod(m, mA, b+112, int32(-2147483646), dz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = z
	gc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gc {
		goto aZ
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gd
	if gd != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aZ:
	ge = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ge
	gf = 967
	if z == ge {
		co = dz
		cp = gf
		goto o
	}
	gg = *(*int32)(unsafe.Add(a, uint32(z)+4))
	mB = m.G28
	mC = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[662])))
	if gg != mB {
		goto do
	}
	dA = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if dA&1 == 0 {
		goto dp
	}
	gh = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gh {
		bl = aK
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = gh + 1
	bl = aK
a0:
	gm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gm {
		goto a1
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gn
	if gn != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a1:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = b5
	gp = Fn10905(m, eL, bl)
	a = m.M
	if b5 <= gp {
		goto dq
	}
	dY = b5
	dZ = 968
a2:
	iu = dY
	iv = dZ
	iw = 0
	ix = bl
dr:
	aj = 0
	C = aj
	D = aj
	E = aj
	F = s
	k = iu
	G = aj
	l = aj
	H = c
	I = d
	n = aj
	J = iv
	K = t
	L = x
	N = aj
	o = iw
	p = aj
	q = aj
	O = ix
	goto a
cR:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = as
	aU = as
	aV = as
	aW = as
	aX = s
	aY = as
	aZ = c
	a0 = d
	a1 = dy
	a2 = t
	a3 = x
	a4 = as
	a5 = as
	goto I
aY:
	h = m.Env.PyList_New(m, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	if h != 0 {
		goto ds
	}
	iu = 0
	iv = 971
	iw = ga
	ix = ab
	goto dr
g:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = at
	if at == 0 {
		co = dz
		cp = gf
		goto o
	}
	bl = at
	goto a0
dt:
	gk = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if gi != 0 {
		goto du
	}
	gl = gk
dv:
	mL = m.Env.PyLong_FromLong(m, gl+1)
	a = m.M
	at = mL
	goto g
do:
	mI = m.G29
	if gg != mI {
		goto dw
	}
	om = *(*float64)(unsafe.Add(a, uint32(z)+8))
	mJ = m.Env.PyFloat_FromDouble(m, base.F64_add(om, float64(1)))
	a = m.M
	at = mJ
	goto g
dp:
	gi = dA & 2
	gj = int32(uint32(dA) >> 3)
	if gj == 1 {
		goto dt
	}
	if gj != 2 {
		goto dx
	}
	kq = int64(*(*uint32)(unsafe.Add(a, uint32(z)+16)))
	kr = int64(*(*uint32)(unsafe.Add(a, uint32(z)+12)))
	eb = kq<<30 | kr
	if gi != 0 {
		goto dy
	}
	ec = eb
dz:
	mD = m.Env.PyLong_FromLongLong(m, ec+1)
	a = m.M
	at = mD
	goto g
dx:
	mE = m.G28
	mF = *(*int32)(unsafe.Add(a, uint32(mE)+48))
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	mH = m.T0[mG].(func(*base.Module, int32, int32) int32)(m, aK, z)
	a = m.M
	at = mH
	goto g
dy:
	ec = 0 - eb
	goto dz
dw:
	mK = m.Env.PyNumber_Add(m, aK, z)
	a = m.M
	at = mK
	goto g
du:
	gl = 0 - gk
	goto dv
dq:
	if gp == 0 {
		ab = bl
		goto aY
	}
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b6
	mM = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[675])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = mN
	mO = m.G22
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	aL = Fn10701(m, mP, b+116, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aL
	gq = 969
	if aL == b6 {
		dY = b6
		dZ = gq
		goto a2
	}
	b7 = 0
	Fn10744(m, aL, b7, b7, b7)
	a = m.M
	gr = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gr {
		goto a3
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gs
	if gs != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	dY = b7
	dZ = gq
	goto a2
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = c
	gt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gt {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gt + 1
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = s
	mQ = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[676])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	gu = 0
	Q = m.Env.PyObject_VectorcallMethod(m, mR, b+112, int32(-2147483646), gu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = Q
	gv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gv {
		goto a4
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gw
	if gw != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a4:
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = gx
	gy = 972
	if Q == gx {
		goto ag
	}
	gz = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	mS = m.G32
	if gz == mS {
		goto dB
	}
	mT = m.G31
	if gz != mT {
		goto dC
	}
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = Q
	gA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if gA <= 1073741823 {
		goto dD
	}
	cc = Q
	cd = 0
	bm = 0
ah:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bn
	gF = m.G5
	gG = m.G10
	gH = m.G9
	gI = base.B2i32(bS == gH)
	dC = base.B2i32(bd == gH)
	gJ = dC | (base.B2i32(bd == gG) | base.B2i32(bd == gF))
	gK = b + 116
	ae = cc
	au = bn
	af = bn
	av = cd
	ag = bn
	ah = bn
dE:
	if bm != 0 {
		goto dF
	}
	mW = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	mX = m.G32
	gL = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if mW != mX {
		goto dG
	}
	if gL <= av {
		goto r
	}
	mY = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(mY+av<<2)))
	gM = *(*int32)(unsafe.Add(a, uint32(dD)))
	if gM < 1073741824 {
		gO = gM
		dF = dD
		goto a5
	}
	ce = dD
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ce
	g = ce
	gT = av + 1
dH:
	if au == 0 {
		goto ai
	}
	gU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gU {
		goto ai
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gV
	if gV != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	m2 = m.G9
	if g == m2 {
		goto a7
	}
	m3 = m.G10
	if g == m3 {
		goto a7
	}
	m4 = m.G5
	if g != m4 {
		goto dI
	}
a7:
	m5 = m.G9
	gY = base.B2i32(g == m5)
dJ:
	if gY != 0 {
		goto a8
	}
	if gJ != 0 {
		g1 = dC
		goto dK
	}
	gZ = 0
	g0 = m.Env.PyObject_IsTrue(m, bd)
	a = m.M
	if g0 < gZ {
		g2 = gZ
		goto a9
	}
	g1 = g0
dK:
	if g1 != 0 {
		goto a8
	}
	dR = ag
	dS = af
	dT = ah
ba:
	nH = *(*int32)(unsafe.Add(a, uint32(b)+216))
	ae = nH
	au = g
	af = dS
	av = gT
	ag = dR
	ah = dT
	goto dE
ag:
	ai = 0
	C = ai
	D = ai
	E = ai
	F = s
	k = gu
	G = ai
	l = ai
	H = c
	I = d
	n = ai
	J = gy
	K = t
	L = x
	N = h
	o = ai
	p = ai
	q = ai
	O = ab
	goto a
bb:
	if 1073741823 < dB {
		cc = b9
		cd = ca
		bm = cb
		goto ah
	}
	gE = dB + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gE
	if gE != 0 {
		cc = b9
		cd = ca
		bm = cb
		goto ah
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	cc = b9
	cd = ca
	bm = cb
	goto ah
dC:
	b8 = m.Env.PyObject_GetIter(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = b8
	if b8 == 0 {
		goto ag
	}
	mU = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(mU)+112))
	if gD == 0 {
		goto ag
	}
	mV = *(*int32)(unsafe.Add(a, uint32(Q)))
	b9 = b8
	dB = mV
	ca = -1
	cb = gD
	goto bb
dD:
	gB = gA + 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gB
	gC = 0
	b9 = Q
	dB = gB
	ca = gC
	cb = gC
	goto bb
bc:
	C = ah
	D = ag
	E = g
	F = s
	k = in
	G = af
	l = io
	H = c
	I = d
	n = ip
	J = iq
	K = t
	L = x
	N = h
	o = ir
	p = is
	q = it
	O = ab
	goto a
bd:
	cn = 0
	in = ik
	io = cn
	ip = cn
	iq = il
	ir = im
	is = cn
	it = cn
	goto bc
h:
	ik = by
	il = 974
	im = 0
	goto bd
be:
	ij = 0
	in = ie
	io = ij
	ip = ij
	iq = ig
	ir = ih
	is = ii
	it = id
	goto bc
aj:
	ia = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ia {
		goto bf
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ib
	if ib != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bf:
	nI = Fn10874(m)
	a = m.M
	if nI != 0 {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dV
	nJ = m.G1
	nK = m.G22
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	nM = m.Env.PyErr_Format(m, nL, nJ+45284, b+64)
	a = m.M
dL:
	ic = 0
	id = dW
	ie = 0
	ig = 974
	ih = ic
	ii = ic
	goto be
i:
	cm = 0
	C = j
	D = u
	E = g
	F = s
	k = bv
	G = ac
	l = cm
	H = c
	I = d
	n = cm
	J = bw
	K = t
	L = x
	N = h
	o = bx
	p = cm
	q = cm
	O = ab
	goto a
ak:
	bv = dU
	bw = dP
	bx = 0
	goto i
dM:
	bu = 0
	C = aw
	D = u
	E = g
	F = s
	k = dQ
	G = an
	l = bu
	H = c
	I = d
	n = bu
	J = 980
	K = t
	L = x
	N = h
	o = bu
	p = bu
	q = bu
	O = ab
	goto a
r:
	gQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gQ {
		goto bg
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gR
	if gR != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	gS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gS {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = gS + 1
dN:
	aU = ah
	aV = ag
	aW = au
	aX = s
	aY = af
	aZ = c
	a0 = d
	a1 = h
	a2 = t
	a3 = x
	a4 = h
	a5 = ab
	goto I
dF:
	dG = m.T0[bm].(func(*base.Module, int32) int32)(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dG
	if dG != 0 {
		g = dG
		gT = av
		goto dH
	}
	gP = m.Env.PyErr_Occurred(m)
	a = m.M
	if gP == 0 {
		goto r
	}
	mZ = m.G23
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	m1 = Fn10733(m, gP, m0)
	a = m.M
	if m1 != 0 {
		goto dO
	}
	aM = 0
	C = ah
	D = ag
	E = au
	F = s
	k = aM
	G = af
	l = aM
	H = c
	I = d
	n = aM
	J = gy
	K = t
	L = x
	N = h
	o = aM
	p = aM
	q = aM
	O = ab
	goto a
a5:
	*(*int32)(unsafe.Add(a, uint32(dF))) = gO + 1
	ce = dF
	goto a6
dG:
	if gL <= av {
		goto r
	}
	dE = *(*int32)(unsafe.Add(a, uint32(ae+av<<2+16)))
	gN = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < gN {
		ce = dE
		goto a6
	}
	gO = gN
	dF = dE
	goto a5
dO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
bh:
	goto dM
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g
	g3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < g3 {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = g3 + 1
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = x
	m6 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[677])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	i = m.Env.PyObject_VectorcallMethod(m, m7, b+112, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = i
	g4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < g4 {
		goto bi
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = g5
	if g5 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bi:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = am
	if i == am {
		by = am
		goto h
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	m8 = m.G31
	if g6 == m8 {
		goto dQ
	}
	m9 = m.G32
	if g6 != m9 {
		goto dR
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if g7 != 3 {
		bp = g7
		goto bj
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(g8)))
	g9 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < g9 {
		dH = g8
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = g9 + 1
	na = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dH = na
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bo
	cf = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ha {
		hb = dH
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = ha + 1
	nb = *(*int32)(unsafe.Add(a, uint32(i)+12))
	hb = nb
dT:
	dI = *(*int32)(unsafe.Add(a, uint32(hb)+8))
	hc = *(*int32)(unsafe.Add(a, uint32(dI)))
	if hc <= 1073741823 {
		dL = dI
		hj = cf
		hk = bo
		hl = hc
		goto bk
	}
	dM = dI
	dN = cf
	dO = bo
bl:
	hm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hm {
		goto bm
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hn
	if hn != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	j = dM
	u = dN
	ac = dO
al:
	if af == 0 {
		goto am
	}
	hu = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hu {
		goto am
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hv
	if hv != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
am:
	hw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = hw
	if ag == hw {
		goto an
	}
	hx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hx {
		goto an
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hy
	if hy != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
an:
	if ah == 0 {
		goto ao
	}
	hz = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hz {
		goto ao
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hA
	if hA != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ao:
	np = m.G9
	if u == np {
		goto bn
	}
	nq = m.G10
	if u == nq {
		goto bn
	}
	nr = m.G5
	if u != nr {
		goto dU
	}
bn:
	ns = m.G9
	hD = base.B2i32(u == ns)
dV:
	if hD != 0 {
		goto bo
	}
	if gJ != 0 {
		hG = dC
		goto dW
	}
	hE = 0
	hF = m.Env.PyObject_IsTrue(m, bd)
	a = m.M
	if hF < hE {
		hH = hE
		goto bp
	}
	hG = hF
dW:
	if hG == 0 {
		goto bo
	}
	nt = m.G1
	dP = 976
	ci = m.Env.PyObject_Repr(m, g)
	a = m.M
	if ci != 0 {
		goto dX
	}
	dU = am
	goto ak
a9:
	ik = g2
	il = 973
	im = 0
	goto bd
dI:
	gW = 0
	gX = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if gX < gW {
		g2 = gW
		goto a9
	}
	gY = gX
	goto dJ
dR:
	A = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if A == 0 {
		by = am
		goto h
	}
	ho = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ho {
		goto bq
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hp
	if hp != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bq:
	hq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = hq
	nj = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(nj)+112))
	br = m.T0[ch].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = br
	nk = m.G1
	if br != 0 {
		goto dY
	}
	dV = nk + 21920
	dW = hq
	dX = 0
	goto aj
bk:
	*(*int32)(unsafe.Add(a, uint32(dL))) = hl + 1
	dM = dL
	dN = hj
	dO = hk
	goto bl
dZ:
	bq = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bq
	hg = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < hg {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = hg + 1
d0:
	cg = *(*int32)(unsafe.Add(a, uint32(i)+20))
	hh = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < hh {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = hh + 1
d1:
	dK = *(*int32)(unsafe.Add(a, uint32(i)+24))
	hi = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741824 <= hi {
		dM = dK
		dN = cg
		dO = bq
		goto bl
	}
	dL = dK
	hj = cg
	hk = bq
	hl = hi
	goto bk
bj:
	if bp < 4 {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 3
	nc = m.G1
	nd = m.G22
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	nf = m.Env.PyErr_Format(m, ne, nc+104371, b+32)
	a = m.M
	by = am
	goto h
dQ:
	hd = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if hd == 3 {
		goto dZ
	}
	bp = hd
	goto bj
d2:
	dJ = 0
	if bp < dJ {
		by = dJ
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bp
	he = m.G1
	if bp == 1 {
		goto d3
	}
	hf = 21920
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = he + hf
	ng = m.G22
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	ni = m.Env.PyErr_Format(m, nh, he+45284, b+48)
	a = m.M
	by = dJ
	goto h
d3:
	hf = 104833
	goto d4
dY:
	nl = m.G1
	aN = m.T0[ch].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if aN == 0 {
		dV = nl + 104833
		dW = 0
		dX = 1
		goto aj
	}
	nm = m.G1
	bs = m.T0[ch].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if bs == 0 {
		dV = nm + 21920
		dW = aN
		dX = 2
		goto aj
	}
	hr = 0
	nn = m.T0[ch].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	no = Fn10872(m, nn, 3)
	a = m.M
	if !(hr <= no) {
		id = aN
		ie = A
		ig = 974
		ih = hr
		ii = bs
		goto be
	}
	hs = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hs {
		j = bs
		u = aN
		ac = br
		goto al
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ht
	if ht != 0 {
		j = bs
		u = aN
		ac = br
		goto al
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	j = bs
	u = aN
	ac = br
	goto al
bo:
	nB = m.G9
	if j == nB {
		goto br
	}
	nC = m.G10
	if j == nC {
		goto br
	}
	nD = m.G5
	if j != nD {
		goto d5
	}
br:
	nE = m.G9
	hU = base.B2i32(j == nE)
d6:
	if hU != 0 {
		goto bs
	}
	if gI|(base.B2i32(bS == gG)|base.B2i32(bS == gF)) != 0 {
		hX = gI
		goto d7
	}
	hV = 0
	hW = m.Env.PyObject_IsTrue(m, bS)
	a = m.M
	if hW < hV {
		hY = hV
		goto bt
	}
	hX = hW
d7:
	if hX != 0 {
		goto bs
	}
	dR = u
	dS = ac
	dT = j
	goto ba
dX:
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[678])))
	nv = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	nw = m.G27
	if nv == nw {
		aO = ci
		goto d8
	}
	hI = Fn10877(m, ci, nu)
	a = m.M
	if hI == 0 {
		dU = am
		goto ak
	}
	aO = hI
d8:
	nx = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[679])))
	aP = m.Env.PyUnicode_Concat(m, ny, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aP
	if aP != 0 {
		goto d9
	}
	cj = 0
	C = j
	D = u
	E = g
	F = s
	k = am
	G = ac
	l = cj
	H = c
	I = d
	n = cj
	J = dP
	K = t
	L = x
	N = h
	o = cj
	p = cj
	q = aO
	O = ab
	goto a
bp:
	bv = 0
	bw = 975
	bx = hH
	goto i
dU:
	hB = 0
	hC = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if hC < hB {
		hH = hB
		goto bp
	}
	hD = hC
	goto dV
d9:
	hJ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < hJ {
		goto bu
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = hK
	if hK != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bu:
	hL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hL
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aP
	nz = m.G22
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	aQ = Fn10701(m, nA, b+116, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aQ
	hM = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hM {
		goto bv
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hN
	if hN != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bv:
	hO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = hO
	if aQ == hO {
		dU = hL
		goto ak
	}
	ck = 0
	Fn10744(m, aQ, ck, ck, ck)
	a = m.M
	hP = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < hP {
		goto bw
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = hQ
	if hQ != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bw:
	hR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = hR
	bv = ck
	bw = dP
	bx = hR
	goto i
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ac
	hZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hZ
	an = Fn10701(m, t, gK, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = an
	if an != 0 {
		goto ea
	}
	bv = hZ
	bw = 978
	bx = 0
	goto i
bt:
	bv = hY
	bw = 977
	bx = 0
	goto i
d5:
	hS = 0
	hT = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if hT < hS {
		hY = hS
		goto bt
	}
	hU = hT
	goto d6
ea:
	h0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < h0 {
		goto bx
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = h1
	if h1 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dQ
	aw = Fn10701(m, t, gK, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aw
	if aw == 0 {
		bt = 0
		C = j
		D = u
		E = g
		F = s
		k = dQ
		G = an
		l = bt
		H = c
		I = d
		n = bt
		J = 979
		K = t
		L = x
		N = h
		o = bt
		p = bt
		q = bt
		O = ab
		goto a
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < h2 {
		goto by
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = h3
	if h3 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
by:
	R = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = R
	if R == 0 {
		goto bh
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < h4 {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = h4 + 1
eb:
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = an
	h5 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < h5 {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = h5 + 1
ec:
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = aw
	h6 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if h6 <= cl {
		goto bz
	}
	if cl <= h6>>1 {
		goto bz
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < h7 {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = h7 + 1
ed:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cl + 1
	nF = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(nF+cl<<2))) = R
ee:
	h8 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < h8 {
		goto bA
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = h9
	if h9 != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	dR = u
	dS = an
	dT = aw
	goto ba
bz:
	nG = m.Env.PyList_Append(m, h, R)
	a = m.M
	if nG == -1 {
		goto bh
	}
	goto ee
cM:
	jd = m.Env.PyThreadState_Get(m)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(b)+216))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+220))
	cv = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if cv == 0 {
		goto bB
	}
	ok = *(*int32)(unsafe.Add(a, uint32(cv)+20))
	if ok == aT {
		goto bB
	}
	ol = m.Env.PyException_SetTraceback(m, cv, aT)
	a = m.M
bB:
	cw = *(*int32)(unsafe.Add(a, uint32(jd)+88))
	*(*int32)(unsafe.Add(a, uint32(jd)+88)) = cv
	if cw == 0 {
		goto ap
	}
	je = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < je {
		goto ap
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = jf
	if jf != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
ap:
	if cu == 0 {
		goto aq
	}
	jg = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < jg {
		goto aq
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = jh
	if jh != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
aq:
	if aT == 0 {
		goto ar
	}
	ji = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ji {
		goto ar
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = jj
	if jj != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ar:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cx
	cy = 953
	cz = cx
	goto n
cN:
	nS = m.Env.PyObject_GetAttr(m, ao, iz)
	a = m.M
	B = nS
	goto cO
cP:
	iC = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < iC {
		goto bC
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = iD
	if iD != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bC:
	nT = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[680])))
	d0 = *(*int32)(unsafe.Add(a, uint32(fx)))
	nU = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	iF = *(*int32)(unsafe.Add(a, uint32(nU)+72))
	if iF == 0 {
		goto ef
	}
	nV = m.T0[iF].(func(*base.Module, int32, int32) int32)(m, d0, iE)
	a = m.M
	v = nV
eg:
	if v != 0 {
		goto eh
	}
	iG = 0
	T = aa
	U = iG
	V = ax
	W = iG
	X = B
	goto b
ef:
	nW = m.Env.PyObject_GetAttr(m, d0, iE)
	a = m.M
	v = nW
	goto eg
eh:
	d1 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	nX = m.G27
	if d1 != nX {
		goto ei
	}
	iH = *(*int32)(unsafe.Add(a, uint32(v)))
	if iH <= 1073741823 {
		goto ej
	}
	ad = v
as:
	iK = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[681])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = oa
	ob = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[682])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ob
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ad
	oc = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	iL = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	ay = Fn10918(m, b+200, oc+88, iL<<25>>31+int32(uint32(iL)>>2)&7)
	a = m.M
	if ay != 0 {
		goto ek
	}
	T = aa
	U = 0
	V = ax
	W = ad
	X = B
	goto b
bD:
	if 1073741823 < d2 {
		ad = cr
		goto as
	}
	iJ = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = iJ
	if iJ != 0 {
		ad = cr
		goto as
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	ad = cr
	goto as
ei:
	nY = m.G28
	if d1 != nY {
		goto el
	}
	nZ = m.G28
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)+44))
	n1 = m.T0[n0].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	cq = n1
bE:
	if cq != 0 {
		goto em
	}
	T = aa
	U = v
	V = ax
	W = 0
	X = B
	goto b
ej:
	iI = iH + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = iI
	d2 = iI
	cr = v
	goto bD
el:
	n2 = m.G29
	if d1 == n2 {
		n3 = m.G29
		n4 = *(*int32)(unsafe.Add(a, uint32(n3)+44))
		n5 = m.T0[n4].(func(*base.Module, int32) int32)(m, v)
		a = m.M
		cq = n5
		goto bE
	}
	n6 = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[678])))
	n8 = m.Env.PyObject_Format(m, v, n7)
	a = m.M
	cq = n8
	goto bE
em:
	n9 = *(*int32)(unsafe.Add(a, uint32(v)))
	d2 = n9
	cr = cq
	goto bD
ek:
	iM = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < iM {
		goto bF
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = iN
	if iN != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bF:
	od = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[662])))
	aR = Fn10903(m, bR, oe)
	a = m.M
	if aR == 0 {
		T = aa
		U = ay
		V = 951
		W = 0
		X = B
		goto b
	}
	of = *(*int32)(unsafe.Add(a, uint32(B)+4))
	og = m.G21
	if of == og {
		goto en
	}
	iS = -2147483646
	cs = 0
	iT = b + 112 | 4
	aS = B
eo:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aR
	oh = m.G42
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = oi
	oj = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[683])))
	if az == 0 {
		T = cs
		U = ay
		V = ax
		W = aR
		X = aS
		goto b
	}
	iU = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < iU {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = iU + 1
ep:
	ct = m.Env.PyObject_Vectorcall(m, aS, iT, iS, az)
	a = m.M
	Fn10673(m, cs)
	a = m.M
	iV = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < iV {
		goto bG
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = iW
	if iW != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bG:
	iX = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < iX {
		goto bH
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = iY
	if iY != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bH:
	iZ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < iZ {
		goto bI
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = i0
	if i0 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bI:
	i1 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < i1 {
		goto bJ
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = i2
	if i2 != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bJ:
	if ct != 0 {
		goto eq
	}
	cy = ax
	cz = 0
	goto n
en:
	d3 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	iO = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < iO {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = iO + 1
er:
	iP = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < iP {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = iP + 1
es:
	iQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iQ {
		goto bK
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = iR
	if iR != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bK:
	iS = 3
	cs = d4
	iT = b + 112
	aS = d3
	goto eo
eq:
	i3 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < i3 {
		goto bL
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = i4
	if i4 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
bL:
	i5 = 0
	i6 = m.Env.PyList_New(m, i5)
	a = m.M
	if i6 == 0 {
		cy = 952
		cz = i5
		goto n
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	i7 = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < i7 {
		goto bM
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = i8
	if i8 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	i9 = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < i9 {
		goto bN
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = ja
	if ja != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	jb = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < jb {
		goto bO
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = jc
	if jc != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	Fn10862(m, bh, Y, aq, Z)
	a = m.M
	a6 = b
	a7 = f
	a8 = e
	a9 = d
	ba = i6
	goto d
}
