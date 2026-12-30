//go:build !arm64 && !amd64

package p29

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p28"
	"unsafe"
)

func Fn981(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn10437(m *base.Module, l0 int32) int32 {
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
	Fn10459(m, cZ+26625, l, cZ+1804)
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
	m.Env.PyErr_SetString(m, j3, j1+120170)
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
	c6 = m.Env.PyImport_AddModuleRef(m, c5+24715)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[2]))) = c6
	if c6 == 0 {
		k = cb
		l = 1
		goto b
	}
	c7 = m.G1
	c8 = m.Env.PyImport_AddModuleRef(m, c7+78811)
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
	j6 = m.Env.PyObject_SetAttrString(m, j4, cc+104650, j5)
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
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = ce + 26630
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = ce + 61061
	db = n + 48
	j8 = m.Env.PyOS_snprintf(m, db, int32(200), ce+91543, n+da)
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
	dh = m.Env.PyBytes_FromStringAndSize(m, dg+123923, df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[5]))) = dh
	if dh == 0 {
		k = df
		l = 1
		goto b
	}
	di = 0
	dj = m.G1
	dk = m.Env.PyUnicode_FromStringAndSize(m, dj+123923, di)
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
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(kb+495728+ch))))
	aV = dm
	bN = kc | 65280
	aF = ch + 1
a9:
	if bN&1 == 0 {
		goto ba
	}
	kd = m.G1
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(kd+495728+aF))))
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
	kj = int32(*(*uint16)(unsafe.Add(a, uint32(ki+495040+bR))))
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
	dp = kf + 495728 + aF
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
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(kg+495728+aF+2))))
	cj = aF + 3
	bO = kh
	ck = a7<<7&16256 + ci
	goto r
bd:
	rf = m.G1
	rg = m.G6
	rh = *(*int32)(unsafe.Add(a, uint32(rg)))
	m.Env.PyErr_SetString(m, rh, rf+89834)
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
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(dx+495632+bU+84))))
	dz = m.Env.PyBytes_FromStringAndSize(m, a6+cp, dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dx+976356+bU+916))) = dz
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
	*(*int32)(unsafe.Add(a, uint32(kl+976356+bR+248))) = bT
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
	kn = *(*int32)(unsafe.Add(a, uint32(km+976356+cs)))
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
	dM = Fn10438(m, 0, dL+833520, a8)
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
	dS = Fn10438(m, dP, dQ+833608, dR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[10]))) = dS
	if dS == dR {
		goto bs
	}
	dT = m.G1
	dU = 0
	dV = Fn10438(m, dU, dT+833628, dU)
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
	kH = m.Env.PyDict_GetItemString(m, cv, kG+26630)
	a = m.M
	if kH != 0 {
		goto bv
	}
	dW = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[0])))
	kJ = m.Env.PyDict_SetItemString(m, cv, dW+26630, kI)
	a = m.M
	if kJ < 0 {
		goto d
	}
bv:
	kK = Fn10439(m)
	a = m.M
	if kK < 0 {
		goto d
	}
	kL = Fn10440(m)
	a = m.M
	if kL < 0 {
		goto d
	}
	kM = Fn10441(m)
	a = m.M
	if kM < 0 {
		goto d
	}
	kN = Fn10442(m)
	a = m.M
	if kN < 0 {
		goto d
	}
	kO = Fn10443(m)
	a = m.M
	if kO < 0 {
		goto d
	}
	kP = Fn10444(m)
	a = m.M
	if kP < 0 {
		goto d
	}
	kQ = Fn10445(m)
	a = m.M
	if kQ < 0 {
		goto d
	}
	kR = Fn10446(m)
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
	aW = Fn10447(m, kX, bW, bW, bW, bW)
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
	aX = Fn10447(m, k2, a9, a9, a9, a9)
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
	aH = Fn10447(m, k7, n+48, 1, cx, cx)
	a = m.M
	if aH == 0 {
		k = 1
		l = 12
		goto b
	}
	d5 = 12
	k8 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[19])))
	aY = Fn10448(m, aH, d6)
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
	aI = Fn10447(m, ld, n+48, ec, le, ec)
	a = m.M
	if aI == 0 {
		k = 1
		l = 14
		goto b
	}
	ed = 14
	lf = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[21])))
	aZ = Fn10448(m, aI, ee)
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
	aJ = Fn10447(m, lk, n+48, ek, ll, ek)
	a = m.M
	if aJ == 0 {
		k = 1
		l = 15
		goto b
	}
	el = 15
	lm = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[24])))
	a0 = Fn10448(m, aJ, em)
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
	J = Fn10449(m, z)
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
	W = Fn10450(m, J)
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
	Z = Fn10451(m, W, J, eu, eu, ls, lt)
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
	lv = m.Env.PyDict_SetItemString(m, Z, lu+104743, z)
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
	aK = Fn10452(m, W, lx, J, Z)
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
	K = Fn10449(m, A)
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
	X = Fn10450(m, K)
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
	aa = Fn10451(m, X, K, eM, eM, lE, lF)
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
	lH = m.Env.PyDict_SetItemString(m, aa, lG+104743, A)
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
	aL = Fn10452(m, X, lJ, K, aa)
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
	L = Fn10449(m, B)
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
	Y = Fn10450(m, L)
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
	ab = Fn10451(m, Y, L, e7, e7, lQ, lR)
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
	lT = m.Env.PyDict_SetItemString(m, ab, lS+104743, B)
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
	aM = Fn10452(m, Y, lV, L, ab)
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
	ae = Fn10453(m, l2)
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
	i = Fn10449(m, C)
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
	j = Fn10450(m, i)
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
	b = Fn10451(m, j, i, fv, fv, l7, l8)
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
	ma = m.Env.PyDict_SetItemString(m, b, l9+104743, C)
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
	ac = Fn10454(m, bb+833120, fz, mb, mc, md, me)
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
	af = Fn10454(m, bc+833136, fG, mm, mn, mo, mp)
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
	ag = Fn10454(m, bd+833152, fM, mw, mx, my, mz)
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
	ah = Fn10454(m, be+833168, fS, mG, mH, mI, mJ)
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
	ai = Fn10454(m, bf+833184, fY, mQ, mR, mS, mT)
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
	aj = Fn10454(m, bg+833200, f4, m0, m1, m2, m3)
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
	ak = Fn10454(m, bh+833216, ga, na, nb, nc, nd)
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
	a1 = Fn10453(m, nl)
	a = m.M
	if a1 == 0 {
		S = 85
		T = j
		U = i
		V = b
		goto e
	}
	aO = Fn10455(m, a1)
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
	al = Fn10454(m, bi+833232, gp, nr, ns, nt, nu)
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
	am = Fn10454(m, bj+833248, gw, nB, nC, nD, nE)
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
	a2 = Fn10454(m, bk+833264, gC, nL, nM, nN, nO)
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
	aP = Fn10456(m, nR, n+52, -2147483647)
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
	an = Fn10454(m, bl+833280, gM, nX, nY, nZ, n0)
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
	ao = Fn10454(m, bm+833296, gT, n7, n8, n9, oa)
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
	ap = Fn10454(m, bn+833312, 8, oh, oi, oj, ok)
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
	aq = Fn10454(m, bo+833328, g6, or, os, ot, ou)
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
	ar = Fn10454(m, bp+833344, 8, oB, oC, oD, oE)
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
	as = Fn10454(m, bq+833360, hj, oL, oM, oN, oO)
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
	at = Fn10454(m, br+833376, hq, oV, oW, oX, oY)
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
	au = Fn10454(m, bs+833392, 8, o5, o6, o7, o8)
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
	ad = Fn10454(m, bt+833408, hD, pf, pg, ph, pi)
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
	aQ = Fn10452(m, j, pr, i, b)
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
	a3 = Fn10453(m, px)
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
	p = Fn10449(m, D)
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
	x = Fn10450(m, p)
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
	o = Fn10451(m, x, p, h2, h2, py, pz)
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
	pB = m.Env.PyDict_SetItemString(m, o, pA+104743, D)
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
	av = Fn10454(m, bu+833424, h6, pC, pD, pE, pF)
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
	H = Fn10454(m, bv+833440, ic, pM, pN, pO, pP)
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
	aw = Fn10453(m, pU)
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
	*(*int32)(unsafe.Add(a, uint32(H)+72)) = p0 + 6477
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
	I = Fn10454(m, bw+833456, io, p6, p7, p8, p9)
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
	ax = Fn10453(m, qe)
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
	*(*int32)(unsafe.Add(a, uint32(I)+72)) = qk + 6478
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
	aR = Fn10452(m, x, qr, p, o)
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
	a4 = Fn10453(m, qx)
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
	y = Fn10449(m, E)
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
	F = Fn10450(m, y)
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
	r = Fn10451(m, F, y, iS, iS, qy, qz)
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
	qB = m.Env.PyDict_SetItemString(m, r, qA+104743, E)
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
	ay = Fn10454(m, bx+833472, iX, qC, qD, qE, qF)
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
	az = Fn10454(m, by+833488, i4, qM, qN, qO, qP)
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
	aA = Fn10454(m, bz+833504, jb, qW, qX, qY, qZ)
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
	aS = Fn10452(m, F, q7, y, r)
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
	m.Env.PyErr_SetString(m, rp, rn+26625)
	a = m.M
	goto g
a4:
	jY = 0
	goto a5
}
func Fn10739(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bd = Fn10641(m, bc, d4, d5)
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
	bf = Fn10641(m, kS, b+4, -2147483647)
	a = m.M
	Fn10623(m, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = be
	bW = 92
	if bf == be {
		aF = be
		aG = bW
		goto d
	}
	bg = 0
	Fn10670(m, bf, bg, bg)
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
	Fn10638(m, ko+48826, a7, ko+1175)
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
	cO = Fn10640(m, cN)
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
	w = Fn10641(m, eA, eB, eC)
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
	y = Fn10641(m, e1, e2, e3)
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
	cT = Fn10640(m, cS)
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
	Fn10623(m, m4)
	a = m.M
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bx
	Fn10623(m, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bx
	m5 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn10623(m, m5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bx
	Fn10623(m, bv)
	a = m.M
	m6 = m.G25
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	m8 = Fn10742(m, aP, m7)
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
	Fn10736(m, aP, nb, nc, nd)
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
	Fn10741(m, aP, b+32, b+28, b+24)
	a = m.M
	mM = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[127])))
	V = Fn10632(m, mN)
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
	bn = Fn10641(m, lA, b+4, -2147483647)
	a = m.M
	Fn10623(m, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bm
	b5 = 104
	if bn == bm {
		aF = bm
		aG = b5
		goto d
	}
	bo = 0
	Fn10670(m, bn, bo, bo)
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
	cW = Fn10640(m, cV)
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
	cZ = Fn10637(m, bl+837616, 8, lp, lq, lr, ls)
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
	fd = Fn10740(m, l1)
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
	c6 = Fn10640(m, c4)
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
	J = Fn10641(m, bq, fP, fO)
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
	c8 = Fn10640(m, c7)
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
	mc = Fn10641(m, bs, gc, gd)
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
	R = Fn10632(m, me)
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
	S = Fn10632(m, mk)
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
	aM = Fn10641(m, gB, gC, gD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aM
	Fn10623(m, db)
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
	T = Fn10632(m, ms)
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
	U = Fn10632(m, my)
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
	Fn10623(m, mL)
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
	W = Fn10632(m, mU)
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
	bu = Fn10641(m, hs, hr, ht)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bu
	Fn10623(m, dh)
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
	Fn10623(m, m1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cm
	m2 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn10623(m, m2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cm
	m3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn10623(m, m3)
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
	Fn10736(m, aP, nf, ng, nh)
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
	Fn10741(m, aw, b+24, b+28, b+32)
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
	Fn10623(m, L)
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
	Fn10623(m, N)
	a = m.M
	nr = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn10623(m, nr)
	a = m.M
	ns = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn10623(m, ns)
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
	X = Fn10632(m, nu)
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
	Fn10736(m, aw, ov, ow, ox)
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
	Fn10623(m, aX)
	a = m.M
	oy = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn10623(m, oy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	oz = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn10623(m, oz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	oA = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn10623(m, oA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	Fn10623(m, aY)
	a = m.M
	Fn10735(m, bJ, b+20, b+16, b+12)
	a = m.M
	Fn10734(m, bJ, b+32, b+28, b+24)
	a = m.M
	oB = m.G5
	if o == oB {
		goto F
	}
	jn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jn
	oC = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[127])))
	ae = Fn10632(m, oD)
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
	af = Fn10632(m, oJ)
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
	oQ = Fn10641(m, bK, jB, jC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = oQ
	oR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn10623(m, oR)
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
	Fn10736(m, bJ, pi, pj, pk)
	a = m.M
	pl = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn10623(m, pl)
	a = m.M
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a2
	pm = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn10623(m, pm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a2
	pn = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn10623(m, pn)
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
	Fn10736(m, aw, nR, nS, nT)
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
	Y = Fn10632(m, nW)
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
	Z = Fn10632(m, n2)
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
	nz = Fn10671(m, bz, aS)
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
	Fn10665(m, aw, bz, by, co)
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
	Fn10638(m, dl+48826, 128, dl+1175)
	a = m.M
	Fn10734(m, aw, b+40, b+44, b+36)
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
	h9 = Fn10743(m, ax, nE)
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
	p = Fn10744(m, k, nG)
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
	nP = m.G75
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	bE = Fn10641(m, nQ, b+4, -2147483648)
	a = m.M
	if bE == 0 {
		jl = cs
		goto a0
	}
	bF = 0
	Fn10670(m, bE, bF, bF)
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
	Fn10665(m, nL, nM, nN, nO)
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
	aT = Fn10641(m, ay, cp, cq)
	a = m.M
	Fn10623(m, bD)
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
	im = Fn10745(m, aT, nK, do)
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
	aV = Fn10641(m, iF, iG, iH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aV
	Fn10623(m, dq)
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
	aa = Fn10632(m, oa)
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
	ab = Fn10632(m, og)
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
	ad = Fn10632(m, om)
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
	bI = Fn10641(m, bH, i7, i8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bI
	ot = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn10623(m, ot)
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
	Fn10736(m, bJ, pc, pd, pe)
	a = m.M
	pf = *(*int32)(unsafe.Add(a, uint32(b)+32))
	pg = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ph = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn10665(m, bJ, pf, pg, ph)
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
	ag = Fn10632(m, oT)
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
	ah = Fn10632(m, oZ)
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
	ai = Fn10632(m, o5)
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
	bN = Fn10641(m, bM, jZ, j0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bN
	Fn10623(m, dx)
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
func Fn13386(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn13203(m, kw+14348, ch, kw+2568)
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
	kJ = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[150])))
	cn = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[151])))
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
	K = Fn13193(m, aZ, dC, dD)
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
	dJ = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[152])))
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
	dO = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[153])))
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
	a1 = Fn13193(m, a0, dX, dY)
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
	Fn13203(m, jN+14348, ab, jN+2568)
	a = m.M
	Fn13334(m, a2, b+20, b+24, b+28)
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
	Fn13227(m, oo, aU, aV, aW)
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
	co = Fn13206(m, cn)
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
	jh = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[154])))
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
	n0 = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[150])))
	dj = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[155])))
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
	jn = Fn13350(m, t, as)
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
	i7 = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[156])))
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
	de = Fn13193(m, bn, iS, iR)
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
	eC = Fn13350(m, l2, a4)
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
	k8 = Fn13226(m, er, k7)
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
	k9 = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[150])))
	cB = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[157])))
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
	cC = Fn13206(m, cB)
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
	lf = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[150])))
	cD = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[158])))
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
	lk = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[150])))
	cF = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[159])))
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
	eP = Fn13350(m, l2, a7)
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
	cE = Fn13206(m, cD)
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
	cG = Fn13206(m, cF)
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
	bI = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[160])))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[161])))
	if eU < 1 {
		goto a6
	}
	lq = *(*int32)(unsafe.Add(a, uint32(bI)+16))
	if lq != 16 {
		goto a6
	}
	eV = m.G1
	eW = eU + -1
	*(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[161]))) = eW
	a8 = *(*int32)(unsafe.Add(a, uint32(eV+997524+eW<<2)+1768))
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
	lu = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[162])))
	lv = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[163])))
	lw = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[164])))
	lx = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[165])))
	ly = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[166])))
	N = Fn13352(m, lu, lt+8089, lv, aj, lw, lx, ly)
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
	m.Env.PyErr_SetString(m, lD, lB+61832)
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
	dc = Fn13193(m, bm, iG, iF)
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
	lP = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[150])))
	cK = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[158])))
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
	db = Fn13193(m, bl, iv, iu)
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
	lK = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[150])))
	cI = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[158])))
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
	lF = Fn13219(m, N, lE, b+36)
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
	Fn13203(m, e4+32400, bJ, e4+2568)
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
	cJ = Fn13206(m, cI)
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
	lU = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[150])))
	cM = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[167])))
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
	e = Fn13193(m, be, fB, fA)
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
	cL = Fn13206(m, cK)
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
	fO = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[156])))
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
	fV = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[168])))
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
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[169])))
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
	gS = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[170])))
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
	cN = Fn13206(m, cM)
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
	l8 = m.Env.Py_EnterRecursiveCall(m, l7+19374)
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
	m.Env.PyErr_SetString(m, mc, ma+55649)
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
	gh = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[171])))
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
	mr = Fn13226(m, ge, mq)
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
	bO = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[172])))
	if bO == 0 {
		goto dQ
	}
	mx = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[173])))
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
	bR = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	gq = b + 40
	cZ = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	mL = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[175])))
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
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[172])))
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(gk)+uint32(_consts[173]))))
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
	mB = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[174])))
	if mB != 0 {
		goto ac
	}
	mC = m.G1
	mD = Fn13373(m, mC+997700)
	a = m.M
	if mD < 0 {
		goto bu
	}
	mE = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[172])))
	if mF == 0 {
		goto ac
	}
	mG = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[173])))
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
	mR = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[150])))
	c1 = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[158])))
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
	c3 = Fn13193(m, bh, gG, gF)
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
	Fn13174(m, gO)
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
	c2 = Fn13206(m, c1)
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
	gV = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[152])))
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
	g0 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[153])))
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
	bj = Fn13193(m, bi, g9, ha)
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
	ho = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[176])))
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
	nh = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[177])))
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
	hF = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[156])))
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
	nA = m.Env.Py_EnterRecursiveCall(m, nz+19374)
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
	m.Env.PyErr_SetString(m, nE, nC+55649)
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
	Fn13203(m, hL+14348, 303, hL+2568)
	a = m.M
	Fn13334(m, bW, b+20, b+16, b+24)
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
	Fn13227(m, ny, aJ, aK, aL)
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
	no = m.Env.Py_EnterRecursiveCall(m, nn+19374)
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
	m.Env.PyErr_SetString(m, ns, nq+55649)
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
	nR = m.Env.Py_EnterRecursiveCall(m, nQ+19374)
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
	m.Env.PyErr_SetString(m, nV, nT+55649)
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
	jm = Fn13206(m, dj)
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
	n5 = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[150])))
	dk = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[178])))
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
	ju = Fn13350(m, t, at)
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
	jt = Fn13206(m, dk)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = kk + 37533
	op = m.G27
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	or = m.Env.PyErr_Format(m, oq, kk+11168, b)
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
	oe = m.Env.Py_EnterRecursiveCall(m, od+19374)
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
	m.Env.PyErr_SetString(m, oi, og+55649)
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
func Fn13547(m *base.Module, l0 int32) int32 {
	a := m.M
	var aE, fF, b, fG, bG, fH, fI, fJ, bH, bI, aF, E, bJ, bK, bL, bM int32
	var bN, bO, aX, fK, fL, fM, fN, aY, aZ, bP, fO, a0, fP, a1, fQ, bQ int32
	var a2, bR, bS, a3, bT, bU, a4, o, al, bV, bW, a5, fR, fS, aa, aG int32
	var N, fT, fU, bX, bY, fV, bZ, b0, a6, am, fW, fX, a7, aH, a8, a9 int32
	var aI, aJ, ba, aK, bb, bc, fY, b1, b2, aL, fZ, aM, b3, b4, f0, b5 int32
	var b6, f1, F, b7, f2, b8, f3, b9, f4, ca, f5, cb, f6, cc, f7, cd int32
	var f8, ce, cf, cg, bd, f9, ga, gb, ch, aN, gc, ci, gd, cj, ge, ck int32
	var ab, gf, gg, cl, an, cm, cn, co, cp, gh, gi, cq, gj, gk, gl, gm int32
	var cr, be, gn, gp, gq, gr, cs, bf, gs, gt, ct, cu, gu, gv, bg, gw int32
	var cv, gx, cw, cx, cy, gy, gz, cz, aO, gA, gB, gC, cA, gD, bh, gE int32
	var gF, gG, i, cB, aP, p, cC, cD, cE, O, bi, cF, gH, gI, u, gJ int32
	var gK, cG, cH, gL, gM, P, gN, cI, gO, gP, gQ, cJ, cK, cL, cM, cN int32
	var cO, cP, cQ, cR, aQ, gR, cS, gS, gT, h, cT, ao, gU, gV, gW, gX int32
	var G, gY, gZ, g0, g1, cU, g2, g3, cV, cW, cX, cY, cZ, ap, g4, g5 int32
	var g6, g7, H, g8, g9, ha, hb, c0, hc, hd, c1, c2, c3, c4, c5, aq int32
	var he, hf, hg, hh, I, hi, hj, hk, hl, c6, hm, hn, c7, c8, c9, da int32
	var db, ho, hp, hq, Q, hr, dc, ac, dd, hs, ht, hu, de, df, dg, dh int32
	var di, aR, hv, dj, hw, hx, c, hy, hz, dk, dl, dm, hA, hB, dn, bj int32
	var hC, hD, ad, do, ar, hE, hF, hG, hH, J, hI, hJ, bk, dp, R, dq int32
	var dr, ds, dt, du, hK, hL, hM, dv, hN, hO, dw, dx, dy, dz, hP, hQ int32
	var S, hR, hS, hT, dA, hU, hV, dB, dC, dD, dE, dF, hW, hX, dG, dH int32
	var dI, hY, hZ, dJ, dK, dL, as, h0, h1, h2, h3, T, h4, dM, h5, h6 int32
	var h7, dN, dO, dP, at, h8, h9, ia, ib, K, ic, id, ie, ig, dQ, ih int32
	var ii, dR, dS, dT, dU, dV, ij, ik, il, U, im, dW, k, dX, in, io int32
	var ip, dY, dZ, d0, d1, iq, au, d2, bl, ir, is, av, it, iu, bm, ae int32
	var d3, d4, d5, d6, iv, iw, ix, d7, d8, d9, iy, iz, af, ea, eb, iA int32
	var iB, iC, ec, ed, ee, iD, iE, ag, ef, eg, iF, iG, iH, eh, ei, ej int32
	var ek, j, iI, iJ, ah, el, bn, iK, iL, iM, em, en, iN, iO, ai, eo int32
	var iP, iQ, iR, ep, eq, iS, iT, aj, er, iU, iV, iW, es, et, eu, ev int32
	var iX, iY, iZ, ew, ex, v, ey, i0, i1, V, ez, i2, eA, i3, i4, i5 int32
	var i6, i7, L, eB, eC, eD, i8, i9, ja, eE, bo, jb, eF, eG, eH, bp int32
	var bq, eI, eJ, jc, jd, br, eK, je, jf, jg, eL, eM, eN, bs, jh, eO int32
	var eP, eQ, bt, ji, eR, eS, eT, aw, eU, jj, jk, jl, eV, eW, eX, bu int32
	var ax, jm, jn, jo, jp, W, jq, eY, eZ, jr, js, jt, e0, e1, e2, bv int32
	var ay, ju, jv, jw, jx, X, jy, e3, e4, jz, jA, jB, e5, e6, ak, e7 int32
	var e8, jC, jD, jE, e9, fa, fb, az, aA, fc, bw, jF, fd, fe, ff, bx int32
	var jG, fg, fh, by, r, s, t, q, fi, fj, bz, bA, Y, aB, aC, bB int32
	var fk, fl, fm, fn, fo, jH, jI, jJ, bC, fp, fq, fr, aD, l, n, w int32
	var x, y, d, e, f, g, aS, fs, ft, z, A, B, C, fu, fv, aT int32
	var Z, aU, fw, fx, aV, fy, fz, jK, fA, jL, jM, bD, fB, aW, jN, fC int32
	var fD, jO, jP, jQ, jR, D, jS, jT, fE, bE, bF int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = fO, gN, gY, g8, hi, hr, hI, h4, ic, im, i5, jq, jy
	aE = 0
	fF = m.G0
	b = fF - 288
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	fG = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[179])))
	if bG == aE {
		goto ao
	}
	if bG == l0 {
		bE = b
		bF = aE
		goto r
	}
	fH = m.G1
	fI = m.G6
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	m.Env.PyErr_SetString(m, fJ, fH+121005)
	a = m.M
	bE = b
	bF = -1
r:
	m.G0 = bE + 288
	return bF
ao:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bH {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bH + 1
ap:
	bI = m.G1
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[179]))) = l0
	aF = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[180]))) = aF
	E = 1
	if aF == 0 {
		aD = E
		goto i
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bJ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bJ + 1
aq:
	bK = m.G1
	bL = m.Env.PyImport_AddModuleRef(m, bK+24715)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[181]))) = bL
	if bL == 0 {
		aD = E
		goto i
	}
	bM = m.G1
	bN = m.Env.PyImport_AddModuleRef(m, bM+78811)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[182]))) = bN
	if bN == 0 {
		aD = E
		goto i
	}
	bO = 0
	aX = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[179])))
	fL = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[181])))
	fM = m.Env.PyObject_SetAttrString(m, fK, aX+104650, fL)
	a = m.M
	if fM < bO {
		l = bO
		n = E
		goto b
	}
	fN = m.G7
	aY = *(*int32)(unsafe.Add(a, uint32(fN)))
	if aY&-65536 == 51314688 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = int32(uint32(aY) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+52))) = int32(uint32(aY)>>16) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 64424509443
	aZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aZ + 42787
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aZ + 61061
	bP = b + 80
	fO = m.Env.PyOS_snprintf(m, bP, int32(200), aZ+91543, b+32)
	a = m.M
	a0 = 0
	fP = m.Env.PyErr_WarnEx(m, a0, bP, int32(1))
	a = m.M
	if a0 <= fP {
		goto s
	}
	aB = a0
	aC = 0
j:
	d = aB
	e = aC
	f = 0
	g = 1
a:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aS == 0 {
		goto l
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fs {
		goto l
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ft
	if ft != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
l:
	if e == 0 {
		aT = d
		Z = f
		aU = g
		goto m
	}
	z = d
	A = e
	B = f
	C = g
h:
	fu = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fu {
		aT = z
		Z = B
		aU = C
		goto m
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fv
	if fv != 0 {
		aT = z
		Z = B
		aU = C
		goto m
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	aT = z
	Z = B
	aU = C
m:
	if Z == 0 {
		goto n
	}
	fw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fw {
		goto n
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fx
	if fx != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
n:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aV == 0 {
		goto o
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fy {
		goto o
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fz
	if fz != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
o:
	jK = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[179])))
	if fA == 0 {
		goto ar
	}
	jL = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[180])))
	if aT^1|base.B2i32(jM == 0) != 0 {
		aW = fA
		goto as
	}
	bD = m.G1
	Fn13562(m, bD+42782, aU, bD+2144)
	a = m.M
	fB = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[179])))
	if fB == 0 {
		D = b
		goto e
	}
	aW = fB
as:
	jN = m.G1
	*(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[179]))) = 0
	fC = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fC {
		D = b
		goto e
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fD
	if fD != 0 {
		D = b
		goto e
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	D = b
e:
	jS = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[179])))
	if jT != 0 {
		goto at
	}
	fE = -1
au:
	bE = D
	bF = fE
	goto r
c:
	d = w
	e = x
	f = 0
	g = y
	goto a
b:
	w = l
	x = 0
	y = n
	goto c
i:
	l = 0
	n = aD
	goto b
k:
	l = 0
	n = 1
	goto b
t:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	l = 0
	n = fr
	goto b
av:
	jH = m.G1
	jI = m.G6
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	m.Env.PyErr_SetString(m, jJ, jH+89834)
	a = m.M
	bC = 1
	fp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fp {
		l = 0
		n = bC
		goto b
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fq
	if fq != 0 {
		l = 0
		n = bC
		goto b
	}
	fr = bC
	goto t
u:
	w = 0
	x = fn
	y = fo
	goto c
f:
	bB = 1
	fk = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fk {
		l = 0
		n = bB
		goto b
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fl
	fm = 0
	if fl == fm {
		fr = bB
		goto t
	}
	fn = fm
	fo = bB
	goto u
s:
	a1 = 0
	fQ = m.G1
	bQ = m.Env.PyTuple_New(m, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[183]))) = bQ
	if bQ == a1 {
		l = a1
		n = E
		goto b
	}
	a2 = 0
	bR = m.G1
	bS = m.Env.PyBytes_FromStringAndSize(m, bR+123923, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[184]))) = bS
	if bS == a2 {
		l = a2
		n = E
		goto b
	}
	a3 = 0
	bT = m.G1
	bU = m.Env.PyUnicode_FromStringAndSize(m, bT+123923, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[185]))) = bU
	if bU == a3 {
		l = a3
		n = E
		goto b
	}
	a4 = 0
	o = m.Env.PyBytes_FromStringAndSize(m, a4, int32(1720))
	a = m.M
	if o == a4 {
		l = a4
		n = E
		goto b
	}
	al = o + 16
	bV = 0
	bW = bV
	a5 = bV
aw:
	fR = m.G1
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(fR+618864+a5))))
	aa = bW
	aG = fS | 65280
	N = a5 + 1
ax:
	if aG&1 == 0 {
		goto ay
	}
	fT = m.G1
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(fT+618864+N))))
	*(*uint8)(unsafe.Add(a, uint32(al+aa))) = uint8(fU)
	bX = 1
	aI = aa + bX
	aJ = N + bX
az:
	if 1720 <= uint32(aI) {
		goto aA
	}
	if aG&512 == 0 {
		bW = aI
		a5 = aJ
		goto aw
	}
	aa = aI
	aG = int32(uint32(aG) >> 1)
	N = aJ
	goto ax
aA:
	if aJ != 1233 {
		goto av
	}
	ba = 0
	aK = ba
	bb = ba
	bc = ba
aB:
	fY = m.G1
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(fY+618544+aK))))
	b2 = 0
	aL = m.Env.PyUnicode_DecodeUTF8(m, al+bb, b1, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL
	if aL == b2 {
		aM = aL
		goto v
	}
	if uint32(bc) < 12 {
		aM = aL
		goto v
	}
	m.Env.PyUnicode_InternInPlace(m, b+80)
	a = m.M
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aM = fZ
v:
	if aM != 0 {
		goto aC
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b3 {
		goto k
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b4
	if b4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto k
ay:
	bY = N + 2
	fV = m.G1
	bZ = fV + 618864 + N
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(bZ))))
	a6 = b0 & 255
	am = int32(*(*uint8)(unsafe.Add(a, uint32(bZ+1))))
	if b0 <= -1 {
		goto aD
	}
	a7 = bY
	aH = am
	a8 = a6
w:
	a9 = aH + 3
	if a9 == 0 {
		goto aE
	}
	base.MemoryCopy(m, al+aa, al+(aa-(a8+aH))+-3, a9)
aE:
	aI = a9 + aa
	aJ = a7
	goto az
aD:
	if !(base.I32_extend8_s(am) < 0) {
		a7 = bY
		aH = am & 31
		a8 = am<<2&384 + a6
		goto w
	}
	fW = m.G1
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(fW+618864+N+2))))
	a7 = N + 3
	aH = fX
	a8 = am<<7&16256 + a6
	goto w
aF:
	f1 = m.G1
	F = al + b5
	b7 = m.Env.PyBytes_FromStringAndSize(m, F, int32(90))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[186]))) = b7
	if b7 == 0 {
		goto f
	}
	f2 = m.G1
	b8 = m.Env.PyBytes_FromStringAndSize(m, F+90, int32(43))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[187]))) = b8
	if b8 == 0 {
		goto f
	}
	f3 = m.G1
	b9 = m.Env.PyBytes_FromStringAndSize(m, F+133, int32(29))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[188]))) = b9
	if b9 == 0 {
		goto f
	}
	f4 = m.G1
	ca = m.Env.PyBytes_FromStringAndSize(m, F+162, int32(35))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[189]))) = ca
	if ca == 0 {
		goto f
	}
	f5 = m.G1
	cb = m.Env.PyBytes_FromStringAndSize(m, F+197, int32(29))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[190]))) = cb
	if cb == 0 {
		goto f
	}
	f6 = m.G1
	cc = m.Env.PyBytes_FromStringAndSize(m, F+226, int32(23))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[191]))) = cc
	if cc == 0 {
		goto f
	}
	f7 = m.G1
	cd = m.Env.PyBytes_FromStringAndSize(m, F+249, int32(19))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[192]))) = cd
	if cd == 0 {
		goto f
	}
	f8 = m.G1
	ce = m.Env.PyBytes_FromStringAndSize(m, F+268, int32(90))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[193]))) = ce
	if ce == 0 {
		goto f
	}
	cf = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cf {
		goto x
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cg
	if cg != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	bd = 120
aG:
	f9 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(f9+1000420+bd)))
	gb = m.Env.PyObject_Hash(m, ga)
	a = m.M
	if gb == -1 {
		goto k
	}
	ch = bd + 4
	if ch != 464 {
		bd = ch
		goto aG
	}
	aN = 1
	gc = m.G1
	ci = m.Env.PyLong_FromLong(m, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[194]))) = ci
	if ci == 0 {
		aD = aN
		goto i
	}
	gd = m.G1
	cj = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[195]))) = cj
	if cj == 0 {
		aD = aN
		goto i
	}
	ge = m.G1
	ck = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[196]))) = ck
	ab = 0
	if ck == ab {
		fn = ab
		fo = aN
		goto u
	}
	gf = m.Env.PyErr_Occurred(m)
	a = m.M
	if gf != 0 {
		Y = ab
		goto g
	}
	gg = m.G8
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gg
	cl = 1
	an = m.Env.PyTuple_Pack(m, cl, b+16)
	a = m.M
	if an == 0 {
		goto aH
	}
	cm = m.G1
	cn = Fn13548(m, 0, cm+881488, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[197]))) = cn
	co = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < co {
		cq = cn
		goto aI
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cp
	if cp != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aJ:
	gh = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[197])))
	cq = gi
aI:
	if cq != 0 {
		goto aK
	}
aH:
	gj = m.Env.PyErr_Occurred(m)
	a = m.M
	if gj != 0 {
		aB = cl
		aC = ab
		goto j
	}
aK:
	gk = m.Env.PyErr_Occurred(m)
	a = m.M
	if gk != 0 {
		Y = ab
		goto g
	}
	gl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[198])))
	if gm == 0 {
		goto y
	}
	cr = 0
	be = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[179])))
	gp = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[199])))
	gq = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[200])))
	gr = m.Env.PyObject_SetAttr(m, gn, gp, gq)
	a = m.M
	if cr <= gr {
		goto y
	}
	cs = 1
	d = cs
	e = 0
	f = cr
	g = cs
	goto a
aC:
	f0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(f0+1000420+aK+120))) = aM
	b5 = bb + b1
	b6 = bc + 1
	if b6 != 78 {
		aK = aK + 4
		bb = b5
		bc = b6
		goto aB
	}
	goto aF
g:
	aB = 1
	aC = Y
	goto j
y:
	bf = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bf == 0 {
		Y = ab
		goto g
	}
	gs = m.G1
	gt = m.Env.PyDict_GetItemString(m, bf, gs+42787)
	a = m.M
	if gt != 0 {
		goto aL
	}
	ct = 0
	cu = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[179])))
	gv = m.Env.PyDict_SetItemString(m, bf, cu+42787, gu)
	a = m.M
	if gv < ct {
		Y = ct
		goto g
	}
aL:
	bg = 0
	gw = Fn13549(m)
	a = m.M
	if gw < bg {
		Y = bg
		goto g
	}
	cv = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gx
	cw = 1
	cx = m.Env.PyTuple_FromArray(m, b+80, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[202]))) = cx
	if cx == 0 {
		aB = cw
		aC = bg
		goto j
	}
	cy = 0
	gy = Fn13550(m)
	a = m.M
	if gy < cy {
		Y = cy
		goto g
	}
	gz = m.G1
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[203]))) = cz
	aO = *(*int32)(unsafe.Add(a, uint32(cz)))
	if aO < 1073741824 {
		goto aM
	}
	gA = m.G1
	gB = m.G5
	*(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[204]))) = gB
z:
	bh = 0
	gE = Fn13551(m)
	a = m.M
	if gE < bh {
		Y = bh
		goto g
	}
	gF = m.G11
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gG
	i = m.Env.PyTuple_FromArray(m, b+80, int32(1))
	a = m.M
	if i != 0 {
		goto aN
	}
	w = 1
	x = bh
	y = 4
	goto c
aM:
	gC = m.G1
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[204]))) = cA
	*(*int32)(unsafe.Add(a, uint32(cA))) = aO + 1
	if aO == 1073741823 {
		goto z
	}
	gD = m.G5
	*(*int32)(unsafe.Add(a, uint32(gD))) = aO + 2
	goto z
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	cB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cB {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cB + 1
aO:
	aP = 4
	p = Fn13552(m, i)
	a = m.M
	if p != 0 {
		goto aP
	}
	cC = 0
	r = cC
	s = cC
	t = aP
	q = i
d:
	fi = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fi {
		goto A
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fj
	if fj != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	d = 1
	e = r
	f = s
	g = t
	goto a
p:
	z = 1
	A = bz
	B = 0
	C = bA
	goto h
aP:
	cD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cD {
		goto B
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cE
	if cE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	O = Fn13553(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	if O == 0 {
		r = p
		s = 0
		t = aP
		q = i
		goto d
	}
	bi = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[205])))
	gH = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[206])))
	gI = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[207])))
	u = Fn13554(m, O, p, cF, cF, gH, gI)
	a = m.M
	if u == 0 {
		r = p
		s = 0
		t = aP
		q = i
		goto d
	}
	if p == i {
		goto aQ
	}
	gJ = m.G1
	gK = m.Env.PyDict_SetItemString(m, u, gJ+104743, i)
	a = m.M
	if gK < 0 {
		r = p
		s = u
		t = aP
		q = i
		goto d
	}
aQ:
	cG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cG {
		goto C
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cH
	if cH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	gL = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[205])))
	P = Fn13555(m, O, gM, p, u)
	a = m.M
	if P == 0 {
		d = 1
		e = p
		f = u
		g = 4
		goto a
	}
	gN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	cI = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[180])))
	gP = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[205])))
	gQ = m.Env.PyDict_SetItem(m, gO, gP, P)
	a = m.M
	if !(0 <= gQ) {
		r = p
		s = u
		t = 4
		q = P
		goto d
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cJ {
		goto D
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cK
	if cK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
D:
	cL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cL {
		goto E
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cM
	if cM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
E:
	cN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cN {
		goto F
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cO
	if cO != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
F:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cQ {
		goto G
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cR
	if cR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
G:
	aQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[183])))
	cS = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[208])))
	gS = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[206])))
	gT = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[209])))
	h = Fn13554(m, 0, gR, cS, cS, gS, gT)
	a = m.M
	if h == 0 {
		d = 1
		e = 0
		f = cP
		g = 8
		goto a
	}
	cT = 0
	ao = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[210])))
	gV = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[206])))
	gW = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[180])))
	gX = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[211])))
	G = Fn13556(m, ao+881360, cT, gU, gV, gW, gX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	if G == 0 {
		z = 1
		A = h
		B = cT
		C = 15
		goto h
	}
	gY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	gZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g0 = m.G9
	g1 = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[212])))
	if gZ != g0 {
		goto aR
	}
	g2 = m.Env.PyDict_SetItem(m, h, cU, G)
	a = m.M
	cV = g2
aS:
	cW = 0
	if cW <= cV {
		goto aT
	}
	d = 1
	e = h
	f = cW
	g = 15
	goto a
aR:
	g3 = m.Env.PyObject_SetItem(m, h, cU, G)
	a = m.M
	cV = g3
	goto aS
aT:
	cX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cX {
		goto H
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cY
	if cY != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
H:
	cZ = 0
	ap = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[213])))
	g5 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[206])))
	g6 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[180])))
	g7 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[214])))
	H = Fn13556(m, ap+881376, cZ, g4, g5, g6, g7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	if H == 0 {
		z = 1
		A = h
		B = cZ
		C = 20
		goto h
	}
	g8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	g9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ha = m.G9
	hb = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[215])))
	if g9 != ha {
		goto aU
	}
	hc = m.Env.PyDict_SetItem(m, h, c0, H)
	a = m.M
	c1 = hc
aV:
	c2 = 0
	if c2 <= c1 {
		goto aW
	}
	d = 1
	e = h
	f = c2
	g = 20
	goto a
aU:
	hd = m.Env.PyObject_SetItem(m, h, c0, H)
	a = m.M
	c1 = hd
	goto aV
aW:
	c3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c3 {
		goto I
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c4
	if c4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
I:
	c5 = 0
	aq = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[216])))
	hf = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[206])))
	hg = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[180])))
	hh = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[217])))
	I = Fn13556(m, aq+881392, c5, he, hf, hg, hh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	if I == 0 {
		z = 1
		A = h
		B = c5
		C = 25
		goto h
	}
	hi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	hj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hk = m.G9
	hl = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[218])))
	if hj != hk {
		goto aX
	}
	hm = m.Env.PyDict_SetItem(m, h, c6, I)
	a = m.M
	c7 = hm
aY:
	c8 = 0
	if c8 <= c7 {
		goto aZ
	}
	d = 1
	e = h
	f = c8
	g = 25
	goto a
aX:
	hn = m.Env.PyObject_SetItem(m, h, c6, I)
	a = m.M
	c7 = hn
	goto aY
aZ:
	c9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c9 {
		goto J
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = da
	if da != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
J:
	db = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[183])))
	hp = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[208])))
	hq = m.G8
	Q = Fn13555(m, hq, hp, ho, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	if Q == 0 {
		bz = h
		bA = 8
		goto p
	}
	hr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	dc = 0
	ac = 1
	dd = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[180])))
	ht = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[208])))
	hu = m.Env.PyDict_SetItem(m, hs, ht, Q)
	a = m.M
	if !(dc <= hu) {
		d = ac
		e = h
		f = dc
		g = 8
		goto a
	}
	de = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < de {
		goto K
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = df
	if df != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
K:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dh {
		goto L
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = di
	if di != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	aR = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[183])))
	dj = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[219])))
	hw = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[206])))
	hx = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[220])))
	c = Fn13554(m, 0, hv, dj, dj, hw, hx)
	a = m.M
	if c == 0 {
		d = ac
		e = 0
		f = dg
		g = 32
		goto a
	}
	hy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hz = m.G9
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[183])))
	dm = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[221])))
	if hy != hz {
		goto a0
	}
	hA = m.Env.PyDict_SetItem(m, c, dm, dl)
	a = m.M
	dn = hA
a1:
	bj = 0
	if bj <= dn {
		goto a2
	}
	d = ac
	e = c
	f = bj
	g = 39
	goto a
a0:
	hB = m.Env.PyObject_SetItem(m, c, dm, dl)
	a = m.M
	dn = hB
	goto a1
a2:
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[208])))
	ad = Fn13557(m, hD)
	a = m.M
	if ad == 0 {
		d = ac
		e = c
		f = bj
		g = 41
		goto a
	}
	do = 0
	ar = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[222])))
	hF = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[206])))
	hG = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[180])))
	hH = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[223])))
	J = Fn13556(m, ar+881408, do, hE, hF, hG, hH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	if J == 0 {
		r = c
		s = do
		t = 41
		q = ad
		goto d
	}
	hI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	hJ = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(J)+64)) = bk
	dp = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dp {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dp + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	R = Fn13558(m, ad, b+84, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	dq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dq {
		goto M
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dr
	if dr != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	ds = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ds {
		goto N
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dt
	if dt != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
N:
	du = 41
	if R == 0 {
		w = ac
		x = c
		y = du
		goto c
	}
	hK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hL = m.G9
	hM = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[224])))
	if hK != hL {
		goto a4
	}
	hN = m.Env.PyDict_SetItem(m, c, dv, R)
	a = m.M
	dw = hN
a5:
	dx = 0
	if dw < dx {
		d = ac
		e = c
		f = dx
		g = du
		goto a
	}
	dy = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dy {
		goto O
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dz
	if dz != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
O:
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[199])))
	S = Fn13557(m, hQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	if S != 0 {
		goto a6
	}
	bz = c
	bA = 61
	goto p
a4:
	hO = m.Env.PyObject_SetItem(m, c, dv, R)
	a = m.M
	dw = hO
	goto a5
a6:
	hR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hS = m.G9
	hT = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[225])))
	if hR != hS {
		goto a7
	}
	hU = m.Env.PyDict_SetItem(m, c, dA, S)
	a = m.M
	dB = hU
a8:
	dC = 0
	dD = 1
	if dC <= dB {
		goto a9
	}
	d = dD
	e = c
	f = dC
	g = 61
	goto a
a7:
	hV = m.Env.PyObject_SetItem(m, c, dA, S)
	a = m.M
	dB = hV
	goto a8
a9:
	dE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dE {
		goto P
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dF
	if dF != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	hW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hX = m.G9
	dG = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[201])))
	dI = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[226])))
	if hW != hX {
		goto ba
	}
	hY = m.Env.PyDict_SetItem(m, c, dI, dH)
	a = m.M
	dJ = hY
bb:
	dK = 0
	if dK <= dJ {
		goto bc
	}
	d = dD
	e = c
	f = dK
	g = 62
	goto a
ba:
	hZ = m.Env.PyObject_SetItem(m, c, dI, dH)
	a = m.M
	dJ = hZ
	goto bb
bc:
	dL = 1
	as = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[227])))
	h1 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[206])))
	h2 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[180])))
	h3 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[228])))
	T = Fn13556(m, as+881424, dL, h0, h1, h2, h3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	if T == 0 {
		z = dL
		A = c
		B = 0
		C = 64
		goto h
	}
	h4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	dM = 0
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[229])))
	h7 = Fn13559(m, c, h6, T)
	a = m.M
	if !(dM <= h7) {
		d = 1
		e = c
		f = dM
		g = 64
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dN {
		goto Q
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dO
	if dO != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Q:
	dP = 0
	at = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[230])))
	h9 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[206])))
	ia = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[180])))
	ib = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[231])))
	K = Fn13556(m, at+881440, dP, h8, h9, ia, ib)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	if K == 0 {
		z = 1
		A = c
		B = dP
		C = 67
		goto h
	}
	ic = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	id = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ie = m.G9
	ig = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[232])))
	if id != ie {
		goto bd
	}
	ih = m.Env.PyDict_SetItem(m, c, dQ, K)
	a = m.M
	dR = ih
be:
	dS = 0
	if dS <= dR {
		goto bf
	}
	d = 1
	e = c
	f = dS
	g = 67
	goto a
bd:
	ii = m.Env.PyObject_SetItem(m, c, dQ, K)
	a = m.M
	dR = ii
	goto be
bf:
	dT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dT {
		goto R
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dU
	if dU != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
R:
	dV = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[183])))
	ik = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[219])))
	il = m.G8
	U = Fn13555(m, il, ik, ij, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	if U == 0 {
		bz = c
		bA = 32
		goto p
	}
	im = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	dW = 0
	k = 1
	dX = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[180])))
	io = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[219])))
	ip = m.Env.PyDict_SetItem(m, in, io, U)
	a = m.M
	if !(dW <= ip) {
		d = k
		e = c
		f = dW
		g = 32
		goto a
	}
	dY = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dY {
		goto S
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dZ
	if dZ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
S:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d0 {
		goto T
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d1
	if d1 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	iq = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	d2 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < d2 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = d2 + 1
bg:
	bl = 72
	ir = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[219])))
	av = Fn13557(m, is)
	a = m.M
	if av == 0 {
		l = k
		n = bl
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = au
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = av
	bm = 0
	ae = m.Env.PyObject_VectorcallMethod(m, iu, b+80, int32(-2147483646), bm)
	a = m.M
	Fn13546(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bm
	d3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < d3 {
		goto U
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = d4
	if d4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
U:
	if ae == 0 {
		w = k
		x = bm
		y = bl
		goto c
	}
	d5 = 0
	d6 = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[180])))
	iw = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[201])))
	ix = m.Env.PyDict_SetItem(m, iv, iw, ae)
	a = m.M
	if !(d5 <= ix) {
		d = k
		e = ae
		f = d5
		g = bl
		goto a
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < d7 {
		goto V
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = d8
	if d8 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
V:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	d9 = 73
	iy = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[233])))
	af = Fn13558(m, iz, b+84, -2147483648)
	a = m.M
	if af == 0 {
		l = k
		n = d9
		goto b
	}
	ea = 0
	eb = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[180])))
	iB = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[234])))
	iC = m.Env.PyDict_SetItem(m, iA, iB, af)
	a = m.M
	if iC < ea {
		d = k
		e = af
		f = ea
		g = d9
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ec {
		goto W
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ed
	if ed != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
W:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ee = 74
	iD = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[233])))
	ag = Fn13558(m, iE, b+84, -2147483648)
	a = m.M
	if ag == 0 {
		l = k
		n = ee
		goto b
	}
	ef = 0
	eg = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[180])))
	iG = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[235])))
	iH = m.Env.PyDict_SetItem(m, iF, iG, ag)
	a = m.M
	if iH < ef {
		d = k
		e = ag
		f = ef
		g = ee
		goto a
	}
	eh = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eh {
		goto X
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ei
	if ei != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
X:
	ej = 77
	ek = 0
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == 0 {
		d = k
		e = 0
		f = ek
		g = ej
		goto a
	}
	iI = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[235])))
	ah = Fn13557(m, iJ)
	a = m.M
	if ah == 0 {
		d = k
		e = j
		f = ek
		g = ej
		goto a
	}
	el = 0
	bn = 77
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[194])))
	iM = m.Env.PyDict_SetItem(m, j, ah, iL)
	a = m.M
	if iM < el {
		r = j
		s = el
		t = bn
		q = ah
		goto d
	}
	em = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < em {
		goto Y
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = en
	if en != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
Y:
	iN = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[234])))
	ai = Fn13557(m, iO)
	a = m.M
	if ai == 0 {
		w = k
		x = j
		y = 78
		goto c
	}
	eo = 0
	iP = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[195])))
	iR = m.Env.PyDict_SetItem(m, j, ai, iQ)
	a = m.M
	if iR < eo {
		r = j
		s = eo
		t = bn
		q = ai
		goto d
	}
	ep = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ep {
		goto Z
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eq
	if eq != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
Z:
	iS = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[201])))
	aj = Fn13557(m, iT)
	a = m.M
	if aj == 0 {
		w = k
		x = j
		y = 79
		goto c
	}
	er = 0
	iU = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[196])))
	iW = m.Env.PyDict_SetItem(m, j, aj, iV)
	a = m.M
	if iW < er {
		r = j
		s = er
		t = bn
		q = aj
		goto d
	}
	es = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < es {
		goto aa
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = et
	if et != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aa:
	eu = 0
	ev = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[180])))
	iY = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[236])))
	iZ = m.Env.PyDict_SetItem(m, iX, iY, j)
	a = m.M
	if !(eu <= iZ) {
		d = k
		e = j
		f = eu
		g = 76
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ew {
		goto ab
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ex
	if ex != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ab:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v != 0 {
		goto bh
	}
	az = 81
	aA = 0
q:
	fc = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[203])))
	jF = m.G5
	*(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[203]))) = jF
	fd = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fd {
		goto ac
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fe
	if fe != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
ac:
	ff = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[204])))
	jG = m.G5
	*(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[204]))) = jG
	fg = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fg {
		goto ad
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = fh
	if fh != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
ad:
	by = 0
	if aA == by {
		d = k
		e = v
		f = by
		g = az
		goto a
	}
	r = v
	s = by
	t = az
	q = aA
	goto d
bh:
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ey
	i0 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[236])))
	V = Fn13557(m, i1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = V
	ez = 82
	if V == ey {
		goto ae
	}
	i2 = m.G5
	if V != i2 {
		goto bi
	}
	eA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = eA + 25335
	i3 = m.G4
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	i5 = m.Env.PyErr_Format(m, i4, eA+123566, b)
	a = m.M
ae:
	az = ez
	aA = 0
	goto q
bi:
	i6 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[237])))
	L = Fn13560(m, V, i7, b+68, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	if L == 0 {
		goto ae
	}
	eB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eB {
		goto af
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eC
	if eC != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
af:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eD
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
bj:
	ja = Fn13561(m, L, i9, b+80, b+72, b+76, i8)
	a = m.M
	switch ja + 1 {
	case 0:
		az = ez
		aA = L
		goto q
	case 1:
		goto bk
	default:
	}
	eE = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[203])))
	jb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[203]))) = jb
	eF = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < eF {
		goto ag
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = eG
	if eG != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ag:
	eH = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[204])))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[204]))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	eI = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < eI {
		br = bq
		goto ah
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = eJ
	if eJ != 0 {
		br = bq
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	jc = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[204])))
	br = jd
ah:
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eK
	je = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[203])))
	jg = m.Env.PyDict_SetItem(m, v, br, jf)
	a = m.M
	if jg == eK {
		goto bj
	}
	az = 81
	aA = L
	goto q
bk:
	eL = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eL {
		goto ai
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eM
	if eM != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ai:
	eN = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[203])))
	jh = m.G5
	*(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[203]))) = jh
	eO = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < eO {
		goto aj
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = eP
	if eP != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aj:
	eQ = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[204])))
	ji = m.G5
	*(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[204]))) = ji
	eR = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < eR {
		goto ak
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = eS
	if eS != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
ak:
	eT = 0
	aw = 1
	eU = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[180])))
	jk = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[238])))
	jl = m.Env.PyDict_SetItem(m, jj, jk, v)
	a = m.M
	if !(eT <= jl) {
		d = aw
		e = v
		f = eT
		g = 81
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eV {
		goto al
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eW
	if eW != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
al:
	eX = 85
	bu = 0
	ax = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[239])))
	jn = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[206])))
	jo = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[180])))
	jp = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[240])))
	W = Fn13556(m, ax+881456, bu, jm, jn, jo, jp)
	a = m.M
	if W == bu {
		w = aw
		x = bu
		y = eX
		goto c
	}
	jq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	eY = 0
	eZ = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[180])))
	js = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[239])))
	jt = m.Env.PyDict_SetItem(m, jr, js, W)
	a = m.M
	if !(eY <= jt) {
		d = aw
		e = W
		f = eY
		g = eX
		goto a
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < e0 {
		goto am
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = e1
	if e1 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
am:
	e2 = 94
	bv = 0
	ay = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[241])))
	jv = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[206])))
	jw = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[180])))
	jx = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[242])))
	X = Fn13556(m, ay+881472, bv, ju, jv, jw, jx)
	a = m.M
	if X == bv {
		w = aw
		x = bv
		y = e2
		goto c
	}
	jy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	e3 = 0
	e4 = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[180])))
	jA = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[241])))
	jB = m.Env.PyDict_SetItem(m, jz, jA, X)
	a = m.M
	if !(e3 <= jB) {
		d = aw
		e = X
		f = e3
		g = e2
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e5 {
		goto an
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = e6
	if e6 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
an:
	ak = m.Env.PyDict_New(m)
	a = m.M
	if ak == 0 {
		aB = 1
		aC = 0
		goto j
	}
	e7 = 0
	e8 = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[180])))
	jD = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[243])))
	jE = m.Env.PyDict_SetItem(m, jC, jD, ak)
	a = m.M
	if !(e7 <= jE) {
		e9 = 1
		d = e9
		e = ak
		f = e7
		g = e9
		goto a
	}
	fa = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fa {
		D = b
		goto e
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fb
	if fb != 0 {
		D = b
		goto e
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	D = b
	goto e
ar:
	jO = m.Env.PyErr_Occurred(m)
	a = m.M
	if jO != 0 {
		D = b
		goto e
	}
	jP = m.G1
	jQ = m.G3
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	m.Env.PyErr_SetString(m, jR, jP+42782)
	a = m.M
	D = b
	goto e
at:
	fE = 0
	goto au
}
func Fn13635(m *base.Module, l0 int32) int32 {
	a := m.M
	var j1, c, j2, dq, j3, j4, j5, dr, ds, bS, cd, dt, du, dv, dw, dx int32
	var dy, ce, j6, j7, j8, j9, cf, dz, cg, dA, ka, dB, ch, kb, dC, kc int32
	var dD, dE, dF, dG, dH, dI, dJ, ci, z, bc, dK, dL, cj, kd, ke, aO int32
	var bT, ax, kf, kg, dM, dN, kh, dO, dP, ck, bd, ki, kj, cl, bU, cm int32
	var cn, bV, bW, co, cp, bX, cq, kk, kl, dQ, dR, bY, km, bZ, dS, dT int32
	var kn, dU, dV, cr, b0, dW, dX, dY, cs, ct, dZ, d0, d1, d2, d3, cu int32
	var cv, ko, kp, kq, d4, be, kr, d5, ks, d6, d7, kt, d8, d9, ku, bf int32
	var bg, ea, eb, ec, ed, ee, kv, ef, kw, kx, ky, kz, eg, bh, eh, ei int32
	var ej, ek, kA, kB, el, kC, kD, kE, kF, cw, kG, kH, kI, kJ, cx, kK int32
	var kL, em, kM, kN, kO, kP, kQ, kR, kS, aa, kT, kU, b1, aP, en, eo int32
	var kV, kW, kX, ep, eq, er, bi, kY, kZ, aQ, es, k0, k1, k2, et, eu int32
	var ev, bj, k3, k4, aR, ew, k5, k6, k7, ex, ey, ez, aS, k8, k9, aT int32
	var eA, la, lb, lc, eB, eC, eD, cy, ld, le, eE, lf, ay, eF, lg, eG int32
	var aU, eH, lh, li, lj, eI, eJ, eK, eL, cz, lk, ll, cA, lm, H, eM int32
	var eN, b2, eO, aV, eP, ln, lo, lp, eQ, eR, aW, eS, lq, lr, ls, eT int32
	var eU, eV, eW, cB, lt, lu, I, eX, eY, b3, eZ, aX, e0, lv, lw, lx int32
	var e1, e2, aY, e3, ly, lz, lA, e4, e5, e6, e7, J, lB, lC, lD, lE int32
	var lF, lG, lH, lI, lJ, aZ, bk, e8, lK, lL, lM, e9, fa, fb, lN, lO int32
	var ab, cC, lP, lQ, ac, lR, fc, lS, fd, lT, lU, az, fe, ff, w, fg int32
	var fh, fi, fj, fk, A, fl, fm, fn, cD, bl, K, cE, fo, lV, lW, O int32
	var fp, lX, lY, fq, fr, lZ, l1, aA, l2, fs, ft, l3, l4, l5, fu, fv int32
	var fw, fx, fy, fz, fA, fB, l6, l7, ad, b4, cF, l8, l9, ae, ma, fC int32
	var mb, fD, mc, md, aB, fE, fF, x, fG, fH, fI, fJ, fK, B, fL, fM int32
	var cG, bm, L, cH, fN, me, mf, P, fO, mg, mh, fP, fQ, mi, mj, aC int32
	var mk, fR, fS, ml, mm, mn, fT, fU, fV, fW, fX, fY, fZ, f0, mo, mp int32
	var af, b5, f1, mq, mr, ag, ms, f2, mt, f3, mu, mv, aD, f4, f5, y int32
	var f6, f7, f8, f9, ga, C, gb, gc, gd, ge, bn, N, cI, cJ, cK, cL int32
	var cM, gf, mw, mx, Q, gg, my, mz, gh, gi, mA, mB, aE, gj, mC, gk int32
	var gl, mD, mE, mF, gm, gn, gp, gq, gr, gs, gt, gu, cN, mG, mH, mI int32
	var mJ, cO, mK, mL, mM, mN, mO, mP, ah, mQ, gv, mR, gw, mS, mT, D int32
	var gx, gy, gz, gA, mU, mV, bo, gB, gC, mW, mX, a0, gD, gE, gF, gG int32
	var gH, gI, gJ, gK, mY, mZ, m0, gL, gM, gN, gO, bp, m1, m2, m3, m4 int32
	var aF, m5, gP, m6, m7, m8, gQ, gR, gS, gT, bq, m9, na, nb, nc, aG int32
	var nd, gU, ne, nf, ng, gV, gW, gX, cP, br, nh, ni, nj, nk, G, nl int32
	var nm, nn, gY, gZ, cQ, no, np, g0, nq, nr, g1, g2, ns, nt, nu, g3 int32
	var g4, g5, bs, nv, nw, nx, ny, aH, nz, g6, nA, nB, nC, g7, g8, g9 int32
	var nD, nE, ai, nF, ha, nG, hb, nH, nI, a1, hc, hd, he, a2, hf, hg int32
	var hh, hi, nJ, nK, nL, hj, hk, hl, cR, b6, nM, hm, nN, nO, b, d int32
	var hn, ho, bt, nP, nQ, nR, nS, aj, nT, nU, hp, nV, nW, nX, hq, hr int32
	var cS, hs, bu, nY, nZ, n0, n1, ak, n2, n3, n4, n5, ht, n6, n7, hu int32
	var hv, hw, hx, cT, hy, bv, n8, n9, oa, ob, al, oc, od, oe, of, hz int32
	var og, oh, hA, hB, hC, hD, cU, hE, bw, oi, oj, ok, ol, am, om, on int32
	var oo, op, hF, oq, or, hG, hH, hI, hJ, cV, hK, bx, os, ot, ou, ov int32
	var an, ow, ox, oy, oz, hL, oA, oB, hM, hN, hO, hP, cW, hQ, by, oC int32
	var oD, oE, oF, R, oG, oH, cX, hR, oI, oJ, oK, hS, oL, oM, hT, hU int32
	var hV, hW, cY, cZ, bz, oN, oO, oP, oQ, a3, oR, hX, oS, oT, aI, hY int32
	var hZ, oU, oV, oW, h0, oX, oY, h1, h2, h3, h4, c0, c1, bA, oZ, o0 int32
	var o1, o2, a4, o3, h5, o4, o5, aJ, h6, h7, o6, o7, o8, h8, o9, pa int32
	var h9, ia, ib, ic, c2, c3, bB, pb, pc, pd, pe, a5, pf, id, pg, ph int32
	var aK, ie, ig, pi, pj, pk, ih, pl, pm, ii, ij, ik, il, c4, im, bC int32
	var pn, po, pp, pq, ao, pr, ps, pt, pu, in, pv, pw, io, ip, iq, ir int32
	var c5, is, bD, px, py, pz, pA, ap, pB, pC, pD, pE, it, pF, pG, iu int32
	var iv, iw, ix, c6, iy, bE, pH, pI, pJ, pK, aq, pL, pM, pN, pO, iz int32
	var pP, pQ, iA, iB, iC, iD, c7, c8, bF, pR, pS, pT, pU, E, pV, c9 int32
	var pW, pX, iE, iF, pY, pZ, p0, p1, p2, iG, p3, p4, iH, iI, iJ, iK int32
	var b7, S, iL, p5, p6, p7, p8, iM, bG, p9, qa, qb, qc, T, qd, bH int32
	var qe, qf, qg, iN, qh, qi, iO, iP, iQ, iR, da, db, bI, qj, qk, ql int32
	var qm, F, qn, dc, qo, qp, iS, iT, qq, qr, qs, qt, qu, iU, qv, qw int32
	var iV, iW, iX, iY, dd, iZ, bJ, qx, qy, qz, qA, ar, qB, qC, qD, qE int32
	var i0, qF, qG, i1, i2, i3, i4, i5, qH, qI, qJ, as, qK, i6, i7, i8 int32
	var i9, qL, qM, qN, ja, jb, jc, jd, qO, qP, at, qQ, je, qR, jf, qS int32
	var qT, U, de, jg, jh, qU, qV, aL, ji, jj, qW, qX, a6, qY, qZ, bK int32
	var b8, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, a7, ju, jv, q0, q1 int32
	var q2, jw, jx, jy, jz, jA, jB, jC, jD, df, dg, dh, di, dj, dk, dl int32
	var n, o, p, q, jE, au, av, aw, jF, r, s, t, u, v, h, g int32
	var i, j, k, l, jG, jH, V, W, X, Y, Z, jI, jJ, bL, bM, bN int32
	var bO, a8, a9, ba, bb, jK, jL, bP, bQ, bR, b9, ca, cb, jM, jN, aM int32
	var aN, jO, jP, jQ, q3, q4, q5, dm, dn, jR, jS, jT, jU, jV, e, f int32
	var q6, jW, q7, q8, do, jX, cc, q9, jY, jZ, ra, rb, rc, rd, re, rf int32
	var j0, dp int32
	var rg, rh int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ka, l2, mk, mC, m5, nd, nl, nz, nT, nU, n2, oc, om, ow, oG, oR
	_, _, _, _, _, _, _, _, _, _ = o3, pf, pr, pB, pL, pV, qd, qn, qB, qK
	j1 = m.G0
	c = j1 - 256
	m.G0 = c
	j2 = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[244])))
	if dq == 0 {
		goto a7
	}
	if dq != l0 {
		goto a8
	}
	dp = 0
r:
	m.G0 = c + 256
	return dp
a7:
	dr = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dr {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dr + 1
a9:
	ds = m.G1
	*(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[244]))) = l0
	bS = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[245]))) = bS
	cd = 0
	if bS != 0 {
		goto ba
	}
	e = cd
	f = 1
a:
	q6 = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[244])))
	if jW == 0 {
		goto bb
	}
	q7 = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[245])))
	if e^1|base.B2i32(q8 == 0) != 0 {
		cc = jW
		goto bc
	}
	do = m.G1
	Fn13657(m, do+26588, f, do+1762)
	a = m.M
	jX = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[244])))
	if jX == 0 {
		goto f
	}
	cc = jX
bc:
	q9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[244]))) = 0
	jY = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < jY {
		goto f
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = jZ
	if jZ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
f:
	re = m.G1
	rf = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[244])))
	if rf != 0 {
		goto bd
	}
	j0 = -1
be:
	dp = j0
	goto r
a8:
	j3 = m.G1
	j4 = m.G6
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	m.Env.PyErr_SetString(m, j5, j3+120090)
	a = m.M
	dp = -1
	goto r
ba:
	dt = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < dt {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = dt + 1
bf:
	du = m.G1
	dv = m.Env.PyImport_AddModuleRef(m, du+24715)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[246]))) = dv
	if dv == 0 {
		e = cd
		f = 1
		goto a
	}
	dw = m.G1
	dx = m.Env.PyImport_AddModuleRef(m, dw+78811)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[247]))) = dx
	if dx == 0 {
		e = cd
		f = 1
		goto a
	}
	dy = 0
	ce = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[244])))
	j7 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[246])))
	j8 = m.Env.PyObject_SetAttrString(m, j6, ce+104650, j7)
	a = m.M
	if !(dy <= j8) {
		e = dy
		f = 1
		goto a
	}
	j9 = m.G7
	cf = *(*int32)(unsafe.Add(a, uint32(j9)))
	if cf&-65536 == 51314688 {
		goto bg
	}
	dz = 16
	*(*int32)(unsafe.Add(a, uint32(c+32))) = int32(uint32(cf) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = int32(uint32(cf)>>(uint(dz)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509443
	cg = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cg + 26593
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cg + 61061
	dA = c + 48
	ka = m.Env.PyOS_snprintf(m, dA, int32(200), cg+91543, c+dz)
	a = m.M
	dB = 1
	ch = 0
	kb = m.Env.PyErr_WarnEx(m, ch, dA, dB)
	a = m.M
	if kb < ch {
		e = ch
		f = dB
		goto a
	}
bg:
	dC = 0
	kc = m.G1
	dD = m.Env.PyTuple_New(m, dC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[248]))) = dD
	if dD == 0 {
		e = dC
		f = 1
		goto a
	}
	dE = 0
	dF = m.G1
	dG = m.Env.PyBytes_FromStringAndSize(m, dF+123923, dE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[249]))) = dG
	if dG == 0 {
		e = dE
		f = 1
		goto a
	}
	dH = 0
	dI = m.G1
	dJ = m.Env.PyUnicode_FromStringAndSize(m, dI+123923, dH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[250]))) = dJ
	if dJ == 0 {
		e = dH
		f = 1
		goto a
	}
	ci = 0
	z = m.Env.PyBytes_FromStringAndSize(m, ci, int32(2607))
	a = m.M
	if z == ci {
		e = ci
		f = 1
		goto a
	}
	bc = z + 16
	dK = 0
	dL = dK
	cj = dK
bh:
	kd = m.G1
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(kd+620832+cj))))
	aO = dL
	bT = ke | 65280
	ax = cj + 1
bi:
	if bT&1 == 0 {
		goto bj
	}
	kf = m.G1
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(kf+620832+ax))))
	*(*uint8)(unsafe.Add(a, uint32(bc+aO))) = uint8(kg)
	dM = 1
	bV = aO + dM
	bW = ax + dM
bk:
	if 2607 <= uint32(bV) {
		goto bl
	}
	if bT&512 == 0 {
		dL = bV
		cj = bW
		goto bh
	}
	aO = bV
	bT = int32(uint32(bT) >> 1)
	ax = bW
	goto bi
bl:
	if bW != 1762 {
		goto bm
	}
	co = 0
	cp = co
	bX = co
	cq = co
bn:
	kk = m.G1
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(kk+620224+bX))))
	dQ = kl & 127
	dR = 0
	bY = m.Env.PyUnicode_DecodeUTF8(m, bc+cp, dQ, dR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bY
	if bY == dR {
		bZ = bY
		goto s
	}
	if uint32(cq) < 17 {
		bZ = bY
		goto s
	}
	m.Env.PyUnicode_InternInPlace(m, c+48)
	a = m.M
	km = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bZ = km
s:
	if bZ != 0 {
		goto bo
	}
	dS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dS {
		goto t
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dT
	if dT != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	jV = 1
bp:
	e = 0
	f = jV
	goto a
bj:
	dN = ax + 2
	kh = m.G1
	dO = kh + 620832 + ax
	dP = int32(*(*int8)(unsafe.Add(a, uint32(dO))))
	ck = dP & 255
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(dO+1))))
	if dP <= -1 {
		goto bq
	}
	cl = dN
	bU = bd
	cm = ck
u:
	cn = bU + 3
	if cn == 0 {
		goto br
	}
	base.MemoryCopy(m, bc+aO, bc+(aO-(cm+bU))+-3, cn)
br:
	bV = cn + aO
	bW = cl
	goto bk
bq:
	if !(base.I32_extend8_s(bd) < 0) {
		cl = dN
		bU = bd & 31
		cm = bd<<2&384 + ck
		goto u
	}
	ki = m.G1
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(ki+620832+ax+2))))
	cl = ax + 3
	bU = kj
	cm = bd<<7&16256 + ck
	goto u
v:
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	e = jT
	f = jU
	goto a
bm:
	q3 = m.G1
	q4 = m.G6
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	m.Env.PyErr_SetString(m, q5, q3+89834)
	a = m.M
	dm = 1
	dn = 0
	jR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < jR {
		e = dn
		f = dm
		goto a
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = jS
	if jS != 0 {
		e = dn
		f = dm
		goto a
	}
	jT = dn
	jU = dm
	goto v
bs:
	cr = dU
	b0 = -80
bt:
	dW = m.G1
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(dW+620752+b0+80))))
	dY = m.Env.PyBytes_FromStringAndSize(m, bc+cr, dX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dW+1000964+b0+788))) = dY
	if dY != 0 {
		goto bu
	}
	cs = 1
	ct = 0
	dZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dZ {
		e = ct
		f = cs
		goto a
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d0
	if d0 == 0 {
		jT = ct
		jU = cs
		goto v
	}
	e = ct
	f = cs
	goto a
bo:
	kn = m.G1
	*(*int32)(unsafe.Add(a, uint32(kn+1000964+bX+188))) = bZ
	dU = cp + dQ
	dV = cq + 1
	if dV != 130 {
		cp = dU
		bX = bX + 4
		cq = dV
		goto bn
	}
	goto bs
bv:
	d2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d2 {
		goto w
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d3
	if d3 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
w:
	cu = 188
bw:
	cv = 1
	ko = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(ko+1000964+cu)))
	kq = m.Env.PyObject_Hash(m, kp)
	a = m.M
	if kq == -1 {
		jV = cv
		goto bp
	}
	d4 = cu + 4
	if d4 != 788 {
		cu = d4
		goto bw
	}
	be = 0
	kr = m.G1
	d5 = m.Env.PyLong_FromLong(m, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[251]))) = d5
	if d5 == be {
		e = be
		f = cv
		goto a
	}
	ks = m.G1
	d6 = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[252]))) = d6
	if d6 == 0 {
		e = be
		f = cv
		goto a
	}
	d7 = 1
	kt = m.G1
	d8 = m.Env.PyLong_FromLong(m, d7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[253]))) = d8
	if d8 == 0 {
		e = be
		f = d7
		goto a
	}
	d9 = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if d9 == 0 {
		goto i
	}
	ku = m.G1
	bf = m.Env.PyUnicode_FromStringAndSize(m, ku+112791, int32(9))
	a = m.M
	if bf == 0 {
		goto i
	}
	bg = m.Env.PyObject_GetItem(m, d9, bf)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ea {
		goto x
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = eb
	if eb != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
x:
	if bg == 0 {
		goto i
	}
	ec = m.Env.PyObject_IsTrue(m, bg)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ed {
		goto y
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = ee
	if ee != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
y:
	if ec == -1 {
		goto i
	}
	kv = m.G1
	*(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[254]))) = ec
bx:
	ky = m.Env.PyErr_Occurred(m)
	a = m.M
	if ky != 0 {
		goto e
	}
	kz = m.G8
	*(*int32)(unsafe.Add(a, uint32(c))) = kz
	eg = 1
	bh = m.Env.PyTuple_Pack(m, eg, c)
	a = m.M
	if bh == 0 {
		goto by
	}
	eh = m.G1
	ei = Fn13636(m, 0, eh+882704, bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[255]))) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ej {
		el = ei
		goto bz
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = ek
	if ek != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bA:
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[255])))
	el = kB
bz:
	if el != 0 {
		goto z
	}
by:
	kC = m.Env.PyErr_Occurred(m)
	a = m.M
	if kC == 0 {
		goto z
	}
	e = eg
	f = 1
	goto a
bu:
	d1 = b0 + 4
	if d1 != 0 {
		cr = cr + dX
		b0 = d1
		goto bt
	}
	goto bv
i:
	ef = 1
	kw = m.G1
	*(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[254]))) = ef
	kx = m.Env.PyErr_Occurred(m)
	a = m.M
	if kx == 0 {
		goto bx
	}
	e = ef
	f = 1
	goto a
e:
	jQ = 1
	e = jQ
	f = jQ
	goto a
z:
	kD = m.Env.PyErr_Occurred(m)
	a = m.M
	if kD != 0 {
		goto e
	}
	kE = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[256])))
	if kF == 0 {
		goto bB
	}
	cw = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[244])))
	kH = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[257])))
	kI = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[258])))
	kJ = m.Env.PyObject_SetAttr(m, kG, kH, kI)
	a = m.M
	if kJ < 0 {
		goto e
	}
bB:
	cx = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cx == 0 {
		goto e
	}
	kK = m.G1
	kL = m.Env.PyDict_GetItemString(m, cx, kK+26593)
	a = m.M
	if kL != 0 {
		goto bC
	}
	em = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[244])))
	kN = m.Env.PyDict_SetItemString(m, cx, em+26593, kM)
	a = m.M
	if kN < 0 {
		goto e
	}
bC:
	kO = Fn13637(m)
	a = m.M
	if kO < 0 {
		goto e
	}
	kP = Fn13638(m)
	a = m.M
	if kP < 0 {
		goto e
	}
	kQ = Fn13639(m)
	a = m.M
	if kQ < 0 {
		goto e
	}
	kR = Fn13640(m)
	a = m.M
	if kR < 0 {
		goto e
	}
	kS = Fn13641(m)
	a = m.M
	if kS < 0 {
		goto e
	}
	aa = 1
	kT = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[259])))
	b1 = 0
	aP = Fn13642(m, kU, b1, b1, b1, b1)
	a = m.M
	if aP == 0 {
		e = aa
		f = 3
		goto a
	}
	en = 0
	eo = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[245])))
	kW = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[259])))
	kX = m.Env.PyDict_SetItem(m, kV, kW, aP)
	a = m.M
	if en <= kX {
		goto bD
	}
	ep = 0
	r = 3
	s = aP
	t = en
	u = ep
	v = ep
d:
	h = r
	g = s
	i = t
	j = 0
	k = u
	l = v
b:
	jG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < jG {
		goto A
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = jH
	if jH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	if j == 0 {
		bL = h
		bM = i
		bN = k
		bO = l
		goto j
	}
	V = h
	W = i
	X = j
	Y = k
	Z = l
h:
	jI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < jI {
		bL = V
		bM = W
		bN = Y
		bO = Z
		goto j
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = jJ
	if jJ != 0 {
		bL = V
		bM = W
		bN = Y
		bO = Z
		goto j
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	bL = V
	bM = W
	bN = Y
	bO = Z
j:
	if bN == 0 {
		bP = bL
		bQ = bM
		bR = bO
		goto k
	}
	a8 = bL
	a9 = bM
	ba = bN
	bb = bO
l:
	jK = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < jK {
		bP = a8
		bQ = a9
		bR = bb
		goto k
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = jL
	if jL != 0 {
		bP = a8
		bQ = a9
		bR = bb
		goto k
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	bP = a8
	bQ = a9
	bR = bb
k:
	if bR == 0 {
		aM = bP
		aN = bQ
		goto m
	}
	b9 = bP
	ca = bQ
	cb = bR
bE:
	jM = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < jM {
		aM = b9
		aN = ca
		goto m
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = jN
	if jN != 0 {
		aM = b9
		aN = ca
		goto m
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	aM = b9
	aN = ca
m:
	if aN == 0 {
		e = aa
		f = aM
		goto a
	}
	jO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < jO {
		e = aa
		f = aM
		goto a
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = jP
	if jP != 0 {
		e = aa
		f = aM
		goto a
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	e = aa
	f = aM
	goto a
bD:
	eq = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eq {
		goto B
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = er
	if er != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
B:
	bi = 0
	kY = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[260])))
	aQ = Fn13642(m, kZ, bi, bi, bi, bi)
	a = m.M
	if aQ == 0 {
		e = aa
		f = 4
		goto a
	}
	es = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[245])))
	k1 = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[260])))
	k2 = m.Env.PyDict_SetItem(m, k0, k1, aQ)
	a = m.M
	if !(0 <= k2) {
		et = 0
		r = 4
		s = aQ
		t = bi
		u = et
		v = et
		goto d
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eu {
		goto C
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ev
	if ev != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
C:
	bj = 0
	k3 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[261])))
	aR = Fn13642(m, k4, bj, bj, bj, bj)
	a = m.M
	if aR == 0 {
		e = aa
		f = 5
		goto a
	}
	ew = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[245])))
	k6 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[261])))
	k7 = m.Env.PyDict_SetItem(m, k5, k6, aR)
	a = m.M
	if !(0 <= k7) {
		ex = 0
		r = 5
		s = aR
		t = bj
		u = ex
		v = ex
		goto d
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ey {
		goto D
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ez
	if ez != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
D:
	aS = 0
	k8 = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[262])))
	aT = Fn13642(m, k9, aS, aS, aS, aS)
	a = m.M
	if aT == 0 {
		e = aa
		f = 6
		goto a
	}
	eA = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[245])))
	lb = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[263])))
	lc = m.Env.PyDict_SetItem(m, la, lb, aT)
	a = m.M
	if !(0 <= lc) {
		eB = 0
		r = 6
		s = aT
		t = aS
		u = eB
		v = eB
		goto d
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eC {
		goto E
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eD
	if eD != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
E:
	cy = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ld
	le = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[265])))
	eE = 1
	lf = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[266])))
	ay = Fn13642(m, le, c+48, eE, lf, eE)
	a = m.M
	if ay == 0 {
		e = 1
		f = 7
		goto a
	}
	eF = 7
	lg = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[264])))
	aU = Fn13643(m, ay, eG)
	a = m.M
	if aU == 0 {
		au = eF
		av = ay
		aw = aS
		goto g
	}
	eH = 0
	lh = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[245])))
	lj = m.Env.PyDict_SetItem(m, li, eG, aU)
	a = m.M
	if lj < eH {
		n = eF
		o = ay
		p = eH
		q = aU
		goto c
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eI {
		goto F
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eJ
	if eJ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
F:
	eK = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eK {
		goto G
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eL
	if eL != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
G:
	cz = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = lk
	ll = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ll
	cA = 0
	lm = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[262])))
	H = Fn13642(m, lm, c+48, 2, cA, cA)
	a = m.M
	if H != 0 {
		goto bF
	}
	e = 1
	f = 10
	goto a
g:
	jF = 0
	r = au
	s = av
	t = aw
	u = jF
	v = jF
	goto d
c:
	jE = 0
	h = n
	g = o
	i = p
	j = q
	k = jE
	l = jE
	goto b
bF:
	eM = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[268])))
	b2 = 10
	eO = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[267])))
	aV = Fn13643(m, H, eO)
	a = m.M
	if aV == 0 {
		au = b2
		av = H
		aw = cA
		goto g
	}
	eP = 0
	ln = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[245])))
	lp = m.Env.PyDict_SetItem(m, lo, eO, aV)
	a = m.M
	if lp < eP {
		n = b2
		o = H
		p = eP
		q = aV
		goto c
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eQ {
		goto H
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eR
	if eR != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
H:
	aW = Fn13643(m, H, eN)
	a = m.M
	if aW == 0 {
		dj = b2
		dk = H
		goto n
	}
	eS = 0
	lq = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[245])))
	ls = m.Env.PyDict_SetItem(m, lr, eN, aW)
	a = m.M
	if ls < eS {
		n = b2
		o = H
		p = eS
		q = aW
		goto c
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eT {
		goto I
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eU
	if eU != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
I:
	eV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eV {
		goto J
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eW
	if eW != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
J:
	cB = m.G1
	rg = *(*int64)(unsafe.Add(a, uint32(cB)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = rg
	lt = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[264])))
	lu = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[270])))
	I = Fn13642(m, lt, c+48, 2, lu, 1)
	a = m.M
	if I != 0 {
		goto bG
	}
	e = 1
	f = 13
	goto a
n:
	dl = 0
	r = dj
	s = dk
	t = dl
	u = dl
	v = dl
	goto d
bG:
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[271])))
	b3 = 13
	eZ = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[269])))
	aX = Fn13643(m, I, eZ)
	a = m.M
	if aX == 0 {
		dj = b3
		dk = I
		goto n
	}
	e0 = 0
	lv = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[245])))
	lx = m.Env.PyDict_SetItem(m, lw, eZ, aX)
	a = m.M
	if lx < e0 {
		n = b3
		o = I
		p = e0
		q = aX
		goto c
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < e1 {
		goto K
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = e2
	if e2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
K:
	aY = Fn13643(m, I, eY)
	a = m.M
	if aY == 0 {
		dj = b3
		dk = I
		goto n
	}
	e3 = 0
	ly = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[245])))
	lA = m.Env.PyDict_SetItem(m, lz, eY, aY)
	a = m.M
	if lA < e3 {
		n = b3
		o = I
		p = e3
		q = aY
		goto c
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < e4 {
		goto L
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = e5
	if e5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
L:
	e6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e6 {
		goto M
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = e7
	if e7 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
M:
	J = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = lB
	rh = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = rh
	lC = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = lC
	lD = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = lD
	lE = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = lE
	lF = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = lF
	lG = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = lG
	lH = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = lH
	lI = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = lI
	lJ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = lJ
	aZ = Fn13644(m, c+48, 11)
	a = m.M
	if aZ == 0 {
		e = 1
		f = 17
		goto a
	}
	bk = 0
	e8 = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[245])))
	lL = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[279])))
	lM = m.Env.PyDict_SetItem(m, lK, lL, aZ)
	a = m.M
	if !(bk <= lM) {
		e9 = 0
		r = 17
		s = aZ
		t = bk
		u = e9
		v = e9
		goto d
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fa {
		goto N
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fb
	if fb != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
N:
	lN = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[267])))
	ab = Fn13645(m, lO)
	a = m.M
	if ab == 0 {
		e = 1
		f = 26
		goto a
	}
	cC = 26
	lP = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[259])))
	ac = Fn13645(m, lQ)
	a = m.M
	if ac == 0 {
		au = cC
		av = ab
		aw = bk
		goto g
	}
	lR = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[280])))
	lS = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(lS)+72))
	if fd == 0 {
		goto bH
	}
	lT = m.T0[fd].(func(*base.Module, int32, int32) int32)(m, ac, fc)
	a = m.M
	az = lT
bI:
	if az == 0 {
		n = cC
		o = ab
		p = bk
		q = ac
		goto c
	}
	fe = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fe {
		goto O
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ff
	if ff != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = az
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ab
	w = m.Env.PyTuple_FromArray(m, c+48, int32(2))
	a = m.M
	if w == 0 {
		df = cC
		dg = ab
		dh = bk
		di = az
		goto o
	}
	fg = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fg {
		goto P
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fh
	if fh != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
P:
	fi = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fi {
		goto Q
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fj
	if fj != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
Q:
	fk = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fk {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = fk + 1
bJ:
	A = Fn13646(m, w)
	a = m.M
	if A != 0 {
		goto bK
	}
	fl = 0
	V = 26
	W = fl
	X = w
	Y = w
	Z = fl
	goto h
bH:
	lU = m.Env.PyObject_GetAttr(m, ac, fc)
	a = m.M
	az = lU
	goto bI
o:
	r = df
	s = dg
	t = dh
	u = di
	v = 0
	goto d
bK:
	fm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fm {
		goto R
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fn
	if fn != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
R:
	cD = 0
	bl = 26
	K = Fn13647(m, A)
	a = m.M
	if K == cD {
		n = bl
		o = A
		p = cD
		q = w
		goto c
	}
	cE = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[276])))
	lV = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[281])))
	lW = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[282])))
	O = Fn13648(m, K, A, fo, fo, lV, lW)
	a = m.M
	if O == 0 {
		h = bl
		g = A
		i = cD
		j = w
		k = K
		l = 0
		goto b
	}
	if A == w {
		goto bL
	}
	fp = 0
	lX = m.G1
	lY = m.Env.PyDict_SetItemString(m, O, lX+104743, w)
	a = m.M
	if lY < fp {
		h = bl
		g = A
		i = fp
		j = w
		k = K
		l = O
		goto b
	}
bL:
	fq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fq {
		goto S
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fr
	if fr != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
S:
	lZ = m.G1
	l1 = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[276])))
	aA = Fn13649(m, K, l1, A, O)
	a = m.M
	if aA == 0 {
		r = bl
		s = A
		t = 0
		u = K
		v = O
		goto d
	}
	l2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	fs = 0
	ft = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[245])))
	l4 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[276])))
	l5 = m.Env.PyDict_SetItem(m, l3, l4, aA)
	a = m.M
	if l5 < fs {
		h = bl
		g = A
		i = fs
		j = aA
		k = K
		l = O
		goto b
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fu {
		goto T
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fv
	if fv != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
T:
	fw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fw {
		goto U
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fx
	if fx != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
U:
	fy = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fy {
		goto V
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fz
	if fz != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
V:
	fA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fA {
		goto W
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fB
	if fB != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
W:
	l6 = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[267])))
	ad = Fn13645(m, l7)
	a = m.M
	if ad == 0 {
		e = 1
		f = 33
		goto a
	}
	b4 = 0
	cF = 33
	l8 = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[259])))
	ae = Fn13645(m, l9)
	a = m.M
	if ae == b4 {
		au = cF
		av = ad
		aw = b4
		goto g
	}
	ma = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[283])))
	mb = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(mb)+72))
	if fD == 0 {
		goto bM
	}
	mc = m.T0[fD].(func(*base.Module, int32, int32) int32)(m, ae, fC)
	a = m.M
	aB = mc
bN:
	if aB == 0 {
		df = cF
		dg = ad
		dh = b4
		di = ae
		goto o
	}
	fE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fE {
		goto X
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fF
	if fF != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aB
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ad
	x = m.Env.PyTuple_FromArray(m, c+48, int32(2))
	a = m.M
	if x == 0 {
		cI = cF
		cJ = ad
		cK = b4
		cL = aB
		goto p
	}
	fG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fG {
		goto Y
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fH
	if fH != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
Y:
	fI = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fI {
		goto Z
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fJ
	if fJ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
Z:
	fK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fK {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = fK + 1
bO:
	B = Fn13646(m, x)
	a = m.M
	if B != 0 {
		goto bP
	}
	a8 = 33
	a9 = 0
	ba = x
	bb = x
	goto l
bM:
	md = m.Env.PyObject_GetAttr(m, ae, fC)
	a = m.M
	aB = md
	goto bN
aa:
	jD = 0
	h = jz
	g = jA
	i = jD
	j = jB
	k = jD
	l = jC
	goto b
bQ:
	cM = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[278])))
	mw = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[281])))
	mx = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[284])))
	Q = Fn13648(m, N, C, gf, gf, mw, mx)
	a = m.M
	if Q != 0 {
		goto bR
	}
	h = bn
	g = C
	i = ge
	j = N
	k = 0
	l = y
	goto b
p:
	r = cI
	s = cJ
	t = cK
	u = 0
	v = cL
	goto d
bP:
	fL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fL {
		goto ab
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fM
	if fM != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ab:
	cG = 0
	bm = 33
	L = Fn13647(m, B)
	a = m.M
	if L == cG {
		df = bm
		dg = B
		dh = cG
		di = x
		goto o
	}
	cH = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[277])))
	me = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[281])))
	mf = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[285])))
	P = Fn13648(m, L, B, fN, fN, me, mf)
	a = m.M
	if P == 0 {
		r = bm
		s = B
		t = cG
		u = x
		v = L
		goto d
	}
	if B == x {
		goto bS
	}
	fO = 0
	mg = m.G1
	mh = m.Env.PyDict_SetItemString(m, P, mg+104743, x)
	a = m.M
	if mh < fO {
		h = bm
		g = B
		i = fO
		j = P
		k = x
		l = L
		goto b
	}
bS:
	fP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fP {
		goto ac
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fQ
	if fQ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ac:
	mi = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[277])))
	aC = Fn13649(m, L, mj, B, P)
	a = m.M
	if aC == 0 {
		jz = bm
		jA = B
		jB = P
		jC = L
		goto aa
	}
	mk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	fR = 0
	fS = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[245])))
	mm = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[277])))
	mn = m.Env.PyDict_SetItem(m, ml, mm, aC)
	a = m.M
	if mn < fR {
		h = bm
		g = B
		i = fR
		j = P
		k = aC
		l = L
		goto b
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fT {
		goto ad
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fU
	if fU != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ad:
	fV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fV {
		goto ae
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fW
	if fW != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ae:
	fX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fX {
		goto af
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fY
	if fY != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
af:
	fZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fZ {
		goto ag
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = f0
	if f0 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ag:
	mo = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[267])))
	af = Fn13645(m, mp)
	a = m.M
	if af == 0 {
		e = 1
		f = 40
		goto a
	}
	b5 = 0
	f1 = 41
	mq = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[264])))
	ag = Fn13645(m, mr)
	a = m.M
	if ag == b5 {
		au = f1
		av = af
		aw = b5
		goto g
	}
	ms = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[278])))
	mt = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	f3 = *(*int32)(unsafe.Add(a, uint32(mt)+72))
	if f3 == 0 {
		goto bT
	}
	mu = m.T0[f3].(func(*base.Module, int32, int32) int32)(m, ag, f2)
	a = m.M
	aD = mu
bU:
	if aD == 0 {
		cI = f1
		cJ = af
		cK = b5
		cL = ag
		goto p
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < f4 {
		goto ah
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = f5
	if f5 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = af
	y = m.Env.PyTuple_FromArray(m, c+48, int32(2))
	a = m.M
	if y != 0 {
		goto bV
	}
	n = 40
	o = af
	p = b5
	q = aD
	goto c
bT:
	mv = m.Env.PyObject_GetAttr(m, ag, f2)
	a = m.M
	aD = mv
	goto bU
bV:
	f6 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < f6 {
		goto ai
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = f7
	if f7 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ai:
	f8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < f8 {
		goto aj
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = f9
	if f9 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aj:
	ga = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ga {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ga + 1
bW:
	C = Fn13646(m, y)
	a = m.M
	if C == 0 {
		gb = 0
		V = 40
		W = gb
		X = y
		Y = gb
		Z = y
		goto h
	}
	gc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gc {
		goto ak
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gd
	if gd != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ak:
	ge = 0
	bn = 40
	N = Fn13647(m, C)
	a = m.M
	if N != 0 {
		goto bQ
	}
	cI = bn
	cJ = C
	cK = ge
	cL = y
	goto p
bR:
	if C == y {
		goto bX
	}
	gg = 0
	my = m.G1
	mz = m.Env.PyDict_SetItemString(m, Q, my+104743, y)
	a = m.M
	if mz < gg {
		h = bn
		g = C
		i = gg
		j = N
		k = Q
		l = y
		goto b
	}
bX:
	gh = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gh {
		goto al
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gi
	if gi != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
al:
	mA = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[278])))
	aE = Fn13649(m, N, mB, C, Q)
	a = m.M
	if aE == 0 {
		gj = 0
		h = bn
		g = C
		i = gj
		j = N
		k = Q
		l = gj
		goto b
	}
	mC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	gk = 0
	gl = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[245])))
	mE = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[278])))
	mF = m.Env.PyDict_SetItem(m, mD, mE, aE)
	a = m.M
	if mF < gk {
		h = bn
		g = C
		i = gk
		j = N
		k = Q
		l = aE
		goto b
	}
	gm = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gm {
		goto am
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gn
	if gn != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
am:
	gp = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gp {
		goto an
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gq
	if gq != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
an:
	gr = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gr {
		goto ao
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gs
	if gs != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ao:
	gt = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gt {
		goto ap
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gu
	if gu != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ap:
	cN = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[245])))
	mH = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[286])))
	mI = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[251])))
	mJ = m.Env.PyDict_SetItem(m, mG, mH, mI)
	a = m.M
	if !(0 <= mJ) {
		e = 1
		f = 45
		goto a
	}
	cO = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[245])))
	mL = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[287])))
	mM = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[253])))
	mN = m.Env.PyDict_SetItem(m, mK, mL, mM)
	a = m.M
	if !(0 <= mN) {
		e = 1
		f = 46
		goto a
	}
	mO = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[264])))
	ah = Fn13645(m, mP)
	a = m.M
	if ah == 0 {
		goto aq
	}
	mQ = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[288])))
	mR = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(mR)+72))
	if gw == 0 {
		goto bY
	}
	mS = m.T0[gw].(func(*base.Module, int32, int32) int32)(m, ah, gv)
	a = m.M
	D = mS
bZ:
	if D != 0 {
		goto b0
	}
	gx = 0
	a8 = 49
	a9 = gx
	ba = ah
	bb = gx
	goto l
aq:
	e = 1
	f = 49
	goto a
bY:
	mT = m.Env.PyObject_GetAttr(m, ah, gv)
	a = m.M
	D = mT
	goto bZ
b0:
	gy = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gy {
		goto ar
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gz
	if gz != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ar:
	gA = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gA {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = gA + 1
b1:
	mU = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[257])))
	bo = Fn13645(m, mV)
	a = m.M
	if bo == 0 {
		gB = 0
		V = 49
		W = gB
		X = D
		Y = gB
		Z = D
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bo
	gC = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = mW
	mX = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = D
	a0 = m.Env.PyObject_VectorcallMethod(m, mX, c+48, int32(-2147483645), int32(0))
	a = m.M
	gD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gD {
		goto as
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gE
	if gE != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
as:
	gF = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gF {
		goto at
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gG
	if gG != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
at:
	gH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gH {
		goto au
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gI
	if gI != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
au:
	if a0 == 0 {
		goto aq
	}
	gJ = 0
	gK = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[245])))
	mZ = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[272])))
	m0 = m.Env.PyDict_SetItem(m, mY, mZ, a0)
	a = m.M
	if !(gJ <= m0) {
		gL = 0
		r = 49
		s = a0
		t = gJ
		u = gL
		v = gL
		goto d
	}
	gM = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gM {
		goto av
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gN
	if gN != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
av:
	gO = 0
	bp = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[290])))
	m2 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[281])))
	m3 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[245])))
	m4 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[291])))
	aF = Fn13650(m, bp+882384, gO, m1, m2, m3, m4)
	a = m.M
	if aF == 0 {
		e = 1
		f = 52
		goto a
	}
	m5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	gP = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[245])))
	m7 = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[290])))
	m8 = m.Env.PyDict_SetItem(m, m6, m7, aF)
	a = m.M
	if !(0 <= m8) {
		gQ = 0
		r = 52
		s = aF
		t = gO
		u = gQ
		v = gQ
		goto d
	}
	gR = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gR {
		goto aw
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gS
	if gS != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aw:
	gT = 0
	bq = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[292])))
	na = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[281])))
	nb = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[245])))
	nc = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[293])))
	aG = Fn13650(m, bq+882400, gT, m9, na, nb, nc)
	a = m.M
	if aG == 0 {
		e = 1
		f = 58
		goto a
	}
	nd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aG)
	a = m.M
	gU = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[245])))
	nf = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[292])))
	ng = m.Env.PyDict_SetItem(m, ne, nf, aG)
	a = m.M
	if !(0 <= ng) {
		gV = 0
		r = 58
		s = aG
		t = gT
		u = gV
		v = gV
		goto d
	}
	gW = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gW {
		goto ax
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gX
	if gX != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ax:
	cP = 0
	br = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[273])))
	ni = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[281])))
	nj = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[245])))
	nk = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[294])))
	G = Fn13650(m, br+882416, cP, nh, ni, nj, nk)
	a = m.M
	if G == 0 {
		e = 1
		f = 65
		goto a
	}
	nl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	nm = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[295])))
	gY = 0
	gZ = m.Env.PyObject_CallObject(m, nn, gY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+56)) = gZ
	cQ = 65
	if gZ == gY {
		au = cQ
		av = G
		aw = cP
		goto g
	}
	no = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[272])))
	g0 = Fn13645(m, np)
	a = m.M
	if g0 == 0 {
		au = cQ
		av = G
		aw = cP
		goto g
	}
	nq = *(*int32)(unsafe.Add(a, uint32(G)+56))
	*(*int32)(unsafe.Add(a, uint32(nq)+8)) = g0
	nr = m.G2
	*(*int32)(unsafe.Add(a, uint32(G)+72)) = nr + 8308
	g1 = 0
	g2 = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[245])))
	nt = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[273])))
	nu = m.Env.PyDict_SetItem(m, ns, nt, G)
	a = m.M
	if nu < g1 {
		au = cQ
		av = G
		aw = g1
		goto g
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < g3 {
		goto ay
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = g4
	if g4 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ay:
	g5 = 0
	bs = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[274])))
	nw = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[281])))
	nx = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[245])))
	ny = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[296])))
	aH = Fn13650(m, bs+882432, g5, nv, nw, nx, ny)
	a = m.M
	if aH == 0 {
		e = 1
		f = 82
		goto a
	}
	nz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aH)
	a = m.M
	g6 = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[245])))
	nB = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[274])))
	nC = m.Env.PyDict_SetItem(m, nA, nB, aH)
	a = m.M
	if !(0 <= nC) {
		g7 = 0
		r = 82
		s = aH
		t = g5
		u = g7
		v = g7
		goto d
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < g8 {
		goto az
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = g9
	if g9 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
az:
	nD = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[261])))
	ai = Fn13645(m, nE)
	a = m.M
	if ai == 0 {
		goto aA
	}
	nF = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[297])))
	nG = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	hb = *(*int32)(unsafe.Add(a, uint32(nG)+72))
	if hb == 0 {
		goto b2
	}
	nH = m.T0[hb].(func(*base.Module, int32, int32) int32)(m, ai, ha)
	a = m.M
	a1 = nH
b3:
	if a1 != 0 {
		goto b4
	}
	hc = 0
	a8 = 95
	a9 = hc
	ba = ai
	bb = hc
	goto l
aA:
	e = 1
	f = 95
	goto a
b2:
	nI = m.Env.PyObject_GetAttr(m, ai, ha)
	a = m.M
	a1 = nI
	goto b3
b4:
	hd = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hd {
		goto aB
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = he
	if he != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aB:
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	a2 = Fn13652(m, a1, c+52, -2147483648)
	a = m.M
	hf = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < hf {
		goto aC
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = hg
	if hg != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aC:
	if a2 == 0 {
		goto aA
	}
	hh = 0
	hi = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[245])))
	nK = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[298])))
	nL = m.Env.PyDict_SetItem(m, nJ, nK, a2)
	a = m.M
	if !(hh <= nL) {
		hj = 0
		r = 95
		s = a2
		t = hh
		u = hj
		v = hj
		goto d
	}
	hk = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < hk {
		goto aD
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = hl
	if hl != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aD:
	cR = 0
	b6 = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[248])))
	hm = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[275])))
	nN = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[281])))
	nO = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[299])))
	b = Fn13648(m, cR, nM, hm, hm, nN, nO)
	a = m.M
	if b == 0 {
		e = 1
		f = 97
		goto a
	}
	d = m.Env.PyList_New(m, int32(0))
	a = m.M
	if d == 0 {
		hn = 0
		r = 97
		s = b
		t = cR
		u = hn
		v = hn
		goto d
	}
	ho = 100
	bt = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[300])))
	nQ = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[281])))
	nR = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[245])))
	nS = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[301])))
	aj = Fn13650(m, bt+882448, 1, nP, nQ, nR, nS)
	a = m.M
	if aj == 0 {
		n = ho
		o = b
		p = cR
		q = d
		goto c
	}
	nT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	nU = m.Env.PyList_Append(m, d, aj)
	a = m.M
	hp = 0
	nV = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[302])))
	nX = Fn13653(m, b, nW, aj)
	a = m.M
	if !(hp <= nX) {
		h = ho
		g = b
		i = hp
		j = d
		k = 0
		l = aj
		goto b
	}
	hq = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hq {
		goto aE
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hr
	if hr != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aE:
	cS = 0
	hs = 115
	bu = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[303])))
	nZ = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[281])))
	n0 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[245])))
	n1 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[304])))
	ak = Fn13650(m, bu+882464, cS, nY, nZ, n0, n1)
	a = m.M
	if ak == cS {
		n = hs
		o = b
		p = cS
		q = d
		goto c
	}
	n2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	n3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n4 = m.G9
	n5 = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[305])))
	if n3 != n4 {
		goto b5
	}
	n6 = m.Env.PyDict_SetItem(m, b, ht, ak)
	a = m.M
	hu = n6
b6:
	hv = 0
	if hv <= hu {
		goto b7
	}
	h = hs
	g = b
	i = hv
	j = d
	k = 0
	l = ak
	goto b
b5:
	n7 = m.Env.PyObject_SetItem(m, b, ht, ak)
	a = m.M
	hu = n7
	goto b6
b7:
	hw = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hw {
		goto aF
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hx
	if hx != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aF:
	cT = 0
	hy = 125
	bv = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[306])))
	n9 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[281])))
	oa = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[245])))
	ob = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[307])))
	al = Fn13650(m, bv+882480, cT, n8, n9, oa, ob)
	a = m.M
	if al == cT {
		n = hy
		o = b
		p = cT
		q = d
		goto c
	}
	oc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	od = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oe = m.G9
	of = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[308])))
	if od != oe {
		goto b8
	}
	og = m.Env.PyDict_SetItem(m, b, hz, al)
	a = m.M
	hA = og
b9:
	hB = 0
	if hB <= hA {
		goto ca
	}
	h = hy
	g = b
	i = hB
	j = d
	k = 0
	l = al
	goto b
b8:
	oh = m.Env.PyObject_SetItem(m, b, hz, al)
	a = m.M
	hA = oh
	goto b9
ca:
	hC = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hC {
		goto aG
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hD
	if hD != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aG:
	cU = 0
	hE = 128
	bw = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[309])))
	oj = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[281])))
	ok = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[245])))
	ol = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[310])))
	am = Fn13650(m, bw+882496, cU, oi, oj, ok, ol)
	a = m.M
	if am == cU {
		n = hE
		o = b
		p = cU
		q = d
		goto c
	}
	om = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	on = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oo = m.G9
	op = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[311])))
	if on != oo {
		goto cb
	}
	oq = m.Env.PyDict_SetItem(m, b, hF, am)
	a = m.M
	hG = oq
cc:
	hH = 0
	if hH <= hG {
		goto cd
	}
	h = hE
	g = b
	i = hH
	j = d
	k = 0
	l = am
	goto b
cb:
	or = m.Env.PyObject_SetItem(m, b, hF, am)
	a = m.M
	hG = or
	goto cc
cd:
	hI = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hI {
		goto aH
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hJ
	if hJ != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aH:
	cV = 0
	hK = 132
	bx = m.G1
	os = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[312])))
	ot = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[281])))
	ou = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[245])))
	ov = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[313])))
	an = Fn13650(m, bx+882512, cV, os, ot, ou, ov)
	a = m.M
	if an == cV {
		n = hK
		o = b
		p = cV
		q = d
		goto c
	}
	ow = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	ox = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oy = m.G9
	oz = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[314])))
	if ox != oy {
		goto ce
	}
	oA = m.Env.PyDict_SetItem(m, b, hL, an)
	a = m.M
	hM = oA
cf:
	hN = 0
	if hN <= hM {
		goto cg
	}
	h = hK
	g = b
	i = hN
	j = d
	k = 0
	l = an
	goto b
ce:
	oB = m.Env.PyObject_SetItem(m, b, hL, an)
	a = m.M
	hM = oB
	goto cf
cg:
	hO = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hO {
		goto aI
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hP
	if hP != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aI:
	cW = 0
	hQ = 135
	by = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[315])))
	oD = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[281])))
	oE = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[245])))
	oF = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[316])))
	R = Fn13650(m, by+882528, cW, oC, oD, oE, oF)
	a = m.M
	if R == cW {
		n = hQ
		o = b
		p = cW
		q = d
		goto c
	}
	oG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	oH = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(R)+64)) = cX
	hR = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < hR {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = hR + 1
ch:
	oI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oJ = m.G9
	oK = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[318])))
	if oI != oJ {
		goto ci
	}
	oL = m.Env.PyDict_SetItem(m, b, hS, R)
	a = m.M
	hT = oL
cj:
	hU = 0
	if hU <= hT {
		goto ck
	}
	h = hQ
	g = b
	i = hU
	j = d
	k = 0
	l = R
	goto b
ci:
	oM = m.Env.PyObject_SetItem(m, b, hS, R)
	a = m.M
	hT = oM
	goto cj
ck:
	hV = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hV {
		goto aJ
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hW
	if hW != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aJ:
	cY = 0
	cZ = 143
	bz = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[319])))
	oO = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[281])))
	oP = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[245])))
	oQ = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[320])))
	a3 = Fn13650(m, bz+882544, cY, oN, oO, oP, oQ)
	a = m.M
	if a3 == cY {
		n = cZ
		o = b
		p = cY
		q = d
		goto c
	}
	oR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a3
	hX = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hX
	oS = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[321])))
	aI = Fn13652(m, oT, c+52, -2147483647)
	a = m.M
	hY = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < hY {
		goto aK
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = hZ
	if hZ != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aK:
	if aI == 0 {
		n = cZ
		o = b
		p = hX
		q = d
		goto c
	}
	oU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oV = m.G9
	oW = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[322])))
	if oU != oV {
		goto cl
	}
	oX = m.Env.PyDict_SetItem(m, b, h0, aI)
	a = m.M
	h1 = oX
cm:
	h2 = 0
	if h2 <= h1 {
		goto cn
	}
	h = cZ
	g = b
	i = h2
	j = d
	k = 0
	l = aI
	goto b
cl:
	oY = m.Env.PyObject_SetItem(m, b, h0, aI)
	a = m.M
	h1 = oY
	goto cm
cn:
	h3 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < h3 {
		goto aL
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = h4
	if h4 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aL:
	c0 = 0
	c1 = 147
	bA = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[323])))
	o0 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[281])))
	o1 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[245])))
	o2 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[324])))
	a4 = Fn13650(m, bA+882560, c0, oZ, o0, o1, o2)
	a = m.M
	if a4 == c0 {
		n = c1
		o = b
		p = c0
		q = d
		goto c
	}
	o3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a4
	h5 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = h5
	o4 = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[321])))
	aJ = Fn13652(m, o5, c+52, -2147483647)
	a = m.M
	h6 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < h6 {
		goto aM
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = h7
	if h7 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aM:
	if aJ == 0 {
		n = c1
		o = b
		p = h5
		q = d
		goto c
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o7 = m.G9
	o8 = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[325])))
	if o6 != o7 {
		goto co
	}
	o9 = m.Env.PyDict_SetItem(m, b, h8, aJ)
	a = m.M
	h9 = o9
cp:
	ia = 0
	if ia <= h9 {
		goto cq
	}
	h = c1
	g = b
	i = ia
	j = d
	k = 0
	l = aJ
	goto b
co:
	pa = m.Env.PyObject_SetItem(m, b, h8, aJ)
	a = m.M
	h9 = pa
	goto cp
cq:
	ib = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ib {
		goto aN
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ic
	if ic != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aN:
	c2 = 0
	c3 = 156
	bB = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[326])))
	pc = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[281])))
	pd = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[245])))
	pe = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[327])))
	a5 = Fn13650(m, bB+882576, c2, pb, pc, pd, pe)
	a = m.M
	if a5 == c2 {
		n = c3
		o = b
		p = c2
		q = d
		goto c
	}
	pf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a5
	id = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = id
	pg = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[321])))
	aK = Fn13652(m, ph, c+52, -2147483647)
	a = m.M
	ie = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ie {
		goto aO
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ig
	if ig != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aO:
	if aK == 0 {
		n = c3
		o = b
		p = id
		q = d
		goto c
	}
	pi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pj = m.G9
	pk = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[328])))
	if pi != pj {
		goto cr
	}
	pl = m.Env.PyDict_SetItem(m, b, ih, aK)
	a = m.M
	ii = pl
cs:
	ij = 0
	if ij <= ii {
		goto ct
	}
	h = c3
	g = b
	i = ij
	j = d
	k = 0
	l = aK
	goto b
cr:
	pm = m.Env.PyObject_SetItem(m, b, ih, aK)
	a = m.M
	ii = pm
	goto cs
ct:
	ik = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ik {
		goto aP
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = il
	if il != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aP:
	c4 = 0
	im = 164
	bC = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[329])))
	po = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[281])))
	pp = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[245])))
	pq = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[330])))
	ao = Fn13650(m, bC+882592, c4, pn, po, pp, pq)
	a = m.M
	if ao == c4 {
		n = im
		o = b
		p = c4
		q = d
		goto c
	}
	pr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	ps = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pt = m.G9
	pu = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[331])))
	if ps != pt {
		goto cu
	}
	pv = m.Env.PyDict_SetItem(m, b, in, ao)
	a = m.M
	io = pv
cv:
	ip = 0
	if ip <= io {
		goto cw
	}
	h = im
	g = b
	i = ip
	j = d
	k = 0
	l = ao
	goto b
cu:
	pw = m.Env.PyObject_SetItem(m, b, in, ao)
	a = m.M
	io = pw
	goto cv
cw:
	iq = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < iq {
		goto aQ
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ir
	if ir != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aQ:
	c5 = 0
	is = 167
	bD = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[332])))
	py = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[281])))
	pz = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[245])))
	pA = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[333])))
	ap = Fn13650(m, bD+882608, c5, px, py, pz, pA)
	a = m.M
	if ap == c5 {
		n = is
		o = b
		p = c5
		q = d
		goto c
	}
	pB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	pC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pD = m.G9
	pE = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[334])))
	if pC != pD {
		goto cx
	}
	pF = m.Env.PyDict_SetItem(m, b, it, ap)
	a = m.M
	iu = pF
cy:
	iv = 0
	if iv <= iu {
		goto cz
	}
	h = is
	g = b
	i = iv
	j = d
	k = 0
	l = ap
	goto b
cx:
	pG = m.Env.PyObject_SetItem(m, b, it, ap)
	a = m.M
	iu = pG
	goto cy
cz:
	iw = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < iw {
		goto aR
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ix
	if ix != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aR:
	c6 = 0
	iy = 170
	bE = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[335])))
	pI = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[281])))
	pJ = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[245])))
	pK = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[336])))
	aq = Fn13650(m, bE+882624, c6, pH, pI, pJ, pK)
	a = m.M
	if aq == c6 {
		n = iy
		o = b
		p = c6
		q = d
		goto c
	}
	pL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	pM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pN = m.G9
	pO = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[337])))
	if pM != pN {
		goto cA
	}
	pP = m.Env.PyDict_SetItem(m, b, iz, aq)
	a = m.M
	iA = pP
cB:
	iB = 0
	if iB <= iA {
		goto cC
	}
	h = iy
	g = b
	i = iB
	j = d
	k = 0
	l = aq
	goto b
cA:
	pQ = m.Env.PyObject_SetItem(m, b, iz, aq)
	a = m.M
	iA = pQ
	goto cB
cC:
	iC = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < iC {
		goto aS
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = iD
	if iD != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aS:
	c7 = 0
	c8 = 173
	bF = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[338])))
	pS = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[281])))
	pT = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[245])))
	pU = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[339])))
	E = Fn13650(m, bF+882640, c7, pR, pS, pT, pU)
	a = m.M
	if E == c7 {
		n = c8
		o = b
		p = c7
		q = d
		goto c
	}
	pV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	c9 = 0
	pW = m.G1
	pX = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[295])))
	iE = m.Env.PyObject_CallObject(m, pX, c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+56)) = iE
	if iE == 0 {
		h = c8
		g = b
		i = c9
		j = d
		k = 0
		l = E
		goto b
	}
	iF = m.Env.PyFloat_FromDouble(m, float64(0.01))
	a = m.M
	if iF == 0 {
		h = 175
		g = b
		i = c9
		j = d
		k = 0
		l = E
		goto b
	}
	pY = *(*int32)(unsafe.Add(a, uint32(E)+56))
	*(*int32)(unsafe.Add(a, uint32(pY)+8)) = iF
	pZ = m.G2
	*(*int32)(unsafe.Add(a, uint32(E)+72)) = pZ + 8309
	p0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p1 = m.G9
	p2 = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[340])))
	if p0 != p1 {
		goto cD
	}
	p3 = m.Env.PyDict_SetItem(m, b, iG, E)
	a = m.M
	iH = p3
cE:
	iI = 0
	if iI <= iH {
		goto cF
	}
	h = c8
	g = b
	i = iI
	j = d
	k = 0
	l = E
	goto b
cD:
	p4 = m.Env.PyObject_SetItem(m, b, iG, E)
	a = m.M
	iH = p4
	goto cE
cF:
	iJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iJ {
		goto aT
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = iK
	if iK != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aT:
	b7 = 234
	S = m.Env.PyDict_New(m)
	a = m.M
	if S == 0 {
		n = b7
		o = b
		p = 0
		q = d
		goto c
	}
	iL = 0
	p5 = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[325])))
	p7 = m.G5
	p8 = m.Env.PyDict_SetItem(m, S, p6, p7)
	a = m.M
	if !(iL <= p8) {
		h = b7
		g = b
		i = iL
		j = d
		k = 0
		l = S
		goto b
	}
	iM = 0
	bG = m.G1
	p9 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[341])))
	qa = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[281])))
	qb = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[245])))
	qc = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[342])))
	T = Fn13650(m, bG+882656, iM, p9, qa, qb, qc)
	a = m.M
	if T == 0 {
		h = b7
		g = b
		i = iM
		j = d
		k = 0
		l = S
		goto b
	}
	qd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+68)) = S
	bH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bH {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bH + 1
	if bH == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bH
	if bH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
q:
	qe = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qf = m.G9
	qg = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[343])))
	if qe != qf {
		goto cG
	}
	qh = m.Env.PyDict_SetItem(m, b, iN, T)
	a = m.M
	iO = qh
cH:
	iP = 0
	if iP <= iO {
		goto cI
	}
	h = b7
	g = b
	i = T
	j = d
	k = 0
	l = iP
	goto b
cG:
	qi = m.Env.PyObject_SetItem(m, b, iN, T)
	a = m.M
	iO = qi
	goto cH
cI:
	iQ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < iQ {
		goto aU
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = iR
	if iR != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aU:
	da = 0
	db = 241
	bI = m.G1
	qj = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[344])))
	qk = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[281])))
	ql = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[245])))
	qm = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[345])))
	F = Fn13650(m, bI+882672, da, qj, qk, ql, qm)
	a = m.M
	if F == da {
		jz = db
		jA = b
		jB = d
		jC = da
		goto aa
	}
	qn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	dc = 0
	qo = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[295])))
	iS = m.Env.PyObject_CallObject(m, qp, dc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+56)) = iS
	if iS == 0 {
		h = db
		g = b
		i = F
		j = d
		k = 0
		l = dc
		goto b
	}
	iT = m.Env.PyFloat_FromDouble(m, float64(0.01))
	a = m.M
	if iT == 0 {
		h = 242
		g = b
		i = F
		j = d
		k = 0
		l = dc
		goto b
	}
	qq = *(*int32)(unsafe.Add(a, uint32(F)+56))
	*(*int32)(unsafe.Add(a, uint32(qq)+8)) = iT
	qr = m.G2
	*(*int32)(unsafe.Add(a, uint32(F)+72)) = qr + 8310
	qs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qt = m.G9
	qu = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[346])))
	if qs != qt {
		goto cJ
	}
	qv = m.Env.PyDict_SetItem(m, b, iU, F)
	a = m.M
	iV = qv
cK:
	iW = 0
	if iW <= iV {
		goto cL
	}
	h = db
	g = b
	i = F
	j = d
	k = 0
	l = iW
	goto b
cJ:
	qw = m.Env.PyObject_SetItem(m, b, iU, F)
	a = m.M
	iV = qw
	goto cK
cL:
	iX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < iX {
		goto aV
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = iY
	if iY != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aV:
	dd = 0
	iZ = 273
	bJ = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[347])))
	qy = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[281])))
	qz = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[245])))
	qA = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[348])))
	ar = Fn13650(m, bJ+882688, dd, qx, qy, qz, qA)
	a = m.M
	if ar == dd {
		n = iZ
		o = b
		p = dd
		q = d
		goto c
	}
	qB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	qC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qD = m.G9
	qE = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(qE)+uint32(_consts[349])))
	if qC != qD {
		goto cM
	}
	qF = m.Env.PyDict_SetItem(m, b, i0, ar)
	a = m.M
	i1 = qF
cN:
	i2 = 0
	if i2 <= i1 {
		goto cO
	}
	h = iZ
	g = b
	i = ar
	j = d
	k = 0
	l = i2
	goto b
cM:
	qG = m.Env.PyObject_SetItem(m, b, i0, ar)
	a = m.M
	i1 = qG
	goto cN
cO:
	i3 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < i3 {
		goto aW
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = i4
	if i4 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aW:
	i5 = m.G1
	qH = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[248])))
	qI = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[275])))
	qJ = m.G8
	as = Fn13649(m, qJ, qI, qH, b)
	a = m.M
	if as == 0 {
		n = 97
		o = b
		p = 0
		q = d
		goto c
	}
	qK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	Fn13656(m, d, as)
	a = m.M
	i6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i6 {
		goto aX
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i7
	if i7 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aX:
	i8 = 0
	i9 = m.G1
	qL = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[245])))
	qM = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[275])))
	qN = m.Env.PyDict_SetItem(m, qL, qM, as)
	a = m.M
	if !(i8 <= qN) {
		r = 97
		s = b
		t = as
		u = 0
		v = i8
		goto d
	}
	ja = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ja {
		goto aY
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = jb
	if jb != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aY:
	jc = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < jc {
		goto aZ
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = jd
	if jd != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aZ:
	qO = m.G1
	qP = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[263])))
	at = Fn13645(m, qP)
	a = m.M
	if at == 0 {
		goto a0
	}
	qQ = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[350])))
	qR = *(*int32)(unsafe.Add(a, uint32(at)+4))
	jf = *(*int32)(unsafe.Add(a, uint32(qR)+72))
	if jf == 0 {
		goto cP
	}
	qS = m.T0[jf].(func(*base.Module, int32, int32) int32)(m, at, je)
	a = m.M
	U = qS
cQ:
	if U != 0 {
		goto cR
	}
	de = 0
	V = 289
	W = de
	X = at
	Y = de
	Z = de
	goto h
a0:
	e = 1
	f = 289
	goto a
cP:
	qT = m.Env.PyObject_GetAttr(m, at, je)
	a = m.M
	U = qT
	goto cQ
cR:
	jg = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jg {
		goto a1
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = jh
	if jh != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
a1:
	qU = m.G1
	qV = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[275])))
	aL = Fn13645(m, qV)
	a = m.M
	if aL == 0 {
		b9 = 289
		ca = 0
		cb = U
		goto bE
	}
	ji = 289
	jj = 0
	qW = m.G1
	qX = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[276])))
	a6 = Fn13645(m, qX)
	a = m.M
	if a6 == 0 {
		V = ji
		W = jj
		X = aL
		Y = 0
		Z = U
		goto h
	}
	qY = m.G1
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[277])))
	bK = Fn13645(m, qZ)
	a = m.M
	if bK == 0 {
		V = ji
		W = jj
		X = aL
		Y = a6
		Z = U
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bK
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = a6
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aL
	b8 = Fn13652(m, U, c+48|4, -2147483645)
	a = m.M
	jk = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < jk {
		goto a2
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = jl
	if jl != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
a2:
	jm = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < jm {
		goto a3
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = jn
	if jn != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
a3:
	jo = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < jo {
		goto a4
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = jp
	if jp != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
a4:
	jq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < jq {
		goto a5
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = jr
	if jr != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
a5:
	if b8 == 0 {
		goto a0
	}
	js = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < js {
		goto a6
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = jt
	if jt != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
a6:
	a7 = m.Env.PyDict_New(m)
	a = m.M
	if a7 == 0 {
		goto e
	}
	ju = 0
	jv = m.G1
	q0 = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[245])))
	q1 = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[351])))
	q2 = m.Env.PyDict_SetItem(m, q0, q1, a7)
	a = m.M
	if !(ju <= q2) {
		jw = 0
		r = 1
		s = a7
		t = ju
		u = jw
		v = jw
		goto d
	}
	jx = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < jx {
		goto f
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = jy
	if jy != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	goto f
bb:
	ra = m.Env.PyErr_Occurred(m)
	a = m.M
	if ra != 0 {
		goto f
	}
	rb = m.G1
	rc = m.G3
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	m.Env.PyErr_SetString(m, rd, rb+26588)
	a = m.M
	goto f
bd:
	j0 = 0
	goto be
}
