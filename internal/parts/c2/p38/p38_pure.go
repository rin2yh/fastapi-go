//go:build !arm64 && !amd64

package p38

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p37"
	"unsafe"
)

func Fn2820(m *base.Module, l0 int32) int32 {
	a := m.M
	var bM, ol, b, f0, om, dL, on, bN, f1, f2, oo, op, oq, f3, P, or int32
	var os, cr, dM, f4, f5, f6, f7, f8, bO, f9, ga, al, cs, gb, gc, gd int32
	var ge, gf, ot, gg, ou, gh, ov, ow, c, gi, gj, gk, ct, gl, ox, gm int32
	var gn, bP, oy, oz, gp, gq, gr, gs, av, gt, oA, bQ, oB, oC, oD, oE int32
	var oF, Q, gu, gv, oG, oH, dN, oI, oJ, oK, bR, cu, gw, dO, gx, gy int32
	var oL, oM, gz, G, gA, bi, gB, gC, oN, oO, oP, oQ, gD, gE, gF, gG int32
	var gH, bj, gI, gJ, gK, gL, gM, gN, gO, oR, dP, oS, cv, gP, gQ, oT int32
	var oU, oV, gR, gS, bk, dQ, t, gT, oW, gU, oX, oY, oZ, o0, dR, o1 int32
	var o2, gV, gW, o3, gX, aw, gY, o4, gZ, g0, o5, o6, dS, g1, g2, o7 int32
	var am, dT, cw, g3, g4, g5, an, g6, o8, o9, pa, r, g7, g8, g9, ha int32
	var pb, dU, pc, bS, hb, hc, pd, pe, pf, hd, R, pg, he, ph, hf, pi int32
	var pj, S, hg, hh, hi, hj, pk, dV, pl, bT, hk, hl, pm, pn, po, hm int32
	var T, pp, hn, pq, ho, pr, ps, ax, hp, hq, pt, ay, hr, pu, pv, az int32
	var hs, ht, hu, hv, hw, hx, hy, hz, dW, hA, hB, hC, pw, dX, px, dY int32
	var hD, hE, cx, cy, dZ, hF, hG, bU, bV, py, pz, H, bW, A, pA, pB int32
	var ao, pC, hH, pD, hI, pE, pF, bl, x, hJ, hK, pG, pH, bm, bX, hL int32
	var hM, d0, d1, hN, hO, aA, bY, cz, cA, pI, pJ, d2, hP, hQ, hR, hS int32
	var cB, aB, pK, bn, hT, hU, hV, hW, aC, pL, pM, cC, d3, hX, hY, hZ int32
	var h0, bZ, d4, h1, h2, e, h3, h4, h5, h6, h7, h8, d, d5, j, f int32
	var h9, pN, pO, I, B, g, h, b0, pP, pQ, pR, i, ia, ib, ic, l int32
	var id, ie, pS, ig, pT, ih, pU, pV, aD, d6, ii, pW, d7, pX, b1, ij int32
	var ik, pY, pZ, p0, d8, aE, p1, il, p2, im, p3, p4, bo, in, io, ip int32
	var iq, ir, is, d9, p5, it, p6, p7, p8, p9, qa, qb, qc, qd, qe, qf int32
	var qg, cD, qh, iu, qi, iv, qj, qk, aF, cE, iw, ql, ea, qm, b2, ix int32
	var iy, qn, qo, qp, iz, U, qq, iA, qr, iB, qs, qt, aG, iC, iD, iE int32
	var iF, iG, iH, eb, qu, iI, qv, qw, qx, qy, qz, qA, qB, qC, qD, qE int32
	var qF, bp, iJ, ec, qG, iK, iL, qH, qI, qJ, qK, qL, qM, qN, qO, qP int32
	var qQ, qR, b3, aH, aI, qS, qT, iM, iN, qU, qV, iO, iP, iQ, iR, iS int32
	var V, iT, iU, iV, iW, iX, cF, iY, qW, qX, iZ, i0, qY, i1, qZ, i2 int32
	var q0, q1, W, ed, i3, q2, ee, q3, b4, i4, i5, q4, q5, q6, ef, aJ int32
	var q7, i6, q8, i7, q9, ra, aK, i8, i9, ja, jb, jc, jd, rb, je, rc int32
	var jf, rd, re, aL, jg, jh, rf, ji, jj, jk, jl, jm, cG, jn, rg, rh int32
	var jo, jp, ri, eg, jq, rj, rk, eh, ei, jr, js, jt, rl, rm, ju, ej int32
	var jv, jw, jx, rn, jy, bq, ro, rp, ap, cH, rq, jz, rr, jA, rs, rt int32
	var C, jB, jC, ek, ru, jD, rv, rw, rx, ry, rz, rA, rB, rC, rD, rE int32
	var rF, b5, aM, rG, rH, aq, jE, cI, rI, rJ, el, rK, rL, rM, rN, rO int32
	var jF, jG, em, en, eo, cJ, jH, jI, jJ, b6, b7, jK, jL, jM, jN, rP int32
	var rQ, rR, cK, ep, jO, jP, jQ, jR, jS, b8, jT, jU, k, rS, jV, jW int32
	var jX, jY, br, jZ, rT, j0, rU, j1, rV, rW, u, eq, er, rX, j2, j3 int32
	var rY, rZ, r0, r1, r2, r3, r4, r5, r6, r7, r8, cL, r9, cM, es, j4 int32
	var y, sa, j5, sb, j6, sc, sd, v, et, se, j7, j8, sf, sg, sh, si int32
	var sj, sk, sl, sm, sn, so, sp, cN, sq, eu, cO, j9, J, ev, sr, ss int32
	var st, su, sv, ka, kb, kc, kd, ke, kf, kg, kh, n, ki, kj, kk, kl int32
	var ew, km, cP, kn, sw, cQ, sx, sy, ex, ko, z, kp, sz, kq, sA, sB int32
	var kr, ks, ey, sC, sD, ar, sE, kt, sF, ku, sG, sH, aN, kv, kw, kx int32
	var ky, kz, kA, kB, kC, kD, sI, kE, kF, kG, kH, s, ez, kI, sJ, sK int32
	var K, D, eA, bs, kJ, sL, sM, sN, kK, kL, eB, sO, sP, cR, kM, kN int32
	var kO, kP, kQ, kR, kS, sQ, sR, o, kT, q, sS, sT, sU, sV, kU, kV int32
	var kW, aO, kX, kY, kZ, k0, E, sW, k1, sX, k2, sY, sZ, k3, k4, cS int32
	var k5, k6, s0, s1, s2, s3, k7, k8, k9, la, eC, lb, lc, eD, as, s4 int32
	var ld, s5, le, s6, s7, lf, lg, lh, li, eE, lj, s8, s9, at, ta, lk int32
	var tb, ll, tc, td, L, lm, ln, te, tf, cT, eF, lo, lp, lq, lr, b9 int32
	var eG, ls, lt, cU, lu, lv, eH, lw, lx, ly, cV, cW, cX, lz, lA, lB int32
	var eI, eJ, cY, cZ, tg, lC, th, lD, ti, tj, aP, c0, lE, tk, eK, tl int32
	var ca, lF, lG, tm, tn, to, lH, X, tp, lI, tq, lJ, tr, ts, aQ, lK int32
	var lL, lM, lN, lO, lP, tt, lQ, tu, lR, tv, tw, N, lS, lT, c1, lU int32
	var tx, ty, lV, lW, lX, aR, tz, tA, Y, lY, lZ, l1, l2, c2, l3, tB int32
	var tC, l4, l5, l6, eL, eM, c3, l7, l8, l9, ma, mb, mc, md, me, mf int32
	var mg, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, mh, mi, mj, mk int32
	var aS, aT, aU, ml, mm, mn, mo, mp, mq, mr, eY, eZ, e0, e1, e2, e3 int32
	var e4, e5, ms, mt, mu, mv, mw, mx, my, mz, mA, p, e6, e7, e8, e9 int32
	var fa, fb, fc, fd, fe, mB, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo int32
	var fp, fq, Z, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var mC, mD, mE, mF, w, bt, bu, bv, F, cb, cc, cd, ce, cf, cg, ch int32
	var ci, cj, ck, cl, cm, cn, co, cp, fr, mG, mH, mI, bw, au, bx, by int32
	var bz, mJ, mK, O, mL, aa, mM, ab, ac, ad, mN, mO, mP, mQ, mR, fs int32
	var ft, fu, fv, fw, fx, mS, mT, mU, mV, mW, mX, mY, mZ, m0, m1, m2 int32
	var m3, m4, m5, m6, m7, m8, m9, na, nb, nc, nd, ne, nf, ng, nh, ni int32
	var c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, nj, df, dg, dh, di int32
	var dj, dk, dl, dm, dn, do, dp, dq, dr, ds, fy, fz, fA, fB, fC, fD int32
	var fE, fF, fG, fH, fI, fJ, fK, fL, fM, nk, nl, nm, nn, no, np, nq int32
	var nr, ns, nt, nu, nv, nw, nx, ny, nz, nA, nB, nC, ae, af, ag, bA int32
	var ah, bB, bC, bD, ai, aj, bE, bF, bG, bH, bI, bJ, ak, bK, bL, dt int32
	var nD, nE, nF, nG, nH, nI, du, nJ, nK, dv, nL, nM, nN, nO, nP, nQ int32
	var nR, nS, nT, nU, nV, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX int32
	var fY, fZ, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, nW int32
	var nX, cq, dJ, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, nY, nZ, n0 int32
	var n1, n2, n3, n4, n5, n6, n7, n8, n9, dK, oa, ob, oc, od, oe, of int32
	var og, oh, oi, oj int32
	var ok int64
	_, _, _ = oy, oM, oZ
	bM = 0
	ol = m.G0
	b = ol - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bM
	f0 = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[0])))
	dL = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[1])))
	on = *(*int32)(unsafe.Add(a, uint32(dL)+12))
	bN = m.Env.X_PyDict_GetItem_KnownHash(m, om, dL, on)
	a = m.M
	if bN == bM {
		goto bV
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < f1 {
		P = bN
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = f1 + 1
	P = bN
Z:
	or = *(*int32)(unsafe.Add(a, uint32(P)+4))
	os = m.G12
	if or == os {
		goto bW
	}
	f8 = 0
	bO = P
	f9 = b + 68
	ga = -2147483647
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f8
	al = Fn2715(m, bO, f9, ga)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cs == 0 {
		goto m
	}
	gb = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < gb {
		goto m
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = gc
	if gc != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
m:
	gd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ge {
		goto aa
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = gf
	if gf != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
aa:
	if al != 0 {
		goto bY
	}
	ab = gd
	ac = 0
	ad = 39
b:
	mN = ab
	mO = ac
	mP = ad
	mQ = 0
bZ:
	mR = 0
	fs = mN
	ft = mO
	fu = mP
	fv = mQ
	fw = mR
	fx = mR
ab:
	mS = fs
	mT = ft
	mU = fu
	mV = fv
	mW = fw
	mX = fx
	mY = 0
b0:
	mZ = 0
	m0 = mS
	m1 = mT
	m2 = mU
	m3 = mV
	m4 = mW
	m5 = mX
	m6 = mY
	m7 = mZ
	m8 = mZ
b1:
	m9 = m0
	na = m1
	nb = 0
	nc = m2
	nd = m3
	ne = m4
	nf = m5
	ng = m6
	nh = m7
	ni = m8
b2:
	c4 = m9
	c5 = na
	c6 = nb
	c7 = nc
	c8 = nd
	c9 = ne
	da = nf
	db = ng
	dc = nh
	dd = ni
	de = 0
n:
	nj = 0
	df = b
	dg = nj
	dh = c4
	di = c5
	dj = c6
	dk = c7
	dl = c8
	dm = c9
	dn = da
	do = db
	dp = dc
	dq = dd
	dr = de
	ds = nj
o:
	fy = df
	fz = dg
	fA = dh
	fB = di
	fC = dj
	fD = dk
	fE = 0
	fF = dl
	fG = dm
	fH = dn
	fI = do
	fJ = dp
	fK = dq
	fL = dr
	fM = ds
ac:
	nk = 0
	nl = fy
	nm = fz
	nn = fA
	no = nk
	np = fB
	nq = fC
	nr = fD
	ns = fE
	nt = nk
	nu = fF
	nv = fG
	nw = fH
	nx = fI
	ny = fJ
	nz = fK
	nA = fL
	nB = fM
b3:
	nC = 0
	ae = nC
	af = nl
	ag = nm
	bA = nn
	ah = no
	bB = np
	bC = nq
	bD = nr
	ai = ns
	aj = nt
	bE = nu
	bF = nv
	bG = nw
	bH = nx
	bI = ny
	bJ = nz
	ak = nC
	bK = nA
	bL = nB
i:
	dt = *(*int32)(unsafe.Add(a, uint32(af)+136))
	if dt == 0 {
		goto p
	}
	nD = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < nD {
		goto p
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = nE
	if nE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
p:
	if ag == 0 {
		goto q
	}
	nF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < nF {
		goto q
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = nG
	if nG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
q:
	if ak == 0 {
		goto r
	}
	nH = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < nH {
		goto r
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = nI
	if nI != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
r:
	du = *(*int32)(unsafe.Add(a, uint32(af)+132))
	if du == 0 {
		goto s
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < nJ {
		goto s
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = nK
	if nK != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
s:
	dv = *(*int32)(unsafe.Add(a, uint32(af)+116))
	if dv == 0 {
		goto t
	}
	nL = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < nL {
		goto t
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = nM
	if nM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
t:
	if ae == 0 {
		goto u
	}
	nN = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < nN {
		goto u
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = nO
	if nO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
u:
	if ah == 0 {
		goto v
	}
	nP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < nP {
		goto v
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = nQ
	if nQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
v:
	if aj == 0 {
		goto w
	}
	nR = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < nR {
		goto w
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = nS
	if nS != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
w:
	if ai == 0 {
		goto x
	}
	nT = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < nT {
		goto x
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = nU
	if nU != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
x:
	nV = m.G1
	Fn2724(m, nV+41299, bD, nV+1481)
	a = m.M
	fN = af
	fO = 0
	fP = bA
	fQ = bB
	fR = bC
	fS = bE
	fT = bF
	fU = bG
	fV = bH
	fW = bI
	fX = bJ
	fY = bK
	fZ = bL
b4:
	if fP == 0 {
		cq = fN
		dJ = fO
		a8 = fQ
		a9 = fR
		ba = fS
		bb = fT
		bc = fU
		bd = fV
		be = fW
		bf = fX
		bg = fY
		bh = fZ
		goto y
	}
	dw = fN
	dx = fO
	dy = fP
	dz = fQ
	dA = fR
	dB = fS
	dC = fT
	dD = fU
	dE = fV
	dF = fW
	dG = fX
	dH = fY
	dI = fZ
b5:
	nW = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < nW {
		cq = dw
		dJ = dx
		a8 = dz
		a9 = dA
		ba = dB
		bb = dC
		bc = dD
		bd = dE
		be = dF
		bf = dG
		bg = dH
		bh = dI
		goto y
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = nX
	if nX != 0 {
		cq = dw
		dJ = dx
		a8 = dz
		a9 = dA
		ba = dB
		bb = dC
		bc = dD
		bd = dE
		be = dF
		bf = dG
		bg = dH
		bh = dI
		goto y
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
	cq = dw
	dJ = dx
	a8 = dz
	a9 = dA
	ba = dB
	bb = dC
	bc = dD
	bd = dE
	be = dF
	bf = dG
	bg = dH
	bh = dI
y:
	if a8 == 0 {
		goto z
	}
	nY = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < nY {
		goto z
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = nZ
	if nZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
z:
	if ba == 0 {
		goto A
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < n0 {
		goto A
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = n1
	if n1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
A:
	if bb == 0 {
		goto B
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < n2 {
		goto B
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = n3
	if n3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
B:
	if bc == 0 {
		goto C
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < n4 {
		goto C
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = n5
	if n5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
C:
	if bd == 0 {
		goto D
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < n6 {
		goto D
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = n7
	if n7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
D:
	if be == 0 {
		goto E
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < n8 {
		goto E
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = n9
	if n9 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
E:
	dK = *(*int32)(unsafe.Add(a, uint32(cq)+140))
	if dK == 0 {
		goto F
	}
	oa = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < oa {
		goto F
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = ob
	if ob != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
F:
	if bf == 0 {
		goto G
	}
	oc = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < oc {
		goto G
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = od
	if od != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
G:
	if a9 == 0 {
		goto H
	}
	oe = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < oe {
		goto H
	}
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = of
	if of != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
H:
	if bg == 0 {
		goto I
	}
	og = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < og {
		goto I
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = oh
	if oh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
I:
	if bh == 0 {
		goto J
	}
	oi = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < oi {
		goto J
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = oj
	if oj != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
J:
	m.G0 = cq + 144
	return dJ
ad:
	mM = 0
	ab = mM
	ac = mM
	ad = 39
	goto b
bV:
	f2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f2 == 0 {
		goto b6
	}
	oo = m.G22
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	oq = m.Env.PyErr_GivenExceptionMatches(m, f2, op)
	a = m.M
	if oq == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b6:
	f3 = Fn2727(m, dL)
	a = m.M
	if f3 == 0 {
		goto ad
	}
	P = f3
	goto Z
bW:
	cr = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cr
	dM = *(*int32)(unsafe.Add(a, uint32(P)+8))
	f4 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < f4 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = f4 + 1
b7:
	f5 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < f5 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = f5 + 1
b8:
	f6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < f6 {
		goto ae
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = f7
	if f7 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ae:
	f8 = cr
	bO = dM
	f9 = b + 64
	ga = 2
	goto bX
bY:
	ot = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[2])))
	ou = *(*int32)(unsafe.Add(a, uint32(al)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(ou)+72))
	if gh == 0 {
		goto b9
	}
	ov = m.T0[gh].(func(*base.Module, int32, int32) int32)(m, al, gg)
	a = m.M
	c = ov
ca:
	if c != 0 {
		goto cb
	}
	gF = al
	gG = 39
	gH = 0
cc:
	bj = 0
	e6 = gF
	e7 = gG
	e8 = gH
	e9 = bj
	fa = bj
	fb = bj
	fc = bj
	fd = bj
	fe = bj
af:
	mB = 0
	ff = e6
	fg = mB
	fh = e7
	fi = e8
	fj = e9
	fk = fa
	fl = fb
	fm = fc
	fn = fd
	fo = fe
	fp = mB
ag:
	fq = 0
	Z = ff
	aV = fq
	aW = fg
	aX = fh
	aY = fi
	aZ = fj
	a0 = fk
	a1 = fl
	a2 = fm
	a3 = fn
	a4 = fo
	a5 = fq
	a6 = fp
	a7 = fq
d:
	mC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < mC {
		goto ah
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = mD
	if mD != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ah:
	cb = aV
	cc = c
	cd = aY
	ce = aW
	cf = aX
	cg = 0
	ch = a3
	ci = aZ
	cj = a4
	ck = a0
	cl = a1
	cm = a2
	cn = a5
	co = a6
	cp = a7
k:
	fr = 0
	ae = fr
	af = b
	ag = cb
	bA = cc
	ah = fr
	bB = cd
	bC = ce
	bD = cf
	ai = cg
	aj = fr
	bE = ch
	bF = ci
	bG = cj
	bH = ck
	bI = cl
	bJ = cm
	ak = cn
	bK = co
	bL = cp
	goto i
b9:
	ow = m.Env.PyObject_GetAttr(m, al, gg)
	a = m.M
	c = ow
	goto ca
ai:
	aa = 0
	dw = b
	dx = mL
	dy = c
	dz = 0
	dA = aa
	dB = aa
	dC = aa
	dD = aa
	dE = aa
	dF = aa
	dG = aa
	dH = aa
	dI = aa
	goto b5
e:
	mJ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < mJ {
		goto aj
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = mK
	if mK != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aj:
	O = 0
	ae = bw
	af = b
	ag = O
	bA = c
	ah = bx
	bB = 0
	bC = O
	bD = bk
	ai = by
	aj = bz
	bE = O
	bF = O
	bG = O
	bH = O
	bI = O
	bJ = O
	ak = t
	bK = O
	bL = O
	goto i
ak:
	bw = r
	au = r
	bx = 0
	by = mH
	bz = mI
	goto e
al:
	mG = 0
	mH = mG
	mI = mG
	goto ak
am:
	mH = 0
	mI = S
	goto ak
f:
	F = 0
	cb = F
	cc = bt
	cd = bu
	ce = F
	cf = bv
	cg = F
	ch = F
	ci = F
	cj = F
	ck = F
	cl = F
	cm = F
	cn = t
	co = F
	cp = F
	goto k
an:
	w = 0
	ae = w
	af = b
	ag = w
	bA = c
	ah = mE
	bB = mF
	bC = w
	bD = bV
	ai = w
	aj = w
	bE = w
	bF = w
	bG = w
	bH = w
	bI = w
	bJ = w
	ak = t
	bK = w
	bL = w
	goto i
a:
	e6 = I
	e7 = p
	e8 = e
	e9 = j
	fa = i
	fb = l
	fc = B
	fd = d
	fe = f
	goto af
ao:
	Z = ms
	aV = mt
	aW = mu
	aX = mv
	aY = e
	aZ = j
	a0 = mw
	a1 = mx
	a2 = my
	a3 = d
	a4 = f
	a5 = 0
	a6 = mz
	a7 = mA
	goto d
K:
	ms = eY
	mt = eZ
	mu = e0
	mv = e1
	mw = e2
	mx = e3
	my = e4
	mz = e5
	mA = 0
	goto ao
ap:
	mr = 0
	eY = ml
	eZ = mm
	e0 = mr
	e1 = mn
	e2 = mo
	e3 = mp
	e4 = mq
	e5 = mr
	goto K
c:
	ml = I
	mm = aS
	mn = aT
	mo = i
	mp = l
	mq = aU
	goto ap
aq:
	mk = 0
	*(*int32)(unsafe.Add(a, uint32(mi))) = mk
	aS = mh
	aT = mj
	aU = mk
	goto c
L:
	df = b
	dg = eN
	dh = c
	di = eO
	dj = eP
	dk = eQ
	dl = eR
	dm = eS
	dn = eT
	do = eU
	dp = eV
	dq = eW
	dr = eX
	ds = 0
	goto o
ar:
	mg = 0
	eN = l7
	eO = l8
	eP = mg
	eQ = l9
	eR = ma
	eS = mb
	eT = mc
	eU = md
	eV = me
	eW = mf
	eX = mg
	goto L
as:
	gJ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gJ {
		goto at
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gK
	if gK != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
at:
	if gI == 0 {
		goto cd
	}
	gL = m.G5
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < gM {
		mL = gL
		goto ai
	}
	gN = m.G5
	*(*int32)(unsafe.Add(a, uint32(gN))) = gM + 1
	mL = gN
	goto ai
cb:
	gi = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gi {
		goto au
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gj
	if gj != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
au:
	gk = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[3])))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[4])))
	if gl < 1 {
		goto av
	}
	ox = *(*int32)(unsafe.Add(a, uint32(ct)+16))
	if ox != 16 {
		goto av
	}
	gm = m.G1
	gn = gl + -1
	*(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[4]))) = gn
	bP = *(*int32)(unsafe.Add(a, uint32(gm+972996+gn<<2)+704))
	ok = 0
	*(*int64)(unsafe.Add(a, uint32(bP)+8)) = ok
	*(*int64)(unsafe.Add(a, uint32(bP))) = ok
	oy = m.Env.PyObject_Init(m, bP, ct)
	a = m.M
	m.Env.PyObject_GC_Track(m, bP)
	a = m.M
	av = bP
ce:
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = c
	gt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gt {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gt + 1
cf:
	oA = m.G2
	bQ = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[5])))
	oC = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[6])))
	oD = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[7])))
	oE = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[8])))
	oF = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[9])))
	Q = Fn2822(m, oB, oA+1395, oC, av, oD, oE, oF)
	a = m.M
	if Q == 0 {
		bR = av
		goto M
	}
	gu = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gu {
		goto aw
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gv
	if gv != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aw:
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+60)))
	oH = 1
	*(*uint8)(unsafe.Add(a, uint32(Q)+60)) = uint8(oH)
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dN
	if oG == dN {
		goto cg
	}
	oI = m.G1
	oJ = m.G9
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	m.Env.PyErr_SetString(m, oK, oI+54900)
	a = m.M
	gA = dN
ch:
	bi = 0
	l7 = Q
	l8 = gA
	l9 = 40
	ma = bi
	mb = bi
	mc = bi
	md = bi
	me = bi
	mf = bi
	goto ar
ci:
	gB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gB {
		goto ax
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gC
	if gC != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ax:
	oN = m.G18
	if G == oN {
		goto ay
	}
	oO = m.G17
	if G == oO {
		goto ay
	}
	oP = m.G5
	if G != oP {
		goto cj
	}
ay:
	oQ = m.G18
	gI = base.B2i32(G == oQ)
	goto as
cg:
	oL = m.G5
	oM = Fn2740(m, Q, oL, b+64)
	a = m.M
	gz = 0
	*(*uint8)(unsafe.Add(a, uint32(Q)+60)) = uint8(gz)
	G = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if G != 0 {
		goto ci
	}
	gA = gz
	goto ch
M:
	cu = 40
	gw = m.G1
	Fn2724(m, gw+33967, cu, gw+1481)
	a = m.M
	dO = 0
	gx = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < gx {
		ab = c
		ac = dO
		ad = cu
		goto b
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = gy
	if gy != 0 {
		ab = c
		ac = dO
		ad = cu
		goto b
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	ab = c
	ac = dO
	ad = cu
	goto b
av:
	oz = *(*int32)(unsafe.Add(a, uint32(ct)+152))
	gp = m.T0[oz].(func(*base.Module, int32, int32) int32)(m, ct, 0)
	a = m.M
	if gp != 0 {
		av = gp
		goto ce
	}
	gq = m.G5
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < gr {
		bR = gq
		goto M
	}
	gs = m.G5
	*(*int32)(unsafe.Add(a, uint32(gs))) = gr + 1
	bR = gs
	goto M
cj:
	gD = 0
	gE = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	if gD <= gE {
		gI = gE
		goto as
	}
	gF = G
	gG = 40
	gH = gD
	goto cc
cd:
	gO = m.G1
	oR = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[0])))
	dP = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[10])))
	oS = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	cv = m.Env.X_PyDict_GetItem_KnownHash(m, oR, dP, oS)
	a = m.M
	if cv == 0 {
		goto ck
	}
	gP = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < gP {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = gP + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cv
cm:
	bk = 47
	dQ = 0
	t = m.Env.PyList_New(m, dQ)
	a = m.M
	if t == dQ {
		ab = c
		ac = dQ
		ad = bk
		goto b
	}
	gT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gT
	oW = m.G5
	if c != oW {
		goto cn
	}
	gU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = gU + 23007
	oX = m.G4
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	oZ = m.Env.PyErr_Format(m, oY, gU+125025, b)
	a = m.M
	o0 = m.G5
	bt = o0
	bu = gT
	bv = bk
	goto f
ck:
	gQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if gQ == 0 {
		goto az
	}
	oT = m.G22
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	oV = m.Env.PyErr_GivenExceptionMatches(m, gQ, oU)
	a = m.M
	if oV != 0 {
		goto co
	}
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gR
	ab = c
	ac = gR
	ad = 46
	goto b
az:
	gS = Fn2727(m, dP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gS
	if gS != 0 {
		goto cm
	}
	ab = c
	ac = 0
	ad = 46
	goto b
co:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto az
cn:
	dR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o1 = m.G16
	o2 = m.G1
	if dR == o1 {
		goto cp
	}
	gV = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[11])))
	gW = m.G35
	o3 = base.B2i32(dR == gW)
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = o3
	if dR == gW {
		goto aA
	}
	gX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gX
	if gV == gX {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aw = m.Env.PyObject_VectorcallMethod(m, gV, b+64, int32(-2147483647), int32(0))
	a = m.M
	if aw != 0 {
		goto cr
	}
	gY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gY
	bt = c
	bu = gY
	bv = bk
	goto f
aB:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cw == 0 {
		goto N
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < g3 {
		goto N
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = g4
	if g4 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
N:
	g5 = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dT
	an = 0
cs:
	g6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g6
	o8 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	o9 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	pa = Fn2823(m, dT, o8, b+128, g6, b+116, o9)
	a = m.M
	switch pa + 1 {
	case 0:
		goto ct
	case 1:
		goto cu
	default:
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if an == 0 {
		goto O
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < g7 {
		goto O
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = g8
	if g8 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	g9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < g9 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = g9 + 1
cv:
	ha = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[0])))
	dU = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[12])))
	pc = *(*int32)(unsafe.Add(a, uint32(dU)+12))
	bS = m.Env.X_PyDict_GetItem_KnownHash(m, pb, dU, pc)
	a = m.M
	if bS == 0 {
		goto cw
	}
	hb = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hb {
		R = bS
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = hb + 1
	R = bS
aC:
	pg = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[13])))
	ph = *(*int32)(unsafe.Add(a, uint32(R)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(ph)+72))
	if hf == 0 {
		goto cx
	}
	pi = m.T0[hf].(func(*base.Module, int32, int32) int32)(m, R, he)
	a = m.M
	S = pi
cy:
	if S != 0 {
		goto cz
	}
	hg = 0
	bw = r
	au = r
	bx = R
	by = hg
	bz = hg
	goto e
aD:
	dT = aw
	goto aB
g:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = am
	if am != 0 {
		dT = am
		goto aB
	}
	bt = c
	bu = 0
	bv = bk
	goto f
cq:
	o7 = m.Env.PyObject_GetIter(m, c)
	a = m.M
	am = o7
	goto g
cr:
	g0 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	o5 = m.G13
	if g0 == o5 {
		goto aD
	}
	o6 = m.G14
	if g0 == o6 {
		goto aD
	}
	dS = m.Env.PyObject_GetIter(m, aw)
	a = m.M
	g1 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < g1 {
		am = dS
		goto g
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = g2
	if g2 != 0 {
		am = dS
		goto g
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	am = dS
	goto g
aA:
	o4 = m.Env.PyDict_Size(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = o4
	gZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gZ {
		am = c
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gZ + 1
	am = c
	goto g
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	goto aA
cA:
	pA = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[12])))
	ao = Fn2714(m, pB)
	a = m.M
	if ao == 0 {
		mE = H
		mF = bU
		goto an
	}
	pC = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[14])))
	pD = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	hI = *(*int32)(unsafe.Add(a, uint32(pD)+72))
	if hI == 0 {
		goto cB
	}
	pE = m.T0[hI].(func(*base.Module, int32, int32) int32)(m, ao, hH)
	a = m.M
	bl = pE
cC:
	if bl != 0 {
		goto cD
	}
	x = 0
	ae = x
	af = b
	ag = x
	bA = c
	ah = H
	bB = bU
	bC = x
	bD = bV
	ai = ao
	aj = x
	bE = x
	bF = x
	bG = x
	bH = x
	bI = x
	bJ = x
	ak = t
	bK = x
	bL = x
	goto i
ct:
	bW = 0
	if an != 0 {
		bw = bW
		au = an
		bx = bW
		by = bW
		bz = bW
		goto e
	}
	A = 0
	cb = A
	cc = c
	cd = A
	ce = A
	cf = bk
	cg = bW
	ch = A
	ci = A
	cj = A
	ck = A
	cl = A
	cm = A
	cn = t
	co = A
	cp = A
	goto k
cu:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	hF = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < hF {
		goto aE
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = hG
	if hG != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
aE:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bU
	Fn2702(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bU
	bV = 48
	py = m.G1
	pz = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[12])))
	H = Fn2714(m, pz)
	a = m.M
	if H != 0 {
		goto cA
	}
	bt = c
	bu = bU
	bv = bV
	goto f
cE:
	cy = 0
	bw = cy
	au = r
	bx = cy
	by = cy
	bz = cy
	goto e
cw:
	hc = m.Env.PyErr_Occurred(m)
	a = m.M
	if hc == 0 {
		goto cF
	}
	pd = m.G22
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	pf = m.Env.PyErr_GivenExceptionMatches(m, hc, pe)
	a = m.M
	if pf == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cF:
	hd = Fn2727(m, dU)
	a = m.M
	if hd == 0 {
		goto al
	}
	R = hd
	goto aC
cx:
	pj = m.Env.PyObject_GetAttr(m, R, he)
	a = m.M
	S = pj
	goto cy
cz:
	hh = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hh {
		goto aF
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hi
	if hi != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aF:
	hj = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[0])))
	dV = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[12])))
	pl = *(*int32)(unsafe.Add(a, uint32(dV)+12))
	bT = m.Env.X_PyDict_GetItem_KnownHash(m, pk, dV, pl)
	a = m.M
	if bT == 0 {
		goto cG
	}
	hk = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hk {
		T = bT
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = hk + 1
	T = bT
aG:
	pp = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[13])))
	pq = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(pq)+72))
	if ho == 0 {
		goto cH
	}
	pr = m.T0[ho].(func(*base.Module, int32, int32) int32)(m, T, hn)
	a = m.M
	ax = pr
cI:
	if ax != 0 {
		goto cJ
	}
	bw = r
	au = r
	bx = T
	by = 0
	bz = S
	goto e
cG:
	hl = m.Env.PyErr_Occurred(m)
	a = m.M
	if hl == 0 {
		goto cK
	}
	pm = m.G22
	pn = *(*int32)(unsafe.Add(a, uint32(pm)))
	po = m.Env.PyErr_GivenExceptionMatches(m, hl, pn)
	a = m.M
	if po == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cK:
	hm = Fn2727(m, dV)
	a = m.M
	if hm == 0 {
		goto am
	}
	T = hm
	goto aG
cH:
	ps = m.Env.PyObject_GetAttr(m, T, hn)
	a = m.M
	ax = ps
	goto cI
cJ:
	hp = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hp {
		goto aH
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hq
	if hq != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	pt = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[15])))
	if ay != 0 {
		goto cL
	}
	hA = r
	hB = ax
	hC = S
cM:
	bw = hA
	au = r
	bx = 0
	by = hB
	bz = hC
	goto e
cN:
	pw = *(*int32)(unsafe.Add(a, uint32(t)+16))
	dX = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if pw <= dX {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = dX + 1
	px = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(px+dX<<2))) = az
	cx = 0
P:
	if cx == 0 {
		an = r
		goto cs
	}
	goto cE
cL:
	hr = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hr {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = hr + 1
cP:
	pu = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[16])))
	az = m.Env.PyObject_VectorcallMethod(m, pv, b+64, int32(-2147483647), ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = az
	hs = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hs {
		goto aI
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ht
	if ht != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aI:
	hu = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hu {
		goto aJ
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hv
	if hv != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aJ:
	hw = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hw {
		goto aK
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hx
	if hx != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aK:
	hy = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hy {
		goto aL
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hz
	if hz != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aL:
	if az != 0 {
		goto cN
	}
	dW = 0
	hA = dW
	hB = dW
	hC = dW
	goto cM
cO:
	dY = m.Env.PyList_Append(m, t, az)
	a = m.M
	hD = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hD {
		cx = dY
		goto P
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hE
	if hE != 0 {
		cx = dY
		goto P
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	cx = dY
	goto P
cB:
	pF = m.Env.PyObject_GetAttr(m, ao, hH)
	a = m.M
	bl = pF
	goto cC
cD:
	hJ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hJ {
		goto aM
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hK
	if hK != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aM:
	pG = *(*int32)(unsafe.Add(a, uint32(H)+4))
	pH = m.G12
	if pG == pH {
		goto cQ
	}
	aA = H
	bY = 0
	cz = -2147483646
	cA = g5
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bY
	pI = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pJ
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bl
	d2 = Fn2715(m, aA, cA, cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d2
	Fn2702(m, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	hP = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hP {
		goto aN
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = hQ
	if hQ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aN:
	hR = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hR {
		goto aO
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hS
	if hS != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aO:
	cB = 0
	if d2 == cB {
		bt = c
		bu = cB
		bv = bV
		goto f
	}
	aB = m.Env.PyList_New(m, int32(1))
	a = m.M
	if aB == 0 {
		bt = c
		bu = cB
		bv = bV
		goto f
	}
	pK = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(pK))) = d2
	bn = m.Env.PyNumber_Add(m, t, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bn
	if bn == 0 {
		mE = aB
		mF = cB
		goto an
	}
	hT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hT {
		goto aP
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hU
	if hU != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aP:
	hV = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < hV {
		goto aQ
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = hW
	if hW != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aQ:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+136))
	pL = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	pM = m.G12
	if pL == pM {
		goto cR
	}
	bZ = aC
	d4 = 0
	h1 = -2147483647
	h2 = g5
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d4
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bn
	e = Fn2715(m, bZ, h2, h1)
	a = m.M
	Fn2702(m, d4)
	a = m.M
	h3 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < h3 {
		goto aR
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = h4
	if h4 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
aR:
	h5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h5
	h6 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < h6 {
		goto aS
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = h7
	if h7 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	if e != 0 {
		goto cT
	}
	ab = c
	ac = h5
	ad = 46
	goto b
cQ:
	bm = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bm
	bX = *(*int32)(unsafe.Add(a, uint32(H)+8))
	hL = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < hL {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = hL + 1
cU:
	hM = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < hM {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = hM + 1
cV:
	d0 = 3
	d1 = b + 64
	hN = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hN {
		aA = bX
		bY = bm
		cz = d0
		cA = d1
		goto Q
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hO
	if hO != 0 {
		aA = bX
		bY = bm
		cz = d0
		cA = d1
		goto Q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	aA = bX
	bY = bm
	cz = d0
	cA = d1
	goto Q
cR:
	cC = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	hX = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < hX {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = hX + 1
cW:
	hY = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < hY {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = hY + 1
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cC
	hZ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < hZ {
		goto aT
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = h0
	if h0 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aT:
	bZ = cC
	d4 = d3
	h1 = 2
	h2 = b + 64
	goto cS
cT:
	h8 = 0
	d = m.Env.PyList_New(m, h8)
	a = m.M
	if d == 0 {
		mN = c
		mO = e
		mP = 50
		mQ = h8
		goto bZ
	}
	d5 = 0
	j = m.Env.PyList_New(m, d5)
	a = m.M
	if j == 0 {
		fs = c
		ft = e
		fu = 51
		fv = d
		fw = 0
		fx = d5
		goto ab
	}
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		fs = c
		ft = e
		fu = 52
		fv = d
		fw = j
		fx = d5
		goto ab
	}
	h9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h9
	pN = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[18])))
	I = Fn2824(m, c, pO, b+128, b+120)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = I
	if I == 0 {
		mS = c
		mT = e
		mU = 53
		mV = d
		mW = j
		mX = f
		mY = h9
		goto b0
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = B
	g = B
	h = B
h:
	b0 = 0
	pP = *(*int32)(unsafe.Add(a, uint32(b)+128))
	pQ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	pR = Fn2823(m, I, pP, b+124, b+136, b+132, pQ)
	a = m.M
	switch pR + 1 {
	case 0:
		Z = I
		aV = b0
		aW = b0
		aX = 53
		aY = e
		aZ = j
		a0 = h
		a1 = g
		a2 = B
		a3 = d
		a4 = f
		a5 = b0
		a6 = b0
		a7 = b0
		goto d
	case 1:
		goto cY
	default:
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if h == 0 {
		goto R
	}
	ia = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ia {
		goto R
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ib
	if ib != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
R:
	ic = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ic
	l = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if g == ic {
		goto S
	}
	id = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < id {
		goto S
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ie
	if ie != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
S:
	pS = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[19])))
	pT = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ih = *(*int32)(unsafe.Add(a, uint32(pT)+72))
	if ih == 0 {
		goto cZ
	}
	pU = m.T0[ih].(func(*base.Module, int32, int32) int32)(m, l, ig)
	a = m.M
	aD = pU
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aD
	d6 = 54
	if aD == 0 {
		p = d6
		goto a
	}
	ii = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[0])))
	d7 = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[12])))
	pX = *(*int32)(unsafe.Add(a, uint32(d7)+12))
	b1 = m.Env.X_PyDict_GetItem_KnownHash(m, pW, d7, pX)
	a = m.M
	if b1 == 0 {
		goto c1
	}
	ij = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ij {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = ij + 1
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b1
	aE = b1
c3:
	p1 = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[20])))
	p2 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	im = *(*int32)(unsafe.Add(a, uint32(p2)+72))
	if im == 0 {
		goto c4
	}
	p3 = m.T0[im].(func(*base.Module, int32, int32) int32)(m, aE, il)
	a = m.M
	bo = p3
c5:
	if bo == 0 {
		p = d6
		goto a
	}
	in = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < in {
		goto aU
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = io
	if io != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	ip = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ip {
		goto aV
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = iq
	if iq != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	ir = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ir {
		goto aW
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = is
	if is != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aW:
	if aD != bo {
		goto c6
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	p5 = m.G27
	if d9 != p5 {
		goto c7
	}
	it = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < it {
		aR = i
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = it + 1
	aR = i
aX:
	tz = m.G1
	tA = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[21])))
	Y = m.Env.PyUnicode_Concat(m, tA, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Y
	lY = 55
	if Y == 0 {
		aS = aR
		aT = lY
		aU = B
		goto c
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < lZ {
		goto aY
	}
	l1 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = l1
	if l1 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aY:
	l2 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l2 <= c2 {
		goto aZ
	}
	if c2 <= l2>>1 {
		goto aZ
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < l3 {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = l3 + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c2 + 1
	tB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(tB+c2<<2))) = Y
c9:
	l4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if l4 <= 1073741823 {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(b+132))) = 0
	g = l
	h = i
	goto h
l:
	*(*int32)(unsafe.Add(a, uint32(c3))) = 0
	g = l
	h = i
	goto h
T:
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
	c3 = eL
	goto l
a0:
	tg = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(tg)+uint32(_consts[22])))
	th = *(*int32)(unsafe.Add(a, uint32(l)+4))
	lD = *(*int32)(unsafe.Add(a, uint32(th)+72))
	if lD == 0 {
		goto db
	}
	ti = m.T0[lD].(func(*base.Module, int32, int32) int32)(m, l, lC)
	a = m.M
	aP = ti
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aP
	c0 = 62
	if aP == 0 {
		p = c0
		goto a
	}
	lE = m.G1
	tk = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[0])))
	eK = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[12])))
	tl = *(*int32)(unsafe.Add(a, uint32(eK)+12))
	ca = m.Env.X_PyDict_GetItem_KnownHash(m, tk, eK, tl)
	a = m.M
	if ca == 0 {
		goto dd
	}
	lF = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < lF {
		X = ca
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = lF + 1
	X = ca
a1:
	tp = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[13])))
	tq = *(*int32)(unsafe.Add(a, uint32(X)+4))
	lJ = *(*int32)(unsafe.Add(a, uint32(tq)+72))
	if lJ == 0 {
		goto de
	}
	tr = m.T0[lJ].(func(*base.Module, int32, int32) int32)(m, X, lI)
	a = m.M
	aQ = tr
df:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aQ
	if aQ == 0 {
		aS = X
		aT = c0
		aU = B
		goto c
	}
	lK = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < lK {
		goto a2
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = lL
	if lL != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a2:
	lM = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < lM {
		goto a3
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = lN
	if lN != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	lO = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < lO {
		goto a4
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = lP
	if lP != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if aP == aQ {
		g = l
		h = i
		goto h
	}
	tt = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[22])))
	tu = *(*int32)(unsafe.Add(a, uint32(l)+4))
	lR = *(*int32)(unsafe.Add(a, uint32(tu)+72))
	if lR == 0 {
		goto dg
	}
	tv = m.T0[lR].(func(*base.Module, int32, int32) int32)(m, l, lQ)
	a = m.M
	N = tv
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = N
	lS = 63
	if N == 0 {
		p = lS
		goto a
	}
	lT = *(*int32)(unsafe.Add(a, uint32(j)+16))
	c1 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if lT <= c1 {
		goto a5
	}
	if c1 <= lT>>1 {
		goto a5
	}
	lU = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < lU {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = lU + 1
di:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = c1 + 1
	tx = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(tx+c1<<2))) = N
dj:
	lV = *(*int32)(unsafe.Add(a, uint32(N)))
	if lV <= 1073741823 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(b+132))) = 0
	g = l
	h = i
	goto h
cY:
	jo = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < jo {
		goto a6
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = jp
	if jp != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a6:
	ri = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[23])))
	jq = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < jq {
		eh = eg
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(eg))) = jq + 1
	rj = m.G1
	rk = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[23])))
	eh = rk
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eh
	ei = 0
	jr = 68
	js = m.Env.PySequence_Contains(m, c, eh)
	a = m.M
	if js < ei {
		cY = jr
		cZ = ei
		goto U
	}
	jt = js
dm:
	if jt != 1 {
		goto dn
	}
	rl = m.G1
	rm = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[24])))
	ju = Fn2826(m, b+140, rm)
	a = m.M
	if ju != 0 {
		goto do
	}
	cY = 69
	cZ = ei
U:
	m0 = c
	m1 = e
	m2 = cY
	m3 = d
	m4 = j
	m5 = f
	m6 = h
	m7 = g
	m8 = cZ
	goto b1
cZ:
	pV = m.Env.PyObject_GetAttr(m, l, ig)
	a = m.M
	aD = pV
	goto c0
c1:
	ik = m.Env.PyErr_Occurred(m)
	a = m.M
	if ik == 0 {
		goto a7
	}
	pY = m.G22
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	p0 = m.Env.PyErr_GivenExceptionMatches(m, ik, pZ)
	a = m.M
	if p0 != 0 {
		goto dp
	}
	mh = 0
	mi = b + 136
	mj = 54
	goto aq
a7:
	d8 = Fn2727(m, d7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d8
	if d8 == 0 {
		p = d6
		goto a
	}
	aE = d8
	goto c3
dp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a7
c4:
	p4 = m.Env.PyObject_GetAttr(m, aE, il)
	a = m.M
	bo = p4
	goto c5
c6:
	qh = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[19])))
	qi = *(*int32)(unsafe.Add(a, uint32(l)+4))
	iv = *(*int32)(unsafe.Add(a, uint32(qi)+72))
	if iv == 0 {
		goto dq
	}
	qj = m.T0[iv].(func(*base.Module, int32, int32) int32)(m, l, iu)
	a = m.M
	aF = qj
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aF
	cE = 56
	if aF == 0 {
		p = cE
		goto a
	}
	iw = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[0])))
	ea = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[12])))
	qm = *(*int32)(unsafe.Add(a, uint32(ea)+12))
	b2 = m.Env.X_PyDict_GetItem_KnownHash(m, ql, ea, qm)
	a = m.M
	if b2 == 0 {
		goto ds
	}
	ix = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ix {
		U = b2
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = ix + 1
	U = b2
a8:
	qq = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[25])))
	qr = *(*int32)(unsafe.Add(a, uint32(U)+4))
	iB = *(*int32)(unsafe.Add(a, uint32(qr)+72))
	if iB == 0 {
		goto dt
	}
	qs = m.T0[iB].(func(*base.Module, int32, int32) int32)(m, U, iA)
	a = m.M
	aG = qs
du:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aG
	if aG == 0 {
		aS = U
		aT = cE
		aU = B
		goto c
	}
	iC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < iC {
		goto a9
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = iD
	if iD != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
a9:
	iE = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < iE {
		goto ba
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = iF
	if iF != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	iG = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < iG {
		goto bb
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = iH
	if iH != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	if aF != aG {
		goto dv
	}
	eb = *(*int32)(unsafe.Add(a, uint32(i)+4))
	qu = m.G27
	if eb != qu {
		goto dw
	}
	iI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < iI {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = iI + 1
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = i
	iK = i
dy:
	iL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < iL {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = iL + 1
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = i
	aH = iK
	aI = i
dA:
	qS = m.G1
	qT = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = qT
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aH
	iM = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aI
	iN = 57
	qU = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	qV = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	iO = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	iP = 25
	iQ = 31
	iR = 2
	iS = 7
	V = Fn2825(m, b+104, 3, qU+qV+1, iO<<(uint(iP)%32)>>(uint(iQ)%32)+int32(uint32(iO)>>(uint(iR)%32))&iS|(iM<<(uint(iP)%32)>>(uint(iQ)%32)+int32(uint32(iM)>>(uint(iR)%32))&iS))
	a = m.M
	if V == 0 {
		p = iN
		goto a
	}
	iT = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < iT {
		goto bc
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = iU
	if iU != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	iV = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < iV {
		goto bd
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = iW
	if iW != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	iX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if iX <= cF {
		goto be
	}
	if cF <= iX>>1 {
		goto be
	}
	iY = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < iY {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = iY + 1
dB:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cF + 1
	qW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(qW+cF<<2))) = V
dC:
	iZ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < iZ {
		goto bf
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = i0
	if i0 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bf:
	qY = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[22])))
	qZ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	i2 = *(*int32)(unsafe.Add(a, uint32(qZ)+72))
	if i2 == 0 {
		goto dD
	}
	q0 = m.T0[i2].(func(*base.Module, int32, int32) int32)(m, l, i1)
	a = m.M
	W = q0
dE:
	ed = 58
	if W == 0 {
		p = ed
		goto a
	}
	i3 = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[0])))
	ee = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[12])))
	q3 = *(*int32)(unsafe.Add(a, uint32(ee)+12))
	b4 = m.Env.X_PyDict_GetItem_KnownHash(m, q2, ee, q3)
	a = m.M
	if b4 == 0 {
		goto dF
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < i4 {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = i4 + 1
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b4
	aJ = b4
dH:
	q7 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[13])))
	q8 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	i7 = *(*int32)(unsafe.Add(a, uint32(q8)+72))
	if i7 == 0 {
		goto dI
	}
	q9 = m.T0[i7].(func(*base.Module, int32, int32) int32)(m, aJ, i6)
	a = m.M
	aK = q9
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aK
	if aK == 0 {
		aS = W
		aT = ed
		aU = B
		goto c
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < i8 {
		goto bg
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = i9
	if i9 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	ja = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ja {
		goto bh
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = jb
	if jb != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bh:
	jc = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < jc {
		goto bi
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = jd
	if jd != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	if W == aK {
		g = l
		h = i
		goto h
	}
	rb = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[22])))
	rc = *(*int32)(unsafe.Add(a, uint32(l)+4))
	jf = *(*int32)(unsafe.Add(a, uint32(rc)+72))
	if jf == 0 {
		goto dK
	}
	rd = m.T0[jf].(func(*base.Module, int32, int32) int32)(m, l, je)
	a = m.M
	aL = rd
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aL
	jg = 59
	if aL == 0 {
		p = jg
		goto a
	}
	jh = 0
	rf = m.Env.PyDict_SetItem(m, f, i, aL)
	a = m.M
	if jh <= rf {
		goto dM
	}
	ji = 0
	ff = I
	fg = jh
	fh = jg
	fi = e
	fj = j
	fk = i
	fl = l
	fm = ji
	fn = d
	fo = f
	fp = ji
	goto ag
c7:
	p6 = m.G26
	if d9 != p6 {
		goto dN
	}
	p7 = m.G26
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)+44))
	p9 = m.T0[p8].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	cD = p9
bj:
	if cD != 0 {
		aR = cD
		goto aX
	}
	p = 55
	goto a
dN:
	qa = m.G10
	if d9 == qa {
		qb = m.G10
		qc = *(*int32)(unsafe.Add(a, uint32(qb)+44))
		qd = m.T0[qc].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		cD = qd
		goto bj
	}
	qe = m.G1
	qf = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[27])))
	qg = m.Env.PyObject_Format(m, i, qf)
	a = m.M
	cD = qg
	goto bj
dq:
	qk = m.Env.PyObject_GetAttr(m, l, iu)
	a = m.M
	aF = qk
	goto dr
ds:
	iy = m.Env.PyErr_Occurred(m)
	a = m.M
	if iy == 0 {
		goto dO
	}
	qn = m.G22
	qo = *(*int32)(unsafe.Add(a, uint32(qn)))
	qp = m.Env.PyErr_GivenExceptionMatches(m, iy, qo)
	a = m.M
	if qp == 0 {
		p = cE
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dO:
	iz = Fn2727(m, ea)
	a = m.M
	if iz == 0 {
		p = cE
		goto a
	}
	U = iz
	goto a8
dt:
	qt = m.Env.PyObject_GetAttr(m, U, iA)
	a = m.M
	aG = qt
	goto du
dv:
	jm = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if jm <= cG {
		goto bk
	}
	if cG <= jm>>1 {
		goto bk
	}
	jn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jn {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = jn + 1
dP:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cG + 1
	rg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(rg+cG<<2))) = i
	goto a0
dQ:
	qH = m.G26
	if ec != qH {
		goto dR
	}
	qI = m.G26
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)+44))
	qK = m.T0[qJ].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b3 = qK
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b3
	if b3 == 0 {
		p = iJ
		goto a
	}
	aH = bp
	aI = b3
	goto dA
dw:
	qv = m.G26
	if eb != qv {
		goto dS
	}
	qw = m.G26
	qx = *(*int32)(unsafe.Add(a, uint32(qw)+44))
	qy = m.T0[qx].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	bp = qy
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bp
	iJ = 57
	if bp == 0 {
		p = iJ
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(i)+4))
	qG = m.G27
	if ec != qG {
		goto dQ
	}
	iK = bp
	goto dy
dS:
	qz = m.G10
	if eb == qz {
		qA = m.G10
		qB = *(*int32)(unsafe.Add(a, uint32(qA)+44))
		qC = m.T0[qB].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		bp = qC
		goto bm
	}
	qD = m.G1
	qE = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[27])))
	qF = m.Env.PyObject_Format(m, i, qE)
	a = m.M
	bp = qF
	goto bm
dR:
	qL = m.G10
	if ec == qL {
		qM = m.G10
		qN = *(*int32)(unsafe.Add(a, uint32(qM)+44))
		qO = m.T0[qN].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		b3 = qO
		goto bl
	}
	qP = m.G1
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[27])))
	qR = m.Env.PyObject_Format(m, i, qQ)
	a = m.M
	b3 = qR
	goto bl
be:
	qX = m.Env.PyList_Append(m, d, V)
	a = m.M
	if qX == -1 {
		aS = V
		aT = iN
		aU = B
		goto c
	}
	goto dC
dD:
	q1 = m.Env.PyObject_GetAttr(m, l, i1)
	a = m.M
	W = q1
	goto dE
dF:
	i5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i5 == 0 {
		goto bn
	}
	q4 = m.G22
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	q6 = m.Env.PyErr_GivenExceptionMatches(m, i5, q5)
	a = m.M
	if q6 != 0 {
		goto dT
	}
	mh = W
	mi = b + 132
	mj = 58
	goto aq
bn:
	ef = Fn2727(m, ee)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ef
	if ef == 0 {
		aS = W
		aT = ed
		aU = B
		goto c
	}
	aJ = ef
	goto dH
dT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bn
dI:
	ra = m.Env.PyObject_GetAttr(m, aJ, i6)
	a = m.M
	aK = ra
	goto dJ
dK:
	re = m.Env.PyObject_GetAttr(m, l, je)
	a = m.M
	aL = re
	goto dL
dM:
	jj = *(*int32)(unsafe.Add(a, uint32(aL)))
	if !(jj <= 1073741823) {
		*(*int32)(unsafe.Add(a, uint32(b+136))) = 0
		g = l
		h = i
		goto h
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = jk
	jl = b + 136
	if jk == 0 {
		eL = jl
		eM = aL
		goto T
	}
	c3 = jl
	goto l
bk:
	rh = m.Env.PyList_Append(m, d, i)
	a = m.M
	if rh != -1 {
		goto a0
	}
	p = 61
	goto a
dn:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bq
	ro = m.G1
	rp = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[28])))
	ap = Fn2714(m, rp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ap
	cH = 70
	if ap == bq {
		cY = cH
		cZ = bq
		goto U
	}
	rq = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[29])))
	rr = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	jA = *(*int32)(unsafe.Add(a, uint32(rr)+72))
	if jA == 0 {
		goto dU
	}
	rs = m.T0[jA].(func(*base.Module, int32, int32) int32)(m, ap, jz)
	a = m.M
	C = rs
dV:
	if C == 0 {
		cY = cH
		cZ = bq
		goto U
	}
	jB = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < jB {
		goto bo
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = jC
	if jC != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bo:
	ek = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ru = m.G27
	if ek != ru {
		goto dW
	}
	jD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < jD {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = jD + 1
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e
	aM = e
dY:
	rG = m.G1
	rH = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[30])))
	aq = m.Env.PyUnicode_Join(m, rH, d)
	a = m.M
	if aq != 0 {
		goto dZ
	}
	jE = 72
d0:
	l7 = C
	l8 = e
	l9 = jE
	ma = d
	mb = j
	mc = f
	md = h
	me = g
	mf = bq
	goto ar
d1:
	m9 = c
	na = e
	nb = jx
	nc = jr
	nd = d
	ne = j
	nf = f
	ng = h
	nh = g
	ni = 0
	goto b2
do:
	ej = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ju
	jv = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < jv {
		goto bp
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = jw
	if jw != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
bp:
	jx = 0
	rn = *(*int32)(unsafe.Add(a, uint32(b)+140))
	jy = m.Env.PySequence_Contains(m, c, rn)
	a = m.M
	if jx <= jy {
		jt = jy
		goto dm
	}
	goto d1
dU:
	rt = m.Env.PyObject_GetAttr(m, ap, jz)
	a = m.M
	C = rt
	goto dV
dZ:
	cI = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = rI
	rJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = rJ
	el = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = el
	rK = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = rK
	rL = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = rL
	rM = *(*int32)(unsafe.Add(a, uint32(el)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aM
	rN = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	rO = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	jF = rN + rM + rO + 54
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = jF
	jG = *(*int32)(unsafe.Add(a, uint32(el)+16))
	em = 25
	en = 31
	eo = 2
	cJ = 7
	jH = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	jI = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	jJ = jG<<(uint(em)%32)>>(uint(en)%32) + int32(uint32(jG)>>(uint(eo)%32))&cJ | (jH<<(uint(em)%32)>>(uint(en)%32) + int32(uint32(jH)>>(uint(eo)%32))&cJ) | (jI<<(uint(em)%32)>>(uint(en)%32) + int32(uint32(jI)>>(uint(eo)%32))&cJ)
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = jJ
	b6 = Fn2825(m, b+64, cJ, jF, jJ)
	a = m.M
	if b6 != 0 {
		goto d2
	}
	b7 = 0
	nl = b
	nm = C
	nn = c
	no = aq
	np = e
	nq = b7
	nr = cH
	ns = b7
	nt = b7
	nu = d
	nv = j
	nw = f
	nx = h
	ny = g
	nz = bq
	nA = b7
	nB = b7
	goto b3
dW:
	rv = m.G26
	if ek != rv {
		goto d3
	}
	rw = m.G26
	rx = *(*int32)(unsafe.Add(a, uint32(rw)+44))
	ry = m.T0[rx].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b5 = ry
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b5
	if b5 != 0 {
		aM = b5
		goto dY
	}
	jE = 71
	goto d0
d3:
	rz = m.G10
	if ek == rz {
		rA = m.G10
		rB = *(*int32)(unsafe.Add(a, uint32(rA)+44))
		rC = m.T0[rB].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		b5 = rC
		goto bq
	}
	rD = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[27])))
	rF = m.Env.PyObject_Format(m, e, rE)
	a = m.M
	b5 = rF
	goto bq
d2:
	jK = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jK {
		goto br
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = jL
	if jL != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
br:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	jM = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < jM {
		goto bs
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = jN
	if jN != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bs:
	rP = *(*int32)(unsafe.Add(a, uint32(C)+4))
	rQ = m.G12
	if rP == rQ {
		goto d4
	}
	rR = *(*int32)(unsafe.Add(a, uint32(b)+132))
	jS = rR
	b8 = C
	jT = -2147483647
	jU = b + 36
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jS
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b6
	k = Fn2715(m, b8, jU, jT)
	a = m.M
	rS = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn2702(m, rS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	jV = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < jV {
		goto bt
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = jW
	if jW != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
bt:
	jX = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < jX {
		goto bu
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = jY
	if jY != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
bu:
	br = 0
	if k != 0 {
		goto d6
	}
	jZ = 0
	c4 = c
	c5 = e
	c6 = jZ
	c7 = cH
	c8 = d
	c9 = j
	da = f
	db = h
	dc = g
	dd = jZ
	de = br
	goto n
d4:
	cK = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cK
	ep = *(*int32)(unsafe.Add(a, uint32(C)+8))
	jO = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < jO {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = jO + 1
d7:
	jP = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < jP {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = jP + 1
d8:
	jQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < jQ {
		goto bv
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = jR
	if jR != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bv:
	jS = cK
	b8 = ep
	jT = 2
	jU = b + 32
	goto d5
d6:
	rT = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[35])))
	rU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j1 = *(*int32)(unsafe.Add(a, uint32(rU)+72))
	if j1 == 0 {
		goto d9
	}
	rV = m.T0[j1].(func(*base.Module, int32, int32) int32)(m, l0, j0)
	a = m.M
	u = rV
ea:
	eq = 74
	if u != 0 {
		goto eb
	}
	c4 = c
	c5 = e
	c6 = 0
	c7 = eq
	c8 = d
	c9 = j
	da = f
	db = h
	dc = g
	dd = k
	de = br
	goto n
d9:
	rW = m.Env.PyObject_GetAttr(m, l0, j0)
	a = m.M
	u = rW
	goto ea
eb:
	er = *(*int32)(unsafe.Add(a, uint32(u)+4))
	rX = m.G27
	if er != rX {
		goto ec
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if j2 <= 1073741823 {
		goto ed
	}
	y = u
V:
	sa = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(sa)+uint32(_consts[36])))
	sb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j6 = *(*int32)(unsafe.Add(a, uint32(sb)+72))
	if j6 == 0 {
		goto ee
	}
	sc = m.T0[j6].(func(*base.Module, int32, int32) int32)(m, l0, j5)
	a = m.M
	v = sc
ef:
	if v != 0 {
		goto eg
	}
	eN = y
	eO = e
	eP = 0
	eQ = eq
	eR = d
	eS = j
	eT = f
	eU = h
	eV = g
	eW = k
	eX = br
	goto L
bw:
	if 1073741823 < es {
		y = cM
		goto V
	}
	j4 = es + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = j4
	if j4 != 0 {
		y = cM
		goto V
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	y = cM
	goto V
ec:
	rY = m.G26
	if er != rY {
		goto eh
	}
	rZ = m.G26
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)+44))
	r1 = m.T0[r0].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	cL = r1
bx:
	if cL != 0 {
		goto ei
	}
	e6 = u
	e7 = 74
	e8 = e
	e9 = j
	fa = h
	fb = g
	fc = k
	fd = d
	fe = f
	goto af
ed:
	j3 = j2 + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = j3
	cM = u
	es = j3
	goto bw
eh:
	r2 = m.G10
	if er == r2 {
		r3 = m.G10
		r4 = *(*int32)(unsafe.Add(a, uint32(r3)+44))
		r5 = m.T0[r4].(func(*base.Module, int32) int32)(m, u)
		a = m.M
		cL = r5
		goto bx
	}
	r6 = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[27])))
	r8 = m.Env.PyObject_Format(m, u, r7)
	a = m.M
	cL = r8
	goto bx
ei:
	r9 = *(*int32)(unsafe.Add(a, uint32(u)))
	cM = cL
	es = r9
	goto bw
ee:
	sd = m.Env.PyObject_GetAttr(m, l0, j5)
	a = m.M
	v = sd
	goto ef
eg:
	et = *(*int32)(unsafe.Add(a, uint32(v)+4))
	se = m.G27
	if et != se {
		goto ej
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if j7 <= 1073741823 {
		goto ek
	}
	J = v
W:
	ev = m.G1
	sr = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sr
	ss = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ss
	st = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = st
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J
	su = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	sv = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ka = su + sv + 10
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ka
	kb = *(*int32)(unsafe.Add(a, uint32(J)+16))
	kc = 25
	kd = 31
	ke = 2
	kf = 7
	kg = *(*int32)(unsafe.Add(a, uint32(y)+16))
	kh = kb<<(uint(kc)%32)>>(uint(kd)%32) + int32(uint32(kb)>>(uint(ke)%32))&kf | (kg<<(uint(kc)%32)>>(uint(kd)%32) + int32(uint32(kg)>>(uint(ke)%32))&kf)
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = kh
	n = Fn2825(m, b+32, 5, ka, kh)
	a = m.M
	if n != 0 {
		goto el
	}
	kv = y
	kw = 0
	kx = eq
	ky = J
	kz = br
em:
	kA = 0
	cb = kv
	cc = c
	cd = e
	ce = kw
	cf = kx
	cg = kA
	ch = d
	ci = j
	cj = f
	ck = h
	cl = g
	cm = k
	cn = ky
	co = kz
	cp = kA
	goto k
by:
	if 1073741823 < eu {
		J = cO
		goto W
	}
	j9 = eu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = j9
	if j9 != 0 {
		J = cO
		goto W
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	J = cO
	goto W
ej:
	sf = m.G26
	if et != sf {
		goto en
	}
	sg = m.G26
	sh = *(*int32)(unsafe.Add(a, uint32(sg)+44))
	si = m.T0[sh].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	cN = si
bz:
	if cN != 0 {
		goto eo
	}
	ml = v
	mm = y
	mn = 74
	mo = h
	mp = g
	mq = k
	goto ap
ek:
	j8 = j7 + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = j8
	eu = j8
	cO = v
	goto by
en:
	sj = m.G10
	if et == sj {
		sk = m.G10
		sl = *(*int32)(unsafe.Add(a, uint32(sk)+44))
		sm = m.T0[sl].(func(*base.Module, int32) int32)(m, v)
		a = m.M
		cN = sm
		goto bz
	}
	sn = m.G1
	so = *(*int32)(unsafe.Add(a, uint32(sn)+uint32(_consts[27])))
	sp = m.Env.PyObject_Format(m, v, so)
	a = m.M
	cN = sp
	goto bz
eo:
	sq = *(*int32)(unsafe.Add(a, uint32(v)))
	eu = sq
	cO = cN
	goto by
X:
	c4 = c
	c5 = e
	c6 = n
	c7 = eI
	c8 = d
	c9 = j
	da = f
	db = h
	dc = g
	dd = k
	de = eJ
	goto n
bA:
	eN = lz
	eO = e
	eP = n
	eQ = lA
	eR = d
	eS = j
	eT = f
	eU = h
	eV = g
	eW = k
	eX = lB
	goto L
ep:
	kB = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < kB {
		goto bB
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = kC
	if kC != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bB:
	kD = 0
	sI = m.Env.PyObject_SetItem(m, aN, n, z)
	a = m.M
	if kD <= sI {
		goto eq
	}
	eY = aN
	eZ = z
	e0 = n
	e1 = 76
	e2 = h
	e3 = g
	e4 = k
	e5 = kD
	goto K
el:
	ki = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ki {
		goto bC
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = kj
	if kj != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bC:
	kk = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < kk {
		goto bD
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = kl
	if kl != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bD:
	ew = m.Env.PyObject_Size(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ew
	km = 76
	if ew == -1 {
		eI = km
		eJ = br
		goto X
	}
	cP = m.Env.PyLong_FromSsize_t(m, ew)
	a = m.M
	if cP == 0 {
		eI = km
		eJ = br
		goto X
	}
	kn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < kn {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = kn + 1
er:
	sw = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = sw
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	cQ = 0
	sx = m.G1
	sy = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[40])))
	ex = m.Env.PyObject_VectorcallMethod(m, sy, b+16, int32(-2147483646), cQ)
	a = m.M
	Fn2702(m, k)
	a = m.M
	ko = 76
	if ex == cQ {
		ff = cP
		fg = n
		fh = ko
		fi = e
		fj = j
		fk = h
		fl = g
		fm = k
		fn = d
		fo = f
		fp = cQ
		goto ag
	}
	z = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if z == 0 {
		kp = 0
		Z = cP
		aV = kp
		aW = n
		aX = ko
		aY = e
		aZ = j
		a0 = h
		a1 = g
		a2 = k
		a3 = d
		a4 = f
		a5 = ex
		a6 = cQ
		a7 = kp
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = cP
	sz = m.G5
	kq = *(*int32)(unsafe.Add(a, uint32(sz)))
	if 1073741823 < kq {
		goto es
	}
	sA = m.G5
	*(*int32)(unsafe.Add(a, uint32(sA))) = kq + 1
es:
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = ex
	sB = m.G5
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = sB
	kr = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < kr {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = kr + 1
et:
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = n
	ks = 76
	ey = 0
	sC = m.G1
	sD = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[41])))
	ar = Fn2714(m, sD)
	a = m.M
	if ar == ey {
		lz = z
		lA = ks
		lB = ey
		goto bA
	}
	sE = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[42])))
	sF = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	ku = *(*int32)(unsafe.Add(a, uint32(sF)+72))
	if ku == 0 {
		goto eu
	}
	sG = m.T0[ku].(func(*base.Module, int32, int32) int32)(m, ar, kt)
	a = m.M
	aN = sG
ev:
	if aN != 0 {
		goto ep
	}
	kv = z
	kw = n
	kx = ks
	ky = ar
	kz = ey
	goto em
eu:
	sH = m.Env.PyObject_GetAttr(m, ar, kt)
	a = m.M
	aN = sH
	goto ev
eq:
	kE = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < kE {
		goto bE
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = kF
	if kF != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bE:
	kG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < kG {
		goto bF
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = kH
	if kH != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bF:
	s = m.Env.PyDict_New(m)
	a = m.M
	if s == 0 {
		eI = 77
		eJ = 0
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ez
	kI = m.G1
	sJ = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = sJ
	sK = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[44])))
	K = Fn2715(m, sK, b+16|4, -2147483645)
	a = m.M
	if K == 0 {
		df = b
		dg = 0
		dh = c
		di = e
		dj = n
		dk = 82
		dl = d
		dm = j
		dn = f
		do = h
		dp = g
		dq = k
		dr = s
		ds = ez
		goto o
	}
	D = m.Env.PyDict_New(m)
	a = m.M
	if D != 0 {
		goto ew
	}
	cV = K
	cW = 83
	cX = ez
Y:
	df = b
	dg = cV
	dh = c
	di = e
	dj = n
	dk = cW
	dl = d
	dm = j
	dn = f
	do = h
	dp = g
	dq = k
	dr = s
	ds = cX
	goto o
ew:
	eA = 83
	bs = m.Env.PyDict_New(m)
	a = m.M
	if bs == 0 {
		eY = D
		eZ = K
		e0 = n
		e1 = eA
		e2 = h
		e3 = g
		e4 = k
		e5 = s
		goto K
	}
	kJ = 0
	sL = m.G1
	sM = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[45])))
	sN = m.Env.PyDict_SetItem(m, D, sM, bs)
	a = m.M
	if sN < kJ {
		Z = D
		aV = K
		aW = n
		aX = eA
		aY = e
		aZ = j
		a0 = h
		a1 = g
		a2 = k
		a3 = d
		a4 = f
		a5 = bs
		a6 = s
		a7 = kJ
		goto d
	}
	kK = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < kK {
		goto bG
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = kL
	if kL != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bG:
	eB = 0
	sO = *(*int32)(unsafe.Add(a, uint32(b)+140))
	sP = m.Env.PyDict_SetItem(m, D, sO, l0)
	a = m.M
	if sP < eB {
		ms = D
		mt = K
		mu = n
		mv = eA
		mw = h
		mx = g
		my = k
		mz = s
		mA = eB
		goto ao
	}
	cR = Fn2827(m, K, D, s)
	a = m.M
	if cR == 0 {
		Z = D
		aV = K
		aW = n
		aX = 81
		aY = e
		aZ = j
		a0 = h
		a1 = g
		a2 = k
		a3 = d
		a4 = f
		a5 = 0
		a6 = s
		a7 = eB
		goto d
	}
	kM = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < kM {
		goto bH
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = kN
	if kN != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bH:
	kO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < kO {
		goto bI
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = kP
	if kP != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bI:
	kQ = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < kQ {
		goto bJ
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = kR
	if kR != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
bJ:
	kS = 0
	sQ = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[46])))
	o = Fn2828(m, s, sR)
	a = m.M
	if o == 0 {
		lz = kS
		lA = 86
		lB = s
		goto bA
	}
	kT = 87
	q = m.Env.PyList_AsTuple(m, j)
	a = m.M
	if q == 0 {
		cV = kS
		cW = kT
		cX = o
		goto Y
	}
	sS = m.G18
	if q == sS {
		goto bK
	}
	sT = m.G17
	if q == sT {
		goto bK
	}
	sU = m.G5
	if q != sU {
		goto ex
	}
bK:
	sV = m.G18
	kW = base.B2i32(q == sV)
ey:
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	if kW != 0 {
		goto ez
	}
	if 1073741823 < aO {
		goto bL
	}
	kX = aO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = kX
	if kX != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bL:
	kY = m.G5
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	if 1073741823 < kZ {
		E = kY
		goto j
	}
	k0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(k0))) = kZ + 1
	E = k0
j:
	sW = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[47])))
	sX = *(*int32)(unsafe.Add(a, uint32(o)+4))
	k2 = *(*int32)(unsafe.Add(a, uint32(sX)+76))
	if k2 == 0 {
		goto eA
	}
	sY = m.T0[k2].(func(*base.Module, int32, int32, int32) int32)(m, o, k1, E)
	a = m.M
	k3 = sY
eB:
	k4 = 0
	if k4 <= k3 {
		goto eC
	}
	cS = 0
	ae = cS
	af = b
	ag = k4
	bA = c
	ah = cS
	bB = e
	bC = n
	bD = kT
	ai = cS
	aj = cS
	bE = d
	bF = j
	bG = f
	bH = h
	bI = g
	bJ = k
	ak = E
	bK = s
	bL = o
	goto i
ex:
	kU = 0
	kV = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if kU <= kV {
		kW = kV
		goto ey
	}
	Z = q
	aV = kU
	aW = n
	aX = 87
	aY = e
	aZ = j
	a0 = h
	a1 = g
	a2 = k
	a3 = d
	a4 = f
	a5 = 0
	a6 = s
	a7 = o
	goto d
ez:
	if 1073741823 < aO {
		E = q
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aO + 1
	if aO == 1073741823 {
		E = q
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aO
	if aO != 0 {
		E = q
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	E = q
	goto j
eA:
	sZ = m.Env.PyObject_SetAttr(m, o, k1, E)
	a = m.M
	k3 = sZ
	goto eB
eC:
	k5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < k5 {
		goto bM
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = k6
	if k6 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bM:
	s0 = m.G18
	if f == s0 {
		goto bN
	}
	s1 = m.G17
	if f == s1 {
		goto bN
	}
	s2 = m.G5
	if f != s2 {
		goto eD
	}
bN:
	s3 = m.G18
	k9 = base.B2i32(f == s3)
eE:
	if k9 == 0 {
		goto eF
	}
	la = *(*int32)(unsafe.Add(a, uint32(f)))
	if la < 1073741824 {
		lc = la
		eD = f
		goto bO
	}
	as = f
bP:
	s4 = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[48])))
	s5 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	le = *(*int32)(unsafe.Add(a, uint32(s5)+76))
	if le == 0 {
		goto eG
	}
	s6 = m.T0[le].(func(*base.Module, int32, int32, int32) int32)(m, o, ld, as)
	a = m.M
	lf = s6
eH:
	lg = 0
	if lg <= lf {
		goto eI
	}
	cb = lg
	cc = c
	cd = e
	ce = n
	cf = 88
	cg = 0
	ch = d
	ci = j
	cj = f
	ck = h
	cl = g
	cm = k
	cn = as
	co = s
	cp = o
	goto k
eD:
	k7 = 0
	k8 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if k7 <= k8 {
		k9 = k8
		goto eE
	}
	cV = k7
	cW = 88
	cX = o
	goto Y
bO:
	*(*int32)(unsafe.Add(a, uint32(eD))) = lc + 1
	as = eD
	goto bP
eF:
	eC = m.G5
	lb = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < lb {
		as = eC
		goto bP
	}
	lc = lb
	eD = eC
	goto bO
eG:
	s7 = m.Env.PyObject_SetAttr(m, o, ld, as)
	a = m.M
	lf = s7
	goto eH
eI:
	lh = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < lh {
		goto bQ
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = li
	if li != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bQ:
	eE = 89
	lj = 0
	s8 = m.G1
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[49])))
	at = Fn2714(m, s9)
	a = m.M
	if at == 0 {
		fy = b
		fz = 0
		fA = c
		fB = e
		fC = n
		fD = eE
		fE = lj
		fF = d
		fG = j
		fH = f
		fI = h
		fJ = g
		fK = k
		fL = s
		fM = o
		goto ac
	}
	ta = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[50])))
	tb = *(*int32)(unsafe.Add(a, uint32(at)+4))
	ll = *(*int32)(unsafe.Add(a, uint32(tb)+72))
	if ll == 0 {
		goto eJ
	}
	tc = m.T0[ll].(func(*base.Module, int32, int32) int32)(m, at, lk)
	a = m.M
	L = tc
eK:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = L
	if L != 0 {
		goto eL
	}
	fy = b
	fz = at
	fA = c
	fB = e
	fC = n
	fD = eE
	fE = lj
	fF = d
	fG = j
	fH = f
	fI = h
	fJ = g
	fK = k
	fL = s
	fM = o
	goto ac
eJ:
	td = m.Env.PyObject_GetAttr(m, at, lk)
	a = m.M
	L = td
	goto eK
eL:
	lm = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < lm {
		goto bR
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ln
	if ln != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bR:
	te = *(*int32)(unsafe.Add(a, uint32(L)+4))
	tf = m.G12
	if te == tf {
		goto eM
	}
	b9 = L
	eG = 0
	ls = -2147483646
	lt = b + 20
eN:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eG
	cU = Fn2715(m, b9, lt, ls)
	a = m.M
	Fn2702(m, eG)
	a = m.M
	lu = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < lu {
		goto bS
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = lv
	if lv != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
bS:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eH
	if cU == eH {
		cV = eH
		cW = eE
		cX = o
		goto Y
	}
	lw = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < lw {
		goto bT
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = lx
	if lx != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
bT:
	ly = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ly {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ly + 1
eO:
	fN = b
	fO = o
	fP = c
	fQ = e
	fR = n
	fS = d
	fT = j
	fU = f
	fV = h
	fW = g
	fX = k
	fY = s
	fZ = o
	goto b4
eM:
	cT = *(*int32)(unsafe.Add(a, uint32(L)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(L)+12))
	lo = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < lo {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = lo + 1
eP:
	lp = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < lp {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = lp + 1
eQ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cT
	lq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < lq {
		goto bU
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = lr
	if lr != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bU:
	b9 = cT
	eG = eF
	ls = 3
	lt = b + 16
	goto eN
db:
	tj = m.Env.PyObject_GetAttr(m, l, lC)
	a = m.M
	aP = tj
	goto dc
dd:
	lG = m.Env.PyErr_Occurred(m)
	a = m.M
	if lG == 0 {
		goto eR
	}
	tm = m.G22
	tn = *(*int32)(unsafe.Add(a, uint32(tm)))
	to = m.Env.PyErr_GivenExceptionMatches(m, lG, tn)
	a = m.M
	if to == 0 {
		p = c0
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eR:
	lH = Fn2727(m, eK)
	a = m.M
	if lH == 0 {
		p = c0
		goto a
	}
	X = lH
	goto a1
de:
	ts = m.Env.PyObject_GetAttr(m, X, lI)
	a = m.M
	aQ = ts
	goto df
dg:
	tw = m.Env.PyObject_GetAttr(m, l, lQ)
	a = m.M
	N = tw
	goto dh
a5:
	ty = m.Env.PyList_Append(m, j, N)
	a = m.M
	if ty == -1 {
		p = lS
		goto a
	}
	goto dj
dk:
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = lW
	lX = b + 132
	if lW != 0 {
		c3 = lX
		goto l
	}
	eL = lX
	eM = N
	goto T
aZ:
	tC = m.Env.PyList_Append(m, d, Y)
	a = m.M
	if tC == -1 {
		p = lY
		goto a
	}
	goto c9
da:
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = l5
	l6 = b + 132
	if l5 != 0 {
		c3 = l6
		goto l
	}
	eL = l6
	eM = Y
	goto T
}
func Fn3698(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eS, b, bs, eT, aV, aW, bt, aX, eU, eV, bu, eW, bv, eX, bw, aY int32
	var eY, an, eZ, e0, e1, ao, bx, by, aZ, bz, e2, bA, e3, bB, ap, R int32
	var p, S, e4, a0, B, e5, bC, a1, aq, e6, e7, e8, ar, bD, bE, bF int32
	var bG, a2, bH, e9, as, e, g, bI, bJ, bK, bL, fa, a3, fb, X, bM int32
	var bN, fc, fd, fe, bO, q, ff, bP, fg, bQ, fh, fi, n, Y, bR, bS int32
	var fj, bT, fk, bU, fl, fm, C, bV, fn, fo, at, au, bW, bX, bY, bZ int32
	var T, Z, b0, b1, fp, D, b2, f, b3, b4, b5, b6, b7, b8, b9, ca int32
	var cb, cc, cd, fq, fr, ce, cf, cg, av, a4, fs, ch, ft, a5, aw, ax int32
	var ay, ci, az, aA, aa, h, r, E, fu, fv, cj, fw, a6, ck, a7, cl int32
	var a8, cm, a9, cn, co, fx, fy, fz, cp, cq, cr, cs, ct, cu, aB, aC int32
	var cv, cw, cx, cy, cz, cA, U, cB, s, cC, cD, cE, cF, fA, ba, fB int32
	var ab, cG, cH, fC, fD, fE, cI, t, fF, cJ, fG, cK, fH, fI, o, aD int32
	var cL, cM, cN, fJ, cO, fK, cP, fL, fM, F, fN, fO, aE, bb, cQ, cR int32
	var cS, cT, ac, G, cU, cV, fP, H, cW, bc, cX, cY, cZ, c0, c1, c2 int32
	var c3, c4, bd, c5, c6, be, c7, fQ, y, ad, fR, bf, fS, fT, c8, c9 int32
	var fU, aF, aG, da, V, aH, I, aI, aJ, db, dc, dd, de, df, i, j int32
	var k, aK, dg, dh, di, dj, dk, z, u, aL, dl, dm, dn, do, dp, aM int32
	var dq, dr, ds, dt, fV, J, A, fW, du, fX, fY, fZ, f0, f1, bg, dv int32
	var dw, bh, f2, dx, bi, dy, f3, f4, bj, dz, d, dA, f5, dB, f6, dC int32
	var f7, f8, c, K, dD, dE, f9, bk, ga, ae, dF, dG, gb, gc, gd, dH int32
	var L, dI, dJ, dK, dL, ge, bl, gf, af, dM, dN, gg, gh, gi, dO, N int32
	var dP, dQ, dR, dS, gj, bm, gk, ag, dT, dU, gl, gm, gn, dV, O, dW int32
	var dX, dY, dZ, gp, bn, gq, ah, d0, d1, gr, gs, gt, d2, P, d3, d4 int32
	var d5, d6, gu, bo, gv, ai, d7, d8, gw, gx, gy, d9, Q, ea, eb, ec int32
	var ed, ee, gz, gA, gB, aj, ef, eg, eh, ak, v, w, x, aN, W, ei int32
	var ej, gC, gD, gE, gF, gG, gH, al, ek, aO, el, em, en, eo, ep, eq int32
	var aP, er, es, aQ, et, eu, aR, ev, ew, ex, bp, ey, ez, bq, eA, eB int32
	var eC, br, eD, eE, eF, eG, aS, eH, eI, eJ, eK, eL, eM, eN, l, aT int32
	var eO, eP, aU, eQ, eR, am int32
	var gI int64
	_, _ = e1, e8
	eS = m.G0
	b = eS - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bs = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eT
	gI = *(*int64)(unsafe.Add(a, uint32(bs)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gI
	if l3 == 0 {
		goto O
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aV < 0 {
		goto m
	}
	if aV == 0 {
		goto O
	}
	switch l2 {
	case 0:
		goto P
	case 1:
		goto aB
	default:
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 16843
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq + 125320
	e6 = m.G15
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = m.Env.PyErr_Format(m, e7, aq+124861, b)
	a = m.M
e:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ar == 0 {
		goto n
	}
	bD = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bD {
		goto n
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bE
	if bE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
n:
	bF = m.G1
	Fn3457(m, bF+16829, 748, bF+4472)
	a = m.M
	am = 0
f:
	m.G0 = b + 128
	return am
Q:
	bI = 0
	bJ = m.Env.PyList_New(m, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bJ
	if bJ != 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	z = bI
	u = 752
g:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aL == 0 {
		goto o
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dl {
		goto o
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dm
	if dm != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
o:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dn
	if z == dn {
		goto p
	}
	do = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < do {
		goto p
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dp
	if dp != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
p:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aM == 0 {
		goto q
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dq {
		goto q
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dr
	if dr != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
q:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(S)+88))
	fV = m.G42
	if dt == ds {
		al = u
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	A = *(*int32)(unsafe.Add(a, uint32(fV)))
	if J == A {
		goto r
	}
	fW = *(*int32)(unsafe.Add(a, uint32(A)+4))
	du = *(*int32)(unsafe.Add(a, uint32(fW)+84))
	if du&67108864 == 0 {
		goto aE
	}
	fX = Fn3474(m, J, A)
	a = m.M
	bj = fX
R:
	if bj == 0 {
		al = u
		goto h
	}
r:
	dz = m.G1
	Fn3457(m, dz+16829, u, dz+4472)
	a = m.M
	Fn3458(m, S, b+124, b+116, b+120)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+116))
	dA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dA {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dA + 1
aF:
	f5 = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[53])))
	f6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(f6)+72))
	if dC == 0 {
		goto aG
	}
	f7 = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, d, dB)
	a = m.M
	c = f7
aH:
	K = 756
	if c != 0 {
		goto aI
	}
	dD = 0
	v = dD
	w = dD
	x = K
b:
	aN = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = W
	Fn3438(m, w)
	a = m.M
	Fn3438(m, v)
	a = m.M
	Fn3700(m, aN, b+100, b+96, b+92)
	a = m.M
	Fn3458(m, aN, b+112, b+108, b+104)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ei {
		goto S
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ej
	if ej != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	gC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	gD = *(*int32)(unsafe.Add(a, uint32(b)+96))
	gE = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn3459(m, aN, gC, gD, gE)
	a = m.M
	gF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	gG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn3496(m, aN, gF, gG, gH)
	a = m.M
	al = x
h:
	ek = *(*int32)(unsafe.Add(a, uint32(S)+92))
	aO = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = as
	if aO == 0 {
		goto s
	}
	el = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < el {
		goto s
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = em
	if em != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
s:
	if e == 0 {
		goto t
	}
	en = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < en {
		goto t
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eo
	if eo != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	if g == 0 {
		goto u
	}
	ep = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ep {
		goto u
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eq
	if eq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aP == 0 {
		goto v
	}
	er = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < er {
		goto v
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = es
	if es != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
v:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aQ == 0 {
		goto w
	}
	et = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < et {
		goto w
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eu
	if eu != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
w:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aR == 0 {
		goto x
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ev {
		goto x
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ew
	if ew != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
x:
	ex = m.G1
	Fn3457(m, ex+16829, al, ex+4472)
	a = m.M
	l = 0
c:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aT == 0 {
		goto y
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eO {
		goto y
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eP
	if eP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
y:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aU == 0 {
		am = l
		goto f
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eQ {
		am = l
		goto f
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eR
	if eR != 0 {
		am = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	am = l
	goto f
aJ:
	bG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bG {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bG + 1
aK:
	a2 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bH {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bH + 1
aL:
	e9 = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	as = B
	e = a2
	g = e9
	goto Q
z:
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	S = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	e4 = *(*int32)(unsafe.Add(a, uint32(S)+92))
	a0 = e4
aM:
	B = *(*int32)(unsafe.Add(a, uint32(a0)))
	if B == 0 {
		goto aN
	}
	e5 = m.G5
	if B != e5 {
		goto aJ
	}
aN:
	bC = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if bC != 0 {
		a0 = bC
		goto aM
	}
	a1 = 0
	as = a1
	e = a1
	g = a1
	goto Q
O:
	if l2 != 1 {
		goto aC
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bz {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bz + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aZ
	e2 = m.G18
	bA = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < bA {
		goto aP
	}
	e3 = m.G18
	*(*int32)(unsafe.Add(a, uint32(e3))) = bA + 1
aP:
	bB = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bB
	ap = bB
	goto z
m:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ao == 0 {
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bx {
		goto e
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = by
	if by != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto e
P:
	aX = 0
	eU = m.G1
	eV = Fn3584(m, l3, l1+l2<<2, b+64, aX, b+56, l2, aV, eU+16843, aX)
	a = m.M
	if eV < aX {
		goto m
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bu != 0 {
		aY = bu
		goto aQ
	}
	eW = m.G18
	bv = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < bv {
		goto aR
	}
	eX = m.G18
	*(*int32)(unsafe.Add(a, uint32(eX))) = bv + 1
aR:
	bw = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bw
	aY = bw
aQ:
	if l2 != 0 {
		ap = aY
		goto z
	}
	eY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if eY != 0 {
		ap = aY
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an + 16843
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = an + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = an + 125320
	eZ = m.G15
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_Format(m, e0, an+124861, b+32)
	a = m.M
	goto m
aB:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bt {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bt + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aW
	goto P
T:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	l = eN
	goto c
aD:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bK
	bL = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[54])))
	a3 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[55])))
	fb = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, fa, a3, fb)
	a = m.M
	if X == bK {
		goto aT
	}
	bM = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bM {
		q = X
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bM + 1
	q = X
U:
	ff = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[56])))
	fg = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(fg)+72))
	if bQ == 0 {
		goto aU
	}
	fh = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, q, bP)
	a = m.M
	n = fh
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n
	Y = 754
	if n != 0 {
		goto aW
	}
	i = q
	j = Y
	k = 0
d:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aK == 0 {
		goto A
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dg {
		goto A
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dh
	if dh != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
A:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = di
	if k == di {
		z = i
		u = j
		goto g
	}
	dj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dj {
		z = i
		u = j
		goto g
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dk
	if dk != 0 {
		z = i
		u = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	z = i
	u = j
	goto g
V:
	df = 0
	i = df
	j = 754
	k = df
	goto d
aT:
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == 0 {
		goto aX
	}
	fc = m.G22
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_GivenExceptionMatches(m, bN, fd)
	a = m.M
	if fe == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	bO = Fn3476(m, a3)
	a = m.M
	if bO == 0 {
		goto V
	}
	q = bO
	goto U
aU:
	fi = m.Env.PyObject_GetAttr(m, q, bP)
	a = m.M
	n = fi
	goto aV
aW:
	bR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bR {
		goto W
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bS
	if bS != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
W:
	fj = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[57])))
	fk = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(fk)+72))
	if bU == 0 {
		goto aY
	}
	fl = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, R, bT)
	a = m.M
	C = fl
aZ:
	if C != 0 {
		goto a0
	}
	bV = 0
	i = bV
	j = Y
	k = bV
	goto d
aY:
	fm = m.Env.PyObject_GetAttr(m, R, bT)
	a = m.M
	C = fm
	goto aZ
a0:
	fn = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fo = m.G12
	if fn == fo {
		goto a1
	}
	T = 0
	Z = n
	b0 = b + 68
	b1 = -2147483647
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	fp = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[58])))
	if D == 0 {
		cc = C
		goto a3
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b2 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = b2 + 1
a4:
	f = m.Env.PyObject_Vectorcall(m, Z, b0, b1, D)
	a = m.M
	if T == 0 {
		goto B
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b3 {
		goto B
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b4
	if b4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b5 {
		goto X
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b6
	if b6 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
X:
	b7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b7 {
		goto Y
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b8
	if b8 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Y:
	b9 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b9 {
		goto Z
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ca
	if ca != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
Z:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cb
	if f != 0 {
		goto a5
	}
	cc = cb
a3:
	i = cc
	j = Y
	k = 0
	goto d
a1:
	at = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = at
	au = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bW {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bW + 1
a6:
	bX = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bX {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bX + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au
	bY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bY {
		goto aa
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bZ
	if bZ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aa:
	T = at
	Z = au
	b0 = b + 64
	b1 = 2
	goto a2
a5:
	cd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fq = m.G14
	if cd == fq {
		goto a8
	}
	fr = m.G13
	if cd != fr {
		goto a9
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	ce = *(*int32)(unsafe.Add(a, uint32(f)))
	if ce <= 1073741823 {
		goto ba
	}
	az = f
	aA = 0
	aa = 0
C:
	h = 0
	r = az
	E = aA
bb:
	if aa != 0 {
		goto bc
	}
	fu = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fv = m.G14
	cj = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if fu != fv {
		goto bd
	}
	if cj <= E {
		goto i
	}
	fw = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(fw+E<<2)))
	ck = *(*int32)(unsafe.Add(a, uint32(a6)))
	if ck < 1073741824 {
		a8 = a6
		cm = ck
		goto ab
	}
	a9 = a6
ac:
	s = a9
	cC = E + 1
be:
	if h == 0 {
		goto D
	}
	cD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cD {
		goto D
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cE
	if cE != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	cF = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[54])))
	ba = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[55])))
	fB = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, fA, ba, fB)
	a = m.M
	if ab == 0 {
		goto bf
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cG {
		t = ab
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cG + 1
	t = ab
ad:
	fF = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[59])))
	fG = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(fG)+72))
	if cK == 0 {
		goto bg
	}
	fH = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, t, cJ)
	a = m.M
	o = fH
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = o
	aD = 753
	if o != 0 {
		goto bi
	}
	cL = 0
	V = s
	aH = t
	I = cL
	aI = aD
	aJ = cL
E:
	db = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < db {
		goto ae
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dc
	if dc != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ae:
	if I == 0 {
		goto F
	}
	dd = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dd {
		goto F
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = de
	if de != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
F:
	i = aH
	j = aI
	k = aJ
	goto d
af:
	if 1073741823 < a5 {
		az = aw
		aA = ax
		aa = ay
		goto C
	}
	ci = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ci
	if ci != 0 {
		az = aw
		aA = ax
		aa = ay
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	az = aw
	aA = ax
	aa = ay
	goto C
a9:
	av = m.Env.PyObject_GetIter(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = av
	a4 = 0
	if av == a4 {
		i = a4
		j = Y
		k = f
		goto d
	}
	fs = *(*int32)(unsafe.Add(a, uint32(av)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(fs)+112))
	if ch == 0 {
		i = a4
		j = Y
		k = f
		goto d
	}
	ft = *(*int32)(unsafe.Add(a, uint32(f)))
	a5 = ft
	aw = av
	ax = -1
	ay = ch
	goto af
ba:
	cf = ce + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cf
	cg = 0
	a5 = cf
	aw = f
	ax = cg
	ay = cg
	goto af
j:
	da = 0
	V = s
	aH = da
	I = da
	aI = aF
	aJ = aG
	goto E
bj:
	aF = 753
	aG = 0
	goto j
bk:
	U = 0
	cB = 754
	if h == U {
		i = U
		j = cB
		k = U
		goto d
	}
	V = h
	aH = U
	I = U
	aI = cB
	aJ = U
	goto E
i:
	cp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cp {
		goto ag
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cq
	if cq != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ag:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cr
	if h == cr {
		goto G
	}
	cs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cs {
		goto G
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ct
	if ct != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	cu = *(*int32)(unsafe.Add(a, uint32(S)+92))
	aB = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = as
	aC = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aB == 0 {
		goto H
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cv {
		goto H
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cw
	if cw != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
H:
	if e == 0 {
		goto I
	}
	cx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cx {
		goto I
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cy
	if cy != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	if g == 0 {
		l = aC
		goto c
	}
	cz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cz {
		l = aC
		goto c
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cA
	if cA == 0 {
		eN = aC
		goto T
	}
	l = aC
	goto c
bc:
	cn = m.T0[aa].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if cn != 0 {
		s = cn
		cC = E
		goto be
	}
	co = m.Env.PyErr_Occurred(m)
	a = m.M
	if co == 0 {
		goto i
	}
	fx = m.G25
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = Fn3495(m, co, fy)
	a = m.M
	if fz == 0 {
		goto bk
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
ab:
	*(*int32)(unsafe.Add(a, uint32(a8))) = cm + 1
	a9 = a8
	goto ac
bd:
	if cj <= E {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(r+E<<2+16)))
	cl = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cl {
		a9 = a7
		goto ac
	}
	a8 = a7
	cm = cl
	goto ab
ah:
	goto bj
bf:
	cH = m.Env.PyErr_Occurred(m)
	a = m.M
	if cH == 0 {
		goto bl
	}
	fC = m.G22
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_GivenExceptionMatches(m, cH, fD)
	a = m.M
	if fE == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bl:
	cI = Fn3476(m, ba)
	a = m.M
	if cI == 0 {
		goto ah
	}
	t = cI
	goto ad
bg:
	fI = m.Env.PyObject_GetAttr(m, t, cJ)
	a = m.M
	o = fI
	goto bh
bi:
	cM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cM {
		goto ai
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cN
	if cN != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ai:
	fJ = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[57])))
	fK = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(fK)+72))
	if cP == 0 {
		goto bm
	}
	fL = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, R, cO)
	a = m.M
	F = fL
bn:
	if F != 0 {
		goto bo
	}
	aF = aD
	aG = 0
	goto j
bm:
	fM = m.Env.PyObject_GetAttr(m, R, cO)
	a = m.M
	F = fM
	goto bn
bo:
	fN = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fO = m.G12
	if fN == fO {
		goto bp
	}
	ac = o
	G = 0
	cU = -2147483646
	cV = b + 64 | 4
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	fP = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[58])))
	if H == 0 {
		c5 = F
		c6 = G
		goto br
	}
	cW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cW {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = cW + 1
bs:
	bc = m.Env.PyObject_Vectorcall(m, ac, cV, cU, H)
	a = m.M
	if G == 0 {
		goto J
	}
	cX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cX {
		goto J
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cY
	if cY != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
J:
	cZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cZ {
		goto aj
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c0
	if c0 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aj:
	c1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c1 {
		goto ak
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c2
	if c2 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ak:
	c3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c3 {
		goto al
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = c4
	if c4 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
al:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bd
	if bc != 0 {
		goto bt
	}
	c5 = bd
	c6 = bd
br:
	V = s
	aH = c5
	I = c6
	aI = aD
	aJ = 0
	goto E
bp:
	aE = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cQ {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cQ + 1
bu:
	cR = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cR {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cR + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aE
	cS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cS {
		goto am
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cT
	if cT != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
am:
	ac = aE
	G = bb
	cU = 3
	cV = b + 64
	goto bq
bt:
	be = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = be
	if be == 0 {
		aF = aD
		aG = bc
		goto j
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c7 {
		y = be
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = c7 + 1
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	y = fQ
bw:
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = bc
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = s
	ad = *(*int32)(unsafe.Add(a, uint32(b)+124))
	fR = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if fR <= bf {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = bf + 1
	fS = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	*(*int32)(unsafe.Add(a, uint32(fS+bf<<2))) = y
by:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	fU = *(*int32)(unsafe.Add(a, uint32(b)+116))
	h = s
	r = fU
	E = cC
	goto bb
bx:
	fT = m.Env.PyList_Append(m, ad, y)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c8 {
		goto an
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c9
	if c9 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
an:
	if fT == 0 {
		goto by
	}
	aF = 752
	aG = 0
	goto j
bz:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ey = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ey {
		goto ao
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = ez
	if ez != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
ao:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eA = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < eA {
		goto ap
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = eB
	if eB != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
ap:
	eC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eC {
		goto K
	}
	br = eC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = br
	if br != 0 {
		eE = br
		goto bA
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	eD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eD {
		goto K
	}
	eE = eD
bA:
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eF
	if eF != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	eG = *(*int32)(unsafe.Add(a, uint32(S)+92))
	aS = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = as
	if aS == 0 {
		goto L
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eH {
		goto L
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eI
	if eI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
L:
	if e == 0 {
		goto M
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eJ {
		goto M
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eK
	if eK != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	if g == 0 {
		l = ak
		goto c
	}
	eL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eL {
		l = ak
		goto c
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eM
	if eM != 0 {
		l = ak
		goto c
	}
	eN = ak
	goto T
aE:
	fY = *(*int32)(unsafe.Add(a, uint32(J)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+84))
	if -1 < fZ {
		goto k
	}
	if -1 < du {
		goto k
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if f0&1073741824 == 0 {
		goto k
	}
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+87)))
	if f1&64 == 0 {
		goto k
	}
	bg = *(*int32)(unsafe.Add(a, uint32(J)+172))
	if bg == 0 {
		goto bB
	}
	dv = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	if dv < 1 {
		al = u
		goto h
	}
	dw = dv
	bh = bg + 16
bC:
	f2 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if f2 == A {
		goto r
	}
	dx = dw + -1
	if dx == 0 {
		al = u
		goto h
	}
	dw = dx
	bh = bh + 4
	goto bC
k:
	f4 = m.Env.PyErr_GivenExceptionMatches(m, J, A)
	a = m.M
	bj = f4
	goto R
bB:
	bi = J
bD:
	if bi == 0 {
		goto bE
	}
	dy = *(*int32)(unsafe.Add(a, uint32(bi)+128))
	if dy != A {
		bi = dy
		goto bD
	}
	goto r
bE:
	f3 = m.G24
	bj = base.B2i32(A == f3)
	goto R
aG:
	f8 = m.Env.PyObject_GetAttr(m, d, dB)
	a = m.M
	c = f8
	goto aH
aI:
	dE = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[54])))
	bk = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[60])))
	ga = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, f9, bk, ga)
	a = m.M
	if ae == 0 {
		goto bF
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dF {
		L = ae
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dF + 1
	L = ae
aq:
	dI = Fn3699(m, c, L)
	a = m.M
	if dI < 0 {
		v = c
		w = L
		x = K
		goto b
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dJ {
		goto ar
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dK
	if dK != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ar:
	if dI == 0 {
		goto l
	}
	dL = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[54])))
	bl = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[61])))
	gf = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, ge, bl, gf)
	a = m.M
	if af == 0 {
		goto bG
	}
	dM = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dM {
		N = af
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dM + 1
	N = af
as:
	dP = Fn3699(m, c, N)
	a = m.M
	if dP < 0 {
		v = c
		w = N
		x = K
		goto b
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dQ {
		goto at
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dR
	if dR != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
at:
	if dP == 0 {
		goto l
	}
	dS = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[54])))
	bm = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[62])))
	gk = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, gj, bm, gk)
	a = m.M
	if ag == 0 {
		goto bH
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dT {
		O = ag
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dT + 1
	O = ag
au:
	dW = Fn3699(m, c, O)
	a = m.M
	if dW < 0 {
		v = c
		w = O
		x = K
		goto b
	}
	dX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dX {
		goto av
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dY
	if dY != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
av:
	if dW == 0 {
		goto l
	}
	dZ = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[54])))
	bn = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[63])))
	gq = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, gp, bn, gq)
	a = m.M
	if ah == 0 {
		goto bI
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < d0 {
		P = ah
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = d0 + 1
	P = ah
aw:
	d3 = Fn3699(m, c, P)
	a = m.M
	if d3 < 0 {
		v = c
		w = P
		x = K
		goto b
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d4 {
		goto ax
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d5
	if d5 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ax:
	if d3 == 0 {
		goto l
	}
	d6 = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[54])))
	bo = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[64])))
	gv = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, gu, bo, gv)
	a = m.M
	if ai == 0 {
		goto bJ
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < d7 {
		Q = ai
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = d7 + 1
	Q = ai
ay:
	ea = Fn3699(m, c, Q)
	a = m.M
	if ea < 0 {
		v = c
		w = Q
		x = K
		goto b
	}
	eb = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eb {
		goto az
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ec
	if ec != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
az:
	ed = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ed {
		goto aA
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ee
	if ee != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aA:
	if ea != 0 {
		gz = m.Env.PyThreadState_Get(m)
		a = m.M
		gA = *(*int32)(unsafe.Add(a, uint32(b)+124))
		gB = *(*int32)(unsafe.Add(a, uint32(b)+120))
		Fn3496(m, gz, gA, d, gB)
		a = m.M
		aj = 0
		*(*int32)(unsafe.Add(a, uint32(b)+116)) = aj
		*(*int32)(unsafe.Add(a, uint32(b)+124)) = aj
		*(*int32)(unsafe.Add(a, uint32(b)+120)) = aj
		v = aj
		w = aj
		x = 757
		goto b
	}
N:
	eh = 0
	ak = m.Env.PyList_New(m, eh)
	a = m.M
	if ak != 0 {
		goto bz
	}
	v = 0
	w = eh
	x = 758
	goto b
l:
	ef = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ef {
		goto N
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eg
	if eg != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto N
a:
	v = c
	w = 0
	x = K
	goto b
bF:
	dG = m.Env.PyErr_Occurred(m)
	a = m.M
	if dG == 0 {
		goto bK
	}
	gb = m.G22
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = m.Env.PyErr_GivenExceptionMatches(m, dG, gc)
	a = m.M
	if gd == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bK:
	dH = Fn3476(m, bk)
	a = m.M
	if dH == 0 {
		goto a
	}
	L = dH
	goto aq
bG:
	dN = m.Env.PyErr_Occurred(m)
	a = m.M
	if dN == 0 {
		goto bL
	}
	gg = m.G22
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = m.Env.PyErr_GivenExceptionMatches(m, dN, gh)
	a = m.M
	if gi == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bL:
	dO = Fn3476(m, bl)
	a = m.M
	if dO == 0 {
		goto a
	}
	N = dO
	goto as
bH:
	dU = m.Env.PyErr_Occurred(m)
	a = m.M
	if dU == 0 {
		goto bM
	}
	gl = m.G22
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = m.Env.PyErr_GivenExceptionMatches(m, dU, gm)
	a = m.M
	if gn == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bM:
	dV = Fn3476(m, bm)
	a = m.M
	if dV == 0 {
		goto a
	}
	O = dV
	goto au
bI:
	d1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d1 == 0 {
		goto bN
	}
	gr = m.G22
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	gt = m.Env.PyErr_GivenExceptionMatches(m, d1, gs)
	a = m.M
	if gt == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bN:
	d2 = Fn3476(m, bn)
	a = m.M
	if d2 == 0 {
		goto a
	}
	P = d2
	goto aw
bJ:
	d8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d8 == 0 {
		goto bO
	}
	gw = m.G22
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = m.Env.PyErr_GivenExceptionMatches(m, d8, gx)
	a = m.M
	if gy == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bO:
	d9 = Fn3476(m, bo)
	a = m.M
	if d9 != 0 {
		Q = d9
		goto ay
	}
	goto a
	goto a
}
func Fn6073(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, lj, b, dW, dX, dY, lk, cN, ll, bm, dZ, d0, lm, ln, lo, d1 int32
	var cO, d2, an, lp, d3, lq, d4, lr, ls, x, d5, d6, d7, d8, lt, lu int32
	var bI, bJ, d9, ea, eb, ec, aT, ed, ee, ef, e, eg, eh, ei, cP, ej int32
	var ek, el, lv, em, lw, en, lx, ly, l, ao, eo, lz, lA, K, ep, cQ int32
	var eq, er, es, bn, lB, et, eu, ap, lC, ev, ew, lD, lE, ex, c, ey int32
	var lF, ez, eA, aq, eB, eC, eD, bK, lG, ar, eE, lH, bL, bM, eF, eG int32
	var eH, eI, bo, eJ, aU, eK, eL, bp, eM, eN, eO, eP, eQ, eR, eS, eT int32
	var eU, eV, bq, br, lI, cR, as, lJ, eW, cS, eX, cT, eY, lK, bs, o int32
	var p, lL, eZ, lM, e0, lN, lO, h, bN, e1, lP, X, e2, lQ, lR, L int32
	var e3, e4, e5, e6, e7, e8, e9, lS, fa, fb, at, lT, fc, fd, lU, lV int32
	var fe, lW, lX, cU, ff, fg, i, fh, lY, fi, fj, au, fk, fl, fm, bO int32
	var lZ, av, fn, l3, bP, bQ, fo, fp, fq, fr, bt, aV, fs, ft, fu, q int32
	var fv, fw, fx, fy, fz, fA, fB, bu, l4, cV, aw, l5, fC, cW, fD, cX int32
	var fE, l6, bR, ax, ay, fF, l7, fG, fH, fI, l8, cY, l9, bv, fJ, fK int32
	var ma, mb, mc, fL, cZ, md, me, c0, fM, fN, Y, c1, Z, mf, mg, bS int32
	var bT, fO, fP, fQ, fR, bw, aW, fS, fT, g, fU, fV, fW, fX, fY, c2 int32
	var bx, c3, mh, fZ, f0, f1, f, bU, f2, mi, mj, N, mk, f3, ml, f4 int32
	var mm, mn, y, f5, f6, mo, f7, mp, f8, mq, mr, aa, ms, mt, bV, bW int32
	var f9, ga, gb, gc, by, c4, gd, ge, mu, ab, gf, gg, gh, gi, gj, gk int32
	var gl, gm, mv, bz, aX, mw, mx, my, mz, mA, mB, mC, gn, az, gp, gq int32
	var mD, mE, ac, mF, mG, gr, mH, gs, mI, mJ, z, gt, gu, mK, mL, aY int32
	var aZ, gv, gw, c5, gx, gy, bA, bX, aA, bY, a0, gz, gA, mM, bB, gB int32
	var gC, bZ, c6, c7, b0, a1, mN, mO, gD, gE, mP, mQ, mR, mS, mT, mU int32
	var a2, gF, mV, mW, mX, b1, r, aB, mY, mZ, m0, c8, m1, gG, m2, gH int32
	var m3, m4, n, gI, gJ, m5, m6, gK, gL, b2, gM, gN, m7, gO, a3, c9 int32
	var gP, gQ, m8, m9, O, bC, bD, na, nb, gR, b3, nc, da, gS, db, gT int32
	var dc, gU, dd, nd, gV, gW, gX, ne, nf, ng, de, gY, gZ, a4, g0, g1 int32
	var nh, ni, nj, nk, g2, g3, g4, df, g5, dg, nl, nm, aC, b4, nn, no int32
	var aD, aE, dh, np, nq, di, g6, g7, dj, g8, g9, dk, ha, nr, dl, ns int32
	var bE, hb, hc, nt, nu, nv, hd, P, nw, nx, b5, dm, he, hf, hg, hh int32
	var hi, bF, a5, hj, a6, hk, hl, hm, hn, ho, dn, ny, hp, hq, hr, hs int32
	var ht, nz, hu, hv, Q, b6, nA, nB, ad, hw, nC, hx, nD, hy, nE, nF int32
	var A, hz, hA, hB, aF, do, nG, nH, aG, hC, hD, hE, b7, nI, aH, nJ int32
	var b8, b9, hF, nK, nL, ca, dp, hG, nM, hH, nN, hI, nO, nP, j, hJ int32
	var nQ, nR, ae, nS, hK, nT, hL, nU, nV, a7, hM, hN, nW, nX, a8, hO int32
	var hP, hQ, hR, hS, hT, nY, aI, hU, nZ, n0, dq, hV, hW, hX, hY, hZ int32
	var n1, dr, h0, h1, n2, n3, cb, cc, h2, h3, h4, h5, ds, h6, bG, h7 int32
	var n4, af, h8, h9, ia, ib, ic, id, ie, ig, cd, ih, n5, ii, n6, ij int32
	var n7, n8, B, ik, dt, il, du, n9, oa, dv, im, in, io, ip, iq, ir int32
	var ce, cf, cg, ch, dw, dx, dy, dz, dA, dB, dC, dD, is, it, iu, iv int32
	var dE, dF, dG, iw, ix, dH, aJ, iy, iz, iA, iB, ob, dI, oc, bH, iC int32
	var iD, od, oe, of, iE, a9, og, oh, ba, iF, iG, iH, iI, iJ, oi, ci int32
	var iK, iL, dJ, dK, bb, cj, ck, cl, dL, s, k, t, u, v, C, aK int32
	var D, cm, iM, iN, iO, cn, iP, iQ, iR, co, iS, iT, iU, cp, iV, iW int32
	var iX, cq, iY, iZ, i0, cr, i1, i2, i3, i4, i5, i6, dM, i7, i8, i9 int32
	var ja, jb, cs, jc, jd, je, dN, dO, dP, bc, E, jf, jg, jh, ji, jj int32
	var oj, ok, ol, om, on, dQ, jk, jl, jm, oo, dR, op, ct, oq, jn, or int32
	var jo, os, ot, ou, jp, ov, ow, ox, oy, aL, jq, jr, oz, js, oA, jt int32
	var ju, jv, cu, bd, be, bf, bg, jw, cv, jx, jy, jz, jA, jB, jC, oB int32
	var oC, cw, jD, jE, jF, jG, oD, jH, oE, jI, oF, F, G, H, I, J int32
	var cx, jJ, jK, jL, cy, jM, jN, jO, cz, jP, jQ, jR, cA, jS, jT, jU int32
	var cB, jV, jW, cC, jX, jY, jZ, cD, j0, j1, j2, bh, bi, bj, aM, oG int32
	var j3, oH, oI, oJ, j4, oK, oL, oM, oN, w, j5, j6, j7, j8, j9, oO int32
	var oP, oQ, oR, oS, dS, ka, kb, oT, dT, kc, cE, kd, ke, kf, kg, kh int32
	var ki, kj, kk, kl, km, kn, ko, kp, kq, kr, cF, ks, kt, ku, kv, kw int32
	var kx, ky, kz, kA, kB, kC, kD, kE, oU, oV, kF, oW, oX, oY, oZ, bk int32
	var kG, kH, kI, kJ, aN, aO, aP, aQ, aR, kK, kL, kM, aS, dU, kN, kO int32
	var kP, kQ, kR, dV, ag, ah, ai, aj, ak, al, am, cG, kS, kT, cH, kU int32
	var kV, cI, kW, kX, cJ, kY, kZ, cK, k0, k1, cL, k2, k3, cM, k4, k5 int32
	var k6, bl, R, S, T, U, V, W, k7, k8, k9, la, lb, lc, ld, le int32
	var lf, lg, lh, li int32
	d = 0
	lj = m.G0
	b = lj - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	dW = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < dW {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = dW + 1
bQ:
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dX
	dY = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[65])))
	cN = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[66])))
	ll = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	bm = m.Env.X_PyDict_GetItem_KnownHash(m, lk, cN, ll)
	a = m.M
	if bm == dX {
		goto bR
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dZ {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dZ + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bm
	an = bm
bT:
	lp = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[67])))
	lq = *(*int32)(unsafe.Add(a, uint32(an)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(lq)+72))
	if d4 == 0 {
		goto bU
	}
	lr = m.T0[d4].(func(*base.Module, int32, int32) int32)(m, an, d3)
	a = m.M
	x = lr
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	d5 = 1634
	if x != 0 {
		goto bW
	}
	kN = 0
	kO = d5
bX:
	kP = 0
	kQ = kN
	kR = kO
bY:
	dV = 0
	ag = l1
	ah = kP
	ai = kQ
	aj = kR
	ak = dV
	al = dV
	am = dV
b:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cG == 0 {
		goto j
	}
	kS = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < kS {
		goto j
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = kT
	if kT != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
j:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cH == 0 {
		goto k
	}
	kU = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < kU {
		goto k
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = kV
	if kV != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
k:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cI == 0 {
		goto l
	}
	kW = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < kW {
		goto l
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = kX
	if kX != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
l:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cJ == 0 {
		goto m
	}
	kY = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < kY {
		goto m
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = kZ
	if kZ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
m:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cK == 0 {
		goto n
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < k0 {
		goto n
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = k1
	if k1 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
n:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cL == 0 {
		goto o
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < k2 {
		goto o
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = k3
	if k3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
o:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cM == 0 {
		goto p
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < k4 {
		goto p
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = k5
	if k5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
p:
	k6 = m.G1
	Fn5700(m, k6+83425, aj, k6+3818)
	a = m.M
	bl = 0
	R = ag
	S = ah
	T = ai
	U = ak
	V = al
	W = am
f:
	if U == 0 {
		goto q
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < k7 {
		goto q
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = k8
	if k8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
q:
	if V == 0 {
		goto r
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < k9 {
		goto r
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = la
	if la != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
r:
	if W == 0 {
		goto s
	}
	lb = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < lb {
		goto s
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = lc
	if lc != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
s:
	if S == 0 {
		goto t
	}
	ld = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ld {
		goto t
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = le
	if le != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
t:
	if T == 0 {
		goto u
	}
	lf = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < lf {
		goto u
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = lg
	if lg != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
u:
	if R == 0 {
		goto v
	}
	lh = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < lh {
		goto v
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = li
	if li != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
v:
	m.G0 = b + 96
	return bl
bR:
	d0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d0 == 0 {
		goto au
	}
	lm = m.G22
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	lo = m.Env.PyErr_GivenExceptionMatches(m, d0, ln)
	a = m.M
	if lo != 0 {
		goto bZ
	}
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d1
	d2 = d1
b0:
	kN = d2
	kO = 1634
	goto bX
au:
	cO = Fn5703(m, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cO
	if cO != 0 {
		an = cO
		goto bT
	}
	d2 = 0
	goto b0
bZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto au
bU:
	ls = m.Env.PyObject_GetAttr(m, an, d3)
	a = m.M
	x = ls
	goto bV
bW:
	d6 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < d6 {
		goto av
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = d7
	if d7 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
av:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d8
	lt = *(*int32)(unsafe.Add(a, uint32(x)+4))
	lu = m.G12
	if lt == lu {
		goto b1
	}
	aT = d8
	ed = x
	ee = b + 4
	ef = -2147483646
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	e = Fn5687(m, ed, ee, ef)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	if aT == 0 {
		goto w
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eg {
		goto w
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eh
	if eh != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
w:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ei
	cP = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ej = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < ej {
		goto aw
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = ek
	if ek != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	if e != 0 {
		goto b3
	}
	kP = ei
	kQ = 0
	kR = d5
	goto bY
b1:
	bI = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < d9 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = d9 + 1
b4:
	ea = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ea {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ea + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bJ
	eb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eb {
		goto ax
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ec
	if ec != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ax:
	aT = bI
	ed = bJ
	ee = b
	ef = 3
	goto b2
b3:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = el
	lv = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[68])))
	lw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	en = *(*int32)(unsafe.Add(a, uint32(lw)+72))
	if en == el {
		goto b6
	}
	lx = m.T0[en].(func(*base.Module, int32, int32) int32)(m, l0, em)
	a = m.M
	l = lx
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	ao = 1636
	if l != 0 {
		goto b8
	}
	aS = 0
d:
	dU = 0
	ag = l1
	ah = dU
	ai = aS
	aj = ao
	ak = e
	al = dU
	am = dU
	goto b
b6:
	ly = m.Env.PyObject_GetAttr(m, l0, em)
	a = m.M
	l = ly
	goto b7
b8:
	eo = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eo {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = eo + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	K = m.Env.PyObject_VectorcallMethod(m, lA, b, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = K
	ep = *(*int32)(unsafe.Add(a, uint32(l)))
	if ep < 1073741824 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
x:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bn
	if K == bn {
		aS = bn
		goto d
	}
	lB = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(K)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[70])))
	ap = m.Env.X_PyType_Lookup(m, et, eu)
	a = m.M
	if ap == 0 {
		goto cb
	}
	lC = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(lC)+136))
	if ev != 0 {
		goto cc
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ew {
		c = ap
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = ew + 1
	c = ap
ay:
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ey
	lF = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(K)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[71])))
	aq = m.Env.X_PyType_Lookup(m, ez, eA)
	a = m.M
	if aq == ey {
		goto cd
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+136))
	if eC != 0 {
		goto ce
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eD {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = eD + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	ar = aq
	eE = eB
cg:
	lH = m.G12
	if eE == lH {
		goto ch
	}
	bo = ar
	eJ = b + 4
	aU = 0
	eK = -2147483648
ci:
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eL
	*(*int32)(unsafe.Add(a, uint32(b))) = aU
	bp = Fn5687(m, bo, eJ, eK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bp
	if aU == eL {
		goto y
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eM {
		goto y
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eN
	if eN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	eO = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < eO {
		goto az
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = eP
	if eP != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
az:
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eQ
	if bp == eQ {
		goto z
	}
	eR = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < eR {
		goto aA
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = eS
	if eS != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	eT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eT {
		goto aB
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eU
	if eU != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aB:
	eV = 4
	bq = b + eV
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	br = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lI = *(*int32)(unsafe.Add(a, uint32(br)+92))
	cR = lI
cj:
	as = *(*int32)(unsafe.Add(a, uint32(cR)))
	if as == 0 {
		goto ck
	}
	lJ = m.G5
	if as != lJ {
		goto cl
	}
ck:
	eW = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	if eW != 0 {
		cR = eW
		goto cj
	}
	cS = 0
	bs = cS
	o = cS
	p = cS
cm:
	lL = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[72])))
	lM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(lM)+72))
	if e0 == 0 {
		goto cn
	}
	lN = m.T0[e0].(func(*base.Module, int32, int32) int32)(m, l0, eZ)
	a = m.M
	h = lN
co:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	bN = 0
	if h == bN {
		Y = bN
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	e1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < e1 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = e1 + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	lP = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	if X == 0 {
		Y = bN
		goto a
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e2 {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = e2 + 1
cq:
	lQ = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[74])))
	L = m.Env.PyObject_VectorcallMethod(m, lR, b, int32(-2147483647), X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	e3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < e3 {
		goto aC
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = e4
	if e4 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	e5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e5 {
		goto aD
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = e6
	if e6 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	e7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < e7 {
		goto aE
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = e8
	if e8 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aE:
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e9
	if L == e9 {
		Y = bN
		goto a
	}
	lS = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(L)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[70])))
	at = m.Env.X_PyType_Lookup(m, fa, fb)
	a = m.M
	if at == 0 {
		goto cr
	}
	lT = *(*int32)(unsafe.Add(a, uint32(at)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(lT)+136))
	if fc != 0 {
		goto cs
	}
	fd = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fd {
		i = at
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = fd + 1
	i = at
aF:
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fh
	lY = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(L)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[71])))
	au = m.Env.X_PyType_Lookup(m, fi, fj)
	a = m.M
	if au == fh {
		goto ct
	}
	fk = *(*int32)(unsafe.Add(a, uint32(au)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+136))
	if fl != 0 {
		goto cu
	}
	fm = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fm {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = fm + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = au
	av = au
	fn = fk
cw:
	l3 = m.G12
	if fn == l3 {
		goto cx
	}
	bt = av
	aV = 0
	fs = bq
	ft = -2147483648
cy:
	fu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fu
	*(*int32)(unsafe.Add(a, uint32(b))) = aV
	q = Fn5687(m, bt, fs, ft)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	if aV == fu {
		goto A
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fv {
		goto A
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fw
	if fw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	fx = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fx {
		goto aG
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = fy
	if fy != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aG:
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fz
	if q == fz {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	fA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fA {
		goto aH
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fB
	if fB != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bu = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	l4 = *(*int32)(unsafe.Add(a, uint32(bu)+92))
	cV = l4
cz:
	aw = *(*int32)(unsafe.Add(a, uint32(cV)))
	if aw == 0 {
		goto cA
	}
	l5 = m.G5
	if aw != l5 {
		goto cB
	}
cA:
	fC = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	if fC != 0 {
		cV = fC
		goto cz
	}
	cW = 0
	bR = cW
	ax = cW
	ay = cW
cC:
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fF
	l7 = m.G5
	if q == l7 {
		goto cD
	}
	fG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fG {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = fG + 1
cE:
	jv = 0
	cu = q
	bd = l1
	be = jv
	bf = fF
	bg = jv
cF:
	jw = *(*int32)(unsafe.Add(a, uint32(bu)+92))
	cv = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = bR
	if cv == 0 {
		goto C
	}
	jx = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < jx {
		goto C
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = jy
	if jy != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
C:
	if ax == 0 {
		goto D
	}
	jz = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < jz {
		goto D
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = jA
	if jA != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
D:
	if ay == 0 {
		goto E
	}
	jB = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < jB {
		goto E
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = jC
	if jC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
E:
	oB = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[75])))
	cw = Fn5736(m, i, oC)
	a = m.M
	jD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jD {
		goto aI
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = jE
	if jE != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aI:
	if cw == 0 {
		F = bd
		G = be
		H = bf
		I = q
		J = bg
		goto F
	}
	jF = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < jF {
		goto aJ
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = jG
	if jG != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
aJ:
	Fn6015(m, br, p, bs, o)
	a = m.M
	oD = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[75])))
	oE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jI = *(*int32)(unsafe.Add(a, uint32(oE)+64))
	if jI != 0 {
		goto cG
	}
	oF = m.Env.PyObject_Call(m, c, jH, int32(0))
	a = m.M
	bk = oF
aK:
	kG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kG {
		goto aL
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = kH
	if kH != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aL:
	if bk == 0 {
		ag = bd
		ah = be
		ai = bf
		aj = ao
		ak = e
		al = q
		am = bg
		goto b
	}
	kI = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < kI {
		bl = cu
		R = bd
		S = be
		T = bf
		U = e
		V = q
		W = bg
		goto f
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = kJ
	if kJ != 0 {
		bl = cu
		R = bd
		S = be
		T = bf
		U = e
		V = q
		W = bg
		goto f
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	bl = cu
	R = bd
	S = be
	T = bf
	U = e
	V = q
	W = bg
	goto f
ca:
	cQ = ep + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cQ
	if cQ == 0 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	er = cQ
cI:
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = es
	if es != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto x
cH:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	eq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eq {
		goto x
	}
	er = eq
	goto cI
cc:
	ex = m.T0[ev].(func(*base.Module, int32, int32, int32) int32)(m, ap, K, et)
	a = m.M
	if ex == 0 {
		aS = bn
		goto d
	}
	c = ex
	goto ay
cb:
	lD = m.G4
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	m.Env.PyErr_SetObject(m, lE, eu)
	a = m.M
	aS = bn
	goto d
e:
	kK = m.G5
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	if 1073741823 < kL {
		bl = kK
		R = aN
		S = aO
		T = aP
		U = e
		V = aQ
		W = aR
		goto f
	}
	kM = m.G5
	*(*int32)(unsafe.Add(a, uint32(kM))) = kL + 1
	bl = kM
	R = aN
	S = aO
	T = aP
	U = e
	V = aQ
	W = aR
	goto f
cG:
	oU = m.G1
	oV = m.Env.Py_EnterRecursiveCall(m, oU+12782)
	a = m.M
	if oV != 0 {
		goto aM
	}
	kF = m.T0[jI].(func(*base.Module, int32, int32, int32) int32)(m, c, jH, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if kF != 0 {
		bk = kF
		goto aK
	}
	oW = m.Env.PyErr_Occurred(m)
	a = m.M
	if oW != 0 {
		goto aM
	}
	oX = m.G1
	oY = m.G20
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	m.Env.PyErr_SetString(m, oZ, oX+51519)
	a = m.M
aM:
	bk = 0
	goto aK
aN:
	m.Env.X_Py_Dealloc(m, kE)
	a = m.M
	aN = kz
	aO = kA
	aP = kB
	aQ = kC
	aR = kD
	goto e
F:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cx == 0 {
		goto G
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < jJ {
		goto G
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = jK
	if jK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
G:
	jL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = jL
	cy = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cy == jL {
		goto H
	}
	jM = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < jM {
		goto H
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = jN
	if jN != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
H:
	jO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jO
	cz = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cz == jO {
		goto I
	}
	jP = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < jP {
		goto I
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = jQ
	if jQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
I:
	jR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = jR
	cA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cA == jR {
		goto J
	}
	jS = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < jS {
		goto J
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = jT
	if jT != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
J:
	jU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jU
	cB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cB == jU {
		goto K
	}
	jV = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < jV {
		goto K
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = jW
	if jW != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
K:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cC == 0 {
		goto L
	}
	jX = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < jX {
		goto L
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = jY
	if jY != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
L:
	jZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jZ
	cD = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cD == jZ {
		goto M
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < j0 {
		goto M
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = j1
	if j1 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
M:
	j2 = m.G1
	Fn5700(m, j2+83425, 1637, j2+3818)
	a = m.M
	Fn6011(m, br, b+92, b+80, b+64)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b))) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bj
	aM = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aM
	if aM == 0 {
		goto N
	}
	oG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j3 = *(*int32)(unsafe.Add(a, uint32(oG)+64))
	if j3 != 0 {
		goto cJ
	}
	oH = m.Env.PyObject_Call(m, c, aM, int32(0))
	a = m.M
	w = oH
aO:
	j5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j5 {
		goto aP
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j6
	if j6 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aP:
	j7 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < j7 {
		goto aQ
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = j8
	if j8 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aQ:
	j9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j9
	if w == j9 {
		goto N
	}
	oO = m.G18
	if w == oO {
		goto aR
	}
	oP = m.G17
	if w == oP {
		goto aR
	}
	oQ = m.G5
	if w != oQ {
		goto cK
	}
aR:
	oR = m.G18
	dS = base.B2i32(w == oR)
cL:
	ka = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ka {
		goto aS
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = kb
	if kb != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aS:
	if dS < 0 {
		goto N
	}
	if dS != 0 {
		goto cM
	}
	oT = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn5725(m, oT, bh, bi, bj)
	a = m.M
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dT
N:
	kc = *(*int32)(unsafe.Add(a, uint32(br)+92))
	cE = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = bs
	if cE == 0 {
		goto O
	}
	kd = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < kd {
		goto O
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = ke
	if ke != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
O:
	if p == 0 {
		goto P
	}
	kf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < kf {
		goto P
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = kg
	if kg != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
P:
	if o == 0 {
		ag = F
		ah = G
		ai = H
		aj = ao
		ak = e
		al = I
		am = J
		goto b
	}
	kh = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < kh {
		ag = F
		ah = G
		ai = H
		aj = ao
		ak = e
		al = I
		am = J
		goto b
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ki
	if ki != 0 {
		ag = F
		ah = G
		ai = H
		aj = ao
		ak = e
		al = I
		am = J
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	ag = F
	ah = G
	ai = H
	aj = ao
	ak = e
	al = I
	am = J
	goto b
c:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cm == 0 {
		goto Q
	}
	iM = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < iM {
		goto Q
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = iN
	if iN != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
Q:
	iO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = iO
	cn = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cn == iO {
		goto R
	}
	iP = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < iP {
		goto R
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = iQ
	if iQ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
R:
	iR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = iR
	co = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if co == iR {
		goto S
	}
	iS = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < iS {
		goto S
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = iT
	if iT != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
S:
	iU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = iU
	cp = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cp == iU {
		goto T
	}
	iV = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < iV {
		goto T
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = iW
	if iW != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
T:
	iX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iX
	cq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cq == iX {
		goto U
	}
	iY = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < iY {
		goto U
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = iZ
	if iZ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
U:
	i0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i0
	cr = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cr == i0 {
		goto V
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < i1 {
		goto V
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = i2
	if i2 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
V:
	i3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i3
	if C == i3 {
		goto W
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < i4 {
		goto W
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = i5
	if i5 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
W:
	if k == 0 {
		goto h
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < i6 {
		goto h
	}
	dM = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dM
	if dM != 0 {
		i8 = dM
		goto cN
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	i7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < i7 {
		goto h
	}
	i8 = i7
cN:
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = i9
	if i9 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	if D == 0 {
		goto X
	}
	ja = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ja {
		goto X
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = jb
	if jb != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
X:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cs == 0 {
		goto Y
	}
	jc = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < jc {
		goto Y
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = jd
	if jd != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
Y:
	je = m.G1
	Fn5700(m, je+83425, aK, je+3818)
	a = m.M
	Fn6011(m, bu, b+64, b+80, b+92)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b))) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dP
	bc = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bc
	if bc == 0 {
		goto Z
	}
	E = Fn5736(m, i, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	jf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jf {
		goto aT
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = jg
	if jg != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aT:
	jh = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < jh {
		goto aU
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ji
	if ji != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aU:
	jj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jj
	if E == jj {
		goto Z
	}
	oj = m.G18
	if E == oj {
		goto aV
	}
	ok = m.G17
	if E == ok {
		goto aV
	}
	ol = m.G5
	if E != ol {
		goto cO
	}
aV:
	om = m.G18
	dQ = base.B2i32(E == om)
cP:
	jk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < jk {
		goto aW
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = jl
	if jl != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aW:
	jm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jm
	if dQ < jm {
		goto Z
	}
	if dQ != 0 {
		goto cQ
	}
	oo = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn5725(m, oo, dN, dO, dP)
	a = m.M
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dR
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dR
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dR
Z:
	Fn6015(m, bu, ax, bR, ay)
	a = m.M
	op = m.G5
	F = s
	G = t
	H = u
	I = op
	J = v
	goto F
cR:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c3
	mh = m.G5
	if l2 == mh {
		f = l1
		goto cS
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < fZ {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = fZ + 1
cT:
	f0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < f0 {
		goto aX
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = f1
	if f1 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
aX:
	f = l2
cS:
	bU = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn6012(m, bU, b+76, b+72, b+68)
	a = m.M
	f2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f2
	mi = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[76])))
	N = Fn5681(m, mj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N
	if N == f2 {
		bz = c3
		goto i
	}
	mk = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[77])))
	ml = *(*int32)(unsafe.Add(a, uint32(N)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(ml)+72))
	if f4 == 0 {
		goto cU
	}
	mm = m.T0[f4].(func(*base.Module, int32, int32) int32)(m, N, f3)
	a = m.M
	y = mm
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	if y != 0 {
		goto cW
	}
	bz = N
i:
	Fn5650(m, bz)
	a = m.M
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aX
	mw = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn5650(m, mw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aX
	mx = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn5650(m, mx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aX
	my = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn5650(m, my)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aX
	mz = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn5650(m, mz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aX
	mA = m.G11
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	mC = Fn6013(m, bU, mB)
	a = m.M
	if mC != 0 {
		goto cX
	}
	gF = 1646
cY:
	mV = *(*int32)(unsafe.Add(a, uint32(b)+76))
	mW = *(*int32)(unsafe.Add(a, uint32(b)+72))
	mX = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn6015(m, bU, mV, mW, mX)
	a = m.M
	b1 = 0
	s = f
	k = b1
	t = b1
	u = b1
	v = g
	C = b1
	aK = gF
	D = aX
	goto c
aa:
	bx = 0
	s = l1
	k = bx
	t = bx
	u = bx
	v = bx
	C = bx
	aK = 1641
	D = c2
	goto c
aY:
	mf = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	mg = m.G12
	if mf == mg {
		goto cZ
	}
	bw = Z
	aW = 0
	fS = -2147483647
	fT = bq
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	g = Fn5687(m, bw, fT, fS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	if aW == 0 {
		goto ab
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fU {
		goto ab
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fV
	if fV != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ab:
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fX {
		goto aZ
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fY
	if fY != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if g != 0 {
		goto cR
	}
	c2 = fW
	goto aa
a:
	c1 = 0
	F = l1
	G = c1
	H = Y
	I = c1
	J = c1
	goto F
z:
	cU = 0
	ff = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ff {
		aS = cU
		goto d
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fg
	if fg != 0 {
		aS = cU
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aS = cU
	goto d
cd:
	lW = m.G4
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	m.Env.PyErr_SetObject(m, lX, eA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto z
ce:
	bK = m.T0[eC].(func(*base.Module, int32, int32, int32) int32)(m, aq, K, ez)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bK
	if bK == 0 {
		goto z
	}
	lG = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	ar = bK
	eE = lG
	goto cg
ch:
	bL = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < eF {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = eF + 1
c1:
	eG = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < eG {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = eG + 1
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bM
	eH = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eH {
		goto a0
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eI
	if eI != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
a0:
	bo = bM
	eJ = b
	aU = bL
	eK = 1
	goto ci
cl:
	eX = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eX {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = eX + 1
c3:
	cT = *(*int32)(unsafe.Add(a, uint32(as)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < eY {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = eY + 1
c4:
	lK = m.Env.PyException_GetTraceback(m, as)
	a = m.M
	bs = as
	o = lK
	p = cT
	goto cm
cn:
	lO = m.Env.PyObject_GetAttr(m, l0, eZ)
	a = m.M
	h = lO
	goto co
cs:
	fe = m.T0[fc].(func(*base.Module, int32, int32, int32) int32)(m, at, L, fa)
	a = m.M
	if fe != 0 {
		i = fe
		goto aF
	}
	Y = 0
	goto a
cr:
	lU = m.G4
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	m.Env.PyErr_SetObject(m, lV, fb)
	a = m.M
	Y = 0
	goto a
B:
	c0 = 0
	fM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fM {
		Y = c0
		goto a
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fN
	if fN != 0 {
		Y = c0
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	Y = c0
	goto a
ct:
	md = m.G4
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	m.Env.PyErr_SetObject(m, me, fj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	goto B
cu:
	bO = m.T0[fl].(func(*base.Module, int32, int32, int32) int32)(m, au, L, fi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bO
	if bO == 0 {
		goto B
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	av = bO
	fn = lZ
	goto cw
cx:
	bP = *(*int32)(unsafe.Add(a, uint32(av)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(av)+8))
	fo = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < fo {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = fo + 1
c5:
	fp = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < fp {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = fp + 1
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bQ
	fq = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fq {
		goto a1
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fr
	if fr != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
a1:
	bt = bQ
	aV = bP
	fs = b
	ft = 1
	goto cy
cB:
	fD = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fD {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = fD + 1
c7:
	cX = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < fE {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = fE + 1
c8:
	l6 = m.Env.PyException_GetTraceback(m, aw)
	a = m.M
	bR = aw
	ax = cX
	ay = l6
	goto cC
cD:
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fH
	fI = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[65])))
	cY = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[78])))
	l9 = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	bv = m.Env.X_PyDict_GetItem_KnownHash(m, l8, cY, l9)
	a = m.M
	if bv == fH {
		goto c9
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fJ {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = fJ + 1
da:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bv
	Z = bv
	goto aY
c9:
	fK = m.Env.PyErr_Occurred(m)
	a = m.M
	if fK == 0 {
		goto a2
	}
	ma = m.G22
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	mc = m.Env.PyErr_GivenExceptionMatches(m, fK, mb)
	a = m.M
	if mc != 0 {
		goto db
	}
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fL
	c2 = fL
	goto aa
a2:
	cZ = Fn5703(m, cY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cZ
	if cZ != 0 {
		Z = cZ
		goto aY
	}
	c2 = 0
	goto aa
db:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a2
cZ:
	bS = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	fO = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < fO {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = fO + 1
dc:
	fP = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < fP {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = fP + 1
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bT
	fQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fQ {
		goto a3
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fR
	if fR != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
a3:
	bw = bT
	aW = bS
	fS = 2
	fT = b
	goto c0
de:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aB
	mY = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn5650(m, mY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aB
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn5650(m, mZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn5650(m, m0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	c8 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c8
	if c8 == aB {
		bb = aB
		goto g
	}
	m1 = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[79])))
	m2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(m2)+72))
	if gH == 0 {
		goto df
	}
	m3 = m.T0[gH].(func(*base.Module, int32, int32) int32)(m, f, gG)
	a = m.M
	n = m3
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	gI = 0
	if n == gI {
		bb = gI
		goto g
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	m5 = m.G14
	if gJ == m5 {
		goto dh
	}
	m6 = m.G13
	if gJ != m6 {
		goto di
	}
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	gK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gK {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = gK + 1
dj:
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gL
	a3 = n
	c9 = gL
dk:
	gP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gP {
		goto a4
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gQ
	if gQ != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
a4:
	m8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	m9 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	O = 0
	bC = m9
	bD = m8
ac:
	if c9 != 0 {
		goto dl
	}
	na = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	nb = m.G14
	gR = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if na != nb {
		goto dm
	}
	if gR <= b3 {
		goto a5
	}
	nc = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	da = *(*int32)(unsafe.Add(a, uint32(nc+b3<<2)))
	gS = *(*int32)(unsafe.Add(a, uint32(da)))
	if gS < 1073741824 {
		dc = da
		gU = gS
		goto a6
	}
	dd = da
a7:
	nd = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = nd + 1
	aJ = dd
dn:
	if O == 0 {
		goto ad
	}
	iy = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < iy {
		goto ad
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = iz
	if iz != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ad:
	iA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iA {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = iA + 1
do:
	iB = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[65])))
	dI = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[80])))
	oc = *(*int32)(unsafe.Add(a, uint32(dI)+12))
	bH = m.Env.X_PyDict_GetItem_KnownHash(m, ob, dI, oc)
	a = m.M
	if bH == 0 {
		goto dp
	}
	iC = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < iC {
		a9 = bH
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = iC + 1
	a9 = bH
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	og = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	ba = m.Env.PyObject_VectorcallMethod(m, oh, b, int32(-2147483645), int32(0))
	a = m.M
	iF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iF {
		goto a9
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = iG
	if iG != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
a9:
	iH = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < iH {
		goto ba
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = iI
	if iI != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
ba:
	iJ = 0
	if ba != 0 {
		goto dq
	}
	dJ = iJ
	dK = 0
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dK
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	bb = aJ
g:
	Fn5650(m, bb)
	a = m.M
	cj = r
	ck = 1653
	cl = aB
ae:
	dL = 0
	s = f
	k = dL
	t = cj
	u = dL
	v = g
	C = dL
	aK = ck
	D = cl
	goto c
cU:
	mn = m.Env.PyObject_GetAttr(m, N, f3)
	a = m.M
	y = mn
	goto cV
cW:
	f5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < f5 {
		goto bc
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = f6
	if f6 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bc:
	mo = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[82])))
	mp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(mp)+72))
	if f8 == 0 {
		goto dr
	}
	mq = m.T0[f8].(func(*base.Module, int32, int32) int32)(m, l0, f7)
	a = m.M
	aa = mq
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aa
	if aa == 0 {
		bz = c3
		goto i
	}
	ms = *(*int32)(unsafe.Add(a, uint32(y)+4))
	mt = m.G12
	if ms == mt {
		goto dt
	}
	by = y
	c4 = 0
	gd = bq
	ge = -2147483647
du:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = c4
	mu = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	if ab != 0 {
		goto dv
	}
	bz = aa
	goto i
dr:
	mr = m.Env.PyObject_GetAttr(m, l0, f7)
	a = m.M
	aa = mr
	goto ds
dt:
	bV = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(y)+8))
	f9 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < f9 {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = f9 + 1
dw:
	ga = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < ga {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = ga + 1
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bW
	gb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gb {
		goto bd
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gc
	if gc != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bd:
	by = bW
	c4 = bV
	gd = b
	ge = 2
	goto du
dv:
	gf = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gf {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = gf + 1
dy:
	gg = m.Env.PyObject_Vectorcall(m, by, gd, ge, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gg
	Fn5650(m, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	gh = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gh {
		goto be
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gi
	if gi != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	gj = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gj {
		goto bf
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gk
	if gk != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	gl = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gl {
		goto bg
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gm
	if gm != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	if gg != 0 {
		goto de
	}
	mv = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bz = mv
	goto i
cX:
	gn = m.G1
	Fn5700(m, gn+83425, 1646, gn+3818)
	a = m.M
	Fn6011(m, bU, b+88, b+80, b+64)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(b)+80))
	gp = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gp {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = gp + 1
dz:
	gq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gq
	mD = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[84])))
	ac = Fn5681(m, mE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	if ac != 0 {
		goto dA
	}
	mF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	c6 = mF
	c7 = gq
bh:
	b0 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a1
	Fn5650(m, c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a1
	mN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn5650(m, mN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a1
	Fn5650(m, c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a1
	mO = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn5650(m, mO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a1
	Fn6014(m, b0, b+36, b+32, b+28)
	a = m.M
	Fn6011(m, b0, b+48, b+44, b+40)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a1
	gD = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gD {
		goto bi
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gE
	if gE != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bi:
	mP = *(*int32)(unsafe.Add(a, uint32(b)+36))
	mQ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	mR = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn6015(m, b0, mP, mQ, mR)
	a = m.M
	mS = *(*int32)(unsafe.Add(a, uint32(b)+48))
	mT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	mU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn5725(m, b0, mS, mT, mU)
	a = m.M
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a2
	gF = 1648
	goto cY
dA:
	mG = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[85])))
	mH = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(mH)+72))
	if gs == 0 {
		goto dB
	}
	mI = m.T0[gs].(func(*base.Module, int32, int32) int32)(m, ac, gr)
	a = m.M
	z = mI
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	if z != 0 {
		goto dD
	}
	bZ = 0
af:
	c6 = bZ
	c7 = 0
	goto bh
dB:
	mJ = m.Env.PyObject_GetAttr(m, ac, gr)
	a = m.M
	z = mJ
	goto dC
dD:
	gt = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gt {
		goto bj
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gu
	if gu != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	mK = *(*int32)(unsafe.Add(a, uint32(z)+4))
	mL = m.G12
	if mK == mL {
		goto dE
	}
	bA = 0
	bX = -2147483647
	aA = z
	bY = bq
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(b))) = bA
	a0 = Fn5687(m, aA, bY, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a0
	Fn5650(m, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	gz = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gz {
		goto bk
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gA
	if gA != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bk:
	if a0 != 0 {
		goto dF
	}
	mM = *(*int32)(unsafe.Add(a, uint32(b)+92))
	c6 = 0
	c7 = mM
	goto bh
dE:
	aY = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	gv = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gv {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = gv + 1
dG:
	gw = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gw {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gw + 1
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aZ
	c5 = 2
	gx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gx {
		bA = aY
		bX = c5
		aA = aZ
		bY = b
		goto ag
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gy
	if gy != 0 {
		bA = aY
		bX = c5
		aA = aZ
		bY = b
		goto ag
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	bA = aY
	bX = c5
	aA = aZ
	bY = b
	goto ag
dF:
	bB = 0
	Fn5735(m, a0, bB, bB, az)
	a = m.M
	gB = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gB {
		bZ = bB
		goto af
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gC
	if gC != 0 {
		bZ = bB
		goto af
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	bZ = bB
	goto af
df:
	m4 = m.Env.PyObject_GetAttr(m, f, gG)
	a = m.M
	n = m4
	goto dg
di:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = -1
	b2 = m.Env.PyObject_GetIter(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b2
	gM = 0
	if b2 == gM {
		bb = gM
		goto g
	}
	gN = 0
	m7 = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(m7)+112))
	if gO == gN {
		bb = gN
		goto g
	}
	a3 = b2
	c9 = gO
	goto dk
dI:
	dJ = r
	dK = 0
	goto bb
ah:
	de = *(*int32)(unsafe.Add(a, uint32(b)+88))
	gY = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < gY {
		goto bl
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = gZ
	if gZ != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	Fn5650(m, O)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	g0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < g0 {
		goto bm
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = g1
	if g1 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	nh = m.G18
	if g == nh {
		goto bn
	}
	ni = m.G17
	if g == ni {
		goto bn
	}
	nj = m.G5
	if g != nj {
		goto dJ
	}
bn:
	nk = m.G18
	g4 = base.B2i32(g == nk)
dK:
	if g4 != 0 {
		goto dL
	}
	Q = a4
dM:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b6
	nA = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[86])))
	ad = Fn5681(m, nB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	hw = 1661
	if ad == b6 {
		cj = Q
		ck = hw
		cl = b6
		goto ae
	}
	nC = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[87])))
	nD = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	hy = *(*int32)(unsafe.Add(a, uint32(nD)+72))
	if hy == 0 {
		goto dN
	}
	nE = m.T0[hy].(func(*base.Module, int32, int32) int32)(m, ad, hx)
	a = m.M
	A = nE
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = A
	if A == 0 {
		cj = Q
		ck = hw
		cl = b6
		goto ae
	}
	hz = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hz {
		goto bo
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hA
	if hA != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bo:
	hB = 0
	aF = m.Env.PyList_New(m, hB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	if aF != 0 {
		goto dP
	}
	hD = 1663
	hE = 0
dQ:
	b7 = 0
	dw = b7
	dx = b7
	dy = b7
	dz = hD
	dA = hE
	dB = b7
bp:
	Fn5650(m, dy)
	a = m.M
	Fn5650(m, dB)
	a = m.M
	s = f
	k = dw
	t = Q
	u = hB
	v = g
	C = dx
	aK = dz
	D = dA
	goto c
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bD
	goto ah
dl:
	gV = m.T0[c9].(func(*base.Module, int32) int32)(m, a3)
	a = m.M
	if gV != 0 {
		aJ = gV
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bC
	gW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gW
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bD
	gX = m.Env.PyErr_Occurred(m)
	a = m.M
	if gX == gW {
		goto ah
	}
	ne = m.G25
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	ng = Fn5724(m, gX, nf)
	a = m.M
	if ng != 0 {
		goto dR
	}
	bb = O
	goto g
a6:
	*(*int32)(unsafe.Add(a, uint32(dc))) = gU + 1
	dd = dc
	goto a7
dm:
	if gR <= b3 {
		goto a5
	}
	db = *(*int32)(unsafe.Add(a, uint32(a3+16+b3<<2)))
	gT = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < gT {
		dd = db
		goto a7
	}
	dc = db
	gU = gT
	goto a6
dR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
bq:
	dH = 0
	s = f
	k = dH
	t = a4
	u = dH
	v = g
	C = dH
	aK = iw
	D = ix
	goto c
dJ:
	g2 = 0
	g3 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if g2 <= g3 {
		g4 = g3
		goto dK
	}
	iw = 1655
	ix = g2
	goto bq
ai:
	Fn5650(m, dF)
	a = m.M
	Fn5650(m, dE)
	a = m.M
	iw = dG
	ix = 0
	goto bq
br:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = iu
	dE = is
	dF = it
	dG = iv
	goto ai
aj:
	is = di
	it = dj
	iu = dC
	iv = dD
	goto br
bs:
	dC = 0
	dD = 1657
	goto aj
dL:
	df = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = df
	if df == 0 {
		g5 = 0
		dE = g5
		dF = g5
		dG = 1656
		goto ai
	}
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dg
	nl = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[88])))
	aC = Fn5917(m, a4, dg, nm, b+20, b+52)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aC
	if aC == 0 {
		dE = 0
		dF = dg
		dG = 1658
		goto ai
	}
	b4 = 0
	Fn5650(m, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aC
	nn = *(*int32)(unsafe.Add(a, uint32(b)+92))
	no = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aD = b4
	aE = b4
	dh = nn
dS:
	np = *(*int32)(unsafe.Add(a, uint32(b)+20))
	nq = Fn5918(m, aC, np, b+24, b+80, b+56, no)
	a = m.M
	switch nq + 1 {
	case 0:
		is = aD
		it = aE
		iu = dh
		iv = 1658
		goto br
	case 1:
		goto dT
	default:
	}
	di = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aD == 0 {
		goto ak
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < g6 {
		goto ak
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = g7
	if g7 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ak:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aE == 0 {
		goto al
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < g8 {
		goto al
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = g9
	if g9 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
al:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dk
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dk
	ha = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[65])))
	dl = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[89])))
	ns = *(*int32)(unsafe.Add(a, uint32(dl)+12))
	bE = m.Env.X_PyDict_GetItem_KnownHash(m, nr, dl, ns)
	a = m.M
	if bE == dk {
		goto dU
	}
	hb = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < hb {
		P = bE
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = hb + 1
	P = bE
bt:
	nw = *(*int32)(unsafe.Add(a, uint32(P)+4))
	nx = m.G12
	if nw == nx {
		goto dV
	}
	hi = -2147483646
	bF = P
	a5 = 0
	hj = bq
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dj
	*(*int32)(unsafe.Add(a, uint32(b))) = a5
	a6 = Fn5687(m, bF, hj, hi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a6
	if a5 == 0 {
		goto am
	}
	hk = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < hk {
		goto am
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = hl
	if hl != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	hm = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < hm {
		goto bu
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = hn
	if hn != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bu:
	ho = 1657
	dn = 0
	if a6 == dn {
		dC = dn
		dD = ho
		goto aj
	}
	ny = m.Env.PyDict_SetItem(m, df, di, a6)
	a = m.M
	if ny != 0 {
		dC = dn
		dD = ho
		goto aj
	}
	hp = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hp {
		goto bv
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = hq
	if hq != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bv:
	hr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hr
	aD = di
	aE = dj
	dh = hr
	goto dS
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dh
	hs = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < hs {
		goto bw
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ht
	if ht != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bw:
	Fn5650(m, aE)
	a = m.M
	Fn5650(m, aD)
	a = m.M
	nz = *(*int32)(unsafe.Add(a, uint32(b)+64))
	hu = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < hu {
		goto bx
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = hv
	if hv != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	Q = nz
	goto dM
dU:
	hc = m.Env.PyErr_Occurred(m)
	a = m.M
	if hc == 0 {
		goto dX
	}
	nt = m.G22
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	nv = m.Env.PyErr_GivenExceptionMatches(m, hc, nu)
	a = m.M
	if nv == 0 {
		goto bs
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dX:
	hd = Fn5703(m, dl)
	a = m.M
	if hd == 0 {
		goto bs
	}
	P = hd
	goto bt
dV:
	b5 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b5
	dm = *(*int32)(unsafe.Add(a, uint32(P)+8))
	he = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < he {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = he + 1
dY:
	hf = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < hf {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = hf + 1
dZ:
	hg = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hg {
		goto by
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hh
	if hh != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
by:
	hi = 3
	bF = dm
	a5 = b5
	hj = b
	goto dW
dN:
	nF = m.Env.PyObject_GetAttr(m, ad, hx)
	a = m.M
	A = nF
	goto dO
d0:
	nI = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn5650(m, nI)
	a = m.M
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aG
	nJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	b8 = aH
	b9 = aH
d1:
	hF = 0
	nK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	nL = Fn5918(m, aG, nK, b+20, b+84, b+60, nJ)
	a = m.M
	switch nL + 1 {
	case 0:
		dw = hF
		dx = aH
		dy = b8
		dz = hC
		dA = hF
		dB = b9
		goto bp
	case 1:
		goto d2
	default:
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn5650(m, b9)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn5650(m, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l0
	hG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hG {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hG + 1
d3:
	nM = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[90])))
	nN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hI = *(*int32)(unsafe.Add(a, uint32(nN)+72))
	if hI == 0 {
		goto d4
	}
	nO = m.T0[hI].(func(*base.Module, int32, int32) int32)(m, f, hH)
	a = m.M
	j = nO
d5:
	if j == 0 {
		goto bz
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hJ {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = hJ + 1
d6:
	nQ = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[91])))
	ae = Fn5681(m, nR)
	a = m.M
	if ae != 0 {
		goto d7
	}
	ce = j
	cf = aH
	cg = 1667
	ch = 0
an:
	dw = ce
	dx = cf
	dy = dp
	dz = cg
	dA = ch
	dB = ca
	goto bp
dP:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = do
	nG = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[88])))
	aG = Fn5917(m, Q, do, nH, b+24, b+52)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aG
	hC = 1669
	if aG != 0 {
		goto d0
	}
	hD = hC
	hE = do
	goto dQ
bA:
	ir = 0
	ce = ir
	cf = ip
	cg = iq
	ch = ir
	goto an
bz:
	ip = aH
	iq = 1667
	goto bA
d2:
	h0 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < h0 {
		goto bB
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = h1
	if h1 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bB:
	Fn5650(m, b8)
	a = m.M
	Fn5650(m, b9)
	a = m.M
	n2 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	n3 = m.G12
	if n2 == n3 {
		goto d8
	}
	ds = 0
	h6 = -2147483646
	bG = A
	h7 = b | eV
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = ds
	n4 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af
	if af == 0 {
		goto ea
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < h8 {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = h8 + 1
eb:
	h9 = m.Env.PyObject_Vectorcall(m, bG, h7, h6, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h9
	Fn5650(m, ds)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ia = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ia {
		goto bC
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ib
	if ib != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ic = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ic {
		goto bD
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = id
	if id != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	ie = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ie {
		goto bE
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = ig
	if ig != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if h9 != 0 {
		goto ec
	}
ea:
	cj = Q
	ck = 1661
	cl = 0
	goto ae
d4:
	nP = m.Env.PyObject_GetAttr(m, f, hH)
	a = m.M
	j = nP
	goto d5
d7:
	nS = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[92])))
	nT = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	hL = *(*int32)(unsafe.Add(a, uint32(nT)+72))
	if hL == 0 {
		goto ed
	}
	nU = m.T0[hL].(func(*base.Module, int32, int32) int32)(m, ae, hK)
	a = m.M
	a7 = nU
ee:
	if a7 != 0 {
		goto ef
	}
	ce = j
	cf = aH
	cg = 1667
	ch = ae
	goto an
ed:
	nV = m.Env.PyObject_GetAttr(m, ae, hK)
	a = m.M
	a7 = nV
	goto ee
ef:
	hM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hM {
		goto bF
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hN
	if hN != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ca
	nW = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	a8 = m.Env.PyObject_VectorcallMethod(m, nX, b, int32(-2147483645), int32(0))
	a = m.M
	hO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hO {
		goto bG
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hP
	if hP != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bG:
	hQ = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < hQ {
		goto bH
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = hR
	if hR != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bH:
	hS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hS {
		goto bI
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hT
	if hT != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bI:
	if a8 == 0 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dp
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ca
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	nY = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[93])))
	if aI != 0 {
		goto eg
	}
	hZ = a8
eh:
	ip = hZ
	iq = 1664
	goto bA
ei:
	n1 = Fn6035(m, aF, dq)
	a = m.M
	if n1 == 0 {
		goto ej
	}
	dr = 0
	ce = dr
	cf = dr
	cg = 1663
	ch = dr
	goto an
eg:
	hU = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hU {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = hU + 1
ek:
	nZ = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[94])))
	dq = m.Env.PyObject_VectorcallMethod(m, n0, b, int32(-2147483645), aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dq
	Fn5650(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	hV = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < hV {
		goto bJ
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = hW
	if hW != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bJ:
	hX = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hX {
		goto bK
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hY
	if hY != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bK:
	if dq != 0 {
		goto ei
	}
	hZ = 0
	goto eh
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	b8 = dp
	b9 = ca
	goto d1
d8:
	cb = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(A)+8))
	h2 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < h2 {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = h2 + 1
el:
	h3 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < h3 {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = h3 + 1
em:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cc
	h4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < h4 {
		goto bL
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = h5
	if h5 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bL:
	ds = cb
	h6 = 3
	bG = cc
	h7 = b
	goto d9
ec:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ih = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ih
	n5 = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[72])))
	n6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ij = *(*int32)(unsafe.Add(a, uint32(n6)+72))
	if ij == ih {
		goto en
	}
	n7 = m.T0[ij].(func(*base.Module, int32, int32) int32)(m, l0, ii)
	a = m.M
	B = n7
eo:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	ik = 1673
	if B != 0 {
		goto ep
	}
	dt = 0
	s = f
	k = dt
	t = Q
	u = cd
	v = g
	C = dt
	aK = ik
	D = dt
	goto c
en:
	n8 = m.Env.PyObject_GetAttr(m, l0, ii)
	a = m.M
	B = n8
	goto eo
ep:
	il = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < il {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = il + 1
eq:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cd
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	du = 0
	n9 = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[95])))
	dv = m.Env.PyObject_VectorcallMethod(m, oa, b, int32(-2147483646), du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dv
	Fn5650(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = du
	im = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < im {
		goto bM
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = in
	if in != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	if dv == 0 {
		io = 0
		s = f
		k = io
		t = Q
		u = cd
		v = g
		C = du
		aK = ik
		D = io
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	cu = dv
	bd = f
	be = Q
	bf = cd
	bg = g
	goto cF
bN:
	goto dI
dp:
	iD = m.Env.PyErr_Occurred(m)
	a = m.M
	if iD == 0 {
		goto er
	}
	od = m.G22
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	of = m.Env.PyErr_GivenExceptionMatches(m, iD, oe)
	a = m.M
	if of == 0 {
		goto bN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
er:
	iE = Fn5703(m, dI)
	a = m.M
	if iE == 0 {
		goto bN
	}
	a9 = iE
	goto a8
dq:
	oi = m.Env.PyDict_SetItem(m, c8, aJ, ba)
	a = m.M
	if oi != 0 {
		dJ = iJ
		dK = ba
		goto bb
	}
	ci = 0
	iK = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < iK {
		O = aJ
		bC = ci
		bD = ci
		goto ac
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = iL
	if iL != 0 {
		O = aJ
		bC = 0
		bD = ci
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	O = aJ
	bC = 0
	bD = ci
	goto ac
cQ:
	Fn5650(m, dN)
	a = m.M
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ct
	Fn5650(m, dO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ct
	Fn5650(m, dP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ct
	Fn6015(m, bu, ax, bR, ay)
	a = m.M
	Fn5650(m, p)
	a = m.M
	Fn5650(m, bs)
	a = m.M
	Fn5650(m, o)
	a = m.M
	oq = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[75])))
	or = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jo = *(*int32)(unsafe.Add(a, uint32(or)+64))
	if jo != 0 {
		goto es
	}
	os = m.Env.PyObject_Call(m, c, jn, int32(0))
	a = m.M
	aL = os
ao:
	jq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jq {
		goto bO
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jr
	if jr != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bO:
	oz = m.G5
	if aL == 0 {
		ag = s
		ah = t
		ai = u
		aj = ao
		ak = e
		al = oz
		am = v
		goto b
	}
	js = *(*int32)(unsafe.Add(a, uint32(aL)))
	oA = m.G5
	if 1073741823 < js {
		aN = s
		aO = t
		aP = u
		aQ = oA
		aR = v
		goto e
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = jt
	ju = m.G5
	if jt != 0 {
		aN = s
		aO = t
		aP = u
		aQ = ju
		aR = v
		goto e
	}
	kz = s
	kA = t
	kB = u
	kC = ju
	kD = v
	kE = aL
	goto aN
cO:
	on = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	dQ = on
	goto cP
es:
	ot = m.G1
	ou = m.Env.Py_EnterRecursiveCall(m, ot+12782)
	a = m.M
	if ou != 0 {
		aL = ct
		goto ao
	}
	jp = m.T0[jo].(func(*base.Module, int32, int32, int32) int32)(m, c, jn, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if jp != 0 {
		aL = jp
		goto ao
	}
	ov = m.Env.PyErr_Occurred(m)
	a = m.M
	if ov != 0 {
		goto et
	}
	ow = m.G1
	ox = m.G20
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	m.Env.PyErr_SetString(m, oy, ow+51519)
	a = m.M
et:
	aL = 0
	goto ao
cM:
	if bh == 0 {
		goto ap
	}
	kj = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < kj {
		goto ap
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = kk
	if kk != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
ap:
	kl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = kl
	if bi == kl {
		goto aq
	}
	km = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < km {
		goto aq
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = kn
	if kn != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aq:
	ko = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ko
	if bj == ko {
		goto ar
	}
	kp = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < kp {
		goto ar
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = kq
	if kq != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
ar:
	kr = *(*int32)(unsafe.Add(a, uint32(br)+92))
	cF = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = bs
	ks = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ks
	if cF == ks {
		goto as
	}
	kt = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < kt {
		goto as
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = ku
	if ku != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
as:
	if p == 0 {
		goto at
	}
	kv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < kv {
		goto at
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = kw
	if kw != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
at:
	if o == 0 {
		aN = F
		aO = G
		aP = H
		aQ = I
		aR = J
		goto e
	}
	kx = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < kx {
		aN = F
		aO = G
		aP = H
		aQ = I
		aR = J
		goto e
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ky
	if ky != 0 {
		aN = F
		aO = G
		aP = H
		aQ = I
		aR = J
		goto e
	}
	kz = F
	kA = G
	kB = H
	kC = I
	kD = J
	kE = o
	goto aN
cJ:
	oI = m.G1
	oJ = m.Env.Py_EnterRecursiveCall(m, oI+12782)
	a = m.M
	if oJ != 0 {
		goto bP
	}
	j4 = m.T0[j3].(func(*base.Module, int32, int32, int32) int32)(m, c, aM, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if j4 != 0 {
		w = j4
		goto aO
	}
	oK = m.Env.PyErr_Occurred(m)
	a = m.M
	if oK != 0 {
		goto bP
	}
	oL = m.G1
	oM = m.G20
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	m.Env.PyErr_SetString(m, oN, oL+51519)
	a = m.M
bP:
	w = 0
	goto aO
cK:
	oS = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	dS = oS
	goto cL
}
func Fn6124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var pC, b, hy, hz, pD, fL, pE, cr, hA, hB, pF, pG, pH, hC, ah, pI int32
	var pJ, fM, fN, hD, hE, hF, hG, cs, bA, hH, hI, hJ, e, hK, hL, hM int32
	var hN, ct, av, pK, pL, pM, pN, pO, hO, hP, hQ, pP, pQ, hR, pR, pS int32
	var pT, q, pU, cu, pV, pW, fO, pX, pY, pZ, hS, ai, p0, p1, p2, p3 int32
	var p4, fP, hT, hU, hV, p5, cv, hW, hX, hY, hZ, p6, fQ, p7, cw, h0 int32
	var h1, p8, p9, qa, h2, aj, qb, h3, qc, h4, qd, qe, ak, D, h5, h6 int32
	var qf, qg, fR, fS, h7, h8, h9, ia, cx, bB, ib, ic, id, cy, ie, ig int32
	var ih, ii, ij, qh, qi, bC, ik, il, im, in, io, qj, qk, ip, E, iq int32
	var ir, cz, is, it, ql, qm, qn, qo, iu, iv, iw, qp, qq, ix, qr, qs int32
	var qt, r, qu, cA, qv, qw, fT, qx, qy, qz, iy, al, qA, qB, qC, qD int32
	var qE, fU, iz, iA, iB, qF, cB, iC, iD, iE, iF, qG, qH, iG, s, iH int32
	var iI, cC, iJ, iK, iL, iM, qI, qJ, iN, F, iO, iP, cD, iQ, iR, qK int32
	var qL, qM, qN, iS, iT, iU, iV, qO, qP, qQ, aH, iW, i, dP, iX, qR int32
	var qS, fV, t, iY, iZ, dQ, qT, i0, dR, qU, qV, G, i1, i2, bD, i3 int32
	var qW, qX, qY, aw, i4, i5, i6, qZ, q0, bE, i7, i8, am, fW, i9, ja int32
	var q1, jb, q2, jc, q3, q4, H, jd, je, jf, q5, q6, jg, u, jh, fX int32
	var ji, jj, jk, cE, q7, dS, q8, q9, fY, jl, fZ, jm, jn, jo, jp, jq int32
	var ra, rb, jr, rc, rd, re, aI, rf, f0, js, jt, ju, jv, jw, jx, rg int32
	var rh, jy, ri, jz, jA, rj, jB, rk, rl, jC, rm, rn, ro, h, rp, jD int32
	var jE, rq, jF, rr, jG, rs, rt, jH, ru, jI, rv, rw, I, jJ, jK, rx int32
	var ry, jL, f, jM, f1, jN, jO, jP, cF, jQ, jR, jS, jT, dT, rz, rA int32
	var z, dU, dV, dW, dX, jU, jV, jW, jX, jY, jZ, j0, bF, rB, rC, rD int32
	var ax, j1, j2, j3, rE, rF, bG, j4, j5, j6, j7, j8, j9, ka, kb, cG int32
	var kc, kd, P, cH, ke, kf, rG, kg, rH, kh, rI, rJ, J, ki, kj, kk int32
	var kl, km, kn, ko, rK, rL, kp, l, kq, f2, kr, ks, kt, cI, rM, dY int32
	var rN, rO, ku, kv, f3, kw, rP, rQ, rR, kx, dZ, d0, ky, kz, rS, rT int32
	var rU, kA, ay, aJ, aK, aL, aM, rV, rW, az, bH, bI, bJ, bK, bL, bM int32
	var kB, rX, kC, rY, kD, rZ, r0, an, f4, kE, kF, r1, r2, f5, f6, kG int32
	var kH, kI, kJ, f7, kK, cJ, kL, aN, kM, kN, r3, kO, f8, kP, kQ, f9 int32
	var kR, kS, kT, kU, ga, gb, gc, gd, ge, gf, gg, gh, kV, kW, kX, kY int32
	var kZ, k0, k1, k2, k3, r4, r5, r6, d1, d2, d3, cK, aO, k4, k5, k6 int32
	var aA, cL, cM, cN, bN, cO, cP, cQ, cR, cS, cT, gi, Q, k7, k8, k9 int32
	var la, lb, lc, ld, le, lf, ao, lg, lh, r7, li, r8, r9, lj, A, lk int32
	var ll, lm, sa, sb, ln, lo, lp, lq, lr, d4, ls, sc, lt, sd, gj, d5 int32
	var d6, d7, lu, d8, cU, g, lv, lw, ap, c, d, se, sf, lx, sg, gk int32
	var ly, gl, lz, lA, gm, gn, lB, lC, sh, si, sj, lD, lE, sk, lF, sl int32
	var lG, sm, sn, K, gp, gq, so, sp, sq, sr, lH, lI, d9, lJ, lK, lL int32
	var ss, lM, st, lN, su, sv, L, lO, ea, sw, sx, bO, lP, gr, lQ, lR int32
	var lS, lT, lU, sy, sz, sA, sB, aB, sC, lV, sD, lW, sE, sF, R, lX int32
	var lY, lZ, sG, sH, bP, aq, sI, sJ, gs, gt, l4, l5, l6, l7, eb, bQ int32
	var l8, l9, ma, sK, aP, mb, ec, mc, md, me, mf, mg, mh, mi, mj, j int32
	var ed, mk, sL, sM, ml, mm, ee, mn, sN, mo, gu, mp, mq, cV, sO, sP int32
	var sQ, sR, gv, mr, ms, mt, sS, sT, sU, ef, mu, gw, mv, mw, mx, gx int32
	var cW, cX, my, mz, B, mA, mB, sV, gy, aC, cY, mC, sW, sX, mD, mE int32
	var mF, mG, mH, v, C, mI, mJ, mK, mL, mM, sY, gz, sZ, cZ, mN, mO int32
	var s0, s1, s2, mP, ar, s3, mQ, s4, mR, s5, s6, w, eg, mS, mT, s7 int32
	var mU, eh, s8, s9, ta, mV, S, tb, ei, mW, ej, tc, td, te, mX, as int32
	var tf, ek, tg, th, ti, mY, aD, el, tj, tk, tl, tm, mZ, m0, em, tn int32
	var to, tp, gA, gB, gC, m1, aQ, m2, m3, m4, m5, m6, m7, m8, tq, gD int32
	var tr, c0, m9, na, ts, tt, tu, nb, aR, tv, tw, gE, gF, nc, nd, ne int32
	var nf, bR, ng, nh, aS, tx, aT, ni, en, nj, nk, nl, nm, nn, no, np int32
	var nq, nr, ns, eo, nt, nu, nv, nw, nx, ny, n, o, ty, nz, tz, nA int32
	var tA, tB, x, nB, tC, tD, nC, nD, nE, nF, nG, ep, nH, nI, nJ, nK int32
	var nL, gG, tE, nM, aE, tF, eq, er, gH, es, nN, et, y, c1, k, at int32
	var N, tG, tH, nO, tI, gI, nP, gJ, nQ, nR, gK, gL, nS, nT, tJ, tK int32
	var tL, aF, nU, nV, tM, nW, tN, nX, tO, tP, bS, nY, nZ, tQ, n0, tR int32
	var n1, tS, n2, tT, tU, bT, bU, tV, tW, eu, n3, n4, n5, n6, n7, n8 int32
	var aU, n9, c2, oa, ob, c3, ev, bV, oc, od, oe, tX, tY, ew, of, og int32
	var aG, oh, oi, oj, ok, ol, om, on, oo, op, oq, or, gM, ex, ey, ez int32
	var eA, eB, eC, eD, eE, eF, eG, eH, eI, gN, os, ot, ou, ov, ow, ox int32
	var oy, oz, oA, oB, oC, oD, oE, oF, oG, oH, bW, bX, bY, bZ, b0, oI int32
	var eJ, eK, eL, eM, eN, eO, oJ, oK, oL, oM, c4, oN, oO, oP, tZ, oQ int32
	var oR, t0, t1, t2, oS, c5, O, c6, c7, c8, c9, da, db, dc, dd, gO int32
	var oT, oU, eP, eQ, eR, eS, eT, oV, eU, eV, b1, eW, eX, eY, eZ, oW int32
	var oX, oY, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr int32
	var ds, dt, du, dv, p, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ int32
	var g0, g1, g2, dw, g3, g4, oZ, o0, g5, g6, g7, g8, g9, ha, hb, hc int32
	var hd, he, hf, hg, hh, hi, hj, dx, o1, o2, e0, e1, e2, e3, e4, e5 int32
	var e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, o3, o4, b2, b3, b4 int32
	var b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, o5, o6, dy int32
	var dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, fh, fi int32
	var fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, o7, o8, fw int32
	var fx, fy, fz, fA, fB, fC, fD, fE, bb, fF, fG, fH, fI, o9, pa, dN int32
	var dO, ci, cj, ck, cl, cm, cn, co, cp, cq, pb, pc, au, bc, bd, be int32
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, pd, hk, hl, hm, hn, ho int32
	var hp, hq, hr, hs, ht, hu, hv, hw, hx, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, pe, pf, fJ, bp, bq, br, fK, bs, bt int32
	var bu, bv, bw, bx, by, bz, pg, ph, pi, pj, pk, pl, pm, pn, po, pp int32
	var pq, pr, ps, pt, pu, pv, pw, px, py, pz, pA, pB int32
	_, _, _ = sR, sU, t2
	pC = m.G0
	b = pC - 96
	m.G0 = b
	hy = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < hy {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = hy + 1
cd:
	hz = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[65])))
	fL = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[96])))
	pE = *(*int32)(unsafe.Add(a, uint32(fL)+12))
	cr = m.Env.X_PyDict_GetItem_KnownHash(m, pD, fL, pE)
	a = m.M
	if cr == 0 {
		goto ce
	}
	hA = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < hA {
		ah = cr
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = hA + 1
	ah = cr
an:
	pI = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	pJ = m.G12
	if pI == pJ {
		goto cf
	}
	cs = ah
	bA = 0
	hH = b + 68
	hI = -2147483648
cg:
	hJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hJ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bA
	e = Fn5687(m, cs, hH, hI)
	a = m.M
	if bA == hJ {
		goto D
	}
	hK = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hK {
		goto D
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hL
	if hL != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
D:
	hM = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < hM {
		goto ao
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = hN
	if hN != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
ao:
	ct = 0
	if e == ct {
		pc = ct
		goto ap
	}
	av = 0
	pK = m.Env.PyObject_IsInstance(m, l2, e)
	a = m.M
	switch pK + 1 {
	case 0:
		bc = b
		bd = l1
		be = av
		bf = av
		bg = av
		bh = e
		bi = ct
		bj = 2414
		bk = av
		bl = av
		bm = av
		bn = av
		bo = av
		goto c
	case 1:
		goto ch
	default:
	}
	pL = m.G18
	if l3 == pL {
		goto aq
	}
	pM = m.G17
	if l3 == pM {
		goto aq
	}
	pN = m.G5
	if l3 != pN {
		goto ci
	}
aq:
	pO = m.G18
	lg = base.B2i32(l3 == pO)
cj:
	lh = 0
	if lg != 0 {
		goto ck
	}
	n = lh
	o = 0
a:
	ty = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[97])))
	tz = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	nA = *(*int32)(unsafe.Add(a, uint32(tz)+72))
	if nA == 0 {
		goto cl
	}
	tA = m.T0[nA].(func(*base.Module, int32, int32) int32)(m, l2, nz)
	a = m.M
	x = tA
cm:
	if x != 0 {
		goto cn
	}
	bW = n
	bX = o
	bY = 0
	bZ = 2439
f:
	b0 = 0
	bc = b
	bd = l1
	be = b0
	bf = bW
	bg = bX
	bh = e
	bi = bY
	bj = bZ
	bk = b0
	bl = b0
	bm = b0
	bn = b0
	bo = b0
c:
	pd = m.G1
	Fn5700(m, pd+48427, bj, pd+3818)
	a = m.M
	hk = bc
	hl = bd
	hm = be
	hn = 0
	ho = bf
	hp = bg
	hq = bh
	hr = bi
	hs = bk
	ht = bl
	hu = bm
	hv = bn
	hw = bo
co:
	hx = 0
	if hq == hx {
		fJ = hk
		bp = hx
		bq = hl
		br = hm
		fK = hn
		bs = ho
		bt = hp
		bu = hr
		bv = hs
		bw = ht
		bx = hu
		by = hv
		bz = hw
		goto E
	}
	T = hk
	U = hx
	V = hl
	W = hm
	X = hn
	Y = ho
	Z = hp
	aa = hq
	ab = hr
	ac = hs
	ad = ht
	ae = hu
	af = hv
	ag = hw
b:
	pe = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < pe {
		fJ = T
		bp = U
		bq = V
		br = W
		fK = X
		bs = Y
		bt = Z
		bu = ab
		bv = ac
		bw = ad
		bx = ae
		by = af
		bz = ag
		goto E
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = pf
	if pf != 0 {
		fJ = T
		bp = U
		bq = V
		br = W
		fK = X
		bs = Y
		bt = Z
		bu = ab
		bv = ac
		bw = ad
		bx = ae
		by = af
		bz = ag
		goto E
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	fJ = T
	bp = U
	bq = V
	br = W
	fK = X
	bs = Y
	bt = Z
	bu = ab
	bv = ac
	bw = ad
	bx = ae
	by = af
	bz = ag
E:
	if bt == 0 {
		goto F
	}
	pg = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < pg {
		goto F
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = ph
	if ph != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
F:
	if bs == 0 {
		goto G
	}
	pi = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < pi {
		goto G
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = pj
	if pj != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
G:
	if br == 0 {
		goto H
	}
	pk = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < pk {
		goto H
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = pl
	if pl != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
H:
	if bz == 0 {
		goto I
	}
	pm = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < pm {
		goto I
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = pn
	if pn != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
I:
	if by == 0 {
		goto J
	}
	po = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < po {
		goto J
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = pp
	if pp != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
J:
	if bx == 0 {
		goto K
	}
	pq = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < pq {
		goto K
	}
	pr = pq + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = pr
	if pr != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
K:
	if bw == 0 {
		goto L
	}
	ps = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ps {
		goto L
	}
	pt = ps + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = pt
	if pt != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
L:
	if bp == 0 {
		goto M
	}
	pu = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < pu {
		goto M
	}
	pv = pu + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = pv
	if pv != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
M:
	if bv == 0 {
		goto N
	}
	pw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < pw {
		goto N
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = px
	if px != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
N:
	if bu == 0 {
		goto O
	}
	py = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < py {
		goto O
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = pz
	if pz != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
O:
	if bq == 0 {
		goto P
	}
	pA = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < pA {
		goto P
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = pB
	if pB != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
P:
	m.G0 = fJ + 96
	return fK
ap:
	au = 0
	bc = b
	bd = l1
	be = au
	bf = au
	bg = au
	bh = au
	bi = pc
	bj = 2412
	bk = au
	bl = au
	bm = au
	bn = au
	bo = au
	goto c
ar:
	pc = 0
	goto ap
ce:
	hB = m.Env.PyErr_Occurred(m)
	a = m.M
	if hB == 0 {
		goto cp
	}
	pF = m.G22
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	pH = m.Env.PyErr_GivenExceptionMatches(m, hB, pG)
	a = m.M
	if pH == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cp:
	hC = Fn5703(m, fL)
	a = m.M
	if hC == 0 {
		goto ar
	}
	ah = hC
	goto an
cf:
	fM = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	hD = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < hD {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(fN))) = hD + 1
cq:
	hE = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < hE {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(fM))) = hE + 1
cr:
	hF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hF {
		goto as
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hG
	if hG != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
as:
	cs = fM
	bA = fN
	hH = b + 64
	hI = 1
	goto cg
d:
	pb = 0
	bc = b
	bd = l1
	be = cj
	bf = pb
	bg = pb
	bh = e
	bi = ck
	bj = cl
	bk = cm
	bl = cn
	bm = co
	bn = cp
	bo = cq
	goto c
g:
	ci = 0
	cj = ci
	ck = dN
	cl = dO
	cm = ci
	cn = ci
	co = ci
	cp = ci
	cq = ci
	goto d
l:
	if bb == 0 {
		goto Q
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < o9 {
		goto Q
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = pa
	if pa != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
Q:
	bc = fz
	bd = fx
	be = fA
	bf = fG
	bg = fF
	bh = fB
	bi = fC
	bj = fD
	bk = fI
	bl = fH
	bm = fy
	bn = fE
	bo = fw
	goto c
at:
	o7 = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < o7 {
		fw = fh
		fx = fi
		fy = fj
		fz = fk
		fA = fl
		fB = fn
		fC = fo
		fD = fp
		fE = fq
		bb = fr
		fF = fs
		fG = ft
		fH = fu
		fI = fv
		goto l
	}
	o8 = o7 + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = o8
	if o8 != 0 {
		fw = fh
		fx = fi
		fy = fj
		fz = fk
		fA = fl
		fB = fn
		fC = fo
		fD = fp
		fE = fq
		bb = fr
		fF = fs
		fG = ft
		fH = fu
		fI = fv
		goto l
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
	fw = fh
	fx = fi
	fy = fj
	fz = fk
	fA = fl
	fB = fn
	fC = fo
	fD = fp
	fE = fq
	bb = fr
	fF = fs
	fG = ft
	fH = fu
	fI = fv
	goto l
m:
	if dD == 0 {
		fw = dy
		fx = dz
		fy = dA
		fz = dB
		fA = dC
		fB = dE
		fC = dF
		fD = dG
		fE = dH
		bb = dI
		fF = dJ
		fG = dK
		fH = dL
		fI = dM
		goto l
	}
	fh = dy
	fi = dz
	fj = dA
	fk = dB
	fl = dC
	fm = dD
	fn = dE
	fo = dF
	fp = dG
	fq = dH
	fr = dI
	fs = dJ
	ft = dK
	fu = dL
	fv = dM
	goto at
h:
	o5 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < o5 {
		dy = aV
		dz = aW
		dA = aX
		dB = aY
		dC = a0
		dD = a1
		dE = a2
		dF = a3
		dG = a4
		dH = a5
		dI = a6
		dJ = a7
		dK = a8
		dL = a9
		dM = ba
		goto m
	}
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = o6
	if o6 != 0 {
		dy = aV
		dz = aW
		dA = aX
		dB = aY
		dC = a0
		dD = a1
		dE = a2
		dF = a3
		dG = a4
		dH = a5
		dI = a6
		dJ = a7
		dK = a8
		dL = a9
		dM = ba
		goto m
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	dy = aV
	dz = aW
	dA = aX
	dB = aY
	dC = a0
	dD = a1
	dE = a2
	dF = a3
	dG = a4
	dH = a5
	dI = a6
	dJ = a7
	dK = a8
	dL = a9
	dM = ba
	goto m
i:
	if b6 == 0 {
		dy = b2
		dz = b3
		dA = b4
		dB = b5
		dC = b7
		dD = b8
		dE = b9
		dF = ca
		dG = cb
		dH = cc
		dI = cd
		dJ = ce
		dK = cf
		dL = cg
		dM = ch
		goto m
	}
	aV = b2
	aW = b3
	aX = b4
	aY = b5
	aZ = b6
	a0 = b7
	a1 = b8
	a2 = b9
	a3 = ca
	a4 = cb
	a5 = cc
	a6 = cd
	a7 = ce
	a8 = cf
	a9 = cg
	ba = ch
	goto h
au:
	o3 = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < o3 {
		b2 = e0
		b3 = e1
		b4 = e2
		b5 = e4
		b6 = e5
		b7 = e6
		b8 = e7
		b9 = e8
		ca = e9
		cb = fa
		cc = fb
		cd = fc
		ce = fd
		cf = fe
		cg = ff
		ch = fg
		goto i
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = o4
	if o4 != 0 {
		b2 = e0
		b3 = e1
		b4 = e2
		b5 = e4
		b6 = e5
		b7 = e6
		b8 = e7
		b9 = e8
		ca = e9
		cb = fa
		cc = fb
		cd = fc
		ce = fd
		cf = fe
		cg = ff
		ch = fg
		goto i
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
	b2 = e0
	b3 = e1
	b4 = e2
	b5 = e4
	b6 = e5
	b7 = e6
	b8 = e7
	b9 = e8
	ca = e9
	cb = fa
	cc = fb
	cd = fc
	ce = fd
	cf = fe
	cg = ff
	ch = fg
	goto i
av:
	if dx == 0 {
		goto R
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < o1 {
		goto R
	}
	o2 = o1 + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = o2
	if o2 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
R:
	if g8 == 0 {
		b2 = g5
		b3 = g6
		b4 = g7
		b5 = b
		b6 = g9
		b7 = ha
		b8 = hb
		b9 = e
		ca = hc
		cb = hd
		cc = he
		cd = hf
		ce = hg
		cf = hh
		cg = hi
		ch = hj
		goto i
	}
	e0 = g5
	e1 = g6
	e2 = g7
	e3 = g8
	e4 = b
	e5 = g9
	e6 = ha
	e7 = hb
	e8 = e
	e9 = hc
	fa = hd
	fb = he
	fc = hf
	fd = hg
	fe = hh
	ff = hi
	fg = hj
	goto au
S:
	oZ = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < oZ {
		goto aw
	}
	o0 = oZ + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = o0
	if o0 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
aw:
	g5 = gZ
	g6 = gR
	g7 = gY
	g8 = gP
	g9 = gQ
	ha = gS
	hb = gT
	hc = g3
	hd = gV
	he = gU
	hf = g0
	hg = g1
	hh = g2
	hi = gX
	hj = gW
	dx = g4
	goto av
n:
	p = 0
	if du == p {
		g5 = p
		g6 = l1
		g7 = p
		g8 = dn
		g9 = do
		ha = p
		hb = dp
		hc = p
		hd = dq
		he = p
		hf = dr
		hg = ds
		hh = dt
		hi = p
		hj = p
		dx = dv
		goto av
	}
	gP = dn
	gQ = do
	gR = l1
	gS = p
	gT = dp
	gU = p
	gV = dq
	gW = p
	gX = p
	gY = p
	gZ = p
	g0 = dr
	g1 = ds
	g2 = dt
	dw = du
	g3 = p
	g4 = dv
	goto S
j:
	dn = de
	do = df
	dp = dg
	dq = dj
	dr = dk
	ds = di
	dt = dh
	du = dl
	dv = dm
	goto n
o:
	oW = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < oW {
		goto ax
	}
	oX = oW + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = oX
	if oX != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
ax:
	oY = 0
	de = eU
	df = eV
	dg = oY
	dh = eW
	di = eX
	dj = eY
	dk = 0
	dl = eZ
	dm = oY
	goto j
p:
	oV = 0
	eU = oV
	eV = oV
	b1 = eP
	eW = eQ
	eX = eR
	eY = eS
	eZ = eT
	goto o
T:
	gO = 0
	oT = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < oT {
		de = c6
		df = c7
		dg = c9
		dh = da
		di = db
		dj = dc
		dk = gO
		dl = g
		dm = dd
		goto j
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = oU
	if oU != 0 {
		de = c6
		df = c7
		dg = c9
		dh = da
		di = db
		dj = dc
		dk = gO
		dl = g
		dm = dd
		goto j
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
	de = c6
	df = c7
	dg = c9
	dh = da
	di = db
	dj = dc
	dk = gO
	dl = g
	dm = dd
	goto j
ay:
	oO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < oO {
		goto az
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = oP
	if oP != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
az:
	tZ = Fn5919(m)
	a = m.M
	if tZ != 0 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = oN
	oQ = m.G1
	if aC != 0 {
		goto ct
	}
	oR = 27635
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = oQ + oR
	t0 = m.G9
	t1 = *(*int32)(unsafe.Add(a, uint32(t0)))
	t2 = m.Env.PyErr_Format(m, t1, oQ+53039, b+32)
	a = m.M
cs:
	oS = 2421
	c5 = 0
	if aC != 0 {
		c6 = c5
		c7 = c5
		c8 = aC
		c9 = c5
		da = c
		db = d
		dc = oS
		dd = c5
		goto T
	}
	O = 0
	gP = O
	gQ = O
	gR = l1
	gS = O
	gT = c5
	gU = O
	gV = oS
	gW = O
	gX = O
	gY = O
	gZ = O
	g0 = O
	g1 = d
	g2 = c
	dw = g
	g3 = O
	g4 = O
	goto S
aA:
	c4 = 0
	dn = c4
	do = c4
	dp = c4
	dq = 2422
	dr = c4
	ds = v
	dt = C
	du = g
	dv = c4
	goto n
aB:
	oM = 0
	dn = w
	do = oM
	dp = oJ
	dq = oK
	dr = oL
	ds = v
	dt = C
	du = g
	dv = oM
	goto n
aC:
	oJ = 0
	oK = 2423
	oL = mU
	goto aB
q:
	c6 = eJ
	c7 = eK
	c8 = eL
	c9 = eM
	da = C
	db = v
	dc = eN
	dd = eO
	goto T
aD:
	oI = 0
	eJ = w
	eK = oI
	eL = S
	eM = oI
	eN = mW
	eO = ei
	goto q
aE:
	eJ = w
	eK = as
	eL = S
	eM = 0
	eN = 2424
	eO = ei
	goto q
aF:
	oJ = 0
	oK = 2428
	oL = aQ
	goto aB
aG:
	oH = 0
	gP = os
	gQ = ot
	gR = ou
	gS = ov
	gT = oH
	gU = ow
	gV = ox
	gW = oy
	gX = oz
	gY = oA
	gZ = oB
	g0 = oH
	g1 = oC
	g2 = oD
	dw = oE
	g3 = oF
	g4 = oG
	goto S
r:
	gN = 0
	os = gN
	ot = gN
	ou = ex
	ov = ey
	ow = ez
	ox = eA
	oy = eB
	oz = eC
	oA = eD
	oB = eE
	oC = eF
	oD = eG
	oE = eH
	oF = eI
	oG = gN
	goto aG
aH:
	gM = 0
	ex = oj
	ey = ok
	ez = ol
	eA = om
	eB = gM
	eC = gM
	eD = on
	eE = oo
	eF = op
	eG = oq
	eH = or
	eI = gM
	goto r
ch:
	hQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	pP = m.G16
	pQ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[98])))
	if hQ == pP {
		goto cv
	}
	pR = m.G35
	if hQ != pR {
		goto cw
	}
cv:
	pS = Fn5686(m, l1, hR)
	a = m.M
	q = pS
cx:
	if q != 0 {
		goto cy
	}
	dN = ct
	dO = 2446
	goto g
ci:
	hO = 0
	hP = m.Env.PyObject_IsTrue(m, l3)
	a = m.M
	if hO <= hP {
		lg = hP
		goto cj
	}
	dN = hO
	dO = 2416
	goto g
cw:
	pT = m.Env.PyObject_GetItem(m, l1, hR)
	a = m.M
	q = pT
	goto cx
cy:
	pU = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[99])))
	pV = m.G5
	if cu != pV {
		goto cz
	}
	pW = m.G5
	if q != pW {
		goto s
	}
	cv = 1
t:
	hW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hW {
		goto aI
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hX
	if hX != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aI:
	if cv == 0 {
		goto cA
	}
	hY = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < hY {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = hY + 1
cB:
	hZ = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[65])))
	fQ = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[86])))
	p7 = *(*int32)(unsafe.Add(a, uint32(fQ)+12))
	cw = m.Env.X_PyDict_GetItem_KnownHash(m, p6, fQ, p7)
	a = m.M
	if cw == 0 {
		goto cC
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < h0 {
		aj = cw
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = h0 + 1
	aj = cw
aJ:
	qb = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[100])))
	qc = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(qc)+72))
	if h4 == 0 {
		goto cD
	}
	qd = m.T0[h4].(func(*base.Module, int32, int32) int32)(m, aj, h3)
	a = m.M
	ak = qd
cE:
	if ak != 0 {
		goto cF
	}
	D = 0
	e0 = D
	e1 = l1
	e2 = D
	e3 = aj
	e4 = b
	e5 = D
	e6 = D
	e7 = l1
	e8 = e
	e9 = D
	fa = 2448
	fb = D
	fc = D
	fd = D
	fe = D
	ff = D
	fg = D
	goto au
aK:
	ao = 0
	aV = ao
	aW = l1
	aX = ao
	aY = b
	aZ = lc
	a0 = ao
	a1 = ld
	a2 = e
	a3 = ao
	a4 = le
	a5 = ao
	a6 = lf
	a7 = ao
	a8 = ao
	a9 = ao
	ba = ao
	goto h
aL:
	lc = k9
	ld = 0
	le = la
	lf = lb
	goto aK
aM:
	k9 = k7
	la = k8
	lb = 0
	goto aL
cG:
	p5 = m.Env.PyUnicode_Equal(m, q, cu)
	a = m.M
	cv = base.B2i32(p5 != 0)
	goto t
s:
	hS = 2446
	ai = m.Env.PyObject_RichCompare(m, q, cu, int32(2))
	a = m.M
	if ai == 0 {
		k7 = q
		k8 = hS
		goto aM
	}
	p0 = m.G18
	if ai == p0 {
		goto aN
	}
	p1 = m.G17
	if ai == p1 {
		goto aN
	}
	p2 = m.G5
	if ai != p2 {
		goto cH
	}
aN:
	p3 = m.G18
	fP = base.B2i32(ai == p3)
cI:
	hT = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hT {
		goto aO
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hU
	if hU != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aO:
	hV = 0
	if hV <= fP {
		cv = fP
		goto t
	}
	k9 = q
	la = hS
	lb = hV
	goto aL
cz:
	fO = *(*int32)(unsafe.Add(a, uint32(q)+4))
	pX = m.G10
	if fO == pX {
		goto s
	}
	pY = m.G26
	if fO != pY {
		goto cJ
	}
	if q != cu {
		goto s
	}
	cv = 1
	goto t
cJ:
	pZ = m.G27
	if fO != pZ {
		goto s
	}
	if q != cu {
		goto cG
	}
	cv = 1
	goto t
cH:
	p4 = m.Env.PyObject_IsTrue(m, ai)
	a = m.M
	fP = p4
	goto cI
U:
	Q = 0
	fh = Q
	fi = l1
	fj = Q
	fk = b
	fl = Q
	fm = l1
	fn = e
	fo = Q
	fp = 2448
	fq = Q
	fr = Q
	fs = Q
	ft = Q
	fu = Q
	fv = Q
	goto at
k:
	*(*int32)(unsafe.Add(a, uint32(bN))) = cN + 1
	gi = 0
	T = b
	U = cL
	V = cM
	W = gi
	X = bN
	Y = gi
	Z = gi
	aa = e
	ab = cO
	ac = cP
	ad = cQ
	ae = cR
	af = cS
	ag = cT
	goto b
aP:
	aA = 0
	T = b
	U = aA
	V = l1
	W = aA
	X = l1
	Y = aA
	Z = aA
	aa = e
	ab = aA
	ac = aA
	ad = aA
	ae = aA
	af = k5
	ag = k6
	goto b
aQ:
	aO = 0
	k4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k4 < 1073741824 {
		cL = aO
		cM = l1
		cN = k4
		bN = l1
		cO = aO
		cP = aO
		cQ = aO
		cR = aO
		cS = aO
		cT = E
		goto k
	}
	k5 = aO
	k6 = E
	goto aP
u:
	cK = 0
	cj = cK
	ck = d1
	cl = d2
	cm = cK
	cn = cK
	co = cK
	cp = cK
	cq = d3
	goto d
aR:
	if k2 == 0 {
		goto aQ
	}
	k3 = 0
	r4 = m.G1
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[101])))
	r6 = m.Env.PyObject_SetItem(m, l1, r5, E)
	a = m.M
	if k3 <= r6 {
		goto aQ
	}
	d1 = k3
	d2 = 2451
	d3 = E
	goto u
cA:
	iw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	qp = m.G16
	qq = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[98])))
	if iw == qp {
		goto cK
	}
	qr = m.G35
	if iw != qr {
		goto cL
	}
cK:
	qs = Fn5686(m, l1, ix)
	a = m.M
	r = qs
cM:
	if r == 0 {
		k1 = ct
		goto aS
	}
	qu = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[102])))
	qv = m.G5
	if cA != qv {
		goto cN
	}
	qw = m.G5
	if r != qw {
		goto v
	}
	cB = 1
w:
	iC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iC {
		goto aT
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = iD
	if iD != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aT:
	if cB != 0 {
		goto cO
	}
	i = 0
V:
	dP = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < dP {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = dP + 1
	if dP == 1073741823 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = dP + 2
aU:
	iX = m.G1
	qR = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = qR
	qS = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l1
	fV = 0
	t = m.Env.PyObject_VectorcallMethod(m, qS, b+64, int32(-2147483646), fV)
	a = m.M
	iY = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < iY {
		goto aV
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = iZ
	if iZ != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
aV:
	if t != 0 {
		goto cP
	}
	dQ = 0
	js = dQ
	jt = 2462
	ju = dQ
	jv = dQ
	jw = dQ
cQ:
	cj = fV
	ck = js
	cl = jt
	cm = ju
	cn = jv
	co = jw
	cp = l1
	cq = i
	goto d
cC:
	h1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h1 == 0 {
		goto cR
	}
	p8 = m.G22
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	qa = m.Env.PyErr_GivenExceptionMatches(m, h1, p9)
	a = m.M
	if qa == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cR:
	h2 = Fn5703(m, fQ)
	a = m.M
	if h2 == 0 {
		goto U
	}
	aj = h2
	goto aJ
cD:
	qe = m.Env.PyObject_GetAttr(m, aj, h3)
	a = m.M
	ak = qe
	goto cE
cF:
	h5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < h5 {
		goto aW
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = h6
	if h6 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aW:
	qf = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	qg = m.G12
	if qf == qg {
		goto cS
	}
	cx = ak
	bB = 0
	ib = b + 68
	ic = -2147483648
cT:
	id = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = id
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bB
	cy = Fn5687(m, cx, ib, ic)
	a = m.M
	if bB == id {
		goto W
	}
	ie = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ie {
		goto W
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = ig
	if ig != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
W:
	ih = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < ih {
		goto aX
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = ii
	if ii != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
aX:
	if cy == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cy
	ij = m.G1
	qh = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = qh
	qi = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l1
	bC = m.Env.PyObject_VectorcallMethod(m, qi, b+64, int32(-2147483645), int32(0))
	a = m.M
	ik = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ik {
		goto aY
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = il
	if il != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
aY:
	im = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < im {
		goto aZ
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = in
	if in != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
aZ:
	if bC != 0 {
		goto cU
	}
	dN = 0
	dO = 2448
	goto g
cS:
	fR = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	fS = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	h7 = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < h7 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(fS))) = h7 + 1
cV:
	h8 = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < h8 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(fR))) = h8 + 1
cW:
	h9 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < h9 {
		goto a0
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ia
	if ia != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
a0:
	cx = fR
	bB = fS
	ib = b + 64
	ic = 1
	goto cT
cU:
	io = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < io {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = io + 1
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bC
	qj = m.G1
	qk = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l0
	ip = 0
	E = m.Env.PyObject_VectorcallMethod(m, qk, b+64, int32(-2147483645), ip)
	a = m.M
	iq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iq {
		goto a1
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ir
	if ir != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
a1:
	if E == 0 {
		cz = 0
		cj = cz
		ck = ip
		cl = 2449
		cm = cz
		cn = cz
		co = cz
		cp = cz
		cq = bC
		goto d
	}
	is = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < is {
		goto a2
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = it
	if it != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
a2:
	ql = m.G18
	if E == ql {
		goto a3
	}
	qm = m.G17
	if E == qm {
		goto a3
	}
	qn = m.G5
	if E != qn {
		goto cY
	}
a3:
	qo = m.G18
	k2 = base.B2i32(E == qo)
	goto aR
cY:
	iu = 0
	iv = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if iu <= iv {
		k2 = iv
		goto aR
	}
	d1 = iu
	d2 = 2450
	d3 = E
	goto u
cL:
	qt = m.Env.PyObject_GetItem(m, l1, ix)
	a = m.M
	r = qt
	goto cM
aS:
	dN = k1
	dO = 2454
	goto g
cZ:
	qF = m.Env.PyUnicode_Equal(m, r, cA)
	a = m.M
	cB = base.B2i32(qF != 0)
	goto w
v:
	iy = 2454
	al = m.Env.PyObject_RichCompare(m, r, cA, int32(2))
	a = m.M
	if al == 0 {
		k7 = r
		k8 = iy
		goto aM
	}
	qA = m.G18
	if al == qA {
		goto a4
	}
	qB = m.G17
	if al == qB {
		goto a4
	}
	qC = m.G5
	if al != qC {
		goto c0
	}
a4:
	qD = m.G18
	fU = base.B2i32(al == qD)
c1:
	iz = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < iz {
		goto a5
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = iA
	if iA != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
a5:
	iB = 0
	if iB <= fU {
		cB = fU
		goto w
	}
	lc = r
	ld = iB
	le = iy
	lf = 0
	goto aK
cN:
	fT = *(*int32)(unsafe.Add(a, uint32(r)+4))
	qx = m.G10
	if fT == qx {
		goto v
	}
	qy = m.G26
	if fT != qy {
		goto c2
	}
	if r != cA {
		goto v
	}
	cB = 1
	goto w
c2:
	qz = m.G27
	if fT != qz {
		goto v
	}
	if r != cA {
		goto cZ
	}
	cB = 1
	goto w
c0:
	qE = m.Env.PyObject_IsTrue(m, al)
	a = m.M
	fU = qE
	goto c1
cO:
	iE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < iE {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = iE + 1
c3:
	iF = m.G1
	qG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = qG
	qH = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l1
	iG = 0
	s = m.Env.PyObject_VectorcallMethod(m, qH, b+64, int32(-2147483646), iG)
	a = m.M
	iH = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < iH {
		goto a6
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = iI
	if iI != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
a6:
	if s == 0 {
		k1 = iG
		goto aS
	}
	cC = *(*int32)(unsafe.Add(a, uint32(s)))
	if cC < 1073741824 {
		goto c4
	}
	iJ = m.G5
	if s == iJ {
		i = iJ
		goto V
	}
a7:
	iM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iM {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = iM + 1
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	qI = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l0
	iN = 0
	F = m.Env.PyObject_VectorcallMethod(m, qJ, b+64, int32(-2147483645), iN)
	a = m.M
	iO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iO {
		goto a8
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = iP
	if iP != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
a8:
	if F != 0 {
		goto c6
	}
	cD = 0
	cj = cD
	ck = iN
	cl = 2456
	cm = cD
	cn = cD
	co = cD
	cp = cD
	cq = s
	goto d
c4:
	*(*int32)(unsafe.Add(a, uint32(s))) = cC + 1
	if cC == 1073741823 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cC
	if cC != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	iK = m.G5
	if s == iK {
		i = iK
		goto V
	}
	goto a7
a9:
	iL = m.G5
	if s == iL {
		i = iL
		goto V
	}
	goto a7
c6:
	iQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < iQ {
		goto ba
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = iR
	if iR != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ba:
	qK = m.G18
	if F == qK {
		goto bb
	}
	qL = m.G17
	if F == qL {
		goto bb
	}
	qM = m.G5
	if F != qM {
		goto c7
	}
bb:
	qN = m.G18
	iU = base.B2i32(F == qN)
c8:
	if iU == 0 {
		goto bc
	}
	iV = 0
	qO = m.G1
	qP = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[101])))
	qQ = m.Env.PyObject_SetItem(m, l1, qP, F)
	a = m.M
	if iV <= qQ {
		goto bc
	}
	d1 = iV
	d2 = 2458
	d3 = F
	goto u
c7:
	iS = 0
	iT = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if iS <= iT {
		iU = iT
		goto c8
	}
	d1 = iS
	d2 = 2457
	d3 = F
	goto u
bc:
	aH = 0
	iW = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= iW {
		k5 = aH
		k6 = F
		goto aP
	}
	cL = aH
	cM = l1
	cN = iW
	bN = l1
	cO = aH
	cP = aH
	cQ = aH
	cR = aH
	cS = aH
	cT = F
	goto k
bd:
	k0 = 0
	oj = kV
	ok = k0
	ol = l1
	om = kW
	on = kX
	oo = i
	op = kY
	oq = k0
	or = kZ
	goto aH
X:
	bc = b
	bd = ga
	be = gb
	bf = gc
	bg = 0
	bh = e
	bi = gd
	bj = ge
	bk = gf
	bl = gg
	bm = gh
	bn = l1
	bo = i
	goto c
be:
	ga = ay
	gb = kU
	gc = 0
	gd = aM
	ge = 2478
	gf = aJ
	gg = aK
	gh = aL
	goto X
c9:
	rX = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[105])))
	rY = *(*int32)(unsafe.Add(a, uint32(az)+4))
	kD = *(*int32)(unsafe.Add(a, uint32(rY)+72))
	if kD == 0 {
		goto da
	}
	rZ = m.T0[kD].(func(*base.Module, int32, int32) int32)(m, az, kC)
	a = m.M
	an = rZ
db:
	if an != 0 {
		goto dc
	}
	f4 = 0
	ex = ay
	ey = f4
	ez = l1
	eA = 2478
	eB = aJ
	eC = aK
	eD = aL
	eE = i
	eF = f4
	eG = f4
	eH = az
	eI = aM
	goto r
e:
	kB = 0
	ga = bH
	gb = kB
	gc = kB
	gd = bI
	ge = bJ
	gf = bK
	gg = bL
	gh = bM
	goto X
Y:
	rV = m.G1
	rW = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[106])))
	az = Fn5681(m, rW)
	a = m.M
	if az != 0 {
		goto c9
	}
	kU = fV
	goto be
Z:
	kz = 0
	rS = m.G1
	rT = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[103])))
	rU = m.Env.PyObject_SetItem(m, G, rT, am)
	a = m.M
	kA = m.G5
	if rU < kz {
		goto dd
	}
	ay = G
	aJ = kA
	aK = am
	aL = t
	aM = 0
	goto Y
x:
	ky = 0
	ay = l1
	aJ = ky
	aK = ky
	aL = dZ
	aM = d0
	goto Y
de:
	ko = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ko {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ko + 1
df:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	rK = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	kp = 0
	l = m.Env.PyObject_VectorcallMethod(m, rL, b+64, int32(-2147483646), kp)
	a = m.M
	kq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < kq {
		goto aa
	}
	f2 = kq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = f2
	if f2 != 0 {
		ks = f2
		goto dg
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	kr = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < kr {
		goto aa
	}
	ks = kr
dg:
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = kt
	if kt != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aa:
	if l == 0 {
		bH = z
		bI = f
		bJ = ki
		bK = kp
		bL = P
		bM = h
		goto e
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l)))
	if cI < 1073741824 {
		goto dh
	}
	rM = m.G5
	if l == rM {
		goto ab
	}
	dY = 0
	T = b
	U = dY
	V = z
	W = dY
	X = l
	Y = dY
	Z = dY
	aa = e
	ab = f
	ac = l
	ad = P
	ae = h
	af = l1
	ag = i
	goto b
bf:
	bH = kj
	bI = kk
	bJ = kl
	bK = 0
	bL = km
	bM = kn
	goto e
di:
	kc = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < kc {
		goto bg
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = kd
	if kd != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bg:
	P = m.Env.PyNumber_Add(m, h, bG)
	a = m.M
	if P != 0 {
		goto dj
	}
	cH = 0
	ex = z
	ey = cH
	ez = l1
	eA = 2473
	eB = cH
	eC = cH
	eD = h
	eE = i
	eF = cH
	eG = cH
	eH = bG
	eI = f
	goto r
bh:
	cG = 0
	aV = i
	aW = j6
	aX = ka
	aY = b
	aZ = j5
	a0 = cG
	a1 = j7
	a2 = e
	a3 = j8
	a4 = j9
	a5 = l1
	a6 = kb
	a7 = cG
	a8 = cG
	a9 = cG
	ba = cG
	goto h
dk:
	jZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < jZ {
		goto bi
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = j0
	if j0 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
bi:
	bF = m.Env.PyObject_Repr(m, l2)
	a = m.M
	if bF != 0 {
		goto dl
	}
	bH = z
	bI = f
	bJ = 2473
	bK = dT
	bL = 0
	bM = h
	goto e
bj:
	cj = 0
	ck = jU
	cl = jV
	cm = jW
	cn = jX
	co = jY
	cp = l1
	cq = i
	goto d
y:
	jU = dU
	jV = dV
	jW = dW
	jX = 0
	jY = dX
	goto bj
dm:
	jx = 0
	rg = m.G1
	rh = *(*int32)(unsafe.Add(a, uint32(rg)+uint32(_consts[108])))
	jy = Fn5915(m, aI, rh)
	a = m.M
	ri = m.G5
	if jx <= jy {
		goto dn
	}
	kV = l1
	kW = 2469
	kX = ri
	kY = jx
	kZ = aI
	goto bd
cP:
	qT = m.G5
	if t == qT {
		goto do
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < i0 {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i0 + 1
dp:
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dR
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l1
	qU = m.G1
	qV = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[109])))
	G = m.Env.PyObject_VectorcallMethod(m, qV, b+64, int32(-2147483647), dR)
	a = m.M
	Fn5650(m, l1)
	a = m.M
	if G != 0 {
		goto dq
	}
	dU = dR
	dV = 2464
	dW = 0
	dX = t
	goto y
do:
	jq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ra = m.G16
	rb = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[98])))
	if jq == ra {
		goto dr
	}
	rc = m.G35
	if jq != rc {
		goto ds
	}
dr:
	rd = Fn5686(m, l1, jr)
	a = m.M
	aI = rd
dt:
	rf = m.G5
	if aI != 0 {
		goto dm
	}
	f0 = 0
	js = f0
	jt = 2469
	ju = f0
	jv = f0
	jw = rf
	goto cQ
dq:
	i1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < i1 {
		goto bk
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = i2
	if i2 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
bk:
	bD = m.Env.PyObject_Repr(m, l2)
	a = m.M
	if bD == 0 {
		i3 = 0
		bH = G
		bI = dR
		bJ = 2465
		bK = i3
		bL = i3
		bM = t
		goto e
	}
	qW = m.G5
	if bD != qW {
		aw = bD
		goto du
	}
	qX = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[110])))
	aw = qY
du:
	i4 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < i4 {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = i4 + 1
dv:
	i5 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < i5 {
		goto bl
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = i6
	if i6 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
bl:
	qZ = m.G1
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[111])))
	bE = m.Env.PyUnicode_Concat(m, q0, aw)
	a = m.M
	if bE == 0 {
		kV = G
		kW = 2465
		kX = t
		kY = 0
		kZ = aw
		goto bd
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < i7 {
		goto bm
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = i8
	if i8 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bm:
	am = m.Env.PyNumber_Add(m, t, bE)
	a = m.M
	if am == 0 {
		fW = 0
		j5 = bE
		j6 = G
		j7 = fW
		j8 = fW
		j9 = 2465
		ka = t
		kb = fW
		goto bh
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < i9 {
		goto bn
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = ja
	if ja != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bn:
	q1 = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[72])))
	q2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jc = *(*int32)(unsafe.Add(a, uint32(q2)+72))
	if jc == 0 {
		goto dw
	}
	q3 = m.T0[jc].(func(*base.Module, int32, int32) int32)(m, l0, jb)
	a = m.M
	H = q3
dx:
	jd = 2466
	if H != 0 {
		goto dy
	}
	je = 0
	bH = G
	bI = je
	bJ = jd
	bK = je
	bL = am
	bM = t
	goto e
dw:
	q4 = m.Env.PyObject_GetAttr(m, l0, jb)
	a = m.M
	H = q4
	goto dx
dy:
	jf = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jf {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = jf + 1
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	q5 = m.G1
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	jg = 0
	u = m.Env.PyObject_VectorcallMethod(m, q6, b+64, int32(-2147483646), jg)
	a = m.M
	jh = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jh {
		goto ac
	}
	fX = jh + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fX
	if fX != 0 {
		jj = fX
		goto dA
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	ji = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ji {
		goto ac
	}
	jj = ji
dA:
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = jk
	if jk != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ac:
	if u == 0 {
		kj = G
		kk = jg
		kl = jd
		km = am
		kn = t
		goto bf
	}
	cE = *(*int32)(unsafe.Add(a, uint32(u)))
	if cE < 1073741824 {
		goto dB
	}
	q7 = m.G5
	if u == q7 {
		goto Z
	}
	dS = 0
	jm = dS
	jn = dS
	jo = dS
	jp = dS
dC:
	T = b
	U = jm
	V = G
	W = jn
	X = u
	Y = jo
	Z = jp
	aa = e
	ab = 0
	ac = u
	ad = am
	ae = t
	af = l1
	ag = i
	goto b
dB:
	*(*int32)(unsafe.Add(a, uint32(u))) = cE + 1
	if cE == 1073741823 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cE
	if cE != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	q8 = m.G5
	if u == q8 {
		goto Z
	}
dD:
	fY = 0
	jl = *(*int32)(unsafe.Add(a, uint32(u)))
	if jl < 1073741824 {
		cL = fY
		cM = G
		cN = jl
		bN = u
		cO = fY
		cP = u
		cQ = am
		cR = t
		cS = l1
		cT = i
		goto k
	}
	fZ = 0
	jm = fY
	jn = fZ
	jo = fZ
	jp = fZ
	goto dC
bo:
	q9 = m.G5
	if u == q9 {
		goto Z
	}
	goto dD
ds:
	re = m.Env.PyObject_GetItem(m, l1, jr)
	a = m.M
	aI = re
	goto dt
dn:
	jz = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < jz {
		goto bp
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = jA
	if jA != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bp:
	rj = m.G5
	if jy == 0 {
		dZ = rj
		d0 = 0
		goto x
	}
	jB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	rk = m.G16
	rl = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[112])))
	if jB == rk {
		goto dE
	}
	rm = m.G35
	if jB != rm {
		goto dF
	}
dE:
	rn = Fn5686(m, l1, jC)
	a = m.M
	h = rn
dG:
	rp = m.G5
	jD = 0
	if h != 0 {
		goto dH
	}
	jE = 0
	jU = jD
	jV = 2470
	jW = jE
	jX = jE
	jY = rp
	goto bj
dF:
	ro = m.Env.PyObject_GetItem(m, l1, jC)
	a = m.M
	h = ro
	goto dG
dH:
	rq = m.G5
	jF = *(*int32)(unsafe.Add(a, uint32(rq)))
	if 1073741823 < jF {
		goto bq
	}
	rr = m.G5
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(rr))) = jG
	if jG != 0 {
		goto bq
	}
	rs = m.G5
	m.Env.X_Py_Dealloc(m, rs)
	a = m.M
bq:
	rt = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[72])))
	ru = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jI = *(*int32)(unsafe.Add(a, uint32(ru)+72))
	if jI == 0 {
		goto dI
	}
	rv = m.T0[jI].(func(*base.Module, int32, int32) int32)(m, l0, jH)
	a = m.M
	I = rv
dJ:
	jJ = 2471
	if I != 0 {
		goto dK
	}
	dU = jD
	dV = jJ
	dW = 0
	dX = h
	goto y
dI:
	rw = m.Env.PyObject_GetAttr(m, l0, jH)
	a = m.M
	I = rw
	goto dJ
dK:
	jK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < jK {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = jK + 1
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	rx = m.G1
	ry = *(*int32)(unsafe.Add(a, uint32(rx)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	jL = 0
	f = m.Env.PyObject_VectorcallMethod(m, ry, b+64, int32(-2147483646), jL)
	a = m.M
	jM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < jM {
		goto ad
	}
	f1 = jM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = f1
	if f1 != 0 {
		jO = f1
		goto dM
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	jN = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < jN {
		goto ad
	}
	jO = jN
dM:
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = jP
	if jP != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ad:
	if f == 0 {
		dU = 0
		dV = jJ
		dW = jL
		dX = h
		goto y
	}
	cF = *(*int32)(unsafe.Add(a, uint32(f)))
	if cF < 1073741824 {
		goto dN
	}
	jQ = m.G5
	if f == jQ {
		dZ = h
		d0 = jQ
		goto x
	}
br:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	rz = m.G1
	rA = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[109])))
	z = m.Env.PyObject_VectorcallMethod(m, rA, b+64, int32(-2147483647), dT)
	a = m.M
	Fn5650(m, f)
	a = m.M
	if z != 0 {
		goto dk
	}
	dU = f
	dV = 2472
	dW = dT
	dX = h
	goto y
dN:
	*(*int32)(unsafe.Add(a, uint32(f))) = cF + 1
	if cF == 1073741823 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cF
	if cF != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	jR = m.G5
	if f == jR {
		dZ = h
		d0 = jR
		goto x
	}
dO:
	jT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < jT {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = jT + 1
	goto br
bs:
	jS = m.G5
	if f == jS {
		dZ = h
		d0 = jS
		goto x
	}
	goto dO
dl:
	rB = m.G5
	if bF != rB {
		ax = bF
		goto dP
	}
	rC = m.G1
	rD = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[110])))
	ax = rD
dP:
	j1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < j1 {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = j1 + 1
dQ:
	j2 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < j2 {
		goto bt
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = j3
	if j3 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bt:
	rE = m.G1
	rF = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[111])))
	bG = m.Env.PyUnicode_Concat(m, rF, ax)
	a = m.M
	if bG != 0 {
		goto di
	}
	j4 = 0
	j5 = ax
	j6 = z
	j7 = j4
	j8 = f
	j9 = 2473
	ka = h
	kb = j4
	goto bh
dj:
	ke = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ke {
		goto bu
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = kf
	if kf != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bu:
	rG = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[72])))
	rH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kh = *(*int32)(unsafe.Add(a, uint32(rH)+72))
	if kh == 0 {
		goto dR
	}
	rI = m.T0[kh].(func(*base.Module, int32, int32) int32)(m, l0, kg)
	a = m.M
	J = rI
dS:
	ki = 2474
	if J != 0 {
		goto de
	}
	kj = z
	kk = f
	kl = ki
	km = P
	kn = h
	goto bf
dR:
	rJ = m.Env.PyObject_GetAttr(m, l0, kg)
	a = m.M
	J = rJ
	goto dS
ab:
	kw = 0
	rP = m.G1
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[103])))
	rR = m.Env.PyObject_SetItem(m, z, rQ, P)
	a = m.M
	kx = m.G5
	if rR < kw {
		goto dT
	}
	ay = z
	aJ = kx
	aK = P
	aL = h
	aM = f
	goto Y
dh:
	*(*int32)(unsafe.Add(a, uint32(l))) = cI + 1
	if cI == 1073741823 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cI
	if cI != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	rN = m.G5
	if l == rN {
		goto ab
	}
dU:
	ku = 0
	kv = *(*int32)(unsafe.Add(a, uint32(l)))
	if kv < 1073741824 {
		cL = ku
		cM = z
		cN = kv
		bN = l
		cO = f
		cP = l
		cQ = P
		cR = h
		cS = l1
		cT = i
		goto k
	}
	f3 = 0
	T = b
	U = ku
	V = z
	W = f3
	X = l
	Y = f3
	Z = f3
	aa = e
	ab = f
	ac = l
	ad = P
	ae = h
	af = l1
	ag = i
	goto b
bv:
	rO = m.G5
	if l == rO {
		goto ab
	}
	goto dU
dT:
	ga = z
	gb = 0
	gc = kw
	gd = f
	ge = 2476
	gf = kx
	gg = P
	gh = h
	goto X
dd:
	bH = G
	bI = kz
	bJ = 2468
	bK = kA
	bL = am
	bM = t
	goto e
da:
	r0 = m.Env.PyObject_GetAttr(m, az, kC)
	a = m.M
	an = r0
	goto db
dc:
	kE = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < kE {
		goto bw
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = kF
	if kF != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bw:
	r1 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	r2 = m.G12
	if r1 == r2 {
		goto dV
	}
	f7 = 0
	kK = b + 68
	cJ = an
	kL = -2147483646
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f7
	aN = Fn5687(m, cJ, kK, kL)
	a = m.M
	Fn5650(m, f7)
	a = m.M
	kM = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < kM {
		goto bx
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = kN
	if kN != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
bx:
	if aN != 0 {
		goto dX
	}
	kU = 0
	goto be
dV:
	f5 = *(*int32)(unsafe.Add(a, uint32(an)+8))
	f6 = *(*int32)(unsafe.Add(a, uint32(an)+12))
	kG = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < kG {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(f6))) = kG + 1
dY:
	kH = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < kH {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(f5))) = kH + 1
dZ:
	kI = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < kI {
		goto by
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = kJ
	if kJ != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
by:
	f7 = f6
	kK = b + 64
	cJ = f5
	kL = 3
	goto dW
dX:
	r3 = m.G5
	if aN == r3 {
		goto d0
	}
	kO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741824 <= kO {
		goto d1
	}
	kR = aN
	kS = kO
	kT = aN
d2:
	cL = kR
	cM = ay
	cN = kS
	bN = kT
	cO = aM
	cP = aJ
	cQ = aK
	cR = aL
	cS = l1
	cT = i
	goto k
d0:
	kP = *(*int32)(unsafe.Add(a, uint32(l1)))
	kQ = m.G5
	if 1073741824 <= kP {
		goto d3
	}
	kR = kQ
	kS = kP
	kT = l1
	goto d2
d1:
	f8 = 0
	T = b
	U = aN
	V = ay
	W = f8
	X = aN
	Y = f8
	Z = f8
	aa = e
	ab = aM
	ac = aJ
	ad = aK
	ae = aL
	af = l1
	ag = i
	goto b
d3:
	f9 = 0
	T = b
	U = kQ
	V = ay
	W = f9
	X = l1
	Y = f9
	Z = f9
	aa = e
	ab = aM
	ac = aJ
	ad = aK
	ae = aL
	af = l1
	ag = i
	goto b
z:
	k = l1
	at = et
	N = 0
ae:
	if c1 != 0 {
		goto d4
	}
	tG = *(*int32)(unsafe.Add(a, uint32(y)+4))
	tH = m.G14
	nO = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if tG != tH {
		goto d5
	}
	if nO <= at {
		goto A
	}
	tI = *(*int32)(unsafe.Add(a, uint32(y)+12))
	gI = *(*int32)(unsafe.Add(a, uint32(tI+at<<2)))
	nP = *(*int32)(unsafe.Add(a, uint32(gI)))
	if nP < 1073741824 {
		nR = nP
		gK = gI
		goto bz
	}
	gL = gI
bA:
	ev = at + 1
	bV = gL
d6:
	if N == 0 {
		goto af
	}
	oc = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < oc {
		goto af
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = od
	if od != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
af:
	oe = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < oe {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = oe + 1
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	tX = m.G1
	tY = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	ew = m.Env.PyObject_VectorcallMethod(m, tY, b+52, int32(-2147483645), int32(0))
	a = m.M
	of = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < of {
		goto bB
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = og
	if og != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
bB:
	if ew != 0 {
		goto d8
	}
	aG = 0
	b2 = aG
	b3 = k
	b4 = aG
	b5 = b
	b6 = y
	b7 = bV
	b8 = aG
	b9 = e
	ca = aG
	cb = 2440
	cc = aG
	cd = aG
	ce = o
	cf = n
	cg = aG
	ch = aG
	goto i
bC:
	if 1073741823 < gH {
		et = eq
		y = er
		c1 = es
		goto z
	}
	nN = gH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = nN
	if nN != 0 {
		et = eq
		y = er
		c1 = es
		goto z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	et = eq
	y = er
	c1 = es
	goto z
d9:
	tE = *(*int32)(unsafe.Add(a, uint32(ep)+4))
	nM = *(*int32)(unsafe.Add(a, uint32(tE)+112))
	if nM != 0 {
		goto ea
	}
	aE = 0
	os = aE
	ot = ep
	ou = l1
	ov = nG
	ow = aE
	ox = nF
	oy = aE
	oz = aE
	oA = aE
	oB = aE
	oC = o
	oD = n
	oE = x
	oF = aE
	oG = aE
	goto aG
bD:
	gG = 0
	oj = l1
	ok = nH
	ol = gG
	om = nK
	on = gG
	oo = gG
	op = nJ
	oq = nI
	or = nL
	goto aH
ck:
	r7 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if r7 != e {
		n = lh
		o = 0
		goto a
	}
	li = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < li {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = li + 1
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l2
	r8 = m.G1
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l0
	lj = 0
	A = m.Env.PyObject_VectorcallMethod(m, r9, b+64, int32(-2147483646), lj)
	a = m.M
	lk = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < lk {
		goto bE
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ll
	if ll != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
bE:
	if A == 0 {
		dN = lj
		dO = 2421
		goto g
	}
	lm = *(*int32)(unsafe.Add(a, uint32(A)+4))
	sa = m.G14
	if lm == sa {
		goto ec
	}
	sb = m.G13
	if lm != sb {
		goto ed
	}
ec:
	ln = *(*int32)(unsafe.Add(a, uint32(A)))
	if ln <= 1073741823 {
		goto ee
	}
	d8 = 0
	cU = 0
	g = A
ag:
	lv = b + 56
	lw = 0
	ap = d8
	c = lw
	d = lw
ah:
	if cU != 0 {
		goto ef
	}
	se = *(*int32)(unsafe.Add(a, uint32(g)+4))
	sf = m.G14
	lx = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if se != sf {
		goto eg
	}
	if lx <= ap {
		goto B
	}
	sg = *(*int32)(unsafe.Add(a, uint32(g)+12))
	gk = *(*int32)(unsafe.Add(a, uint32(sg+ap<<2)))
	ly = *(*int32)(unsafe.Add(a, uint32(gk)))
	if ly < 1073741824 {
		lA = ly
		gm = gk
		goto bF
	}
	gn = gk
bG:
	j = gn
	ed = ap + 1
eh:
	mk = *(*int32)(unsafe.Add(a, uint32(j)+4))
	sL = m.G13
	if mk == sL {
		goto ei
	}
	sM = m.G14
	if mk != sM {
		goto ej
	}
	ml = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ml != 2 {
		cV = ml
		goto bH
	}
	mm = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(mm)))
	mn = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < mn {
		mo = mm
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(ee))) = mn + 1
	sN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	mo = sN
ek:
	gu = *(*int32)(unsafe.Add(a, uint32(mo)+4))
	mp = *(*int32)(unsafe.Add(a, uint32(gu)))
	if mp <= 1073741823 {
		mw = mp
		mx = ee
		gx = gu
		goto bI
	}
	cW = ee
	cX = gu
bJ:
	my = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < my {
		v = cW
		C = cX
		goto C
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = mz
	if mz == 0 {
		mF = j
		mG = cW
		mH = cX
		goto bK
	}
	v = cW
	C = cX
C:
	if d == 0 {
		goto ai
	}
	mI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < mI {
		goto ai
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = mJ
	if mJ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ai:
	if c == 0 {
		goto aj
	}
	mK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < mK {
		goto aj
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = mL
	if mL != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aj:
	mM = m.G1
	sY = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[65])))
	gz = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[114])))
	sZ = *(*int32)(unsafe.Add(a, uint32(gz)+12))
	cZ = m.Env.X_PyDict_GetItem_KnownHash(m, sY, gz, sZ)
	a = m.M
	if cZ == 0 {
		goto el
	}
	mN = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < mN {
		ar = cZ
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = mN + 1
	ar = cZ
bL:
	s3 = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[115])))
	s4 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	mR = *(*int32)(unsafe.Add(a, uint32(s4)+72))
	if mR == 0 {
		goto em
	}
	s5 = m.T0[mR].(func(*base.Module, int32, int32) int32)(m, ar, mQ)
	a = m.M
	w = s5
en:
	if w != 0 {
		goto eo
	}
	eg = 0
	eJ = eg
	eK = eg
	eL = ar
	eM = eg
	eN = 2422
	eO = eg
	goto q
bM:
	if 1073741823 < gj {
		d8 = d5
		cU = d6
		g = d7
		goto ag
	}
	lu = gj + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = lu
	if lu != 0 {
		d8 = d5
		cU = d6
		g = d7
		goto ag
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	d8 = d5
	cU = d6
	g = d7
	goto ag
ed:
	lq = 2421
	lr = 0
	d4 = m.Env.PyObject_GetIter(m, A)
	a = m.M
	if d4 != 0 {
		goto ep
	}
	ls = 0
	eP = A
	eQ = ls
	eR = lr
	eS = lq
	eT = ls
	goto p
ee:
	lo = ln + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = lo
	lp = 0
	gj = lo
	d5 = lp
	d6 = lp
	d7 = A
	goto bM
ep:
	sc = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	lt = *(*int32)(unsafe.Add(a, uint32(sc)+112))
	if lt == 0 {
		eP = A
		eQ = 0
		eR = lr
		eS = lq
		eT = d4
		goto p
	}
	sd = *(*int32)(unsafe.Add(a, uint32(A)))
	gj = sd
	d5 = -1
	d6 = lt
	d7 = d4
	goto bM
B:
	lD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < lD {
		goto bN
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = lE
	if lE != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bN:
	sk = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(sk)+uint32(_consts[116])))
	sl = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	lG = *(*int32)(unsafe.Add(a, uint32(sl)+72))
	if lG == 0 {
		goto eq
	}
	sm = m.T0[lG].(func(*base.Module, int32, int32) int32)(m, l2, lF)
	a = m.M
	K = sm
er:
	gp = 0
	gq = 2432
	if K == gp {
		bW = c
		bX = d
		bY = gp
		bZ = gq
		goto f
	}
	so = m.G18
	if K == so {
		goto bO
	}
	sp = m.G17
	if K == sp {
		goto bO
	}
	sq = m.G5
	if K != sq {
		goto es
	}
bO:
	sr = m.G18
	lJ = base.B2i32(K == sr)
et:
	lK = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < lK {
		goto bP
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = lL
	if lL != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bP:
	if lJ == 0 {
		n = c
		o = d
		goto a
	}
	ss = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(ss)+uint32(_consts[68])))
	st = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lN = *(*int32)(unsafe.Add(a, uint32(st)+72))
	if lN == 0 {
		goto eu
	}
	su = m.T0[lN].(func(*base.Module, int32, int32) int32)(m, l0, lM)
	a = m.M
	L = su
ev:
	if L == 0 {
		bW = c
		bX = d
		bY = gp
		bZ = gq
		goto f
	}
	lO = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < lO {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = lO + 1
ew:
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ea
	sw = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	bO = m.Env.PyObject_VectorcallMethod(m, sx, b+52, int32(-2147483647), ea)
	a = m.M
	lP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < lP {
		goto ak
	}
	gr = lP + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gr
	if gr != 0 {
		lR = gr
		goto ex
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	lQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < lQ {
		goto ak
	}
	lR = lQ
ex:
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = lS
	if lS != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ak:
	if bO == 0 {
		bW = c
		bX = d
		bY = ea
		bZ = gq
		goto f
	}
	lT = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < lT {
		goto bQ
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = lU
	if lU != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	sy = m.G5
	if bO == sy {
		goto bR
	}
	n = c
	o = d
	goto a
ef:
	lB = m.T0[cU].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if lB != 0 {
		j = lB
		ed = ap
		goto eh
	}
	lC = m.Env.PyErr_Occurred(m)
	a = m.M
	if lC == 0 {
		goto B
	}
	sh = m.G25
	si = *(*int32)(unsafe.Add(a, uint32(sh)))
	sj = Fn5724(m, lC, si)
	a = m.M
	if sj != 0 {
		goto ey
	}
	nH = 0
	nI = c
	nJ = d
	nK = 2421
	nL = g
	goto bD
bF:
	*(*int32)(unsafe.Add(a, uint32(gm))) = lA + 1
	gn = gm
	goto bG
eg:
	if lx <= ap {
		goto B
	}
	gl = *(*int32)(unsafe.Add(a, uint32(g+16+ap<<2)))
	lz = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < lz {
		gn = gl
		goto bG
	}
	lA = lz
	gm = gl
	goto bF
ey:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
eq:
	sn = m.Env.PyObject_GetAttr(m, l2, lF)
	a = m.M
	K = sn
	goto er
es:
	lH = 0
	lI = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	if lH <= lI {
		lJ = lI
		goto et
	}
	d9 = 0
	de = d9
	df = d9
	dg = d9
	dh = c
	di = d
	dj = 2432
	dk = lH
	dl = K
	dm = d9
	goto j
eu:
	sv = m.Env.PyObject_GetAttr(m, l0, lM)
	a = m.M
	L = sv
	goto ev
bR:
	sA = m.G1
	sB = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[114])))
	aB = Fn5681(m, sB)
	a = m.M
	if aB != 0 {
		goto ez
	}
	bW = c
	bX = d
	bY = ea
	bZ = 2433
	goto f
bQ:
	sz = m.G5
	if bO != sz {
		n = c
		o = d
		goto a
	}
	goto bR
ez:
	sC = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[115])))
	sD = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	lW = *(*int32)(unsafe.Add(a, uint32(sD)+72))
	if lW == 0 {
		goto eA
	}
	sE = m.T0[lW].(func(*base.Module, int32, int32) int32)(m, aB, lV)
	a = m.M
	R = sE
eB:
	lX = 2433
	if R != 0 {
		goto eC
	}
	eP = aB
	eQ = c
	eR = d
	eS = lX
	eT = 0
	goto p
eA:
	sF = m.Env.PyObject_GetAttr(m, aB, lV)
	a = m.M
	R = sF
	goto eB
eC:
	lY = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < lY {
		goto bS
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = lZ
	if lZ != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bS:
	sG = m.G1
	sH = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[117])))
	bP = Fn5681(m, sH)
	a = m.M
	if bP == 0 {
		aq = 0
		aV = aq
		aW = l1
		aX = aq
		aY = b
		aZ = R
		a0 = aq
		a1 = aq
		a2 = e
		a3 = aq
		a4 = 2436
		a5 = aq
		a6 = aq
		a7 = d
		a8 = c
		a9 = aq
		ba = aq
		goto h
	}
	sI = *(*int32)(unsafe.Add(a, uint32(R)+4))
	sJ = m.G12
	if sI == sJ {
		goto eD
	}
	eb = 0
	bQ = R
	l8 = -2147483647
	l9 = lv
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bP
	ma = m.G1
	sK = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = sK
	aP = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[119])))
	if aP == 0 {
		goto eF
	}
	mb = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < mb {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = mb + 1
eG:
	ec = m.Env.PyObject_Vectorcall(m, bQ, l9, l8, aP)
	a = m.M
	Fn5650(m, eb)
	a = m.M
	mc = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < mc {
		goto bT
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = md
	if md != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
bT:
	me = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < me {
		goto bU
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = mf
	if mf != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bU:
	mg = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < mg {
		goto bV
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = mh
	if mh != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
bV:
	if ec != 0 {
		goto eH
	}
	bW = c
	bX = d
	bY = 0
	bZ = 2433
	goto f
eD:
	gs = *(*int32)(unsafe.Add(a, uint32(R)+8))
	gt = *(*int32)(unsafe.Add(a, uint32(R)+12))
	l4 = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < l4 {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(gt))) = l4 + 1
eI:
	l5 = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < l5 {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(gs))) = l5 + 1
eJ:
	l6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < l6 {
		goto bW
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = l7
	if l7 != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bW:
	eb = gt
	bQ = gs
	l8 = 2
	l9 = b + 52
	goto eE
eF:
	eU = eb
	eV = bQ
	b1 = bP
	eW = c
	eX = d
	eY = lX
	eZ = 0
	goto o
eH:
	mi = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < mi {
		n = c
		o = d
		goto a
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = mj
	if mj != 0 {
		n = c
		o = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
	n = c
	o = d
	goto a
bK:
	m.Env.X_Py_Dealloc(m, mF)
	a = m.M
	v = mG
	C = mH
	goto C
eK:
	mA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < mA {
		goto bX
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = mB
	if mB != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bX:
	sV = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(sV)+112))
	aC = m.T0[gy].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if aC != 0 {
		goto eL
	}
	oN = 0
	goto ay
bY:
	eP = j
	eQ = c
	eR = d
	eS = 2421
	eT = g
	goto p
ej:
	B = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if B != 0 {
		goto eK
	}
	goto bY
bI:
	*(*int32)(unsafe.Add(a, uint32(gx))) = mw + 1
	cW = mx
	cX = gx
	goto bJ
eM:
	ef = *(*int32)(unsafe.Add(a, uint32(j)+16))
	mu = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < mu {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = mu + 1
eN:
	gw = *(*int32)(unsafe.Add(a, uint32(j)+20))
	mv = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741824 <= mv {
		cW = ef
		cX = gw
		goto bJ
	}
	mw = mv
	mx = ef
	gx = gw
	goto bI
bH:
	if cV < 3 {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	sO = m.G1
	sP = m.G9
	sQ = *(*int32)(unsafe.Add(a, uint32(sP)))
	sR = m.Env.PyErr_Format(m, sQ, sO+124945, b)
	a = m.M
	goto bY
ei:
	mq = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if mq == 2 {
		goto eM
	}
	cV = mq
	goto bH
eO:
	gv = 0
	mr = 2421
	if !(gv <= cV) {
		eU = gv
		eV = 0
		b1 = j
		eW = c
		eX = d
		eY = mr
		eZ = g
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cV
	ms = m.G1
	if cV == 1 {
		goto eP
	}
	mt = 27635
eQ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ms + mt
	sS = m.G9
	sT = *(*int32)(unsafe.Add(a, uint32(sS)))
	sU = m.Env.PyErr_Format(m, sT, ms+53039, b+16)
	a = m.M
	eU = gv
	eV = 0
	b1 = j
	eW = c
	eX = d
	eY = mr
	eZ = g
	goto o
eP:
	mt = 125320
	goto eQ
eL:
	cY = m.T0[gy].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if cY == 0 {
		oN = 1
		goto ay
	}
	mC = 0
	sW = m.T0[gy].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	sX = Fn5922(m, sW, 2)
	a = m.M
	if !(mC <= sX) {
		c6 = B
		c7 = 0
		c8 = aC
		c9 = mC
		da = c
		db = d
		dc = 2421
		dd = cY
		goto T
	}
	mD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < mD {
		v = aC
		C = cY
		goto C
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = mE
	if mE != 0 {
		v = aC
		C = cY
		goto C
	}
	mF = B
	mG = aC
	mH = cY
	goto bK
el:
	mO = m.Env.PyErr_Occurred(m)
	a = m.M
	if mO == 0 {
		goto eR
	}
	s0 = m.G22
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)))
	s2 = m.Env.PyErr_GivenExceptionMatches(m, mO, s1)
	a = m.M
	if s2 == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eR:
	mP = Fn5703(m, gz)
	a = m.M
	if mP == 0 {
		goto aA
	}
	ar = mP
	goto bL
em:
	s6 = m.Env.PyObject_GetAttr(m, ar, mQ)
	a = m.M
	w = s6
	goto en
eo:
	mS = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < mS {
		goto bZ
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = mT
	if mT != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bZ:
	s7 = m.G1
	mU = 0
	eh = m.Env.PyObject_Repr(m, v)
	a = m.M
	if eh == mU {
		goto aC
	}
	s8 = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[120])))
	s9 = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	ta = m.G27
	if s9 == ta {
		S = eh
		goto eS
	}
	mV = Fn6024(m, eh, s8)
	a = m.M
	if mV == 0 {
		goto aC
	}
	S = mV
eS:
	tb = m.G1
	ei = 0
	mW = 2423
	ej = m.Env.PyObject_Repr(m, C)
	a = m.M
	if ej == ei {
		goto aD
	}
	tc = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[120])))
	td = *(*int32)(unsafe.Add(a, uint32(ej)+4))
	te = m.G27
	if td == te {
		as = ej
		goto eT
	}
	mX = Fn6024(m, ej, tc)
	a = m.M
	if mX == 0 {
		goto aD
	}
	as = mX
eT:
	tf = m.G1
	ek = m.Env.PyObject_Repr(m, v)
	a = m.M
	if ek == 0 {
		goto aE
	}
	tg = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[120])))
	th = *(*int32)(unsafe.Add(a, uint32(ek)+4))
	ti = m.G27
	if th == ti {
		aD = ek
		goto eU
	}
	mY = Fn6024(m, ek, tg)
	a = m.M
	if mY == 0 {
		goto aE
	}
	aD = mY
eU:
	el = m.G1
	tj = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = tj
	tk = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = tk
	tl = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = tl
	tm = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = tm
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	mZ = *(*int32)(unsafe.Add(a, uint32(S)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = as
	m0 = *(*int32)(unsafe.Add(a, uint32(as)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	em = 7
	tn = *(*int32)(unsafe.Add(a, uint32(S)+8))
	to = *(*int32)(unsafe.Add(a, uint32(as)+8))
	tp = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	gA = 25
	gB = 31
	gC = 2
	m1 = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	aQ = Fn5912(m, b+64, em, tn+to+tp+402, m0<<(uint(gA)%32)>>(uint(gB)%32)+int32(uint32(m0)>>(uint(gC)%32))&em|(mZ<<(uint(gA)%32)>>(uint(gB)%32)+int32(uint32(mZ)>>(uint(gC)%32))&em)|(m1<<(uint(gA)%32)>>(uint(gB)%32)+int32(uint32(m1)>>(uint(gC)%32))&em))
	a = m.M
	if aQ == 0 {
		eJ = w
		eK = as
		eL = S
		eM = aD
		eN = mW
		eO = ei
		goto q
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < m2 {
		goto b0
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = m3
	if m3 != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
b0:
	m4 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < m4 {
		goto b1
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = m5
	if m5 != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
b1:
	m6 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < m6 {
		goto b2
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = m7
	if m7 != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
b2:
	m8 = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[65])))
	gD = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[117])))
	tr = *(*int32)(unsafe.Add(a, uint32(gD)+12))
	c0 = m.Env.X_PyDict_GetItem_KnownHash(m, tq, gD, tr)
	a = m.M
	if c0 == 0 {
		goto eV
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < m9 {
		aR = c0
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = m9 + 1
	aR = c0
b3:
	tv = *(*int32)(unsafe.Add(a, uint32(w)+4))
	tw = m.G12
	if tv == tw {
		goto eW
	}
	bR = w
	ng = -2147483647
	nh = lv
	aS = 0
eX:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aS
	tx = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[119])))
	if aT == 0 {
		nt = bR
		nu = aR
		nv = aQ
		nw = aS
		goto eY
	}
	ni = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ni {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = ni + 1
eZ:
	en = m.Env.PyObject_Vectorcall(m, bR, nh, ng, aT)
	a = m.M
	if aS == 0 {
		goto al
	}
	nj = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < nj {
		goto al
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = nk
	if nk != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
al:
	nl = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < nl {
		goto b4
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = nm
	if nm != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
b4:
	nn = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < nn {
		goto b5
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = no
	if no != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
b5:
	np = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < np {
		goto b6
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = nq
	if nq != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
b6:
	nr = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < nr {
		goto b7
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = ns
	if ns != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
b7:
	if en != 0 {
		goto e0
	}
	eo = 0
	nt = eo
	nu = eo
	nv = eo
	nw = eo
eY:
	dn = nt
	do = 0
	dp = nu
	dq = 2422
	dr = nv
	ds = v
	dt = C
	du = g
	dv = nw
	goto n
eV:
	na = m.Env.PyErr_Occurred(m)
	a = m.M
	if na == 0 {
		goto e1
	}
	ts = m.G22
	tt = *(*int32)(unsafe.Add(a, uint32(ts)))
	tu = m.Env.PyErr_GivenExceptionMatches(m, na, tt)
	a = m.M
	if tu == 0 {
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
e1:
	nb = Fn5703(m, gD)
	a = m.M
	if nb == 0 {
		goto aF
	}
	aR = nb
	goto b3
eW:
	gE = *(*int32)(unsafe.Add(a, uint32(w)+8))
	gF = *(*int32)(unsafe.Add(a, uint32(w)+12))
	nc = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < nc {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(gF))) = nc + 1
e2:
	nd = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < nd {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(gE))) = nd + 1
e3:
	ne = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ne {
		goto b8
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = nf
	if nf != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
b8:
	bR = gE
	ng = 2
	nh = b + 52
	aS = gF
	goto eX
e0:
	nx = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < nx {
		ap = ed
		c = C
		d = v
		goto ah
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = ny
	if ny != 0 {
		ap = ed
		c = C
		d = v
		goto ah
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
	ap = ed
	c = C
	d = v
	goto ah
cl:
	tB = m.Env.PyObject_GetAttr(m, l2, nz)
	a = m.M
	x = tB
	goto cm
cn:
	nB = *(*int32)(unsafe.Add(a, uint32(x)+4))
	tC = m.G14
	if nB == tC {
		goto e4
	}
	tD = m.G13
	if nB != tD {
		goto e5
	}
e4:
	nC = *(*int32)(unsafe.Add(a, uint32(x)))
	if nC <= 1073741823 {
		goto e6
	}
	et = 0
	y = x
	c1 = 0
	goto z
e5:
	nF = 2439
	nG = 0
	ep = m.Env.PyObject_GetIter(m, x)
	a = m.M
	if ep != 0 {
		goto d9
	}
	nH = nG
	nI = n
	nJ = o
	nK = nF
	nL = x
	goto bD
e6:
	nD = nC + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = nD
	nE = 0
	eq = nE
	er = x
	gH = nD
	es = nE
	goto bC
ea:
	tF = *(*int32)(unsafe.Add(a, uint32(x)))
	eq = -1
	er = ep
	gH = tF
	es = nM
	goto bC
A:
	nU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < nU {
		goto b9
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = nV
	if nV != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
b9:
	tM = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[125])))
	tN = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	nX = *(*int32)(unsafe.Add(a, uint32(tN)+72))
	if nX == 0 {
		goto e7
	}
	tO = m.T0[nX].(func(*base.Module, int32, int32) int32)(m, l2, nW)
	a = m.M
	bS = tO
e8:
	if bS != 0 {
		goto e9
	}
	oa = 0
	ob = 2442
fa:
	c3 = 0
	bc = b
	bd = k
	be = N
	bf = n
	bg = o
	bh = e
	bi = oa
	bj = ob
	bk = c3
	bl = c3
	bm = c3
	bn = c3
	bo = c3
	goto c
d4:
	nS = m.T0[c1].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if nS != 0 {
		ev = at
		bV = nS
		goto d6
	}
	nT = m.Env.PyErr_Occurred(m)
	a = m.M
	if nT == 0 {
		goto A
	}
	tJ = m.G25
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)))
	tL = Fn5724(m, nT, tK)
	a = m.M
	if tL != 0 {
		goto fb
	}
	aF = 0
	aV = aF
	aW = k
	aX = aF
	aY = b
	aZ = y
	a0 = N
	a1 = aF
	a2 = e
	a3 = aF
	a4 = 2439
	a5 = aF
	a6 = aF
	a7 = o
	a8 = n
	a9 = aF
	ba = aF
	goto h
bz:
	*(*int32)(unsafe.Add(a, uint32(gK))) = nR + 1
	gL = gK
	goto bA
d5:
	if nO <= at {
		goto A
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(y+16+at<<2)))
	nQ = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < nQ {
		gL = gJ
		goto bA
	}
	nR = nQ
	gK = gJ
	goto bz
fb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
e7:
	tP = m.Env.PyObject_GetAttr(m, l2, nW)
	a = m.M
	bS = tP
	goto e8
e9:
	nY = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < nY {
		goto ca
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = nZ
	if nZ != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
ca:
	tQ = m.G5
	if bS != tQ {
		goto fc
	}
	aU = k
am:
	n9 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < n9 {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = n9 + 1
fd:
	c2 = 0
	hk = b
	hl = aU
	hm = N
	hn = aU
	ho = n
	hp = o
	hq = e
	hr = 0
	hs = c2
	ht = c2
	hu = c2
	hv = c2
	hw = c2
	goto co
fc:
	n0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < n0 {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = n0 + 1
fe:
	tR = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(tR)+uint32(_consts[125])))
	tS = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	n2 = *(*int32)(unsafe.Add(a, uint32(tS)+72))
	if n2 == 0 {
		goto ff
	}
	tT = m.T0[n2].(func(*base.Module, int32, int32) int32)(m, l2, n1)
	a = m.M
	bT = tT
fg:
	if bT != 0 {
		goto fh
	}
	bU = 0
	ex = k
	ey = N
	ez = bU
	eA = 2443
	eB = bU
	eC = bU
	eD = bU
	eE = bU
	eF = o
	eG = n
	eH = l0
	eI = bU
	goto r
ff:
	tU = m.Env.PyObject_GetAttr(m, l2, n1)
	a = m.M
	bT = tU
	goto fg
fh:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	tV = m.G1
	tW = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	eu = m.Env.PyObject_VectorcallMethod(m, tW, b+52, int32(-2147483645), int32(0))
	a = m.M
	n3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < n3 {
		goto cb
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = n4
	if n4 != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
cb:
	n5 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < n5 {
		goto cc
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = n6
	if n6 != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
cc:
	if eu == 0 {
		oa = 0
		ob = 2443
		goto fa
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n7 {
		aU = eu
		goto am
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = n8
	if n8 != 0 {
		aU = eu
		goto am
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	aU = eu
	goto am
d8:
	oh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < oh {
		k = ew
		at = ev
		N = bV
		goto ae
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = oi
	if oi != 0 {
		k = ew
		at = ev
		N = bV
		goto ae
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	k = ew
	at = ev
	N = bV
	goto ae
ct:
	oR = 125320
	goto cu
}
func Fn9341(m *base.Module, l0 int32) int32 {
	a := m.M
	var kp, p, kq, dh, kr, ks, kt, di, dj, bU, cc, dk, dl, dm, dn, do int32
	var dp, cd, ku, kv, kw, kx, ce, dq, cf, dr, ky, ds, cg, kz, dt, kA int32
	var du, dv, dw, dx, dy, dz, dA, ch, Y, bx, dB, dC, ci, kB, kC, aZ int32
	var bV, aD, kD, kE, dD, dE, kF, dF, dG, cj, by, kG, kH, ck, bW, cl int32
	var cm, bX, bY, cn, bZ, co, cp, kI, dH, dI, b0, kJ, b1, dJ, dK, kK int32
	var dL, dM, kL, aE, dN, kM, dO, kN, dP, kO, dQ, kP, dR, kQ, dS, kR int32
	var dT, dU, dV, cq, kS, kT, kU, dW, kV, kW, dX, bz, dY, dZ, d0, d1 int32
	var kX, kY, d2, kZ, k0, k1, k2, cr, k3, k4, k5, k6, cs, k7, k8, d3 int32
	var k9, la, ap, ct, lb, lc, ld, d4, le, aw, lf, aF, d5, lg, d6, a0 int32
	var d7, lh, li, lj, d8, d9, ea, eb, b2, lk, ll, lm, Q, b3, ec, ed int32
	var ee, ax, ef, a1, eg, ln, lo, lp, eh, ei, a2, ej, lq, lr, ls, ek int32
	var el, a3, em, lt, lu, lv, en, eo, a4, ep, lw, lx, ly, eq, er, es int32
	var et, cu, lz, lA, Z, cv, eu, ev, a5, ew, a6, ex, lB, lC, lD, ey int32
	var ez, a7, eA, lE, lF, lG, eB, eC, a8, eD, lH, lI, lJ, eE, eF, eG int32
	var eH, eI, lK, lL, aG, eJ, lM, eK, a9, eL, lN, lO, lP, eM, eN, eO int32
	var eP, eQ, lQ, lR, aH, eR, lS, eS, ba, eT, lT, lU, lV, eU, eV, eW int32
	var eX, cw, lW, lX, lY, lZ, cx, l1, l2, l3, l4, l5, l6, bb, cy, eY int32
	var K, eZ, e0, e1, L, cz, e2, e3, W, ay, cA, e4, l7, l8, R, cB int32
	var e5, l9, ma, e6, e7, ab, e8, e9, mb, mc, md, fa, fb, me, mf, mg int32
	var mh, mi, mj, fc, mk, ml, fd, fe, ff, fg, mm, mn, aI, mo, fh, fi int32
	var mp, mq, mr, fj, fk, fl, fm, fn, fo, fp, fq, ms, mt, bc, mu, mv int32
	var bd, cC, fr, fs, b4, ft, mw, mx, my, fu, fv, mz, mA, be, fw, N int32
	var fx, fy, fz, S, cD, fA, fB, aa, fC, b5, cE, fD, mB, mC, V, fE int32
	var mD, mE, fF, fG, X, fH, fI, mF, mG, mH, fJ, fK, mI, mJ, mK, fL int32
	var fM, mL, mM, mN, fN, fO, mO, mP, mQ, fP, fQ, mR, mS, mT, fR, fS int32
	var mU, mV, mW, cF, fT, mX, mY, mZ, bA, m0, m1, m2, m3, aq, m4, bB int32
	var m5, m6, m7, fU, m8, m9, fV, fW, fX, fY, na, nb, aJ, nc, fZ, f0 int32
	var nd, ne, nf, f1, f2, f3, f4, f5, f6, f7, f8, ng, nh, bf, O, f9 int32
	var ga, gb, gc, b6, w, gd, ge, gf, cG, y, cH, gg, ni, nj, q, cI int32
	var cJ, cK, cL, cM, gh, gi, nk, nl, gj, gk, ar, gl, gm, gn, nm, nn int32
	var no, np, nq, nr, gp, ns, nt, gq, gr, gs, gt, ac, gu, cN, gv, nu int32
	var nv, nw, cO, gw, nx, ny, nz, bC, nA, nB, nC, nD, as, nE, bD, nF int32
	var nG, nH, gx, nI, nJ, gy, gz, gA, gB, b7, ad, gC, gD, nK, nL, nM int32
	var cP, gE, nN, nO, nP, bE, nQ, nR, nS, nT, at, nU, bF, nV, nW, nX int32
	var gF, nY, nZ, gG, gH, gI, gJ, ae, gK, cQ, gL, n0, n1, n2, cR, gM int32
	var n3, n4, n5, bG, n6, n7, n8, n9, au, oa, bH, ob, oc, od, gN, oe int32
	var of, gO, gP, gQ, gR, gS, og, oh, aK, oi, gT, gU, oj, ok, ol, gV int32
	var gW, gX, gY, gZ, g0, g1, g2, om, on, aL, g3, cS, oo, op, bg, P int32
	var g4, g5, g6, g7, g8, t, g9, ha, hb, x, hc, cT, hd, oq, or, u int32
	var he, os, ot, hf, hg, av, v, hh, ou, ov, ow, ox, hi, oy, oz, oA int32
	var oB, hj, oC, oD, oE, oF, hk, oG, oH, oI, oJ, hl, oK, oL, oM, oN int32
	var hm, oO, oP, oQ, oR, cU, oS, oT, oU, oV, E, hn, aj, ho, oW, oX int32
	var oY, hp, hq, oZ, o0, o1, hr, hs, o2, o3, o4, ht, hu, o5, o6, o7 int32
	var hv, hw, o8, o9, pa, hx, hy, pb, pc, pd, hz, hA, pe, pf, pg, hB int32
	var hC, ph, pi, pj, hD, pk, pl, pm, bI, pn, po, pp, pq, ak, pr, hE int32
	var hF, hG, hH, hI, hJ, ps, pt, pu, hK, pv, pw, hL, hM, hN, hO, px int32
	var py, aM, hP, pz, hQ, hR, pA, pB, pC, hS, hT, hU, hV, hW, hX, hY int32
	var hZ, pD, pE, aN, h0, cV, pF, pG, bh, T, h1, h2, h3, h4, h5, z int32
	var h6, h7, h8, F, cW, h9, pH, pI, A, ia, pJ, pK, ib, ic, az, B int32
	var id, ie, pL, pM, pN, pO, ig, pP, pQ, pR, pS, ih, pT, pU, pV, pW int32
	var ii, pX, pY, pZ, p0, ij, p1, p2, p3, p4, cX, p5, p6, p7, p8, I int32
	var ik, aA, il, p9, qa, qb, im, in, qc, qd, qe, io, ip, qf, qg, qh int32
	var iq, ir, qi, qj, qk, is, it, ql, qm, qn, iu, iv, qo, qp, qq, iw int32
	var ix, qr, qs, qt, iy, qu, qv, qw, bJ, qx, qy, qz, qA, al, qB, iz int32
	var iA, iB, iC, iD, iE, qC, qD, qE, iF, qF, qG, iG, iH, iI, iJ, qH int32
	var qI, aO, iK, qJ, iL, iM, qK, qL, qM, iN, iO, iP, iQ, iR, iS, iT int32
	var iU, iV, iW, cY, qN, qO, qP, qQ, qR, qS, aP, iX, cZ, qT, qU, bi int32
	var U, iY, iZ, i0, i1, i2, C, i3, i4, G, c0, i5, qV, qW, D, i6 int32
	var i7, qX, qY, i8, i9, aQ, H, ja, qZ, q0, q1, q2, jb, q3, q4, q5 int32
	var q6, jc, q7, q8, q9, ra, jd, rb, rc, rd, re, c1, rf, rg, rh, ri int32
	var J, je, aB, jf, rj, rk, rl, jg, jh, rm, rn, ro, ji, jj, rp, rq int32
	var rr, jk, jl, rs, rt, ru, jm, jn, rv, rw, rx, jo, jp, ry, rz, rA int32
	var jq, rB, rC, rD, bK, rE, rF, rG, rH, am, rI, jr, js, jt, ju, jv int32
	var jw, rJ, rK, rL, jx, rM, rN, jy, jz, jA, jB, rO, rP, aR, jC, rQ int32
	var jD, jE, rR, rS, rT, jF, jG, jH, jI, jJ, jK, jL, jM, bj, jN, jO int32
	var rU, rV, rW, jP, jQ, jR, c2, c3, c4, aS, aT, aU, aV, jS, bk, bl int32
	var bm, bn, jT, aC, c5, c6, c7, c8, c9, af, ag, ah, ai, da, an, ao int32
	var b8, b9, ca, jU, jV, jW, jX, jY, jZ, j0, c, d, e, f, b, g int32
	var h, j1, j2, i, j, k, l, n, o, j3, j4, bL, bM, bN, bO, bP int32
	var bo, bp, bq, br, bs, j5, j6, bQ, bR, bS, bT, bt, bu, bv, bw, j7 int32
	var j8, aW, aX, aY, j9, ka, kb, kc, kd, db, dc, ke, kf, rX, rY, rZ int32
	var dd, de, kg, kh, ki, kj, r, s, r0, kk, r1, r2, df, kl, cb, r3 int32
	var km, kn, r4, r5, r6, r7, r8, r9, ko, dg int32
	var sa, sb int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = ky, mo, m4, nc, nE, nU, oa, oi, pr, pz, qB, qJ, rI, rQ
	kp = m.G0
	p = kp - 256
	m.G0 = p
	kq = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[127])))
	if dh == 0 {
		goto bb
	}
	if dh != l0 {
		goto bc
	}
	dg = 0
z:
	m.G0 = p + 256
	return dg
bb:
	di = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < di {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = di + 1
bd:
	dj = m.G1
	*(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[127]))) = l0
	bU = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[128]))) = bU
	cc = 0
	if bU != 0 {
		goto be
	}
	r = cc
	s = 1
c:
	r0 = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[127])))
	if kk == 0 {
		goto bf
	}
	r1 = m.G1
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[128])))
	if r^1|base.B2i32(r2 == 0) != 0 {
		cb = kk
		goto bg
	}
	df = m.G1
	Fn9355(m, df+49334, s, df+4187)
	a = m.M
	kl = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[127])))
	if kl == 0 {
		goto g
	}
	cb = kl
bg:
	r3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[127]))) = 0
	km = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < km {
		goto g
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = kn
	if kn != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
g:
	r8 = m.G1
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[127])))
	if r9 != 0 {
		goto bh
	}
	ko = -1
bi:
	dg = ko
	goto z
bc:
	kr = m.G1
	ks = m.G6
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	m.Env.PyErr_SetString(m, kt, kr+122747)
	a = m.M
	dg = -1
	goto z
be:
	dk = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < dk {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = dk + 1
bj:
	dl = m.G1
	dm = m.Env.PyImport_AddModuleRef(m, dl+19681)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[129]))) = dm
	if dm == 0 {
		r = cc
		s = 1
		goto c
	}
	dn = m.G1
	do = m.Env.PyImport_AddModuleRef(m, dn+63466)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[130]))) = do
	if do == 0 {
		r = cc
		s = 1
		goto c
	}
	dp = 0
	cd = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[127])))
	kv = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[129])))
	kw = m.Env.PyObject_SetAttrString(m, ku, cd+95811, kv)
	a = m.M
	if !(dp <= kw) {
		r = dp
		s = 1
		goto c
	}
	kx = m.G7
	ce = *(*int32)(unsafe.Add(a, uint32(kx)))
	if ce&-65536 == 51314688 {
		goto bk
	}
	dq = 16
	*(*int32)(unsafe.Add(a, uint32(p+32))) = int32(uint32(ce) >> 24)
	*(*int32)(unsafe.Add(a, uint32(p+36))) = int32(uint32(ce)>>(uint(dq)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = 64424509443
	cf = m.G1
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = cf + 49339
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = cf + 54375
	dr = p + 48
	ky = m.Env.PyOS_snprintf(m, dr, int32(200), cf+72655, p+dq)
	a = m.M
	ds = 1
	cg = 0
	kz = m.Env.PyErr_WarnEx(m, cg, dr, ds)
	a = m.M
	if kz < cg {
		r = cg
		s = ds
		goto c
	}
bk:
	dt = 0
	kA = m.G1
	du = m.Env.PyTuple_New(m, dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[131]))) = du
	if du == 0 {
		r = dt
		s = 1
		goto c
	}
	dv = 0
	dw = m.G1
	dx = m.Env.PyBytes_FromStringAndSize(m, dw+125320, dv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[132]))) = dx
	if dx == 0 {
		r = dv
		s = 1
		goto c
	}
	dy = 0
	dz = m.G1
	dA = m.Env.PyUnicode_FromStringAndSize(m, dz+125320, dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[133]))) = dA
	if dA == 0 {
		r = dy
		s = 1
		goto c
	}
	ch = 0
	Y = m.Env.PyBytes_FromStringAndSize(m, ch, int32(2181))
	a = m.M
	if Y == ch {
		r = ch
		s = 1
		goto c
	}
	bx = Y + 16
	dB = 0
	dC = dB
	ci = dB
bl:
	kB = m.G1
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(kB+654064+ci))))
	aZ = dC
	bV = kC | 65280
	aD = ci + 1
bm:
	if bV&1 == 0 {
		goto bn
	}
	kD = m.G1
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(kD+654064+aD))))
	*(*uint8)(unsafe.Add(a, uint32(bx+aZ))) = uint8(kE)
	dD = 1
	bX = aZ + dD
	bY = aD + dD
bo:
	if 2181 <= uint32(bX) {
		goto bp
	}
	if bV&512 == 0 {
		dC = bX
		ci = bY
		goto bl
	}
	aZ = bX
	bV = int32(uint32(bV) >> 1)
	aD = bY
	goto bm
bp:
	if bY != 1245 {
		goto bq
	}
	cn = 0
	bZ = cn
	co = cn
	cp = cn
br:
	kI = m.G1
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(kI+653632+bZ))))
	dI = 0
	b0 = m.Env.PyUnicode_DecodeUTF8(m, bx+co, dH, dI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = b0
	if b0 == dI {
		b1 = b0
		goto A
	}
	if uint32(cp) < 19 {
		b1 = b0
		goto A
	}
	m.Env.PyUnicode_InternInPlace(m, p+48)
	a = m.M
	kJ = *(*int32)(unsafe.Add(a, uint32(p)+48))
	b1 = kJ
A:
	if b1 != 0 {
		goto bs
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dJ {
		goto r
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dK
	if dK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
r:
	r = 0
	s = 1
	goto c
bn:
	dE = aD + 2
	kF = m.G1
	dF = kF + 654064 + aD
	dG = int32(*(*int8)(unsafe.Add(a, uint32(dF))))
	cj = dG & 255
	by = int32(*(*uint8)(unsafe.Add(a, uint32(dF+1))))
	if dG <= -1 {
		goto bt
	}
	ck = dE
	bW = by
	cl = cj
B:
	cm = bW + 3
	if cm == 0 {
		goto bu
	}
	base.MemoryCopy(m, bx+aZ, bx+(aZ-(cl+bW))+-3, cm)
bu:
	bX = cm + aZ
	bY = ck
	goto bo
bt:
	if !(base.I32_extend8_s(by) < 0) {
		ck = dE
		bW = by & 31
		cl = by<<2&384 + cj
		goto B
	}
	kG = m.G1
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(kG+654064+aD+2))))
	ck = aD + 3
	bW = kH
	cl = by<<7&16256 + cj
	goto B
C:
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	r = ki
	s = kj
	goto c
bq:
	rX = m.G1
	rY = m.G6
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)))
	m.Env.PyErr_SetString(m, rZ, rX+71636)
	a = m.M
	dd = 0
	de = 1
	kg = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < kg {
		r = dd
		s = de
		goto c
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = kh
	if kh != 0 {
		r = dd
		s = de
		goto c
	}
	ki = dd
	kj = de
	goto C
bv:
	kL = m.G1
	aE = bx + dL
	dN = m.Env.PyBytes_FromStringAndSize(m, aE, int32(33))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[134]))) = dN
	if dN == 0 {
		goto i
	}
	kM = m.G1
	dO = m.Env.PyBytes_FromStringAndSize(m, aE+33, int32(38))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[135]))) = dO
	if dO == 0 {
		goto i
	}
	kN = m.G1
	dP = m.Env.PyBytes_FromStringAndSize(m, aE+71, int32(43))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[136]))) = dP
	if dP == 0 {
		goto i
	}
	kO = m.G1
	dQ = m.Env.PyBytes_FromStringAndSize(m, aE+114, int32(35))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[137]))) = dQ
	if dQ == 0 {
		goto i
	}
	kP = m.G1
	dR = m.Env.PyBytes_FromStringAndSize(m, aE+149, int32(13))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[138]))) = dR
	if dR == 0 {
		goto i
	}
	kQ = m.G1
	dS = m.Env.PyBytes_FromStringAndSize(m, aE+162, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[139]))) = dS
	if dS == 0 {
		goto i
	}
	kR = m.G1
	dT = m.Env.PyBytes_FromStringAndSize(m, aE+174, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[140]))) = dT
	if dT == 0 {
		goto i
	}
	dU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dU {
		goto D
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dV
	if dV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
D:
	cq = 120
bw:
	kS = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(kS+1041876+cq)))
	kU = m.Env.PyObject_Hash(m, kT)
	a = m.M
	if kU == -1 {
		goto r
	}
	dW = cq + 4
	if dW != 576 {
		cq = dW
		goto bw
	}
	kV = m.Env.PyErr_Occurred(m)
	a = m.M
	if kV != 0 {
		goto f
	}
	kW = m.G8
	*(*int32)(unsafe.Add(a, uint32(p))) = kW
	dX = 1
	bz = m.Env.PyTuple_Pack(m, dX, p)
	a = m.M
	if bz == 0 {
		goto bx
	}
	dY = m.G1
	dZ = Fn9342(m, 0, dY+906736, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[141]))) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < d0 {
		d2 = dZ
		goto by
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = d1
	if d1 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
bz:
	kX = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[141])))
	d2 = kY
by:
	if d2 != 0 {
		goto E
	}
bx:
	kZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if kZ == 0 {
		goto E
	}
	r = 1
	s = dX
	goto c
bs:
	kK = m.G1
	*(*int32)(unsafe.Add(a, uint32(kK+1041876+bZ+120))) = b1
	dL = co + dH
	dM = cp + 1
	if dM != 107 {
		bZ = bZ + 4
		co = dL
		cp = dM
		goto br
	}
	goto bv
i:
	db = 0
	dc = 1
	ke = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ke {
		r = db
		s = dc
		goto c
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = kf
	if kf == 0 {
		ki = db
		kj = dc
		goto C
	}
	r = db
	s = dc
	goto c
f:
	kd = 1
	r = kd
	s = kd
	goto c
E:
	k0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k0 != 0 {
		goto f
	}
	k1 = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[142])))
	if k2 == 0 {
		goto bA
	}
	cr = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[127])))
	k4 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[143])))
	k5 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[144])))
	k6 = m.Env.PyObject_SetAttr(m, k3, k4, k5)
	a = m.M
	if k6 < 0 {
		goto f
	}
bA:
	cs = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cs == 0 {
		goto f
	}
	k7 = m.G1
	k8 = m.Env.PyDict_GetItemString(m, cs, k7+49339)
	a = m.M
	if k8 != 0 {
		goto bB
	}
	d3 = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[127])))
	la = m.Env.PyDict_SetItemString(m, cs, d3+49339, k9)
	a = m.M
	if la < 0 {
		goto f
	}
bB:
	ap = m.G1
	ct = m.G16
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[145]))) = ct
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[146]))) = ct
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[147]))) = ct
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[148]))) = ap + 1042420
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[149]))) = ap + 1042348
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[150]))) = ap + 1042312
	lb = Fn9343(m)
	a = m.M
	if lb < 0 {
		goto f
	}
	lc = Fn9344(m)
	a = m.M
	if lc < 0 {
		goto f
	}
	ld = Fn9345(m)
	a = m.M
	if ld < 0 {
		goto f
	}
	d4 = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = le
	aw = 1
	lf = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[152])))
	aF = Fn9346(m, lf, p+48, aw)
	a = m.M
	if aF == 0 {
		r = aw
		s = 5
		goto c
	}
	d5 = 5
	lg = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[151])))
	a0 = Fn9347(m, aF, d6)
	a = m.M
	if a0 == 0 {
		an = d5
		ao = aF
		goto e
	}
	d7 = 0
	lh = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[128])))
	lj = m.Env.PyDict_SetItem(m, li, d6, a0)
	a = m.M
	if lj < d7 {
		af = d5
		ag = a0
		ah = d7
		ai = aF
		goto d
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < d8 {
		goto F
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = d9
	if d9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
F:
	ea = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ea {
		goto G
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eb
	if eb != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
G:
	b2 = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = lk
	sa = *(*int64)(unsafe.Add(a, uint32(b2)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(p)+52)) = sa
	ll = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(p)+60)) = ll
	lm = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[156])))
	Q = Fn9346(m, lm, p+48, 4)
	a = m.M
	if Q != 0 {
		goto bC
	}
	r = aw
	s = 6
	goto c
l:
	if aY == 0 {
		goto s
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < j9 {
		goto s
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ka
	if ka != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
s:
	if aX == 0 {
		r = aw
		s = aW
		goto c
	}
	kb = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < kb {
		r = aw
		s = aW
		goto c
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = kc
	if kc != 0 {
		r = aw
		s = aW
		goto c
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	r = aw
	s = aW
	goto c
m:
	j7 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < j7 {
		aW = bt
		aX = bu
		aY = bv
		goto l
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = j8
	if j8 != 0 {
		aW = bt
		aX = bu
		aY = bv
		goto l
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	aW = bt
	aX = bu
	aY = bv
	goto l
n:
	if bT == 0 {
		aW = bQ
		aX = bR
		aY = bS
		goto l
	}
	bt = bQ
	bu = bR
	bv = bS
	bw = bT
	goto m
o:
	j5 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < j5 {
		bQ = bo
		bR = bp
		bS = bq
		bT = bs
		goto n
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = j6
	if j6 != 0 {
		bQ = bo
		bR = bp
		bS = bq
		bT = bs
		goto n
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	bQ = bo
	bR = bp
	bS = bq
	bT = bs
	goto n
p:
	if bO == 0 {
		bQ = bL
		bR = bM
		bS = bN
		bT = bP
		goto n
	}
	bo = bL
	bp = bM
	bq = bN
	br = bO
	bs = bP
	goto o
b:
	j3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < j3 {
		bL = i
		bM = k
		bN = l
		bO = n
		bP = o
		goto p
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = j4
	if j4 != 0 {
		bL = i
		bM = k
		bN = l
		bO = n
		bP = o
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	bL = i
	bM = k
	bN = l
	bO = n
	bP = o
	goto p
a:
	j1 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j1 {
		goto H
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j2
	if j2 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
H:
	if d == 0 {
		bL = c
		bM = e
		bN = f
		bO = g
		bP = h
		goto p
	}
	i = c
	j = d
	k = e
	l = f
	n = g
	o = h
	goto b
I:
	j0 = 0
	c = jV
	d = j0
	e = jW
	f = jX
	b = jY
	g = j0
	h = jZ
	goto a
q:
	jU = 0
	jV = b8
	jW = b9
	jX = jU
	jY = ca
	jZ = jU
	goto I
e:
	b8 = an
	b9 = 0
	ca = ao
	goto q
d:
	da = 0
	c = af
	d = ag
	e = ah
	f = da
	b = ai
	g = da
	h = da
	goto a
bC:
	b3 = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[155])))
	ed = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[157])))
	ee = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[154])))
	ax = 6
	ef = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[153])))
	a1 = Fn9347(m, Q, ef)
	a = m.M
	if a1 == 0 {
		an = ax
		ao = Q
		goto e
	}
	eg = 0
	ln = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[128])))
	lp = m.Env.PyDict_SetItem(m, lo, ef, a1)
	a = m.M
	if lp < eg {
		af = ax
		ag = a1
		ah = eg
		ai = Q
		goto d
	}
	eh = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eh {
		goto J
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ei
	if ei != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
J:
	a2 = Fn9347(m, Q, ee)
	a = m.M
	if a2 == 0 {
		an = ax
		ao = Q
		goto e
	}
	ej = 0
	lq = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[128])))
	ls = m.Env.PyDict_SetItem(m, lr, ee, a2)
	a = m.M
	if ls < ej {
		af = ax
		ag = a2
		ah = ej
		ai = Q
		goto d
	}
	ek = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ek {
		goto K
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = el
	if el != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
K:
	a3 = Fn9347(m, Q, ed)
	a = m.M
	if a3 == 0 {
		an = ax
		ao = Q
		goto e
	}
	em = 0
	lt = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[128])))
	lv = m.Env.PyDict_SetItem(m, lu, ed, a3)
	a = m.M
	if lv < em {
		af = ax
		ag = a3
		ah = em
		ai = Q
		goto d
	}
	en = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < en {
		goto L
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eo
	if eo != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
L:
	a4 = Fn9347(m, Q, ec)
	a = m.M
	if a4 == 0 {
		an = ax
		ao = Q
		goto e
	}
	ep = 0
	lw = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[128])))
	ly = m.Env.PyDict_SetItem(m, lx, ec, a4)
	a = m.M
	if ly < ep {
		af = ax
		ag = a4
		ah = ep
		ai = Q
		goto d
	}
	eq = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eq {
		goto M
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = er
	if er != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
M:
	es = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < es {
		goto N
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = et
	if et != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
N:
	cu = m.G1
	sb = *(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(p)+48)) = sb
	lz = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(p)+56)) = lz
	lA = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[160])))
	Z = Fn9346(m, lA, p+48, 3)
	a = m.M
	if Z == 0 {
		r = aw
		s = 8
		goto c
	}
	cv = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[159])))
	ev = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[161])))
	a5 = 8
	ew = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[158])))
	a6 = Fn9347(m, Z, ew)
	a = m.M
	if a6 == 0 {
		an = a5
		ao = Z
		goto e
	}
	ex = 0
	lB = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[128])))
	lD = m.Env.PyDict_SetItem(m, lC, ew, a6)
	a = m.M
	if lD < ex {
		af = a5
		ag = a6
		ah = ex
		ai = Z
		goto d
	}
	ey = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ey {
		goto O
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ez
	if ez != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
O:
	a7 = Fn9347(m, Z, ev)
	a = m.M
	if a7 == 0 {
		an = a5
		ao = Z
		goto e
	}
	eA = 0
	lE = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[128])))
	lG = m.Env.PyDict_SetItem(m, lF, ev, a7)
	a = m.M
	if lG < eA {
		af = a5
		ag = a7
		ah = eA
		ai = Z
		goto d
	}
	eB = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eB {
		goto P
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = eC
	if eC != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
P:
	a8 = Fn9347(m, Z, eu)
	a = m.M
	if a8 == 0 {
		an = a5
		ao = Z
		goto e
	}
	eD = 0
	lH = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[128])))
	lJ = m.Env.PyDict_SetItem(m, lI, eu, a8)
	a = m.M
	if lJ < eD {
		af = a5
		ag = a8
		ah = eD
		ai = Z
		goto d
	}
	eE = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eE {
		goto Q
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = eF
	if eF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
Q:
	eG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eG {
		goto R
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eH
	if eH != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
R:
	eI = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = lK
	lL = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[163])))
	aG = Fn9346(m, lL, p+48, 1)
	a = m.M
	if aG == 0 {
		r = 1
		s = 9
		goto c
	}
	eJ = 9
	lM = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[162])))
	a9 = Fn9347(m, aG, eK)
	a = m.M
	if a9 == 0 {
		an = eJ
		ao = aG
		goto e
	}
	eL = 0
	lN = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[128])))
	lP = m.Env.PyDict_SetItem(m, lO, eK, a9)
	a = m.M
	if lP < eL {
		af = eJ
		ag = a9
		ah = eL
		ai = aG
		goto d
	}
	eM = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eM {
		goto S
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eN
	if eN != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
S:
	eO = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eO {
		goto T
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eP
	if eP != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
T:
	eQ = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = lQ
	lR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[165])))
	aH = Fn9346(m, lR, p+48, 1)
	a = m.M
	if aH == 0 {
		r = 1
		s = 11
		goto c
	}
	eR = 11
	lS = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[164])))
	ba = Fn9347(m, aH, eS)
	a = m.M
	if ba == 0 {
		an = eR
		ao = aH
		goto e
	}
	eT = 0
	lT = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[128])))
	lV = m.Env.PyDict_SetItem(m, lU, eS, ba)
	a = m.M
	if lV < eT {
		af = eR
		ag = ba
		ah = eT
		ai = aH
		goto d
	}
	eU = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eU {
		goto U
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = eV
	if eV != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
U:
	eW = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eW {
		goto V
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eX
	if eX != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
V:
	cw = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[128])))
	lX = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[166])))
	lY = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[167])))
	lZ = m.Env.PyDict_SetItem(m, lW, lX, lY)
	a = m.M
	if !(0 <= lZ) {
		r = 1
		s = 13
		goto c
	}
	cx = m.G1
	l1 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[128])))
	l2 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[168])))
	l3 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[169])))
	l4 = m.Env.PyDict_SetItem(m, l1, l2, l3)
	a = m.M
	if !(0 <= l4) {
		r = 1
		s = 24
		goto c
	}
	l5 = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[157])))
	bb = Fn9348(m, l6)
	a = m.M
	if bb == 0 {
		r = 1
		s = 27
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = bb
	cy = 0
	eY = 27
	K = m.Env.PyTuple_FromArray(m, p+48, int32(1))
	a = m.M
	if K == cy {
		b8 = eY
		b9 = cy
		ca = bb
		goto q
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eZ {
		goto W
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = e0
	if e0 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
W:
	e1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e1 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = e1 + 1
bD:
	L = Fn9349(m, K)
	a = m.M
	if L == 0 {
		cz = 0
		c = eY
		d = K
		e = cy
		f = cz
		b = K
		g = cz
		h = cz
		goto a
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e2 {
		goto X
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e3
	if e3 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
X:
	W = Fn9350(m, L)
	a = m.M
	if W != 0 {
		goto bE
	}
	aS = 27
	aT = K
	aU = L
	aV = 0
j:
	jS = 0
	i = aS
	j = aT
	k = jS
	l = jS
	n = aU
	o = aV
	goto b
t:
	c9 = 0
	c = c5
	d = c9
	e = c9
	f = c9
	b = c6
	g = c7
	h = c8
	goto a
h:
	c = 40
	d = V
	e = aC
	f = 0
	b = aa
	g = X
	h = S
	goto a
k:
	jT = 0
	i = bk
	j = bl
	k = jT
	l = bm
	n = jT
	o = bn
	goto b
bE:
	ay = 27
	cA = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[170])))
	l7 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[171])))
	l8 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[172])))
	R = Fn9351(m, W, L, e4, e4, l7, l8)
	a = m.M
	if R == 0 {
		cB = 0
		c = ay
		d = K
		e = cB
		f = cB
		b = W
		g = L
		h = cB
		goto a
	}
	if L == K {
		goto bF
	}
	e5 = 0
	l9 = m.G1
	ma = m.Env.PyDict_SetItemString(m, R, l9+96764, K)
	a = m.M
	if !(e5 <= ma) {
		c = ay
		d = K
		e = e5
		f = 0
		b = W
		g = L
		h = R
		goto a
	}
bF:
	e6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e6 {
		goto Y
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e7
	if e7 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Y:
	ab = m.Env.PyDict_New(m)
	a = m.M
	if ab == 0 {
		c5 = ay
		c6 = W
		c7 = L
		c8 = R
		goto t
	}
	e8 = 0
	e9 = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[173])))
	mc = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[174])))
	md = m.Env.PyDict_SetItem(m, ab, mb, mc)
	a = m.M
	if !(e8 <= md) {
		c = ay
		d = ab
		e = e8
		f = 0
		b = W
		g = L
		h = R
		goto a
	}
	fa = 0
	fb = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[175])))
	mf = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[174])))
	mg = m.Env.PyDict_SetItem(m, ab, me, mf)
	a = m.M
	if !(fa <= mg) {
		c = ay
		d = ab
		e = fa
		f = 0
		b = W
		g = L
		h = R
		goto a
	}
	mh = *(*int32)(unsafe.Add(a, uint32(R)+4))
	mi = m.G16
	mj = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[176])))
	if mh != mi {
		goto bG
	}
	mk = m.Env.PyDict_SetItem(m, R, fc, ab)
	a = m.M
	fd = mk
bH:
	fe = 0
	if fe <= fd {
		goto bI
	}
	c = ay
	d = ab
	e = fe
	f = 0
	b = W
	g = L
	h = R
	goto a
bG:
	ml = m.Env.PyObject_SetItem(m, R, fc, ab)
	a = m.M
	fd = ml
	goto bH
bI:
	ff = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ff {
		goto Z
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fg
	if fg != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
Z:
	mm = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[170])))
	aI = Fn9352(m, W, mn, L, R)
	a = m.M
	if aI == 0 {
		c5 = ay
		c6 = W
		c7 = L
		c8 = R
		goto t
	}
	mo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aI)
	a = m.M
	fh = 0
	fi = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[128])))
	mq = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[170])))
	mr = m.Env.PyDict_SetItem(m, mp, mq, aI)
	a = m.M
	if !(fh <= mr) {
		c = ay
		d = aI
		e = fh
		f = 0
		b = W
		g = L
		h = R
		goto a
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fj {
		goto aa
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fk
	if fk != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aa:
	fl = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fl {
		goto ab
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fm
	if fm != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ab:
	fn = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fn {
		goto ac
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fo
	if fo != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ac:
	fp = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fp {
		goto ad
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fq
	if fq != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ad:
	ms = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[154])))
	bc = Fn9348(m, mt)
	a = m.M
	if bc == 0 {
		r = 1
		s = 34
		goto c
	}
	mu = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[177])))
	bd = Fn9353(m, bc, mv)
	a = m.M
	if bd == 0 {
		cC = 0
		bo = 34
		bp = cC
		bq = cC
		br = bc
		bs = cC
		goto o
	}
	fr = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fr {
		goto ae
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fs
	if fs != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ae:
	b4 = 0
	ft = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[128])))
	mx = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[178])))
	my = m.Env.PyDict_SetItem(m, mw, mx, bd)
	a = m.M
	if !(b4 <= my) {
		b8 = 34
		b9 = b4
		ca = bd
		goto q
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fu {
		goto af
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fv
	if fv != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
af:
	mz = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[162])))
	be = Fn9348(m, mA)
	a = m.M
	if be == 0 {
		r = 1
		s = 37
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = be
	fw = 37
	N = m.Env.PyTuple_FromArray(m, p+48, int32(1))
	a = m.M
	if N == 0 {
		b8 = fw
		b9 = b4
		ca = be
		goto q
	}
	fx = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fx {
		goto ag
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fy
	if fy != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ag:
	fz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fz {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = fz + 1
bJ:
	S = Fn9349(m, N)
	a = m.M
	if S == 0 {
		cD = 0
		c = fw
		d = cD
		e = b4
		f = cD
		b = N
		g = N
		h = cD
		goto a
	}
	fA = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fA {
		goto ah
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fB
	if fB != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ah:
	aa = Fn9350(m, S)
	a = m.M
	if aa == 0 {
		fC = 0
		bo = 37
		bp = fC
		bq = fC
		br = N
		bs = S
		goto o
	}
	b5 = 37
	cE = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[179])))
	mB = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[171])))
	mC = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[180])))
	V = Fn9351(m, aa, S, fD, fD, mB, mC)
	a = m.M
	if V == 0 {
		c5 = b5
		c6 = aa
		c7 = N
		c8 = S
		goto t
	}
	if S == N {
		goto bK
	}
	fE = 0
	mD = m.G1
	mE = m.Env.PyDict_SetItemString(m, V, mD+96764, N)
	a = m.M
	if !(fE <= mE) {
		c = b5
		d = V
		e = fE
		f = 0
		b = aa
		g = N
		h = S
		goto a
	}
bK:
	fF = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fF {
		goto ai
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fG
	if fG != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ai:
	X = m.Env.PyDict_New(m)
	a = m.M
	if X != 0 {
		goto bL
	}
	cI = 40
	cJ = V
	cK = 0
	cL = aa
	cM = S
aj:
	gh = 0
	c = cI
	d = cJ
	e = cK
	f = gh
	b = cL
	g = gh
	h = cM
	goto a
bM:
	if w == O {
		goto ak
	}
	gi = 0
	nk = m.G1
	nl = m.Env.PyDict_SetItemString(m, q, nk+96764, O)
	a = m.M
	if gi <= nl {
		goto ak
	}
	c = b6
	d = w
	e = gi
	f = q
	b = O
	g = 0
	h = y
	goto a
bL:
	fH = 0
	fI = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[181])))
	mG = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[161])))
	mH = m.Env.PyDict_SetItem(m, X, mF, mG)
	a = m.M
	if mH < fH {
		aC = fH
		goto h
	}
	fJ = 0
	fK = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[182])))
	mJ = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[153])))
	mK = m.Env.PyDict_SetItem(m, X, mI, mJ)
	a = m.M
	if mK < fJ {
		aC = fJ
		goto h
	}
	fL = 0
	fM = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[183])))
	mM = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[170])))
	mN = m.Env.PyDict_SetItem(m, X, mL, mM)
	a = m.M
	if mN < fL {
		aC = fL
		goto h
	}
	fN = 0
	fO = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[184])))
	mP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[178])))
	mQ = m.Env.PyDict_SetItem(m, X, mO, mP)
	a = m.M
	if mQ < fN {
		aC = fN
		goto h
	}
	fP = 0
	fQ = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[185])))
	mS = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[186])))
	mT = m.Env.PyDict_SetItem(m, X, mR, mS)
	a = m.M
	if mT < fP {
		aC = fP
		goto h
	}
	fR = 0
	fS = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[187])))
	mV = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[188])))
	mW = m.Env.PyDict_SetItem(m, X, mU, mV)
	a = m.M
	if mW < fR {
		aC = fR
		goto h
	}
	cF = 0
	fT = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[189])))
	mY = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[169])))
	mZ = m.Env.PyDict_SetItem(m, X, mX, mY)
	a = m.M
	if mZ < cF {
		aC = cF
		goto h
	}
	bA = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[190])))
	m1 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[171])))
	m2 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[128])))
	m3 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[191])))
	aq = Fn9354(m, bA+906624, m0, m1, m2, m3)
	a = m.M
	if aq == 0 {
		aC = cF
		goto h
	}
	m4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+76)) = X
	bB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bB {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bB + 1
	if bB == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bB
	if bB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
u:
	m5 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	m6 = m.G16
	m7 = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[192])))
	if m5 != m6 {
		goto bN
	}
	m8 = m.Env.PyDict_SetItem(m, V, fU, aq)
	a = m.M
	fV = m8
bO:
	fW = 0
	if fW <= fV {
		goto bP
	}
	c = 40
	d = V
	e = fW
	f = aq
	b = aa
	g = 0
	h = S
	goto a
bN:
	m9 = m.Env.PyObject_SetItem(m, V, fU, aq)
	a = m.M
	fV = m9
	goto bO
bP:
	fX = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fX {
		goto al
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fY
	if fY != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
al:
	na = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[179])))
	aJ = Fn9352(m, aa, nb, S, V)
	a = m.M
	if aJ == 0 {
		cI = b5
		cJ = V
		cK = 0
		cL = aa
		cM = S
		goto aj
	}
	nc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	fZ = 0
	f0 = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[128])))
	ne = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[179])))
	nf = m.Env.PyDict_SetItem(m, nd, ne, aJ)
	a = m.M
	if !(fZ <= nf) {
		c = b5
		d = V
		e = fZ
		f = aJ
		b = aa
		g = 0
		h = S
		goto a
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < f1 {
		goto am
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = f2
	if f2 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
am:
	f3 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < f3 {
		goto an
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = f4
	if f4 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
an:
	f5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < f5 {
		goto ao
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = f6
	if f6 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ao:
	f7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < f7 {
		goto ap
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = f8
	if f8 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ap:
	ng = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[162])))
	bf = Fn9348(m, nh)
	a = m.M
	if bf == 0 {
		r = 1
		s = 72
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = bf
	O = m.Env.PyTuple_FromArray(m, p+48, int32(1))
	a = m.M
	if O == 0 {
		f9 = 0
		bt = 72
		bu = f9
		bv = f9
		bw = bf
		goto m
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ga {
		goto aq
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gb
	if gb != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aq:
	gc = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gc {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = gc + 1
bQ:
	b6 = 72
	w = Fn9349(m, O)
	a = m.M
	if w == 0 {
		gd = 0
		jV = b6
		jW = gd
		jX = gd
		jY = O
		jZ = O
		goto I
	}
	ge = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ge {
		goto ar
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gf
	if gf != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ar:
	cG = 0
	y = Fn9350(m, w)
	a = m.M
	if y == cG {
		af = b6
		ag = w
		ah = cG
		ai = O
		goto d
	}
	cH = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[193])))
	ni = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[171])))
	nj = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[194])))
	q = Fn9351(m, y, w, gg, gg, ni, nj)
	a = m.M
	if q != 0 {
		goto bM
	}
	cI = b6
	cJ = w
	cK = cG
	cL = O
	cM = y
	goto aj
ak:
	gj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gj {
		goto as
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gk
	if gk != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
as:
	ar = m.Env.PyDict_New(m)
	a = m.M
	if ar == 0 {
		bk = 72
		bl = w
		bm = q
		bn = y
		goto k
	}
	gl = 0
	gm = 72
	gn = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[195])))
	nn = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[196])))
	no = m.Env.PyDict_SetItem(m, ar, nm, nn)
	a = m.M
	if !(gl <= no) {
		c = gm
		d = w
		e = gl
		f = q
		b = ar
		g = 0
		h = y
		goto a
	}
	np = *(*int32)(unsafe.Add(a, uint32(q)+4))
	nq = m.G16
	nr = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[176])))
	if np != nq {
		goto bR
	}
	ns = m.Env.PyDict_SetItem(m, q, gp, ar)
	a = m.M
	gq = ns
bS:
	gr = 0
	if gr <= gq {
		goto bT
	}
	c = gm
	d = w
	e = gr
	f = q
	b = ar
	g = 0
	h = y
	goto a
bR:
	nt = m.Env.PyObject_SetItem(m, q, gp, ar)
	a = m.M
	gq = nt
	goto bS
bT:
	gs = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gs {
		goto at
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gt
	if gt != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
at:
	ac = m.Env.PyDict_New(m)
	a = m.M
	if ac == 0 {
		bk = 82
		bl = w
		bm = q
		bn = y
		goto k
	}
	gu = 0
	cN = 82
	gv = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[197])))
	nv = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[153])))
	nw = m.Env.PyDict_SetItem(m, ac, nu, nv)
	a = m.M
	if !(gu <= nw) {
		c = cN
		d = w
		e = gu
		f = q
		b = ac
		g = 0
		h = y
		goto a
	}
	cO = 0
	gw = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[189])))
	ny = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[198])))
	nz = m.Env.PyDict_SetItem(m, ac, nx, ny)
	a = m.M
	if !(cO <= nz) {
		c = cN
		d = w
		e = cO
		f = q
		b = ac
		g = 0
		h = y
		goto a
	}
	bC = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[199])))
	nB = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[171])))
	nC = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[128])))
	nD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[200])))
	as = Fn9354(m, bC+906640, nA, nB, nC, nD)
	a = m.M
	if as == 0 {
		c = cN
		d = w
		e = cO
		f = q
		b = ac
		g = 0
		h = y
		goto a
	}
	nE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+76)) = ac
	bD = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bD {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bD + 1
	if bD == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bD
	if bD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
v:
	nF = *(*int32)(unsafe.Add(a, uint32(q)+4))
	nG = m.G16
	nH = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[201])))
	if nF != nG {
		goto bU
	}
	nI = m.Env.PyDict_SetItem(m, q, gx, as)
	a = m.M
	gy = nI
bV:
	gz = 0
	if gz <= gy {
		goto bW
	}
	i = 82
	j = w
	k = gz
	l = q
	n = as
	o = y
	goto b
bU:
	nJ = m.Env.PyObject_SetItem(m, q, gx, as)
	a = m.M
	gy = nJ
	goto bV
bW:
	gA = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gA {
		goto au
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gB
	if gB != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
au:
	b7 = 90
	ad = m.Env.PyDict_New(m)
	a = m.M
	if ad == 0 {
		bk = b7
		bl = w
		bm = q
		bn = y
		goto k
	}
	gC = 0
	gD = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[202])))
	nL = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[159])))
	nM = m.Env.PyDict_SetItem(m, ad, nK, nL)
	a = m.M
	if nM < gC {
		i = b7
		j = w
		k = gC
		l = q
		n = ad
		o = y
		goto b
	}
	cP = 0
	gE = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[189])))
	nO = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[198])))
	nP = m.Env.PyDict_SetItem(m, ad, nN, nO)
	a = m.M
	if nP < cP {
		i = b7
		j = w
		k = cP
		l = q
		n = ad
		o = y
		goto b
	}
	bE = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[203])))
	nR = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[171])))
	nS = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[128])))
	nT = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[204])))
	at = Fn9354(m, bE+906656, nQ, nR, nS, nT)
	a = m.M
	if at == 0 {
		i = b7
		j = w
		k = cP
		l = q
		n = ad
		o = y
		goto b
	}
	nU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+76)) = ad
	bF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bF {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bF + 1
	if bF == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bF
	if bF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
w:
	nV = *(*int32)(unsafe.Add(a, uint32(q)+4))
	nW = m.G16
	nX = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[205])))
	if nV != nW {
		goto bX
	}
	nY = m.Env.PyDict_SetItem(m, q, gF, at)
	a = m.M
	gG = nY
bY:
	gH = 0
	if gH <= gG {
		goto bZ
	}
	c = 90
	d = w
	e = gH
	f = q
	b = at
	g = 0
	h = y
	goto a
bX:
	nZ = m.Env.PyObject_SetItem(m, q, gF, at)
	a = m.M
	gG = nZ
	goto bY
bZ:
	gI = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gI {
		goto av
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gJ
	if gJ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
av:
	ae = m.Env.PyDict_New(m)
	a = m.M
	if ae == 0 {
		bk = 98
		bl = w
		bm = q
		bn = y
		goto k
	}
	gK = 0
	cQ = 98
	gL = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[206])))
	n1 = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[207])))
	n2 = m.Env.PyDict_SetItem(m, ae, n0, n1)
	a = m.M
	if !(gK <= n2) {
		c = cQ
		d = w
		e = gK
		f = q
		b = ae
		g = 0
		h = y
		goto a
	}
	cR = 0
	gM = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[189])))
	n4 = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[198])))
	n5 = m.Env.PyDict_SetItem(m, ae, n3, n4)
	a = m.M
	if !(cR <= n5) {
		c = cQ
		d = w
		e = cR
		f = q
		b = ae
		g = 0
		h = y
		goto a
	}
	bG = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[208])))
	n7 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[171])))
	n8 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[128])))
	n9 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[209])))
	au = Fn9354(m, bG+906672, n6, n7, n8, n9)
	a = m.M
	if au == 0 {
		c = cQ
		d = w
		e = cR
		f = q
		b = ae
		g = 0
		h = y
		goto a
	}
	oa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+76)) = ae
	bH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bH {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bH + 1
	if bH == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bH
	if bH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
x:
	ob = *(*int32)(unsafe.Add(a, uint32(q)+4))
	oc = m.G16
	od = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[210])))
	if ob != oc {
		goto b0
	}
	oe = m.Env.PyDict_SetItem(m, q, gN, au)
	a = m.M
	gO = oe
b1:
	gP = 0
	if gP <= gO {
		goto b2
	}
	i = 98
	j = w
	k = gP
	l = q
	n = au
	o = y
	goto b
b0:
	of = m.Env.PyObject_SetItem(m, q, gN, au)
	a = m.M
	gO = of
	goto b1
b2:
	gQ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gQ {
		goto aw
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gR
	if gR != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aw:
	gS = 72
	og = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[193])))
	aK = Fn9352(m, y, oh, w, q)
	a = m.M
	if aK == 0 {
		bk = gS
		bl = w
		bm = q
		bn = y
		goto k
	}
	oi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	gT = 0
	gU = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[128])))
	ok = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[193])))
	ol = m.Env.PyDict_SetItem(m, oj, ok, aK)
	a = m.M
	if ol < gT {
		i = gS
		j = w
		k = gT
		l = q
		n = aK
		o = y
		goto b
	}
	gV = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gV {
		goto ax
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gW
	if gW != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ax:
	gX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gX {
		goto ay
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gY
	if gY != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ay:
	gZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gZ {
		goto az
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = g0
	if g0 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
az:
	g1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < g1 {
		goto aA
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = g2
	if g2 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aA:
	om = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[193])))
	aL = Fn9348(m, on)
	a = m.M
	if aL == 0 {
		r = 1
		s = 107
		goto c
	}
	g3 = 107
	cS = 0
	oo = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[162])))
	bg = Fn9348(m, op)
	a = m.M
	if bg == cS {
		c2 = g3
		c3 = aL
		c4 = cS
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(p)+52)) = bg
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = aL
	P = m.Env.PyTuple_FromArray(m, p+48, int32(2))
	a = m.M
	if P == 0 {
		aS = g3
		aT = aL
		aU = cS
		aV = bg
		goto j
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < g4 {
		goto aB
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = g5
	if g5 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aB:
	g6 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < g6 {
		goto aC
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = g7
	if g7 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aC:
	g8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < g8 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = g8 + 1
b3:
	t = Fn9349(m, P)
	a = m.M
	if t != 0 {
		goto b4
	}
	bt = 107
	bu = 0
	bv = P
	bw = P
	goto m
y:
	aS = c2
	aT = c3
	aU = c4
	aV = 0
	goto j
b4:
	g9 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < g9 {
		goto aD
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ha
	if ha != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aD:
	hb = 0
	x = Fn9350(m, t)
	a = m.M
	if x == 0 {
		hc = 0
		i = 107
		j = t
		k = hb
		l = P
		n = hc
		o = hc
		goto b
	}
	cT = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[211])))
	oq = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[171])))
	or = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[212])))
	u = Fn9351(m, x, t, hd, hd, oq, or)
	a = m.M
	if u == 0 {
		i = 107
		j = t
		k = hb
		l = P
		n = 0
		o = x
		goto b
	}
	if t == P {
		goto b5
	}
	he = 0
	os = m.G1
	ot = m.Env.PyDict_SetItemString(m, u, os+96764, P)
	a = m.M
	if !(he <= ot) {
		i = 107
		j = t
		k = he
		l = P
		n = u
		o = x
		goto b
	}
b5:
	hf = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hf {
		goto aE
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hg
	if hg != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aE:
	av = 110
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		aS = av
		aT = t
		aU = u
		aV = x
		goto j
	}
	hh = 0
	ou = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[213])))
	ow = m.G5
	ox = m.Env.PyDict_SetItem(m, v, ov, ow)
	a = m.M
	if ox < hh {
		i = av
		j = t
		k = hh
		l = v
		n = u
		o = x
		goto b
	}
	hi = 0
	oy = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[214])))
	oA = m.G5
	oB = m.Env.PyDict_SetItem(m, v, oz, oA)
	a = m.M
	if oB < hi {
		i = av
		j = t
		k = hi
		l = v
		n = u
		o = x
		goto b
	}
	hj = 0
	oC = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[215])))
	oE = m.G5
	oF = m.Env.PyDict_SetItem(m, v, oD, oE)
	a = m.M
	if oF < hj {
		i = av
		j = t
		k = hj
		l = v
		n = u
		o = x
		goto b
	}
	hk = 0
	oG = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[216])))
	oI = m.G5
	oJ = m.Env.PyDict_SetItem(m, v, oH, oI)
	a = m.M
	if oJ < hk {
		i = av
		j = t
		k = hk
		l = v
		n = u
		o = x
		goto b
	}
	hl = 0
	oK = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[217])))
	oM = m.G5
	oN = m.Env.PyDict_SetItem(m, v, oL, oM)
	a = m.M
	if oN < hl {
		i = av
		j = t
		k = hl
		l = v
		n = u
		o = x
		goto b
	}
	hm = 0
	oO = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[218])))
	oQ = m.G5
	oR = m.Env.PyDict_SetItem(m, v, oP, oQ)
	a = m.M
	if oR < hm {
		i = av
		j = t
		k = hm
		l = v
		n = u
		o = x
		goto b
	}
	cU = 0
	oS = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[219])))
	oU = m.G5
	oV = m.Env.PyDict_SetItem(m, v, oT, oU)
	a = m.M
	if oV < cU {
		i = av
		j = t
		k = cU
		l = v
		n = u
		o = x
		goto b
	}
	E = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if E == 0 {
		i = av
		j = t
		k = cU
		l = v
		n = u
		o = x
		goto b
	}
	hn = 0
	aj = 110
	ho = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[220])))
	oX = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[153])))
	oY = m.Env.PyDict_SetItem(m, E, oW, oX)
	a = m.M
	if oY < hn {
		c = aj
		d = t
		e = hn
		f = v
		b = E
		g = u
		h = x
		goto a
	}
	hp = 0
	hq = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[213])))
	o0 = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[221])))
	o1 = m.Env.PyDict_SetItem(m, E, oZ, o0)
	a = m.M
	if o1 < hp {
		c = aj
		d = t
		e = hp
		f = v
		b = E
		g = u
		h = x
		goto a
	}
	hr = 0
	hs = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[214])))
	o3 = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[222])))
	o4 = m.Env.PyDict_SetItem(m, E, o2, o3)
	a = m.M
	if o4 < hr {
		c = aj
		d = t
		e = hr
		f = v
		b = E
		g = u
		h = x
		goto a
	}
	ht = 0
	hu = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[215])))
	o6 = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[221])))
	o7 = m.Env.PyDict_SetItem(m, E, o5, o6)
	a = m.M
	if o7 < ht {
		c = aj
		d = t
		e = ht
		f = v
		b = E
		g = u
		h = x
		goto a
	}
	hv = 0
	hw = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[216])))
	o9 = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[223])))
	pa = m.Env.PyDict_SetItem(m, E, o8, o9)
	a = m.M
	if pa < hv {
		c = aj
		d = t
		e = hv
		f = v
		b = E
		g = u
		h = x
		goto a
	}
	hx = 0
	hy = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[217])))
	pc = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[223])))
	pd = m.Env.PyDict_SetItem(m, E, pb, pc)
	a = m.M
	if pd < hx {
		c = aj
		d = t
		e = hx
		f = v
		b = E
		g = u
		h = x
		goto a
	}
	hz = 0
	hA = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[218])))
	pf = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[221])))
	pg = m.Env.PyDict_SetItem(m, E, pe, pf)
	a = m.M
	if pg < hz {
		c = aj
		d = t
		e = hz
		f = v
		b = E
		g = u
		h = x
		goto a
	}
	hB = 0
	hC = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[219])))
	pi = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[221])))
	pj = m.Env.PyDict_SetItem(m, E, ph, pi)
	a = m.M
	if pj < hB {
		c = aj
		d = t
		e = hB
		f = v
		b = E
		g = u
		h = x
		goto a
	}
	hD = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[189])))
	pl = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[198])))
	pm = m.Env.PyDict_SetItem(m, E, pk, pl)
	a = m.M
	if !(0 <= pm) {
		c = aj
		d = t
		e = 0
		f = v
		b = E
		g = u
		h = x
		goto a
	}
	bI = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[224])))
	po = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[171])))
	pp = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[128])))
	pq = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[225])))
	ak = Fn9354(m, bI+906688, pn, po, pp, pq)
	a = m.M
	if ak == 0 {
		c = aj
		d = t
		e = 0
		f = v
		b = E
		g = u
		h = x
		goto a
	}
	pr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+68)) = v
	hE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hE {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = hE + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(ak)+76)) = E
	hF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hF {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = hF + 1
b7:
	hG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hG {
		goto aF
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hH
	if hH != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aF:
	hI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hI {
		goto aG
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hJ
	if hJ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aG:
	ps = *(*int32)(unsafe.Add(a, uint32(u)+4))
	pt = m.G16
	pu = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[195])))
	if ps != pt {
		goto b8
	}
	pv = m.Env.PyDict_SetItem(m, u, hK, ak)
	a = m.M
	hL = pv
b9:
	hM = 0
	if hM <= hL {
		goto ca
	}
	i = 110
	j = t
	k = ak
	l = hM
	n = u
	o = x
	goto b
b8:
	pw = m.Env.PyObject_SetItem(m, u, hK, ak)
	a = m.M
	hL = pw
	goto b9
ca:
	hN = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hN {
		goto aH
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hO
	if hO != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aH:
	px = m.G1
	py = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[211])))
	aM = Fn9352(m, x, py, t, u)
	a = m.M
	if aM == 0 {
		hP = 0
		i = 107
		j = t
		k = hP
		l = hP
		n = u
		o = x
		goto b
	}
	pz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	hQ = 0
	hR = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[128])))
	pB = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[211])))
	pC = m.Env.PyDict_SetItem(m, pA, pB, aM)
	a = m.M
	if !(hQ <= pC) {
		i = 107
		j = t
		k = aM
		l = hQ
		n = u
		o = x
		goto b
	}
	hS = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hS {
		goto aI
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = hT
	if hT != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aI:
	hU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hU {
		goto aJ
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hV
	if hV != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aJ:
	hW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hW {
		goto aK
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hX
	if hX != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aK:
	hY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hY {
		goto aL
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hZ
	if hZ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aL:
	pD = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[193])))
	aN = Fn9348(m, pE)
	a = m.M
	if aN == 0 {
		r = 1
		s = 137
		goto c
	}
	h0 = 137
	cV = 0
	pF = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[162])))
	bh = Fn9348(m, pG)
	a = m.M
	if bh == cV {
		c2 = h0
		c3 = aN
		c4 = cV
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(p)+52)) = bh
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = aN
	T = m.Env.PyTuple_FromArray(m, p+48, int32(2))
	a = m.M
	if T == 0 {
		aS = h0
		aT = aN
		aU = cV
		aV = bh
		goto j
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < h1 {
		goto aM
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = h2
	if h2 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aM:
	h3 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < h3 {
		goto aN
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = h4
	if h4 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aN:
	h5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < h5 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = h5 + 1
cb:
	z = Fn9349(m, T)
	a = m.M
	if z == 0 {
		h6 = 0
		bo = 137
		bp = h6
		bq = h6
		br = T
		bs = T
		goto o
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < h7 {
		goto aO
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = h8
	if h8 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aO:
	F = Fn9350(m, z)
	a = m.M
	if F != 0 {
		goto cc
	}
	jR = 0
cd:
	i = 137
	j = z
	k = 0
	l = 0
	n = T
	o = jR
	goto b
cc:
	cW = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[226])))
	pH = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[171])))
	pI = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[227])))
	A = Fn9351(m, F, z, h9, h9, pH, pI)
	a = m.M
	if A == 0 {
		jR = F
		goto cd
	}
	if z == T {
		goto aP
	}
	ia = 0
	pJ = m.G1
	pK = m.Env.PyDict_SetItemString(m, A, pJ+96764, T)
	a = m.M
	if ia <= pK {
		goto aP
	}
	iN = ia
	iO = T
ce:
	i = 137
	j = z
	k = A
	l = iN
	n = iO
	o = F
	goto b
aQ:
	c = aA
	d = z
	e = A
	f = 0
	b = I
	g = B
	h = F
	goto a
cf:
	iP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < iP {
		goto aR
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = iQ
	if iQ != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aR:
	iR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < iR {
		goto aS
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iS
	if iS != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aS:
	iT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < iT {
		goto aT
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = iU
	if iU != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aT:
	iV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iV {
		goto aU
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = iW
	if iW != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aU:
	cY = m.G1
	qN = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[128])))
	qO = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[228])))
	qP = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[229])))
	qQ = m.Env.PyDict_SetItem(m, qN, qO, qP)
	a = m.M
	if 0 <= qQ {
		goto cg
	}
	r = 1
	s = 165
	goto c
aP:
	ib = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ib {
		goto aV
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ic
	if ic != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aV:
	az = 140
	B = m.Env.PyDict_New(m)
	a = m.M
	if B == 0 {
		id = 0
		i = az
		j = z
		k = A
		l = id
		n = id
		o = F
		goto b
	}
	ie = 0
	pL = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[213])))
	pN = m.G5
	pO = m.Env.PyDict_SetItem(m, B, pM, pN)
	a = m.M
	if !(ie <= pO) {
		i = az
		j = z
		k = A
		l = ie
		n = B
		o = F
		goto b
	}
	ig = 0
	pP = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[214])))
	pR = m.G5
	pS = m.Env.PyDict_SetItem(m, B, pQ, pR)
	a = m.M
	if !(ig <= pS) {
		i = az
		j = z
		k = A
		l = ig
		n = B
		o = F
		goto b
	}
	ih = 0
	pT = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[216])))
	pV = m.G5
	pW = m.Env.PyDict_SetItem(m, B, pU, pV)
	a = m.M
	if !(ih <= pW) {
		i = az
		j = z
		k = A
		l = ih
		n = B
		o = F
		goto b
	}
	ii = 0
	pX = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[217])))
	pZ = m.G5
	p0 = m.Env.PyDict_SetItem(m, B, pY, pZ)
	a = m.M
	if !(ii <= p0) {
		i = az
		j = z
		k = A
		l = ii
		n = B
		o = F
		goto b
	}
	ij = 0
	p1 = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[218])))
	p3 = m.G5
	p4 = m.Env.PyDict_SetItem(m, B, p2, p3)
	a = m.M
	if !(ij <= p4) {
		i = az
		j = z
		k = A
		l = ij
		n = B
		o = F
		goto b
	}
	cX = 0
	p5 = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[219])))
	p7 = m.G5
	p8 = m.Env.PyDict_SetItem(m, B, p6, p7)
	a = m.M
	if !(cX <= p8) {
		i = az
		j = z
		k = A
		l = cX
		n = B
		o = F
		goto b
	}
	I = m.Env.PyDict_New(m)
	a = m.M
	if I == 0 {
		i = az
		j = z
		k = A
		l = cX
		n = B
		o = F
		goto b
	}
	ik = 0
	aA = 140
	il = m.G1
	p9 = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[220])))
	qa = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[230])))
	qb = m.Env.PyDict_SetItem(m, I, p9, qa)
	a = m.M
	if !(ik <= qb) {
		c = aA
		d = z
		e = A
		f = ik
		b = I
		g = B
		h = F
		goto a
	}
	im = 0
	in = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[213])))
	qd = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[221])))
	qe = m.Env.PyDict_SetItem(m, I, qc, qd)
	a = m.M
	if !(im <= qe) {
		c = aA
		d = z
		e = A
		f = im
		b = I
		g = B
		h = F
		goto a
	}
	io = 0
	ip = m.G1
	qf = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[214])))
	qg = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[222])))
	qh = m.Env.PyDict_SetItem(m, I, qf, qg)
	a = m.M
	if !(io <= qh) {
		c = aA
		d = z
		e = A
		f = io
		b = I
		g = B
		h = F
		goto a
	}
	iq = 0
	ir = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[216])))
	qj = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[223])))
	qk = m.Env.PyDict_SetItem(m, I, qi, qj)
	a = m.M
	if !(iq <= qk) {
		c = aA
		d = z
		e = A
		f = iq
		b = I
		g = B
		h = F
		goto a
	}
	is = 0
	it = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[217])))
	qm = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[223])))
	qn = m.Env.PyDict_SetItem(m, I, ql, qm)
	a = m.M
	if !(is <= qn) {
		c = aA
		d = z
		e = A
		f = is
		b = I
		g = B
		h = F
		goto a
	}
	iu = 0
	iv = m.G1
	qo = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[218])))
	qp = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[221])))
	qq = m.Env.PyDict_SetItem(m, I, qo, qp)
	a = m.M
	if !(iu <= qq) {
		c = aA
		d = z
		e = A
		f = iu
		b = I
		g = B
		h = F
		goto a
	}
	iw = 0
	ix = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[219])))
	qs = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[221])))
	qt = m.Env.PyDict_SetItem(m, I, qr, qs)
	a = m.M
	if !(iw <= qt) {
		c = aA
		d = z
		e = A
		f = iw
		b = I
		g = B
		h = F
		goto a
	}
	iy = m.G1
	qu = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[189])))
	qv = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[198])))
	qw = m.Env.PyDict_SetItem(m, I, qu, qv)
	a = m.M
	if qw < 0 {
		goto aQ
	}
	bJ = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[231])))
	qy = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[171])))
	qz = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[128])))
	qA = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[232])))
	al = Fn9354(m, bJ+906704, qx, qy, qz, qA)
	a = m.M
	if al == 0 {
		goto aQ
	}
	qB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+68)) = B
	iz = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iz {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = iz + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(al)+76)) = I
	iA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < iA {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = iA + 1
ci:
	iB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iB {
		goto aW
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = iC
	if iC != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aW:
	iD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < iD {
		goto aX
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = iE
	if iE != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aX:
	qC = *(*int32)(unsafe.Add(a, uint32(A)+4))
	qD = m.G16
	qE = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(qE)+uint32(_consts[195])))
	if qC != qD {
		goto cj
	}
	qF = m.Env.PyDict_SetItem(m, A, iF, al)
	a = m.M
	iG = qF
ck:
	iH = 0
	if iH <= iG {
		goto cl
	}
	i = 140
	j = z
	k = A
	l = al
	n = iH
	o = F
	goto b
cj:
	qG = m.Env.PyObject_SetItem(m, A, iF, al)
	a = m.M
	iG = qG
	goto ck
cl:
	iI = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < iI {
		goto aY
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = iJ
	if iJ != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aY:
	qH = m.G1
	qI = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[226])))
	aO = Fn9352(m, F, qI, z, A)
	a = m.M
	if aO == 0 {
		iK = 0
		i = 137
		j = z
		k = A
		l = iK
		n = iK
		o = F
		goto b
	}
	qJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	iL = 0
	iM = m.G1
	qK = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[128])))
	qL = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[226])))
	qM = m.Env.PyDict_SetItem(m, qK, qL, aO)
	a = m.M
	if iL <= qM {
		goto cf
	}
	iN = aO
	iO = iL
	goto ce
cg:
	qR = m.G1
	qS = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[193])))
	aP = Fn9348(m, qS)
	a = m.M
	if aP == 0 {
		r = 1
		s = 168
		goto c
	}
	iX = 168
	cZ = 0
	qT = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[162])))
	bi = Fn9348(m, qU)
	a = m.M
	if bi == cZ {
		c2 = iX
		c3 = aP
		c4 = cZ
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(p)+52)) = bi
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = aP
	U = m.Env.PyTuple_FromArray(m, p+48, int32(2))
	a = m.M
	if U == 0 {
		aS = iX
		aT = aP
		aU = cZ
		aV = bi
		goto j
	}
	iY = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < iY {
		goto aZ
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = iZ
	if iZ != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aZ:
	i0 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < i0 {
		goto a0
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = i1
	if i1 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
a0:
	i2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < i2 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = i2 + 1
cm:
	C = Fn9349(m, U)
	a = m.M
	if C == 0 {
		bt = 168
		bu = U
		bv = 0
		bw = U
		goto m
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < i3 {
		goto a1
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = i4
	if i4 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
a1:
	G = Fn9350(m, C)
	a = m.M
	if G != 0 {
		goto cn
	}
	i6 = 0
co:
	i = 168
	j = C
	k = U
	l = 0
	n = 0
	o = i6
	goto b
cp:
	if C == U {
		goto a2
	}
	i7 = 0
	qX = m.G1
	qY = m.Env.PyDict_SetItemString(m, D, qX+96764, U)
	a = m.M
	if i7 <= qY {
		goto a2
	}
	i = 168
	j = C
	k = U
	l = D
	n = i7
	o = G
	goto b
cn:
	c0 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[233])))
	qV = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[171])))
	qW = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[234])))
	D = Fn9351(m, G, C, i5, i5, qV, qW)
	a = m.M
	if D != 0 {
		goto cp
	}
	i6 = G
	goto co
a2:
	i8 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < i8 {
		goto a3
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = i9
	if i9 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
a3:
	aQ = 171
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		bk = aQ
		bl = C
		bm = D
		bn = G
		goto k
	}
	ja = 0
	qZ = m.G1
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[213])))
	q1 = m.G5
	q2 = m.Env.PyDict_SetItem(m, H, q0, q1)
	a = m.M
	if q2 < ja {
		i = aQ
		j = C
		k = H
		l = D
		n = ja
		o = G
		goto b
	}
	jb = 0
	q3 = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[214])))
	q5 = m.G5
	q6 = m.Env.PyDict_SetItem(m, H, q4, q5)
	a = m.M
	if q6 < jb {
		i = aQ
		j = C
		k = H
		l = D
		n = jb
		o = G
		goto b
	}
	jc = 0
	q7 = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[216])))
	q9 = m.G5
	ra = m.Env.PyDict_SetItem(m, H, q8, q9)
	a = m.M
	if ra < jc {
		i = aQ
		j = C
		k = H
		l = D
		n = jc
		o = G
		goto b
	}
	jd = 0
	rb = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[218])))
	rd = m.G5
	re = m.Env.PyDict_SetItem(m, H, rc, rd)
	a = m.M
	if re < jd {
		i = aQ
		j = C
		k = H
		l = D
		n = jd
		o = G
		goto b
	}
	c1 = 0
	rf = m.G1
	rg = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[219])))
	rh = m.G5
	ri = m.Env.PyDict_SetItem(m, H, rg, rh)
	a = m.M
	if ri < c1 {
		i = aQ
		j = C
		k = H
		l = D
		n = c1
		o = G
		goto b
	}
	J = m.Env.PyDict_New(m)
	a = m.M
	if J == 0 {
		i = aQ
		j = C
		k = H
		l = D
		n = c1
		o = G
		goto b
	}
	je = 0
	aB = 171
	jf = m.G1
	rj = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[220])))
	rk = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[228])))
	rl = m.Env.PyDict_SetItem(m, J, rj, rk)
	a = m.M
	if rl < je {
		c = aB
		d = C
		e = H
		f = D
		b = J
		g = je
		h = G
		goto a
	}
	jg = 0
	jh = m.G1
	rm = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[213])))
	rn = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[221])))
	ro = m.Env.PyDict_SetItem(m, J, rm, rn)
	a = m.M
	if ro < jg {
		c = aB
		d = C
		e = H
		f = D
		b = J
		g = jg
		h = G
		goto a
	}
	ji = 0
	jj = m.G1
	rp = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[214])))
	rq = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[222])))
	rr = m.Env.PyDict_SetItem(m, J, rp, rq)
	a = m.M
	if rr < ji {
		c = aB
		d = C
		e = H
		f = D
		b = J
		g = ji
		h = G
		goto a
	}
	jk = 0
	jl = m.G1
	rs = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[216])))
	rt = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[223])))
	ru = m.Env.PyDict_SetItem(m, J, rs, rt)
	a = m.M
	if ru < jk {
		c = aB
		d = C
		e = H
		f = D
		b = J
		g = jk
		h = G
		goto a
	}
	jm = 0
	jn = m.G1
	rv = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[218])))
	rw = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[221])))
	rx = m.Env.PyDict_SetItem(m, J, rv, rw)
	a = m.M
	if rx < jm {
		c = aB
		d = C
		e = H
		f = D
		b = J
		g = jm
		h = G
		goto a
	}
	jo = 0
	jp = m.G1
	ry = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[219])))
	rz = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[221])))
	rA = m.Env.PyDict_SetItem(m, J, ry, rz)
	a = m.M
	if rA < jo {
		c = aB
		d = C
		e = H
		f = D
		b = J
		g = jo
		h = G
		goto a
	}
	jq = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[189])))
	rC = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[198])))
	rD = m.Env.PyDict_SetItem(m, J, rB, rC)
	a = m.M
	if !(0 <= rD) {
		c = aB
		d = C
		e = H
		f = D
		b = J
		g = 0
		h = G
		goto a
	}
	bK = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[235])))
	rF = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[171])))
	rG = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[128])))
	rH = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[236])))
	am = Fn9354(m, bK+906720, rE, rF, rG, rH)
	a = m.M
	if am == 0 {
		c = aB
		d = C
		e = H
		f = D
		b = J
		g = 0
		h = G
		goto a
	}
	rI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+68)) = H
	jr = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jr {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = jr + 1
cq:
	*(*int32)(unsafe.Add(a, uint32(am)+76)) = J
	js = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < js {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = js + 1
cr:
	jt = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jt {
		goto a4
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ju
	if ju != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a4:
	jv = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jv {
		goto a5
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = jw
	if jw != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
a5:
	rJ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	rK = m.G16
	rL = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[195])))
	if rJ != rK {
		goto cs
	}
	rM = m.Env.PyDict_SetItem(m, D, jx, am)
	a = m.M
	jy = rM
ct:
	jz = 0
	if jz <= jy {
		goto cu
	}
	i = 171
	j = C
	k = jz
	l = D
	n = am
	o = G
	goto b
cs:
	rN = m.Env.PyObject_SetItem(m, D, jx, am)
	a = m.M
	jy = rN
	goto ct
cu:
	jA = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < jA {
		goto a6
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = jB
	if jB != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
a6:
	rO = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[233])))
	aR = Fn9352(m, G, rP, C, D)
	a = m.M
	if aR == 0 {
		jC = 0
		i = 168
		j = C
		k = jC
		l = D
		n = jC
		o = G
		goto b
	}
	rQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	jD = 0
	jE = m.G1
	rR = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[128])))
	rS = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[233])))
	rT = m.Env.PyDict_SetItem(m, rR, rS, aR)
	a = m.M
	if !(jD <= rT) {
		i = 168
		j = C
		k = jD
		l = D
		n = aR
		o = G
		goto b
	}
	jF = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < jF {
		goto a7
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = jG
	if jG != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
a7:
	jH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < jH {
		goto a8
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = jI
	if jI != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a8:
	jJ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jJ {
		goto a9
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jK
	if jK != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a9:
	jL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < jL {
		goto ba
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = jM
	if jM != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ba:
	bj = m.Env.PyDict_New(m)
	a = m.M
	if bj == 0 {
		goto f
	}
	jN = 0
	jO = m.G1
	rU = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[128])))
	rV = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[237])))
	rW = m.Env.PyDict_SetItem(m, rU, rV, bj)
	a = m.M
	if !(jN <= rW) {
		aS = 1
		aT = bj
		aU = jN
		aV = 0
		goto j
	}
	jP = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < jP {
		goto g
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = jQ
	if jQ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	goto g
bf:
	r4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if r4 != 0 {
		goto g
	}
	r5 = m.G1
	r6 = m.G3
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)))
	m.Env.PyErr_SetString(m, r7, r5+49334)
	a = m.M
	goto g
bh:
	ko = 0
	goto bi
}
