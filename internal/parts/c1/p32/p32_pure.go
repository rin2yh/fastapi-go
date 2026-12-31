//go:build !arm64 && !amd64

package p32

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p31"
	"unsafe"
)

func Fn1148(m *base.Module, l0 int32) int32 {
	a := m.M
	var aI, or, b, fe, ff, os, du, ot, bl, fg, fh, ou, ov, ow, fi, dv int32
	var ag, ox, oy, cd, dw, fj, fk, fl, fm, fn, aJ, fo, fp, fq, c, fr int32
	var fs, dx, ft, fu, fv, dy, bm, oz, oA, oB, oC, fw, fx, fy, oD, fz int32
	var oE, fA, oF, oG, r, bn, ax, fB, oH, dz, oI, bo, fC, fD, oJ, oK int32
	var oL, fE, S, oM, fF, oN, fG, oO, oP, G, dA, fH, fI, oQ, oR, ce int32
	var dB, fJ, fK, fL, fM, aK, bp, fN, fO, oS, oT, oU, fP, fQ, fR, fS int32
	var dC, T, oV, oW, fT, cf, fU, oX, fV, oY, oZ, o0, dD, cg, fW, fX int32
	var fY, fZ, f0, f1, f2, f3, v, ah, o1, dE, ay, o2, f4, dF, f5, dG int32
	var f6, o3, f7, f8, f9, o4, dH, o5, bq, ga, gb, o6, o7, o8, dI, dJ int32
	var dK, ai, o9, pa, ch, ci, gc, gd, ge, gf, br, gg, aL, gh, p, gi int32
	var gj, cj, gk, gl, gm, pb, pc, gn, gp, ck, gq, pd, gr, cl, gs, gt int32
	var bs, pe, pf, pg, ph, dL, gu, gv, pi, pj, pk, dM, bt, gw, bu, gx int32
	var dN, dO, gy, gz, gA, s, gB, gC, dP, pl, dQ, aj, bv, gD, gE, gF int32
	var gG, pm, gH, gI, pn, po, pp, pq, pr, gJ, gK, e, d, gL, gM, gN int32
	var cm, gO, gP, gQ, cn, gR, gS, gT, co, gU, gV, dR, ps, pt, gW, cp int32
	var gX, pu, gY, pv, pw, px, cq, gZ, g0, py, pz, pA, g1, pB, g2, g3 int32
	var g4, cr, j, g5, g6, pC, g7, pD, pE, pF, pG, bw, dS, g8, g9, pH int32
	var ha, pI, pJ, pK, pL, pM, hb, pN, hc, pO, bx, hd, pP, he, by, hf int32
	var hg, hh, pQ, hi, pR, hj, pS, pT, dT, az, hk, hl, pU, dU, pV, bz int32
	var hm, hn, pW, pX, pY, ho, U, pZ, hp, p0, hq, p1, p2, H, dV, hr int32
	var hs, p3, p4, cs, ct, ht, hu, hv, hw, bA, aM, hx, hy, p5, p6, I int32
	var hz, hA, hB, hC, hD, hE, J, p7, p8, hF, cu, hG, p9, hH, qa, qb int32
	var qc, dW, cv, hI, hJ, hK, hL, hM, hN, hO, qd, hP, hQ, qe, hR, qf int32
	var hS, qg, qh, w, cw, hT, hU, qi, qj, V, hV, dX, hW, hX, hY, hZ int32
	var cx, qk, ql, aA, h0, h1, h2, qm, h3, qn, h4, qo, qp, h5, dY, h6 int32
	var h7, qq, qr, aN, dZ, d0, qs, qt, aO, h8, h9, ia, qu, ib, ic, d1 int32
	var id, ie, ig, qv, qw, qx, qy, qz, qA, qB, K, ih, ii, cy, aB, qC int32
	var qD, W, qE, qF, cz, cA, ij, ik, il, im, bB, in, d2, io, q, ip int32
	var iq, bC, ir, qG, qH, is, it, cB, iu, qI, iv, d3, iw, ix, bD, qJ int32
	var qK, qL, qM, d4, iy, iz, qN, qO, qP, bE, iA, d5, iB, d6, iC, iD int32
	var iE, t, iF, iG, d7, qQ, d8, aP, d9, iH, iI, iJ, iK, qR, iL, iM int32
	var qS, qT, qU, qV, qW, iN, iO, X, iP, iQ, ea, u, iR, iS, cC, qX int32
	var qY, qZ, q0, q1, iT, q2, iU, q3, q4, x, cD, iV, eb, q5, q6, Y int32
	var iW, ec, iX, iY, iZ, i0, cE, q7, q8, aC, i1, i2, i3, q9, i4, ra int32
	var i5, rb, rc, i6, i7, i8, i9, rd, re, rf, rg, ja, jb, jc, jd, cF int32
	var k, je, rh, jf, ri, rj, rk, rl, bF, ed, jg, jh, rm, ji, rn, ro int32
	var rp, rq, rr, jj, rs, jk, rt, bG, jl, jm, ru, jn, cG, jo, jp, ee int32
	var rv, jq, rw, jr, rx, ry, ef, bH, cH, rz, rA, ak, rB, js, rC, jt int32
	var rD, rE, y, ju, jv, rF, cI, jw, cJ, rG, rH, al, jx, rI, rJ, jy int32
	var rK, rL, rM, rN, rO, rP, aQ, bI, jz, jA, eg, eh, jB, jC, cK, aD int32
	var cL, cM, rQ, rR, jD, jE, jF, jG, ei, bJ, cN, rS, jH, jI, jJ, jK int32
	var jL, rT, jM, rU, jN, rV, rW, jO, jP, jQ, rX, jR, rY, jS, rZ, r0 int32
	var jT, jU, ej, jV, r1, r2, am, r3, r4, bK, bL, jW, jX, ek, el, jY int32
	var jZ, bM, aE, cO, cP, bN, j0, j1, j2, j3, j4, r5, r6, aR, em, en int32
	var r7, r8, aS, j5, j6, j7, r9, j8, j9, bO, sa, sb, Z, bP, ka, kb int32
	var kc, sc, sd, se, sf, sg, sh, si, bQ, sj, sk, aT, aU, kd, ke, eo int32
	var ep, kf, kg, aF, bR, cQ, cR, aV, kh, ki, kj, kk, cS, sl, kl, km int32
	var kn, eq, er, es, ko, kp, kq, kr, ks, kt, l, n, aW, aX, aY, ku int32
	var kv, kw, kx, ky, kz, cT, aZ, a0, a1, sm, sn, so, bS, kA, a2, kB int32
	var a3, kC, cU, bT, kD, kE, sp, sq, an, sr, kF, ss, kG, st, su, aG int32
	var kH, kI, kJ, sv, kK, kL, a4, et, kM, sw, kN, sx, sy, eu, sz, sA int32
	var ao, sB, kO, sC, kP, sD, sE, L, kQ, kR, sF, cV, kS, kT, sG, sH int32
	var ap, kU, sI, sJ, kV, sK, sL, sM, sN, kW, sO, sP, ev, ew, kX, kY int32
	var kZ, k0, k1, ex, bU, k2, a5, k3, k4, k5, k6, k7, cW, sQ, k8, k9 int32
	var la, lb, ey, lc, sR, sS, aq, sT, sU, bV, bW, ld, le, ez, eA, lf int32
	var lg, aH, bX, cX, cY, cZ, lh, li, lj, lk, ll, lm, eB, ln, lo, eC int32
	var lp, lq, eD, lr, ls, sV, sW, sX, eE, eF, lt, lu, lv, a6, a7, a8 int32
	var a9, sY, sZ, s0, lw, lx, ly, s1, eG, s2, bY, lz, lA, s3, s4, s5 int32
	var lB, eH, ar, s6, s7, c0, c1, lC, lD, lE, lF, lG, lH, bZ, lI, b0 int32
	var c2, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT, lU, c3, f, g int32
	var eI, eJ, eK, lV, z, A, c4, lW, lX, lY, lZ, c5, l1, l2, l3, l4 int32
	var as, eL, l5, ba, l6, bb, l7, aa, i, l8, s8, eM, s9, b1, l9, ma int32
	var ta, tb, tc, mb, ab, td, mc, te, md, tf, tg, o, me, mf, mg, th int32
	var ti, tj, tk, mh, tl, mi, eN, mj, eO, eP, mk, ml, eQ, mm, tm, b2 int32
	var mn, eR, eS, mo, tn, mp, eT, bc, to, tp, tq, c6, eU, mq, eV, mr int32
	var tr, ms, eW, mt, ts, mu, b3, eX, tt, c7, mv, mw, tu, tv, c8, mx int32
	var my, mz, mA, mB, mC, bd, eY, mD, tw, mE, tx, ty, h, mF, tz, eZ int32
	var tA, b4, mG, mH, tB, tC, tD, mI, ac, tE, mJ, tF, mK, tG, tH, N int32
	var mL, mM, tI, be, mN, tJ, tK, e0, at, mO, mP, mQ, mR, tL, tM, mS int32
	var tN, tO, tP, tQ, tR, tS, c9, e1, mT, mU, mV, mW, mX, b5, bf, mY int32
	var B, mZ, m0, m1, m2, m3, m4, m5, tT, tU, m6, da, m7, tV, m8, tW int32
	var tX, tY, m9, db, na, nb, nc, nd, ne, nf, ng, tZ, e2, t0, b6, nh int32
	var ni, t1, t2, t3, nj, e3, au, t4, t5, dc, e4, nk, nl, nm, nn, b7 int32
	var bg, no, np, dd, nq, nr, ns, nt, nu, e5, nv, nw, nx, e6, ny, nz int32
	var e7, nA, nB, e8, nC, nD, nE, de, t6, nF, df, dg, nG, nH, nI, nJ int32
	var b8, nK, nL, bh, bi, nM, nN, nO, nP, nQ, O, P, Q, R, nR, dh int32
	var t7, di, dj, nS, nT, nU, nV, nW, nX, nY, bj, bk, nZ, n0, n1, e9 int32
	var ad, C, D, ae, af, E, F, av, dk, n2, n3, n4, n5, dl, n6, n7 int32
	var n8, n9, dm, oa, ob, oc, od, oe, of, dn, og, oh, oi, fa, oj, ok int32
	var fb, ol, t8, do, dp, fc, fd, dq, om, b9, ca, cb, dr, ds, dt, on int32
	var oo, aw, cc, op, oq int32
	_, _, _, _, _, _, _, _, _, _, _, _ = ph, pk, pp, qz, qM, qP, qU, rN, sg, sN, tv, tQ
	aI = 0
	or = m.G0
	b = or - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aI
	fe = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fe {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fe + 1
ck:
	ff = m.G1
	os = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[0])))
	du = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[1])))
	ot = *(*int32)(unsafe.Add(a, uint32(du)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, os, du, ot)
	a = m.M
	if bl == 0 {
		goto cl
	}
	fg = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fg {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = fg + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bl
	ag = bl
cn:
	ox = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	oy = m.G32
	if ox == oy {
		goto co
	}
	fn = ag
	aJ = 0
	fo = b + 172
	fp = -2147483648
cp:
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fq
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aJ
	c = Fn772(m, fn, fo, fp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	if aJ == fq {
		goto x
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fr {
		goto x
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fs
	if fs != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
x:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+200))
	ft = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < ft {
		goto at
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = fu
	if fu != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
at:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fv
	if c != 0 {
		goto cq
	}
	dy = fv
au:
	bm = 0
	ad = l0
	C = dy
	D = bm
	ae = bm
	af = bm
	E = bm
	F = bm
	av = 2710
e:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if dk == 0 {
		goto y
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < n2 {
		goto y
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = n3
	if n3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
y:
	if D == 0 {
		goto z
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < n4 {
		goto z
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = n5
	if n5 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
z:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if dl == 0 {
		goto A
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < n6 {
		goto A
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = n7
	if n7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
A:
	if E == 0 {
		goto B
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < n8 {
		goto B
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = n9
	if n9 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
B:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if dm == 0 {
		goto C
	}
	oa = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < oa {
		goto C
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = ob
	if ob != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
C:
	if F == 0 {
		goto D
	}
	oc = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < oc {
		goto D
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = od
	if od != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
D:
	if C == 0 {
		goto E
	}
	oe = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < oe {
		goto E
	}
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = of
	if of != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
E:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if dn == 0 {
		goto F
	}
	og = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < og {
		goto F
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = oh
	if oh != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
F:
	oi = m.G1
	Fn780(m, oi+44005, av, oi+2244)
	a = m.M
	fa = 0
	if ae == fa {
		b9 = ad
		ca = fa
		cb = af
		goto G
	}
	oj = ad
	ok = fa
	fb = ae
	ol = af
cr:
	t8 = *(*int32)(unsafe.Add(a, uint32(fb)))
	do = oj
	dp = ok
	fc = t8
	fd = fb
	dq = ol
cs:
	if 1073741823 < fc {
		b9 = do
		ca = dp
		cb = dq
		goto G
	}
	om = fc + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = om
	if om != 0 {
		b9 = do
		ca = dp
		cb = dq
		goto G
	}
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
	b9 = do
	ca = dp
	cb = dq
G:
	if cb == 0 {
		aw = b9
		cc = ca
		goto n
	}
	dr = b9
	ds = ca
	dt = cb
ct:
	on = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < on {
		aw = dr
		cc = ds
		goto n
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = oo
	if oo != 0 {
		aw = dr
		cc = ds
		goto n
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
	aw = dr
	cc = ds
n:
	if aw == 0 {
		goto H
	}
	op = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < op {
		goto H
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = oq
	if oq != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
H:
	m.G0 = b + 208
	return cc
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	oz = m.G26
	if l0 == oz {
		goto av
	}
	oA = m.G14
	if l0 == oA {
		goto av
	}
	oB = m.G5
	if l0 != oB {
		goto cu
	}
av:
	oC = m.G26
	fy = base.B2i32(l0 == oC)
cv:
	if fy != 0 {
		goto cw
	}
	oD = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[2])))
	oE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(oE)+72))
	if fA == 0 {
		goto cx
	}
	oF = m.T0[fA].(func(*base.Module, int32, int32) int32)(m, c, fz)
	a = m.M
	r = oF
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = r
	bn = 0
	ax = 2712
	if r == bn {
		bj = bn
		bk = ax
		goto f
	}
	fB = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[0])))
	dz = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[3])))
	oI = *(*int32)(unsafe.Add(a, uint32(dz)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, oH, dz, oI)
	a = m.M
	if bo == 0 {
		goto cz
	}
	fC = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fC {
		S = bo
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = fC + 1
	S = bo
aw:
	oM = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[4])))
	oN = *(*int32)(unsafe.Add(a, uint32(S)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(oN)+72))
	if fG == 0 {
		goto cA
	}
	oO = m.T0[fG].(func(*base.Module, int32, int32) int32)(m, S, fF)
	a = m.M
	G = oO
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = G
	if G != 0 {
		goto cC
	}
	dA = 0
	ad = l0
	C = bn
	D = dA
	ae = c
	af = dA
	E = S
	F = dA
	av = ax
	goto e
cl:
	fh = m.Env.PyErr_Occurred(m)
	a = m.M
	if fh == 0 {
		goto ax
	}
	ou = m.G20
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	ow = m.Env.PyErr_GivenExceptionMatches(m, fh, ov)
	a = m.M
	if ow != 0 {
		goto cD
	}
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fi
	dy = fi
	goto au
ax:
	dv = Fn783(m, du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dv
	if dv != 0 {
		ag = dv
		goto cn
	}
	dy = 0
	goto au
cD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ax
co:
	cd = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	fj = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < fj {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = fj + 1
cE:
	fk = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < fk {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = fk + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cd
	fl = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fl {
		goto ay
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fm
	if fm != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ay:
	fn = cd
	aJ = dw
	fo = b + 168
	fp = 1
	goto cp
az:
	e9 = 0
	ad = l0
	C = nZ
	D = e9
	ae = c
	af = e9
	E = e9
	F = n0
	av = n1
	goto e
f:
	nZ = bj
	n0 = 0
	n1 = bk
	goto az
cu:
	fw = 0
	fx = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	if fw <= fx {
		fy = fx
		goto cv
	}
	bj = fw
	bk = 2711
	goto f
c:
	nR = *(*int32)(unsafe.Add(a, uint32(ah)+92))
	dh = *(*int32)(unsafe.Add(a, uint32(nR)))
	t7 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(nR))) = t7
	di = *(*int32)(unsafe.Add(a, uint32(b)+184))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if dh == 0 {
		goto I
	}
	nS = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < nS {
		goto I
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = nT
	if nT != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
I:
	if dj == 0 {
		goto J
	}
	nU = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < nU {
		goto J
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = nV
	if nV != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
J:
	nW = 0
	if di == nW {
		goto K
	}
	nX = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < nX {
		goto K
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = nY
	if nY != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
K:
	ad = l0
	C = O
	D = P
	ae = c
	af = 0
	E = Q
	F = nW
	av = R
	goto e
aA:
	nQ = 0
	O = nO
	P = nQ
	Q = nQ
	R = nP
	goto c
aB:
	nO = 0
	nP = 2717
	goto aA
aC:
	nN = 0
	O = nN
	P = bd
	Q = nN
	R = nM
	goto c
aD:
	O = 0
	P = bd
	Q = h
	R = 2718
	goto c
g:
	oj = bh
	ok = c
	fb = c
	ol = bi
	goto cr
d:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if c4 == 0 {
		goto L
	}
	lW = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < lW {
		goto L
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = lX
	if lX != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
L:
	if A == 0 {
		goto M
	}
	lY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < lY {
		goto M
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = lZ
	if lZ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
M:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if c5 == 0 {
		goto N
	}
	l1 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < l1 {
		goto N
	}
	l2 = l1 + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = l2
	if l2 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
N:
	if z == 0 {
		goto O
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < l3 {
		goto O
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = l4
	if l4 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
O:
	as = *(*int32)(unsafe.Add(a, uint32(ah)+88))
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(ah)+88)) = eL
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eL
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eL
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = as
	if as != 0 {
		goto cG
	}
	l5 = 0
	aa = l5
	i = l5
P:
	l8 = m.G1
	s8 = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[0])))
	eM = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[3])))
	s9 = *(*int32)(unsafe.Add(a, uint32(eM)+12))
	b1 = m.Env.X_PyDict_GetItem_KnownHash(m, s8, eM, s9)
	a = m.M
	if b1 == 0 {
		goto cH
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < l9 {
		ab = b1
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = l9 + 1
	ab = b1
aE:
	td = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[5])))
	te = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	md = *(*int32)(unsafe.Add(a, uint32(te)+72))
	if md == 0 {
		goto cI
	}
	tf = m.T0[md].(func(*base.Module, int32, int32) int32)(m, ab, mc)
	a = m.M
	o = tf
cJ:
	if o != 0 {
		goto cK
	}
	me = 0
	O = me
	P = ab
	Q = me
	R = 2717
	goto c
Q:
	lV = 0
	ad = d
	C = eI
	D = lV
	ae = c
	af = e
	E = lV
	F = eJ
	av = eK
	goto e
a:
	eI = f
	eJ = 0
	eK = g
	goto Q
o:
	f = 0
	g = c3
	goto a
aF:
	do = lS
	dp = c
	fc = lT
	fd = c
	dq = lU
	goto cs
cw:
	v = b + 172
	ah = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	o1 = *(*int32)(unsafe.Add(a, uint32(ah)+92))
	dE = o1
cL:
	ay = *(*int32)(unsafe.Add(a, uint32(dE)))
	if ay == 0 {
		goto cM
	}
	o2 = m.G5
	if ay != o2 {
		goto cN
	}
cM:
	f4 = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	if f4 != 0 {
		dE = f4
		goto cL
	}
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dF
	f7 = dF
cO:
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = f8
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = f7
	f9 = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[0])))
	dH = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[6])))
	o5 = *(*int32)(unsafe.Add(a, uint32(dH)+12))
	bq = m.Env.X_PyDict_GetItem_KnownHash(m, o4, dH, o5)
	a = m.M
	if bq == f8 {
		goto cP
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ga {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = ga + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bq
	ai = bq
cR:
	o9 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	pa = m.G32
	if o9 == pa {
		goto cS
	}
	br = ai
	gg = -2147483647
	aL = 0
	gh = v
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aL
	p = Fn772(m, br, gh, gg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = p
	if aL == 0 {
		goto R
	}
	gi = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gi {
		goto R
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gj
	if gj != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
R:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cj
	gk = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gk {
		goto aG
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gl
	if gl != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aG:
	if p == 0 {
		dM = cj
		goto S
	}
	gm = *(*int32)(unsafe.Add(a, uint32(p)+4))
	pb = m.G13
	if gm == pb {
		goto cU
	}
	pc = m.G11
	if gm != pc {
		goto cV
	}
	gn = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if gn != 2 {
		bs = gn
		goto aH
	}
	gp = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(gp)))
	gq = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < gq {
		gr = gp
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = gq + 1
	pd = *(*int32)(unsafe.Add(a, uint32(p)+12))
	gr = pd
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(gr)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < gs {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = gs + 1
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cl
	dN = ck
	dO = cl
aI:
	gy = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gy {
		goto aJ
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gz
	if gz != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	e = dN
	d = dO
T:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	gL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gL {
		goto aK
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = gM
	if gM != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aK:
	gN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gN
	cm = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cm == gN {
		goto U
	}
	gO = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < gO {
		goto U
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = gP
	if gP != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
U:
	gQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = gQ
	cn = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if cn == gQ {
		goto V
	}
	gR = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < gR {
		goto V
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = gS
	if gS != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
V:
	gT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gT
	co = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if co == gT {
		goto W
	}
	gU = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < gU {
		goto W
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = gV
	if gV != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
W:
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dR
	ps = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pt = m.G11
	if ps != pt {
		goto cY
	}
	gW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gW <= cp {
		goto aL
	}
	if cp <= gW>>1 {
		goto aL
	}
	gX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gX {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = gX + 1
cZ:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cp + 1
	pu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(pu+cp<<2))) = e
p:
	py = m.G5
	pz = m.G14
	pA = m.G26
	g1 = base.B2i32(d == pA) | (base.B2i32(d == pz) | base.B2i32(d == py))
	if g1 != 1 {
		goto c0
	}
	pB = m.G26
	g4 = base.B2i32(d == pB)
c1:
	if g4 == 0 {
		goto c2
	}
	cr = 0
	j = Fn948(m, d, cr, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = j
	g5 = 2725
	if j == cr {
		f = cr
		g = g5
		goto a
	}
	g6 = 0
	pC = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[7])))
	if j == g7 {
		by = g6
		goto q
	}
	pD = m.G5
	if j != pD {
		goto c3
	}
	by = 1
q:
	hf = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hf {
		goto aM
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hg
	if hg != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aM:
	hh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = hh
	if by == hh {
		goto c4
	}
c2:
	pQ = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[2])))
	pR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(pR)+72))
	if hj == 0 {
		goto c5
	}
	pS = m.T0[hj].(func(*base.Module, int32, int32) int32)(m, c, hi)
	a = m.M
	dT = pS
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dT
	az = 2726
	if dT != 0 {
		goto c7
	}
	eI = 0
	eJ = dR
	eK = az
	goto Q
cx:
	oG = m.Env.PyObject_GetAttr(m, c, fz)
	a = m.M
	r = oG
	goto cy
cz:
	fD = m.Env.PyErr_Occurred(m)
	a = m.M
	if fD == 0 {
		goto c8
	}
	oJ = m.G20
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	oL = m.Env.PyErr_GivenExceptionMatches(m, fD, oK)
	a = m.M
	if oL == 0 {
		bj = bn
		bk = ax
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c8:
	fE = Fn783(m, dz)
	a = m.M
	if fE == 0 {
		bj = bn
		bk = ax
		goto f
	}
	S = fE
	goto aw
cA:
	oP = m.Env.PyObject_GetAttr(m, S, fF)
	a = m.M
	G = oP
	goto cB
cC:
	fH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fH {
		goto aN
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fI
	if fI != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aN:
	oQ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	oR = m.G32
	if oQ == oR {
		goto c9
	}
	aK = 0
	bp = G
	fN = b + 172
	fO = -2147483647
da:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aK
	oS = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = oT
	oU = Fn772(m, bp, fN, fO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = oU
	if aK == 0 {
		goto X
	}
	fP = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fP {
		goto X
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fQ
	if fQ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
X:
	fR = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fR {
		goto aO
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fS
	if fS != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aO:
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dC
	T = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if T == dC {
		bj = dC
		bk = ax
		goto f
	}
	oV = *(*int32)(unsafe.Add(a, uint32(r)+4))
	oW = m.G11
	if oV != oW {
		goto db
	}
	fT = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if fT <= cf {
		goto aP
	}
	if cf <= fT>>1 {
		goto aP
	}
	fU = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fU {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = fU + 1
dc:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = cf + 1
	oX = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(oX+cf<<2))) = T
r:
	fY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fY {
		goto aQ
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fZ
	if fZ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	f0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < f0 {
		goto aR
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = f1
	if f1 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	f2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if f2 <= 1073741823 {
		goto dd
	}
	aw = l0
	cc = c
	goto n
c9:
	ce = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(G)+12))
	fJ = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < fJ {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = fJ + 1
de:
	fK = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < fK {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = fK + 1
df:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ce
	fL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fL {
		goto aS
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fM
	if fM != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aS:
	aK = dB
	bp = ce
	fN = b + 168
	fO = 2
	goto da
db:
	oZ = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = r
	dD = 0
	cg = m.Env.PyObject_VectorcallMethod(m, o0, b+168, int32(-2147483646), dD)
	a = m.M
	if cg == dD {
		bj = dD
		bk = ax
		goto f
	}
	fW = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < fW {
		goto r
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = fX
	if fX != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
	goto r
aP:
	fV = 0
	oY = m.Env.PyList_Append(m, r, T)
	a = m.M
	if fV <= oY {
		goto r
	}
	nZ = 0
	n0 = fV
	n1 = ax
	goto az
dd:
	f3 = f2 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = f3
	lS = l0
	lT = f3
	lU = 0
	goto aF
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ay
	f5 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < f5 {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = f5 + 1
dg:
	dG = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dG
	f6 = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < f6 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = f6 + 1
dh:
	o3 = m.Env.PyException_GetTraceback(m, ay)
	a = m.M
	f7 = o3
	goto cO
cP:
	gb = m.Env.PyErr_Occurred(m)
	a = m.M
	if gb == 0 {
		goto aT
	}
	o6 = m.G20
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	o8 = m.Env.PyErr_GivenExceptionMatches(m, gb, o7)
	a = m.M
	if o8 != 0 {
		goto di
	}
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dI
	z = dI
	A = dI
	goto d
aT:
	dJ = Fn783(m, dH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dJ
	dK = 0
	if dJ == dK {
		z = dK
		A = dK
		goto d
	}
	ai = dJ
	goto cR
di:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aT
cS:
	ch = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	gc = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < gc {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = gc + 1
dj:
	gd = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < gd {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = gd + 1
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ci
	ge = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ge {
		goto aU
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gf
	if gf != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aU:
	br = ci
	gg = 2
	aL = ch
	gh = b + 168
	goto cT
cV:
	gA = 0
	s = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if s == gA {
		z = cj
		A = gA
		goto d
	}
	gB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gB {
		goto aV
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gC
	if gC != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aV:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dP
	pl = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(pl)+112))
	aj = m.T0[dQ].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if aj == dP {
		gD = dP
		goto dl
	}
	bv = m.T0[dQ].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bv
	if bv != 0 {
		goto dm
	}
	gD = 1
dl:
	gE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gE {
		goto aW
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gF
	if gF != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aW:
	gG = 0
	pm = Fn1035(m)
	a = m.M
	if pm != 0 {
		z = aj
		A = gG
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gD
	gH = m.G1
	if aj != 0 {
		goto dn
	}
	gI = 29040
do:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gH + gI
	pn = m.G34
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	pp = m.Env.PyErr_Format(m, po, gH+55460, b+160)
	a = m.M
	z = aj
	A = gG
	goto d
dp:
	bt = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bt
	gw = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gw {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = gw + 1
dq:
	bu = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bu
	gx = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gx {
		dN = bt
		dO = bu
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = gx + 1
	dN = bt
	dO = bu
	goto aI
S:
	z = dM
	A = 0
	goto d
aH:
	if bs < 3 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 2
	pe = m.G1
	pf = m.G34
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	ph = m.Env.PyErr_Format(m, pg, pe+106415, b+128)
	a = m.M
	z = cj
	A = 0
	goto d
cU:
	gt = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if gt == 2 {
		goto dp
	}
	bs = gt
	goto aH
dr:
	dL = 0
	if bs < dL {
		dM = dL
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bs
	gu = m.G1
	if bs == 1 {
		goto ds
	}
	gv = 29040
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gu + gv
	pi = m.G34
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	pk = m.Env.PyErr_Format(m, pj, gu+55460, b+144)
	a = m.M
	dM = dL
	goto S
ds:
	gv = 106951
	goto dt
dm:
	pq = m.T0[dQ].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	pr = Fn1038(m, pq, 2)
	a = m.M
	if 0 <= pr {
		goto du
	}
	z = aj
	A = s
	goto d
dn:
	gI = 106951
	goto do
du:
	gJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gJ {
		e = aj
		d = bv
		goto T
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gK
	if gK != 0 {
		e = aj
		d = bv
		goto T
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	e = aj
	d = bv
	goto T
cY:
	pw = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	cq = m.Env.PyObject_VectorcallMethod(m, px, b+168, int32(-2147483646), int32(0))
	a = m.M
	if cq != 0 {
		goto dv
	}
	eI = 0
	eJ = dR
	eK = 2722
	goto Q
aL:
	gY = 0
	pv = m.Env.PyList_Append(m, c, e)
	a = m.M
	if gY <= pv {
		goto p
	}
	f = gY
	g = 2722
	goto a
dv:
	gZ = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < gZ {
		goto p
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = g0
	if g0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
	goto p
c0:
	g2 = 0
	g3 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if g2 <= g3 {
		g4 = g3
		goto c1
	}
	f = g2
	g = 2725
	goto a
aX:
	if lw == 0 {
		goto aY
	}
	lx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = lx
	ly = m.G1
	s1 = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[0])))
	eG = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[10])))
	s2 = *(*int32)(unsafe.Add(a, uint32(eG)+12))
	bY = m.Env.X_PyDict_GetItem_KnownHash(m, s1, eG, s2)
	a = m.M
	if bY == lx {
		goto dw
	}
	lz = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < lz {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = lz + 1
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bY
	ar = bY
dy:
	s6 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	s7 = m.G32
	if s6 == s7 {
		goto dz
	}
	lG = -2147483646
	lH = 0
	bZ = ar
	lI = v
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = lH
	b0 = Fn772(m, bZ, lI, lG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b0
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if c2 == 0 {
		goto Y
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < lJ {
		goto Y
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = lK
	if lK != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
Y:
	lL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = lL
	lM = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < lM {
		goto aZ
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = lN
	if lN != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	if b0 != 0 {
		goto dB
	}
	f = lL
	g = 2729
	goto a
c4:
	qe = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[11])))
	qf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(qf)+72))
	if hS == 0 {
		goto dC
	}
	qg = m.T0[hS].(func(*base.Module, int32, int32) int32)(m, e, hR)
	a = m.M
	w = qg
dD:
	cw = 2731
	if w == 0 {
		c3 = cw
		goto o
	}
	hT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hT {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = hT + 1
dE:
	hU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hU
	qi = m.G1
	qj = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = w
	V = m.Env.PyObject_VectorcallMethod(m, qj, b+168, int32(-2147483647), hU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = V
	hV = *(*int32)(unsafe.Add(a, uint32(w)))
	if hV < 1073741824 {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
Z:
	if V == 0 {
		c3 = cw
		goto o
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hZ {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = hZ + 1
dG:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = V
	qk = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[13])))
	aA = m.Env.PyObject_VectorcallMethod(m, ql, b+168, int32(-2147483647), cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aA
	Fn746(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cx
	h0 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < h0 {
		goto a0
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = h1
	if h1 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a0:
	h2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = h2
	if aA == h2 {
		f = cx
		g = cw
		goto a
	}
	qm = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[14])))
	qn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(qn)+76))
	if h4 == 0 {
		goto dH
	}
	qo = m.T0[h4].(func(*base.Module, int32, int32, int32) int32)(m, c, h3, aA)
	a = m.M
	h5 = qo
dI:
	dY = 0
	if h5 < dY {
		f = dY
		g = cw
		goto a
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < h6 {
		goto a1
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = h7
	if h7 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
a1:
	qq = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[15])))
	aN = Fn769(m, qr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aN
	dZ = 2732
	if aN == 0 {
		f = dY
		g = dZ
		goto a
	}
	d0 = 0
	qs = m.G1
	qt = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[16])))
	aO = Fn779(m, aN, qt, d0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aO
	if aO == d0 {
		f = d0
		g = dZ
		goto a
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < h8 {
		goto a2
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = h9
	if h9 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
a2:
	ia = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ia
	qu = Fn1026(m, c, aO)
	a = m.M
	if qu == -1 {
		f = ia
		g = dZ
		goto a
	}
	ib = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ib {
		goto a3
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ic
	if ic != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
a3:
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d1
	id = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ie = *(*int32)(unsafe.Add(a, uint32(id)+56))
	if ie == d1 {
		goto dJ
	}
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+4))
	if ig != 0 {
		goto dK
	}
dJ:
	qv = *(*int32)(unsafe.Add(a, uint32(id)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = qv
	qw = m.G1
	qx = m.G16
	qy = *(*int32)(unsafe.Add(a, uint32(qx)))
	qz = m.Env.PyErr_Format(m, qy, qw+71358, b+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	f = d1
	g = 2733
	goto a
c3:
	pE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	pF = m.G33
	if pE != pF {
		goto dL
	}
	pG = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if pG != 1 {
		goto dM
	}
	bw = *(*int32)(unsafe.Add(a, uint32(j)+16))
	dS = bw & 32
	g8 = int32(uint32(bw)>>2) & 7
	if g8 == 1 {
		goto dN
	}
	if g8 != 2 {
		goto dO
	}
	if dS == 0 {
		goto dP
	}
	if bw&64 != 0 {
		goto dQ
	}
	g9 = 28
dR:
	pH = int32(*(*uint16)(unsafe.Add(a, uint32(j+g9))))
	bx = pH
s:
	if bx == 47 {
		by = g6
		goto q
	}
dM:
	by = 1
	goto q
dL:
	hd = 0
	pP = m.Env.PyObject_RichCompare(m, j, g7, int32(3))
	a = m.M
	he = Fn963(m, pP)
	a = m.M
	if he < hd {
		f = hd
		g = g5
		goto a
	}
	by = he
	goto q
dO:
	if dS == 0 {
		goto dS
	}
	if bw&64 != 0 {
		goto dT
	}
	hb = 28
dU:
	hc = j + hb
dV:
	pO = *(*int32)(unsafe.Add(a, uint32(hc)))
	bx = pO
	goto s
dP:
	pL = *(*int32)(unsafe.Add(a, uint32(j)+28))
	pM = int32(*(*uint16)(unsafe.Add(a, uint32(pL))))
	bx = pM
	goto s
dN:
	if dS == 0 {
		goto dW
	}
	if bw&64 != 0 {
		goto dX
	}
	ha = 28
dY:
	pI = int32(*(*uint8)(unsafe.Add(a, uint32(j+ha))))
	bx = pI
	goto s
dQ:
	g9 = 20
	goto dR
dW:
	pJ = *(*int32)(unsafe.Add(a, uint32(j)+28))
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(pJ))))
	bx = pK
	goto s
dX:
	ha = 20
	goto dY
dS:
	pN = *(*int32)(unsafe.Add(a, uint32(j)+28))
	hc = pN
	goto dV
dT:
	hb = 20
	goto dU
c5:
	pT = m.Env.PyObject_GetAttr(m, c, hi)
	a = m.M
	dT = pT
	goto c6
c7:
	hk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = hk
	hl = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[0])))
	dU = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[3])))
	pV = *(*int32)(unsafe.Add(a, uint32(dU)+12))
	bz = m.Env.X_PyDict_GetItem_KnownHash(m, pU, dU, pV)
	a = m.M
	if bz == hk {
		goto dZ
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hm {
		U = bz
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = hm + 1
	U = bz
a4:
	pZ = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[17])))
	p0 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	hq = *(*int32)(unsafe.Add(a, uint32(p0)+72))
	if hq == 0 {
		goto d0
	}
	p1 = m.T0[hq].(func(*base.Module, int32, int32) int32)(m, U, hp)
	a = m.M
	H = p1
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = H
	if H != 0 {
		goto d2
	}
	dV = 0
	ad = d
	C = dV
	D = U
	ae = c
	af = e
	E = dV
	F = dV
	av = az
	goto e
dZ:
	hn = m.Env.PyErr_Occurred(m)
	a = m.M
	if hn == 0 {
		goto d3
	}
	pW = m.G20
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	pY = m.Env.PyErr_GivenExceptionMatches(m, hn, pX)
	a = m.M
	if pY == 0 {
		c3 = az
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d3:
	ho = Fn783(m, dU)
	a = m.M
	if ho == 0 {
		c3 = az
		goto o
	}
	U = ho
	goto a4
d0:
	p2 = m.Env.PyObject_GetAttr(m, U, hp)
	a = m.M
	H = p2
	goto d1
d2:
	hr = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hr {
		goto a5
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hs
	if hs != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
a5:
	p3 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	p4 = m.G32
	if p3 == p4 {
		goto d4
	}
	bA = H
	aM = 0
	hx = -2147483647
	hy = v
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aM
	p5 = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = p6
	I = Fn772(m, bA, hy, hx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = I
	if aM == 0 {
		goto aa
	}
	hz = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hz {
		goto aa
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = hA
	if hA != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aa:
	hB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hC {
		goto a6
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hD
	if hD != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
a6:
	hE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = hE
	if I == hE {
		f = hB
		g = az
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+200))
	p7 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	p8 = m.G11
	if p7 != p8 {
		goto d6
	}
	hF = *(*int32)(unsafe.Add(a, uint32(J)+16))
	cu = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if hF <= cu {
		goto a7
	}
	if cu <= hF>>1 {
		goto a7
	}
	hG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hG {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = hG + 1
d7:
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = cu + 1
	p9 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(p9+cu<<2))) = I
t:
	hK = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hK {
		goto a8
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hL
	if hL != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	hM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hM {
		goto a9
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hN
	if hN != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a9:
	hO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = hO
	if g1 == hO {
		goto d8
	}
	qd = m.G26
	lw = base.B2i32(d == qd)
	goto aX
d4:
	cs = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(H)+8))
	ht = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < ht {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = ht + 1
d9:
	hu = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < hu {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = hu + 1
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ct
	hv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hv {
		goto ba
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hw
	if hw != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ba:
	bA = ct
	aM = cs
	hx = 2
	hy = b + 168
	goto d5
d6:
	qb = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = J
	dW = 0
	cv = m.Env.PyObject_VectorcallMethod(m, qc, b+168, int32(-2147483646), dW)
	a = m.M
	if cv == dW {
		f = dW
		g = az
		goto a
	}
	hI = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < hI {
		goto t
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = hJ
	if hJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
	goto t
a7:
	hH = 0
	qa = m.Env.PyList_Append(m, J, I)
	a = m.M
	if qa < hH {
		f = hH
		g = az
		goto a
	}
	goto t
d8:
	hP = 0
	hQ = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if hP <= hQ {
		lw = hQ
		goto aX
	}
	f = hP
	g = 2728
	goto a
dC:
	qh = m.Env.PyObject_GetAttr(m, e, hR)
	a = m.M
	w = qh
	goto dD
dF:
	dX = hV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dX
	if dX == 0 {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	hX = dX
ec:
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hY
	if hY != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto Z
eb:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	hW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hW {
		goto Z
	}
	hX = hW
	goto ec
dH:
	qp = m.Env.PyObject_SetAttr(m, c, h3, aA)
	a = m.M
	h5 = qp
	goto dI
dK:
	qA = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[19])))
	K = m.T0[ig].(func(*base.Module, int32, int32) int32)(m, d, qB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = K
	if K == 0 {
		f = 0
		g = 2733
		goto a
	}
	ih = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ih {
		goto bb
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ii
	if ii != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bb:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cy
	aB = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn1044(m, aB, b+184, b+188, b+192)
	a = m.M
	qC = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[6])))
	W = Fn769(m, qD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = W
	if W == cy {
		aZ = cy
		a0 = cy
		goto h
	}
	qE = *(*int32)(unsafe.Add(a, uint32(W)+4))
	qF = m.G32
	if qE == qF {
		goto ed
	}
	bB = W
	in = -2147483647
	d2 = 0
	io = v
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d2
	q = Fn772(m, bB, io, in)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = q
	Fn746(m, d2)
	a = m.M
	ip = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ip {
		goto bc
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = iq
	if iq != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bc:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bC
	if q == bC {
		cT = bC
		goto u
	}
	ir = *(*int32)(unsafe.Add(a, uint32(q)+4))
	qG = m.G13
	if ir == qG {
		goto ef
	}
	qH = m.G11
	if ir != qH {
		goto eg
	}
	is = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if is != 2 {
		bD = is
		goto bd
	}
	it = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(it)))
	iu = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < iu {
		iv = it
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = iu + 1
	qI = *(*int32)(unsafe.Add(a, uint32(q)+12))
	iv = qI
eh:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cB
	d3 = *(*int32)(unsafe.Add(a, uint32(iv)+4))
	iw = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < iw {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = iw + 1
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d3
	d6 = cB
be:
	iC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < iC {
		goto bf
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = iD
	if iD != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	X = d6
ab:
	iP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iP {
		goto bg
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = iQ
	if iQ != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bg:
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ea
	u = *(*int32)(unsafe.Add(a, uint32(b)+204))
	iR = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < iR {
		goto bh
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = iS
	if iS != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bh:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cC
	qX = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn746(m, qX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cC
	qY = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn746(m, qY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cC
	qZ = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn746(m, qZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cC
	q0 = Fn1026(m, c, X)
	a = m.M
	if q0 != -1 {
		goto ej
	}
	aW = ea
	aX = 0
	aY = 2741
i:
	ku = 0
	kv = aW
	kw = ku
	kx = ku
	ky = aX
	kz = aY
ek:
	ad = u
	C = kv
	D = kw
	ae = c
	af = X
	E = kx
	F = ky
	av = kz
	goto e
h:
	Fn746(m, aZ)
	a = m.M
	a1 = 0
	Fn746(m, a1)
	a = m.M
	sm = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn746(m, sm)
	a = m.M
	Fn746(m, a0)
	a = m.M
	sn = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn746(m, sn)
	a = m.M
	Fn746(m, a1)
	a = m.M
	so = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn746(m, so)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(aB)+88))
	*(*int32)(unsafe.Add(a, uint32(aB)+88)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bS
	if bS != 0 {
		goto el
	}
	kA = 0
	cU = kA
	bT = kA
ac:
	kD = 0
	kE = 2736
	sp = m.G1
	sq = *(*int32)(unsafe.Add(a, uint32(sp)+uint32(_consts[3])))
	an = Fn769(m, sq)
	a = m.M
	if an == kD {
		lj = kE
		goto bi
	}
	sr = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[5])))
	ss = *(*int32)(unsafe.Add(a, uint32(an)+4))
	kG = *(*int32)(unsafe.Add(a, uint32(ss)+72))
	if kG == 0 {
		goto em
	}
	st = m.T0[kG].(func(*base.Module, int32, int32) int32)(m, an, kF)
	a = m.M
	aG = st
en:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aG
	if aG != 0 {
		goto eo
	}
	kH = 0
	a6 = kH
	a7 = an
	a8 = kH
	a9 = kE
j:
	sY = *(*int32)(unsafe.Add(a, uint32(b)+184))
	sZ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	s0 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn1040(m, aB, sY, sZ, s0)
	a = m.M
	ad = K
	C = a6
	D = a7
	ae = c
	af = e
	E = kD
	F = a8
	av = a9
	goto e
ed:
	cz = *(*int32)(unsafe.Add(a, uint32(W)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(W)+8))
	ij = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < ij {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = ij + 1
ep:
	ik = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ik {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = ik + 1
eq:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cA
	il = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < il {
		goto bj
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = im
	if im != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bj:
	bB = cA
	in = 2
	d2 = cz
	io = b + 168
	goto ee
u:
	aZ = cT
	a0 = 0
	goto h
eg:
	iE = 0
	t = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if t == iE {
		aZ = bC
		a0 = iE
		goto h
	}
	iF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < iF {
		goto bk
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = iG
	if iG != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bk:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d7
	qQ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(qQ)+112))
	aP = m.T0[d8].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aP
	if aP == d7 {
		iH = d7
		goto er
	}
	d9 = m.T0[d8].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d9
	if d9 != 0 {
		goto es
	}
	iH = 1
er:
	iI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iI {
		goto bl
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = iJ
	if iJ != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bl:
	iK = 0
	qR = Fn1035(m)
	a = m.M
	if qR != 0 {
		cT = iK
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = iH
	iL = m.G1
	if aP != 0 {
		goto et
	}
	iM = 29040
eu:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = iL + iM
	qS = m.G34
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	qU = m.Env.PyErr_Format(m, qT, iL+55460, b+112)
	a = m.M
	aZ = iK
	a0 = 0
	goto h
ev:
	bE = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bE
	iA = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < iA {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = iA + 1
ew:
	d5 = *(*int32)(unsafe.Add(a, uint32(q)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d5
	iB = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < iB {
		d6 = bE
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = iB + 1
	d6 = bE
	goto be
bd:
	if bD < 3 {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	qJ = m.G1
	qK = m.G34
	qL = *(*int32)(unsafe.Add(a, uint32(qK)))
	qM = m.Env.PyErr_Format(m, qL, qJ+106415, b+80)
	a = m.M
	aZ = bC
	a0 = 0
	goto h
ef:
	ix = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if ix == 2 {
		goto ev
	}
	bD = ix
	goto bd
ex:
	d4 = 0
	if bD < d4 {
		cT = d4
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bD
	iy = m.G1
	if bD == 1 {
		goto ey
	}
	iz = 29040
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = iy + iz
	qN = m.G34
	qO = *(*int32)(unsafe.Add(a, uint32(qN)))
	qP = m.Env.PyErr_Format(m, qO, iy+55460, b+96)
	a = m.M
	cT = d4
	goto u
ey:
	iz = 106951
	goto ez
es:
	qV = m.T0[d8].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	qW = Fn1038(m, qV, 2)
	a = m.M
	if 0 <= qW {
		goto eA
	}
	aZ = d9
	a0 = t
	goto h
et:
	iM = 106951
	goto eu
eA:
	iN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iN {
		X = aP
		goto ab
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = iO
	if iO != 0 {
		X = aP
		goto ab
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	X = aP
	goto ab
ej:
	q1 = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[11])))
	q2 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	iU = *(*int32)(unsafe.Add(a, uint32(q2)+72))
	if iU == 0 {
		goto eB
	}
	q3 = m.T0[iU].(func(*base.Module, int32, int32) int32)(m, X, iT)
	a = m.M
	x = q3
eC:
	cD = 2742
	if x == 0 {
		l = ea
		n = cD
		goto b
	}
	iV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < iV {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = iV + 1
eD:
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eb
	q5 = m.G1
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = x
	Y = m.Env.PyObject_VectorcallMethod(m, q6, b+168, int32(-2147483647), eb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = Y
	iW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < iW {
		goto ad
	}
	ec = iW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ec
	if ec != 0 {
		iY = ec
		goto eE
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	iX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < iX {
		goto ad
	}
	iY = iX
eE:
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = iZ
	if iZ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ad:
	if Y == 0 {
		l = eb
		n = cD
		goto b
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < i0 {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = i0 + 1
eF:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = Y
	q7 = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[13])))
	aC = m.Env.PyObject_VectorcallMethod(m, q8, b+168, int32(-2147483647), cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aC
	Fn746(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cE
	i1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < i1 {
		goto bm
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = i2
	if i2 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bm:
	i3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = i3
	if aC == i3 {
		l = cE
		n = cD
		goto b
	}
	q9 = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[20])))
	ra = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i5 = *(*int32)(unsafe.Add(a, uint32(ra)+76))
	if i5 == 0 {
		goto eG
	}
	rb = m.T0[i5].(func(*base.Module, int32, int32, int32) int32)(m, c, i4, aC)
	a = m.M
	i6 = rb
eH:
	i7 = 0
	if i6 < i7 {
		l = i7
		n = cD
		goto b
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < i8 {
		goto bn
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = i9
	if i9 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	rd = m.G26
	if u == rd {
		goto bo
	}
	re = m.G14
	if u == re {
		goto bo
	}
	rf = m.G5
	if u != rf {
		goto eI
	}
bo:
	rg = m.G26
	jc = base.B2i32(u == rg)
eJ:
	if jc != 0 {
		goto eK
	}
	jd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jd {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jd + 1
eL:
	Fn746(m, 0)
	a = m.M
bp:
	bh = u
	bi = X
	goto g
eB:
	q4 = m.Env.PyObject_GetAttr(m, X, iT)
	a = m.M
	x = q4
	goto eC
b:
	aW = l
	aX = 0
	aY = n
	goto i
eG:
	rc = m.Env.PyObject_SetAttr(m, c, i4, aC)
	a = m.M
	i6 = rc
	goto eH
eI:
	ja = 0
	jb = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if ja <= jb {
		jc = jb
		goto eJ
	}
	aW = ja
	aX = 0
	aY = 2743
	goto i
bq:
	kt = 0
	aW = kt
	aX = kt
	aY = ks
	goto i
eK:
	cF = 0
	k = Fn948(m, u, cF, cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = k
	je = 2745
	if k == cF {
		l = cF
		n = je
		goto b
	}
	rh = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[21])))
	if k != jf {
		goto eM
	}
	cG = 0
ae:
	jo = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < jo {
		goto br
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = jp
	if jp != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
br:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ee
	if cG == ee {
		goto eN
	}
	rv = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[2])))
	rw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jr = *(*int32)(unsafe.Add(a, uint32(rw)+72))
	if jr == 0 {
		goto eO
	}
	rx = m.T0[jr].(func(*base.Module, int32, int32) int32)(m, c, jq)
	a = m.M
	ef = rx
eP:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ef
	bH = 2746
	if ef == 0 {
		ks = bH
		goto bq
	}
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cH
	rz = m.G1
	rA = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[3])))
	ak = Fn769(m, rA)
	a = m.M
	if ak == cH {
		l = cH
		n = bH
		goto b
	}
	rB = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[17])))
	rC = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	jt = *(*int32)(unsafe.Add(a, uint32(rC)+72))
	if jt == 0 {
		goto eQ
	}
	rD = m.T0[jt].(func(*base.Module, int32, int32) int32)(m, ak, js)
	a = m.M
	y = rD
eR:
	if y == 0 {
		aW = cH
		aX = ak
		aY = bH
		goto i
	}
	ju = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ju {
		goto bs
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = jv
	if jv != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bs:
	rF = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[22])))
	jw = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < jw {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = jw + 1
eS:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cI
	cJ = 0
	rG = m.G1
	rH = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[23])))
	al = m.Env.PyObject_VectorcallMethod(m, rH, b+168, int32(-2147483646), cJ)
	a = m.M
	Fn746(m, cI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cJ
	if al != 0 {
		goto eT
	}
	eq = cJ
	er = y
	es = 2748
bt:
	ko = eq
	kp = er
	kq = 0
	kr = es
eU:
	kv = ko
	kw = kp
	kx = 0
	ky = kq
	kz = kr
	goto ek
eM:
	ri = m.G5
	if k == ri {
		cG = 1
		goto ae
	}
	rj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	rk = m.G33
	if rj != rk {
		goto eV
	}
	rl = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if rl != 1 {
		goto eW
	}
	bF = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ed = bF & 32
	jg = int32(uint32(bF)>>2) & 7
	if jg == 1 {
		goto eX
	}
	if jg != 2 {
		goto eY
	}
	if ed == 0 {
		goto eZ
	}
	if bF&64 != 0 {
		goto e0
	}
	jh = 28
e1:
	rm = int32(*(*uint16)(unsafe.Add(a, uint32(k+jh))))
	bG = rm
v:
	if bG == 59 {
		jl = 2
		goto e2
	}
eW:
	jl = 3
e2:
	cG = base.B2i32(3 == jl)
	goto ae
eV:
	jm = 0
	ru = m.Env.PyObject_RichCompare(m, k, jf, int32(3))
	a = m.M
	jn = Fn963(m, ru)
	a = m.M
	if jn < jm {
		l = jm
		n = je
		goto b
	}
	cG = jn
	goto ae
eY:
	if ed == 0 {
		goto e3
	}
	if bF&64 != 0 {
		goto e4
	}
	jj = 28
e5:
	jk = k + jj
e6:
	rt = *(*int32)(unsafe.Add(a, uint32(jk)))
	bG = rt
	goto v
eZ:
	rq = *(*int32)(unsafe.Add(a, uint32(k)+28))
	rr = int32(*(*uint16)(unsafe.Add(a, uint32(rq))))
	bG = rr
	goto v
eX:
	if ed == 0 {
		goto e7
	}
	if bF&64 != 0 {
		goto e8
	}
	ji = 28
e9:
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(k+ji))))
	bG = rn
	goto v
e0:
	jh = 20
	goto e1
e7:
	ro = *(*int32)(unsafe.Add(a, uint32(k)+28))
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(ro))))
	bG = rp
	goto v
e8:
	ji = 20
	goto e9
e3:
	rs = *(*int32)(unsafe.Add(a, uint32(k)+28))
	jk = rs
	goto e6
e4:
	jj = 20
	goto e5
eN:
	r5 = m.G1
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[15])))
	aR = Fn769(m, r6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aR
	em = 2755
	if aR == 0 {
		l = ee
		n = em
		goto b
	}
	en = 0
	r7 = m.G1
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[24])))
	aS = Fn779(m, aR, r8, en)
	a = m.M
	if aS == en {
		l = en
		n = em
		goto b
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < j5 {
		goto bu
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = j6
	if j6 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bu:
	j7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = j7
	r9 = Fn1026(m, c, aS)
	a = m.M
	if r9 == -1 {
		eq = j7
		er = aS
		es = em
		goto bt
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < j8 {
		goto bv
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = j9
	if j9 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bv:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bO
	sa = m.G1
	sb = *(*int32)(unsafe.Add(a, uint32(sa)+uint32(_consts[25])))
	Z = Fn769(m, sb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Z
	bP = 2756
	if Z == bO {
		l = bO
		n = bP
		goto b
	}
	ka = *(*int32)(unsafe.Add(a, uint32(u)+4))
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+56))
	if kb == 0 {
		goto fa
	}
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+4))
	if kc != 0 {
		goto fb
	}
fa:
	sc = *(*int32)(unsafe.Add(a, uint32(ka)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sc
	sd = m.G1
	se = m.G16
	sf = *(*int32)(unsafe.Add(a, uint32(se)))
	sg = m.Env.PyErr_Format(m, sf, sd+71358, b+48)
	a = m.M
	aW = bO
	aX = 0
	aY = bP
	goto i
eO:
	ry = m.Env.PyObject_GetAttr(m, c, jq)
	a = m.M
	ef = ry
	goto eP
eQ:
	rE = m.Env.PyObject_GetAttr(m, ak, js)
	a = m.M
	y = rE
	goto eR
eT:
	jx = *(*int32)(unsafe.Add(a, uint32(al)+4))
	rI = m.G33
	if jx == rI {
		goto fc
	}
	rJ = m.G5
	if al != rJ {
		jy = m.G1
		rK = *(*int32)(unsafe.Add(a, uint32(jx)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = jy + 29314
		*(*int32)(unsafe.Add(a, uint32(b)+68)) = rK
		rL = m.G16
		rM = *(*int32)(unsafe.Add(a, uint32(rL)))
		rN = m.Env.PyErr_Format(m, rM, jy+28805, b+64)
		a = m.M
		ko = cJ
		kp = y
		kq = al
		kr = 2748
		goto eU
	}
fc:
	rO = *(*int32)(unsafe.Add(a, uint32(y)+4))
	rP = m.G32
	if rO == rP {
		goto fd
	}
	cK = 0
	aD = y
	cL = -2147483647
	cM = v
af:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = al
	rQ = Fn772(m, aD, cM, cL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = rQ
	rR = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn746(m, rR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	jD = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < jD {
		goto bw
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = jE
	if jE != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bw:
	jF = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < jF {
		goto bx
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = jG
	if jG != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bx:
	ei = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bJ == ei {
		l = ei
		n = bH
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(b)+200))
	rS = Fn1026(m, cN, bJ)
	a = m.M
	if rS == -1 {
		l = ei
		n = bH
		goto b
	}
	jH = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < jH {
		goto by
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = jI
	if jI != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	jJ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < jJ {
		goto bz
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = jK
	if jK != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
bz:
	jL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = jL
	rT = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[14])))
	rU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jN = *(*int32)(unsafe.Add(a, uint32(rU)+76))
	if jN == jL {
		goto fe
	}
	rV = m.T0[jN].(func(*base.Module, int32, int32, int32) int32)(m, c, jM, 0)
	a = m.M
	jO = rV
ff:
	jP = 0
	jQ = 2752
	if jO < jP {
		l = jP
		n = jQ
		goto b
	}
	rX = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[20])))
	rY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jS = *(*int32)(unsafe.Add(a, uint32(rY)+76))
	if jS == 0 {
		goto fg
	}
	rZ = m.T0[jS].(func(*base.Module, int32, int32, int32) int32)(m, c, jR, 0)
	a = m.M
	jT = rZ
fh:
	jU = 0
	if jT < jU {
		l = jU
		n = jQ
		goto b
	}
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ej
	jV = 2753
	r1 = m.G1
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[10])))
	am = Fn769(m, r2)
	a = m.M
	if am == ej {
		l = ej
		n = jV
		goto b
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	r4 = m.G32
	if r3 == r4 {
		goto fi
	}
	bM = 0
	aE = am
	cO = -2147483646
	cP = v
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bM
	bN = Fn772(m, aE, cP, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bN
	Fn746(m, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	j0 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < j0 {
		goto bA
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = j1
	if j1 != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bA:
	if bN == 0 {
		ks = jV
		goto bq
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < j2 {
		goto bB
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = j3
	if j3 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	j4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j4 {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j4 + 1
fj:
	Fn746(m, 0)
	a = m.M
	goto bp
fd:
	aQ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aQ
	bI = *(*int32)(unsafe.Add(a, uint32(y)+8))
	jz = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < jz {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = jz + 1
fk:
	jA = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < jA {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = jA + 1
fl:
	eg = 2
	eh = b + 168
	jB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < jB {
		cK = aQ
		aD = bI
		cL = eg
		cM = eh
		goto af
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = jC
	if jC != 0 {
		cK = aQ
		aD = bI
		cL = eg
		cM = eh
		goto af
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	cK = aQ
	aD = bI
	cL = eg
	cM = eh
	goto af
fe:
	rW = m.Env.PyObject_SetAttr(m, c, jM, int32(0))
	a = m.M
	jO = rW
	goto ff
fg:
	r0 = m.Env.PyObject_SetAttr(m, c, jR, int32(0))
	a = m.M
	jT = r0
	goto fh
fi:
	bK = *(*int32)(unsafe.Add(a, uint32(am)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(am)+12))
	jW = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < jW {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = jW + 1
fm:
	jX = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < jX {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = jX + 1
fn:
	ek = 3
	el = b + 168
	jY = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < jY {
		bM = bL
		aE = bK
		cO = ek
		cP = el
		goto ag
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = jZ
	if jZ != 0 {
		bM = bL
		aE = bK
		cO = ek
		cP = el
		goto ag
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	bM = bL
	aE = bK
	cO = ek
	cP = el
	goto ag
fb:
	sh = m.G1
	si = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[19])))
	bQ = m.T0[kc].(func(*base.Module, int32, int32) int32)(m, u, si)
	a = m.M
	if bQ == 0 {
		l = bO
		n = bP
		goto b
	}
	sj = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	sk = m.G32
	if sj == sk {
		goto fo
	}
	aF = Z
	bR = 0
	cQ = -2147483647
	cR = v
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bQ
	aV = Fn772(m, aF, cR, cQ)
	a = m.M
	Fn746(m, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	kh = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < kh {
		goto bC
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ki
	if ki != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
bC:
	kj = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < kj {
		goto bD
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = kk
	if kk != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bD:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cS
	if aV == cS {
		l = cS
		n = bP
		goto b
	}
	sl = Fn1026(m, c, aV)
	a = m.M
	if sl == -1 {
		eq = cS
		er = aV
		es = bP
		goto bt
	}
	kl = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < kl {
		goto bE
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = km
	if km != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bE:
	kn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kn {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = kn + 1
fp:
	Fn746(m, 0)
	a = m.M
	goto bp
fo:
	aT = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	kd = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < kd {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = kd + 1
fq:
	ke = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ke {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = ke + 1
fr:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aU
	eo = 2
	ep = b + 168
	kf = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < kf {
		aF = aU
		bR = aT
		cQ = eo
		cR = ep
		goto ah
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = kg
	if kg != 0 {
		aF = aU
		bR = aT
		cQ = eo
		cR = ep
		goto ah
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	aF = aU
	bR = aT
	cQ = eo
	cR = ep
	goto ah
el:
	a2 = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = a2
	kB = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < kB {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = kB + 1
fs:
	a3 = *(*int32)(unsafe.Add(a, uint32(bS)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a3
	if a3 == 0 {
		cU = 0
		bT = a2
		goto ac
	}
	kC = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < kC {
		cU = a3
		bT = a2
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = kC + 1
	cU = a3
	bT = a2
	goto ac
bF:
	lv = 0
	a6 = lv
	a7 = lv
	a8 = a4
	a9 = lu
	goto j
bG:
	lu = 2737
	goto bF
ai:
	lt = 0
	a6 = eE
	a7 = lt
	a8 = lt
	a9 = eF
	goto j
ft:
	lk = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < lk {
		goto bH
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = ll
	if ll != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
bH:
	lm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lm {
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = lm + 1
fu:
	Fn746(m, 0)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(b)+204))
	ln = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < ln {
		goto bI
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = lo
	if lo != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	eC = *(*int32)(unsafe.Add(a, uint32(b)+200))
	lp = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < lp {
		goto bJ
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = lq
	if lq != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	eD = *(*int32)(unsafe.Add(a, uint32(b)+180))
	lr = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < lr {
		goto bK
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = ls
	if ls != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	sV = *(*int32)(unsafe.Add(a, uint32(b)+184))
	sW = *(*int32)(unsafe.Add(a, uint32(b)+188))
	sX = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn1040(m, aB, sV, sW, sX)
	a = m.M
	bh = K
	bi = e
	goto g
bi:
	eE = 0
	eF = lj
	goto ai
em:
	su = m.Env.PyObject_GetAttr(m, an, kF)
	a = m.M
	aG = su
	goto en
eo:
	kI = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < kI {
		goto bL
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = kJ
	if kJ != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bL:
	sv = Fn804(m, bT, aG)
	a = m.M
	kK = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < kK {
		goto bM
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = kL
	if kL != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bM:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a4
	Fn805(m, aB, bT, bS, cU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a4
	if sv == 0 {
		lu = 2735
		goto bF
	}
	et = m.G1
	Fn780(m, et+44005, 2735, et+2244)
	a = m.M
	Fn941(m, aB, b+180, b+204, b+200)
	a = m.M
	kM = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[2])))
	sw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kN = *(*int32)(unsafe.Add(a, uint32(sw)+72))
	if kN == 0 {
		goto fv
	}
	sx = m.T0[kN].(func(*base.Module, int32, int32) int32)(m, c, kM)
	a = m.M
	eu = sx
fw:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eu
	if eu == 0 {
		goto bG
	}
	sz = m.G1
	sA = *(*int32)(unsafe.Add(a, uint32(sz)+uint32(_consts[3])))
	ao = Fn769(m, sA)
	a = m.M
	if ao == 0 {
		goto bG
	}
	sB = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[17])))
	sC = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	kP = *(*int32)(unsafe.Add(a, uint32(sC)+72))
	if kP == 0 {
		goto fx
	}
	sD = m.T0[kP].(func(*base.Module, int32, int32) int32)(m, ao, kO)
	a = m.M
	L = sD
fy:
	if L != 0 {
		goto fz
	}
	a6 = ao
	a7 = 0
	a8 = a4
	a9 = 2737
	goto j
fv:
	sy = m.Env.PyObject_GetAttr(m, c, kM)
	a = m.M
	eu = sy
	goto fw
fx:
	sE = m.Env.PyObject_GetAttr(m, ao, kO)
	a = m.M
	L = sE
	goto fy
fz:
	kQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < kQ {
		goto bN
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = kR
	if kR != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bN:
	sF = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[26])))
	kS = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < kS {
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = kS + 1
fA:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cV
	kT = 0
	sG = m.G1
	sH = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[23])))
	ap = m.Env.PyObject_VectorcallMethod(m, sH, b+168, int32(-2147483646), kT)
	a = m.M
	Fn746(m, cV)
	a = m.M
	if ap != 0 {
		goto fB
	}
	kW = 0
fC:
	a6 = kW
	a7 = kT
	a8 = L
	a9 = 2738
	goto j
bO:
	sO = *(*int32)(unsafe.Add(a, uint32(L)+4))
	sP = m.G32
	if sO == sP {
		goto fD
	}
	k1 = -2147483647
	ex = 0
	bU = L
	k2 = v
fE:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ap
	a5 = Fn772(m, bU, k2, k1)
	a = m.M
	Fn746(m, ex)
	a = m.M
	k3 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < k3 {
		goto bP
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = k4
	if k4 != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bP:
	k5 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < k5 {
		goto bQ
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = k6
	if k6 != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
bQ:
	k7 = 0
	if a5 != 0 {
		goto fF
	}
	eE = k7
	eF = 2737
	goto ai
fB:
	kU = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	sI = m.G33
	if kU == sI {
		goto bO
	}
	sJ = m.G5
	if ap == sJ {
		goto bO
	}
	kV = m.G1
	sK = *(*int32)(unsafe.Add(a, uint32(kU)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = kV + 29314
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = sK
	sL = m.G16
	sM = *(*int32)(unsafe.Add(a, uint32(sL)))
	sN = m.Env.PyErr_Format(m, sM, kV+28805, b+32)
	a = m.M
	kW = ap
	goto fC
fD:
	ev = *(*int32)(unsafe.Add(a, uint32(L)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(L)+12))
	kX = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < kX {
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(ew))) = kX + 1
fG:
	kY = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < kY {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = kY + 1
fH:
	kZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < kZ {
		goto bR
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = k0
	if k0 != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bR:
	k1 = 2
	ex = ew
	bU = ev
	k2 = b + 168
	goto fE
fF:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+196))
	sQ = Fn1026(m, cW, a5)
	a = m.M
	if sQ == -1 {
		a6 = k7
		a7 = a5
		a8 = 0
		a9 = 2737
		goto j
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < k8 {
		goto bS
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = k9
	if k9 != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
bS:
	la = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < la {
		goto bT
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = lb
	if lb != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bT:
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ey
	lc = 2739
	sR = m.G1
	sS = *(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[10])))
	aq = Fn769(m, sS)
	a = m.M
	if aq == ey {
		eE = ey
		eF = lc
		goto ai
	}
	sT = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	sU = m.G32
	if sT == sU {
		goto fI
	}
	aH = aq
	bX = 0
	cX = -2147483646
	cY = v
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bX
	cZ = Fn772(m, aH, cY, cX)
	a = m.M
	Fn746(m, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	lh = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < lh {
		goto bU
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = li
	if li != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bU:
	if cZ != 0 {
		goto ft
	}
	lj = lc
	goto bi
fI:
	bV = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	ld = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < ld {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = ld + 1
fJ:
	le = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < le {
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = le + 1
fK:
	ez = 3
	eA = b + 168
	lf = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < lf {
		aH = bV
		bX = bW
		cX = ez
		cY = eA
		goto aj
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = lg
	if lg != 0 {
		aH = bV
		bX = bW
		cX = ez
		cY = eA
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	aH = bV
	bX = bW
	cX = ez
	cY = eA
	goto aj
aY:
	lQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if lQ <= 1073741823 {
		goto fL
	}
	dr = d
	ds = c
	dt = e
	goto ct
dw:
	lA = m.Env.PyErr_Occurred(m)
	a = m.M
	if lA == 0 {
		goto bV
	}
	s3 = m.G20
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)))
	s5 = m.Env.PyErr_GivenExceptionMatches(m, lA, s4)
	a = m.M
	if s5 != 0 {
		goto fM
	}
	lB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = lB
	f = lB
	g = 2729
	goto a
bV:
	eH = Fn783(m, eG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eH
	if eH != 0 {
		ar = eH
		goto dy
	}
	f = 0
	g = 2729
	goto a
fM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bV
dz:
	c0 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	lC = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < lC {
		goto fN
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = lC + 1
fN:
	lD = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < lD {
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = lD + 1
fO:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c1
	lE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < lE {
		goto bW
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = lF
	if lF != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bW:
	lG = 3
	lH = c0
	bZ = c1
	lI = b + 168
	goto dA
dB:
	lO = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < lO {
		goto bX
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = lP
	if lP != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	goto aY
fL:
	lR = lQ + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = lR
	lS = d
	lT = lR
	lU = e
	goto aF
cG:
	ba = *(*int32)(unsafe.Add(a, uint32(as)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ba
	l6 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < l6 {
		goto fP
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = l6 + 1
fP:
	bb = *(*int32)(unsafe.Add(a, uint32(as)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bb
	if bb == 0 {
		aa = 0
		i = ba
		goto P
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < l7 {
		aa = bb
		i = ba
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = l7 + 1
	aa = bb
	i = ba
	goto P
cH:
	ma = m.Env.PyErr_Occurred(m)
	a = m.M
	if ma == 0 {
		goto fQ
	}
	ta = m.G20
	tb = *(*int32)(unsafe.Add(a, uint32(ta)))
	tc = m.Env.PyErr_GivenExceptionMatches(m, ma, tb)
	a = m.M
	if tc == 0 {
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fQ:
	mb = Fn783(m, eM)
	a = m.M
	if mb == 0 {
		goto aB
	}
	ab = mb
	goto aE
cI:
	tg = m.Env.PyObject_GetAttr(m, ab, mc)
	a = m.M
	o = tg
	goto cJ
cK:
	mf = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < mf {
		goto bY
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = mg
	if mg != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bY:
	if i == o {
		c7 = 1
		goto ak
	}
	th = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ti = *(*int32)(unsafe.Add(a, uint32(th)+84))
	if -1 < ti {
		goto al
	}
	tj = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if tj&64 == 0 {
		goto al
	}
	tk = *(*int32)(unsafe.Add(a, uint32(o)+4))
	mh = *(*int32)(unsafe.Add(a, uint32(tk)+84))
	if -1 < mh {
		goto bZ
	}
	tl = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if tl&64 == 0 {
		goto bZ
	}
	mi = 1
	if i == o {
		b2 = mi
		goto k
	}
	eN = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if eN == 0 {
		goto fR
	}
	mj = *(*int32)(unsafe.Add(a, uint32(eN)+8))
	if 1 <= mj {
		goto fS
	}
	mn = 0
fT:
	c7 = mn
ak:
	mv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < mv {
		goto b0
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = mw
	if mw != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
b0:
	if as == 0 {
		goto b1
	}
	tu = *(*int32)(unsafe.Add(a, uint32(as)+20))
	if tu == aa {
		goto b1
	}
	tv = m.Env.PyException_SetTraceback(m, as, aa)
	a = m.M
b1:
	c8 = *(*int32)(unsafe.Add(a, uint32(ah)+88))
	*(*int32)(unsafe.Add(a, uint32(ah)+88)) = as
	if c8 == 0 {
		goto am
	}
	mx = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < mx {
		goto am
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = my
	if my != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
am:
	if i == 0 {
		goto an
	}
	mz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < mz {
		goto an
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = mA
	if mA != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
an:
	if aa == 0 {
		goto ao
	}
	mB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < mB {
		goto ao
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = mC
	if mC != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ao:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bd
	if c7 != 0 {
		goto fU
	}
	nM = 2716
	goto aC
al:
	tt = m.Env.PyErr_GivenExceptionMatches(m, i, o)
	a = m.M
	c7 = tt
	goto ak
bZ:
	if mh&67108864 == 0 {
		goto al
	}
	eR = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 1 <= eR {
		goto fV
	}
	eX = 0
b2:
	c7 = eX
	goto ak
k:
	mn = b2
	goto fT
fR:
	eQ = i
fW:
	if eQ == 0 {
		goto fX
	}
	mm = *(*int32)(unsafe.Add(a, uint32(eQ)+128))
	if mm != o {
		eQ = mm
		goto fW
	}
	b2 = mi
	goto k
fS:
	eO = eN + 16
	eP = mj + -1
fY:
	mk = *(*int32)(unsafe.Add(a, uint32(eO)))
	ml = base.B2i32(mk == o)
	if mk == o {
		b2 = ml
		goto k
	}
	if eP != 0 {
		eO = eO + 4
		eP = eP + -1
		goto fY
	}
	b2 = ml
	goto k
fX:
	tm = m.G23
	b2 = base.B2i32(o == tm)
	goto k
fV:
	eS = o + 16
	mo = eR
fZ:
	tn = *(*int32)(unsafe.Add(a, uint32(eS)))
	if i == tn {
		goto f0
	}
	mp = mo + -1
	if mp != 0 {
		eS = eS + 4
		mo = mp
		goto fZ
	}
	eT = 0
f1:
	bc = *(*int32)(unsafe.Add(a, uint32(o+16+eT<<2)))
	to = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	tp = *(*int32)(unsafe.Add(a, uint32(to)+84))
	if -1 < tp {
		goto l
	}
	tq = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+87)))
	if tq&64 == 0 {
		goto l
	}
	c6 = 1
	if i == bc {
		b3 = c6
		goto m
	}
	eU = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if eU == 0 {
		goto f2
	}
	mq = *(*int32)(unsafe.Add(a, uint32(eU)+8))
	if mq < 1 {
		goto l
	}
	eV = eU + 16
	mr = mq
f3:
	tr = *(*int32)(unsafe.Add(a, uint32(eV)))
	if tr == bc {
		b3 = c6
		goto m
	}
	ms = mr + -1
	if ms == 0 {
		goto l
	}
	eV = eV + 4
	mr = ms
	goto f3
f0:
	eX = 1
	goto b2
m:
	eX = b3
	goto b2
f4:
	b3 = 0
	goto m
l:
	mu = eT + 1
	if mu != eR {
		eT = mu
		goto f1
	}
	goto f4
f2:
	eW = i
f5:
	if eW == 0 {
		goto f6
	}
	mt = *(*int32)(unsafe.Add(a, uint32(eW)+128))
	if mt != bc {
		eW = mt
		goto f5
	}
	b3 = c6
	goto m
f6:
	ts = m.G23
	if bc == ts {
		b3 = c6
		goto m
	}
	goto l
fU:
	eY = m.G1
	Fn780(m, eY+44005, 2716, eY+2244)
	a = m.M
	Fn941(m, ah, b+196, b+204, b+200)
	a = m.M
	mD = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[2])))
	tw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mE = *(*int32)(unsafe.Add(a, uint32(tw)+72))
	if mE == 0 {
		goto f7
	}
	tx = m.T0[mE].(func(*base.Module, int32, int32) int32)(m, c, mD)
	a = m.M
	h = tx
f8:
	if h != 0 {
		goto f9
	}
	nM = 2718
	goto aC
f7:
	ty = m.Env.PyObject_GetAttr(m, c, mD)
	a = m.M
	h = ty
	goto f8
f9:
	mF = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[0])))
	eZ = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[3])))
	tA = *(*int32)(unsafe.Add(a, uint32(eZ)+12))
	b4 = m.Env.X_PyDict_GetItem_KnownHash(m, tz, eZ, tA)
	a = m.M
	if b4 == 0 {
		goto ga
	}
	mG = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < mG {
		ac = b4
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = mG + 1
	ac = b4
b3:
	tE = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[17])))
	tF = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	mK = *(*int32)(unsafe.Add(a, uint32(tF)+72))
	if mK == 0 {
		goto gb
	}
	tG = m.T0[mK].(func(*base.Module, int32, int32) int32)(m, ac, mJ)
	a = m.M
	N = tG
gc:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = N
	if N != 0 {
		goto gd
	}
	O = ac
	P = bd
	Q = h
	R = 2718
	goto c
ga:
	mH = m.Env.PyErr_Occurred(m)
	a = m.M
	if mH == 0 {
		goto ge
	}
	tB = m.G20
	tC = *(*int32)(unsafe.Add(a, uint32(tB)))
	tD = m.Env.PyErr_GivenExceptionMatches(m, mH, tC)
	a = m.M
	if tD == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ge:
	mI = Fn783(m, eZ)
	a = m.M
	if mI == 0 {
		goto aD
	}
	ac = mI
	goto b3
gb:
	tH = m.Env.PyObject_GetAttr(m, ac, mJ)
	a = m.M
	N = tH
	goto gc
gd:
	mL = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < mL {
		goto b4
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = mM
	if mM != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
b4:
	tI = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[27])))
	mN = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < mN {
		goto gf
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = mN + 1
gf:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = l0
	tJ = m.G1
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = be
	e0 = 0
	at = m.Env.PyObject_VectorcallMethod(m, tK, b+168, int32(-2147483646), e0)
	a = m.M
	mO = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < mO {
		goto b5
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = mP
	if mP != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
b5:
	mQ = 2719
	if at == 0 {
		O = 0
		P = e0
		Q = h
		R = mQ
		goto c
	}
	mR = *(*int32)(unsafe.Add(a, uint32(at)+4))
	tL = m.G33
	if mR == tL {
		goto gg
	}
	tM = m.G5
	if at != tM {
		mS = m.G1
		tN = *(*int32)(unsafe.Add(a, uint32(mR)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = mS + 29314
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = tN
		tO = m.G16
		tP = *(*int32)(unsafe.Add(a, uint32(tO)))
		tQ = m.Env.PyErr_Format(m, tP, mS+28805, b)
		a = m.M
		O = at
		P = e0
		Q = h
		R = mQ
		goto c
	}
gg:
	tR = *(*int32)(unsafe.Add(a, uint32(N)+4))
	tS = m.G32
	if tR == tS {
		goto gh
	}
	mX = -2147483647
	b5 = N
	bf = 0
	mY = v
gi:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bf
	B = Fn772(m, b5, mY, mX)
	a = m.M
	if bf == 0 {
		goto ap
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < mZ {
		goto ap
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = m0
	if m0 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ap:
	m1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < m1 {
		goto b6
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = m2
	if m2 != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
b6:
	m3 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < m3 {
		goto b7
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = m4
	if m4 != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
b7:
	m5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = m5
	if B != 0 {
		goto gj
	}
	O = m5
	P = 0
	Q = h
	R = 2718
	goto c
gh:
	c9 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	e1 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	mT = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < mT {
		goto gk
	}
	*(*int32)(unsafe.Add(a, uint32(e1))) = mT + 1
gk:
	mU = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < mU {
		goto gl
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = mU + 1
gl:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c9
	mV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < mV {
		goto b8
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = mW
	if mW != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
b8:
	mX = 2
	b5 = c9
	bf = e1
	mY = b + 168
	goto gi
gj:
	tT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	tU = m.G11
	if tT != tU {
		goto gm
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	da = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if m6 <= da {
		goto b9
	}
	if da <= m6>>1 {
		goto b9
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < m7 {
		goto gn
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = m7 + 1
gn:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = da + 1
	tV = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(tV+da<<2))) = B
w:
	nc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < nc {
		goto ca
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = nd
	if nd != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ca:
	ne = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ne {
		goto cb
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = nf
	if nf != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
cb:
	ng = m.G1
	tZ = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[0])))
	e2 = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[10])))
	t0 = *(*int32)(unsafe.Add(a, uint32(e2)+12))
	b6 = m.Env.X_PyDict_GetItem_KnownHash(m, tZ, e2, t0)
	a = m.M
	if b6 == 0 {
		goto gp
	}
	nh = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < nh {
		goto gq
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = nh + 1
gq:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b6
	au = b6
gr:
	t4 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	t5 = m.G32
	if t4 == t5 {
		goto gs
	}
	b7 = au
	bg = 0
	no = -2147483646
	np = v
gt:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bg
	dd = Fn772(m, b7, np, no)
	a = m.M
	if bg == 0 {
		goto aq
	}
	nq = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < nq {
		goto aq
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = nr
	if nr != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aq:
	ns = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ns {
		goto cc
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = nt
	if nt != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
cc:
	nu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = nu
	if dd != 0 {
		goto gu
	}
	e5 = nu
cd:
	nO = e5
	nP = 2720
	goto aA
gm:
	tX = m.G1
	tY = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = h
	m9 = 0
	db = m.Env.PyObject_VectorcallMethod(m, tY, b+168, int32(-2147483646), m9)
	a = m.M
	if db != 0 {
		goto gv
	}
	O = m9
	P = B
	Q = h
	R = 2718
	goto c
b9:
	m8 = 0
	tW = m.Env.PyList_Append(m, h, B)
	a = m.M
	if m8 <= tW {
		goto w
	}
	O = m8
	P = B
	Q = h
	R = 2718
	goto c
gv:
	na = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < na {
		goto w
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = nb
	if nb != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
	goto w
gu:
	nv = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < nv {
		goto ce
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = nw
	if nw != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
ce:
	nx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < nx {
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = nx + 1
gw:
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	ny = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < ny {
		goto cf
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = nz
	if nz != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	nA = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < nA {
		goto cg
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = nB
	if nB != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	nC = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < nC {
		goto ch
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = nD
	if nD != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
ch:
	nE = *(*int32)(unsafe.Add(a, uint32(ah)+92))
	de = *(*int32)(unsafe.Add(a, uint32(nE)))
	t6 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(nE))) = t6
	nF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = nF
	df = *(*int32)(unsafe.Add(a, uint32(b)+184))
	dg = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if de == nF {
		goto ar
	}
	nG = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < nG {
		goto ar
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = nH
	if nH != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
ar:
	if dg == 0 {
		goto as
	}
	nI = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < nI {
		goto as
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = nJ
	if nJ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
as:
	b8 = 0
	if df == b8 {
		bh = l0
		bi = b8
		goto g
	}
	nK = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < nK {
		bh = l0
		bi = b8
		goto g
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = nL
	if nL != 0 {
		bh = l0
		bi = b8
		goto g
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
	bh = l0
	bi = b8
	goto g
gp:
	ni = m.Env.PyErr_Occurred(m)
	a = m.M
	if ni == 0 {
		goto ci
	}
	t1 = m.G20
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)))
	t3 = m.Env.PyErr_GivenExceptionMatches(m, ni, t2)
	a = m.M
	if t3 != 0 {
		goto gx
	}
	nj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = nj
	e5 = nj
	goto cd
ci:
	e3 = Fn783(m, e2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e3
	if e3 != 0 {
		au = e3
		goto gr
	}
	e5 = 0
	goto cd
gx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ci
gs:
	dc = *(*int32)(unsafe.Add(a, uint32(au)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(au)+12))
	nk = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < nk {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(e4))) = nk + 1
gy:
	nl = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < nl {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = nl + 1
gz:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dc
	nm = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < nm {
		goto cj
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = nn
	if nn != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
cj:
	b7 = dc
	bg = e4
	no = 3
	np = b + 168
	goto gt
}
func Fn3687(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j5, uK, b, j6, uL, gR, uM, cR, j7, j8, uN, uO, uP, j9, T, ka int32
	var uQ, gS, uR, cS, kb, kc, uS, uT, uU, kd, gT, ke, kf, A, kg, uV int32
	var uW, gU, gV, kh, ki, kj, kk, cw, kl, bx, km, uX, by, kn, j, ko int32
	var kp, gW, kq, kr, ks, kt, ku, kv, kw, kx, ky, v, kz, d, kA, uY int32
	var uZ, kB, kC, kD, kE, e7, x, u0, kF, y, N, gX, aV, kG, B, u1 int32
	var u2, kH, e8, u3, gY, kI, gZ, kJ, g0, kK, g1, u4, kL, kM, u5, u6 int32
	var u7, kN, kO, kP, kQ, cx, c, kR, u8, u9, kS, kT, kU, e9, fa, fb int32
	var g2, va, kV, O, g3, D, vb, vc, kW, fc, vd, g4, kX, g5, kY, g6 int32
	var kZ, g7, ve, k0, k1, vf, vg, vh, k2, k3, k4, k5, k6, vi, g8, vj int32
	var cT, k7, k8, vk, vl, vm, k9, U, la, g9, P, vn, vo, ha, hb, lb int32
	var lc, ld, le, bz, lf, lg, cy, vp, bA, lh, e, li, lj, hc, lk, ll int32
	var lm, ln, lo, lp, lq, lr, ls, s, lt, vq, hd, vr, cU, lu, lv, vs int32
	var vt, vu, lw, V, lx, he, t, vv, vw, hf, hg, ly, lz, lA, lB, lC int32
	var lD, cz, bB, vx, bC, lE, f, lF, lG, hh, lH, lI, lJ, lK, lL, lM int32
	var lN, lO, lP, E, lQ, g, lR, vy, vz, lS, lT, lU, lV, fd, W, vA int32
	var lW, ac, hi, Q, aW, vB, vC, lX, fe, vD, hj, lY, hk, lZ, l2, hl int32
	var hm, vE, l3, l4, vF, vG, vH, l5, l6, l7, k, l8, cA, X, l9, vI int32
	var vJ, ma, mb, mc, ff, bD, vK, md, hn, F, bE, vL, vM, me, fg, vN int32
	var ho, mf, hp, mg, mh, hq, hr, vO, mi, mj, vP, vQ, vR, cV, mk, ml int32
	var i, bF, n, mm, vS, vT, mn, mo, cW, fh, fi, vU, mp, R, hs, ad int32
	var vV, vW, mq, fj, vX, ht, mr, hu, ms, mt, hv, hw, vY, mu, mv, vZ int32
	var v0, v1, mw, mx, my, mz, o, fk, mA, mB, v2, mC, hx, cX, v3, S int32
	var mD, v4, mE, mF, mG, v5, mH, v6, mI, v7, v8, ae, hy, hz, v9, mJ int32
	var wa, mK, wb, wc, aX, mL, mM, mN, mO, mP, mQ, mR, mS, wd, mT, we int32
	var mU, mV, mW, mX, l, hA, bG, mY, fl, cB, hB, G, mZ, m0, m1, m2 int32
	var m3, m4, m5, m6, wf, wg, wh, m7, wi, cC, fm, hC, wj, wk, z, m8 int32
	var wl, m9, na, nb, nc, nd, ne, nf, wm, hD, wn, cY, ng, nh, wo, wp int32
	var wq, ni, af, wr, ws, hE, hF, nj, nk, nl, nm, cZ, nn, cD, no, np int32
	var Y, nq, nr, ns, nt, nu, wt, wu, wv, ww, nv, nw, nx, ny, nz, wx int32
	var bH, nA, wy, wz, u, nB, nC, nD, ag, nE, wA, wB, nF, nG, fn, nH int32
	var wC, nI, hG, nJ, nK, c0, wD, wE, wF, wG, hH, nL, nM, nN, wH, wI int32
	var wJ, fo, nO, hI, nP, nQ, hJ, nR, c1, c2, nS, nT, H, nU, nV, wK int32
	var hK, bI, c3, nW, wL, wM, aY, nX, nY, nZ, n0, n1, q, p, cE, wN int32
	var wO, ah, hL, wP, wQ, hM, aZ, wR, n2, wS, wT, wU, hN, n3, n4, a0 int32
	var wV, n5, wW, wX, wY, c4, n6, n7, wZ, w0, cF, c5, n8, n9, hO, hP int32
	var oa, ob, fp, bJ, c6, fq, bK, oc, od, oe, of, hQ, w1, og, w2, w3 int32
	var w4, w5, oh, w6, w7, ai, cG, oi, oj, fr, ok, a1, w8, w9, bL, xa int32
	var aj, c7, xb, xc, ol, c8, xd, xe, ak, om, xf, xg, on, xh, xi, xj int32
	var cH, xk, xl, hR, hS, oo, op, oq, or, os, hT, ot, c9, xm, a2, ou int32
	var ov, ow, ox, hU, oy, oz, xn, xo, cI, oA, oB, fs, ft, oC, oD, hV int32
	var xp, xq, xr, cJ, oE, oF, xs, xt, al, oG, hW, xu, xv, hX, a3, xw int32
	var oH, xx, xy, xz, hY, oI, oJ, a4, xA, oK, xB, xC, oL, xD, da, oM int32
	var oN, oO, oP, xE, xF, cK, db, oQ, oR, hZ, h0, oS, oT, fu, bM, dc int32
	var fv, h1, oU, oV, oW, oX, h2, h3, oY, xG, fw, oZ, o0, o1, h4, h5 int32
	var dd, de, o2, o3, o4, o5, o6, fx, o7, o8, o9, pa, pb, pc, pd, pe int32
	var df, h6, pf, pg, ph, pi, xH, pj, pk, xI, xJ, xK, fy, h7, h8, fz int32
	var pl, pm, pn, po, xL, h9, pp, xM, xN, ia, xO, pq, xP, pr, xQ, xR int32
	var ib, cL, ic, xS, ps, xT, pt, xU, xV, am, pu, xW, pv, xX, pw, xY int32
	var xZ, fA, px, py, Z, pz, x0, id, x1, ie, pA, pB, fB, ig, pC, pD int32
	var fC, fD, fE, dg, dh, di, dj, fF, fG, fH, fI, fJ, a5, fK, fL, fM int32
	var fN, fO, an, a6, pE, pF, x2, pG, x3, pH, x4, x5, ao, pI, x6, pJ int32
	var x7, pK, x8, x9, bN, pL, pM, ya, ih, ii, pN, pO, dk, dl, dm, dn int32
	var aa, a7, pP, pQ, pR, yb, ij, yc, do, pS, pT, yd, ye, yf, pU, I int32
	var pV, yg, ik, yh, dp, pW, pX, yi, yj, yk, pY, il, pZ, a8, yl, ym int32
	var fP, im, p0, p1, p2, p3, p4, p5, dq, bO, yn, bP, p6, bQ, p7, p8 int32
	var p9, qa, qb, qc, qd, qe, qf, yo, qg, yp, qh, yq, yr, fQ, qi, ys int32
	var yt, in, io, qj, qk, ql, qm, cM, qn, qo, bR, qp, yu, bS, qq, bT int32
	var qr, qs, qt, qu, ip, qv, qw, qx, qy, qz, qA, iq, qB, qC, qD, yv int32
	var ir, yw, is, qE, qF, fR, fS, qG, qH, qI, qJ, qK, fT, fU, fV, fW int32
	var fX, qL, bU, dr, ds, dt, du, dv, dw, dx, dy, ap, aq, qM, qN, qO int32
	var qP, yx, it, yy, dz, qQ, qR, yz, yA, yB, qS, J, qT, yC, iu, yD int32
	var dA, qU, qV, yE, yF, yG, qW, ar, yH, yI, iv, iw, qX, qY, qZ, q0 int32
	var cN, q1, q2, bV, yJ, bW, q3, bX, q4, q5, q6, q7, q8, q9, ra, rb int32
	var rc, rd, yK, re, yL, rf, yM, yN, bY, rg, yO, yP, yQ, fY, ix, rh int32
	var ri, rj, rk, rl, rm, cO, rn, ro, yR, bZ, rp, b0, fZ, rq, rr, rs int32
	var rt, ru, rv, rw, rx, ry, rz, iy, rA, rB, rC, yS, iz, yT, iA, rD int32
	var rE, f0, rF, iB, iC, iD, rG, rH, rI, rJ, rK, f1, f2, f3, cP, f4 int32
	var f5, f6, rL, rM, ab, K, rN, rO, yU, rP, yV, rQ, yW, yX, L, iE int32
	var yY, dB, yZ, y0, iF, y1, y2, y3, as, y4, y5, y6, y7, y8, iG, rR int32
	var rS, y9, dC, rT, rU, za, iH, rV, zb, zc, iI, dD, dE, dF, r, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, w, rW, rX, zd, rY, ze, rZ, zf, zg, C, iJ int32
	var zh, dG, zi, zj, iK, zk, zl, zm, aP, zn, zo, zp, zq, zr, iL, r0 int32
	var r1, zs, dH, r2, r3, zt, iM, r4, zu, zv, b1, dI, r5, r6, dJ, dK int32
	var dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, iN int32
	var iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3 int32
	var i4, d0, r7, r8, r9, sa, sb, sc, sd, se, sf, sg, sh, si, sj, sk int32
	var sl, sm, sn, so, sp, sq, sr, ss, st, su, sv, sw, sx, sy, sz, sA int32
	var sB, sC, sD, sE, sF, sG, sH, f7, i5, i6, i7, i8, i9, ja, jb, h int32
	var d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg int32
	var eh, ei, ej, ek, el, em, en, sI, sJ, eo, ep, eq, er, es, et, eu int32
	var ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, jc int32
	var jd, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, jr, js int32
	var jt, ju, jv, jw, jx, jy, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT int32
	var eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, sK, sL, a9 int32
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp int32
	var bq, br, bs, bt, bu, bv, sM, sN, sO, sP, sQ, sR, sS, sT, sU, sV int32
	var sW, sX, sY, sZ, s0, s1, s2, s3, s4, s5, s6, s7, s8, s9, ta, tb int32
	var tc, td, te, tf, tg, th, ti, tj, tk, f8, f9, ga, gb, gc, gd, ge int32
	var gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv int32
	var gw, tl, tm, jz, jA, jB, jC, jD, tn, to, tp, tq, tr, jE, jF, jG int32
	var jH, jI, jJ, jK, jL, jM, b2, ts, tt, tu, tv, tw, tx, ty, tz, tA int32
	var tB, tC, tD, tE, tF, tG, tH, jN, jO, jP, jQ, jR, jS, jT, jU, jV int32
	var jW, jX, jY, jZ, j0, j1, j2, j3, tI, tJ, tK, tL, tM, tN, tO, tP int32
	var tQ, tR, tS, tT, tU, tV, tW, tX, tY, tZ, t0, t1, t2, b3, bw, aQ int32
	var aR, b4, cQ, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch int32
	var aS, aT, aU, gx, t3, t4, t5, t6, t7, t8, t9, ua, ub, uc, ud, ue int32
	var uf, j4, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL int32
	var gM, gN, gO, ug, uh, ci, gP, gQ, cj, ck, cl, cm, cn, co, cp, cq int32
	var cr, cs, ct, cu, cv, ui, uj, uk, ul, um, un, uo, up, uq, ur, us int32
	var ut, uu, uv, uw, ux, uy, uz, uA, uB, uC, uD, uE, uF, uG, uH, uI int32
	var uJ int32
	_, _, _, _ = wG, wJ, w4, xK
	j5 = 0
	uK = m.G0
	b = uK - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j5
	j6 = m.G1
	uL = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[28])))
	gR = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[29])))
	uM = *(*int32)(unsafe.Add(a, uint32(gR)+12))
	cR = m.Env.X_PyDict_GetItem_KnownHash(m, uL, gR, uM)
	a = m.M
	if cR == j5 {
		goto cL
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < j7 {
		T = cR
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = j7 + 1
	T = cR
aG:
	ka = m.G1
	uQ = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[28])))
	gS = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[30])))
	uR = *(*int32)(unsafe.Add(a, uint32(gS)+12))
	cS = m.Env.X_PyDict_GetItem_KnownHash(m, uQ, gS, uR)
	a = m.M
	if cS == 0 {
		goto cM
	}
	kb = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < kb {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = kb + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cS
	kg = cS
cO:
	uV = *(*int32)(unsafe.Add(a, uint32(T)+4))
	uW = m.G32
	if uV == uW {
		goto cP
	}
	cw = T
	kl = b + 68
	bx = 0
	km = -2147483648
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kg
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bx
	uX = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[31])))
	if by == 0 {
		kx = cw
		ky = bx
		goto cR
	}
	kn = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < kn {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = kn + 1
cS:
	j = m.Env.PyObject_Vectorcall(m, cw, kl, km, by)
	a = m.M
	if bx == 0 {
		goto v
	}
	ko = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ko {
		goto v
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = kp
	if kp != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
v:
	gW = *(*int32)(unsafe.Add(a, uint32(b)+92))
	kq = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < kq {
		goto aH
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(gW))) = kr
	if kr != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ks = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ks {
		goto aI
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = kt
	if kt != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aI:
	ku = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < ku {
		goto aJ
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = kv
	if kv != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
aJ:
	if j != 0 {
		goto cT
	}
	kw = 0
	kx = kw
	ky = kw
cR:
	v = 0
	r7 = v
	r8 = kx
	r9 = v
	sa = 321
	sb = v
	sc = v
	sd = v
	se = v
	sf = v
	sg = v
	sh = v
	si = v
	sj = v
	sk = v
	sl = v
	sm = v
	sn = v
	so = ky
cU:
	sp = r7
	sq = r8
	sr = r9
	ss = sa
	st = sb
	su = sc
	sv = sd
	sw = se
	sx = sf
	sy = sg
	sz = sh
	sA = si
	sB = sj
	sC = sk
	sD = sl
	sE = sm
	sF = sn
	sG = so
	sH = 0
cV:
	f7 = 0
	jc = sp
	jd = f7
	je = sq
	jf = f7
	jg = sr
	jh = ss
	ji = st
	jj = su
	jk = sv
	jl = sw
	jm = sx
	jn = sy
	jo = sz
	jp = sA
	jq = sB
	jr = sC
	js = sD
	jt = sE
	ju = sF
	jv = sG
	jw = sH
	jx = f7
	jy = f7
cW:
	if jv == 0 {
		a9 = jc
		ba = b
		bb = jd
		bc = je
		bd = jf
		be = jg
		bf = jh
		bg = ji
		bh = jj
		bi = jk
		bj = jl
		bk = jm
		bl = jn
		bm = jo
		bn = jp
		bo = jq
		bp = jr
		bq = js
		br = jt
		bs = ju
		bt = jw
		bu = jx
		bv = jy
		goto b
	}
	eK = jc
	eL = jd
	eM = je
	eN = jf
	eO = jg
	eP = jh
	eQ = ji
	eR = jj
	eS = jk
	eT = jl
	eU = jm
	eV = jn
	eW = jo
	eX = jp
	eY = jq
	eZ = jr
	e0 = js
	e1 = jt
	e2 = ju
	e3 = jv
	e4 = jw
	e5 = jx
	e6 = jy
aK:
	sK = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < sK {
		a9 = eK
		ba = b
		bb = eL
		bc = eM
		bd = eN
		be = eO
		bf = eP
		bg = eQ
		bh = eR
		bi = eS
		bj = eT
		bk = eU
		bl = eV
		bm = eW
		bn = eX
		bo = eY
		bp = eZ
		bq = e0
		br = e1
		bs = e2
		bt = e4
		bu = e5
		bv = e6
		goto b
	}
	sL = sK + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = sL
	if sL != 0 {
		a9 = eK
		ba = b
		bb = eL
		bc = eM
		bd = eN
		be = eO
		bf = eP
		bg = eQ
		bh = eR
		bi = eS
		bj = eT
		bk = eU
		bl = eV
		bm = eW
		bn = eX
		bo = eY
		bp = eZ
		bq = e0
		br = e1
		bs = e2
		bt = e4
		bu = e5
		bv = e6
		goto b
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
	a9 = eK
	ba = b
	bb = eL
	bc = eM
	bd = eN
	be = eO
	bf = eP
	bg = eQ
	bh = eR
	bi = eS
	bj = eT
	bk = eU
	bl = eV
	bm = eW
	bn = eX
	bo = eY
	bp = eZ
	bq = e0
	br = e1
	bs = e2
	bt = e4
	bu = e5
	bv = e6
b:
	if bc == 0 {
		b3 = a9
		bw = ba
		aQ = bb
		aR = bd
		b4 = be
		cQ = bf
		b5 = bg
		b6 = bh
		b7 = bi
		b8 = bj
		b9 = bk
		ca = bl
		cb = bm
		cc = bn
		cd = bo
		ce = bp
		cf = bq
		cg = br
		ch = bs
		aS = bt
		aT = bu
		aU = bv
		goto c
	}
	f9 = a9
	ga = ba
	gb = bb
	gc = bc
	gd = bd
	ge = be
	gf = bf
	gg = bg
	gh = bh
	gi = bi
	gj = bj
	gk = bk
	gl = bl
	gm = bm
	gn = bn
	gp = bo
	gq = bp
	gr = bq
	gs = br
	gt = bs
	gu = bt
	gv = bu
	gw = bv
cX:
	tl = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < tl {
		b3 = f9
		bw = ga
		aQ = gb
		aR = gd
		b4 = ge
		cQ = gf
		b5 = gg
		b6 = gh
		b7 = gi
		b8 = gj
		b9 = gk
		ca = gl
		cb = gm
		cc = gn
		cd = gp
		ce = gq
		cf = gr
		cg = gs
		ch = gt
		aS = gu
		aT = gv
		aU = gw
		goto c
	}
	tm = tl + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = tm
	if tm != 0 {
		b3 = f9
		bw = ga
		aQ = gb
		aR = gd
		b4 = ge
		cQ = gf
		b5 = gg
		b6 = gh
		b7 = gi
		b8 = gj
		b9 = gk
		ca = gl
		cb = gm
		cc = gn
		cd = gp
		ce = gq
		cf = gr
		cg = gs
		ch = gt
		aS = gu
		aT = gv
		aU = gw
		goto c
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
	b3 = f9
	bw = ga
	aQ = gb
	aR = gd
	b4 = ge
	cQ = gf
	b5 = gg
	b6 = gh
	b7 = gi
	b8 = gj
	b9 = gk
	ca = gl
	cb = gm
	cc = gn
	cd = gp
	ce = gq
	cf = gr
	cg = gs
	ch = gt
	aS = gu
	aT = gv
	aU = gw
c:
	gx = *(*int32)(unsafe.Add(a, uint32(bw)+92))
	if gx == 0 {
		goto w
	}
	t3 = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < t3 {
		goto w
	}
	t4 = t3 + -1
	*(*int32)(unsafe.Add(a, uint32(gx))) = t4
	if t4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, gx)
	a = m.M
w:
	if aS == 0 {
		goto x
	}
	t5 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < t5 {
		goto x
	}
	t6 = t5 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = t6
	if t6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
x:
	if aT == 0 {
		goto y
	}
	t7 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < t7 {
		goto y
	}
	t8 = t7 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = t8
	if t8 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
y:
	if aU == 0 {
		goto z
	}
	t9 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < t9 {
		goto z
	}
	ua = t9 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ua
	if ua != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
z:
	if aQ == 0 {
		goto A
	}
	ub = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ub {
		goto A
	}
	uc = ub + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = uc
	if uc != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
A:
	if aR == 0 {
		goto B
	}
	ud = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ud {
		goto B
	}
	ue = ud + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ue
	if ue != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
B:
	uf = m.G1
	Fn3552(m, uf+20712, cQ, uf+3459)
	a = m.M
	j4 = 0
	if b4 == j4 {
		ci = b3
		gP = bw
		gQ = j4
		cj = b5
		ck = b6
		cl = b7
		cm = b8
		cn = b9
		co = ca
		cp = cb
		cq = cc
		cr = cd
		cs = ce
		ct = cf
		cu = cg
		cv = ch
		goto C
	}
	gy = b3
	gz = bw
	gA = j4
	gB = b4
	gC = b5
	gD = b6
	gE = b7
	gF = b8
	gG = b9
	gH = ca
	gI = cb
	gJ = cc
	gK = cd
	gL = ce
	gM = cf
	gN = cg
	gO = ch
cY:
	ug = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < ug {
		ci = gy
		gP = gz
		gQ = gA
		cj = gC
		ck = gD
		cl = gE
		cm = gF
		cn = gG
		co = gH
		cp = gI
		cq = gJ
		cr = gK
		cs = gL
		ct = gM
		cu = gN
		cv = gO
		goto C
	}
	uh = ug + -1
	*(*int32)(unsafe.Add(a, uint32(gB))) = uh
	if uh != 0 {
		ci = gy
		gP = gz
		gQ = gA
		cj = gC
		ck = gD
		cl = gE
		cm = gF
		cn = gG
		co = gH
		cp = gI
		cq = gJ
		cr = gK
		cs = gL
		ct = gM
		cu = gN
		cv = gO
		goto C
	}
	m.Env.X_Py_Dealloc(m, gB)
	a = m.M
	ci = gy
	gP = gz
	gQ = gA
	cj = gC
	ck = gD
	cl = gE
	cm = gF
	cn = gG
	co = gH
	cp = gI
	cq = gJ
	cr = gK
	cs = gL
	ct = gM
	cu = gN
	cv = gO
C:
	if cj == 0 {
		goto D
	}
	ui = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ui {
		goto D
	}
	uj = ui + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = uj
	if uj != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
D:
	if ck == 0 {
		goto E
	}
	uk = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < uk {
		goto E
	}
	ul = uk + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = ul
	if ul != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
E:
	if cl == 0 {
		goto F
	}
	um = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < um {
		goto F
	}
	un = um + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = un
	if un != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
F:
	if cm == 0 {
		goto G
	}
	uo = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < uo {
		goto G
	}
	up = uo + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = up
	if up != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
G:
	if cn == 0 {
		goto H
	}
	uq = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < uq {
		goto H
	}
	ur = uq + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = ur
	if ur != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
H:
	if co == 0 {
		goto I
	}
	us = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < us {
		goto I
	}
	ut = us + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = ut
	if ut != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
I:
	if cp == 0 {
		goto J
	}
	uu = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < uu {
		goto J
	}
	uv = uu + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = uv
	if uv != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
J:
	if cq == 0 {
		goto K
	}
	uw = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < uw {
		goto K
	}
	ux = uw + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = ux
	if ux != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
K:
	if cr == 0 {
		goto L
	}
	uy = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < uy {
		goto L
	}
	uz = uy + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = uz
	if uz != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
L:
	if cs == 0 {
		goto M
	}
	uA = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < uA {
		goto M
	}
	uB = uA + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = uB
	if uB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
M:
	if ct == 0 {
		goto N
	}
	uC = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < uC {
		goto N
	}
	uD = uC + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = uD
	if uD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
N:
	if cu == 0 {
		goto O
	}
	uE = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < uE {
		goto O
	}
	uF = uE + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = uF
	if uF != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
O:
	if cv == 0 {
		goto P
	}
	uG = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < uG {
		goto P
	}
	uH = uG + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = uH
	if uH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
P:
	if ci == 0 {
		goto Q
	}
	uI = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < uI {
		goto Q
	}
	uJ = uI + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = uJ
	if uJ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
Q:
	m.G0 = gP + 96
	return gQ
aL:
	t2 = 0
	b3 = tJ
	bw = b
	aQ = t2
	aR = t2
	b4 = tK
	cQ = tL
	b5 = tM
	b6 = tN
	b7 = tO
	b8 = tP
	b9 = tQ
	ca = tR
	cb = tS
	cc = tT
	cd = tU
	ce = tV
	cf = tW
	cg = tX
	ch = tY
	aS = tZ
	aT = t0
	aU = t1
	goto c
R:
	tI = 0
	tJ = jN
	tK = jO
	tL = jP
	tM = jQ
	tN = jR
	tO = jS
	tP = jT
	tQ = jU
	tR = jV
	tS = jW
	tT = jX
	tU = jY
	tV = jZ
	tW = j0
	tX = j1
	tY = j2
	tZ = j3
	t0 = tI
	t1 = tI
	goto aL
aM:
	tH = 0
	jN = tH
	jO = ts
	jP = tt
	jQ = tu
	jR = tv
	jS = tw
	jT = tx
	jU = ty
	jV = tz
	jW = tA
	jX = tB
	jY = tC
	jZ = tD
	j0 = tE
	j1 = tF
	j2 = tG
	j3 = tH
	goto R
S:
	b2 = 0
	ts = jF
	tt = jG
	tu = jH
	tv = jI
	tw = jJ
	tx = jK
	ty = jL
	tz = jM
	tA = b2
	tB = b2
	tC = b2
	tD = b2
	tE = b2
	tF = b2
	tG = b2
	goto aM
aN:
	jE = 0
	jF = tn
	jG = to
	jH = tp
	jI = tq
	jJ = tr
	jK = jE
	jL = jE
	jM = jE
	goto S
T:
	tn = jA
	to = jB
	tp = jC
	tq = jD
	tr = 0
	goto aN
aO:
	jz = 0
	jA = jz
	jB = 321
	jC = jz
	jD = jz
	goto T
cL:
	j8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j8 == 0 {
		goto cZ
	}
	uN = m.G20
	uO = *(*int32)(unsafe.Add(a, uint32(uN)))
	uP = m.Env.PyErr_GivenExceptionMatches(m, j8, uO)
	a = m.M
	if uP == 0 {
		goto aO
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cZ:
	j9 = Fn3555(m, gR)
	a = m.M
	if j9 == 0 {
		goto aO
	}
	T = j9
	goto aG
aP:
	f8 = 0
	f9 = s3
	ga = b
	gb = f8
	gc = s4
	gd = f8
	ge = s5
	gf = s6
	gg = s7
	gh = s8
	gi = s9
	gj = ta
	gk = tb
	gl = tc
	gm = td
	gn = te
	gp = tf
	gq = tg
	gr = th
	gs = ti
	gt = tj
	gu = tk
	gv = f8
	gw = f8
	goto cX
aQ:
	s2 = 0
	s3 = s2
	s4 = sM
	s5 = sN
	s6 = sO
	s7 = sP
	s8 = sQ
	s9 = sR
	ta = sS
	tb = sT
	tc = sU
	td = sV
	te = sW
	tf = sX
	tg = sY
	th = sZ
	ti = s0
	tj = s1
	tk = s2
	goto aP
cM:
	kc = m.Env.PyErr_Occurred(m)
	a = m.M
	if kc == 0 {
		goto aR
	}
	uS = m.G20
	uT = *(*int32)(unsafe.Add(a, uint32(uS)))
	uU = m.Env.PyErr_GivenExceptionMatches(m, kc, uT)
	a = m.M
	if uU != 0 {
		goto c0
	}
	kd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = kd
	ke = kd
	kf = 321
c1:
	A = 0
	sM = T
	sN = ke
	sO = kf
	sP = A
	sQ = A
	sR = A
	sS = A
	sT = A
	sU = A
	sV = A
	sW = A
	sX = A
	sY = A
	sZ = A
	s0 = A
	s1 = A
	goto aQ
aR:
	gT = Fn3555(m, gS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gT
	if gT != 0 {
		kg = gT
		goto cO
	}
	ke = 0
	kf = 321
	goto c1
c0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aR
cP:
	gU = *(*int32)(unsafe.Add(a, uint32(T)+8))
	gV = *(*int32)(unsafe.Add(a, uint32(T)+12))
	kh = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < kh {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(gV))) = kh + 1
c2:
	ki = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < ki {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(gU))) = ki + 1
c3:
	kj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < kj {
		goto aS
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = kk
	if kk != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aS:
	cw = gU
	kl = b + 64
	bx = gV
	km = 1
	goto cQ
d:
	jc = eo
	jd = eq
	je = er
	jf = es
	jg = j
	jh = et
	ji = eH
	jj = eu
	jk = ev
	jl = ew
	jm = eI
	jn = ex
	jo = ey
	jp = ez
	jq = eA
	jr = eB
	js = eD
	jt = eC
	ju = ep
	jv = eE
	jw = eF
	jx = eG
	jy = eJ
	goto cW
U:
	sI = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < sI {
		eo = d1
		ep = d2
		eq = d3
		er = d4
		es = d5
		et = d6
		eu = d7
		ev = d8
		ew = d9
		ex = ea
		ey = eb
		ez = ec
		eA = ed
		eB = ee
		eC = eg
		eD = eh
		eE = ei
		eF = ej
		eG = ek
		eH = el
		eI = em
		eJ = en
		goto d
	}
	sJ = sI + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = sJ
	if sJ != 0 {
		eo = d1
		ep = d2
		eq = d3
		er = d4
		es = d5
		et = d6
		eu = d7
		ev = d8
		ew = d9
		ex = ea
		ey = eb
		ez = ec
		eA = ed
		eB = ee
		eC = eg
		eD = eh
		eE = ei
		eF = ej
		eG = ek
		eH = el
		eI = em
		eJ = en
		goto d
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
	eo = d1
	ep = d2
	eq = d3
	er = d4
	es = d5
	et = d6
	eu = d7
	ev = d8
	ew = d9
	ex = ea
	ey = eb
	ez = ec
	eA = ed
	eB = ee
	eC = eg
	eD = eh
	eE = ei
	eF = ej
	eG = ek
	eH = el
	eI = em
	eJ = en
	goto d
aT:
	h = 0
	if d == h {
		eo = h
		ep = h
		eq = i6
		er = N
		es = i7
		et = i8
		eu = h
		ev = h
		ew = h
		ex = h
		ey = h
		ez = h
		eA = h
		eB = h
		eC = h
		eD = h
		eE = h
		eF = i9
		eG = ja
		eH = h
		eI = h
		eJ = jb
		goto d
	}
	d1 = h
	d2 = h
	d3 = i6
	d4 = N
	d5 = i7
	d6 = i8
	d7 = h
	d8 = h
	d9 = h
	ea = h
	eb = h
	ec = h
	ed = h
	ee = h
	ef = d
	eg = h
	eh = h
	ei = h
	ej = i9
	ek = ja
	el = h
	em = h
	en = jb
	goto U
V:
	i5 = 0
	i6 = i5
	i7 = 0
	i8 = 322
	i9 = dI
	ja = i5
	jb = i5
	goto aT
cT:
	kz = 0
	d = m.Env.PyList_New(m, kz)
	a = m.M
	if d == 0 {
		jA = j
		jB = 322
		jC = 0
		jD = kz
		goto T
	}
	kA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	uY = m.G11
	if kA == uY {
		goto c4
	}
	uZ = m.G13
	if kA != uZ {
		goto c5
	}
c4:
	kB = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kB {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = kB + 1
c6:
	kC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = kC
	N = l0
	gX = kC
c7:
	aV = b + 68
	kG = b + 64 | 4
	B = 0
W:
	if gX != 0 {
		goto c8
	}
	u1 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	u2 = m.G11
	kH = *(*int32)(unsafe.Add(a, uint32(N)+8))
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u1 != u2 {
		goto c9
	}
	if kH <= e8 {
		goto i
	}
	u3 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	gY = *(*int32)(unsafe.Add(a, uint32(u3+e8<<2)))
	kI = *(*int32)(unsafe.Add(a, uint32(gY)))
	if kI < 1073741824 {
		g0 = gY
		kK = kI
		goto aU
	}
	g1 = gY
aV:
	u4 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u4 + 1
	w = g1
da:
	if B == 0 {
		goto X
	}
	rW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < rW {
		goto X
	}
	rX = rW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = rX
	if rX != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
X:
	zd = m.G1
	rY = *(*int32)(unsafe.Add(a, uint32(zd)+uint32(_consts[32])))
	ze = *(*int32)(unsafe.Add(a, uint32(w)+4))
	rZ = *(*int32)(unsafe.Add(a, uint32(ze)+72))
	if rZ == 0 {
		goto db
	}
	zf = m.T0[rZ].(func(*base.Module, int32, int32) int32)(m, w, rY)
	a = m.M
	C = zf
dc:
	iJ = 0
	if C == iJ {
		b1 = w
		dI = iJ
		goto e
	}
	zh = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(zh)+uint32(_consts[33])))
	zi = m.G5
	if dG != zi {
		goto dd
	}
	zj = m.G5
	if C != zj {
		goto j
	}
	dH = 1
k:
	r2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < r2 {
		goto aW
	}
	r3 = r2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = r3
	if r3 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aW:
	if dH == 0 {
		B = w
		goto W
	}
	zt = *(*int32)(unsafe.Add(a, uint32(d)+16))
	iM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if zt <= iM {
		goto de
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < r4 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = r4 + 1
df:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = iM + 1
	zu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(zu+iM<<2))) = w
	B = w
	goto W
Y:
	d0 = 0
	d1 = iN
	d2 = iO
	d3 = d0
	d4 = iP
	d5 = d0
	d6 = iQ
	d7 = iR
	d8 = iS
	d9 = iT
	ea = iU
	eb = iV
	ec = iW
	ed = iX
	ee = iY
	ef = iZ
	eg = i0
	eh = i1
	ei = i2
	ej = d0
	ek = d0
	el = i3
	em = i4
	en = d0
	goto U
f:
	iN = dJ
	iO = dK
	iP = 0
	iQ = dL
	iR = dM
	iS = dN
	iT = dO
	iU = dP
	iV = dQ
	iW = dR
	iX = dS
	iY = dT
	iZ = dU
	i0 = dV
	i1 = dW
	i2 = dX
	i3 = dY
	i4 = dZ
	goto Y
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = -1
	kD = 322
	kE = 0
	e7 = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	if e7 == 0 {
		x = 0
		dJ = x
		dK = x
		dL = kD
		dM = x
		dN = x
		dO = x
		dP = x
		dQ = x
		dR = x
		dS = x
		dT = x
		dU = d
		dV = x
		dW = x
		dX = x
		dY = kE
		dZ = x
		goto f
	}
	u0 = *(*int32)(unsafe.Add(a, uint32(e7)+4))
	kF = *(*int32)(unsafe.Add(a, uint32(u0)+112))
	if kF != 0 {
		N = e7
		gX = kF
		goto c7
	}
	y = 0
	iN = y
	iO = y
	iP = e7
	iQ = kD
	iR = y
	iS = y
	iT = y
	iU = y
	iV = y
	iW = y
	iX = y
	iY = y
	iZ = d
	i0 = y
	i1 = y
	i2 = y
	i3 = kE
	i4 = y
	goto Y
e:
	r5 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < r5 {
		goto V
	}
	r6 = r5 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = r6
	if r6 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	goto V
aX:
	b1 = w
	dI = iJ
	goto e
a:
	if aH != 0 {
		d1 = at
		d2 = au
		d3 = av
		d4 = aw
		d5 = ax
		d6 = ay
		d7 = az
		d8 = aA
		d9 = aB
		ea = aC
		eb = aD
		ec = aE
		ed = aF
		ee = aG
		ef = aH
		eg = aI
		eh = aJ
		ei = aK
		ej = aL
		ek = aM
		el = d
		em = aN
		en = aO
		goto U
	}
	eo = at
	ep = au
	eq = av
	er = aw
	es = ax
	et = ay
	eu = az
	ev = aA
	ew = aB
	ex = aC
	ey = aD
	ez = aE
	eA = aF
	eB = aG
	eC = aI
	eD = aJ
	eE = aK
	eF = aL
	eG = aM
	eH = d
	eI = aN
	eJ = aO
	goto d
g:
	Fn3529(m, dE)
	a = m.M
	r = 0
	at = r
	au = r
	av = r
	aw = dD
	ax = cx
	ay = 323
	az = r
	aA = r
	aB = r
	aC = r
	aD = r
	aE = r
	aF = r
	aG = r
	aH = c
	aI = r
	aJ = r
	aK = r
	aL = dF
	aM = r
	aN = r
	aO = r
	goto a
aY:
	D = 0
Z:
	if g3 != 0 {
		goto dg
	}
	vb = *(*int32)(unsafe.Add(a, uint32(O)+4))
	vc = m.G11
	kW = *(*int32)(unsafe.Add(a, uint32(O)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if vb != vc {
		goto dh
	}
	if kW <= fc {
		goto l
	}
	vd = *(*int32)(unsafe.Add(a, uint32(O)+12))
	g4 = *(*int32)(unsafe.Add(a, uint32(vd+fc<<2)))
	kX = *(*int32)(unsafe.Add(a, uint32(g4)))
	if kX < 1073741824 {
		g6 = g4
		kZ = kX
		goto aZ
	}
	g7 = g4
a0:
	ve = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ve + 1
	K = g7
di:
	if D == 0 {
		goto aa
	}
	rN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < rN {
		goto aa
	}
	rO = rN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = rO
	if rO != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aa:
	yU = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(yU)+uint32(_consts[32])))
	yV = *(*int32)(unsafe.Add(a, uint32(K)+4))
	rQ = *(*int32)(unsafe.Add(a, uint32(yV)+72))
	if rQ == 0 {
		goto dj
	}
	yW = m.T0[rQ].(func(*base.Module, int32, int32) int32)(m, K, rP)
	a = m.M
	L = yW
dk:
	iE = 0
	if L == iE {
		iI = iE
		goto ab
	}
	yY = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(yY)+uint32(_consts[34])))
	yZ = m.G5
	if dB != yZ {
		goto dl
	}
	y0 = m.G5
	if L != y0 {
		goto m
	}
	dC = 1
n:
	rT = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < rT {
		goto a1
	}
	rU = rT + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = rU
	if rU != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
a1:
	if dC == 0 {
		D = K
		goto Z
	}
	za = *(*int32)(unsafe.Add(a, uint32(c)+16))
	iH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if za <= iH {
		goto dm
	}
	rV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < rV {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = rV + 1
dn:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = iH + 1
	zb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(zb+iH<<2))) = K
	D = K
	goto Z
do:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = -1
	fa = 0
	fb = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	if fb == fa {
		dD = fa
		dE = fa
		dF = fa
		goto g
	}
	g2 = 0
	va = *(*int32)(unsafe.Add(a, uint32(fb)+4))
	kV = *(*int32)(unsafe.Add(a, uint32(va)+112))
	if kV == g2 {
		dD = fb
		dE = g2
		dF = g2
		goto g
	}
	O = fb
	g3 = kV
	goto aY
dp:
	kU = 0
	if B == kU {
		goto dq
	}
	b1 = B
	dI = 0
	goto e
i:
	kN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < kN {
		goto a2
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = kO
	if kO != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
a2:
	if B == 0 {
		goto ac
	}
	kP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < kP {
		goto ac
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = kQ
	if kQ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ac:
	cx = 0
	c = m.Env.PyList_New(m, cx)
	a = m.M
	if c == cx {
		dD = cx
		dE = cx
		dF = cx
		goto g
	}
	kR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u8 = m.G11
	if kR == u8 {
		goto dr
	}
	u9 = m.G13
	if kR != u9 {
		goto do
	}
dr:
	kS = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kS {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = kS + 1
ds:
	kT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = kT
	O = l0
	g3 = kT
	goto aY
c8:
	kL = m.T0[gX].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	if kL != 0 {
		w = kL
		goto da
	}
	kM = m.Env.PyErr_Occurred(m)
	a = m.M
	if kM == 0 {
		goto i
	}
	u5 = m.G15
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)))
	u7 = Fn3576(m, kM, u6)
	a = m.M
	if u7 == 0 {
		goto dp
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
aU:
	*(*int32)(unsafe.Add(a, uint32(g0))) = kK + 1
	g1 = g0
	goto aV
c9:
	if kH <= e8 {
		goto i
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(N+16+e8<<2)))
	kJ = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < kJ {
		g1 = gZ
		goto aV
	}
	g0 = gZ
	kK = kJ
	goto aU
dq:
	e9 = 0
	i6 = e9
	i7 = kU
	i8 = 322
	i9 = e9
	ja = e9
	jb = e9
	goto aT
ab:
	dD = O
	dE = K
	dF = iI
	goto g
dt:
	iI = L
	goto ab
l:
	k2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < k2 {
		goto a3
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = k3
	if k3 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a3:
	if D == 0 {
		goto ad
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < k4 {
		goto ad
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = k5
	if k5 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ad:
	k6 = m.G1
	vi = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[28])))
	g8 = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[35])))
	vj = *(*int32)(unsafe.Add(a, uint32(g8)+12))
	cT = m.Env.X_PyDict_GetItem_KnownHash(m, vi, g8, vj)
	a = m.M
	if cT == 0 {
		goto du
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < k7 {
		U = cT
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = k7 + 1
	U = cT
a4:
	la = 0
	g9 = m.Env.PySet_New(m, la)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g9
	if g9 != 0 {
		goto dv
	}
	P = 0
	jN = P
	jO = j
	jP = 325
	jQ = d
	jR = c
	jS = la
	jT = P
	jU = P
	jV = P
	jW = P
	jX = P
	jY = P
	jZ = P
	j0 = P
	j1 = P
	j2 = P
	j3 = U
	goto R
dg:
	k0 = m.T0[g3].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	if k0 != 0 {
		K = k0
		goto di
	}
	k1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k1 == 0 {
		goto l
	}
	vf = m.G15
	vg = *(*int32)(unsafe.Add(a, uint32(vf)))
	vh = Fn3576(m, k1, vg)
	a = m.M
	if vh != 0 {
		goto dw
	}
	dD = O
	dE = D
	dF = 0
	goto g
aZ:
	*(*int32)(unsafe.Add(a, uint32(g6))) = kZ + 1
	g7 = g6
	goto a0
dh:
	if kW <= fc {
		goto l
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(O+16+fc<<2)))
	kY = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < kY {
		g7 = g5
		goto a0
	}
	g6 = g5
	kZ = kY
	goto aZ
dw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
a5:
	jA = j
	jB = 324
	jC = d
	jD = c
	goto T
du:
	k8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k8 == 0 {
		goto dx
	}
	vk = m.G20
	vl = *(*int32)(unsafe.Add(a, uint32(vk)))
	vm = m.Env.PyErr_GivenExceptionMatches(m, k8, vl)
	a = m.M
	if vm == 0 {
		goto a5
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dx:
	k9 = Fn3555(m, g8)
	a = m.M
	if k9 == 0 {
		goto a5
	}
	U = k9
	goto a4
dv:
	vn = *(*int32)(unsafe.Add(a, uint32(U)+4))
	vo = m.G32
	if vn == vo {
		goto dy
	}
	bz = 0
	lf = -2147483647
	lg = aV
	cy = U
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g9
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bz
	vp = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(vp)+uint32(_consts[36])))
	if bA == 0 {
		lr = bz
		ls = cy
		goto dA
	}
	lh = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < lh {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = lh + 1
dB:
	e = m.Env.PyObject_Vectorcall(m, cy, lg, lf, bA)
	a = m.M
	if bz == 0 {
		goto ae
	}
	li = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < li {
		goto ae
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = lj
	if lj != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
ae:
	hc = *(*int32)(unsafe.Add(a, uint32(b)+92))
	lk = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < lk {
		goto a6
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(hc))) = ll
	if ll != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, hc)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	lm = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < lm {
		goto a7
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = ln
	if ln != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
a7:
	lo = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < lo {
		goto a8
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = lp
	if lp != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
a8:
	if e != 0 {
		goto dC
	}
	lq = 0
	lr = lq
	ls = lq
dA:
	s = 0
	a9 = s
	ba = b
	bb = s
	bc = lr
	bd = s
	be = j
	bf = 324
	bg = d
	bh = c
	bi = s
	bj = s
	bk = s
	bl = s
	bm = s
	bn = s
	bo = s
	bp = s
	bq = s
	br = s
	bs = s
	bt = ls
	bu = s
	bv = s
	goto b
dy:
	ha = *(*int32)(unsafe.Add(a, uint32(U)+8))
	hb = *(*int32)(unsafe.Add(a, uint32(U)+12))
	lb = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < lb {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(hb))) = lb + 1
dD:
	lc = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < lc {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(ha))) = lc + 1
dE:
	ld = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ld {
		goto a9
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = le
	if le != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
a9:
	bz = hb
	lf = 2
	lg = b + 64
	cy = ha
	goto dz
dC:
	lt = m.G1
	vq = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[28])))
	hd = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[35])))
	vr = *(*int32)(unsafe.Add(a, uint32(hd)+12))
	cU = m.Env.X_PyDict_GetItem_KnownHash(m, vq, hd, vr)
	a = m.M
	if cU == 0 {
		goto dF
	}
	lu = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < lu {
		V = cU
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = lu + 1
	V = cU
ba:
	lx = 0
	he = m.Env.PySet_New(m, lx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = he
	if he != 0 {
		goto dG
	}
	t = 0
	eK = t
	eL = t
	eM = t
	eN = lx
	eO = j
	eP = 328
	eQ = d
	eR = c
	eS = e
	eT = t
	eU = t
	eV = t
	eW = t
	eX = t
	eY = t
	eZ = t
	e0 = t
	e1 = t
	e2 = t
	e3 = V
	e4 = t
	e5 = t
	e6 = t
	goto aK
bb:
	tn = j
	to = 327
	tp = d
	tq = c
	tr = e
	goto aN
dF:
	lv = m.Env.PyErr_Occurred(m)
	a = m.M
	if lv == 0 {
		goto dH
	}
	vs = m.G20
	vt = *(*int32)(unsafe.Add(a, uint32(vs)))
	vu = m.Env.PyErr_GivenExceptionMatches(m, lv, vt)
	a = m.M
	if vu == 0 {
		goto bb
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dH:
	lw = Fn3555(m, hd)
	a = m.M
	if lw == 0 {
		goto bb
	}
	V = lw
	goto ba
dG:
	vv = *(*int32)(unsafe.Add(a, uint32(V)+4))
	vw = m.G32
	if vv == vw {
		goto dI
	}
	lC = -2147483647
	lD = aV
	cz = V
	bB = 0
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = he
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bB
	vx = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[36])))
	if bC == 0 {
		lO = cz
		lP = bB
		goto dK
	}
	lE = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < lE {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = lE + 1
dL:
	f = m.Env.PyObject_Vectorcall(m, cz, lD, lC, bC)
	a = m.M
	if bB == 0 {
		goto af
	}
	lF = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < lF {
		goto af
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = lG
	if lG != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
af:
	hh = *(*int32)(unsafe.Add(a, uint32(b)+92))
	lH = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < lH {
		goto bc
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(hh))) = lI
	if lI != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, hh)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	lJ = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < lJ {
		goto bd
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = lK
	if lK != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
bd:
	lL = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < lL {
		goto be
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = lM
	if lM != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
be:
	if f != 0 {
		goto dM
	}
	lN = 0
	lO = lN
	lP = lN
dK:
	E = 0
	sp = E
	sq = E
	sr = j
	ss = 327
	st = d
	su = c
	sv = e
	sw = E
	sx = E
	sy = E
	sz = E
	sA = E
	sB = E
	sC = E
	sD = E
	sE = E
	sF = E
	sG = lO
	sH = lP
	goto cV
dI:
	hf = *(*int32)(unsafe.Add(a, uint32(V)+8))
	hg = *(*int32)(unsafe.Add(a, uint32(V)+12))
	ly = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < ly {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(hg))) = ly + 1
dN:
	lz = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < lz {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(hf))) = lz + 1
dO:
	lA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < lA {
		goto bf
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = lB
	if lB != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bf:
	lC = 2
	lD = b + 64
	cz = hf
	bB = hg
	goto dJ
dM:
	lQ = 0
	g = m.Env.PyList_New(m, lQ)
	a = m.M
	if g == 0 {
		jF = j
		jG = 330
		jH = d
		jI = c
		jJ = e
		jK = f
		jL = 0
		jM = lQ
		goto S
	}
	lR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	vy = m.G11
	if lR == vy {
		goto dP
	}
	vz = m.G13
	if lR != vz {
		goto dQ
	}
dP:
	lS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < lS {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = lS + 1
dR:
	lT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = lT
	hi = lT
	Q = e
dS:
	aW = 0
dT:
	if hi != 0 {
		goto dU
	}
	vB = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	vC = m.G11
	lX = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	fe = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if vB != vC {
		goto dV
	}
	if lX <= fe {
		goto o
	}
	vD = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	hj = *(*int32)(unsafe.Add(a, uint32(vD+fe<<2)))
	lY = *(*int32)(unsafe.Add(a, uint32(hj)))
	if lY < 1073741824 {
		l2 = lY
		hl = hj
		goto bg
	}
	hm = hj
bh:
	vE = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = vE + 1
	aq = hm
dW:
	if aW == 0 {
		goto ag
	}
	qM = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < qM {
		goto ag
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = qN
	if qN != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ag:
	qO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = qO
	qP = m.G1
	yx = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[28])))
	it = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[37])))
	yy = *(*int32)(unsafe.Add(a, uint32(it)+12))
	dz = m.Env.X_PyDict_GetItem_KnownHash(m, yx, it, yy)
	a = m.M
	if dz == qO {
		goto dX
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < qQ {
		J = dz
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = qQ + 1
	J = dz
bi:
	qT = m.G1
	yC = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[28])))
	iu = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[38])))
	yD = *(*int32)(unsafe.Add(a, uint32(iu)+12))
	dA = m.Env.X_PyDict_GetItem_KnownHash(m, yC, iu, yD)
	a = m.M
	if dA == 0 {
		goto dY
	}
	qU = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < qU {
		ar = dA
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = qU + 1
	ar = dA
bj:
	yH = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	yI = m.G32
	if yH == yI {
		goto dZ
	}
	cN = ar
	q1 = -2147483648
	q2 = aV
	bV = 0
d0:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bV
	yJ = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[39])))
	if bW == 0 {
		rb = cN
		rc = bV
		goto d1
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < q3 {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = q3 + 1
d2:
	bX = m.Env.PyObject_Vectorcall(m, cN, q2, q1, bW)
	a = m.M
	if bV == 0 {
		goto ah
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < q4 {
		goto ah
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = q5
	if q5 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
ah:
	q6 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < q6 {
		goto bk
	}
	q7 = q6 + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = q7
	if q7 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
bk:
	q8 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < q8 {
		goto bl
	}
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = q9
	if q9 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
bl:
	if bX != 0 {
		goto d3
	}
	ra = 0
	rb = ra
	rc = ra
d1:
	rd = 0
	f1 = rb
	f2 = rd
	f3 = 332
	cP = aq
	f4 = J
	f5 = rd
	f6 = rc
ai:
	rL = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < rL {
		goto bm
	}
	rM = rL + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = rM
	if rM != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
bm:
	ab = 0
	at = ab
	au = ab
	av = f1
	aw = f2
	ax = 0
	ay = f3
	az = c
	aA = e
	aB = f
	aC = ab
	aD = ab
	aE = ab
	aF = ab
	aG = ab
	aH = g
	aI = ab
	aJ = ab
	aK = Q
	aL = f4
	aM = f5
	aN = ab
	aO = f6
	goto a
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = -1
	lU = 336
	lV = 0
	fd = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if fd == 0 {
		W = 0
		dJ = W
		dK = W
		dL = lU
		dM = c
		dN = e
		dO = f
		dP = W
		dQ = W
		dR = W
		dS = W
		dT = W
		dU = g
		dV = W
		dW = W
		dX = W
		dY = d
		dZ = lV
		goto f
	}
	vA = *(*int32)(unsafe.Add(a, uint32(fd)+4))
	lW = *(*int32)(unsafe.Add(a, uint32(vA)+112))
	if lW != 0 {
		hi = lW
		Q = fd
		goto dS
	}
	ac = 0
	dJ = ac
	dK = ac
	dL = lU
	dM = c
	dN = e
	dO = f
	dP = ac
	dQ = ac
	dR = ac
	dS = ac
	dT = ac
	dU = g
	dV = ac
	dW = ac
	dX = fd
	dY = d
	dZ = lV
	goto f
bn:
	rK = 0
	f1 = rK
	f2 = rG
	f3 = rH
	cP = aq
	f4 = rI
	f5 = rJ
	f6 = rK
	goto ai
aj:
	rG = iB
	rH = iC
	rI = iD
	rJ = 0
	goto bn
bo:
	rF = 0
	iB = rF
	iC = 331
	iD = rF
	goto aj
bp:
	iB = 0
	iC = 332
	iD = J
	goto aj
d4:
	iB = b0
	iC = 330
	iD = 0
	goto aj
h:
	Fn3529(m, dv)
	a = m.M
	ap = 0
	at = ap
	au = ap
	av = dr
	aw = ds
	ax = dt
	ay = du
	az = c
	aA = e
	aB = f
	aC = ap
	aD = ap
	aE = ap
	aF = ap
	aG = ap
	aH = k
	aI = ap
	aJ = ap
	aK = dw
	aL = dx
	aM = dy
	aN = g
	aO = l7
	goto a
bq:
	bU = 0
	dr = bU
	ds = bU
	dt = bU
	du = qL
	dv = bU
	dw = bU
	dx = bU
	dy = bU
	goto h
d5:
	l9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	vI = m.G11
	if l9 == vI {
		goto d6
	}
	vJ = m.G13
	if l9 != vJ {
		goto d7
	}
d6:
	ma = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ma {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ma + 1
d8:
	mb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = mb
	hn = mb
	F = f
d9:
	bE = 0
ea:
	if hn != 0 {
		goto eb
	}
	vL = *(*int32)(unsafe.Add(a, uint32(F)+4))
	vM = m.G11
	me = *(*int32)(unsafe.Add(a, uint32(F)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if vL != vM {
		goto ec
	}
	if me <= fg {
		goto p
	}
	vN = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ho = *(*int32)(unsafe.Add(a, uint32(vN+fg<<2)))
	mf = *(*int32)(unsafe.Add(a, uint32(ho)))
	if mf < 1073741824 {
		mh = mf
		hq = ho
		goto br
	}
	hr = ho
bs:
	vO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = vO + 1
	a7 = hr
ed:
	if bE == 0 {
		goto ak
	}
	pP = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < pP {
		goto ak
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = pQ
	if pQ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
ak:
	pR = m.G1
	yb = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[28])))
	ij = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[37])))
	yc = *(*int32)(unsafe.Add(a, uint32(ij)+12))
	do = m.Env.X_PyDict_GetItem_KnownHash(m, yb, ij, yc)
	a = m.M
	if do == 0 {
		goto ee
	}
	pS = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < pS {
		I = do
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = pS + 1
	I = do
bt:
	pV = m.G1
	yg = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[28])))
	ik = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[38])))
	yh = *(*int32)(unsafe.Add(a, uint32(ik)+12))
	dp = m.Env.X_PyDict_GetItem_KnownHash(m, yg, ik, yh)
	a = m.M
	if dp == 0 {
		goto ef
	}
	pW = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < pW {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = pW + 1
eg:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dp
	a8 = dp
eh:
	yl = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	ym = m.G32
	if yl == ym {
		goto ei
	}
	p4 = -2147483648
	p5 = aV
	dq = a8
	bO = 0
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bO
	yn = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(yn)+uint32(_consts[39])))
	if bP == 0 {
		qe = bO
		goto ek
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < p6 {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = p6 + 1
el:
	bQ = m.Env.PyObject_Vectorcall(m, dq, p5, p4, bP)
	a = m.M
	if bO == 0 {
		goto al
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < p7 {
		goto al
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = p8
	if p8 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
al:
	p9 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < p9 {
		goto bu
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = qa
	if qa != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
bu:
	qb = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < qb {
		goto bv
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = qc
	if qc != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
bv:
	qd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = qd
	if bQ != 0 {
		goto em
	}
	qe = qd
ek:
	qf = 0
	fT = qf
	fU = I
	fV = 340
	fW = qf
	fX = qe
am:
	dr = fT
	ds = 0
	dt = fU
	du = fV
	dv = a7
	dw = F
	dx = fW
	dy = fX
	goto h
en:
	l8 = 336
	cA = 0
	if aW != 0 {
		f1 = cA
		f2 = cA
		f3 = l8
		cP = aW
		f4 = cA
		f5 = cA
		f6 = cA
		goto ai
	}
	X = 0
	iN = X
	iO = X
	iP = cA
	iQ = l8
	iR = c
	iS = e
	iT = f
	iU = X
	iV = X
	iW = X
	iX = X
	iY = X
	iZ = g
	i0 = X
	i1 = X
	i2 = Q
	i3 = d
	i4 = X
	goto Y
o:
	l5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < l5 {
		goto bw
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = l6
	if l6 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bw:
	Fn3529(m, aW)
	a = m.M
	l7 = 0
	k = m.Env.PyList_New(m, l7)
	a = m.M
	if k != 0 {
		goto d5
	}
	qL = 338
	goto bq
dU:
	l3 = m.T0[hi].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	if l3 != 0 {
		aq = l3
		goto dW
	}
	l4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if l4 == 0 {
		goto o
	}
	vF = m.G15
	vG = *(*int32)(unsafe.Add(a, uint32(vF)))
	vH = Fn3576(m, l4, vG)
	a = m.M
	if vH == 0 {
		goto en
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
bg:
	*(*int32)(unsafe.Add(a, uint32(hl))) = l2 + 1
	hm = hl
	goto bh
dV:
	if lX <= fe {
		goto o
	}
	hk = *(*int32)(unsafe.Add(a, uint32(Q+16+fe<<2)))
	lZ = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < lZ {
		hm = hk
		goto bh
	}
	l2 = lZ
	hl = hk
	goto bg
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = -1
	mc = 344
	ff = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if ff == 0 {
		qL = mc
		goto bq
	}
	bD = 0
	vK = *(*int32)(unsafe.Add(a, uint32(ff)+4))
	md = *(*int32)(unsafe.Add(a, uint32(vK)+112))
	if md == bD {
		dr = bD
		ds = bD
		dt = bD
		du = mc
		dv = bD
		dw = ff
		dx = bD
		dy = bD
		goto h
	}
	hn = md
	F = ff
	goto d9
bx:
	qK = 0
	fT = qH
	fU = qI
	fV = qJ
	fW = qK
	fX = qK
	goto am
by:
	qG = 0
	qH = qG
	qI = qG
	qJ = 339
	goto bx
eo:
	fS = 0
	dr = fS
	ds = bT
	dt = fS
	du = 338
	dv = a7
	dw = F
	dx = fS
	dy = fS
	goto h
p:
	mk = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < mk {
		goto bz
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ml
	if ml != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bz:
	Fn3529(m, bE)
	a = m.M
	i = m.Env.PyNumber_Add(m, g, k)
	a = m.M
	if i != 0 {
		goto ep
	}
	jF = j
	jG = 346
	jH = d
	jI = c
	jJ = e
	jK = f
	jL = g
	jM = k
	goto S
eb:
	mi = m.T0[hn].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	if mi != 0 {
		a7 = mi
		goto ed
	}
	mj = m.Env.PyErr_Occurred(m)
	a = m.M
	if mj == 0 {
		goto p
	}
	vP = m.G15
	vQ = *(*int32)(unsafe.Add(a, uint32(vP)))
	vR = Fn3576(m, mj, vQ)
	a = m.M
	if vR != 0 {
		goto eq
	}
	cV = 0
	dr = cV
	ds = cV
	dt = cV
	du = 344
	dv = bE
	dw = F
	dx = cV
	dy = cV
	goto h
br:
	*(*int32)(unsafe.Add(a, uint32(hq))) = mh + 1
	hr = hq
	goto bs
ec:
	if me <= fg {
		goto p
	}
	hp = *(*int32)(unsafe.Add(a, uint32(F+16+fg<<2)))
	mg = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < mg {
		hr = hp
		goto bs
	}
	mh = mg
	hq = hp
	goto br
eq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
ep:
	bF = 0
	n = m.Env.PySet_New(m, bF)
	a = m.M
	if n == bF {
		dk = bF
		dl = bF
		dm = bF
		dn = bF
		goto q
	}
	mm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	vS = m.G11
	if mm == vS {
		goto er
	}
	vT = m.G13
	if mm != vT {
		goto es
	}
er:
	mn = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < mn {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = mn + 1
et:
	mo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = mo
	R = l0
	hs = mo
eu:
	ad = 0
an:
	if hs != 0 {
		goto ev
	}
	vV = *(*int32)(unsafe.Add(a, uint32(R)+4))
	vW = m.G11
	mq = *(*int32)(unsafe.Add(a, uint32(R)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if vV != vW {
		goto ew
	}
	if mq <= fj {
		goto r
	}
	vX = *(*int32)(unsafe.Add(a, uint32(R)+12))
	ht = *(*int32)(unsafe.Add(a, uint32(vX+fj<<2)))
	mr = *(*int32)(unsafe.Add(a, uint32(ht)))
	if mr < 1073741824 {
		mt = mr
		hv = ht
		goto bA
	}
	hw = ht
bB:
	vY = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = vY + 1
	a6 = hw
ex:
	if ad == 0 {
		goto ao
	}
	pE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < pE {
		goto ao
	}
	pF = pE + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = pF
	if pF != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ao:
	x2 = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[40])))
	x3 = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	pH = *(*int32)(unsafe.Add(a, uint32(x3)+72))
	if pH == 0 {
		goto ey
	}
	x4 = m.T0[pH].(func(*base.Module, int32, int32) int32)(m, a6, pG)
	a = m.M
	ao = x4
ez:
	pI = 0
	if ao != 0 {
		goto eA
	}
	ih = pI
	ii = 0
bC:
	dk = ih
	dl = ii
	dm = R
	dn = a6
q:
	Fn3529(m, dn)
	a = m.M
	aa = 0
	at = aa
	au = aa
	av = bF
	aw = dk
	ax = dl
	ay = 347
	az = c
	aA = e
	aB = f
	aC = k
	aD = i
	aE = aa
	aF = aa
	aG = aa
	aH = n
	aI = aa
	aJ = aa
	aK = dm
	aL = aa
	aM = aa
	aN = g
	aO = aa
	goto a
es:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = -1
	cW = 0
	fh = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	if fh == cW {
		dk = cW
		dl = cW
		dm = cW
		dn = cW
		goto q
	}
	fi = 0
	vU = *(*int32)(unsafe.Add(a, uint32(fh)+4))
	mp = *(*int32)(unsafe.Add(a, uint32(vU)+112))
	if mp == fi {
		dk = fi
		dl = fi
		dm = fh
		dn = fi
		goto q
	}
	R = fh
	hs = mp
	goto eu
r:
	mx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < mx {
		goto bD
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = my
	if my != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bD:
	Fn3529(m, ad)
	a = m.M
	mz = 0
	o = m.Env.PySet_New(m, mz)
	a = m.M
	if o != 0 {
		goto eB
	}
	fk = 0
	fK = fk
	fL = fk
	fM = 348
	fN = fk
	fO = fk
ap:
	Fn3529(m, fO)
	a = m.M
	an = 0
	at = an
	au = an
	av = mz
	aw = fK
	ax = fL
	ay = fM
	az = c
	aA = e
	aB = f
	aC = k
	aD = i
	aE = n
	aF = an
	aG = an
	aH = o
	aI = an
	aJ = an
	aK = fN
	aL = an
	aM = an
	aN = g
	aO = an
	goto a
ev:
	mu = m.T0[hs].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	if mu != 0 {
		a6 = mu
		goto ex
	}
	mv = m.Env.PyErr_Occurred(m)
	a = m.M
	if mv == 0 {
		goto r
	}
	vZ = m.G15
	v0 = *(*int32)(unsafe.Add(a, uint32(vZ)))
	v1 = Fn3576(m, mv, v0)
	a = m.M
	if v1 != 0 {
		goto eC
	}
	mw = 0
	dk = mw
	dl = mw
	dm = R
	dn = ad
	goto q
bA:
	*(*int32)(unsafe.Add(a, uint32(hv))) = mt + 1
	hw = hv
	goto bB
ew:
	if mq <= fj {
		goto r
	}
	hu = *(*int32)(unsafe.Add(a, uint32(R+16+fj<<2)))
	ms = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < ms {
		hw = hu
		goto bB
	}
	mt = ms
	hv = hu
	goto bA
eC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
eB:
	mA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < mA {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = mA + 1
eD:
	mB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = mB
	v2 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if v2 < 1 {
		mU = mB
		goto bE
	}
	mC = 0
	hx = mC
	cX = mC
eE:
	v3 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	S = *(*int32)(unsafe.Add(a, uint32(v3+hx<<2)))
	mD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < mD {
		mE = hx
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = mD + 1
	v4 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	mE = v4
eF:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = mE + 1
	if cX == 0 {
		goto aq
	}
	mF = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < mF {
		goto aq
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = mG
	if mG != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
aq:
	v5 = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[40])))
	v6 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	mI = *(*int32)(unsafe.Add(a, uint32(v6)+72))
	if mI == 0 {
		goto eG
	}
	v7 = m.T0[mI].(func(*base.Module, int32, int32) int32)(m, S, mH)
	a = m.M
	ae = v7
eH:
	hy = 0
	hz = 349
	if ae == hy {
		goto bF
	}
	v9 = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[41])))
	wa = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	mK = *(*int32)(unsafe.Add(a, uint32(wa)+72))
	if mK == 0 {
		goto eI
	}
	wb = m.T0[mK].(func(*base.Module, int32, int32) int32)(m, ae, mJ)
	a = m.M
	aX = wb
eJ:
	if aX != 0 {
		goto eK
	}
	fK = hy
	fL = ae
	fM = hz
	fN = i
	fO = S
	goto ap
bF:
	fK = hy
	fL = 0
	fM = hz
	fN = i
	fO = S
	goto ap
bE:
	mV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < mV {
		goto bG
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = mW
	if mW != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bG:
	Fn3529(m, mU)
	a = m.M
	mX = 0
	l = m.Env.PyList_New(m, mX)
	a = m.M
	if l != 0 {
		goto eL
	}
	mY = 351
eM:
	fl = 0
	fF = fl
	fG = fl
	fH = mY
	fI = fl
	fJ = fl
ar:
	Fn3529(m, fJ)
	a = m.M
	a5 = 0
	at = a5
	au = a5
	av = mX
	aw = fF
	ax = fG
	ay = fH
	az = c
	aA = e
	aB = f
	aC = k
	aD = i
	aE = n
	aF = o
	aG = a5
	aH = l
	aI = a5
	aJ = a5
	aK = fI
	aL = a5
	aM = a5
	aN = g
	aO = a5
	goto a
eN:
	mU = S
	goto bE
eG:
	v8 = m.Env.PyObject_GetAttr(m, S, mH)
	a = m.M
	ae = v8
	goto eH
eI:
	wc = m.Env.PyObject_GetAttr(m, ae, mJ)
	a = m.M
	aX = wc
	goto eJ
eK:
	mL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < mL {
		goto bH
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = mM
	if mM != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bH:
	mN = m.Env.PySet_Contains(m, n, aX)
	a = m.M
	if -1 < mN {
		mQ = mN
		goto bI
	}
	mO = 0
	mP = Fn3688(m, n, aX)
	a = m.M
	if mO <= mP {
		mQ = mP
		goto bI
	}
	fK = aX
	fL = mO
	fM = hz
	fN = i
	fO = S
	goto ap
bI:
	mR = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < mR {
		goto bJ
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = mS
	if mS != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bJ:
	if mQ != 0 {
		goto eO
	}
	wd = m.Env.PySet_Add(m, o, S)
	a = m.M
	if wd != 0 {
		goto bF
	}
eO:
	mT = *(*int32)(unsafe.Add(a, uint32(b)+88))
	we = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if mT < we {
		hx = mT
		cX = S
		goto eE
	}
	goto eN
eP:
	cB = m.Env.PySequence_List(m, o)
	a = m.M
	if cB != 0 {
		goto eQ
	}
	hB = 0
	fF = hB
	fG = hB
	fH = hA
	fI = bG
	fJ = hB
	goto ar
eL:
	hA = 361
	bG = m.Env.PySequence_List(m, l0)
	a = m.M
	if bG != 0 {
		goto eP
	}
	mY = hA
	goto eM
eQ:
	G = m.Env.PyNumber_Add(m, bG, cB)
	a = m.M
	if G == 0 {
		mZ = 0
		fF = cB
		fG = mZ
		fH = hA
		fI = bG
		fJ = mZ
		goto ar
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < m0 {
		goto bK
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = m1
	if m1 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bK:
	m2 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < m2 {
		goto bL
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = m3
	if m3 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
bL:
	m4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < m4 {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = m4 + 1
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	m5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < m5 {
		goto bM
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = m6
	if m6 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bM:
	wf = m.G5
	wg = m.G14
	wh = m.G26
	m7 = base.B2i32(l1 == wh)
	wi = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cC = 0
	fm = wi
eS:
	hC = *(*int32)(unsafe.Add(a, uint32(b)+88))
	wj = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if wj <= hC {
		goto eT
	}
	wk = *(*int32)(unsafe.Add(a, uint32(G)+12))
	z = *(*int32)(unsafe.Add(a, uint32(wk+hC<<2)))
	m8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < m8 {
		m9 = hC
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = m8 + 1
	wl = *(*int32)(unsafe.Add(a, uint32(b)+88))
	m9 = wl
eU:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = m9 + 1
	if cC == 0 {
		goto as
	}
	na = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < na {
		goto as
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = nb
	if nb != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
as:
	if m7|(base.B2i32(l1 == wg)|base.B2i32(l1 == wf)) != 0 {
		ne = m7
		goto bN
	}
	nc = 0
	nd = m.Env.PyObject_IsTrue(m, l1)
	a = m.M
	if nc <= nd {
		ne = nd
		goto bN
	}
	fC = nc
	fD = 356
	fE = fm
at:
	dg = fC
	dh = fD
	di = 0
	dj = fE
s:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dj
	fF = G
	fG = dg
	fH = dh
	fI = di
	fJ = z
	goto ar
bO:
	pD = 0
	fC = pD
	fD = pC
	fE = pD
	goto at
bP:
	pC = 356
	goto bO
eV:
	dg = 0
	dh = 351
	di = Z
	dj = ig
	goto s
au:
	xS = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(xS)+uint32(_consts[42])))
	xT = *(*int32)(unsafe.Add(a, uint32(z)+4))
	pt = *(*int32)(unsafe.Add(a, uint32(xT)+72))
	if pt == 0 {
		goto eW
	}
	xU = m.T0[pt].(func(*base.Module, int32, int32) int32)(m, z, ps)
	a = m.M
	am = xU
eX:
	pu = 359
	if am == 0 {
		fC = cL
		fD = pu
		fE = ic
		goto at
	}
	xW = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(xW)+uint32(_consts[43])))
	xX = *(*int32)(unsafe.Add(a, uint32(am)+4))
	pw = *(*int32)(unsafe.Add(a, uint32(xX)+72))
	if pw == 0 {
		goto eY
	}
	xY = m.T0[pw].(func(*base.Module, int32, int32) int32)(m, am, pv)
	a = m.M
	fA = xY
eZ:
	if fA != 0 {
		goto e0
	}
	dg = cL
	dh = pu
	di = am
	dj = 0
	goto s
bQ:
	xO = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(xO)+uint32(_consts[32])))
	xP = *(*int32)(unsafe.Add(a, uint32(z)+4))
	pr = *(*int32)(unsafe.Add(a, uint32(xP)+72))
	if pr == 0 {
		goto e1
	}
	xQ = m.T0[pr].(func(*base.Module, int32, int32) int32)(m, z, pq)
	a = m.M
	ib = xQ
e2:
	if ib != 0 {
		cL = ib
		ic = ia
		goto au
	}
	fC = 0
	fD = 355
	fE = ia
	goto at
bR:
	pm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < pm {
		goto bS
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = pn
	if pn != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bS:
	if pl != 0 {
		ia = 0
		goto bQ
	}
	po = 0
	xL = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(xL)+uint32(_consts[33])))
	pp = *(*int32)(unsafe.Add(a, uint32(h9)))
	if 1073741823 < pp {
		cL = h9
		ic = po
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(h9))) = pp + 1
	xM = m.G1
	xN = *(*int32)(unsafe.Add(a, uint32(xM)+uint32(_consts[33])))
	cL = xN
	ic = po
	goto au
eT:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fm
	nx = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < nx {
		goto bT
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ny
	if ny != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bT:
	Fn3529(m, cC)
	a = m.M
	nz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < nz {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = nz + 1
e3:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	wx = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[44])))
	if bH == 0 {
		nD = j
		goto e4
	}
	nA = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < nA {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = nA + 1
e5:
	wy = m.G1
	wz = *(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[45])))
	u = m.Env.PyObject_VectorcallMethod(m, wz, b+64, int32(-2147483647), bH)
	a = m.M
	Fn3529(m, j)
	a = m.M
	nB = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < nB {
		goto bU
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = nC
	if nC != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bU:
	if u != 0 {
		goto e6
	}
	nD = 0
e4:
	ag = 0
	a9 = ag
	ba = b
	bb = ag
	bc = nD
	bd = ag
	be = j
	bf = 363
	bg = d
	bh = c
	bi = e
	bj = f
	bk = g
	bl = k
	bm = i
	bn = n
	bo = o
	bp = l
	bq = ag
	br = ag
	bs = ag
	bt = ag
	bu = ag
	bv = ag
	goto b
bN:
	if ne != 0 {
		ia = fm
		goto bQ
	}
	nf = m.G1
	wm = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[28])))
	hD = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[46])))
	wn = *(*int32)(unsafe.Add(a, uint32(hD)+12))
	cY = m.Env.X_PyDict_GetItem_KnownHash(m, wm, hD, wn)
	a = m.M
	if cY == 0 {
		goto e7
	}
	ng = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < ng {
		af = cY
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = ng + 1
	af = cY
bV:
	wr = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ws = m.G32
	if wr == ws {
		goto e8
	}
	cZ = af
	nn = -2147483647
	cD = 0
	no = aV
e9:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cD
	np = 0
	Y = Fn3548(m, cZ, no, nn, np)
	a = m.M
	if cD == np {
		goto av
	}
	nq = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < nq {
		goto av
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = nr
	if nr != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
av:
	ns = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < ns {
		goto bW
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = nt
	if nt != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
bW:
	nu = 356
	if Y == 0 {
		pC = nu
		goto bO
	}
	wt = m.G26
	if Y == wt {
		goto bX
	}
	wu = m.G14
	if Y == wu {
		goto bX
	}
	wv = m.G5
	if Y != wv {
		goto fa
	}
bX:
	ww = m.G26
	pl = base.B2i32(Y == ww)
	goto bR
e7:
	nh = m.Env.PyErr_Occurred(m)
	a = m.M
	if nh == 0 {
		goto fb
	}
	wo = m.G20
	wp = *(*int32)(unsafe.Add(a, uint32(wo)))
	wq = m.Env.PyErr_GivenExceptionMatches(m, nh, wp)
	a = m.M
	if wq == 0 {
		goto bP
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fb:
	ni = Fn3555(m, hD)
	a = m.M
	if ni == 0 {
		goto bP
	}
	af = ni
	goto bV
e8:
	hE = *(*int32)(unsafe.Add(a, uint32(af)+8))
	hF = *(*int32)(unsafe.Add(a, uint32(af)+12))
	nj = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < nj {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(hF))) = nj + 1
fc:
	nk = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < nk {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(hE))) = nk + 1
fd:
	nl = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < nl {
		goto bY
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = nm
	if nm != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bY:
	cZ = hE
	nn = 2
	cD = hF
	no = b + 64
	goto e9
fa:
	nv = 0
	nw = m.Env.PyObject_IsTrue(m, Y)
	a = m.M
	if nv <= nw {
		pl = nw
		goto bR
	}
	dg = nv
	dh = nu
	di = Y
	dj = 0
	goto s
e6:
	nE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	wA = m.G13
	if nE == wA {
		goto fe
	}
	wB = m.G11
	if nE != wB {
		goto ff
	}
	nF = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if nF != 2 {
		c0 = nF
		goto bZ
	}
	nG = *(*int32)(unsafe.Add(a, uint32(u)+12))
	fn = *(*int32)(unsafe.Add(a, uint32(nG)))
	nH = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < nH {
		nI = nG
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(fn))) = nH + 1
	wC = *(*int32)(unsafe.Add(a, uint32(u)+12))
	nI = wC
fg:
	hG = *(*int32)(unsafe.Add(a, uint32(nI)+4))
	nJ = *(*int32)(unsafe.Add(a, uint32(hG)))
	if nJ <= 1073741823 {
		nQ = nJ
		hJ = hG
		nR = fn
		goto b0
	}
	c1 = hG
	c2 = fn
b1:
	nS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < nS {
		q = c1
		p = c2
		goto t
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = nT
	if nT == 0 {
		nZ = u
		n0 = c1
		n1 = c2
		goto b2
	}
	q = c1
	p = c2
t:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cE
	wN = m.G1
	wO = *(*int32)(unsafe.Add(a, uint32(wN)+uint32(_consts[47])))
	ah = Fn3542(m, wO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ah
	hL = 364
	if ah == cE {
		h6 = cE
		goto aw
	}
	wP = m.G1
	wQ = *(*int32)(unsafe.Add(a, uint32(wP)+uint32(_consts[48])))
	hM = Fn3542(m, wQ)
	a = m.M
	if hM == 0 {
		h6 = cE
		goto aw
	}
	aZ = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aZ == 0 {
		pe = hM
		goto b3
	}
	wR = m.G33
	n2 = *(*int32)(unsafe.Add(a, uint32(wR)))
	if 1073741823 < n2 {
		goto fh
	}
	wS = m.G33
	*(*int32)(unsafe.Add(a, uint32(wS))) = n2 + 1
fh:
	*(*int32)(unsafe.Add(a, uint32(aZ)+20)) = hM
	wT = m.G33
	*(*int32)(unsafe.Add(a, uint32(aZ)+16)) = wT
	wU = m.G9
	hN = Fn3550(m, wU, aZ)
	a = m.M
	if hN == 0 {
		o7 = aZ
		goto b4
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < n3 {
		goto b5
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = n4
	if n4 != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
b5:
	a0 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if a0 == 0 {
		pe = hN
		goto b3
	}
	wV = m.G33
	n5 = *(*int32)(unsafe.Add(a, uint32(wV)))
	if 1073741823 < n5 {
		goto fi
	}
	wW = m.G33
	*(*int32)(unsafe.Add(a, uint32(wW))) = n5 + 1
fi:
	*(*int32)(unsafe.Add(a, uint32(a0)+20)) = hN
	wX = m.G33
	*(*int32)(unsafe.Add(a, uint32(a0)+16)) = wX
	wY = m.G9
	c4 = Fn3550(m, wY, a0)
	a = m.M
	if c4 == 0 {
		o7 = a0
		goto b4
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < n6 {
		goto b6
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = n7
	if n7 != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
b6:
	wZ = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	w0 = m.G32
	if wZ == w0 {
		goto fj
	}
	fp = -2147483646
	bJ = ah
	c6 = 0
	fq = aV
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c6
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c4
	bK = Fn3548(m, bJ, fq, fp, 0)
	a = m.M
	Fn3529(m, c6)
	a = m.M
	oc = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < oc {
		goto b7
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = od
	if od != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
b7:
	oe = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < oe {
		goto b8
	}
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = of
	if of != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
b8:
	hQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hQ
	if bK == hQ {
		h6 = hQ
		goto aw
	}
	w1 = m.G5
	if bK != w1 {
		goto fk
	}
	og = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = og + 23978
	w2 = m.G4
	w3 = *(*int32)(unsafe.Add(a, uint32(w2)))
	w4 = m.Env.PyErr_Format(m, w3, og+106591, b)
	a = m.M
	w5 = m.G5
	sM = w5
	sN = j
	sO = 364
	sP = d
	sQ = c
	sR = e
	sS = f
	sT = g
	sU = k
	sV = i
	sW = n
	sX = o
	sY = l
	sZ = p
	s0 = q
	s1 = 0
	goto aQ
ay:
	fz = 0
	dJ = fz
	dK = fz
	dL = h7
	dM = c
	dN = e
	dO = f
	dP = k
	dQ = i
	dR = n
	dS = o
	dT = l
	dU = u
	dV = fz
	dW = h8
	dX = fz
	dY = d
	dZ = g
	goto f
b9:
	pg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < pg {
		goto ca
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ph
	if ph != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ca:
	pi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = pi
	xH = Fn3680(m)
	a = m.M
	if xH != 0 {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pf
	pj = m.G1
	if bI != 0 {
		goto fm
	}
	pk = 29040
fn:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pj + pk
	xI = m.G34
	xJ = *(*int32)(unsafe.Add(a, uint32(xI)))
	xK = m.Env.PyErr_Format(m, xJ, pj+55460, b+48)
	a = m.M
fl:
	fy = 0
	r7 = fy
	r8 = fy
	r9 = j
	sa = 363
	sb = d
	sc = c
	sd = e
	se = f
	sf = g
	sg = k
	sh = i
	si = n
	sj = o
	sk = l
	sl = pi
	sm = fy
	sn = fy
	so = bI
	goto cU
b2:
	m.Env.X_Py_Dealloc(m, nZ)
	a = m.M
	q = n0
	p = n1
	goto t
fo:
	nU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < nU {
		goto cb
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = nV
	if nV != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
cb:
	wK = *(*int32)(unsafe.Add(a, uint32(H)+4))
	hK = *(*int32)(unsafe.Add(a, uint32(wK)+112))
	bI = m.T0[hK].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	if bI != 0 {
		goto fp
	}
	pf = 0
	goto b9
cc:
	h7 = 363
	h8 = 0
	goto ay
ff:
	H = m.Env.PyObject_GetIter(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H
	if H != 0 {
		goto fo
	}
	goto cc
b0:
	*(*int32)(unsafe.Add(a, uint32(hJ))) = nQ + 1
	c1 = hJ
	c2 = nR
	goto b1
fq:
	fo = *(*int32)(unsafe.Add(a, uint32(u)+16))
	nO = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < nO {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(fo))) = nO + 1
fr:
	hI = *(*int32)(unsafe.Add(a, uint32(u)+20))
	nP = *(*int32)(unsafe.Add(a, uint32(hI)))
	if 1073741824 <= nP {
		c1 = hI
		c2 = fo
		goto b1
	}
	nQ = nP
	hJ = hI
	nR = fo
	goto b0
bZ:
	if c0 < 3 {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	wD = m.G1
	wE = m.G34
	wF = *(*int32)(unsafe.Add(a, uint32(wE)))
	wG = m.Env.PyErr_Format(m, wF, wD+106415, b+16)
	a = m.M
	goto cc
fe:
	nK = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if nK == 2 {
		goto fq
	}
	c0 = nK
	goto bZ
fs:
	hH = 0
	nL = 363
	if c0 < hH {
		h7 = nL
		h8 = hH
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c0
	nM = m.G1
	if c0 == 1 {
		goto ft
	}
	nN = 29040
fu:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = nM + nN
	wH = m.G34
	wI = *(*int32)(unsafe.Add(a, uint32(wH)))
	wJ = m.Env.PyErr_Format(m, wI, nM+55460, b+32)
	a = m.M
	h7 = nL
	h8 = hH
	goto ay
ft:
	nN = 106951
	goto fu
fp:
	c3 = m.T0[hK].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	if c3 == 0 {
		pf = 1
		goto b9
	}
	nW = 0
	wL = m.T0[hK].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	wM = Fn3683(m, wL)
	a = m.M
	if !(nW <= wM) {
		aY = 0
		eK = aY
		eL = aY
		eM = c3
		eN = nW
		eO = j
		eP = 363
		eQ = d
		eR = c
		eS = e
		eT = f
		eU = g
		eV = k
		eW = i
		eX = n
		eY = o
		eZ = l
		e0 = aY
		e1 = aY
		e2 = aY
		e3 = bI
		e4 = aY
		e5 = aY
		e6 = aY
		goto aK
	}
	nX = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < nX {
		q = c3
		p = bI
		goto t
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = nY
	if nY != 0 {
		q = c3
		p = bI
		goto t
	}
	nZ = H
	n0 = c3
	n1 = bI
	goto b2
aw:
	ts = j
	tt = hL
	tu = d
	tv = c
	tw = e
	tx = f
	ty = g
	tz = k
	tA = i
	tB = n
	tC = o
	tD = l
	tE = p
	tF = q
	tG = h6
	goto aM
b3:
	df = 0
	b3 = df
	bw = b
	aQ = df
	aR = pe
	b4 = j
	cQ = hL
	b5 = d
	b6 = c
	b7 = e
	b8 = f
	b9 = g
	ca = k
	cb = i
	cc = n
	cd = o
	ce = l
	cf = p
	cg = q
	ch = cE
	aS = df
	aT = df
	aU = df
	goto c
cd:
	tJ = o9
	tK = j
	tL = pa
	tM = d
	tN = c
	tO = e
	tP = f
	tQ = g
	tR = k
	tS = i
	tT = n
	tU = o
	tV = l
	tW = p
	tX = q
	tY = pb
	tZ = pc
	t0 = 0
	t1 = pd
	goto aL
b4:
	o8 = 0
	o9 = o8
	pa = hL
	pb = cE
	pc = o8
	pd = o7
	goto cd
fj:
	cF = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	n8 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < n8 {
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = n8 + 1
fv:
	n9 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < n9 {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = n9 + 1
fw:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cF
	hO = 3
	hP = b + 64
	oa = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < oa {
		fp = hO
		bJ = cF
		c6 = c5
		fq = hP
		goto ax
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ob
	if ob != 0 {
		fp = hO
		bJ = cF
		c6 = c5
		fq = hP
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	fp = hO
	bJ = cF
	c6 = c5
	fq = hP
	goto ax
fk:
	oh = 0
	w6 = m.G1
	w7 = *(*int32)(unsafe.Add(a, uint32(w6)+uint32(_consts[49])))
	ai = Fn3679(m, bK, oh, w7, b+84, b+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ai
	if ai == 0 {
		cG = 0
		a9 = cG
		ba = b
		bb = cG
		bc = bK
		bd = oh
		be = j
		bf = 364
		bg = d
		bh = c
		bi = e
		bj = f
		bk = g
		bl = k
		bm = i
		bn = n
		bo = o
		bp = l
		bq = p
		br = q
		bs = cG
		bt = cG
		bu = cG
		bv = cG
		goto b
	}
	oi = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < oi {
		goto ce
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = oj
	if oj != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
ce:
	fr = 0
	Fn3529(m, fr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fr
	ok = fr
	a1 = fr
fx:
	w8 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	w9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bL = ok
fy:
	xa = Fn3677(m, ai, w9, b+88, 0, b+92, w8)
	a = m.M
	switch xa + 1 {
	case 0:
		goto fz
	case 1:
		goto fA
	default:
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn3529(m, bL)
	a = m.M
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c7
	xb = m.G1
	xc = *(*int32)(unsafe.Add(a, uint32(xb)+uint32(_consts[50])))
	ol = m.Env.PySequence_Contains(m, aj, xc)
	a = m.M
	if c7 <= ol {
		goto fB
	}
	dd = c7
	de = 365
u:
	o2 = 0
	o3 = o2
	o4 = dd
	o5 = de
	o6 = o2
fC:
	fx = 0
	at = a1
	au = aj
	av = o3
	aw = fx
	ax = o4
	ay = o5
	az = c
	aA = e
	aB = f
	aC = k
	aD = i
	aE = n
	aF = o
	aG = l
	aH = ai
	aI = q
	aJ = p
	aK = fx
	aL = fx
	aM = fx
	aN = g
	aO = o6
	goto a
az:
	jN = a1
	jO = j
	jP = h4
	jQ = d
	jR = c
	jS = e
	jT = f
	jU = g
	jV = k
	jW = i
	jX = n
	jY = o
	jZ = l
	j0 = p
	j1 = q
	j2 = bL
	j3 = h5
	goto R
cf:
	s3 = a1
	s4 = o1
	s5 = j
	s6 = 373
	s7 = d
	s8 = c
	s9 = e
	ta = f
	tb = g
	tc = k
	td = i
	te = n
	tf = o
	tg = l
	th = p
	ti = q
	tj = bL
	tk = 0
	goto aP
cg:
	dJ = a1
	dK = bL
	dL = oZ
	dM = c
	dN = e
	dO = f
	dP = k
	dQ = i
	dR = n
	dS = o
	dT = l
	dU = o0
	dV = q
	dW = p
	dX = 0
	dY = d
	dZ = g
	goto f
fz:
	oZ = 364
	o0 = ai
	goto cg
fA:
	oE = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < oE {
		goto ch
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = oF
	if oF != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ch:
	xs = m.G1
	xt = *(*int32)(unsafe.Add(a, uint32(xs)+uint32(_consts[47])))
	al = Fn3542(m, xt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = al
	oG = 373
	hW = 0
	if al == hW {
		h4 = oG
		h5 = hW
		goto az
	}
	xu = m.G1
	xv = *(*int32)(unsafe.Add(a, uint32(xu)+uint32(_consts[48])))
	hX = Fn3542(m, xv)
	a = m.M
	if hX == 0 {
		h4 = oG
		h5 = hW
		goto az
	}
	a3 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if a3 == 0 {
		o1 = hX
		goto cf
	}
	xw = m.G33
	oH = *(*int32)(unsafe.Add(a, uint32(xw)))
	if 1073741823 < oH {
		goto fD
	}
	xx = m.G33
	*(*int32)(unsafe.Add(a, uint32(xx))) = oH + 1
fD:
	*(*int32)(unsafe.Add(a, uint32(a3)+20)) = hX
	xy = m.G33
	*(*int32)(unsafe.Add(a, uint32(a3)+16)) = xy
	xz = m.G9
	hY = Fn3550(m, xz, a3)
	a = m.M
	if hY != 0 {
		goto fE
	}
	oM = 373
	oN = a3
fF:
	o9 = a1
	pa = oM
	pb = bL
	pc = 0
	pd = oN
	goto cd
fG:
	cJ = 0
	at = ft
	au = aj
	av = cJ
	aw = cJ
	ax = hV
	ay = 367
	az = c
	aA = e
	aB = f
	aC = k
	aD = i
	aE = n
	aF = o
	aG = l
	aH = ai
	aI = q
	aJ = p
	aK = cJ
	aL = cJ
	aM = cJ
	aN = g
	aO = cJ
	goto a
fH:
	c8 = 366
	xd = m.G1
	xe = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[47])))
	ak = Fn3542(m, xe)
	a = m.M
	if ak == 0 {
		dd = c7
		de = c8
		goto u
	}
	om = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	xf = m.G9
	xg = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(xg)+uint32(_consts[50])))
	if om == xf {
		goto fI
	}
	xh = m.G10
	if om != xh {
		goto fJ
	}
fI:
	xi = Fn3666(m, aj, on)
	a = m.M
	cH = xi
fK:
	if cH != 0 {
		goto fL
	}
	o3 = 0
	o4 = c7
	o5 = c8
	o6 = ak
	goto fC
fB:
	if ol != 1 {
		bL = aj
		goto fy
	}
	goto fH
fJ:
	xj = m.Env.PyObject_GetItem(m, aj, on)
	a = m.M
	cH = xj
	goto fK
fL:
	xk = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	xl = m.G32
	if xk == xl {
		goto fM
	}
	os = -2147483646
	hT = 0
	ot = aV
	c9 = ak
fN:
	xm = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = xm
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hT
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cH
	a2 = Fn3548(m, c9, ot, os, 0)
	a = m.M
	Fn3529(m, hT)
	a = m.M
	ou = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < ou {
		goto ci
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = ov
	if ov != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
ci:
	ow = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < ow {
		goto cj
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = ox
	if ox != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
cj:
	hU = 0
	if a2 == hU {
		dd = hU
		de = c8
		goto u
	}
	oy = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < oy {
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = oy + 1
fO:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a2
	oz = m.G1
	xn = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = xn
	xo = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[52])))
	cI = m.Env.PyObject_VectorcallMethod(m, xo, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cI
	Fn3529(m, a2)
	a = m.M
	oA = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < oA {
		goto ck
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = oB
	if oB != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
ck:
	if cI == 0 {
		dd = hU
		de = c8
		goto u
	}
	fs = 0
	ft = Fn3651(m, cI, fs, fs)
	a = m.M
	if ft == fs {
		dd = fs
		de = c8
		goto u
	}
	oC = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < oC {
		goto cl
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = oD
	if oD != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
cl:
	hV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hV
	Fn3529(m, a1)
	a = m.M
	xp = m.G1
	xq = *(*int32)(unsafe.Add(a, uint32(xp)+uint32(_consts[50])))
	xr = m.Env.PyObject_SetItem(m, aj, xq, ft)
	a = m.M
	if hV <= xr {
		ok = aj
		a1 = ft
		goto fx
	}
	goto fG
fM:
	hR = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	hS = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	oo = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741823 < oo {
		goto fP
	}
	*(*int32)(unsafe.Add(a, uint32(hS))) = oo + 1
fP:
	op = *(*int32)(unsafe.Add(a, uint32(hR)))
	if 1073741823 < op {
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(hR))) = op + 1
fQ:
	oq = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < oq {
		goto cm
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = or
	if or != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
cm:
	os = 3
	hT = hS
	ot = b + 64
	c9 = hR
	goto fN
fR:
	oO = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < oO {
		goto cn
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = oP
	if oP != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
cn:
	xE = *(*int32)(unsafe.Add(a, uint32(al)+4))
	xF = m.G32
	if xE == xF {
		goto fS
	}
	fu = -2147483646
	bM = al
	dc = 0
	fv = aV
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = da
	h1 = Fn3548(m, bM, fv, fu, 0)
	a = m.M
	Fn3529(m, dc)
	a = m.M
	oU = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < oU {
		goto co
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = oV
	if oV != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
co:
	oW = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < oW {
		goto cp
	}
	oX = oW + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = oX
	if oX != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
cp:
	h2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h2
	if h1 == h2 {
		h4 = oL
		h5 = h2
		goto az
	}
	h3 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h3
	if h3 != 0 {
		goto fT
	}
	oZ = 373
	o0 = h1
	goto cg
fE:
	oI = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < oI {
		goto cq
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = oJ
	if oJ != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
cq:
	a4 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if a4 == 0 {
		o1 = hY
		goto cf
	}
	xA = m.G33
	oK = *(*int32)(unsafe.Add(a, uint32(xA)))
	if 1073741823 < oK {
		goto fU
	}
	xB = m.G33
	*(*int32)(unsafe.Add(a, uint32(xB))) = oK + 1
fU:
	*(*int32)(unsafe.Add(a, uint32(a4)+20)) = hY
	xC = m.G33
	*(*int32)(unsafe.Add(a, uint32(a4)+16)) = xC
	oL = 373
	xD = m.G9
	da = Fn3550(m, xD, a4)
	a = m.M
	if da != 0 {
		goto fR
	}
	oM = oL
	oN = a4
	goto fF
fS:
	cK = *(*int32)(unsafe.Add(a, uint32(al)+8))
	db = *(*int32)(unsafe.Add(a, uint32(al)+12))
	oQ = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < oQ {
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = oQ + 1
fV:
	oR = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < oR {
		goto fW
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = oR + 1
fW:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cK
	hZ = 3
	h0 = b + 64
	oS = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < oS {
		fu = hZ
		bM = cK
		dc = db
		fv = h0
		goto aA
	}
	oT = oS + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = oT
	if oT != 0 {
		fu = hZ
		bM = cK
		dc = db
		fv = h0
		goto aA
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	fu = hZ
	bM = cK
	dc = db
	fv = h0
	goto aA
fT:
	oY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < oY {
		fw = h3
		goto fX
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = oY + 1
	xG = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fw = xG
fX:
	*(*int32)(unsafe.Add(a, uint32(fw)+20)) = h1
	*(*int32)(unsafe.Add(a, uint32(fw)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	gy = a1
	gz = b
	gA = fw
	gB = j
	gC = d
	gD = c
	gE = e
	gF = f
	gG = g
	gH = k
	gI = i
	gJ = n
	gK = o
	gL = l
	gM = p
	gN = q
	gO = bL
	goto cY
fm:
	pk = 106951
	goto fn
e1:
	xR = m.Env.PyObject_GetAttr(m, z, pq)
	a = m.M
	ib = xR
	goto e2
eW:
	xV = m.Env.PyObject_GetAttr(m, z, ps)
	a = m.M
	am = xV
	goto eX
eY:
	xZ = m.Env.PyObject_GetAttr(m, am, pv)
	a = m.M
	fA = xZ
	goto eZ
e0:
	px = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < px {
		goto cr
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = py
	if py != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
cr:
	Z = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if Z == 0 {
		dg = cL
		dh = 353
		di = 0
		dj = fA
		goto s
	}
	pz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < pz {
		goto fY
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = pz + 1
fY:
	*(*int32)(unsafe.Add(a, uint32(Z)+24)) = fA
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = cL
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = z
	x0 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	id = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if x0 <= id {
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = id + 1
	x1 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(x1+id<<2))) = Z
	fB = 0
aB:
	ig = 0
	if fB == ig {
		cC = z
		fm = ig
		goto eS
	}
	goto eV
fZ:
	ie = m.Env.PyList_Append(m, l, Z)
	a = m.M
	pA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < pA {
		fB = ie
		goto aB
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = pB
	if pB != 0 {
		fB = ie
		goto aB
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	fB = ie
	goto aB
ey:
	x5 = m.Env.PyObject_GetAttr(m, a6, pG)
	a = m.M
	ao = x5
	goto ez
f0:
	pN = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < pN {
		ad = a6
		goto an
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = pO
	if pO != 0 {
		ad = a6
		goto an
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
	ad = a6
	goto an
eA:
	x6 = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[41])))
	x7 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	pK = *(*int32)(unsafe.Add(a, uint32(x7)+72))
	if pK == 0 {
		goto f1
	}
	x8 = m.T0[pK].(func(*base.Module, int32, int32) int32)(m, ao, pJ)
	a = m.M
	bN = x8
f2:
	if bN != 0 {
		goto f3
	}
	ih = ao
	ii = 0
	goto bC
f1:
	x9 = m.Env.PyObject_GetAttr(m, ao, pJ)
	a = m.M
	bN = x9
	goto f2
f3:
	pL = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < pL {
		goto cs
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = pM
	if pM != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
cs:
	ya = m.Env.PySet_Add(m, n, bN)
	a = m.M
	if ya == 0 {
		goto f0
	}
	ih = pI
	ii = bN
	goto bC
ee:
	pT = m.Env.PyErr_Occurred(m)
	a = m.M
	if pT == 0 {
		goto f4
	}
	yd = m.G20
	ye = *(*int32)(unsafe.Add(a, uint32(yd)))
	yf = m.Env.PyErr_GivenExceptionMatches(m, pT, ye)
	a = m.M
	if yf == 0 {
		goto by
	}
	m.Env.PyErr_Clear(m)
	a = m.M
f4:
	pU = Fn3555(m, ij)
	a = m.M
	if pU == 0 {
		goto by
	}
	I = pU
	goto bt
ef:
	pX = m.Env.PyErr_Occurred(m)
	a = m.M
	if pX == 0 {
		goto ct
	}
	yi = m.G20
	yj = *(*int32)(unsafe.Add(a, uint32(yi)))
	yk = m.Env.PyErr_GivenExceptionMatches(m, pX, yj)
	a = m.M
	if yk != 0 {
		goto f5
	}
	pY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = pY
	pZ = pY
f6:
	qH = pZ
	qI = I
	qJ = 340
	goto bx
ct:
	il = Fn3555(m, ik)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = il
	if il != 0 {
		a8 = il
		goto eh
	}
	pZ = 0
	goto f6
f5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ct
ei:
	fP = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	im = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	p0 = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < p0 {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(im))) = p0 + 1
f7:
	p1 = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < p1 {
		goto f8
	}
	*(*int32)(unsafe.Add(a, uint32(fP))) = p1 + 1
f8:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fP
	p2 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < p2 {
		goto cu
	}
	p3 = p2 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = p3
	if p3 != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
cu:
	p4 = 1
	p5 = b + 64
	dq = fP
	bO = im
	goto ej
em:
	yo = m.G1
	qg = *(*int32)(unsafe.Add(a, uint32(yo)+uint32(_consts[53])))
	yp = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	qh = *(*int32)(unsafe.Add(a, uint32(yp)+72))
	if qh == 0 {
		goto f9
	}
	yq = m.T0[qh].(func(*base.Module, int32, int32) int32)(m, a7, qg)
	a = m.M
	fQ = yq
ga:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fQ
	if fQ != 0 {
		goto gb
	}
	qi = 0
	fT = bQ
	fU = I
	fV = 341
	fW = qi
	fX = qi
	goto am
f9:
	yr = m.Env.PyObject_GetAttr(m, a7, qg)
	a = m.M
	fQ = yr
	goto ga
gb:
	ys = *(*int32)(unsafe.Add(a, uint32(I)+4))
	yt = m.G32
	if ys == yt {
		goto gc
	}
	cM = I
	qn = kG
	qo = -2147483648
	bR = 0
gd:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fQ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bR
	qp = m.G1
	yu = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = yu
	bS = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[54])))
	if bS == 0 {
		qB = bQ
		qC = cM
		qD = bR
		goto ge
	}
	qq = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < qq {
		goto gf
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = qq + 1
gf:
	bT = m.Env.PyObject_Vectorcall(m, cM, qn, qo, bS)
	a = m.M
	if bR == 0 {
		goto aC
	}
	qr = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < qr {
		goto aC
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = qs
	if qs != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
aC:
	qt = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < qt {
		goto cv
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = qu
	if qu != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
cv:
	ip = *(*int32)(unsafe.Add(a, uint32(b)+92))
	qv = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741823 < qv {
		goto cw
	}
	qw = qv + -1
	*(*int32)(unsafe.Add(a, uint32(ip))) = qw
	if qw != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, ip)
	a = m.M
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	qx = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < qx {
		goto cx
	}
	qy = qx + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = qy
	if qy != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
cx:
	qz = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < qz {
		goto cy
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = qA
	if qA != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
cy:
	if bT != 0 {
		goto gg
	}
	iq = 0
	qB = iq
	qC = iq
	qD = iq
ge:
	fT = qB
	fU = qC
	fV = 339
	fW = qD
	fX = 0
	goto am
gc:
	in = *(*int32)(unsafe.Add(a, uint32(I)+8))
	io = *(*int32)(unsafe.Add(a, uint32(I)+12))
	qj = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741823 < qj {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(io))) = qj + 1
gh:
	qk = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < qk {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(in))) = qk + 1
gi:
	ql = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ql {
		goto cz
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = qm
	if qm != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
cz:
	cM = in
	qn = b + 64
	qo = 1
	bR = io
	goto gd
gg:
	yv = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ir = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if yv <= ir {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ir + 1
	yw = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(yw+ir<<2))) = bT
	fR = 0
aD:
	if fR == 0 {
		bE = a7
		goto ea
	}
	goto eo
gj:
	is = m.Env.PyList_Append(m, k, bT)
	a = m.M
	qE = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < qE {
		fR = is
		goto aD
	}
	qF = qE + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = qF
	if qF != 0 {
		fR = is
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	fR = is
	goto aD
dX:
	qR = m.Env.PyErr_Occurred(m)
	a = m.M
	if qR == 0 {
		goto gk
	}
	yz = m.G20
	yA = *(*int32)(unsafe.Add(a, uint32(yz)))
	yB = m.Env.PyErr_GivenExceptionMatches(m, qR, yA)
	a = m.M
	if yB == 0 {
		goto bo
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gk:
	qS = Fn3555(m, it)
	a = m.M
	if qS == 0 {
		goto bo
	}
	J = qS
	goto bi
dY:
	qV = m.Env.PyErr_Occurred(m)
	a = m.M
	if qV == 0 {
		goto gl
	}
	yE = m.G20
	yF = *(*int32)(unsafe.Add(a, uint32(yE)))
	yG = m.Env.PyErr_GivenExceptionMatches(m, qV, yF)
	a = m.M
	if yG == 0 {
		goto bp
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gl:
	qW = Fn3555(m, iu)
	a = m.M
	if qW == 0 {
		goto bp
	}
	ar = qW
	goto bj
dZ:
	iv = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	iw = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	qX = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < qX {
		goto gm
	}
	*(*int32)(unsafe.Add(a, uint32(iw))) = qX + 1
gm:
	qY = *(*int32)(unsafe.Add(a, uint32(iv)))
	if 1073741823 < qY {
		goto gn
	}
	*(*int32)(unsafe.Add(a, uint32(iv))) = qY + 1
gn:
	qZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < qZ {
		goto cA
	}
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = q0
	if q0 != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
cA:
	cN = iv
	q1 = 1
	q2 = b + 64
	bV = iw
	goto d0
d3:
	yK = m.G1
	re = *(*int32)(unsafe.Add(a, uint32(yK)+uint32(_consts[53])))
	yL = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	rf = *(*int32)(unsafe.Add(a, uint32(yL)+72))
	if rf == 0 {
		goto gp
	}
	yM = m.T0[rf].(func(*base.Module, int32, int32) int32)(m, aq, re)
	a = m.M
	bY = yM
gq:
	rg = 0
	if bY != 0 {
		goto gr
	}
	rG = rg
	rH = 333
	rI = J
	rJ = bX
	goto bn
gp:
	yN = m.Env.PyObject_GetAttr(m, aq, re)
	a = m.M
	bY = yN
	goto gq
gr:
	yO = *(*int32)(unsafe.Add(a, uint32(J)+4))
	yP = m.G32
	if yO == yP {
		goto gs
	}
	yQ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	rl = yQ
	rm = kG
	cO = J
	rn = -2147483648
gt:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = rl
	ro = m.G1
	yR = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = yR
	bZ = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[54])))
	if bZ == 0 {
		rA = bY
		rB = cO
		rC = bX
		goto gu
	}
	rp = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < rp {
		goto gv
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = rp + 1
gv:
	b0 = m.Env.PyObject_Vectorcall(m, cO, rm, rn, bZ)
	a = m.M
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if fZ == 0 {
		goto aE
	}
	rq = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < rq {
		goto aE
	}
	rr = rq + -1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = rr
	if rr != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, fZ)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	rs = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < rs {
		goto cB
	}
	rt = rs + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = rt
	if rt != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
cB:
	ru = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ru {
		goto cC
	}
	rv = ru + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = rv
	if rv != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
cC:
	rw = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < rw {
		goto cD
	}
	rx = rw + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = rx
	if rx != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
cD:
	ry = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < ry {
		goto cE
	}
	rz = ry + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = rz
	if rz != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
cE:
	if b0 != 0 {
		goto gw
	}
	iy = 0
	rA = iy
	rB = iy
	rC = iy
gu:
	f1 = rA
	f2 = rg
	f3 = 331
	cP = aq
	f4 = rB
	f5 = rC
	f6 = 0
	goto ai
gs:
	fY = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fY
	ix = *(*int32)(unsafe.Add(a, uint32(J)+8))
	rh = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < rh {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(fY))) = rh + 1
gx:
	ri = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < ri {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(ix))) = ri + 1
gy:
	rj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < rj {
		goto cF
	}
	rk = rj + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = rk
	if rk != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
cF:
	rl = fY
	rm = b + 64
	cO = ix
	rn = 1
	goto gt
gw:
	yS = *(*int32)(unsafe.Add(a, uint32(g)+16))
	iz = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if yS <= iz {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = iz + 1
	yT = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(yT+iz<<2))) = b0
	f0 = 0
aF:
	if f0 == 0 {
		aW = aq
		goto dT
	}
	goto d4
gz:
	iA = m.Env.PyList_Append(m, g, b0)
	a = m.M
	rD = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < rD {
		f0 = iA
		goto aF
	}
	rE = rD + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = rE
	if rE != 0 {
		f0 = iA
		goto aF
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	f0 = iA
	goto aF
dj:
	yX = m.Env.PyObject_GetAttr(m, K, rP)
	a = m.M
	L = yX
	goto dk
cG:
	goto dt
gA:
	y9 = m.Env.PyUnicode_Equal(m, L, dB)
	a = m.M
	dC = base.B2i32(y9 != 0)
	goto n
m:
	as = m.Env.PyObject_RichCompare(m, L, dB, int32(2))
	a = m.M
	if as == 0 {
		goto cG
	}
	y4 = m.G26
	if as == y4 {
		goto cH
	}
	y5 = m.G14
	if as == y5 {
		goto cH
	}
	y6 = m.G5
	if as != y6 {
		goto gB
	}
cH:
	y7 = m.G26
	iG = base.B2i32(as == y7)
gC:
	rR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < rR {
		goto cI
	}
	rS = rR + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = rS
	if rS != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
cI:
	if iG < 0 {
		goto cG
	}
	dC = iG
	goto n
dl:
	iF = *(*int32)(unsafe.Add(a, uint32(L)+4))
	y1 = m.G25
	if iF == y1 {
		goto m
	}
	y2 = m.G27
	if iF != y2 {
		goto gD
	}
	if L != dB {
		goto m
	}
	dC = 1
	goto n
gD:
	y3 = m.G33
	if iF != y3 {
		goto m
	}
	if L != dB {
		goto gA
	}
	dC = 1
	goto n
gB:
	y8 = m.Env.PyObject_IsTrue(m, as)
	a = m.M
	iG = y8
	goto gC
dm:
	zc = m.Env.PyList_Append(m, c, K)
	a = m.M
	if zc == 0 {
		D = K
		goto Z
	}
	iI = iE
	goto ab
db:
	zg = m.Env.PyObject_GetAttr(m, w, rY)
	a = m.M
	C = zg
	goto dc
gE:
	zs = m.Env.PyUnicode_Equal(m, C, dG)
	a = m.M
	dH = base.B2i32(zs != 0)
	goto k
j:
	aP = m.Env.PyObject_RichCompare(m, C, dG, int32(2))
	a = m.M
	if aP != 0 {
		goto gF
	}
	b1 = w
	dI = C
	goto e
dd:
	iK = *(*int32)(unsafe.Add(a, uint32(C)+4))
	zk = m.G25
	if iK == zk {
		goto j
	}
	zl = m.G27
	if iK != zl {
		goto gG
	}
	if C != dG {
		goto j
	}
	dH = 1
	goto k
gG:
	zm = m.G33
	if iK != zm {
		goto j
	}
	if C != dG {
		goto gE
	}
	dH = 1
	goto k
gF:
	zn = m.G26
	if aP == zn {
		goto cJ
	}
	zo = m.G14
	if aP == zo {
		goto cJ
	}
	zp = m.G5
	if aP != zp {
		goto gH
	}
cJ:
	zq = m.G26
	iL = base.B2i32(aP == zq)
gI:
	r0 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < r0 {
		goto cK
	}
	r1 = r0 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = r1
	if r1 != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
cK:
	if 0 <= iL {
		dH = iL
		goto k
	}
	b1 = w
	dI = C
	goto e
gH:
	zr = m.Env.PyObject_IsTrue(m, aP)
	a = m.M
	iL = zr
	goto gI
de:
	zv = m.Env.PyList_Append(m, d, w)
	a = m.M
	if zv == 0 {
		B = w
		goto W
	}
	goto aX
	goto aX
}
func Fn4297(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, ih, b, c, ii, ij, b2, c0, ik, il, im, c1, c2, in, b3, io int32
	var aO, c3, c4, ip, iq, ir, c5, b4, c6, d, e, f, c7, af, is, it int32
	var iu, c8, c9, iv, b5, iw, aP, da, db, ix, iy, iz, dc, r, iA, iB int32
	var bf, b6, dd, de, df, dg, dh, ag, di, dj, iC, iD, aQ, dk, iE, bg int32
	var dl, dm, b7, dn, do, dp, dq, t, iF, dr, ds, H, iG, dt, du, b8 int32
	var bh, dv, iH, dw, dx, I, dy, dz, dA, bi, iI, J, dB, iJ, bj, bk int32
	var dC, dD, dE, dF, aR, ah, dG, dH, dI, bl, dJ, dK, dL, dM, dN, dO int32
	var dP, dQ, dR, iK, b9, u, iL, dS, aS, dT, bm, dU, iM, ca, dV, cb int32
	var dW, iN, cc, iO, aT, dX, dY, iP, iQ, iR, dZ, cd, d0, d1, d2, d3 int32
	var d4, iS, iT, iU, iV, iW, d5, d6, d7, bn, d8, bo, iX, iY, v, iZ int32
	var i0, ce, cf, d9, ea, eb, ec, ed, bp, ee, ai, i1, i2, w, ef, K int32
	var eg, eh, ei, ej, ek, el, i3, i4, L, cg, i5, i6, x, i7, i8, ch int32
	var ci, em, en, eo, ep, cj, aU, eq, er, es, bq, et, eu, ev, ew, ex int32
	var ey, aV, i9, ja, y, jb, ez, jc, eA, jd, je, l, eB, eC, eD, eE int32
	var jf, eF, ck, jg, eG, jh, ji, z, eH, jj, aj, eI, jk, jl, A, jm int32
	var eJ, jn, jo, ak, eK, eL, eM, eN, eO, eP, eQ, eR, eS, br, eT, eU int32
	var eV, eW, jp, jq, jr, js, jt, ju, al, cl, jv, cm, cn, jw, co, jx int32
	var jy, jz, eX, eY, o, s, am, an, ao, jA, jB, jC, jD, eZ, e0, e1 int32
	var e2, e3, cp, bs, e4, e5, e6, bt, e7, e8, e9, bu, fa, fb, fc, jE int32
	var fd, jF, fe, jG, jH, jI, ff, jJ, jK, jL, jM, ap, fg, fh, fi, fj int32
	var fk, fl, fm, jN, jO, fn, fo, fp, fq, cq, cr, cs, ct, cu, fr, aq int32
	var ar, as, N, O, P, at, jP, aW, jQ, jR, fs, cv, cw, cx, aX, bv int32
	var p, ft, fu, fv, fw, jS, jT, jU, jV, jW, cy, fx, fy, fz, jX, cz int32
	var jY, jZ, j0, cA, j1, j2, j3, bw, Q, R, j4, j5, j6, j7, j8, aY int32
	var cB, fA, fB, fC, bx, fD, fE, fF, by, fG, fH, fI, bz, fJ, fK, fL int32
	var bA, fM, fN, fO, fP, fQ, fR, fS, fT, S, T, U, V, W, X, n int32
	var aZ, j9, ka, kb, cC, fU, fV, Y, kc, kd, ke, kf, kg, kh, fW, B int32
	var ki, fX, kj, fY, kk, kl, k, bB, fZ, f0, f1, km, f2, cD, kn, f3 int32
	var ko, kp, C, cE, kq, kr, D, f4, ks, kt, au, f5, f6, f7, f8, f9 int32
	var ga, gb, gc, bC, gd, ge, gf, gg, cF, gh, gi, a0, bD, bE, bF, gj int32
	var gk, gl, bG, gm, gn, gp, bH, gq, gr, gs, Z, ku, gt, kv, gu, kw int32
	var kx, ky, kz, gv, kA, kB, kC, kD, aa, gw, gx, cG, gy, gz, a1, a2 int32
	var a3, a4, a5, ab, ac, a6, a7, a8, bI, gA, bJ, gB, gC, gD, gE, gF int32
	var gG, bK, gH, gI, gJ, gK, gL, gM, cH, cI, cJ, av, bL, q, gN, gO int32
	var gP, gQ, gR, kE, kF, kG, kH, kI, cK, gS, gT, gU, kJ, cL, kK, kL int32
	var kM, cM, kN, kO, kP, aw, ax, ay, gV, gW, gX, gY, gZ, g0, g1, g2 int32
	var g3, kQ, az, aA, aB, aC, ad, aD, aE, cN, aF, aG, g4, bM, g5, g6 int32
	var g7, g8, g9, ha, E, kR, kS, bN, bO, hb, hc, hd, he, hf, aH, a9 int32
	var hg, kT, kU, cO, hh, hi, hj, hk, hl, cP, hm, kV, cQ, kW, ba, hn int32
	var ho, kX, kY, kZ, hp, cR, F, k0, hq, cS, k1, hr, k2, k3, aI, hs int32
	var k4, k5, bP, bQ, ht, hu, hv, hw, aJ, bb, hx, hy, aK, hz, hA, hB int32
	var hC, hD, hE, cT, hF, hG, hH, hI, bR, hJ, hK, k6, bS, k7, cU, ae int32
	var k8, hL, cV, hM, cW, hN, k9, la, hO, bT, hP, hQ, hR, lb, aL, bU int32
	var hS, hT, lc, hU, hV, hW, hX, ld, le, hY, cX, hZ, h0, g, h, i int32
	var bV, h1, h2, bc, G, bd, bW, h3, h4, bX, h5, h6, h7, h8, bY, h9 int32
	var ia, bZ, ib, ic, b0, id, ie, lf, ig, be, lg, b1, aM, aN int32
	var cY, cZ int64
	j = 0
	ih = m.G0
	b = ih - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	ii = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ii {
	case 0:
		goto bh
	case 1:
		goto bi
	case 2:
		goto bj
	case 3:
		goto bk
	case 4:
		goto bl
	default:
		aM = b
		aN = j
	}
f:
	m.G0 = aM + 80
	return aN
ac:
	*(*int32)(unsafe.Add(a, uint32(b1)+8)) = aL
	m.Env.PyObject_GC_Track(m, b1)
	a = m.M
	aM = b
	aN = b1
	goto f
i:
	lg = *(*int32)(unsafe.Add(a, uint32(be)+76))
	aM = be
	aN = lg
	goto f
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4178(m, l0)
	a = m.M
	be = b
	goto i
g:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bW == 0 {
		goto m
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < h3 {
		goto m
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = h4
	if h4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
m:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bX == 0 {
		goto n
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < h5 {
		goto n
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = h6
	if h6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
n:
	if G == 0 {
		goto o
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < h7 {
		goto o
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = h8
	if h8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
o:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bY == 0 {
		goto p
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < h9 {
		goto p
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = ia
	if ia != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
p:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bZ == 0 {
		goto q
	}
	ib = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ib {
		goto q
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ic
	if ic != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
q:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if b0 == 0 {
		goto r
	}
	id = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < id {
		goto r
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = ie
	if ie != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
r:
	lf = *(*int32)(unsafe.Add(a, uint32(bc)+88))
	if lf == 0 {
		goto j
	}
	ig = m.G1
	Fn4311(m)
	a = m.M
	Fn4167(m, ig+52372, bd, ig+843)
	a = m.M
	goto j
a:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bV == 0 {
		bc = g
		G = h
		bd = i
		goto g
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < h1 {
		bc = g
		G = h
		bd = i
		goto g
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = h2
	if h2 != 0 {
		bc = g
		G = h
		bd = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	bc = g
	G = h
	bd = i
	goto g
s:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	k7 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cU = k7
bm:
	ae = *(*int32)(unsafe.Add(a, uint32(cU)))
	if ae == 0 {
		goto bn
	}
	k8 = m.G5
	if ae != k8 {
		goto bo
	}
bn:
	hL = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	if hL != 0 {
		cU = hL
		goto bm
	}
	cV = 0
	hO = cV
	bT = bS
	hP = cV
	hQ = cV
bp:
	hR = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hR {
		aL = bT
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = hR + 1
	lb = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aL = lb
bq:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = hO
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = hQ
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = hP
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aL
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bU == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	hS = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hS {
		goto t
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = hT
	if hT != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	lc = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[55])))
	if hU == 0 {
		goto br
	}
	hV = m.G1
	hW = hU + -1
	*(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[55]))) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(hV+940020+hW<<2+712)))
	m.Env.X_Py_NewReference(m, hX)
	a = m.M
	b1 = hX
	goto ac
ad:
	k0 = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[56])))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k1 = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(k1)+72))
	if hr == 0 {
		goto bs
	}
	k2 = m.T0[hr].(func(*base.Module, int32, int32) int32)(m, cS, hq)
	a = m.M
	aI = k2
bt:
	hs = 45
	if aI != 0 {
		goto bu
	}
	g = l1
	h = 0
	i = hs
	goto a
ae:
	g = l1
	h = 0
	i = 45
	goto a
af:
	kR = *(*int32)(unsafe.Add(a, uint32(E)+4))
	kS = m.G32
	if kR == kS {
		goto bv
	}
	hf = b + 4
	aH = 0
	a9 = E
	hg = -2147483647
bw:
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	kT = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kU
	cO = Fn4163(m, a9, hf, hg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cO
	if aH == 0 {
		goto u
	}
	hh = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hh {
		goto u
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hi
	if hi != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
u:
	hj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hk {
		goto ag
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = hl
	if hl != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	if cO != 0 {
		goto bx
	}
	g = l1
	h = hj
	i = 42
	goto a
v:
	g4 = *(*int32)(unsafe.Add(a, uint32(ad)+92))
	bM = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = cN
	if bM == 0 {
		goto w
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < g5 {
		goto w
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = g6
	if g6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
w:
	if aF == 0 {
		goto x
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < g7 {
		goto x
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = g8
	if g8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
x:
	if aG == 0 {
		g = ad
		h = aD
		i = aE
		goto a
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < g9 {
		g = ad
		h = aD
		i = aE
		goto a
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ha
	if ha != 0 {
		g = ad
		h = aD
		i = aE
		goto a
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	g = ad
	h = aD
	i = aE
	goto a
d:
	ad = l1
	aD = az
	aE = 58
	cN = aA
	aF = aB
	aG = aC
	goto v
y:
	az = 0
	aA = d
	aB = e
	aC = f
	goto d
b:
	g2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < g3 {
		goto j
	}
	kQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(kQ))) = g3 + 1
	goto j
ah:
	m.Env.X_Py_Dealloc(m, g1)
	a = m.M
	goto b
z:
	if ax == 0 {
		goto A
	}
	gV = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gV {
		goto A
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gW
	if gW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
A:
	if aw == 0 {
		goto B
	}
	gX = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gX {
		goto B
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gY
	if gY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
B:
	if ay == 0 {
		goto b
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gZ {
		goto b
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = g0
	if g0 != 0 {
		goto b
	}
	g1 = ay
	goto ah
k:
	gA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gA
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bJ == gA {
		goto C
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gB {
		goto C
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gC
	if gC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
C:
	gD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gD
	if ac == gD {
		goto D
	}
	gE = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gE {
		goto D
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gF
	if gF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
D:
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gG
	bK = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bK == gG {
		goto E
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gH {
		goto E
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gI
	if gI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
E:
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gJ
	if ab == gJ {
		goto F
	}
	gK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gK {
		goto F
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gL
	if gL != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
F:
	gM = m.G1
	Fn4167(m, gM+52352, bI, gM+843)
	a = m.M
	Fn4304(m, l1, b+72, b+64, b+44)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b))) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cJ
	av = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av
	if av == 0 {
		goto G
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	q = Fn4204(m, bL, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	gN = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gN {
		goto ai
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gO
	if gO != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	gP = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gP {
		goto aj
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gQ
	if gQ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aj:
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gR
	if q == gR {
		goto G
	}
	kE = m.G26
	if q == kE {
		goto ak
	}
	kF = m.G14
	if q == kF {
		goto ak
	}
	kG = m.G5
	if q != kG {
		goto by
	}
ak:
	kH = m.G26
	cK = base.B2i32(q == kH)
bz:
	gS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gS {
		goto al
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gT
	if gT != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
al:
	gU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gU
	if cK < gU {
		goto G
	}
	if cK != 0 {
		goto bA
	}
	kJ = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn4196(m, kJ, cH, cI, cJ)
	a = m.M
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cL
G:
	kK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	kM = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn4309(m, l1, kK, kL, kM)
	a = m.M
	az = 0
	aA = a6
	aB = a7
	aC = a8
	goto d
h:
	ab = 0
	ac = a1
	a6 = a2
	a7 = a3
	a8 = a4
	bI = a5
	goto k
H:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aa
	gw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gw {
		goto am
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gx
	if gx != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
am:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cG
	if aa == cG {
		az = cG
		aA = bD
		aB = bE
		aC = bF
		goto d
	}
	gy = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gy {
		goto an
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gz
	if gz != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aw = bD
	ax = bE
	ay = bF
	goto z
bB:
	ky = m.G1
	kz = m.Env.Py_EnterRecursiveCall(m, ky+14034)
	a = m.M
	if kz != 0 {
		goto ao
	}
	gv = m.T0[gu].(func(*base.Module, int32, int32, int32) int32)(m, Z, gt, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gv != 0 {
		aa = gv
		goto H
	}
	kA = m.Env.PyErr_Occurred(m)
	a = m.M
	if kA != 0 {
		goto ao
	}
	kB = m.G1
	kC = m.G24
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	m.Env.PyErr_SetString(m, kD, kB+53150)
	a = m.M
ao:
	aa = 0
	goto H
bC:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cb
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dV
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ca
	kx = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = kx
	Fn4189(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	be = b
	goto i
ap:
	if a0 == 0 {
		goto I
	}
	gj = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gj {
		goto I
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gk
	if gk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
I:
	gl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gl
	bG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bG == gl {
		goto J
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gm {
		goto J
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gn
	if gn != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
J:
	gp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gp
	bH = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bH == gp {
		goto K
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gq {
		goto K
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gr
	if gr != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
K:
	gs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gs
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Z == gs {
		aw = bD
		ax = bE
		ay = bF
		goto z
	}
	ku = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[58])))
	kv = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(kv)+64))
	if gu != 0 {
		goto bB
	}
	kw = m.Env.PyObject_Call(m, Z, gt, int32(0))
	a = m.M
	aa = kw
	goto H
aq:
	ki = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[59])))
	kj = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(kj)+72))
	if fY == 0 {
		goto bD
	}
	kk = m.T0[fY].(func(*base.Module, int32, int32) int32)(m, B, fX)
	a = m.M
	k = kk
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	bB = 59
	if k == 0 {
		a1 = B
		a2 = d
		a3 = e
		a4 = f
		a5 = bB
		goto h
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fZ {
		goto ar
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = f0
	if f0 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ar:
	f1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < f1 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = f1 + 1
bF:
	km = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[60])))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	kn = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	f3 = *(*int32)(unsafe.Add(a, uint32(kn)+72))
	if f3 == 0 {
		goto bG
	}
	ko = m.T0[f3].(func(*base.Module, int32, int32) int32)(m, cD, f2)
	a = m.M
	C = ko
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	if C != 0 {
		goto bI
	}
	ab = k
	ac = 0
	a6 = d
	a7 = e
	a8 = f
	bI = 60
	goto k
l:
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fW
	az = fW
	aA = d
	aB = e
	aC = f
	goto d
c:
	n = 0
	aZ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	Fn4151(m, S)
	a = m.M
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn4151(m, j9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	ka = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn4151(m, ka)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	Fn4151(m, n)
	a = m.M
	kb = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn4151(m, kb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	Fn4151(m, U)
	a = m.M
	Fn4310(m, aZ, b+48, b+40, b+28)
	a = m.M
	Fn4304(m, aZ, b+60, b+56, b+52)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fU = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < fU {
		goto as
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = fV
	if fV != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
as:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Y
	kc = *(*int32)(unsafe.Add(a, uint32(b)+48))
	kd = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ke = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn4309(m, aZ, kc, kd, ke)
	a = m.M
	kf = *(*int32)(unsafe.Add(a, uint32(b)+60))
	kg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn4196(m, aZ, kf, kg, kh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Y
	ad = aZ
	aD = n
	aE = T
	cN = V
	aF = W
	aG = X
	goto v
at:
	fT = 0
	S = fT
	T = bo
	U = fT
	V = d
	W = e
	X = f
	goto c
L:
	j4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if j4 != 0 {
		goto bJ
	}
	j5 = m.Env.PyThreadState_Get(m)
	a = m.M
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	j8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn4196(m, j5, j6, j7, j8)
	a = m.M
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	S = aY
	T = 56
	U = aY
	V = bw
	W = Q
	X = R
	goto c
e:
	Fn4151(m, aq)
	a = m.M
	jP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn4151(m, jP)
	a = m.M
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aW
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn4151(m, jQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aW
	Fn4151(m, at)
	a = m.M
	jR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn4151(m, jR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aW
	Fn4151(m, as)
	a = m.M
	fs = m.G1
	Fn4167(m, fs+52352, ar, fs+843)
	a = m.M
	Fn4304(m, l1, b+68, b+36, b+32)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b))) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cx
	aX = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	if aX == aW {
		goto M
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+60))
	p = Fn4204(m, bv, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	ft = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ft {
		goto au
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = fu
	if fu != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	fv = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fv {
		goto av
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fw
	if fw != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
av:
	if p == 0 {
		goto M
	}
	jS = m.G26
	if p == jS {
		goto aw
	}
	jT = m.G14
	if p == jT {
		goto aw
	}
	jU = m.G5
	if p != jU {
		goto bK
	}
aw:
	jV = m.G26
	cy = base.B2i32(p == jV)
bL:
	fx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fx {
		goto ax
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fy
	if fy != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ax:
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fz
	if cy < fz {
		goto M
	}
	if cy != 0 {
		goto bM
	}
	jX = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn4196(m, jX, cv, cw, cx)
	a = m.M
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cz
M:
	jY = *(*int32)(unsafe.Add(a, uint32(b)+48))
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn4309(m, l1, jY, jZ, j0)
	a = m.M
	S = aW
	T = 49
	U = 0
	V = N
	W = O
	X = P
	goto c
N:
	fr = 0
	aq = fr
	ar = cq
	as = fr
	N = cr
	O = cs
	P = ct
	at = cu
	goto e
ay:
	cq = 51
	cr = fn
	cs = fo
	ct = fp
	cu = fq
	goto N
bN:
	jN = m.G4
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	m.Env.PyErr_SetObject(m, jO, ds)
	a = m.M
	goto l
az:
	fl = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fl {
		goto aA
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fm
	if fm != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aA:
	S = 0
	T = bo
	U = 0
	V = d
	W = e
	X = f
	goto c
O:
	jA = m.G26
	if o == jA {
		goto aB
	}
	jB = m.G14
	if o == jB {
		goto aB
	}
	jC = m.G5
	if o != jC {
		goto bO
	}
aB:
	jD = m.G26
	e1 = base.B2i32(o == jD)
bP:
	e2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < e2 {
		goto aC
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = e3
	if e3 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aC:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cp
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = base.B2i32(e1 != cp)
	bs = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bs == cp {
		goto P
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < e4 {
		goto P
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = e5
	if e5 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
P:
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e6
	bt = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bt == e6 {
		goto Q
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < e7 {
		goto Q
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = e8
	if e8 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
Q:
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e9
	bu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bu == e9 {
		goto R
	}
	fa = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fa {
		goto R
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = fb
	if fb != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
R:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fc
	if s == fc {
		bw = am
		Q = an
		R = ao
		goto L
	}
	jE = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[58])))
	jF = *(*int32)(unsafe.Add(a, uint32(s)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(jF)+64))
	if fe != 0 {
		goto bQ
	}
	jG = m.Env.PyObject_Call(m, s, fd, int32(0))
	a = m.M
	ap = jG
aD:
	fg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fg {
		goto aE
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fh
	if fh != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aE:
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fi
	if ap != 0 {
		goto bR
	}
	S = fi
	T = 49
	U = 0
	V = am
	W = an
	X = ao
	goto c
bS:
	eY = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eY
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	o = eY
	s = L
	am = d
	an = e
	ao = f
	goto O
bl:
	ju = *(*int32)(unsafe.Add(a, uint32(c)+28))
	al = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = al
	cl = *(*int32)(unsafe.Add(a, uint32(c)+36))
	jv = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cZ = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cZ
	cm = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cZ
	jw = *(*int32)(unsafe.Add(a, uint32(c)+52))
	co = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cZ
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ju
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jv
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jw
	jx = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jz
	if l2 == al {
		fn = cn
		fo = cl
		fp = cm
		fq = al
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l2
	eX = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < eX {
		o = l2
		s = co
		am = cn
		an = cl
		ao = cm
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = eX + 1
	o = l2
	s = co
	am = cn
	an = cl
	ao = cm
	goto O
bT:
	d7 = m.G1
	Fn4167(m, d7+52352, 47, d7+843)
	a = m.M
	Fn4304(m, l1, b+44, b+64, b+72)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(b)+64))
	d8 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < d8 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = d8 + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bn
	bo = 49
	iX = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[61])))
	v = Fn4162(m, iY)
	a = m.M
	if v == 0 {
		goto at
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	i0 = m.G32
	if iZ == i0 {
		goto bV
	}
	ed = b + 4
	bp = 0
	ee = -2147483648
	ai = v
bW:
	i1 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i1
	*(*int32)(unsafe.Add(a, uint32(b))) = bp
	i2 = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w
	if w != 0 {
		goto bX
	}
	S = ai
	T = bo
	U = bp
	V = d
	W = e
	X = f
	goto c
S:
	d5 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < d5 {
		goto l
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = d6
	if d6 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	goto l
bY:
	iV = m.G4
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	m.Env.PyErr_SetObject(m, iW, dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto S
bk:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cY = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = cY
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	iS = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cY
	iT = *(*int32)(unsafe.Add(a, uint32(c)+52))
	iU = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iS
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d4
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iU
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iT
	if l2 != 0 {
		a0 = d4
		bD = d0
		bE = d1
		bF = d2
		goto ap
	}
	a1 = d3
	a2 = d0
	a3 = d1
	a4 = d2
	a5 = 59
	goto h
bj:
	d = *(*int32)(unsafe.Add(a, uint32(c)+32))
	e = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(c)+36))
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c7
	if l2 != 0 {
		goto bZ
	}
	af = 0
	Fn4151(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	Fn4151(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	Fn4151(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	is = m.G64
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = Fn4303(m, l1, it)
	a = m.M
	if iu != 0 {
		goto bT
	}
	ad = l1
	aD = c7
	aE = 47
	cN = d
	aF = e
	aG = f
	goto v
bi:
	if l2 == 0 {
		goto ae
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < c6 {
		bS = l2
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = c6 + 1
	bS = l2
	goto s
bh:
	ij = m.G5
	if l2 == ij {
		goto b0
	}
	b2 = 0
	c0 = 32
	if l2 == b2 {
		g = l1
		h = b2
		i = c0
		goto a
	}
	ik = m.G1
	il = m.G16
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	m.Env.PyErr_SetString(m, im, ik+38789)
	a = m.M
	g = l1
	h = b2
	i = c0
	goto a
b0:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c1
	c2 = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[63])))
	b3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[64])))
	io = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, in, b3, io)
	a = m.M
	if aO == c1 {
		goto b1
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < c3 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = c3 + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	E = aO
	goto af
b1:
	c4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c4 == 0 {
		goto aF
	}
	ip = m.G20
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = m.Env.PyErr_GivenExceptionMatches(m, c4, iq)
	a = m.M
	if ir != 0 {
		goto b3
	}
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c5
	g = l1
	h = c5
	i = 42
	goto a
aF:
	b4 = Fn4170(m, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b4
	if b4 != 0 {
		E = b4
		goto af
	}
	g = l1
	h = 0
	i = 42
	goto a
b3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
bZ:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c8
	c9 = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[63])))
	b5 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[61])))
	iw = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, iv, b5, iw)
	a = m.M
	if aP == c8 {
		goto b4
	}
	da = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < da {
		r = aP
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = da + 1
	r = aP
aG:
	iA = *(*int32)(unsafe.Add(a, uint32(r)+4))
	iB = m.G32
	if iA == iB {
		goto b5
	}
	dh = b + 4
	ag = r
	di = -2147483648
	dj = 0
b6:
	iC = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iC
	*(*int32)(unsafe.Add(a, uint32(b))) = dj
	iD = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ
	if aQ == 0 {
		az = ag
		aA = d
		aB = e
		aC = f
		goto d
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dk {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dk + 1
b7:
	iE = m.Env.PyObject_Vectorcall(m, ag, dh, di, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iE
	bg = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bg == 0 {
		goto T
	}
	dl = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < dl {
		goto T
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = dm
	if dm != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dn = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < dn {
		goto aH
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = do
	if do != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	dp = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dp {
		goto aI
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dq
	if dq != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aI:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t != 0 {
		goto b8
	}
	az = 0
	aA = d
	aB = e
	aC = f
	goto d
b4:
	db = m.Env.PyErr_Occurred(m)
	a = m.M
	if db == 0 {
		goto b9
	}
	ix = m.G20
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	iz = m.Env.PyErr_GivenExceptionMatches(m, db, iy)
	a = m.M
	if iz == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b9:
	dc = Fn4170(m, b5)
	a = m.M
	if dc == 0 {
		goto y
	}
	r = dc
	goto aG
b5:
	bf = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bf
	b6 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < dd {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = dd + 1
ca:
	de = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < de {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = de + 1
cb:
	df = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < df {
		goto aJ
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dg
	if dg != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aJ:
	dh = b
	ag = b6
	di = 1
	dj = bf
	goto b6
b8:
	iF = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[60])))
	H = m.Env.X_PyType_Lookup(m, dr, ds)
	a = m.M
	if H == 0 {
		goto bN
	}
	iG = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(iG)+136))
	if dt != 0 {
		goto cc
	}
	du = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < du {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = du + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	bh = H
ce:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dv
	iH = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[56])))
	I = m.Env.X_PyType_Lookup(m, dw, dx)
	a = m.M
	if I == dv {
		goto bY
	}
	dy = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+136))
	if dz != 0 {
		goto cf
	}
	dA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dA {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dA + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	J = I
	dB = dy
ch:
	iJ = m.G32
	if dB == iJ {
		goto ci
	}
	aR = J
	ah = 0
	dG = b + 4
	dH = -2147483648
cj:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dI
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	bl = Fn4163(m, aR, dG, dH)
	a = m.M
	if ah == dI {
		goto U
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dJ {
		goto U
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dK
	if dK != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	dL = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dL {
		goto aK
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dM
	if dM != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aK:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dN
	if bl == dN {
		goto S
	}
	dO = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dO {
		goto aL
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = dP
	if dP != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aL:
	dQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dQ {
		goto aM
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dR
	if dR != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	iK = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	b9 = iK
ck:
	u = *(*int32)(unsafe.Add(a, uint32(b9)))
	if u == 0 {
		goto cl
	}
	iL = m.G5
	if u != iL {
		goto cm
	}
cl:
	dS = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	if dS != 0 {
		b9 = dS
		goto ck
	}
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aS
	ca = aS
	dV = aS
	cb = aS
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cb
	dW = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[63])))
	cc = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[65])))
	iO = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, iN, cc, iO)
	a = m.M
	if aT == 0 {
		goto co
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dX {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = dX + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	B = aT
	goto aq
cc:
	b8 = m.T0[dt].(func(*base.Module, int32, int32, int32) int32)(m, H, t, dr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b8
	if b8 == 0 {
		goto y
	}
	bh = b8
	goto ce
cf:
	bi = m.T0[dz].(func(*base.Module, int32, int32, int32) int32)(m, I, t, dw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bi
	if bi == 0 {
		goto S
	}
	iI = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	J = bi
	dB = iI
	goto ch
ci:
	bj = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dC {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dC + 1
cq:
	dD = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dD {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dD + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bk
	dE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dE {
		goto aN
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dF
	if dF != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aN:
	aR = bk
	ah = bj
	dG = b
	dH = 1
	goto cj
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	dT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dT {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = dT + 1
cs:
	bm = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bm
	dU = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dU {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dU + 1
ct:
	iM = m.Env.PyException_GetTraceback(m, u)
	a = m.M
	ca = bm
	dV = u
	cb = iM
	goto cn
co:
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == 0 {
		goto aO
	}
	iP = m.G20
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	iR = m.Env.PyErr_GivenExceptionMatches(m, dY, iQ)
	a = m.M
	if iR != 0 {
		goto cu
	}
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dZ
	a1 = dZ
	a2 = d
	a3 = e
	a4 = f
	a5 = 59
	goto h
aO:
	cd = Fn4170(m, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cd
	if cd != 0 {
		B = cd
		goto aq
	}
	a1 = 0
	a2 = d
	a3 = e
	a4 = f
	a5 = 59
	goto h
cu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aO
bV:
	ce = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(v)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < d9 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = d9 + 1
cv:
	ea = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ea {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = ea + 1
cw:
	eb = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eb {
		goto aP
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ec
	if ec != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aP:
	ed = b
	bp = cf
	ee = 1
	ai = ce
	goto bW
bX:
	ef = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ef {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ef + 1
cx:
	K = m.Env.PyObject_Vectorcall(m, ai, ed, ee, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	Fn4151(m, bp)
	a = m.M
	eg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eg {
		goto aQ
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eh
	if eh != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aQ:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ej {
		goto aR
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ek
	if ek != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aR:
	el = 0
	if K == el {
		S = ei
		T = bo
		U = el
		V = d
		W = e
		X = f
		goto c
	}
	i3 = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[60])))
	L = Fn4305(m, K, i4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	if L == 0 {
		goto at
	}
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cg
	i5 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[56])))
	x = Fn4305(m, K, i6)
	a = m.M
	if x == cg {
		goto az
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	i8 = m.G32
	if i7 == i8 {
		goto cy
	}
	cj = cg
	aU = x
	eq = b + 4
	er = -2147483648
cz:
	es = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = es
	*(*int32)(unsafe.Add(a, uint32(b))) = cj
	bq = Fn4163(m, aU, eq, er)
	a = m.M
	Fn4151(m, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = es
	et = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < et {
		goto aS
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eu
	if eu != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aS:
	if bq == 0 {
		goto az
	}
	ev = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ev {
		goto aT
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = ew
	if ew != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aT:
	ex = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ex {
		goto aU
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ey
	if ey != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	Fn4306(m, l1, b+48, b+52, b+56)
	a = m.M
	aV = 51
	i9 = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[65])))
	y = Fn4162(m, ja)
	a = m.M
	if y != 0 {
		goto cA
	}
	cq = aV
	cr = d
	cs = e
	ct = f
	cu = 0
	goto N
cy:
	ch = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(x)+12))
	em = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < em {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = em + 1
cB:
	en = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < en {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = en + 1
cC:
	eo = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eo {
		goto aV
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ep
	if ep != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aV:
	cj = ci
	aU = ch
	eq = b
	er = 1
	goto cz
cA:
	jb = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[59])))
	jc = *(*int32)(unsafe.Add(a, uint32(y)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(jc)+72))
	if eA == 0 {
		goto cD
	}
	jd = m.T0[eA].(func(*base.Module, int32, int32) int32)(m, y, ez)
	a = m.M
	l = jd
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	if l != 0 {
		goto cF
	}
	eB = 0
	aq = eB
	ar = aV
	as = y
	N = d
	O = e
	P = f
	at = eB
	goto e
cD:
	je = m.Env.PyObject_GetAttr(m, y, ez)
	a = m.M
	l = je
	goto cE
cF:
	eC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eC {
		goto aW
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eD
	if eD != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aW:
	eE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eE {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = eE + 1
cG:
	jf = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[60])))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+8))
	jg = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(jg)+72))
	if eG == 0 {
		goto cH
	}
	jh = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, ck, eF)
	a = m.M
	z = jh
cI:
	if z != 0 {
		goto cJ
	}
	eH = 0
	aq = l
	ar = 52
	as = eH
	N = d
	O = e
	P = f
	at = eH
	goto e
cH:
	ji = m.Env.PyObject_GetAttr(m, ck, eF)
	a = m.M
	z = ji
	goto cI
cJ:
	jj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aj = Fn4307(m, jj)
	a = m.M
	if aj == 0 {
		aq = l
		ar = 52
		as = z
		N = d
		O = e
		P = f
		at = 0
		goto e
	}
	eI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eI
	jk = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jk
	jl = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	jm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jm
	if A == 0 {
		aq = l
		ar = aV
		as = z
		N = d
		O = e
		P = f
		at = aj
		goto e
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eJ {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = eJ + 1
cK:
	jn = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[67])))
	ak = m.Env.PyObject_VectorcallMethod(m, jo, b, int32(-2147483643), A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	Fn4151(m, l)
	a = m.M
	eK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eK {
		goto aX
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eL
	if eL != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aX:
	eM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eM {
		goto aY
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eN
	if eN != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aY:
	eO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eO {
		goto aZ
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eP
	if eP != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aZ:
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eR {
		goto a0
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eS
	if eS != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a0:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = br
	if ak == br {
		aq = br
		ar = aV
		as = br
		N = d
		O = e
		P = f
		at = eQ
		goto e
	}
	eT = Fn4308(m, l0, ak, b+76)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eU {
		goto a1
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eV
	if eV != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
a1:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eW
	if eT == 1 {
		goto cL
	}
	if eT == 0 {
		goto bS
	}
	cq = aV
	cr = d
	cs = e
	ct = f
	cu = eW
	goto N
cL:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bn
	jp = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = jp
	jq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = jq
	jr = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = jr
	js = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = js
	jt = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = jt
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	be = b
	goto i
bO:
	eZ = 0
	e0 = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if e0 < eZ {
		fn = am
		fo = an
		fp = ao
		fq = eZ
		goto ay
	}
	e1 = e0
	goto bP
bQ:
	jH = m.G1
	jI = m.Env.Py_EnterRecursiveCall(m, jH+14034)
	a = m.M
	if jI != 0 {
		goto a2
	}
	ff = m.T0[fe].(func(*base.Module, int32, int32, int32) int32)(m, s, fd, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ff != 0 {
		ap = ff
		goto aD
	}
	jJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if jJ != 0 {
		goto a2
	}
	jK = m.G1
	jL = m.G24
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	m.Env.PyErr_SetString(m, jM, jK+53150)
	a = m.M
a2:
	ap = 0
	goto aD
bR:
	fj = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fj {
		goto a3
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fk
	if fk != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	bw = am
	Q = an
	R = ao
	goto L
bM:
	Fn4151(m, cv)
	a = m.M
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cA
	Fn4151(m, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cA
	Fn4151(m, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cA
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn4309(m, l1, j1, j2, j3)
	a = m.M
	bw = N
	Q = O
	R = P
	goto L
bK:
	jW = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	cy = jW
	goto bL
bJ:
	cB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fA = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < fA {
		goto a4
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = fB
	if fB != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
a4:
	fC = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = fC
	bx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bx == fC {
		goto V
	}
	fD = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fD {
		goto V
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = fE
	if fE != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
V:
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fF
	by = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if by == fF {
		goto W
	}
	fG = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fG {
		goto W
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = fH
	if fH != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
W:
	fI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fI
	bz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bz == fI {
		goto X
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < fJ {
		goto X
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = fK
	if fK != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
X:
	fL = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bA = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = bw
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fM
	if bA == fM {
		goto Y
	}
	fN = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fN {
		goto Y
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = fO
	if fO != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
Y:
	if Q == 0 {
		goto Z
	}
	fP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fP {
		goto Z
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fQ
	if fQ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Z:
	if R == 0 {
		goto b
	}
	fR = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fR {
		goto b
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fS
	if fS == 0 {
		g1 = R
		goto ah
	}
	goto b
bD:
	kl = m.Env.PyObject_GetAttr(m, B, fX)
	a = m.M
	k = kl
	goto bE
bG:
	kp = m.Env.PyObject_GetAttr(m, cD, f2)
	a = m.M
	C = kp
	goto bH
bI:
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	kq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = kq
	kr = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D
	if D == 0 {
		ab = k
		ac = C
		a6 = d
		a7 = e
		a8 = f
		bI = bB
		goto k
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < f4 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = f4 + 1
cM:
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[67])))
	au = m.Env.PyObject_VectorcallMethod(m, kt, b, int32(-2147483643), D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	f5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < f5 {
		goto a5
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = f6
	if f6 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a5:
	f7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < f7 {
		goto a6
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = f8
	if f8 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	f9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < f9 {
		goto a7
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ga
	if ga != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	gb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gb {
		goto a8
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gc
	if gc != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a8:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bC
	if au == bC {
		ab = bC
		ac = bC
		a6 = d
		a7 = e
		a8 = f
		bI = bB
		goto k
	}
	gd = Fn4308(m, l0, au, b+76)
	a = m.M
	ge = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ge {
		goto a9
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gf
	if gf != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
a9:
	gg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gg
	if gd == 1 {
		goto bC
	}
	if gd != 0 {
		a1 = gg
		a2 = d
		a3 = e
		a4 = f
		a5 = bB
		goto h
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)+76))
	gh = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < gh {
		goto ba
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = gi
	if gi != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	a0 = ca
	bD = d
	bE = e
	bF = f
	goto ap
bA:
	Fn4151(m, cH)
	a = m.M
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cM
	Fn4151(m, cI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cM
	Fn4151(m, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cM
	kN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	kP = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn4309(m, l1, kN, kO, kP)
	a = m.M
	aw = a6
	ax = a7
	ay = a8
	goto z
by:
	kI = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	cK = kI
	goto bz
bv:
	bN = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(E)+8))
	hb = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hb {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = hb + 1
cN:
	hc = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hc {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = hc + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bO
	hd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hd {
		goto bb
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = he
	if he != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bb:
	hf = b
	aH = bN
	a9 = bO
	hg = 2
	goto bw
bx:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cO
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cP
	hm = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[63])))
	cQ = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[68])))
	kW = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	ba = m.Env.X_PyDict_GetItem_KnownHash(m, kV, cQ, kW)
	a = m.M
	if ba == cP {
		goto cP
	}
	hn = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < hn {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = hn + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	F = ba
	goto ad
cP:
	ho = m.Env.PyErr_Occurred(m)
	a = m.M
	if ho == 0 {
		goto bc
	}
	kX = m.G20
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	kZ = m.Env.PyErr_GivenExceptionMatches(m, ho, kY)
	a = m.M
	if kZ != 0 {
		goto cR
	}
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hp
	g = l1
	h = hp
	i = 45
	goto a
bc:
	cR = Fn4170(m, cQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cR
	if cR != 0 {
		F = cR
		goto ad
	}
	goto ae
cR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bc
bs:
	k3 = m.Env.PyObject_GetAttr(m, cS, hq)
	a = m.M
	aI = k3
	goto bt
bu:
	k4 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	k5 = m.G32
	if k4 == k5 {
		goto cS
	}
	aJ = 0
	bb = F
	hx = b + 4
	hy = -2147483647
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	aK = Fn4163(m, bb, hx, hy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	if aJ == 0 {
		goto aa
	}
	hz = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < hz {
		goto aa
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hA
	if hA != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	hB = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hB {
		goto bd
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hC
	if hC != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bd:
	hD = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < hD {
		goto be
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = hE
	if hE != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
be:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cT
	if aK == cT {
		g = l1
		h = cT
		i = hs
		goto a
	}
	hF = Fn4308(m, l0, aK, b+76)
	a = m.M
	hG = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hG {
		goto bf
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = hH
	if hH != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bf:
	hI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hI
	if hF == 1 {
		goto cU
	}
	if hF == 0 {
		goto cV
	}
	bc = l1
	G = hI
	bd = 45
	goto g
cS:
	bP = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ht = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ht {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = ht + 1
cW:
	hu = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hu {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hu + 1
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bQ
	hv = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hv {
		goto bg
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hw
	if hw != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bg:
	aJ = bP
	bb = bQ
	hx = b
	hy = 2
	goto cT
cV:
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	bS = k6
	goto s
cU:
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bR == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	hJ = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hJ {
		goto ab
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hK
	if hK != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	be = b
	goto i
bo:
	hM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hM {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = hM + 1
cY:
	cW = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	hN = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < hN {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = hN + 1
cZ:
	k9 = m.Env.PyException_GetTraceback(m, ae)
	a = m.M
	la = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hO = k9
	bT = la
	hP = cW
	hQ = ae
	goto bp
br:
	ld = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[69])))
	hY = m.Env.X_PyObject_GC_New(m, le)
	a = m.M
	if hY != 0 {
		b1 = hY
		goto ac
	}
	cX = 0
	hZ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hZ {
		aM = b
		aN = cX
		goto f
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = h0
	if h0 != 0 {
		aM = b
		aN = cX
		goto f
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	aM = b
	aN = cX
	goto f
}
func Fn5290(m *base.Module, l0 int32) int32 {
	a := m.M
	var oh, b, oi, et, oj, ok, ol, eu, ev, cO, dg, ew, ex, ey, ez, eA int32
	var eB, dh, om, on, oo, op, di, eC, dj, eD, oq, eE, dk, or, eF, os int32
	var eG, eH, eI, eJ, eK, eL, eM, dl, aG, b2, eN, eO, dm, ot, ou, bF int32
	var cP, bu, ov, ow, eP, eQ, ox, eR, eS, dn, b3, oy, oz, do, cQ, dp int32
	var dq, cR, cS, dr, cT, ds, dt, oA, oB, eT, eU, cU, oC, cV, eV, eW int32
	var oD, eX, eY, oE, be, eZ, oF, e0, oG, e1, oH, e2, oI, e3, oJ, e4 int32
	var oK, e5, oL, e6, e7, e8, du, oM, oN, oO, e9, oP, fa, b4, fb, fc int32
	var fd, fe, oQ, oR, ff, oS, oT, oU, oV, dv, oW, oX, oY, oZ, dw, o0 int32
	var o1, fg, o2, o3, o4, o5, o6, o7, dx, o8, o9, pa, aW, fh, fi, cW int32
	var fj, bG, fk, pb, pc, pd, fl, fm, bH, fn, pe, pf, pg, fo, fp, fq int32
	var fr, dy, ph, pi, aH, dz, fs, ft, bI, fu, bJ, fv, pj, pk, pl, fw int32
	var fx, bK, fy, pm, pn, po, fz, fA, bL, fB, pp, pq, pr, fC, fD, fE int32
	var fF, fG, ps, dA, pt, bv, fH, pu, fI, bM, fJ, pv, pw, px, fK, fL int32
	var fM, fN, dB, py, pz, pA, aX, fO, fP, cX, fQ, bN, fR, pB, pC, pD int32
	var fS, fT, bO, fU, pE, pF, pG, fV, fW, fX, fY, fZ, pH, f0, pI, bw int32
	var f1, pJ, pK, bP, f2, f3, pL, pM, pN, f4, f5, f6, f7, f8, pO, dC int32
	var pP, bx, f9, pQ, pR, bQ, ga, gb, pS, pT, pU, gc, gd, ge, gf, pV int32
	var pW, bR, dD, gg, aa, gh, gi, gj, T, cY, gk, gl, W, gm, aO, pX int32
	var pY, pZ, p0, ao, gn, gp, gq, p1, ab, gr, gs, p2, p3, gt, gu, ay int32
	var gv, gw, p4, p5, p6, gx, gy, p7, p8, p9, gz, gA, qa, qb, qc, gB int32
	var gC, qd, qe, qf, qg, qh, qi, gD, qj, qk, gE, gF, gG, gH, ql, qm int32
	var dE, by, qn, gI, gJ, qo, qp, qq, gK, gL, gM, gN, gO, gP, gQ, gR int32
	var gS, gT, qr, qs, bS, ad, gU, gV, gW, gX, cZ, H, c0, gY, gZ, g0 int32
	var ac, dF, g1, dG, g2, qt, qu, U, g3, g4, qv, qw, g5, g6, g7, aD int32
	var bz, az, g8, g9, qx, qy, qz, ha, hb, qA, qB, qC, hc, hd, qD, qE int32
	var qF, dH, he, qG, qH, qI, b5, qJ, qK, qL, qM, aP, qN, qO, qP, dI int32
	var hf, b6, qQ, qR, qS, hg, qT, qU, hh, hi, hj, hk, hl, qV, qW, bf int32
	var qX, hm, hn, ho, hp, qY, qZ, q0, hq, hr, hs, ht, hu, hv, hw, hx int32
	var q1, q2, bT, ae, dJ, hy, hz, hA, c1, V, dK, hB, hC, dL, af, dM int32
	var hD, q3, q4, X, hE, q5, q6, hF, hG, hH, aI, aJ, hI, c2, hJ, q7 int32
	var q8, q9, hK, hL, ra, rb, rc, dN, hM, rd, re, rf, b7, rg, rh, ri int32
	var rj, aQ, rk, rl, rm, dO, hN, b8, rn, ro, rp, hO, rq, rr, hP, hQ int32
	var hR, hS, hT, rs, rt, bg, ru, hU, hV, hW, hX, rv, rw, rx, hY, hZ int32
	var h0, h1, h2, h3, h4, h5, h6, c3, ry, rz, b9, h7, rA, rB, bU, h8 int32
	var h9, ia, ib, rC, rD, rE, ic, id, ie, rF, rG, ca, ig, rH, rI, bV int32
	var ih, ii, ij, ik, rJ, rK, rL, il, im, rM, rN, dP, ap, in, aK, io int32
	var ip, iq, aY, ir, dQ, is, rO, rP, a4, it, rQ, rR, iu, iv, iw, dR int32
	var rS, rT, bA, rU, ix, iy, rV, rW, rX, iz, iA, iB, iC, iD, iE, iF int32
	var iG, rY, rZ, bW, ag, iH, iI, iJ, aL, iK, iL, iM, cb, iN, aZ, iO int32
	var iP, iQ, iR, dS, dT, iS, r0, r1, a5, iT, r2, r3, iU, iV, dU, r4 int32
	var r5, bB, r6, iW, iX, r7, r8, r9, iY, iZ, i0, i1, i2, i3, i4, i5 int32
	var sa, sb, dV, ah, i6, c4, B, c5, i7, i8, i9, C, c6, ja, jb, sc int32
	var e, jc, sd, se, jd, je, aR, dW, dX, sf, sg, sh, si, aS, jf, sj int32
	var sk, sl, jg, sm, sn, so, jh, sp, sq, sr, cc, ss, st, su, sv, a0 int32
	var sw, ji, jj, jk, jl, jm, jn, sx, sy, sz, jo, sA, sB, jp, jq, jr int32
	var js, a6, dY, jt, ju, sC, sD, sE, cd, sF, sG, sH, sI, a7, sJ, ce int32
	var sK, sL, sM, jv, sN, sO, jw, jx, jy, jz, a8, jA, jB, sP, sQ, sR int32
	var cf, sS, sT, sU, sV, a9, sW, cg, sX, sY, sZ, jC, s0, s1, jD, jE int32
	var jF, jG, ba, dZ, jH, jI, s2, s3, s4, ch, s5, s6, s7, s8, bb, s9 int32
	var ci, ta, tb, tc, jJ, td, te, jK, jL, jM, jN, jO, tf, tg, bC, th int32
	var jP, jQ, ti, tj, tk, jR, jS, jT, jU, jV, jW, jX, jY, tl, tm, bX int32
	var jZ, ai, j0, j1, j2, j3, D, j4, j5, j6, j7, I, j8, j9, ka, tn int32
	var E, kb, to, tp, kc, kd, d0, aj, ak, ke, bh, tq, tr, ts, tt, d1 int32
	var tu, tv, tw, tx, aq, kf, kg, ty, tz, tA, kh, ki, tB, tC, tD, kj int32
	var kk, tE, tF, tG, kl, tH, tI, tJ, cj, tK, tL, tM, tN, aT, tO, tP int32
	var km, kn, ko, kp, kq, kr, tQ, tR, tS, ks, tT, tU, kt, ku, kv, tV int32
	var tW, bi, tX, kw, kx, ky, kz, tY, tZ, t0, kA, kB, kC, kD, kE, kF int32
	var kG, kH, t1, t2, bY, kI, d2, ar, kJ, kK, kL, F, kM, d3, kN, kO int32
	var kP, kQ, Y, d4, kR, kS, t3, J, kT, t4, t5, kU, kV, aA, kW, d5 int32
	var aE, t6, t7, t8, t9, aF, c7, kX, ua, ub, uc, kY, ud, ue, uf, kZ int32
	var ug, uh, ui, ck, uj, uk, ul, um, aU, un, uo, k0, k1, k2, k3, k4 int32
	var k5, up, uq, ur, k6, us, ut, k7, k8, k9, la, lb, uu, uv, bj, uw int32
	var lc, ld, le, lf, ux, uy, uz, lg, lh, li, lj, lk, ll, lm, ln, uA int32
	var uB, bZ, lo, lp, al, lq, lr, ls, G, lt, lu, lv, lw, Z, d6, lx int32
	var ly, uC, K, lz, uD, uE, lA, lB, d7, d8, aB, lC, aC, lD, uF, uG int32
	var uH, uI, d9, uJ, uK, uL, uM, as, lE, lF, uN, uO, uP, lG, lH, uQ int32
	var uR, uS, lI, lJ, uT, uU, uV, ea, lK, uW, uX, uY, cl, uZ, u0, u1 int32
	var u2, aV, u3, u4, lL, lM, lN, lO, lP, lQ, u5, u6, u7, lR, u8, u9 int32
	var lS, lT, lU, lV, lW, va, vb, bk, vc, lX, lY, lZ, l1, vd, ve, vf int32
	var l2, l3, l4, l5, l6, l7, l8, l9, vg, vh, b0, am, ma, mb, mc, aN int32
	var md, me, mf, c8, bc, eb, mg, ec, mh, vi, vj, bl, mi, mj, vk, vl int32
	var mk, ml, mm, vm, vn, bD, vo, mn, mo, vp, vq, vr, mp, mq, mr, ms int32
	var mt, mu, mv, mw, vs, vt, mx, an, my, c9, aM, mz, mA, mB, mC, a1 int32
	var ed, ee, mD, vu, vv, bd, mE, vw, vx, mF, mG, mH, vy, vz, bE, vA int32
	var mI, mJ, vB, vC, vD, mK, mL, mM, mN, mO, mP, mQ, mR, b1, mS, mT int32
	var vE, vF, vG, mU, mV, mW, mX, ef, eg, eh, ei, ej, mY, mZ, m0, m1 int32
	var m2, da, db, dc, m3, m4, m5, m6, m7, m8, m9, na, nb, nc, nd, ne int32
	var nf, ng, nh, ni, nj, nk, nl, nm, nn, no, np, nq, nr, ns, nt, nu int32
	var nv, nw, nx, ny, nz, nA, nB, ek, nC, nD, nE, nF, bm, bn, bo, bp int32
	var nG, nH, nI, nJ, nK, el, a2, a3, nL, nM, nN, nO, cm, cn, co, cp int32
	var cq, nP, l, n, o, p, q, r, s, u, v, w, x, y, t, z int32
	var A, nQ, nR, L, N, O, P, Q, R, S, nS, nT, cr, cs, ct, cu int32
	var cv, cw, f, g, h, i, j, k, nU, nV, cx, cy, cz, cA, cB, at int32
	var au, av, aw, ax, nW, nX, cC, cD, cE, cF, bq, br, bs, bt, nY, nZ int32
	var cG, cH, cI, cJ, cK, cL, n0, n1, cM, cN, n2, dd, de, em, n3, n4 int32
	var n5, en, eo, n6, n7, vH, vI, vJ, ep, eq, n8, n9, oa, ob, c, d int32
	var vK, oc, vL, vM, er, od, df, vN, oe, of, vO, vP, vQ, vR, vS, vT int32
	var og, es int32
	var vU int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = oq, qn, qN, qO, qX, rk, rl, ru, rU, r6, sw, sJ, sW, s9, th, tO
	_, _, _, _, _, _, _, _, _, _ = tP, tX, un, uo, uw, u3, u4, vc, vo, vA
	oh = m.G0
	b = oh - 256
	m.G0 = b
	oi = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[70])))
	if et == 0 {
		goto b3
	}
	if et != l0 {
		goto b4
	}
	es = 0
D:
	m.G0 = b + 256
	return es
b3:
	eu = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eu {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = eu + 1
b5:
	ev = m.G1
	*(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[70]))) = l0
	cO = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[71]))) = cO
	dg = 0
	if cO != 0 {
		goto b6
	}
	c = dg
	d = 1
a:
	vK = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(vK)+uint32(_consts[70])))
	if oc == 0 {
		goto b7
	}
	vL = m.G1
	vM = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[71])))
	if c^1|base.B2i32(vM == 0) != 0 {
		df = oc
		goto b8
	}
	er = m.G1
	Fn5307(m, er+20632, d, er+1509)
	a = m.M
	od = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[70])))
	if od == 0 {
		goto i
	}
	df = od
b8:
	vN = m.G1
	*(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[70]))) = 0
	oe = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < oe {
		goto i
	}
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = of
	if of != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
i:
	vS = m.G1
	vT = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[70])))
	if vT != 0 {
		goto b9
	}
	og = -1
ca:
	es = og
	goto D
b4:
	oj = m.G1
	ok = m.G6
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	m.Env.PyErr_SetString(m, ol, oj+101320)
	a = m.M
	es = -1
	goto D
b6:
	ew = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < ew {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = ew + 1
cb:
	ex = m.G1
	ey = m.Env.PyImport_AddModuleRef(m, ex+20925)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[72]))) = ey
	if ey == 0 {
		c = dg
		d = 1
		goto a
	}
	ez = m.G1
	eA = m.Env.PyImport_AddModuleRef(m, ez+68456)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[73]))) = eA
	if eA == 0 {
		c = dg
		d = 1
		goto a
	}
	eB = 0
	dh = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[70])))
	on = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[72])))
	oo = m.Env.PyObject_SetAttrString(m, om, dh+88099, on)
	a = m.M
	if !(eB <= oo) {
		c = eB
		d = 1
		goto a
	}
	op = m.G7
	di = *(*int32)(unsafe.Add(a, uint32(op)))
	if di&-65536 == 51314688 {
		goto cc
	}
	eC = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(di) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(di)>>(uint(eC)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	dj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dj + 20637
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dj + 57703
	eD = b + 48
	oq = m.Env.PyOS_snprintf(m, eD, int32(200), dj+79118, b+eC)
	a = m.M
	eE = 1
	dk = 0
	or = m.Env.PyErr_WarnEx(m, dk, eD, eE)
	a = m.M
	if or < dk {
		c = dk
		d = eE
		goto a
	}
cc:
	eF = 0
	os = m.G1
	eG = m.Env.PyTuple_New(m, eF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[74]))) = eG
	if eG == 0 {
		c = eF
		d = 1
		goto a
	}
	eH = 0
	eI = m.G1
	eJ = m.Env.PyBytes_FromStringAndSize(m, eI+106951, eH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[75]))) = eJ
	if eJ == 0 {
		c = eH
		d = 1
		goto a
	}
	eK = 0
	eL = m.G1
	eM = m.Env.PyUnicode_FromStringAndSize(m, eL+106951, eK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[76]))) = eM
	if eM == 0 {
		c = eK
		d = 1
		goto a
	}
	dl = 0
	aG = m.Env.PyBytes_FromStringAndSize(m, dl, int32(5483))
	a = m.M
	if aG == dl {
		c = dl
		d = 1
		goto a
	}
	b2 = aG + 16
	eN = 0
	eO = eN
	dm = eN
cd:
	ot = m.G1
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(ot+342432+dm))))
	bF = eO
	cP = ou | 65280
	bu = dm + 1
ce:
	if cP&1 == 0 {
		goto cf
	}
	ov = m.G1
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(ov+342432+bu))))
	*(*uint8)(unsafe.Add(a, uint32(b2+bF))) = uint8(ow)
	eP = 1
	cR = bF + eP
	cS = bu + eP
cg:
	if 5483 <= uint32(cR) {
		goto ch
	}
	if cP&512 == 0 {
		eO = cR
		dm = cS
		goto cd
	}
	bF = cR
	cP = int32(uint32(cP) >> 1)
	bu = cS
	goto ce
ch:
	if cS != 2755 {
		goto ci
	}
	dr = 0
	cT = dr
	ds = dr
	dt = dr
cj:
	oA = m.G1
	oB = int32(*(*uint16)(unsafe.Add(a, uint32(oA+341936+cT))))
	eT = oB & 2047
	eU = 0
	cU = m.Env.PyUnicode_DecodeUTF8(m, b2+ds, eT, eU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cU
	if cU == eU {
		cV = cU
		goto E
	}
	if uint32(dt) < 27 {
		cV = cU
		goto E
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	oC = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cV = oC
E:
	if cV != 0 {
		goto ck
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eV {
		goto u
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eW
	if eW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
u:
	c = 0
	d = 1
	goto a
cf:
	eQ = bu + 2
	ox = m.G1
	eR = ox + 342432 + bu
	eS = int32(*(*int8)(unsafe.Add(a, uint32(eR))))
	dn = eS & 255
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(eR+1))))
	if eS <= -1 {
		goto cl
	}
	do = eQ
	cQ = b3
	dp = dn
F:
	dq = cQ + 3
	if dq == 0 {
		goto cm
	}
	base.MemoryCopy(m, b2+bF, b2+(bF-(dp+cQ))+-3, dq)
cm:
	cR = dq + bF
	cS = do
	goto cg
cl:
	if !(base.I32_extend8_s(b3) < 0) {
		do = eQ
		cQ = b3 & 31
		dp = b3<<2&384 + dn
		goto F
	}
	oy = m.G1
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(oy+342432+bu+2))))
	do = bu + 3
	cQ = oz
	dp = b3<<7&16256 + dn
	goto F
G:
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	c = oa
	d = ob
	goto a
ci:
	vH = m.G1
	vI = m.G6
	vJ = *(*int32)(unsafe.Add(a, uint32(vI)))
	m.Env.PyErr_SetString(m, vJ, vH+77622)
	a = m.M
	ep = 1
	eq = 0
	n8 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < n8 {
		c = eq
		d = ep
		goto a
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = n9
	if n9 != 0 {
		c = eq
		d = ep
		goto a
	}
	oa = eq
	ob = ep
	goto G
cn:
	oE = m.G1
	be = b2 + eX
	eZ = m.Env.PyBytes_FromStringAndSize(m, be, int32(34))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[77]))) = eZ
	if eZ == 0 {
		goto j
	}
	oF = m.G1
	e0 = m.Env.PyBytes_FromStringAndSize(m, be+34, int32(40))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[78]))) = e0
	if e0 == 0 {
		goto j
	}
	oG = m.G1
	e1 = m.Env.PyBytes_FromStringAndSize(m, be+74, int32(93))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[79]))) = e1
	if e1 == 0 {
		goto j
	}
	oH = m.G1
	e2 = m.Env.PyBytes_FromStringAndSize(m, be+167, int32(28))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[80]))) = e2
	if e2 == 0 {
		goto j
	}
	oI = m.G1
	e3 = m.Env.PyBytes_FromStringAndSize(m, be+195, int32(45))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[81]))) = e3
	if e3 == 0 {
		goto j
	}
	oJ = m.G1
	e4 = m.Env.PyBytes_FromStringAndSize(m, be+240, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[82]))) = e4
	if e4 == 0 {
		goto j
	}
	oK = m.G1
	e5 = m.Env.PyBytes_FromStringAndSize(m, be+252, int32(79))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[83]))) = e5
	if e5 == 0 {
		goto j
	}
	oL = m.G1
	e6 = m.Env.PyBytes_FromStringAndSize(m, be+331, int32(101))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[84]))) = e6
	if e6 == 0 {
		goto j
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < e7 {
		goto H
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = e8
	if e8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
H:
	du = 140
co:
	oM = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(oM+949972+du)))
	oO = m.Env.PyObject_Hash(m, oN)
	a = m.M
	if oO == -1 {
		goto u
	}
	e9 = du + 4
	if e9 != 660 {
		du = e9
		goto co
	}
	oP = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = oP
	fa = 1
	b4 = m.Env.PyTuple_Pack(m, fa, b)
	a = m.M
	if b4 == 0 {
		goto cp
	}
	fb = m.G1
	fc = Fn5291(m, 0, fb+785504, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[85]))) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < fd {
		ff = fc
		goto cq
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = fe
	if fe != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
cr:
	oQ = m.G1
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[85])))
	ff = oR
cq:
	if ff != 0 {
		goto I
	}
cp:
	oS = m.Env.PyErr_Occurred(m)
	a = m.M
	if oS == 0 {
		goto I
	}
	c = fa
	d = 1
	goto a
ck:
	oD = m.G1
	*(*int32)(unsafe.Add(a, uint32(oD+949972+cT+140))) = cV
	eX = ds + eT
	eY = dt + 1
	if eY != 122 {
		cT = cT + 4
		ds = eX
		dt = eY
		goto cj
	}
	goto cn
j:
	en = 1
	eo = 0
	n6 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < n6 {
		c = eo
		d = en
		goto a
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = n7
	if n7 == 0 {
		oa = eo
		ob = en
		goto G
	}
	c = eo
	d = en
	goto a
I:
	oT = m.Env.PyErr_Occurred(m)
	a = m.M
	if oT != 0 {
		goto g
	}
	oU = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[86])))
	if oV == 0 {
		goto cs
	}
	dv = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[70])))
	oX = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[87])))
	oY = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[88])))
	oZ = m.Env.PyObject_SetAttr(m, oW, oX, oY)
	a = m.M
	if oZ < 0 {
		goto g
	}
cs:
	dw = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if dw == 0 {
		goto g
	}
	o0 = m.G1
	o1 = m.Env.PyDict_GetItemString(m, dw, o0+20637)
	a = m.M
	if o1 != 0 {
		goto ct
	}
	fg = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[70])))
	o3 = m.Env.PyDict_SetItemString(m, dw, fg+20637, o2)
	a = m.M
	if o3 < 0 {
		goto g
	}
ct:
	o4 = Fn5292(m)
	a = m.M
	if o4 < 0 {
		goto g
	}
	o5 = Fn5293(m)
	a = m.M
	if o5 < 0 {
		goto g
	}
	o6 = Fn5294(m)
	a = m.M
	if o6 < 0 {
		goto g
	}
	o7 = Fn5295(m)
	a = m.M
	if o7 < 0 {
		goto g
	}
	dx = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o8
	o9 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o9
	pa = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[91])))
	aW = Fn5296(m, pa, b+48, 2)
	a = m.M
	if aW == 0 {
		goto g
	}
	fh = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[90])))
	cW = 1
	fj = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[89])))
	bG = Fn5297(m, aW, fj)
	a = m.M
	if bG == 0 {
		a2 = cW
		a3 = aW
		goto h
	}
	fk = 0
	pb = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[71])))
	pd = m.Env.PyDict_SetItem(m, pc, fj, bG)
	a = m.M
	if pd < fk {
		bm = bG
		bn = cW
		bo = fk
		bp = aW
		goto k
	}
	fl = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < fl {
		goto J
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = fm
	if fm != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
J:
	bH = Fn5297(m, aW, fi)
	a = m.M
	if bH == 0 {
		a2 = cW
		a3 = aW
		goto h
	}
	fn = 0
	pe = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[71])))
	pg = m.Env.PyDict_SetItem(m, pf, fi, bH)
	a = m.M
	if pg < fn {
		bm = bH
		bn = cW
		bo = fn
		bp = aW
		goto k
	}
	fo = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < fo {
		goto K
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = fp
	if fp != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
K:
	fq = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fq {
		goto L
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fr
	if fr != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
L:
	dy = m.G1
	vU = *(*int64)(unsafe.Add(a, uint32(dy)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = vU
	ph = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ph
	pi = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[94])))
	aH = Fn5296(m, pi, b+48, 3)
	a = m.M
	if aH != 0 {
		goto cu
	}
	c = 1
	d = 2
	goto a
g:
	n5 = 1
	c = n5
	d = n5
	goto a
M:
	em = 1
	n3 = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < n3 {
		c = em
		d = de
		goto a
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = n4
	if n4 != 0 {
		c = em
		d = de
		goto a
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
	c = em
	d = de
	goto a
N:
	c = 1
	d = n2
	goto a
n:
	if cN == 0 {
		n2 = cM
		goto N
	}
	dd = cN
	de = cM
	goto M
v:
	n0 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < n0 {
		cM = cJ
		cN = cK
		goto n
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = n1
	if n1 != 0 {
		cM = cJ
		cN = cK
		goto n
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
	cM = cJ
	cN = cK
	goto n
o:
	if cI == 0 {
		cM = cG
		cN = cH
		goto n
	}
	cJ = cG
	cK = cH
	cL = cI
	goto v
l:
	nY = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < nY {
		cG = bq
		cH = bs
		cI = bt
		goto o
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = nZ
	if nZ != 0 {
		cG = bq
		cH = bs
		cI = bt
		goto o
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	cG = bq
	cH = bs
	cI = bt
	goto o
p:
	if cD == 0 {
		cG = cC
		cH = cE
		cI = cF
		goto o
	}
	bq = cC
	br = cD
	bs = cE
	bt = cF
	goto l
f:
	nW = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < nW {
		cC = at
		cD = au
		cE = av
		cF = ax
		goto p
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = nX
	if nX != 0 {
		cC = at
		cD = au
		cE = av
		cF = ax
		goto p
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	cC = at
	cD = au
	cE = av
	cF = ax
	goto p
q:
	if cA == 0 {
		cC = cx
		cD = cy
		cE = cz
		cF = cB
		goto p
	}
	at = cx
	au = cy
	av = cz
	aw = cA
	ax = cB
	goto f
c:
	nU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < nU {
		cx = f
		cy = g
		cz = h
		cA = i
		cB = j
		goto q
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = nV
	if nV != 0 {
		cx = f
		cy = g
		cz = h
		cA = i
		cB = j
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	cx = f
	cy = g
	cz = h
	cA = i
	cB = j
	goto q
r:
	if cw == 0 {
		cx = cr
		cy = cs
		cz = ct
		cA = cu
		cB = cv
		goto q
	}
	f = cr
	g = cs
	h = ct
	i = cu
	j = cv
	k = cw
	goto c
e:
	nS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < nS {
		cr = N
		cs = O
		ct = P
		cu = Q
		cv = R
		cw = S
		goto r
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = nT
	if nT != 0 {
		cr = N
		cs = O
		ct = P
		cu = Q
		cv = R
		cw = S
		goto r
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	cr = N
	cs = O
	ct = P
	cu = Q
	cv = R
	cw = S
	goto r
d:
	nQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < nQ {
		goto O
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = nR
	if nR != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
O:
	if u == 0 {
		cr = v
		cs = w
		ct = x
		cu = y
		cv = z
		cw = A
		goto r
	}
	L = u
	N = v
	O = w
	P = x
	Q = y
	R = z
	S = A
	goto e
b:
	u = 0
	v = l
	w = n
	x = o
	y = p
	t = q
	z = r
	A = s
	goto d
m:
	nP = 0
	l = cm
	n = cn
	o = co
	p = nP
	q = cp
	r = cq
	s = nP
	goto b
P:
	nO = 0
	cm = nL
	cn = nO
	co = nM
	cp = nN
	cq = nO
	goto m
h:
	nL = a2
	nM = 0
	nN = a3
	goto P
Q:
	el = 0
	u = nG
	v = nH
	w = el
	x = nI
	y = el
	t = nJ
	z = nK
	A = el
	goto d
k:
	nG = bm
	nH = bn
	nI = bo
	nJ = bp
	nK = 0
	goto Q
cu:
	dz = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[93])))
	ft = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[95])))
	bI = 2
	fu = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[92])))
	bJ = Fn5297(m, aH, fu)
	a = m.M
	if bJ == 0 {
		a2 = bI
		a3 = aH
		goto h
	}
	fv = 0
	pj = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[71])))
	pl = m.Env.PyDict_SetItem(m, pk, fu, bJ)
	a = m.M
	if pl < fv {
		bm = bJ
		bn = bI
		bo = fv
		bp = aH
		goto k
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < fw {
		goto R
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fx
	if fx != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
R:
	bK = Fn5297(m, aH, ft)
	a = m.M
	if bK == 0 {
		a2 = bI
		a3 = aH
		goto h
	}
	fy = 0
	pm = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[71])))
	po = m.Env.PyDict_SetItem(m, pn, ft, bK)
	a = m.M
	if po < fy {
		bm = bK
		bn = bI
		bo = fy
		bp = aH
		goto k
	}
	fz = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < fz {
		goto S
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = fA
	if fA != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
S:
	bL = Fn5297(m, aH, fs)
	a = m.M
	if bL == 0 {
		a2 = bI
		a3 = aH
		goto h
	}
	fB = 0
	pp = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[71])))
	pr = m.Env.PyDict_SetItem(m, pq, fs, bL)
	a = m.M
	if pr < fB {
		bm = bL
		bn = bI
		bo = fB
		bp = aH
		goto k
	}
	fC = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < fC {
		goto T
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = fD
	if fD != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
T:
	fE = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fE {
		goto U
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fF
	if fF != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
U:
	fG = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ps
	dA = 1
	pt = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[97])))
	bv = Fn5296(m, pt, b+48, dA)
	a = m.M
	if bv == 0 {
		c = dA
		d = 4
		goto a
	}
	fH = 4
	pu = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[96])))
	bM = Fn5297(m, bv, fI)
	a = m.M
	if bM == 0 {
		a2 = fH
		a3 = bv
		goto h
	}
	fJ = 0
	pv = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[71])))
	px = m.Env.PyDict_SetItem(m, pw, fI, bM)
	a = m.M
	if px < fJ {
		bm = bM
		bn = fH
		bo = fJ
		bp = bv
		goto k
	}
	fK = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < fK {
		goto V
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = fL
	if fL != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
V:
	fM = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fM {
		goto W
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = fN
	if fN != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
W:
	dB = m.G1
	py = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = py
	pz = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pz
	pA = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[100])))
	aX = Fn5296(m, pA, b+48, 2)
	a = m.M
	if aX == 0 {
		c = dA
		d = 5
		goto a
	}
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[99])))
	cX = 5
	fQ = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[98])))
	bN = Fn5297(m, aX, fQ)
	a = m.M
	if bN == 0 {
		a2 = cX
		a3 = aX
		goto h
	}
	fR = 0
	pB = m.G1
	pC = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[71])))
	pD = m.Env.PyDict_SetItem(m, pC, fQ, bN)
	a = m.M
	if pD < fR {
		bm = bN
		bn = cX
		bo = fR
		bp = aX
		goto k
	}
	fS = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < fS {
		goto X
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = fT
	if fT != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
X:
	bO = Fn5297(m, aX, fP)
	a = m.M
	if bO == 0 {
		a2 = cX
		a3 = aX
		goto h
	}
	fU = 0
	pE = m.G1
	pF = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[71])))
	pG = m.Env.PyDict_SetItem(m, pF, fP, bO)
	a = m.M
	if pG < fU {
		bm = bO
		bn = cX
		bo = fU
		bp = aX
		goto k
	}
	fV = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < fV {
		goto Y
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = fW
	if fW != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
Y:
	fX = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fX {
		goto Z
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fY
	if fY != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
Z:
	fZ = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pH
	f0 = 1
	pI = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[102])))
	bw = Fn5296(m, pI, b+48, f0)
	a = m.M
	if bw == 0 {
		c = f0
		d = 6
		goto a
	}
	f1 = 6
	pJ = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[101])))
	bP = Fn5297(m, bw, pK)
	a = m.M
	if bP == 0 {
		a2 = f1
		a3 = bw
		goto h
	}
	f2 = 0
	f3 = m.G1
	pL = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[71])))
	pM = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[103])))
	pN = m.Env.PyDict_SetItem(m, pL, pM, bP)
	a = m.M
	if pN < f2 {
		nC = bP
		nD = f1
		nE = bw
		nF = f2
		goto aa
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < f4 {
		goto ab
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = f5
	if f5 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
ab:
	f6 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < f6 {
		goto ac
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = f7
	if f7 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
ac:
	f8 = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pO
	dC = 1
	pP = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[102])))
	bx = Fn5296(m, pP, b+48, dC)
	a = m.M
	if bx != 0 {
		goto cv
	}
	c = dC
	d = 7
	goto a
aa:
	nG = nC
	nH = nD
	nI = 0
	nJ = nE
	nK = nF
	goto Q
cv:
	f9 = 7
	pQ = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[104])))
	bQ = Fn5297(m, bx, pR)
	a = m.M
	if bQ == 0 {
		a2 = f9
		a3 = bx
		goto h
	}
	ga = 0
	gb = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[71])))
	pT = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[105])))
	pU = m.Env.PyDict_SetItem(m, pS, pT, bQ)
	a = m.M
	if pU < ga {
		nC = bQ
		nD = f9
		nE = bx
		nF = ga
		goto aa
	}
	gc = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < gc {
		goto ad
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = gd
	if gd != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
ad:
	ge = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ge {
		goto ae
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gf
	if gf != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
ae:
	pV = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[93])))
	bR = Fn5298(m, pW)
	a = m.M
	if bR == 0 {
		c = dC
		d = 10
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bR
	dD = 0
	gg = 10
	aa = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aa == dD {
		nL = gg
		nM = dD
		nN = bR
		goto P
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < gh {
		goto af
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = gi
	if gi != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
af:
	gj = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gj {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = gj + 1
cw:
	T = Fn5299(m, aa)
	a = m.M
	if T == 0 {
		cY = 0
		u = aa
		v = gg
		w = cY
		x = dD
		y = cY
		t = aa
		z = cY
		A = cY
		goto d
	}
	gk = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gk {
		goto ag
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gl
	if gl != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ag:
	W = m.Env.PyDict_New(m)
	a = m.M
	if W != 0 {
		goto cx
	}
	iO = aa
	iP = 10
	iQ = 0
	iR = T
cy:
	m9 = iO
	na = iP
	nb = 0
	nc = iQ
	nd = iR
cz:
	ne = 0
	L = m9
	N = na
	O = nb
	P = ne
	Q = nc
	R = ne
	S = nd
	goto e
ah:
	ek = 0
	u = aa
	v = aO
	w = ek
	x = gm
	y = ek
	t = W
	z = ek
	A = T
	goto d
ai:
	nB = 0
	l = nw
	n = nx
	o = nB
	p = ny
	q = nz
	r = nB
	s = nA
	goto b
aj:
	l = nq
	n = nr
	o = ns
	p = nt
	q = nu
	r = 0
	s = nv
	goto b
ak:
	np = 0
	f = nl
	g = nm
	h = np
	i = np
	j = nn
	k = no
	goto c
al:
	nk = 0
	L = nf
	N = ng
	O = nk
	P = nk
	Q = nh
	R = ni
	S = nj
	goto e
am:
	m8 = 0
	L = m3
	N = m4
	O = m5
	P = m8
	Q = m8
	R = m6
	S = m7
	goto e
s:
	L = aR
	N = dX
	O = B
	P = 0
	Q = e
	R = C
	S = aS
	goto e
t:
	l = da
	n = B
	o = db
	p = e
	q = dc
	r = C
	s = 0
	goto b
an:
	m2 = 0
	at = mZ
	au = m2
	av = m2
	aw = m0
	ax = m1
	goto f
w:
	mY = 0
	f = eg
	g = mY
	h = eh
	i = mY
	j = ei
	k = ej
	goto c
cA:
	kO = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < kO {
		goto ao
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = kP
	if kP != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ao:
	kQ = 0
	Y = Fn5302(m, kQ, F)
	a = m.M
	if Y != 0 {
		goto cB
	}
	nl = 224
	nm = ar
	nn = kQ
	no = F
	goto ak
ap:
	at = kM
	au = d3
	av = 0
	aw = d3
	ax = kN
	goto f
cC:
	dS = 0
	dT = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[106])))
	r0 = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[107])))
	r1 = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[108])))
	a5 = Fn5301(m, aZ, aL, iS, iS, dS, r0, r1)
	a = m.M
	if a5 == dS {
		nf = aL
		ng = cb
		nh = ag
		ni = aZ
		nj = dS
		goto al
	}
	if aL == ag {
		goto aq
	}
	iT = 0
	r2 = m.G1
	r3 = m.Env.PyDict_SetItemString(m, a5, r2+88431, ag)
	a = m.M
	if iT <= r3 {
		goto aq
	}
	L = aL
	N = cb
	O = a5
	P = 0
	Q = ag
	R = aZ
	S = iT
	goto e
cx:
	gm = 0
	aO = 10
	pX = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[109])))
	pZ = m.G14
	p0 = m.Env.PyDict_SetItem(m, W, pY, pZ)
	a = m.M
	if p0 < gm {
		goto ah
	}
	ao = Fn5300(m, T, W)
	a = m.M
	if ao == 0 {
		goto ah
	}
	gn = 0
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[110])))
	p1 = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[107])))
	ab = Fn5301(m, ao, T, gq, gq, W, p1, gn)
	a = m.M
	if ab == 0 {
		gr = 0
		u = aa
		v = aO
		w = gr
		x = gn
		y = ao
		t = W
		z = gr
		A = T
		goto d
	}
	if T == aa {
		goto cD
	}
	gs = 0
	p2 = m.G1
	p3 = m.Env.PyDict_SetItemString(m, ab, p2+88431, aa)
	a = m.M
	if !(gs <= p3) {
		u = aa
		v = aO
		w = ab
		x = gs
		y = ao
		t = W
		z = 0
		A = T
		goto d
	}
cD:
	gt = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gt {
		goto ar
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gu
	if gu != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ar:
	ay = m.Env.PyDict_New(m)
	a = m.M
	if ay == 0 {
		nw = aO
		nx = ab
		ny = ao
		nz = W
		nA = T
		goto ai
	}
	gv = 0
	gw = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[111])))
	p5 = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[112])))
	p6 = m.Env.PyDict_SetItem(m, ay, p4, p5)
	a = m.M
	if !(gv <= p6) {
		u = ay
		v = aO
		w = ab
		x = gv
		y = ao
		t = W
		z = 0
		A = T
		goto d
	}
	gx = 0
	gy = m.G1
	p7 = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[113])))
	p8 = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[112])))
	p9 = m.Env.PyDict_SetItem(m, ay, p7, p8)
	a = m.M
	if !(gx <= p9) {
		u = ay
		v = aO
		w = ab
		x = gx
		y = ao
		t = W
		z = 0
		A = T
		goto d
	}
	gz = 0
	gA = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[114])))
	qb = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[112])))
	qc = m.Env.PyDict_SetItem(m, ay, qa, qb)
	a = m.M
	if !(gz <= qc) {
		u = ay
		v = aO
		w = ab
		x = gz
		y = ao
		t = W
		z = 0
		A = T
		goto d
	}
	gB = 0
	gC = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[115])))
	qe = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[116])))
	qf = m.Env.PyDict_SetItem(m, ay, qd, qe)
	a = m.M
	if !(gB <= qf) {
		u = ay
		v = aO
		w = ab
		x = gB
		y = ao
		t = W
		z = 0
		A = T
		goto d
	}
	qg = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	qh = m.G9
	qi = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[117])))
	if qg != qh {
		goto cE
	}
	qj = m.Env.PyDict_SetItem(m, ab, gD, ay)
	a = m.M
	gE = qj
cF:
	gF = 0
	if gF <= gE {
		goto cG
	}
	u = ay
	v = aO
	w = ab
	x = gF
	y = ao
	t = W
	z = 0
	A = T
	goto d
cE:
	qk = m.Env.PyObject_SetItem(m, ab, gD, ay)
	a = m.M
	gE = qk
	goto cF
cG:
	gG = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gG {
		goto as
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gH
	if gH != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
as:
	ql = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qm
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dE
	by = m.Env.PyObject_VectorcallDict(m, ao, b+48|4, int32(-2147483645), W)
	a = m.M
	if by == dE {
		nq = aO
		nr = ab
		ns = dE
		nt = ao
		nu = W
		nv = T
		goto aj
	}
	qn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, by)
	a = m.M
	gI = 0
	gJ = m.G1
	qo = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[71])))
	qp = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[110])))
	qq = m.Env.PyDict_SetItem(m, qo, qp, by)
	a = m.M
	if !(gI <= qq) {
		u = by
		v = aO
		w = ab
		x = gI
		y = ao
		t = W
		z = 0
		A = T
		goto d
	}
	gK = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gK {
		goto at
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gL
	if gL != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
at:
	gM = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gM {
		goto au
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gN
	if gN != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
au:
	gO = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gO {
		goto av
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gP
	if gP != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
av:
	gQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gQ {
		goto aw
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gR
	if gR != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aw:
	gS = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gS {
		goto ax
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gT
	if gT != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ax:
	qr = m.G1
	qs = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[103])))
	bS = Fn5298(m, qs)
	a = m.M
	if bS == 0 {
		c = 1
		d = 17
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bS
	ad = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if ad == 0 {
		gU = 0
		eg = 17
		eh = gU
		ei = gU
		ej = bS
		goto w
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < gV {
		goto ay
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = gW
	if gW != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
ay:
	gX = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gX {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = gX + 1
cH:
	cZ = 17
	H = Fn5299(m, ad)
	a = m.M
	if H == 0 {
		c0 = 0
		l = cZ
		n = c0
		o = c0
		p = c0
		q = ad
		r = c0
		s = ad
		goto b
	}
	gY = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gY {
		goto az
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gZ
	if gZ != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
az:
	g0 = 0
	ac = Fn5302(m, g0, H)
	a = m.M
	if ac == 0 {
		dF = 0
		l = cZ
		n = dF
		o = g0
		p = H
		q = ad
		r = dF
		s = dF
		goto b
	}
	g1 = 0
	dG = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[101])))
	qt = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[107])))
	qu = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[118])))
	U = Fn5301(m, ac, H, g2, g2, g1, qt, qu)
	a = m.M
	if U == 0 {
		g3 = 0
		l = cZ
		n = g3
		o = g1
		p = H
		q = ad
		r = g3
		s = ac
		goto b
	}
	if H == ad {
		goto cI
	}
	g4 = 0
	qv = m.G1
	qw = m.Env.PyDict_SetItemString(m, U, qv+88431, ad)
	a = m.M
	if qw < g4 {
		nq = cZ
		nr = U
		ns = g4
		nt = H
		nu = ad
		nv = ac
		goto aj
	}
cI:
	g5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < g5 {
		goto aA
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = g6
	if g6 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aA:
	g7 = 0
	aD = m.Env.PyList_New(m, g7)
	a = m.M
	if aD == 0 {
		f = 17
		g = U
		h = g7
		i = H
		j = 0
		k = ac
		goto c
	}
	bz = 45
	az = m.Env.PyDict_New(m)
	a = m.M
	if az == 0 {
		nw = bz
		nx = U
		ny = H
		nz = aD
		nA = ac
		goto ai
	}
	g8 = 0
	g9 = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[119])))
	qy = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[120])))
	qz = m.Env.PyDict_SetItem(m, az, qx, qy)
	a = m.M
	if !(g8 <= qz) {
		u = az
		v = bz
		w = U
		x = g8
		y = H
		t = aD
		z = 0
		A = ac
		goto d
	}
	ha = 0
	hb = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[121])))
	qB = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[122])))
	qC = m.Env.PyDict_SetItem(m, az, qA, qB)
	a = m.M
	if !(ha <= qC) {
		u = az
		v = bz
		w = U
		x = ha
		y = H
		t = aD
		z = 0
		A = ac
		goto d
	}
	hc = 0
	hd = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[123])))
	qE = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[124])))
	qF = m.Env.PyDict_SetItem(m, az, qD, qE)
	a = m.M
	if !(hc <= qF) {
		u = az
		v = bz
		w = U
		x = hc
		y = H
		t = aD
		z = 0
		A = ac
		goto d
	}
	dH = 0
	he = m.G1
	qG = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[125])))
	qH = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[126])))
	qI = m.Env.PyDict_SetItem(m, az, qG, qH)
	a = m.M
	if !(dH <= qI) {
		u = az
		v = bz
		w = U
		x = dH
		y = H
		t = aD
		z = 0
		A = ac
		goto d
	}
	b5 = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[127])))
	qK = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[107])))
	qL = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[71])))
	qM = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[128])))
	aP = Fn5303(m, b5+785360, qJ, qK, qL, qM)
	a = m.M
	if aP == 0 {
		u = az
		v = bz
		w = U
		x = dH
		y = H
		t = aD
		z = 0
		A = ac
		goto d
	}
	qN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	qO = m.Env.PyList_Append(m, aD, aP)
	a = m.M
	qP = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(aP)+64)) = dI
	hf = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < hf {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = hf + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(aP)+76)) = az
	b6 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < b6 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = b6 + 1
	if b6 == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = b6
	if b6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
x:
	qQ = *(*int32)(unsafe.Add(a, uint32(U)+4))
	qR = m.G9
	qS = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[130])))
	if qQ != qR {
		goto cK
	}
	qT = m.Env.PyDict_SetItem(m, U, hg, aP)
	a = m.M
	hh = qT
cL:
	hi = 0
	if hh < hi {
		l = bz
		n = U
		o = hi
		p = H
		q = aD
		r = aP
		s = ac
		goto b
	}
	hj = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hj {
		goto aB
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hk
	if hk != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aB:
	hl = 0
	qV = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[101])))
	bf = Fn5304(m, ac, qW, H, U, hl)
	a = m.M
	if bf != 0 {
		goto cM
	}
	l = 17
	n = U
	o = hl
	p = H
	q = aD
	r = 0
	s = ac
	goto b
cK:
	qU = m.Env.PyObject_SetItem(m, U, hg, aP)
	a = m.M
	hh = qU
	goto cL
cM:
	qX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bf)
	a = m.M
	Fn5305(m, aD, bf)
	a = m.M
	hm = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hm {
		goto aC
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = hn
	if hn != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aC:
	ho = 0
	hp = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[71])))
	qZ = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[101])))
	q0 = m.Env.PyDict_SetItem(m, qY, qZ, bf)
	a = m.M
	if !(ho <= q0) {
		f = 17
		g = U
		h = ho
		i = H
		j = bf
		k = ac
		goto c
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hq {
		goto aD
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hr
	if hr != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aD:
	hs = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hs {
		goto aE
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ht
	if ht != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aE:
	hu = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hu {
		goto aF
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hv
	if hv != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aF:
	hw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hw {
		goto aG
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hx
	if hx != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aG:
	q1 = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[105])))
	bT = Fn5298(m, q2)
	a = m.M
	if bT == 0 {
		c = 1
		d = 86
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bT
	ae = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if ae == 0 {
		dJ = 0
		at = 86
		au = dJ
		av = dJ
		aw = bT
		ax = dJ
		goto f
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hy {
		goto aH
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hz
	if hz != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
aH:
	hA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hA {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = hA + 1
cN:
	c1 = 86
	V = Fn5299(m, ae)
	a = m.M
	if V == 0 {
		dK = 0
		f = c1
		g = dK
		h = dK
		i = ae
		j = dK
		k = ae
		goto c
	}
	hB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hB {
		goto aI
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hC
	if hC != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aI:
	dL = 0
	af = Fn5302(m, dL, V)
	a = m.M
	if af == dL {
		nl = c1
		nm = V
		nn = dL
		no = ae
		goto ak
	}
	dM = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[104])))
	q3 = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[107])))
	q4 = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[131])))
	X = Fn5301(m, af, V, hD, hD, 0, q3, q4)
	a = m.M
	if X == 0 {
		hE = 0
		f = c1
		g = V
		h = hE
		i = af
		j = hE
		k = ae
		goto c
	}
	if V == ae {
		goto cO
	}
	q5 = m.G1
	q6 = m.Env.PyDict_SetItemString(m, X, q5+88431, ae)
	a = m.M
	if !(0 <= q6) {
		f = c1
		g = V
		h = 0
		i = af
		j = X
		k = ae
		goto c
	}
cO:
	hF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hF {
		goto aJ
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hG
	if hG != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aJ:
	hH = 0
	aI = m.Env.PyList_New(m, hH)
	a = m.M
	if aI == 0 {
		at = 86
		au = V
		av = hH
		aw = af
		ax = X
		goto f
	}
	aJ = m.Env.PyDict_New(m)
	a = m.M
	if aJ == 0 {
		f = 128
		g = V
		h = 0
		i = af
		j = X
		k = aI
		goto c
	}
	hI = 0
	c2 = 128
	hJ = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[132])))
	q8 = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[133])))
	q9 = m.Env.PyDict_SetItem(m, aJ, q7, q8)
	a = m.M
	if q9 < hI {
		l = c2
		n = V
		o = hI
		p = af
		q = aJ
		r = X
		s = aI
		goto b
	}
	hK = 0
	hL = m.G1
	ra = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[134])))
	rb = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[135])))
	rc = m.Env.PyDict_SetItem(m, aJ, ra, rb)
	a = m.M
	if rc < hK {
		l = c2
		n = V
		o = hK
		p = af
		q = aJ
		r = X
		s = aI
		goto b
	}
	dN = 0
	hM = m.G1
	rd = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[125])))
	re = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[126])))
	rf = m.Env.PyDict_SetItem(m, aJ, rd, re)
	a = m.M
	if rf < dN {
		l = c2
		n = V
		o = dN
		p = af
		q = aJ
		r = X
		s = aI
		goto b
	}
	b7 = m.G1
	rg = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[136])))
	rh = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[107])))
	ri = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[71])))
	rj = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[137])))
	aQ = Fn5303(m, b7+785376, rg, rh, ri, rj)
	a = m.M
	if aQ == 0 {
		l = c2
		n = V
		o = dN
		p = af
		q = aJ
		r = X
		s = aI
		goto b
	}
	rk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	rl = m.Env.PyList_Append(m, aI, aQ)
	a = m.M
	rm = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(rm)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(aQ)+64)) = dO
	hN = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < hN {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = hN + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(aQ)+76)) = aJ
	b8 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < b8 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = b8 + 1
	if b8 == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = b8
	if b8 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
y:
	rn = *(*int32)(unsafe.Add(a, uint32(X)+4))
	ro = m.G9
	rp = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[130])))
	if rn != ro {
		goto cQ
	}
	rq = m.Env.PyDict_SetItem(m, X, hO, aQ)
	a = m.M
	hP = rq
cR:
	hQ = 0
	if hQ <= hP {
		goto cS
	}
	L = aQ
	N = 128
	O = V
	P = hQ
	Q = af
	R = X
	S = aI
	goto e
cQ:
	rr = m.Env.PyObject_SetItem(m, X, hO, aQ)
	a = m.M
	hP = rr
	goto cR
cS:
	hR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < hR {
		goto aK
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = hS
	if hS != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aK:
	hT = 0
	rs = m.G1
	rt = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[104])))
	bg = Fn5304(m, af, rt, V, X, hT)
	a = m.M
	if bg == 0 {
		f = 86
		g = V
		h = hT
		i = af
		j = X
		k = aI
		goto c
	}
	ru = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bg)
	a = m.M
	Fn5305(m, aI, bg)
	a = m.M
	hU = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hU {
		goto aL
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hV
	if hV != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aL:
	hW = 0
	hX = m.G1
	rv = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[71])))
	rw = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[104])))
	rx = m.Env.PyDict_SetItem(m, rv, rw, bg)
	a = m.M
	if !(hW <= rx) {
		L = bg
		N = 86
		O = V
		P = 0
		Q = af
		R = X
		S = hW
		goto e
	}
	hY = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hY {
		goto aM
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = hZ
	if hZ != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aM:
	h0 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < h0 {
		goto aN
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = h1
	if h1 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aN:
	h2 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < h2 {
		goto aO
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = h3
	if h3 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aO:
	h4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < h4 {
		goto aP
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = h5
	if h5 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aP:
	h6 = 157
	c3 = 1
	ry = m.G1
	rz = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[99])))
	b9 = Fn5298(m, rz)
	a = m.M
	if b9 == 0 {
		c = c3
		d = h6
		goto a
	}
	h7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h7
	rA = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = rB
	bU = Fn5306(m, b9, b+52, -2147483647, h7)
	a = m.M
	h8 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < h8 {
		goto aQ
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = h9
	if h9 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
aQ:
	if bU == 0 {
		c = c3
		d = h6
		goto a
	}
	ia = 0
	ib = m.G1
	rC = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[71])))
	rD = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[140])))
	rE = m.Env.PyDict_SetItem(m, rC, rD, bU)
	a = m.M
	if !(ia <= rE) {
		bq = 157
		br = bU
		bs = ia
		bt = 0
		goto l
	}
	ic = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ic {
		goto aR
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = id
	if id != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
aR:
	ie = 158
	rF = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[99])))
	ca = Fn5298(m, rG)
	a = m.M
	if ca == 0 {
		c = c3
		d = ie
		goto a
	}
	ig = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ig
	rH = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = rI
	bV = Fn5306(m, ca, b+52, -2147483647, ig)
	a = m.M
	ih = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ih {
		goto aS
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = ii
	if ii != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
aS:
	if bV == 0 {
		c = c3
		d = ie
		goto a
	}
	ij = 0
	ik = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[71])))
	rK = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[142])))
	rL = m.Env.PyDict_SetItem(m, rJ, rK, bV)
	a = m.M
	if !(ij <= rL) {
		bq = 158
		br = bV
		bs = ij
		bt = 0
		goto l
	}
	il = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < il {
		goto aT
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = im
	if im != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
aT:
	rM = m.G6
	rN = *(*int32)(unsafe.Add(a, uint32(rM)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rN
	dP = 1
	ap = m.Env.PyTuple_FromArray(m, b+48, dP)
	a = m.M
	if ap == 0 {
		c = dP
		d = 161
		goto a
	}
	in = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < in {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = in + 1
cT:
	aK = Fn5299(m, ap)
	a = m.M
	if aK == 0 {
		kM = 161
		d3 = ap
		kN = 0
		goto ap
	}
	io = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < io {
		goto aU
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ip
	if ip != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aU:
	iq = 0
	aY = Fn5302(m, iq, aK)
	a = m.M
	if aY == 0 {
		bq = 161
		br = ap
		bs = iq
		bt = aK
		goto l
	}
	ir = 0
	dQ = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[143])))
	rO = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[107])))
	rP = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[144])))
	a4 = Fn5301(m, aY, aK, is, is, ir, rO, rP)
	a = m.M
	if a4 == 0 {
		at = 161
		au = ap
		av = ir
		aw = aY
		ax = aK
		goto f
	}
	if aK == ap {
		goto cU
	}
	it = 0
	rQ = m.G1
	rR = m.Env.PyDict_SetItemString(m, a4, rQ+88431, ap)
	a = m.M
	if !(it <= rR) {
		L = a4
		N = 161
		O = ap
		P = 0
		Q = aY
		R = aK
		S = it
		goto e
	}
cU:
	iu = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < iu {
		goto aV
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = iv
	if iv != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aV:
	iw = 161
	dR = 0
	rS = m.G1
	rT = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[143])))
	bA = Fn5304(m, aY, rT, aK, a4, dR)
	a = m.M
	if bA == dR {
		nf = a4
		ng = iw
		nh = aY
		ni = aK
		nj = dR
		goto al
	}
	rU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bA)
	a = m.M
	ix = 0
	iy = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[71])))
	rW = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[143])))
	rX = m.Env.PyDict_SetItem(m, rV, rW, bA)
	a = m.M
	if !(ix <= rX) {
		L = a4
		N = iw
		O = bA
		P = 0
		Q = aY
		R = aK
		S = ix
		goto e
	}
	iz = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < iz {
		goto aW
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = iA
	if iA != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
aW:
	iB = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < iB {
		goto aX
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = iC
	if iC != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aX:
	iD = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < iD {
		goto aY
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = iE
	if iE != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aY:
	iF = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < iF {
		goto aZ
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = iG
	if iG != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aZ:
	rY = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[143])))
	bW = Fn5298(m, rZ)
	a = m.M
	if bW == 0 {
		c = dP
		d = 167
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bW
	ag = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if ag == 0 {
		cJ = 167
		cK = 0
		cL = bW
		goto v
	}
	iH = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < iH {
		goto a0
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = iI
	if iI != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
a0:
	iJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < iJ {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = iJ + 1
cV:
	aL = Fn5299(m, ag)
	a = m.M
	if aL == 0 {
		iK = 0
		at = 167
		au = iK
		av = iK
		aw = ag
		ax = ag
		goto f
	}
	iL = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < iL {
		goto a1
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = iM
	if iM != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a1:
	cb = 167
	iN = 0
	aZ = Fn5302(m, iN, aL)
	a = m.M
	if aZ != 0 {
		goto cC
	}
	iO = aL
	iP = cb
	iQ = ag
	iR = iN
	goto cy
aq:
	iU = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < iU {
		goto a2
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = iV
	if iV != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a2:
	dU = 0
	r4 = m.G1
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[106])))
	bB = Fn5304(m, aZ, r5, aL, a5, dU)
	a = m.M
	if bB == dU {
		m3 = aL
		m4 = cb
		m5 = a5
		m6 = aZ
		m7 = dU
		goto am
	}
	r6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bB)
	a = m.M
	iW = 0
	iX = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[71])))
	r8 = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[106])))
	r9 = m.Env.PyDict_SetItem(m, r7, r8, bB)
	a = m.M
	if !(iW <= r9) {
		L = aL
		N = cb
		O = a5
		P = 0
		Q = bB
		R = aZ
		S = iW
		goto e
	}
	iY = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < iY {
		goto a3
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = iZ
	if iZ != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
a3:
	i0 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < i0 {
		goto a4
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = i1
	if i1 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
a4:
	i2 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < i2 {
		goto a5
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = i3
	if i3 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
a5:
	i4 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < i4 {
		goto a6
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = i5
	if i5 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
a6:
	sa = m.G20
	sb = *(*int32)(unsafe.Add(a, uint32(sa)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sb
	dV = 1
	ah = m.Env.PyTuple_FromArray(m, b+48, dV)
	a = m.M
	if ah == 0 {
		c = dV
		d = 174
		goto a
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < i6 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = i6 + 1
cW:
	c4 = 174
	B = Fn5299(m, ah)
	a = m.M
	if B == 0 {
		c5 = 0
		L = ah
		N = c4
		O = c5
		P = c5
		Q = c5
		R = ah
		S = c5
		goto e
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < i7 {
		goto a7
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = i8
	if i8 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a7:
	i9 = 0
	C = Fn5302(m, i9, B)
	a = m.M
	if C == 0 {
		m9 = ah
		na = c4
		nb = B
		nc = 0
		nd = i9
		goto cz
	}
	c6 = 0
	ja = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[145])))
	sc = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[107])))
	e = Fn5301(m, C, B, jb, jb, c6, sc, c6)
	a = m.M
	if e == c6 {
		m3 = ah
		m4 = c4
		m5 = B
		m6 = C
		m7 = c6
		goto am
	}
	if B == ah {
		goto cX
	}
	jc = 0
	sd = m.G1
	se = m.Env.PyDict_SetItemString(m, e, sd+88431, ah)
	a = m.M
	if !(jc <= se) {
		L = ah
		N = c4
		O = B
		P = 0
		Q = e
		R = C
		S = jc
		goto e
	}
cX:
	jd = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jd {
		goto a8
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = je
	if je != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a8:
	aR = m.Env.PyDict_New(m)
	a = m.M
	if aR == 0 {
		at = 175
		au = B
		av = 0
		aw = e
		ax = C
		goto f
	}
	dW = 0
	dX = 175
	sf = m.G1
	sg = *(*int32)(unsafe.Add(a, uint32(sf)+uint32(_consts[146])))
	sh = m.G5
	si = m.Env.PyDict_SetItem(m, aR, sg, sh)
	a = m.M
	if !(dW <= si) {
		L = aR
		N = dX
		O = B
		P = 0
		Q = e
		R = C
		S = dW
		goto e
	}
	aS = m.Env.PyDict_New(m)
	a = m.M
	if aS == 0 {
		L = aR
		N = dX
		O = B
		P = 0
		Q = e
		R = C
		S = dW
		goto e
	}
	jf = m.G1
	sj = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[147])))
	sk = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[148])))
	sl = m.Env.PyDict_SetItem(m, aS, sj, sk)
	a = m.M
	if sl < 0 {
		goto s
	}
	jg = m.G1
	sm = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[146])))
	sn = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[149])))
	so = m.Env.PyDict_SetItem(m, aS, sm, sn)
	a = m.M
	if so < 0 {
		goto s
	}
	jh = m.G1
	sp = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[125])))
	sq = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[126])))
	sr = m.Env.PyDict_SetItem(m, aS, sp, sq)
	a = m.M
	if sr < 0 {
		goto s
	}
	cc = m.G1
	ss = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[150])))
	st = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[107])))
	su = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[71])))
	sv = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[151])))
	a0 = Fn5303(m, cc+785392, ss, st, su, sv)
	a = m.M
	if a0 == 0 {
		goto s
	}
	sw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a0)+68)) = aR
	ji = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ji {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = ji + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(a0)+76)) = aS
	jj = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jj {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = jj + 1
cZ:
	jk = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < jk {
		goto a9
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = jl
	if jl != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
a9:
	jm = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jm {
		goto ba
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = jn
	if jn != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ba:
	sx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	sy = m.G9
	sz = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(sz)+uint32(_consts[130])))
	if sx != sy {
		goto c0
	}
	sA = m.Env.PyDict_SetItem(m, e, jo, a0)
	a = m.M
	jp = sA
c1:
	jq = 0
	if jq <= jp {
		goto c2
	}
	l = 175
	n = B
	o = jq
	p = e
	q = a0
	r = C
	s = 0
	goto b
c0:
	sB = m.Env.PyObject_SetItem(m, e, jo, a0)
	a = m.M
	jp = sB
	goto c1
c2:
	jr = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < jr {
		goto bb
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = js
	if js != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bb:
	a6 = m.Env.PyDict_New(m)
	a = m.M
	if a6 == 0 {
		at = 190
		au = B
		av = 0
		aw = e
		ax = C
		goto f
	}
	dY = 0
	jt = 190
	ju = m.G1
	sC = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[125])))
	sD = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[148])))
	sE = m.Env.PyDict_SetItem(m, a6, sC, sD)
	a = m.M
	if sE < dY {
		da = jt
		db = dY
		dc = a6
		goto t
	}
	cd = m.G1
	sF = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[152])))
	sG = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[107])))
	sH = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[71])))
	sI = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[153])))
	a7 = Fn5303(m, cd+785408, sF, sG, sH, sI)
	a = m.M
	if a7 == 0 {
		da = jt
		db = dY
		dc = a6
		goto t
	}
	sJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a7)+76)) = a6
	ce = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ce {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = ce + 1
	if ce == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = ce
	if ce != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
z:
	sK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	sL = m.G9
	sM = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[147])))
	if sK != sL {
		goto c3
	}
	sN = m.Env.PyDict_SetItem(m, e, jv, a7)
	a = m.M
	jw = sN
c4:
	jx = 0
	if jx <= jw {
		goto c5
	}
	f = 190
	g = B
	h = jx
	i = e
	j = C
	k = a7
	goto c
c3:
	sO = m.Env.PyObject_SetItem(m, e, jv, a7)
	a = m.M
	jw = sO
	goto c4
c5:
	jy = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < jy {
		goto bc
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = jz
	if jz != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bc:
	a8 = m.Env.PyDict_New(m)
	a = m.M
	if a8 == 0 {
		at = 193
		au = B
		av = 0
		aw = e
		ax = C
		goto f
	}
	jA = 193
	jB = m.G1
	sP = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[125])))
	sQ = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[112])))
	sR = m.Env.PyDict_SetItem(m, a8, sP, sQ)
	a = m.M
	if !(0 <= sR) {
		f = jA
		g = B
		h = 0
		i = e
		j = C
		k = a8
		goto c
	}
	cf = m.G1
	sS = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[154])))
	sT = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[107])))
	sU = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[71])))
	sV = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[155])))
	a9 = Fn5303(m, cf+785424, sS, sT, sU, sV)
	a = m.M
	if a9 == 0 {
		f = jA
		g = B
		h = 0
		i = e
		j = C
		k = a8
		goto c
	}
	sW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a9)+76)) = a8
	cg = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cg {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cg + 1
	if cg == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cg
	if cg != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
A:
	sX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	sY = m.G9
	sZ = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[156])))
	if sX != sY {
		goto c6
	}
	s0 = m.Env.PyDict_SetItem(m, e, jC, a9)
	a = m.M
	jD = s0
c7:
	jE = 0
	if jE <= jD {
		goto c8
	}
	l = 193
	n = B
	o = jE
	p = e
	q = a9
	r = C
	s = 0
	goto b
c6:
	s1 = m.Env.PyObject_SetItem(m, e, jC, a9)
	a = m.M
	jD = s1
	goto c7
c8:
	jF = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < jF {
		goto bd
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = jG
	if jG != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bd:
	ba = m.Env.PyDict_New(m)
	a = m.M
	if ba == 0 {
		at = 204
		au = B
		av = 0
		aw = e
		ax = C
		goto f
	}
	dZ = 0
	jH = 204
	jI = m.G1
	s2 = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[125])))
	s3 = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[112])))
	s4 = m.Env.PyDict_SetItem(m, ba, s2, s3)
	a = m.M
	if s4 < dZ {
		da = jH
		db = dZ
		dc = ba
		goto t
	}
	ch = m.G1
	s5 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[157])))
	s6 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[107])))
	s7 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[71])))
	s8 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[158])))
	bb = Fn5303(m, ch+785440, s5, s6, s7, s8)
	a = m.M
	if bb == 0 {
		da = jH
		db = dZ
		dc = ba
		goto t
	}
	s9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bb)+76)) = ba
	ci = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ci {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = ci + 1
	if ci == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = ci
	if ci != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
B:
	ta = *(*int32)(unsafe.Add(a, uint32(e)+4))
	tb = m.G9
	tc = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[159])))
	if ta != tb {
		goto c9
	}
	td = m.Env.PyDict_SetItem(m, e, jJ, bb)
	a = m.M
	jK = td
da:
	jL = 0
	if jL <= jK {
		goto db
	}
	f = 204
	g = B
	h = jL
	i = e
	j = C
	k = bb
	goto c
c9:
	te = m.Env.PyObject_SetItem(m, e, jJ, bb)
	a = m.M
	jK = te
	goto da
db:
	jM = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < jM {
		goto be
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = jN
	if jN != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
be:
	jO = 0
	tf = m.G1
	tg = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[145])))
	bC = Fn5304(m, C, tg, B, e, jO)
	a = m.M
	if bC == 0 {
		at = 174
		au = B
		av = jO
		aw = e
		ax = C
		goto f
	}
	th = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bC)
	a = m.M
	jP = 0
	jQ = m.G1
	ti = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[71])))
	tj = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[145])))
	tk = m.Env.PyDict_SetItem(m, ti, tj, bC)
	a = m.M
	if !(jP <= tk) {
		f = 174
		g = B
		h = jP
		i = e
		j = C
		k = bC
		goto c
	}
	jR = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < jR {
		goto bf
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = jS
	if jS != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
bf:
	jT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < jT {
		goto bg
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = jU
	if jU != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bg:
	jV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < jV {
		goto bh
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = jW
	if jW != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bh:
	jX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < jX {
		goto bi
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = jY
	if jY != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bi:
	tl = m.G1
	tm = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[145])))
	bX = Fn5298(m, tm)
	a = m.M
	if bX == 0 {
		c = dV
		d = 212
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bX
	jZ = 212
	ai = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if ai == 0 {
		j0 = 0
		bq = jZ
		br = bX
		bs = j0
		bt = j0
		goto l
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < j1 {
		goto bj
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = j2
	if j2 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
bj:
	j3 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < j3 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = j3 + 1
dc:
	D = Fn5299(m, ai)
	a = m.M
	if D == 0 {
		bq = jZ
		br = ai
		bs = 0
		bt = ai
		goto l
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < j4 {
		goto bk
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = j5
	if j5 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bk:
	j6 = 212
	j7 = 0
	I = Fn5302(m, j7, D)
	a = m.M
	if I == j7 {
		mZ = j6
		m0 = D
		m1 = ai
		goto an
	}
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[160])))
	ka = 0
	tn = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[107])))
	E = Fn5301(m, I, D, j9, j9, ka, tn, ka)
	a = m.M
	if E == 0 {
		at = j6
		au = I
		av = 0
		aw = D
		ax = ai
		goto f
	}
	if D == ai {
		goto dd
	}
	kb = 0
	to = m.G1
	tp = m.Env.PyDict_SetItemString(m, E, to+88431, ai)
	a = m.M
	if !(kb <= tp) {
		f = 212
		g = I
		h = kb
		i = D
		j = ai
		k = E
		goto c
	}
dd:
	kc = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < kc {
		goto bl
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = kd
	if kd != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bl:
	d0 = 0
	aj = m.Env.PyList_New(m, d0)
	a = m.M
	if aj == 0 {
		f = 212
		g = I
		h = d0
		i = D
		j = 0
		k = E
		goto c
	}
	ak = m.Env.PyDict_New(m)
	a = m.M
	if ak == 0 {
		f = 213
		g = I
		h = d0
		i = D
		j = aj
		k = E
		goto c
	}
	ke = 0
	bh = 213
	tq = m.G1
	tr = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[161])))
	ts = m.G5
	tt = m.Env.PyDict_SetItem(m, ak, tr, ts)
	a = m.M
	if tt < ke {
		l = bh
		n = I
		o = ke
		p = D
		q = ak
		r = aj
		s = E
		goto b
	}
	d1 = 0
	tu = m.G1
	tv = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[146])))
	tw = m.G5
	tx = m.Env.PyDict_SetItem(m, ak, tv, tw)
	a = m.M
	if tx < d1 {
		l = bh
		n = I
		o = d1
		p = D
		q = ak
		r = aj
		s = E
		goto b
	}
	aq = m.Env.PyDict_New(m)
	a = m.M
	if aq == 0 {
		l = bh
		n = I
		o = d1
		p = D
		q = ak
		r = aj
		s = E
		goto b
	}
	kf = 0
	kg = m.G1
	ty = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[147])))
	tz = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[148])))
	tA = m.Env.PyDict_SetItem(m, aq, ty, tz)
	a = m.M
	if tA < kf {
		u = aq
		v = bh
		w = I
		x = kf
		y = D
		t = ak
		z = aj
		A = E
		goto d
	}
	kh = 0
	ki = m.G1
	tB = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[161])))
	tC = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[95])))
	tD = m.Env.PyDict_SetItem(m, aq, tB, tC)
	a = m.M
	if tD < kh {
		u = aq
		v = bh
		w = I
		x = kh
		y = D
		t = ak
		z = aj
		A = E
		goto d
	}
	kj = 0
	kk = m.G1
	tE = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[146])))
	tF = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[149])))
	tG = m.Env.PyDict_SetItem(m, aq, tE, tF)
	a = m.M
	if tG < kj {
		u = aq
		v = bh
		w = I
		x = kj
		y = D
		t = ak
		z = aj
		A = E
		goto d
	}
	kl = m.G1
	tH = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[125])))
	tI = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[126])))
	tJ = m.Env.PyDict_SetItem(m, aq, tH, tI)
	a = m.M
	if !(0 <= tJ) {
		u = aq
		v = bh
		w = I
		x = 0
		y = D
		t = ak
		z = aj
		A = E
		goto d
	}
	cj = m.G1
	tK = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[162])))
	tL = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[107])))
	tM = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[71])))
	tN = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[163])))
	aT = Fn5303(m, cj+785456, tK, tL, tM, tN)
	a = m.M
	if aT == 0 {
		u = aq
		v = bh
		w = I
		x = 0
		y = D
		t = ak
		z = aj
		A = E
		goto d
	}
	tO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	tP = m.Env.PyList_Append(m, aj, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+68)) = ak
	km = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < km {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = km + 1
de:
	*(*int32)(unsafe.Add(a, uint32(aT)+76)) = aq
	kn = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < kn {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = kn + 1
df:
	ko = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ko {
		goto bm
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = kp
	if kp != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bm:
	kq = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < kq {
		goto bn
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = kr
	if kr != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bn:
	tQ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	tR = m.G9
	tS = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[130])))
	if tQ != tR {
		goto dg
	}
	tT = m.Env.PyDict_SetItem(m, E, ks, aT)
	a = m.M
	kt = tT
dh:
	if 0 <= kt {
		goto di
	}
	f = 213
	g = I
	h = aT
	i = D
	j = aj
	k = E
	goto c
dg:
	tU = m.Env.PyObject_SetItem(m, E, ks, aT)
	a = m.M
	kt = tU
	goto dh
di:
	ku = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ku {
		goto bo
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = kv
	if kv != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bo:
	tV = m.G1
	tW = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[160])))
	bi = Fn5304(m, I, tW, D, E, 0)
	a = m.M
	if bi == 0 {
		f = 212
		g = I
		h = 0
		i = D
		j = aj
		k = E
		goto c
	}
	tX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bi)
	a = m.M
	Fn5305(m, aj, bi)
	a = m.M
	kw = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < kw {
		goto bp
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = kx
	if kx != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bp:
	ky = 0
	kz = m.G1
	tY = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[71])))
	tZ = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[160])))
	t0 = m.Env.PyDict_SetItem(m, tY, tZ, bi)
	a = m.M
	if !(ky <= t0) {
		f = 212
		g = I
		h = bi
		i = D
		j = ky
		k = E
		goto c
	}
	kA = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < kA {
		goto bq
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = kB
	if kB != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bq:
	kC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < kC {
		goto br
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = kD
	if kD != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
br:
	kE = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < kE {
		goto bs
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = kF
	if kF != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bs:
	kG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < kG {
		goto bt
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = kH
	if kH != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bt:
	t1 = m.G1
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[145])))
	bY = Fn5298(m, t2)
	a = m.M
	if bY == 0 {
		c = 1
		d = 224
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bY
	kI = 224
	d2 = 0
	ar = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if ar == d2 {
		mZ = kI
		m0 = bY
		m1 = d2
		goto an
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < kJ {
		goto bu
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = kK
	if kK != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
bu:
	kL = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < kL {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = kL + 1
dj:
	F = Fn5299(m, ar)
	a = m.M
	if F != 0 {
		goto cA
	}
	kM = kI
	d3 = ar
	kN = d2
	goto ap
cB:
	d4 = 0
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[164])))
	t3 = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[107])))
	J = Fn5301(m, Y, F, kS, kS, d4, t3, d4)
	a = m.M
	if J == 0 {
		f = 224
		g = ar
		h = 0
		i = Y
		j = d4
		k = F
		goto c
	}
	if F == ar {
		goto dk
	}
	kT = 0
	t4 = m.G1
	t5 = m.Env.PyDict_SetItemString(m, J, t4+88431, ar)
	a = m.M
	if !(kT <= t5) {
		f = 224
		g = ar
		h = J
		i = Y
		j = kT
		k = F
		goto c
	}
dk:
	kU = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < kU {
		goto bv
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = kV
	if kV != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bv:
	aA = m.Env.PyList_New(m, int32(0))
	a = m.M
	if aA == 0 {
		kW = 0
		f = 224
		g = kW
		h = J
		i = Y
		j = kW
		k = F
		goto c
	}
	d5 = 225
	aE = m.Env.PyDict_New(m)
	a = m.M
	if aE == 0 {
		f = d5
		g = aA
		h = J
		i = Y
		j = 0
		k = F
		goto c
	}
	t6 = m.G1
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)+uint32(_consts[146])))
	t8 = m.G5
	t9 = m.Env.PyDict_SetItem(m, aE, t7, t8)
	a = m.M
	if t9 < 0 {
		f = d5
		g = aA
		h = J
		i = Y
		j = aE
		k = F
		goto c
	}
	aF = m.Env.PyDict_New(m)
	a = m.M
	if aF == 0 {
		f = d5
		g = aA
		h = J
		i = Y
		j = aE
		k = F
		goto c
	}
	c7 = 225
	kX = m.G1
	ua = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[147])))
	ub = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[148])))
	uc = m.Env.PyDict_SetItem(m, aF, ua, ub)
	a = m.M
	if uc < 0 {
		L = aF
		N = c7
		O = aA
		P = J
		Q = Y
		R = aE
		S = F
		goto e
	}
	kY = m.G1
	ud = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[146])))
	ue = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[149])))
	uf = m.Env.PyDict_SetItem(m, aF, ud, ue)
	a = m.M
	if uf < 0 {
		L = aF
		N = c7
		O = aA
		P = J
		Q = Y
		R = aE
		S = F
		goto e
	}
	kZ = m.G1
	ug = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[125])))
	uh = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[126])))
	ui = m.Env.PyDict_SetItem(m, aF, ug, uh)
	a = m.M
	if ui < 0 {
		L = aF
		N = c7
		O = aA
		P = J
		Q = Y
		R = aE
		S = F
		goto e
	}
	ck = m.G1
	uj = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[165])))
	uk = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[107])))
	ul = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[71])))
	um = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[166])))
	aU = Fn5303(m, ck+785472, uj, uk, ul, um)
	a = m.M
	if aU == 0 {
		L = aF
		N = c7
		O = aA
		P = J
		Q = Y
		R = aE
		S = F
		goto e
	}
	un = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aU)
	a = m.M
	uo = m.Env.PyList_Append(m, aA, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+68)) = aE
	k0 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < k0 {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = k0 + 1
dl:
	*(*int32)(unsafe.Add(a, uint32(aU)+76)) = aF
	k1 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < k1 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = k1 + 1
dm:
	k2 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < k2 {
		goto bw
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = k3
	if k3 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bw:
	k4 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < k4 {
		goto bx
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = k5
	if k5 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bx:
	up = *(*int32)(unsafe.Add(a, uint32(J)+4))
	uq = m.G9
	ur = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[130])))
	if up != uq {
		goto dn
	}
	us = m.Env.PyDict_SetItem(m, J, k6, aU)
	a = m.M
	k7 = us
do:
	k8 = 0
	if k8 <= k7 {
		goto dp
	}
	l = 225
	n = aA
	o = J
	p = Y
	q = aU
	r = k8
	s = F
	goto b
dn:
	ut = m.Env.PyObject_SetItem(m, J, k6, aU)
	a = m.M
	k7 = ut
	goto do
dp:
	k9 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < k9 {
		goto by
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = la
	if la != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
by:
	lb = 0
	uu = m.G1
	uv = *(*int32)(unsafe.Add(a, uint32(uu)+uint32(_consts[164])))
	bj = Fn5304(m, Y, uv, F, J, lb)
	a = m.M
	if bj == 0 {
		f = 224
		g = aA
		h = J
		i = Y
		j = lb
		k = F
		goto c
	}
	uw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bj)
	a = m.M
	Fn5305(m, aA, bj)
	a = m.M
	lc = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < lc {
		goto bz
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ld
	if ld != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bz:
	le = 0
	lf = m.G1
	ux = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[71])))
	uy = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[164])))
	uz = m.Env.PyDict_SetItem(m, ux, uy, bj)
	a = m.M
	if !(le <= uz) {
		l = 224
		n = 0
		o = J
		p = Y
		q = bj
		r = le
		s = F
		goto b
	}
	lg = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < lg {
		goto bA
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = lh
	if lh != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bA:
	li = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < li {
		goto bB
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = lj
	if lj != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bB:
	lk = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < lk {
		goto bC
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ll
	if ll != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bC:
	lm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < lm {
		goto bD
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ln
	if ln != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bD:
	uA = m.G1
	uB = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[145])))
	bZ = Fn5298(m, uB)
	a = m.M
	if bZ == 0 {
		c = 1
		d = 234
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bZ
	lo = 0
	lp = 234
	al = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if al == 0 {
		eg = lp
		eh = 0
		ei = lo
		ej = bZ
		goto w
	}
	lq = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < lq {
		goto bE
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = lr
	if lr != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
bE:
	ls = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ls {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = ls + 1
dq:
	G = Fn5299(m, al)
	a = m.M
	if G == 0 {
		lt = 0
		f = lp
		g = lt
		h = lt
		i = al
		j = lo
		k = al
		goto c
	}
	lu = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < lu {
		goto bF
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = lv
	if lv != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bF:
	lw = 0
	Z = Fn5302(m, lw, G)
	a = m.M
	if Z == 0 {
		at = 234
		au = lw
		av = G
		aw = al
		ax = 0
		goto f
	}
	d6 = 0
	lx = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[167])))
	uC = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[107])))
	K = Fn5301(m, Z, G, ly, ly, d6, uC, d6)
	a = m.M
	if K == 0 {
		f = 234
		g = 0
		h = G
		i = al
		j = d6
		k = Z
		goto c
	}
	if G == al {
		goto dr
	}
	lz = 0
	uD = m.G1
	uE = m.Env.PyDict_SetItemString(m, K, uD+88431, al)
	a = m.M
	if !(lz <= uE) {
		l = 234
		n = 0
		o = G
		p = al
		q = K
		r = lz
		s = Z
		goto b
	}
dr:
	lA = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < lA {
		goto bG
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = lB
	if lB != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bG:
	d7 = 0
	d8 = 234
	aB = m.Env.PyList_New(m, d7)
	a = m.M
	if aB == 0 {
		lC = 0
		l = d8
		n = lC
		o = G
		p = lC
		q = K
		r = d7
		s = Z
		goto b
	}
	aC = m.Env.PyDict_New(m)
	a = m.M
	if aC == 0 {
		l = 235
		n = 0
		o = G
		p = aB
		q = K
		r = d7
		s = Z
		goto b
	}
	lD = 0
	uF = m.G1
	uG = *(*int32)(unsafe.Add(a, uint32(uF)+uint32(_consts[161])))
	uH = m.G5
	uI = m.Env.PyDict_SetItem(m, aC, uG, uH)
	a = m.M
	if uI < lD {
		ef = lD
		goto C
	}
	d9 = 0
	uJ = m.G1
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)+uint32(_consts[146])))
	uL = m.G5
	uM = m.Env.PyDict_SetItem(m, aC, uK, uL)
	a = m.M
	if uM < d9 {
		ef = d9
		goto C
	}
	as = m.Env.PyDict_New(m)
	a = m.M
	if as == 0 {
		ef = d9
		goto C
	}
	lE = 0
	lF = m.G1
	uN = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[147])))
	uO = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[148])))
	uP = m.Env.PyDict_SetItem(m, as, uN, uO)
	a = m.M
	if lE <= uP {
		goto ds
	}
	u = as
	v = 235
	w = aC
	x = G
	y = aB
	t = K
	z = lE
	A = Z
	goto d
C:
	l = 235
	n = aC
	o = G
	p = aB
	q = K
	r = ef
	s = Z
	goto b
ds:
	lG = 0
	lH = m.G1
	uQ = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[161])))
	uR = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[95])))
	uS = m.Env.PyDict_SetItem(m, as, uQ, uR)
	a = m.M
	if !(lG <= uS) {
		u = as
		v = 235
		w = aC
		x = G
		y = aB
		t = K
		z = lG
		A = Z
		goto d
	}
	lI = 0
	lJ = m.G1
	uT = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[146])))
	uU = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[149])))
	uV = m.Env.PyDict_SetItem(m, as, uT, uU)
	a = m.M
	if !(lI <= uV) {
		u = as
		v = 235
		w = aC
		x = G
		y = aB
		t = K
		z = lI
		A = Z
		goto d
	}
	ea = 0
	lK = m.G1
	uW = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[125])))
	uX = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[126])))
	uY = m.Env.PyDict_SetItem(m, as, uW, uX)
	a = m.M
	if !(ea <= uY) {
		u = as
		v = 235
		w = aC
		x = G
		y = aB
		t = K
		z = ea
		A = Z
		goto d
	}
	cl = m.G1
	uZ = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[168])))
	u0 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[107])))
	u1 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[71])))
	u2 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[169])))
	aV = Fn5303(m, cl+785488, uZ, u0, u1, u2)
	a = m.M
	if aV == 0 {
		u = as
		v = 235
		w = aC
		x = G
		y = aB
		t = K
		z = ea
		A = Z
		goto d
	}
	u3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	u4 = m.Env.PyList_Append(m, aB, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+68)) = aC
	lL = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < lL {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = lL + 1
dt:
	*(*int32)(unsafe.Add(a, uint32(aV)+76)) = as
	lM = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < lM {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = lM + 1
du:
	lN = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < lN {
		goto bH
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = lO
	if lO != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bH:
	lP = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < lP {
		goto bI
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = lQ
	if lQ != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bI:
	u5 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	u6 = m.G9
	u7 = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(u7)+uint32(_consts[130])))
	if u5 != u6 {
		goto dv
	}
	u8 = m.Env.PyDict_SetItem(m, K, lR, aV)
	a = m.M
	lS = u8
dw:
	lT = 0
	if lT <= lS {
		goto dx
	}
	l = 235
	n = lT
	o = G
	p = aB
	q = K
	r = aV
	s = Z
	goto b
dv:
	u9 = m.Env.PyObject_SetItem(m, K, lR, aV)
	a = m.M
	lS = u9
	goto dw
dx:
	lU = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < lU {
		goto bJ
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = lV
	if lV != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bJ:
	lW = 0
	va = m.G1
	vb = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[167])))
	bk = Fn5304(m, Z, vb, G, K, lW)
	a = m.M
	if bk == 0 {
		l = d8
		n = 0
		o = G
		p = aB
		q = K
		r = lW
		s = Z
		goto b
	}
	vc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bk)
	a = m.M
	Fn5305(m, aB, bk)
	a = m.M
	lX = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < lX {
		goto bK
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = lY
	if lY != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bK:
	lZ = 0
	l1 = m.G1
	vd = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[71])))
	ve = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[167])))
	vf = m.Env.PyDict_SetItem(m, vd, ve, bk)
	a = m.M
	if !(lZ <= vf) {
		l = d8
		n = lZ
		o = G
		p = 0
		q = K
		r = bk
		s = Z
		goto b
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < l2 {
		goto bL
	}
	l3 = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = l3
	if l3 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bL:
	l4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < l4 {
		goto bM
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = l5
	if l5 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bM:
	l6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < l6 {
		goto bN
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = l7
	if l7 != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bN:
	l8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < l8 {
		goto bO
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = l9
	if l9 != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bO:
	vg = m.G1
	vh = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[143])))
	b0 = Fn5298(m, vh)
	a = m.M
	if b0 == 0 {
		n2 = 246
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b0
	am = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if am == 0 {
		dd = b0
		de = 246
		goto M
	}
	ma = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < ma {
		goto bP
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = mb
	if mb != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
bP:
	mc = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < mc {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = mc + 1
dy:
	aN = Fn5299(m, am)
	a = m.M
	if aN == 0 {
		eg = 246
		eh = am
		ei = 0
		ej = am
		goto w
	}
	md = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < md {
		goto bQ
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = me
	if me != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bQ:
	mf = 0
	c8 = 246
	bc = Fn5302(m, mf, aN)
	a = m.M
	if bc == 0 {
		eb = 0
		l = c8
		n = eb
		o = mf
		p = eb
		q = aN
		r = eb
		s = am
		goto b
	}
	mg = 0
	ec = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[170])))
	vi = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[107])))
	vj = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[171])))
	bl = Fn5301(m, bc, aN, mh, mh, mg, vi, vj)
	a = m.M
	if bl == 0 {
		mi = 0
		l = c8
		n = mi
		o = bc
		p = mi
		q = aN
		r = mg
		s = am
		goto b
	}
	if aN == am {
		goto dz
	}
	mj = 0
	vk = m.G1
	vl = m.Env.PyDict_SetItemString(m, bl, vk+88431, am)
	a = m.M
	if vl < mj {
		mW = mj
		mX = am
		goto bR
	}
dz:
	mk = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < mk {
		goto bS
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ml
	if ml != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bS:
	mm = 0
	vm = m.G1
	vn = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[170])))
	bD = Fn5304(m, bc, vn, aN, bl, mm)
	a = m.M
	if bD != 0 {
		goto dA
	}
	cm = c8
	cn = mm
	co = bc
	cp = aN
	cq = bl
	goto m
bR:
	l = c8
	n = mW
	o = bc
	p = 0
	q = aN
	r = bl
	s = mX
	goto b
dA:
	vo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bD)
	a = m.M
	mn = 0
	mo = m.G1
	vp = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[71])))
	vq = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[170])))
	vr = m.Env.PyDict_SetItem(m, vp, vq, bD)
	a = m.M
	if vr < mn {
		mW = mn
		mX = bD
		goto bR
	}
	mp = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < mp {
		goto bT
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = mq
	if mq != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
bT:
	mr = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < mr {
		goto bU
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = ms
	if ms != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bU:
	mt = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < mt {
		goto bV
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = mu
	if mu != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bV:
	mv = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < mv {
		goto bW
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = mw
	if mw != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bW:
	vs = m.G61
	vt = *(*int32)(unsafe.Add(a, uint32(vs)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vt
	mx = 1
	an = m.Env.PyTuple_FromArray(m, b+48, mx)
	a = m.M
	if an == 0 {
		c = mx
		d = 252
		goto a
	}
	my = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < my {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = my + 1
dB:
	c9 = 252
	aM = Fn5299(m, an)
	a = m.M
	if aM == 0 {
		mz = 0
		cm = c9
		cn = mz
		co = an
		cp = an
		cq = mz
		goto m
	}
	mA = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < mA {
		goto bX
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = mB
	if mB != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bX:
	mC = 0
	a1 = Fn5302(m, mC, aM)
	a = m.M
	if a1 == 0 {
		cm = c9
		cn = mC
		co = 0
		cp = an
		cq = aM
		goto m
	}
	ed = 0
	ee = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[172])))
	vu = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[107])))
	vv = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[173])))
	bd = Fn5301(m, a1, aM, mD, mD, ed, vu, vv)
	a = m.M
	if bd == ed {
		cm = c9
		cn = ed
		co = a1
		cp = an
		cq = aM
		goto m
	}
	if aM == an {
		goto dC
	}
	mE = 0
	vw = m.G1
	vx = m.Env.PyDict_SetItemString(m, bd, vw+88431, an)
	a = m.M
	if !(mE <= vx) {
		l = c9
		n = mE
		o = a1
		p = 0
		q = an
		r = aM
		s = bd
		goto b
	}
dC:
	mF = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < mF {
		goto bY
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = mG
	if mG != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bY:
	mH = 0
	vy = m.G1
	vz = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[172])))
	bE = Fn5304(m, a1, vz, aM, bd, mH)
	a = m.M
	if bE == 0 {
		f = 252
		g = mH
		h = a1
		i = 0
		j = aM
		k = bd
		goto c
	}
	vA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bE)
	a = m.M
	mI = 0
	mJ = m.G1
	vB = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[71])))
	vC = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[172])))
	vD = m.Env.PyDict_SetItem(m, vB, vC, bE)
	a = m.M
	if !(mI <= vD) {
		l = 252
		n = mI
		o = a1
		p = 0
		q = bE
		r = aM
		s = bd
		goto b
	}
	mK = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < mK {
		goto bZ
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = mL
	if mL != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bZ:
	mM = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < mM {
		goto b0
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = mN
	if mN != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
b0:
	mO = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < mO {
		goto b1
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = mP
	if mP != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
b1:
	mQ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < mQ {
		goto b2
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = mR
	if mR != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
b2:
	b1 = m.Env.PyDict_New(m)
	a = m.M
	if b1 == 0 {
		goto g
	}
	mS = 0
	mT = m.G1
	vE = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[71])))
	vF = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[174])))
	vG = m.Env.PyDict_SetItem(m, vE, vF, b1)
	a = m.M
	if !(mS <= vG) {
		cJ = 1
		cK = mS
		cL = b1
		goto v
	}
	mU = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < mU {
		goto i
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = mV
	if mV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	goto i
b7:
	vO = m.Env.PyErr_Occurred(m)
	a = m.M
	if vO != 0 {
		goto i
	}
	vP = m.G1
	vQ = m.G3
	vR = *(*int32)(unsafe.Add(a, uint32(vQ)))
	m.Env.PyErr_SetString(m, vR, vP+20632)
	a = m.M
	goto i
b9:
	og = 0
	goto ca
}
