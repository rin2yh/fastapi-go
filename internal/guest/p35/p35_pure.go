//go:build !arm64 && !amd64

package p35

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p34"
	"unsafe"
)

func Fn3065(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var la, b, lb, bD, lc, bE, ld, ej, bF, le, cf, Y, ek, el, em, en int32
	var cg, eo, ep, eq, ch, er, es, lf, ax, Z, lg, et, lh, li, ci, ay int32
	var az, eu, lj, cj, lk, bG, ll, ev, ck, lm, ln, lo, cl, j, ew, ex int32
	var cm, C, i, cn, ey, ez, lp, co, eA, lq, lr, eB, ls, lt, aa, cp int32
	var lu, lv, lw, lx, cq, u, ab, bH, cr, cs, ly, eC, ct, eD, eE, lz int32
	var lA, eF, eG, cu, lB, eH, cv, eI, eJ, lC, lD, eK, cw, cx, lE, D int32
	var k, d, aA, eL, eM, cy, eN, eO, eP, eQ, eR, lF, lG, eS, eT, cz int32
	var cA, lH, eU, eV, cB, eW, lI, lJ, eX, cC, cD, lK, e, aB, c, p int32
	var cE, lL, lM, lN, eY, eZ, e0, lO, lP, lQ, e1, e2, e3, E, e4, lR int32
	var lS, lT, e5, e6, F, e7, lU, lV, lW, e8, e9, G, fa, lX, lY, lZ int32
	var fb, fc, fd, ac, l3, l4, l5, fe, l6, l7, ad, cF, l8, l9, cG, ff int32
	var aC, fg, aD, fh, aE, ma, fi, fj, mb, fk, cH, mc, fl, md, fm, cI int32
	var me, fn, mf, fo, cJ, mg, fp, mh, fq, cK, mi, fr, mj, fs, cL, mk int32
	var ft, ml, fu, cM, mm, fv, mn, fw, cN, mo, fx, mp, fy, cO, mq, fz int32
	var mr, fA, cP, ms, fB, mt, fC, cQ, mu, fD, mv, fE, cR, mw, fF, mx int32
	var fG, cS, my, fH, mz, fI, cT, mA, fJ, mB, fK, cU, mC, fL, mD, fM int32
	var cV, mE, fN, mF, fO, cW, mG, fP, mH, fQ, cX, mI, fR, mJ, fS, cY int32
	var mK, fT, mL, fU, cZ, mM, fV, mN, fW, c0, mO, fX, aF, fY, mP, fZ int32
	var c1, mQ, f0, mR, f1, c2, mS, f2, mT, f3, c3, mU, f4, mV, f5, c4 int32
	var mW, c5, f6, mX, c6, mY, f7, mZ, f8, m0, f9, c7, c8, ga, m1, ae int32
	var m2, bI, m3, bJ, m4, bK, m5, c9, af, gb, gc, gd, ge, da, gf, gg int32
	var gh, db, gi, gj, m6, aG, gk, gl, m7, dc, gm, m8, gn, gp, bL, m9 int32
	var dd, bM, na, gq, bN, gr, nb, de, df, gs, nc, gt, aH, dg, gu, gv int32
	var aI, gw, gx, aJ, aK, nd, ne, gy, H, gz, gA, gB, gC, gD, gE, aL int32
	var dh, di, gF, nf, ng, gG, gH, nh, aM, bO, ni, aN, gI, nj, gJ, nk int32
	var dj, nl, nm, nn, gK, gL, aO, no, np, gM, nq, gN, gO, nr, ns, gP int32
	var nt, ag, gQ, dk, gR, gS, bP, nu, dl, bQ, nv, gT, bR, gU, nw, dm int32
	var dn, gV, nx, gW, aP, do, gX, gY, aQ, dp, gZ, g0, ah, g1, g2, aR int32
	var ny, nz, g3, I, g4, g5, g6, g7, g8, g9, aS, dq, dr, ha, nA, nB int32
	var hb, hc, nC, aT, bS, nD, aU, hd, nE, he, nF, ds, nG, nH, nI, hf int32
	var hg, aV, nJ, nK, hh, nL, hi, hj, nM, nN, hk, nO, ai, hl, bT, hm int32
	var dt, du, nP, hn, nQ, aW, ho, nR, aX, dv, hp, hq, bU, hr, hs, nS int32
	var v, aY, nT, nU, ht, J, hu, hv, hw, hx, hy, hz, aZ, dw, dx, hA int32
	var nV, nW, hB, hC, nX, a0, bV, nY, a1, hD, nZ, hE, n0, dy, n1, n2 int32
	var n3, hF, hG, a2, n4, n5, hH, n6, hI, hJ, n7, n8, hK, n9, aj, hL int32
	var hM, hN, hO, hP, oa, w, a3, ob, oc, hQ, K, hR, hS, hT, hU, hV int32
	var hW, a4, dz, dA, hX, od, oe, hY, hZ, of, a5, bW, og, a6, h0, oh int32
	var h1, oi, dB, oj, ok, ol, h2, h3, a7, om, on, h4, oo, h5, h6, op int32
	var oq, h7, or, ak, h8, h9, ia, ib, ic, os, dC, L, ot, al, id, ie int32
	var ou, dD, ig, ih, a8, q, a9, ov, ow, ii, N, ij, ik, il, im, in int32
	var io, ba, dE, dF, ip, ox, oy, iq, ir, oz, bb, bX, oA, bc, is, oB int32
	var it, oC, dG, oD, oE, oF, iu, iv, bd, oG, oH, iw, oI, ix, iy, oJ int32
	var oK, iz, oL, am, iA, iB, iC, iD, iE, iF, oM, r, iG, oN, an, oO int32
	var oP, oQ, n, iH, x, dH, iI, iJ, oR, oS, oT, oU, oV, iK, be, iL int32
	var iM, iN, iO, iP, ao, oW, s, iQ, iR, bf, oX, oY, iS, O, iT, iU int32
	var iV, iW, iX, iY, bg, dI, dJ, iZ, oZ, o0, i0, i1, o1, bh, bY, o2 int32
	var bi, i2, o3, i3, o4, dK, o5, o6, o7, i4, i5, bj, o8, o9, i6, pa int32
	var i7, i8, pb, pc, i9, pd, ap, ja, jb, jc, jd, je, jf, aq, pe, pf int32
	var pg, ph, ar, pi, pj, pk, o, jg, y, dL, jh, ji, pl, pm, pn, po int32
	var pp, jj, bk, jk, jl, jm, jn, jo, as, pq, t, bl, pr, ps, jp, P int32
	var jq, jr, js, jt, ju, jv, bm, dM, dN, jw, pt, pu, jx, jy, pv, bn int32
	var bZ, pw, bo, jz, px, jA, py, dO, pz, pA, pB, jB, jC, bp, pC, pD int32
	var jD, pE, jE, jF, pF, pG, jG, pH, at, jH, jI, jJ, jK, Q, jL, jM int32
	var jN, b0, jO, dP, dQ, pI, jP, pJ, bq, jQ, pK, br, dR, jR, jS, b1 int32
	var jT, pL, b2, pM, b3, pN, jU, b4, pO, dS, au, jV, jW, jX, jY, dT int32
	var jZ, j0, j1, dU, j2, j3, pP, bs, j4, pQ, dV, j5, pR, pS, pT, pU int32
	var j6, j7, pV, j8, j9, pW, ka, dW, pX, kb, pY, kc, dX, pZ, kd, p0 int32
	var ke, dY, p1, kf, p2, kg, dZ, p3, kh, p4, ki, d0, p5, g, f, kj int32
	var b5, b6, d1, kk, av, p6, p7, p8, p9, kl, d2, bt, km, R, b7, kn int32
	var qa, S, bu, b8, ko, qb, qc, qd, bv, qe, qf, kp, kq, kr, ks, kt int32
	var ku, qg, qh, kv, z, kw, qi, b9, kx, d3, ky, d4, kz, kA, d5, kB int32
	var d6, kC, T, qj, bw, qk, ql, kD, qm, qn, aw, d7, qo, qp, d8, kE int32
	var d9, U, bx, kF, ca, cb, kG, qq, qr, qs, by, qt, qu, kH, kI, kJ int32
	var kK, kL, kM, qv, qw, kN, A, kO, qx, cc, kP, ea, kQ, eb, kR, kS int32
	var ec, kT, ed, kU, V, qy, qz, W, bz, cd, kV, qA, qB, qC, bA, qD int32
	var qE, kW, kX, kY, kZ, k0, k1, qF, qG, k2, B, k3, qH, ce, k4, ee int32
	var k5, ef, k6, k7, eg, k8, eh, k9, X, qI, qJ, qK, l, ei, h int32
	var bB, bC int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lo, ni, np, nD, nK, nY, n5, og, on, oA, oH, o2, o9, pw, pD, qa
	_ = qK
	la = m.G0
	b = la - 560
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = l2
	if l1&3 == 0 {
		Y = l1
		goto j
	}
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if lb != 0 {
		goto aX
	}
	Z = l1 - l1
aY:
	lg = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+32))) = uint8(lg)
	et = l0 + 24
	lh = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(et))) = Z + lh + 100
	li = *(*int32)(unsafe.Add(a, uint32(b)+524))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = li
	ci = l1 + Z
	ay = l1
aZ:
	if uint32(ci) <= uint32(ay) {
		goto X
	}
	if ay&3 == 0 {
		goto a0
	}
	cj = ay
a1:
	lk = int32(*(*int8)(unsafe.Add(a, uint32(cj))))
	if -1 < lk {
		ay = cj + 1
		goto aZ
	}
a2:
	if Z < 1 {
		ck = 0
		goto Y
	}
	bG = 0
a3:
	ll = int32(*(*int8)(unsafe.Add(a, uint32(l1+bG))))
	if ll < 0 {
		ck = bG
		goto Y
	}
	ev = bG + 1
	if Z != ev {
		bG = ev
		goto a3
	}
	ck = Z
Y:
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ck))))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = lm
	ln = *(*int32)(unsafe.Add(a, _consts[0]))
	lo = Fn4103(m, ln, 16785524, b+512)
	a = m.M
	h = -1
b:
	m.G0 = b + 560
	return h
k:
	Z = ax - l1
	goto aY
j:
	ek = Y + -5
	el = Y + -4
a4:
	em = 4
	en = ek + em
	cg = el + em
	eo = *(*int32)(unsafe.Add(a, uint32(cg)))
	ep = -2139062144
	if (16843008-eo|eo)&ep == ep {
		ek = en
		el = cg
		goto a4
	}
	eq = en
	ch = cg
a5:
	er = 1
	es = eq + er
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	if lf != 0 {
		eq = es
		ch = ch + er
		goto a5
	}
	ax = es
	goto k
aX:
	bD = l1 + 1
	if bD&3 == 0 {
		Y = bD
		goto j
	}
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if lc == 0 {
		ax = bD
		goto k
	}
	bE = l1 + 2
	if bE&3 == 0 {
		Y = bE
		goto j
	}
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if ld == 0 {
		ax = bE
		goto k
	}
	ej = 3
	bF = l1 + ej
	if bF&ej == 0 {
		Y = bF
		goto j
	}
	le = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if le == 0 {
		ax = bF
		goto k
	}
	cf = l1 + 4
	if cf&3 != 0 {
		ax = cf
		goto k
	}
	Y = cf
	goto j
X:
	cl = l0 + 12
	j = l0 + 20
	ew = l0 + 8
	ex = l0 + 4
	cm = l0 + 16
	C = l0 + 32
	i = l1
Z:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if cn == 37 {
		goto a6
	}
	if cn == 0 {
		h = cn
		goto b
	}
	ey = 37
	ez = Fn12678(m, i, ey)
	a = m.M
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(ez))))
	if lp == ey {
		goto a7
	}
	co = 0
a8:
	if co == 0 {
		goto a9
	}
	dV = co - i
ba:
	j5 = -1
	pR = Fn3006(m, l0, i, dV)
	a = m.M
	if j5 < pR {
		i = i + dV
		goto Z
	}
	h = j5
	goto b
a0:
	az = ay
bb:
	eu = az + 4
	if uint32(ci) < uint32(eu) {
		goto bc
	}
	lj = *(*int32)(unsafe.Add(a, uint32(az)))
	if lj&-2139062144 == 0 {
		az = eu
		goto bb
	}
	goto a2
bc:
	if az == ci {
		goto X
	}
	cj = az
	goto a1
e:
	h = -1
	goto b
bd:
	h = -1
	goto b
aa:
	if ei != 0 {
		i = ei
		goto Z
	}
	goto bd
c:
	ei = l + 1
	goto aa
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	qJ = *(*int32)(unsafe.Add(a, _consts[1]))
	qK = Fn4103(m, qJ, 16859258, b)
	a = m.M
	h = -1
	goto b
a:
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+528)))
	b5 = base.B2i32(kj == 45)
	b6 = g - b5
	if b6 < c {
		goto be
	}
	d1 = b6
bf:
	kk = d1 + b5
	if kk < d {
		goto bg
	}
	av = kk
bh:
	p6 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if uint32(p6) < 127 {
		goto bi
	}
	if av == 0 {
		goto E
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(cm)))
	p8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if p7-p8 < av {
		goto ab
	}
E:
	kl = av - b5
	if k&17 == 16 {
		goto bj
	}
	d2 = d1
bk:
	bt = kl - d2
	km = 0
	if km < bt {
		goto bl
	}
	R = km
bm:
	b7 = 1
	kn = k & b7
	qa = base.B2i32(bt < b7)
	if bt < b7 {
		goto ac
	}
	if kn != 0 {
		goto ac
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	bu = *(*int32)(unsafe.Add(a, uint32(j)))
	b8 = 32
	ko = *(*int32)(unsafe.Add(a, uint32(S+4)))
	qb = int32(*(*uint8)(unsafe.Add(a, uint32(ko+87))))
	if qb&16 != 0 {
		goto bn
	}
	Fn4147(m, 16960939, 10231)
	a = m.M
	T = -1
f:
	if T == -1 {
		goto e
	}
	qj = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = qj + R
ac:
	if kj != 45 {
		goto bo
	}
	bw = 45
	qk = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(qk) < uint32(bw) {
		goto bp
	}
	ql = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	kD = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < ql-kD {
		aw = kD
		goto ad
	}
bp:
	qm = Fn2996(m, l0, 1, bw)
	a = m.M
	if 0 <= qm {
		goto bq
	}
	kE = -1
br:
	if kE == -1 {
		goto e
	}
bo:
	d9 = d2 - b6
	if d9 < 1 {
		goto bs
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	bx = *(*int32)(unsafe.Add(a, uint32(j)))
	kF = 0
	if kF < d9 {
		goto bt
	}
	ca = kF
bu:
	cb = 48
	kG = *(*int32)(unsafe.Add(a, uint32(U+4)))
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(kG+87))))
	if qq&16 != 0 {
		goto bv
	}
	Fn4147(m, 16960939, 10231)
	a = m.M
	V = -1
g:
	if V == -1 {
		goto e
	}
	qy = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = qy + ca
bs:
	qz = Fn3006(m, l0, b+528|b5, b6)
	a = m.M
	if qz < 0 {
		goto e
	}
	if bt < b7 {
		l = f
		goto c
	}
	if kn == 0 {
		l = f
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	bz = *(*int32)(unsafe.Add(a, uint32(j)))
	cd = 32
	kV = *(*int32)(unsafe.Add(a, uint32(W+4)))
	qA = int32(*(*uint8)(unsafe.Add(a, uint32(kV+87))))
	if qA&16 != 0 {
		goto bw
	}
	Fn4147(m, 16960939, 10231)
	a = m.M
	X = -1
h:
	if X == -1 {
		goto e
	}
	qI = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = qI + R
	l = f
	goto c
bx:
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	if pS != 0 {
		j6 = jL
		goto by
	}
	pT = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(pT)
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	j6 = pU
by:
	j7 = j6&255 + -88
	switch j7 {
	case 0, 12, 17, 23, 29, 32:
		goto bz
	default:
		goto d
	}
a9:
	if i&3 == 0 {
		au = i
		goto l
	}
	pL = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if pL != 0 {
		goto bA
	}
	j4 = i - i
bB:
	pQ = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(pQ)
	dV = j4
	goto ba
a6:
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	if eA == 37 {
		goto bC
	}
	u = i + 2
	ab = 0
	bH = eA
bD:
	cr = bH & 255
	switch cr + -35 {
	case 0:
		goto bE
	default:
	case 10:
		cs = 1
		goto F
	case 13:
		goto bF
	}
	if cr != 42 {
		goto bG
	}
	eC = *(*int32)(unsafe.Add(a, uint32(b)+520))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = eC + 4
	ct = *(*int32)(unsafe.Add(a, uint32(eC)))
	eD = 31
	eE = ct >> (uint(eD) % 32)
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	D = u
	k = int32(uint32(ct)>>(uint(eD)%32)) | ab
	d = ct ^ eE - eE
	aA = lz
G:
	eL = -1
	if aA&255 == 46 {
		goto bH
	}
	e = D
	aB = aA
	c = eL
B:
	switch aB&255 + -106 {
	case 0:
		goto bI
	default:
	case 2:
		goto bJ
	case 10:
		goto bK
	case 16:
		goto bL
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if e0 == 0 {
		goto d
	}
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	if lO != 0 {
		e1 = e0
		goto bM
	}
	lP = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(lP)
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	e1 = lQ
bM:
	e2 = e1 & 255
	e3 = e2 + -65
	switch e3 {
	case 0:
		goto ae
	default:
		goto d
	case 13:
		goto af
	case 17:
		goto ag
	case 18:
		goto ah
	case 19:
		goto ai
	case 20:
		goto aj
	case 21:
		goto ak
	case 23, 35, 40, 46, 52, 55:
		goto al
	case 34, 47:
		goto bN
	case 50:
		goto am
	}
a7:
	co = ez
	goto a8
bC:
	lq = *(*int32)(unsafe.Add(a, uint32(cl)))
	if uint32(lq) < 37 {
		goto bO
	}
	lr = *(*int32)(unsafe.Add(a, uint32(cm)))
	eB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 0 < lr-eB {
		aa = eB
		goto an
	}
bO:
	ls = Fn2996(m, l0, 1, 37)
	a = m.M
	if 0 <= ls {
		goto bP
	}
	h = -1
	goto b
an:
	cp = *(*int32)(unsafe.Add(a, uint32(ex)))
	lu = *(*int32)(unsafe.Add(a, uint32(ew)))
	switch lu + -1 {
	case 0:
		goto bQ
	case 1:
		goto bR
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(cp+aa<<2))) = 37
	cq = aa
ao:
	*(*int32)(unsafe.Add(a, uint32(j))) = cq + 1
	ei = i + 2
	goto aa
bP:
	lt = *(*int32)(unsafe.Add(a, uint32(j)))
	aa = lt
	goto an
bR:
	lx = 37
	*(*uint16)(unsafe.Add(a, uint32(cp+aa<<1))) = uint16(lx)
	cq = aa
	goto ao
bQ:
	lv = 37
	*(*uint8)(unsafe.Add(a, uint32(cp+aa))) = uint8(lv)
	lw = *(*int32)(unsafe.Add(a, uint32(j)))
	cq = lw
	goto ao
F:
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	u = u + 1
	ab = cs | ab
	bH = ly
	goto bD
bE:
	cs = 8
	goto F
bF:
	cs = 16
	goto F
bG:
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(cr<<2)+uint32(_consts[2]))))
	if lA&4 == 0 {
		eF = -1
		D = u + eF
		k = ab
		d = eF
		aA = bH
		goto G
	}
	eG = base.I32_extend8_s(bH) + -48
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(cu<<2)+uint32(_consts[2]))))
	if lB&4 == 0 {
		D = u
		k = ab
		d = eG
		aA = cu
		goto G
	}
	eH = u
	cv = eG
	eI = cu
bS:
	eJ = base.I32_extend8_s(eI)
	lC = base.I32_div_s(-2147483601-eJ, int32(10))
	if cv <= lC {
		goto bT
	}
	lD = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, lD, 16905373)
	a = m.M
	h = -1
	goto b
bU:
	D = cw
	k = ab
	d = eK
	aA = cx
	goto G
bT:
	eK = eJ + cv*10 + -48
	cw = eH + 1
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(cx<<2)+uint32(_consts[2]))))
	if lE&4 != 0 {
		eH = cw
		cv = eK
		eI = cx
		goto bS
	}
	goto bU
bH:
	eM = D + 1
	cy = int32(*(*int8)(unsafe.Add(a, uint32(eM))))
	eN = cy & 255
	if eN != 42 {
		goto bV
	}
	eO = *(*int32)(unsafe.Add(a, uint32(b)+520))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = eO + 4
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	if eP < 0 {
		goto bW
	}
	eQ = eP
bX:
	eR = D + 2
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(eR))))
	e = eR
	aB = lF
	c = eQ
	goto B
bV:
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(eN<<2)+uint32(_consts[2]))))
	if lG&4 == 0 {
		e = eM
		aB = cy
		c = eL
		goto B
	}
	eS = cy + -48
	eT = 2
	cz = D + eT
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(cz))))
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(cA<<(uint(eT)%32))+uint32(_consts[2]))))
	if lH&4 == 0 {
		e = cz
		aB = cA
		c = eS
		goto B
	}
	eU = cz
	eV = cA
	cB = eS
bY:
	eW = base.I32_extend8_s(eV)
	lI = base.I32_div_s(-2147483601-eW, int32(10))
	if cB <= lI {
		goto bZ
	}
	lJ = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, lJ, 16905355)
	a = m.M
	h = -1
	goto b
bW:
	eQ = -2
	goto bX
b0:
	e = cC
	aB = cD
	c = eX
	goto B
bZ:
	eX = eW + cB*10 + -48
	cC = eU + 1
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(cD<<2)+uint32(_consts[2]))))
	if lK&4 != 0 {
		eU = cC
		eV = cD
		cB = eX
		goto bY
	}
	goto b0
b1:
	jM = *(*int32)(unsafe.Add(a, uint32(b)+520))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = jM + 4
	jN = -1
	b0 = *(*int32)(unsafe.Add(a, uint32(jM)))
	if c == jN {
		goto b2
	}
	jO = 0
	if c < 1 {
		bq = jO
		goto H
	}
	dP = jO
	dQ = b0
b3:
	pI = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if pI == 0 {
		bq = dP
		goto H
	}
	jP = dP + 1
	if c != jP {
		dP = jP
		dQ = dQ + 4
		goto b3
	}
	bq = c
H:
	jQ = -1
	if jQ < d {
		goto b4
	}
	pK = Fn3048(m, l0, b0, bq)
	a = m.M
	jT = pK
b5:
	if jT <= -1 {
		h = jN
		goto b
	}
	l = p
	goto c
b6:
	Q = e + 2
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if jL != 0 {
		goto bx
	}
	goto d
af:
	je = *(*int32)(unsafe.Add(a, uint32(b)+520))
	jf = 4
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = je + jf
	aq = *(*int32)(unsafe.Add(a, uint32(je)))
	pe = *(*int32)(unsafe.Add(a, uint32(aq+jf)))
	pf = *(*int32)(unsafe.Add(a, uint32(pe+84)))
	if pf < 0 {
		goto b7
	}
	pg = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, pg, 16917810)
	a = m.M
	h = -1
	goto b
ai:
	iE = *(*int32)(unsafe.Add(a, uint32(b)+520))
	iF = 4
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = iE + iF
	oM = *(*int32)(unsafe.Add(a, uint32(iE)))
	r = *(*int32)(unsafe.Add(a, uint32(oM+iF)))
	iG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iG {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = iG + 1
b8:
	if k&8 == 0 {
		goto b9
	}
	oN = m.G0
	an = oN - 16
	m.G0 = an
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(r+85))))
	if oO&2 != 0 {
		goto ca
	}
	oP = *(*int32)(unsafe.Add(a, uint32(r+12)))
	oQ = Fn3052(m, oP)
	a = m.M
	ao = oQ
m:
	m.G0 = an + 16
	s = ao
cb:
	iQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iQ {
		goto ap
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = iR
	if iR != 0 {
		goto ap
	}
	Fn2144(m, r)
	a = m.M
ap:
	if s != 0 {
		goto cc
	}
	h = -1
	goto b
ae:
	ic = *(*int32)(unsafe.Add(a, uint32(b)+520))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = ic + 4
	os = *(*int32)(unsafe.Add(a, uint32(ic)))
	dC = 0
	L = Fn2153(m, os)
	a = m.M
	if L == dC {
		a8 = dC
		goto n
	}
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(L+16))))
	if ot&64 == 0 {
		goto cd
	}
	q = L
ce:
	if q != 0 {
		goto cf
	}
	h = -1
	goto b
ag:
	hP = *(*int32)(unsafe.Add(a, uint32(b)+520))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = hP + 4
	oa = *(*int32)(unsafe.Add(a, uint32(hP)))
	w = Fn2153(m, oa)
	a = m.M
	if w != 0 {
		goto cg
	}
	h = -1
	goto b
ah:
	hs = *(*int32)(unsafe.Add(a, uint32(b)+520))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = hs + 4
	nS = *(*int32)(unsafe.Add(a, uint32(hs)))
	v = Fn2152(m, nS)
	a = m.M
	if v != 0 {
		goto ch
	}
	h = -1
	goto b
ci:
	bT = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if c == -1 {
		goto cj
	}
	hm = 0
	if c < 1 {
		aW = hm
		goto I
	}
	dt = hm
	du = bT
ck:
	nP = *(*int32)(unsafe.Add(a, uint32(du)))
	if nP == 0 {
		aW = dt
		goto I
	}
	hn = dt + 1
	if c != hn {
		dt = hn
		du = du + 4
		goto ck
	}
	aW = c
I:
	ho = -1
	if ho < d {
		goto cl
	}
	nR = Fn3048(m, l0, bT, aW)
	a = m.M
	hr = nR
cm:
	if 0 <= hr {
		l = p
		goto c
	}
	h = -1
	goto b
aq:
	g2 = -1
	aR = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	ny = base.B2i32(c < aR)
	if base.B2i32(c != g2)&ny != 0 {
		goto ar
	}
	if aR < d {
		goto ar
	}
	nz = Fn3003(m, l0, ah)
	a = m.M
	hl = nz
cn:
	if hl != -1 {
		l = g1
		goto c
	}
	h = g2
	goto b
co:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+520))
	gZ = dp + 4
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = dp + 8
	if g0 == 0 {
		goto ci
	}
	ah = g0
	g1 = p
	goto aq
ak:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+520))
	gR = dk + 4
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = dk + 8
	if gS != 0 {
		ah = gS
		g1 = e
		goto aq
	}
	bP = *(*int32)(unsafe.Add(a, uint32(gR)))
	nu = m.G0
	dl = nu - 16
	m.G0 = dl
	if c == -1 {
		goto cp
	}
	if c < 1 {
		bR = 0
		goto as
	}
	bQ = 0
cq:
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(bP+bQ))))
	if nv == 0 {
		bR = bQ
		goto as
	}
	gT = bQ + 1
	if c != gT {
		bQ = gT
		goto cq
	}
	bR = c
as:
	if bR == c {
		goto cr
	}
	gU = 0
cs:
	dm = bR
	dn = gU
ct:
	gV = -1
	if gV < d {
		goto cu
	}
	nx = Fn3124(m, l0, bP, dm, 3, 16936858, dn)
	a = m.M
	aQ = nx
C:
	m.G0 = dl + 16
	if 0 <= aQ {
		l = e
		goto c
	}
	h = -1
	goto b
aj:
	gw = *(*int32)(unsafe.Add(a, uint32(b)+520))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = gw + 4
	gx = -1
	aJ = *(*int32)(unsafe.Add(a, uint32(gw)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
	nd = base.B2i32(c < aK)
	if base.B2i32(c != gx)&nd != 0 {
		goto at
	}
	if aK < d {
		goto at
	}
	ne = Fn3003(m, l0, aJ)
	a = m.M
	gQ = ne
cv:
	if gQ != -1 {
		l = e
		goto c
	}
	h = gx
	goto b
am:
	gn = *(*int32)(unsafe.Add(a, uint32(b)+520))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = gn + 4
	gp = -1
	bL = *(*int32)(unsafe.Add(a, uint32(gn)))
	m9 = m.G0
	dd = m9 - 16
	m.G0 = dd
	if c == gp {
		goto cw
	}
	if c < 1 {
		bN = 0
		goto au
	}
	bM = 0
cx:
	na = int32(*(*uint8)(unsafe.Add(a, uint32(bL+bM))))
	if na == 0 {
		bN = bM
		goto au
	}
	gq = bM + 1
	if c != gq {
		bM = gq
		goto cx
	}
	bN = c
au:
	if bN == c {
		goto cy
	}
	gr = 0
cz:
	de = bN
	df = gr
cA:
	gs = -1
	if gs < d {
		goto cB
	}
	nc = Fn3124(m, l0, bL, de, 3, 16936858, df)
	a = m.M
	aI = nc
D:
	m.G0 = dd + 16
	if -1 < aI {
		l = e
		goto c
	}
	h = gp
	goto b
cC:
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+520))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = f7 + 4
	mZ = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = mZ
	f8 = b + 96
	m0 = m.G0
	f9 = 16
	c7 = m0 - f9
	m.G0 = c7
	*(*int32)(unsafe.Add(a, uint32(c7)+12)) = f8
	c8 = Fn12663(m, b+528, 16875482, f8)
	a = m.M
	m.G0 = c7 + f9
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(b)+529)))
	if ga == 120 {
		dc = c8
		goto av
	}
	if ga != 88 {
		goto cD
	}
	m1 = 120
	*(*uint8)(unsafe.Add(a, uint32(b)+529)) = uint8(m1)
	dc = c8
av:
	gm = -1
	m8 = Fn3006(m, l0, b+528, dc)
	a = m.M
	if gm < m8 {
		l = e
		goto c
	}
	h = gm
	goto b
al:
	fX = *(*int32)(unsafe.Add(a, uint32(b)+520))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = fX + 4
	aF = *(*int32)(unsafe.Add(a, uint32(fX)))
	switch e2 + -88 {
	case 0:
		goto cE
	default:
	case 23:
		goto cF
	case 29:
		goto cG
	case 32:
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aF
	c5 = 16
	f6 = b + c5
	mX = m.G0
	c6 = mX - c5
	m.G0 = c6
	*(*int32)(unsafe.Add(a, uint32(c6)+12)) = f6
	mY = Fn12663(m, b+528, 16958647, f6)
	a = m.M
	m.G0 = c6 + c5
	g = mY
	f = e
	goto a
cI:
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bB
	fV = b + 432
	mN = m.G0
	fW = 16
	c0 = mN - fW
	m.G0 = c0
	*(*int32)(unsafe.Add(a, uint32(c0)+12)) = fV
	mO = Fn12663(m, b+528, 16945824, fV)
	a = m.M
	m.G0 = c0 + fW
	g = mO
	f = G
	goto a
cJ:
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bB
	fT = b + 496
	mL = m.G0
	fU = 16
	cZ = mL - fU
	m.G0 = cZ
	*(*int32)(unsafe.Add(a, uint32(cZ)+12)) = fT
	mM = Fn12663(m, b+528, 16968936, fT)
	a = m.M
	m.G0 = cZ + fU
	g = mM
	f = G
	goto a
cK:
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bB
	fR = b + 480
	mJ = m.G0
	fS = 16
	cY = mJ - fS
	m.G0 = cY
	*(*int32)(unsafe.Add(a, uint32(cY)+12)) = fR
	mK = Fn12663(m, b+528, 16785015, fR)
	a = m.M
	m.G0 = cY + fS
	g = mK
	f = G
	goto a
cL:
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bB
	fP = b + 464
	mH = m.G0
	fQ = 16
	cX = mH - fQ
	m.G0 = cX
	*(*int32)(unsafe.Add(a, uint32(cX)+12)) = fP
	mI = Fn12663(m, b+528, 16786961, fP)
	a = m.M
	m.G0 = cX + fQ
	g = mI
	f = G
	goto a
cM:
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bB
	fN = b + 448
	mF = m.G0
	fO = 16
	cW = mF - fO
	m.G0 = cW
	*(*int32)(unsafe.Add(a, uint32(cW)+12)) = fN
	mG = Fn12663(m, b+528, 16876106, fN)
	a = m.M
	m.G0 = cW + fO
	g = mG
	f = G
	goto a
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = aE
	fL = b + 352
	mD = m.G0
	fM = 16
	cV = mD - fM
	m.G0 = cV
	*(*int32)(unsafe.Add(a, uint32(cV)+12)) = fL
	mE = Fn12663(m, b+528, 16942877, fL)
	a = m.M
	m.G0 = cV + fM
	g = mE
	f = F
	goto a
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = aE
	fJ = b + 416
	mB = m.G0
	fK = 16
	cU = mB - fK
	m.G0 = cU
	*(*int32)(unsafe.Add(a, uint32(cU)+12)) = fJ
	mC = Fn12663(m, b+528, 16968923, fJ)
	a = m.M
	m.G0 = cU + fK
	g = mC
	f = F
	goto a
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = aE
	fH = b + 400
	mz = m.G0
	fI = 16
	cT = mz - fI
	m.G0 = cT
	*(*int32)(unsafe.Add(a, uint32(cT)+12)) = fH
	mA = Fn12663(m, b+528, 16784986, fH)
	a = m.M
	m.G0 = cT + fI
	g = mA
	f = F
	goto a
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = aE
	fF = b + 384
	mx = m.G0
	fG = 16
	cS = mx - fG
	m.G0 = cS
	*(*int32)(unsafe.Add(a, uint32(cS)+12)) = fF
	my = Fn12663(m, b+528, 16786868, fF)
	a = m.M
	m.G0 = cS + fG
	g = my
	f = F
	goto a
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = aE
	fD = b + 368
	mv = m.G0
	fE = 16
	cR = mv - fE
	m.G0 = cR
	*(*int32)(unsafe.Add(a, uint32(cR)+12)) = fD
	mw = Fn12663(m, b+528, 16875573, fD)
	a = m.M
	m.G0 = cR + fE
	g = mw
	f = F
	goto a
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aD
	fB = b + 272
	mt = m.G0
	fC = 16
	cQ = mt - fC
	m.G0 = cQ
	*(*int32)(unsafe.Add(a, uint32(cQ)+12)) = fB
	mu = Fn12663(m, b+528, 16942856, fB)
	a = m.M
	m.G0 = cQ + fC
	g = mu
	f = E
	goto a
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = aD
	fz = b + 336
	mr = m.G0
	fA = 16
	cP = mr - fA
	m.G0 = cP
	*(*int32)(unsafe.Add(a, uint32(cP)+12)) = fz
	ms = Fn12663(m, b+528, 16968919, fz)
	a = m.M
	m.G0 = cP + fA
	g = ms
	f = E
	goto a
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = aD
	fx = b + 320
	mp = m.G0
	fy = 16
	cO = mp - fy
	m.G0 = cO
	*(*int32)(unsafe.Add(a, uint32(cO)+12)) = fx
	mq = Fn12663(m, b+528, 16784978, fx)
	a = m.M
	m.G0 = cO + fy
	g = mq
	f = E
	goto a
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aD
	fv = b + 304
	mn = m.G0
	fw = 16
	cN = mn - fw
	m.G0 = cN
	*(*int32)(unsafe.Add(a, uint32(cN)+12)) = fv
	mo = Fn12663(m, b+528, 16786850, fv)
	a = m.M
	m.G0 = cN + fw
	g = mo
	f = E
	goto a
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = aD
	ft = b + 288
	ml = m.G0
	fu = 16
	cM = ml - fu
	m.G0 = cM
	*(*int32)(unsafe.Add(a, uint32(cM)+12)) = ft
	mm = Fn12663(m, b+528, 16875485, ft)
	a = m.M
	m.G0 = cM + fu
	g = mm
	f = E
	goto a
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aC
	fr = b + 112
	mj = m.G0
	fs = 16
	cL = mj - fs
	m.G0 = cL
	*(*int32)(unsafe.Add(a, uint32(cL)+12)) = fr
	mk = Fn12663(m, b+528, 16945820, fr)
	a = m.M
	m.G0 = cL + fs
	g = mk
	f = p
	goto a
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aC
	fp = b + 176
	mh = m.G0
	fq = 16
	cK = mh - fq
	m.G0 = cK
	*(*int32)(unsafe.Add(a, uint32(cK)+12)) = fp
	mi = Fn12663(m, b+528, 16968932, fp)
	a = m.M
	m.G0 = cK + fq
	g = mi
	f = p
	goto a
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aC
	fn = b + 160
	mf = m.G0
	fo = 16
	cJ = mf - fo
	m.G0 = cJ
	*(*int32)(unsafe.Add(a, uint32(cJ)+12)) = fn
	mg = Fn12663(m, b+528, 16785011, fn)
	a = m.M
	m.G0 = cJ + fo
	g = mg
	f = p
	goto a
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aC
	fl = b + 144
	md = m.G0
	fm = 16
	cI = md - fm
	m.G0 = cI
	*(*int32)(unsafe.Add(a, uint32(cI)+12)) = fl
	me = Fn12663(m, b+528, 16786957, fl)
	a = m.M
	m.G0 = cI + fm
	g = me
	f = p
	goto a
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aC
	fj = b + 128
	mb = m.G0
	fk = 16
	cH = mb - fk
	m.G0 = cH
	*(*int32)(unsafe.Add(a, uint32(cH)+12)) = fj
	mc = Fn12663(m, b+528, 16876102, fj)
	a = m.M
	m.G0 = cH + fk
	g = mc
	f = p
	goto a
c2:
	ma = *(*int32)(unsafe.Add(a, uint32(b)+520))
	fi = (ma + 7) & -8
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = fi + 8
	bB = *(*int64)(unsafe.Add(a, uint32(fi)))
	switch fc {
	case 0:
		goto cJ
	default:
		goto cI
	case 23:
		goto cM
	case 29:
		goto cL
	case 32:
		goto cK
	}
c3:
	fh = *(*int32)(unsafe.Add(a, uint32(b)+520))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = fh + 4
	aE = *(*int32)(unsafe.Add(a, uint32(fh)))
	switch e9 {
	case 0:
		goto cO
	default:
		goto cN
	case 23:
		goto cR
	case 29:
		goto cQ
	case 32:
		goto cP
	}
c4:
	fg = *(*int32)(unsafe.Add(a, uint32(b)+520))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = fg + 4
	aD = *(*int32)(unsafe.Add(a, uint32(fg)))
	switch e6 {
	case 0:
		goto cT
	default:
		goto cS
	case 23:
		goto cW
	case 29:
		goto cV
	case 32:
		goto cU
	}
c5:
	ff = *(*int32)(unsafe.Add(a, uint32(b)+520))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = ff + 4
	aC = *(*int32)(unsafe.Add(a, uint32(ff)))
	switch eZ + -88 {
	case 0:
		goto cY
	default:
		goto cX
	case 23:
		goto c1
	case 29:
		goto c0
	case 32:
		goto cZ
	}
bN:
	if -1 < d {
		goto d
	}
	if -1 < c {
		goto d
	}
	switch e3 {
	case 0:
		goto ae
	default:
		goto d
	case 13:
		goto af
	case 17:
		goto ag
	case 18:
		goto ah
	case 19:
		goto ai
	case 20:
		goto aj
	case 21:
		goto ak
	case 23, 35, 40, 46, 52, 55:
		goto al
	case 34:
		goto c6
	case 47:
		goto cC
	case 50:
		goto am
	}
bI:
	G = e + 1
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if fa == 0 {
		goto d
	}
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	if lX != 0 {
		fb = fa
		goto c7
	}
	lY = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(lY)
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	fb = lZ
c7:
	fc = fb&255 + -88
	switch fc {
	case 0, 12, 17, 23, 29, 32:
		goto c2
	default:
		goto d
	}
bK:
	F = e + 1
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if e7 == 0 {
		goto d
	}
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	if lU != 0 {
		e8 = e7
		goto c8
	}
	lV = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(lV)
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	e8 = lW
c8:
	e9 = e8&255 + -88
	switch e9 {
	case 0, 12, 17, 23, 29, 32:
		goto c3
	default:
		goto d
	}
bL:
	E = e + 1
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if e4 == 0 {
		goto d
	}
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	if lR != 0 {
		e5 = e4
		goto c9
	}
	lS = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(lS)
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	e5 = lT
c9:
	e6 = e5&255 + -88
	switch e6 {
	case 0, 12, 17, 23, 29, 32:
		goto c4
	default:
		goto d
	}
bJ:
	p = e + 1
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if cE == 108 {
		goto b6
	}
	if cE == 0 {
		goto d
	}
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	if lL != 0 {
		eY = cE
		goto da
	}
	lM = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(lM)
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	eY = lN
da:
	eZ = eY & 255
	switch eZ + -86 {
	case 0:
		goto co
	default:
		goto d
	case 2, 14, 19, 25, 31, 34:
		goto c5
	case 29:
		goto b1
	}
c6:
	fd = *(*int32)(unsafe.Add(a, uint32(b)+520))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = fd + 4
	ac = *(*int32)(unsafe.Add(a, uint32(fd)))
	if !(uint32(ac) < 1114112) {
		l3 = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4116(m, l3, 17038655)
		a = m.M
		h = -1
		goto b
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if uint32(l4) < uint32(ac) {
		goto db
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(cm)))
	fe = *(*int32)(unsafe.Add(a, uint32(j)))
	if 0 < l5-fe {
		ad = fe
		goto aw
	}
db:
	l6 = Fn2996(m, l0, 1, ac)
	a = m.M
	if 0 <= l6 {
		goto dc
	}
	h = -1
	goto b
aw:
	cF = *(*int32)(unsafe.Add(a, uint32(ex)))
	l8 = *(*int32)(unsafe.Add(a, uint32(ew)))
	switch l8 + -1 {
	case 0:
		goto dd
	case 1:
		goto de
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(cF+ad<<2))) = ac
	cG = ad
ax:
	*(*int32)(unsafe.Add(a, uint32(j))) = cG + 1
	l = e
	goto c
dc:
	l7 = *(*int32)(unsafe.Add(a, uint32(j)))
	ad = l7
	goto aw
de:
	*(*uint16)(unsafe.Add(a, uint32(cF+ad<<1))) = uint16(ac)
	cG = ad
	goto ax
dd:
	*(*uint8)(unsafe.Add(a, uint32(cF+ad))) = uint8(ac)
	l9 = *(*int32)(unsafe.Add(a, uint32(j)))
	cG = l9
	goto ax
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aF
	f4 = b + 80
	mV = m.G0
	f5 = 16
	c4 = mV - f5
	m.G0 = c4
	*(*int32)(unsafe.Add(a, uint32(c4)+12)) = f4
	mW = Fn12663(m, b+528, 16969847, f4)
	a = m.M
	m.G0 = c4 + f5
	g = mW
	f = e
	goto a
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	f2 = b + 64
	mT = m.G0
	f3 = 16
	c3 = mT - f3
	m.G0 = c3
	*(*int32)(unsafe.Add(a, uint32(c3)+12)) = f2
	mU = Fn12663(m, b+528, 16785896, f2)
	a = m.M
	m.G0 = c3 + f3
	g = mU
	f = e
	goto a
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aF
	f0 = b + 48
	mR = m.G0
	f1 = 16
	c2 = mR - f1
	m.G0 = c2
	*(*int32)(unsafe.Add(a, uint32(c2)+12)) = f0
	mS = Fn12663(m, b+528, 16787079, f0)
	a = m.M
	m.G0 = c2 + f1
	g = mS
	f = e
	goto a
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aF
	fY = b + 32
	mP = m.G0
	fZ = 16
	c1 = mP - fZ
	m.G0 = c1
	*(*int32)(unsafe.Add(a, uint32(c1)+12)) = fY
	mQ = Fn12663(m, b+528, 16876530, fY)
	a = m.M
	m.G0 = c1 + fZ
	g = mQ
	f = e
	goto a
cD:
	ae = b + 528
	if ae&3 == 0 {
		af = ae
		goto o
	}
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if m2 != 0 {
		goto df
	}
	gk = ae - ae
dg:
	gl = gk + 1
	if gl == 0 {
		goto dh
	}
	base.MemoryCopy(m, b+528|2, b+528, gl)
dh:
	m7 = 30768
	*(*uint16)(unsafe.Add(a, uint32(b)+528)) = uint16(m7)
	dc = c8 + 2
	goto av
p:
	gk = aG - ae
	goto dg
o:
	gb = af + -5
	gc = af + -4
di:
	gd = 4
	ge = gb + gd
	da = gc + gd
	gf = *(*int32)(unsafe.Add(a, uint32(da)))
	gg = -2139062144
	if (16843008-gf|gf)&gg == gg {
		gb = ge
		gc = da
		goto di
	}
	gh = ge
	db = da
dj:
	gi = 1
	gj = gh + gi
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	if m6 != 0 {
		gh = gj
		db = db + gi
		goto dj
	}
	aG = gj
	goto p
df:
	bI = b + 529
	if bI&3 == 0 {
		af = bI
		goto o
	}
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	if m3 == 0 {
		aG = bI
		goto p
	}
	bJ = b + 530
	if bJ&3 == 0 {
		af = bJ
		goto o
	}
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if m4 == 0 {
		aG = bJ
		goto p
	}
	bK = b + 531
	if bK&3 == 0 {
		af = bK
		goto o
	}
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if m5 == 0 {
		aG = bK
		goto p
	}
	c9 = b + 532
	if c9&3 != 0 {
		aG = c9
		goto p
	}
	af = c9
	goto o
cw:
	nb = Fn12685(m, bL)
	a = m.M
	de = nb
	df = 0
	goto cA
cy:
	gr = dd + 12
	goto cz
cB:
	gt = 0
	aH = Fn3050(m, bL, de, gt, 16936858, df)
	a = m.M
	if aH == gt {
		aI = gs
		goto D
	}
	dg = Fn3067(m, l0, aH, d, -1, k)
	a = m.M
	gu = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gu {
		aI = dg
		goto D
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gv
	if gv != 0 {
		aI = dg
		goto D
	}
	Fn2144(m, aH)
	a = m.M
	aI = dg
	goto D
at:
	if c < aK {
		goto dk
	}
	gy = aK
dl:
	if c == -1 {
		goto dm
	}
	H = gy
dn:
	gz = *(*int32)(unsafe.Add(a, uint32(aJ+16)))
	if gz&64 != 0 {
		gE = 127
		goto do
	}
	gA = 2
	gB = int32(uint32(gz)>>(uint(gA)%32)) & 7
	if gB == gA {
		goto dp
	}
	gC = 1114111
dq:
	if gB == 1 {
		goto dr
	}
	gD = gC
ds:
	gE = gD
do:
	if d < H {
		goto dt
	}
	aL = d
du:
	dh = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(dh) < uint32(gE) {
		goto dv
	}
	gF = dh
dw:
	if aL == 0 {
		goto J
	}
	nf = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	ng = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if nf-ng < aL {
		gG = gF
		goto ay
	}
J:
	aM = d - H
	bO = 0
	ni = base.B2i32(bO < aM)
	if bO < aM {
		goto dx
	}
	aN = bO
dy:
	gI = k & 1
	if gI != 0 {
		goto dz
	}
	if bO < aM {
		goto dA
	}
dz:
	nj = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	gL = nj
dB:
	aO = 0
	no = *(*int32)(unsafe.Add(a, uint32(l0)))
	np = Fn3043(m, no, gL, aJ, aO, H, aO)
	a = m.M
	gM = l0 + 20
	nq = *(*int32)(unsafe.Add(a, uint32(gM)))
	gN = nq + H
	*(*int32)(unsafe.Add(a, uint32(gM))) = gN
	if gI == aO {
		ag = aO
		goto q
	}
	if aM < 1 {
		ag = aO
		goto q
	}
	gO = -1
	nr = *(*int32)(unsafe.Add(a, uint32(l0)))
	ns = Fn3069(m, nr, gN, aN, 32)
	a = m.M
	if ns == gO {
		ag = gO
		goto q
	}
	gP = l0 + 20
	nt = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = nt + aN
	ag = 0
q:
	gQ = ag
	goto cv
dk:
	gy = c
	goto dl
dm:
	H = aK
	goto dn
dp:
	gC = 65535
	goto dq
dr:
	gD = 255
	goto ds
dt:
	aL = H
	goto du
ay:
	gH = -1
	nh = Fn2996(m, l0, aL, gG)
	a = m.M
	if nh == gH {
		ag = gH
		goto q
	}
	goto J
dC:
	if aL == 0 {
		goto J
	}
	gG = di
	goto ay
dv:
	di = Fn3059(m, aJ, 0, H)
	a = m.M
	if uint32(dh) < uint32(di) {
		goto dC
	}
	gF = di
	goto dw
dx:
	aN = aM
	goto dy
dA:
	gJ = -1
	nk = *(*int32)(unsafe.Add(a, uint32(l0)))
	dj = l0 + 20
	nl = *(*int32)(unsafe.Add(a, uint32(dj)))
	nm = Fn3069(m, nk, nl, aN, 32)
	a = m.M
	if nm == gJ {
		ag = gJ
		goto q
	}
	nn = *(*int32)(unsafe.Add(a, uint32(dj)))
	gK = nn + aN
	*(*int32)(unsafe.Add(a, uint32(dj))) = gK
	gL = gK
	goto dB
cp:
	nw = Fn12685(m, bP)
	a = m.M
	dm = nw
	dn = 0
	goto ct
cr:
	gU = dl + 12
	goto cs
cu:
	gW = 0
	aP = Fn3050(m, bP, dm, gW, 16936858, dn)
	a = m.M
	if aP == gW {
		aQ = gV
		goto C
	}
	do = Fn3067(m, l0, aP, d, -1, k)
	a = m.M
	gX = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gX {
		aQ = do
		goto C
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gY
	if gY != 0 {
		aQ = do
		goto C
	}
	Fn2144(m, aP)
	a = m.M
	aQ = do
	goto C
ar:
	if c < aR {
		goto dD
	}
	g3 = aR
dE:
	if c == -1 {
		goto dF
	}
	I = g3
dG:
	g4 = *(*int32)(unsafe.Add(a, uint32(ah+16)))
	if g4&64 != 0 {
		g9 = 127
		goto dH
	}
	g5 = 2
	g6 = int32(uint32(g4)>>(uint(g5)%32)) & 7
	if g6 == g5 {
		goto dI
	}
	g7 = 1114111
dJ:
	if g6 == 1 {
		goto dK
	}
	g8 = g7
dL:
	g9 = g8
dH:
	if d < I {
		goto dM
	}
	aS = d
dN:
	dq = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(dq) < uint32(g9) {
		goto dO
	}
	ha = dq
dP:
	if aS == 0 {
		goto K
	}
	nA = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	nB = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if nA-nB < aS {
		hb = ha
		goto az
	}
K:
	aT = d - I
	bS = 0
	nD = base.B2i32(bS < aT)
	if bS < aT {
		goto dQ
	}
	aU = bS
dR:
	hd = k & 1
	if hd != 0 {
		goto dS
	}
	if bS < aT {
		goto dT
	}
dS:
	nE = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	hg = nE
dU:
	aV = 0
	nJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	nK = Fn3043(m, nJ, hg, ah, aV, I, aV)
	a = m.M
	hh = l0 + 20
	nL = *(*int32)(unsafe.Add(a, uint32(hh)))
	hi = nL + I
	*(*int32)(unsafe.Add(a, uint32(hh))) = hi
	if hd == aV {
		ai = aV
		goto r
	}
	if aT < 1 {
		ai = aV
		goto r
	}
	hj = -1
	nM = *(*int32)(unsafe.Add(a, uint32(l0)))
	nN = Fn3069(m, nM, hi, aU, 32)
	a = m.M
	if nN == hj {
		ai = hj
		goto r
	}
	hk = l0 + 20
	nO = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = nO + aU
	ai = 0
r:
	hl = ai
	goto cn
dD:
	g3 = c
	goto dE
dF:
	I = aR
	goto dG
dI:
	g7 = 65535
	goto dJ
dK:
	g8 = 255
	goto dL
dM:
	aS = I
	goto dN
az:
	hc = -1
	nC = Fn2996(m, l0, aS, hb)
	a = m.M
	if nC == hc {
		ai = hc
		goto r
	}
	goto K
dV:
	if aS == 0 {
		goto K
	}
	hb = dr
	goto az
dO:
	dr = Fn3059(m, ah, 0, I)
	a = m.M
	if uint32(dq) < uint32(dr) {
		goto dV
	}
	ha = dr
	goto dP
dQ:
	aU = aT
	goto dR
dT:
	he = -1
	nF = *(*int32)(unsafe.Add(a, uint32(l0)))
	ds = l0 + 20
	nG = *(*int32)(unsafe.Add(a, uint32(ds)))
	nH = Fn3069(m, nF, nG, aU, 32)
	a = m.M
	if nH == he {
		ai = he
		goto r
	}
	nI = *(*int32)(unsafe.Add(a, uint32(ds)))
	hf = nI + aU
	*(*int32)(unsafe.Add(a, uint32(ds))) = hf
	hg = hf
	goto dU
cj:
	nQ = Fn12700(m, bT)
	a = m.M
	aW = nQ
	goto I
cl:
	aX = Fn3047(m, bT, aW)
	a = m.M
	if aX == 0 {
		bU = ho
		goto L
	}
	dv = Fn3067(m, l0, aX, d, -1, k)
	a = m.M
	hp = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < hp {
		bU = dv
		goto L
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = hq
	if hq != 0 {
		bU = dv
		goto L
	}
	Fn2144(m, aX)
	a = m.M
	bU = dv
L:
	hr = bU
	goto cm
ch:
	aY = *(*int32)(unsafe.Add(a, uint32(v+8)))
	nT = base.B2i32(c < aY)
	if base.B2i32(c != -1)&nT != 0 {
		goto aA
	}
	if aY < d {
		goto aA
	}
	nU = Fn3003(m, l0, v)
	a = m.M
	hL = nU
dW:
	hM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hM {
		goto aB
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hN
	if hN != 0 {
		goto aB
	}
	Fn2144(m, v)
	a = m.M
aB:
	hO = -1
	if hL != hO {
		l = e
		goto c
	}
	h = hO
	goto b
aA:
	if c < aY {
		goto dX
	}
	ht = aY
dY:
	if c == -1 {
		goto dZ
	}
	J = ht
d0:
	hu = *(*int32)(unsafe.Add(a, uint32(v+16)))
	if hu&64 != 0 {
		hz = 127
		goto d1
	}
	hv = 2
	hw = int32(uint32(hu)>>(uint(hv)%32)) & 7
	if hw == hv {
		goto d2
	}
	hx = 1114111
d3:
	if hw == 1 {
		goto d4
	}
	hy = hx
d5:
	hz = hy
d1:
	if d < J {
		goto d6
	}
	aZ = d
d7:
	dw = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(dw) < uint32(hz) {
		goto d8
	}
	hA = dw
d9:
	if aZ == 0 {
		goto M
	}
	nV = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	nW = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if nV-nW < aZ {
		hB = hA
		goto aC
	}
M:
	a0 = d - J
	bV = 0
	nY = base.B2i32(bV < a0)
	if bV < a0 {
		goto ea
	}
	a1 = bV
eb:
	hD = k & 1
	if hD != 0 {
		goto ec
	}
	if bV < a0 {
		goto ed
	}
ec:
	nZ = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	hG = nZ
ee:
	a2 = 0
	n4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	n5 = Fn3043(m, n4, hG, v, a2, J, a2)
	a = m.M
	hH = l0 + 20
	n6 = *(*int32)(unsafe.Add(a, uint32(hH)))
	hI = n6 + J
	*(*int32)(unsafe.Add(a, uint32(hH))) = hI
	if hD == a2 {
		aj = a2
		goto s
	}
	if a0 < 1 {
		aj = a2
		goto s
	}
	hJ = -1
	n7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	n8 = Fn3069(m, n7, hI, a1, 32)
	a = m.M
	if n8 == hJ {
		aj = hJ
		goto s
	}
	hK = l0 + 20
	n9 = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = n9 + a1
	aj = 0
s:
	hL = aj
	goto dW
dX:
	ht = c
	goto dY
dZ:
	J = aY
	goto d0
d2:
	hx = 65535
	goto d3
d4:
	hy = 255
	goto d5
d6:
	aZ = J
	goto d7
aC:
	hC = -1
	nX = Fn2996(m, l0, aZ, hB)
	a = m.M
	if nX == hC {
		aj = hC
		goto s
	}
	goto M
ef:
	if aZ == 0 {
		goto M
	}
	hB = dx
	goto aC
d8:
	dx = Fn3059(m, v, 0, J)
	a = m.M
	if uint32(dw) < uint32(dx) {
		goto ef
	}
	hA = dx
	goto d9
ea:
	a1 = a0
	goto eb
ed:
	hE = -1
	n0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	dy = l0 + 20
	n1 = *(*int32)(unsafe.Add(a, uint32(dy)))
	n2 = Fn3069(m, n0, n1, a1, 32)
	a = m.M
	if n2 == hE {
		aj = hE
		goto s
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(dy)))
	hF = n3 + a1
	*(*int32)(unsafe.Add(a, uint32(dy))) = hF
	hG = hF
	goto ee
cg:
	a3 = *(*int32)(unsafe.Add(a, uint32(w+8)))
	ob = base.B2i32(c < a3)
	if base.B2i32(c != -1)&ob != 0 {
		goto aD
	}
	if a3 < d {
		goto aD
	}
	oc = Fn3003(m, l0, w)
	a = m.M
	h8 = oc
eg:
	h9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < h9 {
		goto aE
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ia
	if ia != 0 {
		goto aE
	}
	Fn2144(m, w)
	a = m.M
aE:
	ib = -1
	if h8 != ib {
		l = e
		goto c
	}
	h = ib
	goto b
aD:
	if c < a3 {
		goto eh
	}
	hQ = a3
ei:
	if c == -1 {
		goto ej
	}
	K = hQ
ek:
	hR = *(*int32)(unsafe.Add(a, uint32(w+16)))
	if hR&64 != 0 {
		hW = 127
		goto el
	}
	hS = 2
	hT = int32(uint32(hR)>>(uint(hS)%32)) & 7
	if hT == hS {
		goto em
	}
	hU = 1114111
en:
	if hT == 1 {
		goto eo
	}
	hV = hU
ep:
	hW = hV
el:
	if d < K {
		goto eq
	}
	a4 = d
er:
	dz = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(dz) < uint32(hW) {
		goto es
	}
	hX = dz
et:
	if a4 == 0 {
		goto N
	}
	od = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	oe = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if od-oe < a4 {
		hY = hX
		goto aF
	}
N:
	a5 = d - K
	bW = 0
	og = base.B2i32(bW < a5)
	if bW < a5 {
		goto eu
	}
	a6 = bW
ev:
	h0 = k & 1
	if h0 != 0 {
		goto ew
	}
	if bW < a5 {
		goto ex
	}
ew:
	oh = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	h3 = oh
ey:
	a7 = 0
	om = *(*int32)(unsafe.Add(a, uint32(l0)))
	on = Fn3043(m, om, h3, w, a7, K, a7)
	a = m.M
	h4 = l0 + 20
	oo = *(*int32)(unsafe.Add(a, uint32(h4)))
	h5 = oo + K
	*(*int32)(unsafe.Add(a, uint32(h4))) = h5
	if h0 == a7 {
		ak = a7
		goto t
	}
	if a5 < 1 {
		ak = a7
		goto t
	}
	h6 = -1
	op = *(*int32)(unsafe.Add(a, uint32(l0)))
	oq = Fn3069(m, op, h5, a6, 32)
	a = m.M
	if oq == h6 {
		ak = h6
		goto t
	}
	h7 = l0 + 20
	or = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = or + a6
	ak = 0
t:
	h8 = ak
	goto eg
eh:
	hQ = c
	goto ei
ej:
	K = a3
	goto ek
em:
	hU = 65535
	goto en
eo:
	hV = 255
	goto ep
eq:
	a4 = K
	goto er
aF:
	hZ = -1
	of = Fn2996(m, l0, a4, hY)
	a = m.M
	if of == hZ {
		ak = hZ
		goto t
	}
	goto N
ez:
	if a4 == 0 {
		goto N
	}
	hY = dA
	goto aF
es:
	dA = Fn3059(m, w, 0, K)
	a = m.M
	if uint32(dz) < uint32(dA) {
		goto ez
	}
	hX = dA
	goto et
eu:
	a6 = a5
	goto ev
ex:
	h1 = -1
	oi = *(*int32)(unsafe.Add(a, uint32(l0)))
	dB = l0 + 20
	oj = *(*int32)(unsafe.Add(a, uint32(dB)))
	ok = Fn3069(m, oi, oj, a6, 32)
	a = m.M
	if ok == h1 {
		ak = h1
		goto t
	}
	ol = *(*int32)(unsafe.Add(a, uint32(dB)))
	h2 = ol + a6
	*(*int32)(unsafe.Add(a, uint32(dB))) = h2
	h3 = h2
	goto ey
cf:
	a9 = *(*int32)(unsafe.Add(a, uint32(q+8)))
	ov = base.B2i32(c < a9)
	if base.B2i32(c != -1)&ov != 0 {
		goto aG
	}
	if a9 < d {
		goto aG
	}
	ow = Fn3003(m, l0, q)
	a = m.M
	iA = ow
eA:
	iB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < iB {
		goto aH
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = iC
	if iC != 0 {
		goto aH
	}
	Fn2144(m, q)
	a = m.M
aH:
	iD = -1
	if iA != iD {
		l = e
		goto c
	}
	h = iD
	goto b
n:
	q = a8
	goto ce
cd:
	al = Fn3103(m, L, 16936819)
	a = m.M
	id = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < id {
		goto aI
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ie
	if ie != 0 {
		goto aI
	}
	Fn2144(m, L)
	a = m.M
aI:
	if al == 0 {
		a8 = dC
		goto n
	}
	ou = *(*int32)(unsafe.Add(a, uint32(al+8)))
	dD = Fn3082(m, al+16, ou, 0)
	a = m.M
	ig = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ig {
		a8 = dD
		goto n
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ih
	if ih != 0 {
		a8 = dD
		goto n
	}
	Fn2144(m, al)
	a = m.M
	a8 = dD
	goto n
aG:
	if c < a9 {
		goto eB
	}
	ii = a9
eC:
	if c == -1 {
		goto eD
	}
	N = ii
eE:
	ij = *(*int32)(unsafe.Add(a, uint32(q+16)))
	if ij&64 != 0 {
		io = 127
		goto eF
	}
	ik = 2
	il = int32(uint32(ij)>>(uint(ik)%32)) & 7
	if il == ik {
		goto eG
	}
	im = 1114111
eH:
	if il == 1 {
		goto eI
	}
	in = im
eJ:
	io = in
eF:
	if d < N {
		goto eK
	}
	ba = d
eL:
	dE = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(dE) < uint32(io) {
		goto eM
	}
	ip = dE
eN:
	if ba == 0 {
		goto O
	}
	ox = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	oy = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if ox-oy < ba {
		iq = ip
		goto aJ
	}
O:
	bb = d - N
	bX = 0
	oA = base.B2i32(bX < bb)
	if bX < bb {
		goto eO
	}
	bc = bX
eP:
	is = k & 1
	if is != 0 {
		goto eQ
	}
	if bX < bb {
		goto eR
	}
eQ:
	oB = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	iv = oB
eS:
	bd = 0
	oG = *(*int32)(unsafe.Add(a, uint32(l0)))
	oH = Fn3043(m, oG, iv, q, bd, N, bd)
	a = m.M
	iw = l0 + 20
	oI = *(*int32)(unsafe.Add(a, uint32(iw)))
	ix = oI + N
	*(*int32)(unsafe.Add(a, uint32(iw))) = ix
	if is == bd {
		am = bd
		goto u
	}
	if bb < 1 {
		am = bd
		goto u
	}
	iy = -1
	oJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	oK = Fn3069(m, oJ, ix, bc, 32)
	a = m.M
	if oK == iy {
		am = iy
		goto u
	}
	iz = l0 + 20
	oL = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = oL + bc
	am = 0
u:
	iA = am
	goto eA
eB:
	ii = c
	goto eC
eD:
	N = a9
	goto eE
eG:
	im = 65535
	goto eH
eI:
	in = 255
	goto eJ
eK:
	ba = N
	goto eL
aJ:
	ir = -1
	oz = Fn2996(m, l0, ba, iq)
	a = m.M
	if oz == ir {
		am = ir
		goto u
	}
	goto O
eT:
	if ba == 0 {
		goto O
	}
	iq = dF
	goto aJ
eM:
	dF = Fn3059(m, q, 0, N)
	a = m.M
	if uint32(dE) < uint32(dF) {
		goto eT
	}
	ip = dF
	goto eN
eO:
	bc = bb
	goto eP
eR:
	it = -1
	oC = *(*int32)(unsafe.Add(a, uint32(l0)))
	dG = l0 + 20
	oD = *(*int32)(unsafe.Add(a, uint32(dG)))
	oE = Fn3069(m, oC, oD, bc, 32)
	a = m.M
	if oE == it {
		am = it
		goto u
	}
	oF = *(*int32)(unsafe.Add(a, uint32(dG)))
	iu = oF + bc
	*(*int32)(unsafe.Add(a, uint32(dG))) = iu
	iv = iu
	goto eS
b9:
	oW = Fn2620(m, r, 46)
	a = m.M
	s = oW
	goto cb
ca:
	n = *(*int32)(unsafe.Add(a, uint32(r+440)))
	iH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < iH {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = iH + 1
eU:
	x = Fn2621(m, r)
	a = m.M
	if x != 0 {
		goto eV
	}
	dH = 0
	iI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < iI {
		ao = dH
		goto m
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = iJ
	if iJ == 0 {
		iP = dH
		goto aK
	}
	ao = dH
	goto m
aK:
	Fn2144(m, n)
	a = m.M
	ao = iP
	goto m
eV:
	oR = *(*int32)(unsafe.Add(a, uint32(x+4)))
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(oR+87))))
	if oS&16 == 0 {
		goto P
	}
	oT = Fn3166(m, x, 20285136)
	a = m.M
	if oT != 0 {
		goto P
	}
	oU = Fn3166(m, x, 20279776)
	a = m.M
	if oU != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = 58
	*(*int32)(unsafe.Add(a, uint32(an))) = x
	oV = Fn3070(m, 16970217, an)
	a = m.M
	be = oV
aL:
	iL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < iL {
		goto aM
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = iM
	if iM != 0 {
		goto aM
	}
	Fn2144(m, x)
	a = m.M
aM:
	iN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < iN {
		ao = be
		goto m
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = iO
	if iO != 0 {
		ao = be
		goto m
	}
	iP = be
	goto aK
P:
	iK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < iK {
		be = n
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = iK + 1
	be = n
	goto aL
cc:
	bf = *(*int32)(unsafe.Add(a, uint32(s+8)))
	oX = base.B2i32(c < bf)
	if base.B2i32(c != -1)&oX != 0 {
		goto aN
	}
	if bf < d {
		goto aN
	}
	oY = Fn3003(m, l0, s)
	a = m.M
	ja = oY
eW:
	jb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < jb {
		goto aO
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = jc
	if jc != 0 {
		goto aO
	}
	Fn2144(m, s)
	a = m.M
aO:
	jd = -1
	if ja != jd {
		l = e
		goto c
	}
	h = jd
	goto b
aN:
	if c < bf {
		goto eX
	}
	iS = bf
eY:
	if c == -1 {
		goto eZ
	}
	O = iS
e0:
	iT = *(*int32)(unsafe.Add(a, uint32(s+16)))
	if iT&64 != 0 {
		iY = 127
		goto e1
	}
	iU = 2
	iV = int32(uint32(iT)>>(uint(iU)%32)) & 7
	if iV == iU {
		goto e2
	}
	iW = 1114111
e3:
	if iV == 1 {
		goto e4
	}
	iX = iW
e5:
	iY = iX
e1:
	if d < O {
		goto e6
	}
	bg = d
e7:
	dI = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(dI) < uint32(iY) {
		goto e8
	}
	iZ = dI
e9:
	if bg == 0 {
		goto Q
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	o0 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if oZ-o0 < bg {
		i0 = iZ
		goto aP
	}
Q:
	bh = d - O
	bY = 0
	o2 = base.B2i32(bY < bh)
	if bY < bh {
		goto fa
	}
	bi = bY
fb:
	i2 = k & 1
	if i2 != 0 {
		goto fc
	}
	if bY < bh {
		goto fd
	}
fc:
	o3 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	i5 = o3
fe:
	bj = 0
	o8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	o9 = Fn3043(m, o8, i5, s, bj, O, bj)
	a = m.M
	i6 = l0 + 20
	pa = *(*int32)(unsafe.Add(a, uint32(i6)))
	i7 = pa + O
	*(*int32)(unsafe.Add(a, uint32(i6))) = i7
	if i2 == bj {
		ap = bj
		goto v
	}
	if bh < 1 {
		ap = bj
		goto v
	}
	i8 = -1
	pb = *(*int32)(unsafe.Add(a, uint32(l0)))
	pc = Fn3069(m, pb, i7, bi, 32)
	a = m.M
	if pc == i8 {
		ap = i8
		goto v
	}
	i9 = l0 + 20
	pd = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = pd + bi
	ap = 0
v:
	ja = ap
	goto eW
eX:
	iS = c
	goto eY
eZ:
	O = bf
	goto e0
e2:
	iW = 65535
	goto e3
e4:
	iX = 255
	goto e5
e6:
	bg = O
	goto e7
aP:
	i1 = -1
	o1 = Fn2996(m, l0, bg, i0)
	a = m.M
	if o1 == i1 {
		ap = i1
		goto v
	}
	goto Q
ff:
	if bg == 0 {
		goto Q
	}
	i0 = dJ
	goto aP
e8:
	dJ = Fn3059(m, s, 0, O)
	a = m.M
	if uint32(dI) < uint32(dJ) {
		goto ff
	}
	iZ = dJ
	goto e9
fa:
	bi = bh
	goto fb
fd:
	i3 = -1
	o4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	dK = l0 + 20
	o5 = *(*int32)(unsafe.Add(a, uint32(dK)))
	o6 = Fn3069(m, o4, o5, bi, 32)
	a = m.M
	if o6 == i3 {
		ap = i3
		goto v
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(dK)))
	i4 = o7 + bi
	*(*int32)(unsafe.Add(a, uint32(dK))) = i4
	i5 = i4
	goto fe
b7:
	if k&8 == 0 {
		goto fg
	}
	ph = m.G0
	ar = ph - 16
	m.G0 = ar
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(aq+85))))
	if pi&2 != 0 {
		goto fh
	}
	pj = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	pk = Fn3052(m, pj)
	a = m.M
	as = pk
w:
	m.G0 = ar + 16
	t = as
fi:
	if t != 0 {
		goto fj
	}
	h = -1
	goto b
fg:
	pq = Fn2620(m, aq, 46)
	a = m.M
	t = pq
	goto fi
fh:
	o = *(*int32)(unsafe.Add(a, uint32(aq+440)))
	jg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jg {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = jg + 1
fk:
	y = Fn2621(m, aq)
	a = m.M
	if y != 0 {
		goto fl
	}
	dL = 0
	jh = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jh {
		as = dL
		goto w
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ji
	if ji == 0 {
		jo = dL
		goto aQ
	}
	as = dL
	goto w
aQ:
	Fn2144(m, o)
	a = m.M
	as = jo
	goto w
fl:
	pl = *(*int32)(unsafe.Add(a, uint32(y+4)))
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(pl+87))))
	if pm&16 == 0 {
		goto R
	}
	pn = Fn3166(m, y, 20285136)
	a = m.M
	if pn != 0 {
		goto R
	}
	po = Fn3166(m, y, 20279776)
	a = m.M
	if po != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = 58
	*(*int32)(unsafe.Add(a, uint32(ar))) = y
	pp = Fn3070(m, 16970217, ar)
	a = m.M
	bk = pp
aR:
	jk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < jk {
		goto aS
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = jl
	if jl != 0 {
		goto aS
	}
	Fn2144(m, y)
	a = m.M
aS:
	jm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jm {
		as = bk
		goto w
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jn
	if jn != 0 {
		as = bk
		goto w
	}
	jo = bk
	goto aQ
R:
	jj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jj {
		bk = o
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = jj + 1
	bk = o
	goto aR
fj:
	bl = *(*int32)(unsafe.Add(a, uint32(t+8)))
	pr = base.B2i32(c < bl)
	if base.B2i32(c != -1)&pr != 0 {
		goto aT
	}
	if bl < d {
		goto aT
	}
	ps = Fn3003(m, l0, t)
	a = m.M
	jH = ps
fm:
	jI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < jI {
		goto aU
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = jJ
	if jJ != 0 {
		goto aU
	}
	Fn2144(m, t)
	a = m.M
aU:
	jK = -1
	if jH != jK {
		l = e
		goto c
	}
	h = jK
	goto b
aT:
	if c < bl {
		goto fn
	}
	jp = bl
fo:
	if c == -1 {
		goto fp
	}
	P = jp
fq:
	jq = *(*int32)(unsafe.Add(a, uint32(t+16)))
	if jq&64 != 0 {
		jv = 127
		goto fr
	}
	jr = 2
	js = int32(uint32(jq)>>(uint(jr)%32)) & 7
	if js == jr {
		goto fs
	}
	jt = 1114111
ft:
	if js == 1 {
		goto fu
	}
	ju = jt
fv:
	jv = ju
fr:
	if d < P {
		goto fw
	}
	bm = d
fx:
	dM = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(dM) < uint32(jv) {
		goto fy
	}
	jw = dM
fz:
	if bm == 0 {
		goto S
	}
	pt = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	pu = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if pt-pu < bm {
		jx = jw
		goto aV
	}
S:
	bn = d - P
	bZ = 0
	pw = base.B2i32(bZ < bn)
	if bZ < bn {
		goto fA
	}
	bo = bZ
fB:
	jz = k & 1
	if jz != 0 {
		goto fC
	}
	if bZ < bn {
		goto fD
	}
fC:
	px = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	jC = px
fE:
	bp = 0
	pC = *(*int32)(unsafe.Add(a, uint32(l0)))
	pD = Fn3043(m, pC, jC, t, bp, P, bp)
	a = m.M
	jD = l0 + 20
	pE = *(*int32)(unsafe.Add(a, uint32(jD)))
	jE = pE + P
	*(*int32)(unsafe.Add(a, uint32(jD))) = jE
	if jz == bp {
		at = bp
		goto x
	}
	if bn < 1 {
		at = bp
		goto x
	}
	jF = -1
	pF = *(*int32)(unsafe.Add(a, uint32(l0)))
	pG = Fn3069(m, pF, jE, bo, 32)
	a = m.M
	if pG == jF {
		at = jF
		goto x
	}
	jG = l0 + 20
	pH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = pH + bo
	at = 0
x:
	jH = at
	goto fm
fn:
	jp = c
	goto fo
fp:
	P = bl
	goto fq
fs:
	jt = 65535
	goto ft
fu:
	ju = 255
	goto fv
fw:
	bm = P
	goto fx
aV:
	jy = -1
	pv = Fn2996(m, l0, bm, jx)
	a = m.M
	if pv == jy {
		at = jy
		goto x
	}
	goto S
fF:
	if bm == 0 {
		goto S
	}
	jx = dN
	goto aV
fy:
	dN = Fn3059(m, t, 0, P)
	a = m.M
	if uint32(dM) < uint32(dN) {
		goto fF
	}
	jw = dN
	goto fz
fA:
	bo = bn
	goto fB
fD:
	jA = -1
	py = *(*int32)(unsafe.Add(a, uint32(l0)))
	dO = l0 + 20
	pz = *(*int32)(unsafe.Add(a, uint32(dO)))
	pA = Fn3069(m, py, pz, bo, 32)
	a = m.M
	if pA == jA {
		at = jA
		goto x
	}
	pB = *(*int32)(unsafe.Add(a, uint32(dO)))
	jB = pB + bo
	*(*int32)(unsafe.Add(a, uint32(dO))) = jB
	jC = jB
	goto fE
b2:
	pJ = Fn12700(m, b0)
	a = m.M
	bq = pJ
	goto H
b4:
	br = Fn3047(m, b0, bq)
	a = m.M
	if br == 0 {
		b1 = jQ
		goto T
	}
	dR = Fn3067(m, l0, br, d, -1, k)
	a = m.M
	jR = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < jR {
		b1 = dR
		goto T
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = jS
	if jS != 0 {
		b1 = dR
		goto T
	}
	Fn2144(m, br)
	a = m.M
	b1 = dR
T:
	jT = b1
	goto b5
y:
	j4 = bs - i
	goto bB
l:
	jV = au + -5
	jW = au + -4
fG:
	jX = 4
	jY = jV + jX
	dT = jW + jX
	jZ = *(*int32)(unsafe.Add(a, uint32(dT)))
	j0 = -2139062144
	if (16843008-jZ|jZ)&j0 == j0 {
		jV = jY
		jW = dT
		goto fG
	}
	j1 = jY
	dU = dT
fH:
	j2 = 1
	j3 = j1 + j2
	pP = int32(*(*uint8)(unsafe.Add(a, uint32(dU))))
	if pP != 0 {
		j1 = j3
		dU = dU + j2
		goto fH
	}
	bs = j3
	goto y
bA:
	b2 = i + 1
	if b2&3 == 0 {
		au = b2
		goto l
	}
	pM = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	if pM == 0 {
		bs = b2
		goto y
	}
	b3 = i + 2
	if b3&3 == 0 {
		au = b3
		goto l
	}
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if pN == 0 {
		bs = b3
		goto y
	}
	jU = 3
	b4 = i + jU
	if b4&jU == 0 {
		au = b4
		goto l
	}
	pO = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if pO == 0 {
		bs = b4
		goto y
	}
	dS = i + 4
	if dS&3 != 0 {
		bs = dS
		goto y
	}
	au = dS
	goto l
bz:
	pV = *(*int32)(unsafe.Add(a, uint32(b)+520))
	j8 = (pV + 7) & -8
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = j8 + 8
	bC = *(*int64)(unsafe.Add(a, uint32(j8)))
	switch j7 {
	case 0:
		goto fI
	default:
	case 23:
		goto fJ
	case 29:
		goto fK
	case 32:
		goto fL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bC
	kh = b + 192
	p4 = m.G0
	ki = 16
	d0 = p4 - ki
	m.G0 = d0
	*(*int32)(unsafe.Add(a, uint32(d0)+12)) = kh
	p5 = Fn12663(m, b+528, 16945442, kh)
	a = m.M
	m.G0 = d0 + ki
	g = p5
	f = Q
	goto a
fI:
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bC
	kf = b + 256
	p2 = m.G0
	kg = 16
	dZ = p2 - kg
	m.G0 = dZ
	*(*int32)(unsafe.Add(a, uint32(dZ)+12)) = kf
	p3 = Fn12663(m, b+528, 16968927, kf)
	a = m.M
	m.G0 = dZ + kg
	g = p3
	f = Q
	goto a
fL:
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bC
	kd = b + 240
	p0 = m.G0
	ke = 16
	dY = p0 - ke
	m.G0 = dY
	*(*int32)(unsafe.Add(a, uint32(dY)+12)) = kd
	p1 = Fn12663(m, b+528, 16785006, kd)
	a = m.M
	m.G0 = dY + ke
	g = p1
	f = Q
	goto a
fK:
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bC
	kb = b + 224
	pY = m.G0
	kc = 16
	dX = pY - kc
	m.G0 = dX
	*(*int32)(unsafe.Add(a, uint32(dX)+12)) = kb
	pZ = Fn12663(m, b+528, 16786952, kb)
	a = m.M
	m.G0 = dX + kc
	g = pZ
	f = Q
	goto a
fJ:
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bC
	j9 = b + 208
	pW = m.G0
	ka = 16
	dW = pW - ka
	m.G0 = dW
	*(*int32)(unsafe.Add(a, uint32(dW)+12)) = j9
	pX = Fn12663(m, b+528, 16876097, j9)
	a = m.M
	m.G0 = dW + ka
	g = pX
	f = Q
	goto a
be:
	d1 = c
	goto bf
bg:
	av = d
	goto bh
ab:
	p9 = Fn2996(m, l0, av, 127)
	a = m.M
	if p9 == -1 {
		goto e
	}
	goto E
bi:
	if av == 0 {
		goto E
	}
	goto ab
bj:
	d2 = kl
	goto bk
bl:
	R = bt
	goto bm
bn:
	if ko != 20225472 {
		goto U
	}
	qc = *(*int32)(unsafe.Add(a, uint32(S)))
	if qc != 1 {
		goto U
	}
	qd = *(*int32)(unsafe.Add(a, uint32(S+12)))
	if qd != -1 {
		goto U
	}
	bv = *(*int32)(unsafe.Add(a, uint32(S+16)))
	if bv&3 == 0 {
		goto fM
	}
U:
	qe = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, qe, 16950517)
	a = m.M
	T = -1
	goto f
fM:
	if !(-1 < bu) {
		qf = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, qf, 16929449)
		a = m.M
		T = -1
		goto f
	}
	kp = bv & 64
	if kp != 0 {
		ku = 127
		goto fN
	}
	kq = 2
	kr = int32(uint32(bv)>>(uint(kq)%32)) & 7
	if kr == kq {
		goto fO
	}
	ks = 1114111
fP:
	if kr == 1 {
		goto fQ
	}
	kt = ks
fR:
	ku = kt
fN:
	if uint32(b8) <= uint32(ku) {
		goto fS
	}
	qg = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, qg, 16866981)
	a = m.M
	T = -1
	goto f
fO:
	ks = 65535
	goto fP
fQ:
	kt = 255
	goto fR
fS:
	qh = *(*int32)(unsafe.Add(a, uint32(S+8)))
	kv = qh - bu
	if kv < R {
		goto fT
	}
	z = R
fU:
	if !(1 <= z) {
		T = 0
		goto f
	}
	if bv&32 == 0 {
		goto fV
	}
	if kp != 0 {
		goto fW
	}
	kw = 28
fX:
	b9 = S + kw
fY:
	switch int32(uint32(bv)>>2)&7 + -1 {
	default:
	case 1:
		goto fZ
	case 2:
		goto f0
	case 3:
		goto f1
	}
	if z == 0 {
		goto z
	}
	base.MemoryFill(m, b9+bu, b8, z)
	T = z
	goto f
fT:
	z = kv
	goto fU
fV:
	qi = *(*int32)(unsafe.Add(a, uint32(S+28)))
	b9 = qi
	goto fY
fW:
	kw = 20
	goto fX
f0:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	T = z
	goto f
f1:
	kA = 2
	d5 = b9 + bu<<(uint(kA)%32)
	kB = d5 + z<<(uint(kA)%32)
	if uint32(kB) <= uint32(d5) {
		goto z
	}
	d6 = d5
f2:
	*(*int32)(unsafe.Add(a, uint32(d6))) = b8
	kC = d6 + 4
	if uint32(kC) < uint32(kB) {
		d6 = kC
		goto f2
	}
	goto z
fZ:
	kx = 1
	d3 = b9 + bu<<(uint(kx)%32)
	ky = d3 + z<<(uint(kx)%32)
	if uint32(ky) <= uint32(d3) {
		goto z
	}
	d4 = d3
f3:
	*(*uint16)(unsafe.Add(a, uint32(d4))) = uint16(b8)
	kz = d4 + 2
	if uint32(kz) < uint32(ky) {
		d4 = kz
		goto f3
	}
	goto z
ad:
	d7 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	qo = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch qo + -1 {
	case 0:
		goto f4
	case 1:
		goto f5
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d7+aw<<2))) = bw
	d8 = aw
aW:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = d8 + 1
	kE = 0
	goto br
bq:
	qn = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aw = qn
	goto ad
f5:
	*(*uint16)(unsafe.Add(a, uint32(d7+aw<<1))) = uint16(bw)
	d8 = aw
	goto aW
f4:
	*(*uint8)(unsafe.Add(a, uint32(d7+aw))) = uint8(bw)
	qp = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	d8 = qp
	goto aW
bt:
	ca = d9
	goto bu
bv:
	if kG != 20225472 {
		goto V
	}
	qr = *(*int32)(unsafe.Add(a, uint32(U)))
	if qr != 1 {
		goto V
	}
	qs = *(*int32)(unsafe.Add(a, uint32(U+12)))
	if qs != -1 {
		goto V
	}
	by = *(*int32)(unsafe.Add(a, uint32(U+16)))
	if by&3 == 0 {
		goto f6
	}
V:
	qt = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, qt, 16950517)
	a = m.M
	V = -1
	goto g
f6:
	if !(-1 < bx) {
		qu = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, qu, 16929449)
		a = m.M
		V = -1
		goto g
	}
	kH = by & 64
	if kH != 0 {
		kM = 127
		goto f7
	}
	kI = 2
	kJ = int32(uint32(by)>>(uint(kI)%32)) & 7
	if kJ == kI {
		goto f8
	}
	kK = 1114111
f9:
	if kJ == 1 {
		goto ga
	}
	kL = kK
gb:
	kM = kL
f7:
	if uint32(cb) <= uint32(kM) {
		goto gc
	}
	qv = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, qv, 16866981)
	a = m.M
	V = -1
	goto g
f8:
	kK = 65535
	goto f9
ga:
	kL = 255
	goto gb
gc:
	qw = *(*int32)(unsafe.Add(a, uint32(U+8)))
	kN = qw - bx
	if kN < ca {
		goto gd
	}
	A = ca
ge:
	if !(1 <= A) {
		V = 0
		goto g
	}
	if by&32 == 0 {
		goto gf
	}
	if kH != 0 {
		goto gg
	}
	kO = 28
gh:
	cc = U + kO
gi:
	switch int32(uint32(by)>>2)&7 + -1 {
	default:
	case 1:
		goto gj
	case 2:
		goto gk
	case 3:
		goto gl
	}
	if A == 0 {
		goto A
	}
	base.MemoryFill(m, cc+bx, cb, A)
	V = A
	goto g
gd:
	A = kN
	goto ge
gf:
	qx = *(*int32)(unsafe.Add(a, uint32(U+28)))
	cc = qx
	goto gi
gg:
	kO = 20
	goto gh
gk:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	V = A
	goto g
gl:
	kS = 2
	ec = cc + bx<<(uint(kS)%32)
	kT = ec + A<<(uint(kS)%32)
	if uint32(kT) <= uint32(ec) {
		goto A
	}
	ed = ec
gm:
	*(*int32)(unsafe.Add(a, uint32(ed))) = cb
	kU = ed + 4
	if uint32(kU) < uint32(kT) {
		ed = kU
		goto gm
	}
	goto A
gj:
	kP = 1
	ea = cc + bx<<(uint(kP)%32)
	kQ = ea + A<<(uint(kP)%32)
	if uint32(kQ) <= uint32(ea) {
		goto A
	}
	eb = ea
gn:
	*(*uint16)(unsafe.Add(a, uint32(eb))) = uint16(cb)
	kR = eb + 2
	if uint32(kR) < uint32(kQ) {
		eb = kR
		goto gn
	}
	goto A
bw:
	if kV != 20225472 {
		goto W
	}
	qB = *(*int32)(unsafe.Add(a, uint32(W)))
	if qB != 1 {
		goto W
	}
	qC = *(*int32)(unsafe.Add(a, uint32(W+12)))
	if qC != -1 {
		goto W
	}
	bA = *(*int32)(unsafe.Add(a, uint32(W+16)))
	if bA&3 == 0 {
		goto gp
	}
W:
	qD = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, qD, 16950517)
	a = m.M
	X = -1
	goto h
gp:
	if !(-1 < bz) {
		qE = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, qE, 16929449)
		a = m.M
		X = -1
		goto h
	}
	kW = bA & 64
	if kW != 0 {
		k1 = 127
		goto gq
	}
	kX = 2
	kY = int32(uint32(bA)>>(uint(kX)%32)) & 7
	if kY == kX {
		goto gr
	}
	kZ = 1114111
gs:
	if kY == 1 {
		goto gt
	}
	k0 = kZ
gu:
	k1 = k0
gq:
	if uint32(cd) <= uint32(k1) {
		goto gv
	}
	qF = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, qF, 16866981)
	a = m.M
	X = -1
	goto h
gr:
	kZ = 65535
	goto gs
gt:
	k0 = 255
	goto gu
gv:
	qG = *(*int32)(unsafe.Add(a, uint32(W+8)))
	k2 = qG - bz
	if k2 < R {
		goto gw
	}
	B = R
gx:
	if !(1 <= B) {
		X = 0
		goto h
	}
	if bA&32 == 0 {
		goto gy
	}
	if kW != 0 {
		goto gz
	}
	k3 = 28
gA:
	ce = W + k3
gB:
	switch int32(uint32(bA)>>2)&7 + -1 {
	default:
	case 1:
		goto gC
	case 2:
		goto gD
	case 3:
		goto gE
	}
	if B == 0 {
		goto i
	}
	base.MemoryFill(m, ce+bz, cd, B)
	X = B
	goto h
gw:
	B = k2
	goto gx
gy:
	qH = *(*int32)(unsafe.Add(a, uint32(W+28)))
	ce = qH
	goto gB
gz:
	k3 = 20
	goto gA
gD:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	X = B
	goto h
gE:
	k7 = 2
	eg = ce + bz<<(uint(k7)%32)
	k8 = eg + B<<(uint(k7)%32)
	if uint32(k8) <= uint32(eg) {
		goto i
	}
	eh = eg
gF:
	*(*int32)(unsafe.Add(a, uint32(eh))) = cd
	k9 = eh + 4
	if uint32(k9) < uint32(k8) {
		eh = k9
		goto gF
	}
	goto i
gC:
	k4 = 1
	ee = ce + bz<<(uint(k4)%32)
	k5 = ee + B<<(uint(k4)%32)
	if uint32(k5) <= uint32(ee) {
		goto i
	}
	ef = ee
gG:
	*(*uint16)(unsafe.Add(a, uint32(ef))) = uint16(cd)
	k6 = ef + 2
	if uint32(k6) < uint32(k5) {
		ef = k6
		goto gG
	}
	goto i
	goto i
}
func Fn3610(m *base.Module, l0 int32) int32 {
	a := m.M
	var dM, c, I, bC, dN, bD, b, q, v, dO, dP, dQ, w, dR, bE, bF int32
	var dS, dT, dU, bG, dV, dW, dX, d, bH, dY, h, s, bI, dZ, J, bJ int32
	var d0, d1, d2, d3, d4, U, d5, d6, bK, d7, d8, V, d9, ea, eb, ec int32
	var W, j, X, bL, ed, bM, ee, bN, ef, Y, Z, aa, bO, eg, bP, eh int32
	var bQ, ei, ab, ac, ad, bR, ej, bS, ek, bT, el, ae, af, em, en, eo int32
	var ep, eq, er, K, es, ag, bU, bV, et, bW, eu, ev, bX, ew, ah, ex int32
	var ey, ez, eA, ai, k, aj, bY, eB, bZ, eC, b0, eD, ak, al, am, b1 int32
	var eE, b2, eF, b3, eG, an, ao, ap, b4, eH, b5, eI, b6, eJ, aq, ar int32
	var eK, eL, eM, eN, L, eO, as, b7, b8, eP, b9, eQ, eR, N, eS, ca int32
	var at, eT, eU, eV, cb, eW, O, eX, au, cc, cd, eY, ce, eZ, cf, e0 int32
	var P, cg, e1, e2, av, ch, ci, e3, cj, e4, e5, Q, ck, e6, e7, aw int32
	var cl, cm, e8, cn, e9, fa, fb, fc, fd, fe, co, ff, fg, fh, fi, fj int32
	var cp, fk, fl, fm, cq, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx int32
	var fy, ax, fz, x, fA, fB, fC, fD, fE, cr, fF, fG, fH, fI, fJ, fK int32
	var ay, fL, y, fM, fN, fO, fP, fQ, cs, fR, fS, fT, fU, az, fV, z int32
	var fW, fX, fY, fZ, f0, ct, f1, f2, f3, f4, aA, f5, A, f6, f7, f8 int32
	var f9, ga, cu, gb, gc, aB, gd, aC, aD, cv, cw, ge, cx, gf, gg, cy int32
	var gh, cz, cA, aE, gi, B, gj, gk, gl, gm, gn, cB, aF, gp, aG, aH int32
	var cC, cD, gq, cE, gr, gs, cF, gt, cG, cH, aI, gu, C, gv, gw, gx int32
	var gy, gz, cI, gA, gB, aJ, gC, gD, gE, gF, aK, aL, cJ, cK, gG, D int32
	var aM, gH, gI, cL, gJ, aN, gK, gL, cM, gM, gN, gO, cN, gP, cO, gQ int32
	var gR, gS, gT, aO, gU, gV, gW, gX, gY, t, gZ, aP, g0, g1, g2, g3 int32
	var cP, g4, g5, g6, aQ, aR, cQ, cR, g7, n, r, E, g8, g9, ha, F int32
	var hb, cS, cT, hc, hd, he, cU, hf, hg, hh, cV, hi, i, aS, aT, cW int32
	var hj, cX, hk, cY, hl, aU, aV, aW, cZ, hm, c0, hn, c1, ho, aX, aY int32
	var aZ, c2, hp, c3, hq, c4, hr, a0, a1, hs, ht, hu, a2, hv, hw, c5 int32
	var hx, hy, hz, c6, a3, hA, hB, a4, hC, hD, a5, hE, hF, hG, hH, hI int32
	var u, hJ, a6, hK, hL, hM, hN, c7, hO, hP, hQ, a7, a8, c8, c9, hR int32
	var da, db, hS, a9, hT, hU, dc, hV, hW, hX, dd, ba, hY, hZ, bb, h0 int32
	var h1, h2, h3, de, h4, bc, h5, o, bd, h6, h7, h8, be, df, bf, dg int32
	var dh, bg, h9, di, ia, dj, ib, bh, ic, id, ie, R, dk, ig, dl, ih int32
	var dm, ii, bi, ij, ik, il, dn, G, im, in, io, bj, ip, p, bk, iq int32
	var ir, is, bl, do, bm, dp, dq, bn, it, dr, iu, ds, iv, bo, iw, ix int32
	var iy, S, dt, iz, du, iA, dv, iB, bp, iC, iD, iE, dw, H, dx, iF int32
	var iG, iH, dy, iI, iJ, iK, iL, iM, bq, iN, iO, iP, iQ, br, l, bs int32
	var dz, iR, dA, iS, dB, iT, bt, bu, bv, dC, iU, dD, iV, dE, iW, bw int32
	var bx, by, dF, iX, dG, iY, dH, iZ, bz, bA, i0, i1, i2, i3, i4, i5 int32
	var T, i6, bB, dI, dJ, i7, dK, i8, i9, dL, ja, jb, jc, f, jd, je int32
	var jf, g, jg, jh, ji, jj, jk, jl, jm, jn, e int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dQ, dU, dX, d3, d7, eb, en, ez, eL, e2, e7, fD, fP, fZ, f9, gm
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gy, gF, gO, gX, ha, he, hh, hu, hz, hH, hX, h8, ie, il, is, iy
	_, _, _, _, _, _, _ = iE, iH, iK, iP, i1, jk, jn
	dM = m.G0
	c = dM - 400
	m.G0 = c
	I = 0
ag:
	bC = 0
	if l0 == bC {
		bD = bC
		goto ah
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l0)))
	bD = dN
ah:
	if I < bD {
		goto ai
	}
	e = 1
a:
	m.G0 = c + 400
	return e
n:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 16836282
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = 16898735
	jl = 0
	jm = *(*int32)(unsafe.Add(a, _consts[0]))
	jn = Fn4103(m, jm, 16858588, c+144)
	a = m.M
	e = jl
	goto a
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 16836282
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = 16898740
	ji = 0
	jj = *(*int32)(unsafe.Add(a, _consts[0]))
	jk = Fn4103(m, jj, 16858588, c+128)
	a = m.M
	e = ji
	goto a
ai:
	b = *(*int32)(unsafe.Add(a, uint32(l0+8+I<<2)))
	if b == 0 {
		goto ak
	}
	q = *(*int32)(unsafe.Add(a, uint32(b+32)))
	v = *(*int32)(unsafe.Add(a, uint32(b+40)))
	if q <= v {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	dO = 0
	dP = *(*int32)(unsafe.Add(a, _consts[0]))
	dQ = Fn4103(m, dP, 16946347, c)
	a = m.M
	e = dO
	goto a
o:
	goto aj
p:
	I = I + 1
	goto ag
c:
	goto p
ak:
	jg = 0
	jh = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, jh, 16788052)
	a = m.M
	e = jg
	goto a
al:
	w = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if -1 < q {
		goto q
	}
	if v == q {
		goto q
	}
	dR = *(*int32)(unsafe.Add(a, uint32(b+44)))
	bF = dR
am:
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = bF
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = v
	dS = 0
	dT = *(*int32)(unsafe.Add(a, _consts[0]))
	dU = Fn4103(m, dT, 16946279, c+384)
	a = m.M
	e = dS
	goto a
r:
	if v != q {
		goto s
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b+44)))
	if w <= bG {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bG
	dV = 0
	dW = *(*int32)(unsafe.Add(a, _consts[0]))
	dX = Fn4103(m, dW, 16930043, c+16)
	a = m.M
	e = dV
	goto a
q:
	if -1 < w {
		goto r
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b+44)))
	if w == bE {
		goto r
	}
	bF = bE
	goto am
s:
	d = 0
	bH = 16886299
	dY = m.G0
	h = dY - 112
	m.G0 = h
	s = *(*int32)(unsafe.Add(a, _consts[6]))
	bI = *(*int32)(unsafe.Add(a, uint32(s+788)))
	if uint32(bI) <= uint32(h) {
		U = d
		goto t
	}
	if uint32(h) < uint32(bI+-16384) {
		U = d
		goto t
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(s+792)))
	if uint32(h) < uint32(dZ) {
		goto an
	}
	J = s + 44
	bJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if bJ != 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = 1
	d0 = *(*int32)(unsafe.Add(a, uint32(s+784)))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = bH
	d1 = base.I32_div_s(d0-h, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = d1
	d2 = *(*int32)(unsafe.Add(a, _consts[7]))
	d3 = Fn4108(m, s, d2, 16857192, h+16)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = d4 + -1
ao:
	U = base.B2i32(bJ == 0)
t:
	m.G0 = h + 112
	if U != 0 {
		e = d
		goto a
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(b)))
	switch d8 + -1 {
	case 0:
		goto ap
	case 1:
		goto aq
	case 2:
		goto ar
	case 3:
		goto as
	case 4:
		goto at
	case 5:
		goto au
	case 6:
		goto av
	case 7:
		goto aw
	case 8:
		goto ax
	case 9:
		goto ay
	case 10:
		goto az
	case 11:
		goto aA
	case 12:
		goto aB
	case 13:
		goto aC
	case 14:
		goto aD
	case 15:
		goto aE
	case 16:
		goto aF
	case 17:
		goto aG
	case 18:
		goto aH
	case 19:
		goto aI
	case 20:
		goto aJ
	case 21:
		goto aK
	case 22:
		goto aL
	case 23:
		goto aM
	case 24:
		goto aN
	case 25, 26, 27:
		goto c
	default:
	}
	jb = 0
	jc = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, jc, 16793561)
	a = m.M
	f = jb
b:
	e = f
	goto a
an:
	d5 = *(*int32)(unsafe.Add(a, uint32(s+784)))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bH
	d6 = base.I32_div_s(d5-h, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(h))) = d6
	bK = h + 32
	d7 = Fn12657(m, bK, 80, 16857148, h)
	a = m.M
	Fn4734(m, 16893317, bK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if g != 0 {
		goto p
	}
	e = d
	goto a
u:
	je = *(*int32)(unsafe.Add(a, uint32(b+8)))
	jf = Fn3611(m, je, 1)
	a = m.M
	g = jf
	goto d
v:
	e = 0
	goto a
aO:
	jd = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, jd, 16788172)
	a = m.M
	goto v
aq:
	bq = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if bq == 0 {
		goto aP
	}
	iN = *(*int32)(unsafe.Add(a, uint32(bq)))
	if iN != 0 {
		goto aQ
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = 16784173
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = 16906418
	iO = *(*int32)(unsafe.Add(a, _consts[0]))
	iP = Fn4103(m, iO, 16858588, c+352)
	a = m.M
	e = d
	goto a
aN:
	iL = *(*int32)(unsafe.Add(a, uint32(b+4)))
	iM = Fn3611(m, iL, 1)
	a = m.M
	g = iM
	goto d
aM:
	dy = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if dy == 0 {
		goto aR
	}
	iI = *(*int32)(unsafe.Add(a, uint32(dy)))
	if iI != 0 {
		goto c
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = 16844630
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = 16895100
	iJ = *(*int32)(unsafe.Add(a, _consts[0]))
	iK = Fn4103(m, iJ, 16858588, c+336)
	a = m.M
	e = d
	goto a
aL:
	dx = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if dx == 0 {
		goto aS
	}
	iF = *(*int32)(unsafe.Add(a, uint32(dx)))
	if iF != 0 {
		goto c
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = 16844630
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = 16895319
	iG = *(*int32)(unsafe.Add(a, _consts[0]))
	iH = Fn4103(m, iG, 16858588, c+320)
	a = m.M
	e = d
	goto a
aK:
	im = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if -1 < im {
		goto aT
	}
	in = 0
	io = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, io, 16893759)
	a = m.M
	e = in
	goto a
aJ:
	bc = *(*int32)(unsafe.Add(a, uint32(b+4)))
	h5 = m.G0
	o = h5 - 48
	m.G0 = o
	if bc == 0 {
		goto aU
	}
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if bd != 0 {
		goto aV
	}
aU:
	*(*int32)(unsafe.Add(a, uint32(o))) = 16844630
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 16789292
	h6 = 0
	h7 = *(*int32)(unsafe.Add(a, _consts[0]))
	h8 = Fn4103(m, h7, 16858588, o)
	a = m.M
	G = h6
e:
	m.G0 = o + 48
	g = G
	goto d
aI:
	h2 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	h3 = Fn3611(m, h2, 1)
	a = m.M
	if h3 == 0 {
		f = d
		goto b
	}
	de = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if de == 0 {
		goto c
	}
	h4 = Fn3611(m, de, 1)
	a = m.M
	g = h4
	goto d
aH:
	a5 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if a5 == 0 {
		goto aW
	}
	hE = *(*int32)(unsafe.Add(a, uint32(a5)))
	if hE != 0 {
		goto aX
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = 16784173
	*(*int32)(unsafe.Add(a, uint32(c)+292)) = 16872527
	hF = 0
	hG = *(*int32)(unsafe.Add(a, _consts[0]))
	hH = Fn4103(m, hG, 16858588, c+288)
	a = m.M
	e = hF
	goto a
aG:
	aO = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if aO == 0 {
		goto aY
	}
	gU = *(*int32)(unsafe.Add(a, uint32(aO)))
	if gU != 0 {
		goto aZ
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = 16784173
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 16783054
	gV = 0
	gW = *(*int32)(unsafe.Add(a, _consts[0]))
	gX = Fn4103(m, gW, 16858588, c+192)
	a = m.M
	e = gV
	goto a
aF:
	cN = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if cN == 0 {
		goto a0
	}
	gP = Fn3611(m, cN, 1)
	a = m.M
	if gP == 0 {
		f = d
		goto b
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if cO == 0 {
		goto c
	}
	gQ = Fn3611(m, cO, 1)
	a = m.M
	g = gQ
	goto d
aE:
	gA = *(*int32)(unsafe.Add(a, uint32(b+4)))
	gB = Fn3611(m, gA, 1)
	a = m.M
	if gB == 0 {
		e = d
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if aJ == 0 {
		goto w
	}
	gC = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if gC == 0 {
		goto w
	}
	aK = 8
	aL = aJ
	cJ = -1
a1:
	cK = cJ + 1
	gG = *(*int32)(unsafe.Add(a, uint32(aL)))
	if gG <= cK {
		goto c
	}
	D = 0
	aM = *(*int32)(unsafe.Add(a, uint32(aL+aK)))
	gH = *(*int32)(unsafe.Add(a, uint32(aM)))
	gI = Fn3615(m, gH, D)
	a = m.M
	if gI == D {
		e = D
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	if cL == 0 {
		goto a2
	}
	gJ = Fn3611(m, cL, 1)
	a = m.M
	if gJ == 0 {
		e = D
		goto a
	}
a2:
	aN = *(*int32)(unsafe.Add(a, uint32(aM+8)))
	if aN == 0 {
		goto x
	}
	gK = *(*int32)(unsafe.Add(a, uint32(aN)))
	if gK == 0 {
		goto x
	}
	gL = Fn3610(m, aN)
	a = m.M
	if gL == 0 {
		e = D
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if cM == 0 {
		goto c
	}
	aK = aK + 4
	aL = cM
	cJ = cK
	goto a1
aD:
	aF = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if aF == 0 {
		goto n
	}
	gp = *(*int32)(unsafe.Add(a, uint32(aF)))
	if gp == 0 {
		goto n
	}
	aG = 8
	aH = aF
	cC = -1
a3:
	cD = cC + 1
	gq = *(*int32)(unsafe.Add(a, uint32(aH)))
	if gq <= cD {
		goto a4
	}
	cE = *(*int32)(unsafe.Add(a, uint32(aH+aG)))
	gr = *(*int32)(unsafe.Add(a, uint32(cE)))
	gs = Fn3611(m, gr, 1)
	a = m.M
	if gs == 0 {
		e = d
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(cE+4)))
	if cF == 0 {
		goto a5
	}
	gt = Fn3611(m, cF, 2)
	a = m.M
	if gt == 0 {
		e = d
		goto a
	}
a5:
	cG = 4
	cH = *(*int32)(unsafe.Add(a, uint32(b+cG)))
	if cH != 0 {
		aG = aG + cG
		aH = cH
		cC = cD
		goto a3
	}
a4:
	aI = *(*int32)(unsafe.Add(a, uint32(b+8)))
	gu = m.G0
	C = gu - 16
	m.G0 = C
	if aI == 0 {
		goto a6
	}
	gv = *(*int32)(unsafe.Add(a, uint32(aI)))
	if gv != 0 {
		goto a7
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(C))) = 16784173
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 16898735
	gw = 0
	gx = *(*int32)(unsafe.Add(a, _consts[0]))
	gy = Fn4103(m, gx, 16858588, C)
	a = m.M
	cI = gw
a8:
	m.G0 = C + 16
	g = cI
	goto d
aC:
	aB = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if aB == 0 {
		goto o
	}
	gd = *(*int32)(unsafe.Add(a, uint32(aB)))
	if gd == 0 {
		goto o
	}
	aC = 8
	aD = aB
	cv = -1
a9:
	cw = cv + 1
	ge = *(*int32)(unsafe.Add(a, uint32(aD)))
	if ge <= cw {
		goto ba
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aD+aC)))
	gf = *(*int32)(unsafe.Add(a, uint32(cx)))
	gg = Fn3611(m, gf, 1)
	a = m.M
	if gg == 0 {
		e = d
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(cx+4)))
	if cy == 0 {
		goto bb
	}
	gh = Fn3611(m, cy, 2)
	a = m.M
	if gh == 0 {
		e = d
		goto a
	}
bb:
	cz = 4
	cA = *(*int32)(unsafe.Add(a, uint32(b+cz)))
	if cA != 0 {
		aC = aC + cz
		aD = cA
		cv = cw
		goto a9
	}
ba:
	aE = *(*int32)(unsafe.Add(a, uint32(b+8)))
	gi = m.G0
	B = gi - 16
	m.G0 = B
	if aE == 0 {
		goto bc
	}
	gj = *(*int32)(unsafe.Add(a, uint32(aE)))
	if gj != 0 {
		goto bd
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(B))) = 16784173
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = 16898740
	gk = 0
	gl = *(*int32)(unsafe.Add(a, _consts[0]))
	gm = Fn4103(m, gl, 16858588, B)
	a = m.M
	cB = gk
be:
	m.G0 = B + 16
	g = cB
	goto d
aB:
	f3 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	f4 = Fn3611(m, f3, 1)
	a = m.M
	if f4 == 0 {
		f = d
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b+8)))
	f5 = m.G0
	A = f5 - 16
	m.G0 = A
	if aA == 0 {
		goto bf
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if f6 != 0 {
		goto bg
	}
bf:
	*(*int32)(unsafe.Add(a, uint32(A))) = 16784173
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 16906838
	f7 = 0
	f8 = *(*int32)(unsafe.Add(a, _consts[0]))
	f9 = Fn4103(m, f8, 16858588, A)
	a = m.M
	cu = f7
bh:
	m.G0 = A + 16
	if cu == 0 {
		f = d
		goto b
	}
	gb = *(*int32)(unsafe.Add(a, uint32(b+12)))
	gc = Fn3610(m, gb)
	a = m.M
	g = gc
	goto d
aA:
	fT = *(*int32)(unsafe.Add(a, uint32(b+4)))
	fU = Fn3611(m, fT, 1)
	a = m.M
	if fU == 0 {
		f = d
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(b+8)))
	fV = m.G0
	z = fV - 16
	m.G0 = z
	if az == 0 {
		goto bi
	}
	fW = *(*int32)(unsafe.Add(a, uint32(az)))
	if fW != 0 {
		goto bj
	}
bi:
	*(*int32)(unsafe.Add(a, uint32(z))) = 16784173
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 16925463
	fX = 0
	fY = *(*int32)(unsafe.Add(a, _consts[0]))
	fZ = Fn4103(m, fY, 16858588, z)
	a = m.M
	ct = fX
bk:
	m.G0 = z + 16
	if ct == 0 {
		f = d
		goto b
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	f2 = Fn3610(m, f1)
	a = m.M
	g = f2
	goto d
az:
	fH = *(*int32)(unsafe.Add(a, uint32(b+4)))
	fI = Fn3611(m, fH, 2)
	a = m.M
	if fI == 0 {
		f = d
		goto b
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(b+8)))
	fK = Fn3611(m, fJ, 1)
	a = m.M
	if fK == 0 {
		f = d
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b+12)))
	fL = m.G0
	y = fL - 16
	m.G0 = y
	if ay == 0 {
		goto bl
	}
	fM = *(*int32)(unsafe.Add(a, uint32(ay)))
	if fM != 0 {
		goto bm
	}
bl:
	*(*int32)(unsafe.Add(a, uint32(y))) = 16784173
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 16864435
	fN = 0
	fO = *(*int32)(unsafe.Add(a, _consts[0]))
	fP = Fn4103(m, fO, 16858588, y)
	a = m.M
	cs = fN
bn:
	m.G0 = y + 16
	if cs == 0 {
		f = d
		goto b
	}
	fR = *(*int32)(unsafe.Add(a, uint32(b+16)))
	fS = Fn3610(m, fR)
	a = m.M
	g = fS
	goto d
ay:
	fv = *(*int32)(unsafe.Add(a, uint32(b+4)))
	fw = Fn3611(m, fv, 2)
	a = m.M
	if fw == 0 {
		f = d
		goto b
	}
	fx = *(*int32)(unsafe.Add(a, uint32(b+8)))
	fy = Fn3611(m, fx, 1)
	a = m.M
	if fy == 0 {
		f = d
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b+12)))
	fz = m.G0
	x = fz - 16
	m.G0 = x
	if ax == 0 {
		goto bo
	}
	fA = *(*int32)(unsafe.Add(a, uint32(ax)))
	if fA != 0 {
		goto bp
	}
bo:
	*(*int32)(unsafe.Add(a, uint32(x))) = 16784173
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 16864588
	fB = 0
	fC = *(*int32)(unsafe.Add(a, _consts[0]))
	fD = Fn4103(m, fC, 16858588, x)
	a = m.M
	cr = fB
bq:
	m.G0 = x + 16
	if cr == 0 {
		f = d
		goto b
	}
	fF = *(*int32)(unsafe.Add(a, uint32(b+16)))
	fG = Fn3610(m, fF)
	a = m.M
	g = fG
	goto d
av:
	cq = *(*int32)(unsafe.Add(a, uint32(b+4)))
	fn = *(*int32)(unsafe.Add(a, uint32(cq)))
	if fn == 26 {
		goto br
	}
	fo = 0
	fp = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, fp, 16922225)
	a = m.M
	e = fo
	goto a
ax:
	co = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ff = *(*int32)(unsafe.Add(a, uint32(co)))
	if ff == 26 {
		goto y
	}
	fg = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if fg == 0 {
		goto y
	}
	fh = 0
	fi = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, fi, 16797802)
	a = m.M
	e = fh
	goto a
aw:
	fb = *(*int32)(unsafe.Add(a, uint32(b+4)))
	fc = Fn3611(m, fb, 2)
	a = m.M
	if fc == 0 {
		f = d
		goto b
	}
	fd = *(*int32)(unsafe.Add(a, uint32(b+12)))
	fe = Fn3611(m, fd, 1)
	a = m.M
	g = fe
	goto d
au:
	Q = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if Q == 0 {
		goto bs
	}
	ck = *(*int32)(unsafe.Add(a, uint32(Q)))
	if ck != 0 {
		goto bt
	}
bs:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 16808451
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 16889312
	e6 = *(*int32)(unsafe.Add(a, _consts[0]))
	e7 = Fn4103(m, e6, 16858588, c+112)
	a = m.M
	e = d
	goto a
at:
	P = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if P == 0 {
		goto bu
	}
	cg = *(*int32)(unsafe.Add(a, uint32(P)))
	if cg != 0 {
		goto bv
	}
bu:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 16808451
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 16913963
	e1 = *(*int32)(unsafe.Add(a, _consts[0]))
	e2 = Fn4103(m, e1, 16858588, c+96)
	a = m.M
	e = d
	goto a
as:
	cf = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if cf == 0 {
		goto c
	}
	e0 = Fn3611(m, cf, 1)
	a = m.M
	g = e0
	goto d
ar:
	ah = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if ah == 0 {
		goto bw
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ex != 0 {
		goto bx
	}
bw:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 16784173
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 16906230
	ey = *(*int32)(unsafe.Add(a, _consts[0]))
	ez = Fn4103(m, ey, 16858588, c+64)
	a = m.M
	e = d
	goto a
ap:
	V = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if V == 0 {
		goto by
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if d9 != 0 {
		goto bz
	}
by:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 16784173
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 16906599
	ea = *(*int32)(unsafe.Add(a, _consts[0]))
	eb = Fn4103(m, ea, 16858588, c+32)
	a = m.M
	e = d
	goto a
bz:
	ec = Fn3610(m, V)
	a = m.M
	if ec == 0 {
		f = d
		goto b
	}
	W = 16920033
	j = *(*int32)(unsafe.Add(a, uint32(b+4)))
	X = 0
	bL = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if bL&64 == X {
		Y = X
		goto z
	}
	ed = Fn12685(m, W)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if ed != bM {
		Y = X
		goto z
	}
	if bL&32 == 0 {
		goto bA
	}
	bN = j + 20
bB:
	ef = Fn12675(m, bN, W, bM)
	a = m.M
	Y = base.B2i32(ef == 0)
z:
	if Y != 0 {
		af = W
		goto A
	}
	Z = 16909273
	aa = 0
	bO = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if bO&64 == aa {
		ab = aa
		goto B
	}
	eg = Fn12685(m, Z)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if eg != bP {
		ab = aa
		goto B
	}
	if bO&32 == 0 {
		goto bC
	}
	bQ = j + 20
bD:
	ei = Fn12675(m, bQ, Z, bP)
	a = m.M
	ab = base.B2i32(ei == 0)
B:
	if ab != 0 {
		af = Z
		goto A
	}
	ac = 16915469
	ad = 0
	bR = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if bR&64 == ad {
		ae = ad
		goto C
	}
	ej = Fn12685(m, ac)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if ej != bS {
		ae = ad
		goto C
	}
	if bR&32 == 0 {
		goto bE
	}
	bT = j + 20
bF:
	el = Fn12675(m, bT, ac, bS)
	a = m.M
	ae = base.B2i32(el == 0)
C:
	if ae == 0 {
		goto bG
	}
	af = ac
A:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = af
	em = *(*int32)(unsafe.Add(a, _consts[0]))
	en = Fn4103(m, em, 16794648, c+48)
	a = m.M
	e = d
	goto a
bG:
	eo = *(*int32)(unsafe.Add(a, uint32(b+28)))
	ep = Fn3612(m, eo)
	a = m.M
	if ep == 0 {
		f = d
		goto b
	}
	eq = *(*int32)(unsafe.Add(a, uint32(b+8)))
	er = Fn3613(m, eq)
	a = m.M
	if er == 0 {
		f = d
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if K == 0 {
		goto g
	}
	es = *(*int32)(unsafe.Add(a, uint32(K)))
	if es < 1 {
		goto g
	}
	ag = K + 8
	bU = 0
bH:
	bV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if bV == 0 {
		goto bI
	}
	et = Fn3611(m, bV, 1)
	a = m.M
	if et == 0 {
		f = d
		goto b
	}
	bW = bU + 1
	eu = *(*int32)(unsafe.Add(a, uint32(K)))
	if eu <= bW {
		goto g
	}
	ag = ag + 4
	bU = bW
	goto bH
bA:
	ee = *(*int32)(unsafe.Add(a, uint32(j+28)))
	bN = ee
	goto bB
bC:
	eh = *(*int32)(unsafe.Add(a, uint32(j+28)))
	bQ = eh
	goto bD
bE:
	ek = *(*int32)(unsafe.Add(a, uint32(j+28)))
	bT = ek
	goto bF
g:
	bX = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if bX == 0 {
		goto c
	}
	ew = Fn3611(m, bX, 1)
	a = m.M
	g = ew
	goto d
bI:
	ev = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, ev, 16788172)
	a = m.M
	e = d
	goto a
bx:
	eA = Fn3610(m, ah)
	a = m.M
	if eA == 0 {
		f = d
		goto b
	}
	ai = 16920033
	k = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aj = 0
	bY = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if bY&64 == aj {
		ak = aj
		goto D
	}
	eB = Fn12685(m, ai)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if eB != bZ {
		ak = aj
		goto D
	}
	if bY&32 == 0 {
		goto bJ
	}
	b0 = k + 20
bK:
	eD = Fn12675(m, b0, ai, bZ)
	a = m.M
	ak = base.B2i32(eD == 0)
D:
	if ak != 0 {
		ar = ai
		goto E
	}
	al = 16909273
	am = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if b1&64 == am {
		an = am
		goto F
	}
	eE = Fn12685(m, al)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if eE != b2 {
		an = am
		goto F
	}
	if b1&32 == 0 {
		goto bL
	}
	b3 = k + 20
bM:
	eG = Fn12675(m, b3, al, b2)
	a = m.M
	an = base.B2i32(eG == 0)
F:
	if an != 0 {
		ar = al
		goto E
	}
	ao = 16915469
	ap = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if b4&64 == ap {
		aq = ap
		goto G
	}
	eH = Fn12685(m, ao)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if eH != b5 {
		aq = ap
		goto G
	}
	if b4&32 == 0 {
		goto bN
	}
	b6 = k + 20
bO:
	eJ = Fn12675(m, b6, ao, b5)
	a = m.M
	aq = base.B2i32(eJ == 0)
G:
	if aq == 0 {
		goto bP
	}
	ar = ao
E:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ar
	eK = *(*int32)(unsafe.Add(a, _consts[0]))
	eL = Fn4103(m, eK, 16794648, c+80)
	a = m.M
	e = d
	goto a
bP:
	eM = *(*int32)(unsafe.Add(a, uint32(b+24)))
	eN = Fn3612(m, eM)
	a = m.M
	if eN == 0 {
		f = d
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if L == 0 {
		goto h
	}
	eO = *(*int32)(unsafe.Add(a, uint32(L)))
	if eO < 1 {
		goto h
	}
	as = L + 8
	b7 = 0
bQ:
	b8 = *(*int32)(unsafe.Add(a, uint32(as)))
	if b8 == 0 {
		goto bR
	}
	eP = Fn3611(m, b8, 1)
	a = m.M
	if eP == 0 {
		f = d
		goto b
	}
	b9 = b7 + 1
	eQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if eQ <= b9 {
		goto h
	}
	as = as + 4
	b7 = b9
	goto bQ
bJ:
	eC = *(*int32)(unsafe.Add(a, uint32(k+28)))
	b0 = eC
	goto bK
bL:
	eF = *(*int32)(unsafe.Add(a, uint32(k+28)))
	b3 = eF
	goto bM
bN:
	eI = *(*int32)(unsafe.Add(a, uint32(k+28)))
	b6 = eI
	goto bO
h:
	N = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if N == 0 {
		goto H
	}
	eS = *(*int32)(unsafe.Add(a, uint32(N)))
	if eS < 1 {
		goto H
	}
	ca = 0
	at = N + 8
bS:
	eT = *(*int32)(unsafe.Add(a, uint32(at)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT+4)))
	eV = Fn3611(m, eU, 1)
	a = m.M
	if eV == 0 {
		f = d
		goto b
	}
	cb = ca + 1
	eW = *(*int32)(unsafe.Add(a, uint32(N)))
	if cb < eW {
		ca = cb
		at = at + 4
		goto bS
	}
H:
	O = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if O == 0 {
		goto c
	}
	eX = *(*int32)(unsafe.Add(a, uint32(O)))
	if eX < 1 {
		goto c
	}
	au = O + 8
	cc = 0
bT:
	cd = *(*int32)(unsafe.Add(a, uint32(au)))
	if cd == 0 {
		goto aO
	}
	eY = Fn3611(m, cd, 1)
	a = m.M
	if eY == 0 {
		goto v
	}
	ce = cc + 1
	eZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if eZ <= ce {
		goto c
	}
	au = au + 4
	cc = ce
	goto bT
bR:
	eR = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, eR, 16788172)
	a = m.M
	e = d
	goto a
bv:
	if cg < 1 {
		goto c
	}
	av = P + 8
	ch = 0
bU:
	ci = *(*int32)(unsafe.Add(a, uint32(av)))
	if ci == 0 {
		goto bV
	}
	e3 = Fn3611(m, ci, 3)
	a = m.M
	if e3 == 0 {
		f = d
		goto b
	}
	cj = ch + 1
	e4 = *(*int32)(unsafe.Add(a, uint32(P)))
	if e4 <= cj {
		goto c
	}
	av = av + 4
	ch = cj
	goto bU
bV:
	e5 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, e5, 16788172)
	a = m.M
	e = d
	goto a
bt:
	if ck < 1 {
		goto u
	}
	aw = Q + 8
	cl = 0
bW:
	cm = *(*int32)(unsafe.Add(a, uint32(aw)))
	if cm == 0 {
		goto bX
	}
	e8 = Fn3611(m, cm, 2)
	a = m.M
	if e8 == 0 {
		f = d
		goto b
	}
	cn = cl + 1
	e9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if e9 <= cn {
		goto u
	}
	aw = aw + 4
	cl = cn
	goto bW
bX:
	fa = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, fa, 16788172)
	a = m.M
	e = d
	goto a
y:
	fj = Fn3611(m, co, 2)
	a = m.M
	if fj == 0 {
		f = d
		goto b
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if cp == 0 {
		goto bY
	}
	fk = Fn3611(m, cp, 1)
	a = m.M
	if fk == 0 {
		f = d
		goto b
	}
bY:
	fl = *(*int32)(unsafe.Add(a, uint32(b+8)))
	fm = Fn3611(m, fl, 1)
	a = m.M
	g = fm
	goto d
br:
	fq = Fn3611(m, cq, 2)
	a = m.M
	if fq == 0 {
		f = d
		goto b
	}
	fr = *(*int32)(unsafe.Add(a, uint32(b+8)))
	fs = Fn3612(m, fr)
	a = m.M
	if fs == 0 {
		f = d
		goto b
	}
	ft = *(*int32)(unsafe.Add(a, uint32(b+12)))
	fu = Fn3611(m, ft, 1)
	a = m.M
	g = fu
	goto d
bp:
	fE = Fn3610(m, ax)
	a = m.M
	cr = fE
	goto bq
bm:
	fQ = Fn3610(m, ay)
	a = m.M
	cs = fQ
	goto bn
bj:
	f0 = Fn3610(m, az)
	a = m.M
	ct = f0
	goto bk
bg:
	ga = Fn3610(m, aA)
	a = m.M
	cu = ga
	goto bh
bd:
	gn = Fn3610(m, aE)
	a = m.M
	cB = gn
	goto be
a7:
	gz = Fn3610(m, aI)
	a = m.M
	cI = gz
	goto a8
w:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 16842582
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = 16899707
	gD = 0
	gE = *(*int32)(unsafe.Add(a, _consts[0]))
	gF = Fn4103(m, gE, 16858588, c+160)
	a = m.M
	e = gD
	goto a
bZ:
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = 16784173
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = 16915738
	gM = 0
	gN = *(*int32)(unsafe.Add(a, _consts[0]))
	gO = Fn4103(m, gN, 16858588, c+176)
	a = m.M
	e = gM
	goto a
x:
	goto bZ
a0:
	gR = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if gR == 0 {
		goto c
	}
	gS = 0
	gT = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, gT, 16878260)
	a = m.M
	e = gS
	goto a
aZ:
	gY = Fn3610(m, aO)
	a = m.M
	if gY == 0 {
		e = d
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if t == 0 {
		goto b0
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if gZ != 0 {
		goto i
	}
b0:
	aP = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if aP == 0 {
		goto b1
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if g0 != 0 {
		goto b2
	}
b1:
	g1 = 0
	g2 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, g2, 16784006)
	a = m.M
	e = g1
	goto a
j:
	a4 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if a4 == 0 {
		goto c
	}
	hC = *(*int32)(unsafe.Add(a, uint32(a4)))
	if hC == 0 {
		goto c
	}
	hD = Fn3610(m, a4)
	a = m.M
	g = hD
	goto d
I:
	hA = *(*int32)(unsafe.Add(a, uint32(a3)))
	if hA == 0 {
		goto j
	}
	hB = Fn3610(m, a3)
	a = m.M
	if hB == 0 {
		f = d
		goto b
	}
	goto j
i:
	aQ = t
	aR = 8
	cQ = -1
b3:
	cR = cQ + 1
	g7 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if g7 <= cR {
		goto J
	}
	n = *(*int32)(unsafe.Add(a, uint32(aQ+aR)))
	r = *(*int32)(unsafe.Add(a, uint32(n+16)))
	E = *(*int32)(unsafe.Add(a, uint32(n+24)))
	if r <= E {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = E
	g8 = 0
	g9 = *(*int32)(unsafe.Add(a, _consts[0]))
	ha = Fn4103(m, g9, 16946347, c+208)
	a = m.M
	e = g8
	goto a
b2:
	if t == 0 {
		goto b5
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if g3 != 0 {
		goto i
	}
b5:
	cP = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if cP == 0 {
		goto b6
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if g4 != 0 {
		g5 = 0
		g6 = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4116(m, g6, 16811019)
		a = m.M
		e = g5
		goto a
	}
b6:
	if t == 0 {
		a3 = aP
		goto I
	}
	goto i
J:
	c6 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if c6 == 0 {
		goto j
	}
	a3 = c6
	goto I
b7:
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 16784173
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = 16868627
	hx = 0
	hy = *(*int32)(unsafe.Add(a, _consts[0]))
	hz = Fn4103(m, hy, 16858588, c+240)
	a = m.M
	e = hx
	goto a
b4:
	F = *(*int32)(unsafe.Add(a, uint32(n+20)))
	if -1 < r {
		goto K
	}
	if E == r {
		goto K
	}
	hb = *(*int32)(unsafe.Add(a, uint32(n+28)))
	cT = hb
b8:
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = cT
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = E
	hc = 0
	hd = *(*int32)(unsafe.Add(a, _consts[0]))
	he = Fn4103(m, hd, 16946279, c+272)
	a = m.M
	e = hc
	goto a
L:
	if E != r {
		goto M
	}
	cU = *(*int32)(unsafe.Add(a, uint32(n+28)))
	if F <= cU {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = cU
	hf = 0
	hg = *(*int32)(unsafe.Add(a, _consts[0]))
	hh = Fn4103(m, hg, 16930043, c+224)
	a = m.M
	e = hf
	goto a
K:
	if -1 < F {
		goto L
	}
	cS = *(*int32)(unsafe.Add(a, uint32(n+28)))
	if F == cS {
		goto L
	}
	cT = cS
	goto b8
M:
	cV = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if cV == 0 {
		goto b9
	}
	hi = Fn3611(m, cV, 1)
	a = m.M
	if hi == 0 {
		e = d
		goto a
	}
b9:
	i = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if i == 0 {
		goto N
	}
	aS = 16920033
	aT = 0
	cW = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if cW&64 == aT {
		aU = aT
		goto O
	}
	hj = Fn12685(m, aS)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if hj != cX {
		aU = aT
		goto O
	}
	if cW&32 == 0 {
		goto ca
	}
	cY = i + 20
cb:
	hl = Fn12675(m, cY, aS, cX)
	a = m.M
	aU = base.B2i32(hl == 0)
O:
	if aU != 0 {
		a1 = aS
		goto P
	}
	aV = 16909273
	aW = 0
	cZ = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if cZ&64 == aW {
		aX = aW
		goto Q
	}
	hm = Fn12685(m, aV)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if hm != c0 {
		aX = aW
		goto Q
	}
	if cZ&32 == 0 {
		goto cc
	}
	c1 = i + 20
cd:
	ho = Fn12675(m, c1, aV, c0)
	a = m.M
	aX = base.B2i32(ho == 0)
Q:
	if aX != 0 {
		a1 = aV
		goto P
	}
	aY = 16915469
	aZ = 0
	c2 = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if c2&64 == aZ {
		a0 = aZ
		goto R
	}
	hp = Fn12685(m, aY)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if hp != c3 {
		a0 = aZ
		goto R
	}
	if c2&32 == 0 {
		goto ce
	}
	c4 = i + 20
cf:
	hr = Fn12675(m, c4, aY, c3)
	a = m.M
	a0 = base.B2i32(hr == 0)
R:
	if a0 == 0 {
		goto N
	}
	a1 = aY
P:
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = a1
	hs = 0
	ht = *(*int32)(unsafe.Add(a, _consts[0]))
	hu = Fn4103(m, ht, 16794648, c+256)
	a = m.M
	e = hs
	goto a
N:
	a2 = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if a2 == 0 {
		goto S
	}
	hv = *(*int32)(unsafe.Add(a, uint32(a2)))
	if hv == 0 {
		goto S
	}
	hw = Fn3610(m, a2)
	a = m.M
	if hw == 0 {
		e = d
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if c5 == 0 {
		goto J
	}
	aQ = c5
	aR = aR + 4
	cQ = cR
	goto b3
ca:
	hk = *(*int32)(unsafe.Add(a, uint32(i+28)))
	cY = hk
	goto cb
cc:
	hn = *(*int32)(unsafe.Add(a, uint32(i+28)))
	c1 = hn
	goto cd
ce:
	hq = *(*int32)(unsafe.Add(a, uint32(i+28)))
	c4 = hq
	goto cf
S:
	goto b7
aX:
	hI = Fn3610(m, a5)
	a = m.M
	if hI == 0 {
		e = d
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if u == 0 {
		goto cg
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if hJ != 0 {
		goto k
	}
cg:
	a6 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if a6 == 0 {
		goto ch
	}
	hK = *(*int32)(unsafe.Add(a, uint32(a6)))
	if hK != 0 {
		goto ci
	}
ch:
	hL = 0
	hM = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, hM, 16784052)
	a = m.M
	e = hL
	goto a
l:
	bb = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if bb == 0 {
		goto c
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if h0 == 0 {
		goto c
	}
	h1 = Fn3610(m, bb)
	a = m.M
	g = h1
	goto d
T:
	hY = *(*int32)(unsafe.Add(a, uint32(ba)))
	if hY == 0 {
		goto l
	}
	hZ = Fn3610(m, ba)
	a = m.M
	if hZ == 0 {
		f = d
		goto b
	}
	goto l
k:
	a7 = 8
	a8 = u
	c8 = -1
cj:
	c9 = c8 + 1
	hR = *(*int32)(unsafe.Add(a, uint32(a8)))
	if hR <= c9 {
		goto U
	}
	da = *(*int32)(unsafe.Add(a, uint32(a8+a7)))
	db = *(*int32)(unsafe.Add(a, uint32(da+4)))
	if db == 0 {
		goto ck
	}
	hS = Fn3611(m, db, 1)
	a = m.M
	if hS == 0 {
		e = d
		goto a
	}
ck:
	a9 = *(*int32)(unsafe.Add(a, uint32(da+12)))
	if a9 == 0 {
		goto V
	}
	hT = *(*int32)(unsafe.Add(a, uint32(a9)))
	if hT == 0 {
		goto V
	}
	hU = Fn3610(m, a9)
	a = m.M
	if hU == 0 {
		e = d
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if dc == 0 {
		goto U
	}
	a7 = a7 + 4
	a8 = dc
	c8 = c9
	goto cj
ci:
	if u == 0 {
		goto cl
	}
	hN = *(*int32)(unsafe.Add(a, uint32(u)))
	if hN != 0 {
		goto k
	}
cl:
	c7 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if c7 == 0 {
		goto cm
	}
	hO = *(*int32)(unsafe.Add(a, uint32(c7)))
	if hO != 0 {
		hP = 0
		hQ = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4116(m, hQ, 16811057)
		a = m.M
		e = hP
		goto a
	}
cm:
	if u == 0 {
		ba = a6
		goto T
	}
	goto k
U:
	dd = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if dd == 0 {
		goto l
	}
	ba = dd
	goto T
cn:
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = 16784173
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = 16868627
	hV = 0
	hW = *(*int32)(unsafe.Add(a, _consts[0]))
	hX = Fn4103(m, hW, 16858588, c+304)
	a = m.M
	e = hV
	goto a
V:
	goto cn
aV:
	be = 1
	if bd < be {
		G = be
		goto e
	}
	df = bd
	bf = bc + 8
co:
	dg = 16920033
	dh = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(dh)))
	h9 = Fn3172(m, bg, dg)
	a = m.M
	if h9 != 0 {
		bh = dg
		goto W
	}
	di = 16909273
	ia = Fn3172(m, bg, di)
	a = m.M
	if ia != 0 {
		bh = di
		goto W
	}
	dj = 16915469
	ib = Fn3172(m, bg, dj)
	a = m.M
	if ib == 0 {
		goto cp
	}
	bh = dj
W:
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = bh
	ic = 0
	id = *(*int32)(unsafe.Add(a, _consts[0]))
	ie = Fn4103(m, id, 16794648, o+32)
	a = m.M
	G = ic
	goto e
cq:
	G = be
	goto e
cp:
	R = *(*int32)(unsafe.Add(a, uint32(dh+4)))
	if R == 0 {
		goto X
	}
	dk = 16920033
	ig = Fn3172(m, R, dk)
	a = m.M
	if ig != 0 {
		bi = dk
		goto Y
	}
	dl = 16909273
	ih = Fn3172(m, R, dl)
	a = m.M
	if ih != 0 {
		bi = dl
		goto Y
	}
	dm = 16915469
	ii = Fn3172(m, R, dm)
	a = m.M
	if ii == 0 {
		goto X
	}
	bi = dm
Y:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = bi
	ij = 0
	ik = *(*int32)(unsafe.Add(a, _consts[0]))
	il = Fn4103(m, ik, 16794648, o+16)
	a = m.M
	G = ij
	goto e
X:
	dn = df + -1
	if dn != 0 {
		df = dn
		bf = bf + 4
		goto co
	}
	goto cq
aT:
	bj = *(*int32)(unsafe.Add(a, uint32(b+8)))
	ip = m.G0
	p = ip - 48
	m.G0 = p
	if bj == 0 {
		goto cr
	}
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if bk != 0 {
		goto cs
	}
cr:
	*(*int32)(unsafe.Add(a, uint32(p))) = 16844630
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 16891367
	iq = 0
	ir = *(*int32)(unsafe.Add(a, _consts[0]))
	is = Fn4103(m, ir, 16858588, p)
	a = m.M
	H = iq
f:
	m.G0 = p + 48
	g = H
	goto d
cs:
	bl = 1
	if bk < bl {
		H = bl
		goto f
	}
	do = bk
	bm = bj + 8
ct:
	dp = 16920033
	dq = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(dq)))
	it = Fn3172(m, bn, dp)
	a = m.M
	if it != 0 {
		bo = dp
		goto Z
	}
	dr = 16909273
	iu = Fn3172(m, bn, dr)
	a = m.M
	if iu != 0 {
		bo = dr
		goto Z
	}
	ds = 16915469
	iv = Fn3172(m, bn, ds)
	a = m.M
	if iv == 0 {
		goto cu
	}
	bo = ds
Z:
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = bo
	iw = 0
	ix = *(*int32)(unsafe.Add(a, _consts[0]))
	iy = Fn4103(m, ix, 16794648, p+32)
	a = m.M
	H = iw
	goto f
cv:
	H = bl
	goto f
cu:
	S = *(*int32)(unsafe.Add(a, uint32(dq+4)))
	if S == 0 {
		goto aa
	}
	dt = 16920033
	iz = Fn3172(m, S, dt)
	a = m.M
	if iz != 0 {
		bp = dt
		goto ab
	}
	du = 16909273
	iA = Fn3172(m, S, du)
	a = m.M
	if iA != 0 {
		bp = du
		goto ab
	}
	dv = 16915469
	iB = Fn3172(m, S, dv)
	a = m.M
	if iB == 0 {
		goto aa
	}
	bp = dv
ab:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = bp
	iC = 0
	iD = *(*int32)(unsafe.Add(a, _consts[0]))
	iE = Fn4103(m, iD, 16794648, p+16)
	a = m.M
	H = iC
	goto f
aa:
	dw = do + -1
	if dw != 0 {
		do = dw
		bm = bm + 4
		goto ct
	}
	goto cv
aQ:
	iQ = Fn3610(m, bq)
	a = m.M
	if iQ == 0 {
		f = d
		goto b
	}
	br = 16920033
	l = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bs = 0
	dz = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if dz&64 == bs {
		bt = bs
		goto ac
	}
	iR = Fn12685(m, br)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if iR != dA {
		bt = bs
		goto ac
	}
	if dz&32 == 0 {
		goto cw
	}
	dB = l + 20
cx:
	iT = Fn12675(m, dB, br, dA)
	a = m.M
	bt = base.B2i32(iT == 0)
ac:
	if bt != 0 {
		bA = br
		goto ad
	}
	bu = 16909273
	bv = 0
	dC = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if dC&64 == bv {
		bw = bv
		goto ae
	}
	iU = Fn12685(m, bu)
	a = m.M
	dD = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if iU != dD {
		bw = bv
		goto ae
	}
	if dC&32 == 0 {
		goto cy
	}
	dE = l + 20
cz:
	iW = Fn12675(m, dE, bu, dD)
	a = m.M
	bw = base.B2i32(iW == 0)
ae:
	if bw != 0 {
		bA = bu
		goto ad
	}
	bx = 16915469
	by = 0
	dF = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if dF&64 == by {
		bz = by
		goto af
	}
	iX = Fn12685(m, bx)
	a = m.M
	dG = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if iX != dG {
		bz = by
		goto af
	}
	if dF&32 == 0 {
		goto cA
	}
	dH = l + 20
cB:
	iZ = Fn12675(m, dH, bx, dG)
	a = m.M
	bz = base.B2i32(iZ == 0)
af:
	if bz == 0 {
		goto cC
	}
	bA = bx
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = bA
	i0 = *(*int32)(unsafe.Add(a, _consts[0]))
	i1 = Fn4103(m, i0, 16794648, c+368)
	a = m.M
	e = d
	goto a
cC:
	i2 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	i3 = Fn3612(m, i2)
	a = m.M
	if i3 == 0 {
		f = d
		goto b
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	i5 = Fn3613(m, i4)
	a = m.M
	if i5 == 0 {
		f = d
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if T == 0 {
		goto m
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if i6 < 1 {
		goto m
	}
	bB = T + 8
	dI = 0
cD:
	dJ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if dJ == 0 {
		goto cE
	}
	i7 = Fn3611(m, dJ, 1)
	a = m.M
	if i7 == 0 {
		f = d
		goto b
	}
	dK = dI + 1
	i8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if i8 <= dK {
		goto m
	}
	bB = bB + 4
	dI = dK
	goto cD
cw:
	iS = *(*int32)(unsafe.Add(a, uint32(l+28)))
	dB = iS
	goto cx
cy:
	iV = *(*int32)(unsafe.Add(a, uint32(l+28)))
	dE = iV
	goto cz
cA:
	iY = *(*int32)(unsafe.Add(a, uint32(l+28)))
	dH = iY
	goto cB
m:
	dL = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if dL == 0 {
		goto c
	}
	ja = Fn3611(m, dL, 1)
	a = m.M
	g = ja
	goto d
cE:
	i9 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, i9, 16788172)
	a = m.M
	e = d
	goto a
}
func Fn3614(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, c int32
	_ = h
	d = m.G0
	b = d - 16
	m.G0 = b
	if l0 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b))) = 16784173
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	f = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = Fn4103(m, g, 16858588, b)
	a = m.M
	c = f
c:
	m.G0 = b + 16
	return c
b:
	i = Fn3610(m, l0)
	a = m.M
	c = i
	goto c
}
func Fn4235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var eY, b, bz, bA, eZ, aE, bB, bC, bD, e0, aF, bE, d, aG, bF, bG int32
	var bH, aH, y, S, e1, aI, bI, bJ, aJ, bK, e2, e3, e4, bL, bM, z int32
	var aK, aL, aM, e5, e6, aN, aO, h, f, aP, e7, bN, e8, E, T, bO int32
	var bP, bQ, bR, bS, bT, bU, bV, e9, fa, e, U, w, F, G, aQ, aR int32
	var bW, fb, fc, aS, bX, fd, fe, bY, ff, fg, bZ, b0, V, b1, b2, fh int32
	var fi, fj, aT, aU, b3, fk, b4, b5, fl, b6, fm, aV, W, A, b7, b8 int32
	var fn, fo, X, b9, ca, k, cb, Y, fp, cc, fq, fr, fs, ft, fu, fv int32
	var fw, fx, fy, fz, fA, aW, cd, Z, ce, fB, fC, fD, cf, fE, fF, aa int32
	var cg, fG, aX, ch, H, fH, ci, cj, ck, cl, fI, cm, cn, aY, co, aZ int32
	var fJ, fK, fL, I, cp, cq, cr, ab, fM, J, cs, ct, cu, a0, a1, a2 int32
	var cv, cw, cx, fN, g, fO, a3, fP, fQ, t, cy, cz, fR, fS, a4, x int32
	var cA, cB, fT, fU, cC, cD, fV, fW, K, fX, cE, fY, cF, fZ, ac, cG int32
	var cH, l, cI, ad, f0, cJ, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga int32
	var gb, a5, cK, ae, cL, gc, gd, ge, cM, a6, gf, gg, af, gh, cN, cO int32
	var cP, cQ, gi, gj, ag, cR, cS, n, cT, ah, gk, cU, gl, gm, gn, gp int32
	var gq, gr, gs, gt, gu, gv, gw, a7, cV, ai, cW, gx, gy, gz, cX, gA int32
	var gB, cY, gC, gD, cZ, c0, a8, a9, c1, c2, gE, c3, gF, gG, gH, c4 int32
	var ba, aj, c5, c6, c7, c8, c9, gI, gJ, ak, da, db, o, dc, al, gK int32
	var dd, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, bb, de, am, df int32
	var gW, gX, gY, dg, gZ, g0, an, dh, bc, di, dj, g1, g2, g3, bd, be int32
	var bf, g4, dk, L, g5, dl, dm, dn, ao, do, dp, p, dq, ap, g6, dr int32
	var g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, bg, ds, aq, dt, hi int32
	var hj, hk, du, hl, dv, dw, hm, hn, ar, dx, dy, bh, dz, bi, ho, hp int32
	var hq, as, dA, dB, dC, dD, at, bj, dE, dF, hr, dG, dH, dI, hs, ht int32
	var hu, au, dJ, dK, q, dL, av, hv, dM, hw, hx, hy, hz, hA, hB, hC int32
	var hD, hE, hF, hG, bk, dN, aw, dO, hH, hI, hJ, dP, hK, hL, dQ, dR int32
	var hM, hN, bl, dS, dT, hO, hP, bm, dU, hQ, dV, hR, hS, dW, dX, hT int32
	var hU, dY, dZ, hV, hW, hX, hY, ax, d0, d1, r, d2, ay, hZ, d3, h0 int32
	var h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, bn, d4, az, d5, ib, ic int32
	var id, d6, ie, ig, s, ih, ii, aA, aB, ij, ik, d7, d8, bo, N, d9 int32
	var ea, eb, ec, ed, bp, ee, il, ef, im, i, aC, eg, eh, ei, in, io int32
	var ej, ip, bq, ek, el, iq, em, ir, is, it, en, eo, ep, eq, iu, iv int32
	var iw, O, B, aD, er, es, et, eu, P, u, ev, ew, ex, ix, ey, iy int32
	var C, br, ez, Q, eA, iz, eB, bs, R, eC, D, iA, bt, iB, eD, eE int32
	var eF, eG, eH, eI, bu, bv, eJ, eK, eL, v, bw, eM, eN, j, eO, eP int32
	var bx, by, iC, eQ, eR, iD, eS, eT, iE, eU, iF, eV, eW, iG, iH, iI int32
	var iJ, eX, iK, c int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e6, fa, fc, fe, fg, fi, fk, fl, fm, fo, fr, fu, fx, fA, fD, fG
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fI, fP, fR, fT, fV, fX, f2, f5, f8, gb, ge, gj, gm, gq, gt, gw
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gz, gG, gH, gJ, gM, gP, gS, gV, gY, g2, g3, g8, hb, he, hh, hk
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hu, hx, hA, hD, hG, hJ, h1, h4, h7, ia, id, ix, iD, iE, iF, iI
	_, _ = iJ, iK
	eY = m.G0
	b = eY - 976
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+968)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = b + 256
	bz = 58
	bA = Fn12678(m, l4, bz)
	a = m.M
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if eZ == bz {
		goto W
	}
	aE = 0
X:
	if aE == 0 {
		goto Y
	}
	d = aE + 1
	aG = 0
Z:
	bF = b + 256
	bG = *(*int32)(unsafe.Add(a, uint32(l5)))
	if bG != 0 {
		goto aa
	}
	bH = 0
	aN = 1
	aO = bF
	h = bH
	f = bH
	aP = l5
p:
	if l2 == 0 {
		goto ab
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	E = e7
	T = 0
q:
	bO = E + l1
	if h < bO {
		goto ac
	}
	if h < 1 {
		an = E
		goto e
	}
	bP = 0
	bQ = 2147483647
	e = bP
	U = bP
	w = E
	F = bQ
	G = bQ
r:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+968))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if aR == 36 {
		goto ad
	}
	if aR != 124 {
		aV = aR
		W = F
		A = G
		goto f
	}
	if G == 2147483647 {
		goto ae
	}
	bW = 0
	fb = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, fb, 17033090)
	a = m.M
	fc = Fn4234(m, bW, b+244)
	a = m.M
	c = bW
a:
	m.G0 = b + 976
	return c
Y:
	bB = 0
	bC = 59
	bD = Fn12678(m, l4, bC)
	a = m.M
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if e0 == bC {
		goto af
	}
	aF = bB
ag:
	if aF != 0 {
		goto ah
	}
	bE = 0
ai:
	d = bB
	aG = bE
	goto Z
W:
	aE = bA
	goto X
af:
	aF = bD
	goto ag
ah:
	bE = aF + 1
	goto ai
aa:
	aH = bG
	y = l5 + 4
	S = 0
aj:
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if e1 != 0 {
		goto ak
	}
	aI = S + 1
	bI = *(*int32)(unsafe.Add(a, uint32(y)))
	if bI != 0 {
		aH = bI
		y = y + 4
		S = aI
		goto aj
	}
	z = aI
	aK = aI
	aL = y + 0
al:
	if 9 <= z {
		goto am
	}
	aN = 1
	aO = bF
	h = z
	f = aK
	aP = aL
	goto p
ak:
	bJ = aH
	aJ = y
	bK = S
an:
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if e2 != 0 {
		goto ao
	}
	e3 = 0
	e4 = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, e4, 16921981)
	a = m.M
	c = e3
	goto a
ap:
	z = bL
	aK = S
	aL = y + -4
	goto al
ao:
	bL = bK + 1
	bM = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if bM != 0 {
		bJ = bM
		aJ = aJ + 4
		bK = bL
		goto an
	}
	goto ap
am:
	if 268435455 < uint32(z) {
		goto aq
	}
	aM = Fn2362(m, z<<3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aM
	if aM != 0 {
		goto ar
	}
aq:
	e5 = *(*int32)(unsafe.Add(a, _consts[6]))
	e6 = Fn1132(m, e5)
	a = m.M
	c = 0
	goto a
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 1
	aN = 0
	aO = aM
	h = z
	f = aK
	aP = aL
	goto p
ab:
	if l3 == 0 {
		bN = 0
		E = bN
		T = bN
		goto q
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	E = e8
	T = l0 + l1<<2
	goto q
e:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+968))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	di = bc + -36
	if 23 < uint32(di) {
		goto as
	}
	if int32(1)<<(uint(di)%32)&12582913 != 0 {
		goto g
	}
as:
	if bc == 0 {
		goto g
	}
	if bc == 124 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dh
	dj = 0
	g1 = *(*int32)(unsafe.Add(a, _consts[1]))
	g2 = Fn4103(m, g1, 17040360, b+32)
	a = m.M
	g3 = Fn4234(m, dj, b+244)
	a = m.M
	c = dj
	goto a
ac:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if h == 1 {
		goto at
	}
	bR = 16859381
au:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = bR
	if d != 0 {
		goto av
	}
	bS = 16880401
aw:
	*(*int32)(unsafe.Add(a, uint32(b))) = bS
	if d != 0 {
		goto ax
	}
	bT = 17063712
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bT
	if l1 != 0 {
		goto az
	}
	bU = 17052403
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bU
	bV = 0
	e9 = *(*int32)(unsafe.Add(a, _consts[3]))
	fa = Fn4103(m, e9, 17029860, b)
	a = m.M
	if aN != 0 {
		c = bV
		goto a
	}
	Fn2365(m, aO)
	a = m.M
	c = bV
	goto a
at:
	bR = 17063712
	goto au
av:
	bS = d
	goto aw
ax:
	bT = 17040221
	goto ay
az:
	bU = 17063712
	goto aA
s:
	*(*int32)(unsafe.Add(a, uint32(b+132))) = l1
	if f < ba {
		goto aB
	}
	aj = ba
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aj
	if aj == 1 {
		goto aD
	}
	c5 = 16859381
aE:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = c5
	if d != 0 {
		goto aF
	}
	c6 = 16880401
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c6
	if d != 0 {
		goto aH
	}
	c7 = 17063712
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c7
	if aj < c4 {
		goto aJ
	}
	c8 = 16783343
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c8
	c9 = 0
	gI = *(*int32)(unsafe.Add(a, _consts[3]))
	gJ = Fn4103(m, gI, 17029911, b+112)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if ak < 1 {
		goto t
	}
	da = ak & 3
	db = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if uint32(ak) < 4 {
		de = 0
		goto aL
	}
	o = db
	dc = 0
aM:
	al = 0
	gK = *(*int32)(unsafe.Add(a, uint32(o)))
	dd = 4
	gL = *(*int32)(unsafe.Add(a, uint32(o+dd)))
	gM = m.T0[gL].(func(*base.Module, int32, int32) int32)(m, al, gK)
	a = m.M
	gN = *(*int32)(unsafe.Add(a, uint32(o+8)))
	gO = *(*int32)(unsafe.Add(a, uint32(o+12)))
	gP = m.T0[gO].(func(*base.Module, int32, int32) int32)(m, al, gN)
	a = m.M
	gQ = *(*int32)(unsafe.Add(a, uint32(o+16)))
	gR = *(*int32)(unsafe.Add(a, uint32(o+20)))
	gS = m.T0[gR].(func(*base.Module, int32, int32) int32)(m, al, gQ)
	a = m.M
	gT = *(*int32)(unsafe.Add(a, uint32(o+24)))
	gU = *(*int32)(unsafe.Add(a, uint32(o+28)))
	gV = m.T0[gU].(func(*base.Module, int32, int32) int32)(m, al, gT)
	a = m.M
	bb = dc + dd
	if ak&2147483644 != bb {
		o = o + 32
		dc = bb
		goto aM
	}
	if da == 0 {
		goto t
	}
	de = bb
aL:
	am = db + de<<3
	df = da
aN:
	gW = *(*int32)(unsafe.Add(a, uint32(am)))
	gX = *(*int32)(unsafe.Add(a, uint32(am+4)))
	gY = m.T0[gX].(func(*base.Module, int32, int32) int32)(m, 0, gW)
	a = m.M
	dg = df + -1
	if dg != 0 {
		am = am + 8
		df = dg
		goto aN
	}
t:
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if gZ == 0 {
		c = c9
		goto a
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn2365(m, g0)
	a = m.M
	c = c9
	goto a
aO:
	if a8 == 0 {
		an = a9
		goto e
	}
	c4 = h
	ba = A
	goto s
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c1
	gE = *(*int32)(unsafe.Add(a, uint32(b)+968))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gE
	c3 = 0
	gF = *(*int32)(unsafe.Add(a, _consts[1]))
	gG = Fn4103(m, gF, 17047409, b+144)
	a = m.M
	gH = Fn4234(m, c3, b+244)
	a = m.M
	c = c3
	goto a
f:
	b7 = aV & 255
	if uint32(b7+-58) < 2 {
		goto aQ
	}
	if b7 != 0 {
		goto aR
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e
	b8 = 0
	fn = *(*int32)(unsafe.Add(a, _consts[1]))
	fo = Fn4103(m, fn, 17035459, b+176)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if X < 1 {
		goto u
	}
	b9 = X & 3
	ca = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if uint32(X) < 4 {
		cd = 0
		goto aS
	}
	k = ca
	cb = 0
aT:
	Y = 0
	fp = *(*int32)(unsafe.Add(a, uint32(k)))
	cc = 4
	fq = *(*int32)(unsafe.Add(a, uint32(k+cc)))
	fr = m.T0[fq].(func(*base.Module, int32, int32) int32)(m, Y, fp)
	a = m.M
	fs = *(*int32)(unsafe.Add(a, uint32(k+8)))
	ft = *(*int32)(unsafe.Add(a, uint32(k+12)))
	fu = m.T0[ft].(func(*base.Module, int32, int32) int32)(m, Y, fs)
	a = m.M
	fv = *(*int32)(unsafe.Add(a, uint32(k+16)))
	fw = *(*int32)(unsafe.Add(a, uint32(k+20)))
	fx = m.T0[fw].(func(*base.Module, int32, int32) int32)(m, Y, fv)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(k+24)))
	fz = *(*int32)(unsafe.Add(a, uint32(k+28)))
	fA = m.T0[fz].(func(*base.Module, int32, int32) int32)(m, Y, fy)
	a = m.M
	aW = cb + cc
	if X&2147483644 != aW {
		k = k + 32
		cb = aW
		goto aT
	}
	if b9 == 0 {
		goto u
	}
	cd = aW
aS:
	Z = ca + cd<<3
	ce = b9
aU:
	fB = *(*int32)(unsafe.Add(a, uint32(Z)))
	fC = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	fD = m.T0[fC].(func(*base.Module, int32, int32) int32)(m, 0, fB)
	a = m.M
	cf = ce + -1
	if cf != 0 {
		Z = Z + 8
		ce = cf
		goto aU
	}
u:
	fE = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if fE == 0 {
		c = b8
		goto a
	}
	fF = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn2365(m, fF)
	a = m.M
	c = b8
	goto a
v:
	b1 = b0 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+968)) = b1
	if f <= e {
		goto aV
	}
	b2 = 0
	fh = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, fh, 17051455)
	a = m.M
	fi = Fn4234(m, b2, b+244)
	a = m.M
	c = b2
	goto a
aW:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if bZ != 36 {
		aV = bZ
		W = 2147483647
		A = e
		goto f
	}
	b0 = aS
	V = e
	goto v
ad:
	if F == 2147483647 {
		b0 = aQ
		V = G
		goto v
	}
	bY = 0
	ff = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, ff, 17033132)
	a = m.M
	fg = Fn4234(m, bY, b+244)
	a = m.M
	c = bY
	goto a
ae:
	aS = aQ + 1
	*(*int32)(unsafe.Add(a, uint32(b)+968)) = aS
	if F == 2147483647 {
		goto aW
	}
	bX = 0
	fd = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, fd, 17022701)
	a = m.M
	fe = Fn4234(m, bX, b+244)
	a = m.M
	c = bX
	goto a
aV:
	if U != 0 {
		c4 = e
		ba = V
		goto s
	}
	if !(e < l1) {
		fj = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
		aV = fj
		W = e
		A = V
		goto f
	}
	if d != 0 {
		goto aX
	}
	aT = 17063712
aY:
	if d != 0 {
		goto aZ
	}
	aU = 16880401
a0:
	b3 = *(*int32)(unsafe.Add(a, _consts[3]))
	if e != 0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aU
	fk = Fn4103(m, b3, 16806315, b+192)
	a = m.M
a2:
	b6 = 0
	fm = Fn4234(m, b6, b+244)
	a = m.M
	c = b6
	goto a
aX:
	aT = 17040221
	goto aY
aZ:
	aU = d
	goto a0
a1:
	*(*int32)(unsafe.Add(a, uint32(b+228))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = e
	if e == 1 {
		goto a3
	}
	b4 = 16859381
a4:
	*(*int32)(unsafe.Add(a, uint32(b+224))) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aU
	if V == 2147483647 {
		goto a5
	}
	b5 = 16787910
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = b5
	fl = Fn4103(m, b3, 17029911, b+208)
	a = m.M
	goto a2
a3:
	b4 = 17063712
	goto a4
a5:
	b5 = 16783343
	goto a6
aR:
	if U != 0 {
		c0 = w
		goto w
	}
	if l1 <= e {
		goto a7
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0+e<<2)))
	cg = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cg {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cg + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+972)) = aa
	cu = aa
	a0 = w
a9:
	a1 = Fn4232(m, cu, b+968, l6, b+320, b+448, 512, b+244)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+972))
	cv = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cv {
		goto x
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = cw
	if cw != 0 {
		goto x
	}
	Fn2144(m, a2)
	a = m.M
x:
	if a1 == 0 {
		goto ba
	}
	cx = e + 1
	fN = m.G0
	g = fN - 576
	m.G0 = g
	fO = Fn4117(m)
	a = m.M
	if fO != 0 {
		goto bb
	}
	if aG != 0 {
		cE = aG
		goto bc
	}
	if d != 0 {
		goto bd
	}
	t = g + 64
be:
	cy = g + 576
	cz = cy - t
	if cx == 0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = cx
	fR = Fn4663(m, t, cz, 16937961, g+32)
	a = m.M
	fS = Fn12685(m, t)
	a = m.M
	a4 = 0
	x = t + fS
bg:
	cA = *(*int32)(unsafe.Add(a, uint32(b+320+a4)))
	if cA < 1 {
		K = x
		goto h
	}
	cB = x - (g + 64)
	if 219 < cB {
		K = x
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = cA + -1
	fT = Fn4663(m, x, 512-cB, 16957083, g+16)
	a = m.M
	fU = Fn12685(m, x)
	a = m.M
	cC = x + fU
	cD = a4 + 4
	if cD != 128 {
		a4 = cD
		x = cC
		goto bg
	}
	K = cC
h:
	*(*int32)(unsafe.Add(a, uint32(g))) = a1
	fX = Fn4663(m, K, cy-K, 16847812, g)
	a = m.M
	cE = g + 64
bc:
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if fY == 40 {
		goto bh
	}
	cF = 20162216
bi:
	fZ = *(*int32)(unsafe.Add(a, uint32(cF)))
	Fn4116(m, fZ, cE)
	a = m.M
bb:
	m.G0 = g + 576
	ac = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if ac < 1 {
		goto y
	}
	cG = ac & 3
	cH = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if uint32(ac) < 4 {
		cK = 0
		goto bj
	}
	l = cH
	cI = 0
bk:
	ad = 0
	f0 = *(*int32)(unsafe.Add(a, uint32(l)))
	cJ = 4
	f1 = *(*int32)(unsafe.Add(a, uint32(l+cJ)))
	f2 = m.T0[f1].(func(*base.Module, int32, int32) int32)(m, ad, f0)
	a = m.M
	f3 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	f4 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	f5 = m.T0[f4].(func(*base.Module, int32, int32) int32)(m, ad, f3)
	a = m.M
	f6 = *(*int32)(unsafe.Add(a, uint32(l+16)))
	f7 = *(*int32)(unsafe.Add(a, uint32(l+20)))
	f8 = m.T0[f7].(func(*base.Module, int32, int32) int32)(m, ad, f6)
	a = m.M
	f9 = *(*int32)(unsafe.Add(a, uint32(l+24)))
	ga = *(*int32)(unsafe.Add(a, uint32(l+28)))
	gb = m.T0[ga].(func(*base.Module, int32, int32) int32)(m, ad, f9)
	a = m.M
	a5 = cI + cJ
	if ac&2147483644 != a5 {
		l = l + 32
		cI = a5
		goto bk
	}
	if cG == 0 {
		goto y
	}
	cK = a5
bj:
	ae = cH + cK<<3
	cL = cG
bl:
	gc = *(*int32)(unsafe.Add(a, uint32(ae)))
	gd = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	ge = m.T0[gd].(func(*base.Module, int32, int32) int32)(m, 0, gc)
	a = m.M
	cM = cL + -1
	if cM != 0 {
		ae = ae + 8
		cL = cM
		goto bl
	}
y:
	a6 = 0
	gf = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if gf == a6 {
		c = a6
		goto a
	}
	gg = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn2365(m, gg)
	a = m.M
	c = a6
	goto a
z:
	c1 = Fn4236(m, b+968, l6)
	a = m.M
	if c1 != 0 {
		goto aP
	}
	c2 = e + 1
	if c2 == h {
		goto aO
	}
	e = c2
	U = a8
	w = a9
	F = W
	G = A
	goto r
w:
	a8 = 1
	a9 = c0
	goto z
ba:
	cZ = e + 1
	if cZ != h {
		e = cZ
		U = 0
		w = a0
		F = W
		G = A
		goto r
	}
	an = a0
	goto e
A:
	if A <= e {
		goto bm
	}
	if e < f {
		c0 = af
		goto w
	}
	gh = *(*int32)(unsafe.Add(a, uint32(l5+e<<2)))
	if d != 0 {
		goto bn
	}
	cN = 16880401
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cN
	if d != 0 {
		goto bp
	}
	cO = 17063712
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gh
	cP = 1
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e + cP
	cQ = 0
	gi = *(*int32)(unsafe.Add(a, _consts[3]))
	gj = Fn4103(m, gi, 17035749, b+160)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if ag < cP {
		goto B
	}
	cR = ag & 3
	cS = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if uint32(ag) < 4 {
		cV = 0
		goto br
	}
	n = cS
	cT = 0
bs:
	ah = 0
	gk = *(*int32)(unsafe.Add(a, uint32(n)))
	cU = 4
	gl = *(*int32)(unsafe.Add(a, uint32(n+cU)))
	gm = m.T0[gl].(func(*base.Module, int32, int32) int32)(m, ah, gk)
	a = m.M
	gn = *(*int32)(unsafe.Add(a, uint32(n+8)))
	gp = *(*int32)(unsafe.Add(a, uint32(n+12)))
	gq = m.T0[gp].(func(*base.Module, int32, int32) int32)(m, ah, gn)
	a = m.M
	gr = *(*int32)(unsafe.Add(a, uint32(n+16)))
	gs = *(*int32)(unsafe.Add(a, uint32(n+20)))
	gt = m.T0[gs].(func(*base.Module, int32, int32) int32)(m, ah, gr)
	a = m.M
	gu = *(*int32)(unsafe.Add(a, uint32(n+24)))
	gv = *(*int32)(unsafe.Add(a, uint32(n+28)))
	gw = m.T0[gv].(func(*base.Module, int32, int32) int32)(m, ah, gu)
	a = m.M
	a7 = cT + cU
	if ag&2147483644 != a7 {
		n = n + 32
		cT = a7
		goto bs
	}
	if cR == 0 {
		goto B
	}
	cV = a7
br:
	ai = cS + cV<<3
	cW = cR
bt:
	gx = *(*int32)(unsafe.Add(a, uint32(ai)))
	gy = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	gz = m.T0[gy].(func(*base.Module, int32, int32) int32)(m, 0, gx)
	a = m.M
	cX = cW + -1
	if cX != 0 {
		ai = ai + 8
		cW = cX
		goto bt
	}
B:
	gA = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if gA == 0 {
		c = cQ
		goto a
	}
	gB = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn2365(m, gB)
	a = m.M
	c = cQ
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(b)+972)) = 0
	af = w
	goto A
a7:
	fG = base.B2i32(e < f)
	if e < f {
		goto C
	}
	if w == 0 {
		goto C
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l5+e<<2)))
	if l2 == 0 {
		goto bu
	}
	ch = b + 972
	H = Fn3052(m, aX)
	a = m.M
	if H != 0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = 0
	ck = -1
bw:
	if -1 < ck {
		goto bx
	}
	cl = 0
	fI = Fn4234(m, cl, b+244)
	a = m.M
	c = cl
	goto a
i:
	cs = 0
	ct = w - base.B2i32(J != cs)
	if J == cs {
		af = ct
		goto A
	}
	cu = J
	a0 = ct
	goto a9
bx:
	fM = *(*int32)(unsafe.Add(a, uint32(b)+972))
	J = fM
	goto i
bu:
	cm = 0
	cn = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if cn < 1 {
		ab = cm
		goto j
	}
	aY = l3 + 16
	co = cn
	aZ = T
by:
	fJ = *(*int32)(unsafe.Add(a, uint32(aY)))
	fK = Fn12685(m, aX)
	a = m.M
	fL = Fn3171(m, fJ, aX, fK)
	a = m.M
	if fL == 0 {
		goto bz
	}
	I = *(*int32)(unsafe.Add(a, uint32(aZ)))
	cp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cp {
		ab = I
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = cp + 1
	*(*int32)(unsafe.Add(a, uint32(b)+972)) = I
	J = I
	goto i
bv:
	fH = Fn1799(m, l2, H, ch)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ci {
		goto D
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cj
	if cj != 0 {
		goto D
	}
	Fn2144(m, H)
	a = m.M
D:
	ck = fH
	goto bw
j:
	*(*int32)(unsafe.Add(a, uint32(b)+972)) = ab
	J = ab
	goto i
bA:
	ab = cm
	goto j
bz:
	cq = 4
	cr = co + -1
	if cr != 0 {
		aY = aY + cq
		co = cr
		aZ = aZ + cq
		goto by
	}
	goto bA
bd:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = d
	a3 = g + 64
	fP = Fn4663(m, a3, 512, 17053347, g+48)
	a = m.M
	fQ = Fn12685(m, a3)
	a = m.M
	t = a3 + fQ
	goto be
bf:
	fV = Fn4663(m, t, cz, 16792816, 0)
	a = m.M
	fW = Fn12685(m, t)
	a = m.M
	K = t + fW
	goto h
bh:
	cF = 20162616
	goto bi
bm:
	if af == 0 {
		goto bB
	}
	a8 = 0
	a9 = af
	goto z
bn:
	cN = d
	goto bo
bp:
	cO = 17040221
	goto bq
bB:
	cY = 1
	gC = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if gC == 0 {
		c = cY
		goto a
	}
	gD = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn2365(m, gD)
	a = m.M
	c = cY
	goto a
aB:
	aj = f
	goto aC
aD:
	c5 = 17063712
	goto aE
aF:
	c6 = d
	goto aG
aH:
	c7 = 17040221
	goto aI
aJ:
	c8 = 16788966
	goto aK
g:
	bd = 1
	if an < bd {
		goto bC
	}
	if l1 <= f {
		goto k
	}
	if l2 == 0 {
		goto bD
	}
	be = l5 + f<<2
	bf = f
bE:
	g4 = *(*int32)(unsafe.Add(a, uint32(be)))
	dk = b + 972
	L = Fn3052(m, g4)
	a = m.M
	if L != 0 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = 0
	dn = -1
bG:
	if -1 < dn {
		goto bH
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if ao < 1 {
		goto E
	}
	do = ao & 3
	dp = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if uint32(ao) < 4 {
		ds = 0
		goto bI
	}
	p = dp
	dq = 0
bJ:
	ap = 0
	g6 = *(*int32)(unsafe.Add(a, uint32(p)))
	dr = 4
	g7 = *(*int32)(unsafe.Add(a, uint32(p+dr)))
	g8 = m.T0[g7].(func(*base.Module, int32, int32) int32)(m, ap, g6)
	a = m.M
	g9 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	ha = *(*int32)(unsafe.Add(a, uint32(p+12)))
	hb = m.T0[ha].(func(*base.Module, int32, int32) int32)(m, ap, g9)
	a = m.M
	hc = *(*int32)(unsafe.Add(a, uint32(p+16)))
	hd = *(*int32)(unsafe.Add(a, uint32(p+20)))
	he = m.T0[hd].(func(*base.Module, int32, int32) int32)(m, ap, hc)
	a = m.M
	hf = *(*int32)(unsafe.Add(a, uint32(p+24)))
	hg = *(*int32)(unsafe.Add(a, uint32(p+28)))
	hh = m.T0[hg].(func(*base.Module, int32, int32) int32)(m, ap, hf)
	a = m.M
	bg = dq + dr
	if ao&2147483644 != bg {
		p = p + 32
		dq = bg
		goto bJ
	}
	if do == 0 {
		goto E
	}
	ds = bg
bI:
	aq = dp + ds<<3
	dt = do
bK:
	hi = *(*int32)(unsafe.Add(a, uint32(aq)))
	hj = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	hk = m.T0[hj].(func(*base.Module, int32, int32) int32)(m, 0, hi)
	a = m.M
	du = dt + -1
	if du != 0 {
		aq = aq + 8
		dt = du
		goto bK
	}
E:
	hl = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if hl != 0 {
		goto F
	}
l:
	c = 0
	goto a
d:
	eX = 0
	iK = Fn4234(m, eX, b+244)
	a = m.M
	c = eX
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	dQ = l3 + 16
	if h <= f {
		goto bL
	}
bM:
	if l2 == 0 {
		goto bN
	}
	dR = 0
	hM = Fn1785(m, l2, b+236, b+240, dR, dR)
	a = m.M
	if hM == 0 {
		goto m
	}
	hN = *(*int32)(unsafe.Add(a, uint32(b)+240))
	dT = hN
bO:
	hO = *(*int32)(unsafe.Add(a, uint32(dT+4)))
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(hO+87))))
	if hP&16 == 0 {
		goto G
	}
	bm = l5 + f<<2
	dU = f
bP:
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+240))
	dV = *(*int32)(unsafe.Add(a, uint32(bm)))
	hR = Fn12685(m, dV)
	a = m.M
	hS = Fn3171(m, hQ, dV, hR)
	a = m.M
	if hS != 0 {
		goto bM
	}
	dW = dU + 1
	if h <= dW {
		goto H
	}
	bm = bm + 4
	dU = dW
	goto bP
F:
	hL = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn2365(m, hL)
	a = m.M
	c = 0
	goto a
I:
	dE = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dE {
		goto J
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dF
	if dF != 0 {
		goto J
	}
	Fn2144(m, at)
	a = m.M
J:
	hr = *(*int32)(unsafe.Add(a, uint32(l5+bj<<2)))
	if d != 0 {
		goto bQ
	}
	dG = 16880401
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dG
	if d != 0 {
		goto bS
	}
	dH = 17063712
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hr
	dI = 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bj + dI
	hs = 0
	ht = *(*int32)(unsafe.Add(a, _consts[3]))
	hu = Fn4103(m, ht, 17035518, b+96)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if au < dI {
		goto K
	}
	dJ = au & 3
	dK = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if uint32(au) < 4 {
		dN = hs
		goto bU
	}
	q = dK
	dL = 0
bV:
	av = 0
	hv = *(*int32)(unsafe.Add(a, uint32(q)))
	dM = 4
	hw = *(*int32)(unsafe.Add(a, uint32(q+dM)))
	hx = m.T0[hw].(func(*base.Module, int32, int32) int32)(m, av, hv)
	a = m.M
	hy = *(*int32)(unsafe.Add(a, uint32(q+8)))
	hz = *(*int32)(unsafe.Add(a, uint32(q+12)))
	hA = m.T0[hz].(func(*base.Module, int32, int32) int32)(m, av, hy)
	a = m.M
	hB = *(*int32)(unsafe.Add(a, uint32(q+16)))
	hC = *(*int32)(unsafe.Add(a, uint32(q+20)))
	hD = m.T0[hC].(func(*base.Module, int32, int32) int32)(m, av, hB)
	a = m.M
	hE = *(*int32)(unsafe.Add(a, uint32(q+24)))
	hF = *(*int32)(unsafe.Add(a, uint32(q+28)))
	hG = m.T0[hF].(func(*base.Module, int32, int32) int32)(m, av, hE)
	a = m.M
	bk = dL + dM
	if au&2147483644 != bk {
		q = q + 32
		dL = bk
		goto bV
	}
	if dJ == 0 {
		goto K
	}
	dN = bk
bU:
	aw = dK + dN<<3
	dO = dJ
bW:
	hH = *(*int32)(unsafe.Add(a, uint32(aw)))
	hI = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	hJ = m.T0[hI].(func(*base.Module, int32, int32) int32)(m, 0, hH)
	a = m.M
	dP = dO + -1
	if dP != 0 {
		aw = aw + 8
		dO = dP
		goto bW
	}
K:
	hK = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if hK == 0 {
		goto l
	}
	goto F
bD:
	ar = f
bX:
	dx = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if dx < 1 {
		goto L
	}
	dy = *(*int32)(unsafe.Add(a, uint32(l5+ar<<2)))
	bh = l3 + 16
	dz = dx
	bi = T
bY:
	ho = *(*int32)(unsafe.Add(a, uint32(bh)))
	hp = Fn12685(m, dy)
	a = m.M
	hq = Fn3171(m, ho, dy, hp)
	a = m.M
	if hq == 0 {
		goto bZ
	}
	as = *(*int32)(unsafe.Add(a, uint32(bi)))
	dA = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dA {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dA + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+972)) = as
	at = as
	bj = ar
	goto I
bC:
	hm = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if hm == 0 {
		c = bd
		goto a
	}
	hn = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn2365(m, hn)
	a = m.M
	c = bd
	goto a
bH:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+972))
	if dv != 0 {
		at = dv
		bj = bf
		goto I
	}
	dw = bf + 1
	if l1 != dw {
		be = be + 4
		bf = dw
		goto bE
	}
	goto k
bF:
	g5 = Fn1799(m, l2, L, dk)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dl {
		goto M
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dm
	if dm != 0 {
		goto M
	}
	Fn2144(m, L)
	a = m.M
M:
	dn = g5
	goto bG
L:
	dD = ar + 1
	if dD != l1 {
		ar = dD
		goto bX
	}
	goto k
bZ:
	dB = 4
	dC = dz + -1
	if dC != 0 {
		bh = bh + dB
		dz = dC
		bi = bi + dB
		goto bY
	}
	goto L
bQ:
	dG = d
	goto bR
bS:
	dH = 17040221
	goto bT
m:
	if d != 0 {
		goto b1
	}
	eV = 16879930
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eV
	if d != 0 {
		goto b3
	}
	eW = 17063712
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eW
	iG = 0
	iH = *(*int32)(unsafe.Add(a, _consts[3]))
	iI = Fn4103(m, iH, 16856559, b+80)
	a = m.M
	iJ = Fn4234(m, iG, b+244)
	a = m.M
	goto l
H:
	s = h - f
	if s != 0 {
		goto b5
	}
	i = 20309452
n:
	if i == 0 {
		goto d
	}
	if s < 1 {
		goto N
	}
	aC = 0
	eg = s
b6:
	eh = *(*int32)(unsafe.Add(a, uint32(aP+aC)))
	ei = Fn12685(m, eh)
	a = m.M
	if -1 < ei {
		goto b7
	}
	in = 0
	io = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4116(m, io, 16900328)
	a = m.M
	bq = in
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+972)) = bq
	if bq != 0 {
		goto b9
	}
	ek = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ek {
		goto d
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = el
	if el != 0 {
		goto d
	}
	Fn2144(m, i)
	a = m.M
	goto d
G:
	hX = 0
	hY = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, hY, 16839262)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if ax < 1 {
		goto O
	}
	d0 = ax & 3
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if uint32(ax) < 4 {
		d4 = hX
		goto ca
	}
	r = d1
	d2 = 0
cb:
	ay = 0
	hZ = *(*int32)(unsafe.Add(a, uint32(r)))
	d3 = 4
	h0 = *(*int32)(unsafe.Add(a, uint32(r+d3)))
	h1 = m.T0[h0].(func(*base.Module, int32, int32) int32)(m, ay, hZ)
	a = m.M
	h2 = *(*int32)(unsafe.Add(a, uint32(r+8)))
	h3 = *(*int32)(unsafe.Add(a, uint32(r+12)))
	h4 = m.T0[h3].(func(*base.Module, int32, int32) int32)(m, ay, h2)
	a = m.M
	h5 = *(*int32)(unsafe.Add(a, uint32(r+16)))
	h6 = *(*int32)(unsafe.Add(a, uint32(r+20)))
	h7 = m.T0[h6].(func(*base.Module, int32, int32) int32)(m, ay, h5)
	a = m.M
	h8 = *(*int32)(unsafe.Add(a, uint32(r+24)))
	h9 = *(*int32)(unsafe.Add(a, uint32(r+28)))
	ia = m.T0[h9].(func(*base.Module, int32, int32) int32)(m, ay, h8)
	a = m.M
	bn = d2 + d3
	if ax&2147483644 != bn {
		r = r + 32
		d2 = bn
		goto cb
	}
	if d0 == 0 {
		goto O
	}
	d4 = bn
ca:
	az = d1 + d4<<3
	d5 = d0
cc:
	ib = *(*int32)(unsafe.Add(a, uint32(az)))
	ic = *(*int32)(unsafe.Add(a, uint32(az+4)))
	id = m.T0[ic].(func(*base.Module, int32, int32) int32)(m, 0, ib)
	a = m.M
	d6 = d5 + -1
	if d6 != 0 {
		az = az + 8
		d5 = d6
		goto cc
	}
O:
	ie = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if ie == 0 {
		goto l
	}
	ig = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn2365(m, ig)
	a = m.M
	c = 0
	goto a
bL:
	if l2 == 0 {
		goto cd
	}
	dX = 0
	hT = Fn1785(m, l2, b+236, b+240, dX, dX)
	a = m.M
	if hT == 0 {
		goto m
	}
	hU = *(*int32)(unsafe.Add(a, uint32(b)+240))
	dZ = hU
ce:
	hV = *(*int32)(unsafe.Add(a, uint32(dZ+4)))
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(hV+87))))
	if hW&16 != 0 {
		goto H
	}
	goto G
bN:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if an <= bl {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bl + 1
	dS = *(*int32)(unsafe.Add(a, uint32(dQ+bl<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dS
	dT = dS
	goto bO
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 1
	dY = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dY
	dZ = dY
	goto ce
b5:
	if !(-1 < s) {
		Fn4147(m, 16960884, 40)
		a = m.M
		i = 0
		goto n
	}
	if 20 < uint32(s) {
		goto cf
	}
	ih = 0
	ii = *(*int32)(unsafe.Add(a, _consts[8]))
	aA = ii + s<<3
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[9])))
	if aB == ih {
		goto P
	}
	ij = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[9]))) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[10]))) = ik + -1
	Fn2197(m, aB)
	a = m.M
	bo = aB
cg:
	*(*int32)(unsafe.Add(a, uint32(bo+12))) = -1
	N = bo
ch:
	d9 = s << 2
	if d9 == 0 {
		goto ci
	}
	base.MemoryFill(m, N+16, int32(0), d9)
ci:
	ea = *(*int32)(unsafe.Add(a, _consts[8]))
	eb = *(*int32)(unsafe.Add(a, uint32(ea+3836)))
	ec = eb + 4
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	bp = N + -8
	*(*int32)(unsafe.Add(a, uint32(ed))) = bp
	ee = N + -4
	il = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = ed | il&3
	ef = ea + 3824
	im = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = im + 1
	*(*int32)(unsafe.Add(a, uint32(bp))) = eb
	*(*int32)(unsafe.Add(a, uint32(ec))) = bp
	i = N
	goto n
Q:
	i = 0
	goto n
cj:
	d8 = Fn4137(m)
	a = m.M
	if d8 != 0 {
		N = d8
		goto ch
	}
	goto Q
P:
	d7 = Fn4222(m, 20216096, s)
	a = m.M
	if d7 != 0 {
		bo = d7
		goto cg
	}
	goto Q
cf:
	if 536870907 < uint32(s) {
		goto cj
	}
	goto P
N:
	if i != 0 {
		goto ck
	}
	eo = 0
	ep = *(*int32)(unsafe.Add(a, _consts[6]))
	eq = *(*int32)(unsafe.Add(a, uint32(ep+88)))
	if eq == eo {
		goto cl
	}
	iu = *(*int32)(unsafe.Add(a, uint32(eq+4)))
	if iu != 0 {
		P = eo
		goto c
	}
cl:
	iv = 0
	iw = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, ep, iw, 16920368)
	a = m.M
	u = iv
R:
	ev = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ev {
		goto S
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ew
	if ew != 0 {
		goto S
	}
	Fn2144(m, i)
	a = m.M
S:
	if u != 0 {
		goto cm
	}
	ex = 0
	ix = Fn4234(m, ex, b+244)
	a = m.M
	c = ex
	goto a
b7:
	ej = 0
	ip = Fn3050(m, eh, ei, 1, ej, ej)
	a = m.M
	bq = ip
	goto b8
b9:
	iq = *(*int32)(unsafe.Add(a, _consts[8]))
	em = b + 972
	ir = *(*int32)(unsafe.Add(a, uint32(em)))
	is = Fn3053(m, iq, ir, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(em))) = is
	it = *(*int32)(unsafe.Add(a, uint32(b)+972))
	*(*int32)(unsafe.Add(a, uint32(i+aC+16))) = it
	en = eg + -1
	if en != 0 {
		aC = aC + 4
		eg = en
		goto b6
	}
	goto N
c:
	u = P
	goto R
ck:
	O = 0
	B = Fn1558(m, O)
	a = m.M
	if B == O {
		P = O
		goto c
	}
	aD = Fn1575(m, B, i)
	a = m.M
	if aD != 0 {
		goto cn
	}
	er = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < er {
		P = O
		goto c
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = es
	if es != 0 {
		P = O
		goto c
	}
	Fn2144(m, B)
	a = m.M
	u = 0
	goto R
cn:
	et = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < et {
		goto T
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eu
	if eu != 0 {
		goto T
	}
	Fn2144(m, aD)
	a = m.M
T:
	P = B
	goto c
cm:
	ey = *(*int32)(unsafe.Add(a, uint32(b)+240))
	iy = m.G0
	C = iy - 16
	m.G0 = C
	br = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if 749 < br {
		j = 0
		goto b
	}
	ez = Fn3114(m, ey, C+12)
	a = m.M
	if ez != 0 {
		goto co
	}
	j = 0
b:
	m.G0 = C + 16
	eO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eO {
		goto U
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eP
	if eP != 0 {
		goto U
	}
	Fn2144(m, u)
	a = m.M
U:
	if d != 0 {
		goto cp
	}
	bx = 17063712
cq:
	if d != 0 {
		goto cr
	}
	by = 16879930
cs:
	iC = 0
	eQ = *(*int32)(unsafe.Add(a, _consts[3]))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if j == iC {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	iD = Fn4103(m, eQ, 16996387, b+64)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eS {
		goto o
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eT
	if eT != 0 {
		goto o
	}
	Fn2144(m, j)
	a = m.M
o:
	eU = 0
	iF = Fn4234(m, eU, b+244)
	a = m.M
	c = eU
	goto a
co:
	Q = Fn2362(m, 160)
	a = m.M
	if Q == 0 {
		goto cu
	}
	eA = 0
	if !(eA < br) {
		Fn2365(m, Q)
		a = m.M
		j = eA
		goto b
	}
	eB = 0
	bs = eB
	R = eB
	eC = br
	D = 2147483647
cv:
	iA = *(*int32)(unsafe.Add(a, uint32(u+12)))
	bt = *(*int32)(unsafe.Add(a, uint32(iA+bs)))
	iB = Fn3166(m, ey, bt)
	a = m.M
	if iB != 0 {
		v = R
		bw = D
		goto V
	}
	eD = Fn3114(m, bt, C+8)
	a = m.M
	if eD == 0 {
		goto cw
	}
	eE = *(*int32)(unsafe.Add(a, uint32(C)+12))
	eF = *(*int32)(unsafe.Add(a, uint32(C)+8))
	eG = 6
	eH = base.I32_div_s((eF+eE)<<1+eG, eG)
	eI = D + -1
	if eH < eI {
		goto cx
	}
	bu = eI
cy:
	bv = Fn5261(m, ez, eE, eD, eF, bu, Q)
	a = m.M
	if bu < bv {
		v = R
		bw = D
		goto V
	}
	eJ = base.B2i32(R == 0) | base.B2i32(bv < D)
	if eJ != 0 {
		goto cz
	}
	eK = D
cA:
	if eJ != 0 {
		goto cB
	}
	eL = R
cC:
	v = eL
	bw = eK
V:
	eM = eC + -1
	if eM != 0 {
		bs = bs + 4
		R = v
		eC = eM
		D = bw
		goto cv
	}
	Fn2365(m, Q)
	a = m.M
	if v != 0 {
		goto cD
	}
	j = 0
	goto b
cu:
	iz = Fn4137(m)
	a = m.M
	j = iz
	goto b
cw:
	Fn2365(m, Q)
	a = m.M
	j = 0
	goto b
cx:
	bu = eH
	goto cy
cz:
	eK = bv
	goto cA
cB:
	eL = bt
	goto cC
cD:
	eN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eN {
		j = v
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = eN + 1
	j = v
	goto b
cp:
	bx = 17040221
	goto cq
cr:
	by = d
	goto cs
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = by
	iE = Fn4103(m, eQ, 17050237, b+48)
	a = m.M
	goto o
b1:
	eV = d
	goto b2
b3:
	eW = 17040221
	goto b4
}
func Fn4284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var X, cb, Y, z, Z, k, aa, ab, p, cc, ac, ad, A, ae, af, cd int32
	var ce, ag, ah, e, ai, cf, aj, ak, al, am, an, ao, B, ap, cg, aq int32
	var ar, ch, q, as, r, at, au, s, av, aw, ax, ay, t, h, az, aA int32
	var ci, aB, aC, C, aD, aE, cj, ck, aF, aG, b, aH, cl, aI, aJ, aK int32
	var aL, aM, aN, D, aO, cm, aP, cn, u, aQ, v, aR, aS, w, aT, aU int32
	var aV, E, aW, aX, aY, aZ, co, a0, a1, x, y, a2, a3, cp, a4, a5 int32
	var a6, cq, a7, a8, cr, i, F, cs, ct, a9, ba, l, bb, bc, g, bd int32
	var cu, be, bf, bg, bh, G, bi, cv, bj, bk, cw, bl, bm, bn, bo, H int32
	var I, bp, bq, J, br, cx, K, bs, L, bt, bu, bv, bw, cy, bx, cz int32
	var cA, j, N, cB, cC, by, bz, n, bA, bB, c, bC, cD, bD, bE, bF int32
	var bG, O, bH, cE, bI, bJ, cF, bK, bL, bM, P, bN, bO, Q, R, bP int32
	var cG, S, bQ, bR, bS, T, bT, bU, bV, cH, bW, U, cI, cJ, bX, bY int32
	var o, bZ, d, b0, b1, b2, b3, V, b4, cK, b5, b6, cL, b7, cM, b8 int32
	var W, b9, ca, f int32
	X = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if X == 20235928 {
		cb = Fn4285(m, l0, l1, l2, l3, l4, l5)
		a = m.M
		return cb
	}
	if X != 20235716 {
		goto k
	}
	Y = l1 + 5
	z = int32(uint32(l2)>>(uint(l1)%32)) & 31
	Z = *(*int32)(unsafe.Add(a, uint32(l0+z<<2+8)))
	if Z != 0 {
		goto l
	}
	k = Fn4285(m, 20309480, Y, l2, l3, l4, l5)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < aa {
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, _consts[11])) = ab
	if ab != 0 {
		goto b
	}
	Fn2144(m, 20309480)
	a = m.M
b:
	p = 0
	if k == p {
		f = p
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0+136)))
	ac = 20235716
	ad = 0
	A = *(*int32)(unsafe.Add(a, _consts[12]))
	ae = *(*int32)(unsafe.Add(a, _consts[13]))
	if A&4 == ad {
		ah = ae
		goto m
	}
	af = *(*int32)(unsafe.Add(a, _consts[14]))
	cd = *(*int32)(unsafe.Add(a, uint32(af+16)))
	ce = *(*int32)(unsafe.Add(a, uint32(af+12)))
	ag = cd + ce
	ah = ae + ag<<2 + (ag+3)&-4 + 4
m:
	e = Fn4221(m, ah, (int32(uint32(A)>>14)&1+base.B2i32(A&24 != ad))<<3)
	a = m.M
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = ac
	ai = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < ai {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = ai + 1
n:
	Fn2197(m, e)
	a = m.M
	cf = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if cf&4 == 0 {
		goto c
	}
	Fn1893(m, e, ac)
	a = m.M
c:
	if e == 0 {
		goto o
	}
	aj = 0
	ak = e + 8
	base.MemoryFill(m, ak, aj, int32(128))
	al = *(*int32)(unsafe.Add(a, _consts[8]))
	am = *(*int32)(unsafe.Add(a, uint32(al+3836)))
	an = am + 4
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	B = e + -8
	*(*int32)(unsafe.Add(a, uint32(ao))) = B
	ap = e + -4
	cg = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao | cg&3
	aq = 1
	*(*int32)(unsafe.Add(a, uint32(e+136))) = cc + aq
	ar = al + 3824
	ch = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = ch + aq
	*(*int32)(unsafe.Add(a, uint32(B))) = am
	*(*int32)(unsafe.Add(a, uint32(an))) = B
	q = aj
p:
	as = l0 + q
	r = *(*int32)(unsafe.Add(a, uint32(as+8)))
	if r == 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = at + 1
d:
	au = e + q
	*(*int32)(unsafe.Add(a, uint32(au+8))) = r
	s = *(*int32)(unsafe.Add(a, uint32(as+12)))
	if s == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = av + 1
e:
	*(*int32)(unsafe.Add(a, uint32(au+12))) = s
	aw = q + 8
	if aw != 128 {
		q = aw
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(ak+z<<2))) = k
	return e
a:
	return f
k:
	co = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if l2 != co {
		goto q
	}
	a0 = l0 + 8
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if a1 < 1 {
		a7 = a1
		a8 = l2
		goto r
	}
	x = 0
	y = x
	a2 = x
s:
	a3 = l0 + y
	cp = *(*int32)(unsafe.Add(a, uint32(a3+16)))
	a4 = Fn2162(m, l3, cp, 2)
	a = m.M
	if a4 < 0 {
		f = x
		goto a
	}
	if a4 == 1 {
		goto t
	}
	a5 = a2 + 2
	a6 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if a5 < a6 {
		y = y + 8
		a2 = a5
		goto s
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	a7 = a6
	a8 = cq
r:
	cr = 20236140
	i = a7 + 2
	if -1 < i {
		goto u
	}
	Fn4147(m, 16961392, 2056)
	a = m.M
	g = 0
v:
	if g != 0 {
		goto w
	}
	return 0
l:
	t = 0
	h = Fn4284(m, Z, Y, l2, l3, l4, l5)
	a = m.M
	if h == t {
		f = t
		goto a
	}
	if h != l0 {
		goto x
	}
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if az <= 1073741823 {
		goto y
	}
	return l0
o:
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ax {
		f = p
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ay
	if ay != 0 {
		f = p
		goto a
	}
	Fn2144(m, k)
	a = m.M
	return 0
x:
	ci = *(*int32)(unsafe.Add(a, uint32(l0+136)))
	aB = 20235716
	aC = 0
	C = *(*int32)(unsafe.Add(a, _consts[12]))
	aD = *(*int32)(unsafe.Add(a, _consts[13]))
	if C&4 == aC {
		aG = aD
		goto z
	}
	aE = *(*int32)(unsafe.Add(a, _consts[14]))
	cj = *(*int32)(unsafe.Add(a, uint32(aE+16)))
	ck = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	aF = cj + ck
	aG = aD + aF<<2 + (aF+3)&-4 + 4
z:
	b = Fn4221(m, aG, (int32(uint32(C)>>14)&1+base.B2i32(C&24 != aC))<<3)
	a = m.M
	if b == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = aB
	aH = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < aH {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = aH + 1
A:
	Fn2197(m, b)
	a = m.M
	cl = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if cl&4 == 0 {
		goto f
	}
	Fn1893(m, b, aB)
	a = m.M
f:
	if b == 0 {
		goto B
	}
	aI = 0
	aJ = b + 8
	base.MemoryFill(m, aJ, aI, int32(128))
	aK = *(*int32)(unsafe.Add(a, _consts[8]))
	aL = *(*int32)(unsafe.Add(a, uint32(aK+3836)))
	aM = aL + 4
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	D = b + -8
	*(*int32)(unsafe.Add(a, uint32(aN))) = D
	aO = b + -4
	cm = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aN | cm&3
	*(*int32)(unsafe.Add(a, uint32(b+136))) = ci
	aP = aK + 3824
	cn = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = cn + 1
	*(*int32)(unsafe.Add(a, uint32(D))) = aL
	*(*int32)(unsafe.Add(a, uint32(aM))) = D
	u = aI
C:
	aQ = l0 + u
	v = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	if v == 0 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aR {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aR + 1
g:
	aS = b + u
	*(*int32)(unsafe.Add(a, uint32(aS+8))) = v
	w = *(*int32)(unsafe.Add(a, uint32(aQ+12)))
	if w == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aT {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aT + 1
h:
	*(*int32)(unsafe.Add(a, uint32(aS+12))) = w
	aU = u + 8
	if aU != 128 {
		u = aU
		goto C
	}
	aV = aJ + z<<2
	E = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = h
	aW = *(*int32)(unsafe.Add(a, uint32(E)))
	if aW <= 1073741823 {
		goto D
	}
	return b
y:
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	if aA != 0 {
		return l0
	}
	Fn2144(m, h)
	a = m.M
	return l0
D:
	aZ = aW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aZ
	if aZ == 0 {
		goto E
	}
	return b
B:
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aX {
		f = t
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aY
	if aY != 0 {
		f = t
		goto a
	}
	Fn2144(m, h)
	a = m.M
	return 0
E:
	Fn2144(m, E)
	a = m.M
	return b
q:
	cH = 20235928
	bW = 2
	U = 0
	cI = *(*int32)(unsafe.Add(a, _consts[16]))
	cJ = *(*int32)(unsafe.Add(a, _consts[17]))
	bX = 3
	bY = *(*int32)(unsafe.Add(a, _consts[18]))
	o = Fn4221(m, (cI+cJ*bW+bX)&-4, (int32(uint32(bY)>>14)&1+base.B2i32(bY&24 != U))<<(uint(bX)%32))
	a = m.M
	if o == U {
		d = U
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(o+4))) = cH
	bZ = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < bZ {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = bZ + 1
G:
	Fn2197(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o+8))) = bW
	d = o
F:
	if d != 0 {
		goto H
	}
	return 0
t:
	cy = *(*int32)(unsafe.Add(a, uint32(a3+20)))
	if cy != l4 {
		goto I
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bx <= 1073741823 {
		goto J
	}
	return l0
w:
	if i < 1 {
		goto i
	}
	bd = i << 2
	if bd == 0 {
		goto i
	}
	base.MemoryFill(m, g+16, int32(0), bd)
i:
	cu = 0
	be = *(*int32)(unsafe.Add(a, _consts[8]))
	bf = *(*int32)(unsafe.Add(a, uint32(be+3836)))
	bg = bf + 4
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	G = g + -8
	*(*int32)(unsafe.Add(a, uint32(bh))) = G
	bi = g + -4
	cv = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bh | cv&3
	bj = 8
	*(*int32)(unsafe.Add(a, uint32(g+bj))) = i
	*(*int32)(unsafe.Add(a, uint32(g+12))) = a8
	bk = be + 3824
	cw = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = 1
	*(*int32)(unsafe.Add(a, uint32(bk))) = cw + bl
	*(*int32)(unsafe.Add(a, uint32(G))) = bf
	*(*int32)(unsafe.Add(a, uint32(bg))) = G
	bm = l0 + bj
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if bn < bl {
		bt = cu
		goto K
	}
	bo = 16
	H = l0 + bo
	I = g + bo
	bp = 0
	bq = bn
L:
	J = *(*int32)(unsafe.Add(a, uint32(H)))
	br = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < br {
		K = bq
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = br + 1
	cx = *(*int32)(unsafe.Add(a, uint32(bm)))
	K = cx
M:
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	bs = 4
	L = bp + 1
	if L < K {
		H = H + bs
		I = I + bs
		bp = L
		bq = K
		goto L
	}
	bt = L
K:
	bu = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < bu {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = bu + 1
N:
	bv = g + bt<<2
	*(*int32)(unsafe.Add(a, uint32(bv+16))) = l3
	bw = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < bw {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = bw + 1
O:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	*(*int32)(unsafe.Add(a, uint32(bv+20))) = l4
	return g
u:
	F = 0
	cs = *(*int32)(unsafe.Add(a, _consts[20]))
	ct = *(*int32)(unsafe.Add(a, _consts[14]))
	a9 = 3
	ba = *(*int32)(unsafe.Add(a, _consts[21]))
	l = Fn4221(m, (cs+ct*i+a9)&-4, (int32(uint32(ba)>>14)&1+base.B2i32(ba&24 != F))<<(uint(a9)%32))
	a = m.M
	if l == F {
		bc = F
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l+4))) = cr
	bb = *(*int32)(unsafe.Add(a, _consts[22]))
	if 1073741823 < bb {
		goto Q
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = bb + 1
Q:
	Fn2197(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l+8))) = i
	bc = l
P:
	g = bc
	goto v
I:
	cz = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	cA = 20236140
	j = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if -1 < j {
		goto R
	}
	Fn4147(m, 16961392, 2056)
	a = m.M
	c = 0
S:
	if c == 0 {
		f = x
		goto a
	}
	if j < 1 {
		goto j
	}
	bC = j << 2
	if bC == 0 {
		goto j
	}
	base.MemoryFill(m, c+16, int32(0), bC)
j:
	cD = 0
	bD = *(*int32)(unsafe.Add(a, _consts[8]))
	bE = *(*int32)(unsafe.Add(a, uint32(bD+3836)))
	bF = bE + 4
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	O = c + -8
	*(*int32)(unsafe.Add(a, uint32(bG))) = O
	bH = c + -4
	cE = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bG | cE&3
	bI = 8
	*(*int32)(unsafe.Add(a, uint32(c+bI))) = j
	*(*int32)(unsafe.Add(a, uint32(c+12))) = cz
	bJ = bD + 3824
	cF = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = 1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cF + bK
	*(*int32)(unsafe.Add(a, uint32(O))) = bE
	*(*int32)(unsafe.Add(a, uint32(bF))) = O
	bL = l0 + bI
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	if bM < bK {
		goto T
	}
	P = c + 16
	bN = cD
	bO = bM
	Q = l0 + 16
U:
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	bP = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bP {
		S = bO
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bP + 1
	cG = *(*int32)(unsafe.Add(a, uint32(bL)))
	S = cG
V:
	*(*int32)(unsafe.Add(a, uint32(P))) = R
	bQ = 4
	bR = bN + 1
	if bR < S {
		P = P + bQ
		bN = bR
		bO = S
		Q = Q + bQ
		goto U
	}
T:
	bS = c + y + 20
	T = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < bT {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = bT + 1
W:
	*(*int32)(unsafe.Add(a, uint32(bS))) = l4
	bU = *(*int32)(unsafe.Add(a, uint32(T)))
	if bU <= 1073741823 {
		goto X
	}
	return c
J:
	*(*int32)(unsafe.Add(a, uint32(l0))) = bx + 1
	return l0
R:
	N = 0
	cB = *(*int32)(unsafe.Add(a, _consts[20]))
	cC = *(*int32)(unsafe.Add(a, _consts[14]))
	by = 3
	bz = *(*int32)(unsafe.Add(a, _consts[21]))
	n = Fn4221(m, (cB+cC*j+by)&-4, (int32(uint32(bz)>>14)&1+base.B2i32(bz&24 != N))<<(uint(by)%32))
	a = m.M
	if n == N {
		bB = N
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(n+4))) = cA
	bA = *(*int32)(unsafe.Add(a, _consts[22]))
	if 1073741823 < bA {
		goto Z
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = bA + 1
Z:
	Fn2197(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n+8))) = j
	bB = n
Y:
	c = bB
	goto S
X:
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bV
	if bV != 0 {
		return c
	}
	Fn2144(m, T)
	a = m.M
	return c
H:
	*(*int64)(unsafe.Add(a, uint32(d+16))) = 0
	*(*int64)(unsafe.Add(a, uint32(d+8))) = 2
	b0 = *(*int32)(unsafe.Add(a, _consts[8]))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0+3836)))
	b2 = b1 + 4
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	V = d + -8
	*(*int32)(unsafe.Add(a, uint32(b3))) = V
	b4 = d + -4
	cK = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b3 | cK&3
	b5 = 12
	b6 = 1
	cL = *(*int32)(unsafe.Add(a, uint32(l0+b5)))
	*(*int32)(unsafe.Add(a, uint32(d+b5))) = b6 << (uint(int32(uint32(cL)>>(uint(l1)%32))) % 32)
	b7 = b0 + 3824
	cM = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = cM + b6
	*(*int32)(unsafe.Add(a, uint32(V))) = b1
	*(*int32)(unsafe.Add(a, uint32(b2))) = V
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < b8 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b8 + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(d+20))) = l0
	W = Fn4285(m, d, l1, l2, l3, l4, l5)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b9 {
		f = W
		goto a
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ca
	if ca != 0 {
		f = W
		goto a
	}
	Fn2144(m, d)
	a = m.M
	f = W
	goto a
}
func Fn4285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var dl, D, aa, aF, ab, aG, E, aH, aI, aJ, F, k, l, s, i, aK int32
	var aL, aM, n, dm, ac, dn, do, aN, aO, t, aP, aQ, f, aR, aS, aT int32
	var aU, aV, aW, ad, aX, dp, aY, dq, aZ, a0, a1, G, ae, H, a2, dr int32
	var I, a3, a4, a5, g, a6, a7, o, ds, af, dt, du, a8, a9, u, ba int32
	var bb, j, bc, bd, be, bf, bg, bh, ag, bi, dv, bj, dw, bk, bl, bm int32
	var J, ah, K, bn, dx, L, bo, r, bp, dy, bq, ai, br, bs, bt, aj int32
	var dz, bu, ak, dA, dB, bv, bw, v, bx, d, by, bz, bA, bB, bC, bD int32
	var al, bE, dC, bF, dD, bG, bH, bI, bJ, bK, w, bL, bM, bN, bO, bP int32
	var x, p, dE, am, dF, dG, bQ, bR, y, bS, bT, h, bU, bV, bW, bX int32
	var bY, bZ, an, b0, dH, b1, dI, b2, b3, b4, N, ao, O, b5, dJ, P int32
	var b6, b7, b8, ap, b9, ca, aq, cb, cc, dK, dL, cd, ce, c, cf, dM int32
	var ar, as, cg, ch, ci, cj, at, ck, dN, cl, cm, dO, cn, co, cp, cq int32
	var Q, au, R, dP, S, cr, av, cs, ct, cu, dQ, dR, cv, cw, cx, z int32
	var cy, cz, aw, cA, cB, cC, dS, A, ax, dT, dU, cD, cE, B, cF, cG int32
	var e, cH, cI, cJ, T, cK, cL, cM, cN, cO, ay, cP, dV, cQ, dW, cR int32
	var U, cS, V, W, cT, X, cU, cV, cW, cX, cY, cZ, c0, c1, c2, az int32
	var aA, aB, c3, Y, c4, dX, Z, c5, c6, c7, dY, C, c8, dZ, c9, da int32
	var aC, db, dc, dd, aD, de, df, q, dg, d0, dh, aE, di, dj, b int32
	var dk int64
	dl = m.G0
	D = dl - 16
	m.G0 = D
	aa = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aF = int32(uint32(l2) >> (uint(l1) % 32))
	ab = int32(1) << (uint(aF) % 32)
	aG = aa & int32(int64(ab)+int64(int32(-1)))
	E = base.I32_popcnt(aG)
	if aa&ab == 0 {
		goto u
	}
	aH = l0 + 16
	aI = 1
	aJ = E << (uint(aI) % 32)
	F = aJ | aI
	k = *(*int32)(unsafe.Add(a, uint32(aH+F<<2)))
	l = *(*int32)(unsafe.Add(a, uint32(aH+E<<3)))
	if l != 0 {
		goto v
	}
	s = 0
	i = Fn4284(m, k, l1+5, l2, l3, l4, l5)
	a = m.M
	if i == s {
		b = s
		goto a
	}
	if k != i {
		goto w
	}
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	if aL != 0 {
		goto e
	}
	Fn2144(m, i)
	a = m.M
e:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aM <= 1073741823 {
		goto x
	}
	b = l0
a:
	m.G0 = D + 16
	return b
b:
	dg = 12
	d0 = *(*int32)(unsafe.Add(a, uint32(l0+dg)))
	*(*int32)(unsafe.Add(a, uint32(q+dg))) = d0
	dh = q + F<<2 + 16
	aE = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = i
	di = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < di {
		b = q
		goto a
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dj
	if dj != 0 {
		b = q
		goto a
	}
	Fn2144(m, aE)
	a = m.M
	b = q
	goto a
c:
	c8 = 12
	dZ = *(*int32)(unsafe.Add(a, uint32(l0+c8)))
	*(*int32)(unsafe.Add(a, uint32(C+c8))) = dZ
	c9 = C + 16
	da = c9 + aJ<<2
	aC = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(da))) = 0
	db = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < db {
		goto f
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dc
	if dc != 0 {
		goto f
	}
	Fn2144(m, aC)
	a = m.M
f:
	dd = c9 + F<<2
	aD = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = x
	de = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < de {
		goto g
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = df
	if df != 0 {
		goto g
	}
	Fn2144(m, aD)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	b = C
	goto a
u:
	ap = base.I32_popcnt(aa)
	if uint32(ap) < 16 {
		goto y
	}
	b9 = 20235716
	ca = 0
	aq = *(*int32)(unsafe.Add(a, _consts[12]))
	cb = *(*int32)(unsafe.Add(a, _consts[13]))
	if aq&4 == ca {
		ce = cb
		goto z
	}
	cc = *(*int32)(unsafe.Add(a, _consts[14]))
	dK = *(*int32)(unsafe.Add(a, uint32(cc+16)))
	dL = *(*int32)(unsafe.Add(a, uint32(cc+12)))
	cd = dK + dL
	ce = cb + cd<<2 + (cd+3)&-4 + 4
z:
	c = Fn4221(m, ce, (int32(uint32(aq)>>14)&1+base.B2i32(aq&24 != ca))<<3)
	a = m.M
	if c == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = b9
	cf = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < cf {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = cf + 1
A:
	Fn2197(m, c)
	a = m.M
	dM = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if dM&4 == 0 {
		goto h
	}
	Fn1893(m, c, b9)
	a = m.M
h:
	if c != 0 {
		goto B
	}
	b = 0
	goto a
v:
	g = 0
	a6 = Fn2162(m, l3, l, 2)
	a = m.M
	if a6 < g {
		b = g
		goto a
	}
	if a6 != 1 {
		goto C
	}
	if l4 != k {
		goto D
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a7 <= 1073741823 {
		goto E
	}
	b = l0
	goto a
w:
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if n != 0 {
		goto F
	}
	q = 20309480
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(l0))) = aM + 1
	b = l0
	goto a
F:
	dm = 20235928
	if -1 < n {
		goto G
	}
	Fn4147(m, 16961392, 2056)
	a = m.M
	f = 0
H:
	if f == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f+8))) = n
	if n < 1 {
		goto i
	}
	aR = n << 2
	if aR == 0 {
		goto i
	}
	base.MemoryFill(m, f+16, int32(0), aR)
i:
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[8]))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+3836)))
	aV = aU + 4
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	ad = f + -8
	*(*int32)(unsafe.Add(a, uint32(aW))) = ad
	aX = f + -4
	dp = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aW | dp&3
	*(*int32)(unsafe.Add(a, uint32(f+12))) = aS
	aY = aT + 3824
	dq = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = 1
	*(*int32)(unsafe.Add(a, uint32(aY))) = dq + aZ
	*(*int32)(unsafe.Add(a, uint32(ad))) = aU
	*(*int32)(unsafe.Add(a, uint32(aV))) = ad
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aZ <= a0 {
		goto J
	}
	q = f
	goto b
I:
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a4 {
		b = s
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a5
	if a5 != 0 {
		b = s
		goto a
	}
	Fn2144(m, i)
	a = m.M
	b = s
	goto a
G:
	ac = 0
	dn = *(*int32)(unsafe.Add(a, _consts[16]))
	do = *(*int32)(unsafe.Add(a, _consts[17]))
	aN = 3
	aO = *(*int32)(unsafe.Add(a, _consts[18]))
	t = Fn4221(m, (dn+do*n+aN)&-4, (int32(uint32(aO)>>14)&1+base.B2i32(aO&24 != ac))<<(uint(aN)%32))
	a = m.M
	if t == ac {
		aQ = ac
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(t+4))) = dm
	aP = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < aP {
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = aP + 1
L:
	Fn2197(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t+8))) = n
	aQ = t
K:
	f = aQ
	goto H
J:
	a1 = aS
	G = 16
	ae = a0
M:
	H = *(*int32)(unsafe.Add(a, uint32(l0+G)))
	if H == 0 {
		I = ae
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a2 {
		I = ae
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a2 + 1
	dr = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	I = dr
j:
	*(*int32)(unsafe.Add(a, uint32(f+G))) = H
	a3 = a1 + 1
	if a3 < I {
		a1 = a3
		G = G + 4
		ae = I
		goto M
	}
	q = f
	goto b
C:
	aj = Fn2165(m, l)
	a = m.M
	if aj == -1 {
		b = g
		goto a
	}
	if aj != l2 {
		goto N
	}
	dz = 20236140
	bu = 4
	ak = 0
	dA = *(*int32)(unsafe.Add(a, _consts[20]))
	dB = *(*int32)(unsafe.Add(a, _consts[14]))
	bv = 3
	bw = *(*int32)(unsafe.Add(a, _consts[21]))
	v = Fn4221(m, (dA+dB*bu+bv)&-4, (int32(uint32(bw)>>14)&1+base.B2i32(bw&24 != ak))<<(uint(bv)%32))
	a = m.M
	if v == ak {
		d = ak
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(v+4))) = dz
	bx = *(*int32)(unsafe.Add(a, _consts[22]))
	if 1073741823 < bx {
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = bx + 1
P:
	Fn2197(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v+8))) = bu
	d = v
O:
	if d == 0 {
		b = g
		goto a
	}
	dk = 0
	*(*int64)(unsafe.Add(a, uint32(d+24))) = dk
	by = d + 16
	*(*int64)(unsafe.Add(a, uint32(by))) = dk
	bz = *(*int32)(unsafe.Add(a, _consts[8]))
	bA = *(*int32)(unsafe.Add(a, uint32(bz+3836)))
	bB = 4
	bC = bA + bB
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	al = d + -8
	*(*int32)(unsafe.Add(a, uint32(bD))) = al
	bE = d + -4
	dC = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bD | dC&3
	*(*int32)(unsafe.Add(a, uint32(d+12))) = l2
	*(*int32)(unsafe.Add(a, uint32(d+8))) = bB
	bF = bz + 3824
	dD = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = dD + 1
	*(*int32)(unsafe.Add(a, uint32(al))) = bA
	*(*int32)(unsafe.Add(a, uint32(bC))) = al
	bG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bG {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bG + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(by))) = l
	bH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bH {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bH + 1
R:
	*(*int32)(unsafe.Add(a, uint32(d+20))) = k
	bI = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < bI {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = bI + 1
S:
	*(*int32)(unsafe.Add(a, uint32(d+24))) = l3
	bJ = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < bJ {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = bJ + 1
T:
	*(*int32)(unsafe.Add(a, uint32(d+28))) = l4
	x = d
U:
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if p != 0 {
		goto V
	}
	C = 20309480
	goto c
D:
	o = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if o != 0 {
		goto W
	}
	r = 20309480
X:
	bp = 12
	dy = *(*int32)(unsafe.Add(a, uint32(l0+bp)))
	*(*int32)(unsafe.Add(a, uint32(r+bp))) = dy
	bq = r + F<<2 + 16
	ai = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < br {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = br + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(bq))) = l4
	bs = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bs {
		b = r
		goto a
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bt
	if bt != 0 {
		b = r
		goto a
	}
	Fn2144(m, ai)
	a = m.M
	b = r
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(l0))) = a7 + 1
	b = l0
	goto a
W:
	ds = 20235928
	if -1 < o {
		goto Z
	}
	Fn4147(m, 16961392, 2056)
	a = m.M
	j = 0
aa:
	if j == 0 {
		b = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j+8))) = o
	if o < 1 {
		goto k
	}
	bc = o << 2
	if bc == 0 {
		goto k
	}
	base.MemoryFill(m, j+16, int32(0), bc)
k:
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[8]))
	bf = *(*int32)(unsafe.Add(a, uint32(be+3836)))
	bg = bf + 4
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	ag = j + -8
	*(*int32)(unsafe.Add(a, uint32(bh))) = ag
	bi = j + -4
	dv = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bh | dv&3
	*(*int32)(unsafe.Add(a, uint32(j+12))) = bd
	bj = be + 3824
	dw = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = 1
	*(*int32)(unsafe.Add(a, uint32(bj))) = dw + bk
	*(*int32)(unsafe.Add(a, uint32(ag))) = bf
	*(*int32)(unsafe.Add(a, uint32(bg))) = ag
	bl = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if bl < bk {
		goto ab
	}
	bm = bd
	J = 16
	ah = bl
ac:
	K = *(*int32)(unsafe.Add(a, uint32(l0+J)))
	if K == 0 {
		L = ah
		goto l
	}
	bn = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bn {
		L = ah
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bn + 1
	dx = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	L = dx
l:
	*(*int32)(unsafe.Add(a, uint32(j+J))) = K
	bo = bm + 1
	if bo < L {
		bm = bo
		J = J + 4
		ah = L
		goto ac
	}
ab:
	r = j
	goto X
Z:
	af = 0
	dt = *(*int32)(unsafe.Add(a, _consts[16]))
	du = *(*int32)(unsafe.Add(a, _consts[17]))
	a8 = 3
	a9 = *(*int32)(unsafe.Add(a, _consts[18]))
	u = Fn4221(m, (dt+du*o+a8)&-4, (int32(uint32(a9)>>14)&1+base.B2i32(a9&24 != af))<<(uint(a8)%32))
	a = m.M
	if u == af {
		bb = af
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(u+4))) = ds
	ba = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < ba {
		goto ae
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = ba + 1
ae:
	Fn2197(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u+8))) = o
	bb = u
ad:
	j = bb
	goto aa
N:
	bK = l1 + 5
	w = Fn4284(m, 20309480, bK, aj, l, k, D+12)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < bL {
		goto m
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, _consts[11])) = bM
	if bM != 0 {
		goto m
	}
	Fn2144(m, 20309480)
	a = m.M
m:
	if w == 0 {
		b = g
		goto a
	}
	bN = Fn4284(m, w, bK, l2, l3, l4, D+12)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bO {
		goto n
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bP
	if bP != 0 {
		goto n
	}
	Fn2144(m, w)
	a = m.M
n:
	if bN == 0 {
		b = g
		goto a
	}
	x = bN
	goto U
V:
	dE = 20235928
	if -1 < p {
		goto af
	}
	Fn4147(m, 16961392, 2056)
	a = m.M
	h = 0
ag:
	if h == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(h+8))) = p
	if p < 1 {
		goto o
	}
	bU = p << 2
	if bU == 0 {
		goto o
	}
	base.MemoryFill(m, h+16, int32(0), bU)
o:
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[8]))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+3836)))
	bY = bX + 4
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	an = h + -8
	*(*int32)(unsafe.Add(a, uint32(bZ))) = an
	b0 = h + -4
	dH = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = bZ | dH&3
	*(*int32)(unsafe.Add(a, uint32(h+12))) = bV
	b1 = bW + 3824
	dI = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = 1
	*(*int32)(unsafe.Add(a, uint32(b1))) = dI + b2
	*(*int32)(unsafe.Add(a, uint32(an))) = bX
	*(*int32)(unsafe.Add(a, uint32(bY))) = an
	b3 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b2 <= b3 {
		goto ai
	}
	C = h
	goto c
ah:
	b7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b7 {
		b = g
		goto a
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b8
	if b8 != 0 {
		b = g
		goto a
	}
	Fn2144(m, x)
	a = m.M
	b = g
	goto a
af:
	am = 0
	dF = *(*int32)(unsafe.Add(a, _consts[16]))
	dG = *(*int32)(unsafe.Add(a, _consts[17]))
	bQ = 3
	bR = *(*int32)(unsafe.Add(a, _consts[18]))
	y = Fn4221(m, (dF+dG*p+bQ)&-4, (int32(uint32(bR)>>14)&1+base.B2i32(bR&24 != am))<<(uint(bQ)%32))
	a = m.M
	if y == am {
		bT = am
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(y+4))) = dE
	bS = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < bS {
		goto ak
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = bS + 1
ak:
	Fn2197(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y+8))) = p
	bT = y
aj:
	h = bT
	goto ag
ai:
	b4 = bV
	N = 16
	ao = b3
al:
	O = *(*int32)(unsafe.Add(a, uint32(l0+N)))
	if O == 0 {
		P = ao
		goto p
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b5 {
		P = ao
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = b5 + 1
	dJ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	P = dJ
p:
	*(*int32)(unsafe.Add(a, uint32(h+N))) = O
	b6 = b4 + 1
	if b6 < P {
		b4 = b6
		N = N + 4
		ao = P
		goto al
	}
	C = h
	goto c
y:
	cC = 1
	*(*int32)(unsafe.Add(a, uint32(l5))) = cC
	dS = 20235928
	A = ap<<(uint(cC)%32) + 2
	if -1 < A {
		goto am
	}
	Fn4147(m, 16961392, 2056)
	a = m.M
	e = 0
an:
	if e != 0 {
		goto ao
	}
	b = 0
	goto a
B:
	ar = 0
	as = c + 8
	base.MemoryFill(m, as, ar, int32(128))
	cg = *(*int32)(unsafe.Add(a, _consts[8]))
	ch = *(*int32)(unsafe.Add(a, uint32(cg+3836)))
	ci = ch + 4
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	at = c + -8
	*(*int32)(unsafe.Add(a, uint32(cj))) = at
	ck = c + -4
	dN = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cj | dN&3
	cl = 1
	*(*int32)(unsafe.Add(a, uint32(c+136))) = ap + cl
	cm = cg + 3824
	dO = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = dO + cl
	*(*int32)(unsafe.Add(a, uint32(at))) = ch
	*(*int32)(unsafe.Add(a, uint32(ci))) = at
	cn = 20309480
	co = l1 + 5
	cp = Fn4284(m, cn, co, l2, l3, l4, l5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as+aF&31<<2))) = cp
	if cp == ar {
		z = ar
		goto d
	}
	cq = 0
	Q = cq
	au = cq
	R = as
ap:
	dP = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if int32(uint32(dP)>>(uint(au)%32))&1 == 0 {
		cw = Q
		goto aq
	}
	S = l0 + 16 + Q<<2
	cr = *(*int32)(unsafe.Add(a, uint32(S)))
	if cr != 0 {
		goto ar
	}
	av = *(*int32)(unsafe.Add(a, uint32(S+4)))
	cs = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cs {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = cs + 1
as:
	*(*int32)(unsafe.Add(a, uint32(R))) = av
at:
	cw = Q + 2
aq:
	cx = au + 1
	if cx != 32 {
		Q = cw
		au = cx
		R = R + 4
		goto ap
	}
	z = c
d:
	cy = *(*int32)(unsafe.Add(a, _consts[11]))
	if 1073741823 < cy {
		goto q
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, _consts[11])) = cz
	if cz != 0 {
		goto q
	}
	Fn2144(m, 20309480)
	a = m.M
q:
	if z != 0 {
		b = z
		goto a
	}
	aw = 0
	cA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cA {
		b = aw
		goto a
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cB
	if cB != 0 {
		b = aw
		goto a
	}
	Fn2144(m, c)
	a = m.M
	b = aw
	goto a
ar:
	ct = 0
	cu = Fn2165(m, cr)
	a = m.M
	if cu == -1 {
		z = ct
		goto d
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(S)))
	dR = *(*int32)(unsafe.Add(a, uint32(S+4)))
	cv = Fn4284(m, cn, co, cu, dQ, dR, l5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R))) = cv
	if cv == 0 {
		z = ct
		goto d
	}
	goto at
ao:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = A
	cH = e + 16
	cI = A << 2
	if cI == 0 {
		goto au
	}
	base.MemoryFill(m, cH, int32(0), cI)
au:
	cJ = 1
	T = E << (uint(cJ) % 32)
	cK = 0
	cL = *(*int32)(unsafe.Add(a, _consts[8]))
	cM = *(*int32)(unsafe.Add(a, uint32(cL+3836)))
	cN = cM + 4
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	ay = e + -8
	*(*int32)(unsafe.Add(a, uint32(cO))) = ay
	cP = e + -4
	dV = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cO | dV&3
	*(*int32)(unsafe.Add(a, uint32(e+12))) = cK
	cQ = cL + 3824
	dW = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = dW + cJ
	*(*int32)(unsafe.Add(a, uint32(ay))) = cM
	*(*int32)(unsafe.Add(a, uint32(cN))) = ay
	if aG == cK {
		goto av
	}
	cR = 20
	U = e + cR
	cS = T
	V = l0 + cR
aw:
	W = *(*int32)(unsafe.Add(a, uint32(V+-4)))
	if W == 0 {
		goto r
	}
	cT = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cT {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cT + 1
r:
	*(*int32)(unsafe.Add(a, uint32(U+-4))) = W
	X = *(*int32)(unsafe.Add(a, uint32(V)))
	if X == 0 {
		goto s
	}
	cU = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cU {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cU + 1
s:
	*(*int32)(unsafe.Add(a, uint32(U))) = X
	cV = 8
	cW = cS + -2
	if cW != 0 {
		U = U + cV
		cS = cW
		V = V + cV
		goto aw
	}
av:
	cX = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < cX {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = cX + 1
ax:
	cY = cH + T<<2
	*(*int32)(unsafe.Add(a, uint32(cY))) = l3
	cZ = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < cZ {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = cZ + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(cY+4))) = l4
	c0 = l0 + 8
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if uint32(c1) <= uint32(T) {
		goto az
	}
	c2 = E << 3
	az = c2 + e + 24
	aA = c1
	aB = c2 + l0 + 16
	c3 = T
aA:
	Y = *(*int32)(unsafe.Add(a, uint32(aB)))
	if Y == 0 {
		Z = aA
		goto t
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c4 {
		Z = aA
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = c4 + 1
	dX = *(*int32)(unsafe.Add(a, uint32(c0)))
	Z = dX
t:
	*(*int32)(unsafe.Add(a, uint32(az))) = Y
	c5 = 4
	c6 = c3 + 1
	if uint32(c6) < uint32(Z) {
		az = az + c5
		aA = Z
		aB = aB + c5
		c3 = c6
		goto aA
	}
az:
	c7 = 12
	dY = *(*int32)(unsafe.Add(a, uint32(l0+c7)))
	*(*int32)(unsafe.Add(a, uint32(e+c7))) = int32(int64(dY) | int64(ab))
	b = e
	goto a
am:
	ax = 0
	dT = *(*int32)(unsafe.Add(a, _consts[16]))
	dU = *(*int32)(unsafe.Add(a, _consts[17]))
	cD = 3
	cE = *(*int32)(unsafe.Add(a, _consts[18]))
	B = Fn4221(m, (dT+dU*A+cD)&-4, (int32(uint32(cE)>>14)&1+base.B2i32(cE&24 != ax))<<(uint(cD)%32))
	a = m.M
	if B == ax {
		cG = ax
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(B+4))) = dS
	cF = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < cF {
		goto aC
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = cF + 1
aC:
	Fn2197(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B+8))) = A
	cG = B
aB:
	e = cG
	goto an
}
func Fn4735(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, d, a int32
	c = *(*int32)(unsafe.Add(b, _consts[23]))
	if c != 0 {
		a = 1
	} else {
		d = *(*int32)(unsafe.Add(b, uint32(l0+3724)))
		a = base.B2i32(d != 0)
	}
	return a
}
func Fn8921(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ew, b, am, cG, aK, d, ex, ey, cH, bw, ez, eA, eB, eC, aN, cI int32
	var cJ, eD, eE, eF, eG, bx, cK, eH, cL, e, eI, aO, by, cM, bz, bA int32
	var bB, eJ, a3, eK, aP, cN, cO, bX, bY, cP, cQ, cR, bZ, cS, eL, cT int32
	var b0, b1, a4, eM, eN, f, b2, cU, b3, eO, eP, cV, eQ, a5, eR, cW int32
	var cX, eS, aQ, b4, eT, eU, eV, eW, cY, cZ, aR, eX, c0, eY, c1, b5 int32
	var c2, c3, eZ, aS, e0, b6, bC, e1, e2, e3, bD, c4, e4, e5, e6, c5 int32
	var e7, e8, aL, c6, c7, e9, fa, fb, fc, c8, b7, a6, fd, aT, b8, fe int32
	var ff, fg, fh, c9, da, aU, fi, db, fj, dc, b9, dd, de, fk, aV, fl int32
	var ca, bE, fm, fn, fo, bF, df, fp, bG, dg, dh, di, c, dj, au, bH int32
	var fq, a7, fr, aW, dk, cb, cc, dl, dm, dn, cd, do, fs, dp, ce, cf int32
	var a8, ft, fu, fv, av, cg, dq, ch, fw, fx, dr, fy, a9, ds, dt, ci int32
	var fz, cj, du, bI, dv, fA, dw, bJ, ba, fB, aX, ck, fC, fD, fE, fF int32
	var dx, dy, aY, fG, dz, fH, dA, cl, dB, dC, fI, aZ, fJ, cm, bK, fK int32
	var fL, fM, a0, bL, dD, aM, fN, fO, a1, fP, fQ, dE, fR, fS, a2, fT int32
	var bM, fU, fV, fW, fX, dF, bN, cn, fY, fZ, co, f0, cp, dG, bO, dH int32
	var f1, dI, bP, f2, dJ, f3, dK, bQ, dL, dM, cq, f4, cr, dN, bR, dO int32
	var f5, dP, bS, dQ, dR, dS, f6, cs, dT, dU, bT, f7, f8, ct, dV, bU int32
	var dW, f9, dX, dY, ga, cu, dZ, d0, bV, gb, d1, gc, cv, d2, bW, d3 int32
	var gd, d4 int32
	var ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu int64
	var d5, gv, gw, gx, gy, gz, cw, d6, d7, d8, gA, gB, d9, gC, gD, gE int64
	var gF, gG, cx, ea, eb, ec, gH, gI, gJ, gK, gL, gM, gN, gO, bb, bc int64
	var g, h, i, j, k, l, n, aw, o, an, ax, ed, cy, ee, bd, ef int64
	var gP, gQ, gR, gS, gT, cz, eg, eh, ei, gU, gV, gW, gX, gY, be, bf int64
	var p, q, r, s, t, u, v, ay, w, ao, az, ej, cA, ek, bg, bh int64
	var bi, x, y, z, A, B, C, D, aA, E, ap, aB, el, cB, em, bj int64
	var gZ, g0, g1, g2, bk, en, bl, F, G, H, I, J, K, L, aC, N int64
	var aq, aD, eo, cC, ep, bm, bn, bo, O, P, Q, R, S, T, U, aE int64
	var V, ar, aF, eq, cD, er, bp, bq, br, W, X, Y, Z, aa, ab, ac int64
	var aG, ad, as, aH, es, cE, et, bs, bt, bu, ae, af, ag, ah, ai, aj int64
	var ak, aI, al, at, aJ, eu, cF, ev, bv int64
	_, _, _, _, _ = eY, e4, fj, fH, fN
	ew = m.G0
	b = ew - 240
	m.G0 = b
	am = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	cG = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	if l1 != 0 {
		goto n
	}
	if l2 != 0 {
		goto n
	}
	if cG != 0 {
		goto n
	}
	if am == 0 {
		goto O
	}
n:
	aK = *(*int32)(unsafe.Add(a, uint32(l3)))
	d = Fn2165(m, aK)
	a = m.M
	if d != -1 {
		goto P
	}
	ex = 0
	ey = *(*int32)(unsafe.Add(a, _consts[6]))
	cH = ey + 88
	bw = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = ex
	if bw == 0 {
		goto Q
	}
	ez = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	eA = *(*int32)(unsafe.Add(a, _consts[24]))
	if eA == 2 {
		goto R
	}
	eB = 0
	eC = m.G0
	aN = eC - 16
	m.G0 = aN
	cI = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = eB
	cJ = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = cJ
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = cI
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = b + 239
	eD = *(*int32)(unsafe.Add(a, _consts[24]))
	if eD != 2 {
		goto S
	}
	Fn4273(m, cJ)
	a = m.M
	eE = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = cI
	eF = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if eF == eE {
		goto A
	}
	Fn8563(m)
	a = m.M
A:
	m.G0 = aN + 16
R:
	eG = *(*int32)(unsafe.Add(a, _consts[27]))
	if ez == eG {
		goto T
	}
	bx = b + 200
	cK = 0
	eH = m.G0
	cL = 48
	e = eH - cL
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = bw
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(cK)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(cK)
	eI = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(eI)
	Fn11411(m, e+36, e+47)
	a = m.M
	ge = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(bx)+24)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(bx)+16)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(bx)+8)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(bx))) = gh
	m.G0 = e + cL
U:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	bz = b + 200
	gi = *(*int64)(unsafe.Add(a, uint32(bz)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(bz)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(bz)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(bz)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gl
a:
	m.G0 = b + 240
	return
b:
	if cG == 0 {
		goto e
	}
	dj = l4 + 160
	au = *(*int32)(unsafe.Add(a, uint32(dj)))
	if au == 20198636 {
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(au)+4))
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+87)))
	if fq&32 != 0 {
		goto V
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[28]))
	if 1073741823 < a7 {
		aW = bH
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = a7 + 1
	if a7 == 1073741823 {
		aW = bH
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = a7
	if a7 != 0 {
		aW = bH
		goto o
	}
	Fn2144(m, 20190240)
	a = m.M
	fr = *(*int32)(unsafe.Add(a, uint32(au)+4))
	aW = fr
o:
	if aW == 20213584 {
		goto B
	}
	dk = 20213584
	cb = *(*int32)(unsafe.Add(a, uint32(aW+172)))
	if cb != 0 {
		goto W
	}
	cc = aW
X:
	if cc != dk {
		goto Y
	}
	cf = 1
C:
	if cf != 0 {
		goto B
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[29]))
	if 1073741824 <= a8 {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = a8 + 1
	if a8 == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = a8
	if a8 != 0 {
		goto p
	}
	Fn2144(m, 20213584)
	a = m.M
p:
	Fn9146(m, b+152, dj, l3)
	a = m.M
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if ft == 0 {
		goto Z
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gK
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
c:
	if c == 0 {
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dR {
		goto a
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dS
	if dS != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
aa:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn8570(m, bw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	bA = 0
	if am == bA {
		c = bA
		goto b
	}
	if am == 20198636 {
		c = bA
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(am)+4))
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+87)))
	if eJ&32 != 0 {
		goto ab
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[28]))
	if 1073741823 < a3 {
		aP = bB
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = a3 + 1
	if a3 == 1073741823 {
		aP = bB
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = a3
	if a3 != 0 {
		aP = bB
		goto q
	}
	Fn2144(m, 20190240)
	a = m.M
	eK = *(*int32)(unsafe.Add(a, uint32(am)+4))
	aP = eK
q:
	cN = l4 + 164
	if aP == 20213584 {
		goto D
	}
	cO = 20213584
	bX = *(*int32)(unsafe.Add(a, uint32(aP+172)))
	if bX != 0 {
		goto ac
	}
	bY = aP
ad:
	if bY != cO {
		goto ae
	}
	b1 = 1
E:
	if b1 != 0 {
		goto D
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[29]))
	if 1073741824 <= a4 {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = a4 + 1
	if a4 == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = a4
	if a4 != 0 {
		goto r
	}
	Fn2144(m, 20213584)
	a = m.M
r:
	Fn9146(m, b+80, cN, l3)
	a = m.M
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if eM == 0 {
		goto af
	}
	gm = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gq
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
Q:
	aO = b + 200
	by = Fn12722(m, 8)
	a = m.M
	if by != 0 {
		goto ag
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
S:
	Fn11406(m, aN+4)
	a = m.M
	goto A
ag:
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(by))) = 19765396
	cM = 0
	*(*uint8)(unsafe.Add(a, uint32(aO)+28)) = uint8(cM)
	*(*int32)(unsafe.Add(a, uint32(aO)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(aO)+20)) = by
	*(*int32)(unsafe.Add(a, uint32(aO)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(aO)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(cM)
	goto U
af:
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+81)))
	switch fp {
	case 0:
		c = 0
		goto b
	default:
	case 2:
		goto ah
	}
	di = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = di
	*(*int32)(unsafe.Add(a, uint32(l0))) = di
	goto a
D:
	eS = m.G0
	aQ = eS - 16
	m.G0 = aQ
	b4 = *(*int32)(unsafe.Add(a, uint32(am+4)))
	if b4 == 20213584 {
		goto k
	}
	if b4 == 20214160 {
		goto k
	}
	eT = Fn2627(m, b4, 20213584)
	a = m.M
	if eT != 0 {
		goto k
	}
	eU = *(*int32)(unsafe.Add(a, uint32(am+4)))
	eV = Fn2627(m, eU, 20214160)
	a = m.M
	if eV != 0 {
		goto k
	}
	Fn4147(m, 16960608, 3069)
	a = m.M
	aS = -1
f:
	m.G0 = aQ + 16
	switch aS {
	case 0:
		goto ai
	case 1:
		goto F
	default:
	}
	e0 = m.G0
	b6 = e0 - 16
	m.G0 = b6
	bC = Fn4125(m)
	a = m.M
	if bC == 0 {
		d5 = 0
		goto aj
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	e2 = *(*int32)(unsafe.Add(a, _consts[24]))
	if e2 == 2 {
		goto ak
	}
	Fn8564(m, b6+15)
	a = m.M
ak:
	e3 = *(*int32)(unsafe.Add(a, _consts[27]))
	if e1 == e3 {
		goto al
	}
	Fn8565(m, b+160, bC)
	a = m.M
	d5 = 1
aj:
	*(*int64)(unsafe.Add(a, uint32(b+152))) = d5
	m.G0 = b6 + 16
	gv = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if gv != 1 {
		goto am
	}
	gw = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = gz
an:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+102)) = cw
	d6 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cw
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d8
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = d8
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cw
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d7
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d6
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
ab:
	Fn9147(m, b+152, am, aK)
	a = m.M
	eN = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if eN != 1 {
		goto ao
	}
	gr = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gu
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
s:
	b1 = b0
	goto E
ac:
	cQ = 0
	cR = *(*int32)(unsafe.Add(a, uint32(bX+8)))
	if cR < 1 {
		b0 = cQ
		goto s
	}
	bZ = bX + 16
	cS = cR
ap:
	eL = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if eL == cO {
		goto aq
	}
	cT = cS + -1
	if cT == 0 {
		b0 = cQ
		goto s
	}
	bZ = bZ + 4
	cS = cT
	goto ap
ar:
	b0 = 0
	goto s
ae:
	cP = *(*int32)(unsafe.Add(a, uint32(bY+128)))
	if cP != 0 {
		bY = cP
		goto ad
	}
	goto ar
aq:
	b1 = 1
	goto E
ao:
	f = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if f == 0 {
		c = bA
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[30]))
	if 1073741823 < b2 {
		b3 = b2
		goto as
	}
	cU = b2 + 1
	*(*int32)(unsafe.Add(a, _consts[30])) = cU
	b3 = cU
as:
	eO = 0
	eP = *(*int32)(unsafe.Add(a, _consts[25]))
	if eO < eP {
		goto at
	}
	Fn8601(m, 20214836)
	a = m.M
t:
	if f == 20214836 {
		goto G
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if eQ == 20150792 {
		goto au
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[31]))
	if a5 <= 1073741823 {
		goto av
	}
	c = f
	goto b
at:
	if 1073741823 < b3 {
		goto t
	}
	cV = b3 + -1
	*(*int32)(unsafe.Add(a, _consts[30])) = cV
	if cV != 0 {
		goto t
	}
	Fn2144(m, 20214836)
	a = m.M
	goto t
G:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	cW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cW {
		goto a
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cX
	if cX != 0 {
		goto a
	}
	Fn2144(m, f)
	a = m.M
	goto a
au:
	if f == 20150616 {
		goto G
	}
	c = f
	goto b
av:
	*(*int32)(unsafe.Add(a, _consts[31])) = a5 + 1
	if a5 == 1073741823 {
		c = f
		goto b
	}
	eR = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = a5
	if a5 != eR {
		c = f
		goto b
	}
	Fn2144(m, 20150792)
	a = m.M
	c = f
	goto b
F:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
ai:
	e4 = 0
	gA = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = gA
	e5 = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b + 239
	if e5 == 2 {
		c8 = 20508148
		goto aw
	}
	e6 = 20508144
	c5 = b + 152
	e7 = 0
	e8 = m.G0
	aL = e8 - 32
	m.G0 = aL
	c6 = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = e7
	c7 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+24)) = c7
	*(*int32)(unsafe.Add(a, uint32(aL)+20)) = c6
	e9 = *(*int32)(unsafe.Add(a, uint32(c5)+8))
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = e9
	gB = *(*int64)(unsafe.Add(a, uint32(c5)))
	*(*int64)(unsafe.Add(a, uint32(aL)+8)) = gB
	fa = *(*int32)(unsafe.Add(a, _consts[33]))
	if fa != 2 {
		goto ax
	}
	Fn4273(m, c7)
	a = m.M
	fb = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = c6
	fc = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if fc == fb {
		goto H
	}
	Fn8563(m)
	a = m.M
H:
	m.G0 = aL + 32
	c8 = 20508148
aw:
	b7 = *(*int32)(unsafe.Add(a, uint32(cN)))
	a6 = *(*int32)(unsafe.Add(a, uint32(c8)))
	fd = m.G0
	aT = fd - 16
	m.G0 = aT
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+4)))
	if b8 == 20213584 {
		goto l
	}
	if b8 == 20214160 {
		goto l
	}
	fe = Fn2627(m, b8, 20213584)
	a = m.M
	if fe != 0 {
		goto l
	}
	ff = *(*int32)(unsafe.Add(a, uint32(b7+4)))
	fg = Fn2627(m, ff, 20214160)
	a = m.M
	if fg != 0 {
		goto l
	}
	Fn4147(m, 16960608, 3069)
	a = m.M
	aV = -1
g:
	m.G0 = aT + 16
	switch aV {
	case 0:
		goto ay
	case 1:
		goto F
	default:
	}
	fl = m.G0
	ca = fl - 16
	m.G0 = ca
	bE = Fn4125(m)
	a = m.M
	if bE == 0 {
		d9 = 0
		goto az
	}
	fm = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	fn = *(*int32)(unsafe.Add(a, _consts[24]))
	if fn == 2 {
		goto aA
	}
	Fn8564(m, ca+15)
	a = m.M
aA:
	fo = *(*int32)(unsafe.Add(a, _consts[27]))
	if fm == fo {
		goto aB
	}
	Fn8565(m, b+160, bE)
	a = m.M
	d9 = 1
az:
	*(*int64)(unsafe.Add(a, uint32(b+152))) = d9
	m.G0 = ca + 16
	gC = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if gC != 1 {
		goto aC
	}
	gD = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = gG
aD:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+102)) = cx
	ea = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cx
	ec = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ec
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ec
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cx
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eb
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ea
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
k:
	eW = *(*int32)(unsafe.Add(a, uint32(aK+4)))
	if eW != 20225472 {
		goto aE
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aK+12)))
	if cY != -1 {
		c3 = cY
		goto I
	}
aE:
	cZ = Fn2165(m, aK)
	a = m.M
	if cZ != -1 {
		c3 = cZ
		goto I
	}
	aR = Fn4125(m)
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(aR+4)))
	c0 = *(*int32)(unsafe.Add(a, _consts[3]))
	if eX == c0 {
		goto aF
	}
	Fn4105(m, aR)
	a = m.M
	aS = -1
	goto f
I:
	eZ = Fn2442(m, am, aK, c3, aQ+12)
	a = m.M
	aS = eZ
	goto f
aF:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aK
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = aR
	eY = Fn4103(m, c0, 17037031, aQ)
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < c1 {
		aS = -1
		goto f
	}
	b5 = -1
	c2 = c1 + b5
	*(*int32)(unsafe.Add(a, uint32(aR))) = c2
	if c2 != 0 {
		aS = b5
		goto f
	}
	Fn2144(m, aR)
	a = m.M
	aS = b5
	goto f
al:
	Fn8570(m, bC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	bD = Fn12722(m, 8)
	a = m.M
	if bD != 0 {
		goto aG
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	goto an
aG:
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(bD))) = 19765396
	c4 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(c4)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(c4)
	goto aH
ax:
	Fn8670(m, e6, aL+8)
	a = m.M
	goto H
ay:
	c = 0
	goto b
l:
	fh = *(*int32)(unsafe.Add(a, uint32(a6+4)))
	if fh != 20225472 {
		goto aI
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(a6+12)))
	if c9 != -1 {
		de = c9
		goto J
	}
aI:
	da = Fn2165(m, a6)
	a = m.M
	if da != -1 {
		de = da
		goto J
	}
	aU = Fn4125(m)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	db = *(*int32)(unsafe.Add(a, _consts[3]))
	if fi == db {
		goto aJ
	}
	Fn4105(m, aU)
	a = m.M
	aV = -1
	goto g
J:
	fk = Fn2442(m, b7, a6, de, aT+12)
	a = m.M
	aV = fk
	goto g
aJ:
	*(*int32)(unsafe.Add(a, uint32(aT))) = a6
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = aU
	fj = Fn4103(m, db, 17037031, aT)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dc {
		aV = -1
		goto g
	}
	b9 = -1
	dd = dc + b9
	*(*int32)(unsafe.Add(a, uint32(aU))) = dd
	if dd != 0 {
		aV = b9
		goto g
	}
	Fn2144(m, aU)
	a = m.M
	aV = b9
	goto g
aB:
	Fn8570(m, bE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	bF = Fn12722(m, 8)
	a = m.M
	if bF != 0 {
		goto aK
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	goto aD
aK:
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(bF))) = 19765396
	df = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(df)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(df)
	goto aL
ah:
	bG = Fn12723(m, 8)
	a = m.M
	if bG == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = 41
	*(*int32)(unsafe.Add(a, uint32(bG))) = 19581308
	dg = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(dg)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578072
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bG
	dh = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = dh
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(dg)
	*(*int32)(unsafe.Add(a, uint32(l0))) = dh
	goto a
e:
	if c == 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
aN:
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g2
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = av
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
Z:
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+153)))
	switch f2 {
	case 0:
		goto aO
	default:
	case 2:
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
B:
	ba = *(*int32)(unsafe.Add(a, uint32(l3)))
	fB = m.G0
	aX = fB - 16
	m.G0 = aX
	ck = *(*int32)(unsafe.Add(a, uint32(au+4)))
	if ck == 20213584 {
		goto m
	}
	if ck == 20214160 {
		goto m
	}
	fC = Fn2627(m, ck, 20213584)
	a = m.M
	if fC != 0 {
		goto m
	}
	fD = *(*int32)(unsafe.Add(a, uint32(au+4)))
	fE = Fn2627(m, fD, 20214160)
	a = m.M
	if fE != 0 {
		goto m
	}
	Fn4147(m, 16960608, 3069)
	a = m.M
	aZ = -1
i:
	m.G0 = aX + 16
	switch aZ {
	case 0:
		goto aQ
	case 1:
		goto K
	default:
	}
	fJ = m.G0
	cm = fJ - 16
	m.G0 = cm
	bK = Fn4125(m)
	a = m.M
	if bK == 0 {
		ef = 0
		goto aR
	}
	fK = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	fL = *(*int32)(unsafe.Add(a, _consts[24]))
	if fL == 2 {
		goto aS
	}
	Fn8564(m, cm+15)
	a = m.M
aS:
	fM = *(*int32)(unsafe.Add(a, _consts[27]))
	if fK == fM {
		goto aT
	}
	Fn8565(m, b+160, bK)
	a = m.M
	ef = 1
aR:
	*(*int64)(unsafe.Add(a, uint32(b+152))) = ef
	m.G0 = cm + 16
	gP = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if gP != 1 {
		goto aU
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gT
aV:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cz
	eg = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+6)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+14)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+22)) = cz
	ei = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+30)) = ei
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ei
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cz
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eh
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eg
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto c
V:
	fu = *(*int32)(unsafe.Add(a, uint32(l3)))
	Fn9147(m, b+152, au, fu)
	a = m.M
	fv = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if fv != 1 {
		goto aW
	}
	gL = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gO
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto c
u:
	cf = ce
	goto C
W:
	dm = 0
	dn = *(*int32)(unsafe.Add(a, uint32(cb+8)))
	if dn < 1 {
		ce = dm
		goto u
	}
	cd = cb + 16
	do = dn
aX:
	fs = *(*int32)(unsafe.Add(a, uint32(cd)))
	if fs == dk {
		goto aY
	}
	dp = do + -1
	if dp == 0 {
		ce = dm
		goto u
	}
	cd = cd + 4
	do = dp
	goto aX
aZ:
	ce = 0
	goto u
Y:
	dl = *(*int32)(unsafe.Add(a, uint32(cc+128)))
	if dl != 0 {
		cc = dl
		goto X
	}
	goto aZ
aY:
	cf = 1
	goto C
aW:
	av = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if av == 0 {
		goto a0
	}
	cg = *(*int32)(unsafe.Add(a, _consts[30]))
	if 1073741823 < cg {
		ch = cg
		goto a1
	}
	dq = cg + 1
	*(*int32)(unsafe.Add(a, _consts[30])) = dq
	ch = dq
a1:
	fw = 0
	fx = *(*int32)(unsafe.Add(a, _consts[25]))
	if fw < fx {
		goto a2
	}
	Fn8601(m, 20214836)
	a = m.M
v:
	if av == 20214836 {
		goto L
	}
	fy = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if fy == 20150792 {
		goto a3
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[31]))
	if 1073741823 < a9 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = a9 + 1
	if a9 == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = a9
	if a9 != 0 {
		goto h
	}
	Fn2144(m, 20150792)
	a = m.M
	goto h
a0:
	ci = 0
	if l1 == ci {
		bJ = ci
		goto w
	}
	fz = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if fz == 0 {
		bJ = ci
		goto w
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	bc = bb ^ base.I64_extend_i32_u(d)
	g = 56
	h = 65280
	i = 40
	j = 16711680
	k = 24
	l = 4278190080
	n = 8
	aw = (bc<<(uint(g)%64) | bc&h<<(uint(i)%64) | (bc&j<<(uint(k)%64) | bc&l<<(uint(n)%64)) | (int64(uint64(bb)>>(uint(n)%64))&l | int64(uint64(bb)>>(uint(k)%64))&j | (int64(uint64(bb)>>(uint(i)%64))&h | int64(uint64(bb)>>(uint(g)%64))))) * -6364136223846793006
	o = aw<<(uint(g)%64) | aw&h<<(uint(i)%64) | (aw&j<<(uint(k)%64) | aw&l<<(uint(n)%64)) | (int64(uint64(aw)>>(uint(n)%64))&l | int64(uint64(aw)>>(uint(k)%64))&j | (int64(uint64(aw)>>(uint(i)%64))&h | int64(uint64(aw)>>(uint(g)%64)))) ^ bc*3278503208170049880
	an = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	ax = (o<<(uint(g)%64) | o&h<<(uint(i)%64) | (o&j<<(uint(k)%64) | o&l<<(uint(n)%64)) | (int64(uint64(o)>>(uint(n)%64))&l | int64(uint64(o)>>(uint(k)%64))&j | (int64(uint64(o)>>(uint(i)%64))&h | int64(uint64(o)>>(uint(g)%64))))) * (an ^ -1)
	ed = base.I64_rotl(ax<<(uint(g)%64)|ax&h<<(uint(i)%64)|(ax&j<<(uint(k)%64)|ax&l<<(uint(n)%64))|(int64(uint64(ax)>>(uint(n)%64))&l|int64(uint64(ax)>>(uint(k)%64))&j|(int64(uint64(ax)>>(uint(i)%64))&h|int64(uint64(ax)>>(uint(g)%64))))^o*(an<<(uint(g)%64)|an&h<<(uint(i)%64)|(an&j<<(uint(k)%64)|an&l<<(uint(n)%64))|(int64(uint64(an)>>(uint(n)%64))&l|int64(uint64(an)>>(uint(k)%64))&j|(int64(uint64(an)>>(uint(i)%64))&h|int64(uint64(an)>>(uint(g)%64))))), o)
	du = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = cj & base.I32_wrap_i64(ed)
	dv = 0
a4:
	cy = *(*int64)(unsafe.Add(a, uint32(du+bI)))
	ee = cy ^ int64(uint64(ed)>>25)&127*72340172838076673
	bd = (ee ^ -1) & (ee + -72340172838076673) & -9187201950435737472
a5:
	if bd == 0 {
		goto a6
	}
	fA = *(*int32)(unsafe.Add(a, uint32(du-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(bd)))>>3)+bI)&cj<<2+-4)))
	if d != fA {
		bd = (bd + -1) & bd
		goto a5
	}
	bJ = 1
w:
	if bJ != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
a2:
	if 1073741823 < ch {
		goto v
	}
	dr = ch + -1
	*(*int32)(unsafe.Add(a, _consts[30])) = dr
	if dr != 0 {
		goto v
	}
	Fn2144(m, 20214836)
	a = m.M
	goto v
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	ds = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ds {
		goto a
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dt
	if dt != 0 {
		goto a
	}
	Fn2144(m, av)
	a = m.M
	goto a
a3:
	if av != 20150616 {
		goto h
	}
	goto L
a6:
	if cy&(cy<<1)&-9187201950435737472 != 0 {
		bJ = 0
		goto w
	}
	dw = dv + 8
	bI = (bI + dw) & cj
	dv = dw
	goto a4
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
aQ:
	aM = b + 152
	fN = 20508152
	fO = m.G0
	a1 = fO - 16
	m.G0 = a1
	gU = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(a1)+4)) = gU
	fP = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a1 + 15
	if fP != 2 {
		goto a7
	}
	dE = 20508164
a8:
	m.G0 = a1 + 16
	fR = *(*int32)(unsafe.Add(a, uint32(dE)))
	fS = m.G0
	a2 = fS - 48
	m.G0 = a2
	fT = Fn2466(m, au, fR)
	a = m.M
	switch fT {
	case 0:
		goto a9
	case 1:
		goto ba
	default:
	}
	bM = Fn4125(m)
	a = m.M
	if bM == 0 {
		goto bb
	}
	fU = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	fV = *(*int32)(unsafe.Add(a, _consts[24]))
	if fV == 2 {
		goto bc
	}
	Fn8564(m, a2+47)
	a = m.M
bc:
	fW = *(*int32)(unsafe.Add(a, _consts[27]))
	if fU != fW {
		goto bd
	}
	Fn8570(m, bM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fF = *(*int32)(unsafe.Add(a, uint32(ba+4)))
	if fF != 20225472 {
		goto be
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ba+12)))
	if dx != -1 {
		dC = dx
		goto M
	}
be:
	dy = Fn2165(m, ba)
	a = m.M
	if dy != -1 {
		dC = dy
		goto M
	}
	aY = Fn4125(m)
	a = m.M
	fG = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	dz = *(*int32)(unsafe.Add(a, _consts[3]))
	if fG == dz {
		goto bf
	}
	Fn4105(m, aY)
	a = m.M
	aZ = -1
	goto i
M:
	fI = Fn2442(m, au, ba, dC, aX+12)
	a = m.M
	aZ = fI
	goto i
bf:
	*(*int32)(unsafe.Add(a, uint32(aX))) = ba
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = aY
	fH = Fn4103(m, dz, 17037031, aX)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < dA {
		aZ = -1
		goto i
	}
	cl = -1
	dB = dA + cl
	*(*int32)(unsafe.Add(a, uint32(aY))) = dB
	if dB != 0 {
		aZ = cl
		goto i
	}
	Fn2144(m, aY)
	a = m.M
	aZ = cl
	goto i
aT:
	Fn8570(m, bK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	a0 = b + 120
	bL = Fn12722(m, 8)
	a = m.M
	if bL != 0 {
		goto bg
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	goto aV
bg:
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(bL))) = 19765396
	dD = 0
	*(*uint8)(unsafe.Add(a, uint32(a0)+28)) = uint8(dD)
	*(*int32)(unsafe.Add(a, uint32(a0)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(a0)+20)) = bL
	*(*int32)(unsafe.Add(a, uint32(a0)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(a0)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(a0))) = uint8(dD)
	goto bh
a7:
	fQ = Fn8648(m, 20508160, a1)
	a = m.M
	dE = fQ
	goto a8
bi:
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if fY != 0 {
		goto aN
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+153)))
	if fZ != 0 {
		goto K
	}
	co = 0
	if l1 == co {
		bP = co
		goto x
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if f0 == 0 {
		bP = co
		goto x
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	be = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	bf = be ^ base.I64_extend_i32_u(d)
	p = 56
	q = 65280
	r = 40
	s = 16711680
	t = 24
	u = 4278190080
	v = 8
	ay = (bf<<(uint(p)%64) | bf&q<<(uint(r)%64) | (bf&s<<(uint(t)%64) | bf&u<<(uint(v)%64)) | (int64(uint64(be)>>(uint(v)%64))&u | int64(uint64(be)>>(uint(t)%64))&s | (int64(uint64(be)>>(uint(r)%64))&q | int64(uint64(be)>>(uint(p)%64))))) * -6364136223846793006
	w = ay<<(uint(p)%64) | ay&q<<(uint(r)%64) | (ay&s<<(uint(t)%64) | ay&u<<(uint(v)%64)) | (int64(uint64(ay)>>(uint(v)%64))&u | int64(uint64(ay)>>(uint(t)%64))&s | (int64(uint64(ay)>>(uint(r)%64))&q | int64(uint64(ay)>>(uint(p)%64)))) ^ bf*3278503208170049880
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	az = (w<<(uint(p)%64) | w&q<<(uint(r)%64) | (w&s<<(uint(t)%64) | w&u<<(uint(v)%64)) | (int64(uint64(w)>>(uint(v)%64))&u | int64(uint64(w)>>(uint(t)%64))&s | (int64(uint64(w)>>(uint(r)%64))&q | int64(uint64(w)>>(uint(p)%64))))) * (ao ^ -1)
	ej = base.I64_rotl(az<<(uint(p)%64)|az&q<<(uint(r)%64)|(az&s<<(uint(t)%64)|az&u<<(uint(v)%64))|(int64(uint64(az)>>(uint(v)%64))&u|int64(uint64(az)>>(uint(t)%64))&s|(int64(uint64(az)>>(uint(r)%64))&q|int64(uint64(az)>>(uint(p)%64))))^w*(ao<<(uint(p)%64)|ao&q<<(uint(r)%64)|(ao&s<<(uint(t)%64)|ao&u<<(uint(v)%64))|(int64(uint64(ao)>>(uint(v)%64))&u|int64(uint64(ao)>>(uint(t)%64))&s|(int64(uint64(ao)>>(uint(r)%64))&q|int64(uint64(ao)>>(uint(p)%64))))), w)
	dG = *(*int32)(unsafe.Add(a, uint32(l1)))
	bO = cp & base.I32_wrap_i64(ej)
	dH = 0
bj:
	cA = *(*int64)(unsafe.Add(a, uint32(dG+bO)))
	ek = cA ^ int64(uint64(ej)>>25)&127*72340172838076673
	bg = (ek ^ -1) & (ek + -72340172838076673) & -9187201950435737472
bk:
	if bg == 0 {
		goto bl
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(dG-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(bg)))>>3)+bO)&cp<<2+-4)))
	if d != f1 {
		bg = (bg + -1) & bg
		goto bk
	}
	bP = 1
x:
	if bP != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
y:
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(cn)
	m.G0 = a2 + 48
	goto bi
N:
	bN = a2 + 8
	gV = *(*int64)(unsafe.Add(a, uint32(bN)+24))
	*(*int64)(unsafe.Add(a, uint32(aM)+32)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(bN)+16))
	*(*int64)(unsafe.Add(a, uint32(aM)+24)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(bN)+8))
	*(*int64)(unsafe.Add(a, uint32(aM)+16)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(bN)))
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = gY
	cn = 1
	goto y
bb:
	Fn8566(m, a2+8)
	a = m.M
	goto N
bd:
	Fn8565(m, a2+8, bM)
	a = m.M
	goto N
a9:
	dF = 0
	*(*uint8)(unsafe.Add(a, uint32(aM)+1)) = uint8(dF)
	cn = dF
	goto y
ba:
	fX = 1
	*(*uint8)(unsafe.Add(a, uint32(aM)+1)) = uint8(fX)
	cn = 0
	goto y
bl:
	if cA&(cA<<1)&-9187201950435737472 != 0 {
		bP = 0
		goto x
	}
	dI = dH + 8
	bO = (bO + dI) & cp
	dH = dI
	goto bj
aO:
	cq = 0
	if l1 == cq {
		bS = cq
		goto z
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if f4 == 0 {
		bS = cq
		goto z
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	bi = bh ^ base.I64_extend_i32_u(d)
	x = 56
	y = 65280
	z = 40
	A = 16711680
	B = 24
	C = 4278190080
	D = 8
	aA = (bi<<(uint(x)%64) | bi&y<<(uint(z)%64) | (bi&A<<(uint(B)%64) | bi&C<<(uint(D)%64)) | (int64(uint64(bh)>>(uint(D)%64))&C | int64(uint64(bh)>>(uint(B)%64))&A | (int64(uint64(bh)>>(uint(z)%64))&y | int64(uint64(bh)>>(uint(x)%64))))) * -6364136223846793006
	E = aA<<(uint(x)%64) | aA&y<<(uint(z)%64) | (aA&A<<(uint(B)%64) | aA&C<<(uint(D)%64)) | (int64(uint64(aA)>>(uint(D)%64))&C | int64(uint64(aA)>>(uint(B)%64))&A | (int64(uint64(aA)>>(uint(z)%64))&y | int64(uint64(aA)>>(uint(x)%64)))) ^ bi*3278503208170049880
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	aB = (E<<(uint(x)%64) | E&y<<(uint(z)%64) | (E&A<<(uint(B)%64) | E&C<<(uint(D)%64)) | (int64(uint64(E)>>(uint(D)%64))&C | int64(uint64(E)>>(uint(B)%64))&A | (int64(uint64(E)>>(uint(z)%64))&y | int64(uint64(E)>>(uint(x)%64))))) * (ap ^ -1)
	el = base.I64_rotl(aB<<(uint(x)%64)|aB&y<<(uint(z)%64)|(aB&A<<(uint(B)%64)|aB&C<<(uint(D)%64))|(int64(uint64(aB)>>(uint(D)%64))&C|int64(uint64(aB)>>(uint(B)%64))&A|(int64(uint64(aB)>>(uint(z)%64))&y|int64(uint64(aB)>>(uint(x)%64))))^E*(ap<<(uint(x)%64)|ap&y<<(uint(z)%64)|(ap&A<<(uint(B)%64)|ap&C<<(uint(D)%64))|(int64(uint64(ap)>>(uint(D)%64))&C|int64(uint64(ap)>>(uint(B)%64))&A|(int64(uint64(ap)>>(uint(z)%64))&y|int64(uint64(ap)>>(uint(x)%64))))), E)
	dN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bR = cr & base.I32_wrap_i64(el)
	dO = 0
bm:
	cB = *(*int64)(unsafe.Add(a, uint32(dN+bR)))
	em = cB ^ int64(uint64(el)>>25)&127*72340172838076673
	bj = (em ^ -1) & (em + -72340172838076673) & -9187201950435737472
bn:
	if bj == 0 {
		goto bo
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(dN-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(bj)))>>3)+bR)&cr<<2+-4)))
	if d != f5 {
		bj = (bj + -1) & bj
		goto bn
	}
	bS = 1
z:
	if bS != 0 {
		goto e
	}
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dQ
	*(*int32)(unsafe.Add(a, uint32(l0))) = dQ
	goto c
aP:
	dJ = 8
	f3 = m.G0
	dK = f3 - 16
	m.G0 = dK
	bQ = Fn12722(m, dJ)
	a = m.M
	if bQ != 0 {
		goto bp
	}
	Fn8571(m, 4, dJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = 41
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 19581349
	dL = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(dL)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578072
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bQ
	dM = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = dM
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(dL)
	*(*int32)(unsafe.Add(a, uint32(l0))) = dM
	goto c
bp:
	m.G0 = dK + 16
	goto bq
bo:
	if cB&(cB<<1)&-9187201950435737472 != 0 {
		bS = 0
		goto z
	}
	dP = dO + 8
	bR = (bR + dP) & cr
	dO = dP
	goto bm
aM:
	if l1 == 0 {
		goto br
	}
	if l2 == 0 {
		goto bs
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if f6 == 0 {
		goto j
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	en = base.I64_extend_i32_u(d)
	bl = bk ^ en
	F = 56
	G = 65280
	H = 40
	I = 16711680
	J = 24
	K = 4278190080
	L = 8
	aC = (bl<<(uint(F)%64) | bl&G<<(uint(H)%64) | (bl&I<<(uint(J)%64) | bl&K<<(uint(L)%64)) | (int64(uint64(bk)>>(uint(L)%64))&K | int64(uint64(bk)>>(uint(J)%64))&I | (int64(uint64(bk)>>(uint(H)%64))&G | int64(uint64(bk)>>(uint(F)%64))))) * -6364136223846793006
	N = aC<<(uint(F)%64) | aC&G<<(uint(H)%64) | (aC&I<<(uint(J)%64) | aC&K<<(uint(L)%64)) | (int64(uint64(aC)>>(uint(L)%64))&K | int64(uint64(aC)>>(uint(J)%64))&I | (int64(uint64(aC)>>(uint(H)%64))&G | int64(uint64(aC)>>(uint(F)%64)))) ^ bl*3278503208170049880
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	aD = (N<<(uint(F)%64) | N&G<<(uint(H)%64) | (N&I<<(uint(J)%64) | N&K<<(uint(L)%64)) | (int64(uint64(N)>>(uint(L)%64))&K | int64(uint64(N)>>(uint(J)%64))&I | (int64(uint64(N)>>(uint(H)%64))&G | int64(uint64(N)>>(uint(F)%64))))) * (aq ^ -1)
	eo = base.I64_rotl(aD<<(uint(F)%64)|aD&G<<(uint(H)%64)|(aD&I<<(uint(J)%64)|aD&K<<(uint(L)%64))|(int64(uint64(aD)>>(uint(L)%64))&K|int64(uint64(aD)>>(uint(J)%64))&I|(int64(uint64(aD)>>(uint(H)%64))&G|int64(uint64(aD)>>(uint(F)%64))))^N*(aq<<(uint(F)%64)|aq&G<<(uint(H)%64)|(aq&I<<(uint(J)%64)|aq&K<<(uint(L)%64))|(int64(uint64(aq)>>(uint(L)%64))&K|int64(uint64(aq)>>(uint(J)%64))&I|(int64(uint64(aq)>>(uint(H)%64))&G|int64(uint64(aq)>>(uint(F)%64))))), N)
	dT = *(*int32)(unsafe.Add(a, uint32(l1)))
	dU = 0
	bT = cs & base.I32_wrap_i64(eo)
bt:
	cC = *(*int64)(unsafe.Add(a, uint32(dT+bT)))
	ep = cC ^ int64(uint64(eo)>>25)&127*72340172838076673
	bm = (ep ^ -1) & (ep + -72340172838076673) & -9187201950435737472
bu:
	if bm == 0 {
		goto bv
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(dT-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(bm)))>>3)+bT)&cs<<2+-4)))
	if d != f7 {
		bm = (bm + -1) & bm
		goto bu
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if f8 == 0 {
		goto d
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	bo = bn ^ en
	O = 56
	P = 65280
	Q = 40
	R = 16711680
	S = 24
	T = 4278190080
	U = 8
	aE = (bo<<(uint(O)%64) | bo&P<<(uint(Q)%64) | (bo&R<<(uint(S)%64) | bo&T<<(uint(U)%64)) | (int64(uint64(bn)>>(uint(U)%64))&T | int64(uint64(bn)>>(uint(S)%64))&R | (int64(uint64(bn)>>(uint(Q)%64))&P | int64(uint64(bn)>>(uint(O)%64))))) * -6364136223846793006
	V = aE<<(uint(O)%64) | aE&P<<(uint(Q)%64) | (aE&R<<(uint(S)%64) | aE&T<<(uint(U)%64)) | (int64(uint64(aE)>>(uint(U)%64))&T | int64(uint64(aE)>>(uint(S)%64))&R | (int64(uint64(aE)>>(uint(Q)%64))&P | int64(uint64(aE)>>(uint(O)%64)))) ^ bo*3278503208170049880
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	aF = (V<<(uint(O)%64) | V&P<<(uint(Q)%64) | (V&R<<(uint(S)%64) | V&T<<(uint(U)%64)) | (int64(uint64(V)>>(uint(U)%64))&T | int64(uint64(V)>>(uint(S)%64))&R | (int64(uint64(V)>>(uint(Q)%64))&P | int64(uint64(V)>>(uint(O)%64))))) * (ar ^ -1)
	eq = base.I64_rotl(aF<<(uint(O)%64)|aF&P<<(uint(Q)%64)|(aF&R<<(uint(S)%64)|aF&T<<(uint(U)%64))|(int64(uint64(aF)>>(uint(U)%64))&T|int64(uint64(aF)>>(uint(S)%64))&R|(int64(uint64(aF)>>(uint(Q)%64))&P|int64(uint64(aF)>>(uint(O)%64))))^V*(ar<<(uint(O)%64)|ar&P<<(uint(Q)%64)|(ar&R<<(uint(S)%64)|ar&T<<(uint(U)%64))|(int64(uint64(ar)>>(uint(U)%64))&T|int64(uint64(ar)>>(uint(S)%64))&R|(int64(uint64(ar)>>(uint(Q)%64))&P|int64(uint64(ar)>>(uint(O)%64))))), V)
	dV = *(*int32)(unsafe.Add(a, uint32(l2)))
	bU = ct & base.I32_wrap_i64(eq)
	dW = 0
bw:
	cD = *(*int64)(unsafe.Add(a, uint32(dV+bU)))
	er = cD ^ int64(uint64(eq)>>25)&127*72340172838076673
	bp = (er ^ -1) & (er + -72340172838076673) & -9187201950435737472
bx:
	if bp == 0 {
		goto by
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(dV-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(bp)))>>3)+bU)&ct<<2+-4)))
	if d != f9 {
		bp = (bp + -1) & bp
		goto bx
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
bz:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 1
	goto bz
br:
	if l2 == 0 {
		goto d
	}
	gc = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if gc == 0 {
		goto d
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	bu = bt ^ base.I64_extend_i32_u(d)
	ae = 56
	af = 65280
	ag = 40
	ah = 16711680
	ai = 24
	aj = 4278190080
	ak = 8
	aI = (bu<<(uint(ae)%64) | bu&af<<(uint(ag)%64) | (bu&ah<<(uint(ai)%64) | bu&aj<<(uint(ak)%64)) | (int64(uint64(bt)>>(uint(ak)%64))&aj | int64(uint64(bt)>>(uint(ai)%64))&ah | (int64(uint64(bt)>>(uint(ag)%64))&af | int64(uint64(bt)>>(uint(ae)%64))))) * -6364136223846793006
	al = aI<<(uint(ae)%64) | aI&af<<(uint(ag)%64) | (aI&ah<<(uint(ai)%64) | aI&aj<<(uint(ak)%64)) | (int64(uint64(aI)>>(uint(ak)%64))&aj | int64(uint64(aI)>>(uint(ai)%64))&ah | (int64(uint64(aI)>>(uint(ag)%64))&af | int64(uint64(aI)>>(uint(ae)%64)))) ^ bu*3278503208170049880
	at = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	aJ = (al<<(uint(ae)%64) | al&af<<(uint(ag)%64) | (al&ah<<(uint(ai)%64) | al&aj<<(uint(ak)%64)) | (int64(uint64(al)>>(uint(ak)%64))&aj | int64(uint64(al)>>(uint(ai)%64))&ah | (int64(uint64(al)>>(uint(ag)%64))&af | int64(uint64(al)>>(uint(ae)%64))))) * (at ^ -1)
	eu = base.I64_rotl(aJ<<(uint(ae)%64)|aJ&af<<(uint(ag)%64)|(aJ&ah<<(uint(ai)%64)|aJ&aj<<(uint(ak)%64))|(int64(uint64(aJ)>>(uint(ak)%64))&aj|int64(uint64(aJ)>>(uint(ai)%64))&ah|(int64(uint64(aJ)>>(uint(ag)%64))&af|int64(uint64(aJ)>>(uint(ae)%64))))^al*(at<<(uint(ae)%64)|at&af<<(uint(ag)%64)|(at&ah<<(uint(ai)%64)|at&aj<<(uint(ak)%64))|(int64(uint64(at)>>(uint(ak)%64))&aj|int64(uint64(at)>>(uint(ai)%64))&ah|(int64(uint64(at)>>(uint(ag)%64))&af|int64(uint64(at)>>(uint(ae)%64))))), al)
	d2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	bW = cv & base.I32_wrap_i64(eu)
	d3 = 0
bA:
	cF = *(*int64)(unsafe.Add(a, uint32(d2+bW)))
	ev = cF ^ int64(uint64(eu)>>25)&127*72340172838076673
	bv = (ev ^ -1) & (ev + -72340172838076673) & -9187201950435737472
bB:
	if bv == 0 {
		goto bC
	}
	gd = *(*int32)(unsafe.Add(a, uint32(d2-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(bv)))>>3)+bW)&cv<<2+-4)))
	if d == gd {
		goto j
	}
	bv = (bv + -1) & bv
	goto bB
bs:
	ga = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ga == 0 {
		goto j
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	br = bq ^ base.I64_extend_i32_u(d)
	W = 56
	X = 65280
	Y = 40
	Z = 16711680
	aa = 24
	ab = 4278190080
	ac = 8
	aG = (br<<(uint(W)%64) | br&X<<(uint(Y)%64) | (br&Z<<(uint(aa)%64) | br&ab<<(uint(ac)%64)) | (int64(uint64(bq)>>(uint(ac)%64))&ab | int64(uint64(bq)>>(uint(aa)%64))&Z | (int64(uint64(bq)>>(uint(Y)%64))&X | int64(uint64(bq)>>(uint(W)%64))))) * -6364136223846793006
	ad = aG<<(uint(W)%64) | aG&X<<(uint(Y)%64) | (aG&Z<<(uint(aa)%64) | aG&ab<<(uint(ac)%64)) | (int64(uint64(aG)>>(uint(ac)%64))&ab | int64(uint64(aG)>>(uint(aa)%64))&Z | (int64(uint64(aG)>>(uint(Y)%64))&X | int64(uint64(aG)>>(uint(W)%64)))) ^ br*3278503208170049880
	as = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	aH = (ad<<(uint(W)%64) | ad&X<<(uint(Y)%64) | (ad&Z<<(uint(aa)%64) | ad&ab<<(uint(ac)%64)) | (int64(uint64(ad)>>(uint(ac)%64))&ab | int64(uint64(ad)>>(uint(aa)%64))&Z | (int64(uint64(ad)>>(uint(Y)%64))&X | int64(uint64(ad)>>(uint(W)%64))))) * (as ^ -1)
	es = base.I64_rotl(aH<<(uint(W)%64)|aH&X<<(uint(Y)%64)|(aH&Z<<(uint(aa)%64)|aH&ab<<(uint(ac)%64))|(int64(uint64(aH)>>(uint(ac)%64))&ab|int64(uint64(aH)>>(uint(aa)%64))&Z|(int64(uint64(aH)>>(uint(Y)%64))&X|int64(uint64(aH)>>(uint(W)%64))))^ad*(as<<(uint(W)%64)|as&X<<(uint(Y)%64)|(as&Z<<(uint(aa)%64)|as&ab<<(uint(ac)%64))|(int64(uint64(as)>>(uint(ac)%64))&ab|int64(uint64(as)>>(uint(aa)%64))&Z|(int64(uint64(as)>>(uint(Y)%64))&X|int64(uint64(as)>>(uint(W)%64))))), ad)
	dZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	d0 = 0
	bV = cu & base.I32_wrap_i64(es)
bD:
	cE = *(*int64)(unsafe.Add(a, uint32(dZ+bV)))
	et = cE ^ int64(uint64(es)>>25)&127*72340172838076673
	bs = (et ^ -1) & (et + -72340172838076673) & -9187201950435737472
bE:
	if bs == 0 {
		goto bF
	}
	gb = *(*int32)(unsafe.Add(a, uint32(dZ-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(bs)))>>3)+bV)&cu<<2+-4)))
	if d != gb {
		bs = (bs + -1) & bs
		goto bE
	}
	goto d
bv:
	if cC&(cC<<1)&-9187201950435737472 != 0 {
		goto j
	}
	dY = dU + 8
	dU = dY
	bT = (bT + dY) & cs
	goto bt
by:
	if cD&(cD<<1)&-9187201950435737472 != 0 {
		goto d
	}
	dX = dW + 8
	bU = (bU + dX) & ct
	dW = dX
	goto bw
bF:
	if cE&(cE<<1)&-9187201950435737472 != 0 {
		goto j
	}
	d1 = d0 + 8
	d0 = d1
	bV = (bV + d1) & cu
	goto bD
bC:
	if cF&(cF<<1)&-9187201950435737472 != 0 {
		goto d
	}
	d4 = d3 + 8
	bW = (bW + d4) & cv
	d3 = d4
	goto bA
}
func Fn9503(m *base.Module, l0 int32, l1 int32) {
	h := m.M
	var au, i, X, aa, ab, ac, ad, av, Y, aw, ax, ae, ay, N, az, aA int32
	var af, aB, Q, aC, aD, ag, ah, ai, P, aj, T, ak, O, aE, aF, aG int32
	var Z, al, am, an, ao int32
	var R, S, a, b, c, d, e, f, g, o, z, p, U, ap, q, A int64
	var aq, r, B, j, s, V, C, W, ar, t, D, as, u, E, k, F int64
	var v, G, w, H, l, I, x, J, y, K, n, L, aH, aI, at, aJ int64
	var aK, aL, aM, aN, aO int64
	_ = aC
	au = m.G0
	i = au - 48
	m.G0 = i
	if 59652324 <= uint32(l1) {
		goto b
	}
	X = l1 * 36
	if X != 0 {
		goto c
	}
	ab = 4
	ac = 0
d:
	ad = *(*int32)(unsafe.Add(h, _consts[36]))
	if ad != 0 {
		Y = ad
		goto e
	}
	av = Fn8643(m)
	h = m.M
	Y = av
e:
	aw = *(*int32)(unsafe.Add(h, uint32(Y)+4))
	ax = *(*int32)(unsafe.Add(h, uint32(Y)))
	ae = *(*int32)(unsafe.Add(h, _consts[37]))
	if ae != 0 {
		N = ae
		goto f
	}
	ay = Fn8644(m)
	h = m.M
	N = ay
f:
	az = *(*int32)(unsafe.Add(h, uint32(aw)+12))
	aA = m.T0[az].(func(*base.Module, int32) int32)(m, ax)
	h = m.M
	R = *(*int64)(unsafe.Add(h, uint32(N+8)))
	S = R ^ base.I64_extend_i32_u(aA)
	a = 56
	b = 65280
	c = 40
	d = 16711680
	e = 24
	f = 4278190080
	g = 8
	o = -6364136223846793006
	z = (S<<(uint(a)%64) | S&b<<(uint(c)%64) | (S&d<<(uint(e)%64) | S&f<<(uint(g)%64)) | (int64(uint64(R)>>(uint(g)%64))&f | int64(uint64(R)>>(uint(e)%64))&d | (int64(uint64(R)>>(uint(c)%64))&b | int64(uint64(R)>>(uint(a)%64))))) * o
	p = 3278503208170049880
	U = z<<(uint(a)%64) | z&b<<(uint(c)%64) | (z&d<<(uint(e)%64) | z&f<<(uint(g)%64)) | (int64(uint64(z)>>(uint(g)%64))&f | int64(uint64(z)>>(uint(e)%64))&d | (int64(uint64(z)>>(uint(c)%64))&b | int64(uint64(z)>>(uint(a)%64)))) ^ S*p
	ap = *(*int64)(unsafe.Add(h, uint32(N)+56))
	q = U ^ ap
	A = (q<<(uint(a)%64) | q&b<<(uint(c)%64) | (q&d<<(uint(e)%64) | q&f<<(uint(g)%64)) | (int64(uint64(q)>>(uint(g)%64))&f | int64(uint64(q)>>(uint(e)%64))&d | (int64(uint64(q)>>(uint(c)%64))&b | int64(uint64(q)>>(uint(a)%64))))) * o
	aq = *(*int64)(unsafe.Add(h, uint32(N)+32))
	r = q*p ^ (A<<(uint(a)%64) | A&b<<(uint(c)%64) | (A&d<<(uint(e)%64) | A&f<<(uint(g)%64)) | (int64(uint64(A)>>(uint(g)%64))&f | int64(uint64(A)>>(uint(e)%64))&d | (int64(uint64(A)>>(uint(c)%64))&b | int64(uint64(A)>>(uint(a)%64))))) ^ aq
	B = (r<<(uint(a)%64) | r&b<<(uint(c)%64) | (r&d<<(uint(e)%64) | r&f<<(uint(g)%64)) | (int64(uint64(r)>>(uint(g)%64))&f | int64(uint64(r)>>(uint(e)%64))&d | (int64(uint64(r)>>(uint(c)%64))&b | int64(uint64(r)>>(uint(a)%64))))) * o
	j = B<<(uint(a)%64) | B&b<<(uint(c)%64) | (B&d<<(uint(e)%64) | B&f<<(uint(g)%64)) | (int64(uint64(B)>>(uint(g)%64))&f | int64(uint64(B)>>(uint(e)%64))&d | (int64(uint64(B)>>(uint(c)%64))&b | int64(uint64(B)>>(uint(a)%64)))) ^ r*p
	s = *(*int64)(unsafe.Add(h, uint32(N)))
	V = s ^ -1
	C = (j<<(uint(a)%64) | j&b<<(uint(c)%64) | (j&d<<(uint(e)%64) | j&f<<(uint(g)%64)) | (int64(uint64(j)>>(uint(g)%64))&f | int64(uint64(j)>>(uint(e)%64))&d | (int64(uint64(j)>>(uint(c)%64))&b | int64(uint64(j)>>(uint(a)%64))))) * V
	W = s<<(uint(a)%64) | s&b<<(uint(c)%64) | (s&d<<(uint(e)%64) | s&f<<(uint(g)%64)) | (int64(uint64(s)>>(uint(g)%64))&f | int64(uint64(s)>>(uint(e)%64))&d | (int64(uint64(s)>>(uint(c)%64))&b | int64(uint64(s)>>(uint(a)%64))))
	*(*int64)(unsafe.Add(h, uint32(i)+40)) = base.I64_rotl(C<<(uint(a)%64)|C&b<<(uint(c)%64)|(C&d<<(uint(e)%64)|C&f<<(uint(g)%64))|(int64(uint64(C)>>(uint(g)%64))&f|int64(uint64(C)>>(uint(e)%64))&d|(int64(uint64(C)>>(uint(c)%64))&b|int64(uint64(C)>>(uint(a)%64))))^j*W, j)
	ar = *(*int64)(unsafe.Add(h, uint32(N)+48))
	t = U ^ ar
	D = (t<<(uint(a)%64) | t&b<<(uint(c)%64) | (t&d<<(uint(e)%64) | t&f<<(uint(g)%64)) | (int64(uint64(t)>>(uint(g)%64))&f | int64(uint64(t)>>(uint(e)%64))&d | (int64(uint64(t)>>(uint(c)%64))&b | int64(uint64(t)>>(uint(a)%64))))) * o
	as = *(*int64)(unsafe.Add(h, uint32(N)+40))
	u = t*p ^ (D<<(uint(a)%64) | D&b<<(uint(c)%64) | (D&d<<(uint(e)%64) | D&f<<(uint(g)%64)) | (int64(uint64(D)>>(uint(g)%64))&f | int64(uint64(D)>>(uint(e)%64))&d | (int64(uint64(D)>>(uint(c)%64))&b | int64(uint64(D)>>(uint(a)%64))))) ^ as
	E = (u<<(uint(a)%64) | u&b<<(uint(c)%64) | (u&d<<(uint(e)%64) | u&f<<(uint(g)%64)) | (int64(uint64(u)>>(uint(g)%64))&f | int64(uint64(u)>>(uint(e)%64))&d | (int64(uint64(u)>>(uint(c)%64))&b | int64(uint64(u)>>(uint(a)%64))))) * o
	k = E<<(uint(a)%64) | E&b<<(uint(c)%64) | (E&d<<(uint(e)%64) | E&f<<(uint(g)%64)) | (int64(uint64(E)>>(uint(g)%64))&f | int64(uint64(E)>>(uint(e)%64))&d | (int64(uint64(E)>>(uint(c)%64))&b | int64(uint64(E)>>(uint(a)%64)))) ^ u*p
	F = (k<<(uint(a)%64) | k&b<<(uint(c)%64) | (k&d<<(uint(e)%64) | k&f<<(uint(g)%64)) | (int64(uint64(k)>>(uint(g)%64))&f | int64(uint64(k)>>(uint(e)%64))&d | (int64(uint64(k)>>(uint(c)%64))&b | int64(uint64(k)>>(uint(a)%64))))) * V
	*(*int64)(unsafe.Add(h, uint32(i)+32)) = base.I64_rotl(F<<(uint(a)%64)|F&b<<(uint(c)%64)|(F&d<<(uint(e)%64)|F&f<<(uint(g)%64))|(int64(uint64(F)>>(uint(g)%64))&f|int64(uint64(F)>>(uint(e)%64))&d|(int64(uint64(F)>>(uint(c)%64))&b|int64(uint64(F)>>(uint(a)%64))))^k*W, k)
	v = U ^ as
	G = (v<<(uint(a)%64) | v&b<<(uint(c)%64) | (v&d<<(uint(e)%64) | v&f<<(uint(g)%64)) | (int64(uint64(v)>>(uint(g)%64))&f | int64(uint64(v)>>(uint(e)%64))&d | (int64(uint64(v)>>(uint(c)%64))&b | int64(uint64(v)>>(uint(a)%64))))) * o
	w = ap ^ (v*p ^ (G<<(uint(a)%64) | G&b<<(uint(c)%64) | (G&d<<(uint(e)%64) | G&f<<(uint(g)%64)) | (int64(uint64(G)>>(uint(g)%64))&f | int64(uint64(G)>>(uint(e)%64))&d | (int64(uint64(G)>>(uint(c)%64))&b | int64(uint64(G)>>(uint(a)%64))))))
	H = (w<<(uint(a)%64) | w&b<<(uint(c)%64) | (w&d<<(uint(e)%64) | w&f<<(uint(g)%64)) | (int64(uint64(w)>>(uint(g)%64))&f | int64(uint64(w)>>(uint(e)%64))&d | (int64(uint64(w)>>(uint(c)%64))&b | int64(uint64(w)>>(uint(a)%64))))) * o
	l = H<<(uint(a)%64) | H&b<<(uint(c)%64) | (H&d<<(uint(e)%64) | H&f<<(uint(g)%64)) | (int64(uint64(H)>>(uint(g)%64))&f | int64(uint64(H)>>(uint(e)%64))&d | (int64(uint64(H)>>(uint(c)%64))&b | int64(uint64(H)>>(uint(a)%64)))) ^ w*p
	I = (l<<(uint(a)%64) | l&b<<(uint(c)%64) | (l&d<<(uint(e)%64) | l&f<<(uint(g)%64)) | (int64(uint64(l)>>(uint(g)%64))&f | int64(uint64(l)>>(uint(e)%64))&d | (int64(uint64(l)>>(uint(c)%64))&b | int64(uint64(l)>>(uint(a)%64))))) * V
	*(*int64)(unsafe.Add(h, uint32(i)+24)) = base.I64_rotl(I<<(uint(a)%64)|I&b<<(uint(c)%64)|(I&d<<(uint(e)%64)|I&f<<(uint(g)%64))|(int64(uint64(I)>>(uint(g)%64))&f|int64(uint64(I)>>(uint(e)%64))&d|(int64(uint64(I)>>(uint(c)%64))&b|int64(uint64(I)>>(uint(a)%64))))^l*W, l)
	x = U ^ aq
	J = (x<<(uint(a)%64) | x&b<<(uint(c)%64) | (x&d<<(uint(e)%64) | x&f<<(uint(g)%64)) | (int64(uint64(x)>>(uint(g)%64))&f | int64(uint64(x)>>(uint(e)%64))&d | (int64(uint64(x)>>(uint(c)%64))&b | int64(uint64(x)>>(uint(a)%64))))) * o
	y = ar ^ (x*p ^ (J<<(uint(a)%64) | J&b<<(uint(c)%64) | (J&d<<(uint(e)%64) | J&f<<(uint(g)%64)) | (int64(uint64(J)>>(uint(g)%64))&f | int64(uint64(J)>>(uint(e)%64))&d | (int64(uint64(J)>>(uint(c)%64))&b | int64(uint64(J)>>(uint(a)%64))))))
	K = (y<<(uint(a)%64) | y&b<<(uint(c)%64) | (y&d<<(uint(e)%64) | y&f<<(uint(g)%64)) | (int64(uint64(y)>>(uint(g)%64))&f | int64(uint64(y)>>(uint(e)%64))&d | (int64(uint64(y)>>(uint(c)%64))&b | int64(uint64(y)>>(uint(a)%64))))) * o
	n = K<<(uint(a)%64) | K&b<<(uint(c)%64) | (K&d<<(uint(e)%64) | K&f<<(uint(g)%64)) | (int64(uint64(K)>>(uint(g)%64))&f | int64(uint64(K)>>(uint(e)%64))&d | (int64(uint64(K)>>(uint(c)%64))&b | int64(uint64(K)>>(uint(a)%64)))) ^ y*p
	L = (n<<(uint(a)%64) | n&b<<(uint(c)%64) | (n&d<<(uint(e)%64) | n&f<<(uint(g)%64)) | (int64(uint64(n)>>(uint(g)%64))&f | int64(uint64(n)>>(uint(e)%64))&d | (int64(uint64(n)>>(uint(c)%64))&b | int64(uint64(n)>>(uint(a)%64))))) * V
	*(*int64)(unsafe.Add(h, uint32(i)+16)) = base.I64_rotl(L<<(uint(a)%64)|L&b<<(uint(c)%64)|(L&d<<(uint(e)%64)|L&f<<(uint(g)%64))|(int64(uint64(L)>>(uint(g)%64))&f|int64(uint64(L)>>(uint(e)%64))&d|(int64(uint64(L)>>(uint(c)%64))&b|int64(uint64(L)>>(uint(a)%64))))^n*W, n)
	af = 16
	aB = m.G0
	Q = aB - af
	m.G0 = Q
	if l1 != 0 {
		goto g
	}
	aC = 0
	aH = *(*int64)(unsafe.Add(h, _consts[38]))
	*(*int64)(unsafe.Add(h, uint32(i)+8)) = aH
	aI = *(*int64)(unsafe.Add(h, _consts[39]))
	*(*int64)(unsafe.Add(h, uint32(i))) = aI
h:
	m.G0 = Q + 16
	*(*int32)(unsafe.Add(h, uint32(l0)+56)) = 0
	*(*int32)(unsafe.Add(h, uint32(l0)+52)) = ab
	*(*int32)(unsafe.Add(h, uint32(l0)+48)) = ac
	aJ = *(*int64)(unsafe.Add(h, uint32(i)))
	*(*int64)(unsafe.Add(h, uint32(l0))) = aJ
	aK = *(*int64)(unsafe.Add(h, uint32(i)+8))
	*(*int64)(unsafe.Add(h, uint32(l0)+8)) = aK
	aL = *(*int64)(unsafe.Add(h, uint32(i)+16))
	*(*int64)(unsafe.Add(h, uint32(l0)+16)) = aL
	aM = *(*int64)(unsafe.Add(h, uint32(i)+24))
	*(*int64)(unsafe.Add(h, uint32(l0)+24)) = aM
	aN = *(*int64)(unsafe.Add(h, uint32(i)+32))
	*(*int64)(unsafe.Add(h, uint32(l0)+32)) = aN
	aO = *(*int64)(unsafe.Add(h, uint32(i)+40))
	*(*int64)(unsafe.Add(h, uint32(l0)+40)) = aO
	m.G0 = i + 48
	return
i:
	Fn8571(m, 4, X)
	h = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn8594(m, 19759052, 35, 19624024)
	h = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aa = Fn12723(m, X)
	h = m.M
	if aa == 0 {
		goto i
	}
	ab = aa
	ac = l1
	goto d
g:
	if uint32(l1) < 15 {
		goto j
	}
	if 536870911 < uint32(l1) {
		goto k
	}
	aD = base.I32_div_u_s(l1<<3, int32(7))
	P = int32(1) << (uint(32-base.I32_clz(aD+-1)) % 32)
l:
	at = base.I64_extend_i32_u(af) * base.I64_extend_i32_u(P)
	if base.I32_wrap_i64(int64(uint64(at)>>32)) != 0 {
		goto a
	}
	aj = base.I32_wrap_i64(at)
	if 4294967288 < uint32(aj) {
		goto a
	}
	T = P + 8
	ak = (aj + 7) & -8
	O = T + ak
	if uint32(O) < uint32(T) {
		goto a
	}
	if 2147483640 < uint32(O) {
		goto a
	}
	if O != 0 {
		goto m
	}
	al = 8
n:
	am = al + ak
	if T == 0 {
		goto o
	}
	base.MemoryFill(m, am, int32(255), T)
o:
	*(*int32)(unsafe.Add(h, uint32(i)+12)) = 0
	an = P + -1
	*(*int32)(unsafe.Add(h, uint32(i)+4)) = an
	*(*int32)(unsafe.Add(h, uint32(i))) = am
	if uint32(P) < 9 {
		goto p
	}
	ao = int32(uint32(P)>>3) * 7
q:
	*(*int32)(unsafe.Add(h, uint32(i)+8)) = ao
	goto h
a:
	Fn8594(m, 19643026, 57, 19643056)
	h = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn8594(m, 19643026, 57, 19643056)
	h = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ag = 4
	ah = 8
	if uint32(l1) < uint32(ag) {
		goto r
	}
	ai = l1&ah + ah
s:
	P = ai
	goto l
r:
	ai = ag
	goto s
m:
	if 7 < uint32(O) {
		goto t
	}
	*(*int32)(unsafe.Add(h, uint32(Q)+12)) = 0
	aE = Fn12730(m, Q+12, 8, O)
	h = m.M
	if aE != 0 {
		goto u
	}
	aF = *(*int32)(unsafe.Add(h, uint32(Q)+12))
	Z = aF
v:
	if Z != 0 {
		al = Z
		goto n
	}
u:
	Fn8571(m, 8, O)
	h = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aG = Fn12722(m, O)
	h = m.M
	Z = aG
	goto v
p:
	ao = an
	goto q
}
func Fn10003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aq, gv, b, gw, gx, cC, gy, gz, N, cD, cE, gA, gB, gC, gD, cF int32
	var u, E, cG, cH, gE, h, cI, aM, gF, aN, gG, gH, gI, gJ, aO, gK int32
	var gL, cJ, cK, cL, gM, bX, v, gN, cM, gO, i, cN, aP, gP, aQ, gQ int32
	var gR, gS, gT, aR, gU, gV, cO, cP, cQ, gW, gX, aS, gY, gZ, g0, cR int32
	var g1, g2, O, cS, cT, g3, g4, g5, g6, cU, w, cV, cW, g7, j, cX int32
	var aT, g8, aU, g9, ha, hb, hc, aV, hd, he, cY, cZ, c0, hf, bY, hg int32
	var x, hh, c1, hi, k, c2, aW, hj, aX, hk, hl, hm, hn, aY, ho, hp int32
	var c3, c4, c5, hq, hr, bZ, hs, b0, ht, hu, hv, c6, hw, hx, P, c7 int32
	var c8, hy, hz, hA, hB, c9, ar, b1, hC, Q, b2, hD, hE, hF, da, db int32
	var W, hG, dc, dd, hH, de, hI, df, dg, hJ, dh, di, dj, hK, as, dk int32
	var dl, dm, aZ, a0, a1, F, hL, dn, do, hM, hN, dp, a2, hO, hP, hQ int32
	var hR, X, dq, dr, hS, hT, hU, hV, a3, ds, hW, dt, q, hX, Y, a4 int32
	var du, a5, dv, a6, a7, dw, dx, e, hY, hZ, h0, dy, h1, h2, R, dz int32
	var dA, h3, h4, h5, h6, dB, at, b3, h7, S, b4, h8, h9, ia, dC, dD int32
	var Z, ib, dE, dF, ic, dG, id, dH, dI, ie, dJ, dK, dL, ig, au, dM int32
	var dN, dO, a8, a9, ba, G, aa, ih, dP, bb, dQ, dR, dS, ii, b5, bc int32
	var ij, ik, il, dT, dU, dV, dW, ab, bd, dX, dY, im, dZ, d0, be, d1 int32
	var d2, c, r, in, io, ac, ip, iq, d3, ir, d4, is, f, d5, bf, it int32
	var bg, iu, iv, iw, bh, ix, d6, d7, d8, iy, d9, av, ea, eb, b6, bi int32
	var ec, iz, iA, iB, iC, iD, ad, iE, iF, ed, iG, iH, T, bj, ee, iI int32
	var aw, ae, iJ, iK, iL, b7, b8, b9, iM, ef, eg, ca, eh, ei, ej, ax int32
	var J, cb, ek, cc, bk, el, em, en, eo, ep, iN, K, iO, iP, iQ, cd int32
	var iR, iS, bl, eq, bm, er, ce, cf, d, s, iT, iU, es, af, et, bn int32
	var eu, cg, ev, ew, iV, bo, bp, iW, iX, iY, ag, iZ, i0, ex, y, ch int32
	var i1, ey, i2, l, ez, bq, i3, br, i4, i5, i6, i7, bs, i8, i9, eA int32
	var eB, eC, ja, eD, ay, eE, eF, eG, az, eH, eI, z, jb, jc, ah, jd int32
	var je, eJ, jf, eK, jg, n, eL, bt, jh, bu, ji, jj, jk, jl, bv, jm int32
	var jn, eM, eN, eO, jo, eP, aA, eQ, eR, eS, aB, eT, jp, A, jq, jr int32
	var ai, js, jt, eU, ju, eV, jv, o, eW, bw, jw, bx, jx, jy, jz, jA int32
	var by, jB, jC, eX, eY, eZ, jD, e0, jE, e1, aC, e2, e3, e4, aD, e5 int32
	var jF, jG, aj, jH, jI, jJ, jK, ak, jL, jM, e6, e7, e8, e9, jN, bz int32
	var g, jO, D, jP, jQ, fa, fb, bA, fc, fd, fe, ff, jR, jS, fg, fh int32
	var jT, jU, jV, H, jW, jX, al, jY, jZ, ci, fi, j0, t, j1, fj, bB int32
	var j2, j3, j4, bC, am, aE, j5, I, j6, an, fk, cj, j7, aF, bD, bE int32
	var j8, fl, fm, fn, U, L, j9, ka, ao, kb, kc, fo, kd, fp, ke, B int32
	var fq, bF, fr, ck, bG, bH, fs, ft, bI, kf, kg, kh, bJ, ki, kj, kk int32
	var fu, cl, cm, cn, bK, bL, co, aG, cp, cq, kl, km, fv, fw, aH, fx int32
	var fy, fz, fA, fB, fC, fD, cr, cs, bM, bN, bO, bP, bQ, ct, C, kn int32
	var ko, ap, kp, kq, fE, kr, fF, ks, p, fG, bR, kt, bS, ku, kv, kw int32
	var kx, bT, ky, kz, fH, fI, fJ, kA, fK, fL, aI, fM, cu, fN, fO, fP int32
	var cv, fQ, fR, kB, bU, kC, fS, fT, fU, fV, kD, fW, fX, kE, bV, kF int32
	var V, cw, fY, kG, fZ, cx, kH, kI, kJ, kK, kL, cy, cz, f0, f1, f2 int32
	var f3, f4, f5, f6, kM, f7, f8, aJ, f9, ga, gb, kN, bW, kO, gc, gd int32
	var ge, gf, gg, gh, cA, gi, gj, kP, kQ, gk, aK, gl, gm, aL, gn, kR int32
	var kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7 int64
	var k8, k9, la, lb, lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm, ln int64
	var lo, lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, lz, lA, lB, lC, lD int64
	var lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT int64
	var lU, lV, lW, lX, gp, lY, lZ, l4, l5, l6, l7, l8, l9, ma, mb, mc int64
	var md, me, mf, mg, mh, mi, mj, mk, ml, mm, mn, mo, mp, mq, mr, ms int64
	var mt, mu, mv, mw, mx, my, gq, mz, mA, mB, mC, mD, mE, mF, mG, mH int64
	var mI, mJ, mK, mL, mM, mN, mO, mP, mQ, mR, mS, mT, mU, mV, mW, mX int64
	var mY, mZ, m0, m1, m2, m3, m4, m5, m6, m7, m8, m9, na, nb, nc, nd int64
	var ne, nf, ng, nh, ni, nj, nk, nl, nm, nn, no, np, nq, nr, ns, nt int64
	var nu, nv, nw, nx, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ int64
	var nK, gr, nL, nM, nN, nO, nP, nQ, nR, nS, nT, nU, nV, nW, nX, nY int64
	var nZ, n0, n1, n2, n3, n4, n5, n6, n7, n8, n9, oa, ob, oc, od, oe int64
	var of, og, oh, oi, oj, ok, ol, om, on, oo, op, oq, or, cB, gs, gt int64
	var gu int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gY, ht, hJ, hY, ie, in, iz, iC, iX, jb, jq, jF, jI, jJ, jM, jW
	_, _ = j9, kn
	aq = 0
	gv = m.G0
	b = gv - 752
	m.G0 = b
	kS = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = kS
	gw = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b + 751
	if gw == 2 {
		cF = 20506260
		goto ao
	}
	gx = 20506256
	cC = b + 152
	gy = 0
	gz = m.G0
	N = gz - 32
	m.G0 = N
	cD = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = gy
	cE = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = cE
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = cD
	gA = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = gA
	kT = *(*int64)(unsafe.Add(a, uint32(cC)))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = kT
	gB = *(*int32)(unsafe.Add(a, _consts[41]))
	if gB != 2 {
		goto ap
	}
	Fn4273(m, cE)
	a = m.M
	gC = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = cD
	gD = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if gD == gC {
		goto G
	}
	Fn8563(m)
	a = m.M
G:
	m.G0 = N + 32
	cF = 20506260
ao:
	u = b + 152
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = 0
	gE = m.G0
	h = gE - 96
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = cH
	cI = Fn1799(m, E, cG, h+44)
	a = m.M
	if cI < cH {
		goto aq
	}
	if cI == 0 {
		goto ar
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h)+44))
	Fn8690(m, h, aM)
	a = m.M
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if gF == 0 {
		goto as
	}
	kU = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = kX
	cJ = 1
at:
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(cJ)
	cK = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cK {
		goto e
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = cL
	if cL != 0 {
		goto e
	}
	Fn2144(m, aM)
	a = m.M
e:
	m.G0 = h + 96
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if gM != 1 {
		goto au
	}
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = k5
av:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+78)) = cB
	gs = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+14)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+22)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+30)) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+38)) = cB
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cB
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gu
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gt
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gs
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 752
	return
ap:
	Fn8670(m, gx, N+8)
	a = m.M
	goto G
aw:
	Fn8570(m, aN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	*(*uint8)(unsafe.Add(a, uint32(u)+1)) = uint8(gL)
	cJ = 0
	goto at
ar:
	gK = 512
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(gK)
	goto e
aq:
	aN = Fn4125(m)
	a = m.M
	if aN == 0 {
		goto ax
	}
	gG = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	gH = *(*int32)(unsafe.Add(a, _consts[24]))
	if gH == 2 {
		goto ay
	}
	Fn8564(m, h+95)
	a = m.M
ay:
	gI = *(*int32)(unsafe.Add(a, _consts[27]))
	if gG == gI {
		goto aw
	}
	Fn8565(m, h+56, aN)
	a = m.M
az:
	gJ = 1
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(gJ)
	aO = h + 56
	kY = *(*int64)(unsafe.Add(a, uint32(aO)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(aO)+16))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(aO)+8))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(aO)))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = k1
	goto e
ax:
	Fn8566(m, h+56)
	a = m.M
	goto az
au:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+153)))
	if l2 == 0 {
		aS = bX
		goto H
	}
	if bX&255 != 2 {
		aS = bX
		goto H
	}
	v = b + 256
	gN = *(*int32)(unsafe.Add(a, uint32(l2)))
	cM = 0
	gO = m.G0
	i = gO - 96
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = cM
	cN = Fn1799(m, gN, cG, i+44)
	a = m.M
	if cN < cM {
		goto aA
	}
	if cN == 0 {
		goto aB
	}
	aP = *(*int32)(unsafe.Add(a, uint32(i)+44))
	Fn8690(m, i, aP)
	a = m.M
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if gP == 0 {
		goto aC
	}
	k6 = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = k9
	cO = 1
aD:
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(cO)
	cP = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cP {
		goto f
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = cQ
	if cQ != 0 {
		goto f
	}
	Fn2144(m, aP)
	a = m.M
f:
	m.G0 = i + 96
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+256)))
	if gW != 0 {
		goto av
	}
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+257)))
	aS = gX
H:
	gY = 0
	le = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = le
	gZ = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b + 751
	if gZ == 2 {
		cU = 20508740
		goto aE
	}
	g0 = 20508736
	cR = b + 152
	g1 = 0
	g2 = m.G0
	O = g2 - 32
	m.G0 = O
	cS = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = g1
	cT = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = cT
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = cS
	g3 = *(*int32)(unsafe.Add(a, uint32(cR)+8))
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = g3
	lf = *(*int64)(unsafe.Add(a, uint32(cR)))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = lf
	g4 = *(*int32)(unsafe.Add(a, _consts[43]))
	if g4 != 2 {
		goto aF
	}
	Fn4273(m, cT)
	a = m.M
	g5 = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = cS
	g6 = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if g6 == g5 {
		goto I
	}
	Fn8563(m)
	a = m.M
I:
	m.G0 = O + 32
	cU = 20508740
aE:
	w = b + 152
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = 0
	g7 = m.G0
	j = g7 - 96
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = cW
	cX = Fn1799(m, E, cV, j+44)
	a = m.M
	if cX < cW {
		goto aG
	}
	if cX == 0 {
		goto aH
	}
	aT = *(*int32)(unsafe.Add(a, uint32(j)+44))
	Fn8690(m, j, aT)
	a = m.M
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if g8 == 0 {
		goto aI
	}
	lg = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = lj
	cY = 1
aJ:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(cY)
	cZ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cZ {
		goto g
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = c0
	if c0 != 0 {
		goto g
	}
	Fn2144(m, aT)
	a = m.M
g:
	m.G0 = j + 96
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if hf != 1 {
		goto aK
	}
	lo = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = lr
aL:
	oo = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = oo
	op = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = op
	oq = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = oq
	or = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = or
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
aM:
	Fn8570(m, aQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	*(*uint8)(unsafe.Add(a, uint32(v)+1)) = uint8(gV)
	cO = 0
	goto aD
aB:
	gU = 512
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(gU)
	goto f
aA:
	aQ = Fn4125(m)
	a = m.M
	if aQ == 0 {
		goto aN
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	gR = *(*int32)(unsafe.Add(a, _consts[24]))
	if gR == 2 {
		goto aO
	}
	Fn8564(m, i+95)
	a = m.M
aO:
	gS = *(*int32)(unsafe.Add(a, _consts[27]))
	if gQ == gS {
		goto aM
	}
	Fn8565(m, i+56, aQ)
	a = m.M
aP:
	gT = 1
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(gT)
	aR = i + 56
	la = *(*int64)(unsafe.Add(a, uint32(aR)+24))
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(aR)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(aR)+8))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(aR)))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = ld
	goto f
aN:
	Fn8566(m, i+56)
	a = m.M
	goto aP
aF:
	Fn8670(m, g0, O+8)
	a = m.M
	goto I
aQ:
	Fn8570(m, aU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	he = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	*(*uint8)(unsafe.Add(a, uint32(w)+1)) = uint8(he)
	cY = 0
	goto aJ
aH:
	hd = 512
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(hd)
	goto g
aG:
	aU = Fn4125(m)
	a = m.M
	if aU == 0 {
		goto aR
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	ha = *(*int32)(unsafe.Add(a, _consts[24]))
	if ha == 2 {
		goto aS
	}
	Fn8564(m, j+95)
	a = m.M
aS:
	hb = *(*int32)(unsafe.Add(a, _consts[27]))
	if g9 == hb {
		goto aQ
	}
	Fn8565(m, j+56, aU)
	a = m.M
aT:
	hc = 1
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(hc)
	aV = j + 56
	lk = *(*int64)(unsafe.Add(a, uint32(aV)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(aV)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(aV)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(aV)))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = ln
	goto g
aR:
	Fn8566(m, j+56)
	a = m.M
	goto aT
aK:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+153)))
	if l2 == 0 {
		goto aU
	}
	if bY&255 == 2 {
		goto aV
	}
aU:
	hg = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+392)) = uint8(hg)
	*(*uint8)(unsafe.Add(a, uint32(b)+393)) = uint8(bY)
	bZ = bY
aW:
	Fn9486(m, b+432, l1, l2, 2)
	a = m.M
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+432)))
	if hs != 1 {
		goto aX
	}
	lA = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lD
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
aV:
	x = b + 392
	hh = *(*int32)(unsafe.Add(a, uint32(l2)))
	c1 = 0
	hi = m.G0
	k = hi - 96
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = c1
	c2 = Fn1799(m, hh, cV, k+44)
	a = m.M
	if c2 < c1 {
		goto aY
	}
	if c2 == 0 {
		goto aZ
	}
	aW = *(*int32)(unsafe.Add(a, uint32(k)+44))
	Fn8690(m, k, aW)
	a = m.M
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if hj == 0 {
		goto a0
	}
	ls = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = lv
	c3 = 1
a1:
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(c3)
	c4 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < c4 {
		goto h
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = c5
	if c5 != 0 {
		goto h
	}
	Fn2144(m, aW)
	a = m.M
h:
	m.G0 = k + 96
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+392)))
	if hq != 0 {
		goto aL
	}
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+393)))
	bZ = hr
	goto aW
a2:
	Fn8570(m, aX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	*(*uint8)(unsafe.Add(a, uint32(x)+1)) = uint8(hp)
	c3 = 0
	goto a1
aZ:
	ho = 512
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(ho)
	goto h
aY:
	aX = Fn4125(m)
	a = m.M
	if aX == 0 {
		goto a3
	}
	hk = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	hl = *(*int32)(unsafe.Add(a, _consts[24]))
	if hl == 2 {
		goto a4
	}
	Fn8564(m, k+95)
	a = m.M
a4:
	hm = *(*int32)(unsafe.Add(a, _consts[27]))
	if hk == hm {
		goto a2
	}
	Fn8565(m, k+56, aX)
	a = m.M
a5:
	hn = 1
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(hn)
	aY = k + 56
	lw = *(*int64)(unsafe.Add(a, uint32(aY)+24))
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(aY)+16))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(aY)+8))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(aY)))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = lz
	goto h
a3:
	Fn8566(m, k+56)
	a = m.M
	goto a5
aX:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+433)))
	ht = 0
	lE = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = lE
	hu = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b + 751
	if hu == 2 {
		c9 = 20508900
		goto a6
	}
	hv = 20508896
	c6 = b + 152
	hw = 0
	hx = m.G0
	P = hx - 32
	m.G0 = P
	c7 = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = hw
	c8 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = c8
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = c7
	hy = *(*int32)(unsafe.Add(a, uint32(c6)+8))
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = hy
	lF = *(*int64)(unsafe.Add(a, uint32(c6)))
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = lF
	hz = *(*int32)(unsafe.Add(a, _consts[45]))
	if hz != 2 {
		goto a7
	}
	Fn4273(m, c8)
	a = m.M
	hA = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = c7
	hB = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if hB == hA {
		goto J
	}
	Fn8563(m)
	a = m.M
J:
	m.G0 = P + 32
	c9 = 20508900
a6:
	ar = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	b1 = b + 152
	hC = m.G0
	Q = hC - 16
	m.G0 = Q
	b2 = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if b2 == 20193232 {
		goto y
	}
	hD = *(*int32)(unsafe.Add(a, uint32(b2+84)))
	if hD&536870912 != 0 {
		goto y
	}
	hE = Fn2627(m, b2, 20193232)
	a = m.M
	if hE != 0 {
		goto y
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b1))) = 0
	a1 = -1
K:
	m.G0 = Q + 16
	if a1 < 0 {
		goto a8
	}
	if a1 == 0 {
		goto a9
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if b0&255 != 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = F
	Fn9804(m, b+152, b+256, l2, l3)
	a = m.M
	hL = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if hL == 0 {
		goto bb
	}
	lG = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lJ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	dn = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dn {
		goto a
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = do
	if do != 0 {
		goto a
	}
	Fn2144(m, F)
	a = m.M
	goto a
a7:
	Fn8670(m, hv, P+8)
	a = m.M
	goto J
bc:
	Fn8594(m, 19765812, 145, 19619776)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	kR = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if b9 == 0 {
		goto be
	}
	Fn8571(m, b9, kR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	Fn8570(m, a2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if e == 0 {
		goto a
	}
	gm = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = gm + -1
	if gm != 1 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b+92)))
	Fn9752(m, aL+8)
	a = m.M
	if aL == -1 {
		goto L
	}
	gn = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = gn + -1
	if gn != 1 {
		goto L
	}
	Fn12725(m, aL)
	a = m.M
L:
	goto a
i:
	r = b + 152
	in = 20508760
	io = m.G0
	ac = io - 16
	m.G0 = ac
	mf = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(ac)+4)) = mf
	ip = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ac + 15
	if ip != 2 {
		goto bg
	}
	d3 = 20508772
bh:
	m.G0 = ac + 16
	ir = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = 0
	is = m.G0
	f = is - 96
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = d4
	d5 = Fn1799(m, E, ir, f+44)
	a = m.M
	if d5 < d4 {
		goto bi
	}
	if d5 == 0 {
		goto bj
	}
	bf = *(*int32)(unsafe.Add(a, uint32(f)+44))
	Fn8810(m, f, bf)
	a = m.M
	it = *(*int32)(unsafe.Add(a, uint32(f)))
	if it == 0 {
		goto bk
	}
	mg = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = mj
	d6 = 1
bl:
	*(*int32)(unsafe.Add(a, uint32(r))) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < d7 {
		goto j
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = d8
	if d8 != 0 {
		goto j
	}
	Fn2144(m, bf)
	a = m.M
j:
	m.G0 = f + 96
	iy = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if iy == 0 {
		goto bm
	}
	mp = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ms
	if c == 0 {
		goto b
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = d9 + -1
	if d9 != 1 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(b+96)))
	Fn9752(m, av+8)
	a = m.M
	if av == -1 {
		goto M
	}
	ea = *(*int32)(unsafe.Add(a, uint32(av)+4))
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = ea + -1
	if ea != 1 {
		goto M
	}
	Fn12725(m, av)
	a = m.M
M:
	goto b
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = G
	Fn9804(m, b+152, b+256, l2, l3)
	a = m.M
	im = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if im != 1 {
		goto bo
	}
	mb = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = mc
	md = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = me
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	dZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dZ {
		goto b
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d0
	if d0 != 0 {
		goto b
	}
	Fn2144(m, G)
	a = m.M
	goto b
bp:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dY
	c = dY
	goto i
N:
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = l8
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ma
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
bq:
	ab = b + 712
	bd = Fn12722(m, 8)
	a = m.M
	if bd != 0 {
		goto br
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = 54
	*(*int32)(unsafe.Add(a, uint32(a6))) = 19607640
	dT = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(dT)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578008
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = a6
	dU = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = dU
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(dT)
	*(*int32)(unsafe.Add(a, uint32(l0))) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dV {
		goto a
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dW
	if dW != 0 {
		goto a
	}
	Fn2144(m, F)
	a = m.M
	goto a
k:
	hY = 0
	lS = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = lS
	hZ = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b + 751
	if hZ == 2 {
		dB = 20508756
		goto bt
	}
	h0 = 20508752
	dy = b + 152
	h1 = 0
	h2 = m.G0
	R = h2 - 32
	m.G0 = R
	dz = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = h1
	dA = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = dA
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = dz
	h3 = *(*int32)(unsafe.Add(a, uint32(dy)+8))
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = h3
	lT = *(*int64)(unsafe.Add(a, uint32(dy)))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = lT
	h4 = *(*int32)(unsafe.Add(a, _consts[49]))
	if h4 != 2 {
		goto bu
	}
	Fn4273(m, dA)
	a = m.M
	h5 = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = dz
	h6 = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if h6 == h5 {
		goto O
	}
	Fn8563(m)
	a = m.M
O:
	m.G0 = R + 32
	dB = 20508756
bt:
	at = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	b3 = b + 256
	h7 = m.G0
	S = h7 - 16
	m.G0 = S
	b4 = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if b4 == 20193232 {
		goto z
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(b4+84)))
	if h8&536870912 != 0 {
		goto z
	}
	h9 = Fn2627(m, b4, 20193232)
	a = m.M
	if h9 != 0 {
		goto z
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b3))) = 0
	ba = -1
P:
	m.G0 = S + 16
	if ba < 0 {
		goto bv
	}
	if ba == 0 {
		goto bp
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if b0&255 == 0 {
		goto bn
	}
	aa = b + 152
	ih = m.G0
	dP = ih - 16
	m.G0 = dP
	bb = Fn12722(m, 8)
	a = m.M
	if bb == 0 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = 19607793
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = 59
	dQ = 0
	*(*uint8)(unsafe.Add(a, uint32(aa)+28)) = uint8(dQ)
	*(*int32)(unsafe.Add(a, uint32(aa)+24)) = 19578008
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = bb
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(dQ)
	m.G0 = dP + 16
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	lU = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lX
	dR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dR {
		goto b
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dS
	if dS != 0 {
		goto b
	}
	Fn2144(m, G)
	a = m.M
	goto b
bb:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a7
	dw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dw {
		e = a7
		goto k
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dx
	if dx != 0 {
		e = a7
		goto k
	}
	Fn2144(m, F)
	a = m.M
	e = a7
	goto k
ba:
	a6 = Fn12723(m, 8)
	a = m.M
	if a6 != 0 {
		goto bs
	}
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dv
	e = dv
	goto k
a8:
	hM = 0
	hN = *(*int32)(unsafe.Add(a, _consts[6]))
	dp = hN + 88
	a2 = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = hM
	if a2 == 0 {
		goto bx
	}
	hO = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	hP = *(*int32)(unsafe.Add(a, _consts[24]))
	if hP == 2 {
		goto by
	}
	hQ = 0
	hR = m.G0
	X = hR - 16
	m.G0 = X
	dq = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = hQ
	dr = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = dr
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = dq
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = b + 751
	hS = *(*int32)(unsafe.Add(a, _consts[24]))
	if hS != 2 {
		goto bz
	}
	Fn4273(m, dr)
	a = m.M
	hT = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = dq
	hU = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if hU == hT {
		goto Q
	}
	Fn8563(m)
	a = m.M
Q:
	m.G0 = X + 16
by:
	hV = *(*int32)(unsafe.Add(a, _consts[27]))
	if hO == hV {
		goto bf
	}
	a3 = b + 680
	ds = 0
	hW = m.G0
	dt = 48
	q = hW - dt
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = a2
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+8)) = uint8(ds)
	*(*uint8)(unsafe.Add(a, uint32(q)+36)) = uint8(ds)
	hX = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+47)) = uint8(hX)
	Fn11411(m, q+36, q+47)
	a = m.M
	lK = *(*int64)(unsafe.Add(a, uint32(q)+32))
	*(*int64)(unsafe.Add(a, uint32(a3)+24)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(a3)+16)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(a3)+8)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(a3))) = lN
	m.G0 = q + dt
bA:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	a5 = b + 680
	lO = *(*int64)(unsafe.Add(a, uint32(a5)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(a5)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(a5)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(a5)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lR
	goto a
y:
	hF = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	if hF != 20225472 {
		goto bB
	}
	da = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	if da != -1 {
		dj = da
		goto R
	}
bB:
	db = Fn2165(m, ar)
	a = m.M
	if db != -1 {
		dj = db
		goto R
	}
	W = Fn4125(m)
	a = m.M
	hG = *(*int32)(unsafe.Add(a, uint32(W+4)))
	dc = *(*int32)(unsafe.Add(a, _consts[3]))
	if hG == dc {
		goto bC
	}
	Fn4105(m, W)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b1))) = 0
	a1 = -1
	goto K
R:
	hK = Fn1781(m, E, ar, dj, Q+12)
	a = m.M
	if hK != -3 {
		goto bD
	}
	aZ = 0
	a0 = -1
B:
	*(*int32)(unsafe.Add(a, uint32(b1))) = aZ
	a1 = a0
	goto K
bC:
	dd = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if dd != 20193232 {
		goto bE
	}
	df = 17036955
	dg = dc
bF:
	*(*int32)(unsafe.Add(a, uint32(Q))) = ar
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = W
	hJ = Fn4103(m, dg, df, Q)
	a = m.M
	dh = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dh {
		goto A
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = di
	if di != 0 {
		goto A
	}
	Fn2144(m, W)
	a = m.M
	goto A
bE:
	hH = Fn2627(m, dd, 20193232)
	a = m.M
	if hH != 0 {
		goto bG
	}
	de = 17036996
bH:
	hI = *(*int32)(unsafe.Add(a, _consts[3]))
	df = de
	dg = hI
	goto bF
bG:
	de = 17036955
	goto bH
bD:
	as = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if as == 0 {
		dk = 0
		aZ = dk
		a0 = dk
		goto B
	}
	dl = 1
	dm = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dm {
		aZ = as
		a0 = dl
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dm + 1
	aZ = as
	a0 = dl
	goto B
bx:
	Y = b + 680
	a4 = Fn12722(m, 8)
	a = m.M
	if a4 != 0 {
		goto bI
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	Fn11406(m, X+4)
	a = m.M
	goto Q
bI:
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(a4))) = 19765396
	du = 0
	*(*uint8)(unsafe.Add(a, uint32(Y)+28)) = uint8(du)
	*(*int32)(unsafe.Add(a, uint32(Y)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = a4
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(du)
	goto bA
bu:
	Fn8670(m, h0, R+8)
	a = m.M
	goto O
bv:
	ii = m.G0
	b5 = ii - 16
	m.G0 = b5
	bc = Fn4125(m)
	a = m.M
	if bc == 0 {
		gp = 0
		goto bJ
	}
	ij = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	ik = *(*int32)(unsafe.Add(a, _consts[24]))
	if ik == 2 {
		goto bK
	}
	Fn8564(m, b5+15)
	a = m.M
bK:
	il = *(*int32)(unsafe.Add(a, _consts[27]))
	if ij == il {
		goto bL
	}
	Fn8565(m, b+160, bc)
	a = m.M
	gp = 1
bJ:
	*(*int64)(unsafe.Add(a, uint32(b+152))) = gp
	m.G0 = b5 + 16
	lY = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if lY != 1 {
		goto bq
	}
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = lZ
	l4 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = l4
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = l5
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = l6
	goto N
z:
	ia = *(*int32)(unsafe.Add(a, uint32(at+4)))
	if ia != 20225472 {
		goto bM
	}
	dC = *(*int32)(unsafe.Add(a, uint32(at+12)))
	if dC != -1 {
		dL = dC
		goto S
	}
bM:
	dD = Fn2165(m, at)
	a = m.M
	if dD != -1 {
		dL = dD
		goto S
	}
	Z = Fn4125(m)
	a = m.M
	ib = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	dE = *(*int32)(unsafe.Add(a, _consts[3]))
	if ib == dE {
		goto bN
	}
	Fn4105(m, Z)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b3))) = 0
	ba = -1
	goto P
S:
	ig = Fn1781(m, E, at, dL, S+12)
	a = m.M
	if ig != -3 {
		goto bO
	}
	a8 = 0
	a9 = -1
D:
	*(*int32)(unsafe.Add(a, uint32(b3))) = a8
	ba = a9
	goto P
bN:
	dF = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if dF != 20193232 {
		goto bP
	}
	dH = 17036955
	dI = dE
bQ:
	*(*int32)(unsafe.Add(a, uint32(S))) = at
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = Z
	ie = Fn4103(m, dI, dH, S)
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dJ {
		goto C
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dK
	if dK != 0 {
		goto C
	}
	Fn2144(m, Z)
	a = m.M
	goto C
bP:
	ic = Fn2627(m, dF, 20193232)
	a = m.M
	if ic != 0 {
		goto bR
	}
	dG = 17036996
bS:
	id = *(*int32)(unsafe.Add(a, _consts[3]))
	dH = dG
	dI = id
	goto bQ
bR:
	dG = 17036955
	goto bS
bO:
	au = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if au == 0 {
		dM = 0
		a8 = dM
		a9 = dM
		goto D
	}
	dN = 1
	dO = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dO {
		a8 = au
		a9 = dN
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dO + 1
	a8 = au
	a9 = dN
	goto D
bw:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	Fn8570(m, bc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	goto N
br:
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(bd))) = 19765396
	dX = 0
	*(*uint8)(unsafe.Add(a, uint32(ab)+28)) = uint8(dX)
	*(*int32)(unsafe.Add(a, uint32(ab)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = bd
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(dX)
	goto bT
bo:
	be = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = be
	d1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < d1 {
		c = be
		goto i
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d2
	if d2 != 0 {
		c = be
		goto i
	}
	Fn2144(m, G)
	a = m.M
	c = be
	goto i
bg:
	iq = Fn8648(m, 20508768, ac)
	a = m.M
	d3 = iq
	goto bh
bU:
	Fn8570(m, bg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	ix = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ix
	mo = *(*int64)(unsafe.Add(a, uint32(f)+4))
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = mo
	d6 = 0
	goto bl
bj:
	*(*int64)(unsafe.Add(a, uint32(r))) = -4294967296
	goto j
bi:
	bg = Fn4125(m)
	a = m.M
	if bg == 0 {
		goto bV
	}
	iu = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	iv = *(*int32)(unsafe.Add(a, _consts[24]))
	if iv == 2 {
		goto bW
	}
	Fn8564(m, f+95)
	a = m.M
bW:
	iw = *(*int32)(unsafe.Add(a, _consts[27]))
	if iu == iw {
		goto bU
	}
	Fn8565(m, f+56, bg)
	a = m.M
bX:
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	bh = f + 56
	mk = *(*int64)(unsafe.Add(a, uint32(bh)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(bh)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(bh)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(bh)))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = mn
	goto j
bV:
	Fn8566(m, f+56)
	a = m.M
	goto bX
bm:
	eb = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if eb == -1 {
		goto bY
	}
	mt = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = mt
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eb
bZ:
	iC = 20508776
	iD = m.G0
	ad = iD - 16
	m.G0 = ad
	mu = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(ad)+4)) = mu
	iE = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ad + 15
	if iE != 2 {
		goto b0
	}
	ed = 20508788
b1:
	m.G0 = ad + 16
	Fn9425(m, b+152, E, ed)
	a = m.M
	iG = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if iG != 1 {
		goto b2
	}
	mv = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = my
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	iH = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if iH != 0 {
		goto T
	}
U:
	if c == 0 {
		goto b
	}
	gk = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = gk + -1
	if gk != 1 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b+96)))
	Fn9752(m, aK+8)
	a = m.M
	if aK == -1 {
		goto V
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = gl + -1
	if gl != 1 {
		goto V
	}
	Fn12725(m, aK)
	a = m.M
V:
	goto b
bY:
	b6 = b + 100
	bi = Fn12722(m, 5)
	a = m.M
	if bi != 0 {
		goto b3
	}
	Fn8633(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	goto bZ
b3:
	ec = 5
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = ec
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(b6))) = ec
	iz = 0
	iA = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	*(*uint8)(unsafe.Add(a, uint32(bi)+4)) = uint8(iA)
	iB = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(bi))) = iB
	goto b4
b0:
	iF = Fn8648(m, 20508784, ad)
	a = m.M
	ed = iF
	goto b1
T:
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn12726(m, kQ)
	a = m.M
	goto U
b2:
	T = b + 152
	bj = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ee = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	iI = m.G0
	aw = iI - 16
	m.G0 = aw
	gq = base.I64_extend_i32_u(int32(76)) * base.I64_extend_i32_u(ee)
	if base.I32_wrap_i64(int64(uint64(gq)>>32)) != 0 {
		goto W
	}
	ae = base.I32_wrap_i64(gq)
	if 2147483644 < uint32(ae) {
		goto W
	}
	if ae != 0 {
		goto b5
	}
	*(*int64)(unsafe.Add(a, uint32(T)+4)) = 17179869184
b6:
	b8 = 0
X:
	*(*int32)(unsafe.Add(a, uint32(T))) = b8
	m.G0 = aw + 16
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	iM = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if iM == 1 {
		goto bd
	}
	if aS&255 == 2 {
		goto b7
	}
	ef = aS
b8:
	if bZ&255 == 2 {
		goto b9
	}
	eg = bZ
ca:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = ca
	eh = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = b9
	ei = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bj
	ej = b + 208
	ax = b + 472 | 4
	J = b + 116
	cb = bj
	ek = eh
	cc = 72
	bk = ca
	el = aq
	em = aq
	en = aq
	eo = aq
	ep = aq
cb:
	iN = m.G0
	K = iN - 16
	m.G0 = K
	iO = *(*int32)(unsafe.Add(a, uint32(J)+4))
	iP = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	if iO != iP {
		goto cc
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if iQ == -1 {
		goto cd
	}
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = cd
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = cd
	iR = Fn1786(m, cb, J, K+8, K+12)
	a = m.M
	if iR != 0 {
		goto ce
	}
	ce = J
	cf = cd
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ce
	*(*int32)(unsafe.Add(a, uint32(b))) = cf
	m.G0 = K + 16
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == 0 {
		goto cf
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iT = *(*int32)(unsafe.Add(a, uint32(s)+4))
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(iT)+87)))
	if iU&32 != 0 {
		goto cg
	}
	es = *(*int32)(unsafe.Add(a, _consts[28]))
	if 1073741823 < es {
		goto ch
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = es + 1
ch:
	af = b + 152
	et = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < et {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = et + 1
ci:
	bn = Fn12722(m, 8)
	a = m.M
	if bn != 0 {
		goto cj
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 0
	b8 = 1
	goto X
b5:
	if 3 < uint32(ae) {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = 0
	iJ = Fn12730(m, aw+12, 4, ae)
	a = m.M
	if iJ != 0 {
		goto cl
	}
	iK = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	b7 = iK
cm:
	if b7 != 0 {
		goto cn
	}
cl:
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 4
	b8 = 1
	goto X
cn:
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = ee
	goto b6
ck:
	iL = Fn12722(m, ae)
	a = m.M
	b7 = iL
	goto cm
b7:
	ef = 0
	goto b8
b9:
	eg = 0
	goto ca
c:
	ge = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ge {
		goto Z
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gf
	if gf != 0 {
		goto Z
	}
	Fn2144(m, s)
	a = m.M
Z:
	gg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gg {
		goto aa
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gh
	if gh != 0 {
		goto aa
	}
	Fn2144(m, d)
	a = m.M
aa:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+112))
	gi = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < gi {
		goto ab
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = gj
	if gj != 0 {
		goto ab
	}
	Fn2144(m, cA)
	a = m.M
ab:
	Fn9802(m, b+324)
	a = m.M
	kP = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if kP == 0 {
		goto U
	}
	goto T
l:
	kN = 0
	bW = *(*int32)(unsafe.Add(a, uint32(b+128)))
	kO = *(*int32)(unsafe.Add(a, _consts[25]))
	if kN < kO {
		goto co
	}
	Fn8601(m, bW)
	a = m.M
cp:
	goto c
E:
	ga = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ga {
		goto l
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gb
	if gb != 0 {
		goto l
	}
	Fn2144(m, I)
	a = m.M
	goto l
ac:
	f7 = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = f8 + -1
	if f8 != f7 {
		goto E
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b+148)))
	Fn9752(m, aJ+8)
	a = m.M
	if aJ == -1 {
		goto ad
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = f9 + -1
	if f9 != 1 {
		goto ad
	}
	Fn12725(m, aJ)
	a = m.M
ad:
	goto E
cq:
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = fu
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = cl
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cm
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cn
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bK
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bL
	goto ac
cd:
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = -1
	Fn8594(m, 19590479, 81, 19590520)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = -1
	Fn8594(m, 19590536, 81, 19590576)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	iS = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = iS + -1
	bl = *(*int32)(unsafe.Add(a, uint32(K)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741824 <= eq {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = eq + 1
cr:
	bm = *(*int32)(unsafe.Add(a, uint32(K)+12))
	er = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < er {
		ce = bm
		cf = bl
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = er + 1
	ce = bm
	cf = bl
	goto Y
cg:
	g = b + 472
	jO = m.G0
	D = jO - 48
	m.G0 = D
	jP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(jP)+87)))
	if jQ&16 != 0 {
		goto cs
	}
	fa = *(*int32)(unsafe.Add(a, _consts[54]))
	if 1073741823 < fa {
		goto ct
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = fa + 1
ct:
	fb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fb {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fb + 1
cu:
	bA = Fn12722(m, 8)
	a = m.M
	if bA == 0 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(bA))) = d
	fc = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(fc)
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = bA
	fd = 1
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = fd
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(fc)
	*(*int32)(unsafe.Add(a, uint32(g))) = fd
m:
	m.G0 = D + 48
	jU = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if jU != 1 {
		goto cw
	}
	nt = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = nw
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto c
cf:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ev = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ev {
		goto ae
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = ew
	if ew != 0 {
		goto ae
	}
	Fn2144(m, cg)
	a = m.M
ae:
	iV = *(*int32)(unsafe.Add(a, uint32(b)+328))
	Fn10086(m, b+336, iV, bk)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+104))
	iW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	iX = 20508840
	iY = m.G0
	ag = iY - 16
	m.G0 = ag
	mD = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(ag)+4)) = mD
	iZ = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ag + 15
	if iZ != 2 {
		goto cx
	}
	ex = 20508852
cy:
	m.G0 = ag + 16
	if l2 == 0 {
		goto cz
	}
	y = b + 552
	ch = *(*int32)(unsafe.Add(a, uint32(l2)))
	i1 = *(*int32)(unsafe.Add(a, uint32(ex)))
	ey = 0
	i2 = m.G0
	l = i2 - 96
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = ey
	ez = Fn1799(m, ch, i1, l+44)
	a = m.M
	if ez < ey {
		goto cA
	}
	if ez == 0 {
		goto cB
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l)+44))
	Fn8690(m, l, bq)
	a = m.M
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if i3 == 0 {
		goto cC
	}
	mE = *(*int64)(unsafe.Add(a, uint32(l)+32))
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = mH
	eA = 1
cD:
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(eA)
	eB = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < eB {
		goto n
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = eC
	if eC != 0 {
		goto n
	}
	Fn2144(m, bq)
	a = m.M
n:
	m.G0 = l + 96
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(b)+552)))
	if ja != 1 {
		goto cE
	}
	mM = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mP
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if c == 0 {
		goto o
	}
	eD = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = eD + -1
	if eD != 1 {
		goto o
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b+48)))
	Fn9752(m, ay+8)
	a = m.M
	if ay == -1 {
		goto o
	}
	eE = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = eE + -1
	if eE != 1 {
		goto o
	}
	Fn12725(m, ay)
	a = m.M
o:
	if e == 0 {
		goto p
	}
	eF = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = eF + -1
	if eF != 1 {
		goto p
	}
	eG = 8
	az = *(*int32)(unsafe.Add(a, uint32(b+eG)))
	Fn9752(m, az+eG)
	a = m.M
	if az == -1 {
		goto p
	}
	eH = *(*int32)(unsafe.Add(a, uint32(az)+4))
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = eH + -1
	if eH != 1 {
		goto p
	}
	Fn12725(m, az)
	a = m.M
p:
	if bo != 0 {
		Fn12726(m, bp)
		a = m.M
	}
	Fn9802(m, b+324)
	a = m.M
	Fn9785(m, b+336)
	a = m.M
	goto a
cF:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	mz = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mC
	goto c
cj:
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = 20190240
	*(*int32)(unsafe.Add(a, uint32(bn))) = s
	eu = 0
	*(*uint8)(unsafe.Add(a, uint32(af)+28)) = uint8(eu)
	*(*int32)(unsafe.Add(a, uint32(af)+24)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = bn
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(eu)
	goto cF
cx:
	i0 = Fn8648(m, 20508848, ag)
	a = m.M
	ex = i0
	goto cy
af:
	jN = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = jN
	ni = *(*int64)(unsafe.Add(a, uint32(b)+324))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = no
	np = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = np
	base.MemoryCopy(m, b+160, b+256, int32(68))
	*(*uint8)(unsafe.Add(a, uint32(b)+253)) = uint8(e9)
	*(*uint8)(unsafe.Add(a, uint32(b)+252)) = uint8(e8)
	*(*uint8)(unsafe.Add(a, uint32(b)+251)) = uint8(b0)
	*(*uint8)(unsafe.Add(a, uint32(b)+250)) = uint8(e7)
	*(*uint8)(unsafe.Add(a, uint32(b)+249)) = uint8(eg)
	*(*uint8)(unsafe.Add(a, uint32(b)+248)) = uint8(ef)
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = iW
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 8
	bz = Fn12722(m, 112)
	a = m.M
	if bz != 0 {
		goto cG
	}
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	jF = 20508856
	jG = m.G0
	aj = jG - 16
	m.G0 = aj
	ng = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(aj)+4)) = ng
	jH = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(aj))) = aj + 15
	if jH != 2 {
		goto cH
	}
cI:
	m.G0 = aj + 16
	jJ = 20508872
	jK = m.G0
	ak = jK - 16
	m.G0 = ak
	nh = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(ak)+4)) = nh
	jL = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(ak))) = ak + 15
	if jL != 2 {
		goto cJ
	}
cK:
	m.G0 = ak + 16
	e6 = 2
	e7 = 1
	e8 = e6
	e9 = e6
	goto af
cL:
	Fn8570(m, br)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cC:
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	*(*uint8)(unsafe.Add(a, uint32(y)+1)) = uint8(i9)
	eA = 0
	goto cD
cB:
	i8 = 512
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(i8)
	goto n
cA:
	br = Fn4125(m)
	a = m.M
	if br == 0 {
		goto cM
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(br)+4))
	i5 = *(*int32)(unsafe.Add(a, _consts[24]))
	if i5 == 2 {
		goto cN
	}
	Fn8564(m, l+95)
	a = m.M
cN:
	i6 = *(*int32)(unsafe.Add(a, _consts[27]))
	if i4 == i6 {
		goto cL
	}
	Fn8565(m, l+56, br)
	a = m.M
cO:
	i7 = 1
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(i7)
	bs = l + 56
	mI = *(*int64)(unsafe.Add(a, uint32(bs)+24))
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(bs)+16))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(bs)+8))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(bs)))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = mL
	goto n
cM:
	Fn8566(m, l+56)
	a = m.M
	goto cO
cE:
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+553)))
	z = b + 592
	jb = 20508856
	jc = m.G0
	ah = jc - 16
	m.G0 = ah
	mQ = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(ah)+4)) = mQ
	jd = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ah + 15
	if jd != 2 {
		goto cP
	}
	eJ = 20508868
cQ:
	m.G0 = ah + 16
	jf = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = 0
	jg = m.G0
	n = jg - 96
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = eK
	eL = Fn1799(m, ch, jf, n+44)
	a = m.M
	if eL < eK {
		goto cR
	}
	if eL == 0 {
		goto cS
	}
	bt = *(*int32)(unsafe.Add(a, uint32(n)+44))
	Fn8690(m, n, bt)
	a = m.M
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if jh == 0 {
		goto cT
	}
	mR = *(*int64)(unsafe.Add(a, uint32(n)+32))
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = mU
	eM = 1
cU:
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(eM)
	eN = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < eN {
		goto q
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = eO
	if eO != 0 {
		goto q
	}
	Fn2144(m, bt)
	a = m.M
q:
	m.G0 = n + 96
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+592)))
	if jo != 1 {
		goto cV
	}
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = m2
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Fn9785(m, b+336)
	a = m.M
	if c == 0 {
		goto r
	}
	eP = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = eP + -1
	if eP != 1 {
		goto r
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b+48)))
	Fn9752(m, aA+8)
	a = m.M
	if aA == -1 {
		goto r
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = eQ + -1
	if eQ != 1 {
		goto r
	}
	Fn12725(m, aA)
	a = m.M
r:
	if e == 0 {
		goto s
	}
	eR = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = eR + -1
	if eR != 1 {
		goto s
	}
	eS = 8
	aB = *(*int32)(unsafe.Add(a, uint32(b+eS)))
	Fn9752(m, aB+eS)
	a = m.M
	if aB == -1 {
		goto s
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = eT + -1
	if eT != 1 {
		goto s
	}
	Fn12725(m, aB)
	a = m.M
s:
	if bo != 0 {
		Fn12726(m, bp)
		a = m.M
	}
	Fn9802(m, b+324)
	a = m.M
	goto a
cP:
	je = Fn8648(m, 20508864, ah)
	a = m.M
	eJ = je
	goto cQ
cW:
	Fn8570(m, bu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cT:
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	*(*uint8)(unsafe.Add(a, uint32(z)+1)) = uint8(jn)
	eM = 0
	goto cU
cS:
	jm = 512
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(jm)
	goto q
cR:
	bu = Fn4125(m)
	a = m.M
	if bu == 0 {
		goto cX
	}
	ji = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	jj = *(*int32)(unsafe.Add(a, _consts[24]))
	if jj == 2 {
		goto cY
	}
	Fn8564(m, n+95)
	a = m.M
cY:
	jk = *(*int32)(unsafe.Add(a, _consts[27]))
	if ji == jk {
		goto cW
	}
	Fn8565(m, n+56, bu)
	a = m.M
cZ:
	jl = 1
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(jl)
	bv = n + 56
	mV = *(*int64)(unsafe.Add(a, uint32(bv)+24))
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(bv)+16))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(bv)+8))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(bv)))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = mY
	goto q
cX:
	Fn8566(m, n+56)
	a = m.M
	goto cZ
cV:
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+593)))
	A = b + 632
	jq = 20508872
	jr = m.G0
	ai = jr - 16
	m.G0 = ai
	m3 = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(ai)+4)) = m3
	js = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ai + 15
	if js != 2 {
		goto c0
	}
	eU = 20508884
c1:
	m.G0 = ai + 16
	ju = *(*int32)(unsafe.Add(a, uint32(eU)))
	eV = 0
	jv = m.G0
	o = jv - 96
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = eV
	eW = Fn1799(m, ch, ju, o+44)
	a = m.M
	if eW < eV {
		goto c2
	}
	if eW == 0 {
		goto c3
	}
	bw = *(*int32)(unsafe.Add(a, uint32(o)+44))
	Fn8690(m, o, bw)
	a = m.M
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if jw == 0 {
		goto c4
	}
	m4 = *(*int64)(unsafe.Add(a, uint32(o)+32))
	*(*int64)(unsafe.Add(a, uint32(A)+32)) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = m7
	eX = 1
c5:
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(eX)
	eY = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < eY {
		goto t
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = eZ
	if eZ != 0 {
		goto t
	}
	Fn2144(m, bw)
	a = m.M
t:
	m.G0 = o + 96
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+632)))
	if jD != 0 {
		goto c6
	}
	if eI == 2 {
		goto c7
	}
	e0 = eI
c8:
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+633)))
	e7 = e0
	e8 = jp
	e9 = jE
	goto af
c0:
	jt = Fn8648(m, 20508880, ai)
	a = m.M
	eU = jt
	goto c1
c9:
	Fn8570(m, bx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c4:
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	*(*uint8)(unsafe.Add(a, uint32(A)+1)) = uint8(jC)
	eX = 0
	goto c5
c3:
	jB = 512
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(jB)
	goto t
c2:
	bx = Fn4125(m)
	a = m.M
	if bx == 0 {
		goto da
	}
	jx = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	jy = *(*int32)(unsafe.Add(a, _consts[24]))
	if jy == 2 {
		goto db
	}
	Fn8564(m, o+95)
	a = m.M
db:
	jz = *(*int32)(unsafe.Add(a, _consts[27]))
	if jx == jz {
		goto c9
	}
	Fn8565(m, o+56, bx)
	a = m.M
dc:
	jA = 1
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(jA)
	by = o + 56
	m8 = *(*int64)(unsafe.Add(a, uint32(by)+24))
	*(*int64)(unsafe.Add(a, uint32(A)+32)) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(by)+16))
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = m9
	na = *(*int64)(unsafe.Add(a, uint32(by)+8))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = na
	nb = *(*int64)(unsafe.Add(a, uint32(by)))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = nb
	goto t
da:
	Fn8566(m, o+56)
	a = m.M
	goto dc
c6:
	nc = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = nf
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Fn9785(m, b+336)
	a = m.M
	if c == 0 {
		goto u
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = e1 + -1
	if e1 != 1 {
		goto u
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b+48)))
	Fn9752(m, aC+8)
	a = m.M
	if aC == -1 {
		goto u
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = e2 + -1
	if e2 != 1 {
		goto u
	}
	Fn12725(m, aC)
	a = m.M
u:
	if e == 0 {
		goto v
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = e3 + -1
	if e3 != 1 {
		goto v
	}
	e4 = 8
	aD = *(*int32)(unsafe.Add(a, uint32(b+e4)))
	Fn9752(m, aD+e4)
	a = m.M
	if aD == -1 {
		goto v
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = e5 + -1
	if e5 != 1 {
		goto v
	}
	Fn12725(m, aD)
	a = m.M
v:
	if bo != 0 {
		Fn12726(m, bp)
		a = m.M
	}
	Fn9802(m, b+324)
	a = m.M
	goto a
c7:
	e0 = 1
	goto c8
cH:
	jI = Fn8648(m, 20508864, aj)
	a = m.M
	goto cI
cJ:
	jM = Fn8648(m, 20508880, ak)
	a = m.M
	goto cK
dd:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bz
	goto a
cG:
	*(*int64)(unsafe.Add(a, uint32(bz))) = 4294967297
	base.MemoryCopy(m, bz+8, b+152, int32(104))
	goto dd
cv:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	fe = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fe {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fe + 1
de:
	*(*int32)(unsafe.Add(a, uint32(D)+44)) = 0
	ff = Fn3114(m, d, D+44)
	a = m.M
	if ff != 0 {
		goto df
	}
	Fn8616(m, D+8)
	a = m.M
	jR = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = jR
	nq = *(*int64)(unsafe.Add(a, uint32(D)+12))
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(D)+20))
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(D)+28))
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = ns
	jS = *(*int32)(unsafe.Add(a, uint32(D)+36))
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = jS
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	fg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fg {
		goto m
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fh
	if fh != 0 {
		goto m
	}
	Fn2144(m, d)
	a = m.M
	goto m
df:
	jT = *(*int32)(unsafe.Add(a, uint32(D)+44))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = jT
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ff
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	goto m
cw:
	jV = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = jV
	nx = *(*int64)(unsafe.Add(a, uint32(ax)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = nx
	H = b + 152
	jW = 20508792
	jX = m.G0
	al = jX - 16
	m.G0 = al
	ny = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(al)+4)) = ny
	jY = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(al))) = al + 15
	if jY != 2 {
		goto dg
	}
	ci = 20508804
dh:
	m.G0 = al + 16
	fi = 0
	j0 = m.G0
	t = j0 - 64
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ci
	j1 = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = fi
	fj = Fn1799(m, s, j1, t+8)
	a = m.M
	if fj < fi {
		goto di
	}
	if fj != 0 {
		goto dj
	}
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = base.I64_extend_i32_u(int32(4722))<<32 | base.I64_extend_i32_u(t+4)
	Fn9433(m, b+160, 16780778, t+8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H))) = 1
d:
	m.G0 = t + 64
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if j5 != 1 {
		goto dk
	}
	nD = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = nD
	nE = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = nF
	nG = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = nG
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto l
dg:
	jZ = Fn8648(m, 20508800, al)
	a = m.M
	ci = jZ
	goto dh
dl:
	Fn8570(m, bB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dj:
	am = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(am)))
	if aE < 1073741824 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = am
	goto d
di:
	bB = Fn4125(m)
	a = m.M
	if bB == 0 {
		goto dn
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	j3 = *(*int32)(unsafe.Add(a, _consts[24]))
	if j3 == 2 {
		goto do
	}
	Fn8564(m, t+63)
	a = m.M
do:
	j4 = *(*int32)(unsafe.Add(a, _consts[27]))
	if j2 == j4 {
		goto dl
	}
	Fn8565(m, t+24, bB)
	a = m.M
dp:
	*(*int32)(unsafe.Add(a, uint32(H))) = 1
	bC = t + 24
	nz = *(*int64)(unsafe.Add(a, uint32(bC)+24))
	*(*int64)(unsafe.Add(a, uint32(H)+32)) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(bC)+16))
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = nA
	nB = *(*int64)(unsafe.Add(a, uint32(bC)+8))
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(bC)))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = nC
	goto d
dn:
	Fn8566(m, t+24)
	a = m.M
	goto dp
dm:
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	*(*int32)(unsafe.Add(a, uint32(am))) = aE + 1
	if aE == 1073741823 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aE
	if aE != 0 {
		goto d
	}
	Fn2144(m, am)
	a = m.M
	goto d
dk:
	I = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = I
	Fn9804(m, b+152, b+144, l2, l3)
	a = m.M
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if j6 != 1 {
		goto dq
	}
	nH = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = nH
	nI = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = nI
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = nK
	gr = 32
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(4658))<<(uint(gr)%64) | base.I64_extend_i32_u(b+48)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4631))<<(uint(gr)%64) | base.I64_extend_i32_u(b+128)
	an = b + 256
	fk = 16780732
	cj = b + 8
	j7 = m.G0
	aF = j7 - 16
	m.G0 = aF
	if cj&1 == 0 {
		goto dr
	}
	bD = Fn12722(m, 8)
	a = m.M
	if bD == 0 {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = fk
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = int32(uint32(cj) >> 1)
	fl = 19578008
	fm = bD
dt:
	fn = 0
	*(*uint8)(unsafe.Add(a, uint32(an)+28)) = uint8(fn)
	*(*int32)(unsafe.Add(a, uint32(an)+24)) = fl
	*(*int32)(unsafe.Add(a, uint32(an)+20)) = fm
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(fn)
	m.G0 = aF + 16
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	nM = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = nN
	nO = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = nO
	nP = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = nP
	Fn9035(m, b+48)
	a = m.M
	goto E
dq:
	U = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = U
	L = b + 152
	j9 = 20508808
	ka = m.G0
	ao = ka - 16
	m.G0 = ao
	nQ = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(ao)+4)) = nQ
	kb = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ao + 15
	if kb != 2 {
		goto du
	}
	fo = 20508820
dv:
	m.G0 = ao + 16
	kd = *(*int32)(unsafe.Add(a, uint32(fo)))
	fp = 0
	ke = m.G0
	B = ke - 96
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+44)) = fp
	fq = Fn1799(m, s, kd, B+44)
	a = m.M
	if fq < fp {
		goto dw
	}
	if fq == 0 {
		goto dx
	}
	bF = *(*int32)(unsafe.Add(a, uint32(B)+44))
	Fn9491(m, B, bF)
	a = m.M
	fr = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(L))) = fr
	if fr != 0 {
		goto dy
	}
	ck = 4
dz:
	bG = L + ck
	bH = B + ck
	nR = *(*int64)(unsafe.Add(a, uint32(bH)))
	*(*int64)(unsafe.Add(a, uint32(bG))) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(bH)+8))
	*(*int64)(unsafe.Add(a, uint32(bG)+8)) = nS
	nT = *(*int64)(unsafe.Add(a, uint32(bH)+16))
	*(*int64)(unsafe.Add(a, uint32(bG)+16)) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(bH)+24))
	*(*int64)(unsafe.Add(a, uint32(bG)+24)) = nU
	fs = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741824 <= fs {
		goto w
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = ft
	if ft != 0 {
		goto w
	}
	Fn2144(m, bF)
	a = m.M
w:
	m.G0 = B + 96
	ki = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ki != 1 {
		goto dA
	}
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+160))
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = n2
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = n1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = n0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = nZ
	goto ac
dB:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ds:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dr:
	Fn8591(m, aF+4, fk, cj)
	a = m.M
	bE = Fn12722(m, 12)
	a = m.M
	if bE == 0 {
		goto dB
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	*(*int32)(unsafe.Add(a, uint32(bE)+8)) = j8
	nL = *(*int64)(unsafe.Add(a, uint32(aF)+4))
	*(*int64)(unsafe.Add(a, uint32(bE))) = nL
	fl = 19578024
	fm = bE
	goto dt
du:
	kc = Fn8648(m, 20508816, ao)
	a = m.M
	fo = kc
	goto dv
dC:
	Fn8570(m, bI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dx:
	*(*int64)(unsafe.Add(a, uint32(L))) = -4294967296
	goto w
dw:
	bI = Fn4125(m)
	a = m.M
	if bI == 0 {
		goto dD
	}
	kf = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	kg = *(*int32)(unsafe.Add(a, _consts[24]))
	if kg == 2 {
		goto dE
	}
	Fn8564(m, B+95)
	a = m.M
dE:
	kh = *(*int32)(unsafe.Add(a, _consts[27]))
	if kf == kh {
		goto dC
	}
	Fn8565(m, B+56, bI)
	a = m.M
dF:
	*(*int32)(unsafe.Add(a, uint32(L))) = 1
	bJ = B + 56
	nV = *(*int64)(unsafe.Add(a, uint32(bJ)+24))
	*(*int64)(unsafe.Add(a, uint32(L)+32)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(bJ)+16))
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = nW
	nX = *(*int64)(unsafe.Add(a, uint32(bJ)+8))
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(bJ)))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = nY
	goto w
dy:
	ck = 8
	goto dz
dD:
	Fn8566(m, B+56)
	a = m.M
	goto dF
dA:
	kj = 0
	kk = *(*int32)(unsafe.Add(a, _consts[25]))
	if kk <= kj {
		goto bc
	}
	fu = *(*int32)(unsafe.Add(a, uint32(b)+184))
	cl = *(*int32)(unsafe.Add(a, uint32(b)+180))
	cm = *(*int32)(unsafe.Add(a, uint32(b)+176))
	cn = *(*int32)(unsafe.Add(a, uint32(b)+172))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+168))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+164))
	co = *(*int32)(unsafe.Add(a, uint32(b)+160))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+156))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < cq {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = cq + 1
dG:
	kl = *(*int32)(unsafe.Add(a, uint32(b)+136))
	km = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aG != -1 {
		goto dH
	}
	fx = cq
	fy = 0
	fz = el
	fA = em
	fB = en
	fC = eo
	fD = ep
dI:
	cr = fx
	cs = fy
	bM = fz
	bN = fA
	bO = fB
	bP = fC
	bQ = fD
	ct = 0
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = kl
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = km
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U
	C = b + 512
	kn = 20508824
	ko = m.G0
	ap = ko - 16
	m.G0 = ap
	n3 = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(ap)+4)) = n3
	kp = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ap + 15
	if kp != 2 {
		goto dJ
	}
	fE = 20508836
dK:
	m.G0 = ap + 16
	kr = *(*int32)(unsafe.Add(a, uint32(fE)))
	fF = 0
	ks = m.G0
	p = ks - 96
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = fF
	fG = Fn1799(m, s, kr, p+44)
	a = m.M
	if fG < fF {
		goto dL
	}
	if fG == 0 {
		goto dM
	}
	bR = *(*int32)(unsafe.Add(a, uint32(p)+44))
	Fn8690(m, p, bR)
	a = m.M
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if kt == 0 {
		goto dN
	}
	n4 = *(*int64)(unsafe.Add(a, uint32(p)+32))
	*(*int64)(unsafe.Add(a, uint32(C)+32)) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = n7
	fH = 1
dO:
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(fH)
	fI = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < fI {
		goto x
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = fJ
	if fJ != 0 {
		goto x
	}
	Fn2144(m, bR)
	a = m.M
x:
	m.G0 = p + 96
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+512)))
	if kA != 1 {
		goto dP
	}
	oc = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = oc
	od = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = od
	oe = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = oe
	of = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = of
	fK = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = fL + -1
	if fL != fK {
		goto F
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b+48)))
	Fn9752(m, aI+8)
	a = m.M
	if aI == -1 {
		goto F
	}
	fM = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = fM + -1
	if fM != 1 {
		goto F
	}
	Fn12725(m, aI)
	a = m.M
F:
	cu = b + 256
	Fn8886(m, b+288)
	a = m.M
	fN = *(*int32)(unsafe.Add(a, uint32(cu)+28))
	if 1 < uint32(fN) {
		goto dQ
	}
	if fN == 0 {
		goto ah
	}
	Fn8886(m, b+260)
	a = m.M
dR:
	kB = 0
	bU = *(*int32)(unsafe.Add(a, uint32(ax)))
	kC = *(*int32)(unsafe.Add(a, _consts[25]))
	if kB < kC {
		goto dS
	}
	Fn8601(m, bU)
	a = m.M
dT:
	fU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fU {
		goto c
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fV
	if fV != 0 {
		goto c
	}
	Fn2144(m, I)
	a = m.M
	goto c
dH:
	fv = 1
	fw = 2
	if uint32(aG) < uint32(fw) {
		goto dU
	}
	aH = aG + -2
dV:
	switch aH {
	default:
		cr = aH
		cs = fv
		bM = 4
		bN = bK
		bO = bL
		bP = co
		bQ = aH
		ct = aH
		goto ag
	case 1:
		goto dW
	case 2:
		goto dX
	}
dU:
	aH = fw
	goto dV
dW:
	fx = bK
	fy = fv
	fz = bL
	fA = cl
	fB = cm
	fC = cn
	fD = co
	goto dI
dX:
	if aG == 2 {
		goto cq
	}
	cr = bK
	cs = fu
	bM = bL
	bN = cl
	bO = cm
	bP = cn
	bQ = co
	ct = aG
	goto ag
dJ:
	kq = Fn8648(m, 20508832, ap)
	a = m.M
	fE = kq
	goto dK
dY:
	Fn8570(m, bS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dN:
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	*(*uint8)(unsafe.Add(a, uint32(C)+1)) = uint8(kz)
	fH = 0
	goto dO
dM:
	ky = 512
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(ky)
	goto x
dL:
	bS = Fn4125(m)
	a = m.M
	if bS == 0 {
		goto dZ
	}
	ku = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	kv = *(*int32)(unsafe.Add(a, _consts[24]))
	if kv == 2 {
		goto d0
	}
	Fn8564(m, p+95)
	a = m.M
d0:
	kw = *(*int32)(unsafe.Add(a, _consts[27]))
	if ku == kw {
		goto dY
	}
	Fn8565(m, p+56, bS)
	a = m.M
d1:
	kx = 1
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(kx)
	bT = p + 56
	n8 = *(*int64)(unsafe.Add(a, uint32(bT)+24))
	*(*int64)(unsafe.Add(a, uint32(C)+32)) = n8
	n9 = *(*int64)(unsafe.Add(a, uint32(bT)+16))
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(bT)+8))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = oa
	ob = *(*int64)(unsafe.Add(a, uint32(bT)))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = ob
	goto x
dZ:
	Fn8566(m, p+56)
	a = m.M
	goto d1
dP:
	og = *(*int64)(unsafe.Add(a, uint32(ax)))
	*(*int64)(unsafe.Add(a, uint32(ej))) = og
	kD = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	*(*int32)(unsafe.Add(a, uint32(ej)+8)) = kD
	oh = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ok
	ol = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ol
	om = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = om
	on = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = on
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+513)))
	if fW == 2 {
		goto d2
	}
	fX = fW
d3:
	kE = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if bk != kE {
		cy = ek
		goto ai
	}
	bV = b + 324
	kF = m.G0
	V = kF - 16
	m.G0 = V
	cw = 4
	fY = *(*int32)(unsafe.Add(a, uint32(bV)))
	kG = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	fZ = fY << 1
	if uint32(cw) < uint32(fZ) {
		goto d4
	}
	cx = cw
d5:
	Fn8635(m, V+cw, fY, kG, cx, 4, 76)
	a = m.M
	kH = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if kH != 1 {
		goto d6
	}
	kI = *(*int32)(unsafe.Add(a, uint32(V)+8))
	kJ = *(*int32)(unsafe.Add(a, uint32(V)+12))
	Fn8633(m, kI, kJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	goto dR
dQ:
	fO = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	fP = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	if fP == 0 {
		goto d7
	}
	cv = fO
	fQ = fP
d8:
	Fn8886(m, cv)
	a = m.M
	fR = fQ + -1
	if fR != 0 {
		cv = cv + 24
		fQ = fR
		goto d8
	}
d7:
	Fn12725(m, fO)
	a = m.M
	goto ah
dS:
	fS = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < fS {
		goto aj
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = fT
	if fT != 0 {
		goto aj
	}
	Fn2144(m, bU)
	a = m.M
aj:
	goto dT
d2:
	fX = 0
	goto d3
ai:
	cz = cy + cc
	base.MemoryCopy(m, cz+-72, b+152, int32(68))
	*(*uint8)(unsafe.Add(a, uint32(cz))) = uint8(fX)
	*(*int32)(unsafe.Add(a, uint32(cz+-4))) = U
	f0 = bk + 1
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < f1 {
		goto ak
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = f2
	if f2 != 0 {
		goto ak
	}
	Fn2144(m, I)
	a = m.M
ak:
	f3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < f3 {
		goto al
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = f4
	if f4 != 0 {
		goto al
	}
	Fn2144(m, s)
	a = m.M
al:
	f5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f5 {
		goto am
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = f6
	if f6 != 0 {
		goto am
	}
	Fn2144(m, d)
	a = m.M
am:
	kM = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cb = kM
	ek = cy
	cc = cc + 76
	bk = f0
	el = bM
	em = bN
	en = bO
	eo = bP
	ep = bQ
	goto cb
d9:
	kL = *(*int32)(unsafe.Add(a, uint32(b)+328))
	cy = kL
	goto ai
d4:
	cx = fZ
	goto d5
d6:
	kK = *(*int32)(unsafe.Add(a, uint32(V)+8))
	*(*int32)(unsafe.Add(a, uint32(bV))) = cx
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = kK
	m.G0 = V + 16
	goto d9
co:
	gc = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < gc {
		goto an
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = gd
	if gd != 0 {
		goto an
	}
	Fn2144(m, bW)
	a = m.M
an:
	goto cp
be:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10004(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var al, gd, b, ge, cl, gf, gg, gh, cm, gi, gj, H, cn, co, gk, gl int32
	var gm, gn, cp, am, U, bC, gp, I, bD, gq, gr, gs, cq, cr, V, gt int32
	var cs, ct, gu, cu, gv, cv, cw, gw, cx, cy, cz, gx, an, cA, cB, cC int32
	var aC, aD, aE, C, gy, cD, cE, gz, gA, cF, aF, gB, gC, gD, gE, W int32
	var cG, cH, gF, gG, gH, gI, aG, cI, gJ, cJ, o, gK, X, aH, cK, aI int32
	var cL, aJ, aK, cM, cN, e, gL, gM, gN, cO, gO, gP, J, cP, cQ, gQ int32
	var gR, gS, gT, cR, gU, cS, cT, cU, cV, D, aL, bE, cW, gV, cX, bF int32
	var aM, bG, cY, bH, cZ, bI, c0, c1, c2, c3, c4, c5, gW, d, c6, gX int32
	var gY, c7, Y, c8, aN, c9, gZ, g0, g1, da, g2, g3, K, db, dc, g4 int32
	var g5, g6, g7, dd, g8, p, de, df, dg, g9, bJ, aO, ha, hb, hc, hd int32
	var he, dh, di, hf, hg, hh, hi, dj, hj, hk, L, dk, dl, hl, hm, hn int32
	var ho, bK, E, dm, hp, q, hq, dn, aP, hr, hs, ht, aQ, Z, ao, hu int32
	var F, hv, aa, do, bL, hw, ap, aR, aS, hx, dp, dq, dr, r, hy, hz int32
	var hA, hB, hC, ds, hD, hE, N, dt, du, hF, hG, hH, hI, dv, t, hJ int32
	var dw, hK, f, dx, aT, hL, aU, hM, hN, hO, hP, aV, hQ, hR, dy, dz int32
	var dA, hS, ab, dB, bM, hT, aq, aW, aX, hU, dC, dD, dE, ar, hV, hW int32
	var hX, dF, hY, hZ, O, dG, dH, h0, h1, h2, h3, dI, G, h4, dJ, h5 int32
	var u, dK, aY, dL, bN, aZ, a0, dM, dN, a1, h6, h7, h8, a2, h9, ia int32
	var ib, dO, bO, bP, bQ, a3, a4, bR, as, bS, bT, ic, id, dP, dQ, at int32
	var dR, dS, dT, dU, dV, dW, dX, bU, bV, bW, bX, bY, bZ, a5, b0, ie int32
	var ig, ih, ii, dY, dZ, ij, ik, P, d0, d1, il, im, in, io, d2, v int32
	var ip, d3, iq, g, d4, a6, ir, a7, is, it, iu, iv, a8, iw, ix, d5 int32
	var d6, d7, iy, d8, d9, ea, iz, iA, iB, eb, ec, iC, iD, Q, ed, ee int32
	var iE, iF, iG, iH, ef, w, iI, eg, iJ, h, eh, a9, iK, ba, iL, iM int32
	var iN, iO, bb, iP, iQ, ei, ej, ek, iR, el, em, en, iS, iT, iU, eo int32
	var ep, iV, iW, R, eq, er, iX, iY, iZ, i0, es, x, i1, et, i2, i int32
	var eu, bc, i3, bd, i4, i5, i6, i7, be, i8, i9, ev, ew, ex, ja, ey int32
	var ez, au, eA, jb, b1, b2, b3, jc, eB, b4, b5, jd, bf, je, S, b6 int32
	var eC, jf, eD, b7, jg, jh, ji, jj, eE, ac, eF, eG, eH, eI, eJ, eK int32
	var eL, eM, eN, eO, eP, eQ, b8, eR, eS, eT, b9, eU, eV, jk, bg, jl int32
	var eW, eX, eY, eZ, e0, av, e1, e2, e3, bh, jm, jn, e4, e5, e6, e7 int32
	var e8, e9, fa, fb, fc, ca, aw, fd, fe, y, jo, jp, ad, jq, jr, ff int32
	var js, fg, jt, j, fh, bi, ju, bj, jv, jw, jx, jy, bk, jz, jA, fi int32
	var fj, fk, jB, jC, fl, fm, fn, fo, ae, fp, jD, jE, jF, jG, cb, cc int32
	var fq, fr, fs, cd, ft, jH, fu, fv, fw, ce, cf, s, jI, jJ, af, jK int32
	var jL, cg, fx, jM, c, jN, fy, bl, jO, bm, jP, jQ, jR, bn, jS, fz int32
	var fA, fB, jT, fC, ch, ax, bo, fD, ci, fE, T, bp, cj, bq, br, jU int32
	var jV, jW, ag, jX, jY, fF, z, ck, jZ, fG, j0, k, fH, bs, j1, bt int32
	var j2, j3, j4, j5, bu, j6, j7, fI, fJ, fK, j8, fL, ay, fM, fN, A int32
	var j9, ka, ah, kb, kc, fO, kd, fP, ke, l, fQ, bv, kf, bw, kg, kh int32
	var ki, kj, bx, kk, kl, fR, fS, fT, km, fU, az, fV, kn, B, ko, kp int32
	var ai, kq, kr, fW, ks, fX, kt, n, fY, by, ku, bz, kv, kw, kx, ky int32
	var bA, kz, kA, fZ, f0, f1, kB, f2, kC, f3, aA, f4, kD, kE, aj, kF int32
	var kG, kH, kI, ak, kJ, kK, f5, f6, f7, f8, kL, bB, f9, ga, aB, gb int32
	var kM, kN, kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1 int64
	var k2, k3, k4, k5, k6, k7, k8, k9, la, lb, lc, ld, le, lf, lg, lh int64
	var li, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx int64
	var ly, lz, lA, gc, lB, lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM int64
	var lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l4, l5, l6 int64
	var l7, l8, l9, ma, mb, mc, md, me, mf, mg, mh, mi, mj, mk, ml, mm int64
	var mn, mo, mp, mq, mr, ms, mt, mu, mv, mw, mx, my, mz, mA, mB, mC int64
	var mD, mE, mF, mG, mH, mI, mJ, mK, mL, mM, mN, mO, mP, mQ, mR, mS int64
	var mT, mU, mV, mW, mX, mY, mZ, m0, m1, m2, m3, m4, m5, m6, m7, m8 int64
	var m9, na, nb, nc, nd, ne, nf, ng, nh, ni, nj, nk, nl, nm, nn, no int64
	var np, nq, nr, ns, nt, nu, nv, nw, nx, ny, nz, nA, nB, nC, nD, nE int64
	var nF, nG, nH, nI, nJ, nK, nL, nM, nN, nO, nP, nQ, nR, nS, nT, nU int64
	var nV, nW, nX, nY, nZ, n0, n1, n2, n3, n4, n5, n6, n7, n8, n9, oa int64
	var ob, oc int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gf, gw, gL, gZ, hg, hA, hV, iz, iS, jb, jo, jI, jV, j9, ko, kD
	_, _, _ = kG, kH, kK
	al = 0
	gd = m.G0
	b = gd - 720
	m.G0 = b
	Fn9486(m, b+272, l1, l2, 2)
	a = m.M
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(b)+272)))
	if ge != 1 {
		goto ah
	}
	kM = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kP
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 720
	return
ah:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+273)))
	gf = 0
	kQ = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = kQ
	gg = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b + 719
	if gg == 2 {
		cp = 20510228
		goto ai
	}
	gh = 20510224
	cm = b + 152
	gi = 0
	gj = m.G0
	H = gj - 32
	m.G0 = H
	cn = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = gi
	co = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = co
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = cn
	gk = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = gk
	kR = *(*int64)(unsafe.Add(a, uint32(cm)))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = kR
	gl = *(*int32)(unsafe.Add(a, _consts[68]))
	if gl != 2 {
		goto aj
	}
	Fn4273(m, co)
	a = m.M
	gm = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = cn
	gn = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if gn == gm {
		goto B
	}
	Fn8563(m)
	a = m.M
B:
	m.G0 = H + 32
	cp = 20510228
ai:
	am = *(*int32)(unsafe.Add(a, uint32(cp)))
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	bC = b + 152
	gp = m.G0
	I = gp - 16
	m.G0 = I
	bD = *(*int32)(unsafe.Add(a, uint32(U+4)))
	if bD == 20193232 {
		goto x
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bD+84)))
	if gq&536870912 != 0 {
		goto x
	}
	gr = Fn2627(m, bD, 20193232)
	a = m.M
	if gr != 0 {
		goto x
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bC))) = 0
	aE = -1
C:
	m.G0 = I + 16
	if aE < 0 {
		goto ak
	}
	if aE == 0 {
		goto al
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cl&255 != 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	Fn9804(m, b+152, b+80, l2, l3)
	a = m.M
	gy = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if gy == 0 {
		goto an
	}
	kS = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kV
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	cD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cD {
		goto a
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cE
	if cE != 0 {
		goto a
	}
	Fn2144(m, C)
	a = m.M
	goto a
aj:
	Fn8670(m, gh, H+8)
	a = m.M
	goto B
f:
	Fn9802(m, b+260)
	a = m.M
	goto a
D:
	if e == 0 {
		goto a
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f9 + -1
	if f9 != 1 {
		goto a
	}
	ga = 8
	aB = *(*int32)(unsafe.Add(a, uint32(b+ga)))
	Fn9752(m, aB+ga)
	a = m.M
	if aB == -1 {
		goto E
	}
	gb = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = gb + -1
	if gb != 1 {
		goto E
	}
	Fn12725(m, aB)
	a = m.M
E:
	goto a
c:
	Fn9802(m, b+260)
	a = m.M
	goto D
F:
	fd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fd {
		goto G
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fe
	if fe != 0 {
		goto G
	}
	Fn2144(m, D)
	a = m.M
G:
	y = b + 472
	jo = 20510344
	jp = m.G0
	ad = jp - 16
	m.G0 = ad
	m6 = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(ad)+4)) = m6
	jq = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ad + 15
	if jq != 2 {
		goto ao
	}
	ff = 20510356
ap:
	m.G0 = ad + 16
	js = *(*int32)(unsafe.Add(a, uint32(ff)))
	fg = 0
	jt = m.G0
	j = jt - 96
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = fg
	fh = Fn1799(m, U, js, j+44)
	a = m.M
	if fh < fg {
		goto aq
	}
	if fh == 0 {
		goto ar
	}
	bi = *(*int32)(unsafe.Add(a, uint32(j)+44))
	Fn8690(m, j, bi)
	a = m.M
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ju == 0 {
		goto as
	}
	m7 = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = m9
	na = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = na
	fi = 1
at:
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(fi)
	fj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fj {
		goto g
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fk
	if fk != 0 {
		goto g
	}
	Fn2144(m, bi)
	a = m.M
g:
	m.G0 = j + 96
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+472)))
	if jB == 0 {
		goto au
	}
	nf = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ni
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto c
d:
	e8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e8 {
		goto H
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e9
	if e9 != 0 {
		goto H
	}
	Fn2144(m, d)
	a = m.M
H:
	fa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fa {
		goto c
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fb
	if fb != 0 {
		goto c
	}
	Fn2144(m, D)
	a = m.M
	goto c
b:
	e6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < e6 {
		goto d
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = e7
	if e7 != 0 {
		goto d
	}
	Fn2144(m, p)
	a = m.M
	goto d
h:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	jm = 0
	jn = *(*int32)(unsafe.Add(a, _consts[25]))
	if jm < jn {
		goto av
	}
	Fn8601(m, bh)
	a = m.M
	goto b
y:
	e2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < e2 {
		goto h
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = e3
	if e3 != 0 {
		goto h
	}
	Fn2144(m, F)
	a = m.M
	goto h
i:
	e0 = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = e0 + -1
	if e0 != 1 {
		goto y
	}
	av = *(*int32)(unsafe.Add(a, uint32(b+28)))
	Fn9752(m, av+8)
	a = m.M
	if av == -1 {
		goto I
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = e1 + -1
	if e1 != 1 {
		goto I
	}
	Fn12725(m, av)
	a = m.M
I:
	goto y
j:
	b8 = b + 80
	Fn8886(m, b+112)
	a = m.M
	eR = *(*int32)(unsafe.Add(a, uint32(b8)+28))
	if 1 < uint32(eR) {
		goto aw
	}
	if eR == 0 {
		goto J
	}
	Fn8886(m, b+84)
	a = m.M
ax:
	jk = 0
	bg = *(*int32)(unsafe.Add(a, uint32(b+64)))
	jl = *(*int32)(unsafe.Add(a, _consts[25]))
	if jk < jl {
		goto ay
	}
	Fn8601(m, bg)
	a = m.M
az:
	eY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eY {
		goto b
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eZ
	if eZ != 0 {
		goto b
	}
	Fn2144(m, F)
	a = m.M
	goto b
aA:
	Fn8594(m, 19765812, 145, 19619776)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	Fn8571(m, 4, bE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	Fn8570(m, aF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	D = *(*int32)(unsafe.Add(a, uint32(b)+156))
	aL = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if 28256364 <= uint32(aL) {
		goto aC
	}
	bE = aL * 76
	if bE != 0 {
		goto aF
	}
	cX = 0
	bF = 4
	aM = aL
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cX
	if aM != 0 {
		goto aH
	}
	fc = 0
	ca = bF
	aw = 0
	goto F
aI:
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = 54
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 19607640
	cS = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(cS)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578008
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aJ
	cT = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = cT
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(cS)
	*(*int32)(unsafe.Add(a, uint32(l0))) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cU {
		goto a
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cV
	if cV != 0 {
		goto a
	}
	Fn2144(m, C)
	a = m.M
	goto a
k:
	gL = 0
	k4 = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = k4
	gM = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 719
	if gM == 2 {
		cR = 20510404
		goto aJ
	}
	gN = 20510400
	cO = b + 80
	gO = 0
	gP = m.G0
	J = gP - 32
	m.G0 = J
	cP = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = gO
	cQ = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = cQ
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = cP
	gQ = *(*int32)(unsafe.Add(a, uint32(cO)+8))
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = gQ
	k5 = *(*int64)(unsafe.Add(a, uint32(cO)))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = k5
	gR = *(*int32)(unsafe.Add(a, _consts[72]))
	if gR != 2 {
		goto aK
	}
	Fn4273(m, cQ)
	a = m.M
	gS = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = cP
	gT = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if gT == gS {
		goto K
	}
	Fn8563(m)
	a = m.M
K:
	m.G0 = J + 32
	cR = 20510404
aJ:
	Fn9468(m, b+152, U, cR)
	a = m.M
	gU = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if gU == 0 {
		goto aE
	}
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k9
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto D
an:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aK
	cM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cM {
		e = aK
		goto k
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cN
	if cN != 0 {
		e = aK
		goto k
	}
	Fn2144(m, C)
	a = m.M
	e = aK
	goto k
am:
	aJ = Fn12723(m, 8)
	a = m.M
	if aJ != 0 {
		goto aI
	}
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cL
	e = cL
	goto k
ak:
	gz = 0
	gA = *(*int32)(unsafe.Add(a, _consts[6]))
	cF = gA + 88
	aF = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = gz
	if aF == 0 {
		goto aL
	}
	gB = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	gC = *(*int32)(unsafe.Add(a, _consts[24]))
	if gC == 2 {
		goto aM
	}
	gD = 0
	gE = m.G0
	W = gE - 16
	m.G0 = W
	cG = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = gD
	cH = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = cH
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = cG
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = b + 719
	gF = *(*int32)(unsafe.Add(a, _consts[24]))
	if gF != 2 {
		goto aN
	}
	Fn4273(m, cH)
	a = m.M
	gG = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = cG
	gH = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if gH == gG {
		goto L
	}
	Fn8563(m)
	a = m.M
L:
	m.G0 = W + 16
aM:
	gI = *(*int32)(unsafe.Add(a, _consts[27]))
	if gB == gI {
		goto aD
	}
	aG = b + 640
	cI = 0
	gJ = m.G0
	cJ = 48
	o = gJ - cJ
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = aF
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+8)) = uint8(cI)
	*(*uint8)(unsafe.Add(a, uint32(o)+36)) = uint8(cI)
	gK = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+47)) = uint8(gK)
	Fn11411(m, o+36, o+47)
	a = m.M
	kW = *(*int64)(unsafe.Add(a, uint32(o)+32))
	*(*int64)(unsafe.Add(a, uint32(aG)+24)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(aG)+16)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(aG)+8)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(aG))) = kZ
	m.G0 = o + cJ
aO:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	aI = b + 640
	k0 = *(*int64)(unsafe.Add(a, uint32(aI)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(aI)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(aI)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(aI)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k3
	goto a
x:
	gs = *(*int32)(unsafe.Add(a, uint32(am+4)))
	if gs != 20225472 {
		goto aP
	}
	cq = *(*int32)(unsafe.Add(a, uint32(am+12)))
	if cq != -1 {
		cz = cq
		goto M
	}
aP:
	cr = Fn2165(m, am)
	a = m.M
	if cr != -1 {
		cz = cr
		goto M
	}
	V = Fn4125(m)
	a = m.M
	gt = *(*int32)(unsafe.Add(a, uint32(V+4)))
	cs = *(*int32)(unsafe.Add(a, _consts[3]))
	if gt == cs {
		goto aQ
	}
	Fn4105(m, V)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(bC))) = 0
	aE = -1
	goto C
M:
	gx = Fn1781(m, U, am, cz, I+12)
	a = m.M
	if gx != -3 {
		goto aR
	}
	aC = 0
	aD = -1
A:
	*(*int32)(unsafe.Add(a, uint32(bC))) = aC
	aE = aD
	goto C
aQ:
	ct = *(*int32)(unsafe.Add(a, uint32(U+4)))
	if ct != 20193232 {
		goto aS
	}
	cv = 17036955
	cw = cs
aT:
	*(*int32)(unsafe.Add(a, uint32(I))) = am
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = V
	gw = Fn4103(m, cw, cv, I)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cx {
		goto z
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cy
	if cy != 0 {
		goto z
	}
	Fn2144(m, V)
	a = m.M
	goto z
aS:
	gu = Fn2627(m, ct, 20193232)
	a = m.M
	if gu != 0 {
		goto aU
	}
	cu = 17036996
aV:
	gv = *(*int32)(unsafe.Add(a, _consts[3]))
	cv = cu
	cw = gv
	goto aT
aU:
	cu = 17036955
	goto aV
aR:
	an = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if an == 0 {
		cA = 0
		aC = cA
		aD = cA
		goto A
	}
	cB = 1
	cC = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cC {
		aC = an
		aD = cB
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cC + 1
	aC = an
	aD = cB
	goto A
aL:
	X = b + 640
	aH = Fn12722(m, 8)
	a = m.M
	if aH != 0 {
		goto aW
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	Fn11406(m, W+4)
	a = m.M
	goto L
aW:
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(aH))) = 19765396
	cK = 0
	*(*uint8)(unsafe.Add(a, uint32(X)+28)) = uint8(cK)
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = aH
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(cK)
	goto aO
aK:
	Fn8670(m, gN, J+8)
	a = m.M
	goto K
aF:
	cW = Fn12723(m, bE)
	a = m.M
	if cW == 0 {
		goto aB
	}
	gV = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cX = aL
	bF = cW
	aM = gV
	goto aG
aH:
	bG = b + 688
	cY = b + 208
	bH = 0
	cZ = bH
	bI = bH
	c0 = bH
	c1 = al
	c2 = al
	c3 = al
	c4 = al
	c5 = al
aX:
	gW = *(*int32)(unsafe.Add(a, uint32(D)+12))
	d = *(*int32)(unsafe.Add(a, uint32(gW+bI)))
	c6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c6 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c6 + 1
aY:
	gX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(gX)+87)))
	if gY&32 != 0 {
		goto aZ
	}
	c7 = *(*int32)(unsafe.Add(a, _consts[28]))
	if 1073741823 < c7 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = c7 + 1
a0:
	Y = b + 152
	c8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c8 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c8 + 1
a1:
	aN = Fn12722(m, 8)
	a = m.M
	if aN != 0 {
		goto a2
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	gZ = 0
	le = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = le
	g0 = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 719
	if g0 == 2 {
		dd = 20510244
		goto a3
	}
	g1 = 20510240
	da = b + 80
	g2 = 0
	g3 = m.G0
	K = g3 - 32
	m.G0 = K
	db = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = g2
	dc = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = dc
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = db
	g4 = *(*int32)(unsafe.Add(a, uint32(da)+8))
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = g4
	lf = *(*int64)(unsafe.Add(a, uint32(da)))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = lf
	g5 = *(*int32)(unsafe.Add(a, _consts[74]))
	if g5 != 2 {
		goto a4
	}
	Fn4273(m, dc)
	a = m.M
	g6 = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = db
	g7 = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if g7 == g6 {
		goto N
	}
	Fn8563(m)
	a = m.M
N:
	m.G0 = K + 32
	dd = 20510244
a3:
	Fn9344(m, b+152, d, dd)
	a = m.M
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if g8 != 1 {
		goto a5
	}
	lg = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lj
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto d
a6:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	la = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ld
	goto d
a2:
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = 20190240
	*(*int32)(unsafe.Add(a, uint32(aN))) = d
	c9 = 0
	*(*uint8)(unsafe.Add(a, uint32(Y)+28)) = uint8(c9)
	*(*int32)(unsafe.Add(a, uint32(Y)+24)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = aN
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(c9)
	goto a6
a4:
	Fn8670(m, g1, K+8)
	a = m.M
	goto N
a5:
	p = *(*int32)(unsafe.Add(a, uint32(b)+156))
	de = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < de {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = de + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	df = Fn3114(m, p, b+152)
	a = m.M
	if df != 0 {
		goto a8
	}
	dg = b + 680
	g9 = m.G0
	bJ = g9 - 16
	m.G0 = bJ
	aO = Fn4125(m)
	a = m.M
	if aO == 0 {
		goto a9
	}
	ha = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	hb = *(*int32)(unsafe.Add(a, _consts[24]))
	if hb == 2 {
		goto ba
	}
	Fn8564(m, bJ+15)
	a = m.M
ba:
	hc = *(*int32)(unsafe.Add(a, _consts[27]))
	if ha == hc {
		goto bb
	}
	Fn8565(m, dg, aO)
	a = m.M
bc:
	m.G0 = bJ + 16
	hd = *(*int32)(unsafe.Add(a, uint32(b)+684))
	he = *(*int32)(unsafe.Add(a, uint32(b)+680))
	dh = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dh {
		goto O
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = di
	if di != 0 {
		goto O
	}
	Fn2144(m, p)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = hd
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = he
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	lk = *(*int64)(unsafe.Add(a, uint32(bG)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(bG)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(bG)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = lm
	goto b
a8:
	hf = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hf
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = df
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	hg = 0
	ln = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = ln
	hh = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 719
	if hh == 2 {
		bK = 20510260
		goto bd
	}
	hi = 20510256
	dj = b + 80
	hj = 0
	hk = m.G0
	L = hk - 32
	m.G0 = L
	dk = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = hj
	dl = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = dl
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = dk
	hl = *(*int32)(unsafe.Add(a, uint32(dj)+8))
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = hl
	lo = *(*int64)(unsafe.Add(a, uint32(dj)))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = lo
	hm = *(*int32)(unsafe.Add(a, _consts[76]))
	if hm != 2 {
		goto be
	}
	Fn4273(m, dl)
	a = m.M
	hn = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = dk
	ho = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if ho == hn {
		goto P
	}
	Fn8563(m)
	a = m.M
P:
	m.G0 = L + 32
	bK = 20510260
bd:
	E = b + 152
	dm = 0
	hp = m.G0
	q = hp - 64
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bK
	hq = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = dm
	dn = Fn1799(m, d, hq, q+8)
	a = m.M
	if dn < dm {
		goto bf
	}
	if dn != 0 {
		goto bg
	}
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = base.I64_extend_i32_u(int32(4722))<<32 | base.I64_extend_i32_u(q+4)
	Fn9433(m, b+160, 16780778, q+8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E))) = 1
e:
	m.G0 = q + 64
	hu = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if hu != 1 {
		goto bh
	}
	lt = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lw
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto h
bb:
	Fn8570(m, aO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	Fn8566(m, dg)
	a = m.M
	goto bc
be:
	Fn8670(m, hi, L+8)
	a = m.M
	goto P
bi:
	Fn8570(m, aP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	Z = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(Z)))
	if ao < 1073741824 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = Z
	goto e
bf:
	aP = Fn4125(m)
	a = m.M
	if aP == 0 {
		goto bk
	}
	hr = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	hs = *(*int32)(unsafe.Add(a, _consts[24]))
	if hs == 2 {
		goto bl
	}
	Fn8564(m, q+63)
	a = m.M
bl:
	ht = *(*int32)(unsafe.Add(a, _consts[27]))
	if hr == ht {
		goto bi
	}
	Fn8565(m, q+24, aP)
	a = m.M
bm:
	*(*int32)(unsafe.Add(a, uint32(E))) = 1
	aQ = q + 24
	lp = *(*int64)(unsafe.Add(a, uint32(aQ)+24))
	*(*int64)(unsafe.Add(a, uint32(E)+32)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(aQ)+16))
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(aQ)+8))
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(aQ)))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = ls
	goto e
bk:
	Fn8566(m, q+24)
	a = m.M
	goto bm
bj:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	*(*int32)(unsafe.Add(a, uint32(Z))) = ao + 1
	if ao == 1073741823 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ao
	if ao != 0 {
		goto e
	}
	Fn2144(m, Z)
	a = m.M
	goto e
bh:
	F = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	Fn9804(m, b+152, b+24, l2, l3)
	a = m.M
	hv = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if hv != 1 {
		goto bn
	}
	lx = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = lA
	gc = 32
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(int32(4658))<<(uint(gc)%64) | base.I64_extend_i32_u(b+32)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_extend_i32_u(int32(4631))<<(uint(gc)%64) | base.I64_extend_i32_u(b+12)
	aa = b + 80
	do = 16780715
	bL = b + 64
	hw = m.G0
	ap = hw - 16
	m.G0 = ap
	if bL&1 == 0 {
		goto bo
	}
	aR = Fn12722(m, 8)
	a = m.M
	if aR == 0 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = do
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = int32(uint32(bL) >> 1)
	dp = 19578008
	dq = aR
bq:
	dr = 0
	*(*uint8)(unsafe.Add(a, uint32(aa)+28)) = uint8(dr)
	*(*int32)(unsafe.Add(a, uint32(aa)+24)) = dp
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = dq
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(dr)
	m.G0 = ap + 16
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	lC = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lF
	Fn9035(m, b+32)
	a = m.M
	goto y
bn:
	r = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	hy = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if hy != 55 {
		goto br
	}
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(r+42))))
	if hz == 1 {
		goto bs
	}
br:
	hA = 0
	lG = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = lG
	hB = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b + 719
	if hB == 2 {
		dv = 20510276
		goto bt
	}
	hC = 20510272
	ds = b + 152
	hD = 0
	hE = m.G0
	N = hE - 32
	m.G0 = N
	dt = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = hD
	du = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = du
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = dt
	hF = *(*int32)(unsafe.Add(a, uint32(ds)+8))
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = hF
	lH = *(*int64)(unsafe.Add(a, uint32(ds)))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = lH
	hG = *(*int32)(unsafe.Add(a, _consts[78]))
	if hG != 2 {
		goto bu
	}
	Fn4273(m, du)
	a = m.M
	hH = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = dt
	hI = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if hI == hH {
		goto Q
	}
	Fn8563(m)
	a = m.M
Q:
	m.G0 = N + 32
	dv = 20510276
bt:
	t = b + 312
	hJ = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = 0
	hK = m.G0
	f = hK - 96
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = dw
	dx = Fn1799(m, d, hJ, f+44)
	a = m.M
	if dx < dw {
		goto bv
	}
	if dx == 0 {
		goto bw
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)+44))
	Fn8690(m, f, aT)
	a = m.M
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if hL == 0 {
		goto bx
	}
	lI = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = lL
	dy = 1
by:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(dy)
	dz = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dz {
		goto l
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dA
	if dA != 0 {
		goto l
	}
	Fn2144(m, aT)
	a = m.M
l:
	m.G0 = f + 96
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	if hS == 0 {
		goto bz
	}
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lT
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto i
bA:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	Fn8591(m, ap+4, do, bL)
	a = m.M
	aS = Fn12722(m, 12)
	a = m.M
	if aS == 0 {
		goto bA
	}
	hx = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = hx
	lB = *(*int64)(unsafe.Add(a, uint32(ap)+4))
	*(*int64)(unsafe.Add(a, uint32(aS))) = lB
	dp = 19578024
	dq = aS
	goto bq
bz:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+313)))
	hV = 0
	lZ = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = lZ
	hW = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 719
	if hW == 2 {
		dI = 20510292
		goto bB
	}
	hX = 20510288
	dF = b + 80
	hY = 0
	hZ = m.G0
	O = hZ - 32
	m.G0 = O
	dG = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = hY
	dH = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = dH
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = dG
	h0 = *(*int32)(unsafe.Add(a, uint32(dF)+8))
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = h0
	l4 = *(*int64)(unsafe.Add(a, uint32(dF)))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = l4
	h1 = *(*int32)(unsafe.Add(a, _consts[80]))
	if h1 != 2 {
		goto bC
	}
	Fn4273(m, dH)
	a = m.M
	h2 = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = dG
	h3 = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if h3 == h2 {
		goto R
	}
	Fn8563(m)
	a = m.M
R:
	m.G0 = O + 32
	dI = 20510292
bB:
	G = b + 152
	h4 = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = 0
	h5 = m.G0
	u = h5 - 96
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+44)) = dJ
	dK = Fn1799(m, d, h4, u+44)
	a = m.M
	if dK < dJ {
		goto bD
	}
	if dK == 0 {
		goto bE
	}
	aY = *(*int32)(unsafe.Add(a, uint32(u)+44))
	Fn9491(m, u, aY)
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(G))) = dL
	if dL != 0 {
		goto bF
	}
	bN = 4
bG:
	aZ = G + bN
	a0 = u + bN
	l5 = *(*int64)(unsafe.Add(a, uint32(a0)))
	*(*int64)(unsafe.Add(a, uint32(aZ))) = l5
	l6 = *(*int64)(unsafe.Add(a, uint32(a0)+8))
	*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(a0)+16))
	*(*int64)(unsafe.Add(a, uint32(aZ)+16)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(a0)+24))
	*(*int64)(unsafe.Add(a, uint32(aZ)+24)) = l8
	dM = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741824 <= dM {
		goto m
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = dN
	if dN != 0 {
		goto m
	}
	Fn2144(m, aY)
	a = m.M
m:
	m.G0 = u + 96
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if h9 != 1 {
		goto bH
	}
	md = *(*int64)(unsafe.Add(a, uint32(b)+160))
	me = *(*int64)(unsafe.Add(a, uint32(b)+168))
	mf = *(*int64)(unsafe.Add(a, uint32(b)+176))
	mg = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = mg
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = mf
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = me
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = md
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto i
bs:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(b+12)
	ab = b + 152
	dB = 16806563
	bM = b + 80
	hT = m.G0
	aq = hT - 16
	m.G0 = aq
	if bM&1 == 0 {
		goto bI
	}
	aW = Fn12722(m, 8)
	a = m.M
	if aW == 0 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = dB
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = int32(uint32(bM) >> 1)
	dC = 19578008
	dD = aW
bK:
	dE = 0
	*(*uint8)(unsafe.Add(a, uint32(ab)+28)) = uint8(dE)
	*(*int32)(unsafe.Add(a, uint32(ab)+24)) = dC
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = dD
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(dE)
	m.G0 = aq + 16
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	lV = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lY
	goto i
bu:
	Fn8670(m, hC, N+8)
	a = m.M
	goto Q
bL:
	Fn8570(m, aU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	*(*uint8)(unsafe.Add(a, uint32(t)+1)) = uint8(hR)
	dy = 0
	goto by
bw:
	hQ = 512
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(hQ)
	goto l
bv:
	aU = Fn4125(m)
	a = m.M
	if aU == 0 {
		goto bM
	}
	hM = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	hN = *(*int32)(unsafe.Add(a, _consts[24]))
	if hN == 2 {
		goto bN
	}
	Fn8564(m, f+95)
	a = m.M
bN:
	hO = *(*int32)(unsafe.Add(a, _consts[27]))
	if hM == hO {
		goto bL
	}
	Fn8565(m, f+56, aU)
	a = m.M
bO:
	hP = 1
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(hP)
	aV = f + 56
	lM = *(*int64)(unsafe.Add(a, uint32(aV)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(aV)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(aV)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(aV)))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = lP
	goto l
bM:
	Fn8566(m, f+56)
	a = m.M
	goto bO
bP:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	Fn8591(m, aq+4, dB, bM)
	a = m.M
	aX = Fn12722(m, 12)
	a = m.M
	if aX == 0 {
		goto bP
	}
	hU = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = hU
	lU = *(*int64)(unsafe.Add(a, uint32(aq)+4))
	*(*int64)(unsafe.Add(a, uint32(aX))) = lU
	dC = 19578024
	dD = aX
	goto bK
bC:
	Fn8670(m, hX, O+8)
	a = m.M
	goto R
bQ:
	Fn8570(m, a1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	*(*int64)(unsafe.Add(a, uint32(G))) = -4294967296
	goto m
bD:
	a1 = Fn4125(m)
	a = m.M
	if a1 == 0 {
		goto bR
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	h7 = *(*int32)(unsafe.Add(a, _consts[24]))
	if h7 == 2 {
		goto bS
	}
	Fn8564(m, u+95)
	a = m.M
bS:
	h8 = *(*int32)(unsafe.Add(a, _consts[27]))
	if h6 == h8 {
		goto bQ
	}
	Fn8565(m, u+56, a1)
	a = m.M
bT:
	*(*int32)(unsafe.Add(a, uint32(G))) = 1
	a2 = u + 56
	l9 = *(*int64)(unsafe.Add(a, uint32(a2)+24))
	*(*int64)(unsafe.Add(a, uint32(G)+32)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(a2)+16))
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(a2)+8))
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(a2)))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = mc
	goto m
bF:
	bN = 8
	goto bG
bR:
	Fn8566(m, u+56)
	a = m.M
	goto bT
bH:
	ia = 0
	ib = *(*int32)(unsafe.Add(a, _consts[25]))
	if ib <= ia {
		goto aA
	}
	dO = *(*int32)(unsafe.Add(a, uint32(b)+184))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+180))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+176))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+160))
	as = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < bT {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = bT + 1
bU:
	ic = *(*int32)(unsafe.Add(a, uint32(b)+20))
	id = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if as != -1 {
		goto bV
	}
	dR = 0
	dS = bT
	dT = c1
	dU = c2
	dV = c3
	dW = c4
	dX = c5
bW:
	bU = dR
	bV = dS
	bW = dT
	bX = dU
	bY = dV
	bZ = dW
	a5 = dX
	b0 = 0
S:
	ie = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ie
	mh = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = mh
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ic
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = id
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b0
	ig = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ig
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = r
	mi = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = mi
	ih = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 719
	if ih == 2 {
		d2 = 20510308
		goto bX
	}
	ii = 20510304
	dY = 32
	dZ = b + dY
	ij = 0
	ik = m.G0
	P = ik - dY
	m.G0 = P
	d0 = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = ij
	d1 = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = d1
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = d0
	il = *(*int32)(unsafe.Add(a, uint32(dZ)+8))
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = il
	mj = *(*int64)(unsafe.Add(a, uint32(dZ)))
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = mj
	im = *(*int32)(unsafe.Add(a, _consts[82]))
	if im != 2 {
		goto bY
	}
	Fn4273(m, d1)
	a = m.M
	in = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = d0
	io = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if io == in {
		goto T
	}
	Fn8563(m)
	a = m.M
T:
	m.G0 = P + 32
	d2 = 20510308
bX:
	v = b + 352
	ip = *(*int32)(unsafe.Add(a, uint32(d2)))
	d3 = 0
	iq = m.G0
	g = iq - 96
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = d3
	d4 = Fn1799(m, d, ip, g+44)
	a = m.M
	if d4 < d3 {
		goto bZ
	}
	if d4 == 0 {
		goto b0
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+44))
	Fn8690(m, g, a6)
	a = m.M
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ir == 0 {
		goto b1
	}
	mk = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = mn
	d5 = 1
b2:
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(d5)
	d6 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < d6 {
		goto n
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = d7
	if d7 != 0 {
		goto n
	}
	Fn2144(m, a6)
	a = m.M
n:
	m.G0 = g + 96
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+352)))
	if iy != 1 {
		goto b3
	}
	ms = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mv
	d8 = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = d9 + -1
	if d9 != d8 {
		goto j
	}
U:
	au = *(*int32)(unsafe.Add(a, uint32(b+136)))
	Fn9752(m, au+8)
	a = m.M
	if au == -1 {
		goto V
	}
	eA = *(*int32)(unsafe.Add(a, uint32(au)+4))
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = eA + -1
	if eA != 1 {
		goto V
	}
	Fn12725(m, au)
	a = m.M
V:
	goto j
bV:
	dP = 1
	dQ = 2
	if uint32(as) < uint32(dQ) {
		goto b4
	}
	at = as + -2
b5:
	switch at {
	default:
		bU = dP
		bV = at
		bW = 4
		bX = a3
		bY = a4
		bZ = bR
		a5 = at
		b0 = at
		goto S
	case 1:
		goto b6
	case 2:
		goto b7
	}
b4:
	at = dQ
	goto b5
b6:
	dR = dP
	dS = a3
	dT = a4
	dU = bO
	dV = bP
	dW = bQ
	dX = bR
	goto bW
b7:
	if as != 2 {
		bU = dO
		bV = a3
		bW = a4
		bX = bO
		bY = bP
		bZ = bQ
		a5 = bR
		b0 = as
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = dO
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bO
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bP
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bQ
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto i
bY:
	Fn8670(m, ii, P+8)
	a = m.M
	goto T
b8:
	Fn8570(m, a7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	*(*uint8)(unsafe.Add(a, uint32(v)+1)) = uint8(ix)
	d5 = 0
	goto b2
b0:
	iw = 512
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(iw)
	goto n
bZ:
	a7 = Fn4125(m)
	a = m.M
	if a7 == 0 {
		goto b9
	}
	is = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	it = *(*int32)(unsafe.Add(a, _consts[24]))
	if it == 2 {
		goto ca
	}
	Fn8564(m, g+95)
	a = m.M
ca:
	iu = *(*int32)(unsafe.Add(a, _consts[27]))
	if is == iu {
		goto b8
	}
	Fn8565(m, g+56, a7)
	a = m.M
cb:
	iv = 1
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(iv)
	a8 = g + 56
	mo = *(*int64)(unsafe.Add(a, uint32(a8)+24))
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(a8)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(a8)+8))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(a8)))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = mr
	goto n
b9:
	Fn8566(m, g+56)
	a = m.M
	goto cb
cc:
	jb = base.B2i32(ar == 2)
	if ar == 2 {
		goto cd
	}
	b1 = ar
ce:
	if ea == 2 {
		goto cf
	}
	b2 = ea
cg:
	if en == 2 {
		goto ch
	}
	b3 = en
ci:
	mY = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(cY))) = mY
	jc = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(cY)+8)) = jc
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = m0
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = m5
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+433)))
	if eB == 2 {
		goto cj
	}
	b4 = eB
ck:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+268))
	jd = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if b5 != jd {
		goto W
	}
	bf = b + 260
	je = m.G0
	S = je - 16
	m.G0 = S
	b6 = 4
	eC = *(*int32)(unsafe.Add(a, uint32(bf)))
	jf = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	eD = eC << 1
	if uint32(b6) < uint32(eD) {
		goto cl
	}
	b7 = b6
cm:
	Fn8635(m, S+b6, eC, jf, b7, 4, 76)
	a = m.M
	jg = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if jg != 1 {
		goto cn
	}
	jh = *(*int32)(unsafe.Add(a, uint32(S)+8))
	ji = *(*int32)(unsafe.Add(a, uint32(S)+12))
	Fn8633(m, jh, ji)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(b)+353)))
	iz = 0
	mw = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = mw
	iA = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 719
	if iA == 2 {
		ef = 20510324
		goto co
	}
	iB = 20510320
	eb = 32
	ec = b + eb
	iC = 0
	iD = m.G0
	Q = iD - eb
	m.G0 = Q
	ed = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = iC
	ee = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = ee
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = ed
	iE = *(*int32)(unsafe.Add(a, uint32(ec)+8))
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = iE
	mx = *(*int64)(unsafe.Add(a, uint32(ec)))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = mx
	iF = *(*int32)(unsafe.Add(a, _consts[84]))
	if iF != 2 {
		goto cp
	}
	Fn4273(m, ee)
	a = m.M
	iG = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = ed
	iH = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if iH == iG {
		goto X
	}
	Fn8563(m)
	a = m.M
X:
	m.G0 = Q + 32
	ef = 20510324
co:
	w = b + 392
	iI = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = 0
	iJ = m.G0
	h = iJ - 96
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = eg
	eh = Fn1799(m, d, iI, h+44)
	a = m.M
	if eh < eg {
		goto cq
	}
	if eh == 0 {
		goto cr
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+44))
	Fn8690(m, h, a9)
	a = m.M
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if iK == 0 {
		goto cs
	}
	my = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = mB
	ei = 1
ct:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(ei)
	ej = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ej {
		goto o
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ek
	if ek != 0 {
		goto o
	}
	Fn2144(m, a9)
	a = m.M
o:
	m.G0 = h + 96
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+392)))
	if iR != 1 {
		goto cu
	}
	mG = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mJ
	el = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = el
	em = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = em + -1
	if em == el {
		goto U
	}
	goto j
cp:
	Fn8670(m, iB, Q+8)
	a = m.M
	goto X
cv:
	Fn8570(m, ba)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	*(*uint8)(unsafe.Add(a, uint32(w)+1)) = uint8(iQ)
	ei = 0
	goto ct
cr:
	iP = 512
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(iP)
	goto o
cq:
	ba = Fn4125(m)
	a = m.M
	if ba == 0 {
		goto cw
	}
	iL = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	iM = *(*int32)(unsafe.Add(a, _consts[24]))
	if iM == 2 {
		goto cx
	}
	Fn8564(m, h+95)
	a = m.M
cx:
	iN = *(*int32)(unsafe.Add(a, _consts[27]))
	if iL == iN {
		goto cv
	}
	Fn8565(m, h+56, ba)
	a = m.M
cy:
	iO = 1
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(iO)
	bb = h + 56
	mC = *(*int64)(unsafe.Add(a, uint32(bb)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(bb)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(bb)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(bb)))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = mF
	goto o
cw:
	Fn8566(m, h+56)
	a = m.M
	goto cy
cu:
	en = int32(*(*uint8)(unsafe.Add(a, uint32(b)+393)))
	iS = 0
	mK = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = mK
	iT = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 719
	if iT == 2 {
		es = 20510340
		goto cz
	}
	iU = 20510336
	eo = 32
	ep = b + eo
	iV = 0
	iW = m.G0
	R = iW - eo
	m.G0 = R
	eq = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = iV
	er = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = er
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = eq
	iX = *(*int32)(unsafe.Add(a, uint32(ep)+8))
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = iX
	mL = *(*int64)(unsafe.Add(a, uint32(ep)))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = mL
	iY = *(*int32)(unsafe.Add(a, _consts[86]))
	if iY != 2 {
		goto cA
	}
	Fn4273(m, er)
	a = m.M
	iZ = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = eq
	i0 = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if i0 == iZ {
		goto Y
	}
	Fn8563(m)
	a = m.M
Y:
	m.G0 = R + 32
	es = 20510340
cz:
	x = b + 432
	i1 = *(*int32)(unsafe.Add(a, uint32(es)))
	et = 0
	i2 = m.G0
	i = i2 - 96
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = et
	eu = Fn1799(m, d, i1, i+44)
	a = m.M
	if eu < et {
		goto cB
	}
	if eu == 0 {
		goto cC
	}
	bc = *(*int32)(unsafe.Add(a, uint32(i)+44))
	Fn8690(m, i, bc)
	a = m.M
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if i3 == 0 {
		goto cD
	}
	mM = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = mP
	ev = 1
cE:
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(ev)
	ew = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ew {
		goto p
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ex
	if ex != 0 {
		goto p
	}
	Fn2144(m, bc)
	a = m.M
p:
	m.G0 = i + 96
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(b)+432)))
	if ja != 1 {
		goto cc
	}
	mU = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mX
	ey = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ez + -1
	if ez != ey {
		goto j
	}
	goto U
cA:
	Fn8670(m, iU, R+8)
	a = m.M
	goto Y
cF:
	Fn8570(m, bd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cD:
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	*(*uint8)(unsafe.Add(a, uint32(x)+1)) = uint8(i9)
	ev = 0
	goto cE
cC:
	i8 = 512
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(i8)
	goto p
cB:
	bd = Fn4125(m)
	a = m.M
	if bd == 0 {
		goto cG
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	i5 = *(*int32)(unsafe.Add(a, _consts[24]))
	if i5 == 2 {
		goto cH
	}
	Fn8564(m, i+95)
	a = m.M
cH:
	i6 = *(*int32)(unsafe.Add(a, _consts[27]))
	if i4 == i6 {
		goto cF
	}
	Fn8565(m, i+56, bd)
	a = m.M
cI:
	i7 = 1
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(i7)
	be = i + 56
	mQ = *(*int64)(unsafe.Add(a, uint32(be)+24))
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(be)+16))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(be)+8))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = mS
	mT = *(*int64)(unsafe.Add(a, uint32(be)))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = mT
	goto p
cG:
	Fn8566(m, i+56)
	a = m.M
	goto cI
cd:
	b1 = 1
	goto ce
cf:
	b2 = 1
	goto cg
ch:
	b3 = 0
	goto ci
cj:
	b4 = 0
	goto ck
W:
	eE = *(*int32)(unsafe.Add(a, uint32(b)+264))
	ac = eE + b5*76
	base.MemoryCopy(m, ac, b+152, int32(68))
	*(*uint8)(unsafe.Add(a, uint32(ac)+75)) = uint8(b4)
	*(*uint8)(unsafe.Add(a, uint32(ac)+74)) = uint8(b3)
	*(*uint8)(unsafe.Add(a, uint32(ac)+73)) = uint8(b2)
	*(*uint8)(unsafe.Add(a, uint32(ac)+72)) = uint8(b1)
	*(*int32)(unsafe.Add(a, uint32(ac)+68)) = r
	eF = b5 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eG {
		goto Z
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eH
	if eH != 0 {
		goto Z
	}
	Fn2144(m, F)
	a = m.M
Z:
	eI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eI {
		goto aa
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eJ
	if eJ != 0 {
		goto aa
	}
	Fn2144(m, p)
	a = m.M
aa:
	if ar == 2 {
		goto cJ
	}
	eK = ar ^ 1
cK:
	eL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eL {
		goto ab
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eM
	if eM != 0 {
		goto ab
	}
	Fn2144(m, d)
	a = m.M
ab:
	eN = cZ + eK
	eO = c0 + 1
	eP = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(aM) < uint32(eP) {
		goto cL
	}
	eQ = eP
cM:
	if uint32(eQ) <= uint32(eO) {
		fc = eN
		ca = eE
		aw = eF
		goto F
	}
	cZ = eN
	bI = bI + 4
	c0 = eO
	c1 = b4
	c2 = b1
	c3 = b2
	c4 = b3
	c5 = a5
	goto aX
cl:
	b7 = eD
	goto cm
cn:
	jj = *(*int32)(unsafe.Add(a, uint32(S)+8))
	*(*int32)(unsafe.Add(a, uint32(bf))) = b7
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = jj
	m.G0 = S + 16
	goto W
cJ:
	eK = 0
	goto cK
cL:
	eQ = aM
	goto cM
J:
	goto ax
aw:
	eS = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	if eT == 0 {
		goto cN
	}
	b9 = eS
	eU = eT
cO:
	Fn8886(m, b9)
	a = m.M
	eV = eU + -1
	if eV != 0 {
		b9 = b9 + 24
		eU = eV
		goto cO
	}
cN:
	Fn12725(m, eS)
	a = m.M
	goto J
ay:
	eW = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eW {
		goto ac
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = eX
	if eX != 0 {
		goto ac
	}
	Fn2144(m, bg)
	a = m.M
ac:
	goto az
av:
	e4 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < e4 {
		goto b
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = e5
	if e5 != 0 {
		goto b
	}
	Fn2144(m, bh)
	a = m.M
	goto b
ao:
	jr = Fn8648(m, 20510352, ad)
	a = m.M
	ff = jr
	goto ap
cP:
	Fn8570(m, bj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	*(*uint8)(unsafe.Add(a, uint32(y)+1)) = uint8(jA)
	fi = 0
	goto at
ar:
	jz = 512
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(jz)
	goto g
aq:
	bj = Fn4125(m)
	a = m.M
	if bj == 0 {
		goto cQ
	}
	jv = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	jw = *(*int32)(unsafe.Add(a, _consts[24]))
	if jw == 2 {
		goto cR
	}
	Fn8564(m, j+95)
	a = m.M
cR:
	jx = *(*int32)(unsafe.Add(a, _consts[27]))
	if jv == jx {
		goto cP
	}
	Fn8565(m, j+56, bj)
	a = m.M
cS:
	jy = 1
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(jy)
	bk = j + 56
	nb = *(*int64)(unsafe.Add(a, uint32(bk)+24))
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(bk)+16))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(bk)+8))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(bk)))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = ne
	goto g
cQ:
	Fn8566(m, j+56)
	a = m.M
	goto cS
au:
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+473)))
	if jC&1 != 0 {
		goto cT
	}
	ce = l3
	cf = 0
ad:
	s = b + 152
	jI = 20510360
	jJ = m.G0
	af = jJ - 16
	m.G0 = af
	nj = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(af)+4)) = nj
	jK = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(af))) = af + 15
	if jK != 2 {
		goto cU
	}
	cg = 20510372
cV:
	m.G0 = af + 16
	fx = 0
	jM = m.G0
	c = jM - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cg
	jN = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fx
	fy = Fn1799(m, U, jN, c+8)
	a = m.M
	if fy < fx {
		goto cW
	}
	if fy == 0 {
		goto cX
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn8810(m, c+8, bl)
	a = m.M
	jO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if jO == 0 {
		goto cY
	}
	nk = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = nn
	fz = 1
cZ:
	*(*int32)(unsafe.Add(a, uint32(s))) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fA {
		goto q
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fB
	if fB != 0 {
		goto q
	}
	Fn2144(m, bl)
	a = m.M
q:
	m.G0 = c + 96
	jT = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if jT != 1 {
		goto c0
	}
	nt = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = nw
	goto c
cT:
	if aw != 0 {
		goto c1
	}
	fw = 0
c2:
	ce = fw
	cf = 1
	goto ad
c1:
	fl = aw & 3
	fm = 0
	if uint32(aw) < 4 {
		fq = fm
		fr = fm
		goto c3
	}
	fn = 0
	fo = fn
	ae = ca + 302
	fp = fn
c4:
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(ae+-228))))
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(ae+-152))))
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(ae+-76))))
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	cb = fo + jD + jE + jF + jG
	cc = fp + 4
	if aw&-4 != cc {
		fo = cb
		ae = ae + 304
		fp = cc
		goto c4
	}
	if fl == 0 {
		ce = cb
		cf = 1
		goto ad
	}
	fq = cb
	fr = cc
c3:
	fs = fq
	cd = fr*76 + ca + 74
	ft = fl
c5:
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	fu = fs + jH
	fv = ft + -1
	if fv != 0 {
		fs = fu
		cd = cd + 76
		ft = fv
		goto c5
	}
	fw = fu
	goto c2
cU:
	jL = Fn8648(m, 20510368, af)
	a = m.M
	cg = jL
	goto cV
c6:
	Fn8570(m, bm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cY:
	jS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = jS
	ns = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = ns
	fz = 0
	goto cZ
cX:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(int32(4722))<<32 | base.I64_extend_i32_u(c+4)
	Fn9433(m, b+160, 16780778, c+8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	goto q
cW:
	bm = Fn4125(m)
	a = m.M
	if bm == 0 {
		goto c7
	}
	jP = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	jQ = *(*int32)(unsafe.Add(a, _consts[24]))
	if jQ == 2 {
		goto c8
	}
	Fn8564(m, c+95)
	a = m.M
c8:
	jR = *(*int32)(unsafe.Add(a, _consts[27]))
	if jP == jR {
		goto c6
	}
	Fn8565(m, c+56, bm)
	a = m.M
c9:
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	bn = c + 56
	no = *(*int64)(unsafe.Add(a, uint32(bn)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = no
	np = *(*int64)(unsafe.Add(a, uint32(bn)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(bn)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(bn)))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = nr
	goto q
c7:
	Fn8566(m, c+56)
	a = m.M
	goto c9
c0:
	fC = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fC
	ch = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ch
	ax = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(b+80)
	bo = b + 140
	fD = 16967957
	ci = b + 152
	fE = 1
	if ci&fE == 0 {
		goto da
	}
	T = int32(uint32(ci) >> 1)
	if T == 0 {
		cj = fE
		goto ae
	}
	bp = Fn12722(m, T)
	a = m.M
	if bp == 0 {
		goto db
	}
	if T == 0 {
		cj = bp
		goto ae
	}
	base.MemoryCopy(m, bp, fD, T)
	cj = bp
ae:
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = cj
	*(*int32)(unsafe.Add(a, uint32(bo))) = T
dc:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+140))
	br = *(*int32)(unsafe.Add(a, uint32(b)+144))
	jU = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	jV = 20510376
	jW = m.G0
	ag = jW - 16
	m.G0 = ag
	nx = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(ag)+4)) = nx
	jX = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ag + 15
	if jX != 2 {
		goto dd
	}
	fF = 20510388
de:
	m.G0 = ag + 16
	if l2 == 0 {
		goto df
	}
	z = b + 512
	ck = *(*int32)(unsafe.Add(a, uint32(l2)))
	jZ = *(*int32)(unsafe.Add(a, uint32(fF)))
	fG = 0
	j0 = m.G0
	k = j0 - 96
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = fG
	fH = Fn1799(m, ck, jZ, k+44)
	a = m.M
	if fH < fG {
		goto dg
	}
	if fH == 0 {
		goto dh
	}
	bs = *(*int32)(unsafe.Add(a, uint32(k)+44))
	Fn8690(m, k, bs)
	a = m.M
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if j1 == 0 {
		goto di
	}
	ny = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = nA
	nB = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = nB
	fI = 1
dj:
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(fI)
	fJ = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fJ {
		goto r
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fK
	if fK != 0 {
		goto r
	}
	Fn2144(m, bs)
	a = m.M
r:
	m.G0 = k + 96
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+512)))
	if j8 != 1 {
		goto dk
	}
	nG = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = nG
	nH = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = nH
	nI = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = nI
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = nJ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if e == 0 {
		goto s
	}
	fL = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = fL + -1
	if fL != 1 {
		goto s
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b+32)))
	Fn9752(m, ay+8)
	a = m.M
	if ay == -1 {
		goto s
	}
	fM = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = fM + -1
	if fM != 1 {
		goto s
	}
	Fn12725(m, ay)
	a = m.M
s:
	if bq != 0 {
		Fn12726(m, br)
		a = m.M
	}
	if ax == 0 {
		goto f
	}
af:
	Fn12726(m, ch)
	a = m.M
	goto f
db:
	Fn8633(m, 1, T)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
da:
	Fn8591(m, bo, fD, ci)
	a = m.M
	goto dc
dd:
	jY = Fn8648(m, 20510384, ag)
	a = m.M
	fF = jY
	goto de
ag:
	kL = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = kL
	oc = *(*int64)(unsafe.Add(a, uint32(b)+260))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = oc
	*(*uint8)(unsafe.Add(a, uint32(b)+211)) = uint8(f8)
	*(*uint8)(unsafe.Add(a, uint32(b)+210)) = uint8(f7)
	*(*uint8)(unsafe.Add(a, uint32(b)+209)) = uint8(cl)
	*(*uint8)(unsafe.Add(a, uint32(b)+208)) = uint8(f6)
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fc
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = jU
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fC
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 9
	bB = Fn12722(m, 112)
	a = m.M
	if bB != 0 {
		goto dl
	}
	Fn8571(m, 8, 112)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
df:
	kD = 20510408
	kE = m.G0
	aj = kE - 16
	m.G0 = aj
	oa = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(aj)+4)) = oa
	kF = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, uint32(aj))) = aj + 15
	if kF != 2 {
		goto dm
	}
dn:
	m.G0 = aj + 16
	kH = 20510424
	kI = m.G0
	ak = kI - 16
	m.G0 = ak
	ob = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(ak)+4)) = ob
	kJ = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(ak))) = ak + 15
	if kJ != 2 {
		goto do
	}
dp:
	m.G0 = ak + 16
	f5 = 2
	f6 = 1
	f7 = f5
	f8 = f5
	goto ag
dq:
	Fn8570(m, bt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
di:
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	*(*uint8)(unsafe.Add(a, uint32(z)+1)) = uint8(j7)
	fI = 0
	goto dj
dh:
	j6 = 512
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(j6)
	goto r
dg:
	bt = Fn4125(m)
	a = m.M
	if bt == 0 {
		goto dr
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	j3 = *(*int32)(unsafe.Add(a, _consts[24]))
	if j3 == 2 {
		goto ds
	}
	Fn8564(m, k+95)
	a = m.M
ds:
	j4 = *(*int32)(unsafe.Add(a, _consts[27]))
	if j2 == j4 {
		goto dq
	}
	Fn8565(m, k+56, bt)
	a = m.M
dt:
	j5 = 1
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(j5)
	bu = k + 56
	nC = *(*int64)(unsafe.Add(a, uint32(bu)+24))
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(bu)+16))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = nD
	nE = *(*int64)(unsafe.Add(a, uint32(bu)+8))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(bu)))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = nF
	goto r
dr:
	Fn8566(m, k+56)
	a = m.M
	goto dt
dk:
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+513)))
	A = b + 552
	j9 = 20510408
	ka = m.G0
	ah = ka - 16
	m.G0 = ah
	nK = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(ah)+4)) = nK
	kb = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ah + 15
	if kb != 2 {
		goto du
	}
	fO = 20510420
dv:
	m.G0 = ah + 16
	kd = *(*int32)(unsafe.Add(a, uint32(fO)))
	fP = 0
	ke = m.G0
	l = ke - 96
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = fP
	fQ = Fn1799(m, ck, kd, l+44)
	a = m.M
	if fQ < fP {
		goto dw
	}
	if fQ == 0 {
		goto dx
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l)+44))
	Fn8690(m, l, bv)
	a = m.M
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if kf == 0 {
		goto dy
	}
	nL = *(*int64)(unsafe.Add(a, uint32(l)+32))
	*(*int64)(unsafe.Add(a, uint32(A)+32)) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = nN
	nO = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = nO
	fR = 1
dz:
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(fR)
	fS = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fS {
		goto t
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = fT
	if fT != 0 {
		goto t
	}
	Fn2144(m, bv)
	a = m.M
t:
	m.G0 = l + 96
	km = int32(*(*uint8)(unsafe.Add(a, uint32(b)+552)))
	if km != 1 {
		goto dA
	}
	nT = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = nW
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if e == 0 {
		goto u
	}
	fU = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = fU + -1
	if fU != 1 {
		goto u
	}
	az = *(*int32)(unsafe.Add(a, uint32(b+32)))
	Fn9752(m, az+8)
	a = m.M
	if az == -1 {
		goto u
	}
	fV = *(*int32)(unsafe.Add(a, uint32(az)+4))
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = fV + -1
	if fV != 1 {
		goto u
	}
	Fn12725(m, az)
	a = m.M
u:
	if bq != 0 {
		Fn12726(m, br)
		a = m.M
	}
	if ax != 0 {
		goto af
	}
	goto f
du:
	kc = Fn8648(m, 20510416, ah)
	a = m.M
	fO = kc
	goto dv
dB:
	Fn8570(m, bw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dy:
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	*(*uint8)(unsafe.Add(a, uint32(A)+1)) = uint8(kl)
	fR = 0
	goto dz
dx:
	kk = 512
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(kk)
	goto t
dw:
	bw = Fn4125(m)
	a = m.M
	if bw == 0 {
		goto dC
	}
	kg = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	kh = *(*int32)(unsafe.Add(a, _consts[24]))
	if kh == 2 {
		goto dD
	}
	Fn8564(m, l+95)
	a = m.M
dD:
	ki = *(*int32)(unsafe.Add(a, _consts[27]))
	if kg == ki {
		goto dB
	}
	Fn8565(m, l+56, bw)
	a = m.M
dE:
	kj = 1
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(kj)
	bx = l + 56
	nP = *(*int64)(unsafe.Add(a, uint32(bx)+24))
	*(*int64)(unsafe.Add(a, uint32(A)+32)) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(bx)+16))
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = nQ
	nR = *(*int64)(unsafe.Add(a, uint32(bx)+8))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(bx)))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = nS
	goto t
dC:
	Fn8566(m, l+56)
	a = m.M
	goto dE
dA:
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+553)))
	B = b + 592
	ko = 20510424
	kp = m.G0
	ai = kp - 16
	m.G0 = ai
	nX = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(ai)+4)) = nX
	kq = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ai + 15
	if kq != 2 {
		goto dF
	}
	fW = 20510436
dG:
	m.G0 = ai + 16
	ks = *(*int32)(unsafe.Add(a, uint32(fW)))
	fX = 0
	kt = m.G0
	n = kt - 96
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = fX
	fY = Fn1799(m, ck, ks, n+44)
	a = m.M
	if fY < fX {
		goto dH
	}
	if fY == 0 {
		goto dI
	}
	by = *(*int32)(unsafe.Add(a, uint32(n)+44))
	Fn8690(m, n, by)
	a = m.M
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ku == 0 {
		goto dJ
	}
	nY = *(*int64)(unsafe.Add(a, uint32(n)+32))
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = nY
	nZ = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = n0
	n1 = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = n1
	fZ = 1
dK:
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(fZ)
	f0 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < f0 {
		goto v
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = f1
	if f1 != 0 {
		goto v
	}
	Fn2144(m, by)
	a = m.M
v:
	m.G0 = n + 96
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+592)))
	if kB != 0 {
		goto dL
	}
	if fN == 2 {
		goto dM
	}
	f2 = fN
dN:
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+593)))
	f6 = f2
	f7 = kn
	f8 = kC
	goto ag
dF:
	kr = Fn8648(m, 20510432, ai)
	a = m.M
	fW = kr
	goto dG
dO:
	Fn8570(m, bz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dJ:
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	*(*uint8)(unsafe.Add(a, uint32(B)+1)) = uint8(kA)
	fZ = 0
	goto dK
dI:
	kz = 512
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(kz)
	goto v
dH:
	bz = Fn4125(m)
	a = m.M
	if bz == 0 {
		goto dP
	}
	kv = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	kw = *(*int32)(unsafe.Add(a, _consts[24]))
	if kw == 2 {
		goto dQ
	}
	Fn8564(m, n+95)
	a = m.M
dQ:
	kx = *(*int32)(unsafe.Add(a, _consts[27]))
	if kv == kx {
		goto dO
	}
	Fn8565(m, n+56, bz)
	a = m.M
dR:
	ky = 1
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(ky)
	bA = n + 56
	n2 = *(*int64)(unsafe.Add(a, uint32(bA)+24))
	*(*int64)(unsafe.Add(a, uint32(B)+32)) = n2
	n3 = *(*int64)(unsafe.Add(a, uint32(bA)+16))
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(bA)+8))
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(bA)))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = n5
	goto v
dP:
	Fn8566(m, n+56)
	a = m.M
	goto dR
dL:
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = n8
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n9
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if e == 0 {
		goto w
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f3 + -1
	if f3 != 1 {
		goto w
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b+32)))
	Fn9752(m, aA+8)
	a = m.M
	if aA == -1 {
		goto w
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = f4 + -1
	if f4 != 1 {
		goto w
	}
	Fn12725(m, aA)
	a = m.M
w:
	if bq != 0 {
		Fn12726(m, br)
		a = m.M
	}
	if ax == 0 {
		goto f
	}
	goto af
dM:
	f2 = 1
	goto dN
dm:
	kG = Fn8648(m, 20510416, aj)
	a = m.M
	goto dn
do:
	kK = Fn8648(m, 20510432, ak)
	a = m.M
	goto dp
dS:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bB
	goto a
dl:
	*(*int64)(unsafe.Add(a, uint32(bB))) = 4294967297
	base.MemoryCopy(m, bB+8, b+152, int32(104))
	goto dS
}
func Fn11531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var fy, K, c1, c2, N, ar, c3, aR, c4, J, bq, fz, fA, c5, aG, c6 int32
	var O, c7, c8, aE, fB, aS, c9, fC, as, br, da, bs, db, fD, dc, bt int32
	var bu, fE, fF, fG, fH, fI, fJ, aT, bv, dd, de, df, dg, bw, dh, di int32
	var fK, aU, fL, aV, fM, dj, bx, fN, fO, aW, fP, fQ, by, dk, fR, fS int32
	var aX, z, dl, bz, L, bA, dm, aY, fT, dn, fU, p, do, C, fV, bB int32
	var fW, fX, fY, fZ, bC, bD, f0, f1, at, bE, dp, f2, dq, bF, f3, f4 int32
	var f5, f6, bG, dr, bH, ds, dt, aZ, a0, bI, bJ, aH, f7, f8, du, bK int32
	var dv, dw, e, dx, c, a1, f, f9, dy, dz, dA, dB, ga, E, gb, gc int32
	var R, gd, dC, ge, gf, gg, gh, gi, bL, aI, gj, dD, gk, gl, dE, bM int32
	var gm, dF, A, gn, bN, gp, gq, S, gr, dG, gs, gt, T, gu, bO, gv int32
	var dH, gw, gx, gy, gz, gA, U, bP, gB, dI, gC, gD, bQ, gE, gF, gG int32
	var V, gH, gI, gJ, gK, bR, gL, gM, gN, gO, bS, gP, gQ, gR, gS, dJ int32
	var gT, gU, bT, gV, gW, gX, gY, gZ, g0, F, bU, P, aJ, a2, bV, dK int32
	var dL, g1, g2, bW, dM, dN, g3, dO, g4, g5, g6, dP, g7, au, bX, g8 int32
	var g9, ha, W, hb, hc, hd, X, dQ, bY, he, dR, a3, bZ, hf, hg, av int32
	var b0, dS, b1, dT, hh, dU, b2, b3, hi, hj, hk, hl, hm, aK, b4, dV int32
	var dW, b5, dX, b6, dY, b7, hn, b8, dZ, d0, a4, H, aL, d1, ho, d2 int32
	var a5, hp, hq, b9, hr, d3, a6, d4, ca, d5, hs, ht, hu, aw, cb, d6 int32
	var hv, d7, cc, hw, hx, hy, hz, hA, cd, ce, cf, d8, hB, hC, hD, hE int32
	var ax, cg, d9, hF, ea, ch, hG, hH, hI, hJ, eb, ec, ci, hK, hL, Y int32
	var hM, Z, hN, aa, hO, ab, q, u, r, v, hP, ed, cj, ee, ef, eg int32
	var hQ, ac, hR, ad, h, k, eh, ei, ej, hS, hT, hU, hV, ck, cl, hW int32
	var hX, ay, cm, ek, hY, el, cn, hZ, h0, h1, h2, co, em, a7, cp, i int32
	var cq, D, en, a8, a9, ba, bb, aM, h3, h4, eo, cr, ep, eq, er, b int32
	var d, bc, g, h5, cs, es, et, eu, h6, y, h7, h8, ae, h9, ev, ia int32
	var ib, ic, id, ie, ew, ct, az, ig, ih, ii, ex, cu, ij, ey, B, ik int32
	var aN, il, im, af, in, bd, io, ip, ag, iq, cv, ir, be, is, it, iu int32
	var iv, iw, ah, cw, ix, bf, iy, iz, bg, iA, iB, iC, ai, iD, iE, ez int32
	var iF, bh, cx, iG, iH, iI, cy, iJ, iK, iL, iM, bi, iN, iO, bj, iP int32
	var iQ, iR, iS, iT, iU, G, cz, Q, aO, bk, cA, eA, eB, iV, iW, cB int32
	var eC, eD, iX, eE, iY, iZ, i0, eF, i1, aA, bl, i2, i3, i4, aj, i5 int32
	var i6, i7, ak, eG, cC, i8, eH, bm, cD, i9, ja, aB, cE, eI, cF, eJ int32
	var jb, eK, cG, cH, jc, jd, je, jf, jg, aP, cI, eL, eM, cJ, eN, cK int32
	var eO, cL, jh, cM, eP, eQ, bn, I, aQ, eR, ji, eS, bo, jj, jk, cN int32
	var jl, eT, bp, eU, cO, eV, jm, jn, jo, aC, cP, eW, jp, eX, cQ, jq int32
	var jr, js, jt, ju, cR, cS, cT, eY, jv, jw, jx, jy, aD, cU, eZ, jz int32
	var e0, cV, jA, jB, jC, jD, e1, e2, cW, jE, jF, jG, al, jH, am, jI int32
	var an, jJ, ao, s, w, t, x, jK, e3, cX, e4, e5, e6, jL, ap, jM int32
	var aq, l, n, j, o, cY, cZ, c0, aF int32
	var jN, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl int64
	var fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx int64
	fy = m.G0
	K = fy - 256
	m.G0 = K
	if l5 == 0 {
		goto k
	}
	c1 = l5 << 2
	if c1 == 0 {
		goto k
	}
	base.MemoryFill(m, l4, int32(0), c1)
k:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = c2
	N = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	c3 = N - ar
	if uint32(N) < uint32(c3) {
		goto F
	}
	aR = c3
G:
	c4 = aR + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = c4
	J = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	jN = int64(*(*uint32)(unsafe.Add(a, uint32(J)+336)))
	e7 = jN * base.I64_extend_i32_u(c4)
	if base.I32_wrap_i64(int64(uint64(e7)>>32)) != 0 {
		goto H
	}
	bq = base.I32_wrap_i64(e7)
	fz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(l1)))
	if fA != 0 {
		goto I
	}
	c5 = 2097152
J:
	if uint32(c5) < uint32(bq) {
		goto K
	}
	aG = int32(uint32(bq)>>5) + base.B2i32(bq&31 != 0)
	c6 = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(c6) < uint32(aG) {
		O = c6
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = aG
	O = aG
L:
	c7 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if O == 0 {
		goto l
	}
	c8 = O << 2
	if c8 == 0 {
		goto l
	}
	base.MemoryFill(m, c7, int32(0), c8)
l:
	if uint32(aG) <= uint32(O) {
		di = O
		goto m
	}
	aE = aG - O
	fB = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if uint32(aE) <= uint32(fB-O) {
		aT = O
		bv = c7
		goto n
	}
	aS = l2 + 12
	c9 = 4
	fC = m.G0
	as = fC - 16
	m.G0 = as
	br = aE + O
	if uint32(aE) <= uint32(br) {
		goto M
	}
	da = 0
	Fn8633(m, da, da)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aR = c2
	goto G
e:
	m.G0 = aF + 256
	return
j:
	cl = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	hW = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cl != hW {
		goto o
	}
	hX = m.G0
	ay = hX - 16
	m.G0 = ay
	cm = 4
	ek = *(*int32)(unsafe.Add(a, uint32(l2)))
	hY = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	el = ek << 1
	if uint32(cm) < uint32(el) {
		goto N
	}
	cn = cm
O:
	Fn11529(m, ay+cm, ek, hY, cn, 4, 12)
	a = m.M
	hZ = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if hZ != 1 {
		goto P
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	h1 = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	Fn8633(m, h0, h1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	hV = *(*int32)(unsafe.Add(a, uint32(J+304)))
	ck = hV
	goto j
R:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	aF = K
	goto e
S:
	ej = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(J)+348))
	if uint32(ej) < uint32(hS) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	aF = K
	goto e
U:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	bx = *(*int32)(unsafe.Add(a, uint32(J)+304))
	fN = *(*int32)(unsafe.Add(a, uint32(J)+308))
	if bx == fN {
		ck = bx
		goto j
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	if fO == 255 {
		goto W
	}
	aW = l1 + 8
X:
	fP = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(aW)))
	by = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if uint32(N) < uint32(by) {
		goto Y
	}
	dk = by
Z:
	fR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+12)))
	aX = l0
	z = l2
	dl = l4
	bz = l5
	L = K
	bA = N
	dm = ar
	aY = J
	fT = bx
	dn = fP
	fU = fQ
	p = by
	do = dk
	C = fR
	fV = base.B2i32(fS&255 == 2)
	bB = ar
aa:
	if fV != 0 {
		bC = bB
		goto ab
	}
	fW = *(*int32)(unsafe.Add(a, uint32(dn)+8))
	fX = *(*int32)(unsafe.Add(a, uint32(dn)+20))
	m.T0[fX].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, L, fU+(fW+-1)&-8+8, C, p, bB, bA)
	a = m.M
	fY = *(*int32)(unsafe.Add(a, uint32(L)))
	if fY == 0 {
		ei = L
		goto p
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bC = fZ
ab:
	bD = *(*int32)(unsafe.Add(a, uint32(z)+8))
	f0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if bD != f0 {
		goto q
	}
	f1 = m.G0
	at = f1 - 16
	m.G0 = at
	bE = 4
	dp = *(*int32)(unsafe.Add(a, uint32(z)))
	f2 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dq = dp << 1
	if uint32(bE) < uint32(dq) {
		goto ac
	}
	bF = bE
ad:
	Fn11529(m, at+bE, dp, f2, bF, 4, 12)
	a = m.M
	f3 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if f3 != 1 {
		goto ae
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	f5 = *(*int32)(unsafe.Add(a, uint32(at)+12))
	Fn8633(m, f4, f5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dj
	aF = K
	goto e
H:
	aV = Fn12722(m, 12)
	a = m.M
	if aV != 0 {
		goto af
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	aU = Fn12723(m, 12)
	a = m.M
	if aU == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = aR
	fL = 2
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(fL)
	dj = aU
	goto r
I:
	c5 = fz << 3
	goto J
m:
	if uint32(N) < uint32(ar) {
		goto R
	}
	fK = *(*int32)(unsafe.Add(a, uint32(l3)))
	switch fK {
	default:
		goto V
	case 1:
		goto Q
	case 2:
		goto S
	}
n:
	dd = 2
	de = bv + aT<<(uint(dd)%32)
	if uint32(aE) < uint32(dd) {
		bw = aT
		dh = de
		goto ag
	}
	df = aE<<2 + -4
	if df == 0 {
		goto ah
	}
	base.MemoryFill(m, de, int32(0), df)
ah:
	dg = aT + aE
	bw = dg + -1
	dh = bv + dg<<2 + -4
ag:
	*(*int32)(unsafe.Add(a, uint32(dh))) = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = bw + 1
	di = bw
	goto m
ai:
	fI = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	fJ = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	aT = fJ
	bv = fI
	goto n
M:
	bs = 4
	db = *(*int32)(unsafe.Add(a, uint32(aS)))
	fD = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	dc = db << 1
	if uint32(br) < uint32(dc) {
		goto aj
	}
	bt = br
ak:
	if uint32(bt) < uint32(bs) {
		goto al
	}
	bu = bt
am:
	Fn11529(m, as+bs, db, fD, bu, c9, c9)
	a = m.M
	fE = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if fE != 1 {
		goto an
	}
	fF = *(*int32)(unsafe.Add(a, uint32(as)+8))
	fG = *(*int32)(unsafe.Add(a, uint32(as)+12))
	Fn8633(m, fF, fG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	bt = dc
	goto ak
al:
	bu = bs
	goto am
an:
	fH = *(*int32)(unsafe.Add(a, uint32(as)+8))
	*(*int32)(unsafe.Add(a, uint32(aS))) = bu
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = fH
	m.G0 = as + 16
	goto ai
ao:
	dj = aV
	goto r
af:
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = aR
	fM = 2
	*(*uint8)(unsafe.Add(a, uint32(aV))) = uint8(fM)
	goto ao
W:
	aW = 19770560
	goto X
Y:
	dk = N
	goto Z
p:
	*(*int32)(unsafe.Add(a, uint32(aX))) = 0
	aF = ei
	goto e
ap:
	ei = L
	goto p
q:
	bG = bD + 1
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bG
	dr = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bH = dr + bD*12
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = fT
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(bH))) = ds
	if bG == ds {
		goto aq
	}
	dt = bG
	aZ = dr
ar:
	a0 = dt + -1
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = a0
	bI = aZ + a0*12
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if f7 != 1 {
		goto as
	}
	if uint32(bz) <= uint32(aH) {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(dl+aH<<2))) = bJ
	h = a0
	k = aZ
a:
	if h != 0 {
		dt = h
		aZ = k
		goto ar
	}
aq:
	eh = bC + 1
	if uint32(eh) <= uint32(bA) {
		bB = eh
		goto aa
	}
	goto ap
ac:
	bF = dq
	goto ad
ae:
	f6 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	*(*int32)(unsafe.Add(a, uint32(z))) = bF
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = f6
	m.G0 = at + 16
	goto q
at:
	hR = m.G0
	ad = hR - 32
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = bz
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = aH
	fk = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(ad)+24)) = fk | base.I64_extend_i32_u(ad+8)
	*(*int64)(unsafe.Add(a, uint32(ad)+16)) = fk | base.I64_extend_i32_u(ad+12)
	Fn8594(m, 16778292, ad+16, 19770592)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	f8 = *(*int32)(unsafe.Add(a, uint32(z)+24))
	du = f8*aH + (bJ - dm)
	bK = int32(uint32(du) >> 5)
	dv = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if uint32(dv) <= uint32(bK) {
		ef = bK
		eg = dv
		goto au
	}
	dw = bK
	e = bJ
	dx = du
	c = a0
	a1 = aH
	f = aZ
av:
	f9 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dy = f9 + dw<<2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = int32(1) << (uint(dx) % 32)
	if dz&dA != 0 {
		h = c
		k = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = int32(int64(dz) | int64(dA))
	dB = *(*int32)(unsafe.Add(a, uint32(aY)+336))
	if uint32(dB) <= uint32(a1) {
		goto aw
	}
	ga = *(*int32)(unsafe.Add(a, uint32(aY)+332))
	E = ga + a1*20
	gb = *(*int32)(unsafe.Add(a, uint32(E)))
	switch gb {
	default:
	case 1:
		goto ax
	case 2:
		goto ay
	case 3:
		goto az
	case 4:
		goto aA
	case 5:
		goto aB
	case 6:
		goto aC
	case 7:
		h = c
		k = f
		goto a
	case 8:
		goto aD
	}
	if uint32(do) <= uint32(e) {
		h = c
		k = f
		goto a
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(C+e))))
	if uint32(dC) < uint32(gd) {
		h = c
		k = f
		goto a
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(E)+9)))
	if uint32(ge) < uint32(dC) {
		h = c
		k = f
		goto a
	}
	gf = *(*int32)(unsafe.Add(a, uint32(E)+4))
	q = e + 1
	u = c
	r = gf
	v = f
c:
	hP = *(*int32)(unsafe.Add(a, uint32(z)+24))
	ed = hP*r + (q - dm)
	cj = int32(uint32(ed) >> 5)
	ee = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if uint32(cj) < uint32(ee) {
		dw = cj
		e = q
		dx = ed
		c = u
		a1 = r
		f = v
		goto av
	}
	ef = cj
	eg = ee
au:
	hQ = m.G0
	ac = hQ - 32
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = eg
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = ef
	fj = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(ac)+24)) = fj | base.I64_extend_i32_u(ac+8)
	*(*int64)(unsafe.Add(a, uint32(ac)+16)) = fj | base.I64_extend_i32_u(ac+12)
	Fn8594(m, 16778292, ac+16, 19772400)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	hO = m.G0
	ab = hO - 32
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = dE
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = bM
	fi = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(ab)+24)) = fi | base.I64_extend_i32_u(ab+8)
	*(*int64)(unsafe.Add(a, uint32(ab)+16)) = fi | base.I64_extend_i32_u(ab+12)
	Fn8594(m, 16778292, ab+16, 19772108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	hN = m.G0
	aa = hN - 32
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = bT
	fh = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aa)+24)) = fh | base.I64_extend_i32_u(aa+8)
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = fh | base.I64_extend_i32_u(aa+12)
	Fn8594(m, 16778292, aa+16, 19769872)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	hM = m.G0
	Z = hM - 32
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = bS
	fg = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(Z)+24)) = fg | base.I64_extend_i32_u(Z+8)
	*(*int64)(unsafe.Add(a, uint32(Z)+16)) = fg | base.I64_extend_i32_u(Z+12)
	Fn8594(m, 16778292, Z+16, 19769824)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	hL = m.G0
	Y = hL - 32
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = bR
	ff = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(Y)+24)) = ff | base.I64_extend_i32_u(Y+8)
	*(*int64)(unsafe.Add(a, uint32(Y)+16)) = ff | base.I64_extend_i32_u(Y+12)
	Fn8594(m, 16778292, Y+16, 19769840)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(aX))) = 1
	hK = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = hK
	aF = L
	goto e
aI:
	if e == p {
		q = p
		u = c
		r = A
		v = f
		goto c
	}
	h = c
	k = f
	goto a
aB:
	hB = *(*int32)(unsafe.Add(a, uint32(E)+8))
	hC = *(*int32)(unsafe.Add(a, uint32(E)+4))
	hD = *(*int32)(unsafe.Add(a, uint32(z)))
	if c != hD {
		goto s
	}
	hE = m.G0
	ax = hE - 16
	m.G0 = ax
	cg = 4
	d9 = *(*int32)(unsafe.Add(a, uint32(z)))
	hF = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ea = d9 << 1
	if uint32(cg) < uint32(ea) {
		goto aJ
	}
	ch = cg
aK:
	Fn11529(m, ax+cg, d9, hF, ch, 4, 12)
	a = m.M
	hG = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if hG != 1 {
		goto aL
	}
	hH = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	hI = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	Fn8633(m, hH, hI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	d4 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if uint32(bz) <= uint32(ca) {
		q = e
		u = c
		r = d4
		v = f
		goto c
	}
	d5 = dl + ca<<2
	hs = *(*int32)(unsafe.Add(a, uint32(d5)))
	ht = *(*int32)(unsafe.Add(a, uint32(z)))
	if c != ht {
		cd = f
		goto t
	}
	hu = m.G0
	aw = hu - 16
	m.G0 = aw
	cb = 4
	d6 = *(*int32)(unsafe.Add(a, uint32(z)))
	hv = *(*int32)(unsafe.Add(a, uint32(z)+4))
	d7 = d6 << 1
	if uint32(cb) < uint32(d7) {
		goto aM
	}
	cc = cb
aN:
	Fn11529(m, aw+cb, d6, hv, cc, 4, 12)
	a = m.M
	hw = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if hw != 1 {
		goto aO
	}
	hx = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	hy = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	Fn8633(m, hx, hy)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	dQ = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if dQ == 0 {
		h = c
		k = f
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(E)+4))
	he = *(*int32)(unsafe.Add(a, uint32(bY)))
	dR = 2
	a3 = dQ << (uint(dR) % 32)
	bZ = int32(uint32(a3+-4) >> (uint(dR) % 32))
	hf = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(bZ) <= uint32(hf-c) {
		aK = c
		goto u
	}
	hg = m.G0
	av = hg - 16
	m.G0 = av
	b0 = bZ + c
	if uint32(bZ) <= uint32(b0) {
		goto aP
	}
	dS = 0
	Fn8633(m, dS, dS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	A = *(*int32)(unsafe.Add(a, uint32(E)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(E)+8))
	switch base.I32_ctz(gn) {
	default:
	case 1:
		goto aI
	case 2:
		goto aQ
	case 3:
		goto aR
	case 4:
		goto aS
	case 5:
		goto aT
	case 6:
		goto aU
	case 7:
		goto aV
	case 8:
		goto aW
	case 9:
		goto aX
	case 10:
		goto aY
	case 11:
		goto aZ
	case 12:
		goto a0
	case 13:
		goto a1
	case 14:
		goto a2
	case 15:
		goto a3
	case 16:
		goto a4
	case 17:
		goto a5
	}
	if e != 0 {
		h = c
		k = f
		goto a
	}
	q = 0
	u = c
	r = A
	v = f
	goto c
ay:
	if uint32(bA) <= uint32(e) {
		h = c
		k = f
		goto a
	}
	if uint32(p) <= uint32(e) {
		h = c
		k = f
		goto a
	}
	dE = *(*int32)(unsafe.Add(a, uint32(E+8)))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(C+e))))
	if uint32(dE) <= uint32(bM) {
		goto aE
	}
	gm = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(gm+bM<<2)))
	if dF == 0 {
		h = c
		k = f
		goto a
	}
	q = e + 1
	u = c
	r = dF
	v = f
	goto c
ax:
	if uint32(do) <= uint32(e) {
		h = c
		k = f
		goto a
	}
	gg = *(*int32)(unsafe.Add(a, uint32(E)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(E+8)))
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(C+e))))
	bL = gh << 3
	aI = gg + 5
a6:
	if bL == 0 {
		h = c
		k = f
		goto a
	}
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(aI+-1))))
	dD = gi & 255
	if uint32(dD) < uint32(gj) {
		h = c
		k = f
		goto a
	}
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if uint32(gk) < uint32(dD) {
		bL = bL + -8
		aI = aI + 8
		goto a6
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aI+-5)))
	q = e + 1
	u = c
	r = gl
	v = f
	goto c
aw:
	gc = m.G0
	R = gc - 32
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = dB
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = a1
	e8 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = e8 | base.I64_extend_i32_u(R+8)
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = e8 | base.I64_extend_i32_u(R+12)
	Fn8594(m, 16778292, R+16, 19768852)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	if dH&1 == 0 {
		h = c
		k = f
		goto a
	}
	q = e
	u = c
	r = A
	v = f
	goto c
a8:
	if uint32(p) <= uint32(e) {
		goto a9
	}
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(C+e))))
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+352)))
	if hb == hc {
		q = e
		u = c
		r = A
		v = f
		goto c
	}
	h = c
	k = f
	goto a
ba:
	bX = e + -1
	if uint32(p) <= uint32(bX) {
		goto bb
	}
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(C+bX))))
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+352)))
	if g8 == g9 {
		q = e
		u = c
		r = A
		v = f
		goto c
	}
	h = c
	k = f
	goto a
a5:
	g0 = m.G0
	F = g0 - 32
	m.G0 = F
	if uint32(p) <= uint32(e) {
		goto h
	}
	bU = C + e
	P = int32(*(*int8)(unsafe.Add(a, uint32(bU))))
	if P <= -1 {
		goto bc
	}
	dP = P & 255
bd:
	g7 = Fn11527(m, dP)
	a = m.M
	au = g7&255 ^ 1
f:
	m.G0 = F + 32
	if au&255 != 0 {
		q = e
		u = c
		r = A
		v = f
		goto c
	}
	h = c
	k = f
	goto a
a4:
	gZ = Fn11523(m, C, p, e)
	a = m.M
	if gZ&255 != 0 {
		q = e
		u = c
		r = A
		v = f
		goto c
	}
	h = c
	k = f
	goto a
a3:
	if uint32(p) <= uint32(e) {
		q = e
		u = c
		r = A
		v = f
		goto c
	}
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(C+e))))
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(gX)+uint32(_consts[95]))))
	if gY == 0 {
		q = e
		u = c
		r = A
		v = f
		goto c
	}
	h = c
	k = f
	goto a
a2:
	if e != 0 {
		goto be
	}
	q = 0
	u = c
	r = A
	v = f
	goto c
a1:
	gU = Fn11522(m, C, p, e)
	a = m.M
	if gU&255 != 0 {
		q = e
		u = c
		r = A
		v = f
		goto c
	}
	h = c
	k = f
	goto a
a0:
	gT = Fn11521(m, C, p, e)
	a = m.M
	if gT&255 != 0 {
		q = e
		u = c
		r = A
		v = f
		goto c
	}
	h = c
	k = f
	goto a
aZ:
	if e == 0 {
		h = c
		k = f
		goto a
	}
	bS = e + -1
	if uint32(p) <= uint32(bS) {
		goto aG
	}
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(C+bS))))
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(gP)+uint32(_consts[95]))))
	if uint32(p) <= uint32(e) {
		dJ = 1
		goto bf
	}
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(C+e))))
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(gR)+uint32(_consts[95]))))
	dJ = gS ^ 1
bf:
	if gQ&1 == 0 {
		h = c
		k = f
		goto a
	}
	if dJ&1 != 0 {
		q = e
		u = c
		r = A
		v = f
		goto c
	}
	h = c
	k = f
	goto a
aY:
	if e != 0 {
		goto bg
	}
	if p == 0 {
		h = c
		k = f
		goto a
	}
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	base.MemoryCopy(m, L, int32(19769492), int32(256))
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(L+gJ))))
	if gK == 0 {
		h = c
		k = f
		goto a
	}
	q = 0
	u = c
	r = A
	v = f
	goto c
aX:
	gI = Fn11520(m, C, p, e)
	a = m.M
	if gI&255 != 0 {
		q = e
		u = c
		r = A
		v = f
		goto c
	}
	h = c
	k = f
	goto a
aW:
	gH = Fn11519(m, C, p, e)
	a = m.M
	if gH&255 != 0 {
		q = e
		u = c
		r = A
		v = f
		goto c
	}
	h = c
	k = f
	goto a
aV:
	if e == 0 {
		goto bh
	}
	bP = e + -1
	if uint32(p) <= uint32(bP) {
		goto bi
	}
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(C+bP))))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(gB)+uint32(_consts[95]))))
	if uint32(p) <= uint32(e) {
		goto bj
	}
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(C+e))))
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(gC)+uint32(_consts[95]))))
	if dI&255 == gD {
		q = e
		u = c
		r = A
		v = f
		goto c
	}
	h = c
	k = f
	goto a
aU:
	if e == 0 {
		goto bk
	}
	bO = e + -1
	if uint32(p) <= uint32(bO) {
		goto bl
	}
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(C+bO))))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(gv)+uint32(_consts[95]))))
	if uint32(p) <= uint32(e) {
		goto a7
	}
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(C+e))))
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(gw)+uint32(_consts[95]))))
	if dH&255 != gx {
		q = e
		u = c
		r = A
		v = f
		goto c
	}
	h = c
	k = f
	goto a
aT:
	if e != p {
		goto bm
	}
	q = p
	u = c
	r = A
	v = f
	goto c
aS:
	if e != 0 {
		goto bn
	}
	q = 0
	u = c
	r = A
	v = f
	goto c
aR:
	if e != p {
		goto a8
	}
	q = p
	u = c
	r = A
	v = f
	goto c
aQ:
	if e != 0 {
		goto ba
	}
	q = 0
	u = c
	r = A
	v = f
	goto c
bn:
	bN = e + -1
	if uint32(p) <= uint32(bN) {
		goto bo
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(C+bN))))
	switch gp + -10 {
	case 0:
		q = e
		u = c
		r = A
		v = f
		goto c
	default:
		h = c
		k = f
		goto a
	case 3:
	}
	if uint32(p) <= uint32(e) {
		q = e
		u = c
		r = A
		v = f
		goto c
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(C+e))))
	if gr != 10 {
		q = e
		u = c
		r = A
		v = f
		goto c
	}
	h = c
	k = f
	goto a
bo:
	gq = m.G0
	S = gq - 32
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = bN
	e9 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(S)+24)) = e9 | base.I64_extend_i32_u(S+8)
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = e9 | base.I64_extend_i32_u(S+12)
	Fn8594(m, 16778292, S+16, 19769460)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	if uint32(p) <= uint32(e) {
		goto bp
	}
	dG = C + e
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	switch gs + -10 {
	case 0:
	default:
		h = c
		k = f
		goto a
	case 3:
		q = e
		u = c
		r = A
		v = f
		goto c
	}
	if e != 0 {
		goto bq
	}
	q = 0
	u = c
	r = A
	v = f
	goto c
bp:
	gt = m.G0
	T = gt - 32
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = e
	fa = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(T)+24)) = fa | base.I64_extend_i32_u(T+8)
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = fa | base.I64_extend_i32_u(T+12)
	Fn8594(m, 16778292, T+16, 19769444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(dG+-1))))
	if gu != 13 {
		q = e
		u = c
		r = A
		v = f
		goto c
	}
	h = c
	k = f
	goto a
bl:
	gA = m.G0
	U = gA - 32
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = bO
	fb = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(U)+24)) = fb | base.I64_extend_i32_u(U+8)
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = fb | base.I64_extend_i32_u(U+12)
	Fn8594(m, 16778292, U+16, 19769476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	if p == 0 {
		h = c
		k = f
		goto a
	}
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(gy)+uint32(_consts[95]))))
	if gz == 0 {
		h = c
		k = f
		goto a
	}
	q = 0
	u = c
	r = A
	v = f
	goto c
bj:
	if dI&1 == 0 {
		q = e
		u = c
		r = A
		v = f
		goto c
	}
	h = c
	k = f
	goto a
bi:
	gG = m.G0
	V = gG - 32
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = bP
	fc = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(V)+24)) = fc | base.I64_extend_i32_u(V+8)
	*(*int64)(unsafe.Add(a, uint32(V)+16)) = fc | base.I64_extend_i32_u(V+12)
	Fn8594(m, 16778292, V+16, 19769476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	bQ = 0
	if p == bQ {
		q = bQ
		u = c
		r = A
		v = f
		goto c
	}
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(gE)+uint32(_consts[95]))))
	if gF == 0 {
		q = bQ
		u = c
		r = A
		v = f
		goto c
	}
	h = c
	k = f
	goto a
bg:
	bR = e + -1
	if uint32(p) <= uint32(bR) {
		goto aH
	}
	if uint32(p) <= uint32(e) {
		h = c
		k = f
		goto a
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(C+bR))))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(C+e))))
	base.MemoryCopy(m, L, int32(19769492), int32(256))
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(gL)+uint32(_consts[95]))))
	if gN != 0 {
		h = c
		k = f
		goto a
	}
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(L+gM))))
	if gO&1 != 0 {
		q = e
		u = c
		r = A
		v = f
		goto c
	}
	h = c
	k = f
	goto a
be:
	bT = e + -1
	if uint32(p) <= uint32(bT) {
		goto aF
	}
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(C+bT))))
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(gV)+uint32(_consts[95]))))
	if gW == 0 {
		q = e
		u = c
		r = A
		v = f
		goto c
	}
	h = c
	k = f
	goto a
h:
	au = 1
	goto f
br:
	Fn8624(m, 19774460)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	aJ = 0
	if uint32(P) < 4294967232 {
		au = aJ
		goto f
	}
	a2 = p - e
	if 4294967264 <= uint32(P) {
		goto bs
	}
	bV = 2
bt:
	if uint32(bV) <= uint32(a2) {
		dL = bV
		goto v
	}
	au = aJ
	goto f
v:
	Fn8838(m, F+12, bU, dL)
	a = m.M
	g1 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if g1 != 0 {
		au = aJ
		goto f
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if g2 == 0 {
		goto bu
	}
	if 4294967264 <= uint32(P) {
		goto bv
	}
	bW = 2
bw:
	if uint32(bW) <= uint32(a2) {
		dN = bW
		goto w
	}
	goto h
bx:
	if 4294967287 < uint32(P) {
		au = aJ
		goto f
	}
	dK = 4
	if uint32(a2) < uint32(dK) {
		au = aJ
		goto f
	}
	dL = dK
	goto v
bs:
	if 4294967280 <= uint32(P) {
		goto bx
	}
	bV = 3
	goto bt
w:
	Fn8838(m, F+12, bU, dN)
	a = m.M
	g3 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if g3 != 0 {
		goto h
	}
	dO = *(*int32)(unsafe.Add(a, uint32(F)+16))
	g4 = *(*int32)(unsafe.Add(a, uint32(F)+20))
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = dO + g4
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = dO
	Fn11528(m, F, F+24)
	a = m.M
	g5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if g5 != 1 {
		goto br
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dP = g6
	goto bd
by:
	if 4294967287 < uint32(P) {
		goto h
	}
	dM = 4
	if uint32(a2) < uint32(dM) {
		goto h
	}
	dN = dM
	goto w
bv:
	if 4294967280 <= uint32(P) {
		goto by
	}
	bW = 3
	goto bw
bu:
	Fn8624(m, 19774460)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	ha = m.G0
	W = ha - 32
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = bX
	fd = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(W)+24)) = fd | base.I64_extend_i32_u(W+8)
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = fd | base.I64_extend_i32_u(W+12)
	Fn8594(m, 16778292, W+16, 19769792)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	hd = m.G0
	X = hd - 32
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = e
	fe = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(X)+24)) = fe | base.I64_extend_i32_u(X+8)
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = fe | base.I64_extend_i32_u(X+12)
	Fn8594(m, 16778292, X+16, 19769808)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	b4 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if a3 == 4 {
		a6 = aK
		goto x
	}
	dV = bY + a3
	dW = a3 + -8
	b5 = (int32(uint32(dW)>>2) + 1) & 3
	if b5 == 0 {
		d0 = dV
		a4 = aK
		goto bz
	}
	dX = 12
	b6 = 0
	dY = dV
bA:
	b7 = dY + -4
	hn = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = b4 + aK*dX + b6
	*(*int32)(unsafe.Add(a, uint32(b8+8))) = e
	*(*int32)(unsafe.Add(a, uint32(b8+4))) = hn
	*(*int32)(unsafe.Add(a, uint32(b8))) = 0
	dZ = b6 + 12
	if b5*dX != dZ {
		b6 = dZ
		dY = b7
		goto bA
	}
	d0 = b7
	a4 = aK + b5
bz:
	if uint32(dW) < 12 {
		a6 = a4
		goto x
	}
	H = b4 + a4*12
	aL = d0
	d1 = a4
bB:
	ho = *(*int32)(unsafe.Add(a, uint32(aL+-4)))
	*(*int32)(unsafe.Add(a, uint32(H+8))) = e
	d2 = 4
	*(*int32)(unsafe.Add(a, uint32(H+d2))) = ho
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = a5
	hp = *(*int32)(unsafe.Add(a, uint32(aL+-8)))
	*(*int32)(unsafe.Add(a, uint32(H+20))) = e
	*(*int32)(unsafe.Add(a, uint32(H+16))) = hp
	*(*int32)(unsafe.Add(a, uint32(H+12))) = a5
	hq = *(*int32)(unsafe.Add(a, uint32(aL+-12)))
	*(*int32)(unsafe.Add(a, uint32(H+32))) = e
	*(*int32)(unsafe.Add(a, uint32(H+28))) = hq
	*(*int32)(unsafe.Add(a, uint32(H+24))) = a5
	b9 = aL + -16
	hr = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(H+44))) = e
	*(*int32)(unsafe.Add(a, uint32(H+40))) = hr
	*(*int32)(unsafe.Add(a, uint32(H+36))) = a5
	d3 = d1 + d2
	if b9 != bY+4 {
		H = H + 48
		aL = b9
		d1 = d3
		goto bB
	}
	a6 = d3
x:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = a6
	q = e
	u = a6
	r = he
	v = b4
	goto c
bC:
	hm = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aK = hm
	goto u
aP:
	b1 = 4
	dT = *(*int32)(unsafe.Add(a, uint32(z)))
	hh = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dU = dT << 1
	if uint32(b0) < uint32(dU) {
		goto bD
	}
	b2 = b0
bE:
	if uint32(b2) < uint32(b1) {
		goto bF
	}
	b3 = b2
bG:
	Fn11529(m, av+b1, dT, hh, b3, 4, 12)
	a = m.M
	hi = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if hi != 1 {
		goto bH
	}
	hj = *(*int32)(unsafe.Add(a, uint32(av)+8))
	hk = *(*int32)(unsafe.Add(a, uint32(av)+12))
	Fn8633(m, hj, hk)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	b2 = dU
	goto bE
bF:
	b3 = b1
	goto bG
bH:
	hl = *(*int32)(unsafe.Add(a, uint32(av)+8))
	*(*int32)(unsafe.Add(a, uint32(z))) = b3
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = hl
	m.G0 = av + 16
	goto bC
t:
	ce = cd + c*12
	*(*int32)(unsafe.Add(a, uint32(ce)+8)) = hs
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = ca
	cf = 1
	*(*int32)(unsafe.Add(a, uint32(ce))) = cf
	*(*int32)(unsafe.Add(a, uint32(d5))) = e + cf
	d8 = c + cf
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = d8
	q = e
	u = d8
	r = d4
	v = cd
	goto c
bI:
	hA = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cd = hA
	goto t
aM:
	cc = d7
	goto aN
aO:
	hz = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	*(*int32)(unsafe.Add(a, uint32(z))) = cc
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = hz
	m.G0 = aw + 16
	goto bI
s:
	eb = c + 1
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ci = ec + c*12
	*(*int32)(unsafe.Add(a, uint32(ci)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = hB
	*(*int32)(unsafe.Add(a, uint32(ci))) = 0
	q = e
	u = eb
	r = hC
	v = ec
	goto c
aJ:
	ch = ea
	goto aK
aL:
	hJ = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	*(*int32)(unsafe.Add(a, uint32(z))) = ch
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = hJ
	m.G0 = ax + 16
	goto s
T:
	hT = *(*int32)(unsafe.Add(a, uint32(J)+344))
	hU = *(*int32)(unsafe.Add(a, uint32(hT+ej<<2)))
	ck = hU
	goto j
o:
	co = cl + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = co
	em = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a7 = em + cl*12
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = ck
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(a7))) = cp
	if co == cp {
		cY = a7
		cZ = di
		c0 = cp
		goto y
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if uint32(N) < uint32(i) {
		goto bJ
	}
	cq = i
bK:
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	en = co
	a8 = em
bL:
	a9 = en + -1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = a9
	ba = a8 + a9*12
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	h3 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if h3 != 1 {
		goto bM
	}
	if uint32(l5) <= uint32(aM) {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(l4+aM<<2))) = bb
	l = ba
	n = bb
	j = a9
	o = a8
b:
	if j != 0 {
		en = j
		a8 = o
		goto bL
	}
	cY = l
	cZ = n
	c0 = 0
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cZ
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cY
	*(*int32)(unsafe.Add(a, uint32(l0))) = c0
	aF = K
	goto e
N:
	cn = el
	goto O
P:
	h2 = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = cn
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = h2
	m.G0 = ay + 16
	goto o
bJ:
	cq = N
	goto bK
bN:
	jM = m.G0
	aq = jM - 32
	m.G0 = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = aM
	fx = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aq)+24)) = fx | base.I64_extend_i32_u(aq+8)
	*(*int64)(unsafe.Add(a, uint32(aq)+16)) = fx | base.I64_extend_i32_u(aq+12)
	Fn8594(m, 16778292, aq+16, 19770592)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	h4 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	eo = h4*aM + (bb - ar)
	cr = int32(uint32(eo) >> 5)
	ep = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(ep) <= uint32(cr) {
		e5 = cr
		e6 = ep
		goto bO
	}
	eq = cr
	er = eo
	b = bb
	d = a9
	bc = aM
	g = a8
bP:
	h5 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	cs = h5 + eq<<2
	es = *(*int32)(unsafe.Add(a, uint32(cs)))
	et = int32(1) << (uint(er) % 32)
	if es&et != 0 {
		l = cs
		n = b
		j = d
		o = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = int32(int64(es) | int64(et))
	eu = *(*int32)(unsafe.Add(a, uint32(J)+336))
	if uint32(eu) <= uint32(bc) {
		goto bQ
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(J)+332))
	y = h6 + bc*20
	h7 = *(*int32)(unsafe.Add(a, uint32(y)))
	switch h7 {
	default:
	case 1:
		goto bR
	case 2:
		goto bS
	case 3:
		goto bT
	case 4:
		goto bU
	case 5:
		goto bV
	case 6:
		goto bW
	case 7:
		l = y
		n = b
		j = d
		o = g
		goto b
	case 8:
		goto bX
	}
	if uint32(cq) <= uint32(b) {
		l = y
		n = b
		j = d
		o = g
		goto b
	}
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(D+b))))
	if uint32(ev) < uint32(h9) {
		l = y
		n = b
		j = d
		o = g
		goto b
	}
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(y)+9)))
	if uint32(ia) < uint32(ev) {
		l = y
		n = b
		j = d
		o = g
		goto b
	}
	ib = *(*int32)(unsafe.Add(a, uint32(y)+4))
	s = b + 1
	w = d
	t = ib
	x = g
d:
	jK = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	e3 = jK*t + (s - ar)
	cX = int32(uint32(e3) >> 5)
	e4 = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(cX) < uint32(e4) {
		eq = cX
		er = e3
		b = s
		d = w
		bc = t
		g = x
		goto bP
	}
	e5 = cX
	e6 = e4
bO:
	jL = m.G0
	ap = jL - 32
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = e6
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = e5
	fw = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(ap)+24)) = fw | base.I64_extend_i32_u(ap+8)
	*(*int64)(unsafe.Add(a, uint32(ap)+16)) = fw | base.I64_extend_i32_u(ap+12)
	Fn8594(m, 16778292, ap+16, 19772400)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	jJ = m.G0
	ao = jJ - 32
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = ex
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = cu
	fv = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(ao)+24)) = fv | base.I64_extend_i32_u(ao+8)
	*(*int64)(unsafe.Add(a, uint32(ao)+16)) = fv | base.I64_extend_i32_u(ao+12)
	Fn8594(m, 16778292, ao+16, 19772108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	jI = m.G0
	an = jI - 32
	m.G0 = an
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = bj
	fu = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(an)+24)) = fu | base.I64_extend_i32_u(an+8)
	*(*int64)(unsafe.Add(a, uint32(an)+16)) = fu | base.I64_extend_i32_u(an+12)
	Fn8594(m, 16778292, an+16, 19769872)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	jH = m.G0
	am = jH - 32
	m.G0 = am
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = cy
	ft = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(am)+24)) = ft | base.I64_extend_i32_u(am+8)
	*(*int64)(unsafe.Add(a, uint32(am)+16)) = ft | base.I64_extend_i32_u(am+12)
	Fn8594(m, 16778292, am+16, 19769824)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	jG = m.G0
	al = jG - 32
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = bh
	fs = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(al)+24)) = fs | base.I64_extend_i32_u(al+8)
	*(*int64)(unsafe.Add(a, uint32(al)+16)) = fs | base.I64_extend_i32_u(al+12)
	Fn8594(m, 16778292, al+16, 19769840)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	jF = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cY = jF
	cZ = b
	c0 = 1
	goto y
b2:
	jE = base.B2i32(b == i)
	if b == i {
		s = i
		w = d
		t = B
		x = g
		goto d
	}
	l = jE
	n = i
	j = d
	o = g
	goto b
bV:
	jv = *(*int32)(unsafe.Add(a, uint32(y)+8))
	jw = *(*int32)(unsafe.Add(a, uint32(y)+4))
	jx = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d != jx {
		goto z
	}
	jy = m.G0
	aD = jy - 16
	m.G0 = aD
	cU = 4
	eZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	jz = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	e0 = eZ << 1
	if uint32(cU) < uint32(e0) {
		goto b3
	}
	cV = cU
b4:
	Fn11529(m, aD+cU, eZ, jz, cV, 4, 12)
	a = m.M
	jA = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if jA != 1 {
		goto b5
	}
	jB = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	jC = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	Fn8633(m, jB, jC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	eU = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if uint32(l5) <= uint32(cO) {
		s = b
		w = d
		t = eU
		x = g
		goto d
	}
	eV = l4 + cO<<2
	jm = *(*int32)(unsafe.Add(a, uint32(eV)))
	jn = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d != jn {
		cR = g
		goto A
	}
	jo = m.G0
	aC = jo - 16
	m.G0 = aC
	cP = 4
	eW = *(*int32)(unsafe.Add(a, uint32(l2)))
	jp = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	eX = eW << 1
	if uint32(cP) < uint32(eX) {
		goto b6
	}
	cQ = cP
b7:
	Fn11529(m, aC+cP, eW, jp, cQ, 4, 12)
	a = m.M
	jq = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if jq != 1 {
		goto b8
	}
	jr = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	js = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	Fn8633(m, jr, js)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	eG = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if eG == 0 {
		l = y
		n = b
		j = d
		o = g
		goto b
	}
	cC = *(*int32)(unsafe.Add(a, uint32(y)+4))
	i8 = *(*int32)(unsafe.Add(a, uint32(cC)))
	eH = 2
	bm = eG << (uint(eH) % 32)
	cD = int32(uint32(bm+-4) >> (uint(eH) % 32))
	i9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(cD) <= uint32(i9-d) {
		aP = d
		goto B
	}
	ja = m.G0
	aB = ja - 16
	m.G0 = aB
	cE = cD + d
	if uint32(cD) <= uint32(cE) {
		goto b9
	}
	eI = 0
	Fn8633(m, eI, eI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	B = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ik = *(*int32)(unsafe.Add(a, uint32(y)+8))
	switch base.I32_ctz(ik) {
	default:
	case 1:
		goto b2
	case 2:
		goto ca
	case 3:
		goto cb
	case 4:
		goto cc
	case 5:
		goto cd
	case 6:
		goto ce
	case 7:
		goto cf
	case 8:
		goto cg
	case 9:
		goto ch
	case 10:
		goto ci
	case 11:
		goto cj
	case 12:
		goto ck
	case 13:
		goto cl
	case 14:
		goto cm
	case 15:
		goto cn
	case 16:
		goto co
	case 17:
		goto cp
	}
	if b != 0 {
		l = y
		n = b
		j = d
		o = g
		goto b
	}
	s = 0
	w = d
	t = B
	x = g
	goto d
bS:
	if uint32(N) <= uint32(b) {
		l = y
		n = b
		j = d
		o = g
		goto b
	}
	if uint32(i) <= uint32(b) {
		l = y
		n = b
		j = d
		o = g
		goto b
	}
	ex = *(*int32)(unsafe.Add(a, uint32(y+8)))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(D+b))))
	if uint32(ex) <= uint32(cu) {
		goto bY
	}
	ij = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(ij+cu<<2)))
	if ey == 0 {
		l = y
		n = b
		j = d
		o = g
		goto b
	}
	s = b + 1
	w = d
	t = ey
	x = g
	goto d
bR:
	if uint32(cq) <= uint32(b) {
		l = y
		n = b
		j = d
		o = g
		goto b
	}
	ic = *(*int32)(unsafe.Add(a, uint32(y)+4))
	id = *(*int32)(unsafe.Add(a, uint32(y+8)))
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(D+b))))
	ew = ie & 255
	ct = id << 3
	az = ic + 5
cq:
	if ct == 0 {
		l = az
		n = b
		j = d
		o = g
		goto b
	}
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(az+-1))))
	if uint32(ew) < uint32(ig) {
		l = az
		n = b
		j = d
		o = g
		goto b
	}
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if uint32(ih) < uint32(ew) {
		ct = ct + -8
		az = az + 8
		goto cq
	}
	ii = *(*int32)(unsafe.Add(a, uint32(az+-5)))
	s = b + 1
	w = d
	t = ii
	x = g
	goto d
bQ:
	h8 = m.G0
	ae = h8 - 32
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = eu
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = bc
	fl = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(ae)+24)) = fl | base.I64_extend_i32_u(ae+8)
	*(*int64)(unsafe.Add(a, uint32(ae)+16)) = fl | base.I64_extend_i32_u(ae+12)
	Fn8594(m, 16778292, ae+16, 19768852)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	if be&1 == 0 {
		l = be
		n = b
		j = d
		o = g
		goto b
	}
	s = b
	w = d
	t = B
	x = g
	goto d
cs:
	if uint32(i) <= uint32(b) {
		goto ct
	}
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(D+b))))
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+352)))
	if i5 == i6 {
		s = b
		w = d
		t = B
		x = g
		goto d
	}
	l = y
	n = b
	j = d
	o = g
	goto b
cu:
	bl = b + -1
	if uint32(i) <= uint32(bl) {
		goto cv
	}
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(D+bl))))
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+352)))
	if i2 == i3 {
		s = b
		w = d
		t = B
		x = g
		goto d
	}
	l = bl
	n = b
	j = d
	o = g
	goto b
cp:
	iU = m.G0
	G = iU - 32
	m.G0 = G
	if uint32(i) <= uint32(b) {
		goto i
	}
	cz = D + b
	Q = int32(*(*int8)(unsafe.Add(a, uint32(cz))))
	if Q <= -1 {
		goto cw
	}
	eF = Q & 255
cx:
	i1 = Fn11527(m, eF)
	a = m.M
	aA = i1&255 ^ 1
g:
	m.G0 = G + 32
	if aA&255 != 0 {
		s = b
		w = d
		t = B
		x = g
		goto d
	}
	l = y
	n = b
	j = d
	o = g
	goto b
co:
	iT = Fn11523(m, D, i, b)
	a = m.M
	if iT&255 != 0 {
		s = b
		w = d
		t = B
		x = g
		goto d
	}
	l = y
	n = b
	j = d
	o = g
	goto b
cn:
	if uint32(i) <= uint32(b) {
		s = b
		w = d
		t = B
		x = g
		goto d
	}
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(D+b))))
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(iR)+uint32(_consts[95]))))
	if iS == 0 {
		s = b
		w = d
		t = B
		x = g
		goto d
	}
	l = y
	n = b
	j = d
	o = g
	goto b
cm:
	if b != 0 {
		goto cy
	}
	s = 0
	w = d
	t = B
	x = g
	goto d
cl:
	iO = Fn11522(m, D, i, b)
	a = m.M
	if iO&255 != 0 {
		s = b
		w = d
		t = B
		x = g
		goto d
	}
	l = y
	n = b
	j = d
	o = g
	goto b
ck:
	iN = Fn11521(m, D, i, b)
	a = m.M
	if iN&255 != 0 {
		s = b
		w = d
		t = B
		x = g
		goto d
	}
	l = y
	n = b
	j = d
	o = g
	goto b
cj:
	if b == 0 {
		l = y
		n = b
		j = d
		o = g
		goto b
	}
	cy = b + -1
	if uint32(i) <= uint32(cy) {
		goto b0
	}
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(D+cy))))
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(iJ)+uint32(_consts[95]))))
	if uint32(i) <= uint32(b) {
		bi = 1
		goto cz
	}
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(D+b))))
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(iL)+uint32(_consts[95]))))
	bi = iM ^ 1
cz:
	if iK&1 == 0 {
		l = bi
		n = b
		j = d
		o = g
		goto b
	}
	if bi&1 != 0 {
		s = b
		w = d
		t = B
		x = g
		goto d
	}
	l = bi
	n = b
	j = d
	o = g
	goto b
ci:
	if b != 0 {
		goto cA
	}
	if i == 0 {
		l = y
		n = b
		j = d
		o = g
		goto b
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	base.MemoryCopy(m, K, int32(19769492), int32(256))
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(K+ez))))
	if iF == 0 {
		l = ez
		n = b
		j = d
		o = g
		goto b
	}
	s = 0
	w = d
	t = B
	x = g
	goto d
ch:
	iE = Fn11520(m, D, i, b)
	a = m.M
	if iE&255 != 0 {
		s = b
		w = d
		t = B
		x = g
		goto d
	}
	l = y
	n = b
	j = d
	o = g
	goto b
cg:
	iD = Fn11519(m, D, i, b)
	a = m.M
	if iD&255 != 0 {
		s = b
		w = d
		t = B
		x = g
		goto d
	}
	l = y
	n = b
	j = d
	o = g
	goto b
cf:
	if b == 0 {
		goto cB
	}
	cw = b + -1
	if uint32(i) <= uint32(cw) {
		goto cC
	}
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(D+cw))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ix)+uint32(_consts[95]))))
	if uint32(i) <= uint32(b) {
		goto cD
	}
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(D+b))))
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(iy)+uint32(_consts[95]))))
	if bf&255 == iz {
		s = b
		w = d
		t = B
		x = g
		goto d
	}
	l = bf
	n = b
	j = d
	o = g
	goto b
ce:
	if b == 0 {
		goto cE
	}
	cv = b + -1
	if uint32(i) <= uint32(cv) {
		goto cF
	}
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(D+cv))))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ir)+uint32(_consts[95]))))
	if uint32(i) <= uint32(b) {
		goto cr
	}
	is = int32(*(*uint8)(unsafe.Add(a, uint32(D+b))))
	it = int32(*(*uint8)(unsafe.Add(a, uint32(is)+uint32(_consts[95]))))
	if be&255 != it {
		s = b
		w = d
		t = B
		x = g
		goto d
	}
	l = be
	n = b
	j = d
	o = g
	goto b
cd:
	if b != i {
		goto cG
	}
	s = i
	w = d
	t = B
	x = g
	goto d
cc:
	if b != 0 {
		goto cH
	}
	s = 0
	w = d
	t = B
	x = g
	goto d
cb:
	if b != i {
		goto cs
	}
	s = i
	w = d
	t = B
	x = g
	goto d
ca:
	if b != 0 {
		goto cu
	}
	s = 0
	w = d
	t = B
	x = g
	goto d
cH:
	aN = b + -1
	if uint32(i) <= uint32(aN) {
		goto cI
	}
	il = int32(*(*uint8)(unsafe.Add(a, uint32(D+aN))))
	switch il + -10 {
	case 0:
		s = b
		w = d
		t = B
		x = g
		goto d
	default:
		l = aN
		n = b
		j = d
		o = g
		goto b
	case 3:
	}
	if uint32(i) <= uint32(b) {
		s = b
		w = d
		t = B
		x = g
		goto d
	}
	in = int32(*(*uint8)(unsafe.Add(a, uint32(D+b))))
	if in != 10 {
		s = b
		w = d
		t = B
		x = g
		goto d
	}
	l = aN
	n = b
	j = d
	o = g
	goto b
cI:
	im = m.G0
	af = im - 32
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = aN
	fm = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(af)+24)) = fm | base.I64_extend_i32_u(af+8)
	*(*int64)(unsafe.Add(a, uint32(af)+16)) = fm | base.I64_extend_i32_u(af+12)
	Fn8594(m, 16778292, af+16, 19769460)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cG:
	if uint32(i) <= uint32(b) {
		goto cJ
	}
	bd = D + b
	io = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	switch io + -10 {
	case 0:
	default:
		l = bd
		n = b
		j = d
		o = g
		goto b
	case 3:
		s = b
		w = d
		t = B
		x = g
		goto d
	}
	if b != 0 {
		goto cK
	}
	s = 0
	w = d
	t = B
	x = g
	goto d
cJ:
	ip = m.G0
	ag = ip - 32
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = b
	fn = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(ag)+24)) = fn | base.I64_extend_i32_u(ag+8)
	*(*int64)(unsafe.Add(a, uint32(ag)+16)) = fn | base.I64_extend_i32_u(ag+12)
	Fn8594(m, 16778292, ag+16, 19769444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cK:
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(bd+-1))))
	if iq != 13 {
		s = b
		w = d
		t = B
		x = g
		goto d
	}
	l = bd
	n = b
	j = d
	o = g
	goto b
cF:
	iw = m.G0
	ah = iw - 32
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = cv
	fo = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(ah)+24)) = fo | base.I64_extend_i32_u(ah+8)
	*(*int64)(unsafe.Add(a, uint32(ah)+16)) = fo | base.I64_extend_i32_u(ah+12)
	Fn8594(m, 16778292, ah+16, 19769476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cE:
	if i == 0 {
		l = y
		n = b
		j = d
		o = g
		goto b
	}
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(iu)+uint32(_consts[95]))))
	if iv == 0 {
		l = y
		n = b
		j = d
		o = g
		goto b
	}
	s = 0
	w = d
	t = B
	x = g
	goto d
cD:
	if bf&1 == 0 {
		s = b
		w = d
		t = B
		x = g
		goto d
	}
	l = bf
	n = b
	j = d
	o = g
	goto b
cC:
	iC = m.G0
	ai = iC - 32
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = cw
	fp = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(ai)+24)) = fp | base.I64_extend_i32_u(ai+8)
	*(*int64)(unsafe.Add(a, uint32(ai)+16)) = fp | base.I64_extend_i32_u(ai+12)
	Fn8594(m, 16778292, ai+16, 19769476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cB:
	bg = 0
	if i == bg {
		s = bg
		w = d
		t = B
		x = g
		goto d
	}
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(iA)+uint32(_consts[95]))))
	if iB == 0 {
		s = bg
		w = d
		t = B
		x = g
		goto d
	}
	l = y
	n = bg
	j = d
	o = g
	goto b
cA:
	bh = b + -1
	if uint32(i) <= uint32(bh) {
		goto b1
	}
	if uint32(i) <= uint32(b) {
		l = bh
		n = b
		j = d
		o = g
		goto b
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(D+bh))))
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(D+b))))
	base.MemoryCopy(m, K, int32(19769492), int32(256))
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+uint32(_consts[95]))))
	if iH != 0 {
		l = cx
		n = b
		j = d
		o = g
		goto b
	}
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(K+iG))))
	if iI&1 != 0 {
		s = b
		w = d
		t = B
		x = g
		goto d
	}
	l = cx
	n = b
	j = d
	o = g
	goto b
cy:
	bj = b + -1
	if uint32(i) <= uint32(bj) {
		goto bZ
	}
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(D+bj))))
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(iP)+uint32(_consts[95]))))
	if iQ == 0 {
		s = b
		w = d
		t = B
		x = g
		goto d
	}
	l = bj
	n = b
	j = d
	o = g
	goto b
i:
	aA = 1
	goto g
cL:
	Fn8624(m, 19774460)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	aO = 0
	if uint32(Q) < 4294967232 {
		aA = aO
		goto g
	}
	bk = i - b
	if 4294967264 <= uint32(Q) {
		goto cM
	}
	cA = 2
cN:
	if uint32(cA) <= uint32(bk) {
		eB = cA
		goto C
	}
	aA = aO
	goto g
C:
	Fn8838(m, G+12, cz, eB)
	a = m.M
	iV = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if iV != 0 {
		aA = aO
		goto g
	}
	iW = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if iW == 0 {
		goto cO
	}
	if 4294967264 <= uint32(Q) {
		goto cP
	}
	cB = 2
cQ:
	if uint32(cB) <= uint32(bk) {
		eD = cB
		goto D
	}
	goto i
cR:
	if 4294967287 < uint32(Q) {
		aA = aO
		goto g
	}
	eA = 4
	if uint32(bk) < uint32(eA) {
		aA = aO
		goto g
	}
	eB = eA
	goto C
cM:
	if 4294967280 <= uint32(Q) {
		goto cR
	}
	cA = 3
	goto cN
D:
	Fn8838(m, G+12, cz, eD)
	a = m.M
	iX = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if iX != 0 {
		goto i
	}
	eE = *(*int32)(unsafe.Add(a, uint32(G)+16))
	iY = *(*int32)(unsafe.Add(a, uint32(G)+20))
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = eE + iY
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = eE
	Fn11528(m, G, G+24)
	a = m.M
	iZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if iZ != 1 {
		goto cL
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	eF = i0
	goto cx
cS:
	if 4294967287 < uint32(Q) {
		goto i
	}
	eC = 4
	if uint32(bk) < uint32(eC) {
		goto i
	}
	eD = eC
	goto D
cP:
	if 4294967280 <= uint32(Q) {
		goto cS
	}
	cB = 3
	goto cQ
cO:
	Fn8624(m, 19774460)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	i4 = m.G0
	aj = i4 - 32
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = bl
	fq = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aj)+24)) = fq | base.I64_extend_i32_u(aj+8)
	*(*int64)(unsafe.Add(a, uint32(aj)+16)) = fq | base.I64_extend_i32_u(aj+12)
	Fn8594(m, 16778292, aj+16, 19769792)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	i7 = m.G0
	ak = i7 - 32
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = b
	fr = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(ak)+24)) = fr | base.I64_extend_i32_u(ak+8)
	*(*int64)(unsafe.Add(a, uint32(ak)+16)) = fr | base.I64_extend_i32_u(ak+12)
	Fn8594(m, 16778292, ak+16, 19769808)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	cI = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if bm == 4 {
		bp = aP
		goto E
	}
	eL = cC + bm
	eM = bm + -8
	cJ = (int32(uint32(eM)>>2) + 1) & 3
	if cJ == 0 {
		eQ = eL
		bn = aP
		goto cT
	}
	eN = 12
	cK = 0
	eO = eL
cU:
	cL = eO + -4
	jh = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = cI + aP*eN + cK
	*(*int32)(unsafe.Add(a, uint32(cM+8))) = b
	*(*int32)(unsafe.Add(a, uint32(cM+4))) = jh
	*(*int32)(unsafe.Add(a, uint32(cM))) = 0
	eP = cK + 12
	if cJ*eN != eP {
		cK = eP
		eO = cL
		goto cU
	}
	eQ = cL
	bn = aP + cJ
cT:
	if uint32(eM) < 12 {
		bp = bn
		goto E
	}
	I = cI + bn*12
	aQ = eQ
	eR = bn
cV:
	ji = *(*int32)(unsafe.Add(a, uint32(aQ+-4)))
	*(*int32)(unsafe.Add(a, uint32(I+8))) = b
	eS = 4
	*(*int32)(unsafe.Add(a, uint32(I+eS))) = ji
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(I))) = bo
	jj = *(*int32)(unsafe.Add(a, uint32(aQ+-8)))
	*(*int32)(unsafe.Add(a, uint32(I+20))) = b
	*(*int32)(unsafe.Add(a, uint32(I+16))) = jj
	*(*int32)(unsafe.Add(a, uint32(I+12))) = bo
	jk = *(*int32)(unsafe.Add(a, uint32(aQ+-12)))
	*(*int32)(unsafe.Add(a, uint32(I+32))) = b
	*(*int32)(unsafe.Add(a, uint32(I+28))) = jk
	*(*int32)(unsafe.Add(a, uint32(I+24))) = bo
	cN = aQ + -16
	jl = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(I+44))) = b
	*(*int32)(unsafe.Add(a, uint32(I+40))) = jl
	*(*int32)(unsafe.Add(a, uint32(I+36))) = bo
	eT = eR + eS
	if cN != cC+4 {
		I = I + 48
		aQ = cN
		eR = eT
		goto cV
	}
	bp = eT
E:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = bp
	s = b
	w = bp
	t = i8
	x = cI
	goto d
cW:
	jg = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aP = jg
	goto B
b9:
	cF = 4
	eJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	jb = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	eK = eJ << 1
	if uint32(cE) < uint32(eK) {
		goto cX
	}
	cG = cE
cY:
	if uint32(cG) < uint32(cF) {
		goto cZ
	}
	cH = cG
c0:
	Fn11529(m, aB+cF, eJ, jb, cH, 4, 12)
	a = m.M
	jc = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	if jc != 1 {
		goto c1
	}
	jd = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	je = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	Fn8633(m, jd, je)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cX:
	cG = eK
	goto cY
cZ:
	cH = cF
	goto c0
c1:
	jf = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = cH
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = jf
	m.G0 = aB + 16
	goto cW
A:
	cS = cR + d*12
	*(*int32)(unsafe.Add(a, uint32(cS)+8)) = jm
	*(*int32)(unsafe.Add(a, uint32(cS)+4)) = cO
	cT = 1
	*(*int32)(unsafe.Add(a, uint32(cS))) = cT
	*(*int32)(unsafe.Add(a, uint32(eV))) = b + cT
	eY = d + cT
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = eY
	s = b
	w = eY
	t = eU
	x = cR
	goto d
c2:
	ju = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cR = ju
	goto A
b6:
	cQ = eX
	goto b7
b8:
	jt = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = cQ
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = jt
	m.G0 = aC + 16
	goto c2
z:
	e1 = d + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cW = e2 + d*12
	*(*int32)(unsafe.Add(a, uint32(cW)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(cW)+4)) = jv
	*(*int32)(unsafe.Add(a, uint32(cW))) = 0
	s = b
	w = e1
	t = jw
	x = e2
	goto d
b3:
	cV = e0
	goto b4
b5:
	jD = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = cV
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = jD
	m.G0 = aD + 16
	goto z
}
func Fn11538(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var hb, c, j, hc, b, hd, di, bO, dj, he, hf, dk, v, a7, w, bP int32
	var aM, dl, aN, hg, a8, N, dm, a9, hh, d, dn, ba, hi, do, dp, x int32
	var P, bQ, dq, bR, ax, bS, bb, bT, bU, bV, bW, dr, ds, bX, bY, dt int32
	var an, du, bc, hj, dv, bZ, dw, C, b0, dx, dy, aO, ao, hk, hl, hm int32
	var Q, dz, hn, R, dA, b1, b2, ho, k, hp, S, hq, T, dB, hr, U int32
	var hs, bd, be, ht, e, V, hu, dC, dD, aP, dE, aQ, aR, b3, dF, b4 int32
	var dG, dH, dI, dJ, b5, dK, aS, ap, dL, b6, dM, hv, dN, hw, hx, hy int32
	var dO, dP, b7, hz, hA, hB, hC, F, hD, b8, dQ, bf, dR, dS, hE, aq int32
	var b9, dT, dU, hF, dV, dW, ca, cb, hG, hH, hI, hJ, hK, cc, hL, dX int32
	var dY, dZ, bg, hM, d0, d1, ay, aT, bh, hN, hO, hP, hQ, hR, bi, bj int32
	var hS, f, hT, W, d2, cd, ce, hU, l, ar, d3, d4, az, aU, bk, hV int32
	var d5, hW, hX, hY, hZ, h0, X, d6, cf, cg, h1, n, bl, h2, d7, aA int32
	var aV, ch, h3, d8, h4, h5, h6, Y, d9, ci, cj, h7, o, aB, ck, cl int32
	var ea, eb, ec, cm, ed, Z, ee, ef, bm, h8, O, h9, aW, eg, cn, eh int32
	var ia, bn, ei, ej, ib, as, co, ek, el, ic, em, en, cp, cq, id, ie int32
	var ig, ih, ii, ij, aC, aX, eo, D, cr, ik, il, bo, ep, im, at, cs int32
	var eq, er, in, es, et, ct, cu, io, ip, iq, ir, is, it, bp, cv, y int32
	var aD, eu, cw, cx, iu, p, bq, iv, g, iw, ix, iy, iz, ev, aE, iA int32
	var iB, iC, aa, ew, cy, cz, iD, q, iE, iF, aY, cA, iG, iH, ex, aF int32
	var iI, iJ, iK, ab, ey, cB, cC, iL, r, ez, iM, eA, eB, aG, iN, cD int32
	var cE, iO, iP, ac, eC, cF, cG, iQ, s, eD, iR, ad, eE, iS, ae, iT int32
	var af, B, iU, br, eF, eG, iV, au, cH, eH, eI, iW, eJ, eK, cI, cJ int32
	var iX, iY, iZ, i0, i1, cK, eL, z, aH, eM, cL, cM, i2, t, bs, i3 int32
	var h, cN, eN, i4, bt, i5, i6, eO, i7, i8, i9, bu, eP, ja, eQ, jb int32
	var jc, eR, jd, ag, eS, je, ah, bv, bw, jf, i, G, jg, cO, jh, eT int32
	var eU, eV, cP, E, eW, ji, jj, jk, jl, eX, jm, jn, jo, jp, jq, eY int32
	var jr, eZ, cQ, js, cR, e0, e1, jt, ju, jv, e2, e3, bx, jw, e4, e5 int32
	var jx, ai, e6, jy, aZ, e7, e8, cS, cT, jz, u, jA, aj, e9, fa, fb int32
	var fc, jB, jC, fd, A, fe, ff, jD, jE, jF, jG, cU, jH, jI, jJ, jK int32
	var jL, jM, jN, jO, jP, jQ, jR, fg, jS, jT, cV, cW, jU, ak, jV, cX int32
	var fh, jW, by, jX, jY, jZ, j0, j1, fi, j2, cY, cZ, c0, fj, c1, j3 int32
	var H, bz, fk, fl, fm, fn, j4, j5, a0, fo, j6, fp, a1, j7, bA, fq int32
	var j8, av, c2, fr, c3, fs, j9, ft, c4, c5, ka, kb, kc, kd, ke, a2 int32
	var fu, fv, c6, fw, fx, bB, fy, fz, fA, fB, fC, a3, kf, bC, c7, fD int32
	var aI, a4, fE, a5, kg, kh, I, c8, bD, fF, ki, fG, fH, kj, fI, c9 int32
	var kk, kl, J, km, K, fJ, kn, al, ko, fK, da, kp, bE, kq, aw, db int32
	var fL, kr, fM, dc, ks, kt, ku, kv, kw, fN, fO, kx, ky, fP, fQ, aJ int32
	var kz, dd, kA, aK, fR, fS, kB, aL, a6, kC, L, de, bF, fT, kD, fU int32
	var fV, kE, fW, df, kF, fX, fY, fZ, f0, kG, am int32
	var kH, bG, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, bH, gc, gd int64
	var kI, kJ, kK, kL, bI, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp int64
	var gq, gr, gs, gt, gu, gv, bJ, gw, gx, gy, gz, gA, gB, gC, gD, gE int64
	var gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, bK, gQ, gR, gS, gT int64
	var bL, gU, gV, bM, gW, gX, gY, gZ, g0, g1, kM, g2, g3, g4, kN, kO int64
	var kP, kQ, g5, bN, g6, dg, dh, g7, g8, g9, ha int64
	hb = m.G0
	c = hb - 80
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	hc = *(*int32)(unsafe.Add(a, uint32(j)+644))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hd = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	kH = *(*int64)(unsafe.Add(a, uint32(b)+164))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = kH
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = hd
	di = l2 & 134217727
	bO = int32(uint32(di) >> (uint(hc) % 32))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if uint32(dj) <= uint32(bO) {
		goto V
	}
	he = int32(*(*uint8)(unsafe.Add(a, uint32(j)+88)))
	hf = *(*int32)(unsafe.Add(a, uint32(b)+144))
	dk = hf + bO<<3
	v = *(*int32)(unsafe.Add(a, uint32(dk+4)))
	a7 = *(*int32)(unsafe.Add(a, uint32(dk)))
	w = *(*int32)(unsafe.Add(a, uint32(j)+640))
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bP
	if v == bP {
		goto W
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(w)+356)))
	dl = 9
	aN = a7 + 8
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if hg&2 == 0 {
		N = dl
		goto r
	}
	if uint32(v) <= 12 {
		goto X
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+17))
	if a8 == 0 {
		N = dl
		goto r
	}
	if 1073741823 < uint32(a8) {
		goto Y
	}
	if 1073741820 < uint32(a8) {
		goto Z
	}
	N = a8<<2 + 13
r:
	if uint32(v) < uint32(N) {
		goto aa
	}
	dm = v - N
	if dm != 0 {
		goto ab
	}
	C = 0
ac:
	b0 = b + 76
	dx = b + 152
	dy = *(*int32)(unsafe.Add(a, uint32(a7)+13))
	if dy == 0 {
		F = C
		goto s
	}
	aO = int32(uint32(l3) >> 8)
	ao = *(*int32)(unsafe.Add(a, uint32(a7)+9))
	if l3&1 == 0 {
		goto ad
	}
	V = ao | 42
c:
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(w)+352)))
	if hu != aO&255 {
		goto ae
	}
	dC = V | 8
af:
	dD = l3 & 1
	if dD != 0 {
		goto ag
	}
	aP = dC
ah:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if dE&8 == 0 {
		aQ = aP
		goto i
	}
	if aM&1 == 0 {
		goto ai
	}
	if l3&1 != 0 {
		goto j
	}
	if aO&255 == 13 {
		aQ = aP
		goto i
	}
j:
	aQ = aP | 16
i:
	aR = dE & 4
	if dD != 0 {
		goto aj
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aO&255)+uint32(_consts[95]))))
	if base.B2i32(aR != 0)^b3 != 0 {
		goto ak
	}
	dF = 640
al:
	b4 = dF | aQ
	if b3 != 0 {
		goto am
	}
	dG = b4 | 163840
	if aR != 0 {
		dJ = dG
		goto t
	}
	b5 = dG
an:
	if b3 != 0 {
		goto ao
	}
	dK = b5
ap:
	aS = dK
k:
	if dy&(ao^-1)&aS == 0 {
		F = C
		goto s
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(ap) < uint32(C) {
		goto aq
	}
	dL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if C != 0 {
		goto ar
	}
	dO = dL
	dP = ap
	b7 = 0
as:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b7
	hz = *(*int32)(unsafe.Add(a, uint32(b)+76))
	hA = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hA
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hz
	kI = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dO
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+88))
	kK = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kK
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = kJ
	hB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	hC = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hC
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = hB
	F = b7
s:
	hD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if 8 < uint32(hD-b8) {
		cc = b8
		goto u
	}
	dQ = 16
	bf = c + dQ
	dR = 9
	dS = 1
	hE = m.G0
	aq = hE - dQ
	m.G0 = aq
	b9 = dR + b8
	if uint32(dR) <= uint32(b9) {
		goto at
	}
	dT = 0
	Fn8633(m, dT, dT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if ar&48 == 0 {
		bl = ar
		goto l
	}
	d3 = l3 & 65281
	if aM&1 != 0 {
		goto au
	}
	if d3 == 2560 {
		goto v
	}
	bl = ar
l:
	if bl&262080 == 0 {
		goto w
	}
	if l3&1 != 0 {
		goto av
	}
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l3)>>8)&255)+uint32(_consts[95]))))
	if h2 != 0 {
		goto w
	}
av:
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if d7 == 0 {
		goto aw
	}
	aA = d7 + -1
	if uint32(aA) <= 3 {
		goto ax
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ch = *(*int32)(unsafe.Add(a, uint32(aV)+1))
	*(*uint8)(unsafe.Add(a, uint32(aV)+1)) = uint8(ch)
	h3 = int32(uint32(ch) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(aV)+4)) = uint8(h3)
	d8 = ch | 81920
	h4 = int32(uint32(d8) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(aV)+3)) = uint8(h4)
	h5 = int32(uint32(d8) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aV)+2)) = uint8(h5)
w:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(aB) < uint32(F) {
		goto ay
	}
	if F == 0 {
		goto b
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	ea = *(*int32)(unsafe.Add(a, uint32(w)+336))
	if uint32(ea) <= uint32(cl) {
		fZ = cl
		f0 = ea
		goto x
	}
	eb = 2
	ec = ck + F<<(uint(eb)%32)
	cm = l3 & 1
	ed = 255
	Z = int32(uint32(l3)>>8) & ed
	ee = ck
	ef = cl
az:
	bm = ee + 4
	h8 = *(*int32)(unsafe.Add(a, uint32(w)+332))
	O = h8 + ef*20
	h9 = *(*int32)(unsafe.Add(a, uint32(O)))
	switch h9 {
	default:
	case 1:
		goto aA
	case 2:
		goto aB
	case 3, 4, 5, 6, 7:
		goto a
	case 8:
		goto aC
	}
	if cm != 0 {
		goto a
	}
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(O)+8)))
	if uint32(Z) < uint32(iy) {
		goto a
	}
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(O)+9)))
	if uint32(iz) < uint32(Z) {
		goto a
	}
	ev = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ev == 0 {
		goto aD
	}
	aE = ev + -1
	if uint32(aE) <= 3 {
		goto aE
	}
	iA = *(*int32)(unsafe.Add(a, uint32(O)+4))
	iB = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cD = iA
	cE = iB
y:
	iO = *(*int32)(unsafe.Add(a, uint32(cE)+1))
	Fn11545(m, w, cD, iO, dx, b0)
	a = m.M
a:
	if bm == ec {
		goto m
	}
aF:
	cN = *(*int32)(unsafe.Add(a, uint32(bm)))
	eN = *(*int32)(unsafe.Add(a, uint32(w)+336))
	if uint32(eN) <= uint32(cN) {
		fZ = cN
		f0 = eN
		goto x
	}
	ee = bm
	ef = cN
	goto az
aG:
	d2 = 0
	cd = 4
	ce = 19771452
	hU = m.G0
	l = hU - 32
	m.G0 = l
	if uint32(ay) < uint32(d2) {
		goto aH
	}
	if uint32(ay) < uint32(cd) {
		goto aI
	}
	gh = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = cd
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ay
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = gh | base.I64_extend_i32_u(l+12)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = gh | base.I64_extend_i32_u(l+8)
	Fn8594(m, 16778798, l+16, ce)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	hT = m.G0
	W = hT - 32
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = 0
	gg = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(W)+24)) = gg | base.I64_extend_i32_u(W+12)
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = gg | base.I64_extend_i32_u(W+8)
	Fn8594(m, 16778741, W+16, 19772480)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	bi = 0
	bj = 19772956
	hS = m.G0
	f = hS - 32
	m.G0 = f
	if uint32(ap) < uint32(bi) {
		goto aK
	}
	if uint32(ap) < uint32(C) {
		goto aL
	}
	bI = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(bi) <= uint32(C) {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = C
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bI | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bI | base.I64_extend_i32_u(f+8)
	Fn8594(m, 16778123, f+16, bj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	V = ao | 32
	goto c
A:
	V = ao | 32
	goto c
aN:
	bd = ax + 1
	be = 19767016
	ht = m.G0
	e = ht - 32
	m.G0 = e
	if uint32(x) < uint32(bd) {
		goto aO
	}
	if uint32(x) < uint32(x) {
		goto aP
	}
	bH = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(bd) <= uint32(x) {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bH | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bH | base.I64_extend_i32_u(e+8)
	Fn8594(m, 16778123, e+16, be)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ba
	ga = 32
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = base.I64_extend_i32_u(int32(4957))<<(uint(ga)%64) | base.I64_extend_i32_u(c+48)
	gb = base.I64_extend_i32_u(int32(4637)) << (uint(ga) % 64)
	dB = 32
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = gb | base.I64_extend_i32_u(c+dB)
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = gb | base.I64_extend_i32_u(c+52)
	hr = m.G0
	U = hr - dB
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = c + 56
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = 16778853
	hs = 1
	*(*uint16)(unsafe.Add(a, uint32(U)+28)) = uint16(hs)
	*(*int32)(unsafe.Add(a, uint32(U)+24)) = 19772972
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = U + 12
	Fn11145(m, U+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	hq = m.G0
	T = hq - 32
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = bc
	f9 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(T)+24)) = f9 | base.I64_extend_i32_u(T+8)
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = f9 | base.I64_extend_i32_u(T+12)
	Fn8594(m, 16778292, T+16, 19773036)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	hp = m.G0
	S = hp - 32
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = do
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = an
	f8 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(S)+24)) = f8 | base.I64_extend_i32_u(S+8)
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = f8 | base.I64_extend_i32_u(S+12)
	Fn8594(m, 16778292, S+16, 19773020)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Fn8672(m, 19631636, 43, 19772432)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Fn8672(m, 19631636, 43, 19772448)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	dA = 9
	b1 = 13
	b2 = 19772464
	ho = m.G0
	k = ho - 32
	m.G0 = k
	if uint32(v) < uint32(dA) {
		goto aU
	}
	if uint32(v) < uint32(b1) {
		goto aV
	}
	f5 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b1
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = v
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = f5 | base.I64_extend_i32_u(k+12)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = f5 | base.I64_extend_i32_u(k+8)
	Fn8594(m, 16778798, k+16, b2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	dz = 0
	hn = m.G0
	R = hn - 32
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = dz
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = dz
	f4 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = f4 | base.I64_extend_i32_u(R+8)
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = f4 | base.I64_extend_i32_u(R+12)
	Fn8594(m, 16778292, R+16, 19767048)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	hm = m.G0
	Q = hm - 32
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = dj
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = bO
	f3 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = f3 | base.I64_extend_i32_u(Q+8)
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = f3 | base.I64_extend_i32_u(Q+12)
	Fn8594(m, 16778292, Q+16, 19771292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hi = *(*int32)(unsafe.Add(a, uint32(b)+64))
	do = *(*int32)(unsafe.Add(a, uint32(b)+68))
	dp = 0
	x = dm
	P = dp
	bQ = aN + N
	dq = dp
aW:
	bR = 0
	bS = bR
	bT = bR
	bV = bR
	ax = bS
	bb = bT
	bU = bV
aX:
	bW = int32(*(*int8)(unsafe.Add(a, uint32(bQ+ax))))
	if -1 < bW {
		goto aY
	}
	dr = ax + 1
	if x != dr {
		bS = dr
		bT = bb + 7
		bV = int32(int64(bW&127<<(uint(bb)%32)) | int64(bU))
		ax = bS
		bb = bT
		bU = bV
		goto aX
	}
	ds = 0
	bX = ds
	bY = ds
aZ:
	dt = 1
	an = int32(uint32(bX)>>(uint(dt)%32)) ^ (0 - bX&dt) + dq
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = an
	if uint32(do) <= uint32(an) {
		goto aT
	}
	du = hi + an<<2
	bc = *(*int32)(unsafe.Add(a, uint32(du)))
	if uint32(P) <= uint32(bc) {
		goto a0
	}
	if uint32(ba) <= uint32(bc) {
		goto aS
	}
	hj = *(*int32)(unsafe.Add(a, uint32(dn+bc<<2)))
	if hj == an {
		bZ = P
		goto a1
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = P
	if uint32(ba) <= uint32(P) {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(dn+P<<2))) = an
	dv = P + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dv
	*(*int32)(unsafe.Add(a, uint32(du))) = P
	bZ = dv
a1:
	dw = x - bY
	if dw != 0 {
		x = dw
		P = bZ
		bQ = bQ + bY
		dq = an
		goto aW
	}
	C = bZ
	goto ac
aa:
	a9 = 19767032
	hh = m.G0
	d = hh - 32
	m.G0 = d
	if uint32(v) < uint32(N) {
		goto a2
	}
	if uint32(v) < uint32(v) {
		goto a3
	}
	bG = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(N) <= uint32(v) {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bG | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bG | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778123, d+16, a9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bG | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bG | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778798, d+16, a9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	f2 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = f2 | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = f2 | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778798, d+16, a9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	f1 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = f1 | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = f1 | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778741, d+16, a9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	if uint32(x) <= uint32(ax) {
		goto aN
	}
	bX = int32(int64(bW<<(uint(bb)%32)) | int64(bU))
	bY = ax + 1
	goto aZ
ad:
	switch aO&255 + -10 {
	case 0:
	default:
		V = ao
		goto c
	case 3:
		goto a5
	}
	if aM&1 != 0 {
		goto A
	}
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if hl&8 == 0 {
		goto A
	}
	V = ao
	goto c
a5:
	if aM&1 == 0 {
		goto z
	}
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if hk&8 == 0 {
		goto z
	}
	V = ao
	goto c
aV:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b1
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = v
	f7 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = f7 | base.I64_extend_i32_u(k+12)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = f7 | base.I64_extend_i32_u(k+8)
	Fn8594(m, 16778798, k+16, b2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = dA
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = v
	f6 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = f6 | base.I64_extend_i32_u(k+12)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = f6 | base.I64_extend_i32_u(k+8)
	Fn8594(m, 16778741, k+16, b2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bH | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bH | base.I64_extend_i32_u(e+8)
	Fn8594(m, 16778798, e+16, be)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	gd = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = gd | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = gd | base.I64_extend_i32_u(e+8)
	Fn8594(m, 16778798, e+16, be)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	gc = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = gc | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = gc | base.I64_extend_i32_u(e+8)
	Fn8594(m, 16778741, e+16, be)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	dC = V
	goto af
ag:
	aP = V
	goto ah
ai:
	if l3&1 != 0 {
		goto j
	}
	if aO&255 == 10 {
		aQ = aP
		goto i
	}
	goto j
am:
	if aR != 0 {
		aS = b4
		goto k
	}
	b5 = b4
	goto an
t:
	aS = dJ | 10240
	goto k
aj:
	if aR != 0 {
		goto a6
	}
	dH = 164480
a7:
	dI = aQ | dH
	if aR == 0 {
		aS = dI
		goto k
	}
	dJ = dI
	goto t
ak:
	dF = 320
	goto al
a6:
	dH = 164160
	goto a7
ao:
	dK = b5 | 5120
	goto ap
ar:
	b6 = dL
	dM = C << 2
a8:
	hv = *(*int32)(unsafe.Add(a, uint32(b6)))
	Fn11545(m, w, hv, aS, dx, b0)
	a = m.M
	dN = dM + -4
	if dN != 0 {
		b6 = b6 + 4
		dM = dN
		goto a8
	}
	hw = *(*int32)(unsafe.Add(a, uint32(b)+100))
	hx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hy = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dO = hy
	dP = hx
	b7 = hw
	goto as
u:
	hL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dX = hL + cc
	*(*int64)(unsafe.Add(a, uint32(dX))) = 0
	dY = 0
	*(*uint8)(unsafe.Add(a, uint32(dX)+8)) = uint8(dY)
	kL = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = kL
	dZ = cc + 9
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dZ
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dZ
	bg = *(*int32)(unsafe.Add(a, uint32(w)+312))
	if bg&60 == dY {
		ar = bg
		goto e
	}
	if l3&1 != 0 {
		ar = bg
		goto e
	}
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(w)+352)))
	d0 = 255
	if hM&d0 != int32(uint32(l3)>>8)&d0 {
		ar = bg
		goto e
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if d1 == 0 {
		goto aJ
	}
	ay = d1 + -1
	if uint32(ay) <= 3 {
		goto aG
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bh = *(*int32)(unsafe.Add(a, uint32(aT)+1))
	hN = int32(uint32(bh) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(aT)+4)) = uint8(hN)
	hO = int32(uint32(bh) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(aT)+3)) = uint8(hO)
	hP = int32(uint32(bh) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aT)+2)) = uint8(hP)
	hQ = bh | 4
	*(*uint8)(unsafe.Add(a, uint32(aT)+1)) = uint8(hQ)
	hR = *(*int32)(unsafe.Add(a, uint32(w)+312))
	ar = hR
	goto e
a9:
	hK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cc = hK
	goto u
at:
	dU = *(*int32)(unsafe.Add(a, uint32(bf)))
	hF = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	dV = 8
	dW = dU << 1
	if uint32(b9) < uint32(dW) {
		goto ba
	}
	ca = b9
bb:
	if uint32(ca) < uint32(dV) {
		goto bc
	}
	cb = ca
bd:
	Fn11529(m, aq+4, dU, hF, cb, dS, dS)
	a = m.M
	hG = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if hG != 1 {
		goto be
	}
	hH = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	hI = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	Fn8633(m, hH, hI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	ca = dW
	goto bb
bc:
	cb = dV
	goto bd
be:
	hJ = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	*(*int32)(unsafe.Add(a, uint32(bf))) = cb
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = hJ
	m.G0 = aq + 16
	goto a9
aM:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ap
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bI | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bI | base.I64_extend_i32_u(f+8)
	Fn8594(m, 16778798, f+16, bj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ap
	gf = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = gf | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = gf | base.I64_extend_i32_u(f+8)
	Fn8594(m, 16778798, f+16, bj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ap
	ge = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ge | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ge | base.I64_extend_i32_u(f+8)
	Fn8594(m, 16778741, f+16, bj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = cd
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ay
	gj = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = gj | base.I64_extend_i32_u(l+12)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = gj | base.I64_extend_i32_u(l+8)
	Fn8594(m, 16778798, l+16, ce)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d2
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ay
	gi = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = gi | base.I64_extend_i32_u(l+12)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = gi | base.I64_extend_i32_u(l+8)
	Fn8594(m, 16778741, l+16, ce)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if d4 == 0 {
		goto bf
	}
	az = d4 + -1
	if uint32(az) <= 3 {
		goto bg
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bk = *(*int32)(unsafe.Add(a, uint32(aU)+1))
	hV = int32(uint32(bk) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(aU)+4)) = uint8(hV)
	d5 = 16
	hW = int32(uint32(bk) >> (uint(d5) % 32))
	*(*uint8)(unsafe.Add(a, uint32(aU)+3)) = uint8(hW)
	hX = int32(uint32(bk) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aU)+2)) = uint8(hX)
	hY = bk | d5
	*(*uint8)(unsafe.Add(a, uint32(aU)+1)) = uint8(hY)
	hZ = *(*int32)(unsafe.Add(a, uint32(w)+312))
	bl = hZ
	goto l
au:
	if d3 != 3328 {
		bl = ar
		goto l
	}
	goto v
bg:
	d6 = 0
	cf = 4
	cg = 19771452
	h1 = m.G0
	n = h1 - 32
	m.G0 = n
	if uint32(az) < uint32(d6) {
		goto bh
	}
	if uint32(az) < uint32(cf) {
		goto bi
	}
	gl = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = cf
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = az
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = gl | base.I64_extend_i32_u(n+12)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = gl | base.I64_extend_i32_u(n+8)
	Fn8594(m, 16778798, n+16, cg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	h0 = m.G0
	X = h0 - 32
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = 0
	gk = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(X)+24)) = gk | base.I64_extend_i32_u(X+12)
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = gk | base.I64_extend_i32_u(X+8)
	Fn8594(m, 16778741, X+16, 19772480)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = cf
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = az
	gn = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = gn | base.I64_extend_i32_u(n+12)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = gn | base.I64_extend_i32_u(n+8)
	Fn8594(m, 16778798, n+16, cg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = d6
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = az
	gm = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = gm | base.I64_extend_i32_u(n+12)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = gm | base.I64_extend_i32_u(n+8)
	Fn8594(m, 16778741, n+16, cg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	d9 = 0
	ci = 4
	cj = 19771452
	h7 = m.G0
	o = h7 - 32
	m.G0 = o
	if uint32(aA) < uint32(d9) {
		goto bj
	}
	if uint32(aA) < uint32(ci) {
		goto bk
	}
	gq = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ci
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aA
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = gq | base.I64_extend_i32_u(o+12)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = gq | base.I64_extend_i32_u(o+8)
	Fn8594(m, 16778798, o+16, cj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	h6 = m.G0
	Y = h6 - 32
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = 0
	gp = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(Y)+24)) = gp | base.I64_extend_i32_u(Y+12)
	*(*int64)(unsafe.Add(a, uint32(Y)+16)) = gp | base.I64_extend_i32_u(Y+8)
	Fn8594(m, 16778741, Y+16, 19772480)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ci
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aA
	gs = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = gs | base.I64_extend_i32_u(o+12)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = gs | base.I64_extend_i32_u(o+8)
	Fn8594(m, 16778798, o+16, cj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = d9
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aA
	gr = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = gr | base.I64_extend_i32_u(o+12)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = gr | base.I64_extend_i32_u(o+8)
	Fn8594(m, 16778741, o+16, cj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	kG = m.G0
	am = kG - 32
	m.G0 = am
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = f0
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = fZ
	ha = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(am)+24)) = ha | base.I64_extend_i32_u(am+8)
	*(*int64)(unsafe.Add(a, uint32(am)+16)) = ha | base.I64_extend_i32_u(am+12)
	Fn8594(m, 16778292, am+16, 19768852)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	G = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if G == 0 {
		goto bl
	}
	jg = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cO = *(*int32)(unsafe.Add(a, uint32(c)+36))
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	if jh&2 == 0 {
		goto bm
	}
	eT = G + -13
	eU = eT & 3
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = eU
	if eU != 0 {
		goto bn
	}
	if uint32(G) <= 12 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(cO)+9)) = int32(uint32(eT) >> 2)
bm:
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = eV
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cO
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = jg
	Fn11546(m, w, b0, c+56)
	a = m.M
	bM = *(*int64)(unsafe.Add(a, uint32(c)+56))
	cP = *(*int32)(unsafe.Add(a, uint32(b)+148))
	E = *(*int32)(unsafe.Add(a, uint32(c)+64))
	eW = E + 20
	ji = *(*int32)(unsafe.Add(a, uint32(b)+12))
	jj = *(*int32)(unsafe.Add(a, uint32(b)+164))
	jk = *(*int32)(unsafe.Add(a, uint32(b)+104))
	jl = *(*int32)(unsafe.Add(a, uint32(b)+136))
	eX = *(*int32)(unsafe.Add(a, uint32(b)+124))
	jm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jn = *(*int32)(unsafe.Add(a, uint32(b)+68))
	jo = *(*int32)(unsafe.Add(a, uint32(b)+84))
	jp = *(*int32)(unsafe.Add(a, uint32(b)+96))
	jq = *(*int32)(unsafe.Add(a, uint32(b)+152))
	eY = *(*int32)(unsafe.Add(a, uint32(j)+644))
	jr = *(*int32)(unsafe.Add(a, uint32(j)+648))
	eZ = base.B2i32(uint32(jr) < uint32(int32(int64(cP<<3+eW+ji*12+jj+jk+(jl+eX+jm+jn+jo+jp+jq)<<2)+int64(int32(4)<<(uint(eY)%32))))) | base.B2i32(134217726 < uint32(eX))
	if eZ == eV {
		goto bp
	}
	cQ = int32(uint32(di) >> (uint(eY&31) % 32))
	if uint32(cP) <= uint32(cQ) {
		goto bq
	}
	js = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cR = js + cQ<<3
	e0 = *(*int32)(unsafe.Add(a, uint32(cR)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e1 + 1
	if e1 < 0 {
		goto B
	}
	jt = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	ju = *(*int32)(unsafe.Add(a, uint32(cR)))
	jv = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if jv != 1 {
		goto d
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e3 + -1
	if e3 != 1 {
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jw = *(*int32)(unsafe.Add(a, uint32(b+44)))
	if bx == -1 {
		goto d
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = e4 + -1
	if e4 != 1 {
		goto d
	}
	if uint32(jw+11) < 4 {
		goto d
	}
	Fn12725(m, bx)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jt
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ju
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 1
bp:
	e9 = base.I32_wrap_i64(int64(uint64(bM) >> 32))
	fa = Fn11547(m, b, e9, E)
	a = m.M
	if fa == 0 {
		goto br
	}
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fc
	jB = *(*int32)(unsafe.Add(a, uint32(b)+168))
	jC = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = bM
	if jC == fc {
		aJ = fb
		goto C
	}
	fP = jB
	fQ = fb
bs:
	Fn12726(m, fP)
	a = m.M
	aJ = fQ
C:
	if eZ == 0 {
		a6 = l2
		goto f
	}
	kz = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	dd = *(*int32)(unsafe.Add(a, uint32(b)+36))
	switch kz {
	default:
	case 1:
		goto bt
	case 2:
		a6 = dd
		goto f
	}
	kB = m.G0
	aL = kB - 16
	m.G0 = aL
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(aL))) = 19771012
	*(*int64)(unsafe.Add(a, uint32(aL)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(aL)
	Fn8594(m, 16780778, aL+8, 19771052)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	bv = 0
	bw = 19772956
	jf = m.G0
	i = jf - 32
	m.G0 = i
	if uint32(aB) < uint32(bv) {
		goto bu
	}
	if uint32(aB) < uint32(F) {
		goto bv
	}
	bL = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(bv) <= uint32(F) {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = F
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bL | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bL | base.I64_extend_i32_u(i+8)
	Fn8594(m, 16778123, i+16, bw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if i4 == 0 {
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(w)+312))
	if bt&262080 == 0 {
		bu = bt
		goto n
	}
	if l3&1 != 0 {
		bu = bt
		goto n
	}
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[95]))))
	if i5 != 1 {
		bu = bt
		goto n
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if i6 == 0 {
		goto bx
	}
	eO = *(*int32)(unsafe.Add(a, uint32(c)+36))
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(eO))))
	i8 = i7 | 4
	*(*uint8)(unsafe.Add(a, uint32(eO))) = uint8(i8)
	i9 = *(*int32)(unsafe.Add(a, uint32(w)+312))
	bu = i9
n:
	if bu&48 == 0 {
		goto b
	}
	eP = l3 & 65281
	if aM&1 != 0 {
		goto by
	}
	if eP == 3328 {
		goto D
	}
	goto b
E:
	if he&ed != 0 {
		goto m
	}
	if bm == ec {
		goto m
	}
	goto aF
o:
	iU = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if 3 < uint32(iU-B) {
		cK = B
		goto F
	}
	br = c + 32
	eF = 4
	eG = 1
	iV = m.G0
	au = iV - 16
	m.G0 = au
	cH = eF + B
	if uint32(eF) <= uint32(cH) {
		goto bz
	}
	eH = 0
	Fn8633(m, eH, eH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	*(*int32)(unsafe.Add(a, uint32(cv+D))) = 0
	B = y
	goto o
bB:
	iT = m.G0
	af = iT - 32
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = ez
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = Z
	gM = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(af)+24)) = gM | base.I64_extend_i32_u(af+8)
	*(*int64)(unsafe.Add(a, uint32(af)+16)) = gM | base.I64_extend_i32_u(af+12)
	Fn8594(m, 16778292, af+16, 19772108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	eE = 0
	iS = m.G0
	ae = iS - 32
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = eE
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = eE
	gL = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(ae)+24)) = gL | base.I64_extend_i32_u(ae+8)
	*(*int64)(unsafe.Add(a, uint32(ae)+16)) = gL | base.I64_extend_i32_u(ae+12)
	Fn8594(m, 16778292, ae+16, 19772892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	eD = 0
	iR = m.G0
	ad = iR - 32
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = eD
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = eD
	gK = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(ad)+24)) = gK | base.I64_extend_i32_u(ad+8)
	*(*int64)(unsafe.Add(a, uint32(ad)+16)) = gK | base.I64_extend_i32_u(ad+12)
	Fn8594(m, 16778292, ad+16, 19767048)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	eC = 0
	cF = 4
	cG = 19771452
	iQ = m.G0
	s = iQ - 32
	m.G0 = s
	if uint32(aG) < uint32(eC) {
		goto bF
	}
	if uint32(aG) < uint32(cF) {
		goto bG
	}
	gH = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = cF
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aG
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = gH | base.I64_extend_i32_u(s+12)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = gH | base.I64_extend_i32_u(s+8)
	Fn8594(m, 16778798, s+16, cG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	iP = m.G0
	ac = iP - 32
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = 0
	gG = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(ac)+24)) = gG | base.I64_extend_i32_u(ac+12)
	*(*int64)(unsafe.Add(a, uint32(ac)+16)) = gG | base.I64_extend_i32_u(ac+8)
	Fn8594(m, 16778741, ac+16, 19771468)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	if cm != 0 {
		goto a
	}
	ez = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if uint32(ez) <= uint32(Z) {
		goto bB
	}
	iM = *(*int32)(unsafe.Add(a, uint32(O)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(iM+Z<<(uint(eb)%32))))
	if eA == 0 {
		goto a
	}
	eB = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if eB == 0 {
		goto bH
	}
	aG = eB + -1
	if uint32(aG) <= 3 {
		goto bE
	}
	iN = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cD = eA
	cE = iN
	goto y
aA:
	if cm != 0 {
		goto a
	}
	iE = *(*int32)(unsafe.Add(a, uint32(O)+4))
	iF = *(*int32)(unsafe.Add(a, uint32(O+8)))
	aY = iE + 5
	cA = iF << 3
bI:
	if cA == 0 {
		goto a
	}
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(aY+-1))))
	if uint32(Z) < uint32(iG) {
		goto a
	}
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if uint32(iH) < uint32(Z) {
		aY = aY + 8
		cA = cA + -8
		goto bI
	}
	ex = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ex == 0 {
		goto bJ
	}
	aF = ex + -1
	if uint32(aF) <= 3 {
		goto bK
	}
	iI = *(*int32)(unsafe.Add(a, uint32(aY+-5)))
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cD = iI
	cE = iJ
	goto y
aC:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if aW == 0 {
		goto bD
	}
	eg = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+36))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	if eh&2 != 0 {
		B = aW
		goto o
	}
	if eg == 0 {
		goto bL
	}
	ia = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if uint32(ia-aW) <= 3 {
		goto bM
	}
	aC = cn
	aX = aW
bN:
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(aC+aX))) = eo
	D = aX + 4
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = D
	if D == eo {
		goto bC
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	ik = cr | 2
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(ik)
	if cr&1 == 0 {
		goto bO
	}
	il = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if 3 < uint32(il-D) {
		bp = D
		cv = aC
		goto G
	}
	bo = c + 32
	ep = 1
	im = m.G0
	at = im - 16
	m.G0 = at
	cs = aX + 8
	if 4 <= uint32(cs) {
		goto bP
	}
	eq = 0
	Fn8633(m, eq, eq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	ix = eh | 1
	*(*uint8)(unsafe.Add(a, uint32(cn))) = uint8(ix)
	goto E
bM:
	bn = c + 32
	ei = 4
	ej = 1
	ib = m.G0
	as = ib - 16
	m.G0 = as
	co = ei + aW
	if uint32(ei) <= uint32(co) {
		goto bQ
	}
	ek = 0
	Fn8633(m, ek, ek)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	ii = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ij = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aC = ii
	aX = ij
	goto bN
bQ:
	el = *(*int32)(unsafe.Add(a, uint32(bn)))
	ic = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	em = 8
	en = el << 1
	if uint32(co) < uint32(en) {
		goto bS
	}
	cp = co
bT:
	if uint32(cp) < uint32(em) {
		goto bU
	}
	cq = cp
bV:
	Fn11529(m, as+4, el, ic, cq, ej, ej)
	a = m.M
	id = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if id != 1 {
		goto bW
	}
	ie = *(*int32)(unsafe.Add(a, uint32(as)+8))
	ig = *(*int32)(unsafe.Add(a, uint32(as)+12))
	Fn8633(m, ie, ig)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	cp = en
	goto bT
bU:
	cq = em
	goto bV
bW:
	ih = *(*int32)(unsafe.Add(a, uint32(as)+8))
	*(*int32)(unsafe.Add(a, uint32(bn))) = cq
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = ih
	m.G0 = as + 16
	goto bR
bO:
	iw = cr | 3
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(iw)
	B = D
	goto o
G:
	*(*int32)(unsafe.Add(a, uint32(cv+bp))) = 0
	y = bp + 4
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = y
	if uint32(y) < uint32(D) {
		goto bX
	}
	aD = bp - aX
	if 3 < uint32(aD) {
		goto bA
	}
	eu = 0
	cw = 4
	cx = 19776132
	iu = m.G0
	p = iu - 32
	m.G0 = p
	if uint32(aD) < uint32(eu) {
		goto bY
	}
	if uint32(aD) < uint32(cw) {
		goto bZ
	}
	gt = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = cw
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aD
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = gt | base.I64_extend_i32_u(p+12)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = gt | base.I64_extend_i32_u(p+8)
	Fn8594(m, 16778798, p+16, cx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	is = *(*int32)(unsafe.Add(a, uint32(c)+36))
	it = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bp = it
	cv = is
	goto G
bP:
	er = *(*int32)(unsafe.Add(a, uint32(bo)))
	in = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	es = 8
	et = er << 1
	if uint32(cs) < uint32(et) {
		goto b1
	}
	ct = cs
b2:
	if uint32(ct) < uint32(es) {
		goto b3
	}
	cu = ct
b4:
	Fn11529(m, at+4, er, in, cu, ep, ep)
	a = m.M
	io = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if io != 1 {
		goto b5
	}
	ip = *(*int32)(unsafe.Add(a, uint32(at)+8))
	iq = *(*int32)(unsafe.Add(a, uint32(at)+12))
	Fn8633(m, ip, iq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	ct = et
	goto b2
b3:
	cu = es
	goto b4
b5:
	ir = *(*int32)(unsafe.Add(a, uint32(at)+8))
	*(*int32)(unsafe.Add(a, uint32(bo))) = cu
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = ir
	m.G0 = at + 16
	goto b0
bX:
	bq = 19774800
	iv = m.G0
	g = iv - 32
	m.G0 = g
	if uint32(y) < uint32(D) {
		goto b6
	}
	if uint32(y) < uint32(y) {
		goto b7
	}
	bJ = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(D) <= uint32(y) {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = y
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bJ | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bJ | base.I64_extend_i32_u(g+8)
	Fn8594(m, 16778123, g+16, bq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = cw
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aD
	gv = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = gv | base.I64_extend_i32_u(p+12)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = gv | base.I64_extend_i32_u(p+8)
	Fn8594(m, 16778798, p+16, cx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = eu
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aD
	gu = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = gu | base.I64_extend_i32_u(p+12)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = gu | base.I64_extend_i32_u(p+8)
	Fn8594(m, 16778741, p+16, cx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = y
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bJ | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bJ | base.I64_extend_i32_u(g+8)
	Fn8594(m, 16778798, g+16, bq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = y
	gx = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = gx | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = gx | base.I64_extend_i32_u(g+8)
	Fn8594(m, 16778798, g+16, bq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b6:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = y
	gw = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = gw | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = gw | base.I64_extend_i32_u(g+8)
	Fn8594(m, 16778741, g+16, bq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	ew = 0
	cy = 4
	cz = 19771452
	iD = m.G0
	q = iD - 32
	m.G0 = q
	if uint32(aE) < uint32(ew) {
		goto b9
	}
	if uint32(aE) < uint32(cy) {
		goto ca
	}
	gz = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = cy
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aE
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = gz | base.I64_extend_i32_u(q+12)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = gz | base.I64_extend_i32_u(q+8)
	Fn8594(m, 16778798, q+16, cz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	iC = m.G0
	aa = iC - 32
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = 0
	gy = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aa)+24)) = gy | base.I64_extend_i32_u(aa+12)
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = gy | base.I64_extend_i32_u(aa+8)
	Fn8594(m, 16778741, aa+16, 19771468)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ca:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = cy
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aE
	gB = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = gB | base.I64_extend_i32_u(q+12)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = gB | base.I64_extend_i32_u(q+8)
	Fn8594(m, 16778798, q+16, cz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ew
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aE
	gA = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = gA | base.I64_extend_i32_u(q+12)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = gA | base.I64_extend_i32_u(q+8)
	Fn8594(m, 16778741, q+16, cz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	ey = 0
	cB = 4
	cC = 19771452
	iL = m.G0
	r = iL - 32
	m.G0 = r
	if uint32(aF) < uint32(ey) {
		goto cb
	}
	if uint32(aF) < uint32(cB) {
		goto cc
	}
	gD = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = cB
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aF
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = gD | base.I64_extend_i32_u(r+12)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = gD | base.I64_extend_i32_u(r+8)
	Fn8594(m, 16778798, r+16, cC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	iK = m.G0
	ab = iK - 32
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = 0
	gC = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(ab)+24)) = gC | base.I64_extend_i32_u(ab+12)
	*(*int64)(unsafe.Add(a, uint32(ab)+16)) = gC | base.I64_extend_i32_u(ab+8)
	Fn8594(m, 16778741, ab+16, 19771468)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = cB
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aF
	gF = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = gF | base.I64_extend_i32_u(r+12)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = gF | base.I64_extend_i32_u(r+8)
	Fn8594(m, 16778798, r+16, cC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cb:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ey
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aF
	gE = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = gE | base.I64_extend_i32_u(r+12)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = gE | base.I64_extend_i32_u(r+8)
	Fn8594(m, 16778741, r+16, cC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = cF
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aG
	gJ = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = gJ | base.I64_extend_i32_u(s+12)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = gJ | base.I64_extend_i32_u(s+8)
	Fn8594(m, 16778798, s+16, cG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = eC
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aG
	gI = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = gI | base.I64_extend_i32_u(s+12)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = gI | base.I64_extend_i32_u(s+8)
	Fn8594(m, 16778741, s+16, cG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	eL = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(eL+cK))) = 0
	z = cK + 4
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = z
	if uint32(z) < uint32(B) {
		goto cd
	}
	aH = z - B
	if 3 < uint32(aH) {
		goto ce
	}
	eM = 0
	cL = 4
	cM = 19776132
	i2 = m.G0
	t = i2 - 32
	m.G0 = t
	if uint32(aH) < uint32(eM) {
		goto cf
	}
	if uint32(aH) < uint32(cL) {
		goto cg
	}
	gN = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = cL
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aH
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = gN | base.I64_extend_i32_u(t+12)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = gN | base.I64_extend_i32_u(t+8)
	Fn8594(m, 16778798, t+16, cM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	i1 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cK = i1
	goto F
bz:
	eI = *(*int32)(unsafe.Add(a, uint32(br)))
	iW = *(*int32)(unsafe.Add(a, uint32(br)+4))
	eJ = 8
	eK = eI << 1
	if uint32(cH) < uint32(eK) {
		goto ci
	}
	cI = cH
cj:
	if uint32(cI) < uint32(eJ) {
		goto ck
	}
	cJ = cI
cl:
	Fn11529(m, au+4, eI, iW, cJ, eG, eG)
	a = m.M
	iX = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if iX != 1 {
		goto cm
	}
	iY = *(*int32)(unsafe.Add(a, uint32(au)+8))
	iZ = *(*int32)(unsafe.Add(a, uint32(au)+12))
	Fn8633(m, iY, iZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	cI = eK
	goto cj
ck:
	cJ = eJ
	goto cl
cm:
	i0 = *(*int32)(unsafe.Add(a, uint32(au)+8))
	*(*int32)(unsafe.Add(a, uint32(br))) = cJ
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = i0
	m.G0 = au + 16
	goto ch
ce:
	*(*int32)(unsafe.Add(a, uint32(eL+B))) = eg
	goto E
cd:
	bs = 19774800
	i3 = m.G0
	h = i3 - 32
	m.G0 = h
	if uint32(z) < uint32(B) {
		goto cn
	}
	if uint32(z) < uint32(z) {
		goto co
	}
	bK = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(B) <= uint32(z) {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = z
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bK | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bK | base.I64_extend_i32_u(h+8)
	Fn8594(m, 16778123, h+16, bs)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = cL
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aH
	gP = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = gP | base.I64_extend_i32_u(t+12)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = gP | base.I64_extend_i32_u(t+8)
	Fn8594(m, 16778798, t+16, cM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = eM
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aH
	gO = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = gO | base.I64_extend_i32_u(t+12)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = gO | base.I64_extend_i32_u(t+8)
	Fn8594(m, 16778741, t+16, cM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = z
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bK | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bK | base.I64_extend_i32_u(h+8)
	Fn8594(m, 16778798, h+16, bs)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
co:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = z
	gR = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = gR | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = gR | base.I64_extend_i32_u(h+8)
	Fn8594(m, 16778798, h+16, bs)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cn:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = z
	gQ = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = gQ | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = gQ | base.I64_extend_i32_u(h+8)
	Fn8594(m, 16778741, h+16, bs)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	eS = 0
	je = m.G0
	ah = je - 32
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = eS
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = eS
	gT = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(ah)+24)) = gT | base.I64_extend_i32_u(ah+8)
	*(*int64)(unsafe.Add(a, uint32(ah)+16)) = gT | base.I64_extend_i32_u(ah+12)
	Fn8594(m, 16778292, ah+16, 19774380)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	ja = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ja == 0 {
		goto cq
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(eQ))))
	jc = jb | 8
	*(*uint8)(unsafe.Add(a, uint32(eQ))) = uint8(jc)
	goto b
by:
	if eP != 2560 {
		goto b
	}
	goto D
cq:
	eR = 0
	jd = m.G0
	ag = jd - 32
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = eR
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = eR
	gS = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(ag)+24)) = gS | base.I64_extend_i32_u(ag+8)
	*(*int64)(unsafe.Add(a, uint32(ag)+16)) = gS | base.I64_extend_i32_u(ag+12)
	Fn8594(m, 16778292, ag+16, 19774396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aB
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bL | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bL | base.I64_extend_i32_u(i+8)
	Fn8594(m, 16778798, i+16, bw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aB
	gV = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = gV | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = gV | base.I64_extend_i32_u(i+8)
	Fn8594(m, 16778798, i+16, bw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aB
	gU = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = gU | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = gU | base.I64_extend_i32_u(i+8)
	Fn8594(m, 16778741, i+16, bw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fY
	*(*int32)(unsafe.Add(a, uint32(l0))) = fX
	m.G0 = c + 80
	return
cr:
	da = *(*int32)(unsafe.Add(a, uint32(b)+148))
	kp = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if da != kp {
		goto I
	}
	bE = b + 140
	kq = m.G0
	aw = kq - 16
	m.G0 = aw
	db = 4
	fL = *(*int32)(unsafe.Add(a, uint32(bE)))
	kr = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	fM = fL << 1
	if uint32(db) < uint32(fM) {
		goto cs
	}
	dc = db
ct:
	Fn11529(m, aw+db, fL, kr, dc, 4, 8)
	a = m.M
	ks = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if ks != 1 {
		goto cu
	}
	kt = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	ku = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	Fn8633(m, kt, ku)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	jA = m.G0
	aj = jA - 32
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = cP
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = cQ
	g0 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(aj)+24)) = g0 | base.I64_extend_i32_u(aj+8)
	*(*int64)(unsafe.Add(a, uint32(aj)+16)) = g0 | base.I64_extend_i32_u(aj+12)
	Fn8594(m, 16778292, aj+16, 19768976)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	e8 = 9
	cS = 13
	cT = 19772908
	jz = m.G0
	u = jz - 32
	m.G0 = u
	if uint32(G) < uint32(e8) {
		goto cv
	}
	if uint32(G) < uint32(cS) {
		goto cw
	}
	gX = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = cS
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = G
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = gX | base.I64_extend_i32_u(u+12)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = gX | base.I64_extend_i32_u(u+8)
	Fn8594(m, 16778798, u+16, cT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	e6 = 0
	jy = m.G0
	aZ = jy - 16
	m.G0 = aZ
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = 19781384
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = c + 56
	e7 = 19630168
	Fn9160(m, e6, aZ+8, e7, aZ+12, e7, e6, G, 19772924)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	e5 = 0
	jx = m.G0
	ai = jx - 32
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = e5
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = e5
	gW = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(ai)+24)) = gW | base.I64_extend_i32_u(ai+8)
	*(*int64)(unsafe.Add(a, uint32(ai)+16)) = gW | base.I64_extend_i32_u(ai+12)
	Fn8594(m, 16778292, ai+16, 19767048)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = cS
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = G
	gZ = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = gZ | base.I64_extend_i32_u(u+12)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = gZ | base.I64_extend_i32_u(u+8)
	Fn8594(m, 16778798, u+16, cT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = e8
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = G
	gY = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = gY | base.I64_extend_i32_u(u+12)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = gY | base.I64_extend_i32_u(u+8)
	Fn8594(m, 16778741, u+16, cT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
br:
	if 2147483637 <= uint32(E) {
		goto cx
	}
	fd = (E + 11) & 2147483644
	A = Fn12723(m, fd)
	a = m.M
	if A == 0 {
		goto cy
	}
	*(*int64)(unsafe.Add(a, uint32(A))) = 4294967297
	fe = A + 8
	if E == 0 {
		goto cz
	}
	base.MemoryCopy(m, fe, e9, E)
cz:
	ff = *(*int32)(unsafe.Add(a, uint32(b)+148))
	jD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	jE = *(*int32)(unsafe.Add(a, uint32(b)+164))
	jF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	jG = *(*int32)(unsafe.Add(a, uint32(b)+136))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+124))
	jH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jI = *(*int32)(unsafe.Add(a, uint32(b)+68))
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	jK = *(*int32)(unsafe.Add(a, uint32(b)+96))
	jL = *(*int32)(unsafe.Add(a, uint32(b)+152))
	jM = *(*int32)(unsafe.Add(a, uint32(j)+644))
	jN = *(*int32)(unsafe.Add(a, uint32(j)+648))
	if uint32(int32(int64(ff<<3+eW+jD*12+jE+jF+(jG+cU+jH+jI+jJ+jK+jL)<<2)+int64(int32(4)<<(uint(jM)%32)))) <= uint32(jN) {
		by = cU
		goto cA
	}
	jO = *(*int32)(unsafe.Add(a, uint32(j)+72))
	if jO != 1 {
		goto J
	}
	jP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	jQ = *(*int32)(unsafe.Add(a, uint32(j)+76))
	if uint32(jP) < uint32(jQ) {
		goto J
	}
	jR = *(*int32)(unsafe.Add(a, uint32(j)+80))
	if jR != 1 {
		bz = cU
		goto g
	}
	fg = *(*int32)(unsafe.Add(a, uint32(j)+84))
	jS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	jT = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if jT != 1 {
		cX = 0
		goto K
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b)+180))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if uint32(cV) <= uint32(cW) {
		goto cB
	}
	cX = cV - cW
K:
	g1 = base.I64_extend_i32_u(fg) * base.I64_extend_i32_u(ff)
	if base.I32_wrap_i64(int64(uint64(g1)>>32)) != 0 {
		goto cC
	}
	fh = base.I32_wrap_i64(g1)
cD:
	if uint32(cX+jS) < uint32(fh) {
		bz = fg
		goto g
	}
J:
	Fn11548(m, l1)
	a = m.M
	jW = *(*int32)(unsafe.Add(a, uint32(b)+124))
	by = jW
cA:
	if uint32(by) < 134217728 {
		a0 = by
		goto L
	}
	jX = *(*int32)(unsafe.Add(a, uint32(j)+72))
	if jX != 1 {
		goto M
	}
	jY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	jZ = *(*int32)(unsafe.Add(a, uint32(j)+76))
	if uint32(jY) < uint32(jZ) {
		goto M
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(j)+80))
	if j0 != 1 {
		bz = by
		goto g
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(j)+84))
	fi = *(*int32)(unsafe.Add(a, uint32(b)+112))
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if j2 != 1 {
		c0 = 0
		goto N
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+180))
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if uint32(cY) <= uint32(cZ) {
		goto cE
	}
	c0 = cY - cZ
N:
	kM = int64(*(*uint32)(unsafe.Add(a, uint32(b)+148)))
	g2 = base.I64_extend_i32_u(j1) * kM
	if base.I32_wrap_i64(int64(uint64(g2)>>32)) != 0 {
		goto cF
	}
	fj = base.I32_wrap_i64(g2)
cG:
	if uint32(c0+fi) < uint32(fj) {
		bz = fi
		goto g
	}
M:
	Fn11548(m, l1)
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if uint32(c1) < 134217728 {
		a0 = c1
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = base.I64_extend_i32_u(c1)
	j3 = m.G0
	H = j3 - 32
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(H))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = 19770980
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = c + 56
	g3 = 32
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(g3)%64) | base.I64_extend_i32_u(H+8)
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(g3)%64) | base.I64_extend_i32_u(H)
	Fn8594(m, 16780435, H+16, 19770996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	if E == 0 {
		goto cH
	}
	fo = *(*int32)(unsafe.Add(a, uint32(j)+644))
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(fe))))
	fp = 1
	a1 = fp << (uint(fo) % 32)
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if uint32(a1) <= uint32(j7-a0) {
		a2 = a0
		goto O
	}
	bA = b + 116
	fq = 4
	j8 = m.G0
	av = j8 - 16
	m.G0 = av
	c2 = int32(int64(a1) + int64(a0))
	if uint32(a1) <= uint32(c2) {
		goto cI
	}
	fr = 0
	Fn8633(m, fr, fr)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	fk = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = fk + -1
	fl = 1
	if fk != fl {
		goto h
	}
	if A == -1 {
		goto h
	}
	fm = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = fm + -1
	if fm != 1 {
		goto h
	}
	if uint32(E+11) < 4 {
		goto h
	}
	Fn12725(m, A)
	a = m.M
h:
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fn
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = bM
	if j5 != fn {
		Fn12726(m, j4)
		a = m.M
	}
	fX = fl
	fY = bz
	goto H
cy:
	Fn11121(m, fd, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	jU = m.G0
	ak = jU - 32
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = 35
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = 19759052
	jV = 1
	*(*uint16)(unsafe.Add(a, uint32(ak)+28)) = uint16(jV)
	*(*int32)(unsafe.Add(a, uint32(ak)+24)) = 19624008
	*(*int32)(unsafe.Add(a, uint32(ak)+20)) = ak + 12
	Fn11145(m, ak+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cB:
	cX = cW - cV
	goto K
cC:
	fh = -1
	goto cD
cE:
	c0 = cZ - cY
	goto N
cF:
	fj = -1
	goto cG
p:
	ko = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ko + E
	fK = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = fK + 1
	if 0 <= fK {
		goto cr
	}
	goto B
cH:
	fJ = 0
	kn = m.G0
	al = kn - 32
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = fJ
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = fJ
	g9 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(al)+24)) = g9 | base.I64_extend_i32_u(al+8)
	*(*int64)(unsafe.Add(a, uint32(al)+16)) = g9 | base.I64_extend_i32_u(al+12)
	Fn8594(m, 16778292, al+16, 19766584)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	fu = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if 1 < uint32(fo&31) {
		goto cJ
	}
	fv = a1 & 3
	c6 = fu + a2<<2
	fw = fv
cK:
	*(*int32)(unsafe.Add(a, uint32(c6))) = -2147483648
	fx = fw + -1
	if fx != 0 {
		c6 = c6 + 4
		fw = fx
		goto cK
	}
	fC = a2 + fv
cL:
	a3 = j6&fp<<27 | a0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fC
	kN = *(*int64)(unsafe.Add(a, uint32(j)+608))
	kO = *(*int64)(unsafe.Add(a, uint32(j+616)))
	kP = *(*int64)(unsafe.Add(a, uint32(j+624)))
	kQ = *(*int64)(unsafe.Add(a, uint32(j+632)))
	if kN|kO|(kP|kQ) == 0 {
		goto p
	}
	kf = *(*int32)(unsafe.Add(a, uint32(j)+644))
	bC = kf & 31
	if 27 <= uint32(bC) {
		goto cM
	}
	if bC == 26 {
		goto cN
	}
	c7 = int32(int64(int32(2)<<(uint(bC)%32)) + int64(int32(536870912)))
	fD = 0
	aI = fD
	a4 = fD
cO:
	if aI == 256 {
		goto p
	}
	fE = j + 608 + int32(uint32(aI)>>3)&536870896
	g5 = *(*int64)(unsafe.Add(a, uint32(fE)))
	bN = *(*int64)(unsafe.Add(a, uint32(fE)+8))
	a5 = aI & 127
	if a5&64 == 0 {
		goto cP
	}
	dg = int64(uint64(bN) >> (uint(base.I64_extend_i32_u(a5+-64)) % 64))
	dh = 0
P:
	*(*int64)(unsafe.Add(a, uint32(c))) = dg
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = dh
	kg = *(*int32)(unsafe.Add(a, uint32(c)))
	if kg&1 == 0 {
		goto Q
	}
	if 255 < uint32(aI) {
		goto p
	}
	kh = m.G0
	I = kh - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = c7
	*(*int32)(unsafe.Add(a, uint32(I))) = a3
	c8 = a3 & 134217727
	bD = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if uint32(bD) <= uint32(c8) {
		goto R
	}
	fF = -1
	ki = *(*int32)(unsafe.Add(a, uint32(j)+644))
	fG = int32(int64(fF<<(uint(ki)%32)) ^ int64(fF))
	if c8&fG != 0 {
		goto R
	}
	fH = c7 & 134217727
	if uint32(bD) <= uint32(fH) {
		goto S
	}
	if fH&fG != 0 {
		goto S
	}
	if a4&1 == 0 {
		goto cQ
	}
	fI = int32(uint32(a4) >> 16)
cR:
	c9 = fI + c8
	if uint32(c9) < uint32(bD) {
		goto cS
	}
	Fn8611(m, c9, bD, 19771100)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cT:
	ke = *(*int32)(unsafe.Add(a, uint32(b)+124))
	a2 = ke
	goto O
cI:
	c3 = 4
	fs = *(*int32)(unsafe.Add(a, uint32(bA)))
	j9 = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	ft = fs << 1
	if uint32(c2) < uint32(ft) {
		goto cU
	}
	c4 = c2
cV:
	if uint32(c4) < uint32(c3) {
		goto cW
	}
	c5 = c4
cX:
	Fn11529(m, av+c3, fs, j9, c5, fq, fq)
	a = m.M
	ka = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if ka != 1 {
		goto cY
	}
	kb = *(*int32)(unsafe.Add(a, uint32(av)+8))
	kc = *(*int32)(unsafe.Add(a, uint32(av)+12))
	Fn8633(m, kb, kc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cU:
	c4 = ft
	goto cV
cW:
	c5 = c3
	goto cX
cY:
	kd = *(*int32)(unsafe.Add(a, uint32(av)+8))
	*(*int32)(unsafe.Add(a, uint32(bA))) = c5
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = kd
	m.G0 = av + 16
	goto cT
cJ:
	bB = fu + a2<<2
	fy = a2
	fz = a1
cZ:
	g4 = -9223372034707292160
	*(*int64)(unsafe.Add(a, uint32(bB))) = g4
	*(*int64)(unsafe.Add(a, uint32(bB+8))) = g4
	fA = fy + 4
	fB = fz + -4
	if fB != 0 {
		bB = bB + 16
		fy = fA
		fz = fB
		goto cZ
	}
	fC = fA
	goto cL
cM:
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = base.I64_extend_i32_u(int32(1) << (uint(bC) % 32))
	km = m.G0
	K = km - 32
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(K))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = 19770980
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = c + 56
	g8 = 32
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(g8)%64) | base.I64_extend_i32_u(K+8)
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(g8)%64) | base.I64_extend_i32_u(K)
	Fn8594(m, 16780435, K+16, 19771564)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 134217728
	kl = m.G0
	J = kl - 32
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(J))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = 19770980
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = c + 56
	g7 = 32
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(g7)%64) | base.I64_extend_i32_u(J+8)
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(g7)%64) | base.I64_extend_i32_u(J)
	Fn8594(m, 16780435, J+16, 19771580)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cP:
	if a5 == 0 {
		dg = g5
		dh = bN
		goto P
	}
	g6 = base.I64_extend_i32_u(a5)
	dg = bN<<(uint(base.I64_extend_i32_u(64-a5))%64) | int64(uint64(g5)>>(uint(g6)%64))
	dh = int64(uint64(bN) >> (uint(g6) % 64))
	goto P
Q:
	aI = aI + 1
	a4 = a4 + 256
	goto cO
cS:
	kk = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(kk+c9<<2))) = c7
	m.G0 = I + 16
	goto Q
S:
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = base.I64_extend_i32_u(int32(4958))<<32 | base.I64_extend_i32_u(I+4)
	Fn8594(m, 16780105, I+8, 19771084)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = base.I64_extend_i32_u(int32(4958))<<32 | base.I64_extend_i32_u(I)
	Fn8594(m, 16780125, I+8, 19771068)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cQ:
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(j+int32(uint32(a4)>>8)&255)+352)))
	fI = kj
	goto cR
I:
	kw = *(*int32)(unsafe.Add(a, uint32(b)+144))
	fN = kw + da<<3
	*(*int32)(unsafe.Add(a, uint32(fN)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(fN))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = da + 1
	Fn11550(m, b, A, E, a3)
	a = m.M
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fO
	kx = *(*int32)(unsafe.Add(a, uint32(b)+168))
	ky = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = bM
	if ky == fO {
		aJ = a3
		goto C
	}
	fP = kx
	fQ = a3
	goto bs
cs:
	dc = fM
	goto ct
cu:
	kv = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	*(*int32)(unsafe.Add(a, uint32(bE))) = dc
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = kv
	m.G0 = aw + 16
	goto I
f:
	kC = m.G0
	L = kC - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(L))) = a6
	de = a6 & 134217727
	bF = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if uint32(bF) <= uint32(de) {
		goto T
	}
	fT = -1
	kD = *(*int32)(unsafe.Add(a, uint32(j)+644))
	fU = int32(int64(fT<<(uint(kD)%32)) ^ int64(fT))
	if de&fU != 0 {
		goto T
	}
	fV = aJ & 134217727
	if uint32(bF) <= uint32(fV) {
		goto U
	}
	if fV&fU != 0 {
		goto U
	}
	if l3&1 == 0 {
		goto c0
	}
	fW = int32(uint32(l3) >> 16)
c1:
	df = fW + de
	if uint32(df) < uint32(bF) {
		goto c2
	}
	Fn8611(m, df, bF, 19771100)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	kA = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	fR = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = fR + -1
	if fR != 1 {
		a6 = dd
		goto f
	}
	if aK == -1 {
		goto q
	}
	fS = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = fS + -1
	if fS != 1 {
		goto q
	}
	if uint32(kA+11) < 4 {
		goto q
	}
	Fn12725(m, aK)
	a = m.M
q:
	a6 = dd
	goto f
c3:
	fX = 0
	fY = aJ
	goto H
c2:
	kF = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(kF+df<<2))) = aJ
	m.G0 = L + 16
	goto c3
U:
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = base.I64_extend_i32_u(int32(4958))<<32 | base.I64_extend_i32_u(L+4)
	Fn8594(m, 16780105, L+8, 19771084)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = base.I64_extend_i32_u(int32(4958))<<32 | base.I64_extend_i32_u(L)
	Fn8594(m, 16780125, L+8, 19771068)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c0:
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(j+int32(uint32(l3)>>8)&255)+352)))
	fW = kE
	goto c1
}
func Fn11607(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var gJ, w, V, x, n, c, cr, a9, cs, ct, ba, cu, W, cv, bb, cw int32
	var bc, cx, bd, cy, aq, be, cz, cA, bf, cB, bg, cC, bh, cD, bi, cE int32
	var ar, gK, gL, cF, ab, ac, P, cG, cH, k, bj, cI, h, ad, as, cJ int32
	var at, gM, ae, gN, gO, cK, bk, cL, au, av, gP, d, aw, ax, gQ, e int32
	var cM, cN, cO, bl, z, af, ay, az, gR, aA, bm, bn, gS, gT, cP, cQ int32
	var aB, cR, aC, aD, gU, f, ag, cS, ah, bo, cT, bp, aE, gV, g, gW int32
	var gX, cU, cV, cW, cX, cY, aF, cZ, gY, gZ, c0, c1, c2, o, c3, g0 int32
	var g1, c4, g2, g3, c5, g4, g5, c6, g6, g7, c7, c8, aG, c9, ai, bq int32
	var A, da, g8, db, g9, ha, dc, hb, dd, hc, de, df, hd, dg, B, aj int32
	var dh, ak, he, di, hf, hg, dj, hh, dk, hi, dl, hj, aH, dm, dn, do int32
	var Q, p, i, b, br, bs, hk, dp, aI, dq, dr, ds, bt, dt, bu, C int32
	var bv, du, bw, dv, bx, dw, by, dx, dy, dz, aJ, dA, dB, hl, hm, dC int32
	var dD, dE, q, dF, hn, ho, dG, hp, hq, dH, hr, hs, dI, ht, hu, dJ int32
	var dK, aK, dL, al, bz, D, dM, hv, dN, hw, hx, dO, hy, dP, hz, dQ int32
	var dR, hA, dS, E, am, dT, an, hB, dU, hC, hD, dV, hE, dW, hF, dX int32
	var hG, aL, dY, dZ, d0, d1, d2, bA, R, j, l, bB, bC, hH, d3, bD int32
	var d4, aM, ao, aN, d5, S, hI, aO, bE, aP, hJ, d6, d7, bF, hK, ap int32
	var d8, d9, ea, eb, ec, ed, bG, ee, hL, hM, bH, F, bI, ef, eg, bJ int32
	var eh, hN, hO, bK, ei, ej, bL, ek, hP, hQ, el, em, aQ, en, eo, hR int32
	var hS, ep, eq, er, r, es, hT, hU, et, hV, hW, eu, hX, hY, ev, hZ int32
	var h0, ew, h1, aR, ex, bM, bN, ey, G, ez, eA, eB, eC, h2, bO, H int32
	var bP, eD, eE, eF, eG, h3, bQ, eH, eI, eJ, h4, eK, bR, eL, aS, eM int32
	var eN, h5, h6, eO, eP, eQ, s, eR, h7, h8, eS, h9, ia, eT, ib, ic int32
	var eU, id, ie, eV, ig, aT, eW, bS, bT, eX, I, eY, eZ, e0, bU, e1 int32
	var ih, ii, bV, J, bW, e2, e3, bX, e4, ij, ik, bY, e5, e6, bZ, e7 int32
	var il, im, e8, b0, e9, aU, fa, fb, in, io, fc, fd, fe, t, ff, ip int32
	var iq, fg, ir, is, fh, it, iu, fi, iv, iw, fj, ix, aV, fk, b1, b2 int32
	var fl, K, fm, fn, fo, fp, iy, b3, L, b4, fq, fr, fs, iz, b5, ft int32
	var fu, fv, iA, fw, b6, fx, aW, fy, fz, iB, iC, fA, fB, fC, u, fD int32
	var iD, iE, fE, iF, iG, fF, iH, iI, fG, iJ, iK, fH, iL, aX, fI, b7 int32
	var b8, fJ, N, fK, fL, fM, fN, iM, b9, O, ca, fO, fP, fQ, iN, cb int32
	var fR, fS, fT, iO, fU, cc, fV, aY, fW, fX, iP, iQ, fY, fZ, f0, v int32
	var f1, iR, iS, f2, iT, iU, f3, iV, iW, f4, iX, iY, f5, iZ, aZ, f6 int32
	var i0, X, T, cd, ce, f7, i1, i2, i3, i4, f8, a0, f9, i5, i6, ga int32
	var gb, y, gc, cf, U, Y, cg, gd, ch, ge, gf, ci, gg, Z, gh, cj int32
	var gi, ck, gj, cl, gk, a1, cm, gl, gm, gn, cn, co, gp, cp, gq, gr int32
	var a2, gs, i7, i8, gt, a3, gu, i9, ja, gv, a4, gw, jb, jc, gx, gy int32
	var jd, aa, gz int32
	var a5, gA, gB, a6, gC, gD, a7, gE, gF, a8, gG, gH, je, jf, jg, jh int64
	var ji, cq, gI int64
	gJ = m.G0
	w = gJ - 16
	m.G0 = w
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	if V == -1 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if x == 0 {
		goto L
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if x == 1 {
		bi = c
		goto j
	}
	cr = 268435455
	a9 = x + cr
	cs = 3
	ct = a9 & cs
	if uint32(a9&cr+-1) < uint32(cs) {
		cz = c
		cA = 0
		goto M
	}
	ba = c
	cu = 0
	W = n + 72
N:
	cv = *(*int32)(unsafe.Add(a, uint32(W+-48)))
	if uint32(ba) < uint32(cv) {
		goto O
	}
	bb = cv
P:
	cw = *(*int32)(unsafe.Add(a, uint32(W+-32)))
	if uint32(bb) < uint32(cw) {
		goto Q
	}
	bc = cw
R:
	cx = *(*int32)(unsafe.Add(a, uint32(W+-16)))
	if uint32(bc) < uint32(cx) {
		goto S
	}
	bd = cx
T:
	cy = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(bd) < uint32(cy) {
		goto U
	}
	aq = cy
V:
	be = cu + 4
	if a9&268435452 != be {
		ba = aq
		cu = be
		W = W + 64
		goto N
	}
	if ct == 0 {
		bi = aq
		goto j
	}
	cz = aq
	cA = be
M:
	bf = cz
	cB = ct
	bg = cA<<4 + n + 24
W:
	cC = *(*int32)(unsafe.Add(a, uint32(bg)))
	if uint32(bf) < uint32(cC) {
		goto X
	}
	bh = cC
Y:
	cD = cB + -1
	if cD != 0 {
		bf = bh
		cB = cD
		bg = bg + 16
		goto W
	}
	bi = bh
j:
	if bi != 0 {
		goto Z
	}
	cE = x
	ar = n
aa:
	gK = *(*int32)(unsafe.Add(a, uint32(ar)))
	if gK != 0 {
		gL = *(*int32)(unsafe.Add(a, uint32(ar+4)))
		Fn12726(m, gL)
		a = m.M
	}
	cF = cE + -1
	if cF != 0 {
		cE = cF
		ar = ar + 16
		goto aa
	}
	if V != 0 {
		Fn12726(m, n)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
a:
	m.G0 = w + 16
	return
k:
	gy = 0
	jd = m.G0
	aa = jd - 16
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = w + 4
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = 19780516
	gz = 19630152
	Fn9160(m, gy, aa+8, gz, aa+12, gz, gy, aa, 19780524)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bB = l
	bC = j << 4
ab:
	if bC == 0 {
		goto ac
	}
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(bB+12))))
	if hH != 0 {
		bB = bB + 16
		bC = bC + -16
		goto ab
	}
	ap = -2
	cq = 0
ad:
	if uint32(j) < 11 {
		aZ = R
		goto l
	}
	d8 = j << 4
	d9 = d8 + -16
	ea = l + d8
	if l1 != 0 {
		goto ae
	}
	if d9&16 == 0 {
		goto af
	}
	bH = l
m:
	F = bH
ag:
	bI = F + 8
	ef = *(*int32)(unsafe.Add(a, uint32(bI)))
	if uint32(ef) < 6 {
		goto ah
	}
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(bI))) = eg
	*(*uint8)(unsafe.Add(a, uint32(F+12))) = uint8(eg)
	bJ = *(*int32)(unsafe.Add(a, uint32(F+4)))
	eh = bJ + ef + -5
	hN = *(*int32)(unsafe.Add(a, uint32(eh)))
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(eh)+4)))
	*(*uint8)(unsafe.Add(a, uint32(bJ)+4)) = uint8(hO)
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hN
	*(*int32)(unsafe.Add(a, uint32(bI))) = 5
ah:
	bK = F + 24
	ei = *(*int32)(unsafe.Add(a, uint32(bK)))
	if uint32(ei) < 6 {
		goto ai
	}
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(bK))) = ej
	*(*uint8)(unsafe.Add(a, uint32(F+28))) = uint8(ej)
	bL = *(*int32)(unsafe.Add(a, uint32(F+20)))
	ek = bL + ei + -5
	hP = *(*int32)(unsafe.Add(a, uint32(ek)))
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(ek)+4)))
	*(*uint8)(unsafe.Add(a, uint32(bL)+4)) = uint8(hQ)
	*(*int32)(unsafe.Add(a, uint32(bL))) = hP
	*(*int32)(unsafe.Add(a, uint32(bK))) = 5
ai:
	el = F + 32
	if el != ea {
		F = el
		goto ag
	}
	aR = R
aj:
	ex = -1
	if aR == ex {
		y = ex
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(bM) < 11 {
		X = aR
		T = bM
		goto e
	}
	bN = bM << 4
	ey = bN + -16
	if l1 != 0 {
		goto ak
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ey&16 != 0 {
		bO = G
		goto n
	}
	ez = G + 16
	eA = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if uint32(eA) < 5 {
		bO = ez
		goto n
	}
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = eB
	*(*uint8)(unsafe.Add(a, uint32(G)+12)) = uint8(eB)
	eC = *(*int32)(unsafe.Add(a, uint32(G)+4))
	h2 = *(*int32)(unsafe.Add(a, uint32(eC+eA+-4)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = h2
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 4
	bO = ez
n:
	H = bO
al:
	bP = H + 8
	eD = *(*int32)(unsafe.Add(a, uint32(bP)))
	if uint32(eD) < 5 {
		goto am
	}
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(bP))) = eE
	*(*uint8)(unsafe.Add(a, uint32(H+12))) = uint8(eE)
	eF = 4
	eG = *(*int32)(unsafe.Add(a, uint32(H+eF)))
	h3 = *(*int32)(unsafe.Add(a, uint32(eG+eD+-4)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = h3
	*(*int32)(unsafe.Add(a, uint32(bP))) = eF
am:
	bQ = H + 24
	eH = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if uint32(eH) < 5 {
		goto an
	}
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(bQ))) = eI
	*(*uint8)(unsafe.Add(a, uint32(H+28))) = uint8(eI)
	eJ = *(*int32)(unsafe.Add(a, uint32(H+20)))
	h4 = *(*int32)(unsafe.Add(a, uint32(eJ+eH+-4)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = h4
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 4
an:
	eK = H + 32
	if eK != G+bN {
		H = eK
		goto al
	}
	aT = aR
ao:
	eW = -1
	if aT == eW {
		y = eW
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(bS) < 65 {
		X = aT
		T = bS
		goto e
	}
	bT = bS << 4
	eX = bT + -16
	if l1 != 0 {
		goto ap
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if eX&16 != 0 {
		bV = I
		goto o
	}
	eY = I + 16
	eZ = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if uint32(eZ) < 4 {
		bV = eY
		goto o
	}
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = e0
	*(*uint8)(unsafe.Add(a, uint32(I)+12)) = uint8(e0)
	bU = *(*int32)(unsafe.Add(a, uint32(I)+4))
	e1 = bU + eZ + -3
	ih = int32(*(*uint16)(unsafe.Add(a, uint32(e1))))
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(e1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(bU)+2)) = uint8(ii)
	*(*uint16)(unsafe.Add(a, uint32(bU))) = uint16(ih)
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = 3
	bV = eY
o:
	J = bV
aq:
	bW = J + 8
	e2 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if uint32(e2) < 4 {
		goto ar
	}
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(bW))) = e3
	*(*uint8)(unsafe.Add(a, uint32(J+12))) = uint8(e3)
	bX = *(*int32)(unsafe.Add(a, uint32(J+4)))
	e4 = bX + e2 + -3
	ij = int32(*(*uint16)(unsafe.Add(a, uint32(e4))))
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(e4)+2)))
	*(*uint8)(unsafe.Add(a, uint32(bX)+2)) = uint8(ik)
	*(*uint16)(unsafe.Add(a, uint32(bX))) = uint16(ij)
	*(*int32)(unsafe.Add(a, uint32(bW))) = 3
ar:
	bY = J + 24
	e5 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if uint32(e5) < 4 {
		goto as
	}
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(bY))) = e6
	*(*uint8)(unsafe.Add(a, uint32(J+28))) = uint8(e6)
	bZ = *(*int32)(unsafe.Add(a, uint32(J+20)))
	e7 = bZ + e5 + -3
	il = int32(*(*uint16)(unsafe.Add(a, uint32(e7))))
	im = int32(*(*uint8)(unsafe.Add(a, uint32(e7)+2)))
	*(*uint8)(unsafe.Add(a, uint32(bZ)+2)) = uint8(im)
	*(*uint16)(unsafe.Add(a, uint32(bZ))) = uint16(il)
	*(*int32)(unsafe.Add(a, uint32(bY))) = 3
as:
	e8 = J + 32
	if e8 != I+bT {
		J = e8
		goto aq
	}
	aV = aT
at:
	fk = -1
	if aV == fk {
		y = fk
		goto c
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(b1) < 65 {
		X = aV
		T = b1
		goto e
	}
	b2 = b1 << 4
	fl = b2 + -16
	if l1 != 0 {
		goto au
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if fl&16 != 0 {
		b3 = K
		goto p
	}
	fm = K + 16
	fn = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if uint32(fn) < 3 {
		b3 = fm
		goto p
	}
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = fo
	*(*uint8)(unsafe.Add(a, uint32(K)+12)) = uint8(fo)
	fp = *(*int32)(unsafe.Add(a, uint32(K)+4))
	iy = int32(*(*uint16)(unsafe.Add(a, uint32(fp+fn+-2))))
	*(*uint16)(unsafe.Add(a, uint32(fp))) = uint16(iy)
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 2
	b3 = fm
p:
	L = b3
av:
	b4 = L + 8
	fq = *(*int32)(unsafe.Add(a, uint32(b4)))
	if uint32(fq) < 3 {
		goto aw
	}
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b4))) = fr
	*(*uint8)(unsafe.Add(a, uint32(L+12))) = uint8(fr)
	fs = *(*int32)(unsafe.Add(a, uint32(L+4)))
	iz = int32(*(*uint16)(unsafe.Add(a, uint32(fs+fq+-2))))
	*(*uint16)(unsafe.Add(a, uint32(fs))) = uint16(iz)
	*(*int32)(unsafe.Add(a, uint32(b4))) = 2
aw:
	b5 = L + 24
	ft = *(*int32)(unsafe.Add(a, uint32(b5)))
	if uint32(ft) < 3 {
		goto ax
	}
	fu = 0
	*(*int32)(unsafe.Add(a, uint32(b5))) = fu
	*(*uint8)(unsafe.Add(a, uint32(L+28))) = uint8(fu)
	fv = *(*int32)(unsafe.Add(a, uint32(L+20)))
	iA = int32(*(*uint16)(unsafe.Add(a, uint32(fv+ft+-2))))
	*(*uint16)(unsafe.Add(a, uint32(fv))) = uint16(iA)
	*(*int32)(unsafe.Add(a, uint32(b5))) = 2
ax:
	fw = L + 32
	if fw != K+b2 {
		L = fw
		goto av
	}
	aX = aV
ay:
	fI = -1
	if aX == fI {
		y = fI
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(b7) < 11 {
		X = aX
		T = b7
		goto e
	}
	b8 = b7 << 4
	fJ = b8 + -16
	if l1 != 0 {
		goto az
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if fJ&16 != 0 {
		b9 = N
		goto q
	}
	fK = N + 16
	fL = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if uint32(fL) < 2 {
		b9 = fK
		goto q
	}
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = fM
	*(*uint8)(unsafe.Add(a, uint32(N)+12)) = uint8(fM)
	fN = *(*int32)(unsafe.Add(a, uint32(N)+4))
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(fN+fL+-1))))
	*(*uint8)(unsafe.Add(a, uint32(fN))) = uint8(iM)
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = 1
	b9 = fK
q:
	O = b9
aA:
	ca = O + 8
	fO = *(*int32)(unsafe.Add(a, uint32(ca)))
	if uint32(fO) < 2 {
		goto aB
	}
	fP = 0
	*(*int32)(unsafe.Add(a, uint32(ca))) = fP
	*(*uint8)(unsafe.Add(a, uint32(O+12))) = uint8(fP)
	fQ = *(*int32)(unsafe.Add(a, uint32(O+4)))
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(fQ+fO+-1))))
	*(*uint8)(unsafe.Add(a, uint32(fQ))) = uint8(iN)
	*(*int32)(unsafe.Add(a, uint32(ca))) = 1
aB:
	cb = O + 24
	fR = *(*int32)(unsafe.Add(a, uint32(cb)))
	if uint32(fR) < 2 {
		goto aC
	}
	fS = 0
	*(*int32)(unsafe.Add(a, uint32(cb))) = fS
	*(*uint8)(unsafe.Add(a, uint32(O+28))) = uint8(fS)
	fT = *(*int32)(unsafe.Add(a, uint32(O+20)))
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(fT+fR+-1))))
	*(*uint8)(unsafe.Add(a, uint32(fT))) = uint8(iO)
	*(*int32)(unsafe.Add(a, uint32(cb))) = 1
aC:
	fU = O + 32
	if fU != N+b8 {
		O = fU
		goto aA
	}
	aZ = aX
l:
	f6 = -1
	if aZ == f6 {
		y = f6
		goto c
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	X = aZ
	T = i0
e:
	if T == 0 {
		goto aD
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ce = 0
aE:
	f7 = cd + ce
	i1 = *(*int32)(unsafe.Add(a, uint32(f7+8)))
	switch i1 {
	case 0:
		goto r
	case 1:
		goto aF
	default:
	}
aG:
	f8 = ce + 16
	if T<<4 != f8 {
		ce = f8
		goto aE
	}
aD:
	y = X
c:
	if ap == -2 {
		goto a
	}
	gI = int64(uint64(cq) >> 32)
	gc = base.I32_wrap_i64(gI)
	cf = base.I32_wrap_i64(cq)
	if y == -1 {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if Y == 0 {
		goto s
	}
	cg = *(*int32)(unsafe.Add(a, uint32(U+8)))
	if Y == 1 {
		goto aH
	}
	gd = 268435455
	ch = Y + gd
	ge = 3
	gf = ch & ge
	if uint32(ch&gd+-1) < uint32(ge) {
		gl = cg
		gm = 0
		goto aI
	}
	ci = cg
	gg = 0
	Z = U + 72
aJ:
	gh = *(*int32)(unsafe.Add(a, uint32(Z+-48)))
	if uint32(ci) < uint32(gh) {
		goto aK
	}
	cj = gh
aL:
	gi = *(*int32)(unsafe.Add(a, uint32(Z+-32)))
	if uint32(cj) < uint32(gi) {
		goto aM
	}
	ck = gi
aN:
	gj = *(*int32)(unsafe.Add(a, uint32(Z+-16)))
	if uint32(ck) < uint32(gj) {
		goto aO
	}
	cl = gj
aP:
	gk = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(cl) < uint32(gk) {
		goto aQ
	}
	a1 = gk
aR:
	cm = gg + 4
	if ch&268435452 != cm {
		ci = a1
		gg = cm
		Z = Z + 64
		goto aJ
	}
	if gf == 0 {
		gr = a1
		goto aS
	}
	gl = a1
	gm = cm
aI:
	gn = gf
	cn = gl
	co = gm<<4 + U + 24
aT:
	gp = *(*int32)(unsafe.Add(a, uint32(co)))
	if uint32(cn) < uint32(gp) {
		goto aU
	}
	cp = gp
aV:
	gq = gn + -1
	if gq != 0 {
		gn = gq
		cn = cp
		co = co + 16
		goto aT
	}
	gr = cp
aS:
	if uint32(gr) <= 2 {
		goto t
	}
	if uint32(Y) < 65 {
		goto u
	}
	a2 = U
	gs = Y
aW:
	i7 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if i7 != 0 {
		i8 = *(*int32)(unsafe.Add(a, uint32(a2+4)))
		Fn12726(m, i8)
		a = m.M
	}
	gt = gs + -1
	if gt != 0 {
		a2 = a2 + 16
		gs = gt
		goto aW
	}
	if y != 0 {
		Fn12726(m, U)
		a = m.M
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = gc
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cf
	*(*int32)(unsafe.Add(a, uint32(l0))) = ap
	goto a
d:
	br = p << 4
	bs = i
aX:
	if br == 0 {
		goto aY
	}
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(bs+12))))
	if hk != 0 {
		br = br + -16
		bs = bs + 16
		goto aX
	}
	if 1 < uint32(b) {
		goto h
	}
	R = Q
	j = p
	goto b
f:
	Q = cS
	p = bo
	i = ah
	b = bp
	goto d
aZ:
	if uint32(x) < 2 {
		goto f
	}
	if 2 < uint32(bp+-1) {
		goto f
	}
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(gW)+uint32(_consts[96]))))
	if 199 < uint32(gX) {
		goto f
	}
	cU = 4
	cV = bo << (uint(cU) % 32)
	cW = cV + -16
	cX = (int32(uint32(cW)>>(uint(cU)%32)) + 1) & 3
	if cX == 0 {
		c2 = ah
		goto a0
	}
	cY = cX << 4
	aF = ah
a1:
	cZ = aF + 8
	gY = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if uint32(gY) < 2 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = 1
	gZ = 0
	*(*uint8)(unsafe.Add(a, uint32(aF+12))) = uint8(gZ)
a2:
	c0 = aF + 16
	c1 = cY + -16
	if c1 != 0 {
		cY = c1
		aF = c0
		goto a1
	}
	c2 = c0
a0:
	if uint32(cW) < 48 {
		goto a3
	}
	o = c2
a4:
	c3 = o + 8
	g0 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if uint32(g0) < 2 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = 1
	g1 = 0
	*(*uint8)(unsafe.Add(a, uint32(o+12))) = uint8(g1)
a5:
	c4 = o + 24
	g2 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if uint32(g2) < 2 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = 1
	g3 = 0
	*(*uint8)(unsafe.Add(a, uint32(o+28))) = uint8(g3)
a6:
	c5 = o + 40
	g4 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if uint32(g4) < 2 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = 1
	g5 = 0
	*(*uint8)(unsafe.Add(a, uint32(o+44))) = uint8(g5)
a7:
	c6 = o + 56
	g6 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if uint32(g6) < 2 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = 1
	g7 = 0
	*(*uint8)(unsafe.Add(a, uint32(o+60))) = uint8(g7)
a8:
	c7 = o + 64
	if c7 != ah+cV {
		o = c7
		goto a4
	}
a3:
	c8 = 2
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aG) < uint32(c8) {
		goto v
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = c8
	bq = 0
a9:
	A = c9 + bq
	da = *(*int32)(unsafe.Add(a, uint32(A+24)))
	g8 = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if da != g8 {
		goto w
	}
	db = *(*int32)(unsafe.Add(a, uint32(A+20)))
	g9 = *(*int32)(unsafe.Add(a, uint32(A+4)))
	ha = Fn12675(m, db, g9, da)
	a = m.M
	if ha != 0 {
		goto w
	}
	dc = A + 28
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	dd = A + 12
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(dd))))
	if hb == hc {
		goto ba
	}
	de = 0
	*(*uint8)(unsafe.Add(a, uint32(dd))) = uint8(de)
	*(*uint8)(unsafe.Add(a, uint32(dc))) = uint8(de)
ba:
	df = ai + -1
	hd = *(*int32)(unsafe.Add(a, uint32(A+16)))
	if hd == 0 {
		goto bb
	}
	Fn12725(m, db)
	a = m.M
bb:
	if uint32(aG) <= uint32(ai+0) {
		do = df
		goto bc
	}
	dg = aG - ai
	B = A + 32
	aj = df
bd:
	dh = *(*int32)(unsafe.Add(a, uint32(B+8)))
	ak = c9 + aj<<4
	he = *(*int32)(unsafe.Add(a, uint32(ak+-8)))
	if dh != he {
		goto x
	}
	di = *(*int32)(unsafe.Add(a, uint32(B+4)))
	hf = *(*int32)(unsafe.Add(a, uint32(ak+-12)))
	hg = Fn12675(m, di, hf, dh)
	a = m.M
	if hg != 0 {
		goto x
	}
	dj = B + 12
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(dj))))
	dk = ak + -4
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	if hh == hi {
		goto be
	}
	dl = 0
	*(*uint8)(unsafe.Add(a, uint32(dk))) = uint8(dl)
	*(*uint8)(unsafe.Add(a, uint32(dj))) = uint8(dl)
be:
	hj = *(*int32)(unsafe.Add(a, uint32(B)))
	if hj == 0 {
		aH = aj
		goto y
	}
	Fn12725(m, di)
	a = m.M
	aH = aj
y:
	dm = dg + -1
	if dm != 0 {
		dg = dm
		B = B + 16
		aj = aH
		goto bd
	}
	do = aH
bc:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = do
v:
	goto a
bf:
	aE = 19780228
	gV = m.G0
	g = gV - 32
	m.G0 = g
	if uint32(c) < uint32(ag) {
		goto bg
	}
	if uint32(c) < uint32(c) {
		goto bh
	}
	a8 = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(ag) <= uint32(c) {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = a8 | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = a8 | base.I64_extend_i32_u(g+8)
	Fn8594(m, 16778123, g+16, aE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if l1 != 0 {
		goto aZ
	}
	goto f
bj:
	cM = n + x<<4
	cN = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cO = 0
	bl = 1
	z = c
	af = n
bk:
	if cO&1 == 0 {
		goto bl
	}
	if af != cM {
		ay = af
		goto A
	}
bm:
	ag = c - z
	if uint32(c) < uint32(z) {
		goto bf
	}
	cS = V
	ah = n
	bo = x
	cT = cN + ag
	bp = z
	goto z
B:
	Fn12184(m, l0)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ab == -1 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ac != 0 {
		goto bn
	}
	R = ab
	j = 0
	goto b
Z:
	if l1 == 0 {
		goto bj
	}
	goto B
L:
	if l1 != 0 {
		goto B
	}
	R = V
	j = 0
	goto b
O:
	bb = ba
	goto P
Q:
	bc = bb
	goto R
S:
	bd = bc
	goto T
U:
	aq = bd
	goto V
X:
	bh = bf
	goto Y
bn:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cG = P + ac<<4
	cH = *(*int32)(unsafe.Add(a, uint32(P)+4))
	k = *(*int32)(unsafe.Add(a, uint32(P)+8))
	bj = 1
	cI = 0
	h = k
	ad = P
bo:
	if cI&1 == 0 {
		goto bp
	}
	if ad != cG {
		as = ad
		goto C
	}
bq:
	if uint32(h) <= uint32(k) {
		cS = ab
		ah = P
		bo = ac
		cT = cH
		bp = h
		goto z
	}
	aw = 0
	ax = 19780196
	gQ = m.G0
	e = gQ - 32
	m.G0 = e
	if uint32(k) < uint32(aw) {
		goto br
	}
	if uint32(k) < uint32(h) {
		goto bs
	}
	a6 = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(aw) <= uint32(h) {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = a6 | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = a6 | base.I64_extend_i32_u(e+8)
	Fn8594(m, 16778123, e+16, ax)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	au = 0
	av = 19780212
	gP = m.G0
	d = gP - 32
	m.G0 = d
	if uint32(k) < uint32(au) {
		goto bv
	}
	if uint32(k) < uint32(h) {
		goto bw
	}
	a5 = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(au) <= uint32(h) {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = a5 | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = a5 | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778123, d+16, av)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
by:
	Q = ab
	p = ac
	i = P
	b = cL
	goto d
C:
	if uint32(k) < uint32(h) {
		goto bu
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if uint32(cJ) < uint32(h) {
		goto bz
	}
	at = h
bA:
	if at != 0 {
		goto bB
	}
	Q = ab
	p = ac
	i = P
	b = 0
	goto d
bp:
	if uint32(int32(uint32(cG-ad)>>4)) <= uint32(bj) {
		goto bq
	}
	as = ad + bj<<4
	goto C
bB:
	gM = *(*int32)(unsafe.Add(a, uint32(as)+4))
	ae = 0
bC:
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(gM+ae))))
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(cH+ae))))
	if gN != gO {
		bk = ae
		goto bD
	}
	cK = ae + 1
	if at != cK {
		ae = cK
		goto bC
	}
	bk = at
bD:
	cL = 0
	if bk != 0 {
		bj = cL
		cI = 1
		h = bk
		ad = as + 16
		goto bo
	}
	goto by
bz:
	at = cJ
	goto bA
bx:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = a5 | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = a5 | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778798, d+16, av)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	gB = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = gB | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = gB | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778798, d+16, av)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	gA = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = gA | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = gA | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778741, d+16, av)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = a6 | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = a6 | base.I64_extend_i32_u(e+8)
	Fn8594(m, 16778798, e+16, ax)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	gD = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = gD | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = gD | base.I64_extend_i32_u(e+8)
	Fn8594(m, 16778798, e+16, ax)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
br:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	gC = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = gC | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = gC | base.I64_extend_i32_u(e+8)
	Fn8594(m, 16778741, e+16, ax)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	aC = c - z
	aD = 19780244
	gU = m.G0
	f = gU - 32
	m.G0 = f
	if uint32(c) < uint32(aC) {
		goto bF
	}
	if uint32(c) < uint32(c) {
		goto bG
	}
	a7 = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(aC) <= uint32(c) {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = a7 | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = a7 | base.I64_extend_i32_u(f+8)
	Fn8594(m, 16778123, f+16, aD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	if uint32(c) < uint32(z) {
		goto bE
	}
	az = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if az != 0 {
		goto bI
	}
	Q = V
	p = x
	i = n
	b = 0
	goto d
bl:
	if uint32(int32(uint32(cM-af)>>4)) <= uint32(bl) {
		goto bm
	}
	ay = af + bl<<4
	goto A
bI:
	gR = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	aA = 0
	bm = gR + -1
	bn = c + cN + -1
bJ:
	if z == aA {
		aB = z
		goto D
	}
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(bm+az))))
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if gS == gT {
		goto bK
	}
	aB = aA
D:
	cR = 0
	if aB != 0 {
		cO = 1
		bl = cR
		z = aB
		af = ay + 16
		goto bk
	}
	Q = V
	p = x
	i = n
	b = cR
	goto d
bL:
	aB = az
	goto D
bK:
	cP = -1
	cQ = aA + 1
	if az != cQ {
		aA = cQ
		bm = bm + cP
		bn = bn + cP
		goto bJ
	}
	goto bL
bH:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = a7 | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = a7 | base.I64_extend_i32_u(f+8)
	Fn8594(m, 16778798, f+16, aD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	gF = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = gF | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = gF | base.I64_extend_i32_u(f+8)
	Fn8594(m, 16778798, f+16, aD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	gE = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = gE | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = gE | base.I64_extend_i32_u(f+8)
	Fn8594(m, 16778741, f+16, aD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = a8 | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = a8 | base.I64_extend_i32_u(g+8)
	Fn8594(m, 16778798, g+16, aE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	gH = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = gH | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = gH | base.I64_extend_i32_u(g+8)
	Fn8594(m, 16778798, g+16, aE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	gG = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = gG | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = gG | base.I64_extend_i32_u(g+8)
	Fn8594(m, 16778741, g+16, aE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	dn = bq + 16
	if aG<<4+-16 != dn {
		ai = ai + 1
		bq = dn
		goto a9
	}
	goto v
x:
	je = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(ak))) = jf
	aH = aj + 1
	goto y
h:
	dp = p << 4
	aI = dp + -16
	dq = i + dp
	if l1 != 0 {
		goto bM
	}
	if aI&16 == 0 {
		goto bN
	}
	bu = i
E:
	if aI == 0 {
		goto i
	}
	C = bu
bO:
	bv = C + 8
	du = *(*int32)(unsafe.Add(a, uint32(bv)))
	if uint32(du) <= uint32(b) {
		goto bP
	}
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(bv))) = bw
	*(*uint8)(unsafe.Add(a, uint32(C+12))) = uint8(bw)
	if b == bw {
		goto bQ
	}
	dv = *(*int32)(unsafe.Add(a, uint32(C+4)))
	base.MemoryCopy(m, dv, dv+(du-b), b)
bQ:
	*(*int32)(unsafe.Add(a, uint32(bv))) = b
bP:
	bx = C + 24
	dw = *(*int32)(unsafe.Add(a, uint32(bx)))
	if uint32(dw) <= uint32(b) {
		goto bR
	}
	by = 0
	*(*int32)(unsafe.Add(a, uint32(bx))) = by
	*(*uint8)(unsafe.Add(a, uint32(C+28))) = uint8(by)
	if b == by {
		goto bS
	}
	dx = *(*int32)(unsafe.Add(a, uint32(C+20)))
	base.MemoryCopy(m, dx, dx+(dw-b), b)
bS:
	*(*int32)(unsafe.Add(a, uint32(bx))) = b
bR:
	dy = C + 32
	if dy != dq {
		C = dy
		goto bO
	}
i:
	dK = 2
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aK) < uint32(dK) {
		goto F
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	al = dK
	bz = 0
bT:
	D = dL + bz
	dM = *(*int32)(unsafe.Add(a, uint32(D+24)))
	hv = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if dM != hv {
		goto G
	}
	dN = *(*int32)(unsafe.Add(a, uint32(D+20)))
	hw = *(*int32)(unsafe.Add(a, uint32(D+4)))
	hx = Fn12675(m, dN, hw, dM)
	a = m.M
	if hx != 0 {
		goto G
	}
	dO = D + 28
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(dO))))
	dP = D + 12
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(dP))))
	if hy == hz {
		goto bU
	}
	dQ = 0
	*(*uint8)(unsafe.Add(a, uint32(dP))) = uint8(dQ)
	*(*uint8)(unsafe.Add(a, uint32(dO))) = uint8(dQ)
bU:
	dR = al + -1
	hA = *(*int32)(unsafe.Add(a, uint32(D+16)))
	if hA == 0 {
		goto bV
	}
	Fn12725(m, dN)
	a = m.M
bV:
	if uint32(aK) <= uint32(al+0) {
		d0 = dR
		goto bW
	}
	dS = aK - al
	E = D + 32
	am = dR
bX:
	dT = *(*int32)(unsafe.Add(a, uint32(E+8)))
	an = dL + am<<4
	hB = *(*int32)(unsafe.Add(a, uint32(an+-8)))
	if dT != hB {
		goto H
	}
	dU = *(*int32)(unsafe.Add(a, uint32(E+4)))
	hC = *(*int32)(unsafe.Add(a, uint32(an+-12)))
	hD = Fn12675(m, dU, hC, dT)
	a = m.M
	if hD != 0 {
		goto H
	}
	dV = E + 12
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(dV))))
	dW = an + -4
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(dW))))
	if hE == hF {
		goto bY
	}
	dX = 0
	*(*uint8)(unsafe.Add(a, uint32(dW))) = uint8(dX)
	*(*uint8)(unsafe.Add(a, uint32(dV))) = uint8(dX)
bY:
	hG = *(*int32)(unsafe.Add(a, uint32(E)))
	if hG == 0 {
		aL = am
		goto I
	}
	Fn12725(m, dU)
	a = m.M
	aL = am
I:
	dY = dS + -1
	if dY != 0 {
		dS = dY
		E = E + 16
		am = aL
		goto bX
	}
	d0 = aL
bW:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d0
F:
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d1 != -1 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 0
	goto k
aY:
	if 4 < uint32(b) {
		goto h
	}
	if uint32(b) < 2 {
		R = Q
		j = p
		goto b
	}
	if uint32(p) < 17 {
		R = Q
		j = p
		goto b
	}
	goto h
bM:
	dz = (int32(uint32(aI)>>4) + 1) & 3
	if dz == 0 {
		dE = i
		goto b0
	}
	aJ = i
	dA = dz << 4
b1:
	dB = aJ + 8
	hl = *(*int32)(unsafe.Add(a, uint32(dB)))
	if uint32(hl) <= uint32(b) {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = b
	hm = 0
	*(*uint8)(unsafe.Add(a, uint32(aJ+12))) = uint8(hm)
b2:
	dC = aJ + 16
	dD = dA + -16
	if dD != 0 {
		aJ = dC
		dA = dD
		goto b1
	}
	dE = dC
b0:
	if uint32(aI) < 48 {
		goto i
	}
	q = dE
b3:
	dF = q + 8
	hn = *(*int32)(unsafe.Add(a, uint32(dF)))
	if uint32(hn) <= uint32(b) {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = b
	ho = 0
	*(*uint8)(unsafe.Add(a, uint32(q+12))) = uint8(ho)
b4:
	dG = q + 24
	hp = *(*int32)(unsafe.Add(a, uint32(dG)))
	if uint32(hp) <= uint32(b) {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = b
	hq = 0
	*(*uint8)(unsafe.Add(a, uint32(q+28))) = uint8(hq)
b5:
	dH = q + 40
	hr = *(*int32)(unsafe.Add(a, uint32(dH)))
	if uint32(hr) <= uint32(b) {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = b
	hs = 0
	*(*uint8)(unsafe.Add(a, uint32(q+44))) = uint8(hs)
b6:
	dI = q + 56
	ht = *(*int32)(unsafe.Add(a, uint32(dI)))
	if uint32(ht) <= uint32(b) {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = b
	hu = 0
	*(*uint8)(unsafe.Add(a, uint32(q+60))) = uint8(hu)
b7:
	dJ = q + 64
	if dJ != dq {
		q = dJ
		goto b3
	}
	goto i
bN:
	dr = i + 16
	ds = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(ds) <= uint32(b) {
		bu = dr
		goto E
	}
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bt
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(bt)
	if b == bt {
		goto b8
	}
	dt = *(*int32)(unsafe.Add(a, uint32(i)+4))
	base.MemoryCopy(m, dt, dt+(ds-b), b)
b8:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b
	bu = dr
	goto E
G:
	dZ = bz + 16
	if aK<<4+-16 != dZ {
		al = al + 1
		bz = dZ
		goto bT
	}
	goto F
H:
	jg = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(an))) = jh
	aL = am + 1
	goto I
bZ:
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = d2
	bA = 1
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = bA
	if d2 != bA {
		goto k
	}
	R = d1
	j = bA
	goto b
ac:
	d3 = 4
	bD = w + d3
	if j == 0 {
		bF = d3
		goto J
	}
	d4 = j << 4
	aM = Fn12722(m, d4)
	a = m.M
	if aM == 0 {
		goto b9
	}
	ao = l
	aN = 0
	d5 = j
ca:
	if j<<4 == aN {
		bF = aM
		goto J
	}
	S = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if S != 0 {
		goto cb
	}
	bE = 1
K:
	aP = aM + aN
	*(*int32)(unsafe.Add(a, uint32(aP))) = S
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+12)))
	*(*uint8)(unsafe.Add(a, uint32(aP+12))) = uint8(hJ)
	*(*int32)(unsafe.Add(a, uint32(aP+8))) = S
	*(*int32)(unsafe.Add(a, uint32(aP+4))) = bE
	d6 = 16
	d7 = d5 + -1
	if d7 != 0 {
		ao = ao + d6
		aN = aN + d6
		d5 = d7
		goto ca
	}
	bF = aM
J:
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(bD))) = j
	ji = *(*int64)(unsafe.Add(a, uint32(w)+8))
	hK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ap = hK
	cq = ji
	goto ad
cc:
	Fn8633(m, 1, S)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	Fn8633(m, 4, d4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cb:
	hI = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	aO = Fn12722(m, S)
	a = m.M
	if aO == 0 {
		goto cc
	}
	if S == 0 {
		bE = aO
		goto K
	}
	base.MemoryCopy(m, aO, hI, S)
	bE = aO
	goto K
ae:
	em = (int32(uint32(d9)>>4) + 1) & 3
	if em == 0 {
		er = l
		goto cd
	}
	aQ = l
	en = em << 4
ce:
	eo = aQ + 8
	hR = *(*int32)(unsafe.Add(a, uint32(eo)))
	if uint32(hR) < 6 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(eo))) = 5
	hS = 0
	*(*uint8)(unsafe.Add(a, uint32(aQ+12))) = uint8(hS)
cf:
	ep = aQ + 16
	eq = en + -16
	if eq != 0 {
		aQ = ep
		en = eq
		goto ce
	}
	er = ep
cd:
	r = er
cg:
	es = r + 8
	hT = *(*int32)(unsafe.Add(a, uint32(es)))
	if uint32(hT) < 6 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = 5
	hU = 0
	*(*uint8)(unsafe.Add(a, uint32(r+12))) = uint8(hU)
ch:
	et = r + 24
	hV = *(*int32)(unsafe.Add(a, uint32(et)))
	if uint32(hV) < 6 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = 5
	hW = 0
	*(*uint8)(unsafe.Add(a, uint32(r+28))) = uint8(hW)
ci:
	eu = r + 40
	hX = *(*int32)(unsafe.Add(a, uint32(eu)))
	if uint32(hX) < 6 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(eu))) = 5
	hY = 0
	*(*uint8)(unsafe.Add(a, uint32(r+44))) = uint8(hY)
cj:
	ev = r + 56
	hZ = *(*int32)(unsafe.Add(a, uint32(ev)))
	if uint32(hZ) < 6 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = 5
	h0 = 0
	*(*uint8)(unsafe.Add(a, uint32(r+60))) = uint8(h0)
ck:
	ew = r + 64
	if ew != ea {
		r = ew
		goto cg
	}
	Fn12184(m, l0)
	a = m.M
	h1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	aR = h1
	goto aj
af:
	eb = l + 16
	ec = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(ec) < 6 {
		bH = eb
		goto m
	}
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ed
	*(*uint8)(unsafe.Add(a, uint32(l)+12)) = uint8(ed)
	bG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ee = bG + ec + -5
	hL = *(*int32)(unsafe.Add(a, uint32(ee)))
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(ee)+4)))
	*(*uint8)(unsafe.Add(a, uint32(bG)+4)) = uint8(hM)
	*(*int32)(unsafe.Add(a, uint32(bG))) = hL
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 5
	bH = eb
	goto m
ak:
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eL = (int32(uint32(ey)>>4) + 1) & 3
	if eL == 0 {
		eQ = bR
		goto cl
	}
	aS = bR
	eM = eL << 4
cm:
	eN = aS + 8
	h5 = *(*int32)(unsafe.Add(a, uint32(eN)))
	if uint32(h5) < 5 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(eN))) = 4
	h6 = 0
	*(*uint8)(unsafe.Add(a, uint32(aS+12))) = uint8(h6)
cn:
	eO = aS + 16
	eP = eM + -16
	if eP != 0 {
		aS = eO
		eM = eP
		goto cm
	}
	eQ = eO
cl:
	s = eQ
co:
	eR = s + 8
	h7 = *(*int32)(unsafe.Add(a, uint32(eR)))
	if uint32(h7) < 5 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(eR))) = 4
	h8 = 0
	*(*uint8)(unsafe.Add(a, uint32(s+12))) = uint8(h8)
cp:
	eS = s + 24
	h9 = *(*int32)(unsafe.Add(a, uint32(eS)))
	if uint32(h9) < 5 {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = 4
	ia = 0
	*(*uint8)(unsafe.Add(a, uint32(s+28))) = uint8(ia)
cq:
	eT = s + 40
	ib = *(*int32)(unsafe.Add(a, uint32(eT)))
	if uint32(ib) < 5 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(eT))) = 4
	ic = 0
	*(*uint8)(unsafe.Add(a, uint32(s+44))) = uint8(ic)
cr:
	eU = s + 56
	id = *(*int32)(unsafe.Add(a, uint32(eU)))
	if uint32(id) < 5 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(eU))) = 4
	ie = 0
	*(*uint8)(unsafe.Add(a, uint32(s+60))) = uint8(ie)
cs:
	eV = s + 64
	if eV != bR+bN {
		s = eV
		goto co
	}
	Fn12184(m, l0)
	a = m.M
	ig = *(*int32)(unsafe.Add(a, uint32(l0)))
	aT = ig
	goto ao
ap:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e9 = (int32(uint32(eX)>>4) + 1) & 3
	if e9 == 0 {
		fe = b0
		goto ct
	}
	aU = b0
	fa = e9 << 4
cu:
	fb = aU + 8
	in = *(*int32)(unsafe.Add(a, uint32(fb)))
	if uint32(in) < 4 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(fb))) = 3
	io = 0
	*(*uint8)(unsafe.Add(a, uint32(aU+12))) = uint8(io)
cv:
	fc = aU + 16
	fd = fa + -16
	if fd != 0 {
		aU = fc
		fa = fd
		goto cu
	}
	fe = fc
ct:
	t = fe
cw:
	ff = t + 8
	ip = *(*int32)(unsafe.Add(a, uint32(ff)))
	if uint32(ip) < 4 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(ff))) = 3
	iq = 0
	*(*uint8)(unsafe.Add(a, uint32(t+12))) = uint8(iq)
cx:
	fg = t + 24
	ir = *(*int32)(unsafe.Add(a, uint32(fg)))
	if uint32(ir) < 4 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(fg))) = 3
	is = 0
	*(*uint8)(unsafe.Add(a, uint32(t+28))) = uint8(is)
cy:
	fh = t + 40
	it = *(*int32)(unsafe.Add(a, uint32(fh)))
	if uint32(it) < 4 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(fh))) = 3
	iu = 0
	*(*uint8)(unsafe.Add(a, uint32(t+44))) = uint8(iu)
cz:
	fi = t + 56
	iv = *(*int32)(unsafe.Add(a, uint32(fi)))
	if uint32(iv) < 4 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(fi))) = 3
	iw = 0
	*(*uint8)(unsafe.Add(a, uint32(t+60))) = uint8(iw)
cA:
	fj = t + 64
	if fj != b0+bT {
		t = fj
		goto cw
	}
	Fn12184(m, l0)
	a = m.M
	ix = *(*int32)(unsafe.Add(a, uint32(l0)))
	aV = ix
	goto at
au:
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fx = (int32(uint32(fl)>>4) + 1) & 3
	if fx == 0 {
		fC = b6
		goto cB
	}
	aW = b6
	fy = fx << 4
cC:
	fz = aW + 8
	iB = *(*int32)(unsafe.Add(a, uint32(fz)))
	if uint32(iB) < 3 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(fz))) = 2
	iC = 0
	*(*uint8)(unsafe.Add(a, uint32(aW+12))) = uint8(iC)
cD:
	fA = aW + 16
	fB = fy + -16
	if fB != 0 {
		aW = fA
		fy = fB
		goto cC
	}
	fC = fA
cB:
	u = fC
cE:
	fD = u + 8
	iD = *(*int32)(unsafe.Add(a, uint32(fD)))
	if uint32(iD) < 3 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(fD))) = 2
	iE = 0
	*(*uint8)(unsafe.Add(a, uint32(u+12))) = uint8(iE)
cF:
	fE = u + 24
	iF = *(*int32)(unsafe.Add(a, uint32(fE)))
	if uint32(iF) < 3 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(fE))) = 2
	iG = 0
	*(*uint8)(unsafe.Add(a, uint32(u+28))) = uint8(iG)
cG:
	fF = u + 40
	iH = *(*int32)(unsafe.Add(a, uint32(fF)))
	if uint32(iH) < 3 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(fF))) = 2
	iI = 0
	*(*uint8)(unsafe.Add(a, uint32(u+44))) = uint8(iI)
cH:
	fG = u + 56
	iJ = *(*int32)(unsafe.Add(a, uint32(fG)))
	if uint32(iJ) < 3 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(fG))) = 2
	iK = 0
	*(*uint8)(unsafe.Add(a, uint32(u+60))) = uint8(iK)
cI:
	fH = u + 64
	if fH != b6+b2 {
		u = fH
		goto cE
	}
	Fn12184(m, l0)
	a = m.M
	iL = *(*int32)(unsafe.Add(a, uint32(l0)))
	aX = iL
	goto ay
az:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fV = (int32(uint32(fJ)>>4) + 1) & 3
	if fV == 0 {
		f0 = cc
		goto cJ
	}
	aY = cc
	fW = fV << 4
cK:
	fX = aY + 8
	iP = *(*int32)(unsafe.Add(a, uint32(fX)))
	if uint32(iP) < 2 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(fX))) = 1
	iQ = 0
	*(*uint8)(unsafe.Add(a, uint32(aY+12))) = uint8(iQ)
cL:
	fY = aY + 16
	fZ = fW + -16
	if fZ != 0 {
		aY = fY
		fW = fZ
		goto cK
	}
	f0 = fY
cJ:
	v = f0
cM:
	f1 = v + 8
	iR = *(*int32)(unsafe.Add(a, uint32(f1)))
	if uint32(iR) < 2 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(f1))) = 1
	iS = 0
	*(*uint8)(unsafe.Add(a, uint32(v+12))) = uint8(iS)
cN:
	f2 = v + 24
	iT = *(*int32)(unsafe.Add(a, uint32(f2)))
	if uint32(iT) < 2 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(f2))) = 1
	iU = 0
	*(*uint8)(unsafe.Add(a, uint32(v+28))) = uint8(iU)
cO:
	f3 = v + 40
	iV = *(*int32)(unsafe.Add(a, uint32(f3)))
	if uint32(iV) < 2 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(f3))) = 1
	iW = 0
	*(*uint8)(unsafe.Add(a, uint32(v+44))) = uint8(iW)
cP:
	f4 = v + 56
	iX = *(*int32)(unsafe.Add(a, uint32(f4)))
	if uint32(iX) < 2 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(f4))) = 1
	iY = 0
	*(*uint8)(unsafe.Add(a, uint32(v+60))) = uint8(iY)
cQ:
	f5 = v + 64
	if f5 != cc+b8 {
		v = f5
		goto cM
	}
	Fn12184(m, l0)
	a = m.M
	iZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	aZ = iZ
	goto l
r:
	a0 = cd
	f9 = T
cR:
	i5 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if i5 != 0 {
		i6 = *(*int32)(unsafe.Add(a, uint32(a0+4)))
		Fn12726(m, i6)
		a = m.M
	}
	ga = f9 + -1
	if ga != 0 {
		a0 = a0 + 16
		f9 = ga
		goto cR
	}
	if X != 0 {
		Fn12726(m, cd)
		a = m.M
	}
	gb = -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = gb
	y = gb
	goto c
aF:
	i2 = *(*int32)(unsafe.Add(a, uint32(f7+4)))
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(i2))))
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(i3)+uint32(_consts[96]))))
	if 249 < uint32(i4) {
		goto r
	}
	goto aG
u:
	if ap == -1 {
		goto a
	}
	if gI == 0 {
		goto cS
	}
	a4 = cf
	gw = gc
cT:
	jb = *(*int32)(unsafe.Add(a, uint32(a4)))
	if jb != 0 {
		jc = *(*int32)(unsafe.Add(a, uint32(a4+4)))
		Fn12726(m, jc)
		a = m.M
	}
	gx = gw + -1
	if gx != 0 {
		a4 = a4 + 16
		gw = gx
		goto cT
	}
cS:
	if ap == 0 {
		goto a
	}
	Fn12726(m, cf)
	a = m.M
	goto a
s:
	if y == 0 {
		goto g
	}
	Fn12726(m, U)
	a = m.M
	goto g
t:
	a3 = U
	gu = Y
cU:
	i9 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if i9 != 0 {
		ja = *(*int32)(unsafe.Add(a, uint32(a3+4)))
		Fn12726(m, ja)
		a = m.M
	}
	gv = gu + -1
	if gv != 0 {
		a3 = a3 + 16
		gu = gv
		goto cU
	}
	goto s
aH:
	if 2 < uint32(cg) {
		goto u
	}
	goto t
aK:
	cj = ci
	goto aL
aM:
	ck = cj
	goto aN
aO:
	cl = ck
	goto aP
aQ:
	a1 = cl
	goto aR
aU:
	cp = cn
	goto aV
}
func Fn12280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var du, f3, b, p, aC, f4, dv, bV, f5, dw, f6, f, h, f7, N, f8 int32
	var dx, f9, ga, q, dy, dz, aD, gb, bW, ap, gc, bh, gd, c, aq, aE int32
	var aF, dA, ge, gf, gg, bX, dB, dC, gh, O, bY, dD, dE, gi, dF, dG int32
	var bZ, b0, gj, gk, gl, gm, gn, b1, gp, gq, dH, gr, gs, bi, dI, r int32
	var bj, bk, aG, aH, gt, dJ, b2, gu, dK, gv, aI, z, bl, dL, dM, b3 int32
	var b4, b5, b6, dN, gw, b7, dO, dP, gx, P, b8, dQ, dR, gy, dS, dT int32
	var b9, ca, gz, gA, gB, gC, gD, cb, dU, gE, cc, dV, gF, gG, dW, gH int32
	var s, aJ, gI, dX, cd, gJ, dY, gK, A, Q, dZ, aK, bm, t, aL, gL int32
	var d0, ce, gM, d1, gN, B, R, aM, C, u, aN, gO, d2, cf, gP, d3 int32
	var gQ, aO, S, aP, ar, d4, d5, D, gR, bn, cg, gS, gT, gU, ch, i int32
	var gV, bo, d6, gW, T, ci, d7, d8, gX, d9, ea, cj, ck, gY, gZ, g0 int32
	var g1, g2, eb, g3, g4, g5, g6, g7, ec, U, g8, bp, cl, g9, ha, cm int32
	var ed, ee, hb, V, cn, ef, eg, hc, eh, ei, co, cp, hd, he, hf, hg int32
	var hh, cq, hi, cr, ej, hj, hk, ek, hl, hm, hn, ho, hp, el, hq, hr int32
	var em, hs, j, cs, ht, bq, en, hu, W, ct, eo, ep, hv, eq, er, cu int32
	var cv, hw, hx, hy, hz, hA, es, br, hB, cw, cx, et, eu, hC, hD, hE int32
	var hF, hG, bs, hH, cy, cz, ev, hI, hJ, hK, ew, X, hL, bt, cA, hM int32
	var k, cB, cC, hN, bu, ex, hO, Y, cD, ey, ez, hP, eA, eB, cE, cF int32
	var hQ, hR, hS, hT, hU, eC, eD, bv, hV, cG, cH, cI, as, d, cJ, hW int32
	var eE, hX, hY, hZ, aQ, g, Z, h0, eF, eG, eH, h1, bw, h2, l, h3 int32
	var eI, h4, h5, h6, h7, eJ, eK, h8, h9, ia, ib, ic, id, ie, ig, ih int32
	var E, aR, e, aa, ii, ij, ik, cK, bx, cL, by, eL, v, aS, il, eM int32
	var at, im, eN, in, ab, F, aT, cM, cN, cO, bz, bA, io, au, G, av int32
	var aw, bB, ip, eO, eP, eQ, eR, eS, iq, ir, bC, aU, aV, eT, cP, eU int32
	var aW, bD, bE, bF, ax, cQ, cR, cS, cT, cU, cV, cW, aX, aY, aZ, a0 int32
	var a1, a2, ay, eV, is, bG, it, ac, cX, eW, eX, iu, eY, eZ, cY, cZ int32
	var iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, n, e0, iF, iG, e1, e2 int32
	var iH, iI, iJ, iK, iL, e3, iM, iN, a3, bH, bI, iO, e4, iP, iQ, e5 int32
	var e6, e7, o, e8, e9, fa, fb, iR, a4, fc, fd, c0, fe, ff, iS, iT int32
	var bJ, iU, iV, c1, c2, a5, ad, bK, bL, c3, fg, fh, c4, fi, iW, iX int32
	var iY, iZ, i0, i1, i2, c5, fj, fk, i3, ae, c6, fl, fm, i4, fn, fo int32
	var c7, c8, i5, i6, i7, i8, i9, c9, a6, fp, ja, fq, jb, jc, w, a7 int32
	var jd, fr, da, je, fs, jf, H, af, ft, a8, bM, x, a9, jg, fu, db int32
	var jh, fv, ji, I, ag, ba, J, y, bb, jj, fw, dc, jk, fx, jl, bc int32
	var ah, bd, az, fy, fz, K, fA, jm, jn, be, dd, ai, jo, fB, bN, bO int32
	var aA, aj, jp, jq, fC, fD, fE, fF, jr, de, df, fG, dg, bP, js, jt int32
	var ju, fH, bQ, bR, ak, L, jv, bf, bS, jw, al, dh, fI, fJ, jx, fK int32
	var fL, di, dj, jy, jz, jA, jB, jC, jD, fM, dk, jE, fN, jF, am, dl int32
	var fO, fP, jG, fQ, fR, dm, dn, jH, jI, jJ, jK, jL, do, jM, jN, jO int32
	var jP, aB, jQ, bT, fS, jR, an, dp, fT, fU, jS, fV, fW, dq, dr, jT int32
	var jU, jV, jW, jX, bU, jY, ds, fX, ao, bg, fY, fZ, dt, f0, jZ, j0 int32
	var f1, j1, j2, j3, j4, j5, j6 int32
	var j7, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, km int64
	var kn, ko, kp, kq, kr, ks, kt, ku, kv, kw, f2, kx, ky, kz, kA, kB int64
	var kC, kD, kE int64
	du = 0
	f3 = m.G0
	b = f3 - 144
	m.G0 = b
	if l2 == l3 {
		goto P
	}
	p = l2
aF:
	aC = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	if aC <= -1 {
		goto aG
	}
	f = p + 1
	h = aC & 255
l:
	switch h + -9 {
	case 0, 1, 4:
		goto aH
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37:
		goto Q
	case 38:
		goto aI
	default:
	}
	if h != 92 {
		goto Q
	}
aI:
	dx = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if dx == 0 {
		goto R
	}
	if h != 92 {
		goto R
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+20))
	m.T0[ga].(func(*base.Module, int32, int32))(m, dx, 0)
	a = m.M
R:
	if f == l3 {
		goto f
	}
	q = f
	dy = du
	dz = du
aJ:
	aD = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	if aD <= -1 {
		goto aK
	}
	c = q + 1
	aq = aD & 255
	aE = dy
	aF = dz
m:
	switch aq + -9 {
	case 0, 1, 4:
		goto aL
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37:
		goto f
	case 38:
		goto aM
	default:
	}
	if aq != 92 {
		goto f
	}
aM:
	dA = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if dA == 0 {
		goto S
	}
	if aq != 92 {
		goto S
	}
	ge = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+20))
	m.T0[gf].(func(*base.Module, int32, int32))(m, dA, 0)
	a = m.M
S:
	gg = *(*int32)(unsafe.Add(a, uint32(l1)))
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 6 < uint32(gg-bX) {
		b1 = bX
		goto T
	}
	dB = 7
	dC = 1
	gh = m.G0
	O = gh - 16
	m.G0 = O
	bY = dB + bX
	if uint32(dB) <= uint32(bY) {
		goto aN
	}
	dD = 0
	Fn8633(m, dD, dD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 144
	return
d:
	j5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j5 == 0 {
		goto a
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn12726(m, j6)
	a = m.M
	goto a
f:
	i2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 6 < uint32(i2-c5) {
		c9 = c5
		goto U
	}
	fj = 7
	fk = 1
	i3 = m.G0
	ae = i3 - 16
	m.G0 = ae
	c6 = fj + c5
	if uint32(fj) <= uint32(c6) {
		goto aO
	}
	fl = 0
	Fn8633(m, fl, fl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+128)))
	if iR == 0 {
		goto aP
	}
	fh = e8
	c4 = o
aQ:
	Fn12294(m, b+72, l1, 0, 4, e9, e6)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if fi != 2 {
		goto aR
	}
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(iW)
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bF
	*(*uint16)(unsafe.Add(a, uint32(b)+74)) = uint16(ax)
	*(*uint8)(unsafe.Add(a, uint32(b)+73)) = uint8(eT)
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(cP)
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = base.I64_extend_i32_u(int32(5031))<<32 | base.I64_extend_i32_u(b+72)
	iD = Fn8682(m, l1, 20107028, 16780778, b+128)
	a = m.M
	if iD == 0 {
		goto aS
	}
	iE = m.G0
	n = iE - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(n))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 20105892
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = b + 143
	f2 = 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(f2)%64) | base.I64_extend_i32_u(n+8)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(f2)%64) | base.I64_extend_i32_u(n)
	Fn8594(m, 16780435, n+16, 20105908)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eV = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+128)) = uint8(eV)
	is = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ay != is {
		goto W
	}
	bG = 1
	it = m.G0
	ac = it - 16
	m.G0 = ac
	cX = bG + ay
	if uint32(bG) <= uint32(cX) {
		goto aT
	}
	eW = 0
	Fn8633(m, eW, eW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn12726(m, cT)
	a = m.M
	aX = cQ
	aY = cR
	aZ = cS
	a0 = cU
	a1 = cV
	a2 = cW
	goto e
p:
	if av == -2 {
		eU = G
		goto aU
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bC == 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = av
	Fn12287(m, b+72, b+128)
	a = m.M
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+73)))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if cP != 255 {
		goto aW
	}
	eU = eT
aU:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(eU)
	goto d
X:
	Fn11158(m, c, bi, 0, e, 20106328)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	iq = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ir = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aX = eP
	aY = iq
	aZ = eQ
	a0 = ir
	a1 = eR
	a2 = eS
	goto e
q:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	if E&1 == 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 4294967296
	Fn12285(m, b+72, b+128, aa)
	a = m.M
	ii = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ij = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ik = *(*int32)(unsafe.Add(a, uint32(b)+72))
	au = aR
	G = ij
	av = ik
	aw = aa
	bB = ii
Z:
	if bB != 2 {
		bC = bB
		goto p
	}
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if uint32((ip&223+-65)&255) <= 25 {
		goto aY
	}
	bC = 2
	goto p
r:
	as = cH + cG
	*(*int32)(unsafe.Add(a, uint32(cI))) = as
	d = *(*int32)(unsafe.Add(a, uint32(l4)+48))
	if as == d {
		goto s
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if d == 0 {
		goto aZ
	}
	if uint32(as) <= uint32(d) {
		goto aa
	}
	hW = int32(*(*int8)(unsafe.Add(a, uint32(cJ+d))))
	if hW < -64 {
		goto aa
	}
aZ:
	if as-d != 2 {
		goto ab
	}
	eE = cJ + d
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(eE))))
	if 25 < uint32((hX&223+-65)&255) {
		goto ab
	}
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+1)))
	if hY == 58 {
		goto s
	}
ab:
	hZ = m.G0
	aQ = hZ - 16
	m.G0 = aQ
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(g) <= uint32(d) {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if d == 0 {
		goto a0
	}
	h0 = int32(*(*int8)(unsafe.Add(a, uint32(Z+d))))
	if h0 <= -65 {
		goto a1
	}
a0:
	eF = Z + d
	eG = g - d
	eH = eG
a2:
	Fn11171(m, aQ+8, 47, eF, eH)
	a = m.M
	h1 = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if h1 != 1 {
		goto ac
	}
	bw = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(eF+bw))))
	if h2 == 47 {
		goto a3
	}
	if uint32(eG) < uint32(bw) {
		goto ac
	}
	eH = bw
	goto a2
ad:
	if k == 0 {
		cG = k
		cH = bv
		cI = cC
		goto r
	}
	hV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, hV+bv, cB, k)
	cG = k
	cH = bv
	cI = cC
	goto r
ae:
	cG = 0
	cH = eC
	cI = eD
	goto r
t:
	cC = l1 + 8
	hN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(k) <= uint32(hN-bu) {
		goto a4
	}
	ex = 1
	hO = m.G0
	Y = hO - 16
	m.G0 = Y
	cD = k + bu
	if uint32(k) <= uint32(cD) {
		goto a5
	}
	ey = 0
	Fn8633(m, ey, ey)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	X = *(*int32)(unsafe.Add(a, uint32(ew)))
	if X != 0 {
		goto a6
	}
	hL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eC = hL
	eD = l1 + 8
	goto ae
ag:
	Fn11158(m, bn, cg, 0, N, 20105636)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	ev = cz + cy
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ev
	kl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = kl
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ev
	km = *(*int64)(unsafe.Add(a, uint32(l4)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(l4)+60))
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = kn
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+68)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(hI)
	hJ = *(*int32)(unsafe.Add(a, uint32(l4)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = hJ
	ko = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(l4)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(l4)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = kq
	hK = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = hK
	goto a
ah:
	if i == 0 {
		cy = i
		cz = bs
		goto u
	}
	hH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, hH+bs, ch, i)
	cy = i
	cz = bs
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cx + cw
	et = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	Fn12294(m, b+72, l1, 0, et, l2, l3)
	a = m.M
	eu = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if eu != 2 {
		goto a7
	}
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(hC)
	goto d
ai:
	if j == 0 {
		cw = j
		cx = br
		goto v
	}
	hB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, hB+br, cs, j)
	cw = j
	cx = br
	goto v
aj:
	cw = 0
	cx = es
	goto v
w:
	ht = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(j) <= uint32(ht-bq) {
		goto a8
	}
	en = 1
	hu = m.G0
	W = hu - 16
	m.G0 = W
	ct = j + bq
	if uint32(j) <= uint32(ct) {
		goto a9
	}
	eo = 0
	Fn8633(m, eo, eo)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	kd = *(*int64)(unsafe.Add(a, uint32(b)+76))
	hr = *(*int32)(unsafe.Add(a, uint32(b)+84))
	em = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(em)
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 30064771079
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 30064771076
	*(*uint16)(unsafe.Add(a, uint32(l0)+28)) = uint16(em)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = hr
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = kd
	*(*int32)(unsafe.Add(a, uint32(l0))) = dW
	hs = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = hs
	ke = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ke
	goto a
bb:
	kb = *(*int64)(unsafe.Add(a, uint32(b)+76))
	hp = *(*int32)(unsafe.Add(a, uint32(b)+84))
	el = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(el)
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 30064771079
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 30064771076
	*(*uint16)(unsafe.Add(a, uint32(l0)+28)) = uint16(el)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = hp
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = kb
	*(*int32)(unsafe.Add(a, uint32(l0))) = ek
	hq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = hq
	kc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = kc
	goto a
bc:
	hm = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if hm == 0 {
		goto bd
	}
	ew = l4 + 12
	goto af
be:
	ha = *(*int32)(unsafe.Add(a, uint32(l1)))
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 7 < uint32(ha-cm) {
		cq = cm
		goto ak
	}
	ed = 8
	ee = 1
	hb = m.G0
	V = hb - 16
	m.G0 = V
	cn = ed + cm
	if uint32(ed) <= uint32(cn) {
		goto bf
	}
	ef = 0
	Fn8633(m, ef, ef)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	g4 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if g4 != 0 {
		goto bh
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if g5 == 0 {
		goto bi
	}
	ec = l4 + 12
bj:
	U = *(*int32)(unsafe.Add(a, uint32(ec)))
	if U != 0 {
		goto bk
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	es = g8
	goto aj
bl:
	g3 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g3
	j7 = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ka
	Fn12275(m, l0, b+72, l4, l2, l3)
	a = m.M
	goto a
al:
	cy = 0
	cz = eb
	goto u
x:
	gV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(i) <= uint32(gV-bo) {
		goto bm
	}
	d6 = 1
	gW = m.G0
	T = gW - 16
	m.G0 = T
	ci = i + bo
	if uint32(i) <= uint32(ci) {
		goto bn
	}
	d7 = 0
	Fn8633(m, d7, d7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	gT = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	gU = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	ch = gU
	i = gT
	goto x
bp:
	bn = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	cg = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	if uint32(N) < uint32(cg) {
		goto bq
	}
	if N == cg {
		ch = bn
		i = N
		goto x
	}
	goto ag
br:
	if h == 35 {
		goto bl
	}
	if h == 63 {
		goto bg
	}
	if l2 == l3 {
		dZ = l2
		goto bs
	}
	s = l2
bt:
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if aJ <= -1 {
		goto bu
	}
	A = s + 1
	Q = aJ & 255
y:
	if 13 < uint32(Q) {
		aK = A
		bm = Q
		goto am
	}
	if int32(1)<<(uint(Q)%32)&9728 == 0 {
		aK = A
		bm = Q
		goto am
	}
	if A != l3 {
		s = A
		goto bt
	}
	dZ = A
bs:
	aK = dZ
	bm = -1
am:
	if aK == l3 {
		aM = aK
		C = -1
		goto z
	}
	t = aK
bv:
	aL = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	if aL <= -1 {
		goto bw
	}
	B = t + 1
	R = aL & 255
A:
	if 13 < uint32(R) {
		aM = B
		C = R
		goto z
	}
	if int32(1)<<(uint(R)%32)&9728 == 0 {
		aM = B
		C = R
		goto z
	}
	if B != l3 {
		t = B
		goto bv
	}
	aM = B
	C = -1
z:
	if aM == l3 {
		aP = -1
		goto B
	}
	u = aM
bx:
	aN = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	if aN <= -1 {
		goto by
	}
	aO = u + 1
	S = aN & 255
C:
	if 13 < uint32(S) {
		aP = S
		goto B
	}
	if int32(1)<<(uint(S)%32)&9728 == 0 {
		aP = S
		goto B
	}
	if aO != l3 {
		u = aO
		goto bx
	}
	aP = -1
B:
	ar = 0
	if bm == -1 {
		D = ar
		goto b
	}
	if C == -1 {
		D = ar
		goto b
	}
	d4 = bm&-33 + -65
	if aP == -1 {
		goto bz
	}
	if 26 <= uint32(d4) {
		D = ar
		goto b
	}
	if C == 124 {
		goto bA
	}
	if C != 58 {
		D = ar
		goto b
	}
bA:
	d5 = aP + -35
	if 58 <= uint32(d5) {
		D = ar
		goto b
	}
	D = base.I32_wrap_i64(int64(base.Ui64(int64(144115188344295425)) >> (uint(base.I64_extend_i32_u(d5)) % 64)))
b:
	if D&1 != 0 {
		goto be
	}
	gR = *(*int32)(unsafe.Add(a, uint32(l4)))
	if gR == 0 {
		goto bc
	}
	ew = l4 + 4
	goto af
an:
	gw = *(*int32)(unsafe.Add(a, uint32(l1)))
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 7 < uint32(gw-b7) {
		cb = b7
		goto ao
	}
	dO = 8
	dP = 1
	gx = m.G0
	P = gx - 16
	m.G0 = P
	b8 = dO + b7
	if uint32(dO) <= uint32(b8) {
		goto bB
	}
	dQ = 0
	Fn8633(m, dQ, dQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	if l4 != 0 {
		goto br
	}
	goto an
P:
	if l4 == 0 {
		goto an
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if f7 != 1 {
		goto bo
	}
	N = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if N != 0 {
		goto bp
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eb = f8
	goto al
aG:
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	dv = f4 & 63
	bV = aC & 31
	if !(4294967263 < uint32(aC)) {
		f = p + 2
		h = bV<<6 | dv
		goto l
	}
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	dw = dv<<6 | f5&63
	if !(4294967280 <= uint32(aC)) {
		f = p + 3
		h = dw | bV<<12
		goto l
	}
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+3)))
	f = p + 4
	h = dw<<6 | f6&63 | bV<<18&1835008
	goto l
aH:
	if f != l3 {
		p = f
		goto aF
	}
	goto P
aK:
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	bW = gb & 63
	ap = aD & 31
	if !(4294967263 < uint32(aD)) {
		c = q + 2
		aq = ap<<6 | bW
		aE = bW
		aF = ap
		goto m
	}
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	bh = bW<<6 | gc&63
	if !(4294967280 <= uint32(aD)) {
		c = q + 3
		aq = bh | ap<<12
		aE = bh
		aF = ap
		goto m
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(q)+3)))
	c = q + 4
	aq = bh<<6 | gd&63 | ap<<18&1835008
	aE = bh
	aF = ap
	goto m
aL:
	if c != l3 {
		q = c
		dy = aE
		dz = aF
		goto aJ
	}
	goto f
T:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = b1 + 7
	gp = 0
	gq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dH = gq + b1
	gr = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, uint32(dH))) = gr
	gs = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, uint32(dH)+3)) = gs
	if l3 == c {
		goto bC
	}
	bi = l3 - c
	dI = 0
	r = c
	bj = gp
	bk = dI
	aG = dI
bD:
	aH = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	if aH <= -1 {
		goto bE
	}
	aI = r + 1
	z = aH & 255
D:
	bl = 1
	switch z + -9 {
	case 0, 1, 4:
		b4 = bl
		b5 = bl
		b6 = aG
		goto bF
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53:
		goto bG
	case 26, 38, 54:
		E = bj
		aR = bl
		e = bk
		aa = aG
		goto q
	default:
	}
	if z == 92 {
		E = bj
		aR = bl
		e = bk
		aa = aG
		goto q
	}
bG:
	dL = 1
	if uint32(z) < 128 {
		b3 = dL
		goto ap
	}
	if uint32(z) < 2048 {
		b3 = 2
		goto ap
	}
	if uint32(z) < 65536 {
		goto bH
	}
	dM = 4
bI:
	b3 = dM
ap:
	b4 = b3
	b5 = bj
	b6 = aG + dL
bF:
	dN = b4 + bk
	if aI != l3 {
		r = aI
		bj = b5
		bk = dN
		aG = b6
		goto bD
	}
	E = b5
	aR = b4
	e = dN
	aa = b6
	goto q
bJ:
	gn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b1 = gn
	goto T
aN:
	dE = *(*int32)(unsafe.Add(a, uint32(l1)))
	gi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dF = 8
	dG = dE << 1
	if uint32(bY) < uint32(dG) {
		goto bK
	}
	bZ = bY
bL:
	if uint32(bZ) < uint32(dF) {
		goto bM
	}
	b0 = bZ
bN:
	Fn12274(m, O+4, dE, gi, b0, dC, dC)
	a = m.M
	gj = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if gj != 1 {
		goto bO
	}
	gk = *(*int32)(unsafe.Add(a, uint32(O)+8))
	gl = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Fn8633(m, gk, gl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	bZ = dG
	goto bL
bM:
	b0 = dF
	goto bN
bO:
	gm = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b0
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = gm
	m.G0 = O + 16
	goto bJ
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	eP = l2
	eQ = l4
	eR = aE
	eS = aF
	goto Y
bE:
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	dJ = gt & 63
	b2 = aH & 31
	if !(4294967263 < uint32(aH)) {
		aI = r + 2
		z = b2<<6 | dJ
		goto D
	}
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	dK = dJ<<6 | gu&63
	if !(4294967280 <= uint32(aH)) {
		aI = r + 3
		z = dK | b2<<12
		goto D
	}
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(r)+3)))
	aI = r + 4
	z = dK<<6 | gv&63 | b2<<18&1835008
	goto D
bH:
	dM = 3
	goto bI
ao:
	dU = 8
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cb + dU
	gE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(gE+cb))) = 3399988171544226150
	cc = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(cc)
	dV = b + 72
	Fn12291(m, b+dU, l1, cc, dV, 7, l2, l3)
	a = m.M
	gF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn12294(m, dV, l1, cc, 4, gF, gG)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dW != 2 {
		goto ba
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(gH)
	goto d
bP:
	gD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cb = gD
	goto ao
bB:
	dR = *(*int32)(unsafe.Add(a, uint32(l1)))
	gy = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dS = 8
	dT = dR << 1
	if uint32(b8) < uint32(dT) {
		goto bQ
	}
	b9 = b8
bR:
	if uint32(b9) < uint32(dS) {
		goto bS
	}
	ca = b9
bT:
	Fn12274(m, P+4, dR, gy, ca, dP, dP)
	a = m.M
	gz = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if gz != 1 {
		goto bU
	}
	gA = *(*int32)(unsafe.Add(a, uint32(P)+8))
	gB = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Fn8633(m, gA, gB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	b9 = dT
	goto bR
bS:
	ca = dS
	goto bT
bU:
	gC = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ca
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = gC
	m.G0 = P + 16
	goto bP
bu:
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	dX = gI & 63
	cd = aJ & 31
	if !(4294967263 < uint32(aJ)) {
		A = s + 2
		Q = cd<<6 | dX
		goto y
	}
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	dY = dX<<6 | gJ&63
	if !(4294967280 <= uint32(aJ)) {
		A = s + 3
		Q = dY | cd<<12
		goto y
	}
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(s)+3)))
	A = s + 4
	Q = dY<<6 | gK&63 | cd<<18&1835008
	goto y
bw:
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	d0 = gL & 63
	ce = aL & 31
	if !(4294967263 < uint32(aL)) {
		B = t + 2
		R = ce<<6 | d0
		goto A
	}
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	d1 = d0<<6 | gM&63
	if !(4294967280 <= uint32(aL)) {
		B = t + 3
		R = d1 | ce<<12
		goto A
	}
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(t)+3)))
	B = t + 4
	R = d1<<6 | gN&63 | ce<<18&1835008
	goto A
by:
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	d2 = gO & 63
	cf = aN & 31
	if !(4294967263 < uint32(aN)) {
		aO = u + 2
		S = cf<<6 | d2
		goto C
	}
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	d3 = d2<<6 | gP&63
	if !(4294967280 <= uint32(aN)) {
		aO = u + 3
		S = d3 | cf<<12
		goto C
	}
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(u)+3)))
	aO = u + 4
	S = d3<<6 | gQ&63 | cf<<18&1835008
	goto C
bz:
	if 25 < uint32(d4) {
		D = ar
		goto b
	}
	D = base.B2i32(C == 58) | base.B2i32(C == 124)
	goto b
bq:
	gS = int32(*(*int8)(unsafe.Add(a, uint32(bn+N))))
	if gS <= -65 {
		goto ag
	}
	ch = bn
	i = N
	goto x
bm:
	if i != 0 {
		bs = bo
		goto ah
	}
	eb = bo
	goto al
bV:
	g2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bs = g2
	goto ah
bn:
	d8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	gX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d9 = 8
	ea = d8 << 1
	if uint32(ci) < uint32(ea) {
		goto bW
	}
	cj = ci
bX:
	if uint32(cj) < uint32(d9) {
		goto bY
	}
	ck = cj
bZ:
	Fn12274(m, T+4, d8, gX, ck, d6, d6)
	a = m.M
	gY = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if gY != 1 {
		goto b0
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(T)+8))
	g0 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	Fn8633(m, gZ, g0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	cj = ea
	goto bX
bY:
	ck = d9
	goto bZ
b0:
	g1 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ck
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = g1
	m.G0 = T + 16
	goto bV
bh:
	ec = l4 + 4
	goto bj
bi:
	g6 = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	g7 = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	j = g6
	cs = g7
	goto w
bk:
	bp = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	cl = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	if uint32(U) < uint32(cl) {
		goto b1
	}
	if U == cl {
		j = U
		cs = bp
		goto w
	}
b2:
	Fn11158(m, bp, cl, 0, U, 20105192)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	g9 = int32(*(*int8)(unsafe.Add(a, uint32(bp+U))))
	if -65 < g9 {
		j = U
		cs = bp
		goto w
	}
	goto b2
ak:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cq + 8
	hi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(hi+cq))) = 3399988171544226150
	cr = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(cr)
	ej = b + 72
	Fn12291(m, b+16, l1, cr, ej, 7, l2, l3)
	a = m.M
	hj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	hk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn12294(m, ej, l1, cr, 4, hj, hk)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ek != 2 {
		goto bb
	}
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(hl)
	goto d
b3:
	hh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cq = hh
	goto ak
bf:
	eg = *(*int32)(unsafe.Add(a, uint32(l1)))
	hc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eh = 8
	ei = eg << 1
	if uint32(cn) < uint32(ei) {
		goto b4
	}
	co = cn
b5:
	if uint32(co) < uint32(eh) {
		goto b6
	}
	cp = co
b7:
	Fn12274(m, V+4, eg, hc, cp, ee, ee)
	a = m.M
	hd = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if hd != 1 {
		goto b8
	}
	he = *(*int32)(unsafe.Add(a, uint32(V)+8))
	hf = *(*int32)(unsafe.Add(a, uint32(V)+12))
	Fn8633(m, he, hf)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	co = ei
	goto b5
b6:
	cp = eh
	goto b7
b8:
	hg = *(*int32)(unsafe.Add(a, uint32(V)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = cp
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = hg
	m.G0 = V + 16
	goto b3
bd:
	hn = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	ho = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	k = hn
	cB = ho
	goto t
a8:
	if j != 0 {
		br = bq
		goto ai
	}
	es = bq
	goto aj
b9:
	hA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	br = hA
	goto ai
a9:
	ep = *(*int32)(unsafe.Add(a, uint32(l1)))
	hv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eq = 8
	er = ep << 1
	if uint32(ct) < uint32(er) {
		goto ca
	}
	cu = ct
cb:
	if uint32(cu) < uint32(eq) {
		goto cc
	}
	cv = cu
cd:
	Fn12274(m, W+4, ep, hv, cv, en, en)
	a = m.M
	hw = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if hw != 1 {
		goto ce
	}
	hx = *(*int32)(unsafe.Add(a, uint32(W)+8))
	hy = *(*int32)(unsafe.Add(a, uint32(W)+12))
	Fn8633(m, hx, hy)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ca:
	cu = er
	goto cb
cc:
	cv = eq
	goto cd
ce:
	hz = *(*int32)(unsafe.Add(a, uint32(W)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = cv
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = hz
	m.G0 = W + 16
	goto b9
a7:
	kf = *(*int64)(unsafe.Add(a, uint32(b)+76))
	hD = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(l0))) = eu
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = hD
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = et
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = kf
	hE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = hE
	kg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(l4)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(l4)+60))
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = ki
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+68)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(hF)
	hG = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = hG
	kj = *(*int64)(unsafe.Add(a, uint32(l4)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(l4)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = kk
	goto a
a6:
	bt = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	cA = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	if uint32(X) < uint32(cA) {
		goto cf
	}
	if X == cA {
		k = X
		cB = bt
		goto t
	}
cg:
	Fn11158(m, bt, cA, 0, X, 20105192)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	hM = int32(*(*int8)(unsafe.Add(a, uint32(bt+X))))
	if -65 < hM {
		k = X
		cB = bt
		goto t
	}
	goto cg
a4:
	if k != 0 {
		bv = bu
		goto ad
	}
	eC = bu
	eD = cC
	goto ae
ch:
	hU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bv = hU
	goto ad
a5:
	ez = *(*int32)(unsafe.Add(a, uint32(l1)))
	hP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eA = 8
	eB = ez << 1
	if uint32(cD) < uint32(eB) {
		goto ci
	}
	cE = cD
cj:
	if uint32(cE) < uint32(eA) {
		goto ck
	}
	cF = cE
cl:
	Fn12274(m, Y+4, ez, hP, cF, ex, ex)
	a = m.M
	hQ = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if hQ != 1 {
		goto cm
	}
	hR = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	hS = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	Fn8633(m, hR, hS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	cE = eB
	goto cj
ck:
	cF = eA
	goto cl
cm:
	hT = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = cF
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = hT
	m.G0 = Y + 16
	goto ch
aa:
	Fn11158(m, cJ, as, d, as, 20105812)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	h7 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(h7)
	eJ = 0
	eK = b + 72
	Fn12291(m, b+24, l1, eJ, eK, d, l2, l3)
	a = m.M
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ia = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ia
	kr = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ku
	ib = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	ic = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	id = *(*int32)(unsafe.Add(a, uint32(l4)+40))
	ie = *(*int32)(unsafe.Add(a, uint32(l4)+44))
	ig = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+28)))
	ih = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+30)))
	Fn12279(m, l0, eK, eJ, ib, ic, id, ie, l4+52, ig, ih, d, h9, h8)
	a = m.M
	goto a
g:
	m.G0 = aQ + 16
	goto s
E:
	if uint32(g) < uint32(l) {
		goto g
	}
	if uint32(g) <= uint32(l) {
		goto aq
	}
	h6 = int32(*(*int8)(unsafe.Add(a, uint32(Z+l))))
	if -65 < h6 {
		goto aq
	}
	Fn8672(m, 20105404, 48, 20106312)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn8634(m, Z, g, l, g, 20106296)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	Fn8624(m, 20106280)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	Fn8634(m, Z, g, d, g, 20106264)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	l = d + bw + 1
	if uint32(l) < uint32(g) {
		goto cn
	}
	if g != l {
		goto ar
	}
co:
	if g-l != 2 {
		goto E
	}
	eI = Z + l
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(eI))))
	if 25 < uint32((h4&223+-65)&255) {
		goto E
	}
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(eI)+1)))
	if h5 != 58 {
		goto E
	}
	goto g
cn:
	h3 = int32(*(*int8)(unsafe.Add(a, uint32(Z+l))))
	if h3 < -64 {
		goto ar
	}
	goto co
aq:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	goto g
aX:
	if aa == 0 {
		bz = aR
		bA = aa
		goto cp
	}
	cK = aR
	bx = c
	cL = aa
cq:
	if bx == l3 {
		cM = cK
		cN = bx
		cO = cL
		goto as
	}
	by = cL + -1
	eL = cK
	v = bx
cr:
	aS = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	if aS <= -1 {
		goto cs
	}
	ab = eL
	F = v + 1
	aT = aS & 255
F:
	if 13 < uint32(aT) {
		goto at
	}
	if int32(1)<<(uint(aT)%32)&9728 == 0 {
		goto at
	}
	if F != l3 {
		eL = ab
		v = F
		goto cr
	}
	cM = ab
	cN = F
	cO = by
as:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cN
	bz = cM
	bA = cO
cp:
	if e == 0 {
		eP = E
		eQ = bz
		eR = e
		eS = bA
		goto Y
	}
	if uint32(e) < uint32(bi) {
		goto ct
	}
	if e != bi {
		goto X
	}
	au = bz
	G = c
	av = -1
	aw = bA
	bB = bi
	goto Z
cu:
	cM = ab
	cN = F
	cO = by
	goto as
cv:
	if by != 0 {
		cK = ab
		bx = F
		cL = by
		goto cq
	}
	goto cu
cs:
	il = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	eM = il & 63
	at = aS & 31
	if !(4294967263 < uint32(aS)) {
		ab = at
		F = v + 2
		aT = at<<6 | eM
		goto F
	}
	im = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	eN = eM<<6 | im&63
	if !(4294967280 <= uint32(aS)) {
		ab = at
		F = v + 3
		aT = eN | at<<12
		goto F
	}
	in = int32(*(*uint8)(unsafe.Add(a, uint32(v)+3)))
	ab = at
	F = v + 4
	aT = eN<<6 | in&63 | at<<18&1835008
	goto F
at:
	goto cv
ct:
	io = int32(*(*int8)(unsafe.Add(a, uint32(c+e))))
	if io <= -65 {
		goto X
	}
	au = bz
	G = c
	av = -1
	aw = bA
	bB = e
	goto Z
aY:
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	if eO == 124 {
		goto cw
	}
	if eO != 58 {
		bC = 2
		goto p
	}
cw:
	if uint32(av+-1) <= 4294967293 {
		cQ = E
		cR = l3
		cS = au
		cT = G
		cU = c
		cV = e
		cW = aw
		goto o
	}
	aX = E
	aY = l3
	aZ = au
	a0 = c
	a1 = e
	a2 = aw
	goto e
aW:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(b)+74)))
	if cP != 0 {
		goto n
	}
	if bD != 9 {
		goto n
	}
	kv = *(*int64)(unsafe.Add(a, uint32(bE)))
	kw = int64(*(*uint8)(unsafe.Add(a, uint32(bE+8))))
	if kv^8317981851476258668|(kw^116) != 0 {
		goto n
	}
	if bF <= 0 {
		aX = bF
		aY = aU
		aZ = bD
		a0 = aV
		a1 = aW
		a2 = ax
		goto e
	}
	cQ = bF
	cR = aU
	cS = bD
	cT = bE
	cU = aV
	cV = aW
	cW = ax
	goto o
aV:
	if 0 < av {
		cQ = E
		cR = aU
		cS = au
		cT = G
		cU = aV
		cV = e
		cW = aw
		goto o
	}
	aX = E
	aY = aU
	aZ = au
	a0 = aV
	a1 = e
	a2 = aw
	goto e
W:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ay + 1
	iz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	iA = 47
	*(*uint8)(unsafe.Add(a, uint32(iz+ay))) = uint8(iA)
	Fn12291(m, b+56, l1, 0, b+128, ay, a0, aY)
	a = m.M
	iB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	iC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	e5 = aX
	e6 = iB
	e7 = aZ
	o = ay
	e8 = eV
	e9 = iC
	fa = a1
	fb = a2
	goto V
aT:
	eX = *(*int32)(unsafe.Add(a, uint32(l1)))
	iu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eY = 8
	eZ = eX << 1
	if uint32(cX) < uint32(eZ) {
		goto cx
	}
	cY = cX
cy:
	if uint32(cY) < uint32(eY) {
		goto cz
	}
	cZ = cY
cA:
	Fn12274(m, ac+4, eX, iu, cZ, bG, bG)
	a = m.M
	iv = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if iv != 1 {
		goto cB
	}
	iw = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ix = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	Fn8633(m, iw, ix)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	cY = eZ
	goto cy
cz:
	cZ = eY
	goto cA
cB:
	iy = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = cZ
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = iy
	m.G0 = ac + 16
	goto W
aS:
	e0 = b + 72 | 1
	iF = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(e0)+3))
	*(*int32)(unsafe.Add(a, uint32(b)+131)) = iG
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	switch iH {
	default:
	case 1:
		goto cC
	case 2:
		goto cD
	}
	e3 = base.B2i32(e1 != 0)
	iM = *(*int32)(unsafe.Add(a, uint32(b)+131))
	if 1 <= iM {
		goto cE
	}
	a3 = e3
	bH = aW
	bI = ax
G:
	iO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e4 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+128)) = uint8(base.B2i32(a3 != e4))
	Fn12290(m, b+64, l1, e4, b+128, aV, aU)
	a = m.M
	iP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	e5 = e2
	e6 = iP
	e7 = e1
	o = iO
	e8 = a3
	e9 = iQ
	fa = bH
	fb = bI
	goto V
cC:
	iN = *(*int32)(unsafe.Add(a, uint32(b)+128))
	a3 = 2
	bH = iN
	bI = ax
	goto G
cD:
	iI = *(*int32)(unsafe.Add(a, uint32(b)+88))
	iJ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+77)))
	*(*uint16)(unsafe.Add(a, uint32(b)+140)) = uint16(iJ)
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+79)))
	*(*uint8)(unsafe.Add(a, uint32(b)+142)) = uint8(iK)
	iL = *(*int32)(unsafe.Add(a, uint32(b)+128))
	a3 = 3
	bH = iL
	bI = iI
	goto G
cE:
	Fn12726(m, e2)
	a = m.M
	a3 = e3
	bH = aW
	bI = ax
	goto G
aP:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(o) <= uint32(a4) {
		goto cF
	}
	fc = o
	fd = 0
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fc
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fd
	c0 = b + 72
	fe = 20105588
	ff = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	iS = *(*int32)(unsafe.Add(a, uint32(c0)))
	if iS != 1 {
		goto cH
	}
	iT = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	Fn8618(m, ff, iT, a4, fe)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(a4) <= 7 {
		goto au
	}
	iU = int32(*(*int8)(unsafe.Add(a, uint32(bJ)+7)))
	if -65 < iU {
		goto au
	}
	Fn8594(m, 20105101, 93, 20105588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cF:
	if 6 < uint32(o) {
		goto cI
	}
	fc = 7
	fd = 1
	goto cG
cH:
	Fn8618(m, 0, ff, a4, fe)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	if uint32(a4) <= uint32(o) {
		goto av
	}
	iV = int32(*(*int8)(unsafe.Add(a, uint32(bJ+o))))
	if -65 < iV {
		goto av
	}
	Fn8594(m, 20105147, 89, 20105588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	c1 = 7
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bJ + c1
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bJ + o
	c2 = b + 72
	a5 = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(c2)+16))
	if uint32(ad) < uint32(a5) {
		goto h
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	if uint32(bL) < uint32(ad) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = a5
	c3 = bL - ad
	if ad != a5 {
		goto cJ
	}
	if bL == ad {
		goto h
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = c3 + a5
h:
	fh = 0
	c4 = c1
	goto aQ
cJ:
	if bL == ad {
		goto h
	}
	if c3 == 0 {
		goto aw
	}
	fg = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	base.MemoryCopy(m, fg+a5, fg+ad, c3)
	goto aw
aR:
	kx = *(*int64)(unsafe.Add(a, uint32(b)+76))
	iX = *(*int32)(unsafe.Add(a, uint32(b)+84))
	iY = int32(*(*uint16)(unsafe.Add(a, uint32(b)+140)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+57)) = uint16(iY)
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+142)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+59)) = uint8(iZ)
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(fb)
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = e7
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = e5
	*(*int32)(unsafe.Add(a, uint32(l0)+53)) = fa
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(fh)
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c4
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c4
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 30064771076
	i0 = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+28)) = uint16(i0)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = iX
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = kx
	*(*int32)(unsafe.Add(a, uint32(l0))) = fi
	i1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = i1
	ky = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ky
	goto a
U:
	a6 = 7
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = c9 + a6
	fp = 0
	ja = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fq = ja + c9
	jb = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, uint32(fq))) = jb
	jc = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, uint32(fq)+3)) = jc
	if f == l3 {
		ft = f
		goto cK
	}
	w = f
cL:
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	if a7 <= -1 {
		goto cM
	}
	H = w + 1
	af = a7 & 255
H:
	if 13 < uint32(af) {
		a8 = H
		bM = af
		goto ax
	}
	if int32(1)<<(uint(af)%32)&9728 == 0 {
		a8 = H
		bM = af
		goto ax
	}
	if H != l3 {
		w = H
		goto cL
	}
	ft = H
cK:
	a8 = ft
	bM = -1
ax:
	if a8 == l3 {
		ba = a8
		J = -1
		goto I
	}
	x = a8
cN:
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	if a9 <= -1 {
		goto cO
	}
	I = x + 1
	ag = a9 & 255
J:
	if 13 < uint32(ag) {
		ba = I
		J = ag
		goto I
	}
	if int32(1)<<(uint(ag)%32)&9728 == 0 {
		ba = I
		J = ag
		goto I
	}
	if I != l3 {
		x = I
		goto cN
	}
	ba = I
	J = -1
I:
	if ba == l3 {
		bd = -1
		goto K
	}
	y = ba
cP:
	bb = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	if bb <= -1 {
		goto cQ
	}
	bc = y + 1
	ah = bb & 255
L:
	if 13 < uint32(ah) {
		bd = ah
		goto K
	}
	if int32(1)<<(uint(ah)%32)&9728 == 0 {
		bd = ah
		goto K
	}
	if bc != l3 {
		y = bc
		goto cP
	}
	bd = -1
K:
	az = 0
	if bM == -1 {
		K = az
		goto c
	}
	if J == -1 {
		K = az
		goto c
	}
	fy = bM&-33 + -65
	if bd == -1 {
		goto cR
	}
	if 26 <= uint32(fy) {
		K = az
		goto c
	}
	if J == 124 {
		goto cS
	}
	if J != 58 {
		K = az
		goto c
	}
cS:
	fz = bd + -35
	if 58 <= uint32(fz) {
		K = az
		goto c
	}
	K = base.I32_wrap_i64(int64(base.Ui64(int64(144115188344295425)) >> (uint(base.I64_extend_i32_u(fz)) % 64)))
c:
	if l4 == 0 {
		ao = a6
		bg = fp
		goto i
	}
	if K&1 != 0 {
		ao = a6
		bg = fp
		goto i
	}
	fA = b + 48
	jm = *(*int32)(unsafe.Add(a, uint32(l4)))
	if jm != 1 {
		goto cT
	}
	fB = l4 + 4
cU:
	bN = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	bO = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(fB)))
	aj = *(*int32)(unsafe.Add(a, uint32(l4)+48))
	if uint32(aA) < uint32(aj) {
		goto j
	}
	if uint32(bN) < uint32(aA) {
		goto j
	}
	if aj == bN {
		goto ay
	}
	if aj == 0 {
		goto cV
	}
	jp = int32(*(*int8)(unsafe.Add(a, uint32(bO+aj))))
	if jp <= -65 {
		goto j
	}
cV:
	if aA == bN {
		goto ay
	}
	jq = int32(*(*int8)(unsafe.Add(a, uint32(bO+aA))))
	if jq <= -65 {
		goto j
	}
ay:
	fC = aA - aj
	fD = bO + aj
cW:
	*(*int32)(unsafe.Add(a, uint32(fA)+4)) = fC
	*(*int32)(unsafe.Add(a, uint32(fA))) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if fE == 0 {
		goto az
	}
	fF = *(*int32)(unsafe.Add(a, uint32(b)+48))
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(fF))))
	if jr != 47 {
		goto az
	}
	de = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+108)) = uint16(de)
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = df
	*(*uint8)(unsafe.Add(a, uint32(b)+96)) = uint8(de)
	fG = 47
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fG
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = df
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fG
	dg = fE + -1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fF + de
	Fn9372(m, b+40, b+72)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bP == df {
		goto cX
	}
	js = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if js != 2 {
		goto aA
	}
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	if 25 < uint32((jt&223+-65)&255) {
		goto aA
	}
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+1)))
	if ju == 58 {
		goto cY
	}
aA:
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+52)))
	if fH != 0 {
		goto cZ
	}
	ao = a6
	bg = 0
i:
	fY = h + -35
	if 28 < uint32(fY) {
		goto c0
	}
	if int32(1)<<(uint(fY)%32)&268439553 != 0 {
		goto c1
	}
c0:
	if h != 92 {
		fZ = f
		goto c2
	}
c1:
	fZ = l2
c2:
	dt = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(dt)
	f0 = b + 72
	Fn12291(m, b+32, l1, dt, f0, ao, fZ, l3)
	a = m.M
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn12294(m, f0, l1, dt, 4, jZ, j0)
	a = m.M
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if f1 != 2 {
		goto c3
	}
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(j1)
	goto d
c4:
	i9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c9 = i9
	goto U
aO:
	fm = *(*int32)(unsafe.Add(a, uint32(l1)))
	i4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fn = 8
	fo = fm << 1
	if uint32(c6) < uint32(fo) {
		goto c5
	}
	c7 = c6
c6:
	if uint32(c7) < uint32(fn) {
		goto c7
	}
	c8 = c7
c8:
	Fn12274(m, ae+4, fm, i4, c8, fk, fk)
	a = m.M
	i5 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if i5 != 1 {
		goto c9
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	i7 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	Fn8633(m, i6, i7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c5:
	c7 = fo
	goto c6
c7:
	c8 = fn
	goto c8
c9:
	i8 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c8
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = i8
	m.G0 = ae + 16
	goto c4
cM:
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	fr = jd & 63
	da = a7 & 31
	if !(4294967263 < uint32(a7)) {
		H = w + 2
		af = da<<6 | fr
		goto H
	}
	je = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	fs = fr<<6 | je&63
	if !(4294967280 <= uint32(a7)) {
		H = w + 3
		af = fs | da<<12
		goto H
	}
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(w)+3)))
	H = w + 4
	af = fs<<6 | jf&63 | da<<18&1835008
	goto H
cO:
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	fu = jg & 63
	db = a9 & 31
	if !(4294967263 < uint32(a9)) {
		I = x + 2
		ag = db<<6 | fu
		goto J
	}
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	fv = fu<<6 | jh&63
	if !(4294967280 <= uint32(a9)) {
		I = x + 3
		ag = fv | db<<12
		goto J
	}
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(x)+3)))
	I = x + 4
	ag = fv<<6 | ji&63 | db<<18&1835008
	goto J
cQ:
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	fw = jj & 63
	dc = bb & 31
	if !(4294967263 < uint32(bb)) {
		bc = y + 2
		ah = dc<<6 | fw
		goto L
	}
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	fx = fw<<6 | jk&63
	if !(4294967280 <= uint32(bb)) {
		bc = y + 3
		ah = fx | dc<<12
		goto L
	}
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(y)+3)))
	bc = y + 4
	ah = fx<<6 | jl&63 | dc<<18&1835008
	goto L
cR:
	if 25 < uint32(fy) {
		K = az
		goto c
	}
	K = base.B2i32(J == 58) | base.B2i32(J == 124)
	goto c
j:
	Fn8634(m, bO, bN, aj, aA, 20106344)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cT:
	jn = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if jn != 0 {
		fB = l4 + 12
		goto cU
	}
	be = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	dd = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(l4)+48))
	if ai == 0 {
		goto M
	}
	if uint32(ai) < uint32(be) {
		goto da
	}
	if be == ai {
		goto M
	}
db:
	Fn8634(m, dd, be, ai, be, 20105264)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	fC = be - ai
	fD = dd + ai
	goto cW
da:
	jo = int32(*(*int8)(unsafe.Add(a, uint32(dd+ai))))
	if jo < -64 {
		goto db
	}
	goto M
N:
	aB = ak - L
	jQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(aB) <= uint32(jQ-bT) {
		goto dc
	}
	fS = 1
	jR = m.G0
	an = jR - 16
	m.G0 = an
	dp = aB + bT
	if uint32(aB) <= uint32(dp) {
		goto dd
	}
	fT = 0
	Fn8633(m, fT, fT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn11158(m, bR, bQ, L, ak, 20106344)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	if ak == bQ {
		goto N
	}
	jP = int32(*(*int8)(unsafe.Add(a, uint32(bR+ak))))
	if -65 < jP {
		goto N
	}
	goto k
de:
	jO = int32(*(*int8)(unsafe.Add(a, uint32(bR+L))))
	if jO <= -65 {
		goto k
	}
	goto aB
cY:
	jv = *(*int32)(unsafe.Add(a, uint32(l1)))
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if jv != bf {
		goto aC
	}
	bS = 1
	jw = m.G0
	al = jw - 16
	m.G0 = al
	dh = bS + bf
	if uint32(bS) <= uint32(dh) {
		goto df
	}
	fI = 0
	Fn8633(m, fI, fI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cZ:
	bQ = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	bR = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(l4)+44))
	L = *(*int32)(unsafe.Add(a, uint32(l4)+40))
	if uint32(ak) < uint32(L) {
		goto k
	}
	if uint32(bQ) < uint32(ak) {
		goto k
	}
	if L == bQ {
		goto N
	}
	if L != 0 {
		goto de
	}
	goto aB
cX:
	Fn8672(m, 19631636, 43, 20105620)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	Fn8672(m, 19631636, 43, 20105604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	jC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jD = 47
	*(*uint8)(unsafe.Add(a, uint32(jC+bf))) = uint8(jD)
	fM = 1
	dk = bf + fM
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = dk
	jE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(fM) < uint32(jE-dk) {
		do = dk
		goto aD
	}
	fN = 1
	jF = m.G0
	am = jF - 16
	m.G0 = am
	dl = bf + 3
	if 2 <= uint32(dl) {
		goto dg
	}
	fO = 0
	Fn8633(m, fO, fO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dh:
	goto aC
df:
	fJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	jx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fK = 8
	fL = fJ << 1
	if uint32(dh) < uint32(fL) {
		goto di
	}
	di = dh
dj:
	if uint32(di) < uint32(fK) {
		goto dk
	}
	dj = di
dl:
	Fn12274(m, al+4, fJ, jx, dj, bS, bS)
	a = m.M
	jy = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if jy != 1 {
		goto dm
	}
	jz = *(*int32)(unsafe.Add(a, uint32(al)+8))
	jA = *(*int32)(unsafe.Add(a, uint32(al)+12))
	Fn8633(m, jz, jA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
di:
	di = fL
	goto dj
dk:
	dj = fK
	goto dl
dm:
	jB = *(*int32)(unsafe.Add(a, uint32(al)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = dj
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = jB
	m.G0 = al + 16
	goto dh
aD:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = do + 2
	jM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jN = int32(*(*uint16)(unsafe.Add(a, uint32(bP))))
	*(*uint16)(unsafe.Add(a, uint32(jM+do))) = uint16(jN)
	ao = a6
	bg = 0
	goto i
dn:
	jL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	do = jL
	goto aD
dg:
	fP = *(*int32)(unsafe.Add(a, uint32(l1)))
	jG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fQ = 8
	fR = fP << 1
	if uint32(dl) < uint32(fR) {
		goto do
	}
	dm = dl
dp:
	if uint32(dm) < uint32(fQ) {
		goto dq
	}
	dn = dm
dr:
	Fn12274(m, am+4, fP, jG, dn, fN, fN)
	a = m.M
	jH = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if jH != 1 {
		goto ds
	}
	jI = *(*int32)(unsafe.Add(a, uint32(am)+8))
	jJ = *(*int32)(unsafe.Add(a, uint32(am)+12))
	Fn8633(m, jI, jJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
do:
	dm = fR
	goto dp
dq:
	dn = fQ
	goto dr
ds:
	jK = *(*int32)(unsafe.Add(a, uint32(am)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = dn
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = jK
	m.G0 = am + 16
	goto dn
O:
	fX = ds + aB
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = fX
	kz = *(*int64)(unsafe.Add(a, uint32(l4)+53))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(l4)+61))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = kA
	ao = fX
	bg = fH
	goto i
aE:
	if aB == 0 {
		ds = bU
		goto O
	}
	jY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, jY+bU, bR+L, aB)
	ds = bU
	goto O
dc:
	if ak == L {
		ds = bT
		goto O
	}
	bU = bT
	goto aE
dt:
	jX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bU = jX
	goto aE
dd:
	fU = *(*int32)(unsafe.Add(a, uint32(l1)))
	jS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fV = 8
	fW = fU << 1
	if uint32(dp) < uint32(fW) {
		goto du
	}
	dq = dp
dv:
	if uint32(dq) < uint32(fV) {
		goto dw
	}
	dr = dq
dx:
	Fn12274(m, an+4, fU, jS, dr, fS, fS)
	a = m.M
	jT = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if jT != 1 {
		goto dy
	}
	jU = *(*int32)(unsafe.Add(a, uint32(an)+8))
	jV = *(*int32)(unsafe.Add(a, uint32(an)+12))
	Fn8633(m, jU, jV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
du:
	dq = fW
	goto dv
dw:
	dr = fV
	goto dx
dy:
	jW = *(*int32)(unsafe.Add(a, uint32(an)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = dr
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = jW
	m.G0 = an + 16
	goto dt
c3:
	kB = *(*int64)(unsafe.Add(a, uint32(b)+76))
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	kC = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+53)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+61)) = kD
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(bg)
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ao
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ao
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 30064771076
	j3 = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+28)) = uint16(j3)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j2
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = kB
	*(*int32)(unsafe.Add(a, uint32(l0))) = f1
	j4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j4
	kE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = kE
	goto a
}
