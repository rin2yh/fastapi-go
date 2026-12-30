//go:build !arm64 && !amd64

package p30

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p29"
	"unsafe"
)

func Fn342(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G30
	d = m.G31
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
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
	*(*int32)(unsafe.Add(a, uint32(b))) = cm + 94272
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cm + 30144
	oO = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ce
	}
	fz = cm + 6181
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
	oR = m.Env.PyErr_Format(m, oQ, cm+122397, b)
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
	Fn388(m, oE+94216, 1369, oE+2351)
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
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d1 + 94272
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d1 + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d1 + 30144
	sM = m.G10
	sN = *(*int32)(unsafe.Add(a, uint32(sM)))
	sO = m.Env.PyErr_Format(m, sN, d1+122397, b+128)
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
	oH = Fn524(m, l3, l1+l2<<2, b+176, ea, b+160, l2, d6, oG+94272, ea)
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
	fz = cm + 7131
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
	Fn388(m, n4+94216, nV, n4+2351)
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
	lH = 30144
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = lG + lH
	st = m.G25
	su = *(*int32)(unsafe.Add(a, uint32(st)))
	sv = m.Env.PyErr_Format(m, su, lG+59132, b+112)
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
	lt = 30144
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ls + lt
	sp = m.G25
	sq = *(*int32)(unsafe.Add(a, uint32(sp)))
	sr = m.Env.PyErr_Format(m, sq, ls+59132, b+64)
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
	rv = m.Env.PyErr_Format(m, ru, rs+122481, b+80)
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
	jP = 30144
eP:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = jO + jP
	rw = m.G25
	rx = *(*int32)(unsafe.Add(a, uint32(rw)))
	ry = m.Env.PyErr_Format(m, rx, jO+59132, b+96)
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
	jP = 122975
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
	rR = m.Env.PyErr_Format(m, rQ, rO+122481, b+32)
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
	kA = 30144
e2:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kz + kA
	rS = m.G25
	rT = *(*int32)(unsafe.Add(a, uint32(rS)))
	rU = m.Env.PyErr_Format(m, rT, kz+59132, b+48)
	a = m.M
	eP = ky
	eQ = eK
	goto N
e1:
	kA = 122975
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
	lt = 122975
	goto dU
dR:
	lH = 122975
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
	Fn388(m, nG+7285, aD, nG+2351)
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
	q4 = m.Env.PyErr_Format(m, q3, q1+122481, b)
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
	jg = 30144
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jf + jg
	q5 = m.G25
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)))
	q7 = m.Env.PyErr_Format(m, q6, jf+59132, b+16)
	a = m.M
	cB = ey
	goto q
d4:
	jg = 122975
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
	jD = 30144
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jC + jD
	ri = m.G25
	rj = *(*int32)(unsafe.Add(a, uint32(ri)))
	rk = m.Env.PyErr_Format(m, rj, jC+59132, b+32)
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
	jD = 122975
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
func Fn891(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cJ, jr, b, d9, cK, cL, ea, cM, eb, cN, ec, cO, js, jt, ed, ju int32
	var bi, ee, bj, jv, cP, jw, bk, ef, cQ, cR, eg, cS, eh, jx, bl, ei int32
	var aB, jy, ej, ek, jz, jA, jB, e, g, jC, cT, cU, jD, cV, el, jE int32
	var jF, bm, em, en, eo, w, c, ep, d, jG, jH, jI, eq, jJ, jK, cW int32
	var x, bn, er, R, S, es, et, eu, ev, ew, ex, ey, ez, cX, eA, jL int32
	var jM, jN, eB, jO, jP, cY, y, jQ, jR, jS, eC, eD, jT, eE, eF, jU int32
	var jV, jW, eG, jX, eH, eI, jY, jZ, j0, j1, j, T, aC, eJ, eK, eL int32
	var eM, eN, eO, eP, eQ, eR, j2, cZ, j3, aD, eS, eT, j4, j5, j6, eU int32
	var i, eV, aE, h, j7, j8, j9, eW, c0, eX, eY, eZ, e0, ka, kb, kc int32
	var kd, e1, aF, ke, kf, kg, kh, e2, e3, ki, C, e4, e5, e6, D, e7 int32
	var kj, kk, e8, c1, e9, fa, fb, kl, km, kn, ko, kp, kq, kr, ks, aG int32
	var E, k, fc, fd, fe, ff, kt, ku, fg, fh, fi, kv, bo, c2, fj, z int32
	var fk, bp, fl, fm, kw, kx, fn, ky, kz, f, fo, fp, kA, c3, kB, aH int32
	var fq, fr, kC, kD, kE, fs, r, kF, kG, c4, c5, ft, fu, fv, fw, aI int32
	var U, fx, fy, kH, fz, fA, fB, fC, n, fD, fE, kI, c6, kJ, aJ, fF int32
	var fG, kK, kL, kM, fH, s, kN, kO, c7, c8, fI, fJ, fK, fL, aK, V int32
	var fM, fN, kP, fO, fP, fQ, fR, W, fS, kQ, kR, fT, c9, kS, fU, fV int32
	var kT, kU, kV, kW, kX, kY, kZ, k0, fW, fX, k1, o, fY, fZ, f0, f1 int32
	var k2, k3, da, k4, k5, f2, k6, f3, k7, k8, k9, la, F, f4, f5, f6 int32
	var A, db, lb, dc, bq, f7, f8, dd, br, X, B, f9, lc, ld, ga, le int32
	var gb, lf, G, gc, gd, ge, gf, lg, de, lh, aL, gg, gh, li, lj, lk int32
	var gi, t, ll, lm, df, dg, gj, gk, gl, gm, aM, Y, gn, gp, ln, gq int32
	var gr, gs, gt, bs, lo, gu, lp, dh, lq, aN, gv, gw, lr, ls, lt, gx int32
	var p, gy, aO, lu, lv, di, dj, gz, gA, gB, gC, Z, aP, gD, gE, aa int32
	var gF, gG, gH, gI, gJ, gK, gL, bt, dk, gM, gN, gO, gP, gQ, gR, dl int32
	var bu, gS, gT, gU, ab, H, gV, lw, lx, ly, dm, gW, gX, lz, lA, u int32
	var gY, ac, lB, lC, dn, do, gZ, g0, g1, g2, g3, aQ, dp, g4, g5, g6 int32
	var g7, g8, g9, ha, aR, aS, aT, aU, aV, aW, dq, hb, hc, aX, dr, lD int32
	var bv, ds, hd, l, he, lE, dt, lF, bw, hf, hg, lG, lH, lI, hh, hi int32
	var hj, lJ, du, lK, aY, hk, hl, lL, lM, lN, hm, v, lO, lP, dv, dw int32
	var hn, ho, hp, hq, aZ, ad, hr, hs, ae, ht, hu, hv, hw, a0, dx, af int32
	var a1, hx, hy, hz, a2, a3, hA, hB, I, lQ, lR, bx, dy, hC, hD, hE int32
	var hF, hG, ag, hH, a4, ah, hI, hJ, hK, hL, hM, hN, dz, hO, dA, dB int32
	var hP, hQ, lS, lT, dC, dD, hR, hS, hT, hU, a5, ai, hV, hW, by, hX int32
	var hY, hZ, h0, dE, h1, h2, h3, h4, h5, h6, h7, h8, lU, lV, aj, dF int32
	var h9, ia, ib, lW, lX, lY, lZ, l4, l5, l6, l7, ic, id, l8, ak, a6 int32
	var ie, ig, ih, ii, bz, bA, bB, bC, bD, bE, bF, ij, ik, il, im, in int32
	var io, ip, dG, dH, dI, dJ, dK, dL, dM, dN, iq, a7, bG, bH, bI, dO int32
	var dP, dQ, ir, is, it, iu, iv, iw, ix, iy, iz, bJ, dR, dS, dT, dU int32
	var dV, dW, bK, dX, dY, iA, iB, bL, bM, bN, bO, bP, bQ, bR, bS, iC int32
	var iD, a8, a9, ba, bb, bc, bd, be, al, am, J, bT, bU, bV, bW, bX int32
	var bY, bZ, b0, iE, iF, iG, iH, dZ, d0, d1, d2, d3, d4, d5, d6, b1 int32
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, iI, iJ, cc, cd, ce, cf int32
	var cg, ch, ci, cj, ck, cl, iK, iL, iM, an, ao, ap, aq, cm, ar, as int32
	var at, au, av, aw, ax, ay, cn, az, bf, co, cp, d7, cq, cr, aA, cs int32
	var ct, iN, iO, iP, iQ, iR, iS, iT, d8, cu, cv, cw, cx, cy, cz, cA int32
	var cB, iU, iV, K, q, L, N, O, P, Q, iW, iX, iY, iZ, i0, i1 int32
	var i2, i3, i4, i5, cC, i6, i7, cD, i8, i9, cE, ja, jb, jc, cF, l9 int32
	var ma, mb, cG, jd, je, cH, jf, jg, cI, jh, ji, jj, bg, bh int32
	var mc, md, me, mf, jk, jl, jm, mg, mh, jn, jo, mi, mj, mk, jp, jq int64
	var ml, mm, mn float64
	_, _, _ = jy, jB, mb
	cJ = 0
	jr = m.G0
	b = jr - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	d9 = m.G1
	mc = *(*int64)(unsafe.Add(a, uint32(d9)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(d9)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = md
	if l3 == cJ {
		goto aa
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cK < 0 {
		goto s
	}
	if cK == 0 {
		goto aa
	}
	switch l2 {
	case 0:
		goto ab
	case 1:
		goto ac
	case 2:
		goto ad
	case 3:
		goto bA
	default:
	}
bB:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aB + 61010
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aB + 30144
	jy = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto bC
	}
	ej = aB + 6181
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ej
	if l2 < 2 {
		goto bE
	}
	ek = 3
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ek
	jz = m.G10
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	jB = m.Env.PyErr_Format(m, jA, aB+122397, b)
	a = m.M
g:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cH == 0 {
		goto t
	}
	jf = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < jf {
		goto t
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = jg
	if jg != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
t:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cI == 0 {
		goto u
	}
	jh = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < jh {
		goto u
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = ji
	if ji != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
u:
	jj = m.G1
	Fn388(m, jj+60999, 5807, jj+2351)
	a = m.M
	bg = 0
	bh = b
h:
	m.G0 = bh + 112
	return bg
s:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cG == 0 {
		goto g
	}
	jd = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < jd {
		goto g
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = je
	if je != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
	goto g
ae:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = jc
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	cF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cF + 61010
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cF + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cF + 30144
	l9 = m.G10
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	mb = m.Env.PyErr_Format(m, ma, cF+122397, b+32)
	a = m.M
	goto s
b:
	g = *(*int32)(unsafe.Add(a, uint32(b)+68))
	jC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cT
	cU = Fn394(m, jC, g, cT)
	a = m.M
	if cU != 0 {
		goto bG
	}
	bG = cT
	bH = 0
	bI = 5837
v:
	an = bG
	ao = bH
	ap = bI
	aq = 0
c:
	cm = 0
	ar = an
	as = cm
	at = ao
	au = ap
	av = aq
	aw = cm
	ax = cm
	ay = cm
d:
	cn = ar
	az = 0
	bf = b
	co = as
	cp = at
	d7 = au
	cq = av
	cr = aw
	aA = ax
	cs = ay
af:
	ct = *(*int32)(unsafe.Add(a, uint32(bf)+108))
	if ct == 0 {
		goto w
	}
	iN = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < iN {
		goto w
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = iO
	if iO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
w:
	if aA == 0 {
		goto x
	}
	iP = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < iP {
		goto x
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = iQ
	if iQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
x:
	if az == 0 {
		goto y
	}
	iR = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < iR {
		goto y
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = iS
	if iS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
y:
	iT = m.G1
	Fn388(m, iT+60999, d7, iT+2351)
	a = m.M
	d8 = 0
	if cn == d8 {
		K = d8
		q = bf
		L = co
		N = cp
		O = cq
		P = cr
		Q = cs
		goto z
	}
	cu = d8
	cv = cn
	cw = bf
	cx = co
	cy = cp
	cz = cq
	cA = cr
	cB = cs
bH:
	iU = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < iU {
		K = cu
		q = cw
		L = cx
		N = cy
		O = cz
		P = cA
		Q = cB
		goto z
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = iV
	if iV != 0 {
		K = cu
		q = cw
		L = cx
		N = cy
		O = cz
		P = cA
		Q = cB
		goto z
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
	K = cu
	q = cw
	L = cx
	N = cy
	O = cz
	P = cA
	Q = cB
z:
	if N == 0 {
		goto A
	}
	iW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < iW {
		goto A
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = iX
	if iX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
A:
	if O == 0 {
		goto B
	}
	iY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < iY {
		goto B
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = iZ
	if iZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
B:
	if P == 0 {
		goto C
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < i0 {
		goto C
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = i1
	if i1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
C:
	if Q == 0 {
		goto D
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < i2 {
		goto D
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = i3
	if i3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
D:
	if L == 0 {
		goto E
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < i4 {
		goto E
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = i5
	if i5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
E:
	cC = *(*int32)(unsafe.Add(a, uint32(q)+64))
	if cC == 0 {
		goto F
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < i6 {
		goto F
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = i7
	if i7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
F:
	cD = *(*int32)(unsafe.Add(a, uint32(q)+68))
	if cD == 0 {
		goto G
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < i8 {
		goto G
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = i9
	if i9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
G:
	cE = *(*int32)(unsafe.Add(a, uint32(q)+72))
	if cE == 0 {
		bg = K
		bh = q
		goto h
	}
	ja = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < ja {
		bg = K
		bh = q
		goto h
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = jb
	if jb != 0 {
		bg = K
		bh = q
		goto h
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
	bg = K
	bh = q
	goto h
aa:
	switch l2 + -2 {
	case 0:
		cQ = cJ
		goto ag
	case 1:
		goto bI
	default:
		goto bB
	}
ab:
	cO = 0
	js = m.G1
	jt = Fn524(m, l3, l1+l2<<2, b+80, cO, b+64, l2, cK, js+61010, cO)
	a = m.M
	if jt < cO {
		goto s
	}
	ed = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ed != 0 {
		bj = ed
		goto bJ
	}
	ju = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[45])))
	ee = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ee {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = ee + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	bj = bi
bJ:
	if 1 < uint32(l2) {
		e = bj
		goto b
	}
	jv = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if jv == 0 {
		jc = l2
		goto ae
	}
	cP = l2 + 1
	if cP == 2 {
		e = bj
		goto b
	}
	jw = *(*int32)(unsafe.Add(a, uint32(b+64+cP<<2)))
	if jw == 0 {
		jc = cP
		goto ae
	}
	e = bj
	goto b
ac:
	cN = *(*int32)(unsafe.Add(a, uint32(l1)))
	ec = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < ec {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = ec + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cN
	goto ab
ad:
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < eb {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = eb + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cM
	goto ac
bA:
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < ea {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = ea + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cL
	goto ad
ag:
	cR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < eg {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = eg + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(l1)))
	eh = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < eh {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = eh + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cS
	if cQ != 0 {
		e = cQ
		goto b
	}
	jx = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[45])))
	ei = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ei {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = ei + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bl
	e = bl
	goto b
bI:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ef {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = ef + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	cQ = bk
	goto ag
bC:
	ej = aB + 7131
	goto bD
bE:
	ek = 2
	goto bF
ah:
	an = iL
	ao = iK
	ap = en
	aq = iM
	goto c
i:
	cn = cc
	az = cd
	bf = ce
	co = cf
	cp = cg
	d7 = ck
	cq = ch
	cr = ci
	aA = cj
	cs = cl
	goto af
ai:
	iI = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < iI {
		cc = b1
		cd = b2
		ce = b3
		cf = b4
		cg = b5
		ch = b7
		ci = b8
		cj = b9
		ck = ca
		cl = cb
		goto i
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = iJ
	if iJ != 0 {
		cc = b1
		cd = b2
		ce = b3
		cf = b4
		cg = b5
		ch = b7
		ci = b8
		cj = b9
		ck = ca
		cl = cb
		goto i
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	cc = b1
	cd = b2
	ce = b3
	cf = b4
	cg = b5
	ch = b7
	ci = b8
	cj = b9
	ck = ca
	cl = cb
	goto i
aj:
	if d1 == 0 {
		cc = d
		cd = dZ
		ce = b
		cf = d0
		cg = c
		ch = d2
		ci = d3
		cj = d4
		ck = d5
		cl = d6
		goto i
	}
	b1 = d
	b2 = dZ
	b3 = b
	b4 = d0
	b5 = c
	b6 = d1
	b7 = d2
	b8 = d3
	b9 = d4
	ca = d5
	cb = d6
	goto ai
j:
	iE = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < iE {
		goto ak
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = iF
	if iF != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ak:
	if J == 0 {
		goto H
	}
	iG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < iG {
		goto H
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = iH
	if iH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
H:
	dZ = bW
	d0 = bT
	d1 = bU
	d2 = bV
	d3 = bX
	d4 = bY
	d5 = bZ
	d6 = b0
	goto aj
k:
	al = 0
	if a8 == al {
		dZ = al
		d0 = a9
		d1 = ba
		d2 = bb
		d3 = bc
		d4 = al
		d5 = bd
		d6 = be
		goto aj
	}
	am = a8
	J = al
	bT = a9
	bU = ba
	bV = bb
	bW = al
	bX = bc
	bY = al
	bZ = bd
	b0 = be
	goto j
al:
	iC = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < iC {
		a8 = bL
		a9 = bN
		ba = bO
		bb = bP
		bc = bQ
		bd = bR
		be = bS
		goto k
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = iD
	if iD != 0 {
		a8 = bL
		a9 = bN
		ba = bO
		bb = bP
		bc = bQ
		bd = bR
		be = bS
		goto k
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	a8 = bL
	a9 = bN
	ba = bO
	bb = bP
	bc = bQ
	bd = bR
	be = bS
	goto k
am:
	iA = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < iA {
		goto an
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = iB
	if iB != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
an:
	if dS == 0 {
		a8 = dR
		a9 = dT
		ba = dU
		bb = dV
		bc = dW
		bd = dX
		be = dY
		goto k
	}
	bL = dR
	bM = dS
	bN = dT
	bO = dU
	bP = dV
	bQ = dW
	bR = dX
	bS = dY
	goto al
ao:
	bJ = 0
	dR = iv
	dS = iw
	dT = bJ
	dU = ix
	dV = bJ
	dW = bJ
	bK = iy
	dX = iz
	dY = bJ
	goto am
ap:
	iv = ir
	iw = 0
	ix = is
	iy = it
	iz = iu
	goto ao
I:
	ir = 0
	is = dO
	it = dP
	iu = dQ
	goto ap
bG:
	jD = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[27])))
	el = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < el {
		bm = cV
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = el + 1
	jE = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[27])))
	bm = jF
bS:
	em = 0
	en = 5840
	eo = Fn598(m, bm, e)
	a = m.M
	if eo < em {
		iK = bm
		iL = cU
		iM = em
		goto ah
	}
	w = b + 84
	c = bm
	ep = eo
	d = cU
bT:
	if ep == 0 {
		goto aq
	}
	jG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jH = m.G36
	if jG != jH {
		goto bU
	}
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if jI&2 != 0 {
		goto bV
	}
	eq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eq {
		x = d
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eq + 1
	x = d
ar:
	bn = 0
	er = 5840
	R = Fn626(m, e, c, bn)
	a = m.M
	if R == bn {
		dO = bn
		dP = x
		dQ = er
		goto I
	}
	S = m.Env.PyNumber_Lshift(m, x, R)
	a = m.M
	if S != 0 {
		goto bW
	}
	iv = 0
	iw = R
	ix = bn
	iy = x
	iz = er
	goto ao
as:
	a7 = 0
	cn = d
	az = a7
	bf = b
	co = a7
	cp = c
	d7 = 5841
	cq = cX
	cr = a7
	aA = a7
	cs = a7
	goto af
at:
	bG = d
	bH = c
	bI = 5842
	goto v
J:
	iq = 0
	am = dG
	J = dH
	bT = dI
	bU = dJ
	bV = dK
	bW = iq
	bX = dL
	bY = iq
	bZ = dM
	b0 = dN
	goto j
au:
	dG = ij
	dH = ik
	dI = il
	dJ = 0
	dK = im
	dL = in
	dM = io
	dN = ip
	goto J
l:
	bF = 0
	ij = bC
	ik = bF
	il = bF
	im = bD
	in = bF
	io = bE
	ip = bF
	goto au
m:
	bB = 0
	dG = i
	dH = bB
	dI = bB
	dJ = l
	dK = bz
	dL = bB
	dM = bA
	dN = bB
	goto J
bX:
	bz = aE
	bA = 5843
	goto m
n:
	he = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[2])))
	dt = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[46])))
	lF = *(*int32)(unsafe.Add(a, uint32(dt)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, lE, dt, lF)
	a = m.M
	if bw == 0 {
		goto bY
	}
	hf = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < hf {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = hf + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bw
b0:
	hj = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[2])))
	du = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[47])))
	lK = *(*int32)(unsafe.Add(a, uint32(du)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, lJ, du, lK)
	a = m.M
	if aY == 0 {
		goto b1
	}
	hk = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < hk {
		v = aY
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = hk + 1
	v = aY
av:
	lO = *(*int32)(unsafe.Add(a, uint32(v)+4))
	lP = m.G43
	if lO == lP {
		goto b2
	}
	aZ = v
	ad = 0
	hr = w
	hs = -2147483646
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = Fn399(m, aZ, hr, hs)
	a = m.M
	if ad == 0 {
		goto K
	}
	ht = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ht {
		goto K
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hu
	if hu != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
K:
	hv = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hv {
		goto aw
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hw
	if hw != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aw:
	a0 = 5843
	dx = 0
	if ae == dx {
		bz = dx
		bA = a0
		goto m
	}
	af = Fn590(m, g, ae, 0)
	a = m.M
	if af != 0 {
		goto b4
	}
	a1 = 0
	am = i
	J = a1
	bT = a1
	bU = l
	bV = dx
	bW = a1
	bX = a1
	bY = ae
	bZ = a0
	b0 = a1
	goto j
ax:
	if 1073741823 < ds {
		l = bv
		goto n
	}
	hd = ds + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hd
	if hd != 0 {
		l = bv
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	l = bv
	goto n
o:
	if aX != 0 {
		goto b5
	}
	dr = 0
	ij = i
	ik = h
	il = dr
	im = aE
	in = dr
	io = eV
	ip = dr
	goto au
ay:
	dO = 0
	dP = hc
	dQ = 5847
	goto I
az:
	an = d
	ao = c
	ap = 5847
	aq = hb
	goto c
L:
	e4 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if e4 == -1 {
		hc = C
		goto ay
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < e5 {
		goto aA
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = e6
	if e6 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aA:
	D = m.Env.PyLong_FromSsize_t(m, e4*-10)
	a = m.M
	if D == 0 {
		goto aB
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kj = m.G36
	kk = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[48])))
	if e7 != kj {
		goto b6
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c1&1 == 0 {
		goto b7
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e9 {
		E = e
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = e9 + 1
	E = e
aC:
	k = m.Env.PyNumber_FloorDivide(m, D, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	if k != 0 {
		goto b8
	}
	ir = E
	is = 0
	it = D
	iu = 5847
	goto ap
b9:
	ki = m.Env.PyLong_FromLong(m, aF<<1)
	a = m.M
	aX = ki
	goto o
aD:
	kg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	kh = m.G17
	if kg != kh {
		goto ca
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < e2 {
		C = g
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = e2 + 1
	C = g
	goto L
aE:
	eR = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[2])))
	cZ = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[49])))
	j3 = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, j2, cZ, j3)
	a = m.M
	if aD == 0 {
		goto cb
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eS {
		i = aD
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = eS + 1
	i = aD
aF:
	eV = 5842
	aE = 0
	h = Fn572(m, g, d, aE)
	a = m.M
	if h == aE {
		bC = i
		bD = aE
		bE = eV
		goto l
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	j8 = m.G36
	j9 = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[29])))
	if j7 != j8 {
		goto aG
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if c0&1 == 0 {
		goto cc
	}
	eX = *(*int32)(unsafe.Add(a, uint32(h)))
	if eX <= 1073741823 {
		goto cd
	}
	l = h
	goto n
aq:
	cX = 0
	eA = Fn675(m, c, e)
	a = m.M
	if eA < cX {
		goto as
	}
	if eA == 0 {
		goto aD
	}
	jL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jM = m.G36
	if jL != jM {
		goto ce
	}
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if jN&2 != 0 {
		goto cf
	}
	eB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eB {
		y = d
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eB + 1
	y = d
aH:
	jQ = m.G5
	if c == jQ {
		goto cg
	}
	jR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jS = m.G36
	if jR != jS {
		goto M
	}
	eC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(eC) {
		goto ch
	}
	eD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(eD) {
		goto aI
	}
	jT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eE = jT * (1 - eD&3)
	if eE != 0 {
		goto ci
	}
	eF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eF {
		j = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eF + 1
	j = c
a:
	if j != 0 {
		goto cj
	}
	bC = y
	bD = 0
	bE = 5841
	goto l
aJ:
	if cW == 0 {
		bG = d
		bH = c
		bI = en
		goto v
	}
	x = cW
	goto ar
bU:
	jK = m.Env.PyNumber_Absolute(m, d)
	a = m.M
	cW = jK
	goto aJ
bV:
	jJ = Fn596(m, d)
	a = m.M
	cW = jJ
	goto aJ
bW:
	es = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < es {
		goto aK
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = et
	if et != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aK:
	eu = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eu {
		goto aL
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ev
	if ev != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aL:
	ew = 0
	ex = Fn574(m, S, g)
	a = m.M
	if !(ew <= ex) {
		bC = S
		bD = ew
		bE = 5840
		goto l
	}
	ey = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ey {
		goto aM
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ez
	if ez != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aM:
	if ex != 0 {
		goto aE
	}
	goto aq
aN:
	if cY == 0 {
		goto as
	}
	y = cY
	goto aH
ce:
	jP = m.Env.PyNumber_Absolute(m, d)
	a = m.M
	cY = jP
	goto aN
cf:
	jO = Fn596(m, d)
	a = m.M
	cY = jO
	goto aN
cg:
	j0 = m.G5
	j1 = m.Env.PyNumber_Subtract(m, j0, e)
	a = m.M
	j = j1
	goto a
M:
	jZ = Fn421(m, c, e, 0)
	a = m.M
	j = jZ
	goto a
aI:
	jX = m.G36
	eH = *(*int32)(unsafe.Add(a, uint32(jX)+48))
	if eH == 0 {
		goto M
	}
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+4))
	if eI == 0 {
		goto M
	}
	jY = m.T0[eI].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	j = jY
	goto a
ch:
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if jW&1 == 0 {
		goto aI
	}
	eG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eG {
		j = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eG + 1
	j = c
	goto a
ci:
	jU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	jV = m.Env.PyLong_FromSsize_t(m, jU*(1-eC&3)-eE)
	a = m.M
	j = jV
	goto a
cj:
	T = m.Env.PyNumber_Rshift(m, y, j)
	a = m.M
	if T == 0 {
		aC = 0
		bL = y
		bM = j
		bN = aC
		bO = aC
		bP = aC
		bQ = aC
		bR = 5841
		bS = aC
		goto al
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eJ {
		goto aO
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eK
	if eK != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aO:
	eL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eL {
		goto aP
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eM
	if eM != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aP:
	eN = 0
	eO = Fn574(m, T, g)
	a = m.M
	if !(eN <= eO) {
		dO = eN
		dP = T
		dQ = 5841
		goto I
	}
	eP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eP {
		goto aQ
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eQ
	if eQ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aQ:
	if eO == 0 {
		goto aD
	}
	goto aE
cb:
	eT = m.Env.PyErr_Occurred(m)
	a = m.M
	if eT == 0 {
		goto ck
	}
	j4 = m.G11
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	j6 = m.Env.PyErr_GivenExceptionMatches(m, eT, j5)
	a = m.M
	if j6 == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ck:
	eU = Fn410(m, cZ)
	a = m.M
	if eU == 0 {
		goto at
	}
	i = eU
	goto aF
aG:
	kf = m.Env.PyNumber_Lshift(m, h, eW)
	a = m.M
	aX = kf
	goto o
cc:
	eZ = c0 & 2
	e0 = int32(uint32(c0) >> 3)
	if e0 == 1 {
		goto cl
	}
	if e0 != 2 {
		goto cm
	}
	me = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	mf = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	jk = me<<30 | mf
	if eZ != 0 {
		goto cn
	}
	jl = jk
co:
	jm = jl
cp:
	ke = m.Env.PyLong_FromLongLong(m, jm<<1)
	a = m.M
	aX = ke
	goto o
cd:
	eY = eX + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = eY
	bv = h
	ds = eY
	goto ax
cl:
	e1 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if eZ != 0 {
		goto cq
	}
	aF = e1
cr:
	if aF < 0 {
		goto aG
	}
	if uint32(aF) < 1073741824 {
		goto b9
	}
	jm = base.I64_extend_i32_u(aF)
	goto cp
cm:
	ka = m.G36
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+48))
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+44))
	kd = m.T0[kc].(func(*base.Module, int32, int32) int32)(m, h, eW)
	a = m.M
	aX = kd
	goto o
cn:
	jl = 0 - jk
	goto co
cq:
	aF = 0 - e1
	goto cr
ca:
	e3 = m.Env.PyObject_Str(m, g)
	a = m.M
	if e3 != 0 {
		C = e3
		goto L
	}
	hb = cX
	goto az
aB:
	bG = d
	bH = c
	bI = 5847
	goto v
p:
	if aG == 0 {
		hc = D
		goto ay
	}
	E = aG
	goto aC
b6:
	kq = m.G35
	if e7 != kq {
		goto cs
	}
	ml = *(*float64)(unsafe.Add(a, uint32(e)+8))
	kr = m.Env.PyFloat_FromDouble(m, base.F64_mul(ml, float64(3)))
	a = m.M
	aG = kr
	goto p
b7:
	if c1&-8 != 8 {
		goto ct
	}
	fa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if c1&2 != 0 {
		goto cu
	}
	fb = fa
cv:
	kl = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(fb)*3)
	a = m.M
	aG = kl
	goto p
ct:
	km = m.G36
	kn = *(*int32)(unsafe.Add(a, uint32(km)+48))
	ko = *(*int32)(unsafe.Add(a, uint32(kn)+8))
	kp = m.T0[ko].(func(*base.Module, int32, int32) int32)(m, e8, e)
	a = m.M
	aG = kp
	goto p
cu:
	fb = 0 - fa
	goto cv
cs:
	ks = m.Env.PyNumber_Multiply(m, e8, e)
	a = m.M
	aG = ks
	goto p
b8:
	fc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fc {
		goto aR
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fd
	if fd != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aR:
	fe = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fe {
		goto aS
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ff
	if ff != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aS:
	kt = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ku = m.G36
	if kt != ku {
		goto cw
	}
	fg = *(*int32)(unsafe.Add(a, uint32(k)))
	if fg <= 1073741823 {
		goto cx
	}
	z = k
N:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fk
	bp = m.Env.PyNumber_Negative(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp
	if bp != 0 {
		goto cy
	}
	bC = z
	bD = fk
	bE = 5847
	goto l
aT:
	if 1073741823 < c2 {
		z = bo
		goto N
	}
	fj = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fj
	if fj != 0 {
		z = bo
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	z = bo
	goto N
cw:
	fi = m.Env.PyNumber_Long(m, k)
	a = m.M
	if fi == 0 {
		goto aB
	}
	kv = *(*int32)(unsafe.Add(a, uint32(k)))
	bo = fi
	c2 = kv
	goto aT
cx:
	fh = fg + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = fh
	bo = k
	c2 = fh
	goto aT
cy:
	fl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fl {
		goto aU
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fm
	if fm != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aU:
	kw = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	kx = m.G36
	if kw == kx {
		f = bp
		goto cz
	}
	fn = 0
	ky = Fn707(m, b+108)
	a = m.M
	if ky < fn {
		hb = fn
		goto az
	}
	kz = *(*int32)(unsafe.Add(a, uint32(b)+108))
	f = kz
cz:
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fo
	fp = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[2])))
	c3 = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[47])))
	kB = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, kA, c3, kB)
	a = m.M
	if aH == fo {
		goto cA
	}
	fq = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fq {
		r = aH
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = fq + 1
	r = aH
aV:
	kF = *(*int32)(unsafe.Add(a, uint32(r)+4))
	kG = m.G43
	if kF == kG {
		goto cB
	}
	aI = r
	U = 0
	fx = -2147483646
	fy = w
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
	kH = Fn399(m, aI, fy, fx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = kH
	if U == 0 {
		goto O
	}
	fz = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fz {
		goto O
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fA
	if fA != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
O:
	fB = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fB {
		goto aW
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fC
	if fC != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aW:
	n = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if n == 0 {
		goto P
	}
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fD
	fE = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[2])))
	c6 = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[49])))
	kJ = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, kI, c6, kJ)
	a = m.M
	if aJ == fD {
		goto cD
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fF {
		s = aJ
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fF + 1
	s = aJ
aX:
	kN = *(*int32)(unsafe.Add(a, uint32(s)+4))
	kO = m.G43
	if kN == kO {
		goto cE
	}
	aK = s
	V = 0
	fM = -2147483646
	fN = w
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V
	kP = Fn399(m, aK, fN, fM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = kP
	if V == 0 {
		goto Q
	}
	fO = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fO {
		goto Q
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fP
	if fP != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
Q:
	fQ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fQ {
		goto aY
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fR
	if fR != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aY:
	W = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if W == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	fS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kQ = m.G36
	kR = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[29])))
	if fS != kQ {
		goto cG
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if c9&1 == 0 {
		goto cH
	}
	kS = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	o = kS
e:
	fY = 5850
	if o != 0 {
		goto cI
	}
	fZ = 0
	ar = d
	as = fZ
	at = c
	au = fY
	av = f
	aw = n
	ax = fZ
	ay = W
	goto d
P:
	an = d
	ao = c
	ap = 5848
	aq = f
	goto c
cA:
	fr = m.Env.PyErr_Occurred(m)
	a = m.M
	if fr == 0 {
		goto cJ
	}
	kC = m.G11
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	kE = m.Env.PyErr_GivenExceptionMatches(m, fr, kD)
	a = m.M
	if kE == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cJ:
	fs = Fn410(m, c3)
	a = m.M
	if fs == 0 {
		goto P
	}
	r = fs
	goto aV
cB:
	c4 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ft = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < ft {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = ft + 1
cK:
	fu = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < fu {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = fu + 1
cL:
	fv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fv {
		goto aZ
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fw
	if fw != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aZ:
	aI = c4
	U = c5
	fx = 3
	fy = b + 80
	goto cC
R:
	dq = 0
	ar = d
	as = dq
	at = c
	au = 5849
	av = f
	aw = n
	ax = dq
	ay = dq
	goto d
cD:
	fG = m.Env.PyErr_Occurred(m)
	a = m.M
	if fG == 0 {
		goto cM
	}
	kK = m.G11
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	kM = m.Env.PyErr_GivenExceptionMatches(m, fG, kL)
	a = m.M
	if kM == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cM:
	fH = Fn410(m, c6)
	a = m.M
	if fH == 0 {
		goto R
	}
	s = fH
	goto aX
cE:
	c7 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	fI = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < fI {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = fI + 1
cN:
	fJ = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < fJ {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = fJ + 1
cO:
	fK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fK {
		goto a0
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fL
	if fL != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a0:
	aK = c7
	V = c8
	fM = 3
	fN = b + 80
	goto cF
cP:
	fW = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if fU != 0 {
		goto cQ
	}
	fX = fW
cR:
	k1 = m.Env.PyLong_FromLong(m, fX+-1)
	a = m.M
	o = k1
	goto e
cG:
	kY = m.G35
	if fS != kY {
		goto cS
	}
	mm = *(*float64)(unsafe.Add(a, uint32(f)+8))
	kZ = m.Env.PyFloat_FromDouble(m, base.F64_add(mm, float64(-1)))
	a = m.M
	o = kZ
	goto e
cH:
	fU = c9 & 2
	fV = int32(uint32(c9) >> 3)
	if fV == 1 {
		goto cP
	}
	if fV != 2 {
		goto cT
	}
	mg = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	mh = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	jn = mg<<30 | mh
	if fU != 0 {
		goto cU
	}
	jo = jn
cV:
	kT = m.Env.PyLong_FromLongLong(m, jo+-1)
	a = m.M
	o = kT
	goto e
cT:
	kU = m.G36
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+48))
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+4))
	kX = m.T0[kW].(func(*base.Module, int32, int32) int32)(m, f, fT)
	a = m.M
	o = kX
	goto e
cU:
	jo = 0 - jn
	goto cV
cS:
	k0 = m.Env.PyNumber_Subtract(m, f, fT)
	a = m.M
	o = k0
	goto e
cQ:
	fX = 0 - fW
	goto cR
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	f0 = m.G1
	mi = *(*int64)(unsafe.Add(a, uint32(f0)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = mi
	f1 = b + 80 | 4
	k2 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[50])))
	k3 = m.G53
	da = *(*int32)(unsafe.Add(a, uint32(k3)+4))
	if k2 != da {
		goto cW
	}
	f2 = 24
cX:
	k6 = m.G53
	f3 = *(*int32)(unsafe.Add(a, uint32(k6+f2)))
	if f3 == 0 {
		goto a1
	}
	k7 = m.G53
	k8 = m.T0[f3].(func(*base.Module, int32, int32, int32, int32) int32)(m, k7, f1, -2147483645, 0)
	a = m.M
	F = k8
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	f4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < f4 {
		goto a2
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = f5
	if f5 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
a2:
	f6 = 0
	if F == f6 {
		goto a3
	}
	A = m.Env.PyObject_GetIter(m, F)
	a = m.M
	if A == 0 {
		goto a3
	}
	db = 5850
	lb = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(lb)+112))
	if dc != 0 {
		goto cZ
	}
	bq = 0
	aR = bq
	aS = bq
	aT = bq
	aU = bq
	aV = db
	aW = W
q:
	dR = aR
	dS = aS
	dT = aT
	dU = aU
	dV = f
	dW = n
	bK = A
	dX = aV
	dY = aW
	goto am
a1:
	k9 = m.G53
	la = m.Env.PyObject_VectorcallDict(m, k9, f1, int32(-2147483645), int32(0))
	a = m.M
	F = la
	goto cY
cW:
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(da)+85)))
	if k4&8 == 0 {
		goto a1
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(da)+28))
	f2 = k5
	goto cX
a3:
	ar = d
	as = f6
	at = c
	au = fY
	av = f
	aw = n
	ax = 0
	ay = W
	goto d
cZ:
	f7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < f7 {
		goto a4
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = f8
	if f8 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
a4:
	dd = m.T0[dc].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dd
	if dd != 0 {
		goto c0
	}
	ab = 0
	H = W
c1:
	gV = m.Env.PyErr_Occurred(m)
	a = m.M
	if gV == 0 {
		goto a5
	}
	lw = m.G22
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	ly = Fn440(m, gV, lx)
	a = m.M
	if ly != 0 {
		goto c2
	}
	dm = 0
	aR = dm
	aS = dm
	aT = ab
	aU = dm
	aV = db
	aW = H
	goto q
c0:
	br = dd
	X = 0
	B = W
c3:
	f9 = m.G5
	if br == f9 {
		G = f9
		goto S
	}
	lc = *(*int32)(unsafe.Add(a, uint32(br)+4))
	ld = m.G36
	if lc == ld {
		G = br
		goto S
	}
	ga = 0
	le = Fn707(m, b+108)
	a = m.M
	if ga <= le {
		goto c4
	}
	gb = 0
	aR = gb
	aS = gb
	aT = X
	aU = ga
	aV = db
	aW = B
	goto q
a6:
	aR = gS
	aS = 0
	aT = G
	aU = gT
	aV = gU
	aW = B
	goto q
r:
	gS = 0
	gT = bu
	gU = 5851
	goto a6
c5:
	bu = 0
	goto r
S:
	if X == 0 {
		goto T
	}
	gc = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gc {
		goto T
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gd
	if gd != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
T:
	ge = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ge
	gf = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[2])))
	de = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[49])))
	lh = *(*int32)(unsafe.Add(a, uint32(de)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, lg, de, lh)
	a = m.M
	if aL == ge {
		goto c6
	}
	gg = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gg {
		t = aL
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = gg + 1
	t = aL
a7:
	ll = *(*int32)(unsafe.Add(a, uint32(t)+4))
	lm = m.G43
	if ll == lm {
		goto c7
	}
	aM = t
	Y = 0
	gn = -2147483646
	gp = w
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Y
	ln = Fn399(m, aM, gp, gn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ln
	if Y == 0 {
		goto U
	}
	gq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gq {
		goto U
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gr
	if gr != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
U:
	gs = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gs {
		goto a8
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gt
	if gt != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
a8:
	bs = 0
	lo = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if lo == bs {
		bu = bs
		goto r
	}
	gu = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[2])))
	dh = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[49])))
	lq = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, lp, dh, lq)
	a = m.M
	if aN == 0 {
		goto c9
	}
	gv = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gv {
		p = aN
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = gv + 1
	p = aN
a9:
	gy = 0
	aO = Fn572(m, n, B, gy)
	a = m.M
	if aO != 0 {
		goto da
	}
	aR = 0
	aS = p
	aT = G
	aU = gy
	aV = 5851
	aW = B
	goto q
c4:
	lf = *(*int32)(unsafe.Add(a, uint32(b)+108))
	G = lf
	goto S
V:
	goto c5
c6:
	gh = m.Env.PyErr_Occurred(m)
	a = m.M
	if gh == 0 {
		goto db
	}
	li = m.G11
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	lk = m.Env.PyErr_GivenExceptionMatches(m, gh, lj)
	a = m.M
	if lk == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
db:
	gi = Fn410(m, de)
	a = m.M
	if gi == 0 {
		goto V
	}
	t = gi
	goto a7
c7:
	df = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(t)+12))
	gj = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < gj {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = gj + 1
dc:
	gk = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < gk {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = gk + 1
dd:
	gl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gl {
		goto ba
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gm
	if gm != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ba:
	aM = df
	Y = dg
	gn = 3
	gp = b + 80
	goto c8
c9:
	gw = m.Env.PyErr_Occurred(m)
	a = m.M
	if gw == 0 {
		goto de
	}
	lr = m.G11
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	lt = m.Env.PyErr_GivenExceptionMatches(m, gw, ls)
	a = m.M
	if lt == 0 {
		bu = bs
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
de:
	gx = Fn410(m, dh)
	a = m.M
	if gx == 0 {
		bu = bs
		goto r
	}
	p = gx
	goto a9
da:
	lu = *(*int32)(unsafe.Add(a, uint32(p)+4))
	lv = m.G43
	if lu == lv {
		goto df
	}
	Z = 0
	aP = p
	gD = -2147483646
	gE = w
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	aa = Fn399(m, aP, gE, gD)
	a = m.M
	if Z == 0 {
		goto W
	}
	gF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gF {
		goto W
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gG
	if gG != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
W:
	gH = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gH {
		goto bb
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gI
	if gI != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bb:
	gJ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gJ {
		goto bc
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gK
	if gK != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bc:
	if aa == 0 {
		goto V
	}
	gL = 0
	bt = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dk = Fn394(m, bt, aa, gL)
	a = m.M
	if dk != 0 {
		goto dh
	}
	gS = gL
	gT = aa
	gU = 5851
	goto a6
df:
	di = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(p)+12))
	gz = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < gz {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = gz + 1
di:
	gA = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < gA {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = gA + 1
dj:
	gB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gB {
		goto bd
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gC
	if gC != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bd:
	Z = dj
	aP = di
	gD = 3
	gE = b + 80
	goto dg
dh:
	gM = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gM {
		goto be
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gN
	if gN != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
be:
	gO = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gO {
		goto bf
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gP
	if gP != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bf:
	gQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gQ {
		goto bg
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gR
	if gR != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bg:
	dl = m.T0[dc].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dl
	if dl == 0 {
		ab = G
		H = dk
		goto c1
	}
	br = dl
	X = G
	B = dk
	goto c3
a5:
	gW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gW {
		goto bh
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gX
	if gX != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bh:
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[49])))
	u = Fn382(m, lA)
	a = m.M
	if u != 0 {
		goto dk
	}
	ar = d
	as = ab
	at = c
	au = 5853
	av = f
	aw = n
	ax = 0
	ay = H
	goto d
c2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a5
dk:
	gY = 0
	ac = Fn572(m, H, d, gY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	if ac == 0 {
		b1 = d
		b2 = 0
		b3 = b
		b4 = ab
		b5 = c
		b6 = u
		b7 = f
		b8 = n
		b9 = gY
		ca = 5853
		cb = H
		goto ai
	}
	lB = *(*int32)(unsafe.Add(a, uint32(u)+4))
	lC = m.G43
	if lB == lC {
		goto dl
	}
	g3 = -2147483646
	aQ = u
	dp = 0
	g4 = w
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dp
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ac
	g5 = Fn399(m, aQ, g4, g3)
	a = m.M
	Fn368(m, dp)
	a = m.M
	g6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < g6 {
		goto bi
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = g7
	if g7 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bi:
	g8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < g9 {
		goto bj
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ha
	if ha != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bj:
	if g5 != 0 {
		cu = g5
		cv = d
		cw = b
		cx = ab
		cy = c
		cz = f
		cA = n
		cB = H
		goto bH
	}
	ar = d
	as = ab
	at = c
	au = 5853
	av = f
	aw = n
	ax = g8
	ay = H
	goto d
dl:
	dn = *(*int32)(unsafe.Add(a, uint32(u)+8))
	do = *(*int32)(unsafe.Add(a, uint32(u)+12))
	gZ = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < gZ {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = gZ + 1
dn:
	g0 = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < g0 {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = g0 + 1
do:
	g1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < g1 {
		goto bk
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = g2
	if g2 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bk:
	g3 = 3
	aQ = dn
	dp = do
	g4 = b + 80
	goto dm
b5:
	lD = *(*int32)(unsafe.Add(a, uint32(h)))
	bv = aX
	ds = lD
	goto ax
X:
	goto bX
bY:
	hg = m.Env.PyErr_Occurred(m)
	a = m.M
	if hg == 0 {
		goto bl
	}
	lG = m.G11
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	lI = m.Env.PyErr_GivenExceptionMatches(m, hg, lH)
	a = m.M
	if lI != 0 {
		goto dp
	}
	hh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hh
	bz = hh
	bA = 5843
	goto m
bl:
	hi = Fn410(m, dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hi
	if hi == 0 {
		goto X
	}
	goto b0
dp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bl
b1:
	hl = m.Env.PyErr_Occurred(m)
	a = m.M
	if hl == 0 {
		goto dq
	}
	lL = m.G11
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	lN = m.Env.PyErr_GivenExceptionMatches(m, hl, lM)
	a = m.M
	if lN == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dq:
	hm = Fn410(m, du)
	a = m.M
	if hm == 0 {
		goto X
	}
	v = hm
	goto av
b2:
	dv = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(v)+12))
	hn = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < hn {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = hn + 1
dr:
	ho = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < ho {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = ho + 1
ds:
	hp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hp {
		goto bm
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hq
	if hq != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bm:
	aZ = dv
	ad = dw
	hr = b + 80
	hs = 3
	goto b3
b4:
	hx = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hx {
		goto bn
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hy
	if hy != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bn:
	hz = 0
	a2 = Fn572(m, g, af, hz)
	a = m.M
	if a2 == 0 {
		a3 = 0
		am = i
		J = a3
		bT = a3
		bU = l
		bV = hz
		bW = af
		bX = a3
		bY = a3
		bZ = a0
		b0 = a3
		goto j
	}
	hA = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hA {
		goto bo
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hB
	if hB != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bo:
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	lQ = *(*int32)(unsafe.Add(a, uint32(I)+4))
	lR = m.G43
	if lQ == lR {
		goto dt
	}
	hG = -2147483646
	ag = 0
	hH = w
	a4 = I
du:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag
	ah = Fn399(m, a4, hH, hG)
	a = m.M
	if ag == 0 {
		goto Y
	}
	hI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hI {
		goto Y
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hJ
	if hJ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
Y:
	hK = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < hK {
		goto bp
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = hL
	if hL != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bp:
	hM = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < hM {
		goto bq
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = hN
	if hN != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bq:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dz
	if ah == dz {
		bz = dz
		bA = a0
		goto m
	}
	hO = 0
	dA = Fn590(m, g, ah, hO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dA
	if dA != 0 {
		goto dv
	}
	dB = 0
	dG = i
	dH = ah
	dI = dB
	dJ = l
	dK = hO
	dL = dB
	dM = a0
	dN = dB
	goto J
dt:
	bx = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(I)+12))
	hC = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < hC {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = hC + 1
dw:
	hD = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hD {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = hD + 1
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bx
	hE = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hE {
		goto br
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hF
	if hF != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
br:
	hG = 3
	ag = dy
	hH = b + 80
	a4 = bx
	goto du
dv:
	hP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hP {
		goto bs
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hQ
	if hQ != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bs:
	lS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	lT = m.G43
	if lS == lT {
		goto dy
	}
	a5 = i
	ai = 0
	hV = -2147483646
	hW = w
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dA
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ai
	by = Fn399(m, a5, hW, hV)
	a = m.M
	if ai == 0 {
		goto Z
	}
	hX = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hX {
		goto Z
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hY
	if hY != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
Z:
	hZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hZ {
		goto bt
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = h0
	if h0 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bt:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	h1 = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < h1 {
		goto bu
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = h2
	if h2 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	h3 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < h3 {
		goto bv
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = h4
	if h4 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bv:
	h5 = 0
	if by != 0 {
		goto dA
	}
	an = d
	ao = c
	ap = 5842
	aq = h5
	goto c
dy:
	dC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	hR = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < hR {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = hR + 1
dB:
	hS = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < hS {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = hS + 1
dC:
	hT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hT {
		goto bw
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hU
	if hU != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bw:
	a5 = dC
	ai = dD
	hV = 3
	hW = b + 80
	goto dz
dA:
	h6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h6 {
		goto bx
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = h7
	if h7 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bx:
	h8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lU = m.G36
	lV = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[29])))
	if h8 != lU {
		goto dD
	}
	dF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dF&1 == 0 {
		goto dE
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < h9 {
		a6 = aj
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = h9 + 1
	a6 = aj
by:
	ie = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ie {
		goto bz
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ig
	if ig != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bz:
	ih = 0
	ii = Fn598(m, a6, e)
	a = m.M
	if ii < ih {
		iK = a6
		iL = by
		iM = ih
		goto ah
	}
	c = a6
	ep = ii
	d = by
	goto bT
f:
	if ak != 0 {
		a6 = ak
		goto by
	}
	an = by
	ao = c
	ap = 5844
	aq = h5
	goto c
dF:
	ic = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ia != 0 {
		goto dG
	}
	id = ic
dH:
	l8 = m.Env.PyLong_FromLong(m, id+1)
	a = m.M
	ak = l8
	goto f
dD:
	l5 = m.G35
	if h8 != l5 {
		goto dI
	}
	mn = *(*float64)(unsafe.Add(a, uint32(c)+8))
	l6 = m.Env.PyFloat_FromDouble(m, base.F64_add(mn, float64(1)))
	a = m.M
	ak = l6
	goto f
dE:
	ia = dF & 2
	ib = int32(uint32(dF) >> 3)
	if ib == 1 {
		goto dF
	}
	if ib != 2 {
		goto dJ
	}
	mj = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	mk = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	jp = mj<<30 | mk
	if ia != 0 {
		goto dK
	}
	jq = jp
dL:
	lW = m.Env.PyLong_FromLongLong(m, jq+1)
	a = m.M
	ak = lW
	goto f
dJ:
	lX = m.G36
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+48))
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	l4 = m.T0[lZ].(func(*base.Module, int32, int32) int32)(m, c, aj)
	a = m.M
	ak = l4
	goto f
dK:
	jq = 0 - jp
	goto dL
dI:
	l7 = m.Env.PyNumber_InPlaceAdd(m, c, aj)
	a = m.M
	ak = l7
	goto f
dG:
	id = 0 - ic
	goto dH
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
	dw = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[51])))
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
	m.Env.PyErr_SetString(m, jz, jx+120303)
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
	*(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[51]))) = l0
	bc = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[52]))) = bc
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
	dB = m.Env.PyImport_AddModuleRef(m, dA+24444)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[53]))) = dB
	if dB == 0 {
		aa = D
		goto f
	}
	dC = m.G1
	dD = m.Env.PyImport_AddModuleRef(m, dC+78359)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[54]))) = dD
	if dD == 0 {
		aa = D
		goto f
	}
	dE = 0
	bU = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[51])))
	jB = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[53])))
	jC = m.Env.PyObject_SetAttrString(m, jA, bU+104043, jB)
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
	jq = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[51])))
	if jq == 0 {
		goto aX
	}
	qq = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[52])))
	if bb^1|base.B2i32(qr == 0) != 0 {
		bT = jq
		goto aY
	}
	du = m.G1
	Fn2018(m, du+42755, ba, du+2120)
	a = m.M
	jr = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[51])))
	if jr == 0 {
		goto e
	}
	bT = jr
aY:
	qs = m.G1
	*(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[51]))) = 0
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
	qy = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[51])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bW + 42760
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bW + 60639
	dG = b + 64
	jE = m.Env.PyOS_snprintf(m, dG, int32(200), bW+90976, b+dF)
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
	*(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[55]))) = dI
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
	dL = m.Env.PyBytes_FromStringAndSize(m, dK+122975, dJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[56]))) = dL
	if dL == 0 {
		c = dJ
		d = D
		e = 0
		goto a
	}
	dM = 0
	dN = m.G1
	dO = m.Env.PyUnicode_FromStringAndSize(m, dN+122975, dM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[57]))) = dO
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
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(jH+282384+bY))))
	ab = dR
	bd = jI | 65280
	T = bY + 1
a4:
	if bd&1 == 0 {
		goto a5
	}
	jJ = m.G1
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(jJ+282384+T))))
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
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(jO+281792+bh))))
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
	dU = jL + 282384 + T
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
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(jM+282384+T+2))))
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
	m.Env.PyErr_SetString(m, qo, qm+89267)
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
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(d2+282320+bk+52))))
	d4 = m.Env.PyBytes_FromStringAndSize(m, az+b6, d3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d2+904228+bk+748))) = d4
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
	*(*int32)(unsafe.Add(a, uint32(jR+904228+bh+180))) = bj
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
	jT = *(*int32)(unsafe.Add(a, uint32(jS+904228+b8)))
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
	*(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[58]))) = ed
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
	*(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[59]))) = ee
	if ee == 0 {
		aa = bl
		goto f
	}
	jX = m.G1
	ef = m.Env.PyLong_FromLong(m, int32(11))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[60]))) = ef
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
	ei = Fn2004(m, 0, eh+662736, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[61]))) = ei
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
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[61])))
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
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[61])))
	el = j3
bo:
	ca = 0
	em = m.G1
	en = Fn2004(m, el, em+662824, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[62]))) = en
	if en == ca {
		goto bp
	}
	eo = m.G1
	ep = 0
	eq = Fn2004(m, ep, eo+662844, ep)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[63]))) = eq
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
	j8 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[61])))
	es = Fn2004(m, j8, cc+663408, er)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[64]))) = es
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
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[65])))
	if kb == 0 {
		goto bs
	}
	et = 0
	cd = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[51])))
	kd = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[66])))
	ke = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[67])))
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
	kh = m.Env.PyDict_GetItemString(m, ce, kg+42760)
	a = m.M
	if kh != 0 {
		goto bt
	}
	eu = 0
	ev = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[51])))
	kj = m.Env.PyDict_SetItemString(m, ce, ev+42760, ki)
	a = m.M
	if kj < eu {
		k = eu
		goto b
	}
bt:
	w = m.G1
	cf = m.G9
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[68]))) = cf
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[69]))) = cf
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[70]))) = cf
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[71]))) = w + 904916
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[72]))) = w + 904824
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[73]))) = w + 904788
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
	ks = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[74])))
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
	kt = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[52])))
	ku = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[74])))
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
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[75])))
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
	ky = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[52])))
	kz = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[75])))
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
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[76])))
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
	kD = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[52])))
	kE = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[76])))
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
	kG = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kG
	kH = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kH
	kI = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = kI
	kJ = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[80])))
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
	eS = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[79])))
	eT = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[78])))
	br = 0
	eU = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[77])))
	ad = Fn2013(m, bq, eU)
	a = m.M
	if ad == br {
		bP = br
		goto i
	}
	kK = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[52])))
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
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[52])))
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
	kT = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[52])))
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
	kV = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kV
	bt = 1
	kW = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[82])))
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
	e4 = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[81])))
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
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[52])))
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
	k1 = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k1
	bw = 1
	k2 = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[84])))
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
	fb = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[83])))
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
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[52])))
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
	k7 = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k7
	W = 1
	k8 = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[86])))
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
	fi = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[85])))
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
	lb = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[52])))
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
	ld = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ld
	le = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = le
	lf = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lf
	lg = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[90])))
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
	fp = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[89])))
	fq = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[88])))
	bD = 0
	fr = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[87])))
	aj = Fn2013(m, bC, fr)
	a = m.M
	if aj == bD {
		bO = bD
		goto j
	}
	lh = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[52])))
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
	lm = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[52])))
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
	lq = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[52])))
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
	ls = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ls
	aD = 1
	lt = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[92])))
	lu = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[93])))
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
	fB = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[91])))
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
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[52])))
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
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[75])))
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
	fI = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[94])))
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
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[95])))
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
	qz = *(*int64)(unsafe.Add(a, uint32(fQ)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = qz
	lI = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[90])))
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
	lX = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[97])))
	aG = 0
	an = Fn2012(m, lX, aG, aG, aG, aG)
	a = m.M
	if an == aG {
		goto ah
	}
	gi = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[52])))
	lZ = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[97])))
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
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[87])))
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
	ms = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ms
	mt = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[99])))
	mu = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[100])))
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
	qA = *(*int64)(unsafe.Add(a, uint32(f4)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = qA
	cJ = 0
	lP = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[101])))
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
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[102])))
	fU = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[96])))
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
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[52])))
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
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[52])))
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
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[102])))
	f7 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[96])))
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
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[52])))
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
	lU = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[52])))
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
	Fn2018(m, bG+42760, 21, bG+2120)
	a = m.M
	Fn2019(m, aF, b+52, b+56, b+40)
	a = m.M
	l9 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[52])))
	ma = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[97])))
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
	mz = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[52])))
	mA = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[103])))
	mB = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[104])))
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
	gv = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[98])))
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
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[52])))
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
	mE = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[89])))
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
	mH = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[105])))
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
	mJ = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[52])))
	mK = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[105])))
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
	mN = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[96])))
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
	mP = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[106])))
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
	mQ = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[52])))
	mR = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[106])))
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
	mU = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[76])))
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
	gQ = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[107])))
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
	m1 = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[52])))
	m2 = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[108])))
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
	m4 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[52])))
	m5 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[109])))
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
	m7 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[110])))
	m8 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[111])))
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
	nb = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[112])))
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
	ne = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[113])))
	nf = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[114])))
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
	nh = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[110])))
	ni = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[115])))
	nj = m.Env.PyDict_SetItem(m, g, nh, ni)
	a = m.M
	if !(0 <= nj) {
		c = g
		d = x
		e = h
		goto a
	}
	g7 = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[112])))
	nl = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[116])))
	nm = m.Env.PyDict_SetItem(m, g, nk, nl)
	a = m.M
	if !(0 <= nm) {
		c = g
		d = x
		e = h
		goto a
	}
	g8 = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[117])))
	no = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[118])))
	np = m.Env.PyDict_SetItem(m, g, nn, no)
	a = m.M
	if !(0 <= np) {
		c = g
		d = x
		e = h
		goto a
	}
	g9 = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[119])))
	nr = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[105])))
	ns = m.Env.PyDict_SetItem(m, g, nq, nr)
	a = m.M
	if !(0 <= ns) {
		c = g
		d = x
		e = h
		goto a
	}
	aI = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[120])))
	nu = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[121])))
	nv = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[52])))
	nw = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[122])))
	c1 = Fn2022(m, aI+662528, 0, nt, nu, nv, nw)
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
	nz = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[52])))
	nA = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[120])))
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
	nD = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[123])))
	nE = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[124])))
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
	nH = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[119])))
	nI = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[125])))
	nJ = m.Env.PyDict_SetItem(m, nG, nH, nI)
	a = m.M
	if nJ < c4 {
		c = c4
		d = bK
		e = au
		goto a
	}
	aJ = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[126])))
	nL = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[121])))
	nM = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[52])))
	nN = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[127])))
	H = Fn2022(m, aJ+662544, 8, nK, nL, nM, nN)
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
	nP = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[52])))
	nQ = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[126])))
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
	nS = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[119])))
	nT = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[125])))
	nU = m.Env.PyDict_SetItem(m, y, nS, nT)
	a = m.M
	if !(0 <= nU) {
		c = y
		d = hx
		e = au
		goto a
	}
	aK = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[128])))
	nW = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[121])))
	nX = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[52])))
	nY = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[129])))
	c7 = Fn2022(m, aK+662560, 8, nV, nW, nX, nY)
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
	n1 = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[52])))
	n2 = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[128])))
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
	n5 = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[130])))
	n6 = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[124])))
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
	n9 = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[119])))
	oa = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[125])))
	ob = m.Env.PyDict_SetItem(m, n8, n9, oa)
	a = m.M
	if ob < da {
		c = da
		d = bL
		e = av
		goto a
	}
	aM = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[131])))
	od = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[121])))
	oe = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[52])))
	of = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[132])))
	I = Fn2022(m, aM+662576, 8, oc, od, oe, of)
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
	oh = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[52])))
	oi = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[131])))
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
	ok = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[119])))
	ol = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[124])))
	om = m.Env.PyDict_SetItem(m, z, ok, ol)
	a = m.M
	if !(0 <= om) {
		c = z
		d = hO
		e = av
		goto a
	}
	aN = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[133])))
	oo = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[121])))
	op = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[52])))
	oq = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[134])))
	dd = Fn2022(m, aN+662592, 0, on, oo, op, oq)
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
	ot = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[52])))
	ou = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[133])))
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
	ox = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[119])))
	oy = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[135])))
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
	oA = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[136])))
	oB = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[121])))
	oC = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[52])))
	oD = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[137])))
	J = Fn2022(m, aQ+662608, hX, oA, oB, oC, oD)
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
	oF = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[52])))
	oG = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[136])))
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
	oI = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[119])))
	oJ = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[135])))
	oK = m.Env.PyDict_SetItem(m, A, oI, oJ)
	a = m.M
	if !(0 <= oK) {
		c = A
		d = h5
		e = aP
		goto a
	}
	aR = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[138])))
	oM = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[121])))
	oN = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[52])))
	oO = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[139])))
	dj = Fn2022(m, aR+662624, 0, oL, oM, oN, oO)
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
	oR = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[52])))
	oS = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[138])))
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
	oV = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[119])))
	oW = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[140])))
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
	oY = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[141])))
	oZ = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[121])))
	o0 = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[52])))
	o1 = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[142])))
	K = Fn2022(m, aT+662640, ie, oY, oZ, o0, o1)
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
	o3 = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[52])))
	o4 = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[141])))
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
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[81])))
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
	o8 = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[143])))
	o9 = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[144])))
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
	pb = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[145])))
	pc = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[146])))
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
	pe = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[119])))
	pf = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[147])))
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
	ph = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[148])))
	pi = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[121])))
	pj = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[52])))
	pk = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[149])))
	Z = Fn2022(m, aU+662656, dp, ph, pi, pj, pk)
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
	po = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[52])))
	pp = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[148])))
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
	pr = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[150])))
	ps = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[151])))
	pt = m.Env.PyDict_SetItem(m, q, pr, ps)
	a = m.M
	if pt < 0 {
		c = q
		d = aW
		e = f
		goto a
	}
	iD = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[119])))
	pv = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[144])))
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
	px = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[152])))
	py = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[121])))
	pz = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[52])))
	pA = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[153])))
	B = Fn2022(m, aX+662672, iE, px, py, pz, pA)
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
	dq = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[154])))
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
	pD = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[52])))
	pE = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[152])))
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
	pG = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[119])))
	pH = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[151])))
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
	pJ = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[155])))
	pK = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[121])))
	pL = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[52])))
	pM = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[156])))
	O = Fn2022(m, aZ+662688, iL, pJ, pK, pL, pM)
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
	pO = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[52])))
	pP = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[155])))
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
	pR = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[150])))
	pS = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[151])))
	pT = m.Env.PyDict_SetItem(m, r, pR, pS)
	a = m.M
	if pT < 0 {
		c = r
		d = a1
		e = f
		goto a
	}
	iR = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[119])))
	pV = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[157])))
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
	pX = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[158])))
	pY = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[121])))
	pZ = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[52])))
	p0 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[159])))
	P = Fn2022(m, a2+662704, iS, pX, pY, pZ, p0)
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
	p2 = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[52])))
	p3 = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[158])))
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
	p5 = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[145])))
	p6 = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[157])))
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
	p8 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[119])))
	p9 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[125])))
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
	qb = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[160])))
	qc = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[121])))
	qd = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[52])))
	qe = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[161])))
	Q = Fn2022(m, a5+662720, i0, qb, qc, qd, qe)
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
	qg = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[52])))
	qh = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[160])))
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
	qj = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[52])))
	qk = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[162])))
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
	m.Env.PyErr_SetString(m, qw, qu+42755)
	a = m.M
	goto e
aZ:
	ju = 0
	goto a0
}
func Fn8835(m *base.Module, l0 int32) int32 {
	a := m.M
	var aC, jN, b, dD, jO, jP, dE, r, bR, jQ, jR, e, dF, jS, dG, jT int32
	var dH, jU, jV, aD, bh, jW, ao, dI, jX, jY, c, dJ, dK, dL, dM, dN int32
	var dO, dP, dQ, bi, dR, dS, dT, dU, dV, dW, ac, dX, bj, jZ, j0, j1 int32
	var j2, ap, dY, j3, j4, bk, dZ, d0, d1, d2, d3, d4, j5, d5, j6, d6 int32
	var j7, j8, ad, aE, cE, V, d7, d8, j9, ka, kb, d9, ea, kc, kd, ke int32
	var cF, eb, kf, kg, kh, ki, ec, kj, ed, kk, kl, cG, km, kn, ko, kp int32
	var ee, cH, bS, ef, eg, eh, ei, ej, ek, el, kq, bT, kr, ks, kt, aq int32
	var em, ku, kv, bl, en, eo, ep, eq, er, es, kw, et, kx, eu, ky, kz int32
	var aF, bm, cI, ar, ev, ew, kA, kB, kC, cJ, ex, kD, kE, kF, kG, kH int32
	var bn, ey, ez, eA, eB, eC, eD, kI, eE, kJ, eF, kK, kL, aG, a5, cK int32
	var ae, eG, kM, kN, kO, kP, eH, eI, kQ, kR, kS, cL, eJ, kT, kU, kV int32
	var kW, kX, bo, eK, eL, eM, eN, eO, eP, eQ, kY, kZ, bU, k0, k1, k2 int32
	var as, eR, k3, k4, bp, eS, eT, eU, eV, k5, eW, k6, eX, k7, k8, aH int32
	var eY, cM, W, eZ, k9, la, lb, lc, e0, e1, ld, le, lf, e2, e3, lg int32
	var lh, li, cN, e4, lj, lk, ll, bq, br, lm, ln, bs, e5, e6, e7, e8 int32
	var e9, fa, fb, lo, bV, lp, lq, lr, at, fc, ls, lt, bt, fd, fe, ff int32
	var fg, fh, bW, lu, lv, d, fi, fj, lw, fk, lx, fl, ly, lz, q, fm int32
	var lA, fn, lB, lC, lD, lE, bu, cO, fo, fp, lF, fq, lG, lH, lI, lJ int32
	var lK, fr, lL, fs, lM, bv, ft, fu, lN, fv, bX, fw, fx, fy, lO, cP int32
	var fz, lP, lQ, bw, lR, fA, lS, fB, lT, lU, af, cQ, cR, lV, fC, lW int32
	var fD, lX, lY, ag, fE, fF, fG, cS, lZ, l1, cT, fH, fI, l2, fJ, l3 int32
	var fK, l4, l5, P, fL, l6, fM, l7, fN, l8, l9, aI, a6, bY, fO, ma int32
	var mb, aJ, fP, fQ, fR, mc, md, J, me, mf, ah, mg, mh, bZ, cU, fS int32
	var fT, fU, fV, bx, fW, cV, fX, fY, Q, fZ, f0, f1, f2, f3, b0, f4 int32
	var cW, mi, mj, cX, b1, f5, cY, cZ, c0, by, ai, f6, f7, f8, f9, mk int32
	var ml, mm, mn, mo, c1, ga, gb, mp, c2, mq, mr, ms, K, b2, mt, mu int32
	var mv, mw, mx, bz, gc, gd, ge, R, gf, gg, gh, gi, gj, gk, c3, my int32
	var mz, mA, L, G, H, mB, gl, mC, mD, gm, mE, gn, mF, mG, S, mH int32
	var gp, mI, mJ, mK, mL, gq, gr, mM, gs, gt, gu, aK, mN, bA, gv, mO int32
	var gw, mP, gx, mQ, mR, aj, c4, mS, gy, mT, gz, mU, mV, aL, c5, gA int32
	var gB, gC, mW, mX, a7, gD, gE, mY, a8, mZ, m0, s, gF, gG, gH, gI int32
	var m1, m2, gJ, gK, b3, gL, m3, gM, b4, gN, gO, bB, m4, m5, m6, m7 int32
	var c6, gP, gQ, m8, m9, na, bC, gR, bD, gS, c7, c8, gT, gU, gV, O int32
	var gW, gX, c9, nb, da, a9, bE, gY, gZ, g0, g1, nc, g2, g3, nd, ne int32
	var nf, b5, ng, nh, au, av, db, ni, nj, nk, nl, nm, g4, g5, aw, ax int32
	var bF, nn, no, np, bG, nq, ay, g6, g7, g8, nr, ns, b6, g9, ha, nt int32
	var b7, nu, nv, nw, nx, ny, hb, nz, nA, nB, nC, hc, hd, nD, he, nE int32
	var hf, nF, X, Y, T, hg, nG, nH, ak, bH, hh, nI, nJ, nK, Z, nL int32
	var hi, nM, hj, nN, nO, al, nP, hk, nQ, hl, nR, nS, az, nT, hm, nU int32
	var hn, nV, nW, aM, nX, nY, b8, b9, ho, hp, hq, hr, bI, hs, ht, dc int32
	var nZ, aN, hu, aa, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, ca, cb int32
	var cc, cd, ce, cf, dd, hF, n0, n1, aO, n2, n3, h, bJ, hG, hH, bK int32
	var n4, n5, U, n6, hI, n7, hJ, n8, n9, am, hK, oa, hL, ob, hM, oc int32
	var od, aP, hN, oe, of, bL, bM, hO, hP, de, df, hQ, hR, cg, ba, aA int32
	var ch, og, aQ, hS, bb, hT, hU, hV, hW, hX, hY, dg, hZ, h0, h1, h2 int32
	var oh, h3, oi, h4, oj, ok, aB, h5, h6, h7, ol, h8, om, h9, on, oo int32
	var aR, dh, di, dj, dk, ia, op, oq, dl, dm, ib, ic, id, ie, bc, ig int32
	var ci, ih, or, aS, ii, bN, ij, ik, il, im, in, io, ip, iq, ir, is int32
	var it, iu, iv, cj, iw, ix, iy, iz, iA, iB, ck, os, ot, bO, iC, iD int32
	var iE, iF, iG, iH, iI, dn, do, bP, aT, bd, iJ, iK, iL, iM, iN, iO int32
	var iP, iQ, iR, iS, ou, ov, ow, ox, cl, cm, cn, ab, iT, iU, be, bf int32
	var bg, N, dp, dq, I, f, g, bQ, iV, iW, iX, iY, iZ, i0, i1, an int32
	var i2, i3, t, i, u, v, w, x, j, k, l, n, o, p, y, z int32
	var A, B, C, D, E, F, co, i4, i5, i6, i7, cp, i8, i9, cq, ja int32
	var jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, dr, ds int32
	var dt, du, dv, dw, dx, dy, dz, dA, dB, dC, cr, cs, ct, cu, cv, cw int32
	var cx, cy, cz, cA, cB, cC, jp, jq, cD, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC int32
	var jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM int32
	_, _, _, _, _ = m7, na, nf, nB, nK
	aC = 0
	jN = m.G0
	b = jN - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aC
	dD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dD {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dD + 1
bd:
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[163])))
	dE = 0
	r = Fn8617(m, jP, dE, dE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = r
	if r != 0 {
		goto be
	}
	i2 = aC
	i3 = 664
bf:
	t = 0
	i = i2
	u = t
	v = i3
	w = t
	x = t
	j = t
	k = t
	l = t
	n = t
	o = t
	p = t
	y = l0
	z = t
	A = t
	B = t
	C = t
	D = t
	E = t
	F = t
b:
	co = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if co == 0 {
		goto i
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < i4 {
		goto i
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = i5
	if i5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
i:
	if p == 0 {
		goto j
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < i6 {
		goto j
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = i7
	if i7 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cp == 0 {
		goto k
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < i8 {
		goto k
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = i9
	if i9 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
k:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if cq == 0 {
		goto l
	}
	ja = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ja {
		goto l
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = jb
	if jb != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
l:
	if i == 0 {
		goto m
	}
	jc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jc {
		goto m
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = jd
	if jd != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	if j == 0 {
		goto n
	}
	je = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < je {
		goto n
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = jf
	if jf != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if k == 0 {
		goto o
	}
	jg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < jg {
		goto o
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = jh
	if jh != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	if l == 0 {
		goto p
	}
	ji = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ji {
		goto p
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = jj
	if jj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if n == 0 {
		goto q
	}
	jk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jk {
		goto q
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jl
	if jl != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	if o == 0 {
		goto r
	}
	jm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jm {
		goto r
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jn
	if jn != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	jo = m.G1
	Fn8628(m, jo+51023, v, jo+726)
	a = m.M
	dr = 0
	ds = u
	dt = w
	du = x
	dv = y
	dw = z
	dx = A
	dy = B
	dz = C
	dA = D
	dB = E
	dC = F
bg:
	if r == 0 {
		cD = dr
		aU = ds
		aV = dt
		aW = du
		aX = dv
		aY = dw
		aZ = dx
		a0 = dy
		a1 = dz
		a2 = dA
		a3 = dB
		a4 = dC
		goto s
	}
	cr = dr
	cs = ds
	ct = dt
	cu = du
	cv = dv
	cw = dw
	cx = dx
	cy = dy
	cz = dz
	cA = dA
	cB = dB
	cC = dC
bh:
	jp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jp {
		cD = cr
		aU = cs
		aV = ct
		aW = cu
		aX = cv
		aY = cw
		aZ = cx
		a0 = cy
		a1 = cz
		a2 = cA
		a3 = cB
		a4 = cC
		goto s
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jq
	if jq != 0 {
		cD = cr
		aU = cs
		aV = ct
		aW = cu
		aX = cv
		aY = cw
		aZ = cx
		a0 = cy
		a1 = cz
		a2 = cA
		a3 = cB
		a4 = cC
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	cD = cr
	aU = cs
	aV = ct
	aW = cu
	aX = cv
	aY = cw
	aZ = cx
	a0 = cy
	a1 = cz
	a2 = cA
	a3 = cB
	a4 = cC
s:
	if aV == 0 {
		goto t
	}
	jr = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < jr {
		goto t
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = js
	if js != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
t:
	if aU == 0 {
		goto u
	}
	jt = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < jt {
		goto u
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ju
	if ju != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
u:
	if a4 == 0 {
		goto v
	}
	jv = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < jv {
		goto v
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = jw
	if jw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
v:
	if a3 == 0 {
		goto w
	}
	jx = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < jx {
		goto w
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = jy
	if jy != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
w:
	if a2 == 0 {
		goto x
	}
	jz = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < jz {
		goto x
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = jA
	if jA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
x:
	if a1 == 0 {
		goto y
	}
	jB = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < jB {
		goto y
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = jC
	if jC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
y:
	if a0 == 0 {
		goto z
	}
	jD = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < jD {
		goto z
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = jE
	if jE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
z:
	if aW == 0 {
		goto A
	}
	jF = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < jF {
		goto A
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = jG
	if jG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
A:
	if aZ == 0 {
		goto B
	}
	jH = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < jH {
		goto B
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = jI
	if jI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
B:
	if aY == 0 {
		goto C
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < jJ {
		goto C
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = jK
	if jK != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
C:
	if aX == 0 {
		goto D
	}
	jL = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < jL {
		goto D
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = jM
	if jM != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
D:
	m.G0 = b + 144
	return cD
be:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bR
	jQ = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[164])))
	e = Fn8617(m, jR, bR, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e
	if e == 0 {
		i2 = bR
		i3 = 665
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	dF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dF {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = dF + 1
bi:
	jS = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[165])))
	jT = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(jT)+72))
	if dH == 0 {
		goto bj
	}
	jU = m.T0[dH].(func(*base.Module, int32, int32) int32)(m, r, dG)
	a = m.M
	aD = jU
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aD
	if aD != 0 {
		goto bl
	}
	bh = 0
	dR = bh
	dS = bh
	dT = bh
	dU = bh
	dV = bh
	dW = r
bm:
	ac = 0
	i = 0
	u = ac
	v = 667
	w = e
	x = ac
	j = dR
	k = dS
	l = dT
	n = dU
	o = dV
	p = dW
	y = l0
	z = ac
	A = ac
	B = ac
	C = ac
	D = ac
	E = ac
	F = ac
	goto b
bj:
	jV = m.Env.PyObject_GetAttr(m, r, dG)
	a = m.M
	aD = jV
	goto bk
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	dX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dX {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dX + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bj = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jZ
	j0 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j0
	j1 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j1
	j2 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j2
	ap = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ap
	if ap == 0 {
		goto bp
	}
	dY = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dY {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dY + 1
bq:
	j3 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[173])))
	bk = m.Env.PyObject_VectorcallMethod(m, j4, b+80, int32(-2147483646), ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bk
	dZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dZ {
		goto N
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d0
	if d0 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	d1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < d1 {
		goto O
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = d2
	if d2 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if bk != 0 {
		goto br
	}
bp:
	f = 0
	g = 668
a:
	bQ = 0
	iV = f
	iW = g
	iX = bQ
	iY = bQ
	iZ = bQ
	i0 = bQ
	i1 = bQ
bs:
	an = 0
	i = iV
	u = c
	v = iW
	w = e
	x = an
	j = iX
	k = iY
	l = iZ
	n = i0
	o = i1
	p = an
	y = l0
	z = an
	A = an
	B = an
	C = an
	D = an
	E = an
	F = an
	goto b
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	jW = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ao
	if ao == 0 {
		dQ = r
		goto bt
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dI {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dI + 1
bu:
	jX = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[167])))
	c = m.Env.PyObject_VectorcallMethod(m, jY, b+80, int32(-2147483647), ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	dJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dJ {
		goto P
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dK
	if dK != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
P:
	dL = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dL {
		goto Q
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dM
	if dM != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
Q:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dO {
		goto R
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dP
	if dP != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	if c != 0 {
		goto bn
	}
	dQ = dN
bt:
	bi = 0
	dR = bi
	dS = bi
	dT = bi
	dU = bi
	dV = bi
	dW = dQ
	goto bm
br:
	d3 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < d3 {
		goto S
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = d4
	if d4 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
S:
	j5 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[173])))
	j6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(j6)+72))
	if d6 == 0 {
		goto bv
	}
	j7 = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, c, d5)
	a = m.M
	ad = j7
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ad
	aE = 670
	cE = 0
	if ad == cE {
		f = cE
		g = aE
		goto a
	}
	V = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = V
	if V == 0 {
		f = cE
		g = aE
		goto a
	}
	d7 = 0
	d8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[174])))
	ka = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[175])))
	kb = m.Env.PyDict_SetItem(m, V, j9, ka)
	a = m.M
	if kb < d7 {
		f = d7
		g = aE
		goto a
	}
	d9 = 0
	ea = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[176])))
	kd = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[177])))
	ke = m.Env.PyDict_SetItem(m, V, kc, kd)
	a = m.M
	if ke < d9 {
		f = d9
		g = aE
		goto a
	}
	cF = 0
	eb = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[178])))
	kg = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[179])))
	kh = m.Env.PyDict_SetItem(m, V, kf, kg)
	a = m.M
	if kh < cF {
		f = cF
		g = aE
		goto a
	}
	ki = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[180])))
	kj = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(kj)+64))
	if ed == 0 {
		goto bx
	}
	kk = m.G1
	kl = m.Env.Py_EnterRecursiveCall(m, kk+19140)
	a = m.M
	if kl != 0 {
		goto E
	}
	cG = m.T0[ed].(func(*base.Module, int32, int32, int32) int32)(m, ad, ec, V)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cG == 0 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cG
	bS = cG
bz:
	ef = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ef {
		goto T
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eg
	if eg != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	eh = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eh {
		goto U
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ei
	if ei != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
U:
	ej = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ej {
		goto V
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = ek
	if ek != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	el = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < el {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = el + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	kq = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = kq
	bT = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kr
	ks = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ks
	kt = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = kt
	aq = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aq
	if aq == 0 {
		goto bB
	}
	em = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < em {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = em + 1
bC:
	ku = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[173])))
	bl = m.Env.PyObject_VectorcallMethod(m, kv, b+80, int32(-2147483646), aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bl
	en = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < en {
		goto W
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eo
	if eo != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	ep = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ep {
		goto X
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eq
	if eq != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	if bl != 0 {
		goto bD
	}
bB:
	f = 0
	g = 673
	goto a
bv:
	j8 = m.Env.PyObject_GetAttr(m, c, d5)
	a = m.M
	ad = j8
	goto bw
bx:
	cH = m.Env.PyObject_Call(m, ad, ec, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cH
	if cH == 0 {
		f = cF
		g = aE
		goto a
	}
	bS = cH
	goto bz
E:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ee
	f = ee
	g = aE
	goto a
by:
	km = m.Env.PyErr_Occurred(m)
	a = m.M
	if km != 0 {
		goto E
	}
	kn = m.G1
	ko = m.G12
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	m.Env.PyErr_SetString(m, kp, kn+55227)
	a = m.M
	goto E
bD:
	er = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < er {
		goto Y
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = es
	if es != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
Y:
	kw = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[173])))
	kx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(kx)+72))
	if eu == 0 {
		goto bE
	}
	ky = m.T0[eu].(func(*base.Module, int32, int32) int32)(m, c, et)
	a = m.M
	aF = ky
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aF
	bm = 675
	cI = 0
	if aF == cI {
		f = cI
		g = bm
		goto a
	}
	ar = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ar
	if ar == 0 {
		f = cI
		g = bm
		goto a
	}
	ev = 0
	ew = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[185])))
	kB = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[186])))
	kC = m.Env.PyDict_SetItem(m, ar, kA, kB)
	a = m.M
	if kC < ev {
		f = ev
		g = bm
		goto a
	}
	cJ = 0
	ex = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[178])))
	kE = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[187])))
	kF = m.Env.PyDict_SetItem(m, ar, kD, kE)
	a = m.M
	if kF < cJ {
		f = cJ
		g = bm
		goto a
	}
	kG = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[188])))
	bn = Fn8662(m, aF, kH, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bn
	if bn == 0 {
		f = cJ
		g = bm
		goto a
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ey {
		goto Z
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ez
	if ez != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	eA = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eA {
		goto aa
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eB
	if eB != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	eC = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < eC {
		goto ab
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = eD
	if eD != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
ab:
	kI = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[173])))
	kJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(kJ)+72))
	if eF == 0 {
		goto bG
	}
	kK = m.T0[eF].(func(*base.Module, int32, int32) int32)(m, c, eE)
	a = m.M
	aG = kK
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aG
	a5 = 678
	cK = 0
	if aG == cK {
		f = cK
		g = a5
		goto a
	}
	ae = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ae
	if ae == 0 {
		f = cK
		g = a5
		goto a
	}
	eG = 0
	kM = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[189])))
	kO = m.G36
	kP = m.Env.PyDict_SetItem(m, ae, kN, kO)
	a = m.M
	if kP < eG {
		f = eG
		g = a5
		goto a
	}
	eH = 0
	eI = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[174])))
	kR = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[190])))
	kS = m.Env.PyDict_SetItem(m, ae, kQ, kR)
	a = m.M
	if kS < eH {
		f = eH
		g = a5
		goto a
	}
	cL = 0
	eJ = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[178])))
	kU = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[191])))
	kV = m.Env.PyDict_SetItem(m, ae, kT, kU)
	a = m.M
	if kV < cL {
		f = cL
		g = a5
		goto a
	}
	kW = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[192])))
	bo = Fn8662(m, aG, kX, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bo
	if bo == 0 {
		f = cL
		g = a5
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eK {
		goto ac
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eL
	if eL != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	eM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eM {
		goto ad
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eN
	if eN != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ad:
	eO = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < eO {
		goto ae
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = eP
	if eP != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	eQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eQ {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eQ + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	kY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = kY
	kZ = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = kZ
	bU = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k0
	k1 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k1
	k2 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k2
	as = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = as
	if as == 0 {
		goto bJ
	}
	eR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eR {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = eR + 1
bK:
	k3 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[173])))
	bp = m.Env.PyObject_VectorcallMethod(m, k4, b+80, int32(-2147483646), as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bp
	Fn8602(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	eS = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eS {
		goto af
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eT
	if eT != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if bp != 0 {
		goto bL
	}
bJ:
	f = 0
	g = 680
	goto a
bE:
	kz = m.Env.PyObject_GetAttr(m, c, et)
	a = m.M
	aF = kz
	goto bF
bG:
	kL = m.Env.PyObject_GetAttr(m, c, eE)
	a = m.M
	aG = kL
	goto bH
bL:
	eU = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < eU {
		goto ag
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = eV
	if eV != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
ag:
	k5 = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[173])))
	k6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(k6)+72))
	if eX == 0 {
		goto bM
	}
	k7 = m.T0[eX].(func(*base.Module, int32, int32) int32)(m, c, eW)
	a = m.M
	aH = k7
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aH
	eY = 684
	cM = 0
	if aH == cM {
		f = cM
		g = eY
		goto a
	}
	W = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = W
	if W == 0 {
		bq = cM
		goto e
	}
	eZ = 0
	k9 = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[189])))
	lb = m.G36
	lc = m.Env.PyDict_SetItem(m, W, la, lb)
	a = m.M
	if lc < eZ {
		bq = eZ
		goto e
	}
	e0 = 0
	e1 = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[174])))
	le = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[197])))
	lf = m.Env.PyDict_SetItem(m, W, ld, le)
	a = m.M
	if lf < e0 {
		bq = e0
		goto e
	}
	e2 = 0
	e3 = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[198])))
	lh = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[199])))
	li = m.Env.PyDict_SetItem(m, W, lg, lh)
	a = m.M
	if li < e2 {
		bq = e2
		goto e
	}
	cN = 0
	e4 = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[178])))
	lk = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[200])))
	ll = m.Env.PyDict_SetItem(m, W, lj, lk)
	a = m.M
	if cN <= ll {
		goto bO
	}
	bq = cN
e:
	br = 0
	iV = bq
	iW = 685
	iX = br
	iY = br
	iZ = br
	i0 = br
	i1 = br
	goto bs
bM:
	k8 = m.Env.PyObject_GetAttr(m, c, eW)
	a = m.M
	aH = k8
	goto bN
bO:
	lm = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[201])))
	bs = Fn8662(m, aH, ln, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bs
	if bs == 0 {
		f = cN
		g = eY
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < e5 {
		goto ah
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = e6
	if e6 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	e7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < e7 {
		goto ai
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = e8
	if e8 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ai:
	e9 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < e9 {
		goto aj
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fa
	if fa != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	fb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fb {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fb + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	lo = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = lo
	bV = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lp
	lq = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = lq
	lr = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = lr
	at = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = at
	if at == 0 {
		goto bQ
	}
	fc = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fc {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = fc + 1
bR:
	ls = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[173])))
	bt = m.Env.PyObject_VectorcallMethod(m, lt, b+80, int32(-2147483646), at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bt
	Fn8602(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	fd = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fd {
		goto ak
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fe
	if fe != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	if bt != 0 {
		goto bS
	}
bQ:
	f = 0
	g = 687
	goto a
bS:
	ff = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ff {
		goto al
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = fg
	if fg != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
al:
	fh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fh {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fh + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bW = 0
	lu = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[204])))
	d = m.Env.PyObject_VectorcallMethod(m, lv, b+80, int32(-2147483646), bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d
	Fn8602(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bW
	if d == 0 {
		f = bW
		g = 689
		goto a
	}
	fi = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fi {
		goto am
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fj
	if fj != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
am:
	lw = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[168])))
	lx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(lx)+72))
	if fl == 0 {
		goto bU
	}
	ly = m.T0[fl].(func(*base.Module, int32, int32) int32)(m, d, fk)
	a = m.M
	q = ly
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = q
	fm = 691
	if q == 0 {
		dp = bW
		dq = fm
		goto F
	}
	lA = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[170])))
	if q != fn {
		goto bW
	}
	bX = 1
G:
	fw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fw {
		goto an
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fx
	if fx != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
an:
	fy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fy
	if bX == fy {
		goto bX
	}
	lO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[205])))
	fz = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < fz {
		bw = cP
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = fz + 1
	lP = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[205])))
	bw = lQ
bY:
	lR = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[206])))
	lS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(lS)+72))
	if fB == 0 {
		goto bZ
	}
	lT = m.T0[fB].(func(*base.Module, int32, int32) int32)(m, e, fA)
	a = m.M
	af = lT
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = af
	cQ = 693
	cR = 0
	if af == cR {
		be = cR
		bf = cQ
		bg = bw
		goto d
	}
	lV = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[207])))
	lW = *(*int32)(unsafe.Add(a, uint32(af)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(lW)+72))
	if fD == 0 {
		goto b1
	}
	lX = m.T0[fD].(func(*base.Module, int32, int32) int32)(m, af, fC)
	a = m.M
	ag = lX
b2:
	if ag == 0 {
		be = cR
		bf = cQ
		bg = bw
		goto d
	}
	fE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fE {
		goto ao
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fF
	if fF != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	fG = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fG {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = fG + 1
b3:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag
	lZ = m.G1
	l1 = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[208])))
	cT = m.Env.PyObject_VectorcallMethod(m, l1, b+80, int32(-2147483647), cS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cT
	Fn8602(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cS
	fH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fH {
		goto ap
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fI
	if fI != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ap:
	if cT != 0 {
		goto b4
	}
	iT = cQ
	iU = bw
b5:
	be = 0
	bf = iT
	bg = iU
d:
	N = 0
	i = be
	u = c
	v = bf
	w = e
	x = N
	j = N
	k = N
	l = N
	n = N
	o = N
	p = N
	y = d
	z = N
	A = N
	B = N
	C = N
	D = N
	E = N
	F = bg
	goto b
bU:
	lz = m.Env.PyObject_GetAttr(m, d, fk)
	a = m.M
	q = lz
	goto bV
F:
	I = 0
	i = dp
	u = c
	v = dq
	w = e
	x = I
	j = I
	k = I
	l = I
	n = I
	o = I
	p = I
	y = d
	z = I
	A = I
	B = I
	C = I
	D = I
	E = I
	F = I
	goto b
bW:
	lB = m.G5
	if q == lB {
		bX = 0
		goto G
	}
	lC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	lD = m.G17
	if lC != lD {
		goto b6
	}
	lE = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if lE != 1 {
		goto b7
	}
	bu = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cO = bu & 32
	fo = int32(uint32(bu)>>2) & 7
	if fo == 1 {
		goto b8
	}
	if fo != 2 {
		goto b9
	}
	if cO == 0 {
		goto ca
	}
	if bu&64 != 0 {
		goto cb
	}
	fp = 28
cc:
	lF = int32(*(*uint16)(unsafe.Add(a, uint32(q+fp))))
	bv = lF
f:
	if bv == 45 {
		ft = 1
		goto cd
	}
b7:
	ft = 0
cd:
	bX = ft
	goto G
b6:
	fu = 0
	lN = m.Env.PyObject_RichCompare(m, q, fn, int32(2))
	a = m.M
	fv = Fn8748(m, lN)
	a = m.M
	if fv < fu {
		dp = fu
		dq = fm
		goto F
	}
	bX = fv
	goto G
b9:
	if cO == 0 {
		goto ce
	}
	if bu&64 != 0 {
		goto cf
	}
	fr = 28
cg:
	fs = q + fr
ch:
	lM = *(*int32)(unsafe.Add(a, uint32(fs)))
	bv = lM
	goto f
ca:
	lJ = *(*int32)(unsafe.Add(a, uint32(q)+28))
	lK = int32(*(*uint16)(unsafe.Add(a, uint32(lJ))))
	bv = lK
	goto f
b8:
	if cO == 0 {
		goto ci
	}
	if bu&64 != 0 {
		goto cj
	}
	fq = 28
ck:
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(q+fq))))
	bv = lG
	goto f
cb:
	fp = 20
	goto cc
ci:
	lH = *(*int32)(unsafe.Add(a, uint32(q)+28))
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(lH))))
	bv = lI
	goto f
cj:
	fq = 20
	goto ck
ce:
	lL = *(*int32)(unsafe.Add(a, uint32(q)+28))
	fs = lL
	goto ch
cf:
	fr = 20
	goto cg
H:
	mB = m.G5
	gl = *(*int32)(unsafe.Add(a, uint32(mB)))
	if 1073741823 < gl {
		goto cl
	}
	mC = m.G5
	*(*int32)(unsafe.Add(a, uint32(mC))) = gl + 1
cl:
	mD = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[209])))
	mE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(mE)+72))
	if gn == 0 {
		goto cm
	}
	mF = m.T0[gn].(func(*base.Module, int32, int32) int32)(m, d, gm)
	a = m.M
	S = mF
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = S
	mH = m.G5
	gp = 701
	if S != 0 {
		goto co
	}
	cl = 0
	cm = gp
	cn = mH
I:
	ab = 0
	i = cl
	u = c
	v = cm
	w = e
	x = ab
	j = ab
	k = ab
	l = ab
	n = ab
	o = ab
	p = ab
	y = d
	z = ab
	A = ab
	B = ab
	C = cn
	D = L
	E = G
	F = H
	goto b
cp:
	Fn8602(m, cY)
	a = m.M
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c3
	Fn8602(m, cZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c3
	Fn8602(m, c0)
	a = m.M
	my = *(*int32)(unsafe.Add(a, uint32(b)+124))
	mz = *(*int32)(unsafe.Add(a, uint32(b)+120))
	mA = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn8782(m, b0, my, mz, mA)
	a = m.M
	L = Q
	G = c3
	H = P
	goto H
b4:
	gk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gk
	L = gk
	G = cT
	H = bw
	goto H
bX:
	l2 = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[168])))
	l3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(l3)+72))
	if fK == 0 {
		goto cq
	}
	l4 = m.T0[fK].(func(*base.Module, int32, int32) int32)(m, d, fJ)
	a = m.M
	P = l4
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = P
	if P != 0 {
		goto cs
	}
	dp = 0
	dq = 695
	goto F
bZ:
	lU = m.Env.PyObject_GetAttr(m, e, fA)
	a = m.M
	af = lU
	goto b0
b1:
	lY = m.Env.PyObject_GetAttr(m, af, fC)
	a = m.M
	ag = lY
	goto b2
cq:
	l5 = m.Env.PyObject_GetAttr(m, d, fJ)
	a = m.M
	P = l5
	goto cr
cs:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fL
	l6 = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[168])))
	l7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(l7)+72))
	if fN == fL {
		goto ct
	}
	l8 = m.T0[fN].(func(*base.Module, int32, int32) int32)(m, d, fM)
	a = m.M
	aI = l8
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aI
	a6 = 696
	if aI == 0 {
		iT = a6
		iU = P
		goto b5
	}
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bY
	fO = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ma
	mb = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aI
	aJ = Fn8626(m, mb, b+84, -2147483646, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aJ
	fP = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fP {
		goto aq
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fQ
	if fQ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aq:
	fR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fR
	if aJ == fR {
		be = bY
		bf = a6
		bg = P
		goto d
	}
	mc = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[212])))
	J = Fn8837(m, aJ, md)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = J
	if J == 0 {
		be = bY
		bf = a6
		bg = P
		goto d
	}
	me = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[213])))
	ah = Fn8837(m, aJ, mf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ah
	if ah == 0 {
		goto ar
	}
	mg = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	mh = m.G43
	if mg == mh {
		goto cv
	}
	bx = ah
	fW = -2147483648
	cV = 0
	fX = b + 84
cw:
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fY
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cV
	Q = Fn8626(m, bx, fX, fW, fY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Q
	Fn8602(m, cV)
	a = m.M
	fZ = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fZ {
		goto as
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = f0
	if f0 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
as:
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f1
	if Q == f1 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Q
	f2 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < f2 {
		goto at
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = f3
	if f3 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
at:
	b0 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn8787(m, b0, b+124, b+120, b+116)
	a = m.M
	f4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < f4 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = f4 + 1
cx:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	mi = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[208])))
	cX = m.Env.PyObject_VectorcallMethod(m, mj, b+80, int32(-2147483647), cW)
	a = m.M
	Fn8602(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cW
	if cX != 0 {
		goto cy
	}
	b1 = 0
	Fn8602(m, b1)
	a = m.M
	Fn8602(m, b1)
	a = m.M
	Fn8602(m, b1)
	a = m.M
	f5 = m.G1
	Fn8628(m, f5+51023, 697, f5+726)
	a = m.M
	Fn8781(m, b0, b+132, b+140, b+128)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c0
	by = m.Env.PyTuple_FromArray(m, b+80, int32(3))
	a = m.M
	if by == b1 {
		goto J
	}
	ai = Fn8662(m, J, by, 0)
	a = m.M
	f6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < f6 {
		goto au
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = f7
	if f7 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	f8 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < f8 {
		goto av
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = f9
	if f9 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
av:
	if ai == 0 {
		goto J
	}
	mk = m.G31
	if ai == mk {
		goto aw
	}
	ml = m.G30
	if ai == ml {
		goto aw
	}
	mm = m.G5
	if ai != mm {
		goto cz
	}
aw:
	mn = m.G31
	c1 = base.B2i32(ai == mn)
cA:
	ga = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ga {
		goto ax
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gb
	if gb != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ax:
	if c1 < 0 {
		goto J
	}
	if c1 != 0 {
		goto cp
	}
	mp = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn8651(m, mp, cY, cZ, c0)
	a = m.M
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c2
J:
	mq = *(*int32)(unsafe.Add(a, uint32(b)+124))
	mr = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ms = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn8782(m, b0, mq, mr, ms)
	a = m.M
	K = 0
	i = K
	u = c
	v = a6
	w = e
	x = K
	j = K
	k = K
	l = K
	n = K
	o = K
	p = K
	y = d
	z = K
	A = K
	B = K
	C = K
	D = Q
	E = K
	F = P
	goto b
ct:
	l9 = m.Env.PyObject_GetAttr(m, d, fM)
	a = m.M
	aI = l9
	goto cu
ar:
	gh = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gh {
		goto ay
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gi
	if gi != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ay:
	gj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gj
	be = gj
	bf = a6
	bg = P
	goto d
cv:
	bZ = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	fS = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < fS {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = fS + 1
cB:
	fT = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < fT {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = fT + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bZ
	fU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fU {
		goto az
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fV
	if fV != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
az:
	bx = bZ
	fW = 1
	cV = cU
	fX = b + 80
	goto cw
cy:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b2
	mt = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn8602(m, mt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b2
	mu = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn8602(m, mu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b2
	mv = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn8602(m, mv)
	a = m.M
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[214])))
	bz = Fn8662(m, J, mx, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bz
	gc = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gc {
		goto aA
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gd
	if gd != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aA:
	ge = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ge
	if bz != 0 {
		goto cD
	}
	R = 0
	i = ge
	u = c
	v = a6
	w = e
	x = R
	j = R
	k = R
	l = R
	n = R
	o = R
	p = R
	y = d
	z = R
	A = R
	B = R
	C = R
	D = Q
	E = cX
	F = P
	goto b
cz:
	mo = m.Env.PyObject_IsTrue(m, ai)
	a = m.M
	c1 = mo
	goto cA
cD:
	gf = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gf {
		goto aB
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gg
	if gg != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	L = Q
	G = cX
	H = P
	goto H
cm:
	mG = m.Env.PyObject_GetAttr(m, d, gm)
	a = m.M
	S = mG
	goto cn
co:
	mI = m.G31
	if S == mI {
		goto aC
	}
	mJ = m.G30
	if S == mJ {
		goto aC
	}
	mK = m.G5
	if S != mK {
		goto cE
	}
aC:
	mL = m.G31
	gs = base.B2i32(S == mL)
cF:
	gt = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gt {
		goto aD
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gu
	if gu != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aD:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aK
	mN = m.G5
	if gs == aK {
		X = aK
		Y = aK
		T = mN
		goto aE
	}
	bA = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn8787(m, bA, b+136, b+116, b+120)
	a = m.M
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gv
	mO = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[209])))
	mP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(mP)+72))
	if gx == gv {
		goto cG
	}
	mQ = m.T0[gx].(func(*base.Module, int32, int32) int32)(m, d, gw)
	a = m.M
	aj = mQ
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aj
	c4 = 0
	if aj == c4 {
		au = c4
		av = c4
		goto c
	}
	mS = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[215])))
	mT = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(mT)+72))
	if gz == 0 {
		goto cI
	}
	mU = m.T0[gz].(func(*base.Module, int32, int32) int32)(m, aj, gy)
	a = m.M
	aL = mU
cJ:
	c5 = 0
	if aL == c5 {
		au = c5
		av = c5
		goto c
	}
	gA = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gA {
		goto aF
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gB
	if gB != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aF:
	gC = 0
	mW = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[216])))
	a7 = Fn8662(m, aL, mX, gC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a7
	if a7 != 0 {
		goto cK
	}
	au = aL
	av = gC
c:
	Fn8602(m, av)
	a = m.M
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = db
	Fn8602(m, au)
	a = m.M
	ni = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn8602(m, ni)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = db
	nj = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn8602(m, nj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = db
	nk = m.G25
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	nm = Fn8780(m, bA, nl)
	a = m.M
	if nm != 0 {
		goto cL
	}
	iS = 703
cM:
	ou = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ov = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ow = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn8782(m, bA, ou, ov, ow)
	a = m.M
	ox = m.G5
	cl = 0
	cm = iS
	cn = ox
	goto I
cE:
	gq = 0
	gr = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	mM = m.G5
	if gr < gq {
		cl = gq
		cm = gp
		cn = mM
		goto I
	}
	gs = gr
	goto cF
aE:
	hg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hg
	nG = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[217])))
	ak = Fn8624(m, nH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ak
	bH = 710
	if ak == hg {
		goto aG
	}
	if G != 0 {
		goto cN
	}
	hh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = hh + 83144
	nI = m.G27
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	nK = m.Env.PyErr_Format(m, nJ, hh+10998, b)
	a = m.M
	Z = 0
	i = Z
	u = c
	v = bH
	w = e
	x = X
	j = Z
	k = Z
	l = Z
	n = Z
	o = Z
	p = Z
	y = d
	z = Z
	A = Z
	B = Y
	C = T
	D = L
	E = Z
	F = H
	goto b
cG:
	mR = m.Env.PyObject_GetAttr(m, d, gw)
	a = m.M
	aj = mR
	goto cH
cO:
	hc = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hc {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = hc + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(bG)+16)) = ax
	hd = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hd {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = hd + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(bG)+20)) = aw
	nD = m.G5
	he = *(*int32)(unsafe.Add(a, uint32(nD)))
	if 1073741823 < he {
		goto aH
	}
	nE = m.G5
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(nE))) = hf
	if hf != 0 {
		goto aH
	}
	nF = m.G5
	m.Env.X_Py_Dealloc(m, nF)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	X = aw
	Y = ax
	T = bG
	goto aE
cL:
	g6 = m.G1
	Fn8628(m, g6+51023, 703, g6+726)
	a = m.M
	Fn8781(m, bA, b+128, b+140, b+132)
	a = m.M
	g7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g7 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g7 + 1
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	g8 = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nr
	ns = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[219])))
	b6 = m.Env.PyObject_VectorcallMethod(m, ns, b+80, int32(-2147483646), int32(0))
	a = m.M
	Fn8602(m, c)
	a = m.M
	if b6 != 0 {
		goto cS
	}
	iS = 705
	goto cM
g:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bF
	nn = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn8602(m, nn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bF
	no = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn8602(m, no)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bF
	np = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn8602(m, np)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bF
	bG = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bG
	nq = m.G5
	if bG != 0 {
		goto cO
	}
	ay = 0
	i = bF
	u = c
	v = 708
	w = e
	x = aw
	j = ay
	k = ay
	l = ay
	n = ay
	o = ay
	p = ay
	y = d
	z = ay
	A = ay
	B = ax
	C = nq
	D = L
	E = G
	F = H
	goto b
cT:
	g4 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < g4 {
		aw = bE
		ax = a9
		goto g
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = g5
	if g5 != 0 {
		aw = bE
		ax = a9
		goto g
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	aw = bE
	ax = a9
	goto g
cI:
	mV = m.Env.PyObject_GetAttr(m, aj, gy)
	a = m.M
	aL = mV
	goto cJ
cK:
	gD = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gD {
		goto aI
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gE
	if gE != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aI:
	mY = m.G36
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mY
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a8
	mZ = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a7
	s = Fn8626(m, m0, b+84, -2147483646, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = s
	Fn8602(m, a8)
	a = m.M
	gF = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gF {
		goto aJ
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gG
	if gG != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aJ:
	gH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gH
	if s == gH {
		b5 = a8
		goto h
	}
	gI = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m1 = m.G21
	if gI == m1 {
		goto cU
	}
	m2 = m.G20
	if gI != m2 {
		goto cV
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if gJ != 2 {
		bB = gJ
		goto aK
	}
	gK = *(*int32)(unsafe.Add(a, uint32(s)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(gK)))
	gL = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < gL {
		gM = gK
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = gL + 1
	m3 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	gM = m3
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(gM)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < gN {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = gN + 1
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b4
	c7 = b4
	c8 = b3
aL:
	gT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gT {
		goto aM
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gU
	if gU != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	aw = c7
	ax = c8
	goto g
cY:
	ng = m.T0[da].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	nh = Fn8750(m, ng)
	a = m.M
	if 0 <= nh {
		goto cT
	}
	au = O
	av = bE
	goto c
h:
	au = 0
	av = b5
	goto c
cV:
	gV = 0
	O = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if O == gV {
		au = gV
		av = a8
		goto c
	}
	gW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gW {
		goto aN
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gX
	if gX != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aN:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c9
	nb = *(*int32)(unsafe.Add(a, uint32(O)+4))
	da = *(*int32)(unsafe.Add(a, uint32(nb)+112))
	a9 = m.T0[da].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a9
	if a9 == c9 {
		gY = c9
		goto cZ
	}
	bE = m.T0[da].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	if bE != 0 {
		goto cY
	}
	gY = 1
cZ:
	gZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gZ {
		goto aO
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = g0
	if g0 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aO:
	g1 = 0
	nc = Fn8751(m)
	a = m.M
	if nc != 0 {
		b5 = g1
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gY
	g2 = m.G1
	if a9 != 0 {
		goto c0
	}
	g3 = 30144
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g2 + g3
	nd = m.G25
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	nf = m.Env.PyErr_Format(m, ne, g2+59132, b+64)
	a = m.M
	b5 = g1
	goto h
c2:
	bC = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bC
	gR = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gR {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = gR + 1
c3:
	bD = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bD
	gS = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gS {
		c7 = bD
		c8 = bC
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = gS + 1
	c7 = bD
	c8 = bC
	goto aL
aK:
	if bB < 3 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	m4 = m.G1
	m5 = m.G25
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	m7 = m.Env.PyErr_Format(m, m6, m4+122481, b+32)
	a = m.M
	au = 0
	av = a8
	goto c
cU:
	gO = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if gO == 2 {
		goto c2
	}
	bB = gO
	goto aK
c4:
	c6 = 0
	if bB < c6 {
		b5 = c6
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bB
	gP = m.G1
	if bB != 0 {
		goto c5
	}
	gQ = 30144
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gP + gQ
	m8 = m.G25
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	na = m.Env.PyErr_Format(m, m9, gP+59132, b+48)
	a = m.M
	au = 0
	av = c6
	goto c
c5:
	gQ = 122975
	goto c6
c0:
	g3 = 122975
	goto c1
cS:
	g9 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < g9 {
		goto aP
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = ha
	if ha != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
aP:
	nt = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn8602(m, nt)
	a = m.M
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b7
	nu = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn8602(m, nu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b7
	nv = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn8602(m, nv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b7
	nw = *(*int32)(unsafe.Add(a, uint32(b)+136))
	nx = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ny = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn8782(m, bA, nw, nx, ny)
	a = m.M
	hb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hb + 34670
	nz = m.G27
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	nB = m.Env.PyErr_Format(m, nA, hb+10998, b+16)
	a = m.M
	nC = m.G5
	cl = b7
	cm = 708
	cn = nC
	goto I
aQ:
	iR = 0
	i = iJ
	u = c
	v = iK
	w = e
	x = X
	j = iL
	k = iM
	l = iN
	n = iO
	o = iP
	p = iQ
	y = d
	z = iR
	A = iR
	B = Y
	C = T
	D = L
	E = G
	F = H
	goto b
aG:
	bd = 0
	iJ = bd
	iK = bH
	iL = aK
	iM = bd
	iN = bd
	iO = bd
	iP = bd
	iQ = bd
	goto aQ
cN:
	nL = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[221])))
	nM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(nM)+72))
	if hj == 0 {
		goto c7
	}
	nN = m.T0[hj].(func(*base.Module, int32, int32) int32)(m, d, hi)
	a = m.M
	al = nN
c8:
	if al == 0 {
		goto aG
	}
	nP = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[222])))
	nQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(nQ)+72))
	if hl == 0 {
		goto c9
	}
	nR = m.T0[hl].(func(*base.Module, int32, int32) int32)(m, d, hk)
	a = m.M
	az = nR
da:
	if az != 0 {
		goto db
	}
	cb = 0
	cc = bH
	cd = aK
	ce = al
K:
	cf = 0
	iJ = cb
	iK = cc
	iL = cd
	iM = cf
	iN = cf
	iO = cf
	iP = cf
	iQ = ce
	goto aQ
c7:
	nO = m.Env.PyObject_GetAttr(m, d, hi)
	a = m.M
	al = nO
	goto c8
c9:
	nS = m.Env.PyObject_GetAttr(m, d, hk)
	a = m.M
	az = nS
	goto da
dc:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dd
	hF = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n0
	n1 = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[224])))
	aO = Fn8617(m, n1, b+80, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aO
	if aO == dd {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aO
	n2 = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[223])))
	h = Fn8772(m, aO, n3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = h
	if h == 0 {
		goto aR
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bJ {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bJ + 1
	if bJ == 1073741823 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bJ
	if bJ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	hG = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < hG {
		goto aS
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = hH
	if hH != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aS:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bK
	n4 = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[225])))
	U = Fn8624(m, n5)
	a = m.M
	if U != 0 {
		goto dd
	}
	dn = 0
	do = bK
aT:
	bP = 0
	i = dn
	u = c
	v = 713
	w = e
	x = X
	j = do
	k = bP
	l = bP
	n = bP
	o = bP
	p = bP
	y = d
	z = h
	A = aa
	B = Y
	C = T
	D = L
	E = G
	F = H
	goto b
db:
	nT = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[226])))
	nU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(nU)+72))
	if hn == 0 {
		goto de
	}
	nV = m.T0[hn].(func(*base.Module, int32, int32) int32)(m, d, hm)
	a = m.M
	aM = nV
df:
	if aM != 0 {
		goto dg
	}
	cb = az
	cc = 711
	cd = aK
	ce = al
	goto K
de:
	nW = m.Env.PyObject_GetAttr(m, d, hm)
	a = m.M
	aM = nW
	goto df
dg:
	nX = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	nY = m.G43
	if nX == nY {
		goto dh
	}
	bI = ak
	hs = b + 80 | 4
	ht = -2147483645
	dc = 0
di:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dc
	nZ = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[227])))
	if aN != 0 {
		goto dj
	}
	cb = az
	cc = bH
	cd = aM
	ce = al
	goto K
dh:
	b8 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	ho = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ho {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = ho + 1
dk:
	hp = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < hp {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = hp + 1
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b9
	hq = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hq {
		goto aU
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hr
	if hr != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aU:
	bI = b9
	hs = b + 80
	ht = 4
	dc = b8
	goto di
dj:
	hu = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hu {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = hu + 1
dm:
	aa = m.Env.PyObject_Vectorcall(m, bI, hs, ht, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aa
	Fn8602(m, dc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	hv = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hv {
		goto aV
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hw
	if hw != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aV:
	hx = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hx {
		goto aW
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hy
	if hy != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aW:
	hz = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hz {
		goto aX
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = hA
	if hA != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aX:
	hB = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hB {
		goto aY
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = hC
	if hC != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aY:
	hD = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hD {
		goto aZ
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hE
	if hE != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aZ:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ca
	if aa != 0 {
		goto dc
	}
	cb = ca
	cc = bH
	cd = ca
	ce = ca
	goto K
aR:
	aT = 0
	i = dd
	u = c
	v = 712
	w = e
	x = X
	j = aT
	k = aT
	l = aT
	n = aT
	o = aT
	p = aT
	y = d
	z = aT
	A = aa
	B = Y
	C = T
	D = L
	E = G
	F = H
	goto b
dd:
	n6 = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[228])))
	n7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hJ = *(*int32)(unsafe.Add(a, uint32(n7)+72))
	if hJ == 0 {
		goto dn
	}
	n8 = m.T0[hJ].(func(*base.Module, int32, int32) int32)(m, d, hI)
	a = m.M
	am = n8
do:
	if am == 0 {
		dn = U
		do = bK
		goto aT
	}
	hK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hK {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = hK + 1
dp:
	oa = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[229])))
	ob = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hM = *(*int32)(unsafe.Add(a, uint32(ob)+72))
	if hM == 0 {
		goto dq
	}
	oc = m.T0[hM].(func(*base.Module, int32, int32) int32)(m, e, hL)
	a = m.M
	aP = oc
dr:
	hN = 714
	if aP != 0 {
		goto ds
	}
	dh = hN
	di = bK
	dj = 0
	dk = h
a0:
	ia = 0
	i = U
	u = c
	v = dh
	w = e
	x = X
	j = di
	k = dj
	l = dk
	n = ia
	o = ia
	p = am
	y = d
	z = h
	A = aa
	B = Y
	C = T
	D = L
	E = G
	F = H
	goto b
dn:
	n9 = m.Env.PyObject_GetAttr(m, d, hI)
	a = m.M
	am = n9
	goto do
dq:
	od = m.Env.PyObject_GetAttr(m, e, hL)
	a = m.M
	aP = od
	goto dr
dt:
	op = *(*int32)(unsafe.Add(a, uint32(U)+4))
	oq = m.G43
	if op == oq {
		goto du
	}
	bc = U
	ig = b + 80 | 4
	ci = 0
	ih = -2147483647
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ci
	or = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[230])))
	if aS == 0 {
		iw = bc
		ix = ci
		iy = aB
		iz = aR
		iA = am
		goto dw
	}
	ii = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ii {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = ii + 1
dx:
	bN = m.Env.PyObject_Vectorcall(m, bc, ig, ih, aS)
	a = m.M
	Fn8602(m, ci)
	a = m.M
	ij = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ij {
		goto a1
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ik
	if ik != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
a1:
	il = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < il {
		goto a2
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = im
	if im != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	in = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < in {
		goto a3
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = io
	if io != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
a3:
	ip = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ip {
		goto a4
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = iq
	if iq != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
a4:
	ir = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ir {
		goto a5
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = is
	if is != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
a5:
	it = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < it {
		goto a6
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = iu
	if iu != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
a6:
	iv = 0
	if bN != 0 {
		goto dy
	}
	cj = 0
	iw = iv
	ix = cj
	iy = cj
	iz = cj
	iA = cj
dw:
	iB = 0
	i = iw
	u = c
	v = 713
	w = e
	x = X
	j = ix
	k = iB
	l = iy
	n = iB
	o = iz
	p = iA
	y = d
	z = h
	A = aa
	B = Y
	C = T
	D = L
	E = G
	F = H
	goto b
ds:
	oe = *(*int32)(unsafe.Add(a, uint32(h)+4))
	of = m.G43
	if oe == of {
		goto dz
	}
	cg = b + 84
	ba = 0
	aA = h
	ch = -2147483648
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ba
	og = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[231])))
	if aQ == 0 {
		hZ = ba
		h0 = aA
		h1 = aP
		goto dA
	}
	hS = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < hS {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = hS + 1
dB:
	bb = m.Env.PyObject_Vectorcall(m, aA, cg, ch, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bb
	Fn8602(m, ba)
	a = m.M
	hT = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hT {
		goto a7
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hU
	if hU != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
a7:
	hV = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < hV {
		goto a8
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = hW
	if hW != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
a8:
	hX = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hX {
		goto a9
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hY
	if hY != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
a9:
	if bb != 0 {
		goto dC
	}
	dg = 0
	hZ = dg
	h0 = dg
	h1 = dg
dA:
	h2 = 0
	i = U
	u = c
	v = hN
	w = e
	x = X
	j = h2
	k = hZ
	l = h0
	n = h1
	o = h2
	p = am
	y = d
	z = h
	A = aa
	B = Y
	C = T
	D = L
	E = G
	F = H
	goto b
dz:
	bL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	hO = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hO {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = hO + 1
dD:
	hP = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hP {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = hP + 1
dE:
	de = 1
	df = b + 80
	hQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hQ {
		cg = df
		ba = bM
		aA = bL
		ch = de
		goto M
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hR
	if hR != 0 {
		cg = df
		ba = bM
		aA = bL
		ch = de
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	cg = df
	ba = bM
	aA = bL
	ch = de
	goto M
dC:
	oh = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[232])))
	oi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(oi)+72))
	if h4 == 0 {
		goto dF
	}
	oj = m.T0[h4].(func(*base.Module, int32, int32) int32)(m, d, h3)
	a = m.M
	aB = oj
dG:
	h5 = 715
	h6 = 0
	if aB != 0 {
		goto dH
	}
	h7 = 0
	dh = h5
	di = h6
	dj = h7
	dk = h7
	goto a0
dF:
	ok = m.Env.PyObject_GetAttr(m, d, h3)
	a = m.M
	aB = ok
	goto dG
dH:
	ol = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[233])))
	om = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h9 = *(*int32)(unsafe.Add(a, uint32(om)+72))
	if h9 == 0 {
		goto dI
	}
	on = m.T0[h9].(func(*base.Module, int32, int32) int32)(m, d, h8)
	a = m.M
	aR = on
dJ:
	if aR != 0 {
		goto dt
	}
	dh = h5
	di = h6
	dj = 0
	dk = aB
	goto a0
dI:
	oo = m.Env.PyObject_GetAttr(m, d, h8)
	a = m.M
	aR = oo
	goto dJ
du:
	dl = *(*int32)(unsafe.Add(a, uint32(U)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(U)+12))
	ib = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < ib {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = ib + 1
dK:
	ic = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < ic {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = ic + 1
dL:
	id = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < id {
		goto ba
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ie
	if ie != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ba:
	bc = dl
	ig = b + 80
	ci = dm
	ih = 2
	goto dv
dy:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ck
	os = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bN
	bO = Fn8626(m, ot, b+84, -2147483647, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bO
	Fn8602(m, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ck
	iC = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < iC {
		goto bb
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = iD
	if iD != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
bb:
	if bO == 0 {
		dn = iv
		do = 0
		goto aT
	}
	iE = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < iE {
		goto bc
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = iF
	if iF != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	iG = m.G5
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	if 1073741823 < iH {
		cr = iG
		cs = c
		ct = e
		cu = X
		cv = d
		cw = h
		cx = aa
		cy = Y
		cz = T
		cA = L
		cB = G
		cC = H
		goto bh
	}
	iI = m.G5
	*(*int32)(unsafe.Add(a, uint32(iI))) = iH + 1
	dr = iI
	ds = c
	dt = e
	du = X
	dv = d
	dw = h
	dx = aa
	dy = Y
	dz = T
	dA = L
	dB = G
	dC = H
	goto bg
}
