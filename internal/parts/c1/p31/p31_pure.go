//go:build !arm64 && !amd64

package p31

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p30"
	"unsafe"
)

func Fn305(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn1145(m *base.Module, l0 int32) int32 {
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
	c = Fn770(m, fn, fo, fp)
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
	Fn778(m, oi+43818, av, oi+2244)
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
	dv = Fn781(m, du)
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
	p = Fn770(m, br, gh, gg)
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
	j = Fn945(m, d, cr, cr)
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
	fE = Fn781(m, dz)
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
	oU = Fn770(m, bp, fN, fO)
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
	dJ = Fn781(m, dH)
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
	pm = Fn1032(m)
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
	gI = 29034
do:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gH + gI
	pn = m.G34
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	pp = m.Env.PyErr_Format(m, po, gH+55203, b+160)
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
	ph = m.Env.PyErr_Format(m, pg, pe+106052, b+128)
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
	gv = 29034
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gu + gv
	pi = m.G34
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	pk = m.Env.PyErr_Format(m, pj, gu+55203, b+144)
	a = m.M
	dM = dL
	goto S
ds:
	gv = 106588
	goto dt
dm:
	pq = m.T0[dQ].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	pr = Fn1035(m, pq, 2)
	a = m.M
	if 0 <= pr {
		goto du
	}
	z = aj
	A = s
	goto d
dn:
	gI = 106588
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
	b0 = Fn770(m, bZ, lI, lG)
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
	Fn744(m, V)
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
	aN = Fn767(m, qr)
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
	aO = Fn777(m, aN, qt, d0)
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
	qu = Fn1023(m, c, aO)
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
	qz = m.Env.PyErr_Format(m, qy, qw+71074, b+16)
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
	he = Fn960(m, pP)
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
	ho = Fn781(m, dU)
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
	I = Fn770(m, bA, hy, hx)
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
	Fn1041(m, aB, b+184, b+188, b+192)
	a = m.M
	qC = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[6])))
	W = Fn767(m, qD)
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
	q = Fn770(m, bB, io, in)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = q
	Fn744(m, d2)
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
	Fn744(m, qX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cC
	qY = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn744(m, qY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cC
	qZ = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn744(m, qZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cC
	q0 = Fn1023(m, c, X)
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
	Fn744(m, aZ)
	a = m.M
	a1 = 0
	Fn744(m, a1)
	a = m.M
	sm = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn744(m, sm)
	a = m.M
	Fn744(m, a0)
	a = m.M
	sn = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn744(m, sn)
	a = m.M
	Fn744(m, a1)
	a = m.M
	so = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn744(m, so)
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
	an = Fn767(m, sq)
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
	Fn1037(m, aB, sY, sZ, s0)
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
	qR = Fn1032(m)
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
	iM = 29034
eu:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = iL + iM
	qS = m.G34
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	qU = m.Env.PyErr_Format(m, qT, iL+55203, b+112)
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
	qM = m.Env.PyErr_Format(m, qL, qJ+106052, b+80)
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
	iz = 29034
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = iy + iz
	qN = m.G34
	qO = *(*int32)(unsafe.Add(a, uint32(qN)))
	qP = m.Env.PyErr_Format(m, qO, iy+55203, b+96)
	a = m.M
	cT = d4
	goto u
ey:
	iz = 106588
	goto ez
es:
	qV = m.T0[d8].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	qW = Fn1035(m, qV, 2)
	a = m.M
	if 0 <= qW {
		goto eA
	}
	aZ = d9
	a0 = t
	goto h
et:
	iM = 106588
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
	Fn744(m, Y)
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
	Fn744(m, 0)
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
	k = Fn945(m, u, cF, cF)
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
	ak = Fn767(m, rA)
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
	Fn744(m, cI)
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
	jn = Fn960(m, ru)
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
	aR = Fn767(m, r6)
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
	aS = Fn777(m, aR, r8, en)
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
	r9 = Fn1023(m, c, aS)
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
	Z = Fn767(m, sb)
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
	sg = m.Env.PyErr_Format(m, sf, sd+71074, b+48)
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
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = jy + 29308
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
	rQ = Fn770(m, aD, cM, cL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = rQ
	rR = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn744(m, rR)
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
	rS = Fn1023(m, cN, bJ)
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
	am = Fn767(m, r2)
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
	bN = Fn770(m, aE, cP, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bN
	Fn744(m, bM)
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
	Fn744(m, 0)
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
	aV = Fn770(m, aF, cR, cQ)
	a = m.M
	Fn744(m, bR)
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
	sl = Fn1023(m, c, aV)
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
	Fn744(m, 0)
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
	Fn744(m, 0)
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
	Fn1037(m, aB, sV, sW, sX)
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
	sv = Fn802(m, bT, aG)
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
	Fn803(m, aB, bT, bS, cU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a4
	if sv == 0 {
		lu = 2735
		goto bF
	}
	et = m.G1
	Fn778(m, et+43818, 2735, et+2244)
	a = m.M
	Fn938(m, aB, b+180, b+204, b+200)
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
	ao = Fn767(m, sA)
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
	Fn744(m, cV)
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
	a5 = Fn770(m, bU, k2, k1)
	a = m.M
	Fn744(m, ex)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = kV + 29308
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
	sQ = Fn1023(m, cW, a5)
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
	aq = Fn767(m, sS)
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
	cZ = Fn770(m, aH, cY, cX)
	a = m.M
	Fn744(m, bX)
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
	eH = Fn781(m, eG)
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
	mb = Fn781(m, eM)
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
	Fn778(m, eY+43818, 2716, eY+2244)
	a = m.M
	Fn938(m, ah, b+196, b+204, b+200)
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
	mI = Fn781(m, eZ)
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
		*(*int32)(unsafe.Add(a, uint32(b))) = mS + 29308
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
	B = Fn770(m, b5, mY, mX)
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
	dd = Fn770(m, b7, np, no)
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
	e3 = Fn781(m, e2)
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
func Fn6801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bB, vL, b, ir, vM, gr, vN, dF, is, it, vO, vP, vQ, iu, aR, iv int32
	var vR, gs, vS, dG, iw, ix, vT, vU, vV, iy, cI, vW, vX, gt, gu, iz int32
	var iA, iB, iC, dH, iD, iE, cJ, iF, c, iG, iH, iI, iJ, iK, iL, gv int32
	var iM, vY, vZ, gw, gx, iN, iO, iP, iQ, cK, bC, iR, iS, v0, bD, iT int32
	var w, iU, iV, iW, iX, iY, iZ, i0, i1, i2, r, i3, v1, gy, v2, dI int32
	var i4, i5, v3, v4, v5, i6, J, i7, v6, gz, v7, dJ, i8, i9, v8, v9 int32
	var wa, ja, aS, jb, wb, gA, wc, dK, jc, jd, wd, we, wf, je, cL, wg int32
	var wh, gB, gC, jf, jg, jh, ji, jj, dL, cM, jk, jl, d, jm, jn, jo int32
	var jp, jq, jr, js, wi, wj, bo, e, jt, ju, wk, jv, wl, jw, wm, wn int32
	var f, wo, jx, wp, jy, wq, wr, g, jz, ws, jA, wt, jB, wu, wv, h int32
	var ww, jC, wx, jD, wy, wz, Q, ej, wA, wB, wC, jE, jF, jG, jH, wD int32
	var gD, ek, jI, i, wE, jJ, wF, jK, wG, wH, bE, jL, wI, jM, jN, wJ int32
	var jO, wK, jP, wL, wM, R, el, gE, jQ, jR, wN, wO, wP, jS, jT, jU int32
	var jV, wQ, gF, em, jW, j, wR, jX, wS, jY, wT, wU, bF, jZ, wV, j0 int32
	var j1, wW, j2, wX, j3, wY, wZ, k, A, w0, j4, w1, j5, w2, w3, l int32
	var w4, j6, w5, j7, w6, w7, p, w8, j8, w9, j9, xa, xb, P, bG, xc int32
	var xd, xe, xf, xg, xh, xi, xj, en, ka, kb, kc, kd, gG, xk, eo, ke int32
	var kf, kg, kh, n, xl, ki, xm, kj, xn, xo, aT, xp, xq, xr, xs, xt int32
	var xu, xv, xw, xx, xy, xz, xA, xB, xC, xD, kk, kl, xE, km, xF, kn int32
	var xG, xH, K, gH, xI, xJ, xK, xL, ko, kp, kq, kr, bH, ks, xM, kt int32
	var xN, ku, xO, xP, bd, dM, gI, s, xQ, kv, xR, kw, xS, xT, v, xU int32
	var kx, xV, ky, xW, xX, x, xY, kz, xZ, kA, x0, x1, y, x2, kB, x3 int32
	var kC, x4, x5, z, x6, kD, x7, kE, x8, x9, B, ya, kF, yb, kG, yc int32
	var yd, C, ye, kH, yf, kI, yg, yh, F, yi, kJ, yj, kK, yk, yl, I int32
	var ym, kL, yn, kM, yo, yp, L, kN, yq, yr, ys, yt, kO, kP, S, kQ int32
	var bI, kR, yu, kS, yv, kT, yw, yx, be, dN, gJ, D, kU, yy, gK, yz int32
	var dO, kV, kW, yA, yB, yC, kX, V, yD, kY, yE, kZ, yF, yG, bp, aU int32
	var yH, k0, yI, k1, yJ, yK, bf, k2, bq, yL, k3, yM, k4, yN, yO, bJ int32
	var br, k5, k6, yP, k7, yQ, k8, yR, yS, cN, bK, k9, la, lb, lc, ld int32
	var le, lf, lg, lh, yT, yU, gL, gM, li, lj, lk, ll, cO, lm, ln, dP int32
	var lo, T, lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, bL, yV, lz, yW int32
	var lA, yX, yY, E, aH, yZ, lB, y0, lC, y1, y2, G, aV, y3, lD, y4 int32
	var lE, y5, y6, U, cP, bg, y7, y8, y9, lF, lG, lH, bs, za, gN, ep int32
	var lI, H, zb, lJ, zc, lK, zd, ze, N, zf, zg, zh, zi, lL, lM, bt int32
	var lN, bM, lO, gO, bu, dQ, gP, aI, lP, zj, bN, lQ, lR, zk, lS, zl int32
	var lT, zm, zn, O, dR, zo, zp, aJ, zq, lU, zr, lV, zs, zt, bv, cQ int32
	var zu, lW, zv, lX, zw, zx, bh, gQ, zy, lY, zz, lZ, zA, zB, bO, eq int32
	var l4, l5, zC, l6, zD, l7, zE, zF, cR, l8, l9, ma, mb, mc, md, zG int32
	var zH, gR, gS, me, mf, mg, mh, gT, mi, dS, mj, aK, mk, ml, mm, mn int32
	var mo, mp, mq, mr, cS, zI, zJ, aL, zK, ms, zL, mt, zM, zN, bw, mu int32
	var zO, mv, zP, mw, zQ, zR, bi, mx, zS, my, zT, mz, zU, zV, bP, er int32
	var mA, mB, zW, mC, zX, mD, zY, zZ, cT, mE, mF, mG, z0, z1, gU, gV int32
	var mH, mI, mJ, mK, gW, mL, dT, mM, bj, mN, mO, mP, mQ, mR, mS, mT int32
	var mU, cU, z2, mV, z3, mW, z4, z5, aW, gX, z6, z7, aX, z8, mX, z9 int32
	var mY, Aa, Ab, bQ, es, Ac, mZ, Ad, m0, Ae, Af, cV, gY, Ag, Ah, gZ int32
	var g0, m1, m2, m3, m4, g1, m5, m6, dU, cW, m7, m8, m9, na, nb, nc int32
	var Ai, Aj, g2, g3, nd, ne, nf, ng, et, nh, ni, cX, Ak, bR, nj, eu int32
	var nk, nl, nm, nn, no, np, nq, nr, ns, nt, nu, nv, nw, nx, ny, nz int32
	var nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ, nK, nL, nM, nN, nO, nP int32
	var nQ, nR, nS, nT, nU, nV, nW, nX, nY, nZ, n0, n1, n2, n3, n4, n5 int32
	var n6, n7, n8, n9, oa, ob, oc, od, oe, of, og, oh, oi, oj, ok, ol int32
	var t, om, on, oo, op, oq, or, os, ot, ou, ov, ow, ox, oy, oz, oA int32
	var oB, oC, oD, oE, oF, oG, oH, oI, oJ, oK, oL, oM, oN, oO, oP, oQ int32
	var oR, oS, oT, Al, Am, bx, An, oU, Ao, oV, Ap, Aq, bk, ev, oW, oX int32
	var Ar, As, g4, g5, oY, oZ, o0, o1, o2, o3, dV, g6, aY, o4, o5, o6 int32
	var o7, At, Au, aM, Av, Aw, bl, o8, g7, o9, Ax, Ay, dW, Az, AA, g8 int32
	var g9, pa, pb, pc, pd, dX, pe, ha, pf, cY, pg, ph, pi, pj, pk, pl int32
	var AB, pm, AC, pn, AD, AE, cZ, AF, AG, hb, hc, po, pp, pq, pr, dY int32
	var hd, ps, pt, bS, pu, pv, pw, px, py, pz, he, AH, pA, AI, pB, AJ int32
	var AK, pC, pD, pE, pF, pG, AL, AM, by, AN, pH, AO, pI, AP, AQ, bm int32
	var ew, pJ, pK, AR, AS, hf, hg, pL, pM, pN, pO, hh, pP, dZ, pQ, ex int32
	var pR, pS, pT, pU, pV, ey, ez, eA, eB, pW, pX, pY, pZ, p0, d0, u int32
	var AT, AU, bz, AV, p1, AW, p2, AX, AY, bn, p3, p4, AZ, A0, hi, hj int32
	var p5, p6, p7, p8, hk, d1, p9, qa, eC, qb, qc, qd, qe, A1, A2, A3 int32
	var A4, A5, A6, c0, hl, A7, A8, A9, Ba, o, Bb, Bc, hm, hn, ho, hp int32
	var hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF int32
	var hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, eD, qf int32
	var qg, qh, qi, qj, qk, ql, qm, hU, qn, hV, qo, qp, qq, qr, qs, qt int32
	var qu, qv, qw, qx, qy, qz, qA, qB, qC, bT, hW, hX, bA, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, hY, qD, hZ, qE, qF, qG int32
	var qH, qI, qJ, qK, qL, qM, qN, qO, qP, qQ, h0, qR, qS, qT, qU, qV int32
	var qW, h1, h2, h3, h4, h5, h6, h7, qX, qY, qZ, q0, q1, q2, q3, q4 int32
	var q5, q6, q7, q8, q9, ra, rb, rc, rd, eE, eF, eG, eH, eI, eJ, eK int32
	var eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, re, rf int32
	var rg, rh, ri, rj, rk, rl, rm, rn, ro, rp, rq, rr, rs, rt, ru, rv int32
	var rw, rx, ry, rz, rA, rB, rC, rD, rE, rF, rG, rH, rI, rJ, rK, rL int32
	var rM, rN, rO, rP, rQ, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, b8, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik int32
	var il, im, in, io, rR, rS, rT, rU, rV, rW, rX, rY, rZ, r0, r1, r2 int32
	var r3, r4, r5, r6, r7, r8, r9, sa, sb, sc, sd, se, sf, sg, sh, si int32
	var sj, sk, sl, sm, sn, so, sp, sq, sr, ss, st, su, sv, sw, sx, sy int32
	var sz, sA, sB, sC, sD, sE, sF, sG, sH, sI, sJ, sK, sL, sM, sN, sO int32
	var sP, sQ, sR, sS, sT, sU, sV, sW, sX, sY, sZ, s0, s1, s2, s3, s4 int32
	var s5, s6, s7, s8, s9, ta, tb, tc, td, te, tf, tg, th, ti, tj, tk int32
	var tl, tm, tn, to, tp, tq, tr, ts, tt, tu, tv, tw, tx, ty, tz, tA int32
	var tB, tC, tD, tE, tF, tG, tH, tI, tJ, tK, tL, tM, tN, tO, tP, tQ int32
	var tR, tS, tT, tU, tV, tW, tX, tY, tZ, t0, t1, t2, t3, t4, t5, t6 int32
	var t7, t8, t9, ua, ub, uc, ud, ue, uf, ug, uh, ui, uj, uk, ul, um int32
	var un, uo, up, uq, ur, us, ut, uu, bc, eZ, e0, e1, e2, e3, e4, e5 int32
	var e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl int32
	var fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, uv, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, uw, ux, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd int32
	var de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt int32
	var du, dv, dw, dx, dy, dz, dA, dB, q, fx, fy, fz, fA, fB, fC, fD int32
	var fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT int32
	var fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, uy int32
	var uz, b9, ca, d2, cb, d3, cc, d4, cd, d5, ce, cf, cg, ch, ci, cj int32
	var ck, cl, cm, cn, co, cp, cq, cr, cs, ct, d6, d7, d8, d9, ea, cu int32
	var cv, cw, cx, cy, cz, cA, uA, uB, uC, uD, uE, uF, uG, uH, uI, uJ int32
	var uK, uL, uM, uN, uO, uP, uQ, uR, uS, uT, uU, uV, uW, uX, uY, uZ int32
	var u0, u1, u2, u3, u4, u5, u6, u7, u8, u9, va, vb, vc, vd, ve, vf int32
	var vg, vh, vi, vj, vk, vl, vm, vn, vo, vp, vq, vr, vs, vt, f9, ga int32
	var gb, gc, gd, ge, gf, gg, gh, vu, vv, eb, ec, ed, ee, ef, eg, eh int32
	var ei, gi, gj, gk, gl, gm, gn, gp, gq, vw, vx, cB, cC, cD, cE, cF int32
	var cG, cH, vy, vz, vA, vB, vC, vD, ip, aN, aO, aP, aQ, vE, iq, dC int32
	var dD, dE, vF, vG, vH, vI, vJ, vK int32
	_ = xD
	bB = 0
	vL = m.G0
	b = vL - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bB
	ir = m.G1
	vM = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[28])))
	gr = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[29])))
	vN = *(*int32)(unsafe.Add(a, uint32(gr)+12))
	dF = m.Env.X_PyDict_GetItem_KnownHash(m, vM, gr, vN)
	a = m.M
	if dF == bB {
		goto cn
	}
	is = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < is {
		aR = dF
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = is + 1
	aR = dF
ai:
	iv = m.G1
	vR = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[28])))
	gs = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[30])))
	vS = *(*int32)(unsafe.Add(a, uint32(gs)+12))
	dG = m.Env.X_PyDict_GetItem_KnownHash(m, vR, gs, vS)
	a = m.M
	if dG == 0 {
		goto co
	}
	iw = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < iw {
		cI = dG
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = iw + 1
	cI = dG
aj:
	vW = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	vX = m.G32
	if vW == vX {
		goto cp
	}
	dH = aR
	iD = b + 20
	iE = -2147483646
	cJ = 0
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cJ
	iF = 0
	c = Fn6211(m, dH, iD, iE, iF)
	a = m.M
	if cJ == iF {
		goto m
	}
	iG = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < iG {
		goto m
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = iH
	if iH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
m:
	iI = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < iI {
		goto ak
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = iJ
	if iJ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
ak:
	iK = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < iK {
		goto al
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = iL
	if iL != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
al:
	if c != 0 {
		goto cr
	}
	gv = 0
	aN = gv
	aO = gv
	aP = gv
	aQ = 1601
a:
	vE = m.G1
	Fn6231(m, vE+61513, aQ, vE+2714)
	a = m.M
	iq = 0
	dC = aN
	dD = aO
	dE = aP
am:
	if dC == 0 {
		goto n
	}
	vF = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < vF {
		goto n
	}
	vG = vF + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = vG
	if vG != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
n:
	if dD == 0 {
		goto o
	}
	vH = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < vH {
		goto o
	}
	vI = vH + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = vI
	if vI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
o:
	if dE == 0 {
		goto p
	}
	vJ = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < vJ {
		goto p
	}
	vK = vJ + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = vK
	if vK != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
p:
	m.G0 = b + 176
	return iq
an:
	ip = 0
	aN = ip
	aO = ip
	aP = ip
	aQ = 1601
	goto a
cn:
	it = m.Env.PyErr_Occurred(m)
	a = m.M
	if it == 0 {
		goto cs
	}
	vO = m.G20
	vP = *(*int32)(unsafe.Add(a, uint32(vO)))
	vQ = m.Env.PyErr_GivenExceptionMatches(m, it, vP)
	a = m.M
	if vQ == 0 {
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cs:
	iu = Fn6234(m, gr)
	a = m.M
	if iu == 0 {
		goto an
	}
	aR = iu
	goto ai
i:
	if cH == 0 {
		goto q
	}
	vy = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < vy {
		goto q
	}
	vz = vy + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = vz
	if vz != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
q:
	if cG == 0 {
		goto r
	}
	vA = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < vA {
		goto r
	}
	vB = vA + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = vB
	if vB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
r:
	if cF == 0 {
		aN = cB
		aO = cC
		aP = cD
		aQ = cE
		goto a
	}
	vC = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < vC {
		aN = cB
		aO = cC
		aP = cD
		aQ = cE
		goto a
	}
	vD = vC + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = vD
	if vD != 0 {
		aN = cB
		aO = cC
		aP = cD
		aQ = cE
		goto a
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
	aN = cB
	aO = cC
	aP = cD
	aQ = cE
	goto a
ao:
	vw = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < vw {
		cB = gi
		cC = gj
		cD = gk
		cE = gl
		cF = gm
		cG = gn
		cH = gp
		goto i
	}
	vx = vw + -1
	*(*int32)(unsafe.Add(a, uint32(gq))) = vx
	if vx != 0 {
		cB = gi
		cC = gj
		cD = gk
		cE = gl
		cF = gm
		cG = gn
		cH = gp
		goto i
	}
	m.Env.X_Py_Dealloc(m, gq)
	a = m.M
	cB = gi
	cC = gj
	cD = gk
	cE = gl
	cF = gm
	cG = gn
	cH = gp
	goto i
j:
	if ei == 0 {
		cB = eb
		cC = ec
		cD = ed
		cE = ee
		cF = ef
		cG = eg
		cH = eh
		goto i
	}
	gi = eb
	gj = ec
	gk = ed
	gl = ee
	gm = ef
	gn = eg
	gp = eh
	gq = ei
	goto ao
ap:
	vu = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < vu {
		eb = f9
		ec = ga
		ed = gb
		ee = gc
		ef = gd
		eg = ge
		eh = gf
		ei = gg
		goto j
	}
	vv = vu + -1
	*(*int32)(unsafe.Add(a, uint32(gh))) = vv
	if vv != 0 {
		eb = f9
		ec = ga
		ed = gb
		ee = gc
		ef = gd
		eg = ge
		eh = gf
		ei = gg
		goto j
	}
	m.Env.X_Py_Dealloc(m, gh)
	a = m.M
	eb = f9
	ec = ga
	ed = gb
	ee = gc
	ef = gd
	eg = ge
	eh = gf
	ei = gg
	goto j
k:
	if b9 == 0 {
		goto s
	}
	uA = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < uA {
		goto s
	}
	uB = uA + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = uB
	if uB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
s:
	if ce == 0 {
		goto t
	}
	uC = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < uC {
		goto t
	}
	uD = uC + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = uD
	if uD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
t:
	if cb == 0 {
		goto u
	}
	uE = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < uE {
		goto u
	}
	uF = uE + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = uF
	if uF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
u:
	if cf == 0 {
		goto v
	}
	uG = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < uG {
		goto v
	}
	uH = uG + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = uH
	if uH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
v:
	if cg == 0 {
		goto w
	}
	uI = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < uI {
		goto w
	}
	uJ = uI + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = uJ
	if uJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
w:
	if ch == 0 {
		goto x
	}
	uK = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < uK {
		goto x
	}
	uL = uK + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = uL
	if uL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
x:
	if cc == 0 {
		goto y
	}
	uM = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < uM {
		goto y
	}
	uN = uM + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = uN
	if uN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
y:
	if cd == 0 {
		goto z
	}
	uO = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < uO {
		goto z
	}
	uP = uO + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = uP
	if uP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
z:
	if ci == 0 {
		goto A
	}
	uQ = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < uQ {
		goto A
	}
	uR = uQ + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = uR
	if uR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
A:
	if cj == 0 {
		goto B
	}
	uS = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < uS {
		goto B
	}
	uT = uS + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = uT
	if uT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
B:
	if ck == 0 {
		goto C
	}
	uU = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < uU {
		goto C
	}
	uV = uU + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = uV
	if uV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
C:
	if cl == 0 {
		goto D
	}
	uW = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < uW {
		goto D
	}
	uX = uW + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = uX
	if uX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
D:
	if cm == 0 {
		goto E
	}
	uY = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < uY {
		goto E
	}
	uZ = uY + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = uZ
	if uZ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
E:
	if cn == 0 {
		goto F
	}
	u0 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < u0 {
		goto F
	}
	u1 = u0 + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = u1
	if u1 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
F:
	if co == 0 {
		goto G
	}
	u2 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < u2 {
		goto G
	}
	u3 = u2 + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = u3
	if u3 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
G:
	if cp == 0 {
		goto H
	}
	u4 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < u4 {
		goto H
	}
	u5 = u4 + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = u5
	if u5 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
H:
	if cq == 0 {
		goto I
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < u6 {
		goto I
	}
	u7 = u6 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = u7
	if u7 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
I:
	if cr == 0 {
		goto J
	}
	u8 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < u8 {
		goto J
	}
	u9 = u8 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = u9
	if u9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
J:
	if cs == 0 {
		goto K
	}
	va = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < va {
		goto K
	}
	vb = va + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = vb
	if vb != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
K:
	if ct == 0 {
		goto L
	}
	vc = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < vc {
		goto L
	}
	vd = vc + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = vd
	if vd != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
L:
	if ca == 0 {
		goto M
	}
	ve = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ve {
		goto M
	}
	vf = ve + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = vf
	if vf != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
M:
	if cA == 0 {
		goto N
	}
	vg = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < vg {
		goto N
	}
	vh = vg + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = vh
	if vh != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
N:
	if cz == 0 {
		goto O
	}
	vi = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < vi {
		goto O
	}
	vj = vi + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = vj
	if vj != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
O:
	if cy == 0 {
		goto P
	}
	vk = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < vk {
		goto P
	}
	vl = vk + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = vl
	if vl != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
P:
	if cx == 0 {
		goto Q
	}
	vm = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < vm {
		goto Q
	}
	vn = vm + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = vn
	if vn != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
Q:
	if cw == 0 {
		goto R
	}
	vo = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < vo {
		goto R
	}
	vp = vo + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = vp
	if vp != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
R:
	if cv == 0 {
		goto S
	}
	vq = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < vq {
		goto S
	}
	vr = vq + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = vr
	if vr != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
S:
	if cu == 0 {
		goto T
	}
	vs = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < vs {
		goto T
	}
	vt = vs + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = vt
	if vt != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
T:
	if ea == 0 {
		eb = d2
		ec = d3
		ed = d4
		ee = d5
		ef = d6
		eg = d7
		eh = d8
		ei = d9
		goto j
	}
	f9 = d2
	ga = d3
	gb = d4
	gc = d5
	gd = d6
	ge = d7
	gf = d8
	gg = d9
	gh = ea
	goto ap
aq:
	uy = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < uy {
		b9 = fx
		ca = fy
		d2 = fA
		cb = fB
		d3 = fC
		cc = fD
		d4 = fE
		cd = fF
		d5 = fG
		ce = fH
		cf = fI
		cg = fJ
		ch = fK
		ci = fL
		cj = fM
		ck = fN
		cl = fO
		cm = fP
		cn = fQ
		co = fR
		cp = fS
		cq = fT
		cr = fU
		cs = fV
		ct = fW
		d6 = fX
		d7 = fY
		d8 = fZ
		d9 = f0
		ea = f1
		cu = f2
		cv = f3
		cw = f4
		cx = f5
		cy = f6
		cz = f7
		cA = f8
		goto k
	}
	uz = uy + -1
	*(*int32)(unsafe.Add(a, uint32(fz))) = uz
	if uz != 0 {
		b9 = fx
		ca = fy
		d2 = fA
		cb = fB
		d3 = fC
		cc = fD
		d4 = fE
		cd = fF
		d5 = fG
		ce = fH
		cf = fI
		cg = fJ
		ch = fK
		ci = fL
		cj = fM
		ck = fN
		cl = fO
		cm = fP
		cn = fQ
		co = fR
		cp = fS
		cq = fT
		cr = fU
		cs = fV
		ct = fW
		d6 = fX
		d7 = fY
		d8 = fZ
		d9 = f0
		ea = f1
		cu = f2
		cv = f3
		cw = f4
		cx = f5
		cy = f6
		cz = f7
		cA = f8
		goto k
	}
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
	b9 = fx
	ca = fy
	d2 = fA
	cb = fB
	d3 = fC
	cc = fD
	d4 = fE
	cd = fF
	d5 = fG
	ce = fH
	cf = fI
	cg = fJ
	ch = fK
	ci = fL
	cj = fM
	ck = fN
	cl = fO
	cm = fP
	cn = fQ
	co = fR
	cp = fS
	cq = fT
	cr = fU
	cs = fV
	ct = fW
	d6 = fX
	d7 = fY
	d8 = fZ
	d9 = f0
	ea = f1
	cu = f2
	cv = f3
	cw = f4
	cx = f5
	cy = f6
	cz = f7
	cA = f8
	goto k
ar:
	q = 0
	fx = q
	fy = q
	fz = aR
	fA = q
	fB = q
	fC = q
	fD = q
	fE = q
	fF = q
	fG = 1601
	fH = q
	fI = q
	fJ = q
	fK = q
	fL = q
	fM = q
	fN = q
	fO = q
	fP = q
	fQ = q
	fR = q
	fS = q
	fT = q
	fU = q
	fV = q
	fW = q
	fX = q
	fY = q
	fZ = q
	f0 = q
	f1 = q
	f2 = q
	f3 = q
	f4 = q
	f5 = q
	f6 = q
	f7 = q
	f8 = q
	goto aq
co:
	ix = m.Env.PyErr_Occurred(m)
	a = m.M
	if ix == 0 {
		goto ct
	}
	vT = m.G20
	vU = *(*int32)(unsafe.Add(a, uint32(vT)))
	vV = m.Env.PyErr_GivenExceptionMatches(m, ix, vU)
	a = m.M
	if vV == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ct:
	iy = Fn6234(m, gs)
	a = m.M
	if iy == 0 {
		goto ar
	}
	cI = iy
	goto aj
cp:
	gt = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	gu = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	iz = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < iz {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(gu))) = iz + 1
cu:
	iA = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < iA {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(gt))) = iA + 1
cv:
	iB = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < iB {
		goto as
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = iC
	if iC != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
as:
	dH = gt
	iD = b + 16
	iE = 3
	cJ = gu
	goto cq
cr:
	iM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iM {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = iM + 1
cw:
	vY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	vZ = m.G32
	if vY == vZ {
		goto cx
	}
	cK = l0
	bC = 0
	iR = -2147483648
	iS = b + 20
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bC
	v0 = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[31])))
	if bD == 0 {
		i1 = cK
		i2 = bC
		goto cz
	}
	iT = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < iT {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = iT + 1
cA:
	w = m.Env.PyObject_Vectorcall(m, cK, iS, iR, bD)
	a = m.M
	if bC == 0 {
		goto U
	}
	iU = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < iU {
		goto U
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = iV
	if iV != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
U:
	iW = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < iW {
		goto at
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = iX
	if iX != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
at:
	iY = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < iY {
		goto au
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = iZ
	if iZ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
au:
	if w != 0 {
		goto cB
	}
	i0 = 0
	i1 = i0
	i2 = i0
cz:
	r = 0
	c1 = i1
	c2 = r
	c3 = i2
	c4 = r
	c5 = r
	c6 = r
	c7 = r
	c8 = r
	c9 = 1602
	da = r
	db = r
	dc = r
	dd = r
	de = r
	df = r
	dg = r
	dh = r
	di = r
	dj = r
	dk = r
	dl = r
	dm = r
	dn = r
	do = r
	dp = r
	dq = r
	dr = r
	ds = r
	dt = r
	du = r
	dv = r
	dw = r
	dx = r
	dy = r
	dz = r
	dA = r
	dB = r
l:
	if c3 == 0 {
		b9 = c1
		ca = c2
		d2 = c
		cb = c4
		d3 = c5
		cc = c6
		d4 = c7
		cd = c8
		d5 = c9
		ce = da
		cf = db
		cg = dc
		ch = dd
		ci = de
		cj = df
		ck = dg
		cl = dh
		cm = di
		cn = dj
		co = dk
		cp = dl
		cq = dm
		cr = dn
		cs = do
		ct = dp
		d6 = dq
		d7 = dr
		d8 = ds
		d9 = dt
		ea = du
		cu = dv
		cv = dw
		cw = dx
		cx = dy
		cy = dz
		cz = dA
		cA = dB
		goto k
	}
	fx = c1
	fy = c2
	fz = c3
	fA = c
	fB = c4
	fC = c5
	fD = c6
	fE = c7
	fF = c8
	fG = c9
	fH = da
	fI = db
	fJ = dc
	fK = dd
	fL = de
	fM = df
	fN = dg
	fO = dh
	fP = di
	fQ = dj
	fR = dk
	fS = dl
	fT = dm
	fU = dn
	fV = do
	fW = dp
	fX = dq
	fY = dr
	fZ = ds
	f0 = dt
	f1 = du
	f2 = dv
	f3 = dw
	f4 = dx
	f5 = dy
	f6 = dz
	f7 = dA
	f8 = dB
	goto aq
cx:
	gw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	gx = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	iN = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < iN {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(gx))) = iN + 1
cC:
	iO = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < iO {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(gw))) = iO + 1
cD:
	iP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iP {
		goto av
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = iQ
	if iQ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
av:
	cK = gw
	bC = gx
	iR = 1
	iS = b + 16
	goto cy
aw:
	aN = c
	aO = w
	aP = 0
	aQ = 1603
	goto a
cB:
	i3 = m.G1
	v1 = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[28])))
	gy = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[32])))
	v2 = *(*int32)(unsafe.Add(a, uint32(gy)+12))
	dI = m.Env.X_PyDict_GetItem_KnownHash(m, v1, gy, v2)
	a = m.M
	if dI == 0 {
		goto cE
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < i4 {
		J = dI
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = i4 + 1
	J = dI
ax:
	i7 = m.G1
	v6 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[28])))
	gz = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[29])))
	v7 = *(*int32)(unsafe.Add(a, uint32(gz)+12))
	dJ = m.Env.X_PyDict_GetItem_KnownHash(m, v6, gz, v7)
	a = m.M
	if dJ == 0 {
		goto cF
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < i8 {
		aS = dJ
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = i8 + 1
	aS = dJ
ay:
	jb = m.G1
	wb = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[28])))
	gA = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[30])))
	wc = *(*int32)(unsafe.Add(a, uint32(gA)+12))
	dK = m.Env.X_PyDict_GetItem_KnownHash(m, wb, gA, wc)
	a = m.M
	if dK == 0 {
		goto cG
	}
	jc = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < jc {
		cL = dK
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = jc + 1
	cL = dK
az:
	wg = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	wh = m.G32
	if wg == wh {
		goto cH
	}
	jj = b + 20
	dL = aS
	cM = 0
	jk = -2147483646
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cM
	jl = 0
	d = Fn6211(m, dL, jj, jk, jl)
	a = m.M
	if cM == jl {
		goto V
	}
	jm = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < jm {
		goto V
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = jn
	if jn != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
V:
	jo = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < jo {
		goto aA
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = jp
	if jp != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
aA:
	jq = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < jq {
		goto aB
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = jr
	if jr != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
aB:
	if d == 0 {
		goto W
	}
	js = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < js {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = js + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	wi = m.G1
	wj = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	bo = 0
	e = m.Env.PyObject_VectorcallMethod(m, wj, b+16, int32(-2147483646), bo)
	a = m.M
	jt = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < jt {
		goto aC
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = ju
	if ju != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
aC:
	if e != 0 {
		goto cK
	}
	qO = d
	qP = bo
	qQ = 1605
cL:
	h0 = 0
	qR = h0
	qS = qO
	qT = h0
	qU = qP
	qV = qQ
	qW = h0
cM:
	h1 = qR
	h2 = qS
	h3 = qT
	h4 = qU
	h5 = qV
	h6 = qW
	h7 = 0
aD:
	qX = h1
	qY = h2
	qZ = h3
	q0 = h4
	q1 = h5
	q2 = h6
	q3 = h7
	q4 = 0
cN:
	q5 = qX
	q6 = qY
	q7 = qZ
	q8 = q0
	q9 = q1
	ra = q2
	rb = q3
	rc = q4
	rd = 0
cO:
	eE = q5
	eF = q6
	eG = q7
	eH = 0
	eI = q8
	eJ = q9
	eK = ra
	eL = rb
	eM = rc
	eN = rd
X:
	eO = eE
	eP = eF
	eQ = eG
	eR = eH
	eS = eI
	eT = 0
	eU = eJ
	eV = eK
	eW = eL
	eX = eM
	eY = eN
Y:
	re = eO
	rf = eP
	rg = eQ
	rh = eR
	ri = eS
	rj = eT
	rk = eU
	rl = eV
	rm = eW
	rn = eX
	ro = eY
	rp = 0
cP:
	rq = re
	rr = rf
	rs = rg
	rt = rh
	ru = ri
	rv = rj
	rw = rk
	rx = rl
	ry = rm
	rz = rn
	rA = ro
	rB = rp
	rC = 0
cQ:
	rD = rq
	rE = rr
	rF = rs
	rG = rt
	rH = ru
	rI = rv
	rJ = rw
	rK = rx
	rL = ry
	rM = rz
	rN = rA
	rO = rB
	rP = rC
	rQ = 0
cR:
	bU = rD
	bV = rE
	bW = rF
	bX = rG
	bY = rH
	bZ = rI
	b0 = rJ
	b1 = rK
	b2 = rL
	b3 = rM
	b4 = rN
	b5 = rO
	b6 = rP
	b7 = rQ
	b8 = 0
e:
	h8 = bU
	h9 = bV
	ia = bW
	ib = bX
	ic = bY
	id = bZ
	ie = b0
	ig = b1
	ih = b2
	ii = b3
	ij = b4
	ik = b5
	il = b6
	im = b7
	in = b8
	io = 0
aE:
	rR = h8
	rS = h9
	rT = ia
	rU = ib
	rV = ic
	rW = id
	rX = ie
	rY = ig
	rZ = ih
	r0 = ii
	r1 = ij
	r2 = ik
	r3 = il
	r4 = im
	r5 = in
	r6 = io
	r7 = 0
cS:
	r8 = rR
	r9 = rS
	sa = rT
	sb = rU
	sc = rV
	sd = rW
	se = rX
	sf = rY
	sg = rZ
	sh = r0
	si = r1
	sj = r2
	sk = r3
	sl = r4
	sm = r5
	sn = r6
	so = r7
	sp = 0
cT:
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
	sH = sp
	sI = 0
cU:
	sJ = sq
	sK = sr
	sL = ss
	sM = st
	sN = su
	sO = sv
	sP = sw
	sQ = sx
	sR = sy
	sS = sz
	sT = sA
	sU = sB
	sV = sC
	sW = sD
	sX = sE
	sY = sF
	sZ = sG
	s0 = sH
	s1 = sI
	s2 = 0
cV:
	s3 = sJ
	s4 = sK
	s5 = sL
	s6 = sM
	s7 = sN
	s8 = sO
	s9 = sP
	ta = sQ
	tb = sR
	tc = sS
	td = sT
	te = sU
	tf = sV
	tg = sW
	th = sX
	ti = sY
	tj = sZ
	tk = s0
	tl = s1
	tm = s2
	tn = 0
cW:
	to = s3
	tp = s4
	tq = s5
	tr = s6
	ts = s7
	tt = s8
	tu = s9
	tv = ta
	tw = tb
	tx = tc
	ty = td
	tz = te
	tA = tf
	tB = tg
	tC = th
	tD = ti
	tE = tj
	tF = tk
	tG = tl
	tH = tm
	tI = tn
	tJ = 0
cX:
	tK = to
	tL = tp
	tM = tq
	tN = tr
	tO = ts
	tP = tt
	tQ = tu
	tR = tv
	tS = tw
	tT = tx
	tU = ty
	tV = tz
	tW = tA
	tX = tB
	tY = tC
	tZ = tD
	t0 = tE
	t1 = tF
	t2 = tG
	t3 = tH
	t4 = tI
	t5 = tJ
	t6 = 0
cY:
	t7 = tK
	t8 = 0
	t9 = tL
	ua = tM
	ub = tN
	uc = tO
	ud = tP
	ue = tQ
	uf = tR
	ug = tS
	uh = tT
	ui = tU
	uj = tV
	uk = tW
	ul = tX
	um = tY
	un = tZ
	uo = t0
	up = t1
	uq = t2
	ur = t3
	us = t4
	ut = t5
	uu = t6
cZ:
	bc = 0
	eZ = t7
	e0 = t8
	e1 = t9
	e2 = ua
	e3 = ub
	e4 = uc
	e5 = ud
	e6 = ue
	e7 = uf
	e8 = ug
	e9 = uh
	fa = ui
	fb = uj
	fc = uk
	fd = ul
	fe = um
	ff = un
	fg = uo
	fh = up
	fi = uq
	fj = ur
	fk = us
	fl = ut
	fm = uu
	fn = bc
	fo = bc
	fp = bc
	fq = bc
	fr = bc
	fs = bc
	ft = bc
	fu = bc
	fv = bc
	fw = bc
Z:
	uv = 0
	W = eZ
	X = e0
	Y = e1
	Z = e2
	aa = e3
	ab = e4
	ac = e5
	ad = e6
	ae = e7
	af = e8
	ag = e9
	ah = fa
	ai = fb
	aj = fc
	ak = fd
	al = fe
	am = ff
	an = fg
	ao = fh
	ap = fi
	aq = fj
	ar = fk
	as = fl
	at = fm
	au = fn
	av = fo
	aw = fp
	ax = fq
	ay = fr
	az = fs
	aA = ft
	aB = fu
	aC = fv
	aD = fw
	aE = uv
	aF = uv
	aG = J
b:
	uw = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < uw {
		c1 = W
		c2 = X
		c3 = Y
		c4 = Z
		c5 = w
		c6 = aa
		c7 = ab
		c8 = ac
		c9 = ad
		da = ae
		db = af
		dc = ag
		dd = ah
		de = ai
		df = aj
		dg = ak
		dh = al
		di = am
		dj = an
		dk = ao
		dl = ap
		dm = aq
		dn = ar
		do = as
		dp = at
		dq = au
		dr = av
		ds = aw
		dt = ax
		du = ay
		dv = az
		dw = aA
		dx = aB
		dy = aC
		dz = aD
		dA = aE
		dB = aF
		goto l
	}
	ux = uw + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ux
	if ux != 0 {
		c1 = W
		c2 = X
		c3 = Y
		c4 = Z
		c5 = w
		c6 = aa
		c7 = ab
		c8 = ac
		c9 = ad
		da = ae
		db = af
		dc = ag
		dd = ah
		de = ai
		df = aj
		dg = ak
		dh = al
		di = am
		dj = an
		dk = ao
		dl = ap
		dm = aq
		dn = ar
		do = as
		dp = at
		dq = au
		dr = av
		ds = aw
		dt = ax
		du = ay
		dv = az
		dw = aA
		dx = aB
		dy = aC
		dz = aD
		dA = aE
		dB = aF
		goto l
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	c1 = W
	c2 = X
	c3 = Y
	c4 = Z
	c5 = w
	c6 = aa
	c7 = ab
	c8 = ac
	c9 = ad
	da = ae
	db = af
	dc = ag
	dd = ah
	de = ai
	df = aj
	dg = ak
	dh = al
	di = am
	dj = an
	dk = ao
	dl = ap
	dm = aq
	dn = ar
	do = as
	dp = at
	dq = au
	dr = av
	ds = aw
	dt = ax
	du = ay
	dv = az
	dw = aA
	dx = aB
	dy = aC
	dz = aD
	dA = aE
	dB = aF
	goto l
cE:
	i5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i5 == 0 {
		goto c0
	}
	v3 = m.G20
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)))
	v5 = m.Env.PyErr_GivenExceptionMatches(m, i5, v4)
	a = m.M
	if v5 == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c0:
	i6 = Fn6234(m, gy)
	a = m.M
	if i6 == 0 {
		goto aw
	}
	J = i6
	goto ax
W:
	qN = 0
	qO = qN
	qP = qN
	qQ = 1604
	goto cL
cF:
	i9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i9 == 0 {
		goto c1
	}
	v8 = m.G20
	v9 = *(*int32)(unsafe.Add(a, uint32(v8)))
	wa = m.Env.PyErr_GivenExceptionMatches(m, i9, v9)
	a = m.M
	if wa == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c1:
	ja = Fn6234(m, gz)
	a = m.M
	if ja == 0 {
		goto W
	}
	aS = ja
	goto ay
aF:
	qM = 0
	qR = qM
	qS = qI
	qT = qJ
	qU = qK
	qV = qL
	qW = qM
	goto cM
aG:
	qH = 0
	qI = qH
	qJ = aS
	qK = qH
	qL = 1604
	goto aF
cG:
	jd = m.Env.PyErr_Occurred(m)
	a = m.M
	if jd == 0 {
		goto c2
	}
	wd = m.G20
	we = *(*int32)(unsafe.Add(a, uint32(wd)))
	wf = m.Env.PyErr_GivenExceptionMatches(m, jd, we)
	a = m.M
	if wf == 0 {
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c2:
	je = Fn6234(m, gA)
	a = m.M
	if je == 0 {
		goto aG
	}
	cL = je
	goto az
cH:
	gB = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	gC = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	jf = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < jf {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(gC))) = jf + 1
c3:
	jg = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < jg {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(gB))) = jg + 1
c4:
	jh = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jh {
		goto aH
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ji
	if ji != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aH:
	jj = b + 16
	dL = gB
	cM = gC
	jk = 3
	goto cI
cK:
	wk = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(wk)+uint32(_consts[34])))
	wl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jw = *(*int32)(unsafe.Add(a, uint32(wl)+72))
	if jw == 0 {
		goto c5
	}
	wm = m.T0[jw].(func(*base.Module, int32, int32) int32)(m, c, jv)
	a = m.M
	f = wm
c6:
	if f != 0 {
		goto c7
	}
	qI = d
	qJ = e
	qK = bo
	qL = 1606
	goto aF
c5:
	wn = m.Env.PyObject_GetAttr(m, c, jv)
	a = m.M
	f = wn
	goto c6
c7:
	wo = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(wo)+uint32(_consts[35])))
	wp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jy = *(*int32)(unsafe.Add(a, uint32(wp)+72))
	if jy == 0 {
		goto c8
	}
	wq = m.T0[jy].(func(*base.Module, int32, int32) int32)(m, c, jx)
	a = m.M
	g = wq
c9:
	if g != 0 {
		goto da
	}
	jz = 0
	h1 = jz
	h2 = d
	h3 = e
	h4 = bo
	h5 = 1608
	h6 = jz
	h7 = f
	goto aD
c8:
	wr = m.Env.PyObject_GetAttr(m, c, jx)
	a = m.M
	g = wr
	goto c9
da:
	ws = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(ws)+uint32(_consts[36])))
	wt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jB = *(*int32)(unsafe.Add(a, uint32(wt)+72))
	if jB == 0 {
		goto db
	}
	wu = m.T0[jB].(func(*base.Module, int32, int32) int32)(m, c, jA)
	a = m.M
	h = wu
dc:
	if h != 0 {
		goto dd
	}
	h1 = 0
	h2 = d
	h3 = e
	h4 = bo
	h5 = 1609
	h6 = g
	h7 = f
	goto aD
db:
	wv = m.Env.PyObject_GetAttr(m, c, jA)
	a = m.M
	h = wv
	goto dc
dd:
	ww = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(ww)+uint32(_consts[37])))
	wx = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	jD = *(*int32)(unsafe.Add(a, uint32(wx)+72))
	if jD == 0 {
		goto de
	}
	wy = m.T0[jD].(func(*base.Module, int32, int32) int32)(m, l2, jC)
	a = m.M
	Q = wy
df:
	ej = 1610
	if Q != 0 {
		goto dg
	}
	qX = 0
	qY = d
	qZ = e
	q0 = bo
	q1 = ej
	q2 = g
	q3 = f
	q4 = h
	goto cN
de:
	wz = m.Env.PyObject_GetAttr(m, l2, jC)
	a = m.M
	Q = wz
	goto df
dg:
	wA = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	wB = m.G11
	if wA != wB {
		goto aI
	}
	wC = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, Q)
	a = m.M
	if wC == 0 {
		goto aI
	}
	jE = *(*int32)(unsafe.Add(a, uint32(Q)))
	if jE <= 1073741823 {
		goto dh
	}
	i = Q
aa:
	wE = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[37])))
	wF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jK = *(*int32)(unsafe.Add(a, uint32(wF)+72))
	if jK == 0 {
		goto di
	}
	wG = m.T0[jK].(func(*base.Module, int32, int32) int32)(m, c, jJ)
	a = m.M
	bE = wG
dj:
	if bE == 0 {
		jQ = bo
		jR = ej
		goto dk
	}
	jL = 0
	wI = m.Env.PyList_Extend(m, i, bE)
	a = m.M
	if wI < jL {
		qE = bE
		qF = jL
		qG = ej
		goto aJ
	}
	jM = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < jM {
		goto aK
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = jN
	if jN != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
aK:
	wJ = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[38])))
	wK = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	jP = *(*int32)(unsafe.Add(a, uint32(wK)+72))
	if jP == 0 {
		goto dl
	}
	wL = m.T0[jP].(func(*base.Module, int32, int32) int32)(m, l2, jO)
	a = m.M
	R = wL
dm:
	el = 1611
	gE = 0
	if R != 0 {
		goto dn
	}
	jQ = gE
	jR = el
dk:
	q5 = 0
	q6 = d
	q7 = e
	q8 = jQ
	q9 = jR
	ra = g
	rb = f
	rc = h
	rd = i
	goto cO
aL:
	if 1073741823 < gD {
		i = ek
		goto aa
	}
	jI = gD + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = jI
	if jI != 0 {
		i = ek
		goto aa
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	i = ek
	goto aa
aI:
	jG = m.Env.PySequence_List(m, Q)
	a = m.M
	if jG != 0 {
		goto do
	}
	jH = 0
	eE = jH
	eF = d
	eG = e
	eH = Q
	eI = bo
	eJ = ej
	eK = g
	eL = f
	eM = h
	eN = jH
	goto X
dh:
	jF = jE + 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = jF
	gD = jF
	ek = Q
	goto aL
do:
	wD = *(*int32)(unsafe.Add(a, uint32(Q)))
	gD = wD
	ek = jG
	goto aL
di:
	wH = m.Env.PyObject_GetAttr(m, c, jJ)
	a = m.M
	bE = wH
	goto dj
aJ:
	eE = 0
	eF = d
	eG = e
	eH = qE
	eI = qF
	eJ = qG
	eK = g
	eL = f
	eM = h
	eN = i
	goto X
dn:
	wN = *(*int32)(unsafe.Add(a, uint32(R)+4))
	wO = m.G11
	if wN != wO {
		goto aM
	}
	wP = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, R)
	a = m.M
	if wP == 0 {
		goto aM
	}
	jS = *(*int32)(unsafe.Add(a, uint32(R)))
	if jS <= 1073741823 {
		goto dp
	}
	j = R
ab:
	wR = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(wR)+uint32(_consts[38])))
	wS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jY = *(*int32)(unsafe.Add(a, uint32(wS)+72))
	if jY == 0 {
		goto dq
	}
	wT = m.T0[jY].(func(*base.Module, int32, int32) int32)(m, c, jX)
	a = m.M
	bF = wT
dr:
	if bF == 0 {
		qE = j
		qF = gE
		qG = el
		goto aJ
	}
	jZ = 0
	wV = m.Env.PyList_Extend(m, j, bF)
	a = m.M
	if jZ <= wV {
		goto ds
	}
	eO = 0
	eP = d
	eQ = e
	eR = j
	eS = jZ
	eT = bF
	eU = el
	eV = g
	eW = f
	eX = h
	eY = i
	goto Y
dl:
	wM = m.Env.PyObject_GetAttr(m, l2, jO)
	a = m.M
	R = wM
	goto dm
aN:
	if 1073741823 < gF {
		j = em
		goto ab
	}
	jW = gF + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = jW
	if jW != 0 {
		j = em
		goto ab
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	j = em
	goto ab
aM:
	jU = m.Env.PySequence_List(m, R)
	a = m.M
	if jU != 0 {
		goto dt
	}
	jV = 0
	eO = jV
	eP = d
	eQ = e
	eR = jV
	eS = gE
	eT = R
	eU = el
	eV = g
	eW = f
	eX = h
	eY = i
	goto Y
dp:
	jT = jS + 1
	*(*int32)(unsafe.Add(a, uint32(R))) = jT
	gF = jT
	em = R
	goto aN
dt:
	wQ = *(*int32)(unsafe.Add(a, uint32(R)))
	gF = wQ
	em = jU
	goto aN
dq:
	wU = m.Env.PyObject_GetAttr(m, c, jX)
	a = m.M
	bF = wU
	goto dr
ds:
	j0 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < j0 {
		goto aO
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = j1
	if j1 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aO:
	wW = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(wW)+uint32(_consts[39])))
	wX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j3 = *(*int32)(unsafe.Add(a, uint32(wX)+72))
	if j3 == 0 {
		goto du
	}
	wY = m.T0[j3].(func(*base.Module, int32, int32) int32)(m, c, j2)
	a = m.M
	k = wY
dv:
	A = 0
	if k != 0 {
		goto dw
	}
	eE = 0
	eF = d
	eG = e
	eH = j
	eI = A
	eJ = 1612
	eK = g
	eL = f
	eM = h
	eN = i
	goto X
du:
	wZ = m.Env.PyObject_GetAttr(m, c, j2)
	a = m.M
	k = wZ
	goto dv
dw:
	w0 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(w0)+uint32(_consts[40])))
	w1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j5 = *(*int32)(unsafe.Add(a, uint32(w1)+72))
	if j5 == 0 {
		goto dx
	}
	w2 = m.T0[j5].(func(*base.Module, int32, int32) int32)(m, c, j4)
	a = m.M
	l = w2
dy:
	if l != 0 {
		goto dz
	}
	eO = 0
	eP = d
	eQ = e
	eR = j
	eS = A
	eT = k
	eU = 1613
	eV = g
	eW = f
	eX = h
	eY = i
	goto Y
dx:
	w3 = m.Env.PyObject_GetAttr(m, c, j4)
	a = m.M
	l = w3
	goto dy
dz:
	w4 = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(w4)+uint32(_consts[41])))
	w5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j7 = *(*int32)(unsafe.Add(a, uint32(w5)+72))
	if j7 == 0 {
		goto dA
	}
	w6 = m.T0[j7].(func(*base.Module, int32, int32) int32)(m, c, j6)
	a = m.M
	p = w6
dB:
	if p != 0 {
		goto dC
	}
	re = 0
	rf = d
	rg = e
	rh = j
	ri = A
	rj = k
	rk = 1614
	rl = g
	rm = f
	rn = h
	ro = i
	rp = l
	goto cP
dA:
	w7 = m.Env.PyObject_GetAttr(m, c, j6)
	a = m.M
	p = w7
	goto dB
dC:
	w8 = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(w8)+uint32(_consts[42])))
	w9 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j9 = *(*int32)(unsafe.Add(a, uint32(w9)+72))
	if j9 == 0 {
		goto dD
	}
	xa = m.T0[j9].(func(*base.Module, int32, int32) int32)(m, l2, j8)
	a = m.M
	P = xa
dE:
	bG = 1615
	if P != 0 {
		goto dF
	}
	rq = 0
	rr = d
	rs = e
	rt = j
	ru = A
	rv = k
	rw = bG
	rx = g
	ry = f
	rz = h
	rA = i
	rB = l
	rC = p
	goto cQ
dD:
	xb = m.Env.PyObject_GetAttr(m, l2, j8)
	a = m.M
	P = xb
	goto dE
dF:
	xc = m.G5
	if P != xc {
		goto dG
	}
	xd = m.G1
	xe = m.G16
	xf = *(*int32)(unsafe.Add(a, uint32(xe)))
	m.Env.PyErr_SetString(m, xf, xd+66830)
	a = m.M
	xg = m.G5
	ka = xg
dH:
	kb = 0
	bU = kb
	bV = d
	bW = e
	bX = j
	bY = A
	bZ = k
	b0 = bG
	b1 = g
	b2 = f
	b3 = h
	b4 = i
	b5 = l
	b6 = p
	b7 = kb
	b8 = ka
	goto e
f:
	xl = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(xl)+uint32(_consts[42])))
	xm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kj = *(*int32)(unsafe.Add(a, uint32(xm)+72))
	if kj == 0 {
		goto dI
	}
	xn = m.T0[kj].(func(*base.Module, int32, int32) int32)(m, c, ki)
	a = m.M
	aT = xn
dJ:
	if aT == 0 {
		hZ = bG
		goto ac
	}
	xp = m.G5
	if aT != xp {
		goto dK
	}
	xq = m.G1
	xr = m.G16
	xs = *(*int32)(unsafe.Add(a, uint32(xr)))
	m.Env.PyErr_SetString(m, xs, xq+66830)
	a = m.M
	xt = m.G5
	bU = 0
	bV = d
	bW = e
	bX = j
	bY = A
	bZ = k
	b0 = bG
	b1 = g
	b2 = f
	b3 = h
	b4 = i
	b5 = l
	b6 = p
	b7 = n
	b8 = xt
	goto e
aP:
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	n = kh
	goto f
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = P
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gG
	xk = m.G9
	eo = Fn6211(m, xk, b+20, -2147483647, gG)
	a = m.M
	if eo != 0 {
		goto dM
	}
	ke = 0
	bU = gG
	bV = d
	bW = e
	bX = j
	bY = ke
	bZ = k
	b0 = bG
	b1 = g
	b2 = f
	b3 = h
	b4 = i
	b5 = l
	b6 = p
	b7 = ke
	b8 = P
	goto e
dN:
	kc = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < kc {
		n = en
		goto f
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = kd
	if kd == 0 {
		kh = en
		goto aP
	}
	n = en
	goto f
dG:
	xh = *(*int32)(unsafe.Add(a, uint32(P)+4))
	xi = m.G9
	if xh != xi {
		goto dL
	}
	xj = *(*int32)(unsafe.Add(a, uint32(P)))
	if xj == 1 {
		n = P
		goto f
	}
	en = m.Env.PyDict_Copy(m, P)
	a = m.M
	if en != 0 {
		goto dN
	}
	ka = P
	goto dH
dM:
	kf = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < kf {
		n = eo
		goto f
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = kg
	if kg != 0 {
		n = eo
		goto f
	}
	kh = eo
	goto aP
dI:
	xo = m.Env.PyObject_GetAttr(m, c, ki)
	a = m.M
	aT = xo
	goto dJ
ac:
	rD = 0
	rE = d
	rF = e
	rG = j
	rH = A
	rI = k
	rJ = hZ
	rK = g
	rL = f
	rM = h
	rN = i
	rO = l
	rP = p
	rQ = n
	goto cR
dK:
	xu = m.Env.PyDict_Update(m, n, aT)
	a = m.M
	if -1 < xu {
		goto dO
	}
	xv = m.G4
	xw = *(*int32)(unsafe.Add(a, uint32(xv)))
	xx = m.Env.PyErr_ExceptionMatches(m, xw)
	a = m.M
	if xx != 0 {
		goto dP
	}
	bU = 0
	bV = d
	bW = e
	bX = j
	bY = A
	bZ = k
	b0 = bG
	b1 = g
	b2 = f
	b3 = h
	b4 = i
	b5 = l
	b6 = p
	b7 = n
	b8 = aT
	goto e
dO:
	kk = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < kk {
		goto aQ
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = kl
	if kl != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aQ:
	xE = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(xE)+uint32(_consts[43])))
	xF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kn = *(*int32)(unsafe.Add(a, uint32(xF)+72))
	if kn == 0 {
		goto dQ
	}
	xG = m.T0[kn].(func(*base.Module, int32, int32) int32)(m, c, km)
	a = m.M
	K = xG
dR:
	gH = 1616
	if K == 0 {
		hZ = gH
		goto ac
	}
	xI = m.G26
	if K == xI {
		goto aR
	}
	xJ = m.G14
	if K == xJ {
		goto aR
	}
	xK = m.G5
	if K != xK {
		goto dS
	}
aR:
	xL = m.G26
	kr = base.B2i32(K == xL)
dT:
	bH = *(*int32)(unsafe.Add(a, uint32(K)))
	if kr != 0 {
		goto dU
	}
	if 1073741823 < bH {
		goto aS
	}
	ks = bH + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ks
	if ks != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aS:
	xM = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(xM)+uint32(_consts[43])))
	xN = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ku = *(*int32)(unsafe.Add(a, uint32(xN)+72))
	if ku == 0 {
		goto dV
	}
	xO = m.T0[ku].(func(*base.Module, int32, int32) int32)(m, l2, kt)
	a = m.M
	bd = xO
dW:
	if bd == 0 {
		hZ = gH
		goto ac
	}
	dM = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < dM {
		s = bd
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = dM + 1
	if dM == 1073741823 {
		s = bd
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = dM
	if dM == 0 {
		gI = bd
		goto aT
	}
	s = bd
g:
	xQ = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(xQ)+uint32(_consts[44])))
	xR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kw = *(*int32)(unsafe.Add(a, uint32(xR)+72))
	if kw == 0 {
		goto dX
	}
	xS = m.T0[kw].(func(*base.Module, int32, int32) int32)(m, c, kv)
	a = m.M
	v = xS
dY:
	if v != 0 {
		goto dZ
	}
	bU = 0
	bV = d
	bW = e
	bX = j
	bY = A
	bZ = k
	b0 = 1617
	b1 = g
	b2 = f
	b3 = h
	b4 = i
	b5 = l
	b6 = p
	b7 = n
	b8 = s
	goto e
dP:
	xy = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	xz = *(*int32)(unsafe.Add(a, uint32(xy)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = xz
	xA = m.G1
	xB = m.G16
	xC = *(*int32)(unsafe.Add(a, uint32(xB)))
	xD = m.Env.PyErr_Format(m, xC, xA+58496, b)
	a = m.M
	bU = 0
	bV = d
	bW = e
	bX = j
	bY = A
	bZ = k
	b0 = bG
	b1 = g
	b2 = f
	b3 = h
	b4 = i
	b5 = l
	b6 = p
	b7 = n
	b8 = aT
	goto e
dQ:
	xH = m.Env.PyObject_GetAttr(m, c, km)
	a = m.M
	K = xH
	goto dR
dS:
	ko = 0
	kp = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	if ko <= kp {
		kr = kp
		goto dT
	}
	kq = 0
	h8 = ko
	h9 = d
	ia = e
	ib = j
	ic = kq
	id = k
	ie = gH
	ig = g
	ih = f
	ii = h
	ij = i
	ik = l
	il = p
	im = n
	in = kq
	io = K
	goto aE
aT:
	m.Env.X_Py_Dealloc(m, gI)
	a = m.M
	s = gI
	goto g
dU:
	if 1073741823 < bH {
		s = K
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bH + 1
	if bH == 1073741823 {
		s = K
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bH
	if bH != 0 {
		s = K
		goto g
	}
	gI = K
	goto aT
dV:
	xP = m.Env.PyObject_GetAttr(m, l2, kt)
	a = m.M
	bd = xP
	goto dW
dX:
	xT = m.Env.PyObject_GetAttr(m, c, kv)
	a = m.M
	v = xT
	goto dY
dZ:
	xU = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(xU)+uint32(_consts[45])))
	xV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ky = *(*int32)(unsafe.Add(a, uint32(xV)+72))
	if ky == 0 {
		goto d0
	}
	xW = m.T0[ky].(func(*base.Module, int32, int32) int32)(m, c, kx)
	a = m.M
	x = xW
d1:
	if x != 0 {
		goto d2
	}
	h8 = 0
	h9 = d
	ia = e
	ib = j
	ic = A
	id = k
	ie = 1618
	ig = g
	ih = f
	ii = h
	ij = i
	ik = l
	il = p
	im = n
	in = s
	io = v
	goto aE
d0:
	xX = m.Env.PyObject_GetAttr(m, c, kx)
	a = m.M
	x = xX
	goto d1
d2:
	xY = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(xY)+uint32(_consts[46])))
	xZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kA = *(*int32)(unsafe.Add(a, uint32(xZ)+72))
	if kA == 0 {
		goto d3
	}
	x0 = m.T0[kA].(func(*base.Module, int32, int32) int32)(m, c, kz)
	a = m.M
	y = x0
d4:
	if y != 0 {
		goto d5
	}
	rR = 0
	rS = d
	rT = e
	rU = j
	rV = A
	rW = k
	rX = 1619
	rY = g
	rZ = f
	r0 = h
	r1 = i
	r2 = l
	r3 = p
	r4 = n
	r5 = s
	r6 = v
	r7 = x
	goto cS
d3:
	x1 = m.Env.PyObject_GetAttr(m, c, kz)
	a = m.M
	y = x1
	goto d4
d5:
	x2 = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[47])))
	x3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kC = *(*int32)(unsafe.Add(a, uint32(x3)+72))
	if kC == 0 {
		goto d6
	}
	x4 = m.T0[kC].(func(*base.Module, int32, int32) int32)(m, c, kB)
	a = m.M
	z = x4
d7:
	if z != 0 {
		goto d8
	}
	r8 = 0
	r9 = d
	sa = e
	sb = j
	sc = A
	sd = k
	se = 1620
	sf = g
	sg = f
	sh = h
	si = i
	sj = l
	sk = p
	sl = n
	sm = s
	sn = v
	so = x
	sp = y
	goto cT
d6:
	x5 = m.Env.PyObject_GetAttr(m, c, kB)
	a = m.M
	z = x5
	goto d7
d8:
	x6 = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[48])))
	x7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kE = *(*int32)(unsafe.Add(a, uint32(x7)+72))
	if kE == 0 {
		goto d9
	}
	x8 = m.T0[kE].(func(*base.Module, int32, int32) int32)(m, c, kD)
	a = m.M
	B = x8
ea:
	if B != 0 {
		goto eb
	}
	sq = 0
	sr = d
	ss = e
	st = j
	su = A
	sv = k
	sw = 1621
	sx = g
	sy = f
	sz = h
	sA = i
	sB = l
	sC = p
	sD = n
	sE = s
	sF = v
	sG = x
	sH = y
	sI = z
	goto cU
d9:
	x9 = m.Env.PyObject_GetAttr(m, c, kD)
	a = m.M
	B = x9
	goto ea
eb:
	ya = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(ya)+uint32(_consts[49])))
	yb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kG = *(*int32)(unsafe.Add(a, uint32(yb)+72))
	if kG == 0 {
		goto ec
	}
	yc = m.T0[kG].(func(*base.Module, int32, int32) int32)(m, c, kF)
	a = m.M
	C = yc
ed:
	if C != 0 {
		goto ee
	}
	sJ = 0
	sK = d
	sL = e
	sM = j
	sN = A
	sO = k
	sP = 1622
	sQ = g
	sR = f
	sS = h
	sT = i
	sU = l
	sV = p
	sW = n
	sX = s
	sY = v
	sZ = x
	s0 = y
	s1 = z
	s2 = B
	goto cV
ec:
	yd = m.Env.PyObject_GetAttr(m, c, kF)
	a = m.M
	C = yd
	goto ed
ee:
	ye = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(ye)+uint32(_consts[50])))
	yf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kI = *(*int32)(unsafe.Add(a, uint32(yf)+72))
	if kI == 0 {
		goto ef
	}
	yg = m.T0[kI].(func(*base.Module, int32, int32) int32)(m, c, kH)
	a = m.M
	F = yg
eg:
	if F != 0 {
		goto eh
	}
	s3 = 0
	s4 = d
	s5 = e
	s6 = j
	s7 = A
	s8 = k
	s9 = 1623
	ta = g
	tb = f
	tc = h
	td = i
	te = l
	tf = p
	tg = n
	th = s
	ti = v
	tj = x
	tk = y
	tl = z
	tm = B
	tn = C
	goto cW
ef:
	yh = m.Env.PyObject_GetAttr(m, c, kH)
	a = m.M
	F = yh
	goto eg
eh:
	yi = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(yi)+uint32(_consts[51])))
	yj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kK = *(*int32)(unsafe.Add(a, uint32(yj)+72))
	if kK == 0 {
		goto ei
	}
	yk = m.T0[kK].(func(*base.Module, int32, int32) int32)(m, c, kJ)
	a = m.M
	I = yk
ej:
	if I != 0 {
		goto ek
	}
	to = 0
	tp = d
	tq = e
	tr = j
	ts = A
	tt = k
	tu = 1624
	tv = g
	tw = f
	tx = h
	ty = i
	tz = l
	tA = p
	tB = n
	tC = s
	tD = v
	tE = x
	tF = y
	tG = z
	tH = B
	tI = C
	tJ = F
	goto cX
ei:
	yl = m.Env.PyObject_GetAttr(m, c, kJ)
	a = m.M
	I = yl
	goto ej
ek:
	ym = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(ym)+uint32(_consts[52])))
	yn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kM = *(*int32)(unsafe.Add(a, uint32(yn)+72))
	if kM == 0 {
		goto el
	}
	yo = m.T0[kM].(func(*base.Module, int32, int32) int32)(m, c, kL)
	a = m.M
	L = yo
em:
	kN = 1625
	if L == 0 {
		qD = kN
		goto en
	}
	yq = m.G26
	if L == yq {
		goto aU
	}
	yr = m.G14
	if L == yr {
		goto aU
	}
	ys = m.G5
	if L != ys {
		goto eo
	}
aU:
	yt = m.G26
	kQ = base.B2i32(L == yt)
ep:
	bI = *(*int32)(unsafe.Add(a, uint32(L)))
	if kQ == 0 {
		goto eq
	}
	if 1073741823 < bI {
		goto aV
	}
	kR = bI + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = kR
	if kR != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aV:
	yu = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(yu)+uint32(_consts[52])))
	yv = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	kT = *(*int32)(unsafe.Add(a, uint32(yv)+72))
	if kT == 0 {
		goto er
	}
	yw = m.T0[kT].(func(*base.Module, int32, int32) int32)(m, l2, kS)
	a = m.M
	be = yw
es:
	if be != 0 {
		goto et
	}
	qD = 1626
en:
	tK = 0
	tL = d
	tM = e
	tN = j
	tO = A
	tP = k
	tQ = qD
	tR = g
	tS = f
	tT = h
	tU = i
	tV = l
	tW = p
	tX = n
	tY = s
	tZ = v
	t0 = x
	t1 = y
	t2 = z
	t3 = B
	t4 = C
	t5 = F
	t6 = I
	goto cY
el:
	yp = m.Env.PyObject_GetAttr(m, c, kL)
	a = m.M
	L = yp
	goto em
eo:
	kO = 0
	kP = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	if kO <= kP {
		kQ = kP
		goto ep
	}
	S = 0
	W = kO
	X = S
	Y = d
	Z = e
	aa = j
	ab = S
	ac = k
	ad = kN
	ae = g
	af = f
	ag = h
	ah = i
	ai = l
	aj = p
	ak = n
	al = s
	am = v
	an = x
	ao = y
	ap = z
	aq = B
	ar = C
	as = F
	at = I
	au = S
	av = S
	aw = S
	ax = S
	ay = S
	az = S
	aA = S
	aB = S
	aC = S
	aD = S
	aE = S
	aF = L
	aG = J
	goto b
d:
	kU = m.G1
	yy = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[28])))
	gK = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[53])))
	yz = *(*int32)(unsafe.Add(a, uint32(gK)+12))
	dO = m.Env.X_PyDict_GetItem_KnownHash(m, yy, gK, yz)
	a = m.M
	if dO == 0 {
		goto eu
	}
	kV = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < kV {
		V = dO
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = kV + 1
	V = dO
aW:
	yD = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(yD)+uint32(_consts[54])))
	yE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kZ = *(*int32)(unsafe.Add(a, uint32(yE)+72))
	if kZ == 0 {
		goto ev
	}
	yF = m.T0[kZ].(func(*base.Module, int32, int32) int32)(m, c, kY)
	a = m.M
	bp = yF
ew:
	if bp != 0 {
		goto ex
	}
	aU = 0
	eZ = aU
	e0 = D
	e1 = d
	e2 = e
	e3 = j
	e4 = A
	e5 = k
	e6 = 1628
	e7 = g
	e8 = f
	e9 = h
	fa = i
	fb = l
	fc = p
	fd = n
	fe = s
	ff = v
	fg = x
	fh = y
	fi = z
	fj = B
	fk = C
	fl = F
	fm = I
	fn = aU
	fo = aU
	fp = aU
	fq = aU
	fr = aU
	fs = aU
	ft = aU
	fu = aU
	fv = aU
	fw = V
	goto Z
aX:
	m.Env.X_Py_Dealloc(m, gJ)
	a = m.M
	D = gJ
	goto d
et:
	dN = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < dN {
		D = be
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = dN + 1
	if dN == 1073741823 {
		D = be
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = dN
	if dN != 0 {
		D = be
		goto d
	}
	gJ = be
	goto aX
eq:
	if 1073741823 < bI {
		D = L
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bI + 1
	if bI == 1073741823 {
		D = L
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bI
	if bI == 0 {
		gJ = L
		goto aX
	}
	D = L
	goto d
er:
	yx = m.Env.PyObject_GetAttr(m, l2, kS)
	a = m.M
	be = yx
	goto es
ad:
	t7 = 0
	t8 = D
	t9 = d
	ua = e
	ub = j
	uc = hY
	ud = k
	ue = 1627
	uf = g
	ug = f
	uh = h
	ui = i
	uj = l
	uk = p
	ul = n
	um = s
	un = v
	uo = x
	up = y
	uq = z
	ur = B
	us = C
	ut = F
	uu = I
	goto cZ
eu:
	kW = m.Env.PyErr_Occurred(m)
	a = m.M
	if kW == 0 {
		goto ey
	}
	yA = m.G20
	yB = *(*int32)(unsafe.Add(a, uint32(yA)))
	yC = m.Env.PyErr_GivenExceptionMatches(m, kW, yB)
	a = m.M
	if yC == 0 {
		hY = A
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ey:
	kX = Fn6234(m, gK)
	a = m.M
	if kX == 0 {
		hY = A
		goto ad
	}
	V = kX
	goto aW
ev:
	yG = m.Env.PyObject_GetAttr(m, c, kY)
	a = m.M
	bp = yG
	goto ew
ex:
	yH = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(yH)+uint32(_consts[55])))
	yI = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	k1 = *(*int32)(unsafe.Add(a, uint32(yI)+72))
	if k1 == 0 {
		goto ez
	}
	yJ = m.T0[k1].(func(*base.Module, int32, int32) int32)(m, l2, k0)
	a = m.M
	bf = yJ
eA:
	k2 = 1629
	if bf != 0 {
		goto eB
	}
	bq = 0
	k9 = bq
	la = k2
	lb = bq
	lc = bq
	ld = bq
	le = bq
	lf = bq
	lg = bq
	lh = bq
eC:
	eZ = k9
	e0 = D
	e1 = d
	e2 = e
	e3 = j
	e4 = A
	e5 = k
	e6 = la
	e7 = g
	e8 = f
	e9 = h
	fa = i
	fb = l
	fc = p
	fd = n
	fe = s
	ff = v
	fg = x
	fh = y
	fi = z
	fj = B
	fk = C
	fl = F
	fm = I
	fn = lb
	fo = lc
	fp = ld
	fq = le
	fr = lf
	fs = lg
	ft = lh
	fu = 0
	fv = bp
	fw = V
	goto Z
ez:
	yK = m.Env.PyObject_GetAttr(m, l2, k0)
	a = m.M
	bf = yK
	goto eA
eD:
	yT = *(*int32)(unsafe.Add(a, uint32(V)+4))
	yU = m.G32
	if yT == yU {
		goto eE
	}
	cO = 0
	lm = -2147483645
	ln = b + 16 | 4
	dP = V
eF:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cO
	lo = 0
	T = Fn6211(m, dP, ln, lm, lo)
	a = m.M
	if cO == lo {
		goto ae
	}
	lp = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < lp {
		goto ae
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = lq
	if lq != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
ae:
	lr = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < lr {
		goto aY
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = ls
	if ls != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aY:
	lt = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < lt {
		goto aZ
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = lu
	if lu != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
aZ:
	lv = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < lv {
		goto a0
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = lw
	if lw != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
a0:
	lx = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < lx {
		goto a1
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = ly
	if ly != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
a1:
	bL = 0
	if T == bL {
		hY = bL
		goto ad
	}
	yV = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(yV)+uint32(_consts[56])))
	yW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lA = *(*int32)(unsafe.Add(a, uint32(yW)+72))
	if lA == 0 {
		goto eG
	}
	yX = m.T0[lA].(func(*base.Module, int32, int32) int32)(m, c, lz)
	a = m.M
	E = yX
eH:
	if E != 0 {
		goto eI
	}
	aH = 0
	aZ = aH
	a0 = bL
	a1 = 1632
	a2 = aH
	a3 = aH
	a4 = aH
	a5 = aH
	a6 = aH
	a7 = aH
	a8 = aH
	a9 = aH
	ba = aH
	bb = aH
c:
	W = aZ
	X = D
	Y = d
	Z = e
	aa = j
	ab = a0
	ac = k
	ad = a1
	ae = g
	af = f
	ag = h
	ah = i
	ai = l
	aj = p
	ak = n
	al = s
	am = v
	an = x
	ao = y
	ap = z
	aq = B
	ar = C
	as = F
	at = I
	au = a2
	av = a3
	aw = a4
	ax = a5
	ay = a6
	az = a7
	aA = a8
	aB = a9
	aC = ba
	aD = bb
	aE = 0
	aF = T
	aG = J
	goto b
eB:
	yL = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(yL)+uint32(_consts[57])))
	yM = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	k4 = *(*int32)(unsafe.Add(a, uint32(yM)+72))
	if k4 == 0 {
		goto eJ
	}
	yN = m.T0[k4].(func(*base.Module, int32, int32) int32)(m, bf, k3)
	a = m.M
	bJ = yN
eK:
	if bJ != 0 {
		goto eL
	}
	br = 0
	eZ = br
	e0 = D
	e1 = d
	e2 = e
	e3 = j
	e4 = A
	e5 = k
	e6 = k2
	e7 = g
	e8 = f
	e9 = h
	fa = i
	fb = l
	fc = p
	fd = n
	fe = s
	ff = v
	fg = x
	fh = y
	fi = z
	fj = B
	fk = C
	fl = F
	fm = I
	fn = br
	fo = br
	fp = br
	fq = br
	fr = br
	fs = br
	ft = br
	fu = bf
	fv = bp
	fw = V
	goto Z
eJ:
	yO = m.Env.PyObject_GetAttr(m, bf, k3)
	a = m.M
	bJ = yO
	goto eK
eL:
	k5 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < k5 {
		goto a2
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = k6
	if k6 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
a2:
	yP = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(yP)+uint32(_consts[57])))
	yQ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	k8 = *(*int32)(unsafe.Add(a, uint32(yQ)+72))
	if k8 == 0 {
		goto eM
	}
	yR = m.T0[k8].(func(*base.Module, int32, int32) int32)(m, l2, k7)
	a = m.M
	cN = yR
eN:
	if cN != 0 {
		goto eD
	}
	bK = 0
	k9 = bK
	la = 1630
	lb = bK
	lc = bK
	ld = bK
	le = bK
	lf = bK
	lg = bK
	lh = bJ
	goto eC
eM:
	yS = m.Env.PyObject_GetAttr(m, l2, k7)
	a = m.M
	cN = yS
	goto eN
eE:
	gL = *(*int32)(unsafe.Add(a, uint32(V)+8))
	gM = *(*int32)(unsafe.Add(a, uint32(V)+12))
	li = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < li {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(gM))) = li + 1
eO:
	lj = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < lj {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(gL))) = lj + 1
eP:
	lk = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < lk {
		goto a3
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ll
	if ll != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a3:
	cO = gM
	lm = 4
	ln = b + 16
	dP = gL
	goto eF
eG:
	yY = m.Env.PyObject_GetAttr(m, c, lz)
	a = m.M
	E = yY
	goto eH
eI:
	yZ = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(yZ)+uint32(_consts[58])))
	y0 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	lC = *(*int32)(unsafe.Add(a, uint32(y0)+72))
	if lC == 0 {
		goto eQ
	}
	y1 = m.T0[lC].(func(*base.Module, int32, int32) int32)(m, l2, lB)
	a = m.M
	G = y1
eR:
	if G != 0 {
		goto eS
	}
	aV = 0
	aZ = aV
	a0 = bL
	a1 = 1633
	a2 = aV
	a3 = aV
	a4 = aV
	a5 = aV
	a6 = aV
	a7 = aV
	a8 = aV
	a9 = aV
	ba = aV
	bb = E
	goto c
eQ:
	y2 = m.Env.PyObject_GetAttr(m, l2, lB)
	a = m.M
	G = y2
	goto eR
eS:
	y3 = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(y3)+uint32(_consts[59])))
	y4 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	lE = *(*int32)(unsafe.Add(a, uint32(y4)+72))
	if lE == 0 {
		goto eT
	}
	y5 = m.T0[lE].(func(*base.Module, int32, int32) int32)(m, l2, lD)
	a = m.M
	U = y5
eU:
	cP = 1634
	if U != 0 {
		goto eV
	}
	bg = 0
	aZ = bg
	a0 = bL
	a1 = cP
	a2 = bg
	a3 = bg
	a4 = bg
	a5 = bg
	a6 = bg
	a7 = bg
	a8 = bg
	a9 = G
	ba = bg
	bb = E
	goto c
eT:
	y6 = m.Env.PyObject_GetAttr(m, l2, lD)
	a = m.M
	U = y6
	goto eU
eV:
	y7 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	y8 = m.G11
	if y7 != y8 {
		goto a4
	}
	y9 = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, U)
	a = m.M
	if y9 == 0 {
		goto a4
	}
	lF = *(*int32)(unsafe.Add(a, uint32(U)))
	if lF <= 1073741823 {
		goto eW
	}
	H = U
af:
	zb = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(zb)+uint32(_consts[59])))
	zc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lK = *(*int32)(unsafe.Add(a, uint32(zc)+72))
	if lK == 0 {
		goto eX
	}
	zd = m.T0[lK].(func(*base.Module, int32, int32) int32)(m, c, lJ)
	a = m.M
	N = zd
eY:
	if N == 0 {
		hW = bL
		hX = cP
		goto ag
	}
	zf = m.G26
	if N == zf {
		goto a5
	}
	zg = m.G14
	if N == zg {
		goto a5
	}
	zh = m.G5
	if N != zh {
		goto eZ
	}
a5:
	zi = m.G26
	lN = base.B2i32(N == zi)
e0:
	bM = *(*int32)(unsafe.Add(a, uint32(N)))
	if lN != 0 {
		goto e1
	}
	if 1073741823 < bM {
		goto a6
	}
	lO = bM + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = lO
	if lO != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
a6:
	gO = 0
	bu = m.Env.PyList_New(m, gO)
	a = m.M
	if bu == gO {
		hW = gO
		hX = cP
		goto ag
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dQ {
		aI = bu
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dQ + 1
	if dQ == 1073741823 {
		aI = bu
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dQ
	if dQ == 0 {
		gP = bu
		goto a7
	}
	aI = bu
h:
	lP = 0
	zj = m.Env.PyList_Extend(m, H, aI)
	a = m.M
	if lP <= zj {
		goto e2
	}
	bN = 0
	aZ = bN
	a0 = lP
	a1 = cP
	a2 = bN
	a3 = bN
	a4 = bN
	a5 = bN
	a6 = bN
	a7 = bN
	a8 = H
	a9 = G
	ba = aI
	bb = E
	goto c
a8:
	if 1073741823 < gN {
		H = ep
		goto af
	}
	lI = gN + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = lI
	if lI != 0 {
		H = ep
		goto af
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	H = ep
	goto af
a4:
	lH = m.Env.PySequence_List(m, U)
	a = m.M
	if lH != 0 {
		goto e3
	}
	bs = 0
	aZ = bs
	a0 = bL
	a1 = cP
	a2 = bs
	a3 = bs
	a4 = bs
	a5 = bs
	a6 = bs
	a7 = bs
	a8 = bs
	a9 = G
	ba = U
	bb = E
	goto c
eW:
	lG = lF + 1
	*(*int32)(unsafe.Add(a, uint32(U))) = lG
	gN = lG
	ep = U
	goto a8
e3:
	za = *(*int32)(unsafe.Add(a, uint32(U)))
	gN = za
	ep = lH
	goto a8
eX:
	ze = m.Env.PyObject_GetAttr(m, c, lJ)
	a = m.M
	N = ze
	goto eY
ag:
	bA = 0
	aZ = bA
	a0 = hW
	a1 = hX
	a2 = bA
	a3 = bA
	a4 = bA
	a5 = bA
	a6 = bA
	a7 = bA
	a8 = H
	a9 = G
	ba = bA
	bb = E
	goto c
eZ:
	lL = 0
	lM = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	if lL <= lM {
		lN = lM
		goto e0
	}
	bt = 0
	W = bt
	X = D
	Y = d
	Z = e
	aa = j
	ab = lL
	ac = k
	ad = cP
	ae = g
	af = f
	ag = h
	ah = i
	ai = l
	aj = p
	ak = n
	al = s
	am = v
	an = x
	ao = y
	ap = z
	aq = B
	ar = C
	as = F
	at = I
	au = bt
	av = bt
	aw = bt
	ax = bt
	ay = bt
	az = bt
	aA = H
	aB = G
	aC = bt
	aD = E
	aE = N
	aF = T
	aG = J
	goto b
a7:
	m.Env.X_Py_Dealloc(m, gP)
	a = m.M
	aI = gP
	goto h
e1:
	if 1073741823 < bM {
		aI = N
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bM + 1
	if bM == 1073741823 {
		aI = N
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bM
	if bM != 0 {
		aI = N
		goto h
	}
	gP = N
	goto a7
e2:
	lQ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < lQ {
		goto a9
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = lR
	if lR != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
a9:
	zk = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(zk)+uint32(_consts[60])))
	zl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lT = *(*int32)(unsafe.Add(a, uint32(zl)+72))
	if lT == 0 {
		goto e4
	}
	zm = m.T0[lT].(func(*base.Module, int32, int32) int32)(m, c, lS)
	a = m.M
	O = zm
e5:
	dR = 0
	if O != 0 {
		goto e6
	}
	hW = dR
	hX = 1635
	goto ag
e4:
	zn = m.Env.PyObject_GetAttr(m, c, lS)
	a = m.M
	O = zn
	goto e5
e6:
	zo = m.G1
	zp = *(*int32)(unsafe.Add(a, uint32(zo)+uint32(_consts[53])))
	aJ = Fn6204(m, zp)
	a = m.M
	if aJ == 0 {
		qC = dR
		goto ba
	}
	zq = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[61])))
	zr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lV = *(*int32)(unsafe.Add(a, uint32(zr)+72))
	if lV == 0 {
		goto e7
	}
	zs = m.T0[lV].(func(*base.Module, int32, int32) int32)(m, c, lU)
	a = m.M
	bv = zs
e8:
	if bv != 0 {
		goto e9
	}
	cQ = 0
	aZ = cQ
	a0 = dR
	a1 = 1637
	a2 = cQ
	a3 = cQ
	a4 = cQ
	a5 = cQ
	a6 = aJ
	a7 = cQ
	a8 = H
	a9 = G
	ba = O
	bb = E
	goto c
ba:
	bT = 0
	aZ = bT
	a0 = qC
	a1 = 1636
	a2 = bT
	a3 = bT
	a4 = bT
	a5 = bT
	a6 = bT
	a7 = bT
	a8 = H
	a9 = G
	ba = O
	bb = E
	goto c
e7:
	zt = m.Env.PyObject_GetAttr(m, c, lU)
	a = m.M
	bv = zt
	goto e8
e9:
	zu = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(zu)+uint32(_consts[55])))
	zv = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	lX = *(*int32)(unsafe.Add(a, uint32(zv)+72))
	if lX == 0 {
		goto fa
	}
	zw = m.T0[lX].(func(*base.Module, int32, int32) int32)(m, l2, lW)
	a = m.M
	bh = zw
fb:
	if bh != 0 {
		goto fc
	}
	gQ = 0
	l9 = gQ
	ma = 1638
	mb = gQ
	mc = gQ
fd:
	md = 0
	aZ = l9
	a0 = dR
	a1 = ma
	a2 = mb
	a3 = mc
	a4 = md
	a5 = bv
	a6 = aJ
	a7 = md
	a8 = H
	a9 = G
	ba = O
	bb = E
	goto c
fa:
	zx = m.Env.PyObject_GetAttr(m, l2, lW)
	a = m.M
	bh = zx
	goto fb
fe:
	zG = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	zH = m.G32
	if zG == zH {
		goto ff
	}
	gT = 0
	mi = b + 16 | 4
	dS = aJ
	mj = -2147483645
fg:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gT
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bv
	aK = Fn6211(m, dS, mi, mj, 0)
	a = m.M
	Fn6136(m, gT)
	a = m.M
	mk = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < mk {
		goto bb
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = ml
	if ml != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bb:
	mm = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < mm {
		goto bc
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = mn
	if mn != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
bc:
	mo = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < mo {
		goto bd
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = mp
	if mp != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
bd:
	mq = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < mq {
		goto be
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = mr
	if mr != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
be:
	cS = 0
	if aK == cS {
		qC = cS
		goto ba
	}
	zI = m.G1
	zJ = *(*int32)(unsafe.Add(a, uint32(zI)+uint32(_consts[53])))
	aL = Fn6204(m, zJ)
	a = m.M
	if aL == 0 {
		qn = cS
		goto bf
	}
	zK = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(zK)+uint32(_consts[62])))
	zL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mt = *(*int32)(unsafe.Add(a, uint32(zL)+72))
	if mt == 0 {
		goto fh
	}
	zM = m.T0[mt].(func(*base.Module, int32, int32) int32)(m, c, ms)
	a = m.M
	bw = zM
fi:
	if bw != 0 {
		goto fj
	}
	mu = 0
	qo = mu
	qp = cS
	qq = 1642
	qr = mu
	qs = aL
fk:
	qt = 0
	qu = qo
	qv = qp
	qw = qq
	qx = qr
	qy = qs
	qz = qt
	qA = qt
fl:
	qB = 0
	W = qu
	X = D
	Y = d
	Z = e
	aa = j
	ab = qv
	ac = k
	ad = qw
	ae = g
	af = f
	ag = h
	ah = i
	ai = l
	aj = p
	ak = n
	al = s
	am = v
	an = x
	ao = y
	ap = z
	aq = B
	ar = C
	as = F
	at = I
	au = qx
	av = qy
	aw = qz
	ax = qA
	ay = qB
	az = qB
	aA = H
	aB = G
	aC = O
	aD = E
	aE = aK
	aF = T
	aG = J
	goto b
fc:
	zy = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(zy)+uint32(_consts[61])))
	zz = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	lZ = *(*int32)(unsafe.Add(a, uint32(zz)+72))
	if lZ == 0 {
		goto fm
	}
	zA = m.T0[lZ].(func(*base.Module, int32, int32) int32)(m, bh, lY)
	a = m.M
	bO = zA
fn:
	if bO != 0 {
		goto fo
	}
	eq = 0
	aZ = eq
	a0 = dR
	a1 = 1638
	a2 = eq
	a3 = eq
	a4 = bh
	a5 = bv
	a6 = aJ
	a7 = eq
	a8 = H
	a9 = G
	ba = O
	bb = E
	goto c
fm:
	zB = m.Env.PyObject_GetAttr(m, bh, lY)
	a = m.M
	bO = zB
	goto fn
fo:
	l4 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < l4 {
		goto bg
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = l5
	if l5 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bg:
	zC = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(zC)+uint32(_consts[61])))
	zD = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	l7 = *(*int32)(unsafe.Add(a, uint32(zD)+72))
	if l7 == 0 {
		goto fp
	}
	zE = m.T0[l7].(func(*base.Module, int32, int32) int32)(m, l2, l6)
	a = m.M
	cR = zE
fq:
	if cR != 0 {
		goto fe
	}
	l8 = 0
	l9 = l8
	ma = 1639
	mb = l8
	mc = bO
	goto fd
fp:
	zF = m.Env.PyObject_GetAttr(m, l2, l6)
	a = m.M
	cR = zF
	goto fq
ff:
	gR = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	gS = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	me = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < me {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(gS))) = me + 1
fr:
	mf = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < mf {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(gR))) = mf + 1
fs:
	mg = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < mg {
		goto bh
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = mh
	if mh != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bh:
	gT = gS
	mi = b + 16
	dS = gR
	mj = 4
	goto fg
bf:
	hV = 0
	qo = hV
	qp = qn
	qq = 1641
	qr = hV
	qs = hV
	goto fk
fh:
	zN = m.Env.PyObject_GetAttr(m, c, ms)
	a = m.M
	bw = zN
	goto fi
fj:
	zO = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[55])))
	zP = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	mw = *(*int32)(unsafe.Add(a, uint32(zP)+72))
	if mw == 0 {
		goto ft
	}
	zQ = m.T0[mw].(func(*base.Module, int32, int32) int32)(m, l2, mv)
	a = m.M
	bi = zQ
fu:
	if bi != 0 {
		goto fv
	}
	mx = 0
	mE = mx
	mF = 1643
	mG = mx
fw:
	qu = mE
	qv = cS
	qw = mF
	qx = mG
	qy = aL
	qz = 0
	qA = bw
	goto fl
ft:
	zR = m.Env.PyObject_GetAttr(m, l2, mv)
	a = m.M
	bi = zR
	goto fu
fx:
	z0 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	z1 = m.G32
	if z0 == z1 {
		goto fy
	}
	gW = 0
	mL = b + 16 | 4
	dT = aL
	mM = -2147483645
fz:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gW
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bw
	bj = Fn6211(m, dT, mL, mM, 0)
	a = m.M
	Fn6136(m, gW)
	a = m.M
	mN = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < mN {
		goto bi
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = mO
	if mO != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bi:
	mP = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < mP {
		goto bj
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = mQ
	if mQ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
bj:
	mR = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < mR {
		goto bk
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = mS
	if mS != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
bk:
	mT = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < mT {
		goto bl
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = mU
	if mU != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
bl:
	cU = 0
	if bj == cU {
		qn = cU
		goto bf
	}
	z2 = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(z2)+uint32(_consts[63])))
	z3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mW = *(*int32)(unsafe.Add(a, uint32(z3)+72))
	if mW == 0 {
		goto fA
	}
	z4 = m.T0[mW].(func(*base.Module, int32, int32) int32)(m, c, mV)
	a = m.M
	aW = z4
fB:
	if aW != 0 {
		goto fC
	}
	gX = 0
	qi = gX
	qj = cU
	qk = 1646
	ql = gX
	qm = gX
fD:
	hU = 0
	W = qi
	X = D
	Y = d
	Z = e
	aa = j
	ab = qj
	ac = k
	ad = qk
	ae = g
	af = f
	ag = h
	ah = i
	ai = l
	aj = p
	ak = n
	al = s
	am = v
	an = x
	ao = y
	ap = z
	aq = B
	ar = C
	as = F
	at = I
	au = ql
	av = qm
	aw = hU
	ax = hU
	ay = bj
	az = hU
	aA = H
	aB = G
	aC = O
	aD = E
	aE = aK
	aF = T
	aG = J
	goto b
fv:
	zS = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(zS)+uint32(_consts[62])))
	zT = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	mz = *(*int32)(unsafe.Add(a, uint32(zT)+72))
	if mz == 0 {
		goto fE
	}
	zU = m.T0[mz].(func(*base.Module, int32, int32) int32)(m, bi, my)
	a = m.M
	bP = zU
fF:
	if bP != 0 {
		goto fG
	}
	er = 0
	W = er
	X = D
	Y = d
	Z = e
	aa = j
	ab = cS
	ac = k
	ad = 1643
	ae = g
	af = f
	ag = h
	ah = i
	ai = l
	aj = p
	ak = n
	al = s
	am = v
	an = x
	ao = y
	ap = z
	aq = B
	ar = C
	as = F
	at = I
	au = er
	av = aL
	aw = er
	ax = bw
	ay = er
	az = bi
	aA = H
	aB = G
	aC = O
	aD = E
	aE = aK
	aF = T
	aG = J
	goto b
fE:
	zV = m.Env.PyObject_GetAttr(m, bi, my)
	a = m.M
	bP = zV
	goto fF
fG:
	mA = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < mA {
		goto bm
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = mB
	if mB != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bm:
	zW = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(zW)+uint32(_consts[62])))
	zX = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	mD = *(*int32)(unsafe.Add(a, uint32(zX)+72))
	if mD == 0 {
		goto fH
	}
	zY = m.T0[mD].(func(*base.Module, int32, int32) int32)(m, l2, mC)
	a = m.M
	cT = zY
fI:
	if cT != 0 {
		goto fx
	}
	mE = 0
	mF = 1644
	mG = bP
	goto fw
fH:
	zZ = m.Env.PyObject_GetAttr(m, l2, mC)
	a = m.M
	cT = zZ
	goto fI
fy:
	gU = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	gV = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	mH = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < mH {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(gV))) = mH + 1
fJ:
	mI = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < mI {
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(gU))) = mI + 1
fK:
	mJ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < mJ {
		goto bn
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = mK
	if mK != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bn:
	gW = gV
	mL = b + 16
	dT = gU
	mM = 4
	goto fz
fA:
	z5 = m.Env.PyObject_GetAttr(m, c, mV)
	a = m.M
	aW = z5
	goto fB
fC:
	z6 = m.G1
	z7 = *(*int32)(unsafe.Add(a, uint32(z6)+uint32(_consts[64])))
	aX = Fn6204(m, z7)
	a = m.M
	if aX == 0 {
		qg = cU
		goto bo
	}
	z8 = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(z8)+uint32(_consts[65])))
	z9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mY = *(*int32)(unsafe.Add(a, uint32(z9)+72))
	if mY == 0 {
		goto fL
	}
	Aa = m.T0[mY].(func(*base.Module, int32, int32) int32)(m, c, mX)
	a = m.M
	bQ = Aa
fM:
	if bQ != 0 {
		goto fN
	}
	es = 0
	W = es
	X = D
	Y = d
	Z = e
	aa = j
	ab = cU
	ac = k
	ad = 1648
	ae = g
	af = f
	ag = h
	ah = i
	ai = l
	aj = p
	ak = n
	al = s
	am = v
	an = x
	ao = y
	ap = z
	aq = B
	ar = C
	as = F
	at = I
	au = es
	av = aW
	aw = es
	ax = aX
	ay = bj
	az = es
	aA = H
	aB = G
	aC = O
	aD = E
	aE = aK
	aF = T
	aG = J
	goto b
bo:
	qh = 0
	qi = qh
	qj = qg
	qk = 1647
	ql = qh
	qm = aW
	goto fD
fL:
	Ab = m.Env.PyObject_GetAttr(m, c, mX)
	a = m.M
	bQ = Ab
	goto fM
fN:
	Ac = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(Ac)+uint32(_consts[65])))
	Ad = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	m0 = *(*int32)(unsafe.Add(a, uint32(Ad)+72))
	if m0 == 0 {
		goto fO
	}
	Ae = m.T0[m0].(func(*base.Module, int32, int32) int32)(m, l2, mZ)
	a = m.M
	cV = Ae
fP:
	if cV != 0 {
		goto fQ
	}
	gY = 0
	W = gY
	X = D
	Y = d
	Z = e
	aa = j
	ab = cU
	ac = k
	ad = 1648
	ae = g
	af = f
	ag = h
	ah = i
	ai = l
	aj = p
	ak = n
	al = s
	am = v
	an = x
	ao = y
	ap = z
	aq = B
	ar = C
	as = F
	at = I
	au = gY
	av = aW
	aw = bQ
	ax = aX
	ay = bj
	az = gY
	aA = H
	aB = G
	aC = O
	aD = E
	aE = aK
	aF = T
	aG = J
	goto b
fO:
	Af = m.Env.PyObject_GetAttr(m, l2, mZ)
	a = m.M
	cV = Af
	goto fP
fQ:
	Ag = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	Ah = m.G32
	if Ag == Ah {
		goto fR
	}
	g1 = 0
	m5 = b + 20
	m6 = -2147483646
	dU = aX
fS:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bQ
	cW = Fn6211(m, dU, m5, m6, 0)
	a = m.M
	Fn6136(m, g1)
	a = m.M
	m7 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < m7 {
		goto bp
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = m8
	if m8 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
bp:
	m9 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < m9 {
		goto bq
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = na
	if na != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
bq:
	nb = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < nb {
		goto br
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = nc
	if nc != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
br:
	if cW != 0 {
		goto fT
	}
	qg = 0
	goto bo
fR:
	gZ = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	g0 = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	m1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < m1 {
		goto fU
	}
	*(*int32)(unsafe.Add(a, uint32(g0))) = m1 + 1
fU:
	m2 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < m2 {
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(gZ))) = m2 + 1
fV:
	m3 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < m3 {
		goto bs
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = m4
	if m4 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bs:
	g1 = g0
	m5 = b + 16
	m6 = 3
	dU = gZ
	goto fS
fT:
	Ai = *(*int32)(unsafe.Add(a, uint32(J)+4))
	Aj = m.G32
	if Ai == Aj {
		goto fW
	}
	et = 0
	nh = b + 16 | 4
	ni = -2147483645
	cX = J
fX:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = et
	Ak = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(Ak)+uint32(_consts[66])))
	if bR != 0 {
		goto fY
	}
	om = et
	on = D
	oo = d
	op = e
	oq = j
	or = k
	os = g
	ot = f
	ou = h
	ov = i
	ow = l
	ox = p
	oy = n
	oz = s
	oA = v
	oB = x
	oC = y
	oD = z
	oE = B
	oF = C
	oG = F
	oH = I
	oI = aW
	oJ = bj
	oK = cW
	oL = H
	oM = G
	oN = O
	oO = E
	oP = aK
	oQ = T
	oR = cX
fZ:
	hm = om
	hn = on
	ho = oo
	hp = op
	hq = oq
	hr = 0
	hs = or
	ht = 1603
	hu = os
	hv = ot
	hw = ou
	hx = ov
	hy = ow
	hz = ox
	hA = oy
	hB = oz
	hC = oA
	hD = oB
	hE = oC
	hF = oD
	hG = oE
	hH = oF
	hI = oG
	hJ = oH
	hK = oI
	hL = oJ
	hM = oK
	hN = oL
	hO = oM
	hP = oN
	hQ = oO
	hR = oP
	hS = oQ
	hT = oR
f0:
	eD = 0
	if hT != 0 {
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
		ah = hx
		ai = hy
		aj = hz
		ak = hA
		al = hB
		am = hC
		an = hD
		ao = hE
		ap = hF
		aq = hG
		ar = hH
		as = hI
		at = hJ
		au = eD
		av = hK
		aw = eD
		ax = eD
		ay = hL
		az = hM
		aA = hN
		aB = hO
		aC = hP
		aD = hQ
		aE = hR
		aF = hS
		aG = hT
		goto b
	}
	qf = 0
	c1 = hm
	c2 = hn
	c3 = ho
	c4 = hp
	c5 = w
	c6 = hq
	c7 = hr
	c8 = hs
	c9 = ht
	da = hu
	db = hv
	dc = hw
	dd = hx
	de = hy
	df = hz
	dg = hA
	dh = hB
	di = hC
	dj = hD
	dk = hE
	dl = hF
	dm = hG
	dn = hH
	do = hI
	dp = hJ
	dq = eD
	dr = hK
	ds = qf
	dt = qf
	du = hL
	dv = hM
	dw = hN
	dx = hO
	dy = hP
	dz = hQ
	dA = hR
	dB = hS
	goto l
fW:
	g2 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	g3 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	nd = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < nd {
		goto f1
	}
	*(*int32)(unsafe.Add(a, uint32(g3))) = nd + 1
f1:
	ne = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < ne {
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(g2))) = ne + 1
f2:
	nf = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < nf {
		goto bt
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ng
	if ng != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bt:
	et = g3
	nh = b + 16
	ni = 4
	cX = g2
	goto fX
bu:
	aN = c
	aO = w
	aP = 0
	aQ = 1653
	goto a
f3:
	oS = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < oS {
		goto bv
	}
	oT = oS + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = oT
	if oT != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
bv:
	Al = m.G1
	Am = *(*int32)(unsafe.Add(a, uint32(Al)+uint32(_consts[67])))
	bx = Fn6204(m, Am)
	a = m.M
	if bx == 0 {
		goto bu
	}
	An = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(An)+uint32(_consts[68])))
	Ao = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	oV = *(*int32)(unsafe.Add(a, uint32(Ao)+72))
	if oV == 0 {
		goto f4
	}
	Ap = m.T0[oV].(func(*base.Module, int32, int32) int32)(m, bx, oU)
	a = m.M
	bk = Ap
f5:
	if bk != 0 {
		goto f6
	}
	ev = 0
	gi = c
	gj = w
	gk = ev
	gl = 1653
	gm = ev
	gn = ev
	gp = ev
	gq = bx
	goto ao
fY:
	nj = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < nj {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = nj + 1
f7:
	eu = m.Env.PyObject_Vectorcall(m, cX, nh, ni, bR)
	a = m.M
	Fn6136(m, et)
	a = m.M
	nk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < nk {
		goto bw
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = nl
	if nl != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bw:
	nm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < nm {
		goto bx
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = nn
	if nn != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bx:
	no = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < no {
		goto by
	}
	np = no + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = np
	if np != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
by:
	nq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < nq {
		goto bz
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = nr
	if nr != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bz:
	ns = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ns {
		goto bA
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = nt
	if nt != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bA:
	nu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < nu {
		goto bB
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = nv
	if nv != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bB:
	nw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < nw {
		goto bC
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = nx
	if nx != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bC:
	ny = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ny {
		goto bD
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = nz
	if nz != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bD:
	nA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < nA {
		goto bE
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = nB
	if nB != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bE:
	nC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < nC {
		goto bF
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = nD
	if nD != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bF:
	nE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < nE {
		goto bG
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = nF
	if nF != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bG:
	nG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < nG {
		goto bH
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = nH
	if nH != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bH:
	nI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < nI {
		goto bI
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = nJ
	if nJ != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bI:
	nK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < nK {
		goto bJ
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = nL
	if nL != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bJ:
	nM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < nM {
		goto bK
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = nN
	if nN != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bK:
	nO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < nO {
		goto bL
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = nP
	if nP != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bL:
	nQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < nQ {
		goto bM
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = nR
	if nR != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bM:
	nS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < nS {
		goto bN
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = nT
	if nT != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bN:
	nU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < nU {
		goto bO
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = nV
	if nV != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bO:
	nW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < nW {
		goto bP
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = nX
	if nX != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bP:
	nY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < nY {
		goto bQ
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = nZ
	if nZ != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bQ:
	n0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < n0 {
		goto bR
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = n1
	if n1 != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bR:
	n2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < n2 {
		goto bS
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = n3
	if n3 != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bS:
	n4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < n4 {
		goto bT
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = n5
	if n5 != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bT:
	n6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < n6 {
		goto bU
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = n7
	if n7 != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bU:
	n8 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < n8 {
		goto bV
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = n9
	if n9 != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bV:
	oa = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < oa {
		goto bW
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ob
	if ob != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bW:
	oc = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < oc {
		goto bX
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = od
	if od != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bX:
	oe = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < oe {
		goto bY
	}
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = of
	if of != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bY:
	og = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < og {
		goto bZ
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = oh
	if oh != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
bZ:
	oi = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < oi {
		goto b0
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = oj
	if oj != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
b0:
	ok = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < ok {
		goto b1
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = ol
	if ol != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
b1:
	if eu != 0 {
		goto f3
	}
	t = 0
	om = t
	on = t
	oo = t
	op = t
	oq = t
	or = t
	os = t
	ot = t
	ou = t
	ov = t
	ow = t
	ox = t
	oy = t
	oz = t
	oA = t
	oB = t
	oC = t
	oD = t
	oE = t
	oF = t
	oG = t
	oH = t
	oI = t
	oJ = t
	oK = t
	oL = t
	oM = t
	oN = t
	oO = t
	oP = t
	oQ = t
	oR = t
	goto fZ
f4:
	Aq = m.Env.PyObject_GetAttr(m, bx, oU)
	a = m.M
	bk = Aq
	goto f5
f6:
	oW = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < oW {
		goto b2
	}
	oX = oW + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = oX
	if oX != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
b2:
	Ar = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	As = m.G32
	if Ar == As {
		goto f8
	}
	o2 = b + 20
	o3 = -2147483647
	dV = bk
	g6 = 0
f9:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g6
	aY = Fn6211(m, dV, o2, o3, 0)
	a = m.M
	Fn6136(m, g6)
	a = m.M
	o4 = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < o4 {
		goto b3
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = o5
	if o5 != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
b3:
	if aY == 0 {
		goto bu
	}
	o6 = 1655
	o7 = 0
	At = m.G1
	Au = *(*int32)(unsafe.Add(a, uint32(At)+uint32(_consts[69])))
	aM = Fn6204(m, Au)
	a = m.M
	if aM == o7 {
		goto b4
	}
	Av = m.G1
	Aw = *(*int32)(unsafe.Add(a, uint32(Av)+uint32(_consts[70])))
	bl = Fn6204(m, Aw)
	a = m.M
	if bl != 0 {
		goto ga
	}
	pl = 0
gb:
	ey = aM
	ez = pl
	eA = 0
	eB = 1656
ah:
	pW = ey
	pX = ez
	pY = eA
	pZ = 0
	p0 = eB
gc:
	d0 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = u
	Fn6136(m, pZ)
	a = m.M
	Fn6136(m, u)
	a = m.M
	Fn6136(m, u)
	a = m.M
	Fn6136(m, u)
	a = m.M
	Fn6136(m, u)
	a = m.M
	Fn6136(m, u)
	a = m.M
	Fn6136(m, u)
	a = m.M
	Fn6136(m, u)
	a = m.M
	Fn6136(m, u)
	a = m.M
	Fn6136(m, u)
	a = m.M
	Fn6136(m, pW)
	a = m.M
	Fn6136(m, u)
	a = m.M
	Fn6136(m, u)
	a = m.M
	Fn6136(m, u)
	a = m.M
	Fn6136(m, u)
	a = m.M
	Fn6136(m, u)
	a = m.M
	Fn6136(m, u)
	a = m.M
	Fn6136(m, u)
	a = m.M
	Fn6136(m, u)
	a = m.M
	Fn6136(m, u)
	a = m.M
	Fn6136(m, u)
	a = m.M
	Fn6136(m, u)
	a = m.M
	Fn6136(m, u)
	a = m.M
	Fn6136(m, u)
	a = m.M
	Fn6136(m, u)
	a = m.M
	Fn6136(m, pX)
	a = m.M
	Fn6136(m, pY)
	a = m.M
	Fn6136(m, u)
	a = m.M
	Fn6136(m, u)
	a = m.M
	Fn6136(m, u)
	a = m.M
	Fn6136(m, u)
	a = m.M
	Fn6136(m, u)
	a = m.M
	Fn6136(m, u)
	a = m.M
	Fn6735(m, d0, b+160, b+156, b+152)
	a = m.M
	Fn6672(m, d0, b+172, b+168, b+164)
	a = m.M
	AT = m.G1
	AU = *(*int32)(unsafe.Add(a, uint32(AT)+uint32(_consts[67])))
	bz = Fn6204(m, AU)
	a = m.M
	if bz == u {
		hl = o7
		goto b5
	}
	AV = m.G1
	p1 = *(*int32)(unsafe.Add(a, uint32(AV)+uint32(_consts[71])))
	AW = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	p2 = *(*int32)(unsafe.Add(a, uint32(AW)+72))
	if p2 == 0 {
		goto gd
	}
	AX = m.T0[p2].(func(*base.Module, int32, int32) int32)(m, bz, p1)
	a = m.M
	bn = AX
ge:
	if bn != 0 {
		goto gf
	}
	hl = bz
b5:
	A7 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	A8 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	A9 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn6682(m, d0, A7, A8, A9)
	a = m.M
	Ba = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn6136(m, Ba)
	a = m.M
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = o
	Bb = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn6136(m, Bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = o
	Bc = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn6136(m, Bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = o
	hm = o
	hn = o
	ho = o
	hp = o
	hq = o
	hr = aY
	hs = o
	ht = 1660
	hu = o
	hv = o
	hw = o
	hx = o
	hy = o
	hz = o
	hA = o
	hB = o
	hC = o
	hD = o
	hE = o
	hF = o
	hG = o
	hH = o
	hI = o
	hJ = o
	hK = o
	hL = o
	hM = o
	hN = o
	hO = o
	hP = o
	hQ = o
	hR = o
	hS = o
	hT = hl
	goto f0
f8:
	g4 = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	g5 = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	oY = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < oY {
		goto gg
	}
	*(*int32)(unsafe.Add(a, uint32(g5))) = oY + 1
gg:
	oZ = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < oZ {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(g4))) = oZ + 1
gh:
	o0 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < o0 {
		goto b6
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = o1
	if o1 != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
b6:
	o2 = b + 16
	o3 = 2
	dV = g4
	g6 = g5
	goto f9
gi:
	AH = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(AH)+uint32(_consts[72])))
	AI = *(*int32)(unsafe.Add(a, uint32(w)+4))
	pB = *(*int32)(unsafe.Add(a, uint32(AI)+76))
	if pB == 0 {
		goto gj
	}
	AJ = m.T0[pB].(func(*base.Module, int32, int32, int32) int32)(m, w, pA, bS)
	a = m.M
	pC = AJ
gk:
	pD = 0
	if pD <= pC {
		goto gl
	}
	pE = 0
	pW = pE
	pX = pD
	pY = pE
	pZ = bS
	p0 = o6
	goto gc
b4:
	he = 0
	ey = he
	ez = he
	eA = he
	eB = o6
	goto ah
gm:
	AB = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(AB)+uint32(_consts[65])))
	AC = *(*int32)(unsafe.Add(a, uint32(w)+4))
	pn = *(*int32)(unsafe.Add(a, uint32(AC)+72))
	if pn == 0 {
		goto gn
	}
	AD = m.T0[pn].(func(*base.Module, int32, int32) int32)(m, w, pm)
	a = m.M
	cZ = AD
gp:
	if cZ != 0 {
		goto gq
	}
	ey = aM
	ez = pk
	eA = cY
	eB = 1657
	goto ah
ga:
	o8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < o8 {
		goto gr
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = o8 + 1
gr:
	g7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g7
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	o9 = -2147483647
	Ax = m.G1
	Ay = *(*int32)(unsafe.Add(a, uint32(Ax)+uint32(_consts[73])))
	dW = m.Env.PyObject_VectorcallMethod(m, Ay, b+16, o9, g7)
	a = m.M
	Fn6136(m, l1)
	a = m.M
	if dW == 0 {
		ey = aM
		ez = bl
		eA = g7
		eB = 1656
		goto ah
	}
	Az = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	AA = m.G32
	if Az == AA {
		goto gs
	}
	dX = bl
	pe = b + 20
	ha = 0
	pf = o9
gt:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ha
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dW
	cY = Fn6211(m, dX, pe, pf, 0)
	a = m.M
	Fn6136(m, ha)
	a = m.M
	pg = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < pg {
		goto b7
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = ph
	if ph != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
b7:
	pi = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < pi {
		goto b8
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = pj
	if pj != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
b8:
	pk = 0
	if cY != 0 {
		goto gm
	}
	pl = pk
	goto gb
gs:
	g8 = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	g9 = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	pa = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < pa {
		goto gu
	}
	*(*int32)(unsafe.Add(a, uint32(g9))) = pa + 1
gu:
	pb = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < pb {
		goto gv
	}
	*(*int32)(unsafe.Add(a, uint32(g8))) = pb + 1
gv:
	pc = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < pc {
		goto b9
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = pd
	if pd != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
b9:
	dX = g8
	pe = b + 16
	ha = g9
	pf = 2
	goto gt
gn:
	AE = m.Env.PyObject_GetAttr(m, w, pm)
	a = m.M
	cZ = AE
	goto gp
gq:
	AF = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	AG = m.G32
	if AF == AG {
		goto gw
	}
	dY = aM
	hd = 0
	ps = b + 20
	pt = -2147483646
gx:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cZ
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hd
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cY
	bS = Fn6211(m, dY, ps, pt, 0)
	a = m.M
	Fn6136(m, hd)
	a = m.M
	pu = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < pu {
		goto ca
	}
	pv = pu + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = pv
	if pv != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
ca:
	pw = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < pw {
		goto cb
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = px
	if px != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
cb:
	py = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < py {
		goto cc
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = pz
	if pz != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
cc:
	if bS != 0 {
		goto gi
	}
	goto b4
gw:
	hb = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	hc = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	po = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < po {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(hc))) = po + 1
gy:
	pp = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < pp {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(hb))) = pp + 1
gz:
	pq = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < pq {
		goto cd
	}
	pr = pq + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = pr
	if pr != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
cd:
	dY = hb
	hd = hc
	ps = b + 16
	pt = 3
	goto gx
gj:
	AK = m.Env.PyObject_SetAttr(m, w, pA, bS)
	a = m.M
	pC = AK
	goto gk
gl:
	pF = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < pF {
		goto ce
	}
	pG = pF + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = pG
	if pG != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
ce:
	AL = m.G1
	AM = *(*int32)(unsafe.Add(a, uint32(AL)+uint32(_consts[67])))
	by = Fn6204(m, AM)
	a = m.M
	if by == 0 {
		aN = c
		aO = w
		aP = aY
		aQ = 1660
		goto a
	}
	AN = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(AN)+uint32(_consts[71])))
	AO = *(*int32)(unsafe.Add(a, uint32(by)+4))
	pI = *(*int32)(unsafe.Add(a, uint32(AO)+72))
	if pI == 0 {
		goto gA
	}
	AP = m.T0[pI].(func(*base.Module, int32, int32) int32)(m, by, pH)
	a = m.M
	bm = AP
gB:
	if bm != 0 {
		goto gC
	}
	ew = 0
	f9 = c
	ga = w
	gb = aY
	gc = 1660
	gd = ew
	ge = ew
	gf = ew
	gg = ew
	gh = by
	goto ap
gA:
	AQ = m.Env.PyObject_GetAttr(m, by, pH)
	a = m.M
	bm = AQ
	goto gB
gC:
	pJ = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < pJ {
		goto cf
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = pK
	if pK != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
cf:
	AR = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	AS = m.G32
	if AR == AS {
		goto gD
	}
	hh = 0
	pP = -2147483647
	dZ = bm
	pQ = b + 20
gE:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hh
	ex = Fn6211(m, dZ, pQ, pP, 0)
	a = m.M
	Fn6136(m, hh)
	a = m.M
	pR = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < pR {
		goto cg
	}
	pS = pR + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = pS
	if pS != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
cg:
	if ex != 0 {
		goto gF
	}
	aN = c
	aO = w
	aP = aY
	aQ = 1660
	goto a
gD:
	hf = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	hg = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	pL = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < pL {
		goto gG
	}
	*(*int32)(unsafe.Add(a, uint32(hg))) = pL + 1
gG:
	pM = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < pM {
		goto gH
	}
	*(*int32)(unsafe.Add(a, uint32(hf))) = pM + 1
gH:
	pN = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < pN {
		goto ch
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = pO
	if pO != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
ch:
	hh = hg
	pP = 2
	dZ = hf
	pQ = b + 16
	goto gE
gF:
	pT = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < pT {
		goto ci
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = pU
	if pU != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
ci:
	pV = *(*int32)(unsafe.Add(a, uint32(w)))
	if !(pV <= 1073741823) {
		iq = w
		dC = c
		dD = w
		dE = aY
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = pV + 1
	iq = w
	dC = c
	dD = w
	dE = aY
	goto am
gd:
	AY = m.Env.PyObject_GetAttr(m, bz, p1)
	a = m.M
	bn = AY
	goto ge
gf:
	p3 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < p3 {
		goto cj
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = p4
	if p4 != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
cj:
	AZ = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	A0 = m.G32
	if AZ == A0 {
		goto gI
	}
	hk = 0
	d1 = bn
	p9 = b + 20
	qa = -2147483647
gJ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hk
	eC = Fn6211(m, d1, p9, qa, 0)
	a = m.M
	Fn6136(m, hk)
	a = m.M
	qb = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < qb {
		goto ck
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = qc
	if qc != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
ck:
	if eC != 0 {
		goto gK
	}
	hl = 0
	goto b5
gI:
	hi = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	hj = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	p5 = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < p5 {
		goto gL
	}
	*(*int32)(unsafe.Add(a, uint32(hj))) = p5 + 1
gL:
	p6 = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < p6 {
		goto gM
	}
	*(*int32)(unsafe.Add(a, uint32(hi))) = p6 + 1
gM:
	p7 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < p7 {
		goto cl
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = p8
	if p8 != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
cl:
	hk = hj
	d1 = hi
	p9 = b + 16
	qa = 2
	goto gJ
gK:
	qd = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < qd {
		goto cm
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = qe
	if qe != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
cm:
	A1 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	A2 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	A3 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn6682(m, d0, A1, A2, A3)
	a = m.M
	A4 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	A5 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	A6 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn6262(m, d0, A4, A5, A6)
	a = m.M
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c0
	aN = c
	aO = w
	aP = aY
	aQ = p0
	goto a
}
func Fn6834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var jK, b, dM, jL, bB, dN, cw, dO, cx, dP, cy, jM, jN, cz, dQ, cA int32
	var dR, bC, jO, jP, jQ, cB, jR, jS, dS, cC, cD, dT, jT, dU, dV, cE int32
	var ap, aq, jU, jV, jW, jX, dW, p, g, bD, dX, jY, cF, jZ, aR, dY int32
	var dZ, j0, j1, j2, d0, v, j3, j4, cG, cH, d1, d2, d3, d4, d5, aS int32
	var ar, d6, d7, i, d8, d9, ea, eb, ec, ed, j5, cI, j6, aT, ee, ef int32
	var j7, j8, j9, eg, w, eh, ka, cJ, kb, aU, ei, ej, kc, kd, ke, ek int32
	var as, kf, kg, h, el, em, en, eo, ep, eq, er, kh, cK, ki, aV, es int32
	var et, kj, kk, kl, eu, J, ev, km, bE, ew, kn, ex, ko, ey, kp, kq int32
	var ae, ez, eA, kr, cL, ks, aW, eB, eC, kt, ku, kv, eD, at, kw, eE int32
	var eF, eG, eH, eI, kx, ky, au, c, eJ, eK, eL, kz, kA, eM, eN, bF int32
	var eO, kB, cM, bG, eP, kC, cN, bH, eQ, kD, eR, bI, eS, eT, aX, kE int32
	var kF, kG, kH, cO, eU, eV, eW, kI, kJ, kK, bJ, eX, bK, eY, bL, eZ int32
	var bM, e0, cP, f, bN, bO, cQ, kL, kM, aY, av, cR, kN, e1, af, kO int32
	var aw, kP, aZ, e2, kQ, kR, e3, e4, d, x, j, k, e5, e6, e7, kS int32
	var cS, kT, a0, e8, e9, kU, kV, kW, fa, y, kX, fb, kY, fc, kZ, k0 int32
	var ag, fd, fe, ff, fg, fh, fi, fj, fk, fl, t, fm, cT, cU, fn, fo int32
	var cV, a1, k1, k2, z, fp, A, k3, k4, ax, fq, k5, fr, fs, ft, k6 int32
	var fu, fv, fw, fx, k7, fy, k8, fz, k9, la, q, a2, fA, lb, lc, bP int32
	var e, fB, cW, fC, fD, fE, fF, ld, le, fG, fH, bQ, fI, lf, fJ, cX int32
	var fK, fL, a3, lg, lh, li, lj, cY, fM, fN, lk, ll, lm, bR, fO, cZ int32
	var fP, fQ, fR, c0, a4, a5, fS, fT, l, fU, fV, ln, c1, ah, a6, fW int32
	var lo, lp, fX, fY, fZ, f0, f1, ay, az, f2, f3, f4, B, a7, C, a8 int32
	var D, f5, lq, c2, lr, a9, f6, f7, ls, lt, lu, f8, E, lv, f9, lw int32
	var ga, lx, ly, ai, gb, c3, gc, gd, ge, gf, gg, gh, gi, gj, lz, lA int32
	var bS, n, gk, gl, c4, lB, ba, lC, lD, c5, lE, lF, lG, F, lH, lI int32
	var lJ, lK, lL, c6, gm, gn, gp, lM, bb, gq, gr, c7, lN, lO, K, lP int32
	var lQ, c8, c9, gs, gt, gu, gv, gw, bc, da, gx, u, gy, gz, db, lR int32
	var lS, lT, lU, gA, gB, gC, gD, gE, gF, lV, lW, gG, lX, lY, lZ, aj int32
	var gH, gI, l4, l5, l6, gJ, gK, dc, gL, gM, gN, aA, bT, gO, r, gP int32
	var dd, de, gQ, gR, gS, gT, gU, gV, bU, bV, gW, aB, aC, aD, gX, gY int32
	var gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, l7, g9, ha, l8, l9, ma int32
	var bW, hb, bX, bY, bZ, L, N, O, P, Q, df, hc, hd, mb, dg, mc int32
	var bd, he, hf, md, me, mf, hg, o, hh, mg, dh, mh, be, hi, hj, mi int32
	var mj, mk, hk, aE, ml, mm, di, dj, hl, hm, hn, ho, bf, aF, hp, hq int32
	var hr, b0, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, dk, dl, dm int32
	var bg, bh, bi, bj, bk, hD, b1, b2, b3, b4, hE, hF, mn, mo, mp, mq int32
	var mr, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, dn, hT int32
	var do, dp, hU, hV, hW, hX, hY, hZ, h0, dq, dr, ds, dt, du, bl, h1 int32
	var h2, h3, h4, h5, h6, h7, h8, h9, ia, ak, R, S, al, bm, am, T int32
	var an, ao, U, V, aG, b5, ib, ic, id, ie, ig, ih, ii, ij, ik, il int32
	var im, G, dv, ms, in, io, dw, ip, bn, iq, dx, ir, H, I, dy, is int32
	var mt, dz, mu, bo, it, iu, mv, mw, mx, iv, s, iw, my, dA, mz, bp int32
	var ix, iy, mA, mB, mC, iz, aH, mD, mE, dB, dC, iA, iB, iC, iD, bq int32
	var aI, iE, iF, iG, b6, iH, iI, iJ, iK, iL, iM, iN, iO, iP, b7, iQ int32
	var iR, iS, iT, iU, iV, aJ, b8, b9, mF, mG, ca, iW, iX, iY, iZ, i0 int32
	var i1, dD, cb, cc, i2, cd, i3, i4, i5, i6, i7, i8, ce, i9, ja, jb int32
	var cf, jc, jd, je, cg, jf, jg, jh, ji, br, bs, bt, bu, bv, bw, bx int32
	var jj, ch, ci, by, cj, ck, cl, cm, cn, co, cp, cq, jk, jl, dE, dF int32
	var dG, dH, dI, dJ, dK, dL, W, X, Y, Z, aa, ab, ac, jm, aK, aL int32
	var aM, aN, aO, aP, aQ, jn, jo, jp, jq, jr, js, jt, ju, jv, jw, jx int32
	var jy, jz, jA, ad, cr, jB, jC, cs, jD, jE, bz, ct, mH, mI, mJ, cu int32
	var jF, jG, cv, jH, jI, jJ, bA int32
	var mK int64
	_, _, _, _, _, _, _, _, _ = jQ, kH, kK, lj, lm, ma, mr, mG, mJ
	jK = m.G0
	b = jK - 192
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 0
	dM = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = jL
	mK = *(*int64)(unsafe.Add(a, uint32(dM)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = mK
	if l3 == 0 {
		goto ah
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bB < 0 {
		goto h
	}
	if bB == 0 {
		goto ah
	}
	dN = l1 + l2<<2
	switch l2 {
	case 0:
		goto by
	case 1:
		goto ai
	case 2:
		goto bz
	default:
	}
bA:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 2
	bC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bC + 27278
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bC + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bC + 29034
	jO = m.G16
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	jQ = m.Env.PyErr_Format(m, jP, bC+105968, b+96)
	a = m.M
i:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cv == 0 {
		goto x
	}
	jH = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < jH {
		goto x
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = jI
	if jI != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
x:
	jJ = m.G1
	Fn6231(m, jJ+27054, 2058, jJ+2714)
	a = m.M
	bA = 0
j:
	m.G0 = b + 192
	return bA
h:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cu == 0 {
		goto i
	}
	jF = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < jF {
		goto i
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = jG
	if jG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(b+144))) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 2
	ct = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ct + 27278
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ct + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ct + 29034
	mH = m.G16
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	mJ = m.Env.PyErr_Format(m, mI, ct+105968, b+128)
	a = m.M
	goto h
bB:
	bz = ap + 2
	goto d
bC:
	bz = ap + 3
	goto d
k:
	p = *(*int32)(unsafe.Add(a, uint32(b)+156))
	g = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bD
	dX = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[28])))
	cF = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[76])))
	jZ = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, jY, cF, jZ)
	a = m.M
	if aR == bD {
		goto bD
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dY {
		v = aR
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = dY + 1
	v = aR
aj:
	j3 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	j4 = m.G32
	if j3 == j4 {
		goto bE
	}
	d5 = b + 164
	aS = v
	ar = 0
	d6 = -2147483647
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ar
	d7 = 0
	i = Fn6211(m, aS, d5, d6, d7)
	a = m.M
	if ar == d7 {
		goto y
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < d8 {
		goto y
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = d9
	if d9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
y:
	ea = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ea {
		goto ak
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eb
	if eb != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ak:
	if i == 0 {
		goto z
	}
	ec = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ec {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ec + 1
bG:
	ed = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[28])))
	cI = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[77])))
	j6 = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, j5, cI, j6)
	a = m.M
	if aT == 0 {
		goto bH
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ee {
		w = aT
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = ee + 1
	w = aT
al:
	eh = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[28])))
	cJ = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[78])))
	kb = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, ka, cJ, kb)
	a = m.M
	if aU == 0 {
		goto bI
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ei {
		as = aU
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = ei + 1
	as = aU
am:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = w
	kf = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = i
	h = m.Env.PyObject_VectorcallMethod(m, kg, b+160, int32(-2147483645), int32(0))
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < el {
		goto an
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = em
	if em != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
an:
	en = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < en {
		goto ao
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eo
	if eo != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ao:
	ep = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ep {
		goto ap
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eq
	if eq != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ap:
	if h != 0 {
		goto bJ
	}
	ji = 2060
bK:
	br = 0
	bs = br
	bt = br
	bu = ji
	bv = br
	bw = br
	bx = br
l:
	jj = m.G1
	Fn6231(m, jj+27054, bu, jj+2714)
	a = m.M
	aK = bs
	aL = h
	aM = 0
	aN = bt
	aO = bv
	aP = bw
	aQ = bx
aq:
	jn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jn {
		goto ar
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = jo
	if jo != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ar:
	if aL == 0 {
		goto A
	}
	jp = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < jp {
		goto A
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = jq
	if jq != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
A:
	if aN == 0 {
		goto B
	}
	jr = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < jr {
		goto B
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = js
	if js != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
B:
	if aK == 0 {
		goto C
	}
	jt = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < jt {
		goto C
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ju
	if ju != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
C:
	if aP == 0 {
		goto D
	}
	jv = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < jv {
		goto D
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = jw
	if jw != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
D:
	if aQ == 0 {
		goto E
	}
	jx = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < jx {
		goto E
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = jy
	if jy != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
E:
	if aO == 0 {
		ad = aM
		goto m
	}
	jz = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < jz {
		ad = aM
		goto m
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = jA
	if jA != 0 {
		ad = aM
		goto m
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	ad = aM
m:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cr == 0 {
		goto F
	}
	jB = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < jB {
		goto F
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = jC
	if jC != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
F:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cs == 0 {
		bA = ad
		goto j
	}
	jD = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < jD {
		bA = ad
		goto j
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = jE
	if jE != 0 {
		bA = ad
		goto j
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
	bA = ad
	goto j
as:
	dS = (2 - l2) & 3
	if dS == 0 {
		cE = l2
		goto bL
	}
	cC = l2
	cD = b + 152 + l2<<2
	dT = dS
bM:
	jT = *(*int32)(unsafe.Add(a, uint32(cD)))
	if jT == 0 {
		bz = cC
		goto d
	}
	dU = cC + 1
	dV = dT + -1
	if dV != 0 {
		cC = dU
		cD = cD + 4
		dT = dV
		goto bM
	}
	cE = dU
bL:
	if uint32(l2+1) < 3 {
		goto k
	}
	ap = cE
	aq = b + 152 + cE<<2
bN:
	jU = *(*int32)(unsafe.Add(a, uint32(aq)))
	if jU == 0 {
		bz = ap
		goto d
	}
	jV = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	if jV != 0 {
		goto bO
	}
	bz = ap + 1
	goto d
by:
	cB = 0
	jR = m.G1
	jS = Fn6662(m, l3, dN, b+160, cB, b+152, l2, bB, jR+27278, cB)
	a = m.M
	if jS < cB {
		goto h
	}
	goto as
ah:
	if l2 != 2 {
		goto bA
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l1)))
	dQ = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < dQ {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = dQ + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < dR {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = dR + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cA
	goto k
ai:
	cx = *(*int32)(unsafe.Add(a, uint32(l1)))
	dP = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < dP {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = dP + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cx
	cy = 0
	jM = m.G1
	jN = Fn6662(m, l3, dN, b+160, cy, b+152, l2, bB, jM+27278, cy)
	a = m.M
	if jN < cy {
		goto h
	}
	if 1 < uint32(l2) {
		goto k
	}
	goto as
bz:
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < dO {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = dO + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cw
	goto ai
bO:
	jW = *(*int32)(unsafe.Add(a, uint32(aq+8)))
	if jW == 0 {
		goto bB
	}
	jX = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	if jX == 0 {
		goto bC
	}
	dW = ap + 4
	if dW != 2 {
		ap = dW
		aq = aq + 16
		goto bN
	}
	goto k
a:
	jm = m.G1
	Fn6231(m, jm+27054, X, jm+2714)
	a = m.M
	aK = W
	aL = Y
	aM = 0
	aN = Z
	aO = aa
	aP = ab
	aQ = ac
	goto aq
G:
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
	W = dE
	X = dG
	Y = dH
	Z = dI
	aa = dJ
	ab = dK
	ac = dL
	goto a
at:
	jk = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < jk {
		W = cj
		X = cl
		Y = cm
		Z = cn
		aa = co
		ab = cp
		ac = cq
		goto a
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = jl
	if jl != 0 {
		W = cj
		X = cl
		Y = cm
		Z = cn
		aa = co
		ab = cp
		ac = cq
		goto a
	}
	dE = cj
	dF = ck
	dG = cl
	dH = cm
	dI = cn
	dJ = co
	dK = cp
	dL = cq
	goto G
n:
	by = 0
	cj = by
	ck = i
	cl = ch
	cm = ci
	cn = by
	co = by
	cp = by
	cq = by
	goto at
au:
	ch = 2061
	ci = 0
	goto n
av:
	ji = 2063
	goto bK
e:
	aG = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b5
	if R == b5 {
		goto H
	}
	ib = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ib {
		goto H
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ic
	if ic != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
H:
	if V == 0 {
		goto I
	}
	id = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < id {
		goto I
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ie
	if ie != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
I:
	if S == 0 {
		goto J
	}
	ig = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ig {
		goto J
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ih
	if ih != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
J:
	if T == 0 {
		goto K
	}
	ii = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ii {
		goto K
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ij
	if ij != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
K:
	if U == 0 {
		goto L
	}
	ik = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ik {
		goto L
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = il
	if il != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
L:
	im = *(*int32)(unsafe.Add(a, uint32(aG)+92))
	G = *(*int32)(unsafe.Add(a, uint32(im)))
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(im))) = dv
	if G == dv {
		goto bT
	}
	ms = m.G5
	if G != ms {
		goto bU
	}
bT:
	if G == 0 {
		goto M
	}
	in = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < in {
		goto M
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = io
	if io != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
M:
	ir = 0
	H = ir
	I = ir
	dy = dv
bV:
	Fn6672(m, aG, b+188, b+184, b+180)
	a = m.M
	is = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[28])))
	dz = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[80])))
	mu = *(*int32)(unsafe.Add(a, uint32(dz)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, mt, dz, mu)
	a = m.M
	if bo == 0 {
		goto bW
	}
	it = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < it {
		s = bo
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = it + 1
	s = bo
aw:
	iw = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[28])))
	dA = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[77])))
	mz = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	bp = m.Env.X_PyDict_GetItem_KnownHash(m, my, dA, mz)
	a = m.M
	if bp == 0 {
		goto bX
	}
	ix = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ix {
		aH = bp
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = ix + 1
	aH = bp
ax:
	mD = *(*int32)(unsafe.Add(a, uint32(s)+4))
	mE = m.G32
	if mD == mE {
		goto bY
	}
	bq = s
	aI = 0
	iE = b + 160 | 4
	iF = -2147483645
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aI
	iG = 0
	b6 = Fn6211(m, bq, iE, iF, iG)
	a = m.M
	if aI == iG {
		goto N
	}
	iH = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < iH {
		goto N
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = iI
	if iI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
N:
	iJ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < iJ {
		goto ay
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = iK
	if iK != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ay:
	iL = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < iL {
		goto az
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = iM
	if iM != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
az:
	if b6 == 0 {
		goto O
	}
	iN = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < iN {
		goto aA
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = iO
	if iO != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
aA:
	iP = *(*int32)(unsafe.Add(a, uint32(aG)+92))
	b7 = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = dy
	if b7 == 0 {
		goto P
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < iQ {
		goto P
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = iR
	if iR != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
P:
	if H == 0 {
		goto Q
	}
	iS = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < iS {
		goto Q
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = iT
	if iT != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Q:
	if I == 0 {
		goto R
	}
	iU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < iU {
		goto R
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = iV
	if iV != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
R:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+180))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if b9 == 0 {
		goto aB
	}
	mF = *(*int32)(unsafe.Add(a, uint32(b9)+20))
	if mF == aJ {
		goto aB
	}
	mG = m.Env.PyException_SetTraceback(m, b9, aJ)
	a = m.M
aB:
	ca = *(*int32)(unsafe.Add(a, uint32(aG)+88))
	*(*int32)(unsafe.Add(a, uint32(aG)+88)) = b9
	if ca == 0 {
		goto S
	}
	iW = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < iW {
		goto S
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = iX
	if iX != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
S:
	if b8 == 0 {
		goto T
	}
	iY = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < iY {
		goto T
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = iZ
	if iZ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
T:
	if aJ == 0 {
		goto U
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < i0 {
		goto U
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = i1
	if i1 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
U:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dD
	bs = ak
	bt = al
	bu = bm
	bv = am
	bw = an
	bx = ao
	goto l
aC:
	ak = h1
	R = h2
	S = h3
	al = 0
	bm = h4
	am = h5
	T = h6
	an = h7
	ao = h8
	U = h9
	V = ia
	goto e
V:
	bl = 0
	h1 = bl
	h2 = dq
	h3 = dr
	h4 = ds
	h5 = bl
	h6 = dt
	h7 = bl
	h8 = bl
	h9 = bl
	ia = du
	goto aC
aD:
	dq = hX
	dr = 0
	ds = hY
	dt = hZ
	du = h0
	goto V
aE:
	hX = hU
	hY = hV
	hZ = hW
	h0 = 0
	goto aD
W:
	hU = 0
	hV = do
	hW = dp
	goto aE
aF:
	do = hT
	dp = 0
	goto W
aG:
	hU = ae
	hV = ez
	hW = 0
	goto aE
aH:
	dn = 0
	ak = dn
	R = hM
	S = hN
	al = c
	bm = hO
	am = hP
	T = hQ
	an = dn
	ao = dn
	U = hR
	V = hS
	goto e
aI:
	hL = 0
	hM = hG
	hN = hH
	hO = hI
	hP = hL
	hQ = hJ
	hR = hL
	hS = hK
	goto aH
o:
	hE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hE {
		goto aJ
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hF
	if hF != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aJ:
	mn = Fn6713(m)
	a = m.M
	if mn != 0 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b1
	mo = m.G1
	mp = m.G34
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	mr = m.Env.PyErr_Format(m, mq, mo+55203, b+32)
	a = m.M
b0:
	hG = b2
	hH = 0
	hI = cP
	hJ = av
	hK = b4
	goto aI
f:
	hD = 0
	ak = d
	R = bg
	S = bh
	al = c
	bm = bi
	am = hD
	T = bj
	an = j
	ao = k
	U = hD
	V = bk
	goto e
X:
	dm = 0
	bg = dm
	bh = dm
	bi = dk
	bj = dl
	bk = dm
	goto f
aK:
	dk = 2068
	dl = au
	goto X
aL:
	*(*int32)(unsafe.Add(a, uint32(df)+20)) = hc
	hd = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[28])))
	dg = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[80])))
	mc = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, mb, dg, mc)
	a = m.M
	if bd == 0 {
		goto b1
	}
	he = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < he {
		o = bd
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = he + 1
	o = bd
aM:
	hh = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[28])))
	dh = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[77])))
	mh = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	be = m.Env.X_PyDict_GetItem_KnownHash(m, mg, dh, mh)
	a = m.M
	if be == 0 {
		goto b2
	}
	hi = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < hi {
		aE = be
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = hi + 1
	aE = be
aN:
	ml = *(*int32)(unsafe.Add(a, uint32(o)+4))
	mm = m.G32
	if ml == mm {
		goto b3
	}
	bf = o
	aF = 0
	hp = b + 160 | 4
	hq = -2147483645
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aF
	hr = 0
	b0 = Fn6211(m, bf, hp, hq, hr)
	a = m.M
	if aF == hr {
		goto Y
	}
	hs = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < hs {
		goto Y
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ht
	if ht != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
Y:
	hu = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hu {
		goto aO
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = hv
	if hv != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aO:
	hw = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hw {
		goto aP
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hx
	if hx != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aP:
	if b0 != 0 {
		goto b5
	}
	bs = L
	bt = N
	bu = 2087
	bv = O
	bw = P
	bx = Q
	goto l
p:
	bg = bX
	bh = t
	bi = cV
	bj = bY
	bk = bZ
	goto f
q:
	hb = 0
	dq = hb
	dr = e
	ds = a2
	dt = bW
	du = hb
	goto V
aQ:
	g7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < g7 {
		goto aR
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = g8
	if g8 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aR:
	l7 = Fn6713(m)
	a = m.M
	if l7 != 0 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g6
	g9 = m.G1
	if ah != 0 {
		goto b7
	}
	ha = 29034
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g9 + ha
	l8 = m.G34
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	ma = m.Env.PyErr_Format(m, l9, g9+55203, b+80)
	a = m.M
b6:
	hX = 0
	hY = a2
	hZ = 0
	h0 = ah
	goto aD
aS:
	ak = B
	R = g1
	S = g2
	al = a7
	bm = g3
	am = D
	T = g4
	an = C
	ao = a8
	U = 0
	V = g5
	goto e
aT:
	g1 = gX
	g2 = 0
	g3 = gY
	g4 = gZ
	g5 = g0
	goto aS
b:
	gX = aB
	gY = aC
	gZ = aD
	g0 = 0
	goto aT
aU:
	gW = 0
	aB = gW
	aC = 2080
	aD = gW
	goto b
r:
	aB = 0
	aC = bU
	aD = bV
	goto b
aV:
	gX = gT
	gY = gU
	gZ = 0
	g0 = gV
	goto aT
z:
	gS = m.G1
	Fn6231(m, gS+27054, 2059, gS+2714)
	a = m.M
	ad = 0
	goto m
bD:
	dZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dZ == 0 {
		goto b9
	}
	j0 = m.G20
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	j2 = m.Env.PyErr_GivenExceptionMatches(m, dZ, j1)
	a = m.M
	if j2 == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b9:
	d0 = Fn6234(m, cF)
	a = m.M
	if d0 == 0 {
		goto z
	}
	v = d0
	goto aj
bE:
	cG = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(v)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < d1 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = d1 + 1
ca:
	d2 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < d2 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = d2 + 1
cb:
	d3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < d3 {
		goto aW
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = d4
	if d4 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aW:
	d5 = b + 160
	aS = cG
	ar = cH
	d6 = 2
	goto bF
bH:
	ef = m.Env.PyErr_Occurred(m)
	a = m.M
	if ef == 0 {
		goto cc
	}
	j7 = m.G20
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = m.Env.PyErr_GivenExceptionMatches(m, ef, j8)
	a = m.M
	if j9 == 0 {
		goto au
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cc:
	eg = Fn6234(m, cI)
	a = m.M
	if eg == 0 {
		goto au
	}
	w = eg
	goto al
aX:
	dd = 2061
	de = 0
	gQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gQ {
		ch = dd
		ci = de
		goto n
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gR
	if gR != 0 {
		ch = dd
		ci = de
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	ch = dd
	ci = de
	goto n
bI:
	ej = m.Env.PyErr_Occurred(m)
	a = m.M
	if ej == 0 {
		goto cd
	}
	kc = m.G20
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	ke = m.Env.PyErr_GivenExceptionMatches(m, ej, kd)
	a = m.M
	if ke == 0 {
		goto aX
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cd:
	ek = Fn6234(m, cJ)
	a = m.M
	if ek == 0 {
		goto aX
	}
	as = ek
	goto am
bJ:
	er = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[28])))
	cK = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[77])))
	ki = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	aV = m.Env.X_PyDict_GetItem_KnownHash(m, kh, cK, ki)
	a = m.M
	if aV == 0 {
		goto ce
	}
	es = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < es {
		J = aV
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = es + 1
	J = aV
aY:
	ev = 0
	km = m.Env.PyObject_SetItem(m, i, J, g)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(J)))
	if km < ev {
		goto cf
	}
	if 1073741823 < bE {
		goto aZ
	}
	ew = bE + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ew
	if ew != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aZ:
	kn = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[81])))
	ko = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(ko)+72))
	if ey == 0 {
		goto cg
	}
	kp = m.T0[ey].(func(*base.Module, int32, int32) int32)(m, g, ex)
	a = m.M
	ae = kp
ch:
	ez = 2065
	if ae == 0 {
		hT = ez
		goto aF
	}
	eA = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[28])))
	cL = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[82])))
	ks = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, kr, cL, ks)
	a = m.M
	if aW == 0 {
		goto ci
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eB {
		at = aW
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = eB + 1
	at = aW
a0:
	kw = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eE {
		goto a1
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eF
	if eF != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
a1:
	eG = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eG {
		goto a2
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eH
	if eH != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
a2:
	if kw != at {
		goto cj
	}
	eI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eI {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eI + 1
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = p
	kx = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = g
	au = 0
	c = m.Env.PyObject_VectorcallMethod(m, ky, b+160, int32(-2147483646), au)
	a = m.M
	eJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eJ {
		goto a3
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eK
	if eK != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a3:
	if c != 0 {
		goto cl
	}
	do = 2066
	dp = au
	goto W
ce:
	et = m.Env.PyErr_Occurred(m)
	a = m.M
	if et == 0 {
		goto cm
	}
	kj = m.G20
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	kl = m.Env.PyErr_GivenExceptionMatches(m, et, kk)
	a = m.M
	if kl == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cm:
	eu = Fn6234(m, cK)
	a = m.M
	if eu == 0 {
		goto av
	}
	J = eu
	goto aY
cf:
	if bE <= 1073741823 {
		goto cn
	}
	bT = 0
	W = bT
	X = 2063
	Y = h
	Z = bT
	aa = ev
	ab = bT
	ac = bT
	goto a
cg:
	kq = m.Env.PyObject_GetAttr(m, g, ex)
	a = m.M
	ae = kq
	goto ch
ci:
	eC = m.Env.PyErr_Occurred(m)
	a = m.M
	if eC == 0 {
		goto co
	}
	kt = m.G20
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	kv = m.Env.PyErr_GivenExceptionMatches(m, eC, ku)
	a = m.M
	if kv == 0 {
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
co:
	eD = Fn6234(m, cL)
	a = m.M
	if eD == 0 {
		goto aG
	}
	at = eD
	goto a0
cp:
	aA = 0
	h1 = ay
	h2 = aA
	h3 = aA
	h4 = 2077
	h5 = aA
	h6 = f2
	h7 = az
	h8 = aA
	h9 = aA
	ia = aA
	goto aC
s:
	f5 = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[28])))
	c2 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[84])))
	lr = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	a9 = m.Env.X_PyDict_GetItem_KnownHash(m, lq, c2, lr)
	a = m.M
	if a9 == 0 {
		goto cq
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < f6 {
		E = a9
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = f6 + 1
	E = a9
a4:
	lv = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[85])))
	lw = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(lw)+72))
	if ga == 0 {
		goto cr
	}
	lx = m.T0[ga].(func(*base.Module, int32, int32) int32)(m, E, f9)
	a = m.M
	ai = lx
cs:
	gb = 2080
	if ai != 0 {
		goto ct
	}
	c3 = 0
	g1 = c3
	g2 = E
	g3 = gb
	g4 = c3
	g5 = c3
	goto aS
cj:
	k7 = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[81])))
	k8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(k8)+72))
	if fz == 0 {
		goto cu
	}
	k9 = m.T0[fz].(func(*base.Module, int32, int32) int32)(m, g, fy)
	a = m.M
	q = k9
cv:
	a2 = 2076
	if q == 0 {
		hT = a2
		goto aF
	}
	fA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fA {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = fA + 1
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = p
	lb = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = q
	bP = 0
	e = m.Env.PyObject_VectorcallMethod(m, lc, b+160, int32(-2147483646), bP)
	a = m.M
	fB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fB {
		goto Z
	}
	cW = fB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cW
	if cW != 0 {
		fD = cW
		goto cx
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fC {
		goto Z
	}
	fD = fC
cx:
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fE
	if fE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Z:
	if e == 0 {
		do = a2
		dp = bP
		goto W
	}
	fF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ld = m.G13
	if fF == ld {
		goto cy
	}
	le = m.G11
	if fF != le {
		goto cz
	}
	fG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fG != 2 {
		a3 = fG
		goto a5
	}
	fH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(fH)))
	fI = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < fI {
		fJ = fH
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = fI + 1
	lf = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fJ = lf
cA:
	cX = *(*int32)(unsafe.Add(a, uint32(fJ)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(cX)))
	if fK <= 1073741823 {
		fQ = bQ
		fR = fK
		c0 = cX
		goto a6
	}
	a4 = bQ
	a5 = cX
a7:
	fS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fS {
		ay = a4
		az = a5
		goto t
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fT
	if fT == 0 {
		fZ = a4
		f0 = e
		f1 = a5
		goto a8
	}
	ay = a4
	az = a5
t:
	f2 = 0
	f3 = m.Env.PyDict_New(m)
	a = m.M
	if f3 == f2 {
		goto cp
	}
	f4 = 0
	B = ay
	a7 = f4
	C = az
	a8 = f4
	D = f3
	goto s
cl:
	eL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kz = m.G13
	if eL == kz {
		goto cB
	}
	kA = m.G11
	if eL != kA {
		goto cC
	}
	eM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eM != 4 {
		aX = eM
		goto a9
	}
	eN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(eN)))
	eO = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < eO {
		cM = eN
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = eO + 1
	kB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cM = kB
cD:
	bG = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < eP {
		cN = cM
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = eP + 1
	kC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cN = kC
cE:
	bH = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	eQ = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < eQ {
		eR = cN
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = eQ + 1
	kD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eR = kD
cF:
	bI = *(*int32)(unsafe.Add(a, uint32(eR)+12))
	eS = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < eS {
		d = bF
		x = bH
		j = bG
		k = bI
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = eS + 1
	d = bF
	x = bH
	j = bG
	k = bI
c:
	e5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e5 {
		goto ba
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e6
	if e6 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ba:
	e7 = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[28])))
	cS = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[84])))
	kT = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, kS, cS, kT)
	a = m.M
	if a0 == 0 {
		goto cG
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e8 {
		y = a0
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = e8 + 1
	y = a0
bb:
	kX = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[87])))
	kY = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(kY)+72))
	if fc == 0 {
		goto cH
	}
	kZ = m.T0[fc].(func(*base.Module, int32, int32) int32)(m, y, fb)
	a = m.M
	ag = kZ
cI:
	fd = 2068
	if ag != 0 {
		goto cJ
	}
	fe = 0
	bg = fe
	bh = y
	bi = fd
	bj = au
	bk = fe
	goto f
cK:
	kL = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(kM)+112))
	av = m.T0[aY].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if av != 0 {
		goto cL
	}
	cR = 0
	b1 = kL + 29034
	b2 = cR
	b3 = cR
	b4 = cR
	goto o
u:
	cQ = 0
	hG = cQ
	hH = cQ
	hI = bN
	hJ = bO
	hK = cQ
	goto aI
cC:
	cP = 2067
	f = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if f != 0 {
		goto cK
	}
	bN = cP
	bO = au
	goto u
cM:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eX = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < eX {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = eX + 1
cN:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eY = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < eY {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = eY + 1
cO:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eZ = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < eZ {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = eZ + 1
cP:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e0 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < e0 {
		d = bJ
		x = bL
		j = bK
		k = bM
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = e0 + 1
	d = bJ
	x = bL
	j = bK
	k = bM
	goto c
a9:
	if aX < 5 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	kE = m.G1
	kF = m.G34
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	kH = m.Env.PyErr_Format(m, kG, kE+106052, b)
	a = m.M
	bN = 2067
	bO = au
	goto u
cB:
	eT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eT == 4 {
		goto cM
	}
	aX = eT
	goto a9
cQ:
	cO = 0
	eU = 2067
	if aX < cO {
		bN = eU
		bO = cO
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aX
	eV = m.G1
	if aX == 1 {
		goto cR
	}
	eW = 29034
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eV + eW
	kI = m.G34
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	kK = m.Env.PyErr_Format(m, kJ, eV+55203, b+16)
	a = m.M
	bN = eU
	bO = cO
	goto u
cR:
	eW = 106588
	goto cS
cL:
	kN = m.G1
	e1 = 0
	af = m.T0[aY].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if af == 0 {
		b1 = kN + 106588
		b2 = 0
		b3 = 1
		b4 = e1
		goto o
	}
	kO = m.G1
	aw = m.T0[aY].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if aw == 0 {
		b1 = kO + 29034
		b2 = af
		b3 = 2
		b4 = e1
		goto o
	}
	kP = m.G1
	aZ = m.T0[aY].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if aZ == 0 {
		b1 = kP + 29034
		b2 = af
		b3 = 3
		b4 = aw
		goto o
	}
	e2 = 0
	kQ = m.T0[aY].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	kR = Fn6716(m, kQ, 4)
	a = m.M
	if !(e2 <= kR) {
		hM = af
		hN = aZ
		hO = cP
		hP = e2
		hQ = av
		hR = f
		hS = aw
		goto aH
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < e3 {
		d = av
		x = aw
		j = af
		k = aZ
		goto c
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = e4
	if e4 != 0 {
		d = av
		x = aw
		j = af
		k = aZ
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = av
	x = aw
	j = af
	k = aZ
	goto c
cG:
	e9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e9 == 0 {
		goto cT
	}
	kU = m.G20
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	kW = m.Env.PyErr_GivenExceptionMatches(m, e9, kV)
	a = m.M
	if kW == 0 {
		goto aK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cT:
	fa = Fn6234(m, cS)
	a = m.M
	if fa == 0 {
		goto aK
	}
	y = fa
	goto bb
cH:
	k0 = m.Env.PyObject_GetAttr(m, y, fb)
	a = m.M
	ag = k0
	goto cI
cJ:
	ff = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ff {
		goto bc
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fg
	if fg != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bc:
	fh = 0
	fi = Fn6822(m, d, ag)
	a = m.M
	if !(fh <= fi) {
		fj = 0
		bg = fj
		bh = fj
		bi = fd
		bj = fh
		bk = ag
		goto f
	}
	fk = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fk {
		goto bd
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fl
	if fl != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bd:
	t = m.Env.PyDict_New(m)
	a = m.M
	if fi == 0 {
		goto cU
	}
	fm = 2069
	cT = 0
	if t == cT {
		dk = fm
		dl = cT
		goto X
	}
	cU = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if cU != 0 {
		goto cV
	}
	fn = 0
	bg = fn
	bh = fn
	bi = fm
	bj = cT
	bk = t
	goto f
cU:
	cV = 2072
	a1 = 0
	if t == a1 {
		dk = cV
		dl = a1
		goto X
	}
	k1 = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[88])))
	z = Fn6204(m, k2)
	a = m.M
	if z != 0 {
		goto cW
	}
	fp = 0
	bX = fp
	bY = a1
	bZ = fp
	goto p
cV:
	fo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fo {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fo + 1
cX:
	*(*int32)(unsafe.Add(a, uint32(cU)+16)) = d
	L = d
	N = c
	O = 0
	P = j
	Q = k
	df = cU
	hc = t
	goto aL
cW:
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		bX = 0
		bY = a1
		bZ = z
		goto p
	}
	k3 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[89])))
	ax = Fn6204(m, k4)
	a = m.M
	if ax == 0 {
		bX = A
		bY = a1
		bZ = z
		goto p
	}
	fq = 0
	k5 = m.Env.PyDict_SetItem(m, A, ax, c)
	a = m.M
	if !(fq <= k5) {
		ak = d
		R = A
		S = t
		al = c
		bm = cV
		am = 0
		T = ax
		an = j
		ao = k
		U = fq
		V = z
		goto e
	}
	fr = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fr {
		goto be
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fs
	if fs != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
be:
	ft = 0
	k6 = m.Env.PyDict_SetItem(m, t, z, A)
	a = m.M
	if k6 < ft {
		bX = A
		bY = ft
		bZ = z
		goto p
	}
	fu = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fu {
		goto bf
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fv
	if fv != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bf:
	fw = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fw {
		B = d
		a7 = c
		C = j
		a8 = k
		D = t
		goto s
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fx
	if fx != 0 {
		B = d
		a7 = c
		C = j
		a8 = k
		D = t
		goto s
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	B = d
	a7 = c
	C = j
	a8 = k
	D = t
	goto s
cu:
	la = m.Env.PyObject_GetAttr(m, g, fy)
	a = m.M
	q = la
	goto cv
a8:
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
	ay = fZ
	az = f1
	goto t
cz:
	l = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if l == 0 {
		bW = bP
		goto q
	}
	fU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fU {
		goto bg
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fV
	if fV != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bg:
	ln = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(ln)+112))
	ah = m.T0[c1].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if ah != 0 {
		goto cY
	}
	g6 = 0
	goto aQ
a6:
	*(*int32)(unsafe.Add(a, uint32(c0))) = fR + 1
	a4 = fQ
	a5 = c0
	goto a7
cZ:
	bR = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fO = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < fO {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = fO + 1
c0:
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	fP = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741824 <= fP {
		a4 = bR
		a5 = cZ
		goto a7
	}
	fQ = bR
	fR = fP
	c0 = cZ
	goto a6
a5:
	if a3 < 3 {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	lg = m.G1
	lh = m.G34
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	lj = m.Env.PyErr_Format(m, li, lg+106052, b+48)
	a = m.M
	bW = bP
	goto q
cy:
	fL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fL == 2 {
		goto cZ
	}
	a3 = fL
	goto a5
c1:
	cY = 0
	if a3 < cY {
		bW = cY
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a3
	fM = m.G1
	if a3 == 1 {
		goto c2
	}
	fN = 29034
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fM + fN
	lk = m.G34
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	lm = m.Env.PyErr_Format(m, ll, fM+55203, b+64)
	a = m.M
	bW = cY
	goto q
c2:
	fN = 106588
	goto c3
cY:
	a6 = m.T0[c1].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if a6 == 0 {
		g6 = 1
		goto aQ
	}
	fW = 0
	lo = m.T0[c1].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	lp = Fn6716(m, lo, 2)
	a = m.M
	if !(fW <= lp) {
		dq = a6
		dr = fW
		ds = a2
		dt = l
		du = ah
		goto V
	}
	fX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fX {
		ay = ah
		az = a6
		goto t
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fY
	if fY != 0 {
		ay = ah
		az = a6
		goto t
	}
	fZ = ah
	f0 = l
	f1 = a6
	goto a8
cq:
	f7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f7 == 0 {
		goto c4
	}
	ls = m.G20
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	lu = m.Env.PyErr_GivenExceptionMatches(m, f7, lt)
	a = m.M
	if lu == 0 {
		goto aU
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c4:
	f8 = Fn6234(m, c2)
	a = m.M
	if f8 == 0 {
		goto aU
	}
	E = f8
	goto a4
cr:
	ly = m.Env.PyObject_GetAttr(m, E, f9)
	a = m.M
	ai = ly
	goto cs
ct:
	gc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gc {
		goto bh
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gd
	if gd != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bh:
	ge = 0
	gf = Fn6822(m, B, ai)
	a = m.M
	if gf < ge {
		aB = ai
		aC = gb
		aD = ge
		goto b
	}
	gg = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gg {
		goto bi
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gh
	if gh != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bi:
	if gf == 0 {
		goto g
	}
	gi = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gi {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = gi + 1
c5:
	gj = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = lz
	lA = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = p
	bS = 0
	n = m.Env.PyObject_VectorcallMethod(m, lA, b+160, int32(-2147483646), bS)
	a = m.M
	gk = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gk {
		goto bj
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gl
	if gl != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bj:
	c4 = 2081
	if n == 0 {
		bU = c4
		bV = bS
		goto r
	}
	lB = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[91])))
	lC = m.G5
	if ba != lC {
		goto c6
	}
	lD = m.G5
	if n != lD {
		goto v
	}
	bb = 1
w:
	gq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gq {
		goto bk
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gr
	if gr != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bk:
	if bb == 0 {
		goto g
	}
	c7 = 2082
	lN = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[92])))
	K = Fn6204(m, lO)
	a = m.M
	if K == 0 {
		bU = c7
		bV = bS
		goto r
	}
	lP = *(*int32)(unsafe.Add(a, uint32(K)+4))
	lQ = m.G32
	if lP == lQ {
		goto c7
	}
	gw = b + 164
	bc = K
	da = 0
	gx = -2147483647
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = da
	u = Fn6211(m, bc, gw, gx, 0)
	a = m.M
	Fn6136(m, da)
	a = m.M
	gy = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gy {
		goto bl
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gz
	if gz != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bl:
	db = 0
	if u == db {
		bU = c7
		bV = db
		goto r
	}
	lR = m.G26
	if u == lR {
		goto bm
	}
	lS = m.G14
	if u == lS {
		goto bm
	}
	lT = m.G5
	if u != lT {
		goto c9
	}
bm:
	lU = m.G26
	gC = base.B2i32(u == lU)
da:
	gD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gD {
		goto bn
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gE
	if gE != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bn:
	if gC == 0 {
		goto g
	}
	gF = *(*int32)(unsafe.Add(a, uint32(C)+4))
	lV = m.G9
	lW = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[93])))
	if gF == lV {
		goto db
	}
	lX = m.G10
	if gF != lX {
		goto dc
	}
db:
	lY = Fn6774(m, C, gG)
	a = m.M
	aj = lY
dd:
	gH = 2084
	if aj == 0 {
		bU = gH
		bV = db
		goto r
	}
	gI = 0
	l4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[93])))
	l6 = m.Env.PyDict_SetItem(m, D, l5, aj)
	a = m.M
	if l6 < gI {
		aB = aj
		aC = gH
		aD = gI
		goto b
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gJ {
		goto g
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gK
	if gK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
g:
	dc = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if dc != 0 {
		goto de
	}
	gL = 0
	aB = gL
	aC = 2085
	aD = gL
	goto b
df:
	lM = m.Env.PyUnicode_Equal(m, n, ba)
	a = m.M
	bb = base.B2i32(lM != 0)
	goto w
v:
	F = m.Env.PyObject_RichCompare(m, n, ba, int32(2))
	a = m.M
	if F == 0 {
		aB = n
		aC = c4
		aD = bS
		goto b
	}
	lH = m.G26
	if F == lH {
		goto bo
	}
	lI = m.G14
	if F == lI {
		goto bo
	}
	lJ = m.G5
	if F != lJ {
		goto dg
	}
bo:
	lK = m.G26
	c6 = base.B2i32(F == lK)
dh:
	gm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gm {
		goto bp
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gn
	if gn != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bp:
	gp = 0
	if gp <= c6 {
		bb = c6
		goto w
	}
	gT = n
	gU = c4
	gV = gp
	goto aV
c6:
	c5 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	lE = m.G25
	if c5 == lE {
		goto v
	}
	lF = m.G27
	if c5 != lF {
		goto di
	}
	if n != ba {
		goto v
	}
	bb = 1
	goto w
di:
	lG = m.G33
	if c5 != lG {
		goto v
	}
	if n != ba {
		goto df
	}
	bb = 1
	goto w
dg:
	lL = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	c6 = lL
	goto dh
c7:
	c8 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	gs = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < gs {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = gs + 1
dj:
	gt = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < gt {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = gt + 1
dk:
	gu = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gu {
		goto bq
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gv
	if gv != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bq:
	gw = b + 160
	bc = c8
	da = c9
	gx = 2
	goto c8
c9:
	gA = 0
	gB = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if gB < gA {
		gT = u
		gU = c7
		gV = gA
		goto aV
	}
	gC = gB
	goto da
dc:
	lZ = m.Env.PyObject_GetItem(m, C, gG)
	a = m.M
	aj = lZ
	goto dd
de:
	gM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gM {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = gM + 1
dl:
	*(*int32)(unsafe.Add(a, uint32(dc)+16)) = B
	gN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gN {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = gN + 1
dm:
	L = B
	N = a7
	O = D
	P = C
	Q = a8
	df = dc
	hc = D
	goto aL
cn:
	gO = bE + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gO
	r = 0
	gP = 2063
	if gO == r {
		dE = r
		dF = J
		dG = gP
		dH = h
		dI = r
		dJ = r
		dK = r
		dL = r
		goto G
	}
	W = r
	X = gP
	Y = h
	Z = r
	aa = r
	ab = r
	ac = r
	goto a
b7:
	ha = 106588
	goto b8
b1:
	hf = m.Env.PyErr_Occurred(m)
	a = m.M
	if hf == 0 {
		goto br
	}
	md = m.G20
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	mf = m.Env.PyErr_GivenExceptionMatches(m, hf, me)
	a = m.M
	if mf != 0 {
		goto dn
	}
	bs = L
	bt = N
	bu = 2087
	bv = O
	bw = P
	bx = Q
	goto l
br:
	hg = Fn6234(m, dg)
	a = m.M
	if hg != 0 {
		o = hg
		goto aM
	}
	bs = L
	bt = N
	bu = 2087
	bv = O
	bw = P
	bx = Q
	goto l
dn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto br
bs:
	hA = *(*int32)(unsafe.Add(a, uint32(o)))
	if hA <= 1073741823 {
		goto do
	}
	W = L
	X = 2088
	Y = h
	Z = N
	aa = O
	ab = P
	ac = Q
	goto a
b2:
	hj = m.Env.PyErr_Occurred(m)
	a = m.M
	if hj == 0 {
		goto dp
	}
	mi = m.G20
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	mk = m.Env.PyErr_GivenExceptionMatches(m, hj, mj)
	a = m.M
	if mk == 0 {
		goto bs
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dp:
	hk = Fn6234(m, dh)
	a = m.M
	if hk == 0 {
		goto bs
	}
	aE = hk
	goto aN
b3:
	di = *(*int32)(unsafe.Add(a, uint32(o)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(o)+12))
	hl = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < hl {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = hl + 1
dq:
	hm = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < hm {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = hm + 1
dr:
	hn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hn {
		goto bt
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ho
	if ho != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bt:
	bf = di
	aF = dj
	hp = b + 160
	hq = 4
	goto b4
b5:
	hy = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < hy {
		goto bu
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = hz
	if hz != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
bu:
	aK = L
	aL = h
	aM = df
	aN = N
	aO = O
	aP = P
	aQ = Q
	goto aq
do:
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hB
	hC = 2088
	if hB != 0 {
		W = L
		X = hC
		Y = h
		Z = N
		aa = O
		ab = P
		ac = Q
		goto a
	}
	dE = L
	dF = o
	dG = hC
	dH = h
	dI = N
	dJ = O
	dK = P
	dL = Q
	goto G
bU:
	dw = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < ip {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = ip + 1
ds:
	bn = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if bn != 0 {
		goto dt
	}
	dx = 0
bv:
	H = dw
	I = dx
	dy = G
	goto bV
dt:
	iq = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < iq {
		dx = bn
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = iq + 1
	dx = bn
	goto bv
aa:
	i2 = *(*int32)(unsafe.Add(a, uint32(aG)+92))
	cd = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = dy
	if cd == 0 {
		goto ab
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < i3 {
		goto ab
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = i4
	if i4 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
ab:
	if H == 0 {
		goto ac
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < i5 {
		goto ac
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = i6
	if i6 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ac:
	if I == 0 {
		goto ad
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < i7 {
		goto ad
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = i8
	if i8 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ad:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if ce == 0 {
		goto ae
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < i9 {
		goto ae
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = ja
	if ja != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
ae:
	jb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = jb
	cf = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cf == jb {
		goto af
	}
	jc = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < jc {
		goto af
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = jd
	if jd != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
af:
	je = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = je
	cg = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if cg == je {
		goto ag
	}
	jf = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < jf {
		goto ag
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = jg
	if jg != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
ag:
	jh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = jh
	if cb == jh {
		W = ak
		X = cc
		Y = h
		Z = al
		aa = am
		ab = an
		ac = ao
		goto a
	}
	cj = ak
	ck = cb
	cl = cc
	cm = h
	cn = al
	co = am
	cp = an
	cq = ao
	goto at
O:
	cb = 0
	cc = 2087
	goto aa
bW:
	iu = m.Env.PyErr_Occurred(m)
	a = m.M
	if iu == 0 {
		goto du
	}
	mv = m.G20
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	mx = m.Env.PyErr_GivenExceptionMatches(m, iu, mw)
	a = m.M
	if mx == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
du:
	iv = Fn6234(m, dz)
	a = m.M
	if iv == 0 {
		goto O
	}
	s = iv
	goto aw
bX:
	iy = m.Env.PyErr_Occurred(m)
	a = m.M
	if iy == 0 {
		goto bw
	}
	mA = m.G20
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	mC = m.Env.PyErr_GivenExceptionMatches(m, iy, mB)
	a = m.M
	if mC != 0 {
		goto dv
	}
	cb = s
	cc = 2088
	goto aa
bw:
	iz = Fn6234(m, dA)
	a = m.M
	if iz != 0 {
		aH = iz
		goto ax
	}
	cb = s
	cc = 2088
	goto aa
dv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bw
bY:
	dB = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(s)+12))
	iA = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < iA {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = iA + 1
dw:
	iB = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < iB {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = iB + 1
dx:
	iC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < iC {
		goto bx
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = iD
	if iD != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bx:
	bq = dB
	aI = dC
	iE = b + 160
	iF = 4
	goto bZ
}
func Fn12373(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aY, n8, b, fi, n9, oa, fj, fk, bH, fl, ob, fm, cG, fn, fo, bI int32
	var oc, od, oe, of, dF, fp, fq, fr, og, oh, oi, cH, fs, cI, ft, I int32
	var cJ, oj, dG, cK, dH, Q, ok, ol, fu, fv, g, c, bJ, f, aZ, fw int32
	var om, on, a0, dI, fx, fy, fz, oo, op, oq, or, os, ot, ou, ov, fA int32
	var fB, ow, ar, bK, fC, dJ, ox, oy, bL, oz, ad, fD, fE, fF, fG, as int32
	var fH, oA, oB, oC, oD, oE, fI, fJ, fK, oF, oG, a1, dK, fL, fM, fN int32
	var oH, oI, oJ, oK, oL, oM, oN, oO, fO, fP, oP, a2, a3, oQ, oR, bM int32
	var bN, fQ, fR, dL, dM, fS, fT, ae, cL, at, cM, N, fU, fV, fW, fX int32
	var fY, fZ, f0, f1, f2, oS, oT, E, f3, dN, f4, f5, f6, cN, f7, f8 int32
	var f9, oU, oV, a4, dO, ga, gb, gc, oW, oX, oY, oZ, o0, o1, o2, o3 int32
	var gd, ge, o4, au, bO, gf, dP, o5, o6, bP, o7, dQ, gg, gh, gi, gj int32
	var gk, gl, F, A, o8, gm, o9, pa, pb, pc, bQ, dR, gn, gp, pd, pe int32
	var pf, pg, ph, pi, gq, gr, pj, pk, pl, pm, pn, gs, po, gt, pp, bR int32
	var gu, pq, gv, pr, gw, ps, pt, cO, cP, gx, gy, gz, gA, a5, bS, gB int32
	var gC, dS, gD, gE, gF, gG, gH, gI, gJ, a6, gK, pu, pv, a7, dT, gL int32
	var gM, gN, pw, px, py, pz, pA, pB, pC, pD, gO, gP, pE, av, gQ, bT int32
	var gR, bU, cQ, gS, gT, pF, gU, pG, gV, pH, pI, h, bV, dU, dV, a8 int32
	var a9, x, ba, aw, pJ, dW, ax, pK, gW, dX, gX, dY, gY, pL, bb, X int32
	var Y, gZ, pM, pN, bc, bd, g0, g1, dZ, d0, g2, g3, cR, cS, ay, af int32
	var B, g4, g5, g6, g7, g8, pO, pP, g9, ha, cT, hb, pQ, hc, d1, hd int32
	var he, bW, d2, pR, pS, pT, pU, d3, hf, hg, pV, pW, pX, bX, hh, d4 int32
	var hi, d5, hj, hk, J, hl, hm, d6, pY, d7, R, hn, ho, hp, hq, pZ int32
	var hr, hs, p0, p1, p2, ht, hu, p3, p4, hv, hw, j, hx, hy, i, hz int32
	var hA, hB, hC, hD, hE, hF, hG, hH, p5, p6, cU, cV, hI, hJ, hK, az int32
	var S, hL, cW, hM, hN, hO, cX, hP, hQ, hR, hS, hT, hU, p7, cY, aA int32
	var ag, p8, hV, p9, qa, qb, qc, qd, d8, hW, d9, hX, qe, hY, ea, hZ int32
	var qf, qg, eb, h0, Z, h1, h2, qh, ec, qi, bY, h3, h4, qj, qk, ql int32
	var h5, be, bf, h6, h7, ed, ee, h8, h9, aB, ah, cZ, c0, bZ, ia, ib int32
	var ic, id, ef, ie, ig, ih, qm, qn, bg, eg, ii, ij, ik, qo, qp, qq int32
	var qr, qs, qt, qu, qv, il, im, qw, aC, in, io, eh, qx, qy, b0, qz int32
	var T, ip, iq, ei, ir, is, it, iu, aD, iv, qA, qB, qC, qD, qE, iw int32
	var ix, iy, qF, qG, bh, ej, iz, iA, iB, qH, qI, qJ, qK, qL, qM, qN int32
	var qO, iC, iD, qP, bi, bj, qQ, qR, b1, b2, iE, iF, ek, el, iG, iH int32
	var c1, aE, c2, ai, O, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, qS, qT int32
	var C, iR, em, iS, iT, iU, iV, iW, iX, iY, qU, qV, bk, en, iZ, i0 int32
	var i1, qW, qX, qY, qZ, q0, q1, q2, q3, i2, i3, q4, aF, b3, i4, eo int32
	var q5, q6, b4, q7, b5, i5, i6, i7, i8, i9, ja, D, d, jb, q8, q9 int32
	var bl, ep, jc, ra, rb, rc, rd, re, jd, je, jf, rf, rg, rh, ri, rj int32
	var rk, rl, rm, jg, jh, rn, aG, e, ji, jj, ro, jk, rp, rq, rr, rs int32
	var b6, eq, jl, jm, rt, jn, ru, rv, rw, rx, ry, jo, rz, jp, rA, b7 int32
	var jq, rB, jr, rC, js, rD, rE, rF, b8, er, jt, ju, rG, jv, rH, rI int32
	var rJ, rK, rL, jw, rM, jx, rN, b9, jy, rO, jz, rP, rQ, rR, jA, rS int32
	var rT, jB, es, rU, jC, jD, rV, rW, rX, rY, rZ, r0, r1, r2, jE, jF int32
	var r3, P, jG, jH, aH, r4, et, aI, r5, jI, eu, jJ, ev, jK, r6, aJ int32
	var K, G, jL, jM, jN, jO, r7, r8, r9, sa, aj, jP, ak, jQ, jR, jS int32
	var jT, sb, sc, bm, ew, jU, jV, jW, sd, se, sf, sg, sh, si, sj, sk int32
	var jX, jY, sl, aK, y, jZ, j0, j1, j2, j3, j4, j5, sm, sn, so, sp int32
	var al, j6, j7, j8, j9, ka, kb, sq, sr, bn, ex, kc, kd, ke, ss, st int32
	var su, sv, sw, sx, sy, sz, kf, kg, sA, bo, bp, sB, sC, sD, bq, ca int32
	var kh, ki, ey, ez, kj, kk, am, c3, aL, c4, U, kl, km, kn, ko, kp int32
	var kq, kr, ks, kt, sE, sF, eA, ku, eB, kv, kw, kx, ky, kz, z, kA int32
	var sG, sH, br, eC, kB, kC, kD, sI, sJ, sK, sL, sM, sN, sO, sP, kE int32
	var kF, sQ, aM, kG, kH, eD, sR, kI, sS, cb, sT, cc, kJ, kK, eE, kL int32
	var kM, kN, kO, kP, kQ, kR, kS, kT, kU, sU, sV, sW, sX, sY, eF, H int32
	var aa, L, c5, kV, kW, kX, kY, kZ, c6, k0, k1, k2, c7, k3, k4, k5 int32
	var cd, sZ, aN, an, s0, k6, s1, s2, s3, s4, s5, eG, k7, eH, k8, s6 int32
	var k9, eI, la, s7, s8, eJ, s9, c8, lb, c9, lc, ld, le, da, lf, lg int32
	var lh, li, lj, lk, db, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, ao int32
	var k, ta, lv, eK, tb, tc, td, te, ce, eL, lw, lx, tf, ly, tg, th int32
	var ti, tj, tk, lz, tl, lA, tm, cf, lB, tn, lC, dc, eM, to, tp, ab int32
	var cg, tq, tr, bs, ch, lD, lE, eN, eO, lF, lG, aO, dd, ci, de, ts int32
	var tt, cj, lH, lI, eP, df, lJ, lK, bt, bu, dg, tu, tv, ap, lL, tw int32
	var tx, ck, ty, tz, tA, tB, bv, cl, lM, lN, eQ, eR, lO, lP, aP, cm int32
	var dh, di, tC, tD, bw, lQ, lR, lS, lT, eS, lU, lV, lW, lX, eT, tE int32
	var lY, tF, tG, bx, by, lZ, l5, eU, eV, l6, l7, aQ, cn, dj, dk, l8 int32
	var l9, ma, mb, mc, md, bz, dl, me, mf, mg, mh, mi, mj, mk, ml, mm int32
	var eW, eX, V, mn, tH, dm, mo, tI, mp, mq, tJ, tK, eY, bA, tL, tM int32
	var eZ, e0, mr, ms, mt, mu, co, bB, mv, mw, tN, tO, cp, mx, my, mz int32
	var mA, mB, mC, cq, tP, mD, mE, W, cr, dn, mF, mG, mH, ac, mI, tQ int32
	var mJ, mK, mL, e1, mM, cs, mN, e2, mO, ct, mP, cu, mQ, mR, mS, do int32
	var mT, mU, mV, mW, mX, mY, bC, dp, dq, tR, tS, dr, mZ, m0, m1, m2 int32
	var m3, m4, e3, cv, m5, ds, m6, m7, m8, m9, na, nb, nc, nd, ne, nf int32
	var e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, cw, l, n, o, p int32
	var q, r, s, t, u, v, w, ng, nh, ni, ff, tT, nj, nk, tU, tV int32
	var tW, bD, bE, aq, aR, dt, du, fg, bF, bG, dv, dw, dx, dy, dz, dA int32
	var nl, nm, dB, nn, no, dC, np, nq, nr, ns, nt, nu, nv, fh, cx, cy int32
	var cz, cA, cB, cC, cD, cE, cF, nw, nx, dD, dE, aS, aT, aU, aV, aW int32
	var aX, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ int32
	var tX, tY, nK, nL, tZ, t0, nM, nN, t1, t2, nO, nP, t3, t4, nQ, nR int64
	var t5, t6, nS, nT, t7, t8, nU, nV, t9, ua, nW, nX, ub, uc, nY, nZ int64
	var ud, ue, n0, n1, uf, ug, n2, n3, uh, ui, n4, n5, uj, uk, n6, n7 int64
	var ul, um, un, uo, up, uq, ur, us, ut, uu, uv, uw float64
	_, _, _, _, _, _, _, _, _, _, _, _ = of, oi, oE, pi, pU, pX, p2, qE, re, sY, tS, tW
	aY = 0
	n8 = m.G0
	b = n8 - 224
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aY
	fi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n9 = m.G13
	if fi == n9 {
		goto cy
	}
	oa = m.G11
	if fi != oa {
		goto cz
	}
	fj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if fj != 2 {
		bI = fj
		goto a1
	}
	fk = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < fl {
		fm = fk
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = fl + 1
	ob = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fm = ob
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bH
	cG = *(*int32)(unsafe.Add(a, uint32(fm)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < fn {
		g = cG
		c = bH
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = fn + 1
	g = cG
	c = bH
u:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bJ
	f = m.Env.PyList_New(m, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	if f != 0 {
		goto cB
	}
	aZ = 0
	l = b
	n = c
	o = g
	p = 223
	q = bJ
	r = aZ
	s = aZ
	t = aZ
	u = aZ
	v = aZ
	w = aZ
a:
	aR = l
	dt = n
	du = o
	fg = p
	bF = q
	bG = r
	dv = s
	dw = t
	dx = u
	dy = v
	dz = w
a2:
	dA = *(*int32)(unsafe.Add(a, uint32(aR)+220))
	if dA == 0 {
		goto E
	}
	nl = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < nl {
		goto E
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = nm
	if nm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
E:
	dB = *(*int32)(unsafe.Add(a, uint32(aR)+216))
	if dB == 0 {
		goto F
	}
	nn = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < nn {
		goto F
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = no
	if no != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
F:
	dC = *(*int32)(unsafe.Add(a, uint32(aR)+212))
	if dC == 0 {
		goto G
	}
	np = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < np {
		goto G
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = nq
	if nq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
G:
	if bG == 0 {
		goto H
	}
	nr = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < nr {
		goto H
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = ns
	if ns != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
H:
	if bF == 0 {
		goto I
	}
	nt = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < nt {
		goto I
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = nu
	if nu != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
I:
	nv = m.G1
	Fn12266(m, nv+4631, fg, nv+2383)
	a = m.M
	fh = 0
	if dt == fh {
		dD = fh
		dE = aR
		aS = du
		aT = dv
		aU = dw
		aV = dx
		aW = dy
		aX = dz
		goto J
	}
	cx = fh
	cy = aR
	cz = dt
	cA = du
	cB = dv
	cC = dw
	cD = dx
	cE = dy
	cF = dz
a3:
	nw = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < nw {
		dD = cx
		dE = cy
		aS = cA
		aT = cB
		aU = cC
		aV = cD
		aW = cE
		aX = cF
		goto J
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = nx
	if nx != 0 {
		dD = cx
		dE = cy
		aS = cA
		aT = cB
		aU = cC
		aV = cD
		aW = cE
		aX = cF
		goto J
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
	dD = cx
	dE = cy
	aS = cA
	aT = cB
	aU = cC
	aV = cD
	aW = cE
	aX = cF
J:
	if aS == 0 {
		goto K
	}
	ny = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ny {
		goto K
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = nz
	if nz != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
K:
	if aX == 0 {
		goto L
	}
	nA = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < nA {
		goto L
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = nB
	if nB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
L:
	if aW == 0 {
		goto M
	}
	nC = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < nC {
		goto M
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = nD
	if nD != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
M:
	if aV == 0 {
		goto N
	}
	nE = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < nE {
		goto N
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = nF
	if nF != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
N:
	if aU == 0 {
		goto O
	}
	nG = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < nG {
		goto O
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = nH
	if nH != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
O:
	if aT == 0 {
		goto P
	}
	nI = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < nI {
		goto P
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = nJ
	if nJ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
P:
	m.G0 = dE + 224
	return dD
e:
	aq = 0
	aR = b
	dt = aq
	du = bD
	fg = bE
	bF = aq
	bG = aq
	dv = aq
	dw = aq
	dx = aq
	dy = aq
	dz = aq
	goto a2
a4:
	nh = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < nh {
		goto a5
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ni
	if ni != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a5:
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ff
	tT = Fn12356(m)
	a = m.M
	if tT != 0 {
		bD = ff
		bE = cJ
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ng
	nj = m.G1
	if cK != 0 {
		goto cC
	}
	nk = 29034
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = nj + nk
	tU = m.G34
	tV = *(*int32)(unsafe.Add(a, uint32(tU)))
	tW = m.Env.PyErr_Format(m, tV, nj+55203, b+160)
	a = m.M
	bD = ff
	bE = cJ
	goto e
cz:
	I = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = I
	cJ = 222
	if I != 0 {
		goto cE
	}
	bD = 0
	bE = cJ
	goto e
cF:
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fs = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < fs {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = fs + 1
cG:
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ft = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < ft {
		g = cI
		c = cH
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = ft + 1
	g = cI
	c = cH
	goto u
a1:
	if bI < 3 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 2
	oc = m.G1
	od = m.G34
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	of = m.Env.PyErr_Format(m, oe, oc+106052, b+128)
	a = m.M
	bD = 0
	bE = 222
	goto e
cy:
	fo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if fo == 2 {
		goto cF
	}
	bI = fo
	goto a1
cH:
	dF = 0
	fp = 222
	if bI < dF {
		bD = dF
		bE = fp
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bI
	fq = m.G1
	if bI != 0 {
		goto cI
	}
	fr = 29034
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fq + fr
	og = m.G34
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	oi = m.Env.PyErr_Format(m, oh, fq+55203, b+144)
	a = m.M
	bD = dF
	bE = fp
	goto e
cI:
	fr = 106588
	goto cJ
cE:
	oj = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(oj)+112))
	cK = m.T0[dG].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cK
	if cK == 0 {
		ng = 0
		goto a4
	}
	dH = m.T0[dG].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dH
	if dH == 0 {
		ng = 1
		goto a4
	}
	Q = 0
	ok = m.T0[dG].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	ol = Fn12357(m, ok)
	a = m.M
	if ol < Q {
		aR = b
		dt = Q
		du = Q
		fg = cJ
		bF = Q
		bG = Q
		dv = Q
		dw = Q
		dx = Q
		dy = Q
		dz = Q
		goto a2
	}
	fu = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fu {
		goto a6
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fv
	if fv != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	g = dH
	c = cK
	goto u
cB:
	fw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	om = m.G27
	on = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[94])))
	if fw != om {
		goto cK
	}
	dI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dI&1 == 0 {
		goto cL
	}
	fx = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fx {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = fx + 1
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = a0
	bK = a0
cN:
	fC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(fC)+56))
	if dJ == 0 {
		goto a7
	}
	ox = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	if ox == 0 {
		goto a7
	}
	oy = m.G5
	bL = m.Env.PySlice_New(m, g, bK, oy)
	a = m.M
	if bL == 0 {
		goto a8
	}
	oz = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	ad = m.T0[oz].(func(*base.Module, int32, int32) int32)(m, c, bL)
	a = m.M
	fD = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < fD {
		goto a9
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = fE
	if fE != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ad
	if ad == 0 {
		fe = bJ
		goto Q
	}
	fF = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < fF {
		goto ba
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = fG
	if fG != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
ba:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = as
	fH = m.Env.PySequence_Contains(m, l4, ad)
	a = m.M
	if as <= fH {
		goto cO
	}
	e9 = g
	fa = 225
	fb = 0
	fc = as
bb:
	fd = 0
	l = b
	n = c
	o = e9
	p = fa
	q = fb
	r = fc
	s = fd
	t = fd
	u = fd
	v = ad
	w = f
	goto a
Q:
	cw = 0
	l = b
	n = c
	o = g
	p = 224
	q = fe
	r = cw
	s = cw
	t = cw
	u = cw
	v = cw
	w = f
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ar
	if ar == 0 {
		fe = bJ
		goto Q
	}
	bK = ar
	goto cN
cP:
	fA = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if fy != 0 {
		goto cQ
	}
	fB = fA
cR:
	ow = m.Env.PyLong_FromLong(m, fB+1)
	a = m.M
	ar = ow
	goto h
cK:
	ot = m.G25
	if fw != ot {
		goto cS
	}
	ul = *(*float64)(unsafe.Add(a, uint32(g)+8))
	ou = m.Env.PyFloat_FromDouble(m, base.F64_add(ul, float64(1)))
	a = m.M
	ar = ou
	goto h
cL:
	fy = dI & 2
	fz = int32(uint32(dI) >> 3)
	if fz == 1 {
		goto cP
	}
	if fz != 2 {
		goto cT
	}
	tX = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	tY = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	nK = tX<<30 | tY
	if fy != 0 {
		goto cU
	}
	nL = nK
cV:
	oo = m.Env.PyLong_FromLongLong(m, nL+1)
	a = m.M
	ar = oo
	goto h
cT:
	op = m.G27
	oq = *(*int32)(unsafe.Add(a, uint32(op)+48))
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	os = m.T0[or].(func(*base.Module, int32, int32) int32)(m, g, a0)
	a = m.M
	ar = os
	goto h
cU:
	nL = 0 - nK
	goto cV
cS:
	ov = m.Env.PyNumber_Add(m, g, a0)
	a = m.M
	ar = ov
	goto h
cQ:
	fB = 0 - fA
	goto cR
cO:
	if fH == 1 {
		goto cW
	}
	F = g
	A = ad
cX:
	o8 = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[95])))
	if A == gm {
		goto R
	}
	o9 = m.G5
	if A == o9 {
		goto S
	}
	pa = *(*int32)(unsafe.Add(a, uint32(A)+4))
	pb = m.G33
	if pa != pb {
		goto cY
	}
	pc = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if pc != 1 {
		goto S
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(A)+16))
	dR = bQ & 32
	gn = int32(uint32(bQ)>>2) & 7
	if gn == 1 {
		goto cZ
	}
	if gn != 2 {
		goto c0
	}
	if dR == 0 {
		goto c1
	}
	if bQ&64 != 0 {
		goto c2
	}
	gp = 28
c3:
	pd = int32(*(*uint16)(unsafe.Add(a, uint32(A+gp))))
	bR = pd
v:
	if bR == 93 {
		goto R
	}
S:
	pF = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[96])))
	pG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(pG)+72))
	if gV == 0 {
		goto c4
	}
	pH = m.T0[gV].(func(*base.Module, int32, int32) int32)(m, f, gU)
	a = m.M
	h = pH
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	if h != 0 {
		goto c6
	}
	nd = 233
	ne = 0
	nf = as
c7:
	e4 = 0
	l = b
	n = c
	o = F
	p = nd
	q = ne
	r = nf
	s = e4
	t = e4
	u = e4
	v = A
	w = f
	goto a
a8:
	fI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fI
	fe = fI
	goto Q
a7:
	oA = *(*int32)(unsafe.Add(a, uint32(fC)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = oA
	oB = m.G1
	oC = m.G16
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	oE = m.Env.PyErr_Format(m, oD, oB+71074, b)
	a = m.M
	goto a8
T:
	e9 = e6
	fa = e7
	fb = e8
	fc = 0
	goto bb
U:
	e6 = E
	e7 = 227
	e8 = e5
	goto T
bc:
	nd = gS
	ne = gT
	nf = 0
	goto c7
R:
	pr = m.G5
	if l2 != pr {
		goto c8
	}
	a6 = f
c9:
	gK = *(*int32)(unsafe.Add(a, uint32(F)+4))
	pu = m.G27
	pv = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[94])))
	if gK != pu {
		goto da
	}
	dT = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if dT&1 == 0 {
		goto db
	}
	gL = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gL {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = gL + 1
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = a7
	gQ = a7
dd:
	bT = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bT
	if bT == 0 {
		goto bd
	}
	gR = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gR {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = gR + 1
de:
	*(*int32)(unsafe.Add(a, uint32(bT)+20)) = gQ
	*(*int32)(unsafe.Add(a, uint32(bT)+16)) = a6
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bU
	cx = bT
	cy = b
	cz = c
	cA = F
	cB = bU
	cC = bU
	cD = bU
	cE = A
	cF = a6
	goto a3
cY:
	gu = 0
	pq = m.Env.PyObject_RichCompare(m, A, gm, int32(2))
	a = m.M
	gv = Fn12358(m, pq)
	a = m.M
	if gu <= gv {
		goto df
	}
	gS = 229
	gT = gu
	goto bc
c0:
	if dR == 0 {
		goto dg
	}
	if bQ&64 != 0 {
		goto dh
	}
	gs = 28
di:
	gt = A + gs
dj:
	pp = *(*int32)(unsafe.Add(a, uint32(gt)))
	bR = pp
	goto v
c1:
	pm = *(*int32)(unsafe.Add(a, uint32(A)+28))
	pn = int32(*(*uint16)(unsafe.Add(a, uint32(pm))))
	bR = pn
	goto v
cZ:
	if dR == 0 {
		goto dk
	}
	if bQ&64 != 0 {
		goto dl
	}
	gr = 28
dm:
	pj = int32(*(*uint8)(unsafe.Add(a, uint32(A+gr))))
	bR = pj
	goto v
be:
	gq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gq
	e5 = gq
	goto U
bf:
	pe = *(*int32)(unsafe.Add(a, uint32(gf)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = pe
	pf = m.G1
	pg = m.G16
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	pi = m.Env.PyErr_Format(m, ph, pf+71074, b+16)
	a = m.M
	goto be
cW:
	fJ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < fJ {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = fJ + 1
dn:
	fK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	oF = m.G27
	oG = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[94])))
	if fK != oF {
		goto do
	}
	dK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dK&1 == 0 {
		goto dp
	}
	fL = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fL {
		a3 = a1
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = fL + 1
	a3 = a1
bg:
	oQ = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	oR = m.G32
	if oQ == oR {
		goto dq
	}
	ae = 0
	cL = -2147483646
	at = l3
	cM = b + 180
V:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ae
	N = Fn12278(m, at, cM, cL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = N
	if ae == 0 {
		goto W
	}
	fU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fU {
		goto W
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fV
	if fV != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
W:
	fW = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fW {
		goto bh
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fX
	if fX != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bh:
	fY = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fY {
		goto bi
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fZ
	if fZ != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bi:
	f0 = 226
	if N != 0 {
		goto dr
	}
	e6 = g
	e7 = f0
	e8 = 0
	goto T
i:
	if a2 != 0 {
		a3 = a2
		goto bg
	}
	e9 = g
	fa = 226
	fb = l3
	fc = as
	goto bb
ds:
	fO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if fM != 0 {
		goto dt
	}
	fP = fO
du:
	oP = m.Env.PyLong_FromLong(m, fP+1)
	a = m.M
	a2 = oP
	goto i
do:
	oM = m.G25
	if fK != oM {
		goto dv
	}
	um = *(*float64)(unsafe.Add(a, uint32(g)+8))
	oN = m.Env.PyFloat_FromDouble(m, base.F64_add(um, float64(1)))
	a = m.M
	a2 = oN
	goto i
dp:
	fM = dK & 2
	fN = int32(uint32(dK) >> 3)
	if fN == 1 {
		goto ds
	}
	if fN != 2 {
		goto dw
	}
	tZ = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	t0 = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	nM = tZ<<30 | t0
	if fM != 0 {
		goto dx
	}
	nN = nM
dy:
	oH = m.Env.PyLong_FromLongLong(m, nN+1)
	a = m.M
	a2 = oH
	goto i
dw:
	oI = m.G27
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)+48))
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	oL = m.T0[oK].(func(*base.Module, int32, int32) int32)(m, g, a1)
	a = m.M
	a2 = oL
	goto i
dx:
	nN = 0 - nM
	goto dy
dv:
	oO = m.Env.PyNumber_Add(m, g, a1)
	a = m.M
	a2 = oO
	goto i
dt:
	fP = 0 - fO
	goto du
dq:
	bM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	fQ = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < fQ {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = fQ + 1
dz:
	fR = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < fR {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = fR + 1
dA:
	dL = 3
	dM = b + 176
	fS = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < fS {
		ae = bN
		cL = dL
		at = bM
		cM = dM
		goto V
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = fT
	if fT != 0 {
		ae = bN
		cL = dL
		at = bM
		cM = dM
		goto V
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
	ae = bN
	cL = dL
	at = bM
	cM = dM
	goto V
dr:
	f1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < f1 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = f1 + 1
dB:
	f2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = f2
	oS = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = N
	E = m.Env.PyObject_VectorcallMethod(m, oT, b+176, int32(-2147483647), f2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = E
	f3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if f3 < 1073741824 {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
X:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cN
	if E != 0 {
		goto dD
	}
	e6 = g
	e7 = f0
	e8 = cN
	goto T
dC:
	dN = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dN
	if dN == 0 {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	f5 = dN
dF:
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = f6
	if f6 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto X
dE:
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	f4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < f4 {
		goto X
	}
	f5 = f4
	goto dF
dD:
	f7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < f7 {
		goto bj
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = f8
	if f8 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bj:
	f9 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	oU = m.G27
	oV = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[94])))
	if f9 != oU {
		goto dG
	}
	dO = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if dO&1 == 0 {
		goto dH
	}
	ga = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ga {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = ga + 1
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = a4
	bO = a4
dJ:
	gf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(gf)+56))
	if dP == 0 {
		goto bf
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	if o5 == 0 {
		goto bf
	}
	o6 = m.G5
	bP = m.Env.PySlice_New(m, E, bO, o6)
	a = m.M
	if bP == 0 {
		goto be
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	dQ = m.T0[o7].(func(*base.Module, int32, int32) int32)(m, c, bP)
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gg {
		goto bk
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = gh
	if gh != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dQ
	if dQ == 0 {
		e5 = cN
		goto U
	}
	gi = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gi {
		goto bl
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = gj
	if gj != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	gk = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gk {
		goto bm
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gl
	if gl != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	F = E
	A = dQ
	goto cX
j:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = au
	if au == 0 {
		e5 = cN
		goto U
	}
	bO = au
	goto dJ
dK:
	gd = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if gb != 0 {
		goto dL
	}
	ge = gd
dM:
	o4 = m.Env.PyLong_FromLong(m, ge+1)
	a = m.M
	au = o4
	goto j
dG:
	o1 = m.G25
	if f9 != o1 {
		goto dN
	}
	un = *(*float64)(unsafe.Add(a, uint32(E)+8))
	o2 = m.Env.PyFloat_FromDouble(m, base.F64_add(un, float64(1)))
	a = m.M
	au = o2
	goto j
dH:
	gb = dO & 2
	gc = int32(uint32(dO) >> 3)
	if gc == 1 {
		goto dK
	}
	if gc != 2 {
		goto dO
	}
	t1 = int64(*(*uint32)(unsafe.Add(a, uint32(E)+16)))
	t2 = int64(*(*uint32)(unsafe.Add(a, uint32(E)+12)))
	nO = t1<<30 | t2
	if gb != 0 {
		goto dP
	}
	nP = nO
dQ:
	oW = m.Env.PyLong_FromLongLong(m, nP+1)
	a = m.M
	au = oW
	goto j
dO:
	oX = m.G27
	oY = *(*int32)(unsafe.Add(a, uint32(oX)+48))
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	o0 = m.T0[oZ].(func(*base.Module, int32, int32) int32)(m, E, a4)
	a = m.M
	au = o0
	goto j
dP:
	nP = 0 - nO
	goto dQ
dN:
	o3 = m.Env.PyNumber_Add(m, E, a4)
	a = m.M
	au = o3
	goto j
dL:
	ge = 0 - gd
	goto dM
c2:
	gp = 20
	goto c3
dk:
	pk = *(*int32)(unsafe.Add(a, uint32(A)+28))
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(pk))))
	bR = pl
	goto v
dl:
	gr = 20
	goto dm
dg:
	po = *(*int32)(unsafe.Add(a, uint32(A)+28))
	gt = po
	goto dj
dh:
	gs = 20
	goto di
df:
	if gv == 0 {
		goto S
	}
	goto R
c8:
	gw = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < gw {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = gw + 1
dR:
	ps = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	pt = m.G32
	if ps == pt {
		goto dS
	}
	a5 = 0
	bS = l2
	gB = b + 180
	gC = -2147483647
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a5
	dS = Fn12278(m, bS, gB, gC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dS
	if a5 == 0 {
		goto Y
	}
	gD = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gD {
		goto Y
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gE
	if gE != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
Y:
	gF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < gG {
		goto bn
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = gH
	if gH != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	if dS != 0 {
		goto dU
	}
	gS = 231
	gT = gF
	goto bc
dS:
	cO = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	gx = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < gx {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = gx + 1
dV:
	gy = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < gy {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = gy + 1
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cP
	gz = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < gz {
		goto bo
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = gA
	if gA != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
bo:
	a5 = cO
	bS = cP
	gB = b + 176
	gC = 2
	goto dT
dU:
	gI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gI {
		goto bp
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gJ
	if gJ != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	a6 = dS
	goto c9
bd:
	cQ = 0
	l = b
	n = c
	o = F
	p = 232
	q = cQ
	r = as
	s = cQ
	t = cQ
	u = cQ
	v = A
	w = a6
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = av
	if av == 0 {
		goto bd
	}
	gQ = av
	goto dd
dX:
	gO = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if gM != 0 {
		goto dY
	}
	gP = gO
dZ:
	pE = m.Env.PyLong_FromLong(m, gP+1)
	a = m.M
	av = pE
	goto k
da:
	pB = m.G25
	if gK != pB {
		goto d0
	}
	uo = *(*float64)(unsafe.Add(a, uint32(F)+8))
	pC = m.Env.PyFloat_FromDouble(m, base.F64_add(uo, float64(1)))
	a = m.M
	av = pC
	goto k
db:
	gM = dT & 2
	gN = int32(uint32(dT) >> 3)
	if gN == 1 {
		goto dX
	}
	if gN != 2 {
		goto d1
	}
	t3 = int64(*(*uint32)(unsafe.Add(a, uint32(F)+16)))
	t4 = int64(*(*uint32)(unsafe.Add(a, uint32(F)+12)))
	nQ = t3<<30 | t4
	if gM != 0 {
		goto d2
	}
	nR = nQ
d3:
	pw = m.Env.PyLong_FromLongLong(m, nR+1)
	a = m.M
	av = pw
	goto k
d1:
	px = m.G27
	py = *(*int32)(unsafe.Add(a, uint32(px)+48))
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	pA = m.T0[pz].(func(*base.Module, int32, int32) int32)(m, F, a7)
	a = m.M
	av = pA
	goto k
d2:
	nR = 0 - nQ
	goto d3
d0:
	pD = m.Env.PyNumber_Add(m, F, a7)
	a = m.M
	av = pD
	goto k
dY:
	gP = 0 - gO
	goto dZ
c4:
	pI = m.Env.PyObject_GetAttr(m, f, gU)
	a = m.M
	h = pI
	goto c5
c6:
	bV = b + 180
	dU = b + 176 | 4
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dV
	a8 = F
	a9 = A
	x = dV
	ba = dV
d4:
	aw = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	pJ = *(*int32)(unsafe.Add(a, uint32(aw)+92))
	dW = pJ
d5:
	ax = *(*int32)(unsafe.Add(a, uint32(dW)))
	if ax == 0 {
		goto d6
	}
	pK = m.G5
	if ax != pK {
		goto d7
	}
d6:
	gW = *(*int32)(unsafe.Add(a, uint32(dW)+4))
	if gW != 0 {
		dW = gW
		goto d5
	}
	dX = 0
	bb = dX
	X = dX
	Y = dX
d8:
	gZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < gZ {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = gZ + 1
d9:
	pM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	pN = m.G32
	if pM == pN {
		goto ea
	}
	cR = -2147483646
	cS = bV
	ay = l1
	af = 0
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = af
	B = Fn12278(m, ay, cS, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = B
	if af == 0 {
		goto aa
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < g4 {
		goto aa
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = g5
	if g5 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	g6 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < g6 {
		goto bq
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = g7
	if g7 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bq:
	if B == 0 {
		goto br
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	pO = m.G13
	if g8 == pO {
		goto eb
	}
	pP = m.G11
	if g8 != pP {
		goto ec
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if g9 != 2 {
		bW = g9
		goto bs
	}
	ha = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(ha)))
	hb = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < hb {
		hc = ha
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = hb + 1
	pQ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	hc = pQ
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cT
	d1 = *(*int32)(unsafe.Add(a, uint32(hc)+4))
	hd = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < hd {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = hd + 1
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = d1
	d5 = cT
bt:
	hj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hj {
		goto bu
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hk
	if hk != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	j = d5
ab:
	if ba == 0 {
		goto ac
	}
	hx = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < hx {
		goto ac
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = hy
	if hy != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(b)+212))
	hz = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < hz {
		goto bv
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = hA
	if hA != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bv:
	if X == 0 {
		goto ad
	}
	hB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hB {
		goto ad
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hC
	if hC != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ad:
	if bb == 0 {
		goto ae
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < hD {
		goto ae
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = hE
	if hE != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ae:
	if Y == 0 {
		goto af
	}
	hF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hF {
		goto af
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hG
	if hG != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	hH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hH {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = hH + 1
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h
	p5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	p6 = m.G32
	if p5 == p6 {
		goto eg
	}
	aB = h
	ah = 0
	cZ = bV
	c0 = -2147483647
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ah
	bZ = Fn12278(m, aB, cZ, c0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bZ
	if ah == 0 {
		goto ah
	}
	ia = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ia {
		goto ah
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ib
	if ib != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	ic = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ic {
		goto bw
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = id
	if id != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bw:
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ef
	if bZ != 0 {
		goto eh
	}
	eW = 239
	eX = ef
bx:
	l = b
	n = c
	o = i
	p = eW
	q = eX
	r = 0
	s = x
	t = j
	u = h
	v = a9
	w = f
	goto a
l:
	m5 = *(*int32)(unsafe.Add(a, uint32(az)))
	ds = *(*int32)(unsafe.Add(a, uint32(m5)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = bb
	if ds == 0 {
		goto ai
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < m6 {
		goto ai
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = m7
	if m7 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
ai:
	if X == 0 {
		goto aj
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < m8 {
		goto aj
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = m9
	if m9 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aj:
	na = 0
	if Y == na {
		goto ak
	}
	nb = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < nb {
		goto ak
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = nc
	if nc != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ak:
	l = b
	n = c
	o = a8
	p = cv
	q = na
	r = 0
	s = x
	t = ba
	u = h
	v = a9
	w = f
	goto a
c:
	cr = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dn
	if W == dn {
		goto al
	}
	mF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < mF {
		goto al
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = mG
	if mG != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
al:
	mH = *(*int32)(unsafe.Add(a, uint32(cr)+92))
	ac = *(*int32)(unsafe.Add(a, uint32(mH)))
	mI = 0
	*(*int32)(unsafe.Add(a, uint32(mH))) = mI
	if ac == mI {
		goto ei
	}
	tQ = m.G5
	if ac != tQ {
		goto ej
	}
ei:
	mJ = 0
	if ac == mJ {
		goto am
	}
	mK = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < mK {
		goto am
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = mL
	if mL != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
am:
	mO = 0
	ct = mO
	mP = mJ
	cu = mO
ek:
	Fn12267(m, cr, b+208, b+204, b+200)
	a = m.M
	mQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < mQ {
		goto by
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = mR
	if mR != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
by:
	mS = *(*int32)(unsafe.Add(a, uint32(cr)+92))
	do = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(mS))) = mP
	if do == 0 {
		goto an
	}
	mT = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < mT {
		goto an
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = mU
	if mU != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
an:
	if cu == 0 {
		goto ao
	}
	mV = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < mV {
		goto ao
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = mW
	if mW != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
ao:
	if ct == 0 {
		goto ap
	}
	mX = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < mX {
		goto ap
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = mY
	if mY != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
ap:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+200))
	dp = *(*int32)(unsafe.Add(a, uint32(b)+208))
	dq = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if dq == 0 {
		goto bz
	}
	tR = *(*int32)(unsafe.Add(a, uint32(dq)+20))
	if tR == bC {
		goto bz
	}
	tS = m.Env.PyException_SetTraceback(m, dq, bC)
	a = m.M
bz:
	dr = *(*int32)(unsafe.Add(a, uint32(cr)+88))
	*(*int32)(unsafe.Add(a, uint32(cr)+88)) = dq
	if dr == 0 {
		goto aq
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < mZ {
		goto aq
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = m0
	if m0 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
aq:
	if dp == 0 {
		goto ar
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < m1 {
		goto ar
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = m2
	if m2 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
ar:
	if bC == 0 {
		goto as
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < m3 {
		goto as
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = m4
	if m4 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
as:
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e3
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e3
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e3
	cv = 238
	goto l
at:
	mn = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	tH = m.G15
	if mn != tH {
		goto el
	}
	dm = *(*int32)(unsafe.Add(a, uint32(Z)+36))
	mo = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < mo {
		bA = dm
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = mo + 1
	bA = dm
bA:
	tL = *(*int32)(unsafe.Add(a, uint32(V)+4))
	tM = m.G32
	if tL == tM {
		goto em
	}
	co = V
	bB = 0
	mv = -2147483645
	mw = dU
en:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c
	tN = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = tO
	cp = Fn12278(m, co, mw, mv)
	a = m.M
	if bB == 0 {
		goto au
	}
	mx = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < mx {
		goto au
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = my
	if my != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
au:
	mz = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < mz {
		goto bB
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = mA
	if mA != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
bB:
	mB = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < mB {
		goto bC
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = mC
	if mC != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
bC:
	cq = 0
	if cp == cq {
		W = cq
		goto c
	}
	tP = m.G5
	Fn12353(m, cp, tP)
	a = m.M
	mD = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < mD {
		W = cq
		goto c
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = mE
	if mE != 0 {
		W = cq
		goto c
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	W = cq
	goto c
bD:
	l = b
	n = c
	o = mk
	p = ml
	q = mm
	r = 0
	s = x
	t = j
	u = h
	v = T
	w = f
	goto a
bE:
	mk = i
	ml = mi
	mm = mj
	goto bD
bF:
	l = b
	n = c
	o = mg
	p = mh
	q = 0
	r = iV
	s = x
	t = j
	u = h
	v = T
	w = f
	goto a
av:
	tE = m.G5
	if l2 == tE {
		bz = f
		goto bG
	}
	lY = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < lY {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = lY + 1
eo:
	tF = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	tG = m.G32
	if tF == tG {
		goto ep
	}
	aQ = l2
	cn = 0
	dj = -2147483647
	dk = bV
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cn
	l8 = Fn12278(m, aQ, dk, dj)
	a = m.M
	Fn12253(m, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	l9 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < l9 {
		goto bH
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ma
	if ma != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bH:
	mb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = mb
	if l8 != 0 {
		goto eq
	}
	l = b
	n = c
	o = e
	p = 262
	q = 0
	r = mb
	s = x
	t = j
	u = h
	v = d
	w = f
	goto a
w:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dg
	tu = m.G1
	tv = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[99])))
	ap = Fn12270(m, tv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ap
	lL = 248
	if ap == dg {
		eT = dg
		goto ax
	}
	tw = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[94])))
	ck = Fn12364(m, e, tx, 1)
	a = m.M
	if ck == 0 {
		eT = dg
		goto ax
	}
	ty = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	tz = m.G32
	if ty == tz {
		goto er
	}
	tA = *(*int32)(unsafe.Add(a, uint32(b)+220))
	tB = *(*int32)(unsafe.Add(a, uint32(b)+216))
	aP = tA
	cm = tB
	dh = -2147483645
	di = dU
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c
	tC = m.G1
	tD = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = tD
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ck
	bw = Fn12278(m, aP, di, dh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bw
	Fn12253(m, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	lQ = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < lQ {
		goto bI
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = lR
	if lR != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
bI:
	lS = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < lS {
		goto bJ
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = lT
	if lT != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bJ:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eS
	if bw == eS {
		eT = eS
		goto ax
	}
	lU = 0
	Fn12353(m, bw, lU)
	a = m.M
	lV = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < lV {
		goto bK
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = lW
	if lW != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bK:
	lX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = lX
	l = b
	n = c
	o = e
	p = lL
	q = lU
	r = lX
	s = x
	t = j
	u = h
	v = d
	w = f
	goto a
x:
	l = b
	n = c
	o = H
	p = aa
	q = lp
	r = 0
	s = P
	t = j
	u = h
	v = d
	w = f
	goto a
f:
	l = b
	n = c
	o = ao
	p = bt
	q = bu
	r = 0
	s = P
	t = j
	u = h
	v = k
	w = f
	goto a
es:
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eM
	to = m.G1
	tp = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[99])))
	ab = Fn12270(m, tp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ab
	cg = 259
	if ab == eM {
		bt = cg
		bu = eM
		goto f
	}
	tq = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	tr = m.G32
	if tq == tr {
		goto et
	}
	aO = ab
	dd = -2147483645
	ci = 0
	de = dU
az:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c
	ts = m.G1
	tt = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = tt
	cj = Fn12278(m, aO, de, dd)
	a = m.M
	Fn12253(m, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	lH = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < lH {
		goto bL
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = lI
	if lI != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bL:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eP
	if cj == eP {
		bt = cg
		bu = eP
		goto f
	}
	df = 0
	Fn12353(m, cj, df)
	a = m.M
	lJ = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < lJ {
		bt = cg
		bu = df
		goto f
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = lK
	if lK != 0 {
		bt = cg
		bu = df
		goto f
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	bt = cg
	bu = df
	goto f
d7:
	gX = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gX {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = gX + 1
eu:
	dY = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < gY {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = gY + 1
ev:
	pL = m.Env.PyException_GetTraceback(m, ax)
	a = m.M
	bb = ax
	X = dY
	Y = pL
	goto d8
ea:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g0 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < g0 {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = g0 + 1
ew:
	g1 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < g1 {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = g1 + 1
ex:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bd
	dZ = 3
	d0 = b + 176
	g2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g2 {
		cR = dZ
		cS = d0
		ay = bd
		af = bc
		goto Z
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = g3
	if g3 != 0 {
		cR = dZ
		cS = d0
		ay = bd
		af = bc
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	cR = dZ
	cS = d0
	ay = bd
	af = bc
	goto Z
eg:
	be = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(h)+8))
	h6 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < h6 {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = h6 + 1
ey:
	h7 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < h7 {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = h7 + 1
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bf
	ed = 2
	ee = b + 176
	h8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < h8 {
		aB = bf
		ah = be
		cZ = ee
		c0 = ed
		goto ag
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = h9
	if h9 != 0 {
		aB = bf
		ah = be
		cZ = ee
		c0 = ed
		goto ag
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aB = bf
	ah = be
	cZ = ee
	c0 = ed
	goto ag
d:
	hL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = hL
	cW = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if cW == hL {
		goto aA
	}
	hM = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < hM {
		goto aA
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = hN
	if hN != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
aA:
	hO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = hO
	cX = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if cX == hO {
		goto aB
	}
	hP = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < hP {
		goto aB
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = hQ
	if hQ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
aB:
	hR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = hR
	if S == hR {
		goto aC
	}
	hS = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hS {
		goto aC
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hT
	if hT != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aC:
	hU = *(*int32)(unsafe.Add(a, uint32(aw)+88))
	p7 = m.G15
	cY = 236
	if hU == 0 {
		cv = cY
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(hU)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(p7)))
	if aA == ag {
		goto aD
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(p8)+84))
	if hV&67108864 == 0 {
		goto eA
	}
	p9 = Fn12286(m, aA, ag)
	a = m.M
	eb = p9
bM:
	if eb == 0 {
		cv = cY
		goto l
	}
aD:
	h0 = m.G1
	Fn12266(m, h0+4631, 236, h0+2383)
	a = m.M
	Fn12267(m, aw, b+216, b+212, b+220)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(b)+212))
	h1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < h1 {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = h1 + 1
eB:
	h2 = m.G1
	qh = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[102])))
	ec = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[99])))
	qi = *(*int32)(unsafe.Add(a, uint32(ec)+12))
	bY = m.Env.X_PyDict_GetItem_KnownHash(m, qh, ec, qi)
	a = m.M
	if bY == 0 {
		goto eC
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < h3 {
		V = bY
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = h3 + 1
	V = bY
	goto at
bN:
	az = hK
	S = 0
	goto d
br:
	hK = aw + 92
	goto bN
bO:
	hI = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hI {
		az = cU
		S = cV
		goto d
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hJ
	if hJ != 0 {
		az = cU
		S = cV
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	az = cU
	S = cV
	goto d
eD:
	cU = aw + 92
	cV = J
	goto bO
ec:
	J = m.Env.PyObject_GetIter(m, B)
	a = m.M
	if J == 0 {
		goto br
	}
	hl = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hl {
		goto bP
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hm
	if hm != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bP:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d6
	pY = *(*int32)(unsafe.Add(a, uint32(J)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(pY)+112))
	R = m.T0[d7].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = R
	if R == d6 {
		ho = d6
		goto eE
	}
	hn = m.T0[d7].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = hn
	if hn != 0 {
		goto eF
	}
	ho = 1
eE:
	hp = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hp {
		goto bQ
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hq
	if hq != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bQ:
	pZ = Fn12356(m)
	a = m.M
	if pZ != 0 {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ho
	hr = m.G1
	if R != 0 {
		goto eH
	}
	hs = 29034
eI:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hr + hs
	p0 = m.G34
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	p2 = m.Env.PyErr_Format(m, p1, hr+55203, b+112)
	a = m.M
eG:
	ht = aw + 92
	hu = 0
	if R != 0 {
		cU = ht
		cV = hu
		goto bO
	}
	az = ht
	S = hu
	goto d
eJ:
	bX = *(*int32)(unsafe.Add(a, uint32(B)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bX
	hh = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < hh {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = hh + 1
eK:
	d4 = *(*int32)(unsafe.Add(a, uint32(B)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = d4
	hi = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < hi {
		d5 = bX
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = hi + 1
	d5 = bX
	goto bt
bs:
	d2 = aw + 92
	if bW < 3 {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	pR = m.G1
	pS = m.G34
	pT = *(*int32)(unsafe.Add(a, uint32(pS)))
	pU = m.Env.PyErr_Format(m, pT, pR+106052, b+80)
	a = m.M
	hK = d2
	goto bN
eb:
	he = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if he == 2 {
		goto eJ
	}
	bW = he
	goto bs
eL:
	d3 = 0
	if bW < d3 {
		az = d2
		S = d3
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bW
	hf = m.G1
	if bW != 0 {
		goto eM
	}
	hg = 29034
eN:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hf + hg
	pV = m.G34
	pW = *(*int32)(unsafe.Add(a, uint32(pV)))
	pX = m.Env.PyErr_Format(m, pW, hf+55203, b+96)
	a = m.M
	az = d2
	S = d3
	goto d
eM:
	hg = 106588
	goto eN
eF:
	p3 = m.T0[d7].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	p4 = Fn12357(m, p3)
	a = m.M
	if p4 < 0 {
		goto eD
	}
	hv = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hv {
		j = R
		goto ab
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hw
	if hw != 0 {
		j = R
		goto ab
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	j = R
	goto ab
eH:
	hs = 106588
	goto eI
eA:
	qa = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	qb = *(*int32)(unsafe.Add(a, uint32(qa)+84))
	if -1 < qb {
		goto y
	}
	if -1 < hV {
		goto y
	}
	qc = *(*int32)(unsafe.Add(a, uint32(aA)+84))
	if qc&1073741824 == 0 {
		goto y
	}
	qd = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+87)))
	if qd&64 == 0 {
		goto y
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aA)+172))
	if d8 == 0 {
		goto eO
	}
	hW = *(*int32)(unsafe.Add(a, uint32(d8)+8))
	if hW < 1 {
		cv = cY
		goto l
	}
	d9 = d8 + 16
	hX = hW
eP:
	qe = *(*int32)(unsafe.Add(a, uint32(d9)))
	if qe == ag {
		goto aD
	}
	hY = hX + -1
	if hY == 0 {
		cv = cY
		goto l
	}
	d9 = d9 + 4
	hX = hY
	goto eP
y:
	qg = m.Env.PyErr_GivenExceptionMatches(m, aA, ag)
	a = m.M
	eb = qg
	goto bM
eO:
	ea = aA
eQ:
	if ea == 0 {
		goto eR
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(ea)+128))
	if hZ != ag {
		ea = hZ
		goto eQ
	}
	goto aD
eR:
	qf = m.G23
	eb = base.B2i32(ag == qf)
	goto bM
eC:
	h4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h4 == 0 {
		goto bR
	}
	qj = m.G20
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	ql = m.Env.PyErr_GivenExceptionMatches(m, h4, qk)
	a = m.M
	if ql != 0 {
		goto eS
	}
	W = 0
	goto c
bR:
	h5 = Fn12288(m, ec)
	a = m.M
	if h5 != 0 {
		V = h5
		goto at
	}
	W = 0
	goto c
eS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bR
eh:
	ie = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ie {
		goto bS
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ig
	if ig != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
bS:
	ih = *(*int32)(unsafe.Add(a, uint32(i)+4))
	qm = m.G27
	qn = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[94])))
	if ih != qm {
		goto eT
	}
	eg = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if eg&1 == 0 {
		goto eU
	}
	ii = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ii {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = ii + 1
eV:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bg
	in = bg
eW:
	io = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(io)+56))
	if eh == 0 {
		goto bT
	}
	qx = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	if qx == 0 {
		goto bT
	}
	qy = m.G5
	b0 = m.Env.PySlice_New(m, i, in, qy)
	a = m.M
	if b0 == 0 {
		goto bU
	}
	qz = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	T = m.T0[qz].(func(*base.Module, int32, int32) int32)(m, c, b0)
	a = m.M
	ip = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < ip {
		goto bV
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = iq
	if iq != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = T
	if T == 0 {
		goto bW
	}
	ei = *(*int32)(unsafe.Add(a, uint32(b)+220))
	ir = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < ir {
		goto bX
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = is
	if is != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	it = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < it {
		goto bY
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = iu
	if iu != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bY:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aD
	iv = m.Env.PySequence_Contains(m, l4, T)
	a = m.M
	if !(aD <= iv) {
		mi = 241
		mj = aD
		goto bE
	}
	if iv == 1 {
		goto eX
	}
	D = i
	d = T
aE:
	jb = *(*int32)(unsafe.Add(a, uint32(D)+4))
	q8 = m.G27
	q9 = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[94])))
	if jb != q8 {
		goto eY
	}
	ep = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if ep&1 == 0 {
		goto eZ
	}
	jc = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < jc {
		e = bl
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = jc + 1
	e = bl
bZ:
	ji = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ji {
		goto b0
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = jj
	if jj != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	ro = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[95])))
	if d == jk {
		goto av
	}
	rp = m.G5
	if d == rp {
		goto e0
	}
	rq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	rr = m.G33
	if rq != rr {
		goto e1
	}
	rs = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if rs != 1 {
		goto b1
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eq = b6 & 32
	jl = int32(uint32(b6)>>2) & 7
	if jl == 1 {
		goto e2
	}
	if jl != 2 {
		goto e3
	}
	if eq == 0 {
		goto e4
	}
	if b6&64 != 0 {
		goto e5
	}
	jm = 28
e6:
	rt = int32(*(*uint16)(unsafe.Add(a, uint32(d+jm))))
	b7 = rt
z:
	if b7 == 93 {
		goto av
	}
b1:
	rC = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[103])))
	if d == js {
		goto aF
	}
	rD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	rE = m.G33
	if rD != rE {
		goto e7
	}
	rF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if rF != 1 {
		goto w
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	er = b8 & 32
	jt = int32(uint32(b8)>>2) & 7
	if jt == 1 {
		goto e8
	}
	if jt != 2 {
		goto e9
	}
	if er == 0 {
		goto fa
	}
	if b8&64 != 0 {
		goto fb
	}
	ju = 28
fc:
	rG = int32(*(*uint16)(unsafe.Add(a, uint32(d+ju))))
	b9 = rG
A:
	if b9 != 44 {
		goto w
	}
aF:
	jA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	rS = m.G27
	rT = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[94])))
	if jA != rS {
		goto fd
	}
	es = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if es&1 == 0 {
		goto fe
	}
	rU = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	P = rU
m:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = P
	if P != 0 {
		goto ff
	}
	l = b
	n = c
	o = e
	p = 249
	q = aD
	r = 0
	s = x
	t = j
	u = h
	v = d
	w = f
	goto a
bU:
	iw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = iw
	eW = 240
	eX = iw
	goto bx
bT:
	qA = *(*int32)(unsafe.Add(a, uint32(io)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = qA
	qB = m.G1
	qC = m.G16
	qD = *(*int32)(unsafe.Add(a, uint32(qC)))
	qE = m.Env.PyErr_Format(m, qD, qB+71074, b+32)
	a = m.M
	goto bU
bW:
	eW = 240
	eX = ef
	goto bx
n:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aC
	if aC == 0 {
		goto bW
	}
	in = aC
	goto eW
fg:
	il = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ij != 0 {
		goto fh
	}
	im = il
fi:
	qw = m.Env.PyLong_FromLong(m, im+1)
	a = m.M
	aC = qw
	goto n
eT:
	qt = m.G25
	if ih != qt {
		goto fj
	}
	up = *(*float64)(unsafe.Add(a, uint32(i)+8))
	qu = m.Env.PyFloat_FromDouble(m, base.F64_add(up, float64(1)))
	a = m.M
	aC = qu
	goto n
eU:
	ij = eg & 2
	ik = int32(uint32(eg) >> 3)
	if ik == 1 {
		goto fg
	}
	if ik != 2 {
		goto fk
	}
	t5 = int64(*(*uint32)(unsafe.Add(a, uint32(i)+16)))
	t6 = int64(*(*uint32)(unsafe.Add(a, uint32(i)+12)))
	nS = t5<<30 | t6
	if ij != 0 {
		goto fl
	}
	nT = nS
fm:
	qo = m.Env.PyLong_FromLongLong(m, nT+1)
	a = m.M
	aC = qo
	goto n
fk:
	qp = m.G27
	qq = *(*int32)(unsafe.Add(a, uint32(qp)+48))
	qr = *(*int32)(unsafe.Add(a, uint32(qq)))
	qs = m.T0[qr].(func(*base.Module, int32, int32) int32)(m, i, bg)
	a = m.M
	aC = qs
	goto n
fl:
	nT = 0 - nS
	goto fm
fj:
	qv = m.Env.PyNumber_Add(m, i, bg)
	a = m.M
	aC = qv
	goto n
fh:
	im = 0 - il
	goto fi
o:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aG
	if aG != 0 {
		e = aG
		goto bZ
	}
	l = b
	n = c
	o = D
	p = 244
	q = aD
	r = 0
	s = x
	t = j
	u = h
	v = d
	w = f
	goto a
fn:
	jg = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if je != 0 {
		goto fo
	}
	jh = jg
fp:
	rn = m.Env.PyLong_FromLong(m, jh+1)
	a = m.M
	aG = rn
	goto o
eY:
	rk = m.G25
	if jb != rk {
		goto fq
	}
	us = *(*float64)(unsafe.Add(a, uint32(D)+8))
	rl = m.Env.PyFloat_FromDouble(m, base.F64_add(us, float64(1)))
	a = m.M
	aG = rl
	goto o
eZ:
	je = ep & 2
	jf = int32(uint32(ep) >> 3)
	if jf == 1 {
		goto fn
	}
	if jf != 2 {
		goto fr
	}
	ub = int64(*(*uint32)(unsafe.Add(a, uint32(D)+16)))
	uc = int64(*(*uint32)(unsafe.Add(a, uint32(D)+12)))
	nY = ub<<30 | uc
	if je != 0 {
		goto fs
	}
	nZ = nY
ft:
	rf = m.Env.PyLong_FromLongLong(m, nZ+1)
	a = m.M
	aG = rf
	goto o
b2:
	jd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = jd
	mk = C
	ml = 243
	mm = jd
	goto bD
b3:
	ra = *(*int32)(unsafe.Add(a, uint32(i4)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ra
	rb = m.G1
	rc = m.G16
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	re = m.Env.PyErr_Format(m, rd, rb+71074, b+48)
	a = m.M
	goto b2
b4:
	mg = C
	mh = 243
	goto bF
eX:
	ix = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < ix {
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = ix + 1
fu:
	iy = *(*int32)(unsafe.Add(a, uint32(i)+4))
	qF = m.G27
	qG = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[94])))
	if iy != qF {
		goto fv
	}
	ej = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ej&1 == 0 {
		goto fw
	}
	iz = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < iz {
		bj = bh
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = iz + 1
	bj = bh
b5:
	qQ = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	qR = m.G32
	if qQ == qR {
		goto fx
	}
	c1 = -2147483646
	aE = l3
	c2 = bV
	ai = 0
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ai
	O = Fn12278(m, aE, c2, c1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = O
	if ai == 0 {
		goto aH
	}
	iI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < iI {
		goto aH
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = iJ
	if iJ != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aH:
	iK = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < iK {
		goto b6
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = iL
	if iL != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
b6:
	iM = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < iM {
		goto b7
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = iN
	if iN != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
b7:
	iO = 242
	if O != 0 {
		goto fy
	}
	mi = iO
	mj = 0
	goto bE
p:
	if bi != 0 {
		bj = bi
		goto b5
	}
	l = b
	n = c
	o = i
	p = 242
	q = aD
	r = l3
	s = x
	t = j
	u = h
	v = T
	w = f
	goto a
fz:
	iC = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if iA != 0 {
		goto fA
	}
	iD = iC
fB:
	qP = m.Env.PyLong_FromLong(m, iD+1)
	a = m.M
	bi = qP
	goto p
fv:
	qM = m.G25
	if iy != qM {
		goto fC
	}
	uq = *(*float64)(unsafe.Add(a, uint32(i)+8))
	qN = m.Env.PyFloat_FromDouble(m, base.F64_add(uq, float64(1)))
	a = m.M
	bi = qN
	goto p
fw:
	iA = ej & 2
	iB = int32(uint32(ej) >> 3)
	if iB == 1 {
		goto fz
	}
	if iB != 2 {
		goto fD
	}
	t7 = int64(*(*uint32)(unsafe.Add(a, uint32(i)+16)))
	t8 = int64(*(*uint32)(unsafe.Add(a, uint32(i)+12)))
	nU = t7<<30 | t8
	if iA != 0 {
		goto fE
	}
	nV = nU
fF:
	qH = m.Env.PyLong_FromLongLong(m, nV+1)
	a = m.M
	bi = qH
	goto p
fD:
	qI = m.G27
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)+48))
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)))
	qL = m.T0[qK].(func(*base.Module, int32, int32) int32)(m, i, bh)
	a = m.M
	bi = qL
	goto p
fE:
	nV = 0 - nU
	goto fF
fC:
	qO = m.Env.PyNumber_Add(m, i, bh)
	a = m.M
	bi = qO
	goto p
fA:
	iD = 0 - iC
	goto fB
fx:
	b1 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	iE = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < iE {
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = iE + 1
fG:
	iF = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < iF {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = iF + 1
fH:
	ek = 3
	el = b + 176
	iG = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < iG {
		c1 = ek
		aE = b1
		c2 = el
		ai = b2
		goto aG
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = iH
	if iH != 0 {
		c1 = ek
		aE = b1
		c2 = el
		ai = b2
		goto aG
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
	c1 = ek
	aE = b1
	c2 = el
	ai = b2
	goto aG
fy:
	iP = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < iP {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = iP + 1
fI:
	iQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = iQ
	qS = m.G1
	qT = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = O
	C = m.Env.PyObject_VectorcallMethod(m, qT, b+176, int32(-2147483647), iQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = C
	iR = *(*int32)(unsafe.Add(a, uint32(O)))
	if iR < 1073741824 {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
aI:
	iV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = iV
	if C != 0 {
		goto fK
	}
	mg = i
	mh = iO
	goto bF
fJ:
	em = iR + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = em
	if em == 0 {
		goto fL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	iT = em
fM:
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = iU
	if iU != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto aI
fL:
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	iS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < iS {
		goto aI
	}
	iT = iS
	goto fM
fK:
	iW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < iW {
		goto b8
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = iX
	if iX != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
b8:
	iY = *(*int32)(unsafe.Add(a, uint32(C)+4))
	qU = m.G27
	qV = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[94])))
	if iY != qU {
		goto fN
	}
	en = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if en&1 == 0 {
		goto fO
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < iZ {
		goto fP
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = iZ + 1
fP:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bk
	b3 = bk
fQ:
	i4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(i4)+56))
	if eo == 0 {
		goto b3
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	if q5 == 0 {
		goto b3
	}
	q6 = m.G5
	b4 = m.Env.PySlice_New(m, C, b3, q6)
	a = m.M
	if b4 == 0 {
		goto b2
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	b5 = m.T0[q7].(func(*base.Module, int32, int32) int32)(m, c, b4)
	a = m.M
	i5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < i5 {
		goto b9
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = i6
	if i6 != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = b5
	if b5 == 0 {
		goto b4
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < i7 {
		goto ca
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = i8
	if i8 != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	i9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < i9 {
		D = C
		d = b5
		goto aE
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ja
	if ja != 0 {
		D = C
		d = b5
		goto aE
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	D = C
	d = b5
	goto aE
q:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aF
	if aF == 0 {
		goto b4
	}
	b3 = aF
	goto fQ
fR:
	i2 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if i0 != 0 {
		goto fS
	}
	i3 = i2
fT:
	q4 = m.Env.PyLong_FromLong(m, i3+1)
	a = m.M
	aF = q4
	goto q
fN:
	q1 = m.G25
	if iY != q1 {
		goto fU
	}
	ur = *(*float64)(unsafe.Add(a, uint32(C)+8))
	q2 = m.Env.PyFloat_FromDouble(m, base.F64_add(ur, float64(1)))
	a = m.M
	aF = q2
	goto q
fO:
	i0 = en & 2
	i1 = int32(uint32(en) >> 3)
	if i1 == 1 {
		goto fR
	}
	if i1 != 2 {
		goto fV
	}
	t9 = int64(*(*uint32)(unsafe.Add(a, uint32(C)+16)))
	ua = int64(*(*uint32)(unsafe.Add(a, uint32(C)+12)))
	nW = t9<<30 | ua
	if i0 != 0 {
		goto fW
	}
	nX = nW
fX:
	qW = m.Env.PyLong_FromLongLong(m, nX+1)
	a = m.M
	aF = qW
	goto q
fV:
	qX = m.G27
	qY = *(*int32)(unsafe.Add(a, uint32(qX)+48))
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)))
	q0 = m.T0[qZ].(func(*base.Module, int32, int32) int32)(m, C, bk)
	a = m.M
	aF = q0
	goto q
fW:
	nX = 0 - nW
	goto fX
fU:
	q3 = m.Env.PyNumber_Add(m, C, bk)
	a = m.M
	aF = q3
	goto q
fS:
	i3 = 0 - i2
	goto fT
fr:
	rg = m.G27
	rh = *(*int32)(unsafe.Add(a, uint32(rg)+48))
	ri = *(*int32)(unsafe.Add(a, uint32(rh)))
	rj = m.T0[ri].(func(*base.Module, int32, int32) int32)(m, D, bl)
	a = m.M
	aG = rj
	goto o
fs:
	nZ = 0 - nY
	goto ft
fq:
	rm = m.Env.PyNumber_InPlaceAdd(m, D, bl)
	a = m.M
	aG = rm
	goto o
fo:
	jh = 0 - jg
	goto fp
e0:
	rP = m.G1
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[103])))
	rR = m.G5
	if rQ != rR {
		goto w
	}
	goto aF
e1:
	jq = 0
	rB = m.Env.PyObject_RichCompare(m, d, jk, int32(2))
	a = m.M
	jr = Fn12358(m, rB)
	a = m.M
	if jq <= jr {
		goto fY
	}
	l = b
	n = c
	o = e
	p = 245
	q = 0
	r = jq
	s = x
	t = j
	u = h
	v = d
	w = f
	goto a
e3:
	if eq == 0 {
		goto fZ
	}
	if b6&64 != 0 {
		goto f0
	}
	jo = 28
f1:
	jp = d + jo
f2:
	rA = *(*int32)(unsafe.Add(a, uint32(jp)))
	b7 = rA
	goto z
e4:
	rx = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ry = int32(*(*uint16)(unsafe.Add(a, uint32(rx))))
	b7 = ry
	goto z
e2:
	if eq == 0 {
		goto f3
	}
	if b6&64 != 0 {
		goto f4
	}
	jn = 28
f5:
	ru = int32(*(*uint8)(unsafe.Add(a, uint32(d+jn))))
	b7 = ru
	goto z
e5:
	jm = 20
	goto e6
f3:
	rv = *(*int32)(unsafe.Add(a, uint32(d)+28))
	rw = int32(*(*uint8)(unsafe.Add(a, uint32(rv))))
	b7 = rw
	goto z
f4:
	jn = 20
	goto f5
fZ:
	rz = *(*int32)(unsafe.Add(a, uint32(d)+28))
	jp = rz
	goto f2
f0:
	jo = 20
	goto f1
fY:
	if jr != 0 {
		goto av
	}
	goto b1
e7:
	jy = 0
	rO = m.Env.PyObject_RichCompare(m, d, js, int32(3))
	a = m.M
	jz = Fn12358(m, rO)
	a = m.M
	if jy <= jz {
		goto f6
	}
	l = b
	n = c
	o = e
	p = 247
	q = 0
	r = jy
	s = x
	t = j
	u = h
	v = d
	w = f
	goto a
e9:
	if er == 0 {
		goto f7
	}
	if b8&64 != 0 {
		goto f8
	}
	jw = 28
f9:
	jx = d + jw
ga:
	rN = *(*int32)(unsafe.Add(a, uint32(jx)))
	b9 = rN
	goto A
fa:
	rK = *(*int32)(unsafe.Add(a, uint32(d)+28))
	rL = int32(*(*uint16)(unsafe.Add(a, uint32(rK))))
	b9 = rL
	goto A
e8:
	if er == 0 {
		goto gb
	}
	if b8&64 != 0 {
		goto gc
	}
	jv = 28
gd:
	rH = int32(*(*uint8)(unsafe.Add(a, uint32(d+jv))))
	b9 = rH
	goto A
fb:
	ju = 20
	goto fc
gb:
	rI = *(*int32)(unsafe.Add(a, uint32(d)+28))
	rJ = int32(*(*uint8)(unsafe.Add(a, uint32(rI))))
	b9 = rJ
	goto A
gc:
	jv = 20
	goto gd
f7:
	rM = *(*int32)(unsafe.Add(a, uint32(d)+28))
	jx = rM
	goto ga
f8:
	jw = 20
	goto f9
f6:
	if jz == 0 {
		goto aF
	}
	goto w
ge:
	jE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if jC != 0 {
		goto gf
	}
	jF = jE
gg:
	r3 = m.Env.PyLong_FromLong(m, jF+-1)
	a = m.M
	P = r3
	goto m
fd:
	r0 = m.G25
	if jA != r0 {
		goto gh
	}
	ut = *(*float64)(unsafe.Add(a, uint32(e)+8))
	r1 = m.Env.PyFloat_FromDouble(m, base.F64_add(ut, float64(-1)))
	a = m.M
	P = r1
	goto m
fe:
	jC = es & 2
	jD = int32(uint32(es) >> 3)
	if jD == 1 {
		goto ge
	}
	if jD != 2 {
		goto gi
	}
	ud = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	ue = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	n0 = ud<<30 | ue
	if jC != 0 {
		goto gj
	}
	n1 = n0
gk:
	rV = m.Env.PyLong_FromLongLong(m, n1+-1)
	a = m.M
	P = rV
	goto m
gi:
	rW = m.G27
	rX = *(*int32)(unsafe.Add(a, uint32(rW)+48))
	rY = *(*int32)(unsafe.Add(a, uint32(rX)+4))
	rZ = m.T0[rY].(func(*base.Module, int32, int32) int32)(m, e, jB)
	a = m.M
	P = rZ
	goto m
gj:
	n1 = 0 - n0
	goto gk
gh:
	r2 = m.Env.PyNumber_Subtract(m, e, jB)
	a = m.M
	P = r2
	goto m
gf:
	jF = 0 - jE
	goto gg
ff:
	if x == 0 {
		goto aJ
	}
	jG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jG {
		goto aJ
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jH
	if jH != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	aH = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	r4 = *(*int32)(unsafe.Add(a, uint32(aH)+92))
	et = r4
gl:
	aI = *(*int32)(unsafe.Add(a, uint32(et)))
	if aI == 0 {
		goto gm
	}
	r5 = m.G5
	if aI != r5 {
		goto gn
	}
gm:
	jI = *(*int32)(unsafe.Add(a, uint32(et)+4))
	if jI != 0 {
		et = jI
		goto gl
	}
	eu = 0
	aJ = eu
	K = eu
	G = eu
gp:
	jL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+52))
	jN = *(*int32)(unsafe.Add(a, uint32(jL)+56))
	if jN == 0 {
		goto cb
	}
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+4))
	if jO == 0 {
		goto cb
	}
	r7 = m.T0[jO].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	aj = r7
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aj
	jP = 251
	ak = 0
	if aj == ak {
		H = e
		aa = jP
		L = ak
		goto b
	}
	jQ = m.Env.PySequence_Contains(m, l4, aj)
	a = m.M
	if jQ < 0 {
		H = e
		aa = jP
		L = ak
		goto b
	}
	jR = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < jR {
		goto cd
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = jS
	if jS != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	if jQ != 1 {
		z = e
		goto aK
	}
	jT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	sb = m.G27
	sc = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[94])))
	if jT != sb {
		goto gq
	}
	ew = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ew&1 == 0 {
		goto gr
	}
	jU = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < jU {
		goto gs
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = jU + 1
gs:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bm
	y = bm
gt:
	jZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < jZ {
		goto ce
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j0
	if j0 != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ce:
	j1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = j1
	j2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+52))
	j4 = *(*int32)(unsafe.Add(a, uint32(j2)+56))
	if j4 == j1 {
		goto cf
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+4))
	if j5 == 0 {
		goto cf
	}
	sm = m.T0[j5].(func(*base.Module, int32, int32) int32)(m, c, y)
	a = m.M
	al = sm
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = al
	j6 = 253
	if al != 0 {
		goto gu
	}
	H = y
	aa = j6
	L = ak
b:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if c5 == 0 {
		goto aL
	}
	kV = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < kV {
		goto aL
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = kW
	if kW != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
aL:
	kX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = kX
	if L == kX {
		goto aM
	}
	kY = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < kY {
		goto aM
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = kZ
	if kZ != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aM:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if c6 == 0 {
		goto aN
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < k0 {
		goto aN
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = k1
	if k1 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
aN:
	k2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = k2
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if c7 == k2 {
		goto aO
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < k3 {
		goto aO
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = k4
	if k4 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
aO:
	k5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = k5
	cd = *(*int32)(unsafe.Add(a, uint32(aH)+88))
	sZ = m.G19
	if cd == k5 {
		goto B
	}
	aN = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	an = *(*int32)(unsafe.Add(a, uint32(sZ)))
	if aN != an {
		goto gv
	}
	*(*int32)(unsafe.Add(a, uint32(aH)+88)) = 0
	c9 = cd
gw:
	lc = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < lc {
		goto aP
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = ld
	if ld != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
aP:
	le = *(*int32)(unsafe.Add(a, uint32(aH)+92))
	da = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(le))) = aJ
	if da == 0 {
		goto aQ
	}
	lf = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < lf {
		goto aQ
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = lg
	if lg != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
aQ:
	if G == 0 {
		goto aR
	}
	lh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < lh {
		goto aR
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = li
	if li != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aR:
	if K != 0 {
		goto gx
	}
	ao = H
	k = d
g:
	ta = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[95])))
	if k == lv {
		goto ch
	}
	eK = 0
	tb = m.G5
	if k == tb {
		dc = eK
		goto aS
	}
	tc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	td = m.G33
	if tc != td {
		goto gy
	}
	te = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if te != 1 {
		dc = eK
		goto aS
	}
	ce = *(*int32)(unsafe.Add(a, uint32(k)+16))
	eL = ce & 32
	lw = int32(uint32(ce)>>2) & 7
	if lw == 1 {
		goto gz
	}
	if lw != 2 {
		goto gA
	}
	if eL == 0 {
		goto gB
	}
	if ce&64 != 0 {
		goto gC
	}
	lx = 28
gD:
	tf = int32(*(*uint16)(unsafe.Add(a, uint32(k+lx))))
	cf = tf
C:
	if cf == 93 {
		goto ch
	}
	dc = eK
aS:
	if dc == 0 {
		a8 = ao
		a9 = k
		x = P
		ba = j
		goto d4
	}
ch:
	goto es
gn:
	jJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < jJ {
		goto gE
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = jJ + 1
gE:
	ev = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	jK = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < jK {
		goto gF
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = jK + 1
gF:
	r6 = m.Env.PyException_GetTraceback(m, aI)
	a = m.M
	aJ = aI
	K = r6
	G = ev
	goto gp
cb:
	if jM == 0 {
		goto gG
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(jM)+12))
	if r8 != 0 {
		r9 = Fn12359(m, c, e)
		a = m.M
		aj = r9
		goto cc
	}
gG:
	sa = Fn12360(m, c, e)
	a = m.M
	aj = sa
	goto cc
ci:
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	ao = lt
	k = lu
	goto g
aT:
	H = y
	aa = eF
	L = 0
	goto b
aK:
	kA = *(*int32)(unsafe.Add(a, uint32(z)+4))
	sG = m.G27
	sH = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[94])))
	if kA != sG {
		goto gH
	}
	eC = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if eC&1 == 0 {
		goto gI
	}
	kB = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < kB {
		goto gJ
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = kB + 1
gJ:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = br
	kG = br
gK:
	kH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(kH)+56))
	if eD == 0 {
		goto cj
	}
	sR = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	if sR == 0 {
		goto cj
	}
	kI = 255
	sS = m.G5
	cb = m.Env.PySlice_New(m, z, kG, sS)
	a = m.M
	if cb == 0 {
		H = z
		aa = kI
		L = ak
		goto b
	}
	sT = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	cc = m.T0[sT].(func(*base.Module, int32, int32) int32)(m, c, cb)
	a = m.M
	kJ = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < kJ {
		goto ck
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = kK
	if kK != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
ck:
	if cc == 0 {
		H = z
		aa = kI
		L = ak
		goto b
	}
	eE = *(*int32)(unsafe.Add(a, uint32(b)+212))
	kL = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < kL {
		goto cl
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = kM
	if kM != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	kN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kN {
		goto cm
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = kO
	if kO != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
cm:
	if G == 0 {
		goto aU
	}
	kP = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < kP {
		goto aU
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = kQ
	if kQ != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aU:
	if aJ == 0 {
		goto aV
	}
	kR = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < kR {
		goto aV
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = kS
	if kS != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aV:
	if K == 0 {
		ao = z
		k = cc
		goto g
	}
	kT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < kT {
		ao = z
		k = cc
		goto g
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = kU
	if kU == 0 {
		lt = z
		lu = cc
		goto ci
	}
	ao = z
	k = cc
	goto g
r:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aK
	if aK != 0 {
		y = aK
		goto gt
	}
	H = e
	aa = 252
	L = ak
	goto b
gL:
	jX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if jV != 0 {
		goto gM
	}
	jY = jX
gN:
	sl = m.Env.PyLong_FromLong(m, jY+1)
	a = m.M
	aK = sl
	goto r
gq:
	si = m.G25
	if jT != si {
		goto gO
	}
	uu = *(*float64)(unsafe.Add(a, uint32(e)+8))
	sj = m.Env.PyFloat_FromDouble(m, base.F64_add(uu, float64(1)))
	a = m.M
	aK = sj
	goto r
gr:
	jV = ew & 2
	jW = int32(uint32(ew) >> 3)
	if jW == 1 {
		goto gL
	}
	if jW != 2 {
		goto gP
	}
	uf = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	ug = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	n2 = uf<<30 | ug
	if jV != 0 {
		goto gQ
	}
	n3 = n2
gR:
	sd = m.Env.PyLong_FromLongLong(m, n3+1)
	a = m.M
	aK = sd
	goto r
gP:
	se = m.G27
	sf = *(*int32)(unsafe.Add(a, uint32(se)+48))
	sg = *(*int32)(unsafe.Add(a, uint32(sf)))
	sh = m.T0[sg].(func(*base.Module, int32, int32) int32)(m, e, bm)
	a = m.M
	aK = sh
	goto r
gQ:
	n3 = 0 - n2
	goto gR
gO:
	sk = m.Env.PyNumber_InPlaceAdd(m, e, bm)
	a = m.M
	aK = sk
	goto r
gM:
	jY = 0 - jX
	goto gN
cf:
	if j3 == 0 {
		goto gS
	}
	sn = *(*int32)(unsafe.Add(a, uint32(j3)+12))
	if sn != 0 {
		so = Fn12359(m, c, y)
		a = m.M
		al = so
		goto cg
	}
gS:
	sp = Fn12360(m, c, y)
	a = m.M
	al = sp
	goto cg
gu:
	j7 = m.Env.PySequence_Contains(m, l4, al)
	a = m.M
	if j7 < 0 {
		eF = j6
		goto aT
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < j8 {
		goto cn
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = j9
	if j9 != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	if j7 != 1 {
		z = y
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	ka = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < ka {
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = ka + 1
gT:
	kb = *(*int32)(unsafe.Add(a, uint32(y)+4))
	sq = m.G27
	sr = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[94])))
	if kb != sq {
		goto gU
	}
	ex = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if ex&1 == 0 {
		goto gV
	}
	kc = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < kc {
		bp = bn
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = kc + 1
	bp = bn
co:
	sB = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	sC = m.G32
	if sB == sC {
		goto gW
	}
	sD = *(*int32)(unsafe.Add(a, uint32(b)+216))
	am = sD
	c3 = -2147483646
	aL = l3
	c4 = bV
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = am
	U = Fn12278(m, aL, c4, c3)
	a = m.M
	if am == 0 {
		goto aX
	}
	kl = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < kl {
		goto aX
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = km
	if km != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	kn = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < kn {
		goto cp
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = ko
	if ko != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
cp:
	kp = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < kp {
		goto cq
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = kq
	if kq != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
cq:
	kr = 254
	if U == 0 {
		eF = kr
		goto aT
	}
	ks = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ks {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ks + 1
gX:
	kt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = kt
	sE = m.G1
	sF = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = U
	eA = m.Env.PyObject_VectorcallMethod(m, sF, b+176, int32(-2147483647), kt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eA
	ku = *(*int32)(unsafe.Add(a, uint32(U)))
	if ku < 1073741824 {
		goto gY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
aY:
	if eA == 0 {
		eF = kr
		goto aT
	}
	ky = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ky {
		goto cr
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = kz
	if kz != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	z = eA
	goto aK
s:
	if bo != 0 {
		bp = bo
		goto co
	}
	H = y
	aa = 254
	L = l3
	goto b
gZ:
	kf = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if kd != 0 {
		goto g0
	}
	kg = kf
g1:
	sA = m.Env.PyLong_FromLong(m, kg+1)
	a = m.M
	bo = sA
	goto s
gU:
	sx = m.G25
	if kb != sx {
		goto g2
	}
	uv = *(*float64)(unsafe.Add(a, uint32(y)+8))
	sy = m.Env.PyFloat_FromDouble(m, base.F64_add(uv, float64(1)))
	a = m.M
	bo = sy
	goto s
gV:
	kd = ex & 2
	ke = int32(uint32(ex) >> 3)
	if ke == 1 {
		goto gZ
	}
	if ke != 2 {
		goto g3
	}
	uh = int64(*(*uint32)(unsafe.Add(a, uint32(y)+16)))
	ui = int64(*(*uint32)(unsafe.Add(a, uint32(y)+12)))
	n4 = uh<<30 | ui
	if kd != 0 {
		goto g4
	}
	n5 = n4
g5:
	ss = m.Env.PyLong_FromLongLong(m, n5+1)
	a = m.M
	bo = ss
	goto s
g3:
	st = m.G27
	su = *(*int32)(unsafe.Add(a, uint32(st)+48))
	sv = *(*int32)(unsafe.Add(a, uint32(su)))
	sw = m.T0[sv].(func(*base.Module, int32, int32) int32)(m, y, bn)
	a = m.M
	bo = sw
	goto s
g4:
	n5 = 0 - n4
	goto g5
g2:
	sz = m.Env.PyNumber_Add(m, y, bn)
	a = m.M
	bo = sz
	goto s
g0:
	kg = 0 - kf
	goto g1
gW:
	bq = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bq
	ca = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	kh = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < kh {
		goto g6
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = kh + 1
g6:
	ki = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ki {
		goto g7
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = ki + 1
g7:
	ey = 3
	ez = b + 176
	kj = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < kj {
		am = bq
		c3 = ey
		aL = ca
		c4 = ez
		goto aW
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = kk
	if kk != 0 {
		am = bq
		c3 = ey
		aL = ca
		c4 = ez
		goto aW
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
	am = bq
	c3 = ey
	aL = ca
	c4 = ez
	goto aW
gY:
	eB = ku + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eB
	if eB == 0 {
		goto g8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	kw = eB
g9:
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = kx
	if kx != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto aY
g8:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	kv = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < kv {
		goto aY
	}
	kw = kv
	goto g9
cs:
	H = z
	aa = 255
	L = ak
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aM
	if aM == 0 {
		goto cs
	}
	kG = aM
	goto gK
ha:
	kE = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if kC != 0 {
		goto hb
	}
	kF = kE
hc:
	sQ = m.Env.PyLong_FromLong(m, kF+1)
	a = m.M
	aM = sQ
	goto t
gH:
	sN = m.G25
	if kA != sN {
		goto hd
	}
	uw = *(*float64)(unsafe.Add(a, uint32(z)+8))
	sO = m.Env.PyFloat_FromDouble(m, base.F64_add(uw, float64(1)))
	a = m.M
	aM = sO
	goto t
gI:
	kC = eC & 2
	kD = int32(uint32(eC) >> 3)
	if kD == 1 {
		goto ha
	}
	if kD != 2 {
		goto he
	}
	uj = int64(*(*uint32)(unsafe.Add(a, uint32(z)+16)))
	uk = int64(*(*uint32)(unsafe.Add(a, uint32(z)+12)))
	n6 = uj<<30 | uk
	if kC != 0 {
		goto hf
	}
	n7 = n6
hg:
	sI = m.Env.PyLong_FromLongLong(m, n7+1)
	a = m.M
	aM = sI
	goto t
he:
	sJ = m.G27
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)+48))
	sL = *(*int32)(unsafe.Add(a, uint32(sK)))
	sM = m.T0[sL].(func(*base.Module, int32, int32) int32)(m, z, br)
	a = m.M
	aM = sM
	goto t
hf:
	n7 = 0 - n6
	goto hg
hd:
	sP = m.Env.PyNumber_Add(m, z, br)
	a = m.M
	aM = sP
	goto t
hb:
	kF = 0 - kE
	goto hc
cj:
	sU = *(*int32)(unsafe.Add(a, uint32(kH)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = sU
	sV = m.G1
	sW = m.G16
	sX = *(*int32)(unsafe.Add(a, uint32(sW)))
	sY = m.Env.PyErr_Format(m, sX, sV+71074, b+64)
	a = m.M
	goto cs
hh:
	ls = lj + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ls
	if ls != 0 {
		ao = H
		k = d
		goto g
	}
	lt = H
	lu = d
	goto ci
B:
	lk = *(*int32)(unsafe.Add(a, uint32(aH)+92))
	db = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = aJ
	if db == 0 {
		goto aZ
	}
	ll = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < ll {
		goto aZ
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = lm
	if lm != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
aZ:
	if G == 0 {
		goto a0
	}
	ln = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ln {
		goto a0
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = lo
	if lo != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a0:
	lp = 0
	if K == lp {
		goto x
	}
	lq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < lq {
		goto x
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = lr
	if lr != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto x
gv:
	s0 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	k6 = *(*int32)(unsafe.Add(a, uint32(s0)+84))
	if k6&67108864 == 0 {
		goto hi
	}
	s1 = Fn12286(m, aN, an)
	a = m.M
	eJ = s1
ct:
	if eJ == 0 {
		goto B
	}
	s9 = *(*int32)(unsafe.Add(a, uint32(aH)+88))
	c8 = s9
cu:
	lb = 0
	*(*int32)(unsafe.Add(a, uint32(aH)+88)) = lb
	if c8 == lb {
		goto aP
	}
	c9 = c8
	goto gw
hi:
	s2 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)+84))
	if -1 < s3 {
		goto D
	}
	if -1 < k6 {
		goto D
	}
	s4 = *(*int32)(unsafe.Add(a, uint32(aN)+84))
	if s4&1073741824 == 0 {
		goto D
	}
	s5 = int32(*(*uint8)(unsafe.Add(a, uint32(an)+87)))
	if s5&64 == 0 {
		goto D
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aN)+172))
	if eG == 0 {
		goto hj
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(eG)+8))
	if k7 < 1 {
		goto B
	}
	eH = eG + 16
	k8 = k7
hk:
	s6 = *(*int32)(unsafe.Add(a, uint32(eH)))
	if s6 == an {
		c8 = cd
		goto cu
	}
	k9 = k8 + -1
	if k9 == 0 {
		goto B
	}
	eH = eH + 4
	k8 = k9
	goto hk
D:
	s8 = m.Env.PyErr_GivenExceptionMatches(m, aN, an)
	a = m.M
	eJ = s8
	goto ct
hj:
	eI = aN
hl:
	if eI == 0 {
		goto hm
	}
	la = *(*int32)(unsafe.Add(a, uint32(eI)+128))
	if la != an {
		eI = la
		goto hl
	}
	c8 = cd
	goto cu
hm:
	s7 = m.G23
	eJ = base.B2i32(an == s7)
	goto ct
gx:
	lj = *(*int32)(unsafe.Add(a, uint32(K)))
	if lj <= 1073741823 {
		goto hh
	}
	ao = H
	k = d
	goto g
gy:
	lB = 0
	tn = m.Env.PyObject_RichCompare(m, k, lv, int32(2))
	a = m.M
	lC = Fn12358(m, tn)
	a = m.M
	if lB <= lC {
		dc = lC
		goto aS
	}
	bt = 258
	bu = lB
	goto f
gA:
	if eL == 0 {
		goto hn
	}
	if ce&64 != 0 {
		goto ho
	}
	lz = 28
hp:
	lA = k + lz
hq:
	tm = *(*int32)(unsafe.Add(a, uint32(lA)))
	cf = tm
	goto C
gB:
	tj = *(*int32)(unsafe.Add(a, uint32(k)+28))
	tk = int32(*(*uint16)(unsafe.Add(a, uint32(tj))))
	cf = tk
	goto C
gz:
	if eL == 0 {
		goto hr
	}
	if ce&64 != 0 {
		goto hs
	}
	ly = 28
ht:
	tg = int32(*(*uint8)(unsafe.Add(a, uint32(k+ly))))
	cf = tg
	goto C
gC:
	lx = 20
	goto gD
hr:
	th = *(*int32)(unsafe.Add(a, uint32(k)+28))
	ti = int32(*(*uint8)(unsafe.Add(a, uint32(th))))
	cf = ti
	goto C
hs:
	ly = 20
	goto ht
hn:
	tl = *(*int32)(unsafe.Add(a, uint32(k)+28))
	lA = tl
	goto hq
ho:
	lz = 20
	goto hp
et:
	bs = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	lD = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < lD {
		goto hu
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = lD + 1
hu:
	lE = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < lE {
		goto hv
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = lE + 1
hv:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bs
	eN = 4
	eO = b + 176
	lF = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < lF {
		aO = bs
		dd = eN
		ci = ch
		de = eO
		goto az
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = lG
	if lG != 0 {
		aO = bs
		dd = eN
		ci = ch
		de = eO
		goto az
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	aO = bs
	dd = eN
	ci = ch
	de = eO
	goto az
ax:
	l = b
	n = c
	o = e
	p = lL
	q = eT
	r = 0
	s = x
	t = j
	u = h
	v = d
	w = f
	goto a
er:
	bv = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	lM = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < lM {
		goto hw
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = lM + 1
hw:
	lN = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < lN {
		goto hx
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = lN + 1
hx:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bv
	eQ = 4
	eR = b + 176
	lO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < lO {
		aP = bv
		cm = cl
		dh = eQ
		di = eR
		goto ay
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = lP
	if lP != 0 {
		aP = bv
		cm = cl
		dh = eQ
		di = eR
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	aP = bv
	cm = cl
	dh = eQ
	di = eR
	goto ay
bG:
	dl = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if dl != 0 {
		goto hy
	}
	l = b
	n = c
	o = e
	p = 263
	q = aD
	r = 0
	s = x
	t = j
	u = h
	v = d
	w = bz
	goto a
ep:
	bx = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	lZ = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < lZ {
		goto hz
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = lZ + 1
hz:
	l5 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < l5 {
		goto hA
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = l5 + 1
hA:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = by
	eU = 2
	eV = b + 176
	l6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < l6 {
		aQ = by
		cn = bx
		dj = eU
		dk = eV
		goto aw
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = l7
	if l7 != 0 {
		aQ = by
		cn = bx
		dj = eU
		dk = eV
		goto aw
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
	aQ = by
	cn = bx
	dj = eU
	dk = eV
	goto aw
eq:
	mc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < mc {
		goto cv
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = md
	if md != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
cv:
	bz = l8
	goto bG
hy:
	me = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < me {
		goto hB
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = me + 1
hB:
	*(*int32)(unsafe.Add(a, uint32(dl)+16)) = bz
	mf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < mf {
		goto hC
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = mf + 1
hC:
	*(*int32)(unsafe.Add(a, uint32(dl)+20)) = e
	cx = dl
	cy = b
	cz = c
	cA = e
	cB = x
	cC = j
	cD = h
	cE = d
	cF = bz
	goto a3
el:
	tI = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[104])))
	mq = *(*int32)(unsafe.Add(a, uint32(mn)+72))
	if mq == 0 {
		goto hD
	}
	tJ = m.T0[mq].(func(*base.Module, int32, int32) int32)(m, Z, mp)
	a = m.M
	eY = tJ
hE:
	if eY == 0 {
		W = V
		goto c
	}
	bA = eY
	goto bA
hD:
	tK = m.Env.PyObject_GetAttr(m, Z, mp)
	a = m.M
	eY = tK
	goto hE
em:
	eZ = *(*int32)(unsafe.Add(a, uint32(V)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	mr = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < mr {
		goto hF
	}
	*(*int32)(unsafe.Add(a, uint32(e0))) = mr + 1
hF:
	ms = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < ms {
		goto hG
	}
	*(*int32)(unsafe.Add(a, uint32(eZ))) = ms + 1
hG:
	mt = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < mt {
		goto cw
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = mu
	if mu != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
cw:
	co = eZ
	bB = e0
	mv = 4
	mw = b + 176
	goto en
ej:
	e1 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	mM = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < mM {
		goto hH
	}
	*(*int32)(unsafe.Add(a, uint32(e1))) = mM + 1
hH:
	cs = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	if cs != 0 {
		goto hI
	}
	e2 = 0
cx:
	ct = e2
	mP = ac
	cu = e1
	goto ek
hI:
	mN = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < mN {
		e2 = cs
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = mN + 1
	e2 = cs
	goto cx
cC:
	nk = 106588
	goto cD
}
