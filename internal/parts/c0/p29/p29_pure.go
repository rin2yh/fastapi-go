//go:build !arm64 && !amd64

package p29

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p28"
	"unsafe"
)

func Fn3448(m *base.Module, l0 int32) int32 {
	a := m.M
	var jZ, n, j0, c1, j1, j2, j3, c2, c3, bM, cb, c4, c5, c6, c7, c8 int32
	var c9, cc, j4, j5, j6, j7, cd, da, ce, db, j8, dc, cf, j9, dd, ka int32
	var de, df, dg, dh, di, dj, dk, cg, G, a6, dl, dm, ch, kb, kc, aV int32
	var bN, aF, kd, ke, dn, do, kf, dp, dq, ci, a7, kg, kh, cj, bO, ck int32
	var cl, bP, bQ, cm, cn, bR, co, ki, kj, dr, ds, bS, kk, bT, dt, du int32
	var kl, dv, dw, cp, bU, dx, dy, dz, cq, cr, dA, dB, dC, dD, dE, cs int32
	var dF, km, kn, ko, dG, bV, kp, dH, dI, kq, dJ, kr, dK, a8, dL, dM int32
	var dN, dO, ks, kt, ct, ku, kv, kw, dP, dQ, dR, dS, dT, dU, dV, kx int32
	var ky, kz, kA, kB, cu, kC, kD, kE, kF, cv, kG, kH, dW, kI, kJ, kK int32
	var kL, kM, kN, kO, kP, kQ, kR, aG, cw, kS, kT, kU, kV, kW, kX, bW int32
	var aW, dX, dY, kY, kZ, k0, dZ, d0, a9, k1, k2, aX, d1, k3, k4, k5 int32
	var d2, d3, d4, k6, cx, k7, aH, d5, k8, d6, aY, d7, k9, la, lb, d8 int32
	var d9, ea, eb, cy, lc, ld, ec, le, aI, ed, lf, ee, aZ, ef, lg, lh int32
	var li, eg, eh, ei, ej, cz, lj, lk, ek, ll, aJ, el, lm, em, a0, cA int32
	var ln, lo, lp, en, eo, ep, eq, lq, lr, z, er, bX, J, es, et, cB int32
	var W, cC, eu, ls, lt, Z, ev, lu, lv, ew, ex, lw, lx, aK, ly, ey int32
	var ez, lz, lA, lB, eA, eB, eC, eD, eE, eF, eG, eH, lC, lD, A, eI int32
	var K, eJ, eK, X, eL, cD, eM, lE, lF, aa, eN, lG, lH, eO, eP, eQ int32
	var lI, lJ, aL, cE, cF, cG, cH, eR, lK, eS, eT, lL, lM, lN, eU, eV int32
	var eW, eX, eY, eZ, e0, e1, lO, lP, B, e2, L, e3, e4, ba, e5, Y int32
	var e6, cI, e7, lQ, lR, ab, e8, lS, lT, e9, fa, lU, lV, aM, lW, fb int32
	var fc, lX, lY, lZ, fd, fe, ff, fg, fh, fi, fj, fk, l1, l2, ae, l3 int32
	var fl, l4, fm, l5, l6, aN, fn, fo, C, fp, fq, fr, fs, bY, i, ft int32
	var fu, cJ, j, cK, fv, l7, l8, b, fw, l9, ma, fx, fy, fz, bb, mb int32
	var mc, md, me, ac, mf, mg, cL, fA, mh, mi, mj, fB, mk, ml, fC, fD int32
	var fE, fF, fG, bc, mm, mn, mo, mp, af, mq, mr, ms, mt, fH, mu, mv int32
	var fI, fJ, fK, fL, fM, bd, mw, mx, my, mz, ag, mA, mB, mC, mD, fN int32
	var mE, mF, fO, fP, fQ, fR, fS, be, mG, mH, mI, mJ, ah, mK, mL, mM int32
	var mN, fT, mO, mP, fU, fV, fW, fX, fY, bf, mQ, mR, mS, mT, ai, mU int32
	var mV, mW, mX, fZ, mY, mZ, f0, f1, f2, f3, f4, bg, m0, m1, m2, m3 int32
	var aj, m4, m5, m6, m7, f5, m8, m9, f6, f7, f8, f9, ga, bh, na, nb int32
	var nc, nd, ak, ne, nf, ng, nh, gb, ni, nj, gc, gd, ge, gf, nk, nl int32
	var a1, aO, gg, gh, nm, nn, no, gi, np, nq, gj, gk, gl, gm, gn, gp int32
	var bi, nr, ns, nt, nu, al, nv, nw, nx, ny, gq, nz, nA, gr, gs, gt int32
	var gu, gv, gw, bj, nB, nC, nD, nE, am, nF, nG, nH, nI, gx, nJ, nK int32
	var gy, gz, gA, gB, cM, gC, bk, nL, nM, nN, nO, a2, nP, gD, nQ, nR int32
	var aP, gE, gF, nS, nT, nU, gG, nV, nW, gH, gI, gJ, gK, gL, gM, bl int32
	var nX, nY, nZ, n0, an, n1, n2, n3, n4, gN, n5, n6, gO, gP, gQ, gR int32
	var gS, gT, bm, n7, n8, n9, oa, ao, ob, oc, od, oe, gU, of, og, gV int32
	var gW, gX, gY, gZ, bn, oh, oi, oj, ok, ap, ol, om, on, oo, g0, op int32
	var oq, g1, g2, g3, g4, g5, g6, bo, or, os, ot, ou, aq, ov, ow, ox int32
	var oy, g7, oz, oA, g8, g9, ha, hb, hc, bp, oB, oC, oD, oE, ar, oF int32
	var oG, oH, oI, hd, oJ, oK, he, hf, hg, hh, hi, hj, bq, oL, oM, oN int32
	var oO, as, oP, oQ, oR, oS, hk, oT, oU, hl, hm, hn, ho, hp, hq, br int32
	var oV, oW, oX, oY, at, oZ, o0, o1, o2, hr, o3, o4, hs, ht, hu, hv int32
	var hw, bs, o5, o6, o7, o8, au, o9, pa, pb, pc, hx, pd, pe, hy, hz int32
	var hA, hB, hC, hD, bt, pf, pg, ph, pi, ad, pj, pk, cN, hE, pl, pm int32
	var pn, hF, po, pp, hG, hH, hI, hJ, hK, pq, pr, aQ, ps, hL, hM, pt int32
	var pu, pv, hN, hO, hP, hQ, hR, hS, hT, hU, pw, px, a3, D, cO, hV int32
	var hW, hX, bZ, p, hY, hZ, h0, x, h1, cP, h2, py, pz, o, h3, pA int32
	var pB, h4, h5, h6, bu, pC, pD, pE, pF, av, pG, pH, pI, pJ, h7, pK int32
	var pL, h8, h9, ia, ib, ic, bv, pM, pN, pO, pP, H, pQ, b0, pR, pS int32
	var id, b1, pT, pU, aw, pV, ie, pW, ig, pX, pY, cQ, ih, ii, pZ, p0 int32
	var p1, p2, p3, ij, p4, p5, ik, il, im, in, io, bw, p6, p7, p8, p9 int32
	var I, qa, b2, qb, qc, ip, iq, qd, qe, ax, qf, ir, qg, is, qh, qi int32
	var cR, it, iu, qj, qk, ql, qm, qn, iv, qo, qp, iw, ix, iy, iz, qq int32
	var qr, aR, qs, iA, iB, qt, qu, qv, iC, iD, iE, iF, iG, iH, iI, iJ int32
	var qw, qx, a4, E, iK, iL, iM, iN, cS, y, iO, iP, iQ, iR, F, cT int32
	var iS, qy, qz, r, iT, qA, qB, iU, iV, iW, iX, bx, qC, qD, qE, qF int32
	var ay, qG, qH, qI, qJ, iY, qK, qL, iZ, i0, i1, i2, i3, i4, by, qM int32
	var qN, qO, qP, az, qQ, qR, qS, qT, i5, qU, qV, i6, i7, i8, i9, ja int32
	var jb, bz, qW, qX, qY, qZ, aA, q0, q1, q2, q3, jc, q4, q5, jd, je int32
	var jf, jg, jh, q6, q7, aS, ji, q8, jj, jk, q9, ra, rb, jl, jm, jn int32
	var jo, jp, jq, jr, js, a5, jt, ju, rc, rd, re, jv, jw, S, T, U int32
	var V, jx, jy, jz, jA, jB, jC, cU, cV, jD, aB, aC, aD, aE, jE, s int32
	var q, t, u, v, w, jF, jG, cW, c, d, e, f, g, h, jH, jI int32
	var bA, bB, bC, bD, bE, N, O, P, Q, R, jJ, jK, bF, bG, bH, bI int32
	var b3, b4, b5, b6, jL, jM, bJ, bK, bL, b7, b8, b9, jN, jO, aT, aU int32
	var jP, jQ, jR, rf, rg, rh, cX, cY, jS, jT, k, l, ri, jU, rj, rk int32
	var cZ, jV, ca, rl, jW, jX, rm, rn, ro, rp, rq, rr, jY, c0 int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = j8, ly, lK, lW, mf, mq, mA, mK, mU, m4, ne, nv, nF, nP, n1, ob
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ol, ov, oF, oP, oZ, o9, pj, ps, pG, pQ, qa, qs, qG, qQ, q0, q8
	jZ = m.G0
	n = jZ - 256
	m.G0 = n
	j0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[0])))
	if c1 == 0 {
		goto aY
	}
	if c1 != l0 {
		goto aZ
	}
	c0 = 0
o:
	m.G0 = n + 256
	return c0
aY:
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c2 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c2 + 1
a0:
	c3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[0]))) = l0
	bM = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[1]))) = bM
	cb = 0
	if bM != 0 {
		goto a1
	}
	k = cb
	l = 1
b:
	ri = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[0])))
	if jU == 0 {
		goto a2
	}
	rj = m.G1
	rk = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[1])))
	if k^1|base.B2i32(rk == 0) != 0 {
		ca = jU
		goto a3
	}
	cZ = m.G1
	Fn3470(m, cZ+22798, l, cZ+1529)
	a = m.M
	jV = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[0])))
	if jV == 0 {
		goto g
	}
	ca = jV
a3:
	rl = m.G1
	*(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[0]))) = 0
	jW = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < jW {
		goto g
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = jX
	if jX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
g:
	rq = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[0])))
	if rr != 0 {
		goto a4
	}
	jY = -1
a5:
	c0 = jY
	goto o
aZ:
	j1 = m.G1
	j2 = m.G6
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	m.Env.PyErr_SetString(m, j3, j1+95510)
	a = m.M
	c0 = -1
	goto o
a1:
	c4 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < c4 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = c4 + 1
a6:
	c5 = m.G1
	c6 = m.Env.PyImport_AddModuleRef(m, c5+20492)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[2]))) = c6
	if c6 == 0 {
		k = cb
		l = 1
		goto b
	}
	c7 = m.G1
	c8 = m.Env.PyImport_AddModuleRef(m, c7+64981)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[3]))) = c8
	if c8 == 0 {
		k = cb
		l = 1
		goto b
	}
	c9 = 0
	cc = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[0])))
	j5 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[2])))
	j6 = m.Env.PyObject_SetAttrString(m, j4, cc+83040, j5)
	a = m.M
	if !(c9 <= j6) {
		k = c9
		l = 1
		goto b
	}
	j7 = m.G7
	cd = *(*int32)(unsafe.Add(a, uint32(j7)))
	if cd&-65536 == 51314688 {
		goto a7
	}
	da = 16
	*(*int32)(unsafe.Add(a, uint32(n+32))) = int32(uint32(cd) >> 24)
	*(*int32)(unsafe.Add(a, uint32(n+36))) = int32(uint32(cd)>>(uint(da)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = 64424509443
	ce = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = ce + 22803
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = ce + 50801
	db = n + 48
	j8 = m.Env.PyOS_snprintf(m, db, int32(200), ce+74492, n+da)
	a = m.M
	dc = 1
	cf = 0
	j9 = m.Env.PyErr_WarnEx(m, cf, db, dc)
	a = m.M
	if j9 < cf {
		k = cf
		l = dc
		goto b
	}
a7:
	dd = 0
	ka = m.G1
	de = m.Env.PyTuple_New(m, dd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[4]))) = de
	if de == 0 {
		k = dd
		l = 1
		goto b
	}
	df = 0
	dg = m.G1
	dh = m.Env.PyBytes_FromStringAndSize(m, dg+98896, df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[5]))) = dh
	if dh == 0 {
		k = df
		l = 1
		goto b
	}
	di = 0
	dj = m.G1
	dk = m.Env.PyUnicode_FromStringAndSize(m, dj+98896, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[6]))) = dk
	if dk == 0 {
		k = di
		l = 1
		goto b
	}
	cg = 0
	G = m.Env.PyBytes_FromStringAndSize(m, cg, int32(2945))
	a = m.M
	if G == cg {
		k = cg
		l = 1
		goto b
	}
	a6 = G + 16
	dl = 0
	dm = dl
	ch = dl
a8:
	kb = m.G1
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(kb+318576+ch))))
	aV = dm
	bN = kc | 65280
	aF = ch + 1
a9:
	if bN&1 == 0 {
		goto ba
	}
	kd = m.G1
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(kd+318576+aF))))
	*(*uint8)(unsafe.Add(a, uint32(a6+aV))) = uint8(ke)
	dn = 1
	bP = aV + dn
	bQ = aF + dn
bb:
	if 2945 <= uint32(bP) {
		goto bc
	}
	if bN&512 == 0 {
		dm = bP
		ch = bQ
		goto a8
	}
	aV = bP
	bN = int32(uint32(bN) >> 1)
	aF = bQ
	goto a9
bc:
	if bQ != 2082 {
		goto bd
	}
	cm = 0
	cn = cm
	bR = cm
	co = cm
be:
	ki = m.G1
	kj = int32(*(*uint16)(unsafe.Add(a, uint32(ki+317888+bR))))
	dr = kj & 511
	ds = 0
	bS = m.Env.PyUnicode_DecodeUTF8(m, a6+cn, dr, ds)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = bS
	if bS == ds {
		bT = bS
		goto p
	}
	if uint32(co) < 27 {
		bT = bS
		goto p
	}
	m.Env.PyUnicode_InternInPlace(m, n+48)
	a = m.M
	kk = *(*int32)(unsafe.Add(a, uint32(n)+48))
	bT = kk
p:
	if bT != 0 {
		goto bf
	}
	dt = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dt {
		goto q
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = du
	if du != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
q:
	k = 0
	l = 1
	goto b
ba:
	do = aF + 2
	kf = m.G1
	dp = kf + 318576 + aF
	dq = int32(*(*int8)(unsafe.Add(a, uint32(dp))))
	ci = dq & 255
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(dp+1))))
	if dq <= -1 {
		goto bg
	}
	cj = do
	bO = a7
	ck = ci
r:
	cl = bO + 3
	if cl == 0 {
		goto bh
	}
	base.MemoryCopy(m, a6+aV, a6+(aV-(ck+bO))+-3, cl)
bh:
	bP = cl + aV
	bQ = cj
	goto bb
bg:
	if !(base.I32_extend8_s(a7) < 0) {
		cj = do
		bO = a7 & 31
		ck = a7<<2&384 + ci
		goto r
	}
	kg = m.G1
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(kg+318576+aF+2))))
	cj = aF + 3
	bO = kh
	ck = a7<<7&16256 + ci
	goto r
bd:
	rf = m.G1
	rg = m.G6
	rh = *(*int32)(unsafe.Add(a, uint32(rg)))
	m.Env.PyErr_SetString(m, rh, rf+73750)
	a = m.M
	cX = 0
	cY = 1
	jS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jS {
		k = cX
		l = cY
		goto b
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jT
	if jT != 0 {
		k = cX
		l = cY
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	k = cX
	l = cY
	goto b
bi:
	cp = dv
	bU = -84
bj:
	dx = m.G1
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(dx+318480+bU+84))))
	dz = m.Env.PyBytes_FromStringAndSize(m, a6+cp, dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dx+800420+bU+916))) = dz
	if dz != 0 {
		goto bk
	}
	cq = 0
	cr = 1
	dA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dA {
		k = cq
		l = cr
		goto b
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dB
	if dB != 0 {
		k = cq
		l = cr
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	k = cq
	l = cr
	goto b
bf:
	kl = m.G1
	*(*int32)(unsafe.Add(a, uint32(kl+800420+bR+248))) = bT
	dv = cn + dr
	dw = co + 1
	if dw != 146 {
		cn = dv
		bR = bR + 4
		co = dw
		goto be
	}
	goto bi
bl:
	dD = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dD {
		goto s
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dE
	if dE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	cs = 248
bm:
	dF = 1
	km = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(km+800420+cs)))
	ko = m.Env.PyObject_Hash(m, kn)
	a = m.M
	if ko == -1 {
		goto bn
	}
	dG = cs + 4
	if dG != 916 {
		cs = dG
		goto bm
	}
	bV = 0
	kp = m.G1
	dH = m.Env.PyLong_FromLong(m, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[7]))) = dH
	if dH == bV {
		k = bV
		l = dF
		goto b
	}
	dI = 1
	kq = m.G1
	dJ = m.Env.PyLong_FromLong(m, dI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[8]))) = dJ
	if dJ == 0 {
		k = bV
		l = dI
		goto b
	}
	kr = m.G8
	*(*int32)(unsafe.Add(a, uint32(n))) = kr
	dK = 1
	a8 = m.Env.PyTuple_Pack(m, dK, n)
	a = m.M
	if a8 == 0 {
		goto bo
	}
	dL = m.G1
	dM = Fn3449(m, 0, dL+667856, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[9]))) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < dN {
		ct = dM
		goto bp
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = dO
	if dO != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bq:
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[9])))
	ct = kt
bp:
	if ct != 0 {
		dP = ct
		goto t
	}
bo:
	ku = m.Env.PyErr_Occurred(m)
	a = m.M
	if ku == 0 {
		goto br
	}
	k = 1
	l = dK
	goto b
bk:
	dC = bU + 4
	if dC != 0 {
		cp = cp + dy
		bU = dC
		goto bj
	}
	goto bl
d:
	jR = 1
	k = jR
	l = jR
	goto b
i:
	if aU == 0 {
		k = aG
		l = aT
		goto b
	}
	jP = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < jP {
		k = aG
		l = aT
		goto b
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = jQ
	if jQ != 0 {
		k = aG
		l = aT
		goto b
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	k = aG
	l = aT
	goto b
u:
	jN = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < jN {
		aT = b7
		aU = b8
		goto i
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = jO
	if jO != 0 {
		aT = b7
		aU = b8
		goto i
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
	aT = b7
	aU = b8
	goto i
j:
	if bL == 0 {
		aT = bJ
		aU = bK
		goto i
	}
	b7 = bJ
	b8 = bK
	b9 = bL
	goto u
v:
	jL = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < jL {
		bJ = b3
		bK = b4
		bL = b6
		goto j
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = jM
	if jM != 0 {
		bJ = b3
		bK = b4
		bL = b6
		goto j
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	bJ = b3
	bK = b4
	bL = b6
	goto j
k:
	if bH == 0 {
		bJ = bF
		bK = bG
		bL = bI
		goto j
	}
	b3 = bF
	b4 = bG
	b5 = bH
	b6 = bI
	goto v
f:
	jJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < jJ {
		bF = N
		bG = O
		bH = Q
		bI = R
		goto k
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = jK
	if jK != 0 {
		bF = N
		bG = O
		bH = Q
		bI = R
		goto k
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	bF = N
	bG = O
	bH = Q
	bI = R
	goto k
l:
	if bC == 0 {
		bF = bA
		bG = bB
		bH = bD
		bI = bE
		goto k
	}
	N = bA
	O = bB
	P = bC
	Q = bD
	R = bE
	goto f
a:
	jH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jH {
		bA = c
		bB = e
		bC = f
		bD = g
		bE = h
		goto l
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jI
	if jI != 0 {
		bA = c
		bB = e
		bC = f
		bD = g
		bE = h
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	bA = c
	bB = e
	bC = f
	bD = g
	bE = h
	goto l
c:
	jF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < jF {
		goto w
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = jG
	if jG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
w:
	cW = 0
	if t == cW {
		bA = s
		bB = cW
		bC = u
		bD = v
		bE = w
		goto l
	}
	c = s
	d = t
	e = cW
	f = u
	g = v
	h = w
	goto a
h:
	jE = 0
	s = aB
	q = aC
	t = aD
	u = aE
	v = jE
	w = jE
	goto c
m:
	jD = 0
	aB = cU
	aC = cV
	aD = jD
	aE = jD
	goto h
x:
	jC = 0
	s = jy
	q = jz
	t = jC
	u = jA
	v = jC
	w = jB
	goto c
e:
	jx = 0
	c = S
	d = T
	e = jx
	f = U
	g = V
	h = jx
	goto a
bn:
	k = 0
	l = dF
	goto b
t:
	dQ = m.G1
	dR = 0
	dS = Fn3449(m, dP, dQ+667944, dR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[10]))) = dS
	if dS == dR {
		goto bs
	}
	dT = m.G1
	dU = 0
	dV = Fn3449(m, dU, dT+667964, dU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[11]))) = dV
	if dV != 0 {
		goto bt
	}
bs:
	kx = m.Env.PyErr_Occurred(m)
	a = m.M
	if kx != 0 {
		goto d
	}
bt:
	ky = m.Env.PyErr_Occurred(m)
	a = m.M
	if ky != 0 {
		goto d
	}
	kz = m.Env.PyErr_Occurred(m)
	a = m.M
	if kz != 0 {
		goto d
	}
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[12])))
	if kB == 0 {
		goto bu
	}
	cu = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[0])))
	kD = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[13])))
	kE = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[14])))
	kF = m.Env.PyObject_SetAttr(m, kC, kD, kE)
	a = m.M
	if kF < 0 {
		goto d
	}
bu:
	cv = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cv == 0 {
		goto d
	}
	kG = m.G1
	kH = m.Env.PyDict_GetItemString(m, cv, kG+22803)
	a = m.M
	if kH != 0 {
		goto bv
	}
	dW = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[0])))
	kJ = m.Env.PyDict_SetItemString(m, cv, dW+22803, kI)
	a = m.M
	if kJ < 0 {
		goto d
	}
bv:
	kK = Fn3450(m)
	a = m.M
	if kK < 0 {
		goto d
	}
	kL = Fn3451(m)
	a = m.M
	if kL < 0 {
		goto d
	}
	kM = Fn3452(m)
	a = m.M
	if kM < 0 {
		goto d
	}
	kN = Fn3453(m)
	a = m.M
	if kN < 0 {
		goto d
	}
	kO = Fn3454(m)
	a = m.M
	if kO < 0 {
		goto d
	}
	kP = Fn3455(m)
	a = m.M
	if kP < 0 {
		goto d
	}
	kQ = Fn3456(m)
	a = m.M
	if kQ < 0 {
		goto d
	}
	kR = Fn3457(m)
	a = m.M
	if kR < 0 {
		goto d
	}
	aG = 1
	cw = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[1])))
	kT = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[15])))
	kU = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[16])))
	kV = m.Env.PyDict_SetItem(m, kS, kT, kU)
	a = m.M
	if 0 <= kV {
		goto bw
	}
	k = aG
	l = 1
	goto b
br:
	kv = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[9])))
	dP = kw
	goto t
bw:
	kW = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[17])))
	bW = 0
	aW = Fn3458(m, kX, bW, bW, bW, bW)
	a = m.M
	if aW == 0 {
		k = aG
		l = 10
		goto b
	}
	dX = 0
	dY = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[1])))
	kZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[17])))
	k0 = m.Env.PyDict_SetItem(m, kY, kZ, aW)
	a = m.M
	if !(dX <= k0) {
		aB = 10
		aC = aW
		aD = dX
		aE = 0
		goto h
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dZ {
		goto y
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = d0
	if d0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
y:
	a9 = 0
	k1 = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[18])))
	aX = Fn3458(m, k2, a9, a9, a9, a9)
	a = m.M
	if aX == 0 {
		k = aG
		l = 11
		goto b
	}
	d1 = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[1])))
	k4 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[18])))
	k5 = m.Env.PyDict_SetItem(m, k3, k4, aX)
	a = m.M
	if !(0 <= k5) {
		aB = 11
		aC = aX
		aD = a9
		aE = 0
		goto h
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < d2 {
		goto z
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = d3
	if d3 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
z:
	d4 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = k6
	cx = 0
	k7 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[20])))
	aH = Fn3458(m, k7, n+48, 1, cx, cx)
	a = m.M
	if aH == 0 {
		k = 1
		l = 12
		goto b
	}
	d5 = 12
	k8 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[19])))
	aY = Fn3459(m, aH, d6)
	a = m.M
	if aY == 0 {
		aB = d5
		aC = aH
		aD = 0
		aE = cx
		goto h
	}
	d7 = 0
	k9 = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[1])))
	lb = m.Env.PyDict_SetItem(m, la, d6, aY)
	a = m.M
	if lb < d7 {
		aB = d5
		aC = aH
		aD = aY
		aE = d7
		goto h
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < d8 {
		goto A
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = d9
	if d9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
A:
	ea = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ea {
		goto B
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eb
	if eb != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
B:
	cy = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = lc
	ld = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[22])))
	ec = 1
	le = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[23])))
	aI = Fn3458(m, ld, n+48, ec, le, ec)
	a = m.M
	if aI == 0 {
		k = 1
		l = 14
		goto b
	}
	ed = 14
	lf = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[21])))
	aZ = Fn3459(m, aI, ee)
	a = m.M
	if aZ == 0 {
		cU = ed
		cV = aI
		goto m
	}
	ef = 0
	lg = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[1])))
	li = m.Env.PyDict_SetItem(m, lh, ee, aZ)
	a = m.M
	if li < ef {
		aB = ed
		aC = aI
		aD = aZ
		aE = ef
		goto h
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eg {
		goto C
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eh
	if eh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
C:
	ei = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ei {
		goto D
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ej
	if ej != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
D:
	cz = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = lj
	lk = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[22])))
	ek = 1
	ll = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[23])))
	aJ = Fn3458(m, lk, n+48, ek, ll, ek)
	a = m.M
	if aJ == 0 {
		k = 1
		l = 15
		goto b
	}
	el = 15
	lm = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[24])))
	a0 = Fn3459(m, aJ, em)
	a = m.M
	if a0 == 0 {
		cU = el
		cV = aJ
		goto m
	}
	cA = 0
	ln = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[1])))
	lp = m.Env.PyDict_SetItem(m, lo, em, a0)
	a = m.M
	if lp < cA {
		cE = el
		cF = aJ
		cG = a0
		cH = cA
		goto n
	}
	en = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < en {
		goto E
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eo
	if eo != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
E:
	ep = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ep {
		goto F
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eq
	if eq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
F:
	lq = m.G11
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = lr
	z = m.Env.PyTuple_FromArray(m, n+48, int32(1))
	a = m.M
	if z != 0 {
		goto bx
	}
	k = 1
	l = 18
	goto b
by:
	lK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	eS = 0
	eT = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[1])))
	lM = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[25])))
	lN = m.Env.PyDict_SetItem(m, lL, lM, aL)
	a = m.M
	if lN < eS {
		s = eQ
		q = aa
		t = X
		u = aL
		v = K
		w = eS
		goto c
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eU {
		goto G
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eV
	if eV != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
G:
	eW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eW {
		goto H
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eX
	if eX != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
H:
	eY = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eY {
		goto I
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eZ
	if eZ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
I:
	e0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e0 {
		goto J
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e1
	if e1 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
J:
	lO = m.G11
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = lP
	B = m.Env.PyTuple_FromArray(m, n+48, int32(1))
	a = m.M
	if B != 0 {
		goto bz
	}
	k = 1
	l = 28
	goto b
n:
	eR = 0
	s = cE
	q = cF
	t = cG
	u = eR
	v = cH
	w = eR
	goto c
bx:
	er = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < er {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = er + 1
bA:
	bX = 18
	J = Fn3460(m, z)
	a = m.M
	if J == 0 {
		cE = bX
		cF = z
		cG = z
		cH = cA
		goto n
	}
	es = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < es {
		goto K
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = et
	if et != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
K:
	cB = 0
	W = Fn3461(m, J)
	a = m.M
	if W == cB {
		jy = bX
		jz = z
		jA = J
		jB = cB
		goto x
	}
	cC = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[26])))
	ls = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[27])))
	lt = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[28])))
	Z = Fn3462(m, W, J, eu, eu, ls, lt)
	a = m.M
	if Z == 0 {
		s = bX
		q = z
		t = W
		u = J
		v = 0
		w = cB
		goto c
	}
	if J == z {
		goto bB
	}
	ev = 0
	lu = m.G1
	lv = m.Env.PyDict_SetItemString(m, Z, lu+83216, z)
	a = m.M
	if lv < ev {
		s = bX
		q = z
		t = W
		u = J
		v = Z
		w = ev
		goto c
	}
bB:
	ew = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ew {
		goto L
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ex
	if ex != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
L:
	lw = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[26])))
	aK = Fn3463(m, W, lx, J, Z)
	a = m.M
	if aK == 0 {
		S = 18
		T = W
		U = J
		V = Z
		goto e
	}
	ly = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	ey = 0
	ez = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[1])))
	lA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[26])))
	lB = m.Env.PyDict_SetItem(m, lz, lA, aK)
	a = m.M
	if !(ey <= lB) {
		s = 18
		q = aK
		t = W
		u = J
		v = Z
		w = ey
		goto c
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eA {
		goto M
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eB
	if eB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
M:
	eC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eC {
		goto N
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eD
	if eD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
N:
	eE = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eE {
		goto O
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eF
	if eF != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
O:
	eG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eG {
		goto P
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eH
	if eH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
P:
	lC = m.G11
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = lD
	A = m.Env.PyTuple_FromArray(m, n+48, int32(1))
	a = m.M
	if A == 0 {
		k = 1
		l = 23
		goto b
	}
	eI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eI {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = eI + 1
bC:
	K = Fn3460(m, A)
	a = m.M
	if K == 0 {
		S = 23
		T = A
		U = A
		V = 0
		goto e
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eJ {
		goto Q
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eK
	if eK != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Q:
	X = Fn3461(m, K)
	a = m.M
	if X == 0 {
		eL = 0
		N = 23
		O = eL
		P = A
		Q = K
		R = eL
		goto f
	}
	cD = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[25])))
	lE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[27])))
	lF = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[29])))
	aa = Fn3462(m, X, K, eM, eM, lE, lF)
	a = m.M
	if aa == 0 {
		S = 23
		T = X
		U = A
		V = K
		goto e
	}
	if K == A {
		goto bD
	}
	eN = 0
	lG = m.G1
	lH = m.Env.PyDict_SetItemString(m, aa, lG+83216, A)
	a = m.M
	if !(eN <= lH) {
		s = 23
		q = aa
		t = X
		u = A
		v = K
		w = eN
		goto c
	}
bD:
	eO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eO {
		goto R
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eP
	if eP != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
R:
	eQ = 23
	lI = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[25])))
	aL = Fn3463(m, X, lJ, K, aa)
	a = m.M
	if aL != 0 {
		goto by
	}
	cE = eQ
	cF = aa
	cG = X
	cH = K
	goto n
bz:
	e2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < e2 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = e2 + 1
bE:
	L = Fn3460(m, B)
	a = m.M
	if L == 0 {
		S = 28
		T = B
		U = 0
		V = B
		goto e
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < e3 {
		goto S
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = e4
	if e4 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
S:
	ba = 28
	e5 = 0
	Y = Fn3461(m, L)
	a = m.M
	if Y == 0 {
		e6 = 0
		s = ba
		q = L
		t = e6
		u = e6
		v = B
		w = e5
		goto c
	}
	cI = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[30])))
	lQ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[27])))
	lR = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[31])))
	ab = Fn3462(m, Y, L, e7, e7, lQ, lR)
	a = m.M
	if ab == 0 {
		s = ba
		q = L
		t = Y
		u = 0
		v = B
		w = e5
		goto c
	}
	if L == B {
		goto bF
	}
	e8 = 0
	lS = m.G1
	lT = m.Env.PyDict_SetItemString(m, ab, lS+83216, B)
	a = m.M
	if lT < e8 {
		s = ba
		q = L
		t = Y
		u = ab
		v = B
		w = e8
		goto c
	}
bF:
	e9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < e9 {
		goto T
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fa
	if fa != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
T:
	lU = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[30])))
	aM = Fn3463(m, Y, lV, L, ab)
	a = m.M
	if aM == 0 {
		aB = ba
		aC = L
		aD = Y
		aE = ab
		goto h
	}
	lW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	fb = 0
	fc = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[1])))
	lY = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[30])))
	lZ = m.Env.PyDict_SetItem(m, lX, lY, aM)
	a = m.M
	if lZ < fb {
		s = ba
		q = L
		t = Y
		u = ab
		v = aM
		w = fb
		goto c
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fd {
		goto U
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fe
	if fe != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
U:
	ff = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ff {
		goto V
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fg
	if fg != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
V:
	fh = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fh {
		goto W
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fi
	if fi != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
W:
	fj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fj {
		goto X
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fk
	if fk != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
X:
	l1 = m.G1
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[24])))
	ae = Fn3464(m, l2)
	a = m.M
	if ae == 0 {
		k = 1
		l = 33
		goto b
	}
	l3 = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[32])))
	l4 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(l4)+72))
	if fm == 0 {
		goto bG
	}
	l5 = m.T0[fm].(func(*base.Module, int32, int32) int32)(m, ae, fl)
	a = m.M
	aN = l5
bH:
	if aN != 0 {
		goto bI
	}
	cU = 33
	cV = ae
	goto m
bG:
	l6 = m.Env.PyObject_GetAttr(m, ae, fl)
	a = m.M
	aN = l6
	goto bH
bI:
	fn = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fn {
		goto Y
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fo
	if fo != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = aN
	C = m.Env.PyTuple_FromArray(m, n+48, int32(1))
	a = m.M
	if C == 0 {
		fp = 0
		S = 33
		T = aN
		U = fp
		V = fp
		goto e
	}
	fq = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fq {
		goto Z
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fr
	if fr != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
Z:
	fs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fs {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = fs + 1
bJ:
	bY = 33
	i = Fn3460(m, C)
	a = m.M
	if i == 0 {
		aB = bY
		aC = C
		aD = C
		aE = 0
		goto h
	}
	ft = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ft {
		goto aa
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fu
	if fu != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aa:
	cJ = 0
	j = Fn3461(m, i)
	a = m.M
	if j == cJ {
		jy = bY
		jz = C
		jA = i
		jB = cJ
		goto x
	}
	cK = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[33])))
	l7 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[27])))
	l8 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[34])))
	b = Fn3462(m, j, i, fv, fv, l7, l8)
	a = m.M
	if b == 0 {
		s = bY
		q = C
		t = j
		u = i
		v = 0
		w = cJ
		goto c
	}
	if i == C {
		goto bK
	}
	fw = 0
	l9 = m.G1
	ma = m.Env.PyDict_SetItemString(m, b, l9+83216, C)
	a = m.M
	if ma < fw {
		s = bY
		q = C
		t = j
		u = i
		v = b
		w = fw
		goto c
	}
bK:
	fx = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fx {
		goto ab
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fy
	if fy != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ab:
	fz = 0
	bb = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[35])))
	mc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[27])))
	md = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[1])))
	me = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[36])))
	ac = Fn3465(m, bb+667456, fz, mb, mc, md, me)
	a = m.M
	if ac == 0 {
		c = 45
		d = j
		e = 0
		f = i
		g = b
		h = fz
		goto a
	}
	mf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	mg = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(ac)+64)) = cL
	fA = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < fA {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = fA + 1
bL:
	mh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mi = m.G9
	mj = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[38])))
	if mh != mi {
		goto bM
	}
	mk = m.Env.PyDict_SetItem(m, b, fB, ac)
	a = m.M
	fC = mk
bN:
	fD = 0
	if fD <= fC {
		goto bO
	}
	s = 45
	q = ac
	t = j
	u = i
	v = b
	w = fD
	goto c
bM:
	ml = m.Env.PyObject_SetItem(m, b, fB, ac)
	a = m.M
	fC = ml
	goto bN
bO:
	fE = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fE {
		goto ac
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fF
	if fF != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ac:
	fG = 0
	bc = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[39])))
	mn = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[27])))
	mo = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[1])))
	mp = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[40])))
	af = Fn3465(m, bc+667472, fG, mm, mn, mo, mp)
	a = m.M
	if af == 0 {
		c = 60
		d = j
		e = 0
		f = i
		g = b
		h = fG
		goto a
	}
	mq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	mr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ms = m.G9
	mt = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[41])))
	if mr != ms {
		goto bP
	}
	mu = m.Env.PyDict_SetItem(m, b, fH, af)
	a = m.M
	fI = mu
bQ:
	fJ = 0
	if fJ <= fI {
		goto bR
	}
	s = 60
	q = af
	t = j
	u = i
	v = b
	w = fJ
	goto c
bP:
	mv = m.Env.PyObject_SetItem(m, b, fH, af)
	a = m.M
	fI = mv
	goto bQ
bR:
	fK = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fK {
		goto ad
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fL
	if fL != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ad:
	fM = 0
	bd = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[42])))
	mx = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[27])))
	my = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[1])))
	mz = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[43])))
	ag = Fn3465(m, bd+667488, fM, mw, mx, my, mz)
	a = m.M
	if ag == 0 {
		c = 63
		d = j
		e = 0
		f = i
		g = b
		h = fM
		goto a
	}
	mA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	mB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mC = m.G9
	mD = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[44])))
	if mB != mC {
		goto bS
	}
	mE = m.Env.PyDict_SetItem(m, b, fN, ag)
	a = m.M
	fO = mE
bT:
	fP = 0
	if fP <= fO {
		goto bU
	}
	s = 63
	q = ag
	t = j
	u = i
	v = b
	w = fP
	goto c
bS:
	mF = m.Env.PyObject_SetItem(m, b, fN, ag)
	a = m.M
	fO = mF
	goto bT
bU:
	fQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fQ {
		goto ae
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fR
	if fR != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ae:
	fS = 0
	be = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[45])))
	mH = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[27])))
	mI = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[1])))
	mJ = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[46])))
	ah = Fn3465(m, be+667504, fS, mG, mH, mI, mJ)
	a = m.M
	if ah == 0 {
		c = 66
		d = j
		e = 0
		f = i
		g = b
		h = fS
		goto a
	}
	mK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	mL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mM = m.G9
	mN = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[47])))
	if mL != mM {
		goto bV
	}
	mO = m.Env.PyDict_SetItem(m, b, fT, ah)
	a = m.M
	fU = mO
bW:
	fV = 0
	if fV <= fU {
		goto bX
	}
	s = 66
	q = ah
	t = j
	u = i
	v = b
	w = fV
	goto c
bV:
	mP = m.Env.PyObject_SetItem(m, b, fT, ah)
	a = m.M
	fU = mP
	goto bW
bX:
	fW = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fW {
		goto af
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fX
	if fX != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
af:
	fY = 0
	bf = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[48])))
	mR = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[27])))
	mS = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[1])))
	mT = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[49])))
	ai = Fn3465(m, bf+667520, fY, mQ, mR, mS, mT)
	a = m.M
	if ai == 0 {
		c = 71
		d = j
		e = 0
		f = i
		g = b
		h = fY
		goto a
	}
	mU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	mV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mW = m.G9
	mX = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[50])))
	if mV != mW {
		goto bY
	}
	mY = m.Env.PyDict_SetItem(m, b, fZ, ai)
	a = m.M
	f0 = mY
bZ:
	f1 = 0
	if f1 <= f0 {
		goto b0
	}
	s = 71
	q = ai
	t = j
	u = i
	v = b
	w = f1
	goto c
bY:
	mZ = m.Env.PyObject_SetItem(m, b, fZ, ai)
	a = m.M
	f0 = mZ
	goto bZ
b0:
	f2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < f2 {
		goto ag
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = f3
	if f3 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ag:
	f4 = 0
	bg = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[51])))
	m1 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[27])))
	m2 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[1])))
	m3 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[52])))
	aj = Fn3465(m, bg+667536, f4, m0, m1, m2, m3)
	a = m.M
	if aj == 0 {
		c = 79
		d = j
		e = 0
		f = i
		g = b
		h = f4
		goto a
	}
	m4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	m5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m6 = m.G9
	m7 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[53])))
	if m5 != m6 {
		goto b1
	}
	m8 = m.Env.PyDict_SetItem(m, b, f5, aj)
	a = m.M
	f6 = m8
b2:
	f7 = 0
	if f7 <= f6 {
		goto b3
	}
	s = 79
	q = aj
	t = j
	u = i
	v = b
	w = f7
	goto c
b1:
	m9 = m.Env.PyObject_SetItem(m, b, f5, aj)
	a = m.M
	f6 = m9
	goto b2
b3:
	f8 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < f8 {
		goto ah
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = f9
	if f9 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ah:
	ga = 0
	bh = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[54])))
	nb = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[27])))
	nc = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[1])))
	nd = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[55])))
	ak = Fn3465(m, bh+667552, ga, na, nb, nc, nd)
	a = m.M
	if ak == 0 {
		c = 82
		d = j
		e = 0
		f = i
		g = b
		h = ga
		goto a
	}
	ne = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	nf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ng = m.G9
	nh = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[56])))
	if nf != ng {
		goto b4
	}
	ni = m.Env.PyDict_SetItem(m, b, gb, ak)
	a = m.M
	gc = ni
b5:
	gd = 0
	if gd <= gc {
		goto b6
	}
	s = 82
	q = ak
	t = j
	u = i
	v = b
	w = gd
	goto c
b4:
	nj = m.Env.PyObject_SetItem(m, b, gb, ak)
	a = m.M
	gc = nj
	goto b5
b6:
	ge = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ge {
		goto ai
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gf
	if gf != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ai:
	nk = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[19])))
	a1 = Fn3464(m, nl)
	a = m.M
	if a1 == 0 {
		S = 85
		T = j
		U = i
		V = b
		goto e
	}
	aO = Fn3466(m, a1)
	a = m.M
	if aO == 0 {
		s = 85
		q = a1
		t = j
		u = i
		v = b
		w = 0
		goto c
	}
	gg = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gg {
		goto aj
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gh
	if gh != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aj:
	nm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nn = m.G9
	no = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[57])))
	if nm != nn {
		goto b7
	}
	np = m.Env.PyDict_SetItem(m, b, gi, aO)
	a = m.M
	gj = np
b8:
	gk = 0
	if gk <= gj {
		goto b9
	}
	c = 85
	d = j
	e = gk
	f = i
	g = b
	h = aO
	goto a
b7:
	nq = m.Env.PyObject_SetItem(m, b, gi, aO)
	a = m.M
	gj = nq
	goto b8
b9:
	gl = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gl {
		goto ak
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gm
	if gm != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ak:
	gn = 87
	gp = 0
	bi = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[58])))
	ns = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[27])))
	nt = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[1])))
	nu = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[59])))
	al = Fn3465(m, bi+667568, gp, nr, ns, nt, nu)
	a = m.M
	if al == 0 {
		c = gn
		d = j
		e = 0
		f = i
		g = b
		h = gp
		goto a
	}
	nv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	nw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nx = m.G9
	ny = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[60])))
	if nw != nx {
		goto ca
	}
	nz = m.Env.PyDict_SetItem(m, b, gq, al)
	a = m.M
	gr = nz
cb:
	gs = 0
	if gs <= gr {
		goto cc
	}
	c = gn
	d = j
	e = gs
	f = i
	g = b
	h = al
	goto a
ca:
	nA = m.Env.PyObject_SetItem(m, b, gq, al)
	a = m.M
	gr = nA
	goto cb
cc:
	gt = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gt {
		goto al
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gu
	if gu != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
al:
	gv = 101
	gw = 0
	bj = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[61])))
	nC = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[27])))
	nD = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[1])))
	nE = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[62])))
	am = Fn3465(m, bj+667584, gw, nB, nC, nD, nE)
	a = m.M
	if am == 0 {
		c = gv
		d = j
		e = 0
		f = i
		g = b
		h = gw
		goto a
	}
	nF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	nG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nH = m.G9
	nI = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[63])))
	if nG != nH {
		goto cd
	}
	nJ = m.Env.PyDict_SetItem(m, b, gx, am)
	a = m.M
	gy = nJ
ce:
	gz = 0
	if gz <= gy {
		goto cf
	}
	c = gv
	d = j
	e = gz
	f = i
	g = b
	h = am
	goto a
cd:
	nK = m.Env.PyObject_SetItem(m, b, gx, am)
	a = m.M
	gy = nK
	goto ce
cf:
	gA = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gA {
		goto am
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gB
	if gB != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
am:
	cM = 105
	gC = 0
	bk = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[64])))
	nM = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[27])))
	nN = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[1])))
	nO = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[65])))
	a2 = Fn3465(m, bk+667600, gC, nL, nM, nN, nO)
	a = m.M
	if a2 == 0 {
		c = cM
		d = j
		e = 0
		f = i
		g = b
		h = gC
		goto a
	}
	nP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = a2
	gD = 0
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = gD
	nQ = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[66])))
	aP = Fn3467(m, nR, n+52, -2147483647)
	a = m.M
	gE = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gE {
		goto an
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gF
	if gF != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
an:
	if aP == 0 {
		c = cM
		d = j
		e = 0
		f = i
		g = b
		h = gD
		goto a
	}
	nS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nT = m.G9
	nU = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[67])))
	if nS != nT {
		goto cg
	}
	nV = m.Env.PyDict_SetItem(m, b, gG, aP)
	a = m.M
	gH = nV
ch:
	gI = 0
	if gI <= gH {
		goto ci
	}
	c = cM
	d = j
	e = gI
	f = i
	g = b
	h = aP
	goto a
cg:
	nW = m.Env.PyObject_SetItem(m, b, gG, aP)
	a = m.M
	gH = nW
	goto ch
ci:
	gJ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gJ {
		goto ao
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gK
	if gK != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ao:
	gL = 110
	gM = 0
	bl = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[68])))
	nY = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[27])))
	nZ = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[1])))
	n0 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[69])))
	an = Fn3465(m, bl+667616, gM, nX, nY, nZ, n0)
	a = m.M
	if an == 0 {
		c = gL
		d = j
		e = 0
		f = i
		g = b
		h = gM
		goto a
	}
	n1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	n2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n3 = m.G9
	n4 = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[70])))
	if n2 != n3 {
		goto cj
	}
	n5 = m.Env.PyDict_SetItem(m, b, gN, an)
	a = m.M
	gO = n5
ck:
	gP = 0
	if gP <= gO {
		goto cl
	}
	c = gL
	d = j
	e = gP
	f = i
	g = b
	h = an
	goto a
cj:
	n6 = m.Env.PyObject_SetItem(m, b, gN, an)
	a = m.M
	gO = n6
	goto ck
cl:
	gQ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gQ {
		goto ap
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gR
	if gR != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ap:
	gS = 114
	gT = 0
	bm = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[71])))
	n8 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[27])))
	n9 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[1])))
	oa = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[72])))
	ao = Fn3465(m, bm+667632, gT, n7, n8, n9, oa)
	a = m.M
	if ao == 0 {
		c = gS
		d = j
		e = 0
		f = i
		g = b
		h = gT
		goto a
	}
	ob = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	oc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	od = m.G9
	oe = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[73])))
	if oc != od {
		goto cm
	}
	of = m.Env.PyDict_SetItem(m, b, gU, ao)
	a = m.M
	gV = of
cn:
	gW = 0
	if gW <= gV {
		goto co
	}
	c = gS
	d = j
	e = gW
	f = i
	g = b
	h = ao
	goto a
cm:
	og = m.Env.PyObject_SetItem(m, b, gU, ao)
	a = m.M
	gV = og
	goto cn
co:
	gX = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gX {
		goto aq
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gY
	if gY != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aq:
	gZ = 125
	bn = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[74])))
	oi = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[27])))
	oj = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[1])))
	ok = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[75])))
	ap = Fn3465(m, bn+667648, 8, oh, oi, oj, ok)
	a = m.M
	if ap == 0 {
		S = gZ
		T = j
		U = i
		V = b
		goto e
	}
	ol = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	om = *(*int32)(unsafe.Add(a, uint32(b)+4))
	on = m.G9
	oo = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[76])))
	if om != on {
		goto cp
	}
	op = m.Env.PyDict_SetItem(m, b, g0, ap)
	a = m.M
	g1 = op
cq:
	g2 = 0
	if g1 < g2 {
		c = gZ
		d = j
		e = g2
		f = i
		g = b
		h = ap
		goto a
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < g3 {
		goto ar
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = g4
	if g4 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ar:
	g5 = 156
	g6 = 0
	bo = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[77])))
	os = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[27])))
	ot = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[1])))
	ou = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[78])))
	aq = Fn3465(m, bo+667664, g6, or, os, ot, ou)
	a = m.M
	if aq != 0 {
		goto cr
	}
	c = g5
	d = j
	e = 0
	f = i
	g = b
	h = g6
	goto a
cp:
	oq = m.Env.PyObject_SetItem(m, b, g0, ap)
	a = m.M
	g1 = oq
	goto cq
cr:
	ov = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	ow = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ox = m.G9
	oy = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[79])))
	if ow != ox {
		goto cs
	}
	oz = m.Env.PyDict_SetItem(m, b, g7, aq)
	a = m.M
	g8 = oz
ct:
	g9 = 0
	if g9 <= g8 {
		goto cu
	}
	c = g5
	d = j
	e = g9
	f = i
	g = b
	h = aq
	goto a
cs:
	oA = m.Env.PyObject_SetItem(m, b, g7, aq)
	a = m.M
	g8 = oA
	goto ct
cu:
	ha = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ha {
		goto as
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hb
	if hb != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
as:
	hc = 172
	bp = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[80])))
	oC = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[27])))
	oD = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[1])))
	oE = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[81])))
	ar = Fn3465(m, bp+667680, 8, oB, oC, oD, oE)
	a = m.M
	if ar == 0 {
		S = hc
		T = j
		U = i
		V = b
		goto e
	}
	oF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	oG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oH = m.G9
	oI = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[82])))
	if oG != oH {
		goto cv
	}
	oJ = m.Env.PyDict_SetItem(m, b, hd, ar)
	a = m.M
	he = oJ
cw:
	hf = 0
	if he < hf {
		c = hc
		d = j
		e = hf
		f = i
		g = b
		h = ar
		goto a
	}
	hg = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hg {
		goto at
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hh
	if hh != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
at:
	hi = 203
	hj = 0
	bq = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[83])))
	oM = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[27])))
	oN = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[1])))
	oO = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[84])))
	as = Fn3465(m, bq+667696, hj, oL, oM, oN, oO)
	a = m.M
	if as != 0 {
		goto cx
	}
	c = hi
	d = j
	e = 0
	f = i
	g = b
	h = hj
	goto a
cv:
	oK = m.Env.PyObject_SetItem(m, b, hd, ar)
	a = m.M
	he = oK
	goto cw
cx:
	oP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	oQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oR = m.G9
	oS = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[85])))
	if oQ != oR {
		goto cy
	}
	oT = m.Env.PyDict_SetItem(m, b, hk, as)
	a = m.M
	hl = oT
cz:
	hm = 0
	if hm <= hl {
		goto cA
	}
	c = hi
	d = j
	e = hm
	f = i
	g = b
	h = as
	goto a
cy:
	oU = m.Env.PyObject_SetItem(m, b, hk, as)
	a = m.M
	hl = oU
	goto cz
cA:
	hn = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hn {
		goto au
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ho
	if ho != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
au:
	hp = 220
	hq = 0
	br = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[86])))
	oW = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[27])))
	oX = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[1])))
	oY = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[87])))
	at = Fn3465(m, br+667712, hq, oV, oW, oX, oY)
	a = m.M
	if at == 0 {
		c = hp
		d = j
		e = 0
		f = i
		g = b
		h = hq
		goto a
	}
	oZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	o0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o1 = m.G9
	o2 = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[88])))
	if o0 != o1 {
		goto cB
	}
	o3 = m.Env.PyDict_SetItem(m, b, hr, at)
	a = m.M
	hs = o3
cC:
	ht = 0
	if ht <= hs {
		goto cD
	}
	c = hp
	d = j
	e = ht
	f = i
	g = b
	h = at
	goto a
cB:
	o4 = m.Env.PyObject_SetItem(m, b, hr, at)
	a = m.M
	hs = o4
	goto cC
cD:
	hu = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hu {
		goto av
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hv
	if hv != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
av:
	hw = 240
	bs = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[89])))
	o6 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[27])))
	o7 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[1])))
	o8 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[90])))
	au = Fn3465(m, bs+667728, 8, o5, o6, o7, o8)
	a = m.M
	if au == 0 {
		S = hw
		T = j
		U = i
		V = b
		goto e
	}
	o9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	pa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pb = m.G9
	pc = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[91])))
	if pa != pb {
		goto cE
	}
	pd = m.Env.PyDict_SetItem(m, b, hx, au)
	a = m.M
	hy = pd
cF:
	hz = 0
	if hy < hz {
		c = hw
		d = j
		e = hz
		f = i
		g = b
		h = au
		goto a
	}
	hA = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hA {
		goto aw
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hB
	if hB != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aw:
	hC = 252
	hD = 0
	bt = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[92])))
	pg = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[27])))
	ph = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[1])))
	pi = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[93])))
	ad = Fn3465(m, bt+667744, hD, pf, pg, ph, pi)
	a = m.M
	if ad != 0 {
		goto cG
	}
	c = hC
	d = j
	e = 0
	f = i
	g = b
	h = hD
	goto a
cE:
	pe = m.Env.PyObject_SetItem(m, b, hx, au)
	a = m.M
	hy = pe
	goto cF
cG:
	pj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	pk = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(ad)+64)) = cN
	hE = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < hE {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = hE + 1
cH:
	pl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pm = m.G9
	pn = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[95])))
	if pl != pm {
		goto cI
	}
	po = m.Env.PyDict_SetItem(m, b, hF, ad)
	a = m.M
	hG = po
cJ:
	hH = 0
	if hH <= hG {
		goto cK
	}
	c = hC
	d = j
	e = hH
	f = i
	g = b
	h = ad
	goto a
cI:
	pp = m.Env.PyObject_SetItem(m, b, hF, ad)
	a = m.M
	hG = pp
	goto cJ
cK:
	hI = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hI {
		goto ax
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hJ
	if hJ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ax:
	hK = 33
	pq = m.G1
	pr = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[33])))
	aQ = Fn3463(m, j, pr, i, b)
	a = m.M
	if aQ == 0 {
		S = hK
		T = j
		U = i
		V = b
		goto e
	}
	ps = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	hL = 0
	hM = m.G1
	pt = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[1])))
	pu = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[33])))
	pv = m.Env.PyDict_SetItem(m, pt, pu, aQ)
	a = m.M
	if pv < hL {
		c = hK
		d = j
		e = hL
		f = i
		g = b
		h = aQ
		goto a
	}
	hN = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < hN {
		goto ay
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = hO
	if hO != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ay:
	hP = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < hP {
		goto az
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = hQ
	if hQ != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
az:
	hR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hR {
		goto aA
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hS
	if hS != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aA:
	hT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hT {
		goto aB
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hU
	if hU != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aB:
	pw = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[33])))
	a3 = Fn3464(m, px)
	a = m.M
	if a3 == 0 {
		k = 1
		l = 283
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = a3
	D = m.Env.PyTuple_FromArray(m, n+48, int32(1))
	a = m.M
	if D == 0 {
		cO = 0
		N = 283
		O = cO
		P = a3
		Q = cO
		R = cO
		goto f
	}
	hV = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < hV {
		goto aC
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = hW
	if hW != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aC:
	hX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hX {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = hX + 1
cL:
	bZ = 283
	p = Fn3460(m, D)
	a = m.M
	if p == 0 {
		S = bZ
		T = D
		U = D
		V = 0
		goto e
	}
	hY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hY {
		goto aD
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hZ
	if hZ != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aD:
	h0 = 0
	x = Fn3461(m, p)
	a = m.M
	if x == 0 {
		h1 = 0
		c = bZ
		d = D
		e = h0
		f = h1
		g = p
		h = h1
		goto a
	}
	cP = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[96])))
	py = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[27])))
	pz = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[97])))
	o = Fn3462(m, x, p, h2, h2, py, pz)
	a = m.M
	if o == 0 {
		c = bZ
		d = D
		e = h0
		f = x
		g = p
		h = 0
		goto a
	}
	if p == D {
		goto cM
	}
	h3 = 0
	pA = m.G1
	pB = m.Env.PyDict_SetItemString(m, o, pA+83216, D)
	a = m.M
	if pB < h3 {
		c = bZ
		d = D
		e = h3
		f = x
		g = p
		h = o
		goto a
	}
cM:
	h4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < h4 {
		goto aE
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = h5
	if h5 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aE:
	h6 = 0
	bu = m.G1
	pC = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[98])))
	pD = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[27])))
	pE = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[1])))
	pF = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[99])))
	av = Fn3465(m, bu+667760, h6, pC, pD, pE, pF)
	a = m.M
	if av == 0 {
		N = 289
		O = h6
		P = x
		Q = p
		R = o
		goto f
	}
	pG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	pH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	pI = m.G9
	pJ = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[41])))
	if pH != pI {
		goto cN
	}
	pK = m.Env.PyDict_SetItem(m, o, h7, av)
	a = m.M
	h8 = pK
cO:
	h9 = 0
	if h9 <= h8 {
		goto cP
	}
	c = 289
	d = av
	e = h9
	f = x
	g = p
	h = o
	goto a
cN:
	pL = m.Env.PyObject_SetItem(m, o, h7, av)
	a = m.M
	h8 = pL
	goto cO
cP:
	ia = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ia {
		goto aF
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ib
	if ib != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aF:
	ic = 0
	bv = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[100])))
	pN = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[27])))
	pO = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[1])))
	pP = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[101])))
	H = Fn3465(m, bv+667776, ic, pM, pN, pO, pP)
	a = m.M
	if H == 0 {
		N = 292
		O = ic
		P = x
		Q = p
		R = o
		goto f
	}
	pQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	b0 = 0
	pR = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[102])))
	id = m.Env.PyObject_CallObject(m, pS, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+56)) = id
	b1 = 292
	if id == b0 {
		c = b1
		d = H
		e = b0
		f = x
		g = p
		h = o
		goto a
	}
	pT = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[18])))
	aw = Fn3464(m, pU)
	a = m.M
	if aw == 0 {
		c = b1
		d = H
		e = b0
		f = x
		g = p
		h = o
		goto a
	}
	pV = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[103])))
	pW = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ig = *(*int32)(unsafe.Add(a, uint32(pW)+72))
	if ig == 0 {
		goto cQ
	}
	pX = m.T0[ig].(func(*base.Module, int32, int32) int32)(m, aw, ie)
	a = m.M
	cQ = pX
cR:
	if cQ != 0 {
		goto cS
	}
	c = b1
	d = H
	e = aw
	f = x
	g = p
	h = o
	goto a
cQ:
	pY = m.Env.PyObject_GetAttr(m, aw, ie)
	a = m.M
	cQ = pY
	goto cR
cS:
	ih = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ih {
		goto aG
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ii
	if ii != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aG:
	pZ = *(*int32)(unsafe.Add(a, uint32(H)+56))
	*(*int32)(unsafe.Add(a, uint32(pZ)+8)) = cQ
	p0 = m.G2
	*(*int32)(unsafe.Add(a, uint32(H)+72)) = p0 + 1928
	p1 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p2 = m.G9
	p3 = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[47])))
	if p1 != p2 {
		goto cT
	}
	p4 = m.Env.PyDict_SetItem(m, o, ij, H)
	a = m.M
	ik = p4
cU:
	il = 0
	if ik < il {
		c = b1
		d = H
		e = il
		f = x
		g = p
		h = o
		goto a
	}
	im = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < im {
		goto aH
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = in
	if in != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aH:
	io = 0
	bw = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[104])))
	p7 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[27])))
	p8 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[1])))
	p9 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[105])))
	I = Fn3465(m, bw+667792, io, p6, p7, p8, p9)
	a = m.M
	if I != 0 {
		goto cV
	}
	N = 295
	O = io
	P = x
	Q = p
	R = o
	goto f
cT:
	p5 = m.Env.PyObject_SetItem(m, o, ij, H)
	a = m.M
	ik = p5
	goto cU
cV:
	qa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	b2 = 0
	qb = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[102])))
	ip = m.Env.PyObject_CallObject(m, qc, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+56)) = ip
	iq = 295
	if ip == b2 {
		c = iq
		d = I
		e = b2
		f = x
		g = p
		h = o
		goto a
	}
	qd = m.G1
	qe = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[18])))
	ax = Fn3464(m, qe)
	a = m.M
	if ax == 0 {
		c = iq
		d = I
		e = b2
		f = x
		g = p
		h = o
		goto a
	}
	qf = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[106])))
	qg = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	is = *(*int32)(unsafe.Add(a, uint32(qg)+72))
	if is == 0 {
		goto cW
	}
	qh = m.T0[is].(func(*base.Module, int32, int32) int32)(m, ax, ir)
	a = m.M
	cR = qh
cX:
	if cR != 0 {
		goto cY
	}
	s = 295
	q = ax
	t = I
	u = x
	v = p
	w = o
	goto c
cW:
	qi = m.Env.PyObject_GetAttr(m, ax, ir)
	a = m.M
	cR = qi
	goto cX
cY:
	it = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < it {
		goto aI
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = iu
	if iu != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aI:
	qj = *(*int32)(unsafe.Add(a, uint32(I)+56))
	*(*int32)(unsafe.Add(a, uint32(qj)+8)) = cR
	qk = m.G2
	*(*int32)(unsafe.Add(a, uint32(I)+72)) = qk + 1929
	ql = *(*int32)(unsafe.Add(a, uint32(o)+4))
	qm = m.G9
	qn = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[44])))
	if ql != qm {
		goto cZ
	}
	qo = m.Env.PyDict_SetItem(m, o, iv, I)
	a = m.M
	iw = qo
c0:
	ix = 0
	if ix <= iw {
		goto c1
	}
	c = 295
	d = I
	e = ix
	f = x
	g = p
	h = o
	goto a
cZ:
	qp = m.Env.PyObject_SetItem(m, o, iv, I)
	a = m.M
	iw = qp
	goto c0
c1:
	iy = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < iy {
		goto aJ
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = iz
	if iz != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aJ:
	qq = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[96])))
	aR = Fn3463(m, x, qr, p, o)
	a = m.M
	if aR == 0 {
		N = 283
		O = 0
		P = x
		Q = p
		R = o
		goto f
	}
	qs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	iA = 0
	iB = m.G1
	qt = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[1])))
	qu = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[96])))
	qv = m.Env.PyDict_SetItem(m, qt, qu, aR)
	a = m.M
	if !(iA <= qv) {
		c = 283
		d = aR
		e = iA
		f = x
		g = p
		h = o
		goto a
	}
	iC = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < iC {
		goto aK
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = iD
	if iD != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aK:
	iE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iE {
		goto aL
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iF
	if iF != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aL:
	iG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < iG {
		goto aM
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = iH
	if iH != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aM:
	iI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iI {
		goto aN
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = iJ
	if iJ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aN:
	qw = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[33])))
	a4 = Fn3464(m, qx)
	a = m.M
	if a4 == 0 {
		k = 1
		l = 299
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = a4
	E = m.Env.PyTuple_FromArray(m, n+48, int32(1))
	a = m.M
	if E == 0 {
		iK = 0
		b3 = 299
		b4 = iK
		b5 = a4
		b6 = iK
		goto v
	}
	iL = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < iL {
		goto aO
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = iM
	if iM != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aO:
	iN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iN {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = iN + 1
c2:
	cS = 299
	y = Fn3460(m, E)
	a = m.M
	if y == 0 {
		iO = 0
		N = cS
		O = iO
		P = E
		Q = E
		R = iO
		goto f
	}
	iP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iP {
		goto aP
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = iQ
	if iQ != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aP:
	iR = 0
	F = Fn3461(m, y)
	a = m.M
	if F == 0 {
		N = cS
		O = iR
		P = E
		Q = 0
		R = y
		goto f
	}
	cT = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[107])))
	qy = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[27])))
	qz = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[108])))
	r = Fn3462(m, F, y, iS, iS, qy, qz)
	a = m.M
	if r == 0 {
		N = cS
		O = iR
		P = E
		Q = F
		R = y
		goto f
	}
	if y == E {
		goto c3
	}
	iT = 0
	qA = m.G1
	qB = m.Env.PyDict_SetItemString(m, r, qA+83216, E)
	a = m.M
	if !(iT <= qB) {
		c = 299
		d = r
		e = iT
		f = E
		g = F
		h = y
		goto a
	}
c3:
	iU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iU {
		goto aQ
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = iV
	if iV != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aQ:
	iW = 302
	iX = 0
	bx = m.G1
	qC = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[109])))
	qD = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[27])))
	qE = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[1])))
	qF = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[110])))
	ay = Fn3465(m, bx+667808, iX, qC, qD, qE, qF)
	a = m.M
	if ay == 0 {
		c = iW
		d = r
		e = 0
		f = iX
		g = F
		h = y
		goto a
	}
	qG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	qH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	qI = m.G9
	qJ = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[41])))
	if qH != qI {
		goto c4
	}
	qK = m.Env.PyDict_SetItem(m, r, iY, ay)
	a = m.M
	iZ = qK
c5:
	i0 = 0
	if i0 <= iZ {
		goto c6
	}
	c = iW
	d = r
	e = i0
	f = ay
	g = F
	h = y
	goto a
c4:
	qL = m.Env.PyObject_SetItem(m, r, iY, ay)
	a = m.M
	iZ = qL
	goto c5
c6:
	i1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < i1 {
		goto aR
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = i2
	if i2 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aR:
	i3 = 305
	i4 = 0
	by = m.G1
	qM = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[111])))
	qN = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[27])))
	qO = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[1])))
	qP = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[112])))
	az = Fn3465(m, by+667824, i4, qM, qN, qO, qP)
	a = m.M
	if az == 0 {
		c = i3
		d = r
		e = 0
		f = i4
		g = F
		h = y
		goto a
	}
	qQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	qR = *(*int32)(unsafe.Add(a, uint32(r)+4))
	qS = m.G9
	qT = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[47])))
	if qR != qS {
		goto c7
	}
	qU = m.Env.PyDict_SetItem(m, r, i5, az)
	a = m.M
	i6 = qU
c8:
	i7 = 0
	if i7 <= i6 {
		goto c9
	}
	c = i3
	d = r
	e = i7
	f = az
	g = F
	h = y
	goto a
c7:
	qV = m.Env.PyObject_SetItem(m, r, i5, az)
	a = m.M
	i6 = qV
	goto c8
c9:
	i8 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < i8 {
		goto aS
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = i9
	if i9 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aS:
	ja = 308
	jb = 0
	bz = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[113])))
	qX = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[27])))
	qY = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[1])))
	qZ = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[114])))
	aA = Fn3465(m, bz+667840, jb, qW, qX, qY, qZ)
	a = m.M
	if aA == 0 {
		c = ja
		d = r
		e = 0
		f = jb
		g = F
		h = y
		goto a
	}
	q0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	q1 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	q2 = m.G9
	q3 = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[44])))
	if q1 != q2 {
		goto da
	}
	q4 = m.Env.PyDict_SetItem(m, r, jc, aA)
	a = m.M
	jd = q4
db:
	je = 0
	if je <= jd {
		goto dc
	}
	c = ja
	d = r
	e = je
	f = aA
	g = F
	h = y
	goto a
da:
	q5 = m.Env.PyObject_SetItem(m, r, jc, aA)
	a = m.M
	jd = q5
	goto db
dc:
	jf = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < jf {
		goto aT
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = jg
	if jg != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aT:
	jh = 299
	q6 = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[107])))
	aS = Fn3463(m, F, q7, y, r)
	a = m.M
	if aS == 0 {
		ji = 0
		c = jh
		d = r
		e = ji
		f = ji
		g = F
		h = y
		goto a
	}
	q8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aS)
	a = m.M
	jj = 0
	jk = m.G1
	q9 = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[1])))
	ra = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[107])))
	rb = m.Env.PyDict_SetItem(m, q9, ra, aS)
	a = m.M
	if rb < jj {
		c = jh
		d = r
		e = jj
		f = aS
		g = F
		h = y
		goto a
	}
	jl = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jl {
		goto aU
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = jm
	if jm != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aU:
	jn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jn {
		goto aV
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jo
	if jo != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aV:
	jp = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < jp {
		goto aW
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = jq
	if jq != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aW:
	jr = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < jr {
		goto aX
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = js
	if js != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aX:
	a5 = m.Env.PyDict_New(m)
	a = m.M
	if a5 == 0 {
		goto d
	}
	jt = 0
	ju = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[1])))
	rd = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[115])))
	re = m.Env.PyDict_SetItem(m, rc, rd, a5)
	a = m.M
	if !(jt <= re) {
		b7 = 1
		b8 = jt
		b9 = a5
		goto u
	}
	jv = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < jv {
		goto g
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = jw
	if jw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	goto g
a2:
	rm = m.Env.PyErr_Occurred(m)
	a = m.M
	if rm != 0 {
		goto g
	}
	rn = m.G1
	ro = m.G3
	rp = *(*int32)(unsafe.Add(a, uint32(ro)))
	m.Env.PyErr_SetString(m, rp, rn+22798)
	a = m.M
	goto g
a4:
	jY = 0
	goto a5
}
func Fn3750(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var I, kC, b, dP, dQ, dR, dS, kD, cN, kE, ba, dT, dU, kF, kG, kH int32
	var bb, cO, bT, am, kI, dV, kJ, dW, kK, kL, u, dX, dY, dZ, kM, kN int32
	var bU, bV, d0, d1, d2, d3, aH, bc, d4, d5, d6, bd, d7, d8, d9, ea int32
	var eb, ec, ed, ee, kO, be, kP, kQ, kR, kS, bf, bW, bg, ef, eg, cP int32
	var eh, cQ, kT, kU, bX, ei, ej, cR, ek, el, em, en, kV, cS, kW, bh int32
	var eo, ep, kX, kY, kZ, bi, cT, bY, an, k0, eq, k1, er, k2, k3, v int32
	var es, et, eu, ev, k4, k5, bZ, b0, ew, ex, ey, ez, aI, eA, eB, eC int32
	var w, eD, eE, cU, eF, eG, eH, k6, k7, k8, k9, eI, eJ, eK, eL, eM int32
	var eN, eO, la, cV, lb, bj, eP, eQ, lc, ld, le, bk, cW, b1, ao, lf int32
	var eR, lg, eS, lh, li, x, eT, eU, eV, eW, lj, lk, b2, b3, eX, eY int32
	var eZ, e0, aJ, e1, e2, e3, y, e4, e5, b4, cX, e6, e7, cY, ll, lm int32
	var ln, lo, e8, e9, fa, fb, fc, bl, lp, lq, lr, ls, cZ, c0, fd, fe int32
	var ff, fg, j, l, lt, lu, fh, lv, fi, lw, bm, lx, ly, lz, lA, bn int32
	var b5, bo, fj, fk, c1, lB, c2, lC, c3, lD, fl, lE, fm, lF, n, lG int32
	var fn, lH, fo, lI, lJ, q, fp, fq, lK, Q, fr, lL, lM, k, fs, ft int32
	var fu, fv, fw, fx, fy, fz, fA, lN, c4, lO, bp, fB, fC, lP, lQ, lR int32
	var c5, c6, fD, ap, lS, fE, lT, fF, lU, lV, z, fG, fH, fI, fJ, lW int32
	var lX, b6, b7, fK, fL, fM, fN, aK, fO, fP, bq, fQ, J, fR, fS, fT int32
	var fU, fV, fW, fX, fY, lY, c7, lZ, br, fZ, f0, l3, l4, l5, f1, c8 int32
	var aq, l6, f2, l7, f3, l8, l9, K, f4, f5, f6, ma, mb, b8, c9, f7 int32
	var f8, f9, ga, gb, gc, bs, gd, ge, mc, b9, gf, gg, gh, gi, gj, bt int32
	var gk, gl, gm, gn, ca, aL, md, me, R, mf, gp, mg, gq, mh, mi, A int32
	var gr, gs, mj, mk, S, ml, gt, mm, gu, mn, mo, ar, gv, gw, mp, mq int32
	var cb, da, gx, gy, gz, gA, db, gB, gC, gD, aM, gE, gF, cc, dc, gG int32
	var gH, gI, mr, ms, T, mt, gJ, mu, gK, mv, mw, as, gL, gM, gN, gO int32
	var gP, gQ, dd, gR, mx, my, U, gS, mz, gT, mA, gU, mB, mC, B, gV int32
	var gW, mD, gX, mE, gY, mF, mG, cd, mH, mI, ce, de, gZ, g0, g1, g2 int32
	var g3, g4, aN, g5, mJ, at, g6, mK, mL, df, g7, g8, g9, ha, hb, hc int32
	var au, hd, cf, cg, ch, ci, cj, ck, aO, he, aP, mM, mN, V, mO, mP int32
	var hf, mQ, hg, mR, mS, s, hh, hi, mT, mU, W, mV, hj, mW, hk, mX int32
	var mY, av, hl, hm, mZ, m0, cl, dg, hn, ho, hp, hq, hr, dh, hs, ht int32
	var bu, hu, hv, hw, di, hx, hy, dj, hz, hA, cm, m1, m2, m3, hB, hC int32
	var hD, bv, bw, m4, bx, m5, m6, m7, m8, cn, hE, hF, hG, m9, hH, na int32
	var hI, hJ, nb, nc, nd, ne, nf, ng, nh, o, hK, hL, hM, ni, hN, nj int32
	var nk, hO, hP, aw, nl, hQ, nm, hR, nn, no, L, hS, np, nq, hT, dk int32
	var hU, hV, N, nr, ns, by, aQ, hW, aR, hX, bz, co, hY, nt, nu, X int32
	var nv, hZ, nw, h0, nx, ny, aS, h1, h2, nz, h3, h4, bA, dl, h5, nA int32
	var h6, nB, nC, ax, h7, h8, nD, nE, h9, ia, ib, dm, nF, nG, p, ic int32
	var id, nH, nI, bB, bC, ie, ig, dn, ih, ii, cp, bD, ay, cq, aT, ij int32
	var ik, il, do, nJ, nK, im, in, io, dp, nL, nM, nN, nO, cr, cs, nP int32
	var nQ, bE, bF, ip, iq, ir, nR, nS, nT, nU, is, nV, nW, Y, nX, it int32
	var nY, iu, nZ, n0, C, iv, iw, n1, n2, Z, n3, ix, n4, iy, n5, n6 int32
	var aU, iz, iA, n7, n8, ct, cu, iB, iC, iD, iE, iF, iG, iH, dq, aV int32
	var iI, iJ, dr, iK, iL, ds, iM, iN, bG, iO, cv, n9, oa, aa, ob, iP int32
	var oc, iQ, od, oe, D, iR, iS, of, og, ab, oh, iT, oi, iU, oj, ok int32
	var ac, iV, iW, iX, ol, om, ad, on, iY, oo, iZ, op, oq, aW, i0, i1 int32
	var or, os, cw, cx, i2, i3, i4, i5, bH, i6, i7, i8, bI, ot, i9, ja int32
	var jb, jc, jd, je, jf, jg, jh, ou, ji, jj, jk, jl, cy, cz, cA, cB int32
	var jm, az, aX, aY, aZ, ov, ow, ox, r, bJ, oy, oz, oA, oB, jn, oC int32
	var oD, ae, dt, oE, jo, oF, jp, oG, oH, t, jq, jr, oI, oJ, af, oK int32
	var js, oL, jt, oM, oN, a0, ju, jv, oO, oP, cC, du, jw, jx, jy, jz int32
	var jA, jB, bK, jC, oQ, oR, jD, jE, jF, jG, bL, dv, jH, jI, aA, aB int32
	var oS, oT, ag, oU, jJ, oV, jK, oW, oX, E, jL, jM, oY, oZ, ah, o0 int32
	var jN, o1, jO, o2, o3, cD, jP, jQ, o4, o5, ai, o6, jR, o7, jS, o8 int32
	var o9, a1, jT, jU, pa, pb, cE, dw, jV, jW, jX, jY, dx, bM, jZ, j0 int32
	var bN, dy, j1, j2, j3, j4, j5, j6, cF, j7, j8, pc, pd, pe, pf, pg int32
	var ph, aj, F, G, H, pi, pj, pk, pl, a2, pm, pn, j9, ka, aC, aD int32
	var aE, dz, dA, dB, dC, dD, dE, bO, dF, kb, kc, dG, dH, dI, dJ, dK int32
	var dL, dM, dN, ak, al, aF, aG, dO, cG, cH, c, d, e, f, g, h int32
	var i, kd, O, a3, a4, a5, a6, a7, a8, a9, P, cI, ke, kf, cJ, kg int32
	var kh, cK, ki, kj, kk, kl, km, kn, ko, kp, cL, cM, bP, bQ, bR, bS int32
	var kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB int32
	I = 0
	kC = m.G0
	b = kC - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	dP = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < dP {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = dP + 1
bw:
	dQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dQ {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = dQ + 1
bx:
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dR
	dS = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[116])))
	cN = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[117])))
	kE = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	ba = m.Env.X_PyDict_GetItem_KnownHash(m, kD, cN, kE)
	a = m.M
	if ba == dR {
		goto by
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dT {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = dT + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ba
	am = ba
bA:
	kI = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[118])))
	kJ = *(*int32)(unsafe.Add(a, uint32(am)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(kJ)+72))
	if dW == 0 {
		goto bB
	}
	kK = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, am, dV)
	a = m.M
	u = kK
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	dX = 90
	if u == 0 {
		cG = dX
		goto i
	}
	dY = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dY {
		goto J
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dZ
	if dZ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	kM = *(*int32)(unsafe.Add(a, uint32(u)+4))
	kN = m.G43
	if kM == kN {
		goto bD
	}
	aH = 0
	bc = u
	d4 = b + 4
	d5 = -2147483648
bE:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d6
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	bd = Fn3652(m, bc, d4, d5)
	a = m.M
	if aH == d6 {
		goto m
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < d7 {
		goto m
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = d8
	if d8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
m:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ea {
		goto K
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = eb
	if eb != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
K:
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ec
	if bd == ec {
		aF = d9
		aG = dX
		goto d
	}
	ed = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ed {
		goto L
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ee
	if ee != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
L:
	kO = m.G5
	if bd == kO {
		goto bF
	}
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = be
	kP = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kQ
	kR = m.G6
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	bf = Fn3652(m, kS, b+4, -2147483647)
	a = m.M
	Fn3634(m, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = be
	bW = 92
	if bf == be {
		aF = be
		aG = bW
		goto d
	}
	bg = 0
	Fn3681(m, bf, bg, bg)
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ef {
		aF = bg
		aG = bW
		goto d
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = eg
	if eg != 0 {
		aF = bg
		aG = bW
		goto d
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	cP = 0
	c = l1
	d = l2
	e = bg
	f = cP
	g = bW
	h = cP
	i = cP
a:
	kd = 0
	O = kd
	a3 = c
	a4 = d
	a5 = e
	a6 = f
	a7 = g
	a8 = h
	a9 = i
	P = kd
f:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cI == 0 {
		goto n
	}
	ke = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < ke {
		goto n
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = kf
	if kf != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
n:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cJ == 0 {
		goto o
	}
	kg = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < kg {
		goto o
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = kh
	if kh != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
o:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if cK == 0 {
		goto p
	}
	ki = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < ki {
		goto p
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = kj
	if kj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
p:
	if P == 0 {
		goto q
	}
	kk = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < kk {
		goto q
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = kl
	if kl != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
q:
	if O == 0 {
		goto r
	}
	km = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < km {
		goto r
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = kn
	if kn != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
r:
	ko = m.G1
	Fn3649(m, ko+40385, a7, ko+1173)
	a = m.M
	kp = 0
	cL = a3
	cM = a4
	bP = a5
	bQ = a6
	bR = a8
	bS = a9
bG:
	if bP == 0 {
		goto s
	}
	kq = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < kq {
		goto s
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = kr
	if kr != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
s:
	if bR == 0 {
		goto t
	}
	ks = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ks {
		goto t
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = kt
	if kt != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
t:
	if bQ == 0 {
		goto u
	}
	ku = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ku {
		goto u
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = kv
	if kv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
u:
	if bS == 0 {
		goto v
	}
	kw = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < kw {
		goto v
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = kx
	if kx != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
v:
	ky = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < ky {
		goto M
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = kz
	if kz != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
M:
	kA = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < kA {
		goto N
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = kB
	if kB != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
N:
	m.G0 = b + 48
	return kp
by:
	dU = m.Env.PyErr_Occurred(m)
	a = m.M
	if dU == 0 {
		goto O
	}
	kF = m.G11
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	kH = m.Env.PyErr_GivenExceptionMatches(m, dU, kG)
	a = m.M
	if kH != 0 {
		goto bH
	}
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bb
	c = l1
	d = l2
	e = bb
	f = bb
	g = 90
	h = bb
	i = bb
	goto a
O:
	cO = Fn3651(m, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cO
	if cO != 0 {
		am = cO
		goto bA
	}
	bT = 0
	c = l1
	d = l2
	e = bT
	f = bT
	g = 90
	h = bT
	i = bT
	goto a
bH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
bB:
	kL = m.Env.PyObject_GetAttr(m, am, dV)
	a = m.M
	u = kL
	goto bC
i:
	cH = 0
	c = l1
	d = l2
	e = cH
	f = cH
	g = cG
	h = cH
	i = cH
	goto a
bD:
	bU = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(u)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < d0 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = d0 + 1
bI:
	d1 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < d1 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = d1 + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bV
	d2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d2 {
		goto P
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d3
	if d3 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
P:
	aH = bU
	bc = bV
	d4 = b
	d5 = 1
	goto bE
d:
	dO = 0
	c = l1
	d = l2
	e = aF
	f = dO
	g = aG
	h = dO
	i = dO
	goto a
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0
	eh = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eh {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = eh + 1
bK:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cQ
	kT = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	bX = m.Env.PyObject_VectorcallMethod(m, kU, b, int32(-2147483647), cQ)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ei {
		goto Q
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ej
	if ej != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	if bX == 0 {
		cR = 0
		c = l1
		d = l2
		e = cQ
		f = cR
		g = 95
		h = cR
		i = cR
		goto a
	}
	ek = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ek {
		goto R
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = el
	if el != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
R:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = em
	en = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[116])))
	cS = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[121])))
	kW = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	bh = m.Env.X_PyDict_GetItem_KnownHash(m, kV, cS, kW)
	a = m.M
	if bh == em {
		goto bL
	}
	eo = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < eo {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = eo + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bh
	an = bh
bN:
	k0 = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[122])))
	k1 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	er = *(*int32)(unsafe.Add(a, uint32(k1)+72))
	if er == 0 {
		goto bO
	}
	k2 = m.T0[er].(func(*base.Module, int32, int32) int32)(m, an, eq)
	a = m.M
	v = k2
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	es = 97
	if v == 0 {
		cG = es
		goto i
	}
	et = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < et {
		goto S
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eu
	if eu != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
S:
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ev
	k4 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	k5 = m.G43
	if k4 == k5 {
		goto bQ
	}
	aI = ev
	eA = v
	eB = b + 4
	eC = -2147483647
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	w = Fn3652(m, eA, eB, eC)
	a = m.M
	if aI == 0 {
		goto w
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eD {
		goto w
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eE
	if eE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	cU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eF = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < eF {
		goto T
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = eG
	if eG != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
T:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eH
	if w == eH {
		cG = es
		goto i
	}
	k6 = m.G31
	if w == k6 {
		goto U
	}
	k7 = m.G30
	if w == k7 {
		goto U
	}
	k8 = m.G5
	if w != k8 {
		goto bS
	}
U:
	k9 = m.G31
	eK = base.B2i32(w == k9)
bT:
	eL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eL {
		goto V
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eM
	if eM != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
V:
	if eK != 0 {
		j = l1
		l = 0
		goto W
	}
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eN
	eO = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[116])))
	cV = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[123])))
	lb = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, la, cV, lb)
	a = m.M
	if bj == eN {
		goto bU
	}
	eP = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < eP {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = eP + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bj
	ao = bj
bW:
	lf = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[124])))
	lg = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(lg)+72))
	if eS == 0 {
		goto bX
	}
	lh = m.T0[eS].(func(*base.Module, int32, int32) int32)(m, ao, eR)
	a = m.M
	x = lh
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x
	eT = 98
	if x == 0 {
		cG = eT
		goto i
	}
	eU = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eU {
		goto X
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eV
	if eV != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
X:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eW
	lj = *(*int32)(unsafe.Add(a, uint32(x)+4))
	lk = m.G43
	if lj == lk {
		goto bZ
	}
	aJ = eW
	e1 = x
	e2 = b + 4
	e3 = -2147483647
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	y = Fn3652(m, e1, e2, e3)
	a = m.M
	if aJ == 0 {
		goto x
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < e4 {
		goto x
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e5
	if e5 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
x:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b4
	cX = *(*int32)(unsafe.Add(a, uint32(b)+44))
	e6 = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < e6 {
		goto Y
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = e7
	if e7 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	if y != 0 {
		goto b1
	}
	cY = 0
	c = l1
	d = l2
	e = cY
	f = b4
	g = eT
	h = cY
	i = cY
	goto a
bL:
	ep = m.Env.PyErr_Occurred(m)
	a = m.M
	if ep == 0 {
		goto Z
	}
	kX = m.G11
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	kZ = m.Env.PyErr_GivenExceptionMatches(m, ep, kY)
	a = m.M
	if kZ != 0 {
		goto b2
	}
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bi
	c = l1
	d = l2
	e = bi
	f = bi
	g = 97
	h = bi
	i = bi
	goto a
Z:
	cT = Fn3651(m, cS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cT
	if cT != 0 {
		an = cT
		goto bN
	}
	bY = 0
	c = l1
	d = l2
	e = bY
	f = bY
	g = 97
	h = bY
	i = bY
	goto a
b2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
bO:
	k3 = m.Env.PyObject_GetAttr(m, an, eq)
	a = m.M
	v = k3
	goto bP
bQ:
	bZ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ew {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ew + 1
b3:
	ex = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < ex {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = ex + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b0
	ey = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ey {
		goto aa
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ez
	if ez != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aa:
	aI = bZ
	eA = b0
	eB = b
	eC = 2
	goto bR
c:
	c = j
	d = n
	e = l
	f = ak
	g = al
	h = k
	i = 0
	goto a
y:
	O = 0
	a3 = dG
	a4 = dH
	a5 = dI
	a6 = dJ
	a7 = dK
	a8 = dL
	a9 = dM
	P = dN
	goto f
z:
	kb = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < kb {
		goto ab
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = kc
	if kc != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
ab:
	dG = dz
	dH = dA
	dI = dB
	dJ = dC
	dK = dD
	dL = dE
	dM = 0
	dN = dF
	goto y
e:
	dz = j
	dA = n
	dB = l
	dC = aC
	dD = aD
	dE = k
	bO = aE
	dF = 0
	goto z
ac:
	ka = 0
	O = ka
	a3 = j
	a4 = n
	a5 = l
	a6 = ca
	a7 = aL
	a8 = k
	a9 = ka
	P = j9
	goto f
j:
	hK = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[125])))
	hM = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[126])))
	ni = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hN = *(*int32)(unsafe.Add(a, uint32(ni)+76))
	if hN == 0 {
		goto b5
	}
	nj = m.T0[hN].(func(*base.Module, int32, int32, int32) int32)(m, l0, hM, hL)
	a = m.M
	hO = nj
b6:
	hP = 0
	if hP <= hO {
		goto b7
	}
	c = j
	d = n
	e = l
	f = o
	g = 126
	h = k
	i = hP
	goto a
g:
	m4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn3634(m, m4)
	a = m.M
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bx
	Fn3634(m, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bx
	m5 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn3634(m, m5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bx
	Fn3634(m, bv)
	a = m.M
	m6 = m.G25
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	m8 = Fn3753(m, aP, m7)
	a = m.M
	if m8 == bx {
		goto b8
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aP)+88))
	hE = 0
	*(*int32)(unsafe.Add(a, uint32(aP)+88)) = hE
	if cn == hE {
		goto A
	}
	hF = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < hF {
		goto A
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = hG
	if hG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
A:
	m9 = m.G5
	hH = *(*int32)(unsafe.Add(a, uint32(m9)))
	if 1073741823 < hH {
		goto b9
	}
	na = m.G5
	*(*int32)(unsafe.Add(a, uint32(na))) = hH + 1
b9:
	hI = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hI {
		goto ad
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hJ
	if hJ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ad:
	nb = *(*int32)(unsafe.Add(a, uint32(b)+32))
	nc = *(*int32)(unsafe.Add(a, uint32(b)+28))
	nd = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn3747(m, aP, nb, nc, nd)
	a = m.M
	ne = m.G5
	o = ne
	goto j
ae:
	hB = m.G5
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < hC {
		o = hB
		goto j
	}
	hD = m.G5
	*(*int32)(unsafe.Add(a, uint32(hD))) = hC + 1
	o = hD
	goto j
ca:
	he = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = he
	aP = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn3752(m, aP, b+32, b+28, b+24)
	a = m.M
	mM = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[127])))
	V = Fn3643(m, mN)
	a = m.M
	if V != 0 {
		goto cb
	}
	mO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bv = he
	bw = mO
	goto g
B:
	aO = 0
	if ck != 0 {
		dz = cf
		dA = cg
		dB = ch
		dC = aO
		dD = ci
		dE = cj
		bO = ck
		dF = aO
		goto z
	}
	O = aO
	a3 = cf
	a4 = cg
	a5 = ch
	a6 = aO
	a7 = ci
	a8 = cj
	a9 = aO
	P = aO
	goto f
bS:
	eI = 0
	eJ = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if eI <= eJ {
		eK = eJ
		goto bT
	}
	cf = l1
	cg = l2
	ch = 0
	ci = 97
	cj = eI
	ck = w
	goto B
af:
	lG = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[128])))
	lH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(lH)+72))
	if fo == 0 {
		goto cc
	}
	lI = m.T0[fo].(func(*base.Module, int32, int32) int32)(m, l0, fn)
	a = m.M
	q = lI
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	fp = 0
	if q == fp {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	fq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fq {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = fq + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	lK = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q
	if Q == 0 {
		goto ag
	}
	fr = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fr {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = fr + 1
cf:
	lL = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[130])))
	k = m.Env.PyObject_VectorcallMethod(m, lM, b, int32(-2147483646), Q)
	a = m.M
	fs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fs {
		goto ah
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ft
	if ft != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	fu = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fu {
		goto ai
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fv
	if fv != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	fw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fw {
		goto aj
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fx
	if fx != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if k != 0 {
		goto cg
	}
ag:
	fy = 0
	c = j
	d = n
	e = l
	f = fp
	g = 110
	h = fy
	i = fy
	goto a
ak:
	lC = m.G5
	if c2 != 0 {
		goto ch
	}
	c3 = 0
	c = j
	d = lC
	e = l
	f = c3
	g = 108
	h = c3
	i = c3
	goto a
ci:
	lB = m.Env.PyObject_GetAttr(m, l0, fh)
	a = m.M
	c2 = lB
	goto ak
cj:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = bm
	lx = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ly
	lz = m.G10
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	bn = Fn3652(m, lA, b+4, -2147483647)
	a = m.M
	Fn3634(m, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bm
	b5 = 104
	if bn == bm {
		aF = bm
		aG = b5
		goto d
	}
	bo = 0
	Fn3681(m, bn, bo, bo)
	a = m.M
	fj = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fj {
		aF = bo
		aG = b5
		goto d
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fk
	if fk != 0 {
		aF = bo
		aG = b5
		goto d
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	c1 = 0
	c = l1
	d = l2
	e = bo
	f = c1
	g = b5
	h = c1
	i = c1
	goto a
W:
	lt = m.G5
	if l2 != lt {
		n = l2
		goto af
	}
	lu = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[132])))
	lv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(lv)+72))
	if fi == 0 {
		goto ci
	}
	lw = m.T0[fi].(func(*base.Module, int32, int32) int32)(m, l0, fh)
	a = m.M
	c2 = lw
	goto ak
bU:
	eQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eQ == 0 {
		goto al
	}
	lc = m.G11
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	le = m.Env.PyErr_GivenExceptionMatches(m, eQ, ld)
	a = m.M
	if le != 0 {
		goto ck
	}
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bk
	c = l1
	d = l2
	e = bk
	f = bk
	g = 98
	h = bk
	i = bk
	goto a
al:
	cW = Fn3651(m, cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cW
	if cW != 0 {
		ao = cW
		goto bW
	}
	b1 = 0
	c = l1
	d = l2
	e = b1
	f = b1
	g = 98
	h = b1
	i = b1
	goto a
ck:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto al
bX:
	li = m.Env.PyObject_GetAttr(m, ao, eR)
	a = m.M
	x = li
	goto bY
bZ:
	b2 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	eX = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < eX {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = eX + 1
cl:
	eY = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < eY {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = eY + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b3
	eZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eZ {
		goto am
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e0
	if e0 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
am:
	aJ = b2
	e1 = b3
	e2 = b
	e3 = 2
	goto b0
b1:
	ll = m.G31
	if y == ll {
		goto an
	}
	lm = m.G30
	if y == lm {
		goto an
	}
	ln = m.G5
	if y != ln {
		goto cn
	}
an:
	lo = m.G31
	fa = base.B2i32(y == lo)
co:
	fb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fb {
		goto ao
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fc
	if fc != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ao:
	if fa == 0 {
		goto cj
	}
	bl = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[133])))
	lq = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[134])))
	lr = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[116])))
	ls = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[135])))
	cZ = Fn3648(m, bl+671952, 8, lp, lq, lr, ls)
	a = m.M
	if cZ != 0 {
		goto cp
	}
	c0 = 0
	c = l1
	d = l2
	e = c0
	f = b4
	g = 99
	h = c0
	i = c0
	goto a
cn:
	e8 = 0
	e9 = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if e8 <= e9 {
		fa = e9
		goto co
	}
	cf = l1
	cg = l2
	ch = 0
	ci = 98
	cj = e8
	ck = y
	goto B
cp:
	fd = Fn3751(m, l1)
	a = m.M
	if fd == 0 {
		fe = 0
		c = l1
		d = l2
		e = cZ
		f = b4
		g = 102
		h = fe
		i = fe
		goto a
	}
	ff = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ff {
		goto ap
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = fg
	if fg != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
ap:
	j = fd
	l = cZ
	goto W
ch:
	lD = m.G5
	fl = *(*int32)(unsafe.Add(a, uint32(lD)))
	if 1073741823 < fl {
		goto aq
	}
	lE = m.G5
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(lE))) = fm
	if fm != 0 {
		goto aq
	}
	lF = m.G5
	m.Env.X_Py_Dealloc(m, lF)
	a = m.M
aq:
	n = c2
	goto af
cc:
	lJ = m.Env.PyObject_GetAttr(m, l0, fn)
	a = m.M
	q = lJ
	goto cd
cg:
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fz
	fA = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[116])))
	c4 = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[136])))
	lO = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	bp = m.Env.X_PyDict_GetItem_KnownHash(m, lN, c4, lO)
	a = m.M
	if bp == fz {
		goto cq
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fB {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = fB + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bp
	ap = bp
cs:
	lS = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[137])))
	lT = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(lT)+72))
	if fF == 0 {
		goto ct
	}
	lU = m.T0[fF].(func(*base.Module, int32, int32) int32)(m, ap, fE)
	a = m.M
	z = lU
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	fG = 112
	if z != 0 {
		goto cv
	}
	fH = 0
	c = j
	d = n
	e = l
	f = fH
	g = fG
	h = k
	i = fH
	goto a
cq:
	fC = m.Env.PyErr_Occurred(m)
	a = m.M
	if fC == 0 {
		goto ar
	}
	lP = m.G11
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	lR = m.Env.PyErr_GivenExceptionMatches(m, fC, lQ)
	a = m.M
	if lR != 0 {
		goto cw
	}
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c5
	c = j
	d = n
	e = l
	f = c5
	g = 112
	h = k
	i = c5
	goto a
ar:
	c6 = Fn3651(m, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c6
	if c6 != 0 {
		ap = c6
		goto cs
	}
	fD = 0
	c = j
	d = n
	e = l
	f = fD
	g = 112
	h = k
	i = fD
	goto a
cw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ar
ct:
	lV = m.Env.PyObject_GetAttr(m, ap, fE)
	a = m.M
	z = lV
	goto cu
cv:
	fI = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fI {
		goto as
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fJ
	if fJ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	lW = *(*int32)(unsafe.Add(a, uint32(z)+4))
	lX = m.G43
	if lW == lX {
		goto cx
	}
	aK = 0
	fO = -2147483648
	fP = b + 4
	bq = z
cy:
	fQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fQ
	*(*int32)(unsafe.Add(a, uint32(b))) = aK
	J = Fn3652(m, bq, fP, fO)
	a = m.M
	if aK == fQ {
		goto C
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fR {
		goto C
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fS
	if fS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
C:
	fT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fU {
		goto at
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fV
	if fV != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
at:
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fW
	if J == fW {
		ak = fT
		al = fG
		goto c
	}
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fX
	fY = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[116])))
	c7 = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[136])))
	lZ = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	br = m.Env.X_PyDict_GetItem_KnownHash(m, lY, c7, lZ)
	a = m.M
	if br == fX {
		goto cz
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fZ {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = fZ + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = br
	aq = br
cB:
	l6 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[138])))
	l7 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	f3 = *(*int32)(unsafe.Add(a, uint32(l7)+72))
	if f3 == 0 {
		goto cC
	}
	l8 = m.T0[f3].(func(*base.Module, int32, int32) int32)(m, aq, f2)
	a = m.M
	K = l8
cD:
	f4 = 112
	if K != 0 {
		goto cE
	}
	aC = 0
	aD = f4
	aE = J
	goto e
cx:
	b6 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	fK = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < fK {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = fK + 1
cF:
	fL = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < fL {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = fL + 1
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b7
	fM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fM {
		goto au
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fN
	if fN != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
au:
	aK = b6
	fO = 1
	fP = b
	bq = b7
	goto cy
cz:
	f0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f0 == 0 {
		goto av
	}
	l3 = m.G11
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	l5 = m.Env.PyErr_GivenExceptionMatches(m, f0, l4)
	a = m.M
	if l5 != 0 {
		goto cH
	}
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f1
	aC = f1
	aD = 112
	aE = J
	goto e
av:
	c8 = Fn3651(m, c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c8
	if c8 != 0 {
		aq = c8
		goto cB
	}
	aC = 0
	aD = 112
	aE = J
	goto e
cH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto av
cC:
	l9 = m.Env.PyObject_GetAttr(m, aq, f2)
	a = m.M
	K = l9
	goto cD
cE:
	f5 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < f5 {
		goto aw
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = f6
	if f6 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	ma = *(*int32)(unsafe.Add(a, uint32(K)+4))
	mb = m.G43
	if ma == mb {
		goto cI
	}
	gb = 0
	gc = b + 4
	bs = K
	gd = -2147483648
cJ:
	ge = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ge
	*(*int32)(unsafe.Add(a, uint32(b))) = gb
	mc = Fn3652(m, bs, gc, gd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = mc
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if b9 == ge {
		goto D
	}
	gf = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < gf {
		goto D
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = gg
	if gg != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
D:
	gh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gi {
		goto ax
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gj
	if gj != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
ax:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bt == 0 {
		aC = gh
		aD = f4
		aE = J
		goto e
	}
	gk = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gk {
		goto ay
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gl
	if gl != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ay:
	gm = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gm {
		goto az
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gn
	if gn != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
az:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ca
	if J != bt {
		goto ae
	}
	aL = 113
	md = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[127])))
	R = Fn3643(m, me)
	a = m.M
	if R == 0 {
		ak = ca
		al = aL
		goto c
	}
	mf = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[139])))
	mg = *(*int32)(unsafe.Add(a, uint32(R)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(mg)+72))
	if gq == 0 {
		goto cK
	}
	mh = m.T0[gq].(func(*base.Module, int32, int32) int32)(m, R, gp)
	a = m.M
	A = mh
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	if A == 0 {
		j9 = R
		goto ac
	}
	gr = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gr {
		goto aA
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gs
	if gs != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aA:
	mj = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[127])))
	S = Fn3643(m, mk)
	a = m.M
	if S == 0 {
		ak = ca
		al = aL
		goto c
	}
	ml = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[140])))
	mm = *(*int32)(unsafe.Add(a, uint32(S)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(mm)+72))
	if gu == 0 {
		goto cM
	}
	mn = m.T0[gu].(func(*base.Module, int32, int32) int32)(m, S, gt)
	a = m.M
	ar = mn
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar
	if ar == 0 {
		j9 = S
		goto ac
	}
	gv = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gv {
		goto aB
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gw
	if gw != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aB:
	mp = *(*int32)(unsafe.Add(a, uint32(A)+4))
	mq = m.G43
	if mp == mq {
		goto cO
	}
	db = 0
	gB = A
	gC = b + 4
	gD = -2147483647
cP:
	*(*int32)(unsafe.Add(a, uint32(b))) = db
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	aM = Fn3652(m, gB, gC, gD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aM
	Fn3634(m, db)
	a = m.M
	gE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gE {
		goto aC
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gF
	if gF != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aC:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cc
	dc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	gG = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < gG {
		goto aD
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = gH
	if gH != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
aD:
	gI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gI
	if aM == gI {
		ak = cc
		al = aL
		goto c
	}
	mr = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[127])))
	T = Fn3643(m, ms)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = T
	if T == 0 {
		ak = cc
		al = aL
		goto c
	}
	mt = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[141])))
	mu = *(*int32)(unsafe.Add(a, uint32(T)+4))
	gK = *(*int32)(unsafe.Add(a, uint32(mu)+72))
	if gK == 0 {
		goto cQ
	}
	mv = m.T0[gK].(func(*base.Module, int32, int32) int32)(m, T, gJ)
	a = m.M
	as = mv
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = as
	if as == 0 {
		ak = cc
		al = aL
		goto c
	}
	gL = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gL {
		goto aE
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gM
	if gM != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	gN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gN {
		goto aF
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gO
	if gO != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	gP = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gP {
		goto aG
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gQ
	if gQ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aG:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dd
	if aM != as {
		goto ae
	}
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gR
	mx = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[142])))
	U = Fn3643(m, my)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = U
	gS = 115
	if U == gR {
		ak = dd
		al = gS
		goto c
	}
	mz = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[143])))
	mA = *(*int32)(unsafe.Add(a, uint32(U)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(mA)+72))
	if gU == 0 {
		goto cS
	}
	mB = m.T0[gU].(func(*base.Module, int32, int32) int32)(m, U, gT)
	a = m.M
	B = mB
cT:
	if B == 0 {
		ak = dd
		al = gS
		goto c
	}
	gV = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gV {
		goto aH
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gW
	if gW != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aH:
	mD = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[144])))
	mE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(mE)+72))
	if gY == 0 {
		goto cU
	}
	mF = m.T0[gY].(func(*base.Module, int32, int32) int32)(m, l0, gX)
	a = m.M
	cd = mF
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cd
	if cd != 0 {
		goto cW
	}
	aC = 0
	aD = 115
	aE = B
	goto e
cI:
	b8 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b8
	c9 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	f7 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < f7 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = f7 + 1
cX:
	f8 = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < f8 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = f8 + 1
cY:
	f9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < f9 {
		goto aI
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ga
	if ga != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aI:
	gb = b8
	gc = b
	bs = c9
	gd = 1
	goto cJ
cK:
	mi = m.Env.PyObject_GetAttr(m, R, gp)
	a = m.M
	A = mi
	goto cL
cM:
	mo = m.Env.PyObject_GetAttr(m, S, gt)
	a = m.M
	ar = mo
	goto cN
cO:
	cb = *(*int32)(unsafe.Add(a, uint32(A)+8))
	da = *(*int32)(unsafe.Add(a, uint32(A)+12))
	gx = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < gx {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = gx + 1
cZ:
	gy = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < gy {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = gy + 1
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cb
	gz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gz {
		goto aJ
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gA
	if gA != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aJ:
	db = da
	gB = cb
	gC = b
	gD = 2
	goto cP
cQ:
	mw = m.Env.PyObject_GetAttr(m, T, gJ)
	a = m.M
	as = mw
	goto cR
cS:
	mC = m.Env.PyObject_GetAttr(m, U, gT)
	a = m.M
	B = mC
	goto cT
cU:
	mG = m.Env.PyObject_GetAttr(m, l0, gX)
	a = m.M
	cd = mG
	goto cV
cW:
	mH = *(*int32)(unsafe.Add(a, uint32(B)+4))
	mI = m.G43
	if mH == mI {
		goto c1
	}
	g3 = b + 4
	g4 = -2147483647
	aN = B
	g5 = 0
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cd
	*(*int32)(unsafe.Add(a, uint32(b))) = g5
	mJ = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[145])))
	if at == 0 {
		hd = aN
		goto c3
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < g6 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = g6 + 1
c4:
	mK = m.Env.PyObject_Vectorcall(m, aN, g3, g4, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = mK
	mL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn3634(m, mL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	df = *(*int32)(unsafe.Add(a, uint32(b)+40))
	g7 = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < g7 {
		goto aK
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = g8
	if g8 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	g9 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < g9 {
		goto aL
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ha
	if ha != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aL:
	hb = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hb {
		goto aM
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = hc
	if hc != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aM:
	au = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if au != 0 {
		goto ca
	}
	hd = 0
c3:
	cf = j
	cg = n
	ch = l
	ci = 115
	cj = k
	ck = hd
	goto B
c1:
	ce = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ce
	de = *(*int32)(unsafe.Add(a, uint32(B)+8))
	gZ = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < gZ {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = gZ + 1
c5:
	g0 = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < g0 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = g0 + 1
c6:
	g1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < g1 {
		goto aN
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = g2
	if g2 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aN:
	g3 = b
	g4 = 2
	aN = de
	g5 = ce
	goto c2
cb:
	mP = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[127])))
	mQ = *(*int32)(unsafe.Add(a, uint32(V)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(mQ)+72))
	if hg == 0 {
		goto c7
	}
	mR = m.T0[hg].(func(*base.Module, int32, int32) int32)(m, V, hf)
	a = m.M
	s = mR
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	if s != 0 {
		goto c9
	}
	bv = V
	bw = 0
	goto g
c7:
	mS = m.Env.PyObject_GetAttr(m, V, hf)
	a = m.M
	s = mS
	goto c8
c9:
	hh = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hh {
		goto aO
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hi
	if hi != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aO:
	mT = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[127])))
	W = Fn3643(m, mU)
	a = m.M
	if W == 0 {
		bv = 0
		bw = s
		goto g
	}
	mV = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[140])))
	mW = *(*int32)(unsafe.Add(a, uint32(W)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(mW)+72))
	if hk == 0 {
		goto da
	}
	mX = m.T0[hk].(func(*base.Module, int32, int32) int32)(m, W, hj)
	a = m.M
	av = mX
db:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av
	if av == 0 {
		bv = W
		bw = s
		goto g
	}
	hl = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hl {
		goto aP
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hm
	if hm != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aP:
	mZ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m0 = m.G43
	if mZ == m0 {
		goto dc
	}
	hr = b + 4
	dh = 0
	hs = s
	ht = -2147483646
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(b))) = dh
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av
	bu = Fn3652(m, hs, hr, ht)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bu
	Fn3634(m, dh)
	a = m.M
	hu = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hu {
		goto aQ
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hv
	if hv != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aQ:
	hw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hw
	di = *(*int32)(unsafe.Add(a, uint32(b)+40))
	hx = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < hx {
		goto aR
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = hy
	if hy != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
aR:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dj
	if bu == dj {
		bv = dj
		bw = hw
		goto g
	}
	hz = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hz {
		goto aS
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = hA
	if hA != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aS:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cm
	m1 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn3634(m, m1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cm
	m2 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn3634(m, m2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cm
	m3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn3634(m, m3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cm
	o = au
	goto j
da:
	mY = m.Env.PyObject_GetAttr(m, W, hj)
	a = m.M
	av = mY
	goto db
dc:
	cl = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(s)+12))
	hn = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < hn {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = hn + 1
de:
	ho = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < ho {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = ho + 1
df:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cl
	hp = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hp {
		goto aT
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hq
	if hq != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aT:
	hr = b
	dh = dg
	hs = cl
	ht = 3
	goto dd
b8:
	nf = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ng = *(*int32)(unsafe.Add(a, uint32(b)+28))
	nh = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn3747(m, aP, nf, ng, nh)
	a = m.M
	c = j
	d = n
	e = l
	f = au
	g = 117
	h = k
	i = bx
	goto a
b5:
	nk = m.Env.PyObject_SetAttr(m, l0, hM, hL)
	a = m.M
	hO = nk
	goto b6
b7:
	aw = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn3752(m, aw, b+24, b+28, b+32)
	a = m.M
	nl = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[128])))
	nm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hR = *(*int32)(unsafe.Add(a, uint32(nm)+72))
	if hR == 0 {
		goto dg
	}
	nn = m.T0[hR].(func(*base.Module, int32, int32) int32)(m, l0, hQ)
	a = m.M
	L = nn
dh:
	if L == 0 {
		goto di
	}
	hS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hS {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = hS + 1
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	np = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[146])))
	hT = 0
	dk = m.Env.PyObject_VectorcallMethod(m, nq, b, int32(-2147483646), hT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dk
	Fn3634(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hU {
		goto aU
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hV
	if hV != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	if dk != 0 {
		goto dk
	}
di:
	N = 0
	Fn3634(m, N)
	a = m.M
	nr = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn3634(m, nr)
	a = m.M
	ns = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn3634(m, ns)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(aw)+88))
	*(*int32)(unsafe.Add(a, uint32(aw)+88)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = by
	if by == N {
		bz = N
		co = N
		goto E
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(by)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aQ
	hW = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < hW {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = hW + 1
dl:
	aR = *(*int32)(unsafe.Add(a, uint32(by)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aR
	if aR != 0 {
		goto dm
	}
	bz = aQ
	co = 0
E:
	hY = 129
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[147])))
	X = Fn3643(m, nu)
	a = m.M
	if X == 0 {
		cA = N
		cB = hY
		goto k
	}
	nv = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[148])))
	nw = *(*int32)(unsafe.Add(a, uint32(X)+4))
	h0 = *(*int32)(unsafe.Add(a, uint32(nw)+72))
	if h0 == 0 {
		goto dn
	}
	nx = m.T0[h0].(func(*base.Module, int32, int32) int32)(m, X, hZ)
	a = m.M
	aS = nx
do:
	if aS != 0 {
		goto dp
	}
	az = 0
	aX = X
	aY = N
	aZ = hY
h:
	ov = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ow = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ox = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn3747(m, aw, ov, ow, ox)
	a = m.M
	r = 0
	bJ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	Fn3634(m, aX)
	a = m.M
	oy = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn3634(m, oy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	oz = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn3634(m, oz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	oA = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn3634(m, oA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	Fn3634(m, aY)
	a = m.M
	Fn3746(m, bJ, b+20, b+16, b+12)
	a = m.M
	Fn3745(m, bJ, b+32, b+28, b+24)
	a = m.M
	oB = m.G5
	if o == oB {
		goto F
	}
	jn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jn
	oC = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[127])))
	ae = Fn3643(m, oD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ae
	dt = 137
	if ae == jn {
		dv = r
		goto aV
	}
	oE = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[139])))
	oF = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	jp = *(*int32)(unsafe.Add(a, uint32(oF)+72))
	if jp == 0 {
		goto dq
	}
	oG = m.T0[jp].(func(*base.Module, int32, int32) int32)(m, ae, jo)
	a = m.M
	t = oG
dr:
	if t == 0 {
		dv = r
		goto aV
	}
	jq = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < jq {
		goto aW
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = jr
	if jr != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aW:
	oI = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[127])))
	af = Fn3643(m, oJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = af
	if af == 0 {
		F = r
		G = dt
		H = t
		goto b
	}
	oK = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[140])))
	oL = *(*int32)(unsafe.Add(a, uint32(af)+4))
	jt = *(*int32)(unsafe.Add(a, uint32(oL)+72))
	if jt == 0 {
		goto ds
	}
	oM = m.T0[jt].(func(*base.Module, int32, int32) int32)(m, af, js)
	a = m.M
	a0 = oM
dt:
	if a0 == 0 {
		F = r
		G = dt
		H = t
		goto b
	}
	ju = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ju {
		goto aX
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = jv
	if jv != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	oO = *(*int32)(unsafe.Add(a, uint32(t)+4))
	oP = m.G43
	if oO == oP {
		goto du
	}
	jA = 0
	jB = b + 4
	bK = t
	jC = -2147483647
dv:
	*(*int32)(unsafe.Add(a, uint32(b))) = jA
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a0
	oQ = Fn3652(m, bK, jB, jC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = oQ
	oR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn3634(m, oR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	jD = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < jD {
		goto aY
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = jE
	if jE != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aY:
	jF = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < jF {
		goto aZ
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = jG
	if jG != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aZ:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bL != 0 {
		goto dw
	}
	dv = 0
aV:
	F = dv
	G = dt
	H = 0
b:
	pi = *(*int32)(unsafe.Add(a, uint32(b)+20))
	pj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	pk = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn3747(m, bJ, pi, pj, pk)
	a = m.M
	pl = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn3634(m, pl)
	a = m.M
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a2
	pm = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn3634(m, pm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a2
	pn = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn3634(m, pn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a2
	O = F
	a3 = j
	a4 = n
	a5 = l
	a6 = o
	a7 = G
	a8 = k
	a9 = az
	P = H
	goto f
dg:
	no = m.Env.PyObject_GetAttr(m, l0, hQ)
	a = m.M
	L = no
	goto dh
k:
	jm = 0
	az = jm
	aX = jm
	aY = cA
	aZ = cB
	goto h
l:
	az = p
	aX = 0
	aY = cy
	aZ = cz
	goto h
a0:
	cy = 0
	cz = jl
	goto l
dk:
	ir = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ir
	nR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	nS = *(*int32)(unsafe.Add(a, uint32(b)+28))
	nT = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn3747(m, aw, nR, nS, nT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dk
	nU = m.G5
	if o == nU {
		goto G
	}
	is = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = is
	nV = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[127])))
	Y = Fn3643(m, nW)
	a = m.M
	if Y == is {
		jk = ir
		goto a1
	}
	nX = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[139])))
	nY = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	iu = *(*int32)(unsafe.Add(a, uint32(nY)+72))
	if iu == 0 {
		goto dx
	}
	nZ = m.T0[iu].(func(*base.Module, int32, int32) int32)(m, Y, it)
	a = m.M
	C = nZ
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	if C == 0 {
		jj = Y
		goto a2
	}
	iv = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < iv {
		goto a3
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = iw
	if iw != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
a3:
	n1 = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[127])))
	Z = Fn3643(m, n2)
	a = m.M
	if Z != 0 {
		goto dz
	}
	c = j
	d = n
	e = l
	f = o
	g = 137
	h = k
	i = 0
	goto a
dm:
	hX = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hX {
		bz = aQ
		co = aR
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = hX + 1
	bz = aQ
	co = aR
	goto E
dn:
	ny = m.Env.PyObject_GetAttr(m, X, hZ)
	a = m.M
	aS = ny
	goto do
dp:
	h1 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < h1 {
		goto a4
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = h2
	if h2 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a4:
	nz = Fn3682(m, bz, aS)
	a = m.M
	h3 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < h3 {
		goto a5
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = h4
	if h4 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
a5:
	Fn3676(m, aw, bz, by, co)
	a = m.M
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bA
	if nz == 0 {
		cA = bA
		cB = 128
		goto k
	}
	dl = m.G1
	Fn3649(m, dl+40385, 128, dl+1173)
	a = m.M
	Fn3745(m, aw, b+40, b+44, b+36)
	a = m.M
	h5 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[126])))
	nA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h6 = *(*int32)(unsafe.Add(a, uint32(nA)+72))
	if h6 == 0 {
		goto dA
	}
	nB = m.T0[h6].(func(*base.Module, int32, int32) int32)(m, l0, h5)
	a = m.M
	ax = nB
dB:
	h7 = 130
	if ax == 0 {
		cA = bA
		cB = h7
		goto k
	}
	h8 = 0
	nD = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[125])))
	h9 = Fn3754(m, ax, nE)
	a = m.M
	if h8 <= h9 {
		goto dC
	}
	az = 0
	aX = h8
	aY = ax
	aZ = h7
	goto h
dA:
	nC = m.Env.PyObject_GetAttr(m, l0, h5)
	a = m.M
	ax = nC
	goto dB
dC:
	ia = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ia {
		goto a6
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ib
	if ib != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
a6:
	dm = 0
	if h9 == dm {
		dp = dm
		goto H
	}
	nF = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[149])))
	p = Fn3755(m, k, nG)
	a = m.M
	if p != 0 {
		goto dD
	}
	cA = 0
	cB = 131
	goto k
dE:
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	cs = 133
	nP = m.G65
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	bE = Fn3652(m, nQ, b+4, -2147483648)
	a = m.M
	if bE == 0 {
		jl = cs
		goto a0
	}
	bF = 0
	Fn3681(m, bE, bF, bF)
	a = m.M
	ip = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ip {
		cy = bF
		cz = cs
		goto l
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = iq
	if iq != 0 {
		cy = bF
		cz = cs
		goto l
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	cy = bF
	cz = cs
	goto l
H:
	nL = m.Env.PyThreadState_Get(m)
	a = m.M
	nM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	nN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	nO = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn3676(m, nL, nM, nN, nO)
	a = m.M
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cr
	az = dp
	aX = cr
	aY = dm
	aZ = 134
	goto h
dD:
	ic = m.G5
	if p == ic {
		dp = ic
		goto H
	}
	id = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < id {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = id + 1
dF:
	nH = *(*int32)(unsafe.Add(a, uint32(p)+4))
	nI = m.G43
	if nH == nI {
		goto dG
	}
	cp = b + 4
	bD = 0
	ay = p
	cq = -2147483648
I:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = bD
	aT = Fn3652(m, ay, cp, cq)
	a = m.M
	Fn3634(m, bD)
	a = m.M
	ij = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ij {
		goto a7
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ik
	if ik != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
a7:
	il = 132
	if aT == 0 {
		jl = il
		goto a0
	}
	do = 0
	nJ = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[125])))
	im = Fn3756(m, aT, nK, do)
	a = m.M
	if do <= im {
		goto dH
	}
	az = p
	aX = do
	aY = aT
	aZ = il
	goto h
dG:
	bB = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ie = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ie {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = ie + 1
dI:
	ig = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ig {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = ig + 1
dJ:
	dn = 1
	ih = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ih {
		cp = b
		bD = bC
		ay = bB
		cq = dn
		goto I
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ii
	if ii != 0 {
		cp = b
		bD = bC
		ay = bB
		cq = dn
		goto I
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	cp = b
	bD = bC
	ay = bB
	cq = dn
	goto I
dH:
	in = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < in {
		goto a8
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = io
	if io != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
a8:
	if im != 0 {
		goto dE
	}
	dp = p
	goto H
a1:
	c = j
	d = n
	e = l
	f = o
	g = 137
	h = k
	i = jk
	goto a
a2:
	aC = o
	aD = 137
	aE = jj
	goto e
G:
	ou = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ji = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ji
	kp = ou
	cL = j
	cM = n
	bP = l
	bQ = o
	bR = k
	bS = ji
	goto bG
dx:
	n0 = m.Env.PyObject_GetAttr(m, Y, it)
	a = m.M
	C = n0
	goto dy
dz:
	n3 = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[140])))
	n4 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(n4)+72))
	if iy == 0 {
		goto dK
	}
	n5 = m.T0[iy].(func(*base.Module, int32, int32) int32)(m, Z, ix)
	a = m.M
	aU = n5
dL:
	if aU == 0 {
		jj = Z
		goto a2
	}
	iz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < iz {
		goto a9
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = iA
	if iA != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
a9:
	n7 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	n8 = m.G43
	if n7 == n8 {
		goto dM
	}
	iF = C
	iG = b + 4
	iH = -2147483647
	dq = 0
dN:
	*(*int32)(unsafe.Add(a, uint32(b))) = dq
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU
	aV = Fn3652(m, iF, iG, iH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aV
	Fn3634(m, dq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	iI = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < iI {
		goto ba
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = iJ
	if iJ != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
ba:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+40))
	iK = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < iK {
		goto bb
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = iL
	if iL != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
bb:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ds
	if aV == ds {
		jk = ds
		goto a1
	}
	iM = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < iM {
		goto bc
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = iN
	if iN != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bc:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bG
	if aV != o {
		goto G
	}
	iO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = iO
	cv = 139
	n9 = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[127])))
	aa = Fn3643(m, oa)
	a = m.M
	if aa == iO {
		c = j
		d = n
		e = l
		f = o
		g = cv
		h = k
		i = bG
		goto a
	}
	ob = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[127])))
	oc = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	iQ = *(*int32)(unsafe.Add(a, uint32(oc)+72))
	if iQ == 0 {
		goto dO
	}
	od = m.T0[iQ].(func(*base.Module, int32, int32) int32)(m, aa, iP)
	a = m.M
	D = od
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D
	if D == 0 {
		dG = j
		dH = n
		dI = l
		dJ = o
		dK = cv
		dL = k
		dM = bG
		dN = aa
		goto y
	}
	iR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < iR {
		goto bd
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = iS
	if iS != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bd:
	of = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[127])))
	ab = Fn3643(m, og)
	a = m.M
	if ab == 0 {
		c = j
		d = n
		e = l
		f = o
		g = cv
		h = k
		i = bG
		goto a
	}
	oh = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[140])))
	oi = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	iU = *(*int32)(unsafe.Add(a, uint32(oi)+72))
	if iU == 0 {
		goto dQ
	}
	oj = m.T0[iU].(func(*base.Module, int32, int32) int32)(m, ab, iT)
	a = m.M
	ac = oj
dR:
	if ac == 0 {
		dG = j
		dH = n
		dI = l
		dJ = o
		dK = cv
		dL = k
		dM = bG
		dN = ab
		goto y
	}
	iV = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < iV {
		goto be
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = iW
	if iW != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
be:
	iX = 139
	ol = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[127])))
	ad = Fn3643(m, om)
	a = m.M
	if ad == 0 {
		aC = o
		aD = iX
		aE = ac
		goto e
	}
	on = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[141])))
	oo = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	iZ = *(*int32)(unsafe.Add(a, uint32(oo)+72))
	if iZ == 0 {
		goto dS
	}
	op = m.T0[iZ].(func(*base.Module, int32, int32) int32)(m, ad, iY)
	a = m.M
	aW = op
dT:
	if aW == 0 {
		dz = j
		dA = n
		dB = l
		dC = o
		dD = iX
		dE = k
		bO = ac
		dF = ad
		goto z
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < i0 {
		goto bf
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = i1
	if i1 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bf:
	or = *(*int32)(unsafe.Add(a, uint32(D)+4))
	os = m.G43
	if or == os {
		goto dU
	}
	bH = D
	i6 = 0
	i7 = b + 4
	i8 = -2147483646
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(b))) = i6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac
	bI = Fn3652(m, bH, i7, i8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bI
	ot = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn3634(m, ot)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	i9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < i9 {
		goto bg
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ja
	if ja != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bg:
	jb = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < jb {
		goto bh
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = jc
	if jc != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bh:
	jd = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < jd {
		goto bi
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = je
	if je != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bi:
	jf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jf
	if bI != 0 {
		goto dW
	}
	c = j
	d = n
	e = l
	f = o
	g = 139
	h = k
	i = jf
	goto a
dK:
	n6 = m.Env.PyObject_GetAttr(m, Z, ix)
	a = m.M
	aU = n6
	goto dL
dM:
	ct = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(C)+8))
	iB = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < iB {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = iB + 1
dX:
	iC = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < iC {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = iC + 1
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cu
	iD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < iD {
		goto bj
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = iE
	if iE != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bj:
	iF = cu
	iG = b
	iH = 2
	dq = ct
	goto dN
dO:
	oe = m.Env.PyObject_GetAttr(m, aa, iP)
	a = m.M
	D = oe
	goto dP
dQ:
	ok = m.Env.PyObject_GetAttr(m, ab, iT)
	a = m.M
	ac = ok
	goto dR
dS:
	oq = m.Env.PyObject_GetAttr(m, ad, iY)
	a = m.M
	aW = oq
	goto dT
dU:
	cw = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(D)+8))
	i2 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < i2 {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = i2 + 1
dZ:
	i3 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < i3 {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = i3 + 1
d0:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cx
	i4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < i4 {
		goto bk
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = i5
	if i5 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bk:
	bH = cx
	i6 = cw
	i7 = b
	i8 = 3
	goto dV
dW:
	jg = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < jg {
		goto bl
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = jh
	if jh != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	goto G
F:
	pc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	pd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	pe = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn3747(m, bJ, pc, pd, pe)
	a = m.M
	pf = *(*int32)(unsafe.Add(a, uint32(b)+32))
	pg = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ph = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn3676(m, bJ, pf, pg, ph)
	a = m.M
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj
	O = aj
	a3 = j
	a4 = n
	a5 = l
	a6 = o
	a7 = aZ
	a8 = k
	a9 = az
	P = aj
	goto f
dw:
	jH = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < jH {
		goto bm
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = jI
	if jI != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
bm:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aA
	if bL != o {
		goto F
	}
	aB = 139
	oS = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[127])))
	ag = Fn3643(m, oT)
	a = m.M
	if ag != 0 {
		goto d1
	}
	F = 0
	G = aB
	H = aA
	goto b
dq:
	oH = m.Env.PyObject_GetAttr(m, ae, jo)
	a = m.M
	t = oH
	goto dr
ds:
	oN = m.Env.PyObject_GetAttr(m, af, js)
	a = m.M
	a0 = oN
	goto dt
du:
	cC = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cC
	du = *(*int32)(unsafe.Add(a, uint32(t)+8))
	jw = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < jw {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = jw + 1
d2:
	jx = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < jx {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = jx + 1
d3:
	jy = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < jy {
		goto bn
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = jz
	if jz != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bn:
	jA = cC
	jB = b
	bK = du
	jC = 2
	goto dv
d1:
	oU = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[127])))
	oV = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	jK = *(*int32)(unsafe.Add(a, uint32(oV)+72))
	if jK == 0 {
		goto d4
	}
	oW = m.T0[jK].(func(*base.Module, int32, int32) int32)(m, ag, jJ)
	a = m.M
	E = oW
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E
	if E == 0 {
		F = ag
		G = aB
		H = aA
		goto b
	}
	jL = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < jL {
		goto bo
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = jM
	if jM != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bo:
	oY = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[127])))
	ah = Fn3643(m, oZ)
	a = m.M
	if ah != 0 {
		goto d6
	}
	F = 0
	G = aB
	H = aA
	goto b
d4:
	oX = m.Env.PyObject_GetAttr(m, ag, jJ)
	a = m.M
	E = oX
	goto d5
d6:
	o0 = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[140])))
	o1 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	jO = *(*int32)(unsafe.Add(a, uint32(o1)+72))
	if jO == 0 {
		goto d7
	}
	o2 = m.T0[jO].(func(*base.Module, int32, int32) int32)(m, ah, jN)
	a = m.M
	cD = o2
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cD
	if cD == 0 {
		F = ah
		G = aB
		H = aA
		goto b
	}
	jP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jP {
		goto bp
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jQ
	if jQ != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bp:
	o4 = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[127])))
	ai = Fn3643(m, o5)
	a = m.M
	if ai != 0 {
		goto d9
	}
	F = 0
	G = aB
	H = aA
	goto b
d7:
	o3 = m.Env.PyObject_GetAttr(m, ah, jN)
	a = m.M
	cD = o3
	goto d8
d9:
	o6 = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[141])))
	o7 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	jS = *(*int32)(unsafe.Add(a, uint32(o7)+72))
	if jS == 0 {
		goto ea
	}
	o8 = m.T0[jS].(func(*base.Module, int32, int32) int32)(m, ai, jR)
	a = m.M
	a1 = o8
eb:
	if a1 == 0 {
		F = ai
		G = aB
		H = aA
		goto b
	}
	jT = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < jT {
		goto bq
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = jU
	if jU != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bq:
	pa = *(*int32)(unsafe.Add(a, uint32(E)+4))
	pb = m.G43
	if pa == pb {
		goto ec
	}
	dx = 0
	bM = E
	jZ = b + 4
	j0 = -2147483646
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cD
	*(*int32)(unsafe.Add(a, uint32(b))) = dx
	bN = Fn3652(m, bM, jZ, j0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bN
	Fn3634(m, dx)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(b)+40))
	j1 = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < j1 {
		goto br
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = j2
	if j2 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
br:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	j3 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < j3 {
		goto bs
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = j4
	if j4 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bs:
	j5 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < j5 {
		goto bt
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = j6
	if j6 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
bt:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cF
	if bN == cF {
		F = cF
		G = aB
		H = cF
		goto b
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < j7 {
		goto bu
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = j8
	if j8 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	goto F
ea:
	o9 = m.Env.PyObject_GetAttr(m, ai, jR)
	a = m.M
	a1 = o9
	goto eb
ec:
	cE = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(E)+12))
	jV = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < jV {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = jV + 1
ee:
	jW = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < jW {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = jW + 1
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cE
	jX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < jX {
		goto bv
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = jY
	if jY != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bv:
	dx = dw
	bM = cE
	jZ = b
	j0 = 3
	goto ed
}
func Fn5433(m *base.Module) int32 {
	a := m.M
	var bB, b, at, c, e, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, au, h, bT, bU, bV, bW, bX, bY, bZ, b0 int32
	var b1, b2, b3, b4, av, f, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce int32
	var cf, cg, ch, ci, cj, ck, aw, i, cl, cm, cn, co, cp, cq, cr, cs int32
	var ct, cu, cv, cw, cx, ax, L, cy, cz, cA, cB, cC, cD, ay, N, cE int32
	var cF, cG, cH, cI, cJ, az, Z, cK, cL, cM, cN, cO, aA, O, cP, cQ int32
	var cR, cS, cT, cU, aB, P, cV, cW, cX, cY, cZ, c0, aC, D, c1, c2 int32
	var c3, c4, c5, c6, c7, aD, n, c8, c9, da, db, dc, dd, de, df, dg int32
	var dh, di, aE, E, dj, dk, dl, dm, dn, do, dp, aF, x, dq, dr, ds int32
	var dt, du, dv, dw, dx, aG, Q, dy, dz, dA, dB, dC, dD, aH, t, dE int32
	var dF, dG, dH, dI, dJ, dK, dL, dM, aI, u, dN, dO, dP, dQ, dR, dS int32
	var dT, dU, dV, aJ, y, dW, dX, dY, dZ, d0, d1, d2, d3, aK, d, d4 int32
	var d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek int32
	var el, aL, F, em, en, eo, ep, eq, er, es, aM, z, et, eu, ev, aN int32
	var ew, ex, ey, ez, aO, v, eA, eB, eC, eD, eE, eF, eG, eH, eI, aP int32
	var o, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, aQ, G, eU, eV int32
	var eW, eX, eY, eZ, e0, aR, aa, e1, e2, e3, e4, e5, aS, A, e6, e7 int32
	var e8, e9, fa, fb, fc, fd, aT, H, fe, ff, fg, fh, fi, fj, fk, aU int32
	var ab, fl, fm, fn, fo, fp, aV, ac, fq, fr, fs, ft, fu, aW, R, fv int32
	var fw, fx, fy, fz, fA, aX, ad, fB, fC, fD, fE, fF, aY, ae, fG, fH int32
	var fI, fJ, fK, aZ, af, fL, fM, fN, fO, fP, a0, S, fQ, fR, fS, fT int32
	var fU, fV, a1, I, fW, fX, fY, fZ, f0, f1, f2, a2, T, f3, f4, f5 int32
	var f6, f7, f8, a3, U, f9, ga, gb, gc, gd, ge, a4, g, gf, gg, gh int32
	var gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, a5, w, gw int32
	var gx, gy, gz, gA, gB, gC, gD, gE, a6, ag, gF, gG, gH, gI, gJ, a7 int32
	var ah, gK, gL, gM, gN, gO, a8, B, gP, gQ, gR, gS, gT, gU, gV, gW int32
	var a9, J, gX, gY, gZ, g0, g1, g2, g3, ba, ai, g4, g5, g6, g7, g8 int32
	var bb, aj, g9, ha, hb, hc, hd, bc, V, he, hf, hg, hh, hi, hj, bd int32
	var ak, hk, hl, hm, hn, ho, be, al, hp, hq, hr, hs, ht, bf, am, hu int32
	var hv, hw, hx, hy, bg, W, hz, hA, hB, hC, hD, hE, bh, an, hF, hG int32
	var hH, hI, hJ, bi, K, hK, hL, hM, hN, hO, hP, hQ, bj, X, hR, hS int32
	var hT, hU, hV, hW, bk, Y, hX, hY, hZ, h0, h1, h2, bl, j, h3, h4 int32
	var h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, bm, q, ih, ii, ij int32
	var ik, il, im, in, io, ip, iq, bn, l, ir, is, it, iu, iv, iw, ix int32
	var iy, iz, iA, iB, bo, ao, iC, iD, iE, iF, iG, bp, C, iH, iI, iJ int32
	var iK, iL, iM, iN, iO, bq, r, iP, iQ, iR, iS, iT, iU, iV, iW, iX int32
	var iY, br, k, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb int32
	var bs, p, jc, jd, je, jf, jg, jh, ji, jj, jk, jl, jm, bt, s, jn int32
	var jo, jp, jq, jr, js, jt, ju, jv, jw, bu, ap, jx, jy, jz, jA, jB int32
	var bv, bw, bx, ar, by, as, bz, bA, aq int32
	var jC, jD, jE int64
	bB = m.G0
	b = bB - 320
	m.G0 = b
	at = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		aq = at
		goto b
	}
	e = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[164])))
	bR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[165])))
	bS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[166])))
	au = Fn5457(m, b+252, b+256, bQ, bR, bS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[167]))) = au
	if au == 0 {
		goto a
	}
	h = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bY
	jC = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = jC
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[164])))
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[176])))
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[177])))
	av = Fn5457(m, b+248, b+256, b2, b3, b4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[178]))) = av
	if av == 0 {
		goto a
	}
	f = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ca
	jD = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = jD
	cb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[164])))
	cj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[187])))
	ck = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[188])))
	aw = Fn5457(m, b+244, b+256, ci, cj, ck, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[189]))) = aw
	if aw == 0 {
		goto a
	}
	i = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[164])))
	cw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[198])))
	cx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[199])))
	ax = Fn5457(m, b+240, b+256, cv, cw, cx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[200]))) = ax
	if ax == 0 {
		goto a
	}
	L = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[164])))
	cC = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[203])))
	cD = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[204])))
	ay = Fn5457(m, b+236, b+256, cB, cC, cD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[205]))) = ay
	if ay == 0 {
		goto a
	}
	N = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[164])))
	cI = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[209])))
	cJ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[210])))
	az = Fn5457(m, b+232, b+256, cH, cI, cJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[211]))) = az
	if az == 0 {
		goto a
	}
	Z = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[164])))
	cN = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[214])))
	cO = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[215])))
	aA = Fn5457(m, b+228, b+256, cM, cN, cO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[216]))) = aA
	if aA == 0 {
		goto a
	}
	O = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[164])))
	cT = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[219])))
	cU = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[220])))
	aB = Fn5457(m, b+224, b+256, cS, cT, cU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[221]))) = aB
	if aB == 0 {
		goto a
	}
	P = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[164])))
	cZ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[224])))
	c0 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[225])))
	aC = Fn5457(m, b+220, b+256, cY, cZ, c0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[226]))) = aC
	if aC == 0 {
		goto a
	}
	D = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[164])))
	c6 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[229])))
	c7 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[230])))
	aD = Fn5457(m, b+216, b+256, c5, c6, c7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[231]))) = aD
	if aD == 0 {
		goto a
	}
	n = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = da
	db = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = de
	df = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[164])))
	dg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[235])))
	dh = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[236])))
	di = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = di
	aE = Fn5457(m, b+212, b+256, df, dg, dh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[238]))) = aE
	if aE == 0 {
		goto a
	}
	E = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[164])))
	do = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[240])))
	dp = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[241])))
	aF = Fn5457(m, b+208, b+256, dn, do, dp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[242]))) = aF
	if aF == 0 {
		goto a
	}
	x = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[164])))
	dw = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[245])))
	dx = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[246])))
	aG = Fn5457(m, b+204, b+256, dv, dw, dx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[247]))) = aG
	if aG == 0 {
		goto a
	}
	Q = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[164])))
	dC = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[249])))
	dD = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[250])))
	aH = Fn5457(m, b+200, b+256, dB, dC, dD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[251]))) = aH
	if aH == 0 {
		goto a
	}
	t = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[164])))
	dL = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[254])))
	dM = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[255])))
	aI = Fn5457(m, b+196, b+256, dK, dL, dM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[256]))) = aI
	if aI == 0 {
		goto a
	}
	u = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[164])))
	dU = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[258])))
	dV = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[259])))
	aJ = Fn5457(m, b+192, b+256, dT, dU, dV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[260]))) = aJ
	if aJ == 0 {
		goto a
	}
	y = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[164])))
	d2 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[264])))
	d3 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[265])))
	aK = Fn5457(m, b+188, b+256, d1, d2, d3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[266]))) = aK
	if aK == 0 {
		goto a
	}
	d = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[164])))
	ek = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[272])))
	el = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[273])))
	aL = Fn5457(m, b+184, b+256, ej, ek, el, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[274]))) = aL
	if aL == 0 {
		goto a
	}
	F = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = em
	en = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[164])))
	er = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[276])))
	es = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[277])))
	aM = Fn5457(m, b+180, b+256, eq, er, es, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[278]))) = aM
	if aM == 0 {
		goto a
	}
	z = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ev
	aN = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = aN
	ew = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[164])))
	ey = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[280])))
	ez = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[281])))
	aO = Fn5457(m, b+176, b+256, ex, ey, ez, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[282]))) = aO
	if aO == 0 {
		goto a
	}
	v = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[164])))
	eH = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[285])))
	eI = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[286])))
	aP = Fn5457(m, b+172, b+256, eG, eH, eI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[287]))) = aP
	if aP == 0 {
		goto a
	}
	o = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[164])))
	eR = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[219])))
	eS = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[290])))
	eT = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eT
	aQ = Fn5457(m, b+168, b+256, eQ, eR, eS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[292]))) = aQ
	if aQ == 0 {
		goto a
	}
	G = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[164])))
	eZ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[294])))
	e0 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[295])))
	aR = Fn5457(m, b+164, b+256, eY, eZ, e0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[296]))) = aR
	if aR == 0 {
		goto a
	}
	aa = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[164])))
	e4 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[298])))
	e5 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[299])))
	aS = Fn5457(m, b+160, b+256, e3, e4, e5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[300]))) = aS
	if aS == 0 {
		goto a
	}
	A = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[164])))
	fc = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[304])))
	fd = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[305])))
	aT = Fn5457(m, b+156, b+256, fb, fc, fd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[306]))) = aT
	if aT == 0 {
		goto a
	}
	H = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[164])))
	fj = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[308])))
	fk = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[309])))
	aU = Fn5457(m, b+152, b+256, fi, fj, fk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[310]))) = aU
	if aU == 0 {
		goto a
	}
	ab = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[164])))
	fo = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[312])))
	fp = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[313])))
	aV = Fn5457(m, b+148, b+256, fn, fo, fp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[314]))) = aV
	if aV == 0 {
		goto a
	}
	ac = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[164])))
	ft = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[316])))
	fu = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[317])))
	aW = Fn5457(m, b+144, b+256, fs, ft, fu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[318]))) = aW
	if aW == 0 {
		goto a
	}
	R = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[164])))
	fz = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[320])))
	fA = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[321])))
	aX = Fn5457(m, b+140, b+256, fy, fz, fA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[322]))) = aX
	if aX == 0 {
		goto a
	}
	ad = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[164])))
	fE = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[324])))
	fF = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[325])))
	aY = Fn5457(m, b+136, b+256, fD, fE, fF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[326]))) = aY
	if aY == 0 {
		goto a
	}
	ae = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[164])))
	fJ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[328])))
	fK = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[325])))
	aZ = Fn5457(m, b+132, b+256, fI, fJ, fK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[329]))) = aZ
	if aZ == 0 {
		goto a
	}
	af = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[164])))
	fO = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[224])))
	fP = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[331])))
	a0 = Fn5457(m, b+128, b+256, fN, fO, fP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[332]))) = a0
	if a0 == 0 {
		goto a
	}
	S = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[164])))
	fU = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[335])))
	fV = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[336])))
	a1 = Fn5457(m, b+124, b+256, fT, fU, fV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[337]))) = a1
	if a1 == 0 {
		goto a
	}
	I = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[164])))
	f1 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[340])))
	f2 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[341])))
	a2 = Fn5457(m, b+120, b+256, f0, f1, f2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[342]))) = a2
	if a2 == 0 {
		goto a
	}
	T = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[164])))
	f7 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[344])))
	f8 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[345])))
	a3 = Fn5457(m, b+116, b+256, f6, f7, f8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[346]))) = a3
	if a3 == 0 {
		goto a
	}
	U = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[164])))
	gd = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[348])))
	ge = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[349])))
	a4 = Fn5457(m, b+112, b+256, gc, gd, ge, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[350]))) = a4
	if a4 == 0 {
		goto a
	}
	g = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[164])))
	gu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[219])))
	gv = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[357])))
	a5 = Fn5457(m, b+108, b+256, gt, gu, gv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[358]))) = a5
	if a5 == 0 {
		goto a
	}
	w = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[164])))
	gD = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[304])))
	gE = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[360])))
	a6 = Fn5457(m, b+104, b+256, gC, gD, gE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[361]))) = a6
	if a6 == 0 {
		goto a
	}
	ag = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[164])))
	gI = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[363])))
	gJ = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[364])))
	a7 = Fn5457(m, b+100, b+256, gH, gI, gJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[365]))) = a7
	if a7 == 0 {
		goto a
	}
	ah = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[164])))
	gN = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[308])))
	gO = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[367])))
	a8 = Fn5457(m, b+96, b+256, gM, gN, gO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[368]))) = a8
	if a8 == 0 {
		goto a
	}
	B = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[164])))
	gV = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[371])))
	gW = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[372])))
	a9 = Fn5457(m, b+92, b+256, gU, gV, gW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[373]))) = a9
	if a9 == 0 {
		goto a
	}
	J = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[164])))
	g2 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[375])))
	g3 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[376])))
	ba = Fn5457(m, b+88, b+256, g1, g2, g3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[377]))) = ba
	if ba == 0 {
		goto a
	}
	ai = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[164])))
	g7 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[379])))
	g8 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[380])))
	bb = Fn5457(m, b+84, b+256, g6, g7, g8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[381]))) = bb
	if bb == 0 {
		goto a
	}
	aj = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[164])))
	hc = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[383])))
	hd = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[384])))
	bc = Fn5457(m, b+80, b+256, hb, hc, hd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[385]))) = bc
	if bc == 0 {
		goto a
	}
	V = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[164])))
	hi = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[320])))
	hj = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[321])))
	bd = Fn5457(m, b+76, b+256, hh, hi, hj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[387]))) = bd
	if bd == 0 {
		goto a
	}
	ak = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[164])))
	hn = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[324])))
	ho = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[325])))
	be = Fn5457(m, b+72, b+256, hm, hn, ho, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[389]))) = be
	if be == 0 {
		goto a
	}
	al = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[164])))
	hs = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[328])))
	ht = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[325])))
	bf = Fn5457(m, b+68, b+256, hr, hs, ht, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[391]))) = bf
	if bf == 0 {
		goto a
	}
	am = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[164])))
	hx = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[224])))
	hy = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[393])))
	bg = Fn5457(m, b+64, b+256, hw, hx, hy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[394]))) = bg
	if bg == 0 {
		goto a
	}
	W = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[164])))
	hD = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[335])))
	hE = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[336])))
	bh = Fn5457(m, b+60, b+256, hC, hD, hE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[396]))) = bh
	if bh == 0 {
		goto a
	}
	an = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[164])))
	hI = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[398])))
	hJ = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[399])))
	bi = Fn5457(m, b+56, b+256, hH, hI, hJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[400]))) = bi
	if bi == 0 {
		goto a
	}
	K = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[164])))
	hP = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[340])))
	hQ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[402])))
	bj = Fn5457(m, b+52, b+256, hO, hP, hQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[403]))) = bj
	if bj == 0 {
		goto a
	}
	X = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[164])))
	hV = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[344])))
	hW = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[405])))
	bk = Fn5457(m, b+48, b+256, hU, hV, hW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[406]))) = bk
	if bk == 0 {
		goto a
	}
	Y = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[164])))
	h1 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[348])))
	h2 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[349])))
	bl = Fn5457(m, b+44, b+256, h0, h1, h2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[408]))) = bl
	if bl == 0 {
		goto a
	}
	j = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = h5
	h6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[164])))
	ie = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[411])))
	ig = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[412])))
	bm = Fn5457(m, b+40, b+256, id, ie, ig, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[413]))) = bm
	if bm == 0 {
		goto a
	}
	q = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = il
	im = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = im
	in = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = in
	io = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[164])))
	ip = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[416])))
	iq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[417])))
	bn = Fn5457(m, b+36, b+256, io, ip, iq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[418]))) = bn
	if bn == 0 {
		goto a
	}
	l = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ir
	jE = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = jE
	is = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = is
	it = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = it
	iu = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = iv
	iw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ix
	iy = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[420])))
	iz = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[421])))
	iA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[164])))
	iB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[422])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iB
	bo = Fn5457(m, b+32, b+256, iA, iz, iy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[423]))) = bo
	if bo == 0 {
		goto a
	}
	ao = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = iC
	iD = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[424])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = iD
	iE = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[164])))
	iF = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[219])))
	iG = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[425])))
	bp = Fn5457(m, b+28, b+256, iE, iF, iG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[426]))) = bp
	if bp == 0 {
		goto a
	}
	C = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = iH
	iI = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = iI
	iJ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[427])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = iJ
	iK = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[429])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[164])))
	iN = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[335])))
	iO = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[430])))
	bq = Fn5457(m, b+24, b+256, iM, iN, iO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[431]))) = bq
	if bq == 0 {
		goto a
	}
	r = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = iP
	iQ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = iR
	iS = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iV
	iW = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[164])))
	iX = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[416])))
	iY = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[433])))
	br = Fn5457(m, b+20, b+256, iW, iX, iY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[434]))) = br
	if br == 0 {
		goto a
	}
	k = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = iZ
	i0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = i3
	i4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[436])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = i4
	i5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = i5
	i6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i8
	i9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[164])))
	ja = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[438])))
	jb = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[439])))
	bs = Fn5457(m, b+16, b+256, i9, ja, jb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[440]))) = bs
	if bs == 0 {
		goto a
	}
	p = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = jd
	je = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = je
	jf = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = jf
	jg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = jg
	jh = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[164])))
	jk = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[441])))
	jl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[442])))
	jm = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = jm
	bt = Fn5457(m, b+12, b+256, jj, jk, jl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[444]))) = bt
	if bt == 0 {
		goto a
	}
	s = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = jn
	jo = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = jo
	jp = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = jp
	jq = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = jq
	jr = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = jr
	js = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = js
	jt = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[445])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jt
	ju = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[164])))
	jv = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[446])))
	jw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[447])))
	bu = Fn5457(m, b+8, b+256, ju, jv, jw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[448]))) = bu
	if bu == 0 {
		goto a
	}
	ap = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[449])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[164])))
	jA = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[450])))
	jB = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[451])))
	bv = Fn5457(m, b+4, b+256, jz, jA, jB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[452]))) = bv
	if bv == 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		aq = 0
		goto b
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bx
	ar = 0
	if bx == ar {
		bA = ar
		goto c
	}
	aq = ar
b:
	m.G0 = b + 320
	return aq
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aq = bA
	goto b
a:
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		aq = at
		goto b
	}
	as = -1
	bz = by + as
	*(*int32)(unsafe.Add(a, uint32(c))) = bz
	if bz != 0 {
		aq = as
		goto b
	}
	bA = as
	goto c
}
func Fn5819(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn5820(m)
	return a
}
func Fn6397(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bB, kI, b, dq, k, cm, dr, ds, dt, du, kJ, cn, kK, aY, dv, dw int32
	var kL, kM, kN, dx, co, Q, kO, kP, bC, cp, dy, dz, dA, dB, aZ, aB int32
	var dC, dD, K, dE, dF, dG, dH, R, L, kQ, dI, dJ, ae, kR, dK, dL int32
	var kS, kT, dM, n, kU, dN, dO, af, dP, dQ, dR, bD, kV, ag, dS, kW int32
	var bE, cq, dT, dU, dV, dW, a0, aC, dX, dY, dZ, a1, d0, d1, d2, d3 int32
	var d4, d5, d6, d7, d8, aD, a2, kX, cr, ah, kY, d9, cs, ea, ct, eb int32
	var kZ, S, q, r, ec, c, ed, k0, k1, ee, ef, eg, bF, eh, ei, ej int32
	var cu, k2, ek, cv, ai, bG, z, T, k3, k4, el, k5, cw, em, cx, en int32
	var cy, eo, cz, ep, eq, er, k6, k7, k8, cA, es, et, eu, ev, ew, d int32
	var ex, k9, cB, la, a3, ey, ez, lb, lc, ld, cC, bH, eA, a4, eB, eC int32
	var eD, eE, eF, le, eG, eH, lf, cD, lg, a5, eI, eJ, lh, li, lj, eK int32
	var cE, eL, lk, cF, ll, a6, eM, eN, lm, ln, lo, cG, a7, eO, eP, eQ int32
	var eR, eS, lp, eT, bI, eU, lq, eV, eW, a8, lr, ls, eX, eY, eZ, e0 int32
	var aj, e1, lt, a9, lu, lv, lw, lx, ly, N, e2, e3, lz, lA, cH, lB int32
	var lC, lD, ba, bJ, e4, e5, e6, lE, lF, e7, I, e8, e9, fa, lG, lH int32
	var lI, lJ, fb, fc, fd, fe, ff, fg, fh, fi, lK, cI, lL, bb, fj, fk int32
	var lM, lN, lO, fl, cJ, fm, fn, fo, lP, cK, lQ, bc, fp, fq, lR, lS int32
	var lT, cL, fr, fs, lU, cM, lV, bd, ft, fu, lW, lX, lY, fv, cN, U int32
	var lZ, l3, bK, bL, fw, fx, fy, fz, be, aE, fA, fB, e, fC, fD, fE int32
	var fF, fG, cO, fH, fI, fJ, fK, fL, fM, fN, l4, fO, l5, fP, l6, l7 int32
	var l8, fQ, l9, ma, mb, mc, aF, fR, fS, cP, fT, fU, md, fV, me, fW int32
	var mf, mg, A, fX, fY, mh, mi, bf, fZ, cQ, f0, f1, f2, cR, f3, f4 int32
	var f5, mj, mk, f6, f7, f8, cS, ml, f9, bM, cT, o, B, V, mm, mn int32
	var ga, mo, cU, gb, cV, gc, gd, cW, bN, cX, ge, mp, mq, mr, gf, gg int32
	var ms, gh, mt, gi, mu, mv, C, mw, bO, mx, bP, my, mz, mA, mB, mC int32
	var mD, mE, mF, mG, mH, cY, ak, gj, gk, gl, mI, mJ, mK, bQ, gm, gn int32
	var gp, bR, gq, cZ, mL, mM, mN, gr, gs, mO, mP, mQ, D, gt, gu, gv int32
	var gw, c0, gx, mR, c1, mS, bg, gy, gz, mT, mU, mV, c2, W, aG, gA int32
	var mW, mX, bS, bT, gB, gC, gD, gE, bh, gF, aH, gG, c3, gH, gI, gJ int32
	var gK, gL, gM, gN, gO, l, al, gP, gQ, gR, mY, gS, mZ, gT, m0, m1 int32
	var J, E, m2, gU, gV, am, m3, gW, gX, m4, m5, gY, s, m6, gZ, g0 int32
	var an, g1, g2, g3, bU, m7, ao, g4, m8, bV, c4, g5, g6, g7, g8, bi int32
	var aI, g9, ha, hb, bj, hc, hd, he, hf, hg, hh, hi, hj, hk, bW, m9 int32
	var c5, ap, na, hl, c6, hm, c7, hn, nb, aq, x, y, nc, ho, nd, hp int32
	var ne, nf, F, hq, ng, nh, bk, hr, c8, hs, ht, hu, hv, hw, hx, hy int32
	var hz, hA, hB, hC, hD, hE, ni, hF, nj, hG, nk, bX, hH, hI, bY, hJ int32
	var hK, hL, aJ, aK, aL, aM, nl, hM, nm, nn, no, hN, np, nq, nr, ns int32
	var G, hO, hP, hQ, hR, nt, nu, nv, nw, nx, c9, hS, hT, ny, da, hU int32
	var bZ, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, b0, h8 int32
	var h9, ia, ib, ic, id, ie, ig, ih, nz, nA, ii, nB, nC, nD, nE, aN int32
	var ij, ik, il, im, in, nF, nG, io, ip, X, nH, nI, b1, b2, iq, ir int32
	var is, it, bl, aO, iu, iv, db, iw, ix, iy, iz, iA, Y, nJ, nK, b3 int32
	var b4, iB, iC, iD, iE, bm, aP, iF, iG, dc, iH, iI, iJ, iK, iL, iM int32
	var dd, aQ, Z, nL, nM, b5, b6, iN, iO, iP, iQ, bn, aR, iR, iS, de int32
	var iT, iU, iV, iW, iX, iY, df, dg, iZ, i0, b7, i1, i2, i3, i4, i5 int32
	var i6, nN, i7, nO, i8, nP, nQ, nR, i9, nS, nT, nU, nV, aS, ja, jb int32
	var jc, jd, je, dh, aa, di, jf, jg, nW, jh, nX, ji, nY, nZ, t, ar int32
	var aT, jj, n0, dj, n1, bo, jk, jl, n2, n3, n4, jm, as, jn, jo, jp int32
	var jq, n5, dk, n6, bp, jr, js, n7, n8, n9, jt, at, ju, jv, jw, jx int32
	var jy, jz, jA, oa, jB, au, av, aw, b8, b9, ca, dl, jC, jD, u, v int32
	var w, p, cb, jE, jF, jG, jH, jI, O, P, ab, cc, jJ, jK, cd, jL int32
	var jM, jN, aU, aV, aW, aX, ob, jO, oc, od, oe, jP, of, og, oh, oi int32
	var H, jQ, jR, jS, jT, oj, ok, ol, om, on, dm, jU, jV, oo, dn, jW int32
	var ce, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, ka, kb int32
	var kc, cf, kd, ke, kf, kg, kh, ki, kj, kk, op, oq, or, kl, os, ot int32
	var km, kn, ac, ad, do, f, g, h, i, j, cg, ko, kp, bq, br, bs int32
	var ch, bt, bu, ci, kq, kr, cj, ks, kt, ck, ku, kv, kw, dp, bv, bw int32
	var bx, by, bz, bA, kx, ky, ax, ay, az, aA, cl, kz, kA, kB, kC, kD int32
	var kE, kF, kG int32
	var kH int64
	_, _, _ = lr, lF, or
	bB = 0
	kI = m.G0
	b = kI - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bB
	dq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dq {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dq + 1
b2:
	k = m.Env.PySet_New(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	if k != 0 {
		goto b3
	}
	cm = 0
	bq = l0
	br = bB
	bs = cm
	ch = 283
	bt = cm
	bu = cm
l:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ci == 0 {
		goto m
	}
	kq = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < kq {
		goto m
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = kr
	if kr != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
m:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cj == 0 {
		goto n
	}
	ks = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ks {
		goto n
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = kt
	if kt != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
n:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ck == 0 {
		goto o
	}
	ku = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ku {
		goto o
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = kv
	if kv != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
o:
	kw = m.G1
	Fn6214(m, kw+13532, ch, kw+2050)
	a = m.M
	dp = 0
	if br == dp {
		ax = bq
		ay = bs
		az = bt
		aA = bu
		cl = dp
		goto p
	}
	bv = bq
	bw = br
	bx = bs
	by = bt
	bz = bu
	bA = dp
ay:
	kx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < kx {
		ax = bv
		ay = bx
		az = by
		aA = bz
		cl = bA
		goto p
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = ky
	if ky != 0 {
		ax = bv
		ay = bx
		az = by
		aA = bz
		cl = bA
		goto p
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	ax = bv
	ay = bx
	az = by
	aA = bz
	cl = bA
p:
	if az == 0 {
		goto q
	}
	kz = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < kz {
		goto q
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = kA
	if kA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
q:
	if aA == 0 {
		goto r
	}
	kB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < kB {
		goto r
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = kC
	if kC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
r:
	if ay == 0 {
		goto s
	}
	kD = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < kD {
		goto s
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = kE
	if kE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
s:
	if ax == 0 {
		goto t
	}
	kF = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < kF {
		goto t
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = kG
	if kG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
t:
	m.G0 = b + 48
	return cl
b3:
	dr = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dr {
		goto az
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ds
	if ds != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
az:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dt
	du = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[453])))
	cn = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[454])))
	kK = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, kJ, cn, kK)
	a = m.M
	if aY == dt {
		goto b4
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < dv {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = dv + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aY
	Q = aY
b6:
	kO = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	kP = m.G43
	if kO == kP {
		goto b7
	}
	aZ = Q
	aB = 0
	dC = b + 40
	dD = -2147483647
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB
	K = Fn6204(m, aZ, dC, dD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	if aB == 0 {
		goto u
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dE {
		goto u
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dF
	if dF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
u:
	dG = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dG {
		goto aA
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dH
	if dH != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aA:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = R
	L = 284
	if K == R {
		ac = R
		ad = L
		goto c
	}
	kQ = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[455])))
	ae = m.Env.X_PyType_Lookup(m, dI, dJ)
	a = m.M
	if ae == 0 {
		goto b9
	}
	kR = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(kR)+136))
	if dK != 0 {
		goto ca
	}
	dL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dL {
		n = ae
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dL + 1
	n = ae
aB:
	kU = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[456])))
	af = m.Env.X_PyType_Lookup(m, dN, dO)
	a = m.M
	if af == 0 {
		goto cb
	}
	dP = *(*int32)(unsafe.Add(a, uint32(af)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+136))
	if dQ != 0 {
		goto cc
	}
	dR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dR {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dR + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = af
	ag = af
	dS = dP
ce:
	kW = m.G43
	if dS == kW {
		goto cf
	}
	a0 = ag
	aC = 0
	dX = b + 40
	dY = -2147483648
cg:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dZ
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC
	a1 = Fn6204(m, a0, dX, dY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a1
	if aC == dZ {
		goto v
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < d0 {
		goto v
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = d1
	if d1 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
v:
	d2 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < d2 {
		goto aC
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = d3
	if d3 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aC:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d4
	if a1 == d4 {
		goto w
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < d5 {
		goto aD
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = d6
	if d6 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	d7 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d7 {
		goto aE
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = d8
	if d8 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aE:
	aD = b + 40
	a2 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kX = *(*int32)(unsafe.Add(a, uint32(a2)+92))
	cr = kX
ch:
	ah = *(*int32)(unsafe.Add(a, uint32(cr)))
	if ah == 0 {
		goto ci
	}
	kY = m.G5
	if ah != kY {
		goto cj
	}
ci:
	d9 = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	if d9 != 0 {
		cr = d9
		goto ch
	}
	cs = 0
	S = cs
	q = cs
	r = cs
ck:
	ec = 0
	c = m.Env.PySet_New(m, ec)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	if c != 0 {
		goto cl
	}
	O = 0
	P = ec
	ab = 285
d:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cc == 0 {
		goto x
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < jJ {
		goto x
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = jK
	if jK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
x:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cd == 0 {
		goto y
	}
	jL = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < jL {
		goto y
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = jM
	if jM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
y:
	jN = m.G1
	Fn6214(m, jN+13532, ab, jN+2050)
	a = m.M
	Fn6345(m, a2, b+20, b+24, b+28)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aW
	aX = m.Env.PyTuple_FromArray(m, b+36, int32(3))
	a = m.M
	if aX == 0 {
		goto z
	}
	ob = *(*int32)(unsafe.Add(a, uint32(n)+4))
	jO = *(*int32)(unsafe.Add(a, uint32(ob)+64))
	if jO != 0 {
		goto cm
	}
	oc = m.Env.PyObject_Call(m, n, aX, int32(0))
	a = m.M
	H = oc
aF:
	jQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jQ {
		goto aG
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jR
	if jR != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aG:
	jS = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < jS {
		goto aH
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = jT
	if jT != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aH:
	if H == 0 {
		goto z
	}
	oj = m.G31
	if H == oj {
		goto aI
	}
	ok = m.G30
	if H == ok {
		goto aI
	}
	ol = m.G5
	if H != ol {
		goto cn
	}
aI:
	om = m.G31
	dm = base.B2i32(H == om)
co:
	jU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jU {
		goto aJ
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = jV
	if jV != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aJ:
	if dm < 0 {
		goto z
	}
	if dm != 0 {
		goto cp
	}
	oo = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn6238(m, oo, aU, aV, aW)
	a = m.M
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dn
z:
	jW = *(*int32)(unsafe.Add(a, uint32(a2)+92))
	ce = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = S
	if ce == 0 {
		goto A
	}
	jX = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < jX {
		goto A
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = jY
	if jY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
A:
	if q == 0 {
		goto B
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < jZ {
		goto B
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = j0
	if j0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
B:
	j1 = 0
	if r == j1 {
		goto C
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < j2 {
		goto C
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = j3
	if j3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	f = O
	g = j1
	h = L
	i = P
	j = 0
a:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if cg == 0 {
		goto D
	}
	ko = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ko {
		goto D
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = kp
	if kp != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
D:
	bq = k
	br = f
	bs = g
	ch = h
	bt = i
	bu = j
	goto l
c:
	do = 0
	f = do
	g = ac
	h = ad
	i = do
	j = do
	goto a
b4:
	dw = m.Env.PyErr_Occurred(m)
	a = m.M
	if dw == 0 {
		goto aK
	}
	kL = m.G11
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	kN = m.Env.PyErr_GivenExceptionMatches(m, dw, kM)
	a = m.M
	if kN != 0 {
		goto cq
	}
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dx
	ac = dx
	ad = 284
	goto c
aK:
	co = Fn6217(m, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = co
	if co != 0 {
		Q = co
		goto b6
	}
	ac = 0
	ad = 284
	goto c
cq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aK
b7:
	bC = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < dy {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = dy + 1
cr:
	dz = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < dz {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = dz + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bC
	dA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dA {
		goto aL
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dB
	if dB != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aL:
	aZ = bC
	aB = cp
	dC = b + 36
	dD = 2
	goto b8
ca:
	dM = m.T0[dK].(func(*base.Module, int32, int32, int32) int32)(m, ae, K, dI)
	a = m.M
	if dM == 0 {
		ac = R
		ad = L
		goto c
	}
	n = dM
	goto aB
b9:
	kS = m.G4
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	m.Env.PyErr_SetObject(m, kT, dJ)
	a = m.M
	ac = R
	ad = L
	goto c
w:
	km = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < km {
		ac = R
		ad = L
		goto c
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = kn
	if kn != 0 {
		ac = R
		ad = L
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	ac = R
	ad = L
	goto c
cb:
	os = m.G4
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	m.Env.PyErr_SetObject(m, ot, dO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto w
cc:
	bD = m.T0[dQ].(func(*base.Module, int32, int32, int32) int32)(m, af, K, dN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bD
	if bD == 0 {
		goto w
	}
	kV = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	ag = bD
	dS = kV
	goto ce
cf:
	bE = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	dT = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < dT {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = dT + 1
ct:
	dU = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dU {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dU + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bE
	dV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dV {
		goto aM
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dW
	if dW != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aM:
	a0 = bE
	aC = cq
	dX = b + 36
	dY = 1
	goto cg
cj:
	ea = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ea {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = ea + 1
cv:
	ct = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < eb {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = eb + 1
cw:
	kZ = m.Env.PyException_GetTraceback(m, ah)
	a = m.M
	S = ah
	q = ct
	r = kZ
	goto ck
cl:
	ed = *(*int32)(unsafe.Add(a, uint32(k)+4))
	k0 = m.G20
	if ed == k0 {
		goto cx
	}
	k1 = m.G21
	if ed != k1 {
		goto cy
	}
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	ee = 0
	ef = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ef {
		cv = ee
		ai = k
		bG = ee
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ef + 1
	eg = 0
	cv = eg
	ai = k
	bG = eg
aN:
	z = 0
	T = cv
aO:
	if bG != 0 {
		goto cz
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	k4 = m.G20
	el = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if k3 != k4 {
		goto cA
	}
	if el <= T {
		goto aP
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(k5+T<<2)))
	em = *(*int32)(unsafe.Add(a, uint32(cw)))
	if em < 1073741824 {
		cy = cw
		eo = em
		goto aQ
	}
	cz = cw
aR:
	aa = cz
	di = T + 1
cB:
	if z == 0 {
		goto E
	}
	jf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < jf {
		goto E
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = jg
	if jg != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
E:
	nW = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[457])))
	nX = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ji = *(*int32)(unsafe.Add(a, uint32(nX)+72))
	if ji == 0 {
		goto cC
	}
	nY = m.T0[ji].(func(*base.Module, int32, int32) int32)(m, aa, jh)
	a = m.M
	t = nY
cD:
	ar = 286
	aT = 0
	if t == aT {
		jB = ar
		goto aS
	}
	jj = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[453])))
	dj = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[458])))
	n1 = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, n0, dj, n1)
	a = m.M
	if bo == 0 {
		goto cE
	}
	jk = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < jk {
		as = bo
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = jk + 1
	as = bo
aT:
	jn = Fn6361(m, t, as)
	a = m.M
	if 0 <= jn {
		goto cF
	}
	au = t
	av = ar
	aw = as
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = au
	b8 = aa
	b9 = av
	ca = aw
cG:
	dl = 0
	jC = *(*int32)(unsafe.Add(a, uint32(b8)))
	if jC <= 1073741823 {
		goto cH
	}
	u = dl
	v = 0
	w = b9
	p = ca
b:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if cb == 0 {
		goto F
	}
	jE = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < jE {
		goto F
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = jF
	if jF != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
F:
	jG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = jG
	if p == jG {
		goto G
	}
	jH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jH {
		goto G
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = jI
	if jI != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
G:
	O = v
	P = u
	ab = w
	goto d
cy:
	bF = m.Env.PyObject_GetIter(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bF
	eh = 0
	ei = 285
	if bF == 0 {
		ej = 0
		u = ej
		v = ej
		w = ei
		p = eh
		goto b
	}
	cu = 0
	k2 = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(k2)+112))
	if ek == cu {
		u = cu
		v = cu
		w = ei
		p = eh
		goto b
	}
	cv = -1
	ai = bF
	bG = ek
	goto aN
aS:
	au = 0
	av = jB
	aw = aT
	goto f
cI:
	jB = 285
	goto aS
H:
	u = d
	v = c
	w = 289
	p = dh
	goto b
I:
	iZ = 0
	*(*int32)(unsafe.Add(a, uint32(df))) = iZ
	i0 = *(*int32)(unsafe.Add(a, uint32(a2)+92))
	b7 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = S
	if b7 == iZ {
		goto J
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < i1 {
		goto J
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = i2
	if i2 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
J:
	if q == 0 {
		goto K
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < i3 {
		goto K
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = i4
	if i4 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
K:
	if r == 0 {
		goto L
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < i5 {
		goto L
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = i6
	if i6 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
L:
	nN = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[459])))
	nO = *(*int32)(unsafe.Add(a, uint32(n)+4))
	i8 = *(*int32)(unsafe.Add(a, uint32(nO)+64))
	if i8 != 0 {
		goto cJ
	}
	nP = m.Env.PyObject_Call(m, n, i7, int32(0))
	a = m.M
	aS = nP
aU:
	ja = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ja {
		goto aV
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jb
	if jb != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aV:
	if aS != 0 {
		goto cK
	}
	jc = 0
	f = c
	g = jc
	h = L
	i = d
	j = jc
	goto a
aW:
	nL = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	nM = m.G43
	if nL == nM {
		goto cL
	}
	bn = Z
	aR = 0
	iR = -2147483646
	iS = aD
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aR
	de = Fn6204(m, bn, iS, iR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = de
	if aR == 0 {
		goto M
	}
	iT = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < iT {
		goto M
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = iU
	if iU != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
M:
	iV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = iV
	iW = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < iW {
		goto aX
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = iX
	if iX != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
aX:
	iY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iY
	if de == iY {
		dh = iV
		goto H
	}
	df = b + 28
	dg = de
	goto I
g:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	O = c
	P = d
	ab = aQ
	goto d
aY:
	eB = 0
	eC = Fn6361(m, l2, a4)
	a = m.M
	if eB <= eC {
		goto cN
	}
	u = d
	v = c
	w = 288
	p = eB
	goto b
cO:
	bH = 0
	eA = 285
	if z != 0 {
		b8 = z
		b9 = eA
		ca = bH
		goto cG
	}
	u = bH
	v = bH
	w = eA
	p = bH
	goto b
N:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	es = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < es {
		goto aZ
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = et
	if et != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
aZ:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eu
	if z == eu {
		goto O
	}
	ev = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ev {
		goto O
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ew
	if ew != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
O:
	d = m.Env.PyNumber_Subtract(m, k, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	if d != 0 {
		goto cP
	}
	O = c
	P = d
	ab = 287
	goto d
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto N
cz:
	ep = m.T0[bG].(func(*base.Module, int32) int32)(m, ai)
	a = m.M
	if ep != 0 {
		aa = ep
		di = T
		goto cB
	}
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eq
	er = m.Env.PyErr_Occurred(m)
	a = m.M
	if er == eq {
		goto N
	}
	k6 = m.G22
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	k8 = Fn6237(m, er, k7)
	a = m.M
	if k8 == 0 {
		goto cO
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
aQ:
	*(*int32)(unsafe.Add(a, uint32(cy))) = eo + 1
	cz = cy
	goto aR
cA:
	if el <= T {
		goto aP
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ai+16+T<<2)))
	en = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < en {
		cz = cx
		goto aR
	}
	cy = cx
	eo = en
	goto aQ
cP:
	ex = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[453])))
	cB = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[460])))
	la = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, k9, cB, la)
	a = m.M
	if a3 == 0 {
		goto cQ
	}
	ey = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ey {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = ey + 1
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a3
	a4 = a3
	goto aY
cQ:
	ez = m.Env.PyErr_Occurred(m)
	a = m.M
	if ez == 0 {
		goto a0
	}
	lb = m.G11
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	ld = m.Env.PyErr_GivenExceptionMatches(m, ez, lc)
	a = m.M
	if ld != 0 {
		goto cS
	}
	aQ = 288
	goto g
a0:
	cC = Fn6217(m, cB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cC
	if cC != 0 {
		a4 = cC
		goto aY
	}
	O = c
	P = d
	ab = 288
	goto d
cS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a0
cN:
	eD = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eD {
		goto a1
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eE
	if eE != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
a1:
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eF
	if eC == eF {
		goto a2
	}
	le = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if le == 0 {
		goto a2
	}
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eG
	eH = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[453])))
	cD = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[461])))
	lg = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, lf, cD, lg)
	a = m.M
	if a5 == eG {
		goto cT
	}
	eI = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eI {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = eI + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a5
	Z = a5
	goto aW
a2:
	eL = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[453])))
	cF = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[462])))
	ll = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, lk, cF, ll)
	a = m.M
	if a6 == 0 {
		goto cV
	}
	eM = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eM {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = eM + 1
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a6
	a7 = a6
cX:
	eO = 0
	eP = Fn6361(m, l2, a7)
	a = m.M
	if eO <= eP {
		goto cY
	}
	u = d
	v = c
	w = 290
	p = eO
	goto b
cT:
	eJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eJ == 0 {
		goto a3
	}
	lh = m.G11
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	lj = m.Env.PyErr_GivenExceptionMatches(m, eJ, li)
	a = m.M
	if lj != 0 {
		goto cZ
	}
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eK
	dh = eK
	goto H
a3:
	cE = Fn6217(m, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cE
	if cE != 0 {
		Z = cE
		goto aW
	}
	dh = 0
	goto H
cZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a3
cV:
	eN = m.Env.PyErr_Occurred(m)
	a = m.M
	if eN == 0 {
		goto a4
	}
	lm = m.G11
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	lo = m.Env.PyErr_GivenExceptionMatches(m, eN, ln)
	a = m.M
	if lo != 0 {
		goto c0
	}
	aQ = 290
	goto g
a4:
	cG = Fn6217(m, cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cG
	if cG != 0 {
		a7 = cG
		goto cX
	}
	O = c
	P = d
	ab = 290
	goto d
c0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a4
cY:
	eQ = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eQ {
		goto a5
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = eR
	if eR != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
a5:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eS
	if eP == eS {
		goto P
	}
	lp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if lp == 0 {
		goto P
	}
	eT = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[463])))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[464])))
	if eU < 1 {
		goto a6
	}
	lq = *(*int32)(unsafe.Add(a, uint32(bI)+16))
	if lq != 16 {
		goto a6
	}
	eV = m.G1
	eW = eU + -1
	*(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[464]))) = eW
	a8 = *(*int32)(unsafe.Add(a, uint32(eV+821588+eW<<2)+1768))
	kH = 0
	*(*int64)(unsafe.Add(a, uint32(a8)+8)) = kH
	*(*int64)(unsafe.Add(a, uint32(a8))) = kH
	lr = m.Env.PyObject_Init(m, a8, bI)
	a = m.M
	m.Env.PyObject_GC_Track(m, a8)
	a = m.M
	aj = a8
c1:
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = c
	e1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e1 {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e1 + 1
c2:
	lt = m.G2
	a9 = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[465])))
	lv = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[466])))
	lw = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[467])))
	lx = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[468])))
	ly = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[469])))
	N = Fn6363(m, lu, lt+3540, lv, aj, lw, lx, ly)
	a = m.M
	if N == 0 {
		ba = aj
		goto Q
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < e2 {
		goto a7
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = e3
	if e3 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = N
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(N)+60)))
	lA = 1
	*(*uint8)(unsafe.Add(a, uint32(N)+60)) = uint8(lA)
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cH
	if lz == cH {
		goto c3
	}
	lB = m.G1
	lC = m.G25
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	m.Env.PyErr_SetString(m, lD, lB+51657)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	u = d
	v = c
	w = 291
	p = cH
	goto b
a8:
	u = d
	v = c
	w = 295
	p = 0
	goto b
R:
	u = d
	v = c
	w = 293
	p = dd
	goto b
a9:
	nJ = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	nK = m.G43
	if nJ == nK {
		goto c4
	}
	bm = Y
	aP = 0
	iF = -2147483646
	iG = aD
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aP
	dc = Fn6204(m, bm, iG, iF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dc
	if aP == 0 {
		goto S
	}
	iH = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < iH {
		goto S
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = iI
	if iI != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
S:
	iJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = iJ
	iK = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < iK {
		goto ba
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = iL
	if iL != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
ba:
	iM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = iM
	if dc == iM {
		dd = iJ
		goto R
	}
	df = b + 20
	dg = dc
	goto I
c6:
	fm = m.Env.PyObject_Size(m, k)
	a = m.M
	if fm == -1 {
		goto a8
	}
	if fg != fm {
		goto c7
	}
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fn
	fo = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[453])))
	cK = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[461])))
	lQ = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	bc = m.Env.X_PyDict_GetItem_KnownHash(m, lP, cK, lQ)
	a = m.M
	if bc == fn {
		goto c8
	}
	fp = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fp {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = fp + 1
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bc
	X = bc
da:
	nH = *(*int32)(unsafe.Add(a, uint32(X)+4))
	nI = m.G43
	if nH == nI {
		goto db
	}
	bl = X
	aO = 0
	iu = -2147483646
	iv = aD
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aO
	db = Fn6204(m, bl, iv, iu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = db
	if aO == 0 {
		goto T
	}
	iw = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < iw {
		goto T
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ix
	if ix != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	iy = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < iy {
		goto bb
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = iz
	if iz != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bb:
	iA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = iA
	if db == iA {
		goto dd
	}
	df = b + 20
	dg = db
	goto I
de:
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fh
	fi = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[453])))
	cI = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[461])))
	lL = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	bb = m.Env.X_PyDict_GetItem_KnownHash(m, lK, cI, lL)
	a = m.M
	if bb == fh {
		goto df
	}
	fj = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fj {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = fj + 1
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bb
	Y = bb
	goto a9
P:
	fg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if fg != -1 {
		goto c6
	}
	goto a8
c3:
	lE = m.G5
	lF = Fn6230(m, N, lE, b+36)
	a = m.M
	e7 = 0
	*(*uint8)(unsafe.Add(a, uint32(N)+60)) = uint8(e7)
	I = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I
	e8 = 291
	if I != 0 {
		goto dh
	}
	u = d
	v = c
	w = e8
	p = e7
	goto b
Q:
	bJ = 291
	e4 = m.G1
	Fn6214(m, e4+27660, bJ, e4+2050)
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < e5 {
		aQ = bJ
		goto g
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = e6
	if e6 != 0 {
		aQ = bJ
		goto g
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	aQ = bJ
	goto g
a6:
	ls = *(*int32)(unsafe.Add(a, uint32(bI)+152))
	eX = m.T0[ls].(func(*base.Module, int32, int32) int32)(m, bI, 0)
	a = m.M
	if eX != 0 {
		aj = eX
		goto c1
	}
	eY = m.G5
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < eZ {
		ba = eY
		goto Q
	}
	e0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e0))) = eZ + 1
	ba = e0
	goto Q
dh:
	e9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < e9 {
		goto bc
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fa
	if fa != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	lG = m.G31
	if I == lG {
		goto bd
	}
	lH = m.G30
	if I == lH {
		goto bd
	}
	lI = m.G5
	if I != lI {
		goto di
	}
bd:
	lJ = m.G31
	fd = base.B2i32(I == lJ)
dj:
	fe = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fe {
		goto be
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ff
	if ff != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if fd != 0 {
		goto de
	}
	goto P
di:
	fb = 0
	fc = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	if fb <= fc {
		fd = fc
		goto dj
	}
	u = d
	v = c
	w = e8
	p = fb
	goto b
df:
	fk = m.Env.PyErr_Occurred(m)
	a = m.M
	if fk == 0 {
		goto bf
	}
	lM = m.G11
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	lO = m.Env.PyErr_GivenExceptionMatches(m, fk, lN)
	a = m.M
	if lO != 0 {
		goto dk
	}
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fl
	dd = fl
	goto R
bf:
	cJ = Fn6217(m, cI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cJ
	if cJ != 0 {
		Y = cJ
		goto a9
	}
	dd = 0
	goto R
dk:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bf
c7:
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fr
	fs = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[453])))
	cM = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[470])))
	lV = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, lU, cM, lV)
	a = m.M
	if bd == fr {
		goto dl
	}
	ft = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ft {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = ft + 1
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bd
	U = bd
dn:
	lZ = *(*int32)(unsafe.Add(a, uint32(U)+4))
	l3 = m.G43
	if lZ == l3 {
		goto do
	}
	be = U
	aE = 0
	fA = -2147483646
	fB = aD
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aE
	e = Fn6204(m, be, fB, fA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	if aE == 0 {
		goto U
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fC {
		goto U
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fD
	if fD != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
U:
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fF {
		goto bg
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fG
	if fG != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if e != 0 {
		goto dq
	}
	cO = fE
bh:
	u = d
	v = c
	w = 298
	p = cO
	goto b
c8:
	fq = m.Env.PyErr_Occurred(m)
	a = m.M
	if fq == 0 {
		goto bi
	}
	lR = m.G11
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	lT = m.Env.PyErr_GivenExceptionMatches(m, fq, lS)
	a = m.M
	if lT != 0 {
		goto dr
	}
	aQ = 296
	goto g
bi:
	cL = Fn6217(m, cK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cL
	if cL != 0 {
		X = cL
		goto da
	}
	O = c
	P = d
	ab = 296
	goto d
dr:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bi
dq:
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fH
	if q == fH {
		goto V
	}
	fI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fI {
		goto V
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fJ
	if fJ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
V:
	if S == 0 {
		goto W
	}
	fK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fK {
		goto W
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fL
	if fL != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
W:
	if r == 0 {
		goto X
	}
	fM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fM {
		goto X
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fN
	if fN != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
X:
	l4 = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[459])))
	l5 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(l5)+64))
	if fP != 0 {
		goto ds
	}
	l6 = m.Env.PyObject_Call(m, n, fO, int32(0))
	a = m.M
	aF = l6
bj:
	fR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fR {
		goto bk
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fS
	if fS != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bk:
	cP = 0
	if aF == cP {
		f = c
		g = cP
		h = L
		i = d
		j = e
		goto a
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fT {
		goto bl
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fU
	if fU != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bl:
	md = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[471])))
	me = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(me)+72))
	if fW == 0 {
		goto dt
	}
	mf = m.T0[fW].(func(*base.Module, int32, int32) int32)(m, e, fV)
	a = m.M
	A = mf
du:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	fX = 300
	if A == 0 {
		f = c
		g = cP
		h = fX
		i = d
		j = e
		goto a
	}
	fY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fY {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = fY + 1
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	mh = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[472])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A
	bf = m.Env.PyObject_VectorcallMethod(m, mi, b+36, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bf
	fZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if fZ < 1073741824 {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
Y:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cR
	if bf == cR {
		f = c
		g = cR
		h = fX
		i = d
		j = e
		goto a
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < f3 {
		goto bm
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = f4
	if f4 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bm:
	f5 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	mj = m.G20
	if f5 == mj {
		goto dx
	}
	mk = m.G21
	if f5 != mk {
		goto dy
	}
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	f6 = 0
	f7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < f7 {
		bM = f6
		cT = f6
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = f7 + 1
	f8 = 0
	bM = f8
	cT = f8
bn:
	o = 0
	B = cT
h:
	V = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bM != 0 {
		goto dz
	}
	mm = *(*int32)(unsafe.Add(a, uint32(V)+4))
	mn = m.G20
	ga = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if mm != mn {
		goto dA
	}
	if ga <= B {
		goto j
	}
	mo = *(*int32)(unsafe.Add(a, uint32(V)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(mo+B<<2)))
	gb = *(*int32)(unsafe.Add(a, uint32(cU)))
	if gb < 1073741824 {
		gd = gb
		cW = cU
		goto bo
	}
	bN = cU
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bN
	l = bN
	al = B + 1
dB:
	if o == 0 {
		goto Z
	}
	gP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gP {
		goto Z
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gQ
	if gQ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Z:
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gR
	mY = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[473])))
	mZ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(mZ)+72))
	if gT == gR {
		goto dC
	}
	m0 = m.T0[gT].(func(*base.Module, int32, int32) int32)(m, l, gS)
	a = m.M
	J = m0
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	E = 302
	if J != 0 {
		goto dE
	}
	f = c
	g = l
	h = E
	i = d
	j = e
	goto a
dl:
	fu = m.Env.PyErr_Occurred(m)
	a = m.M
	if fu == 0 {
		goto bq
	}
	lW = m.G11
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	lY = m.Env.PyErr_GivenExceptionMatches(m, fu, lX)
	a = m.M
	if lY != 0 {
		goto dF
	}
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fv
	cO = fv
	goto bh
bq:
	cN = Fn6217(m, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cN
	if cN != 0 {
		U = cN
		goto dn
	}
	cO = 0
	goto bh
dF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bq
do:
	bK = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(U)+8))
	fw = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < fw {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = fw + 1
dG:
	fx = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < fx {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = fx + 1
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bL
	fy = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fy {
		goto br
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fz
	if fz != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
br:
	be = bL
	aE = bK
	fA = 3
	fB = b + 36
	goto dp
ds:
	l7 = m.G1
	l8 = m.Env.Py_EnterRecursiveCall(m, l7+15237)
	a = m.M
	if l8 != 0 {
		goto bs
	}
	fQ = m.T0[fP].(func(*base.Module, int32, int32, int32) int32)(m, n, fO, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fQ != 0 {
		aF = fQ
		goto bj
	}
	l9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if l9 != 0 {
		goto bs
	}
	ma = m.G1
	mb = m.G12
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	m.Env.PyErr_SetString(m, mc, ma+46857)
	a = m.M
bs:
	aF = 0
	goto bj
dt:
	mg = m.Env.PyObject_GetAttr(m, e, fV)
	a = m.M
	A = mg
	goto du
dw:
	cQ = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cQ
	if cQ == 0 {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	f1 = cQ
dJ:
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = f2
	if f2 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto Y
dI:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	f0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < f0 {
		goto Y
	}
	f1 = f0
	goto dJ
dy:
	cS = m.Env.PyObject_GetIter(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cS
	if cS == 0 {
		bq = k
		br = c
		bs = 0
		ch = 301
		bt = d
		bu = e
		goto l
	}
	ml = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(ml)+112))
	if f9 != 0 {
		bM = f9
		cT = -1
		goto bn
	}
	f = c
	g = 0
	h = 301
	i = d
	j = e
	goto a
aa:
	io = *(*int32)(unsafe.Add(a, uint32(s)))
	if io <= 1073741823 {
		goto dK
	}
	f = c
	g = l
	h = E
	i = d
	j = e
	goto a
dL:
	nF = m.G4
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	m.Env.PyErr_SetObject(m, nG, g0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto aa
j:
	gf = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gf {
		goto bt
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gg
	if gg != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bt:
	ms = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[474])))
	mt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(mt)+72))
	if gi == 0 {
		goto dM
	}
	mu = m.T0[gi].(func(*base.Module, int32, int32) int32)(m, e, gh)
	a = m.M
	C = mu
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	if C != 0 {
		goto dO
	}
	bq = k
	br = c
	bs = o
	ch = 305
	bt = d
	bu = e
	goto l
dz:
	cX = m.T0[bM].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cX
	if cX != 0 {
		l = cX
		al = B
		goto dB
	}
	ge = m.Env.PyErr_Occurred(m)
	a = m.M
	if ge == 0 {
		goto j
	}
	mp = m.G22
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	mr = Fn6237(m, ge, mq)
	a = m.M
	if mr != 0 {
		goto dP
	}
	f = c
	g = o
	h = 301
	i = d
	j = e
	goto a
bo:
	*(*int32)(unsafe.Add(a, uint32(cW))) = gd + 1
	bN = cW
	goto bp
dA:
	if ga <= B {
		goto j
	}
	cV = *(*int32)(unsafe.Add(a, uint32(V+B<<2+16)))
	gc = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < gc {
		bN = cV
		goto bp
	}
	gd = gc
	cW = cV
	goto bo
dP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
dM:
	mv = m.Env.PyObject_GetAttr(m, e, gh)
	a = m.M
	C = mv
	goto dN
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	mw = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[475])))
	if bO == 0 {
		goto dQ
	}
	mx = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[476])))
	switch bP + -128 {
	case 0:
		goto dR
	case 1:
		cY = bP
		goto ab
	case 2:
		goto dS
	default:
	}
	if bP != 8 {
		cY = bP
		goto ab
	}
	my = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, c, C)
	a = m.M
	D = my
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
	if D != 0 {
		goto dT
	}
	f = c
	g = o
	h = 305
	i = d
	j = e
	goto a
dR:
	mQ = m.T0[bO].(func(*base.Module, int32, int32, int32) int32)(m, c, b+32, 1)
	a = m.M
	D = mQ
	goto e
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	f = c
	g = o
	h = 305
	i = d
	j = e
	goto a
ac:
	gp = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[477])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	gq = b + 40
	cZ = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	mL = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[478])))
	if cZ != mL {
		goto dU
	}
	gr = 24
dV:
	gs = *(*int32)(unsafe.Add(a, uint32(bR+gr)))
	if gs == 0 {
		goto bv
	}
	mO = m.T0[gs].(func(*base.Module, int32, int32, int32, int32) int32)(m, bR, gq, -2147483646, 0)
	a = m.M
	D = mO
	goto e
ab:
	if cY&1 == 0 {
		goto ac
	}
	ak = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if ak == 0 {
		goto bu
	}
	gj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gj {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = gj + 1
dW:
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = C
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[475])))
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(gk)+uint32(_consts[476]))))
	if mI&2 == 0 {
		goto dX
	}
	mJ = m.T0[gl].(func(*base.Module, int32, int32, int32) int32)(m, c, ak, 0)
	a = m.M
	bQ = mJ
dY:
	gm = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gm {
		D = bQ
		goto e
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gn
	if gn != 0 {
		D = bQ
		goto e
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	D = bQ
	goto e
dQ:
	mA = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[477])))
	if mB != 0 {
		goto ac
	}
	mC = m.G1
	mD = Fn6384(m, mC+821764)
	a = m.M
	if mD < 0 {
		goto bu
	}
	mE = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[475])))
	if mF == 0 {
		goto ac
	}
	mG = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[476])))
	cY = mH
	goto ab
dS:
	mz = m.T0[bO].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, b+32, 1, 0)
	a = m.M
	D = mz
	goto e
dX:
	mK = m.T0[gl].(func(*base.Module, int32, int32) int32)(m, c, ak)
	a = m.M
	bQ = mK
	goto dY
bv:
	mP = m.Env.PyObject_VectorcallDict(m, bR, gq, int32(-2147483646), int32(0))
	a = m.M
	D = mP
	goto e
dU:
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+85)))
	if mM&8 == 0 {
		goto bv
	}
	mN = *(*int32)(unsafe.Add(a, uint32(cZ)+28))
	gr = mN
	goto dV
dT:
	gt = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gt {
		goto bw
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gu
	if gu != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	gv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gv {
		goto bx
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gw
	if gw != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bx:
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c0
	gx = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[453])))
	c1 = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[461])))
	mS = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, mR, c1, mS)
	a = m.M
	if bg == c0 {
		goto dZ
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gy {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = gy + 1
d0:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bg
	W = bg
d1:
	aG = m.Env.PyNumber_Subtract(m, k, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aG
	gA = 306
	if aG == 0 {
		f = c
		g = o
		h = gA
		i = d
		j = e
		goto a
	}
	mW = *(*int32)(unsafe.Add(a, uint32(W)+4))
	mX = m.G43
	if mW == mX {
		goto d2
	}
	bh = W
	gF = -2147483646
	aH = 0
	gG = aD
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH
	c3 = Fn6204(m, bh, gG, gF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c3
	if aH == 0 {
		goto ad
	}
	gH = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gH {
		goto ad
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gI
	if gI != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	gJ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gJ {
		goto by
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gK
	if gK != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	gL = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gL {
		goto bz
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gM
	if gM != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bz:
	gN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gN
	if c3 == gN {
		f = c
		g = o
		h = gA
		i = d
		j = e
		goto a
	}
	gO = 0
	Fn6185(m, gO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gO
	bv = k
	bw = c
	bx = o
	by = d
	bz = e
	bA = c3
	goto ay
dZ:
	gz = m.Env.PyErr_Occurred(m)
	a = m.M
	if gz == 0 {
		goto bA
	}
	mT = m.G11
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	mV = m.Env.PyErr_GivenExceptionMatches(m, gz, mU)
	a = m.M
	if mV != 0 {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
d5:
	f = c
	g = o
	h = 306
	i = d
	j = e
	goto a
bA:
	c2 = Fn6217(m, c1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c2
	if c2 != 0 {
		W = c2
		goto d1
	}
	goto d5
d4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bA
d2:
	bS = *(*int32)(unsafe.Add(a, uint32(W)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(W)+8))
	gB = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < gB {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = gB + 1
d6:
	gC = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < gC {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = gC + 1
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bT
	gD = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gD {
		goto bB
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gE
	if gE != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bB:
	bh = bT
	gF = 3
	aH = bS
	gG = b + 36
	goto d3
dC:
	m1 = m.Env.PyObject_GetAttr(m, l, gS)
	a = m.M
	J = m1
	goto dD
dE:
	m2 = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(J)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[455])))
	am = m.Env.X_PyType_Lookup(m, gU, gV)
	a = m.M
	if am == 0 {
		goto d8
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	gW = *(*int32)(unsafe.Add(a, uint32(m3)+136))
	if gW != 0 {
		goto d9
	}
	gX = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gX {
		s = am
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = gX + 1
	s = am
bC:
	m6 = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[456])))
	an = m.Env.X_PyType_Lookup(m, gZ, g0)
	a = m.M
	if an == 0 {
		goto dL
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+136))
	if g2 != 0 {
		goto ea
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < g3 {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = g3 + 1
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = an
	ao = an
	g4 = g1
ec:
	m8 = m.G43
	if g4 == m8 {
		goto ed
	}
	bi = ao
	aI = 0
	g9 = aD
	ha = -2147483648
ee:
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hb
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aI
	bj = Fn6204(m, bi, g9, ha)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bj
	if aI == hb {
		goto ae
	}
	hc = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hc {
		goto ae
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hd
	if hd != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ae:
	he = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < he {
		goto bD
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hf
	if hf != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bD:
	hg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hg
	if bj == hg {
		goto aa
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hh {
		goto bE
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = hi
	if hi != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	hj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hj {
		goto bF
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hk
	if hk != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	bW = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	m9 = *(*int32)(unsafe.Add(a, uint32(bW)+92))
	c5 = m9
ef:
	ap = *(*int32)(unsafe.Add(a, uint32(c5)))
	if ap == 0 {
		goto eg
	}
	na = m.G5
	if ap != na {
		goto eh
	}
eg:
	hl = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	if hl != 0 {
		c5 = hl
		goto ef
	}
	c6 = 0
	aq = c6
	x = c6
	y = c6
ei:
	nc = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[479])))
	nd = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(nd)+72))
	if hp == 0 {
		goto ej
	}
	ne = m.T0[hp].(func(*base.Module, int32, int32) int32)(m, l, ho)
	a = m.M
	F = ne
ek:
	if F == 0 {
		goto el
	}
	hq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hq {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = hq + 1
em:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	ng = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[480])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F
	bk = m.Env.PyObject_VectorcallMethod(m, nh, b+36, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bk
	hr = *(*int32)(unsafe.Add(a, uint32(F)))
	if hr < 1073741824 {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
af:
	hv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hv
	if bk == hv {
		goto i
	}
	hw = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hw {
		goto bG
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = hx
	if hx != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bG:
	hy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hy
	if y == hy {
		goto ag
	}
	hz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hz {
		goto ag
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hA
	if hA != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ag:
	if aq == 0 {
		goto ah
	}
	hB = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hB {
		goto ah
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hC
	if hC != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ah:
	if x == 0 {
		goto ai
	}
	hD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hD {
		goto ai
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hE
	if hE != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ai:
	ni = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[459])))
	nj = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(nj)+64))
	if hG != 0 {
		goto eo
	}
	nk = m.Env.PyObject_Call(m, s, hF, int32(0))
	a = m.M
	aN = nk
bH:
	ij = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ij {
		goto bI
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ik
	if ik != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bI:
	if aN != 0 {
		goto ep
	}
	f = c
	g = l
	h = E
	i = d
	j = e
	goto a
d9:
	gY = m.T0[gW].(func(*base.Module, int32, int32, int32) int32)(m, am, J, gU)
	a = m.M
	if gY != 0 {
		s = gY
		goto bC
	}
	f = c
	g = l
	h = E
	i = d
	j = e
	goto a
d8:
	m4 = m.G4
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	m.Env.PyErr_SetObject(m, m5, gV)
	a = m.M
	f = c
	g = l
	h = E
	i = d
	j = e
	goto a
ea:
	bU = m.T0[g2].(func(*base.Module, int32, int32, int32) int32)(m, an, J, gZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bU
	if bU == 0 {
		goto aa
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	ao = bU
	g4 = m7
	goto ec
ed:
	bV = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	g5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < g5 {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = g5 + 1
eq:
	g6 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < g6 {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = g6 + 1
er:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bV
	g7 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < g7 {
		goto bJ
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = g8
	if g8 != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bJ:
	bi = bV
	aI = c4
	g9 = b + 36
	ha = 1
	goto ee
eh:
	hm = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hm {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = hm + 1
es:
	c7 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < hn {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = hn + 1
et:
	nb = m.Env.PyException_GetTraceback(m, ap)
	a = m.M
	aq = ap
	x = nb
	y = c7
	goto ei
ej:
	nf = m.Env.PyObject_GetAttr(m, l, ho)
	a = m.M
	F = nf
	goto ek
bK:
	m.Env.X_Py_Dealloc(m, in)
	a = m.M
	o = l
	B = al
	goto h
eo:
	nz = m.G1
	nA = m.Env.Py_EnterRecursiveCall(m, nz+15237)
	a = m.M
	if nA != 0 {
		goto bL
	}
	ii = m.T0[hG].(func(*base.Module, int32, int32, int32) int32)(m, s, hF, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ii != 0 {
		aN = ii
		goto bH
	}
	nB = m.Env.PyErr_Occurred(m)
	a = m.M
	if nB != 0 {
		goto bL
	}
	nC = m.G1
	nD = m.G12
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	m.Env.PyErr_SetString(m, nE, nC+46857)
	a = m.M
bL:
	aN = 0
	goto bH
i:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bY == 0 {
		goto aj
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < hJ {
		goto aj
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = hK
	if hK != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
aj:
	hL = m.G1
	Fn6214(m, hL+13532, 303, hL+2050)
	a = m.M
	Fn6345(m, bW, b+20, b+16, b+24)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aL
	aM = m.Env.PyTuple_FromArray(m, b+36, int32(3))
	a = m.M
	if aM == 0 {
		goto ak
	}
	nl = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hM = *(*int32)(unsafe.Add(a, uint32(nl)+64))
	if hM != 0 {
		goto eu
	}
	nm = m.Env.PyObject_Call(m, s, aM, int32(0))
	a = m.M
	G = nm
bM:
	hO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hO {
		goto bN
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hP
	if hP != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bN:
	hQ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hQ {
		goto bO
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = hR
	if hR != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bO:
	if G == 0 {
		goto ak
	}
	nt = m.G31
	if G == nt {
		goto bP
	}
	nu = m.G30
	if G == nu {
		goto bP
	}
	nv = m.G5
	if G != nv {
		goto ev
	}
bP:
	nw = m.G31
	c9 = base.B2i32(G == nw)
ew:
	hS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hS {
		goto bQ
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hT
	if hT != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bQ:
	if c9 < 0 {
		goto ak
	}
	if c9 != 0 {
		goto ex
	}
	ny = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn6238(m, ny, aJ, aK, aL)
	a = m.M
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = da
ak:
	hU = *(*int32)(unsafe.Add(a, uint32(bW)+92))
	bZ = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = aq
	if bZ == 0 {
		goto al
	}
	hV = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < hV {
		goto al
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = hW
	if hW != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
al:
	if y == 0 {
		goto am
	}
	hX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hX {
		goto am
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hY
	if hY != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
am:
	if x != 0 {
		goto ey
	}
	f = c
	g = l
	h = E
	i = d
	j = e
	goto a
el:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bX == 0 {
		goto i
	}
	hH = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < hH {
		goto i
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = hI
	if hI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	goto i
en:
	c8 = hr + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c8
	if c8 == 0 {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	ht = c8
eA:
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hu
	if hu != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto af
ez:
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	hs = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hs {
		goto af
	}
	ht = hs
	goto eA
ey:
	ig = *(*int32)(unsafe.Add(a, uint32(x)))
	if ig <= 1073741823 {
		goto eB
	}
	f = c
	g = l
	h = E
	i = d
	j = e
	goto a
ex:
	if aJ == 0 {
		goto an
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < hZ {
		goto an
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = h0
	if h0 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
an:
	h1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h1
	if aK == h1 {
		goto ao
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < h2 {
		goto ao
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = h3
	if h3 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ao:
	h4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h4
	if aL == h4 {
		goto ap
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < h5 {
		goto ap
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = h6
	if h6 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ap:
	h7 = *(*int32)(unsafe.Add(a, uint32(bW)+92))
	b0 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = aq
	h8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h8
	if b0 == h8 {
		goto aq
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < h9 {
		goto aq
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = ia
	if ia != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
aq:
	if y == 0 {
		goto ar
	}
	ib = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ib {
		goto ar
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ic
	if ic != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ar:
	if x == 0 {
		o = l
		B = al
		goto h
	}
	id = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < id {
		o = l
		B = al
		goto h
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ie
	if ie != 0 {
		o = l
		B = al
		goto h
	}
	in = x
	goto bK
eu:
	nn = m.G1
	no = m.Env.Py_EnterRecursiveCall(m, nn+15237)
	a = m.M
	if no != 0 {
		goto bR
	}
	hN = m.T0[hM].(func(*base.Module, int32, int32, int32) int32)(m, s, aM, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hN != 0 {
		G = hN
		goto bM
	}
	np = m.Env.PyErr_Occurred(m)
	a = m.M
	if np != 0 {
		goto bR
	}
	nq = m.G1
	nr = m.G12
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	m.Env.PyErr_SetString(m, ns, nq+46857)
	a = m.M
bR:
	G = 0
	goto bM
ev:
	nx = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	c9 = nx
	goto ew
eB:
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ih
	if ih != 0 {
		f = c
		g = l
		h = E
		i = d
		j = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	f = c
	g = l
	h = E
	i = d
	j = e
	goto a
ep:
	il = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < il {
		o = l
		B = al
		goto h
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = im
	if im != 0 {
		o = l
		B = al
		goto h
	}
	in = aN
	goto bK
dK:
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ip
	if ip != 0 {
		f = c
		g = l
		h = E
		i = d
		j = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	f = c
	g = l
	h = E
	i = d
	j = e
	goto a
db:
	b1 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	iq = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < iq {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = iq + 1
eC:
	ir = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ir {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = ir + 1
eD:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b2
	is = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < is {
		goto bS
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = it
	if it != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bS:
	bl = b2
	aO = b1
	iu = 3
	iv = b + 36
	goto dc
dd:
	O = c
	P = d
	ab = 296
	goto d
c4:
	b3 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	iB = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < iB {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = iB + 1
eE:
	iC = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < iC {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = iC + 1
eF:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b4
	iD = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < iD {
		goto bT
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = iE
	if iE != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bT:
	bm = b4
	aP = b3
	iF = 3
	iG = b + 36
	goto c5
cL:
	b5 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	iN = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < iN {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = iN + 1
eG:
	iO = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < iO {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = iO + 1
eH:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b6
	iP = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < iP {
		goto bU
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = iQ
	if iQ != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bU:
	bn = b6
	aR = b5
	iR = 3
	iS = b + 36
	goto cM
cJ:
	nQ = m.G1
	nR = m.Env.Py_EnterRecursiveCall(m, nQ+15237)
	a = m.M
	if nR != 0 {
		goto bV
	}
	i9 = m.T0[i8].(func(*base.Module, int32, int32, int32) int32)(m, n, i7, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if i9 != 0 {
		aS = i9
		goto aU
	}
	nS = m.Env.PyErr_Occurred(m)
	a = m.M
	if nS != 0 {
		goto bV
	}
	nT = m.G1
	nU = m.G12
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	m.Env.PyErr_SetString(m, nV, nT+46857)
	a = m.M
bV:
	aS = 0
	goto aU
cK:
	jd = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jd {
		goto bW
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = je
	if je != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bW:
	bv = k
	bw = c
	bx = 0
	by = d
	bz = 0
	bA = dg
	goto ay
cC:
	nZ = m.Env.PyObject_GetAttr(m, aa, jh)
	a = m.M
	t = nZ
	goto cD
cE:
	jl = m.Env.PyErr_Occurred(m)
	a = m.M
	if jl == 0 {
		goto eI
	}
	n2 = m.G11
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	n4 = m.Env.PyErr_GivenExceptionMatches(m, jl, n3)
	a = m.M
	if n4 == 0 {
		au = t
		av = ar
		aw = aT
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eI:
	jm = Fn6217(m, dj)
	a = m.M
	if jm == 0 {
		au = t
		av = ar
		aw = aT
		goto f
	}
	as = jm
	goto aT
cF:
	jo = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < jo {
		goto bX
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = jp
	if jp != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bX:
	if jn != 0 {
		goto eJ
	}
	jq = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[453])))
	dk = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[481])))
	n6 = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	bp = m.Env.X_PyDict_GetItem_KnownHash(m, n5, dk, n6)
	a = m.M
	if bp == 0 {
		goto eK
	}
	jr = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < jr {
		at = bp
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = jr + 1
	at = bp
bY:
	ju = Fn6361(m, t, at)
	a = m.M
	if 0 <= ju {
		goto eL
	}
	au = t
	av = ar
	aw = at
	goto f
k:
	oa = m.Env.PySet_Add(m, c, aa)
	a = m.M
	if oa == 0 {
		z = aa
		T = di
		goto aO
	}
	goto cI
eJ:
	jz = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < jz {
		goto k
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = jA
	if jA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto k
eK:
	js = m.Env.PyErr_Occurred(m)
	a = m.M
	if js == 0 {
		goto eM
	}
	n7 = m.G11
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	n9 = m.Env.PyErr_GivenExceptionMatches(m, js, n8)
	a = m.M
	if n9 == 0 {
		au = t
		av = ar
		aw = aT
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eM:
	jt = Fn6217(m, dk)
	a = m.M
	if jt == 0 {
		au = t
		av = ar
		aw = aT
		goto f
	}
	at = jt
	goto bY
eL:
	jv = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jv {
		goto bZ
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = jw
	if jw != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bZ:
	jx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < jx {
		goto b0
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = jy
	if jy != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
b0:
	if ju == 0 {
		z = aa
		T = di
		goto aO
	}
	goto k
cH:
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = jD
	if jD != 0 {
		u = dl
		v = 0
		w = b9
		p = ca
		goto b
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
	u = dl
	v = 0
	w = b9
	p = ca
	goto b
cp:
	if aU == 0 {
		goto as
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < j4 {
		goto as
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = j5
	if j5 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
as:
	j6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j6
	if aV == j6 {
		goto at
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < j7 {
		goto at
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = j8
	if j8 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
at:
	j9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j9
	if aW == j9 {
		goto au
	}
	ka = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ka {
		goto au
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = kb
	if kb != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
au:
	kc = *(*int32)(unsafe.Add(a, uint32(a2)+92))
	cf = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = S
	kd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = kd
	if cf == kd {
		goto av
	}
	ke = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ke {
		goto av
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = kf
	if kf != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
av:
	if q == 0 {
		goto aw
	}
	kg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < kg {
		goto aw
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = kh
	if kh != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aw:
	if r == 0 {
		goto ax
	}
	ki = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ki {
		goto ax
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = kj
	if kj != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ax:
	kk = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = kk + 32258
	op = m.G27
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	or = m.Env.PyErr_Format(m, oq, kk+11032, b)
	a = m.M
	kl = 0
	f = O
	g = kl
	h = 300
	i = P
	j = kl
	goto a
cm:
	od = m.G1
	oe = m.Env.Py_EnterRecursiveCall(m, od+15237)
	a = m.M
	if oe != 0 {
		goto b1
	}
	jP = m.T0[jO].(func(*base.Module, int32, int32, int32) int32)(m, n, aX, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if jP != 0 {
		H = jP
		goto aF
	}
	of = m.Env.PyErr_Occurred(m)
	a = m.M
	if of != 0 {
		goto b1
	}
	og = m.G1
	oh = m.G12
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	m.Env.PyErr_SetString(m, oi, og+46857)
	a = m.M
b1:
	H = 0
	goto aF
cn:
	on = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	dm = on
	goto co
}
func Fn8289(m *base.Module, l0 int32) int32 {
	a := m.M
	var lF, b, d5, d6, lG, cR, lH, bl, d7, d8, lI, lJ, lK, d9, af, lL int32
	var lM, cS, cT, ea, eb, ec, ed, bm, ee, ef, a4, eg, d, eh, ei, ej int32
	var ek, cU, aH, el, lN, cV, lO, bn, em, en, lP, lQ, lR, eo, aI, ep int32
	var eq, er, es, et, eu, ev, ew, lS, cW, lT, bo, ex, ey, lU, lV, lW int32
	var ez, ag, lX, lY, cX, cY, eA, eB, eC, eD, eE, a5, bp, eF, q, eG int32
	var eH, eI, eJ, eK, lZ, l1, eL, eM, ck, eN, l2, eO, cZ, eP, eQ, bq int32
	var l3, l4, l5, l6, c0, eR, eS, eT, l7, l8, l9, cl, eU, c1, eV, c2 int32
	var eW, eX, br, bs, eY, eZ, F, e0, e1, ma, c3, aJ, bt, e2, mb, mc int32
	var e3, e4, e5, e6, e7, O, w, e8, e9, md, me, fa, cm, fb, mf, mg int32
	var mh, mi, fc, cn, fd, fe, f, c, mj, mk, ml, mm, ff, fg, fh, mn int32
	var mo, an, mp, fi, mq, fj, mr, ms, ah, fk, fl, mt, mu, c4, c5, fm int32
	var fn, fo, fp, fq, bu, c6, fr, mv, mw, bv, fs, ft, co, fu, fv, fw int32
	var cp, t, mx, fx, my, mz, mA, mB, bw, c7, fy, fz, mC, fA, mD, mE int32
	var mF, mG, mH, fB, mI, fC, mJ, bx, fD, mK, fE, cq, fF, fG, mL, mM int32
	var ao, mN, fH, mO, fI, mP, mQ, L, fJ, fK, mR, cr, fL, fM, mS, mT int32
	var ap, fN, fO, fP, fQ, mU, mV, fR, mW, mX, mY, mZ, m0, m1, c8, c9 int32
	var fS, fT, fU, fV, da, fW, by, fX, bz, fY, fZ, f0, f1, cs, f2, f3 int32
	var f4, f5, f6, f7, m2, m3, m4, m5, m6, m7, m8, l, f8, f9, ga, m9 int32
	var db, na, bA, gb, gc, nb, nc, nd, gd, G, ne, ge, nf, gf, dc, ng int32
	var nh, dd, gg, ni, nj, nk, nl, gh, gi, P, gj, gk, nm, nn, gl, ct int32
	var gm, no, gn, np, nq, nr, de, cu, gp, gq, gr, gs, gt, ns, df, nt int32
	var bB, gu, gv, nu, nv, nw, gw, ai, nx, ny, dg, dh, gx, gy, gz, gA int32
	var bC, a6, gB, gC, Q, gD, gE, gF, gG, nz, nA, nB, nC, gH, gI, gJ int32
	var gK, gL, cv, gM, gN, gO, aK, gP, nD, di, nE, bD, gQ, gR, nF, nG int32
	var nH, gS, aL, gT, gU, gV, gW, gX, gY, gZ, nI, dj, nJ, bE, g0, g1 int32
	var nK, nL, nM, g2, aj, nN, nO, dk, dl, g3, g4, g5, g6, bF, g7, a7 int32
	var g8, r, g9, ha, hb, hc, hd, nP, nQ, he, hf, cw, hg, nR, hh, dm int32
	var hi, hj, bG, nS, nT, nU, nV, dn, hk, hl, hm, nW, nX, nY, cx, hn int32
	var do, ho, hp, hq, dp, bH, bI, hr, hs, H, ht, hu, nZ, dq, aM, bJ int32
	var n0, n1, hv, hw, hx, hy, hz, aN, a8, hA, hB, n2, ak, a9, hC, n3 int32
	var dr, n4, bK, hD, hE, n5, n6, n7, hF, al, n8, n9, ds, dt, hG, hH int32
	var hI, hJ, ba, bL, hK, hL, v, hM, hN, hO, hP, hQ, oa, ob, hR, hS int32
	var cy, hT, oc, hU, du, hV, hW, bM, od, oe, of, og, dv, hX, hY, hZ int32
	var oh, oi, oj, cz, h0, dw, h1, dx, h2, h3, bN, bO, h4, h5, I, h6 int32
	var h7, ok, dy, aO, bP, ol, om, h8, h9, ia, ib, ic, k, n, id, ie int32
	var on, ig, oo, op, aq, oq, or, dz, dA, ih, ii, ij, ik, bQ, il, dB int32
	var im, R, in, io, os, ot, ou, ov, ip, iq, ir, is, it, cA, iu, iv int32
	var dC, aP, iw, ow, ox, bb, ix, iy, iz, iA, iB, iC, iD, oy, oz, ar int32
	var oA, oB, dD, dE, iE, iF, iG, iH, iI, dF, bR, iJ, p, iK, iL, iM int32
	var oC, oD, iN, iO, cB, iP, oE, iQ, dG, iR, iS, bS, oF, oG, oH, oI int32
	var dH, iT, iU, iV, oJ, oK, oL, cC, iW, dI, iX, iY, iZ, dJ, bT, bU int32
	var i0, i1, J, i2, i3, oM, dK, aQ, bV, i4, oN, oO, i5, i6, i7, i8 int32
	var i9, aR, bc, ja, jb, jc, jd, oP, j, e, je, oQ, oR, as, oS, oT int32
	var dL, dM, jf, jg, jh, ji, jj, dN, bW, jk, S, jl, jm, oU, oV, oW int32
	var oX, jn, jo, jp, jq, jr, cD, js, jt, dO, u, oY, ju, oZ, o0, o1 int32
	var o2, bX, dP, jv, jw, o3, jx, o4, o5, o6, o7, o8, jy, o9, jz, pa int32
	var bY, jA, jB, pb, jC, cE, jD, jE, pc, pd, at, pe, jF, pf, jG, pg int32
	var ph, N, jH, jI, pi, cF, jJ, pj, pk, au, jK, pl, pm, jL, pn, po int32
	var pp, pq, pr, ps, dQ, dR, jM, jN, jO, jP, jQ, jR, dS, bZ, b0, jS int32
	var jT, jU, jV, cG, jW, jX, jY, pt, pu, bd, jZ, pv, pw, be, j0, j1 int32
	var px, j2, j3, j4, j5, j6, py, pz, pA, pB, pC, pD, pE, o, j7, j8 int32
	var pF, pG, pH, pI, j9, ka, dT, aS, pJ, pK, bf, kb, kc, kd, ke, kf int32
	var kg, pL, pM, av, pN, pO, dU, dV, kh, ki, kj, kk, b1, kl, dW, km int32
	var s, kn, ko, kp, pP, pQ, kq, kr, cH, ks, pR, kt, dX, ku, kv, b2 int32
	var pS, pT, pU, pV, dY, kw, kx, ky, pW, pX, pY, cI, kz, dZ, kA, kB int32
	var kC, d0, b3, b4, kD, kE, K, kF, kG, pZ, d1, aT, b5, kH, p0, p1 int32
	var kI, kJ, kK, kL, kM, aU, bg, kN, kO, kP, kQ, p2, aV, cJ, cK, kR int32
	var kS, kT, kU, kV, p3, kW, kX, p4, p5, p6, kY, kZ, k0, p7, k1, k2 int32
	var p8, p9, qa, k3, k4, k5, qb, k6, k7, qc, qd, qe, d2, d3, k8, k9 int32
	var la, qf, lb, lc, qg, qh, qi, ld, le, lf, lg, b6, b7, b8, b9, ca int32
	var cb, d4, x, y, z, lh, li, lj, qj, lk, ll, qk, ql, qm, lm, cc int32
	var cd, ce, cf, g, h, i, ln, lo, aw, ax, ay, az, aA, lp, T, U int32
	var V, W, X, Y, Z, lq, lr, aB, aC, aD, aE, aF, aG, aW, aX, aY int32
	var aZ, a0, a1, ls, lt, aa, ab, ac, ad, ae, A, B, C, D, E, lu int32
	var lv, cg, ch, ci, cj, bh, bi, bj, bk, lw, lx, cL, cM, cN, ly, a2 int32
	var am, a3, lz, lA, lB, lC, cO, cP, lD, lE, cQ int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = l6, l9, mZ, m6, nV, nY, og, oj, oI, oL, pq, pC, pV, pY, p6, qa
	_, _, _ = qe, qi, qm
	lF = m.G0
	b = lF - 320
	m.G0 = b
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < d5 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d5 + 1
bW:
	d6 = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[482])))
	cR = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[483])))
	lH = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, lG, cR, lH)
	a = m.M
	if bl == 0 {
		goto bX
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < d7 {
		af = bl
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = d7 + 1
	af = bl
M:
	lL = *(*int32)(unsafe.Add(a, uint32(af)+4))
	lM = m.G43
	if lL == lM {
		goto bY
	}
	bm = af
	ee = b + 312
	ef = -2147483648
	a4 = 0
bZ:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = a4
	d = Fn7958(m, bm, ee, ef)
	a = m.M
	if a4 == eg {
		goto x
	}
	eh = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eh {
		goto x
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ei
	if ei != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
x:
	ej = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ej {
		goto N
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ek
	if ek != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
N:
	if d == 0 {
		goto y
	}
	cU = 0
	aH = Fn8133(m, l0, cU, cU)
	a = m.M
	if aH != 0 {
		goto b0
	}
	g = l0
	h = 0
	i = 1614
a:
	ln = m.G1
	Fn7966(m, ln+47394, i, ln+1698)
	a = m.M
	a2 = g
	am = h
	a3 = cU
h:
	lz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < lz {
		goto O
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = lA
	if lA != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	if am == 0 {
		goto z
	}
	lB = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < lB {
		goto z
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = lC
	if lC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
z:
	if a2 == 0 {
		cQ = a3
		goto A
	}
	cO = a2
	cP = a3
b1:
	lD = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < lD {
		cQ = cP
		goto A
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = lE
	if lE != 0 {
		cQ = cP
		goto A
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
	cQ = cP
A:
	m.G0 = b + 320
	return cQ
l:
	ly = m.G1
	Fn7966(m, ly+47394, cN, ly+1698)
	a = m.M
	a2 = cL
	am = cM
	a3 = 0
	goto h
m:
	lw = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < lw {
		cL = bh
		cM = bi
		cN = bj
		goto l
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = lx
	if lx != 0 {
		cL = bh
		cM = bi
		cN = bj
		goto l
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	cL = bh
	cM = bi
	cN = bj
	goto l
n:
	if cj == 0 {
		cL = cg
		cM = ch
		cN = ci
		goto l
	}
	bh = cg
	bi = ch
	bj = ci
	bk = cj
	goto m
c:
	lu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < lu {
		cg = A
		ch = C
		ci = D
		cj = E
		goto n
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = lv
	if lv != 0 {
		cg = A
		ch = C
		ci = D
		cj = E
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	cg = A
	ch = C
	ci = D
	cj = E
	goto n
d:
	if ab == 0 {
		cg = aa
		ch = ac
		ci = ad
		cj = ae
		goto n
	}
	A = aa
	B = ab
	C = ac
	D = ad
	E = ae
	goto c
i:
	ls = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ls {
		aa = aW
		ab = aX
		ac = aZ
		ad = a0
		ae = a1
		goto d
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = lt
	if lt != 0 {
		aa = aW
		ab = aX
		ac = aZ
		ad = a0
		ae = a1
		goto d
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	aa = aW
	ab = aX
	ac = aZ
	ad = a0
	ae = a1
	goto d
g:
	if aD == 0 {
		aa = aB
		ab = aC
		ac = aE
		ad = aF
		ae = aG
		goto d
	}
	aW = aB
	aX = aC
	aY = aD
	aZ = aE
	a0 = aF
	a1 = aG
	goto i
e:
	lq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < lq {
		aB = T
		aC = U
		aD = V
		aE = X
		aF = Y
		aG = Z
		goto g
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = lr
	if lr != 0 {
		aB = T
		aC = U
		aD = V
		aE = X
		aF = Y
		aG = Z
		goto g
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	aB = T
	aC = U
	aD = V
	aE = X
	aF = Y
	aG = Z
	goto g
f:
	lp = 0
	T = aw
	U = lp
	V = ax
	W = ay
	X = az
	Y = aA
	Z = lp
	goto e
P:
	lo = 0
	aw = l0
	ax = lo
	ay = aH
	az = lo
	aA = 1614
	goto f
B:
	g = l0
	h = 0
	i = 1615
	goto a
j:
	A = cc
	B = cd
	C = ce
	D = cf
	E = 0
	goto c
Q:
	li = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < li {
		goto R
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = lj
	if lj != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
R:
	qj = Fn8220(m)
	a = m.M
	if qj != 0 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = lh
	lk = m.G1
	if aJ != 0 {
		goto b3
	}
	ll = 24710
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = lk + ll
	qk = m.G25
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	qm = m.Env.PyErr_Format(m, ql, lk+49421, b+288)
	a = m.M
b2:
	lm = 0
	aB = l0
	aC = lm
	aD = aJ
	aE = 0
	aF = 1615
	aG = lm
	goto g
b:
	g = x
	h = z
	i = y
	goto a
S:
	x = O
	y = 1616
	z = w
	goto b
T:
	if fh != 0 {
		goto b5
	}
	mn = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[484])))
	an = Fn7955(m, mo)
	a = m.M
	if an != 0 {
		goto b6
	}
	x = f
	y = 1618
	z = c
	goto b
y:
	fg = m.G1
	Fn7966(m, fg+47394, 1613, fg+1698)
	a = m.M
	cO = l0
	cP = 0
	goto b1
bX:
	d8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d8 == 0 {
		goto b7
	}
	lI = m.G11
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	lK = m.Env.PyErr_GivenExceptionMatches(m, d8, lJ)
	a = m.M
	if lK == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b7:
	d9 = Fn7969(m, cR)
	a = m.M
	if d9 == 0 {
		goto y
	}
	af = d9
	goto M
bY:
	cS = *(*int32)(unsafe.Add(a, uint32(af)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < ea {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = ea + 1
b8:
	eb = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < eb {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = eb + 1
b9:
	ec = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ec {
		goto U
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ed
	if ed != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
U:
	bm = cS
	ee = b + 308
	ef = 1
	a4 = cT
	goto bZ
b0:
	el = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[482])))
	cV = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[485])))
	lO = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	bn = m.Env.X_PyDict_GetItem_KnownHash(m, lN, cV, lO)
	a = m.M
	if bn == 0 {
		goto ca
	}
	em = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < em {
		aI = bn
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = em + 1
	aI = bn
V:
	ep = 0
	eq = m.Env.PySequence_Contains(m, aI, aH)
	a = m.M
	if ep <= eq {
		goto cb
	}
	er = 0
	T = l0
	U = aI
	V = er
	W = aH
	X = ep
	Y = 1614
	Z = er
	goto e
ca:
	en = m.Env.PyErr_Occurred(m)
	a = m.M
	if en == 0 {
		goto cc
	}
	lP = m.G11
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	lR = m.Env.PyErr_GivenExceptionMatches(m, en, lQ)
	a = m.M
	if lR == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cc:
	eo = Fn7969(m, cV)
	a = m.M
	if eo == 0 {
		goto P
	}
	aI = eo
	goto V
cb:
	es = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < es {
		goto W
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = et
	if et != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
W:
	eu = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eu {
		goto X
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ev
	if ev != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
X:
	if eq == 1 {
		goto cd
	}
	f = l0
	c = 0
k:
	mj = m.G31
	if f == mj {
		goto Y
	}
	mk = m.G30
	if f == mk {
		goto Y
	}
	ml = m.G5
	if f != ml {
		goto ce
	}
Y:
	mm = m.G31
	fh = base.B2i32(f == mm)
	goto T
cd:
	ew = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[482])))
	cW = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[486])))
	lT = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, lS, cW, lT)
	a = m.M
	if bo == 0 {
		goto cf
	}
	ex = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ex {
		ag = bo
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = ex + 1
	ag = bo
Z:
	lX = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	lY = m.G43
	if lX == lY {
		goto cg
	}
	eE = b + 312
	a5 = 0
	bp = ag
	eF = -2147483647
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = a5
	q = Fn7958(m, bp, eE, eF)
	a = m.M
	if a5 == 0 {
		goto C
	}
	eG = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eG {
		goto C
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eH
	if eH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
C:
	eI = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < eI {
		goto aa
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = eJ
	if eJ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aa:
	if q == 0 {
		goto B
	}
	eK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	lZ = m.G21
	if eK == lZ {
		goto ci
	}
	l1 = m.G20
	if eK != l1 {
		goto cj
	}
	eL = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if eL != 2 {
		bq = eL
		goto ab
	}
	eM = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(eM)))
	eN = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < eN {
		eO = eM
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = eN + 1
	l2 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	eO = l2
ck:
	cZ = *(*int32)(unsafe.Add(a, uint32(eO)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if eP <= 1073741823 {
		c2 = cZ
		eW = eP
		eX = ck
		goto ac
	}
	br = cZ
	bs = ck
ad:
	eY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eY {
		O = br
		w = bs
		goto o
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eZ
	if eZ == 0 {
		e5 = q
		e6 = br
		e7 = bs
		goto ae
	}
	O = br
	w = bs
o:
	e8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < e8 {
		goto af
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = e9
	if e9 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
af:
	md = *(*int32)(unsafe.Add(a, uint32(d)+4))
	me = m.G20
	if md != me {
		goto cl
	}
	fa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fa <= cm {
		goto ag
	}
	if cm <= fa>>1 {
		goto ag
	}
	fb = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fb {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = fb + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cm + 1
	mf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(mf+cm<<2))) = w
	f = O
	c = w
	goto k
cf:
	ey = m.Env.PyErr_Occurred(m)
	a = m.M
	if ey == 0 {
		goto cn
	}
	lU = m.G11
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	lW = m.Env.PyErr_GivenExceptionMatches(m, ey, lV)
	a = m.M
	if lW == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cn:
	ez = Fn7969(m, cW)
	a = m.M
	if ez == 0 {
		goto B
	}
	ag = ez
	goto Z
cg:
	cX = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	eA = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < eA {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = eA + 1
co:
	eB = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < eB {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = eB + 1
cp:
	eC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eC {
		goto ah
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eD
	if eD != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ah:
	eE = b + 308
	a5 = cY
	bp = cX
	eF = 2
	goto ch
ae:
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
	O = e6
	w = e7
	goto o
cq:
	e0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e0 {
		goto ai
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = e1
	if e1 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ai:
	ma = *(*int32)(unsafe.Add(a, uint32(F)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(ma)+112))
	aJ = m.T0[c3].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	if aJ != 0 {
		goto cr
	}
	lh = 0
	goto Q
aj:
	cc = l0
	cd = q
	ce = 0
	cf = 1615
	goto j
cj:
	F = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if F != 0 {
		goto cq
	}
	goto aj
ac:
	*(*int32)(unsafe.Add(a, uint32(c2))) = eW + 1
	br = c2
	bs = eX
	goto ad
cs:
	cl = *(*int32)(unsafe.Add(a, uint32(q)+16))
	eU = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < eU {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = eU + 1
ct:
	c1 = *(*int32)(unsafe.Add(a, uint32(q)+20))
	eV = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741824 <= eV {
		br = c1
		bs = cl
		goto ad
	}
	c2 = c1
	eW = eV
	eX = cl
	goto ac
ab:
	if bq < 3 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 2
	l3 = m.G1
	l4 = m.G25
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	l6 = m.Env.PyErr_Format(m, l5, l3+98363, b+256)
	a = m.M
	goto aj
ci:
	eQ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if eQ == 2 {
		goto cs
	}
	bq = eQ
	goto ab
cu:
	c0 = 0
	eR = 1615
	if bq < c0 {
		cc = l0
		cd = q
		ce = c0
		cf = eR
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bq
	eS = m.G1
	if bq == 1 {
		goto cv
	}
	eT = 24710
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eS + eT
	l7 = m.G25
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	l9 = m.Env.PyErr_Format(m, l8, eS+49421, b+272)
	a = m.M
	cc = l0
	cd = q
	ce = c0
	cf = eR
	goto j
cv:
	eT = 98896
	goto cw
cr:
	bt = m.T0[c3].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	if bt == 0 {
		lh = 1
		goto Q
	}
	e2 = 0
	mb = m.T0[c3].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	mc = Fn8223(m, mb, 2)
	a = m.M
	if !(e2 <= mc) {
		T = l0
		U = 0
		V = aJ
		W = bt
		X = e2
		Y = 1615
		Z = F
		goto e
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < e3 {
		O = bt
		w = aJ
		goto o
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = e4
	if e4 != 0 {
		O = bt
		w = aJ
		goto o
	}
	e5 = F
	e6 = bt
	e7 = aJ
	goto ae
cl:
	mh = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[487])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = d
	fc = 0
	cn = m.Env.PyObject_VectorcallMethod(m, mi, b+308, int32(-2147483646), fc)
	a = m.M
	if cn == fc {
		goto S
	}
	fd = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < fd {
		f = O
		c = w
		goto k
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = fe
	if fe != 0 {
		f = O
		c = w
		goto k
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
	f = O
	c = w
	goto k
ag:
	mg = m.Env.PyList_Append(m, d, w)
	a = m.M
	if 0 <= mg {
		f = O
		c = w
		goto k
	}
	goto S
ce:
	ff = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= ff {
		fh = ff
		goto T
	}
	x = f
	y = 1617
	z = c
	goto b
p:
	d4 = 0
	if b8 == d4 {
		aB = b6
		aC = d4
		aD = b7
		aE = b9
		aF = ca
		aG = cb
		goto g
	}
	T = b6
	U = d4
	V = b7
	W = b8
	X = b9
	Y = ca
	Z = cb
	goto e
cx:
	f5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+56))
	if f6 == 0 {
		goto cy
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+4))
	if f7 != 0 {
		goto cz
	}
cy:
	m2 = *(*int32)(unsafe.Add(a, uint32(f5)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = m2
	m3 = m.G1
	m4 = m.G10
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	m6 = m.Env.PyErr_Format(m, m5, m3+67404, b)
	a = m.M
	x = f
	y = 1622
	z = c
	goto b
cA:
	fQ = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	mU = m.G17
	if fQ == mU {
		goto ak
	}
	mV = m.G5
	if ap == mV {
		goto ak
	}
	fR = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(fQ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fR + 24846
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = mW
	mX = m.G10
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	mZ = m.Env.PyErr_Format(m, mY, fR+24481, b+240)
	a = m.M
	b6 = f
	b7 = L
	b8 = ap
	b9 = c
	ca = 1621
	cb = 0
	goto p
al:
	aW = f
	aX = 0
	aY = fN
	aZ = c
	a0 = fO
	a1 = fP
	goto i
b5:
	cp = 0
	t = Fn8133(m, f, cp, cp)
	a = m.M
	if t != 0 {
		goto cB
	}
	x = f
	y = 1619
	z = c
	goto b
b6:
	mp = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[488])))
	mq = *(*int32)(unsafe.Add(a, uint32(an)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(mq)+72))
	if fj == 0 {
		goto cC
	}
	mr = m.T0[fj].(func(*base.Module, int32, int32) int32)(m, an, fi)
	a = m.M
	ah = mr
cD:
	if ah != 0 {
		goto cE
	}
	fN = an
	fO = 1618
	fP = 0
	goto al
cC:
	ms = m.Env.PyObject_GetAttr(m, an, fi)
	a = m.M
	ah = ms
	goto cD
cE:
	fk = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fk {
		goto am
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fl
	if fl != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
am:
	mt = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	mu = m.G43
	if mt == mu {
		goto cF
	}
	fq = b + 312
	bu = ah
	c6 = 0
	fr = -2147483647
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = c6
	mv = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[489])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = mw
	bv = Fn7958(m, bu, fq, fr)
	a = m.M
	Fn7932(m, c6)
	a = m.M
	fs = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fs {
		goto an
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = ft
	if ft != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
an:
	co = 1618
	if bv == 0 {
		x = f
		y = co
		z = c
		goto b
	}
	fu = 0
	Fn8001(m, bv, fu, fu)
	a = m.M
	fv = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fv {
		x = f
		y = co
		z = c
		goto b
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = fw
	if fw != 0 {
		x = f
		y = co
		z = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	x = f
	y = co
	z = c
	goto b
cF:
	c4 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	fm = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < fm {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = fm + 1
cH:
	fn = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < fn {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = fn + 1
cI:
	fo = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fo {
		goto ao
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fp
	if fp != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ao:
	fq = b + 308
	bu = c4
	c6 = c5
	fr = 2
	goto cG
cB:
	mx = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[490])))
	if t == fx {
		cq = cp
		goto D
	}
	my = m.G5
	if t == my {
		goto ap
	}
	mz = *(*int32)(unsafe.Add(a, uint32(t)+4))
	mA = m.G17
	if mz != mA {
		goto cJ
	}
	mB = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if mB != 1 {
		goto ap
	}
	bw = *(*int32)(unsafe.Add(a, uint32(t)+16))
	c7 = bw & 32
	fy = int32(uint32(bw)>>2) & 7
	if fy == 1 {
		goto cK
	}
	if fy != 2 {
		goto cL
	}
	if c7 == 0 {
		goto cM
	}
	if bw&64 != 0 {
		goto cN
	}
	fz = 28
cO:
	mC = int32(*(*uint16)(unsafe.Add(a, uint32(t+fz))))
	bx = mC
q:
	if bx == 91 {
		cq = cp
		goto D
	}
ap:
	cq = 1
D:
	fF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fF {
		goto aq
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fG
	if fG != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aq:
	if cq == 0 {
		goto cx
	}
	mL = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[484])))
	ao = Fn7955(m, mM)
	a = m.M
	if ao != 0 {
		goto cP
	}
	x = f
	y = 1620
	z = c
	goto b
cJ:
	fD = 0
	mK = m.Env.PyObject_RichCompare(m, t, fx, int32(3))
	a = m.M
	fE = Fn8148(m, mK)
	a = m.M
	if fD <= fE {
		cq = fE
		goto D
	}
	aa = f
	ab = t
	ac = c
	ad = 1619
	ae = fD
	goto d
cL:
	if c7 == 0 {
		goto cQ
	}
	if bw&64 != 0 {
		goto cR
	}
	fB = 28
cS:
	fC = t + fB
cT:
	mJ = *(*int32)(unsafe.Add(a, uint32(fC)))
	bx = mJ
	goto q
cM:
	mG = *(*int32)(unsafe.Add(a, uint32(t)+28))
	mH = int32(*(*uint16)(unsafe.Add(a, uint32(mG))))
	bx = mH
	goto q
cK:
	if c7 == 0 {
		goto cU
	}
	if bw&64 != 0 {
		goto cV
	}
	fA = 28
cW:
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(t+fA))))
	bx = mD
	goto q
cN:
	fz = 20
	goto cO
cU:
	mE = *(*int32)(unsafe.Add(a, uint32(t)+28))
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(mE))))
	bx = mF
	goto q
cV:
	fA = 20
	goto cW
cQ:
	mI = *(*int32)(unsafe.Add(a, uint32(t)+28))
	fC = mI
	goto cT
cR:
	fB = 20
	goto cS
cP:
	mN = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[488])))
	mO = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(mO)+72))
	if fI == 0 {
		goto cX
	}
	mP = m.T0[fI].(func(*base.Module, int32, int32) int32)(m, ao, fH)
	a = m.M
	L = mP
cY:
	if L != 0 {
		goto cZ
	}
	aw = f
	ax = 0
	ay = ao
	az = c
	aA = 1620
	goto f
cX:
	mQ = m.Env.PyObject_GetAttr(m, ao, fH)
	a = m.M
	L = mQ
	goto cY
cZ:
	fJ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fJ {
		goto ar
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fK
	if fK != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ar:
	mR = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[491])))
	fL = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < fL {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = fL + 1
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cr
	fM = 0
	mS = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[492])))
	ap = m.Env.PyObject_VectorcallMethod(m, mT, b+308, int32(-2147483646), fM)
	a = m.M
	Fn7932(m, cr)
	a = m.M
	if ap != 0 {
		goto cA
	}
	fN = L
	fO = 1621
	fP = fM
	goto al
ak:
	m0 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	m1 = m.G43
	if m0 == m1 {
		goto c1
	}
	da = 0
	fW = b + 312
	by = L
	fX = -2147483647
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = ap
	bz = Fn7958(m, by, fW, fX)
	a = m.M
	Fn7932(m, da)
	a = m.M
	fY = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fY {
		goto as
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fZ
	if fZ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
as:
	f0 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < f0 {
		goto at
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = f1
	if f1 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
at:
	cs = 1620
	if bz == 0 {
		x = f
		y = cs
		z = c
		goto b
	}
	f2 = 0
	Fn8001(m, bz, f2, f2)
	a = m.M
	f3 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < f3 {
		x = f
		y = cs
		z = c
		goto b
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = f4
	if f4 != 0 {
		x = f
		y = cs
		z = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	x = f
	y = cs
	z = c
	goto b
c1:
	c8 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	fS = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < fS {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = fS + 1
c3:
	fT = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < fT {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = fT + 1
c4:
	fU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fU {
		goto au
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fV
	if fV != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
au:
	da = c9
	fW = b + 308
	by = c8
	fX = 2
	goto c2
cz:
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[493])))
	l = m.T0[f7].(func(*base.Module, int32, int32) int32)(m, f, m8)
	a = m.M
	if l == 0 {
		x = f
		y = 1622
		z = c
		goto b
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f8 {
		goto av
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = f9
	if f9 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
av:
	ga = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[482])))
	db = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[494])))
	na = *(*int32)(unsafe.Add(a, uint32(db)+12))
	bA = m.Env.X_PyDict_GetItem_KnownHash(m, m9, db, na)
	a = m.M
	if bA == 0 {
		goto c5
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gb {
		G = bA
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = gb + 1
	G = bA
aw:
	ne = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[495])))
	nf = *(*int32)(unsafe.Add(a, uint32(G)+4))
	gf = *(*int32)(unsafe.Add(a, uint32(nf)+64))
	if gf == 0 {
		goto c6
	}
	dc = 1623
	ng = m.G1
	nh = m.Env.Py_EnterRecursiveCall(m, ng+15237)
	a = m.M
	if nh == 0 {
		goto c7
	}
	A = l
	B = G
	C = c
	D = dc
	E = 0
	goto c
ax:
	g = l
	h = c
	i = 1623
	goto a
c5:
	gc = m.Env.PyErr_Occurred(m)
	a = m.M
	if gc == 0 {
		goto c8
	}
	nb = m.G11
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	nd = m.Env.PyErr_GivenExceptionMatches(m, gc, nc)
	a = m.M
	if nd == 0 {
		goto ax
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c8:
	gd = Fn7969(m, db)
	a = m.M
	if gd == 0 {
		goto ax
	}
	G = gd
	goto aw
ay:
	gj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gj {
		goto az
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gk
	if gk != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
az:
	nm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	nn = m.G20
	if nm != nn {
		goto c9
	}
	gl = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gl <= ct {
		goto aA
	}
	if ct <= gl>>1 {
		goto aA
	}
	gm = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gm {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = gm + 1
da:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ct + 1
	no = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(no+ct<<2))) = P
r:
	gr = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gr {
		goto aB
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gs
	if gs != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aB:
	gt = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[482])))
	df = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[496])))
	nt = *(*int32)(unsafe.Add(a, uint32(df)+12))
	bB = m.Env.X_PyDict_GetItem_KnownHash(m, ns, df, nt)
	a = m.M
	if bB == 0 {
		goto db
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gu {
		ai = bB
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = gu + 1
	ai = bB
aC:
	nx = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	ny = m.G43
	if nx == ny {
		goto dc
	}
	bC = ai
	a6 = 0
	gB = b + 312
	gC = -2147483646
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = a6
	Q = Fn7958(m, bC, gB, gC)
	a = m.M
	if a6 == 0 {
		goto E
	}
	gD = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gD {
		goto E
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gE
	if gE != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
E:
	gF = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gF {
		goto aD
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gG
	if gG != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
aD:
	if Q == 0 {
		goto F
	}
	nz = m.G31
	if Q == nz {
		goto aE
	}
	nA = m.G30
	if Q == nA {
		goto aE
	}
	nB = m.G5
	if Q != nB {
		goto de
	}
aE:
	nC = m.G31
	gJ = base.B2i32(Q == nC)
df:
	gK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gK {
		goto aF
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gL
	if gL != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aF:
	if gJ == 0 {
		goto dg
	}
	cv = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if cv != 0 {
		goto dh
	}
	g = l
	h = c
	i = 1625
	goto a
c6:
	gh = 0
	gi = m.Env.PyObject_Call(m, G, ge, gh)
	a = m.M
	if gi != 0 {
		P = gi
		goto ay
	}
	A = l
	B = G
	C = c
	D = 1623
	E = gh
	goto c
c7:
	dd = 0
	gg = m.T0[gf].(func(*base.Module, int32, int32, int32) int32)(m, G, ge, dd)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gg != 0 {
		P = gg
		goto ay
	}
	ni = m.Env.PyErr_Occurred(m)
	a = m.M
	if ni != 0 {
		A = l
		B = G
		C = c
		D = dc
		E = dd
		goto c
	}
	nj = m.G1
	nk = m.G12
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	m.Env.PyErr_SetString(m, nl, nj+46857)
	a = m.M
	A = l
	B = G
	C = c
	D = dc
	E = dd
	goto c
aG:
	aW = l
	aX = 0
	aY = le
	aZ = c
	a0 = lf
	a1 = lg
	goto i
aH:
	le = P
	lf = 1623
	lg = ld
	goto aG
c9:
	nq = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[487])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = d
	de = 0
	cu = m.Env.PyObject_VectorcallMethod(m, nr, b+308, int32(-2147483646), de)
	a = m.M
	if cu == de {
		ld = de
		goto aH
	}
	gp = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < gp {
		goto r
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = gq
	if gq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
	goto r
aA:
	gn = 0
	np = m.Env.PyList_Append(m, d, P)
	a = m.M
	if gn <= np {
		goto r
	}
	ld = gn
	goto aH
F:
	g = l
	h = c
	i = 1624
	goto a
db:
	gv = m.Env.PyErr_Occurred(m)
	a = m.M
	if gv == 0 {
		goto di
	}
	nu = m.G11
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	nw = m.Env.PyErr_GivenExceptionMatches(m, gv, nv)
	a = m.M
	if nw == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
di:
	gw = Fn7969(m, df)
	a = m.M
	if gw == 0 {
		goto F
	}
	ai = gw
	goto aC
dc:
	dg = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	gx = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < gx {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = gx + 1
dj:
	gy = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < gy {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = gy + 1
dk:
	gz = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gz {
		goto aI
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gA
	if gA != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aI:
	bC = dg
	a6 = dh
	gB = b + 308
	gC = 3
	goto dd
de:
	gH = 0
	gI = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	if gH <= gI {
		gJ = gI
		goto df
	}
	aB = l
	aC = gH
	aD = Q
	aE = c
	aF = 1624
	aG = 0
	goto g
dg:
	gO = 0
	aK = Fn8133(m, l, gO, gO)
	a = m.M
	if aK != 0 {
		goto dl
	}
	g = l
	h = c
	i = 1626
	goto a
dh:
	gM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gM {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gM + 1
dm:
	*(*int32)(unsafe.Add(a, uint32(cv)+16)) = d
	gN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gN {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = gN + 1
dn:
	*(*int32)(unsafe.Add(a, uint32(cv)+20)) = l
	a2 = l
	am = c
	a3 = cv
	goto h
dl:
	gP = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[482])))
	di = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[497])))
	nE = *(*int32)(unsafe.Add(a, uint32(di)+12))
	bD = m.Env.X_PyDict_GetItem_KnownHash(m, nD, di, nE)
	a = m.M
	if bD == 0 {
		goto do
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gQ {
		aL = bD
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = gQ + 1
	aL = bD
aJ:
	gT = 0
	gU = m.Env.PySequence_Contains(m, aL, aK)
	a = m.M
	if gT <= gU {
		goto dp
	}
	T = l
	U = gT
	V = aK
	W = aL
	X = c
	Y = 1626
	Z = 0
	goto e
aK:
	le = aK
	lf = 1626
	lg = 0
	goto aG
do:
	gR = m.Env.PyErr_Occurred(m)
	a = m.M
	if gR == 0 {
		goto dq
	}
	nF = m.G11
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	nH = m.Env.PyErr_GivenExceptionMatches(m, gR, nG)
	a = m.M
	if nH == 0 {
		goto aK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dq:
	gS = Fn7969(m, di)
	a = m.M
	if gS == 0 {
		goto aK
	}
	aL = gS
	goto aJ
dp:
	gV = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gV {
		goto aL
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gW
	if gW != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aL:
	gX = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gX {
		goto aM
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gY
	if gY != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aM:
	if gU == 1 {
		goto dr
	}
	ak = l
	a9 = c
ds:
	hC = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[482])))
	dr = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[498])))
	n4 = *(*int32)(unsafe.Add(a, uint32(dr)+12))
	bK = m.Env.X_PyDict_GetItem_KnownHash(m, n3, dr, n4)
	a = m.M
	if bK == 0 {
		goto dt
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < hD {
		al = bK
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = hD + 1
	al = bK
aN:
	n8 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	n9 = m.G43
	if n8 == n9 {
		goto du
	}
	ba = 0
	bL = al
	hK = b + 312
	hL = -2147483647
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ba
	v = Fn7958(m, bL, hK, hL)
	a = m.M
	if ba == 0 {
		goto G
	}
	hM = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < hM {
		goto G
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = hN
	if hN != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
G:
	hO = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hO {
		goto aO
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hP
	if hP != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
aO:
	if v == 0 {
		goto H
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	oa = m.G21
	if hQ == oa {
		goto dw
	}
	ob = m.G20
	if hQ != ob {
		goto dx
	}
	hR = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if hR != 2 {
		bM = hR
		goto aP
	}
	hS = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(hS)))
	hT = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < hT {
		hU = hS
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = hT + 1
	oc = *(*int32)(unsafe.Add(a, uint32(v)+12))
	hU = oc
dy:
	du = *(*int32)(unsafe.Add(a, uint32(hU)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(du)))
	if hV <= 1073741823 {
		dx = du
		h2 = hV
		h3 = cy
		goto aQ
	}
	bN = du
	bO = cy
aR:
	h4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < h4 {
		k = bN
		n = bO
		goto s
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = h5
	if h5 == 0 {
		ia = bN
		ib = v
		ic = bO
		goto aS
	}
	k = bN
	n = bO
s:
	Fn7932(m, a9)
	a = m.M
	id = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < id {
		goto aT
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ie
	if ie != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aT:
	on = Fn8211(m, d, n)
	a = m.M
	if on != -1 {
		goto dz
	}
	g = k
	h = n
	i = 1630
	goto a
I:
	g = l
	h = c
	i = 1627
	goto a
aU:
	k9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < k9 {
		goto aV
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = la
	if la != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aV:
	qf = Fn8220(m)
	a = m.M
	if qf != 0 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = k8
	lb = m.G1
	if aM != 0 {
		goto dB
	}
	lc = 24710
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = lb + lc
	qg = m.G25
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	qi = m.Env.PyErr_Format(m, qh, lb+49421, b+224)
	a = m.M
dA:
	aa = l
	ab = aM
	ac = c
	ad = 1627
	ae = 0
	goto d
H:
	g = ak
	h = a9
	i = 1629
	goto a
J:
	aw = ak
	ax = d2
	ay = v
	az = a9
	aA = d3
	goto f
aW:
	k4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < k4 {
		goto aX
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = k5
	if k5 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aX:
	qb = Fn8220(m)
	a = m.M
	if qb != 0 {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = k3
	k6 = m.G1
	if aO != 0 {
		goto dE
	}
	k7 = 24710
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = k6 + k7
	qc = m.G25
	qd = *(*int32)(unsafe.Add(a, uint32(qc)))
	qe = m.Env.PyErr_Format(m, qd, k6+49421, b+176)
	a = m.M
dD:
	aa = ak
	ab = aO
	ac = a9
	ad = 1629
	ae = 0
	goto d
aY:
	is = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < is {
		goto aZ
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = it
	if it != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aZ:
	if ir == 0 {
		goto dG
	}
	cA = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if cA != 0 {
		goto dH
	}
	g = k
	h = n
	i = 1632
	goto a
dI:
	g = a8
	h = aN
	i = 1628
	goto a
dr:
	gZ = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[482])))
	dj = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[499])))
	nJ = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	bE = m.Env.X_PyDict_GetItem_KnownHash(m, nI, dj, nJ)
	a = m.M
	if bE == 0 {
		goto dJ
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < g0 {
		aj = bE
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = g0 + 1
	aj = bE
a0:
	nN = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	nO = m.G43
	if nN == nO {
		goto dK
	}
	bF = aj
	g7 = b + 312
	a7 = 0
	g8 = -2147483647
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = a7
	r = Fn7958(m, bF, g7, g8)
	a = m.M
	if a7 == 0 {
		goto K
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < g9 {
		goto K
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = ha
	if ha != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
K:
	hb = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < hb {
		goto a1
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = hc
	if hc != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
a1:
	if r == 0 {
		goto I
	}
	hd = *(*int32)(unsafe.Add(a, uint32(r)+4))
	nP = m.G21
	if hd == nP {
		goto dM
	}
	nQ = m.G20
	if hd != nQ {
		goto dN
	}
	he = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if he != 2 {
		bG = he
		goto a2
	}
	hf = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(hf)))
	hg = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < hg {
		hh = hf
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = hg + 1
	nR = *(*int32)(unsafe.Add(a, uint32(r)+12))
	hh = nR
dO:
	dm = *(*int32)(unsafe.Add(a, uint32(hh)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(dm)))
	if hi <= 1073741823 {
		hp = cw
		hq = hi
		dp = dm
		goto a3
	}
	bH = cw
	bI = dm
a4:
	hr = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hr {
		aN = bH
		a8 = bI
		goto t
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hs
	if hs == 0 {
		hx = bH
		hy = bI
		hz = r
		goto a5
	}
	aN = bH
	a8 = bI
t:
	Fn7932(m, c)
	a = m.M
	hA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hA {
		goto a6
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hB
	if hB != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a6:
	n2 = Fn8211(m, d, aN)
	a = m.M
	if n2 == -1 {
		goto dI
	}
	ak = a8
	a9 = aN
	goto ds
dJ:
	g1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g1 == 0 {
		goto dP
	}
	nK = m.G11
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	nM = m.Env.PyErr_GivenExceptionMatches(m, g1, nL)
	a = m.M
	if nM == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dP:
	g2 = Fn7969(m, dj)
	a = m.M
	if g2 == 0 {
		goto I
	}
	aj = g2
	goto a0
dK:
	dk = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	g3 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < g3 {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = g3 + 1
dQ:
	g4 = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < g4 {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = g4 + 1
dR:
	g5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < g5 {
		goto a7
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = g6
	if g6 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
a7:
	bF = dk
	g7 = b + 308
	a7 = dl
	g8 = 2
	goto dL
a5:
	m.Env.X_Py_Dealloc(m, hz)
	a = m.M
	aN = hx
	a8 = hy
	goto t
dS:
	ht = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ht {
		goto a8
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hu
	if hu != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
a8:
	nZ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(nZ)+112))
	aM = m.T0[dq].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	if aM != 0 {
		goto dT
	}
	k8 = 0
	goto aU
a9:
	aw = l
	ax = 0
	ay = r
	az = c
	aA = 1627
	goto f
dN:
	H = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if H != 0 {
		goto dS
	}
	goto a9
a3:
	*(*int32)(unsafe.Add(a, uint32(dp))) = hq + 1
	bH = hp
	bI = dp
	goto a4
dU:
	cx = *(*int32)(unsafe.Add(a, uint32(r)+16))
	hn = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < hn {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = hn + 1
dV:
	do = *(*int32)(unsafe.Add(a, uint32(r)+20))
	ho = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741824 <= ho {
		bH = cx
		bI = do
		goto a4
	}
	hp = cx
	hq = ho
	dp = do
	goto a3
a2:
	if bG < 3 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 2
	nS = m.G1
	nT = m.G25
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	nV = m.Env.PyErr_Format(m, nU, nS+98363, b+192)
	a = m.M
	goto a9
dM:
	hj = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if hj == 2 {
		goto dU
	}
	bG = hj
	goto a2
dW:
	dn = 0
	hk = 1627
	if !(dn <= bG) {
		aw = l
		ax = dn
		ay = r
		az = c
		aA = hk
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bG
	hl = m.G1
	if bG == 1 {
		goto dX
	}
	hm = 24710
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = hl + hm
	nW = m.G25
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	nY = m.Env.PyErr_Format(m, nX, hl+49421, b+208)
	a = m.M
	aw = l
	ax = dn
	ay = r
	az = c
	aA = hk
	goto f
dX:
	hm = 98896
	goto dY
dT:
	bJ = m.T0[dq].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	if bJ == 0 {
		k8 = 1
		goto aU
	}
	n0 = m.T0[dq].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	n1 = Fn8223(m, n0, 2)
	a = m.M
	if !(0 <= n1) {
		aW = l
		aX = aM
		aY = bJ
		aZ = c
		a0 = 1627
		a1 = H
		goto i
	}
	hv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hv {
		aN = aM
		a8 = bJ
		goto t
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hw
	if hw != 0 {
		aN = aM
		a8 = bJ
		goto t
	}
	hx = aM
	hy = bJ
	hz = H
	goto a5
dt:
	hE = m.Env.PyErr_Occurred(m)
	a = m.M
	if hE == 0 {
		goto dZ
	}
	n5 = m.G11
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	n7 = m.Env.PyErr_GivenExceptionMatches(m, hE, n6)
	a = m.M
	if n7 == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dZ:
	hF = Fn7969(m, dr)
	a = m.M
	if hF == 0 {
		goto H
	}
	al = hF
	goto aN
du:
	ds = *(*int32)(unsafe.Add(a, uint32(al)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(al)+12))
	hG = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < hG {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = hG + 1
d0:
	hH = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < hH {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = hH + 1
d1:
	hI = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hI {
		goto ba
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hJ
	if hJ != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ba:
	ba = dt
	bL = ds
	hK = b + 308
	hL = 2
	goto dv
aS:
	m.Env.X_Py_Dealloc(m, ib)
	a = m.M
	k = ia
	n = ic
	goto s
d2:
	h6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < h6 {
		goto bb
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = h7
	if h7 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bb:
	ok = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(ok)+112))
	aO = m.T0[dy].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	if aO != 0 {
		goto d3
	}
	k3 = 0
	goto aW
bc:
	d2 = 0
	d3 = 1629
	goto J
dx:
	I = m.Env.PyObject_GetIter(m, v)
	a = m.M
	if I != 0 {
		goto d2
	}
	goto bc
aQ:
	*(*int32)(unsafe.Add(a, uint32(dx))) = h2 + 1
	bN = dx
	bO = h3
	goto aR
d4:
	cz = *(*int32)(unsafe.Add(a, uint32(v)+16))
	h0 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < h0 {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = h0 + 1
d5:
	dw = *(*int32)(unsafe.Add(a, uint32(v)+20))
	h1 = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741824 <= h1 {
		bN = dw
		bO = cz
		goto aR
	}
	dx = dw
	h2 = h1
	h3 = cz
	goto aQ
aP:
	if bM < 3 {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 2
	od = m.G1
	oe = m.G25
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	og = m.Env.PyErr_Format(m, of, od+98363, b+144)
	a = m.M
	goto bc
dw:
	hW = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if hW == 2 {
		goto d4
	}
	bM = hW
	goto aP
d6:
	dv = 0
	hX = 1629
	if bM < dv {
		d2 = dv
		d3 = hX
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bM
	hY = m.G1
	if bM == 1 {
		goto d7
	}
	hZ = 24710
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hY + hZ
	oh = m.G25
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	oj = m.Env.PyErr_Format(m, oi, hY+49421, b+160)
	a = m.M
	d2 = dv
	d3 = hX
	goto J
d7:
	hZ = 98896
	goto d8
d3:
	bP = m.T0[dy].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	if bP == 0 {
		k3 = 1
		goto aW
	}
	ol = m.T0[dy].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	om = Fn8223(m, ol, 2)
	a = m.M
	if !(0 <= om) {
		aW = ak
		aX = aO
		aY = bP
		aZ = a9
		a0 = 1629
		a1 = I
		goto i
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < h8 {
		k = bP
		n = aO
		goto s
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = h9
	if h9 != 0 {
		k = bP
		n = aO
		goto s
	}
	ia = bP
	ib = I
	ic = aO
	goto aS
dz:
	ig = 1631
	oo = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[496])))
	aq = Fn7955(m, op)
	a = m.M
	if aq == 0 {
		g = k
		h = n
		i = ig
		goto a
	}
	oq = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	or = m.G43
	if oq == or {
		goto d9
	}
	bQ = aq
	il = b + 312
	dB = 0
	im = -2147483646
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = dB
	R = Fn7958(m, bQ, il, im)
	a = m.M
	Fn7932(m, dB)
	a = m.M
	in = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < in {
		goto bd
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = io
	if io != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
bd:
	if R == 0 {
		g = k
		h = n
		i = ig
		goto a
	}
	os = m.G31
	if R == os {
		goto be
	}
	ot = m.G30
	if R == ot {
		goto be
	}
	ou = m.G5
	if R != ou {
		goto eb
	}
be:
	ov = m.G31
	ir = base.B2i32(R == ov)
	goto aY
d9:
	dz = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	ih = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < ih {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = ih + 1
ec:
	ii = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < ii {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = ii + 1
ed:
	ij = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ij {
		goto bf
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ik
	if ik != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bf:
	bQ = dz
	il = b + 308
	dB = dA
	im = 3
	goto ea
eb:
	ip = 0
	iq = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	if ip <= iq {
		ir = iq
		goto aY
	}
	b6 = k
	b7 = 0
	b8 = R
	b9 = n
	ca = 1631
	cb = ip
	goto p
dG:
	dC = 0
	aP = Fn8133(m, k, dC, dC)
	a = m.M
	if aP != 0 {
		goto ee
	}
	g = k
	h = n
	i = 1633
	goto a
dH:
	iu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iu {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = iu + 1
ef:
	*(*int32)(unsafe.Add(a, uint32(cA)+16)) = d
	iv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < iv {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = iv + 1
eg:
	*(*int32)(unsafe.Add(a, uint32(cA)+20)) = k
	a2 = k
	am = n
	a3 = cA
	goto h
ee:
	iw = 1633
	ow = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[497])))
	bb = Fn7955(m, ox)
	a = m.M
	if bb == 0 {
		aw = k
		ax = dC
		ay = aP
		az = n
		aA = iw
		goto f
	}
	ix = 0
	iy = m.Env.PySequence_Contains(m, bb, aP)
	a = m.M
	if !(ix <= iy) {
		T = k
		U = bb
		V = ix
		W = aP
		X = n
		Y = iw
		Z = 0
		goto e
	}
	iz = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < iz {
		goto bg
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = iA
	if iA != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bg:
	iB = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < iB {
		goto bh
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = iC
	if iC != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bh:
	if iy != 1 {
		j = k
		e = n
		goto eh
	}
	iD = 1634
	oy = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[499])))
	ar = Fn7955(m, oz)
	a = m.M
	if ar == 0 {
		g = k
		h = n
		i = iD
		goto a
	}
	oA = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	oB = m.G43
	if oA == oB {
		goto ei
	}
	iI = b + 312
	dF = 0
	bR = ar
	iJ = -2147483647
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = dF
	p = Fn7958(m, bR, iI, iJ)
	a = m.M
	Fn7932(m, dF)
	a = m.M
	iK = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < iK {
		goto bi
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = iL
	if iL != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
bi:
	if p == 0 {
		g = k
		h = n
		i = iD
		goto a
	}
	iM = *(*int32)(unsafe.Add(a, uint32(p)+4))
	oC = m.G21
	if iM == oC {
		goto ek
	}
	oD = m.G20
	if iM != oD {
		goto el
	}
	iN = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if iN != 2 {
		bS = iN
		goto bj
	}
	iO = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(iO)))
	iP = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < iP {
		iQ = iO
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = iP + 1
	oE = *(*int32)(unsafe.Add(a, uint32(p)+12))
	iQ = oE
em:
	dG = *(*int32)(unsafe.Add(a, uint32(iQ)+4))
	iR = *(*int32)(unsafe.Add(a, uint32(dG)))
	if iR <= 1073741823 {
		iY = iR
		iZ = cB
		dJ = dG
		goto bk
	}
	bT = cB
	bU = dG
bl:
	i0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < i0 {
		aR = bT
		bc = bU
		goto u
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = i1
	if i1 == 0 {
		i7 = p
		i8 = bT
		i9 = bU
		goto bm
	}
	aR = bT
	bc = bU
u:
	ja = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ja {
		goto bn
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jb
	if jb != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bn:
	jc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < jc {
		goto bo
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = jd
	if jd != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bo:
	oP = Fn8211(m, d, aR)
	a = m.M
	if oP == -1 {
		goto en
	}
	j = bc
	e = aR
eh:
	je = 1636
	oQ = m.G1
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[496])))
	as = Fn7955(m, oR)
	a = m.M
	if as == 0 {
		g = j
		h = e
		i = je
		goto a
	}
	oS = *(*int32)(unsafe.Add(a, uint32(as)+4))
	oT = m.G43
	if oS == oT {
		goto eo
	}
	jj = b + 312
	dN = 0
	bW = as
	jk = -2147483646
ep:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = dN
	S = Fn7958(m, bW, jj, jk)
	a = m.M
	Fn7932(m, dN)
	a = m.M
	jl = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < jl {
		goto bp
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = jm
	if jm != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
bp:
	if S == 0 {
		g = j
		h = e
		i = je
		goto a
	}
	oU = m.G31
	if S == oU {
		goto bq
	}
	oV = m.G30
	if S == oV {
		goto bq
	}
	oW = m.G5
	if S != oW {
		goto eq
	}
bq:
	oX = m.G31
	jp = base.B2i32(S == oX)
er:
	jq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jq {
		goto br
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = jr
	if jr != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
br:
	if jp == 0 {
		goto es
	}
	cD = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if cD != 0 {
		goto et
	}
	g = j
	h = e
	i = 1637
	goto a
bs:
	kZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < kZ {
		goto bt
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = k0
	if k0 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bt:
	p7 = Fn8220(m)
	a = m.M
	if p7 != 0 {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = kY
	k1 = m.G1
	if aQ != 0 {
		goto ev
	}
	k2 = 24710
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = k1 + k2
	p8 = m.G25
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	qa = m.Env.PyErr_Format(m, p9, k1+49421, b+128)
	a = m.M
eu:
	aB = k
	aC = 0
	aD = aQ
	aE = n
	aF = 1634
	aG = 0
	goto g
en:
	g = bc
	h = aR
	i = 1635
	goto a
ei:
	dD = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	iE = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < iE {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = iE + 1
ex:
	iF = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < iF {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = iF + 1
ey:
	iG = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < iG {
		goto bu
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = iH
	if iH != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bu:
	iI = b + 308
	dF = dE
	bR = dD
	iJ = 2
	goto ej
bm:
	m.Env.X_Py_Dealloc(m, i7)
	a = m.M
	aR = i8
	bc = i9
	goto u
el:
	J = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if J != 0 {
		goto ez
	}
	cc = k
	cd = p
	ce = n
	cf = 1634
	goto j
bk:
	*(*int32)(unsafe.Add(a, uint32(dJ))) = iY + 1
	bT = iZ
	bU = dJ
	goto bl
eA:
	cC = *(*int32)(unsafe.Add(a, uint32(p)+16))
	iW = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < iW {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = iW + 1
eB:
	dI = *(*int32)(unsafe.Add(a, uint32(p)+20))
	iX = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741824 <= iX {
		bT = cC
		bU = dI
		goto bl
	}
	iY = iX
	iZ = cC
	dJ = dI
	goto bk
bj:
	if bS < 3 {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	oF = m.G1
	oG = m.G25
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	oI = m.Env.PyErr_Format(m, oH, oF+98363, b+96)
	a = m.M
	cc = k
	cd = p
	ce = n
	cf = 1634
	goto j
ek:
	iS = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if iS == 2 {
		goto eA
	}
	bS = iS
	goto bj
eC:
	dH = 0
	iT = 1634
	if bS < dH {
		A = k
		B = p
		C = n
		D = iT
		E = dH
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bS
	iU = m.G1
	if bS == 1 {
		goto eD
	}
	iV = 24710
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = iU + iV
	oJ = m.G25
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	oL = m.Env.PyErr_Format(m, oK, iU+49421, b+112)
	a = m.M
	A = k
	B = p
	C = n
	D = iT
	E = dH
	goto c
eD:
	iV = 98896
	goto eE
ez:
	i2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < i2 {
		goto bv
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = i3
	if i3 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bv:
	oM = *(*int32)(unsafe.Add(a, uint32(J)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(oM)+112))
	aQ = m.T0[dK].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if aQ == 0 {
		kY = 0
		goto bs
	}
	bV = m.T0[dK].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if bV == 0 {
		kY = 1
		goto bs
	}
	i4 = 0
	oN = m.T0[dK].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	oO = Fn8223(m, oN, 2)
	a = m.M
	if !(i4 <= oO) {
		T = k
		U = i4
		V = aQ
		W = bV
		X = n
		Y = 1634
		Z = J
		goto e
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < i5 {
		aR = aQ
		bc = bV
		goto u
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = i6
	if i6 != 0 {
		aR = aQ
		bc = bV
		goto u
	}
	i7 = J
	i8 = aQ
	i9 = bV
	goto bm
eo:
	dL = *(*int32)(unsafe.Add(a, uint32(as)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(as)+12))
	jf = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < jf {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = jf + 1
eF:
	jg = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < jg {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = jg + 1
eG:
	jh = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < jh {
		goto bw
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ji
	if ji != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bw:
	jj = b + 308
	dN = dM
	bW = dL
	jk = 3
	goto ep
eq:
	jn = 0
	jo = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	if jn <= jo {
		jp = jo
		goto er
	}
	aa = j
	ab = S
	ac = e
	ad = 1636
	ae = jn
	goto d
es:
	dO = 0
	u = Fn8133(m, j, dO, dO)
	a = m.M
	if u != 0 {
		goto eH
	}
	g = j
	h = e
	i = 1638
	goto a
et:
	js = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < js {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = js + 1
eI:
	*(*int32)(unsafe.Add(a, uint32(cD)+16)) = d
	jt = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < jt {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = jt + 1
eJ:
	*(*int32)(unsafe.Add(a, uint32(cD)+20)) = j
	a2 = j
	am = e
	a3 = cD
	goto h
eH:
	oY = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[500])))
	if u == ju {
		cE = dO
		goto L
	}
	oZ = m.G5
	if u != oZ {
		goto eK
	}
	cE = 1
L:
	jD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < jD {
		goto bx
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jE
	if jE != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bx:
	if cE == 0 {
		goto eL
	}
	pc = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[484])))
	at = Fn7955(m, pd)
	a = m.M
	if at != 0 {
		goto eM
	}
	g = j
	h = e
	i = 1639
	goto a
eK:
	o0 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	o1 = m.G17
	if o0 != o1 {
		goto eN
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if o2 != 1 {
		goto eO
	}
	bX = *(*int32)(unsafe.Add(a, uint32(u)+16))
	dP = bX & 32
	jv = int32(uint32(bX)>>2) & 7
	if jv == 1 {
		goto eP
	}
	if jv != 2 {
		goto eQ
	}
	if dP == 0 {
		goto eR
	}
	if bX&64 != 0 {
		goto eS
	}
	jw = 28
eT:
	o3 = int32(*(*uint16)(unsafe.Add(a, uint32(u+jw))))
	bY = o3
v:
	if bY == 93 {
		jA = 2
		goto eU
	}
eO:
	jA = 3
eU:
	cE = base.B2i32(3 == jA)
	goto L
eN:
	jB = 0
	pb = m.Env.PyObject_RichCompare(m, u, ju, int32(3))
	a = m.M
	jC = Fn8148(m, pb)
	a = m.M
	if jB <= jC {
		cE = jC
		goto L
	}
	aa = j
	ab = u
	ac = e
	ad = 1638
	ae = jB
	goto d
eQ:
	if dP == 0 {
		goto eV
	}
	if bX&64 != 0 {
		goto eW
	}
	jy = 28
eX:
	jz = u + jy
eY:
	pa = *(*int32)(unsafe.Add(a, uint32(jz)))
	bY = pa
	goto v
eR:
	o7 = *(*int32)(unsafe.Add(a, uint32(u)+28))
	o8 = int32(*(*uint16)(unsafe.Add(a, uint32(o7))))
	bY = o8
	goto v
eP:
	if dP == 0 {
		goto eZ
	}
	if bX&64 != 0 {
		goto e0
	}
	jx = 28
e1:
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(u+jx))))
	bY = o4
	goto v
eS:
	jw = 20
	goto eT
eZ:
	o5 = *(*int32)(unsafe.Add(a, uint32(u)+28))
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(o5))))
	bY = o6
	goto v
e0:
	jx = 20
	goto e1
eV:
	o9 = *(*int32)(unsafe.Add(a, uint32(u)+28))
	jz = o9
	goto eY
eW:
	jy = 20
	goto eX
eL:
	pt = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[494])))
	bd = Fn7955(m, pu)
	a = m.M
	if bd != 0 {
		goto e2
	}
	g = j
	h = e
	i = 1641
	goto a
eM:
	pe = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[488])))
	pf = *(*int32)(unsafe.Add(a, uint32(at)+4))
	jG = *(*int32)(unsafe.Add(a, uint32(pf)+72))
	if jG == 0 {
		goto e3
	}
	pg = m.T0[jG].(func(*base.Module, int32, int32) int32)(m, at, jF)
	a = m.M
	N = pg
e4:
	if N != 0 {
		goto e5
	}
	aw = j
	ax = 0
	ay = at
	az = e
	aA = 1639
	goto f
e3:
	ph = m.Env.PyObject_GetAttr(m, at, jF)
	a = m.M
	N = ph
	goto e4
e5:
	jH = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jH {
		goto by
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = jI
	if jI != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
by:
	pi = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[501])))
	jJ = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < jJ {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = jJ + 1
e6:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cF
	pj = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[492])))
	au = m.Env.PyObject_VectorcallMethod(m, pk, b+308, int32(-2147483646), int32(0))
	a = m.M
	Fn7932(m, cF)
	a = m.M
	if au == 0 {
		bh = j
		bi = e
		bj = 1640
		bk = N
		goto m
	}
	jK = *(*int32)(unsafe.Add(a, uint32(au)+4))
	pl = m.G17
	if jK == pl {
		goto e7
	}
	pm = m.G5
	if au != pm {
		jL = m.G1
		pn = *(*int32)(unsafe.Add(a, uint32(jK)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = jL + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+84)) = pn
		po = m.G10
		pp = *(*int32)(unsafe.Add(a, uint32(po)))
		pq = m.Env.PyErr_Format(m, pp, jL+24481, b+80)
		a = m.M
		b6 = j
		b7 = 0
		b8 = au
		b9 = e
		ca = 1640
		cb = N
		goto p
	}
e7:
	pr = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ps = m.G43
	if pr == ps {
		goto e8
	}
	jQ = b + 312
	jR = -2147483647
	dS = 0
	bZ = N
e9:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = dS
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = au
	b0 = Fn7958(m, bZ, jQ, jR)
	a = m.M
	Fn7932(m, dS)
	a = m.M
	jS = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < jS {
		goto bz
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = jT
	if jT != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bz:
	jU = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < jU {
		goto bA
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = jV
	if jV != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
bA:
	cG = 1639
	if b0 == 0 {
		g = j
		h = e
		i = cG
		goto a
	}
	jW = 0
	Fn8001(m, b0, jW, jW)
	a = m.M
	jX = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < jX {
		g = j
		h = e
		i = cG
		goto a
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = jY
	if jY != 0 {
		g = j
		h = e
		i = cG
		goto a
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	g = j
	h = e
	i = cG
	goto a
e8:
	dQ = *(*int32)(unsafe.Add(a, uint32(N)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(N)+12))
	jM = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < jM {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = jM + 1
fa:
	jN = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < jN {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = jN + 1
fb:
	jO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < jO {
		goto bB
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = jP
	if jP != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bB:
	jQ = b + 308
	jR = 2
	dS = dR
	bZ = dQ
	goto e9
e2:
	jZ = 0
	pv = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[502])))
	be = Fn7965(m, bd, pw, jZ)
	a = m.M
	if be == 0 {
		A = j
		B = bd
		C = e
		D = 1641
		E = jZ
		goto c
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < j0 {
		goto bC
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = j1
	if j1 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bC:
	px = Fn8211(m, d, be)
	a = m.M
	if px == -1 {
		bh = j
		bi = e
		bj = 1641
		bk = be
		goto m
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < j2 {
		goto bD
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = j3
	if j3 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bD:
	j4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+56))
	if j5 == 0 {
		goto fc
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)+4))
	if j6 != 0 {
		goto fd
	}
fc:
	py = *(*int32)(unsafe.Add(a, uint32(j4)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = py
	pz = m.G1
	pA = m.G10
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	pC = m.Env.PyErr_Format(m, pB, pz+67404, b+16)
	a = m.M
	g = j
	h = e
	i = 1642
	goto a
fd:
	pD = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[493])))
	o = m.T0[j6].(func(*base.Module, int32, int32) int32)(m, j, pE)
	a = m.M
	if o == 0 {
		g = j
		h = e
		i = 1642
		goto a
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < j7 {
		goto bE
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = j8
	if j8 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bE:
	pF = m.G31
	if o == pF {
		goto bF
	}
	pG = m.G30
	if o == pG {
		goto bF
	}
	pH = m.G5
	if o != pH {
		goto fe
	}
bF:
	pI = m.G31
	ka = base.B2i32(o == pI)
ff:
	if ka != 0 {
		goto fg
	}
	aV = o
	cJ = e
bG:
	cK = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if cK != 0 {
		goto fh
	}
	g = aV
	h = cJ
	i = 1646
	goto a
bH:
	g = o
	h = e
	i = 1643
	goto a
fe:
	j9 = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if j9 < 0 {
		goto bH
	}
	ka = j9
	goto ff
bI:
	kU = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < kU {
		goto bJ
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = kV
	if kV != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bJ:
	p3 = Fn8220(m)
	a = m.M
	if p3 != 0 {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kT
	kW = m.G1
	if aT != 0 {
		goto fj
	}
	kX = 24710
fk:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kW + kX
	p4 = m.G25
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	p6 = m.Env.PyErr_Format(m, p5, kW+49421, b+64)
	a = m.M
fi:
	b6 = o
	b7 = 0
	b8 = aT
	b9 = e
	ca = 1644
	cb = 0
	goto p
fl:
	g = bg
	h = aU
	i = 1645
	goto a
fg:
	dT = 0
	aS = Fn8133(m, o, dT, dT)
	a = m.M
	if aS == dT {
		goto bH
	}
	pJ = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[485])))
	bf = Fn7955(m, pK)
	a = m.M
	if bf == 0 {
		bh = o
		bi = e
		bj = 1643
		bk = aS
		goto m
	}
	kb = m.Env.PySequence_Contains(m, bf, aS)
	a = m.M
	if !(0 <= kb) {
		A = o
		B = bf
		C = e
		D = 1643
		E = aS
		goto c
	}
	kc = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < kc {
		goto bK
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = kd
	if kd != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bK:
	ke = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ke {
		goto bL
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = kf
	if kf != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bL:
	if kb != 1 {
		aV = o
		cJ = e
		goto bG
	}
	kg = 1644
	pL = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[486])))
	av = Fn7955(m, pM)
	a = m.M
	if av == 0 {
		g = o
		h = e
		i = kg
		goto a
	}
	pN = *(*int32)(unsafe.Add(a, uint32(av)+4))
	pO = m.G43
	if pN == pO {
		goto fm
	}
	b1 = av
	kl = b + 312
	dW = 0
	km = -2147483647
fn:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = dW
	s = Fn7958(m, b1, kl, km)
	a = m.M
	Fn7932(m, dW)
	a = m.M
	kn = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < kn {
		goto bM
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = ko
	if ko != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
bM:
	if s != 0 {
		goto fo
	}
	g = o
	h = e
	i = kg
	goto a
fm:
	dU = *(*int32)(unsafe.Add(a, uint32(av)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(av)+12))
	kh = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < kh {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = kh + 1
fp:
	ki = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < ki {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = ki + 1
fq:
	kj = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < kj {
		goto bN
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = kk
	if kk != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bN:
	b1 = dU
	kl = b + 308
	dW = dV
	km = 2
	goto fn
fo:
	kp = *(*int32)(unsafe.Add(a, uint32(s)+4))
	pP = m.G21
	if kp == pP {
		goto fr
	}
	pQ = m.G20
	if kp != pQ {
		goto fs
	}
	kq = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if kq != 2 {
		b2 = kq
		goto bO
	}
	kr = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(kr)))
	ks = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < ks {
		kt = kr
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = ks + 1
	pR = *(*int32)(unsafe.Add(a, uint32(s)+12))
	kt = pR
ft:
	dX = *(*int32)(unsafe.Add(a, uint32(kt)+4))
	ku = *(*int32)(unsafe.Add(a, uint32(dX)))
	if ku <= 1073741823 {
		kB = ku
		kC = cH
		d0 = dX
		goto bP
	}
	b3 = cH
	b4 = dX
bQ:
	kD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < kD {
		aU = b3
		bg = b4
		goto w
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = kE
	if kE == 0 {
		kK = s
		kL = b3
		kM = b4
		goto bR
	}
	aU = b3
	bg = b4
w:
	kN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < kN {
		goto bS
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = kO
	if kO != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bS:
	kP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < kP {
		goto bT
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = kQ
	if kQ != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bT:
	p2 = Fn8211(m, d, aU)
	a = m.M
	if p2 == -1 {
		goto fl
	}
	aV = bg
	cJ = aU
	goto bG
bR:
	m.Env.X_Py_Dealloc(m, kK)
	a = m.M
	aU = kL
	bg = kM
	goto w
fu:
	kF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < kF {
		goto bU
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = kG
	if kG != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bU:
	pZ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(pZ)+112))
	aT = m.T0[d1].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	if aT != 0 {
		goto fv
	}
	kT = 0
	goto bI
bV:
	A = o
	B = s
	C = e
	D = 1644
	E = 0
	goto c
fs:
	K = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if K != 0 {
		goto fu
	}
	goto bV
bP:
	*(*int32)(unsafe.Add(a, uint32(d0))) = kB + 1
	b3 = kC
	b4 = d0
	goto bQ
fw:
	cI = *(*int32)(unsafe.Add(a, uint32(s)+16))
	kz = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < kz {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = kz + 1
fx:
	dZ = *(*int32)(unsafe.Add(a, uint32(s)+20))
	kA = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741824 <= kA {
		b3 = cI
		b4 = dZ
		goto bQ
	}
	kB = kA
	kC = cI
	d0 = dZ
	goto bP
bO:
	if b2 < 3 {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	pS = m.G1
	pT = m.G25
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	pV = m.Env.PyErr_Format(m, pU, pS+98363, b+32)
	a = m.M
	goto bV
fr:
	kv = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if kv == 2 {
		goto fw
	}
	b2 = kv
	goto bO
fy:
	dY = 0
	kw = 1644
	if !(dY <= b2) {
		A = o
		B = s
		C = e
		D = kw
		E = dY
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b2
	kx = m.G1
	if b2 == 1 {
		goto fz
	}
	ky = 24710
fA:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kx + ky
	pW = m.G25
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	pY = m.Env.PyErr_Format(m, pX, kx+49421, b+48)
	a = m.M
	A = o
	B = s
	C = e
	D = kw
	E = dY
	goto c
fz:
	ky = 98896
	goto fA
fv:
	b5 = m.T0[d1].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	if b5 == 0 {
		kT = 1
		goto bI
	}
	kH = 0
	p0 = m.T0[d1].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	p1 = Fn8223(m, p0, 2)
	a = m.M
	if !(kH <= p1) {
		T = o
		U = kH
		V = K
		W = aT
		X = e
		Y = 1644
		Z = b5
		goto e
	}
	kI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < kI {
		aU = aT
		bg = b5
		goto w
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = kJ
	if kJ != 0 {
		aU = aT
		bg = b5
		goto w
	}
	kK = K
	kL = aT
	kM = b5
	goto bR
fh:
	kR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kR {
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = kR + 1
fB:
	*(*int32)(unsafe.Add(a, uint32(cK)+16)) = d
	kS = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < kS {
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = kS + 1
fC:
	*(*int32)(unsafe.Add(a, uint32(cK)+20)) = aV
	a2 = aV
	am = cJ
	a3 = cK
	goto h
fj:
	kX = 98896
	goto fk
ev:
	k2 = 98896
	goto ew
dE:
	k7 = 98896
	goto dF
dB:
	lc = 98896
	goto dC
b3:
	ll = 98896
	goto b4
}
