//go:build !arm64 && !amd64

package p30

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p29"
	"unsafe"
)

func Fn332(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, c, g, d, e, h, i, j, k, l int32
	b = 0
	switch l2 + -1 {
	case 0:
		d = b
		e = b
		goto a
	case 1:
		c = b
		goto b
	case 2:
		goto c
	default:
	}
	j = m.G1
	k = m.G10
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+20999)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn333(m, l0, h, d, e)
	a = m.M
	return i
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = g
	e = c
	goto a
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = f
	goto b
}
func Fn643(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d5, oF, b, fn, d6, d7, fo, d8, fp, d9, fq, ea, oG, oH, fr, oI int32
	var fs, oJ, ft, da, oK, eb, oL, db, fu, ec, ed, fv, ee, fw, oM, fx int32
	var oN, fy, cm, oO, fz, fA, oP, oQ, oR, L, aL, fB, g, fC, fD, oS int32
	var ef, oT, cn, fE, fF, oU, oV, oW, fG, U, oX, oY, eg, eh, fH, fI int32
	var fJ, fK, co, fL, bi, fM, c, fN, fO, fP, fQ, cp, fR, fS, oZ, cq int32
	var fT, o0, fU, o1, ei, o2, cr, fV, fW, o3, o4, o5, o6, o7, fX, V int32
	var o8, o9, ej, ek, fY, fZ, f0, f1, cs, f2, bj, f3, f4, f5, f6, f7 int32
	var f8, f9, pa, pb, ga, pc, gb, pd, d, pe, gc, pf, gd, pg, ph, ah int32
	var pi, ge, pj, gf, pk, pl, aM, gg, gh, gi, e, aN, gj, gk, gl, gm int32
	var pm, gn, pn, gp, po, pp, N, el, pq, pr, ps, pt, gq, gr, gs, gt int32
	var gu, pu, gv, pv, gw, pw, px, O, py, pz, pA, pB, gx, gy, gz, gA int32
	var gB, gC, gD, ai, gE, pC, pD, gF, l, gG, gH, pE, pF, pG, pH, gI int32
	var gJ, gK, gL, gM, em, pI, pJ, Q, gN, gO, pK, pL, pM, pN, gP, gQ int32
	var gR, gS, gT, gU, en, pO, pP, R, gV, gW, pQ, pR, pS, pT, gX, gY int32
	var gZ, g0, g1, g2, pU, pV, ct, W, g3, pW, pX, g4, g5, g6, g7, g8 int32
	var g9, ha, dc, pY, pZ, S, hb, hc, p0, p1, p2, p3, hd, he, hf, hg int32
	var hh, p4, p5, bk, hi, hj, hk, hl, eo, p6, p7, T, hm, hn, p8, p9 int32
	var qa, qb, ho, hp, hq, hr, hs, ht, qc, qd, cu, hu, qe, qf, dd, hv int32
	var hw, hx, hy, hz, hA, hB, qg, qh, X, hC, ep, qi, qj, cv, hD, hE int32
	var hF, hG, hH, hI, qk, ql, eq, er, hJ, hK, hL, hM, cw, es, hN, hO int32
	var qm, qn, hP, hQ, hR, hS, hT, hU, hV, bl, hW, hX, hY, hZ, h0, aO int32
	var h1, bm, f, qo, qp, qq, qr, h2, h3, h4, qs, qt, qu, h5, qv, h6 int32
	var h7, qw, h8, h9, ia, qx, ib, qy, ic, qz, qA, aj, qB, id, qC, ie int32
	var qD, qE, aP, ig, ih, ii, ij, ik, il, im, in, qF, et, io, qG, qH int32
	var qI, ip, qJ, iq, qK, qL, aQ, ir, is, it, qM, iu, qN, iv, qO, qP int32
	var aR, iw, ix, iy, aS, qQ, iz, qR, iA, qS, qT, aT, bn, cx, iB, iC int32
	var iD, iE, iF, qU, qV, h, iG, iH, qW, iI, qX, iJ, qY, qZ, ak, de int32
	var q0, iK, q1, iL, q2, q3, aU, iM, iN, bo, iO, iP, iQ, iR, iS, iT int32
	var eu, iU, iV, iW, iX, iY, k, ev, iZ, i0, q4, q5, al, q6, q7, ew int32
	var ex, i1, i2, i3, i4, cy, ey, i5, i6, i, i7, i8, i9, ja, df, q8 int32
	var q9, am, ra, rb, ez, eA, jb, jc, jd, je, cz, eB, jf, jg, j, jh int32
	var ji, dg, rc, rd, jj, re, dh, rf, di, rg, rh, an, jk, ri, rj, rk int32
	var bp, jl, aV, jm, jn, jo, jp, rl, jq, rm, jr, rn, ro, aW, js, eC int32
	var p, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG, rp int32
	var rq, jH, jI, dj, jJ, rr, jK, eD, jL, jM, cA, rs, rt, ru, rv, eE int32
	var jN, jO, jP, rw, rx, ry, dk, jQ, eF, jR, jS, eG, jT, cB, cC, jU int32
	var jV, J, jW, jX, rz, eH, ao, cD, jY, rA, rB, jZ, j0, rC, rD, P int32
	var rE, j1, rF, j2, rG, rH, Y, cE, eI, bq, j3, j4, j5, j6, j7, j8 int32
	var j9, ka, kb, kc, rI, rJ, rK, br, kd, ke, kf, kg, bs, kh, ki, kj int32
	var kk, kl, q, km, kn, ko, kp, kq, kr, rL, rM, ks, kt, dl, ku, rN int32
	var kv, eJ, kw, kx, cF, rO, rP, rQ, rR, eK, ky, kz, kA, rS, rT, rU int32
	var dm, kB, eL, kC, kD, eM, kE, cG, cH, kF, kG, K, kH, kI, rV, eN int32
	var ap, cI, kJ, rW, rX, kK, kL, kM, dn, do, dp, n, o, rY, rZ, r0 int32
	var r1, kN, kO, r2, r3, bt, eO, r4, r5, kP, kQ, kR, r6, r7, kS, kT int32
	var kU, kV, r8, kW, r9, kX, sa, sb, aq, sc, kY, sd, kZ, se, sf, aX int32
	var k0, Z, k1, k2, k3, k4, k5, k6, k7, aa, ab, sg, sh, bu, si, sj int32
	var k8, k9, la, lb, sk, sl, dq, lc, ld, sm, sn, le, dr, lf, lg, lh int32
	var li, lj, lk, ll, lm, ln, lo, lp, lq, lr, so, ls, lt, sp, sq, sr int32
	var eP, eQ, lu, lv, lw, lx, ly, lz, lA, lB, lC, lD, lE, lF, ss, lG int32
	var lH, st, su, sv, ds, dt, du, lI, lJ, lK, lL, lM, lN, lO, eR, lP int32
	var lQ, eS, lR, eT, lS, dv, ar, ac, as, at, au, av, I, lT, sw, sx int32
	var ad, sy, sz, lU, lV, lW, bv, sA, sB, eU, eV, lX, lY, lZ, l4, l5 int32
	var eW, l6, cJ, ae, l7, l8, l9, ma, mb, sC, sD, mc, md, me, eX, eY int32
	var eZ, e0, e1, e2, e3, e4, mf, mg, mh, mi, mj, mk, ml, mm, mn, mo int32
	var mp, mq, mr, ms, mt, mu, mv, mw, mx, my, mz, mA, mB, mC, mD, mE int32
	var mF, e5, dw, dx, dy, dz, dA, dB, cK, cL, cM, cN, cO, cP, cQ, cR int32
	var cS, mG, mH, mI, mJ, mK, mL, mM, mN, mO, mP, mQ, mR, mS, mT, mU int32
	var mV, mW, mX, mY, mZ, m0, m1, aw, af, ax, ay, az, aA, aB, aC, aD int32
	var aE, aF, aG, aH, m2, m3, e6, bw, bx, by, bz, bA, bB, bC, bD, bE int32
	var bF, bG, bH, bI, m4, m5, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, a9, m6, dC, sE, sF, cT, m7, m8, aI, m9, sG, sH, na, nb, nc int32
	var nd, ne, nf, sI, sJ, cU, ng, sK, sL, nh, ni, nj, nk, nl, nm, E int32
	var F, G, H, e7, nn, no, np, nq, nr, ns, nt, nu, nv, nw, nx, dD int32
	var ny, nz, nA, nB, nC, nD, nE, nF, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var bR, bS, bT, bU, nG, nH, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, nI, nJ, dE, dF int32
	var dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, b6, nK int32
	var nL, nM, b7, e8, e9, nN, nO, nP, aJ, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, nQ, aK, nR, nS, nT, nU, nV, nW, nX, nY int32
	var nZ, n0, n1, n2, n3, n4, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj int32
	var fk, fl, fm, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck int32
	var n5, n6, dU, dV, dW, ba, dX, bb, bc, bd, be, bf, bg, bh, n7, n8 int32
	var n9, oa, ob, oc, od, oe, of, og, oh, oi, oj, ok, ol, om, c6, ag int32
	var c7, cl, on, oo, op, oq, dY, or, os, dZ, ot, ou, d0, ov, ow, ox int32
	var d1, sM, sN, sO, d2, oy, oz, d3, oA, oB, d4, oC, oD, oE, c8, c9 int32
	var sP, sQ int64
	_, _, _, _, _, _, _, _, _ = oO, oR, rv, ry, rR, rU, sr, sv, sO
	d5 = 0
	oF = m.G0
	b = oF - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 0
	fn = m.G1
	sP = *(*int64)(unsafe.Add(a, uint32(fn)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = sP
	sQ = *(*int64)(unsafe.Add(a, uint32(fn)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = sQ
	if l3 == d5 {
		goto O
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d6 < 0 {
		goto q
	}
	if d6 == 0 {
		goto O
	}
	switch l2 {
	case 0:
		goto P
	case 1:
		goto Q
	case 2:
		goto R
	case 3:
		goto cc
	default:
	}
cd:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	cm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cm + 94861
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cm + 30434
	oO = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ce
	}
	fz = cm + 6331
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fz
	if l2 < 2 {
		goto cg
	}
	fA = 3
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fA
	oP = m.G10
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	oR = m.Env.PyErr_Format(m, oQ, cm+123345, b)
	a = m.M
g:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if d3 == 0 {
		goto r
	}
	oA = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < oA {
		goto r
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = oB
	if oB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
r:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if d4 == 0 {
		goto s
	}
	oC = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < oC {
		goto s
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = oD
	if oD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
s:
	oE = m.G1
	Fn388(m, oE+94805, 1369, oE+2422)
	a = m.M
	c8 = b
	c9 = 0
h:
	m.G0 = c8 + 192
	return c9
q:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if d2 == 0 {
		goto g
	}
	oy = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < oy {
		goto g
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = oz
	if oz != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
	goto g
S:
	*(*int32)(unsafe.Add(a, uint32(b+144))) = ox
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 2
	d1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d1 + 94861
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d1 + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d1 + 30434
	sM = m.G10
	sN = *(*int32)(unsafe.Add(a, uint32(sM)))
	sO = m.Env.PyErr_Format(m, sN, d1+123345, b+128)
	a = m.M
	goto q
e:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+164))
	fB = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fB {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = fB + 1
ci:
	g = *(*int32)(unsafe.Add(a, uint32(b)+160))
	fC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fC {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = fC + 1
cj:
	fD = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[2])))
	ef = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[3])))
	oT = *(*int32)(unsafe.Add(a, uint32(ef)+12))
	cn = m.Env.X_PyDict_GetItem_KnownHash(m, oS, ef, oT)
	a = m.M
	if cn == 0 {
		goto ck
	}
	fE = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < fE {
		U = cn
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = fE + 1
	U = cn
T:
	oX = *(*int32)(unsafe.Add(a, uint32(U)+4))
	oY = m.G43
	if oX == oY {
		goto cl
	}
	co = U
	fL = b + 180
	bi = 0
	fM = -2147483647
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bi
	c = Fn399(m, co, fL, fM)
	a = m.M
	if bi == 0 {
		goto t
	}
	fN = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fN {
		goto t
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fO
	if fO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
t:
	fP = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < fP {
		goto U
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = fQ
	if fQ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
U:
	cp = 0
	if c == cp {
		nQ = cp
		goto V
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fR {
		goto W
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fS
	if fS != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
W:
	oZ = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[4])))
	if c != cq {
		goto cn
	}
	fT = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < fT {
		c6 = c
		ag = b
		c7 = L
		cl = cq
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = fT + 1
	c6 = c
	ag = b
	c7 = L
	cl = cq
X:
	on = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < on {
		goto Y
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = oo
	if oo != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
Y:
	op = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < op {
		goto Z
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = oq
	if oq != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
Z:
	dY = *(*int32)(unsafe.Add(a, uint32(ag)+160))
	if dY == 0 {
		goto u
	}
	or = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < or {
		goto u
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = os
	if os != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
u:
	dZ = *(*int32)(unsafe.Add(a, uint32(ag)+164))
	if dZ == 0 {
		goto v
	}
	ot = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < ot {
		goto v
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = ou
	if ou != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
v:
	d0 = *(*int32)(unsafe.Add(a, uint32(ag)+168))
	if d0 == 0 {
		c8 = ag
		c9 = cl
		goto h
	}
	ov = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < ov {
		c8 = ag
		c9 = cl
		goto h
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = ow
	if ow != 0 {
		c8 = ag
		c9 = cl
		goto h
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
	c8 = ag
	c9 = cl
	goto h
O:
	switch l2 + -2 {
	case 0:
		ec = d5
		goto aa
	case 1:
		goto co
	default:
		goto cd
	}
P:
	ea = 0
	oG = m.G1
	oH = Fn524(m, l3, l1+l2<<2, b+176, ea, b+160, l2, d6, oG+94861, ea)
	a = m.M
	if oH < ea {
		goto q
	}
	fr = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if fr != 0 {
		da = fr
		goto cp
	}
	oI = m.G5
	fs = *(*int32)(unsafe.Add(a, uint32(oI)))
	if 1073741823 < fs {
		goto cq
	}
	oJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(oJ))) = fs + 1
cq:
	ft = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ft
	da = ft
cp:
	if 1 < uint32(l2) {
		L = da
		goto e
	}
	oK = *(*int32)(unsafe.Add(a, uint32(b+160+l2<<2)))
	if oK == 0 {
		ox = l2
		goto S
	}
	eb = l2 + 1
	if eb == 2 {
		L = da
		goto e
	}
	oL = *(*int32)(unsafe.Add(a, uint32(b+160+eb<<2)))
	if oL == 0 {
		ox = eb
		goto S
	}
	L = da
	goto e
Q:
	d9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	fq = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < fq {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = fq + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d9
	goto P
R:
	d8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < fp {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = fp + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d8
	goto Q
cc:
	d7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fo = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < fo {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = fo + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d7
	goto R
aa:
	ed = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < fv {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = fv + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(l1)))
	fw = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < fw {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(ee))) = fw + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ee
	if ec != 0 {
		L = ec
		goto e
	}
	oM = m.G5
	fx = *(*int32)(unsafe.Add(a, uint32(oM)))
	if 1073741823 < fx {
		goto cw
	}
	oN = m.G5
	*(*int32)(unsafe.Add(a, uint32(oN))) = fx + 1
cw:
	fy = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fy
	L = fy
	goto e
co:
	db = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fu = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < fu {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = fu + 1
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = db
	ec = db
	goto aa
ce:
	fz = cm + 7301
	goto cf
cg:
	fA = 2
	goto ch
i:
	if ba == 0 {
		goto w
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < n7 {
		goto w
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = n8
	if n8 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
w:
	if bd == 0 {
		goto x
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < n9 {
		goto x
	}
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = oa
	if oa != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
x:
	if bh == 0 {
		goto y
	}
	ob = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ob {
		goto y
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = oc
	if oc != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
y:
	if be == 0 {
		goto z
	}
	od = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < od {
		goto z
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = oe
	if oe != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
z:
	if bf == 0 {
		goto A
	}
	of = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < of {
		goto A
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = og
	if og != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
A:
	if bg == 0 {
		goto B
	}
	oh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < oh {
		goto B
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = oi
	if oi != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
B:
	if bc == 0 {
		goto C
	}
	oj = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < oj {
		goto C
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ok
	if ok != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
C:
	if bb == 0 {
		goto D
	}
	ol = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ol {
		goto D
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = om
	if om != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
D:
	c6 = dU
	ag = dV
	c7 = dW
	cl = dX
	goto X
j:
	n5 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < n5 {
		dU = b8
		dV = b9
		dW = ca
		ba = cb
		dX = cc
		bb = cd
		bc = ce
		bd = cg
		be = ch
		bf = ci
		bg = cj
		bh = ck
		goto i
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = n6
	if n6 != 0 {
		dU = b8
		dV = b9
		dW = ca
		ba = cb
		dX = cc
		bb = cd
		bc = ce
		bd = cg
		be = ch
		bf = ci
		bg = cj
		bh = ck
		goto i
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
	dU = b8
	dV = b9
	dW = ca
	ba = cb
	dX = cc
	bb = cd
	bc = ce
	bd = cg
	be = ch
	bf = ci
	bg = cj
	bh = ck
	goto i
ab:
	if fh == 0 {
		dU = fa
		dV = fb
		dW = fc
		ba = fd
		dX = fe
		bb = ff
		bc = fg
		bd = fi
		be = fj
		bf = fk
		bg = fl
		bh = fm
		goto i
	}
	b8 = fa
	b9 = fb
	ca = fc
	cb = fd
	cc = fe
	cd = ff
	ce = fg
	cf = fh
	cg = fi
	ch = fj
	ci = fk
	cj = fl
	ck = fm
	goto j
ac:
	n4 = m.G1
	Fn388(m, n4+94805, nV, n4+2422)
	a = m.M
	fa = nR
	fb = nS
	fc = nT
	fd = nU
	fe = 0
	ff = nW
	fg = nX
	fh = nY
	fi = nZ
	fj = n0
	fk = n1
	fl = n2
	fm = n3
	goto ab
V:
	aK = 0
	nR = aL
	nS = b
	nT = L
	nU = aK
	nV = 1371
	nW = nQ
	nX = aK
	nY = aK
	nZ = aK
	n0 = aK
	n1 = aK
	n2 = aK
	n3 = aK
	goto ac
ad:
	nQ = 0
	goto V
ck:
	fF = m.Env.PyErr_Occurred(m)
	a = m.M
	if fF == 0 {
		goto cy
	}
	oU = m.G11
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	oW = m.Env.PyErr_GivenExceptionMatches(m, fF, oV)
	a = m.M
	if oW == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cy:
	fG = Fn410(m, ef)
	a = m.M
	if fG == 0 {
		goto ad
	}
	U = fG
	goto T
cl:
	eg = *(*int32)(unsafe.Add(a, uint32(U)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(U)+12))
	fH = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < fH {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(eh))) = fH + 1
cz:
	fI = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < fI {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(eg))) = fI + 1
cA:
	fJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fJ {
		goto ae
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fK
	if fK != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ae:
	co = eg
	fL = b + 176
	bi = eh
	fM = 2
	goto cm
cn:
	o0 = m.G5
	if L != o0 {
		d = L
		goto af
	}
	fU = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[2])))
	ei = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[5])))
	o2 = *(*int32)(unsafe.Add(a, uint32(ei)+12))
	cr = m.Env.X_PyDict_GetItem_KnownHash(m, o1, ei, o2)
	a = m.M
	if cr == 0 {
		goto cB
	}
	fV = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < fV {
		V = cr
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = fV + 1
	V = cr
ag:
	o8 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	o9 = m.G43
	if o8 == o9 {
		goto cC
	}
	cs = V
	f2 = b + 180
	bj = 0
	f3 = -2147483648
cD:
	f4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = f4
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bj
	f5 = Fn399(m, cs, f2, f3)
	a = m.M
	if bj == f4 {
		goto E
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < f6 {
		goto E
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = f7
	if f7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
E:
	f8 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < f8 {
		goto ah
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = f9
	if f9 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
ah:
	pa = m.G5
	if f5 != 0 {
		goto cE
	}
	e8 = pa
	e9 = 0
ai:
	nN = e8
	nO = 1376
	nP = e9
cF:
	aJ = 0
	r = c
	s = b
	t = nN
	u = aJ
	v = nO
	w = nP
	x = aJ
	y = aJ
	z = aJ
	A = aJ
	B = aJ
	C = aJ
	D = aJ
a:
	nR = r
	nS = s
	nT = t
	nU = u
	nV = v
	nW = w
	nX = x
	nY = y
	nZ = z
	n0 = A
	n1 = B
	n2 = C
	n3 = D
	goto ac
af:
	pe = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[6])))
	pf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(pf)+72))
	if gd == 0 {
		goto cG
	}
	pg = m.T0[gd].(func(*base.Module, int32, int32) int32)(m, g, gc)
	a = m.M
	ah = pg
cH:
	if ah != 0 {
		goto cI
	}
	nN = d
	nO = 1378
	nP = cp
	goto cF
cB:
	fW = m.Env.PyErr_Occurred(m)
	a = m.M
	if fW == 0 {
		goto cJ
	}
	o3 = m.G11
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	o5 = m.G5
	o6 = m.Env.PyErr_GivenExceptionMatches(m, fW, o4)
	a = m.M
	if o6 == 0 {
		e8 = o5
		e9 = cp
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cJ:
	o7 = m.G5
	fX = Fn410(m, ei)
	a = m.M
	if fX == 0 {
		e8 = o7
		e9 = cp
		goto ai
	}
	V = fX
	goto ag
cC:
	ej = *(*int32)(unsafe.Add(a, uint32(V)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(V)+12))
	fY = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < fY {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(ek))) = fY + 1
cK:
	fZ = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < fZ {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(ej))) = fZ + 1
cL:
	f0 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < f0 {
		goto aj
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = f1
	if f1 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aj:
	cs = ej
	f2 = b + 176
	bj = ek
	f3 = 1
	goto cD
cE:
	pb = m.G5
	ga = *(*int32)(unsafe.Add(a, uint32(pb)))
	if 1073741823 < ga {
		goto ak
	}
	pc = m.G5
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(pc))) = gb
	if gb != 0 {
		goto ak
	}
	pd = m.G5
	m.Env.X_Py_Dealloc(m, pd)
	a = m.M
ak:
	d = f5
	goto af
cG:
	ph = m.Env.PyObject_GetAttr(m, g, gc)
	a = m.M
	ah = ph
	goto cH
cI:
	pi = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[6])))
	pj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gf = *(*int32)(unsafe.Add(a, uint32(pj)+72))
	if gf == 0 {
		goto cM
	}
	pk = m.T0[gf].(func(*base.Module, int32, int32) int32)(m, c, ge)
	a = m.M
	aM = pk
cN:
	gg = 1378
	gh = 0
	if aM != 0 {
		goto cO
	}
	gi = 0
	dw = ah
	dx = gh
	dy = gg
	dz = gi
	dA = gi
F:
	dB = 0
	cK = dw
	cL = dx
	cM = dy
	cN = dz
	cO = dA
	cP = dB
	cQ = dB
	cR = dB
	cS = dB
k:
	mG = cK
	mH = 0
	mI = cL
	mJ = cM
	mK = cN
	mL = cO
	mM = cP
	mN = cQ
	mO = cR
	mP = cS
cP:
	mQ = mG
	mR = mH
	mS = mI
	mT = mJ
	mU = 0
	mV = mK
	mW = mL
	mX = mM
	mY = mN
	mZ = mO
	m0 = mP
cQ:
	m1 = 0
	aw = m1
	af = mQ
	ax = mR
	ay = mS
	az = mT
	aA = mU
	aB = mV
	aC = mW
	aD = mX
	aE = mY
	aF = mZ
	aG = m0
	aH = m1
d:
	m2 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < m2 {
		goto al
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = m3
	if m3 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
al:
	e6 = 0
	if aA == e6 {
		aY = aw
		aZ = ax
		a0 = ay
		a1 = az
		a2 = aB
		a3 = aC
		a4 = aD
		a5 = aE
		a6 = aF
		a7 = aG
		a8 = aH
		a9 = e6
		goto f
	}
	bw = aw
	bx = ax
	by = ay
	bz = az
	bA = aA
	bB = aB
	bC = aC
	bD = aD
	bE = aE
	bF = aF
	bG = aG
	bH = aH
	bI = e6
G:
	m4 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < m4 {
		aY = bw
		aZ = bx
		a0 = by
		a1 = bz
		a2 = bB
		a3 = bC
		a4 = bD
		a5 = bE
		a6 = bF
		a7 = bG
		a8 = bH
		a9 = bI
		goto f
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = m5
	if m5 != 0 {
		aY = bw
		aZ = bx
		a0 = by
		a1 = bz
		a2 = bB
		a3 = bC
		a4 = bD
		a5 = bE
		a6 = bF
		a7 = bG
		a8 = bH
		a9 = bI
		goto f
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	aY = bw
	aZ = bx
	a0 = by
	a1 = bz
	a2 = bB
	a3 = bC
	a4 = bD
	a5 = bE
	a6 = bF
	a7 = bG
	a8 = bH
	a9 = bI
f:
	if aY == 0 {
		bV = aZ
		bW = a0
		bX = a1
		bY = a2
		bZ = a3
		b0 = a4
		b1 = a5
		b2 = a6
		b3 = a7
		b4 = a8
		b5 = a9
		goto l
	}
	bJ = aY
	bK = aZ
	bL = a0
	bM = a1
	bN = a2
	bO = a3
	bP = a4
	bQ = a5
	bR = a6
	bS = a7
	bT = a8
	bU = a9
H:
	nG = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < nG {
		bV = bK
		bW = bL
		bX = bM
		bY = bN
		bZ = bO
		b0 = bP
		b1 = bQ
		b2 = bR
		b3 = bS
		b4 = bT
		b5 = bU
		goto l
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = nH
	if nH != 0 {
		bV = bK
		bW = bL
		bX = bM
		bY = bN
		bZ = bO
		b0 = bP
		b1 = bQ
		b2 = bR
		b3 = bS
		b4 = bT
		b5 = bU
		goto l
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	bV = bK
	bW = bL
	bX = bM
	bY = bN
	bZ = bO
	b0 = bP
	b1 = bQ
	b2 = bR
	b3 = bS
	b4 = bT
	b5 = bU
l:
	if b4 == 0 {
		dE = c
		dF = b
		dG = d
		dH = bV
		dI = bW
		dJ = bX
		dK = bY
		dL = bZ
		dM = b0
		dN = b1
		dO = b2
		dP = b3
		dQ = b5
		goto I
	}
	cV = bV
	cW = bW
	cX = bX
	cY = bY
	cZ = bZ
	c0 = b0
	c1 = b1
	c2 = b2
	c3 = b3
	c4 = b4
	c5 = b5
am:
	nI = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < nI {
		dE = c
		dF = b
		dG = d
		dH = cV
		dI = cW
		dJ = cX
		dK = cY
		dL = cZ
		dM = c0
		dN = c1
		dO = c2
		dP = c3
		dQ = c5
		goto I
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = nJ
	if nJ != 0 {
		dE = c
		dF = b
		dG = d
		dH = cV
		dI = cW
		dJ = cX
		dK = cY
		dL = cZ
		dM = c0
		dN = c1
		dO = c2
		dP = c3
		dQ = c5
		goto I
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
	dE = c
	dF = b
	dG = d
	dH = cV
	dI = cW
	dJ = cX
	dK = cY
	dL = cZ
	dM = c0
	dN = c1
	dO = c2
	dP = c3
	dQ = c5
I:
	r = dE
	s = dF
	t = dG
	u = dI
	v = dJ
	w = dQ
	x = dH
	y = dK
	z = dL
	A = dN
	B = dO
	C = dP
	D = dM
	goto a
cM:
	pl = m.Env.PyObject_GetAttr(m, c, ge)
	a = m.M
	aM = pl
	goto cN
an:
	b7 = 0
	r = c
	s = b
	t = d
	u = b7
	v = nK
	w = nL
	x = nM
	y = e
	z = b7
	A = b7
	B = b7
	C = b7
	D = b7
	goto a
ao:
	nK = 1380
	nL = 0
	nM = el
	goto an
m:
	b6 = 0
	b8 = c
	b9 = b
	ca = d
	cb = dR
	cc = dS
	cd = dT
	ce = b6
	cf = e
	cg = b6
	ch = b6
	ci = b6
	cj = b6
	ck = b6
	goto j
ap:
	nF = 0
	cV = ny
	cW = f
	cX = nz
	cY = e
	cZ = nF
	c0 = nF
	c1 = nA
	c2 = nB
	c3 = nC
	c4 = nD
	c5 = nE
	goto am
aq:
	dD = 0
	ny = dD
	nz = nv
	nA = dD
	nB = dD
	nC = dD
	nD = nw
	nE = nx
	goto ap
ar:
	nu = 0
	r = c
	s = b
	t = d
	u = nn
	v = no
	w = np
	x = nq
	y = e
	z = nu
	A = nr
	B = ns
	C = nt
	D = nu
	goto a
b:
	e7 = 0
	nn = E
	no = F
	np = G
	nq = H
	nr = e7
	ns = e7
	nt = e7
	goto ar
cR:
	if 1073741823 < dC {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dC + 1
cS:
	sI = m.G1
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[7])))
	cU = Fn382(m, sJ)
	a = m.M
	if cU != 0 {
		goto cT
	}
	nv = 1399
	nw = d
	nx = 0
	goto aq
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cT
	m9 = m.G1
	sG = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = sG
	sH = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d
	na = m.Env.PyObject_VectorcallMethod(m, sH, b+176, int32(-2147483645), int32(0))
	a = m.M
	nb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < nb {
		goto as
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = nc
	if nc != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
as:
	nd = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < nd {
		goto at
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = ne
	if ne != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
at:
	nf = 0
	if na != 0 {
		dR = f
		dS = na
		dT = nf
		goto m
	}
	E = f
	F = 1398
	G = nf
	H = 0
	goto b
au:
	aI = 0
	bJ = d
	bK = aI
	bL = m7
	bM = m8
	bN = e
	bO = aI
	bP = aI
	bQ = aI
	bR = aI
	bS = aI
	bT = aI
	bU = aI
	goto H
av:
	dC = *(*int32)(unsafe.Add(a, uint32(d)))
	if m6 != 0 {
		goto cR
	}
	if 1073741823 < dC {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dC + 1
cV:
	sE = m.G1
	sF = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[10])))
	cT = Fn382(m, sF)
	a = m.M
	if cT != 0 {
		goto cU
	}
	m7 = f
	m8 = 1398
	goto au
cO:
	e = Fn642(m, ah, aM)
	a = m.M
	if e == 0 {
		aN = 0
		mQ = ah
		mR = aN
		mS = gh
		mT = gg
		mU = aM
		mV = aN
		mW = aN
		mX = aN
		mY = aN
		mZ = aN
		m0 = aN
		goto cQ
	}
	gj = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gj {
		goto aw
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gk
	if gk != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aw:
	gl = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gl {
		goto ax
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gm
	if gm != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ax:
	pm = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[11])))
	pn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(pn)+72))
	if gp == 0 {
		goto cW
	}
	po = m.T0[gp].(func(*base.Module, int32, int32) int32)(m, g, gn)
	a = m.M
	N = po
cX:
	el = 0
	if N == el {
		goto ao
	}
	pq = m.G31
	if N == pq {
		goto ay
	}
	pr = m.G30
	if N == pr {
		goto ay
	}
	ps = m.G5
	if N != ps {
		goto cY
	}
ay:
	pt = m.G31
	gs = base.B2i32(N == pt)
cZ:
	gt = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gt {
		goto az
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gu
	if gu != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
az:
	if gs != 0 {
		goto aA
	}
	pu = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[11])))
	pv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(pv)+72))
	if gw == 0 {
		goto c0
	}
	pw = m.T0[gw].(func(*base.Module, int32, int32) int32)(m, c, gv)
	a = m.M
	O = pw
c1:
	if O == 0 {
		goto ao
	}
	py = m.G31
	if O == py {
		goto aB
	}
	pz = m.G30
	if O == pz {
		goto aB
	}
	pA = m.G5
	if O != pA {
		goto c2
	}
aB:
	pB = m.G31
	gz = base.B2i32(O == pB)
c3:
	gA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gA {
		goto aC
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gB
	if gB != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aC:
	if gz != 0 {
		goto aA
	}
	f = 0
c4:
	qo = m.G31
	if c == qo {
		goto aD
	}
	qp = m.G30
	if c == qp {
		goto aD
	}
	qq = m.G5
	if c != qq {
		goto c5
	}
aD:
	qr = m.G31
	h4 = base.B2i32(c == qr)
c6:
	qs = m.G5
	qt = m.G30
	qu = m.G31
	h5 = base.B2i32(g == qu) | (base.B2i32(g == qt) | base.B2i32(g == qs))
	if h4 != 0 {
		goto c7
	}
	if h5 == 0 {
		goto c8
	}
	qv = m.G31
	m6 = base.B2i32(g == qv)
	goto av
cW:
	pp = m.Env.PyObject_GetAttr(m, g, gn)
	a = m.M
	N = pp
	goto cX
aE:
	e5 = 0
	bJ = my
	bK = e5
	bL = mz
	bM = mA
	bN = e
	bO = mB
	bP = mC
	bQ = mD
	bR = mE
	bS = mF
	bT = e5
	bU = e5
	goto H
aF:
	mx = 0
	my = mr
	mz = ms
	mA = mt
	mB = mu
	mC = mv
	mD = mw
	mE = mx
	mF = mx
	goto aE
aA:
	gE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gE {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = gE + 1
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c
	pC = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = g
	gF = 0
	l = m.Env.PyObject_VectorcallMethod(m, pD, b+176, int32(-2147483645), gF)
	a = m.M
	gG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gG {
		goto aG
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gH
	if gH != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aG:
	if l != 0 {
		goto da
	}
	nK = 1381
	nL = gF
	nM = 0
	goto an
aH:
	ai = 0
	aY = gC
	aZ = ai
	a0 = ai
	a1 = 1380
	a2 = e
	a3 = ai
	a4 = ai
	a5 = ai
	a6 = ai
	a7 = ai
	a8 = gD
	a9 = ai
	goto f
cY:
	gq = 0
	gr = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	if gr < gq {
		gC = N
		gD = gq
		goto aH
	}
	gs = gr
	goto cZ
c0:
	px = m.Env.PyObject_GetAttr(m, c, gv)
	a = m.M
	O = px
	goto c1
c2:
	gx = 0
	gy = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	if gy < gx {
		gC = O
		gD = gx
		goto aH
	}
	gz = gy
	goto c3
da:
	pE = m.G31
	if l == pE {
		goto aI
	}
	pF = m.G30
	if l == pF {
		goto aI
	}
	pG = m.G5
	if l != pG {
		goto db
	}
aI:
	pH = m.G31
	gK = base.B2i32(l == pH)
dc:
	if gK == 0 {
		goto dd
	}
	gL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gL {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = gL + 1
de:
	bm = 0
	b8 = c
	b9 = b
	ca = d
	cb = l
	cc = l
	cd = bm
	ce = bm
	cf = e
	cg = 0
	ch = bm
	ci = bm
	cj = bm
	ck = bm
	goto j
db:
	gI = 0
	gJ = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if gI <= gJ {
		gK = gJ
		goto dc
	}
	E = l
	F = 1382
	G = gI
	H = 0
	goto b
dd:
	gM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gM {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = gM + 1
df:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = em
	pI = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = g
	Q = m.Env.PyObject_VectorcallMethod(m, pJ, b+176, int32(-2147483647), em)
	a = m.M
	gN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gN {
		goto aJ
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gO
	if gO != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aJ:
	if Q == 0 {
		h1 = em
		goto aK
	}
	pK = m.G31
	if Q == pK {
		goto aL
	}
	pL = m.G30
	if Q == pL {
		goto aL
	}
	pM = m.G5
	if Q != pM {
		goto dg
	}
aL:
	pN = m.G31
	gR = base.B2i32(Q == pN)
dh:
	gS = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gS {
		goto aM
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gT
	if gT != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aM:
	if gR == 0 {
		goto aN
	}
	gU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gU {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gU + 1
di:
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = en
	pO = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c
	R = m.Env.PyObject_VectorcallMethod(m, pP, b+176, int32(-2147483647), en)
	a = m.M
	gV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gV {
		goto aO
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gW
	if gW != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aO:
	if R == 0 {
		h1 = en
		goto aK
	}
	pQ = m.G31
	if R == pQ {
		goto aP
	}
	pR = m.G30
	if R == pR {
		goto aP
	}
	pS = m.G5
	if R != pS {
		goto dj
	}
aP:
	pT = m.G31
	gZ = base.B2i32(R == pT)
dk:
	g0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < g0 {
		goto aQ
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = g1
	if g1 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aQ:
	if gZ == 0 {
		goto aN
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g2 {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g2 + 1
dl:
	pU = m.G1
	pV = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[14])))
	ct = Fn382(m, pV)
	a = m.M
	if ct != 0 {
		goto dm
	}
	W = 0
	bw = W
	bx = W
	by = l
	bz = 1386
	bA = d
	bB = e
	bC = W
	bD = W
	bE = W
	bF = W
	bG = W
	bH = W
	bI = W
	goto G
aK:
	E = l
	F = 1385
	G = h1
	H = 0
	goto b
aR:
	aO = 0
	aY = hY
	aZ = aO
	a0 = l
	a1 = hZ
	a2 = e
	a3 = aO
	a4 = aO
	a5 = aO
	a6 = aO
	a7 = aO
	a8 = h0
	a9 = aO
	goto f
aS:
	hY = hW
	hZ = 1385
	h0 = hX
	goto aR
dg:
	gP = 0
	gQ = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	if gQ < gP {
		hW = Q
		hX = gP
		goto aS
	}
	gR = gQ
	goto dh
aN:
	ha = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ha {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ha + 1
dn:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dc
	pY = m.G1
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = g
	S = m.Env.PyObject_VectorcallMethod(m, pZ, b+176, int32(-2147483647), dc)
	a = m.M
	hb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hb {
		goto aT
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hc
	if hc != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aT:
	if S != 0 {
		goto do
	}
	E = l
	F = 1388
	G = dc
	H = 0
	goto b
dj:
	gX = 0
	gY = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	if gY < gX {
		hW = R
		hX = gX
		goto aS
	}
	gZ = gY
	goto dk
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ct
	g3 = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = pW
	pX = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d
	g4 = m.Env.PyObject_VectorcallMethod(m, pX, b+176, int32(-2147483645), int32(0))
	a = m.M
	g5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g5 {
		goto aU
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = g6
	if g6 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aU:
	g7 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < g7 {
		goto aV
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = g8
	if g8 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
aV:
	g9 = 0
	if g4 != 0 {
		dR = l
		dS = g4
		dT = g9
		goto m
	}
	E = l
	F = 1386
	G = g9
	H = 0
	goto b
do:
	p0 = m.G31
	if S == p0 {
		goto aW
	}
	p1 = m.G30
	if S == p1 {
		goto aW
	}
	p2 = m.G5
	if S != p2 {
		goto dp
	}
aW:
	p3 = m.G31
	hf = base.B2i32(S == p3)
dq:
	hg = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hg {
		goto aX
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hh
	if hh != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aX:
	if hf == 0 {
		goto dr
	}
	p4 = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[16])))
	bk = Fn382(m, p5)
	a = m.M
	if bk != 0 {
		goto ds
	}
	E = l
	F = 1389
	G = dc
	H = 0
	goto b
dp:
	hd = 0
	he = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	if hd <= he {
		hf = he
		goto dq
	}
	hY = S
	hZ = 1388
	h0 = hd
	goto aR
J:
	bl = 0
	b8 = c
	b9 = b
	ca = d
	cb = l
	cc = hi
	cd = bl
	ce = bl
	cf = e
	cg = 0
	ch = bl
	ci = bl
	cj = bl
	ck = bl
	goto j
aY:
	E = l
	F = 1393
	G = hV
	H = 0
	goto b
dt:
	qk = *(*int32)(unsafe.Add(a, uint32(X)+4))
	ql = m.G43
	if qk == ql {
		goto du
	}
	cw = X
	es = 0
	hN = b + 176 | 4
	hO = -2147483645
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = es
	qm = m.G1
	qn = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = qn
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cv
	hP = Fn399(m, cw, hN, hO)
	a = m.M
	Fn368(m, es)
	a = m.M
	hQ = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < hQ {
		goto aZ
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = hR
	if hR != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
aZ:
	hS = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < hS {
		goto a0
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = hT
	if hT != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
a0:
	hU = 0
	if hP != 0 {
		dR = l
		dS = hP
		dT = hU
		goto m
	}
	hV = hU
	goto aY
a1:
	hI = 0
	mr = hF
	ms = l
	mt = hG
	mu = hH
	mv = hI
	mw = hI
	goto aF
dr:
	hl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hl {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hl + 1
dw:
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eo
	p6 = m.G1
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c
	T = m.Env.PyObject_VectorcallMethod(m, p7, b+176, int32(-2147483647), eo)
	a = m.M
	hm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hm {
		goto a2
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hn
	if hn != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a2:
	if T != 0 {
		goto dx
	}
	E = l
	F = 1391
	G = eo
	H = 0
	goto b
ds:
	hi = Fn536(m, bk, e)
	a = m.M
	if hi == 0 {
		hF = bk
		hG = 1389
		hH = 0
		goto a1
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hj {
		goto J
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = hk
	if hk != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	goto J
dx:
	p8 = m.G31
	if T == p8 {
		goto a3
	}
	p9 = m.G30
	if T == p9 {
		goto a3
	}
	qa = m.G5
	if T != qa {
		goto dy
	}
a3:
	qb = m.G31
	hq = base.B2i32(T == qb)
dz:
	hr = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hr {
		goto a4
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hs
	if hs != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
a4:
	if hq == 0 {
		f = l
		goto c4
	}
	ht = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ht {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ht + 1
dA:
	qc = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[18])))
	cu = Fn382(m, qd)
	a = m.M
	if cu != 0 {
		goto dB
	}
	m7 = l
	m8 = 1392
	goto au
dy:
	ho = 0
	hp = m.Env.PyObject_IsTrue(m, T)
	a = m.M
	if ho <= hp {
		hq = hp
		goto dz
	}
	dw = T
	dx = l
	dy = 1391
	dz = e
	dA = ho
	goto F
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cu
	hu = m.G1
	qe = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = qe
	qf = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d
	dd = m.Env.PyObject_VectorcallMethod(m, qf, b+176, int32(-2147483645), int32(0))
	a = m.M
	hv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hv {
		goto a5
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hw
	if hw != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a5:
	hx = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < hx {
		goto a6
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = hy
	if hy != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
a6:
	hz = 0
	if dd == 0 {
		E = l
		F = 1392
		G = hz
		H = 0
		goto b
	}
	hA = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < hA {
		goto a7
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = hB
	if hB != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
a7:
	qg = m.G1
	qh = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[20])))
	X = Fn382(m, qh)
	a = m.M
	if X == 0 {
		hV = hz
		goto aY
	}
	hC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hC {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hC + 1
dC:
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ep
	qi = m.G1
	qj = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d
	cv = m.Env.PyObject_VectorcallMethod(m, qj, b+176, int32(-2147483647), ep)
	a = m.M
	hD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hD {
		goto a8
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hE
	if hE != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a8:
	if cv != 0 {
		goto dt
	}
	hF = X
	hG = 1393
	hH = ep
	goto a1
du:
	eq = *(*int32)(unsafe.Add(a, uint32(X)+8))
	er = *(*int32)(unsafe.Add(a, uint32(X)+12))
	hJ = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < hJ {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(er))) = hJ + 1
dD:
	hK = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < hK {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(eq))) = hK + 1
dE:
	hL = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hL {
		goto a9
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hM
	if hM != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a9:
	cw = eq
	es = er
	hN = b + 176
	hO = 4
	goto dv
c5:
	h2 = 0
	h3 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if h2 <= h3 {
		h4 = h3
		goto c6
	}
	E = f
	F = 1396
	G = h2
	H = 0
	goto b
c7:
	if h5 == 0 {
		goto dF
	}
	qw = m.G31
	ia = base.B2i32(g == qw)
dG:
	if ia != 0 {
		goto dH
	}
	qx = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[22])))
	qy = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(qy)+72))
	if ic == 0 {
		goto dI
	}
	qz = m.T0[ic].(func(*base.Module, int32, int32) int32)(m, g, ib)
	a = m.M
	aj = qz
dJ:
	if aj != 0 {
		goto dK
	}
	mq = 1402
dL:
	E = f
	F = mq
	G = 0
	H = el
	goto b
c8:
	h6 = 0
	h7 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if h6 <= h7 {
		m6 = h7
		goto av
	}
	E = f
	F = 1397
	G = h6
	H = 0
	goto b
dF:
	h8 = 0
	h9 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if h8 <= h9 {
		ia = h9
		goto dG
	}
	E = f
	F = 1401
	G = h8
	H = 0
	goto b
ba:
	bw = mf
	bx = mh
	by = f
	bz = mg
	bA = mi
	bB = e
	bC = mj
	bD = mp
	bE = mk
	bF = ml
	bG = mm
	bH = mn
	bI = mo
	goto G
K:
	r = c
	s = b
	t = d
	u = f
	v = eX
	w = e3
	x = eY
	y = e
	z = eZ
	A = e0
	B = e1
	C = e2
	D = e4
	goto a
n:
	lT = 1425
	sw = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[20])))
	ad = Fn382(m, sx)
	a = m.M
	if ad == 0 {
		eX = lT
		eY = ar
		eZ = ac
		e0 = as
		e1 = at
		e2 = au
		e3 = av
		e4 = I
		goto K
	}
	sy = *(*int32)(unsafe.Add(a, uint32(I)+4))
	sz = m.G17
	if sy != sz {
		goto dM
	}
	lU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < lU {
		bv = I
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = lU + 1
	bv = I
bb:
	sA = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	sB = m.G43
	if sA == sB {
		goto dN
	}
	l5 = b + 176 | 4
	eW = 0
	l6 = -2147483645
	cJ = ad
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eW
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bv
	ae = Fn399(m, cJ, l5, l6)
	a = m.M
	Fn368(m, eW)
	a = m.M
	l7 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < l7 {
		goto bc
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = l8
	if l8 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bc:
	l9 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < l9 {
		goto bd
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = ma
	if ma != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
bd:
	if ae == 0 {
		eX = lT
		eY = ar
		eZ = ac
		e0 = as
		e1 = at
		e2 = au
		e3 = av
		e4 = I
		goto K
	}
	Fn368(m, f)
	a = m.M
	mb = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < mb {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = mb + 1
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d
	sC = m.G1
	sD = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ae
	mc = m.Env.PyObject_VectorcallMethod(m, sD, b+176, int32(-2147483646), int32(0))
	a = m.M
	md = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < md {
		goto be
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = me
	if me != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
be:
	if mc == 0 {
		goto dQ
	}
	fa = c
	fb = b
	fc = d
	fd = ae
	fe = mc
	ff = av
	fg = ar
	fh = e
	fi = ac
	fj = as
	fk = at
	fl = au
	fm = I
	goto ab
bf:
	dv = 0
	ar = dv
	ac = ii
	as = dv
	at = dv
	au = dv
	av = 0
	I = lS
	goto n
L:
	nv = 1406
	nw = eT
	nx = 0
	goto aq
bg:
	lR = 0
	E = f
	F = 1406
	G = lR
	H = lR
	goto b
bh:
	eS = 0
	r = c
	s = b
	t = d
	u = f
	v = 1409
	w = lQ
	x = eS
	y = e
	z = k
	A = h
	B = i
	C = eS
	D = eS
	goto a
M:
	lP = 0
	r = c
	s = b
	t = d
	u = f
	v = eR
	w = dg
	x = lP
	y = e
	z = k
	A = h
	B = i
	C = j
	D = lP
	goto a
bi:
	lO = 0
	aw = lO
	af = lJ
	ax = lK
	ay = f
	az = lL
	aA = lO
	aB = e
	aC = k
	aD = lM
	aE = h
	aF = i
	aG = j
	aH = lN
	goto d
o:
	lI = 0
	bV = lI
	bW = f
	bX = ds
	bY = e
	bZ = k
	b0 = dt
	b1 = h
	b2 = i
	b3 = j
	b4 = du
	b5 = lI
	goto l
bj:
	lC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < lC {
		goto bk
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = lD
	if lD != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bk:
	lE = 1411
	lF = 0
	ss = Fn553(m)
	a = m.M
	if ss != 0 {
		ds = lE
		dt = lF
		du = ao
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = lB
	lG = m.G1
	if ao != 0 {
		goto dR
	}
	lH = 30434
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = lG + lH
	st = m.G25
	su = *(*int32)(unsafe.Add(a, uint32(st)))
	sv = m.Env.PyErr_Format(m, su, lG+59554, b+112)
	a = m.M
	ds = lE
	dt = lF
	du = ao
	goto o
bl:
	lA = 0
	bw = lv
	bx = lA
	by = f
	bz = lw
	bA = lx
	bB = e
	bC = k
	bD = lA
	bE = h
	bF = i
	bG = j
	bH = ly
	bI = lz
	goto G
N:
	lu = 0
	lv = lu
	lw = eP
	lx = q
	ly = eQ
	lz = lu
	goto bl
bm:
	lo = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < lo {
		goto bn
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = lp
	if lp != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bn:
	lq = 1413
	lr = 0
	so = Fn553(m)
	a = m.M
	if so != 0 {
		ds = lq
		dt = lr
		du = ap
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ln
	ls = m.G1
	if ap != 0 {
		goto dT
	}
	lt = 30434
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ls + lt
	sp = m.G25
	sq = *(*int32)(unsafe.Add(a, uint32(sp)))
	sr = m.Env.PyErr_Format(m, sq, ls+59554, b+64)
	a = m.M
	ds = lq
	dt = lr
	du = ap
	goto o
c:
	rY = m.G31
	if n == rY {
		goto bo
	}
	rZ = m.G30
	if n == rZ {
		goto bo
	}
	r0 = m.G5
	if n != r0 {
		goto dV
	}
bo:
	r1 = m.G31
	kO = base.B2i32(n == r1)
dW:
	if kO == 0 {
		goto dX
	}
	r2 = m.G1
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[24])))
	bt = Fn566(m, o, r3, 5)
	a = m.M
	if bt != 0 {
		goto dY
	}
	r = c
	s = b
	t = d
	u = f
	v = 1416
	w = dg
	x = n
	y = e
	z = k
	A = h
	B = i
	C = j
	D = o
	goto a
p:
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
	n = do
	o = dp
	goto c
dZ:
	rI = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[25])))
	rK = m.G5
	br = m.Env.PyNumber_Power(m, rJ, bq, rK)
	a = m.M
	if br != 0 {
		goto d0
	}
	kd = 0
	aw = Y
	af = P
	ax = kd
	ay = f
	az = cE
	aA = kd
	aB = e
	aC = k
	aD = eI
	aE = h
	aF = i
	aG = j
	aH = bq
	goto d
bp:
	kc = 0
	aw = j3
	af = j4
	ax = j5
	ay = f
	az = j6
	aA = kc
	aB = e
	aC = j7
	aD = j8
	aE = j9
	aF = ka
	aG = kb
	aH = kc
	goto d
d1:
	if di == 0 {
		goto d2
	}
	rC = m.T0[di].(func(*base.Module, int32, int32) int32)(m, i, dh)
	a = m.M
	P = rC
d3:
	if P != 0 {
		goto d4
	}
	eR = 1413
	goto M
d5:
	jC = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < jC {
		goto bq
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = jD
	if jD != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bq:
	jE = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < jE {
		goto br
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = jF
	if jF != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
br:
	jG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	rp = m.G21
	if jG == rp {
		goto d6
	}
	rq = m.G20
	if jG != rq {
		goto d7
	}
	jH = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if jH != 2 {
		cA = jH
		goto bs
	}
	jI = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(jI)))
	jJ = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < jJ {
		jK = jI
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = jJ + 1
	rr = *(*int32)(unsafe.Add(a, uint32(p)+12))
	jK = rr
d8:
	eD = *(*int32)(unsafe.Add(a, uint32(jK)+4))
	jL = *(*int32)(unsafe.Add(a, uint32(eD)))
	if jL <= 1073741823 {
		jS = jL
		eG = eD
		jT = dj
		goto bt
	}
	cB = eD
	cC = dj
bu:
	jU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jU {
		n = cB
		o = cC
		goto c
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = jV
	if jV == 0 {
		dn = p
		do = cB
		dp = cC
		goto p
	}
	n = cB
	o = cC
	goto c
bv:
	jB = 0
	bJ = jt
	bK = jB
	bL = f
	bM = ju
	bN = e
	bO = jv
	bP = jw
	bQ = jx
	bR = jy
	bS = jz
	bT = jA
	bU = jB
	goto H
d9:
	iU = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < iU {
		goto bw
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = iV
	if iV != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bw:
	iW = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < iW {
		goto bx
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = iX
	if iX != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bx:
	iY = 0
	k = Fn394(m, bo, h, iY)
	a = m.M
	if k != 0 {
		goto ea
	}
	ev = 0
	ny = ev
	nz = 1407
	nA = h
	nB = ev
	nC = ev
	nD = bo
	nE = iY
	goto ap
by:
	eu = 0
	j3 = iO
	j4 = iP
	j5 = eu
	j6 = iQ
	j7 = iR
	j8 = iS
	j9 = iT
	ka = eu
	kb = eu
	goto bp
dH:
	qI = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[26])))
	qJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iq = *(*int32)(unsafe.Add(a, uint32(qJ)+72))
	if iq == 0 {
		goto eb
	}
	qK = m.T0[iq].(func(*base.Module, int32, int32) int32)(m, c, ip)
	a = m.M
	aQ = qK
ec:
	if aQ != 0 {
		goto ed
	}
	mq = 1406
	goto dL
dI:
	qA = m.Env.PyObject_GetAttr(m, g, ib)
	a = m.M
	aj = qA
	goto dJ
dK:
	qB = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[22])))
	qC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ie = *(*int32)(unsafe.Add(a, uint32(qC)+72))
	if ie == 0 {
		goto ee
	}
	qD = m.T0[ie].(func(*base.Module, int32, int32) int32)(m, c, id)
	a = m.M
	aP = qD
ef:
	ig = 1402
	if aP != 0 {
		goto eg
	}
	dw = aj
	dx = f
	dy = ig
	dz = e
	dA = 0
	goto F
ee:
	qE = m.Env.PyObject_GetAttr(m, c, id)
	a = m.M
	aP = qE
	goto ef
eg:
	ih = 0
	ii = Fn394(m, aj, aP, ih)
	a = m.M
	if ii == 0 {
		ij = 0
		iO = aP
		iP = aj
		iQ = ig
		iR = ij
		iS = ih
		iT = ij
		goto by
	}
	ik = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ik {
		goto bz
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = il
	if il != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bz:
	im = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < im {
		goto bA
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = in
	if in != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bA:
	qF = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[27])))
	io = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < io {
		lS = et
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = io + 1
	qG = m.G1
	qH = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[27])))
	lS = qH
	goto bf
eb:
	qL = m.Env.PyObject_GetAttr(m, c, ip)
	a = m.M
	aQ = qL
	goto ec
ed:
	ir = m.Env.PyObject_Size(m, aQ)
	a = m.M
	if ir == -1 {
		eT = aQ
		goto L
	}
	is = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < is {
		goto bB
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = it
	if it != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bB:
	qM = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(qM)+uint32(_consts[26])))
	qN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iv = *(*int32)(unsafe.Add(a, uint32(qN)+72))
	if iv == 0 {
		goto eh
	}
	qO = m.T0[iv].(func(*base.Module, int32, int32) int32)(m, g, iu)
	a = m.M
	aR = qO
ei:
	if aR == 0 {
		goto bg
	}
	iw = m.Env.PyObject_Size(m, aR)
	a = m.M
	if iw == -1 {
		eT = aR
		goto L
	}
	ix = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ix {
		goto bC
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = iy
	if iy != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bC:
	aS = m.Env.PyLong_FromSsize_t(m, ir-iw)
	a = m.M
	if aS == 0 {
		goto bg
	}
	qQ = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[28])))
	qR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iA = *(*int32)(unsafe.Add(a, uint32(qR)+72))
	if iA == 0 {
		goto ej
	}
	qS = m.T0[iA].(func(*base.Module, int32, int32) int32)(m, d, iz)
	a = m.M
	aT = qS
ek:
	if aT == 0 {
		eT = aS
		goto L
	}
	bn = Fn644(m, aS, aT)
	a = m.M
	if bn != 0 {
		goto el
	}
	cx = 0
	jt = aT
	ju = 1406
	jv = cx
	jw = cx
	jx = cx
	jy = cx
	jz = cx
	jA = aS
	goto bv
eh:
	qP = m.Env.PyObject_GetAttr(m, g, iu)
	a = m.M
	aR = qP
	goto ei
ej:
	qT = m.Env.PyObject_GetAttr(m, d, iz)
	a = m.M
	aT = qT
	goto ek
el:
	iB = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < iB {
		goto bD
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = iC
	if iC != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bD:
	iD = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < iD {
		goto bE
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = iE
	if iE != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bE:
	iF = 0
	qU = m.G1
	qV = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[29])))
	h = Fn547(m, bn, qV, 1, iF)
	a = m.M
	if h == 0 {
		dw = bn
		dx = f
		dy = 1406
		dz = e
		dA = iF
		goto F
	}
	iG = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < iG {
		goto bF
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = iH
	if iH != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bF:
	qW = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[22])))
	qX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iJ = *(*int32)(unsafe.Add(a, uint32(qX)+72))
	if iJ == 0 {
		goto em
	}
	qY = m.T0[iJ].(func(*base.Module, int32, int32) int32)(m, g, iI)
	a = m.M
	ak = qY
en:
	if ak != 0 {
		goto eo
	}
	de = 0
	nn = f
	no = 1407
	np = de
	nq = de
	nr = h
	ns = de
	nt = de
	goto ar
em:
	qZ = m.Env.PyObject_GetAttr(m, g, iI)
	a = m.M
	ak = qZ
	goto en
eo:
	q0 = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(q0)+uint32(_consts[22])))
	q1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iL = *(*int32)(unsafe.Add(a, uint32(q1)+72))
	if iL == 0 {
		goto ep
	}
	q2 = m.T0[iL].(func(*base.Module, int32, int32) int32)(m, c, iK)
	a = m.M
	aU = q2
eq:
	if aU != 0 {
		goto er
	}
	iM = 0
	mr = ak
	ms = f
	mt = 1407
	mu = iM
	mv = iM
	mw = h
	goto aF
ep:
	q3 = m.Env.PyObject_GetAttr(m, c, iK)
	a = m.M
	aU = q3
	goto eq
er:
	iN = 0
	bo = Fn394(m, ak, aU, iN)
	a = m.M
	if bo != 0 {
		goto d9
	}
	iO = ak
	iP = aU
	iQ = 1407
	iR = iN
	iS = 0
	iT = h
	goto by
ea:
	iZ = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < iZ {
		goto bG
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = i0
	if i0 != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bG:
	q4 = m.G1
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)+uint32(_consts[30])))
	al = Fn382(m, q5)
	a = m.M
	if al != 0 {
		goto es
	}
	ja = 0
et:
	df = 0
	r = c
	s = b
	t = d
	u = f
	v = 1408
	w = ja
	x = df
	y = e
	z = k
	A = h
	B = df
	C = df
	D = df
	goto a
eu:
	q8 = m.G1
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)+uint32(_consts[30])))
	am = Fn382(m, q9)
	a = m.M
	if am == 0 {
		lQ = i9
		goto bh
	}
	ra = *(*int32)(unsafe.Add(a, uint32(am)+4))
	rb = m.G43
	if ra == rb {
		goto ev
	}
	cz = am
	eB = 0
	jf = b + 180
	jg = -2147483647
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eB
	j = Fn399(m, cz, jf, jg)
	a = m.M
	Fn368(m, eB)
	a = m.M
	jh = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < jh {
		goto bH
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = ji
	if ji != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
bH:
	if j != 0 {
		goto ex
	}
	lQ = 0
	goto bh
es:
	q6 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	q7 = m.G43
	if q6 == q7 {
		goto ey
	}
	cy = al
	ey = 0
	i5 = b + 180
	i6 = -2147483647
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ey
	i = Fn399(m, cy, i5, i6)
	a = m.M
	Fn368(m, ey)
	a = m.M
	i7 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < i7 {
		goto bI
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = i8
	if i8 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
bI:
	i9 = 0
	if i != 0 {
		goto eu
	}
	ja = i9
	goto et
ey:
	ew = *(*int32)(unsafe.Add(a, uint32(al)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(al)+12))
	i1 = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < i1 {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = i1 + 1
eA:
	i2 = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < i2 {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(ew))) = i2 + 1
eB:
	i3 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < i3 {
		goto bJ
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = i4
	if i4 != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bJ:
	cy = ew
	ey = ex
	i5 = b + 176
	i6 = 2
	goto ez
ev:
	ez = *(*int32)(unsafe.Add(a, uint32(am)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(am)+12))
	jb = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < jb {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(eA))) = jb + 1
eC:
	jc = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < jc {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = jc + 1
eD:
	jd = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < jd {
		goto bK
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = je
	if je != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bK:
	cz = ez
	eB = eA
	jf = b + 176
	jg = 2
	goto ew
ex:
	dg = 0
	rc = m.G1
	rd = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[27])))
	jj = Fn595(m, h, rd)
	a = m.M
	if !(dg <= jj) {
		eR = 1410
		goto M
	}
	re = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[31])))
	rf = *(*int32)(unsafe.Add(a, uint32(i)+4))
	di = *(*int32)(unsafe.Add(a, uint32(rf)+72))
	if jj == 0 {
		goto d1
	}
	if di == 0 {
		goto eE
	}
	rg = m.T0[di].(func(*base.Module, int32, int32) int32)(m, i, dh)
	a = m.M
	an = rg
eF:
	if an != 0 {
		goto eG
	}
	eR = 1411
	goto M
eE:
	rh = m.Env.PyObject_GetAttr(m, i, dh)
	a = m.M
	an = rh
	goto eF
eG:
	jk = 1411
	ri = m.G1
	rj = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[25])))
	rk = m.G5
	bp = m.Env.PyNumber_Power(m, rj, h, rk)
	a = m.M
	if bp == 0 {
		cK = an
		cL = f
		cM = jk
		cN = e
		cO = k
		cP = 0
		cQ = h
		cR = i
		cS = j
		goto k
	}
	jl = 0
	aV = Fn572(m, an, bp, jl)
	a = m.M
	if aV == 0 {
		lJ = an
		lK = 0
		lL = jk
		lM = jl
		lN = bp
		goto bi
	}
	jm = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < jm {
		goto bL
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = jn
	if jn != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bL:
	jo = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < jo {
		goto bM
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = jp
	if jp != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bM:
	rl = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[31])))
	rm = *(*int32)(unsafe.Add(a, uint32(j)+4))
	jr = *(*int32)(unsafe.Add(a, uint32(rm)+72))
	if jr == 0 {
		goto eH
	}
	rn = m.T0[jr].(func(*base.Module, int32, int32) int32)(m, j, jq)
	a = m.M
	aW = rn
eI:
	js = 1411
	eC = 0
	if aW == eC {
		my = aV
		mz = f
		mA = js
		mB = k
		mC = eC
		mD = h
		mE = i
		mF = j
		goto aE
	}
	p = m.Env.PyNumber_Divmod(m, aV, aW)
	a = m.M
	if p != 0 {
		goto d5
	}
	jt = aV
	ju = js
	jv = k
	jw = eC
	jx = h
	jy = i
	jz = j
	jA = aW
	goto bv
eH:
	ro = m.Env.PyObject_GetAttr(m, j, jq)
	a = m.M
	aW = ro
	goto eI
eJ:
	jW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jW {
		goto bN
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = jX
	if jX != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bN:
	rz = *(*int32)(unsafe.Add(a, uint32(J)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(rz)+112))
	ao = m.T0[eH].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if ao != 0 {
		goto eK
	}
	lB = 0
	goto bj
bO:
	cK = p
	cL = f
	cM = 1411
	cN = e
	cO = k
	cP = 0
	cQ = h
	cR = i
	cS = j
	goto k
d7:
	J = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if J != 0 {
		goto eJ
	}
	goto bO
bt:
	*(*int32)(unsafe.Add(a, uint32(eG))) = jS + 1
	cB = eG
	cC = jT
	goto bu
eL:
	dk = *(*int32)(unsafe.Add(a, uint32(p)+16))
	jQ = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < jQ {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = jQ + 1
eM:
	eF = *(*int32)(unsafe.Add(a, uint32(p)+20))
	jR = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741824 <= jR {
		cB = eF
		cC = dk
		goto bu
	}
	jS = jR
	eG = eF
	jT = dk
	goto bt
bs:
	if cA < 3 {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	rs = m.G1
	rt = m.G25
	ru = *(*int32)(unsafe.Add(a, uint32(rt)))
	rv = m.Env.PyErr_Format(m, ru, rs+123429, b+80)
	a = m.M
	goto bO
d6:
	jM = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if jM == 2 {
		goto eL
	}
	cA = jM
	goto bs
eN:
	eE = 0
	jN = 1411
	if cA < eE {
		cK = p
		cL = f
		cM = jN
		cN = e
		cO = k
		cP = eE
		cQ = h
		cR = i
		cS = j
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cA
	jO = m.G1
	if cA == 1 {
		goto eO
	}
	jP = 30434
eP:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = jO + jP
	rw = m.G25
	rx = *(*int32)(unsafe.Add(a, uint32(rw)))
	ry = m.Env.PyErr_Format(m, rx, jO+59554, b+96)
	a = m.M
	cK = p
	cL = f
	cM = jN
	cN = e
	cO = k
	cP = eE
	cQ = h
	cR = i
	cS = j
	goto k
eO:
	jP = 123923
	goto eP
eK:
	cD = m.T0[eH].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if cD == 0 {
		lB = 1
		goto bj
	}
	jY = 0
	rA = m.T0[eH].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	rB = Fn556(m, rA)
	a = m.M
	if !(jY <= rB) {
		lv = cD
		lw = 1411
		lx = J
		ly = ao
		lz = jY
		goto bl
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jZ {
		n = cD
		o = ao
		goto c
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = j0
	if j0 == 0 {
		dn = J
		do = cD
		dp = ao
		goto p
	}
	n = cD
	o = ao
	goto c
d2:
	rD = m.Env.PyObject_GetAttr(m, i, dh)
	a = m.M
	P = rD
	goto d3
d4:
	rE = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[31])))
	rF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	j2 = *(*int32)(unsafe.Add(a, uint32(rF)+72))
	if j2 == 0 {
		goto eQ
	}
	rG = m.T0[j2].(func(*base.Module, int32, int32) int32)(m, j, j1)
	a = m.M
	Y = rG
eR:
	cE = 1413
	eI = 0
	if Y != 0 {
		goto eS
	}
	mG = P
	mH = 0
	mI = f
	mJ = cE
	mK = e
	mL = k
	mM = eI
	mN = h
	mO = i
	mP = j
	goto cP
eQ:
	rH = m.Env.PyObject_GetAttr(m, j, j1)
	a = m.M
	Y = rH
	goto eR
eS:
	bq = m.Env.PyNumber_Negative(m, h)
	a = m.M
	if bq != 0 {
		goto dZ
	}
	j3 = Y
	j4 = P
	j5 = 0
	j6 = cE
	j7 = k
	j8 = eI
	j9 = h
	ka = i
	kb = j
	goto bp
d0:
	ke = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ke {
		goto bP
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = kf
	if kf != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
bP:
	kg = 0
	bs = Fn572(m, Y, br, kg)
	a = m.M
	if bs == 0 {
		kh = 0
		aw = Y
		af = P
		ax = kh
		ay = f
		az = cE
		aA = br
		aB = e
		aC = k
		aD = kg
		aE = h
		aF = i
		aG = j
		aH = kh
		goto d
	}
	ki = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ki {
		goto bQ
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = kj
	if kj != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bQ:
	kk = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < kk {
		goto bR
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = kl
	if kl != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bR:
	q = m.Env.PyNumber_Divmod(m, P, bs)
	a = m.M
	if q == 0 {
		km = 0
		lJ = P
		lK = km
		lL = cE
		lM = km
		lN = bs
		goto bi
	}
	kn = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < kn {
		goto bS
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ko
	if ko != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bS:
	kp = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < kp {
		goto bT
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = kq
	if kq != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bT:
	kr = *(*int32)(unsafe.Add(a, uint32(q)+4))
	rL = m.G21
	if kr == rL {
		goto eT
	}
	rM = m.G20
	if kr != rM {
		goto eU
	}
	ks = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if ks != 2 {
		cF = ks
		goto bU
	}
	kt = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(kt)))
	ku = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < ku {
		kv = kt
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = ku + 1
	rN = *(*int32)(unsafe.Add(a, uint32(q)+12))
	kv = rN
eV:
	eJ = *(*int32)(unsafe.Add(a, uint32(kv)+4))
	kw = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if kw <= 1073741823 {
		kD = kw
		eM = eJ
		kE = dl
		goto bV
	}
	cG = eJ
	cH = dl
bW:
	kF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < kF {
		n = cG
		o = cH
		goto c
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = kG
	if kG == 0 {
		dn = q
		do = cG
		dp = cH
		goto p
	}
	n = cG
	o = cH
	goto c
eW:
	kH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < kH {
		goto bX
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = kI
	if kI != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bX:
	rV = *(*int32)(unsafe.Add(a, uint32(K)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(rV)+112))
	ap = m.T0[eN].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	if ap != 0 {
		goto eX
	}
	ln = 0
	goto bm
bY:
	eP = 1413
	eQ = 0
	goto N
eU:
	K = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if K != 0 {
		goto eW
	}
	goto bY
bV:
	*(*int32)(unsafe.Add(a, uint32(eM))) = kD + 1
	cG = eM
	cH = kE
	goto bW
eY:
	dm = *(*int32)(unsafe.Add(a, uint32(q)+16))
	kB = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < kB {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = kB + 1
eZ:
	eL = *(*int32)(unsafe.Add(a, uint32(q)+20))
	kC = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741824 <= kC {
		cG = eL
		cH = dm
		goto bW
	}
	kD = kC
	eM = eL
	kE = dm
	goto bV
bU:
	if cF < 3 {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	rO = m.G1
	rP = m.G25
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)))
	rR = m.Env.PyErr_Format(m, rQ, rO+123429, b+32)
	a = m.M
	goto bY
eT:
	kx = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if kx == 2 {
		goto eY
	}
	cF = kx
	goto bU
e0:
	eK = 0
	ky = 1413
	if cF < eK {
		eP = ky
		eQ = eK
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cF
	kz = m.G1
	if cF == 1 {
		goto e1
	}
	kA = 30434
e2:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kz + kA
	rS = m.G25
	rT = *(*int32)(unsafe.Add(a, uint32(rS)))
	rU = m.Env.PyErr_Format(m, rT, kz+59554, b+48)
	a = m.M
	eP = ky
	eQ = eK
	goto N
e1:
	kA = 123923
	goto e2
eX:
	cI = m.T0[eN].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	if cI == 0 {
		ln = 1
		goto bm
	}
	kJ = 0
	rW = m.T0[eN].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	rX = Fn556(m, rW)
	a = m.M
	if !(kJ <= rX) {
		kK = 0
		aw = K
		af = cI
		ax = kK
		ay = f
		az = 1413
		aA = kK
		aB = e
		aC = k
		aD = kJ
		aE = h
		aF = i
		aG = j
		aH = ap
		goto d
	}
	kL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < kL {
		n = cI
		o = ap
		goto c
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = kM
	if kM != 0 {
		n = cI
		o = ap
		goto c
	}
	dn = K
	do = cI
	dp = ap
	goto p
dV:
	kN = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= kN {
		kO = kN
		goto dW
	}
	r = c
	s = b
	t = d
	u = f
	v = 1414
	w = 0
	x = n
	y = e
	z = k
	A = h
	B = i
	C = j
	D = o
	goto a
bZ:
	lm = 0
	mf = lm
	mg = lj
	mh = n
	mi = lk
	mj = k
	mk = h
	ml = i
	mm = j
	mn = ll
	mo = lm
	mp = o
	goto ba
dX:
	r8 = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[22])))
	r9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	kX = *(*int32)(unsafe.Add(a, uint32(r9)+72))
	if kX == 0 {
		goto e3
	}
	sa = m.T0[kX].(func(*base.Module, int32, int32) int32)(m, g, kW)
	a = m.M
	aq = sa
e4:
	if aq != 0 {
		goto e5
	}
	r = c
	s = b
	t = d
	u = f
	v = 1420
	w = dg
	x = n
	y = e
	z = k
	A = h
	B = i
	C = j
	D = o
	goto a
dY:
	eO = 0
	r4 = m.G1
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[27])))
	kP = Fn546(m, bt, r5, eO)
	a = m.M
	if !(eO <= kP) {
		lj = 1416
		lk = bt
		ll = eO
		goto bZ
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < kQ {
		goto b0
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = kR
	if kR != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
b0:
	if kP == 0 {
		ar = n
		ac = k
		as = h
		at = i
		au = j
		av = 0
		I = o
		goto n
	}
	r6 = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[29])))
	kS = 1
	kT = Fn547(m, o, r7, kS, kS)
	a = m.M
	if kT == 0 {
		r = c
		s = b
		t = d
		u = f
		v = 1417
		w = 0
		x = n
		y = e
		z = k
		A = h
		B = i
		C = j
		D = o
		goto a
	}
	kU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < kU {
		goto b1
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = kV
	if kV != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
b1:
	ar = n
	ac = k
	as = h
	at = i
	au = j
	av = 0
	I = kT
	goto n
e3:
	sb = m.Env.PyObject_GetAttr(m, g, kW)
	a = m.M
	aq = sb
	goto e4
e5:
	sc = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[22])))
	sd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kZ = *(*int32)(unsafe.Add(a, uint32(sd)+72))
	if kZ == 0 {
		goto e6
	}
	se = m.T0[kZ].(func(*base.Module, int32, int32) int32)(m, c, kY)
	a = m.M
	aX = se
e7:
	if aX != 0 {
		goto e8
	}
	lj = 1420
	lk = aq
	ll = 0
	goto bZ
e6:
	sf = m.Env.PyObject_GetAttr(m, c, kY)
	a = m.M
	aX = sf
	goto e7
e8:
	k0 = 0
	Z = Fn394(m, aq, aX, k0)
	a = m.M
	if Z == 0 {
		aw = k0
		af = aX
		ax = n
		ay = f
		az = 1420
		aA = aq
		aB = e
		aC = k
		aD = o
		aE = h
		aF = i
		aG = j
		aH = 0
		goto d
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < k1 {
		goto b2
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = k2
	if k2 != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
b2:
	k3 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < k3 {
		goto b3
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = k4
	if k4 != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
b3:
	k5 = 1421
	k6 = Fn573(m, k, Z)
	a = m.M
	if k6 < 0 {
		eX = k5
		eY = n
		eZ = k
		e0 = h
		e1 = i
		e2 = j
		e3 = Z
		e4 = o
		goto K
	}
	k7 = k6
	aa = k
	ab = o
e9:
	if k7 == 0 {
		goto b4
	}
	sg = m.G1
	sh = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[25])))
	bu = Fn566(m, ab, sh, 10)
	a = m.M
	if bu == 0 {
		li = k5
		goto b5
	}
	si = m.G1
	sj = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[27])))
	k8 = 0
	k9 = Fn546(m, bu, sj, k8)
	a = m.M
	if k8 <= k9 {
		goto fa
	}
	cV = n
	cW = f
	cX = 1421
	cY = e
	cZ = aa
	c0 = ab
	c1 = h
	c2 = i
	c3 = j
	c4 = bu
	c5 = Z
	goto am
b4:
	ar = n
	ac = aa
	as = h
	at = i
	au = j
	av = Z
	I = ab
	goto n
b5:
	r = c
	s = b
	t = d
	u = f
	v = li
	w = Z
	x = n
	y = e
	z = aa
	A = h
	B = i
	C = j
	D = ab
	goto a
fb:
	r = c
	s = b
	t = d
	u = f
	v = 1421
	w = Z
	x = n
	y = e
	z = dr
	A = h
	B = i
	C = j
	D = dq
	goto a
fa:
	la = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < la {
		goto b6
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = lb
	if lb != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
b6:
	if k9 == 0 {
		goto b4
	}
	sk = m.G1
	sl = *(*int32)(unsafe.Add(a, uint32(sk)+uint32(_consts[25])))
	dq = Fn567(m, ab, sl, 10, 1)
	a = m.M
	if dq == 0 {
		li = 1422
		goto b5
	}
	lc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < lc {
		goto b7
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ld
	if ld != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b7:
	sm = m.G1
	sn = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[29])))
	le = 1
	dr = Fn547(m, aa, sn, le, le)
	a = m.M
	if dr == 0 {
		r = c
		s = b
		t = d
		u = f
		v = 1423
		w = Z
		x = n
		y = e
		z = aa
		A = h
		B = i
		C = j
		D = dq
		goto a
	}
	lf = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < lf {
		goto b8
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = lg
	if lg != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
b8:
	lh = Fn573(m, dr, Z)
	a = m.M
	if 0 <= lh {
		k7 = lh
		aa = dr
		ab = dq
		goto e9
	}
	goto fb
dT:
	lt = 123923
	goto dU
dR:
	lH = 123923
	goto dS
dM:
	lV = m.Env.PyObject_Str(m, I)
	a = m.M
	if lV != 0 {
		bv = lV
		goto bb
	}
	lW = 0
	mf = lW
	mg = 1425
	mh = ar
	mi = ad
	mj = ac
	mk = as
	ml = at
	mm = au
	mn = lW
	mo = av
	mp = I
	goto ba
dN:
	eU = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	lX = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < lX {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(eV))) = lX + 1
fc:
	lY = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < lY {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(eU))) = lY + 1
fd:
	lZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < lZ {
		goto b9
	}
	l4 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = l4
	if l4 != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
b9:
	l5 = b + 176
	eW = eV
	l6 = 4
	cJ = eU
	goto dO
dQ:
	r = c
	s = b
	t = d
	u = ae
	v = 1426
	w = av
	x = ar
	y = e
	z = ac
	A = as
	B = at
	C = au
	D = I
	goto a
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = e
	ng = m.G1
	sK = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = sK
	sL = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d
	nh = m.Env.PyObject_VectorcallMethod(m, sL, b+176, int32(-2147483644), int32(0))
	a = m.M
	ni = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ni {
		goto ca
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = nj
	if nj != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ca:
	nk = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < nk {
		goto cb
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = nl
	if nl != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
cb:
	nm = 0
	if nh != 0 {
		dR = f
		dS = nh
		dT = nm
		goto m
	}
	E = f
	F = 1399
	G = nm
	H = 0
	goto b
}
func Fn720(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var oe, b, gc, of, gd, ge, og, dN, oh, bf, gf, gg, oi, oj, ok, ol int32
	var om, gh, aj, on, oo, dO, dP, gi, gj, gk, gl, bg, gm, gn, gp, op int32
	var gq, ch, gr, gs, gt, gu, oq, or, gv, os, gw, ot, c, ou, gx, ov int32
	var gy, ow, ox, S, gz, T, oy, oz, oA, oB, gA, gB, gC, gD, gE, gF int32
	var oC, bh, gG, oD, gH, oE, oF, s, gI, gJ, dQ, gK, gL, gM, gN, U int32
	var oG, oH, oI, oJ, gO, gP, bi, gQ, n, gR, gS, ci, oK, oL, Y, cj int32
	var gT, gU, gV, oM, oN, oO, oP, gW, gX, gY, gZ, g0, oQ, g1, oR, g2 int32
	var oS, oT, V, oU, g3, g4, oV, oW, oX, g5, oY, g6, ck, g7, g8, dR int32
	var g9, oZ, o0, al, o1, o2, dS, dT, ha, hb, hc, hd, bj, he, hf, o3 int32
	var hg, o4, dU, hh, hi, k, hj, hk, bk, d, o5, o6, o7, o8, hl, hm int32
	var bl, hn, ho, o9, dV, pa, cl, hp, hq, pb, pc, pd, au, hr, pe, hs int32
	var pf, ht, pg, ph, N, cm, bm, pi, hu, hv, pj, pk, pl, hw, pm, hx int32
	var pn, bn, hy, hz, hA, hB, po, dW, pp, bo, hC, hD, pq, pr, ps, hE int32
	var aL, pt, hF, pu, pv, hG, hH, cn, hI, hJ, hK, hL, dX, Z, bp, pw int32
	var hM, px, hN, py, pz, L, bq, hO, pA, pB, aM, dY, hP, hQ, hR, pC int32
	var pD, pE, pF, pG, pH, pI, pJ, hS, hT, pK, aN, g, hU, hV, hW, pL int32
	var dZ, pM, br, hX, hY, pN, pO, pP, hZ, d0, h0, co, cp, pQ, pR, d1 int32
	var bs, h1, h2, d2, d3, d4, h3, h4, am, cq, cr, pS, e, h5, h6, d5 int32
	var h7, h8, cs, ct, pT, h9, pU, ia, pV, pW, F, ib, d6, pX, pY, pZ int32
	var ic, d7, id, ie, ig, p0, ih, d8, p1, p2, p3, p4, p5, p6, bt, ii int32
	var ij, t, ik, p7, il, p8, im, p9, qa, W, d9, ea, qb, qc, in, io int32
	var ip, iq, qd, qe, qf, qg, eb, X, ec, ir, is, qh, qi, qj, qk, it int32
	var iu, iv, iw, ix, ql, cu, qm, cv, qn, qo, I, iy, ed, iz, qp, qq int32
	var iA, ee, iB, iC, iD, qr, qs, qt, qu, qv, qw, qx, qy, bu, iE, iF int32
	var aO, iG, qz, iH, qA, iI, qB, qC, cw, cx, ef, iJ, eg, iK, iL, eh int32
	var iM, ei, qD, qE, iN, qF, qG, qH, ak, ej, iO, qI, iP, qJ, iQ, qK int32
	var qL, cy, cz, ek, iR, el, iS, iT, em, iU, en, qM, qN, iV, qO, u int32
	var i, eo, f, bv, qP, qQ, iW, qR, qS, qT, ep, iX, eq, er, iY, iZ int32
	var es, i0, i1, et, i2, aP, aQ, qU, qV, qW, i3, eu, i4, i5, qX, G int32
	var ev, i6, i7, i8, qY, qZ, i9, ja, ew, jb, q0, jc, ex, jd, je, bw int32
	var q1, q2, q3, q4, ey, jf, jg, q5, q6, q7, ez, jh, eA, ji, jj, eB int32
	var bx, jk, jl, O, jm, jn, q8, eC, eD, by, jo, q9, ra, eE, jp, jq int32
	var jr, js, P, eF, jt, ju, rb, rc, rd, re, jv, jw, jx, rf, rg, cA int32
	var jy, jz, jA, jB, eG, rh, jC, jD, ri, rj, rk, cB, jE, jF, jG, eH int32
	var o, j, q, l, jH, jI, rl, rm, rn, cC, jJ, jK, bz, eI, p, eJ int32
	var h, eK, jL, jM, bA, jN, cD, H, cE, ro, rp, rq, jO, eL, jP, jQ int32
	var jR, jS, rr, rs, rt, ru, rv, jT, eM, rw, rx, ry, rz, jU, jV, jW int32
	var jX, jY, jZ, eN, aR, j0, j1, j2, eO, j3, j4, eP, j5, aS, j6, j7 int32
	var cF, rA, eQ, cG, j8, r, rB, rC, rD, rE, j9, ka, kb, bB, rF, rG int32
	var kc, rH, rI, rJ, aT, kd, ke, kf, eR, kg, kh, eS, ki, rK, rL, rM int32
	var aU, eT, kj, kk, kl, km, kn, ko, eU, kp, kq, kr, an, ks, bC, kt int32
	var ku, rN, rO, eV, kv, eW, rP, rQ, kw, eX, kx, ky, kz, rR, rS, kA int32
	var bD, kB, kC, kD, kE, kF, bE, bF, aa, J, kG, rT, eY, rU, bG, kH int32
	var kI, rV, rW, rX, kJ, ab, rY, rZ, kK, kL, aV, r0, r1, eZ, e0, kM int32
	var kN, kO, kP, bH, kQ, kR, aW, r2, r3, r4, kS, kT, kU, kV, kW, kX int32
	var Q, kY, kZ, k0, r5, r6, r7, K, k1, k2, k3, k4, k5, r8, r9, bI int32
	var sa, sb, k6, sc, k7, k8, aX, k9, la, sd, se, sf, aY, lb, lc, ld int32
	var sg, le, sh, lf, si, sj, lg, lh, li, lj, lk, ll, lm, ln, lo, lp int32
	var lq, lr, e1, e2, e3, e4, e5, bJ, bK, sk, bL, e6, sl, e7, cH, ls int32
	var aZ, lt, lu, lv, lw, lx, ly, lz, cI, lA, lB, lC, lD, lE, lF, lG int32
	var lH, lI, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var lJ, lK, lL, b0, lM, lN, lO, lP, lQ, lR, ao, ap, aq, e8, e9, fa int32
	var fb, fc, lS, lT, lU, lV, lW, lX, lY, fd, lZ, l2, l3, l4, l5, l6 int32
	var l7, l8, l9, ma, mb, mc, md, me, mf, mg, mh, mi, mj, mk, ml, mm int32
	var mn, mo, mp, mq, mr, ms, mt, mu, mv, mw, mx, my, mz, mA, mB, mC int32
	var fe, ff, mD, b1, mE, mF, mG, fg, fh, fi, fj, ac, cJ, a0, cK, cL int32
	var cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, mH, mI, sm, mJ, sn, mK int32
	var so, sp, ar, cW, cX, sq, mL, sr, mM, ss, st, E, ad, su, sv, sw int32
	var mN, fk, mO, mP, mQ, mR, sx, sy, sz, sA, sB, sC, cY, cZ, c0, c1 int32
	var c2, c3, c4, c5, c6, c7, c8, c9, da, db, mS, fl, mT, sD, b2, R int32
	var sE, fm, dc, mU, av, fn, sF, sG, fo, b3, mV, mW, fp, fq, fr, mX int32
	var mY, as, dd, de, sH, sI, sJ, aw, mZ, m0, m1, m2, m3, m4, fs, m5 int32
	var m6, ft, m7, m8, m9, sK, na, df, sL, sM, nb, dg, nc, nd, ne, ae int32
	var b4, fu, fv, fw, b5, fx, nf, ng, nh, a1, v, w, x, y, z, A int32
	var B, C, D, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, ni, nj, nk int32
	var nl, nm, nn, no, np, nq, nr, ns, nt, fI, fJ, fK, fL, fM, fN, fO int32
	var fP, fQ, fR, fS, fT, fU, dh, di, dj, dk, dl, dm, dn, do, dp, dq int32
	var dr, ds, dt, du, nu, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF int32
	var dG, dH, dI, dJ, dK, nv, ax, ay, az, af, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, ag, ah, ai, dL, nw, nx, ny, nz, nA, nB, nC int32
	var nD, nE, nF, nG, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6 int32
	var f7, f8, a2, at, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be int32
	var nH, nI, b6, dM, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, nJ, nK int32
	var nL, nM, nN, nO, nP, nQ, nR, nS, nT, nU, nV, nW, nX, nY, nZ, n0 int32
	var n1, n2, n3, n4, n5, n6, n7 int32
	var sN, sO, sP, sQ float64
	var sR, sS, n8, n9, sT, sU, oa, f9, sV, sW, ob, ga, sX, sY, oc, gb int64
	var od int64
	_, _, _ = q4, q7, rk
	oe = m.G0
	b = oe - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	gc = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < gc {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = gc + 1
bQ:
	of = m.G5
	if l1 != of {
		c = l1
		goto bR
	}
	gd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gd
	ge = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[2])))
	dN = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[5])))
	oh = *(*int32)(unsafe.Add(a, uint32(dN)+12))
	bf = m.Env.X_PyDict_GetItem_KnownHash(m, og, dN, oh)
	a = m.M
	if bf == gd {
		goto bS
	}
	gf = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gf {
		aj = bf
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = gf + 1
	aj = bf
am:
	on = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	oo = m.G43
	if on == oo {
		goto bT
	}
	bg = aj
	gm = b + 52
	gn = -2147483648
bU:
	gp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gp
	op = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = op
	gq = Fn399(m, bg, gm, gn)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ch == gp {
		goto u
	}
	gr = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < gr {
		goto u
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = gs
	if gs != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	gt = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gt {
		goto an
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gu
	if gu != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
an:
	oq = m.G5
	if gq == 0 {
		fx = oq
		goto v
	}
	or = m.G5
	gv = *(*int32)(unsafe.Add(a, uint32(or)))
	if 1073741823 < gv {
		goto ao
	}
	os = m.G5
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(os))) = gw
	if gw != 0 {
		goto ao
	}
	ot = m.G5
	m.Env.X_Py_Dealloc(m, ot)
	a = m.M
ao:
	c = gq
bR:
	ou = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[11])))
	ov = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(ov)+72))
	if gy == 0 {
		goto bV
	}
	ow = m.T0[gy].(func(*base.Module, int32, int32) int32)(m, l0, gx)
	a = m.M
	S = ow
bW:
	gz = 0
	if S != 0 {
		goto bX
	}
	T = 0
	dh = T
	di = c
	dj = T
	dk = T
	dl = T
	dm = gz
	dn = 2786
	do = T
	dp = T
	dq = T
	dr = T
	ds = T
	dt = T
	du = T
w:
	nu = 0
	dv = dh
	dw = di
	dx = dj
	dy = dk
	dz = dl
	dA = dm
	dB = dn
	dC = do
	dD = dp
	dE = dq
	dF = dr
	dG = ds
	dH = dt
	dI = du
	dJ = nu
	dK = nu
x:
	nv = 0
	ax = dv
	ay = dw
	az = dx
	af = nv
	aA = dy
	aB = dz
	aC = dA
	aD = dB
	aE = dC
	aF = dD
	aG = dE
	aH = dF
	aI = dG
	aJ = dH
	aK = dI
	ag = dJ
	ah = nv
	ai = dK
c:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dL == 0 {
		goto y
	}
	nw = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < nw {
		goto y
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = nx
	if nx != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
y:
	if ag == 0 {
		goto z
	}
	ny = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ny {
		goto z
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = nz
	if nz != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
z:
	if ai == 0 {
		goto A
	}
	nA = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < nA {
		goto A
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = nB
	if nB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
A:
	if ah == 0 {
		goto B
	}
	nC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < nC {
		goto B
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = nD
	if nD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
B:
	if af == 0 {
		goto C
	}
	nE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < nE {
		goto C
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = nF
	if nF != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
C:
	nG = m.G1
	Fn388(m, nG+7455, aD, nG+2422)
	a = m.M
	fV = ax
	fW = ay
	fX = az
	fY = aA
	fZ = aB
	f0 = aC
	f1 = aE
	f2 = aF
	f3 = aG
	f4 = aH
	f5 = aI
	f6 = aJ
	f7 = aK
	f8 = 0
bY:
	if fZ == 0 {
		b6 = fV
		dM = fW
		b7 = fX
		b8 = fY
		b9 = f0
		ca = f1
		cb = f2
		cc = f3
		cd = f4
		ce = f5
		cf = f6
		cg = f7
		nJ = f8
		goto bZ
	}
	a2 = fW
	at = fZ
	a3 = f1
	a4 = f2
	a5 = f3
	a6 = f4
	a7 = f5
	a8 = f6
	a9 = f7
	ba = fX
	bb = fV
	bc = fY
	bd = f0
	be = f8
d:
	nH = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < nH {
		goto ap
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = nI
	if nI != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ap:
	b6 = bb
	dM = a2
	b7 = ba
	b8 = bc
	b9 = bd
	ca = a3
	cb = a4
	cc = a5
	cd = a6
	ce = a7
	cf = a8
	cg = a9
	nJ = be
bZ:
	if ca == 0 {
		goto D
	}
	nK = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < nK {
		goto D
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = nL
	if nL != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
D:
	if cb == 0 {
		goto E
	}
	nM = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < nM {
		goto E
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = nN
	if nN != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
E:
	if cc == 0 {
		goto F
	}
	nO = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < nO {
		goto F
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = nP
	if nP != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
F:
	if cd == 0 {
		goto G
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < nQ {
		goto G
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = nR
	if nR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
G:
	if ce == 0 {
		goto H
	}
	nS = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < nS {
		goto H
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = nT
	if nT != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
H:
	if cf == 0 {
		goto I
	}
	nU = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < nU {
		goto I
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = nV
	if nV != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
I:
	if cg == 0 {
		goto J
	}
	nW = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < nW {
		goto J
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = nX
	if nX != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
J:
	if b7 == 0 {
		goto K
	}
	nY = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < nY {
		goto K
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = nZ
	if nZ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
K:
	if b6 == 0 {
		goto L
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < n0 {
		goto L
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = n1
	if n1 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
L:
	if b8 == 0 {
		goto M
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < n2 {
		goto M
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = n3
	if n3 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
M:
	if b9 == 0 {
		goto N
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < n4 {
		goto N
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = n5
	if n5 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
N:
	n6 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < n6 {
		goto aq
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = n7
	if n7 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
aq:
	m.G0 = b + 80
	return nJ
O:
	dh = fI
	di = fJ
	dj = fK
	dk = fL
	dl = fM
	dm = 0
	dn = fN
	do = fO
	dp = fP
	dq = fQ
	dr = fR
	ds = fS
	dt = fT
	du = fU
	goto w
ar:
	nt = 0
	fI = nt
	fJ = ni
	fK = nj
	fL = nt
	fM = nk
	fN = nl
	fO = nm
	fP = nn
	fQ = no
	fR = np
	fS = nq
	fT = nr
	fU = ns
	goto O
P:
	ni = fy
	nj = 0
	nk = fz
	nl = fA
	nm = fB
	nn = fC
	no = fD
	np = fE
	nq = fF
	nr = fG
	ns = fH
	goto ar
a:
	fy = v
	fz = w
	fA = x
	fB = y
	fC = z
	fD = A
	fE = B
	fF = C
	fG = D
	fH = 0
	goto P
as:
	a1 = 0
	v = nf
	w = ng
	x = nh
	y = a1
	z = a1
	A = a1
	B = a1
	C = a1
	D = a1
	goto a
v:
	nf = fx
	ng = 0
	nh = 2784
	goto as
bS:
	gg = m.Env.PyErr_Occurred(m)
	a = m.M
	if gg == 0 {
		goto b0
	}
	oi = m.G11
	oj = *(*int32)(unsafe.Add(a, uint32(oi)))
	ok = m.G5
	ol = m.Env.PyErr_GivenExceptionMatches(m, gg, oj)
	a = m.M
	if ol == 0 {
		fx = ok
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b0:
	om = m.G5
	gh = Fn410(m, dN)
	a = m.M
	if gh == 0 {
		fx = om
		goto v
	}
	aj = gh
	goto am
bT:
	dO = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	gi = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < gi {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = gi + 1
b1:
	gj = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < gj {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = gj + 1
b2:
	gk = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gk {
		goto at
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gl
	if gl != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
at:
	bg = dP
	gm = b + 48
	gn = 1
	goto bU
bV:
	ox = m.Env.PyObject_GetAttr(m, l0, gx)
	a = m.M
	S = ox
	goto bW
bX:
	oy = m.G31
	if S == oy {
		goto au
	}
	oz = m.G30
	if S == oz {
		goto au
	}
	oA = m.G5
	if S != oA {
		goto b3
	}
au:
	oB = m.G31
	gC = base.B2i32(S == oB)
b4:
	gD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gD {
		goto av
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gE
	if gE != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
av:
	if gC != 0 {
		goto b5
	}
	d = 0
aw:
	o5 = m.G31
	if l0 == o5 {
		goto ax
	}
	o6 = m.G30
	if l0 == o6 {
		goto ax
	}
	o7 = m.G5
	if l0 != o7 {
		goto b6
	}
ax:
	o8 = m.G31
	hn = base.B2i32(l0 == o8)
b7:
	if hn != 0 {
		goto b8
	}
	ho = m.G1
	o9 = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[2])))
	dV = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[20])))
	pa = *(*int32)(unsafe.Add(a, uint32(dV)+12))
	cl = m.Env.X_PyDict_GetItem_KnownHash(m, o9, dV, pa)
	a = m.M
	if cl == 0 {
		goto b9
	}
	hp = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < hp {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = hp + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cl
cb:
	sm = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[6])))
	sn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mK = *(*int32)(unsafe.Add(a, uint32(sn)+72))
	if mK == 0 {
		goto cc
	}
	so = m.T0[mK].(func(*base.Module, int32, int32) int32)(m, l0, mJ)
	a = m.M
	ar = so
cd:
	cW = 2796
	cX = 0
	if ar == cX {
		fu = d
		fv = cW
		fw = cX
		goto Q
	}
	sq = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[22])))
	sr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mM = *(*int32)(unsafe.Add(a, uint32(sr)+72))
	if mM == 0 {
		goto ce
	}
	ss = m.T0[mM].(func(*base.Module, int32, int32) int32)(m, l0, mL)
	a = m.M
	E = ss
cf:
	if E != 0 {
		goto cg
	}
	ad = 0
	cY = ad
	cZ = ad
	c0 = ad
	c1 = d
	c2 = ad
	c3 = cW
	c4 = cX
	c5 = ad
	c6 = ad
	c7 = ad
	c8 = ad
	c9 = ad
	da = ad
	db = ar
R:
	dv = cY
	dw = c
	dx = cZ
	dy = c0
	dz = c1
	dA = c2
	dB = c3
	dC = c4
	dD = c5
	dE = c6
	dF = c7
	dG = c8
	dH = c9
	dI = da
	dJ = 0
	dK = db
	goto x
Q:
	b5 = 0
	v = c
	w = fu
	x = fv
	y = fw
	z = b5
	A = b5
	B = b5
	C = b5
	D = b5
	goto a
j:
	fn = *(*int32)(unsafe.Add(a, uint32(b)+76))
	sF = *(*int32)(unsafe.Add(a, uint32(fn)+4))
	sG = m.G43
	if sF == sG {
		goto ch
	}
	as = 0
	dd = b + 48 | 4
	de = -2147483645
S:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = av
	sH = m.G1
	sI = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = sI
	sJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aw = Fn399(m, sJ, dd, de)
	a = m.M
	if as == 0 {
		goto T
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < mZ {
		goto T
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = m0
	if m0 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
T:
	m1 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < m1 {
		goto ay
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = m2
	if m2 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ay:
	m3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < m3 {
		goto az
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = m4
	if m4 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
az:
	fs = *(*int32)(unsafe.Add(a, uint32(b)+76))
	m5 = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < m5 {
		goto aA
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = m6
	if m6 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
aA:
	ft = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ft
	if aw == ft {
		fu = d
		fv = cW
		fw = ft
		goto Q
	}
	if d == 0 {
		goto U
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < m7 {
		goto U
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = m8
	if m8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aw
	m9 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < m9 {
		na = aw
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = m9 + 1
	sK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	na = sK
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = na
	df = 0
	sL = m.G1
	sM = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[23])))
	nb = m.Env.PyObject_VectorcallMethod(m, sM, b+48, int32(-2147483646), df)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dg == df {
		goto V
	}
	nc = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < nc {
		goto V
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = nd
	if nd != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
V:
	ne = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ne
	if nb == ne {
		goto cj
	}
	ae = 0
	a2 = c
	at = aw
	a3 = df
	a4 = ae
	a5 = ae
	a6 = ae
	a7 = ae
	a8 = ae
	a9 = ae
	ba = ae
	bb = ae
	bc = ae
	bd = ae
	be = nb
	goto d
aB:
	if 1073741823 < fm {
		av = dc
		goto j
	}
	mU = fm + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = mU
	if mU != 0 {
		av = dc
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	av = dc
	goto j
k:
	if b2 != 0 {
		goto ck
	}
	R = 0
	ax = R
	ay = c
	az = R
	af = R
	aA = R
	aB = d
	aC = R
	aD = cW
	aE = cX
	aF = R
	aG = R
	aH = R
	aI = R
	aJ = R
	aK = R
	ag = R
	ah = E
	ai = ar
	goto c
cl:
	mS = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if mQ != 0 {
		goto cm
	}
	fl = mS
cn:
	mT = base.I32_div_s(fl, int32(2))
	sD = m.Env.PyLong_FromLong(m, mT-base.B2i32(fl < mT<<1))
	a = m.M
	b2 = sD
	goto k
l:
	mH = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < mH {
		goto aC
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = mI
	if mI != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aC:
	cY = cJ
	cZ = cV
	c0 = cK
	c1 = cL
	c2 = gz
	c3 = cM
	c4 = cN
	c5 = cO
	c6 = cP
	c7 = cQ
	c8 = cR
	c9 = cS
	da = cT
	db = cU
	goto R
W:
	ac = 0
	cJ = ac
	a0 = fg
	cK = ac
	cL = fh
	cM = fi
	cN = fj
	cO = ac
	cP = ac
	cQ = ac
	cR = ac
	cS = ac
	cT = ac
	cU = ac
	cV = ac
	goto l
aD:
	fg = mE
	fh = mF
	fi = mG
	fj = 0
	goto W
b3:
	gA = 0
	gB = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	if gA <= gB {
		gC = gB
		goto b4
	}
	mE = S
	mF = gA
	mG = 2786
	goto aD
aE:
	b1 = 0
	v = c
	w = d
	x = 2800
	y = b1
	z = cm
	A = b1
	B = b1
	C = b1
	D = b1
	goto a
X:
	mD = 0
	v = c
	w = d
	x = fe
	y = g
	z = e
	A = t
	B = ff
	C = mD
	D = mD
	goto a
aF:
	mC = 0
	ax = mo
	ay = mp
	az = mq
	af = mr
	aA = ms
	aB = mt
	aC = mu
	aD = mv
	aE = g
	aF = e
	aG = mw
	aH = mx
	aI = my
	aJ = mz
	aK = mA
	ag = mB
	ah = mC
	ai = mC
	goto c
aG:
	mo = mb
	mp = mc
	mq = md
	mr = me
	ms = mf
	mt = mg
	mu = mh
	mv = mi
	mw = mj
	mx = mk
	my = ml
	mz = mm
	mA = mn
	mB = 0
	goto aF
aH:
	mb = lZ
	mc = c
	md = l2
	me = l3
	mf = l4
	mg = d
	mh = 0
	mi = l5
	mj = l6
	mk = l7
	ml = l8
	mm = l9
	mn = ma
	goto aG
aI:
	fd = 0
	lZ = fd
	l2 = fd
	l3 = lS
	l4 = fd
	l5 = lT
	l6 = lU
	l7 = lV
	l8 = lW
	l9 = lX
	ma = lY
	goto aH
Y:
	fc = 0
	lS = e8
	lT = e9
	lU = fa
	lV = fb
	lW = fc
	lX = fc
	lY = fc
	goto aI
b:
	v = c
	w = d
	x = ao
	y = g
	z = e
	A = t
	B = ap
	C = aq
	D = 0
	goto a
aJ:
	fI = 0
	fJ = c
	fK = lN
	fL = bv
	fM = d
	fN = lO
	fO = g
	fP = e
	fQ = lP
	fR = lQ
	fS = i
	fT = f
	fU = lR
	goto O
e:
	lM = 0
	lN = lM
	lO = b0
	lP = t
	lQ = u
	lR = lM
	goto aJ
aK:
	lN = o
	lO = lK
	lP = lL
	lQ = j
	lR = q
	goto aJ
f:
	lJ = 0
	dv = bM
	dw = bN
	dx = bO
	dy = bP
	dz = bQ
	dA = lJ
	dB = bR
	dC = bS
	dD = bT
	dE = bU
	dF = bV
	dG = bW
	dH = bX
	dI = bY
	dJ = bZ
	dK = lJ
	goto x
aL:
	*(*int32)(unsafe.Add(a, uint32(cI))) = ly + 1
	a2 = lw
	at = cI
	a3 = lB
	a4 = lC
	a5 = lD
	a6 = lF
	a7 = lE
	a8 = lG
	a9 = lH
	ba = lx
	bb = lI
	bc = lz
	bd = lA
	be = cI
	goto d
b5:
	gF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gF {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gF + 1
co:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	oC = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bh
	if bh != 0 {
		goto cp
	}
	gN = l0
cq:
	U = 0
	bM = U
	bN = c
	bO = U
	bP = U
	bQ = U
	bR = 2787
	bS = U
	bT = U
	bU = U
	bV = U
	bW = U
	bX = U
	bY = U
	bZ = gN
	goto f
cr:
	oG = m.G31
	if s == oG {
		goto aM
	}
	oH = m.G30
	if s == oH {
		goto aM
	}
	oI = m.G5
	if s != oI {
		goto cs
	}
aM:
	oJ = m.G31
	gQ = base.B2i32(s == oJ)
ct:
	if gQ == 0 {
		goto cu
	}
	n = 0
	gR = *(*int32)(unsafe.Add(a, uint32(s)))
	if gR < 1073741824 {
		lw = c
		lx = n
		ly = gR
		lz = n
		cI = s
		lA = n
		lB = n
		lC = n
		lD = n
		lE = n
		lF = n
		lG = n
		lH = n
		lI = n
		goto aL
	}
	a2 = c
	at = s
	a3 = n
	a4 = n
	a5 = n
	a6 = n
	a7 = n
	a8 = n
	a9 = n
	ba = n
	bb = n
	bc = n
	bd = n
	be = s
	goto d
cp:
	gG = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gG {
		gH = bh
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = gG + 1
	oD = *(*int32)(unsafe.Add(a, uint32(b)+76))
	gH = oD
cv:
	oE = m.G1
	oF = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[12])))
	s = m.Env.PyObject_VectorcallMethod(m, oF, b+48, int32(-2147483647), gH)
	a = m.M
	gI = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gI {
		goto aN
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = gJ
	if gJ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aN:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	gK = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < gK {
		goto aO
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = gL
	if gL != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
aO:
	gM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gM
	if s != 0 {
		goto cr
	}
	gN = gM
	goto cq
cs:
	gO = 0
	gP = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if gO <= gP {
		gQ = gP
		goto ct
	}
	bi = 0
	v = c
	w = s
	x = 2788
	y = gO
	z = bi
	A = bi
	B = bi
	C = bi
	D = bi
	goto a
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l0
	gS = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gS {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gS + 1
cw:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	oK = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[13])))
	Y = m.Env.PyObject_VectorcallMethod(m, oL, b+48, int32(-2147483647), ci)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cj == ci {
		goto Z
	}
	gT = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < gT {
		goto Z
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = gU
	if gU != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
Z:
	gV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gV
	if Y == gV {
		goto aP
	}
	oM = m.G31
	if Y == oM {
		goto aQ
	}
	oN = m.G30
	if Y == oN {
		goto aQ
	}
	oO = m.G5
	if Y != oO {
		goto cx
	}
aQ:
	oP = m.G31
	gY = base.B2i32(Y == oP)
cy:
	gZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gZ {
		goto aR
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = g0
	if g0 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aR:
	if gY == 0 {
		d = s
		goto aw
	}
	oQ = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[6])))
	oR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(oR)+72))
	if g2 == 0 {
		goto cz
	}
	oS = m.T0[g2].(func(*base.Module, int32, int32) int32)(m, l0, g1)
	a = m.M
	V = oS
cA:
	if V == 0 {
		goto aP
	}
	oU = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[27])))
	if V != g3 {
		goto cB
	}
	ck = 1
aa:
	g7 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < g7 {
		goto aS
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = g8
	if g8 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aS:
	if ck == 0 {
		d = s
		goto aw
	}
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dR
	g9 = 2792
	oZ = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[34])))
	al = Fn382(m, o0)
	a = m.M
	if al == dR {
		fu = s
		fv = g9
		fw = dR
		goto Q
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	o2 = m.G43
	if o1 == o2 {
		goto cC
	}
	bj = al
	he = b + 52
	hf = -2147483647
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	o3 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o3
	hg = Fn399(m, bj, he, hf)
	a = m.M
	o4 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn368(m, o4)
	a = m.M
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dU
	hh = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hh {
		goto aT
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = hi
	if hi != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aT:
	k = 0
	if hg != 0 {
		a2 = c
		at = s
		a3 = dU
		a4 = k
		a5 = k
		a6 = k
		a7 = k
		a8 = k
		a9 = k
		ba = k
		bb = k
		bc = k
		bd = k
		be = hg
		goto d
	}
	ax = k
	ay = c
	az = k
	af = k
	aA = k
	aB = s
	aC = k
	aD = g9
	aE = dU
	aF = k
	aG = k
	aH = k
	aI = k
	aJ = k
	aK = k
	ag = k
	ah = k
	ai = k
	goto c
aP:
	bk = 0
	v = c
	w = s
	x = 2791
	y = bk
	z = ci
	A = bk
	B = bk
	C = bk
	D = bk
	goto a
aU:
	fg = hj
	fh = s
	fi = 2791
	fj = hk
	goto W
cx:
	gW = 0
	gX = m.Env.PyObject_IsTrue(m, Y)
	a = m.M
	if gX < gW {
		hj = Y
		hk = gW
		goto aU
	}
	gY = gX
	goto cy
cz:
	oT = m.Env.PyObject_GetAttr(m, l0, g1)
	a = m.M
	V = oT
	goto cA
cB:
	g4 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	oV = m.G36
	if g4 == oV {
		oW = *(*int32)(unsafe.Add(a, uint32(V)+8))
		ck = oW & 1
		goto aa
	}
	oX = m.G35
	if g4 == oX {
		sN = *(*float64)(unsafe.Add(a, uint32(V)+8))
		ck = base.F64_eq(sN, float64(0))
		goto aa
	}
	g5 = 0
	oY = m.Env.PyObject_RichCompare(m, V, g3, int32(2))
	a = m.M
	g6 = Fn423(m, oY)
	a = m.M
	if g6 < g5 {
		hj = V
		hk = g5
		goto aU
	}
	ck = g6
	goto aa
cC:
	dS = *(*int32)(unsafe.Add(a, uint32(al)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(al)+8))
	ha = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < ha {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = ha + 1
cE:
	hb = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < hb {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = hb + 1
cF:
	hc = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hc {
		goto aV
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hd
	if hd != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aV:
	bj = dT
	he = b + 48
	hf = 2
	goto cD
b6:
	hl = 0
	hm = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	if hl <= hm {
		hn = hm
		goto b7
	}
	bl = 0
	v = c
	w = d
	x = 2794
	y = hl
	z = bl
	A = bl
	B = bl
	C = bl
	D = bl
	goto a
b8:
	pe = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[6])))
	pf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ht = *(*int32)(unsafe.Add(a, uint32(pf)+72))
	if ht == 0 {
		goto cG
	}
	pg = m.T0[ht].(func(*base.Module, int32, int32) int32)(m, l0, hs)
	a = m.M
	N = pg
cH:
	cm = 0
	if N != 0 {
		goto cI
	}
	bm = 0
	v = c
	w = d
	x = 2799
	y = bm
	z = cm
	A = bm
	B = bm
	C = bm
	D = bm
	goto a
b9:
	hq = m.Env.PyErr_Occurred(m)
	a = m.M
	if hq == 0 {
		goto aW
	}
	pb = m.G11
	pc = *(*int32)(unsafe.Add(a, uint32(pb)))
	pd = m.Env.PyErr_GivenExceptionMatches(m, hq, pc)
	a = m.M
	if pd != 0 {
		goto cJ
	}
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	v = c
	w = d
	x = 2796
	y = au
	z = au
	A = au
	B = au
	C = au
	D = au
	goto a
aW:
	hr = Fn410(m, dV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hr
	if hr != 0 {
		goto cb
	}
	nf = c
	ng = d
	nh = 2796
	goto as
cJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aW
cG:
	ph = m.Env.PyObject_GetAttr(m, l0, hs)
	a = m.M
	N = ph
	goto cH
cI:
	pi = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[29])))
	if N != hu {
		goto cK
	}
	bn = 1
m:
	hy = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hy {
		goto aX
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hz
	if hz != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aX:
	if bn == 0 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	hA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hA {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hA + 1
cM:
	hB = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[2])))
	dW = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[14])))
	pp = *(*int32)(unsafe.Add(a, uint32(dW)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, po, dW, pp)
	a = m.M
	if bo == 0 {
		goto cN
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hC {
		aL = bo
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = hC + 1
	aL = bo
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aL
	pt = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pt
	hF = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pu
	pv = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[9])))
	hG = 0
	hH = m.Env.PyObject_VectorcallMethod(m, pv, b+48, int32(-2147483645), hG)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cn == hG {
		goto ab
	}
	hI = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < hI {
		goto ab
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = hJ
	if hJ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	hK = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hK {
		goto aZ
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = hL
	if hL != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aZ:
	dX = 0
	if hH == dX {
		goto cO
	}
	Z = 0
	fV = Z
	fW = c
	fX = Z
	fY = Z
	fZ = d
	f0 = Z
	f1 = dX
	f2 = Z
	f3 = Z
	f4 = Z
	f5 = Z
	f6 = Z
	f7 = Z
	f8 = hH
	goto bY
cK:
	hv = *(*int32)(unsafe.Add(a, uint32(N)+4))
	pj = m.G36
	if hv != pj {
		goto cP
	}
	pk = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if pk&-6 != 8 {
		bn = 0
		goto m
	}
	pn = *(*int32)(unsafe.Add(a, uint32(N)+12))
	bn = base.B2i32(pn == 1)
	goto m
cP:
	pl = m.G35
	if hv == pl {
		sO = *(*float64)(unsafe.Add(a, uint32(N)+8))
		bn = base.F64_eq(sO, float64(1))
		goto m
	}
	hw = 0
	pm = m.Env.PyObject_RichCompare(m, N, hu, int32(2))
	a = m.M
	hx = Fn423(m, pm)
	a = m.M
	if hw <= hx {
		bn = hx
		goto m
	}
	fg = N
	fh = d
	fi = 2799
	fj = hw
	goto W
cL:
	pw = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[28])))
	px = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hN = *(*int32)(unsafe.Add(a, uint32(px)+72))
	if hN == 0 {
		goto cQ
	}
	py = m.T0[hN].(func(*base.Module, int32, int32) int32)(m, c, hM)
	a = m.M
	L = py
cR:
	if L != 0 {
		goto cS
	}
	bq = 0
	v = c
	w = d
	x = 2822
	y = bq
	z = cm
	A = bq
	B = bq
	C = bq
	D = bq
	goto a
cN:
	hD = m.Env.PyErr_Occurred(m)
	a = m.M
	if hD == 0 {
		goto cT
	}
	pq = m.G11
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	ps = m.Env.PyErr_GivenExceptionMatches(m, hD, pr)
	a = m.M
	if ps == 0 {
		goto aE
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cT:
	hE = Fn410(m, dW)
	a = m.M
	if hE == 0 {
		goto aE
	}
	aL = hE
	goto aY
cO:
	bp = 0
	v = c
	w = d
	x = 2800
	y = dX
	z = bp
	A = bp
	B = bp
	C = bp
	D = bp
	goto a
cQ:
	pz = m.Env.PyObject_GetAttr(m, c, hM)
	a = m.M
	L = pz
	goto cR
cS:
	hO = *(*int32)(unsafe.Add(a, uint32(L)+4))
	pA = m.G36
	pB = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[29])))
	if hO != pA {
		goto cU
	}
	dY = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if dY&1 == 0 {
		goto cV
	}
	hP = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hP {
		g = aM
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = hP + 1
	g = aM
a0:
	hU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hU {
		goto a1
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hV
	if hV != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
a1:
	hW = m.G1
	pL = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[2])))
	dZ = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[30])))
	pM = *(*int32)(unsafe.Add(a, uint32(dZ)+12))
	br = m.Env.X_PyDict_GetItem_KnownHash(m, pL, dZ, pM)
	a = m.M
	if br == 0 {
		goto cW
	}
	hX = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hX {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = hX + 1
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = br
	cp = br
cY:
	pQ = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	pR = m.G43
	if pQ == pR {
		goto cZ
	}
	am = 0
	cq = b + 52
	cr = -2147483647
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am
	pS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	e = Fn399(m, pS, cq, cr)
	a = m.M
	if am == 0 {
		goto ad
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < h5 {
		goto ad
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = h6
	if h6 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ad:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h7 = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < h7 {
		goto a2
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = h8
	if h8 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
a2:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cs
	if e != 0 {
		goto c0
	}
	ct = 0
	v = c
	w = d
	x = 2828
	y = g
	z = ct
	A = cs
	B = ct
	C = ct
	D = ct
	goto a
g:
	if aN != 0 {
		g = aN
		goto a0
	}
	mE = L
	mF = d
	mG = 2822
	goto aD
c1:
	hS = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if hQ != 0 {
		goto c2
	}
	hT = hS
c3:
	pK = m.Env.PyLong_FromLong(m, hT+1)
	a = m.M
	aN = pK
	goto g
cU:
	pH = m.G35
	if hO != pH {
		goto c4
	}
	sP = *(*float64)(unsafe.Add(a, uint32(L)+8))
	pI = m.Env.PyFloat_FromDouble(m, base.F64_add(sP, float64(1)))
	a = m.M
	aN = pI
	goto g
cV:
	hQ = dY & 2
	hR = int32(uint32(dY) >> 3)
	if hR == 1 {
		goto c1
	}
	if hR != 2 {
		goto c5
	}
	sR = int64(*(*uint32)(unsafe.Add(a, uint32(L)+16)))
	sS = int64(*(*uint32)(unsafe.Add(a, uint32(L)+12)))
	n8 = sR<<30 | sS
	if hQ != 0 {
		goto c6
	}
	n9 = n8
c7:
	pC = m.Env.PyLong_FromLongLong(m, n9+1)
	a = m.M
	aN = pC
	goto g
c5:
	pD = m.G36
	pE = *(*int32)(unsafe.Add(a, uint32(pD)+48))
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	pG = m.T0[pF].(func(*base.Module, int32, int32) int32)(m, L, aM)
	a = m.M
	aN = pG
	goto g
c6:
	n9 = 0 - n8
	goto c7
c4:
	pJ = m.Env.PyNumber_Add(m, L, aM)
	a = m.M
	aN = pJ
	goto g
c2:
	hT = 0 - hS
	goto c3
cW:
	hY = m.Env.PyErr_Occurred(m)
	a = m.M
	if hY == 0 {
		goto a3
	}
	pN = m.G11
	pO = *(*int32)(unsafe.Add(a, uint32(pN)))
	pP = m.Env.PyErr_GivenExceptionMatches(m, hY, pO)
	a = m.M
	if pP != 0 {
		goto c8
	}
	hZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hZ
	h0 = hZ
c9:
	co = 0
	v = c
	w = d
	x = 2828
	y = g
	z = h0
	A = co
	B = co
	C = co
	D = co
	goto a
a3:
	d0 = Fn410(m, dZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d0
	if d0 != 0 {
		cp = d0
		goto cY
	}
	h0 = cm
	goto c9
c8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a3
cZ:
	d1 = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	h1 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < h1 {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = h1 + 1
da:
	h2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < h2 {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = h2 + 1
db:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d1
	d3 = 2
	d4 = b + 48
	h3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < h3 {
		am = bs
		cq = d4
		cr = d3
		goto ac
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = h4
	if h4 != 0 {
		am = bs
		cq = d4
		cr = d3
		goto ac
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
	am = bs
	cq = d4
	cr = d3
	goto ac
c0:
	pT = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[36])))
	pU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ia = *(*int32)(unsafe.Add(a, uint32(pU)+72))
	if ia == 0 {
		goto dc
	}
	pV = m.T0[ia].(func(*base.Module, int32, int32) int32)(m, e, h9)
	a = m.M
	F = pV
dd:
	ib = 2829
	if F != 0 {
		goto de
	}
	d6 = 0
	v = c
	w = d
	x = ib
	y = g
	z = e
	A = cs
	B = d6
	C = d6
	D = d6
	goto a
dc:
	pW = m.Env.PyObject_GetAttr(m, e, h9)
	a = m.M
	F = pW
	goto dd
de:
	pX = *(*int32)(unsafe.Add(a, uint32(F)+4))
	pY = m.G36
	pZ = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[29])))
	if pX != pY {
		goto ae
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if d7&1 == 0 {
		goto df
	}
	id = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < id {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = id + 1
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
dh:
	ii = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ii {
		goto a4
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ij
	if ij != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
a4:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ik = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ik
	p7 = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[36])))
	p8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	im = *(*int32)(unsafe.Add(a, uint32(p8)+72))
	if im == ik {
		goto di
	}
	p9 = m.T0[im].(func(*base.Module, int32, int32) int32)(m, e, il)
	a = m.M
	W = p9
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	d9 = 2830
	ea = 0
	if W == ea {
		fe = d9
		ff = ea
		goto X
	}
	qb = *(*int32)(unsafe.Add(a, uint32(W)+4))
	qc = m.G36
	if qb != qc {
		goto dk
	}
	in = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if in&1 == 0 {
		goto dl
	}
	io = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < io {
		X = W
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = io + 1
	X = W
a5:
	ec = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ir = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < ir {
		goto a6
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = is
	if is != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	qh = m.G31
	if X == qh {
		goto a7
	}
	qi = m.G30
	if X == qi {
		goto a7
	}
	qj = m.G5
	if X != qj {
		goto dm
	}
a7:
	qk = m.G31
	iv = base.B2i32(X == qk)
dn:
	iw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < iw {
		goto a8
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ix
	if ix != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a8:
	ql = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[31])))
	qm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(qm)+72))
	if iv == 0 {
		goto do
	}
	if cv == 0 {
		goto dp
	}
	qn = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, e, cu)
	a = m.M
	I = qn
dq:
	iy = 2831
	ed = 0
	if I == ed {
		fe = iy
		ff = ed
		goto X
	}
	iz = *(*int32)(unsafe.Add(a, uint32(I)+4))
	qp = m.G36
	qq = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[25])))
	if iz != qp {
		goto dr
	}
	ee = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if ee&1 == 0 {
		goto ds
	}
	iB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < iB {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = iB + 1
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
du:
	iE = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < iE {
		goto a9
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = iF
	if iF != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a9:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+76))
	iG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = iG
	qz = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[26])))
	qA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iI = *(*int32)(unsafe.Add(a, uint32(qA)+72))
	if iI == iG {
		goto dv
	}
	qB = m.T0[iI].(func(*base.Module, int32, int32) int32)(m, l0, iH)
	a = m.M
	cw = qB
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cw
	cx = 2832
	ef = 0
	if cw == ef {
		ao = cx
		ap = aO
		aq = ef
		goto b
	}
	iJ = m.Env.PyObject_Size(m, cw)
	a = m.M
	if iJ == -1 {
		ao = cx
		ap = aO
		aq = ef
		goto b
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b)+76))
	iK = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < iK {
		goto ba
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = iL
	if iL != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
ba:
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eh
	iM = 1
	ei = m.Env.PyLong_FromSsize_t(m, iJ>>(uint(iM)%32)+iM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ei
	if ei == eh {
		ao = cx
		ap = aO
		aq = eh
		goto b
	}
	qD = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	qE = m.G36
	if qD == qE {
		u = aO
		goto af
	}
	iN = 0
	qF = Fn707(m, b+76)
	a = m.M
	if qF < iN {
		ao = cx
		ap = aO
		aq = iN
		goto b
	}
	u = aO
af:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eo
	f = Fn626(m, g, i, eo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	if f != 0 {
		goto dx
	}
	v = c
	w = d
	x = 2838
	y = g
	z = e
	A = t
	B = u
	C = i
	D = eo
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bt
	if bt != 0 {
		goto dh
	}
	e8 = F
	e9 = ib
	fa = cs
	fb = 0
	goto Y
dy:
	p6 = m.Env.PyLong_FromLong(m, int32(uint32(d8)>>1))
	a = m.M
	bt = p6
	goto n
dz:
	p2 = m.G36
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)+48))
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)+48))
	p5 = m.T0[p4].(func(*base.Module, int32, int32) int32)(m, F, ic)
	a = m.M
	bt = p5
	goto n
ae:
	p1 = m.Env.PyNumber_Rshift(m, F, ic)
	a = m.M
	bt = p1
	goto n
df:
	ie = d7 & 2
	ig = int32(uint32(d7) >> 3)
	if ig == 1 {
		goto dA
	}
	if ig != 2 {
		goto dz
	}
	sT = int64(*(*uint32)(unsafe.Add(a, uint32(F)+16)))
	sU = int64(*(*uint32)(unsafe.Add(a, uint32(F)+12)))
	oa = sT<<30 | sU
	if ie != 0 {
		goto dB
	}
	f9 = oa
dC:
	if f9 < 0 {
		goto ae
	}
	p0 = m.Env.PyLong_FromLongLong(m, int64(uint64(f9)>>1))
	a = m.M
	bt = p0
	goto n
dA:
	ih = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if ie != 0 {
		goto dD
	}
	d8 = ih
dE:
	if 0 <= d8 {
		goto dy
	}
	goto ae
dB:
	f9 = 0 - oa
	goto dC
dD:
	d8 = 0 - ih
	goto dE
di:
	qa = m.Env.PyObject_GetAttr(m, e, il)
	a = m.M
	W = qa
	goto dj
bb:
	if eb == 0 {
		fe = d9
		ff = ea
		goto X
	}
	X = eb
	goto a5
dk:
	qe = m.G1
	qf = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[29])))
	qg = m.Env.PyNumber_And(m, W, qf)
	a = m.M
	eb = qg
	goto bb
dl:
	ip = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if in&2 == 0 {
		iq = ip
		goto dF
	}
	iq = 1073741824 - ip
dF:
	qd = m.Env.PyLong_FromLong(m, iq&1)
	a = m.M
	eb = qd
	goto bb
dm:
	it = 0
	iu = m.Env.PyObject_IsTrue(m, X)
	a = m.M
	if iu < it {
		e8 = X
		e9 = d9
		fa = t
		fb = it
		goto Y
	}
	iv = iu
	goto dn
do:
	if cv == 0 {
		goto dG
	}
	qG = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, e, cu)
	a = m.M
	ak = qG
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak
	if ak != 0 {
		goto dI
	}
	ej = 0
	v = c
	w = d
	x = 2834
	y = g
	z = e
	A = t
	B = ej
	C = ej
	D = ej
	goto a
dp:
	qo = m.Env.PyObject_GetAttr(m, e, cu)
	a = m.M
	I = qo
	goto dq
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bu
	if bu == 0 {
		e8 = I
		e9 = iy
		fa = t
		fb = ed
		goto Y
	}
	goto du
dJ:
	qv = m.G36
	qw = *(*int32)(unsafe.Add(a, uint32(qv)+48))
	qx = *(*int32)(unsafe.Add(a, uint32(qw)+8))
	qy = m.T0[qx].(func(*base.Module, int32, int32) int32)(m, I, iA)
	a = m.M
	bu = qy
	goto o
dr:
	qs = m.G35
	if iz != qs {
		goto dK
	}
	sQ = *(*float64)(unsafe.Add(a, uint32(I)+8))
	qt = m.Env.PyFloat_FromDouble(m, base.F64_mul(sQ, float64(10)))
	a = m.M
	bu = qt
	goto o
ds:
	if ee&-8 != 8 {
		goto dJ
	}
	iC = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if ee&2 != 0 {
		goto dL
	}
	iD = iC
dM:
	qr = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(iD)*10)
	a = m.M
	bu = qr
	goto o
dL:
	iD = 0 - iC
	goto dM
dK:
	qu = m.Env.PyNumber_Multiply(m, I, iA)
	a = m.M
	bu = qu
	goto o
dv:
	qC = m.Env.PyObject_GetAttr(m, l0, iH)
	a = m.M
	cw = qC
	goto dw
dG:
	qH = m.Env.PyObject_GetAttr(m, e, cu)
	a = m.M
	ak = qH
	goto dH
dI:
	iO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = iO
	qI = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[26])))
	qJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iQ = *(*int32)(unsafe.Add(a, uint32(qJ)+72))
	if iQ == iO {
		goto dN
	}
	qK = m.T0[iQ].(func(*base.Module, int32, int32) int32)(m, l0, iP)
	a = m.M
	cy = qK
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cy
	cz = 2835
	ek = 0
	if cy == ek {
		ao = cz
		ap = ak
		aq = ek
		goto b
	}
	iR = m.Env.PyObject_Size(m, cy)
	a = m.M
	if iR == -1 {
		ao = cz
		ap = ak
		aq = ek
		goto b
	}
	el = *(*int32)(unsafe.Add(a, uint32(b)+76))
	iS = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < iS {
		goto bc
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = iT
	if iT != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
bc:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = em
	iU = 1
	en = m.Env.PyLong_FromSsize_t(m, (iR+iU)>>(uint(iU)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = en
	if en == em {
		ao = cz
		ap = ak
		aq = em
		goto b
	}
	qM = *(*int32)(unsafe.Add(a, uint32(en)+4))
	qN = m.G36
	if qM == qN {
		u = ak
		goto af
	}
	iV = 0
	qO = Fn707(m, b+76)
	a = m.M
	if qO < iV {
		ao = cz
		ap = ak
		aq = iV
		goto b
	}
	u = ak
	goto af
dN:
	qL = m.Env.PyObject_GetAttr(m, l0, iP)
	a = m.M
	cy = qL
	goto dO
dx:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bv
	qP = m.G1
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[27])))
	iW = Fn595(m, f, qQ)
	a = m.M
	if !(bv <= iW) {
		b0 = 2839
		goto e
	}
	if iW == 0 {
		goto dP
	}
	qR = m.G1
	qS = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[37])))
	qT = m.G5
	ep = m.Env.PyNumber_Power(m, qS, f, qT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ep
	iX = 2840
	if ep == 0 {
		b0 = iX
		goto e
	}
	eq = Fn572(m, u, ep, 1)
	a = m.M
	if eq == 0 {
		b0 = iX
		goto e
	}
	er = *(*int32)(unsafe.Add(a, uint32(b)+76))
	iY = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < iY {
		goto bd
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = iZ
	if iZ != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
bd:
	es = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = es
	i0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < i0 {
		goto be
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = i1
	if i1 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
be:
	et = m.G31
	i2 = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741824 <= i2 {
		o = es
		j = eq
		q = et
		goto bf
	}
	jE = es
	jF = i2
	jG = eq
	eH = et
dQ:
	*(*int32)(unsafe.Add(a, uint32(eH))) = jF + 1
	o = jE
	j = jG
	q = eH
bf:
	l = Fn394(m, t, f, 1)
	a = m.M
	if l != 0 {
		goto dR
	}
	lK = 2845
	lL = t
	goto aK
dP:
	aP = 2843
	aQ = m.Env.PyNumber_Negative(m, f)
	a = m.M
	if aQ == 0 {
		b0 = aP
		goto e
	}
	qU = m.G1
	qV = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[37])))
	qW = m.G5
	i3 = m.Env.PyNumber_Power(m, qV, aQ, qW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i3
	if i3 == 0 {
		eu = 0
		lZ = eu
		l2 = eu
		l3 = aQ
		l4 = bv
		l5 = aP
		l6 = t
		l7 = u
		l8 = i
		l9 = f
		ma = eu
		goto aH
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < i4 {
		goto bg
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = i5
	if i5 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bg:
	qX = *(*int32)(unsafe.Add(a, uint32(b)+76))
	G = m.Env.PyNumber_Divmod(m, u, qX)
	a = m.M
	if G == 0 {
		b0 = aP
		goto e
	}
	ev = *(*int32)(unsafe.Add(a, uint32(b)+76))
	i6 = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < i6 {
		goto bh
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = i7
	if i7 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	i8 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	qY = m.G21
	if i8 == qY {
		goto dS
	}
	qZ = m.G20
	if i8 != qZ {
		goto dT
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if i9 != 2 {
		bw = i9
		goto bi
	}
	ja = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(ja)))
	jb = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < jb {
		jc = ja
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(ew))) = jb + 1
	q0 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	jc = q0
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(jc)+4))
	jd = *(*int32)(unsafe.Add(a, uint32(ex)))
	if jd <= 1073741823 {
		jj = jd
		eB = ex
		goto bj
	}
	bx = ex
bk:
	jk = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jk {
		P = bx
		goto p
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jl
	if jl == 0 {
		jr = bx
		js = G
		goto bl
	}
	P = bx
p:
	eF = *(*int32)(unsafe.Add(a, uint32(b)+76))
	jt = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < jt {
		goto bm
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ju
	if ju != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	rb = m.G31
	if P == rb {
		goto bn
	}
	rc = m.G30
	if P == rc {
		goto bn
	}
	rd = m.G5
	if P != rd {
		goto dV
	}
bn:
	re = m.G31
	jx = base.B2i32(P == re)
dW:
	rf = m.G31
	rg = m.G30
	if jx != 0 {
		goto dX
	}
	cA = rf
dY:
	jy = *(*int32)(unsafe.Add(a, uint32(cA)))
	if jy <= 1073741823 {
		jE = P
		jF = jy
		jG = eF
		eH = cA
		goto dQ
	}
	o = P
	j = eF
	q = cA
	goto bf
q:
	lS = G
	lT = aP
	lU = t
	lV = u
	lW = i
	lX = f
	lY = cB
	goto aI
bo:
	jA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < jA {
		goto bp
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = jB
	if jB != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bp:
	eG = 0
	rh = Fn553(m)
	a = m.M
	if rh == eG {
		goto dZ
	}
	fy = c
	fz = d
	fA = aP
	fB = g
	fC = e
	fD = t
	fE = u
	fF = i
	fG = f
	fH = eG
	goto P
bl:
	m.Env.X_Py_Dealloc(m, js)
	a = m.M
	P = jr
	goto p
dT:
	O = m.Env.PyObject_GetIter(m, G)
	a = m.M
	if O != 0 {
		goto d0
	}
	cB = 0
	goto q
bj:
	*(*int32)(unsafe.Add(a, uint32(eB))) = jj + 1
	bx = eB
	goto bk
d1:
	ez = *(*int32)(unsafe.Add(a, uint32(G)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ez
	jh = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < jh {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = jh + 1
d2:
	eA = *(*int32)(unsafe.Add(a, uint32(G)+20))
	ji = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741824 <= ji {
		bx = eA
		goto bk
	}
	jj = ji
	eB = eA
	goto bj
bi:
	if bw < 3 {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	q1 = m.G1
	q2 = m.G25
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)))
	q4 = m.Env.PyErr_Format(m, q3, q1+123429, b)
	a = m.M
	cB = 0
	goto q
dS:
	je = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if je == 2 {
		goto d1
	}
	bw = je
	goto bi
d3:
	ey = 0
	if bw < ey {
		cB = ey
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bw
	jf = m.G1
	if bw == 1 {
		goto d4
	}
	jg = 30434
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jf + jg
	q5 = m.G25
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)))
	q7 = m.Env.PyErr_Format(m, q6, jf+59554, b+16)
	a = m.M
	cB = ey
	goto q
d4:
	jg = 123923
	goto d5
d0:
	jm = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jm {
		goto bq
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jn
	if jn != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bq:
	q8 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(q8)+112))
	eD = m.T0[eC].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eD
	if eD == 0 {
		jz = 0
		goto bo
	}
	by = m.T0[eC].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	if by == 0 {
		jz = 1
		goto bo
	}
	jo = 0
	q9 = m.T0[eC].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	ra = Fn556(m, q9)
	a = m.M
	if !(jo <= ra) {
		eE = 0
		cJ = eE
		a0 = by
		cK = eE
		cL = d
		cM = 2843
		cN = g
		cO = e
		cP = t
		cQ = u
		cR = i
		cS = f
		cT = jo
		cU = O
		cV = eE
		goto l
	}
	jp = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < jp {
		P = by
		goto p
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = jq
	if jq != 0 {
		P = by
		goto p
	}
	jr = by
	js = O
	goto bl
dV:
	jv = 0
	jw = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	if jv <= jw {
		jx = jw
		goto dW
	}
	ni = c
	nj = P
	nk = d
	nl = 2844
	nm = g
	nn = e
	no = t
	np = eF
	nq = i
	nr = f
	ns = jv
	goto ar
dX:
	cA = rg
	goto dY
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jz
	jC = m.G1
	if eD != 0 {
		goto d6
	}
	jD = 30434
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jC + jD
	ri = m.G25
	rj = *(*int32)(unsafe.Add(a, uint32(ri)))
	rk = m.Env.PyErr_Format(m, rj, jC+59554, b+32)
	a = m.M
	fy = c
	fz = d
	fA = aP
	fB = g
	fC = e
	fD = t
	fE = u
	fF = i
	fG = f
	fH = eG
	goto P
d6:
	jD = 123923
	goto d7
dR:
	jH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < jH {
		goto br
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = jI
	if jI != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
br:
	rl = m.G1
	rm = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[25])))
	rn = m.G5
	cC = m.Env.PyNumber_Power(m, rm, g, rn)
	a = m.M
	if cC == 0 {
		lK = 2848
		lL = l
		goto aK
	}
	jJ = 2850
	jK = m.Env.PyNumber_FloorDivide(m, j, cC)
	a = m.M
	if jK == 0 {
		fI = cC
		fJ = c
		fK = o
		fL = bv
		fM = d
		fN = jJ
		fO = g
		fP = e
		fQ = l
		fR = j
		fS = i
		fT = f
		fU = q
		goto O
	}
	eI = 0
	eJ = jK
	eK = cC
	bz = eI
	p = eJ
	h = eK
d8:
	if bz == 0 {
		goto ag
	}
	jL = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < jL {
		goto ag
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = jM
	if jM != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
ag:
	bA = 0
	jN = Fn646(m, h, p)
	a = m.M
	if bA <= jN {
		goto d9
	}
	bM = h
	bN = c
	bO = o
	bP = p
	bQ = d
	bR = 2851
	bS = g
	bT = e
	bU = l
	bV = j
	bW = i
	bX = f
	bY = q
	bZ = bA
	goto f
ea:
	bM = aZ
	bN = c
	bO = o
	bP = p
	bQ = d
	bR = jJ
	bS = g
	bT = e
	bU = l
	bV = j
	bW = i
	bX = f
	bY = q
	bZ = cD
	goto f
d9:
	if jN != 0 {
		goto eb
	}
	cD = 0
	H = Fn590(m, h, p, cD)
	a = m.M
	if H != 0 {
		goto ec
	}
	cE = 0
	ax = h
	ay = c
	az = o
	af = cE
	aA = p
	aB = d
	aC = cE
	aD = 2854
	aE = g
	aF = e
	aG = l
	aH = j
	aI = i
	aJ = f
	aK = q
	ag = cD
	ah = cE
	ai = cE
	goto c
r:
	lt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < lt {
		goto bs
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = lu
	if lu != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bs:
	lv = m.Env.PyNumber_FloorDivide(m, j, aZ)
	a = m.M
	if lv != 0 {
		eI = p
		eJ = lv
		eK = aZ
		bz = eI
		p = eJ
		h = eK
		goto d8
	}
	goto ea
bt:
	if 1073741823 < e7 {
		aZ = cH
		goto r
	}
	ls = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ls
	if ls != 0 {
		aZ = cH
		goto r
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	aZ = cH
	goto r
s:
	if bL != 0 {
		goto ed
	}
	e6 = 0
	ax = h
	ay = c
	az = o
	af = H
	aA = p
	aB = d
	aC = e6
	aD = 2854
	aE = g
	aF = e
	aG = l
	aH = j
	aI = i
	aJ = f
	aK = q
	ag = cD
	ah = e6
	ai = e6
	goto c
ee:
	sk = m.Env.PyLong_FromLong(m, int32(uint32(eM)>>1))
	a = m.M
	bL = sk
	goto s
eb:
	rx = m.G31
	if q == rx {
		goto ef
	}
	ry = m.G30
	if q != ry {
		goto eg
	}
ef:
	rz = m.G31
	jW = base.B2i32(q == rz)
eh:
	if jW != 0 {
		goto ei
	}
	jX = *(*int32)(unsafe.Add(a, uint32(q)))
	if jX <= 1073741823 {
		goto ej
	}
	r = q
ah:
	rB = m.G31
	if r == rB {
		goto bu
	}
	rC = m.G30
	if r == rC {
		goto bu
	}
	rD = m.G5
	if r != rD {
		goto ek
	}
bu:
	rE = m.G31
	kb = base.B2i32(r == rE)
el:
	if kb == 0 {
		goto em
	}
	bB = 0
	rF = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[27])))
	kc = Fn595(m, f, rG)
	a = m.M
	if bB <= kc {
		goto en
	}
	bJ = 2859
	bK = bB
t:
	cY = h
	cZ = o
	c0 = p
	c1 = d
	c2 = 0
	c3 = bJ
	c4 = g
	c5 = e
	c6 = l
	c7 = j
	c8 = i
	c9 = f
	da = r
	db = bK
	goto R
ec:
	ro = *(*int32)(unsafe.Add(a, uint32(H)+4))
	rp = m.G36
	rq = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[29])))
	if ro != rp {
		goto ai
	}
	eL = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if eL&1 == 0 {
		goto eo
	}
	jP = *(*int32)(unsafe.Add(a, uint32(H)))
	if jP <= 1073741823 {
		goto ep
	}
	aZ = H
	goto r
ai:
	rw = m.Env.PyNumber_Rshift(m, H, jO)
	a = m.M
	bL = rw
	goto s
eo:
	jR = eL & 2
	jS = int32(uint32(eL) >> 3)
	if jS == 1 {
		goto eq
	}
	if jS != 2 {
		goto er
	}
	sV = int64(*(*uint32)(unsafe.Add(a, uint32(H)+16)))
	sW = int64(*(*uint32)(unsafe.Add(a, uint32(H)+12)))
	ob = sV<<30 | sW
	if jR != 0 {
		goto es
	}
	ga = ob
et:
	if ga < 0 {
		goto ai
	}
	rr = m.Env.PyLong_FromLongLong(m, int64(uint64(ga)>>1))
	a = m.M
	bL = rr
	goto s
ep:
	jQ = jP + 1
	*(*int32)(unsafe.Add(a, uint32(H))) = jQ
	e7 = jQ
	cH = H
	goto bt
eq:
	jT = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if jR != 0 {
		goto eu
	}
	eM = jT
ev:
	if 0 <= eM {
		goto ee
	}
	goto ai
er:
	rs = m.G36
	rt = *(*int32)(unsafe.Add(a, uint32(rs)+48))
	ru = *(*int32)(unsafe.Add(a, uint32(rt)+48))
	rv = m.T0[ru].(func(*base.Module, int32, int32) int32)(m, H, jO)
	a = m.M
	bL = rv
	goto s
es:
	ga = 0 - ob
	goto et
eu:
	eM = 0 - jT
	goto ev
bv:
	if 1073741823 < eQ {
		r = cG
		goto ah
	}
	j8 = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = j8
	if j8 != 0 {
		r = cG
		goto ah
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	r = cG
	goto ah
ew:
	j2 = Fn710(m, aR, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j2
	if j2 != 0 {
		goto ex
	}
	eO = 0
	ax = h
	ay = c
	az = o
	af = aR
	aA = p
	aB = d
	aC = eO
	aD = jZ
	aE = g
	aF = e
	aG = l
	aH = j
	aI = i
	aJ = f
	aK = q
	ag = eO
	ah = eO
	ai = eN
	goto c
bw:
	cY = h
	cZ = o
	c0 = p
	c1 = d
	c2 = 0
	c3 = j0
	c4 = g
	c5 = e
	c6 = l
	c7 = j
	c8 = i
	c9 = f
	da = q
	db = j1
	goto R
eg:
	jU = 0
	jV = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if jU <= jV {
		jW = jV
		goto eh
	}
	j0 = 2855
	j1 = jU
	goto bw
ei:
	jZ = 2855
	eN = 0
	aR = Fn572(m, h, h, eN)
	a = m.M
	if aR != 0 {
		goto ew
	}
	j0 = jZ
	j1 = eN
	goto bw
ej:
	jY = jX + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = jY
	eQ = jY
	cG = q
	goto bv
ex:
	j3 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < j3 {
		goto bx
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = j4
	if j4 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bx:
	eP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	j5 = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < j5 {
		cF = eP
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(eP))) = j5 + 1
	aS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	j6 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < j6 {
		cF = aS
		goto aj
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = j7
	if j7 != 0 {
		cF = aS
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	cF = aS
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	rA = *(*int32)(unsafe.Add(a, uint32(q)))
	eQ = rA
	cG = cF
	goto bv
ek:
	j9 = 0
	ka = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if j9 <= ka {
		kb = ka
		goto el
	}
	bJ = 2857
	bK = j9
	goto t
ak:
	dh = e5
	di = c
	dj = o
	dk = p
	dl = e1
	dm = e2
	dn = e3
	do = g
	dp = e
	dq = e4
	dr = j
	ds = i
	dt = f
	du = r
	goto w
by:
	dh = h
	di = c
	dj = o
	dk = p
	dl = d
	dm = lq
	dn = lr
	do = g
	dp = e
	dq = l
	dr = j
	ds = i
	dt = f
	du = r
	goto w
bz:
	kG = m.G1
	rT = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[2])))
	eY = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[20])))
	rU = *(*int32)(unsafe.Add(a, uint32(eY)+12))
	bG = m.Env.X_PyDict_GetItem_KnownHash(m, rT, eY, rU)
	a = m.M
	if bG == 0 {
		goto ey
	}
	kH = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < kH {
		ab = bG
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = kH + 1
	ab = bG
bA:
	rY = *(*int32)(unsafe.Add(a, uint32(J)+4))
	rZ = m.G17
	if rY != rZ {
		goto ez
	}
	kK = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < kK {
		aV = J
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = kK + 1
	aV = J
bB:
	r0 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	r1 = m.G43
	if r0 == r1 {
		goto eA
	}
	bH = ab
	kQ = -2147483645
	kR = b + 48 | 4
	aW = 0
eB:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aV
	r2 = m.G1
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r3
	r4 = Fn399(m, bH, kR, kQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r4
	if aW == 0 {
		goto al
	}
	kS = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < kS {
		goto al
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = kT
	if kT != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
al:
	kU = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < kU {
		goto bC
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = kV
	if kV != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bC:
	kW = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < kW {
		goto bD
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = kX
	if kX != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bD:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Q != 0 {
		goto eC
	}
	e1 = d
	e2 = 0
	e3 = 2870
	e4 = aa
	e5 = J
	goto ak
h:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	aa = bE
	J = bF
	goto bz
bE:
	m.Env.X_Py_Dealloc(m, kD)
	a = m.M
	bE = kE
	bF = kF
	goto h
em:
	rN = m.G1
	rO = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[24])))
	eV = Fn566(m, h, rO, 5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eV
	kv = 2867
	if eV != 0 {
		goto eD
	}
	bM = h
	bN = c
	bO = o
	bP = p
	bQ = d
	bR = kv
	bS = g
	bT = e
	bU = l
	bV = j
	bW = i
	bX = f
	bY = r
	bZ = bA
	goto f
en:
	if kc == 0 {
		goto eE
	}
	rH = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[25])))
	rJ = m.G5
	aT = m.Env.PyNumber_Power(m, rI, f, rJ)
	a = m.M
	if aT != 0 {
		goto eF
	}
	bJ = 2861
	bK = bB
	goto t
i:
	ks = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ks
	bC = Fn590(m, l, f, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bC
	if bC != 0 {
		goto eG
	}
	e1 = d
	e2 = ks
	e3 = 2864
	e4 = l
	e5 = an
	goto ak
bF:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	an = kr
	goto i
eE:
	eS = m.Env.PyNumber_Negative(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eS
	ki = 2863
	if eS == 0 {
		bJ = ki
		bK = bB
		goto t
	}
	rK = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[25])))
	rM = m.G5
	aU = m.Env.PyNumber_Power(m, rL, eS, rM)
	a = m.M
	if aU == 0 {
		bJ = ki
		bK = bB
		goto t
	}
	eT = *(*int32)(unsafe.Add(a, uint32(b)+76))
	kj = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < kj {
		goto bG
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = kk
	if kk != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
bG:
	kl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = kl
	km = Fn572(m, h, aU, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = km
	if km != 0 {
		goto eH
	}
	cJ = h
	a0 = aU
	cK = p
	cL = d
	cM = 2863
	cN = g
	cO = e
	cP = l
	cQ = j
	cR = i
	cS = f
	cT = r
	cU = kl
	cV = o
	goto l
eF:
	kd = m.Env.PyNumber_InPlaceFloorDivide(m, h, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = kd
	if kd == 0 {
		cJ = h
		a0 = aT
		cK = p
		cL = d
		cM = 2861
		cN = g
		cO = e
		cP = l
		cQ = j
		cR = i
		cS = f
		cT = r
		cU = 0
		cV = o
		goto l
	}
	ke = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ke {
		goto bH
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = kf
	if kf != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bH:
	eR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	kg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < kg {
		an = eR
		goto i
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = kh
	if kh == 0 {
		kr = eR
		goto bF
	}
	an = eR
	goto i
eH:
	kn = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < kn {
		goto bI
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ko
	if ko != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bI:
	eU = *(*int32)(unsafe.Add(a, uint32(b)+76))
	kp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < kp {
		an = eU
		goto i
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = kq
	if kq != 0 {
		an = eU
		goto i
	}
	kr = eU
	goto bF
eG:
	kt = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < kt {
		bE = bC
		bF = an
		goto h
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ku
	if ku == 0 {
		kD = l
		kE = bC
		kF = an
		goto bE
	}
	bE = bC
	bF = an
	goto h
eD:
	eW = 0
	rP = m.G1
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[27])))
	kw = Fn546(m, eV, rQ, eW)
	a = m.M
	if kw < eW {
		lq = eW
		lr = kv
		goto by
	}
	eX = *(*int32)(unsafe.Add(a, uint32(b)+76))
	kx = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < kx {
		goto bJ
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = ky
	if ky != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
bJ:
	kz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = kz
	if kw == 0 {
		aa = l
		J = h
		goto bz
	}
	rR = m.G1
	rS = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[29])))
	kA = 1
	bD = Fn547(m, h, rS, kA, kA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bD
	if bD == 0 {
		lq = kz
		lr = 2868
		goto by
	}
	kB = *(*int32)(unsafe.Add(a, uint32(h)))
	if !(kB <= 1073741823) {
		bE = l
		bF = bD
		goto h
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = kC
	if kC != 0 {
		bE = l
		bF = bD
		goto h
	}
	kD = h
	kE = l
	kF = bD
	goto bE
bK:
	bM = J
	bN = lm
	bO = o
	bP = p
	bQ = ln
	bR = lo
	bS = g
	bT = e
	bU = aa
	bV = j
	bW = i
	bX = f
	bY = r
	bZ = lp
	goto f
bL:
	lm = c
	ln = d
	lo = 2870
	lp = bA
	goto bK
ey:
	kI = m.Env.PyErr_Occurred(m)
	a = m.M
	if kI == 0 {
		goto eI
	}
	rV = m.G11
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	rX = m.Env.PyErr_GivenExceptionMatches(m, kI, rW)
	a = m.M
	if rX == 0 {
		goto bL
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eI:
	kJ = Fn410(m, eY)
	a = m.M
	if kJ == 0 {
		goto bL
	}
	ab = kJ
	goto bA
ez:
	kL = m.Env.PyObject_Str(m, J)
	a = m.M
	if kL != 0 {
		aV = kL
		goto bB
	}
	mo = J
	mp = c
	mq = o
	mr = ab
	ms = p
	mt = d
	mu = 0
	mv = 2870
	mw = aa
	mx = j
	my = i
	mz = f
	mA = r
	mB = bA
	goto aF
eA:
	eZ = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	kM = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < kM {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(e0))) = kM + 1
eJ:
	kN = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < kN {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(eZ))) = kN + 1
eK:
	kO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < kO {
		goto bM
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = kP
	if kP != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bM:
	bH = eZ
	kQ = 4
	kR = b + 48
	aW = e0
	goto eB
eC:
	Fn368(m, d)
	a = m.M
	kY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = kY
	kZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kZ {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = kZ + 1
eL:
	k0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	r5 = m.G1
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[38])))
	r7 = m.Env.PyObject_VectorcallMethod(m, r6, b+48, int32(-2147483647), k0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r7
	Fn368(m, c)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K == 0 {
		e1 = Q
		e2 = kY
		e3 = 2873
		e4 = aa
		e5 = J
		goto ak
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k1 {
		goto bN
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k2
	if k2 != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bN:
	k3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k3
	k4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < k4 {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = k4 + 1
eM:
	k5 = 2874
	r8 = m.G1
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[39])))
	bI = Fn382(m, r9)
	a = m.M
	if bI == 0 {
		mb = J
		mc = K
		md = o
		me = K
		mf = p
		mg = Q
		mh = k3
		mi = k5
		mj = aa
		mk = j
		ml = i
		mm = f
		mn = r
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K
	sa = m.G1
	sb = *(*int32)(unsafe.Add(a, uint32(sa)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bI
	k6 = 0
	sc = m.Env.PyObject_VectorcallMethod(m, sb, b+48, int32(-2147483646), k6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = sc
	Fn368(m, K)
	a = m.M
	k7 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < k7 {
		goto bO
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = k8
	if k8 != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
bO:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aX == 0 {
		lm = K
		ln = Q
		lo = k5
		lp = k6
		goto bK
	}
	k9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k9
	la = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < la {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = la + 1
eN:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q
	sd = m.G1
	se = *(*int32)(unsafe.Add(a, uint32(sd)+uint32(_consts[23])))
	sf = m.Env.PyObject_VectorcallMethod(m, se, b+48, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = sf
	Fn368(m, Q)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aY != 0 {
		goto eO
	}
	li = Q
	lj = 2875
	lk = k9
eP:
	dv = J
	dw = K
	dx = o
	dy = p
	dz = li
	dA = aX
	dB = lj
	dC = g
	dD = e
	dE = aa
	dF = j
	dG = i
	dH = f
	dI = r
	dJ = lk
	dK = 0
	goto x
eQ:
	ll = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741824 <= ll {
		a2 = K
		at = aY
		a3 = g
		a4 = e
		a5 = aa
		a6 = j
		a7 = i
		a8 = f
		a9 = r
		ba = o
		bb = J
		bc = p
		bd = aX
		be = aY
		goto d
	}
	lw = K
	lx = o
	ly = ll
	lz = p
	cI = aY
	lA = aX
	lB = g
	lC = e
	lD = aa
	lE = i
	lF = j
	lG = f
	lH = r
	lI = J
	goto aL
eO:
	lb = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < lb {
		goto bP
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = lc
	if lc != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bP:
	ld = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ld
	sg = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[41])))
	sh = *(*int32)(unsafe.Add(a, uint32(K)+4))
	lf = *(*int32)(unsafe.Add(a, uint32(sh)+76))
	if lf == ld {
		goto eR
	}
	si = m.T0[lf].(func(*base.Module, int32, int32, int32) int32)(m, K, le, aX)
	a = m.M
	lg = si
eS:
	lh = 0
	if lh <= lg {
		goto eQ
	}
	li = aY
	lj = 2876
	lk = lh
	goto eP
eR:
	sj = m.Env.PyObject_SetAttr(m, K, le, aX)
	a = m.M
	lg = sj
	goto eS
ed:
	sl = *(*int32)(unsafe.Add(a, uint32(H)))
	e7 = sl
	cH = bL
	goto bt
cc:
	sp = m.Env.PyObject_GetAttr(m, l0, mJ)
	a = m.M
	ar = sp
	goto cd
ce:
	st = m.Env.PyObject_GetAttr(m, l0, mL)
	a = m.M
	E = st
	goto cf
cg:
	su = *(*int32)(unsafe.Add(a, uint32(E)+4))
	sv = m.G36
	sw = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[42])))
	if su != sv {
		goto eT
	}
	fk = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if fk&1 == 0 {
		goto eU
	}
	mO = *(*int32)(unsafe.Add(a, uint32(E)))
	if mO <= 1073741823 {
		goto eV
	}
	av = E
	goto j
eT:
	sC = m.Env.PyNumber_FloorDivide(m, E, mN)
	a = m.M
	b2 = sC
	goto k
eU:
	mQ = fk & 2
	mR = int32(uint32(fk) >> 3)
	if mR == 1 {
		goto cl
	}
	if mR != 2 {
		goto eW
	}
	sX = int64(*(*uint32)(unsafe.Add(a, uint32(E)+16)))
	sY = int64(*(*uint32)(unsafe.Add(a, uint32(E)+12)))
	oc = sX<<30 | sY
	if mQ != 0 {
		goto eX
	}
	gb = oc
eY:
	od = base.I64_div_s(gb, int64(2))
	sx = m.Env.PyLong_FromLongLong(m, od-base.I64_extend_i32_u(base.B2i32(gb < od<<1)))
	a = m.M
	b2 = sx
	goto k
eV:
	mP = mO + 1
	*(*int32)(unsafe.Add(a, uint32(E))) = mP
	fm = mP
	dc = E
	goto aB
eW:
	sy = m.G36
	sz = *(*int32)(unsafe.Add(a, uint32(sy)+48))
	sA = *(*int32)(unsafe.Add(a, uint32(sz)+116))
	sB = m.T0[sA].(func(*base.Module, int32, int32) int32)(m, E, mN)
	a = m.M
	b2 = sB
	goto k
eX:
	gb = 0 - oc
	goto eY
cm:
	fl = 0 - mS
	goto cn
ck:
	sE = *(*int32)(unsafe.Add(a, uint32(E)))
	fm = sE
	dc = b2
	goto aB
ch:
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(fn)+12))
	mV = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < mV {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = mV + 1
eZ:
	mW = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < mW {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(fo))) = mW + 1
e0:
	fp = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fo
	fq = 4
	fr = b + 48
	mX = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < mX {
		as = b3
		dd = fr
		de = fq
		goto S
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = mY
	if mY != 0 {
		as = b3
		dd = fr
		de = fq
		goto S
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
	as = b3
	dd = fr
	de = fq
	goto S
cj:
	b4 = 0
	v = c
	w = aw
	x = 2797
	y = df
	z = b4
	A = b4
	B = b4
	C = b4
	D = b4
	goto a
}
func Fn2003(m *base.Module, l0 int32) int32 {
	a := m.M
	var S, jv, b, jw, dw, jx, jy, jz, dx, dy, bc, D, dz, dA, dB, dC int32
	var dD, dE, bU, jA, jB, jC, jD, bV, dF, bW, dG, jE, bX, jF, dH, jG int32
	var dI, dJ, dK, dL, dM, dN, dO, dP, l, az, dQ, dR, bY, jH, jI, ab int32
	var bd, T, jJ, jK, dS, dT, jL, dU, dV, bZ, aA, jM, jN, b0, be, b1 int32
	var b2, bf, bg, b3, b4, bh, b5, jO, jP, dW, dX, bi, jQ, bj, dY, dZ int32
	var jR, d0, d1, b6, bk, d2, d3, d4, b7, d5, d6, d7, d8, d9, ea, b8 int32
	var bl, jS, jT, jU, eb, ec, jV, ed, jW, ee, jX, ef, jY, eg, aB, eh int32
	var ei, ej, ek, jZ, j0, b9, j1, j2, j3, el, ca, em, en, eo, ep, eq int32
	var j4, cb, j5, j6, j7, cc, er, j8, es, j9, ka, kb, et, cd, kc, kd int32
	var ke, kf, ce, kg, kh, eu, ev, ki, kj, w, cf, ew, kk, ex, kl, ey int32
	var km, ez, kn, eA, ko, eB, kp, eC, s, kq, ac, kr, ks, bm, eD, eE int32
	var eF, kt, ku, kv, cg, eG, eH, U, kw, kx, bn, eI, eJ, eK, ky, kz int32
	var kA, ch, eL, eM, V, kB, kC, bo, eN, eO, eP, kD, kE, kF, ci, eQ int32
	var eR, aC, bp, kG, kH, kI, kJ, bq, cj, ck, eS, eT, br, eU, ad, kK int32
	var kL, kM, eV, eW, kN, ae, kO, kP, kQ, eX, eY, kR, af, kS, kT, kU int32
	var eZ, e0, cl, cm, e1, e2, bs, e3, kV, bt, kW, bu, cn, kX, e4, ag int32
	var e5, kY, kZ, k0, e6, e7, co, cp, e8, e9, bv, fa, k1, bw, k2, bx int32
	var cq, k3, fb, ah, fc, k4, k5, k6, fd, fe, cr, cs, ff, fg, by, fh int32
	var k7, W, k8, bz, ct, k9, fi, ai, fj, la, lb, lc, fk, fl, fm, cu int32
	var fn, fo, bA, bB, ld, le, lf, lg, bC, cv, cw, fp, fq, bD, fr, aj int32
	var lh, li, lj, fs, ft, lk, ak, ll, lm, ln, fu, fv, lo, al, lp, lq int32
	var lr, fw, fx, cx, cy, fy, fz, fA, cz, ls, aD, lt, lu, bE, cA, lv int32
	var fB, am, fC, lw, lx, ly, fD, fE, fF, cB, fG, fH, lz, lA, aE, lB int32
	var fI, lC, fJ, lD, lE, X, p, fK, cC, fL, fM, cD, lF, lG, lH, fN int32
	var fO, fP, cE, fQ, lI, fR, E, fS, fT, fU, cF, fV, lJ, lK, lL, cG int32
	var fW, fX, fY, cH, fZ, lM, lN, lO, cI, f0, f1, f2, f3, f4, cJ, lP int32
	var F, f5, f6, f7, cK, f8, lQ, lR, lS, cL, f9, ga, gb, cM, gc, lT int32
	var lU, lV, cN, gd, ge, gf, gg, gh, aF, lW, lX, aG, an, gi, lY, lZ int32
	var l1, gj, gk, bF, l2, l3, l4, l5, gl, l6, l7, l8, bG, l9, ma, mb int32
	var mc, gm, md, me, mf, mg, gn, mh, mi, mj, mk, ml, mm, mn, t, gp int32
	var mo, mp, mq, mr, gq, gr, gs, gt, gu, cO, cP, ms, mt, mu, Y, mv int32
	var gv, cQ, gw, mw, mx, my, cR, gx, gy, gz, gA, gB, cS, mz, mA, mB int32
	var mC, cT, mD, mE, ao, cU, mF, mG, mH, ap, mI, gC, gD, gE, gF, gG int32
	var gH, mJ, mK, mL, gI, gJ, cV, mM, mN, cW, bH, mO, mP, aq, cX, gK int32
	var gL, gM, h, gN, mQ, mR, mS, gO, gP, aH, mT, mU, G, bI, mV, gQ int32
	var mW, gR, mX, mY, ar, gS, gT, bJ, mZ, as, m0, gU, gV, cY, gW, m1 int32
	var m2, m3, gX, gY, at, gZ, cZ, g0, m4, m5, m6, g1, g2, u, x, g3 int32
	var g4, m7, m8, m9, c0, na, nb, nc, nd, g, g5, ne, nf, ng, g6, nh int32
	var ni, nj, g7, nk, nl, nm, g8, nn, no, np, g9, nq, nr, ns, aI, nt int32
	var nu, nv, nw, c1, nx, ha, hb, ny, hc, hd, he, hf, hg, hh, hi, hj int32
	var nz, nA, nB, nC, c2, hk, hl, hm, c3, hn, au, bK, ho, nD, nE, nF int32
	var hp, c4, nG, nH, nI, nJ, aJ, nK, nL, nM, nN, H, nO, c5, hq, c6 int32
	var hr, hs, ht, nP, nQ, hu, nR, hv, hw, hx, y, hy, nS, nT, nU, aK int32
	var nV, nW, nX, nY, c7, nZ, n0, aL, hz, hA, n1, n2, n3, n4, c8, hB int32
	var hC, hD, c9, hE, av, bL, hF, n5, n6, n7, hG, da, n8, n9, oa, ob int32
	var aM, oc, od, oe, of, I, og, db, hH, dc, hI, hJ, hK, oh, oi, hL int32
	var oj, hM, hN, hO, z, hP, ok, ol, om, aN, on, oo, op, oq, dd, or int32
	var os, aO, hQ, hR, ot, ou, ov, ow, de, hS, hT, hU, df, hV, aP, dg int32
	var hW, ox, oy, oz, aQ, hX, oA, oB, oC, oD, J, oE, dh, hY, di, hZ int32
	var h0, h1, oF, oG, h2, oH, h3, h4, h5, A, h6, oI, oJ, oK, aR, oL int32
	var oM, oN, oO, dj, oP, oQ, aS, h7, h8, oR, oS, oT, oU, dk, h9, ia int32
	var ib, dl, ic, f, dm, id, oV, oW, oX, aT, ie, oY, oZ, o0, o1, K int32
	var o2, dn, ig, do, ih, ii, ij, o3, o4, ik, o5, il, im, bM, o6, o7 int32
	var aw, L, v, in, io, o8, o9, pa, ip, iq, pb, pc, pd, ir, is, pe int32
	var pf, pg, dp, aU, ph, pi, pj, pk, Z, pl, aV, it, pm, ax, pn, iu int32
	var iv, iw, ix, iy, iz, po, pp, pq, iA, iB, aW, q, iC, pr, ps, pt int32
	var iD, pu, pv, pw, aX, iE, px, py, pz, pA, B, pB, pC, dq, iF, aY int32
	var dr, iG, pD, pE, pF, iH, iI, N, bN, iJ, iK, pG, pH, pI, aZ, iL int32
	var pJ, pK, pL, pM, O, pN, a0, iM, pO, pP, iN, pQ, iO, iP, a1, r int32
	var iQ, pR, pS, pT, iR, pU, pV, pW, a2, iS, pX, pY, pZ, p0, P, p1 int32
	var a3, ds, iT, p2, p3, p4, iU, iV, C, a4, iW, iX, p5, p6, p7, iY int32
	var iZ, p8, p9, qa, a5, i0, qb, qc, qd, qe, Q, qf, a6, i1, qg, qh int32
	var i2, qi, i3, i4, ay, i5, qj, qk, ql, i6, i7, n, o, i8, i9, i int32
	var j, bO, bP, k, ja, jb, qm, qn, qo, dt, jc, jd, je, jf, jg, aa int32
	var jh, c, d, e, bQ, ji, jj, a7, a8, a9, bR, jk, jl, ba, R, bb int32
	var bS, jm, jn, jo, jp, qp, jq, qq, qr, du, jr, bT, qs, js, jt, qt int32
	var qu, qv, qw, qx, qy, ju, dv int32
	var qz, qA int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = jE, nx, nO, nZ, og, or, oE, oP, o2, pl, pB, pN, p1, qf
	S = 0
	jv = m.G0
	b = jv - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = S
	jw = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[43])))
	if dw == S {
		goto aS
	}
	if dw == l0 {
		dv = S
		goto z
	}
	jx = m.G1
	jy = m.G6
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	m.Env.PyErr_SetString(m, jz, jx+121090)
	a = m.M
	dv = -1
z:
	m.G0 = b + 272
	return dv
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	dx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dx {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dx + 1
aT:
	dy = m.G1
	*(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[43]))) = l0
	bc = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[44]))) = bc
	D = 1
	if bc == 0 {
		aa = D
		goto f
	}
	dz = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dz {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = dz + 1
aU:
	dA = m.G1
	dB = m.Env.PyImport_AddModuleRef(m, dA+24715)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[45]))) = dB
	if dB == 0 {
		aa = D
		goto f
	}
	dC = m.G1
	dD = m.Env.PyImport_AddModuleRef(m, dC+78811)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[46]))) = dD
	if dD == 0 {
		aa = D
		goto f
	}
	dE = 0
	bU = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[43])))
	jB = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[45])))
	jC = m.Env.PyObject_SetAttrString(m, jA, bU+104650, jB)
	a = m.M
	if dE <= jC {
		goto aV
	}
	c = dE
	d = D
	e = 0
a:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bQ == 0 {
		goto k
	}
	ji = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ji {
		goto k
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = jj
	if jj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
k:
	a7 = d
	a8 = c
	a9 = e
aW:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bR == 0 {
		ba = a7
		R = a8
		bb = a9
		goto h
	}
	jk = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < jk {
		ba = a7
		R = a8
		bb = a9
		goto h
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = jl
	if jl != 0 {
		ba = a7
		R = a8
		bb = a9
		goto h
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	ba = a7
	R = a8
	bb = a9
h:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bS == 0 {
		goto l
	}
	jm = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < jm {
		goto l
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = jn
	if jn != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
l:
	if R == 0 {
		goto m
	}
	jo = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < jo {
		goto m
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = jp
	if jp != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
m:
	qp = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[43])))
	if jq == 0 {
		goto aX
	}
	qq = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[44])))
	if bb^1|base.B2i32(qr == 0) != 0 {
		bT = jq
		goto aY
	}
	du = m.G1
	Fn2018(m, du+43109, ba, du+2191)
	a = m.M
	jr = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[43])))
	if jr == 0 {
		goto e
	}
	bT = jr
aY:
	qs = m.G1
	*(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[43]))) = 0
	js = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < js {
		goto e
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = jt
	if jt != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
e:
	qx = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[43])))
	if qy != 0 {
		goto aZ
	}
	ju = -1
a0:
	dv = ju
	goto z
f:
	jh = 0
	c = jh
	d = aa
	e = jh
	goto a
aV:
	jD = m.G7
	bV = *(*int32)(unsafe.Add(a, uint32(jD)))
	if bV&-65536 == 51314688 {
		goto a1
	}
	dF = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(bV) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(bV)>>(uint(dF)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	bW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bW + 43114
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bW + 61061
	dG = b + 64
	jE = m.Env.PyOS_snprintf(m, dG, int32(200), bW+91543, b+dF)
	a = m.M
	bX = 0
	jF = m.Env.PyErr_WarnEx(m, bX, dG, int32(1))
	a = m.M
	if jF < bX {
		jg = bX
		goto A
	}
a1:
	dH = 0
	jG = m.G1
	dI = m.Env.PyTuple_New(m, dH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[47]))) = dI
	if dI != 0 {
		goto a2
	}
	c = dH
	d = D
	e = 0
	goto a
A:
	c = jg
	d = 1
	e = 0
	goto a
a2:
	dJ = 0
	dK = m.G1
	dL = m.Env.PyBytes_FromStringAndSize(m, dK+123923, dJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[48]))) = dL
	if dL == 0 {
		c = dJ
		d = D
		e = 0
		goto a
	}
	dM = 0
	dN = m.G1
	dO = m.Env.PyUnicode_FromStringAndSize(m, dN+123923, dM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[49]))) = dO
	if dO == 0 {
		c = dM
		d = D
		e = 0
		goto a
	}
	dP = 0
	l = m.Env.PyBytes_FromStringAndSize(m, dP, int32(2131))
	a = m.M
	if l == 0 {
		c = dP
		d = D
		e = 0
		goto a
	}
	az = l + 16
	dQ = 0
	dR = dQ
	bY = dQ
a3:
	jH = m.G1
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(jH+283344+bY))))
	ab = dR
	bd = jI | 65280
	T = bY + 1
a4:
	if bd&1 == 0 {
		goto a5
	}
	jJ = m.G1
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(jJ+283344+T))))
	*(*uint8)(unsafe.Add(a, uint32(az+ab))) = uint8(jK)
	dS = 1
	bf = ab + dS
	bg = T + dS
a6:
	if 2131 <= uint32(bf) {
		goto a7
	}
	if bd&512 == 0 {
		dR = bf
		bY = bg
		goto a3
	}
	ab = bf
	bd = int32(uint32(bd) >> 1)
	T = bg
	goto a4
a7:
	if bg != 1611 {
		goto a8
	}
	b3 = 0
	b4 = b3
	bh = b3
	b5 = b3
a9:
	jO = m.G1
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(jO+282752+bh))))
	dW = jP & 127
	dX = 0
	bi = m.Env.PyUnicode_DecodeUTF8(m, az+b4, dW, dX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bi
	if bi == dX {
		bj = bi
		goto B
	}
	if uint32(b5) < 29 {
		bj = bi
		goto B
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bj = jQ
B:
	if bj != 0 {
		goto ba
	}
	dY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dY {
		goto C
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dZ
	if dZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	jg = 0
	goto A
a5:
	dT = T + 2
	jL = m.G1
	dU = jL + 283344 + T
	dV = int32(*(*int8)(unsafe.Add(a, uint32(dU))))
	bZ = dV & 255
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(dU+1))))
	if dV <= -1 {
		goto bb
	}
	b0 = dT
	be = aA
	b1 = bZ
D:
	b2 = be + 3
	if b2 == 0 {
		goto bc
	}
	base.MemoryCopy(m, az+ab, az+(ab-(b1+be))+-3, b2)
bc:
	bf = b2 + ab
	bg = b0
	goto a6
bb:
	if !(base.I32_extend8_s(aA) < 0) {
		b0 = dT
		be = aA & 31
		b1 = aA<<2&384 + bZ
		goto D
	}
	jM = m.G1
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(jM+283344+T+2))))
	b0 = T + 3
	be = jN
	b1 = aA<<7&16256 + bZ
	goto D
E:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	aa = jf
	goto f
a8:
	qm = m.G1
	qn = m.G6
	qo = *(*int32)(unsafe.Add(a, uint32(qn)))
	m.Env.PyErr_SetString(m, qo, qm+89834)
	a = m.M
	dt = 1
	jc = *(*int32)(unsafe.Add(a, uint32(l)))
	if jc <= 1073741823 {
		goto bd
	}
	c = 0
	d = dt
	e = 0
	goto a
be:
	b6 = d0
	bk = -52
bf:
	d2 = m.G1
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(d2+283280+bk+52))))
	d4 = m.Env.PyBytes_FromStringAndSize(m, az+b6, d3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d2+916132+bk+748))) = d4
	if d4 != 0 {
		goto bg
	}
	b7 = 1
	d5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if d5 <= 1073741823 {
		goto bh
	}
	c = 0
	d = b7
	e = 0
	goto a
ba:
	jR = m.G1
	*(*int32)(unsafe.Add(a, uint32(jR+916132+bh+180))) = bj
	d0 = b4 + dW
	d1 = b5 + 1
	if d1 != 129 {
		b4 = d0
		bh = bh + 4
		b5 = d1
		goto a9
	}
	goto be
bi:
	d9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d9 {
		goto F
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ea
	if ea != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
F:
	b8 = 180
bj:
	bl = 1
	jS = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(jS+916132+b8)))
	jU = m.Env.PyObject_Hash(m, jT)
	a = m.M
	if jU == -1 {
		aa = bl
		goto f
	}
	eb = b8 + 4
	if eb != 748 {
		b8 = eb
		goto bj
	}
	ec = 0
	jV = m.G1
	ed = m.Env.PyLong_FromLong(m, ec)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[50]))) = ed
	if ed != 0 {
		goto bk
	}
	c = ec
	d = bl
	e = 0
	goto a
bg:
	d8 = bk + 4
	if d8 != 0 {
		b6 = b6 + d3
		bk = d8
		goto bf
	}
	goto bi
bh:
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d6
	d7 = 0
	if d6 == d7 {
		jf = b7
		goto E
	}
	c = d7
	d = b7
	e = 0
	goto a
bk:
	jW = m.G1
	ee = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[51]))) = ee
	if ee == 0 {
		aa = bl
		goto f
	}
	jX = m.G1
	ef = m.Env.PyLong_FromLong(m, int32(11))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[52]))) = ef
	if ef == 0 {
		aa = bl
		goto f
	}
	jY = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = jY
	eg = 1
	aB = m.Env.PyTuple_Pack(m, eg, b)
	a = m.M
	if aB == 0 {
		goto bl
	}
	eh = m.G1
	ei = Fn2004(m, 0, eh+672064, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[53]))) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ej {
		b9 = ei
		goto bm
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ek
	if ek != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bn:
	jZ = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[53])))
	b9 = j0
bm:
	if b9 != 0 {
		el = b9
		goto bo
	}
bl:
	j1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j1 != 0 {
		jb = eg
		goto G
	}
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[53])))
	el = j3
bo:
	ca = 0
	em = m.G1
	en = Fn2004(m, el, em+672152, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[54]))) = en
	if en == ca {
		goto bp
	}
	eo = m.G1
	ep = 0
	eq = Fn2004(m, ep, eo+672172, ep)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[55]))) = eq
	if eq != 0 {
		goto bq
	}
bp:
	j4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j4 != 0 {
		k = ca
		goto b
	}
bq:
	cb = 0
	j5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j5 != 0 {
		k = cb
		goto b
	}
	j6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j6 != 0 {
		k = cb
		goto b
	}
	j7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j7 != 0 {
		k = cb
		goto b
	}
	cc = m.G1
	er = 0
	j8 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[53])))
	es = Fn2004(m, j8, cc+672736, er)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[56]))) = es
	if es != 0 {
		goto br
	}
	j9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j9 != 0 {
		k = er
		goto b
	}
br:
	ka = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[57])))
	if kb == 0 {
		goto bs
	}
	et = 0
	cd = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[43])))
	kd = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[58])))
	ke = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[59])))
	kf = m.Env.PyObject_SetAttr(m, kc, kd, ke)
	a = m.M
	if kf < et {
		k = et
		goto b
	}
bs:
	ce = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ce == 0 {
		goto H
	}
	kg = m.G1
	kh = m.Env.PyDict_GetItemString(m, ce, kg+43114)
	a = m.M
	if kh != 0 {
		goto bt
	}
	eu = 0
	ev = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[43])))
	kj = m.Env.PyDict_SetItemString(m, ce, ev+43114, ki)
	a = m.M
	if kj < eu {
		k = eu
		goto b
	}
bt:
	w = m.G1
	cf = m.G9
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[60]))) = cf
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[61]))) = cf
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[62]))) = cf
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[63]))) = w + 916820
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[64]))) = w + 916728
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[65]))) = w + 916692
	ew = 0
	kk = Fn2005(m)
	a = m.M
	if kk < ew {
		k = ew
		goto b
	}
	ex = 0
	kl = Fn2006(m)
	a = m.M
	if kl < ex {
		k = ex
		goto b
	}
	ey = 0
	km = Fn2007(m)
	a = m.M
	if km < ey {
		k = ey
		goto b
	}
	ez = 0
	kn = Fn2008(m)
	a = m.M
	if kn < ez {
		k = ez
		goto b
	}
	eA = 0
	ko = Fn2009(m)
	a = m.M
	if ko < eA {
		k = eA
		goto b
	}
	eB = 0
	kp = Fn2010(m)
	a = m.M
	if kp < eB {
		k = eB
		goto b
	}
	eC = 0
	s = 1
	kq = Fn2011(m)
	a = m.M
	if eC <= kq {
		goto bu
	}
	c = eC
	d = 1
	e = s
	goto a
G:
	c = 0
	d = jb
	e = 1
	goto a
b:
	ja = 1
	c = k
	d = ja
	e = ja
	goto a
H:
	jb = 1
	goto G
bu:
	ac = 0
	kr = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[66])))
	bm = Fn2012(m, ks, ac, ac, ac, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bm
	eD = 3
	if bm == ac {
		c = ac
		d = eD
		e = s
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bm
	eE = 0
	eF = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[44])))
	ku = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[66])))
	kv = m.Env.PyDict_SetItem(m, kt, ku, bm)
	a = m.M
	if kv < eE {
		c = eE
		d = eD
		e = s
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eG = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < eG {
		goto I
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = eH
	if eH != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
I:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	kw = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[67])))
	bn = Fn2012(m, kx, U, U, U, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bn
	eI = 4
	if bn == U {
		c = U
		d = eI
		e = s
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bn
	eJ = 0
	eK = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[44])))
	kz = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[67])))
	kA = m.Env.PyDict_SetItem(m, ky, kz, bn)
	a = m.M
	if kA < eJ {
		c = eJ
		d = eI
		e = s
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eL = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < eL {
		goto J
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = eM
	if eM != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
J:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	kB = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[68])))
	bo = Fn2012(m, kC, V, V, V, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bo
	eN = 5
	if bo == V {
		c = V
		d = eN
		e = s
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bo
	eO = 0
	eP = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[44])))
	kE = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[68])))
	kF = m.Env.PyDict_SetItem(m, kD, kE, bo)
	a = m.M
	if kF < eO {
		c = eO
		d = eN
		e = s
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eQ = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < eQ {
		goto K
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = eR
	if eR != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
K:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aC
	bp = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kG
	kH = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kH
	kI = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = kI
	kJ = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[72])))
	bq = Fn2012(m, kJ, b+64, 3, aC, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bq
	cj = 6
	if bq == aC {
		c = aC
		d = cj
		e = s
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bq
	ck = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[71])))
	eT = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[70])))
	br = 0
	eU = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[69])))
	ad = Fn2013(m, bq, eU)
	a = m.M
	if ad == br {
		bP = br
		goto i
	}
	kK = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[44])))
	kM = m.Env.PyDict_SetItem(m, kL, eU, ad)
	a = m.M
	if 0 <= kM {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	c = br
	d = cj
	e = s
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bP
	c = br
	d = cj
	e = s
	goto a
bv:
	eV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eV {
		goto L
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eW
	if eW != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
L:
	kN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ae = Fn2013(m, kN, eT)
	a = m.M
	if ae == 0 {
		goto M
	}
	kO = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[44])))
	kQ = m.Env.PyDict_SetItem(m, kP, eT, ae)
	a = m.M
	if kQ < 0 {
		bP = ae
		goto i
	}
	eX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eX {
		goto N
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eY
	if eY != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
N:
	kR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	af = Fn2013(m, kR, eS)
	a = m.M
	if af == 0 {
		goto M
	}
	kS = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[44])))
	kU = m.Env.PyDict_SetItem(m, kT, eS, af)
	a = m.M
	if kU < 0 {
		bP = af
		goto i
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eZ {
		goto O
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = e0
	if e0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
O:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	e1 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741824 <= e1 {
		goto P
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = e2
	if e2 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
P:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bs
	e3 = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kV
	bt = 1
	kW = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[74])))
	bu = Fn2012(m, kW, b+64, bt, bs, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bu
	cn = 7
	if bu == bs {
		c = cl
		d = cn
		e = bt
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bu
	kX = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[73])))
	ag = Fn2013(m, bu, e4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag
	if ag == 0 {
		c = cl
		d = cn
		e = bt
		goto a
	}
	e5 = 0
	kY = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[44])))
	k0 = m.Env.PyDict_SetItem(m, kZ, e4, ag)
	a = m.M
	if k0 < e5 {
		c = e5
		d = cn
		e = bt
		goto a
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < e6 {
		goto Q
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = e7
	if e7 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
Q:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	e8 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < e8 {
		goto R
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = e9
	if e9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
R:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bv
	fa = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k1
	bw = 1
	k2 = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[76])))
	bx = Fn2012(m, k2, b+64, bw, bv, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bx
	cq = 8
	if bx == bv {
		c = co
		d = cq
		e = bw
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bx
	k3 = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[75])))
	ah = Fn2013(m, bx, fb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	if ah == 0 {
		c = co
		d = cq
		e = bw
		goto a
	}
	fc = 0
	k4 = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[44])))
	k6 = m.Env.PyDict_SetItem(m, k5, fb, ah)
	a = m.M
	if k6 < fc {
		c = fc
		d = cq
		e = bw
		goto a
	}
	fd = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fd {
		goto S
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fe
	if fe != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
S:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ff = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < ff {
		goto T
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = fg
	if fg != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
T:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = by
	fh = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k7
	W = 1
	k8 = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[78])))
	bz = Fn2012(m, k8, b+64, W, by, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bz
	ct = 9
	if bz == by {
		c = cr
		d = ct
		e = W
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bz
	k9 = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[77])))
	ai = Fn2013(m, bz, fi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai
	if ai == 0 {
		c = cr
		d = ct
		e = W
		goto a
	}
	fj = 0
	la = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[44])))
	lc = m.Env.PyDict_SetItem(m, lb, fi, ai)
	a = m.M
	if lc < fj {
		c = fj
		d = ct
		e = W
		goto a
	}
	fk = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fk {
		goto U
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fl
	if fl != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
U:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fm
	cu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fn = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < fn {
		goto V
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = fo
	if fo != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
V:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bA
	bB = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ld
	le = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = le
	lf = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lf
	lg = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[82])))
	bC = Fn2012(m, lg, b+64, 3, bA, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bC
	cv = 10
	if bC == bA {
		c = fm
		d = cv
		e = W
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bC
	cw = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[81])))
	fq = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[80])))
	bD = 0
	fr = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[79])))
	aj = Fn2013(m, bC, fr)
	a = m.M
	if aj == bD {
		bO = bD
		goto j
	}
	lh = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[44])))
	lj = m.Env.PyDict_SetItem(m, li, fr, aj)
	a = m.M
	if 0 <= lj {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	c = bD
	d = cv
	e = W
	goto a
M:
	bP = 0
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bO
	c = bD
	d = cv
	e = W
	goto a
bw:
	fs = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fs {
		goto W
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ft
	if ft != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
W:
	lk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ak = Fn2013(m, lk, fq)
	a = m.M
	if ak == 0 {
		goto X
	}
	ll = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[44])))
	ln = m.Env.PyDict_SetItem(m, lm, fq, ak)
	a = m.M
	if ln < 0 {
		bO = ak
		goto j
	}
	fu = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fu {
		goto Y
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fv
	if fv != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
Y:
	lo = *(*int32)(unsafe.Add(a, uint32(b)+56))
	al = Fn2013(m, lo, fp)
	a = m.M
	if al == 0 {
		goto X
	}
	lp = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[44])))
	lr = m.Env.PyDict_SetItem(m, lq, fp, al)
	a = m.M
	if lr < 0 {
		bO = al
		goto j
	}
	fw = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fw {
		goto Z
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fx
	if fx != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
Z:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fy = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741824 <= fy {
		goto aa
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = fz
	if fz != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
aa:
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fA
	cz = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ls
	aD = 1
	lt = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[84])))
	lu = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[85])))
	bE = Fn2012(m, lt, b+64, aD, lu, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bE
	cA = 12
	if bE == fA {
		c = cx
		d = cA
		e = aD
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bE
	lv = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[83])))
	am = Fn2013(m, bE, fB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = am
	if am == 0 {
		c = cx
		d = cA
		e = aD
		goto a
	}
	fC = 0
	lw = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[44])))
	ly = m.Env.PyDict_SetItem(m, lx, fB, am)
	a = m.M
	if ly < fC {
		c = fC
		d = cA
		e = aD
		goto a
	}
	fD = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fD {
		goto ab
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fE
	if fE != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ab:
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fF
	cB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fG = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < fG {
		goto ac
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = fH
	if fH != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[67])))
	aE = Fn2014(m, lA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aE
	if aE != 0 {
		goto bx
	}
	i = 14
	j = fF
c:
	a7 = i
	a8 = j
	a9 = 1
	goto aW
X:
	bO = 0
	goto j
bx:
	lB = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[86])))
	lC = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(lC)+72))
	if fJ == 0 {
		goto by
	}
	lD = m.T0[fJ].(func(*base.Module, int32, int32) int32)(m, aE, fI)
	a = m.M
	X = lD
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
	p = 1
	fK = 14
	if X == 0 {
		n = fK
		o = p
		goto d
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fL = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < fL {
		goto ad
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = fM
	if fM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
ad:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cD
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[87])))
	lH = m.Env.PyObject_RichCompare(m, X, lG, int32(5))
	a = m.M
	fN = Fn2015(m, lH)
	a = m.M
	if fN < cD {
		c = cD
		d = fK
		e = p
		goto a
	}
	fO = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fO {
		goto ae
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fP
	if fP != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ae:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cE
	if fN == cE {
		goto bA
	}
	fQ = m.G1
	qz = *(*int64)(unsafe.Add(a, uint32(fQ)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = qz
	lI = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[82])))
	fR = 0
	E = Fn2012(m, lI, b+64, 2, fR, fR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	if E != 0 {
		goto bB
	}
	c = cE
	d = 15
	e = p
	goto a
by:
	lE = m.Env.PyObject_GetAttr(m, aE, fI)
	a = m.M
	X = lE
	goto bz
af:
	c = i9
	d = 15
	e = 1
	goto a
ag:
	c = i8
	d = 17
	e = 1
	goto a
d:
	c = 0
	d = n
	e = o
	goto a
g:
	aF = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn2016(m, aF, b+60, b+48, b+44)
	a = m.M
	lW = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[89])))
	aG = 0
	an = Fn2012(m, lX, aG, aG, aG, aG)
	a = m.M
	if an == aG {
		goto ah
	}
	gi = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[44])))
	lZ = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[89])))
	l1 = m.Env.PyDict_SetItem(m, lY, lZ, an)
	a = m.M
	if l1 < 0 {
		goto ah
	}
	gj = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gj {
		goto ai
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gk
	if gk != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ai:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bF
	l2 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn2002(m, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bF
	l3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn2002(m, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bF
	l4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn2002(m, l4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bF
bC:
	mm = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[79])))
	t = Fn2014(m, mn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	gp = 25
	if t == 0 {
		n = gp
		o = p
		goto d
	}
	mo = m.G31
	if t == mo {
		goto aj
	}
	mp = m.G30
	if t == mp {
		goto aj
	}
	mq = m.G5
	if t != mq {
		goto bD
	}
aj:
	mr = m.G31
	gs = base.B2i32(t == mr)
bE:
	gt = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gt {
		goto ak
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gu
	if gu != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ak:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cO
	if gs == cO {
		goto al
	}
	cP = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ms
	mt = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[91])))
	mu = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[92])))
	Y = Fn2012(m, mt, b+64, 1, mu, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y
	if Y != 0 {
		goto bF
	}
	c = cO
	d = 26
	e = 1
	goto a
am:
	m.Env.X_Py_Dealloc(m, gh)
	a = m.M
	goto g
bA:
	f4 = m.G1
	qA = *(*int64)(unsafe.Add(a, uint32(f4)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = qA
	cJ = 0
	lP = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[93])))
	F = Fn2012(m, lP, b+64, 2, cJ, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	if F != 0 {
		goto bG
	}
	c = cJ
	d = 17
	e = p
	goto a
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	fS = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[94])))
	fU = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[88])))
	cF = Fn2013(m, E, fU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cF
	if cF == 0 {
		i = 15
		j = 0
		goto c
	}
	fV = 0
	lJ = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[44])))
	lL = m.Env.PyDict_SetItem(m, lK, fU, cF)
	a = m.M
	if lL < fV {
		i9 = fV
		goto af
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fW = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < fW {
		goto an
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = fX
	if fX != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
an:
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fY
	cH = Fn2013(m, E, fT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cH
	if cH == 0 {
		i = 15
		j = fY
		goto c
	}
	fZ = 0
	lM = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[44])))
	lO = m.Env.PyDict_SetItem(m, lN, fT, cH)
	a = m.M
	if lO < fZ {
		i9 = fZ
		goto af
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f0 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < f0 {
		goto ao
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = f1
	if f1 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	f2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < f2 {
		goto g
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = f3
	if f3 == 0 {
		gh = E
		goto am
	}
	goto g
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[94])))
	f7 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[88])))
	cK = Fn2013(m, F, f7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cK
	if cK == 0 {
		i = 17
		j = 0
		goto c
	}
	f8 = 0
	lQ = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[44])))
	lS = m.Env.PyDict_SetItem(m, lR, f7, cK)
	a = m.M
	if lS < f8 {
		i8 = f8
		goto ag
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f9 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < f9 {
		goto ap
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = ga
	if ga != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
ap:
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gb
	cM = Fn2013(m, F, f6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cM
	if cM == 0 {
		i = 17
		j = gb
		goto c
	}
	gc = 0
	lT = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[44])))
	lV = m.Env.PyDict_SetItem(m, lU, f6, cM)
	a = m.M
	if lV < gc {
		i8 = gc
		goto ag
	}
	cN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gd = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < gd {
		goto aq
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = ge
	if ge != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	gf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gf {
		goto g
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gg
	if gg != 0 {
		goto g
	}
	gh = F
	goto am
ah:
	l5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn2002(m, l5)
	a = m.M
	gl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gl
	Fn2002(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gl
	l6 = m.G66
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	l8 = Fn2017(m, aF, l7)
	a = m.M
	if l8 != 0 {
		goto bH
	}
	gm = 21
bI:
	md = *(*int32)(unsafe.Add(a, uint32(b)+60))
	me = *(*int32)(unsafe.Add(a, uint32(b)+48))
	mf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn2020(m, aF, md, me, mf)
	a = m.M
	n = gm
	o = p
	goto d
bJ:
	mg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn2002(m, mg)
	a = m.M
	gn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gn
	mh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn2002(m, mh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gn
	mi = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn2002(m, mi)
	a = m.M
	mj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	mk = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ml = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn2020(m, aF, mj, mk, ml)
	a = m.M
	goto bC
bH:
	bG = m.G1
	Fn2018(m, bG+43114, 21, bG+2191)
	a = m.M
	Fn2019(m, aF, b+52, b+56, b+40)
	a = m.M
	l9 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[44])))
	ma = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[89])))
	mb = m.G5
	mc = m.Env.PyDict_SetItem(m, l9, ma, mb)
	a = m.M
	if 0 <= mc {
		goto bJ
	}
	gm = 23
	goto bI
bD:
	gq = 0
	gr = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if gr < gq {
		c = gq
		d = gp
		e = p
		goto a
	}
	gs = gr
	goto bE
al:
	gB = 0
	cS = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[44])))
	mA = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[95])))
	mB = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[96])))
	mC = m.Env.PyDict_SetItem(m, mz, mA, mB)
	a = m.M
	if gB <= mC {
		goto bK
	}
	c = gB
	d = 29
	e = p
	goto a
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Y
	mv = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[90])))
	cQ = Fn2013(m, Y, gv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cQ
	if cQ == 0 {
		i = 26
		j = 0
		goto c
	}
	gw = 0
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[44])))
	my = m.Env.PyDict_SetItem(m, mx, gv, cQ)
	a = m.M
	if !(gw <= my) {
		c = gw
		d = 26
		e = 1
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gx = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < gx {
		goto ar
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = gy
	if gy != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	gz = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gz {
		goto as
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gA
	if gA != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto al
bK:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cT
	mD = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[81])))
	ao = Fn2014(m, mE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao
	cU = 31
	if ao == cT {
		c = cT
		d = cU
		e = p
		goto a
	}
	mF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mF
	mG = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mH
	ap = Fn2021(m, ao, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ap
	mI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn2002(m, mI)
	a = m.M
	gC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gD {
		goto at
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gE
	if gE != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
at:
	gF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gF
	if ap == gF {
		c = gC
		d = cU
		e = p
		goto a
	}
	gG = 0
	gH = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[44])))
	mK = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[97])))
	mL = m.Env.PyDict_SetItem(m, mJ, mK, ap)
	a = m.M
	if mL < gG {
		c = gG
		d = cU
		e = p
		goto a
	}
	gI = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gI {
		goto au
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gJ
	if gJ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
au:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cV
	mM = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[88])))
	cW = Fn2014(m, mN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cW
	if cW == 0 {
		ba = 32
		R = cV
		bb = 1
		goto h
	}
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bH
	mO = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mP
	aq = Fn2021(m, cW, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aq
	Fn2002(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bH
	cX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gK = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < gK {
		goto av
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = gL
	if gL != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	if aq == 0 {
		i = 32
		j = bH
		goto c
	}
	gM = 0
	h = 1
	gN = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[44])))
	mR = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[98])))
	mS = m.Env.PyDict_SetItem(m, mQ, mR, aq)
	a = m.M
	if !(gM <= mS) {
		c = gM
		d = 32
		e = h
		goto a
	}
	gO = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gO {
		goto aw
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gP
	if gP != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aw:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aH
	mT = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[68])))
	G = Fn2014(m, mU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	bI = 34
	if G == aH {
		c = aH
		d = bI
		e = h
		goto a
	}
	mV = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[99])))
	mW = *(*int32)(unsafe.Add(a, uint32(G)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(mW)+72))
	if gR == 0 {
		goto bL
	}
	mX = m.T0[gR].(func(*base.Module, int32, int32) int32)(m, G, gQ)
	a = m.M
	ar = mX
bM:
	if ar == 0 {
		c = aH
		d = bI
		e = h
		goto a
	}
	gS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gS {
		goto ax
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gT
	if gT != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ax:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bJ
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mZ
	as = Fn2021(m, ar, b+68, -2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = as
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn2002(m, m0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bJ
	gU = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gU {
		goto ay
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gV
	if gV != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ay:
	if as == 0 {
		c = bJ
		d = bI
		e = h
		goto a
	}
	cY = 0
	gW = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[44])))
	m2 = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[100])))
	m3 = m.Env.PyDict_SetItem(m, m1, m2, as)
	a = m.M
	if m3 < cY {
		c = cY
		d = bI
		e = h
		goto a
	}
	gX = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gX {
		goto az
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gY
	if gY != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
az:
	at = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = at
	gZ = 35
	if at == 0 {
		c = cY
		d = gZ
		e = h
		goto a
	}
	cZ = 0
	g0 = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[44])))
	m5 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[101])))
	m6 = m.Env.PyDict_SetItem(m, m4, m5, at)
	a = m.M
	if m6 < cZ {
		c = cZ
		d = gZ
		e = h
		goto a
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < g1 {
		goto aA
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = g2
	if g2 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aA:
	u = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	x = 38
	if u == 0 {
		c = cZ
		d = x
		e = h
		goto a
	}
	g3 = 0
	g4 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[102])))
	m8 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[103])))
	m9 = m.Env.PyDict_SetItem(m, u, m7, m8)
	a = m.M
	if m9 < g3 {
		c = g3
		d = x
		e = h
		goto a
	}
	c0 = 0
	na = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[104])))
	nc = m.G5
	nd = m.Env.PyDict_SetItem(m, u, nb, nc)
	a = m.M
	if nd < c0 {
		c = c0
		d = x
		e = h
		goto a
	}
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == 0 {
		c = c0
		d = x
		e = h
		goto a
	}
	g5 = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[105])))
	nf = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[106])))
	ng = m.Env.PyDict_SetItem(m, g, ne, nf)
	a = m.M
	if 0 <= ng {
		goto bN
	}
	c = g
	d = x
	e = h
	goto a
bL:
	mY = m.Env.PyObject_GetAttr(m, G, gQ)
	a = m.M
	ar = mY
	goto bM
bN:
	g6 = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[102])))
	ni = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[107])))
	nj = m.Env.PyDict_SetItem(m, g, nh, ni)
	a = m.M
	if !(0 <= nj) {
		c = g
		d = x
		e = h
		goto a
	}
	g7 = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[104])))
	nl = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[108])))
	nm = m.Env.PyDict_SetItem(m, g, nk, nl)
	a = m.M
	if !(0 <= nm) {
		c = g
		d = x
		e = h
		goto a
	}
	g8 = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[109])))
	no = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[110])))
	np = m.Env.PyDict_SetItem(m, g, nn, no)
	a = m.M
	if !(0 <= np) {
		c = g
		d = x
		e = h
		goto a
	}
	g9 = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[111])))
	nr = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[97])))
	ns = m.Env.PyDict_SetItem(m, g, nq, nr)
	a = m.M
	if !(0 <= ns) {
		c = g
		d = x
		e = h
		goto a
	}
	aI = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[112])))
	nu = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[113])))
	nv = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[44])))
	nw = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[114])))
	c1 = Fn2022(m, aI+671856, 0, nt, nu, nv, nw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c1
	if c1 == 0 {
		i = 38
		j = g
		goto c
	}
	nx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c1)
	a = m.M
	ha = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(ha)+68)) = u
	hb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hb {
		hc = ha
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = hb + 1
	ny = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hc = ny
bO:
	*(*int32)(unsafe.Add(a, uint32(hc)+76)) = g
	hd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hd {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = hd + 1
bP:
	he = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < he {
		goto aB
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hf
	if hf != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aB:
	hg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hh {
		goto aC
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hi
	if hi != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aC:
	hj = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[44])))
	nA = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[112])))
	nB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	nC = m.Env.PyDict_SetItem(m, nz, nA, nB)
	a = m.M
	if !(0 <= nC) {
		c = hg
		d = 38
		e = 1
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hk = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < hk {
		goto aD
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = hl
	if hl != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
aD:
	hm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hm
	c3 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c3
	if c3 == 0 {
		i = 88
		j = hm
		goto c
	}
	hn = 0
	au = 1
	bK = 88
	ho = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[115])))
	nE = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[116])))
	nF = m.Env.PyDict_SetItem(m, c3, nD, nE)
	a = m.M
	if nF < hn {
		c = hn
		d = bK
		e = au
		goto a
	}
	hp = m.G1
	c4 = 0
	nG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	nH = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[111])))
	nI = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[117])))
	nJ = m.Env.PyDict_SetItem(m, nG, nH, nI)
	a = m.M
	if nJ < c4 {
		c = c4
		d = bK
		e = au
		goto a
	}
	aJ = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[118])))
	nL = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[113])))
	nM = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[44])))
	nN = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[119])))
	H = Fn2022(m, aJ+671872, 8, nK, nL, nM, nN)
	a = m.M
	if H == 0 {
		c = c4
		d = bK
		e = au
		goto a
	}
	nO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(H)+76)) = c5
	hq = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < hq {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = hq + 1
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hr = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < hr {
		goto n
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = hs
	if hs != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
n:
	ht = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[44])))
	nQ = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[118])))
	hu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hu
	nR = m.Env.PyDict_SetItem(m, nP, nQ, H)
	a = m.M
	if !(hu <= nR) {
		c = H
		d = bK
		e = au
		goto a
	}
	hv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hv {
		goto aE
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hw
	if hw != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aE:
	hx = 102
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		n = hx
		o = au
		goto d
	}
	hy = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[111])))
	nT = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[117])))
	nU = m.Env.PyDict_SetItem(m, y, nS, nT)
	a = m.M
	if !(0 <= nU) {
		c = y
		d = hx
		e = au
		goto a
	}
	aK = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[120])))
	nW = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[113])))
	nX = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[44])))
	nY = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[121])))
	c7 = Fn2022(m, aK+671888, 8, nV, nW, nX, nY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c7
	if c7 == 0 {
		i = 102
		j = y
		goto c
	}
	nZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c7)
	a = m.M
	n0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(n0)+76)) = y
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aL + 1
	if aL == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	hz = 0
	hA = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[44])))
	n2 = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[120])))
	n3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	n4 = m.Env.PyDict_SetItem(m, n1, n2, n3)
	a = m.M
	if !(hz <= n4) {
		c = hz
		d = 102
		e = 1
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hB = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < hB {
		goto aF
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = hC
	if hC != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
aF:
	hD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hD
	c9 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c9
	if c9 == 0 {
		i = 114
		j = hD
		goto c
	}
	hE = 0
	av = 1
	bL = 114
	hF = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[122])))
	n6 = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[116])))
	n7 = m.Env.PyDict_SetItem(m, c9, n5, n6)
	a = m.M
	if n7 < hE {
		c = hE
		d = bL
		e = av
		goto a
	}
	hG = m.G1
	da = 0
	n8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	n9 = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[111])))
	oa = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[117])))
	ob = m.Env.PyDict_SetItem(m, n8, n9, oa)
	a = m.M
	if ob < da {
		c = da
		d = bL
		e = av
		goto a
	}
	aM = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[123])))
	od = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[113])))
	oe = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[44])))
	of = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[124])))
	I = Fn2022(m, aM+671904, 8, oc, od, oe, of)
	a = m.M
	if I == 0 {
		c = da
		d = bL
		e = av
		goto a
	}
	og = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(I)+76)) = db
	hH = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < hH {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = hH + 1
	dc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hI = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < hI {
		goto p
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = hJ
	if hJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
p:
	hK = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[44])))
	oi = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[123])))
	hL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hL
	oj = m.Env.PyDict_SetItem(m, oh, oi, I)
	a = m.M
	if !(hL <= oj) {
		c = I
		d = bL
		e = av
		goto a
	}
	hM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hM {
		goto aG
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hN
	if hN != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aG:
	hO = 128
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		n = hO
		o = av
		goto d
	}
	hP = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[111])))
	ol = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[116])))
	om = m.Env.PyDict_SetItem(m, z, ok, ol)
	a = m.M
	if !(0 <= om) {
		c = z
		d = hO
		e = av
		goto a
	}
	aN = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[125])))
	oo = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[113])))
	op = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[44])))
	oq = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[126])))
	dd = Fn2022(m, aN+671920, 0, on, oo, op, oq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dd
	if dd == 0 {
		i = 128
		j = z
		goto c
	}
	or = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dd)
	a = m.M
	os = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(os)+76)) = z
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aO {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aO + 1
	if aO == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aO
	if aO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	hQ = 0
	hR = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[44])))
	ou = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[125])))
	ov = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ow = m.Env.PyDict_SetItem(m, ot, ou, ov)
	a = m.M
	if !(hQ <= ow) {
		c = hQ
		d = 128
		e = 1
		goto a
	}
	de = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hS = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < hS {
		goto aH
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = hT
	if hT != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
aH:
	hU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hU
	df = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = df
	if df == 0 {
		i = 140
		j = hU
		goto c
	}
	hV = 0
	aP = 1
	dg = 140
	hW = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[111])))
	oy = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[127])))
	oz = m.Env.PyDict_SetItem(m, df, ox, oy)
	a = m.M
	if oz < hV {
		c = hV
		d = dg
		e = aP
		goto a
	}
	aQ = m.G1
	hX = 0
	oA = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[128])))
	oB = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[113])))
	oC = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[44])))
	oD = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[129])))
	J = Fn2022(m, aQ+671936, hX, oA, oB, oC, oD)
	a = m.M
	if J == hX {
		n = dg
		o = aP
		goto d
	}
	oE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	dh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(J)+76)) = dh
	hY = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < hY {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = hY + 1
	di = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hZ = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < hZ {
		goto r
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = h0
	if h0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
r:
	h1 = m.G1
	oF = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[44])))
	oG = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[128])))
	h2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h2
	oH = m.Env.PyDict_SetItem(m, oF, oG, J)
	a = m.M
	if oH < h2 {
		c = J
		d = dg
		e = aP
		goto a
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < h3 {
		goto aI
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = h4
	if h4 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aI:
	h5 = 145
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		n = h5
		o = aP
		goto d
	}
	h6 = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[111])))
	oJ = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[127])))
	oK = m.Env.PyDict_SetItem(m, A, oI, oJ)
	a = m.M
	if !(0 <= oK) {
		c = A
		d = h5
		e = aP
		goto a
	}
	aR = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[130])))
	oM = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[113])))
	oN = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[44])))
	oO = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[131])))
	dj = Fn2022(m, aR+671952, 0, oL, oM, oN, oO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dj
	if dj == 0 {
		i = 145
		j = A
		goto c
	}
	oP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dj)
	a = m.M
	oQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(oQ)+76)) = A
	aS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aS {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aS + 1
	if aS == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aS
	if aS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
s:
	h7 = 0
	h8 = m.G1
	oR = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[44])))
	oS = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[130])))
	oT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oU = m.Env.PyDict_SetItem(m, oR, oS, oT)
	a = m.M
	if !(h7 <= oU) {
		c = h7
		d = 145
		e = 1
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	h9 = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < h9 {
		goto aJ
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = ia
	if ia != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
aJ:
	ib = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ib
	dl = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dl
	if dl == 0 {
		i = 166
		j = ib
		goto c
	}
	ic = 0
	f = 1
	dm = 166
	id = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[111])))
	oW = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[132])))
	oX = m.Env.PyDict_SetItem(m, dl, oV, oW)
	a = m.M
	if oX < ic {
		c = ic
		d = dm
		e = f
		goto a
	}
	aT = m.G1
	ie = 0
	oY = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[133])))
	oZ = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[113])))
	o0 = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[44])))
	o1 = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[134])))
	K = Fn2022(m, aT+671968, ie, oY, oZ, o0, o1)
	a = m.M
	if K == ie {
		n = dm
		o = f
		goto d
	}
	o2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(K)+76)) = dn
	ig = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < ig {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = ig + 1
	do = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ih = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < ih {
		goto t
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = ii
	if ii != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
t:
	ij = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[44])))
	o4 = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[133])))
	ik = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ik
	o5 = m.Env.PyDict_SetItem(m, o3, o4, K)
	a = m.M
	if o5 < ik {
		c = K
		d = dm
		e = f
		goto a
	}
	il = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < il {
		goto aK
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = im
	if im != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aK:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bM
	o6 = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[73])))
	aw = Fn2014(m, o7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aw
	L = 182
	if aw == bM {
		c = bM
		d = L
		e = f
		goto a
	}
	v = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	if v == 0 {
		c = bM
		d = L
		e = f
		goto a
	}
	in = 0
	io = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[135])))
	o9 = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[136])))
	pa = m.Env.PyDict_SetItem(m, v, o8, o9)
	a = m.M
	if pa < in {
		c = in
		d = L
		e = f
		goto a
	}
	ip = 0
	iq = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[137])))
	pc = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[138])))
	pd = m.Env.PyDict_SetItem(m, v, pb, pc)
	a = m.M
	if pd < ip {
		c = ip
		d = L
		e = f
		goto a
	}
	ir = 0
	is = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[111])))
	pf = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[139])))
	pg = m.Env.PyDict_SetItem(m, v, pe, pf)
	a = m.M
	if pg < ir {
		c = ir
		d = L
		e = f
		goto a
	}
	dp = 0
	aU = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[140])))
	pi = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[113])))
	pj = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[44])))
	pk = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[141])))
	Z = Fn2022(m, aU+671984, dp, ph, pi, pj, pk)
	a = m.M
	if Z == dp {
		c = dp
		d = L
		e = f
		goto a
	}
	pl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+76)) = v
	aV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aV {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aV + 1
	if aV == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aV
	if aV != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	it = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = it
	pm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pm
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	ax = Fn2021(m, aw, b+68, -2147483647)
	a = m.M
	pn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn2002(m, pn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = it
	iu = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < iu {
		goto aL
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = iv
	if iv != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aL:
	iw = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < iw {
		goto aM
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ix
	if ix != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aM:
	iy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = iy
	if ax == iy {
		n = L
		o = f
		goto d
	}
	iz = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[44])))
	pp = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[140])))
	pq = m.Env.PyDict_SetItem(m, po, pp, ax)
	a = m.M
	if pq < 0 {
		c = ax
		d = L
		e = f
		goto a
	}
	iA = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < iA {
		goto aN
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = iB
	if iB != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aN:
	aW = 195
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		n = aW
		o = f
		goto d
	}
	iC = m.G1
	pr = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[142])))
	ps = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[143])))
	pt = m.Env.PyDict_SetItem(m, q, pr, ps)
	a = m.M
	if pt < 0 {
		c = q
		d = aW
		e = f
		goto a
	}
	iD = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[111])))
	pv = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[136])))
	pw = m.Env.PyDict_SetItem(m, q, pu, pv)
	a = m.M
	if pw < 0 {
		c = q
		d = aW
		e = f
		goto a
	}
	aX = m.G1
	iE = 0
	px = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[144])))
	py = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[113])))
	pz = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[44])))
	pA = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[145])))
	B = Fn2022(m, aX+672000, iE, px, py, pz, pA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	if B == iE {
		c = q
		d = aW
		e = f
		goto a
	}
	pB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	pC = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(B)+64)) = dq
	iF = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < iF {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = iF + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(B)+76)) = q
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aY + 1
	if aY == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aY
	if aY != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	dr = 0
	iG = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[44])))
	pE = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[144])))
	pF = m.Env.PyDict_SetItem(m, pD, pE, B)
	a = m.M
	if pF < dr {
		c = dr
		d = aW
		e = f
		goto a
	}
	iH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iH {
		goto aO
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = iI
	if iI != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aO:
	N = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = N
	bN = 215
	if N == 0 {
		c = dr
		d = bN
		e = f
		goto a
	}
	iJ = 0
	iK = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[111])))
	pH = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[143])))
	pI = m.Env.PyDict_SetItem(m, N, pG, pH)
	a = m.M
	if pI < iJ {
		c = iJ
		d = bN
		e = f
		goto a
	}
	aZ = m.G1
	iL = 0
	pJ = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[147])))
	pK = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[113])))
	pL = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[44])))
	pM = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[148])))
	O = Fn2022(m, aZ+672016, iL, pJ, pK, pL, pM)
	a = m.M
	if O == iL {
		n = bN
		o = f
		goto d
	}
	pN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+76)) = N
	a0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a0 + 1
	if a0 == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a0
	if a0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
w:
	iM = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[44])))
	pP = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[147])))
	iN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = iN
	pQ = m.Env.PyDict_SetItem(m, pO, pP, O)
	a = m.M
	if pQ < iN {
		c = O
		d = bN
		e = f
		goto a
	}
	iO = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < iO {
		goto aP
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = iP
	if iP != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aP:
	a1 = 234
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		n = a1
		o = f
		goto d
	}
	iQ = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[142])))
	pS = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[143])))
	pT = m.Env.PyDict_SetItem(m, r, pR, pS)
	a = m.M
	if pT < 0 {
		c = r
		d = a1
		e = f
		goto a
	}
	iR = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[111])))
	pV = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[149])))
	pW = m.Env.PyDict_SetItem(m, r, pU, pV)
	a = m.M
	if pW < 0 {
		c = r
		d = a1
		e = f
		goto a
	}
	a2 = m.G1
	iS = 0
	pX = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[150])))
	pY = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[113])))
	pZ = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[44])))
	p0 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[151])))
	P = Fn2022(m, a2+672032, iS, pX, pY, pZ, p0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	if P == iS {
		c = r
		d = a1
		e = f
		goto a
	}
	p1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+76)) = r
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a3 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a3 + 1
	if a3 == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a3
	if a3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	ds = 0
	iT = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[44])))
	p3 = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[150])))
	p4 = m.Env.PyDict_SetItem(m, p2, p3, P)
	a = m.M
	if p4 < ds {
		c = ds
		d = a1
		e = f
		goto a
	}
	iU = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < iU {
		goto aQ
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = iV
	if iV != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aQ:
	C = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	a4 = 242
	if C == 0 {
		c = ds
		d = a4
		e = f
		goto a
	}
	iW = 0
	iX = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[137])))
	p6 = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[149])))
	p7 = m.Env.PyDict_SetItem(m, C, p5, p6)
	a = m.M
	if p7 < iW {
		c = iW
		d = a4
		e = f
		goto a
	}
	iY = 0
	iZ = m.G1
	p8 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[111])))
	p9 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[117])))
	qa = m.Env.PyDict_SetItem(m, C, p8, p9)
	a = m.M
	if qa < iY {
		c = iY
		d = a4
		e = f
		goto a
	}
	a5 = m.G1
	i0 = 0
	qb = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[152])))
	qc = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[113])))
	qd = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[44])))
	qe = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[153])))
	Q = Fn2022(m, a5+672048, i0, qb, qc, qd, qe)
	a = m.M
	if Q == i0 {
		n = a4
		o = f
		goto d
	}
	qf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+76)) = C
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a6 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a6 + 1
	if a6 == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a6
	if a6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
y:
	i1 = m.G1
	qg = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[44])))
	qh = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[152])))
	i2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i2
	qi = m.Env.PyDict_SetItem(m, qg, qh, Q)
	a = m.M
	if qi < i2 {
		c = Q
		d = a4
		e = f
		goto a
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < i3 {
		goto aR
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = i4
	if i4 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aR:
	ay = m.Env.PyDict_New(m)
	a = m.M
	if ay == 0 {
		goto H
	}
	i5 = m.G1
	qj = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[44])))
	qk = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[154])))
	ql = m.Env.PyDict_SetItem(m, qj, qk, ay)
	a = m.M
	if ql < 0 {
		k = ay
		goto b
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < i6 {
		goto e
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = i7
	if i7 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto e
bd:
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = jd
	je = 0
	if jd == je {
		jf = dt
		goto E
	}
	c = je
	d = dt
	e = 0
	goto a
aX:
	qt = m.Env.PyErr_Occurred(m)
	a = m.M
	if qt != 0 {
		goto e
	}
	qu = m.G1
	qv = m.G3
	qw = *(*int32)(unsafe.Add(a, uint32(qv)))
	m.Env.PyErr_SetString(m, qw, qu+43109)
	a = m.M
	goto e
aZ:
	ju = 0
	goto a0
}
func Fn11066(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b8, hy, b, hz, bn, bo, b9, hA, hB, V, aQ, hC, hD, hE, aR, ca int32
	var c, W, hF, hG, hH, cb, hI, cc, hJ, aS, hK, hL, hM, cd, ce, hN int32
	var v, cf, hO, hP, hQ, hR, cg, ch, ci, cj, ck, hS, hT, bp, hU, hV int32
	var hW, cl, hX, cm, hY, hZ, w, h0, h1, h2, h3, cn, co, cp, cq, cr int32
	var cs, ct, cu, K, h4, bq, X, h5, cv, br, cw, bs, cx, h6, Y, j int32
	var o, h7, cy, h8, cz, h9, ia, d, cA, cB, cC, cD, cE, ib, ic, al int32
	var cF, cG, cH, id, ie, h, cI, cJ, cK, cL, cM, cN, cO, cP, ig, ih int32
	var aT, cQ, cR, cS, cT, cU, cV, cW, am, ii, ij, aU, cX, cY, cZ, c0 int32
	var ik, c1, il, c2, im, in, x, c3, io, ip, iq, ir, c4, c5, c6, c7 int32
	var bt, c8, c9, da, db, dc, dd, L, y, aV, aA, is, f, it, Z, iu int32
	var z, iv, iw, ix, aB, bu, bv, de, df, bw, bx, dg, by, iy, bz, dh int32
	var iz, di, bA, dj, bB, bC, dk, dl, bD, dm, iA, p, aW, iB, iC, iD int32
	var iE, aX, dn, aa, do, dp, dq, iF, g, iG, ab, iH, A, iI, iJ, iK int32
	var aC, bE, bF, dr, ds, bG, bH, dt, bI, iL, bJ, du, iM, dv, bK, dw int32
	var bL, bM, dx, dy, bN, dz, iN, q, aY, iO, iP, dA, dB, dC, an, aZ int32
	var a0, iQ, iR, a1, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO int32
	var dP, dQ, dR, iS, aD, ac, S, iT, dS, iU, iV, iW, iX, iY, bO, dT int32
	var bP, dU, iZ, dV, bQ, dW, i0, i1, bR, dX, k, dY, i2, dZ, i3, d0 int32
	var i4, i5, r, bS, d1, i6, d2, i7, d3, i8, i9, ao, ja, jb, a2, d4 int32
	var d5, d6, d7, d8, d9, bT, ea, eb, jc, ec, jd, ed, je, jf, B, ee int32
	var ef, bU, jg, jh, a3, eg, bV, eh, ei, ej, ek, el, em, en, eo, ji int32
	var ep, jj, jk, eq, er, es, et, jl, jm, a4, a5, eu, ev, ew, ex, jn int32
	var ey, jo, ez, jp, jq, ap, eA, eB, jr, js, eC, jt, eD, ju, jv, C int32
	var eE, eF, jw, jx, eG, a6, eH, bW, eI, eJ, eK, eL, eM, eN, eO, jy int32
	var eP, eQ, eR, jz, eS, a7, eT, eU, eV, eW, eX, eY, e, l, aE, a8 int32
	var eZ, bX, e0, e1, e2, e3, O, bY, jA, e4, e5, bZ, e6, aF, e7, b0 int32
	var e8, aG, aH, e9, fa, fb, fc, a9, fd, fe, ff, fg, fh, fi, aq, ba int32
	var bb, jB, jC, bc, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu int32
	var fv, fw, fx, fy, fz, ad, ae, af, ag, bd, aI, aJ, fA, fB, fC, jD int32
	var fD, jE, fE, jF, jG, n, b1, fF, jH, fG, jI, fH, jJ, jK, ah, jL int32
	var jM, be, fI, fJ, fK, fL, P, fM, fN, fO, fP, fQ, jN, fR, jO, fS int32
	var jP, jQ, ar, fT, fU, jR, jS, fV, jT, fW, jU, jV, s, fX, fY, jW int32
	var jX, jY, bf, fZ, b2, f0, f1, f2, b3, f3, f4, jZ, f5, j0, f6, j1 int32
	var j2, D, bg, j3, j4, j5, j6, f7, f8, f9, ga, j7, gb, j8, gc, j9 int32
	var ka, E, kb, kc, kd, ke, gd, ge, gf, gg, kf, gh, kg, gi, kh, ki int32
	var ai, b4, kj, kk, aj, gj, gk, kl, gl, km, gm, kn, ko, gn, gp, gq int32
	var gr, gs, kp, kq, kr, gt, aK, gu, gv, gw, gx, ks, gy, kt, gz, ku int32
	var kv, F, gA, kw, kx, ky, kz, gB, gC, gD, gE, gF, gG, kA, gH, kB int32
	var gI, kC, kD, i, bh, b5, gJ, kE, kF, T, kG, gK, kH, gL, kI, kJ int32
	var ak, gM, gN, kK, kL, aL, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX int32
	var gY, gZ, g0, g1, g2, g3, g4, g5, U, g6, g7, g8, t, u, as, at int32
	var G, H, I, J, g9, bi, ha, hb, hc, hd, he, hf, Q, au, av, aw int32
	var hg, hh, b6, b7, aM, hi, hj, aN, bj, hk, hl, hm, hn, bk, ho, hp int32
	var bl, hq, hr, hs, ax, ay, az, ht, hu, R, N, bm, hv, hw, hx, aO int32
	var aP int32
	var kM int64
	_, _, _, _ = hE, hM, iR, jC
	b8 = 0
	hy = m.G0
	b = hy - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b8
	hz = m.G1
	kM = *(*int64)(unsafe.Add(a, uint32(hz)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = kM
	if l3 == b8 {
		goto Z
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bn < 0 {
		goto g
	}
	if bn == 0 {
		goto Z
	}
	switch l2 {
	case 0:
		goto aa
	case 1:
		goto a6
	default:
	}
a7:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aS + 61339
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aS + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aS + 123923
	hK = m.G10
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = m.Env.PyErr_Format(m, hL, aS+123345, b)
	a = m.M
g:
	hx = m.G1
	Fn10781(m, hx+61290, 1103, hx+933)
	a = m.M
	aO = 0
	aP = b
o:
	m.G0 = aP + 96
	return aO
h:
	bm = *(*int32)(unsafe.Add(a, uint32(N)+52))
	if bm == 0 {
		aO = R
		aP = N
		goto o
	}
	hv = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < hv {
		aO = R
		aP = N
		goto o
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = hw
	if hw != 0 {
		aO = R
		aP = N
		goto o
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	aO = R
	aP = N
	goto o
s:
	if az == 0 {
		R = ax
		N = ay
		goto h
	}
	ht = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ht {
		R = ax
		N = ay
		goto h
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hu
	if hu != 0 {
		R = ax
		N = ay
		goto h
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	R = ax
	N = ay
	goto h
ab:
	bj = *(*int32)(unsafe.Add(a, uint32(aM)+92))
	if bj == 0 {
		goto t
	}
	hk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hk {
		goto t
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = hl
	if hl != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
t:
	if aN == 0 {
		goto u
	}
	hm = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hm {
		goto u
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = hn
	if hn != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
u:
	bk = *(*int32)(unsafe.Add(a, uint32(aM)+88))
	if bk == 0 {
		goto v
	}
	ho = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ho {
		goto v
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = hp
	if hp != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
v:
	bl = *(*int32)(unsafe.Add(a, uint32(aM)+84))
	if bl == 0 {
		goto w
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hq {
		goto w
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = hr
	if hr != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
w:
	hs = m.G1
	Fn10781(m, hs+61290, hj, hs+933)
	a = m.M
	ax = 0
	ay = aM
	az = hi
	goto s
x:
	aM = b
	hi = b6
	hj = b7
	aN = 0
	goto ab
i:
	if Q == 0 {
		goto y
	}
	hg = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hg {
		goto y
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hh
	if hh != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
y:
	aM = b
	hi = au
	hj = av
	aN = aw
	goto ab
ac:
	hW = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[156])))
	hX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(hX)+72))
	if cm == 0 {
		goto a8
	}
	hY = m.T0[cm].(func(*base.Module, int32, int32) int32)(m, c, cl)
	a = m.M
	w = hY
a9:
	if w != 0 {
		goto ba
	}
	b6 = 0
	b7 = 1105
	goto x
ad:
	cf = 1104
	if v != 0 {
		goto bb
	}
	b6 = 0
	b7 = cf
	goto x
bc:
	hN = m.Env.PyObject_GetAttr(m, c, cb)
	a = m.M
	v = hN
	goto ad
bd:
	if V == 0 {
		goto g
	}
	cd = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cd {
		goto g
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ce
	if ce != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto g
z:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	hF = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[157])))
	if hG == W {
		goto ac
	}
	hH = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[158])))
	hI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(hI)+72))
	if cc == 0 {
		goto bc
	}
	hJ = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, c, cb)
	a = m.M
	v = hJ
	goto ad
Z:
	if l2 != 1 {
		goto a7
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	ca = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ca {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = ca + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aR
	c = aR
	goto z
aa:
	hA = m.G1
	hB = Fn10947(m, l3, l1+l2<<2, b+56, b+52, l2, bn, hA+61339)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if hB < 0 {
		goto bd
	}
	if l2 != 0 {
		c = V
		goto z
	}
	if V != 0 {
		c = V
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aQ + 61339
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aQ + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aQ + 123923
	hC = m.G10
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = m.Env.PyErr_Format(m, hD, aQ+123345, b+32)
	a = m.M
	goto g
a6:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	b9 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < b9 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = b9 + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bo
	goto aa
bb:
	hO = m.G31
	if v == hO {
		goto ae
	}
	hP = m.G30
	if v == hP {
		goto ae
	}
	hQ = m.G5
	if v != hQ {
		goto bg
	}
ae:
	hR = m.G31
	ci = base.B2i32(v == hR)
bh:
	cj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cj {
		goto af
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ck
	if ck != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
af:
	if ci != 0 {
		goto ac
	}
	hS = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[159])))
	bp = 0
	hU = m.G23
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	Fn10831(m, hV, hT, bp, bp)
	a = m.M
	b6 = bp
	b7 = cf
	goto x
bg:
	cg = 0
	ch = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if cg <= ch {
		ci = ch
		goto bh
	}
	Q = v
	au = 0
	av = 1104
	aw = cg
	goto i
a8:
	hZ = m.Env.PyObject_GetAttr(m, c, cl)
	a = m.M
	w = hZ
	goto a9
ba:
	h0 = m.G31
	if w == h0 {
		goto ag
	}
	h1 = m.G30
	if w == h1 {
		goto ag
	}
	h2 = m.G5
	if w != h2 {
		goto bi
	}
ag:
	h3 = m.G31
	cp = base.B2i32(w == h3)
bj:
	cq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cq {
		goto ah
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cr
	if cr != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ah:
	if cp == 0 {
		goto bk
	}
	cs = m.G5
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < ct {
		R = cs
		N = b
		goto h
	}
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(cu))) = ct + 1
	R = cu
	N = b
	goto h
bi:
	cn = 0
	co = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if cn <= co {
		cp = co
		goto bj
	}
	Q = w
	au = 0
	av = 1105
	aw = cn
	goto i
bk:
	K = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h4 = *(*int32)(unsafe.Add(a, uint32(K)+92))
	bq = h4
bl:
	X = *(*int32)(unsafe.Add(a, uint32(bq)))
	if X == 0 {
		goto bm
	}
	h5 = m.G5
	if X != h5 {
		goto bn
	}
bm:
	cv = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	if cv != 0 {
		bq = cv
		goto bl
	}
	br = 0
	Y = br
	j = br
	o = br
bo:
	h7 = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[160])))
	h8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(h8)+72))
	if cz == 0 {
		goto bp
	}
	h9 = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, c, cy)
	a = m.M
	d = h9
bq:
	cA = 1108
	if d != 0 {
		goto br
	}
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cB
	L = cB
	y = cA
l:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aV
	aA = *(*int32)(unsafe.Add(a, uint32(K)+88))
	if aA == aV {
		f = aV
		goto bs
	}
	is = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	f = is
bs:
	it = m.G80
	Z = *(*int32)(unsafe.Add(a, uint32(it)))
	iu = m.G79
	if f == Z {
		aa = aA
		goto A
	}
	z = *(*int32)(unsafe.Add(a, uint32(iu)))
	if f == z {
		aa = aA
		goto A
	}
	iv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+84))
	if -1 < iw {
		goto ai
	}
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if ix&64 == 0 {
		goto ai
	}
	if Z == 0 {
		goto bt
	}
	aB = 1
	if f == Z {
		p = aB
		goto b
	}
	if f == z {
		p = aB
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if bu != 0 {
		goto bu
	}
	bv = f
bv:
	if bv == 0 {
		goto bw
	}
	de = *(*int32)(unsafe.Add(a, uint32(bv)+128))
	if de != Z {
		bv = de
		goto bv
	}
	p = aB
b:
	aW = p
B:
	aX = aA
	dn = aW
bx:
	if dn == 0 {
		goto by
	}
	aa = aX
A:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(K)+88)) = do
	if aa == do {
		goto p
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dp {
		goto p
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dq
	if dq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
p:
	eS = *(*int32)(unsafe.Add(a, uint32(K)+92))
	a7 = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = Y
	if a7 == 0 {
		goto C
	}
	eT = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eT {
		goto C
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = eU
	if eU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
C:
	if j == 0 {
		goto D
	}
	eV = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eV {
		goto D
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eW
	if eW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	if o != 0 {
		goto bz
	}
	U = L
j:
	g6 = m.G5
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < g7 {
		ax = g6
		ay = b
		az = U
		goto s
	}
	g8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(g8))) = g7 + 1
	ax = g8
	ay = b
	az = U
	goto s
bn:
	cw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cw {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cw + 1
bA:
	bs = *(*int32)(unsafe.Add(a, uint32(X)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cx {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cx + 1
bB:
	h6 = m.Env.PyException_GetTraceback(m, X)
	a = m.M
	Y = X
	j = bs
	o = h6
	goto bo
bp:
	ia = m.Env.PyObject_GetAttr(m, c, cy)
	a = m.M
	d = ia
	goto bq
e:
	g9 = *(*int32)(unsafe.Add(a, uint32(K)+92))
	bi = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = Y
	if bi == 0 {
		goto E
	}
	ha = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ha {
		goto E
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hb
	if hb != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
E:
	if j == 0 {
		goto F
	}
	hc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hc {
		goto F
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hd
	if hd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	if o == 0 {
		Q = G
		au = H
		av = I
		aw = J
		goto i
	}
	he = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < he {
		Q = G
		au = H
		av = I
		aw = J
		goto i
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hf
	if hf != 0 {
		Q = G
		au = H
		av = I
		aw = J
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	Q = G
	au = H
	av = I
	aw = J
	goto i
k:
	G = as
	H = h
	I = at
	J = 0
	goto e
a:
	G = 0
	H = h
	I = t
	J = u
	goto e
aj:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	U = g5
	goto j
ak:
	fB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fB {
		goto al
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fC
	if fC != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
al:
	if fA != 0 {
		goto G
	}
	jD = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[161])))
	jE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(jE)+72))
	if fE == 0 {
		goto bC
	}
	jF = m.T0[fE].(func(*base.Module, int32, int32) int32)(m, c, fD)
	a = m.M
	n = jF
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	b1 = 1124
	if n == 0 {
		as = am
		at = b1
		goto k
	}
	fF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fF {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = fF + 1
bE:
	jH = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[162])))
	jI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(jI)+72))
	if fH == 0 {
		goto bF
	}
	jJ = m.T0[fH].(func(*base.Module, int32, int32) int32)(m, c, fG)
	a = m.M
	ah = jJ
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ah
	if ah != 0 {
		goto bH
	}
	G = am
	H = h
	I = b1
	J = n
	goto e
br:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	cC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cC {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cC + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cD {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cD + 1
bJ:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cE
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	al = m.Env.PyObject_VectorcallMethod(m, ic, b+56, int32(-2147483647), cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = al
	cF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cF {
		goto am
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cG
	if cG != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
am:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cH
	if al == cH {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	id = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	h = m.Env.PyObject_VectorcallMethod(m, ie, b+56, int32(-2147483646), int32(0))
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cI {
		goto an
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cJ
	if cJ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cK = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cK {
		goto ao
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cL
	if cL != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ao:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cN {
		goto ap
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cO
	if cO != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ap:
	if h == 0 {
		cS = cM
		cT = cA
		goto bL
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cP {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cP + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	ig = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aT = m.Env.PyObject_VectorcallMethod(m, ih, b+56, int32(-2147483646), int32(0))
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cQ {
		goto aq
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cR
	if cR != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aq:
	if aT != 0 {
		goto bN
	}
	cS = h
	cT = 1109
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	L = cS
	y = cT
	goto l
bK:
	c6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if c6 < 1073741824 {
		goto bO
	}
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c7
	L = c7
	y = 1108
	goto l
bN:
	cU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cU {
		goto ar
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = cV
	if cV != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ar:
	cW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cW {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cW + 1
bP:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	ii = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aU = m.Env.PyObject_VectorcallMethod(m, ij, b+56, int32(-2147483647), am)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cX {
		goto as
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cY
	if cY != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
as:
	if aU == 0 {
		as = am
		at = 1122
		goto k
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cZ {
		goto at
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = c0
	if c0 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
at:
	ik = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[158])))
	il = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(il)+72))
	if c2 == 0 {
		goto bQ
	}
	im = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, c, c1)
	a = m.M
	x = im
bR:
	c3 = 1123
	if x == 0 {
		as = am
		at = c3
		goto k
	}
	io = m.G31
	if x == io {
		goto au
	}
	ip = m.G30
	if x == ip {
		goto au
	}
	iq = m.G5
	if x != iq {
		goto bS
	}
au:
	ir = m.G31
	fA = base.B2i32(x == ir)
	goto ak
bQ:
	in = m.Env.PyObject_GetAttr(m, c, c1)
	a = m.M
	x = in
	goto bR
bS:
	c4 = 0
	c5 = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if c4 <= c5 {
		fA = c5
		goto ak
	}
	G = x
	H = h
	I = c3
	J = c4
	goto e
bO:
	bt = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bt
	if bt == 0 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	da = bt
bU:
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = db
	dc = 0
	dd = 1108
	if db != 0 {
		L = dc
		y = dd
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	L = dc
	y = dd
	goto l
bT:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c9 {
		L = c8
		y = 1108
		goto l
	}
	da = c9
	goto bU
m:
	G = 0
	H = L
	I = aI
	J = aJ
	goto e
f:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(ae))) = bd
	*(*int32)(unsafe.Add(a, uint32(ag))) = bd
	*(*int32)(unsafe.Add(a, uint32(ad))) = bd
	aI = af
	aJ = bd
	goto m
av:
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
	ad = fv
	ae = fx
	af = fy
	ag = fz
	goto f
d:
	aE = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a8
	if e == a8 {
		goto q
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eZ {
		goto q
	}
	bX = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bX
	if bX != 0 {
		e1 = bX
		goto bV
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e0 {
		goto q
	}
	e1 = e0
bV:
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = e2
	if e2 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	e3 = *(*int32)(unsafe.Add(a, uint32(aE)+92))
	O = *(*int32)(unsafe.Add(a, uint32(e3)))
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(e3))) = bY
	if O == bY {
		goto bW
	}
	jA = m.G5
	if O != jA {
		goto bX
	}
bW:
	if O == 0 {
		goto H
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < e4 {
		goto H
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = e5
	if e5 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
H:
	e8 = 0
	aG = e8
	aH = e8
	e9 = bY
bY:
	Fn10782(m, aE, b+80, b+76, b+72)
	a = m.M
	fa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fa {
		goto aw
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fb
	if fb != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aw:
	fc = *(*int32)(unsafe.Add(a, uint32(aE)+92))
	a9 = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = e9
	if a9 == 0 {
		goto I
	}
	fd = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fd {
		goto I
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fe
	if fe != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
I:
	if aH == 0 {
		goto J
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ff {
		goto J
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fg
	if fg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
J:
	if aG == 0 {
		goto K
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fh {
		goto K
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fi
	if fi != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
K:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bb == 0 {
		goto ax
	}
	jB = *(*int32)(unsafe.Add(a, uint32(bb)+20))
	if jB == aq {
		goto ax
	}
	jC = m.Env.PyException_SetTraceback(m, bb, aq)
	a = m.M
ax:
	bc = *(*int32)(unsafe.Add(a, uint32(aE)+88))
	*(*int32)(unsafe.Add(a, uint32(aE)+88)) = bb
	if bc == 0 {
		goto L
	}
	fj = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fj {
		goto L
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fk
	if fk != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
L:
	if ba == 0 {
		goto M
	}
	fl = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fl {
		goto M
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fm
	if fm != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
M:
	fn = b + 72
	fo = b + 76
	fp = b + 80
	if aq == 0 {
		ad = fn
		ae = fo
		af = l
		ag = fp
		goto f
	}
	fq = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fq {
		ad = fn
		ae = fo
		af = l
		ag = fp
		goto f
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fr
	fs = b + 72
	ft = b + 76
	fu = b + 80
	if fr != 0 {
		ad = fs
		ae = ft
		af = l
		ag = fu
		goto f
	}
	fv = fs
	fw = aq
	fx = ft
	fy = l
	fz = fu
	goto av
by:
	if aX != 0 {
		goto bZ
	}
	g = 0
b0:
	iG = m.G74
	ab = *(*int32)(unsafe.Add(a, uint32(iG)))
	iH = m.G75
	if g == ab {
		goto N
	}
	A = *(*int32)(unsafe.Add(a, uint32(iH)))
	if g == A {
		goto N
	}
	iI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+84))
	if -1 < iJ {
		goto ay
	}
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if iK&64 == 0 {
		goto ay
	}
	if ab == 0 {
		goto b1
	}
	aC = 1
	if g == ab {
		q = aC
		goto c
	}
	if g == A {
		q = aC
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if bE != 0 {
		goto b2
	}
	bF = g
b3:
	if bF == 0 {
		goto b4
	}
	dr = *(*int32)(unsafe.Add(a, uint32(bF)+128))
	if dr != ab {
		bF = dr
		goto b3
	}
	q = aC
c:
	aY = q
O:
	dA = aY
b5:
	if dA == 0 {
		goto b6
	}
N:
	dB = m.G1
	Fn10781(m, dB+61290, y, dB+933)
	a = m.M
	Fn10782(m, K, b+92, b+88, b+84)
	a = m.M
	dC = m.Env.PyThreadState_Get(m)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a0 == 0 {
		goto az
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(a0)+20))
	if iQ == an {
		goto az
	}
	iR = m.Env.PyException_SetTraceback(m, a0, an)
	a = m.M
az:
	a1 = *(*int32)(unsafe.Add(a, uint32(dC)+88))
	*(*int32)(unsafe.Add(a, uint32(dC)+88)) = a0
	if a1 == 0 {
		goto P
	}
	dD = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dD {
		goto P
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = dE
	if dE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
P:
	if aZ == 0 {
		goto Q
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dF {
		goto Q
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dG
	if dG != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
Q:
	dH = 1113
	dI = b + 84
	dJ = b + 88
	dK = b + 92
	if an == 0 {
		ad = dI
		ae = dJ
		af = dH
		ag = dK
		goto f
	}
	dL = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dL {
		ad = dI
		ae = dJ
		af = dH
		ag = dK
		goto f
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dM
	dN = b + 84
	dO = b + 88
	dP = b + 92
	dQ = 1113
	if dM == 0 {
		fv = dN
		fw = an
		fx = dO
		fy = dQ
		fz = dP
		goto av
	}
	ad = dN
	ae = dO
	af = dQ
	ag = dP
	goto f
ai:
	iB = m.Env.PyErr_GivenExceptionMatches(m, f, Z)
	a = m.M
	if iB == 0 {
		goto b7
	}
	iC = *(*int32)(unsafe.Add(a, uint32(K)+88))
	aa = iC
	goto A
bt:
	di = 1
	if f == z {
		p = di
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if bA == 0 {
		goto b8
	}
	dj = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	if 1 <= dj {
		goto b9
	}
	aW = 0
	goto B
bw:
	iy = m.G14
	if Z == iy {
		p = aB
		goto b
	}
	bz = f
ca:
	if bz == 0 {
		goto cb
	}
	dh = *(*int32)(unsafe.Add(a, uint32(bz)+128))
	if dh != z {
		bz = dh
		goto ca
	}
	p = aB
	goto b
bu:
	df = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	if !(1 <= df) {
		aW = 0
		goto B
	}
	bw = bu + 16
	bx = df + -1
cc:
	dg = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = base.B2i32(dg == Z) | base.B2i32(dg == z)
	if by != 0 {
		p = by
		goto b
	}
	if bx != 0 {
		bw = bw + 4
		bx = bx + -1
		goto cc
	}
	p = by
	goto b
cb:
	iz = m.G14
	aW = base.B2i32(z == iz)
	goto B
b8:
	bD = f
cd:
	if bD == 0 {
		goto ce
	}
	dm = *(*int32)(unsafe.Add(a, uint32(bD)+128))
	if dm != z {
		bD = dm
		goto cd
	}
	p = di
	goto b
b9:
	bB = bA + 16
	bC = dj + -1
cf:
	dk = *(*int32)(unsafe.Add(a, uint32(bB)))
	dl = base.B2i32(dk == z)
	if dk == z {
		p = dl
		goto b
	}
	if bC != 0 {
		bB = bB + 4
		bC = bC + -1
		goto cf
	}
	p = dl
	goto b
ce:
	iA = m.G14
	p = base.B2i32(z == iA)
	goto b
b7:
	iD = m.Env.PyErr_GivenExceptionMatches(m, f, z)
	a = m.M
	iE = *(*int32)(unsafe.Add(a, uint32(K)+88))
	aX = iE
	dn = iD
	goto bx
bZ:
	iF = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	g = iF
	goto b0
b6:
	dR = *(*int32)(unsafe.Add(a, uint32(K)+88))
	iS = m.G70
	aD = 0
	if dR == aD {
		aI = y
		aJ = aD
		goto m
	}
	ac = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	S = *(*int32)(unsafe.Add(a, uint32(iS)))
	if ac == S {
		goto R
	}
	iT = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(iT)+84))
	if dS&67108864 == 0 {
		goto cg
	}
	iU = Fn10800(m, ac, S)
	a = m.M
	bR = iU
aA:
	if bR == 0 {
		aI = y
		aJ = aD
		goto m
	}
R:
	dX = m.G1
	Fn10781(m, dX+61290, y, dX+933)
	a = m.M
	Fn10782(m, K, b+84, b+88, b+92)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	dY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dY {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dY + 1
ch:
	i2 = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[161])))
	i3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(i3)+72))
	if d0 == 0 {
		goto ci
	}
	i4 = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, c, dZ)
	a = m.M
	r = i4
cj:
	bS = 1115
	if r != 0 {
		goto ck
	}
	e = 0
	l = bS
	goto d
ay:
	iO = m.Env.PyErr_GivenExceptionMatches(m, g, ab)
	a = m.M
	if iO != 0 {
		goto N
	}
	iP = m.Env.PyErr_GivenExceptionMatches(m, g, A)
	a = m.M
	dA = iP
	goto b5
b1:
	dv = 1
	if g == A {
		q = dv
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if bK == 0 {
		goto cl
	}
	dw = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	if 1 <= dw {
		goto cm
	}
	aY = 0
	goto O
b4:
	iL = m.G14
	if ab == iL {
		q = aC
		goto c
	}
	bJ = g
cn:
	if bJ == 0 {
		goto co
	}
	du = *(*int32)(unsafe.Add(a, uint32(bJ)+128))
	if du != A {
		bJ = du
		goto cn
	}
	q = aC
	goto c
b2:
	ds = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	if !(1 <= ds) {
		aY = 0
		goto O
	}
	bG = bE + 16
	bH = ds + -1
cp:
	dt = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = base.B2i32(dt == ab) | base.B2i32(dt == A)
	if bI != 0 {
		q = bI
		goto c
	}
	if bH != 0 {
		bG = bG + 4
		bH = bH + -1
		goto cp
	}
	q = bI
	goto c
co:
	iM = m.G14
	aY = base.B2i32(A == iM)
	goto O
cl:
	bN = g
cq:
	if bN == 0 {
		goto cr
	}
	dz = *(*int32)(unsafe.Add(a, uint32(bN)+128))
	if dz != A {
		bN = dz
		goto cq
	}
	q = dv
	goto c
cm:
	bL = bK + 16
	bM = dw + -1
cs:
	dx = *(*int32)(unsafe.Add(a, uint32(bL)))
	dy = base.B2i32(dx == A)
	if dx == A {
		q = dy
		goto c
	}
	if bM != 0 {
		bL = bL + 4
		bM = bM + -1
		goto cs
	}
	q = dy
	goto c
cr:
	iN = m.G14
	q = base.B2i32(A == iN)
	goto c
cg:
	iV = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+84))
	if -1 < iW {
		goto r
	}
	if -1 < dS {
		goto r
	}
	iX = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	if iX&1073741824 == 0 {
		goto r
	}
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(S)+87)))
	if iY&64 == 0 {
		goto r
	}
	bO = *(*int32)(unsafe.Add(a, uint32(ac)+172))
	if bO == 0 {
		goto ct
	}
	dT = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	if dT < 1 {
		aI = y
		aJ = aD
		goto m
	}
	bP = bO + 16
	dU = dT
cu:
	iZ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if iZ == S {
		goto R
	}
	dV = dU + -1
	if dV == 0 {
		aI = y
		aJ = aD
		goto m
	}
	bP = bP + 4
	dU = dV
	goto cu
r:
	i1 = m.Env.PyErr_GivenExceptionMatches(m, ac, S)
	a = m.M
	bR = i1
	goto aA
ct:
	bQ = ac
cv:
	if bQ == 0 {
		goto cw
	}
	dW = *(*int32)(unsafe.Add(a, uint32(bQ)+128))
	if dW != S {
		bQ = dW
		goto cv
	}
	goto R
cw:
	i0 = m.G14
	bR = base.B2i32(S == i0)
	goto aA
ci:
	i5 = m.Env.PyObject_GetAttr(m, c, dZ)
	a = m.M
	r = i5
	goto cj
ck:
	d1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d1 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = d1 + 1
cx:
	i6 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[162])))
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(i7)+72))
	if d3 == 0 {
		goto cy
	}
	i8 = m.T0[d3].(func(*base.Module, int32, int32) int32)(m, c, d2)
	a = m.M
	ao = i8
cz:
	if ao == 0 {
		e = r
		l = bS
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ao
	ja = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	a2 = m.Env.PyObject_VectorcallMethod(m, jb, b+56, int32(-2147483646), int32(0))
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d4 {
		goto aB
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d5
	if d5 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aB:
	d6 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < d6 {
		goto aC
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = d7
	if d7 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aC:
	d8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d8 {
		goto aD
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d9
	if d9 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aD:
	bT = 0
	if a2 == bT {
		e = bT
		l = bS
		goto d
	}
	ea = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ea {
		goto aE
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = eb
	if eb != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aE:
	jc = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[158])))
	jd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(jd)+72))
	if ed == 0 {
		goto cA
	}
	je = m.T0[ed].(func(*base.Module, int32, int32) int32)(m, c, ec)
	a = m.M
	B = je
cB:
	ee = 1116
	if B == 0 {
		e = bT
		l = ee
		goto d
	}
	ef = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ef {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ef + 1
cC:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bU
	jg = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	a3 = m.Env.PyObject_VectorcallMethod(m, jh, b+56, int32(-2147483647), bU)
	a = m.M
	eg = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eg {
		goto S
	}
	bV = eg + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bV
	if bV != 0 {
		ei = bV
		goto cD
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eh {
		goto S
	}
	ei = eh
cD:
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ej
	if ej != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
S:
	if a3 == 0 {
		e = bU
		l = ee
		goto d
	}
	ek = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ek {
		goto aF
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = el
	if el != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aF:
	em = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[169])))
	eo = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[170])))
	ji = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(ji)+76))
	if ep == 0 {
		goto cE
	}
	jj = m.T0[ep].(func(*base.Module, int32, int32, int32) int32)(m, c, eo, en)
	a = m.M
	eq = jj
cF:
	er = 0
	if er <= eq {
		goto cG
	}
	e = er
	l = 1117
	goto d
cy:
	i9 = m.Env.PyObject_GetAttr(m, c, d2)
	a = m.M
	ao = i9
	goto cz
cA:
	jf = m.Env.PyObject_GetAttr(m, c, ec)
	a = m.M
	B = jf
	goto cB
cE:
	jk = m.Env.PyObject_SetAttr(m, c, eo, en)
	a = m.M
	eq = jk
	goto cF
cG:
	es = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < es {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = es + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	et = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jl
	jm = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	a4 = 0
	a5 = m.Env.PyObject_VectorcallMethod(m, jm, b+56, int32(-2147483645), a4)
	a = m.M
	eu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eu {
		goto aG
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ev
	if ev != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aG:
	if a5 == 0 {
		e = a4
		l = 1118
		goto d
	}
	ew = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ew {
		goto aH
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ex
	if ex != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aH:
	jn = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[173])))
	jo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(jo)+72))
	if ez == 0 {
		goto cI
	}
	jp = m.T0[ez].(func(*base.Module, int32, int32) int32)(m, c, ey)
	a = m.M
	ap = jp
cJ:
	if ap != 0 {
		goto cK
	}
	e = a4
	l = 1119
	goto d
cI:
	jq = m.Env.PyObject_GetAttr(m, c, ey)
	a = m.M
	ap = jq
	goto cJ
cK:
	eA = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eA {
		goto aI
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eB
	if eB != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aI:
	jr = m.G5
	if ap == jr {
		goto T
	}
	js = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[173])))
	jt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(jt)+72))
	if eD == 0 {
		goto cL
	}
	ju = m.T0[eD].(func(*base.Module, int32, int32) int32)(m, c, eC)
	a = m.M
	C = ju
cM:
	eE = 1120
	if C == 0 {
		e = a4
		l = eE
		goto d
	}
	eF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eF {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = eF + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	jw = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	eG = 0
	a6 = m.Env.PyObject_VectorcallMethod(m, jx, b+56, int32(-2147483646), eG)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eH {
		goto U
	}
	bW = eH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bW
	if bW != 0 {
		eJ = bW
		goto cO
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eI {
		goto U
	}
	eJ = eI
cO:
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eK
	if eK != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
U:
	if a6 == 0 {
		e = eG
		l = eE
		goto d
	}
	eL = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eL {
		goto T
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eM
	if eM != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
T:
	eN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eN {
		goto aJ
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eO
	if eO != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aJ:
	jy = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn10759(m, jy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	eP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eP {
		goto aK
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eQ
	if eQ != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aK:
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eR
	jz = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn10759(m, jz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eR
	goto p
cL:
	jv = m.Env.PyObject_GetAttr(m, c, eC)
	a = m.M
	C = jv
	goto cM
bz:
	eX = *(*int32)(unsafe.Add(a, uint32(o)))
	if !(eX <= 1073741823) {
		U = L
		goto j
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eY
	if eY != 0 {
		U = L
		goto j
	}
	g5 = L
	goto aj
bX:
	bZ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < e6 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = e6 + 1
cP:
	aF = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if aF != 0 {
		goto cQ
	}
	b0 = 0
aL:
	aG = b0
	aH = bZ
	e9 = O
	goto bY
cQ:
	e7 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < e7 {
		b0 = aF
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = e7 + 1
	b0 = aF
	goto aL
G:
	if j == 0 {
		goto V
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gZ {
		goto V
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = g0
	if g0 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
V:
	if Y == 0 {
		goto W
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < g1 {
		goto W
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = g2
	if g2 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
W:
	if o == 0 {
		U = h
		goto j
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < g3 {
		U = h
		goto j
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = g4
	if g4 != 0 {
		U = h
		goto j
	}
	g5 = h
	goto aj
bC:
	jG = m.Env.PyObject_GetAttr(m, c, fD)
	a = m.M
	n = jG
	goto bD
bF:
	jK = m.Env.PyObject_GetAttr(m, c, fG)
	a = m.M
	ah = jK
	goto bG
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	jL = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	be = m.Env.PyObject_VectorcallMethod(m, jM, b+56, int32(-2147483646), int32(0))
	a = m.M
	fI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fI {
		goto aM
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fJ
	if fJ != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aM:
	fK = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fK {
		goto aN
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fL
	if fL != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aN:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = P
	fM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fM {
		goto aO
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fN
	if fN != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aO:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fO
	if be == fO {
		t = b1
		u = P
		goto a
	}
	fP = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fP {
		goto aP
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fQ
	if fQ != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aP:
	jN = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[173])))
	jO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(jO)+72))
	if fS == 0 {
		goto cR
	}
	jP = m.T0[fS].(func(*base.Module, int32, int32) int32)(m, c, fR)
	a = m.M
	ar = jP
cS:
	if ar != 0 {
		goto cT
	}
	t = 1125
	u = P
	goto a
cR:
	jQ = m.Env.PyObject_GetAttr(m, c, fR)
	a = m.M
	ar = jQ
	goto cS
cT:
	fT = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fT {
		goto aQ
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fU
	if fU != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aQ:
	jR = m.G5
	if ar == jR {
		goto X
	}
	jS = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[173])))
	jT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(jT)+72))
	if fW == 0 {
		goto cU
	}
	jU = m.T0[fW].(func(*base.Module, int32, int32) int32)(m, c, fV)
	a = m.M
	s = jU
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	fX = 1126
	if s == 0 {
		t = fX
		u = P
		goto a
	}
	fY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fY {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = fY + 1
cW:
	jW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jW
	jX = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	bf = m.Env.PyObject_VectorcallMethod(m, jY, b+56, int32(-2147483646), int32(0))
	a = m.M
	fZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if fZ < 1073741824 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
Y:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b3
	if bf == b3 {
		as = b3
		at = fX
		goto k
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < f3 {
		goto X
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = f4
	if f4 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
X:
	jZ = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[176])))
	j0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(j0)+72))
	if f6 == 0 {
		goto cY
	}
	j1 = m.T0[f6].(func(*base.Module, int32, int32) int32)(m, c, f5)
	a = m.M
	D = j1
cZ:
	bg = 1128
	if D == 0 {
		t = bg
		u = P
		goto a
	}
	j3 = m.G31
	if D == j3 {
		goto aR
	}
	j4 = m.G30
	if D == j4 {
		goto aR
	}
	j5 = m.G5
	if D != j5 {
		goto c0
	}
aR:
	j6 = m.G31
	f8 = base.B2i32(D == j6)
c1:
	f9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < f9 {
		goto aS
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ga
	if ga != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aS:
	if f8 == 0 {
		goto aT
	}
	j7 = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[156])))
	j8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(j8)+72))
	if gc == 0 {
		goto c2
	}
	j9 = m.T0[gc].(func(*base.Module, int32, int32) int32)(m, c, gb)
	a = m.M
	E = j9
c3:
	if E == 0 {
		t = bg
		u = P
		goto a
	}
	kb = m.G31
	if E == kb {
		goto aU
	}
	kc = m.G30
	if E == kc {
		goto aU
	}
	kd = m.G5
	if E != kd {
		goto c4
	}
aU:
	ke = m.G31
	ge = base.B2i32(E == ke)
c5:
	gf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gf {
		goto aV
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gg
	if gg != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aV:
	if ge != 0 {
		goto aT
	}
	kf = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[156])))
	kg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(kg)+72))
	if gi == 0 {
		goto c6
	}
	kh = m.T0[gi].(func(*base.Module, int32, int32) int32)(m, c, gh)
	a = m.M
	ai = kh
c7:
	b4 = 1129
	if ai == 0 {
		t = b4
		u = P
		goto a
	}
	kj = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[177])))
	aj = Fn10963(m, ai, kk, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aj
	if aj != 0 {
		goto c8
	}
	G = ai
	H = h
	I = b4
	J = P
	goto e
cU:
	jV = m.Env.PyObject_GetAttr(m, c, fV)
	a = m.M
	s = jV
	goto cV
cX:
	b2 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b2
	if b2 == 0 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	f1 = b2
da:
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = f2
	if f2 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto Y
c9:
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	f0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < f0 {
		goto Y
	}
	f1 = f0
	goto da
cY:
	j2 = m.Env.PyObject_GetAttr(m, c, f5)
	a = m.M
	D = j2
	goto cZ
c0:
	f7 = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if f7 < 0 {
		as = D
		at = bg
		goto k
	}
	f8 = f7
	goto c1
n:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto G
aW:
	m.Env.X_Py_Dealloc(m, gY)
	a = m.M
	goto n
aT:
	ks = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[178])))
	kt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(kt)+72))
	if gz == 0 {
		goto db
	}
	ku = m.T0[gz].(func(*base.Module, int32, int32) int32)(m, c, gy)
	a = m.M
	F = ku
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = F
	gA = 1131
	if F == 0 {
		t = gA
		u = P
		goto a
	}
	kw = m.G31
	if F == kw {
		goto aX
	}
	kx = m.G30
	if F == kx {
		goto aX
	}
	ky = m.G5
	if F != ky {
		goto dd
	}
aX:
	kz = m.G31
	gD = base.B2i32(F == kz)
de:
	gE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gE {
		goto aY
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gF
	if gF != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aY:
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gG
	if gD == gG {
		goto G
	}
	kA = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[160])))
	kB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(kB)+72))
	if gI == 0 {
		goto df
	}
	kC = m.T0[gI].(func(*base.Module, int32, int32) int32)(m, c, gH)
	a = m.M
	i = kC
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	bh = 1132
	b5 = 0
	if i == b5 {
		t = bh
		u = b5
		goto a
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gJ {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gJ + 1
dh:
	kE = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[179])))
	T = Fn10785(m, kF)
	a = m.M
	if T != 0 {
		goto di
	}
	G = i
	H = h
	I = bh
	J = b5
	goto e
c2:
	ka = m.Env.PyObject_GetAttr(m, c, gb)
	a = m.M
	E = ka
	goto c3
c4:
	gd = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if gd < 0 {
		as = E
		at = bg
		goto k
	}
	ge = gd
	goto c5
c6:
	ki = m.Env.PyObject_GetAttr(m, c, gh)
	a = m.M
	ai = ki
	goto c7
c8:
	gj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gj {
		goto aZ
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gk
	if gk != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aZ:
	kl = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[156])))
	km = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(km)+76))
	if gm == 0 {
		goto dj
	}
	kn = m.T0[gm].(func(*base.Module, int32, int32, int32) int32)(m, c, gl, aj)
	a = m.M
	gn = kn
dk:
	gp = 0
	if gn < gp {
		t = b4
		u = gp
		goto a
	}
	gq = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gq {
		goto a0
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gr
	if gr != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
a0:
	gs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gs {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gs + 1
dl:
	kp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = kp
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	gt = 0
	aK = m.Env.PyObject_VectorcallMethod(m, kr, b+56, int32(-2147483646), gt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK
	gu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gu {
		goto a1
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gv
	if gv != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a1:
	if aK != 0 {
		goto dm
	}
	t = 1130
	u = gt
	goto a
dj:
	ko = m.Env.PyObject_SetAttr(m, c, gl, aj)
	a = m.M
	gn = ko
	goto dk
dm:
	gw = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gw {
		goto n
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gx
	if gx == 0 {
		gY = aK
		goto aW
	}
	goto n
db:
	kv = m.Env.PyObject_GetAttr(m, c, gy)
	a = m.M
	F = kv
	goto dc
dd:
	gB = 0
	gC = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if gC < gB {
		t = gA
		u = gB
		goto a
	}
	gD = gC
	goto de
df:
	kD = m.Env.PyObject_GetAttr(m, c, gH)
	a = m.M
	i = kD
	goto dg
di:
	kG = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[181])))
	kH = *(*int32)(unsafe.Add(a, uint32(T)+4))
	gL = *(*int32)(unsafe.Add(a, uint32(kH)+72))
	if gL == 0 {
		goto dn
	}
	kI = m.T0[gL].(func(*base.Module, int32, int32) int32)(m, T, gK)
	a = m.M
	ak = kI
do:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	if ak != 0 {
		goto dp
	}
	G = i
	H = h
	I = bh
	J = T
	goto e
dn:
	kJ = m.Env.PyObject_GetAttr(m, T, gK)
	a = m.M
	ak = kJ
	goto do
dp:
	gM = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gM {
		goto a2
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gN
	if gN != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	kK = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	aL = m.Env.PyObject_VectorcallMethod(m, kL, b+56, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aL
	gO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gO {
		goto a3
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gP
	if gP != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a3:
	gQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gQ {
		goto a4
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gR
	if gR != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
a4:
	gS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gT {
		goto a5
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gU
	if gU != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a5:
	gV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gV
	if aL == gV {
		t = bh
		u = gS
		goto a
	}
	gW = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gW {
		goto n
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gX
	if gX != 0 {
		goto n
	}
	gY = aL
	goto aW
}
func Fn14295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var mL, b, bB, mM, fe, dj, dk, ff, dl, fg, dm, fh, dn, fi, do, fj int32
	var dp, fk, dq, fl, dr, mN, mO, mP, mQ, fm, mR, mS, mT, mU, fn, mV int32
	var mW, mX, mY, fo, mZ, m0, fp, ca, fq, ba, m1, ds, m2, dt, m3, du int32
	var m4, dv, fr, dw, fs, dx, ft, dy, fu, dz, fv, dA, fw, dB, fx, m5 int32
	var m6, fy, m7, m8, m9, na, fz, nb, nc, nd, ne, fA, nf, ng, fB, cb int32
	var fC, bC, nh, fD, fE, ni, nj, nk, c, D, E, F, dC, S, nl, h int32
	var fF, fG, nm, nn, no, g, fH, np, nq, nr, ns, nt, fI, fJ, fK, bD int32
	var fL, cc, fM, nu, nv, fN, fO, dD, nw, fP, dE, T, ai, nx, ny, fQ int32
	var bb, nz, dF, fR, dG, fS, dH, fT, nA, dI, dJ, fU, fV, nB, nC, nD int32
	var fW, fX, fY, fZ, f0, nE, f1, f2, f3, bE, f4, f5, f6, nF, nG, bF int32
	var bG, f7, f8, dK, dL, f9, ga, aj, aH, cd, ce, gb, aI, gc, gd, ge int32
	var gf, bH, nH, dM, nI, dN, gg, gh, cf, bI, bJ, dO, gi, gj, cg, ch int32
	var e, nJ, nK, gk, dP, dQ, nL, gl, nM, nN, gm, nO, nP, nQ, nR, gn int32
	var gp, dR, d, dS, gq, gr, gs, nS, ci, nT, nU, bc, gt, gu, nV, gv int32
	var gw, gx, nW, gy, nX, nY, bd, bK, gz, gA, dT, dU, gB, gC, cj, aJ int32
	var ak, ck, gD, dV, gE, gF, gG, gH, gI, gJ, gK, nZ, dW, gL, gM, gN int32
	var al, dX, am, dY, f, aK, n0, n1, n2, gO, n3, n4, gP, bL, gQ, gR int32
	var gS, gT, cl, n5, n6, gU, aL, gV, n7, n8, gW, gX, cm, gY, n9, gZ int32
	var cn, g0, g1, bM, oa, ob, oc, od, dZ, g2, g3, g4, oe, of, og, co int32
	var g5, cp, g6, L, cq, oh, d0, cr, d1, g7, oi, oj, g8, g9, bN, bO int32
	var ha, hb, hc, hd, he, U, n, ok, ol, hf, om, hg, on, oo, N, hh int32
	var hi, op, oq, cs, hj, d2, hk, hl, hm, d3, hn, ho, hp, hq, hr, or int32
	var os, hs, ot, ht, hu, hv, hw, aM, hx, hy, ou, ov, d4, d5, hz, hA int32
	var ow, ct, cu, bP, d6, d7, aN, hB, hC, cv, aa, ab, hD, ox, d8, hE int32
	var hF, hG, d9, hH, hI, hJ, oy, hK, hL, hM, aO, aP, aQ, aR, oz, oA int32
	var an, ao, ap, aq, hN, oB, oC, hO, hP, cw, oD, hQ, hR, V, ea, hS int32
	var oE, oF, G, be, W, aS, oG, oH, hT, oI, eb, hU, ec, hV, ed, hW int32
	var ee, hX, ef, hY, oJ, oK, oL, hZ, h0, bf, bg, h1, h2, h3, oM, oN int32
	var bQ, bR, h4, h5, eg, eh, h6, h7, cx, aT, cy, ar, h8, O, h9, ia int32
	var ib, ic, id, ie, oO, oP, ig, cz, ih, oQ, ii, ei, oR, oS, oT, ij int32
	var cA, cB, ik, il, im, in, ej, as, at, au, av, io, oU, oV, ip, iq int32
	var cC, oW, ir, is, it, iu, iv, iw, ix, ek, iy, iz, iA, iB, iC, cD int32
	var iD, X, el, iE, oX, H, Y, bh, oY, oZ, iF, o0, em, iG, en, iH int32
	var eo, iI, ep, iJ, eq, iK, o1, o2, o3, iL, iM, P, bi, iN, iO, o4 int32
	var o5, iP, cE, iQ, o6, o7, o8, iR, cF, er, iS, iT, iU, o9, iV, iW int32
	var iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, aw, ax, ay int32
	var az, aA, pa, pb, A, cG, cH, B, C, ja, pc, pd, jb, jc, jd, cI int32
	var pe, je, jf, o, es, jg, aU, I, J, pf, pg, jh, ph, et, ji, eu int32
	var jj, ev, jk, cJ, ew, jl, pi, pj, pk, jm, jn, jo, y, jp, pl, pm int32
	var jq, jr, ex, js, pn, jt, ey, ju, jv, bS, po, pp, pq, pr, ez, jw int32
	var jx, jy, ps, pt, pu, cK, jz, eA, jA, eB, jB, jC, jD, Q, jE, jF int32
	var eC, pv, eD, bj, jG, jH, jI, jJ, eE, pw, px, py, jK, jL, aB, jM int32
	var jN, bk, jO, jP, jQ, pz, pA, bl, bT, jR, jS, eF, eG, jT, jU, aC int32
	var aV, cL, cM, jV, bm, jW, jX, jY, jZ, j0, j1, j2, j3, pB, pC, bn int32
	var bU, j4, j5, eH, eI, j6, j7, aD, cN, aW, cO, j8, bV, j9, ka, kb int32
	var kc, kd, ke, kf, eJ, pD, kg, kh, pE, pF, pG, aE, cP, cQ, aF, aG int32
	var ki, pH, pI, kj, kk, kl, cR, pJ, km, kn, Z, eK, aX, ac, ad, pK int32
	var pL, ko, pM, eL, kp, eM, kq, eN, kr, cS, eO, ks, pN, pO, pP, kt int32
	var ku, z, kv, kw, pQ, pR, kx, ky, eP, kz, pS, kA, eQ, kB, kC, bW int32
	var pT, pU, pV, pW, eR, kD, kE, kF, pX, pY, pZ, eS, kG, eT, kH, kI int32
	var eU, eV, kJ, kK, p0, cT, R, kL, kM, eW, p1, eX, bo, bX, kN, kO int32
	var kP, eY, p2, p3, p4, kQ, kR, bp, bq, kS, kT, kU, kV, kW, kX, p5 int32
	var kY, kZ, p6, p7, p8, k0, k1, k2, k3, k4, k5, eZ, e0, e1, e2, e3 int32
	var ae, br, bs, bt, bu, bv, bw, bx, by, k6, bz, bA, k7, k8, k9, e4 int32
	var e5, e6, e7, e8, e9, fa, fb, la, lb, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, a6, lc, ld, le, lf, lg, lh, fc, li, lj, lk, ll, lm, ln, lo int32
	var lp, cU, cV, bY, lq, lr, ls, fd, p9, lt, lu, qa, qb, qc, lv, lw int32
	var af, ag, ah, lx, ly, lz, lA, lB, lC, cW, a7, a8, a9, lD, lE, lF int32
	var lG, lH, lI, bZ, p, q, l, i, r, s, t, j, u, v, k, w int32
	var x, cX, lJ, lK, cY, lL, lM, lN, lO, lP, lQ, lR, lS, lT, b0, b1 int32
	var b2, K, b3, b4, b5, b6, cZ, b7, lU, lV, lW, lX, lY, lZ, l4, l5 int32
	var l6, l7, l8, l9, ma, mb, mc, md, c0, me, mf, c1, mg, mh, c2, mi int32
	var mj, c3, mk, ml, c4, mm, mn, c5, mo, mp, c6, mq, mr, c7, ms, mt int32
	var c8, c9, qd, qe, qf, da, mu, mv, db, mw, mx, dc, my, mz, dd, mA int32
	var mB, de, mC, mD, df, mE, mF, dg, mG, mH, dh, mI, mJ, mK, b8, b9 int32
	var di, qg, qh, qi, qj int64
	_, _, _, _, _, _, _, _, _, _, _, _ = nh, nk, od, og, pr, pu, pG, pW, pZ, p8, qc, qf
	mL = m.G0
	b = mL - 304
	m.G0 = b
	di = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = di
	bB = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = mM
	qg = *(*int64)(unsafe.Add(a, uint32(bB)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = qg
	qh = *(*int64)(unsafe.Add(a, uint32(bB)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = qh
	qi = *(*int64)(unsafe.Add(a, uint32(bB)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = qi
	qj = *(*int64)(unsafe.Add(a, uint32(bB)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = qj
	fe = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto aB
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dj < 0 {
		goto v
	}
	if dj == 0 {
		goto aB
	}
	switch l2 {
	case 0:
		goto aC
	case 1:
		goto aD
	case 2:
		goto aE
	case 3:
		goto aF
	case 4:
		goto aG
	case 5:
		goto aH
	case 6:
		goto aI
	case 7:
		goto bY
	default:
	}
bZ:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	bC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bC + 18210
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bC + 30434
	nh = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto b0
	}
	fD = bC + 6331
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fD
	if l2 < 4 {
		goto b2
	}
	fE = 7
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fE
	ni = m.G10
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	nk = m.Env.PyErr_Format(m, nj, bC+123345, b)
	a = m.M
l:
	db = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if db == 0 {
		goto w
	}
	mw = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < mw {
		goto w
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = mx
	if mx != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
w:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if dc == 0 {
		goto x
	}
	my = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < my {
		goto x
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = mz
	if mz != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
x:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if dd == 0 {
		goto y
	}
	mA = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < mA {
		goto y
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = mB
	if mB != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
y:
	de = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if de == 0 {
		goto z
	}
	mC = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < mC {
		goto z
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = mD
	if mD != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
z:
	df = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if df == 0 {
		goto A
	}
	mE = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < mE {
		goto A
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = mF
	if mF != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
A:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if dg == 0 {
		goto B
	}
	mG = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < mG {
		goto B
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = mH
	if mH != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
B:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if dh == 0 {
		goto C
	}
	mI = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < mI {
		goto C
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = mJ
	if mJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
C:
	mK = m.G1
	Fn14214(m, mK+18205, 242, mK+760)
	a = m.M
	b8 = 0
	b9 = b
m:
	m.G0 = b9 + 304
	return b8
v:
	da = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if da == 0 {
		goto l
	}
	mu = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < mu {
		goto l
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = mv
	if mv != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
	goto l
n:
	*(*int32)(unsafe.Add(a, uint32(b+192))) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 4
	c9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c9 + 18210
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c9 + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c9 + 30434
	qd = m.G10
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	qf = m.Env.PyErr_Format(m, qe, c9+123345, b+176)
	a = m.M
	goto v
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+280))
	E = *(*int32)(unsafe.Add(a, uint32(b)+276))
	F = *(*int32)(unsafe.Add(a, uint32(b)+272))
	dC = *(*int32)(unsafe.Add(a, uint32(b)+264))
	S = *(*int32)(unsafe.Add(a, uint32(b)+260))
	nl = *(*int32)(unsafe.Add(a, uint32(b)+256))
	h = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	fF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fF {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = fF + 1
b4:
	fG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fG {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = fG + 1
b5:
	nm = m.G5
	nn = m.G31
	no = m.G30
	if S == nm {
		goto b6
	}
	g = nn
b7:
	fH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fH {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fH + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	np = m.G5
	if S == np {
		e = h
		goto D
	}
	nq = m.G31
	if h == nq {
		goto aJ
	}
	nr = m.G30
	if h == nr {
		goto aJ
	}
	ns = m.G5
	if h != ns {
		goto b9
	}
aJ:
	nt = m.G31
	fK = base.B2i32(h == nt)
ca:
	if fK == 0 {
		e = h
		goto D
	}
	bD = 0
	fL = m.Env.PyList_New(m, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = fL
	cc = 247
	if fL == bD {
		a7 = h
		a8 = bD
		a9 = cc
		goto d
	}
	fM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	nu = m.G20
	if fM == nu {
		goto cb
	}
	nv = m.G21
	if fM != nv {
		goto cc
	}
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = h
	fN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fN {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = fN + 1
cd:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fO
	dE = fO
ce:
	T = 0
cf:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if dE != 0 {
		goto cg
	}
	nx = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	ny = m.G20
	fQ = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if nx != ny {
		goto ch
	}
	if fQ <= bb {
		goto o
	}
	nz = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(nz+bb<<2)))
	fR = *(*int32)(unsafe.Add(a, uint32(dF)))
	if fR < 1073741824 {
		dH = dF
		fT = fR
		goto aK
	}
	dI = dF
	dJ = bb
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dJ + 1
	bE = dI
ci:
	if T == 0 {
		goto E
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < f4 {
		goto E
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = f5
	if f5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
E:
	f6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f6 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f6 + 1
cj:
	nF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nG = m.G43
	if nF == nG {
		goto ck
	}
	aj = 0
	aH = c
	cd = -2147483646
	ce = b + 212
F:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aj
	gb = 0
	aI = Fn14216(m, aH, ce, cd, gb)
	a = m.M
	if aj == gb {
		goto G
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gc {
		goto G
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gd
	if gd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
G:
	ge = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ge {
		goto aM
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gf
	if gf != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aM:
	if aI != 0 {
		goto cl
	}
	bI = bE
	bJ = 0
aN:
	dO = 0
	gi = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gi {
		cg = bJ
		ch = dO
		goto H
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = gj
	if gj != 0 {
		cg = bJ
		ch = dO
		goto H
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	cg = bJ
	ch = dO
H:
	lE = cg
	lF = 0
	lG = h
	lH = ch
	lI = cc
cm:
	bZ = 0
	p = bZ
	q = bZ
	l = b
	i = lE
	r = bZ
	s = bZ
	t = F
	j = lF
	u = lG
	v = g
	k = lH
	w = lI
	x = bZ
a:
	cX = *(*int32)(unsafe.Add(a, uint32(l)+300))
	if cX == 0 {
		goto I
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < lJ {
		goto I
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = lK
	if lK != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
I:
	cY = *(*int32)(unsafe.Add(a, uint32(l)+296))
	if cY == 0 {
		goto J
	}
	lL = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < lL {
		goto J
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = lM
	if lM != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
J:
	if i == 0 {
		goto K
	}
	lN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < lN {
		goto K
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = lO
	if lO != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	if j == 0 {
		goto L
	}
	lP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < lP {
		goto L
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = lQ
	if lQ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	if k == 0 {
		goto M
	}
	lR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < lR {
		goto M
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = lS
	if lS != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	lT = m.G1
	Fn14214(m, lT+18205, w, lT+760)
	a = m.M
	b0 = 0
	b1 = p
	b2 = q
	K = l
	b3 = r
	b4 = s
	b5 = t
	b6 = u
	cZ = v
	b7 = x
cn:
	lU = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < lU {
		goto aO
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = lV
	if lV != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
aO:
	if b1 == 0 {
		goto N
	}
	lW = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < lW {
		goto N
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = lX
	if lX != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
N:
	if b7 == 0 {
		goto O
	}
	lY = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < lY {
		goto O
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = lZ
	if lZ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
O:
	if b4 == 0 {
		goto P
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < l4 {
		goto P
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = l5
	if l5 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
P:
	if b3 == 0 {
		goto Q
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < l6 {
		goto Q
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = l7
	if l7 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
Q:
	if b2 == 0 {
		goto R
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < l8 {
		goto R
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = l9
	if l9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
R:
	if b6 == 0 {
		goto S
	}
	ma = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ma {
		goto S
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = mb
	if mb != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
S:
	if b5 == 0 {
		goto T
	}
	mc = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < mc {
		goto T
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = md
	if md != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
T:
	c0 = *(*int32)(unsafe.Add(a, uint32(K)+256))
	if c0 == 0 {
		goto U
	}
	me = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < me {
		goto U
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = mf
	if mf != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
U:
	c1 = *(*int32)(unsafe.Add(a, uint32(K)+260))
	if c1 == 0 {
		goto V
	}
	mg = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < mg {
		goto V
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = mh
	if mh != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
V:
	c2 = *(*int32)(unsafe.Add(a, uint32(K)+264))
	if c2 == 0 {
		goto W
	}
	mi = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < mi {
		goto W
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = mj
	if mj != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
W:
	c3 = *(*int32)(unsafe.Add(a, uint32(K)+268))
	if c3 == 0 {
		goto X
	}
	mk = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < mk {
		goto X
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = ml
	if ml != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
X:
	c4 = *(*int32)(unsafe.Add(a, uint32(K)+272))
	if c4 == 0 {
		goto Y
	}
	mm = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < mm {
		goto Y
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = mn
	if mn != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
Y:
	c5 = *(*int32)(unsafe.Add(a, uint32(K)+276))
	if c5 == 0 {
		goto Z
	}
	mo = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < mo {
		goto Z
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = mp
	if mp != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
Z:
	c6 = *(*int32)(unsafe.Add(a, uint32(K)+280))
	if c6 == 0 {
		goto aa
	}
	mq = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < mq {
		goto aa
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = mr
	if mr != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
aa:
	c7 = *(*int32)(unsafe.Add(a, uint32(K)+284))
	if c7 == 0 {
		b8 = b0
		b9 = K
		goto m
	}
	ms = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < ms {
		b8 = b0
		b9 = K
		goto m
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = mt
	if mt != 0 {
		b8 = b0
		b9 = K
		goto m
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
	b8 = b0
	b9 = K
	goto m
aB:
	switch l2 + -4 {
	case 0:
		goto aP
	case 1:
		goto aQ
	case 2:
		goto aR
	case 3:
		goto co
	default:
		goto bZ
	}
aC:
	dr = 0
	mN = m.G1
	mO = Fn14262(m, l3, l1+l2<<2, b+208, dr, b+256, l2, dj, mN+18210, dr)
	a = m.M
	if mO < dr {
		goto v
	}
	mP = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if mP != 0 {
		goto cp
	}
	mQ = m.G5
	fm = *(*int32)(unsafe.Add(a, uint32(mQ)))
	if 1073741823 < fm {
		goto cq
	}
	mR = m.G5
	*(*int32)(unsafe.Add(a, uint32(mR))) = fm + 1
cq:
	mS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = mS
cp:
	mT = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if mT != 0 {
		goto cr
	}
	mU = m.G5
	fn = *(*int32)(unsafe.Add(a, uint32(mU)))
	if 1073741823 < fn {
		goto cs
	}
	mV = m.G5
	*(*int32)(unsafe.Add(a, uint32(mV))) = fn + 1
cs:
	mW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = mW
cr:
	mX = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if mX != 0 {
		goto ct
	}
	mY = m.G5
	fo = *(*int32)(unsafe.Add(a, uint32(mY)))
	if 1073741823 < fo {
		goto cu
	}
	mZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(mZ))) = fo + 1
cu:
	m0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = m0
ct:
	fp = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if fp != 0 {
		ba = fp
		goto cv
	}
	ca = *(*int32)(unsafe.Add(a, uint32(fe)+8))
	fq = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < fq {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = fq + 1
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ca
	ba = ca
cv:
	if 3 < uint32(l2) {
		c = ba
		goto c
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(b+256+l2<<2)))
	if m1 != 0 {
		goto cx
	}
	c8 = l2
	goto n
aD:
	dq = *(*int32)(unsafe.Add(a, uint32(l1)))
	fl = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < fl {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = fl + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dq
	goto aC
aE:
	dp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < fk {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = fk + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dp
	goto aD
aF:
	do = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < fj {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = fj + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = do
	goto aE
aG:
	dn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	fi = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < fi {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = fi + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = dn
	goto aF
aH:
	dm = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	fh = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < fh {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = fh + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dm
	goto aG
aI:
	dl = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	fg = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < fg {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = fg + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dl
	goto aH
bY:
	dk = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ff = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < ff {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = ff + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dk
	goto aI
cx:
	ds = l2 + 1
	if ds == 4 {
		c = ba
		goto c
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(b+256+ds<<2)))
	if m2 == 0 {
		c8 = ds
		goto n
	}
	dt = l2 + 2
	if dt == 4 {
		c = ba
		goto c
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(b+256+dt<<2)))
	if m3 == 0 {
		c8 = dt
		goto n
	}
	du = l2 + 3
	if du == 4 {
		c = ba
		goto c
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(b+256+du<<2)))
	if m4 == 0 {
		c8 = du
		goto n
	}
	c = ba
	goto c
aP:
	dy = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	fu = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < fu {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = fu + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fv = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < fv {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = fv + 1
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < fw {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = fw + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(l1)))
	fx = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < fx {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = fx + 1
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dB
	m5 = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if m5 != 0 {
		goto cJ
	}
	m6 = m.G5
	fy = *(*int32)(unsafe.Add(a, uint32(m6)))
	if 1073741823 < fy {
		goto cK
	}
	m7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(m7))) = fy + 1
cK:
	m8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = m8
cJ:
	m9 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if m9 != 0 {
		goto cL
	}
	na = m.G5
	fz = *(*int32)(unsafe.Add(a, uint32(na)))
	if 1073741823 < fz {
		goto cM
	}
	nb = m.G5
	*(*int32)(unsafe.Add(a, uint32(nb))) = fz + 1
cM:
	nc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = nc
cL:
	nd = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if nd != 0 {
		goto cN
	}
	ne = m.G5
	fA = *(*int32)(unsafe.Add(a, uint32(ne)))
	if 1073741823 < fA {
		goto cO
	}
	nf = m.G5
	*(*int32)(unsafe.Add(a, uint32(nf))) = fA + 1
cO:
	ng = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ng
cN:
	fB = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if fB != 0 {
		c = fB
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(fe)+8))
	fC = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < fC {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = fC + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cb
	c = cb
	goto c
aQ:
	dx = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ft = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < ft {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = ft + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dx
	goto aP
aR:
	dw = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	fs = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < fs {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = fs + 1
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dw
	goto aQ
co:
	dv = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	fr = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < fr {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = fr + 1
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dv
	goto aR
b0:
	fD = bC + 7301
	goto b1
b2:
	fE = 4
	goto b3
b6:
	g = no
	goto b7
d:
	lD = 0
	lE = lD
	lF = lD
	lG = a7
	lH = a8
	lI = a9
	goto cm
D:
	nJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	nK = m.G21
	if nJ != nK {
		goto cT
	}
	gk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gk {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = gk + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = e
	dQ = e
cV:
	nL = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(nL)+64))
	if gl == 0 {
		goto cW
	}
	nM = m.G1
	nN = m.Env.Py_EnterRecursiveCall(m, nM+19374)
	a = m.M
	if nN != 0 {
		goto aS
	}
	gm = m.T0[gl].(func(*base.Module, int32, int32, int32) int32)(m, dC, dQ, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gm != 0 {
		d = gm
		goto aT
	}
	nO = m.Env.PyErr_Occurred(m)
	a = m.M
	if nO != 0 {
		goto aS
	}
	nP = m.G1
	nQ = m.G12
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	m.Env.PyErr_SetString(m, nR, nP+55649)
	a = m.M
aS:
	gn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gn
	a7 = e
	a8 = gn
	a9 = 248
	goto d
b9:
	fI = 0
	fJ = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if fI <= fJ {
		fK = fJ
		goto ca
	}
	a7 = h
	a8 = fI
	a9 = 246
	goto d
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = -1
	dD = m.Env.PyObject_GetIter(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = dD
	if dD == 0 {
		a7 = h
		a8 = bD
		a9 = cc
		goto d
	}
	nw = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(nw)+112))
	if fP == 0 {
		a7 = h
		a8 = bD
		a9 = cc
		goto d
	}
	dE = fP
	goto ce
cX:
	bI = bE
	bJ = aI
	goto aN
cY:
	f3 = 0
	if T != 0 {
		bI = T
		bJ = f3
		goto aN
	}
	cg = f3
	ch = 0
	goto H
o:
	fW = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fW {
		goto aU
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fX
	if fX != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aU:
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fY
	if T == fY {
		goto ab
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fZ {
		goto ab
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = f0
	if f0 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ab:
	nE = *(*int32)(unsafe.Add(a, uint32(b)+300))
	f1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < f1 {
		goto aV
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = f2
	if f2 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aV:
	e = nE
	goto D
cg:
	fU = m.T0[dE].(func(*base.Module, int32) int32)(m, ai)
	a = m.M
	if fU != 0 {
		bE = fU
		goto ci
	}
	fV = m.Env.PyErr_Occurred(m)
	a = m.M
	if fV == 0 {
		goto o
	}
	nB = m.G22
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	nD = Fn14278(m, fV, nC)
	a = m.M
	if nD == 0 {
		goto cY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
aK:
	*(*int32)(unsafe.Add(a, uint32(dH))) = fT + 1
	nA = *(*int32)(unsafe.Add(a, uint32(b)+292))
	dI = dH
	dJ = nA
	goto aL
ch:
	if fQ <= bb {
		goto o
	}
	dG = *(*int32)(unsafe.Add(a, uint32(ai+bb<<2+16)))
	fS = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < fS {
		dI = dG
		dJ = bb
		goto aL
	}
	dH = dG
	fT = fS
	goto aK
ck:
	bF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f7 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < f7 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = f7 + 1
cZ:
	f8 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < f8 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = f8 + 1
c0:
	dK = 3
	dL = b + 208
	f9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f9 {
		aj = bG
		aH = bF
		cd = dK
		ce = dL
		goto F
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ga
	if ga != 0 {
		aj = bG
		aH = bF
		cd = dK
		ce = dL
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aj = bG
	aH = bF
	cd = dK
	ce = dL
	goto F
cl:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+300))
	nH = *(*int32)(unsafe.Add(a, uint32(bH)+16))
	dM = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	if nH <= dM {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = dM + 1
	nI = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	*(*int32)(unsafe.Add(a, uint32(nI+dM<<2))) = aI
	cf = 0
ac:
	if cf == 0 {
		T = bE
		goto cf
	}
	goto cX
c1:
	dN = m.Env.PyList_Append(m, bH, aI)
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gg {
		cf = dN
		goto ac
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gh
	if gh != 0 {
		cf = dN
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	cf = dN
	goto ac
cT:
	dP = m.Env.PySequence_Tuple(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = dP
	if dP != 0 {
		dQ = dP
		goto cV
	}
	a7 = e
	a8 = 0
	a9 = 248
	goto d
aT:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+300))
	gq = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < gq {
		goto aW
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = gr
	if gr != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
aW:
	gs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gs
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = gs
	nS = m.G5
	if S == nS {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = nl
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ci
	nT = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[188])))
	bc = Fn14216(m, nU, b+212, -2147483647, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bc
	gt = 250
	if bc == ci {
		lv = F
		lw = gt
		goto aX
	}
	gu = 0
	nV = m.Env.PyObject_SetItem(m, S, bc, d)
	a = m.M
	if nV < gu {
		af = F
		ag = gu
		ah = gt
		goto b
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gv {
		goto aY
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gw
	if gw != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aY:
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gx
	nW = m.G5
	if F == nW {
		goto c3
	}
	gy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gy {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gy + 1
c4:
	nX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nY = m.G43
	if nX == nY {
		goto c5
	}
	cj = b + 212
	aJ = c
	ak = 0
	ck = -2147483646
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ak
	gD = 0
	dV = Fn14216(m, aJ, cj, ck, gD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = dV
	if ak == gD {
		goto ae
	}
	gE = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gE {
		goto ae
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gF
	if gF != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ae:
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gH {
		goto aZ
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gI
	if gI != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aZ:
	if dV != 0 {
		goto c6
	}
	af = F
	ag = gG
	ah = 254
b:
	lx = 0
	ly = lx
	lz = af
	lA = lx
	lB = ag
	lC = ah
c7:
	cW = 0
	p = d
	q = cW
	l = b
	i = ly
	r = cW
	s = cW
	t = lz
	j = lA
	u = e
	v = g
	k = lB
	w = lC
	x = cW
	goto a
cW:
	gp = 0
	dR = m.Env.PyObject_Call(m, dC, dQ, gp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = dR
	if dR != 0 {
		d = dR
		goto aT
	}
	a7 = e
	a8 = gp
	a9 = 248
	goto d
aX:
	af = lv
	ag = 0
	ah = lw
	goto b
a0:
	lr = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < lr {
		goto a1
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ls
	if ls != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
a1:
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = fd
	p9 = Fn14284(m)
	a = m.M
	if p9 != 0 {
		af = f
		ag = fd
		ah = cq
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = lq
	lt = m.G1
	if cr != 0 {
		goto c8
	}
	lu = 30434
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = lt + lu
	qa = m.G25
	qb = *(*int32)(unsafe.Add(a, uint32(qa)))
	qc = m.Env.PyErr_Format(m, qb, lt+59554, b+160)
	a = m.M
	af = f
	ag = fd
	ah = cq
	goto b
p:
	bY = 0
	p = d
	q = bY
	l = b
	i = bY
	r = bY
	s = bY
	t = U
	j = bY
	u = e
	v = g
	k = cU
	w = cV
	x = n
	goto a
a2:
	p = d
	q = li
	l = b
	i = lj
	r = lk
	s = ll
	t = lm
	j = 0
	u = e
	v = g
	k = ln
	w = lo
	x = lp
	goto a
a3:
	fc = 0
	p = d
	q = lc
	l = b
	i = fc
	r = ld
	s = le
	t = lf
	j = fc
	u = e
	v = g
	k = fc
	w = lg
	x = lh
	goto a
e:
	p = d
	q = aY
	l = b
	i = a1
	r = aZ
	s = a0
	t = a2
	j = a3
	u = e
	v = g
	k = a4
	w = a5
	x = a6
	goto a
a4:
	lb = 0
	aY = A
	aZ = I
	a0 = J
	a1 = o
	a2 = B
	a3 = lb
	a4 = lb
	a5 = 278
	a6 = C
	goto e
af:
	la = 0
	aY = e5
	aZ = e6
	a0 = e7
	a1 = e8
	a2 = e9
	a3 = la
	a4 = la
	a5 = fa
	a6 = fb
	goto e
ag:
	aY = A
	aZ = I
	a0 = J
	a1 = o
	a2 = B
	a3 = e4
	a4 = bj
	a5 = jD
	a6 = C
	goto e
a5:
	p = d
	q = aE
	l = b
	i = Z
	r = ac
	s = ad
	t = aF
	j = k7
	u = e
	v = g
	k = k8
	w = k9
	x = aG
	goto a
f:
	k7 = 0
	k8 = bz
	k9 = bA
	goto a5
a6:
	bz = 0
	bA = 283
	goto f
g:
	k6 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < k6 {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = k6 + 1
da:
	b0 = ae
	b1 = ae
	b2 = br
	K = bs
	b3 = bx
	b4 = bu
	b5 = bt
	b6 = bv
	cZ = bw
	b7 = by
	goto cn
ah:
	ae = d
	br = eZ
	bs = b
	bt = e2
	bu = e1
	bv = e
	bw = g
	bx = e0
	by = e3
	goto g
a7:
	m.Env.X_Py_Dealloc(m, k3)
	a = m.M
	eZ = k0
	e0 = k1
	e1 = k2
	e2 = k4
	e3 = k5
	goto ah
a8:
	ki = *(*int32)(unsafe.Add(a, uint32(D)+4))
	pH = m.G20
	if ki == pH {
		goto db
	}
	pI = m.G21
	if ki != pI {
		goto dc
	}
db:
	kj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < kj {
		kk = 0
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = kj + 1
	kk = 0
dd:
	kn = kk
	Z = D
	eK = 0
de:
	aX = kn
	ac = cP
	ad = cQ
df:
	if eK != 0 {
		goto dg
	}
	pK = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	pL = m.G20
	ko = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if pK != pL {
		goto dh
	}
	if ko <= aX {
		goto q
	}
	pM = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	eL = *(*int32)(unsafe.Add(a, uint32(pM+aX<<2)))
	kp = *(*int32)(unsafe.Add(a, uint32(eL)))
	if kp < 1073741824 {
		eN = eL
		kr = kp
		goto a9
	}
	cS = eL
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cS
	z = cS
	kv = aX + 1
di:
	kw = *(*int32)(unsafe.Add(a, uint32(z)+4))
	pQ = m.G21
	if kw == pQ {
		goto dj
	}
	pR = m.G20
	if kw != pR {
		goto dk
	}
	kx = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if kx != 2 {
		bW = kx
		goto bb
	}
	ky = *(*int32)(unsafe.Add(a, uint32(z)+12))
	eP = *(*int32)(unsafe.Add(a, uint32(ky)))
	kz = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < kz {
		kA = ky
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(eP))) = kz + 1
	pS = *(*int32)(unsafe.Add(a, uint32(z)+12))
	kA = pS
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(kA)+4))
	kB = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if kB <= 1073741823 {
		kI = kB
		eU = eQ
		goto bc
	}
	eV = eQ
bd:
	kJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < kJ {
		goto be
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = kK
	if kK != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	p0 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	bp = eV
	bq = p0
ai:
	if ad == 0 {
		goto aj
	}
	kS = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < kS {
		goto aj
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = kT
	if kT != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aj:
	kU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = kU
	if ac == kU {
		goto ak
	}
	kV = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < kV {
		goto ak
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = kW
	if kW != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ak:
	kX = 0
	p5 = m.Env.PyObject_SetItem(m, d, bq, bp)
	a = m.M
	if kX <= p5 {
		aX = kv
		ac = bp
		ad = bq
		goto df
	}
	aY = aE
	aZ = bp
	a0 = bq
	a1 = Z
	a2 = aF
	a3 = 0
	a4 = kX
	a5 = 284
	a6 = aG
	goto e
bf:
	ja = *(*int32)(unsafe.Add(a, uint32(D)+4))
	pc = m.G20
	if ja == pc {
		goto dm
	}
	pd = m.G21
	if ja != pd {
		goto dn
	}
dm:
	jb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < jb {
		jc = 0
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = jb + 1
	jc = 0
do:
	jf = jc
	o = D
	es = 0
dp:
	jg = b + 212
	aU = jf
	I = cG
	J = cH
dq:
	if es != 0 {
		goto dr
	}
	pf = *(*int32)(unsafe.Add(a, uint32(o)+4))
	pg = m.G20
	jh = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if pf != pg {
		goto ds
	}
	if jh <= aU {
		goto r
	}
	ph = *(*int32)(unsafe.Add(a, uint32(o)+12))
	et = *(*int32)(unsafe.Add(a, uint32(ph+aU<<2)))
	ji = *(*int32)(unsafe.Add(a, uint32(et)))
	if ji < 1073741824 {
		ev = et
		jk = ji
		goto bg
	}
	cJ = et
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cJ
	jo = aU + 1
	y = cJ
dt:
	jp = *(*int32)(unsafe.Add(a, uint32(y)+4))
	pl = m.G21
	if jp == pl {
		goto du
	}
	pm = m.G20
	if jp != pm {
		goto dv
	}
	jq = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if jq != 2 {
		bS = jq
		goto bi
	}
	jr = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(jr)))
	js = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < js {
		jt = jr
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = js + 1
	pn = *(*int32)(unsafe.Add(a, uint32(y)+12))
	jt = pn
dw:
	ey = *(*int32)(unsafe.Add(a, uint32(jt)+4))
	ju = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < ju {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(ey))) = ju + 1
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ey
	eB = ex
bj:
	jB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < jB {
		goto bk
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = jC
	if jC != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	aB = eB
al:
	if J == 0 {
		goto am
	}
	jM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jM {
		goto am
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = jN
	if jN != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
am:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if I == 0 {
		goto an
	}
	jO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < jO {
		goto an
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = jP
	if jP != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
an:
	jQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jQ {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jQ + 1
dy:
	pz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pA = m.G43
	if pz == pA {
		goto dz
	}
	aC = 0
	aV = c
	cL = -2147483646
	cM = jg
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aC
	jV = 0
	bm = Fn14216(m, aV, cM, cL, jV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bm
	if aC == jV {
		goto ap
	}
	jW = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < jW {
		goto ap
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jX
	if jX != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	jY = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < jY {
		goto bl
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = jZ
	if jZ != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bl:
	if bm != 0 {
		goto dA
	}
	j0 = 0
	p = d
	q = A
	l = b
	i = o
	r = bk
	s = aB
	t = B
	j = j0
	u = e
	v = g
	k = j0
	w = 279
	x = C
	goto a
h:
	pa = m.G5
	if D == pa {
		eZ = aw
		e0 = ax
		e1 = ay
		e2 = az
		e3 = aA
		goto ah
	}
	pb = m.G5
	if S == pb {
		aE = aw
		cP = ax
		cQ = ay
		aF = az
		aG = aA
		goto a8
	}
	A = aw
	cG = ax
	cH = ay
	B = az
	C = aA
	goto bf
bm:
	m.Env.X_Py_Dealloc(m, i5)
	a = m.M
	aw = i4
	ax = i6
	ay = i7
	az = i8
	aA = i9
	goto h
bn:
	p = d
	q = iW
	l = b
	i = iX
	r = iY
	s = iZ
	t = i0
	j = 0
	u = e
	v = g
	k = i1
	w = i2
	x = i3
	goto a
bo:
	oX = *(*int32)(unsafe.Add(a, uint32(b)+296))
	H = 0
	Y = iE
	bh = oX
i:
	if el != 0 {
		goto dB
	}
	oY = *(*int32)(unsafe.Add(a, uint32(X)+4))
	oZ = m.G20
	iF = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if oY != oZ {
		goto dC
	}
	if iF <= Y {
		goto bp
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	em = *(*int32)(unsafe.Add(a, uint32(o0+Y<<2)))
	iG = *(*int32)(unsafe.Add(a, uint32(em)))
	if iG < 1073741824 {
		eo = em
		iI = iG
		goto bq
	}
	ep = em
br:
	P = ep
	bi = Y + 1
dD:
	if H == 0 {
		goto aq
	}
	iN = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < iN {
		goto aq
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = iO
	if iO != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aq:
	o4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o5 = m.G20
	if o4 != o5 {
		goto dE
	}
	iP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if iP <= cE {
		goto bs
	}
	if cE <= iP>>1 {
		goto bs
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < iQ {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = iQ + 1
dF:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cE + 1
	o6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(o6+cE<<2))) = P
	H = P
	Y = bi
	bh = 0
	goto i
bt:
	X = E
	el = 0
	iE = iD
	goto bo
bu:
	cD = 0
	p = d
	q = cD
	l = b
	i = cD
	r = iy
	s = iz
	t = iA
	j = cD
	u = e
	v = g
	k = cD
	w = iB
	x = iC
	goto a
bv:
	ek = 0
	p = d
	q = ek
	l = b
	i = is
	r = it
	s = iu
	t = iv
	j = ek
	u = e
	v = g
	k = ek
	w = iw
	x = ix
	goto a
bw:
	io = *(*int32)(unsafe.Add(a, uint32(E)+4))
	oU = m.G20
	if io == oU {
		goto dG
	}
	oV = m.G21
	if io != oV {
		goto dH
	}
dG:
	ip = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ip {
		iD = 0
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ip + 1
	iD = 0
	goto bt
bx:
	hN = *(*int32)(unsafe.Add(a, uint32(E)+4))
	oB = m.G20
	if hN == oB {
		goto dI
	}
	oC = m.G21
	if hN != oC {
		goto dJ
	}
dI:
	hO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hO {
		hR = 0
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = hO + 1
	hR = 0
dK:
	V = E
	ea = 0
	hS = hR
dL:
	oE = *(*int32)(unsafe.Add(a, uint32(b)+300))
	oF = *(*int32)(unsafe.Add(a, uint32(b)+296))
	G = 0
	be = oF
	W = hS
	aS = oE
j:
	if ea != 0 {
		goto dM
	}
	oG = *(*int32)(unsafe.Add(a, uint32(V)+4))
	oH = m.G20
	hT = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if oG != oH {
		goto dN
	}
	if hT <= W {
		goto by
	}
	oI = *(*int32)(unsafe.Add(a, uint32(V)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(oI+W<<2)))
	hU = *(*int32)(unsafe.Add(a, uint32(eb)))
	if hU < 1073741824 {
		ed = eb
		hW = hU
		goto bz
	}
	ee = eb
bA:
	bf = ee
	bg = W + 1
dO:
	if G == 0 {
		goto ar
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < h1 {
		goto ar
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = h2
	if h2 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ar:
	h3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h3 {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h3 + 1
dP:
	oM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oN = m.G43
	if oM == oN {
		goto dQ
	}
	cx = -2147483646
	aT = c
	cy = b + 212
	ar = 0
as:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ar
	h8 = 0
	O = Fn14216(m, aT, cy, cx, h8)
	a = m.M
	if ar == h8 {
		goto at
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < h9 {
		goto at
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ia
	if ia != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
at:
	ib = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ib {
		goto bB
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ic
	if ic != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bB:
	if O != 0 {
		goto dR
	}
	im = bf
	in = 271
dS:
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ej
	iW = im
	iX = V
	iY = an
	iZ = ao
	i0 = ap
	i1 = ej
	i2 = in
	i3 = aq
	goto bn
bC:
	aK = 0
	n0 = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[189])))
	n2 = m.Env.PyObject_HasAttrWithError(m, d, n1)
	a = m.M
	switch n2 + 1 {
	case 0:
		p = d
		q = aK
		l = b
		i = aK
		r = aK
		s = aK
		t = f
		j = aK
		u = e
		v = g
		k = aK
		w = 255
		x = aK
		goto a
	case 1:
		goto dT
	default:
	}
	gO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gO {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gO + 1
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f
	n3 = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	gP = 0
	bL = m.Env.PyObject_VectorcallMethod(m, n4, b+208, int32(-2147483646), gP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bL
	gQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gQ {
		goto bD
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gR
	if gR != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bD:
	if bL != 0 {
		goto dV
	}
	af = f
	ag = gP
	ah = 256
	goto b
dW:
	am = 0
	dY = m.G5
	if D == dY {
		ae = d
		br = am
		bs = b
		bt = dY
		bu = am
		bv = e
		bw = g
		bx = am
		by = am
		goto g
	}
	aE = am
	cP = am
	cQ = am
	aF = dY
	aG = am
	goto a8
c3:
	gM = 0
	gN = m.G5
	if E != gN {
		an = gx
		ao = gM
		ap = gN
		aq = gM
		goto bx
	}
	al = 0
	dX = m.G5
	if D == dX {
		ae = d
		br = al
		bs = b
		bt = dX
		bu = al
		bv = e
		bw = g
		bx = al
		by = al
		goto g
	}
	A = al
	cG = al
	cH = al
	B = dX
	C = al
	goto bf
c2:
	nZ = m.G5
	if F != nZ {
		f = F
		goto bC
	}
	dW = 0
	gL = m.G5
	if E == gL {
		goto dW
	}
	as = dW
	at = dW
	au = gL
	av = dW
	goto bw
c5:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bd
	bK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gz = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gz {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = gz + 1
dX:
	gA = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gA {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = gA + 1
dY:
	dT = 3
	dU = b + 208
	gB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gB {
		cj = dU
		aJ = bK
		ak = bd
		ck = dT
		goto ad
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gC
	if gC != 0 {
		cj = dU
		aJ = bK
		ak = bd
		ck = dT
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	cj = dU
	aJ = bK
	ak = bd
	ck = dT
	goto ad
c6:
	gJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gJ {
		goto bE
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gK
	if gK != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	f = dV
	goto bC
k:
	oz = m.G5
	if E != oz {
		goto dZ
	}
	aw = 0
	ax = aO
	ay = aP
	az = aQ
	aA = aR
	goto h
dT:
	n5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(n5)+87)))
	if n6&4 == 0 {
		goto d0
	}
	gU = m.Env.PyObject_Size(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gU
	aL = 0
	switch gU + 1 {
	case 0:
		p = d
		q = aL
		l = b
		i = aL
		r = aL
		s = aL
		t = f
		j = aL
		u = e
		v = g
		k = aL
		w = 258
		x = aL
		goto a
	default:
	case 3:
		goto d1
	}
d0:
	hc = m.G5
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < hd {
		U = f
		n = hc
		goto bF
	}
	he = m.G5
	*(*int32)(unsafe.Add(a, uint32(he))) = hd + 1
	U = f
	n = he
bF:
	ok = m.G5
	if U == ok {
		goto s
	}
	ol = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[190])))
	om = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hg = *(*int32)(unsafe.Add(a, uint32(om)+72))
	if hg == 0 {
		goto d2
	}
	on = m.T0[hg].(func(*base.Module, int32, int32) int32)(m, d, hf)
	a = m.M
	N = on
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = N
	hh = 263
	if N != 0 {
		goto d4
	}
	cU = 0
	cV = hh
	goto p
dV:
	gS = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gS {
		goto bG
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gT
	if gT != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
bG:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cl
	aO = cl
	aP = cl
	aQ = f
	aR = cl
	goto k
d1:
	gV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n7 = m.G21
	if gV == n7 {
		goto d5
	}
	n8 = m.G20
	if gV != n8 {
		goto d6
	}
	gW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if gW != 2 {
		bM = gW
		goto bH
	}
	gX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(gX)))
	gY = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < gY {
		gZ = gX
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = gY + 1
	n9 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	gZ = n9
d7:
	cn = *(*int32)(unsafe.Add(a, uint32(gZ)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < g0 {
		bN = cm
		bO = cn
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = g0 + 1
	bN = cm
	bO = cn
t:
	ha = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ha {
		goto bI
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hb
	if hb != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	U = bN
	n = bO
	goto bF
d6:
	L = m.Env.PyObject_GetIter(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = L
	cq = 259
	if L == 0 {
		lv = f
		lw = cq
		goto aX
	}
	oh = *(*int32)(unsafe.Add(a, uint32(L)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(oh)+112))
	cr = m.T0[d0].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cr
	if cr != 0 {
		goto d8
	}
	lq = 0
	goto a0
d9:
	co = *(*int32)(unsafe.Add(a, uint32(f)+16))
	g5 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < g5 {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = g5 + 1
ea:
	cp = *(*int32)(unsafe.Add(a, uint32(f)+20))
	g6 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < g6 {
		bN = co
		bO = cp
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = g6 + 1
	bN = co
	bO = cp
	goto t
bH:
	if bM < 3 {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 2
	oa = m.G1
	ob = m.G25
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	od = m.Env.PyErr_Format(m, oc, oa+123429, b+128)
	a = m.M
	af = f
	ag = 0
	ah = 259
	goto b
d5:
	g1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g1 == 2 {
		goto d9
	}
	bM = g1
	goto bH
eb:
	dZ = 0
	g2 = 259
	if bM < dZ {
		af = f
		ag = dZ
		ah = g2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bM
	g3 = m.G1
	if bM == 1 {
		goto ec
	}
	g4 = 30434
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = g3 + g4
	oe = m.G25
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	og = m.Env.PyErr_Format(m, of, g3+59554, b+144)
	a = m.M
	af = f
	ag = dZ
	ah = g2
	goto b
ec:
	g4 = 123923
	goto ed
d8:
	d1 = m.T0[d0].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	if d1 == 0 {
		lq = 1
		goto a0
	}
	g7 = 0
	oi = m.T0[d0].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	oj = Fn14283(m, oi)
	a = m.M
	if !(g7 <= oj) {
		ly = d1
		lz = f
		lA = 0
		lB = g7
		lC = cq
		goto c7
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < g8 {
		goto bJ
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = g9
	if g9 != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	bN = cr
	bO = d1
	goto t
s:
	hp = m.G5
	if n != hp {
		goto ee
	}
	hq = 0
	aO = hq
	aP = hq
	aQ = U
	aR = hp
	goto k
d2:
	oo = m.Env.PyObject_GetAttr(m, d, hf)
	a = m.M
	N = oo
	goto d3
d4:
	hi = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hi {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = hi + 1
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = U
	op = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = N
	cs = m.Env.PyObject_VectorcallMethod(m, oq, b+208, int32(-2147483646), int32(0))
	a = m.M
	hj = *(*int32)(unsafe.Add(a, uint32(N)))
	if hj < 1073741824 {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
au:
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = d3
	if cs == d3 {
		cU = d3
		cV = hh
		goto p
	}
	hn = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < hn {
		goto s
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = ho
	if ho != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
	goto s
eg:
	d2 = hj + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d2
	if d2 == 0 {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	hl = d2
ei:
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hm
	if hm != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto au
eh:
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	hk = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hk {
		goto au
	}
	hl = hk
	goto ei
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	hr = *(*int32)(unsafe.Add(a, uint32(n)+4))
	or = m.G9
	os = m.G1
	if hr == or {
		goto ej
	}
	hs = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[192])))
	ot = m.G28
	if hr != ot {
		goto ek
	}
ej:
	ht = m.Env.PyDict_Size(m, n)
	a = m.M
	hu = *(*int32)(unsafe.Add(a, uint32(n)))
	if hu <= 1073741823 {
		goto el
	}
	bP = n
	d6 = 1
	d7 = ht
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bP
	if bP != 0 {
		aN = bP
		hB = d6
		hC = d7
		goto bL
	}
	cU = 0
	cV = 265
	goto p
bL:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cv
	aa = cv
	ab = cv
em:
	hD = 0
	ox = Fn14289(m, aN, hC, b+292, b+300, b+296, hB)
	a = m.M
	switch ox + 1 {
	case 0:
		p = d
		q = hD
		l = b
		i = aN
		r = aa
		s = ab
		t = U
		j = hD
		u = e
		v = g
		k = cv
		w = 265
		x = n
		goto a
	case 1:
		goto en
	default:
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if ab == 0 {
		goto av
	}
	hE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hE {
		goto av
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hF
	if hF != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
av:
	hG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = hG
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if aa == hG {
		goto aw
	}
	hH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hH {
		goto aw
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hI
	if hI != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aw:
	hJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hJ
	oy = m.Env.PyObject_SetAttr(m, d, d8, d9)
	a = m.M
	if oy != -1 {
		aa = d9
		ab = d8
		goto em
	}
	hK = 0
	p = d
	q = hK
	l = b
	i = aN
	r = d9
	s = d8
	t = U
	j = hJ
	u = e
	v = g
	k = hK
	w = 266
	x = n
	goto a
bM:
	aN = aM
	hB = hw
	hC = 0
	goto bL
ek:
	if hs == 0 {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = n
	hw = 0
	aM = m.Env.PyObject_VectorcallMethod(m, hs, b+208, int32(-2147483647), hw)
	a = m.M
	if aM != 0 {
		goto ep
	}
	hx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = hx
	cU = hx
	cV = 265
	goto p
el:
	hv = 1
	*(*int32)(unsafe.Add(a, uint32(n))) = hu + hv
	bP = n
	d6 = hv
	d7 = ht
	goto bK
u:
	bP = ct
	d6 = 0
	d7 = cu
	goto bK
eo:
	ow = m.Env.PyObject_GetIter(m, n)
	a = m.M
	ct = ow
	cu = 0
	goto u
ep:
	hy = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	ou = m.G21
	if hy == ou {
		goto bM
	}
	ov = m.G20
	if hy == ov {
		goto bM
	}
	d4 = m.Env.PyObject_GetIter(m, aM)
	a = m.M
	d5 = 0
	hz = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hz {
		ct = d4
		cu = d5
		goto u
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = hA
	if hA != 0 {
		ct = d4
		cu = d5
		goto u
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	ct = d4
	cu = d5
	goto u
en:
	hL = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hL {
		aO = aa
		aP = ab
		aQ = U
		aR = n
		goto k
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = hM
	if hM != 0 {
		aO = aa
		aP = ab
		aQ = U
		aR = n
		goto k
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	aO = aa
	aP = ab
	aQ = U
	aR = n
	goto k
dZ:
	oA = m.G5
	if S == oA {
		as = aO
		at = aP
		au = aQ
		av = aR
		goto bw
	}
	an = aO
	ao = aP
	ap = aQ
	aq = aR
	goto bx
dJ:
	hP = 270
	cw = m.Env.PyObject_GetIter(m, E)
	a = m.M
	if cw == 0 {
		iy = an
		iz = ao
		iA = ap
		iB = hP
		iC = aq
		goto bu
	}
	oD = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(oD)+112))
	if hQ != 0 {
		V = cw
		ea = hQ
		hS = -1
		goto dL
	}
	is = cw
	it = an
	iu = ao
	iv = ap
	iw = hP
	ix = aq
	goto bv
eq:
	im = O
	in = 272
	goto dS
ax:
	hZ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hZ {
		aw = G
		ax = an
		ay = ao
		az = ap
		aA = aq
		goto h
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = h0
	if h0 == 0 {
		i4 = G
		i5 = V
		i6 = an
		i7 = ao
		i8 = ap
		i9 = aq
		goto bm
	}
	aw = G
	ax = an
	ay = ao
	az = ap
	aA = aq
	goto h
by:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = be
	goto ax
dM:
	hX = m.T0[ea].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	if hX != 0 {
		bf = hX
		bg = W
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aS
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ef
	hY = m.Env.PyErr_Occurred(m)
	a = m.M
	if hY == ef {
		goto ax
	}
	oJ = m.G22
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	oL = Fn14278(m, hY, oK)
	a = m.M
	if oL != 0 {
		goto er
	}
	li = G
	lj = V
	lk = an
	ll = ao
	lm = ap
	ln = ef
	lo = 270
	lp = aq
	goto a2
bz:
	*(*int32)(unsafe.Add(a, uint32(ed))) = hW + 1
	ee = ed
	goto bA
dN:
	if hT <= W {
		goto by
	}
	ec = *(*int32)(unsafe.Add(a, uint32(V+16+W<<2)))
	hV = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < hV {
		ee = ec
		goto bA
	}
	ed = ec
	hW = hV
	goto bz
er:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ax
dQ:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h4 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < h4 {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = h4 + 1
es:
	h5 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < h5 {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = h5 + 1
et:
	eg = 3
	eh = b + 208
	h6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h6 {
		cx = eg
		aT = bQ
		cy = eh
		ar = bR
		goto as
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h7
	if h7 != 0 {
		cx = eg
		aT = bQ
		cy = eh
		ar = bR
		goto as
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	cx = eg
	aT = bQ
	cy = eh
	ar = bR
	goto as
dR:
	id = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < id {
		goto bN
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = ie
	if ie != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bN:
	oO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	oP = m.G20
	if oO != oP {
		goto eu
	}
	ig = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ig <= cz {
		goto bO
	}
	if cz <= ig>>1 {
		goto bO
	}
	ih = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ih {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ih + 1
ev:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cz + 1
	oQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(oQ+cz<<2))) = O
	ii = 0
	G = O
	be = ii
	W = bg
	aS = ii
	goto j
bP:
	goto eq
eu:
	oS = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	ij = 0
	cA = m.Env.PyObject_VectorcallMethod(m, oT, b+208, int32(-2147483646), ij)
	a = m.M
	if cA == ij {
		goto bP
	}
	cB = 0
	ik = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ik {
		G = O
		be = cB
		W = bg
		aS = cB
		goto j
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = il
	if il != 0 {
		G = O
		be = 0
		W = bg
		aS = cB
		goto j
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
	G = O
	be = 0
	W = bg
	aS = cB
	goto j
bO:
	ei = 0
	oR = m.Env.PyList_Append(m, d, O)
	a = m.M
	if ei <= oR {
		G = O
		be = ei
		W = bg
		aS = ei
		goto j
	}
	goto bP
dH:
	iq = 274
	cC = m.Env.PyObject_GetIter(m, E)
	a = m.M
	if cC == 0 {
		iy = as
		iz = at
		iA = au
		iB = iq
		iC = av
		goto bu
	}
	oW = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	ir = *(*int32)(unsafe.Add(a, uint32(oW)+112))
	if ir != 0 {
		X = cC
		el = ir
		iE = -1
		goto bo
	}
	is = cC
	it = as
	iu = at
	iv = au
	iw = iq
	ix = av
	goto bv
ew:
	iV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = iV
	iW = P
	iX = X
	iY = as
	iZ = at
	i0 = au
	i1 = iV
	i2 = 275
	i3 = av
	goto bn
ay:
	iL = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < iL {
		aw = H
		ax = as
		ay = at
		az = au
		aA = av
		goto h
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = iM
	if iM != 0 {
		aw = H
		ax = as
		ay = at
		az = au
		aA = av
		goto h
	}
	i4 = H
	i5 = X
	i6 = as
	i7 = at
	i8 = au
	i9 = av
	goto bm
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bh
	goto ay
dB:
	iJ = m.T0[el].(func(*base.Module, int32) int32)(m, X)
	a = m.M
	if iJ != 0 {
		P = iJ
		bi = Y
		goto dD
	}
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eq
	iK = m.Env.PyErr_Occurred(m)
	a = m.M
	if iK == eq {
		goto ay
	}
	o1 = m.G22
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	o3 = Fn14278(m, iK, o2)
	a = m.M
	if o3 != 0 {
		goto ex
	}
	li = H
	lj = X
	lk = as
	ll = at
	lm = au
	ln = eq
	lo = 274
	lp = av
	goto a2
bq:
	*(*int32)(unsafe.Add(a, uint32(eo))) = iI + 1
	ep = eo
	goto br
dC:
	if iF <= Y {
		goto bp
	}
	en = *(*int32)(unsafe.Add(a, uint32(X+16+Y<<2)))
	iH = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < iH {
		ep = en
		goto br
	}
	eo = en
	iI = iH
	goto bq
ex:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
bQ:
	goto ew
bs:
	iU = 0
	o9 = m.Env.PyList_Append(m, d, P)
	a = m.M
	if iU <= o9 {
		H = P
		Y = bi
		bh = iU
		goto i
	}
	goto bQ
dE:
	o7 = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d
	iR = 0
	cF = m.Env.PyObject_VectorcallMethod(m, o8, b+208, int32(-2147483646), iR)
	a = m.M
	if cF == iR {
		goto bQ
	}
	er = 0
	iS = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < iS {
		H = P
		Y = bi
		bh = er
		goto i
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = iT
	if iT != 0 {
		H = P
		Y = bi
		bh = er
		goto i
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
	H = P
	Y = bi
	bh = er
	goto i
dn:
	jd = 278
	cI = m.Env.PyObject_GetIter(m, D)
	a = m.M
	if cI == 0 {
		lc = A
		ld = cG
		le = cH
		lf = B
		lg = jd
		lh = C
		goto a3
	}
	pe = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	je = *(*int32)(unsafe.Add(a, uint32(pe)+112))
	if je == 0 {
		e5 = A
		e6 = cG
		e7 = cH
		e8 = cI
		e9 = B
		fa = jd
		fb = C
		goto af
	}
	jf = -1
	o = cI
	es = je
	goto dp
ey:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = jH
	kg = m.G1
	if bj != 0 {
		goto ez
	}
	kh = 30434
eA:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = kg + kh
	pE = m.G25
	pF = *(*int32)(unsafe.Add(a, uint32(pE)))
	pG = m.Env.PyErr_Format(m, pF, kg+59554, b+112)
	a = m.M
	e4 = eE
	goto ag
eB:
	aY = A
	aZ = bV
	a0 = bm
	a1 = o
	a2 = B
	a3 = 0
	a4 = eJ
	a5 = 281
	a6 = C
	goto e
r:
	jm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jm {
		eZ = A
		e0 = I
		e1 = J
		e2 = B
		e3 = C
		goto ah
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jn
	if jn == 0 {
		k0 = A
		k1 = I
		k2 = J
		k3 = o
		k4 = B
		k5 = C
		goto a7
	}
	ae = d
	br = A
	bs = b
	bt = B
	bu = J
	bv = e
	bw = g
	bx = I
	by = C
	goto g
dr:
	ew = m.T0[es].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ew
	if ew != 0 {
		jo = aU
		y = ew
		goto dt
	}
	jl = m.Env.PyErr_Occurred(m)
	a = m.M
	if jl == 0 {
		goto r
	}
	pi = m.G22
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	pk = Fn14278(m, jl, pj)
	a = m.M
	if pk == 0 {
		goto a4
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
bg:
	*(*int32)(unsafe.Add(a, uint32(ev))) = jk + 1
	cJ = ev
	goto bh
ds:
	if jh <= aU {
		goto r
	}
	eu = *(*int32)(unsafe.Add(a, uint32(o+16+aU<<2)))
	jj = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < jj {
		cJ = eu
		goto bh
	}
	ev = eu
	jk = jj
	goto bg
dv:
	jD = 278
	Q = m.Env.PyObject_GetIter(m, y)
	a = m.M
	if Q == 0 {
		e5 = A
		e6 = I
		e7 = J
		e8 = o
		e9 = B
		fa = jD
		fb = C
		goto af
	}
	jE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < jE {
		goto bR
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = jF
	if jF != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bR:
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eC
	pv = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(pv)+112))
	bj = m.T0[eD].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	if bj == eC {
		jH = eC
		goto eC
	}
	jG = m.T0[eD].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = jG
	if jG != 0 {
		goto eD
	}
	jH = 1
eC:
	jI = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < jI {
		goto bS
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = jJ
	if jJ != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bS:
	eE = 0
	pw = Fn14284(m)
	a = m.M
	if pw == eE {
		goto ey
	}
	e4 = eE
	goto ag
eE:
	cK = *(*int32)(unsafe.Add(a, uint32(y)+16))
	jz = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < jz {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = jz + 1
eF:
	eA = *(*int32)(unsafe.Add(a, uint32(y)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = eA
	jA = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < jA {
		eB = cK
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(eA))) = jA + 1
	eB = cK
	goto bj
bi:
	if bS < 3 {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	po = m.G1
	pp = m.G25
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	pr = m.Env.PyErr_Format(m, pq, po+123429, b+80)
	a = m.M
	goto a4
du:
	jv = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if jv == 2 {
		goto eE
	}
	bS = jv
	goto bi
eG:
	ez = 0
	jw = 278
	if !(ez <= bS) {
		aY = A
		aZ = I
		a0 = J
		a1 = o
		a2 = B
		a3 = 0
		a4 = ez
		a5 = jw
		a6 = C
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bS
	jx = m.G1
	if bS == 1 {
		goto eH
	}
	jy = 30434
eI:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = jx + jy
	ps = m.G25
	pt = *(*int32)(unsafe.Add(a, uint32(ps)))
	pu = m.Env.PyErr_Format(m, pt, jx+59554, b+96)
	a = m.M
	aY = A
	aZ = I
	a0 = J
	a1 = o
	a2 = B
	a3 = 0
	a4 = ez
	a5 = jw
	a6 = C
	goto e
eH:
	jy = 123923
	goto eI
eD:
	px = m.T0[eD].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	py = Fn14283(m, px)
	a = m.M
	if py < 0 {
		e4 = Q
		goto ag
	}
	jK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < jK {
		aB = bj
		goto al
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = jL
	if jL != 0 {
		aB = bj
		goto al
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	aB = bj
	goto al
dz:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bl
	bT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	jR = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < jR {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = jR + 1
eJ:
	jS = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < jS {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = jS + 1
eK:
	eF = 3
	eG = b + 208
	jT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jT {
		aC = bl
		aV = bT
		cL = eF
		cM = eG
		goto ao
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jU
	if jU != 0 {
		aC = bl
		aV = bT
		cL = eF
		cM = eG
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aC = bl
	aV = bT
	cL = eF
	cM = eG
	goto ao
dA:
	j1 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < j1 {
		goto bT
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = j2
	if j2 != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bT:
	j3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j3 {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j3 + 1
eL:
	pB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pC = m.G43
	if pB == pC {
		goto eM
	}
	aD = 0
	cN = -2147483646
	aW = c
	cO = jg
az:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aD
	j8 = 0
	bV = Fn14216(m, aW, cO, cN, j8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bV
	if aD == j8 {
		goto aA
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < j9 {
		goto aA
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ka
	if ka != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aA:
	kb = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < kb {
		goto bU
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = kc
	if kc != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bU:
	kd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = kd
	if bV != 0 {
		goto eN
	}
	p = d
	q = A
	l = b
	i = o
	r = bk
	s = bm
	t = B
	j = 0
	u = e
	v = g
	k = kd
	w = 280
	x = C
	goto a
eM:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j4 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < j4 {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = j4 + 1
eO:
	j5 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < j5 {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = j5 + 1
eP:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bn
	eH = 3
	eI = b + 208
	j6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j6 {
		aD = bU
		cN = eH
		aW = bn
		cO = eI
		goto az
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j7
	if j7 != 0 {
		aD = bU
		cN = eH
		aW = bn
		cO = eI
		goto az
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aD = bU
	cN = eH
	aW = bn
	cO = eI
	goto az
eN:
	ke = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ke {
		goto bV
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = kf
	if kf != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bV:
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eJ
	pD = m.Env.PyObject_SetItem(m, d, bm, bV)
	a = m.M
	if eJ <= pD {
		aU = jo
		I = bV
		J = bm
		goto dq
	}
	goto eB
ez:
	kh = 123923
	goto eA
dc:
	kl = 283
	cR = m.Env.PyObject_GetIter(m, D)
	a = m.M
	if cR == 0 {
		lc = aE
		ld = cP
		le = cQ
		lf = aF
		lg = kl
		lh = aG
		goto a3
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	km = *(*int32)(unsafe.Add(a, uint32(pJ)+112))
	if km == 0 {
		e5 = aE
		e6 = cP
		e7 = cQ
		e8 = cR
		e9 = aF
		fa = kl
		fb = aG
		goto af
	}
	kn = -1
	Z = cR
	eK = km
	goto de
eQ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kN
	kY = m.G1
	if bo != 0 {
		goto eR
	}
	kZ = 30434
eS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kY + kZ
	p6 = m.G25
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	p8 = m.Env.PyErr_Format(m, p7, kY+59554, b+64)
	a = m.M
	bz = eY
	bA = cT
	goto f
q:
	kt = *(*int32)(unsafe.Add(a, uint32(Z)))
	if kt <= 1073741823 {
		goto eT
	}
	ae = d
	br = aE
	bs = b
	bt = aF
	bu = ad
	bv = e
	bw = g
	bx = ac
	by = aG
	goto g
dg:
	eO = m.T0[eK].(func(*base.Module, int32) int32)(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eO
	if eO != 0 {
		z = eO
		kv = aX
		goto di
	}
	ks = m.Env.PyErr_Occurred(m)
	a = m.M
	if ks == 0 {
		goto q
	}
	pN = m.G22
	pO = *(*int32)(unsafe.Add(a, uint32(pN)))
	pP = Fn14278(m, ks, pO)
	a = m.M
	if pP == 0 {
		goto a6
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
a9:
	*(*int32)(unsafe.Add(a, uint32(eN))) = kr + 1
	cS = eN
	goto ba
dh:
	if ko <= aX {
		goto q
	}
	eM = *(*int32)(unsafe.Add(a, uint32(Z+16+aX<<2)))
	kq = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < kq {
		cS = eM
		goto ba
	}
	eN = eM
	kr = kq
	goto a9
eT:
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ku
	if ku != 0 {
		ae = d
		br = aE
		bs = b
		bt = aF
		bu = ad
		bv = e
		bw = g
		bx = ac
		by = aG
		goto g
	}
	k0 = aE
	k1 = ac
	k2 = ad
	k3 = Z
	k4 = aF
	k5 = aG
	goto a7
dk:
	cT = 283
	R = m.Env.PyObject_GetIter(m, z)
	a = m.M
	if R != 0 {
		goto eU
	}
	bz = 0
	bA = cT
	goto f
bc:
	*(*int32)(unsafe.Add(a, uint32(eU))) = kI + 1
	eV = eU
	goto bd
eV:
	eS = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = eS
	kG = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < kG {
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = kG + 1
eW:
	eT = *(*int32)(unsafe.Add(a, uint32(z)+20))
	kH = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741824 <= kH {
		eV = eT
		goto bd
	}
	kI = kH
	eU = eT
	goto bc
bb:
	if bW < 3 {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	pT = m.G1
	pU = m.G25
	pV = *(*int32)(unsafe.Add(a, uint32(pU)))
	pW = m.Env.PyErr_Format(m, pV, pT+123429, b+32)
	a = m.M
	goto a6
dj:
	kC = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if kC == 2 {
		goto eV
	}
	bW = kC
	goto bb
eX:
	eR = 0
	kD = 283
	if bW < eR {
		bz = eR
		bA = kD
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bW
	kE = m.G1
	if bW == 1 {
		goto eY
	}
	kF = 30434
eZ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kE + kF
	pX = m.G25
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	pZ = m.Env.PyErr_Format(m, pY, kE+59554, b+48)
	a = m.M
	bz = eR
	bA = kD
	goto f
eY:
	kF = 123923
	goto eZ
eU:
	kL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < kL {
		goto bW
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = kM
	if kM != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bW:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eW
	p1 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(p1)+112))
	bo = m.T0[eX].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bo
	if bo == eW {
		kN = eW
		goto e0
	}
	bX = m.T0[eX].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	if bX != 0 {
		goto e1
	}
	kN = 1
e0:
	kO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < kO {
		goto bX
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = kP
	if kP != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bX:
	eY = 0
	p2 = Fn14284(m)
	a = m.M
	if p2 == eY {
		goto eQ
	}
	bz = eY
	bA = cT
	goto f
e1:
	p3 = m.T0[eX].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	p4 = Fn14283(m, p3)
	a = m.M
	if !(0 <= p4) {
		k7 = R
		k8 = bX
		k9 = cT
		goto a5
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < kQ {
		bp = bX
		bq = bo
		goto ai
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = kR
	if kR != 0 {
		bp = bX
		bq = bo
		goto ai
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	bp = bX
	bq = bo
	goto ai
eR:
	kZ = 123923
	goto eS
c8:
	lu = 123923
	goto c9
}
