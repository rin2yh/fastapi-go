//go:build !arm64 && !amd64

package p11

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/p10"
	"unsafe"
)

func Fn1740(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, L, b, r, N, O, P, C, Q, R, S, d, c, s, t, u int32
	var v, w, x, D, E, y, T, U, F, V, W, X, Y, p, Z, e int32
	var f, g, G, H, aa, I, ab, J, h, i, j, k, l, n, K, ac int32
	var ad, ae, z, A int32
	var af, ag, ah, ai, aj, B, ak, al, am, o int64
	q = 0
	L = m.G0
	b = L - 112
	m.G0 = b
	if l1 == q {
		goto g
	}
	r = m.G1
	af = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = af
	N = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 111
	if N != 2 {
		goto h
	}
	C = r + 502012
i:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	Fn961(m, b, Q, R)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if S == 0 {
		goto j
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
k:
	A = 1
e:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(A)
	m.G0 = b + 112
	return
b:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(z)
	A = 0
	goto e
l:
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ae = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(ae)
	A = 0
	goto e
h:
	O = m.G1
	P = Fn272(m, O+502008, b+40)
	a = m.M
	C = P
	goto i
j:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d == 0 {
		z = 2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	c = m.Env.PyUnicode_AsUTF8AndSize(m, d, b)
	a = m.M
	if c != 0 {
		goto m
	}
	Fn239(m, b+64)
	a = m.M
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+92)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	B = *(*int64)(unsafe.Add(a, uint32(b)+72))
	w = *(*int32)(unsafe.Add(a, uint32(b)+68))
	x = *(*int32)(unsafe.Add(a, uint32(b)+64))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		h = u
		i = s
		j = t
		k = v
		o = B
		l = w
		n = x
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		h = u
		i = s
		j = t
		k = v
		o = B
		l = w
		n = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = u
	i = s
	j = t
	k = v
	o = B
	l = w
	n = x
a:
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	K = b + 93
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	*(*uint16)(unsafe.Add(a, uint32(l0)+37)) = uint16(ac)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(K)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+39)) = uint8(ad)
	goto k
m:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	switch y + -5 {
	case 0:
		goto n
	default:
	case 2:
		goto o
	case 7:
		goto p
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	X = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(X+8)<<32 | base.I64_extend_i32_u(b+100)
	Y = m.G1
	Fn214(m, b, Y+28288, b+40)
	a = m.M
	p = m.Env.Malloc(m, int32(12))
	a = m.M
	if p == 0 {
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = Z
	am = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(p))) = am
	e = p
	f = y
	g = 1
d:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto f
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aa = m.G1
	if g == 0 {
		z = f
		goto b
	}
	I = 0
	h = e
	i = I
	j = aa + 493424
	k = 1
	o = 0
	l = q
	n = I
	goto a
n:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	if V^1701211753|(W^114) != 0 {
		goto c
	}
	e = c
	f = 2
	g = 0
	goto d
p:
	ak = *(*int64)(unsafe.Add(a, uint32(c)))
	al = int64(*(*uint32)(unsafe.Add(a, uint32(c+8))))
	if base.B2i32(ak^7162257679030446445|(al^1935961711) == 0) == 0 {
		goto c
	}
	e = c
	f = 1
	g = 0
	goto d
o:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(c+3)))
	if T^1868785011|(U^1935961711) != 0 {
		goto c
	}
	F = 0
	e = c
	f = F
	g = F
	goto d
f:
	ab = m.G1
	if g == 0 {
		z = f
		goto b
	}
	J = 0
	h = e
	i = J
	j = ab + 493424
	k = 1
	o = 0
	l = q
	n = J
	goto a
}
func Fn1898(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, mN, b, dP, hV, fu, fv, fw, hW, mO, mP, mQ, hX, fx, mR, hY int32
	var fy, mS, mT, mU, mV, mW, a4, hZ, h0, h1, h2, mX, h3, mY, fz, mZ int32
	var m0, m1, h4, m2, aH, m3, m4, h5, m5, h6, fA, m6, h7, fB, h8, dQ int32
	var h9, ia, ib, dR, ic, fC, m7, fD, dS, dT, V, fE, id, ah, dU, C int32
	var n, cp, cq, cr, cs, fF, D, E, F, G, dV, m8, ie, ig, fG, ih int32
	var ii, m9, na, ij, fH, ik, nb, nc, nd, il, ne, nf, im, ng, nh, ni int32
	var nj, nk, nl, nm, in, nn, ct, io, fI, no, np, nq, fJ, nr, fK, ns int32
	var ip, cu, fL, nt, nu, iq, ir, is, it, nv, nw, nx, ny, nz, nA, nB int32
	var nC, nD, cv, cw, a5, a6, a7, a8, nE, nF, fM, dW, fN, fO, cx, cy int32
	var y, dX, dY, dZ, d0, nG, nH, nI, nJ, nK, nL, fP, iu, nM, iv, iw int32
	var nN, nO, ix, nP, fQ, nQ, d1, nR, aI, fR, iy, nS, iz, fS, iA, nT int32
	var nU, nV, nW, nX, iB, fT, cz, nY, d2, d3, nZ, aJ, fU, iC, fV, iD int32
	var n0, iE, fW, fX, n1, n2, n3, n4, n5, n6, n7, fY, iF, iG, fZ, iH int32
	var f0, iI, iJ, d4, iK, iL, n8, n9, iM, iN, iO, d5, d6, d7, iP, iQ int32
	var iR, iS, oa, ob, oc, od, oe, of, og, iT, iU, d8, d9, ea, eb, ec int32
	var a9, ba, bb, bc, bd, oh, oi, oj, iV, iW, f1, ok, ed, ol, aK, f2 int32
	var iX, om, iY, f3, iZ, on, oo, op, oq, or, i0, os, ot, i1, i2, ou int32
	var i3, be, ov, ee, ef, ow, aL, f4, i4, f5, i5, ox, i6, f6, f7, oy int32
	var oz, oA, oB, oC, eg, i7, oD, f8, oE, oF, oG, oH, oI, oJ, oK, i8 int32
	var i9, cA, f9, oL, eh, oM, aM, ga, ja, oN, jb, gb, oO, oP, oQ, oR int32
	var oS, H, oT, ai, aj, ak, al, am, aN, aO, aP, aQ, jc, an, I, J int32
	var K, ei, ej, oU, aR, oV, ek, gc, gd, L, jd, je, bf, bg, bh, bi int32
	var bj, bk, ge, jf, oW, oX, oY, jg, oZ, cB, cC, bl, cD, ao, ap, gf int32
	var t, k, o0, o1, o2, o3, o4, o5, o6, o7, o8, gg, gh, el, cE, gi int32
	var jh, ji, p, bm, cF, gj, o9, pa, jj, cG, u, jk, jl, em, pb, jm int32
	var gk, en, gl, eo, ep, pc, aS, gm, jn, pd, jo, gn, pe, pf, pg, ph int32
	var pi, jp, eq, jq, gp, jr, js, jt, cH, gq, pj, er, pk, aT, gr, ju int32
	var pl, jv, gs, pm, pn, po, pp, gt, pq, jw, gu, cI, jx, jy, jz, jA int32
	var pr, ps, pt, pu, pv, pw, px, py, es, et, eu, pz, pA, gv, gw, gx int32
	var gy, gz, gA, gB, jB, jC, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var jD, jE, jF, jG, gC, gD, pB, jH, jI, jJ, jK, cJ, cK, ev, pC, ew int32
	var pD, aU, gE, jL, pE, jM, gF, pF, pG, pH, pI, pJ, z, jN, ex, ey int32
	var jO, jP, jQ, jR, jS, jT, jU, jV, bx, by, bz, bA, bB, bC, bD, bE int32
	var bF, bG, gG, jW, jX, gH, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7 int32
	var j8, j9, pK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, pL, pM, pN int32
	var pO, pP, pQ, pR, pS, pT, pU, pV, pW, gI, ka, pX, pY, ez, eA, eB int32
	var cV, eC, pZ, p0, gJ, gK, gL, gM, gN, gO, kb, p1, cW, cX, bH, cY int32
	var aq, ar, gP, v, l, p2, p3, p4, p5, p6, p7, p8, p9, qa, gQ, gR int32
	var eD, cZ, gS, kc, kd, q, bI, c0, gT, qb, qc, ke, c1, w, kf, kg int32
	var eE, qd, kh, gU, eF, gV, eG, eH, qe, aV, gW, ki, qf, kj, gX, qg int32
	var qh, qi, qj, qk, kk, eI, kl, gY, km, kn, ko, c2, gZ, ql, eJ, qm int32
	var aW, g0, kp, qn, kq, g1, qo, qp, qq, qr, g2, qs, kr, g3, c3, ks int32
	var kt, ku, kv, qt, qu, qv, qw, qx, qy, qz, qA, eK, eL, eM, qB, qC int32
	var g4, g5, g6, g7, g8, g9, ha, kw, kx, bJ, bK, bL, bM, bN, bO, bP int32
	var bQ, bR, bS, ky, kz, kA, kB, hb, hc, qD, kC, kD, kE, kF, c4, c5 int32
	var eN, qE, eO, qF, aX, hd, kG, qG, kH, he, qH, qI, qJ, qK, qL, A int32
	var kI, eP, eQ, kJ, kK, kL, kM, kN, kO, kP, kQ, eR, eS, eT, eU, eV int32
	var eW, eX, eY, eZ, e0, kR, kS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, hf, kT, kU, hg, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5 int32
	var k6, qM, c6, c7, c8, c9, da, db, dc, dd, de, df, qN, qO, k7, hh int32
	var k8, qP, dg, hi, qQ, dh, di, b3, dj, k9, aY, e1, e2, qR, hj, qS int32
	var qT, j, la, r, lb, s, b4, dk, hk, e3, e4, e5, e6, qU, qV, hl int32
	var hm, hn, ho, hp, hq, hr, lc, ld, hs, ht, e7, dl, hu, le, lf, hv int32
	var hw, qW, lg, lh, li, lj, dm, dn, e8, qX, e9, qY, aZ, hx, lk, qZ int32
	var ll, hy, q0, q1, q2, q3, q4, B, lm, fa, fb, ln, lo, lp, lq, lr int32
	var ls, q5, q6, q7, q8, q9, ra, rb, rc, rd, re, lt, do, x, lu, lv int32
	var fc, rf, lw, hz, fd, hA, fe, ff, rg, a0, hB, lx, rh, ly, hC, ri int32
	var rj, rk, rl, rm, lz, fg, lA, hD, lB, lC, lD, dp, hE, rn, fh, ro int32
	var a1, hF, lE, rp, lF, hG, rq, rr, rs, rt, hH, ru, lG, hI, dq, lH int32
	var lI, lJ, lK, lL, rv, as, rw, lM, lN, lO, dr, ds, dt, rx, lP, ry int32
	var lQ, rz, at, rA, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, lR, lS int32
	var lT, lU, hJ, lV, lW, hK, lX, lY, lZ, l4, l5, l6, l7, l8, l9, ma int32
	var mb, mc, rB, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, rC, rD, hL int32
	var fi, hM, fj, fk, fl, fm, hN, hO, hP, rE, rF, rG, rH, cf, dE, dF int32
	var dG, dH, cg, md, me, hQ, mf, rI, fn, rJ, mg, mh, mi, rK, rL, rM int32
	var mj, mk, ml, mm, mn, mo, rN, rO, rP, hR, mp, mq, fo, mr, ms, rQ int32
	var rR, mt, rS, rT, rU, rV, hS, ch, rW, mu, mv, mw, rX, mx, hT, rY int32
	var my, hU, rZ, r0, r1, r2, N int32
	var r3, r4, r5, r6, r7, r8, r9, sa, sb, sc, sd, se, sf, sg, dI, dJ int64
	var c, d, e, f, g, h, i, W, au, X, dK, mz, Y, av, mA, Z int64
	var aw, O, aa, dL, ax, fp, mB, ab, ay, mC, ac, az, P, aA, ad, aB int64
	var ae, aC, Q, aD, af, aE, ag, aF, R, S, sh, si, sj, sk, sl, sm int64
	var mD, dM, T, U, sn, so, sp, mE, mF, sq, sr, ss, st, su, sv, sw int64
	var sx, sy, sz, sA, sB, sC, sD, sE, sF, sG, sH, ci, cj, mG, dN, fq int64
	var fr, sI, sJ, fs, ft, ck, cl, sK, sL, sM, sN, sO, sP, sQ, sR, sS int64
	var sT, sU, sV, sW, sX, aG, a2, a3, mH, sY, sZ, s0, s1, s2, s3, s4 int64
	var s5, s6, s7, s8, cm, cn, s9, ta, tb, tc, td, te, tf, tg, th, ti int64
	var tj, tk, tl, tm, tn, to, tp, tq, tr, ts, tt, tu, tv, tw, tx, ty int64
	var tz, tA, tB, tC, tD, tE, tF, tG, tH, tI, tJ, tK, tL, tM, tN, tO int64
	var tP, tQ, tR, tS, tT, tU, tV, tW, tX, tY, tZ, t0, t1, t2, t3, t4 int64
	var t5, t6, mI, t7, t8, t9, ua, ub, uc, ud, ue, uf, ug, uh, ui, uj int64
	var uk, ul, um, un, uo, up, uq, ur, us, ut, uu, uv, uw, ux, uy, uz int64
	var uA, mJ, co, dO, uB, mK, mL, uC, mM, uD, uE, uF, uG, uH int64
	o = 0
	mN = m.G0
	b = mN - 640
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(o)
	dP = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	hV = Fn1981(m, l2, dP)
	a = m.M
	if hV == o {
		goto aX
	}
	Fn1993(m, b+568, hV, 0)
	a = m.M
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+580)))
	fv = *(*int32)(unsafe.Add(a, uint32(b)+576))
	fw = *(*int32)(unsafe.Add(a, uint32(b)+572))
	hW = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if hW == -1 {
		goto aY
	}
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+583)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(mO)
	mP = int32(*(*uint16)(unsafe.Add(a, uint32(b)+581)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+13)) = uint16(mP)
	r3 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = r3
	r4 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = r4
	r5 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = r5
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(fu)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fv
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fw
	*(*int32)(unsafe.Add(a, uint32(l0))) = hW
	N = b
a:
	m.G0 = N + 640
	return
aX:
	Fn1993(m, b+24, l2, 0)
	a = m.M
	mU = *(*int32)(unsafe.Add(a, uint32(b)+24))
	switch mU + 1 {
	case 0:
		goto aZ
	case 1:
		goto a0
	default:
	}
	sb = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = sb
	sc = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = sc
	sd = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = sd
	se = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = se
	sf = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0))) = sf
	N = b
	goto a
aY:
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch mQ {
	default:
	case 1:
		goto a1
	case 2:
		hX = fu
		goto E
	}
F:
	fx = b + 148
	Fn1994(m, b+16, fw, fv)
	a = m.M
	r6 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	mR = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+588)) = uint8(mR)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = r6
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = l2
	Fn1995(m, b+136, fw, fv, b+568)
	a = m.M
	hY = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if hY == -1 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hY
	fy = b + 160
	r7 = *(*int64)(unsafe.Add(a, uint32(fy)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = r7
	r8 = *(*int64)(unsafe.Add(a, uint32(fy)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = r8
	r9 = *(*int64)(unsafe.Add(a, uint32(fy)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = r9
	sa = *(*int64)(unsafe.Add(a, uint32(fx)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = sa
	mS = *(*int32)(unsafe.Add(a, uint32(fx)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = mS
	N = b
	goto a
E:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(hX)
	goto F
a1:
	if fu&255 != 0 {
		goto F
	}
	hX = 0
	goto E
a2:
	mT = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn1996(m, l0, dP, mT, fx)
	a = m.M
	N = b
	goto a
aZ:
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	mv = *(*int32)(unsafe.Add(a, uint32(b)+32))
	mw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	rX = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch rX {
	default:
	case 1:
		goto a3
	case 2:
		mx = mu
		goto G
	}
H:
	hT = b + 196
	Fn1994(m, b+8, mw, mv)
	a = m.M
	uD = *(*int64)(unsafe.Add(a, uint32(b)+8))
	rY = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+588)) = uint8(rY)
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = uD
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = l2
	Fn1995(m, b+184, mw, mv, b+568)
	a = m.M
	my = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if my == -1 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = my
	hU = b + 208
	uE = *(*int64)(unsafe.Add(a, uint32(hU)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = uE
	uF = *(*int64)(unsafe.Add(a, uint32(hU)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = uF
	uG = *(*int64)(unsafe.Add(a, uint32(hU)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = uG
	uH = *(*int64)(unsafe.Add(a, uint32(hT)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = uH
	rZ = *(*int32)(unsafe.Add(a, uint32(hT)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = rZ
	N = b
	goto a
a0:
	Fn1953(m, b+64, l2)
	a = m.M
	mV = *(*int32)(unsafe.Add(a, uint32(b)+64))
	switch mV + 1 {
	case 0:
		goto a5
	case 1:
		goto a6
	default:
	}
	s4 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = s4
	s5 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = s5
	s6 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = s6
	s7 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s7
	s8 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s8
	ch = b
I:
	rW = *(*int32)(unsafe.Add(a, uint32(ch)+24))
	if rW == -1 {
		N = ch
		goto a
	}
	Fn1259(m, ch+24)
	a = m.M
	N = ch
	goto a
J:
	Fn1259(m, hS+64)
	a = m.M
	ch = hS
	goto I
K:
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = mM
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = mt
	rS = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if rS != 2 {
		goto a7
	}
	rT = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(rT)
a7:
	rU = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn1996(m, l0, dP, rU, b+124)
	a = m.M
	Fn1999(m, b+104)
	a = m.M
	rV = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if rV == -1 {
		ch = b
		goto I
	}
	hS = b
	goto J
a8:
	uC = *(*int64)(unsafe.Add(a, uint32(b)+236))
	rR = *(*int32)(unsafe.Add(a, uint32(b)+232))
	Fn1266(m, b+244)
	a = m.M
	mM = uC
	mt = rR
	goto K
L:
	rN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+122)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+39)) = uint8(rN)
	rO = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+37)) = uint16(rO)
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(mm)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ml
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = mk
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = mn
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = mL
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mK
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = mo
	*(*int32)(unsafe.Add(a, uint32(l0))) = mj
	rP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if uint32(rP) < 2 {
		goto h
	}
	hR = *(*int32)(unsafe.Add(a, uint32(b)+112))
	mp = *(*int32)(unsafe.Add(a, uint32(hR)))
	if 1073741823 < mp {
		goto M
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(hR))) = mq
	if mq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, hR)
	a = m.M
M:
	fo = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if fo == 0 {
		goto h
	}
	mr = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < mr {
		goto h
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = ms
	if ms != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
h:
	rQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if rQ == -1 {
		N = b
		goto a
	}
	Fn1259(m, b+24)
	a = m.M
	N = b
	goto a
a9:
	rL = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if rL == 0 {
		goto a8
	}
	uB = *(*int64)(unsafe.Add(a, uint32(b)+248))
	rM = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn395(m, b+232)
	a = m.M
	mj = 0
	mK = uB
	mL = mH
	mk = fj
	ml = fk
	mm = fl
	mn = fm
	mo = rM
	goto L
c:
	Fn1266(m, b+244)
	a = m.M
	md = *(*int32)(unsafe.Add(a, uint32(b)+236))
	me = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if me == 0 {
		goto ba
	}
	hQ = md
	mf = me
bb:
	rI = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(hQ)))
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[2])))
	if 0 < rJ {
		goto bc
	}
	Fn224(m, fn)
	a = m.M
u:
	mi = mf + -1
	if mi != 0 {
		hQ = hQ + 4
		mf = mi
		goto bb
	}
ba:
	rK = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if rK == 0 {
		goto bd
	}
	m.Env.Free(m, md)
	a = m.M
bd:
	if cf == -1 {
		mM = co
		mt = cg
		goto K
	}
	mj = cf
	mK = co
	mL = dO
	mk = dE
	ml = dF
	mm = dG
	mn = dH
	mo = cg
	goto L
v:
	rE = int32(*(*uint16)(unsafe.Add(a, uint32(b)+348)))
	*(*uint16)(unsafe.Add(a, uint32(b)+408)) = uint16(rE)
	rF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+350)))
	*(*uint8)(unsafe.Add(a, uint32(b)+410)) = uint8(rF)
	if fi == -1 {
		goto a9
	}
	rG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+410)))
	*(*uint8)(unsafe.Add(a, uint32(b)+122)) = uint8(rG)
	rH = int32(*(*uint16)(unsafe.Add(a, uint32(b)+408)))
	*(*uint16)(unsafe.Add(a, uint32(b)+120)) = uint16(rH)
	mJ = 32
	cf = fi
	co = base.I64_extend_i32_u(hN)<<(uint(mJ)%64) | base.I64_extend_i32_u(hO)
	dO = base.I64_extend_i32_u(hL)<<(uint(mJ)%64) | base.I64_extend_i32_u(hM)
	dE = fj
	dF = fk
	dG = fl
	dH = fm
	cg = hP
	goto c
be:
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hh = *(*int32)(unsafe.Add(a, uint32(k7)))
	k8 = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741824 <= k8 {
		dg = hh
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(hh))) = k8 + 1
	qP = *(*int32)(unsafe.Add(a, uint32(k7)))
	dg = qP
bf:
	hi = *(*int32)(unsafe.Add(a, uint32(dg)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = hi
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = hi
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = dg
	qQ = *(*int32)(unsafe.Add(a, uint32(dg)+8))
	if hi != qQ {
		goto N
	}
	dh = b + 605
	di = b + 576
	b3 = b + 512
	dj = b + 628
	k9 = dg
	aY = an
	e1 = ei
	e2 = ej
bg:
	qR = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if qR == -1 {
		goto bh
	}
	hj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = hj
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = hj
	qS = m.Env.PyDict_Next(m, k9, b+484, b+496, b+568)
	a = m.M
	if qS == hj {
		goto bi
	}
	qT = *(*int32)(unsafe.Add(a, uint32(b)+492))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = qT + -1
	j = *(*int32)(unsafe.Add(a, uint32(b)+496))
	la = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < la {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = la + 1
bj:
	r = *(*int32)(unsafe.Add(a, uint32(b)+568))
	lb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < lb {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = lb + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = j
	Fn1965(m, b+568, b+416, 1, 0)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+576))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+580))
	dk = *(*int32)(unsafe.Add(a, uint32(b)+572))
	hk = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if hk != -1 {
		goto bl
	}
	e3 = base.B2i32(dk == -2)
	if e3 == 0 {
		hv = b4
		hw = s
		goto O
	}
	Fn1263(m, b+568, s)
	a = m.M
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+576))
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+572))
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if e6 == -1 {
		hv = e4
		hw = e5
		goto O
	}
	qU = int32(*(*uint16)(unsafe.Add(a, uint32(b)+605)))
	*(*uint16)(unsafe.Add(a, uint32(b)+496)) = uint16(qU)
	qV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+607)))
	*(*uint8)(unsafe.Add(a, uint32(b)+498)) = uint8(qV)
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+604)))
	hm = *(*int32)(unsafe.Add(a, uint32(b)+600))
	hn = *(*int32)(unsafe.Add(a, uint32(b)+596))
	ho = *(*int32)(unsafe.Add(a, uint32(b)+592))
	hp = *(*int32)(unsafe.Add(a, uint32(b)+588))
	hq = *(*int32)(unsafe.Add(a, uint32(b)+584))
	hr = *(*int32)(unsafe.Add(a, uint32(b)+580))
	lc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < lc {
		b5 = hp
		b6 = e6
		b7 = hq
		b8 = hn
		b9 = hm
		ca = hl
		cb = ho
		cc = hr
		cd = e4
		ce = e5
		goto w
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ld
	if ld != 0 {
		b5 = hp
		b6 = e6
		b7 = hq
		b8 = hn
		b9 = hm
		ca = hl
		cb = ho
		cc = hr
		cd = e4
		ce = e5
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	b5 = hp
	b6 = e6
	b7 = hq
	b8 = hn
	b9 = hm
	ca = hl
	cb = ho
	cc = hr
	cd = e4
	ce = e5
w:
	lR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < lR {
		goto P
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = lS
	if lS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
P:
	lT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < lT {
		goto Q
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = lU
	if lU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Q:
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+480))
	lV = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if 1073741823 < lV {
		goto R
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(hJ))) = lW
	if lW != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, hJ)
	a = m.M
R:
	hK = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if hK == 0 {
		du = b5
		dv = b6
		dw = b7
		dx = b8
		dy = b9
		dz = ca
		dA = cb
		dB = cc
		dC = cd
		dD = ce
		goto i
	}
	lX = hK << 3
	if lX+hK == -17 {
		du = b5
		dv = b6
		dw = b7
		dx = b8
		dy = b9
		dz = ca
		dA = cb
		dB = cc
		dC = cd
		dD = ce
		goto i
	}
	lY = b5
	lZ = lX
	l4 = b6
	l5 = b7
	l6 = b8
	l7 = b9
	l8 = ca
	l9 = cb
	ma = cc
	mb = cd
	mc = ce
bm:
	rB = *(*int32)(unsafe.Add(a, uint32(b)+352))
	m.Env.Free(m, rB-lZ+-8)
	a = m.M
	du = lY
	dv = l4
	dw = l5
	dx = l6
	dy = l7
	dz = l8
	dA = l9
	dB = ma
	dC = mb
	dD = mc
i:
	rC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+498)))
	*(*uint8)(unsafe.Add(a, uint32(b)+350)) = uint8(rC)
	rD = int32(*(*uint16)(unsafe.Add(a, uint32(b)+496)))
	*(*uint16)(unsafe.Add(a, uint32(b)+348)) = uint16(rD)
	hL = du
	fi = dv
	hM = dw
	fj = dx
	fk = dy
	fl = dz
	fm = dA
	hN = dB
	hO = dC
	hP = dD
	goto v
d:
	qN = int32(*(*uint16)(unsafe.Add(a, uint32(b)+412)))
	*(*uint16)(unsafe.Add(a, uint32(b)+348)) = uint16(qN)
	qO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+414)))
	*(*uint8)(unsafe.Add(a, uint32(b)+350)) = uint8(qO)
	hL = c6
	fi = c7
	hM = c8
	fj = c9
	fk = da
	fl = db
	fm = dc
	hN = dd
	hO = de
	hP = df
	goto v
S:
	qM = *(*int32)(unsafe.Add(a, uint32(b)+352))
	m.Env.Free(m, qM-kX+-8)
	a = m.M
	c6 = kW
	c7 = kY
	c8 = kZ
	c9 = k0
	da = k1
	db = k2
	dc = k3
	dd = k4
	de = k5
	df = k6
	goto d
j:
	hf = *(*int32)(unsafe.Add(a, uint32(b)+416))
	kT = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < kT {
		goto T
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(hf))) = kU
	if kU != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, hf)
	a = m.M
T:
	hg = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if hg == 0 {
		c6 = bT
		c7 = bU
		c8 = bV
		c9 = bW
		da = bX
		db = bY
		dc = bZ
		dd = b0
		de = b1
		df = b2
		goto d
	}
	kV = hg << 3
	if kV+hg == -17 {
		c6 = bT
		c7 = bU
		c8 = bV
		c9 = bW
		da = bX
		db = bY
		dc = bZ
		dd = b0
		de = b1
		df = b2
		goto d
	}
	kW = bT
	kX = kV
	kY = bU
	kZ = bV
	k0 = bW
	k1 = bX
	k2 = bY
	k3 = bZ
	k4 = b0
	k5 = b1
	k6 = b2
	goto S
k:
	kR = int32(*(*uint16)(unsafe.Add(a, uint32(b)+348)))
	*(*uint16)(unsafe.Add(a, uint32(b)+408)) = uint16(kR)
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+350)))
	*(*uint8)(unsafe.Add(a, uint32(b)+410)) = uint8(kS)
	*(*uint16)(unsafe.Add(a, uint32(b)+120)) = uint16(kR)
	*(*uint8)(unsafe.Add(a, uint32(b)+122)) = uint8(kS)
	mI = 32
	cf = eV
	co = base.I64_extend_i32_u(eR)<<(uint(mI)%64) | base.I64_extend_i32_u(eU)
	dO = base.I64_extend_i32_u(eT)<<(uint(mI)%64) | base.I64_extend_i32_u(eS)
	dE = eW
	dF = eX
	dG = eY
	dH = eZ
	cg = e0
	goto c
bn:
	pY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn1970(m, b+568, pY)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(b)+584))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+580))
	eB = *(*int32)(unsafe.Add(a, uint32(b)+576))
	cV = *(*int32)(unsafe.Add(a, uint32(b)+572))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if eC == -1 {
		goto bo
	}
	pZ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+605)))
	*(*uint16)(unsafe.Add(a, uint32(b)+348)) = uint16(pZ)
	p0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+607)))
	*(*uint8)(unsafe.Add(a, uint32(b)+350)) = uint8(p0)
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+604)))
	gK = *(*int32)(unsafe.Add(a, uint32(b)+600))
	gL = *(*int32)(unsafe.Add(a, uint32(b)+596))
	gM = *(*int32)(unsafe.Add(a, uint32(b)+592))
	gN = *(*int32)(unsafe.Add(a, uint32(b)+588))
	gO = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if gO == 0 {
		eR = eA
		eS = ez
		eT = gN
		eU = eB
		eV = eC
		eW = gL
		eX = gK
		eY = gJ
		eZ = gM
		e0 = cV
		goto k
	}
	kb = gO << 3
	if kb+gO == -17 {
		eR = eA
		eS = ez
		eT = gN
		eU = eB
		eV = eC
		eW = gL
		eX = gK
		eY = gJ
		eZ = gM
		e0 = cV
		goto k
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(b)+352))
	m.Env.Free(m, p1-kb+-8)
	a = m.M
	eR = eA
	eS = ez
	eT = gN
	eU = eB
	eV = eC
	eW = gL
	eX = gK
	eY = gJ
	eZ = gM
	e0 = cV
	goto k
bp:
	oX = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn1997(m, b+568, oX)
	a = m.M
	oY = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if oY != 0 {
		goto bq
	}
	jg = *(*int32)(unsafe.Add(a, uint32(b)+572))
	oZ = *(*int32)(unsafe.Add(a, uint32(jg)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = oZ
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = jg
	cB = b + 605
	cC = b + 576
	bl = b + 512
	cD = b + 628
	ao = ei
	ap = ej
e:
	Fn1973(m, b+432, b+416)
	a = m.M
	gf = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if gf == -2 {
		goto br
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+440))
	k = *(*int32)(unsafe.Add(a, uint32(b)+436))
	if gf == -1 {
		goto bs
	}
	o0 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+469)))
	*(*uint16)(unsafe.Add(a, uint32(b)+412)) = uint16(o0)
	o1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+471)))
	*(*uint8)(unsafe.Add(a, uint32(b)+414)) = uint8(o1)
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+468)))
	o3 = *(*int32)(unsafe.Add(a, uint32(b)+464))
	o4 = *(*int32)(unsafe.Add(a, uint32(b)+460))
	o5 = *(*int32)(unsafe.Add(a, uint32(b)+456))
	o6 = *(*int32)(unsafe.Add(a, uint32(b)+452))
	o7 = *(*int32)(unsafe.Add(a, uint32(b)+448))
	o8 = *(*int32)(unsafe.Add(a, uint32(b)+444))
	bx = o6
	by = gf
	bz = o7
	bA = o4
	bB = o3
	bC = o2
	bD = o5
	bE = o8
	bF = t
	bG = k
x:
	gG = *(*int32)(unsafe.Add(a, uint32(b)+416))
	jW = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < jW {
		goto U
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(gG))) = jX
	if jX != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, gG)
	a = m.M
U:
	gH = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if gH == 0 {
		cL = bx
		cM = by
		cN = bz
		cO = bA
		cP = bB
		cQ = bC
		cR = bD
		cS = bE
		cT = bF
		cU = bG
		goto l
	}
	jY = gH << 3
	if jY+gH == -17 {
		cL = bx
		cM = by
		cN = bz
		cO = bA
		cP = bB
		cQ = bC
		cR = bD
		cS = bE
		cT = bF
		cU = bG
		goto l
	}
	jZ = bx
	j0 = jY
	j1 = by
	j2 = bz
	j3 = bA
	j4 = bB
	j5 = bC
	j6 = bD
	j7 = bE
	j8 = bF
	j9 = bG
bt:
	pK = *(*int32)(unsafe.Add(a, uint32(b)+352))
	m.Env.Free(m, pK-j0+-8)
	a = m.M
	cL = jZ
	cM = j1
	cN = j2
	cO = j3
	cP = j4
	cQ = j5
	cR = j6
	cS = j7
	cT = j8
	cU = j9
l:
	pL = int32(*(*uint16)(unsafe.Add(a, uint32(b)+412)))
	*(*uint16)(unsafe.Add(a, uint32(b)+348)) = uint16(pL)
	pM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+414)))
	*(*uint8)(unsafe.Add(a, uint32(b)+350)) = uint8(pM)
	hL = cL
	fi = cM
	hM = cN
	fj = cO
	fk = cP
	fl = cQ
	fm = cR
	hN = cS
	hO = cT
	hP = cU
	goto v
m:
	ge = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if ge == 0 {
		cf = bf
		co = cm
		dO = cn
		dE = bg
		dF = bh
		dG = bi
		dH = bj
		cg = bk
		goto c
	}
	jf = ge << 3
	if jf+ge == -17 {
		cf = bf
		co = cm
		dO = cn
		dE = bg
		dF = bh
		dG = bi
		dH = bj
		cg = bk
		goto c
	}
	oW = *(*int32)(unsafe.Add(a, uint32(b)+256))
	m.Env.Free(m, oW-jf+-8)
	a = m.M
	cf = bf
	co = cm
	dO = cn
	dE = bg
	dF = bh
	dG = bi
	dH = bj
	cg = bk
	goto c
a6:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if aR != 0 {
		goto bu
	}
	gc = 1
V:
	gd = *(*int32)(unsafe.Add(a, uint32(l2)))
	L = m.Env.Malloc(m, int32(72))
	a = m.M
	if L == 0 {
		goto bv
	}
	jd = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < jd {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(gd))) = jd + 1
bw:
	je = -1
	*(*int32)(unsafe.Add(a, uint32(L)+56)) = je
	*(*int32)(unsafe.Add(a, uint32(L)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = aR
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = gc
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = aR
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = -2147483632
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = gd
	*(*int32)(unsafe.Add(a, uint32(L))) = je
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	hS = b
	goto J
bx:
	Fn194(m, 4, hZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
by:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	mW = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = mW
	sg = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = sg
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a4 != 0 {
		goto bz
	}
	h1 = 4
bA:
	h2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = h2
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = h1
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = h2
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = 34359738368
	mX = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[3])))
	if h3 != 0 {
		fz = h3
		goto bB
	}
	mY = Fn267(m)
	a = m.M
	fz = mY
bB:
	mZ = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(fz)+4))
	m1 = *(*int32)(unsafe.Add(a, uint32(fz)))
	h4 = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[4])))
	if h4 != 0 {
		aH = h4
		goto bC
	}
	m2 = Fn268(m)
	a = m.M
	aH = m2
bC:
	m3 = *(*int32)(unsafe.Add(a, uint32(m0)+12))
	m4 = m.T0[m3].(func(*base.Module, int32) int32)(m, m1)
	a = m.M
	h5 = 8
	dI = *(*int64)(unsafe.Add(a, uint32(aH+h5)))
	dJ = dI ^ base.I64_extend_i32_u(m4)
	c = 56
	d = 65280
	e = 40
	f = 16711680
	g = 24
	h = 4278190080
	i = 8
	W = -6364136223846793006
	au = (dJ<<(uint(c)%64) | dJ&d<<(uint(e)%64) | (dJ&f<<(uint(g)%64) | dJ&h<<(uint(i)%64)) | (int64(uint64(dI)>>(uint(i)%64))&h | int64(uint64(dI)>>(uint(g)%64))&f | (int64(uint64(dI)>>(uint(e)%64))&d | int64(uint64(dI)>>(uint(c)%64))))) * W
	X = 3278503208170049880
	dK = au<<(uint(c)%64) | au&d<<(uint(e)%64) | (au&f<<(uint(g)%64) | au&h<<(uint(i)%64)) | (int64(uint64(au)>>(uint(i)%64))&h | int64(uint64(au)>>(uint(g)%64))&f | (int64(uint64(au)>>(uint(e)%64))&d | int64(uint64(au)>>(uint(c)%64)))) ^ dJ*X
	mz = *(*int64)(unsafe.Add(a, uint32(aH)+56))
	Y = dK ^ mz
	av = (Y<<(uint(c)%64) | Y&d<<(uint(e)%64) | (Y&f<<(uint(g)%64) | Y&h<<(uint(i)%64)) | (int64(uint64(Y)>>(uint(i)%64))&h | int64(uint64(Y)>>(uint(g)%64))&f | (int64(uint64(Y)>>(uint(e)%64))&d | int64(uint64(Y)>>(uint(c)%64))))) * W
	mA = *(*int64)(unsafe.Add(a, uint32(aH)+32))
	Z = Y*X ^ (av<<(uint(c)%64) | av&d<<(uint(e)%64) | (av&f<<(uint(g)%64) | av&h<<(uint(i)%64)) | (int64(uint64(av)>>(uint(i)%64))&h | int64(uint64(av)>>(uint(g)%64))&f | (int64(uint64(av)>>(uint(e)%64))&d | int64(uint64(av)>>(uint(c)%64))))) ^ mA
	aw = (Z<<(uint(c)%64) | Z&d<<(uint(e)%64) | (Z&f<<(uint(g)%64) | Z&h<<(uint(i)%64)) | (int64(uint64(Z)>>(uint(i)%64))&h | int64(uint64(Z)>>(uint(g)%64))&f | (int64(uint64(Z)>>(uint(e)%64))&d | int64(uint64(Z)>>(uint(c)%64))))) * W
	O = aw<<(uint(c)%64) | aw&d<<(uint(e)%64) | (aw&f<<(uint(g)%64) | aw&h<<(uint(i)%64)) | (int64(uint64(aw)>>(uint(i)%64))&h | int64(uint64(aw)>>(uint(g)%64))&f | (int64(uint64(aw)>>(uint(e)%64))&d | int64(uint64(aw)>>(uint(c)%64)))) ^ Z*X
	aa = *(*int64)(unsafe.Add(a, uint32(aH)))
	dL = aa ^ -1
	ax = (O<<(uint(c)%64) | O&d<<(uint(e)%64) | (O&f<<(uint(g)%64) | O&h<<(uint(i)%64)) | (int64(uint64(O)>>(uint(i)%64))&h | int64(uint64(O)>>(uint(g)%64))&f | (int64(uint64(O)>>(uint(e)%64))&d | int64(uint64(O)>>(uint(c)%64))))) * dL
	fp = aa<<(uint(c)%64) | aa&d<<(uint(e)%64) | (aa&f<<(uint(g)%64) | aa&h<<(uint(i)%64)) | (int64(uint64(aa)>>(uint(i)%64))&h | int64(uint64(aa)>>(uint(g)%64))&f | (int64(uint64(aa)>>(uint(e)%64))&d | int64(uint64(aa)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = base.I64_rotl(ax<<(uint(c)%64)|ax&d<<(uint(e)%64)|(ax&f<<(uint(g)%64)|ax&h<<(uint(i)%64))|(int64(uint64(ax)>>(uint(i)%64))&h|int64(uint64(ax)>>(uint(g)%64))&f|(int64(uint64(ax)>>(uint(e)%64))&d|int64(uint64(ax)>>(uint(c)%64))))^O*fp, O)
	mB = *(*int64)(unsafe.Add(a, uint32(aH)+48))
	ab = dK ^ mB
	ay = (ab<<(uint(c)%64) | ab&d<<(uint(e)%64) | (ab&f<<(uint(g)%64) | ab&h<<(uint(i)%64)) | (int64(uint64(ab)>>(uint(i)%64))&h | int64(uint64(ab)>>(uint(g)%64))&f | (int64(uint64(ab)>>(uint(e)%64))&d | int64(uint64(ab)>>(uint(c)%64))))) * W
	mC = *(*int64)(unsafe.Add(a, uint32(aH)+40))
	ac = ab*X ^ (ay<<(uint(c)%64) | ay&d<<(uint(e)%64) | (ay&f<<(uint(g)%64) | ay&h<<(uint(i)%64)) | (int64(uint64(ay)>>(uint(i)%64))&h | int64(uint64(ay)>>(uint(g)%64))&f | (int64(uint64(ay)>>(uint(e)%64))&d | int64(uint64(ay)>>(uint(c)%64))))) ^ mC
	az = (ac<<(uint(c)%64) | ac&d<<(uint(e)%64) | (ac&f<<(uint(g)%64) | ac&h<<(uint(i)%64)) | (int64(uint64(ac)>>(uint(i)%64))&h | int64(uint64(ac)>>(uint(g)%64))&f | (int64(uint64(ac)>>(uint(e)%64))&d | int64(uint64(ac)>>(uint(c)%64))))) * W
	P = az<<(uint(c)%64) | az&d<<(uint(e)%64) | (az&f<<(uint(g)%64) | az&h<<(uint(i)%64)) | (int64(uint64(az)>>(uint(i)%64))&h | int64(uint64(az)>>(uint(g)%64))&f | (int64(uint64(az)>>(uint(e)%64))&d | int64(uint64(az)>>(uint(c)%64)))) ^ ac*X
	aA = (P<<(uint(c)%64) | P&d<<(uint(e)%64) | (P&f<<(uint(g)%64) | P&h<<(uint(i)%64)) | (int64(uint64(P)>>(uint(i)%64))&h | int64(uint64(P)>>(uint(g)%64))&f | (int64(uint64(P)>>(uint(e)%64))&d | int64(uint64(P)>>(uint(c)%64))))) * dL
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = base.I64_rotl(aA<<(uint(c)%64)|aA&d<<(uint(e)%64)|(aA&f<<(uint(g)%64)|aA&h<<(uint(i)%64))|(int64(uint64(aA)>>(uint(i)%64))&h|int64(uint64(aA)>>(uint(g)%64))&f|(int64(uint64(aA)>>(uint(e)%64))&d|int64(uint64(aA)>>(uint(c)%64))))^P*fp, P)
	ad = dK ^ mC
	aB = (ad<<(uint(c)%64) | ad&d<<(uint(e)%64) | (ad&f<<(uint(g)%64) | ad&h<<(uint(i)%64)) | (int64(uint64(ad)>>(uint(i)%64))&h | int64(uint64(ad)>>(uint(g)%64))&f | (int64(uint64(ad)>>(uint(e)%64))&d | int64(uint64(ad)>>(uint(c)%64))))) * W
	ae = mz ^ (ad*X ^ (aB<<(uint(c)%64) | aB&d<<(uint(e)%64) | (aB&f<<(uint(g)%64) | aB&h<<(uint(i)%64)) | (int64(uint64(aB)>>(uint(i)%64))&h | int64(uint64(aB)>>(uint(g)%64))&f | (int64(uint64(aB)>>(uint(e)%64))&d | int64(uint64(aB)>>(uint(c)%64))))))
	aC = (ae<<(uint(c)%64) | ae&d<<(uint(e)%64) | (ae&f<<(uint(g)%64) | ae&h<<(uint(i)%64)) | (int64(uint64(ae)>>(uint(i)%64))&h | int64(uint64(ae)>>(uint(g)%64))&f | (int64(uint64(ae)>>(uint(e)%64))&d | int64(uint64(ae)>>(uint(c)%64))))) * W
	Q = aC<<(uint(c)%64) | aC&d<<(uint(e)%64) | (aC&f<<(uint(g)%64) | aC&h<<(uint(i)%64)) | (int64(uint64(aC)>>(uint(i)%64))&h | int64(uint64(aC)>>(uint(g)%64))&f | (int64(uint64(aC)>>(uint(e)%64))&d | int64(uint64(aC)>>(uint(c)%64)))) ^ ae*X
	aD = (Q<<(uint(c)%64) | Q&d<<(uint(e)%64) | (Q&f<<(uint(g)%64) | Q&h<<(uint(i)%64)) | (int64(uint64(Q)>>(uint(i)%64))&h | int64(uint64(Q)>>(uint(g)%64))&f | (int64(uint64(Q)>>(uint(e)%64))&d | int64(uint64(Q)>>(uint(c)%64))))) * dL
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = base.I64_rotl(aD<<(uint(c)%64)|aD&d<<(uint(e)%64)|(aD&f<<(uint(g)%64)|aD&h<<(uint(i)%64))|(int64(uint64(aD)>>(uint(i)%64))&h|int64(uint64(aD)>>(uint(g)%64))&f|(int64(uint64(aD)>>(uint(e)%64))&d|int64(uint64(aD)>>(uint(c)%64))))^Q*fp, Q)
	af = dK ^ mA
	aE = (af<<(uint(c)%64) | af&d<<(uint(e)%64) | (af&f<<(uint(g)%64) | af&h<<(uint(i)%64)) | (int64(uint64(af)>>(uint(i)%64))&h | int64(uint64(af)>>(uint(g)%64))&f | (int64(uint64(af)>>(uint(e)%64))&d | int64(uint64(af)>>(uint(c)%64))))) * W
	ag = mB ^ (af*X ^ (aE<<(uint(c)%64) | aE&d<<(uint(e)%64) | (aE&f<<(uint(g)%64) | aE&h<<(uint(i)%64)) | (int64(uint64(aE)>>(uint(i)%64))&h | int64(uint64(aE)>>(uint(g)%64))&f | (int64(uint64(aE)>>(uint(e)%64))&d | int64(uint64(aE)>>(uint(c)%64))))))
	aF = (ag<<(uint(c)%64) | ag&d<<(uint(e)%64) | (ag&f<<(uint(g)%64) | ag&h<<(uint(i)%64)) | (int64(uint64(ag)>>(uint(i)%64))&h | int64(uint64(ag)>>(uint(g)%64))&f | (int64(uint64(ag)>>(uint(e)%64))&d | int64(uint64(ag)>>(uint(c)%64))))) * W
	R = aF<<(uint(c)%64) | aF&d<<(uint(e)%64) | (aF&f<<(uint(g)%64) | aF&h<<(uint(i)%64)) | (int64(uint64(aF)>>(uint(i)%64))&h | int64(uint64(aF)>>(uint(g)%64))&f | (int64(uint64(aF)>>(uint(e)%64))&d | int64(uint64(aF)>>(uint(c)%64)))) ^ ag*X
	S = (R<<(uint(c)%64) | R&d<<(uint(e)%64) | (R&f<<(uint(g)%64) | R&h<<(uint(i)%64)) | (int64(uint64(R)>>(uint(i)%64))&h | int64(uint64(R)>>(uint(g)%64))&f | (int64(uint64(R)>>(uint(e)%64))&d | int64(uint64(R)>>(uint(c)%64))))) * dL
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = base.I64_rotl(S<<(uint(c)%64)|S&d<<(uint(e)%64)|(S&f<<(uint(g)%64)|S&h<<(uint(i)%64))|(int64(uint64(S)>>(uint(i)%64))&h|int64(uint64(S)>>(uint(g)%64))&f|(int64(uint64(S)>>(uint(e)%64))&d|int64(uint64(S)>>(uint(c)%64))))^R*fp, R)
	Fn293(m, b+568, h5, a4)
	a = m.M
	sh = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = sh
	si = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = si
	sj = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = sj
	sk = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = sk
	sl = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = sl
	sm = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = sm
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+18)))
	if h6 == 2 {
		goto bD
	}
	fA = h6
bE:
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+17)))
	if h7 == 2 {
		goto bF
	}
	fB = h7
bG:
	if fB&3 == 2 {
		goto W
	}
	h8 = 1
	if fB&h8 != 0 {
		goto W
	}
	if fA&1 != 0 {
		dR = h8
		goto X
	}
	dQ = m.Env.Malloc(m, int32(8))
	a = m.M
	if dQ == 0 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(dQ)+4)) = 73
	h9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = h9 + 52914
	ia = 1
	mD = 0
	bf = ia
	cm = mD
	cn = mD
	bg = dQ
	bh = h9 + 493488
	bi = 0
	bj = ia
	bk = o
	goto m
bz:
	hZ = a4 << 2
	h0 = m.Env.Malloc(m, hZ)
	a = m.M
	if h0 == 0 {
		goto bx
	}
	h1 = h0
	goto bA
bD:
	fA = m5
	goto bE
X:
	if a4 == 0 {
		mH = S
		an = o
		I = o
		J = o
		K = o
		ei = o
		ej = o
		goto Y
	}
	ic = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fC = 1
	m7 = base.B2i32(uint32(fC) < uint32(dR))
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	dS = b + 389
	dT = b + 613
	V = b + 576
	fE = *(*int32)(unsafe.Add(a, uint32(l2)))
	id = 4
	ah = b + 436
	dU = b + 504
	C = b + 352 | id
	n = ic
	dM = S
	T = dK
	U = dL
	cp = o
	cq = o
	cr = o
	cs = o
	fF = o
	D = o
	E = o
	F = o
	G = o
bH:
	dV = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if uint32(dV) < 2 {
		ie = dV
		goto bI
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ie = m8
bI:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	ig = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ig
	fG = n + 32
	if ie != 0 {
		goto bJ
	}
	ih = fG
bK:
	if dR&fC != 0 {
		goto bL
	}
	ii = ih
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ii
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 1
	if uint32(fC) < uint32(dR) {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 0
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 2
	in = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = in
	nn = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if nn == in {
		ck = T
		cl = U
		a9 = fF
		ba = D
		bb = E
		bc = F
		bd = G
		goto y
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)+308))
	io = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = io
	if ct == io {
		ck = T
		cl = U
		a9 = fF
		ba = D
		bb = E
		bc = F
		bd = G
		goto y
	}
	fI = *(*int32)(unsafe.Add(a, uint32(b)+108))
	no = *(*int32)(unsafe.Add(a, uint32(b)+104))
	switch no {
	default:
	case 1:
		goto bO
	case 2:
		goto bP
	}
	np = *(*int32)(unsafe.Add(a, uint32(fI)))
	Fn610(m, b+496, ct, np)
	a = m.M
	nq = *(*int32)(unsafe.Add(a, uint32(b)+496))
	if nq != 0 {
		goto bQ
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+500))
	if fJ == 0 {
		fs = T
		ft = U
		d8 = fJ
		d9 = D
		ea = E
		eb = F
		ec = G
		goto n
	}
	cv = -1
	ci = T
	cj = U
	cw = fJ
	a5 = D
	a6 = E
	a7 = F
	a8 = G
o:
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+418)))
	*(*uint8)(unsafe.Add(a, uint32(b)+478)) = uint8(nE)
	nF = int32(*(*uint16)(unsafe.Add(a, uint32(b)+416)))
	*(*uint16)(unsafe.Add(a, uint32(b)+476)) = uint16(nF)
	fM = cv
	mG = cj
	dW = ct
	dN = ci
	fq = ci
	fr = cj
	fN = a7
	fO = a6
	cx = a5
	cy = a8
	y = cw
	dX = a5
	dY = a6
	dZ = a7
	d0 = a8
bR:
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+478)))
	*(*uint8)(unsafe.Add(a, uint32(b)+418)) = uint8(nG)
	nH = int32(*(*uint16)(unsafe.Add(a, uint32(b)+476)))
	*(*uint16)(unsafe.Add(a, uint32(b)+416)) = uint16(nH)
	if fM == -1 {
		goto bS
	}
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+418)))
	*(*uint8)(unsafe.Add(a, uint32(b)+122)) = uint8(nI)
	nJ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+416)))
	*(*uint16)(unsafe.Add(a, uint32(b)+120)) = uint16(nJ)
	bf = fM
	cm = mG
	cn = dN
	bg = fN
	bh = fO
	bi = cx
	bj = cy
	bk = y
	goto m
W:
	if fA&1 != 0 {
		goto bT
	}
	ib = 2
bU:
	dR = ib
	goto X
bF:
	fB = m6
	goto bG
bT:
	ib = 3
	goto bU
Y:
	sY = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = sY
	sZ = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = sZ
	s0 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = s0
	s1 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = s1
	s2 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = s2
	s3 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = s3
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = b + 244
	oU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	switch oU {
	default:
		goto be
	case 1:
		goto bn
	case 2:
		goto bp
	}
bV:
	mH = aG
	an = ai
	I = aj
	J = ak
	K = al
	ei = fD
	ej = am
	goto Y
bJ:
	ih = ig
	goto bK
bL:
	ii = fG
	goto bM
b:
	jc = n + 72
	if jc != ic+a4*72 {
		n = jc
		dM = aG
		T = a2
		U = a3
		cp = ai
		cq = aj
		cr = ak
		cs = al
		fF = am
		D = aN
		E = aO
		F = aP
		G = aQ
		goto bH
	}
	goto bV
y:
	oh = *(*int32)(unsafe.Add(a, uint32(n)+68))
	oi = *(*int32)(unsafe.Add(a, uint32(n)+60))
	oj = *(*int32)(unsafe.Add(a, uint32(n)+64))
	Fn1963(m, b+496, oh+8, oi, oj, l3)
	a = m.M
	iV = *(*int32)(unsafe.Add(a, uint32(b)+496))
	switch iV + 1 {
	case 0:
		goto bW
	case 1:
		goto bX
	default:
	}
	oE = int32(*(*uint16)(unsafe.Add(a, uint32(b)+533)))
	*(*uint16)(unsafe.Add(a, uint32(b)+120)) = uint16(oE)
	oF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+535)))
	*(*uint8)(unsafe.Add(a, uint32(b)+122)) = uint8(oF)
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+532)))
	oH = *(*int32)(unsafe.Add(a, uint32(b)+528))
	oI = *(*int32)(unsafe.Add(a, uint32(b)+524))
	oJ = *(*int32)(unsafe.Add(a, uint32(b)+520))
	sK = *(*int64)(unsafe.Add(a, uint32(b)+512))
	sL = *(*int64)(unsafe.Add(a, uint32(b)+504))
	oK = *(*int32)(unsafe.Add(a, uint32(b)+500))
	bf = iV
	cm = sL
	cn = sK
	bg = oI
	bh = oH
	bi = oG
	bj = oJ
	bk = oK
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 0
	ck = fs
	cl = ft
	a9 = d8
	ba = d9
	bb = ea
	bc = eb
	bd = ec
	goto y
bN:
	if 1 < uint32(dV) {
		goto bY
	}
	ij = dV
	fH = n + 4
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = fH
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = fH + ij*24
	Fn1955(m, b+568, b+104, b+320)
	a = m.M
	ik = *(*int32)(unsafe.Add(a, uint32(b)+576))
	if ik == -2 {
		goto b0
	}
	nb = int32(*(*uint16)(unsafe.Add(a, uint32(dT))))
	*(*uint16)(unsafe.Add(a, uint32(b)+472)) = uint16(nb)
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(dT)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+474)) = uint8(nc)
	im = ik
b1:
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(b)+612)))
	nh = *(*int32)(unsafe.Add(a, uint32(b)+608))
	ni = *(*int32)(unsafe.Add(a, uint32(b)+604))
	nj = *(*int32)(unsafe.Add(a, uint32(b)+600))
	sn = *(*int64)(unsafe.Add(a, uint32(b)+592))
	so = *(*int64)(unsafe.Add(a, uint32(b)+584))
	nk = *(*int32)(unsafe.Add(a, uint32(b)+580))
	sp = *(*int64)(unsafe.Add(a, uint32(b)+568))
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+474)))
	*(*uint8)(unsafe.Add(a, uint32(b)+478)) = uint8(nl)
	nm = int32(*(*uint16)(unsafe.Add(a, uint32(b)+472)))
	*(*uint16)(unsafe.Add(a, uint32(b)+476)) = uint16(nm)
	fM = im
	mG = so
	dW = base.I32_wrap_i64(sp)
	dN = sn
	fq = T
	fr = U
	fN = ni
	fO = nh
	cx = ng
	cy = nj
	y = nk
	dX = D
	dY = E
	dZ = F
	d0 = G
	goto bR
bY:
	m9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	na = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ij = m9
	fH = na
	goto bZ
b0:
	*(*int64)(unsafe.Add(a, uint32(b)+316)) = 0
	nd = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if nd == 0 {
		goto Z
	}
	Fn1955(m, b+568, b+104, b+328)
	a = m.M
	il = *(*int32)(unsafe.Add(a, uint32(b)+576))
	if il == -2 {
		goto Z
	}
	ne = int32(*(*uint16)(unsafe.Add(a, uint32(dT))))
	*(*uint16)(unsafe.Add(a, uint32(b)+472)) = uint16(ne)
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(dT)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+474)) = uint8(nf)
	im = il
	goto b1
aa:
	nx = int32(*(*uint16)(unsafe.Add(a, uint32(dS))))
	*(*uint16)(unsafe.Add(a, uint32(b)+416)) = uint16(nx)
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(dS)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+418)) = uint8(ny)
	nz = *(*int32)(unsafe.Add(a, uint32(b)+356))
	sG = *(*int64)(unsafe.Add(a, uint32(b)+360))
	sH = *(*int64)(unsafe.Add(a, uint32(b)+368))
	nA = *(*int32)(unsafe.Add(a, uint32(b)+376))
	nB = *(*int32)(unsafe.Add(a, uint32(b)+380))
	nC = *(*int32)(unsafe.Add(a, uint32(b)+384))
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+388)))
	cv = 1
	ci = sH
	cj = sG
	cw = nz
	a5 = nD
	a6 = nC
	a7 = nB
	a8 = nA
	goto o
b2:
	sy = *(*int64)(unsafe.Add(a, uint32(V)+24))
	*(*int64)(unsafe.Add(a, uint32(ah)+24)) = sy
	sz = *(*int64)(unsafe.Add(a, uint32(V)+16))
	*(*int64)(unsafe.Add(a, uint32(ah)+16)) = sz
	sA = *(*int64)(unsafe.Add(a, uint32(V)+8))
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = sA
	sB = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(ah))) = sB
	sC = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(C))) = sC
	sD = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = sD
	sE = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = sE
	sF = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = sF
	nw = *(*int32)(unsafe.Add(a, uint32(b)+464))
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = nw
	goto aa
bQ:
	sq = *(*int64)(unsafe.Add(a, uint32(dU)+24))
	*(*int64)(unsafe.Add(a, uint32(ah)+24)) = sq
	sr = *(*int64)(unsafe.Add(a, uint32(dU)+16))
	*(*int64)(unsafe.Add(a, uint32(ah)+16)) = sr
	ss = *(*int64)(unsafe.Add(a, uint32(dU)+8))
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = ss
	st = *(*int64)(unsafe.Add(a, uint32(dU)))
	*(*int64)(unsafe.Add(a, uint32(ah))) = st
	su = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(C))) = su
	sv = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = sv
	sw = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = sw
	sx = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = sx
	nv = *(*int32)(unsafe.Add(a, uint32(b)+464))
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = nv
	goto aa
bP:
	ns = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fI != 0 {
		goto b3
	}
	ip = 0
b4:
	Fn1957(m, b+352, ct, ns, ip)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(b)+356))
	fL = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if fL == -1 {
		goto b5
	}
	nt = int32(*(*uint16)(unsafe.Add(a, uint32(dS))))
	*(*uint16)(unsafe.Add(a, uint32(b)+416)) = uint16(nt)
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(dS)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+418)) = uint8(nu)
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+388)))
	ir = *(*int32)(unsafe.Add(a, uint32(b)+384))
	is = *(*int32)(unsafe.Add(a, uint32(b)+380))
	it = *(*int32)(unsafe.Add(a, uint32(b)+376))
	mE = *(*int64)(unsafe.Add(a, uint32(b)+368))
	mF = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if fL != -2 {
		cv = fL
		ci = mE
		cj = mF
		cw = cu
		a5 = iq
		a6 = ir
		a7 = is
		a8 = it
		goto o
	}
	fs = mE
	ft = mF
	d8 = cu
	d9 = iq
	ea = ir
	eb = is
	ec = it
	goto n
bO:
	Fn1956(m, b+568, ct, fI)
	a = m.M
	nr = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if nr != 0 {
		goto b2
	}
	fK = *(*int32)(unsafe.Add(a, uint32(b)+572))
	if fK == 0 {
		fs = T
		ft = U
		d8 = fK
		d9 = D
		ea = E
		eb = F
		ec = G
		goto n
	}
	cv = -1
	ci = T
	cj = U
	cw = fK
	a5 = D
	a6 = E
	a7 = F
	a8 = G
	goto o
b3:
	ip = b + 104 | id
	goto b4
b5:
	if cu == 0 {
		fs = T
		ft = U
		d8 = cu
		d9 = D
		ea = E
		eb = F
		ec = G
		goto n
	}
	cv = -1
	ci = T
	cj = U
	cw = cu
	a5 = D
	a6 = E
	a7 = F
	a8 = G
	goto o
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = y
	nK = *(*int32)(unsafe.Add(a, uint32(dW+16)))
	nL = *(*int32)(unsafe.Add(a, uint32(dW+20)))
	Fn1958(m, b+256, nK, nL)
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(n)+56))
	iu = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < iu {
		iv = fP
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(fP))) = iu + 1
	nM = *(*int32)(unsafe.Add(a, uint32(n)+56))
	iv = nM
b6:
	iw = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = iv
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = iw
	nN = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = nN + 296
	nO = *(*int32)(unsafe.Add(a, uint32(n)+68))
	Fn1889(m, b+352, nO+8, b+480, l3)
	a = m.M
	ix = *(*int32)(unsafe.Add(a, uint32(b)+352))
	switch ix + 1 {
	case 0:
		goto b7
	case 1:
		goto b8
	default:
	}
	oa = int32(*(*uint16)(unsafe.Add(a, uint32(b)+389)))
	*(*uint16)(unsafe.Add(a, uint32(b)+120)) = uint16(oa)
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(b)+391)))
	*(*uint8)(unsafe.Add(a, uint32(b)+122)) = uint8(ob)
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+388)))
	od = *(*int32)(unsafe.Add(a, uint32(b)+384))
	oe = *(*int32)(unsafe.Add(a, uint32(b)+380))
	of = *(*int32)(unsafe.Add(a, uint32(b)+376))
	sI = *(*int64)(unsafe.Add(a, uint32(b)+368))
	sJ = *(*int64)(unsafe.Add(a, uint32(b)+360))
	og = *(*int32)(unsafe.Add(a, uint32(b)+356))
	Fn1962(m, b+432)
	a = m.M
	iT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < iT {
		goto ab
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = iU
	if iU != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ab:
	bf = ix
	cm = sJ
	cn = sI
	bg = oe
	bh = od
	bi = oc
	bj = of
	bk = og
	goto m
ac:
	d7 = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = iw
	if d7 == 0 {
		goto z
	}
	iP = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < iP {
		goto z
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = iQ
	if iQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
z:
	iR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < iR {
		aG = dN
		a2 = fq
		a3 = fr
		ai = d5
		aj = d6
		ak = cx
		al = cy
		am = y
		aN = dX
		aO = dY
		aP = dZ
		aQ = d0
		goto b
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = iS
	if iS != 0 {
		aG = dN
		a2 = fq
		a3 = fr
		ai = d5
		aj = d6
		ak = cx
		al = cy
		am = y
		aN = dX
		aO = dY
		aP = dZ
		aQ = d0
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	aG = dN
	a2 = fq
	a3 = fr
	ai = d5
	aj = d6
	ak = cx
	al = cy
	am = y
	aN = dX
	aO = dY
	aP = dZ
	aQ = d0
	goto b
b8:
	iB = *(*int32)(unsafe.Add(a, uint32(b)+356))
	fT = *(*int32)(unsafe.Add(a, uint32(b)+360))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+364))
	nY = *(*int32)(unsafe.Add(a, uint32(b)+244))
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if uint32(cz) <= uint32(nY-d2) {
		goto b9
	}
	d3 = b + 244
	nZ = m.G0
	aJ = nZ - 16
	m.G0 = aJ
	fU = cz + d2
	if uint32(cz) <= uint32(fU) {
		goto ca
	}
	iC = 0
	Fn257(m, iC, iC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	nP = *(*int32)(unsafe.Add(a, uint32(b)+356))
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+240))
	nQ = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if fQ != nQ {
		goto ad
	}
	d1 = b + 232
	nR = m.G0
	aI = nR - 16
	m.G0 = aI
	fR = 4
	iy = *(*int32)(unsafe.Add(a, uint32(d1)))
	nS = *(*int32)(unsafe.Add(a, uint32(d1)+4))
	iz = iy << 1
	if uint32(fR) < uint32(iz) {
		goto cb
	}
	fS = fR
cc:
	iA = 4
	Fn3040(m, aI+fR, iy, nS, fS, iA, iA)
	a = m.M
	nT = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if nT != 1 {
		goto cd
	}
	nU = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	nV = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	Fn257(m, nU, nV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	nX = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(nX+fQ<<2))) = nP
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fQ + 1
	d5 = fN
	d6 = fO
	goto ac
cb:
	fS = iz
	goto cc
cd:
	nW = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	*(*int32)(unsafe.Add(a, uint32(d1))) = fS
	*(*int32)(unsafe.Add(a, uint32(d1)+4)) = nW
	m.G0 = aI + 16
	goto ad
ae:
	if iB == 0 {
		goto ce
	}
	m.Env.Free(m, fT)
	a = m.M
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = iO
	d5 = fT
	d6 = iB
	goto ac
af:
	iG = 72
	fZ = iF + fY*iG
	iH = fY
	f0 = fT
	iI = cz * iG
cf:
	iJ = b + 568
	d4 = 72
	base.MemoryCopy(m, iJ, f0, d4)
	iK = b + 496
	iL = 1
	n8 = *(*int32)(unsafe.Add(a, uint32(n)+60))
	n9 = *(*int32)(unsafe.Add(a, uint32(n)+64))
	Fn1961(m, iK, dW, iJ, fD&iL, n8, n9)
	a = m.M
	base.MemoryCopy(m, fZ, iK, d4)
	iM = iH + iL
	iN = iI + -72
	if iN != 0 {
		fZ = fZ + d4
		iH = iM
		f0 = f0 + d4
		iI = iN
		goto cf
	}
	iO = iM
	goto ae
b9:
	if cz == 0 {
		iO = d2
		goto ae
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	fY = d2
	iF = n7
	goto af
cg:
	n5 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	n6 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	fY = n6
	iF = n5
	goto af
ca:
	fV = 4
	iD = *(*int32)(unsafe.Add(a, uint32(d3)))
	n0 = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	iE = iD << 1
	if uint32(fU) < uint32(iE) {
		goto ch
	}
	fW = fU
ci:
	if uint32(fW) < uint32(fV) {
		goto cj
	}
	fX = fW
ck:
	Fn259(m, aJ+fV, iD, n0, fX, 8, 72)
	a = m.M
	n1 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if n1 != 1 {
		goto cl
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	n3 = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	Fn257(m, n2, n3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	fW = iE
	goto ci
cj:
	fX = fV
	goto ck
cl:
	n4 = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	*(*int32)(unsafe.Add(a, uint32(d3))) = fX
	*(*int32)(unsafe.Add(a, uint32(d3)+4)) = n4
	m.G0 = aJ + 16
	goto cg
ag:
	Fn1964(m, b+336, i8)
	a = m.M
	i9 = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < i9 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(fE))) = i9 + 1
cm:
	cA = m.G1
	sM = *(*int64)(unsafe.Add(a, uint32(cA)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(V)+32)) = sM
	sN = *(*int64)(unsafe.Add(a, uint32(cA)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(V)+24)) = sN
	sO = *(*int64)(unsafe.Add(a, uint32(cA)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(V)+16)) = sO
	sP = *(*int64)(unsafe.Add(a, uint32(cA)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = sP
	sQ = *(*int64)(unsafe.Add(a, uint32(cA)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(V))) = sQ
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	oL = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if f9 != oL {
		goto ah
	}
	eh = b + 244
	oM = m.G0
	aM = oM - 16
	m.G0 = aM
	ga = 4
	ja = *(*int32)(unsafe.Add(a, uint32(eh)))
	oN = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	jb = ja << 1
	if uint32(ga) < uint32(jb) {
		goto cn
	}
	gb = ga
co:
	Fn259(m, aM+ga, ja, oN, gb, 8, 72)
	a = m.M
	oO = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	if oO != 1 {
		goto cp
	}
	oP = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	oQ = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	Fn257(m, oP, oQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	i8 = fG
	goto ag
bX:
	ou = *(*int32)(unsafe.Add(a, uint32(b)+500))
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+504))
	be = *(*int32)(unsafe.Add(a, uint32(b)+508))
	ov = *(*int32)(unsafe.Add(a, uint32(b)+244))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if uint32(be) <= uint32(ov-ee) {
		goto cq
	}
	ef = b + 244
	ow = m.G0
	aL = ow - 16
	m.G0 = aL
	f4 = be + ee
	if uint32(be) <= uint32(f4) {
		goto cr
	}
	i4 = 0
	Fn257(m, i4, i4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	iW = *(*int32)(unsafe.Add(a, uint32(b)+500))
	if iW == 0 {
		goto cs
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	ok = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if f1 != ok {
		goto aj
	}
	ed = b + 232
	ol = m.G0
	aK = ol - 16
	m.G0 = aK
	f2 = 4
	iX = *(*int32)(unsafe.Add(a, uint32(ed)))
	om = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	iY = iX << 1
	if uint32(f2) < uint32(iY) {
		goto ct
	}
	f3 = f2
cu:
	iZ = 4
	Fn3040(m, aK+f2, iX, om, f3, iZ, iZ)
	a = m.M
	on = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if on != 1 {
		goto cv
	}
	oo = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	op = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	Fn257(m, oo, op)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	if m7&fD == 0 {
		goto ai
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if uint32(i0) < 2 {
		goto cw
	}
	os = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ot = *(*int32)(unsafe.Add(a, uint32(n)+8))
	i1 = ot
	i2 = os
cx:
	if i2 == 0 {
		goto ai
	}
	i8 = i1
	goto ag
aj:
	or = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(or+f1<<2))) = iW
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = f1 + 1
	aG = dM
	a2 = ck
	a3 = cl
	ai = cp
	aj = cq
	ak = cr
	al = cs
	am = a9
	aN = ba
	aO = bb
	aP = bc
	aQ = bd
	goto b
ct:
	f3 = iY
	goto cu
cv:
	oq = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	*(*int32)(unsafe.Add(a, uint32(ed))) = f3
	*(*int32)(unsafe.Add(a, uint32(ed)+4)) = oq
	m.G0 = aK + 16
	goto aj
cw:
	i1 = n + 4
	i2 = i0
	goto cx
A:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = f8 + be
	if ou == 0 {
		aG = dM
		a2 = ck
		a3 = cl
		ai = cp
		aj = cq
		ak = cr
		al = cs
		am = a9
		aN = ba
		aO = bb
		aP = bc
		aQ = bd
		goto b
	}
	m.Env.Free(m, i3)
	a = m.M
	aG = dM
	a2 = ck
	a3 = cl
	ai = cp
	aj = cq
	ak = cr
	al = cs
	am = a9
	aN = ba
	aO = bb
	aP = bc
	aQ = bd
	goto b
ak:
	i7 = be * 72
	if i7 == 0 {
		f8 = eg
		goto A
	}
	oD = *(*int32)(unsafe.Add(a, uint32(b)+248))
	base.MemoryCopy(m, oD+eg*72, i3, i7)
	f8 = eg
	goto A
cq:
	if be == 0 {
		f8 = ee
		goto A
	}
	eg = ee
	goto ak
cy:
	oC = *(*int32)(unsafe.Add(a, uint32(b)+252))
	eg = oC
	goto ak
cr:
	f5 = 4
	i5 = *(*int32)(unsafe.Add(a, uint32(ef)))
	ox = *(*int32)(unsafe.Add(a, uint32(ef)+4))
	i6 = i5 << 1
	if uint32(f4) < uint32(i6) {
		goto cz
	}
	f6 = f4
cA:
	if uint32(f6) < uint32(f5) {
		goto cB
	}
	f7 = f6
cC:
	Fn259(m, aL+f5, i5, ox, f7, 8, 72)
	a = m.M
	oy = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if oy != 1 {
		goto cD
	}
	oz = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	oA = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	Fn257(m, oz, oA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	f6 = i6
	goto cA
cB:
	f7 = f5
	goto cC
cD:
	oB = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	*(*int32)(unsafe.Add(a, uint32(ef))) = f7
	*(*int32)(unsafe.Add(a, uint32(ef)+4)) = oB
	m.G0 = aL + 16
	goto cy
ah:
	oS = *(*int32)(unsafe.Add(a, uint32(b)+248))
	H = oS + f9*72
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = fE
	*(*int32)(unsafe.Add(a, uint32(H))) = -1
	sR = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = sR
	sS = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(H)+56)) = sS
	oT = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(H)+64)) = oT
	sT = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = sT
	sU = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = sU
	sV = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(H)+32)) = sV
	sW = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(H)+40)) = sW
	sX = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(H)+48)) = sX
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = f9 + 1
	aG = dM
	a2 = ck
	a3 = cl
	ai = cp
	aj = cq
	ak = cr
	al = cs
	am = a9
	aN = ba
	aO = bb
	aP = bc
	aQ = bd
	goto b
cn:
	gb = jb
	goto co
cp:
	oR = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	*(*int32)(unsafe.Add(a, uint32(eh))) = gb
	*(*int32)(unsafe.Add(a, uint32(eh)+4)) = oR
	m.G0 = aM + 16
	goto ah
bv:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cE:
	Fn194(m, 1, aR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	oV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ek = m.Env.Malloc(m, aR)
	a = m.M
	if ek == 0 {
		goto cE
	}
	if aR == 0 {
		gc = ek
		goto V
	}
	base.MemoryCopy(m, ek, oV, aR)
	gc = ek
	goto V
bq:
	pN = int32(*(*uint16)(unsafe.Add(a, uint32(b)+605)))
	*(*uint16)(unsafe.Add(a, uint32(b)+348)) = uint16(pN)
	pO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+607)))
	*(*uint8)(unsafe.Add(a, uint32(b)+350)) = uint8(pO)
	pP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+604)))
	pQ = *(*int32)(unsafe.Add(a, uint32(b)+600))
	pR = *(*int32)(unsafe.Add(a, uint32(b)+596))
	pS = *(*int32)(unsafe.Add(a, uint32(b)+592))
	pT = *(*int32)(unsafe.Add(a, uint32(b)+588))
	pU = *(*int32)(unsafe.Add(a, uint32(b)+584))
	pV = *(*int32)(unsafe.Add(a, uint32(b)+580))
	pW = *(*int32)(unsafe.Add(a, uint32(b)+576))
	gI = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if gI == 0 {
		goto al
	}
	ka = gI << 3
	if ka+gI == -17 {
		goto al
	}
	pX = *(*int32)(unsafe.Add(a, uint32(b)+352))
	m.Env.Free(m, pX-ka+-8)
	a = m.M
al:
	eR = pV
	eS = pU
	eT = pT
	eU = pW
	eV = 1
	eW = pR
	eX = pQ
	eY = pP
	eZ = pS
	e0 = ej
	goto k
cF:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = k
	Fn1965(m, b+568, b+472, 1, 0)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+576))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+580))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+572))
	gj = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if gj == -1 {
		goto cG
	}
	o9 = int32(*(*uint16)(unsafe.Add(a, uint32(cB))))
	*(*uint16)(unsafe.Add(a, uint32(b)+476)) = uint16(o9)
	pa = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+478)) = uint8(pa)
	if gj != 0 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = p
	jj = bm * 72
	cG = p + jj
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = cG
	if bm == 0 {
		gu = p
		cI = bm
		goto B
	}
	u = p
	jk = jj
	jl = bm
cI:
	em = *(*int32)(unsafe.Add(a, uint32(u+56)))
	if em == -2 {
		goto cJ
	}
	s9 = *(*int64)(unsafe.Add(a, uint32(u+60)))
	*(*int64)(unsafe.Add(a, uint32(cD))) = s9
	pb = *(*int32)(unsafe.Add(a, uint32(u+68)))
	*(*int32)(unsafe.Add(a, uint32(cD)+8)) = pb
	ta = *(*int64)(unsafe.Add(a, uint32(u)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ta
	tb = *(*int64)(unsafe.Add(a, uint32(u)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = tb
	tc = *(*int64)(unsafe.Add(a, uint32(u)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = tc
	td = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = td
	te = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = te
	tf = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = tf
	tg = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = tg
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = em
	jm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < jm {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = jm + 1
cK:
	Fn1312(m, b+304, k)
	a = m.M
	gk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gk {
		gl = gk
		goto am
	}
	en = gk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = en
	if en != 0 {
		gl = en
		goto am
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	gl = en
am:
	if em == -1 {
		goto cL
	}
	eo = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if eo != em {
		goto an
	}
	ep = b + 624
	pc = m.G0
	aS = pc - 16
	m.G0 = aS
	gm = 4
	jn = *(*int32)(unsafe.Add(a, uint32(ep)))
	pd = *(*int32)(unsafe.Add(a, uint32(ep)+4))
	jo = jn << 1
	if uint32(gm) < uint32(jo) {
		goto cM
	}
	gn = gm
cN:
	Fn259(m, aS+gm, jn, pd, gn, 8, 16)
	a = m.M
	pe = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if pe != 1 {
		goto cO
	}
	pf = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	pg = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	Fn257(m, pf, pg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
br:
	gg = *(*int32)(unsafe.Add(a, uint32(b)+416))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < gh {
		cE = gh
		goto ao
	}
	el = gh + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = el
	if el != 0 {
		cE = el
		goto ao
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
	cE = el
ao:
	gi = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if gi == 0 {
		cL = cE
		cM = -1
		cN = cD
		cO = an
		cP = I
		cQ = J
		cR = K
		cS = cB
		cT = ao
		cU = ap
		goto l
	}
	jh = -1
	ji = gi << 3
	if ji+gi == -17 {
		cL = cE
		cM = jh
		cN = cD
		cO = an
		cP = I
		cQ = J
		cR = K
		cS = cB
		cT = ao
		cU = ap
		goto l
	}
	jZ = cE
	j0 = ji
	j1 = jh
	j2 = cD
	j3 = an
	j4 = I
	j5 = J
	j6 = K
	j7 = cB
	j8 = ao
	j9 = ap
	goto bt
ap:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	ao = jU
	ap = jV
	goto e
aq:
	pB = Fn1966(m, b+352, gD, gC)
	a = m.M
	if pB != 0 {
		ex = gC
		ey = gD
		goto ar
	}
	jH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < jH {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = jH + 1
cP:
	jI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < jI {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = jI + 1
cQ:
	Fn1312(m, b+496, k)
	a = m.M
	jJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < jJ {
		goto as
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = jK
	if jK != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
as:
	cJ = m.Env.Malloc(m, int32(48))
	a = m.M
	if cJ == 0 {
		goto cF
	}
	tq = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(cJ)+8)) = tq
	tr = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(cJ))) = tr
	cK = m.G1
	ts = *(*int64)(unsafe.Add(a, uint32(cK)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(cC)+32)) = ts
	tt = *(*int64)(unsafe.Add(a, uint32(cK)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(cC)+24)) = tt
	tu = *(*int64)(unsafe.Add(a, uint32(cK)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(cC)+16)) = tu
	tv = *(*int64)(unsafe.Add(a, uint32(cK)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(cC)+8)) = tv
	tw = *(*int64)(unsafe.Add(a, uint32(cK)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(cC))) = tw
	ev = *(*int32)(unsafe.Add(a, uint32(b)+252))
	pC = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if ev != pC {
		goto at
	}
	ew = b + 244
	pD = m.G0
	aU = pD - 16
	m.G0 = aU
	gE = 4
	jL = *(*int32)(unsafe.Add(a, uint32(ew)))
	pE = *(*int32)(unsafe.Add(a, uint32(ew)+4))
	jM = jL << 1
	if uint32(gE) < uint32(jM) {
		goto cR
	}
	gF = gE
cS:
	Fn259(m, aU+gE, jL, pE, gF, 8, 72)
	a = m.M
	pF = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if pF != 1 {
		goto cT
	}
	pG = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	pH = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	Fn257(m, pG, pH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	jD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < jD {
		goto au
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = jE
	if jE != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
au:
	jF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < jF {
		bx = bn
		by = bo
		bz = bp
		bA = bq
		bB = br
		bC = bs
		bD = bt
		bE = bu
		bF = bv
		bG = bw
		goto x
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = jG
	if jG != 0 {
		bx = bn
		by = bo
		bz = bp
		bA = bq
		bB = br
		bC = bs
		bD = bt
		bE = bu
		bF = bv
		bG = bw
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	bx = bn
	by = bo
	bz = bp
	bA = bq
	bB = br
	bC = bs
	bD = bt
	bE = bu
	bF = bv
	bG = bw
	goto x
cG:
	if cF != -2 {
		gC = bm
		gD = p
		goto aq
	}
	Fn1263(m, b+568, p)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(b)+576))
	et = *(*int32)(unsafe.Add(a, uint32(b)+572))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if eu == -1 {
		gC = es
		gD = et
		goto aq
	}
	pz = int32(*(*uint16)(unsafe.Add(a, uint32(b)+605)))
	*(*uint16)(unsafe.Add(a, uint32(b)+412)) = uint16(pz)
	pA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+607)))
	*(*uint8)(unsafe.Add(a, uint32(b)+414)) = uint8(pA)
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+604)))
	gw = *(*int32)(unsafe.Add(a, uint32(b)+600))
	gx = *(*int32)(unsafe.Add(a, uint32(b)+596))
	gy = *(*int32)(unsafe.Add(a, uint32(b)+592))
	gz = *(*int32)(unsafe.Add(a, uint32(b)+588))
	gA = *(*int32)(unsafe.Add(a, uint32(b)+584))
	gB = *(*int32)(unsafe.Add(a, uint32(b)+580))
	jB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jB {
		bn = gz
		bo = eu
		bp = gA
		bq = gx
		br = gw
		bs = gv
		bt = gy
		bu = gB
		bv = es
		bw = et
		goto p
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = jC
	if jC != 0 {
		bn = gz
		bo = eu
		bp = gA
		bq = gx
		br = gw
		bs = gv
		bt = gy
		bu = gB
		bv = es
		bw = et
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	bn = gz
	bo = eu
	bp = gA
	bq = gx
	br = gw
	bs = gv
	bt = gy
	bu = gB
	bv = es
	bw = et
	goto p
cH:
	pr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+604)))
	ps = *(*int32)(unsafe.Add(a, uint32(b)+600))
	pt = *(*int32)(unsafe.Add(a, uint32(b)+596))
	pu = *(*int32)(unsafe.Add(a, uint32(b)+592))
	pv = *(*int32)(unsafe.Add(a, uint32(b)+588))
	pw = *(*int32)(unsafe.Add(a, uint32(b)+584))
	px = int32(*(*uint8)(unsafe.Add(a, uint32(b)+478)))
	*(*uint8)(unsafe.Add(a, uint32(b)+414)) = uint8(px)
	py = int32(*(*uint16)(unsafe.Add(a, uint32(b)+476)))
	*(*uint16)(unsafe.Add(a, uint32(b)+412)) = uint16(py)
	bn = pv
	bo = gj
	bp = pw
	bq = pt
	br = ps
	bs = pr
	bt = pu
	bu = bm
	bv = p
	bw = cF
	goto p
cU:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = gu
	Fn1885(m, b+480)
	a = m.M
	jx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < jx {
		goto av
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = jy
	if jy != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
av:
	jz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < jz {
		ao = cI
		ap = cG
		goto e
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = jA
	if jA != 0 {
		ao = cI
		ap = cG
		goto e
	}
	jU = cI
	jV = cG
	goto ap
cJ:
	gu = u + 72
	cI = jl
	goto B
cV:
	gu = cG
	cI = gp
	goto B
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+632)) = jq
	jr = b + 496
	js = b + 568
	jt = 72
	base.MemoryCopy(m, jr, js, jt)
	Fn979(m, bl)
	a = m.M
	cH = m.G1
	tl = *(*int64)(unsafe.Add(a, uint32(cH)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(bl)+32)) = tl
	tm = *(*int64)(unsafe.Add(a, uint32(cH)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(bl)+24)) = tm
	tn = *(*int64)(unsafe.Add(a, uint32(cH)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(bl)+16)) = tn
	to = *(*int64)(unsafe.Add(a, uint32(cH)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(bl)+8)) = to
	tp = *(*int64)(unsafe.Add(a, uint32(cH)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(bl))) = tp
	base.MemoryCopy(m, js, jr, jt)
	gq = *(*int32)(unsafe.Add(a, uint32(b)+252))
	pj = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if gq != pj {
		goto ax
	}
	er = b + 244
	pk = m.G0
	aT = pk - 16
	m.G0 = aT
	gr = 4
	ju = *(*int32)(unsafe.Add(a, uint32(er)))
	pl = *(*int32)(unsafe.Add(a, uint32(er)+4))
	jv = ju << 1
	if uint32(gr) < uint32(jv) {
		goto cW
	}
	gs = gr
cX:
	Fn259(m, aT+gr, ju, pl, gs, 8, 72)
	a = m.M
	pm = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if pm != 1 {
		goto cY
	}
	pn = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	po = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	Fn257(m, pn, po)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cL:
	eq = m.Env.Malloc(m, int32(48))
	a = m.M
	if eq == 0 {
		goto cU
	}
	tj = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(eq)+8)) = tj
	tk = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(eq))) = tk
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = 3
	jq = 1
	gp = gl
	goto aw
an:
	pi = *(*int32)(unsafe.Add(a, uint32(b)+628))
	jp = pi + eo<<4
	th = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(jp))) = th
	ti = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(jp)+8)) = ti
	jq = eo + 1
	gp = eo
	goto aw
cM:
	gn = jo
	goto cN
cO:
	ph = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	*(*int32)(unsafe.Add(a, uint32(ep))) = gn
	*(*int32)(unsafe.Add(a, uint32(ep)+4)) = ph
	m.G0 = aS + 16
	goto an
ax:
	gt = 72
	pq = *(*int32)(unsafe.Add(a, uint32(b)+248))
	base.MemoryCopy(m, pq+gq*gt, b+568, gt)
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = gq + 1
	jw = jk + -72
	if jw != 0 {
		u = u + gt
		jk = jw
		jl = gp
		goto cI
	}
	goto cV
cW:
	gs = jv
	goto cX
cY:
	pp = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	*(*int32)(unsafe.Add(a, uint32(er))) = gs
	*(*int32)(unsafe.Add(a, uint32(er)+4)) = pp
	m.G0 = aT + 16
	goto ax
ar:
	if cF == -2 {
		goto cZ
	}
	if 4294967293 < uint32(cF+-1) {
		goto q
	}
	m.Env.Free(m, p)
	a = m.M
q:
	jQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < jQ {
		goto ay
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = jR
	if jR != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ay:
	jS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < jS {
		ao = ex
		ap = ey
		goto e
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = jT
	if jT != 0 {
		ao = ex
		ap = ey
		goto e
	}
	jU = ex
	jV = ey
	goto ap
at:
	pJ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	z = pJ + ev*72
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(z))) = -1
	tx = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = tx
	jN = 1
	*(*int32)(unsafe.Add(a, uint32(z)+64)) = jN
	*(*int32)(unsafe.Add(a, uint32(z)+60)) = cJ
	*(*int32)(unsafe.Add(a, uint32(z)+56)) = 3
	ty = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = ty
	tz = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = tz
	tA = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = tA
	tB = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(z)+40)) = tB
	tC = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(z)+48)) = tC
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ev + jN
	ex = cJ
	ey = ev
	goto ar
cR:
	gF = jM
	goto cS
cT:
	pI = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	*(*int32)(unsafe.Add(a, uint32(ew))) = gF
	*(*int32)(unsafe.Add(a, uint32(ew)+4)) = pI
	m.G0 = aU + 16
	goto at
cZ:
	jO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jO {
		goto q
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = jP
	if jP != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto q
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = cV
	cW = b + 605
	cX = b + 576
	bH = b + 512
	cY = b + 628
	aq = ei
	ar = cV
f:
	Fn1998(m, b+432, b+416)
	a = m.M
	gP = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if gP == -2 {
		goto c0
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+440))
	l = *(*int32)(unsafe.Add(a, uint32(b)+436))
	if gP == -1 {
		goto c1
	}
	p2 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+469)))
	*(*uint16)(unsafe.Add(a, uint32(b)+412)) = uint16(p2)
	p3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+471)))
	*(*uint8)(unsafe.Add(a, uint32(b)+414)) = uint8(p3)
	p4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+468)))
	p5 = *(*int32)(unsafe.Add(a, uint32(b)+464))
	p6 = *(*int32)(unsafe.Add(a, uint32(b)+460))
	p7 = *(*int32)(unsafe.Add(a, uint32(b)+456))
	p8 = *(*int32)(unsafe.Add(a, uint32(b)+452))
	p9 = *(*int32)(unsafe.Add(a, uint32(b)+448))
	qa = *(*int32)(unsafe.Add(a, uint32(b)+444))
	bT = p8
	bU = gP
	bV = p9
	bW = p6
	bX = p5
	bY = p4
	bZ = p7
	b0 = qa
	b1 = v
	b2 = l
	goto j
c2:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = l
	Fn1965(m, b+568, b+472, 1, 0)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+576))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+580))
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+572))
	gT = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if gT == -1 {
		goto c3
	}
	qb = int32(*(*uint16)(unsafe.Add(a, uint32(cW))))
	*(*uint16)(unsafe.Add(a, uint32(b)+476)) = uint16(qb)
	qc = int32(*(*uint8)(unsafe.Add(a, uint32(cW)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+478)) = uint8(qc)
	if gT != 0 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = q
	ke = bI * 72
	c1 = q + ke
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = c1
	if bI == 0 {
		g3 = q
		c3 = bI
		goto C
	}
	w = q
	kf = ke
	kg = bI
c5:
	eE = *(*int32)(unsafe.Add(a, uint32(w+56)))
	if eE == -2 {
		goto c6
	}
	tD = *(*int64)(unsafe.Add(a, uint32(w+60)))
	*(*int64)(unsafe.Add(a, uint32(cY))) = tD
	qd = *(*int32)(unsafe.Add(a, uint32(w+68)))
	*(*int32)(unsafe.Add(a, uint32(cY)+8)) = qd
	tE = *(*int64)(unsafe.Add(a, uint32(w)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = tE
	tF = *(*int64)(unsafe.Add(a, uint32(w)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = tF
	tG = *(*int64)(unsafe.Add(a, uint32(w)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = tG
	tH = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = tH
	tI = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = tI
	tJ = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = tJ
	tK = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = tK
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = eE
	kh = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < kh {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = kh + 1
c7:
	Fn1312(m, b+304, l)
	a = m.M
	gU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gU {
		gV = gU
		goto az
	}
	eF = gU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eF
	if eF != 0 {
		gV = eF
		goto az
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	gV = eF
az:
	if eE == -1 {
		goto c8
	}
	eG = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if eG != eE {
		goto aA
	}
	eH = b + 624
	qe = m.G0
	aV = qe - 16
	m.G0 = aV
	gW = 4
	ki = *(*int32)(unsafe.Add(a, uint32(eH)))
	qf = *(*int32)(unsafe.Add(a, uint32(eH)+4))
	kj = ki << 1
	if uint32(gW) < uint32(kj) {
		goto c9
	}
	gX = gW
da:
	Fn259(m, aV+gW, ki, qf, gX, 8, 16)
	a = m.M
	qg = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if qg != 1 {
		goto db
	}
	qh = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	qi = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	Fn257(m, qh, qi)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c0:
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+416))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < gR {
		cZ = gR
		goto aB
	}
	eD = gR + -1
	*(*int32)(unsafe.Add(a, uint32(gQ))) = eD
	if eD != 0 {
		cZ = eD
		goto aB
	}
	m.Env.X_Py_Dealloc(m, gQ)
	a = m.M
	cZ = eD
aB:
	gS = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if gS == 0 {
		c6 = cZ
		c7 = -1
		c8 = cY
		c9 = an
		da = I
		db = J
		dc = K
		dd = cW
		de = aq
		df = ar
		goto d
	}
	kc = -1
	kd = gS << 3
	if kd+gS == -17 {
		c6 = cZ
		c7 = kc
		c8 = cY
		c9 = an
		da = I
		db = J
		dc = K
		dd = cW
		de = aq
		df = ar
		goto d
	}
	kW = cZ
	kX = kd
	kY = kc
	kZ = cY
	k0 = an
	k1 = I
	k2 = J
	k3 = K
	k4 = cW
	k5 = aq
	k6 = ar
	goto S
aC:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	aq = kP
	ar = kQ
	goto f
aD:
	qD = Fn1966(m, b+352, hc, hb)
	a = m.M
	if qD != 0 {
		eP = hb
		eQ = hc
		goto aE
	}
	kC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < kC {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = kC + 1
dc:
	kD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < kD {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = kD + 1
dd:
	Fn1312(m, b+496, l)
	a = m.M
	kE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < kE {
		goto aF
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = kF
	if kF != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aF:
	c4 = m.Env.Malloc(m, int32(48))
	a = m.M
	if c4 == 0 {
		goto c2
	}
	tU = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(c4)+8)) = tU
	tV = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(c4))) = tV
	c5 = m.G1
	tW = *(*int64)(unsafe.Add(a, uint32(c5)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(cX)+32)) = tW
	tX = *(*int64)(unsafe.Add(a, uint32(c5)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(cX)+24)) = tX
	tY = *(*int64)(unsafe.Add(a, uint32(c5)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(cX)+16)) = tY
	tZ = *(*int64)(unsafe.Add(a, uint32(c5)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(cX)+8)) = tZ
	t0 = *(*int64)(unsafe.Add(a, uint32(c5)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(cX))) = t0
	eN = *(*int32)(unsafe.Add(a, uint32(b)+252))
	qE = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if eN != qE {
		goto aG
	}
	eO = b + 244
	qF = m.G0
	aX = qF - 16
	m.G0 = aX
	hd = 4
	kG = *(*int32)(unsafe.Add(a, uint32(eO)))
	qG = *(*int32)(unsafe.Add(a, uint32(eO)+4))
	kH = kG << 1
	if uint32(hd) < uint32(kH) {
		goto de
	}
	he = hd
df:
	Fn259(m, aX+hd, kG, qG, he, 8, 72)
	a = m.M
	qH = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if qH != 1 {
		goto dg
	}
	qI = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	qJ = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	Fn257(m, qI, qJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ky = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ky {
		goto aH
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = kz
	if kz != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aH:
	kA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < kA {
		bT = bJ
		bU = bK
		bV = bL
		bW = bM
		bX = bN
		bY = bO
		bZ = bP
		b0 = bQ
		b1 = bR
		b2 = bS
		goto j
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = kB
	if kB != 0 {
		bT = bJ
		bU = bK
		bV = bL
		bW = bM
		bX = bN
		bY = bO
		bZ = bP
		b0 = bQ
		b1 = bR
		b2 = bS
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	bT = bJ
	bU = bK
	bV = bL
	bW = bM
	bX = bN
	bY = bO
	bZ = bP
	b0 = bQ
	b1 = bR
	b2 = bS
	goto j
c3:
	if c0 != -2 {
		hb = bI
		hc = q
		goto aD
	}
	Fn1263(m, b+568, q)
	a = m.M
	eK = *(*int32)(unsafe.Add(a, uint32(b)+576))
	eL = *(*int32)(unsafe.Add(a, uint32(b)+572))
	eM = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if eM == -1 {
		hb = eK
		hc = eL
		goto aD
	}
	qB = int32(*(*uint16)(unsafe.Add(a, uint32(b)+605)))
	*(*uint16)(unsafe.Add(a, uint32(b)+412)) = uint16(qB)
	qC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+607)))
	*(*uint8)(unsafe.Add(a, uint32(b)+414)) = uint8(qC)
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+604)))
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+600))
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+596))
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+592))
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+588))
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+584))
	ha = *(*int32)(unsafe.Add(a, uint32(b)+580))
	kw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < kw {
		bJ = g8
		bK = eM
		bL = g9
		bM = g6
		bN = g5
		bO = g4
		bP = g7
		bQ = ha
		bR = eK
		bS = eL
		goto r
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = kx
	if kx != 0 {
		bJ = g8
		bK = eM
		bL = g9
		bM = g6
		bN = g5
		bO = g4
		bP = g7
		bQ = ha
		bR = eK
		bS = eL
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	bJ = g8
	bK = eM
	bL = g9
	bM = g6
	bN = g5
	bO = g4
	bP = g7
	bQ = ha
	bR = eK
	bS = eL
	goto r
c4:
	qt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+604)))
	qu = *(*int32)(unsafe.Add(a, uint32(b)+600))
	qv = *(*int32)(unsafe.Add(a, uint32(b)+596))
	qw = *(*int32)(unsafe.Add(a, uint32(b)+592))
	qx = *(*int32)(unsafe.Add(a, uint32(b)+588))
	qy = *(*int32)(unsafe.Add(a, uint32(b)+584))
	qz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+478)))
	*(*uint8)(unsafe.Add(a, uint32(b)+414)) = uint8(qz)
	qA = int32(*(*uint16)(unsafe.Add(a, uint32(b)+476)))
	*(*uint16)(unsafe.Add(a, uint32(b)+412)) = uint16(qA)
	bJ = qx
	bK = gT
	bL = qy
	bM = qv
	bN = qu
	bO = qt
	bP = qw
	bQ = bI
	bR = q
	bS = c0
	goto r
dh:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = g3
	Fn1885(m, b+480)
	a = m.M
	ks = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ks {
		goto aI
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = kt
	if kt != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aI:
	ku = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ku {
		aq = c3
		ar = c1
		goto f
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = kv
	if kv != 0 {
		aq = c3
		ar = c1
		goto f
	}
	kP = c3
	kQ = c1
	goto aC
c6:
	g3 = w + 72
	c3 = kg
	goto C
di:
	g3 = c1
	c3 = gY
	goto C
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+632)) = kl
	km = b + 496
	kn = b + 568
	ko = 72
	base.MemoryCopy(m, km, kn, ko)
	Fn979(m, bH)
	a = m.M
	c2 = m.G1
	tP = *(*int64)(unsafe.Add(a, uint32(c2)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(bH)+32)) = tP
	tQ = *(*int64)(unsafe.Add(a, uint32(c2)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(bH)+24)) = tQ
	tR = *(*int64)(unsafe.Add(a, uint32(c2)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(bH)+16)) = tR
	tS = *(*int64)(unsafe.Add(a, uint32(c2)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(bH)+8)) = tS
	tT = *(*int64)(unsafe.Add(a, uint32(c2)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(bH))) = tT
	base.MemoryCopy(m, kn, km, ko)
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+252))
	ql = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if gZ != ql {
		goto aK
	}
	eJ = b + 244
	qm = m.G0
	aW = qm - 16
	m.G0 = aW
	g0 = 4
	kp = *(*int32)(unsafe.Add(a, uint32(eJ)))
	qn = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	kq = kp << 1
	if uint32(g0) < uint32(kq) {
		goto dj
	}
	g1 = g0
dk:
	Fn259(m, aW+g0, kp, qn, g1, 8, 72)
	a = m.M
	qo = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if qo != 1 {
		goto dl
	}
	qp = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	qq = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	Fn257(m, qp, qq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c8:
	eI = m.Env.Malloc(m, int32(48))
	a = m.M
	if eI == 0 {
		goto dh
	}
	tN = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(eI)+8)) = tN
	tO = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(eI))) = tO
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = 3
	kl = 1
	gY = gV
	goto aJ
aA:
	qk = *(*int32)(unsafe.Add(a, uint32(b)+628))
	kk = qk + eG<<4
	tL = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(kk))) = tL
	tM = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(kk)+8)) = tM
	kl = eG + 1
	gY = eG
	goto aJ
c9:
	gX = kj
	goto da
db:
	qj = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	*(*int32)(unsafe.Add(a, uint32(eH))) = gX
	*(*int32)(unsafe.Add(a, uint32(eH)+4)) = qj
	m.G0 = aV + 16
	goto aA
aK:
	g2 = 72
	qs = *(*int32)(unsafe.Add(a, uint32(b)+248))
	base.MemoryCopy(m, qs+gZ*g2, b+568, g2)
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = gZ + 1
	kr = kf + -72
	if kr != 0 {
		w = w + g2
		kf = kr
		kg = gY
		goto c5
	}
	goto di
dj:
	g1 = kq
	goto dk
dl:
	qr = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = g1
	*(*int32)(unsafe.Add(a, uint32(eJ)+4)) = qr
	m.G0 = aW + 16
	goto aK
aE:
	if c0 == -2 {
		goto dm
	}
	if 4294967293 < uint32(c0+-1) {
		goto s
	}
	m.Env.Free(m, q)
	a = m.M
s:
	kL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < kL {
		goto aL
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = kM
	if kM != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aL:
	kN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < kN {
		aq = eP
		ar = eQ
		goto f
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = kO
	if kO != 0 {
		aq = eP
		ar = eQ
		goto f
	}
	kP = eP
	kQ = eQ
	goto aC
aG:
	qL = *(*int32)(unsafe.Add(a, uint32(b)+248))
	A = qL + eN*72
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(A))) = -1
	t1 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = t1
	kI = 1
	*(*int32)(unsafe.Add(a, uint32(A)+64)) = kI
	*(*int32)(unsafe.Add(a, uint32(A)+60)) = c4
	*(*int32)(unsafe.Add(a, uint32(A)+56)) = 3
	t2 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = t2
	t3 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = t3
	t4 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(A)+32)) = t4
	t5 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(A)+40)) = t5
	t6 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(A)+48)) = t6
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = eN + kI
	eP = c4
	eQ = eN
	goto aE
de:
	he = kH
	goto df
dg:
	qK = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	*(*int32)(unsafe.Add(a, uint32(eO))) = he
	*(*int32)(unsafe.Add(a, uint32(eO)+4)) = qK
	m.G0 = aX + 16
	goto aG
dm:
	kJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < kJ {
		goto s
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = kK
	if kK != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto s
N:
	lQ = m.G1
	rz = m.G0
	at = rz - 32
	m.G0 = at
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = lQ + 50068
	rA = 1
	*(*uint16)(unsafe.Add(a, uint32(at)+28)) = uint16(rA)
	*(*int32)(unsafe.Add(a, uint32(at)+24)) = lQ + 495428
	*(*int32)(unsafe.Add(a, uint32(at)+20)) = at + 12
	Fn2771(m, at+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dn:
	goto N
g:
	rx = *(*int32)(unsafe.Add(a, uint32(b)+488))
	lP = *(*int32)(unsafe.Add(a, uint32(b)+480))
	ry = *(*int32)(unsafe.Add(a, uint32(lP)+8))
	if rx == ry {
		k9 = lP
		aY = dr
		e1 = ds
		e2 = dt
		goto bg
	}
	goto dn
aM:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	dr = lM
	ds = lN
	dt = lO
	goto g
do:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dp:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	lL = m.G1
	rv = m.G0
	as = rv - 32
	m.G0 = as
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = lL + 50028
	rw = 1
	*(*uint16)(unsafe.Add(a, uint32(as)+28)) = uint16(rw)
	*(*int32)(unsafe.Add(a, uint32(as)+24)) = lL + 495412
	*(*int32)(unsafe.Add(a, uint32(as)+20)) = as + 12
	Fn2771(m, as+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	q5 = int32(*(*uint16)(unsafe.Add(a, uint32(dh))))
	*(*uint16)(unsafe.Add(a, uint32(b)+472)) = uint16(q5)
	q6 = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+474)) = uint8(q6)
	if hk == 0 {
		goto dq
	}
	q7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+604)))
	q8 = *(*int32)(unsafe.Add(a, uint32(b)+600))
	q9 = *(*int32)(unsafe.Add(a, uint32(b)+596))
	ra = *(*int32)(unsafe.Add(a, uint32(b)+592))
	rb = *(*int32)(unsafe.Add(a, uint32(b)+588))
	rc = *(*int32)(unsafe.Add(a, uint32(b)+584))
	rd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+474)))
	*(*uint8)(unsafe.Add(a, uint32(b)+498)) = uint8(rd)
	re = int32(*(*uint16)(unsafe.Add(a, uint32(b)+472)))
	*(*uint16)(unsafe.Add(a, uint32(b)+496)) = uint16(re)
	b5 = rb
	b6 = hk
	b7 = rc
	b8 = q9
	b9 = q8
	ca = q7
	cb = ra
	cc = b4
	cd = s
	ce = dk
	goto w
O:
	qW = Fn1966(m, b+352, hw, hv)
	a = m.M
	if qW != 0 {
		fa = hv
		fb = hw
		goto aN
	}
	lg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < lg {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = lg + 1
dr:
	lh = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < lh {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = lh + 1
ds:
	Fn1312(m, b+496, j)
	a = m.M
	li = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < li {
		goto aO
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = lj
	if lj != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aO:
	dm = m.Env.Malloc(m, int32(48))
	a = m.M
	if dm == 0 {
		goto dp
	}
	t7 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(dm)+8)) = t7
	t8 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(dm))) = t8
	dn = m.G1
	t9 = *(*int64)(unsafe.Add(a, uint32(dn)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(di)+32)) = t9
	ua = *(*int64)(unsafe.Add(a, uint32(dn)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(di)+24)) = ua
	ub = *(*int64)(unsafe.Add(a, uint32(dn)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(di)+16)) = ub
	uc = *(*int64)(unsafe.Add(a, uint32(dn)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(di)+8)) = uc
	ud = *(*int64)(unsafe.Add(a, uint32(dn)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(di))) = ud
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	qX = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if e8 != qX {
		goto aP
	}
	e9 = b + 244
	qY = m.G0
	aZ = qY - 16
	m.G0 = aZ
	hx = 4
	lk = *(*int32)(unsafe.Add(a, uint32(e9)))
	qZ = *(*int32)(unsafe.Add(a, uint32(e9)+4))
	ll = lk << 1
	if uint32(hx) < uint32(ll) {
		goto dt
	}
	hy = hx
du:
	Fn259(m, aZ+hx, lk, qZ, hy, 8, 72)
	a = m.M
	q0 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if q0 != 1 {
		goto dv
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	q2 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	Fn257(m, q1, q2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	hs = *(*int32)(unsafe.Add(a, uint32(b)+480))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	if 1073741823 < ht {
		dl = ht
		goto aQ
	}
	e7 = ht + -1
	*(*int32)(unsafe.Add(a, uint32(hs))) = e7
	if e7 != 0 {
		dl = e7
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, hs)
	a = m.M
	dl = e7
aQ:
	hu = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if hu == 0 {
		du = dl
		dv = -1
		dw = dj
		dx = aY
		dy = I
		dz = J
		dA = K
		dB = dh
		dC = e1
		dD = e2
		goto i
	}
	le = -1
	lf = hu << 3
	if lf+hu == -17 {
		du = dl
		dv = le
		dw = dj
		dx = aY
		dy = I
		dz = J
		dA = K
		dB = dh
		dC = e1
		dD = e2
		goto i
	}
	lY = dl
	lZ = lf
	l4 = le
	l5 = dj
	l6 = aY
	l7 = I
	l8 = J
	l9 = K
	ma = dh
	mb = e1
	mc = e2
	goto bm
aN:
	if dk == -2 {
		goto dw
	}
	if dk < 1 {
		goto t
	}
	m.Env.Free(m, s)
	a = m.M
t:
	lp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < lp {
		goto aR
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = lq
	if lq != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aR:
	lr = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < lr {
		dr = e3
		ds = fa
		dt = fb
		goto g
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ls
	if ls != 0 {
		dr = e3
		ds = fa
		dt = fb
		goto g
	}
	lM = e3
	lN = fa
	lO = fb
	goto aM
aP:
	q4 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	B = q4 + e8*72
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(B))) = -1
	ue = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = ue
	lm = 1
	*(*int32)(unsafe.Add(a, uint32(B)+64)) = lm
	*(*int32)(unsafe.Add(a, uint32(B)+60)) = dm
	*(*int32)(unsafe.Add(a, uint32(B)+56)) = 3
	uf = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = uf
	ug = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = ug
	uh = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = uh
	ui = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(B)+40)) = ui
	uj = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(B)+48)) = uj
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = e8 + lm
	fa = dm
	fb = e8
	goto aN
dt:
	hy = ll
	goto du
dv:
	q3 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	*(*int32)(unsafe.Add(a, uint32(e9))) = hy
	*(*int32)(unsafe.Add(a, uint32(e9)+4)) = q3
	m.G0 = aZ + 16
	goto aP
dw:
	ln = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ln {
		goto t
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = lo
	if lo != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto t
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = dk
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = s
	lt = b4 * 72
	do = s + lt
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = do
	if b4 == 0 {
		hI = s
		dq = b4
		goto D
	}
	x = s
	lu = lt
	lv = b4
dx:
	fc = *(*int32)(unsafe.Add(a, uint32(x+56)))
	if fc == -2 {
		goto dy
	}
	uk = *(*int64)(unsafe.Add(a, uint32(x+60)))
	*(*int64)(unsafe.Add(a, uint32(dj))) = uk
	rf = *(*int32)(unsafe.Add(a, uint32(x+68)))
	*(*int32)(unsafe.Add(a, uint32(dj)+8)) = rf
	ul = *(*int64)(unsafe.Add(a, uint32(x)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ul
	um = *(*int64)(unsafe.Add(a, uint32(x)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = um
	un = *(*int64)(unsafe.Add(a, uint32(x)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = un
	uo = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = uo
	up = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = up
	uq = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = uq
	ur = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ur
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = fc
	lw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < lw {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = lw + 1
dz:
	Fn1312(m, b+432, j)
	a = m.M
	hz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hz {
		hA = hz
		goto aS
	}
	fd = hz + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fd
	if fd != 0 {
		hA = fd
		goto aS
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	hA = fd
aS:
	if fc == -1 {
		goto dA
	}
	fe = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if fe != fc {
		goto aT
	}
	ff = b + 624
	rg = m.G0
	a0 = rg - 16
	m.G0 = a0
	hB = 4
	lx = *(*int32)(unsafe.Add(a, uint32(ff)))
	rh = *(*int32)(unsafe.Add(a, uint32(ff)+4))
	ly = lx << 1
	if uint32(hB) < uint32(ly) {
		goto dB
	}
	hC = hB
dC:
	Fn259(m, a0+hB, lx, rh, hC, 8, 16)
	a = m.M
	ri = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if ri != 1 {
		goto dD
	}
	rj = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	rk = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	Fn257(m, rj, rk)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = hI
	Fn1885(m, b+304)
	a = m.M
	lH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < lH {
		goto aU
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = lI
	if lI != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aU:
	lJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < lJ {
		dr = aY
		ds = dq
		dt = do
		goto g
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = lK
	if lK == 0 {
		lM = aY
		lN = dq
		lO = do
		goto aM
	}
	dr = aY
	ds = dq
	dt = do
	goto g
dy:
	hI = x + 72
	dq = lv
	goto D
dE:
	hI = do
	dq = hD
	goto D
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+632)) = lA
	lB = b + 496
	lC = b + 568
	lD = 72
	base.MemoryCopy(m, lB, lC, lD)
	Fn979(m, b3)
	a = m.M
	dp = m.G1
	uw = *(*int64)(unsafe.Add(a, uint32(dp)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b3)+32)) = uw
	ux = *(*int64)(unsafe.Add(a, uint32(dp)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b3)+24)) = ux
	uy = *(*int64)(unsafe.Add(a, uint32(dp)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b3)+16)) = uy
	uz = *(*int64)(unsafe.Add(a, uint32(dp)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b3)+8)) = uz
	uA = *(*int64)(unsafe.Add(a, uint32(dp)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b3))) = uA
	base.MemoryCopy(m, lC, lB, lD)
	hE = *(*int32)(unsafe.Add(a, uint32(b)+252))
	rn = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if hE != rn {
		goto aW
	}
	fh = b + 244
	ro = m.G0
	a1 = ro - 16
	m.G0 = a1
	hF = 4
	lE = *(*int32)(unsafe.Add(a, uint32(fh)))
	rp = *(*int32)(unsafe.Add(a, uint32(fh)+4))
	lF = lE << 1
	if uint32(hF) < uint32(lF) {
		goto dF
	}
	hG = hF
dG:
	Fn259(m, a1+hF, lE, rp, hG, 8, 72)
	a = m.M
	rq = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if rq != 1 {
		goto dH
	}
	rr = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	rs = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	Fn257(m, rr, rs)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dA:
	fg = m.Env.Malloc(m, int32(48))
	a = m.M
	if fg == 0 {
		goto do
	}
	uu = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(fg)+8)) = uu
	uv = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(fg))) = uv
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = fg
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = 3
	lA = 1
	hD = hA
	goto aV
aT:
	rm = *(*int32)(unsafe.Add(a, uint32(b)+628))
	lz = rm + fe<<4
	us = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(lz))) = us
	ut = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(lz)+8)) = ut
	lA = fe + 1
	hD = fe
	goto aV
dB:
	hC = ly
	goto dC
dD:
	rl = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	*(*int32)(unsafe.Add(a, uint32(ff))) = hC
	*(*int32)(unsafe.Add(a, uint32(ff)+4)) = rl
	m.G0 = a0 + 16
	goto aT
aW:
	hH = 72
	ru = *(*int32)(unsafe.Add(a, uint32(b)+248))
	base.MemoryCopy(m, ru+hE*hH, b+568, hH)
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = hE + 1
	lG = lu + -72
	if lG != 0 {
		x = x + hH
		lu = lG
		lv = hD
		goto dx
	}
	goto dE
dF:
	hG = lF
	goto dG
dH:
	rt = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	*(*int32)(unsafe.Add(a, uint32(fh))) = hG
	*(*int32)(unsafe.Add(a, uint32(fh)+4)) = rt
	m.G0 = a1 + 16
	goto aW
bc:
	mg = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < mg {
		goto u
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = mh
	if mh != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
	goto u
G:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(mx)
	goto H
a3:
	if mu&255 != 0 {
		goto H
	}
	mx = 0
	goto G
a4:
	r0 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if r0 != 2 {
		goto dI
	}
	r1 = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(r1)
dI:
	r2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn1996(m, l0, dP, r2, hT)
	a = m.M
	N = b
	goto a
}
func Fn1914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ds, lS, lT, lU, lV, lW, lX, lY, lZ, dt, f3, du, f4, l4, l5, l6 int64
	var l7, l8, f5, f6, dv, f7, f8, l9, ma, mb, mc, md, me, mf, mg, dw int64
	var f9, dx, ga, mh, mi, mj, mk, ml, gb, gc, dy, gd, ge, gf, gg, dz int64
	var gh, mm, mn, mo, mp, mq, mr, ms, mt, gi, mu, mv, mw, mx, gj, gk int64
	var gl, dA, gm, my, mz, mA, mB, mC, mD, mE, mF, gn, aq, mG, mH, mI int64
	var gp, gq, mJ, gr, mK, mL, mM, mN, mO, mP, mQ, mR, mS, mT, mU, mV int64
	var mW, mX, mY, mZ, m0, m1, m2, m3, m4, m5, m6, m7, m8, m9, na, nb int64
	var nc, nd, ne, nf, ng, nh, ni, dB, nj, nk, dC, nl, nm, nn, no, np int64
	var nq, nr, ns, nt, nu, bw, G, dD, nv, nw, gs, gt, nx, ny, nz, nA int64
	var nB, nC, nD, nE, nF, nG, gu, nH, nI, nJ, nK, nL, nM, nN, nO, nP int64
	var nQ, nR, nS, nT, nU, nV, nW, nX, nY, nZ, n0, n1, n2, n3, n4, n5 int64
	var n6, n7, n8, n9, oa, ob, dE, oc, od, dF, oe, of, og, oh, oi, oj int64
	var ok, ol, om, on, bx, H, cc, by, ar, oo, op, oq, or, os, ot, ou int64
	var ov, ow, gv, ox, oy, gw, gx, oz, oA, oB, oC, oD, oE, oF, oG, oH int64
	var oI, gy, oJ, oK, oL, oM, oN, oO, oP, oQ, oR, oS, oT, oU, oV, oW int64
	var oX, oY, oZ, o0, o1, o2, o3, o4, o5, o6, o7, o8, o9, pa, pb, pc int64
	var pd, dG, pe, pf, dH, pg, ph, pi, pj, pk, pl, pm, pn, po, pp, bz int64
	var I, cd, bA, as, pq, pr, ce, bB, J, ps, pt int64
	var pu, b, pv, gz, gA, gB, dI, pw, px, py, pz, pA, gC, at, pB, gD int32
	var cf, pC, pD, pE, pF, pG, cg, gE, pH, gF, i, pI, pJ, pK, pL, pM int32
	var bC, pN, pO, pP, pQ, dJ, pR, pS, pT, dK, pU, pV, pW, pX, pY, gG int32
	var dL, gH, pZ, p0, p1, gI, ch, bD, v, gJ, gK, bE, gL, gM, gN, dM int32
	var p2, p3, p4, p5, p6, gO, br, p7, gP, ci, p8, p9, qa, qb, qc, cj int32
	var gQ, qd, gR, j, qe, qf, w, gS, gT, bF, qg, dN, qh, qi, qj, qk int32
	var ql, gU, dO, gV, qm, dP, qn, K, gW, gX, qo, dQ, qp, L, gY, gZ int32
	var qq, dR, qr, dS, qs, N, g0, g1, qt, dT, g2, qu, g3, qv, ck, cl int32
	var bG, qw, qx, dU, dV, qy, qz, g4, bs, qA, dW, dX, bt, dY, bu, dZ int32
	var g5, d0, d1, qB, d2, g6, g7, k, d3, d4, g8, g9, d5, au, ha, aT int32
	var x, y, aj, O, d6, qC, l, c, qD, qE, hb, hc, cm, qF, hd, he int32
	var cn, d7, hf, d8, co, z, cp, qG, bH, hg, qH, qI, d9, cq, qJ, aU int32
	var ea, hh, qK, hi, eb, qL, qM, qN, qO, qP, ec, bI, hj, hk, hl, hm int32
	var hn, ed, qQ, aV, ee, ho, qR, hp, ef, qS, qT, qU, qV, qW, hq, cr int32
	var hr, qX, cs, qY, aW, eg, hs, qZ, ht, eh, q0, q1, q2, q3, hu, ei int32
	var ct, hv, bJ, hw, q4, ej, hx, hy, ek, q5, q6, q7, q8, q9, hz, ra int32
	var cu, cv, hA, rb, el, P, hB, hC, rc, rd, re, rf, rg, rh, ri, em int32
	var hD, hE, rj, en, eo, ep, eq, er, ak, s, bv, es, f, al, hF, hG int32
	var rk, rl, hH, hI, hJ, hK, hL, hM, cw, hN, et, eu, hO, hP, hQ, hR int32
	var cx, bK, rm, rn, ro, rp, rq, ev, cy, rr, cz, hS, rs, ew, Q, hT int32
	var hU, av, hV, hW, hX, hY, aX, ex, hZ, rt, bL, ru, cA, rv, aY, ey int32
	var h0, ez, h1, rw, h2, eA, eB, rx, ry, rz, rA, rB, rC, eC, eD, h3 int32
	var eE, eF, h4, h5, h6, h7, h8, h9, eG, rD, aZ, eH, ia, rE, ib, eI int32
	var rF, rG, rH, rI, rJ, ic, cB, id, cC, ie, ig, ih, ii, ij, eJ, cD int32
	var rK, bM, bN, rL, rM, ik, il, a0, a1, a2, a3, a4, rN, rO, im, in int32
	var aw, ax, ay, az, aA, io, ip, iq, ir, R, S, T, is, it, iu, iv int32
	var iw, ix, iy, iz, iA, rP, rQ, iB, iC, eK, rR, n, eL, cE, iD, iE int32
	var eM, aB, a5, A, B, U, rS, d, eN, o, rT, rU, rV, rW, rX, rY int32
	var iF, iG, cF, rZ, iH, iI, cG, eO, iJ, cH, C, cI, r0, bO, iK, r1 int32
	var r2, eP, cJ, r3, a6, eQ, iL, r4, iM, eR, r5, r6, r7, r8, r9, eS int32
	var bP, iN, iO, iP, iQ, iR, eT, sa, a7, eU, iS, sb, iT, eV, sc, sd int32
	var se, sf, sg, iU, cK, iV, sh, cL, si, a8, eW, iW, sj, iX, eX, sk int32
	var sl, sm, sn, so, cM, iY, bQ, iZ, sp, eY, i0, i1, eZ, sq, sr, ss int32
	var st, su, i2, sv, cN, cO, i3, sw, e0, V, i4, i5, sx, sy, sz, sA int32
	var sB, sC, sD, e1, i6, i7, sE, e2, e3, e4, e5, am, t, g, e6, i8 int32
	var an, i9, ja, sF, sG, jb, jc, jd, je, jf, jg, cP, jh, e7, e8, ji int32
	var jj, jk, jl, cQ, bR, sH, sI, sJ, sK, sL, e9, cR, sM, cS, jm, sN int32
	var fa, W, jn, jo, aC, jp, jq, jr, js, a9, fb, jt, sO, bS, sP, cT int32
	var sQ, ba, fc, ju, fd, jv, sR, jw, fe, ff, sS, sT, sU, sV, sW, sX int32
	var fg, fh, jx, fi, fj, jy, jz, jA, jB, jC, jD, fk, sY, bb, fl, jE int32
	var sZ, jF, fm, s0, s1, s2, s3, s4, jG, cU, jH, cV, jI, jJ, jK, jL int32
	var jM, jN, cW, s5, bT, bU, s6, s7, jO, jP, bc, bd, be, bf, s8, s9 int32
	var jQ, jR, aD, aE, aF, aG, jS, jT, jU, jV, X, Y, Z, jW, jX, jY int32
	var jZ, j0, j1, j2, j3, ta, cX, cY, cZ, bV, bW, bX, j4, j5, aH, aI int32
	var aJ, tb, tc, fn, c0, j6, td, te, tf, tg, c1, j7, th, j8, p, ti int32
	var j9, fo, tj, tk, tl, ka, kb, kc, kd, tm, tn, fp, ke, kf, c2, kg int32
	var kh, to, q, fq, bY, ki, kj, kk, fr, aK, bg, D, E, aa, tp, e int32
	var fs, r, tq, tr, ts, tt, tu, tv, kl, km, c3, tw, kn, ko, c4, ft int32
	var kp, c5, F, c6, tx, bZ, kq, ty, tz, fu, c7, tA, bh, fv, kr, tB int32
	var ks, fw, tC, tD, tE, tF, tG, fx, b0, kt, ku, kv, kw, kx, fy, tH int32
	var bi, fz, ky, tI, kz, fA, tJ, tK, tL, tM, tN, kA, c8, kB, tO, c9 int32
	var tP, bj, fB, kC, tQ, kD, fC, tR, tS, tT, tU, tV, da, kE, b1, kF int32
	var tW, fD, kG, kH, fE, tX, tY, tZ, t0, t1, kI, t2, db, dc, kJ, t3 int32
	var fF, ab, kK, kL, t4, t5, t6, t7, t8, t9, ua, fG, kM, kN, ub, fH int32
	var fI, fJ, fK, ao, u, h, fL, kO, ap, kP, kQ, uc, ud, kR, kS, kT int32
	var kU, kV, kW, dd, kX, fM, fN, kY, kZ, k0, k1, de, b2, ue, uf, ug int32
	var uh, ui, fO, df, uj, dg, k2, uk, fP, ac, k3, k4, aL, k5, k6, k7 int32
	var k8, bk, fQ, k9, ul, b3, um, dh, un, bl, fR, la, fS, lb, uo, lc int32
	var fT, fU, up, uq, ur, us, ut, uu, fV, fW, ld, fX, fY, le, lf, lg int32
	var lh, li, lj, fZ, uv, bm, f0, lk, uw, ll, f1, ux, uy, uz, uA, uB int32
	var lm, di, ln, dj, lo, lp, lq, lr, ls, lt, dk, uC, b4, b5, uD, uE int32
	var lu, lv, bn, bo, bp, bq, uF, uG, lw, lx, aM, aN, aO, aP, ly, lz int32
	var lA, lB, ad, ae, af, lC, lD, lE, lF, lG, lH, lI, lJ, uH, dl, dm int32
	var dn, b6, b7, b8, lK, lL, aQ, aR, aS, uI, do, dp, dq, b9, ca, cb int32
	var lM, lN, ag, ah, ai, uJ, uK, f2, lO, lP, dr, lQ, lR int32
	ds = 0
	pu = m.G0
	b = pu - 720
	m.G0 = b
	pv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+36)))
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if gz == 2 {
		goto a8
	}
	gA = gz
a9:
	if gA&1 != 0 {
		goto ba
	}
	gB = 11
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = gB
	dI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = dI + 42012
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gB
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dI + 43621
	pw = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = b + 384
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b + 719
	if pw != 2 {
		goto bb
	}
	px = m.G1
	gC = px + 604400
bc:
	at = *(*int32)(unsafe.Add(a, uint32(l2)))
	pB = *(*int32)(unsafe.Add(a, uint32(gC)))
	gD = m.Env.PyObject_IsInstance(m, at, pB)
	a = m.M
	if -1 < gD {
		goto bd
	}
	cf = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if cf == 0 {
		goto be
	}
	pC = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	pE = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[21])))
	if pE == 2 {
		goto bf
	}
	Fn187(m, b+719)
	a = m.M
bf:
	pF = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[22])))
	if pD == pG {
		goto bg
	}
	cg = b + 608
	gE = 0
	pH = m.G0
	gF = 48
	i = pH - gF
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = cf
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(gE)
	*(*uint8)(unsafe.Add(a, uint32(i)+36)) = uint8(gE)
	pI = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+47)) = uint8(pI)
	Fn3039(m, i+36, i+47)
	a = m.M
	lS = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(cg)+24)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(cg)+16)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(cg)+8)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(cg))) = lV
	m.G0 = i + gF
	lW = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = lZ
bh:
	dt = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+446)) = dt
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+270)) = f3
	du = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+278)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+286)) = dt
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+294)) = f4
	*(*int64)(unsafe.Add(a, uint32(b)+628)) = f4
	*(*int64)(unsafe.Add(a, uint32(b)+620)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+612)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+604)) = f3
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = 1
	pJ = *(*int32)(unsafe.Add(a, uint32(b)+632))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = pJ
	l4 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+556)) = l4
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+548)) = l5
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+540)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+532)) = l7
	aq = du
g:
	dT = b + 528 | 4
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if g2 != -1 {
		goto bi
	}
	qu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+544)))
	cl = dT
	bG = qu
	gq = aq
bj:
	qw = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = qw
	mJ = *(*int64)(unsafe.Add(a, uint32(cl)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = mJ
	qx = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch qx {
	default:
		dV = bG
	case 1:
		goto bk
	case 2:
		dU = bG
		goto H
	}
I:
	qy = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = qy
	gr = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = gr
	qz = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	g4 = 8
	bs = qz + g4
	qA = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	dW = qA + g4
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+37)))
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch base.I32_wrap_i64(gr) {
	default:
	case 1:
		goto bl
	case 2:
		goto bm
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(g5)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741824 <= d1 {
		d2 = d0
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = d1 + 1
	qB = *(*int32)(unsafe.Add(a, uint32(g5)))
	d2 = qB
bn:
	g6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d2
	g7 = *(*int32)(unsafe.Add(a, uint32(d2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g7
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g7
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == g6 {
		goto bo
	}
	d3 = b + 508
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 34359738368
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+37)))
	Fn2035(m, b+200, g8, b+56)
	a = m.M
	mK = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = mR
	g9 = b + 484
	d5 = b + 356
	au = b + 656
	ha = 8
	aT = d1
	x = ha
	y = d4
	aj = ha
	O = d4
o:
	Fn2036(m, b+328, b+264)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if d6 == -2 {
		goto bp
	}
	qC = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(qC)
	l = *(*int32)(unsafe.Add(a, uint32(b)+344))
	c = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if d6 == -1 {
		goto bq
	}
	mS = *(*int64)(unsafe.Add(a, uint32(b)+348))
	qD = *(*int32)(unsafe.Add(a, uint32(d5)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qD
	mT = *(*int64)(unsafe.Add(a, uint32(d5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(d5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = mU
	do = d6
	dp = c
	ce = mS
	dq = l
w:
	Fn2037(m, b+264)
	a = m.M
	b9 = do
	ca = dp
	bB = ce
	cb = dq
J:
	Fn1266(m, b+152)
	a = m.M
	lM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < lM {
		ag = b9
		ah = ca
		J = bB
		ai = cb
		goto b
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = lN
	if lN != 0 {
		ag = b9
		ah = ca
		J = bB
		ai = cb
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	ag = b9
	ah = ca
	J = bB
	ai = cb
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(l0))) = ag
	ps = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ps
	pt = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = pt
	uJ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = uJ
	uK = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(uK) < 2 {
		goto a
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	lO = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < lO {
		goto K
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(f2))) = lP
	if lP != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f2)
	a = m.M
K:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if dr == 0 {
		goto a
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < lQ {
		goto a
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = lR
	if lR != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
a:
	m.G0 = b + 720
	return
r:
	cl = b + 528 | 4
	bG = ck
	gq = ds
	goto bj
br:
	mC = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = mF
	dS = m.G1
	qs = m.G0
	N = qs - 32
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(N))) = dS + 475794
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = dS + 492608
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = b + 424
	g0 = m.G2
	gn = 32
	g1 = 8
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = base.I64_extend_i32_u(g0+28)<<(uint(gn)%64) | base.I64_extend_i32_u(N+g1)
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = base.I64_extend_i32_u(g0+g1)<<(uint(gn)%64) | base.I64_extend_i32_u(N)
	qt = m.G1
	Fn217(m, qt+3518, N+16, dS+514844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	Fn193(m, ci)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	gk = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gl
	dA = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dA
	gm = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gm
	*(*int64)(unsafe.Add(a, uint32(b)+628)) = gk
	*(*int64)(unsafe.Add(a, uint32(b)+620)) = gl
	*(*int64)(unsafe.Add(a, uint32(b)+612)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+604)) = gm
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = 1
	qr = *(*int32)(unsafe.Add(a, uint32(b)+632))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = qr
	my = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+556)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+548)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+540)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+532)) = mB
	aq = dA
	goto g
bv:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	dR = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+544)) = uint8(dR)
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = dR
	ck = dR
	goto r
bx:
	mu = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = mx
	dQ = m.G1
	qp = m.G0
	L = qp - 32
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(L))) = dQ + 475794
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = dQ + 492608
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = b + 424
	gY = m.G2
	gj = 32
	gZ = 8
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = base.I64_extend_i32_u(gY+28)<<(uint(gj)%64) | base.I64_extend_i32_u(L+gZ)
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = base.I64_extend_i32_u(gY+gZ)<<(uint(gj)%64) | base.I64_extend_i32_u(L)
	qq = m.G1
	Fn217(m, qq+3518, L+16, dQ+514844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
by:
	mq = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = mt
	dP = m.G1
	qn = m.G0
	K = qn - 32
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(K))) = dP + 475794
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = dP + 492608
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = b + 424
	gW = m.G2
	gi = 32
	gX = 8
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = base.I64_extend_i32_u(gW+28)<<(uint(gi)%64) | base.I64_extend_i32_u(K+gX)
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = base.I64_extend_i32_u(gW+gX)<<(uint(gi)%64) | base.I64_extend_i32_u(K)
	qo = m.G1
	Fn217(m, qo+3518, K+16, dP+514844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	Fn193(m, cf)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	gf = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gg
	dz = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dz
	gh = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gh
	*(*int64)(unsafe.Add(a, uint32(b)+628)) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+620)) = gg
	*(*int64)(unsafe.Add(a, uint32(b)+612)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+604)) = gh
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = 1
	qm = *(*int32)(unsafe.Add(a, uint32(b)+632))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = qm
	mm = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+556)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+548)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+540)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+532)) = mp
	aq = dz
	goto g
ba:
	gN = 11
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = gN
	dM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = dM + 42012
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gN
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dM + 43621
	p2 = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = b + 384
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b + 719
	if p2 != 2 {
		goto bA
	}
	p3 = m.G1
	gO = p3 + 604400
bB:
	br = *(*int32)(unsafe.Add(a, uint32(l2)))
	p7 = *(*int32)(unsafe.Add(a, uint32(gO)))
	gP = m.Env.PyObject_IsInstance(m, br, p7)
	a = m.M
	if -1 < gP {
		goto bC
	}
	ci = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if ci == 0 {
		goto bD
	}
	p8 = m.G1
	p9 = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	qa = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[21])))
	if qa == 2 {
		goto bE
	}
	Fn187(m, b+719)
	a = m.M
bE:
	qb = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[22])))
	if p9 == qc {
		goto bt
	}
	cj = b + 608
	gQ = 0
	qd = m.G0
	gR = 48
	j = qd - gR
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = ci
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(gQ)
	*(*uint8)(unsafe.Add(a, uint32(j)+36)) = uint8(gQ)
	qe = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+47)) = uint8(qe)
	Fn3039(m, j+36, j+47)
	a = m.M
	l9 = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(cj)+24)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(cj)+16)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(cj)+8)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(cj))) = mc
	m.G0 = j + gR
	md = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = mg
bF:
	dw = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+446)) = dw
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+270)) = f9
	dx = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+278)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+286)) = dw
	ga = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+294)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+628)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+620)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+612)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+604)) = f9
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = 1
	qf = *(*int32)(unsafe.Add(a, uint32(b)+632))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = qf
	mh = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+556)) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+548)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+540)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+532)) = mk
	aq = dx
	goto g
a8:
	gA = pv
	goto a9
bb:
	py = m.G1
	Fn446(m, b+600, py+604396, b+200)
	a = m.M
	pz = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if pz != 0 {
		goto bz
	}
	pA = *(*int32)(unsafe.Add(a, uint32(b)+604))
	gC = pA
	goto bc
bd:
	if gD == 1 {
		goto bG
	}
	pK = *(*int32)(unsafe.Add(a, uint32(at)+4))
	pL = m.G14
	if pK == pL {
		goto bw
	}
	pM = m.G14
	bC = *(*int32)(unsafe.Add(a, uint32(pM)))
	if 1073741824 <= bC {
		goto x
	}
	pN = m.G14
	*(*int32)(unsafe.Add(a, uint32(pN))) = bC + 1
	if bC == 1073741823 {
		goto x
	}
	pO = m.G14
	*(*int32)(unsafe.Add(a, uint32(pO))) = bC
	if bC != 0 {
		goto x
	}
	pP = m.G14
	m.Env.X_Py_Dealloc(m, pP)
	a = m.M
x:
	pQ = Fn445(m, at)
	a = m.M
	if pQ != 0 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 15
	dJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dJ + 202308
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dJ + 59405
	pR = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = b + 264
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = b + 200
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = b + 719
	if pR != 2 {
		goto bI
	}
	pS = m.G1
	gI = pS + 604712
bJ:
	ch = *(*int32)(unsafe.Add(a, uint32(gI)))
	bD = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741824 <= bD {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = bD + 1
	if bD == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = bD
	if bD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
y:
	v = m.Env.Malloc(m, int32(72))
	a = m.M
	if v == 0 {
		goto bv
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gJ {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = gJ + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = at
	gK = -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gK
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = l8
	bE = m.G1
	f5 = *(*int64)(unsafe.Add(a, uint32(bE)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(bE)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = f6
	dv = *(*int64)(unsafe.Add(a, uint32(bE)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = dv
	f7 = *(*int64)(unsafe.Add(a, uint32(bE)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(bE)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(v)+48)) = f8
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = f8
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = f7
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = f5
	*(*int32)(unsafe.Add(a, uint32(v)+56)) = gK
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = v
	aq = dv
	goto g
be:
	Fn189(m, b+200)
	a = m.M
	goto bh
bL:
	gM = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+544)) = uint8(gM)
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = 1
	ck = gM
	goto r
bH:
	gL = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+544)) = uint8(gL)
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = 1
	ck = gL
	goto r
bI:
	pZ = m.G1
	Fn446(m, b+600, pZ+604708, b+424)
	a = m.M
	p0 = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if p0 != 0 {
		goto bx
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(b)+604))
	gI = p1
	goto bJ
bG:
	pT = Fn445(m, at)
	a = m.M
	if pT != 0 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 15
	dK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dK + 202308
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dK + 59405
	pU = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = b + 264
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = b + 200
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = b + 719
	if pU != 2 {
		goto bM
	}
	pV = m.G1
	gG = pV + 604712
bN:
	dL = *(*int32)(unsafe.Add(a, uint32(gG)))
	gH = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < gH {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = gH + 1
bO:
	Fn1982(m, b+528, at, dL)
	a = m.M
	aq = ds
	goto g
bM:
	pW = m.G1
	Fn446(m, b+600, pW+604708, b+424)
	a = m.M
	pX = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if pX != 0 {
		goto by
	}
	pY = *(*int32)(unsafe.Add(a, uint32(b)+604))
	gG = pY
	goto bN
bA:
	p4 = m.G1
	Fn446(m, b+600, p4+604396, b+200)
	a = m.M
	p5 = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if p5 != 0 {
		goto bu
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(b)+604))
	gO = p6
	goto bB
bC:
	if gP == 1 {
		goto bP
	}
	w = m.Env.Malloc(m, int32(72))
	a = m.M
	if w == 0 {
		goto bs
	}
	gS = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gS {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = gS + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = br
	gT = -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gT
	ml = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = ml
	bF = m.G1
	gb = *(*int64)(unsafe.Add(a, uint32(bF)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(bF)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = gc
	dy = *(*int64)(unsafe.Add(a, uint32(bF)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = dy
	gd = *(*int64)(unsafe.Add(a, uint32(bF)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(bF)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(w)+48)) = ge
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ge
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = gb
	*(*int32)(unsafe.Add(a, uint32(w)+56)) = gT
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = w
	aq = dy
	goto g
bD:
	Fn189(m, b+200)
	a = m.M
	goto bF
bP:
	qg = Fn445(m, br)
	a = m.M
	if qg != 0 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 15
	dN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dN + 202308
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dN + 59405
	qh = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = b + 264
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = b + 200
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = b + 719
	if qh != 2 {
		goto bS
	}
	qi = m.G1
	gU = qi + 604712
bT:
	dO = *(*int32)(unsafe.Add(a, uint32(gU)))
	gV = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < gV {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = gV + 1
bU:
	Fn1982(m, b+528, br, dO)
	a = m.M
	aq = ds
	goto g
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = 1
	ck = 2
	goto r
bS:
	qj = m.G1
	Fn446(m, b+600, qj+604708, b+424)
	a = m.M
	qk = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if qk != 0 {
		goto br
	}
	ql = *(*int32)(unsafe.Add(a, uint32(b)+604))
	gU = ql
	goto bT
bi:
	mG = *(*int64)(unsafe.Add(a, uint32(b)+545))
	*(*int64)(unsafe.Add(a, uint32(l0)+17)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(b)+553))
	*(*int64)(unsafe.Add(a, uint32(l0)+25)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = mI
	g3 = *(*int32)(unsafe.Add(a, uint32(dT)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g3
	gp = *(*int64)(unsafe.Add(a, uint32(dT)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gp
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+544)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g3
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = gp
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(qv)
	*(*int32)(unsafe.Add(a, uint32(l0))) = g2
	goto a
H:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(dU)
	dV = dU
	goto I
bk:
	if bG&255 != 0 {
		dV = bG
		goto I
	}
	dU = 0
	goto H
c:
	pq = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = pq
	pr = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = pr
	uI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = uI
	ag = aQ
	ah = aR
	J = as
	ai = aS
	goto b
z:
	Fn1266(m, b+116)
	a = m.M
	lK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < lK {
		aQ = b6
		aR = b7
		as = bA
		aS = b8
		goto c
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = lL
	if lL != 0 {
		aQ = b6
		aR = b7
		as = bA
		aS = b8
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	aQ = b6
	aR = b7
	as = bA
	aS = b8
	goto c
s:
	Fn2037(m, b+264)
	a = m.M
	b6 = dl
	b7 = dm
	bA = cd
	b8 = dn
	goto z
bV:
	Fn193(m, c0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	to = *(*int32)(unsafe.Add(a, uint32(fn)+8))
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		goto bX
	}
	fq = b + 92
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = 34359738368
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+37)))
	kj = 8
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = b + kj
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = to
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = fn
	Fn1973(m, b+200, b+600)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+260)) = uint8(ki)
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bY
	gw = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gx
	oz = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = oz
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gw
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gx
	oA = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = oA
	oB = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = oE
	kk = b + 484
	fr = b + 284
	aK = b + 656
	bg = dV
	D = kj
	E = bY
	aa = bY
p:
	Fn1973(m, b+600, b+304)
	a = m.M
	oF = *(*int64)(unsafe.Add(a, uint32(fr)+8))
	oG = *(*int64)(unsafe.Add(a, uint32(fr)))
	oH = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = oH
	tp = *(*int32)(unsafe.Add(a, uint32(fr)+16))
	oI = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = oI
	gy = *(*int64)(unsafe.Add(a, uint32(b)+276))
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = oJ
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = oG
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = oF
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = tp
	e = *(*int32)(unsafe.Add(a, uint32(b)+268))
	fs = *(*int32)(unsafe.Add(a, uint32(b)+264))
	oK = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = oK
	r = *(*int32)(unsafe.Add(a, uint32(b)+272))
	oL = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = oL
	if fs == -2 {
		goto bY
	}
	tq = *(*int32)(unsafe.Add(a, uint32(b)+544))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = tq
	oM = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = oM
	oN = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = oN
	tr = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(tr)
	ts = *(*int32)(unsafe.Add(a, uint32(b)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = ts + 1
	if fs == -1 {
		goto bZ
	}
	tt = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = tt
	oO = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = oO
	oP = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = oP
	dl = fs
	dm = e
	cd = gy
	dn = r
	goto s
L:
	tm = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = tm
	ox = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = oy
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ka
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = kb
	*(*int32)(unsafe.Add(a, uint32(l0))) = kc
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = gv<<32 | base.I64_extend_i32_u(kd)
	tn = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(tn) < 2 {
		goto a
	}
	fp = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ke = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < ke {
		goto M
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = kf
	if kf != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
M:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c2 == 0 {
		goto a
	}
	kg = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < kg {
		goto a
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = kh
	if kh != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
	goto a
bm:
	tc = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fn = m.Env.PyObject_Dir(m, tc)
	a = m.M
	if fn != 0 {
		goto bW
	}
	c0 = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if c0 == 0 {
		goto b0
	}
	j6 = m.G1
	td = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	te = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[21])))
	if te == 2 {
		goto b1
	}
	Fn187(m, b+719)
	a = m.M
b1:
	tf = m.G1
	tg = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[22])))
	if td == tg {
		goto bV
	}
	c1 = b + 680
	j7 = 0
	th = m.G0
	j8 = 48
	p = th - j8
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = c0
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+8)) = uint8(j7)
	*(*uint8)(unsafe.Add(a, uint32(p)+36)) = uint8(j7)
	ti = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+47)) = uint8(ti)
	Fn3039(m, p+36, p+47)
	a = m.M
	oq = *(*int64)(unsafe.Add(a, uint32(p)+32))
	*(*int64)(unsafe.Add(a, uint32(c1)+24)) = oq
	or = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(c1)+16)) = or
	os = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(c1)+8)) = os
	ot = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(c1))) = ot
	m.G0 = p + j8
	j9 = j6
b2:
	fo = b + 692
	ou = *(*int64)(unsafe.Add(a, uint32(fo)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ou
	ov = *(*int64)(unsafe.Add(a, uint32(fo)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ov
	tj = *(*int32)(unsafe.Add(a, uint32(fo)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tj
	ow = int64(*(*uint32)(unsafe.Add(a, uint32(b)+688)))
	tk = *(*int32)(unsafe.Add(a, uint32(b)+684))
	tl = *(*int32)(unsafe.Add(a, uint32(b)+680))
	ka = tl
	kb = j9
	kc = 1
	kd = tk
	gv = ow
	goto L
bl:
	rQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn1970(m, b+600, rQ)
	a = m.M
	dD = *(*int64)(unsafe.Add(a, uint32(b)+612))
	iB = *(*int32)(unsafe.Add(a, uint32(b)+608))
	iC = *(*int32)(unsafe.Add(a, uint32(b)+604))
	eK = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if eK == -1 {
		goto b3
	}
	rR = *(*int32)(unsafe.Add(a, uint32(b)+636))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rR
	nv = *(*int64)(unsafe.Add(a, uint32(b)+628))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(b)+620))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = nw
	ka = iB
	kb = iC
	kc = eK
	kd = base.I32_wrap_i64(dD)
	gv = int64(uint64(dD) >> 32)
	goto L
bo:
	rP = m.G1
	Fn167(m, rP+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aT = iw
	x = ix
	y = iy
	aj = iz
	O = iA
	goto o
d:
	is = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < is {
		goto O
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = it
	if it != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
O:
	iu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iu {
		do = R
		dp = S
		ce = G
		dq = T
		goto w
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iv
	if iv != 0 {
		do = R
		dp = S
		ce = G
		dq = T
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	do = R
	dp = S
	ce = G
	dq = T
	goto w
i:
	io = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < io {
		goto P
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ip
	if ip != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
P:
	iq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iq {
		aT = aw
		x = ax
		y = ay
		aj = az
		O = aA
		goto o
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ir
	if ir != 0 {
		aT = aw
		x = ax
		y = ay
		aj = az
		O = aA
		goto o
	}
	iw = aw
	ix = ax
	iy = ay
	iz = az
	iA = aA
	goto N
Q:
	switch aX {
	case 0:
		goto b4
	default:
	case 2:
		goto b5
	}
	nt = *(*int64)(unsafe.Add(a, uint32(b)+444))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(b)+452))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = nu
	rK = *(*int32)(unsafe.Add(a, uint32(b)+460))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rK
	bw = *(*int64)(unsafe.Add(a, uint32(b)+436))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+432))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+428))
	if f == 0 {
		R = aX
		S = bN
		G = bw
		T = bM
		goto d
	}
	rL = m.G1
	rM = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[2])))
	if 0 < rM {
		goto b6
	}
	Fn224(m, f)
	a = m.M
	R = aX
	S = bN
	G = bw
	T = bM
	goto d
R:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+428))
	if f == 0 {
		goto b7
	}
	Fn544(m, b+600, k, f, bK)
	a = m.M
	rm = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if rm == 0 {
		goto b8
	}
	nl = *(*int64)(unsafe.Add(a, uint32(b)+620))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(b)+628))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = nm
	rn = *(*int32)(unsafe.Add(a, uint32(b)+636))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rn
	nn = *(*int64)(unsafe.Add(a, uint32(b)+612))
	ro = *(*int32)(unsafe.Add(a, uint32(b)+608))
	R = 1
	S = al
	G = nn
	T = ro
	goto d
b9:
	Fn1889(m, b+424, bs, b+116, l3)
	a = m.M
	hQ = 0
	hR = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if hR != -1 {
		aX = hR
		ex = hQ
		goto Q
	}
	cx = hQ
	goto R
S:
	et = *(*int32)(unsafe.Add(a, uint32(b)+152))
	dC = base.I64_extend_i32_u(hN)
	eu = 0
	hO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hO {
		ag = eu
		ah = et
		J = dC
		ai = cw
		goto b
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hP
	if hP != 0 {
		ag = eu
		ah = et
		J = dC
		ai = cw
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	ag = eu
	ah = et
	J = dC
	ai = cw
	goto b
T:
	al = qE & 1
	if al != 0 {
		goto ca
	}
	hF = 0
cb:
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(hF)
	if dX&1 != 0 {
		goto cc
	}
	Fn1889(m, b+424, bs, b+116, l3)
	a = m.M
	hG = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if hG == -1 {
		cx = es
		goto R
	}
	aX = hG
	ex = es
	goto Q
A:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = er
	Fn1885(m, b+128)
	a = m.M
	ak = en
	s = eo
	bv = ep
	es = eq
	f = 0
	goto T
cd:
	en = d7
	eo = hf
	ep = d8
	eq = co
	er = z + 72
	goto A
U:
	hD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hD {
		goto V
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hE
	if hE != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	if cu != 0 {
		goto ce
	}
	rj = *(*int32)(unsafe.Add(a, uint32(d3)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rj
	nj = *(*int64)(unsafe.Add(a, uint32(d3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(d3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = nk
	Fn1266(m, b+152)
	a = m.M
	ag = 1
	ah = cu
	J = dB
	ai = em
	goto b
W:
	ni = *(*int64)(unsafe.Add(a, uint32(b)+500))
	ri = *(*int32)(unsafe.Add(a, uint32(b)+496))
	dB = ni
	em = ri
	goto U
cf:
	ne = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = nh
	goto W
cg:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	Fn194(m, 1, 11)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	Fn194(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	Fn1259(m, b+384)
	a = m.M
	aw = aT
	ax = x
	ay = y
	az = aj
	aA = O
	goto i
cm:
	nb = *(*int64)(unsafe.Add(a, uint32(b)+404))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(b)+412))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = nc
	rf = *(*int32)(unsafe.Add(a, uint32(b)+420))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rf
	nd = *(*int64)(unsafe.Add(a, uint32(b)+396))
	rg = *(*int32)(unsafe.Add(a, uint32(b)+392))
	rh = *(*int32)(unsafe.Add(a, uint32(b)+388))
	R = hb
	S = rh
	G = nd
	T = rg
	goto d
bp:
	Fn2037(m, b+264)
	a = m.M
	if y != 0 {
		cw = x
		hN = y
		goto S
	}
	if dZ == 0 {
		hx = aT
		goto cn
	}
	ej = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(ej) < uint32(bu) {
		goto co
	}
	hx = ej
cn:
	hy = 11
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = hy
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = hy
	ek = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ek + 43621
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = ek + 42012
	q5 = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = b + 424
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = b + 264
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = b + 719
	if q5 != 2 {
		goto cp
	}
	q6 = m.G1
	hz = q6 + 604400
cq:
	ra = *(*int32)(unsafe.Add(a, uint32(hz)))
	cu = m.Env.PyObject_CallOneArg(m, ra, k)
	a = m.M
	if cu == 0 {
		goto cr
	}
	dB = gq
	em = x
	goto U
bq:
	qE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+332)))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	Fn1889(m, b+384, dW, b+380, l3)
	a = m.M
	hb = *(*int32)(unsafe.Add(a, uint32(b)+384))
	switch hb + 1 {
	case 0:
	case 1:
		goto cs
	default:
		goto cm
	case 3:
		goto cl
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	ak = x
	s = y
	bv = aj
	es = O
	f = q4
	goto T
cs:
	hc = *(*int32)(unsafe.Add(a, uint32(b)+396))
	cm = *(*int32)(unsafe.Add(a, uint32(b)+392))
	qF = *(*int32)(unsafe.Add(a, uint32(b)+388))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = qF
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cm
	hd = hc * 72
	he = cm + hd
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = he
	if hc == 0 {
		en = x
		eo = y
		ep = aj
		eq = O
		er = cm
		goto A
	}
	cn = 0
	d7 = x
	hf = y
	d8 = aj
	co = O
ct:
	z = cm + cn
	cp = *(*int32)(unsafe.Add(a, uint32(z+56)))
	if cp == -2 {
		goto cd
	}
	mV = *(*int64)(unsafe.Add(a, uint32(z+60)))
	*(*int64)(unsafe.Add(a, uint32(g9))) = mV
	qG = *(*int32)(unsafe.Add(a, uint32(z+68)))
	*(*int32)(unsafe.Add(a, uint32(g9)+8)) = qG
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = cp
	mW = *(*int64)(unsafe.Add(a, uint32(z)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(z)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(z)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = m2
	bH = m.Env.Malloc(m, int32(5))
	a = m.M
	if bH == 0 {
		goto ck
	}
	hg = m.G1
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(hg)+uint32(_consts[29]))))
	*(*uint8)(unsafe.Add(a, uint32(bH)+4)) = uint8(qH)
	qI = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(bH))) = qI
	if cp == -1 {
		goto cu
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if d9 != cp {
		goto X
	}
	cq = b + 480
	qJ = m.G0
	aU = qJ - 16
	m.G0 = aU
	ea = 4
	hh = *(*int32)(unsafe.Add(a, uint32(cq)))
	qK = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	hi = hh << 1
	if uint32(ea) < uint32(hi) {
		goto cv
	}
	eb = ea
cw:
	Fn259(m, aU+ea, hh, qK, eb, 8, 16)
	a = m.M
	qL = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if qL != 1 {
		goto cx
	}
	qM = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	qN = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	Fn257(m, qM, qN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	en = ei
	eo = bJ
	ep = ct
	eq = bJ
	er = he
	goto A
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = hj
	base.MemoryCopy(m, b+600, b+424, int32(72))
	hk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hk {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hk + 1
cz:
	Fn1312(m, b+528, c)
	a = m.M
	hl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hl {
		goto Z
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hm
	if hm != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	hn = *(*int32)(unsafe.Add(a, uint32(b)+656))
	if hn == -1 {
		goto cA
	}
	ed = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if ed != hn {
		goto aa
	}
	qQ = m.G0
	aV = qQ - 16
	m.G0 = aV
	ee = 4
	ho = *(*int32)(unsafe.Add(a, uint32(au)))
	qR = *(*int32)(unsafe.Add(a, uint32(au)+4))
	hp = ho << 1
	if uint32(ee) < uint32(hp) {
		goto cB
	}
	ef = ee
cC:
	Fn259(m, aV+ee, ho, qR, ef, 8, 16)
	a = m.M
	qS = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if qS != 1 {
		goto cD
	}
	qT = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	qU = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	Fn257(m, qT, qU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	bI = m.Env.Malloc(m, int32(48))
	a = m.M
	if bI == 0 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = bH
	*(*int64)(unsafe.Add(a, uint32(bI))) = 21474836480
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = 3
	hj = 1
	goto Y
X:
	qP = *(*int32)(unsafe.Add(a, uint32(b)+484))
	ec = qP + d9<<4
	*(*int32)(unsafe.Add(a, uint32(ec)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(ec)+8)) = bH
	*(*int64)(unsafe.Add(a, uint32(ec))) = 21474836480
	hj = d9 + 1
	goto Y
cv:
	eb = hi
	goto cw
cx:
	qO = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	*(*int32)(unsafe.Add(a, uint32(cq))) = eb
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = qO
	m.G0 = aU + 16
	goto X
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = hr
	base.MemoryCopy(m, b+528, b+600, int32(72))
	qX = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if co != qX {
		ei = d7
		ct = d8
		goto ac
	}
	cs = b + 152
	qY = m.G0
	aW = qY - 16
	m.G0 = aW
	eg = 4
	hs = *(*int32)(unsafe.Add(a, uint32(cs)))
	qZ = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	ht = hs << 1
	if uint32(eg) < uint32(ht) {
		goto cE
	}
	eh = eg
cF:
	Fn259(m, aW+eg, hs, qZ, eh, 8, 72)
	a = m.M
	q0 = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if q0 != 1 {
		goto cG
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	q2 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	Fn257(m, q1, q2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cA:
	cr = m.Env.Malloc(m, int32(48))
	a = m.M
	if cr == 0 {
		goto ci
	}
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(cr)+8)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(cr))) = m6
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = 3
	hr = 1
	goto ab
aa:
	qW = *(*int32)(unsafe.Add(a, uint32(b)+660))
	hq = qW + ed<<4
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(hq))) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(hq)+8)) = m4
	hr = ed + 1
	goto ab
cB:
	ef = hp
	goto cC
cD:
	qV = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	*(*int32)(unsafe.Add(a, uint32(au))) = ef
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = qV
	m.G0 = aV + 16
	goto aa
ac:
	hv = 72
	base.MemoryCopy(m, ct+O*72+cn, b+528, hv)
	bJ = co + 1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bJ
	hw = cn + hv
	if hd != hw {
		cn = hw
		d7 = ei
		hf = bJ
		d8 = ct
		co = bJ
		goto ct
	}
	goto cy
cH:
	hu = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ei = hu
	ct = hu
	goto ac
cE:
	eh = ht
	goto cF
cG:
	q3 = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	*(*int32)(unsafe.Add(a, uint32(cs))) = eh
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = q3
	m.G0 = aW + 16
	goto cH
cI:
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+620))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+628))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = m9
	rd = *(*int32)(unsafe.Add(a, uint32(b)+636))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rd
	na = *(*int64)(unsafe.Add(a, uint32(b)+612))
	re = *(*int32)(unsafe.Add(a, uint32(b)+608))
	b9 = 1
	ca = hx
	bB = na
	cb = re
	goto J
cr:
	Fn286(m, b+600)
	a = m.M
	rc = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if rc != 0 {
		goto cf
	}
	Fn189(m, b+496)
	a = m.M
	goto W
co:
	cv = m.Env.Malloc(m, int32(11))
	a = m.M
	if cv == 0 {
		goto ch
	}
	hA = m.G1
	rb = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(cv)+7)) = rb
	m7 = *(*int64)(unsafe.Add(a, uint32(hA)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(cv))) = m7
	el = *(*int32)(unsafe.Add(a, uint32(l2)))
	P = m.Env.Malloc(m, int32(72))
	a = m.M
	if P == 0 {
		goto cg
	}
	hB = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < hB {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(el))) = hB + 1
cJ:
	hC = -1
	*(*int32)(unsafe.Add(a, uint32(P)+56)) = hC
	*(*int32)(unsafe.Add(a, uint32(P)+40)) = ej
	*(*int32)(unsafe.Add(a, uint32(P)+36)) = bu
	*(*int64)(unsafe.Add(a, uint32(P)+28)) = 11
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = cv
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = 49392123929
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = el
	*(*int32)(unsafe.Add(a, uint32(P))) = hC
	b9 = 0
	ca = 1
	bB = 1
	cb = P
	goto J
cp:
	q7 = m.G1
	Fn446(m, b+600, q7+604396, b+528)
	a = m.M
	q8 = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if q8 != 0 {
		goto cI
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(b)+604))
	hz = q9
	goto cq
ce:
	Fn1266(m, b+152)
	a = m.M
	ag = -1
	ah = cu
	J = dB
	ai = em
	goto b
ca:
	hF = g8
	goto cb
cc:
	if s == 0 {
		goto b9
	}
	if f == 0 {
		goto t
	}
	rk = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[2])))
	if 0 < rl {
		goto cK
	}
	Fn224(m, f)
	a = m.M
t:
	hJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hJ {
		goto ad
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hK
	if hK != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ad:
	hL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hL {
		goto ae
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hM
	if hM != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ae:
	Fn2037(m, b+264)
	a = m.M
	cw = ak
	hN = s
	goto S
cK:
	hH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hH {
		goto t
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hI
	if hI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto t
j:
	hV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hV {
		goto af
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hW
	if hW != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
af:
	hX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hX {
		aT = av
		x = ak
		y = s
		aj = bv
		O = cx
		goto o
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hY
	if hY != 0 {
		aT = av
		x = ak
		y = s
		aj = bv
		O = cx
		goto o
	}
	iw = av
	ix = ak
	iy = s
	iz = bv
	iA = cx
	goto N
b8:
	if dY == 0 {
		av = al
		goto j
	}
	rr = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(rr) <= uint32(bt) {
		av = al
		goto j
	}
	cz = m.Env.Malloc(m, int32(11))
	a = m.M
	if cz == 0 {
		goto cL
	}
	hS = m.G1
	rs = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(cz)+7)) = rs
	no = *(*int64)(unsafe.Add(a, uint32(hS)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(cz))) = no
	ew = *(*int32)(unsafe.Add(a, uint32(l2)))
	Q = m.Env.Malloc(m, int32(72))
	a = m.M
	if Q == 0 {
		goto cM
	}
	hT = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < hT {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(ew))) = hT + 1
cN:
	hU = -1
	*(*int32)(unsafe.Add(a, uint32(Q)+56)) = hU
	*(*int32)(unsafe.Add(a, uint32(Q)+44)) = bt
	*(*int64)(unsafe.Add(a, uint32(Q)+36)) = 11
	*(*int32)(unsafe.Add(a, uint32(Q)+32)) = cz
	*(*int32)(unsafe.Add(a, uint32(Q)+28)) = 11
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = 2147483674
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = ew
	*(*int32)(unsafe.Add(a, uint32(Q))) = hU
	R = 0
	S = 1
	G = 1
	T = Q
	goto d
b7:
	rp = m.G1
	rq = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[2])))
	if !(0 < rq) {
		Fn224(m, bK)
		a = m.M
		av = al
		goto j
	}
	ev = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ev {
		av = ev
		goto j
	}
	cy = ev + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = cy
	if cy != 0 {
		av = cy
		goto j
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	av = cy
	goto j
cM:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cL:
	Fn194(m, 1, 11)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	if f == 0 {
		aw = a0
		ax = a1
		ay = a2
		az = a3
		aA = a4
		goto i
	}
	rN = m.G1
	rO = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[2])))
	if 0 < rO {
		goto cO
	}
	Fn224(m, f)
	a = m.M
	aw = a0
	ax = a1
	ay = a2
	az = a3
	aA = a4
	goto i
b5:
	Fn1259(m, b+424)
	a = m.M
	a0 = al
	a1 = ak
	a2 = s
	a3 = bv
	a4 = ex
	goto B
cP:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	if al != 0 {
		goto cQ
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+432))
	rt = *(*int32)(unsafe.Add(a, uint32(b)+428))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+436))
	ru = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if uint32(bL) <= uint32(ru-s) {
		goto cR
	}
	cA = b + 152
	rv = m.G0
	aY = rv - 16
	m.G0 = aY
	ey = bL + s
	if uint32(bL) <= uint32(ey) {
		goto cS
	}
	h0 = 0
	Fn257(m, h0, h0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cQ:
	Fn1266(m, b+424|4)
	a = m.M
	a0 = al
	a1 = ak
	a2 = s
	a3 = bv
	a4 = ex
	goto B
ag:
	if rt == 0 {
		goto cT
	}
	m.Env.Free(m, hZ)
	a = m.M
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cD
	a0 = ij
	a1 = eJ
	a2 = cD
	a3 = eJ
	a4 = cD
	goto B
ah:
	h3 = 72
	eE = eC + eD*h3
	eF = hZ
	h4 = bL * h3
	h5 = eD
cU:
	base.MemoryCopy(m, b+600, eF, int32(72))
	h6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h6 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h6 + 1
cV:
	Fn1312(m, b+528, c)
	a = m.M
	h7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h7 {
		goto ai
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h8
	if h8 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ai:
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+656))
	if h9 == -1 {
		goto cW
	}
	eG = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if eG != h9 {
		goto aj
	}
	rD = m.G0
	aZ = rD - 16
	m.G0 = aZ
	eH = 4
	ia = *(*int32)(unsafe.Add(a, uint32(au)))
	rE = *(*int32)(unsafe.Add(a, uint32(au)+4))
	ib = ia << 1
	if uint32(eH) < uint32(ib) {
		goto cX
	}
	eI = eH
cY:
	Fn259(m, aZ+eH, ia, rE, eI, 8, 16)
	a = m.M
	rF = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if rF != 1 {
		goto cZ
	}
	rG = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	rH = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	Fn257(m, rG, rH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cR:
	if bL == 0 {
		ij = al
		eJ = ak
		cD = s
		goto ag
	}
	eC = ak
	eD = s
	goto ah
c0:
	rB = *(*int32)(unsafe.Add(a, uint32(b)+156))
	rC = *(*int32)(unsafe.Add(a, uint32(b)+160))
	eC = rB
	eD = rC
	goto ah
cS:
	ez = 4
	h1 = *(*int32)(unsafe.Add(a, uint32(cA)))
	rw = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	h2 = h1 << 1
	if uint32(ey) < uint32(h2) {
		goto c1
	}
	eA = ey
c2:
	if uint32(eA) < uint32(ez) {
		goto c3
	}
	eB = eA
c4:
	Fn259(m, aY+ez, h1, rw, eB, 8, 72)
	a = m.M
	rx = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if rx != 1 {
		goto c5
	}
	ry = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	rz = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	Fn257(m, ry, rz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c1:
	eA = h2
	goto c2
c3:
	eB = ez
	goto c4
c5:
	rA = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	*(*int32)(unsafe.Add(a, uint32(cA))) = eB
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = rA
	m.G0 = aY + 16
	goto c0
c6:
	ij = ie
	eJ = eC
	cD = ih
	goto ag
ak:
	cC = 72
	ie = eF + cC
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = id
	ig = b + 528
	base.MemoryCopy(m, ig, b+600, cC)
	base.MemoryCopy(m, eE, ig, cC)
	ih = h5 + 1
	ii = h4 + -72
	if ii != 0 {
		eE = eE + cC
		eF = ie
		h4 = ii
		h5 = ih
		goto cU
	}
	goto c6
cW:
	cB = m.Env.Malloc(m, int32(48))
	a = m.M
	if cB == 0 {
		goto cP
	}
	nr = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(cB)+8)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(cB))) = ns
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = 3
	id = 1
	goto ak
aj:
	rJ = *(*int32)(unsafe.Add(a, uint32(b)+660))
	ic = rJ + eG<<4
	np = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(ic))) = np
	nq = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(ic)+8)) = nq
	id = eG + 1
	goto ak
cX:
	eI = ib
	goto cY
cZ:
	rI = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	*(*int32)(unsafe.Add(a, uint32(au))) = eI
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = rI
	m.G0 = aZ + 16
	goto aj
b6:
	ik = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ik {
		R = aX
		S = bN
		G = bw
		T = bM
		goto d
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = il
	if il != 0 {
		R = aX
		S = bN
		G = bw
		T = bM
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	R = aX
	S = bN
	G = bw
	T = bM
	goto d
cO:
	im = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < im {
		aw = a0
		ax = a1
		ay = a2
		az = a3
		aA = a4
		goto i
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = in
	if in != 0 {
		aw = a0
		ax = a1
		ay = a2
		az = a3
		aA = a4
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aw = a0
	ax = a1
	ay = a2
	az = a3
	aA = a4
	goto i
b3:
	n = m.Env.PyDict_New(m)
	a = m.M
	if n == 0 {
		goto c7
	}
	eL = b + 180
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = 34359738368
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+37)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = iB
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = iC
	Fn1998(m, b+200, b+600)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+260)) = uint8(iD)
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cE
	gs = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gt
	nx = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = nx
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gs
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gt
	ny = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = nA
	nB = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = nC
	iE = b + 484
	eM = b + 284
	aB = b + 656
	a5 = eK
	A = 8
	B = cE
	U = cE
q:
	Fn1998(m, b+600, b+304)
	a = m.M
	nD = *(*int64)(unsafe.Add(a, uint32(eM)+8))
	nE = *(*int64)(unsafe.Add(a, uint32(eM)))
	nF = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = nF
	rS = *(*int32)(unsafe.Add(a, uint32(eM)+16))
	nG = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = nG
	gu = *(*int64)(unsafe.Add(a, uint32(b)+276))
	nH = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = nH
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = nE
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = nD
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = rS
	d = *(*int32)(unsafe.Add(a, uint32(b)+268))
	eN = *(*int32)(unsafe.Add(a, uint32(b)+264))
	nI = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = nI
	o = *(*int32)(unsafe.Add(a, uint32(b)+272))
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = nJ
	if eN == -2 {
		goto c8
	}
	rT = *(*int32)(unsafe.Add(a, uint32(b)+544))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = rT
	nK = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = nK
	nL = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = nL
	rU = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(rU)
	rV = *(*int32)(unsafe.Add(a, uint32(b)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = rV + 1
	if eN == -1 {
		goto c9
	}
	rW = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = rW
	nM = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = nN
	cX = eN
	cY = d
	cc = gu
	cZ = o
C:
	Fn2037(m, b+264)
	a = m.M
	bV = cX
	bW = cY
	by = cc
	bX = cZ
al:
	Fn1266(m, b+116)
	a = m.M
	j4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < j4 {
		aH = bV
		aI = bW
		ar = by
		aJ = bX
		goto h
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = j5
	if j5 != 0 {
		aH = bV
		aI = bW
		ar = by
		aJ = bX
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	aH = bV
	aI = bW
	ar = by
	aJ = bX
h:
	oo = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = oo
	op = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = op
	tb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tb
	ag = aH
	ah = aI
	J = ar
	ai = aJ
	goto b
c7:
	ta = m.G1
	Fn167(m, ta+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	a5 = j0
	A = j1
	B = j2
	U = j3
	goto q
e:
	jW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jW {
		goto an
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jX
	if jX != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
an:
	jY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jY {
		cX = X
		cY = Y
		cc = H
		cZ = Z
		goto C
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jZ
	if jZ != 0 {
		cX = X
		cY = Y
		cc = H
		cZ = Z
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	cX = X
	cY = Y
	cc = H
	cZ = Z
	goto C
k:
	jS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jS {
		goto ao
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jT
	if jT != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ao:
	jU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jU {
		a5 = aD
		A = aE
		B = aF
		U = aG
		goto q
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jV
	if jV != 0 {
		a5 = aD
		A = aE
		B = aF
		U = aG
		goto q
	}
	j0 = aD
	j1 = aE
	j2 = aF
	j3 = aG
	goto am
ap:
	switch a9 {
	case 0:
		goto da
	default:
	case 2:
		goto db
	}
	om = *(*int64)(unsafe.Add(a, uint32(b)+444))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = om
	on = *(*int64)(unsafe.Add(a, uint32(b)+452))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = on
	s5 = *(*int32)(unsafe.Add(a, uint32(b)+460))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s5
	bx = *(*int64)(unsafe.Add(a, uint32(b)+436))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+432))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+428))
	if g == 0 {
		X = a9
		Y = bU
		H = bx
		Z = bT
		goto e
	}
	s6 = m.G1
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[2])))
	if 0 < s7 {
		goto dc
	}
	Fn224(m, g)
	a = m.M
	X = a9
	Y = bU
	H = bx
	Z = bT
	goto e
aq:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+428))
	if g == 0 {
		goto dd
	}
	Fn544(m, b+600, n, g, bR)
	a = m.M
	sH = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if sH == 0 {
		goto de
	}
	oe = *(*int64)(unsafe.Add(a, uint32(b)+620))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = oe
	of = *(*int64)(unsafe.Add(a, uint32(b)+628))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = of
	sI = *(*int32)(unsafe.Add(a, uint32(b)+636))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = sI
	og = *(*int64)(unsafe.Add(a, uint32(b)+612))
	sJ = *(*int32)(unsafe.Add(a, uint32(b)+608))
	X = 1
	Y = an
	H = og
	Z = sJ
	goto e
df:
	Fn1889(m, b+424, bs, b+380, l3)
	a = m.M
	jk = 0
	jl = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if jl != -1 {
		a9 = jl
		fb = jk
		goto ap
	}
	cQ = jk
	goto aq
ar:
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	dF = base.I64_extend_i32_u(jh)
	e8 = 0
	ji = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ji {
		aH = e8
		aI = e7
		ar = dF
		aJ = cP
		goto h
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jj
	if jj != 0 {
		aH = e8
		aI = e7
		ar = dF
		aJ = cP
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	aH = e8
	aI = e7
	ar = dF
	aJ = cP
	goto h
as:
	i8 = 0
	an = base.B2i32(rX != i8) & base.B2i32(rY == -2)
	if an != 0 {
		goto dg
	}
	i9 = i8
dh:
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(i9)
	if dX&1 != 0 {
		goto di
	}
	Fn1889(m, b+424, bs, b+380, l3)
	a = m.M
	ja = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if ja == -1 {
		cQ = e6
		goto aq
	}
	a9 = ja
	fb = e6
	goto ap
D:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e5
	Fn1885(m, b+152)
	a = m.M
	am = e2
	t = e3
	g = 0
	e6 = e4
	goto as
dj:
	e2 = eO
	e3 = iJ
	e4 = cH
	e5 = C + 72
	goto D
at:
	i6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < i6 {
		goto au
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = i7
	if i7 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
au:
	if cN != 0 {
		goto dk
	}
	sE = *(*int32)(unsafe.Add(a, uint32(eL)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = sE
	oc = *(*int64)(unsafe.Add(a, uint32(eL)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = oc
	od = *(*int64)(unsafe.Add(a, uint32(eL)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = od
	Fn1266(m, b+116)
	a = m.M
	aH = 1
	aI = cN
	ar = dE
	aJ = e1
	goto h
av:
	ob = *(*int64)(unsafe.Add(a, uint32(b)+172))
	sD = *(*int32)(unsafe.Add(a, uint32(b)+168))
	dE = ob
	e1 = sD
	goto at
dl:
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n8
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = oa
	goto av
dm:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dn:
	Fn194(m, 1, 11)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
do:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dp:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dq:
	Fn194(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dr:
	Fn1259(m, b+384)
	a = m.M
	aD = a5
	aE = A
	aF = B
	aG = U
	goto k
ds:
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+404))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+412))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n5
	sA = *(*int32)(unsafe.Add(a, uint32(b)+420))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = sA
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+396))
	sB = *(*int32)(unsafe.Add(a, uint32(b)+392))
	sC = *(*int32)(unsafe.Add(a, uint32(b)+388))
	X = iF
	Y = sC
	H = n6
	Z = sB
	goto e
c8:
	Fn2037(m, b+264)
	a = m.M
	if B != 0 {
		cP = A
		jh = B
		goto ar
	}
	if dZ == 0 {
		i0 = a5
		goto dt
	}
	eY = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(eY) < uint32(bu) {
		goto du
	}
	i0 = eY
dt:
	i1 = 11
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = i1
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = i1
	eZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = eZ + 43621
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = eZ + 42012
	sq = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = b + 424
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = b + 264
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = b + 719
	if sq != 2 {
		goto dv
	}
	sr = m.G1
	i2 = sr + 604400
dw:
	sv = *(*int32)(unsafe.Add(a, uint32(i2)))
	cN = m.Env.PyObject_CallOneArg(m, sv, n)
	a = m.M
	if cN == 0 {
		goto dx
	}
	dE = gu
	e1 = A
	goto at
c9:
	rX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+324)))
	rY = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = o
	Fn1889(m, b+384, dW, b+148, l3)
	a = m.M
	iF = *(*int32)(unsafe.Add(a, uint32(b)+384))
	switch iF + 1 {
	case 0:
	case 1:
		goto dy
	default:
		goto ds
	case 3:
		goto dr
	}
	sp = *(*int32)(unsafe.Add(a, uint32(b)+388))
	am = A
	t = B
	g = sp
	e6 = U
	goto as
dy:
	iG = *(*int32)(unsafe.Add(a, uint32(b)+396))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+392))
	rZ = *(*int32)(unsafe.Add(a, uint32(b)+388))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = rZ
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cF
	iH = iG * 72
	iI = cF + iH
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = iI
	if iG == 0 {
		e2 = A
		e3 = B
		e4 = U
		e5 = cF
		goto D
	}
	cG = 0
	eO = A
	iJ = B
	cH = U
dz:
	C = cF + cG
	cI = *(*int32)(unsafe.Add(a, uint32(C+56)))
	if cI == -2 {
		goto dj
	}
	nO = *(*int64)(unsafe.Add(a, uint32(C+60)))
	*(*int64)(unsafe.Add(a, uint32(iE))) = nO
	r0 = *(*int32)(unsafe.Add(a, uint32(C+68)))
	*(*int32)(unsafe.Add(a, uint32(iE)+8)) = r0
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = cI
	nP = *(*int64)(unsafe.Add(a, uint32(C)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(C)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = nQ
	nR = *(*int64)(unsafe.Add(a, uint32(C)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(C)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = nS
	nT = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = nV
	bO = m.Env.Malloc(m, int32(5))
	a = m.M
	if bO == 0 {
		goto dq
	}
	iK = m.G1
	r1 = int32(*(*uint8)(unsafe.Add(a, uint32(iK)+uint32(_consts[29]))))
	*(*uint8)(unsafe.Add(a, uint32(bO)+4)) = uint8(r1)
	r2 = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(bO))) = r2
	if cI == -1 {
		goto dA
	}
	eP = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if eP != cI {
		goto aw
	}
	cJ = b + 480
	r3 = m.G0
	a6 = r3 - 16
	m.G0 = a6
	eQ = 4
	iL = *(*int32)(unsafe.Add(a, uint32(cJ)))
	r4 = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	iM = iL << 1
	if uint32(eQ) < uint32(iM) {
		goto dB
	}
	eR = eQ
dC:
	Fn259(m, a6+eQ, iL, r4, eR, 8, 16)
	a = m.M
	r5 = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	if r5 != 1 {
		goto dD
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	r7 = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	Fn257(m, r6, r7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dE:
	e2 = cM
	e3 = bQ
	e4 = bQ
	e5 = iI
	goto D
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = iN
	base.MemoryCopy(m, b+600, b+424, int32(72))
	iO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iO {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = iO + 1
dF:
	Fn1312(m, b+528, d)
	a = m.M
	iP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iP {
		goto ay
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = iQ
	if iQ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ay:
	iR = *(*int32)(unsafe.Add(a, uint32(b)+656))
	if iR == -1 {
		goto dG
	}
	eT = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if eT != iR {
		goto az
	}
	sa = m.G0
	a7 = sa - 16
	m.G0 = a7
	eU = 4
	iS = *(*int32)(unsafe.Add(a, uint32(aB)))
	sb = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	iT = iS << 1
	if uint32(eU) < uint32(iT) {
		goto dH
	}
	eV = eU
dI:
	Fn259(m, a7+eU, iS, sb, eV, 8, 16)
	a = m.M
	sc = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if sc != 1 {
		goto dJ
	}
	sd = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	se = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	Fn257(m, sd, se)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dA:
	bP = m.Env.Malloc(m, int32(48))
	a = m.M
	if bP == 0 {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(bP)+8)) = bO
	*(*int64)(unsafe.Add(a, uint32(bP))) = 21474836480
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = 3
	iN = 1
	goto ax
aw:
	r9 = *(*int32)(unsafe.Add(a, uint32(b)+484))
	eS = r9 + eP<<4
	*(*int32)(unsafe.Add(a, uint32(eS)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(eS)+8)) = bO
	*(*int64)(unsafe.Add(a, uint32(eS))) = 21474836480
	iN = eP + 1
	goto ax
dB:
	eR = iM
	goto dC
dD:
	r8 = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = eR
	*(*int32)(unsafe.Add(a, uint32(cJ)+4)) = r8
	m.G0 = a6 + 16
	goto aw
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = iV
	base.MemoryCopy(m, b+528, b+600, int32(72))
	sh = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cH != sh {
		cM = eO
		goto aB
	}
	cL = b + 116
	si = m.G0
	a8 = si - 16
	m.G0 = a8
	eW = 4
	iW = *(*int32)(unsafe.Add(a, uint32(cL)))
	sj = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	iX = iW << 1
	if uint32(eW) < uint32(iX) {
		goto dK
	}
	eX = eW
dL:
	Fn259(m, a8+eW, iW, sj, eX, 8, 72)
	a = m.M
	sk = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if sk != 1 {
		goto dM
	}
	sl = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	sm = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	Fn257(m, sl, sm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dG:
	cK = m.Env.Malloc(m, int32(48))
	a = m.M
	if cK == 0 {
		goto do
	}
	nY = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(cK)+8)) = nY
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(cK))) = nZ
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = 3
	iV = 1
	goto aA
az:
	sg = *(*int32)(unsafe.Add(a, uint32(b)+660))
	iU = sg + eT<<4
	nW = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(iU))) = nW
	nX = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(iU)+8)) = nX
	iV = eT + 1
	goto aA
dH:
	eV = iT
	goto dI
dJ:
	sf = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	*(*int32)(unsafe.Add(a, uint32(aB))) = eV
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = sf
	m.G0 = a7 + 16
	goto az
aB:
	iY = 72
	base.MemoryCopy(m, cM+U*72+cG, b+528, iY)
	bQ = cH + 1
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bQ
	iZ = cG + iY
	if iH != iZ {
		cG = iZ
		eO = cM
		iJ = bQ
		cH = bQ
		goto dz
	}
	goto dE
dN:
	so = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cM = so
	goto aB
dK:
	eX = iX
	goto dL
dM:
	sn = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	*(*int32)(unsafe.Add(a, uint32(cL))) = eX
	*(*int32)(unsafe.Add(a, uint32(cL)+4)) = sn
	m.G0 = a8 + 16
	goto dN
dO:
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+620))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+628))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n2
	sy = *(*int32)(unsafe.Add(a, uint32(b)+636))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = sy
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+612))
	sz = *(*int32)(unsafe.Add(a, uint32(b)+608))
	bV = 1
	bW = i0
	by = n3
	bX = sz
	goto al
dx:
	Fn286(m, b+600)
	a = m.M
	sx = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if sx != 0 {
		goto dl
	}
	Fn189(m, b+168)
	a = m.M
	goto av
du:
	cO = m.Env.Malloc(m, int32(11))
	a = m.M
	if cO == 0 {
		goto dn
	}
	i3 = m.G1
	sw = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(cO)+7)) = sw
	n0 = *(*int64)(unsafe.Add(a, uint32(i3)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(cO))) = n0
	e0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	V = m.Env.Malloc(m, int32(72))
	a = m.M
	if V == 0 {
		goto dm
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < i4 {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(e0))) = i4 + 1
dP:
	i5 = -1
	*(*int32)(unsafe.Add(a, uint32(V)+56)) = i5
	*(*int32)(unsafe.Add(a, uint32(V)+40)) = eY
	*(*int32)(unsafe.Add(a, uint32(V)+36)) = bu
	*(*int64)(unsafe.Add(a, uint32(V)+28)) = 11
	*(*int32)(unsafe.Add(a, uint32(V)+24)) = cO
	*(*int64)(unsafe.Add(a, uint32(V)+16)) = 49392123929
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = e0
	*(*int32)(unsafe.Add(a, uint32(V))) = i5
	bV = 0
	bW = 1
	by = 1
	bX = V
	goto al
dv:
	ss = m.G1
	Fn446(m, b+600, ss+604396, b+528)
	a = m.M
	st = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if st != 0 {
		goto dO
	}
	su = *(*int32)(unsafe.Add(a, uint32(b)+604))
	i2 = su
	goto dw
dk:
	Fn1266(m, b+116)
	a = m.M
	aH = -1
	aI = cN
	ar = dE
	aJ = e1
	goto h
dg:
	i9 = iD
	goto dh
di:
	if t == 0 {
		goto df
	}
	if g == 0 {
		goto u
	}
	sF = m.G1
	sG = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[2])))
	if 0 < sG {
		goto dQ
	}
	Fn224(m, g)
	a = m.M
u:
	jd = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jd {
		goto aC
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = je
	if je != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aC:
	jf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jf {
		goto aD
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jg
	if jg != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aD:
	Fn2037(m, b+264)
	a = m.M
	cP = am
	jh = t
	goto ar
dQ:
	jb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < jb {
		goto u
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = jc
	if jc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto u
l:
	jp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jp {
		goto aE
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jq
	if jq != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aE:
	jr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jr {
		a5 = aC
		A = am
		B = t
		U = cQ
		goto q
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = js
	if js != 0 {
		a5 = aC
		A = am
		B = t
		U = cQ
		goto q
	}
	j0 = aC
	j1 = am
	j2 = t
	j3 = cQ
	goto am
de:
	if dY == 0 {
		aC = an
		goto l
	}
	sM = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(sM) <= uint32(bt) {
		aC = an
		goto l
	}
	cS = m.Env.Malloc(m, int32(11))
	a = m.M
	if cS == 0 {
		goto dR
	}
	jm = m.G1
	sN = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(cS)+7)) = sN
	oh = *(*int64)(unsafe.Add(a, uint32(jm)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(cS))) = oh
	fa = *(*int32)(unsafe.Add(a, uint32(l2)))
	W = m.Env.Malloc(m, int32(72))
	a = m.M
	if W == 0 {
		goto dS
	}
	jn = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < jn {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(fa))) = jn + 1
dT:
	jo = -1
	*(*int32)(unsafe.Add(a, uint32(W)+56)) = jo
	*(*int32)(unsafe.Add(a, uint32(W)+44)) = bt
	*(*int64)(unsafe.Add(a, uint32(W)+36)) = 11
	*(*int32)(unsafe.Add(a, uint32(W)+32)) = cS
	*(*int32)(unsafe.Add(a, uint32(W)+28)) = 11
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = 2147483674
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = fa
	*(*int32)(unsafe.Add(a, uint32(W))) = jo
	X = 0
	Y = 1
	H = 1
	Z = W
	goto e
dd:
	sK = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[2])))
	if !(0 < sL) {
		Fn224(m, bR)
		a = m.M
		aC = an
		goto l
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < e9 {
		aC = e9
		goto l
	}
	cR = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = cR
	if cR != 0 {
		aC = cR
		goto l
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	aC = cR
	goto l
dS:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dR:
	Fn194(m, 1, 11)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	if g == 0 {
		aD = bc
		aE = bd
		aF = be
		aG = bf
		goto k
	}
	s8 = m.G1
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[2])))
	if 0 < s9 {
		goto dU
	}
	Fn224(m, g)
	a = m.M
	aD = bc
	aE = bd
	aF = be
	aG = bf
	goto k
db:
	Fn1259(m, b+424)
	a = m.M
	bc = an
	bd = am
	be = t
	bf = fb
	goto E
dV:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
da:
	if an != 0 {
		goto dW
	}
	jt = *(*int32)(unsafe.Add(a, uint32(b)+432))
	sO = *(*int32)(unsafe.Add(a, uint32(b)+428))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+436))
	sP = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if uint32(bS) <= uint32(sP-t) {
		goto dX
	}
	cT = b + 116
	sQ = m.G0
	ba = sQ - 16
	m.G0 = ba
	fc = bS + t
	if uint32(bS) <= uint32(fc) {
		goto dY
	}
	ju = 0
	Fn257(m, ju, ju)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dW:
	Fn1266(m, b+424|4)
	a = m.M
	bc = an
	bd = am
	be = t
	bf = fb
	goto E
aF:
	if sO == 0 {
		goto dZ
	}
	m.Env.Free(m, jt)
	a = m.M
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cW
	bc = jM
	bd = jN
	be = cW
	bf = cW
	goto E
aG:
	jx = 72
	fi = jt
	fj = fg + fh*jx
	jy = bS * jx
	jz = fh
d0:
	base.MemoryCopy(m, b+600, fi, int32(72))
	jA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jA {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = jA + 1
d1:
	Fn1312(m, b+528, d)
	a = m.M
	jB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jB {
		goto aH
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jC
	if jC != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aH:
	jD = *(*int32)(unsafe.Add(a, uint32(b)+656))
	if jD == -1 {
		goto d2
	}
	fk = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if fk != jD {
		goto aI
	}
	sY = m.G0
	bb = sY - 16
	m.G0 = bb
	fl = 4
	jE = *(*int32)(unsafe.Add(a, uint32(aB)))
	sZ = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	jF = jE << 1
	if uint32(fl) < uint32(jF) {
		goto d3
	}
	fm = fl
d4:
	Fn259(m, bb+fl, jE, sZ, fm, 8, 16)
	a = m.M
	s0 = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if s0 != 1 {
		goto d5
	}
	s1 = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	s2 = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	Fn257(m, s1, s2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dX:
	if bS == 0 {
		jM = an
		jN = am
		cW = t
		goto aF
	}
	fg = am
	fh = t
	goto aG
d6:
	sW = *(*int32)(unsafe.Add(a, uint32(b)+120))
	sX = *(*int32)(unsafe.Add(a, uint32(b)+124))
	fg = sW
	fh = sX
	goto aG
dY:
	fd = 4
	jv = *(*int32)(unsafe.Add(a, uint32(cT)))
	sR = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	jw = jv << 1
	if uint32(fc) < uint32(jw) {
		goto d7
	}
	fe = fc
d8:
	if uint32(fe) < uint32(fd) {
		goto d9
	}
	ff = fe
ea:
	Fn259(m, ba+fd, jv, sR, ff, 8, 72)
	a = m.M
	sS = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	if sS != 1 {
		goto eb
	}
	sT = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	sU = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	Fn257(m, sT, sU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d7:
	fe = jw
	goto d8
d9:
	ff = fd
	goto ea
eb:
	sV = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	*(*int32)(unsafe.Add(a, uint32(cT))) = ff
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = sV
	m.G0 = ba + 16
	goto d6
ec:
	jM = jJ
	jN = fg
	cW = jK
	goto aF
aJ:
	cV = 72
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = jH
	jI = b + 528
	base.MemoryCopy(m, jI, b+600, cV)
	base.MemoryCopy(m, fj, jI, cV)
	jJ = fj + cV
	jK = jz + 1
	jL = jy + -72
	if jL != 0 {
		fi = fi + cV
		fj = jJ
		jy = jL
		jz = jK
		goto d0
	}
	goto ec
d2:
	cU = m.Env.Malloc(m, int32(48))
	a = m.M
	if cU == 0 {
		goto dV
	}
	ok = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(cU)+8)) = ok
	ol = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(cU))) = ol
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = 3
	jH = 1
	goto aJ
aI:
	s4 = *(*int32)(unsafe.Add(a, uint32(b)+660))
	jG = s4 + fk<<4
	oi = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(jG))) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(jG)+8)) = oj
	jH = fk + 1
	goto aJ
d3:
	fm = jF
	goto d4
d5:
	s3 = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	*(*int32)(unsafe.Add(a, uint32(aB))) = fm
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = s3
	m.G0 = bb + 16
	goto aI
dc:
	jO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < jO {
		X = a9
		Y = bU
		H = bx
		Z = bT
		goto e
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = jP
	if jP != 0 {
		X = a9
		Y = bU
		H = bx
		Z = bT
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	X = a9
	Y = bU
	H = bx
	Z = bT
	goto e
dU:
	jQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < jQ {
		aD = bc
		aE = bd
		aF = be
		aG = bf
		goto k
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = jR
	if jR != 0 {
		aD = bc
		aE = bd
		aF = be
		aG = bf
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aD = bc
	aE = bd
	aF = be
	aG = bf
	goto k
b0:
	Fn189(m, b+680)
	a = m.M
	j9 = cl
	goto b2
bX:
	uH = m.G1
	Fn167(m, uH+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	bg = lG
	D = lH
	E = lI
	aa = lJ
	goto p
f:
	lC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < lC {
		goto aL
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = lD
	if lD != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aL:
	lE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < lE {
		dl = ad
		dm = ae
		cd = I
		dn = af
		goto s
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = lF
	if lF != 0 {
		dl = ad
		dm = ae
		cd = I
		dn = af
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	dl = ad
	dm = ae
	cd = I
	dn = af
	goto s
m:
	ly = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ly {
		goto aM
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = lz
	if lz != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aM:
	lA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < lA {
		bg = aM
		D = aN
		E = aO
		aa = aP
		goto p
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = lB
	if lB != 0 {
		bg = aM
		D = aN
		E = aO
		aa = aP
		goto p
	}
	lG = aM
	lH = aN
	lI = aO
	lJ = aP
	goto aK
aN:
	switch bk {
	case 0:
		goto ed
	default:
	case 2:
		goto ee
	}
	po = *(*int64)(unsafe.Add(a, uint32(b)+444))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = po
	pp = *(*int64)(unsafe.Add(a, uint32(b)+452))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = pp
	uC = *(*int32)(unsafe.Add(a, uint32(b)+460))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = uC
	bz = *(*int64)(unsafe.Add(a, uint32(b)+436))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+432))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+428))
	if h == 0 {
		ad = bk
		ae = b5
		I = bz
		af = b4
		goto f
	}
	uD = m.G1
	uE = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[2])))
	if 0 < uE {
		goto ef
	}
	Fn224(m, h)
	a = m.M
	ad = bk
	ae = b5
	I = bz
	af = b4
	goto f
aO:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+428))
	if h == 0 {
		goto eg
	}
	Fn544(m, b+600, q, h, b2)
	a = m.M
	ue = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if ue == 0 {
		goto eh
	}
	pg = *(*int64)(unsafe.Add(a, uint32(b)+620))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = pg
	ph = *(*int64)(unsafe.Add(a, uint32(b)+628))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ph
	uf = *(*int32)(unsafe.Add(a, uint32(b)+636))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = uf
	pi = *(*int64)(unsafe.Add(a, uint32(b)+612))
	ug = *(*int32)(unsafe.Add(a, uint32(b)+608))
	ad = 1
	ae = ap
	I = pi
	af = ug
	goto f
ei:
	Fn1889(m, b+424, bs, b+380, l3)
	a = m.M
	k0 = 0
	k1 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if k1 != -1 {
		bk = k1
		fQ = k0
		goto aN
	}
	de = k0
	goto aO
aP:
	fM = *(*int32)(unsafe.Add(a, uint32(b)+116))
	dH = base.I64_extend_i32_u(kX)
	fN = 0
	kY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < kY {
		aQ = fN
		aR = fM
		as = dH
		aS = dd
		goto c
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = kZ
	if kZ != 0 {
		aQ = fN
		aR = fM
		as = dH
		aS = dd
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	aQ = fN
	aR = fM
	as = dH
	aS = dd
	goto c
aQ:
	kO = 0
	ap = base.B2i32(tu != kO) & base.B2i32(tv == -2)
	if ap != 0 {
		goto ej
	}
	kP = kO
ek:
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(kP)
	if dX&1 != 0 {
		goto el
	}
	Fn1889(m, b+424, bs, b+380, l3)
	a = m.M
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if kQ == -1 {
		de = fL
		goto aO
	}
	bk = kQ
	fQ = fL
	goto aN
F:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fK
	Fn1885(m, b+152)
	a = m.M
	ao = fH
	u = fI
	h = 0
	fL = fJ
	goto aQ
em:
	fH = ft
	fI = kp
	fJ = c5
	fK = F + 72
	goto F
aR:
	kM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < kM {
		goto aS
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = kN
	if kN != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aS:
	if db != 0 {
		goto en
	}
	ub = *(*int32)(unsafe.Add(a, uint32(fq)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ub
	pe = *(*int64)(unsafe.Add(a, uint32(fq)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = pe
	pf = *(*int64)(unsafe.Add(a, uint32(fq)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = pf
	Fn1266(m, b+116)
	a = m.M
	aQ = 1
	aR = db
	as = dG
	aS = fG
	goto c
aT:
	pd = *(*int64)(unsafe.Add(a, uint32(b)+84))
	ua = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dG = pd
	fG = ua
	goto aR
eo:
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o9
	pa = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = pa
	pb = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = pb
	pc = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = pc
	goto aT
ep:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eq:
	Fn194(m, 1, 11)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
er:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
es:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
et:
	Fn194(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eu:
	Fn1259(m, b+384)
	a = m.M
	aM = bg
	aN = D
	aO = E
	aP = aa
	goto m
ev:
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+404))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o6
	o7 = *(*int64)(unsafe.Add(a, uint32(b)+412))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o7
	t7 = *(*int32)(unsafe.Add(a, uint32(b)+420))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t7
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+396))
	t8 = *(*int32)(unsafe.Add(a, uint32(b)+392))
	t9 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	ad = kl
	ae = t9
	I = o8
	af = t8
	goto f
bY:
	Fn2037(m, b+264)
	a = m.M
	if E != 0 {
		dd = D
		kX = E
		goto aP
	}
	if dZ == 0 {
		kG = bg
		goto ew
	}
	fD = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(fD) < uint32(bu) {
		goto ex
	}
	kG = fD
ew:
	kH = 11
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = kH
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = kH
	fE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fE + 43621
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = fE + 42012
	tX = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = b + 424
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = b + 264
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = b + 719
	if tX != 2 {
		goto ey
	}
	tY = m.G1
	kI = tY + 604400
ez:
	t2 = *(*int32)(unsafe.Add(a, uint32(kI)))
	db = m.Env.PyObject_CallOneArg(m, t2, q)
	a = m.M
	if db == 0 {
		goto eA
	}
	dG = gy
	fG = D
	goto aR
bZ:
	tu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+324)))
	tv = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = r
	Fn1889(m, b+384, dW, b+148, l3)
	a = m.M
	kl = *(*int32)(unsafe.Add(a, uint32(b)+384))
	switch kl + 1 {
	case 0:
	case 1:
		goto eB
	default:
		goto ev
	case 3:
		goto eu
	}
	tW = *(*int32)(unsafe.Add(a, uint32(b)+388))
	ao = D
	u = E
	h = tW
	fL = aa
	goto aQ
eB:
	km = *(*int32)(unsafe.Add(a, uint32(b)+396))
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+392))
	tw = *(*int32)(unsafe.Add(a, uint32(b)+388))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = tw
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c3
	kn = km * 72
	ko = c3 + kn
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ko
	if km == 0 {
		fH = D
		fI = E
		fJ = aa
		fK = c3
		goto F
	}
	c4 = 0
	ft = D
	kp = E
	c5 = aa
eC:
	F = c3 + c4
	c6 = *(*int32)(unsafe.Add(a, uint32(F+56)))
	if c6 == -2 {
		goto em
	}
	oQ = *(*int64)(unsafe.Add(a, uint32(F+60)))
	*(*int64)(unsafe.Add(a, uint32(kk))) = oQ
	tx = *(*int32)(unsafe.Add(a, uint32(F+68)))
	*(*int32)(unsafe.Add(a, uint32(kk)+8)) = tx
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = c6
	oR = *(*int64)(unsafe.Add(a, uint32(F)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(F)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(F)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = oT
	oU = *(*int64)(unsafe.Add(a, uint32(F)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(F)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = oV
	oW = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = oX
	bZ = m.Env.Malloc(m, int32(5))
	a = m.M
	if bZ == 0 {
		goto et
	}
	kq = m.G1
	ty = int32(*(*uint8)(unsafe.Add(a, uint32(kq)+uint32(_consts[29]))))
	*(*uint8)(unsafe.Add(a, uint32(bZ)+4)) = uint8(ty)
	tz = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = tz
	if c6 == -1 {
		goto eD
	}
	fu = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if fu != c6 {
		goto aU
	}
	c7 = b + 480
	tA = m.G0
	bh = tA - 16
	m.G0 = bh
	fv = 4
	kr = *(*int32)(unsafe.Add(a, uint32(c7)))
	tB = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	ks = kr << 1
	if uint32(fv) < uint32(ks) {
		goto eE
	}
	fw = fv
eF:
	Fn259(m, bh+fv, kr, tB, fw, 8, 16)
	a = m.M
	tC = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	if tC != 1 {
		goto eG
	}
	tD = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	tE = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	Fn257(m, tD, tE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eH:
	fH = da
	fI = b1
	fJ = b1
	fK = ko
	goto F
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = kt
	base.MemoryCopy(m, b+600, b+424, int32(72))
	ku = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ku {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ku + 1
eI:
	Fn1312(m, b+528, e)
	a = m.M
	kv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < kv {
		goto aW
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = kw
	if kw != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aW:
	kx = *(*int32)(unsafe.Add(a, uint32(b)+656))
	if kx == -1 {
		goto eJ
	}
	fy = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if fy != kx {
		goto aX
	}
	tH = m.G0
	bi = tH - 16
	m.G0 = bi
	fz = 4
	ky = *(*int32)(unsafe.Add(a, uint32(aK)))
	tI = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	kz = ky << 1
	if uint32(fz) < uint32(kz) {
		goto eK
	}
	fA = fz
eL:
	Fn259(m, bi+fz, ky, tI, fA, 8, 16)
	a = m.M
	tJ = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	if tJ != 1 {
		goto eM
	}
	tK = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	tL = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	Fn257(m, tK, tL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eD:
	b0 = m.Env.Malloc(m, int32(48))
	a = m.M
	if b0 == 0 {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(b0)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(b0)+8)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b0))) = 21474836480
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = 3
	kt = 1
	goto aV
aU:
	tG = *(*int32)(unsafe.Add(a, uint32(b)+484))
	fx = tG + fu<<4
	*(*int32)(unsafe.Add(a, uint32(fx)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(fx)+8)) = bZ
	*(*int64)(unsafe.Add(a, uint32(fx))) = 21474836480
	kt = fu + 1
	goto aV
eE:
	fw = ks
	goto eF
eG:
	tF = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	*(*int32)(unsafe.Add(a, uint32(c7))) = fw
	*(*int32)(unsafe.Add(a, uint32(c7)+4)) = tF
	m.G0 = bh + 16
	goto aU
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = kB
	base.MemoryCopy(m, b+528, b+600, int32(72))
	tO = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if c5 != tO {
		da = ft
		goto aZ
	}
	c9 = b + 116
	tP = m.G0
	bj = tP - 16
	m.G0 = bj
	fB = 4
	kC = *(*int32)(unsafe.Add(a, uint32(c9)))
	tQ = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	kD = kC << 1
	if uint32(fB) < uint32(kD) {
		goto eN
	}
	fC = fB
eO:
	Fn259(m, bj+fB, kC, tQ, fC, 8, 72)
	a = m.M
	tR = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if tR != 1 {
		goto eP
	}
	tS = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	tT = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	Fn257(m, tS, tT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eJ:
	c8 = m.Env.Malloc(m, int32(48))
	a = m.M
	if c8 == 0 {
		goto er
	}
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(c8)+8)) = o0
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(c8))) = o1
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = 3
	kB = 1
	goto aY
aX:
	tN = *(*int32)(unsafe.Add(a, uint32(b)+660))
	kA = tN + fy<<4
	oY = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(kA))) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(kA)+8)) = oZ
	kB = fy + 1
	goto aY
eK:
	fA = kz
	goto eL
eM:
	tM = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	*(*int32)(unsafe.Add(a, uint32(aK))) = fA
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = tM
	m.G0 = bi + 16
	goto aX
aZ:
	kE = 72
	base.MemoryCopy(m, da+aa*72+c4, b+528, kE)
	b1 = c5 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b1
	kF = c4 + kE
	if kn != kF {
		c4 = kF
		ft = da
		kp = b1
		c5 = b1
		goto eC
	}
	goto eH
eQ:
	tV = *(*int32)(unsafe.Add(a, uint32(b)+120))
	da = tV
	goto aZ
eN:
	fC = kD
	goto eO
eP:
	tU = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	*(*int32)(unsafe.Add(a, uint32(c9))) = fC
	*(*int32)(unsafe.Add(a, uint32(c9)+4)) = tU
	m.G0 = bj + 16
	goto eQ
eR:
	o3 = *(*int64)(unsafe.Add(a, uint32(b)+620))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o3
	o4 = *(*int64)(unsafe.Add(a, uint32(b)+628))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o4
	t5 = *(*int32)(unsafe.Add(a, uint32(b)+636))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t5
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+612))
	t6 = *(*int32)(unsafe.Add(a, uint32(b)+608))
	b6 = 1
	b7 = kG
	bA = o5
	b8 = t6
	goto z
eA:
	Fn286(m, b+600)
	a = m.M
	t4 = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if t4 != 0 {
		goto eo
	}
	Fn189(m, b+80)
	a = m.M
	goto aT
ex:
	dc = m.Env.Malloc(m, int32(11))
	a = m.M
	if dc == 0 {
		goto eq
	}
	kJ = m.G1
	t3 = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(dc)+7)) = t3
	o2 = *(*int64)(unsafe.Add(a, uint32(kJ)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(dc))) = o2
	fF = *(*int32)(unsafe.Add(a, uint32(l2)))
	ab = m.Env.Malloc(m, int32(72))
	a = m.M
	if ab == 0 {
		goto ep
	}
	kK = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < kK {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(fF))) = kK + 1
eS:
	kL = -1
	*(*int32)(unsafe.Add(a, uint32(ab)+56)) = kL
	*(*int32)(unsafe.Add(a, uint32(ab)+40)) = fD
	*(*int32)(unsafe.Add(a, uint32(ab)+36)) = bu
	*(*int64)(unsafe.Add(a, uint32(ab)+28)) = 11
	*(*int32)(unsafe.Add(a, uint32(ab)+24)) = dc
	*(*int64)(unsafe.Add(a, uint32(ab)+16)) = 49392123929
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = fF
	*(*int32)(unsafe.Add(a, uint32(ab))) = kL
	b6 = 0
	b7 = 1
	bA = 1
	b8 = ab
	goto z
ey:
	tZ = m.G1
	Fn446(m, b+600, tZ+604396, b+528)
	a = m.M
	t0 = *(*int32)(unsafe.Add(a, uint32(b)+600))
	if t0 != 0 {
		goto eR
	}
	t1 = *(*int32)(unsafe.Add(a, uint32(b)+604))
	kI = t1
	goto ez
en:
	Fn1266(m, b+116)
	a = m.M
	aQ = -1
	aR = db
	as = dG
	aS = fG
	goto c
ej:
	kP = ki
	goto ek
el:
	if u == 0 {
		goto ei
	}
	if h == 0 {
		goto v
	}
	uc = m.G1
	ud = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[2])))
	if 0 < ud {
		goto eT
	}
	Fn224(m, h)
	a = m.M
v:
	kT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < kT {
		goto a0
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = kU
	if kU != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
a0:
	kV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < kV {
		goto a1
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = kW
	if kW != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a1:
	Fn2037(m, b+264)
	a = m.M
	dd = ao
	kX = u
	goto aP
eT:
	kR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < kR {
		goto v
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = kS
	if kS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto v
n:
	k5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < k5 {
		goto a2
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = k6
	if k6 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
a2:
	k7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < k7 {
		bg = aL
		D = ao
		E = u
		aa = de
		goto p
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = k8
	if k8 != 0 {
		bg = aL
		D = ao
		E = u
		aa = de
		goto p
	}
	lG = aL
	lH = ao
	lI = u
	lJ = de
	goto aK
eh:
	if dY == 0 {
		aL = ap
		goto n
	}
	uj = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(uj) <= uint32(bt) {
		aL = ap
		goto n
	}
	dg = m.Env.Malloc(m, int32(11))
	a = m.M
	if dg == 0 {
		goto eU
	}
	k2 = m.G1
	uk = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(dg)+7)) = uk
	pj = *(*int64)(unsafe.Add(a, uint32(k2)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(dg))) = pj
	fP = *(*int32)(unsafe.Add(a, uint32(l2)))
	ac = m.Env.Malloc(m, int32(72))
	a = m.M
	if ac == 0 {
		goto eV
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < k3 {
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(fP))) = k3 + 1
eW:
	k4 = -1
	*(*int32)(unsafe.Add(a, uint32(ac)+56)) = k4
	*(*int32)(unsafe.Add(a, uint32(ac)+44)) = bt
	*(*int64)(unsafe.Add(a, uint32(ac)+36)) = 11
	*(*int32)(unsafe.Add(a, uint32(ac)+32)) = dg
	*(*int32)(unsafe.Add(a, uint32(ac)+28)) = 11
	*(*int64)(unsafe.Add(a, uint32(ac)+16)) = 2147483674
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = fP
	*(*int32)(unsafe.Add(a, uint32(ac))) = k4
	ad = 0
	ae = 1
	I = 1
	af = ac
	goto f
eg:
	uh = m.G1
	ui = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[2])))
	if !(0 < ui) {
		Fn224(m, b2)
		a = m.M
		aL = ap
		goto n
	}
	fO = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < fO {
		aL = fO
		goto n
	}
	df = fO + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = df
	if df != 0 {
		aL = df
		goto n
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	aL = df
	goto n
eV:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eU:
	Fn194(m, 1, 11)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	if h == 0 {
		aM = bn
		aN = bo
		aO = bp
		aP = bq
		goto m
	}
	uF = m.G1
	uG = *(*int32)(unsafe.Add(a, uint32(uF)+uint32(_consts[2])))
	if 0 < uG {
		goto eX
	}
	Fn224(m, h)
	a = m.M
	aM = bn
	aN = bo
	aO = bp
	aP = bq
	goto m
ee:
	Fn1259(m, b+424)
	a = m.M
	bn = ap
	bo = ao
	bp = u
	bq = fQ
	goto G
eY:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ed:
	if ap != 0 {
		goto eZ
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+432))
	ul = *(*int32)(unsafe.Add(a, uint32(b)+428))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+436))
	um = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if uint32(b3) <= uint32(um-u) {
		goto e0
	}
	dh = b + 116
	un = m.G0
	bl = un - 16
	m.G0 = bl
	fR = b3 + u
	if uint32(b3) <= uint32(fR) {
		goto e1
	}
	la = 0
	Fn257(m, la, la)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eZ:
	Fn1266(m, b+424|4)
	a = m.M
	bn = ap
	bo = ao
	bp = u
	bq = fQ
	goto G
a3:
	if ul == 0 {
		goto e2
	}
	m.Env.Free(m, k9)
	a = m.M
e2:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dk
	bn = ls
	bo = lt
	bp = dk
	bq = dk
	goto G
a4:
	ld = 72
	fX = k9
	fY = fV + fW*ld
	le = b3 * ld
	lf = fW
e3:
	base.MemoryCopy(m, b+600, fX, int32(72))
	lg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < lg {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = lg + 1
e4:
	Fn1312(m, b+528, e)
	a = m.M
	lh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < lh {
		goto a5
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = li
	if li != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a5:
	lj = *(*int32)(unsafe.Add(a, uint32(b)+656))
	if lj == -1 {
		goto e5
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if fZ != lj {
		goto a6
	}
	uv = m.G0
	bm = uv - 16
	m.G0 = bm
	f0 = 4
	lk = *(*int32)(unsafe.Add(a, uint32(aK)))
	uw = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	ll = lk << 1
	if uint32(f0) < uint32(ll) {
		goto e6
	}
	f1 = f0
e7:
	Fn259(m, bm+f0, lk, uw, f1, 8, 16)
	a = m.M
	ux = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	if ux != 1 {
		goto e8
	}
	uy = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	uz = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	Fn257(m, uy, uz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e0:
	if b3 == 0 {
		ls = ap
		lt = ao
		dk = u
		goto a3
	}
	fV = ao
	fW = u
	goto a4
e9:
	ut = *(*int32)(unsafe.Add(a, uint32(b)+120))
	uu = *(*int32)(unsafe.Add(a, uint32(b)+124))
	fV = ut
	fW = uu
	goto a4
e1:
	fS = 4
	lb = *(*int32)(unsafe.Add(a, uint32(dh)))
	uo = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	lc = lb << 1
	if uint32(fR) < uint32(lc) {
		goto fa
	}
	fT = fR
fb:
	if uint32(fT) < uint32(fS) {
		goto fc
	}
	fU = fT
fd:
	Fn259(m, bl+fS, lb, uo, fU, 8, 72)
	a = m.M
	up = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	if up != 1 {
		goto fe
	}
	uq = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	ur = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	Fn257(m, uq, ur)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fa:
	fT = lc
	goto fb
fc:
	fU = fS
	goto fd
fe:
	us = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	*(*int32)(unsafe.Add(a, uint32(dh))) = fU
	*(*int32)(unsafe.Add(a, uint32(dh)+4)) = us
	m.G0 = bl + 16
	goto e9
ff:
	ls = lp
	lt = fV
	dk = lq
	goto a3
a7:
	dj = 72
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = ln
	lo = b + 528
	base.MemoryCopy(m, lo, b+600, dj)
	base.MemoryCopy(m, fY, lo, dj)
	lp = fY + dj
	lq = lf + 1
	lr = le + -72
	if lr != 0 {
		fX = fX + dj
		fY = lp
		le = lr
		lf = lq
		goto e3
	}
	goto ff
e5:
	di = m.Env.Malloc(m, int32(48))
	a = m.M
	if di == 0 {
		goto eY
	}
	pm = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(di)+8)) = pm
	pn = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(di))) = pn
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = 3
	ln = 1
	goto a7
a6:
	uB = *(*int32)(unsafe.Add(a, uint32(b)+660))
	lm = uB + fZ<<4
	pk = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(lm))) = pk
	pl = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(lm)+8)) = pl
	ln = fZ + 1
	goto a7
e6:
	f1 = ll
	goto e7
e8:
	uA = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	*(*int32)(unsafe.Add(a, uint32(aK))) = f1
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = uA
	m.G0 = bm + 16
	goto a6
ef:
	lu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < lu {
		ad = bk
		ae = b5
		I = bz
		af = b4
		goto f
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = lv
	if lv != 0 {
		ad = bk
		ae = b5
		I = bz
		af = b4
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	ad = bk
	ae = b5
	I = bz
	af = b4
	goto f
eX:
	lw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < lw {
		aM = bn
		aN = bo
		aO = bp
		aP = bq
		goto m
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = lx
	if lx != 0 {
		aM = bn
		aN = bo
		aO = bp
		aP = bq
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aM = bn
	aN = bo
	aO = bp
	aP = bq
	goto m
}
func Fn2196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var J, sF, c, sG, mt, jP, mu, fN, sH, mv, fO, mw, g7, mx, my, mz int32
	var mA, mB, an, mC, mD, mE, mF, mG, mH, mI, mJ, jQ, cM, jR, jS, jT int32
	var fP, fQ, mK, V, W, mL, mM, g8, sI, sJ, sK, sL, sM, g9, mN, sN int32
	var mO, t, sO, ha, sP, mP, mQ, mR, mS, mT, sQ, cn, sR, cN, mU, jU int32
	var mV, sS, ao, sT, jV, mW, mX, sU, mY, sV, hb, hc, jW, mZ, m0, jX int32
	var m1, sW, hd, cO, be, sX, sY, m2, fR, he, jY, jZ, j0, j1, sZ, m3 int32
	var m4, j2, m5, j3, hf, hg, j4, s0, fS, m6, m7, m8, j5, m9, na, s1 int32
	var s2, s3, nb, j6, nc, s4, s5, nd, j7, s6, fT, ne, nf, ng, j8, nh int32
	var ni, s7, s8, nj, s9, ta, tb, K, L, tc, nk, td, j9, te, tf, tg int32
	var nl, th, co, ti, tj, nm, tk, nn, tl, no, np, nq, ka, kb, tm, fU int32
	var nr, kc, ns, w, X, N, nt, nu, hh, nv, nw, nx, fV, ny, nz, fW int32
	var tn, to, tp, kd, nA, hi, tq, hj, tr, hk, ts, nB, hl, tt, ke, kf int32
	var tu, tv, tw, nC, bf, tx, ty, hm, hn, nD, tz, tA, tB, tC, cp, tD int32
	var ho, kg, kh, nE, nF, nG, nH, nI, nJ, nK, hp, hq, nL, nM, ki, nN int32
	var fX, nO, nP, nQ, kj, kk, nR, nS, hr, hs, ht, hu, k, cP, nT, nU int32
	var nV, hv, hw, hx, fY, hy, hz, hA, hB, fZ, O, f0, hC, f1, f2, ap int32
	var hD, f3, f4, hE, nW, tE, tF, tG, tH, P, D, Q, nX, nY, hF, nZ int32
	var n0, n1, f5, hG, hH, n2, kl, tI, tJ, tK, n3, n4, tL, km, tM, cQ int32
	var tN, tO, kn, n5, n6, cR, tP, tQ, tR, tS, tT, l, cq, bg, cS, tU int32
	var tV, tW, ko, tX, tY, tZ, t0, n7, t1, n8, t2, n9, oa, t3, t4, ob int32
	var oc, t5, t6, f6, t7, kp, t8, od, aq, t9, f7, hI, kq, cr, ua, oe int32
	var kr, of, ks, cT, E, ar, og, oh, hJ, oi, oj, ok, f8, hK, ol, kt int32
	var ub, uc, ud, om, ku, on, oo, op, oq, kv, hL, or, ue, os, uf, kw int32
	var ot, ug, uh, hM, kx, ky, ou, kz, ov, kA, kB, kC, kD, ow, ox, oy int32
	var hN, oz, ui, oA, kE, kF, hO, kG, oB, uj, kH, uk, cU, ul, um, kI int32
	var oC, oD, cV, un, hP, hQ, hR, uo, oE, oF, oG, hS, hT, hU, hV, hW int32
	var hX, hY, hZ, h0, h1, h2, h3, kJ, h4, h5, h6, h7, h8, h9, ia, ib int32
	var kK, ic, kL, id, kM, kN, ie, oH, kO, kP, kQ, kR, f9, kS, kT, oI int32
	var kU, kV, kW, oJ, ga, oK, oL, oM, kX, oN, ig, oO, oP, kY, up, oQ int32
	var kZ, uq, oR, ih, cs, ii, oS, oT, ij, oU, k0, gb, gc, ur, us, ut int32
	var uu, oV, bh, uv, uw, ux, cW, oW, oX, oY, k1, k2, k3, uy, oZ, o0 int32
	var o1, o2, k4, uz, ik, uA, gd, ge, il, k5, k6, Y, x, o3, R, o4 int32
	var o5, im, o6, o7, o8, in, o9, cX, uB, uC, uD, pa, pb, uE, uF, pc int32
	var k7, ct, pd, pe, cu, k8, k9, la, uG, io, uH, lb, uI, pf, gf, bi int32
	var uJ, uK, uL, uM, uN, bj, bk, pg, lc, ld, ph, pi, uO, cY, uP, pj int32
	var uQ, uR, uS, pk, bl, uT, uU, pl, pm, ip, iq, pn, n, cv, cZ, s int32
	var b, cw, c0, cx, y, z, F, c1, po, uV, ir, uW, le, lf, uX, pp int32
	var uY, pq, gg, pr, G, r, gh, ps, gi, lg, gj, gk, gl, lh, pt, gm int32
	var li, p, pu, lj, lk, c2, ll, pv, uZ, u0, lm, pw, as, u, Z, u1 int32
	var u2, u3, S, px, py, is, pz, pA, pB, it, pC, iu, pD, u4, u5, u6 int32
	var pE, u7, u8, pF, bm, u9, va, vb, vc, pG, bn, vd, ve, iv, vf, bo int32
	var q, H, T, pH, pI, vg, vh, vi, pJ, bp, vj, vk, cy, vl, vm, bq int32
	var vn, vo, pK, pL, vp, vq, vr, vs, vt, vu, pM, vv, vw, pN, pO, vx int32
	var vy, vz, iw, pP, ln, pQ, A, lo, ix, vA, lp, vB, iy, vC, cz, lq int32
	var pR, vD, pS, lr, vE, vF, vG, vH, pT, vI, aa, vJ, ls, lt, lu, lv int32
	var pU, pV, gn, vK, lw, vL, iz, vM, cA, lx, pW, vN, pX, ly, vO, vP int32
	var vQ, vR, vS, pY, iA, iB, gp, gq, gr, iC, pZ, p0, vT, vU, p1, iD int32
	var p2, lz, p3, lA, vV, B, lB, p4, vW, vX, lC, vY, iE, vZ, cB, lD int32
	var p5, v0, p6, lE, v1, v2, v3, v4, lF, v5, lG, lH, lI, lJ, v6, v7 int32
	var v8, v9, p7, lK, wa, iF, p8, p9, wb, wc, wd, qa, we, qb, v, wf int32
	var iG, iH, qc, qd, wg, wh, lL, lM, br, bs, bt, iI, qe, qf, qg, qh int32
	var qi, qj, bu, ab, bv, wi, lN, lO, lP, lQ, iJ, o, qk, ql, bw, iK int32
	var gs, wj, lR, ac, gt, gu, c3, cC, cD, iL, qm, qn, lS, lT, gv, gw int32
	var qo, qp, qq, qr, qs, U, lU, iM, gx, iN, gy, lV, gz, iO, lW, gA int32
	var lX, gB, lY, iP, lZ, qt, qu, l4, l5, gC, gD, wk, qv, qw, qx, qy int32
	var qz, l6, qA, l7, qB, qC, qD, l8, l9, qE, qF, iQ, qG, gE, gF, cE int32
	var c4, wl, wm, wn, wo, ma, qH, qI, wp, mb, qJ, qK, mc, qL, qM, wq int32
	var iR, wr, ws, qN, wt, wu, wv, ww, qO, iS, qP, qQ, qR, qS, qT, qU int32
	var qV, qW, qX, qY, iT, iU, iV, gG, md, iW, qZ, me, q0, wx, q1, q2 int32
	var q3, q4, q5, wy, iX, I, iY, iZ, i0, i1, wz, wA, wB, wC, q6, gH int32
	var i2, q7, q8, q9, ra, rb, wD, mf, rc, rd, mg, re, rf, at, ad, cF int32
	var cG, i3, rg, rh, au int32
	var wE, wF, wG, wH, wI, wJ, wK, wL, wM, wN, wO, wP, gI, gJ, d, e int64
	var f, g, h, i, j, av, bx, aw, i4, ri, ax, by, rj, ay, bz, ae int64
	var az, i5, bA, i6, rk, aA, bB, rl, aB, bC, af, bD, aC, bE, aD, bF int64
	var ag, bG, aE, bH, aF, bI, ah, bJ, wQ, wR, wS, wT, wU, mh, rm, rn int64
	var wV, wW, wX, wY, i7, i8, gK, gL, c5, c6, c7, c8, c9, da, db, gM int64
	var gN, bK, wZ, w0, w1, aG, dc, dd, de, df, dg, dh, di, w2, w3, aH int64
	var bL, w4, ro, w5, aI, dj, dk, dl, dm, dn, do, dp, rp, w6, aJ, bM int64
	var rq, rr, w7, aK, dq, dr, ds, dt, du, dv, dw, w8, aL, bN, rs, cH int64
	var gO, i9, ja, jb, jc, jd, je, jf, bO, aM, dx, dy, dz, dA, dB, dC int64
	var dD, ai, bP, rt, mi, ru, rv, jg, rw, rx, w9, xa, xb, xc, xd, mj int64
	var ry, rz, xe, xf, xg, xh, jh, ji, gP, gQ, dE, dF, dG, dH, dI, dJ int64
	var dK, gR, gS, bQ, xi, xj, xk, aN, dL, dM, dN, dO, dP, dQ, dR, xl int64
	var xm, aO, bR, xn, rA, xo, aP, dS, dT, dU, dV, dW, dX, dY, rB, xp int64
	var aQ, bS, rC, rD, xq, aR, dZ, d0, d1, d2, d3, d4, d5, xr, aS, bT int64
	var rE, cI, gT, jj, jk, jl, jm, jn, jo, jp, bU, aT, d6, d7, d8, d9 int64
	var ea, eb, ec, aj, bV, rF, mk, rG, rH, jq, rI, xs, xt, xu, xv, xw int64
	var xx, xy, xz, xA, xB, xC, xD, C, rJ, rK, rL, rM, rN, rO, rP, bW int64
	var bX, xE, ml, rQ, rR, xF, xG, xH, xI, jr, js, gU, ed, ee, ef, eg int64
	var eh, ei, ej, gV, bY, xJ, aU, ek, el, em, en, eo, ep, eq, xK, aV int64
	var bZ, xL, aW, er, es, et, eu, ev, ew, ex, xM, aX, b0, rS, xN, aY int64
	var ey, ez, eA, eB, eC, eD, eE, xO, aZ, b1, rT, cJ, gW, b2, b3, b4 int64
	var b5, b6, b7, b8, b9, ak, ca, rU, mm, rV, rW, jt, rX, xP, mn, xQ int64
	var rY, rZ, ju, r0, r1, mo, r2, xR, xS, xT, xU, xV, xW, xX, xY, xZ int64
	var x0, x1, x2, r3, x3, x4, x5, x6, x7, x8, mp, r4, r5, x9, ya, yb int64
	var yc, jv, jw, gX, gY, eF, eG, eH, eI, eJ, eK, eL, gZ, g0, cb, yd int64
	var ye, yf, a0, eM, eN, eO, eP, eQ, eR, eS, yg, yh, a1, cc, yi, r6 int64
	var yj, a2, eT, eU, eV, eW, eX, eY, eZ, r7, yk, a3, cd, r8, r9, yl int64
	var a4, e0, e1, e2, e3, e4, e5, e6, ym, a5, ce, sa, cK, g1, jx, jy int64
	var jz, jA, jB, jC, jD, cf, a6, e7, e8, e9, fa, fb, fc, fd, al, cg int64
	var sb, mq, sc, sd, jE, se, yn, sf, yo, yp, yq, yr, ys, yt, mr, sg int64
	var sh, yu, yv, yw, yx, jF, jG, g2, g3, fe, ff, fg, fh, fi, fj, fk int64
	var g4, g5, ch, yy, yz, yA, a7, fl, fm, fn, fo, fp, fq, fr, yB, yC int64
	var a8, ci, yD, si, yE, a9, fs, ft, fu, fv, fw, fx, fy, sj, yF, ba int64
	var cj, sk, sl, yG, bb, fz, fA, fB, fC, fD, fE, fF, yH, bc, ck, sm int64
	var cL, g6, jH, jI, jJ, jK, jL, jM, jN, cl, bd, fG, fH, fI, fJ, fK int64
	var fL, fM, am, cm, sn, ms, so, sp, jO, sq, sr, ss, st, yI, yJ, yK int64
	var yL, su, sv, sw, sx, yM, yN, yO, yP, yQ, yR, yS, yT, yU, yV, yW int64
	var yX, yY, yZ, y0, y1, y2, y3, y4, y5, y6, y7, y8, y9, za, zb, zc int64
	var zd, ze, zf, zg, zh, zi, zj, zk, zl, zm, zn, zo, sy, sz, sA, sB int64
	var zp, zq, zr, zs, zt, zu, zv, zw, zx, zy, zz, zA, zB, zC, zD, zE int64
	var zF, zG, zH, zI, zJ, zK, zL, zM, sC, sD, zN, zO, zP, zQ, zR, sE int64
	var zS, zT, zU, zV, zW, zX, zY, zZ, z0 int64
	_, _, _, _, _, _, _, _ = sT, tr, t7, up, uA, uH, uW, wa
	J = 0
	sF = m.G0
	c = sF - 912
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(J)
	sG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+93)))
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+18)))
	if mt == 2 {
		goto aD
	}
	jP = mt
aE:
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+12)))
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+91)))
	sH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+92)))
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+17)))
	if mv == 2 {
		goto aF
	}
	fO = mv
aG:
	if fO&3 == 2 {
		goto G
	}
	mw = 1
	if fO&mw != 0 {
		goto G
	}
	if jP&1 != 0 {
		mB = mw
		goto H
	}
	g7 = m.Env.Malloc(m, int32(8))
	a = m.M
	if g7 == 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(g7)+4)) = 73
	mx = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(mx)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g7
	my = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = my
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(mx)
	*(*int32)(unsafe.Add(a, uint32(l0))) = my
	mz = m.G1
	*(*int32)(unsafe.Add(a, uint32(g7))) = mz + 52914
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = mz + 493488
	au = c
a:
	m.G0 = au + 912
	return
aD:
	jP = sG
	goto aE
b:
	*(*uint8)(unsafe.Add(a, uint32(at)+36)) = uint8(cG)
	i3 = *(*int32)(unsafe.Add(a, uint32(at)+28))
	*(*int32)(unsafe.Add(a, uint32(at)+28)) = cF
	if i3 == 0 {
		au = ad
		goto a
	}
	rg = *(*int32)(unsafe.Add(a, uint32(i3)))
	if 1073741823 < rg {
		au = ad
		goto a
	}
	rh = rg + -1
	*(*int32)(unsafe.Add(a, uint32(i3))) = rh
	if rh != 0 {
		au = ad
		goto a
	}
	m.Env.X_Py_Dealloc(m, i3)
	a = m.M
	au = ad
	goto a
I:
	ra = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < ra {
		goto J
	}
	rb = ra + -1
	*(*int32)(unsafe.Add(a, uint32(i2))) = rb
	if rb != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i2)
	a = m.M
J:
	wD = *(*int32)(unsafe.Add(a, uint32(gH)+16))
	if uint32(wD) < 2 {
		goto o
	}
	mf = *(*int32)(unsafe.Add(a, uint32(gH)+28))
	rc = *(*int32)(unsafe.Add(a, uint32(mf)))
	if 1073741823 < rc {
		goto o
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(mf))) = rd
	if rd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, mf)
	a = m.M
o:
	mg = *(*int32)(unsafe.Add(a, uint32(gH)+48))
	re = *(*int32)(unsafe.Add(a, uint32(mg)))
	if 1073741823 < re {
		goto K
	}
	rf = re + -1
	*(*int32)(unsafe.Add(a, uint32(mg))) = rf
	if rf != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, mg)
	a = m.M
K:
	Fn1266(m, q9)
	a = m.M
	at = q6
	ad = gH
	cF = q7
	cG = q8
	goto b
e:
	po = *(*int32)(unsafe.Add(a, uint32(cv)+64))
	uV = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ir = *(*int32)(unsafe.Add(a, uint32(b)+404))
	uW = base.B2i32(16 < uint32(ir))
	if 16 < uint32(ir) {
		goto aI
	}
	le = ir
aJ:
	if uint32(po) < uint32(le) {
		goto aK
	}
	lf = le
aL:
	if lf == 0 {
		lO = cw
		lP = c0
		lQ = cx
		goto p
	}
	uX = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if 16 < uint32(ir) {
		goto aM
	}
	pp = b + 148
aN:
	uY = *(*int32)(unsafe.Add(a, uint32(cv)+60))
	pq = b + 568
	gg = b + 528
	pr = 4
	G = b + 516
	r = b + 520
	gh = b + 832 | pr
	ps = b + 892
	gi = b + 776 | pr
	lg = *(*int32)(unsafe.Add(a, uint32(b)+452))
	gj = *(*int32)(unsafe.Add(a, uint32(b)+456))
	yo = *(*int64)(unsafe.Add(a, uint32(b)+432))
	yp = *(*int64)(unsafe.Add(a, uint32(b)+424))
	yq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	yr = *(*int64)(unsafe.Add(a, uint32(b)+416))
	gk = *(*int32)(unsafe.Add(a, uint32(b)+444))
	gl = *(*int32)(unsafe.Add(a, uint32(b)+448))
	lh = *(*int32)(unsafe.Add(a, uint32(b)+440))
	pt = cw
	gm = 0
	li = cx
aO:
	p = uY + gm*76
	pu = 0
	lj = pp + gm<<4
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(lj)+8)))
	if lk == pu {
		bo = pu
		q = li
		goto c
	}
	if lk == 255 {
		lO = pt
		lP = gm
		lQ = li
		goto p
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(lj)+12))
	if lk == 2 {
		goto aP
	}
	as = p + 32
aQ:
	if lh == -1 {
		bo = as
		q = c2
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(as)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(as)+16))
	switch gl {
	case 0:
		bo = as
		q = c2
		goto c
	case 1:
		goto aR
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = yq
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = yr
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = yo
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = yp
	S = b + 512
	yt = *(*int64)(unsafe.Add(a, uint32(S)+16))
	mr = (yt + base.I64_extend_i32_u(u)) * 6364136223846793005
	if 8 < uint32(u) {
		goto aS
	}
	if 1 < uint32(u) {
		goto aT
	}
	sg = 0
	if u != 1 {
		jF = sg
		jG = sg
		goto q
	}
	sh = int64(*(*uint8)(unsafe.Add(a, uint32(Z))))
	jF = sh
	jG = sh
q:
	g2 = *(*int64)(unsafe.Add(a, uint32(S)))
	g3 = g2 ^ jF
	fe = 56
	ff = 65280
	fg = 40
	fh = 16711680
	fi = 24
	fj = 4278190080
	fk = 8
	g4 = *(*int64)(unsafe.Add(a, uint32(S)+8))
	g5 = g4 ^ jG
	ch = (g3<<(uint(fe)%64) | g3&ff<<(uint(fg)%64) | (g3&fh<<(uint(fi)%64) | g3&fj<<(uint(fk)%64)) | (int64(uint64(g2)>>(uint(fk)%64))&fj | int64(uint64(g2)>>(uint(fi)%64))&fh | (int64(uint64(g2)>>(uint(fg)%64))&ff | int64(uint64(g2)>>(uint(fe)%64))))) * (g5 ^ -1)
	yy = *(*int64)(unsafe.Add(a, uint32(S)+24))
	cL = base.I64_rotl(ch<<(uint(fe)%64)|ch&ff<<(uint(fg)%64)|(ch&fh<<(uint(fi)%64)|ch&fj<<(uint(fk)%64))|(int64(uint64(ch)>>(uint(fk)%64))&fj|int64(uint64(ch)>>(uint(fi)%64))&fh|(int64(uint64(ch)>>(uint(fg)%64))&ff|int64(uint64(ch)>>(uint(fe)%64))))^(yy+mr)^(g5<<(uint(fe)%64)|g5&ff<<(uint(fg)%64)|(g5&fh<<(uint(fi)%64)|g5&fj<<(uint(fk)%64))|(int64(uint64(g4)>>(uint(fk)%64))&fj|int64(uint64(g4)>>(uint(fi)%64))&fh|(int64(uint64(g4)>>(uint(fg)%64))&ff|int64(uint64(g4)>>(uint(fe)%64)))))*g3, int64(23))
L:
	g6 = cL ^ 255
	jH = 56
	jI = 65280
	jJ = 40
	jK = 16711680
	jL = 24
	jM = 4278190080
	jN = 8
	cl = (g6<<(uint(jH)%64) | g6&jI<<(uint(jJ)%64) | (g6&jK<<(uint(jL)%64) | g6&jM<<(uint(jN)%64)) | (int64(uint64(cL)>>(uint(jN)%64))&jM | int64(uint64(cL)>>(uint(jL)%64))&jK | (int64(uint64(cL)>>(uint(jJ)%64))&jI | int64(uint64(cL)>>(uint(jH)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = cl<<(uint(jH)%64) | cl&jI<<(uint(jJ)%64) | (cl&jK<<(uint(jL)%64) | cl&jM<<(uint(jN)%64)) | (int64(uint64(cl)>>(uint(jN)%64))&jM | int64(uint64(cl)>>(uint(jL)%64))&jK | (int64(uint64(cl)>>(uint(jJ)%64))&jI | int64(uint64(cl)>>(uint(jH)%64)))) ^ g6*3278503208170049880
	bd = *(*int64)(unsafe.Add(a, uint32(b)+536))
	fG = 56
	fH = 65280
	fI = 40
	fJ = 16711680
	fK = 24
	fL = 4278190080
	fM = 8
	am = *(*int64)(unsafe.Add(a, uint32(b)+528))
	cm = (am<<(uint(fG)%64) | am&fH<<(uint(fI)%64) | (am&fJ<<(uint(fK)%64) | am&fL<<(uint(fM)%64)) | (int64(uint64(am)>>(uint(fM)%64))&fL | int64(uint64(am)>>(uint(fK)%64))&fJ | (int64(uint64(am)>>(uint(fI)%64))&fH | int64(uint64(am)>>(uint(fG)%64))))) * (bd ^ -1)
	sn = base.I64_rotl((bd<<(uint(fG)%64)|bd&fH<<(uint(fI)%64)|(bd&fJ<<(uint(fK)%64)|bd&fL<<(uint(fM)%64))|(int64(uint64(bd)>>(uint(fM)%64))&fL|int64(uint64(bd)>>(uint(fK)%64))&fJ|(int64(uint64(bd)>>(uint(fI)%64))&fH|int64(uint64(bd)>>(uint(fG)%64)))))*am^(cm<<(uint(fG)%64)|cm&fH<<(uint(fI)%64)|(cm&fJ<<(uint(fK)%64)|cm&fL<<(uint(fM)%64))|(int64(uint64(cm)>>(uint(fM)%64))&fL|int64(uint64(cm)>>(uint(fK)%64))&fJ|(int64(uint64(cm)>>(uint(fI)%64))&fH|int64(uint64(cm)>>(uint(fG)%64))))), am)
	it = gj & base.I32_wrap_i64(sn)
	pC = 0
aU:
	ms = *(*int64)(unsafe.Add(a, uint32(lg+it)))
	so = ms ^ int64(uint64(sn)>>25)&127*72340172838076673
	sp = (so ^ -1) & (so + -72340172838076673) & -9187201950435737472
	if sp == 0 {
		goto aV
	}
	jO = sp
aW:
	iu = *(*int32)(unsafe.Add(a, uint32(lg-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(jO)))>>3)+it)&gj<<2+-4)))
	if uint32(gl) <= uint32(iu) {
		goto aX
	}
	pD = gk + iu*20
	u4 = *(*int32)(unsafe.Add(a, uint32(pD+4)))
	if u != u4 {
		goto aY
	}
	u5 = *(*int32)(unsafe.Add(a, uint32(pD)))
	u6 = m.Env.Memcmp(m, Z, u5, u)
	a = m.M
	if u6 == 0 {
		iv = iu
		goto M
	}
aY:
	sq = (jO + -1) & jO
	if base.B2i32(sq == 0) == 0 {
		jO = sq
		goto aW
	}
aV:
	if base.B2i32(ms&(ms<<1)&-9187201950435737472 == 0) == 0 {
		bo = as
		q = c2
		goto c
	}
	pE = pC + 8
	it = (it + pE) & gj
	pC = pE
	goto aU
aZ:
	oZ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)+16))
	if o0 == 0 {
		n = l0
		cv = l1
		cZ = l2
		s = l3
		b = c
		cw = fN
		c0 = K
		cx = L
		y = V
		z = W
		F = cn
		c1 = J
		goto e
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(oZ)+12))
	o2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x4 = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	x5 = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	x6 = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	x7 = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	uz = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(c)+61)))
	uA = base.B2i32(ik&255 == 1)
	gd = o1
	ge = K
	il = L
a0:
	k5 = *(*int32)(unsafe.Add(a, uint32(c)+440))
	k6 = gd + 16
	Y = *(*int32)(unsafe.Add(a, uint32(gd)+4))
	x = *(*int32)(unsafe.Add(a, uint32(gd)+8))
	if uz == 0 {
		goto N
	}
	o3 = base.B2i32(k5 != -1)
	*(*int64)(unsafe.Add(a, uint32(c)+536)) = x6
	*(*int64)(unsafe.Add(a, uint32(c)+528)) = x7
	*(*int64)(unsafe.Add(a, uint32(c)+520)) = x4
	*(*int64)(unsafe.Add(a, uint32(c)+512)) = x5
	R = c + 512
	x8 = *(*int64)(unsafe.Add(a, uint32(R)+16))
	mp = (x8 + base.I64_extend_i32_u(x)) * 6364136223846793005
	if 8 < uint32(x) {
		goto a1
	}
	if 1 < uint32(x) {
		goto a2
	}
	r4 = 0
	if x != 1 {
		jv = r4
		jw = r4
		goto r
	}
	r5 = int64(*(*uint8)(unsafe.Add(a, uint32(Y))))
	jv = r5
	jw = r5
r:
	gX = *(*int64)(unsafe.Add(a, uint32(R)))
	gY = gX ^ jv
	eF = 56
	eG = 65280
	eH = 40
	eI = 16711680
	eJ = 24
	eK = 4278190080
	eL = 8
	gZ = *(*int64)(unsafe.Add(a, uint32(R)+8))
	g0 = gZ ^ jw
	cb = (gY<<(uint(eF)%64) | gY&eG<<(uint(eH)%64) | (gY&eI<<(uint(eJ)%64) | gY&eK<<(uint(eL)%64)) | (int64(uint64(gX)>>(uint(eL)%64))&eK | int64(uint64(gX)>>(uint(eJ)%64))&eI | (int64(uint64(gX)>>(uint(eH)%64))&eG | int64(uint64(gX)>>(uint(eF)%64))))) * (g0 ^ -1)
	yd = *(*int64)(unsafe.Add(a, uint32(R)+24))
	cK = base.I64_rotl(cb<<(uint(eF)%64)|cb&eG<<(uint(eH)%64)|(cb&eI<<(uint(eJ)%64)|cb&eK<<(uint(eL)%64))|(int64(uint64(cb)>>(uint(eL)%64))&eK|int64(uint64(cb)>>(uint(eJ)%64))&eI|(int64(uint64(cb)>>(uint(eH)%64))&eG|int64(uint64(cb)>>(uint(eF)%64))))^(yd+mp)^(g0<<(uint(eF)%64)|g0&eG<<(uint(eH)%64)|(g0&eI<<(uint(eJ)%64)|g0&eK<<(uint(eL)%64))|(int64(uint64(gZ)>>(uint(eL)%64))&eK|int64(uint64(gZ)>>(uint(eJ)%64))&eI|(int64(uint64(gZ)>>(uint(eH)%64))&eG|int64(uint64(gZ)>>(uint(eF)%64)))))*gY, int64(23))
O:
	g1 = cK ^ 255
	jx = 56
	jy = 65280
	jz = 40
	jA = 16711680
	jB = 24
	jC = 4278190080
	jD = 8
	cf = (g1<<(uint(jx)%64) | g1&jy<<(uint(jz)%64) | (g1&jA<<(uint(jB)%64) | g1&jC<<(uint(jD)%64)) | (int64(uint64(cK)>>(uint(jD)%64))&jC | int64(uint64(cK)>>(uint(jB)%64))&jA | (int64(uint64(cK)>>(uint(jz)%64))&jy | int64(uint64(cK)>>(uint(jx)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = cf<<(uint(jx)%64) | cf&jy<<(uint(jz)%64) | (cf&jA<<(uint(jB)%64) | cf&jC<<(uint(jD)%64)) | (int64(uint64(cf)>>(uint(jD)%64))&jC | int64(uint64(cf)>>(uint(jB)%64))&jA | (int64(uint64(cf)>>(uint(jz)%64))&jy | int64(uint64(cf)>>(uint(jx)%64)))) ^ g1*3278503208170049880
	a6 = *(*int64)(unsafe.Add(a, uint32(c)+536))
	e7 = 56
	e8 = 65280
	e9 = 40
	fa = 16711680
	fb = 24
	fc = 4278190080
	fd = 8
	al = *(*int64)(unsafe.Add(a, uint32(c)+528))
	cg = (al<<(uint(e7)%64) | al&e8<<(uint(e9)%64) | (al&fa<<(uint(fb)%64) | al&fc<<(uint(fd)%64)) | (int64(uint64(al)>>(uint(fd)%64))&fc | int64(uint64(al)>>(uint(fb)%64))&fa | (int64(uint64(al)>>(uint(e9)%64))&e8 | int64(uint64(al)>>(uint(e7)%64))))) * (a6 ^ -1)
	sb = base.I64_rotl((a6<<(uint(e7)%64)|a6&e8<<(uint(e9)%64)|(a6&fa<<(uint(fb)%64)|a6&fc<<(uint(fd)%64))|(int64(uint64(a6)>>(uint(fd)%64))&fc|int64(uint64(a6)>>(uint(fb)%64))&fa|(int64(uint64(a6)>>(uint(e9)%64))&e8|int64(uint64(a6)>>(uint(e7)%64)))))*al^(cg<<(uint(e7)%64)|cg&e8<<(uint(e9)%64)|(cg&fa<<(uint(fb)%64)|cg&fc<<(uint(fd)%64))|(int64(uint64(cg)>>(uint(fd)%64))&fc|int64(uint64(cg)>>(uint(fb)%64))&fa|(int64(uint64(cg)>>(uint(e9)%64))&e8|int64(uint64(cg)>>(uint(e7)%64))))), al)
	in = k4 & base.I32_wrap_i64(sb)
	o9 = 0
a3:
	mq = *(*int64)(unsafe.Add(a, uint32(o2+in)))
	sc = mq ^ int64(uint64(sb)>>25)&127*72340172838076673
	sd = (sc ^ -1) & (sc + -72340172838076673) & -9187201950435737472
	if sd == 0 {
		goto a4
	}
	jE = sd
a5:
	cX = o2 - (int32(uint32(base.I32_wrap_i64(base.I64_ctz(jE)))>>3)+in)&k4<<5
	uB = *(*int32)(unsafe.Add(a, uint32(cX+-24)))
	if x != uB {
		goto a6
	}
	uC = *(*int32)(unsafe.Add(a, uint32(cX+-28)))
	uD = m.Env.Memcmp(m, Y, uC, x)
	a = m.M
	if uD == 0 {
		goto a7
	}
a6:
	se = (jE + -1) & jE
	if se != 0 {
		jE = se
		goto a5
	}
a4:
	if mq&(mq<<1)&-9187201950435737472 != 0 {
		goto N
	}
	pa = o9 + 8
	in = (in + pa) & k4
	o9 = pa
	goto a3
a8:
	nG = *(*int32)(unsafe.Add(a, uint32(c)+404))
	nH = *(*int32)(unsafe.Add(a, uint32(c)+152))
	nI = *(*int32)(unsafe.Add(a, uint32(c)+148))
	nJ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+61)))
	hp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+60))
	if hq == 0 {
		ki = 4
		goto a9
	}
	nL = hq << 2
	nM = m.Env.Calloc(m, nL, int32(1))
	a = m.M
	if nM == 0 {
		goto ba
	}
	ki = nM
a9:
	nN = 0
	fX = *(*int32)(unsafe.Add(a, uint32(hp)+48))
	nO = int32(uint32(fX)>>6) + base.B2i32(fX&63 != nN)
	if fX != 0 {
		goto bb
	}
	kj = 8
bc:
	kk = 0
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = kk
	*(*int32)(unsafe.Add(a, uint32(c)+568)) = kk
	nR = *(*int32)(unsafe.Add(a, uint32(nJ)+16))
	if nR == kk {
		kO = l0
		kP = l1
		kQ = l2
		kR = l3
		f9 = c
		kS = fN
		kT = K
		oI = L
		kU = V
		kV = W
		kW = cn
		oJ = nN
		ga = nG
		oK = nH
		oL = nI
		oM = nK
		kX = ki
		oN = hp
		ig = hq
		oO = fX
		oP = kj
		kY = J
		goto P
	}
	nS = *(*int32)(unsafe.Add(a, uint32(nJ)+12))
	hr = l0
	hs = l1
	ht = l2
	hu = l3
	k = c
	cP = 0
	nT = fN
	nU = K
	nV = L
	hv = V
	hw = W
	hx = cn
	fY = c + 520
	hy = nG
	hz = nH
	hA = nI
	hB = nK
	fZ = ki
	O = hp
	f0 = hq
	hC = fX
	f1 = nO
	f2 = kj
	ap = nS
	hD = nS + nR<<5
	f3 = c + 512 | 4
	f4 = c + 568
	hE = J
bd:
	nW = ap + 16
	tE = *(*int32)(unsafe.Add(a, uint32(k)+440))
	if tE == -1 {
		goto be
	}
	tF = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	tG = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	Fn2379(m, k+832, k+408, tF, tG, nW)
	a = m.M
be:
	tH = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if tH == 0 {
		hS = hr
		hT = hs
		hU = ht
		hV = hu
		hW = k
		hX = cP
		hY = nT
		hZ = nU
		h0 = nV
		h1 = hv
		h2 = hw
		h3 = hx
		kJ = fY
		h4 = hy
		h5 = hz
		h6 = hA
		h7 = hB
		h8 = fZ
		h9 = O
		ia = f0
		ib = hC
		kK = f1
		ic = f2
		kL = ap
		id = hD
		kM = f3
		kN = f4
		ie = hE
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	D = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	w9 = *(*int64)(unsafe.Add(a, uint32(O)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+856)) = w9
	xa = *(*int64)(unsafe.Add(a, uint32(O)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+848)) = xa
	xb = *(*int64)(unsafe.Add(a, uint32(O)+40))
	*(*int64)(unsafe.Add(a, uint32(k)+840)) = xb
	xc = *(*int64)(unsafe.Add(a, uint32(O)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+832)) = xc
	Q = k + 832
	xd = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	mj = (xd + base.I64_extend_i32_u(D)) * 6364136223846793005
	if 8 < uint32(D) {
		goto bf
	}
	if 1 < uint32(D) {
		goto bg
	}
	ry = 0
	if D != 1 {
		jh = ry
		ji = ry
		goto t
	}
	rz = int64(*(*uint8)(unsafe.Add(a, uint32(P))))
	jh = rz
	ji = rz
t:
	gP = *(*int64)(unsafe.Add(a, uint32(Q)))
	gQ = gP ^ jh
	dE = 56
	dF = 65280
	dG = 40
	dH = 16711680
	dI = 24
	dJ = 4278190080
	dK = 8
	gR = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	gS = gR ^ ji
	bQ = (gQ<<(uint(dE)%64) | gQ&dF<<(uint(dG)%64) | (gQ&dH<<(uint(dI)%64) | gQ&dJ<<(uint(dK)%64)) | (int64(uint64(gP)>>(uint(dK)%64))&dJ | int64(uint64(gP)>>(uint(dI)%64))&dH | (int64(uint64(gP)>>(uint(dG)%64))&dF | int64(uint64(gP)>>(uint(dE)%64))))) * (gS ^ -1)
	xi = *(*int64)(unsafe.Add(a, uint32(Q)+24))
	cI = base.I64_rotl(bQ<<(uint(dE)%64)|bQ&dF<<(uint(dG)%64)|(bQ&dH<<(uint(dI)%64)|bQ&dJ<<(uint(dK)%64))|(int64(uint64(bQ)>>(uint(dK)%64))&dJ|int64(uint64(bQ)>>(uint(dI)%64))&dH|(int64(uint64(bQ)>>(uint(dG)%64))&dF|int64(uint64(bQ)>>(uint(dE)%64))))^(xi+mj)^(gS<<(uint(dE)%64)|gS&dF<<(uint(dG)%64)|(gS&dH<<(uint(dI)%64)|gS&dJ<<(uint(dK)%64))|(int64(uint64(gR)>>(uint(dK)%64))&dJ|int64(uint64(gR)>>(uint(dI)%64))&dH|(int64(uint64(gR)>>(uint(dG)%64))&dF|int64(uint64(gR)>>(uint(dE)%64)))))*gQ, int64(23))
Q:
	gT = cI ^ 255
	jj = 56
	jk = 65280
	jl = 40
	jm = 16711680
	jn = 24
	jo = 4278190080
	jp = 8
	bU = (gT<<(uint(jj)%64) | gT&jk<<(uint(jl)%64) | (gT&jm<<(uint(jn)%64) | gT&jo<<(uint(jp)%64)) | (int64(uint64(cI)>>(uint(jp)%64))&jo | int64(uint64(cI)>>(uint(jn)%64))&jm | (int64(uint64(cI)>>(uint(jl)%64))&jk | int64(uint64(cI)>>(uint(jj)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = bU<<(uint(jj)%64) | bU&jk<<(uint(jl)%64) | (bU&jm<<(uint(jn)%64) | bU&jo<<(uint(jp)%64)) | (int64(uint64(bU)>>(uint(jp)%64))&jo | int64(uint64(bU)>>(uint(jn)%64))&jm | (int64(uint64(bU)>>(uint(jl)%64))&jk | int64(uint64(bU)>>(uint(jj)%64)))) ^ gT*3278503208170049880
	f5 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aT = *(*int64)(unsafe.Add(a, uint32(k)+856))
	d6 = 56
	d7 = 65280
	d8 = 40
	d9 = 16711680
	ea = 24
	eb = 4278190080
	ec = 8
	aj = *(*int64)(unsafe.Add(a, uint32(k)+848))
	bV = (aj<<(uint(d6)%64) | aj&d7<<(uint(d8)%64) | (aj&d9<<(uint(ea)%64) | aj&eb<<(uint(ec)%64)) | (int64(uint64(aj)>>(uint(ec)%64))&eb | int64(uint64(aj)>>(uint(ea)%64))&d9 | (int64(uint64(aj)>>(uint(d8)%64))&d7 | int64(uint64(aj)>>(uint(d6)%64))))) * (aT ^ -1)
	rF = base.I64_rotl((aT<<(uint(d6)%64)|aT&d7<<(uint(d8)%64)|(aT&d9<<(uint(ea)%64)|aT&eb<<(uint(ec)%64))|(int64(uint64(aT)>>(uint(ec)%64))&eb|int64(uint64(aT)>>(uint(ea)%64))&d9|(int64(uint64(aT)>>(uint(d8)%64))&d7|int64(uint64(aT)>>(uint(d6)%64)))))*aj^(bV<<(uint(d6)%64)|bV&d7<<(uint(d8)%64)|(bV&d9<<(uint(ea)%64)|bV&eb<<(uint(ec)%64))|(int64(uint64(bV)>>(uint(ec)%64))&eb|int64(uint64(bV)>>(uint(ea)%64))&d9|(int64(uint64(bV)>>(uint(d8)%64))&d7|int64(uint64(bV)>>(uint(d6)%64))))), aj)
	hG = *(*int32)(unsafe.Add(a, uint32(O)))
	hH = f5 & base.I32_wrap_i64(rF)
	n2 = 0
bh:
	mk = *(*int64)(unsafe.Add(a, uint32(hG+hH)))
	rG = mk ^ int64(uint64(rF)>>25)&127*72340172838076673
	rH = (rG ^ -1) & (rG + -72340172838076673) & -9187201950435737472
	if rH == 0 {
		goto bi
	}
	jq = rH
bj:
	kl = hG + (0-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(jq)))>>3)+hH)&f5)*136
	tI = *(*int32)(unsafe.Add(a, uint32(kl+-128)))
	if D != tI {
		goto bk
	}
	tJ = *(*int32)(unsafe.Add(a, uint32(kl+-132)))
	tK = m.Env.Memcmp(m, P, tJ, D)
	a = m.M
	if tK == 0 {
		goto bl
	}
bk:
	rI = (jq + -1) & jq
	if rI != 0 {
		jq = rI
		goto bj
	}
bi:
	if mk&(mk<<1)&-9187201950435737472 != 0 {
		hS = hr
		hT = hs
		hU = ht
		hV = hu
		hW = k
		hX = cP
		hY = f5
		hZ = hG
		h0 = P
		h1 = hv
		h2 = hw
		h3 = hx
		kJ = fY
		h4 = hy
		h5 = hz
		h6 = hA
		h7 = hB
		h8 = fZ
		h9 = O
		ia = f0
		ib = hC
		kK = f1
		ic = f2
		kL = ap
		id = hD
		kM = f3
		kN = f4
		ie = hE
		goto s
	}
	n3 = n2 + 8
	hH = (hH + n3) & f5
	n2 = n3
	goto bh
bm:
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if cp != 0 {
		goto bn
	}
	kg = 1
R:
	kh = m.Env.Malloc(m, int32(72))
	a = m.M
	if kh == 0 {
		goto bo
	}
	nE = c + 144
	Fn2181(m, nE, l2)
	a = m.M
	nF = c + 512
	Fn2182(m, nF, nE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+568)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+544)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+540)) = cp
	*(*int32)(unsafe.Add(a, uint32(c)+536)) = kg
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = cp
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = -2147483636
	base.MemoryCopy(m, kh, nF, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = kh
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	q6 = l3
	gH = c
	i2 = an
	q7 = V
	q8 = W
	q9 = cn
	goto I
aH:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	an = m.Env.PyDict_New(m)
	a = m.M
	if an == 0 {
		goto bp
	}
	mC = 0
	if mu == 255 {
		goto bq
	}
	mD = mu
br:
	switch mD & 255 {
	default:
	case 1:
		cM = fO
		jR = mC
		jS = 1
		jT = mC
		fP = J
		fQ = J
		goto S
	case 2:
		goto bs
	}
	mE = m.Env.PyDict_New(m)
	a = m.M
	if mE == 0 {
		goto bt
	}
	mF = 0
	mG = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if mG != 0 {
		goto bu
	}
	mH = mF
bv:
	mI = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if mI != 0 {
		goto bw
	}
	mJ = 0
bx:
	cM = mE
	jR = 0
	jS = mF
	jT = 2
	fP = mH
	fQ = mJ
S:
	mK = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < mK {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = mK + 1
by:
	V = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = an
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+36)))
	mL = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+36)) = uint8(mL)
	mM = m.Env.PySet_New(m, mL)
	a = m.M
	if mM != 0 {
		goto bz
	}
	g8 = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if g8 == 0 {
		goto bA
	}
	sI = m.G1
	sJ = *(*int32)(unsafe.Add(a, uint32(g8)+4))
	sK = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[21])))
	if sK == 2 {
		goto bB
	}
	Fn187(m, c+911)
	a = m.M
bB:
	sL = m.G1
	sM = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[22])))
	if sJ == sM {
		goto bC
	}
	g9 = c + 112
	mN = 0
	sN = m.G0
	mO = 48
	t = sN - mO
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = g8
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+8)) = uint8(mN)
	*(*uint8)(unsafe.Add(a, uint32(t)+36)) = uint8(mN)
	sO = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+47)) = uint8(sO)
	Fn3039(m, t+36, t+47)
	a = m.M
	wE = *(*int64)(unsafe.Add(a, uint32(t)+32))
	*(*int64)(unsafe.Add(a, uint32(g9)+24)) = wE
	wF = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(g9)+16)) = wF
	wG = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(g9)+8)) = wG
	wH = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(g9))) = wH
	m.G0 = t + mO
bD:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ha = c + 112
	wI = *(*int64)(unsafe.Add(a, uint32(ha)))
	*(*int64)(unsafe.Add(a, uint32(c)+516)) = wI
	wJ = *(*int64)(unsafe.Add(a, uint32(c)+512))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = wJ
	wK = *(*int64)(unsafe.Add(a, uint32(ha)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+524)) = wK
	wL = *(*int64)(unsafe.Add(a, uint32(c)+520))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = wL
	wM = *(*int64)(unsafe.Add(a, uint32(ha)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+532)) = wM
	wN = *(*int64)(unsafe.Add(a, uint32(c)+528))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = wN
	wO = *(*int64)(unsafe.Add(a, uint32(ha)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+540)) = wO
	wP = *(*int64)(unsafe.Add(a, uint32(c)+536))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = wP
	sP = *(*int32)(unsafe.Add(a, uint32(c)+544))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = sP
	if jS != 0 {
		goto u
	}
	mP = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < mP {
		goto u
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = mQ
	if mQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
u:
	mR = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < mR {
		at = l3
		ad = c
		cF = V
		cG = W
		goto b
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = mS
	if mS != 0 {
		at = l3
		ad = c
		cF = V
		cG = W
		goto b
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	at = l3
	ad = c
	cF = V
	cG = W
	goto b
G:
	if jP&1 != 0 {
		goto bE
	}
	mA = 2
bF:
	mB = mA
	goto H
aF:
	fO = sH
	goto aG
bE:
	mA = 3
	goto bF
bp:
	tC = m.G1
	Fn167(m, tC+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	tB = m.G1
	Fn167(m, tB+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	jQ = 1
	cM = fO
	jR = jQ
	jS = jQ
	jT = jQ
	fP = J
	fQ = J
	goto S
bq:
	mD = fN
	goto br
bu:
	mH = mG + 8
	goto bv
bw:
	mJ = mI + 8
	goto bx
bC:
	Fn193(m, g8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	*(*uint8)(unsafe.Add(a, uint32(c)+61)) = uint8(mB)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = an
	mT = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = mT
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = mM
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cM
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fP
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fQ
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = jT
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = mT
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 34359738368
	sQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+90)))
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(sQ)
	cn = c + 32
	sR = *(*int32)(unsafe.Add(a, uint32(l2)))
	if sR != -2147483641 {
		goto bm
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	mU = 0
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = mU
	*(*int32)(unsafe.Add(a, uint32(c)+772)) = mU
	if uint32(cN) < 17 {
		goto T
	}
	Fn2377(m, c+8, c+512, cN)
	a = m.M
	jU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if jU == -1 {
		goto T
	}
	if jU != 0 {
		goto bG
	}
	mV = m.G1
	Fn217(m, mV+201954, 35, mV+523536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	Fn189(m, c+112)
	a = m.M
	goto bD
bG:
	tA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn2746(m, tA, jU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	base.MemoryCopy(m, c+144, c+512, int32(264))
	sS = *(*int32)(unsafe.Add(a, uint32(c)+148))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+404))
	sT = base.B2i32(16 < uint32(ao))
	if 16 < uint32(ao) {
		goto bH
	}
	jV = ao
bI:
	if uint32(jV) < uint32(cN) {
		goto bJ
	}
	if 16 < uint32(ao) {
		goto bK
	}
	mW = 260
bL:
	mX = c + 144 + mW
	sU = *(*int32)(unsafe.Add(a, uint32(mX)))
	if uint32(sU) <= uint32(cN) {
		K = fP
		L = fQ
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(mX))) = cN
	K = fP
	L = fQ
g:
	tc = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[3])))
	if nk != 0 {
		j9 = nk
		goto bM
	}
	td = Fn267(m)
	a = m.M
	j9 = td
bM:
	te = m.G1
	tf = *(*int32)(unsafe.Add(a, uint32(j9)+4))
	tg = *(*int32)(unsafe.Add(a, uint32(j9)))
	nl = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[4])))
	if nl != 0 {
		co = nl
		goto bN
	}
	th = Fn268(m)
	a = m.M
	co = th
bN:
	ti = *(*int32)(unsafe.Add(a, uint32(tf)+12))
	tj = m.T0[ti].(func(*base.Module, int32) int32)(m, tg)
	a = m.M
	if jR != 0 {
		nn = -1
		goto bO
	}
	*(*int64)(unsafe.Add(a, uint32(c)+460)) = 0
	nm = 0
	*(*int32)(unsafe.Add(a, uint32(c)+456)) = nm
	*(*int64)(unsafe.Add(a, uint32(c)+444)) = 4
	tk = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+452)) = tk + 206480
	gI = *(*int64)(unsafe.Add(a, uint32(co+8)))
	gJ = gI ^ base.I64_extend_i32_u(tj)
	d = 56
	e = 65280
	f = 40
	g = 16711680
	h = 24
	i = 4278190080
	j = 8
	av = -6364136223846793006
	bx = (gJ<<(uint(d)%64) | gJ&e<<(uint(f)%64) | (gJ&g<<(uint(h)%64) | gJ&i<<(uint(j)%64)) | (int64(uint64(gI)>>(uint(j)%64))&i | int64(uint64(gI)>>(uint(h)%64))&g | (int64(uint64(gI)>>(uint(f)%64))&e | int64(uint64(gI)>>(uint(d)%64))))) * av
	aw = 3278503208170049880
	i4 = bx<<(uint(d)%64) | bx&e<<(uint(f)%64) | (bx&g<<(uint(h)%64) | bx&i<<(uint(j)%64)) | (int64(uint64(bx)>>(uint(j)%64))&i | int64(uint64(bx)>>(uint(h)%64))&g | (int64(uint64(bx)>>(uint(f)%64))&e | int64(uint64(bx)>>(uint(d)%64)))) ^ gJ*aw
	ri = *(*int64)(unsafe.Add(a, uint32(co)+56))
	ax = i4 ^ ri
	by = (ax<<(uint(d)%64) | ax&e<<(uint(f)%64) | (ax&g<<(uint(h)%64) | ax&i<<(uint(j)%64)) | (int64(uint64(ax)>>(uint(j)%64))&i | int64(uint64(ax)>>(uint(h)%64))&g | (int64(uint64(ax)>>(uint(f)%64))&e | int64(uint64(ax)>>(uint(d)%64))))) * av
	rj = *(*int64)(unsafe.Add(a, uint32(co)+32))
	ay = ax*aw ^ (by<<(uint(d)%64) | by&e<<(uint(f)%64) | (by&g<<(uint(h)%64) | by&i<<(uint(j)%64)) | (int64(uint64(by)>>(uint(j)%64))&i | int64(uint64(by)>>(uint(h)%64))&g | (int64(uint64(by)>>(uint(f)%64))&e | int64(uint64(by)>>(uint(d)%64))))) ^ rj
	bz = (ay<<(uint(d)%64) | ay&e<<(uint(f)%64) | (ay&g<<(uint(h)%64) | ay&i<<(uint(j)%64)) | (int64(uint64(ay)>>(uint(j)%64))&i | int64(uint64(ay)>>(uint(h)%64))&g | (int64(uint64(ay)>>(uint(f)%64))&e | int64(uint64(ay)>>(uint(d)%64))))) * av
	ae = bz<<(uint(d)%64) | bz&e<<(uint(f)%64) | (bz&g<<(uint(h)%64) | bz&i<<(uint(j)%64)) | (int64(uint64(bz)>>(uint(j)%64))&i | int64(uint64(bz)>>(uint(h)%64))&g | (int64(uint64(bz)>>(uint(f)%64))&e | int64(uint64(bz)>>(uint(d)%64)))) ^ ay*aw
	az = *(*int64)(unsafe.Add(a, uint32(co)))
	i5 = az ^ -1
	bA = (ae<<(uint(d)%64) | ae&e<<(uint(f)%64) | (ae&g<<(uint(h)%64) | ae&i<<(uint(j)%64)) | (int64(uint64(ae)>>(uint(j)%64))&i | int64(uint64(ae)>>(uint(h)%64))&g | (int64(uint64(ae)>>(uint(f)%64))&e | int64(uint64(ae)>>(uint(d)%64))))) * i5
	i6 = az<<(uint(d)%64) | az&e<<(uint(f)%64) | (az&g<<(uint(h)%64) | az&i<<(uint(j)%64)) | (int64(uint64(az)>>(uint(j)%64))&i | int64(uint64(az)>>(uint(h)%64))&g | (int64(uint64(az)>>(uint(f)%64))&e | int64(uint64(az)>>(uint(d)%64))))
	*(*int64)(unsafe.Add(a, uint32(c)+432)) = base.I64_rotl(bA<<(uint(d)%64)|bA&e<<(uint(f)%64)|(bA&g<<(uint(h)%64)|bA&i<<(uint(j)%64))|(int64(uint64(bA)>>(uint(j)%64))&i|int64(uint64(bA)>>(uint(h)%64))&g|(int64(uint64(bA)>>(uint(f)%64))&e|int64(uint64(bA)>>(uint(d)%64))))^ae*i6, ae)
	rk = *(*int64)(unsafe.Add(a, uint32(co)+48))
	aA = i4 ^ rk
	bB = (aA<<(uint(d)%64) | aA&e<<(uint(f)%64) | (aA&g<<(uint(h)%64) | aA&i<<(uint(j)%64)) | (int64(uint64(aA)>>(uint(j)%64))&i | int64(uint64(aA)>>(uint(h)%64))&g | (int64(uint64(aA)>>(uint(f)%64))&e | int64(uint64(aA)>>(uint(d)%64))))) * av
	rl = *(*int64)(unsafe.Add(a, uint32(co)+40))
	aB = aA*aw ^ (bB<<(uint(d)%64) | bB&e<<(uint(f)%64) | (bB&g<<(uint(h)%64) | bB&i<<(uint(j)%64)) | (int64(uint64(bB)>>(uint(j)%64))&i | int64(uint64(bB)>>(uint(h)%64))&g | (int64(uint64(bB)>>(uint(f)%64))&e | int64(uint64(bB)>>(uint(d)%64))))) ^ rl
	bC = (aB<<(uint(d)%64) | aB&e<<(uint(f)%64) | (aB&g<<(uint(h)%64) | aB&i<<(uint(j)%64)) | (int64(uint64(aB)>>(uint(j)%64))&i | int64(uint64(aB)>>(uint(h)%64))&g | (int64(uint64(aB)>>(uint(f)%64))&e | int64(uint64(aB)>>(uint(d)%64))))) * av
	af = bC<<(uint(d)%64) | bC&e<<(uint(f)%64) | (bC&g<<(uint(h)%64) | bC&i<<(uint(j)%64)) | (int64(uint64(bC)>>(uint(j)%64))&i | int64(uint64(bC)>>(uint(h)%64))&g | (int64(uint64(bC)>>(uint(f)%64))&e | int64(uint64(bC)>>(uint(d)%64)))) ^ aB*aw
	bD = (af<<(uint(d)%64) | af&e<<(uint(f)%64) | (af&g<<(uint(h)%64) | af&i<<(uint(j)%64)) | (int64(uint64(af)>>(uint(j)%64))&i | int64(uint64(af)>>(uint(h)%64))&g | (int64(uint64(af)>>(uint(f)%64))&e | int64(uint64(af)>>(uint(d)%64))))) * i5
	*(*int64)(unsafe.Add(a, uint32(c)+424)) = base.I64_rotl(bD<<(uint(d)%64)|bD&e<<(uint(f)%64)|(bD&g<<(uint(h)%64)|bD&i<<(uint(j)%64))|(int64(uint64(bD)>>(uint(j)%64))&i|int64(uint64(bD)>>(uint(h)%64))&g|(int64(uint64(bD)>>(uint(f)%64))&e|int64(uint64(bD)>>(uint(d)%64))))^af*i6, af)
	aC = i4 ^ rl
	bE = (aC<<(uint(d)%64) | aC&e<<(uint(f)%64) | (aC&g<<(uint(h)%64) | aC&i<<(uint(j)%64)) | (int64(uint64(aC)>>(uint(j)%64))&i | int64(uint64(aC)>>(uint(h)%64))&g | (int64(uint64(aC)>>(uint(f)%64))&e | int64(uint64(aC)>>(uint(d)%64))))) * av
	aD = ri ^ (aC*aw ^ (bE<<(uint(d)%64) | bE&e<<(uint(f)%64) | (bE&g<<(uint(h)%64) | bE&i<<(uint(j)%64)) | (int64(uint64(bE)>>(uint(j)%64))&i | int64(uint64(bE)>>(uint(h)%64))&g | (int64(uint64(bE)>>(uint(f)%64))&e | int64(uint64(bE)>>(uint(d)%64))))))
	bF = (aD<<(uint(d)%64) | aD&e<<(uint(f)%64) | (aD&g<<(uint(h)%64) | aD&i<<(uint(j)%64)) | (int64(uint64(aD)>>(uint(j)%64))&i | int64(uint64(aD)>>(uint(h)%64))&g | (int64(uint64(aD)>>(uint(f)%64))&e | int64(uint64(aD)>>(uint(d)%64))))) * av
	ag = bF<<(uint(d)%64) | bF&e<<(uint(f)%64) | (bF&g<<(uint(h)%64) | bF&i<<(uint(j)%64)) | (int64(uint64(bF)>>(uint(j)%64))&i | int64(uint64(bF)>>(uint(h)%64))&g | (int64(uint64(bF)>>(uint(f)%64))&e | int64(uint64(bF)>>(uint(d)%64)))) ^ aD*aw
	bG = (ag<<(uint(d)%64) | ag&e<<(uint(f)%64) | (ag&g<<(uint(h)%64) | ag&i<<(uint(j)%64)) | (int64(uint64(ag)>>(uint(j)%64))&i | int64(uint64(ag)>>(uint(h)%64))&g | (int64(uint64(ag)>>(uint(f)%64))&e | int64(uint64(ag)>>(uint(d)%64))))) * i5
	*(*int64)(unsafe.Add(a, uint32(c)+416)) = base.I64_rotl(bG<<(uint(d)%64)|bG&e<<(uint(f)%64)|(bG&g<<(uint(h)%64)|bG&i<<(uint(j)%64))|(int64(uint64(bG)>>(uint(j)%64))&i|int64(uint64(bG)>>(uint(h)%64))&g|(int64(uint64(bG)>>(uint(f)%64))&e|int64(uint64(bG)>>(uint(d)%64))))^ag*i6, ag)
	aE = i4 ^ rj
	bH = (aE<<(uint(d)%64) | aE&e<<(uint(f)%64) | (aE&g<<(uint(h)%64) | aE&i<<(uint(j)%64)) | (int64(uint64(aE)>>(uint(j)%64))&i | int64(uint64(aE)>>(uint(h)%64))&g | (int64(uint64(aE)>>(uint(f)%64))&e | int64(uint64(aE)>>(uint(d)%64))))) * av
	aF = rk ^ (aE*aw ^ (bH<<(uint(d)%64) | bH&e<<(uint(f)%64) | (bH&g<<(uint(h)%64) | bH&i<<(uint(j)%64)) | (int64(uint64(bH)>>(uint(j)%64))&i | int64(uint64(bH)>>(uint(h)%64))&g | (int64(uint64(bH)>>(uint(f)%64))&e | int64(uint64(bH)>>(uint(d)%64))))))
	bI = (aF<<(uint(d)%64) | aF&e<<(uint(f)%64) | (aF&g<<(uint(h)%64) | aF&i<<(uint(j)%64)) | (int64(uint64(aF)>>(uint(j)%64))&i | int64(uint64(aF)>>(uint(h)%64))&g | (int64(uint64(aF)>>(uint(f)%64))&e | int64(uint64(aF)>>(uint(d)%64))))) * av
	ah = bI<<(uint(d)%64) | bI&e<<(uint(f)%64) | (bI&g<<(uint(h)%64) | bI&i<<(uint(j)%64)) | (int64(uint64(bI)>>(uint(j)%64))&i | int64(uint64(bI)>>(uint(h)%64))&g | (int64(uint64(bI)>>(uint(f)%64))&e | int64(uint64(bI)>>(uint(d)%64)))) ^ aF*aw
	bJ = (ah<<(uint(d)%64) | ah&e<<(uint(f)%64) | (ah&g<<(uint(h)%64) | ah&i<<(uint(j)%64)) | (int64(uint64(ah)>>(uint(j)%64))&i | int64(uint64(ah)>>(uint(h)%64))&g | (int64(uint64(ah)>>(uint(f)%64))&e | int64(uint64(ah)>>(uint(d)%64))))) * i5
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = base.I64_rotl(bJ<<(uint(d)%64)|bJ&e<<(uint(f)%64)|(bJ&g<<(uint(h)%64)|bJ&i<<(uint(j)%64))|(int64(uint64(bJ)>>(uint(j)%64))&i|int64(uint64(bJ)>>(uint(h)%64))&g|(int64(uint64(bJ)>>(uint(f)%64))&e|int64(uint64(bJ)>>(uint(d)%64))))^ah*i6, ah)
	nn = nm
bO:
	*(*int32)(unsafe.Add(a, uint32(c)+440)) = nn
	tl = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch tl {
	default:
	case 1:
		goto aZ
	case 2:
		goto a8
	}
	no = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	np = *(*int32)(unsafe.Add(a, uint32(no)+16))
	if np == 0 {
		n = l0
		cv = l1
		cZ = l2
		s = l3
		b = c
		cw = fN
		c0 = K
		cx = L
		y = V
		z = W
		F = cn
		c1 = J
		goto e
	}
	nq = *(*int32)(unsafe.Add(a, uint32(no)+12))
	ka = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	kb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	wQ = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	wR = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	wS = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	wT = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	tm = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	fU = nq
	nr = K
	kc = L
bP:
	ns = fU + 16
	w = *(*int32)(unsafe.Add(a, uint32(fU)+8))
	X = *(*int32)(unsafe.Add(a, uint32(fU)+4))
	if tm == 0 {
		ke = nr
		kf = kc
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(c)+536)) = wS
	*(*int64)(unsafe.Add(a, uint32(c)+528)) = wT
	*(*int64)(unsafe.Add(a, uint32(c)+520)) = wQ
	*(*int64)(unsafe.Add(a, uint32(c)+512)) = wR
	N = c + 512
	wU = *(*int64)(unsafe.Add(a, uint32(N)+16))
	mh = (wU + base.I64_extend_i32_u(w)) * 6364136223846793005
	if 8 < uint32(w) {
		goto bQ
	}
	if 1 < uint32(w) {
		goto bR
	}
	rm = 0
	if w != 1 {
		i7 = rm
		i8 = rm
		goto v
	}
	rn = int64(*(*uint8)(unsafe.Add(a, uint32(X))))
	i7 = rn
	i8 = rn
v:
	gK = *(*int64)(unsafe.Add(a, uint32(N)))
	gL = gK ^ i7
	c5 = 56
	c6 = 65280
	c7 = 40
	c8 = 16711680
	c9 = 24
	da = 4278190080
	db = 8
	gM = *(*int64)(unsafe.Add(a, uint32(N)+8))
	gN = gM ^ i8
	bK = (gL<<(uint(c5)%64) | gL&c6<<(uint(c7)%64) | (gL&c8<<(uint(c9)%64) | gL&da<<(uint(db)%64)) | (int64(uint64(gK)>>(uint(db)%64))&da | int64(uint64(gK)>>(uint(c9)%64))&c8 | (int64(uint64(gK)>>(uint(c7)%64))&c6 | int64(uint64(gK)>>(uint(c5)%64))))) * (gN ^ -1)
	wZ = *(*int64)(unsafe.Add(a, uint32(N)+24))
	cH = base.I64_rotl(bK<<(uint(c5)%64)|bK&c6<<(uint(c7)%64)|(bK&c8<<(uint(c9)%64)|bK&da<<(uint(db)%64))|(int64(uint64(bK)>>(uint(db)%64))&da|int64(uint64(bK)>>(uint(c9)%64))&c8|(int64(uint64(bK)>>(uint(c7)%64))&c6|int64(uint64(bK)>>(uint(c5)%64))))^(wZ+mh)^(gN<<(uint(c5)%64)|gN&c6<<(uint(c7)%64)|(gN&c8<<(uint(c9)%64)|gN&da<<(uint(db)%64))|(int64(uint64(gM)>>(uint(db)%64))&da|int64(uint64(gM)>>(uint(c9)%64))&c8|(int64(uint64(gM)>>(uint(c7)%64))&c6|int64(uint64(gM)>>(uint(c5)%64)))))*gL, int64(23))
V:
	gO = cH ^ 255
	i9 = 56
	ja = 65280
	jb = 40
	jc = 16711680
	jd = 24
	je = 4278190080
	jf = 8
	bO = (gO<<(uint(i9)%64) | gO&ja<<(uint(jb)%64) | (gO&jc<<(uint(jd)%64) | gO&je<<(uint(jf)%64)) | (int64(uint64(cH)>>(uint(jf)%64))&je | int64(uint64(cH)>>(uint(jd)%64))&jc | (int64(uint64(cH)>>(uint(jb)%64))&ja | int64(uint64(cH)>>(uint(i9)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = bO<<(uint(i9)%64) | bO&ja<<(uint(jb)%64) | (bO&jc<<(uint(jd)%64) | bO&je<<(uint(jf)%64)) | (int64(uint64(bO)>>(uint(jf)%64))&je | int64(uint64(bO)>>(uint(jd)%64))&jc | (int64(uint64(bO)>>(uint(jb)%64))&ja | int64(uint64(bO)>>(uint(i9)%64)))) ^ gO*3278503208170049880
	aM = *(*int64)(unsafe.Add(a, uint32(c)+536))
	dx = 56
	dy = 65280
	dz = 40
	dA = 16711680
	dB = 24
	dC = 4278190080
	dD = 8
	ai = *(*int64)(unsafe.Add(a, uint32(c)+528))
	bP = (ai<<(uint(dx)%64) | ai&dy<<(uint(dz)%64) | (ai&dA<<(uint(dB)%64) | ai&dC<<(uint(dD)%64)) | (int64(uint64(ai)>>(uint(dD)%64))&dC | int64(uint64(ai)>>(uint(dB)%64))&dA | (int64(uint64(ai)>>(uint(dz)%64))&dy | int64(uint64(ai)>>(uint(dx)%64))))) * (aM ^ -1)
	rt = base.I64_rotl((aM<<(uint(dx)%64)|aM&dy<<(uint(dz)%64)|(aM&dA<<(uint(dB)%64)|aM&dC<<(uint(dD)%64))|(int64(uint64(aM)>>(uint(dD)%64))&dC|int64(uint64(aM)>>(uint(dB)%64))&dA|(int64(uint64(aM)>>(uint(dz)%64))&dy|int64(uint64(aM)>>(uint(dx)%64)))))*ai^(bP<<(uint(dx)%64)|bP&dy<<(uint(dz)%64)|(bP&dA<<(uint(dB)%64)|bP&dC<<(uint(dD)%64))|(int64(uint64(bP)>>(uint(dD)%64))&dC|int64(uint64(bP)>>(uint(dB)%64))&dA|(int64(uint64(bP)>>(uint(dz)%64))&dy|int64(uint64(bP)>>(uint(dx)%64))))), ai)
	fV = kb & base.I32_wrap_i64(rt)
	ny = kc
	nz = 0
bS:
	mi = *(*int64)(unsafe.Add(a, uint32(ka+fV)))
	ru = mi ^ int64(uint64(rt)>>25)&127*72340172838076673
	rv = (ru ^ -1) & (ru + -72340172838076673) & -9187201950435737472
	if rv == 0 {
		kd = ny
		goto bT
	}
	jg = rv
bU:
	fW = ka - (int32(uint32(base.I32_wrap_i64(base.I64_ctz(jg)))>>3)+fV)&kb<<4
	tn = *(*int32)(unsafe.Add(a, uint32(fW+-8)))
	if w != tn {
		goto bV
	}
	to = *(*int32)(unsafe.Add(a, uint32(fW+-12)))
	tp = m.Env.Memcmp(m, X, to, w)
	a = m.M
	if tp == 0 {
		goto bW
	}
bV:
	rw = (jg + -1) & jg
	if rw != 0 {
		jg = rw
		goto bU
	}
	kd = fW
bT:
	if mi&(mi<<1)&-9187201950435737472 != 0 {
		ke = fV
		kf = kd
		goto U
	}
	nA = nz + 8
	fV = (fV + nA) & kb
	ny = kd
	nz = nA
	goto bS
bX:
	tz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn2746(m, tz, jX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	if 16 < uint32(ao) {
		goto bY
	}
	mY = 16
bZ:
	sV = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if 16 < uint32(ao) {
		goto b0
	}
	hb = ao
b1:
	hc = cN - jV
	if uint32(hc) <= uint32(mY-hb) {
		hd = ao
		goto W
	}
	jW = hb + hc
	if uint32(jW) < uint32(hb) {
		goto X
	}
	mZ = 0
	m0 = jW - base.B2i32(jW != mZ)
	if m0 < mZ {
		goto X
	}
	Fn2377(m, c, c+144, int32(1)<<(uint(32-base.I32_clz(m0))%32))
	a = m.M
	jX = *(*int32)(unsafe.Add(a, uint32(c)))
	if jX == -1 {
		goto b2
	}
	if jX != 0 {
		goto bX
	}
X:
	m1 = m.G1
	Fn217(m, m1+201954, 35, m1+523536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	jV = sS
	goto bI
bK:
	mW = 4
	goto bL
W:
	cO = c + 404
	be = c + 148
	if 17 <= uint32(hd) {
		goto b3
	}
	m2 = be
	fR = hd
	he = 16
	jY = cO
b4:
	if uint32(he) <= uint32(fR) {
		j2 = hc
		m5 = fR
		goto b5
	}
	jZ = hc
	j0 = fR<<4 + m2 + 8
	j1 = fR
b6:
	if jZ == 0 {
		goto b7
	}
	sZ = 0
	*(*uint8)(unsafe.Add(a, uint32(j0))) = uint8(sZ)
	m3 = jZ + -1
	m4 = j1 + 1
	if he != m4 {
		jZ = m3
		j0 = j0 + 16
		j1 = m4
		goto b6
	}
	j2 = m3
	m5 = he
b5:
	*(*int32)(unsafe.Add(a, uint32(jY))) = m5
	if j2 == 0 {
		K = be
		L = cO
		goto g
	}
	j3 = j2
Y:
	hf = j3 + -1
	hg = *(*int32)(unsafe.Add(a, uint32(c)+404))
	if 16 < uint32(hg) {
		goto b8
	}
	if hg != 16 {
		nb = hg
		j6 = cO
		nc = be
		goto Z
	}
	j4 = c + 144
	s0 = m.G0
	fS = s0 - 16
	m.G0 = fS
	m6 = *(*int32)(unsafe.Add(a, uint32(j4)+260))
	if uint32(m6) < 17 {
		m8 = m6
		goto b9
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(j4)+4))
	if m7 < 0 {
		goto ca
	}
	m8 = m7
b9:
	Fn2377(m, fS+8, j4, int32(1)<<(uint(32-base.I32_clz(m8))%32))
	a = m.M
	j5 = *(*int32)(unsafe.Add(a, uint32(fS)+8))
	if j5 == -1 {
		goto cb
	}
	if j5 != 0 {
		goto cc
	}
	m9 = m.G1
	Fn296(m, m9+201954, 17, m9+523536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	mY = ao
	goto bZ
b0:
	hb = sV
	goto b1
b2:
	sW = *(*int32)(unsafe.Add(a, uint32(c)+404))
	hd = sW
	goto W
b3:
	sX = *(*int32)(unsafe.Add(a, uint32(c)+148))
	sY = *(*int32)(unsafe.Add(a, uint32(c)+152))
	m2 = sY
	fR = sX
	he = hd
	jY = be
	goto b4
b7:
	*(*int32)(unsafe.Add(a, uint32(jY))) = j1
	K = be
	L = cO
	goto g
b8:
	nd = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if nd != hg {
		nj = nd
		goto aa
	}
	j7 = c + 144
	s6 = m.G0
	fT = s6 - 16
	m.G0 = fT
	ne = *(*int32)(unsafe.Add(a, uint32(j7)+260))
	if uint32(ne) < 17 {
		ng = ne
		goto cd
	}
	nf = *(*int32)(unsafe.Add(a, uint32(j7)+4))
	if nf < 0 {
		goto ce
	}
	ng = nf
cd:
	Fn2377(m, fT+8, j7, int32(1)<<(uint(32-base.I32_clz(ng))%32))
	a = m.M
	j8 = *(*int32)(unsafe.Add(a, uint32(fT)+8))
	if j8 == -1 {
		goto cf
	}
	if j8 != 0 {
		goto cg
	}
	nh = m.G1
	Fn296(m, nh+201954, 17, nh+523536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	s4 = 0
	*(*uint8)(unsafe.Add(a, uint32(nc+nb<<4)+8)) = uint8(s4)
	s5 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = s5 + 1
	if hf != 0 {
		j3 = hf
		goto Y
	}
	K = be
	L = cO
	goto g
ch:
	s2 = *(*int32)(unsafe.Add(a, uint32(c)+148))
	s3 = *(*int32)(unsafe.Add(a, uint32(c)+152))
	nb = s2
	j6 = be
	nc = s3
	goto Z
cc:
	s1 = *(*int32)(unsafe.Add(a, uint32(fS)+12))
	Fn194(m, j5, s1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ca:
	na = m.G1
	Fn191(m, na+201954, 17, na+523796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cb:
	m.G0 = fS + 16
	goto ch
aa:
	s9 = *(*int32)(unsafe.Add(a, uint32(c)+152))
	ta = 0
	*(*uint8)(unsafe.Add(a, uint32(s9+nj<<4)+8)) = uint8(ta)
	tb = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = tb + 1
	if hf != 0 {
		j3 = hf
		goto Y
	}
	K = be
	L = cO
	goto g
ci:
	s8 = *(*int32)(unsafe.Add(a, uint32(c)+148))
	nj = s8
	goto aa
cg:
	s7 = *(*int32)(unsafe.Add(a, uint32(fT)+12))
	Fn194(m, j8, s7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	ni = m.G1
	Fn191(m, ni+201954, 17, ni+523796)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	m.G0 = fT + 16
	goto ci
w:
	nD = fU + 32
	if nD != nq+np<<5 {
		fU = nD
		nr = hm
		kc = hn
		goto bP
	}
	n = l0
	cv = l1
	cZ = l2
	s = l3
	b = c
	cw = ka
	c0 = hm
	cx = hn
	y = V
	z = W
	F = cn
	c1 = J
	goto e
cj:
	Fn2379(m, c+512, c+408, X, w, ns)
	a = m.M
	hm = ke
	hn = kf
	goto w
ck:
	tv = m.G1
	tw = m.G0
	nC = 32
	bf = tw - nC
	m.G0 = bf
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = hk
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = hi
	tx = m.G2
	rx = base.I64_extend_i32_u(tx+nC) << 32
	*(*int64)(unsafe.Add(a, uint32(bf)+24)) = rx | base.I64_extend_i32_u(bf+8)
	*(*int64)(unsafe.Add(a, uint32(bf)+16)) = rx | base.I64_extend_i32_u(bf+12)
	ty = m.G1
	Fn217(m, ty+1375, bf+16, tv+495364)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	tu = *(*int32)(unsafe.Add(a, uint32(c)+440))
	if tu != -1 {
		goto cj
	}
	hm = ke
	hn = kf
	goto w
bQ:
	if 16 < uint32(w) {
		goto cl
	}
	w0 = *(*int64)(unsafe.Add(a, uint32(N)))
	w1 = *(*int64)(unsafe.Add(a, uint32(X)))
	aG = w0 ^ w1
	dc = 56
	dd = 65280
	de = 40
	df = 16711680
	dg = 24
	dh = 4278190080
	di = 8
	w2 = *(*int64)(unsafe.Add(a, uint32(N)+8))
	w3 = *(*int64)(unsafe.Add(a, uint32(X+w+-8)))
	aH = w2 ^ w3
	bL = (aG<<(uint(dc)%64) | aG&dd<<(uint(de)%64) | (aG&df<<(uint(dg)%64) | aG&dh<<(uint(di)%64)) | (int64(uint64(aG)>>(uint(di)%64))&dh | int64(uint64(aG)>>(uint(dg)%64))&df | (int64(uint64(aG)>>(uint(de)%64))&dd | int64(uint64(aG)>>(uint(dc)%64))))) * (aH ^ -1)
	w4 = *(*int64)(unsafe.Add(a, uint32(N)+24))
	cH = base.I64_rotl(bL<<(uint(dc)%64)|bL&dd<<(uint(de)%64)|(bL&df<<(uint(dg)%64)|bL&dh<<(uint(di)%64))|(int64(uint64(bL)>>(uint(di)%64))&dh|int64(uint64(bL)>>(uint(dg)%64))&df|(int64(uint64(bL)>>(uint(de)%64))&dd|int64(uint64(bL)>>(uint(dc)%64))))^(w4+mh)^(aH<<(uint(dc)%64)|aH&dd<<(uint(de)%64)|(aH&df<<(uint(dg)%64)|aH&dh<<(uint(di)%64))|(int64(uint64(aH)>>(uint(di)%64))&dh|int64(uint64(aH)>>(uint(dg)%64))&df|(int64(uint64(aH)>>(uint(de)%64))&dd|int64(uint64(aH)>>(uint(dc)%64)))))*aG, int64(23))
	goto V
bR:
	nt = X + w
	if !(3 < uint32(w)) {
		wV = int64(*(*uint8)(unsafe.Add(a, uint32(nt+-1))))
		wW = int64(*(*uint16)(unsafe.Add(a, uint32(X))))
		i7 = wW
		i8 = wV
		goto v
	}
	wX = int64(*(*uint32)(unsafe.Add(a, uint32(nt+-4))))
	wY = int64(*(*uint32)(unsafe.Add(a, uint32(X))))
	i7 = wY
	i8 = wX
	goto v
cl:
	ro = *(*int64)(unsafe.Add(a, uint32(N)))
	nu = X + w + -16
	w5 = *(*int64)(unsafe.Add(a, uint32(nu)))
	aI = ro ^ w5
	dj = 56
	dk = 65280
	dl = 40
	dm = 16711680
	dn = 24
	do = 4278190080
	dp = 8
	rp = *(*int64)(unsafe.Add(a, uint32(N)+8))
	w6 = *(*int64)(unsafe.Add(a, uint32(nu)+8))
	aJ = rp ^ w6
	bM = (aI<<(uint(dj)%64) | aI&dk<<(uint(dl)%64) | (aI&dm<<(uint(dn)%64) | aI&do<<(uint(dp)%64)) | (int64(uint64(aI)>>(uint(dp)%64))&do | int64(uint64(aI)>>(uint(dn)%64))&dm | (int64(uint64(aI)>>(uint(dl)%64))&dk | int64(uint64(aI)>>(uint(dj)%64))))) * (aJ ^ -1)
	rq = *(*int64)(unsafe.Add(a, uint32(N)+24))
	hh = X
	nv = w
	rr = base.I64_rotl(bM<<(uint(dj)%64)|bM&dk<<(uint(dl)%64)|(bM&dm<<(uint(dn)%64)|bM&do<<(uint(dp)%64))|(int64(uint64(bM)>>(uint(dp)%64))&do|int64(uint64(bM)>>(uint(dn)%64))&dm|(int64(uint64(bM)>>(uint(dl)%64))&dk|int64(uint64(bM)>>(uint(dj)%64))))^(rq+mh)^(aJ<<(uint(dj)%64)|aJ&dk<<(uint(dl)%64)|(aJ&dm<<(uint(dn)%64)|aJ&do<<(uint(dp)%64))|(int64(uint64(aJ)>>(uint(dp)%64))&do|int64(uint64(aJ)>>(uint(dn)%64))&dm|(int64(uint64(aJ)>>(uint(dl)%64))&dk|int64(uint64(aJ)>>(uint(dj)%64)))))*aI, int64(23))
cm:
	w7 = *(*int64)(unsafe.Add(a, uint32(hh)))
	aK = ro ^ w7
	dq = 56
	dr = 65280
	ds = 40
	dt = 16711680
	du = 24
	dv = 4278190080
	dw = 8
	w8 = *(*int64)(unsafe.Add(a, uint32(hh)+8))
	aL = rp ^ w8
	bN = (aK<<(uint(dq)%64) | aK&dr<<(uint(ds)%64) | (aK&dt<<(uint(du)%64) | aK&dv<<(uint(dw)%64)) | (int64(uint64(aK)>>(uint(dw)%64))&dv | int64(uint64(aK)>>(uint(du)%64))&dt | (int64(uint64(aK)>>(uint(ds)%64))&dr | int64(uint64(aK)>>(uint(dq)%64))))) * (aL ^ -1)
	rs = base.I64_rotl(bN<<(uint(dq)%64)|bN&dr<<(uint(ds)%64)|(bN&dt<<(uint(du)%64)|bN&dv<<(uint(dw)%64))|(int64(uint64(bN)>>(uint(dw)%64))&dv|int64(uint64(bN)>>(uint(du)%64))&dt|(int64(uint64(bN)>>(uint(ds)%64))&dr|int64(uint64(bN)>>(uint(dq)%64))))^(rr+rq)^(aL<<(uint(dq)%64)|aL&dr<<(uint(ds)%64)|(aL&dt<<(uint(du)%64)|aL&dv<<(uint(dw)%64))|(int64(uint64(aL)>>(uint(dw)%64))&dv|int64(uint64(aL)>>(uint(du)%64))&dt|(int64(uint64(aL)>>(uint(ds)%64))&dr|int64(uint64(aL)>>(uint(dq)%64)))))*aK, int64(23))
	nw = 16
	nx = nv + -16
	if uint32(nw) < uint32(nx) {
		hh = hh + nw
		nv = nx
		rr = rs
		goto cm
	}
	cH = rs
	goto V
bW:
	hi = *(*int32)(unsafe.Add(a, uint32(fW+-4)))
	tq = *(*int32)(unsafe.Add(a, uint32(c)+148))
	hj = *(*int32)(unsafe.Add(a, uint32(c)+404))
	tr = base.B2i32(16 < uint32(hj))
	if 16 < uint32(hj) {
		goto cn
	}
	hk = hj
co:
	if uint32(hk) <= uint32(hi) {
		goto ck
	}
	ts = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if 16 < uint32(hj) {
		goto cp
	}
	nB = c + 148
cq:
	hl = nB + hi<<4
	*(*int32)(unsafe.Add(a, uint32(hl)+12)) = ns
	tt = 3
	*(*uint8)(unsafe.Add(a, uint32(hl)+8)) = uint8(tt)
	*(*int32)(unsafe.Add(a, uint32(hl)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(hl))) = hi
	hm = hk
	hn = fW
	goto w
cn:
	hk = tq
	goto co
cp:
	nB = ts
	goto cq
bo:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	Fn194(m, 1, cp)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	tD = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	ho = m.Env.Malloc(m, cp)
	a = m.M
	if ho == 0 {
		goto cr
	}
	if cp == 0 {
		kg = ho
		goto R
	}
	base.MemoryCopy(m, ho, tD, cp)
	kg = ho
	goto R
ab:
	if oJ == 0 {
		goto cs
	}
	uy = *(*int32)(unsafe.Add(a, uint32(f9)+520))
	m.Env.Free(m, uy)
	a = m.M
cs:
	if oO == 0 {
		n = kO
		cv = kP
		cZ = kQ
		s = kR
		b = f9
		cw = k1
		c0 = k2
		cx = k3
		y = kU
		z = kV
		F = kW
		c1 = kY
		goto e
	}
	m.Env.Free(m, oP)
	a = m.M
	n = kO
	cv = kP
	cZ = kQ
	s = kR
	b = f9
	cw = k1
	c0 = k2
	cx = k3
	y = kU
	z = kV
	F = kW
	c1 = kY
	goto e
ac:
	m.Env.Free(m, kX)
	a = m.M
	k1 = oX
	k2 = oY
	k3 = oR
	goto ab
ba:
	Fn194(m, 4, nL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	Fn194(m, 8, nP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	nP = nO << 3
	nQ = m.Env.Calloc(m, nP, int32(1))
	a = m.M
	if nQ == 0 {
		goto ct
	}
	kj = nQ
	goto bc
P:
	if ig == 0 {
		k1 = kS
		k2 = kT
		k3 = oI
		goto ab
	}
	up = base.B2i32(16 < uint32(ga))
	if 16 < uint32(ga) {
		goto cu
	}
	oQ = f9 + 148
cv:
	if 16 < uint32(ga) {
		goto cw
	}
	kZ = ga
cx:
	uq = *(*int32)(unsafe.Add(a, uint32(oN)+56))
	oR = ig << 2
	ih = 0
	cs = uq
	ii = kS
	oS = ig * 12
	oT = kT
cy:
	if oR == ih {
		oX = ii
		oY = oT
		goto ac
	}
	ij = *(*int32)(unsafe.Add(a, uint32(kX+ih)))
	if ij == 0 {
		cW = ii
		goto i
	}
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(cs+8))))
	if oU&oM&3 == 0 {
		cW = ii
		goto i
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if uint32(kZ) <= uint32(k0) {
		goto cz
	}
	gb = oQ + k0<<4
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(gb)+8)))
	if gc == 0 {
		goto x
	}
	if gc == 1 {
		goto x
	}
	if oU&255 == 1 {
		cW = gc
		goto i
	}
	ur = *(*int32)(unsafe.Add(a, uint32(gb)+4))
	us = *(*int32)(unsafe.Add(a, uint32(cs+4)))
	if uint32(us) <= uint32(ur) {
		goto x
	}
	cW = gc
i:
	oW = oS + -12
	if oW != 0 {
		ih = ih + 4
		cs = cs + 12
		ii = cW
		oS = oW
		oT = ij
		goto cy
	}
	oX = cW
	oY = ij
	goto ac
cA:
	kO = hS
	kP = hT
	kQ = hU
	kR = hV
	f9 = hW
	kS = hY
	kT = hZ
	oI = h0
	kU = h1
	kV = h2
	kW = h3
	oJ = base.B2i32(1 < uint32(hX))
	ga = h4
	oK = h5
	oL = h6
	oM = h7
	kX = h8
	oN = h9
	ig = ia
	oO = ib
	oP = ic
	kY = ie
	goto P
s:
	oH = kL + 32
	if oH != id {
		hr = hS
		hs = hT
		ht = hU
		hu = hV
		k = hW
		cP = hX
		nT = hY
		nU = hZ
		nV = h0
		hv = h1
		hw = h2
		hx = h3
		fY = kJ
		hy = h4
		hz = h5
		hA = h6
		hB = h7
		fZ = h8
		O = h9
		f0 = ia
		hC = ib
		f1 = kK
		f2 = ic
		ap = oH
		hD = id
		f3 = kM
		f4 = kN
		hE = ie
		goto bd
	}
	goto cA
bf:
	if 16 < uint32(D) {
		goto cB
	}
	xj = *(*int64)(unsafe.Add(a, uint32(Q)))
	xk = *(*int64)(unsafe.Add(a, uint32(P)))
	aN = xj ^ xk
	dL = 56
	dM = 65280
	dN = 40
	dO = 16711680
	dP = 24
	dQ = 4278190080
	dR = 8
	xl = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	xm = *(*int64)(unsafe.Add(a, uint32(P+D+-8)))
	aO = xl ^ xm
	bR = (aN<<(uint(dL)%64) | aN&dM<<(uint(dN)%64) | (aN&dO<<(uint(dP)%64) | aN&dQ<<(uint(dR)%64)) | (int64(uint64(aN)>>(uint(dR)%64))&dQ | int64(uint64(aN)>>(uint(dP)%64))&dO | (int64(uint64(aN)>>(uint(dN)%64))&dM | int64(uint64(aN)>>(uint(dL)%64))))) * (aO ^ -1)
	xn = *(*int64)(unsafe.Add(a, uint32(Q)+24))
	cI = base.I64_rotl(bR<<(uint(dL)%64)|bR&dM<<(uint(dN)%64)|(bR&dO<<(uint(dP)%64)|bR&dQ<<(uint(dR)%64))|(int64(uint64(bR)>>(uint(dR)%64))&dQ|int64(uint64(bR)>>(uint(dP)%64))&dO|(int64(uint64(bR)>>(uint(dN)%64))&dM|int64(uint64(bR)>>(uint(dL)%64))))^(xn+mj)^(aO<<(uint(dL)%64)|aO&dM<<(uint(dN)%64)|(aO&dO<<(uint(dP)%64)|aO&dQ<<(uint(dR)%64))|(int64(uint64(aO)>>(uint(dR)%64))&dQ|int64(uint64(aO)>>(uint(dP)%64))&dO|(int64(uint64(aO)>>(uint(dN)%64))&dM|int64(uint64(aO)>>(uint(dL)%64)))))*aN, int64(23))
	goto Q
bg:
	nX = P + D
	if !(3 < uint32(D)) {
		xe = int64(*(*uint8)(unsafe.Add(a, uint32(nX+-1))))
		xf = int64(*(*uint16)(unsafe.Add(a, uint32(P))))
		jh = xf
		ji = xe
		goto t
	}
	xg = int64(*(*uint32)(unsafe.Add(a, uint32(nX+-4))))
	xh = int64(*(*uint32)(unsafe.Add(a, uint32(P))))
	jh = xh
	ji = xg
	goto t
cB:
	rA = *(*int64)(unsafe.Add(a, uint32(Q)))
	nY = P + D + -16
	xo = *(*int64)(unsafe.Add(a, uint32(nY)))
	aP = rA ^ xo
	dS = 56
	dT = 65280
	dU = 40
	dV = 16711680
	dW = 24
	dX = 4278190080
	dY = 8
	rB = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	xp = *(*int64)(unsafe.Add(a, uint32(nY)+8))
	aQ = rB ^ xp
	bS = (aP<<(uint(dS)%64) | aP&dT<<(uint(dU)%64) | (aP&dV<<(uint(dW)%64) | aP&dX<<(uint(dY)%64)) | (int64(uint64(aP)>>(uint(dY)%64))&dX | int64(uint64(aP)>>(uint(dW)%64))&dV | (int64(uint64(aP)>>(uint(dU)%64))&dT | int64(uint64(aP)>>(uint(dS)%64))))) * (aQ ^ -1)
	rC = *(*int64)(unsafe.Add(a, uint32(Q)+24))
	hF = P
	nZ = D
	rD = base.I64_rotl(bS<<(uint(dS)%64)|bS&dT<<(uint(dU)%64)|(bS&dV<<(uint(dW)%64)|bS&dX<<(uint(dY)%64))|(int64(uint64(bS)>>(uint(dY)%64))&dX|int64(uint64(bS)>>(uint(dW)%64))&dV|(int64(uint64(bS)>>(uint(dU)%64))&dT|int64(uint64(bS)>>(uint(dS)%64))))^(rC+mj)^(aQ<<(uint(dS)%64)|aQ&dT<<(uint(dU)%64)|(aQ&dV<<(uint(dW)%64)|aQ&dX<<(uint(dY)%64))|(int64(uint64(aQ)>>(uint(dY)%64))&dX|int64(uint64(aQ)>>(uint(dW)%64))&dV|(int64(uint64(aQ)>>(uint(dU)%64))&dT|int64(uint64(aQ)>>(uint(dS)%64)))))*aP, int64(23))
cC:
	xq = *(*int64)(unsafe.Add(a, uint32(hF)))
	aR = rA ^ xq
	dZ = 56
	d0 = 65280
	d1 = 40
	d2 = 16711680
	d3 = 24
	d4 = 4278190080
	d5 = 8
	xr = *(*int64)(unsafe.Add(a, uint32(hF)+8))
	aS = rB ^ xr
	bT = (aR<<(uint(dZ)%64) | aR&d0<<(uint(d1)%64) | (aR&d2<<(uint(d3)%64) | aR&d4<<(uint(d5)%64)) | (int64(uint64(aR)>>(uint(d5)%64))&d4 | int64(uint64(aR)>>(uint(d3)%64))&d2 | (int64(uint64(aR)>>(uint(d1)%64))&d0 | int64(uint64(aR)>>(uint(dZ)%64))))) * (aS ^ -1)
	rE = base.I64_rotl(bT<<(uint(dZ)%64)|bT&d0<<(uint(d1)%64)|(bT&d2<<(uint(d3)%64)|bT&d4<<(uint(d5)%64))|(int64(uint64(bT)>>(uint(d5)%64))&d4|int64(uint64(bT)>>(uint(d3)%64))&d2|(int64(uint64(bT)>>(uint(d1)%64))&d0|int64(uint64(bT)>>(uint(dZ)%64))))^(rD+rC)^(aS<<(uint(dZ)%64)|aS&d0<<(uint(d1)%64)|(aS&d2<<(uint(d3)%64)|aS&d4<<(uint(d5)%64))|(int64(uint64(aS)>>(uint(d5)%64))&d4|int64(uint64(aS)>>(uint(d3)%64))&d2|(int64(uint64(aS)>>(uint(d1)%64))&d0|int64(uint64(aS)>>(uint(dZ)%64)))))*aR, int64(23))
	n0 = 16
	n1 = nZ + -16
	if uint32(n0) < uint32(n1) {
		hF = hF + n0
		nZ = n1
		rD = rE
		goto cC
	}
	cI = rE
	goto Q
bl:
	Fn2380(m, k+832, kl+-120, nW, fZ, f0, f2, f1)
	a = m.M
	if uint32(cP) < 2 {
		goto cD
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(k)+516))
	if n4 != cP {
		km = n4
		goto cE
	}
	Fn2381(m, k+512)
	a = m.M
	tL = *(*int32)(unsafe.Add(a, uint32(k)+516))
	km = tL
cE:
	tM = *(*int32)(unsafe.Add(a, uint32(k)+520))
	cQ = tM + km*48
	xs = *(*int64)(unsafe.Add(a, uint32(k)+832))
	*(*int64)(unsafe.Add(a, uint32(cQ))) = xs
	xt = *(*int64)(unsafe.Add(a, uint32(k)+840))
	*(*int64)(unsafe.Add(a, uint32(cQ)+8)) = xt
	xu = *(*int64)(unsafe.Add(a, uint32(k)+848))
	*(*int64)(unsafe.Add(a, uint32(cQ)+16)) = xu
	xv = *(*int64)(unsafe.Add(a, uint32(k)+856))
	*(*int64)(unsafe.Add(a, uint32(cQ)+24)) = xv
	xw = *(*int64)(unsafe.Add(a, uint32(k)+864))
	*(*int64)(unsafe.Add(a, uint32(cQ)+32)) = xw
	xx = *(*int64)(unsafe.Add(a, uint32(k)+872))
	*(*int64)(unsafe.Add(a, uint32(cQ)+40)) = xx
	*(*int32)(unsafe.Add(a, uint32(k)+516)) = km + 1
cF:
	tQ = hr
	tR = hs
	tS = ht
	tT = hu
	l = k
	cq = f5
	bg = hG
	cS = P
	tU = hv
	tV = hw
	tW = hx
	ko = fY
	tX = hy
	tY = hz
	tZ = hA
	t0 = hB
	n7 = fZ
	t1 = O
	n8 = f0
	t2 = hC
	n9 = f1
	oa = f2
	t3 = ap
	t4 = hD
	ob = f3
	oc = f4
	t5 = hE
j:
	t6 = *(*int32)(unsafe.Add(a, uint32(l)+516))
	f6 = *(*int32)(unsafe.Add(a, uint32(l)+568))
	t7 = base.B2i32(1 < uint32(f6))
	if 1 < uint32(f6) {
		goto cG
	}
	kp = f6
cH:
	if kp == 0 {
		hS = tQ
		hT = tR
		hU = tS
		hV = tT
		hW = l
		hX = f6
		hY = cq
		hZ = bg
		h0 = cS
		h1 = tU
		h2 = tV
		h3 = tW
		kJ = ko
		h4 = tX
		h5 = tY
		h6 = tZ
		h7 = t0
		h8 = n7
		h9 = t1
		ia = n8
		ib = t2
		kK = n9
		ic = oa
		kL = t3
		id = t4
		kM = ob
		kN = oc
		ie = t5
		goto s
	}
	t8 = *(*int32)(unsafe.Add(a, uint32(l)+520))
	if 1 < uint32(f6) {
		goto cI
	}
	od = ko
cJ:
	aq = od + kp*48
	t9 = *(*int32)(unsafe.Add(a, uint32(aq+-48)))
	switch t9 {
	default:
	case 1:
		goto cK
	case 2:
		hP = cq
		hQ = bg
		hR = cS
		goto ad
	}
	f7 = aq + -44
	hI = *(*int32)(unsafe.Add(a, uint32(f7)))
	kq = *(*int32)(unsafe.Add(a, uint32(aq+-40)))
	if hI == kq {
		oo = hI
		op = bg
		goto cL
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aq+-8)))
	ua = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	if ua != 0 {
		goto cM
	}
	oe = hI
cN:
	kr = oe + 32
	if kr != kq {
		oe = kr
		goto cN
	}
	ku = kr
	on = bg
cO:
	*(*int32)(unsafe.Add(a, uint32(f7))) = ku
	oo = ku
	op = on
cL:
	oq = oo
	kv = op
	hL = 0
cP:
	if hL != 0 {
		oA = oq
		kE = f7
		kF = kv
		hO = hL
		goto ae
	}
	hP = f7
	hQ = kv
	hR = hL
ad:
	uo = *(*int32)(unsafe.Add(a, uint32(l)+568))
	if 1 < uint32(uo) {
		goto cQ
	}
	oE = 56
cR:
	oF = l + 512 + oE
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	if oG == 0 {
		cq = hP
		bg = hQ
		cS = hR
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(oF))) = oG + -1
	cq = hP
	bg = hQ
	cS = hR
	goto j
cD:
	if cP != 1 {
		kn = f4
		n5 = 0
		n6 = fY
		goto cS
	}
	Fn2381(m, k+512)
	a = m.M
	tN = *(*int32)(unsafe.Add(a, uint32(k)+516))
	tO = *(*int32)(unsafe.Add(a, uint32(k)+520))
	kn = f3
	n5 = tN
	n6 = tO
cS:
	cR = n6 + n5*48
	xy = *(*int64)(unsafe.Add(a, uint32(k)+872))
	*(*int64)(unsafe.Add(a, uint32(cR)+40)) = xy
	xz = *(*int64)(unsafe.Add(a, uint32(k)+864))
	*(*int64)(unsafe.Add(a, uint32(cR)+32)) = xz
	xA = *(*int64)(unsafe.Add(a, uint32(k)+856))
	*(*int64)(unsafe.Add(a, uint32(cR)+24)) = xA
	xB = *(*int64)(unsafe.Add(a, uint32(k)+848))
	*(*int64)(unsafe.Add(a, uint32(cR)+16)) = xB
	xC = *(*int64)(unsafe.Add(a, uint32(k)+840))
	*(*int64)(unsafe.Add(a, uint32(cR)+8)) = xC
	xD = *(*int64)(unsafe.Add(a, uint32(k)+832))
	*(*int64)(unsafe.Add(a, uint32(cR))) = xD
	tP = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = tP + 1
	goto cF
cG:
	kp = t6
	goto cH
ae:
	Fn2380(m, l+832, hO, oA, n7, n8, oa, n9)
	a = m.M
	kG = *(*int32)(unsafe.Add(a, uint32(l)+568))
	if uint32(kG) < 2 {
		goto cT
	}
	oB = *(*int32)(unsafe.Add(a, uint32(l)+516))
	if oB != kG {
		kH = oB
		goto cU
	}
	Fn2381(m, l+512)
	a = m.M
	uj = *(*int32)(unsafe.Add(a, uint32(l)+516))
	kH = uj
cU:
	uk = *(*int32)(unsafe.Add(a, uint32(l)+520))
	cU = uk + kH*48
	xR = *(*int64)(unsafe.Add(a, uint32(l)+832))
	*(*int64)(unsafe.Add(a, uint32(cU))) = xR
	xS = *(*int64)(unsafe.Add(a, uint32(l)+840))
	*(*int64)(unsafe.Add(a, uint32(cU)+8)) = xS
	xT = *(*int64)(unsafe.Add(a, uint32(l)+848))
	*(*int64)(unsafe.Add(a, uint32(cU)+16)) = xT
	xU = *(*int64)(unsafe.Add(a, uint32(l)+856))
	*(*int64)(unsafe.Add(a, uint32(cU)+24)) = xU
	xV = *(*int64)(unsafe.Add(a, uint32(l)+864))
	*(*int64)(unsafe.Add(a, uint32(cU)+32)) = xV
	xW = *(*int64)(unsafe.Add(a, uint32(l)+872))
	*(*int64)(unsafe.Add(a, uint32(cU)+40)) = xW
	*(*int32)(unsafe.Add(a, uint32(l)+516)) = kH + 1
	cq = kE
	bg = kF
	cS = hO
	goto j
cK:
	or = aq + -32
	ue = *(*int32)(unsafe.Add(a, uint32(or)))
	os = aq + -24
	uf = *(*int32)(unsafe.Add(a, uint32(os)))
	kw = aq + -40
	xP = *(*int64)(unsafe.Add(a, uint32(kw)))
	ot = aq + -16
	ug = *(*int32)(unsafe.Add(a, uint32(ot)))
	uh = *(*int32)(unsafe.Add(a, uint32(aq+-44)))
	hM = *(*int32)(unsafe.Add(a, uint32(uh)))
	kx = uf
	ky = ue
	ou = cq
	kz = ug
	mn = xP
cV:
	if kz == 0 {
		hP = ou
		hQ = hM
		hR = kw
		goto ad
	}
	if mn != 0 {
		kD = kx
		ow = ky
		ju = mn
		goto cW
	}
	ov = kx
	kA = ky
cX:
	kB = kA + 8
	kC = ov + -1024
	xQ = *(*int64)(unsafe.Add(a, uint32(kA)))
	rY = -9187201950435737472
	rZ = xQ & rY
	if rZ == rY {
		ov = kC
		kA = kB
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(os))) = kC
	*(*int32)(unsafe.Add(a, uint32(or))) = kB
	kD = kC
	ow = kB
	ju = rZ ^ -9187201950435737472
cW:
	ox = kz + -1
	*(*int32)(unsafe.Add(a, uint32(ot))) = ox
	r0 = -1
	r1 = (ju + r0) & ju
	*(*int64)(unsafe.Add(a, uint32(kw))) = r1
	oy = *(*int32)(unsafe.Add(a, uint32(hM)+16))
	hN = kD - base.I32_wrap_i64(base.I64_ctz(ju))<<4&1920
	mo = *(*int64)(unsafe.Add(a, uint32(hN+-128)))
	if r0 < mo {
		r2 = mo
		goto cY
	}
	r2 = mo + base.I64_extend_i32_u(oy)
cY:
	oz = base.I32_wrap_i64(r2)
	if uint32(oy) <= uint32(oz) {
		kx = kD
		ky = ow
		ou = hN
		kz = ox
		mn = r1
		goto cV
	}
	ui = *(*int32)(unsafe.Add(a, uint32(hM)+12))
	oA = ui + oz<<4
	kE = hN
	kF = hM
	hO = hN + -120
	goto ae
cI:
	od = t8
	goto cJ
cM:
	C = *(*int64)(unsafe.Add(a, uint32(cr)+16))
	rJ = 56
	rK = 65280
	rL = 40
	rM = 16711680
	rN = 24
	rO = 4278190080
	rP = 8
	of = *(*int32)(unsafe.Add(a, uint32(cr)))
	ks = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	bW = *(*int64)(unsafe.Add(a, uint32(cr)+40))
	bX = *(*int64)(unsafe.Add(a, uint32(cr)+32))
	xE = *(*int64)(unsafe.Add(a, uint32(cr)+24))
	cT = hI
cZ:
	E = *(*int32)(unsafe.Add(a, uint32(cT)+8))
	ml = (xE + base.I64_extend_i32_u(E)) * 6364136223846793005
	ar = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	if 8 < uint32(E) {
		goto c0
	}
	if 1 < uint32(E) {
		goto c1
	}
	rQ = 0
	if E != 1 {
		jr = rQ
		js = rQ
		goto y
	}
	rR = int64(*(*uint8)(unsafe.Add(a, uint32(ar))))
	jr = rR
	js = rR
y:
	gU = jr ^ bX
	ed = 56
	ee = 65280
	ef = 40
	eg = 16711680
	eh = 24
	ei = 4278190080
	ej = 8
	gV = js ^ bW
	bY = (gU<<(uint(ed)%64) | gU&ee<<(uint(ef)%64) | (gU&eg<<(uint(eh)%64) | gU&ei<<(uint(ej)%64)) | (int64(uint64(bX)>>(uint(ej)%64))&ei | int64(uint64(bX)>>(uint(eh)%64))&eg | (int64(uint64(bX)>>(uint(ef)%64))&ee | int64(uint64(bX)>>(uint(ed)%64))))) * (gV ^ -1)
	cJ = base.I64_rotl(bY<<(uint(ed)%64)|bY&ee<<(uint(ef)%64)|(bY&eg<<(uint(eh)%64)|bY&ei<<(uint(ej)%64))|(int64(uint64(bY)>>(uint(ej)%64))&ei|int64(uint64(bY)>>(uint(eh)%64))&eg|(int64(uint64(bY)>>(uint(ef)%64))&ee|int64(uint64(bY)>>(uint(ed)%64))))^(ml+C)^(gV<<(uint(ed)%64)|gV&ee<<(uint(ef)%64)|(gV&eg<<(uint(eh)%64)|gV&ei<<(uint(ej)%64))|(int64(uint64(bW)>>(uint(ej)%64))&ei|int64(uint64(bW)>>(uint(eh)%64))&eg|(int64(uint64(bW)>>(uint(ef)%64))&ee|int64(uint64(bW)>>(uint(ed)%64)))))*gU, int64(23))
af:
	f8 = cT + 32
	gW = cJ ^ 255
	b2 = 56
	b3 = 65280
	b4 = 40
	b5 = 16711680
	b6 = 24
	b7 = 4278190080
	b8 = 8
	b9 = (gW<<(uint(b2)%64) | gW&b3<<(uint(b4)%64) | (gW&b5<<(uint(b6)%64) | gW&b7<<(uint(b8)%64)) | (int64(uint64(cJ)>>(uint(b8)%64))&b7 | int64(uint64(cJ)>>(uint(b6)%64))&b5 | (int64(uint64(cJ)>>(uint(b4)%64))&b3 | int64(uint64(cJ)>>(uint(b2)%64))))) * -6364136223846793006
	ak = b9<<(uint(b2)%64) | b9&b3<<(uint(b4)%64) | (b9&b5<<(uint(b6)%64) | b9&b7<<(uint(b8)%64)) | (int64(uint64(b9)>>(uint(b8)%64))&b7 | int64(uint64(b9)>>(uint(b6)%64))&b5 | (int64(uint64(b9)>>(uint(b4)%64))&b3 | int64(uint64(b9)>>(uint(b2)%64)))) ^ gW*3278503208170049880
	ca = (ak<<(uint(b2)%64) | ak&b3<<(uint(b4)%64) | (ak&b5<<(uint(b6)%64) | ak&b7<<(uint(b8)%64)) | (int64(uint64(ak)>>(uint(b8)%64))&b7 | int64(uint64(ak)>>(uint(b6)%64))&b5 | (int64(uint64(ak)>>(uint(b4)%64))&b3 | int64(uint64(ak)>>(uint(b2)%64))))) * (C ^ -1)
	rU = base.I64_rotl(ca<<(uint(b2)%64)|ca&b3<<(uint(b4)%64)|(ca&b5<<(uint(b6)%64)|ca&b7<<(uint(b8)%64))|(int64(uint64(ca)>>(uint(b8)%64))&b7|int64(uint64(ca)>>(uint(b6)%64))&b5|(int64(uint64(ca)>>(uint(b4)%64))&b3|int64(uint64(ca)>>(uint(b2)%64))))^ak*(C<<(uint(rJ)%64)|C&rK<<(uint(rL)%64)|(C&rM<<(uint(rN)%64)|C&rO<<(uint(rP)%64))|(int64(uint64(C)>>(uint(rP)%64))&rO|int64(uint64(C)>>(uint(rN)%64))&rM|(int64(uint64(C)>>(uint(rL)%64))&rK|int64(uint64(C)>>(uint(rJ)%64))))), ak)
	hK = ks & base.I32_wrap_i64(rU)
	ol = 0
c2:
	mm = *(*int64)(unsafe.Add(a, uint32(of+hK)))
	rV = mm ^ int64(uint64(rU)>>25)&127*72340172838076673
	rW = (rV ^ -1) & (rV + -72340172838076673) & -9187201950435737472
	if rW == 0 {
		goto c3
	}
	jt = rW
c4:
	kt = of + (0-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(jt)))>>3)+hK)&ks)*136
	ub = *(*int32)(unsafe.Add(a, uint32(kt+-128)))
	if E != ub {
		goto c5
	}
	uc = *(*int32)(unsafe.Add(a, uint32(kt+-132)))
	ud = m.Env.Memcmp(m, ar, uc, E)
	a = m.M
	if ud == 0 {
		goto c6
	}
c5:
	rX = (jt + -1) & jt
	if rX != 0 {
		jt = rX
		goto c4
	}
c3:
	if mm&(mm<<1)&-9187201950435737472 != 0 {
		goto c7
	}
	om = ol + 8
	hK = (hK + om) & ks
	ol = om
	goto c2
c8:
	ku = f8
	on = f8
	goto cO
c0:
	if 16 < uint32(E) {
		goto c9
	}
	xJ = *(*int64)(unsafe.Add(a, uint32(ar)))
	aU = xJ ^ bX
	ek = 56
	el = 65280
	em = 40
	en = 16711680
	eo = 24
	ep = 4278190080
	eq = 8
	xK = *(*int64)(unsafe.Add(a, uint32(ar+E+-8)))
	aV = xK ^ bW
	bZ = (aU<<(uint(ek)%64) | aU&el<<(uint(em)%64) | (aU&en<<(uint(eo)%64) | aU&ep<<(uint(eq)%64)) | (int64(uint64(aU)>>(uint(eq)%64))&ep | int64(uint64(aU)>>(uint(eo)%64))&en | (int64(uint64(aU)>>(uint(em)%64))&el | int64(uint64(aU)>>(uint(ek)%64))))) * (aV ^ -1)
	cJ = base.I64_rotl(bZ<<(uint(ek)%64)|bZ&el<<(uint(em)%64)|(bZ&en<<(uint(eo)%64)|bZ&ep<<(uint(eq)%64))|(int64(uint64(bZ)>>(uint(eq)%64))&ep|int64(uint64(bZ)>>(uint(eo)%64))&en|(int64(uint64(bZ)>>(uint(em)%64))&el|int64(uint64(bZ)>>(uint(ek)%64))))^(ml+C)^(aV<<(uint(ek)%64)|aV&el<<(uint(em)%64)|(aV&en<<(uint(eo)%64)|aV&ep<<(uint(eq)%64))|(int64(uint64(aV)>>(uint(eq)%64))&ep|int64(uint64(aV)>>(uint(eo)%64))&en|(int64(uint64(aV)>>(uint(em)%64))&el|int64(uint64(aV)>>(uint(ek)%64)))))*aU, int64(23))
	goto af
c1:
	og = ar + E
	if !(3 < uint32(E)) {
		xF = int64(*(*uint8)(unsafe.Add(a, uint32(og+-1))))
		xG = int64(*(*uint16)(unsafe.Add(a, uint32(ar))))
		jr = xG
		js = xF
		goto y
	}
	xH = int64(*(*uint32)(unsafe.Add(a, uint32(og+-4))))
	xI = int64(*(*uint32)(unsafe.Add(a, uint32(ar))))
	jr = xI
	js = xH
	goto y
c9:
	oh = ar + E + -16
	xL = *(*int64)(unsafe.Add(a, uint32(oh)))
	aW = bX ^ xL
	er = 56
	es = 65280
	et = 40
	eu = 16711680
	ev = 24
	ew = 4278190080
	ex = 8
	xM = *(*int64)(unsafe.Add(a, uint32(oh)+8))
	aX = bW ^ xM
	b0 = (aW<<(uint(er)%64) | aW&es<<(uint(et)%64) | (aW&eu<<(uint(ev)%64) | aW&ew<<(uint(ex)%64)) | (int64(uint64(aW)>>(uint(ex)%64))&ew | int64(uint64(aW)>>(uint(ev)%64))&eu | (int64(uint64(aW)>>(uint(et)%64))&es | int64(uint64(aW)>>(uint(er)%64))))) * (aX ^ -1)
	hJ = ar
	oi = E
	rS = base.I64_rotl(b0<<(uint(er)%64)|b0&es<<(uint(et)%64)|(b0&eu<<(uint(ev)%64)|b0&ew<<(uint(ex)%64))|(int64(uint64(b0)>>(uint(ex)%64))&ew|int64(uint64(b0)>>(uint(ev)%64))&eu|(int64(uint64(b0)>>(uint(et)%64))&es|int64(uint64(b0)>>(uint(er)%64))))^(ml+C)^(aX<<(uint(er)%64)|aX&es<<(uint(et)%64)|(aX&eu<<(uint(ev)%64)|aX&ew<<(uint(ex)%64))|(int64(uint64(aX)>>(uint(ex)%64))&ew|int64(uint64(aX)>>(uint(ev)%64))&eu|(int64(uint64(aX)>>(uint(et)%64))&es|int64(uint64(aX)>>(uint(er)%64)))))*aW, int64(23))
da:
	xN = *(*int64)(unsafe.Add(a, uint32(hJ)))
	aY = bX ^ xN
	ey = 56
	ez = 65280
	eA = 40
	eB = 16711680
	eC = 24
	eD = 4278190080
	eE = 8
	xO = *(*int64)(unsafe.Add(a, uint32(hJ)+8))
	aZ = bW ^ xO
	b1 = (aY<<(uint(ey)%64) | aY&ez<<(uint(eA)%64) | (aY&eB<<(uint(eC)%64) | aY&eD<<(uint(eE)%64)) | (int64(uint64(aY)>>(uint(eE)%64))&eD | int64(uint64(aY)>>(uint(eC)%64))&eB | (int64(uint64(aY)>>(uint(eA)%64))&ez | int64(uint64(aY)>>(uint(ey)%64))))) * (aZ ^ -1)
	rT = base.I64_rotl(b1<<(uint(ey)%64)|b1&ez<<(uint(eA)%64)|(b1&eB<<(uint(eC)%64)|b1&eD<<(uint(eE)%64))|(int64(uint64(b1)>>(uint(eE)%64))&eD|int64(uint64(b1)>>(uint(eC)%64))&eB|(int64(uint64(b1)>>(uint(eA)%64))&ez|int64(uint64(b1)>>(uint(ey)%64))))^(rS+C)^(aZ<<(uint(ey)%64)|aZ&ez<<(uint(eA)%64)|(aZ&eB<<(uint(eC)%64)|aZ&eD<<(uint(eE)%64))|(int64(uint64(aZ)>>(uint(eE)%64))&eD|int64(uint64(aZ)>>(uint(eC)%64))&eB|(int64(uint64(aZ)>>(uint(eA)%64))&ez|int64(uint64(aZ)>>(uint(ey)%64)))))*aY, int64(23))
	oj = 16
	ok = oi + -16
	if uint32(oj) < uint32(ok) {
		hJ = hJ + oj
		oi = ok
		rS = rT
		goto da
	}
	cJ = rT
	goto af
c7:
	if f8 != kq {
		cT = f8
		goto cZ
	}
	goto c8
c6:
	*(*int32)(unsafe.Add(a, uint32(f7))) = f8
	oq = cT + 16
	kv = cT
	hL = kt + -120
	goto cP
cT:
	if kG != 1 {
		kI = oc
		oC = 0
		oD = ko
		goto db
	}
	Fn2381(m, l+512)
	a = m.M
	ul = *(*int32)(unsafe.Add(a, uint32(l)+516))
	um = *(*int32)(unsafe.Add(a, uint32(l)+520))
	kI = ob
	oC = ul
	oD = um
db:
	cV = oD + oC*48
	xX = *(*int64)(unsafe.Add(a, uint32(l)+872))
	*(*int64)(unsafe.Add(a, uint32(cV)+40)) = xX
	xY = *(*int64)(unsafe.Add(a, uint32(l)+864))
	*(*int64)(unsafe.Add(a, uint32(cV)+32)) = xY
	xZ = *(*int64)(unsafe.Add(a, uint32(l)+856))
	*(*int64)(unsafe.Add(a, uint32(cV)+24)) = xZ
	x0 = *(*int64)(unsafe.Add(a, uint32(l)+848))
	*(*int64)(unsafe.Add(a, uint32(cV)+16)) = x0
	x1 = *(*int64)(unsafe.Add(a, uint32(l)+840))
	*(*int64)(unsafe.Add(a, uint32(cV)+8)) = x1
	x2 = *(*int64)(unsafe.Add(a, uint32(l)+832))
	*(*int64)(unsafe.Add(a, uint32(cV))) = x2
	un = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kI))) = un + 1
	cq = kE
	bg = kF
	cS = hO
	goto j
cQ:
	oE = 4
	goto cR
cu:
	oQ = oK
	goto cv
cw:
	kZ = oL
	goto cx
x:
	ux = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	*(*int32)(unsafe.Add(a, uint32(gb)+8)) = ux
	x3 = *(*int64)(unsafe.Add(a, uint32(cs)))
	*(*int64)(unsafe.Add(a, uint32(gb))) = x3
	*(*int32)(unsafe.Add(a, uint32(gb)+12)) = ij
	cW = gc
	goto i
cz:
	ut = m.G1
	uu = m.G0
	oV = 32
	bh = uu - oV
	m.G0 = bh
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = kZ
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = k0
	uv = m.G2
	r3 = base.I64_extend_i32_u(uv+oV) << 32
	*(*int64)(unsafe.Add(a, uint32(bh)+24)) = r3 | base.I64_extend_i32_u(bh+8)
	*(*int64)(unsafe.Add(a, uint32(bh)+16)) = r3 | base.I64_extend_i32_u(bh+12)
	uw = m.G1
	Fn217(m, uw+1375, bh+16, ut+500600)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dc:
	n = l0
	cv = l1
	cZ = l2
	s = l3
	b = c
	cw = k6
	c0 = ip
	cx = iq
	y = V
	z = W
	F = cn
	c1 = J
	goto e
z:
	pn = gd + 32
	if pn != o1+o0<<5 {
		gd = pn
		ge = ip
		il = iq
		goto a0
	}
	goto dc
ag:
	Fn2379(m, c+512, c+408, Y, x, k6)
	a = m.M
	ip = pl
	iq = pm
	goto z
dd:
	uR = m.G1
	uS = m.G0
	pk = 32
	bl = uS - pk
	m.G0 = bl
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = lb
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = la
	uT = m.G2
	sf = base.I64_extend_i32_u(uT+pk) << 32
	*(*int64)(unsafe.Add(a, uint32(bl)+24)) = sf | base.I64_extend_i32_u(bl+8)
	*(*int64)(unsafe.Add(a, uint32(bl)+16)) = sf | base.I64_extend_i32_u(bl+12)
	uU = m.G1
	Fn217(m, uU+1375, bl+16, uR+500600)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
de:
	pi = m.G1
	uO = m.G0
	cY = uO - 16
	m.G0 = cY
	*(*int32)(unsafe.Add(a, uint32(cY)+4)) = 38
	*(*int32)(unsafe.Add(a, uint32(cY))) = pi + 49756
	uP = m.G2
	pj = 8
	*(*int64)(unsafe.Add(a, uint32(cY)+8)) = base.I64_extend_i32_u(uP+pj)<<32 | base.I64_extend_i32_u(cY)
	uQ = m.G1
	Fn217(m, uQ+3861, cY+pj, pi+495380)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	if k5 != -1 {
		pl = ge
		pm = il
		goto ag
	}
	ip = ge
	iq = il
	goto z
a1:
	if 16 < uint32(x) {
		goto df
	}
	ye = *(*int64)(unsafe.Add(a, uint32(R)))
	yf = *(*int64)(unsafe.Add(a, uint32(Y)))
	a0 = ye ^ yf
	eM = 56
	eN = 65280
	eO = 40
	eP = 16711680
	eQ = 24
	eR = 4278190080
	eS = 8
	yg = *(*int64)(unsafe.Add(a, uint32(R)+8))
	yh = *(*int64)(unsafe.Add(a, uint32(Y+x+-8)))
	a1 = yg ^ yh
	cc = (a0<<(uint(eM)%64) | a0&eN<<(uint(eO)%64) | (a0&eP<<(uint(eQ)%64) | a0&eR<<(uint(eS)%64)) | (int64(uint64(a0)>>(uint(eS)%64))&eR | int64(uint64(a0)>>(uint(eQ)%64))&eP | (int64(uint64(a0)>>(uint(eO)%64))&eN | int64(uint64(a0)>>(uint(eM)%64))))) * (a1 ^ -1)
	yi = *(*int64)(unsafe.Add(a, uint32(R)+24))
	cK = base.I64_rotl(cc<<(uint(eM)%64)|cc&eN<<(uint(eO)%64)|(cc&eP<<(uint(eQ)%64)|cc&eR<<(uint(eS)%64))|(int64(uint64(cc)>>(uint(eS)%64))&eR|int64(uint64(cc)>>(uint(eQ)%64))&eP|(int64(uint64(cc)>>(uint(eO)%64))&eN|int64(uint64(cc)>>(uint(eM)%64))))^(yi+mp)^(a1<<(uint(eM)%64)|a1&eN<<(uint(eO)%64)|(a1&eP<<(uint(eQ)%64)|a1&eR<<(uint(eS)%64))|(int64(uint64(a1)>>(uint(eS)%64))&eR|int64(uint64(a1)>>(uint(eQ)%64))&eP|(int64(uint64(a1)>>(uint(eO)%64))&eN|int64(uint64(a1)>>(uint(eM)%64)))))*a0, int64(23))
	goto O
a2:
	o4 = Y + x
	if !(3 < uint32(x)) {
		x9 = int64(*(*uint8)(unsafe.Add(a, uint32(o4+-1))))
		ya = int64(*(*uint16)(unsafe.Add(a, uint32(Y))))
		jv = ya
		jw = x9
		goto r
	}
	yb = int64(*(*uint32)(unsafe.Add(a, uint32(o4+-4))))
	yc = int64(*(*uint32)(unsafe.Add(a, uint32(Y))))
	jv = yc
	jw = yb
	goto r
df:
	r6 = *(*int64)(unsafe.Add(a, uint32(R)))
	o5 = Y + x + -16
	yj = *(*int64)(unsafe.Add(a, uint32(o5)))
	a2 = r6 ^ yj
	eT = 56
	eU = 65280
	eV = 40
	eW = 16711680
	eX = 24
	eY = 4278190080
	eZ = 8
	r7 = *(*int64)(unsafe.Add(a, uint32(R)+8))
	yk = *(*int64)(unsafe.Add(a, uint32(o5)+8))
	a3 = r7 ^ yk
	cd = (a2<<(uint(eT)%64) | a2&eU<<(uint(eV)%64) | (a2&eW<<(uint(eX)%64) | a2&eY<<(uint(eZ)%64)) | (int64(uint64(a2)>>(uint(eZ)%64))&eY | int64(uint64(a2)>>(uint(eX)%64))&eW | (int64(uint64(a2)>>(uint(eV)%64))&eU | int64(uint64(a2)>>(uint(eT)%64))))) * (a3 ^ -1)
	r8 = *(*int64)(unsafe.Add(a, uint32(R)+24))
	im = Y
	o6 = x
	r9 = base.I64_rotl(cd<<(uint(eT)%64)|cd&eU<<(uint(eV)%64)|(cd&eW<<(uint(eX)%64)|cd&eY<<(uint(eZ)%64))|(int64(uint64(cd)>>(uint(eZ)%64))&eY|int64(uint64(cd)>>(uint(eX)%64))&eW|(int64(uint64(cd)>>(uint(eV)%64))&eU|int64(uint64(cd)>>(uint(eT)%64))))^(r8+mp)^(a3<<(uint(eT)%64)|a3&eU<<(uint(eV)%64)|(a3&eW<<(uint(eX)%64)|a3&eY<<(uint(eZ)%64))|(int64(uint64(a3)>>(uint(eZ)%64))&eY|int64(uint64(a3)>>(uint(eX)%64))&eW|(int64(uint64(a3)>>(uint(eV)%64))&eU|int64(uint64(a3)>>(uint(eT)%64)))))*a2, int64(23))
dg:
	yl = *(*int64)(unsafe.Add(a, uint32(im)))
	a4 = r6 ^ yl
	e0 = 56
	e1 = 65280
	e2 = 40
	e3 = 16711680
	e4 = 24
	e5 = 4278190080
	e6 = 8
	ym = *(*int64)(unsafe.Add(a, uint32(im)+8))
	a5 = r7 ^ ym
	ce = (a4<<(uint(e0)%64) | a4&e1<<(uint(e2)%64) | (a4&e3<<(uint(e4)%64) | a4&e5<<(uint(e6)%64)) | (int64(uint64(a4)>>(uint(e6)%64))&e5 | int64(uint64(a4)>>(uint(e4)%64))&e3 | (int64(uint64(a4)>>(uint(e2)%64))&e1 | int64(uint64(a4)>>(uint(e0)%64))))) * (a5 ^ -1)
	sa = base.I64_rotl(ce<<(uint(e0)%64)|ce&e1<<(uint(e2)%64)|(ce&e3<<(uint(e4)%64)|ce&e5<<(uint(e6)%64))|(int64(uint64(ce)>>(uint(e6)%64))&e5|int64(uint64(ce)>>(uint(e4)%64))&e3|(int64(uint64(ce)>>(uint(e2)%64))&e1|int64(uint64(ce)>>(uint(e0)%64))))^(r9+r8)^(a5<<(uint(e0)%64)|a5&e1<<(uint(e2)%64)|(a5&e3<<(uint(e4)%64)|a5&e5<<(uint(e6)%64))|(int64(uint64(a5)>>(uint(e6)%64))&e5|int64(uint64(a5)>>(uint(e4)%64))&e3|(int64(uint64(a5)>>(uint(e2)%64))&e1|int64(uint64(a5)>>(uint(e0)%64)))))*a4, int64(23))
	o7 = 16
	o8 = o6 + -16
	if uint32(o7) < uint32(o8) {
		im = im + o7
		o6 = o8
		r9 = sa
		goto dg
	}
	cK = sa
	goto O
a7:
	pb = *(*int32)(unsafe.Add(a, uint32(cX+-4)))
	if uint32(pb) < 2 {
		goto dh
	}
	uE = *(*int32)(unsafe.Add(a, uint32(cX+-16)))
	uF = *(*int32)(unsafe.Add(a, uint32(cX+-12)))
	pc = uF
	k7 = uE
di:
	if k7 == 0 {
		lc = ge
		ld = il
		ph = o3
		goto dj
	}
	ct = pc
	pd = k7 * 12
	pe = ge
	cu = o3
dk:
	k8 = ct + 8
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(k8))))
	if k9&ik&3 == 0 {
		bj = pe
		bk = cu
		goto f
	}
	la = *(*int32)(unsafe.Add(a, uint32(ct)))
	uG = *(*int32)(unsafe.Add(a, uint32(c)+148))
	io = *(*int32)(unsafe.Add(a, uint32(c)+404))
	uH = base.B2i32(16 < uint32(io))
	if 16 < uint32(io) {
		goto dl
	}
	lb = io
dm:
	if uint32(lb) <= uint32(la) {
		goto dd
	}
	uI = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if 16 < uint32(io) {
		goto dn
	}
	pf = c + 148
do:
	gf = pf + la<<4
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(gf)+8)))
	if bi == 0 {
		goto ah
	}
	if bi == 1 {
		goto ah
	}
	if k9&255 == 1 {
		bj = bi
		bk = cu
		goto f
	}
	uJ = *(*int32)(unsafe.Add(a, uint32(gf)+4))
	uK = *(*int32)(unsafe.Add(a, uint32(ct+4)))
	if uint32(uJ) < uint32(uK) {
		bj = bi
		bk = cu
		goto f
	}
ah:
	yn = *(*int64)(unsafe.Add(a, uint32(ct)))
	*(*int64)(unsafe.Add(a, uint32(gf))) = yn
	uL = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(gf)+8)) = uL
	*(*int32)(unsafe.Add(a, uint32(gf)+12)) = k6
	uM = int32(*(*uint8)(unsafe.Add(a, uint32(k8))))
	switch uM + -1 {
	default:
	case 1:
		goto dp
	case 2:
		goto A
	}
	if ik&255 == 1 {
		goto A
	}
	bj = bi
	bk = cu
f:
	pg = pd + -12
	if pg != 0 {
		ct = ct + 12
		pd = pg
		pe = bj
		cu = bk
		goto dk
	}
	lc = bj
	ld = k9
	ph = bk
dj:
	if ph&1 == 0 {
		ip = lc
		iq = ld
		goto z
	}
	if k5 == -1 {
		goto de
	}
	pl = lc
	pm = ld
	goto ag
dh:
	pc = cX + -16
	k7 = pb
	goto di
dl:
	lb = uG
	goto dm
dn:
	pf = uI
	goto do
A:
	bj = bi
	bk = 0
	goto f
dp:
	if ik&255 == 1 {
		bj = bi
		bk = cu
		goto f
	}
	uN = *(*int32)(unsafe.Add(a, uint32(ct+4)))
	if uN != 0 {
		bj = bi
		bk = cu
		goto f
	}
	goto A
k:
	wz = *(*int32)(unsafe.Add(a, uint32(I)+404))
	if uint32(wz) <= 16 {
		goto dq
	}
	wA = *(*int32)(unsafe.Add(a, uint32(I)+152))
	m.Env.Free(m, wA)
	a = m.M
dq:
	*(*int32)(unsafe.Add(a, uint32(n))) = iY
	zX = *(*int64)(unsafe.Add(a, uint32(I)+64))
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = zX
	zY = *(*int64)(unsafe.Add(a, uint32(I)+72))
	*(*int64)(unsafe.Add(a, uint32(n)+12)) = zY
	zZ = *(*int64)(unsafe.Add(a, uint32(I)+80))
	*(*int64)(unsafe.Add(a, uint32(n)+20)) = zZ
	z0 = *(*int64)(unsafe.Add(a, uint32(I)+88))
	*(*int64)(unsafe.Add(a, uint32(n)+28)) = z0
	wB = *(*int32)(unsafe.Add(a, uint32(I)+96))
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = wB
	wC = *(*int32)(unsafe.Add(a, uint32(I)+44))
	q6 = iX
	gH = I
	i2 = wC
	q7 = iZ
	q8 = i0
	q9 = i1
	goto I
p:
	sC = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = sC
	sD = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = sD
	zN = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = zN
	zO = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = zO
	zP = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = zP
	zQ = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = zQ
	zR = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = zR
	iJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = iJ
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = iJ
	o = *(*int32)(unsafe.Add(a, uint32(b)+580))
	qk = o + 40
	ql = 20
	bw = o + ql
	iK = base.I32_wrap_i64(sD)
	gs = o + iK*ql
	sE = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = sE
	wj = *(*int32)(unsafe.Add(a, uint32(b)+588))
	lR = base.I32_wrap_i64(sE)
	ac = base.I32_wrap_i64(sC)
	gt = lO
	gu = iJ
	c3 = iJ
	cC = lP
	cD = lQ
	iL = c1
ai:
	if lR == 0 {
		goto dr
	}
	if c3 == 0 {
		gv = gt
		gw = gu
		goto aj
	}
	if cC == gs {
		lS = gt
		goto ds
	}
	qm = cC + 20
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(cC)+16)))
	if qn != 2 {
		qR = ac
		qS = qm
		qT = gu
		qU = c3
		qV = cC
		qW = cD
		qX = qn
		qY = iL
		goto ak
	}
	lS = qm
ds:
	lT = 0
	if cD == lT {
		gv = lS
		gw = lT
		goto aj
	}
	m.Env.Free(m, c3)
	a = m.M
	gv = lS
	gw = lT
aj:
	switch ac + 2 {
	case 0:
		gE = ac
		gF = gv
		cE = gw
		c4 = cD
		goto l
	case 1:
		qB = gv
		qC = gw
		qD = cD
		goto al
	default:
	}
	m.Env.Free(m, wj+(lR^-1)<<2&-8)
	a = m.M
	if iK != 0 {
		goto dt
	}
	if ac == 0 {
		iQ = o
		goto m
	}
	l8 = ac
	l9 = o
am:
	qE = l9
	qF = l8
du:
	m.Env.Free(m, o)
	a = m.M
	gE = -1
	gF = qE
	cE = 0
	c4 = qF
l:
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = gE
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = gF
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = gs
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = c4
	if cE == 0 {
		goto an
	}
	if c4 == 0 {
		goto an
	}
	m.Env.Free(m, cE)
	a = m.M
an:
	wl = *(*int32)(unsafe.Add(a, uint32(b)+404))
	if uint32(wl) < 17 {
		goto dv
	}
	wm = *(*int32)(unsafe.Add(a, uint32(b)+152))
	m.Env.Free(m, wm)
	a = m.M
dv:
	wn = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if wn == 0 {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	wo = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = wo
	zS = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = zS
	ma = *(*int32)(unsafe.Add(a, uint32(b)+44))
	qH = *(*int32)(unsafe.Add(a, uint32(ma)))
	if 1073741823 < qH {
		goto ao
	}
	qI = qH + -1
	*(*int32)(unsafe.Add(a, uint32(ma))) = qI
	if qI != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ma)
	a = m.M
ao:
	wp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(wp) < 2 {
		goto B
	}
	mb = *(*int32)(unsafe.Add(a, uint32(b)+28))
	qJ = *(*int32)(unsafe.Add(a, uint32(mb)))
	if 1073741823 < qJ {
		goto B
	}
	qK = qJ + -1
	*(*int32)(unsafe.Add(a, uint32(mb))) = qK
	if qK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, mb)
	a = m.M
B:
	mc = *(*int32)(unsafe.Add(a, uint32(b)+48))
	qL = *(*int32)(unsafe.Add(a, uint32(mc)))
	if 1073741823 < qL {
		at = s
		ad = b
		cF = y
		cG = z
		goto b
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(mc))) = qM
	if qM != 0 {
		at = s
		ad = b
		cF = y
		cG = z
		goto b
	}
	m.Env.X_Py_Dealloc(m, mc)
	a = m.M
	at = s
	ad = b
	cF = y
	cG = z
	goto b
aI:
	le = uV
	goto aJ
aK:
	lf = po
	goto aL
aM:
	pp = uX
	goto aN
dx:
	lO = bu
	lP = lN
	lQ = bv
	goto p
dy:
	lN = gm + 1
	if lN != lf {
		pt = bu
		gm = lN
		li = bv
		goto aO
	}
	goto dx
dz:
	Fn193(m, iF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if ab == -1 {
		goto dy
	}
	wi = *(*int32)(unsafe.Add(a, uint32(b)+504))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = wi
	zJ = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = zJ
	zK = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = zK
	zL = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = zL
	zM = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = zM
	if lh == -1 {
		iX = s
		I = b
		iY = ab
		iZ = y
		i0 = z
		i1 = F
		goto k
	}
	if gj == 0 {
		goto dA
	}
	m.Env.Free(m, lg+(gj^-1)<<2&-8)
	a = m.M
dA:
	if lh == 0 {
		iX = s
		I = b
		iY = ab
		iZ = y
		i0 = z
		i1 = F
		goto k
	}
	m.Env.Free(m, gk)
	a = m.M
	iX = s
	I = b
	iY = ab
	iZ = y
	i0 = z
	i1 = F
	goto k
ap:
	m.Env.X_Py_Dealloc(m, qg)
	a = m.M
	bu = qh
	ab = qi
	bv = qj
	goto d
h:
	iI = *(*int32)(unsafe.Add(a, uint32(H)+24))
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = pI
	if iI == 0 {
		bu = br
		ab = bs
		bv = bt
		goto d
	}
	qe = *(*int32)(unsafe.Add(a, uint32(iI)))
	if 1073741823 < qe {
		bu = br
		ab = bs
		bv = bt
		goto d
	}
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(iI))) = qf
	if qf != 0 {
		bu = br
		ab = bs
		bv = bt
		goto d
	}
	qg = iI
	qh = br
	qi = bs
	qj = bt
	goto ap
C:
	br = lL
	bs = -1
	bt = lM
	goto h
dB:
	v6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	v7 = *(*int32)(unsafe.Add(a, uint32(b)+780))
	Fn576(m, b+512, v6, T, v7)
	a = m.M
	zo = *(*int64)(unsafe.Add(a, uint32(b)+512))
	if zo != 1 {
		goto dC
	}
	sy = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = sy
	sz = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = sz
	sA = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = sA
	sB = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = sB
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = sy
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = sz
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = sA
	*(*int64)(unsafe.Add(a, uint32(G))) = sB
	v8 = *(*int32)(unsafe.Add(a, uint32(b)+544))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = v8
	zp = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = zp
	zq = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = zq
	zr = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = zr
	zs = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = zs
	br = cy
	bs = 1
	bt = q
	goto h
dD:
	vU = 1
	*(*uint8)(unsafe.Add(a, uint32(H)+36)) = uint8(vU)
	p1 = *(*int32)(unsafe.Add(a, uint32(b)+780))
	iD = *(*int32)(unsafe.Add(a, uint32(b)+784))
	p2 = *(*int32)(unsafe.Add(a, uint32(b)+788))
	lz = p2 * 72
	p3 = iD + lz
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = p3
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = p1
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = iD
	if p2 == 0 {
		lH = iD
		lI = p1
		lJ = lz
		goto D
	}
	lA = *(*int32)(unsafe.Add(a, uint32(p)+64))
	vV = *(*int32)(unsafe.Add(a, uint32(p)+60))
	B = iD
	lB = lz
dE:
	p4 = *(*int32)(unsafe.Add(a, uint32(B+56)))
	if p4 == -2 {
		goto dF
	}
	zg = *(*int64)(unsafe.Add(a, uint32(B+60)))
	*(*int64)(unsafe.Add(a, uint32(ps))) = zg
	vW = *(*int32)(unsafe.Add(a, uint32(B+68)))
	*(*int32)(unsafe.Add(a, uint32(ps)+8)) = vW
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = p4
	zh = *(*int64)(unsafe.Add(a, uint32(B)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = zh
	zi = *(*int64)(unsafe.Add(a, uint32(B)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = zi
	zj = *(*int64)(unsafe.Add(a, uint32(B)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = zj
	zk = *(*int64)(unsafe.Add(a, uint32(B)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = zk
	zl = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = zl
	zm = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = zm
	zn = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = zn
	vX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	Fn1961(m, b+512, bo, b+832, vX, vV, lA)
	a = m.M
	lC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	vY = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if lC != vY {
		goto aq
	}
	iE = b + 32
	vZ = m.G0
	cB = vZ - 16
	m.G0 = cB
	lD = 4
	p5 = *(*int32)(unsafe.Add(a, uint32(iE)))
	v0 = *(*int32)(unsafe.Add(a, uint32(iE)+4))
	p6 = p5 << 1
	if uint32(lD) < uint32(p6) {
		goto dG
	}
	lE = lD
dH:
	Fn259(m, cB+lD, p5, v0, lE, 8, 72)
	a = m.M
	v1 = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	if v1 != 1 {
		goto dI
	}
	v2 = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	v3 = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	Fn257(m, v2, v3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dJ:
	vT = 1
	*(*uint8)(unsafe.Add(a, uint32(H)+36)) = uint8(vT)
	Fn1259(m, b+776)
	a = m.M
	lL = cy
	lM = q
	goto C
ar:
	vn = *(*int32)(unsafe.Add(a, uint32(p)+60))
	vo = *(*int32)(unsafe.Add(a, uint32(p)+64))
	Fn1963(m, b+832, bq+8, vn, vo, H)
	a = m.M
	pK = *(*int32)(unsafe.Add(a, uint32(b)+832))
	switch pK + 1 {
	default:
	case 1:
		goto dK
	case 2, 4:
		goto dL
	case 3:
		goto dM
	}
	pL = *(*int32)(unsafe.Add(a, uint32(b)+836))
	if pL == 0 {
		goto dN
	}
	vp = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn576(m, b+512, vp, T, pL)
	a = m.M
	vq = *(*int32)(unsafe.Add(a, uint32(b)+512))
	if vq == 0 {
		iA = bq
		iB = q
		goto n
	}
	su = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = su
	sv = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = sv
	sw = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = sw
	sx = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = sx
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = su
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = sv
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = sw
	*(*int64)(unsafe.Add(a, uint32(G))) = sx
	vr = *(*int32)(unsafe.Add(a, uint32(b)+544))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = vr
	yM = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = yM
	yN = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = yN
	yO = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = yO
	yP = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = yP
	br = bq
	bs = 1
	bt = q
	goto h
dO:
	cy = *(*int32)(unsafe.Add(a, uint32(p)+68))
	Fn1871(m, b+776, cy+8, q, H)
	a = m.M
	vl = *(*int32)(unsafe.Add(a, uint32(b)+776))
	switch vl + 1 {
	default:
		goto dB
	case 1:
		goto dD
	case 2:
		goto dP
	case 3:
		goto dJ
	case 4:
		goto dQ
	}
dR:
	vh = m.G1
	vi = m.G0
	pJ = 32
	bp = vi - pJ
	m.G0 = bp
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = gl
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = iv
	vj = m.G2
	st = base.I64_extend_i32_u(vj+pJ) << 32
	*(*int64)(unsafe.Add(a, uint32(bp)+24)) = st | base.I64_extend_i32_u(bp+8)
	*(*int64)(unsafe.Add(a, uint32(bp)+16)) = st | base.I64_extend_i32_u(bp+12)
	vk = m.G1
	Fn217(m, vk+1375, bp+16, vh+493216)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+52))
	T = *(*int32)(unsafe.Add(a, uint32(p)+56))
	pH = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < pH {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = pH + 1
dS:
	pI = *(*int32)(unsafe.Add(a, uint32(H)+24))
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = T
	if bo != 0 {
		goto dO
	}
	vg = *(*int32)(unsafe.Add(a, uint32(p)+68))
	bq = vg
	goto ar
M:
	if uint32(gl) <= uint32(iv) {
		goto dR
	}
	vf = 1
	*(*uint8)(unsafe.Add(a, uint32(gk+iv*20)+16)) = uint8(vf)
	bo = as
	q = c2
	goto c
aX:
	vb = m.G1
	vc = m.G0
	pG = 32
	bn = vc - pG
	m.G0 = bn
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = gl
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = iu
	vd = m.G2
	ss = base.I64_extend_i32_u(vd+pG) << 32
	*(*int64)(unsafe.Add(a, uint32(bn)+24)) = ss | base.I64_extend_i32_u(bn+8)
	*(*int64)(unsafe.Add(a, uint32(bn)+16)) = ss | base.I64_extend_i32_u(bn+12)
	ve = m.G1
	Fn217(m, ve+1375, bn+16, vb+494384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dT:
	u7 = m.G1
	u8 = m.G0
	pF = 32
	bm = u8 - pF
	m.G0 = bm
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = lm
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = ll
	u9 = m.G2
	sr = base.I64_extend_i32_u(u9+pF) << 32
	*(*int64)(unsafe.Add(a, uint32(bm)+24)) = sr | base.I64_extend_i32_u(bm+8)
	*(*int64)(unsafe.Add(a, uint32(bm)+16)) = sr | base.I64_extend_i32_u(bm+12)
	va = m.G1
	Fn217(m, va+1375, bm+16, u7+494560)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	ys = *(*int64)(unsafe.Add(a, uint32(lj)))
	ll = base.I32_wrap_i64(int64(uint64(ys) >> 32))
	pv = *(*int32)(unsafe.Add(a, uint32(p)+28))
	if uint32(pv) < 2 {
		goto dU
	}
	uZ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	u0 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	lm = uZ
	pw = u0
dV:
	if uint32(lm) <= uint32(ll) {
		goto dT
	}
	as = pw + ll*24
	goto aQ
dU:
	lm = pv
	pw = p + 4
	goto dV
aR:
	u1 = *(*int32)(unsafe.Add(a, uint32(gk+4)))
	if u != u1 {
		bo = as
		q = c2
		goto c
	}
	u2 = *(*int32)(unsafe.Add(a, uint32(gk)))
	u3 = m.Env.Memcmp(m, Z, u2, u)
	a = m.M
	if u3 != 0 {
		bo = as
		q = c2
		goto c
	}
	iv = 0
	goto M
aS:
	if 16 < uint32(u) {
		goto dW
	}
	yz = *(*int64)(unsafe.Add(a, uint32(S)))
	yA = *(*int64)(unsafe.Add(a, uint32(Z)))
	a7 = yz ^ yA
	fl = 56
	fm = 65280
	fn = 40
	fo = 16711680
	fp = 24
	fq = 4278190080
	fr = 8
	yB = *(*int64)(unsafe.Add(a, uint32(S)+8))
	yC = *(*int64)(unsafe.Add(a, uint32(Z+u+-8)))
	a8 = yB ^ yC
	ci = (a7<<(uint(fl)%64) | a7&fm<<(uint(fn)%64) | (a7&fo<<(uint(fp)%64) | a7&fq<<(uint(fr)%64)) | (int64(uint64(a7)>>(uint(fr)%64))&fq | int64(uint64(a7)>>(uint(fp)%64))&fo | (int64(uint64(a7)>>(uint(fn)%64))&fm | int64(uint64(a7)>>(uint(fl)%64))))) * (a8 ^ -1)
	yD = *(*int64)(unsafe.Add(a, uint32(S)+24))
	cL = base.I64_rotl(ci<<(uint(fl)%64)|ci&fm<<(uint(fn)%64)|(ci&fo<<(uint(fp)%64)|ci&fq<<(uint(fr)%64))|(int64(uint64(ci)>>(uint(fr)%64))&fq|int64(uint64(ci)>>(uint(fp)%64))&fo|(int64(uint64(ci)>>(uint(fn)%64))&fm|int64(uint64(ci)>>(uint(fl)%64))))^(yD+mr)^(a8<<(uint(fl)%64)|a8&fm<<(uint(fn)%64)|(a8&fo<<(uint(fp)%64)|a8&fq<<(uint(fr)%64))|(int64(uint64(a8)>>(uint(fr)%64))&fq|int64(uint64(a8)>>(uint(fp)%64))&fo|(int64(uint64(a8)>>(uint(fn)%64))&fm|int64(uint64(a8)>>(uint(fl)%64)))))*a7, int64(23))
	goto L
aT:
	px = Z + u
	if !(3 < uint32(u)) {
		yu = int64(*(*uint8)(unsafe.Add(a, uint32(px+-1))))
		yv = int64(*(*uint16)(unsafe.Add(a, uint32(Z))))
		jF = yv
		jG = yu
		goto q
	}
	yw = int64(*(*uint32)(unsafe.Add(a, uint32(px+-4))))
	yx = int64(*(*uint32)(unsafe.Add(a, uint32(Z))))
	jF = yx
	jG = yw
	goto q
dW:
	si = *(*int64)(unsafe.Add(a, uint32(S)))
	py = Z + u + -16
	yE = *(*int64)(unsafe.Add(a, uint32(py)))
	a9 = si ^ yE
	fs = 56
	ft = 65280
	fu = 40
	fv = 16711680
	fw = 24
	fx = 4278190080
	fy = 8
	sj = *(*int64)(unsafe.Add(a, uint32(S)+8))
	yF = *(*int64)(unsafe.Add(a, uint32(py)+8))
	ba = sj ^ yF
	cj = (a9<<(uint(fs)%64) | a9&ft<<(uint(fu)%64) | (a9&fv<<(uint(fw)%64) | a9&fx<<(uint(fy)%64)) | (int64(uint64(a9)>>(uint(fy)%64))&fx | int64(uint64(a9)>>(uint(fw)%64))&fv | (int64(uint64(a9)>>(uint(fu)%64))&ft | int64(uint64(a9)>>(uint(fs)%64))))) * (ba ^ -1)
	sk = *(*int64)(unsafe.Add(a, uint32(S)+24))
	is = Z
	pz = u
	sl = base.I64_rotl(cj<<(uint(fs)%64)|cj&ft<<(uint(fu)%64)|(cj&fv<<(uint(fw)%64)|cj&fx<<(uint(fy)%64))|(int64(uint64(cj)>>(uint(fy)%64))&fx|int64(uint64(cj)>>(uint(fw)%64))&fv|(int64(uint64(cj)>>(uint(fu)%64))&ft|int64(uint64(cj)>>(uint(fs)%64))))^(sk+mr)^(ba<<(uint(fs)%64)|ba&ft<<(uint(fu)%64)|(ba&fv<<(uint(fw)%64)|ba&fx<<(uint(fy)%64))|(int64(uint64(ba)>>(uint(fy)%64))&fx|int64(uint64(ba)>>(uint(fw)%64))&fv|(int64(uint64(ba)>>(uint(fu)%64))&ft|int64(uint64(ba)>>(uint(fs)%64)))))*a9, int64(23))
dX:
	yG = *(*int64)(unsafe.Add(a, uint32(is)))
	bb = si ^ yG
	fz = 56
	fA = 65280
	fB = 40
	fC = 16711680
	fD = 24
	fE = 4278190080
	fF = 8
	yH = *(*int64)(unsafe.Add(a, uint32(is)+8))
	bc = sj ^ yH
	ck = (bb<<(uint(fz)%64) | bb&fA<<(uint(fB)%64) | (bb&fC<<(uint(fD)%64) | bb&fE<<(uint(fF)%64)) | (int64(uint64(bb)>>(uint(fF)%64))&fE | int64(uint64(bb)>>(uint(fD)%64))&fC | (int64(uint64(bb)>>(uint(fB)%64))&fA | int64(uint64(bb)>>(uint(fz)%64))))) * (bc ^ -1)
	sm = base.I64_rotl(ck<<(uint(fz)%64)|ck&fA<<(uint(fB)%64)|(ck&fC<<(uint(fD)%64)|ck&fE<<(uint(fF)%64))|(int64(uint64(ck)>>(uint(fF)%64))&fE|int64(uint64(ck)>>(uint(fD)%64))&fC|(int64(uint64(ck)>>(uint(fB)%64))&fA|int64(uint64(ck)>>(uint(fz)%64))))^(sl+sk)^(bc<<(uint(fz)%64)|bc&fA<<(uint(fB)%64)|(bc&fC<<(uint(fD)%64)|bc&fE<<(uint(fF)%64))|(int64(uint64(bc)>>(uint(fF)%64))&fE|int64(uint64(bc)>>(uint(fD)%64))&fC|(int64(uint64(bc)>>(uint(fB)%64))&fA|int64(uint64(bc)>>(uint(fz)%64)))))*bb, int64(23))
	pA = 16
	pB = pz + -16
	if uint32(pA) < uint32(pB) {
		is = is + pA
		pz = pB
		sl = sm
		goto dX
	}
	cL = sm
	goto L
dQ:
	Fn1259(m, b+776)
	a = m.M
	bq = cy
	goto ar
dP:
	vm = *(*int32)(unsafe.Add(a, uint32(gi)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = vm
	yI = *(*int64)(unsafe.Add(a, uint32(gi)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = yI
	yJ = *(*int64)(unsafe.Add(a, uint32(gi)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = yJ
	yK = *(*int64)(unsafe.Add(a, uint32(gi)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = yK
	yL = *(*int64)(unsafe.Add(a, uint32(gi)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = yL
	br = cy
	bs = 1
	bt = q
	goto h
as:
	iC = *(*int32)(unsafe.Add(a, uint32(H)+24))
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = pI
	if iC == 0 {
		bu = gp
		ab = gq
		bv = gr
		goto d
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(iC)))
	if 1073741823 < pZ {
		bu = gp
		ab = gq
		bv = gr
		goto d
	}
	p0 = pZ + -1
	*(*int32)(unsafe.Add(a, uint32(iC))) = p0
	if p0 == 0 {
		qg = iC
		qh = gp
		qi = gq
		qj = gr
		goto ap
	}
	bu = gp
	ab = gq
	bv = gr
	goto d
n:
	gp = iA
	gq = -1
	gr = iB
	goto as
at:
	Fn1964(m, b+816, pU)
	a = m.M
	pV = b + 776
	Fn2181(m, pV, cZ)
	a = m.M
	gn = m.G1
	Fn2182(m, b+512, pV)
	a = m.M
	za = *(*int64)(unsafe.Add(a, uint32(gn)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(gg)+32)) = za
	zb = *(*int64)(unsafe.Add(a, uint32(gn)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(gg)+24)) = zb
	zc = *(*int64)(unsafe.Add(a, uint32(gn)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(gg)+16)) = zc
	zd = *(*int64)(unsafe.Add(a, uint32(gn)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(gg)+8)) = zd
	ze = *(*int64)(unsafe.Add(a, uint32(gn)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(gg))) = ze
	zf = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(pq))) = zf
	vK = *(*int32)(unsafe.Add(a, uint32(b)+824))
	*(*int32)(unsafe.Add(a, uint32(pq)+8)) = vK
	lw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	vL = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if lw != vL {
		goto au
	}
	iz = b + 32
	vM = m.G0
	cA = vM - 16
	m.G0 = cA
	lx = 4
	pW = *(*int32)(unsafe.Add(a, uint32(iz)))
	vN = *(*int32)(unsafe.Add(a, uint32(iz)+4))
	pX = pW << 1
	if uint32(lx) < uint32(pX) {
		goto dY
	}
	ly = lx
dZ:
	Fn259(m, cA+lx, pW, vN, ly, 8, 72)
	a = m.M
	vO = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	if vO != 1 {
		goto d0
	}
	vP = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	vQ = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	Fn257(m, vP, vQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	pU = p + 32
	goto at
dM:
	Fn1259(m, b+832)
	a = m.M
	iA = bq
	iB = q
	goto n
dK:
	vy = 1
	*(*uint8)(unsafe.Add(a, uint32(H)+36)) = uint8(vy)
	vz = *(*int32)(unsafe.Add(a, uint32(b)+836))
	iw = *(*int32)(unsafe.Add(a, uint32(b)+840))
	pP = *(*int32)(unsafe.Add(a, uint32(b)+844))
	ln = pP * 72
	pQ = iw + ln
	*(*int32)(unsafe.Add(a, uint32(b)+788)) = pQ
	*(*int32)(unsafe.Add(a, uint32(b)+784)) = vz
	*(*int32)(unsafe.Add(a, uint32(b)+776)) = iw
	if pP == 0 {
		lt = iw
		lu = bq
		lv = ln
		goto F
	}
	A = iw
	lo = ln
d1:
	ix = *(*int32)(unsafe.Add(a, uint32(A+56)))
	if ix == -2 {
		goto d2
	}
	yU = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = yU
	yV = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = yV
	yW = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = yW
	yX = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = yX
	yY = *(*int64)(unsafe.Add(a, uint32(A)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = yY
	yZ = *(*int64)(unsafe.Add(a, uint32(A)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = yZ
	y0 = *(*int64)(unsafe.Add(a, uint32(A)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = y0
	y1 = *(*int64)(unsafe.Add(a, uint32(A+60)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = y1
	vA = *(*int32)(unsafe.Add(a, uint32(A+68)))
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = vA
	lp = *(*int32)(unsafe.Add(a, uint32(b)+40))
	vB = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if lp != vB {
		goto av
	}
	iy = b + 32
	vC = m.G0
	cz = vC - 16
	m.G0 = cz
	lq = 4
	pR = *(*int32)(unsafe.Add(a, uint32(iy)))
	vD = *(*int32)(unsafe.Add(a, uint32(iy)+4))
	pS = pR << 1
	if uint32(lq) < uint32(pS) {
		goto d3
	}
	lr = lq
d4:
	Fn259(m, cz+lq, pR, vD, lr, 8, 72)
	a = m.M
	vE = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	if vE != 1 {
		goto d5
	}
	vF = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	vG = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	Fn257(m, vF, vG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dL:
	vx = *(*int32)(unsafe.Add(a, uint32(gh)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = vx
	yQ = *(*int64)(unsafe.Add(a, uint32(gh)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = yQ
	yR = *(*int64)(unsafe.Add(a, uint32(gh)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = yR
	yS = *(*int64)(unsafe.Add(a, uint32(gh)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = yS
	yT = *(*int64)(unsafe.Add(a, uint32(gh)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = yT
	gp = bq
	gq = pK
	gr = q
	goto as
dN:
	vs = 1
	*(*uint8)(unsafe.Add(a, uint32(H)+36)) = uint8(vs)
	vt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+61)))
	if uint32(vt) < 2 {
		goto E
	}
	vu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	if vu&1 == 0 {
		goto E
	}
	pM = *(*int32)(unsafe.Add(a, uint32(p)+28))
	if uint32(pM) < 2 {
		goto d6
	}
	vv = *(*int32)(unsafe.Add(a, uint32(p)+4))
	vw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	pN = vw
	pO = vv
d7:
	if pO == 0 {
		goto E
	}
	pU = pN
	goto at
d6:
	pN = p + 4
	pO = pM
	goto d7
F:
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = lt
	Fn1885(m, b+776)
	a = m.M
	iA = lu
	iB = lv
	goto n
d2:
	lt = A + 72
	lu = ix
	lv = lo
	goto F
d8:
	lt = pQ
	lu = ix
	lv = ls
	goto F
av:
	pT = 72
	vI = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aa = vI + lp*pT
	y2 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(aa))) = y2
	y3 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = y3
	y4 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = y4
	y5 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(aa)+24)) = y5
	y6 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(aa)+32)) = y6
	y7 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(aa)+40)) = y7
	y8 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(aa)+48)) = y8
	*(*int32)(unsafe.Add(a, uint32(aa)+56)) = ix
	y9 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(aa)+60)) = y9
	vJ = *(*int32)(unsafe.Add(a, uint32(b)+824))
	*(*int32)(unsafe.Add(a, uint32(aa)+68)) = vJ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lp + 1
	ls = lo + -72
	if ls != 0 {
		A = A + pT
		lo = ls
		goto d1
	}
	goto d8
d3:
	lr = pS
	goto d4
d5:
	vH = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	*(*int32)(unsafe.Add(a, uint32(iy))) = lr
	*(*int32)(unsafe.Add(a, uint32(iy)+4)) = vH
	m.G0 = cz + 16
	goto av
au:
	vS = *(*int32)(unsafe.Add(a, uint32(b)+36))
	pY = 72
	base.MemoryCopy(m, vS+lw*pY, b+512, pY)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lw + 1
	iA = bq
	iB = q
	goto n
dY:
	ly = pX
	goto dZ
d0:
	vR = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	*(*int32)(unsafe.Add(a, uint32(iz))) = ly
	*(*int32)(unsafe.Add(a, uint32(iz)+4)) = vR
	m.G0 = cA + 16
	goto au
D:
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = lH
	Fn1885(m, b+816)
	a = m.M
	lL = lI
	lM = lJ
	goto C
dF:
	lH = B + 72
	lI = lA
	lJ = lB
	goto D
d9:
	lH = p3
	lI = lA
	lJ = lG
	goto D
aq:
	lF = 72
	v5 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	base.MemoryCopy(m, v5+lC*lF, b+512, lF)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lC + 1
	lG = lB + -72
	if lG != 0 {
		B = B + lF
		lB = lG
		goto dE
	}
	goto d9
dG:
	lE = p6
	goto dH
dI:
	v4 = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	*(*int32)(unsafe.Add(a, uint32(iE))) = lE
	*(*int32)(unsafe.Add(a, uint32(iE)+4)) = v4
	m.G0 = cB + 16
	goto aq
dC:
	v9 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	p7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < p7 {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = p7 + 1
ea:
	lK = m.Env.PySet_Add(m, v9, T)
	a = m.M
	wa = base.B2i32(-1 < lK)
	if -1 < lK {
		iG = cy
		iH = q
		goto aw
	}
	iF = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if iF == 0 {
		goto eb
	}
	p8 = m.G1
	p9 = *(*int32)(unsafe.Add(a, uint32(iF)+4))
	wb = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[21])))
	if wb == 2 {
		goto ec
	}
	Fn187(m, b+911)
	a = m.M
ec:
	wc = m.G1
	wd = *(*int32)(unsafe.Add(a, uint32(wc)+uint32(_consts[22])))
	if p9 == wd {
		goto dz
	}
	qa = 0
	we = m.G0
	qb = 48
	v = we - qb
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = iF
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+8)) = uint8(qa)
	*(*uint8)(unsafe.Add(a, uint32(v)+36)) = uint8(qa)
	wf = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+47)) = uint8(wf)
	Fn3039(m, v+36, v+47)
	a = m.M
	zt = *(*int64)(unsafe.Add(a, uint32(v)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = zt
	zu = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = zu
	zv = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = zv
	zw = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = zw
	m.G0 = v + qb
	zx = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = zx
	zy = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = zy
	zz = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = zz
	zA = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = zA
	iG = p9
	iH = p8
aw:
	qc = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < qc {
		goto ax
	}
	qd = qc + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = qd
	if qd != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ax:
	if -1 < lK {
		goto ed
	}
	zB = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = zB
	zC = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = zC
	zD = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = zD
	zE = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(G))) = zE
	zF = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = zF
	zG = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = zG
	zH = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = zH
	zI = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = zI
	wg = *(*int32)(unsafe.Add(a, uint32(b)+544))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = wg
	br = iG
	bs = 1
	bt = iH
	goto h
eb:
	Fn189(m, b+832)
	a = m.M
	iG = cy
	iH = q
	goto aw
ed:
	wh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = wh + 1
	lL = iG
	lM = iH
	goto C
ay:
	wy = *(*int32)(unsafe.Add(a, uint32(b)+868))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = wy
	zT = *(*int64)(unsafe.Add(a, uint32(b)+860))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = zT
	zU = *(*int64)(unsafe.Add(a, uint32(b)+852))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = zU
	zV = *(*int64)(unsafe.Add(a, uint32(b)+844))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = zV
	zW = *(*int64)(unsafe.Add(a, uint32(b)+836))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = zW
	Fn2383(m, b+512)
	a = m.M
	iX = s
	I = b
	iY = q5
	iZ = y
	i0 = z
	i1 = F
	goto k
ee:
	q5 = q4
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = iT
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = iV
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = iU
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = gs
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = iW
	q0 = gG + 20
	if qZ&1 != 0 {
		ac = iT
		gt = iU
		gu = iV
		c3 = md
		cC = q0
		cD = iW
		iL = me
		goto ai
	}
	wx = *(*int32)(unsafe.Add(a, uint32(gG)+12))
	q1 = *(*int32)(unsafe.Add(a, uint32(gG)))
	q2 = *(*int32)(unsafe.Add(a, uint32(gG)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+784)) = q2
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = q1
	q3 = -1
	*(*int32)(unsafe.Add(a, uint32(b)+776)) = q3
	Fn2382(m, b+832, b+16, b+776, q1, q2, wx)
	a = m.M
	q4 = *(*int32)(unsafe.Add(a, uint32(b)+832))
	if q4 == q3 {
		ac = iT
		gt = iU
		gu = iV
		c3 = md
		cC = q0
		cD = iW
		iL = me
		goto ai
	}
	goto ee
ak:
	iT = qR
	iU = qS
	iV = qT
	gG = qV
	md = qU
	iW = qW
	qZ = qX
	me = qY
	goto az
m:
	qG = 0
	gE = -1
	gF = iQ
	cE = qG
	c4 = qG
	goto l
al:
	gE = -1
	gF = qB
	cE = qC
	c4 = qD
	goto l
aA:
	lU = ac
	gx = qp
	gy = qq
	gz = qr
	lW = c3
	lX = cC
	lY = cD
	lZ = qs
	U = lU
	iM = gx
	iN = gy
	lV = gz
	iO = lW
	gA = lX
	gB = lY
	iP = lZ
aB:
	switch lV {
	case 0:
		goto ef
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = gs
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = U
	if iP&1 != 0 {
		goto eg
	}
	wk = *(*int32)(unsafe.Add(a, uint32(o)+12))
	qv = *(*int32)(unsafe.Add(a, uint32(o)))
	qw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+784)) = qw
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = qv
	qx = -1
	*(*int32)(unsafe.Add(a, uint32(b)+776)) = qx
	Fn2382(m, b+832, b+16, b+776, qv, qw, wk)
	a = m.M
	qy = *(*int32)(unsafe.Add(a, uint32(b)+832))
	if qy != qx {
		q5 = qy
		goto ay
	}
eg:
	if lR != 0 {
		goto eh
	}
	lU = -1
	gx = bw
	gy = o
	gz = 0
	lW = o
	lX = bw
	lY = U
	U = lU
	iM = gx
	iN = gy
	lV = gz
	iO = lW
	gA = lX
	gB = lY
	goto aB
dr:
	qp = gt
	qq = gu
	qr = 0
	qs = iL
	goto aA
dt:
	qo = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if qo != 2 {
		qp = gv
		qq = gw
		qr = 1
		qs = qo
		goto aA
	}
	if ac == 0 {
		iQ = bw
		goto m
	}
	l8 = ac
	l9 = bw
	goto am
ei:
	if iK != 0 {
		goto ej
	}
	l7 = o
ek:
	if U == 0 {
		iQ = l7
		goto m
	}
	l8 = U
	l9 = l7
	goto am
ef:
	if iO == 0 {
		gC = iM
		gD = iN
		goto aC
	}
	if gA == gs {
		l4 = iM
		goto el
	}
	qt = gA + 20
	qu = int32(*(*uint8)(unsafe.Add(a, uint32(gA)+16)))
	if qu != 2 {
		qR = U
		qS = qt
		qT = iN
		qU = iO
		qV = gA
		qW = gB
		qX = qu
		qY = iP
		goto ak
	}
	l4 = qt
el:
	l5 = 0
	if gB == l5 {
		gC = l4
		gD = l5
		goto aC
	}
	m.Env.Free(m, iO)
	a = m.M
	gC = l4
	gD = l5
aC:
	switch U + 2 {
	case 0:
		gE = U
		gF = gC
		cE = gD
		c4 = gB
		goto l
	case 1:
		qB = gC
		qC = gD
		qD = gB
		goto al
	default:
		goto ei
	}
eh:
	if iK != 1 {
		goto em
	}
	l6 = bw
en:
	if U != 0 {
		qE = l6
		qF = U
		goto du
	}
	iQ = l6
	goto m
em:
	qz = int32(*(*uint8)(unsafe.Add(a, uint32(o)+36)))
	if qz != 2 {
		iT = -1
		iU = qk
		iV = o
		gG = bw
		md = o
		iW = U
		qZ = qz
		me = iP
		goto az
	}
	l6 = qk
	goto en
eo:
	gx = gC
	gy = gD
	gz = 1
	lZ = qA
	iM = gx
	iN = gy
	lV = gz
	iP = lZ
	goto aB
ej:
	qA = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if qA != 2 {
		goto eo
	}
	l7 = bw
	goto ek
dw:
	wq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	iR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	wr = *(*int32)(unsafe.Add(a, uint32(iR)))
	if wr != 1 {
		goto ep
	}
	ws = *(*int32)(unsafe.Add(a, uint32(iR)+4))
	qN = ws
eq:
	*(*int32)(unsafe.Add(a, uint32(iR)+4)) = qN + wq
	*(*int32)(unsafe.Add(a, uint32(n))) = -1
	wt = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = wt
	wu = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = wu
	wv = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ww = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ww == 2 {
		goto er
	}
	qO = 0
es:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = qO
	Fn1266(m, F)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(s)+36)) = uint8(z)
	iS = *(*int32)(unsafe.Add(a, uint32(s)+28))
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = y
	if iS == 0 {
		au = b
		goto a
	}
	qP = *(*int32)(unsafe.Add(a, uint32(iS)))
	if 1073741823 < qP {
		au = b
		goto a
	}
	qQ = qP + -1
	*(*int32)(unsafe.Add(a, uint32(iS))) = qQ
	if qQ != 0 {
		au = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, iS)
	a = m.M
	au = b
	goto a
ep:
	*(*int32)(unsafe.Add(a, uint32(iR))) = 1
	qN = 0
	goto eq
er:
	qO = wv
	goto es
}
func Fn2524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, rb, b, rc, lA, in, lB, lC, lD, rd, re, lE, eX, lF, gC, lG int32
	var lH, lI, lJ, lK, bl, lL, lM, lN, lO, lP, lQ, lR, lS, do, io, eY int32
	var eZ, gD, lT, rf, z, lU, rg, lV, gE, rh, ri, rj, rk, rl, gF, lW int32
	var rm, lX, A, rn, gG, ro, lY, lZ, l4, l5, l6, rp, rq, gH, l7, l8 int32
	var N, rr, s, rs, rt, ru, l9, rv, ip, rw, rx, ry, ma, rz, b3, rA int32
	var rB, mb, mc, md, me, ao, mf, l, mg, mh, mi, mj, mk, u, dp, gI int32
	var dq, dr, o, ds, e0, e1, e2, e3, e4, e5, dt, du, dv, dw, dx, dy int32
	var iq, b4, b5, b6, b7, b8, b9, dz, dA, dB, dC, dD, dE, e6, e7, bm int32
	var e8, e9, fa, fb, fc, fd, Z, aa, ab, ac, ad, ae, af, ag, gJ, ca int32
	var ir, ml, mm, mn, mo, rC, mp, mq, mr, is, it, gK, gL, iu, bn, iv int32
	var iw, gM, cb, ms, gN, gO, rD, rE, mt, dF, rF, rG, rH, rI, rJ, mu int32
	var rK, mv, B, rL, gP, mw, mx, rM, rN, ix, v, iy, dG, my, iz, dH int32
	var iA, rO, rP, rQ, fe, rR, rS, rT, rU, gQ, mz, mA, rV, mB, cc, gR int32
	var gS, rW, rX, rY, rZ, r0, mC, r1, mD, C, r2, r3, r4, r5, mE, r6 int32
	var gT, r7, ff, r8, r9, sa, sb, sc, gU, sd, fg, se, sf, sg, ah, fh int32
	var fi, fj, mF, mG, sh, O, bo, cd, iB, gV, ce, mH, si, sj, sk, iC int32
	var mI, mJ, gW, cf, cg, ch, ci, cj, mK, mL, mM, iD, iE, iF, iG, mN int32
	var gX, gY, gZ, g0, dI, ck, fk, sl, mO, iH, mP, sm, sn, so, sp, sq int32
	var sr, ss, st, su, sv, sw, sx, sy, sz, sA, sB, sC, sD, sE, sF, sG int32
	var g1, g2, g3, iI, fl, fm, fn, fo, fp, fq, sH, sI, sJ, sK, sL, mQ int32
	var mR, mS, mT, mU, mV, mW, mX, mY, mZ, m0, m1, m2, m3, m4, sM, sN int32
	var sO, sP, sQ, sR, sS, sT, sU, sV, fr, g4, g5, dJ, g6, dK, dL, dM int32
	var dN, dO, dP, sW, sX, sY, sZ, s0, m5, m6, m7, m8, m9, na, nb, nc int32
	var nd, ne, nf, ng, nh, ni, nj, cl, iJ, g7, g8, nk, nl, nm, cm, fs int32
	var iK, iL, iM, g9, iN, ha, hb, hc, hd, he, iO, iP, iQ, iR, iS, iT int32
	var ft, iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, s1, s2, s3 int32
	var s4, nn, i6, F, no, i7, hf, s5, s6, s7, hg, np, nq, nr, hh, hi int32
	var s8, cn, i8, ns, s9, nt, i9, ta, tb, tc, td, te, hj, nu, dQ, nv int32
	var nw, ja, jb, tf, tg, co, jc, nx, th, ny, jd, ti, tj, tk, tl, je int32
	var tm, nz, jf, hk, tn, to, tp, tq, fu, nA, P, ai, aj, nB, hl, jg int32
	var nC, jh, ji, jj, jk, jl, nD, nE, nF, nG, nH, nI, jm, nJ, nK, nL int32
	var nM, nN, nO, nP, nQ, nR, nS, nT, nU, Q, ak, nV, nW, tr, dR, ts int32
	var tt, hm, nX, nY, tu, tv, hn, jn, nZ, jo, G, n0, n1, tw, tx, ty int32
	var tz, jp, tA, tB, cp, jq, n2, tC, n3, jr, tD, tE, tF, tG, js, tH int32
	var n4, jt, tI, tJ, tK, tL, tM, tN, tO, tP, tQ, tR, tS, tT, tU, tV int32
	var tW, tX, tY, tZ, t0, t1, t2, t3, t4, t5, n5, ju, t6, t7, t8, t9 int32
	var ua, ub, uc, ud, ue, uf, ug, ho, hp, hq, hr, hs, ht, hu, hv, n6 int32
	var n7, uh, ui, uj, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, bp, bq int32
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG int32
	var bH, bI, hw, n8, n9, dS, uk, ul, oa, ob, um, un, uo, up, uq, ur int32
	var us, ut, uu, uv, uw, ux, uy, uz, uA, oc, uB, uC, od, oe, uD, uE int32
	var uF, uG, uH, uI, uJ, uK, uL, uM, uN, uO, uP, hx, of, og, jF, H int32
	var oh, oi, uQ, jG, uR, uS, cq, jH, oj, uT, ok, jI, uU, uV, uW, uX int32
	var ol, uY, ap, uZ, om, jJ, jK, jL, on, fv, jM, u0, u1, cr, jN, oo int32
	var u2, op, jO, u3, u4, u5, u6, u7, aq, u8, oq, dT, dU, dV, dW, dX int32
	var dY, dZ, d0, d1, d2, d3, hy, or, os, ax, ay, az, aA, aB, aC, aD int32
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, hz, ot, ou int32
	var ov, ow, ox, oy, oz, oA, oB, oC, oD, oE, oF, oG, oH, oI, oJ, oK int32
	var oL, oM, oN, oO, oP, bJ, bK, cs, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, ct, cu, cv, cw, cx, cy, cz, cA, u9, va, fw, fx, fy, fz, fA int32
	var fB, fC, fD, fE, fF, oQ, jP, oR, vb, vc, oS, d4, oT, oU, jQ, cB int32
	var vd, D, R, oV, p, oW, oX, ve, hA, jR, vf, vg, oY, vh, oZ, o0 int32
	var o1, vi, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5 int32
	var j6, j7, j8, j9, ka, kb, kc, vj, o2, kd, vk, vl, E, d5, o3, hB int32
	var hC, d6, ke, a0, ar, a1, a2, a3, a4, a5, w, a6, a7, a8, a9, I int32
	var d7, d8, S, T, U, V, W, X, vm, kf, vn, vo, kg, o4, d9, o5 int32
	var k, cC, hD, vp, vq, kh, ki, kj, kk, kl, km, kn, o6, n, al, ea int32
	var vr, vs, fG, fH, fI, fJ, fK, fL, fM, hE, o7, o8, ko, kp, o9, pa int32
	var kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, eb, ec, ed, ee, ef int32
	var eg, eh, ei, ej, ek, vt, vu, q, pb, vv, kB, fN, pc, pd, pe, hF int32
	var fO, kC, vw, pf, fP, fQ, pg, vx, x, am, ph, vy, vz, vA, vB, vC int32
	var vD, vE, vF, vG, vH, pi, hG, kD, el, fR, hH, pj, pk, kE, vI, hI int32
	var vJ, cD, kF, pl, vK, pm, kG, vL, vM, vN, vO, vP, an, pn, po, pp int32
	var pq, pr, hJ, as, vQ, ps, vR, vS, vT, kH, kI, kJ, kK, kL, kM, kN int32
	var kO, pt, pu, vU, vV, kP, pv, pw, px, py, kQ, vW, vX, kR, pz, hK int32
	var hL, hM, hN, hO, hP, hQ, hR, hS, vY, vZ, v0, v1, v2, v3, v4, v5 int32
	var v6, v7, v8, pA, hT, v9, pB, pC, J, pD, pE, wa, kS, wb, hU, wc int32
	var cE, kT, pF, wd, pG, kU, we, wf, wg, wh, kV, wi, pH, pI, pJ, pK int32
	var wj, bL, wk, wl, wm, wn, wo, wp, wq, wr, ws, wt, pL, pM, hV, wu int32
	var cF, kW, pN, wv, pO, kX, ww, wx, wy, wz, wA, pP, hW, hX, hY, hZ int32
	var pQ, pR, h0, pS, pT, wB, pU, wC, pV, kY, r, pW, kZ, pX, wD, wE int32
	var pY, pZ, p0, p1, p2, p3, p4, p5, p6, p7, h1, wF, p8, p9, K, qa int32
	var qb, wG, k0, wH, h2, wI, cG, k1, qc, wJ, qd, k2, wK, wL, wM, wN int32
	var k3, wO, qe, k4, qf, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, wP int32
	var wQ, qg, qh, em, en, eo, ep, eq, er, es, et, eu, ev, qi, f2, wR int32
	var qj, wS, wT, wU, wV, wW, wX, wY, wZ, w0, w1, f3, f4, f5, f6, f7 int32
	var f8, f9, ga, qk, ql, w2, w3, w4, cH, cI, cJ, cK, cL, cM, cN, cO int32
	var cP, h3, qm, qn, w5, w6, w7, w8, w9, xa, xb, xc, xd, xe, k5, k6 int32
	var k7, k8, k9, la, lb, lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm int32
	var cQ, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, cR, bM, bN, cS, cT int32
	var cU, cV, cW, cX, ie, qo, qp, cY, cZ, c0, c1, c2, c3, c4, c5, c6 int32
	var c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, qq, ln, xf, lo int32
	var qr, xg, qs, xh, qt, xi, bO, xj, xk, xl, qu, qv, ew, ex, ey, ez int32
	var eA, eB, eC, eD, eE, eF, qw, qx, eG, eH, eI, eJ, eK, eL, eM, eN int32
	var eO, eP, lp, qy, qz, qA, qB, qC, qD, qE, qF, qG, qH, qI, qJ, qK int32
	var eQ, eR, Y, eS, eT, eU, eV, gb, gc, gd, ge, gf, gg, gh, gi, gj int32
	var lq, qL, xm, xn, xo, bP, gk, t, gl, ig, ih, qM, qN, xp, xq, lr int32
	var qO, qP, xr, ls, qQ, qR, lt, qS, qT, xs, ii, xt, xu, qU, xv, xw int32
	var xx, xy, qV, y, gm, dj, gn, gp, gq, dk, gr, gs, gt, gu, gv, gw int32
	var gx, gy, gz, qW, qX, xz, xA, lu, dl, lv, lw, lx, qY, qZ, xB, ly int32
	var q0, q1, lz, q2, q3, dm, L, dn, xC, xD, q4, ij, xE, q5, q6, eW int32
	var xF, xG, xH, xI, xJ, xK, xL, xM, xN, xO, xP, xQ, xR, xS, xT, xU int64
	var xV, gA, gB, d, e, f, g, h, i, j, ba, bQ, bb, ik, q7, bc int64
	var bR, q8, bd, bS, at, be, il, bT, im, q9, bf, bU, ra, bg, bV, au int64
	var bW, bh, bX, bi, bY, av, bZ, bj, b0, bk, b1, aw, b2, xW, xX, xY int64
	var xZ, x0, x1, x2, x3, x4, x5, x6, x7, x8, x9, ya, yb, yc, yd, ye int64
	var yf, yg, yh, yi, yj, yk, yl, ym, yn, yo, yp, yq, yr, ys, yt, yu int64
	var yv, yw, yx, yy, yz, yA, yB, yC, yD, yE, yF, yG, yH, yI, yJ, yK int64
	var yL, yM, yN, yO, yP, yQ, yR, yS, yT, yU, yV, yW, yX, yY, yZ, y0 int64
	var y1, y2, y3, y4, y5, y6, y7, y8, y9, za, zb, zc, zd, ze, zf, zg int64
	var zh, zi, zj, zk, zl, zm, zn, zo, zp, zq, zr, zs, zt, zu, zv, zw int64
	var zx, zy, zz, zA, zB, zC, zD, zE, zF, zG, zH, zI, zJ, zK, zL, zM int64
	var zN, zO, zP, zQ, zR, zS, zT, zU, zV, zW, zX, zY, zZ, z0, z1, z2 int64
	var z3, z4, z5, z6, z7, z8, z9, Aa, Ab, Ac, Ad, Ae, Af, Ag, Ah, Ai int64
	var Aj, Ak, Al, Am, An, Ao, Ap, Aq, Ar, As, At, Au, Av, Aw, Ax, Ay int64
	var Az, AA, AB, AC, AD, AE, AF, AG, AH, AI, AJ, AK, AL, AM, AN, AO int64
	var AP, AQ, AR, AS, AT, AU, AV, AW, AX, AY, AZ, A0, A1, A2, A3, A4 int64
	var A5, A6 int64
	_, _ = rD, t6
	c = 0
	rb = m.G0
	b = rb - 592
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(c)
	rc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+93)))
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+18)))
	if lA == 2 {
		goto aX
	}
	in = lA
aY:
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+12)))
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+91)))
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	rd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+88)))
	re = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+92)))
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+17)))
	if lE == 2 {
		goto aZ
	}
	eX = lE
a0:
	if eX&3 == 2 {
		goto Y
	}
	lF = 1
	if eX&lF != 0 {
		goto Y
	}
	if in&1 != 0 {
		lK = lF
		goto Z
	}
	gC = m.Env.Malloc(m, int32(8))
	a = m.M
	if gC == 0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(gC)+4)) = 73
	lG = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(lG)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = gC
	lH = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = lH
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(lG)
	*(*int32)(unsafe.Add(a, uint32(l0))) = lH
	lI = m.G1
	*(*int32)(unsafe.Add(a, uint32(gC))) = lI + 52914
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = lI + 493488
	eW = b
e:
	m.G0 = eW + 592
	return
aX:
	in = rc
	goto aY
a:
	*(*uint8)(unsafe.Add(a, uint32(dm)+36)) = uint8(dn)
	xC = *(*int32)(unsafe.Add(a, uint32(L)+8))
	xD = *(*int32)(unsafe.Add(a, uint32(L)+12))
	q4 = m.T0[xD].(func(*base.Module, int32) int32)(m, xC)
	a = m.M
	ij = *(*int32)(unsafe.Add(a, uint32(q4)))
	xE = *(*int32)(unsafe.Add(a, uint32(L)+16))
	*(*int32)(unsafe.Add(a, uint32(q4))) = xE
	if ij == 0 {
		eW = L
		goto e
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < q5 {
		eW = L
		goto e
	}
	q6 = q5 + -1
	*(*int32)(unsafe.Add(a, uint32(ij))) = q6
	if q6 != 0 {
		eW = L
		goto e
	}
	m.Env.X_Py_Dealloc(m, ij)
	a = m.M
	eW = L
	goto e
v:
	lx = *(*int32)(unsafe.Add(a, uint32(dl)+48))
	qY = *(*int32)(unsafe.Add(a, uint32(lx)))
	if 1073741823 < qY {
		goto aa
	}
	qZ = qY + -1
	*(*int32)(unsafe.Add(a, uint32(lx))) = qZ
	if qZ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, lx)
	a = m.M
aa:
	xB = *(*int32)(unsafe.Add(a, uint32(dl)+20))
	if uint32(xB) < 2 {
		goto w
	}
	ly = *(*int32)(unsafe.Add(a, uint32(dl)+32))
	q0 = *(*int32)(unsafe.Add(a, uint32(ly)))
	if 1073741823 < q0 {
		goto w
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(ly))) = q1
	if q1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ly)
	a = m.M
w:
	lz = *(*int32)(unsafe.Add(a, uint32(dl)+52))
	q2 = *(*int32)(unsafe.Add(a, uint32(lz)))
	if 1073741823 < q2 {
		goto ab
	}
	q3 = q2 + -1
	*(*int32)(unsafe.Add(a, uint32(lz))) = q3
	if q3 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, lz)
	a = m.M
ab:
	Fn1266(m, lw)
	a = m.M
	dm = lu
	L = dl
	dn = lv
	goto a
f:
	qW = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < qW {
		goto ac
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = qX
	if qX != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
ac:
	*(*uint8)(unsafe.Add(a, uint32(y)+36)) = uint8(gz)
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = gy
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = gx
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = gw
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = gv
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = gu
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = gr
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = gs
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = gt
	*(*int32)(unsafe.Add(a, uint32(y))) = gn
	xz = int32(*(*uint16)(unsafe.Add(a, uint32(dj)+68)))
	*(*uint16)(unsafe.Add(a, uint32(y)+37)) = uint16(xz)
	xA = int32(*(*uint8)(unsafe.Add(a, uint32(dj)+70)))
	*(*uint8)(unsafe.Add(a, uint32(y)+39)) = uint8(xA)
	lu = gm
	dl = dj
	lv = gp
	lw = gq
	goto v
x:
	vj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if vj == 0 {
		bP = l0
		gk = l3
		t = b
		gl = z
		ig = N
		ih = s
		goto ad
	}
	zW = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = zW
	zX = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = zX
	zY = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = zY
	zZ = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = zZ
	z0 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = z0
	z1 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = z1
	o2 = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = b + 20
	if 1073741823 < o2 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = o2 + 1
a2:
	kd = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = kd
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = kd
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = s
	vk = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if kd != vk {
		goto y
	}
	vl = m.G2
	E = b + 464
	d5 = b + 493
	o3 = b + 413
	hB = b + 317
	hC = b + 444
	d6 = b + 472
	ke = s
	a0 = jS
	ar = jT
	a1 = jU
	a2 = jV
	a3 = jW
	a4 = jX
	a5 = jY
	w = jZ
	a6 = j0
	a7 = j1
	a8 = j2
	a9 = j3
	I = j4
	d7 = j5
	d8 = j6
	S = j7
	T = j8
	U = j9
	V = ka
	W = kb
	X = kc
ae:
	vm = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if vm == -1 {
		goto a3
	}
	kf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = kf
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = kf
	vn = m.Env.PyDict_Next(m, ke, b+260, b+384, b+456)
	a = m.M
	if vn == kf {
		goto a4
	}
	vo = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = vo + -1
	kg = *(*int32)(unsafe.Add(a, uint32(b)+384))
	o4 = *(*int32)(unsafe.Add(a, uint32(kg)))
	if 1073741823 < o4 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(kg))) = o4 + 1
a5:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+456))
	o5 = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < o5 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = o5 + 1
a6:
	Fn2519(m, b+456, kg)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+464))
	cC = *(*int32)(unsafe.Add(a, uint32(b)+460))
	hD = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if hD == -1 {
		goto a7
	}
	vp = int32(*(*uint16)(unsafe.Add(a, uint32(b)+493)))
	*(*uint16)(unsafe.Add(a, uint32(b)+384)) = uint16(vp)
	vq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+495)))
	*(*uint8)(unsafe.Add(a, uint32(b)+386)) = uint8(vq)
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+492)))
	ki = *(*int32)(unsafe.Add(a, uint32(b)+488))
	kj = *(*int32)(unsafe.Add(a, uint32(b)+484))
	kk = *(*int32)(unsafe.Add(a, uint32(b)+480))
	kl = *(*int32)(unsafe.Add(a, uint32(b)+476))
	km = *(*int32)(unsafe.Add(a, uint32(b)+472))
	kn = *(*int32)(unsafe.Add(a, uint32(b)+468))
	o6 = *(*int32)(unsafe.Add(a, uint32(d9)))
	if o6 <= 1073741823 {
		goto a8
	}
	eb = hD
	ec = kn
	ed = k
	ee = cC
	ef = km
	eg = kl
	eh = kk
	ei = kj
	ej = ki
	ek = kh
g:
	vt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+386)))
	*(*uint8)(unsafe.Add(a, uint32(b)+254)) = uint8(vt)
	vu = int32(*(*uint16)(unsafe.Add(a, uint32(b)+384)))
	*(*uint16)(unsafe.Add(a, uint32(b)+252)) = uint16(vu)
	eG = eb
	eH = ec
	eI = ed
	eJ = ee
	eK = ef
	eL = eg
	eM = eh
	eN = ei
	eO = ej
	eP = ek
z:
	lp = *(*int32)(unsafe.Add(a, uint32(b)+256))
	qy = *(*int32)(unsafe.Add(a, uint32(lp)))
	if 1073741823 < qy {
		eQ = l0
		eR = l3
		Y = b
		eS = eG
		eT = z
		eU = N
		eV = s
		gb = eH
		gc = eI
		gd = eJ
		ge = eK
		gf = eL
		gg = eM
		gh = eN
		gi = eO
		gj = eP
		goto k
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(lp))) = qz
	if qz != 0 {
		eQ = l0
		eR = l3
		Y = b
		eS = eG
		eT = z
		eU = N
		eV = s
		gb = eH
		gc = eI
		gd = eJ
		ge = eK
		gf = eL
		gg = eM
		gh = eN
		gi = eO
		gj = eP
		goto k
	}
	qA = lp
	qB = eG
	qC = eH
	qD = eI
	qE = eJ
	qF = eK
	qG = eL
	qH = eM
	qI = eN
	qJ = eO
	qK = eP
a9:
	m.Env.X_Py_Dealloc(m, qA)
	a = m.M
	eQ = l0
	eR = l3
	Y = b
	eS = qB
	eT = z
	eU = N
	eV = s
	gb = qC
	gc = qD
	gd = qE
	ge = qF
	gf = qG
	gg = qH
	gh = qI
	gi = qJ
	gj = qK
k:
	lq = *(*int32)(unsafe.Add(a, uint32(Y)+196))
	if lq == 0 {
		goto af
	}
	qL = lq << 3
	if qL+lq == -17 {
		goto af
	}
	xm = *(*int32)(unsafe.Add(a, uint32(Y)+192))
	m.Env.Free(m, xm-qL+-8)
	a = m.M
af:
	if eS == -1 {
		bP = eQ
		gk = eR
		t = Y
		gl = eT
		ig = eU
		ih = eV
		goto ad
	}
	xn = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+254)))
	*(*uint8)(unsafe.Add(a, uint32(Y)+70)) = uint8(xn)
	xo = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+252)))
	*(*uint16)(unsafe.Add(a, uint32(Y)+68)) = uint16(xo)
	y = eQ
	gm = eR
	dj = Y
	gn = eS
	gp = eT
	gq = eU
	dk = eV
	gr = gb
	gs = gc
	gt = gd
	gu = ge
	gv = gf
	gw = gg
	gx = gh
	gy = gi
	gz = gj
	goto f
ba:
	oS = *(*int32)(unsafe.Add(a, uint32(b)+292))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	oT = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = oT
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d4
	oU = oS * 72
	jQ = d4 + oU
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = jQ
	if oS == 0 {
		o0 = d4
		goto bb
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	vd = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	D = b + 476
	R = d4
	oV = oU
bc:
	zo = *(*int64)(unsafe.Add(a, uint32(R)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = zo
	zp = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = zp
	p = R + 20
	oW = R + 16
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	if oX != -2147483612 {
		goto bd
	}
	zq = *(*int64)(unsafe.Add(a, uint32(R)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = zq
	zr = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = zr
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = -2147483612
	zs = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(D))) = zs
	zt = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = zt
	zu = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = zu
	zv = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = zv
	zw = *(*int64)(unsafe.Add(a, uint32(p)+32))
	*(*int64)(unsafe.Add(a, uint32(D)+32)) = zw
	zx = *(*int64)(unsafe.Add(a, uint32(p)+40))
	*(*int64)(unsafe.Add(a, uint32(D)+40)) = zx
	ve = *(*int32)(unsafe.Add(a, uint32(p)+48))
	*(*int32)(unsafe.Add(a, uint32(D)+48)) = ve
	if cB != 0 {
		goto be
	}
	jR = 1
ag:
	Fn979(m, b+472)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = jR
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = cB
	zy = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = zy
	zz = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = zz
	zA = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = zA
	zB = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = zB
	zC = *(*int64)(unsafe.Add(a, uint32(D)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = zC
	zD = *(*int64)(unsafe.Add(a, uint32(D)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = zD
	zE = *(*int64)(unsafe.Add(a, uint32(D)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = zE
	zF = *(*int64)(unsafe.Add(a, uint32(D)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = zF
	vf = *(*int32)(unsafe.Add(a, uint32(D)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = vf
	oY = -2147483636
bf:
	zO = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = zO
	zP = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(R))) = zP
	zQ = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(p))) = zQ
	zR = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = zR
	zS = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = zS
	zT = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = zT
	zU = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = zU
	zV = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = zV
	vh = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = vh
	*(*int32)(unsafe.Add(a, uint32(oW))) = oY
	oZ = oV + -72
	if oZ != 0 {
		R = R + 72
		oV = oZ
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = jQ
	o0 = jQ
bb:
	o1 = b + 192
	Fn1884(m, o1)
	a = m.M
	Fn1885(m, o1)
	a = m.M
	vi = base.I32_div_u_s(o0-d4, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = vi
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d4
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = oT
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	lu = l3
	dl = b
	lv = z
	lw = N
	goto v
a1:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	bl = m.Env.PyDict_New(m)
	a = m.M
	if bl == 0 {
		goto bg
	}
	if lB == 255 {
		goto bh
	}
	lL = lB
bi:
	switch lL & 255 {
	default:
	case 1:
		do = eX
		io = 0
		eY = 1
		eZ = c
		gD = c
		goto ah
	case 2:
		goto bj
	}
	lM = m.Env.PyDict_New(m)
	a = m.M
	if lM == 0 {
		goto bk
	}
	lN = 0
	lO = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if lO != 0 {
		goto bl
	}
	lP = lN
bm:
	lQ = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if lQ != 0 {
		goto bn
	}
	lR = 0
bo:
	do = lM
	io = 2
	eY = lN
	eZ = lP
	gD = lR
ah:
	lT = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < lT {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = lT + 1
bp:
	rf = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = bl
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+36)))
	lU = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+36)) = uint8(lU)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = rf
	rg = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = rg + 297
	lV = m.Env.PySet_New(m, lU)
	a = m.M
	if lV != 0 {
		goto bq
	}
	gE = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if gE == 0 {
		goto br
	}
	rh = m.G1
	ri = *(*int32)(unsafe.Add(a, uint32(gE)+4))
	rj = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[21])))
	if rj == 2 {
		goto bs
	}
	Fn187(m, b+591)
	a = m.M
bs:
	rk = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[22])))
	if ri == rl {
		goto bt
	}
	gF = b + 552
	lW = 0
	rm = m.G0
	lX = 48
	A = rm - lX
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = gE
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+8)) = uint8(lW)
	*(*uint8)(unsafe.Add(a, uint32(A)+36)) = uint8(lW)
	rn = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+47)) = uint8(rn)
	Fn3039(m, A+36, A+47)
	a = m.M
	xF = *(*int64)(unsafe.Add(a, uint32(A)+32))
	*(*int64)(unsafe.Add(a, uint32(gF)+24)) = xF
	xG = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(gF)+16)) = xG
	xH = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(gF)+8)) = xH
	xI = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(gF))) = xI
	m.G0 = A + lX
bu:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	gG = b + 552
	xJ = *(*int64)(unsafe.Add(a, uint32(gG)))
	*(*int64)(unsafe.Add(a, uint32(b)+460)) = xJ
	xK = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = xK
	xL = *(*int64)(unsafe.Add(a, uint32(gG)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = xL
	xM = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = xM
	xN = *(*int64)(unsafe.Add(a, uint32(gG)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+476)) = xN
	xO = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = xO
	xP = *(*int64)(unsafe.Add(a, uint32(gG)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+484)) = xP
	xQ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = xQ
	ro = *(*int32)(unsafe.Add(a, uint32(b)+488))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ro
	if eY != 0 {
		goto A
	}
	lY = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < lY {
		goto A
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = lZ
	if lZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
A:
	l4 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < l4 {
		dm = l3
		L = b
		dn = z
		goto a
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = l5
	if l5 != 0 {
		dm = l3
		L = b
		dn = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	dm = l3
	L = b
	dn = z
	goto a
Y:
	if in&1 != 0 {
		goto bv
	}
	lJ = 2
bw:
	lK = lJ
	goto Z
aZ:
	eX = re
	goto a0
bv:
	lJ = 3
	goto bw
bg:
	vc = m.G1
	Fn167(m, vc+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	vb = m.G1
	Fn167(m, vb+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	lS = 1
	do = eX
	io = lS
	eY = lS
	eZ = c
	gD = c
	goto ah
bh:
	lL = lC
	goto bi
bl:
	lP = lO + 8
	goto bm
bn:
	lR = lQ + 8
	goto bo
bt:
	Fn193(m, gE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(lK)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bl
	l6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lV
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = do
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eZ
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gD
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = io
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l6
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 34359738368
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+90)))
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(rp)
	rq = *(*int32)(unsafe.Add(a, uint32(l2)))
	gH = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if lD == 2 {
		goto bx
	}
	l7 = lD
by:
	l8 = 1
	Fn2518(m, b+280, rq, gH, l7&l8)
	a = m.M
	N = b + 36
	rr = *(*int32)(unsafe.Add(a, uint32(b)+280))
	switch rr + l8 {
	case 0:
		goto bz
	case 1:
		goto ba
	default:
	}
	xR = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = xR
	xS = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = xS
	xT = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = xT
	xU = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = xU
	xV = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0))) = xV
	lu = l3
	dl = b
	lv = z
	lw = N
	goto v
br:
	Fn189(m, b+552)
	a = m.M
	goto bu
bx:
	l7 = rd
	goto by
bz:
	s = *(*int32)(unsafe.Add(a, uint32(b)+284))
	rs = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if rs == 1 {
		goto bA
	}
	rt = m.G1
	ru = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	l9 = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[3])))
	if l9 != 0 {
		ip = l9
		goto bB
	}
	rv = Fn267(m)
	a = m.M
	ip = rv
bB:
	rw = m.G1
	rx = *(*int32)(unsafe.Add(a, uint32(ip)+4))
	ry = *(*int32)(unsafe.Add(a, uint32(ip)))
	ma = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[4])))
	if ma != 0 {
		b3 = ma
		goto bC
	}
	rz = Fn268(m)
	a = m.M
	b3 = rz
bC:
	rA = *(*int32)(unsafe.Add(a, uint32(rx)+12))
	rB = m.T0[rA].(func(*base.Module, int32) int32)(m, ry)
	a = m.M
	mb = 8
	gA = *(*int64)(unsafe.Add(a, uint32(b3+mb)))
	gB = gA ^ base.I64_extend_i32_u(rB)
	d = 56
	e = 65280
	f = 40
	g = 16711680
	h = 24
	i = 4278190080
	j = 8
	ba = -6364136223846793006
	bQ = (gB<<(uint(d)%64) | gB&e<<(uint(f)%64) | (gB&g<<(uint(h)%64) | gB&i<<(uint(j)%64)) | (int64(uint64(gA)>>(uint(j)%64))&i | int64(uint64(gA)>>(uint(h)%64))&g | (int64(uint64(gA)>>(uint(f)%64))&e | int64(uint64(gA)>>(uint(d)%64))))) * ba
	bb = 3278503208170049880
	ik = bQ<<(uint(d)%64) | bQ&e<<(uint(f)%64) | (bQ&g<<(uint(h)%64) | bQ&i<<(uint(j)%64)) | (int64(uint64(bQ)>>(uint(j)%64))&i | int64(uint64(bQ)>>(uint(h)%64))&g | (int64(uint64(bQ)>>(uint(f)%64))&e | int64(uint64(bQ)>>(uint(d)%64)))) ^ gB*bb
	q7 = *(*int64)(unsafe.Add(a, uint32(b3)+56))
	bc = ik ^ q7
	bR = (bc<<(uint(d)%64) | bc&e<<(uint(f)%64) | (bc&g<<(uint(h)%64) | bc&i<<(uint(j)%64)) | (int64(uint64(bc)>>(uint(j)%64))&i | int64(uint64(bc)>>(uint(h)%64))&g | (int64(uint64(bc)>>(uint(f)%64))&e | int64(uint64(bc)>>(uint(d)%64))))) * ba
	q8 = *(*int64)(unsafe.Add(a, uint32(b3)+32))
	bd = bc*bb ^ (bR<<(uint(d)%64) | bR&e<<(uint(f)%64) | (bR&g<<(uint(h)%64) | bR&i<<(uint(j)%64)) | (int64(uint64(bR)>>(uint(j)%64))&i | int64(uint64(bR)>>(uint(h)%64))&g | (int64(uint64(bR)>>(uint(f)%64))&e | int64(uint64(bR)>>(uint(d)%64))))) ^ q8
	bS = (bd<<(uint(d)%64) | bd&e<<(uint(f)%64) | (bd&g<<(uint(h)%64) | bd&i<<(uint(j)%64)) | (int64(uint64(bd)>>(uint(j)%64))&i | int64(uint64(bd)>>(uint(h)%64))&g | (int64(uint64(bd)>>(uint(f)%64))&e | int64(uint64(bd)>>(uint(d)%64))))) * ba
	at = bS<<(uint(d)%64) | bS&e<<(uint(f)%64) | (bS&g<<(uint(h)%64) | bS&i<<(uint(j)%64)) | (int64(uint64(bS)>>(uint(j)%64))&i | int64(uint64(bS)>>(uint(h)%64))&g | (int64(uint64(bS)>>(uint(f)%64))&e | int64(uint64(bS)>>(uint(d)%64)))) ^ bd*bb
	be = *(*int64)(unsafe.Add(a, uint32(b3)))
	il = be ^ -1
	bT = (at<<(uint(d)%64) | at&e<<(uint(f)%64) | (at&g<<(uint(h)%64) | at&i<<(uint(j)%64)) | (int64(uint64(at)>>(uint(j)%64))&i | int64(uint64(at)>>(uint(h)%64))&g | (int64(uint64(at)>>(uint(f)%64))&e | int64(uint64(at)>>(uint(d)%64))))) * il
	im = be<<(uint(d)%64) | be&e<<(uint(f)%64) | (be&g<<(uint(h)%64) | be&i<<(uint(j)%64)) | (int64(uint64(be)>>(uint(j)%64))&i | int64(uint64(be)>>(uint(h)%64))&g | (int64(uint64(be)>>(uint(f)%64))&e | int64(uint64(be)>>(uint(d)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = base.I64_rotl(bT<<(uint(d)%64)|bT&e<<(uint(f)%64)|(bT&g<<(uint(h)%64)|bT&i<<(uint(j)%64))|(int64(uint64(bT)>>(uint(j)%64))&i|int64(uint64(bT)>>(uint(h)%64))&g|(int64(uint64(bT)>>(uint(f)%64))&e|int64(uint64(bT)>>(uint(d)%64))))^at*im, at)
	q9 = *(*int64)(unsafe.Add(a, uint32(b3)+48))
	bf = ik ^ q9
	bU = (bf<<(uint(d)%64) | bf&e<<(uint(f)%64) | (bf&g<<(uint(h)%64) | bf&i<<(uint(j)%64)) | (int64(uint64(bf)>>(uint(j)%64))&i | int64(uint64(bf)>>(uint(h)%64))&g | (int64(uint64(bf)>>(uint(f)%64))&e | int64(uint64(bf)>>(uint(d)%64))))) * ba
	ra = *(*int64)(unsafe.Add(a, uint32(b3)+40))
	bg = bf*bb ^ (bU<<(uint(d)%64) | bU&e<<(uint(f)%64) | (bU&g<<(uint(h)%64) | bU&i<<(uint(j)%64)) | (int64(uint64(bU)>>(uint(j)%64))&i | int64(uint64(bU)>>(uint(h)%64))&g | (int64(uint64(bU)>>(uint(f)%64))&e | int64(uint64(bU)>>(uint(d)%64))))) ^ ra
	bV = (bg<<(uint(d)%64) | bg&e<<(uint(f)%64) | (bg&g<<(uint(h)%64) | bg&i<<(uint(j)%64)) | (int64(uint64(bg)>>(uint(j)%64))&i | int64(uint64(bg)>>(uint(h)%64))&g | (int64(uint64(bg)>>(uint(f)%64))&e | int64(uint64(bg)>>(uint(d)%64))))) * ba
	au = bV<<(uint(d)%64) | bV&e<<(uint(f)%64) | (bV&g<<(uint(h)%64) | bV&i<<(uint(j)%64)) | (int64(uint64(bV)>>(uint(j)%64))&i | int64(uint64(bV)>>(uint(h)%64))&g | (int64(uint64(bV)>>(uint(f)%64))&e | int64(uint64(bV)>>(uint(d)%64)))) ^ bg*bb
	bW = (au<<(uint(d)%64) | au&e<<(uint(f)%64) | (au&g<<(uint(h)%64) | au&i<<(uint(j)%64)) | (int64(uint64(au)>>(uint(j)%64))&i | int64(uint64(au)>>(uint(h)%64))&g | (int64(uint64(au)>>(uint(f)%64))&e | int64(uint64(au)>>(uint(d)%64))))) * il
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = base.I64_rotl(bW<<(uint(d)%64)|bW&e<<(uint(f)%64)|(bW&g<<(uint(h)%64)|bW&i<<(uint(j)%64))|(int64(uint64(bW)>>(uint(j)%64))&i|int64(uint64(bW)>>(uint(h)%64))&g|(int64(uint64(bW)>>(uint(f)%64))&e|int64(uint64(bW)>>(uint(d)%64))))^au*im, au)
	bh = ik ^ ra
	bX = (bh<<(uint(d)%64) | bh&e<<(uint(f)%64) | (bh&g<<(uint(h)%64) | bh&i<<(uint(j)%64)) | (int64(uint64(bh)>>(uint(j)%64))&i | int64(uint64(bh)>>(uint(h)%64))&g | (int64(uint64(bh)>>(uint(f)%64))&e | int64(uint64(bh)>>(uint(d)%64))))) * ba
	bi = q7 ^ (bh*bb ^ (bX<<(uint(d)%64) | bX&e<<(uint(f)%64) | (bX&g<<(uint(h)%64) | bX&i<<(uint(j)%64)) | (int64(uint64(bX)>>(uint(j)%64))&i | int64(uint64(bX)>>(uint(h)%64))&g | (int64(uint64(bX)>>(uint(f)%64))&e | int64(uint64(bX)>>(uint(d)%64))))))
	bY = (bi<<(uint(d)%64) | bi&e<<(uint(f)%64) | (bi&g<<(uint(h)%64) | bi&i<<(uint(j)%64)) | (int64(uint64(bi)>>(uint(j)%64))&i | int64(uint64(bi)>>(uint(h)%64))&g | (int64(uint64(bi)>>(uint(f)%64))&e | int64(uint64(bi)>>(uint(d)%64))))) * ba
	av = bY<<(uint(d)%64) | bY&e<<(uint(f)%64) | (bY&g<<(uint(h)%64) | bY&i<<(uint(j)%64)) | (int64(uint64(bY)>>(uint(j)%64))&i | int64(uint64(bY)>>(uint(h)%64))&g | (int64(uint64(bY)>>(uint(f)%64))&e | int64(uint64(bY)>>(uint(d)%64)))) ^ bi*bb
	bZ = (av<<(uint(d)%64) | av&e<<(uint(f)%64) | (av&g<<(uint(h)%64) | av&i<<(uint(j)%64)) | (int64(uint64(av)>>(uint(j)%64))&i | int64(uint64(av)>>(uint(h)%64))&g | (int64(uint64(av)>>(uint(f)%64))&e | int64(uint64(av)>>(uint(d)%64))))) * il
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = base.I64_rotl(bZ<<(uint(d)%64)|bZ&e<<(uint(f)%64)|(bZ&g<<(uint(h)%64)|bZ&i<<(uint(j)%64))|(int64(uint64(bZ)>>(uint(j)%64))&i|int64(uint64(bZ)>>(uint(h)%64))&g|(int64(uint64(bZ)>>(uint(f)%64))&e|int64(uint64(bZ)>>(uint(d)%64))))^av*im, av)
	bj = ik ^ q8
	b0 = (bj<<(uint(d)%64) | bj&e<<(uint(f)%64) | (bj&g<<(uint(h)%64) | bj&i<<(uint(j)%64)) | (int64(uint64(bj)>>(uint(j)%64))&i | int64(uint64(bj)>>(uint(h)%64))&g | (int64(uint64(bj)>>(uint(f)%64))&e | int64(uint64(bj)>>(uint(d)%64))))) * ba
	bk = q9 ^ (bj*bb ^ (b0<<(uint(d)%64) | b0&e<<(uint(f)%64) | (b0&g<<(uint(h)%64) | b0&i<<(uint(j)%64)) | (int64(uint64(b0)>>(uint(j)%64))&i | int64(uint64(b0)>>(uint(h)%64))&g | (int64(uint64(b0)>>(uint(f)%64))&e | int64(uint64(b0)>>(uint(d)%64))))))
	b1 = (bk<<(uint(d)%64) | bk&e<<(uint(f)%64) | (bk&g<<(uint(h)%64) | bk&i<<(uint(j)%64)) | (int64(uint64(bk)>>(uint(j)%64))&i | int64(uint64(bk)>>(uint(h)%64))&g | (int64(uint64(bk)>>(uint(f)%64))&e | int64(uint64(bk)>>(uint(d)%64))))) * ba
	aw = b1<<(uint(d)%64) | b1&e<<(uint(f)%64) | (b1&g<<(uint(h)%64) | b1&i<<(uint(j)%64)) | (int64(uint64(b1)>>(uint(j)%64))&i | int64(uint64(b1)>>(uint(h)%64))&g | (int64(uint64(b1)>>(uint(f)%64))&e | int64(uint64(b1)>>(uint(d)%64)))) ^ bk*bb
	b2 = (aw<<(uint(d)%64) | aw&e<<(uint(f)%64) | (aw&g<<(uint(h)%64) | aw&i<<(uint(j)%64)) | (int64(uint64(aw)>>(uint(j)%64))&i | int64(uint64(aw)>>(uint(h)%64))&g | (int64(uint64(aw)>>(uint(f)%64))&e | int64(uint64(aw)>>(uint(d)%64))))) * il
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = base.I64_rotl(b2<<(uint(d)%64)|b2&e<<(uint(f)%64)|(b2&g<<(uint(h)%64)|b2&i<<(uint(j)%64))|(int64(uint64(b2)>>(uint(j)%64))&i|int64(uint64(b2)>>(uint(h)%64))&g|(int64(uint64(b2)>>(uint(f)%64))&e|int64(uint64(b2)>>(uint(d)%64))))^aw*im, aw)
	Fn293(m, b+456, mb, ru)
	a = m.M
	xW = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = xW
	xX = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = xX
	xY = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = xY
	xZ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = xZ
	x0 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x0
	x1 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x1
bD:
	mc = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if mc == 0 {
		jS = eY
		jT = eZ
		jU = c
		jV = c
		jW = c
		jX = c
		jY = c
		jZ = c
		j0 = c
		j1 = c
		j2 = c
		j3 = c
		j4 = c
		j5 = c
		j6 = c
		j7 = c
		j8 = c
		j9 = c
		ka = c
		kb = c
		kc = c
		goto x
	}
	md = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	me = md + mc*76
	ao = b + 493
	mf = b + 309
	l = b + 464
	mg = b + 421
	mh = b + 413
	mi = b + 444
	mj = b + 317
	mk = b + 180
	u = b + 36
	dp = lC
	gI = eY
	dq = eZ
	dr = gD
	o = md
	ds = c
	e0 = c
	e1 = c
	e2 = c
	e3 = c
	e4 = c
	e5 = c
	dt = c
	du = c
	dv = c
	dw = c
	dx = c
	dy = c
	iq = c
	b4 = c
	b5 = c
	b6 = c
	b7 = c
	b8 = c
	b9 = c
	dz = c
	dA = c
	dB = c
	dC = c
	dD = c
	dE = c
	e6 = c
	e7 = c
	bm = c
	e8 = c
	e9 = c
	fa = c
	fb = c
	fc = c
	fd = c
	Z = c
	aa = c
	ab = c
	ac = c
	ad = c
	ae = c
	af = c
	ag = c
ai:
	gJ = o + 76
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	ir = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if uint32(ir) < 2 {
		goto bE
	}
	ml = 0
	mm = *(*int32)(unsafe.Add(a, uint32(o)+4))
	mn = base.B2i32(ca&1 == ml) & base.B2i32(mm != ml)
	mo = o + 32
	if uint32(ca&255) < 2 {
		gX = ca
		gY = dp
		gZ = dq
		g0 = dr
		dI = mn
		ck = mo
		fk = ds
		goto l
	}
	rC = *(*int32)(unsafe.Add(a, uint32(o)+8))
	is = mm
	it = rC
	gK = mn
	gL = mo
bF:
	if is == 0 {
		gX = ca
		gY = dp
		gZ = dq
		g0 = dr
		dI = gK
		ck = gL
		fk = ds
		goto l
	}
	iu = dp
	bn = it
	iv = dq
	iw = dr
	gM = ds
bG:
	cb = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	ms = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ms {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = ms + 1
bH:
	gN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = gN
	gO = m.Env.PyDict_GetItemRef(m, s, cb, b+384)
	a = m.M
	rD = base.B2i32(gO < gN)
	if gO < gN {
		goto bI
	}
	rE = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if gO != 0 {
		goto bJ
	}
	mt = 0
bK:
	gP = mt
aj:
	mw = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < mw {
		goto ak
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = mx
	if mx != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
ak:
	if gO < gN {
		goto bL
	}
	if gP == 0 {
		mM = cb
		iD = iu
		iE = iv
		iF = iw
		iG = gM
		goto al
	}
	rM = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	rN = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	ix = rM << 4
	v = gP
	iy = iu
	dG = rN
	my = iv
	iz = iw
	dH = gM
bM:
	if ix == 0 {
		goto bN
	}
	iA = 0
	rO = *(*int32)(unsafe.Add(a, uint32(v)+4))
	rP = int32(*(*uint8)(unsafe.Add(a, uint32(rO)+87)))
	if rP&16 != 0 {
		cf = iA
		cg = iy
		ch = my
		ci = iz
		cj = dH
		goto c
	}
	rQ = m.G6
	fe = *(*int32)(unsafe.Add(a, uint32(rQ)))
	if 1073741823 < fe {
		goto B
	}
	rR = m.G6
	*(*int32)(unsafe.Add(a, uint32(rR))) = fe + 1
	if fe == 1073741823 {
		goto B
	}
	rS = m.G6
	*(*int32)(unsafe.Add(a, uint32(rS))) = fe
	if fe != 0 {
		goto B
	}
	rT = m.G6
	m.Env.X_Py_Dealloc(m, rT)
	a = m.M
B:
	rU = *(*int32)(unsafe.Add(a, uint32(dG)))
	switch rU {
	default:
	case 1:
		goto bO
	case 2:
		goto bP
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(dG+4)))
	mz = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < mz {
		cc = gQ
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(gQ))) = mz + 1
	cc = gQ
C:
	gR = m.Env.PyObject_GetItem(m, v, cc)
	a = m.M
	if gR != 0 {
		O = iy
		bo = iz
		cd = dH
		goto am
	}
	gS = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if gS == 0 {
		goto bQ
	}
	rW = m.G1
	rX = *(*int32)(unsafe.Add(a, uint32(gS)+4))
	rY = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[21])))
	if rY == 2 {
		goto bR
	}
	Fn187(m, b+591)
	a = m.M
bR:
	rZ = m.G1
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[22])))
	if rX != r0 {
		goto bS
	}
	Fn193(m, gS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	goto bD
bT:
	if gJ != me {
		dp = nA
		gI = P
		dq = bK
		dr = cs
		o = gJ
		ds = jg
		e0 = nC
		e1 = jh
		e2 = ji
		e3 = jj
		e4 = jk
		e5 = jl
		dt = nD
		du = nE
		dv = nF
		dw = nG
		dx = nH
		dy = nI
		iq = jm
		b4 = nJ
		b5 = nK
		b6 = nL
		b7 = nM
		b8 = nN
		b9 = nO
		dz = nP
		dA = nQ
		dB = nR
		dC = nS
		dD = nT
		dE = nU
		e6 = aR
		e7 = aS
		bm = aT
		e8 = aU
		e9 = aV
		fa = aW
		fb = aX
		fc = aY
		fd = aZ
		Z = ct
		aa = cu
		ab = cv
		ac = cw
		ad = cx
		ae = cy
		af = cz
		ag = cA
		goto ai
	}
	jS = P
	jT = bK
	jU = ao
	jV = l
	jW = nB
	jX = hl
	jY = jg
	jZ = jh
	j0 = ji
	j1 = jj
	j2 = jk
	j3 = jl
	j4 = aR
	j5 = aS
	j6 = aT
	j7 = aU
	j8 = aV
	j9 = aW
	ka = aX
	kb = aY
	kc = aZ
	goto x
an:
	oQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if oQ == 0 {
		y = l0
		gm = l3
		dj = b
		gn = fw
		gp = z
		gq = N
		dk = s
		gr = fx
		gs = fy
		gt = fz
		gu = fA
		gv = fB
		gw = fC
		gx = fD
		gy = fE
		gz = fF
		goto f
	}
	jP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if jP == 0 {
		y = l0
		gm = l3
		dj = b
		gn = fw
		gp = z
		gq = N
		dk = s
		gr = fx
		gs = fy
		gt = fz
		gu = fA
		gv = fB
		gw = fC
		gx = fD
		gy = fE
		gz = fF
		goto f
	}
	oR = jP << 3
	if oR+jP == -17 {
		y = l0
		gm = l3
		dj = b
		gn = fw
		gp = z
		gq = N
		dk = s
		gr = fx
		gs = fy
		gt = fz
		gu = fA
		gv = fB
		gw = fC
		gx = fD
		gy = fE
		gz = fF
		goto f
	}
	m.Env.Free(m, oQ-oR+-8)
	a = m.M
	y = l0
	gm = l3
	dj = b
	gn = fw
	gp = z
	gq = N
	dk = s
	gr = fx
	gs = fy
	gt = fz
	gu = fA
	gv = fB
	gw = fC
	gx = fD
	gy = fE
	gz = fF
	goto f
ao:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ak = *(*int32)(unsafe.Add(a, uint32(o)+56))
	nV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741824 <= nV {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = nV + 1
bU:
	nW = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = ak
	if fu != 2 {
		goto bV
	}
	tr = *(*int32)(unsafe.Add(a, uint32(o)+68))
	dS = tr
h:
	uk = *(*int32)(unsafe.Add(a, uint32(o)+60))
	ul = *(*int32)(unsafe.Add(a, uint32(o)+64))
	Fn1963(m, b+384, dS+8, uk, ul, Q)
	a = m.M
	oa = *(*int32)(unsafe.Add(a, uint32(b)+384))
	switch oa + 1 {
	default:
	case 1:
		goto bW
	case 2, 4:
		goto bX
	case 3:
		goto bY
	}
	ob = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if ob == 0 {
		goto bZ
	}
	um = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn576(m, b+456, um, ak, ob)
	a = m.M
	un = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if un == 0 {
		jK = ai
		goto D
	}
	uo = int32(*(*uint16)(unsafe.Add(a, uint32(ao))))
	*(*uint16)(unsafe.Add(a, uint32(b)+256)) = uint16(uo)
	up = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+258)) = uint8(up)
	uq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+492)))
	ur = *(*int32)(unsafe.Add(a, uint32(b)+488))
	us = *(*int32)(unsafe.Add(a, uint32(b)+484))
	ut = *(*int32)(unsafe.Add(a, uint32(b)+480))
	uu = *(*int32)(unsafe.Add(a, uint32(b)+476))
	uv = *(*int32)(unsafe.Add(a, uint32(b)+472))
	uw = *(*int32)(unsafe.Add(a, uint32(b)+468))
	ux = *(*int32)(unsafe.Add(a, uint32(b)+464))
	ax = 1
	ay = ai
	az = aj
	aA = uw
	aB = ux
	aC = bm
	aD = uv
	aE = uu
	aF = ut
	aG = us
	aH = ur
	aI = uq
	aJ = Z
	aK = aa
	aL = ab
	aM = ac
	aN = ad
	aO = ae
	aP = af
	aQ = ag
i:
	hz = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = nW
	if hz == 0 {
		bJ = ax
		bK = ay
		cs = az
		aR = aA
		aS = aB
		aT = aC
		aU = aD
		aV = aE
		aW = aF
		aX = aG
		aY = aH
		aZ = aI
		ct = aJ
		cu = aK
		cv = aL
		cw = aM
		cx = aN
		cy = aO
		cz = aP
		cA = aQ
		goto d
	}
	ot = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < ot {
		bJ = ax
		bK = ay
		cs = az
		aR = aA
		aS = aB
		aT = aC
		aU = aD
		aV = aE
		aW = aF
		aX = aG
		aY = aH
		aZ = aI
		ct = aJ
		cu = aK
		cv = aL
		cw = aM
		cx = aN
		cy = aO
		cz = aP
		cA = aQ
		goto d
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(hz))) = ou
	if ou != 0 {
		bJ = ax
		bK = ay
		cs = az
		aR = aA
		aS = aB
		aT = aC
		aU = aD
		aV = aE
		aW = aF
		aX = aG
		aY = aH
		aZ = aI
		ct = aJ
		cu = aK
		cv = aL
		cw = aM
		cx = aN
		cy = aO
		cz = aP
		cA = aQ
		goto d
	}
	ov = hz
	ow = ax
	ox = ay
	oy = az
	oz = aA
	oA = aB
	oB = aC
	oC = aD
	oD = aE
	oE = aF
	oF = aG
	oG = aH
	oH = aI
	oI = aJ
	oJ = aK
	oK = aL
	oL = aM
	oM = aN
	oN = aO
	oO = aP
	oP = aQ
b0:
	m.Env.X_Py_Dealloc(m, ov)
	a = m.M
	bJ = ow
	bK = ox
	cs = oy
	aR = oz
	aS = oA
	aT = oB
	aU = oC
	aV = oD
	aW = oE
	aX = oF
	aY = oG
	aZ = oH
	ct = oI
	cu = oJ
	cv = oK
	cw = oL
	cx = oM
	cy = oN
	cz = oO
	cA = oP
d:
	if bJ == -1 {
		goto bT
	}
	u9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+258)))
	*(*uint8)(unsafe.Add(a, uint32(b)+70)) = uint8(u9)
	va = int32(*(*uint16)(unsafe.Add(a, uint32(b)+256)))
	*(*uint16)(unsafe.Add(a, uint32(b)+68)) = uint16(va)
	fw = bJ
	fx = aR
	fy = aS
	fz = aT
	fA = aU
	fB = aV
	fC = aW
	fD = aX
	fE = aY
	fF = aZ
	goto an
ap:
	s1 = int32(*(*uint8)(unsafe.Add(a, uint32(iJ)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+358)) = uint8(s1)
	s2 = int32(*(*uint16)(unsafe.Add(a, uint32(iJ))))
	*(*uint16)(unsafe.Add(a, uint32(b)+356)) = uint16(s2)
	if g7 == -1 {
		fu = cl
		nA = g8
		P = cm
		ai = fs
		aj = iK
		nB = iL
		hl = iM
		jg = g9
		nC = iN
		jh = ha
		ji = hb
		jj = hc
		jk = hd
		jl = he
		nD = iO
		nE = iP
		nF = iQ
		nG = iR
		nH = iS
		nI = iT
		jm = ft
		nJ = iU
		nK = iV
		nL = iW
		nM = iX
		nN = iY
		nO = iZ
		nP = i0
		nQ = i1
		nR = i2
		nS = i3
		nT = i4
		nU = i5
		goto ao
	}
	s3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+358)))
	*(*uint8)(unsafe.Add(a, uint32(b)+274)) = uint8(s3)
	s4 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+356)))
	*(*uint16)(unsafe.Add(a, uint32(b)+272)) = uint16(s4)
	if g7 != 0 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ft
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = cl
	nn = cm * 72
	i6 = cl + nn
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = i6
	if cm == 0 {
		jf = cl
		hk = fs
		goto E
	}
	F = cl
	no = nn
	i7 = fs
b2:
	hf = *(*int32)(unsafe.Add(a, uint32(F+56)))
	if hf == -2 {
		goto b3
	}
	yA = *(*int64)(unsafe.Add(a, uint32(F+60)))
	*(*int64)(unsafe.Add(a, uint32(mk))) = yA
	s5 = *(*int32)(unsafe.Add(a, uint32(F+68)))
	*(*int32)(unsafe.Add(a, uint32(mk)+8)) = s5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = hf
	yB = *(*int64)(unsafe.Add(a, uint32(F)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = yB
	yC = *(*int64)(unsafe.Add(a, uint32(F)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = yC
	yD = *(*int64)(unsafe.Add(a, uint32(F)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = yD
	yE = *(*int64)(unsafe.Add(a, uint32(F)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = yE
	yF = *(*int64)(unsafe.Add(a, uint32(F)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = yF
	yG = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = yG
	yH = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = yH
	s6 = m.G1
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[2])))
	if s7 <= 0 {
		goto b4
	}
	hg = *(*int32)(unsafe.Add(a, uint32(o)+56))
	np = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < np {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(hg))) = np + 1
b5:
	nq = *(*int32)(unsafe.Add(a, uint32(o)+64))
	nr = *(*int32)(unsafe.Add(a, uint32(o)+60))
	if hf == -1 {
		goto b6
	}
	hh = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if hh != hf {
		goto aq
	}
	hi = b + 176
	s8 = m.G0
	cn = s8 - 16
	m.G0 = cn
	i8 = 4
	ns = *(*int32)(unsafe.Add(a, uint32(hi)))
	s9 = *(*int32)(unsafe.Add(a, uint32(hi)+4))
	nt = ns << 1
	if uint32(i8) < uint32(nt) {
		goto b7
	}
	i9 = i8
b8:
	Fn259(m, cn+i8, ns, s9, i9, 8, 16)
	a = m.M
	ta = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	if ta != 1 {
		goto b9
	}
	tb = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	tc = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	Fn257(m, tb, tc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	sW = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if sW == 0 {
		goto ca
	}
	sX = *(*int32)(unsafe.Add(a, uint32(bn)+16))
	sY = *(*int32)(unsafe.Add(a, uint32(bn)+20))
	Fn1958(m, b+72, sX, sY)
	a = m.M
ca:
	if g5 == 0 {
		goto cb
	}
	m5 = dJ
	m6 = dE
	m7 = dz
	m8 = dA
	m9 = dB
	na = fr
	nb = dC
	nc = dD
	nd = bn
	ne = dz
	nf = dA
	ng = dB
	nh = dC
	ni = dD
	nj = dE
cc:
	cl = m5
	iJ = b + 368
	g7 = g4
	g8 = m6
	nk = m7
	nl = m8
	nm = m9
	cm = na
	fs = nb
	iK = nc
	iL = gK
	iM = gL
	g9 = g6
	iN = e0
	ha = e1
	hb = e2
	hc = e3
	hd = e4
	he = e5
	iO = dt
	iP = du
	iQ = dv
	iR = dw
	iS = dx
	iT = dy
	ft = nd
	iU = dK
	iV = dL
	iW = dM
	iX = dN
	iY = dO
	iZ = dP
	i0 = ne
	i1 = nf
	i2 = ng
	i3 = nh
	i4 = ni
	i5 = nj
	goto ap
bL:
	sM = int32(*(*uint16)(unsafe.Add(a, uint32(mf))))
	*(*uint16)(unsafe.Add(a, uint32(b)+256)) = uint16(sM)
	sN = int32(*(*uint8)(unsafe.Add(a, uint32(mf)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+258)) = uint8(sN)
	sO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+308)))
	sP = *(*int32)(unsafe.Add(a, uint32(b)+304))
	sQ = *(*int32)(unsafe.Add(a, uint32(b)+300))
	sR = *(*int32)(unsafe.Add(a, uint32(b)+296))
	sS = *(*int32)(unsafe.Add(a, uint32(b)+292))
	sT = *(*int32)(unsafe.Add(a, uint32(b)+288))
	sU = *(*int32)(unsafe.Add(a, uint32(b)+284))
	sV = *(*int32)(unsafe.Add(a, uint32(b)+280))
	fr = sV
	g4 = 1
	g5 = 0
	dJ = sU
	g6 = gM
	dK = sO
	dL = sP
	dM = sQ
	dN = sR
	dO = sS
	dP = sT
	goto m
l:
	if dI != 0 {
		goto F
	}
	Fn610(m, b+456, ck, s)
	a = m.M
	sl = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if sl != 0 {
		goto cd
	}
	mO = *(*int32)(unsafe.Add(a, uint32(b)+460))
	if mO == 0 {
		goto F
	}
	Fn1873(m, b+456, mO)
	a = m.M
	iH = *(*int32)(unsafe.Add(a, uint32(b)+460))
	mP = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if mP != -1 {
		goto ce
	}
	if iH == 2 {
		goto F
	}
	sm = *(*int32)(unsafe.Add(a, uint32(b)+464))
	g1 = iH
	g2 = sm
	g3 = -1
	iI = gI
	fl = e0
	fm = e1
	fn = e2
	fo = e3
	fp = e4
	fq = e5
ar:
	sH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if sH == 0 {
		goto cf
	}
	sI = *(*int32)(unsafe.Add(a, uint32(o)+48))
	sJ = *(*int32)(unsafe.Add(a, uint32(o)+52))
	Fn1958(m, b+72, sI, sJ)
	a = m.M
cf:
	if g3 != -1 {
		goto cg
	}
	mQ = g1
	mR = dy
	mS = dt
	mT = du
	mU = dv
	mV = g2
	mW = dw
	mX = dx
	mY = dt
	mZ = du
	m0 = dv
	m1 = dw
	m2 = dx
	m3 = dy
	m4 = ck
ch:
	cl = mQ
	iJ = b + 192
	g7 = g3
	g8 = mR
	nk = mS
	nl = mT
	nm = mU
	cm = mV
	fs = mW
	iK = mX
	iL = dI
	iM = ck
	g9 = fk
	iN = fl
	ha = fm
	hb = fn
	hc = fo
	hd = fp
	he = fq
	iO = mY
	iP = mZ
	iQ = m0
	iR = m1
	iS = m2
	iT = m3
	ft = m4
	iU = b4
	iV = b5
	iW = b6
	iX = b7
	iY = b8
	iZ = b9
	i0 = dz
	i1 = dA
	i2 = dB
	i3 = dC
	i4 = dD
	i5 = dE
	goto ap
bE:
	mp = 0
	mq = base.B2i32(ca&1 == mp) & base.B2i32(ir != mp)
	mr = o + 32
	if uint32(ca&255) < 2 {
		gX = ca
		gY = dp
		gZ = dq
		g0 = dr
		dI = mq
		ck = mr
		fk = ds
		goto l
	}
	is = ir
	it = o + 4
	gK = mq
	gL = mr
	goto bF
ci:
	gX = mM
	gY = iD
	gZ = iE
	g0 = iF
	dI = gK
	ck = gL
	fk = iG
	goto l
bI:
	dF = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if dF == 0 {
		goto cj
	}
	rF = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	rH = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[21])))
	if rH == 2 {
		goto ck
	}
	Fn187(m, b+591)
	a = m.M
ck:
	rI = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[22])))
	if rG == rJ {
		goto cl
	}
	mu = 0
	rK = m.G0
	mv = 48
	B = rK - mv
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = dF
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(B)+8)) = uint8(mu)
	*(*uint8)(unsafe.Add(a, uint32(B)+36)) = uint8(mu)
	rL = 1
	*(*uint8)(unsafe.Add(a, uint32(B)+47)) = uint8(rL)
	Fn3039(m, B+36, B+47)
	a = m.M
	x2 = *(*int64)(unsafe.Add(a, uint32(B)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = x2
	x3 = *(*int64)(unsafe.Add(a, uint32(B)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = x3
	x4 = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = x4
	x5 = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(l))) = x5
	m.G0 = B + mv
	x6 = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = x6
	x7 = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = x7
	x8 = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = x8
	x9 = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = x9
	gP = dF
	goto aj
bJ:
	mt = rE
	goto bK
cl:
	Fn193(m, dF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	Fn189(m, b+280)
	a = m.M
	gP = dF
	goto aj
al:
	mN = bn + 24
	if mN != it+is*24 {
		iu = iD
		bn = mN
		iv = iE
		iw = iF
		gM = iG
		goto bG
	}
	goto ci
cm:
	mM = v
	iD = cg
	iE = ch
	iF = ci
	iG = cj
	goto al
c:
	mK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < mK {
		goto as
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = mL
	if mL != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
as:
	if cf != 0 {
		ix = ix + -16
		v = cf
		iy = cg
		dG = dG + 16
		my = ch
		iz = ci
		dH = cj
		goto bM
	}
	goto cm
am:
	iB = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < iB {
		ce = iB
		goto at
	}
	gV = iB + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = gV
	if gV != 0 {
		ce = gV
		goto at
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
	ce = gV
at:
	if gR == 0 {
		goto cn
	}
	cf = gR
	cg = O
	ch = ce
	ci = bo
	cj = cd
	goto c
co:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	sh = m.G1
	Fn167(m, sh+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	mE = -1
	r6 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(r6)+84))
	if gT&268435456 == 0 {
		goto cq
	}
	fr = v
	g4 = mE
	g5 = 1
	dJ = 0
	g6 = dH
	dK = b4
	dL = b5
	dM = b6
	dN = b7
	dO = b8
	dP = b9
	goto m
bP:
	yb = int64(*(*uint32)(unsafe.Add(a, uint32(dG+4))))
	mB = m.Env.PyLong_FromLongLong(m, 0-yb)
	a = m.M
	if mB == 0 {
		goto cp
	}
	cc = mB
	goto C
bO:
	ya = int64(*(*uint32)(unsafe.Add(a, uint32(dG+4))))
	mA = m.Env.PyLong_FromUnsignedLongLong(m, ya)
	a = m.M
	if mA != 0 {
		cc = mA
		goto C
	}
	rV = m.G1
	Fn167(m, rV+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	r3 = *(*int32)(unsafe.Add(a, uint32(b)+400))
	r4 = *(*int32)(unsafe.Add(a, uint32(b)+404))
	r5 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	O = r5
	bo = r4
	cd = r3
	goto am
bQ:
	Fn189(m, b+384)
	a = m.M
	goto au
bS:
	mC = 0
	r1 = m.G0
	mD = 48
	C = r1 - mD
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = gS
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(C)+8)) = uint8(mC)
	*(*uint8)(unsafe.Add(a, uint32(C)+36)) = uint8(mC)
	r2 = 1
	*(*uint8)(unsafe.Add(a, uint32(C)+47)) = uint8(r2)
	Fn3039(m, C+36, C+47)
	a = m.M
	yc = *(*int64)(unsafe.Add(a, uint32(C)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = yc
	yd = *(*int64)(unsafe.Add(a, uint32(C)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = yd
	ye = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = ye
	yf = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(l))) = yf
	m.G0 = C + mD
	yg = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = yg
	yh = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = yh
	yi = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = yi
	yj = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = yj
	goto au
cq:
	r7 = m.G6
	ff = *(*int32)(unsafe.Add(a, uint32(r7)))
	if 1073741823 < ff {
		gU = gT
		goto G
	}
	r8 = m.G6
	*(*int32)(unsafe.Add(a, uint32(r8))) = ff + 1
	if ff == 1073741823 {
		gU = gT
		goto G
	}
	r9 = m.G6
	*(*int32)(unsafe.Add(a, uint32(r9))) = ff
	if ff != 0 {
		gU = gT
		goto G
	}
	sa = m.G6
	m.Env.X_Py_Dealloc(m, sa)
	a = m.M
	sb = *(*int32)(unsafe.Add(a, uint32(v)+4))
	sc = *(*int32)(unsafe.Add(a, uint32(sb)+84))
	gU = sc
G:
	if gU&536870912 != 0 {
		fr = v
		g4 = mE
		g5 = 1
		dJ = 1
		g6 = dH
		dK = b4
		dL = b5
		dM = b6
		dN = b7
		dO = b8
		dP = b9
		goto m
	}
	sd = m.G14
	fg = *(*int32)(unsafe.Add(a, uint32(sd)))
	if 1073741823 < fg {
		goto H
	}
	se = m.G14
	*(*int32)(unsafe.Add(a, uint32(se))) = fg + 1
	if fg == 1073741823 {
		goto H
	}
	sf = m.G14
	*(*int32)(unsafe.Add(a, uint32(sf))) = fg
	if fg != 0 {
		goto H
	}
	sg = m.G14
	m.Env.X_Py_Dealloc(m, sg)
	a = m.M
H:
	ah = m.Env.Malloc(m, int32(72))
	a = m.M
	if ah == 0 {
		goto co
	}
	fh = *(*int32)(unsafe.Add(a, uint32(v)))
	if fh < 1073741824 {
		goto cr
	}
	fi = m.G1
	yk = *(*int64)(unsafe.Add(a, uint32(fi)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = yk
	yl = *(*int64)(unsafe.Add(a, uint32(fi)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = yl
	ym = *(*int64)(unsafe.Add(a, uint32(fi)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = ym
	yn = *(*int64)(unsafe.Add(a, uint32(fi)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = yn
	yo = *(*int64)(unsafe.Add(a, uint32(fi)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(l))) = yo
I:
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = v
	mF = -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = mF
	yu = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = yu
	yv = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(ah)+16)) = yv
	yw = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(ah)+24)) = yw
	yx = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(ah)+32)) = yx
	yy = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(ah)+40)) = yy
	yz = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(ah)+48)) = yz
	*(*int32)(unsafe.Add(a, uint32(ah)+56)) = mF
	mG = 0
	fr = ah
	g4 = mG
	g5 = mG
	dJ = 1
	g6 = dH
	dK = b4
	dL = b5
	dM = b6
	dN = b7
	dO = b8
	dP = b9
	goto m
cr:
	*(*int32)(unsafe.Add(a, uint32(v))) = fh + 1
	fj = m.G1
	yp = *(*int64)(unsafe.Add(a, uint32(fj)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(l))) = yp
	yq = *(*int64)(unsafe.Add(a, uint32(fj)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = yq
	yr = *(*int64)(unsafe.Add(a, uint32(fj)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = yr
	ys = *(*int64)(unsafe.Add(a, uint32(fj)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = ys
	yt = *(*int64)(unsafe.Add(a, uint32(fj)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = yt
	if fh == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = fh
	if fh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto I
cn:
	if cd == 0 {
		cf = gR
		cg = O
		ch = ce
		ci = bo
		cj = cd
		goto c
	}
	if bo == 0 {
		goto cs
	}
	mH = *(*int32)(unsafe.Add(a, uint32(O)))
	if mH == 0 {
		goto ct
	}
	m.T0[mH].(func(*base.Module, int32))(m, bo)
	a = m.M
ct:
	si = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if si == 0 {
		cf = iA
		cg = O
		ch = ce
		ci = bo
		cj = cd
		goto c
	}
	m.Env.Free(m, bo)
	a = m.M
	cf = iA
	cg = O
	ch = ce
	ci = bo
	cj = cd
	goto c
cs:
	sj = m.G1
	sk = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[2])))
	if 0 < sk {
		goto cu
	}
	Fn224(m, O)
	a = m.M
	gW = 0
J:
	cf = 0
	cg = O
	ch = ce
	ci = gW
	cj = cd
	goto c
cu:
	iC = 0
	mI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < mI {
		gW = iC
		goto J
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = mJ
	if mJ != 0 {
		gW = iC
		goto J
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	gW = iC
	goto J
F:
	fu = 2
	nA = gY
	P = gI
	ai = gZ
	aj = g0
	nB = dI
	hl = ck
	jg = fk
	nC = e0
	jh = e1
	ji = e2
	jj = e3
	jk = e4
	jl = e5
	nD = dt
	nE = du
	nF = dv
	nG = dw
	nH = dx
	nI = dy
	jm = iq
	nJ = b4
	nK = b5
	nL = b6
	nM = b7
	nN = b8
	nO = b9
	nP = dz
	nQ = dA
	nR = dB
	nS = dC
	nT = dD
	nU = dE
	goto ao
ce:
	sx = int32(*(*uint16)(unsafe.Add(a, uint32(ao))))
	*(*uint16)(unsafe.Add(a, uint32(b)+384)) = uint16(sx)
	sy = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+386)) = uint8(sy)
	sz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+492)))
	sA = *(*int32)(unsafe.Add(a, uint32(b)+488))
	sB = *(*int32)(unsafe.Add(a, uint32(b)+484))
	sC = *(*int32)(unsafe.Add(a, uint32(b)+480))
	sD = *(*int32)(unsafe.Add(a, uint32(b)+476))
	sE = *(*int32)(unsafe.Add(a, uint32(b)+472))
	sF = *(*int32)(unsafe.Add(a, uint32(b)+464))
	sG = *(*int32)(unsafe.Add(a, uint32(b)+468))
	g1 = iH
	g2 = sF
	g3 = mP
	iI = sG
	fl = sz
	fm = sA
	fn = sB
	fo = sC
	fp = sD
	fq = sE
	goto ar
cd:
	sn = int32(*(*uint16)(unsafe.Add(a, uint32(ao))))
	*(*uint16)(unsafe.Add(a, uint32(b)+384)) = uint16(sn)
	so = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+386)) = uint8(so)
	sp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+492)))
	sq = *(*int32)(unsafe.Add(a, uint32(b)+488))
	sr = *(*int32)(unsafe.Add(a, uint32(b)+484))
	ss = *(*int32)(unsafe.Add(a, uint32(b)+480))
	st = *(*int32)(unsafe.Add(a, uint32(b)+476))
	su = *(*int32)(unsafe.Add(a, uint32(b)+472))
	sv = *(*int32)(unsafe.Add(a, uint32(b)+464))
	sw = *(*int32)(unsafe.Add(a, uint32(b)+468))
	g1 = gX
	g2 = sv
	g3 = 1
	iI = sw
	fl = sp
	fm = sq
	fn = sr
	fo = ss
	fp = st
	fq = su
	goto ar
cg:
	sK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+386)))
	*(*uint8)(unsafe.Add(a, uint32(b)+194)) = uint8(sK)
	sL = int32(*(*uint16)(unsafe.Add(a, uint32(b)+384)))
	*(*uint16)(unsafe.Add(a, uint32(b)+192)) = uint16(sL)
	mQ = g2
	mR = fl
	mS = fq
	mT = fp
	mU = fo
	mV = iI
	mW = fn
	mX = fm
	mY = fq
	mZ = fp
	m0 = fo
	m1 = fn
	m2 = fm
	m3 = fl
	m4 = g1
	goto ch
cb:
	sZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+258)))
	*(*uint8)(unsafe.Add(a, uint32(b)+370)) = uint8(sZ)
	s0 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+256)))
	*(*uint16)(unsafe.Add(a, uint32(b)+368)) = uint16(s0)
	m5 = fr
	m6 = dK
	m7 = dP
	m8 = dO
	m9 = dN
	na = dJ
	nb = dM
	nc = dL
	nd = dJ
	ne = dP
	nf = dO
	ng = dN
	nh = dM
	ni = dL
	nj = dK
	goto cc
b1:
	tp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+274)))
	*(*uint8)(unsafe.Add(a, uint32(b)+70)) = uint8(tp)
	tq = int32(*(*uint16)(unsafe.Add(a, uint32(b)+272)))
	*(*uint16)(unsafe.Add(a, uint32(b)+68)) = uint16(tq)
	fw = g7
	fx = cm
	fy = cl
	fz = ft
	fA = nk
	fB = nl
	fC = nm
	fD = fs
	fE = iK
	fF = g8
	goto an
cv:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	tn = m.G1
	to = m.G1
	Fn217(m, to+206009, 145, tn+518420)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = jf
	Fn1885(m, b+456)
	a = m.M
	if gJ != me {
		dp = g8
		gI = cm
		dq = hk
		dr = i6
		o = gJ
		ds = g9
		e0 = iN
		e1 = ha
		e2 = hb
		e3 = hc
		e4 = hd
		e5 = he
		dt = iO
		du = iP
		dv = iQ
		dw = iR
		dx = iS
		dy = iT
		iq = ft
		b4 = iU
		b5 = iV
		b6 = iW
		b7 = iX
		b8 = iY
		b9 = iZ
		dz = i0
		dA = i1
		dB = i2
		dC = i3
		dD = i4
		dE = i5
		goto ai
	}
	jS = cm
	jT = hk
	jU = ao
	jV = l
	jW = iL
	jX = iM
	jY = g9
	jZ = ha
	j0 = hb
	j1 = hc
	j2 = hd
	j3 = he
	j4 = e6
	j5 = e7
	j6 = bm
	j7 = e8
	j8 = e9
	j9 = fa
	ka = fb
	kb = fc
	kc = fd
	goto x
b3:
	jf = F + 72
	hk = i7
	goto E
cw:
	jf = i6
	hk = ja
	goto E
av:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = nw
	jb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	tf = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if jb != tf {
		goto aw
	}
	tg = m.G0
	co = tg - 16
	m.G0 = co
	jc = 4
	nx = *(*int32)(unsafe.Add(a, uint32(u)))
	th = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ny = nx << 1
	if uint32(jc) < uint32(ny) {
		goto cx
	}
	jd = jc
cy:
	Fn259(m, co+jc, nx, th, jd, 8, 72)
	a = m.M
	ti = *(*int32)(unsafe.Add(a, uint32(co)+4))
	if ti != 1 {
		goto cz
	}
	tj = *(*int32)(unsafe.Add(a, uint32(co)+8))
	tk = *(*int32)(unsafe.Add(a, uint32(co)+12))
	Fn257(m, tj, tk)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b6:
	dQ = m.Env.Malloc(m, int32(48))
	a = m.M
	if dQ == 0 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(dQ)+12)) = nq
	*(*int32)(unsafe.Add(a, uint32(dQ)+8)) = nr
	*(*int32)(unsafe.Add(a, uint32(dQ)+4)) = hg
	nv = 1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = nv
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dQ
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 3
	nw = nv
	ja = i7
	goto av
aq:
	te = *(*int32)(unsafe.Add(a, uint32(b)+180))
	hj = te + hh<<4
	*(*int32)(unsafe.Add(a, uint32(hj)+12)) = nq
	*(*int32)(unsafe.Add(a, uint32(hj)+8)) = nr
	*(*int32)(unsafe.Add(a, uint32(hj)+4)) = hg
	nu = 1
	*(*int32)(unsafe.Add(a, uint32(hj))) = nu
	nw = hh + nu
	ja = hh
	goto av
b7:
	i9 = nt
	goto b8
b9:
	td = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	*(*int32)(unsafe.Add(a, uint32(hi))) = i9
	*(*int32)(unsafe.Add(a, uint32(hi)+4)) = td
	m.G0 = cn + 16
	goto aq
aw:
	je = 72
	tm = *(*int32)(unsafe.Add(a, uint32(b)+40))
	base.MemoryCopy(m, tm+jb*je, b+120, je)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jb + 1
	nz = no + -72
	if nz != 0 {
		F = F + je
		no = nz
		i7 = ja
		goto b2
	}
	goto cw
cx:
	jd = ny
	goto cy
cz:
	tl = *(*int32)(unsafe.Add(a, uint32(co)+8))
	*(*int32)(unsafe.Add(a, uint32(u))) = jd
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = tl
	m.G0 = co + 16
	goto aw
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = fu
	dR = *(*int32)(unsafe.Add(a, uint32(o)+68))
	Fn1874(m, b+280, dR+8, b+368, Q)
	a = m.M
	ts = *(*int32)(unsafe.Add(a, uint32(b)+280))
	switch ts + 1 {
	default:
	case 1:
		goto cA
	case 2:
		goto cB
	case 3:
		goto cC
	case 4:
		goto cD
	}
	tT = *(*int32)(unsafe.Add(a, uint32(b)+48))
	tU = *(*int32)(unsafe.Add(a, uint32(b)+284))
	Fn576(m, b+456, tT, ak, tU)
	a = m.M
	yQ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if yQ != 1 {
		goto cE
	}
	tV = int32(*(*uint16)(unsafe.Add(a, uint32(ao))))
	*(*uint16)(unsafe.Add(a, uint32(b)+256)) = uint16(tV)
	tW = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+258)) = uint8(tW)
	tX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+492)))
	tY = *(*int32)(unsafe.Add(a, uint32(b)+488))
	tZ = *(*int32)(unsafe.Add(a, uint32(b)+484))
	t0 = *(*int32)(unsafe.Add(a, uint32(b)+480))
	t1 = *(*int32)(unsafe.Add(a, uint32(b)+476))
	t2 = *(*int32)(unsafe.Add(a, uint32(b)+472))
	t3 = *(*int32)(unsafe.Add(a, uint32(b)+468))
	t4 = *(*int32)(unsafe.Add(a, uint32(b)+464))
	bp = 1
	bq = ai
	br = aj
	bs = t3
	bt = t4
	bu = bm
	bv = t2
	bw = t1
	bx = t0
	by = tZ
	bz = tY
	bA = tX
	bB = Z
	bC = aa
	bD = ab
	bE = ac
	bF = ad
	bG = ae
	bH = af
	bI = ag
K:
	hw = *(*int32)(unsafe.Add(a, uint32(P)))
	if fu != 0 {
		goto cF
	}
	if 1073741823 < hw {
		ax = bp
		ay = bq
		az = br
		aA = bs
		aB = bt
		aC = bu
		aD = bv
		aE = bw
		aF = bx
		aG = by
		aH = bz
		aI = bA
		aJ = bB
		aK = bC
		aL = bD
		aM = bE
		aN = bF
		aO = bG
		aP = bH
		aQ = bI
		goto i
	}
	n8 = hw + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = n8
	if n8 == 0 {
		goto ax
	}
	ax = bp
	ay = bq
	az = br
	aA = bs
	aB = bt
	aC = bu
	aD = bv
	aE = bw
	aF = bx
	aG = by
	aH = bz
	aI = bA
	aJ = bB
	aK = bC
	aL = bD
	aM = bE
	aN = bF
	aO = bG
	aP = bH
	aQ = bI
	goto i
L:
	bp = -1
	bq = jv
	br = jw
	bs = e6
	bt = e7
	bu = bm
	bv = e8
	bw = e9
	bx = fa
	by = fb
	bz = fc
	bA = fd
	bB = jx
	bC = jy
	bD = jz
	bE = jA
	bF = jB
	bG = jC
	bH = jD
	bI = jE
	goto K
cB:
	tI = int32(*(*uint16)(unsafe.Add(a, uint32(mj))))
	*(*uint16)(unsafe.Add(a, uint32(b)+256)) = uint16(tI)
	tJ = int32(*(*uint8)(unsafe.Add(a, uint32(mj)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+258)) = uint8(tJ)
	tK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+316)))
	tL = *(*int32)(unsafe.Add(a, uint32(b)+312))
	tM = *(*int32)(unsafe.Add(a, uint32(b)+308))
	tN = *(*int32)(unsafe.Add(a, uint32(b)+304))
	tO = *(*int32)(unsafe.Add(a, uint32(b)+300))
	tP = *(*int32)(unsafe.Add(a, uint32(b)+296))
	tQ = *(*int32)(unsafe.Add(a, uint32(b)+292))
	tR = *(*int32)(unsafe.Add(a, uint32(b)+288))
	tS = *(*int32)(unsafe.Add(a, uint32(b)+284))
	bp = 1
	bq = ai
	br = aj
	bs = tQ
	bt = tR
	bu = tS
	bv = tP
	bw = tO
	bx = tN
	by = tM
	bz = tL
	bA = tK
	bB = Z
	bC = aa
	bD = ab
	bE = ac
	bF = ad
	bG = ae
	bH = af
	bI = ag
	goto K
cA:
	tu = 1
	*(*uint8)(unsafe.Add(a, uint32(Q)+36)) = uint8(tu)
	tv = *(*int32)(unsafe.Add(a, uint32(b)+284))
	hn = *(*int32)(unsafe.Add(a, uint32(b)+288))
	jn = *(*int32)(unsafe.Add(a, uint32(b)+292))
	nZ = jn * 72
	jo = hn + nZ
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = jo
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = tv
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = hn
	if jn == 0 {
		jt = hn
		goto M
	}
	G = hn
	n0 = nZ
cG:
	n1 = *(*int32)(unsafe.Add(a, uint32(G+56)))
	if n1 == -2 {
		goto cH
	}
	yI = *(*int64)(unsafe.Add(a, uint32(G+60)))
	*(*int64)(unsafe.Add(a, uint32(mi))) = yI
	tw = *(*int32)(unsafe.Add(a, uint32(G+68)))
	*(*int32)(unsafe.Add(a, uint32(mi)+8)) = tw
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = n1
	yJ = *(*int64)(unsafe.Add(a, uint32(G)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = yJ
	yK = *(*int64)(unsafe.Add(a, uint32(G)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = yK
	yL = *(*int64)(unsafe.Add(a, uint32(G)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = yL
	yM = *(*int64)(unsafe.Add(a, uint32(G)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = yM
	yN = *(*int64)(unsafe.Add(a, uint32(G)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = yN
	yO = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = yO
	yP = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = yP
	tx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	ty = *(*int32)(unsafe.Add(a, uint32(o)+60))
	tz = *(*int32)(unsafe.Add(a, uint32(o)+64))
	Fn1961(m, b+456, jm, b+384, tx, ty, tz)
	a = m.M
	jp = *(*int32)(unsafe.Add(a, uint32(b)+44))
	tA = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if jp != tA {
		goto ay
	}
	tB = m.G0
	cp = tB - 16
	m.G0 = cp
	jq = 4
	n2 = *(*int32)(unsafe.Add(a, uint32(u)))
	tC = *(*int32)(unsafe.Add(a, uint32(u)+4))
	n3 = n2 << 1
	if uint32(jq) < uint32(n3) {
		goto cI
	}
	jr = jq
cJ:
	Fn259(m, cp+jq, n2, tC, jr, 8, 72)
	a = m.M
	tD = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	if tD != 1 {
		goto cK
	}
	tE = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	tF = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	Fn257(m, tE, tF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cD:
	Fn1259(m, b+280)
	a = m.M
	hm = *(*int32)(unsafe.Add(a, uint32(P)))
	if fu != 0 {
		goto cL
	}
	if 1073741823 < hm {
		dS = dR
		goto h
	}
	nX = hm + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = nX
	if nX != 0 {
		dS = dR
		goto h
	}
cM:
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	dS = dR
	goto h
cC:
	tt = 1
	*(*uint8)(unsafe.Add(a, uint32(Q)+36)) = uint8(tt)
	Fn1259(m, b+280)
	a = m.M
	jv = ai
	jw = aj
	jx = Z
	jy = aa
	jz = ab
	jA = ac
	jB = ad
	jC = ae
	jD = af
	jE = ag
	goto L
cL:
	if 1073741823 < hm {
		dS = dR
		goto h
	}
	nY = hm + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = nY
	if nY != 0 {
		dS = dR
		goto h
	}
	goto cM
M:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = jt
	Fn1885(m, b+192)
	a = m.M
	jv = jn
	jw = jo
	jx = Z
	jy = aa
	jz = ab
	jA = ac
	jB = ad
	jC = ae
	jD = af
	jE = ag
	goto L
cH:
	jt = G + 72
	goto M
cN:
	jt = jo
	goto M
ay:
	js = 72
	tH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	base.MemoryCopy(m, tH+jp*js, b+456, js)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jp + 1
	n4 = n0 + -72
	if n4 != 0 {
		G = G + js
		n0 = n4
		goto cG
	}
	goto cN
cI:
	jr = n3
	goto cJ
cK:
	tG = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	*(*int32)(unsafe.Add(a, uint32(u))) = jr
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = tG
	m.G0 = cp + 16
	goto ay
cE:
	t5 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	n5 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < n5 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = n5 + 1
cO:
	ju = m.Env.PySet_Add(m, t5, ak)
	a = m.M
	t6 = base.B2i32(-1 < ju)
	if -1 < ju {
		ho = Z
		hp = aa
		hq = ab
		hr = ac
		hs = ad
		ht = ae
		hu = af
		hv = ag
		goto cP
	}
	Fn286(m, b+456)
	a = m.M
	yR = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if yR != 1 {
		goto cQ
	}
	yS = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = yS
	yT = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = yT
	yU = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = yU
	yV = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = yV
cR:
	t7 = int32(*(*uint16)(unsafe.Add(a, uint32(mh))))
	*(*uint16)(unsafe.Add(a, uint32(b)+192)) = uint16(t7)
	t8 = int32(*(*uint8)(unsafe.Add(a, uint32(mh)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+194)) = uint8(t8)
	t9 = *(*int32)(unsafe.Add(a, uint32(b)+384))
	ua = *(*int32)(unsafe.Add(a, uint32(b)+388))
	ub = *(*int32)(unsafe.Add(a, uint32(b)+392))
	uc = *(*int32)(unsafe.Add(a, uint32(b)+396))
	ud = *(*int32)(unsafe.Add(a, uint32(b)+400))
	ue = *(*int32)(unsafe.Add(a, uint32(b)+404))
	uf = *(*int32)(unsafe.Add(a, uint32(b)+408))
	ug = int32(*(*uint8)(unsafe.Add(a, uint32(b)+412)))
	ho = t9
	hp = ua
	hq = ub
	hr = uc
	hs = ud
	ht = ue
	hu = uf
	hv = ug
cP:
	n6 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < n6 {
		goto az
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = n7
	if n7 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
az:
	if -1 < ju {
		goto cS
	}
	uh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+194)))
	*(*uint8)(unsafe.Add(a, uint32(b)+258)) = uint8(uh)
	ui = int32(*(*uint16)(unsafe.Add(a, uint32(b)+192)))
	*(*uint16)(unsafe.Add(a, uint32(b)+256)) = uint16(ui)
	bp = 1
	bq = ai
	br = aj
	bs = hp
	bt = ho
	bu = bm
	bv = hq
	bw = hr
	bx = hs
	by = ht
	bz = hu
	bA = hv
	bB = ho
	bC = hp
	bD = hq
	bE = hr
	bF = hs
	bG = ht
	bH = hu
	bI = hv
	goto K
cQ:
	Fn189(m, b+384)
	a = m.M
	goto cR
cS:
	uj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = uj + 1
	jv = ai
	jw = aj
	jx = ho
	jy = hp
	jz = hq
	jA = hr
	jB = hs
	jC = ht
	jD = hu
	jE = hv
	goto L
ax:
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	ax = bp
	ay = bq
	az = br
	aA = bs
	aB = bt
	aC = bu
	aD = bv
	aE = bw
	aF = bx
	aG = by
	aH = bz
	aI = bA
	aJ = bB
	aK = bC
	aL = bD
	aM = bE
	aN = bF
	aO = bG
	aP = bH
	aQ = bI
	goto i
cF:
	if 1073741823 < hw {
		ax = bp
		ay = bq
		az = br
		aA = bs
		aB = bt
		aC = bu
		aD = bv
		aE = bw
		aF = bx
		aG = by
		aH = bz
		aI = bA
		aJ = bB
		aK = bC
		aL = bD
		aM = bE
		aN = bF
		aO = bG
		aP = bH
		aQ = bI
		goto i
	}
	n9 = hw + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = n9
	if n9 != 0 {
		ax = bp
		ay = bq
		az = br
		aA = bs
		aB = bt
		aC = bu
		aD = bv
		aE = bw
		aF = bx
		aG = by
		aH = bz
		aI = bA
		aJ = bB
		aK = bC
		aL = bD
		aM = bE
		aN = bF
		aO = bG
		aP = bH
		aQ = bI
		goto i
	}
	goto ax
N:
	hy = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = nW
	if hy == 0 {
		bJ = dT
		bK = dU
		cs = aj
		aR = dV
		aS = dW
		aT = dX
		aU = dY
		aV = dZ
		aW = d0
		aX = d1
		aY = d2
		aZ = d3
		ct = Z
		cu = aa
		cv = ab
		cw = ac
		cx = ad
		cy = ae
		cz = af
		cA = ag
		goto d
	}
	or = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < or {
		bJ = dT
		bK = dU
		cs = aj
		aR = dV
		aS = dW
		aT = dX
		aU = dY
		aV = dZ
		aW = d0
		aX = d1
		aY = d2
		aZ = d3
		ct = Z
		cu = aa
		cv = ab
		cw = ac
		cx = ad
		cy = ae
		cz = af
		cA = ag
		goto d
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(hy))) = os
	if os != 0 {
		bJ = dT
		bK = dU
		cs = aj
		aR = dV
		aS = dW
		aT = dX
		aU = dY
		aV = dZ
		aW = d0
		aX = d1
		aY = d2
		aZ = d3
		ct = Z
		cu = aa
		cv = ab
		cw = ac
		cx = ad
		cy = ae
		cz = af
		cA = ag
		goto d
	}
	ov = hy
	ow = dT
	ox = dU
	oy = aj
	oz = dV
	oA = dW
	oB = dX
	oC = dY
	oD = dZ
	oE = d0
	oF = d1
	oG = d2
	oH = d3
	oI = Z
	oJ = aa
	oK = ab
	oL = ac
	oM = ad
	oN = ae
	oO = af
	oP = ag
	goto b0
O:
	Fn1964(m, b+344, jL)
	a = m.M
	on = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741823 < on {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(gH))) = on + 1
cT:
	fv = m.G1
	zc = *(*int64)(unsafe.Add(a, uint32(fv)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = zc
	zd = *(*int64)(unsafe.Add(a, uint32(fv)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = zd
	ze = *(*int64)(unsafe.Add(a, uint32(fv)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = ze
	zf = *(*int64)(unsafe.Add(a, uint32(fv)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = zf
	zg = *(*int64)(unsafe.Add(a, uint32(fv)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(l))) = zg
	jM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	u0 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if jM != u0 {
		goto aA
	}
	u1 = m.G0
	cr = u1 - 16
	m.G0 = cr
	jN = 4
	oo = *(*int32)(unsafe.Add(a, uint32(u)))
	u2 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	op = oo << 1
	if uint32(jN) < uint32(op) {
		goto cU
	}
	jO = jN
cV:
	Fn259(m, cr+jN, oo, u2, jO, 8, 72)
	a = m.M
	u3 = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	if u3 != 1 {
		goto cW
	}
	u4 = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	u5 = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	Fn257(m, u4, u5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	jL = hl
	goto O
D:
	dT = -1
	dU = jK
	dV = e6
	dW = e7
	dX = bm
	dY = e8
	dZ = e9
	d0 = fa
	d1 = fb
	d2 = fc
	d3 = fd
	goto N
bY:
	Fn1259(m, b+384)
	a = m.M
	jK = ai
	goto D
bW:
	uO = 1
	*(*uint8)(unsafe.Add(a, uint32(Q)+36)) = uint8(uO)
	uP = *(*int32)(unsafe.Add(a, uint32(b)+388))
	hx = *(*int32)(unsafe.Add(a, uint32(b)+392))
	of = *(*int32)(unsafe.Add(a, uint32(b)+396))
	og = of * 72
	jF = hx + og
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = jF
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = uP
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = hx
	if of == 0 {
		jJ = hx
		goto P
	}
	H = hx
	oh = og
cX:
	oi = *(*int32)(unsafe.Add(a, uint32(H+56)))
	if oi == -2 {
		goto cY
	}
	yW = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = yW
	yX = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = yX
	yY = *(*int64)(unsafe.Add(a, uint32(H)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = yY
	yZ = *(*int64)(unsafe.Add(a, uint32(H)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = yZ
	y0 = *(*int64)(unsafe.Add(a, uint32(H)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = y0
	y1 = *(*int64)(unsafe.Add(a, uint32(H)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = y1
	y2 = *(*int64)(unsafe.Add(a, uint32(H)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = y2
	y3 = *(*int64)(unsafe.Add(a, uint32(H+60)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = y3
	uQ = *(*int32)(unsafe.Add(a, uint32(H+68)))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = uQ
	jG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	uR = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if jG != uR {
		goto aC
	}
	uS = m.G0
	cq = uS - 16
	m.G0 = cq
	jH = 4
	oj = *(*int32)(unsafe.Add(a, uint32(u)))
	uT = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ok = oj << 1
	if uint32(jH) < uint32(ok) {
		goto cZ
	}
	jI = jH
c0:
	Fn259(m, cq+jH, oj, uT, jI, 8, 72)
	a = m.M
	uU = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	if uU != 1 {
		goto c1
	}
	uV = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	uW = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	Fn257(m, uV, uW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	uD = int32(*(*uint16)(unsafe.Add(a, uint32(mg))))
	*(*uint16)(unsafe.Add(a, uint32(b)+256)) = uint16(uD)
	uE = int32(*(*uint8)(unsafe.Add(a, uint32(mg)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+258)) = uint8(uE)
	uF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+420)))
	uG = *(*int32)(unsafe.Add(a, uint32(b)+416))
	uH = *(*int32)(unsafe.Add(a, uint32(b)+412))
	uI = *(*int32)(unsafe.Add(a, uint32(b)+408))
	uJ = *(*int32)(unsafe.Add(a, uint32(b)+404))
	uK = *(*int32)(unsafe.Add(a, uint32(b)+400))
	uL = *(*int32)(unsafe.Add(a, uint32(b)+396))
	uM = *(*int32)(unsafe.Add(a, uint32(b)+392))
	uN = *(*int32)(unsafe.Add(a, uint32(b)+388))
	dT = oa
	dU = ai
	dV = uL
	dW = uM
	dX = uN
	dY = uK
	dZ = uJ
	d0 = uI
	d1 = uH
	d2 = uG
	d3 = uF
	goto N
bZ:
	uy = 1
	*(*uint8)(unsafe.Add(a, uint32(Q)+36)) = uint8(uy)
	uz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if !(2 <= uint32(uz)) {
		jL = hl
		goto O
	}
	uA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if uA&1 == 0 {
		goto aB
	}
	oc = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if uint32(oc) < 2 {
		goto c2
	}
	uB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	uC = *(*int32)(unsafe.Add(a, uint32(o)+8))
	od = uC
	oe = uB
c3:
	if oe == 0 {
		goto aB
	}
	jL = od
	goto O
c2:
	od = o + 4
	oe = oc
	goto c3
P:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = jJ
	Fn1885(m, b+280)
	a = m.M
	jK = jF
	goto D
cY:
	jJ = H + 72
	goto P
c4:
	jJ = jF
	goto P
aC:
	ol = 72
	uY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ap = uY + jG*ol
	y4 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(ap))) = y4
	y5 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = y5
	y6 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(ap)+16)) = y6
	y7 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(ap)+24)) = y7
	y8 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(ap)+32)) = y8
	y9 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(ap)+40)) = y9
	za = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(ap)+48)) = za
	*(*int32)(unsafe.Add(a, uint32(ap)+56)) = oi
	zb = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(ap)+60)) = zb
	uZ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(ap)+68)) = uZ
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jG + 1
	om = oh + -72
	if om != 0 {
		H = H + ol
		oh = om
		goto cX
	}
	goto c4
cZ:
	jI = ok
	goto c0
c1:
	uX = *(*int32)(unsafe.Add(a, uint32(cq)+8))
	*(*int32)(unsafe.Add(a, uint32(u))) = jI
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = uX
	m.G0 = cq + 16
	goto aC
aA:
	u7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aq = u7 + jM*72
	zh = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(aq)+56)) = zh
	u8 = *(*int32)(unsafe.Add(a, uint32(b)+352))
	*(*int32)(unsafe.Add(a, uint32(aq)+64)) = u8
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = gH
	oq = -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = oq
	zi = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = zi
	zj = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(aq)+16)) = zj
	zk = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(aq)+24)) = zk
	zl = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(aq)+32)) = zl
	zm = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(aq)+40)) = zm
	zn = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(aq)+48)) = zn
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jM + 1
	dT = oq
	dU = ai
	dV = e6
	dW = e7
	dX = bm
	dY = e8
	dZ = e9
	d0 = fa
	d1 = fb
	d2 = fc
	d3 = fd
	goto N
cU:
	jO = op
	goto cV
cW:
	u6 = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	*(*int32)(unsafe.Add(a, uint32(u))) = jO
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = u6
	m.G0 = cr + 16
	goto aA
c5:
	Fn194(m, 1, cB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	zG = *(*int64)(unsafe.Add(a, uint32(R)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = zG
	zH = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = zH
	zI = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = zI
	zJ = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = zJ
	zK = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = zK
	zL = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = zL
	zM = *(*int64)(unsafe.Add(a, uint32(p)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = zM
	zN = *(*int64)(unsafe.Add(a, uint32(p)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = zN
	vg = *(*int32)(unsafe.Add(a, uint32(p)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = vg
	oY = oX
	goto bf
be:
	hA = m.Env.Malloc(m, cB)
	a = m.M
	if hA == 0 {
		goto c5
	}
	if cB == 0 {
		jR = hA
		goto ag
	}
	base.MemoryCopy(m, hA, vd, cB)
	jR = hA
	goto ag
ad:
	qM = *(*int32)(unsafe.Add(a, uint32(ih)))
	if 1073741823 < qM {
		goto aD
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(ih))) = qN
	if qN != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ih)
	a = m.M
aD:
	xp = *(*int32)(unsafe.Add(a, uint32(t)+44))
	if xp == 0 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = 0
	xq = *(*int32)(unsafe.Add(a, uint32(ig)+8))
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = xq
	A6 = *(*int64)(unsafe.Add(a, uint32(ig)))
	*(*int64)(unsafe.Add(a, uint32(bP)+4)) = A6
	lr = *(*int32)(unsafe.Add(a, uint32(t)+48))
	qO = *(*int32)(unsafe.Add(a, uint32(lr)))
	if 1073741823 < qO {
		goto aE
	}
	qP = qO + -1
	*(*int32)(unsafe.Add(a, uint32(lr))) = qP
	if qP != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, lr)
	a = m.M
aE:
	xr = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if uint32(xr) < 2 {
		goto Q
	}
	ls = *(*int32)(unsafe.Add(a, uint32(t)+32))
	qQ = *(*int32)(unsafe.Add(a, uint32(ls)))
	if 1073741823 < qQ {
		goto Q
	}
	qR = qQ + -1
	*(*int32)(unsafe.Add(a, uint32(ls))) = qR
	if qR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ls)
	a = m.M
Q:
	lt = *(*int32)(unsafe.Add(a, uint32(t)+52))
	qS = *(*int32)(unsafe.Add(a, uint32(lt)))
	if 1073741823 < qS {
		dm = gk
		L = t
		dn = gl
		goto a
	}
	qT = qS + -1
	*(*int32)(unsafe.Add(a, uint32(lt))) = qT
	if qT != 0 {
		dm = gk
		L = t
		dn = gl
		goto a
	}
	m.Env.X_Py_Dealloc(m, lt)
	a = m.M
	dm = gk
	L = t
	dn = gl
	goto a
n:
	qw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < qw {
		eG = ew
		eH = ex
		eI = ey
		eJ = ez
		eK = eA
		eL = eB
		eM = eC
		eN = eD
		eO = eE
		eP = eF
		goto z
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = qx
	if qx != 0 {
		eG = ew
		eH = ex
		eI = ey
		eJ = ez
		eK = eA
		eL = eB
		eM = eC
		eN = eD
		eO = eE
		eP = eF
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	eG = ew
	eH = ex
	eI = ey
	eJ = ez
	eK = eA
	eL = eB
	eM = eC
	eN = eD
	eO = eE
	eP = eF
	goto z
c7:
	xk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+342)))
	*(*uint8)(unsafe.Add(a, uint32(b)+254)) = uint8(xk)
	xl = int32(*(*uint16)(unsafe.Add(a, uint32(b)+340)))
	*(*uint16)(unsafe.Add(a, uint32(b)+252)) = uint16(xl)
	qu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < qu {
		ew = cQ
		ex = cR
		ey = bM
		ez = bN
		eA = cS
		eB = cT
		eC = cU
		eD = cV
		eE = cW
		eF = cX
		goto n
	}
	qv = qu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = qv
	if qv != 0 {
		ew = cQ
		ex = cR
		ey = bM
		ez = bN
		eA = cS
		eB = cT
		eC = cU
		eD = cV
		eE = cW
		eF = cX
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	ew = cQ
	ex = cR
	ey = bM
	ez = bN
	eA = cS
	eB = cT
	eC = cU
	eD = cV
	eE = cW
	eF = cX
	goto n
y:
	qt = m.G1
	xi = m.G0
	bO = xi - 32
	m.G0 = bO
	*(*int32)(unsafe.Add(a, uint32(bO)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(bO)+12)) = qt + 50068
	xj = 1
	*(*uint16)(unsafe.Add(a, uint32(bO)+28)) = uint16(xj)
	*(*int32)(unsafe.Add(a, uint32(bO)+24)) = qt + 495428
	*(*int32)(unsafe.Add(a, uint32(bO)+20)) = bO + 12
	Fn2771(m, bO+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c8:
	goto y
b:
	qq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < qq {
		goto R
	}
	ln = qq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ln
	if ln != 0 {
		lo = ln
		goto c9
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	xf = *(*int32)(unsafe.Add(a, uint32(k)))
	lo = xf
c9:
	if 1073741823 < lo {
		goto R
	}
	qr = lo + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = qr
	if qr != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	xg = *(*int32)(unsafe.Add(a, uint32(b)+264))
	qs = *(*int32)(unsafe.Add(a, uint32(b)+256))
	xh = *(*int32)(unsafe.Add(a, uint32(qs)+8))
	if xg == xh {
		ke = qs
		a0 = cY
		ar = cZ
		a1 = c0
		a2 = c1
		a3 = c2
		a4 = c3
		a5 = c4
		w = c5
		a6 = c6
		a7 = c7
		a8 = c8
		a9 = c9
		I = da
		d7 = db
		d8 = dc
		S = dd
		T = de
		U = df
		V = dg
		W = dh
		X = di
		goto ae
	}
	goto c8
o:
	ie = *(*int32)(unsafe.Add(a, uint32(n)))
	if al != 0 {
		goto da
	}
	if 1073741823 < ie {
		goto p
	}
	qo = ie + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = qo
	if qo == 0 {
		goto aF
	}
p:
	if cQ != -1 {
		goto c7
	}
	cY = bM
	cZ = h4
	c0 = h5
	c1 = h6
	c2 = h7
	c3 = h8
	c4 = bN
	c5 = h9
	c6 = ia
	c7 = ib
	c8 = ic
	c9 = id
	da = cR
	db = bM
	dc = bN
	dd = cS
	de = cT
	df = cU
	dg = cV
	dh = cW
	di = cX
	goto b
S:
	cQ = 1
	h4 = k5
	h5 = k6
	h6 = k7
	h7 = k8
	h8 = k9
	h9 = la
	ia = lb
	ib = lc
	ic = ld
	id = le
	cR = lf
	bM = lg
	bN = am
	cS = lh
	cT = li
	cU = lj
	cV = lk
	cW = ll
	cX = lm
	goto o
db:
	w5 = int32(*(*uint16)(unsafe.Add(a, uint32(d5))))
	*(*uint16)(unsafe.Add(a, uint32(b)+340)) = uint16(w5)
	w6 = int32(*(*uint8)(unsafe.Add(a, uint32(d5)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+342)) = uint8(w6)
	w7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+492)))
	w8 = *(*int32)(unsafe.Add(a, uint32(b)+488))
	w9 = *(*int32)(unsafe.Add(a, uint32(b)+484))
	xa = *(*int32)(unsafe.Add(a, uint32(b)+480))
	xb = *(*int32)(unsafe.Add(a, uint32(b)+476))
	xc = *(*int32)(unsafe.Add(a, uint32(b)+472))
	xd = *(*int32)(unsafe.Add(a, uint32(b)+468))
	xe = *(*int32)(unsafe.Add(a, uint32(b)+464))
	k5 = r
	k6 = f3
	k7 = f4
	k8 = f5
	k9 = f6
	la = w
	lb = f7
	lc = f8
	ld = f9
	le = ga
	lf = xd
	lg = xe
	lh = xc
	li = xb
	lj = xa
	lk = w9
	ll = w8
	lm = w7
	goto S
T:
	h3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if al != 0 {
		goto dc
	}
	if 1073741823 < h3 {
		cY = a0
		cZ = cH
		c0 = cI
		c1 = cJ
		c2 = cK
		c3 = cL
		c4 = a5
		c5 = w
		c6 = cM
		c7 = cN
		c8 = cO
		c9 = cP
		da = I
		db = x
		dc = am
		dd = S
		de = T
		df = U
		dg = V
		dh = W
		di = X
		goto b
	}
	qm = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = qm
	if qm == 0 {
		goto aG
	}
	cY = a0
	cZ = cH
	c0 = cI
	c1 = cJ
	c2 = cK
	c3 = cL
	c4 = a5
	c5 = w
	c6 = cM
	c7 = cN
	c8 = cO
	c9 = cP
	da = I
	db = x
	dc = am
	dd = S
	de = T
	df = U
	dg = V
	dh = W
	di = X
	goto b
q:
	pW = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if pW == 0 {
		goto dd
	}
	Fn1874(m, b+280, pW, b+356, po)
	a = m.M
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+280))
	switch kZ + 1 {
	case 0:
		goto de
	case 1:
		goto df
	default:
	}
	wD = int32(*(*uint16)(unsafe.Add(a, uint32(hB))))
	*(*uint16)(unsafe.Add(a, uint32(b)+340)) = uint16(wD)
	wE = int32(*(*uint8)(unsafe.Add(a, uint32(hB)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+342)) = uint8(wE)
	pY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+316)))
	pZ = *(*int32)(unsafe.Add(a, uint32(b)+312))
	p0 = *(*int32)(unsafe.Add(a, uint32(b)+308))
	p1 = *(*int32)(unsafe.Add(a, uint32(b)+304))
	p2 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	p3 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	p4 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	p5 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	p6 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if r != 0 {
		fS = kZ
		fT = p5
		fU = p6
		fV = p4
		fW = p3
		fX = p2
		fY = p1
		fZ = p0
		f0 = pZ
		f1 = pY
		goto aH
	}
	em = kZ
	en = p5
	eo = p6
	ep = p4
	eq = p3
	er = p2
	es = p1
	et = p0
	eu = pZ
	ev = pY
j:
	cQ = em
	h4 = r
	h5 = a1
	h6 = a2
	h7 = a3
	h8 = a4
	h9 = w
	ia = a6
	ib = a7
	ic = a8
	id = a9
	cR = ep
	bM = en
	bN = eo
	cS = eq
	cT = er
	cU = es
	cV = et
	cW = eu
	cX = ev
	goto o
U:
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = kY
	Fn1885(m, b+368)
	a = m.M
	r = 0
	goto q
dg:
	kY = J + 72
	goto U
dh:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
di:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dj:
	Fn194(m, 1, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dk:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dl:
	pV = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(kp))) = pV
	if pV != 0 {
		eQ = l0
		eR = l3
		Y = b
		eS = ko
		eT = z
		eU = N
		eV = s
		gb = I
		gc = d7
		gd = d8
		ge = S
		gf = T
		gg = U
		gh = V
		gi = W
		gj = X
		goto k
	}
	qA = kp
	qB = ko
	qC = I
	qD = d7
	qE = d8
	qF = S
	qG = T
	qH = U
	qI = V
	qJ = W
	qK = X
	goto a9
r:
	hZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if al != 0 {
		goto dm
	}
	if 1073741823 < hZ {
		goto s
	}
	pQ = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = pQ
	if pQ == 0 {
		goto aI
	}
s:
	h0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if cC != 0 {
		goto dn
	}
	if 1073741823 < h0 {
		goto t
	}
	pS = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = pS
	if pS == 0 {
		goto aJ
	}
t:
	wB = *(*int32)(unsafe.Add(a, uint32(b)+264))
	pU = *(*int32)(unsafe.Add(a, uint32(b)+256))
	wC = *(*int32)(unsafe.Add(a, uint32(pU)+8))
	if wB != wC {
		goto y
	}
	ke = pU
	ar = hW
	d7 = hX
	d8 = hY
	goto ae
aK:
	wA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	pP = 72
	base.MemoryCopy(m, wA+kC*pP, b+384, pP)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kC + 1
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = pd
	Fn1885(m, b+368)
	a = m.M
	hW = kB
	hX = d7
	hY = d8
	goto r
do:
	hV = b + 36
	wu = m.G0
	cF = wu - 16
	m.G0 = cF
	kW = 4
	pN = *(*int32)(unsafe.Add(a, uint32(hV)))
	wv = *(*int32)(unsafe.Add(a, uint32(hV)+4))
	pO = pN << 1
	if uint32(kW) < uint32(pO) {
		goto dp
	}
	kX = kW
dq:
	Fn259(m, cF+kW, pN, wv, kX, 8, 72)
	a = m.M
	ww = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	if ww != 1 {
		goto dr
	}
	wx = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	wy = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	Fn257(m, wx, wy)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ds:
	wl = int32(*(*uint16)(unsafe.Add(a, uint32(b)+493)))
	*(*uint16)(unsafe.Add(a, uint32(b)+252)) = uint16(wl)
	wm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+495)))
	*(*uint8)(unsafe.Add(a, uint32(b)+254)) = uint8(wm)
	wn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+492)))
	wo = *(*int32)(unsafe.Add(a, uint32(b)+488))
	wp = *(*int32)(unsafe.Add(a, uint32(b)+484))
	wq = *(*int32)(unsafe.Add(a, uint32(b)+480))
	wr = *(*int32)(unsafe.Add(a, uint32(b)+476))
	ws = *(*int32)(unsafe.Add(a, uint32(b)+472))
	wt = *(*int32)(unsafe.Add(a, uint32(b)+468))
	pL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < pL {
		goto aL
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = pM
	if pM != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aL:
	Fn2521(m, al, n)
	a = m.M
	ew = pg
	ex = wt
	ey = fP
	ez = fQ
	eA = ws
	eB = wr
	eC = wq
	eD = wp
	eE = wo
	eF = wn
	goto n
a3:
	pK = m.G1
	wj = m.G0
	bL = wj - 32
	m.G0 = bL
	*(*int32)(unsafe.Add(a, uint32(bL)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = pK + 50028
	wk = 1
	*(*uint16)(unsafe.Add(a, uint32(bL)+28)) = uint16(wk)
	*(*int32)(unsafe.Add(a, uint32(bL)+24)) = pK + 495412
	*(*int32)(unsafe.Add(a, uint32(bL)+20)) = bL + 12
	Fn2771(m, bL+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cC
	if cC != 1 {
		goto du
	}
	q = m.Env.Malloc(m, int32(72))
	a = m.M
	if q == 0 {
		goto dk
	}
	pb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < pb {
		kB = ar
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = pb + 1
	vv = *(*int32)(unsafe.Add(a, uint32(q)+68))
	kB = vv
dv:
	fN = m.G1
	z2 = *(*int64)(unsafe.Add(a, uint32(fN)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(E))) = z2
	z3 = *(*int64)(unsafe.Add(a, uint32(fN)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = z3
	z4 = *(*int64)(unsafe.Add(a, uint32(fN)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = z4
	z5 = *(*int64)(unsafe.Add(a, uint32(fN)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = z5
	z6 = *(*int64)(unsafe.Add(a, uint32(fN)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(E)+32)) = z6
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = k
	pc = -1
	*(*int32)(unsafe.Add(a, uint32(q))) = pc
	z7 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = z7
	z8 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = z8
	z9 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = z9
	Aa = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = Aa
	Ab = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = Ab
	Ac = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(q)+48)) = Ac
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = pc
	pd = q + 72
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = pd
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = q
	Ad = *(*int64)(unsafe.Add(a, uint32(q)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Ad
	Ae = *(*int64)(unsafe.Add(a, uint32(q)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Ae
	Af = *(*int64)(unsafe.Add(a, uint32(q)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Af
	Ag = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Ag
	Ah = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Ah
	Ai = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Ai
	Aj = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Aj
	pe = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < pe {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = pe + 1
dw:
	Fn2520(m, b+384, 1, k)
	a = m.M
	hF = m.Env.Malloc(m, int32(48))
	a = m.M
	if hF == 0 {
		goto dh
	}
	Ak = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(hF)+8)) = Ak
	Al = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(hF))) = Al
	Am = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Am
	An = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = An
	Ao = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = Ao
	Ap = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = Ap
	Aq = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Aq
	Ar = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = Ar
	As = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = As
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = kB
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = hF
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = 3
	Fn979(m, d6)
	a = m.M
	fO = m.G1
	At = *(*int64)(unsafe.Add(a, uint32(fO)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(d6)+32)) = At
	Au = *(*int64)(unsafe.Add(a, uint32(fO)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(d6)+24)) = Au
	Av = *(*int64)(unsafe.Add(a, uint32(fO)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(d6)+16)) = Av
	Aw = *(*int64)(unsafe.Add(a, uint32(fO)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(d6)+8)) = Aw
	Ax = *(*int64)(unsafe.Add(a, uint32(fO)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(d6))) = Ax
	base.MemoryCopy(m, b+384, b+456, int32(72))
	kC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	vw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if kC == vw {
		goto do
	}
	goto aK
V:
	m.Env.X_Py_Dealloc(m, kq)
	a = m.M
	eb = kr
	ec = ks
	ed = kt
	ee = ku
	ef = kv
	eg = kw
	eh = kx
	ei = ky
	ej = kz
	ek = kA
	goto g
a8:
	pa = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = pa
	if pa != 0 {
		eb = hD
		ec = kn
		ed = k
		ee = cC
		ef = km
		eg = kl
		eh = kk
		ei = kj
		ej = ki
		ek = kh
		goto g
	}
	kq = d9
	kr = hD
	ks = kn
	kt = k
	ku = cC
	kv = km
	kw = kl
	kx = kk
	ky = kj
	kz = ki
	kA = kh
	goto V
a4:
	ko = -1
	kp = *(*int32)(unsafe.Add(a, uint32(b)+256))
	o9 = *(*int32)(unsafe.Add(a, uint32(kp)))
	if o9 <= 1073741823 {
		goto dl
	}
	eQ = l0
	eR = l3
	Y = b
	eS = ko
	eT = z
	eU = N
	eV = s
	gb = I
	gc = d7
	gd = d8
	ge = S
	gf = T
	gg = U
	gh = V
	gi = W
	gj = X
	goto k
a7:
	Fn1873(m, b+456, d9)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+464))
	al = *(*int32)(unsafe.Add(a, uint32(b)+460))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if ea == -1 {
		goto dt
	}
	vr = int32(*(*uint16)(unsafe.Add(a, uint32(b)+493)))
	*(*uint16)(unsafe.Add(a, uint32(b)+384)) = uint16(vr)
	vs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+495)))
	*(*uint8)(unsafe.Add(a, uint32(b)+386)) = uint8(vs)
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+492)))
	fH = *(*int32)(unsafe.Add(a, uint32(b)+488))
	fI = *(*int32)(unsafe.Add(a, uint32(b)+484))
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+480))
	fK = *(*int32)(unsafe.Add(a, uint32(b)+476))
	fL = *(*int32)(unsafe.Add(a, uint32(b)+472))
	fM = *(*int32)(unsafe.Add(a, uint32(b)+468))
	hE = *(*int32)(unsafe.Add(a, uint32(k)))
	if cC != 0 {
		goto dx
	}
	if 1073741823 < hE {
		goto aM
	}
	o7 = hE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = o7
	if o7 == 0 {
		kq = k
		kr = ea
		ks = fM
		kt = n
		ku = al
		kv = fL
		kw = fK
		kx = fJ
		ky = fI
		kz = fH
		kA = fG
		goto V
	}
	eb = ea
	ec = fM
	ed = n
	ee = al
	ef = fL
	eg = fK
	eh = fJ
	ei = fI
	ej = fH
	ek = fG
	goto g
dy:
	o8 = hE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = o8
	if o8 == 0 {
		kq = k
		kr = ea
		ks = fM
		kt = n
		ku = al
		kv = fL
		kw = fK
		kx = fJ
		ky = fI
		kz = fH
		kA = fG
		goto V
	}
	eb = ea
	ec = fM
	ed = n
	ee = al
	ef = fL
	eg = fK
	eh = fJ
	ei = fI
	ej = fH
	ek = fG
	goto g
aM:
	eb = ea
	ec = fM
	ed = n
	ee = al
	ef = fL
	eg = fK
	eh = fJ
	ei = fI
	ej = fH
	ek = fG
	goto g
dx:
	if hE <= 1073741823 {
		goto dy
	}
	goto aM
du:
	pf = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < pf {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = pf + 1
dz:
	Fn1263(m, b+456, k)
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(b)+464))
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+460))
	pg = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if pg != -1 {
		goto ds
	}
	vx = Fn1966(m, b+192, fQ, fP)
	a = m.M
	if vx != 0 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = al
	Fn1263(m, b+456, k)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+464))
	am = *(*int32)(unsafe.Add(a, uint32(b)+460))
	ph = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if ph == -1 {
		goto dB
	}
	vy = int32(*(*uint16)(unsafe.Add(a, uint32(d5))))
	*(*uint16)(unsafe.Add(a, uint32(b)+340)) = uint16(vy)
	vz = int32(*(*uint8)(unsafe.Add(a, uint32(d5)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+342)) = uint8(vz)
	vA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+492)))
	vB = *(*int32)(unsafe.Add(a, uint32(b)+488))
	vC = *(*int32)(unsafe.Add(a, uint32(b)+484))
	vD = *(*int32)(unsafe.Add(a, uint32(b)+480))
	vE = *(*int32)(unsafe.Add(a, uint32(b)+476))
	vF = *(*int32)(unsafe.Add(a, uint32(b)+472))
	vG = *(*int32)(unsafe.Add(a, uint32(b)+468))
	cQ = ph
	h4 = ar
	h5 = a1
	h6 = a2
	h7 = a3
	h8 = a4
	h9 = w
	ia = a6
	ib = a7
	ic = a8
	id = a9
	cR = vG
	bM = x
	bN = am
	cS = vF
	cT = vE
	cU = vD
	cV = vC
	cW = vB
	cX = vA
	goto o
dA:
	pI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < pI {
		hW = ar
		hX = fP
		hY = fQ
		goto r
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = pJ
	if pJ != 0 {
		hW = ar
		hX = fP
		hY = fQ
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	hW = ar
	hX = fP
	hY = fQ
	goto r
dB:
	vH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	switch vH {
	default:
	case 1:
		cH = ar
		cI = a1
		cJ = a2
		cK = a3
		cL = a4
		cM = a6
		cN = a7
		cO = a8
		cP = a9
		goto T
	case 2:
		goto dC
	}
	pi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < pi {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = pi + 1
dD:
	if x != 0 {
		goto dE
	}
	kD = 1
aN:
	el = m.Env.Malloc(m, int32(48))
	a = m.M
	if el == 0 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(el)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(el)+8)) = kD
	*(*int32)(unsafe.Add(a, uint32(el)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(el))) = 0
	fR = m.G1
	Ay = *(*int64)(unsafe.Add(a, uint32(fR)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(E))) = Ay
	Az = *(*int64)(unsafe.Add(a, uint32(fR)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = Az
	AA = *(*int64)(unsafe.Add(a, uint32(fR)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = AA
	AB = *(*int64)(unsafe.Add(a, uint32(fR)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = AB
	AC = *(*int64)(unsafe.Add(a, uint32(fR)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(E)+32)) = AC
	hH = *(*int32)(unsafe.Add(a, uint32(n)))
	if al != 0 {
		goto dF
	}
	if 1073741823 < hH {
		goto u
	}
	pj = hH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = pj
	if pj == 0 {
		goto aO
	}
u:
	kE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	vI = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if kE != vI {
		goto aP
	}
	hI = b + 36
	vJ = m.G0
	cD = vJ - 16
	m.G0 = cD
	kF = 4
	pl = *(*int32)(unsafe.Add(a, uint32(hI)))
	vK = *(*int32)(unsafe.Add(a, uint32(hI)+4))
	pm = pl << 1
	if uint32(kF) < uint32(pm) {
		goto dG
	}
	kG = kF
dH:
	Fn259(m, cD+kF, pl, vK, kG, 8, 72)
	a = m.M
	vL = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	if vL != 1 {
		goto dI
	}
	vM = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	vN = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	Fn257(m, vM, vN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dC:
	po = *(*int32)(unsafe.Add(a, uint32(b)+56))
	pp = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if pp == 0 {
		goto dJ
	}
	Fn1874(m, b+280, pp, b+272, po)
	a = m.M
	pq = *(*int32)(unsafe.Add(a, uint32(b)+280))
	switch pq + 1 {
	case 0:
		goto dK
	case 1:
		goto dL
	default:
	}
	vY = int32(*(*uint16)(unsafe.Add(a, uint32(hB))))
	*(*uint16)(unsafe.Add(a, uint32(b)+340)) = uint16(vY)
	vZ = int32(*(*uint8)(unsafe.Add(a, uint32(hB)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+342)) = uint8(vZ)
	v0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+316)))
	v1 = *(*int32)(unsafe.Add(a, uint32(b)+312))
	v2 = *(*int32)(unsafe.Add(a, uint32(b)+308))
	v3 = *(*int32)(unsafe.Add(a, uint32(b)+304))
	v4 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	v5 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	v6 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	v7 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	v8 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	cQ = pq
	h4 = ar
	h5 = a1
	h6 = a2
	h7 = a3
	h8 = a4
	h9 = w
	ia = a6
	ib = a7
	ic = a8
	id = a9
	cR = v6
	bM = v7
	bN = v8
	cS = v5
	cT = v4
	cU = v3
	cV = v2
	cW = v1
	cX = v0
	goto o
dE:
	hG = Fn252(m, x, 1)
	a = m.M
	if hG == 0 {
		goto dj
	}
	if x == 0 {
		kD = hG
		goto aN
	}
	base.MemoryCopy(m, hG, am, x)
	kD = hG
	goto aN
aO:
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto u
dF:
	if 1073741823 < hH {
		goto u
	}
	pk = hH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = pk
	if pk != 0 {
		goto u
	}
	goto aO
aP:
	vP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	an = vP + kE*72
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(an))) = -1
	AD = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = AD
	AE = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(an)+16)) = AE
	AF = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(an)+24)) = AF
	AG = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(an)+32)) = AG
	AH = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(an)+40)) = AH
	AI = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(an)+48)) = AI
	pn = 1
	*(*int32)(unsafe.Add(a, uint32(an)+64)) = pn
	*(*int32)(unsafe.Add(a, uint32(an)+60)) = el
	*(*int32)(unsafe.Add(a, uint32(an)+56)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kE + pn
	cY = a0
	cZ = ar
	c0 = a1
	c1 = a2
	c2 = a3
	c3 = a4
	c4 = a5
	c5 = w
	c6 = a6
	c7 = a7
	c8 = a8
	c9 = a9
	da = I
	db = x
	dc = am
	dd = S
	de = T
	df = U
	dg = V
	dh = W
	di = X
	goto b
dG:
	kG = pm
	goto dH
dI:
	vO = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	*(*int32)(unsafe.Add(a, uint32(hI))) = kG
	*(*int32)(unsafe.Add(a, uint32(hI)+4)) = vO
	m.G0 = cD + 16
	goto aP
dL:
	pA = *(*int32)(unsafe.Add(a, uint32(b)+292))
	hT = *(*int32)(unsafe.Add(a, uint32(b)+288))
	v9 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = v9
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = hT
	pB = pA * 72
	pC = hT + pB
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = pC
	if pA == 0 {
		kY = hT
		goto U
	}
	J = hT
	pD = pB
dM:
	pE = *(*int32)(unsafe.Add(a, uint32(J+56)))
	if pE == -2 {
		goto dg
	}
	AK = *(*int64)(unsafe.Add(a, uint32(J+60)))
	*(*int64)(unsafe.Add(a, uint32(hC))) = AK
	wa = *(*int32)(unsafe.Add(a, uint32(J+68)))
	*(*int32)(unsafe.Add(a, uint32(hC)+8)) = wa
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = pE
	AL = *(*int64)(unsafe.Add(a, uint32(J)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = AL
	AM = *(*int64)(unsafe.Add(a, uint32(J)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = AM
	AN = *(*int64)(unsafe.Add(a, uint32(J)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = AN
	AO = *(*int64)(unsafe.Add(a, uint32(J)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = AO
	AP = *(*int64)(unsafe.Add(a, uint32(J)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = AP
	AQ = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = AQ
	AR = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = AR
	Fn2184(m, b+456, b+384, am, x)
	a = m.M
	kS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	wb = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if kS != wb {
		goto aQ
	}
	hU = b + 36
	wc = m.G0
	cE = wc - 16
	m.G0 = cE
	kT = 4
	pF = *(*int32)(unsafe.Add(a, uint32(hU)))
	wd = *(*int32)(unsafe.Add(a, uint32(hU)+4))
	pG = pF << 1
	if uint32(kT) < uint32(pG) {
		goto dN
	}
	kU = kT
dO:
	Fn259(m, cE+kT, pF, wd, kU, 8, 72)
	a = m.M
	we = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	if we != 1 {
		goto dP
	}
	wf = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	wg = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	Fn257(m, wf, wg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dK:
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+284))
	as = *(*int32)(unsafe.Add(a, uint32(hJ)+4))
	vQ = int32(*(*uint8)(unsafe.Add(a, uint32(as)+87)))
	if vQ&16 != 0 {
		r = hJ
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = hJ
	ps = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ps {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = ps + 1
dQ:
	Fn2540(m, b+456, as)
	a = m.M
	vR = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if vR != 1 {
		goto dR
	}
	vS = int32(*(*uint16)(unsafe.Add(a, uint32(d5))))
	*(*uint16)(unsafe.Add(a, uint32(b)+340)) = uint16(vS)
	vT = int32(*(*uint8)(unsafe.Add(a, uint32(d5)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+342)) = uint8(vT)
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+492)))
	kI = *(*int32)(unsafe.Add(a, uint32(b)+488))
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+484))
	kK = *(*int32)(unsafe.Add(a, uint32(b)+480))
	kL = *(*int32)(unsafe.Add(a, uint32(b)+476))
	kM = *(*int32)(unsafe.Add(a, uint32(b)+472))
	kN = *(*int32)(unsafe.Add(a, uint32(b)+468))
	kO = *(*int32)(unsafe.Add(a, uint32(b)+464))
	pt = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < pt {
		hK = w
		hL = kN
		hM = kO
		hN = kM
		hO = kL
		hP = kK
		hQ = kJ
		hR = kI
		hS = kH
		goto W
	}
	pu = pt + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = pu
	if pu != 0 {
		hK = w
		hL = kN
		hM = kO
		hN = kM
		hO = kL
		hP = kK
		hQ = kJ
		hR = kI
		hS = kH
		goto W
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	hK = w
	hL = kN
	hM = kO
	hN = kM
	hO = kL
	hP = kK
	hQ = kJ
	hR = kI
	hS = kH
W:
	Fn398(m, b+368)
	a = m.M
	k5 = hJ
	k6 = a1
	k7 = a2
	k8 = a3
	k9 = a4
	la = hK
	lb = a6
	lc = a7
	ld = a8
	le = a9
	lf = hL
	lg = hM
	lh = hN
	li = hO
	lj = hP
	lk = hQ
	ll = hR
	lm = hS
	goto S
dJ:
	pr = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < pr {
		r = k
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = pr + 1
	r = k
	goto q
dR:
	vU = *(*int32)(unsafe.Add(a, uint32(b)+460))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = vU
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = base.I64_extend_i32_u(vl+44)<<32 | base.I64_extend_i32_u(b+384)
	vV = m.G1
	Fn835(m, b+532, vV+29801, b+456)
	a = m.M
	kP = *(*int32)(unsafe.Add(a, uint32(b)+384))
	pv = *(*int32)(unsafe.Add(a, uint32(kP)))
	if 1073741823 < pv {
		goto aR
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(kP))) = pw
	if pw != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, kP)
	a = m.M
aR:
	px = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < px {
		goto aS
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = py
	if py != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aS:
	kQ = Fn289(m, 4, 12)
	a = m.M
	vW = *(*int32)(unsafe.Add(a, uint32(b)+540))
	*(*int32)(unsafe.Add(a, uint32(kQ)+8)) = vW
	AJ = *(*int64)(unsafe.Add(a, uint32(b)+532))
	*(*int64)(unsafe.Add(a, uint32(kQ))) = AJ
	vX = m.G1
	kR = 0
	pz = w & -256
	hK = pz
	hL = I
	hM = pz
	hN = kR
	hO = kR
	hP = 1
	hQ = kQ
	hR = vX + 492944
	hS = kR
	goto W
dS:
	kY = pC
	goto U
aQ:
	kV = 72
	wi = *(*int32)(unsafe.Add(a, uint32(b)+40))
	base.MemoryCopy(m, wi+kS*kV, b+456, kV)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kS + 1
	pH = pD + -72
	if pH != 0 {
		J = J + kV
		pD = pH
		goto dM
	}
	goto dS
dN:
	kU = pG
	goto dO
dP:
	wh = *(*int32)(unsafe.Add(a, uint32(cE)+8))
	*(*int32)(unsafe.Add(a, uint32(hU))) = kU
	*(*int32)(unsafe.Add(a, uint32(hU)+4)) = wh
	m.G0 = cE + 16
	goto aQ
dp:
	kX = pO
	goto dq
dr:
	wz = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	*(*int32)(unsafe.Add(a, uint32(hV))) = kX
	*(*int32)(unsafe.Add(a, uint32(hV)+4)) = wz
	m.G0 = cF + 16
	goto aK
aI:
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto s
dm:
	if 1073741823 < hZ {
		goto s
	}
	pR = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = pR
	if pR != 0 {
		goto s
	}
	goto aI
aJ:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto t
dn:
	if 1073741823 < h0 {
		goto t
	}
	pT = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = pT
	if pT != 0 {
		goto t
	}
	goto aJ
dT:
	w4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn2441(m, b+456, w4, r)
	a = m.M
	A5 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if A5 == 1 {
		goto db
	}
	cH = r
	cI = f3
	cJ = f4
	cK = f5
	cL = f6
	cM = f7
	cN = f8
	cO = f9
	cP = ga
	goto T
aT:
	Fn398(m, b+364)
	a = m.M
	cH = r
	cI = a1
	cJ = a2
	cK = a3
	cL = a4
	cM = a6
	cN = a7
	cO = a8
	cP = a9
	goto T
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = r
	wR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	qj = m.Env.PyDict_SetItem(m, wR, r, f2)
	a = m.M
	if -1 < qj {
		f3 = a1
		f4 = a2
		f5 = a3
		f6 = a4
		f7 = a6
		f8 = a7
		f9 = a8
		ga = a9
		goto dU
	}
	Fn286(m, b+456)
	a = m.M
	A0 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	if A0 != 1 {
		goto dV
	}
	A1 = *(*int64)(unsafe.Add(a, uint32(E)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = A1
	A2 = *(*int64)(unsafe.Add(a, uint32(E)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = A2
	A3 = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = A3
	A4 = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = A4
dW:
	wS = int32(*(*uint16)(unsafe.Add(a, uint32(o3))))
	*(*uint16)(unsafe.Add(a, uint32(b)+368)) = uint16(wS)
	wT = int32(*(*uint8)(unsafe.Add(a, uint32(o3)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+370)) = uint8(wT)
	wU = *(*int32)(unsafe.Add(a, uint32(b)+384))
	wV = *(*int32)(unsafe.Add(a, uint32(b)+388))
	wW = *(*int32)(unsafe.Add(a, uint32(b)+392))
	wX = *(*int32)(unsafe.Add(a, uint32(b)+396))
	wY = *(*int32)(unsafe.Add(a, uint32(b)+400))
	wZ = *(*int32)(unsafe.Add(a, uint32(b)+404))
	w0 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	w1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+412)))
	f3 = wZ
	f4 = wY
	f5 = w0
	f6 = w1
	f7 = wU
	f8 = wV
	f9 = wW
	ga = wX
dU:
	qk = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < qk {
		goto aV
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(f2))) = ql
	if ql != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, f2)
	a = m.M
aV:
	if 0 <= qj {
		goto dT
	}
	w2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+370)))
	*(*uint8)(unsafe.Add(a, uint32(b)+342)) = uint8(w2)
	w3 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+368)))
	*(*uint16)(unsafe.Add(a, uint32(b)+340)) = uint16(w3)
	Fn398(m, b+280)
	a = m.M
	k5 = r
	k6 = f3
	k7 = f4
	k8 = f5
	k9 = f6
	la = w
	lb = f7
	lc = f8
	ld = f9
	le = ga
	lf = f8
	lg = f7
	lh = f9
	li = ga
	lj = f4
	lk = f3
	ll = f5
	lm = f6
	goto S
de:
	qi = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = qi
	if r == 0 {
		goto aT
	}
	f2 = qi
	goto aU
aH:
	wP = m.G1
	wQ = *(*int32)(unsafe.Add(a, uint32(wP)+uint32(_consts[2])))
	if 0 < wQ {
		goto dX
	}
	Fn224(m, r)
	a = m.M
	em = fS
	en = fT
	eo = fU
	ep = fV
	eq = fW
	er = fX
	es = fY
	et = fZ
	eu = f0
	ev = f1
	goto j
df:
	p7 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	wF = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = wF
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = h1
	p8 = p7 * 72
	p9 = h1 + p8
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = p9
	if p7 == 0 {
		k4 = h1
		goto X
	}
	K = h1
	qa = p8
dY:
	qb = *(*int32)(unsafe.Add(a, uint32(K+56)))
	if qb == -2 {
		goto dZ
	}
	AS = *(*int64)(unsafe.Add(a, uint32(K+60)))
	*(*int64)(unsafe.Add(a, uint32(hC))) = AS
	wG = *(*int32)(unsafe.Add(a, uint32(K+68)))
	*(*int32)(unsafe.Add(a, uint32(hC)+8)) = wG
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = qb
	AT = *(*int64)(unsafe.Add(a, uint32(K)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = AT
	AU = *(*int64)(unsafe.Add(a, uint32(K)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = AU
	AV = *(*int64)(unsafe.Add(a, uint32(K)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = AV
	AW = *(*int64)(unsafe.Add(a, uint32(K)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = AW
	AX = *(*int64)(unsafe.Add(a, uint32(K)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = AX
	AY = *(*int64)(unsafe.Add(a, uint32(K)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = AY
	AZ = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = AZ
	Fn2184(m, b+456, b+384, am, x)
	a = m.M
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	wH = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if k0 != wH {
		goto aW
	}
	h2 = b + 36
	wI = m.G0
	cG = wI - 16
	m.G0 = cG
	k1 = 4
	qc = *(*int32)(unsafe.Add(a, uint32(h2)))
	wJ = *(*int32)(unsafe.Add(a, uint32(h2)+4))
	qd = qc << 1
	if uint32(k1) < uint32(qd) {
		goto d0
	}
	k2 = k1
d1:
	Fn259(m, cG+k1, qc, wJ, k2, 8, 72)
	a = m.M
	wK = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	if wK != 1 {
		goto d2
	}
	wL = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	wM = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	Fn257(m, wL, wM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dd:
	pX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < pX {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = pX + 1
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = n
	if r == 0 {
		goto aT
	}
	f2 = n
	goto aU
X:
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = k4
	Fn1885(m, b+368)
	a = m.M
	qf = -1
	if r == 0 {
		em = qf
		en = a0
		eo = a5
		ep = I
		eq = S
		er = T
		es = U
		et = V
		eu = W
		ev = X
		goto j
	}
	fS = qf
	fT = a0
	fU = a5
	fV = I
	fW = S
	fX = T
	fY = U
	fZ = V
	f0 = W
	f1 = X
	goto aH
dZ:
	k4 = K + 72
	goto X
d4:
	k4 = p9
	goto X
aW:
	k3 = 72
	wO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	base.MemoryCopy(m, wO+k0*k3, b+456, k3)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k0 + 1
	qe = qa + -72
	if qe != 0 {
		K = K + k3
		qa = qe
		goto dY
	}
	goto d4
d0:
	k2 = qd
	goto d1
d2:
	wN = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	*(*int32)(unsafe.Add(a, uint32(h2))) = k2
	*(*int32)(unsafe.Add(a, uint32(h2)+4)) = wN
	m.G0 = cG + 16
	goto aW
dX:
	qg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < qg {
		em = fS
		en = fT
		eo = fU
		ep = fV
		eq = fW
		er = fX
		es = fY
		et = fZ
		eu = f0
		ev = f1
		goto j
	}
	qh = qg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = qh
	if qh != 0 {
		em = fS
		en = fT
		eo = fU
		ep = fV
		eq = fW
		er = fX
		es = fY
		et = fZ
		eu = f0
		ev = f1
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	em = fS
	en = fT
	eo = fU
	ep = fV
	eq = fW
	er = fX
	es = fY
	et = fZ
	eu = f0
	ev = f1
	goto j
dV:
	Fn189(m, b+384)
	a = m.M
	goto dW
aG:
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	cY = a0
	cZ = cH
	c0 = cI
	c1 = cJ
	c2 = cK
	c3 = cL
	c4 = a5
	c5 = w
	c6 = cM
	c7 = cN
	c8 = cO
	c9 = cP
	da = I
	db = x
	dc = am
	dd = S
	de = T
	df = U
	dg = V
	dh = W
	di = X
	goto b
dc:
	if 1073741823 < h3 {
		cY = a0
		cZ = cH
		c0 = cI
		c1 = cJ
		c2 = cK
		c3 = cL
		c4 = a5
		c5 = w
		c6 = cM
		c7 = cN
		c8 = cO
		c9 = cP
		da = I
		db = x
		dc = am
		dd = S
		de = T
		df = U
		dg = V
		dh = W
		di = X
		goto b
	}
	qn = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = qn
	if qn != 0 {
		cY = a0
		cZ = cH
		c0 = cI
		c1 = cJ
		c2 = cK
		c3 = cL
		c4 = a5
		c5 = w
		c6 = cM
		c7 = cN
		c8 = cO
		c9 = cP
		da = I
		db = x
		dc = am
		dd = S
		de = T
		df = U
		dg = V
		dh = W
		di = X
		goto b
	}
	goto aG
aF:
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto p
da:
	if 1073741823 < ie {
		goto p
	}
	qp = ie + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = qp
	if qp != 0 {
		goto p
	}
	goto aF
c6:
	xs = *(*int32)(unsafe.Add(a, uint32(t)+60))
	ii = *(*int32)(unsafe.Add(a, uint32(t)+56))
	xt = *(*int32)(unsafe.Add(a, uint32(ii)))
	if xt != 1 {
		goto d5
	}
	xu = *(*int32)(unsafe.Add(a, uint32(ii)+4))
	qU = xu
d6:
	*(*int32)(unsafe.Add(a, uint32(ii)+4)) = qU + xs
	*(*int32)(unsafe.Add(a, uint32(bP))) = -1
	xv = *(*int32)(unsafe.Add(a, uint32(t)+52))
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = xv
	xw = *(*int32)(unsafe.Add(a, uint32(t)+48))
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = xw
	xx = *(*int32)(unsafe.Add(a, uint32(t)+32))
	xy = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if xy == 2 {
		goto d7
	}
	qV = 0
d8:
	*(*int32)(unsafe.Add(a, uint32(bP)+8)) = qV
	Fn1266(m, ig)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(gk)+36)) = uint8(gl)
	Fn1962(m, t+8)
	a = m.M
	eW = t
	goto e
d5:
	*(*int32)(unsafe.Add(a, uint32(ii))) = 1
	qU = 0
	goto d6
d7:
	qV = xx
	goto d8
}
