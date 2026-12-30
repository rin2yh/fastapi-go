//go:build !arm64 && !amd64

package p10

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/p9"
	"unsafe"
)

func Fn320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var gp, b, bZ, b0, c, gq, gr, b1, b2, aE, aF, gs, aG, gt, b3, U int32
	var b4, gu, gv, gw, gx, b5, gy, gz, gA, gB, gC, b6, gD, gE, gF, gG int32
	var gH, b7, gI, gJ, gK, gL, gM, b8, gN, gO, gP, gQ, gR, b9, gS, gT int32
	var gU, r, L, gV, gW, ca, gX, gY, gZ, g0, g1, g2, cb, g3, cc, g4 int32
	var g5, cd, g6, ce, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, cf int32
	var cg, hi, hj, ch, aH, hk, ci, cj, V, W, ck, cl, aI, hl, cm, cn int32
	var X, Y, co, hm, cp, cq, aJ, cr, hn, ho, hp, hq, hr, cs, ct, hs int32
	var ht, hu, hv, hw, hx, cu, aK, hy, cv, cw, Z, aa, cx, hz, hA, hB int32
	var ab, hC, e, cy, hD, aL, hE, hF, hG, hH, hI, cz, aM, cA, aN, cB int32
	var cC, hJ, hK, hL, hM, cD, cE, hN, hO, ac, hP, i, cF, hQ, hR, hS int32
	var aO, cG, aP, cH, cI, hT, hU, ad, hV, j, cJ, hW, hX, hY, aQ, cK int32
	var aR, cL, cM, hZ, h0, ae, h1, k, cN, h2, h3, h4, aS, cO, aT, cP int32
	var cQ, h5, h6, h7, h8, h9, ia, af, ib, H, ic, id, cR, ie, ig, s int32
	var ih, cS, cT, aU, cU, cV, cW, cX, cY, ag, ah, cZ, ii, ij, ik, c0 int32
	var c1, c2, il, im, c3, in, ai, c4, c5, io, ip, c6, iq, ir, is, it int32
	var c7, iu, iv, iw, ix, iy, c8, iz, iA, iB, iC, iD, c9, iE, iF, iG int32
	var iH, iI, da, iJ, iK, db, iL, dc, aV, iM, dd, de, aj, ak, df, dg int32
	var aW, iN, dh, di, al, am, dj, iO, dk, dl, aX, dm, iP, iQ, iR, iS int32
	var dn, iT, iU, iV, do, dp, iW, iX, iY, iZ, i0, dq, i1, i2, i3, dr int32
	var aY, i4, ds, dt, an, ao, du, dv, dw, i5, i6, i7, i8, dx, i9, ja int32
	var ap, jb, f, dy, jc, aZ, jd, je, jf, jg, jh, dz, a0, dA, a1, dB int32
	var dC, ji, jj, jk, jl, dD, I, jm, g, dE, a2, jn, jo, jp, jq, jr int32
	var dF, dG, js, jt, ju, jv, jw, dH, dI, jx, dJ, J, jy, h, a3, jz int32
	var jA, jB, jC, jD, dK, dL, jE, jF, jG, jH, jI, jJ, jK, dM, dN, jL int32
	var jM, jN, t, a4, a5, dO, dP, dQ, K, dR, jO, l, dS, jP, jQ, jR int32
	var dT, jS, jT, dU, jU, a6, dV, dW, jV, jW, jX, dX, dY, aq, dZ, d0 int32
	var jY, ar, d1, d2, d3, d4, d5, jZ, j0, as, d6, d7, d8, j1, j2, j3 int32
	var j4, j5, j6, j7, a7, d9, ea, eb, ec, j8, u, at, a8, a9, N, ed int32
	var v, ee, ef, j9, ka, kb, au, kc, kd, ke, eg, eh, kf, kg, kh, ki int32
	var kj, kk, kl, km, kn, ko, ei, ej, ek, el, kp, kq, av, kr, w, ba int32
	var em, ks, en, bb, eo, kt, ku, kv, kw, kx, bc, ep, eq, er, es, et int32
	var eu, bd, ev, ew, ex, ey, be, bf, O, bg, n, ez, ky, kz, kA, kB int32
	var kC, kD, eA, eB, eC, eD, kE, kF, aw, kG, x, bh, eE, kH, eF, bi int32
	var eG, kI, kJ, kK, kL, kM, bj, eH, eI, eJ, eK, eL, eM, kN, bk, eN int32
	var kO, kP, kQ, eO, bl, eP, eQ, bm, bn, bo, bp, bq, P, kR, o, eR int32
	var kS, kT, kU, kV, kW, kX, eS, eT, eU, eV, kY, kZ, ax, k0, y, br int32
	var eW, k1, eX, bs, eY, k2, k3, k4, k5, k6, bt, eZ, e0, e1, e2, e3 int32
	var e4, e5, e6, k7, bu, e7, k8, k9, la, e8, bv, lb, lc, z, ay, bw int32
	var Q, bx, e9, A, fa, fb, ld, le, lf, lg, lh, li, lj, lk, ll, fc int32
	var fd, fe, ff, lm, ln, az, lo, B, by, fg, lp, fh, bz, fi, lq, lr int32
	var ls, lt, lu, bA, fj, fk, fl, fm, fn, fo, fp, fq, lv, C, aA, bB int32
	var R, bC, fr, D, fs, ft, lw, lx, ly, lz, lA, lB, lC, lD, lE, fu int32
	var fv, fw, fx, lF, lG, aB, lH, E, bD, fy, lI, fz, bE, fA, lJ, lK int32
	var lL, lM, lN, bF, fB, fC, fD, fE, fF, fG, bG, fH, fI, fJ, fK, bH int32
	var bI, S, bJ, p, fL, lO, lP, lQ, lR, lS, lT, fM, fN, fO, fP, lU int32
	var lV, aC, lW, F, bK, fQ, lX, fR, bL, fS, lY, lZ, l4, l5, l6, bM int32
	var fT, fU, fV, fW, fX, fY, l7, bN, fZ, l8, l9, ma, f0, bO, f1, f2 int32
	var bP, bQ, bR, bS, bT, T, mb, q, f3, mc, md, me, mf, mg, mh, f4 int32
	var f5, f6, f7, mi, mj, aD, mk, G, bU, f8, ml, f9, bV, ga, mm, mn int32
	var mo, mp, mq, bW, gb, gc, gd, ge, gf, gg, gh, gi, mr, bX, gj, ms int32
	var mt, mu, gk, mv, mw, d, gl, gm, mx int32
	var my, mz, mA, mB, mC, mD, mE, mF, mG, mH, mI, mJ, mK, mL, mM, mN int64
	var mO, mP, mQ, mR, mS, mT, mU, mV, mW, mX, mY, mZ, m0, m1, m2, m3 int64
	var m4, m5, m6, m7, m8, m9, na, nb, nc, nd, ne, nf, ng, nh, ni, nj int64
	var nk, nl, nm, nn, no, np, nq, nr, ns, nt, nu, nv, nw, nx, ny, nz int64
	var nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ, nK, nL, nM, nN, nO, nP int64
	var nQ, nR, nS, nT, nU, nV, nW, nX, nY, nZ, n0, n1, n2, n3, n4, n5 int64
	var n6, n7, n8, n9, oa, ob, oc, od, oe, of, og, oh, oi, oj, ok, ol int64
	var om, on, oo, op, oq, or, os, ot, ou, ov, ow, ox, oy, oz, oA, oB int64
	var oC, oD, oE, oF, oG, oH, oI, oJ, oK, oL, oM, oN, oO, oP, oQ, oR int64
	var oS, oT, oU, oV, oW, oX, oY, oZ, o0, o1, o2, o3, o4, o5, o6, o7 int64
	var o8, o9, pa, pb, pc, pd, pe, pf, pg, ph, pi, pj, pk, pl, pm, pn int64
	var po, pp, pq, pr, ps, pt, pu, pv, pw, px, py, pz, pA, pB, pC, pD int64
	var pE, pF, pG, pH, pI, pJ, pK, pL, pM, pN, pO, pP, pQ, pR, pS, pT int64
	var pU, pV, pW, pX, pY, pZ, p0, p1, p2, p3, p4, p5, p6, p7, p8, p9 int64
	var qa, qb, qc, qd, qe, qf, qg, qh, qi, qj, qk, ql, qm, qn, qo, qp int64
	var qq, qr, qs, qt, qu, qv, qw, qx, qy, qz, qA, qB, qC, qD, qE, qF int64
	var qG, qH, qI, qJ, qK, qL, qM, qN, qO, qP, qQ, qR, qS, qT, qU, qV int64
	var qW, qX, qY, qZ, q0, q1, q2, q3, q4, q5, q6, q7, q8, q9, ra, rb int64
	var rc, rd, re, rf, rg, rh, ri, rj, rk, gn, rl, rm, rn, ro, rp, rq int64
	var rr, rs, rt, ru, rv, rw, rx, ry, rz, rA, rB, rC, rD, rE, rF, rG int64
	var rH, rI, rJ, rK, rL, rM, rN, rO, rP, rQ, rR, rS, rT, rU, rV, rW int64
	var rX, rY, rZ, r0, r1, r2, r3, r4, r5, r6, r7, r8, r9, sa, sb, sc int64
	var sd, se, sf, sg, sh, si, sj, sk, sl, sm, sn, so, sp, sq, sr, ss int64
	var st, su, sv, sw, sx, sy, sz, sA, sB, sC, sD, sE, sF, sG, sH, sI int64
	var sJ, sK, sL, sM, sN, sO, sP, sQ, sR, sS, sT, sU, sV, sW, sX, sY int64
	var sZ, s0, s1, s2, s3, s4, s5, s6, s7, s8, s9, ta, tb, tc, td, te int64
	var tf, tg, th, ti, tj, tk, tl, tm, tn, to, tp, tq, tr, ts, tt, tu int64
	var tv, tw, tx, ty, tz, tA, tB, tC, tD, tE, tF, tG, tH, tI, tJ, tK int64
	var tL, tM, tN, tO, tP, tQ, tR, tS, tT, tU, tV, tW, tX, tY, tZ, t0 int64
	var t1, t2, t3, t4, t5, t6, t7, t8, t9, ua, ub, uc, ud, ue, uf, ug int64
	var uh int64
	var bY float64
	gp = m.G0
	b = gp - 880
	m.G0 = b
	bZ = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	b0 = l1 & 255
	if 8 < uint32(b0) {
		goto ar
	}
	if int32(1)<<(uint(b0)%32)&267 != 0 {
		goto as
	}
ar:
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	gq = Fn344(m, l3, c, -1)
	a = m.M
	if gq == 0 {
		goto at
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+136)))
	b1 = gr + 1
	b2 = 255
	if uint32(b1) < uint32(b2) {
		goto au
	}
	aE = b2
av:
	*(*uint8)(unsafe.Add(a, uint32(l3)+136)) = uint8(aE)
	if uint32(aE) < 50 {
		goto aw
	}
	aF = m.Env.Malloc(m, int32(8))
	a = m.M
	if aF == 0 {
		goto ax
	}
	gs = m.G1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gs + 54767
	b3 = 36
	U = aF
ay:
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = b3
	if bZ == -2147483647 {
		goto az
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= b4 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b4 + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	m.Env.Free(m, U)
	a = m.M
d:
	m.G0 = b + 880
	return
b:
	gl = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = gl
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+136)))
	mx = gm - base.B2i32(gm != gl)
	*(*uint8)(unsafe.Add(a, uint32(l3)+136)) = uint8(mx)
	Fn417(m, l3, c, -1)
	a = m.M
	goto d
c:
	mw = *(*int32)(unsafe.Add(a, uint32(b)+116))
	d = mw
	goto b
a:
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+136)))
	mv = gk - base.B2i32(gk != 0)
	*(*uint8)(unsafe.Add(a, uint32(l3)+136)) = uint8(mv)
	Fn417(m, l3, c, -1)
	a = m.M
	goto d
aB:
	uf = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = uf
	ug = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ug
	uh = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = uh
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = bY
	goto a
e:
	if V == 0 {
		goto r
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < f0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = f0 + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = b + 879
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		f2 = bO
		goto aC
	}
	f1 = bO + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = f1
	f2 = f1
aC:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bP == 0 {
		bX = f2
		goto s
	}
	bQ = 0
	bR = bQ
	bS = bQ
	bT = cj
	T = bQ
aD:
	mb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = *(*int32)(unsafe.Add(a, uint32(mb+bS)))
	f3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < f3 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = f3 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	Fn414(m, b+112, b+360, bR)
	a = m.M
	mc = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if mc != 1 {
		goto aF
	}
	t1 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = t1
	t2 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = t2
	t3 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = t3
	t4 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t4
aG:
	f4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < f4 {
		goto t
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = f5
	if f5 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	f6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f6 {
		goto u
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f7
	if f7 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	Fn411(m, b+360)
	a = m.M
	Fn399(m, b+96)
	a = m.M
	goto a
f:
	if X == 0 {
		goto v
	}
	fG = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fG {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = fG + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = b + 879
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		fI = bG
		goto aH
	}
	fH = bG + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = fH
	fI = fH
aH:
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fJ == 0 {
		bN = fI
		goto w
	}
	fK = 0
	bH = fK
	bI = c + 16
	S = fK
	bJ = cn
aI:
	p = *(*int32)(unsafe.Add(a, uint32(bI)))
	fL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fL {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = fL + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	Fn414(m, b+112, b+360, bH)
	a = m.M
	lO = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if lO != 1 {
		goto aK
	}
	tN = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = tN
	tO = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = tO
	tP = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = tP
	tQ = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = tQ
aL:
	fM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fM {
		goto x
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fN
	if fN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	fO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fO {
		goto y
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fP
	if fP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	Fn411(m, b+360)
	a = m.M
	Fn399(m, b+96)
	a = m.M
	goto a
z:
	Fn367(m, b+360)
	a = m.M
	goto a
A:
	Fn367(m, b+360)
	a = m.M
	goto a
aM:
	tJ = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = tJ
	tK = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = tK
	tL = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = tL
	tM = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = tM
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
g:
	if Z == 0 {
		goto B
	}
	fo = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fo {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = fo + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = aa
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = fp
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = b + 879
	fq = 1
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = fq
	Fn410(m, b+112, c)
	a = m.M
	lv = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if lv != fq {
		goto aN
	}
	tj = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = tj
	tk = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = tk
	tl = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = tl
	tm = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = tm
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
h:
	Fn411(m, b+400)
	a = m.M
	Fn399(m, b+80)
	a = m.M
	goto a
aO:
	tf = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = tf
	tg = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = tg
	th = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = th
	ti = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ti
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
aP:
	tb = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = tb
	tc = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = tc
	td = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = td
	te = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = te
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
i:
	if ag == 0 {
		goto C
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < e8 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = e8 + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = ah
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = b + 879
	lb = *(*int32)(unsafe.Add(a, uint32(cW)))
	Fn410(m, b+112, lb)
	a = m.M
	lc = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if lc != 1 {
		goto aQ
	}
	sM = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = sM
	sN = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = sN
	sO = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = sO
	sP = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = sP
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
j:
	Fn411(m, b+400)
	a = m.M
	Fn399(m, b+52)
	a = m.M
	goto a
aR:
	sI = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = sI
	sJ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = sJ
	sK = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = sK
	sL = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = sL
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
k:
	if aj == 0 {
		goto D
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eO {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = eO + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = b + 879
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		eQ = bl
		goto aS
	}
	eP = bl + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = eP
	eQ = eP
aS:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bm == 0 {
		bu = eQ
		goto E
	}
	bn = 0
	bo = bn
	bp = bn
	bq = de
	P = bn
aT:
	kR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = *(*int32)(unsafe.Add(a, uint32(kR+bp)))
	eR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eR {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = eR + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	Fn414(m, b+112, b+360, bo)
	a = m.M
	kS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if kS != 1 {
		goto aV
	}
	su = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = su
	sv = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = sv
	sw = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = sw
	sx = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = sx
aW:
	eS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eS {
		goto F
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eT
	if eT != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	eU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eU {
		goto G
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eV
	if eV != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	Fn411(m, b+360)
	a = m.M
	Fn399(m, b+96)
	a = m.M
	goto a
l:
	if al == 0 {
		goto H
	}
	eu = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eu {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = eu + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = b + 879
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bd {
		ew = bd
		goto aX
	}
	ev = bd + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ev
	ew = ev
aX:
	ex = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ex == 0 {
		bk = ew
		goto I
	}
	ey = 0
	be = ey
	bf = c + 16
	O = ey
	bg = di
aY:
	n = *(*int32)(unsafe.Add(a, uint32(bf)))
	ez = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ez {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ez + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	Fn414(m, b+112, b+360, be)
	a = m.M
	ky = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ky != 1 {
		goto a0
	}
	sg = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = sg
	sh = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = sh
	si = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = si
	sj = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = sj
a1:
	eA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eA {
		goto J
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eB
	if eB != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	eC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eC {
		goto K
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eD
	if eD != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	Fn411(m, b+360)
	a = m.M
	Fn399(m, b+96)
	a = m.M
	goto a
L:
	Fn367(m, b+360)
	a = m.M
	goto a
M:
	Fn367(m, b+360)
	a = m.M
	goto a
a2:
	sc = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = sc
	sd = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = sd
	se = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = se
	sf = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = sf
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
m:
	if an == 0 {
		goto N
	}
	ea = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ea {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = ea + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = ao
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = dr
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = b + 879
	ec = 1
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = ec
	Fn410(m, b+112, c)
	a = m.M
	j8 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if j8 != ec {
		goto a3
	}
	rF = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = rF
	rG = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = rG
	rH = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = rH
	rI = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = rI
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
n:
	Fn411(m, b+400)
	a = m.M
	Fn399(m, b+80)
	a = m.M
	goto a
a4:
	rB = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = rB
	rC = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = rC
	rD = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = rD
	rE = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = rE
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
O:
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	d9 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741824 <= d9 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = d9 + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a7
	goto d
a6:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	*(*int32)(unsafe.Add(a, uint32(ao))) = du + 1
	goto m
a8:
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aY == 0 {
		goto a9
	}
	Fn194(m, aY, j7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(am))) = dj + 1
	goto l
bb:
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aW == 0 {
		goto bc
	}
	Fn194(m, aW, j6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	*(*int32)(unsafe.Add(a, uint32(ak))) = df + 1
	goto k
be:
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aV == 0 {
		goto bf
	}
	Fn194(m, aV, j5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	*(*int32)(unsafe.Add(a, uint32(ah))) = cZ + 1
	goto i
bh:
	*(*int32)(unsafe.Add(a, uint32(aa))) = cx + 1
	goto g
bi:
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aK == 0 {
		goto bj
	}
	Fn194(m, aK, j4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	*(*int32)(unsafe.Add(a, uint32(Y))) = co + 1
	goto f
bl:
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aI == 0 {
		goto bm
	}
	Fn194(m, aI, j3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	*(*int32)(unsafe.Add(a, uint32(W))) = ck + 1
	goto e
bo:
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aH == 0 {
		goto bp
	}
	Fn194(m, aH, j2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	j1 = Fn409(m, bY)
	a = m.M
	d = j1
	goto b
br:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	if bZ != -2147483647 {
		goto O
	}
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+136)))
	if uint32(j0) < 49 {
		goto O
	}
	as = m.Env.Malloc(m, int32(8))
	a = m.M
	if as == 0 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = 36
	d6 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(d6)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = as
	d7 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d7
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(d6)
	*(*int32)(unsafe.Add(a, uint32(l0))) = d7
	d8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(as))) = d8 + 54767
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d8 + 493680
	goto d
az:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = U
	d5 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d5
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(l0))) = d5
	jZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = jZ + 493680
	goto d
aw:
	gu = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	if gu != -2147483647 {
		goto bs
	}
	switch l1&255 + -2 {
	default:
	case 1, 6:
		goto bt
	case 2, 3:
		goto bu
	case 4, 5:
		goto bv
	case 7:
		goto bw
	case 8:
		goto bx
	case 9:
		goto by
	case 10:
		goto bz
	case 11:
		goto bA
	case 12:
		goto bB
	case 13:
		goto bC
	case 14:
		goto bD
	case 15, 18:
		goto bE
	case 16:
		goto bF
	case 17:
		goto bG
	case 19:
		goto bH
	case 20:
		goto bI
	case 21:
		goto bJ
	case 22:
		goto bK
	case 23, 24, 29, 33, 34, 35, 36:
		goto bL
	case 25:
		goto bM
	case 26:
		goto bN
	case 27:
		goto bO
	case 28:
		goto bP
	case 30:
		goto bQ
	case 31:
		goto bR
	case 32:
		goto bS
	case 37:
		goto bT
	}
	Fn346(m, b+8, c)
	a = m.M
	gV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if gV != 0 {
		goto bU
	}
	Fn347(m, b+112, b+16)
	a = m.M
	gW = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if gW == 0 {
		goto c
	}
	mS = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mV
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
at:
	aG = m.Env.Malloc(m, int32(8))
	a = m.M
	if aG == 0 {
		goto br
	}
	gt = m.G1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gt + 43110
	b3 = 41
	U = aG
	goto ay
au:
	aE = b1
	goto av
bV:
	d4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= d4 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d4 + 1
	d = c
	goto b
bW:
	d0 = *(*int32)(unsafe.Add(a, uint32(l3)+184))
	if d0 == 0 {
		goto bX
	}
	Fn395(m, b+112, c, d0)
	a = m.M
	jY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if jY == 0 {
		goto bY
	}
	rx = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = rx
	ry = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ry
	rz = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = rz
	rA = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = rA
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
bZ:
	Fn393(m, b+112, l2)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(b)+116))
	dY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dY == 0 {
		goto b0
	}
	Fn274(m, b+112, dY, dX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	rt = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = rt
	ru = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ru
	rv = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = rv
	rw = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = rw
	goto a
b1:
	Fn390(m, b+360, l2)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(b)+364))
	dN = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if dN == 0 {
		goto b2
	}
	Fn274(m, b+360, dN, dM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	rh = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = rh
	ri = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ri
	rj = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = rj
	rk = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = rk
	goto a
b3:
	Fn388(m, b+112, l2, l3)
	a = m.M
	jK = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if jK == 0 {
		goto c
	}
	rd = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = rd
	re = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = re
	rf = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = rf
	rg = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = rg
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
b4:
	Fn387(m, b+112, l2, l3)
	a = m.M
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if jJ == 0 {
		goto c
	}
	q9 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = q9
	ra = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ra
	rb = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = rb
	rc = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = rc
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
b5:
	dH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dH {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dH + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = c
	dI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = dI
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = dI
	Fn378(m, b+112, b+360, l3)
	a = m.M
	jx = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if jx != 1 {
		goto b7
	}
	qT = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = qT
	qU = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = qU
	qV = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = qV
	qW = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = qW
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
b8:
	ap = b + 112
	jb = m.G0
	f = jb - 96
	m.G0 = f
	dy = *(*int32)(unsafe.Add(a, uint32(l2)))
	jc = Fn448(m, dy)
	a = m.M
	if jc != 0 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = 7
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 15
	aZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aZ + 202508
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = aZ + 60672
	jd = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 40
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = f + 32
	*(*int32)(unsafe.Add(a, uint32(f))) = f + 95
	if jd != 2 {
		goto ca
	}
	je = m.G1
	dz = je + 604904
cb:
	a0 = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dA {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = dA + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(ap))) = dy
cd:
	m.G0 = f + 96
	dB = *(*int32)(unsafe.Add(a, uint32(b)+116))
	dC = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dC == 0 {
		goto ce
	}
	Fn274(m, b+112, dC, dB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	qu = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = qu
	qv = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = qv
	qw = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = qw
	qx = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = qx
	goto a
cf:
	Fn373(m, b+792, c)
	a = m.M
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+792))
	if i6 != 0 {
		goto a4
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+804))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = i7
	qh = *(*int64)(unsafe.Add(a, uint32(b)+796))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = qh
	Fn374(m, b+112, b+360, l3)
	a = m.M
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if i8 != 1 {
		goto cg
	}
	qi = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = qi
	qj = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = qj
	qk = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = qk
	ql = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ql
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
ch:
	dv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dv {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dv + 1
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = c
	dw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = dw
	Fn378(m, b+112, b+360, l3)
	a = m.M
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if i5 != 1 {
		goto c
	}
	qd = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = qd
	qe = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = qe
	qf = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = qf
	qg = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = qg
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
cj:
	Fn372(m, b+112, c)
	a = m.M
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if i3 != 0 {
		goto a2
	}
	dr = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn362(m, b+112, dr, 4)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(b)+116))
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if i4 == 1 {
		goto a8
	}
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dt
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aY
	an = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	if ao == ds {
		goto m
	}
	du = *(*int32)(unsafe.Add(a, uint32(ao)))
	if du < 1073741824 {
		goto a7
	}
	goto m
ck:
	p0 = *(*int64)(unsafe.Add(a, uint32(l3)+160))
	*(*int64)(unsafe.Add(a, uint32(l3)+160)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = p0
	iV = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = iV + 44
	Fn369(m, b+112, l2)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(b)+116))
	dp = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dp == 0 {
		goto cl
	}
	Fn274(m, b+112, dp, do)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = p1
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = p2
	p3 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = p3
	p4 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p4
	goto M
cm:
	pN = *(*int64)(unsafe.Add(a, uint32(l3)+160))
	*(*int64)(unsafe.Add(a, uint32(l3)+160)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = pN
	iO = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = iO + 44
	Fn364(m, b+112, l2)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(b)+116))
	dl = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if dl == 0 {
		goto cn
	}
	Fn274(m, b+112, dl, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	pO = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = pO
	pP = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = pP
	pQ = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = pQ
	pR = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = pR
	goto L
co:
	dg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn362(m, b+112, dg, 4)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(b)+116))
	iN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if iN == 1 {
		goto bb
	}
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aW
	al = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	am = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	if am == dh {
		goto l
	}
	dj = *(*int32)(unsafe.Add(a, uint32(am)))
	if dj < 1073741824 {
		goto ba
	}
	goto l
cp:
	dc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn362(m, b+112, dc, 4)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(b)+116))
	iM = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if iM == 1 {
		goto be
	}
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = de
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aV
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	if ak == dd {
		goto k
	}
	df = *(*int32)(unsafe.Add(a, uint32(ak)))
	if df < 1073741824 {
		goto bd
	}
	goto k
cq:
	db = b + 112
	Fn354(m, db, c)
	a = m.M
	iL = Fn355(m, db)
	a = m.M
	d = iL
	goto b
cr:
	iG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(iG)+87)))
	if iH&32 != 0 {
		goto b5
	}
	iI = m.G14
	da = *(*int32)(unsafe.Add(a, uint32(iI)))
	if 1073741823 < da {
		goto cs
	}
	iJ = m.G14
	*(*int32)(unsafe.Add(a, uint32(iJ))) = da + 1
cs:
	iK = m.G14
	Fn274(m, b+112, c, iK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	pJ = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = pJ
	pK = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = pK
	pL = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = pL
	pM = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = pM
	goto a
ct:
	iB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(iB)+87)))
	if iC&32 != 0 {
		goto ch
	}
	iD = m.G14
	c9 = *(*int32)(unsafe.Add(a, uint32(iD)))
	if 1073741823 < c9 {
		goto cu
	}
	iE = m.G14
	*(*int32)(unsafe.Add(a, uint32(iE))) = c9 + 1
cu:
	iF = m.G14
	Fn274(m, b+112, c, iF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	pF = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = pF
	pG = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = pG
	pH = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = pH
	pI = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = pI
	goto a
cv:
	iw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(iw)+87)))
	if ix&4 != 0 {
		goto co
	}
	iy = m.G16
	c8 = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < c8 {
		goto cw
	}
	iz = m.G16
	*(*int32)(unsafe.Add(a, uint32(iz))) = c8 + 1
cw:
	iA = m.G16
	Fn274(m, b+112, c, iA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	pB = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = pB
	pC = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = pC
	pD = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = pD
	pE = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = pE
	goto a
cx:
	ir = *(*int32)(unsafe.Add(a, uint32(c)+4))
	is = int32(*(*uint8)(unsafe.Add(a, uint32(ir)+87)))
	if is&2 != 0 {
		goto cp
	}
	it = m.G5
	c7 = *(*int32)(unsafe.Add(a, uint32(it)))
	if 1073741823 < c7 {
		goto cy
	}
	iu = m.G5
	*(*int32)(unsafe.Add(a, uint32(iu))) = c7 + 1
cy:
	iv = m.G5
	Fn274(m, b+112, c, iv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	px = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = px
	py = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = py
	pz = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = pz
	pA = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = pA
	goto a
bT:
	c3 = *(*int32)(unsafe.Add(a, uint32(l3)+184))
	if c3 == 0 {
		goto cz
	}
	Fn395(m, b+112, c, c3)
	a = m.M
	in = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if in == 0 {
		goto cA
	}
	pl = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = pl
	pm = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = pm
	pn = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = pn
	po = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = po
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
cB:
	ph = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ph
	pi = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = pi
	pj = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = pj
	pk = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = pk
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
bS:
	Fn393(m, b+112, l2)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if c1 == 0 {
		goto cC
	}
	Fn274(m, b+112, c1, c0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	pd = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = pd
	pe = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = pe
	pf = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = pf
	pg = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = pg
	goto a
bR:
	Fn392(m, b+672, l2)
	a = m.M
	ij = *(*int32)(unsafe.Add(a, uint32(b)+672))
	if ij != 0 {
		goto aR
	}
	ik = Fn355(m, b+672|4)
	a = m.M
	d = ik
	goto b
bQ:
	Fn391(m, b+112, l2)
	a = m.M
	ii = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ii == 0 {
		goto c
	}
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = o9
	pa = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = pa
	pb = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = pb
	pc = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = pc
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
bP:
	Fn390(m, b+112, l2)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cX = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cX == 0 {
		goto cD
	}
	Fn274(m, b+112, cX, cW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = o5
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = o6
	o7 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = o7
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o8
	goto a
bO:
	af = m.G1
	ib = m.G0
	H = ib - 16
	m.G0 = H
	oW = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(H)+4)) = oW
	ic = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(H))) = H + 15
	if ic != 2 {
		goto cE
	}
	cR = af + 503580
cF:
	m.G0 = H + 16
	ie = *(*int32)(unsafe.Add(a, uint32(cR)))
	Fn389(m, b+112, c, ie)
	a = m.M
	ig = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ig != 0 {
		goto cG
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = s
	Fn333(m, b+112, b+360, l3)
	a = m.M
	ih = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ih != 1 {
		goto cH
	}
	oX = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = oX
	oY = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = oZ
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	cS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cS {
		goto a
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cT
	if cT != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto a
bN:
	Fn388(m, b+112, l2, l3)
	a = m.M
	ia = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ia == 0 {
		goto c
	}
	oS = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = oT
	oU = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = oV
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
bM:
	Fn387(m, b+112, l2, l3)
	a = m.M
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if h9 == 0 {
		goto c
	}
	oO = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = oO
	oP = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = oQ
	oR = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = oR
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
bK:
	Fn385(m, b+632, c)
	a = m.M
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if h6 != 0 {
		goto aP
	}
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+205)))
	Fn386(m, b+112, h7, b+632|4)
	a = m.M
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if h8 != 1 {
		goto c
	}
	oK = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = oK
	oL = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = oM
	oN = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = oN
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
bJ:
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+204)))
	ae = b + 360
	h1 = m.G0
	k = h1 - 80
	m.G0 = k
	cN = *(*int32)(unsafe.Add(a, uint32(l2)))
	h2 = Fn340(m, cN)
	a = m.M
	if h2 != 0 {
		goto cI
	}
	Fn450(m, k+8)
	a = m.M
	h3 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if h3 == 1 {
		goto cJ
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(h4)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cO {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = cO + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(ae))) = cN
cL:
	m.G0 = k + 80
	cP = *(*int32)(unsafe.Add(a, uint32(b)+364))
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if cQ == 0 {
		goto cM
	}
	Fn274(m, b+360, cQ, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	oC = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = oE
	oF = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = oF
	goto a
bI:
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+204)))
	ad = b + 360
	hV = m.G0
	j = hV - 80
	m.G0 = j
	cJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	hW = Fn339(m, cJ)
	a = m.M
	if hW != 0 {
		goto cN
	}
	Fn450(m, j+8)
	a = m.M
	hX = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if hX == 1 {
		goto cO
	}
	hY = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(hY)))
	cK = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cK {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cK + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(ad))) = cJ
cQ:
	m.G0 = j + 80
	cL = *(*int32)(unsafe.Add(a, uint32(b)+364))
	cM = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if cM == 0 {
		goto cR
	}
	Fn274(m, b+360, cM, cL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	oq = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = oq
	or = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = or
	os = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = os
	ot = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ot
	goto a
bH:
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+204)))
	ac = b + 360
	hP = m.G0
	i = hP - 80
	m.G0 = i
	cF = *(*int32)(unsafe.Add(a, uint32(l2)))
	hQ = Fn338(m, cF)
	a = m.M
	if hQ != 0 {
		goto cS
	}
	Fn450(m, i+8)
	a = m.M
	hR = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if hR == 1 {
		goto cT
	}
	hS = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(hS)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cG {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cG + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(ac))) = cF
cV:
	m.G0 = i + 80
	cH = *(*int32)(unsafe.Add(a, uint32(b)+364))
	cI = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if cI == 0 {
		goto cW
	}
	Fn274(m, b+360, cI, cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	oe = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = oe
	of = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = of
	og = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = og
	oh = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = oh
	goto a
cX:
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cD {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cD + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = c
	cE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = cE
	Fn378(m, b+112, b+360, l3)
	a = m.M
	hN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if hN != 1 {
		goto c
	}
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = n8
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n9
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
bG:
	ab = b + 112
	hC = m.G0
	e = hC - 96
	m.G0 = e
	cy = *(*int32)(unsafe.Add(a, uint32(l2)))
	hD = Fn448(m, cy)
	a = m.M
	if hD != 0 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 7
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 15
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aL + 202508
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = aL + 60672
	hE = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 40
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e + 32
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 95
	if hE != 2 {
		goto c0
	}
	hF = m.G1
	cz = hF + 604904
c1:
	aM = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cA {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cA + 1
c2:
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(ab))) = cy
c3:
	m.G0 = e + 96
	cB = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cC = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cC == 0 {
		goto c4
	}
	Fn274(m, b+112, cC, cB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	nT = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = nW
	goto a
bF:
	Fn373(m, b+552, c)
	a = m.M
	hz = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if hz != 0 {
		goto aO
	}
	hA = *(*int32)(unsafe.Add(a, uint32(b)+564))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = hA
	nK = *(*int64)(unsafe.Add(a, uint32(b)+556))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = nK
	Fn374(m, b+112, b+360, l3)
	a = m.M
	hB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if hB != 1 {
		goto c
	}
	nL = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = nN
	nO = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = nO
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
bD:
	Fn372(m, b+112, c)
	a = m.M
	hx = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if hx != 0 {
		goto aM
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn362(m, b+112, cu, 4)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(b)+116))
	hy = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if hy == 1 {
		goto bi
	}
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aK
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	if aa == cv {
		goto g
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aa)))
	if cx < 1073741824 {
		goto bh
	}
	goto g
bC:
	nx = *(*int64)(unsafe.Add(a, uint32(l3)+160))
	*(*int64)(unsafe.Add(a, uint32(l3)+160)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = nx
	hr = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = hr + 44
	Fn369(m, b+112, l2)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ct == 0 {
		goto c5
	}
	Fn274(m, b+112, ct, cs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ny = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = nA
	nB = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = nB
	goto A
bB:
	nk = *(*int64)(unsafe.Add(a, uint32(l3)+160))
	*(*int64)(unsafe.Add(a, uint32(l3)+160)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = nk
	hm = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = hm + 44
	Fn364(m, b+112, l2)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cq == 0 {
		goto c6
	}
	Fn274(m, b+112, cq, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	nl = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = no
	goto z
c7:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn362(m, b+112, cl, 4)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(b)+116))
	hl = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if hl == 1 {
		goto bl
	}
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aI
	X = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	if Y == cm {
		goto f
	}
	co = *(*int32)(unsafe.Add(a, uint32(Y)))
	if co < 1073741824 {
		goto bk
	}
	goto f
c8:
	ch = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn362(m, b+112, ch, 4)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(b)+116))
	hk = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if hk == 1 {
		goto bo
	}
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aH
	V = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	W = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	if W == ci {
		goto e
	}
	ck = *(*int32)(unsafe.Add(a, uint32(W)))
	if ck < 1073741824 {
		goto bn
	}
	goto e
by:
	Fn360(m, b+112, l2)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cg == 0 {
		goto c9
	}
	Fn274(m, b+112, cg, cf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	nc = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = nf
	goto a
da:
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+206)))
	he = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn358(m, b+432, hd, c+16, he)
	a = m.M
	hf = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if hf != 1 {
		goto db
	}
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = m6
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
dc:
	Fn356(m, b+112, c)
	a = m.M
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if g7 != 1 {
		goto dd
	}
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+132))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+140))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = m2
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g9
	goto a
bt:
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= ce {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ce + 1
	d = c
	goto b
bv:
	cd = b + 112
	Fn354(m, cd, c)
	a = m.M
	g6 = Fn355(m, cd)
	a = m.M
	d = g6
	goto b
bu:
	Fn353(m, b+112, c)
	a = m.M
	bY = *(*float64)(unsafe.Add(a, uint32(b)+120))
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if g1 != 0 {
		goto aB
	}
	if uint64(base.I64_reinterpret_f64(bY)<<1) < 18437736874454810624 {
		goto de
	}
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+207)))
	if g2&255 == 0 {
		goto df
	}
de:
	if l1&255 != 4 {
		goto bq
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= cb {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cb + 1
	d = c
	goto b
bL:
	Fn345(m, b+112, c)
	a = m.M
	gU = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if gU != 0 {
		goto cB
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+116))
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < L {
		d = r
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = L + 1
	if L == 1073741823 {
		d = r
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = L
	if L != 0 {
		d = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	d = r
	goto b
bE:
	gP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(gP)+87)))
	if gQ&32 != 0 {
		goto cX
	}
	gR = m.G14
	b9 = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < b9 {
		goto dg
	}
	gS = m.G14
	*(*int32)(unsafe.Add(a, uint32(gS))) = b9 + 1
dg:
	gT = m.G14
	Fn274(m, b+112, c, gT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	mO = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mR
	goto a
bA:
	gK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(gK)+87)))
	if gL&4 != 0 {
		goto c7
	}
	gM = m.G16
	b8 = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < b8 {
		goto dh
	}
	gN = m.G16
	*(*int32)(unsafe.Add(a, uint32(gN))) = b8 + 1
dh:
	gO = m.G16
	Fn274(m, b+112, c, gO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	mK = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mN
	goto a
bz:
	gF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(gF)+87)))
	if gG&2 != 0 {
		goto c8
	}
	gH = m.G5
	b7 = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741823 < b7 {
		goto di
	}
	gI = m.G5
	*(*int32)(unsafe.Add(a, uint32(gI))) = b7 + 1
di:
	gJ = m.G5
	Fn274(m, b+112, c, gJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	mG = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mJ
	goto a
bx:
	gA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(gA)+87)))
	if gB&8 != 0 {
		goto da
	}
	gC = m.G25
	b6 = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < b6 {
		goto dj
	}
	gD = m.G25
	*(*int32)(unsafe.Add(a, uint32(gD))) = b6 + 1
dj:
	gE = m.G25
	Fn274(m, b+400, c, gE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	mC = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mF
	goto a
bw:
	gv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(gv)+87)))
	if gw&16 != 0 {
		goto dc
	}
	gx = m.G6
	b5 = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < b5 {
		goto dk
	}
	gy = m.G6
	*(*int32)(unsafe.Add(a, uint32(gy))) = b5 + 1
dk:
	gz = m.G6
	Fn274(m, b+360, c, gz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	my = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mB
	goto a
bs:
	switch l1&255 + -7 {
	case 0:
		goto cq
	default:
		goto bV
	case 5:
		goto cx
	case 6:
		goto cv
	case 7:
		goto cm
	case 8:
		goto ck
	case 9:
		goto cj
	case 10:
		goto ct
	case 11:
		goto cf
	case 12:
		goto b8
	case 13:
		goto cr
	case 20:
		goto b4
	case 21:
		goto b3
	case 23:
		goto b1
	case 27:
		goto bZ
	case 32:
		goto bW
	}
bU:
	Fn348(m, b+8)
	a = m.M
	ca = b + 360
	Fn349(m, ca, c)
	a = m.M
	gX = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = base.I64_extend_i32_u(gX+43)<<32 | base.I64_extend_i32_u(ca)
	gY = m.G1
	Fn351(m, b+112, gY+748, b+400)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	mW = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mZ
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+360))
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+364))
	Fn352(m, gZ, g0)
	a = m.M
	goto a
df:
	g3 = m.G15
	cc = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741824 <= cc {
		goto dl
	}
	g4 = m.G15
	*(*int32)(unsafe.Add(a, uint32(g4))) = cc + 1
dl:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	g5 = m.G15
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g5
	goto a
dd:
	ha = *(*int32)(unsafe.Add(a, uint32(b)+116))
	hb = *(*int32)(unsafe.Add(a, uint32(b)+120))
	hc = Fn357(m, ha, hb)
	a = m.M
	d = hc
	goto b
db:
	hg = *(*int32)(unsafe.Add(a, uint32(b)+444))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = hg
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+436))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = m7
	Fn359(m, b+112, b+360)
	a = m.M
	hh = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if hh != 1 {
		goto c
	}
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = m9
	na = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = na
	nb = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = nb
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
c9:
	hi = *(*int32)(unsafe.Add(a, uint32(cf)))
	Fn361(m, b+112, hi, l3+206)
	a = m.M
	hj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if hj != 1 {
		goto c
	}
	ng = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = nj
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
c6:
	aJ = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cr {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cr + 1
dm:
	hn = Fn365(m, aJ)
	a = m.M
	Fn366(m, b+472, hn, b+360)
	a = m.M
	ho = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if ho == 1 {
		np = *(*int64)(unsafe.Add(a, uint32(b)+504))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = np
		nq = *(*int64)(unsafe.Add(a, uint32(b)+496))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = nq
		nr = *(*int64)(unsafe.Add(a, uint32(b)+488))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = nr
		ns = *(*int64)(unsafe.Add(a, uint32(b)+480))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ns
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		goto z
	}
	hp = m.G1
	Fn367(m, b+360)
	a = m.M
	Fn368(m, b+112, b+472|4, hp+500392)
	a = m.M
	hq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if hq != 1 {
		goto c
	}
	nt = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = nw
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
c5:
	hs = *(*int32)(unsafe.Add(a, uint32(cs)))
	ht = Fn370(m, hs)
	a = m.M
	Fn371(m, b+512, ht, b+360)
	a = m.M
	hu = *(*int32)(unsafe.Add(a, uint32(b)+512))
	if hu == 1 {
		nC = *(*int64)(unsafe.Add(a, uint32(b)+544))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = nC
		nD = *(*int64)(unsafe.Add(a, uint32(b)+536))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = nD
		nE = *(*int64)(unsafe.Add(a, uint32(b)+528))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = nE
		nF = *(*int64)(unsafe.Add(a, uint32(b)+520))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = nF
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		goto A
	}
	hv = m.G1
	Fn367(m, b+360)
	a = m.M
	Fn368(m, b+112, b+512|4, hv+500408)
	a = m.M
	hw = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if hw != 1 {
		goto c
	}
	nG = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = nG
	nH = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = nH
	nI = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = nI
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = nJ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
dn:
	nP = *(*int64)(unsafe.Add(a, uint32(e)+80))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(e)+72))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = nQ
	nR = *(*int64)(unsafe.Add(a, uint32(e)+64))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(e)+56))
	*(*int64)(unsafe.Add(a, uint32(e))) = nS
	aN = m.G1
	Fn223(m, aN+475994, 43, e, aN+492800, aN+515212)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cZ:
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = l2
	goto c3
c0:
	hG = m.G1
	Fn449(m, e+48, hG+604900, e)
	a = m.M
	hH = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if hH != 0 {
		goto dn
	}
	hI = *(*int32)(unsafe.Add(a, uint32(e)+52))
	cz = hI
	goto c1
c4:
	hJ = *(*int32)(unsafe.Add(a, uint32(cB)))
	Fn376(m, b+592, hJ)
	a = m.M
	hK = *(*int32)(unsafe.Add(a, uint32(b)+592))
	if hK == 1 {
		nX = *(*int64)(unsafe.Add(a, uint32(b)+624))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = nX
		nY = *(*int64)(unsafe.Add(a, uint32(b)+616))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = nY
		nZ = *(*int64)(unsafe.Add(a, uint32(b)+608))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = nZ
		n0 = *(*int64)(unsafe.Add(a, uint32(b)+600))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n0
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		goto a
	}
	hL = *(*int32)(unsafe.Add(a, uint32(b)+604))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = hL
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+596))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = n1
	Fn377(m, b+112, b+360, l3)
	a = m.M
	hM = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if hM != 1 {
		goto c
	}
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = n2
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n5
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
cT:
	oa = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+72)) = oa
	ob = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+64)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+56)) = oc
	od = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = od
	aP = m.G1
	Fn223(m, aP+206064, 33, i+48, aP+525636, aP+526316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cS:
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = l2
	goto cV
cW:
	Fn380(m, b+112, hO, cH)
	a = m.M
	hT = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if hT != 1 {
		goto c
	}
	oi = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ok
	ol = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ol
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
cO:
	om = *(*int64)(unsafe.Add(a, uint32(j)+40))
	*(*int64)(unsafe.Add(a, uint32(j)+72)) = om
	on = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+64)) = on
	oo = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+56)) = oo
	op = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = op
	aR = m.G1
	Fn223(m, aR+206064, 33, j+48, aR+525636, aR+526316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = l2
	goto cQ
cR:
	Fn382(m, b+112, hU, cL)
	a = m.M
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if hZ != 1 {
		goto c
	}
	ou = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ou
	ov = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ow
	ox = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ox
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
cJ:
	oy = *(*int64)(unsafe.Add(a, uint32(k)+40))
	*(*int64)(unsafe.Add(a, uint32(k)+72)) = oy
	oz = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+64)) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+56)) = oA
	oB = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = oB
	aT = m.G1
	Fn223(m, aT+206064, 33, k+48, aT+525636, aT+526316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = l2
	goto cL
cM:
	Fn384(m, b+112, h0, cP)
	a = m.M
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if h5 != 1 {
		goto c
	}
	oG = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = oG
	oH = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = oI
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = oJ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
cE:
	id = Fn272(m, af+503576, H)
	a = m.M
	cR = id
	goto cF
cG:
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = o1
	o2 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = o2
	o3 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = o3
	o4 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
cH:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cU {
		d = aU
		goto b
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cV
	if cV != 0 {
		d = aU
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	d = aU
	goto b
cD:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 17179869184
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	if ah == cY {
		goto i
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if cZ < 1073741824 {
		goto bg
	}
	goto i
cC:
	c2 = b + 112
	il = *(*int32)(unsafe.Add(a, uint32(c0)))
	Fn394(m, c2, il)
	a = m.M
	im = Fn355(m, c2)
	a = m.M
	d = im
	goto b
cz:
	io = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+197)))
	if io != 0 {
		goto do
	}
	ip = *(*int32)(unsafe.Add(a, uint32(c+4)))
	Fn396(m, b+112, ip)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	pp = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = pp
	pq = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = pq
	pr = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = pr
	ps = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ps
	goto a
cA:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = ai
	Fn333(m, l0, b+360, l3)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c4 {
		goto a
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c5
	if c5 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto a
do:
	c6 = b + 360
	Fn397(m, c6, c)
	a = m.M
	Fn359(m, b+112, c6)
	a = m.M
	iq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if iq != 1 {
		goto c
	}
	pt = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = pt
	pu = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = pu
	pv = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = pv
	pw = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = pw
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
cn:
	aX = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dm {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = dm + 1
dp:
	iP = Fn365(m, aX)
	a = m.M
	Fn366(m, b+712, iP, b+360)
	a = m.M
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+712))
	if iQ == 1 {
		pS = *(*int64)(unsafe.Add(a, uint32(b)+744))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = pS
		pT = *(*int64)(unsafe.Add(a, uint32(b)+736))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = pT
		pU = *(*int64)(unsafe.Add(a, uint32(b)+728))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = pU
		pV = *(*int64)(unsafe.Add(a, uint32(b)+720))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = pV
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		goto L
	}
	iR = *(*int32)(unsafe.Add(a, uint32(b)+724))
	iS = *(*int32)(unsafe.Add(a, uint32(b)+720))
	Fn367(m, b+360)
	a = m.M
	Fn398(m, b+112, iS, iR)
	a = m.M
	dn = b + 712 | 4
	iT = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if iT == 1 {
		pW = *(*int64)(unsafe.Add(a, uint32(b)+144))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = pW
		pX = *(*int64)(unsafe.Add(a, uint32(b)+136))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = pX
		pY = *(*int64)(unsafe.Add(a, uint32(b)+128))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = pY
		pZ = *(*int64)(unsafe.Add(a, uint32(b)+120))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = pZ
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		Fn399(m, dn)
		a = m.M
		goto a
	}
	iU = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn399(m, dn)
	a = m.M
	d = iU
	goto b
cl:
	iW = *(*int32)(unsafe.Add(a, uint32(do)))
	iX = Fn370(m, iW)
	a = m.M
	Fn371(m, b+752, iX, b+360)
	a = m.M
	iY = *(*int32)(unsafe.Add(a, uint32(b)+752))
	if iY == 1 {
		p5 = *(*int64)(unsafe.Add(a, uint32(b)+784))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = p5
		p6 = *(*int64)(unsafe.Add(a, uint32(b)+776))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = p6
		p7 = *(*int64)(unsafe.Add(a, uint32(b)+768))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = p7
		p8 = *(*int64)(unsafe.Add(a, uint32(b)+760))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p8
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		goto M
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+764))
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+760))
	Fn367(m, b+360)
	a = m.M
	Fn400(m, b+112, i0, iZ)
	a = m.M
	dq = b + 752 | 4
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if i1 == 1 {
		p9 = *(*int64)(unsafe.Add(a, uint32(b)+144))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = p9
		qa = *(*int64)(unsafe.Add(a, uint32(b)+136))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = qa
		qb = *(*int64)(unsafe.Add(a, uint32(b)+128))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = qb
		qc = *(*int64)(unsafe.Add(a, uint32(b)+120))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = qc
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		Fn399(m, dq)
		a = m.M
		goto a
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn399(m, dq)
	a = m.M
	d = i2
	goto b
cg:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = dx
	Fn401(m, b+112, dx)
	a = m.M
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if i9 == 1 {
		qm = *(*int64)(unsafe.Add(a, uint32(b)+144))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = qm
		qn = *(*int64)(unsafe.Add(a, uint32(b)+136))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = qn
		qo = *(*int64)(unsafe.Add(a, uint32(b)+128))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = qo
		qp = *(*int64)(unsafe.Add(a, uint32(b)+120))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = qp
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		Fn402(m, b+400)
		a = m.M
		goto a
	}
	ja = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn402(m, b+400)
	a = m.M
	d = ja
	goto b
dq:
	qq = *(*int64)(unsafe.Add(a, uint32(f)+80))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = qq
	qr = *(*int64)(unsafe.Add(a, uint32(f)+72))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = qr
	qs = *(*int64)(unsafe.Add(a, uint32(f)+64))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = qs
	qt = *(*int64)(unsafe.Add(a, uint32(f)+56))
	*(*int64)(unsafe.Add(a, uint32(f))) = qt
	a1 = m.G1
	Fn223(m, a1+475994, 43, f, a1+492800, a1+515212)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = l2
	goto cd
ca:
	jf = m.G1
	Fn449(m, f+48, jf+604900, f)
	a = m.M
	jg = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if jg != 0 {
		goto dq
	}
	jh = *(*int32)(unsafe.Add(a, uint32(f)+52))
	dz = jh
	goto cb
ce:
	ji = *(*int32)(unsafe.Add(a, uint32(dB)))
	Fn376(m, b+832, ji)
	a = m.M
	jj = *(*int32)(unsafe.Add(a, uint32(b)+832))
	if jj == 1 {
		qy = *(*int64)(unsafe.Add(a, uint32(b)+864))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = qy
		qz = *(*int64)(unsafe.Add(a, uint32(b)+856))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = qz
		qA = *(*int64)(unsafe.Add(a, uint32(b)+848))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = qA
		qB = *(*int64)(unsafe.Add(a, uint32(b)+840))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = qB
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		goto a
	}
	jk = *(*int32)(unsafe.Add(a, uint32(b)+844))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = jk
	qC = *(*int64)(unsafe.Add(a, uint32(b)+836))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = qC
	Fn377(m, b+112, b+360, l3)
	a = m.M
	jl = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if jl == 1 {
		qD = *(*int64)(unsafe.Add(a, uint32(b)+144))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = qD
		qE = *(*int64)(unsafe.Add(a, uint32(b)+136))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = qE
		qF = *(*int64)(unsafe.Add(a, uint32(b)+128))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = qF
		qG = *(*int64)(unsafe.Add(a, uint32(b)+120))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = qG
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = dD
	I = b + 112
	jm = m.G0
	g = jm - 80
	m.G0 = g
	dE = 11
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = dE
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = dE
	a2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a2 + 43813
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = a2 + 42205
	jn = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = g + 16
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = g + 8
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = g + 79
	if jn != 2 {
		goto dr
	}
	jo = m.G1
	dF = jo + 604592
ds:
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = dF
	dG = 0
dt:
	*(*int32)(unsafe.Add(a, uint32(I))) = dG
	m.G0 = g + 80
	js = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if js != 1 {
		goto du
	}
	qL = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = qL
	qM = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = qM
	qN = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = qN
	qO = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = qO
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Fn402(m, b+400)
	a = m.M
	goto a
dv:
	qH = *(*int64)(unsafe.Add(a, uint32(g)+56))
	*(*int64)(unsafe.Add(a, uint32(I)+32)) = qH
	qI = *(*int64)(unsafe.Add(a, uint32(g)+48))
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = qI
	qJ = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = qJ
	qK = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = qK
	dG = 1
	goto dt
dr:
	jp = m.G1
	Fn449(m, g+24, jp+604588, g+64)
	a = m.M
	jq = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if jq != 0 {
		goto dv
	}
	jr = *(*int32)(unsafe.Add(a, uint32(g)+28))
	dF = jr
	goto ds
du:
	jt = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	Fn404(m, b+360, dD, ju)
	a = m.M
	jv = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if jv == 1 {
		qP = *(*int64)(unsafe.Add(a, uint32(b)+392))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = qP
		qQ = *(*int64)(unsafe.Add(a, uint32(b)+384))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = qQ
		qR = *(*int64)(unsafe.Add(a, uint32(b)+376))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = qR
		qS = *(*int64)(unsafe.Add(a, uint32(b)+368))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = qS
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		goto a
	}
	jw = *(*int32)(unsafe.Add(a, uint32(b)+364))
	d = jw
	goto b
b7:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = dJ
	J = b + 112
	jy = m.G0
	h = jy - 80
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 7
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 11
	a3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = a3 + 43813
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = a3 + 42229
	jz = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = h + 8
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = h + 79
	if jz != 2 {
		goto dw
	}
	jA = m.G1
	dK = jA + 604616
dx:
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = dK
	dL = 0
dy:
	*(*int32)(unsafe.Add(a, uint32(J))) = dL
	m.G0 = h + 80
	jE = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if jE != 1 {
		goto dz
	}
	q1 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = q1
	q2 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = q2
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = q3
	q4 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Fn402(m, b+400)
	a = m.M
	goto a
dA:
	qX = *(*int64)(unsafe.Add(a, uint32(h)+56))
	*(*int64)(unsafe.Add(a, uint32(J)+32)) = qX
	qY = *(*int64)(unsafe.Add(a, uint32(h)+48))
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = qY
	qZ = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = qZ
	q0 = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = q0
	dL = 1
	goto dy
dw:
	jB = m.G1
	Fn449(m, h+24, jB+604612, h+64)
	a = m.M
	jC = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if jC != 0 {
		goto dA
	}
	jD = *(*int32)(unsafe.Add(a, uint32(h)+28))
	dK = jD
	goto dx
dz:
	jF = *(*int32)(unsafe.Add(a, uint32(b)+116))
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	Fn404(m, b+360, dJ, jG)
	a = m.M
	jH = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if jH == 1 {
		q5 = *(*int64)(unsafe.Add(a, uint32(b)+392))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = q5
		q6 = *(*int64)(unsafe.Add(a, uint32(b)+384))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = q6
		q7 = *(*int64)(unsafe.Add(a, uint32(b)+376))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = q7
		q8 = *(*int64)(unsafe.Add(a, uint32(b)+368))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q8
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		goto a
	}
	jI = *(*int32)(unsafe.Add(a, uint32(b)+364))
	d = jI
	goto b
b2:
	jL = m.G1
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(jL)+uint32(_consts[5]))))
	if jM == 3 {
		goto dB
	}
	Fn406(m)
	a = m.M
dB:
	jN = m.G1
	t = b + 112
	a4 = *(*int32)(unsafe.Add(a, uint32(dM)))
	a5 = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[6])))
	dO = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dO {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = dO + 1
dC:
	dP = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = dP + 1
	if dP < 0 {
		goto dD
	}
	Fn485(m, t, l3)
	a = m.M
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(t)+232)) = dQ
	*(*int32)(unsafe.Add(a, uint32(t)+224)) = a4
	*(*int32)(unsafe.Add(a, uint32(t)+228)) = a5
	gn = 0
	*(*int64)(unsafe.Add(a, uint32(t)+236)) = gn
	*(*int64)(unsafe.Add(a, uint32(t)+216)) = gn
	*(*uint8)(unsafe.Add(a, uint32(t)+244)) = uint8(dQ)
	K = b + 360
	dR = b + 112
	jO = m.G0
	l = jO - 48
	m.G0 = l
	dS = m.G1
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(dS)+uint32(_consts[7]))))
	if jP != 3 {
		goto dE
	}
	dT = dS + 509860
dF:
	jS = *(*int32)(unsafe.Add(a, uint32(dT)))
	jT = m.G8
	Fn222(m, l+8, jT, jS)
	a = m.M
	dU = 1
	jU = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if jU != dU {
		goto dG
	}
	rl = *(*int64)(unsafe.Add(a, uint32(l)+40))
	*(*int64)(unsafe.Add(a, uint32(K)+32)) = rl
	rm = *(*int64)(unsafe.Add(a, uint32(l)+32))
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = rm
	rn = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = rn
	ro = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = ro
	Fn487(m, dR)
	a = m.M
	dW = dU
dH:
	*(*int32)(unsafe.Add(a, uint32(K))) = dW
	m.G0 = l + 48
	jW = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if jW != 1 {
		goto dI
	}
	rp = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = rp
	rq = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = rq
	rr = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = rr
	rs = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = rs
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
dD:
	base.Wasm_trap_unreachable()
	for {
	}
dJ:
	jV = m.G1
	Fn225(m, l+16, jV+42071, 21)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dE:
	Fn486(m, l+8)
	a = m.M
	jQ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if jQ != 0 {
		goto dJ
	}
	jR = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dT = jR
	goto dF
dG:
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	base.MemoryCopy(m, a6+8, dR, int32(248))
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = a6
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(a6)+256)) = dV
	dW = dV
	goto dH
dI:
	jX = *(*int32)(unsafe.Add(a, uint32(b)+364))
	d = jX
	goto b
b0:
	aq = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dZ {
		d = aq
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dZ + 1
	d = aq
	goto b
bX:
	d3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= d3 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d3 + 1
	d = c
	goto b
bY:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = ar
	Fn333(m, l0, b+360, l3)
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < d1 {
		goto a
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = d2
	if d2 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	goto a
bp:
	Fn256(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	Fn256(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	Fn256(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	Fn256(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	Fn256(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	Fn256(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	u = *(*int32)(unsafe.Add(a, uint32(b)+116))
	at = b + 120
	a8 = 0
	a9 = dt
	N = eb
dK:
	Fn297(m, b+112, u)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ed == 2 {
		goto dL
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+116))
	rJ = *(*int64)(unsafe.Add(a, uint32(at)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = rJ
	rK = *(*int64)(unsafe.Add(a, uint32(at)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = rK
	rL = *(*int64)(unsafe.Add(a, uint32(at)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = rL
	rM = *(*int64)(unsafe.Add(a, uint32(at)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = rM
	if ed&1 == 0 {
		goto dM
	}
	rN = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = rN
	rO = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = rO
	rP = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = rP
	rQ = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = rQ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
o:
	ek = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ek {
		goto n
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = el
	if el != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto n
P:
	es = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < es {
		goto Q
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = et
	if et != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	a8 = a8 + 1
	a9 = eq
	N = er
	goto dK
dN:
	kp = *(*int32)(unsafe.Add(a, uint32(b)+116))
	kq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if N != kq {
		bc = a9
		goto R
	}
	av = b + 80
	kr = m.G0
	w = kr - 16
	m.G0 = w
	ba = 4
	em = *(*int32)(unsafe.Add(a, uint32(av)))
	ks = *(*int32)(unsafe.Add(a, uint32(av)+4))
	en = em << 1
	if uint32(ba) < uint32(en) {
		goto dO
	}
	bb = ba
dP:
	eo = 4
	Fn3040(m, w+ba, em, ks, bb, eo, eo)
	a = m.M
	kt = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if kt != 1 {
		goto dQ
	}
	ku = *(*int32)(unsafe.Add(a, uint32(w)+8))
	kv = *(*int32)(unsafe.Add(a, uint32(w)+12))
	Fn257(m, ku, kv)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = v
	Fn414(m, b+112, b+400, a8)
	a = m.M
	kj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if kj != 1 {
		goto dR
	}
	r3 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = r3
	r4 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = r4
	r5 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = r5
	r6 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r6
dS:
	ei = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ei {
		goto o
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ej
	if ej != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto o
dL:
	ee = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ee {
		goto S
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ef
	if ef != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
S:
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j9
	rR = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = rR
	ka = m.G1
	Fn411(m, b+400)
	a = m.M
	Fn368(m, b+112, b+64, ka+500488)
	a = m.M
	kb = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if kb == 1 {
		rS = *(*int64)(unsafe.Add(a, uint32(b)+144))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = rS
		rT = *(*int64)(unsafe.Add(a, uint32(b)+136))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = rT
		rU = *(*int64)(unsafe.Add(a, uint32(b)+128))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = rU
		rV = *(*int64)(unsafe.Add(a, uint32(b)+120))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = rV
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn412(m, b+112, l2)
	a = m.M
	kc = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if kc != 1 {
		goto dT
	}
	rW = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = rW
	rX = *(*int64)(unsafe.Add(a, uint32(b)+132))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = rX
	rY = *(*int64)(unsafe.Add(a, uint32(b)+140))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = rY
	kd = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = kd
	ke = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ke
	eg = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eg {
		goto a
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eh
	if eh != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	goto a
dT:
	kf = *(*int32)(unsafe.Add(a, uint32(b)+116))
	kg = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn413(m, b+360, au, kf, kg)
	a = m.M
	kh = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if kh == 1 {
		rZ = *(*int64)(unsafe.Add(a, uint32(b)+392))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = rZ
		r0 = *(*int64)(unsafe.Add(a, uint32(b)+384))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = r0
		r1 = *(*int64)(unsafe.Add(a, uint32(b)+376))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = r1
		r2 = *(*int64)(unsafe.Add(a, uint32(b)+368))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r2
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		goto a
	}
	ki = *(*int32)(unsafe.Add(a, uint32(b)+364))
	d = ki
	goto b
dR:
	kk = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if kk != 1 {
		eq = a9
		er = N
		goto P
	}
	kl = *(*int32)(unsafe.Add(a, uint32(b)+120))
	r7 = *(*int64)(unsafe.Add(a, uint32(l3)+160))
	km = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = km
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = kl
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r7
	kn = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kn + 44
	Fn333(m, b+112, b+92, l3)
	a = m.M
	ko = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ko != 1 {
		goto dN
	}
	r8 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = r8
	r9 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = r9
	sa = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = sa
	sb = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = sb
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Fn367(m, b+96)
	a = m.M
	goto dS
R:
	*(*int32)(unsafe.Add(a, uint32(bc+N<<2))) = kp
	ep = N + 1
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ep
	Fn367(m, b+96)
	a = m.M
	eq = bc
	er = ep
	goto P
dU:
	kx = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bc = kx
	goto R
dO:
	bb = en
	goto dP
dQ:
	kw = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(av))) = bb
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = kw
	m.G0 = w + 16
	goto dU
I:
	if 1073741823 < bk {
		goto T
	}
	eN = bk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eN
	if eN != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	kO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = kO
	sp = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = sp
	kP = m.G1
	Fn411(m, b+360)
	a = m.M
	Fn416(m, b+112, b+80, kP+500472)
	a = m.M
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if kQ == 0 {
		goto c
	}
	sq = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = sq
	sr = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = sr
	ss = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ss
	st = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = st
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
dV:
	kN = *(*int32)(unsafe.Add(a, uint32(c)))
	bk = kN
	goto I
U:
	eK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eK {
		goto V
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eL
	if eL != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
V:
	eM = be + 1
	if ex != eM {
		be = eM
		bf = bf + 4
		O = eI
		bg = eJ
		goto aY
	}
	goto dV
dW:
	kE = *(*int32)(unsafe.Add(a, uint32(b)+116))
	kF = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if O != kF {
		bj = bg
		goto W
	}
	aw = b + 96
	kG = m.G0
	x = kG - 16
	m.G0 = x
	bh = 4
	eE = *(*int32)(unsafe.Add(a, uint32(aw)))
	kH = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	eF = eE << 1
	if uint32(bh) < uint32(eF) {
		goto dX
	}
	bi = bh
dY:
	eG = 4
	Fn3040(m, x+bh, eE, kH, bi, eG, eG)
	a = m.M
	kI = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if kI != 1 {
		goto dZ
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	kK = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Fn257(m, kJ, kK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	kz = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if kz != 1 {
		eI = O
		eJ = bg
		goto U
	}
	kA = *(*int32)(unsafe.Add(a, uint32(b)+120))
	sk = *(*int64)(unsafe.Add(a, uint32(l3)+160))
	kB = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = kB
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = kA
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = sk
	kC = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = kC + 44
	Fn333(m, b+112, b+64, l3)
	a = m.M
	kD = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if kD != 1 {
		goto dW
	}
	sl = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = sl
	sm = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = sm
	sn = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = sn
	so = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = so
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Fn367(m, b+400)
	a = m.M
	goto a1
W:
	*(*int32)(unsafe.Add(a, uint32(bj+O<<2))) = kE
	eH = O + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eH
	Fn367(m, b+400)
	a = m.M
	eI = eH
	eJ = bj
	goto U
d0:
	kM = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bj = kM
	goto W
dX:
	bi = eF
	goto dY
dZ:
	kL = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(aw))) = bi
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = kL
	m.G0 = x + 16
	goto d0
E:
	if 1073741823 < bu {
		goto X
	}
	e7 = bu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e7
	if e7 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
X:
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k8
	sD = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = sD
	k9 = m.G1
	Fn411(m, b+360)
	a = m.M
	Fn368(m, b+112, b+80, k9+500456)
	a = m.M
	la = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if la == 0 {
		goto c
	}
	sE = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = sE
	sF = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = sF
	sG = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = sG
	sH = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = sH
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
d1:
	k7 = *(*int32)(unsafe.Add(a, uint32(c)))
	bu = k7
	goto E
Y:
	e2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < e2 {
		goto Z
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = e3
	if e3 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Z:
	e4 = bo + 1
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(bm) < uint32(e5) {
		goto d2
	}
	e6 = e5
d3:
	if uint32(e4) < uint32(e6) {
		bo = e4
		bp = bp + 4
		bq = e0
		P = e1
		goto aT
	}
	goto d1
d4:
	kY = *(*int32)(unsafe.Add(a, uint32(b)+116))
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if P != kZ {
		bt = bq
		goto aa
	}
	ax = b + 96
	k0 = m.G0
	y = k0 - 16
	m.G0 = y
	br = 4
	eW = *(*int32)(unsafe.Add(a, uint32(ax)))
	k1 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	eX = eW << 1
	if uint32(br) < uint32(eX) {
		goto d5
	}
	bs = br
d6:
	eY = 4
	Fn3040(m, y+br, eW, k1, bs, eY, eY)
	a = m.M
	k2 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if k2 != 1 {
		goto d7
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	k4 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	Fn257(m, k3, k4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	kT = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if kT != 1 {
		e0 = bq
		e1 = P
		goto Y
	}
	kU = *(*int32)(unsafe.Add(a, uint32(b)+120))
	sy = *(*int64)(unsafe.Add(a, uint32(l3)+160))
	kV = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = kV
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = kU
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = sy
	kW = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = kW + 44
	Fn333(m, b+112, b+64, l3)
	a = m.M
	kX = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if kX != 1 {
		goto d4
	}
	sz = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = sz
	sA = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = sA
	sB = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = sB
	sC = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = sC
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Fn367(m, b+400)
	a = m.M
	goto aW
aa:
	*(*int32)(unsafe.Add(a, uint32(bt+P<<2))) = kY
	eZ = P + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eZ
	Fn367(m, b+400)
	a = m.M
	e0 = bt
	e1 = eZ
	goto Y
d8:
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bt = k6
	goto aa
d5:
	bs = eX
	goto d6
d7:
	k5 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bs
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = k5
	m.G0 = y + 16
	goto d8
d2:
	e6 = bm
	goto d3
aQ:
	z = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ay = b + 120
	bw = 0
	Q = bv
	bx = 4
d9:
	Fn297(m, b+112, z)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if e9 == 2 {
		goto ea
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+116))
	sQ = *(*int64)(unsafe.Add(a, uint32(ay)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = sQ
	sR = *(*int64)(unsafe.Add(a, uint32(ay)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = sR
	sS = *(*int64)(unsafe.Add(a, uint32(ay)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = sS
	sT = *(*int64)(unsafe.Add(a, uint32(ay)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = sT
	if e9&1 == 0 {
		goto eb
	}
	sU = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = sU
	sV = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = sV
	sW = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = sW
	sX = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = sX
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
p:
	fe = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fe {
		goto j
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ff
	if ff != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto j
ab:
	fm = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fm {
		goto ac
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fn
	if fn != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ac:
	bw = bw + 1
	Q = fk
	bx = fl
	goto d9
ec:
	lm = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ln = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Q != ln {
		bA = bx
		goto ad
	}
	az = b + 52
	lo = m.G0
	B = lo - 16
	m.G0 = B
	by = 4
	fg = *(*int32)(unsafe.Add(a, uint32(az)))
	lp = *(*int32)(unsafe.Add(a, uint32(az)+4))
	fh = fg << 1
	if uint32(by) < uint32(fh) {
		goto ed
	}
	bz = by
ee:
	fi = 4
	Fn3040(m, B+by, fg, lp, bz, fi, fi)
	a = m.M
	lq = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if lq != 1 {
		goto ef
	}
	lr = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ls = *(*int32)(unsafe.Add(a, uint32(B)+12))
	Fn257(m, lr, ls)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	Fn414(m, b+112, b+400, bw)
	a = m.M
	lg = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if lg != 1 {
		goto eg
	}
	s2 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = s2
	s3 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = s3
	s4 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = s4
	s5 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s5
eh:
	fc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fc {
		goto p
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fd
	if fd != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto p
ea:
	fa = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fa {
		goto ae
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fb
	if fb != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ae:
	ld = m.G1
	Fn368(m, b+112, b+52, ld+500440)
	a = m.M
	le = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if le == 1 {
		sY = *(*int64)(unsafe.Add(a, uint32(b)+144))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = sY
		sZ = *(*int64)(unsafe.Add(a, uint32(b)+136))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = sZ
		s0 = *(*int64)(unsafe.Add(a, uint32(b)+128))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = s0
		s1 = *(*int64)(unsafe.Add(a, uint32(b)+120))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s1
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		Fn411(m, b+400)
		a = m.M
		goto a
	}
	lf = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn411(m, b+400)
	a = m.M
	d = lf
	goto b
eg:
	lh = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if lh != 1 {
		fk = Q
		fl = bx
		goto ab
	}
	li = *(*int32)(unsafe.Add(a, uint32(b)+120))
	s6 = *(*int64)(unsafe.Add(a, uint32(l3)+160))
	lj = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = lj
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = li
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s6
	lk = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lk + 44
	Fn333(m, b+112, b+80, l3)
	a = m.M
	ll = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ll != 1 {
		goto ec
	}
	s7 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = s7
	s8 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = s8
	s9 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = s9
	ta = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ta
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Fn367(m, b+96)
	a = m.M
	goto eh
ad:
	*(*int32)(unsafe.Add(a, uint32(bA+Q<<2))) = lm
	fj = Q + 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fj
	Fn367(m, b+96)
	a = m.M
	fk = fj
	fl = bA
	goto ab
ei:
	lu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bA = lu
	goto ad
ed:
	bz = fh
	goto ee
ef:
	lt = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(az))) = bz
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = lt
	m.G0 = B + 16
	goto ei
aN:
	C = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aA = b + 120
	bB = 0
	R = fp
	bC = cw
ej:
	Fn297(m, b+112, C)
	a = m.M
	fr = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fr == 2 {
		goto ek
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+116))
	tn = *(*int64)(unsafe.Add(a, uint32(aA)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = tn
	to = *(*int64)(unsafe.Add(a, uint32(aA)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = to
	tp = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = tp
	tq = *(*int64)(unsafe.Add(a, uint32(aA)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = tq
	if fr&1 == 0 {
		goto el
	}
	tr = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = tr
	ts = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ts
	tt = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = tt
	tu = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = tu
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
q:
	fw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fw {
		goto h
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fx
	if fx != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto h
af:
	fE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fE {
		goto ag
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fF
	if fF != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ag:
	bB = bB + 1
	R = fC
	bC = fD
	goto ej
em:
	lF = *(*int32)(unsafe.Add(a, uint32(b)+116))
	lG = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if R != lG {
		bF = bC
		goto ah
	}
	aB = b + 80
	lH = m.G0
	E = lH - 16
	m.G0 = E
	bD = 4
	fy = *(*int32)(unsafe.Add(a, uint32(aB)))
	lI = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	fz = fy << 1
	if uint32(bD) < uint32(fz) {
		goto en
	}
	bE = bD
eo:
	fA = 4
	Fn3040(m, E+bD, fy, lI, bE, fA, fA)
	a = m.M
	lJ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if lJ != 1 {
		goto ep
	}
	lK = *(*int32)(unsafe.Add(a, uint32(E)+8))
	lL = *(*int32)(unsafe.Add(a, uint32(E)+12))
	Fn257(m, lK, lL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
el:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	Fn414(m, b+112, b+400, bB)
	a = m.M
	lz = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if lz != 1 {
		goto eq
	}
	tA = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = tA
	tB = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = tB
	tC = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = tC
	tD = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = tD
er:
	fu = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fu {
		goto q
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fv
	if fv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto q
ek:
	fs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fs {
		goto ai
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ft
	if ft != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ai:
	lw = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lw
	tv = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = tv
	lx = m.G1
	Fn411(m, b+400)
	a = m.M
	Fn368(m, b+112, b+64, lx+500424)
	a = m.M
	ly = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ly != 1 {
		goto c
	}
	tw = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = tw
	tx = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = tx
	ty = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ty
	tz = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = tz
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
eq:
	lA = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if lA != 1 {
		fC = R
		fD = bC
		goto af
	}
	lB = *(*int32)(unsafe.Add(a, uint32(b)+120))
	tE = *(*int64)(unsafe.Add(a, uint32(l3)+160))
	lC = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = lC
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = lB
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = tE
	lD = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lD + 44
	Fn333(m, b+112, b+92, l3)
	a = m.M
	lE = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if lE != 1 {
		goto em
	}
	tF = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = tF
	tG = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = tG
	tH = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = tH
	tI = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = tI
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Fn367(m, b+96)
	a = m.M
	goto er
ah:
	*(*int32)(unsafe.Add(a, uint32(bF+R<<2))) = lF
	fB = R + 1
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fB
	Fn367(m, b+96)
	a = m.M
	fC = fB
	fD = bF
	goto af
es:
	lN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bF = lN
	goto ah
en:
	bE = fz
	goto eo
ep:
	lM = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(aB))) = bE
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = lM
	m.G0 = E + 16
	goto es
w:
	if 1073741823 < bN {
		goto aj
	}
	fZ = bN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fZ
	if fZ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aj:
	l8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l8
	tW = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = tW
	l9 = m.G1
	Fn411(m, b+360)
	a = m.M
	Fn368(m, b+112, b+80, l9+500376)
	a = m.M
	ma = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ma == 0 {
		goto c
	}
	tX = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = tX
	tY = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = tY
	tZ = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = tZ
	t0 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
et:
	l7 = *(*int32)(unsafe.Add(a, uint32(c)))
	bN = l7
	goto w
ak:
	fW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fW {
		goto al
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fX
	if fX != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
al:
	fY = bH + 1
	if fJ != fY {
		bH = fY
		bI = bI + 4
		S = fU
		bJ = fV
		goto aI
	}
	goto et
eu:
	lU = *(*int32)(unsafe.Add(a, uint32(b)+116))
	lV = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if S != lV {
		bM = bJ
		goto am
	}
	aC = b + 96
	lW = m.G0
	F = lW - 16
	m.G0 = F
	bK = 4
	fQ = *(*int32)(unsafe.Add(a, uint32(aC)))
	lX = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	fR = fQ << 1
	if uint32(bK) < uint32(fR) {
		goto ev
	}
	bL = bK
ew:
	fS = 4
	Fn3040(m, F+bK, fQ, lX, bL, fS, fS)
	a = m.M
	lY = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if lY != 1 {
		goto ex
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	l4 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	Fn257(m, lZ, l4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	lP = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if lP != 1 {
		fU = S
		fV = bJ
		goto ak
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	tR = *(*int64)(unsafe.Add(a, uint32(l3)+160))
	lR = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = lR
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = lQ
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = tR
	lS = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = lS + 44
	Fn333(m, b+112, b+64, l3)
	a = m.M
	lT = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if lT != 1 {
		goto eu
	}
	tS = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = tS
	tT = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = tT
	tU = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = tU
	tV = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = tV
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Fn367(m, b+400)
	a = m.M
	goto aL
am:
	*(*int32)(unsafe.Add(a, uint32(bM+S<<2))) = lU
	fT = S + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fT
	Fn367(m, b+400)
	a = m.M
	fU = fT
	fV = bM
	goto ak
ey:
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bM = l6
	goto am
ev:
	bL = fR
	goto ew
ex:
	l5 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(aC))) = bL
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = l5
	m.G0 = F + 16
	goto ey
s:
	if 1073741823 < bX {
		goto an
	}
	gj = bX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gj
	if gj != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
an:
	ms = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ms
	ua = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ua
	mt = m.G1
	Fn411(m, b+360)
	a = m.M
	Fn368(m, b+112, b+80, mt+500360)
	a = m.M
	mu = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if mu == 0 {
		goto c
	}
	ub = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ub
	uc = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = uc
	ud = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ud
	ue = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ue
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
ez:
	mr = *(*int32)(unsafe.Add(a, uint32(c)))
	bX = mr
	goto s
ao:
	ge = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ge {
		goto ap
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gf
	if gf != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ap:
	gg = bR + 1
	gh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(bP) < uint32(gh) {
		goto eA
	}
	gi = gh
eB:
	if uint32(gg) < uint32(gi) {
		bR = gg
		bS = bS + 4
		bT = gc
		T = gd
		goto aD
	}
	goto ez
eC:
	mi = *(*int32)(unsafe.Add(a, uint32(b)+116))
	mj = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if T != mj {
		bW = bT
		goto aq
	}
	aD = b + 96
	mk = m.G0
	G = mk - 16
	m.G0 = G
	bU = 4
	f8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	ml = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	f9 = f8 << 1
	if uint32(bU) < uint32(f9) {
		goto eD
	}
	bV = bU
eE:
	ga = 4
	Fn3040(m, G+bU, f8, ml, bV, ga, ga)
	a = m.M
	mm = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if mm != 1 {
		goto eF
	}
	mn = *(*int32)(unsafe.Add(a, uint32(G)+8))
	mo = *(*int32)(unsafe.Add(a, uint32(G)+12))
	Fn257(m, mn, mo)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	md = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if md != 1 {
		gc = bT
		gd = T
		goto ao
	}
	me = *(*int32)(unsafe.Add(a, uint32(b)+120))
	t5 = *(*int64)(unsafe.Add(a, uint32(l3)+160))
	mf = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(l3)+164)) = mf
	*(*int32)(unsafe.Add(a, uint32(l3)+160)) = me
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = t5
	mg = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = mg + 44
	Fn333(m, b+112, b+64, l3)
	a = m.M
	mh = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if mh != 1 {
		goto eC
	}
	t6 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = t6
	t7 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = t7
	t8 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = t8
	t9 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t9
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Fn367(m, b+400)
	a = m.M
	goto aG
aq:
	*(*int32)(unsafe.Add(a, uint32(bW+T<<2))) = mi
	gb = T + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gb
	Fn367(m, b+400)
	a = m.M
	gc = bW
	gd = gb
	goto ao
eG:
	mq = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bW = mq
	goto aq
eD:
	bV = f9
	goto eE
eF:
	mp = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(aD))) = bV
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = mp
	m.G0 = G + 16
	goto eG
eA:
	gi = bP
	goto eB
}
func Fn858(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g7, b, d, g8, g9, d6, O, d7, bl, ha, d8, hb, bm, hc, hd, he int32
	var d9, e, k, ea, eb, hf, hg, hh, bn, hi, ec, hj, ed, f, l, ee int32
	var ef, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, eg, P, eh int32
	var bo, hw, ei, hx, bp, hy, hz, hA, ej, g, n, ek, el, em, hB, hC int32
	var hD, bq, hE, en, hF, eo, h, o, ep, eq, er, hG, hH, hI, hJ, hK int32
	var hL, hM, hN, hO, hP, hQ, hR, es, Q, et, br, hS, hT, bs, hU, hV int32
	var hW, eu, i, p, r, ev, hX, hY, hZ, bt, h0, h1, ew, j, q, s int32
	var ex, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ey, R, ez int32
	var bu, ie, eA, ig, bv, ih, ii, ij, ik, il, bw, im, in, io, ip, iq int32
	var ir, is, it, iu, iv, iw, ix, iy, eB, S, eC, bx, iz, eD, iA, by int32
	var iB, iC, iD, iE, iF, bz, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP int32
	var iQ, iR, iS, eE, T, eF, bA, iT, iU, bB, iV, iW, iX, iY, iZ, i0 int32
	var i1, i2, i3, bC, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd, eG, U int32
	var eH, bD, je, eI, jf, bE, jg, jh, ji, eJ, jj, jk, jl, bF, bG, jm int32
	var jn, jo, jp, jq, jr, js, jt, ju, jv, jw, jx, jy, eK, V, eL, bH int32
	var jz, jA, bI, jB, jC, jD, jE, jF, jG, jH, jI, jJ, bJ, jK, jL, jM int32
	var jN, jO, jP, jQ, jR, jS, jT, eM, W, eN, bK, jU, jV, bL, jW, jX int32
	var jY, jZ, j0, j1, j2, j3, j4, bM, j5, j6, j7, j8, j9, ka, kb, kc int32
	var kd, ke, eO, X, eP, bN, kf, eQ, kg, bO, kh, ki, kj, kk, kl, bP int32
	var km, kn, ko, kp, kq, kr, ks, kt, ku, kv, eR, Y, eS, bQ, kw, kx int32
	var bR, ky, kz, kA, kB, kC, kD, kE, kF, kG, bS, kH, kI, kJ, kK, kL int32
	var kM, kN, kO, kP, kQ, eT, Z, eU, bT, kR, kS, bU, kT, kU, kV, kW int32
	var kX, kY, kZ, k0, k1, bV, k2, k3, k4, k5, k6, k7, k8, k9, la, lb int32
	var eV, aa, eW, bW, lc, ld, bX, le, lf, lg, lh, li, lj, lk, ll, lm int32
	var bY, ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, eX, ab, eY, bZ, lx int32
	var eZ, ly, b0, lz, lA, lB, lC, lD, b1, lE, lF, lG, lH, lI, lJ, lK int32
	var lL, lM, lN, e0, ac, e1, b2, lO, e2, lP, b3, lQ, lR, lS, lT, lU int32
	var b4, lV, lW, lX, lY, lZ, l2, l3, l4, l5, l6, e3, ad, e4, b5, l7 int32
	var e5, l8, b6, l9, ma, mb, mc, md, b7, me, mf, mg, mh, mi, mj, mk int32
	var ml, mm, mn, e6, ae, e7, b8, mo, e8, mp, b9, mq, mr, ms, mt, mu int32
	var ca, mv, mw, mx, my, mz, mA, mB, mC, mD, mE, e9, af, fa, cb, mF int32
	var fb, mG, cc, mH, mI, mJ, mK, mL, cd, mM, mN, mO, mP, mQ, mR, mS int32
	var mT, mU, mV, fc, ag, fd, ce, mW, fe, mX, cf, mY, mZ, m0, m1, m2 int32
	var cg, m3, m4, m5, m6, m7, m8, m9, na, nb, nc, nd, ne, nf, ff, ah int32
	var fg, ch, ng, fh, nh, ci, ni, nj, nk, nl, nm, cj, nn, no, np, nq int32
	var nr, ns, nt, nu, nv, nw, nx, ny, nz, fi, ai, fj, ck, nA, fk, nB int32
	var cl, nC, nD, nE, nF, nG, cm, nH, nI, nJ, nK, nL, nM, nN, nO, nP int32
	var nQ, nR, nS, nT, fl, aj, fm, cn, nU, fn, nV, co, nW, nX, nY, nZ int32
	var n0, cp, n1, n2, n3, n4, n5, n6, n7, n8, n9, oa, ob, oc, od, fo int32
	var ak, fp, cq, oe, fq, of, cr, og, oh, oi, oj, ok, cs, ol, om, on int32
	var oo, op, oq, or, os, ot, ou, ov, ow, ox, fr, al, fs, ct, oy, ft int32
	var oz, cu, oA, oB, oC, cv, am, cw, v, fu, fv, oD, oE, oF, cx, oG int32
	var an, fw, oH, ao, cy, w, fx, fy, oI, oJ, oK, oL, oM, oN, oO, oP int32
	var oQ, oR, oS, oT, fz, ap, fA, cz, oU, fB, oV, cA, oW, oX, oY, cB int32
	var aq, cC, x, fC, oZ, o0, o1, cD, o2, ar, fD, o3, as, cE, y, fE int32
	var o4, o5, o6, o7, o8, o9, pa, pb, pc, pd, pe, pf, fF, at, fG, cF int32
	var pg, fH, ph, cG, pi, pj, pk, cH, au, cI, z, fI, pl, pm, pn, cJ int32
	var po, av, fJ, pp, aw, cK, A, fK, pq, pr, ps, pt, pu, pv, pw, px int32
	var py, pz, pA, pB, fL, ax, fM, cL, pC, fN, pD, cM, pE, pF, pG, cN int32
	var ay, cO, B, fO, pH, pI, pJ, cP, pK, az, fP, pL, aA, cQ, C, fQ int32
	var pM, pN, pO, pP, pQ, pR, pS, pT, pU, pV, pW, pX, fR, aB, fS, cR int32
	var pY, fT, pZ, cS, p0, p1, p2, fU, aC, aD, t, fV, fW, p3, p4, p5 int32
	var cT, p6, cU, fX, p7, aE, aF, u, fY, fZ, p8, p9, qa, qb, qc, qd int32
	var qe, qf, qg, qh, qi, qj, f0, aG, f1, cV, qk, f2, ql, cW, qm, qn int32
	var qo, f3, aH, aI, D, qp, qq, qr, cX, qs, cY, qt, aJ, aK, E, qu int32
	var qv, qw, qx, qy, qz, qA, qB, qC, qD, qE, qF, f4, aL, f5, cZ, qG int32
	var qH, c0, qI, qJ, qK, qL, qM, qN, qO, qP, qQ, c1, qR, qS, qT, qU int32
	var qV, qW, qX, qY, qZ, q0, f6, aM, f7, c2, q1, q2, c3, q3, q4, q5 int32
	var q6, q7, q8, q9, ra, rb, c4, rc, rd, re, rf, rg, rh, ri, rj, rk int32
	var rl, f8, aN, f9, c5, rm, rn, c6, ro, rp, rq, rr, rs, rt, ru, rv int32
	var rw, c7, rx, ry, rz, rA, rB, rC, rD, rE, rF, rG, ga, aO, gb, c8 int32
	var rH, rI, c9, rJ, rK, rL, rM, rN, rO, rP, rQ, rR, da, rS, rT, rU int32
	var rV, rW, rX, rY, rZ, r0, r1, gc, aP, gd, db, r2, ge, r3, dc, r4 int32
	var r5, r6, r7, r8, dd, r9, sa, sb, sc, sd, se, sf, sg, sh, si, sj int32
	var sk, sl, gf, aQ, gg, de, sm, gh, sn, df, so, sp, sq, sr, ss, dg int32
	var st, su, sv, sw, sx, sy, sz, sA, sB, sC, sD, sE, sF, gi, aR, gj int32
	var dh, sG, sH, di, sI, sJ, sK, sL, sM, dj, sN, sO, sP, sQ, sR, sS int32
	var sT, sU, sV, sW, sX, sY, sZ, gk, aS, gl, dk, s0, gm, s1, dl, s2 int32
	var s3, s4, gn, s5, s6, s7, dm, dn, s8, s9, ta, tb, tc, td, te, tf int32
	var tg, th, ti, tj, tk, gp, aT, gq, do, tl, gr, tm, dp, tn, to, tp int32
	var tq, tr, dq, ts, tt, tu, tv, tw, tx, ty, tz, tA, tB, tC, tD, tE int32
	var gs, aU, gt, dr, tF, gu, tG, ds, tH, tI, tJ, tK, tL, dt, tM, tN int32
	var tO, tP, tQ, tR, tS, tT, tU, tV, tW, tX, tY, gv, aV, gw, du, tZ int32
	var gx, t0, dv, t1, t2, t3, gy, aW, aX, F, t4, t5, t6, dw, t7, gz int32
	var dx, gA, t8, aY, aZ, G, t9, ua, ub, uc, ud, ue, uf, ug, uh, ui int32
	var uj, uk, gB, a0, gC, dy, ul, gD, um, dz, un, uo, up, gE, a1, a2 int32
	var H, dA, uq, ur, us, dB, ut, dC, gF, uu, a3, a4, I, dD, uv, uw int32
	var ux, uy, uz, uA, uB, uC, uD, uE, uF, uG, gG, a5, gH, dE, uH, gI int32
	var uI, dF, uJ, uK, uL, gJ, uM, uN, uO, dG, dH, uP, uQ, uR, uS, uT int32
	var uU, uV, uW, uX, uY, uZ, u0, u1, gK, a6, gL, dI, u2, u3, dJ, u4 int32
	var u5, u6, u7, u8, u9, va, vb, vc, dK, vd, ve, vf, vg, vh, vi, vj int32
	var vk, vl, vm, gM, a7, gN, dL, vn, gO, vo, dM, vp, vq, vr, vs, vt int32
	var dN, vu, vv, vw, vx, vy, vz, vA, vB, vC, vD, vE, vF, vG, gP, a8 int32
	var gQ, dO, vH, gR, vI, dP, vJ, vK, vL, vM, vN, dQ, vO, vP, vQ, vR int32
	var vS, vT, vU, vV, vW, vX, vY, vZ, v0, gS, a9, gT, dR, v1, gU, v2 int32
	var dS, v3, v4, v5, gV, ba, bb, J, v6, v7, v8, dT, v9, gW, dU, wa int32
	var bc, bd, K, wb, wc, wd, we, wf, wg, wh, wi, wj, wk, wl, wm, gX int32
	var be, gY, dV, wn, wo, dW, wp, wq, wr, ws, wt, wu, wv, ww, wx, dX int32
	var wy, wz, wA, wB, wC, wD, wE, wF, wG, wH, gZ, bf, g0, dY, wI, g1 int32
	var wJ, dZ, wK, wL, wM, g2, wN, wO, wP, d0, d1, wQ, wR, wS, wT, wU int32
	var wV, wW, wX, wY, wZ, w0, w1, w2, g3, bg, g4, d2, w3, g5, w4, d3 int32
	var w5, w6, w7, g6, bh, bi, L, w8, w9, xa, d4, xb, d5, xc, bj, bk int32
	var N, xd, xe, xf, xg, xh, xi, xj, xk, xl, xm, xn, c int32
	var xo, xp, xq, xr, xs, xt, xu, xv, xw, xx, xy, xz, xA, xB, xC, xD int64
	var xE, xF, xG, xH, xI, xJ, xK, xL, xM, xN, xO, xP, xQ, xR, xS, xT int64
	var xU, xV, xW, xX, xY int64
	g7 = m.G0
	b = g7 - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch g8 {
	default:
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	case 4:
		goto x
	case 5:
		goto y
	case 6:
		goto z
	case 7:
		goto A
	case 8:
		goto B
	case 9:
		goto C
	case 10:
		goto D
	case 11:
		goto E
	case 12:
		goto F
	case 13:
		goto G
	case 14:
		goto H
	case 15:
		goto I
	case 16:
		goto J
	case 17:
		goto K
	case 18:
		goto L
	case 19:
		goto M
	case 20:
		goto N
	case 21:
		goto O
	case 22:
		goto P
	case 23:
		goto Q
	case 24:
		goto R
	case 25:
		goto S
	case 26:
		goto T
	case 27:
		goto U
	case 28:
		goto V
	case 29:
		goto W
	case 30:
		goto X
	case 31:
		goto Y
	case 32:
		goto Z
	case 33:
		goto aa
	case 34:
		goto ab
	case 35:
		goto ac
	case 36:
		goto ad
	case 37:
		goto ae
	case 38:
		goto af
	case 39:
		goto ag
	case 40:
		goto ah
	case 41:
		goto ai
	case 42:
		goto aj
	case 43:
		goto ak
	case 44:
		goto al
	case 45:
		goto am
	case 46:
		goto an
	case 47:
		goto ao
	case 48:
		goto ap
	}
	g9 = m.G1
	d6 = 1
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	d7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(d7)+12))
	ha = m.T0[bl].(func(*base.Module, int32, int32, int32) int32)(m, O, g9+63003, 8)
	a = m.M
	if ha != 0 {
		c = d6
		goto a
	}
	d8 = d + 12
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if hb&128 != 0 {
		goto aq
	}
	bm = 1
	hc = m.G1
	hd = m.T0[bl].(func(*base.Module, int32, int32, int32) int32)(m, O, hc+75301, bm)
	a = m.M
	if hd != 0 {
		c = bm
		goto a
	}
	he = m.G0
	d9 = 80
	e = he - d9
	m.G0 = e
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = k + 515436
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = k + 515316
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = k + 517876
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = k + 516084
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = k + 515740
	ea = k + 515348
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ea
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ea
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k + 515332
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = d8
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = d + 48
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = d + 50
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = d + 44
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = d + 40
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = d + 24
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d + 36
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = d + 49
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = e + 76
	eb = 8
	hf = Fn947(m, l1, k+65697, 23, k+517892, eb, e+12, eb)
	a = m.M
	m.G0 = e + d9
	if hf == 0 {
		goto b
	}
	c = bm
a:
	m.G0 = b + 48
	return c
ap:
	w2 = m.G1
	g3 = 1
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	g4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(g4)+12))
	w3 = m.T0[d2].(func(*base.Module, int32, int32, int32) int32)(m, bg, w2+42304, 10)
	a = m.M
	if w3 != 0 {
		c = g3
		goto a
	}
	g5 = d + 12
	w4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if w4&128 != 0 {
		goto ar
	}
	d3 = 1
	w5 = m.G1
	w6 = m.T0[d2].(func(*base.Module, int32, int32, int32) int32)(m, bg, w5+75301, d3)
	a = m.M
	if w6 != 0 {
		c = d3
		goto a
	}
	w7 = m.G0
	g6 = 16
	bh = w7 - g6
	m.G0 = bh
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = d + 24
	bi = m.G2
	L = m.G1
	w8 = Fn900(m, l1, L+63804, 20, L+51596, 5, d+36, bi+89, L+63824, 11, g5, bi+108, L+63094, 6, d+40, bi+91, L+480022, 4, bh+12, bi+94)
	a = m.M
	m.G0 = bh + g6
	if w8 != 0 {
		c = d3
		goto a
	}
c:
	xj = m.G1
	xk = *(*int32)(unsafe.Add(a, uint32(l1)))
	xl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	xm = *(*int32)(unsafe.Add(a, uint32(xl)+12))
	xn = m.T0[xm].(func(*base.Module, int32, int32, int32) int32)(m, xk, xj+209296, 1)
	a = m.M
	c = xn
	goto a
ao:
	wH = m.G1
	gZ = 1
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	g0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(g0)+12))
	wI = m.T0[dY].(func(*base.Module, int32, int32, int32) int32)(m, bf, wH+67386, 9)
	a = m.M
	if wI != 0 {
		c = gZ
		goto a
	}
	g1 = d + 16
	wJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if wJ&128 != 0 {
		goto as
	}
	dZ = 1
	wK = m.G1
	wL = m.T0[dY].(func(*base.Module, int32, int32, int32) int32)(m, bf, wK+75301, dZ)
	a = m.M
	if wL != 0 {
		c = dZ
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g1
	wM = m.G2
	g2 = m.G1
	wN = Fn865(m, l1, g2+63100, 19, g2+62883, 10, b+28, wM+87)
	a = m.M
	if wN != 0 {
		c = dZ
		goto a
	}
at:
	wX = m.G1
	wY = *(*int32)(unsafe.Add(a, uint32(l1)))
	wZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w0 = *(*int32)(unsafe.Add(a, uint32(wZ)+12))
	w1 = m.T0[w0].(func(*base.Module, int32, int32, int32) int32)(m, wY, wX+209296, 1)
	a = m.M
	c = w1
	goto a
an:
	wm = m.G1
	gX = 1
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	gY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(gY)+12))
	wn = m.T0[dV].(func(*base.Module, int32, int32, int32) int32)(m, be, wm+67379, 7)
	a = m.M
	if wn != 0 {
		c = gX
		goto a
	}
	wo = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if wo&128 != 0 {
		goto au
	}
	dW = 1
	wp = m.G1
	wq = m.T0[dV].(func(*base.Module, int32, int32, int32) int32)(m, be, wp+75301, dW)
	a = m.M
	if wq != 0 {
		c = dW
		goto a
	}
	wr = m.G1
	ws = *(*int32)(unsafe.Add(a, uint32(l1)))
	wt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	wu = *(*int32)(unsafe.Add(a, uint32(wt)+12))
	wv = m.T0[wu].(func(*base.Module, int32, int32, int32) int32)(m, ws, wr+63381, 17)
	a = m.M
	if wv != 0 {
		c = dW
		goto a
	}
av:
	wC = m.G1
	wD = *(*int32)(unsafe.Add(a, uint32(l1)))
	wE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	wF = *(*int32)(unsafe.Add(a, uint32(wE)+12))
	wG = m.T0[wF].(func(*base.Module, int32, int32, int32) int32)(m, wD, wC+209296, 1)
	a = m.M
	c = wG
	goto a
am:
	v0 = m.G1
	gS = 1
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	gT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(gT)+12))
	v1 = m.T0[dR].(func(*base.Module, int32, int32, int32) int32)(m, a9, v0+40343, 5)
	a = m.M
	if v1 != 0 {
		c = gS
		goto a
	}
	gU = d + 12
	v2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if v2&128 != 0 {
		goto aw
	}
	dS = 1
	v3 = m.G1
	v4 = m.T0[dR].(func(*base.Module, int32, int32, int32) int32)(m, a9, v3+75301, dS)
	a = m.M
	if v4 != 0 {
		c = dS
		goto a
	}
	v5 = m.G0
	gV = 16
	ba = v5 - gV
	m.G0 = ba
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = d + 32
	bb = m.G2
	J = m.G1
	v6 = Fn900(m, l1, J+64223, 15, J+63824, 11, d+20, bb+108, J+56936, 19, gU, bb+109, J+63094, 6, d+44, bb+91, J+480022, 4, ba+12, bb+94)
	a = m.M
	m.G0 = ba + gV
	if v6 != 0 {
		c = dS
		goto a
	}
ax:
	wh = m.G1
	wi = *(*int32)(unsafe.Add(a, uint32(l1)))
	wj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	wk = *(*int32)(unsafe.Add(a, uint32(wj)+12))
	wl = m.T0[wk].(func(*base.Module, int32, int32, int32) int32)(m, wi, wh+209296, 1)
	a = m.M
	c = wl
	goto a
al:
	vG = m.G1
	gP = 1
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	gQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(gQ)+12))
	vH = m.T0[dO].(func(*base.Module, int32, int32, int32) int32)(m, a8, vG+67370, 9)
	a = m.M
	if vH != 0 {
		c = gP
		goto a
	}
	gR = d + 12
	vI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if vI&128 != 0 {
		goto ay
	}
	dP = 1
	vJ = m.G1
	vK = m.T0[dO].(func(*base.Module, int32, int32, int32) int32)(m, a8, vJ+75301, dP)
	a = m.M
	if vK != 0 {
		c = dP
		goto a
	}
	vL = Fn892(m, gR, l1)
	a = m.M
	if vL != 0 {
		c = dP
		goto a
	}
az:
	vV = m.G1
	vW = *(*int32)(unsafe.Add(a, uint32(l1)))
	vX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	vY = *(*int32)(unsafe.Add(a, uint32(vX)+12))
	vZ = m.T0[vY].(func(*base.Module, int32, int32, int32) int32)(m, vW, vV+209296, 1)
	a = m.M
	c = vZ
	goto a
ak:
	vm = m.G1
	gM = 1
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	gN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(gN)+12))
	vn = m.T0[dL].(func(*base.Module, int32, int32, int32) int32)(m, a7, vm+43850, 4)
	a = m.M
	if vn != 0 {
		c = gM
		goto a
	}
	gO = d + 12
	vo = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if vo&128 != 0 {
		goto aA
	}
	dM = 1
	vp = m.G1
	vq = m.T0[dL].(func(*base.Module, int32, int32, int32) int32)(m, a7, vp+75301, dM)
	a = m.M
	if vq != 0 {
		c = dM
		goto a
	}
	vr = Fn891(m, gO, l1)
	a = m.M
	if vr != 0 {
		c = dM
		goto a
	}
aB:
	vB = m.G1
	vC = *(*int32)(unsafe.Add(a, uint32(l1)))
	vD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	vE = *(*int32)(unsafe.Add(a, uint32(vD)+12))
	vF = m.T0[vE].(func(*base.Module, int32, int32, int32) int32)(m, vC, vB+209296, 1)
	a = m.M
	c = vF
	goto a
aj:
	u1 = m.G1
	gK = 1
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	gL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(gL)+12))
	u2 = m.T0[dI].(func(*base.Module, int32, int32, int32) int32)(m, a6, u1+67362, 8)
	a = m.M
	if u2 != 0 {
		c = gK
		goto a
	}
	u3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if u3&128 != 0 {
		goto aC
	}
	dJ = 1
	u4 = m.G1
	u5 = m.T0[dI].(func(*base.Module, int32, int32, int32) int32)(m, a6, u4+75301, dJ)
	a = m.M
	if u5 != 0 {
		c = dJ
		goto a
	}
	u6 = m.G1
	u7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	u8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u9 = *(*int32)(unsafe.Add(a, uint32(u8)+12))
	va = m.T0[u9].(func(*base.Module, int32, int32, int32) int32)(m, u7, u6+63432, 18)
	a = m.M
	if va != 0 {
		c = dJ
		goto a
	}
aD:
	vh = m.G1
	vi = *(*int32)(unsafe.Add(a, uint32(l1)))
	vj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	vk = *(*int32)(unsafe.Add(a, uint32(vj)+12))
	vl = m.T0[vk].(func(*base.Module, int32, int32, int32) int32)(m, vi, vh+209296, 1)
	a = m.M
	c = vl
	goto a
ai:
	uG = m.G1
	gG = 1
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	gH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(gH)+12))
	uH = m.T0[dE].(func(*base.Module, int32, int32, int32) int32)(m, a5, uG+67347, 15)
	a = m.M
	if uH != 0 {
		c = gG
		goto a
	}
	gI = d + 12
	uI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if uI&128 != 0 {
		goto aE
	}
	dF = 1
	uJ = m.G1
	uK = m.T0[dE].(func(*base.Module, int32, int32, int32) int32)(m, a5, uJ+75301, dF)
	a = m.M
	if uK != 0 {
		c = dF
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gI
	uL = m.G2
	gJ = m.G1
	uM = Fn865(m, l1, gJ+63229, 25, gJ+62883, 10, b+28, uL+86)
	a = m.M
	if uM != 0 {
		c = dF
		goto a
	}
aF:
	uW = m.G1
	uX = *(*int32)(unsafe.Add(a, uint32(l1)))
	uY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	uZ = *(*int32)(unsafe.Add(a, uint32(uY)+12))
	u0 = m.T0[uZ].(func(*base.Module, int32, int32, int32) int32)(m, uX, uW+209296, 1)
	a = m.M
	c = u0
	goto a
ah:
	uk = m.G1
	gB = 1
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	gC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(gC)+12))
	ul = m.T0[dy].(func(*base.Module, int32, int32, int32) int32)(m, a0, uk+462037, 7)
	a = m.M
	if ul != 0 {
		c = gB
		goto a
	}
	gD = d + 12
	um = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if um&128 != 0 {
		goto aG
	}
	dz = 1
	un = m.G1
	uo = m.T0[dy].(func(*base.Module, int32, int32, int32) int32)(m, a0, un+75301, dz)
	a = m.M
	if uo != 0 {
		c = dz
		goto a
	}
	up = m.G0
	gE = 16
	a1 = up - gE
	m.G0 = a1
	a2 = m.G2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = gD
	dA = 12
	uq = Fn900(m, l1, H+63876, 17, H+63893, dA, d+24, a2+104, H+63905, dA, d+28, a2+105, H+63917, 11, d+32, a2+106, H+480022, 4, a1+dA, a2+94)
	a = m.M
	m.G0 = a1 + gE
	if uq != 0 {
		c = dz
		goto a
	}
aH:
	uB = m.G1
	uC = *(*int32)(unsafe.Add(a, uint32(l1)))
	uD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	uE = *(*int32)(unsafe.Add(a, uint32(uD)+12))
	uF = m.T0[uE].(func(*base.Module, int32, int32, int32) int32)(m, uC, uB+209296, 1)
	a = m.M
	c = uF
	goto a
ag:
	tY = m.G1
	gv = 1
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	gw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	du = *(*int32)(unsafe.Add(a, uint32(gw)+12))
	tZ = m.T0[du].(func(*base.Module, int32, int32, int32) int32)(m, aV, tY+67336, 11)
	a = m.M
	if tZ != 0 {
		c = gv
		goto a
	}
	gx = d + 12
	t0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if t0&128 != 0 {
		goto aI
	}
	dv = 1
	t1 = m.G1
	t2 = m.T0[du].(func(*base.Module, int32, int32, int32) int32)(m, aV, t1+75301, dv)
	a = m.M
	if t2 != 0 {
		c = dv
		goto a
	}
	t3 = m.G0
	gy = 16
	aW = t3 - gy
	m.G0 = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = d + 44
	aX = m.G2
	F = m.G1
	t4 = Fn900(m, l1, F+65383, 21, F+51601, 13, d+24, aX+100, F+64619, 6, d+28, aX+101, F+56196, 7, gx, aX+102, F+480022, 4, aW+12, aX+103)
	a = m.M
	m.G0 = aW + gy
	if t4 != 0 {
		c = dv
		goto a
	}
aJ:
	uf = m.G1
	ug = *(*int32)(unsafe.Add(a, uint32(l1)))
	uh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ui = *(*int32)(unsafe.Add(a, uint32(uh)+12))
	uj = m.T0[ui].(func(*base.Module, int32, int32, int32) int32)(m, ug, uf+209296, 1)
	a = m.M
	c = uj
	goto a
af:
	tE = m.G1
	gs = 1
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	gt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(gt)+12))
	tF = m.T0[dr].(func(*base.Module, int32, int32, int32) int32)(m, aU, tE+67331, 5)
	a = m.M
	if tF != 0 {
		c = gs
		goto a
	}
	gu = d + 12
	tG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if tG&128 != 0 {
		goto aK
	}
	ds = 1
	tH = m.G1
	tI = m.T0[dr].(func(*base.Module, int32, int32, int32) int32)(m, aU, tH+75301, ds)
	a = m.M
	if tI != 0 {
		c = ds
		goto a
	}
	tJ = Fn887(m, gu, l1)
	a = m.M
	if tJ != 0 {
		c = ds
		goto a
	}
aL:
	tT = m.G1
	tU = *(*int32)(unsafe.Add(a, uint32(l1)))
	tV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	tW = *(*int32)(unsafe.Add(a, uint32(tV)+12))
	tX = m.T0[tW].(func(*base.Module, int32, int32, int32) int32)(m, tU, tT+209296, 1)
	a = m.M
	c = tX
	goto a
ae:
	tk = m.G1
	gp = 1
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	gq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	do = *(*int32)(unsafe.Add(a, uint32(gq)+12))
	tl = m.T0[do].(func(*base.Module, int32, int32, int32) int32)(m, aT, tk+62435, 12)
	a = m.M
	if tl != 0 {
		c = gp
		goto a
	}
	gr = d + 12
	tm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if tm&128 != 0 {
		goto aM
	}
	dp = 1
	tn = m.G1
	to = m.T0[do].(func(*base.Module, int32, int32, int32) int32)(m, aT, tn+75301, dp)
	a = m.M
	if to != 0 {
		c = dp
		goto a
	}
	tp = Fn886(m, gr, l1)
	a = m.M
	if tp != 0 {
		c = dp
		goto a
	}
aN:
	tz = m.G1
	tA = *(*int32)(unsafe.Add(a, uint32(l1)))
	tB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	tC = *(*int32)(unsafe.Add(a, uint32(tB)+12))
	tD = m.T0[tC].(func(*base.Module, int32, int32, int32) int32)(m, tA, tz+209296, 1)
	a = m.M
	c = tD
	goto a
ad:
	sZ = m.G1
	gk = 1
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	gl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(gl)+12))
	s0 = m.T0[dk].(func(*base.Module, int32, int32, int32) int32)(m, aS, sZ+64979, 4)
	a = m.M
	if s0 != 0 {
		c = gk
		goto a
	}
	gm = d + 12
	s1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if s1&128 != 0 {
		goto aO
	}
	dl = 1
	s2 = m.G1
	s3 = m.T0[dk].(func(*base.Module, int32, int32, int32) int32)(m, aS, s2+75301, dl)
	a = m.M
	if s3 != 0 {
		c = dl
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gm
	s4 = m.G2
	gn = m.G1
	s5 = Fn865(m, l1, gn+63281, 14, gn+62883, 10, b+28, s4+85)
	a = m.M
	if s5 != 0 {
		c = dl
		goto a
	}
aP:
	tf = m.G1
	tg = *(*int32)(unsafe.Add(a, uint32(l1)))
	th = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ti = *(*int32)(unsafe.Add(a, uint32(th)+12))
	tj = m.T0[ti].(func(*base.Module, int32, int32, int32) int32)(m, tg, tf+209296, 1)
	a = m.M
	c = tj
	goto a
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d + 12
	sF = m.G1
	gi = 1
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	gj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(gj)+12))
	sG = m.T0[dh].(func(*base.Module, int32, int32, int32) int32)(m, aR, sF+67320, 11)
	a = m.M
	if sG != 0 {
		c = gi
		goto a
	}
	sH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if sH&128 != 0 {
		goto aQ
	}
	di = 1
	sI = m.G1
	sJ = m.T0[dh].(func(*base.Module, int32, int32, int32) int32)(m, aR, sI+75301, di)
	a = m.M
	if sJ != 0 {
		c = di
		goto a
	}
	sK = Fn885(m, b+44, l1)
	a = m.M
	if sK != 0 {
		c = di
		goto a
	}
aR:
	sU = m.G1
	sV = *(*int32)(unsafe.Add(a, uint32(l1)))
	sW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sX = *(*int32)(unsafe.Add(a, uint32(sW)+12))
	sY = m.T0[sX].(func(*base.Module, int32, int32, int32) int32)(m, sV, sU+209296, 1)
	a = m.M
	c = sY
	goto a
ab:
	sl = m.G1
	gf = 1
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	gg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	de = *(*int32)(unsafe.Add(a, uint32(gg)+12))
	sm = m.T0[de].(func(*base.Module, int32, int32, int32) int32)(m, aQ, sl+67312, 8)
	a = m.M
	if sm != 0 {
		c = gf
		goto a
	}
	gh = d + 9
	sn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if sn&128 != 0 {
		goto aS
	}
	df = 1
	so = m.G1
	sp = m.T0[de].(func(*base.Module, int32, int32, int32) int32)(m, aQ, so+75301, df)
	a = m.M
	if sp != 0 {
		c = df
		goto a
	}
	sq = Fn884(m, gh, l1)
	a = m.M
	if sq != 0 {
		c = df
		goto a
	}
aT:
	sA = m.G1
	sB = *(*int32)(unsafe.Add(a, uint32(l1)))
	sC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sD = *(*int32)(unsafe.Add(a, uint32(sC)+12))
	sE = m.T0[sD].(func(*base.Module, int32, int32, int32) int32)(m, sB, sA+209296, 1)
	a = m.M
	c = sE
	goto a
aa:
	r1 = m.G1
	gc = 1
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	gd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	db = *(*int32)(unsafe.Add(a, uint32(gd)+12))
	r2 = m.T0[db].(func(*base.Module, int32, int32, int32) int32)(m, aP, r1+326283, 6)
	a = m.M
	if r2 != 0 {
		c = gc
		goto a
	}
	ge = d + 12
	r3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if r3&128 != 0 {
		goto aU
	}
	dc = 1
	r4 = m.G1
	r5 = m.T0[db].(func(*base.Module, int32, int32, int32) int32)(m, aP, r4+75301, dc)
	a = m.M
	if r5 != 0 {
		c = dc
		goto a
	}
	r6 = Fn883(m, ge, l1)
	a = m.M
	if r6 != 0 {
		c = dc
		goto a
	}
aV:
	sg = m.G1
	sh = *(*int32)(unsafe.Add(a, uint32(l1)))
	si = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sj = *(*int32)(unsafe.Add(a, uint32(si)+12))
	sk = m.T0[sj].(func(*base.Module, int32, int32, int32) int32)(m, sh, sg+209296, 1)
	a = m.M
	c = sk
	goto a
Z:
	rG = m.G1
	ga = 1
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	gb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(gb)+12))
	rH = m.T0[c8].(func(*base.Module, int32, int32, int32) int32)(m, aO, rG+225616, 3)
	a = m.M
	if rH != 0 {
		c = ga
		goto a
	}
	rI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if rI&128 != 0 {
		goto aW
	}
	c9 = 1
	rJ = m.G1
	rK = m.T0[c8].(func(*base.Module, int32, int32, int32) int32)(m, aO, rJ+75301, c9)
	a = m.M
	if rK != 0 {
		c = c9
		goto a
	}
	rL = m.G1
	rM = *(*int32)(unsafe.Add(a, uint32(l1)))
	rN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	rO = *(*int32)(unsafe.Add(a, uint32(rN)+12))
	rP = m.T0[rO].(func(*base.Module, int32, int32, int32) int32)(m, rM, rL+63835, 13)
	a = m.M
	if rP != 0 {
		c = c9
		goto a
	}
aX:
	rW = m.G1
	rX = *(*int32)(unsafe.Add(a, uint32(l1)))
	rY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)+12))
	r0 = m.T0[rZ].(func(*base.Module, int32, int32, int32) int32)(m, rX, rW+209296, 1)
	a = m.M
	c = r0
	goto a
Y:
	rl = m.G1
	f8 = 1
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	f9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(f9)+12))
	rm = m.T0[c5].(func(*base.Module, int32, int32, int32) int32)(m, aN, rl+67308, 4)
	a = m.M
	if rm != 0 {
		c = f8
		goto a
	}
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if rn&128 != 0 {
		goto aY
	}
	c6 = 1
	ro = m.G1
	rp = m.T0[c5].(func(*base.Module, int32, int32, int32) int32)(m, aN, ro+75301, c6)
	a = m.M
	if rp != 0 {
		c = c6
		goto a
	}
	rq = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(l1)))
	rs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	rt = *(*int32)(unsafe.Add(a, uint32(rs)+12))
	ru = m.T0[rt].(func(*base.Module, int32, int32, int32) int32)(m, rr, rq+63309, 14)
	a = m.M
	if ru != 0 {
		c = c6
		goto a
	}
aZ:
	rB = m.G1
	rC = *(*int32)(unsafe.Add(a, uint32(l1)))
	rD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	rE = *(*int32)(unsafe.Add(a, uint32(rD)+12))
	rF = m.T0[rE].(func(*base.Module, int32, int32, int32) int32)(m, rC, rB+209296, 1)
	a = m.M
	c = rF
	goto a
X:
	q0 = m.G1
	f6 = 1
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	f7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(f7)+12))
	q1 = m.T0[c2].(func(*base.Module, int32, int32, int32) int32)(m, aM, q0+41782, 12)
	a = m.M
	if q1 != 0 {
		c = f6
		goto a
	}
	q2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if q2&128 != 0 {
		goto a0
	}
	c3 = 1
	q3 = m.G1
	q4 = m.T0[c2].(func(*base.Module, int32, int32, int32) int32)(m, aM, q3+75301, c3)
	a = m.M
	if q4 != 0 {
		c = c3
		goto a
	}
	q5 = m.G1
	q6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	q7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)+12))
	q9 = m.T0[q8].(func(*base.Module, int32, int32, int32) int32)(m, q6, q5+64932, 22)
	a = m.M
	if q9 != 0 {
		c = c3
		goto a
	}
a1:
	rg = m.G1
	rh = *(*int32)(unsafe.Add(a, uint32(l1)))
	ri = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	rj = *(*int32)(unsafe.Add(a, uint32(ri)+12))
	rk = m.T0[rj].(func(*base.Module, int32, int32, int32) int32)(m, rh, rg+209296, 1)
	a = m.M
	c = rk
	goto a
W:
	qF = m.G1
	f4 = 1
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	f5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(f5)+12))
	qG = m.T0[cZ].(func(*base.Module, int32, int32, int32) int32)(m, aL, qF+41794, 3)
	a = m.M
	if qG != 0 {
		c = f4
		goto a
	}
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if qH&128 != 0 {
		goto a2
	}
	c0 = 1
	qI = m.G1
	qJ = m.T0[cZ].(func(*base.Module, int32, int32, int32) int32)(m, aL, qI+75301, c0)
	a = m.M
	if qJ != 0 {
		c = c0
		goto a
	}
	qK = m.G1
	qL = *(*int32)(unsafe.Add(a, uint32(l1)))
	qM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	qN = *(*int32)(unsafe.Add(a, uint32(qM)+12))
	qO = m.T0[qN].(func(*base.Module, int32, int32, int32) int32)(m, qL, qK+63254, 13)
	a = m.M
	if qO != 0 {
		c = c0
		goto a
	}
a3:
	qV = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(l1)))
	qX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	qY = *(*int32)(unsafe.Add(a, uint32(qX)+12))
	qZ = m.T0[qY].(func(*base.Module, int32, int32, int32) int32)(m, qW, qV+209296, 1)
	a = m.M
	c = qZ
	goto a
V:
	qj = m.G1
	f0 = 1
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	f1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(f1)+12))
	qk = m.T0[cV].(func(*base.Module, int32, int32, int32) int32)(m, aG, qj+67299, 9)
	a = m.M
	if qk != 0 {
		c = f0
		goto a
	}
	f2 = d + 12
	ql = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if ql&128 != 0 {
		goto a4
	}
	cW = 1
	qm = m.G1
	qn = m.T0[cV].(func(*base.Module, int32, int32, int32) int32)(m, aG, qm+75301, cW)
	a = m.M
	if qn != 0 {
		c = cW
		goto a
	}
	qo = m.G0
	f3 = 16
	aH = qo - f3
	m.G0 = aH
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = d + 24
	aI = m.G2
	D = m.G1
	qp = Fn900(m, l1, D+64238, 19, D+51596, 5, d+36, aI+89, D+62883, 10, d+40, aI+83, D+56268, 6, f2, aI+96, D+480022, 4, aH+12, aI+94)
	a = m.M
	m.G0 = aH + f3
	if qp != 0 {
		c = cW
		goto a
	}
a5:
	qA = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(l1)))
	qC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	qD = *(*int32)(unsafe.Add(a, uint32(qC)+12))
	qE = m.T0[qD].(func(*base.Module, int32, int32, int32) int32)(m, qB, qA+209296, 1)
	a = m.M
	c = qE
	goto a
U:
	pX = m.G1
	fR = 1
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	fS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(fS)+12))
	pY = m.T0[cR].(func(*base.Module, int32, int32, int32) int32)(m, aB, pX+43429, 5)
	a = m.M
	if pY != 0 {
		c = fR
		goto a
	}
	fT = d + 12
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if pZ&128 != 0 {
		goto a6
	}
	cS = 1
	p0 = m.G1
	p1 = m.T0[cR].(func(*base.Module, int32, int32, int32) int32)(m, aB, p0+75301, cS)
	a = m.M
	if p1 != 0 {
		c = cS
		goto a
	}
	p2 = m.G0
	fU = 16
	aC = p2 - fU
	m.G0 = aC
	aD = m.G2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = fT
	fV = 10
	fW = aD + 95
	p3 = Fn938(m, l1, t+64149, 15, t+51596, 5, d+24, aD+89, t+62883, fV, d+28, aD+83, t+64164, 9, d+32, fW, t+57135, fV, d+33, fW, t+480022, 4, aC+12, aD+94)
	a = m.M
	m.G0 = aC + fU
	if p3 != 0 {
		c = cS
		goto a
	}
a7:
	qe = m.G1
	qf = *(*int32)(unsafe.Add(a, uint32(l1)))
	qg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	qh = *(*int32)(unsafe.Add(a, uint32(qg)+12))
	qi = m.T0[qh].(func(*base.Module, int32, int32, int32) int32)(m, qf, qe+209296, 1)
	a = m.M
	c = qi
	goto a
T:
	pB = m.G1
	fL = 1
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	fM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(fM)+12))
	pC = m.T0[cL].(func(*base.Module, int32, int32, int32) int32)(m, ax, pB+42229, 7)
	a = m.M
	if pC != 0 {
		c = fL
		goto a
	}
	fN = d + 12
	pD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if pD&128 != 0 {
		goto a8
	}
	cM = 1
	pE = m.G1
	pF = m.T0[cL].(func(*base.Module, int32, int32, int32) int32)(m, ax, pE+75301, cM)
	a = m.M
	if pF != 0 {
		c = cM
		goto a
	}
	pG = m.G0
	cN = 16
	ay = pG - cN
	m.G0 = ay
	cO = m.G2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = fN
	fO = cO + 83
	pH = Fn900(m, l1, B+63398, 17, B+63064, 14, d+24, fO, B+63078, cN, d+28, fO, B+63094, 6, d+32, cO+93, B+480022, 4, ay+12, cO+94)
	a = m.M
	m.G0 = ay + cN
	if pH != 0 {
		c = cM
		goto a
	}
a9:
	pS = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(l1)))
	pU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	pV = *(*int32)(unsafe.Add(a, uint32(pU)+12))
	pW = m.T0[pV].(func(*base.Module, int32, int32, int32) int32)(m, pT, pS+209296, 1)
	a = m.M
	c = pW
	goto a
S:
	pf = m.G1
	fF = 1
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	fG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(fG)+12))
	pg = m.T0[cF].(func(*base.Module, int32, int32, int32) int32)(m, at, pf+42205, 11)
	a = m.M
	if pg != 0 {
		c = fF
		goto a
	}
	fH = d + 12
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if ph&128 != 0 {
		goto ba
	}
	cG = 1
	pi = m.G1
	pj = m.T0[cF].(func(*base.Module, int32, int32, int32) int32)(m, at, pi+75301, cG)
	a = m.M
	if pj != 0 {
		c = cG
		goto a
	}
	pk = m.G0
	cH = 16
	au = pk - cH
	m.G0 = au
	cI = m.G2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = fH
	fI = cI + 83
	pl = Fn900(m, l1, z+63137, 21, z+63064, 14, d+24, fI, z+63078, cH, d+28, fI, z+63094, 6, d+32, cI+93, z+480022, 4, au+12, cI+94)
	a = m.M
	m.G0 = au + cH
	if pl != 0 {
		c = cG
		goto a
	}
bb:
	pw = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(l1)))
	py = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	pz = *(*int32)(unsafe.Add(a, uint32(py)+12))
	pA = m.T0[pz].(func(*base.Module, int32, int32, int32) int32)(m, px, pw+209296, 1)
	a = m.M
	c = pA
	goto a
R:
	oT = m.G1
	fz = 1
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	fA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(fA)+12))
	oU = m.T0[cz].(func(*base.Module, int32, int32, int32) int32)(m, ap, oT+67289, 10)
	a = m.M
	if oU != 0 {
		c = fz
		goto a
	}
	fB = d + 12
	oV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if oV&128 != 0 {
		goto bc
	}
	cA = 1
	oW = m.G1
	oX = m.T0[cz].(func(*base.Module, int32, int32, int32) int32)(m, ap, oW+75301, cA)
	a = m.M
	if oX != 0 {
		c = cA
		goto a
	}
	oY = m.G0
	cB = 16
	aq = oY - cB
	m.G0 = aq
	cC = m.G2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = fB
	fC = cC + 83
	oZ = Fn900(m, l1, x+63044, 20, x+63064, 14, d+24, fC, x+63078, cB, d+28, fC, x+63094, 6, d+32, cC+93, x+480022, 4, aq+12, cC+94)
	a = m.M
	m.G0 = aq + cB
	if oZ != 0 {
		c = cA
		goto a
	}
bd:
	pa = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(l1)))
	pc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	pd = *(*int32)(unsafe.Add(a, uint32(pc)+12))
	pe = m.T0[pd].(func(*base.Module, int32, int32, int32) int32)(m, pb, pa+209296, 1)
	a = m.M
	c = pe
	goto a
Q:
	ox = m.G1
	fr = 1
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	fs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(fs)+12))
	oy = m.T0[ct].(func(*base.Module, int32, int32, int32) int32)(m, al, ox+67285, 4)
	a = m.M
	if oy != 0 {
		c = fr
		goto a
	}
	ft = d + 12
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if oz&128 != 0 {
		goto be
	}
	cu = 1
	oA = m.G1
	oB = m.T0[ct].(func(*base.Module, int32, int32, int32) int32)(m, al, oA+75301, cu)
	a = m.M
	if oB != 0 {
		c = cu
		goto a
	}
	oC = m.G0
	cv = 16
	am = oC - cv
	m.G0 = am
	cw = m.G2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = ft
	fu = 14
	fv = cw + 83
	oD = Fn900(m, l1, v+63267, fu, v+63064, fu, d+24, fv, v+63078, cv, d+28, fv, v+63094, 6, d+32, cw+93, v+480022, 4, am+12, cw+94)
	a = m.M
	m.G0 = am + cv
	if oD != 0 {
		c = cu
		goto a
	}
bf:
	oO = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(l1)))
	oQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)+12))
	oS = m.T0[oR].(func(*base.Module, int32, int32, int32) int32)(m, oP, oO+209296, 1)
	a = m.M
	c = oS
	goto a
P:
	od = m.G1
	fo = 1
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	fp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(fp)+12))
	oe = m.T0[cq].(func(*base.Module, int32, int32, int32) int32)(m, ak, od+53228, 9)
	a = m.M
	if oe != 0 {
		c = fo
		goto a
	}
	fq = d + 12
	of = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if of&128 != 0 {
		goto bg
	}
	cr = 1
	og = m.G1
	oh = m.T0[cq].(func(*base.Module, int32, int32, int32) int32)(m, ak, og+75301, cr)
	a = m.M
	if oh != 0 {
		c = cr
		goto a
	}
	oi = Fn876(m, fq, l1)
	a = m.M
	if oi != 0 {
		c = cr
		goto a
	}
bh:
	os = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(l1)))
	ou = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ov = *(*int32)(unsafe.Add(a, uint32(ou)+12))
	ow = m.T0[ov].(func(*base.Module, int32, int32, int32) int32)(m, ot, os+209296, 1)
	a = m.M
	c = ow
	goto a
O:
	nT = m.G1
	fl = 1
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	fm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(fm)+12))
	nU = m.T0[cn].(func(*base.Module, int32, int32, int32) int32)(m, aj, nT+67276, 9)
	a = m.M
	if nU != 0 {
		c = fl
		goto a
	}
	fn = d + 12
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if nV&128 != 0 {
		goto bi
	}
	co = 1
	nW = m.G1
	nX = m.T0[cn].(func(*base.Module, int32, int32, int32) int32)(m, aj, nW+75301, co)
	a = m.M
	if nX != 0 {
		c = co
		goto a
	}
	nY = Fn875(m, fn, l1)
	a = m.M
	if nY != 0 {
		c = co
		goto a
	}
bj:
	n8 = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	oa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ob = *(*int32)(unsafe.Add(a, uint32(oa)+12))
	oc = m.T0[ob].(func(*base.Module, int32, int32, int32) int32)(m, n9, n8+209296, 1)
	a = m.M
	c = oc
	goto a
N:
	nz = m.G1
	fi = 1
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	fj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(fj)+12))
	nA = m.T0[ck].(func(*base.Module, int32, int32, int32) int32)(m, ai, nz+42216, 3)
	a = m.M
	if nA != 0 {
		c = fi
		goto a
	}
	fk = d + 12
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if nB&128 != 0 {
		goto bk
	}
	cl = 1
	nC = m.G1
	nD = m.T0[ck].(func(*base.Module, int32, int32, int32) int32)(m, ai, nC+75301, cl)
	a = m.M
	if nD != 0 {
		c = cl
		goto a
	}
	nE = Fn874(m, fk, l1)
	a = m.M
	if nE != 0 {
		c = cl
		goto a
	}
bl:
	nO = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(l1)))
	nQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+12))
	nS = m.T0[nR].(func(*base.Module, int32, int32, int32) int32)(m, nP, nO+209296, 1)
	a = m.M
	c = nS
	goto a
M:
	nf = m.G1
	ff = 1
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	fg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(fg)+12))
	ng = m.T0[ch].(func(*base.Module, int32, int32, int32) int32)(m, ah, nf+42576, 5)
	a = m.M
	if ng != 0 {
		c = ff
		goto a
	}
	fh = d + 12
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if nh&128 != 0 {
		goto bm
	}
	ci = 1
	ni = m.G1
	nj = m.T0[ch].(func(*base.Module, int32, int32, int32) int32)(m, ah, ni+75301, ci)
	a = m.M
	if nj != 0 {
		c = ci
		goto a
	}
	nk = Fn873(m, fh, l1)
	a = m.M
	if nk != 0 {
		c = ci
		goto a
	}
bn:
	nu = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(l1)))
	nw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+12))
	ny = m.T0[nx].(func(*base.Module, int32, int32, int32) int32)(m, nv, nu+209296, 1)
	a = m.M
	c = ny
	goto a
L:
	mV = m.G1
	fc = 1
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	fd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(fd)+12))
	mW = m.T0[ce].(func(*base.Module, int32, int32, int32) int32)(m, ag, mV+42528, 4)
	a = m.M
	if mW != 0 {
		c = fc
		goto a
	}
	fe = d + 12
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if mX&128 != 0 {
		goto bo
	}
	cf = 1
	mY = m.G1
	mZ = m.T0[ce].(func(*base.Module, int32, int32, int32) int32)(m, ag, mY+75301, cf)
	a = m.M
	if mZ != 0 {
		c = cf
		goto a
	}
	m0 = Fn872(m, fe, l1)
	a = m.M
	if m0 != 0 {
		c = cf
		goto a
	}
bp:
	na = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(l1)))
	nc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	nd = *(*int32)(unsafe.Add(a, uint32(nc)+12))
	ne = m.T0[nd].(func(*base.Module, int32, int32, int32) int32)(m, nb, na+209296, 1)
	a = m.M
	c = ne
	goto a
K:
	mE = m.G1
	e9 = 1
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	fa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(fa)+12))
	mF = m.T0[cb].(func(*base.Module, int32, int32, int32) int32)(m, af, mE+64537, 4)
	a = m.M
	if mF != 0 {
		c = e9
		goto a
	}
	fb = d + 9
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if mG&128 != 0 {
		goto bq
	}
	cc = 1
	mH = m.G1
	mI = m.T0[cb].(func(*base.Module, int32, int32, int32) int32)(m, af, mH+75301, cc)
	a = m.M
	if mI != 0 {
		c = cc
		goto a
	}
	mJ = Fn871(m, fb, l1)
	a = m.M
	if mJ == 0 {
		goto d
	}
	c = cc
	goto a
J:
	mn = m.G1
	e6 = 1
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	e7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(e7)+12))
	mo = m.T0[b8].(func(*base.Module, int32, int32, int32) int32)(m, ae, mn+63519, 4)
	a = m.M
	if mo != 0 {
		c = e6
		goto a
	}
	e8 = d + 9
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if mp&128 != 0 {
		goto br
	}
	b9 = 1
	mq = m.G1
	mr = m.T0[b8].(func(*base.Module, int32, int32, int32) int32)(m, ae, mq+75301, b9)
	a = m.M
	if mr != 0 {
		c = b9
		goto a
	}
	ms = Fn870(m, e8, l1)
	a = m.M
	if ms == 0 {
		goto e
	}
	c = b9
	goto a
I:
	l6 = m.G1
	e3 = 1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	e4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(e4)+12))
	l7 = m.T0[b5].(func(*base.Module, int32, int32, int32) int32)(m, ad, l6+67267, 9)
	a = m.M
	if l7 != 0 {
		c = e3
		goto a
	}
	e5 = d + 9
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if l8&128 != 0 {
		goto bs
	}
	b6 = 1
	l9 = m.G1
	ma = m.T0[b5].(func(*base.Module, int32, int32, int32) int32)(m, ad, l9+75301, b6)
	a = m.M
	if ma != 0 {
		c = b6
		goto a
	}
	mb = Fn869(m, e5, l1)
	a = m.M
	if mb == 0 {
		goto f
	}
	c = b6
	goto a
H:
	lN = m.G1
	e0 = 1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	e1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(e1)+12))
	lO = m.T0[b2].(func(*base.Module, int32, int32, int32) int32)(m, ac, lN+67259, 8)
	a = m.M
	if lO != 0 {
		c = e0
		goto a
	}
	e2 = d + 9
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if lP&128 != 0 {
		goto bt
	}
	b3 = 1
	lQ = m.G1
	lR = m.T0[b2].(func(*base.Module, int32, int32, int32) int32)(m, ac, lQ+75301, b3)
	a = m.M
	if lR != 0 {
		c = b3
		goto a
	}
	lS = Fn868(m, e2, l1)
	a = m.M
	if lS == 0 {
		goto g
	}
	c = b3
	goto a
G:
	lw = m.G1
	eX = 1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	eY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(eY)+12))
	lx = m.T0[bZ].(func(*base.Module, int32, int32, int32) int32)(m, ab, lw+67254, 5)
	a = m.M
	if lx != 0 {
		c = eX
		goto a
	}
	eZ = d + 9
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if ly&128 != 0 {
		goto bu
	}
	b0 = 1
	lz = m.G1
	lA = m.T0[bZ].(func(*base.Module, int32, int32, int32) int32)(m, ab, lz+75301, b0)
	a = m.M
	if lA != 0 {
		c = b0
		goto a
	}
	lB = Fn867(m, eZ, l1)
	a = m.M
	if lB == 0 {
		goto h
	}
	c = b0
	goto a
F:
	lb = m.G1
	eV = 1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	eW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(eW)+12))
	lc = m.T0[bW].(func(*base.Module, int32, int32, int32) int32)(m, aa, lb+67251, 3)
	a = m.M
	if lc != 0 {
		c = eV
		goto a
	}
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if ld&128 != 0 {
		goto bv
	}
	bX = 1
	le = m.G1
	lf = m.T0[bW].(func(*base.Module, int32, int32, int32) int32)(m, aa, le+75301, bX)
	a = m.M
	if lf != 0 {
		c = bX
		goto a
	}
	lg = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(l1)))
	li = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	lj = *(*int32)(unsafe.Add(a, uint32(li)+12))
	lk = m.T0[lj].(func(*base.Module, int32, int32, int32) int32)(m, lh, lg+63863, 13)
	a = m.M
	if lk == 0 {
		goto i
	}
	c = bX
	goto a
E:
	kQ = m.G1
	eT = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	eU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(eU)+12))
	kR = m.T0[bT].(func(*base.Module, int32, int32, int32) int32)(m, Z, kQ+43833, 8)
	a = m.M
	if kR != 0 {
		c = eT
		goto a
	}
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if kS&128 != 0 {
		goto bw
	}
	bU = 1
	kT = m.G1
	kU = m.T0[bT].(func(*base.Module, int32, int32, int32) int32)(m, Z, kT+75301, bU)
	a = m.M
	if kU != 0 {
		c = bU
		goto a
	}
	kV = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(l1)))
	kX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	kY = *(*int32)(unsafe.Add(a, uint32(kX)+12))
	kZ = m.T0[kY].(func(*base.Module, int32, int32, int32) int32)(m, kW, kV+63450, 18)
	a = m.M
	if kZ == 0 {
		goto j
	}
	c = bU
	goto a
D:
	kv = m.G1
	eR = 1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	eS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(eS)+12))
	kw = m.T0[bQ].(func(*base.Module, int32, int32, int32) int32)(m, Y, kv+203051, 7)
	a = m.M
	if kw != 0 {
		c = eR
		goto a
	}
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if kx&128 != 0 {
		goto bx
	}
	bR = 1
	ky = m.G1
	kz = m.T0[bQ].(func(*base.Module, int32, int32, int32) int32)(m, Y, ky+75301, bR)
	a = m.M
	if kz != 0 {
		c = bR
		goto a
	}
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(l1)))
	kC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	kD = *(*int32)(unsafe.Add(a, uint32(kC)+12))
	kE = m.T0[kD].(func(*base.Module, int32, int32, int32) int32)(m, kB, kA+63415, 17)
	a = m.M
	if kE == 0 {
		goto k
	}
	c = bR
	goto a
C:
	ke = m.G1
	eO = 1
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	eP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(eP)+12))
	kf = m.T0[bN].(func(*base.Module, int32, int32, int32) int32)(m, X, ke+67246, 5)
	a = m.M
	if kf != 0 {
		c = eO
		goto a
	}
	eQ = d + 9
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if kg&128 != 0 {
		goto by
	}
	bO = 1
	kh = m.G1
	ki = m.T0[bN].(func(*base.Module, int32, int32, int32) int32)(m, X, kh+75301, bO)
	a = m.M
	if ki != 0 {
		c = bO
		goto a
	}
	kj = Fn866(m, eQ, l1)
	a = m.M
	if kj == 0 {
		goto l
	}
	c = bO
	goto a
B:
	jT = m.G1
	eM = 1
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	eN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(eN)+12))
	jU = m.T0[bK].(func(*base.Module, int32, int32, int32) int32)(m, W, jT+59582, 4)
	a = m.M
	if jU != 0 {
		c = eM
		goto a
	}
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if jV&128 != 0 {
		goto bz
	}
	bL = 1
	jW = m.G1
	jX = m.T0[bK].(func(*base.Module, int32, int32, int32) int32)(m, W, jW+75301, bL)
	a = m.M
	if jX != 0 {
		c = bL
		goto a
	}
	jY = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	j0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+12))
	j2 = m.T0[j1].(func(*base.Module, int32, int32, int32) int32)(m, jZ, jY+67104, 14)
	a = m.M
	if j2 == 0 {
		goto m
	}
	c = bL
	goto a
A:
	jy = m.G1
	eK = 1
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	eL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(eL)+12))
	jz = m.T0[bH].(func(*base.Module, int32, int32, int32) int32)(m, V, jy+67243, 3)
	a = m.M
	if jz != 0 {
		c = eK
		goto a
	}
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if jA&128 != 0 {
		goto bA
	}
	bI = 1
	jB = m.G1
	jC = m.T0[bH].(func(*base.Module, int32, int32, int32) int32)(m, V, jB+75301, bI)
	a = m.M
	if jC != 0 {
		c = bI
		goto a
	}
	jD = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(l1)))
	jF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+12))
	jH = m.T0[jG].(func(*base.Module, int32, int32, int32) int32)(m, jE, jD+65263, 13)
	a = m.M
	if jH == 0 {
		goto n
	}
	c = bI
	goto a
z:
	jd = m.G1
	eG = 1
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	eH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(eH)+12))
	je = m.T0[bD].(func(*base.Module, int32, int32, int32) int32)(m, U, jd+67235, 8)
	a = m.M
	if je != 0 {
		c = eG
		goto a
	}
	eI = d + 12
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if jf&128 != 0 {
		goto bB
	}
	bE = 1
	jg = m.G1
	jh = m.T0[bD].(func(*base.Module, int32, int32, int32) int32)(m, U, jg+75301, bE)
	a = m.M
	if jh != 0 {
		c = bE
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eI
	ji = m.G2
	eJ = m.G1
	jj = Fn865(m, l1, eJ+63468, 18, eJ+62883, 10, b+28, ji+85)
	a = m.M
	if jj == 0 {
		goto o
	}
	c = bE
	goto a
y:
	iS = m.G1
	eE = 1
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	eF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(eF)+12))
	iT = m.T0[bA].(func(*base.Module, int32, int32, int32) int32)(m, T, iS+474116, 4)
	a = m.M
	if iT != 0 {
		c = eE
		goto a
	}
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if iU&128 != 0 {
		goto bC
	}
	bB = 1
	iV = m.G1
	iW = m.T0[bA].(func(*base.Module, int32, int32, int32) int32)(m, T, iV+75301, bB)
	a = m.M
	if iW != 0 {
		c = bB
		goto a
	}
	iX = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(l1)))
	iZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+12))
	i1 = m.T0[i0].(func(*base.Module, int32, int32, int32) int32)(m, iY, iX+63367, 14)
	a = m.M
	if i1 == 0 {
		goto p
	}
	c = bB
	goto a
x:
	iy = m.G1
	eB = 1
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	eC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(eC)+12))
	iz = m.T0[bx].(func(*base.Module, int32, int32, int32) int32)(m, S, iy+62861, 22)
	a = m.M
	if iz != 0 {
		c = eB
		goto a
	}
	eD = d + 12
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if iA&128 != 0 {
		goto bD
	}
	by = 1
	iB = m.G1
	iC = m.T0[bx].(func(*base.Module, int32, int32, int32) int32)(m, S, iB+75301, by)
	a = m.M
	if iC != 0 {
		c = by
		goto a
	}
	iD = Fn863(m, eD, l1)
	a = m.M
	if iD == 0 {
		goto q
	}
	c = by
	goto a
w:
	id = m.G1
	ey = 1
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ez = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(ez)+12))
	ie = m.T0[bu].(func(*base.Module, int32, int32, int32) int32)(m, R, id+67227, 8)
	a = m.M
	if ie != 0 {
		c = ey
		goto a
	}
	eA = d + 12
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if ig&128 != 0 {
		goto bE
	}
	bv = 1
	ih = m.G1
	ii = m.T0[bu].(func(*base.Module, int32, int32, int32) int32)(m, R, ih+75301, bv)
	a = m.M
	if ii != 0 {
		c = bv
		goto a
	}
	ij = Fn862(m, eA, l1)
	a = m.M
	if ij == 0 {
		goto r
	}
	c = bv
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d + 16
	hR = m.G1
	es = 1
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	et = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	br = *(*int32)(unsafe.Add(a, uint32(et)+12))
	hS = m.T0[br].(func(*base.Module, int32, int32, int32) int32)(m, Q, hR+67221, 6)
	a = m.M
	if hS != 0 {
		c = es
		goto a
	}
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if hT&128 != 0 {
		goto bF
	}
	bs = 1
	hU = m.G1
	hV = m.T0[br].(func(*base.Module, int32, int32, int32) int32)(m, Q, hU+75301, bs)
	a = m.M
	if hV != 0 {
		c = bs
		goto a
	}
	hW = m.G0
	eu = 64
	i = hW - eu
	m.G0 = i
	p = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(b+44)))
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = p + 493456
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = p + 515756
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = p + 516084
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = r + 72
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = p + 518452
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = r + 92
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = p + 518436
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = r + 80
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = p + 518420
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = r + 8
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = r + 76
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = i + 60
	ev = 6
	hX = Fn947(m, l1, p+67615, 23, p+518468, ev, i+12, ev)
	a = m.M
	m.G0 = i + eu
	if hX == 0 {
		goto s
	}
	c = bs
	goto a
u:
	hv = m.G1
	eg = 1
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	eh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(eh)+12))
	hw = m.T0[bo].(func(*base.Module, int32, int32, int32) int32)(m, P, hv+67209, 12)
	a = m.M
	if hw != 0 {
		c = eg
		goto a
	}
	ei = d + 12
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if hx&128 != 0 {
		goto bG
	}
	bp = 1
	hy = m.G1
	hz = m.T0[bo].(func(*base.Module, int32, int32, int32) int32)(m, P, hy+75301, bp)
	a = m.M
	if hz != 0 {
		c = bp
		goto a
	}
	hA = m.G0
	ej = 80
	g = hA - ej
	m.G0 = g
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = n + 515436
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = n + 515316
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = n + 517876
	ek = n + 515740
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = ek
	el = n + 515348
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = el
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = el
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = n + 515332
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ek
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = ei
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = d + 48
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = d + 50
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = d + 44
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = d + 24
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = d + 40
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d + 36
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = d + 49
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = g + 76
	em = 8
	hB = Fn947(m, l1, n+67413, 22, n+518332, em, g+12, em)
	a = m.M
	m.G0 = g + ej
	if hB == 0 {
		goto t
	}
	c = bp
	goto a
b:
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(l1)))
	hs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+12))
	hu = m.T0[ht].(func(*base.Module, int32, int32, int32) int32)(m, hr, hq+209296, 1)
	a = m.M
	c = hu
	goto a
aq:
	hg = m.G1
	hh = m.T0[bl].(func(*base.Module, int32, int32, int32) int32)(m, O, hg+75302, 2)
	a = m.M
	if hh != 0 {
		c = d6
		goto a
	}
	bn = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(bn)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d7
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	hi = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hi + 521948
	xo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = xo
	ec = 44
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + ec
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	hj = m.G0
	ed = 80
	f = hj - ed
	m.G0 = f
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = l + 515436
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = l + 515316
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = l + 517876
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = l + 516084
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = l + 515740
	ee = l + 515348
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ee
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ee
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l + 515332
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = d8
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = d + 48
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = d + 50
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = d + ec
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = d + 40
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = d + 24
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d + 36
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = d + 49
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = f + 76
	ef = 8
	hk = Fn947(m, b+28, l+65697, 23, l+517892, ef, f+12, ef)
	a = m.M
	m.G0 = f + ed
	if hk != 0 {
		c = bn
		goto a
	}
	hl = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(b)+28))
	hn = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+12))
	hp = m.T0[ho].(func(*base.Module, int32, int32, int32) int32)(m, hm, hl+75299, 2)
	a = m.M
	if hp != 0 {
		c = bn
		goto a
	}
	goto b
t:
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(l1)))
	hO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+12))
	hQ = m.T0[hP].(func(*base.Module, int32, int32, int32) int32)(m, hN, hM+209296, 1)
	a = m.M
	c = hQ
	goto a
bG:
	hC = m.G1
	hD = m.T0[bo].(func(*base.Module, int32, int32, int32) int32)(m, P, hC+75302, 2)
	a = m.M
	if hD != 0 {
		c = eg
		goto a
	}
	bq = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(bq)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P
	hE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hE + 521948
	xp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = xp
	en = 44
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + en
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	hF = m.G0
	eo = 80
	h = hF - eo
	m.G0 = h
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = o + 515436
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = o + 515316
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = o + 517876
	ep = o + 515740
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = ep
	eq = o + 515348
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = eq
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = eq
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = o + 515332
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ep
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = ei
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = d + 48
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = d + 50
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = d + en
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = d + 24
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = d + 40
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d + 36
	*(*int32)(unsafe.Add(a, uint32(h)+76)) = d + 49
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = h + 76
	er = 8
	hG = Fn947(m, b+28, o+67413, 22, o+518332, er, h+12, er)
	a = m.M
	m.G0 = h + eo
	if hG != 0 {
		c = bq
		goto a
	}
	hH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+12))
	hL = m.T0[hK].(func(*base.Module, int32, int32, int32) int32)(m, hI, hH+75299, 2)
	a = m.M
	if hL != 0 {
		c = bq
		goto a
	}
	goto t
s:
	h8 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ia = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+12))
	ic = m.T0[ib].(func(*base.Module, int32, int32, int32) int32)(m, h9, h8+209296, 1)
	a = m.M
	c = ic
	goto a
bF:
	hY = m.G1
	hZ = m.T0[br].(func(*base.Module, int32, int32, int32) int32)(m, Q, hY+75302, 2)
	a = m.M
	if hZ != 0 {
		c = es
		goto a
	}
	bt = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(bt)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	h0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h0 + 521948
	xq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = xq
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	h1 = m.G0
	ew = 64
	j = h1 - ew
	m.G0 = j
	q = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(b+44)))
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = q + 493456
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = q + 515756
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = q + 516084
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = s + 72
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = q + 518452
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = s + 92
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = q + 518436
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = s + 80
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = q + 518420
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = s + 8
	*(*int32)(unsafe.Add(a, uint32(j)+60)) = s + 76
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = j + 60
	ex = 6
	h2 = Fn947(m, b+28, q+67615, 23, q+518468, ex, j+12, ex)
	a = m.M
	m.G0 = j + ew
	if h2 != 0 {
		c = bt
		goto a
	}
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+12))
	h7 = m.T0[h6].(func(*base.Module, int32, int32, int32) int32)(m, h4, h3+75299, 2)
	a = m.M
	if h7 != 0 {
		c = bt
		goto a
	}
	goto s
r:
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(l1)))
	iv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+12))
	ix = m.T0[iw].(func(*base.Module, int32, int32, int32) int32)(m, iu, it+209296, 1)
	a = m.M
	c = ix
	goto a
bE:
	ik = m.G1
	il = m.T0[bu].(func(*base.Module, int32, int32, int32) int32)(m, R, ik+75302, 2)
	a = m.M
	if il != 0 {
		c = ey
		goto a
	}
	bw = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(bw)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R
	im = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = im + 521948
	xr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = xr
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	in = Fn862(m, eA, b+28)
	a = m.M
	if in != 0 {
		c = bw
		goto a
	}
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(b)+28))
	iq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+12))
	is = m.T0[ir].(func(*base.Module, int32, int32, int32) int32)(m, ip, io+75299, 2)
	a = m.M
	if is != 0 {
		c = bw
		goto a
	}
	goto r
q:
	iN = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(l1)))
	iP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+12))
	iR = m.T0[iQ].(func(*base.Module, int32, int32, int32) int32)(m, iO, iN+209296, 1)
	a = m.M
	c = iR
	goto a
bD:
	iE = m.G1
	iF = m.T0[bx].(func(*base.Module, int32, int32, int32) int32)(m, S, iE+75302, 2)
	a = m.M
	if iF != 0 {
		c = eB
		goto a
	}
	bz = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(bz)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S
	iG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iG + 521948
	xs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = xs
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	iH = Fn863(m, eD, b+28)
	a = m.M
	if iH != 0 {
		c = bz
		goto a
	}
	iI = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	iK = *(*int32)(unsafe.Add(a, uint32(b)+32))
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+12))
	iM = m.T0[iL].(func(*base.Module, int32, int32, int32) int32)(m, iJ, iI+75299, 2)
	a = m.M
	if iM != 0 {
		c = bz
		goto a
	}
	goto q
p:
	i8 = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ja = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+12))
	jc = m.T0[jb].(func(*base.Module, int32, int32, int32) int32)(m, i9, i8+209296, 1)
	a = m.M
	c = jc
	goto a
bC:
	i2 = m.G1
	i3 = m.T0[bA].(func(*base.Module, int32, int32, int32) int32)(m, T, i2+75302, 2)
	a = m.M
	if i3 != 0 {
		c = eE
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eF
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = T
	bC = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(bC)
	i4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 16
	i5 = Fn840(m, b+28, i4+63367, 14)
	a = m.M
	if i5 != 0 {
		c = bC
		goto a
	}
	i6 = m.G1
	i7 = Fn840(m, b+28, i6+75299, 2)
	a = m.M
	if i7 != 0 {
		c = bC
		goto a
	}
	goto p
o:
	jt = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(l1)))
	jv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+12))
	jx = m.T0[jw].(func(*base.Module, int32, int32, int32) int32)(m, ju, jt+209296, 1)
	a = m.M
	c = jx
	goto a
bB:
	jk = m.G1
	jl = m.T0[bD].(func(*base.Module, int32, int32, int32) int32)(m, U, jk+75302, 2)
	a = m.M
	if jl != 0 {
		c = eG
		goto a
	}
	bF = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(bF)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	bG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bG + 521948
	xt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = xt
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eI
	jm = m.G2
	jn = Fn865(m, b+28, bG+63468, 18, bG+62883, 10, b+44, jm+85)
	a = m.M
	if jn != 0 {
		c = bF
		goto a
	}
	jo = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(b)+28))
	jq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+12))
	js = m.T0[jr].(func(*base.Module, int32, int32, int32) int32)(m, jp, jo+75299, 2)
	a = m.M
	if js != 0 {
		c = bF
		goto a
	}
	goto o
n:
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(l1)))
	jQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+12))
	jS = m.T0[jR].(func(*base.Module, int32, int32, int32) int32)(m, jP, jO+209296, 1)
	a = m.M
	c = jS
	goto a
bA:
	jI = m.G1
	jJ = m.T0[bH].(func(*base.Module, int32, int32, int32) int32)(m, V, jI+75302, 2)
	a = m.M
	if jJ != 0 {
		c = eK
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eL
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = V
	bJ = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(bJ)
	jK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 16
	jL = Fn840(m, b+28, jK+65263, 13)
	a = m.M
	if jL != 0 {
		c = bJ
		goto a
	}
	jM = m.G1
	jN = Fn840(m, b+28, jM+75299, 2)
	a = m.M
	if jN != 0 {
		c = bJ
		goto a
	}
	goto n
m:
	j9 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(l1)))
	kb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+12))
	kd = m.T0[kc].(func(*base.Module, int32, int32, int32) int32)(m, ka, j9+209296, 1)
	a = m.M
	c = kd
	goto a
bz:
	j3 = m.G1
	j4 = m.T0[bK].(func(*base.Module, int32, int32, int32) int32)(m, W, j3+75302, 2)
	a = m.M
	if j4 != 0 {
		c = eM
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eN
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	bM = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(bM)
	j5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 16
	j6 = Fn840(m, b+28, j5+67104, 14)
	a = m.M
	if j6 != 0 {
		c = bM
		goto a
	}
	j7 = m.G1
	j8 = Fn840(m, b+28, j7+75299, 2)
	a = m.M
	if j8 != 0 {
		c = bM
		goto a
	}
	goto m
l:
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(l1)))
	ks = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+12))
	ku = m.T0[kt].(func(*base.Module, int32, int32, int32) int32)(m, kr, kq+209296, 1)
	a = m.M
	c = ku
	goto a
by:
	kk = m.G1
	kl = m.T0[bN].(func(*base.Module, int32, int32, int32) int32)(m, X, kk+75302, 2)
	a = m.M
	if kl != 0 {
		c = eO
		goto a
	}
	bP = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(bP)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eP
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = X
	km = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = km + 521948
	xu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = xu
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	kn = Fn866(m, eQ, b+28)
	a = m.M
	if kn != 0 {
		c = bP
		goto a
	}
	ko = m.G1
	kp = Fn840(m, b+16, ko+75299, 2)
	a = m.M
	if kp != 0 {
		c = bP
		goto a
	}
	goto l
k:
	kL = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(l1)))
	kN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	kO = *(*int32)(unsafe.Add(a, uint32(kN)+12))
	kP = m.T0[kO].(func(*base.Module, int32, int32, int32) int32)(m, kM, kL+209296, 1)
	a = m.M
	c = kP
	goto a
bx:
	kF = m.G1
	kG = m.T0[bQ].(func(*base.Module, int32, int32, int32) int32)(m, Y, kF+75302, 2)
	a = m.M
	if kG != 0 {
		c = eR
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eS
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Y
	bS = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(bS)
	kH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 16
	kI = Fn840(m, b+28, kH+63415, 17)
	a = m.M
	if kI != 0 {
		c = bS
		goto a
	}
	kJ = m.G1
	kK = Fn840(m, b+28, kJ+75299, 2)
	a = m.M
	if kK != 0 {
		c = bS
		goto a
	}
	goto k
j:
	k6 = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	k8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+12))
	la = m.T0[k9].(func(*base.Module, int32, int32, int32) int32)(m, k7, k6+209296, 1)
	a = m.M
	c = la
	goto a
bw:
	k0 = m.G1
	k1 = m.T0[bT].(func(*base.Module, int32, int32, int32) int32)(m, Z, k0+75302, 2)
	a = m.M
	if k1 != 0 {
		c = eT
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eU
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Z
	bV = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(bV)
	k2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 16
	k3 = Fn840(m, b+28, k2+63450, 18)
	a = m.M
	if k3 != 0 {
		c = bV
		goto a
	}
	k4 = m.G1
	k5 = Fn840(m, b+28, k4+75299, 2)
	a = m.M
	if k5 != 0 {
		c = bV
		goto a
	}
	goto j
i:
	lr = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(l1)))
	lt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+12))
	lv = m.T0[lu].(func(*base.Module, int32, int32, int32) int32)(m, ls, lr+209296, 1)
	a = m.M
	c = lv
	goto a
bv:
	ll = m.G1
	lm = m.T0[bW].(func(*base.Module, int32, int32, int32) int32)(m, aa, ll+75302, 2)
	a = m.M
	if lm != 0 {
		c = eV
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eW
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aa
	bY = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(bY)
	ln = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 16
	lo = Fn840(m, b+28, ln+63863, 13)
	a = m.M
	if lo != 0 {
		c = bY
		goto a
	}
	lp = m.G1
	lq = Fn840(m, b+28, lp+75299, 2)
	a = m.M
	if lq != 0 {
		c = bY
		goto a
	}
	goto i
h:
	lI = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	lK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	lL = *(*int32)(unsafe.Add(a, uint32(lK)+12))
	lM = m.T0[lL].(func(*base.Module, int32, int32, int32) int32)(m, lJ, lI+209296, 1)
	a = m.M
	c = lM
	goto a
bu:
	lC = m.G1
	lD = m.T0[bZ].(func(*base.Module, int32, int32, int32) int32)(m, ab, lC+75302, 2)
	a = m.M
	if lD != 0 {
		c = eX
		goto a
	}
	b1 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(b1)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eY
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab
	lE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = lE + 521948
	xv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = xv
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	lF = Fn867(m, eZ, b+28)
	a = m.M
	if lF != 0 {
		c = b1
		goto a
	}
	lG = m.G1
	lH = Fn840(m, b+16, lG+75299, 2)
	a = m.M
	if lH != 0 {
		c = b1
		goto a
	}
	goto h
g:
	lZ = m.G1
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	l3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	l5 = m.T0[l4].(func(*base.Module, int32, int32, int32) int32)(m, l2, lZ+209296, 1)
	a = m.M
	c = l5
	goto a
bt:
	lT = m.G1
	lU = m.T0[b2].(func(*base.Module, int32, int32, int32) int32)(m, ac, lT+75302, 2)
	a = m.M
	if lU != 0 {
		c = e0
		goto a
	}
	b4 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(b4)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac
	lV = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = lV + 521948
	xw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = xw
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	lW = Fn868(m, e2, b+28)
	a = m.M
	if lW != 0 {
		c = b4
		goto a
	}
	lX = m.G1
	lY = Fn840(m, b+16, lX+75299, 2)
	a = m.M
	if lY != 0 {
		c = b4
		goto a
	}
	goto g
f:
	mi = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(l1)))
	mk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+12))
	mm = m.T0[ml].(func(*base.Module, int32, int32, int32) int32)(m, mj, mi+209296, 1)
	a = m.M
	c = mm
	goto a
bs:
	mc = m.G1
	md = m.T0[b5].(func(*base.Module, int32, int32, int32) int32)(m, ad, mc+75302, 2)
	a = m.M
	if md != 0 {
		c = e3
		goto a
	}
	b7 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(b7)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ad
	me = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = me + 521948
	xx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = xx
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	mf = Fn869(m, e5, b+28)
	a = m.M
	if mf != 0 {
		c = b7
		goto a
	}
	mg = m.G1
	mh = Fn840(m, b+16, mg+75299, 2)
	a = m.M
	if mh != 0 {
		c = b7
		goto a
	}
	goto f
e:
	mz = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(l1)))
	mB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	mC = *(*int32)(unsafe.Add(a, uint32(mB)+12))
	mD = m.T0[mC].(func(*base.Module, int32, int32, int32) int32)(m, mA, mz+209296, 1)
	a = m.M
	c = mD
	goto a
br:
	mt = m.G1
	mu = m.T0[b8].(func(*base.Module, int32, int32, int32) int32)(m, ae, mt+75302, 2)
	a = m.M
	if mu != 0 {
		c = e6
		goto a
	}
	ca = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(ca)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e7
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae
	mv = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = mv + 521948
	xy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = xy
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	mw = Fn870(m, e8, b+28)
	a = m.M
	if mw != 0 {
		c = ca
		goto a
	}
	mx = m.G1
	my = Fn840(m, b+16, mx+75299, 2)
	a = m.M
	if my != 0 {
		c = ca
		goto a
	}
	goto e
d:
	mQ = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(l1)))
	mS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	mT = *(*int32)(unsafe.Add(a, uint32(mS)+12))
	mU = m.T0[mT].(func(*base.Module, int32, int32, int32) int32)(m, mR, mQ+209296, 1)
	a = m.M
	c = mU
	goto a
bq:
	mK = m.G1
	mL = m.T0[cb].(func(*base.Module, int32, int32, int32) int32)(m, af, mK+75302, 2)
	a = m.M
	if mL != 0 {
		c = e9
		goto a
	}
	cd = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(cd)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fa
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = af
	mM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = mM + 521948
	xz = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = xz
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	mN = Fn871(m, fb, b+28)
	a = m.M
	if mN != 0 {
		c = cd
		goto a
	}
	mO = m.G1
	mP = Fn840(m, b+16, mO+75299, 2)
	a = m.M
	if mP != 0 {
		c = cd
		goto a
	}
	goto d
bo:
	m1 = m.G1
	m2 = m.T0[ce].(func(*base.Module, int32, int32, int32) int32)(m, ag, m1+75302, 2)
	a = m.M
	if m2 != 0 {
		c = fc
		goto a
	}
	cg = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(cg)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fd
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ag
	m3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = m3 + 521948
	xA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = xA
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	m4 = Fn872(m, fe, b+28)
	a = m.M
	if m4 != 0 {
		c = cg
		goto a
	}
	m5 = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m7 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+12))
	m9 = m.T0[m8].(func(*base.Module, int32, int32, int32) int32)(m, m6, m5+75299, 2)
	a = m.M
	if m9 != 0 {
		c = cg
		goto a
	}
	goto bp
bm:
	nl = m.G1
	nm = m.T0[ch].(func(*base.Module, int32, int32, int32) int32)(m, ah, nl+75302, 2)
	a = m.M
	if nm != 0 {
		c = ff
		goto a
	}
	cj = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(cj)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fg
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ah
	nn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = nn + 521948
	xB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = xB
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	no = Fn873(m, fh, b+28)
	a = m.M
	if no != 0 {
		c = cj
		goto a
	}
	np = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	nr = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+12))
	nt = m.T0[ns].(func(*base.Module, int32, int32, int32) int32)(m, nq, np+75299, 2)
	a = m.M
	if nt != 0 {
		c = cj
		goto a
	}
	goto bn
bk:
	nF = m.G1
	nG = m.T0[ck].(func(*base.Module, int32, int32, int32) int32)(m, ai, nF+75302, 2)
	a = m.M
	if nG != 0 {
		c = fi
		goto a
	}
	cm = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(cm)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fj
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ai
	nH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = nH + 521948
	xC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = xC
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	nI = Fn874(m, fk, b+28)
	a = m.M
	if nI != 0 {
		c = cm
		goto a
	}
	nJ = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(b)+28))
	nL = *(*int32)(unsafe.Add(a, uint32(b)+32))
	nM = *(*int32)(unsafe.Add(a, uint32(nL)+12))
	nN = m.T0[nM].(func(*base.Module, int32, int32, int32) int32)(m, nK, nJ+75299, 2)
	a = m.M
	if nN != 0 {
		c = cm
		goto a
	}
	goto bl
bi:
	nZ = m.G1
	n0 = m.T0[cn].(func(*base.Module, int32, int32, int32) int32)(m, aj, nZ+75302, 2)
	a = m.M
	if n0 != 0 {
		c = fl
		goto a
	}
	cp = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(cp)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fm
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj
	n1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n1 + 521948
	xD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = xD
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	n2 = Fn875(m, fn, b+28)
	a = m.M
	if n2 != 0 {
		c = cp
		goto a
	}
	n3 = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n5 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)+12))
	n7 = m.T0[n6].(func(*base.Module, int32, int32, int32) int32)(m, n4, n3+75299, 2)
	a = m.M
	if n7 != 0 {
		c = cp
		goto a
	}
	goto bj
bg:
	oj = m.G1
	ok = m.T0[cq].(func(*base.Module, int32, int32, int32) int32)(m, ak, oj+75302, 2)
	a = m.M
	if ok != 0 {
		c = fo
		goto a
	}
	cs = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(cs)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fp
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ak
	ol = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ol + 521948
	xE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = xE
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	om = Fn876(m, fq, b+28)
	a = m.M
	if om != 0 {
		c = cs
		goto a
	}
	on = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(b)+28))
	op = *(*int32)(unsafe.Add(a, uint32(b)+32))
	oq = *(*int32)(unsafe.Add(a, uint32(op)+12))
	or = m.T0[oq].(func(*base.Module, int32, int32, int32) int32)(m, oo, on+75299, 2)
	a = m.M
	if or != 0 {
		c = cs
		goto a
	}
	goto bh
be:
	oE = m.G1
	oF = m.T0[ct].(func(*base.Module, int32, int32, int32) int32)(m, al, oE+75302, 2)
	a = m.M
	if oF != 0 {
		c = fr
		goto a
	}
	cx = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(cx)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fs
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = al
	oG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = oG + 521948
	xF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = xF
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 44
	an = 16
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + an
	fw = 28
	oH = m.G0
	ao = oH - an
	m.G0 = ao
	cy = m.G2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = ft
	fx = 14
	fy = cy + 83
	oI = Fn900(m, b+fw, w+63267, fx, w+63064, fx, d+24, fy, w+63078, an, d+fw, fy, w+63094, 6, d+32, cy+93, w+480022, 4, ao+12, cy+94)
	a = m.M
	m.G0 = ao + an
	if oI != 0 {
		c = cx
		goto a
	}
	oJ = m.G1
	oK = *(*int32)(unsafe.Add(a, uint32(b)+28))
	oL = *(*int32)(unsafe.Add(a, uint32(b)+32))
	oM = *(*int32)(unsafe.Add(a, uint32(oL)+12))
	oN = m.T0[oM].(func(*base.Module, int32, int32, int32) int32)(m, oK, oJ+75299, 2)
	a = m.M
	if oN != 0 {
		c = cx
		goto a
	}
	goto bf
bc:
	o0 = m.G1
	o1 = m.T0[cz].(func(*base.Module, int32, int32, int32) int32)(m, ap, o0+75302, 2)
	a = m.M
	if o1 != 0 {
		c = fz
		goto a
	}
	cD = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(cD)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fA
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ap
	o2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o2 + 521948
	xG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = xG
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 44
	ar = 16
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + ar
	fD = 28
	o3 = m.G0
	as = o3 - ar
	m.G0 = as
	cE = m.G2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = fB
	fE = cE + 83
	o4 = Fn900(m, b+fD, y+63044, 20, y+63064, 14, d+24, fE, y+63078, ar, d+fD, fE, y+63094, 6, d+32, cE+93, y+480022, 4, as+12, cE+94)
	a = m.M
	m.G0 = as + ar
	if o4 != 0 {
		c = cD
		goto a
	}
	o5 = m.G1
	o6 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	o7 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)+12))
	o9 = m.T0[o8].(func(*base.Module, int32, int32, int32) int32)(m, o6, o5+75299, 2)
	a = m.M
	if o9 != 0 {
		c = cD
		goto a
	}
	goto bd
ba:
	pm = m.G1
	pn = m.T0[cF].(func(*base.Module, int32, int32, int32) int32)(m, at, pm+75302, 2)
	a = m.M
	if pn != 0 {
		c = fF
		goto a
	}
	cJ = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(cJ)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fG
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = at
	po = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = po + 521948
	xH = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = xH
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 44
	av = 16
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + av
	fJ = 28
	pp = m.G0
	aw = pp - av
	m.G0 = aw
	cK = m.G2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = fH
	fK = cK + 83
	pq = Fn900(m, b+fJ, A+63137, 21, A+63064, 14, d+24, fK, A+63078, av, d+fJ, fK, A+63094, 6, d+32, cK+93, A+480022, 4, aw+12, cK+94)
	a = m.M
	m.G0 = aw + av
	if pq != 0 {
		c = cJ
		goto a
	}
	pr = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(b)+28))
	pt = *(*int32)(unsafe.Add(a, uint32(b)+32))
	pu = *(*int32)(unsafe.Add(a, uint32(pt)+12))
	pv = m.T0[pu].(func(*base.Module, int32, int32, int32) int32)(m, ps, pr+75299, 2)
	a = m.M
	if pv != 0 {
		c = cJ
		goto a
	}
	goto bb
a8:
	pI = m.G1
	pJ = m.T0[cL].(func(*base.Module, int32, int32, int32) int32)(m, ax, pI+75302, 2)
	a = m.M
	if pJ != 0 {
		c = fL
		goto a
	}
	cP = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(cP)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fM
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ax
	pK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = pK + 521948
	xI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = xI
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 44
	az = 16
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + az
	fP = 28
	pL = m.G0
	aA = pL - az
	m.G0 = aA
	cQ = m.G2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = fN
	fQ = cQ + 83
	pM = Fn900(m, b+fP, C+63398, 17, C+63064, 14, d+24, fQ, C+63078, az, d+fP, fQ, C+63094, 6, d+32, cQ+93, C+480022, 4, aA+12, cQ+94)
	a = m.M
	m.G0 = aA + az
	if pM != 0 {
		c = cP
		goto a
	}
	pN = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	pP = *(*int32)(unsafe.Add(a, uint32(b)+32))
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)+12))
	pR = m.T0[pQ].(func(*base.Module, int32, int32, int32) int32)(m, pO, pN+75299, 2)
	a = m.M
	if pR != 0 {
		c = cP
		goto a
	}
	goto a9
a6:
	p4 = m.G1
	p5 = m.T0[cR].(func(*base.Module, int32, int32, int32) int32)(m, aB, p4+75302, 2)
	a = m.M
	if p5 != 0 {
		c = fR
		goto a
	}
	cT = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(cT)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fS
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aB
	p6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p6 + 521948
	xJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = xJ
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 44
	cU = 16
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + cU
	fX = 28
	p7 = m.G0
	aE = p7 - cU
	m.G0 = aE
	aF = m.G2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = fT
	fY = 10
	fZ = aF + 95
	p8 = Fn938(m, b+fX, u+64149, 15, u+51596, 5, d+24, aF+89, u+62883, fY, d+fX, aF+83, u+64164, 9, d+32, fZ, u+57135, fY, d+33, fZ, u+480022, 4, aE+12, aF+94)
	a = m.M
	m.G0 = aE + cU
	if p8 != 0 {
		c = cT
		goto a
	}
	p9 = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(b)+28))
	qb = *(*int32)(unsafe.Add(a, uint32(b)+32))
	qc = *(*int32)(unsafe.Add(a, uint32(qb)+12))
	qd = m.T0[qc].(func(*base.Module, int32, int32, int32) int32)(m, qa, p9+75299, 2)
	a = m.M
	if qd != 0 {
		c = cT
		goto a
	}
	goto a7
a4:
	qq = m.G1
	qr = m.T0[cV].(func(*base.Module, int32, int32, int32) int32)(m, aG, qq+75302, 2)
	a = m.M
	if qr != 0 {
		c = f0
		goto a
	}
	cX = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(cX)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aG
	qs = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = qs + 521948
	xK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = xK
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 44
	cY = 16
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + cY
	qt = m.G0
	aJ = qt - cY
	m.G0 = aJ
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = d + 24
	aK = m.G2
	E = m.G1
	qu = Fn900(m, b+28, E+64238, 19, E+51596, 5, d+36, aK+89, E+62883, 10, d+40, aK+83, E+56268, 6, f2, aK+96, E+480022, 4, aJ+12, aK+94)
	a = m.M
	m.G0 = aJ + cY
	if qu != 0 {
		c = cX
		goto a
	}
	qv = m.G1
	qw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	qx = *(*int32)(unsafe.Add(a, uint32(b)+32))
	qy = *(*int32)(unsafe.Add(a, uint32(qx)+12))
	qz = m.T0[qy].(func(*base.Module, int32, int32, int32) int32)(m, qw, qv+75299, 2)
	a = m.M
	if qz != 0 {
		c = cX
		goto a
	}
	goto a5
a2:
	qP = m.G1
	qQ = m.T0[cZ].(func(*base.Module, int32, int32, int32) int32)(m, aL, qP+75302, 2)
	a = m.M
	if qQ != 0 {
		c = f4
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aL
	c1 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(c1)
	qR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 16
	qS = Fn840(m, b+28, qR+63254, 13)
	a = m.M
	if qS != 0 {
		c = c1
		goto a
	}
	qT = m.G1
	qU = Fn840(m, b+28, qT+75299, 2)
	a = m.M
	if qU != 0 {
		c = c1
		goto a
	}
	goto a3
a0:
	ra = m.G1
	rb = m.T0[c2].(func(*base.Module, int32, int32, int32) int32)(m, aM, ra+75302, 2)
	a = m.M
	if rb != 0 {
		c = f6
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f7
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aM
	c4 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(c4)
	rc = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 16
	rd = Fn840(m, b+28, rc+64932, 22)
	a = m.M
	if rd != 0 {
		c = c4
		goto a
	}
	re = m.G1
	rf = Fn840(m, b+28, re+75299, 2)
	a = m.M
	if rf != 0 {
		c = c4
		goto a
	}
	goto a1
aY:
	rv = m.G1
	rw = m.T0[c5].(func(*base.Module, int32, int32, int32) int32)(m, aN, rv+75302, 2)
	a = m.M
	if rw != 0 {
		c = f8
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f9
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aN
	c7 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(c7)
	rx = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 16
	ry = Fn840(m, b+28, rx+63309, 14)
	a = m.M
	if ry != 0 {
		c = c7
		goto a
	}
	rz = m.G1
	rA = Fn840(m, b+28, rz+75299, 2)
	a = m.M
	if rA != 0 {
		c = c7
		goto a
	}
	goto aZ
aW:
	rQ = m.G1
	rR = m.T0[c8].(func(*base.Module, int32, int32, int32) int32)(m, aO, rQ+75302, 2)
	a = m.M
	if rR != 0 {
		c = ga
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gb
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aO
	da = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(da)
	rS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 16
	rT = Fn840(m, b+28, rS+63835, 13)
	a = m.M
	if rT != 0 {
		c = da
		goto a
	}
	rU = m.G1
	rV = Fn840(m, b+28, rU+75299, 2)
	a = m.M
	if rV != 0 {
		c = da
		goto a
	}
	goto aX
aU:
	r7 = m.G1
	r8 = m.T0[db].(func(*base.Module, int32, int32, int32) int32)(m, aP, r7+75302, 2)
	a = m.M
	if r8 != 0 {
		c = gc
		goto a
	}
	dd = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(dd)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gd
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aP
	r9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r9 + 521948
	xL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = xL
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	sa = Fn883(m, ge, b+28)
	a = m.M
	if sa != 0 {
		c = dd
		goto a
	}
	sb = m.G1
	sc = *(*int32)(unsafe.Add(a, uint32(b)+28))
	sd = *(*int32)(unsafe.Add(a, uint32(b)+32))
	se = *(*int32)(unsafe.Add(a, uint32(sd)+12))
	sf = m.T0[se].(func(*base.Module, int32, int32, int32) int32)(m, sc, sb+75299, 2)
	a = m.M
	if sf != 0 {
		c = dd
		goto a
	}
	goto aV
aS:
	sr = m.G1
	ss = m.T0[de].(func(*base.Module, int32, int32, int32) int32)(m, aQ, sr+75302, 2)
	a = m.M
	if ss != 0 {
		c = gf
		goto a
	}
	dg = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(dg)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gg
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aQ
	st = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = st + 521948
	xM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = xM
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	su = Fn884(m, gh, b+28)
	a = m.M
	if su != 0 {
		c = dg
		goto a
	}
	sv = m.G1
	sw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	sx = *(*int32)(unsafe.Add(a, uint32(b)+32))
	sy = *(*int32)(unsafe.Add(a, uint32(sx)+12))
	sz = m.T0[sy].(func(*base.Module, int32, int32, int32) int32)(m, sw, sv+75299, 2)
	a = m.M
	if sz != 0 {
		c = dg
		goto a
	}
	goto aT
aQ:
	sL = m.G1
	sM = m.T0[dh].(func(*base.Module, int32, int32, int32) int32)(m, aR, sL+75302, 2)
	a = m.M
	if sM != 0 {
		c = gi
		goto a
	}
	dj = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(dj)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gj
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aR
	sN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = sN + 521948
	xN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = xN
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	sO = Fn885(m, b+44, b+28)
	a = m.M
	if sO != 0 {
		c = dj
		goto a
	}
	sP = m.G1
	sQ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	sR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	sS = *(*int32)(unsafe.Add(a, uint32(sR)+12))
	sT = m.T0[sS].(func(*base.Module, int32, int32, int32) int32)(m, sQ, sP+75299, 2)
	a = m.M
	if sT != 0 {
		c = dj
		goto a
	}
	goto aR
aO:
	s6 = m.G1
	s7 = m.T0[dk].(func(*base.Module, int32, int32, int32) int32)(m, aS, s6+75302, 2)
	a = m.M
	if s7 != 0 {
		c = gk
		goto a
	}
	dm = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(dm)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gl
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aS
	dn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dn + 521948
	xO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = xO
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gm
	s8 = m.G2
	s9 = Fn865(m, b+28, dn+63281, 14, dn+62883, 10, b+44, s8+85)
	a = m.M
	if s9 != 0 {
		c = dm
		goto a
	}
	ta = m.G1
	tb = *(*int32)(unsafe.Add(a, uint32(b)+28))
	tc = *(*int32)(unsafe.Add(a, uint32(b)+32))
	td = *(*int32)(unsafe.Add(a, uint32(tc)+12))
	te = m.T0[td].(func(*base.Module, int32, int32, int32) int32)(m, tb, ta+75299, 2)
	a = m.M
	if te != 0 {
		c = dm
		goto a
	}
	goto aP
aM:
	tq = m.G1
	tr = m.T0[do].(func(*base.Module, int32, int32, int32) int32)(m, aT, tq+75302, 2)
	a = m.M
	if tr != 0 {
		c = gp
		goto a
	}
	dq = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(dq)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gq
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aT
	ts = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ts + 521948
	xP = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = xP
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	tt = Fn886(m, gr, b+28)
	a = m.M
	if tt != 0 {
		c = dq
		goto a
	}
	tu = m.G1
	tv = *(*int32)(unsafe.Add(a, uint32(b)+28))
	tw = *(*int32)(unsafe.Add(a, uint32(b)+32))
	tx = *(*int32)(unsafe.Add(a, uint32(tw)+12))
	ty = m.T0[tx].(func(*base.Module, int32, int32, int32) int32)(m, tv, tu+75299, 2)
	a = m.M
	if ty != 0 {
		c = dq
		goto a
	}
	goto aN
aK:
	tK = m.G1
	tL = m.T0[dr].(func(*base.Module, int32, int32, int32) int32)(m, aU, tK+75302, 2)
	a = m.M
	if tL != 0 {
		c = gs
		goto a
	}
	dt = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(dt)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gt
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aU
	tM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = tM + 521948
	xQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = xQ
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	tN = Fn887(m, gu, b+28)
	a = m.M
	if tN != 0 {
		c = dt
		goto a
	}
	tO = m.G1
	tP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	tQ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	tR = *(*int32)(unsafe.Add(a, uint32(tQ)+12))
	tS = m.T0[tR].(func(*base.Module, int32, int32, int32) int32)(m, tP, tO+75299, 2)
	a = m.M
	if tS != 0 {
		c = dt
		goto a
	}
	goto aL
aI:
	t5 = m.G1
	t6 = m.T0[du].(func(*base.Module, int32, int32, int32) int32)(m, aV, t5+75302, 2)
	a = m.M
	if t6 != 0 {
		c = gv
		goto a
	}
	dw = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(dw)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gw
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aV
	t7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t7 + 521948
	xR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = xR
	gz = 44
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + gz
	dx = 16
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + dx
	gA = 28
	t8 = m.G0
	aY = t8 - dx
	m.G0 = aY
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = d + gz
	aZ = m.G2
	G = m.G1
	t9 = Fn900(m, b+gA, G+65383, 21, G+51601, 13, d+24, aZ+100, G+64619, 6, d+gA, aZ+101, G+56196, 7, gx, aZ+102, G+480022, 4, aY+12, aZ+103)
	a = m.M
	m.G0 = aY + dx
	if t9 != 0 {
		c = dw
		goto a
	}
	ua = m.G1
	ub = *(*int32)(unsafe.Add(a, uint32(b)+28))
	uc = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ud = *(*int32)(unsafe.Add(a, uint32(uc)+12))
	ue = m.T0[ud].(func(*base.Module, int32, int32, int32) int32)(m, ub, ua+75299, 2)
	a = m.M
	if ue != 0 {
		c = dw
		goto a
	}
	goto aJ
aG:
	ur = m.G1
	us = m.T0[dy].(func(*base.Module, int32, int32, int32) int32)(m, a0, ur+75302, 2)
	a = m.M
	if us != 0 {
		c = gB
		goto a
	}
	dB = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(dB)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gC
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a0
	ut = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ut + 521948
	xS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = xS
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 44
	dC = 16
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + dC
	gF = 28
	uu = m.G0
	a3 = uu - dC
	m.G0 = a3
	a4 = m.G2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = gD
	dD = 12
	uv = Fn900(m, b+gF, I+63876, 17, I+63893, dD, d+24, a4+104, I+63905, dD, d+gF, a4+105, I+63917, 11, d+32, a4+106, I+480022, 4, a3+dD, a4+94)
	a = m.M
	m.G0 = a3 + dC
	if uv != 0 {
		c = dB
		goto a
	}
	uw = m.G1
	ux = *(*int32)(unsafe.Add(a, uint32(b)+28))
	uy = *(*int32)(unsafe.Add(a, uint32(b)+32))
	uz = *(*int32)(unsafe.Add(a, uint32(uy)+12))
	uA = m.T0[uz].(func(*base.Module, int32, int32, int32) int32)(m, ux, uw+75299, 2)
	a = m.M
	if uA != 0 {
		c = dB
		goto a
	}
	goto aH
aE:
	uN = m.G1
	uO = m.T0[dE].(func(*base.Module, int32, int32, int32) int32)(m, a5, uN+75302, 2)
	a = m.M
	if uO != 0 {
		c = gG
		goto a
	}
	dG = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(dG)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gH
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a5
	dH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dH + 521948
	xT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = xT
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gI
	uP = m.G2
	uQ = Fn865(m, b+28, dH+63229, 25, dH+62883, 10, b+44, uP+86)
	a = m.M
	if uQ != 0 {
		c = dG
		goto a
	}
	uR = m.G1
	uS = *(*int32)(unsafe.Add(a, uint32(b)+28))
	uT = *(*int32)(unsafe.Add(a, uint32(b)+32))
	uU = *(*int32)(unsafe.Add(a, uint32(uT)+12))
	uV = m.T0[uU].(func(*base.Module, int32, int32, int32) int32)(m, uS, uR+75299, 2)
	a = m.M
	if uV != 0 {
		c = dG
		goto a
	}
	goto aF
aC:
	vb = m.G1
	vc = m.T0[dI].(func(*base.Module, int32, int32, int32) int32)(m, a6, vb+75302, 2)
	a = m.M
	if vc != 0 {
		c = gK
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gL
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a6
	dK = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(dK)
	vd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 16
	ve = Fn840(m, b+28, vd+63432, 18)
	a = m.M
	if ve != 0 {
		c = dK
		goto a
	}
	vf = m.G1
	vg = Fn840(m, b+28, vf+75299, 2)
	a = m.M
	if vg != 0 {
		c = dK
		goto a
	}
	goto aD
aA:
	vs = m.G1
	vt = m.T0[dL].(func(*base.Module, int32, int32, int32) int32)(m, a7, vs+75302, 2)
	a = m.M
	if vt != 0 {
		c = gM
		goto a
	}
	dN = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(dN)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gN
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a7
	vu = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = vu + 521948
	xU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = xU
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	vv = Fn891(m, gO, b+28)
	a = m.M
	if vv != 0 {
		c = dN
		goto a
	}
	vw = m.G1
	vx = *(*int32)(unsafe.Add(a, uint32(b)+28))
	vy = *(*int32)(unsafe.Add(a, uint32(b)+32))
	vz = *(*int32)(unsafe.Add(a, uint32(vy)+12))
	vA = m.T0[vz].(func(*base.Module, int32, int32, int32) int32)(m, vx, vw+75299, 2)
	a = m.M
	if vA != 0 {
		c = dN
		goto a
	}
	goto aB
ay:
	vM = m.G1
	vN = m.T0[dO].(func(*base.Module, int32, int32, int32) int32)(m, a8, vM+75302, 2)
	a = m.M
	if vN != 0 {
		c = gP
		goto a
	}
	dQ = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(dQ)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gQ
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a8
	vO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = vO + 521948
	xV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = xV
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	vP = Fn892(m, gR, b+28)
	a = m.M
	if vP != 0 {
		c = dQ
		goto a
	}
	vQ = m.G1
	vR = *(*int32)(unsafe.Add(a, uint32(b)+28))
	vS = *(*int32)(unsafe.Add(a, uint32(b)+32))
	vT = *(*int32)(unsafe.Add(a, uint32(vS)+12))
	vU = m.T0[vT].(func(*base.Module, int32, int32, int32) int32)(m, vR, vQ+75299, 2)
	a = m.M
	if vU != 0 {
		c = dQ
		goto a
	}
	goto az
aw:
	v7 = m.G1
	v8 = m.T0[dR].(func(*base.Module, int32, int32, int32) int32)(m, a9, v7+75302, 2)
	a = m.M
	if v8 != 0 {
		c = gS
		goto a
	}
	dT = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(dT)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gT
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a9
	v9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v9 + 521948
	xW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = xW
	gW = 44
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + gW
	dU = 16
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + dU
	wa = m.G0
	bc = wa - dU
	m.G0 = bc
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = d + 32
	bd = m.G2
	K = m.G1
	wb = Fn900(m, b+28, K+64223, 15, K+63824, 11, d+20, bd+108, K+56936, 19, gU, bd+109, K+63094, 6, d+gW, bd+91, K+480022, 4, bc+12, bd+94)
	a = m.M
	m.G0 = bc + dU
	if wb != 0 {
		c = dT
		goto a
	}
	wc = m.G1
	wd = *(*int32)(unsafe.Add(a, uint32(b)+28))
	we = *(*int32)(unsafe.Add(a, uint32(b)+32))
	wf = *(*int32)(unsafe.Add(a, uint32(we)+12))
	wg = m.T0[wf].(func(*base.Module, int32, int32, int32) int32)(m, wd, wc+75299, 2)
	a = m.M
	if wg != 0 {
		c = dT
		goto a
	}
	goto ax
au:
	ww = m.G1
	wx = m.T0[dV].(func(*base.Module, int32, int32, int32) int32)(m, be, ww+75302, 2)
	a = m.M
	if wx != 0 {
		c = gX
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gY
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = be
	dX = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(dX)
	wy = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 16
	wz = Fn840(m, b+28, wy+63381, 17)
	a = m.M
	if wz != 0 {
		c = dX
		goto a
	}
	wA = m.G1
	wB = Fn840(m, b+28, wA+75299, 2)
	a = m.M
	if wB != 0 {
		c = dX
		goto a
	}
	goto av
as:
	wO = m.G1
	wP = m.T0[dY].(func(*base.Module, int32, int32, int32) int32)(m, bf, wO+75302, 2)
	a = m.M
	if wP != 0 {
		c = gZ
		goto a
	}
	d0 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(d0)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bf
	d1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d1 + 521948
	xX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = xX
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g1
	wQ = m.G2
	wR = Fn865(m, b+28, d1+63100, 19, d1+62883, 10, b+44, wQ+87)
	a = m.M
	if wR != 0 {
		c = d0
		goto a
	}
	wS = m.G1
	wT = *(*int32)(unsafe.Add(a, uint32(b)+28))
	wU = *(*int32)(unsafe.Add(a, uint32(b)+32))
	wV = *(*int32)(unsafe.Add(a, uint32(wU)+12))
	wW = m.T0[wV].(func(*base.Module, int32, int32, int32) int32)(m, wT, wS+75299, 2)
	a = m.M
	if wW != 0 {
		c = d0
		goto a
	}
	goto at
ar:
	w9 = m.G1
	xa = m.T0[d2].(func(*base.Module, int32, int32, int32) int32)(m, bg, w9+75302, 2)
	a = m.M
	if xa != 0 {
		c = g3
		goto a
	}
	d4 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(d4)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bg
	xb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = xb + 521948
	xY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = xY
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 44
	d5 = 16
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + d5
	xc = m.G0
	bj = xc - d5
	m.G0 = bj
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = d + 24
	bk = m.G2
	N = m.G1
	xd = Fn900(m, b+28, N+63804, 20, N+51596, 5, d+36, bk+89, N+63824, 11, g5, bk+108, N+63094, 6, d+40, bk+91, N+480022, 4, bj+12, bk+94)
	a = m.M
	m.G0 = bj + d5
	if xd != 0 {
		c = d4
		goto a
	}
	xe = m.G1
	xf = *(*int32)(unsafe.Add(a, uint32(b)+28))
	xg = *(*int32)(unsafe.Add(a, uint32(b)+32))
	xh = *(*int32)(unsafe.Add(a, uint32(xg)+12))
	xi = m.T0[xh].(func(*base.Module, int32, int32, int32) int32)(m, xf, xe+75299, 2)
	a = m.M
	if xi != 0 {
		c = d4
		goto a
	}
	goto c
	goto c
}
func Fn885(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, t, b, h, i, u, v, w, x, y, z, A, j, k, c, B int32
	var e, l, C, n, o, p, D, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, R, q, S, T, U, V, W, f, r, s, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, d int32
	var ar, as int64
	g = 0
	t = m.G0
	b = t - 48
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, u, h+63158, 21)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	y = m.G2
	z = Fn302(m, b+8, h+52939, 7, i, y+98)
	a = m.M
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if A == g {
		goto b
	}
	d = 1
a:
	m.G0 = b + 48
	return d
b:
	j = i + 8
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	c = *(*int32)(unsafe.Add(a, uint32(z)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if B&128 != 0 {
		goto c
	}
	e = 1
	l = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	n = k & e
	if n != 0 {
		goto d
	}
	o = l + 75293
e:
	if n != 0 {
		goto f
	}
	p = 3
g:
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, C, o, p)
	a = m.M
	if F != 0 {
		d = e
		goto a
	}
	G = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I)+12))
	K = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, H, G+62883, 10)
	a = m.M
	if K != 0 {
		d = e
		goto a
	}
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, N, L+209496, 2)
	a = m.M
	if Q != 0 {
		d = e
		goto a
	}
	R = Fn858(m, j, c)
	a = m.M
	if R != 0 {
		d = e
		goto a
	}
h:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if ag&128 != 0 {
		goto i
	}
	ah = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	al = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, ai, ah+75474, 2)
	a = m.M
	d = al
	goto a
c:
	q = 1
	if k&q != 0 {
		goto j
	}
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+12))
	W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, T, S+75296, 3)
	a = m.M
	if W != 0 {
		d = q
		goto a
	}
j:
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(f)
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 521948
	ar = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	s = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	X = Fn840(m, s, r+62883, 10)
	a = m.M
	if X != 0 {
		d = f
		goto a
	}
	Y = m.G1
	Z = Fn840(m, b+16, Y+209496, 2)
	a = m.M
	if Z != 0 {
		d = f
		goto a
	}
	aa = Fn858(m, j, b+32)
	a = m.M
	if aa != 0 {
		d = f
		goto a
	}
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	af = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, ac, ab+75299, 2)
	a = m.M
	if af == 0 {
		goto h
	}
	d = 1
	goto a
d:
	o = l + 208740
	goto e
f:
	p = 2
	goto g
i:
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	aq = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, an, am+208778, 1)
	a = m.M
	d = aq
	goto a
}
func Fn2465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var w, jm, b, n, y, dL, fs, dM, ft, bw, fu, jn, ba, z, fv, fw int32
	var bx, fx, aL, jo, cl, dN, F, fy, fz, fA, fB, fC, fD, jp, fE, jq int32
	var dO, jr, dP, js, fF, jt, aM, ju, jv, fG, jw, fH, dQ, jx, fI, dR int32
	var fJ, cm, fK, cn, fL, fM, Q, fN, fO, fP, dS, co, fQ, l, cp, by int32
	var bz, p, bA, dT, fR, fS, fT, fU, jy, fV, fW, fX, dU, bb, bc, dV int32
	var dW, dX, aN, dY, bd, fY, cq, cr, jz, jA, fZ, be, jB, jC, jD, jE int32
	var jF, f0, jG, f1, t, jH, cs, dZ, ct, d0, jI, jJ, d1, aO, s, bf int32
	var bB, d2, d3, jK, jL, jM, bC, jN, jO, jP, jQ, cu, f2, f3, jR, f4 int32
	var aP, cv, cw, jS, jT, jU, jV, jW, f5, jX, f6, u, jY, jZ, j0, j1 int32
	var f7, j2, cx, j3, bg, j4, j5, j6, j7, j8, cy, j9, bD, ka, kb, kc int32
	var A, bE, bF, bG, f8, f9, kd, x, aQ, aq, ga, gb, gc, ke, kf, kg int32
	var d4, gd, ge, cz, aR, aS, aT, aU, gf, gg, gh, gi, d5, d6, d7, gj int32
	var bh, ar, B, R, as, aV, kh, gk, gl, d8, gm, ki, kj, kk, kl, km int32
	var kn, ko, kp, kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB, kC int32
	var kD, kE, gn, gp, gq, gr, gs, gt, gu, gv, d9, cA, ea, eb, ec, ed int32
	var ee, ef, eg, eh, ei, C, ej, cB, ek, aW, aX, bH, aY, bI, gw, gx int32
	var kF, kG, el, gy, kH, gz, aZ, kI, bi, kJ, em, kK, cC, kL, a0, en int32
	var gA, kM, gB, eo, gC, kN, kO, kP, kQ, kR, gD, gE, bJ, kS, cD, cE int32
	var kT, a1, ep, gF, eq, gG, kU, gH, er, es, kV, kW, kX, kY, kZ, k0 int32
	var k1, gI, et, gJ, eu, gK, ev, gL, gM, cF, gN, gO, k2, k3, gP, gQ int32
	var ew, bj, bk, cG, gR, gS, cH, gT, k4, k5, bK, bL, bM, bN, bO, bP int32
	var bQ, cI, gU, gV, cJ, gW, gX, bl, bm, bn, bo, bp, bq, br, bs, gY int32
	var k6, k7, k8, gZ, g0, ex, k9, cK, la, a2, ey, g1, lb, g2, ez, g3 int32
	var lc, ld, le, lf, lg, g4, lh, li, g5, g6, lj, cL, bt, lk, cM, cN int32
	var ll, a3, eA, g7, eB, g8, lm, g9, eC, eD, ln, lo, lp, lq, lr, cO int32
	var ha, ls, eE, lt, lu, lv, lw, lx, ly, lz, lA, lB, hb, hc, bR, eF int32
	var lC, cP, lD, a4, eG, hd, lE, he, eH, lF, lG, lH, lI, lJ, G, lK int32
	var H, I, S, T, J, U, eI, hf, cQ, cR, cS, hg, hh, hi, hj, hk int32
	var hl, K, bu, hm, hn, ho, hp, lL, eJ, lM, lN, eK, hq, bv, hr, k int32
	var bS, cT, lO, lP, eL, eM, eN, eO, eP, eQ, eR, hs, ht, r, at, a5 int32
	var lQ, lR, bT, bU, bV, bW, bX, bY, bZ, cU, hu, eS, hv, hw, eT, hx int32
	var q, hy, lS, hz, b0, hA, b1, hB, lT, hC, lU, hD, cV, b2, cW, lV int32
	var lW, eU, eV, eW, eX, eY, eZ, e0, hE, hF, cX, hG, lX, hH, hI, hJ int32
	var b3, b4, e1, lY, cY, lZ, a6, e2, hK, l4, hL, e3, l5, l6, l7, l8 int32
	var l9, D, hM, cZ, hN, hO, c0, hP, hQ, hR, hS, hT, hU, hV, ma, hW int32
	var mb, mc, md, me, c1, mf, hX, hY, hZ, h0, b5, mg, b6, e4, mh, c2 int32
	var mi, a7, e5, h1, mj, h2, e6, mk, ml, mm, mn, h3, c3, c4, c5, c6 int32
	var c7, c8, c9, da, db, dc, dd, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, e7, h4, h5, e8, h6, mo, mp, h7, mq, au, mr, ms, h8, de, h9 int32
	var ia, ib, ic, id, b7, mt, ie, mu, ig, mv, av, mw, e9, mx, L, ih int32
	var ii, my, ij, ik, fa, fb, fc, fd, il, im, fe, in, io, mz, mA, mB int32
	var df, dg, dh, di, ff, ip, iq, ir, is, it, fg, mC, dj, mD, iu, iv int32
	var iw, fh, mE, mF, mG, mH, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG int32
	var iH, iI, iJ, iK, mI, mJ, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch int32
	var fi, iL, mK, dk, dl, dm, aw, dn, do, dp, dq, dr, ds, dt, du, dv int32
	var dw, dx, iM, iN, iO, fj, mL, dy, mM, iP, iQ, iR, mN, o, fk, dz int32
	var j, ax, dA, fl, fm, fn, fo, dB, dC, dD, mO, mP, iS, iT, mQ, mR int32
	var mS, mT, mU, mV, dE, fp, dF, mW, mX, mY, mZ, m0, dG, iU, m1, iV int32
	var v, m2, iW, iX, dH, iY, iZ, a8 int32
	var m3, i0, i1, i2, i3, i4, m4, i5, i6, i7, i8, i9, ci, cj, c, d int64
	var e, f, g, h, i, af, ay, ag, dI, ja, ah, az, jb, ai, aA, N int64
	var aj, dJ, aB, dK, jc, ak, aC, jd, al, aD, O, aE, am, aF, an, aG int64
	var P, aH, ao, aI, ap, aJ, E, aK, m5, m6, m7, m8, m9, na, nb, nc int64
	var nd, ne, nf, ng, nh, ni, nj, nk, nl, nm, nn, no, np, nq, nr, ns int64
	var nt, nu, nv, nw, nx, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, nI int64
	var nJ, nK, nL, je, fq, ck, a9, jf, nM, nN, nO, nP, nQ, nR, nS, nT int64
	var nU, nV, nW, nX, nY, nZ, n0, n1, n2, n3, jg, n4, n5, n6, n7, n8 int64
	var n9, oa, ob, oc, od, oe, of, og, oh, oi, oj, ok, ol, om, on, oo int64
	var op, oq, or, os, ot, ou, ov, ow, ox, oy, oz, oA, oB, oC, oD, oE int64
	var oF, oG, oH, oI, oJ, oK, oL, oM, jh, fr, ji, jj, jk, jl, oN, oO int64
	var oP, oQ, oR, oS, oT, oU, oV, oW, oX, oY int64
	_ = jz
	w = 0
	jm = m.G0
	b = jm - 528
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(w)
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	y = m.Env.Malloc(m, int32(72))
	a = m.M
	if y == w {
		goto aw
	}
	dL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dL {
		dM = dL
		goto ax
	}
	fs = dL + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = fs
	dM = fs
ax:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = n
	ft = -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ft
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = m3
	bw = m.G1
	i0 = *(*int64)(unsafe.Add(a, uint32(bw)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(bw)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(bw)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(bw)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(y)+40)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(bw)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(y)+48)) = i4
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = i4
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = i3
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = i2
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = i1
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = i0
	*(*int32)(unsafe.Add(a, uint32(y)+56)) = ft
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4294967296
	fu = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fu
	jn = *(*int32)(unsafe.Add(a, uint32(l2)))
	if jn != fu {
		goto ay
	}
	if 1073741824 <= dM {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = dM + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ba != 0 {
		goto aA
	}
	fC = 4
aB:
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fD
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fC
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fD
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = 34359738368
	jp = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[13])))
	if fE != 0 {
		dO = fE
		goto aC
	}
	jq = Fn267(m)
	a = m.M
	dO = jq
aC:
	jr = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	js = *(*int32)(unsafe.Add(a, uint32(dO)))
	fF = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[14])))
	if fF != 0 {
		aM = fF
		goto aD
	}
	jt = Fn268(m)
	a = m.M
	aM = jt
aD:
	ju = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	jv = m.T0[ju].(func(*base.Module, int32) int32)(m, js)
	a = m.M
	fG = 8
	ci = *(*int64)(unsafe.Add(a, uint32(aM+fG)))
	cj = ci ^ base.I64_extend_i32_u(jv)
	c = 56
	d = 65280
	e = 40
	f = 16711680
	g = 24
	h = 4278190080
	i = 8
	af = -6364136223846793006
	ay = (cj<<(uint(c)%64) | cj&d<<(uint(e)%64) | (cj&f<<(uint(g)%64) | cj&h<<(uint(i)%64)) | (int64(uint64(ci)>>(uint(i)%64))&h | int64(uint64(ci)>>(uint(g)%64))&f | (int64(uint64(ci)>>(uint(e)%64))&d | int64(uint64(ci)>>(uint(c)%64))))) * af
	ag = 3278503208170049880
	dI = ay<<(uint(c)%64) | ay&d<<(uint(e)%64) | (ay&f<<(uint(g)%64) | ay&h<<(uint(i)%64)) | (int64(uint64(ay)>>(uint(i)%64))&h | int64(uint64(ay)>>(uint(g)%64))&f | (int64(uint64(ay)>>(uint(e)%64))&d | int64(uint64(ay)>>(uint(c)%64)))) ^ cj*ag
	ja = *(*int64)(unsafe.Add(a, uint32(aM)+56))
	ah = dI ^ ja
	az = (ah<<(uint(c)%64) | ah&d<<(uint(e)%64) | (ah&f<<(uint(g)%64) | ah&h<<(uint(i)%64)) | (int64(uint64(ah)>>(uint(i)%64))&h | int64(uint64(ah)>>(uint(g)%64))&f | (int64(uint64(ah)>>(uint(e)%64))&d | int64(uint64(ah)>>(uint(c)%64))))) * af
	jb = *(*int64)(unsafe.Add(a, uint32(aM)+32))
	ai = ah*ag ^ (az<<(uint(c)%64) | az&d<<(uint(e)%64) | (az&f<<(uint(g)%64) | az&h<<(uint(i)%64)) | (int64(uint64(az)>>(uint(i)%64))&h | int64(uint64(az)>>(uint(g)%64))&f | (int64(uint64(az)>>(uint(e)%64))&d | int64(uint64(az)>>(uint(c)%64))))) ^ jb
	aA = (ai<<(uint(c)%64) | ai&d<<(uint(e)%64) | (ai&f<<(uint(g)%64) | ai&h<<(uint(i)%64)) | (int64(uint64(ai)>>(uint(i)%64))&h | int64(uint64(ai)>>(uint(g)%64))&f | (int64(uint64(ai)>>(uint(e)%64))&d | int64(uint64(ai)>>(uint(c)%64))))) * af
	N = aA<<(uint(c)%64) | aA&d<<(uint(e)%64) | (aA&f<<(uint(g)%64) | aA&h<<(uint(i)%64)) | (int64(uint64(aA)>>(uint(i)%64))&h | int64(uint64(aA)>>(uint(g)%64))&f | (int64(uint64(aA)>>(uint(e)%64))&d | int64(uint64(aA)>>(uint(c)%64)))) ^ ai*ag
	aj = *(*int64)(unsafe.Add(a, uint32(aM)))
	dJ = aj ^ -1
	aB = (N<<(uint(c)%64) | N&d<<(uint(e)%64) | (N&f<<(uint(g)%64) | N&h<<(uint(i)%64)) | (int64(uint64(N)>>(uint(i)%64))&h | int64(uint64(N)>>(uint(g)%64))&f | (int64(uint64(N)>>(uint(e)%64))&d | int64(uint64(N)>>(uint(c)%64))))) * dJ
	dK = aj<<(uint(c)%64) | aj&d<<(uint(e)%64) | (aj&f<<(uint(g)%64) | aj&h<<(uint(i)%64)) | (int64(uint64(aj)>>(uint(i)%64))&h | int64(uint64(aj)>>(uint(g)%64))&f | (int64(uint64(aj)>>(uint(e)%64))&d | int64(uint64(aj)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = base.I64_rotl(aB<<(uint(c)%64)|aB&d<<(uint(e)%64)|(aB&f<<(uint(g)%64)|aB&h<<(uint(i)%64))|(int64(uint64(aB)>>(uint(i)%64))&h|int64(uint64(aB)>>(uint(g)%64))&f|(int64(uint64(aB)>>(uint(e)%64))&d|int64(uint64(aB)>>(uint(c)%64))))^N*dK, N)
	jc = *(*int64)(unsafe.Add(a, uint32(aM)+48))
	ak = dI ^ jc
	aC = (ak<<(uint(c)%64) | ak&d<<(uint(e)%64) | (ak&f<<(uint(g)%64) | ak&h<<(uint(i)%64)) | (int64(uint64(ak)>>(uint(i)%64))&h | int64(uint64(ak)>>(uint(g)%64))&f | (int64(uint64(ak)>>(uint(e)%64))&d | int64(uint64(ak)>>(uint(c)%64))))) * af
	jd = *(*int64)(unsafe.Add(a, uint32(aM)+40))
	al = ak*ag ^ (aC<<(uint(c)%64) | aC&d<<(uint(e)%64) | (aC&f<<(uint(g)%64) | aC&h<<(uint(i)%64)) | (int64(uint64(aC)>>(uint(i)%64))&h | int64(uint64(aC)>>(uint(g)%64))&f | (int64(uint64(aC)>>(uint(e)%64))&d | int64(uint64(aC)>>(uint(c)%64))))) ^ jd
	aD = (al<<(uint(c)%64) | al&d<<(uint(e)%64) | (al&f<<(uint(g)%64) | al&h<<(uint(i)%64)) | (int64(uint64(al)>>(uint(i)%64))&h | int64(uint64(al)>>(uint(g)%64))&f | (int64(uint64(al)>>(uint(e)%64))&d | int64(uint64(al)>>(uint(c)%64))))) * af
	O = aD<<(uint(c)%64) | aD&d<<(uint(e)%64) | (aD&f<<(uint(g)%64) | aD&h<<(uint(i)%64)) | (int64(uint64(aD)>>(uint(i)%64))&h | int64(uint64(aD)>>(uint(g)%64))&f | (int64(uint64(aD)>>(uint(e)%64))&d | int64(uint64(aD)>>(uint(c)%64)))) ^ al*ag
	aE = (O<<(uint(c)%64) | O&d<<(uint(e)%64) | (O&f<<(uint(g)%64) | O&h<<(uint(i)%64)) | (int64(uint64(O)>>(uint(i)%64))&h | int64(uint64(O)>>(uint(g)%64))&f | (int64(uint64(O)>>(uint(e)%64))&d | int64(uint64(O)>>(uint(c)%64))))) * dJ
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = base.I64_rotl(aE<<(uint(c)%64)|aE&d<<(uint(e)%64)|(aE&f<<(uint(g)%64)|aE&h<<(uint(i)%64))|(int64(uint64(aE)>>(uint(i)%64))&h|int64(uint64(aE)>>(uint(g)%64))&f|(int64(uint64(aE)>>(uint(e)%64))&d|int64(uint64(aE)>>(uint(c)%64))))^O*dK, O)
	am = dI ^ jd
	aF = (am<<(uint(c)%64) | am&d<<(uint(e)%64) | (am&f<<(uint(g)%64) | am&h<<(uint(i)%64)) | (int64(uint64(am)>>(uint(i)%64))&h | int64(uint64(am)>>(uint(g)%64))&f | (int64(uint64(am)>>(uint(e)%64))&d | int64(uint64(am)>>(uint(c)%64))))) * af
	an = ja ^ (am*ag ^ (aF<<(uint(c)%64) | aF&d<<(uint(e)%64) | (aF&f<<(uint(g)%64) | aF&h<<(uint(i)%64)) | (int64(uint64(aF)>>(uint(i)%64))&h | int64(uint64(aF)>>(uint(g)%64))&f | (int64(uint64(aF)>>(uint(e)%64))&d | int64(uint64(aF)>>(uint(c)%64))))))
	aG = (an<<(uint(c)%64) | an&d<<(uint(e)%64) | (an&f<<(uint(g)%64) | an&h<<(uint(i)%64)) | (int64(uint64(an)>>(uint(i)%64))&h | int64(uint64(an)>>(uint(g)%64))&f | (int64(uint64(an)>>(uint(e)%64))&d | int64(uint64(an)>>(uint(c)%64))))) * af
	P = aG<<(uint(c)%64) | aG&d<<(uint(e)%64) | (aG&f<<(uint(g)%64) | aG&h<<(uint(i)%64)) | (int64(uint64(aG)>>(uint(i)%64))&h | int64(uint64(aG)>>(uint(g)%64))&f | (int64(uint64(aG)>>(uint(e)%64))&d | int64(uint64(aG)>>(uint(c)%64)))) ^ an*ag
	aH = (P<<(uint(c)%64) | P&d<<(uint(e)%64) | (P&f<<(uint(g)%64) | P&h<<(uint(i)%64)) | (int64(uint64(P)>>(uint(i)%64))&h | int64(uint64(P)>>(uint(g)%64))&f | (int64(uint64(P)>>(uint(e)%64))&d | int64(uint64(P)>>(uint(c)%64))))) * dJ
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = base.I64_rotl(aH<<(uint(c)%64)|aH&d<<(uint(e)%64)|(aH&f<<(uint(g)%64)|aH&h<<(uint(i)%64))|(int64(uint64(aH)>>(uint(i)%64))&h|int64(uint64(aH)>>(uint(g)%64))&f|(int64(uint64(aH)>>(uint(e)%64))&d|int64(uint64(aH)>>(uint(c)%64))))^P*dK, P)
	ao = dI ^ jb
	aI = (ao<<(uint(c)%64) | ao&d<<(uint(e)%64) | (ao&f<<(uint(g)%64) | ao&h<<(uint(i)%64)) | (int64(uint64(ao)>>(uint(i)%64))&h | int64(uint64(ao)>>(uint(g)%64))&f | (int64(uint64(ao)>>(uint(e)%64))&d | int64(uint64(ao)>>(uint(c)%64))))) * af
	ap = jc ^ (ao*ag ^ (aI<<(uint(c)%64) | aI&d<<(uint(e)%64) | (aI&f<<(uint(g)%64) | aI&h<<(uint(i)%64)) | (int64(uint64(aI)>>(uint(i)%64))&h | int64(uint64(aI)>>(uint(g)%64))&f | (int64(uint64(aI)>>(uint(e)%64))&d | int64(uint64(aI)>>(uint(c)%64))))))
	aJ = (ap<<(uint(c)%64) | ap&d<<(uint(e)%64) | (ap&f<<(uint(g)%64) | ap&h<<(uint(i)%64)) | (int64(uint64(ap)>>(uint(i)%64))&h | int64(uint64(ap)>>(uint(g)%64))&f | (int64(uint64(ap)>>(uint(e)%64))&d | int64(uint64(ap)>>(uint(c)%64))))) * af
	E = aJ<<(uint(c)%64) | aJ&d<<(uint(e)%64) | (aJ&f<<(uint(g)%64) | aJ&h<<(uint(i)%64)) | (int64(uint64(aJ)>>(uint(i)%64))&h | int64(uint64(aJ)>>(uint(g)%64))&f | (int64(uint64(aJ)>>(uint(e)%64))&d | int64(uint64(aJ)>>(uint(c)%64)))) ^ ap*ag
	aK = (E<<(uint(c)%64) | E&d<<(uint(e)%64) | (E&f<<(uint(g)%64) | E&h<<(uint(i)%64)) | (int64(uint64(E)>>(uint(i)%64))&h | int64(uint64(E)>>(uint(g)%64))&f | (int64(uint64(E)>>(uint(e)%64))&d | int64(uint64(E)>>(uint(c)%64))))) * dJ
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = base.I64_rotl(aK<<(uint(c)%64)|aK&d<<(uint(e)%64)|(aK&f<<(uint(g)%64)|aK&h<<(uint(i)%64))|(int64(uint64(aK)>>(uint(i)%64))&h|int64(uint64(aK)>>(uint(g)%64))&f|(int64(uint64(aK)>>(uint(e)%64))&d|int64(uint64(aK)>>(uint(c)%64))))^E*dK, E)
	Fn293(m, b+392, fG, ba)
	a = m.M
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = m9
	na = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = na
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+18)))
	if fH == 2 {
		goto aE
	}
	dQ = fH
aF:
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+17)))
	if fI == 2 {
		goto aG
	}
	dR = fI
aH:
	if dR&3 == 2 {
		goto C
	}
	fJ = 1
	if dR&fJ != 0 {
		goto C
	}
	if dQ&1 != 0 {
		Q = fJ
		goto D
	}
	cm = m.Env.Malloc(m, int32(8))
	a = m.M
	if cm == 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(cm)+4)) = 73
	fK = m.G1
	*(*int32)(unsafe.Add(a, uint32(cm))) = fK + 53106
	cn = 0
	fL = 1
	b8 = cn
	b9 = fL
	ca = cm
	cb = fK + 493680
	cc = cn
	cd = cn
	ce = cn
	cf = fL
	cg = w
	ch = w
E:
	fi = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if fi == 0 {
		dk = l0
		dl = l1
		dm = l3
		aw = b
		dn = n
		do = b8
		dp = b9
		dq = ca
		dr = cb
		ds = cc
		dt = cd
		du = ce
		dv = cf
		dw = cg
		dx = ch
		goto m
	}
	iL = fi << 3
	if iL+fi == -17 {
		dk = l0
		dl = l1
		dm = l3
		aw = b
		dn = n
		do = b8
		dp = b9
		dq = ca
		dr = cb
		ds = cc
		dt = cd
		du = ce
		dv = cf
		dw = cg
		dx = ch
		goto m
	}
	mK = *(*int32)(unsafe.Add(a, uint32(b)+128))
	m.Env.Free(m, mK-iL+-8)
	a = m.M
	dk = l0
	dl = l1
	dm = l3
	aw = b
	dn = n
	do = b8
	dp = b9
	dq = ca
	dr = cb
	ds = cc
	dt = cd
	du = ce
	dv = cf
	dw = cg
	dx = ch
m:
	Fn1268(m, aw+116)
	a = m.M
	iM = *(*int32)(unsafe.Add(a, uint32(aw)+108))
	iN = *(*int32)(unsafe.Add(a, uint32(aw)+112))
	if iN == 0 {
		goto aJ
	}
	iO = iN
	fj = iM
aK:
	mL = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(fj)))
	mM = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[15])))
	if 0 < mM {
		goto aL
	}
	Fn224(m, dy)
	a = m.M
n:
	iR = iO + -1
	if iR != 0 {
		iO = iR
		fj = fj + 4
		goto aK
	}
aJ:
	mN = *(*int32)(unsafe.Add(a, uint32(aw)+104))
	if mN == 0 {
		goto aM
	}
	m.Env.Free(m, iM)
	a = m.M
aM:
	o = dk
	fk = dl
	dz = dm
	j = aw
	ax = dn
	dA = do
	fr = base.I64_extend_i32_u(du)<<32 | base.I64_extend_i32_u(dt)
	fl = dp
	fm = dq
	fn = dr
	fo = ds
	dB = dv
	dC = dw
	dD = dx
F:
	if dB == -1 {
		goto aN
	}
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(j)+90)))
	*(*uint8)(unsafe.Add(a, uint32(o)+39)) = uint8(mO)
	mP = int32(*(*uint16)(unsafe.Add(a, uint32(j)+88)))
	*(*uint16)(unsafe.Add(a, uint32(o)+37)) = uint16(mP)
	*(*uint8)(unsafe.Add(a, uint32(o)+36)) = uint8(fo)
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = fn
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = fm
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = fl
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = fr
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = dD
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = dA
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = dC
	*(*int32)(unsafe.Add(a, uint32(o))) = dB
	iS = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < iS {
		a8 = j
		goto e
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = iT
	if iT == 0 {
		goto G
	}
	a8 = j
e:
	Fn1261(m, a8+8)
	a = m.M
	m.G0 = a8 + 528
	return
aO:
	Fn193(m, dF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	nY = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = nY
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n0
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n2
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = n3
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = b + 116
	hj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hj {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = hj + 1
aP:
	hk = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = hk
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hk
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = n
	hl = m.G2
	jg = 32
	K = b + 400
	bu = b + 408
	hm = b + 292
	hn = n
	ho = hf
	hp = hh
aQ:
	lL = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if lL == -1 {
		goto aR
	}
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = eJ
	lM = m.Env.PyDict_Next(m, hn, hm, b+320, b+392)
	a = m.M
	if lM == eJ {
		goto aS
	}
	lN = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = lN + -1
	eK = *(*int32)(unsafe.Add(a, uint32(b)+320))
	hq = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < hq {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(eK))) = hq + 1
aT:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+392))
	hr = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < hr {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = hr + 1
aU:
	Fn2521(m, b+392, eK)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+400))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+396))
	cT = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if cT == -1 {
		goto aV
	}
	lO = int32(*(*uint16)(unsafe.Add(a, uint32(b)+429)))
	*(*uint16)(unsafe.Add(a, uint32(b)+468)) = uint16(lO)
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+431)))
	*(*uint8)(unsafe.Add(a, uint32(b)+470)) = uint8(lP)
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+428)))
	eM = *(*int32)(unsafe.Add(a, uint32(b)+424))
	eN = *(*int32)(unsafe.Add(a, uint32(b)+420))
	eO = *(*int32)(unsafe.Add(a, uint32(b)+416))
	eP = *(*int32)(unsafe.Add(a, uint32(b)+412))
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+408))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+404))
	hs = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < hs {
		V = k
		W = eO
		X = eN
		Y = eM
		Z = eL
		aa = eQ
		ab = eP
		ac = cT
		ad = bS
		ae = eR
		goto b
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = ht
	if ht == 0 {
		c3 = bv
		c4 = k
		c5 = eO
		c6 = eN
		c7 = eM
		c8 = eL
		c9 = eQ
		da = eP
		db = cT
		dc = bS
		dd = eR
		goto g
	}
	V = k
	W = eO
	X = eN
	Y = eM
	Z = eL
	aa = eQ
	ab = eP
	ac = cT
	ad = bS
	ae = eR
b:
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	h4 = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < h4 {
		goto I
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = h5
	if h5 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
I:
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if e8 == 0 {
		goto aW
	}
	h6 = e8 << 3
	if h6+e8 != -17 {
		ij = V
		ik = h6
		fa = W
		fb = X
		fc = Y
		fd = Z
		il = aa
		im = ab
		fe = ac
		in = ad
		io = ae
		goto J
	}
aW:
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+470)))
	*(*uint8)(unsafe.Add(a, uint32(b)+394)) = uint8(mo)
	mp = int32(*(*uint16)(unsafe.Add(a, uint32(b)+468)))
	*(*uint16)(unsafe.Add(a, uint32(b)+392)) = uint16(mp)
	iB = V
	iC = W
	iD = X
	iE = Y
	iF = Z
	iG = aa
	iH = ab
	iI = ac
	iJ = ad
	iK = ae
aX:
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+394)))
	*(*uint8)(unsafe.Add(a, uint32(b)+90)) = uint8(mI)
	mJ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+392)))
	*(*uint16)(unsafe.Add(a, uint32(b)+88)) = uint16(mJ)
	dk = l0
	dl = l1
	dm = l3
	aw = b
	dn = n
	do = iB
	dp = iC
	dq = iD
	dr = iE
	ds = iF
	dt = iG
	du = iH
	dv = iI
	dw = iJ
	dx = iK
	goto m
aw:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	Fn194(m, 4, fA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	Fn194(m, 1, aL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	fA = ba << 2
	fB = m.Env.Malloc(m, fA)
	a = m.M
	if fB == 0 {
		goto aZ
	}
	fC = fB
	goto aB
ay:
	z = m.Env.Malloc(m, int32(72))
	a = m.M
	if z == 0 {
		goto aY
	}
	fv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fv {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = fv + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = n
	fw = -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fw
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = m4
	bx = m.G1
	i5 = *(*int64)(unsafe.Add(a, uint32(bx)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(bx)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(bx)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(bx)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(z)+40)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(bx)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(z)+48)) = i9
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = i9
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = i8
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = i7
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = i6
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = i5
	*(*int32)(unsafe.Add(a, uint32(z)+56)) = fw
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	fx = 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fx
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4294967296
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if aL == 0 {
		dN = fx
		goto K
	}
	jo = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cl = m.Env.Malloc(m, aL)
	a = m.M
	if cl == 0 {
		goto a0
	}
	if aL == 0 {
		dN = cl
		goto K
	}
	base.MemoryCopy(m, cl, jo, aL)
	dN = cl
K:
	F = m.Env.Malloc(m, int32(72))
	a = m.M
	if F == 0 {
		goto a1
	}
	fy = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fy {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = fy + 1
a3:
	fz = -1
	*(*int32)(unsafe.Add(a, uint32(F)+56)) = fz
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = aL
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = dN
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = aL
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = -2147483632
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(F))) = fz
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	Fn1261(m, b+48)
	a = m.M
	a8 = b
	goto e
aE:
	dQ = jw
	goto aF
D:
	if ba == 0 {
		hf = dP
		cQ = w
		cR = w
		cS = w
		hg = w
		hh = w
		hi = w
		goto H
	}
	fN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fO = 1
	fP = Q & fO
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	co = b + 429
	fQ = b + 221
	l = b + 400
	cp = dP
	by = w
	bz = w
	p = fN
	bA = w
a4:
	dT = *(*int32)(unsafe.Add(a, uint32(p)+28))
	if uint32(dT) < 2 {
		goto a5
	}
	fR = p + 32
	fS = 0
	fT = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fU = base.B2i32(fP == fS) & base.B2i32(fT != fS)
	if uint32(Q) < 2 {
		bh = cp
		ar = by
		B = fR
		R = fU
		as = bz
		aV = bA
		goto h
	}
	jy = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dU = fT
	bb = fR
	bc = fU
	dV = jy
a6:
	if dU == 0 {
		bh = cp
		ar = by
		B = bb
		R = bc
		as = bz
		aV = bA
		goto h
	}
	dW = by
	dX = bz
	aN = dV
	dY = bA
a7:
	bd = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	fY = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fY {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = fY + 1
a8:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = cq
	cr = m.Env.PyDict_GetItemRef(m, n, bd, b+320)
	a = m.M
	jz = base.B2i32(cr < cq)
	if cr < cq {
		goto a9
	}
	jA = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if cr != 0 {
		goto ba
	}
	fZ = 0
bb:
	cs = fZ
L:
	dZ = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < dZ {
		d0 = dZ
		goto M
	}
	ct = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ct
	if ct != 0 {
		d0 = ct
		goto M
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	d0 = ct
M:
	if cr < cq {
		goto bc
	}
	if cs == 0 {
		gi = d0
		d5 = dW
		d6 = dX
		d7 = dY
		goto N
	}
	jI = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	jJ = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	d1 = jI << 4
	aO = jJ
	s = cs
	bf = dW
	bB = dX
	d2 = dY
bd:
	if d1 == 0 {
		goto be
	}
	d3 = 0
	jK = *(*int32)(unsafe.Add(a, uint32(s)+4))
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(jK)+87)))
	if jL&16 != 0 {
		aR = d3
		aS = bf
		aT = bB
		aU = d2
		goto c
	}
	jM = m.G6
	bC = *(*int32)(unsafe.Add(a, uint32(jM)))
	if 1073741823 < bC {
		goto o
	}
	jN = m.G6
	*(*int32)(unsafe.Add(a, uint32(jN))) = bC + 1
	if bC == 1073741823 {
		goto o
	}
	jO = m.G6
	*(*int32)(unsafe.Add(a, uint32(jO))) = bC
	if bC != 0 {
		goto o
	}
	jP = m.G6
	m.Env.X_Py_Dealloc(m, jP)
	a = m.M
o:
	jQ = *(*int32)(unsafe.Add(a, uint32(aO)))
	switch jQ {
	default:
	case 1:
		goto bf
	case 2:
		goto bg
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aO+4)))
	f2 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < f2 {
		aP = cu
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = f2 + 1
	aP = cu
p:
	cv = m.Env.PyObject_GetItem(m, s, aP)
	a = m.M
	if cv != 0 {
		x = bf
		aQ = bB
		aq = d2
		goto O
	}
	cw = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if cw == 0 {
		goto bh
	}
	jS = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	jU = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[21])))
	if jU == 2 {
		goto bi
	}
	Fn187(m, b+527)
	a = m.M
bi:
	jV = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[22])))
	if jT != jW {
		goto bj
	}
	Fn193(m, cw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	if dQ&1 != 0 {
		goto bk
	}
	fM = 2
bl:
	Q = fM
	goto D
aG:
	dR = jx
	goto aH
bk:
	fM = 3
	goto bl
a:
	eI = p + 72
	if eI != fN+ba*72 {
		cp = H
		by = I
		bz = J
		p = eI
		bA = U
		goto a4
	}
	hf = H
	cQ = I
	cR = S
	cS = T
	hg = J
	hh = eI
	hi = dS
	goto H
q:
	k6 = *(*int32)(unsafe.Add(a, uint32(p)+68))
	k7 = *(*int32)(unsafe.Add(a, uint32(p)+60))
	k8 = *(*int32)(unsafe.Add(a, uint32(p)+64))
	Fn1965(m, b+320, k6+8, k7, k8, l3)
	a = m.M
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+320))
	switch gZ + 1 {
	case 0:
		goto bm
	case 1:
		goto bn
	default:
	}
	lt = int32(*(*uint16)(unsafe.Add(a, uint32(b)+357)))
	*(*uint16)(unsafe.Add(a, uint32(b)+88)) = uint16(lt)
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+359)))
	*(*uint8)(unsafe.Add(a, uint32(b)+90)) = uint8(lu)
	jf = *(*int64)(unsafe.Add(a, uint32(b)+336))
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+356)))
	lw = *(*int32)(unsafe.Add(a, uint32(b)+352))
	lx = *(*int32)(unsafe.Add(a, uint32(b)+348))
	ly = *(*int32)(unsafe.Add(a, uint32(b)+344))
	lz = *(*int32)(unsafe.Add(a, uint32(b)+332))
	lA = *(*int32)(unsafe.Add(a, uint32(b)+328))
	lB = *(*int32)(unsafe.Add(a, uint32(b)+324))
	b8 = lA
	b9 = ly
	ca = lx
	cb = lw
	cc = lv
	cd = base.I32_wrap_i64(jf)
	ce = base.I32_wrap_i64(int64(uint64(jf) >> 32))
	cf = gZ
	cg = lB
	ch = lz
	goto E
P:
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	H = bj
	I = bk
	S = aW
	T = aX
	J = aY
	U = aZ
	goto a
bo:
	if 1073741823 < cH {
		H = bj
		I = bk
		S = aW
		T = aX
		J = aY
		U = aZ
		goto a
	}
	gY = cH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gY
	if gY != 0 {
		H = bj
		I = bk
		S = aW
		T = aX
		J = aY
		U = aZ
		goto a
	}
	goto P
d:
	b8 = bl
	b9 = bm
	ca = bn
	cb = bo
	cc = bp
	cd = base.I32_wrap_i64(a9)
	ce = base.I32_wrap_i64(int64(uint64(a9) >> 32))
	cf = bq
	cg = br
	ch = bs
	goto E
r:
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+498)) = uint8(gw)
	gx = int32(*(*uint16)(unsafe.Add(a, uint32(cB))))
	*(*uint16)(unsafe.Add(a, uint32(b)+496)) = uint16(gx)
	*(*uint8)(unsafe.Add(a, uint32(b)+290)) = uint8(gw)
	*(*uint16)(unsafe.Add(a, uint32(b)+288)) = uint16(gx)
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bH
	kF = *(*int32)(unsafe.Add(a, uint32(bI+16)))
	kG = *(*int32)(unsafe.Add(a, uint32(bI+20)))
	Fn1960(m, b+128, kF, kG)
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(p)+56))
	gy = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < gy {
		gz = el
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(el))) = gy + 1
	kH = *(*int32)(unsafe.Add(a, uint32(p)+56))
	gz = kH
bp:
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = gz
	kI = *(*int32)(unsafe.Add(a, uint32(p)+68))
	Fn1876(m, b+192, kI+8, b+304, l3)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(b)+192))
	switch bi + 1 {
	case 0:
		goto bq
	case 1:
		goto br
	default:
	}
	k4 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+229)))
	*(*uint16)(unsafe.Add(a, uint32(b)+88)) = uint16(k4)
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+231)))
	*(*uint8)(unsafe.Add(a, uint32(b)+90)) = uint8(k5)
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+228)))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+224))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+220))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+216))
	ck = *(*int64)(unsafe.Add(a, uint32(b)+208))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+204))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+200))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+196))
	cI = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = aZ
	if cI == 0 {
		goto s
	}
	gU = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < gU {
		goto s
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = gV
	if gV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
s:
	cJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if bH != 0 {
		goto bs
	}
	if 1073741823 < cJ {
		bl = bP
		a9 = ck
		bm = bN
		bn = bM
		bo = bL
		bp = bK
		bq = bi
		br = bQ
		bs = bO
		goto d
	}
	gW = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gW
	if gW == 0 {
		goto Q
	}
	bl = bP
	a9 = ck
	bm = bN
	bn = bM
	bo = bL
	bp = bK
	bq = bi
	br = bQ
	bs = bO
	goto d
t:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+498)) = uint8(eh)
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(cA))))
	*(*uint16)(unsafe.Add(a, uint32(b)+496)) = uint16(ei)
	*(*uint8)(unsafe.Add(a, uint32(b)+290)) = uint8(eh)
	*(*uint16)(unsafe.Add(a, uint32(b)+288)) = uint16(ei)
	*(*uint16)(unsafe.Add(a, uint32(b)+88)) = uint16(ei)
	*(*uint8)(unsafe.Add(a, uint32(b)+90)) = uint8(eh)
	bl = d9
	a9 = fq
	bm = ea
	bn = eb
	bo = ec
	bp = ed
	bq = ee
	br = ef
	bs = eg
	goto d
R:
	d9 = gn
	cA = gp
	fq = je
	ea = gq
	eb = gr
	ec = gs
	ed = gt
	ee = gu
	ef = p
	eg = gv
	goto t
bc:
	kx = int32(*(*uint16)(unsafe.Add(a, uint32(fQ))))
	*(*uint16)(unsafe.Add(a, uint32(b)+288)) = uint16(kx)
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(fQ)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+290)) = uint8(ky)
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+220)))
	kA = *(*int32)(unsafe.Add(a, uint32(b)+216))
	kB = *(*int32)(unsafe.Add(a, uint32(b)+212))
	kC = *(*int32)(unsafe.Add(a, uint32(b)+208))
	nL = *(*int64)(unsafe.Add(a, uint32(b)+200))
	kD = *(*int32)(unsafe.Add(a, uint32(b)+196))
	kE = *(*int32)(unsafe.Add(a, uint32(b)+192))
	gn = kE
	gp = b + 288
	je = nL
	gq = kC
	gr = kB
	gs = kA
	gt = kz
	gu = 1
	gv = kD
	goto R
h:
	if R != 0 {
		goto q
	}
	Fn613(m, b+392, B, n)
	a = m.M
	kh = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if kh != 0 {
		goto bt
	}
	gk = *(*int32)(unsafe.Add(a, uint32(b)+396))
	if gk == 0 {
		goto q
	}
	Fn1875(m, b+392, gk)
	a = m.M
	gl = *(*int32)(unsafe.Add(a, uint32(b)+400))
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+396))
	gm = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if gm != -1 {
		goto bu
	}
	if d8 == 2 {
		goto q
	}
	C = gl
	ej = bh
	cB = b + 304
	ek = ar
	aW = B
	aX = R
	bH = d8
	aY = as
	bI = B
	goto r
a5:
	fV = p + 32
	fW = 0
	fX = base.B2i32(fP == fW) & base.B2i32(dT != fW)
	if uint32(Q) < 2 {
		bh = cp
		ar = by
		B = fV
		R = fX
		as = bz
		aV = bA
		goto h
	}
	dU = dT
	bb = fV
	bc = fX
	dV = p + 4
	goto a6
bv:
	bh = gi
	ar = d5
	B = bb
	R = bc
	as = d6
	aV = d7
	goto h
a9:
	be = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if be == 0 {
		goto bw
	}
	jB = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(be)+4))
	jD = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[21])))
	if jD == 2 {
		goto bx
	}
	Fn187(m, b+527)
	a = m.M
bx:
	jE = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[22])))
	if jC == jF {
		goto by
	}
	f0 = 0
	jG = m.G0
	f1 = 48
	t = jG - f1
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = be
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+8)) = uint8(f0)
	*(*uint8)(unsafe.Add(a, uint32(t)+36)) = uint8(f0)
	jH = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+47)) = uint8(jH)
	Fn3039(m, t+36, t+47)
	a = m.M
	nb = *(*int64)(unsafe.Add(a, uint32(t)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(l))) = ne
	m.G0 = t + f1
	nf = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ni
	cs = be
	goto L
ba:
	fZ = jA
	goto bb
by:
	Fn193(m, be)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	Fn189(m, b+192)
	a = m.M
	cs = be
	goto L
N:
	gj = aN + 24
	if gj != dV+dU*24 {
		dW = d5
		dX = d6
		aN = gj
		dY = d7
		goto a7
	}
	goto bv
bz:
	gi = gh
	d5 = aS
	d6 = aT
	d7 = aU
	goto N
c:
	gf = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gf {
		goto S
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gg
	if gg != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
S:
	gh = aO + 16
	if aR != 0 {
		d1 = d1 + -16
		aO = gh
		s = aR
		bf = aS
		bB = aT
		d2 = aU
		goto bd
	}
	goto bz
O:
	ga = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ga {
		goto T
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gb
	if gb != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
T:
	if cv == 0 {
		goto bA
	}
	aR = cv
	aS = x
	aT = aQ
	aU = aq
	goto c
bB:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	kd = m.G1
	Fn167(m, kd+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
be:
	f7 = b + 288
	j2 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(j2)+84))
	if cx&268435456 == 0 {
		goto bD
	}
	C = s
	ej = aO
	cB = f7
	ek = bf
	aW = bb
	aX = bc
	bH = 0
	aY = bB
	bI = aN
	goto r
bg:
	nk = int64(*(*uint32)(unsafe.Add(a, uint32(aO+4))))
	f4 = m.Env.PyLong_FromLongLong(m, 0-nk)
	a = m.M
	if f4 == 0 {
		goto bC
	}
	aP = f4
	goto p
bf:
	nj = int64(*(*uint32)(unsafe.Add(a, uint32(aO+4))))
	f3 = m.Env.PyLong_FromUnsignedLongLong(m, nj)
	a = m.M
	if f3 != 0 {
		aP = f3
		goto p
	}
	jR = m.G1
	Fn167(m, jR+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+336))
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+340))
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+344))
	x = j1
	aQ = jZ
	aq = j0
	goto O
bh:
	Fn189(m, b+320)
	a = m.M
	goto U
bj:
	f5 = 0
	jX = m.G0
	f6 = 48
	u = jX - f6
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = cw
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+8)) = uint8(f5)
	*(*uint8)(unsafe.Add(a, uint32(u)+36)) = uint8(f5)
	jY = 1
	*(*uint8)(unsafe.Add(a, uint32(u)+47)) = uint8(jY)
	Fn3039(m, u+36, u+47)
	a = m.M
	nl = *(*int64)(unsafe.Add(a, uint32(u)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(l))) = no
	m.G0 = u + f6
	np = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ns
	goto U
bD:
	j3 = m.G6
	bg = *(*int32)(unsafe.Add(a, uint32(j3)))
	if 1073741823 < bg {
		cy = cx
		goto u
	}
	j4 = m.G6
	*(*int32)(unsafe.Add(a, uint32(j4))) = bg + 1
	if bg == 1073741823 {
		cy = cx
		goto u
	}
	j5 = m.G6
	*(*int32)(unsafe.Add(a, uint32(j5))) = bg
	if bg != 0 {
		cy = cx
		goto u
	}
	j6 = m.G6
	m.Env.X_Py_Dealloc(m, j6)
	a = m.M
	j7 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+84))
	cy = j8
u:
	if cy&536870912 != 0 {
		C = s
		ej = bg
		cB = f7
		ek = bf
		aW = bb
		aX = bc
		bH = 1
		aY = bB
		bI = aN
		goto r
	}
	j9 = m.G14
	bD = *(*int32)(unsafe.Add(a, uint32(j9)))
	if 1073741823 < bD {
		goto v
	}
	ka = m.G14
	*(*int32)(unsafe.Add(a, uint32(ka))) = bD + 1
	if bD == 1073741823 {
		goto v
	}
	kb = m.G14
	*(*int32)(unsafe.Add(a, uint32(kb))) = bD
	if bD != 0 {
		goto v
	}
	kc = m.G14
	m.Env.X_Py_Dealloc(m, kc)
	a = m.M
v:
	A = m.Env.Malloc(m, int32(72))
	a = m.M
	if A == 0 {
		goto bB
	}
	bE = *(*int32)(unsafe.Add(a, uint32(s)))
	if bE < 1073741824 {
		goto bE
	}
	bF = m.G1
	nt = *(*int64)(unsafe.Add(a, uint32(bF)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(bF)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(bF)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(bF)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(bF)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(l))) = nx
w:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = s
	f8 = -1
	*(*int32)(unsafe.Add(a, uint32(A))) = f8
	nD = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = nD
	nE = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = nF
	nG = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(A)+32)) = nG
	nH = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(A)+40)) = nH
	nI = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(A)+48)) = nI
	*(*int32)(unsafe.Add(a, uint32(A)+56)) = f8
	f9 = 1
	d9 = A
	cA = b + 288
	fq = E
	ea = Q
	eb = bf
	ec = bb
	ed = bc
	ee = 0
	ef = f9
	eg = f9
	goto t
bE:
	*(*int32)(unsafe.Add(a, uint32(s))) = bE + 1
	bG = m.G1
	ny = *(*int64)(unsafe.Add(a, uint32(bG)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(l))) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(bG)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(bG)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = nA
	nB = *(*int64)(unsafe.Add(a, uint32(bG)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(bG)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = nC
	if bE == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bE
	if bE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto w
bA:
	if aQ == 0 {
		aR = cv
		aS = x
		aT = aQ
		aU = aq
		goto c
	}
	if aq == 0 {
		goto bF
	}
	gc = *(*int32)(unsafe.Add(a, uint32(x)))
	if gc == 0 {
		goto bG
	}
	m.T0[gc].(func(*base.Module, int32))(m, aq)
	a = m.M
bG:
	ke = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if ke == 0 {
		aR = d3
		aS = x
		aT = aQ
		aU = aq
		goto c
	}
	m.Env.Free(m, aq)
	a = m.M
	aR = d3
	aS = x
	aT = aQ
	aU = aq
	goto c
bF:
	kf = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[15])))
	if 0 < kg {
		goto bH
	}
	Fn224(m, x)
	a = m.M
	cz = 0
x:
	aR = 0
	aS = x
	aT = aQ
	aU = cz
	goto c
bH:
	d4 = 0
	gd = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gd {
		cz = d4
		goto x
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ge
	if ge != 0 {
		cz = d4
		goto x
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	cz = d4
	goto x
bu:
	kq = int32(*(*uint16)(unsafe.Add(a, uint32(co))))
	*(*uint16)(unsafe.Add(a, uint32(b)+304)) = uint16(kq)
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(co)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+306)) = uint8(kr)
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(b)+428)))
	kt = *(*int32)(unsafe.Add(a, uint32(b)+424))
	ku = *(*int32)(unsafe.Add(a, uint32(b)+420))
	kv = *(*int32)(unsafe.Add(a, uint32(b)+416))
	nK = *(*int64)(unsafe.Add(a, uint32(b)+408))
	kw = *(*int32)(unsafe.Add(a, uint32(b)+404))
	d9 = gl
	cA = b + 304
	fq = nK
	ea = kv
	eb = ku
	ec = kt
	ed = ks
	ee = gm
	ef = d8
	eg = kw
	goto t
bt:
	ki = int32(*(*uint16)(unsafe.Add(a, uint32(co))))
	*(*uint16)(unsafe.Add(a, uint32(b)+304)) = uint16(ki)
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(co)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+306)) = uint8(kj)
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+428)))
	kl = *(*int32)(unsafe.Add(a, uint32(b)+424))
	km = *(*int32)(unsafe.Add(a, uint32(b)+420))
	kn = *(*int32)(unsafe.Add(a, uint32(b)+416))
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+408))
	ko = *(*int32)(unsafe.Add(a, uint32(b)+404))
	kp = *(*int32)(unsafe.Add(a, uint32(b)+400))
	gn = kp
	gp = b + 304
	je = nJ
	gq = kn
	gr = km
	gs = kl
	gt = kk
	gu = 1
	gv = ko
	goto R
V:
	cG = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = aZ
	if cG == 0 {
		goto y
	}
	gR = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < gR {
		goto y
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = gS
	if gS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
y:
	cH = *(*int32)(unsafe.Add(a, uint32(C)))
	if bH != 0 {
		goto bo
	}
	if 1073741823 < cH {
		H = bj
		I = bk
		S = aW
		T = aX
		J = aY
		U = aZ
		goto a
	}
	gT = cH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gT
	if gT != 0 {
		H = bj
		I = bk
		S = aW
		T = aX
		J = aY
		U = aZ
		goto a
	}
	goto P
br:
	gD = *(*int32)(unsafe.Add(a, uint32(b)+196))
	gE = *(*int32)(unsafe.Add(a, uint32(b)+200))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+204))
	kS = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if uint32(bJ) <= uint32(kS-cD) {
		goto bI
	}
	cE = b + 116
	kT = m.G0
	a1 = kT - 16
	m.G0 = a1
	ep = bJ + cD
	if uint32(bJ) <= uint32(ep) {
		goto bJ
	}
	gF = 0
	Fn257(m, gF, gF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+196))
	em = *(*int32)(unsafe.Add(a, uint32(b)+112))
	kK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if em != kK {
		goto W
	}
	cC = b + 104
	kL = m.G0
	a0 = kL - 16
	m.G0 = a0
	en = 4
	gA = *(*int32)(unsafe.Add(a, uint32(cC)))
	kM = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	gB = gA << 1
	if uint32(en) < uint32(gB) {
		goto bK
	}
	eo = en
bL:
	gC = 4
	Fn3040(m, a0+en, gA, kM, eo, gC, gC)
	a = m.M
	kN = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if kN != 1 {
		goto bM
	}
	kO = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	kP = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	Fn257(m, kO, kP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	kR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(kR+em<<2))) = kJ
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = em + 1
	bj = ej
	bk = ek
	goto V
bK:
	eo = gB
	goto bL
bM:
	kQ = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	*(*int32)(unsafe.Add(a, uint32(cC))) = eo
	*(*int32)(unsafe.Add(a, uint32(cC)+4)) = kQ
	m.G0 = a0 + 16
	goto W
X:
	if gD == 0 {
		goto bN
	}
	m.Env.Free(m, gE)
	a = m.M
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ew
	bj = ew
	bk = gD
	goto V
Y:
	gJ = 72
	eu = gE
	gK = et
	ev = gI + et*gJ
	gL = bJ * gJ
bO:
	gM = b + 392
	cF = 72
	base.MemoryCopy(m, gM, eu, cF)
	gN = b + 320
	gO = 1
	k2 = *(*int32)(unsafe.Add(a, uint32(p)+60))
	k3 = *(*int32)(unsafe.Add(a, uint32(p)+64))
	Fn1963(m, gN, bI, gM, dS&gO, k2, k3)
	a = m.M
	base.MemoryCopy(m, ev, gN, cF)
	gP = gK + gO
	gQ = gL + -72
	if gQ != 0 {
		eu = eu + cF
		gK = gP
		ev = ev + cF
		gL = gQ
		goto bO
	}
	ew = gP
	goto X
bI:
	if bJ == 0 {
		ew = cD
		goto X
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	gI = k1
	et = cD
	goto Y
bP:
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	gI = kZ
	et = k0
	goto Y
bJ:
	eq = 4
	gG = *(*int32)(unsafe.Add(a, uint32(cE)))
	kU = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	gH = gG << 1
	if uint32(ep) < uint32(gH) {
		goto bQ
	}
	er = ep
bR:
	if uint32(er) < uint32(eq) {
		goto bS
	}
	es = er
bT:
	Fn259(m, a1+eq, gG, kU, es, 8, 72)
	a = m.M
	kV = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if kV != 1 {
		goto bU
	}
	kW = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	kX = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	Fn257(m, kW, kX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	er = gH
	goto bR
bS:
	es = eq
	goto bT
bU:
	kY = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	*(*int32)(unsafe.Add(a, uint32(cE))) = es
	*(*int32)(unsafe.Add(a, uint32(cE)+4)) = kY
	m.G0 = a1 + 16
	goto bP
Q:
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	bl = bP
	a9 = ck
	bm = bN
	bn = bM
	bo = bL
	bp = bK
	bq = bi
	br = bQ
	bs = bO
	goto d
bs:
	if 1073741823 < cJ {
		bl = bP
		a9 = ck
		bm = bN
		bn = bM
		bo = bL
		bp = bK
		bq = bi
		br = bQ
		bs = bO
		goto d
	}
	gX = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gX
	if gX != 0 {
		bl = bP
		a9 = ck
		bm = bN
		bn = bM
		bo = bL
		bp = bK
		bq = bi
		br = bQ
		bs = bO
		goto d
	}
	goto Q
Z:
	Fn1966(m, b+176, hb)
	a = m.M
	hc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hc {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = hc + 1
bV:
	bR = m.G1
	nM = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = nN
	nO = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = nO
	nP = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(l))) = nQ
	eF = *(*int32)(unsafe.Add(a, uint32(b)+124))
	lC = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if eF != lC {
		goto aa
	}
	cP = b + 116
	lD = m.G0
	a4 = lD - 16
	m.G0 = a4
	eG = 4
	hd = *(*int32)(unsafe.Add(a, uint32(cP)))
	lE = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	he = hd << 1
	if uint32(eG) < uint32(he) {
		goto bW
	}
	eH = eG
bX:
	Fn259(m, a4+eG, hd, lE, eH, 8, 72)
	a = m.M
	lF = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if lF != 1 {
		goto bY
	}
	lG = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	lH = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	Fn257(m, lG, lH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	hb = B
	goto Z
bn:
	lj = *(*int32)(unsafe.Add(a, uint32(b)+324))
	cL = *(*int32)(unsafe.Add(a, uint32(b)+328))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+332))
	lk = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if uint32(bt) <= uint32(lk-cM) {
		goto bZ
	}
	cN = b + 116
	ll = m.G0
	a3 = ll - 16
	m.G0 = a3
	eA = bt + cM
	if uint32(bt) <= uint32(eA) {
		goto b0
	}
	g7 = 0
	Fn257(m, g7, g7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if g0 == 0 {
		goto b1
	}
	ex = *(*int32)(unsafe.Add(a, uint32(b)+112))
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ex != k9 {
		goto ac
	}
	cK = b + 104
	la = m.G0
	a2 = la - 16
	m.G0 = a2
	ey = 4
	g1 = *(*int32)(unsafe.Add(a, uint32(cK)))
	lb = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	g2 = g1 << 1
	if uint32(ey) < uint32(g2) {
		goto b2
	}
	ez = ey
b3:
	g3 = 4
	Fn3040(m, a2+ey, g1, lb, ez, g3, g3)
	a = m.M
	lc = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if lc != 1 {
		goto b4
	}
	ld = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	le = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	Fn257(m, ld, le)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	if base.B2i32(uint32(fO) < uint32(Q))&dS == 0 {
		goto ab
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(p)+28))
	if uint32(g4) < 2 {
		goto b5
	}
	lh = *(*int32)(unsafe.Add(a, uint32(p)+4))
	li = *(*int32)(unsafe.Add(a, uint32(p)+8))
	g5 = li
	g6 = lh
b6:
	if g6 == 0 {
		goto ab
	}
	hb = g5
	goto Z
ac:
	lg = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(lg+ex<<2))) = g0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ex + 1
	H = bh
	I = ar
	S = B
	T = R
	J = as
	U = aV
	goto a
b2:
	ez = g2
	goto b3
b4:
	lf = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	*(*int32)(unsafe.Add(a, uint32(cK))) = ez
	*(*int32)(unsafe.Add(a, uint32(cK)+4)) = lf
	m.G0 = a2 + 16
	goto ac
b5:
	g5 = p + 4
	g6 = g4
	goto b6
z:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eE + bt
	if lj == 0 {
		H = cL
		I = ar
		S = B
		T = R
		J = as
		U = aV
		goto a
	}
	m.Env.Free(m, cL)
	a = m.M
	H = cL
	I = ar
	S = B
	T = R
	J = as
	U = aV
	goto a
ad:
	ha = bt * 72
	if ha == 0 {
		eE = cO
		goto z
	}
	ls = *(*int32)(unsafe.Add(a, uint32(b)+120))
	base.MemoryCopy(m, ls+cO*72, cL, ha)
	eE = cO
	goto z
bZ:
	if bt == 0 {
		eE = cM
		goto z
	}
	cO = cM
	goto ad
b7:
	lr = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cO = lr
	goto ad
b0:
	eB = 4
	g8 = *(*int32)(unsafe.Add(a, uint32(cN)))
	lm = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	g9 = g8 << 1
	if uint32(eA) < uint32(g9) {
		goto b8
	}
	eC = eA
b9:
	if uint32(eC) < uint32(eB) {
		goto ca
	}
	eD = eC
cb:
	Fn259(m, a3+eB, g8, lm, eD, 8, 72)
	a = m.M
	ln = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if ln != 1 {
		goto cc
	}
	lo = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	lp = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	Fn257(m, lo, lp)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	eC = g9
	goto b9
ca:
	eD = eB
	goto cb
cc:
	lq = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	*(*int32)(unsafe.Add(a, uint32(cN))) = eD
	*(*int32)(unsafe.Add(a, uint32(cN)+4)) = lq
	m.G0 = a3 + 16
	goto b7
aa:
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	G = lJ + eF*72
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(G))) = -1
	nR = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(G)+56)) = nS
	lK = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(G)+64)) = lK
	nT = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(G)+32)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(G)+40)) = nW
	nX = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(G)+48)) = nX
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eF + 1
	H = bh
	I = ar
	S = B
	T = R
	J = as
	U = aV
	goto a
bW:
	eH = he
	goto bX
bY:
	lI = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	*(*int32)(unsafe.Add(a, uint32(cP))) = eH
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = lI
	m.G0 = a4 + 16
	goto aa
A:
	ff = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ff == 0 {
		goto cd
	}
	ip = *(*int32)(unsafe.Add(a, uint32(b)+120))
	iq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ir = *(*int32)(unsafe.Add(a, uint32(b)+108))
	is = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if is == 0 {
		goto ce
	}
	it = is
	fg = ir
cf:
	mC = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(fg)))
	mD = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[15])))
	if 0 < mD {
		goto cg
	}
	Fn224(m, dj)
	a = m.M
B:
	iw = it + -1
	if iw != 0 {
		it = iw
		fg = fg + 4
		goto cf
	}
ce:
	fh = 0
	mE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if mE == fh {
		ix = ip
		iy = fh
		iz = iq
		iA = ff
		goto ae
	}
	m.Env.Free(m, ir)
	a = m.M
	o = l0
	fk = l1
	dz = l3
	j = b
	ax = n
	dA = ip
	fr = 0
	fl = df
	fm = dg
	fn = dh
	fo = di
	dB = fh
	dC = iq
	dD = ff
	goto F
J:
	mz = *(*int32)(unsafe.Add(a, uint32(b)+192))
	m.Env.Free(m, mz-ik+-8)
	a = m.M
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+470)))
	*(*uint8)(unsafe.Add(a, uint32(b)+394)) = uint8(mA)
	mB = int32(*(*uint16)(unsafe.Add(a, uint32(b)+468)))
	*(*uint16)(unsafe.Add(a, uint32(b)+392)) = uint16(mB)
	if fe != -1 {
		iB = ij
		iC = fa
		iD = fb
		iE = fc
		iF = fd
		iG = il
		iH = im
		iI = fe
		iJ = in
		iK = io
		goto aX
	}
	df = fa
	dg = fb
	dh = fc
	di = fd
	goto A
af:
	e9 = m.G1
	mx = m.G0
	L = mx - 32
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(L))) = e9 + 461977
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = e9 + 495508
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = b + 527
	ih = m.G2
	jh = 32
	ii = 8
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = base.I64_extend_i32_u(ih+28)<<(uint(jh)%64) | base.I64_extend_i32_u(L+ii)
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = base.I64_extend_i32_u(ih+ii)<<(uint(jh)%64) | base.I64_extend_i32_u(L)
	my = m.G1
	Fn217(m, my+3518, L+16, e9+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	ig = m.G1
	mv = m.G0
	av = mv - 32
	m.G0 = av
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = ig + 50908
	mw = 1
	*(*uint16)(unsafe.Add(a, uint32(av)+28)) = uint16(mw)
	*(*int32)(unsafe.Add(a, uint32(av)+24)) = ig + 495620
	*(*int32)(unsafe.Add(a, uint32(av)+20)) = av + 12
	Fn2772(m, av+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	mt = *(*int32)(unsafe.Add(a, uint32(b)+296))
	ie = *(*int32)(unsafe.Add(a, uint32(b)+288))
	mu = *(*int32)(unsafe.Add(a, uint32(ie)+8))
	if mt == mu {
		hn = ie
		ho = k
		hp = b7
		goto aQ
	}
	goto ch
ag:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	b7 = id
	goto f
ah:
	ms = *(*int32)(unsafe.Add(a, uint32(b)+120))
	h8 = 72
	base.MemoryCopy(m, ms+e4*h8, b+320, h8)
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e4 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = b1
	Fn1887(m, b+304)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(r)))
	if at != 0 {
		goto ci
	}
	if 1073741823 < de {
		goto i
	}
	h9 = de + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = h9
	if h9 == 0 {
		goto ai
	}
i:
	ib = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ib {
		b7 = b1
		goto f
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ic
	if ic != 0 {
		b7 = b1
		goto f
	}
	id = b1
	goto ag
cj:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	h7 = m.G1
	mq = m.G0
	au = mq - 32
	m.G0 = au
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = h7 + 50868
	mr = 1
	*(*uint16)(unsafe.Add(a, uint32(au)+28)) = uint16(mr)
	*(*int32)(unsafe.Add(a, uint32(au)+24)) = h7 + 495604
	*(*int32)(unsafe.Add(a, uint32(au)+20)) = au + 12
	Fn2772(m, au+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
	V = c4
	W = c5
	X = c6
	Y = c7
	Z = c8
	aa = c9
	ab = da
	ac = db
	ad = dc
	ae = dd
	goto b
cm:
	h3 = cU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = h3
	if h3 != 0 {
		V = r
		W = bW
		X = bV
		Y = bU
		Z = bT
		aa = bY
		ab = bX
		ac = a5
		ad = at
		ae = bZ
		goto b
	}
	c3 = k
	c4 = r
	c5 = bW
	c6 = bV
	c7 = bU
	c8 = bT
	c9 = bY
	da = bX
	db = a5
	dc = at
	dd = bZ
	goto g
cn:
	if bS != 1 {
		goto co
	}
	q = m.Env.Malloc(m, int32(72))
	a = m.M
	if q == 0 {
		goto cl
	}
	hy = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hy {
		hz = a5
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = hy + 1
	lS = *(*int32)(unsafe.Add(a, uint32(q)+68))
	hz = lS
cp:
	b0 = m.G1
	n4 = *(*int64)(unsafe.Add(a, uint32(b0)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(K))) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(b0)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(b0)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(b0)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(b0)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(K)+32)) = n8
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = k
	hA = -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hA
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = oa
	ob = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = oc
	od = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = od
	oe = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(q)+48)) = oe
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = hA
	b1 = q + 72
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = q
	of = *(*int64)(unsafe.Add(a, uint32(q)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = of
	og = *(*int64)(unsafe.Add(a, uint32(q)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = og
	oh = *(*int64)(unsafe.Add(a, uint32(q)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ok
	ol = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ol
	hB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hB {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = hB + 1
cq:
	Fn349(m, b+472, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+484)) = 4294967296
	lT = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if lT == -1 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = b + 472
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = base.I64_extend_i32_u(hl+46)<<(uint(jg)%64) | base.I64_extend_i32_u(b+512)
	hC = m.G1
	lU = Fn306(m, b+484, hC+518148, hC+3861, b+496)
	a = m.M
	if lU == 0 {
		goto aj
	}
	goto af
aS:
	eS = *(*int32)(unsafe.Add(a, uint32(b)+288))
	hv = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < hv {
		goto ak
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = hw
	if hw != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
ak:
	eT = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if eT == 0 {
		df = Q
		dg = cQ
		dh = cR
		di = cS
		goto A
	}
	hx = eT << 3
	if hx+eT == -17 {
		df = Q
		dg = cQ
		dh = cR
		di = cS
		goto A
	}
	ij = ho
	ik = hx
	fa = Q
	fb = cQ
	fc = cR
	fd = cS
	il = hm
	im = hg
	fe = -1
	in = hp
	io = hi
	goto J
aV:
	Fn1875(m, b+392, bv)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+400))
	at = *(*int32)(unsafe.Add(a, uint32(b)+396))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if a5 == -1 {
		goto cn
	}
	lQ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+429)))
	*(*uint16)(unsafe.Add(a, uint32(b)+468)) = uint16(lQ)
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+431)))
	*(*uint8)(unsafe.Add(a, uint32(b)+470)) = uint8(lR)
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+428)))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+424))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+420))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+416))
	bX = *(*int32)(unsafe.Add(a, uint32(b)+412))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+408))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+404))
	cU = *(*int32)(unsafe.Add(a, uint32(k)))
	if bS != 0 {
		goto cs
	}
	if 1073741823 < cU {
		goto al
	}
	hu = cU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hu
	if hu == 0 {
		c3 = k
		c4 = r
		c5 = bW
		c6 = bV
		c7 = bU
		c8 = bT
		c9 = bY
		da = bX
		db = a5
		dc = at
		dd = bZ
		goto g
	}
	V = r
	W = bW
	X = bV
	Y = bU
	Z = bT
	aa = bY
	ab = bX
	ac = a5
	ad = at
	ae = bZ
	goto b
al:
	V = r
	W = bW
	X = bV
	Y = bU
	Z = bT
	aa = bY
	ab = bX
	ac = a5
	ad = at
	ae = bZ
	goto b
cs:
	if cU <= 1073741823 {
		goto cm
	}
	goto al
aj:
	me = *(*int32)(unsafe.Add(a, uint32(b)+492))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = me
	oz = *(*int64)(unsafe.Add(a, uint32(b)+484))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = oz
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+476))
	mf = *(*int32)(unsafe.Add(a, uint32(b)+472))
	switch mf + 1 {
	case 0:
		goto ct
	case 1:
		goto j
	default:
	}
	m.Env.Free(m, c1)
	a = m.M
j:
	hZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hZ {
		goto am
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = h0
	if h0 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
am:
	b5 = m.Env.Malloc(m, int32(48))
	a = m.M
	if b5 == 0 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = 0
	oA = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b5)+4)) = oA
	mg = *(*int32)(unsafe.Add(a, uint32(b)+504))
	*(*int32)(unsafe.Add(a, uint32(b5)+12)) = mg
	oB = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = oE
	oF = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = oF
	oG = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = oG
	oH = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = oH
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = hz
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = 3
	Fn981(m, bu)
	a = m.M
	b6 = m.G1
	oI = *(*int64)(unsafe.Add(a, uint32(b6)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(bu)+32)) = oI
	oJ = *(*int64)(unsafe.Add(a, uint32(b6)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(bu)+24)) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(b6)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(bu)+16)) = oK
	oL = *(*int64)(unsafe.Add(a, uint32(b6)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(bu)+8)) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(b6)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(bu))) = oM
	base.MemoryCopy(m, b+320, b+392, int32(72))
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	mh = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if e4 != mh {
		goto ah
	}
	c2 = b + 116
	mi = m.G0
	a7 = mi - 16
	m.G0 = a7
	e5 = 4
	h1 = *(*int32)(unsafe.Add(a, uint32(c2)))
	mj = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	h2 = h1 << 1
	if uint32(e5) < uint32(h2) {
		goto cu
	}
	e6 = e5
cv:
	Fn259(m, a7+e5, h1, mj, e6, 8, 72)
	a = m.M
	mk = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if mk != 1 {
		goto cw
	}
	ml = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	mm = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	Fn257(m, ml, mm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	ma = *(*int32)(unsafe.Add(a, uint32(b)+476))
	Fn426(m, b+496, ma)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = base.I64_extend_i32_u(hl+47)<<(uint(jg)%64) | base.I64_extend_i32_u(b+496)
	hW = m.G1
	mb = Fn306(m, b+484, hW+518148, hW+3861, b+512)
	a = m.M
	mc = *(*int32)(unsafe.Add(a, uint32(b)+496))
	if mc < 1 {
		goto cx
	}
	md = *(*int32)(unsafe.Add(a, uint32(b)+500))
	m.Env.Free(m, md)
	a = m.M
cx:
	if mb != 0 {
		goto af
	}
	goto aj
co:
	hD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hD {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = hD + 1
cy:
	Fn1265(m, b+392, k)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(b)+400))
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+396))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if cW == -1 {
		goto cz
	}
	lV = int32(*(*uint16)(unsafe.Add(a, uint32(b)+429)))
	*(*uint16)(unsafe.Add(a, uint32(b)+468)) = uint16(lV)
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+431)))
	*(*uint8)(unsafe.Add(a, uint32(b)+470)) = uint8(lW)
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+428)))
	eV = *(*int32)(unsafe.Add(a, uint32(b)+424))
	eW = *(*int32)(unsafe.Add(a, uint32(b)+420))
	eX = *(*int32)(unsafe.Add(a, uint32(b)+416))
	eY = *(*int32)(unsafe.Add(a, uint32(b)+412))
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+408))
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+404))
	hE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hE {
		goto an
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hF
	if hF != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
an:
	cX = *(*int32)(unsafe.Add(a, uint32(r)))
	if at != 0 {
		goto cA
	}
	if 1073741823 < cX {
		goto k
	}
	hG = cX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hG
	if hG == 0 {
		goto ao
	}
k:
	hU = *(*int32)(unsafe.Add(a, uint32(k)))
	if hU <= 1073741823 {
		goto cB
	}
	V = cV
	W = eX
	X = eW
	Y = eV
	Z = eU
	aa = eZ
	ab = eY
	ac = cW
	ad = b2
	ae = e0
	goto b
ao:
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto k
cA:
	if 1073741823 < cX {
		goto k
	}
	hT = cX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hT
	if hT != 0 {
		goto k
	}
	goto ao
cz:
	lX = Fn1968(m, b+192, b2, cV)
	a = m.M
	if lX != 0 {
		cZ = b2
		goto ap
	}
	hH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hH {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = hH + 1
cC:
	hI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hI {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = hI + 1
cD:
	hJ = 0
	Fn2522(m, b+320, hJ, k)
	a = m.M
	b3 = m.Env.Malloc(m, int32(48))
	a = m.M
	if b3 == hJ {
		goto ck
	}
	om = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b3)+8)) = om
	on = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b3))) = on
	b4 = m.G1
	oo = *(*int64)(unsafe.Add(a, uint32(b4)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(K)+32)) = oo
	op = *(*int64)(unsafe.Add(a, uint32(b4)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = op
	oq = *(*int64)(unsafe.Add(a, uint32(b4)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = oq
	or = *(*int64)(unsafe.Add(a, uint32(b4)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = or
	os = *(*int64)(unsafe.Add(a, uint32(b4)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(K))) = os
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	lY = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if e1 != lY {
		goto aq
	}
	cY = b + 116
	lZ = m.G0
	a6 = lZ - 16
	m.G0 = a6
	e2 = 4
	hK = *(*int32)(unsafe.Add(a, uint32(cY)))
	l4 = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	hL = hK << 1
	if uint32(e2) < uint32(hL) {
		goto cE
	}
	e3 = e2
cF:
	Fn259(m, a6+e2, hK, l4, e3, 8, 72)
	a = m.M
	l5 = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	if l5 != 1 {
		goto cG
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	l7 = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	Fn257(m, l6, l7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	hN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hN {
		goto ar
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hO
	if hO != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ar:
	c0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if at != 0 {
		goto cH
	}
	if 1073741823 < c0 {
		goto l
	}
	hP = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hP
	if hP == 0 {
		goto as
	}
l:
	hR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hR {
		b7 = cZ
		goto f
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hS
	if hS != 0 {
		b7 = cZ
		goto f
	}
	id = cZ
	goto ag
aq:
	l9 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	D = l9 + e1*72
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(D))) = -1
	ot = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = ot
	hM = 1
	*(*int32)(unsafe.Add(a, uint32(D)+64)) = hM
	*(*int32)(unsafe.Add(a, uint32(D)+60)) = b3
	*(*int32)(unsafe.Add(a, uint32(D)+56)) = 3
	ou = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = ou
	ov = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(D)+32)) = ow
	ox = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(D)+40)) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(D)+48)) = oy
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e1 + hM
	cZ = b3
	goto ap
cE:
	e3 = hL
	goto cF
cG:
	l8 = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	*(*int32)(unsafe.Add(a, uint32(cY))) = e3
	*(*int32)(unsafe.Add(a, uint32(cY)+4)) = l8
	m.G0 = a6 + 16
	goto aq
as:
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto l
cH:
	if 1073741823 < c0 {
		goto l
	}
	hQ = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hQ
	if hQ != 0 {
		goto l
	}
	goto as
cB:
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hV
	if hV == 0 {
		c3 = k
		c4 = cV
		c5 = eX
		c6 = eW
		c7 = eV
		c8 = eU
		c9 = eZ
		da = eY
		db = cW
		dc = b2
		dd = e0
		goto g
	}
	V = cV
	W = eX
	X = eW
	Y = eV
	Z = eU
	aa = eZ
	ab = eY
	ac = cW
	ad = b2
	ae = e0
	goto b
ct:
	hX = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < hX {
		goto j
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = hY
	if hY != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
	goto j
cu:
	e6 = h2
	goto cv
cw:
	mn = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	*(*int32)(unsafe.Add(a, uint32(c2))) = e6
	*(*int32)(unsafe.Add(a, uint32(c2)+4)) = mn
	m.G0 = a7 + 16
	goto ah
ai:
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto i
ci:
	if 1073741823 < de {
		goto i
	}
	ia = de + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ia
	if ia != 0 {
		goto i
	}
	goto ai
ae:
	o = l0
	fk = l1
	dz = l3
	j = b
	ax = n
	dA = ix
	fr = 0
	fl = df
	fm = dg
	fn = dh
	fo = di
	dB = iy
	dC = iz
	dD = iA
	goto F
cd:
	mF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	mG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	mH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn1268(m, b+116)
	a = m.M
	ix = mG
	iy = -1
	iz = mH
	iA = mF
	goto ae
cg:
	iu = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < iu {
		goto B
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = iv
	if iv != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
	goto B
aL:
	iP = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < iP {
		goto n
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = iQ
	if iQ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
	goto n
G:
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	a8 = j
	goto e
aN:
	*(*int32)(unsafe.Add(a, uint32(j)+100)) = dD
	*(*int32)(unsafe.Add(a, uint32(j)+96)) = dA
	*(*int32)(unsafe.Add(a, uint32(j)+92)) = dC
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(dz)+38)))
	if mQ != 2 {
		goto cI
	}
	mR = 1
	*(*uint8)(unsafe.Add(a, uint32(dz)+38)) = uint8(mR)
cI:
	mS = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(fk)+24))
	Fn416(m, j+392, j+92, mS+492960)
	a = m.M
	mU = *(*int32)(unsafe.Add(a, uint32(j)+392))
	if mU != 1 {
		goto cJ
	}
	ji = *(*int64)(unsafe.Add(a, uint32(j)+424))
	*(*int64)(unsafe.Add(a, uint32(j)+344)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(j)+416))
	*(*int64)(unsafe.Add(a, uint32(j)+336)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(j)+408))
	*(*int64)(unsafe.Add(a, uint32(j)+328)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(j)+400))
	*(*int64)(unsafe.Add(a, uint32(j)+320)) = jl
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	*(*int64)(unsafe.Add(a, uint32(j)+396)) = jl
	oN = *(*int64)(unsafe.Add(a, uint32(j)+392))
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = oN
	*(*int64)(unsafe.Add(a, uint32(j)+404)) = jk
	oO = *(*int64)(unsafe.Add(a, uint32(j)+400))
	*(*int64)(unsafe.Add(a, uint32(o)+12)) = oO
	*(*int64)(unsafe.Add(a, uint32(j)+412)) = jj
	oP = *(*int64)(unsafe.Add(a, uint32(j)+408))
	*(*int64)(unsafe.Add(a, uint32(o)+20)) = oP
	*(*int64)(unsafe.Add(a, uint32(j)+420)) = ji
	oQ = *(*int64)(unsafe.Add(a, uint32(j)+416))
	*(*int64)(unsafe.Add(a, uint32(o)+28)) = oQ
	mV = *(*int32)(unsafe.Add(a, uint32(j)+424))
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = mV
at:
	iY = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < iY {
		a8 = j
		goto e
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = iZ
	if iZ != 0 {
		a8 = j
		goto e
	}
	goto G
cJ:
	dE = *(*int32)(unsafe.Add(a, uint32(j)+396))
	fp = m.Env.PyObject_Call(m, mT, dE, int32(0))
	a = m.M
	if fp != 0 {
		goto au
	}
	dF = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if dF == 0 {
		goto cK
	}
	mW = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	mY = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[21])))
	if mY == 2 {
		goto cL
	}
	Fn187(m, j+527)
	a = m.M
cL:
	mZ = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[22])))
	if mX == m0 {
		goto aO
	}
	dG = j + 256
	iU = 0
	m1 = m.G0
	iV = 48
	v = m1 - iV
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = dF
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+8)) = uint8(iU)
	*(*uint8)(unsafe.Add(a, uint32(v)+36)) = uint8(iU)
	m2 = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+47)) = uint8(m2)
	Fn3039(m, v+36, v+47)
	a = m.M
	oR = *(*int64)(unsafe.Add(a, uint32(v)+32))
	*(*int64)(unsafe.Add(a, uint32(dG)+24)) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(dG)+16)) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(dG)+8)) = oT
	oU = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(dG))) = oU
	m.G0 = v + iV
au:
	iW = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < iW {
		goto av
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = iX
	if iX != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
av:
	if fp != 0 {
		goto cM
	}
	dH = j + 256
	oV = *(*int64)(unsafe.Add(a, uint32(dH)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+416)) = oV
	oW = *(*int64)(unsafe.Add(a, uint32(dH)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+408)) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(dH)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+400)) = oX
	oY = *(*int64)(unsafe.Add(a, uint32(dH)))
	*(*int64)(unsafe.Add(a, uint32(j)+392)) = oY
	Fn2041(m, o, j+392, ax)
	a = m.M
	goto at
cK:
	Fn189(m, j+256)
	a = m.M
	goto au
cM:
	*(*int32)(unsafe.Add(a, uint32(o))) = -1
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = fp
	goto at
}
func Fn2507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bK, mY, e, G, mZ, gy, eh, cP, gz, ad, gA, gB, b4, ae, gC, gD int32
	var b5, gE, gF, gG, gH, bL, m0, gI, ei, m1, gJ, ej, gK, cQ, gL, gM int32
	var gN, gO, gP, gQ, cR, m2, gR, cS, m3, m4, gS, m5, ek, m6, m7, gT int32
	var gU, m8, bd, m9, na, gV, nb, el, gW, gX, gY, gZ, d, bM, b, w int32
	var n, x, g0, nc, b6, cT, nd, g1, bN, ne, q, s, g2, nf, Y, b7 int32
	var b8, b9, em, g3, g4, g5, g6, ng, g7, g8, g9, en, eo, ep, eq, er int32
	var be, es, et, eu, bO, ha, cU, cV, nh, ni, hb, bP, nj, hc, nk, nl int32
	var nm, hd, nn, he, H, no, cW, cX, hf, hg, np, nq, E, ev, bQ, ew int32
	var ca, cb, cc, ex, nr, ns, nt, cd, nu, nv, nw, nx, cY, hh, hi, ny int32
	var hj, bf, cZ, c0, nz, nA, nB, nC, nD, hk, nE, hl, I, nF, nG, nH int32
	var nI, nJ, c1, nK, ce, nL, nM, nN, nO, nP, c2, nQ, cf, nR, nS, nT int32
	var af, cg, ch, ci, hm, hn, nU, aP, Z, bg, ho, hp, hq, nV, nW, nX int32
	var ey, hr, hs, c3, bh, bi, bj, bk, ez, c4, c5, eA, eB, eC, eD, ht int32
	var aa, F, c6, J, aQ, ab, nY, hu, eE, hv, nZ, n0, n1, n2, n3, n4 int32
	var n5, hw, c7, c8, c9, da, p, K, bR, C, L, N, O, n6, n7, n8 int32
	var n9, oa, ob, ag, hx, cj, hy, hz, ck, hA, oc, od, eF, oe, db, of int32
	var bl, eG, hB, og, hC, eH, oh, oi, oj, ok, ol, hD, om, on, hE, eI int32
	var oo, op, oq, or, eJ, os, dc, ot, bm, eK, hF, ou, hG, eL, hH, ov int32
	var ow, ox, oy, oz, oA, hI, cl, oB, dd, de, oC, bn, eM, hJ, eN, hK int32
	var oD, hL, eO, eP, oE, oF, oG, oH, oI, oJ, oK, hM, eQ, hN, eR, eS int32
	var hO, hP, hQ, df, hR, hS, oL, oM, hT, eT, hU, hV, oN, oO, oP, oQ int32
	var hW, cm, oR, dg, dh, oS, bo, eU, hX, eV, hY, oT, hZ, eW, eX, oU int32
	var oV, oW, oX, oY, oZ, o0, h0, eY, h1, eZ, e0, h2, h3, h4, di, h5 int32
	var h6, o1, o2, h7, e1, h8, h9, cn, co, ia, cp, ib, o3, o4, e2, o5 int32
	var dj, o6, bp, e3, ic, o7, id, e4, o8, o9, pa, pb, pc, ie, ig, bq int32
	var aR, br, dk, pd, e5, pe, pf, t, ih, D, ii, ij, pg, e6, ik, il int32
	var dl, im, in, io, ph, pi, pj, pk, ip, iq, pl, e7, cq, pm, dm, dn int32
	var pn, bs, e8, ir, e9, is, po, it, fa, fb, pp, pq, pr, ps, pt, pu int32
	var pv, iu, fc, iv, fd, fe, iw, ix, iy, iz, iA, ff, fg, pw, bt, fh int32
	var iB, px, iC, fi, py, pz, pA, pB, pC, fj, do, iD, iE, dp, iF, fk int32
	var iG, pD, pE, iH, iI, fl, iJ, iK, cr, cs, ct, iL, iM, iN, iO, iP int32
	var pF, aS, pG, iQ, dq, pH, iR, iS, S, iT, iU, iV, fm, iW, pI, iX int32
	var pJ, pK, dr, iY, iZ, ds, i0, dt, pL, bu, fn, i1, pM, i2, fo, pN int32
	var pO, pP, pQ, pR, du, i3, bS, i4, dv, fp, i5, i6, i7, cu, fq, pS int32
	var dw, pT, bv, fr, i8, pU, i9, fs, pV, pW, pX, pY, ft, pZ, ja, p0 int32
	var p1, fu, cv, cw, cx, jb, jc, jd, je, jf, jg, jh, bT, bU, bV, p2 int32
	var ji, p3, p4, jj, cy, p5, dx, dy, p6, bw, fv, jk, fw, jl, p7, jm int32
	var fx, fy, p8, p9, qa, qb, qc, qd, qe, jn, fz, jo, fA, fB, jp, jq int32
	var jr, dz, js, jt, qf, qg, ju, fC, jv, jw, aT, qh, qi, qj, jx, qk int32
	var ql, fD, qm, am, jy, jz, qn, qo, cz, dA, qp, qq, qr, qs, qt, dB int32
	var jA, qu, jB, P, qv, qw, qx, qy, jC, jD, jE, jF, jG, jH, fE, jI int32
	var jJ, jK, dC, jL, jM, jN, y, z, A, B, dD, jO, jP, jQ, qz, aU int32
	var qA, qB, qC, ah, qD, qE, qF, qG, dE, jR, jS, qH, qI, jT, qJ, fF int32
	var qK, dF, qL, bx, fG, jU, qM, jV, fH, jW, qN, qO, qP, qQ, qR, aV int32
	var qS, qT, qU, jX, qV, qW, fI, qX, an, jY, jZ, qY, qZ, dG, q0, q1 int32
	var q2, q3, q4, dH, j0, q5, j1, Q, q6, q7, q8, q9, j2, j3, ra, fJ int32
	var cA, rb, dI, dJ, rc, by, fK, j4, fL, j5, rd, j6, fM, fN, re, rf int32
	var rg, rh, ri, rj, rk, j7, fO, j8, fP, fQ, j9, ka, kb, rl, rm, dK int32
	var kc, fR, kd, ke, dL, rn, bz, fS, kf, ro, kg, fT, rp, rq, rr, rs int32
	var rt, dM, kh, bW, ki, kj, fU, dN, kk, kl, km, fV, kn, ko, bA, bB int32
	var bC, bD, kp, kq, ru, rv, rw, kr, ks, cB, cC, cD, kt, rx, ry, ku int32
	var kv, kw, kx, fW, rz, dO, rA, bE, fX, ky, rB, kz, fY, rC, rD, rE int32
	var rF, rG, ao, rH, kA, R, T, U, V, W, kB, r, c, ac, aW, fZ int32
	var kC, kD, kE, kF, kG, kH, ap, bF, kI, kJ, kK, kL, rI, kM, rJ, aX int32
	var rK, f0, rL, rM, f1, kN, bX, kO, o, X, dP, rN, f2, f3, kP, kQ int32
	var v, aY, bY, rO, cE, cF, dQ, kR, f4, f5, dR, f6, f7, kS, u, kT int32
	var rP, f8, cG, kU, kV, kW, rQ, kX, rR, kY, aq, dS, dT, rS, f9, ga int32
	var kZ, k0, dU, k1, rT, k2, k3, k4, k5, k6, cH, cI, gb, rU, dV, rV int32
	var bG, gc, k7, rW, k8, gd, rX, rY, rZ, r0, r1, ai, k9, la, lb, lc int32
	var r2, ld, r3, r4, r5, r6, dW, r7, le, lf, lg, lh, cJ, r8, cK, ge int32
	var r9, dX, sa, bH, gf, li, sb, lj, gg, sc, sd, se, sf, lk, dY, dZ int32
	var d0, d1, d2, d3, ar, as, at, au, av, gh, ll, lm, gi, ln, lo, gj int32
	var lp, lq, lr, ls, sg, gk, gl, gm, gn, gp, sh, si, lt, aC, d4, lu int32
	var lv, d5, lw, lx, d6, ly, lz, d7, lA, lB, lC, lD, gq, gr, bI, bJ int32
	var sj, lE, sk, lF, sl, aZ, sm, sn, so, lG, lH, lI, lJ, gs, lK, sp int32
	var d8, sq, lL, lM, lN, sr, lO, ss, lP, st, su, sv, sw, sx, lQ, sy int32
	var lR, lS, gt, sz, aw, lT, lU, sA, aj, ak, al, lV, lW, lX, lY, lZ int32
	var d9, cL, ax, bZ, gu, ea, l4, gv, l5, gw, eb, ec, cM, l6, l7, aD int32
	var b0, l8, l9, gx, ma, sB, ed, sC, mb, mc, md, sD, b1, b2, me, mf int32
	var mg, mh, b3 int32
	var sE, mi, mj, mk, ml, mm, sF, mn, mo, mp, mq, mr, cN, cO, f, g int64
	var h, i, j, k, l, aE, a0, aF, ee, ms, aG, a1, mt, aH, a2, ay int64
	var aI, ef, a3, eg, mu, aJ, a4, mv, aK, a5, az, a6, aL, a7, aM, a8 int64
	var aA, a9, aN, ba, aO, bb, aB, bc, sG, sH, sI, sJ, sK, sL, sM, sN int64
	var sO, sP, sQ, sR, sS, sT, sU, sV, sW, sX, sY, sZ, s0, s1, s2, s3 int64
	var s4, s5, s6, s7, s8, s9, ta, tb, tc, td, te, tf, tg, th, ti, tj int64
	var tk, tl, tm, tn, to, tp, tq, tr, ts, tt, tu, tv, tw, tx, ty, tz int64
	var tA, tB, tC, tD, tE, tF, tG, tH, tI, tJ, tK, tL, tM, tN, tO, tP int64
	var tQ, tR, mw, mx, my, mz, tS, tT, tU, tV, tW, tX, tY, tZ, t0, t1 int64
	var t2, t3, t4, t5, t6, t7, t8, t9, ua, ub, mA, mB, mC, mD, uc, ud int64
	var ue, uf, ug, uh, ui, uj, uk, ul, um, un, uo, up, uq, ur, us, ut int64
	var uu, uv, uw, ux, uy, uz, uA, uB, uC, uD, uE, uF, uG, uH, uI, uJ int64
	var uK, uL, mE, uM, uN, uO, uP, mF, mG, mH, mI, uQ, uR, uS, uT, uU int64
	var uV, uW, uX, mJ, mK, mL, mM, uY, uZ, u0, u1, mN, u2, u3, u4, u5 int64
	var u6, u7, u8, u9, va, vb, vc, vd, ve, vf, vg, vh, vi, vj, vk, vl int64
	var vm, vn, vo, vp, vq, vr, vs, vt, vu, vv, vw, vx, vy, vz, vA, vB int64
	var vC, vD, vE, vF, vG, vH, vI, vJ, vK, vL, vM, vN, vO, vP, mO, vQ int64
	var vR, vS, vT, vU, vV, vW, vX, vY, vZ, v0, v1, v2, v3, v4, v5, v6 int64
	var v7, v8, v9, wa, wb, wc, wd, we, wf, wg, wh, wi, wj, wk, wl, wm int64
	var wn, wo, wp, wq, wr, ws, wt, wu, wv, ww, wx, wy, wz, wA, wB, wC int64
	var wD, wE, wF, wG, wH, mP, mQ, mR, mS, wI, wJ, wK, wL, mT, mU, mV int64
	var mW, wM, wN, wO, wP, mX int64
	_ = nh
	bK = 0
	mY = m.G0
	e = mY - 608
	m.G0 = e
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(bK)
	G = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	mZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if mZ != 1 {
		goto a2
	}
	gy = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741824 <= gy {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = gy + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = G
	eh = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if 1073741823 < uint32(eh) {
		goto a4
	}
	cP = eh << 2
	if uint32(cP) < 2147483645 {
		goto a5
	}
a4:
	gz = m.G1
	Fn217(m, gz+202154, 35, gz+521508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = b3 + 608
	return
N:
	m.Env.X_Py_Dealloc(m, mh)
	a = m.M
	b3 = mg
	goto f
l:
	me = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < me {
		b3 = b1
		goto f
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = mf
	if mf != 0 {
		b3 = b1
		goto f
	}
	mg = b1
	mh = b2
	goto N
j:
	l8 = *(*int32)(unsafe.Add(a, uint32(aD)+240))
	l9 = *(*int32)(unsafe.Add(a, uint32(aD)+244))
	if l9 == 0 {
		goto a6
	}
	gx = l8
	ma = l9
a7:
	sB = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(gx)))
	sC = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[15])))
	if 0 < sC {
		goto a8
	}
	Fn224(m, ed)
	a = m.M
x:
	md = ma + -1
	if md != 0 {
		gx = gx + 4
		ma = md
		goto a7
	}
a6:
	sD = *(*int32)(unsafe.Add(a, uint32(aD)+236))
	if sD == 0 {
		b1 = aD
		b2 = b0
		goto l
	}
	m.Env.Free(m, l8)
	a = m.M
	b1 = aD
	b2 = b0
	goto l
O:
	gW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if gW == 0 {
		r = l0
		c = e
		ac = G
		aW = bL
		fZ = cS
		kC = el
		kD = bK
		goto P
	}
	gX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gY = 1
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	d = l0
	bM = l3
	b = e
	w = G
	n = gX
	x = bL
	g0 = cR
	nc = cS
	b6 = el
	cT = e + 568
	nd = gX + gW*76
	g1 = cR & gY
	bN = gZ
	ne = base.B2i32(uint32(gY) < uint32(cR)) & gZ
	q = e + 472
	s = e + 408
	g2 = e + 172
	nf = e + 292
	Y = e + 520
	b7 = bK
	b8 = bK
	b9 = bK
a9:
	em = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if uint32(em) < 2 {
		goto ba
	}
	g3 = n + 32
	g4 = 0
	g5 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g6 = base.B2i32(g1 == g4) & base.B2i32(g5 != g4)
	if uint32(g0) < 2 {
		aa = b6
		F = g3
		c6 = g6
		J = b7
		aQ = b8
		ab = b9
		goto m
	}
	ng = *(*int32)(unsafe.Add(a, uint32(n)+8))
	en = g5
	eo = g3
	ep = g6
	eq = ng
bb:
	if en == 0 {
		aa = b6
		F = eo
		c6 = ep
		J = b7
		aQ = b8
		ab = b9
		goto m
	}
	er = b6
	be = eq
	es = b7
	et = b8
	eu = b9
bc:
	bO = *(*int32)(unsafe.Add(a, uint32(be)+12))
	ha = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ha {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = ha + 1
bd:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = cU
	cV = m.Env.PyDict_GetItemRef(m, w, bO, b+392)
	a = m.M
	nh = base.B2i32(cV < cU)
	if cV < cU {
		goto be
	}
	ni = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if cV != 0 {
		goto bf
	}
	hb = 0
bg:
	cW = hb
	cX = er
Q:
	hf = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hf {
		goto R
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hg
	if hg != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
R:
	if cV < cU {
		goto bh
	}
	if cW == 0 {
		eA = cX
		eB = es
		eC = et
		eD = eu
		goto S
	}
	np = *(*int32)(unsafe.Add(a, uint32(be)+8))
	nq = *(*int32)(unsafe.Add(a, uint32(be)+4))
	E = cW
	ev = np << 4
	bQ = nq
	ew = cX
	ca = es
	cb = et
	cc = eu
bi:
	if ev == 0 {
		goto bj
	}
	ex = 0
	nr = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(nr)+87)))
	if ns&16 != 0 {
		bh = ex
		bi = ca
		bj = cb
		bk = cc
		goto g
	}
	nt = m.G6
	cd = *(*int32)(unsafe.Add(a, uint32(nt)))
	if 1073741823 < cd {
		goto y
	}
	nu = m.G6
	*(*int32)(unsafe.Add(a, uint32(nu))) = cd + 1
	if cd == 1073741823 {
		goto y
	}
	nv = m.G6
	*(*int32)(unsafe.Add(a, uint32(nv))) = cd
	if cd != 0 {
		goto y
	}
	nw = m.G6
	m.Env.X_Py_Dealloc(m, nw)
	a = m.M
y:
	nx = *(*int32)(unsafe.Add(a, uint32(bQ)))
	switch nx {
	default:
	case 1:
		goto bk
	case 2:
		goto bl
	}
	cY = *(*int32)(unsafe.Add(a, uint32(bQ+4)))
	hh = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < hh {
		bf = cY
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = hh + 1
	bf = cY
z:
	cZ = m.Env.PyObject_GetItem(m, E, bf)
	a = m.M
	if cZ != 0 {
		aP = ca
		Z = cb
		bg = cc
		goto T
	}
	c0 = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if c0 == 0 {
		goto bm
	}
	nz = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	nB = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[21])))
	if nB == 2 {
		goto bn
	}
	Fn187(m, b+607)
	a = m.M
bn:
	nC = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[22])))
	if nA != nD {
		goto bo
	}
	Fn193(m, c0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = 0
	el = bK
	goto O
bq:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
br:
	nb = m.G1
	Fn167(m, nb+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	Fn194(m, 4, cP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	if cP != 0 {
		goto bv
	}
	gF = 0
	gG = 4
bw:
	gH = 0
	*(*int32)(unsafe.Add(a, uint32(e)+244)) = gH
	*(*int32)(unsafe.Add(a, uint32(e)+240)) = gG
	*(*int32)(unsafe.Add(a, uint32(e)+236)) = gF
	bL = m.Env.PyDict_New(m)
	a = m.M
	if bL == gH {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+52)) = 34359738368
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+18)))
	if gI == 2 {
		goto bx
	}
	ei = gI
by:
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+18)))
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+17)))
	if gJ == 2 {
		goto bz
	}
	ej = gJ
bA:
	if ej&3 == 2 {
		goto U
	}
	gK = 1
	if ej&gK != 0 {
		goto U
	}
	if ei&1 != 0 {
		cR = gK
		goto V
	}
	cQ = m.Env.Malloc(m, int32(8))
	a = m.M
	if cQ == 0 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(cQ)+4)) = 73
	gL = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(gL)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = cQ
	gM = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = gM
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(gL)
	*(*int32)(unsafe.Add(a, uint32(l0))) = gM
	gN = m.G1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = gN + 53106
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = gN + 493680
	Fn1268(m, e+52)
	a = m.M
	gO = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gO {
		aD = e
		b0 = G
		goto j
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gP
	if gP != 0 {
		aD = e
		b0 = G
		goto j
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	aD = e
	b0 = G
	goto j
a2:
	ad = m.Env.Malloc(m, int32(72))
	a = m.M
	if ad == 0 {
		goto bu
	}
	gA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gA {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = gA + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = G
	gB = -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gB
	sE = *(*int64)(unsafe.Add(a, uint32(e)+464))
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = sE
	b4 = m.G1
	mi = *(*int64)(unsafe.Add(a, uint32(b4)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(ad)+16)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(b4)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(ad)+24)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(b4)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(ad)+32)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(b4)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(ad)+40)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(b4)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(ad)+48)) = mm
	*(*int64)(unsafe.Add(a, uint32(e)+504)) = mm
	*(*int64)(unsafe.Add(a, uint32(e)+496)) = ml
	*(*int64)(unsafe.Add(a, uint32(e)+488)) = mk
	*(*int64)(unsafe.Add(a, uint32(e)+480)) = mj
	*(*int64)(unsafe.Add(a, uint32(e)+472)) = mi
	*(*int32)(unsafe.Add(a, uint32(ad)+56)) = gB
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 4294967296
	ae = m.Env.Malloc(m, int32(72))
	a = m.M
	if ae == 0 {
		goto bt
	}
	gC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gC {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = gC + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = G
	gD = -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gD
	sF = *(*int64)(unsafe.Add(a, uint32(e)+464))
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = sF
	b5 = m.G1
	mn = *(*int64)(unsafe.Add(a, uint32(b5)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(ae)+16)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(b5)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(ae)+24)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(b5)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(ae)+32)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(b5)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(ae)+40)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(b5)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(ae)+48)) = mr
	*(*int64)(unsafe.Add(a, uint32(e)+504)) = mr
	*(*int64)(unsafe.Add(a, uint32(e)+496)) = mq
	*(*int64)(unsafe.Add(a, uint32(e)+488)) = mp
	*(*int64)(unsafe.Add(a, uint32(e)+480)) = mo
	*(*int64)(unsafe.Add(a, uint32(e)+472)) = mn
	*(*int32)(unsafe.Add(a, uint32(ae)+56)) = gD
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	Fn1261(m, e+8)
	a = m.M
	b3 = e
	goto f
bv:
	gE = m.Env.Malloc(m, cP)
	a = m.M
	if gE == 0 {
		goto bs
	}
	gF = eh
	gG = gE
	goto bw
bx:
	ei = m0
	goto by
V:
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+12)))
	if gR == 255 {
		goto bD
	}
	cS = gR
bE:
	if cS&255 == 2 {
		goto bp
	}
	m3 = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gS = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[13])))
	if gS != 0 {
		ek = gS
		goto bF
	}
	m5 = Fn267(m)
	a = m.M
	ek = m5
bF:
	m6 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(ek)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(ek)))
	gU = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[14])))
	if gU != 0 {
		bd = gU
		goto bG
	}
	m8 = Fn268(m)
	a = m.M
	bd = m8
bG:
	m9 = *(*int32)(unsafe.Add(a, uint32(m7)+12))
	na = m.T0[m9].(func(*base.Module, int32) int32)(m, gT)
	a = m.M
	gV = 8
	cN = *(*int64)(unsafe.Add(a, uint32(bd+gV)))
	cO = cN ^ base.I64_extend_i32_u(na)
	f = 56
	g = 65280
	h = 40
	i = 16711680
	j = 24
	k = 4278190080
	l = 8
	aE = -6364136223846793006
	a0 = (cO<<(uint(f)%64) | cO&g<<(uint(h)%64) | (cO&i<<(uint(j)%64) | cO&k<<(uint(l)%64)) | (int64(uint64(cN)>>(uint(l)%64))&k | int64(uint64(cN)>>(uint(j)%64))&i | (int64(uint64(cN)>>(uint(h)%64))&g | int64(uint64(cN)>>(uint(f)%64))))) * aE
	aF = 3278503208170049880
	ee = a0<<(uint(f)%64) | a0&g<<(uint(h)%64) | (a0&i<<(uint(j)%64) | a0&k<<(uint(l)%64)) | (int64(uint64(a0)>>(uint(l)%64))&k | int64(uint64(a0)>>(uint(j)%64))&i | (int64(uint64(a0)>>(uint(h)%64))&g | int64(uint64(a0)>>(uint(f)%64)))) ^ cO*aF
	ms = *(*int64)(unsafe.Add(a, uint32(bd)+56))
	aG = ee ^ ms
	a1 = (aG<<(uint(f)%64) | aG&g<<(uint(h)%64) | (aG&i<<(uint(j)%64) | aG&k<<(uint(l)%64)) | (int64(uint64(aG)>>(uint(l)%64))&k | int64(uint64(aG)>>(uint(j)%64))&i | (int64(uint64(aG)>>(uint(h)%64))&g | int64(uint64(aG)>>(uint(f)%64))))) * aE
	mt = *(*int64)(unsafe.Add(a, uint32(bd)+32))
	aH = aG*aF ^ (a1<<(uint(f)%64) | a1&g<<(uint(h)%64) | (a1&i<<(uint(j)%64) | a1&k<<(uint(l)%64)) | (int64(uint64(a1)>>(uint(l)%64))&k | int64(uint64(a1)>>(uint(j)%64))&i | (int64(uint64(a1)>>(uint(h)%64))&g | int64(uint64(a1)>>(uint(f)%64))))) ^ mt
	a2 = (aH<<(uint(f)%64) | aH&g<<(uint(h)%64) | (aH&i<<(uint(j)%64) | aH&k<<(uint(l)%64)) | (int64(uint64(aH)>>(uint(l)%64))&k | int64(uint64(aH)>>(uint(j)%64))&i | (int64(uint64(aH)>>(uint(h)%64))&g | int64(uint64(aH)>>(uint(f)%64))))) * aE
	ay = a2<<(uint(f)%64) | a2&g<<(uint(h)%64) | (a2&i<<(uint(j)%64) | a2&k<<(uint(l)%64)) | (int64(uint64(a2)>>(uint(l)%64))&k | int64(uint64(a2)>>(uint(j)%64))&i | (int64(uint64(a2)>>(uint(h)%64))&g | int64(uint64(a2)>>(uint(f)%64)))) ^ aH*aF
	aI = *(*int64)(unsafe.Add(a, uint32(bd)))
	ef = aI ^ -1
	a3 = (ay<<(uint(f)%64) | ay&g<<(uint(h)%64) | (ay&i<<(uint(j)%64) | ay&k<<(uint(l)%64)) | (int64(uint64(ay)>>(uint(l)%64))&k | int64(uint64(ay)>>(uint(j)%64))&i | (int64(uint64(ay)>>(uint(h)%64))&g | int64(uint64(ay)>>(uint(f)%64))))) * ef
	eg = aI<<(uint(f)%64) | aI&g<<(uint(h)%64) | (aI&i<<(uint(j)%64) | aI&k<<(uint(l)%64)) | (int64(uint64(aI)>>(uint(l)%64))&k | int64(uint64(aI)>>(uint(j)%64))&i | (int64(uint64(aI)>>(uint(h)%64))&g | int64(uint64(aI)>>(uint(f)%64))))
	*(*int64)(unsafe.Add(a, uint32(e)+504)) = base.I64_rotl(a3<<(uint(f)%64)|a3&g<<(uint(h)%64)|(a3&i<<(uint(j)%64)|a3&k<<(uint(l)%64))|(int64(uint64(a3)>>(uint(l)%64))&k|int64(uint64(a3)>>(uint(j)%64))&i|(int64(uint64(a3)>>(uint(h)%64))&g|int64(uint64(a3)>>(uint(f)%64))))^ay*eg, ay)
	mu = *(*int64)(unsafe.Add(a, uint32(bd)+48))
	aJ = ee ^ mu
	a4 = (aJ<<(uint(f)%64) | aJ&g<<(uint(h)%64) | (aJ&i<<(uint(j)%64) | aJ&k<<(uint(l)%64)) | (int64(uint64(aJ)>>(uint(l)%64))&k | int64(uint64(aJ)>>(uint(j)%64))&i | (int64(uint64(aJ)>>(uint(h)%64))&g | int64(uint64(aJ)>>(uint(f)%64))))) * aE
	mv = *(*int64)(unsafe.Add(a, uint32(bd)+40))
	aK = aJ*aF ^ (a4<<(uint(f)%64) | a4&g<<(uint(h)%64) | (a4&i<<(uint(j)%64) | a4&k<<(uint(l)%64)) | (int64(uint64(a4)>>(uint(l)%64))&k | int64(uint64(a4)>>(uint(j)%64))&i | (int64(uint64(a4)>>(uint(h)%64))&g | int64(uint64(a4)>>(uint(f)%64))))) ^ mv
	a5 = (aK<<(uint(f)%64) | aK&g<<(uint(h)%64) | (aK&i<<(uint(j)%64) | aK&k<<(uint(l)%64)) | (int64(uint64(aK)>>(uint(l)%64))&k | int64(uint64(aK)>>(uint(j)%64))&i | (int64(uint64(aK)>>(uint(h)%64))&g | int64(uint64(aK)>>(uint(f)%64))))) * aE
	az = a5<<(uint(f)%64) | a5&g<<(uint(h)%64) | (a5&i<<(uint(j)%64) | a5&k<<(uint(l)%64)) | (int64(uint64(a5)>>(uint(l)%64))&k | int64(uint64(a5)>>(uint(j)%64))&i | (int64(uint64(a5)>>(uint(h)%64))&g | int64(uint64(a5)>>(uint(f)%64)))) ^ aK*aF
	a6 = (az<<(uint(f)%64) | az&g<<(uint(h)%64) | (az&i<<(uint(j)%64) | az&k<<(uint(l)%64)) | (int64(uint64(az)>>(uint(l)%64))&k | int64(uint64(az)>>(uint(j)%64))&i | (int64(uint64(az)>>(uint(h)%64))&g | int64(uint64(az)>>(uint(f)%64))))) * ef
	*(*int64)(unsafe.Add(a, uint32(e)+496)) = base.I64_rotl(a6<<(uint(f)%64)|a6&g<<(uint(h)%64)|(a6&i<<(uint(j)%64)|a6&k<<(uint(l)%64))|(int64(uint64(a6)>>(uint(l)%64))&k|int64(uint64(a6)>>(uint(j)%64))&i|(int64(uint64(a6)>>(uint(h)%64))&g|int64(uint64(a6)>>(uint(f)%64))))^az*eg, az)
	aL = ee ^ mv
	a7 = (aL<<(uint(f)%64) | aL&g<<(uint(h)%64) | (aL&i<<(uint(j)%64) | aL&k<<(uint(l)%64)) | (int64(uint64(aL)>>(uint(l)%64))&k | int64(uint64(aL)>>(uint(j)%64))&i | (int64(uint64(aL)>>(uint(h)%64))&g | int64(uint64(aL)>>(uint(f)%64))))) * aE
	aM = ms ^ (aL*aF ^ (a7<<(uint(f)%64) | a7&g<<(uint(h)%64) | (a7&i<<(uint(j)%64) | a7&k<<(uint(l)%64)) | (int64(uint64(a7)>>(uint(l)%64))&k | int64(uint64(a7)>>(uint(j)%64))&i | (int64(uint64(a7)>>(uint(h)%64))&g | int64(uint64(a7)>>(uint(f)%64))))))
	a8 = (aM<<(uint(f)%64) | aM&g<<(uint(h)%64) | (aM&i<<(uint(j)%64) | aM&k<<(uint(l)%64)) | (int64(uint64(aM)>>(uint(l)%64))&k | int64(uint64(aM)>>(uint(j)%64))&i | (int64(uint64(aM)>>(uint(h)%64))&g | int64(uint64(aM)>>(uint(f)%64))))) * aE
	aA = a8<<(uint(f)%64) | a8&g<<(uint(h)%64) | (a8&i<<(uint(j)%64) | a8&k<<(uint(l)%64)) | (int64(uint64(a8)>>(uint(l)%64))&k | int64(uint64(a8)>>(uint(j)%64))&i | (int64(uint64(a8)>>(uint(h)%64))&g | int64(uint64(a8)>>(uint(f)%64)))) ^ aM*aF
	a9 = (aA<<(uint(f)%64) | aA&g<<(uint(h)%64) | (aA&i<<(uint(j)%64) | aA&k<<(uint(l)%64)) | (int64(uint64(aA)>>(uint(l)%64))&k | int64(uint64(aA)>>(uint(j)%64))&i | (int64(uint64(aA)>>(uint(h)%64))&g | int64(uint64(aA)>>(uint(f)%64))))) * ef
	*(*int64)(unsafe.Add(a, uint32(e)+488)) = base.I64_rotl(a9<<(uint(f)%64)|a9&g<<(uint(h)%64)|(a9&i<<(uint(j)%64)|a9&k<<(uint(l)%64))|(int64(uint64(a9)>>(uint(l)%64))&k|int64(uint64(a9)>>(uint(j)%64))&i|(int64(uint64(a9)>>(uint(h)%64))&g|int64(uint64(a9)>>(uint(f)%64))))^aA*eg, aA)
	aN = ee ^ mt
	ba = (aN<<(uint(f)%64) | aN&g<<(uint(h)%64) | (aN&i<<(uint(j)%64) | aN&k<<(uint(l)%64)) | (int64(uint64(aN)>>(uint(l)%64))&k | int64(uint64(aN)>>(uint(j)%64))&i | (int64(uint64(aN)>>(uint(h)%64))&g | int64(uint64(aN)>>(uint(f)%64))))) * aE
	aO = mu ^ (aN*aF ^ (ba<<(uint(f)%64) | ba&g<<(uint(h)%64) | (ba&i<<(uint(j)%64) | ba&k<<(uint(l)%64)) | (int64(uint64(ba)>>(uint(l)%64))&k | int64(uint64(ba)>>(uint(j)%64))&i | (int64(uint64(ba)>>(uint(h)%64))&g | int64(uint64(ba)>>(uint(f)%64))))))
	bb = (aO<<(uint(f)%64) | aO&g<<(uint(h)%64) | (aO&i<<(uint(j)%64) | aO&k<<(uint(l)%64)) | (int64(uint64(aO)>>(uint(l)%64))&k | int64(uint64(aO)>>(uint(j)%64))&i | (int64(uint64(aO)>>(uint(h)%64))&g | int64(uint64(aO)>>(uint(f)%64))))) * aE
	aB = bb<<(uint(f)%64) | bb&g<<(uint(h)%64) | (bb&i<<(uint(j)%64) | bb&k<<(uint(l)%64)) | (int64(uint64(bb)>>(uint(l)%64))&k | int64(uint64(bb)>>(uint(j)%64))&i | (int64(uint64(bb)>>(uint(h)%64))&g | int64(uint64(bb)>>(uint(f)%64)))) ^ aO*aF
	bc = (aB<<(uint(f)%64) | aB&g<<(uint(h)%64) | (aB&i<<(uint(j)%64) | aB&k<<(uint(l)%64)) | (int64(uint64(aB)>>(uint(l)%64))&k | int64(uint64(aB)>>(uint(j)%64))&i | (int64(uint64(aB)>>(uint(h)%64))&g | int64(uint64(aB)>>(uint(f)%64))))) * ef
	*(*int64)(unsafe.Add(a, uint32(e)+480)) = base.I64_rotl(bc<<(uint(f)%64)|bc&g<<(uint(h)%64)|(bc&i<<(uint(j)%64)|bc&k<<(uint(l)%64))|(int64(uint64(bc)>>(uint(l)%64))&k|int64(uint64(bc)>>(uint(j)%64))&i|(int64(uint64(bc)>>(uint(h)%64))&g|int64(uint64(bc)>>(uint(f)%64))))^aB*eg, aB)
	Fn293(m, e+464, gV, m4)
	a = m.M
	sG = *(*int64)(unsafe.Add(a, uint32(e)+504))
	*(*int64)(unsafe.Add(a, uint32(e)+104)) = sG
	sH = *(*int64)(unsafe.Add(a, uint32(e)+496))
	*(*int64)(unsafe.Add(a, uint32(e)+96)) = sH
	sI = *(*int64)(unsafe.Add(a, uint32(e)+488))
	*(*int64)(unsafe.Add(a, uint32(e)+88)) = sI
	sJ = *(*int64)(unsafe.Add(a, uint32(e)+480))
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = sJ
	sK = *(*int64)(unsafe.Add(a, uint32(e)+472))
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = sK
	sL = *(*int64)(unsafe.Add(a, uint32(e)+464))
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = sL
	el = gT
	goto O
U:
	if ei&1 != 0 {
		goto bH
	}
	gQ = 2
bI:
	cR = gQ
	goto V
bz:
	ej = m1
	goto bA
bH:
	gQ = 3
	goto bI
bD:
	cS = m2
	goto bE
A:
	l6 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < l6 {
		goto W
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = l7
	if l7 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
W:
	if gw == 0 {
		b1 = eb
		b2 = ec
		goto l
	}
	aD = eb
	b0 = ec
	goto j
B:
	if gu == 0 {
		goto bJ
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(ax)+64))
	if l4 != 0 {
		goto bK
	}
bJ:
	Fn1268(m, ax+52)
	a = m.M
	if d9 != 0 {
		gw = cL
		eb = ax
		ec = bZ
		cM = ea
		goto A
	}
bL:
	if cL != 0 {
		aD = ax
		b0 = bZ
		goto j
	}
	b1 = ax
	b2 = bZ
	goto l
X:
	lZ = 1
	d9 = lZ
	cL = lV
	ax = lW
	bZ = lX
	gu = lZ
	ea = lY
	goto B
c:
	lV = 1
	lW = aj
	lX = ak
	lY = al
	goto X
P:
	kE = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if kE == 0 {
		goto n
	}
	vK = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = vK
	vL = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = vL
	vM = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = vM
	vN = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = vN
	vO = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = vO
	vP = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = vP
	*(*uint8)(unsafe.Add(a, uint32(c)+164)) = uint8(fZ)
	kF = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = c + 52
	if 1073741823 < kF {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = kF + 1
bM:
	kG = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = kG
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = kG
	*(*int32)(unsafe.Add(a, uint32(c)+292)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = ac
	kH = m.G2
	mO = 32
	ap = c + 472
	bF = c + 480
	kI = c + 292
	kJ = ac
	kK = kC
	kL = kD
bN:
	rI = *(*int32)(unsafe.Add(a, uint32(c)+300))
	if rI != -1 {
		goto bO
	}
	kM = m.G1
	rJ = m.G0
	aX = rJ - 32
	m.G0 = aX
	*(*int32)(unsafe.Add(a, uint32(aX)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = kM + 50868
	rK = 1
	*(*uint16)(unsafe.Add(a, uint32(aX)+28)) = uint16(rK)
	*(*int32)(unsafe.Add(a, uint32(aX)+24)) = kM + 495604
	*(*int32)(unsafe.Add(a, uint32(aX)+20)) = aX + 12
	Fn2772(m, aX+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	r = d
	c = b
	ac = w
	aW = x
	fZ = nc
	kC = R
	kD = T
	goto P
a:
	kB = n + 76
	if kB != nd {
		n = kB
		b6 = R
		b7 = U
		b8 = V
		b9 = W
		goto a9
	}
	goto bP
C:
	qB = int32(*(*uint8)(unsafe.Add(a, uint32(n)+72)))
	switch qB {
	case 0, 1, 3:
		goto bQ
	default:
		R = aa
		T = F
		U = J
		V = aQ
		W = ab
		goto a
	case 5:
		goto bR
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = bR
	n6 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if n6 == 0 {
		goto bS
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(C+16)))
	n8 = *(*int32)(unsafe.Add(a, uint32(C+20)))
	Fn1960(m, b+64, n7, n8)
	a = m.M
bS:
	n9 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+72)))
	switch n9 {
	default:
	case 2:
		goto bT
	case 3:
		goto bU
	case 4:
		goto bV
	case 5:
		goto bW
	}
	oa = *(*int32)(unsafe.Add(a, uint32(n)+68))
	Fn1876(m, b+112, oa+8, b+368, bM)
	a = m.M
	ob = *(*int32)(unsafe.Add(a, uint32(b)+112))
	switch ob + 1 {
	case 0:
		goto bX
	case 1:
		goto bY
	default:
	}
	tM = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = tM
	tN = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = tN
	tO = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = tO
	tP = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = tP
	tQ = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(d))) = tQ
o:
	dC = *(*int32)(unsafe.Add(a, uint32(p)))
	if bR != 0 {
		goto bZ
	}
	if 1073741823 < dC {
		aj = b
		ak = w
		al = x
		goto c
	}
	jL = dC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = jL
	if jL == 0 {
		goto Y
	}
	aj = b
	ak = w
	al = x
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c9
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c7
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = da
	*(*int32)(unsafe.Add(a, uint32(d))) = c8
	tt = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = tt
	tu = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = tu
	tv = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = tv
	aj = b
	ak = w
	al = x
	goto c
bh:
	tq = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = tq
	tr = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = tr
	ts = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ts
	n4 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	n5 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	hw = 1
	c7 = n5
	c8 = hw
	c9 = n4
	da = hw
	goto p
m:
	if c6 != 0 {
		goto C
	}
	Fn613(m, b+464, F, w)
	a = m.M
	nY = *(*int32)(unsafe.Add(a, uint32(b)+464))
	if nY != 0 {
		goto b0
	}
	hu = *(*int32)(unsafe.Add(a, uint32(b)+468))
	if hu == 0 {
		goto C
	}
	Fn1875(m, b+464, hu)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(b)+468))
	hv = *(*int32)(unsafe.Add(a, uint32(b)+464))
	if hv != -1 {
		goto b1
	}
	if eE == 2 {
		goto C
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(b)+472))
	p = nZ
	K = aa
	bR = eE
	C = F
	L = J
	N = aQ
	O = ab
	goto D
ba:
	g7 = n + 32
	g8 = 0
	g9 = base.B2i32(g1 == g8) & base.B2i32(em != g8)
	if uint32(g0) < 2 {
		aa = b6
		F = g7
		c6 = g9
		J = b7
		aQ = b8
		ab = b9
		goto m
	}
	en = em
	eo = g7
	ep = g9
	eq = n + 4
	goto bb
b2:
	aa = eA
	F = eo
	c6 = ep
	J = eB
	aQ = eC
	ab = eD
	goto m
be:
	bP = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if bP == 0 {
		goto b3
	}
	nj = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	nk = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[21])))
	if nk == 2 {
		goto b4
	}
	Fn187(m, b+607)
	a = m.M
b4:
	nl = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[22])))
	if hc == nm {
		goto b5
	}
	hd = 0
	nn = m.G0
	he = 48
	H = nn - he
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = bP
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(H)+8)) = uint8(hd)
	*(*uint8)(unsafe.Add(a, uint32(H)+36)) = uint8(hd)
	no = 1
	*(*uint8)(unsafe.Add(a, uint32(H)+47)) = uint8(no)
	Fn3039(m, H+36, H+47)
	a = m.M
	sM = *(*int64)(unsafe.Add(a, uint32(H)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = sM
	sN = *(*int64)(unsafe.Add(a, uint32(H)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = sN
	sO = *(*int64)(unsafe.Add(a, uint32(H)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = sO
	sP = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(q))) = sP
	m.G0 = H + he
	sQ = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = sQ
	sR = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = sR
	sS = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = sS
	sT = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = sT
	cW = bP
	cX = hc
	goto Q
bf:
	hb = ni
	goto bg
b5:
	Fn193(m, bP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	Fn189(m, b+112)
	a = m.M
	cW = bP
	cX = er
	goto Q
S:
	ht = be + 24
	if ht != eq+en*24 {
		er = eA
		be = ht
		es = eB
		et = eC
		eu = eD
		goto bc
	}
	goto b2
b6:
	eA = c5
	eB = bi
	eC = bj
	eD = bk
	goto S
g:
	ez = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ez {
		c5 = ez
		goto Z
	}
	c4 = ez + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c4
	if c4 != 0 {
		c5 = c4
		goto Z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	c5 = c4
Z:
	if bh != 0 {
		E = bh
		ev = ev + -16
		bQ = bQ + 16
		ew = c5
		ca = bi
		cb = bj
		cc = bk
		goto bi
	}
	goto b6
T:
	ho = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ho {
		goto aa
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hp
	if hp != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aa:
	if cZ == 0 {
		goto b7
	}
	bh = cZ
	bi = aP
	bj = Z
	bk = bg
	goto g
b8:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	nU = m.G1
	Fn167(m, nU+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	nJ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(nJ)+84))
	if c1&268435456 == 0 {
		goto ca
	}
	p = E
	K = ew
	bR = 0
	C = be
	L = ca
	N = cb
	O = cc
	goto D
bl:
	sV = int64(*(*uint32)(unsafe.Add(a, uint32(bQ+4))))
	hj = m.Env.PyLong_FromLongLong(m, 0-sV)
	a = m.M
	if hj == 0 {
		goto b9
	}
	bf = hj
	goto z
bk:
	sU = int64(*(*uint32)(unsafe.Add(a, uint32(bQ+4))))
	hi = m.Env.PyLong_FromUnsignedLongLong(m, sU)
	a = m.M
	if hi != 0 {
		bf = hi
		goto z
	}
	ny = m.G1
	Fn167(m, ny+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	nG = *(*int32)(unsafe.Add(a, uint32(b)+408))
	nH = *(*int32)(unsafe.Add(a, uint32(b)+412))
	nI = *(*int32)(unsafe.Add(a, uint32(b)+416))
	aP = nH
	Z = nI
	bg = nG
	goto T
bm:
	Fn189(m, b+392)
	a = m.M
	goto ab
bo:
	hk = 0
	nE = m.G0
	hl = 48
	I = nE - hl
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = c0
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(I)+8)) = uint8(hk)
	*(*uint8)(unsafe.Add(a, uint32(I)+36)) = uint8(hk)
	nF = 1
	*(*uint8)(unsafe.Add(a, uint32(I)+47)) = uint8(nF)
	Fn3039(m, I+36, I+47)
	a = m.M
	sW = *(*int64)(unsafe.Add(a, uint32(I)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = sW
	sX = *(*int64)(unsafe.Add(a, uint32(I)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = sX
	sY = *(*int64)(unsafe.Add(a, uint32(I)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = sY
	sZ = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(q))) = sZ
	m.G0 = I + hl
	s0 = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = s0
	s1 = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s1
	s2 = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = s2
	s3 = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = s3
	goto ab
ca:
	nK = m.G6
	ce = *(*int32)(unsafe.Add(a, uint32(nK)))
	if 1073741823 < ce {
		c2 = c1
		goto E
	}
	nL = m.G6
	*(*int32)(unsafe.Add(a, uint32(nL))) = ce + 1
	if ce == 1073741823 {
		c2 = c1
		goto E
	}
	nM = m.G6
	*(*int32)(unsafe.Add(a, uint32(nM))) = ce
	if ce != 0 {
		c2 = c1
		goto E
	}
	nN = m.G6
	m.Env.X_Py_Dealloc(m, nN)
	a = m.M
	nO = *(*int32)(unsafe.Add(a, uint32(E)+4))
	nP = *(*int32)(unsafe.Add(a, uint32(nO)+84))
	c2 = nP
E:
	if c2&536870912 != 0 {
		p = E
		K = ew
		bR = 1
		C = be
		L = ca
		N = cb
		O = cc
		goto D
	}
	nQ = m.G14
	cf = *(*int32)(unsafe.Add(a, uint32(nQ)))
	if 1073741823 < cf {
		goto F
	}
	nR = m.G14
	*(*int32)(unsafe.Add(a, uint32(nR))) = cf + 1
	if cf == 1073741823 {
		goto F
	}
	nS = m.G14
	*(*int32)(unsafe.Add(a, uint32(nS))) = cf
	if cf != 0 {
		goto F
	}
	nT = m.G14
	m.Env.X_Py_Dealloc(m, nT)
	a = m.M
F:
	af = m.Env.Malloc(m, int32(72))
	a = m.M
	if af == 0 {
		goto b8
	}
	cg = *(*int32)(unsafe.Add(a, uint32(E)))
	if cg < 1073741824 {
		goto cb
	}
	ch = m.G1
	s4 = *(*int64)(unsafe.Add(a, uint32(ch)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = s4
	s5 = *(*int64)(unsafe.Add(a, uint32(ch)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = s5
	s6 = *(*int64)(unsafe.Add(a, uint32(ch)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = s6
	s7 = *(*int64)(unsafe.Add(a, uint32(ch)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = s7
	s8 = *(*int64)(unsafe.Add(a, uint32(ch)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = s8
G:
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = E
	hm = -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hm
	te = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = te
	tf = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(af)+16)) = tf
	tg = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(af)+24)) = tg
	th = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(af)+32)) = th
	ti = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(af)+40)) = ti
	tj = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(af)+48)) = tj
	*(*int32)(unsafe.Add(a, uint32(af)+56)) = hm
	hn = 1
	c7 = af
	c8 = 0
	c9 = hn
	da = hn
	goto p
cb:
	*(*int32)(unsafe.Add(a, uint32(E))) = cg + 1
	ci = m.G1
	s9 = *(*int64)(unsafe.Add(a, uint32(ci)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = s9
	ta = *(*int64)(unsafe.Add(a, uint32(ci)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ta
	tb = *(*int64)(unsafe.Add(a, uint32(ci)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = tb
	tc = *(*int64)(unsafe.Add(a, uint32(ci)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = tc
	td = *(*int64)(unsafe.Add(a, uint32(ci)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = td
	if cg == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cg
	if cg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto G
b7:
	if bg == 0 {
		bh = cZ
		bi = aP
		bj = Z
		bk = bg
		goto g
	}
	if aP == 0 {
		goto cc
	}
	hq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if hq == 0 {
		goto cd
	}
	m.T0[hq].(func(*base.Module, int32))(m, aP)
	a = m.M
cd:
	nV = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if nV == 0 {
		bh = ex
		bi = aP
		bj = Z
		bk = bg
		goto g
	}
	m.Env.Free(m, aP)
	a = m.M
	bh = ex
	bi = aP
	bj = Z
	bk = bg
	goto g
cc:
	nW = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[15])))
	if 0 < nX {
		goto ce
	}
	Fn224(m, Z)
	a = m.M
	c3 = 0
H:
	bh = 0
	bi = c3
	bj = Z
	bk = bg
	goto g
ce:
	ey = 0
	hr = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hr {
		c3 = ey
		goto H
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hs
	if hs != 0 {
		c3 = ey
		goto H
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	c3 = ey
	goto H
b1:
	tn = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = tn
	to = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = to
	tp = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = tp
	n2 = *(*int32)(unsafe.Add(a, uint32(b)+472))
	n3 = *(*int32)(unsafe.Add(a, uint32(b)+476))
	c7 = n2
	c8 = hv
	c9 = n3
	da = eE
	goto p
b0:
	tk = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = tk
	tl = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = tl
	tm = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = tm
	n0 = *(*int32)(unsafe.Add(a, uint32(b)+472))
	n1 = *(*int32)(unsafe.Add(a, uint32(b)+476))
	c7 = n0
	c8 = 1
	c9 = n1
	da = F
	goto p
ac:
	jQ = m.G1
	qz = m.G0
	aU = qz - 32
	m.G0 = aU
	*(*int32)(unsafe.Add(a, uint32(aU)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = jQ + 50908
	qA = 1
	*(*uint16)(unsafe.Add(a, uint32(aU)+28)) = uint16(qA)
	*(*int32)(unsafe.Add(a, uint32(aU)+24)) = jQ + 495620
	*(*int32)(unsafe.Add(a, uint32(aU)+20)) = aU + 12
	Fn2772(m, aU+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	dD = *(*int32)(unsafe.Add(a, uint32(p)))
	if bR != 0 {
		goto cf
	}
	if 1073741823 < dD {
		R = y
		T = C
		U = z
		V = A
		W = B
		goto a
	}
	jO = dD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = jO
	if jO == 0 {
		goto ad
	}
	R = y
	T = C
	U = z
	V = A
	W = B
	goto a
Y:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	aj = b
	ak = w
	al = x
	goto c
ae:
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = jN
	if jN != 0 {
		aj = b
		ak = w
		al = x
		goto c
	}
	goto Y
h:
	fE = *(*int32)(unsafe.Add(a, uint32(b)+288))
	jI = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < jI {
		goto af
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = jJ
	if jJ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
af:
	jK = *(*int32)(unsafe.Add(a, uint32(p)))
	if jK < 1073741824 {
		jM = jK
		goto ae
	}
	aj = b
	ak = w
	al = x
	goto c
ag:
	jE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < jE {
		goto ah
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = jF
	if jF != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ah:
	jG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < jG {
		goto h
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = jH
	if jH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto h
cg:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aT
	qh = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(qh)+87)))
	if qi&32 != 0 {
		goto ch
	}
	qj = m.G14
	jx = *(*int32)(unsafe.Add(a, uint32(qj)))
	if 1073741823 < jx {
		goto ci
	}
	qk = m.G14
	*(*int32)(unsafe.Add(a, uint32(qk))) = jx + 1
ci:
	ql = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = ql
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = aT
	fD = m.G1
	qm = m.G0
	am = qm - 32
	m.G0 = am
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(am))) = fD + 475994
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = fD + 493008
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = b + 464
	jy = m.G2
	mE = 32
	jz = 8
	*(*int64)(unsafe.Add(a, uint32(am)+24)) = base.I64_extend_i32_u(jy+28)<<(uint(mE)%64) | base.I64_extend_i32_u(am+jz)
	*(*int64)(unsafe.Add(a, uint32(am)+16)) = base.I64_extend_i32_u(jy+jz)<<(uint(mE)%64) | base.I64_extend_i32_u(am)
	qn = m.G1
	Fn217(m, qn+3518, am+16, fD+493024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	p4 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	jj = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cy = *(*int32)(unsafe.Add(a, uint32(b)+124))
	p5 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dx = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(cy) <= uint32(p5-dx) {
		goto ck
	}
	dy = b + 52
	p6 = m.G0
	bw = p6 - 16
	m.G0 = bw
	fv = cy + dx
	if uint32(cy) <= uint32(fv) {
		goto cl
	}
	jk = 0
	Fn257(m, jk, jk)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	uH = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = uH
	uI = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = uI
	uJ = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = uJ
	uK = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = uK
	uL = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(d))) = uL
	goto o
cn:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
co:
	ig = p
	bq = K
	aR = L
	br = N
	dk = O
cp:
	pd = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if pd == -1 {
		goto cq
	}
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = e5
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = e5
	pe = m.Env.PyDict_Next(m, ig, nf, b+392, b+464)
	a = m.M
	if pe == e5 {
		goto cr
	}
	pf = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = pf + -1
	t = *(*int32)(unsafe.Add(a, uint32(b)+392))
	ih = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ih {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ih + 1
cs:
	D = *(*int32)(unsafe.Add(a, uint32(b)+464))
	ii = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ii {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ii + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = D
	ij = 1
	Fn1967(m, b+248, b+344, ij, 0)
	a = m.M
	pg = *(*int32)(unsafe.Add(a, uint32(b)+248))
	switch pg + ij {
	case 0:
		goto cu
	case 1:
		goto cv
	default:
	}
	uC = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = uC
	uD = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = uD
	uE = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = uE
	uF = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = uF
	uG = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(d))) = uG
	goto ag
cw:
	cn = *(*int32)(unsafe.Add(a, uint32(p)))
	if cn < 1073741824 {
		goto cx
	}
	co = m.G1
	t1 = *(*int64)(unsafe.Add(a, uint32(co)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = t1
	t2 = *(*int64)(unsafe.Add(a, uint32(co)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = t2
	t3 = *(*int64)(unsafe.Add(a, uint32(co)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = t3
	t4 = *(*int64)(unsafe.Add(a, uint32(co)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = t4
	t5 = *(*int64)(unsafe.Add(a, uint32(co)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(s))) = t5
	ia = -1
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = ia
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = ia
I:
	o3 = *(*int32)(unsafe.Add(a, uint32(n)+60))
	o4 = *(*int32)(unsafe.Add(a, uint32(n)+64))
	Fn1963(m, b+464, C, b+392, bN&1, o3, o4)
	a = m.M
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	o5 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if e2 != o5 {
		goto ai
	}
	dj = b + 52
	o6 = m.G0
	bp = o6 - 16
	m.G0 = bp
	e3 = 4
	ic = *(*int32)(unsafe.Add(a, uint32(dj)))
	o7 = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	id = ic << 1
	if uint32(e3) < uint32(id) {
		goto cy
	}
	e4 = e3
cz:
	Fn259(m, bp+e3, ic, o7, e4, 8, 72)
	a = m.M
	o8 = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if o8 != 1 {
		goto cA
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	pa = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	Fn257(m, o9, pa)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cB:
	tW = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = tW
	tX = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = tX
	tY = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = tY
	tZ = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = tZ
	t0 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(d))) = t0
	goto o
cC:
	oQ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	hW = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cm = *(*int32)(unsafe.Add(a, uint32(b)+124))
	oR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dg = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(cm) <= uint32(oR-dg) {
		goto cD
	}
	dh = b + 52
	oS = m.G0
	bo = oS - 16
	m.G0 = bo
	eU = cm + dg
	if uint32(cm) <= uint32(eU) {
		goto cE
	}
	hX = 0
	Fn257(m, hX, hX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cF:
	oN = *(*int32)(unsafe.Add(a, uint32(n)+56))
	oO = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn579(m, b+464, x, oN, oO)
	a = m.M
	tR = *(*int64)(unsafe.Add(a, uint32(b)+464))
	if tR != 1 {
		y = K
		z = L
		A = N
		B = O
		goto b
	}
	mw = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = mz
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = mz
	tS = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = tS
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = my
	tT = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = tT
	*(*int64)(unsafe.Add(a, uint32(b)+484)) = mx
	tU = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = tU
	*(*int64)(unsafe.Add(a, uint32(b)+492)) = mw
	tV = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = tV
	oP = *(*int32)(unsafe.Add(a, uint32(b)+496))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = oP
	goto o
bY:
	oA = *(*int32)(unsafe.Add(a, uint32(b)+116))
	hI = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cl = *(*int32)(unsafe.Add(a, uint32(b)+124))
	oB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dd = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(cl) <= uint32(oB-dd) {
		goto cG
	}
	de = b + 52
	oC = m.G0
	bn = oC - 16
	m.G0 = bn
	eM = cl + dd
	if uint32(cl) <= uint32(eM) {
		goto cH
	}
	hJ = 0
	Fn257(m, hJ, hJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	or = *(*int32)(unsafe.Add(a, uint32(b)+116))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+244))
	os = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if eJ != os {
		goto aj
	}
	dc = b + 236
	ot = m.G0
	bm = ot - 16
	m.G0 = bm
	eK = 4
	hF = *(*int32)(unsafe.Add(a, uint32(dc)))
	ou = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	hG = hF << 1
	if uint32(eK) < uint32(hG) {
		goto cI
	}
	eL = eK
cJ:
	hH = 4
	Fn3040(m, bm+eK, hF, ou, eL, hH, hH)
	a = m.M
	ov = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	if ov != 1 {
		goto cK
	}
	ow = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	ox = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	Fn257(m, ow, ox)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	op = *(*int32)(unsafe.Add(a, uint32(n)+68))
	Fn1876(m, b+112, op+8, b+368, bM)
	a = m.M
	oq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	switch oq + 1 {
	case 0:
		goto cg
	case 1:
		goto cj
	default:
		goto cm
	}
bV:
	if bR != 1 {
		goto cw
	}
	hE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hE {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = hE + 1
cL:
	eI = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = p
	oo = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if eI == oo {
		goto co
	}
	goto ac
bU:
	om = *(*int32)(unsafe.Add(a, uint32(n)+68))
	Fn1876(m, b+112, om+8, b+368, bM)
	a = m.M
	on = *(*int32)(unsafe.Add(a, uint32(b)+112))
	switch on + 1 {
	case 0:
		goto cF
	case 1:
		goto cC
	default:
		goto cB
	}
bT:
	ag = m.Env.Malloc(m, int32(72))
	a = m.M
	if ag == 0 {
		goto cn
	}
	hx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hx {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = hx + 1
cM:
	cj = m.G1
	tw = *(*int64)(unsafe.Add(a, uint32(cj)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(q))) = tw
	tx = *(*int64)(unsafe.Add(a, uint32(cj)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = tx
	ty = *(*int64)(unsafe.Add(a, uint32(cj)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = ty
	tz = *(*int64)(unsafe.Add(a, uint32(cj)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = tz
	tA = *(*int64)(unsafe.Add(a, uint32(cj)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = tA
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = p
	hy = -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hy
	tB = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = tB
	tC = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(ag)+16)) = tC
	tD = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(ag)+24)) = tD
	tE = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(ag)+32)) = tE
	tF = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(ag)+40)) = tF
	tG = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(ag)+48)) = tG
	*(*int32)(unsafe.Add(a, uint32(ag)+56)) = hy
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 4294967296
	hz = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hz {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = hz + 1
cN:
	ck = m.G1
	tH = *(*int64)(unsafe.Add(a, uint32(ck)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = tH
	tI = *(*int64)(unsafe.Add(a, uint32(ck)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = tI
	tJ = *(*int64)(unsafe.Add(a, uint32(ck)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = tJ
	tK = *(*int64)(unsafe.Add(a, uint32(ck)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = tK
	tL = *(*int64)(unsafe.Add(a, uint32(ck)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(s))) = tL
	hA = -1
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = hA
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = hA
	oc = *(*int32)(unsafe.Add(a, uint32(n)+60))
	od = *(*int32)(unsafe.Add(a, uint32(n)+64))
	Fn1963(m, b+464, C, b+392, bN&1, oc, od)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	oe = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if eF != oe {
		goto ak
	}
	db = b + 52
	of = m.G0
	bl = of - 16
	m.G0 = bl
	eG = 4
	hB = *(*int32)(unsafe.Add(a, uint32(db)))
	og = *(*int32)(unsafe.Add(a, uint32(db)+4))
	hC = hB << 1
	if uint32(eG) < uint32(hC) {
		goto cO
	}
	eH = eG
cP:
	Fn259(m, bl+eG, hB, og, eH, 8, 72)
	a = m.M
	oh = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	if oh != 1 {
		goto cQ
	}
	oi = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	oj = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	Fn257(m, oi, oj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	ol = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hD = 72
	base.MemoryCopy(m, ol+eF*hD, b+464, hD)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eF + 1
	Fn1261(m, b+112)
	a = m.M
	y = K
	z = L
	A = N
	B = O
	goto b
cO:
	eH = hC
	goto cP
cQ:
	ok = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	*(*int32)(unsafe.Add(a, uint32(db))) = eH
	*(*int32)(unsafe.Add(a, uint32(db)+4)) = ok
	m.G0 = bl + 16
	goto ak
aj:
	oz = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(oz+eJ<<2))) = or
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eJ + 1
	y = K
	z = L
	A = N
	B = O
	goto b
cI:
	eL = hG
	goto cJ
cK:
	oy = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	*(*int32)(unsafe.Add(a, uint32(dc))) = eL
	*(*int32)(unsafe.Add(a, uint32(dc)+4)) = oy
	m.G0 = bm + 16
	goto aj
al:
	if oA == 0 {
		goto cR
	}
	m.Env.Free(m, hI)
	a = m.M
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hU
	y = hV
	z = L
	A = N
	B = O
	goto b
am:
	hN = 72
	eR = hM + eQ*hN
	eS = hI
	hO = eQ
	hP = cl * hN
cS:
	hQ = b + 464
	df = 72
	base.MemoryCopy(m, hQ, eS, df)
	hR = b + 392
	hS = 1
	oL = *(*int32)(unsafe.Add(a, uint32(n)+60))
	oM = *(*int32)(unsafe.Add(a, uint32(n)+64))
	Fn1963(m, hR, C, hQ, bN&hS, oL, oM)
	a = m.M
	base.MemoryCopy(m, eR, hR, df)
	hT = hO + hS
	eT = hP + -72
	if eT != 0 {
		eR = eR + df
		eS = eS + df
		hO = hT
		hP = eT
		goto cS
	}
	hU = hT
	hV = eT
	goto al
cG:
	if cl == 0 {
		hU = dd
		hV = K
		goto al
	}
	oK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hM = oK
	eQ = dd
	goto am
cT:
	oI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oJ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hM = oI
	eQ = oJ
	goto am
cH:
	eN = 4
	hK = *(*int32)(unsafe.Add(a, uint32(de)))
	oD = *(*int32)(unsafe.Add(a, uint32(de)+4))
	hL = hK << 1
	if uint32(eM) < uint32(hL) {
		goto cU
	}
	eO = eM
cV:
	if uint32(eO) < uint32(eN) {
		goto cW
	}
	eP = eO
cX:
	Fn259(m, bn+eN, hK, oD, eP, 8, 72)
	a = m.M
	oE = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	if oE != 1 {
		goto cY
	}
	oF = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	oG = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	Fn257(m, oF, oG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cU:
	eO = hL
	goto cV
cW:
	eP = eN
	goto cX
cY:
	oH = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	*(*int32)(unsafe.Add(a, uint32(de))) = eP
	*(*int32)(unsafe.Add(a, uint32(de)+4)) = oH
	m.G0 = bn + 16
	goto cT
an:
	if oQ == 0 {
		goto cZ
	}
	m.Env.Free(m, hW)
	a = m.M
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h8
	y = h9
	z = L
	A = N
	B = O
	goto b
ao:
	h1 = 72
	eZ = h0 + eY*h1
	e0 = hW
	h2 = eY
	h3 = cm * h1
c0:
	h4 = b + 464
	di = 72
	base.MemoryCopy(m, h4, e0, di)
	h5 = b + 392
	h6 = 1
	o1 = *(*int32)(unsafe.Add(a, uint32(n)+60))
	o2 = *(*int32)(unsafe.Add(a, uint32(n)+64))
	Fn1963(m, h5, C, h4, bN&h6, o1, o2)
	a = m.M
	base.MemoryCopy(m, eZ, h5, di)
	h7 = h2 + h6
	e1 = h3 + -72
	if e1 != 0 {
		eZ = eZ + di
		e0 = e0 + di
		h2 = h7
		h3 = e1
		goto c0
	}
	h8 = h7
	h9 = e1
	goto an
cD:
	if cm == 0 {
		h8 = dg
		h9 = K
		goto an
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	h0 = o0
	eY = dg
	goto ao
c1:
	oY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	h0 = oY
	eY = oZ
	goto ao
cE:
	eV = 4
	hY = *(*int32)(unsafe.Add(a, uint32(dh)))
	oT = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	hZ = hY << 1
	if uint32(eU) < uint32(hZ) {
		goto c2
	}
	eW = eU
c3:
	if uint32(eW) < uint32(eV) {
		goto c4
	}
	eX = eW
c5:
	Fn259(m, bo+eV, hY, oT, eX, 8, 72)
	a = m.M
	oU = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	if oU != 1 {
		goto c6
	}
	oV = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	oW = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	Fn257(m, oV, oW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c2:
	eW = hZ
	goto c3
c4:
	eX = eV
	goto c5
c6:
	oX = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	*(*int32)(unsafe.Add(a, uint32(dh))) = eX
	*(*int32)(unsafe.Add(a, uint32(dh)+4)) = oX
	m.G0 = bo + 16
	goto c1
cx:
	*(*int32)(unsafe.Add(a, uint32(p))) = cn + 1
	cp = m.G1
	t6 = *(*int64)(unsafe.Add(a, uint32(cp)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(s))) = t6
	t7 = *(*int64)(unsafe.Add(a, uint32(cp)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = t7
	t8 = *(*int64)(unsafe.Add(a, uint32(cp)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = t8
	t9 = *(*int64)(unsafe.Add(a, uint32(cp)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = t9
	ua = *(*int64)(unsafe.Add(a, uint32(cp)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = ua
	ib = -1
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = ib
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = ib
	if cn == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cn
	if cn != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto I
ai:
	pc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ie = 72
	base.MemoryCopy(m, pc+e2*ie, b+464, ie)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e2 + 1
	R = K
	T = C
	U = L
	V = N
	W = O
	goto a
cy:
	e4 = id
	goto cz
cA:
	pb = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	*(*int32)(unsafe.Add(a, uint32(dj))) = e4
	*(*int32)(unsafe.Add(a, uint32(dj)+4)) = pb
	m.G0 = bp + 16
	goto ai
i:
	p2 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	ji = *(*int32)(unsafe.Add(a, uint32(b)+288))
	p3 = *(*int32)(unsafe.Add(a, uint32(ji)+8))
	if p2 != p3 {
		goto ac
	}
	ig = ji
	bq = bT
	aR = bU
	br = bV
	dk = D
	goto cp
ap:
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	bT = jf
	bU = jg
	bV = jh
	goto i
J:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = fu
	Fn1887(m, b+304)
	a = m.M
	jb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < jb {
		goto aq
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = jc
	if jc != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aq:
	jd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < jd {
		bT = cv
		bU = cw
		bV = cx
		goto i
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = je
	if je != 0 {
		bT = cv
		bU = cw
		bV = cx
		goto i
	}
	jf = cv
	jg = cw
	jh = cx
	goto ap
c7:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c8:
	p0 = m.G1
	p1 = m.G1
	Fn217(m, p1+206209, 145, p0+518612)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c9:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+260))
	dq = *(*int32)(unsafe.Add(a, uint32(b)+256))
	pH = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = pH
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = dq
	iR = iQ * 72
	iS = dq + iR
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = iS
	if iQ == 0 {
		fu = dq
		cv = bq
		cw = aR
		cx = br
		goto J
	}
	S = dq
	iT = bq
	iU = iR
	iV = aR
	fm = br
da:
	iW = *(*int32)(unsafe.Add(a, uint32(S+56)))
	if iW == -2 {
		goto db
	}
	up = *(*int64)(unsafe.Add(a, uint32(S+60)))
	*(*int64)(unsafe.Add(a, uint32(g2))) = up
	pI = *(*int32)(unsafe.Add(a, uint32(S+68)))
	*(*int32)(unsafe.Add(a, uint32(g2)+8)) = pI
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = iW
	uq = *(*int64)(unsafe.Add(a, uint32(S)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = uq
	ur = *(*int64)(unsafe.Add(a, uint32(S)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ur
	us = *(*int64)(unsafe.Add(a, uint32(S)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = us
	ut = *(*int64)(unsafe.Add(a, uint32(S)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ut
	uu = *(*int64)(unsafe.Add(a, uint32(S)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = uu
	uv = *(*int64)(unsafe.Add(a, uint32(S)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = uv
	uw = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = uw
	iX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741824 <= iX {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = iX + 1
dc:
	Fn1971(m, b+464, b+112, t)
	a = m.M
	pJ = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[15])))
	if pK <= 0 {
		goto c8
	}
	dr = *(*int32)(unsafe.Add(a, uint32(n)+56))
	iY = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < iY {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = iY + 1
dd:
	iZ = *(*int32)(unsafe.Add(a, uint32(n)+64))
	ds = *(*int32)(unsafe.Add(a, uint32(n)+60))
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if i0 == -1 {
		goto de
	}
	dt = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if dt != i0 {
		goto ar
	}
	pL = m.G0
	bu = pL - 16
	m.G0 = bu
	fn = 4
	i1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	pM = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	i2 = i1 << 1
	if uint32(fn) < uint32(i2) {
		goto df
	}
	fo = fn
dg:
	Fn259(m, bu+fn, i1, pM, fo, 8, 16)
	a = m.M
	pN = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	if pN != 1 {
		goto dh
	}
	pO = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	pP = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	Fn257(m, pO, pP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
di:
	uk = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = uk
	ul = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ul
	um = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = um
	un = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = un
	uo = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(d))) = uo
	goto ag
cq:
	iP = m.G1
	pF = m.G0
	aS = pF - 32
	m.G0 = aS
	*(*int32)(unsafe.Add(a, uint32(aS)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = iP + 50868
	pG = 1
	*(*uint16)(unsafe.Add(a, uint32(aS)+28)) = uint16(pG)
	*(*int32)(unsafe.Add(a, uint32(aS)+24)) = iP + 495604
	*(*int32)(unsafe.Add(a, uint32(aS)+20)) = aS + 12
	Fn2772(m, aS+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+256))
	im = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if im == -2 {
		goto dj
	}
	if im < 1 {
		goto q
	}
	m.Env.Free(m, dl)
	a = m.M
q:
	ph = *(*int32)(unsafe.Add(a, uint32(n)+68))
	Fn1891(m, b+112, ph+8, b+356, bM)
	a = m.M
	pi = *(*int32)(unsafe.Add(a, uint32(b)+112))
	switch pi + 1 {
	case 0:
		goto dk
	case 1:
		goto dl
	default:
		goto di
	}
cr:
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	ik = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < ik {
		y = bq
		z = aR
		A = br
		B = dk
		goto b
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = il
	if il != 0 {
		y = bq
		z = aR
		A = br
		B = dk
		goto b
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
	y = bq
	z = aR
	A = br
	B = dk
	goto b
dj:
	in = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < in {
		goto q
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = io
	if io != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
	goto q
as:
	iL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < iL {
		goto at
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = iM
	if iM != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
at:
	if iK == 0 {
		bT = cr
		bU = cs
		bV = ct
		goto i
	}
	iN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iN {
		bT = cr
		bU = cs
		bV = ct
		goto i
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = iO
	if iO != 0 {
		bT = cr
		bU = cs
		bV = ct
		goto i
	}
	jf = cr
	jg = cs
	jh = ct
	goto ap
dm:
	iK = 0
	cr = bq
	cs = aR
	ct = br
	goto as
dl:
	pl = *(*int32)(unsafe.Add(a, uint32(b)+116))
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cq = *(*int32)(unsafe.Add(a, uint32(b)+124))
	pm = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dm = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(cq) <= uint32(pm-dm) {
		goto dn
	}
	dn = b + 52
	pn = m.G0
	bs = pn - 16
	m.G0 = bs
	e8 = cq + dm
	if uint32(cq) <= uint32(e8) {
		goto do
	}
	ir = 0
	Fn257(m, ir, ir)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dk:
	pj = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn547(m, b+464, x, t, pj)
	a = m.M
	ub = *(*int64)(unsafe.Add(a, uint32(b)+464))
	if ub != 1 {
		goto dm
	}
	mA = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = mD
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = mD
	uc = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = uc
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = mC
	ud = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = ud
	*(*int64)(unsafe.Add(a, uint32(b)+484)) = mB
	ue = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = ue
	*(*int64)(unsafe.Add(a, uint32(b)+492)) = mA
	uf = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = uf
	pk = *(*int32)(unsafe.Add(a, uint32(b)+496))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = pk
	ip = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ip {
		goto h
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = iq
	if iq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto h
au:
	if pl == 0 {
		goto dp
	}
	m.Env.Free(m, e7)
	a = m.M
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fl
	iK = 1
	cr = fl
	cs = iJ
	ct = e7
	goto as
av:
	iv = 72
	fd = e7
	fe = iu + fc*iv
	iw = fc
	ix = cq * iv
dq:
	base.MemoryCopy(m, b+464, fd, int32(72))
	iy = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iy {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = iy + 1
dr:
	Fn1314(m, b+392, t)
	a = m.M
	iz = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iz {
		goto aw
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = iA
	if iA != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aw:
	ff = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if ff == -1 {
		goto ds
	}
	fg = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if fg != ff {
		goto ax
	}
	pw = m.G0
	bt = pw - 16
	m.G0 = bt
	fh = 4
	iB = *(*int32)(unsafe.Add(a, uint32(Y)))
	px = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	iC = iB << 1
	if uint32(fh) < uint32(iC) {
		goto dt
	}
	fi = fh
du:
	Fn259(m, bt+fh, iB, px, fi, 8, 16)
	a = m.M
	py = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	if py != 1 {
		goto dv
	}
	pz = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	pA = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	Fn257(m, pz, pA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dn:
	if cq == 0 {
		fl = dm
		iJ = aR
		goto au
	}
	pv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	iu = pv
	fc = dm
	goto av
dw:
	pt = *(*int32)(unsafe.Add(a, uint32(b)+56))
	pu = *(*int32)(unsafe.Add(a, uint32(b)+60))
	iu = pt
	fc = pu
	goto av
do:
	e9 = 4
	is = *(*int32)(unsafe.Add(a, uint32(dn)))
	po = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	it = is << 1
	if uint32(e8) < uint32(it) {
		goto dx
	}
	fa = e8
dy:
	if uint32(fa) < uint32(e9) {
		goto dz
	}
	fb = fa
dA:
	Fn259(m, bs+e9, is, po, fb, 8, 72)
	a = m.M
	pp = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if pp != 1 {
		goto dB
	}
	pq = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	pr = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	Fn257(m, pq, pr)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dx:
	fa = it
	goto dy
dz:
	fb = e9
	goto dA
dB:
	ps = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	*(*int32)(unsafe.Add(a, uint32(dn))) = fb
	*(*int32)(unsafe.Add(a, uint32(dn)+4)) = ps
	m.G0 = bs + 16
	goto dw
dC:
	fl = iH
	iJ = iE
	goto au
ay:
	dp = 72
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = iD
	iF = b + 392
	fk = b + 464
	base.MemoryCopy(m, iF, fk, dp)
	iG = 1
	pD = *(*int32)(unsafe.Add(a, uint32(n)+60))
	pE = *(*int32)(unsafe.Add(a, uint32(n)+64))
	Fn1963(m, fk, C, iF, bN&iG, pD, pE)
	a = m.M
	base.MemoryCopy(m, fe, fk, dp)
	iH = iw + iG
	iI = ix + -72
	if iI != 0 {
		fd = fd + dp
		fe = fe + dp
		iw = iH
		ix = iI
		goto dq
	}
	goto dC
ds:
	do = m.Env.Malloc(m, int32(48))
	a = m.M
	if do == 0 {
		goto c9
	}
	ui = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(do)+8)) = ui
	uj = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(do))) = uj
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = do
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = 3
	iD = 1
	iE = ff
	goto ay
ax:
	pC = *(*int32)(unsafe.Add(a, uint32(b)+524))
	fj = pC + fg<<4
	ug = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(fj))) = ug
	uh = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(fj)+8)) = uh
	iD = fg + 1
	iE = fj
	goto ay
dt:
	fi = iC
	goto du
dv:
	pB = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	*(*int32)(unsafe.Add(a, uint32(Y))) = fi
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = pB
	m.G0 = bt + 16
	goto ax
dD:
	fu = iS
	cv = dv
	cw = ds
	cx = fp
	goto J
az:
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = dv
	i5 = b + 392
	i6 = b + 464
	i7 = 72
	base.MemoryCopy(m, i5, i6, i7)
	Fn981(m, s)
	a = m.M
	cu = m.G1
	ux = *(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = ux
	uy = *(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = uy
	uz = *(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = uz
	uA = *(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = uA
	uB = *(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(s))) = uB
	base.MemoryCopy(m, i6, i5, i7)
	fq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	pS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if fq != pS {
		goto aA
	}
	dw = b + 52
	pT = m.G0
	bv = pT - 16
	m.G0 = bv
	fr = 4
	i8 = *(*int32)(unsafe.Add(a, uint32(dw)))
	pU = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	i9 = i8 << 1
	if uint32(fr) < uint32(i9) {
		goto dE
	}
	fs = fr
dF:
	Fn259(m, bv+fr, i8, pU, fs, 8, 72)
	a = m.M
	pV = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	if pV != 1 {
		goto dG
	}
	pW = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	pX = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	Fn257(m, pW, pX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
de:
	bS = m.Env.Malloc(m, int32(48))
	a = m.M
	if bS == 0 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(bS)+12)) = iZ
	*(*int32)(unsafe.Add(a, uint32(bS)+8)) = ds
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = dr
	i4 = 1
	*(*int32)(unsafe.Add(a, uint32(bS))) = i4
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = 3
	dv = i4
	fp = fm
	goto az
db:
	fu = S + 72
	cv = iT
	cw = iV
	cx = fm
	goto J
ar:
	pR = *(*int32)(unsafe.Add(a, uint32(b)+524))
	du = pR + dt<<4
	*(*int32)(unsafe.Add(a, uint32(du)+12)) = iZ
	*(*int32)(unsafe.Add(a, uint32(du)+8)) = ds
	*(*int32)(unsafe.Add(a, uint32(du)+4)) = dr
	i3 = 1
	*(*int32)(unsafe.Add(a, uint32(du))) = i3
	dv = dt + i3
	fp = dt
	goto az
df:
	fo = i2
	goto dg
dh:
	pQ = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	*(*int32)(unsafe.Add(a, uint32(Y))) = fo
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = pQ
	m.G0 = bu + 16
	goto ar
aA:
	ft = 72
	pZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	base.MemoryCopy(m, pZ+fq*ft, b+464, ft)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fq + 1
	ja = iU + -72
	if ja != 0 {
		S = S + ft
		iT = dv
		iU = ja
		iV = ds
		fm = fp
		goto da
	}
	goto dD
dE:
	fs = i9
	goto dF
dG:
	pY = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	*(*int32)(unsafe.Add(a, uint32(dw))) = fs
	*(*int32)(unsafe.Add(a, uint32(dw)+4)) = pY
	m.G0 = bv + 16
	goto aA
aB:
	if p4 == 0 {
		goto dH
	}
	m.Env.Free(m, jj)
	a = m.M
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jv
	y = jw
	z = L
	A = N
	B = O
	goto b
aC:
	jo = 72
	fA = jn + fz*jo
	fB = jj
	jp = fz
	jq = cy * jo
dI:
	jr = b + 464
	dz = 72
	base.MemoryCopy(m, jr, fB, dz)
	js = b + 392
	jt = 1
	qf = *(*int32)(unsafe.Add(a, uint32(n)+60))
	qg = *(*int32)(unsafe.Add(a, uint32(n)+64))
	Fn1963(m, js, C, jr, bN&jt, qf, qg)
	a = m.M
	base.MemoryCopy(m, fA, js, dz)
	ju = jp + jt
	fC = jq + -72
	if fC != 0 {
		fA = fA + dz
		fB = fB + dz
		jp = ju
		jq = fC
		goto dI
	}
	jv = ju
	jw = fC
	goto aB
ck:
	if cy == 0 {
		jv = dx
		jw = K
		goto aB
	}
	qe = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jn = qe
	fz = dx
	goto aC
dJ:
	qc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qd = *(*int32)(unsafe.Add(a, uint32(b)+60))
	jn = qc
	fz = qd
	goto aC
cl:
	fw = 4
	jl = *(*int32)(unsafe.Add(a, uint32(dy)))
	p7 = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	jm = jl << 1
	if uint32(fv) < uint32(jm) {
		goto dK
	}
	fx = fv
dL:
	if uint32(fx) < uint32(fw) {
		goto dM
	}
	fy = fx
dN:
	Fn259(m, bw+fw, jl, p7, fy, 8, 72)
	a = m.M
	p8 = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if p8 != 1 {
		goto dO
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	qa = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	Fn257(m, p9, qa)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dK:
	fx = jm
	goto dL
dM:
	fy = fw
	goto dN
dO:
	qb = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	*(*int32)(unsafe.Add(a, uint32(dy))) = fy
	*(*int32)(unsafe.Add(a, uint32(dy)+4)) = qb
	m.G0 = bw + 16
	goto dJ
ch:
	qo = m.Env.PyDict_Update(m, x, aT)
	a = m.M
	if -1 < qo {
		goto dP
	}
	cz = b + 472
	dA = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if dA == 0 {
		goto dQ
	}
	qp = m.G1
	qq = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	qr = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[21])))
	if qr == 2 {
		goto dR
	}
	Fn187(m, b+607)
	a = m.M
dR:
	qs = m.G1
	qt = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[22])))
	if qq == qt {
		goto dS
	}
	dB = b + 472
	jA = 0
	qu = m.G0
	jB = 48
	P = qu - jB
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+32)) = dA
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(P)+8)) = uint8(jA)
	*(*uint8)(unsafe.Add(a, uint32(P)+36)) = uint8(jA)
	qv = 1
	*(*uint8)(unsafe.Add(a, uint32(P)+47)) = uint8(qv)
	Fn3039(m, P+36, P+47)
	a = m.M
	uM = *(*int64)(unsafe.Add(a, uint32(P)+32))
	*(*int64)(unsafe.Add(a, uint32(dB)+24)) = uM
	uN = *(*int64)(unsafe.Add(a, uint32(P)+24))
	*(*int64)(unsafe.Add(a, uint32(dB)+16)) = uN
	uO = *(*int64)(unsafe.Add(a, uint32(P)+16))
	*(*int64)(unsafe.Add(a, uint32(dB)+8)) = uO
	uP = *(*int64)(unsafe.Add(a, uint32(P)+8))
	*(*int64)(unsafe.Add(a, uint32(dB))) = uP
	m.G0 = P + jB
dT:
	mF = *(*int64)(unsafe.Add(a, uint32(cz)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(cz)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(cz)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(cz)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = mI
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = mI
	uQ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = uQ
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = mH
	uR = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = uR
	*(*int64)(unsafe.Add(a, uint32(b)+484)) = mG
	uS = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = uS
	*(*int64)(unsafe.Add(a, uint32(b)+492)) = mF
	uT = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = uT
	qw = *(*int32)(unsafe.Add(a, uint32(b)+496))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = qw
	Fn402(m, b+304)
	a = m.M
	goto o
dS:
	Fn193(m, dA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dP:
	qx = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[15])))
	if 0 < qy {
		goto dU
	}
	Fn224(m, aT)
	a = m.M
	y = K
	z = L
	A = N
	B = O
	goto b
dQ:
	Fn189(m, cz)
	a = m.M
	goto dT
dU:
	jC = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < jC {
		y = K
		z = L
		A = N
		B = O
		goto b
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = jD
	if jD != 0 {
		y = K
		z = L
		A = N
		B = O
		goto b
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	y = K
	z = L
	A = N
	B = O
	goto b
bZ:
	if 1073741823 < dC {
		aj = b
		ak = w
		al = x
		goto c
	}
	jM = dC
	goto ae
ad:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	R = y
	T = C
	U = z
	V = A
	W = B
	goto a
cf:
	if 1073741823 < dD {
		R = y
		T = C
		U = z
		V = A
		W = B
		goto a
	}
	jP = dD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = jP
	if jP != 0 {
		R = y
		T = C
		U = z
		V = A
		W = B
		goto a
	}
	goto ad
dV:
	kA = m.G1
	Fn217(m, kA+211340, 81, kA+493040)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	if ne == 0 {
		goto dW
	}
	kt = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if uint32(kt) < 2 {
		goto dX
	}
	rx = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ry = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ku = rx
	kv = ry
dY:
	if ku != 0 {
		kw = kv
		goto dZ
	}
dW:
	kw = n + 32
dZ:
	Fn1966(m, b+224, kw)
	a = m.M
	kx = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < kx {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = kx + 1
d0:
	vy = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = vy
	vz = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = vz
	vA = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = vA
	vB = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = vB
	vC = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(q))) = vC
	fW = *(*int32)(unsafe.Add(a, uint32(b)+60))
	rz = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if fW != rz {
		goto aD
	}
	dO = b + 52
	rA = m.G0
	bE = rA - 16
	m.G0 = bE
	fX = 4
	ky = *(*int32)(unsafe.Add(a, uint32(dO)))
	rB = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	kz = ky << 1
	if uint32(fX) < uint32(kz) {
		goto d1
	}
	fY = fX
d2:
	Fn259(m, bE+fX, ky, rB, fY, 8, 72)
	a = m.M
	rC = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	if rC != 1 {
		goto d3
	}
	rD = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	rE = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	Fn257(m, rD, rE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d4:
	cD = m.G1
	vt = *(*int64)(unsafe.Add(a, uint32(cD)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = vt
	vu = *(*int64)(unsafe.Add(a, uint32(cD)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = vu
	vv = *(*int64)(unsafe.Add(a, uint32(cD)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = vv
	vw = *(*int64)(unsafe.Add(a, uint32(cD)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = vw
	vx = *(*int64)(unsafe.Add(a, uint32(cD)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = vx
	goto K
d5:
	cC = m.G1
	vo = *(*int64)(unsafe.Add(a, uint32(cC)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = vo
	vp = *(*int64)(unsafe.Add(a, uint32(cC)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = vp
	vq = *(*int64)(unsafe.Add(a, uint32(cC)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = vq
	vr = *(*int64)(unsafe.Add(a, uint32(cC)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = vr
	vs = *(*int64)(unsafe.Add(a, uint32(cC)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = vs
	goto K
d6:
	cB = m.G1
	vj = *(*int64)(unsafe.Add(a, uint32(cB)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = vj
	vk = *(*int64)(unsafe.Add(a, uint32(cB)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = vk
	vl = *(*int64)(unsafe.Add(a, uint32(cB)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = vl
	vm = *(*int64)(unsafe.Add(a, uint32(cB)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = vm
	vn = *(*int64)(unsafe.Add(a, uint32(cB)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = vn
	goto K
aE:
	kr = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < kr {
		aj = b
		ak = w
		al = x
		goto c
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ks
	if ks != 0 {
		aj = b
		ak = w
		al = x
		goto c
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	aj = b
	ak = w
	al = x
	goto c
d7:
	ve = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ve
	vf = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = vf
	vg = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = vg
	vh = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = vh
	vi = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(d))) = vi
	goto aE
d8:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d9:
	rv = m.G1
	rw = m.G1
	Fn217(m, rw+206209, 145, rv+518612)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ea:
	Fn193(m, dG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eb:
	switch jS {
	case 0:
		goto d4
	case 1:
		goto d5
	default:
		goto dV
	case 3:
		goto d6
	}
ec:
	ru = m.G1
	Fn167(m, ru+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	kp = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < kp {
		R = bA
		T = bB
		U = bC
		V = ah
		W = bD
		goto a
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = kq
	if kq != 0 {
		R = bA
		T = bB
		U = bC
		V = ah
		W = bD
		goto a
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	R = bA
	T = bB
	U = bC
	V = ah
	W = bD
	goto a
ed:
	ra = *(*int32)(unsafe.Add(a, uint32(b)+116))
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cA = *(*int32)(unsafe.Add(a, uint32(b)+124))
	rb = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(cA) <= uint32(rb-dI) {
		goto ee
	}
	dJ = b + 52
	rc = m.G0
	by = rc - 16
	m.G0 = by
	fK = cA + dI
	if uint32(cA) <= uint32(fK) {
		goto ef
	}
	j4 = 0
	Fn257(m, j4, j4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eg:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = aV
	qS = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	qT = int32(*(*uint8)(unsafe.Add(a, uint32(qS)+87)))
	if qT&32 != 0 {
		goto eh
	}
	qU = m.G14
	jX = *(*int32)(unsafe.Add(a, uint32(qU)))
	if 1073741823 < jX {
		goto ei
	}
	qV = m.G14
	*(*int32)(unsafe.Add(a, uint32(qV))) = jX + 1
ei:
	qW = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = qW
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = aV
	fI = m.G1
	qX = m.G0
	an = qX - 32
	m.G0 = an
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(an))) = fI + 475994
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = fI + 493008
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = b + 464
	jY = m.G2
	mN = 32
	jZ = 8
	*(*int64)(unsafe.Add(a, uint32(an)+24)) = base.I64_extend_i32_u(jY+28)<<(uint(mN)%64) | base.I64_extend_i32_u(an+jZ)
	*(*int64)(unsafe.Add(a, uint32(an)+16)) = base.I64_extend_i32_u(jY+jZ)<<(uint(mN)%64) | base.I64_extend_i32_u(an)
	qY = m.G1
	Fn217(m, qY+3518, an+16, fI+493056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	qE = *(*int32)(unsafe.Add(a, uint32(n)+68))
	qF = *(*int32)(unsafe.Add(a, uint32(n)+60))
	qG = *(*int32)(unsafe.Add(a, uint32(n)+64))
	Fn1965(m, b+464, qE+8, qF, qG, bM)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, uint32(b)+468))
	jR = *(*int32)(unsafe.Add(a, uint32(b)+464))
	if jR == -1 {
		goto ej
	}
	uU = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = uU
	uV = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = uV
	uW = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = uW
	uX = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = uX
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = dE
	*(*int32)(unsafe.Add(a, uint32(d))) = jR
	aj = b
	ak = w
	al = x
	goto c
bR:
	qC = *(*int32)(unsafe.Add(a, uint32(n)+68))
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ah
	Fn1891(m, b+112, qC+8, b+304, bM)
	a = m.M
	qD = *(*int32)(unsafe.Add(a, uint32(b)+112))
	switch qD + 1 {
	case 0:
		goto eg
	case 1:
		goto ed
	default:
		goto d7
	}
ej:
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(n)+72)))
	if dE == 0 {
		goto eb
	}
	if uint32(jS) < 2 {
		goto ek
	}
	qH = *(*int32)(unsafe.Add(a, uint32(n)+56))
	Fn579(m, b+464, x, qH, dE)
	a = m.M
	qI = *(*int32)(unsafe.Add(a, uint32(b)+464))
	if qI == 0 {
		R = aa
		T = F
		U = J
		V = aQ
		W = ab
		goto a
	}
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = mM
	jT = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = jT
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = mM
	uY = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = uY
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = mL
	uZ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = uZ
	*(*int64)(unsafe.Add(a, uint32(b)+484)) = mK
	u0 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = u0
	*(*int64)(unsafe.Add(a, uint32(b)+492)) = mJ
	u1 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = u1
	qJ = *(*int32)(unsafe.Add(a, uint32(b)+496))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = qJ
	lV = jT
	lW = b
	lX = w
	lY = x
	goto X
ek:
	fF = *(*int32)(unsafe.Add(a, uint32(b)+244))
	qK = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if fF != qK {
		goto aF
	}
	dF = b + 236
	qL = m.G0
	bx = qL - 16
	m.G0 = bx
	fG = 4
	jU = *(*int32)(unsafe.Add(a, uint32(dF)))
	qM = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	jV = jU << 1
	if uint32(fG) < uint32(jV) {
		goto el
	}
	fH = fG
em:
	jW = 4
	Fn3040(m, bx+fG, jU, qM, fH, jW, jW)
	a = m.M
	qN = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if qN != 1 {
		goto en
	}
	qO = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	qP = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	Fn257(m, qO, qP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	qR = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(qR+fF<<2))) = dE
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fF + 1
	R = aa
	T = F
	U = J
	V = aQ
	W = ab
	goto a
el:
	fH = jV
	goto em
en:
	qQ = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	*(*int32)(unsafe.Add(a, uint32(dF))) = fH
	*(*int32)(unsafe.Add(a, uint32(dF)+4)) = qQ
	m.G0 = bx + 16
	goto aF
eh:
	qZ = m.Env.PyDict_Update(m, x, aV)
	a = m.M
	if -1 < qZ {
		goto eo
	}
	dG = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if dG == 0 {
		goto ep
	}
	q0 = m.G1
	q1 = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	q2 = *(*int32)(unsafe.Add(a, uint32(q0)+uint32(_consts[21])))
	if q2 == 2 {
		goto eq
	}
	Fn187(m, b+607)
	a = m.M
eq:
	q3 = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[22])))
	if q1 == q4 {
		goto ea
	}
	dH = b + 568
	j0 = 0
	q5 = m.G0
	j1 = 48
	Q = q5 - j1
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+32)) = dG
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(Q)+8)) = uint8(j0)
	*(*uint8)(unsafe.Add(a, uint32(Q)+36)) = uint8(j0)
	q6 = 1
	*(*uint8)(unsafe.Add(a, uint32(Q)+47)) = uint8(q6)
	Fn3039(m, Q+36, Q+47)
	a = m.M
	u2 = *(*int64)(unsafe.Add(a, uint32(Q)+32))
	*(*int64)(unsafe.Add(a, uint32(dH)+24)) = u2
	u3 = *(*int64)(unsafe.Add(a, uint32(Q)+24))
	*(*int64)(unsafe.Add(a, uint32(dH)+16)) = u3
	u4 = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	*(*int64)(unsafe.Add(a, uint32(dH)+8)) = u4
	u5 = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	*(*int64)(unsafe.Add(a, uint32(dH))) = u5
	m.G0 = Q + j1
er:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	u6 = *(*int64)(unsafe.Add(a, uint32(cT)))
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = u6
	u7 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = u7
	u8 = *(*int64)(unsafe.Add(a, uint32(cT)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = u8
	u9 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = u9
	va = *(*int64)(unsafe.Add(a, uint32(cT)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+484)) = va
	vb = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = vb
	vc = *(*int64)(unsafe.Add(a, uint32(cT)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+492)) = vc
	vd = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = vd
	q7 = *(*int32)(unsafe.Add(a, uint32(b)+496))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = q7
	Fn402(m, b+392)
	a = m.M
	goto aE
eo:
	q8 = m.G1
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)+uint32(_consts[15])))
	if 0 < q9 {
		goto es
	}
	Fn224(m, aV)
	a = m.M
	bA = aa
	bB = F
	bC = J
	bD = ab
	goto k
ep:
	Fn189(m, b+568)
	a = m.M
	goto er
es:
	j2 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < j2 {
		bA = aa
		bB = F
		bC = J
		bD = ab
		goto k
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = j3
	if j3 != 0 {
		bA = aa
		bB = F
		bC = J
		bD = ab
		goto k
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	bA = aa
	bB = F
	bC = J
	bD = ab
	goto k
aG:
	if ra == 0 {
		goto et
	}
	m.Env.Free(m, fJ)
	a = m.M
et:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fV
	bA = fV
	bB = kn
	bC = ko
	bD = fJ
	goto k
aH:
	j8 = 72
	fP = j7 + fO*j8
	fQ = fJ
	j9 = fO
	ka = cA * j8
	kb = J
eu:
	base.MemoryCopy(m, b+464, fQ, int32(72))
	rl = m.G1
	rm = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[15])))
	if rm <= 0 {
		goto d9
	}
	dK = *(*int32)(unsafe.Add(a, uint32(n)+56))
	kc = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < kc {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = kc + 1
ev:
	fR = *(*int32)(unsafe.Add(a, uint32(n)+64))
	kd = *(*int32)(unsafe.Add(a, uint32(n)+60))
	ke = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if ke == -1 {
		goto ew
	}
	dL = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if dL != ke {
		goto aI
	}
	rn = m.G0
	bz = rn - 16
	m.G0 = bz
	fS = 4
	kf = *(*int32)(unsafe.Add(a, uint32(Y)))
	ro = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	kg = kf << 1
	if uint32(fS) < uint32(kg) {
		goto ex
	}
	fT = fS
ey:
	Fn259(m, bz+fS, kf, ro, fT, 8, 16)
	a = m.M
	rp = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	if rp != 1 {
		goto ez
	}
	rq = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	rr = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	Fn257(m, rq, rr)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ee:
	if cA == 0 {
		fV = dI
		kn = F
		ko = J
		goto aG
	}
	rk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	j7 = rk
	fO = dI
	goto aH
eA:
	ri = *(*int32)(unsafe.Add(a, uint32(b)+56))
	rj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	j7 = ri
	fO = rj
	goto aH
ef:
	fL = 4
	j5 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	rd = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	j6 = j5 << 1
	if uint32(fK) < uint32(j6) {
		goto eB
	}
	fM = fK
eC:
	if uint32(fM) < uint32(fL) {
		goto eD
	}
	fN = fM
eE:
	Fn259(m, by+fL, j5, rd, fN, 8, 72)
	a = m.M
	re = *(*int32)(unsafe.Add(a, uint32(by)+4))
	if re != 1 {
		goto eF
	}
	rf = *(*int32)(unsafe.Add(a, uint32(by)+8))
	rg = *(*int32)(unsafe.Add(a, uint32(by)+12))
	Fn257(m, rf, rg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eB:
	fM = j6
	goto eC
eD:
	fN = fL
	goto eE
eF:
	rh = *(*int32)(unsafe.Add(a, uint32(by)+8))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = fN
	*(*int32)(unsafe.Add(a, uint32(dJ)+4)) = rh
	m.G0 = by + 16
	goto eA
eG:
	fV = kl
	kn = fR
	ko = fU
	goto aG
aJ:
	dN = 72
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = kj
	kk = b + 392
	base.MemoryCopy(m, kk, b+464, dN)
	base.MemoryCopy(m, fP, kk, dN)
	kl = j9 + 1
	km = ka + -72
	if km != 0 {
		fP = fP + dN
		fQ = fQ + dN
		j9 = kl
		ka = km
		kb = fU
		goto eu
	}
	goto eG
ew:
	bW = m.Env.Malloc(m, int32(48))
	a = m.M
	if bW == 0 {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(bW)+12)) = fR
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = kd
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = dK
	ki = 1
	*(*int32)(unsafe.Add(a, uint32(bW))) = ki
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = 3
	kj = ki
	fU = kb
	goto aJ
aI:
	rt = *(*int32)(unsafe.Add(a, uint32(b)+524))
	dM = rt + dL<<4
	*(*int32)(unsafe.Add(a, uint32(dM)+12)) = fR
	*(*int32)(unsafe.Add(a, uint32(dM)+8)) = kd
	*(*int32)(unsafe.Add(a, uint32(dM)+4)) = dK
	kh = 1
	*(*int32)(unsafe.Add(a, uint32(dM))) = kh
	kj = dL + kh
	fU = dL
	goto aJ
ex:
	fT = kg
	goto ey
ez:
	rs = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	*(*int32)(unsafe.Add(a, uint32(Y))) = fT
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = rs
	m.G0 = bz + 16
	goto aI
dX:
	ku = kt
	kv = n + 4
	goto dY
aD:
	rG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ao = rG + fW*72
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(ao))) = -1
	vD = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = vD
	vE = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(ao)+56)) = vE
	rH = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(ao)+64)) = rH
	vF = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(ao)+16)) = vF
	vG = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(ao)+24)) = vG
	vH = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(ao)+32)) = vH
	vI = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(ao)+40)) = vI
	vJ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(ao)+48)) = vJ
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fW + 1
	R = aa
	T = F
	U = J
	V = aQ
	W = ab
	goto a
d1:
	fY = kz
	goto d2
d3:
	rF = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	*(*int32)(unsafe.Add(a, uint32(dO))) = fY
	*(*int32)(unsafe.Add(a, uint32(dO)+4)) = rF
	m.G0 = bE + 16
	goto aD
aK:
	gt = m.G1
	sz = m.G0
	aw = sz - 32
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(aw))) = gt + 461977
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = gt + 495508
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = c + 607
	lT = m.G2
	mX = 32
	lU = 8
	*(*int64)(unsafe.Add(a, uint32(aw)+24)) = base.I64_extend_i32_u(lT+28)<<(uint(mX)%64) | base.I64_extend_i32_u(aw+lU)
	*(*int64)(unsafe.Add(a, uint32(aw)+16)) = base.I64_extend_i32_u(lT+lU)<<(uint(mX)%64) | base.I64_extend_i32_u(aw)
	sA = m.G1
	Fn217(m, sA+3518, aw+16, gt+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	sn = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if sn == 0 {
		goto eH
	}
	so = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = so
	wH = *(*int64)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = wH
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	lG = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < lG {
		goto aL
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = lH
	if lH != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aL:
	lI = *(*int32)(unsafe.Add(a, uint32(c)+240))
	lJ = *(*int32)(unsafe.Add(a, uint32(c)+244))
	if lJ == 0 {
		goto eI
	}
	gs = lI
	lK = lJ
eJ:
	sp = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(gs)))
	sq = *(*int32)(unsafe.Add(a, uint32(sp)+uint32(_consts[15])))
	if 0 < sq {
		goto eK
	}
	Fn224(m, d8)
	a = m.M
L:
	lN = lK + -1
	if lN != 0 {
		gs = gs + 4
		lK = lN
		goto eJ
	}
eI:
	sr = *(*int32)(unsafe.Add(a, uint32(c)+236))
	if sr == 0 {
		goto aM
	}
	m.Env.Free(m, lI)
	a = m.M
aM:
	lR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < lR {
		b3 = c
		goto f
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = lS
	if lS != 0 {
		b3 = c
		goto f
	}
	mg = c
	mh = ac
	goto N
eL:
	lF = m.G1
	sl = m.G0
	aZ = sl - 32
	m.G0 = aZ
	*(*int32)(unsafe.Add(a, uint32(aZ)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = lF + 50908
	sm = 1
	*(*uint16)(unsafe.Add(a, uint32(aZ)+28)) = uint16(sm)
	*(*int32)(unsafe.Add(a, uint32(aZ)+24)) = lF + 495620
	*(*int32)(unsafe.Add(a, uint32(aZ)+20)) = aZ + 12
	Fn2772(m, aZ+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	f0 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = f0
	*(*int32)(unsafe.Add(a, uint32(c)+464)) = f0
	rL = m.Env.PyDict_Next(m, kJ, kI, c+392, c+464)
	a = m.M
	if rL == f0 {
		goto eM
	}
	rM = *(*int32)(unsafe.Add(a, uint32(c)+300))
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = rM + -1
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+392))
	kN = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < kN {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(f1))) = kN + 1
eN:
	bX = *(*int32)(unsafe.Add(a, uint32(c)+464))
	kO = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < kO {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = kO + 1
eO:
	Fn2521(m, c+464, f1)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(c)+472))
	X = *(*int32)(unsafe.Add(a, uint32(c)+468))
	dP = *(*int32)(unsafe.Add(a, uint32(c)+464))
	if dP == -1 {
		goto eP
	}
	vQ = *(*int64)(unsafe.Add(a, uint32(c)+484))
	*(*int64)(unsafe.Add(a, uint32(c)+320)) = vQ
	vR = *(*int64)(unsafe.Add(a, uint32(c)+492))
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = vR
	rN = *(*int32)(unsafe.Add(a, uint32(c)+500))
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = rN
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+480))
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+476))
	kP = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < kP {
		ar = o
		as = dP
		at = f2
		au = X
		av = f3
		goto d
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = kQ
	if kQ == 0 {
		dY = o
		dZ = dP
		d0 = f2
		d1 = X
		d2 = bX
		d3 = f3
		goto r
	}
	ar = o
	as = dP
	at = f2
	au = X
	av = f3
d:
	gh = *(*int32)(unsafe.Add(a, uint32(c)+288))
	ll = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < ll {
		goto aN
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(gh))) = lm
	if lm != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, gh)
	a = m.M
aN:
	gi = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if gi == 0 {
		gk = ar
		gl = as
		gm = at
		gn = au
		gp = av
		goto aO
	}
	ln = gi << 3
	if ln+gi == -17 {
		gk = ar
		gl = as
		gm = at
		gn = au
		gp = av
		goto aO
	}
	lo = ar
	gj = as
	lp = at
	lq = ln
	lr = au
	ls = av
eQ:
	sg = *(*int32)(unsafe.Add(a, uint32(c)+112))
	m.Env.Free(m, sg-lq+-8)
	a = m.M
	if gj == -1 {
		goto n
	}
	gk = lo
	gl = gj
	gm = lp
	gn = lr
	gp = ls
aO:
	sh = *(*int32)(unsafe.Add(a, uint32(c)+336))
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = sh
	wF = *(*int64)(unsafe.Add(a, uint32(c)+328))
	*(*int64)(unsafe.Add(a, uint32(r)+28)) = wF
	wG = *(*int64)(unsafe.Add(a, uint32(c)+320))
	*(*int64)(unsafe.Add(a, uint32(r)+20)) = wG
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = gm
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = gp
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = gk
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = gn
	*(*int32)(unsafe.Add(a, uint32(r))) = gl
	Fn1268(m, c+52)
	a = m.M
	gw = 1
	eb = c
	ec = ac
	cM = aW
	goto A
e:
	sj = *(*int32)(unsafe.Add(a, uint32(c)+296))
	lE = *(*int32)(unsafe.Add(a, uint32(c)+288))
	sk = *(*int32)(unsafe.Add(a, uint32(lE)+8))
	if sj == sk {
		kJ = lE
		kK = bI
		kL = bJ
		goto bN
	}
	goto eL
M:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	bI = gq
	bJ = gr
	goto e
aP:
	ly = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ly {
		goto aQ
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = lz
	if lz != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aQ:
	d7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if aY != 0 {
		goto eR
	}
	if 1073741823 < d7 {
		goto s
	}
	lA = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = lA
	if lA == 0 {
		goto aR
	}
s:
	lC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < lC {
		bI = d6
		bJ = aq
		goto e
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = lD
	if lD != 0 {
		bI = d6
		bJ = aq
		goto e
	}
	gq = d6
	gr = aq
	goto M
t:
	d4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if aY != 0 {
		goto eS
	}
	if 1073741823 < d4 {
		goto u
	}
	lu = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = lu
	if lu == 0 {
		goto aS
	}
u:
	d5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if X != 0 {
		goto eT
	}
	if 1073741823 < d5 {
		bI = X
		bJ = aC
		goto e
	}
	lw = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = lw
	if lw == 0 {
		gq = X
		gr = aC
		goto M
	}
	bI = X
	bJ = aC
	goto e
aT:
	si = *(*int32)(unsafe.Add(a, uint32(c)+56))
	lt = 72
	base.MemoryCopy(m, si+ge*lt, c+392, lt)
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ge + 1
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = kV
	Fn1887(m, c+304)
	a = m.M
	aC = f8
	goto t
eU:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eV:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eW:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
	ar = dY
	as = dZ
	at = d0
	au = d1
	av = d3
	goto d
eX:
	lk = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = lk
	if lk != 0 {
		ar = v
		as = bY
		at = cE
		au = aY
		av = cF
		goto d
	}
	dY = v
	dZ = bY
	d0 = cE
	d1 = aY
	d2 = o
	d3 = cF
	goto r
eY:
	if X != 1 {
		goto eZ
	}
	u = m.Env.Malloc(m, int32(72))
	a = m.M
	if u == 0 {
		goto eW
	}
	kT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < kT {
		f8 = kL
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = kT + 1
	rP = *(*int32)(unsafe.Add(a, uint32(u)+68))
	f8 = rP
e0:
	cG = m.G1
	vU = *(*int64)(unsafe.Add(a, uint32(cG)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(ap))) = vU
	vV = *(*int64)(unsafe.Add(a, uint32(cG)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = vV
	vW = *(*int64)(unsafe.Add(a, uint32(cG)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(ap)+16)) = vW
	vX = *(*int64)(unsafe.Add(a, uint32(cG)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(ap)+24)) = vX
	vY = *(*int64)(unsafe.Add(a, uint32(cG)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(ap)+32)) = vY
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = o
	kU = -1
	*(*int32)(unsafe.Add(a, uint32(u))) = kU
	vZ = *(*int64)(unsafe.Add(a, uint32(c)+464))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = vZ
	v0 = *(*int64)(unsafe.Add(a, uint32(c)+472))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = v0
	v1 = *(*int64)(unsafe.Add(a, uint32(c)+480))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = v1
	v2 = *(*int64)(unsafe.Add(a, uint32(c)+488))
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = v2
	v3 = *(*int64)(unsafe.Add(a, uint32(c)+496))
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = v3
	v4 = *(*int64)(unsafe.Add(a, uint32(c)+504))
	*(*int64)(unsafe.Add(a, uint32(u)+48)) = v4
	*(*int32)(unsafe.Add(a, uint32(u)+56)) = kU
	kV = u + 72
	*(*int32)(unsafe.Add(a, uint32(c)+316)) = kV
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = u
	v5 = *(*int64)(unsafe.Add(a, uint32(u)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+440)) = v5
	v6 = *(*int64)(unsafe.Add(a, uint32(u)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+432)) = v6
	v7 = *(*int64)(unsafe.Add(a, uint32(u)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+424)) = v7
	v8 = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+416)) = v8
	v9 = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = v9
	wa = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+400)) = wa
	wb = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(c)+392)) = wb
	kW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < kW {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = kW + 1
e1:
	Fn349(m, c+344, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+356)) = 4294967296
	rQ = *(*int32)(unsafe.Add(a, uint32(c)+344))
	if rQ == -1 {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = c + 344
	*(*int64)(unsafe.Add(a, uint32(c)+368)) = base.I64_extend_i32_u(kH+46)<<(uint(mO)%64) | base.I64_extend_i32_u(c+384)
	kX = m.G1
	rR = Fn306(m, c+356, kX+518148, kX+3861, c+368)
	a = m.M
	if rR == 0 {
		goto aU
	}
	goto aK
eM:
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+288))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < f5 {
		f6 = f5
		goto aV
	}
	dR = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(f4))) = dR
	if dR != 0 {
		f6 = dR
		goto aV
	}
	m.Env.X_Py_Dealloc(m, f4)
	a = m.M
	f6 = dR
aV:
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if f7 == 0 {
		goto n
	}
	kS = f7 << 3
	if kS+f7 == -17 {
		goto n
	}
	lo = f6
	gj = -1
	lp = bF
	lq = kS
	lr = kK
	ls = kI
	goto eQ
eP:
	Fn1875(m, c+464, bX)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)+472))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+468))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+464))
	if bY == -1 {
		goto eY
	}
	vS = *(*int64)(unsafe.Add(a, uint32(c)+484))
	*(*int64)(unsafe.Add(a, uint32(c)+320)) = vS
	vT = *(*int64)(unsafe.Add(a, uint32(c)+492))
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = vT
	rO = *(*int32)(unsafe.Add(a, uint32(c)+500))
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = rO
	cE = *(*int32)(unsafe.Add(a, uint32(c)+480))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+476))
	dQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if X != 0 {
		goto e3
	}
	if 1073741823 < dQ {
		goto aW
	}
	kR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = kR
	if kR == 0 {
		dY = v
		dZ = bY
		d0 = cE
		d1 = aY
		d2 = o
		d3 = cF
		goto r
	}
	ar = v
	as = bY
	at = cE
	au = aY
	av = cF
	goto d
aW:
	ar = v
	as = bY
	at = cE
	au = aY
	av = cF
	goto d
e3:
	if dQ <= 1073741823 {
		goto eX
	}
	goto aW
aU:
	r6 = *(*int32)(unsafe.Add(a, uint32(c)+364))
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = r6
	wr = *(*int64)(unsafe.Add(a, uint32(c)+356))
	*(*int64)(unsafe.Add(a, uint32(c)+368)) = wr
	dW = *(*int32)(unsafe.Add(a, uint32(c)+348))
	r7 = *(*int32)(unsafe.Add(a, uint32(c)+344))
	switch r7 + 1 {
	case 0:
		goto e4
	case 1:
		goto v
	default:
	}
	m.Env.Free(m, dW)
	a = m.M
v:
	lg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < lg {
		goto aX
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = lh
	if lh != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aX:
	cJ = m.Env.Malloc(m, int32(48))
	a = m.M
	if cJ == 0 {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = 0
	ws = *(*int64)(unsafe.Add(a, uint32(c)+368))
	*(*int64)(unsafe.Add(a, uint32(cJ)+4)) = ws
	r8 = *(*int32)(unsafe.Add(a, uint32(c)+376))
	*(*int32)(unsafe.Add(a, uint32(cJ)+12)) = r8
	wt = *(*int64)(unsafe.Add(a, uint32(c)+392))
	*(*int64)(unsafe.Add(a, uint32(c)+464)) = wt
	wu = *(*int64)(unsafe.Add(a, uint32(c)+400))
	*(*int64)(unsafe.Add(a, uint32(c)+472)) = wu
	wv = *(*int64)(unsafe.Add(a, uint32(c)+408))
	*(*int64)(unsafe.Add(a, uint32(c)+480)) = wv
	ww = *(*int64)(unsafe.Add(a, uint32(c)+416))
	*(*int64)(unsafe.Add(a, uint32(c)+488)) = ww
	wx = *(*int64)(unsafe.Add(a, uint32(c)+424))
	*(*int64)(unsafe.Add(a, uint32(c)+496)) = wx
	wy = *(*int64)(unsafe.Add(a, uint32(c)+432))
	*(*int64)(unsafe.Add(a, uint32(c)+504)) = wy
	wz = *(*int64)(unsafe.Add(a, uint32(c)+440))
	*(*int64)(unsafe.Add(a, uint32(c)+512)) = wz
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = f8
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+524)) = cJ
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = 3
	Fn981(m, bF)
	a = m.M
	cK = m.G1
	wA = *(*int64)(unsafe.Add(a, uint32(cK)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(bF)+32)) = wA
	wB = *(*int64)(unsafe.Add(a, uint32(cK)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(bF)+24)) = wB
	wC = *(*int64)(unsafe.Add(a, uint32(cK)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(bF)+16)) = wC
	wD = *(*int64)(unsafe.Add(a, uint32(cK)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(bF)+8)) = wD
	wE = *(*int64)(unsafe.Add(a, uint32(cK)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(bF))) = wE
	base.MemoryCopy(m, c+392, c+464, int32(72))
	ge = *(*int32)(unsafe.Add(a, uint32(c)+60))
	r9 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if ge != r9 {
		goto aT
	}
	dX = c + 52
	sa = m.G0
	bH = sa - 16
	m.G0 = bH
	gf = 4
	li = *(*int32)(unsafe.Add(a, uint32(dX)))
	sb = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	lj = li << 1
	if uint32(gf) < uint32(lj) {
		goto e5
	}
	gg = gf
e6:
	Fn259(m, bH+gf, li, sb, gg, 8, 72)
	a = m.M
	sc = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	if sc != 1 {
		goto e7
	}
	sd = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	se = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	Fn257(m, sd, se)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e2:
	r2 = *(*int32)(unsafe.Add(a, uint32(c)+348))
	Fn426(m, c+368, r2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(c)+384)) = base.I64_extend_i32_u(kH+47)<<(uint(mO)%64) | base.I64_extend_i32_u(c+368)
	ld = m.G1
	r3 = Fn306(m, c+356, ld+518148, ld+3861, c+384)
	a = m.M
	r4 = *(*int32)(unsafe.Add(a, uint32(c)+368))
	if r4 < 1 {
		goto e8
	}
	r5 = *(*int32)(unsafe.Add(a, uint32(c)+372))
	m.Env.Free(m, r5)
	a = m.M
e8:
	if r3 != 0 {
		goto aK
	}
	goto aU
eZ:
	kY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < kY {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = kY + 1
e9:
	Fn1265(m, c+464, o)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(c)+472))
	dS = *(*int32)(unsafe.Add(a, uint32(c)+468))
	dT = *(*int32)(unsafe.Add(a, uint32(c)+464))
	if dT == -1 {
		goto fa
	}
	wc = *(*int64)(unsafe.Add(a, uint32(c)+484))
	*(*int64)(unsafe.Add(a, uint32(c)+320)) = wc
	wd = *(*int64)(unsafe.Add(a, uint32(c)+492))
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = wd
	rS = *(*int32)(unsafe.Add(a, uint32(c)+500))
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = rS
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+480))
	ga = *(*int32)(unsafe.Add(a, uint32(c)+476))
	kZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < kZ {
		goto aY
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = k0
	if k0 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aY:
	dU = *(*int32)(unsafe.Add(a, uint32(v)))
	if aY != 0 {
		goto fb
	}
	if 1073741823 < dU {
		goto w
	}
	k1 = dU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = k1
	if k1 == 0 {
		goto aZ
	}
w:
	lb = *(*int32)(unsafe.Add(a, uint32(o)))
	if lb <= 1073741823 {
		goto fc
	}
	ar = aq
	as = dT
	at = f9
	au = dS
	av = ga
	goto d
aZ:
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto w
fb:
	if 1073741823 < dU {
		goto w
	}
	la = dU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = la
	if la != 0 {
		goto w
	}
	goto aZ
fa:
	rT = Fn1968(m, c+112, dS, aq)
	a = m.M
	if rT != 0 {
		goto fd
	}
	if fZ&255 != 1 {
		d6 = X
		goto aP
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < k4 {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = k4 + 1
fe:
	k5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < k5 {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = k5 + 1
ff:
	k6 = 0
	Fn2522(m, c+392, k6, o)
	a = m.M
	cH = m.Env.Malloc(m, int32(48))
	a = m.M
	if cH == k6 {
		goto eV
	}
	we = *(*int64)(unsafe.Add(a, uint32(c)+400))
	*(*int64)(unsafe.Add(a, uint32(cH)+8)) = we
	wf = *(*int64)(unsafe.Add(a, uint32(c)+392))
	*(*int64)(unsafe.Add(a, uint32(cH))) = wf
	cI = m.G1
	wg = *(*int64)(unsafe.Add(a, uint32(cI)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(ap)+32)) = wg
	wh = *(*int64)(unsafe.Add(a, uint32(cI)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(ap)+24)) = wh
	wi = *(*int64)(unsafe.Add(a, uint32(cI)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(ap)+16)) = wi
	wj = *(*int64)(unsafe.Add(a, uint32(cI)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = wj
	wk = *(*int64)(unsafe.Add(a, uint32(cI)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(ap))) = wk
	gb = *(*int32)(unsafe.Add(a, uint32(c)+60))
	rU = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if gb != rU {
		goto a0
	}
	dV = c + 52
	rV = m.G0
	bG = rV - 16
	m.G0 = bG
	gc = 4
	k7 = *(*int32)(unsafe.Add(a, uint32(dV)))
	rW = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	k8 = k7 << 1
	if uint32(gc) < uint32(k8) {
		goto fg
	}
	gd = gc
fh:
	Fn259(m, bG+gc, k7, rW, gd, 8, 72)
	a = m.M
	rX = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	if rX != 1 {
		goto fi
	}
	rY = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	rZ = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	Fn257(m, rY, rZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fd:
	k2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < k2 {
		aC = aq
		goto t
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = k3
	if k3 != 0 {
		aC = aq
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	aC = aq
	goto t
a0:
	r1 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ai = r1 + gb*72
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(ai))) = -1
	wl = *(*int64)(unsafe.Add(a, uint32(c)+464))
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = wl
	k9 = 1
	*(*int32)(unsafe.Add(a, uint32(ai)+64)) = k9
	*(*int32)(unsafe.Add(a, uint32(ai)+60)) = cH
	*(*int32)(unsafe.Add(a, uint32(ai)+56)) = 3
	wm = *(*int64)(unsafe.Add(a, uint32(c)+472))
	*(*int64)(unsafe.Add(a, uint32(ai)+16)) = wm
	wn = *(*int64)(unsafe.Add(a, uint32(c)+480))
	*(*int64)(unsafe.Add(a, uint32(ai)+24)) = wn
	wo = *(*int64)(unsafe.Add(a, uint32(c)+488))
	*(*int64)(unsafe.Add(a, uint32(ai)+32)) = wo
	wp = *(*int64)(unsafe.Add(a, uint32(c)+496))
	*(*int64)(unsafe.Add(a, uint32(ai)+40)) = wp
	wq = *(*int64)(unsafe.Add(a, uint32(c)+504))
	*(*int64)(unsafe.Add(a, uint32(ai)+48)) = wq
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = gb + k9
	d6 = cH
	goto aP
fg:
	gd = k8
	goto fh
fi:
	r0 = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	*(*int32)(unsafe.Add(a, uint32(dV))) = gd
	*(*int32)(unsafe.Add(a, uint32(dV)+4)) = r0
	m.G0 = bG + 16
	goto a0
fc:
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = lc
	if lc == 0 {
		dY = aq
		dZ = dT
		d0 = f9
		d1 = dS
		d2 = o
		d3 = ga
		goto r
	}
	ar = aq
	as = dT
	at = f9
	au = dS
	av = ga
	goto d
e4:
	le = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < le {
		goto v
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = lf
	if lf != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
	goto v
e5:
	gg = lj
	goto e6
e7:
	sf = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	*(*int32)(unsafe.Add(a, uint32(dX))) = gg
	*(*int32)(unsafe.Add(a, uint32(dX)+4)) = sf
	m.G0 = bH + 16
	goto aT
aS:
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto u
eS:
	if 1073741823 < d4 {
		goto u
	}
	lv = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = lv
	if lv != 0 {
		goto u
	}
	goto aS
eT:
	if 1073741823 < d5 {
		bI = X
		bJ = aC
		goto e
	}
	lx = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = lx
	if lx == 0 {
		gq = X
		gr = aC
		goto M
	}
	bI = X
	bJ = aC
	goto e
aR:
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto s
eR:
	if 1073741823 < d7 {
		goto s
	}
	lB = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = lB
	if lB != 0 {
		goto s
	}
	goto aR
eH:
	lO = base.B2i32(kE == 0)
	ss = m.G1
	Fn416(m, c+464, c+236, ss+493072)
	a = m.M
	lP = 1
	st = *(*int32)(unsafe.Add(a, uint32(c)+464))
	if st != lP {
		goto fj
	}
	mP = *(*int64)(unsafe.Add(a, uint32(c)+496))
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(c)+488))
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(c)+480))
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(c)+472))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = mS
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+468)) = mS
	wI = *(*int64)(unsafe.Add(a, uint32(c)+464))
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = wI
	*(*int64)(unsafe.Add(a, uint32(c)+476)) = mR
	wJ = *(*int64)(unsafe.Add(a, uint32(c)+472))
	*(*int64)(unsafe.Add(a, uint32(r)+12)) = wJ
	*(*int64)(unsafe.Add(a, uint32(c)+484)) = mQ
	wK = *(*int64)(unsafe.Add(a, uint32(c)+480))
	*(*int64)(unsafe.Add(a, uint32(r)+20)) = wK
	*(*int64)(unsafe.Add(a, uint32(c)+492)) = mP
	wL = *(*int64)(unsafe.Add(a, uint32(c)+488))
	*(*int64)(unsafe.Add(a, uint32(r)+28)) = wL
	su = *(*int32)(unsafe.Add(a, uint32(c)+496))
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = su
	d9 = lP
	cL = 0
	ax = c
	bZ = ac
	gu = lO
	ea = aW
	goto B
eK:
	lL = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < lL {
		goto L
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = lM
	if lM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
	goto L
fj:
	sv = *(*int32)(unsafe.Add(a, uint32(c)+468))
	Fn1991(m, c+392, sv, aW)
	a = m.M
	sw = *(*int32)(unsafe.Add(a, uint32(c)+392))
	if sw == 1 {
		mT = *(*int64)(unsafe.Add(a, uint32(c)+424))
		*(*int64)(unsafe.Add(a, uint32(c)+136)) = mT
		mU = *(*int64)(unsafe.Add(a, uint32(c)+416))
		*(*int64)(unsafe.Add(a, uint32(c)+128)) = mU
		mV = *(*int64)(unsafe.Add(a, uint32(c)+408))
		*(*int64)(unsafe.Add(a, uint32(c)+120)) = mV
		mW = *(*int64)(unsafe.Add(a, uint32(c)+400))
		*(*int64)(unsafe.Add(a, uint32(c)+112)) = mW
		*(*int32)(unsafe.Add(a, uint32(r))) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+468)) = mW
		wM = *(*int64)(unsafe.Add(a, uint32(c)+464))
		*(*int64)(unsafe.Add(a, uint32(r)+4)) = wM
		*(*int64)(unsafe.Add(a, uint32(c)+476)) = mV
		wN = *(*int64)(unsafe.Add(a, uint32(c)+472))
		*(*int64)(unsafe.Add(a, uint32(r)+12)) = wN
		*(*int64)(unsafe.Add(a, uint32(c)+484)) = mU
		wO = *(*int64)(unsafe.Add(a, uint32(c)+480))
		*(*int64)(unsafe.Add(a, uint32(r)+20)) = wO
		*(*int64)(unsafe.Add(a, uint32(c)+492)) = mT
		wP = *(*int64)(unsafe.Add(a, uint32(c)+488))
		*(*int64)(unsafe.Add(a, uint32(r)+28)) = wP
		sx = *(*int32)(unsafe.Add(a, uint32(c)+496))
		*(*int32)(unsafe.Add(a, uint32(r)+36)) = sx
		lQ = 0
		d9 = lQ
		cL = lQ
		ax = c
		bZ = ac
		gu = lO
		ea = aW
		goto B
	}
	sy = *(*int32)(unsafe.Add(a, uint32(c)+396))
	*(*int32)(unsafe.Add(a, uint32(r))) = -1
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = sy
	Fn1268(m, c+52)
	a = m.M
	goto aM
bK:
	gv = *(*int32)(unsafe.Add(a, uint32(ax)+68))
	if gv == 0 {
		goto a1
	}
	l5 = gv << 3
	if l5+gv == -17 {
		goto a1
	}
	m.Env.Free(m, l4-l5+-8)
	a = m.M
a1:
	Fn1268(m, ax+52)
	a = m.M
	if d9 != 0 {
		gw = cL
		eb = ax
		ec = bZ
		cM = ea
		goto A
	}
	goto bL
a8:
	mb = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < mb {
		goto x
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = mc
	if mc != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
	goto x
}
func Fn3572(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	Fn2639(m, l0, l1, l2)
	return 0
}
