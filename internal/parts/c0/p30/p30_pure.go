//go:build !arm64 && !amd64

package p30

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p29"
	"unsafe"
)

func Fn263(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = cm + 76882
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cm + 24710
	oO = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ce
	}
	fz = cm + 5792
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
	oR = m.Env.PyErr_Format(m, oQ, cm+98279, b)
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
	Fn393(m, oE+76863, 1369, oE+1936)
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
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d1 + 76882
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d1 + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d1 + 24710
	sM = m.G10
	sN = *(*int32)(unsafe.Add(a, uint32(sM)))
	sO = m.Env.PyErr_Format(m, sN, d1+98279, b+128)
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
	c = Fn404(m, co, fL, fM)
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
	oH = Fn529(m, l3, l1+l2<<2, b+176, ea, b+160, l2, d6, oG+76882, ea)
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
	fz = cm + 6863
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
	Fn393(m, n4+76863, nV, n4+1936)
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
	fG = Fn415(m, ef)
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
	f5 = Fn404(m, cs, f2, f3)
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
	fX = Fn415(m, ei)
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
	cU = Fn387(m, sJ)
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
	cT = Fn387(m, sF)
	a = m.M
	if cT != 0 {
		goto cU
	}
	m7 = f
	m8 = 1398
	goto au
cO:
	e = Fn647(m, ah, aM)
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
	ct = Fn387(m, pV)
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
	bk = Fn387(m, p5)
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
	hP = Fn404(m, cw, hN, hO)
	a = m.M
	Fn373(m, es)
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
	hi = Fn541(m, bk, e)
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
	cu = Fn387(m, qd)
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
	X = Fn387(m, qh)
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
	ad = Fn387(m, sx)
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
	ae = Fn404(m, cJ, l5, l6)
	a = m.M
	Fn373(m, eW)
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
	Fn373(m, f)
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
	ss = Fn558(m)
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
	lH = 24710
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = lG + lH
	st = m.G25
	su = *(*int32)(unsafe.Add(a, uint32(st)))
	sv = m.Env.PyErr_Format(m, su, lG+49421, b+112)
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
	so = Fn558(m)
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
	lt = 24710
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ls + lt
	sp = m.G25
	sq = *(*int32)(unsafe.Add(a, uint32(sp)))
	sr = m.Env.PyErr_Format(m, sq, ls+49421, b+64)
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
	bt = Fn571(m, o, r3, 5)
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
	k = Fn399(m, bo, h, iY)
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
	ii = Fn399(m, aj, aP, ih)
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
	bn = Fn649(m, aS, aT)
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
	h = Fn552(m, bn, qV, 1, iF)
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
	bo = Fn399(m, ak, aU, iN)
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
	al = Fn387(m, q5)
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
	am = Fn387(m, q9)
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
	j = Fn404(m, cz, jf, jg)
	a = m.M
	Fn373(m, eB)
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
	i = Fn404(m, cy, i5, i6)
	a = m.M
	Fn373(m, ey)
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
	jj = Fn600(m, h, rd)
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
	aV = Fn577(m, an, bp, jl)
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
	rv = m.Env.PyErr_Format(m, ru, rs+98363, b+80)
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
	jP = 24710
eP:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = jO + jP
	rw = m.G25
	rx = *(*int32)(unsafe.Add(a, uint32(rw)))
	ry = m.Env.PyErr_Format(m, rx, jO+49421, b+96)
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
	jP = 98896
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
	rB = Fn561(m, rA)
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
	bs = Fn577(m, Y, br, kg)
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
	rR = m.Env.PyErr_Format(m, rQ, rO+98363, b+32)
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
	kA = 24710
e2:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kz + kA
	rS = m.G25
	rT = *(*int32)(unsafe.Add(a, uint32(rS)))
	rU = m.Env.PyErr_Format(m, rT, kz+49421, b+48)
	a = m.M
	eP = ky
	eQ = eK
	goto N
e1:
	kA = 98896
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
	rX = Fn561(m, rW)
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
	kP = Fn551(m, bt, r5, eO)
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
	kT = Fn552(m, o, r7, kS, kS)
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
	Z = Fn399(m, aq, aX, k0)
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
	k6 = Fn578(m, k, Z)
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
	bu = Fn571(m, ab, sh, 10)
	a = m.M
	if bu == 0 {
		li = k5
		goto b5
	}
	si = m.G1
	sj = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[27])))
	k8 = 0
	k9 = Fn551(m, bu, sj, k8)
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
	dq = Fn572(m, ab, sl, 10, 1)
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
	dr = Fn552(m, aa, sn, le, le)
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
	lh = Fn578(m, dr, Z)
	a = m.M
	if 0 <= lh {
		k7 = lh
		aa = dr
		ab = dq
		goto e9
	}
	goto fb
dT:
	lt = 98896
	goto dU
dR:
	lH = 98896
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
func Fn725(m *base.Module, l0 int32, l1 int32) int32 {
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
	gq = Fn404(m, bg, gm, gn)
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
	Fn393(m, nG+7017, aD, nG+1936)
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
	gh = Fn415(m, dN)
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
	aw = Fn404(m, sJ, dd, de)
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
	al = Fn387(m, o0)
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
	hg = Fn404(m, bj, he, hf)
	a = m.M
	o4 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn373(m, o4)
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
	g6 = Fn428(m, oY)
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
	hr = Fn415(m, dV)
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
	hx = Fn428(m, pm)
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
	hE = Fn415(m, dW)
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
	e = Fn404(m, pS, cq, cr)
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
	d0 = Fn415(m, dZ)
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
	qF = Fn712(m, b+76)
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
	f = Fn631(m, g, i, eo)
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
	qO = Fn712(m, b+76)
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
	iW = Fn600(m, f, qQ)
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
	eq = Fn577(m, u, ep, 1)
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
	l = Fn399(m, t, f, 1)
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
	rh = Fn558(m)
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
	q4 = m.Env.PyErr_Format(m, q3, q1+98363, b)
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
	jg = 24710
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jf + jg
	q5 = m.G25
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)))
	q7 = m.Env.PyErr_Format(m, q6, jf+49421, b+16)
	a = m.M
	cB = ey
	goto q
d4:
	jg = 98896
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
	ra = Fn561(m, q9)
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
	jD = 24710
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jC + jD
	ri = m.G25
	rj = *(*int32)(unsafe.Add(a, uint32(ri)))
	rk = m.Env.PyErr_Format(m, rj, jC+49421, b+32)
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
	jD = 98896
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
	jN = Fn651(m, h, p)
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
	H = Fn595(m, h, p, cD)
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
	kc = Fn600(m, f, rG)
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
	j2 = Fn715(m, aR, j)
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
	aR = Fn577(m, h, h, eN)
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
	r4 = Fn404(m, bH, kR, kQ)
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
	eV = Fn571(m, h, rO, 5)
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
	bC = Fn595(m, l, f, 1)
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
	km = Fn577(m, h, aU, 1)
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
	kw = Fn551(m, eV, rQ, eW)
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
	bD = Fn552(m, h, rS, kA, kA)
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
	kJ = Fn415(m, eY)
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
	Fn373(m, d)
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
	Fn373(m, c)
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
	bI = Fn387(m, r9)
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
	Fn373(m, K)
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
	Fn373(m, Q)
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
func Fn6418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gn, b, bV, gp, ba, bb, bW, bc, bX, gq, bY, gr, bZ, gs, b0, gt int32
	var b1, bd, gu, aA, gv, gw, gx, aB, b2, b3, aC, b4, be, bf, b5, gy int32
	var b6, gz, b7, aD, c, aE, b8, gA, b9, gB, ca, gC, I, gD, cb, cc int32
	var cd, gE, gF, gG, aF, ce, cf, cg, gH, h, ch, gI, ci, cj, y, gJ int32
	var ck, cl, bg, aG, gK, cm, cn, z, co, cp, cq, aH, gL, A, cr, gM int32
	var aI, bh, cs, ct, cu, cv, ab, J, cw, cx, cy, ac, cz, cA, cB, cC int32
	var cD, cE, cF, cG, cH, bi, ad, gN, bj, s, gO, cI, aJ, cJ, bk, cK int32
	var gP, cL, f, K, gQ, cM, gR, cN, gS, gT, e, cO, gU, bl, gV, ae int32
	var cP, cQ, gW, gX, gY, bm, gZ, g0, cR, cS, g1, g2, g3, af, bn, cT int32
	var cU, cV, cW, g4, bo, g5, ag, cX, cY, g6, g7, g8, bp, ah, cZ, c0 int32
	var c1, c2, c3, g9, c4, ha, c5, hb, c6, c7, c8, c9, hc, bq, hd, ai int32
	var da, db, he, hf, hg, br, hh, p, dc, hi, bs, hj, aj, dd, de, hk int32
	var hl, hm, bt, ak, df, dg, dh, di, dj, dk, dl, dm, hn, ho, bu, dn int32
	var do, dp, hp, dq, hq, dr, hr, hs, i, ds, dt, ht, hu, al, du, bv int32
	var dv, dw, dx, dy, dz, dA, hv, dB, hw, dC, hx, hy, j, bw, dD, hz int32
	var bx, hA, am, dE, dF, hB, hC, hD, by, an, dG, dH, dI, dJ, hE, bz int32
	var hF, ao, dK, dL, hG, hH, hI, bA, dM, dN, ap, dO, dP, dQ, dR, dS int32
	var hJ, dT, hK, dU, hL, dV, dW, hM, bB, hN, aq, dX, dY, hO, hP, hQ int32
	var bC, hR, B, bD, dZ, hS, bE, hT, ar, d0, d1, hU, hV, hW, bF, L int32
	var d2, d3, d4, d5, d6, d7, d8, hX, hY, bG, d9, ea, eb, aK, ec, ed int32
	var ee, aL, ef, eg, eh, ei, ej, ek, C, hZ, el, h0, em, h1, h2, h3 int32
	var t, h4, h5, N, as, en, eo, bH, bI, ep, eq, D, at, aM, aN, er int32
	var O, es, et, eu, ev, ew, h6, h7, ex, h8, h9, ia, ib, P, ey, ez int32
	var eA, eB, ic, eC, id, eD, eE, u, ie, ig, Q, R, eF, eG, bJ, bK int32
	var eH, eI, v, E, aO, aP, eJ, S, eK, eL, eM, eN, eO, eP, eQ, eR int32
	var eS, w, ih, ii, T, U, eT, eU, bL, bM, eV, eW, x, F, aQ, aR int32
	var eX, V, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, bN, bO, bP, k int32
	var l, e8, e9, d, aS, fa, fb, g, aT, fc, fd, au, fe, q, W, X int32
	var Y, Z, ij, ff, ik, il, im, fg, in, io, ip, iq, n, fh, fi, fj int32
	var fk, ir, is, it, iu, iv, bQ, fl, fm, iw, aU, G, fn, aV, ix, aW int32
	var fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, aX, iy, aY int32
	var fB, fC, fD, fE, fF, fG, iz, fH, iA, fI, fJ, fK, fL, fM, fN, o int32
	var av, aZ, fO, fP, a0, fQ, fR, a1, fS, fT, fU, r, bR, iB, fV, fW int32
	var bS, fX, aw, fY, bT, fZ, ax, ay, f0, iC, f1, iD, f2, f3, f4, a2 int32
	var f5, f6, f7, f8, f9, ga, aa, a3, a4, iE, iF, a5, gb, gc, gd, ge int32
	var gf, gg, gh, a6, iG, iH, a7, bU, iI, gi, iJ, H, a8, gj, gk, a9 int32
	var gl, gm, az int32
	var iK int64
	_, _, _, _ = gx, gD, gG, iF
	gn = m.G0
	b = gn - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bV = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gp
	iK = *(*int64)(unsafe.Add(a, uint32(bV)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iK
	if l3 == 0 {
		goto T
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ba < 0 {
		goto j
	}
	if ba == 0 {
		goto T
	}
	switch l2 {
	case 0:
		goto U
	case 1:
		goto V
	case 2:
		goto a1
	default:
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 11728
	gD = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto a3
	}
	cb = I + 5792
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cb
	if l2 < 1 {
		goto a5
	}
	cc = 2
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cc
	if l2 < 1 {
		goto a7
	}
	cd = I + 24710
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cd
	gE = m.G10
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = m.Env.PyErr_Format(m, gF, I+98279, b)
	a = m.M
e:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aF == 0 {
		goto k
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ce {
		goto k
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cf
	if cf != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
k:
	cg = m.G1
	Fn6214(m, cg+11696, 424, cg+2050)
	a = m.M
	az = 0
f:
	m.G0 = b + 112
	return az
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	ch = 0
	if h == ch {
		o = ch
		goto d
	}
	gI = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[45])))
	y = m.Env.X_PyType_Lookup(m, ci, cj)
	a = m.M
	if y == 0 {
		goto a9
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(gJ)+136))
	if ck != 0 {
		goto ba
	}
	cl = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cl {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = cl + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	aG = y
bc:
	gK = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[46])))
	z = m.Env.X_PyType_Lookup(m, cm, cn)
	a = m.M
	if z == 0 {
		goto bd
	}
	co = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+136))
	if cp != 0 {
		goto be
	}
	cq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cq {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cq + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	A = z
	cr = co
bg:
	gM = m.G43
	if cr == gM {
		goto bh
	}
	ab = A
	J = 0
	cw = b + 76
	cx = -2147483648
bi:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	ac = Fn6204(m, ab, cw, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ac
	if J == cy {
		goto l
	}
	cz = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cz {
		goto l
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cA
	if cA != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
l:
	cB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cB {
		goto X
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cC
	if cC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
X:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cD
	if ac == cD {
		goto m
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cE {
		goto Y
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cF
	if cF != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	cG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cG {
		goto Z
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cH
	if cH != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Z:
	bi = b + 76
	ad = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gN = *(*int32)(unsafe.Add(a, uint32(ad)+92))
	bj = gN
bj:
	s = *(*int32)(unsafe.Add(a, uint32(bj)))
	if s == 0 {
		goto bk
	}
	gO = m.G5
	if s != gO {
		goto bl
	}
bk:
	cI = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if cI != 0 {
		bj = cI
		goto bj
	}
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aJ
	cL = aJ
	f = aJ
	K = aJ
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	gQ = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[47])))
	gR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(gR)+72))
	if cN == 0 {
		goto bn
	}
	gS = m.T0[cN].(func(*base.Module, int32, int32) int32)(m, c, cM)
	a = m.M
	e = gS
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	if e != 0 {
		goto bp
	}
	d = 444
a:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aS == 0 {
		g = d
		goto b
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fa {
		g = d
		goto b
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fb
	if fb != 0 {
		g = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	g = d
b:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aT == 0 {
		au = g
		goto g
	}
	fc = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fc {
		au = g
		goto g
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fd
	if fd != 0 {
		au = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	au = g
g:
	fe = m.G1
	Fn6214(m, fe+11696, au, fe+2050)
	a = m.M
	Fn6345(m, ad, b+108, b+100, b+96)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	W = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	X = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	Y = m.Env.PyTuple_FromArray(m, b+72, int32(3))
	a = m.M
	if Y == 0 {
		G = q
		goto n
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ij = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(ij)+64))
	if ff != 0 {
		goto bq
	}
	ik = m.Env.PyObject_Call(m, Z, Y, int32(0))
	a = m.M
	n = ik
aa:
	fh = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fh {
		goto ab
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fi
	if fi != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	fj = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fj {
		goto ac
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fk
	if fk != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ac:
	if n == 0 {
		G = q
		goto n
	}
	ir = m.G31
	if n == ir {
		goto ad
	}
	is = m.G30
	if n == is {
		goto ad
	}
	it = m.G5
	if n != it {
		goto br
	}
ad:
	iu = m.G31
	bQ = base.B2i32(n == iu)
bs:
	fl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fl {
		goto ae
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fm
	if fm != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ae:
	if bQ < 0 {
		G = q
		goto n
	}
	if bQ != 0 {
		goto bt
	}
	iw = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn6238(m, iw, q, W, X)
	a = m.M
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aU
	G = aU
n:
	fn = *(*int32)(unsafe.Add(a, uint32(ad)+92))
	aV = *(*int32)(unsafe.Add(a, uint32(fn)))
	ix = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(fn))) = ix
	aW = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aV == 0 {
		goto o
	}
	fo = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fo {
		goto o
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fp
	if fp != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
o:
	if f == 0 {
		goto p
	}
	fq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fq {
		goto p
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fr
	if fr != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if aW == 0 {
		o = G
		goto d
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fs {
		o = G
		goto d
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ft
	if ft != 0 {
		o = G
		goto d
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	o = G
d:
	av = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aZ
	if o == aZ {
		goto q
	}
	fO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fO {
		goto q
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fP
	if fP != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a0 == 0 {
		goto r
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fQ {
		goto r
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fR
	if fR != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
r:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a1 == 0 {
		goto s
	}
	fS = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fS {
		goto s
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fT
	if fT != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
s:
	fU = *(*int32)(unsafe.Add(a, uint32(av)+92))
	r = *(*int32)(unsafe.Add(a, uint32(fU)))
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(fU))) = bR
	if r == bR {
		goto bu
	}
	iB = m.G5
	if r != iB {
		goto bv
	}
bu:
	if r == 0 {
		goto t
	}
	fV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fV {
		goto t
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fW
	if fW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	fZ = 0
	ax = fZ
	ay = fZ
	f0 = bR
bw:
	Fn6345(m, av, b+104, b+88, b+92)
	a = m.M
	iC = m.G5
	f1 = *(*int32)(unsafe.Add(a, uint32(iC)))
	if 1073741823 < f1 {
		goto bx
	}
	iD = m.G5
	*(*int32)(unsafe.Add(a, uint32(iD))) = f1 + 1
bx:
	f2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f2 {
		goto af
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f3
	if f3 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	f4 = *(*int32)(unsafe.Add(a, uint32(av)+92))
	a2 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f0
	if a2 == 0 {
		goto u
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < f5 {
		goto u
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = f6
	if f6 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
u:
	if ay == 0 {
		goto v
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < f7 {
		goto v
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = f8
	if f8 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
v:
	if ax == 0 {
		goto w
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < f9 {
		goto w
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ga
	if ga != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
w:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+92))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a4 == 0 {
		goto ag
	}
	iE = *(*int32)(unsafe.Add(a, uint32(a4)+20))
	if iE == aa {
		goto ag
	}
	iF = m.Env.PyException_SetTraceback(m, a4, aa)
	a = m.M
ag:
	a5 = *(*int32)(unsafe.Add(a, uint32(av)+88))
	*(*int32)(unsafe.Add(a, uint32(av)+88)) = a4
	if a5 == 0 {
		goto x
	}
	gb = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gb {
		goto x
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gc
	if gc != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
x:
	if a3 == 0 {
		goto y
	}
	gd = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gd {
		goto y
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = ge
	if ge != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
y:
	if aa == 0 {
		goto z
	}
	gf = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gf {
		goto z
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gg
	if gg != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
z:
	gh = m.G1
	Fn6214(m, gh+11696, 443, gh+2050)
	a = m.M
	a6 = 0
A:
	iG = m.G5
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	a7 = a6
	bU = iH
by:
	if 1073741823 < bU {
		H = a7
		goto B
	}
	iI = m.G5
	gi = bU + -1
	*(*int32)(unsafe.Add(a, uint32(iI))) = gi
	if gi != 0 {
		H = a7
		goto B
	}
	iJ = m.G5
	m.Env.X_Py_Dealloc(m, iJ)
	a = m.M
	H = a7
B:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if a8 == 0 {
		goto C
	}
	gj = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gj {
		goto C
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gk
	if gk != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
C:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if a9 == 0 {
		az = H
		goto f
	}
	gl = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gl {
		az = H
		goto f
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gm
	if gm != 0 {
		az = H
		goto f
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	az = H
	goto f
bz:
	gH = m.Env.PyObject_GetAttr(m, c, b9)
	a = m.M
	h = gH
	goto W
h:
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aE
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b8 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b8 + 1
bA:
	gA = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[48])))
	gB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(gB)+72))
	if ca == 0 {
		goto bz
	}
	gC = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, c, b9)
	a = m.M
	h = gC
	goto W
T:
	switch l2 + -1 {
	case 0:
		be = 0
		goto ah
	case 1:
		goto bB
	default:
		goto a2
	}
j:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aB == 0 {
		goto e
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < b2 {
		goto e
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = b3
	if b3 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	goto e
U:
	gq = m.G1
	bY = 0
	gr = Fn6335(m, l3, l1+l2<<2, b+72, b+64, l2, ba, gq+11728, bY)
	a = m.M
	if gr < bY {
		goto j
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bZ != 0 {
		bd = bZ
		goto bC
	}
	gs = m.G5
	b0 = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < b0 {
		goto bD
	}
	gt = m.G5
	*(*int32)(unsafe.Add(a, uint32(gt))) = b0 + 1
bD:
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b1
	bd = b1
bC:
	if l2 != 0 {
		aD = bd
		goto h
	}
	gu = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if gu != 0 {
		aD = bd
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aA + 11728
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aA + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aA + 98896
	gv = m.G10
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = m.Env.PyErr_Format(m, gw, aA+98279, b+32)
	a = m.M
	goto j
V:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	bX = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bX {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = bX + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bc
	goto U
a1:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bW {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = bW + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bb
	goto V
ah:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	b5 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < b5 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = b5 + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bf
	if be != 0 {
		aD = be
		goto h
	}
	gy = m.G5
	b6 = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < b6 {
		goto bH
	}
	gz = m.G5
	*(*int32)(unsafe.Add(a, uint32(gz))) = b6 + 1
bH:
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b7
	aD = b7
	goto h
bB:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < b4 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = b4 + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aC
	be = aC
	goto ah
a3:
	cb = I + 6863
	goto a4
a5:
	cc = 1
	goto a6
a7:
	cd = I + 98896
	goto a8
c:
	e8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e8 {
		d = l
		goto a
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e9
	if e9 != 0 {
		d = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	d = l
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(bO))) = 0
	k = bN
	l = bP
	goto c
ai:
	bn = 444
	cT = Fn6361(m, e, af)
	a = m.M
	if cT < 0 {
		k = e
		l = bn
		goto c
	}
	cU = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cU {
		goto aj
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cV
	if cV != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aj:
	if cT != 0 {
		goto bJ
	}
	cW = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[49])))
	bo = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[50])))
	g5 = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, g4, bo, g5)
	a = m.M
	if ag == 0 {
		goto bK
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cX {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cX + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ag
	ah = ag
bM:
	cZ = Fn6361(m, e, ah)
	a = m.M
	if cZ < 0 {
		k = e
		l = bn
		goto c
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c0 {
		goto ak
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c1
	if c1 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	c2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c2 {
		goto al
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c3
	if c3 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if cZ != 0 {
		goto am
	}
	g9 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[47])))
	ha = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(ha)+72))
	if c5 == 0 {
		goto bN
	}
	hb = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, c, c4)
	a = m.M
	p = hb
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	if p != 0 {
		goto bP
	}
	d = 446
	goto a
an:
	o = h
	goto d
a9:
	g2 = m.G4
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	m.Env.PyErr_SetObject(m, g3, cj)
	a = m.M
	goto an
ba:
	bg = m.T0[ck].(func(*base.Module, int32, int32, int32) int32)(m, y, h, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bg
	if bg == 0 {
		goto an
	}
	aG = bg
	goto bc
m:
	cR = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cR {
		goto ao
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cS
	if cS != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ao:
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	o = g1
	goto d
bd:
	gZ = m.G4
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	m.Env.PyErr_SetObject(m, g0, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	goto m
be:
	aH = m.T0[cp].(func(*base.Module, int32, int32, int32) int32)(m, z, h, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aH
	if aH == 0 {
		goto m
	}
	gL = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	A = aH
	cr = gL
	goto bg
bh:
	aI = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cs {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cs + 1
bQ:
	ct = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ct {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = ct + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aI
	cu = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cu {
		goto ap
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cv
	if cv != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ap:
	ab = aI
	J = bh
	cw = b + 72
	cx = 1
	goto bi
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	cJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cJ {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cJ + 1
bS:
	bk = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cK {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cK + 1
bT:
	gP = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	cL = s
	f = bk
	K = gP
	goto bm
bn:
	gT = m.Env.PyObject_GetAttr(m, c, cM)
	a = m.M
	e = gT
	goto bo
bp:
	cO = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[49])))
	bl = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[51])))
	gV = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, gU, bl, gV)
	a = m.M
	if ae == 0 {
		goto bU
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cP {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cP + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	af = ae
	goto ai
bU:
	cQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cQ == 0 {
		goto aq
	}
	gW = m.G11
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = m.Env.PyErr_GivenExceptionMatches(m, cQ, gX)
	a = m.M
	if gY != 0 {
		goto bW
	}
	bN = e
	bO = b + 100
	bP = 444
	goto D
aq:
	bm = Fn6217(m, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bm
	if bm != 0 {
		af = bm
		goto ai
	}
	k = e
	l = 444
	goto c
bW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aq
ar:
	ih = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ii = m.G43
	if ih == ii {
		goto bX
	}
	x = 0
	F = w
	aQ = -2147483648
	aR = bi
E:
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eX
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	V = Fn6204(m, F, aR, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	if x == eX {
		goto F
	}
	eY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eY {
		goto F
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eZ
	if eZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	e0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < e0 {
		goto as
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = e1
	if e1 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
as:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e2
	if V == e2 {
		goto bY
	}
	e3 = 0
	Fn6248(m, V, e3, e3)
	a = m.M
	e4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < e4 {
		goto at
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = e5
	if e5 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	d = 445
	goto a
bN:
	hh = m.Env.PyObject_GetAttr(m, c, c4)
	a = m.M
	p = hh
	goto bO
am:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c8
	c9 = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[49])))
	bq = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[52])))
	hd = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, hc, bq, hd)
	a = m.M
	if ai == c8 {
		goto bZ
	}
	da = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < da {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = da + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ai
	w = ai
	goto ar
bJ:
	c6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c6 {
		goto au
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c7
	if c7 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto am
bK:
	cY = m.Env.PyErr_Occurred(m)
	a = m.M
	if cY == 0 {
		goto av
	}
	g6 = m.G11
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = m.Env.PyErr_GivenExceptionMatches(m, cY, g7)
	a = m.M
	if g8 != 0 {
		goto b1
	}
	bN = e
	bO = b + 100
	bP = 444
	goto D
av:
	bp = Fn6217(m, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bp
	if bp == 0 {
		k = e
		l = bn
		goto c
	}
	ah = bp
	goto bM
b1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto av
bZ:
	db = m.Env.PyErr_Occurred(m)
	a = m.M
	if db == 0 {
		goto aw
	}
	he = m.G11
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = m.Env.PyErr_GivenExceptionMatches(m, db, hf)
	a = m.M
	if hg != 0 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	d = 445
	goto a
aw:
	br = Fn6217(m, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = br
	if br != 0 {
		w = br
		goto ar
	}
	d = 445
	goto a
b2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aw
bP:
	dc = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[49])))
	bs = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[53])))
	hj = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, hi, bs, hj)
	a = m.M
	if aj == 0 {
		goto b3
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dd {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = dd + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aj
	ak = aj
b5:
	df = Fn6361(m, p, ak)
	a = m.M
	if 0 <= df {
		goto b6
	}
	k = p
	l = 446
	goto c
b3:
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de == 0 {
		goto ax
	}
	hk = m.G11
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = m.Env.PyErr_GivenExceptionMatches(m, de, hl)
	a = m.M
	if hm != 0 {
		goto b7
	}
	bN = p
	bO = b + 96
	bP = 446
	goto D
ax:
	bt = Fn6217(m, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bt
	if bt != 0 {
		ak = bt
		goto b5
	}
	k = p
	l = 446
	goto c
b7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ax
b6:
	dg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dg {
		goto ay
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dh
	if dh != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	di = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < di {
		goto az
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dj
	if dj != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
az:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dk
	if df == dk {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	dl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dl {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dl + 1
b9:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dm
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	bu = m.Env.PyObject_VectorcallMethod(m, ho, b+72, int32(-2147483647), dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bu
	dn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dn {
		goto aA
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = do
	if do != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aA:
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dp
	if bu == dp {
		goto ca
	}
	aK = bu
	ec = b + 96
cb:
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(ec))) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(ad)+92))
	aL = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = cL
	if aL == ed {
		goto G
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ef {
		goto G
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eg
	if eg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
G:
	if f == 0 {
		goto H
	}
	eh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eh {
		goto H
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ei
	if ei != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	if K == 0 {
		goto I
	}
	ej = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ej {
		goto I
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ek
	if ek != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
I:
	C = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if C == 0 {
		goto i
	}
	hZ = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[55])))
	h0 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	em = *(*int32)(unsafe.Add(a, uint32(h0)+64))
	if em != 0 {
		goto cc
	}
	h1 = m.Env.PyObject_Call(m, C, el, int32(0))
	a = m.M
	P = h1
aB:
	ey = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ey {
		goto aC
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ez
	if ez != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aC:
	if P != 0 {
		goto cd
	}
	o = 0
	goto d
aD:
	ie = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ig = m.G43
	if ie == ig {
		goto ce
	}
	v = 0
	E = u
	aO = -2147483648
	aP = bi
J:
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	S = Fn6204(m, E, aP, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = S
	if v == eJ {
		goto K
	}
	eK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eK {
		goto K
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eL
	if eL != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	eM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eM {
		goto aE
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eN
	if eN != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aE:
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eO
	eP = 452
	if S == eO {
		d = eP
		goto a
	}
	eQ = 0
	Fn6248(m, S, eQ, eQ)
	a = m.M
	eR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eR {
		goto aF
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eS
	if eS != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	d = eP
	goto a
i:
	ic = m.G5
	eC = *(*int32)(unsafe.Add(a, uint32(ic)))
	if 1073741823 < eC {
		goto cf
	}
	id = m.G5
	*(*int32)(unsafe.Add(a, uint32(id))) = eC + 1
cf:
	eD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eD {
		a6 = aK
		goto A
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eE
	if eE != 0 {
		a6 = aK
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	a6 = aK
	goto A
cc:
	h6 = m.G1
	h7 = m.Env.Py_EnterRecursiveCall(m, h6+15237)
	a = m.M
	if h7 != 0 {
		goto aG
	}
	ex = m.T0[em].(func(*base.Module, int32, int32, int32) int32)(m, C, el, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ex != 0 {
		P = ex
		goto aB
	}
	h8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h8 != 0 {
		goto aG
	}
	h9 = m.G1
	ia = m.G12
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	m.Env.PyErr_SetString(m, ib, h9+46857)
	a = m.M
aG:
	P = 0
	goto aB
cg:
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[56])))
	t = Fn6203(m, h3)
	a = m.M
	if t != 0 {
		goto ch
	}
	au = 456
	goto g
ci:
	d = 454
	goto a
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
	bD = 453
	if B == 0 {
		d = bD
		goto a
	}
	dZ = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[49])))
	bE = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[53])))
	hT = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, hS, bE, hT)
	a = m.M
	if ar == 0 {
		goto cj
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < d0 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = d0 + 1
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ar
	L = ar
cl:
	d2 = Fn6361(m, B, L)
	a = m.M
	if 0 <= d2 {
		goto cm
	}
	k = L
	l = 453
	goto c
cn:
	hR = m.Env.PyObject_GetAttr(m, c, dT)
	a = m.M
	B = hR
	goto aH
aI:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dV
	dW = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[49])))
	bB = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[52])))
	hN = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, hM, bB, hN)
	a = m.M
	if aq == dV {
		goto co
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dX {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dX + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aq
	u = aq
	goto aD
aJ:
	dO = Fn6361(m, j, ap)
	a = m.M
	if dO < 0 {
		d = bw
		goto a
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dP {
		goto aK
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dQ
	if dQ != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	dR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dR {
		goto aL
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dS
	if dS != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	if dO != 0 {
		goto aI
	}
	hJ = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[47])))
	hK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(hK)+72))
	if dU == 0 {
		goto cn
	}
	hL = m.T0[dU].(func(*base.Module, int32, int32) int32)(m, c, dT)
	a = m.M
	B = hL
	goto aH
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	g = 451
	goto b
aN:
	dG = Fn6361(m, j, an)
	a = m.M
	if dG < 0 {
		d = bw
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dH {
		goto aO
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dI
	if dI != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aO:
	if dG != 0 {
		goto cq
	}
	dJ = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[49])))
	bz = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[50])))
	hF = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, hE, bz, hF)
	a = m.M
	if ao == 0 {
		goto cr
	}
	dK = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dK {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dK + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ao
	ap = ao
	goto aJ
ca:
	d = 447
	goto a
b8:
	hp = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[48])))
	hq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(hq)+72))
	if dr == 0 {
		goto ct
	}
	hr = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, c, dq)
	a = m.M
	i = hr
cu:
	ds = 449
	if i == 0 {
		g = ds
		goto b
	}
	dt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dt {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dt + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD
	ht = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	al = m.Env.PyObject_VectorcallMethod(m, hu, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	du = *(*int32)(unsafe.Add(a, uint32(i)))
	if du < 1073741824 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
L:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dy
	if al == dy {
		g = ds
		goto b
	}
	dz = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dz {
		goto aP
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dA
	if dA != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aP:
	hv = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[47])))
	hw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(hw)+72))
	if dC == 0 {
		goto cx
	}
	hx = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, c, dB)
	a = m.M
	j = hx
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	bw = 451
	if j == 0 {
		d = bw
		goto a
	}
	dD = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[49])))
	bx = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[51])))
	hA = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, hz, bx, hA)
	a = m.M
	if am == 0 {
		goto cz
	}
	dE = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dE {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dE + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = am
	an = am
	goto aN
ct:
	hs = m.Env.PyObject_GetAttr(m, c, dq)
	a = m.M
	i = hs
	goto cu
cw:
	bv = du + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bv
	if bv == 0 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dw = bv
cC:
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dx
	if dx != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto L
cB:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dv {
		goto L
	}
	dw = dv
	goto cC
cx:
	hy = m.Env.PyObject_GetAttr(m, c, dB)
	a = m.M
	j = hy
	goto cy
cz:
	dF = m.Env.PyErr_Occurred(m)
	a = m.M
	if dF == 0 {
		goto cD
	}
	hB = m.G11
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	hD = m.Env.PyErr_GivenExceptionMatches(m, dF, hC)
	a = m.M
	if hD == 0 {
		goto aM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cD:
	by = Fn6217(m, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = by
	if by != 0 {
		an = by
		goto aN
	}
	g = 451
	goto b
cq:
	dM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dM {
		goto aQ
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dN
	if dN != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	goto aI
cr:
	dL = m.Env.PyErr_Occurred(m)
	a = m.M
	if dL == 0 {
		goto cE
	}
	hG = m.G11
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = m.Env.PyErr_GivenExceptionMatches(m, dL, hH)
	a = m.M
	if hI == 0 {
		goto aM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cE:
	bA = Fn6217(m, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bA
	if bA != 0 {
		ap = bA
		goto aJ
	}
	g = 451
	goto b
co:
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == 0 {
		goto aR
	}
	hO = m.G11
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = m.Env.PyErr_GivenExceptionMatches(m, dY, hP)
	a = m.M
	if hQ != 0 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	d = 452
	goto a
aR:
	bC = Fn6217(m, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bC
	if bC != 0 {
		u = bC
		goto aD
	}
	d = 452
	goto a
cF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aR
cj:
	d1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d1 == 0 {
		goto aS
	}
	hU = m.G11
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	hW = m.Env.PyErr_GivenExceptionMatches(m, d1, hV)
	a = m.M
	if hW != 0 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	d = bD
	goto a
aS:
	bF = Fn6217(m, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bF
	if bF == 0 {
		d = bD
		goto a
	}
	L = bF
	goto cl
cG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aS
cm:
	d3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d3 {
		goto aT
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d4
	if d4 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aT:
	d5 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d5 {
		goto aU
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d6
	if d6 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aU:
	if d2 == 0 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	d7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d7 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d7 + 1
cH:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d8
	hX = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	bG = m.Env.PyObject_VectorcallMethod(m, hY, b+72, int32(-2147483647), d8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bG
	d9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d9 {
		goto aV
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ea
	if ea != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aV:
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eb
	if bG == eb {
		goto ci
	}
	aK = bG
	ec = b + 108
	goto cb
ch:
	h4 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	h5 = m.G43
	if h4 == h5 {
		goto cI
	}
	D = t
	at = 0
	aM = -2147483648
	aN = bi
M:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = at
	O = Fn6204(m, D, aN, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	Fn6185(m, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = er
	es = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < es {
		goto aW
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = et
	if et != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if O != 0 {
		goto cJ
	}
	g = 456
	goto b
cI:
	N = *(*int32)(unsafe.Add(a, uint32(t)+8))
	as = *(*int32)(unsafe.Add(a, uint32(t)+12))
	en = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < en {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = en + 1
cK:
	eo = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eo {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = eo + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N
	bH = 1
	bI = b + 72
	ep = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ep {
		D = N
		at = as
		aM = bH
		aN = bI
		goto M
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eq
	if eq != 0 {
		D = N
		at = as
		aM = bH
		aN = bI
		goto M
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	D = N
	at = as
	aM = bH
	aN = bI
	goto M
cJ:
	eu = 0
	Fn6248(m, O, eu, eu)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ev {
		goto aX
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ew
	if ew != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	d = 456
	goto a
cd:
	eA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eA {
		goto i
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eB
	if eB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto i
ce:
	Q = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(u)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eF {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = eF + 1
cM:
	eG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eG {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = eG + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	bJ = 1
	bK = b + 72
	eH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eH {
		v = Q
		E = R
		aO = bJ
		aP = bK
		goto J
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eI
	if eI != 0 {
		v = Q
		E = R
		aO = bJ
		aP = bK
		goto J
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	v = Q
	E = R
	aO = bJ
	aP = bK
	goto J
bX:
	T = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	U = *(*int32)(unsafe.Add(a, uint32(w)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eT {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = eT + 1
cO:
	eU = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eU {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = eU + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	bL = 1
	bM = b + 72
	eV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eV {
		x = T
		F = U
		aQ = bL
		aR = bM
		goto E
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eW
	if eW != 0 {
		x = T
		F = U
		aQ = bL
		aR = bM
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	x = T
	F = U
	aQ = bL
	aR = bM
	goto E
bY:
	e6 = 445
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if e7 == 0 {
		d = e6
		goto a
	}
	k = e7
	l = e6
	goto c
bt:
	if q == 0 {
		goto N
	}
	fu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fu {
		goto N
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fv
	if fv != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
N:
	if W == 0 {
		goto O
	}
	fw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fw {
		goto O
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fx
	if fx != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
O:
	if X == 0 {
		goto P
	}
	fy = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fy {
		goto P
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fz
	if fz != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
P:
	fA = *(*int32)(unsafe.Add(a, uint32(ad)+92))
	aX = *(*int32)(unsafe.Add(a, uint32(fA)))
	iy = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(fA))) = iy
	aY = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aX == 0 {
		goto Q
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fB {
		goto Q
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fC
	if fC != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
Q:
	if f == 0 {
		goto R
	}
	fD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fD {
		goto R
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fE
	if fE != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	if aY == 0 {
		goto S
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fF {
		goto S
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fG
	if fG != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
S:
	iz = m.G5
	fH = *(*int32)(unsafe.Add(a, uint32(iz)))
	if 1073741823 < fH {
		goto cQ
	}
	iA = m.G5
	*(*int32)(unsafe.Add(a, uint32(iA))) = fH + 1
cQ:
	fI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fI {
		goto aY
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fJ
	if fJ != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aY:
	fK = m.G5
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < fL {
		H = fK
		goto B
	}
	fM = m.G5
	fN = fL + 1
	*(*int32)(unsafe.Add(a, uint32(fM))) = fN
	a7 = fM
	bU = fN
	goto by
bq:
	il = m.G1
	im = m.Env.Py_EnterRecursiveCall(m, il+15237)
	a = m.M
	if im != 0 {
		goto aZ
	}
	fg = m.T0[ff].(func(*base.Module, int32, int32, int32) int32)(m, Z, Y, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fg != 0 {
		n = fg
		goto aa
	}
	in = m.Env.PyErr_Occurred(m)
	a = m.M
	if in != 0 {
		goto aZ
	}
	io = m.G1
	ip = m.G12
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	m.Env.PyErr_SetString(m, iq, io+46857)
	a = m.M
aZ:
	n = 0
	goto aa
br:
	iv = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	bQ = iv
	goto bs
bv:
	bS = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < fX {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = fX + 1
cR:
	aw = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if aw != 0 {
		goto cS
	}
	bT = 0
a0:
	ax = bT
	ay = bS
	f0 = r
	goto bw
cS:
	fY = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fY {
		bT = aw
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = fY + 1
	bT = aw
	goto a0
}
func Fn6646(m *base.Module, l0 int32) int32 {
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
	dq = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[58])))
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
	*(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[58]))) = l0
	bS = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[59]))) = bS
	cd = 0
	if bS != 0 {
		goto ba
	}
	e = cd
	f = 1
a:
	q6 = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[58])))
	if jW == 0 {
		goto bb
	}
	q7 = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[59])))
	if e^1|base.B2i32(q8 == 0) != 0 {
		cc = jW
		goto bc
	}
	do = m.G1
	Fn6668(m, do+22761, f, do+1487)
	a = m.M
	jX = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[58])))
	if jX == 0 {
		goto f
	}
	cc = jX
bc:
	q9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[58]))) = 0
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
	rf = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[58])))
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
	m.Env.PyErr_SetString(m, j5, j3+95430)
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
	dv = m.Env.PyImport_AddModuleRef(m, du+20492)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[60]))) = dv
	if dv == 0 {
		e = cd
		f = 1
		goto a
	}
	dw = m.G1
	dx = m.Env.PyImport_AddModuleRef(m, dw+64981)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[61]))) = dx
	if dx == 0 {
		e = cd
		f = 1
		goto a
	}
	dy = 0
	ce = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[58])))
	j7 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[60])))
	j8 = m.Env.PyObject_SetAttrString(m, j6, ce+83040, j7)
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
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cg + 22766
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cg + 50801
	dA = c + 48
	ka = m.Env.PyOS_snprintf(m, dA, int32(200), cg+74492, c+dz)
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
	*(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[62]))) = dD
	if dD == 0 {
		e = dC
		f = 1
		goto a
	}
	dE = 0
	dF = m.G1
	dG = m.Env.PyBytes_FromStringAndSize(m, dF+98896, dE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[63]))) = dG
	if dG == 0 {
		e = dE
		f = 1
		goto a
	}
	dH = 0
	dI = m.G1
	dJ = m.Env.PyUnicode_FromStringAndSize(m, dI+98896, dH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[64]))) = dJ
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
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(kd+443680+cj))))
	aO = dL
	bT = ke | 65280
	ax = cj + 1
bi:
	if bT&1 == 0 {
		goto bj
	}
	kf = m.G1
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(kf+443680+ax))))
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
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(kk+443072+bX))))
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
	dO = kh + 443680 + ax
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
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(ki+443680+ax+2))))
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
	m.Env.PyErr_SetString(m, q5, q3+73750)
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
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(dW+443600+b0+80))))
	dY = m.Env.PyBytes_FromStringAndSize(m, bc+cr, dX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dW+825028+b0+788))) = dY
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
	*(*int32)(unsafe.Add(a, uint32(kn+825028+bX+188))) = bZ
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
	kp = *(*int32)(unsafe.Add(a, uint32(ko+825028+cu)))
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
	*(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[65]))) = d5
	if d5 == be {
		e = be
		f = cv
		goto a
	}
	ks = m.G1
	d6 = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[66]))) = d6
	if d6 == 0 {
		e = be
		f = cv
		goto a
	}
	d7 = 1
	kt = m.G1
	d8 = m.Env.PyLong_FromLong(m, d7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[67]))) = d8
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
	bf = m.Env.PyUnicode_FromStringAndSize(m, ku+89535, int32(9))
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
	*(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[68]))) = ec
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
	ei = Fn6647(m, 0, eh+717040, bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[69]))) = ei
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
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[69])))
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
	*(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[68]))) = ef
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
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[70])))
	if kF == 0 {
		goto bB
	}
	cw = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[58])))
	kH = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[71])))
	kI = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[72])))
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
	kL = m.Env.PyDict_GetItemString(m, cx, kK+22766)
	a = m.M
	if kL != 0 {
		goto bC
	}
	em = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[58])))
	kN = m.Env.PyDict_SetItemString(m, cx, em+22766, kM)
	a = m.M
	if kN < 0 {
		goto e
	}
bC:
	kO = Fn6648(m)
	a = m.M
	if kO < 0 {
		goto e
	}
	kP = Fn6649(m)
	a = m.M
	if kP < 0 {
		goto e
	}
	kQ = Fn6650(m)
	a = m.M
	if kQ < 0 {
		goto e
	}
	kR = Fn6651(m)
	a = m.M
	if kR < 0 {
		goto e
	}
	kS = Fn6652(m)
	a = m.M
	if kS < 0 {
		goto e
	}
	aa = 1
	kT = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[73])))
	b1 = 0
	aP = Fn6653(m, kU, b1, b1, b1, b1)
	a = m.M
	if aP == 0 {
		e = aa
		f = 3
		goto a
	}
	en = 0
	eo = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[59])))
	kW = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[73])))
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
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[74])))
	aQ = Fn6653(m, kZ, bi, bi, bi, bi)
	a = m.M
	if aQ == 0 {
		e = aa
		f = 4
		goto a
	}
	es = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[59])))
	k1 = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[74])))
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
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[75])))
	aR = Fn6653(m, k4, bj, bj, bj, bj)
	a = m.M
	if aR == 0 {
		e = aa
		f = 5
		goto a
	}
	ew = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[59])))
	k6 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[75])))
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
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[76])))
	aT = Fn6653(m, k9, aS, aS, aS, aS)
	a = m.M
	if aT == 0 {
		e = aa
		f = 6
		goto a
	}
	eA = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[59])))
	lb = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[77])))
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
	ld = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ld
	le = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[79])))
	eE = 1
	lf = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[80])))
	ay = Fn6653(m, le, c+48, eE, lf, eE)
	a = m.M
	if ay == 0 {
		e = 1
		f = 7
		goto a
	}
	eF = 7
	lg = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[78])))
	aU = Fn6654(m, ay, eG)
	a = m.M
	if aU == 0 {
		au = eF
		av = ay
		aw = aS
		goto g
	}
	eH = 0
	lh = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[59])))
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
	lk = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = lk
	ll = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ll
	cA = 0
	lm = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[76])))
	H = Fn6653(m, lm, c+48, 2, cA, cA)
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
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[82])))
	b2 = 10
	eO = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[81])))
	aV = Fn6654(m, H, eO)
	a = m.M
	if aV == 0 {
		au = b2
		av = H
		aw = cA
		goto g
	}
	eP = 0
	ln = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[59])))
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
	aW = Fn6654(m, H, eN)
	a = m.M
	if aW == 0 {
		dj = b2
		dk = H
		goto n
	}
	eS = 0
	lq = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[59])))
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
	rg = *(*int64)(unsafe.Add(a, uint32(cB)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = rg
	lt = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[78])))
	lu = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[84])))
	I = Fn6653(m, lt, c+48, 2, lu, 1)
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
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[85])))
	b3 = 13
	eZ = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[83])))
	aX = Fn6654(m, I, eZ)
	a = m.M
	if aX == 0 {
		dj = b3
		dk = I
		goto n
	}
	e0 = 0
	lv = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[59])))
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
	aY = Fn6654(m, I, eY)
	a = m.M
	if aY == 0 {
		dj = b3
		dk = I
		goto n
	}
	e3 = 0
	ly = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[59])))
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
	lB = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = lB
	rh = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = rh
	lC = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = lC
	lD = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = lD
	lE = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = lE
	lF = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = lF
	lG = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = lG
	lH = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = lH
	lI = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = lI
	lJ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = lJ
	aZ = Fn6655(m, c+48, 11)
	a = m.M
	if aZ == 0 {
		e = 1
		f = 17
		goto a
	}
	bk = 0
	e8 = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[59])))
	lL = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[93])))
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
	lO = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[81])))
	ab = Fn6656(m, lO)
	a = m.M
	if ab == 0 {
		e = 1
		f = 26
		goto a
	}
	cC = 26
	lP = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[73])))
	ac = Fn6656(m, lQ)
	a = m.M
	if ac == 0 {
		au = cC
		av = ab
		aw = bk
		goto g
	}
	lR = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[94])))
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
	A = Fn6657(m, w)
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
	K = Fn6658(m, A)
	a = m.M
	if K == cD {
		n = bl
		o = A
		p = cD
		q = w
		goto c
	}
	cE = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[90])))
	lV = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[95])))
	lW = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[96])))
	O = Fn6659(m, K, A, fo, fo, lV, lW)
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
	lY = m.Env.PyDict_SetItemString(m, O, lX+83216, w)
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
	l1 = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[90])))
	aA = Fn6660(m, K, l1, A, O)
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
	l3 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[59])))
	l4 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[90])))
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
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[81])))
	ad = Fn6656(m, l7)
	a = m.M
	if ad == 0 {
		e = 1
		f = 33
		goto a
	}
	b4 = 0
	cF = 33
	l8 = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[73])))
	ae = Fn6656(m, l9)
	a = m.M
	if ae == b4 {
		au = cF
		av = ad
		aw = b4
		goto g
	}
	ma = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[97])))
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
	B = Fn6657(m, x)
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
	gf = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[92])))
	mw = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[95])))
	mx = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[98])))
	Q = Fn6659(m, N, C, gf, gf, mw, mx)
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
	L = Fn6658(m, B)
	a = m.M
	if L == cG {
		df = bm
		dg = B
		dh = cG
		di = x
		goto o
	}
	cH = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[91])))
	me = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[95])))
	mf = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[99])))
	P = Fn6659(m, L, B, fN, fN, me, mf)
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
	mh = m.Env.PyDict_SetItemString(m, P, mg+83216, x)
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
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[91])))
	aC = Fn6660(m, L, mj, B, P)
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
	ml = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[59])))
	mm = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[91])))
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
	mp = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[81])))
	af = Fn6656(m, mp)
	a = m.M
	if af == 0 {
		e = 1
		f = 40
		goto a
	}
	b5 = 0
	f1 = 41
	mq = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[78])))
	ag = Fn6656(m, mr)
	a = m.M
	if ag == b5 {
		au = f1
		av = af
		aw = b5
		goto g
	}
	ms = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[92])))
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
	C = Fn6657(m, y)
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
	N = Fn6658(m, C)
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
	mz = m.Env.PyDict_SetItemString(m, Q, my+83216, y)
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
	mB = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[92])))
	aE = Fn6660(m, N, mB, C, Q)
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
	mD = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[59])))
	mE = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[92])))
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
	mG = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[59])))
	mH = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[100])))
	mI = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[65])))
	mJ = m.Env.PyDict_SetItem(m, mG, mH, mI)
	a = m.M
	if !(0 <= mJ) {
		e = 1
		f = 45
		goto a
	}
	cO = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[59])))
	mL = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[101])))
	mM = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[67])))
	mN = m.Env.PyDict_SetItem(m, mK, mL, mM)
	a = m.M
	if !(0 <= mN) {
		e = 1
		f = 46
		goto a
	}
	mO = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[78])))
	ah = Fn6656(m, mP)
	a = m.M
	if ah == 0 {
		goto aq
	}
	mQ = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[102])))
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
	mV = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[71])))
	bo = Fn6656(m, mV)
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
	mW = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = mW
	mX = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[103])))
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
	mY = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[59])))
	mZ = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[86])))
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
	m1 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[104])))
	m2 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[95])))
	m3 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[59])))
	m4 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[105])))
	aF = Fn6661(m, bp+716720, gO, m1, m2, m3, m4)
	a = m.M
	if aF == 0 {
		e = 1
		f = 52
		goto a
	}
	m5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	gP = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[59])))
	m7 = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[104])))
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
	m9 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[106])))
	na = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[95])))
	nb = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[59])))
	nc = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[107])))
	aG = Fn6661(m, bq+716736, gT, m9, na, nb, nc)
	a = m.M
	if aG == 0 {
		e = 1
		f = 58
		goto a
	}
	nd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aG)
	a = m.M
	gU = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[59])))
	nf = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[106])))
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
	nh = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[87])))
	ni = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[95])))
	nj = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[59])))
	nk = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[108])))
	G = Fn6661(m, br+716752, cP, nh, ni, nj, nk)
	a = m.M
	if G == 0 {
		e = 1
		f = 65
		goto a
	}
	nl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	nm = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[109])))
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
	np = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[86])))
	g0 = Fn6656(m, np)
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
	*(*int32)(unsafe.Add(a, uint32(G)+72)) = nr + 3759
	g1 = 0
	g2 = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[59])))
	nt = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[87])))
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
	nv = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[88])))
	nw = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[95])))
	nx = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[59])))
	ny = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[110])))
	aH = Fn6661(m, bs+716768, g5, nv, nw, nx, ny)
	a = m.M
	if aH == 0 {
		e = 1
		f = 82
		goto a
	}
	nz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aH)
	a = m.M
	g6 = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[59])))
	nB = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[88])))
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
	nE = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[75])))
	ai = Fn6656(m, nE)
	a = m.M
	if ai == 0 {
		goto aA
	}
	nF = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[111])))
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
	a2 = Fn6663(m, a1, c+52, -2147483648)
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
	nJ = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[59])))
	nK = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[112])))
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
	nM = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[62])))
	hm = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[89])))
	nN = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[95])))
	nO = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[113])))
	b = Fn6659(m, cR, nM, hm, hm, nN, nO)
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
	nP = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[114])))
	nQ = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[95])))
	nR = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[59])))
	nS = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[115])))
	aj = Fn6661(m, bt+716784, 1, nP, nQ, nR, nS)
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
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[116])))
	nX = Fn6664(m, b, nW, aj)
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
	nY = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[117])))
	nZ = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[95])))
	n0 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[59])))
	n1 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[118])))
	ak = Fn6661(m, bu+716800, cS, nY, nZ, n0, n1)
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
	ht = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[119])))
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
	n8 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[120])))
	n9 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[95])))
	oa = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[59])))
	ob = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[121])))
	al = Fn6661(m, bv+716816, cT, n8, n9, oa, ob)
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
	hz = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[122])))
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
	oi = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[123])))
	oj = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[95])))
	ok = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[59])))
	ol = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[124])))
	am = Fn6661(m, bw+716832, cU, oi, oj, ok, ol)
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
	hF = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[125])))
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
	os = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[126])))
	ot = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[95])))
	ou = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[59])))
	ov = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[127])))
	an = Fn6661(m, bx+716848, cV, os, ot, ou, ov)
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
	hL = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[128])))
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
	oC = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[129])))
	oD = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[95])))
	oE = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[59])))
	oF = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[130])))
	R = Fn6661(m, by+716864, cW, oC, oD, oE, oF)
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
	cX = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[131])))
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
	hS = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[132])))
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
	oN = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[133])))
	oO = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[95])))
	oP = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[59])))
	oQ = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[134])))
	a3 = Fn6661(m, bz+716880, cY, oN, oO, oP, oQ)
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
	oT = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[135])))
	aI = Fn6663(m, oT, c+52, -2147483647)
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
	h0 = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[136])))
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
	oZ = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[137])))
	o0 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[95])))
	o1 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[59])))
	o2 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[138])))
	a4 = Fn6661(m, bA+716896, c0, oZ, o0, o1, o2)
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
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[135])))
	aJ = Fn6663(m, o5, c+52, -2147483647)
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
	h8 = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[139])))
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
	pb = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[140])))
	pc = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[95])))
	pd = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[59])))
	pe = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[141])))
	a5 = Fn6661(m, bB+716912, c2, pb, pc, pd, pe)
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
	ph = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[135])))
	aK = Fn6663(m, ph, c+52, -2147483647)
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
	ih = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[142])))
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
	pn = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[143])))
	po = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[95])))
	pp = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[59])))
	pq = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[144])))
	ao = Fn6661(m, bC+716928, c4, pn, po, pp, pq)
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
	in = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[145])))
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
	px = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[146])))
	py = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[95])))
	pz = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[59])))
	pA = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[147])))
	ap = Fn6661(m, bD+716944, c5, px, py, pz, pA)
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
	it = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[148])))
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
	pH = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[149])))
	pI = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[95])))
	pJ = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[59])))
	pK = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[150])))
	aq = Fn6661(m, bE+716960, c6, pH, pI, pJ, pK)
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
	iz = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[151])))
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
	pR = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[152])))
	pS = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[95])))
	pT = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[59])))
	pU = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[153])))
	E = Fn6661(m, bF+716976, c7, pR, pS, pT, pU)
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
	pX = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[109])))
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
	*(*int32)(unsafe.Add(a, uint32(E)+72)) = pZ + 3760
	p0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p1 = m.G9
	p2 = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[154])))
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
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[139])))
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
	p9 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[155])))
	qa = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[95])))
	qb = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[59])))
	qc = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[156])))
	T = Fn6661(m, bG+716992, iM, p9, qa, qb, qc)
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
	iN = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[157])))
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
	qj = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[158])))
	qk = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[95])))
	ql = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[59])))
	qm = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[159])))
	F = Fn6661(m, bI+717008, da, qj, qk, ql, qm)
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
	qp = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[109])))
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
	*(*int32)(unsafe.Add(a, uint32(F)+72)) = qr + 3761
	qs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qt = m.G9
	qu = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[160])))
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
	qx = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[161])))
	qy = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[95])))
	qz = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[59])))
	qA = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[162])))
	ar = Fn6661(m, bJ+717024, dd, qx, qy, qz, qA)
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
	i0 = *(*int32)(unsafe.Add(a, uint32(qE)+uint32(_consts[163])))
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
	qH = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[62])))
	qI = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[89])))
	qJ = m.G8
	as = Fn6660(m, qJ, qI, qH, b)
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
	Fn6667(m, d, as)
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
	qL = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[59])))
	qM = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[89])))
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
	qP = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[77])))
	at = Fn6656(m, qP)
	a = m.M
	if at == 0 {
		goto a0
	}
	qQ = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[164])))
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
	qV = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[89])))
	aL = Fn6656(m, qV)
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
	qX = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[90])))
	a6 = Fn6656(m, qX)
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
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[91])))
	bK = Fn6656(m, qZ)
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
	b8 = Fn6663(m, U, c+48|4, -2147483645)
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
	q0 = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[59])))
	q1 = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[165])))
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
	m.Env.PyErr_SetString(m, rd, rb+22761)
	a = m.M
	goto f
bd:
	j0 = 0
	goto be
}
func Fn8500(m *base.Module, l0 int32) int32 {
	a := m.M
	var kw, c, kx, dz, ky, kz, kA, dA, dB, bZ, cU, dC, dD, dE, dF, dG int32
	var dH, cV, kB, kC, kD, kE, cW, dI, cX, dJ, kF, dK, cY, kG, dL, kH int32
	var dM, dN, dO, dP, dQ, dR, dS, cZ, x, a9, dT, dU, c0, kI, kJ, aM int32
	var b0, aj, kK, kL, dV, dW, kM, dX, dY, c1, ba, kN, kO, c2, b1, c3 int32
	var c4, b2, b3, c5, c6, b4, c7, kP, kQ, dZ, d0, b5, kR, b6, d1, d2 int32
	var kS, d3, d4, c8, b7, d5, d6, d7, c9, da, d8, d9, ea, eb, ec, db int32
	var ed, kT, kU, kV, ee, bb, kW, ef, dc, kX, eg, kY, eh, kZ, k0, ei int32
	var bc, ej, ek, el, em, k1, k2, en, k3, k4, dd, k5, eo, k6, k7, k8 int32
	var de, k9, la, lb, lc, df, ld, le, ep, lf, lg, lh, li, lj, lk, ll int32
	var lm, ln, eq, aN, er, es, lo, lp, lq, et, eu, b8, lr, ls, aO, ev int32
	var lt, lu, lv, ew, ex, ey, lw, ez, lx, ak, eA, ly, eB, aP, eC, lz int32
	var lA, lB, eD, eE, eF, eG, eH, lC, eI, lD, al, eJ, lE, lF, aQ, eK int32
	var eL, lG, lH, lI, eM, eN, eO, eP, eQ, lJ, C, lK, am, eR, lL, eS int32
	var aR, eT, lM, lN, lO, eU, eV, eW, eX, dg, lP, lQ, lR, aS, eY, eZ int32
	var lS, lT, lU, e0, e1, lV, lW, N, lX, e2, lY, e3, lZ, l1, aT, bd int32
	var e4, e5, e6, l2, l3, aU, e7, e8, e9, fa, l4, l5, l6, fb, fc, be int32
	var l7, l8, l9, ma, an, mb, fd, fe, mc, md, me, ff, fg, dh, b9, mf int32
	var fh, mg, mh, g, fi, bf, mi, mj, mk, ml, O, mm, mn, mo, mp, fj int32
	var mq, mr, fk, fl, fm, fn, fo, bg, ms, mt, mu, mv, P, mw, mx, my int32
	var mz, fp, mA, mB, fq, fr, fs, ft, fu, bh, mC, mD, mE, mF, Q, mG int32
	var mH, mI, mJ, fv, mK, mL, fw, fx, fy, fz, fA, bi, mM, mN, mO, mP int32
	var R, mQ, mR, mS, mT, fB, mU, mV, fC, fD, fE, fF, fG, bj, mW, mX int32
	var mY, mZ, S, m0, m1, m2, m3, fH, m4, m5, fI, fJ, fK, fL, fM, m6 int32
	var m7, fN, ca, m8, ao, m9, fO, fP, na, nb, nc, fQ, fR, fS, fT, bk int32
	var nd, ne, nf, ng, ap, nh, fU, fV, ni, nj, nk, fW, fX, bl, nl, nm int32
	var nn, no, aq, np, cb, fY, nq, nr, ns, fZ, f0, nt, nu, aV, f1, v int32
	var f2, f3, f4, t, f5, f6, u, f7, nv, nw, T, nx, f8, ny, f9, nz int32
	var nA, s, ga, gb, gc, di, gd, nB, nC, b, ge, nD, nE, gf, gg, nF int32
	var nG, nH, gh, nI, nJ, nK, nL, gi, gj, gk, nM, nN, gl, gm, gn, nO int32
	var nP, gp, gq, gr, nQ, nR, gs, gt, gu, nS, nT, gv, gw, gx, nU, nV int32
	var gy, gz, gA, nW, nX, gB, gC, gD, nY, nZ, n0, gE, n1, n2, n3, n4 int32
	var gF, gG, gH, n5, n6, n7, gI, n8, n9, oa, ob, gJ, gK, gL, oc, od int32
	var oe, gM, of, og, oh, oi, gN, dj, gO, gP, bm, oj, ok, ol, om, U int32
	var on, oo, op, oq, gQ, or, os, gR, gS, gT, gU, gV, bn, ot, ou, ov int32
	var ow, V, ox, oy, oz, oA, gW, oB, oC, gX, gY, gZ, g0, g1, bo, oD int32
	var oE, oF, oG, W, oH, oI, oJ, oK, g2, oL, oM, g3, g4, g5, g6, bp int32
	var cc, oN, oO, X, oP, g7, oQ, g8, oR, oS, ar, g9, ha, bq, oT, oU int32
	var oV, oW, aW, oX, hb, as, hc, hd, he, hf, oY, oZ, o0, hg, o1, o2 int32
	var hh, hi, hj, hk, br, cd, o3, o4, Y, o5, hl, o6, hm, o7, o8, at int32
	var hn, ho, bs, o9, pa, pb, pc, aX, pd, hp, au, hq, hr, hs, ht, pe int32
	var pf, pg, hu, ph, pi, hv, hw, hx, hy, bt, ce, pj, pk, Z, pl, hz int32
	var pm, hA, pn, po, av, hB, hC, bu, pp, pq, pr, ps, aY, pt, hD, aw int32
	var hE, hF, hG, hH, pu, pv, pw, hI, px, py, hJ, hK, hL, hM, bv, cf int32
	var pz, pA, aa, pB, hN, pC, hO, pD, pE, ax, hP, hQ, bw, pF, pG, pH int32
	var pI, aZ, pJ, hR, ay, hS, hT, hU, hV, pK, pL, pM, hW, pN, pO, hX int32
	var hY, hZ, h0, bx, cg, pP, pQ, ab, pR, h1, pS, h2, pT, pU, az, h3 int32
	var h4, by, pV, pW, pX, pY, a0, pZ, h5, aA, h6, h7, h8, h9, p0, p1 int32
	var p2, ia, p3, p4, ib, ic, id, ie, p5, p6, aB, ig, p7, ih, ii, p8 int32
	var p9, qa, ij, ik, il, im, in, io, ip, iq, ir, is, qb, qc, a1, w int32
	var it, iu, iv, iw, ch, h, ix, iy, iz, i, iA, dk, iB, qd, qe, d int32
	var dl, iC, qf, qg, iD, iE, iF, qh, qi, qj, iG, qk, ql, qm, qn, iH int32
	var dm, bz, qo, qp, qq, qr, ac, qs, qt, qu, qv, iI, qw, qx, iJ, iK int32
	var iL, iM, iN, bA, qy, qz, qA, qB, ad, qC, qD, qE, qF, iO, qG, qH int32
	var iP, iQ, iR, iS, iT, bB, qI, qJ, qK, qL, ae, qM, qN, qO, qP, iU int32
	var qQ, qR, iV, iW, iX, iY, iZ, bC, qS, qT, qU, qV, af, qW, qX, qY int32
	var qZ, i0, q0, q1, i1, i2, i3, i4, i5, bD, q2, q3, q4, q5, ag, q6 int32
	var q7, q8, q9, i6, ra, rb, i7, i8, i9, ja, jb, bE, rc, rd, re, rf int32
	var ah, rg, rh, ri, rj, jc, rk, rl, jd, je, jf, jg, jh, bF, rm, rn int32
	var ro, rp, ai, rq, rr, rs, rt, ji, ru, rv, jj, jk, jl, jm, jn, dn int32
	var rw, rx, I, ry, jo, rz, rA, bG, jp, jq, jr, js, do, dp, a2, jt int32
	var ju, jv, jw, jx, rB, rC, rD, jy, jz, jA, jB, jC, jD, jE, jF, jG int32
	var jH, jI, jJ, rE, rF, bH, a3, jK, jL, jM, jN, rG, rH, rI, jO, jP int32
	var a4, jQ, jR, rJ, rK, rL, jS, jT, jU, jV, jW, jX, dq, dr, ds, jY int32
	var bI, bJ, bK, J, K, L, aC, dt, a5, a6, jZ, j0, j1, ci, cj, ck int32
	var cl, j2, j3, j4, j5, j6, D, E, F, G, H, du, aD, aE, aF, aG int32
	var cm, a7, a8, j7, cn, co, cp, y, z, A, B, cq, j, k, l, n int32
	var o, p, q, r, cr, cs, bL, ct, cu, cv, cw, cx, cy, j8, j9, cz int32
	var cA, cB, cC, cD, cE, cF, cG, ka, kb, bM, bN, bO, bP, bQ, bR, bS int32
	var cH, cI, cJ, cK, cL, cM, cN, kc, kd, bT, bU, bV, bW, aH, bX, ke int32
	var kf, cO, cP, cQ, cR, cS, kg, kh, aI, aJ, aK, aL, ki, kj, kk, kl int32
	var km, kn, bY, ko, rM, rN, rO, dv, dw, kp, kq, e, f, rP, kr, rQ int32
	var rR, dx, ks, cT, rS, kt, ku, rT, rU, rV, rW, rX, rY, kv, dy int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kF, mb, mm, mw, mG, mQ, m0, m9, nh, np, on, ox, oH, oX, pd, pt
	_, _, _, _, _, _, _, _, _, _, _ = pJ, pZ, p7, qs, qC, qM, qW, q6, rg, rq, ry
	kw = m.G0
	c = kw - 256
	m.G0 = c
	kx = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[166])))
	if dz == 0 {
		goto a3
	}
	if dz != l0 {
		goto a4
	}
	dy = 0
x:
	m.G0 = c + 256
	return dy
a3:
	dA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dA {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dA + 1
a5:
	dB = m.G1
	*(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[166]))) = l0
	bZ = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[167]))) = bZ
	cU = 0
	if bZ != 0 {
		goto a6
	}
	e = cU
	f = 1
a:
	rP = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[166])))
	if kr == 0 {
		goto a7
	}
	rQ = m.G1
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[167])))
	if e^1|base.B2i32(rR == 0) != 0 {
		cT = kr
		goto a8
	}
	dx = m.G1
	Fn8517(m, dx+61842, f, dx+2022)
	a = m.M
	ks = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[166])))
	if ks == 0 {
		goto g
	}
	cT = ks
a8:
	rS = m.G1
	*(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[166]))) = 0
	kt = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < kt {
		goto g
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = ku
	if ku != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
g:
	rX = m.G1
	rY = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[166])))
	if rY != 0 {
		goto a9
	}
	kv = -1
ba:
	dy = kv
	goto x
a4:
	ky = m.G1
	kz = m.G6
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	m.Env.PyErr_SetString(m, kA, ky+97235)
	a = m.M
	dy = -1
	goto x
a6:
	dC = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < dC {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = dC + 1
bb:
	dD = m.G1
	dE = m.Env.PyImport_AddModuleRef(m, dD+20492)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[168]))) = dE
	if dE == 0 {
		e = cU
		f = 1
		goto a
	}
	dF = m.G1
	dG = m.Env.PyImport_AddModuleRef(m, dF+64981)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[169]))) = dG
	if dG == 0 {
		e = cU
		f = 1
		goto a
	}
	dH = 0
	cV = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[166])))
	kC = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[168])))
	kD = m.Env.PyObject_SetAttrString(m, kB, cV+83040, kC)
	a = m.M
	if !(dH <= kD) {
		e = dH
		f = 1
		goto a
	}
	kE = m.G7
	cW = *(*int32)(unsafe.Add(a, uint32(kE)))
	if cW&-65536 == 51314688 {
		goto bc
	}
	dI = 16
	*(*int32)(unsafe.Add(a, uint32(c+32))) = int32(uint32(cW) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = int32(uint32(cW)>>(uint(dI)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509443
	cX = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cX + 61847
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cX + 50801
	dJ = c + 48
	kF = m.Env.PyOS_snprintf(m, dJ, int32(200), cX+74492, c+dI)
	a = m.M
	dK = 1
	cY = 0
	kG = m.Env.PyErr_WarnEx(m, cY, dJ, dK)
	a = m.M
	if kG < cY {
		e = cY
		f = dK
		goto a
	}
bc:
	dL = 0
	kH = m.G1
	dM = m.Env.PyTuple_New(m, dL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[170]))) = dM
	if dM == 0 {
		e = dL
		f = 1
		goto a
	}
	dN = 0
	dO = m.G1
	dP = m.Env.PyBytes_FromStringAndSize(m, dO+98896, dN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[171]))) = dP
	if dP == 0 {
		e = dN
		f = 1
		goto a
	}
	dQ = 0
	dR = m.G1
	dS = m.Env.PyUnicode_FromStringAndSize(m, dR+98896, dQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[172]))) = dS
	if dS == 0 {
		e = dQ
		f = 1
		goto a
	}
	cZ = 0
	x = m.Env.PyBytes_FromStringAndSize(m, cZ, int32(6539))
	a = m.M
	if x == cZ {
		e = cZ
		f = 1
		goto a
	}
	a9 = x + 16
	dT = 0
	dU = dT
	c0 = dT
bd:
	kI = m.G1
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(kI+532528+c0))))
	aM = dU
	b0 = kJ | 65280
	aj = c0 + 1
be:
	if b0&1 == 0 {
		goto bf
	}
	kK = m.G1
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(kK+532528+aj))))
	*(*uint8)(unsafe.Add(a, uint32(a9+aM))) = uint8(kL)
	dV = 1
	b2 = aM + dV
	b3 = aj + dV
bg:
	if 6539 <= uint32(b2) {
		goto bh
	}
	if b0&512 == 0 {
		dU = b2
		c0 = b3
		goto bd
	}
	aM = b2
	b0 = int32(uint32(b0) >> 1)
	aj = b3
	goto be
bh:
	if b3 != 4052 {
		goto bi
	}
	c5 = 0
	c6 = c5
	b4 = c5
	c7 = c5
bj:
	kP = m.G1
	kQ = int32(*(*uint16)(unsafe.Add(a, uint32(kP+531792+b4))))
	dZ = kQ & 4095
	d0 = 0
	b5 = m.Env.PyUnicode_DecodeUTF8(m, a9+c6, dZ, d0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b5
	if b5 == d0 {
		b6 = b5
		goto y
	}
	if uint32(c7) < 27 {
		b6 = b5
		goto y
	}
	m.Env.PyUnicode_InternInPlace(m, c+48)
	a = m.M
	kR = *(*int32)(unsafe.Add(a, uint32(c)+48))
	b6 = kR
y:
	if b6 != 0 {
		goto bk
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < d1 {
		goto z
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d2
	if d2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
z:
	e = 0
	f = 1
	goto a
bf:
	dW = aj + 2
	kM = m.G1
	dX = kM + 532528 + aj
	dY = int32(*(*int8)(unsafe.Add(a, uint32(dX))))
	c1 = dY & 255
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(dX+1))))
	if dY <= -1 {
		goto bl
	}
	c2 = dW
	b1 = ba
	c3 = c1
A:
	c4 = b1 + 3
	if c4 == 0 {
		goto bm
	}
	base.MemoryCopy(m, a9+aM, a9+(aM-(c3+b1))+-3, c4)
bm:
	b2 = c4 + aM
	b3 = c2
	goto bg
bl:
	if !(base.I32_extend8_s(ba) < 0) {
		c2 = dW
		b1 = ba & 31
		c3 = ba<<2&384 + c1
		goto A
	}
	kN = m.G1
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(kN+532528+aj+2))))
	c2 = aj + 3
	b1 = kO
	c3 = ba<<7&16256 + c1
	goto A
bi:
	rM = m.G1
	rN = m.G6
	rO = *(*int32)(unsafe.Add(a, uint32(rN)))
	m.Env.PyErr_SetString(m, rO, rM+73750)
	a = m.M
	dv = 0
	dw = 1
	kp = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < kp {
		e = dv
		f = dw
		goto a
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = kq
	if kq != 0 {
		e = dv
		f = dw
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	e = dv
	f = dw
	goto a
bn:
	c8 = d3
	b7 = -92
bo:
	d5 = m.G1
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(d5+532432+b7+92))))
	d7 = m.Env.PyBytes_FromStringAndSize(m, a9+c8, d6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d5+842452+b7+968))) = d7
	if d7 != 0 {
		goto bp
	}
	c9 = 0
	da = 1
	d8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < d8 {
		e = c9
		f = da
		goto a
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d9
	if d9 != 0 {
		e = c9
		f = da
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	e = c9
	f = da
	goto a
bk:
	kS = m.G1
	*(*int32)(unsafe.Add(a, uint32(kS+842452+b4+240))) = b6
	d3 = c6 + dZ
	d4 = c7 + 1
	if d4 != 159 {
		c6 = d3
		b4 = b4 + 4
		c7 = d4
		goto bj
	}
	goto bn
bq:
	eb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eb {
		goto B
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ec
	if ec != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
B:
	db = 240
br:
	ed = 1
	kT = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(kT+842452+db)))
	kV = m.Env.PyObject_Hash(m, kU)
	a = m.M
	if kV == -1 {
		goto bs
	}
	ee = db + 4
	if ee != 968 {
		db = ee
		goto br
	}
	bb = 0
	kW = m.G1
	ef = m.Env.PyLong_FromLong(m, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[173]))) = ef
	if ef == bb {
		e = bb
		f = ed
		goto a
	}
	dc = 1
	kX = m.G1
	eg = m.Env.PyLong_FromLong(m, dc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[174]))) = eg
	if eg == 0 {
		e = bb
		f = dc
		goto a
	}
	kY = m.G1
	eh = m.Env.PyLong_FromLong(m, int32(78))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[175]))) = eh
	if eh == 0 {
		e = bb
		f = dc
		goto a
	}
	kZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if kZ != 0 {
		goto d
	}
	k0 = m.G8
	*(*int32)(unsafe.Add(a, uint32(c))) = k0
	ei = 1
	bc = m.Env.PyTuple_Pack(m, ei, c)
	a = m.M
	if bc == 0 {
		goto bt
	}
	ej = m.G1
	ek = Fn8501(m, 0, ej+746960, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[176]))) = ek
	el = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < el {
		en = ek
		goto bu
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = em
	if em != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bv:
	k1 = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[176])))
	en = k2
bu:
	if en != 0 {
		goto bw
	}
bt:
	k3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k3 != 0 {
		bY = ei
		goto l
	}
bw:
	k4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k4 != 0 {
		goto d
	}
	dd = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[176])))
	eo = Fn8501(m, k5, dd+747048, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[177]))) = eo
	if eo != 0 {
		goto bx
	}
	k6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k6 != 0 {
		goto d
	}
bx:
	k7 = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[178])))
	if k8 == 0 {
		goto by
	}
	de = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[166])))
	la = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[179])))
	lb = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[180])))
	lc = m.Env.PyObject_SetAttr(m, k9, la, lb)
	a = m.M
	if lc < 0 {
		goto d
	}
by:
	df = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if df == 0 {
		goto d
	}
	ld = m.G1
	le = m.Env.PyDict_GetItemString(m, df, ld+61847)
	a = m.M
	if le != 0 {
		goto bz
	}
	ep = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[166])))
	lg = m.Env.PyDict_SetItemString(m, df, ep+61847, lf)
	a = m.M
	if lg < 0 {
		goto d
	}
bz:
	lh = Fn8502(m)
	a = m.M
	if lh < 0 {
		goto d
	}
	li = Fn8503(m)
	a = m.M
	if li < 0 {
		goto d
	}
	lj = Fn8504(m)
	a = m.M
	if lj < 0 {
		goto d
	}
	lk = Fn8505(m)
	a = m.M
	if lk < 0 {
		goto d
	}
	ll = Fn8506(m)
	a = m.M
	if ll < 0 {
		goto d
	}
	lm = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[181])))
	eq = 0
	aN = Fn8507(m, ln, eq, eq)
	a = m.M
	if aN != 0 {
		goto bA
	}
	e = 1
	f = 6
	goto a
bp:
	ea = b7 + 4
	if ea != 0 {
		c8 = c8 + d6
		b7 = ea
		goto bo
	}
	goto bq
d:
	ko = 1
	e = ko
	f = ko
	goto a
l:
	e = 1
	f = bY
	goto a
n:
	if aI == 0 {
		goto s
	}
	ki = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ki {
		goto s
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = kj
	if kj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
s:
	if aL == 0 {
		goto t
	}
	kk = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < kk {
		goto t
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = kl
	if kl != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
t:
	if aK == 0 {
		bY = aJ
		goto l
	}
	km = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < km {
		bY = aJ
		goto l
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = kn
	if kn != 0 {
		bY = aJ
		goto l
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	bY = aJ
	goto l
C:
	kg = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < kg {
		aI = cO
		aJ = cP
		aK = cQ
		aL = cR
		goto n
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = kh
	if kh != 0 {
		aI = cO
		aJ = cP
		aK = cQ
		aL = cR
		goto n
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
	aI = cO
	aJ = cP
	aK = cQ
	aL = cR
	goto n
o:
	if aH == 0 {
		goto u
	}
	ke = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ke {
		goto u
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = kf
	if kf != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
u:
	if bX == 0 {
		aI = bT
		aJ = bU
		aK = bV
		aL = bW
		goto n
	}
	cO = bT
	cP = bU
	cQ = bV
	cR = bW
	cS = bX
	goto C
D:
	kc = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < kc {
		bT = cH
		bU = cI
		bV = cJ
		bW = cK
		aH = cM
		bX = cN
		goto o
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = kd
	if kd != 0 {
		bT = cH
		bU = cI
		bV = cJ
		bW = cK
		aH = cM
		bX = cN
		goto o
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
	bT = cH
	bU = cI
	bV = cJ
	bW = cK
	aH = cM
	bX = cN
	goto o
p:
	if bQ == 0 {
		bT = bM
		bU = bN
		bV = bO
		bW = bP
		aH = bR
		bX = bS
		goto o
	}
	cH = bM
	cI = bN
	cJ = bO
	cK = bP
	cL = bQ
	cM = bR
	cN = bS
	goto D
E:
	ka = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < ka {
		bM = cz
		bN = cA
		bO = cB
		bP = cD
		bQ = cE
		bR = cF
		bS = cG
		goto p
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = kb
	if kb != 0 {
		bM = cz
		bN = cA
		bO = cB
		bP = cD
		bQ = cE
		bR = cF
		bS = cG
		goto p
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
	bM = cz
	bN = cA
	bO = cB
	bP = cD
	bQ = cE
	bR = cF
	bS = cG
	goto p
v:
	j8 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < j8 {
		goto F
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = j9
	if j9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
F:
	if cu == 0 {
		bM = cr
		bN = cs
		bO = ct
		bP = cv
		bQ = cw
		bR = cx
		bS = cy
		goto p
	}
	cz = cr
	cA = cs
	cB = ct
	cC = cu
	cD = cv
	cE = cw
	cF = cx
	cG = cy
	goto E
b:
	cr = j
	cs = k
	bL = l
	ct = 0
	cu = n
	cv = o
	cw = p
	cx = q
	cy = r
	goto v
c:
	cq = 0
	j = cq
	k = y
	l = z
	n = A
	o = cq
	p = B
	q = cq
	r = cq
	goto b
q:
	y = cn
	z = co
	A = cp
	B = 0
	goto c
j:
	j7 = 0
	y = a7
	z = a8
	A = j7
	B = j7
	goto c
h:
	cm = 0
	j = cm
	k = aD
	l = aE
	n = aF
	o = cm
	p = cm
	q = aG
	r = cm
	goto b
e:
	du = 0
	cz = du
	cA = D
	cB = du
	cC = E
	cD = du
	cE = F
	cF = G
	cG = H
	goto E
G:
	D = j3
	E = j4
	F = j5
	G = j6
	H = 0
	goto e
r:
	j2 = 0
	cr = ci
	cs = 121
	bL = u
	ct = j2
	cu = t
	cv = j2
	cw = cj
	cx = ck
	cy = cl
	goto v
H:
	ci = j0
	cj = b
	ck = j1
	cl = s
	goto r
k:
	jZ = 0
	j = jZ
	k = a5
	l = u
	n = t
	o = jZ
	p = b
	q = a6
	r = s
	goto b
i:
	dt = 0
	j = dt
	k = aC
	l = u
	n = t
	o = dt
	p = b
	q = dt
	r = s
	goto b
f:
	j = J
	k = K
	l = u
	n = t
	o = 0
	p = b
	q = L
	r = s
	goto b
m:
	j = 0
	k = bI
	l = u
	n = t
	o = bJ
	p = b
	q = bK
	r = s
	goto b
w:
	jY = 0
	cr = jY
	cs = dq
	bL = u
	ct = dr
	cu = t
	cv = jY
	cw = b
	cx = ds
	cy = s
	goto v
I:
	jX = 0
	cO = jX
	cP = jU
	cQ = jV
	cR = jX
	cS = jW
	goto C
bs:
	e = 0
	f = ed
	goto a
bA:
	er = 0
	es = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[167])))
	lp = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[181])))
	lq = m.Env.PyDict_SetItem(m, lo, lp, aN)
	a = m.M
	if !(er <= lq) {
		y = 6
		z = aN
		A = er
		B = 0
		goto c
	}
	et = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < et {
		goto J
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eu
	if eu != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
J:
	b8 = 0
	lr = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[182])))
	aO = Fn8507(m, ls, b8, b8)
	a = m.M
	if aO == 0 {
		e = 1
		f = 7
		goto a
	}
	ev = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[167])))
	lu = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[182])))
	lv = m.Env.PyDict_SetItem(m, lt, lu, aO)
	a = m.M
	if !(0 <= lv) {
		y = 7
		z = aO
		A = b8
		B = 0
		goto c
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ew {
		goto K
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ex
	if ex != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
K:
	ey = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = lw
	ez = 1
	lx = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[184])))
	ak = Fn8507(m, lx, c+48, ez)
	a = m.M
	if ak == 0 {
		e = ez
		f = 8
		goto a
	}
	eA = 8
	ly = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[183])))
	aP = Fn8508(m, ak, eB)
	a = m.M
	if aP == 0 {
		cn = eA
		co = ak
		cp = b8
		goto q
	}
	eC = 0
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[167])))
	lB = m.Env.PyDict_SetItem(m, lA, eB, aP)
	a = m.M
	if !(eC <= lB) {
		y = eA
		z = ak
		A = aP
		B = eC
		goto c
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eD {
		goto L
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eE
	if eE != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
L:
	eF = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eF {
		goto M
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eG
	if eG != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
M:
	eH = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = lC
	eI = 1
	lD = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[184])))
	al = Fn8507(m, lD, c+48, eI)
	a = m.M
	if al == 0 {
		e = eI
		f = 9
		goto a
	}
	eJ = 9
	lE = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[185])))
	aQ = Fn8508(m, al, lF)
	a = m.M
	if aQ == 0 {
		a7 = eJ
		a8 = al
		goto j
	}
	eK = 0
	eL = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[167])))
	lH = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[186])))
	lI = m.Env.PyDict_SetItem(m, lG, lH, aQ)
	a = m.M
	if lI < eK {
		y = eJ
		z = al
		A = aQ
		B = eK
		goto c
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eM {
		goto N
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eN
	if eN != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
N:
	eO = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eO {
		goto O
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eP
	if eP != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
O:
	eQ = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = lJ
	C = 1
	lK = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[188])))
	am = Fn8507(m, lK, c+48, C)
	a = m.M
	if am == 0 {
		e = C
		f = 10
		goto a
	}
	eR = 10
	lL = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[187])))
	aR = Fn8508(m, am, eS)
	a = m.M
	if aR == 0 {
		a7 = eR
		a8 = am
		goto j
	}
	eT = 0
	lM = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[167])))
	lO = m.Env.PyDict_SetItem(m, lN, eS, aR)
	a = m.M
	if lO < eT {
		y = eR
		z = am
		A = aR
		B = eT
		goto c
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eU {
		goto P
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eV
	if eV != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
P:
	eW = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eW {
		goto Q
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eX
	if eX != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
Q:
	dg = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = lP
	lQ = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = lQ
	lR = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = lR
	aS = Fn8509(m, c+48, 3)
	a = m.M
	if aS == 0 {
		e = C
		f = 12
		goto a
	}
	eY = 0
	eZ = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[167])))
	lT = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[192])))
	lU = m.Env.PyDict_SetItem(m, lS, lT, aS)
	a = m.M
	if !(eY <= lU) {
		y = 12
		z = aS
		A = eY
		B = 0
		goto c
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < e0 {
		goto R
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = e1
	if e1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
R:
	lV = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[182])))
	N = Fn8510(m, lW)
	a = m.M
	if N == 0 {
		e = C
		f = 19
		goto a
	}
	lX = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[193])))
	lY = *(*int32)(unsafe.Add(a, uint32(N)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(lY)+72))
	if e3 == 0 {
		goto bB
	}
	lZ = m.T0[e3].(func(*base.Module, int32, int32) int32)(m, N, e2)
	a = m.M
	aT = lZ
bC:
	if aT != 0 {
		goto bD
	}
	bd = 0
	cH = bd
	cI = 19
	cJ = bd
	cK = bd
	cL = N
	cM = bd
	cN = bd
	goto D
bB:
	l1 = m.Env.PyObject_GetAttr(m, N, e2)
	a = m.M
	aT = l1
	goto bC
bD:
	e4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < e4 {
		goto S
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = e5
	if e5 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
S:
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e6
	l2 = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l3
	aU = Fn8511(m, aT, c+52, -2147483647, e6)
	a = m.M
	e7 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < e7 {
		goto T
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = e8
	if e8 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
T:
	if aU == 0 {
		e = C
		f = 19
		goto a
	}
	e9 = 0
	fa = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[167])))
	l5 = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[195])))
	l6 = m.Env.PyDict_SetItem(m, l4, l5, aU)
	a = m.M
	if !(e9 <= l6) {
		y = 19
		z = aU
		A = e9
		B = 0
		goto c
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fb {
		goto U
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fc
	if fc != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
U:
	be = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[196])))
	l8 = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[197])))
	l9 = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[167])))
	ma = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[198])))
	an = Fn8512(m, be+746592, l7, l8, l9, ma)
	a = m.M
	if an == 0 {
		e = C
		f = 21
		goto a
	}
	mb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	fd = 0
	fe = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[167])))
	md = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[196])))
	me = m.Env.PyDict_SetItem(m, mc, md, an)
	a = m.M
	if !(fd <= me) {
		y = 21
		z = an
		A = fd
		B = 0
		goto c
	}
	ff = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ff {
		goto V
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fg
	if fg != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
V:
	dh = 0
	b9 = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[170])))
	fh = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[199])))
	mg = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[197])))
	mh = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[200])))
	g = Fn8513(m, dh, mf, fh, fh, dh, mg, mh)
	a = m.M
	if g == 0 {
		e = C
		f = 27
		goto a
	}
	fi = 50
	bf = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[201])))
	mj = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[197])))
	mk = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[167])))
	ml = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[202])))
	O = Fn8512(m, bf+746608, mi, mj, mk, ml)
	a = m.M
	if O == 0 {
		cn = fi
		co = g
		cp = dh
		goto q
	}
	mm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	mn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	mo = m.G9
	mp = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[203])))
	if mn != mo {
		goto bE
	}
	mq = m.Env.PyDict_SetItem(m, g, fj, O)
	a = m.M
	fk = mq
bF:
	fl = 0
	if fk < fl {
		aD = fi
		aE = g
		aF = fl
		aG = O
		goto h
	}
	fm = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fm {
		goto W
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fn
	if fn != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
W:
	fo = 64
	bg = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[204])))
	mt = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[197])))
	mu = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[167])))
	mv = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[205])))
	P = Fn8512(m, bg+746624, ms, mt, mu, mv)
	a = m.M
	if P == 0 {
		a7 = fo
		a8 = g
		goto j
	}
	mw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	mx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	my = m.G9
	mz = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[206])))
	if mx != my {
		goto bG
	}
	mA = m.Env.PyDict_SetItem(m, g, fp, P)
	a = m.M
	fq = mA
bH:
	fr = 0
	if fq < fr {
		aD = fo
		aE = g
		aF = fr
		aG = P
		goto h
	}
	fs = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fs {
		goto X
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ft
	if ft != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
X:
	fu = 69
	bh = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[207])))
	mD = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[197])))
	mE = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[167])))
	mF = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[208])))
	Q = Fn8512(m, bh+746640, mC, mD, mE, mF)
	a = m.M
	if Q == 0 {
		a7 = fu
		a8 = g
		goto j
	}
	mG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	mH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	mI = m.G9
	mJ = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[209])))
	if mH != mI {
		goto bI
	}
	mK = m.Env.PyDict_SetItem(m, g, fv, Q)
	a = m.M
	fw = mK
bJ:
	fx = 0
	if fw < fx {
		aD = fu
		aE = g
		aF = fx
		aG = Q
		goto h
	}
	fy = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fy {
		goto Y
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fz
	if fz != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Y:
	fA = 87
	bi = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[210])))
	mN = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[197])))
	mO = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[167])))
	mP = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[211])))
	R = Fn8512(m, bi+746656, mM, mN, mO, mP)
	a = m.M
	if R == 0 {
		a7 = fA
		a8 = g
		goto j
	}
	mQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	mR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	mS = m.G9
	mT = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[212])))
	if mR != mS {
		goto bK
	}
	mU = m.Env.PyDict_SetItem(m, g, fB, R)
	a = m.M
	fC = mU
bL:
	fD = 0
	if fC < fD {
		aD = fA
		aE = g
		aF = fD
		aG = R
		goto h
	}
	fE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fE {
		goto Z
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fF
	if fF != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Z:
	fG = 94
	bj = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[213])))
	mX = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[197])))
	mY = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[167])))
	mZ = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[214])))
	S = Fn8512(m, bj+746672, mW, mX, mY, mZ)
	a = m.M
	if S == 0 {
		a7 = fG
		a8 = g
		goto j
	}
	m0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	m1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m2 = m.G9
	m3 = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[215])))
	if m1 != m2 {
		goto bM
	}
	m4 = m.Env.PyDict_SetItem(m, g, fH, S)
	a = m.M
	fI = m4
bN:
	fJ = 0
	if fI < fJ {
		aD = fG
		aE = g
		aF = fJ
		aG = S
		goto h
	}
	fK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fK {
		goto aa
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fL
	if fL != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aa:
	fM = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[170])))
	m7 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[199])))
	fN = 27
	ca = 0
	m8 = m.G8
	ao = Fn8514(m, m8, m7, m6, g, ca, ca)
	a = m.M
	if ao == ca {
		cn = fN
		co = g
		cp = ca
		goto q
	}
	m9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	fO = 0
	fP = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[167])))
	nb = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[199])))
	nc = m.Env.PyDict_SetItem(m, na, nb, ao)
	a = m.M
	if nc < fO {
		aD = fN
		aE = g
		aF = fO
		aG = ao
		goto h
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fQ {
		goto ab
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fR
	if fR != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ab:
	fS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fS {
		goto ac
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fT
	if fT != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ac:
	bk = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[216])))
	ne = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[197])))
	nf = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[167])))
	ng = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[217])))
	ap = Fn8512(m, bk+746688, nd, ne, nf, ng)
	a = m.M
	if ap != 0 {
		goto bO
	}
	e = C
	f = 103
	goto a
bE:
	mr = m.Env.PyObject_SetItem(m, g, fj, O)
	a = m.M
	fk = mr
	goto bF
bG:
	mB = m.Env.PyObject_SetItem(m, g, fp, P)
	a = m.M
	fq = mB
	goto bH
bI:
	mL = m.Env.PyObject_SetItem(m, g, fv, Q)
	a = m.M
	fw = mL
	goto bJ
bK:
	mV = m.Env.PyObject_SetItem(m, g, fB, R)
	a = m.M
	fC = mV
	goto bL
bM:
	m5 = m.Env.PyObject_SetItem(m, g, fH, S)
	a = m.M
	fI = m5
	goto bN
bO:
	nh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	fU = 0
	fV = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[167])))
	nj = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[216])))
	nk = m.Env.PyDict_SetItem(m, ni, nj, ap)
	a = m.M
	if !(fU <= nk) {
		y = 103
		z = ap
		A = fU
		B = 0
		goto c
	}
	fW = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fW {
		goto ad
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fX
	if fX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ad:
	bl = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[218])))
	nm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[197])))
	nn = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[167])))
	no = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[219])))
	aq = Fn8512(m, bl+746704, nl, nm, nn, no)
	a = m.M
	if aq == 0 {
		e = C
		f = 108
		goto a
	}
	np = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	cb = 0
	fY = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[167])))
	nr = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[218])))
	ns = m.Env.PyDict_SetItem(m, nq, nr, aq)
	a = m.M
	if !(cb <= ns) {
		y = 108
		z = aq
		A = cb
		B = 0
		goto c
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fZ {
		goto ae
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = f0
	if f0 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ae:
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[199])))
	aV = Fn8510(m, nu)
	a = m.M
	if aV == 0 {
		e = C
		f = 121
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aV
	f1 = 121
	v = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if v == 0 {
		cn = f1
		co = aV
		cp = cb
		goto q
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < f2 {
		goto af
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = f3
	if f3 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
af:
	f4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < f4 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = f4 + 1
bP:
	t = Fn8515(m, v)
	a = m.M
	if t == 0 {
		aD = f1
		aE = v
		aF = cb
		aG = v
		goto h
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < f5 {
		goto ag
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = f6
	if f6 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ag:
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		j3 = 121
		j4 = t
		j5 = 0
		j6 = v
		goto G
	}
	f7 = 0
	nv = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[181])))
	T = Fn8510(m, nw)
	a = m.M
	if T != 0 {
		goto bQ
	}
	ga = 0
bR:
	ci = f7
	cj = ga
	ck = v
	cl = 0
	goto r
bS:
	gb = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gb {
		goto ah
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gc
	if gc != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ah:
	di = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[189])))
	nB = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[197])))
	nC = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[220])))
	b = Fn8513(m, s, t, gd, gd, u, nB, nC)
	a = m.M
	if b != 0 {
		goto bT
	}
	ci = f7
	cj = 0
	ck = v
	cl = s
	goto r
bQ:
	nx = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[221])))
	ny = *(*int32)(unsafe.Add(a, uint32(T)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(ny)+72))
	if f9 == 0 {
		goto bU
	}
	nz = m.T0[f9].(func(*base.Module, int32, int32) int32)(m, T, f8)
	a = m.M
	s = nz
bV:
	if s != 0 {
		goto bS
	}
	ga = T
	goto bR
bU:
	nA = m.Env.PyObject_GetAttr(m, T, f8)
	a = m.M
	s = nA
	goto bV
bT:
	if t == v {
		goto bW
	}
	ge = 0
	nD = m.G1
	nE = m.Env.PyDict_SetItemString(m, b, nD+83216, v)
	a = m.M
	if nE < ge {
		j0 = ge
		j1 = v
		goto H
	}
bW:
	gf = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gf {
		goto ai
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gg
	if gg != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ai:
	nF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nG = m.G9
	nH = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[222])))
	if nF != nG {
		goto bX
	}
	nI = m.G30
	nJ = m.Env.PyDict_SetItem(m, b, gh, nI)
	a = m.M
	gi = nJ
bY:
	gj = 0
	if gj <= gi {
		goto bZ
	}
	gk = 0
	j = gk
	k = 178
	l = u
	n = t
	o = gk
	p = b
	q = gj
	r = s
	goto b
bX:
	nK = m.G30
	nL = m.Env.PyObject_SetItem(m, b, gh, nK)
	a = m.M
	gi = nL
	goto bY
bZ:
	nM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nN = m.G9
	gl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[223])))
	gn = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[224])))
	if nM != nN {
		goto b0
	}
	nO = m.Env.PyDict_SetItem(m, b, gn, gm)
	a = m.M
	gp = nO
b1:
	gq = 0
	if gq <= gp {
		goto b2
	}
	gr = 0
	j = gr
	k = 179
	l = u
	n = t
	o = gr
	p = b
	q = gq
	r = s
	goto b
b0:
	nP = m.Env.PyObject_SetItem(m, b, gn, gm)
	a = m.M
	gp = nP
	goto b1
b2:
	nQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nR = m.G9
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[225])))
	gu = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[226])))
	if nQ != nR {
		goto b3
	}
	nS = m.Env.PyDict_SetItem(m, b, gu, gt)
	a = m.M
	gv = nS
b4:
	gw = 0
	if gw <= gv {
		goto b5
	}
	gx = 0
	j = gx
	k = 180
	l = u
	n = t
	o = gx
	p = b
	q = gw
	r = s
	goto b
b3:
	nT = m.Env.PyObject_SetItem(m, b, gu, gt)
	a = m.M
	gv = nT
	goto b4
b5:
	nU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nV = m.G9
	gy = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[175])))
	gA = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[227])))
	if nU != nV {
		goto b6
	}
	nW = m.Env.PyDict_SetItem(m, b, gA, gz)
	a = m.M
	gB = nW
b7:
	gC = 0
	if gC <= gB {
		goto b8
	}
	gD = 0
	j = gD
	k = 181
	l = u
	n = t
	o = gD
	p = b
	q = gC
	r = s
	goto b
b6:
	nX = m.Env.PyObject_SetItem(m, b, gA, gz)
	a = m.M
	gB = nX
	goto b7
b8:
	nY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nZ = m.G9
	n0 = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[228])))
	if nY != nZ {
		goto b9
	}
	n1 = m.G30
	n2 = m.Env.PyDict_SetItem(m, b, gE, n1)
	a = m.M
	gF = n2
ca:
	gG = 0
	if gG <= gF {
		goto cb
	}
	gH = 0
	j = gH
	k = 182
	l = u
	n = t
	o = gH
	p = b
	q = gG
	r = s
	goto b
b9:
	n3 = m.G30
	n4 = m.Env.PyObject_SetItem(m, b, gE, n3)
	a = m.M
	gF = n4
	goto ca
cb:
	n5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n6 = m.G9
	n7 = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[229])))
	if n5 != n6 {
		goto cc
	}
	n8 = m.G5
	n9 = m.Env.PyDict_SetItem(m, b, gI, n8)
	a = m.M
	gJ = n9
cd:
	gK = 0
	if gK <= gJ {
		goto ce
	}
	gL = 0
	j = gL
	k = 183
	l = u
	n = t
	o = gL
	p = b
	q = gK
	r = s
	goto b
cc:
	oa = m.G5
	ob = m.Env.PyObject_SetItem(m, b, gI, oa)
	a = m.M
	gJ = ob
	goto cd
ce:
	oc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	od = m.G9
	oe = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[230])))
	if oc != od {
		goto cf
	}
	of = m.G31
	og = m.Env.PyDict_SetItem(m, b, gM, of)
	a = m.M
	gN = og
cg:
	dj = 0
	if dj <= gN {
		goto ch
	}
	gO = 0
	j = gO
	k = 184
	l = u
	n = t
	o = gO
	p = b
	q = dj
	r = s
	goto b
cf:
	oh = m.G31
	oi = m.Env.PyObject_SetItem(m, b, gM, oh)
	a = m.M
	gN = oi
	goto cg
ch:
	gP = 186
	bm = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[231])))
	ok = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[197])))
	ol = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[167])))
	om = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[232])))
	U = Fn8512(m, bm+746720, oj, ok, ol, om)
	a = m.M
	if U == 0 {
		a5 = gP
		a6 = dj
		goto k
	}
	on = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	oo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	op = m.G9
	oq = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[233])))
	if oo != op {
		goto ci
	}
	or = m.Env.PyDict_SetItem(m, b, gQ, U)
	a = m.M
	gR = or
cj:
	gS = 0
	if gS <= gR {
		goto ck
	}
	j = gS
	k = gP
	l = u
	n = t
	o = 0
	p = b
	q = U
	r = s
	goto b
ci:
	os = m.Env.PyObject_SetItem(m, b, gQ, U)
	a = m.M
	gR = os
	goto cj
ck:
	gT = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gT {
		goto aj
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gU
	if gU != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aj:
	gV = 205
	bn = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[234])))
	ou = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[197])))
	ov = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[167])))
	ow = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[235])))
	V = Fn8512(m, bn+746736, ot, ou, ov, ow)
	a = m.M
	if V == 0 {
		aC = gV
		goto i
	}
	ox = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	oy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oz = m.G9
	oA = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[236])))
	if oy != oz {
		goto cl
	}
	oB = m.Env.PyDict_SetItem(m, b, gW, V)
	a = m.M
	gX = oB
cm:
	gY = 0
	if gX < gY {
		J = gY
		K = gV
		L = V
		goto f
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gZ {
		goto ak
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = g0
	if g0 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ak:
	g1 = 218
	bo = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[237])))
	oE = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[197])))
	oF = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[167])))
	oG = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[238])))
	W = Fn8512(m, bo+746752, oD, oE, oF, oG)
	a = m.M
	if W == 0 {
		aC = g1
		goto i
	}
	oH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	oI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oJ = m.G9
	oK = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[239])))
	if oI != oJ {
		goto cn
	}
	oL = m.Env.PyDict_SetItem(m, b, g2, W)
	a = m.M
	g3 = oL
co:
	g4 = 0
	if g3 < g4 {
		J = g4
		K = g1
		L = W
		goto f
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < g5 {
		goto al
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = g6
	if g6 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
al:
	bp = 237
	cc = 0
	oN = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[181])))
	X = Fn8510(m, oO)
	a = m.M
	if X == cc {
		a5 = bp
		a6 = cc
		goto k
	}
	oP = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[240])))
	oQ = *(*int32)(unsafe.Add(a, uint32(X)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(oQ)+72))
	if g8 == 0 {
		goto cp
	}
	oR = m.T0[g8].(func(*base.Module, int32, int32) int32)(m, X, g7)
	a = m.M
	ar = oR
cq:
	if ar == 0 {
		bI = bp
		bJ = X
		bK = cc
		goto m
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < g9 {
		goto am
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ha
	if ha != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
am:
	bq = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[241])))
	oU = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[197])))
	oV = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[167])))
	oW = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[242])))
	aW = Fn8512(m, bq+746768, oT, oU, oV, oW)
	a = m.M
	if aW == 0 {
		dq = bp
		dr = ar
		ds = cc
		goto w
	}
	oX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aW
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hb
	as = Fn8511(m, ar, c+52, -2147483647, hb)
	a = m.M
	hc = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < hc {
		goto an
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = hd
	if hd != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
an:
	he = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < he {
		goto ao
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hf
	if hf != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ao:
	if as == 0 {
		aC = bp
		goto i
	}
	oY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oZ = m.G9
	o0 = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[243])))
	if oY != oZ {
		goto cr
	}
	o1 = m.Env.PyDict_SetItem(m, b, hg, as)
	a = m.M
	hh = o1
cs:
	hi = 0
	if hh < hi {
		J = hi
		K = bp
		L = as
		goto f
	}
	hj = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hj {
		goto ap
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hk
	if hk != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ap:
	br = 247
	cd = 0
	o3 = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[181])))
	Y = Fn8510(m, o4)
	a = m.M
	if Y == cd {
		a5 = br
		a6 = cd
		goto k
	}
	o5 = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[240])))
	o6 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	hm = *(*int32)(unsafe.Add(a, uint32(o6)+72))
	if hm == 0 {
		goto ct
	}
	o7 = m.T0[hm].(func(*base.Module, int32, int32) int32)(m, Y, hl)
	a = m.M
	at = o7
cu:
	if at == 0 {
		bI = br
		bJ = Y
		bK = cd
		goto m
	}
	hn = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hn {
		goto aq
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ho
	if ho != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aq:
	bs = m.G1
	o9 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[244])))
	pa = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[197])))
	pb = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[167])))
	pc = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[245])))
	aX = Fn8512(m, bs+746784, o9, pa, pb, pc)
	a = m.M
	if aX == 0 {
		J = at
		K = br
		L = cd
		goto f
	}
	pd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aX
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hp
	au = Fn8511(m, at, c+52, -2147483647, hp)
	a = m.M
	hq = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < hq {
		goto ar
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = hr
	if hr != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ar:
	hs = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hs {
		goto as
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ht
	if ht != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
as:
	if au == 0 {
		aC = br
		goto i
	}
	pe = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pf = m.G9
	pg = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[246])))
	if pe != pf {
		goto cv
	}
	ph = m.Env.PyDict_SetItem(m, b, hu, au)
	a = m.M
	hv = ph
cw:
	hw = 0
	if hv < hw {
		J = hw
		K = br
		L = au
		goto f
	}
	hx = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hx {
		goto at
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hy
	if hy != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
at:
	bt = 254
	ce = 0
	pj = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[181])))
	Z = Fn8510(m, pk)
	a = m.M
	if Z == ce {
		a5 = bt
		a6 = ce
		goto k
	}
	pl = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[240])))
	pm = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(pm)+72))
	if hA == 0 {
		goto cx
	}
	pn = m.T0[hA].(func(*base.Module, int32, int32) int32)(m, Z, hz)
	a = m.M
	av = pn
cy:
	if av == 0 {
		bI = bt
		bJ = Z
		bK = ce
		goto m
	}
	hB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hB {
		goto au
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hC
	if hC != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
au:
	bu = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[247])))
	pq = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[197])))
	pr = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[167])))
	ps = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[248])))
	aY = Fn8512(m, bu+746800, pp, pq, pr, ps)
	a = m.M
	if aY == 0 {
		dq = bt
		dr = av
		ds = ce
		goto w
	}
	pt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aY
	hD = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hD
	aw = Fn8511(m, av, c+52, -2147483647, hD)
	a = m.M
	hE = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < hE {
		goto av
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = hF
	if hF != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
av:
	hG = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hG {
		goto aw
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hH
	if hH != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aw:
	if aw == 0 {
		aC = bt
		goto i
	}
	pu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pv = m.G9
	pw = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[249])))
	if pu != pv {
		goto cz
	}
	px = m.Env.PyDict_SetItem(m, b, hI, aw)
	a = m.M
	hJ = px
cA:
	hK = 0
	if hJ < hK {
		J = hK
		K = bt
		L = aw
		goto f
	}
	hL = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hL {
		goto ax
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hM
	if hM != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ax:
	bv = 265
	cf = 0
	pz = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[181])))
	aa = Fn8510(m, pA)
	a = m.M
	if aa == cf {
		a5 = bv
		a6 = cf
		goto k
	}
	pB = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[240])))
	pC = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	hO = *(*int32)(unsafe.Add(a, uint32(pC)+72))
	if hO == 0 {
		goto cB
	}
	pD = m.T0[hO].(func(*base.Module, int32, int32) int32)(m, aa, hN)
	a = m.M
	ax = pD
cC:
	if ax == 0 {
		bI = bv
		bJ = aa
		bK = cf
		goto m
	}
	hP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hP {
		goto ay
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hQ
	if hQ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ay:
	bw = m.G1
	pF = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[250])))
	pG = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[197])))
	pH = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[167])))
	pI = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[251])))
	aZ = Fn8512(m, bw+746816, pF, pG, pH, pI)
	a = m.M
	if aZ == 0 {
		J = ax
		K = bv
		L = cf
		goto f
	}
	pJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aZ
	hR = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hR
	ay = Fn8511(m, ax, c+52, -2147483647, hR)
	a = m.M
	hS = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hS {
		goto az
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hT
	if hT != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
az:
	hU = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hU {
		goto aA
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hV
	if hV != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aA:
	if ay == 0 {
		aC = bv
		goto i
	}
	pK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pL = m.G9
	pM = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[252])))
	if pK != pL {
		goto cD
	}
	pN = m.Env.PyDict_SetItem(m, b, hW, ay)
	a = m.M
	hX = pN
cE:
	hY = 0
	if hX < hY {
		J = hY
		K = bv
		L = ay
		goto f
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hZ {
		goto aB
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = h0
	if h0 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aB:
	bx = 277
	cg = 0
	pP = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[181])))
	ab = Fn8510(m, pQ)
	a = m.M
	if ab == cg {
		a5 = bx
		a6 = cg
		goto k
	}
	pR = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[240])))
	pS = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	h2 = *(*int32)(unsafe.Add(a, uint32(pS)+72))
	if h2 == 0 {
		goto cF
	}
	pT = m.T0[h2].(func(*base.Module, int32, int32) int32)(m, ab, h1)
	a = m.M
	az = pT
cG:
	if az == 0 {
		bI = bx
		bJ = ab
		bK = cg
		goto m
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < h3 {
		goto aC
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = h4
	if h4 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aC:
	by = m.G1
	pV = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[253])))
	pW = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[197])))
	pX = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[167])))
	pY = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[254])))
	a0 = Fn8512(m, by+746832, pV, pW, pX, pY)
	a = m.M
	if a0 == 0 {
		dq = bx
		dr = az
		ds = cg
		goto w
	}
	pZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a0
	h5 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = h5
	aA = Fn8511(m, az, c+52, -2147483647, h5)
	a = m.M
	h6 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < h6 {
		goto aD
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = h7
	if h7 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aD:
	h8 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < h8 {
		goto aE
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = h9
	if h9 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aE:
	if aA == 0 {
		aC = bx
		goto i
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p1 = m.G9
	p2 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[255])))
	if p0 != p1 {
		goto cH
	}
	p3 = m.Env.PyDict_SetItem(m, b, ia, aA)
	a = m.M
	ib = p3
cI:
	ic = 0
	if ib < ic {
		J = ic
		K = bx
		L = aA
		goto f
	}
	id = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < id {
		goto aF
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ie
	if ie != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aF:
	p5 = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[189])))
	aB = Fn8514(m, s, p6, t, b, u, 1)
	a = m.M
	if aB != 0 {
		goto cJ
	}
	ig = 0
	ci = ig
	cj = b
	ck = ig
	cl = s
	goto r
cl:
	oC = m.Env.PyObject_SetItem(m, b, gW, V)
	a = m.M
	gX = oC
	goto cm
cn:
	oM = m.Env.PyObject_SetItem(m, b, g2, W)
	a = m.M
	g3 = oM
	goto co
cp:
	oS = m.Env.PyObject_GetAttr(m, X, g7)
	a = m.M
	ar = oS
	goto cq
cr:
	o2 = m.Env.PyObject_SetItem(m, b, hg, as)
	a = m.M
	hh = o2
	goto cs
ct:
	o8 = m.Env.PyObject_GetAttr(m, Y, hl)
	a = m.M
	at = o8
	goto cu
cv:
	pi = m.Env.PyObject_SetItem(m, b, hu, au)
	a = m.M
	hv = pi
	goto cw
cx:
	po = m.Env.PyObject_GetAttr(m, Z, hz)
	a = m.M
	av = po
	goto cy
cz:
	py = m.Env.PyObject_SetItem(m, b, hI, aw)
	a = m.M
	hJ = py
	goto cA
cB:
	pE = m.Env.PyObject_GetAttr(m, aa, hN)
	a = m.M
	ax = pE
	goto cC
cD:
	pO = m.Env.PyObject_SetItem(m, b, hW, ay)
	a = m.M
	hX = pO
	goto cE
cF:
	pU = m.Env.PyObject_GetAttr(m, ab, h1)
	a = m.M
	az = pU
	goto cG
cH:
	p4 = m.Env.PyObject_SetItem(m, b, ia, aA)
	a = m.M
	ib = p4
	goto cI
cJ:
	p7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	ih = 0
	ii = m.G1
	p8 = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[167])))
	p9 = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[189])))
	qa = m.Env.PyDict_SetItem(m, p8, p9, aB)
	a = m.M
	if qa < ih {
		j0 = ih
		j1 = aB
		goto H
	}
	ij = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ij {
		goto aG
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ik
	if ik != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aG:
	il = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < il {
		goto aH
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = im
	if im != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aH:
	in = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < in {
		goto aI
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = io
	if io != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aI:
	ip = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ip {
		goto aJ
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iq
	if iq != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aJ:
	ir = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ir {
		goto aK
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = is
	if is != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aK:
	qb = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[189])))
	a1 = Fn8510(m, qc)
	a = m.M
	if a1 == 0 {
		e = 1
		f = 289
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a1
	w = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if w == 0 {
		it = 0
		j3 = 289
		j4 = a1
		j5 = it
		j6 = it
		goto G
	}
	iu = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < iu {
		goto aL
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = iv
	if iv != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aL:
	iw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < iw {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = iw + 1
cK:
	ch = 289
	h = Fn8515(m, w)
	a = m.M
	if h == 0 {
		y = ch
		z = w
		A = w
		B = 0
		goto c
	}
	ix = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ix {
		goto aM
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = iy
	if iy != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aM:
	iz = 0
	i = Fn8516(m, iz, h)
	a = m.M
	if i != 0 {
		goto cL
	}
	jp = ch
	jq = w
	jr = 0
	js = iz
cM:
	do = 0
	j = do
	k = jp
	l = jq
	n = jr
	o = do
	p = js
	q = do
	r = h
	goto b
cN:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = I
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dp
	a2 = Fn8511(m, bG, c+52, -2147483647, dp)
	a = m.M
	jt = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < jt {
		goto aN
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = ju
	if ju != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
aN:
	if a2 != 0 {
		goto cO
	}
	jv = 0
	j = dp
	k = jo
	l = I
	n = i
	o = jv
	p = d
	q = jv
	r = h
	goto b
cL:
	iA = 0
	dk = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[190])))
	qd = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[197])))
	qe = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[256])))
	d = Fn8513(m, i, h, iB, iB, iA, qd, qe)
	a = m.M
	if d == 0 {
		dl = 0
		j = dl
		k = ch
		l = w
		n = i
		o = dl
		p = dl
		q = iA
		r = h
		goto b
	}
	if h == w {
		goto cP
	}
	iC = 0
	qf = m.G1
	qg = m.Env.PyDict_SetItemString(m, d, qf+83216, w)
	a = m.M
	if !(iC <= qg) {
		iD = 0
		j = iD
		k = ch
		l = w
		n = i
		o = iD
		p = d
		q = iC
		r = h
		goto b
	}
cP:
	iE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < iE {
		goto aO
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = iF
	if iF != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aO:
	qh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qi = m.G9
	qj = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[228])))
	if qh != qi {
		goto cQ
	}
	qk = m.G31
	ql = m.Env.PyDict_SetItem(m, d, iG, qk)
	a = m.M
	iH = ql
cR:
	dm = 0
	if dm <= iH {
		goto cS
	}
	D = 296
	E = i
	F = d
	G = dm
	H = h
	goto e
cQ:
	qm = m.G31
	qn = m.Env.PyObject_SetItem(m, d, iG, qm)
	a = m.M
	iH = qn
	goto cR
cS:
	bz = m.G1
	qo = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[257])))
	qp = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[197])))
	qq = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[167])))
	qr = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[258])))
	ac = Fn8512(m, bz+746848, qo, qp, qq, qr)
	a = m.M
	if ac == 0 {
		D = 298
		E = i
		F = d
		G = dm
		H = h
		goto e
	}
	qs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	qt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qu = m.G9
	qv = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[259])))
	if qt != qu {
		goto cT
	}
	qw = m.Env.PyDict_SetItem(m, d, iI, ac)
	a = m.M
	iJ = qw
cU:
	iK = 0
	if iK <= iJ {
		goto cV
	}
	iL = 0
	j = iL
	k = 298
	l = ac
	n = i
	o = iL
	p = d
	q = iK
	r = h
	goto b
cT:
	qx = m.Env.PyObject_SetItem(m, d, iI, ac)
	a = m.M
	iJ = qx
	goto cU
cV:
	iM = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iM {
		goto aP
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = iN
	if iN != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aP:
	bA = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[260])))
	qz = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[197])))
	qA = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[167])))
	qB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[261])))
	ad = Fn8512(m, bA+746864, qy, qz, qA, qB)
	a = m.M
	if ad == 0 {
		D = 310
		E = i
		F = d
		G = 0
		H = h
		goto e
	}
	qC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	qD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qE = m.G9
	qF = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[243])))
	if qD != qE {
		goto cW
	}
	qG = m.Env.PyDict_SetItem(m, d, iO, ad)
	a = m.M
	iP = qG
cX:
	iQ = 0
	if iQ <= iP {
		goto cY
	}
	iR = 0
	j = iR
	k = 310
	l = ad
	n = i
	o = iR
	p = d
	q = iQ
	r = h
	goto b
cW:
	qH = m.Env.PyObject_SetItem(m, d, iO, ad)
	a = m.M
	iP = qH
	goto cX
cY:
	iS = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < iS {
		goto aQ
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = iT
	if iT != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aQ:
	bB = m.G1
	qI = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[262])))
	qJ = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[197])))
	qK = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[167])))
	qL = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[263])))
	ae = Fn8512(m, bB+746880, qI, qJ, qK, qL)
	a = m.M
	if ae == 0 {
		D = 322
		E = i
		F = d
		G = 0
		H = h
		goto e
	}
	qM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	qN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qO = m.G9
	qP = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[246])))
	if qN != qO {
		goto cZ
	}
	qQ = m.Env.PyDict_SetItem(m, d, iU, ae)
	a = m.M
	iV = qQ
c0:
	iW = 0
	if iW <= iV {
		goto c1
	}
	iX = 0
	j = iX
	k = 322
	l = ae
	n = i
	o = iX
	p = d
	q = iW
	r = h
	goto b
cZ:
	qR = m.Env.PyObject_SetItem(m, d, iU, ae)
	a = m.M
	iV = qR
	goto c0
c1:
	iY = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < iY {
		goto aR
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = iZ
	if iZ != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aR:
	bC = m.G1
	qS = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[264])))
	qT = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[197])))
	qU = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[167])))
	qV = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[265])))
	af = Fn8512(m, bC+746896, qS, qT, qU, qV)
	a = m.M
	if af == 0 {
		D = 329
		E = i
		F = d
		G = 0
		H = h
		goto e
	}
	qW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	qX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qY = m.G9
	qZ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[249])))
	if qX != qY {
		goto c2
	}
	q0 = m.Env.PyDict_SetItem(m, d, i0, af)
	a = m.M
	i1 = q0
c3:
	i2 = 0
	if i2 <= i1 {
		goto c4
	}
	i3 = 0
	j = i3
	k = 329
	l = af
	n = i
	o = i3
	p = d
	q = i2
	r = h
	goto b
c2:
	q1 = m.Env.PyObject_SetItem(m, d, i0, af)
	a = m.M
	i1 = q1
	goto c3
c4:
	i4 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < i4 {
		goto aS
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = i5
	if i5 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aS:
	bD = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[266])))
	q3 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[197])))
	q4 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[167])))
	q5 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[267])))
	ag = Fn8512(m, bD+746912, q2, q3, q4, q5)
	a = m.M
	if ag == 0 {
		D = 336
		E = i
		F = d
		G = 0
		H = h
		goto e
	}
	q6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	q7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q8 = m.G9
	q9 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[252])))
	if q7 != q8 {
		goto c5
	}
	ra = m.Env.PyDict_SetItem(m, d, i6, ag)
	a = m.M
	i7 = ra
c6:
	i8 = 0
	if i8 <= i7 {
		goto c7
	}
	i9 = 0
	j = i9
	k = 336
	l = ag
	n = i
	o = i9
	p = d
	q = i8
	r = h
	goto b
c5:
	rb = m.Env.PyObject_SetItem(m, d, i6, ag)
	a = m.M
	i7 = rb
	goto c6
c7:
	ja = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ja {
		goto aT
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = jb
	if jb != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aT:
	bE = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[268])))
	rd = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[197])))
	re = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[167])))
	rf = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[269])))
	ah = Fn8512(m, bE+746928, rc, rd, re, rf)
	a = m.M
	if ah == 0 {
		D = 346
		E = i
		F = d
		G = 0
		H = h
		goto e
	}
	rg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	rh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ri = m.G9
	rj = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[255])))
	if rh != ri {
		goto c8
	}
	rk = m.Env.PyDict_SetItem(m, d, jc, ah)
	a = m.M
	jd = rk
c9:
	je = 0
	if je <= jd {
		goto da
	}
	jf = 0
	j = jf
	k = 346
	l = ah
	n = i
	o = jf
	p = d
	q = je
	r = h
	goto b
c8:
	rl = m.Env.PyObject_SetItem(m, d, jc, ah)
	a = m.M
	jd = rl
	goto c9
da:
	jg = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jg {
		goto aU
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jh
	if jh != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aU:
	bF = m.G1
	rm = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[270])))
	rn = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[197])))
	ro = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[167])))
	rp = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[271])))
	ai = Fn8512(m, bF+746944, rm, rn, ro, rp)
	a = m.M
	if ai == 0 {
		D = 358
		E = i
		F = d
		G = 0
		H = h
		goto e
	}
	rq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	rr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	rs = m.G9
	rt = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[272])))
	if rr != rs {
		goto db
	}
	ru = m.Env.PyDict_SetItem(m, d, ji, ai)
	a = m.M
	jj = ru
dc:
	jk = 0
	if jk <= jj {
		goto dd
	}
	jl = 0
	j = jl
	k = 358
	l = ai
	n = i
	o = jl
	p = d
	q = jk
	r = h
	goto b
db:
	rv = m.Env.PyObject_SetItem(m, d, ji, ai)
	a = m.M
	jj = rv
	goto dc
dd:
	jm = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < jm {
		goto aV
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = jn
	if jn != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aV:
	dn = 0
	rw = m.G1
	rx = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[190])))
	I = Fn8514(m, i, rx, h, d, dn, dn)
	a = m.M
	if I == 0 {
		D = 289
		E = i
		F = d
		G = dn
		H = h
		goto e
	}
	ry = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	jo = 288
	rz = m.G1
	rA = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[218])))
	bG = Fn8510(m, rA)
	a = m.M
	if bG != 0 {
		goto cN
	}
	jp = jo
	jq = I
	jr = i
	js = d
	goto cM
cO:
	jw = 0
	jx = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[167])))
	rC = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[190])))
	rD = m.Env.PyDict_SetItem(m, rB, rC, a2)
	a = m.M
	if !(jw <= rD) {
		j = jw
		k = 289
		l = I
		n = i
		o = 0
		p = d
		q = a2
		r = h
		goto b
	}
	jy = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < jy {
		goto aW
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = jz
	if jz != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aW:
	jA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < jA {
		goto aX
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = jB
	if jB != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aX:
	jC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jC {
		goto aY
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jD
	if jD != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aY:
	jE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jE {
		goto aZ
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = jF
	if jF != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aZ:
	jG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jG {
		goto a0
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = jH
	if jH != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a0:
	jI = 1
	jJ = 392
	rE = m.G1
	rF = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[190])))
	bH = Fn8510(m, rF)
	a = m.M
	if bH == 0 {
		e = jI
		f = jJ
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	a3 = Fn8511(m, bH, c+52, -2147483648, 0)
	a = m.M
	jK = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < jK {
		goto a1
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = jL
	if jL != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
a1:
	if a3 == 0 {
		e = jI
		f = jJ
		goto a
	}
	jM = 0
	jN = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[167])))
	rH = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[191])))
	rI = m.Env.PyDict_SetItem(m, rG, rH, a3)
	a = m.M
	if !(jM <= rI) {
		jU = 392
		jV = jM
		jW = a3
		goto I
	}
	jO = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < jO {
		goto a2
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = jP
	if jP != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
a2:
	a4 = m.Env.PyDict_New(m)
	a = m.M
	if a4 == 0 {
		goto d
	}
	jQ = 0
	jR = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[167])))
	rK = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[273])))
	rL = m.Env.PyDict_SetItem(m, rJ, rK, a4)
	a = m.M
	if !(jQ <= rL) {
		jU = 1
		jV = jQ
		jW = a4
		goto I
	}
	jS = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < jS {
		goto g
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = jT
	if jT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	goto g
a7:
	rT = m.Env.PyErr_Occurred(m)
	a = m.M
	if rT != 0 {
		goto g
	}
	rU = m.G1
	rV = m.G3
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	m.Env.PyErr_SetString(m, rW, rU+61842)
	a = m.M
	goto g
a9:
	kv = 0
	goto ba
}
