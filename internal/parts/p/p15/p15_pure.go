//go:build !arm64 && !amd64

package p15

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/p14"
	"math"
	"unsafe"
)

func Fn220(m *base.Module, l0 int32) int32 {
	var a int32
	_ = a
	a = Fn221(m, l0)
	return 1
}
func Fn1237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var gS, b, gT, aC, cH, cI, gU, y, aD, cJ, cK, gV, cL, cM, aE, aF int32
	var gW, gX, gY, gZ, g0, aG, g1, cN, cO, cP, cQ, g2, g3, g4, cR, g5 int32
	var aH, g6, g7, g8, cS, g9, ha, hb, W, hc, hd, he, cT, hf, hg, hh int32
	var cU, cV, hi, hj, hk, hl, cW, hm, hn, ho, d, hp, hq, hr, cX, hs int32
	var ht, hu, i, hv, hw, hx, cY, hy, hz, hA, hB, F, cZ, hC, hD, hE int32
	var hF, c0, hG, hH, hI, hJ, X, c1, hK, hL, hM, hN, c2, hO, hP, hQ int32
	var c3, aI, Y, hR, hS, hT, hU, hV, Z, c4, hW, c5, e, hX, t, hY int32
	var hZ, h0, c6, h1, h2, h3, G, c7, h4, h5, h6, h7, c8, h8, h9, c9 int32
	var aJ, ia, aK, ib, ic, id, ie, ig, da, aL, db, ih, dc, ii, ij, f int32
	var ik, aM, il, aN, dd, im, de, in, io, g, ip, aO, iq, aP, df, ir int32
	var dg, is, it, h, iu, aQ, iv, aR, dh, iw, ix, R, aS, iy, H, iz int32
	var di, iA, iB, iC, iD, dj, dk, dl, iE, iF, iG, iH, aT, iI, iJ, iK int32
	var dm, iL, iM, j, iN, iO, iP, dn, iQ, do, iR, I, iS, c, aU, iT int32
	var iU, iV, iW, iX, dp, dq, iY, iZ, dr, ds, dt, du, aV, i0, i1, i2 int32
	var dv, i3, i4, S, aW, i5, aX, i6, i7, i8, i9, ja, dw, aY, dx, jb int32
	var aZ, jc, jd, je, dy, jf, jg, T, dz, dA, jh, ji, a0, dB, jj, jk int32
	var jl, jm, dC, jn, jo, jp, jq, U, jr, js, jt, ju, jv, jw, jx, a1 int32
	var dD, jy, a2, jz, dE, dF, jA, jB, jC, a3, dG, jD, a4, jE, dH, jF int32
	var jG, dI, jH, jI, jJ, jK, a5, dJ, jL, a6, jM, dK, jN, jO, jP, jQ int32
	var jR, jS, jT, jU, jV, aa, dL, jW, a7, a8, jX, a9, dM, ab, dN, jY int32
	var jZ, ba, j0, j1, bb, dO, j2, dP, j3, dQ, ac, ad, dR, ae, dS, j4 int32
	var bc, bd, j5, be, dT, af, dU, j6, j7, bf, j8, j9, bg, dV, ka, dW int32
	var kb, dX, ag, ah, dY, ai, kc, kd, bh, bi, ke, bj, dZ, aj, d0, kf int32
	var kg, bk, kh, ki, bl, d1, kj, d2, kk, d3, d4, z, kl, bm, km, k int32
	var d5, d6, kn, d7, d8, bn, ko, kp, J, kq, bo, bp, kr, bq, ks, kt int32
	var d9, ku, kv, kw, br, ea, eb, ec, ed, bs, ee, ef, ak, kx, ky, bt int32
	var bu, kz, bv, eg, al, eh, kA, kB, bw, kC, kD, bx, ei, kE, ej, kF int32
	var ek, A, kG, by, kH, l, el, em, kI, en, eo, bz, kJ, kK, K, kL int32
	var bA, bB, kM, bC, kN, kO, ep, kP, kQ, kR, bD, eq, er, es, et, bE int32
	var eu, ev, kS, am, kT, bF, bG, kU, bH, ew, an, ex, kV, kW, bI, kX int32
	var kY, bJ, ey, kZ, ez, k0, eA, ao, ap, eB, eC, eD, k1, bK, k2, k3 int32
	var k4, eE, k5, k6, k7, eF, bL, k8, bM, aq, k9, B, bN, eG, eH, la int32
	var eI, eJ, bO, bP, lb, lc, ld, le, lf, bQ, lg, lh, li, lj, lk, eK int32
	var ll, bR, lm, ln, q, eL, r, eM, lo, bS, eN, eO, eP, s, lp, bT int32
	var ar, lq, C, bU, eQ, eR, lr, eS, eT, bV, bW, ls, lt, lu, lv, lw int32
	var bX, lx, ly, lz, lA, eU, lB, eV, lC, lD, eW, lE, lF, as, at, eX int32
	var eY, eZ, e0, e1, e2, e3, e4, bY, e5, e6, lG, lH, au, av, e7, e8 int32
	var e9, fa, fb, fc, fd, fe, lI, ff, lJ, fg, lK, u, lL, lM, lN, lO int32
	var lP, lQ, lR, lS, lT, lU, lV, lW, fh, fi, aw, lX, bZ, b0, lY, b1 int32
	var fj, lZ, l5, l6, fk, ax, ay, fl, l7, l8, fm, l9, b2, ma, fn, mb int32
	var mc, md, me, mf, fo, mg, mh, mi, az, fp, fq, mj, mk, L, fr, fs int32
	var ft, fu, ml, mm, fv, fw, mn, mo, mp, fx, mq, b3, mr, n, fy, fz int32
	var ms, b4, mt, o, fA, fB, mu, b5, mv, p, fC, fD, mw, fE, mx, v int32
	var my, fF, mz, fG, fH, mA, mB, D, w, b6, fI, mC, mD, fJ, fK, b7 int32
	var mE, mF, N, mG, b8, b9, mH, ca, mI, mJ, fL, mK, mL, mM, mN, mO int32
	var mP, mQ, mR, cb, fM, fN, fO, fP, cc, fQ, fR, fS, fT, fU, mS, mT int32
	var E, x, cd, fV, mU, mV, fW, fX, ce, mW, mX, O, mY, cf, cg, mZ int32
	var ch, m0, m1, fY, m2, m3, m4, m5, m6, m7, m8, m9, ci, fZ, f0, f1 int32
	var f2, cj, f3, f4, f5, ck, f6, f7, f8, aA, cl, cm, cn, f9, na, nb int32
	var nc, nd, ne, nf, ng, nh, co, ga, gb, gc, gd, cp, ge, gf, gg, ni int32
	var cq, gh, cr, nj, nk, P, nl, cs, ct, nm, cu, nn, no, gi, gj, cv int32
	var gk, gl, cw, aB, gm, cx, cy, np, cz, gn, nq, nr, ns, nt, nu, nv int32
	var nw, nx, cA, gp, gq, gr, gs, cB, gt, gu, gv, gw, gx, ny, cC, gy int32
	var cD, nz, nA, Q, nB, cE, cF, nC, cG, nD, nE, gz, nF, nG, nH, gA int32
	var gB, nI, nJ int32
	var nK, nL, nM, nN, nO, nP, nQ, nR, nS, nT, nU, nV, nW, nX, nY, nZ int64
	var n0, n1, n2, n3, n4, n5, gC, n6, n7, n8, n9, oa, ob, oc, od, oe int64
	var of, og, oh, oi, oj, ok, ol, om, on, oo, op, oq, or, os, ot, ou int64
	var ov, ow, ox, oy, oz, oA, oB, oC, oD, oE, oF, oG, oH, oI, oJ, oK int64
	var oL, oM, oN, oO, oP, oQ, oR, oS, oT, oU, oV, gD, gE, gF, oW, oX int64
	var oY, oZ, gG, o0, o1, gH, o2, o3, o4, o5, gI, o6, o7, o8, gJ, gK int64
	var o9, pa, pb, pc, pd, gL, pe, pf, pg, ph, pi, pj, pk, pl, pm, pn int64
	var gM, po, pp, pq, pr, ps, pt, pu, gN, pv, gO, pw, px, py, pz, gP int64
	var pA, pB, pC, pD, gQ, pE, pF, pG, pH, pI, pJ, pK, pL, pM, pN, pO int64
	var pP, pQ, pR, pS, pT, pU, pV, pW, pX, pY, pZ, p0, p1, p2, p3, p4 int64
	var p5, p6, p7, p8, gR, p9, qa, qb, qc, qd, qe, qf, qg, qh, qi, qj int64
	var qk, ql, qm, qn, qo, qp, qq, qr, qs, qt, qu, qv, qw, qx, qy, qz int64
	var qA, qB, qC, qD, qE, qF, qG, qH, qI, qJ, qK, qL, qM, qN, qO, qP int64
	var qQ, qR, qS, qT, qU, qV, qW, qX, qY, qZ, q0, q1, q2, q3 int64
	var V, q4 float64
	gS = m.G0
	b = gS - 336
	m.G0 = b
	switch l1 & 255 {
	default:
	case 1, 2:
		goto av
	case 3:
		goto aw
	case 4, 5:
		goto ax
	case 6, 7:
		goto ay
	case 8, 9:
		goto az
	case 10:
		goto aA
	case 11:
		goto aB
	case 12:
		goto aC
	case 13:
		goto aD
	case 14:
		goto aE
	case 15:
		goto aF
	case 16:
		goto aG
	case 17, 20:
		goto aH
	case 18:
		goto aI
	case 19:
		goto aJ
	case 21:
		goto aK
	case 22:
		goto aL
	case 23:
		goto aM
	case 24:
		goto aN
	case 25, 26, 31, 35, 36, 37, 38:
		goto aO
	case 27:
		goto aP
	case 28:
		goto aQ
	case 29:
		goto aR
	case 30:
		goto aS
	case 32:
		goto aT
	case 33:
		goto aU
	case 34:
		goto aV
	case 39:
		goto aW
	}
	gT = *(*int32)(unsafe.Add(a, uint32(l3)))
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 3 < uint32(gT-aC) {
		aG = aC
		goto s
	}
	cH = 4
	cI = 1
	gU = m.G0
	y = gU - 16
	m.G0 = y
	aD = cH + aC
	if uint32(cH) <= uint32(aD) {
		goto aX
	}
	cJ = 0
	Fn257(m, cJ, cJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 336
	return
b:
	nI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if nI == -1 {
		goto aY
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = nJ
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q3
	goto a
t:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
aZ:
	qZ = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = qZ
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q0
	q1 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = q1
	q2 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q2
	Fn626(m, b+72, b+136)
	a = m.M
	gA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gA {
		goto b
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gB
	if gB != 0 {
		goto b
	}
	goto t
a0:
	qU = *(*int64)(unsafe.Add(a, uint32(U)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = qU
	qV = *(*int64)(unsafe.Add(a, uint32(U)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = qV
	qW = *(*int64)(unsafe.Add(a, uint32(U)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = qW
	qX = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = qX
	Fn623(m, b+72, b+136)
	a = m.M
	nH = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = nH
	qY = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0))) = qY
	goto a
a1:
	qP = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = qP
	qQ = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = qQ
	qR = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = qR
	qS = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = qS
	Fn623(m, b+72, b+136)
	a = m.M
	nG = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = nG
	qT = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0))) = qT
	goto a
a2:
	qL = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = qL
	qM = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = qM
	qN = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = qN
	qO = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = qO
	Fn623(m, b+72, b+136)
	a = m.M
	nF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	q4 = *(*float64)(unsafe.Add(a, uint32(b)+76))
	*(*float64)(unsafe.Add(a, uint32(l0)+4)) = q4
	*(*int32)(unsafe.Add(a, uint32(l0))) = nF
	goto a
g:
	if ac == 0 {
		goto u
	}
	gj = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gj {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = gj + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 335
	cv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cv {
		gl = cv
		goto a3
	}
	gk = cv + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = gk
	gl = gk
a3:
	cw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cw == 0 {
		cC = gl
		goto v
	}
	aB = b + 296
	gm = 0
	cx = gm
	cy = gm
a4:
	np = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(np+cx)))
	gn = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < gn {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = gn + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cz
	Fn414(m, b+288, b+72, cy)
	a = m.M
	nq = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if nq != 1 {
		goto a6
	}
	qD = *(*int64)(unsafe.Add(a, uint32(aB)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = qD
	qE = *(*int64)(unsafe.Add(a, uint32(aB)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = qE
	qF = *(*int64)(unsafe.Add(a, uint32(aB)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = qF
	qG = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = qG
	Fn623(m, b+40, b+136)
	a = m.M
	qH = *(*int64)(unsafe.Add(a, uint32(b)+40))
	nr = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = nr
	*(*int64)(unsafe.Add(a, uint32(l0))) = qH
a7:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+32))
	gp = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < gp {
		goto w
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = gq
	if gq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
w:
	gr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gr {
		goto x
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gs
	if gs != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	Fn411(m, b+72)
	a = m.M
	goto a
h:
	if ag == 0 {
		goto y
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < f5 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = f5 + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dS
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 335
	ck = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ck {
		f7 = ck
		goto a8
	}
	f6 = ck + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = f6
	f7 = f6
a8:
	f8 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if f8 == 0 {
		cq = f7
		goto z
	}
	aA = b + 296
	cl = 0
	cm = i + 16
a9:
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	f9 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < f9 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = f9 + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cn
	Fn414(m, b+288, b+72, cl)
	a = m.M
	na = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if na != 1 {
		goto bb
	}
	qv = *(*int64)(unsafe.Add(a, uint32(aA)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = qv
	qw = *(*int64)(unsafe.Add(a, uint32(aA)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = qw
	qx = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = qx
	qy = *(*int64)(unsafe.Add(a, uint32(aA)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = qy
	Fn623(m, b+40, b+136)
	a = m.M
	qz = *(*int64)(unsafe.Add(a, uint32(b)+40))
	nb = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = nb
	*(*int64)(unsafe.Add(a, uint32(l0))) = qz
bc:
	co = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ga = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < ga {
		goto A
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = gb
	if gb != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
A:
	gc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gc {
		goto B
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gd
	if gd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	Fn411(m, b+72)
	a = m.M
	goto a
i:
	if ao == 0 {
		goto C
	}
	fT = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fT {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = fT + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 335
	fU = 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fU
	Fn410(m, b+288, c3)
	a = m.M
	mS = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if mS != fU {
		goto bd
	}
	p9 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = p9
	qa = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = qa
	qb = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = qb
	qc = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = qc
	Fn623(m, b+72, b+136)
	a = m.M
	qd = *(*int64)(unsafe.Add(a, uint32(b)+72))
	mT = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = mT
	*(*int64)(unsafe.Add(a, uint32(l0))) = qd
	Fn411(m, b+40)
	a = m.M
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
be:
	p5 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = p5
	p6 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p6
	p7 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = p7
	p8 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p8
	Fn623(m, b+72, b+136)
	a = m.M
	fS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fS
	gR = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gR
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fS
	*(*int64)(unsafe.Add(a, uint32(l0))) = gR
	goto a
k:
	if ax == 0 {
		goto D
	}
	fG = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fG {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = fG + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ay
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fH
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fH
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 335
	Fn410(m, b+288, aW)
	a = m.M
	mA = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if mA != 1 {
		goto bf
	}
	pJ = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = pJ
	pK = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = pK
	pL = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = pL
	pM = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = pM
	Fn623(m, b+72, b+136)
	a = m.M
	pN = *(*int64)(unsafe.Add(a, uint32(b)+72))
	mB = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = mB
	*(*int64)(unsafe.Add(a, uint32(l0))) = pN
	Fn411(m, b+40)
	a = m.M
	goto a
bg:
	pE = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = pE
	pF = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = pF
	pG = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = pG
	pH = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = pH
	Fn623(m, b+72, b+136)
	a = m.M
	pI = *(*int64)(unsafe.Add(a, uint32(b)+72))
	mz = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = mz
	*(*int64)(unsafe.Add(a, uint32(l0))) = pI
	goto a
bh:
	*(*int32)(unsafe.Add(a, uint32(ay))) = fl + 1
	goto k
bi:
	fF = m.G1
	Fn217(m, fF+211340, 81, fF+517452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	fE = m.G1
	mx = m.G0
	v = mx - 32
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = fE + 50868
	my = 1
	*(*uint16)(unsafe.Add(a, uint32(v)+28)) = uint16(my)
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = fE + 495604
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = v + 12
	Fn2772(m, v+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	*(*int32)(unsafe.Add(a, uint32(ap))) = eB + 1
	goto i
bl:
	*(*int32)(unsafe.Add(a, uint32(ah))) = dY + 1
	goto h
bm:
	*(*int32)(unsafe.Add(a, uint32(ad))) = dR + 1
	goto g
bn:
	pA = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = pA
	pB = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = pB
	pC = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = pC
	pD = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = pD
	b5 = m.G1
	mv = m.G0
	p = mv - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(p))) = b5 + 475994
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b5 + 492800
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = b + 136
	fC = m.G2
	gQ = 32
	fD = 8
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = base.I64_extend_i32_u(fC+28)<<(uint(gQ)%64) | base.I64_extend_i32_u(p+fD)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = base.I64_extend_i32_u(fC+fD)<<(uint(gQ)%64) | base.I64_extend_i32_u(p)
	mw = m.G1
	Fn217(m, mw+3518, p+16, b5+494848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	pw = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = pw
	px = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = px
	py = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = py
	pz = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = pz
	b4 = m.G1
	mt = m.G0
	o = mt - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(o))) = b4 + 475994
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = b4 + 492800
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = b + 136
	fA = m.G2
	gP = 32
	fB = 8
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = base.I64_extend_i32_u(fA+28)<<(uint(gP)%64) | base.I64_extend_i32_u(o+fB)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = base.I64_extend_i32_u(fA+fB)<<(uint(gP)%64) | base.I64_extend_i32_u(o)
	mu = m.G1
	Fn217(m, mu+3518, o+16, b4+515212)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	Fn193(m, Y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	b3 = m.G1
	mr = m.G0
	n = mr - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(n))) = b3 + 461977
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = b3 + 495508
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = b + 335
	fy = m.G2
	gO = 32
	fz = 8
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = base.I64_extend_i32_u(fy+28)<<(uint(gO)%64) | base.I64_extend_i32_u(n+fz)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = base.I64_extend_i32_u(fy+fz)<<(uint(gO)%64) | base.I64_extend_i32_u(n)
	ms = m.G1
	Fn217(m, ms+3518, n+16, b3+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	fo = *(*int32)(unsafe.Add(a, uint32(l4)+184))
	if fo == 0 {
		goto br
	}
	mg = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn395(m, b+288, mg, fo)
	a = m.M
	mh = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if mh == 0 {
		goto bs
	}
	pq = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = pq
	pr = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = pr
	ps = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ps
	pt = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = pt
	Fn623(m, b+72, b+136)
	a = m.M
	pu = *(*int64)(unsafe.Add(a, uint32(b)+72))
	mi = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = mi
	*(*int64)(unsafe.Add(a, uint32(l0))) = pu
	goto a
aO:
	md = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn661(m, b+288, md, l3)
	a = m.M
	me = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if me == -1 {
		goto bt
	}
	mf = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = mf
	pp = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = pp
	goto a
E:
	Fn394(m, b+136, a0)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ma = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn653(m, b+288, l3, b2, ma)
	a = m.M
	fn = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if fn == -1 {
		goto bu
	}
	po = *(*int64)(unsafe.Add(a, uint32(b)+292))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = po
	*(*int32)(unsafe.Add(a, uint32(l0))) = fn
	mb = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if mb == 0 {
		goto a
	}
	m.Env.Free(m, b2)
	a = m.M
	goto a
aU:
	Fn392(m, b+288, l2)
	a = m.M
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if l7 != 0 {
		goto bg
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	fm = *(*int32)(unsafe.Add(a, uint32(b)+296))
	l9 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	Fn647(m, l0, l3, fm, l9)
	a = m.M
	if l8 == 0 {
		goto a
	}
	m.Env.Free(m, fm)
	a = m.M
	goto a
bv:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
bw:
	aw = b + 288
	lX = *(*int32)(unsafe.Add(a, uint32(l3)))
	bZ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if lX != bZ {
		b1 = bZ
		goto bx
	}
	b0 = 1
	Fn255(m, l3, bZ, b0, b0, b0)
	a = m.M
	lY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	b1 = lY
bx:
	fj = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = b1 + fj
	lZ = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	l5 = 91
	*(*uint8)(unsafe.Add(a, uint32(lZ+b1))) = uint8(l5)
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = l3
	*(*uint8)(unsafe.Add(a, uint32(aw)+5)) = uint8(fj)
	l6 = 0
	*(*uint8)(unsafe.Add(a, uint32(aw)+4)) = uint8(l6)
	*(*int32)(unsafe.Add(a, uint32(aw))) = -1
	gM = *(*int64)(unsafe.Add(a, uint32(b)+292))
	fk = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if fk == -1 {
		goto by
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = gM
	*(*int32)(unsafe.Add(a, uint32(l0))) = fk
	goto a
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = S
	Fn624(m, l0, b+136, l3, l4)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fh {
		goto a
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fi
	if fi != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto a
F:
	Fn623(m, b+288, b+176)
	a = m.M
	pn = *(*int64)(unsafe.Add(a, uint32(b)+288))
	lW = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = lW
	*(*int64)(unsafe.Add(a, uint32(l0))) = pn
	goto a
bA:
	Fn189(m, b+176)
	a = m.M
	goto F
bB:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
aN:
	lP = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn385(m, b+288, lP)
	a = m.M
	lQ = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if lQ != 0 {
		goto be
	}
	lR = int32(*(*uint16)(unsafe.Add(a, uint32(b)+305)))
	*(*uint16)(unsafe.Add(a, uint32(b)+29)) = uint16(lR)
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+307)))
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(lS)
	pm = *(*int64)(unsafe.Add(a, uint32(b)+292))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = pm
	lT = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = lT
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+304)))
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(lU)
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+205)))
	Fn649(m, l0, lV, b+16, l3)
	a = m.M
	goto a
bC:
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+204)))
	Fn648(m, l0, lO, l2, l3)
	a = m.M
	goto a
bD:
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+204)))
	Fn638(m, l0, lN, l2, l3)
	a = m.M
	goto a
bE:
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+204)))
	Fn650(m, l0, lM, l2, l3)
	a = m.M
	goto a
bF:
	eF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eF {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = eF + 1
bG:
	bL = *(*int32)(unsafe.Add(a, uint32(t)+8))
	k8 = *(*int32)(unsafe.Add(a, uint32(l3)))
	bM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k8 != bM {
		bQ = bM
		goto G
	}
	aq = 1
	k9 = m.G0
	B = k9 - 16
	m.G0 = B
	bN = aq + bM
	if uint32(aq) <= uint32(bN) {
		goto bH
	}
	eG = 0
	Fn257(m, eG, eG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	Fn376(m, b+288, aJ)
	a = m.M
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if k4 != 1 {
		goto bJ
	}
	pa = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = pa
	pb = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = pb
	pc = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = pc
	pd = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = pd
	Fn623(m, b+72, b+136)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eE
	gL = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gL
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = eE
	*(*int64)(unsafe.Add(a, uint32(l0))) = gL
	goto a
H:
	eC = b + 288 | 4
	eD = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eD {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = eD + 1
bK:
	k1 = m.Env.PyDict_Size(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = k1
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = G
	bK = *(*int32)(unsafe.Add(a, uint32(eC)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bK
	gK = *(*int64)(unsafe.Add(a, uint32(eC)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gK
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gK
	Fn1241(m, b+136, b+288, l4, l3)
	a = m.M
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if k2 == -1 {
		goto bL
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k3
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0))) = o9
	goto a
bM:
	am = b + 288
	kT = *(*int32)(unsafe.Add(a, uint32(l3)))
	bF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if kT != bF {
		bH = bF
		goto bN
	}
	bG = 1
	Fn255(m, l3, bF, bG, bG, bG)
	a = m.M
	kU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	bH = kU
bN:
	ew = 1
	an = bH + ew
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = an
	ex = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	kV = 91
	*(*uint8)(unsafe.Add(a, uint32(ex+bH))) = uint8(kV)
	if aI != 0 {
		ez = ew
		goto bO
	}
	kW = *(*int32)(unsafe.Add(a, uint32(l3)))
	if kW != an {
		bJ = an
		ey = ex
		goto bP
	}
	bI = 1
	Fn255(m, l3, an, bI, bI, bI)
	a = m.M
	kX = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	kY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	bJ = kY
	ey = kX
bP:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = bJ + 1
	kZ = 93
	*(*uint8)(unsafe.Add(a, uint32(ey+bJ))) = uint8(kZ)
	ez = 0
bO:
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = l3
	*(*uint8)(unsafe.Add(a, uint32(am)+5)) = uint8(ez)
	k0 = 0
	*(*uint8)(unsafe.Add(a, uint32(am)+4)) = uint8(k0)
	*(*int32)(unsafe.Add(a, uint32(am))) = -1
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+292))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if eA == -1 {
		goto bQ
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = gJ
	*(*int32)(unsafe.Add(a, uint32(l0))) = eA
	goto a
I:
	Fn623(m, b+288, b+256)
	a = m.M
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	kS = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = kS
	*(*int64)(unsafe.Add(a, uint32(l0))) = o8
	goto a
bR:
	Fn189(m, b+256)
	a = m.M
	goto I
J:
	ak = b + 288
	kx = *(*int32)(unsafe.Add(a, uint32(X)+12))
	ky = *(*int32)(unsafe.Add(a, uint32(l3)))
	bt = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ky != bt {
		bv = bt
		goto bS
	}
	bu = 1
	Fn255(m, l3, bt, bu, bu, bu)
	a = m.M
	kz = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	bv = kz
bS:
	eg = 1
	al = bv + eg
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = al
	eh = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	kA = 91
	*(*uint8)(unsafe.Add(a, uint32(eh+bv))) = uint8(kA)
	if kx != 0 {
		ej = eg
		goto bT
	}
	kB = *(*int32)(unsafe.Add(a, uint32(l3)))
	if kB != al {
		bx = al
		ei = eh
		goto bU
	}
	bw = 1
	Fn255(m, l3, al, bw, bw, bw)
	a = m.M
	kC = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	kD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	bx = kD
	ei = kC
bU:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = bx + 1
	kE = 93
	*(*uint8)(unsafe.Add(a, uint32(ei+bx))) = uint8(kE)
	ej = 0
bT:
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = l3
	*(*uint8)(unsafe.Add(a, uint32(ak)+5)) = uint8(ej)
	kF = 0
	*(*uint8)(unsafe.Add(a, uint32(ak)+4)) = uint8(kF)
	*(*int32)(unsafe.Add(a, uint32(ak))) = -1
	gH = *(*int64)(unsafe.Add(a, uint32(b)+292))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if ek == -1 {
		goto bV
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = gH
	*(*int32)(unsafe.Add(a, uint32(l0))) = ek
	Fn367(m, b+72)
	a = m.M
	goto a
K:
	ai = b + 288
	kc = *(*int32)(unsafe.Add(a, uint32(F)+12))
	kd = *(*int32)(unsafe.Add(a, uint32(l3)))
	bh = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if kd != bh {
		bj = bh
		goto bW
	}
	bi = 1
	Fn255(m, l3, bh, bi, bi, bi)
	a = m.M
	ke = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	bj = ke
bW:
	dZ = 1
	aj = bj + dZ
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = aj
	d0 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	kf = 91
	*(*uint8)(unsafe.Add(a, uint32(d0+bj))) = uint8(kf)
	if kc != 0 {
		d2 = dZ
		goto bX
	}
	kg = *(*int32)(unsafe.Add(a, uint32(l3)))
	if kg != aj {
		bl = aj
		d1 = d0
		goto bY
	}
	bk = 1
	Fn255(m, l3, aj, bk, bk, bk)
	a = m.M
	kh = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ki = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	bl = ki
	d1 = kh
bY:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = bl + 1
	kj = 93
	*(*uint8)(unsafe.Add(a, uint32(d1+bl))) = uint8(kj)
	d2 = 0
bX:
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = l3
	*(*uint8)(unsafe.Add(a, uint32(ai)+5)) = uint8(d2)
	kk = 0
	*(*uint8)(unsafe.Add(a, uint32(ai)+4)) = uint8(kk)
	*(*int32)(unsafe.Add(a, uint32(ai))) = -1
	gF = *(*int64)(unsafe.Add(a, uint32(b)+292))
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if d3 == -1 {
		goto bZ
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = gF
	*(*int32)(unsafe.Add(a, uint32(l0))) = d3
	Fn367(m, b+72)
	a = m.M
	goto a
b0:
	ae = b + 288
	dS = *(*int32)(unsafe.Add(a, uint32(i)+8))
	j4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	bc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j4 != bc {
		be = bc
		goto b1
	}
	bd = 1
	Fn255(m, l3, bc, bd, bd, bd)
	a = m.M
	j5 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	be = j5
b1:
	dT = 1
	af = be + dT
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = af
	dU = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	j6 = 91
	*(*uint8)(unsafe.Add(a, uint32(dU+be))) = uint8(j6)
	if dS != 0 {
		dW = dT
		goto b2
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if j7 != af {
		bg = af
		dV = dU
		goto b3
	}
	bf = 1
	Fn255(m, l3, af, bf, bf, bf)
	a = m.M
	j8 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	j9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	bg = j9
	dV = j8
b3:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = bg + 1
	ka = 93
	*(*uint8)(unsafe.Add(a, uint32(dV+bg))) = uint8(ka)
	dW = 0
b2:
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = l3
	*(*uint8)(unsafe.Add(a, uint32(ae)+5)) = uint8(dW)
	kb = 0
	*(*uint8)(unsafe.Add(a, uint32(ae)+4)) = uint8(kb)
	*(*int32)(unsafe.Add(a, uint32(ae))) = -1
	gE = *(*int64)(unsafe.Add(a, uint32(b)+292))
	dX = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if dX == -1 {
		goto b4
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = gE
	*(*int32)(unsafe.Add(a, uint32(l0))) = dX
	goto a
b5:
	aa = b + 288
	dL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	jW = *(*int32)(unsafe.Add(a, uint32(l3)))
	a7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if jW != a7 {
		a9 = a7
		goto b6
	}
	a8 = 1
	Fn255(m, l3, a7, a8, a8, a8)
	a = m.M
	jX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	a9 = jX
b6:
	dM = 1
	ab = a9 + dM
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = ab
	dN = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	jY = 91
	*(*uint8)(unsafe.Add(a, uint32(dN+a9))) = uint8(jY)
	if dL != 0 {
		dP = dM
		goto b7
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if jZ != ab {
		bb = ab
		dO = dN
		goto b8
	}
	ba = 1
	Fn255(m, l3, ab, ba, ba, ba)
	a = m.M
	j0 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	j1 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	bb = j1
	dO = j0
b8:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = bb + 1
	j2 = 93
	*(*uint8)(unsafe.Add(a, uint32(dO+bb))) = uint8(j2)
	dP = 0
b7:
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = l3
	*(*uint8)(unsafe.Add(a, uint32(aa)+5)) = uint8(dP)
	j3 = 0
	*(*uint8)(unsafe.Add(a, uint32(aa)+4)) = uint8(j3)
	*(*int32)(unsafe.Add(a, uint32(aa))) = -1
	gD = *(*int64)(unsafe.Add(a, uint32(b)+292))
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if dQ == -1 {
		goto b9
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = gD
	*(*int32)(unsafe.Add(a, uint32(l0))) = dQ
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = l4 + 206
	Fn1239(m, l0, b+288)
	a = m.M
	goto a
ca:
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+206)))
	jV = *(*int32)(unsafe.Add(a, uint32(W)+8))
	Fn651(m, l0, jU, W+16, jV, l3)
	a = m.M
	goto a
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	dK = m.Env.PyUnicode_AsUTF8AndSize(m, aH, b+136)
	a = m.M
	if dK != 0 {
		goto cc
	}
	Fn239(m, b+296)
	a = m.M
	jN = *(*int32)(unsafe.Add(a, uint32(b)+296))
	jO = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = jO
	oR = *(*int64)(unsafe.Add(a, uint32(b)+316))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(b)+308))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(b)+300))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = oT
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = jN
	Fn626(m, b+72, b+136)
	a = m.M
M:
	jS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if jS == -1 {
		goto cd
	}
	jT = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = jT
	oV = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0))) = oV
	goto a
ax:
	jF = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn353(m, b+288, jF)
	a = m.M
	jG = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if jG != 0 {
		goto a2
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+296))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+207)))
	if base.F64_ne(V, V) != 0 {
		goto ce
	}
	if base.F64_eq(base.F64_abs(V), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto cf
	}
N:
	Fn1229(m, l0, l3, V)
	a = m.M
d:
	goto a
aw:
	ju = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn314(m, b+288, ju)
	a = m.M
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+288)))
	if jv != 0 {
		goto a1
	}
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+289)))
	if jw != 0 {
		goto cg
	}
	jx = *(*int32)(unsafe.Add(a, uint32(l3)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 4 < uint32(jx-a1) {
		a2 = a1
		goto ch
	}
	dD = 1
	Fn255(m, l3, a1, 5, dD, dD)
	a = m.M
	jy = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	a2 = jy
ch:
	jz = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	dE = jz + a2
	dF = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(dE))) = jA
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(dF)+uint32(_consts[1]))))
	*(*uint8)(unsafe.Add(a, uint32(dE)+4)) = uint8(jB)
	dH = a2 + 5
ci:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = dH
	goto a
av:
	jq = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn346(m, b+288, jq)
	a = m.M
	U = b + 296
	jr = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if jr != 0 {
		goto a0
	}
	js = *(*int32)(unsafe.Add(a, uint32(b)+300))
	jt = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Fn631(m, l0, U, l3)
	a = m.M
	if jt < 1 {
		goto a
	}
	m.Env.Free(m, js)
	a = m.M
	goto a
aV:
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	dB = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	jj = m.G24
	if dB == jj {
		goto E
	}
	jk = m.G24
	jl = m.Env.PyType_IsSubtype(m, dB, jk)
	a = m.M
	if jl != 0 {
		goto E
	}
	jm = m.G24
	dC = *(*int32)(unsafe.Add(a, uint32(jm)))
	if 1073741823 < dC {
		goto cj
	}
	jn = m.G24
	*(*int32)(unsafe.Add(a, uint32(jn))) = dC + 1
cj:
	jo = m.G24
	Fn662(m, b+288, a0, jo)
	a = m.M
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+288))
	jp = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = jp
	*(*int64)(unsafe.Add(a, uint32(l0))) = oQ
	goto a
aT:
	aZ = m.G1
	oJ = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = oJ
	jc = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b + 335
	if jc != 2 {
		goto ck
	}
	dy = aZ + 503532
cl:
	jf = *(*int32)(unsafe.Add(a, uint32(l2)))
	jg = *(*int32)(unsafe.Add(a, uint32(dy)))
	T = m.Env.PyObject_GetAttr(m, jf, jg)
	a = m.M
	if T != 0 {
		goto cm
	}
	Fn286(m, b+288)
	a = m.M
	oK = *(*int64)(unsafe.Add(a, uint32(b)+288))
	if oK != 1 {
		goto cn
	}
	oL = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = oM
	oN = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = oN
	oO = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = oO
co:
	Fn626(m, b+72, b+136)
	a = m.M
l:
	jh = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if jh == -1 {
		goto bv
	}
	ji = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ji
	oP = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0))) = oP
	goto a
aS:
	aW = *(*int32)(unsafe.Add(a, uint32(l2)))
	i5 = m.Env.PyIter_Check(m, aW)
	a = m.M
	if 0 < i5 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 15
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aX + 202508
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX + 43446
	i6 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b + 335
	if i6 != 2 {
		goto cp
	}
	i7 = m.G1
	dw = i7 + 604884
cq:
	aY = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < dx {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = dx + 1
cr:
	Fn662(m, b+288, aW, aY)
	a = m.M
	oI = *(*int64)(unsafe.Add(a, uint32(b)+288))
	jb = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = jb
	*(*int64)(unsafe.Add(a, uint32(l0))) = oI
	goto a
aR:
	aV = m.G1
	oC = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = oC
	i0 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b + 335
	if i0 != 2 {
		goto cs
	}
	dv = aV + 503676
ct:
	i3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	i4 = *(*int32)(unsafe.Add(a, uint32(dv)))
	S = m.Env.PyObject_GetAttr(m, i3, i4)
	a = m.M
	if S != 0 {
		goto bz
	}
	Fn286(m, b+288)
	a = m.M
	oD = *(*int64)(unsafe.Add(a, uint32(b)+288))
	if oD != 1 {
		goto bA
	}
	oE = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = oE
	oF = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = oF
	oG = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = oG
	oH = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = oH
	goto F
aQ:
	aT = m.G1
	os = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = os
	iI = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b + 335
	if iI != 2 {
		goto cu
	}
	dm = aT + 503660
cv:
	iL = *(*int32)(unsafe.Add(a, uint32(l2)))
	iM = *(*int32)(unsafe.Add(a, uint32(dm)))
	j = m.Env.PyObject_GetAttr(m, iL, iM)
	a = m.M
	if j != 0 {
		goto cw
	}
	Fn286(m, b+288)
	a = m.M
	ot = *(*int64)(unsafe.Add(a, uint32(b)+288))
	if ot != 1 {
		goto cx
	}
	ou = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ou
	ov = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ow
	ox = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ox
cy:
	Fn626(m, b+72, b+208)
	a = m.M
	goto b
aP:
	Fn451(m, b+288, l2)
	a = m.M
	ix = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if ix != 1 {
		goto cz
	}
	om = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = om
	on = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = on
	oo = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = oo
	op = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = op
	Fn626(m, b+72, b+136)
	a = m.M
e:
	iG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if iG == -1 {
		goto bB
	}
	iH = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = iH
	or = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0))) = or
	goto a
aM:
	dg = *(*int32)(unsafe.Add(a, uint32(l2)))
	is = Fn340(m, dg)
	a = m.M
	if is != 0 {
		goto bC
	}
	it = m.G0
	h = it - 80
	m.G0 = h
	Fn450(m, h+8)
	a = m.M
	iu = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if iu != 1 {
		goto cA
	}
	oh = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(h)+72)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+64)) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+56)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = ok
	aQ = m.G1
	Fn223(m, aQ+206064, 33, h+48, aQ+525636, aQ+526316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	de = *(*int32)(unsafe.Add(a, uint32(l2)))
	in = Fn339(m, de)
	a = m.M
	if in != 0 {
		goto bD
	}
	io = m.G0
	g = io - 80
	m.G0 = g
	Fn450(m, g+8)
	a = m.M
	ip = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ip != 1 {
		goto cB
	}
	oc = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+72)) = oc
	od = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+64)) = od
	oe = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = oe
	of = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = of
	aO = m.G1
	Fn223(m, aO+206064, 33, g+48, aO+525636, aO+526316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	dc = *(*int32)(unsafe.Add(a, uint32(l2)))
	ii = Fn338(m, dc)
	a = m.M
	if ii != 0 {
		goto bE
	}
	ij = m.G0
	f = ij - 80
	m.G0 = f
	Fn450(m, f+8)
	a = m.M
	ik = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ik != 1 {
		goto cC
	}
	n7 = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+64)) = n8
	n9 = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = oa
	aM = m.G1
	Fn223(m, aM+206064, 33, f+48, aM+525636, aM+526316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	ia = Fn448(m, aJ)
	a = m.M
	if ia != 0 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 15
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aK + 202508
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK + 60672
	ib = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b + 335
	if ib != 2 {
		goto cD
	}
	ic = m.G1
	da = ic + 604904
cE:
	aL = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < db {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = db + 1
cF:
	Fn662(m, b+288, aJ, aL)
	a = m.M
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	ih = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ih
	*(*int64)(unsafe.Add(a, uint32(l0))) = n6
	goto a
aI:
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	c7 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	h4 = m.G27
	if c7 == h4 {
		goto H
	}
	h5 = m.G27
	h6 = m.Env.PyType_IsSubtype(m, c7, h5)
	a = m.M
	if h6 != 0 {
		goto H
	}
	h7 = m.G27
	c8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	if 1073741823 < c8 {
		goto cG
	}
	h8 = m.G27
	*(*int32)(unsafe.Add(a, uint32(h8))) = c8 + 1
cG:
	h9 = m.G27
	Fn274(m, b+296, G, h9)
	a = m.M
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n2
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n5
	Fn623(m, b+72, b+136)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c9
	gC = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gC
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c9
	*(*int64)(unsafe.Add(a, uint32(l0))) = gC
	goto a
aH:
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	hY = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(hY)+87)))
	if hZ&32 != 0 {
		goto bF
	}
	h0 = m.G14
	c6 = *(*int32)(unsafe.Add(a, uint32(h0)))
	if 1073741823 < c6 {
		goto cH
	}
	h1 = m.G14
	*(*int32)(unsafe.Add(a, uint32(h1))) = c6 + 1
cH:
	h2 = m.G14
	Fn662(m, b+288, t, h2)
	a = m.M
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h3
	*(*int64)(unsafe.Add(a, uint32(l0))) = n1
	goto a
aG:
	c3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	aI = m.Env.PyObject_Size(m, c3)
	a = m.M
	if -1 < aI {
		goto bM
	}
	Y = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if Y == 0 {
		goto bR
	}
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[10])))
	if hT == 2 {
		goto cI
	}
	Fn187(m, b+335)
	a = m.M
cI:
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[11])))
	if hS == hV {
		goto bp
	}
	Z = b + 256
	c4 = 0
	hW = m.G0
	c5 = 48
	e = hW - c5
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = Y
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(c4)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(c4)
	hX = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(hX)
	Fn3039(m, e+36, e+47)
	a = m.M
	nX = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(Z)+24)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(Z)+16)) = nY
	nZ = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(Z))) = n0
	m.G0 = e + c5
	goto I
aF:
	nV = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	*(*int64)(unsafe.Add(a, uint32(l4)+160)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = nV
	hJ = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hJ + 44
	X = *(*int32)(unsafe.Add(a, uint32(l2)))
	c1 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	hK = m.G23
	if c1 == hK {
		goto J
	}
	hL = m.G23
	hM = m.Env.PyType_IsSubtype(m, c1, hL)
	a = m.M
	if hM != 0 {
		goto J
	}
	hN = m.G23
	c2 = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < c2 {
		goto cJ
	}
	hO = m.G23
	*(*int32)(unsafe.Add(a, uint32(hO))) = c2 + 1
cJ:
	hP = m.G23
	Fn662(m, b+288, X, hP)
	a = m.M
	nW = *(*int64)(unsafe.Add(a, uint32(b)+288))
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = hQ
	*(*int64)(unsafe.Add(a, uint32(l0))) = nW
	Fn367(m, b+72)
	a = m.M
	goto a
aE:
	nT = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	*(*int64)(unsafe.Add(a, uint32(l4)+160)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = nT
	hB = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hB + 44
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	cZ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	hC = m.G22
	if cZ == hC {
		goto K
	}
	hD = m.G22
	hE = m.Env.PyType_IsSubtype(m, cZ, hD)
	a = m.M
	if hE != 0 {
		goto K
	}
	hF = m.G22
	c0 = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < c0 {
		goto cK
	}
	hG = m.G22
	*(*int32)(unsafe.Add(a, uint32(hG))) = c0 + 1
cK:
	hH = m.G22
	Fn662(m, b+288, F, hH)
	a = m.M
	nU = *(*int64)(unsafe.Add(a, uint32(b)+288))
	hI = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = hI
	*(*int64)(unsafe.Add(a, uint32(l0))) = nU
	Fn367(m, b+72)
	a = m.M
	goto a
aD:
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	hv = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(hv)+87)))
	if hw&4 != 0 {
		goto b0
	}
	hx = m.G16
	cY = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < cY {
		goto cL
	}
	hy = m.G16
	*(*int32)(unsafe.Add(a, uint32(hy))) = cY + 1
cL:
	hz = m.G16
	Fn662(m, b+288, i, hz)
	a = m.M
	nS = *(*int64)(unsafe.Add(a, uint32(b)+288))
	hA = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = hA
	*(*int64)(unsafe.Add(a, uint32(l0))) = nS
	goto a
aC:
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	hp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(hp)+87)))
	if hq&2 != 0 {
		goto b5
	}
	hr = m.G5
	cX = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < cX {
		goto cM
	}
	hs = m.G5
	*(*int32)(unsafe.Add(a, uint32(hs))) = cX + 1
cM:
	ht = m.G5
	Fn662(m, b+288, d, ht)
	a = m.M
	nR = *(*int64)(unsafe.Add(a, uint32(b)+288))
	hu = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = hu
	*(*int64)(unsafe.Add(a, uint32(l0))) = nR
	goto a
aB:
	cU = *(*int32)(unsafe.Add(a, uint32(l2)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	hi = m.G21
	if cV == hi {
		goto L
	}
	hj = m.G21
	hk = m.Env.PyType_IsSubtype(m, cV, hj)
	a = m.M
	if hk != 0 {
		goto L
	}
	hl = m.G21
	cW = *(*int32)(unsafe.Add(a, uint32(hl)))
	if 1073741823 < cW {
		goto cN
	}
	hm = m.G21
	*(*int32)(unsafe.Add(a, uint32(hm))) = cW + 1
cN:
	hn = m.G21
	Fn662(m, b+288, cU, hn)
	a = m.M
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+288))
	ho = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ho
	*(*int64)(unsafe.Add(a, uint32(l0))) = nQ
	goto a
aA:
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	hc = *(*int32)(unsafe.Add(a, uint32(W)+4))
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(hc)+87)))
	if hd&8 != 0 {
		goto ca
	}
	he = m.G25
	cT = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < cT {
		goto cO
	}
	hf = m.G25
	*(*int32)(unsafe.Add(a, uint32(hf))) = cT + 1
cO:
	hg = m.G25
	Fn662(m, b+288, W, hg)
	a = m.M
	nP = *(*int64)(unsafe.Add(a, uint32(b)+288))
	hh = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = hh
	*(*int64)(unsafe.Add(a, uint32(l0))) = nP
	goto a
az:
	aH = *(*int32)(unsafe.Add(a, uint32(l2)))
	g6 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(g6)+87)))
	if g7&16 != 0 {
		goto cb
	}
	g8 = m.G6
	cS = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < cS {
		goto cP
	}
	g9 = m.G6
	*(*int32)(unsafe.Add(a, uint32(g9))) = cS + 1
cP:
	ha = m.G6
	Fn662(m, b+288, aH, ha)
	a = m.M
	nO = *(*int64)(unsafe.Add(a, uint32(b)+288))
	hb = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = hb
	*(*int64)(unsafe.Add(a, uint32(l0))) = nO
	goto a
ay:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 4294967296
	cO = *(*int32)(unsafe.Add(a, uint32(l2)))
	cP = m.Env.PyObject_Str(m, cO)
	a = m.M
	if cP != 0 {
		goto cQ
	}
	Fn239(m, b+296)
	a = m.M
	nK = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = nK
	nL = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = nN
	cQ = 1
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cQ
	g2 = m.G1
	g3 = Fn425(m, cO, b+136, b+72, g2+518148)
	a = m.M
	if g3 != 0 {
		goto bq
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn647(m, l0, l3, cR, g5)
	a = m.M
	if g4 == 0 {
		goto a
	}
	m.Env.Free(m, cR)
	a = m.M
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = aG + 4
	g1 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(g1+aG))) = 1819047278
	goto a
cS:
	g0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aG = g0
	goto s
aX:
	cK = *(*int32)(unsafe.Add(a, uint32(l3)))
	gV = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	cL = 8
	cM = cK << 1
	if uint32(aD) < uint32(cM) {
		goto cT
	}
	aE = aD
cU:
	if uint32(aE) < uint32(cL) {
		goto cV
	}
	aF = aE
cW:
	Fn259(m, y+4, cK, gV, aF, cI, cI)
	a = m.M
	gW = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if gW != 1 {
		goto cX
	}
	gX = *(*int32)(unsafe.Add(a, uint32(y)+8))
	gY = *(*int32)(unsafe.Add(a, uint32(y)+12))
	Fn257(m, gX, gY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cT:
	aE = cM
	goto cU
cV:
	aF = cL
	goto cW
cX:
	gZ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aF
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = gZ
	m.G0 = y + 16
	goto cS
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cP
	cQ = cN
	goto cR
cD:
	id = m.G1
	Fn449(m, b+288, id+604900, b+136)
	a = m.M
	ie = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if ie != 0 {
		goto bo
	}
	ig = *(*int32)(unsafe.Add(a, uint32(b)+292))
	da = ig
	goto cE
O:
	Fn662(m, b+288, dc, aN)
	a = m.M
	ob = *(*int64)(unsafe.Add(a, uint32(b)+288))
	im = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = im
	*(*int64)(unsafe.Add(a, uint32(l0))) = ob
	goto a
cY:
	aN = *(*int32)(unsafe.Add(a, uint32(il)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dd {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = dd + 1
	goto O
cC:
	il = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.G0 = f + 80
	goto cY
P:
	Fn662(m, b+288, de, aP)
	a = m.M
	og = *(*int64)(unsafe.Add(a, uint32(b)+288))
	ir = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ir
	*(*int64)(unsafe.Add(a, uint32(l0))) = og
	goto a
cZ:
	aP = *(*int32)(unsafe.Add(a, uint32(iq)))
	df = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < df {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = df + 1
	goto P
cB:
	iq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.G0 = g + 80
	goto cZ
Q:
	Fn662(m, b+288, dg, aR)
	a = m.M
	ol = *(*int64)(unsafe.Add(a, uint32(b)+288))
	iw = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = iw
	*(*int64)(unsafe.Add(a, uint32(l0))) = ol
	goto a
c0:
	aR = *(*int32)(unsafe.Add(a, uint32(iv)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dh {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = dh + 1
	goto Q
cA:
	iv = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.G0 = h + 80
	goto c0
cz:
	R = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if R == 0 {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = R
	aS = b + 72
	iy = m.G0
	H = iy - 16
	m.G0 = H
	iz = *(*int32)(unsafe.Add(a, uint32(l4)+204))
	di = *(*int32)(unsafe.Add(a, uint32(b+288)))
	iA = *(*int32)(unsafe.Add(a, uint32(di)+72))
	*(*int32)(unsafe.Add(a, uint32(l4)+204)) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(di)+64))
	Fn618(m, H+4, iB+8, l2, l3, l4)
	a = m.M
	iC = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if iC == -1 {
		goto c2
	}
	iD = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = iD
	oq = *(*int64)(unsafe.Add(a, uint32(H)+4))
	*(*int64)(unsafe.Add(a, uint32(aS))) = oq
c3:
	*(*int32)(unsafe.Add(a, uint32(l4)+204)) = iz
	m.G0 = H + 16
	dj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dj {
		goto e
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dk
	if dk != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto e
c1:
	dl = b + 288
	iE = *(*int32)(unsafe.Add(a, uint32(l2)))
	iF = *(*int32)(unsafe.Add(a, uint32(iE+4)))
	Fn396(m, dl, iF)
	a = m.M
	Fn626(m, b+72, dl)
	a = m.M
	goto e
c2:
	*(*int32)(unsafe.Add(a, uint32(aS))) = -1
	goto c3
cu:
	iJ = m.G1
	iK = Fn272(m, iJ+503656, b+288)
	a = m.M
	dm = iK
	goto cv
cw:
	iN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(iN)+87)))
	if iO&32 != 0 {
		goto c4
	}
	iP = m.G14
	dn = *(*int32)(unsafe.Add(a, uint32(iP)))
	if 1073741824 <= dn {
		goto c5
	}
	iQ = m.G14
	*(*int32)(unsafe.Add(a, uint32(iQ))) = dn + 1
c5:
	do = b + 288
	iR = m.G14
	Fn271(m, do, j, iR)
	a = m.M
	Fn626(m, b+72, do)
	a = m.M
	goto b
cx:
	Fn189(m, b+208)
	a = m.M
	goto cy
c4:
	I = b + 288
	iS = m.G0
	c = iS - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 6
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 11
	aU = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aU + 54803
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aU + 54814
	iT = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = c + 79
	if iT != 2 {
		goto c6
	}
	iU = m.G1
	dp = iU + 604724
c7:
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = dp
	dq = 0
c8:
	*(*int32)(unsafe.Add(a, uint32(I))) = dq
	m.G0 = c + 80
	iY = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if iY != 0 {
		goto aZ
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+292))
	dr = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dr {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dr + 1
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = iZ
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = j
	ds = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ds
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ds
	Fn1238(m, b+72, b+288, l4, l3)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dt {
		goto b
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = du
	if du != 0 {
		goto b
	}
	goto t
da:
	oy = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(I)+32)) = oy
	oz = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = oA
	oB = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = oB
	dq = 1
	goto c8
c6:
	iV = m.G1
	Fn453(m, c+24, iV+604720, c+64)
	a = m.M
	iW = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if iW != 0 {
		goto da
	}
	iX = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dp = iX
	goto c7
cs:
	i1 = m.G1
	i2 = Fn272(m, i1+503672, b+288)
	a = m.M
	dv = i2
	goto ct
cp:
	i8 = m.G1
	Fn449(m, b+288, i8+604880, b+136)
	a = m.M
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if i9 != 0 {
		goto bn
	}
	ja = *(*int32)(unsafe.Add(a, uint32(b)+292))
	dw = ja
	goto cq
ck:
	jd = m.G1
	je = Fn272(m, jd+503528, b+288)
	a = m.M
	dy = je
	goto cl
cm:
	Fn661(m, b+72, T, l3)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dz {
		goto l
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dA
	if dA != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto l
cn:
	Fn189(m, b+136)
	a = m.M
	goto co
cg:
	jC = *(*int32)(unsafe.Add(a, uint32(l3)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 3 < uint32(jC-a3) {
		a4 = a3
		goto db
	}
	dG = 1
	Fn255(m, l3, a3, 4, dG, dG)
	a = m.M
	jD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	a4 = jD
db:
	jE = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(jE+a4))) = 1702195828
	dH = a4 + 4
	goto ci
R:
	jK = *(*int32)(unsafe.Add(a, uint32(l3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 3 < uint32(jK-a5) {
		a6 = a5
		goto dc
	}
	dJ = 1
	Fn255(m, l3, a5, 4, dJ, dJ)
	a = m.M
	jL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	a6 = jL
dc:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = a6 + 4
	jM = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(jM+a6))) = 1819047278
	goto d
dd:
	if -1 < base.I64_reinterpret_f64(V) {
		goto de
	}
	jI = m.G1
	Fn647(m, l0, l3, jI+42092, 9)
	a = m.M
	goto d
df:
	jH = m.G1
	Fn647(m, l0, l3, jH+75225, 3)
	a = m.M
	goto d
cf:
	switch dI & 255 {
	default:
		goto R
	case 1:
		goto N
	case 2:
		goto dd
	}
ce:
	switch dI & 255 {
	default:
		goto R
	case 1:
		goto N
	case 2:
		goto df
	}
de:
	jJ = m.G1
	Fn647(m, l0, l3, jJ+42101, 8)
	a = m.M
	goto d
cc:
	jP = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn647(m, b+288, l3, dK, jP)
	a = m.M
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if jQ != -1 {
		jR = *(*int32)(unsafe.Add(a, uint32(b)+296))
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = jR
		oU = *(*int64)(unsafe.Add(a, uint32(b)+288))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = oU
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -1
	goto M
cd:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
b9:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gD
	ac = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	ad = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	if ad == 0 {
		goto g
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ad)))
	if dR < 1073741824 {
		goto bm
	}
	goto g
b4:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gE
	ag = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	ah = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	if ah == 0 {
		goto h
	}
	dY = *(*int32)(unsafe.Add(a, uint32(ah)))
	if dY < 1073741824 {
		goto bl
	}
	goto h
bZ:
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gF
	d4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < d4 {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = d4 + 1
dg:
	z = Fn365(m, F)
	a = m.M
m:
	Fn297(m, b+288, z)
	a = m.M
	kl = *(*int32)(unsafe.Add(a, uint32(b)+288))
	switch kl {
	case 0:
		goto dh
	default:
	case 2:
		goto di
	}
	oW = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = oX
	oY = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = oZ
	bm = m.G1
	km = m.G0
	k = km - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(k))) = bm + 206343
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bm + 525636
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b + 136
	d5 = m.G2
	gG = 32
	d6 = 8
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = base.I64_extend_i32_u(d5+28)<<(uint(gG)%64) | base.I64_extend_i32_u(k+d6)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = base.I64_extend_i32_u(d5+d6)<<(uint(gG)%64) | base.I64_extend_i32_u(k)
	kn = m.G1
	Fn217(m, kn+3518, k+16, bm+526580)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dh:
	ku = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ku
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b + 120
	Fn1240(m, b+288, b+40, b+136)
	a = m.M
	kv = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if kv == -1 {
		goto dj
	}
	kw = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = kw
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = o1
	br = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ea = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ea {
		goto S
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = eb
	if eb != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
S:
	ec = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ec {
		goto T
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ed
	if ed != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
T:
	Fn367(m, b+72)
	a = m.M
	goto a
di:
	d7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d7 {
		goto U
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d8
	if d8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
U:
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = o0
	bn = b + 288
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if ko == 1 {
		goto dk
	}
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+1)))
	if kp == 0 {
		goto dl
	}
	J = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	kq = *(*int32)(unsafe.Add(a, uint32(J)))
	bo = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if kq != bo {
		bq = bo
		goto dm
	}
	bp = 1
	Fn255(m, J, bo, bp, bp, bp)
	a = m.M
	kr = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bq = kr
dm:
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = bq + 1
	ks = *(*int32)(unsafe.Add(a, uint32(J)+4))
	kt = 93
	*(*uint8)(unsafe.Add(a, uint32(ks+bq))) = uint8(kt)
dl:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	Fn367(m, b+72)
	a = m.M
	goto a
dk:
	d9 = m.G1
	Fn296(m, d9+211340, 40, d9+516052)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dj:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ee = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ee {
		goto m
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = ef
	if ef != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	goto m
bV:
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gH
	A = Fn370(m, X)
	a = m.M
n:
	Fn297(m, b+288, A)
	a = m.M
	kG = *(*int32)(unsafe.Add(a, uint32(b)+288))
	switch kG {
	case 0:
		goto dn
	default:
	case 2:
		goto do
	}
	o2 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = o2
	o3 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = o3
	o4 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = o4
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o5
	by = m.G1
	kH = m.G0
	l = kH - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(l))) = by + 206377
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = by + 525636
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = b + 136
	el = m.G2
	gI = 32
	em = 8
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = base.I64_extend_i32_u(el+28)<<(uint(gI)%64) | base.I64_extend_i32_u(l+em)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = base.I64_extend_i32_u(el+em)<<(uint(gI)%64) | base.I64_extend_i32_u(l)
	kI = m.G1
	Fn217(m, kI+3518, l+16, by+526596)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dn:
	kP = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = kP
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b + 120
	Fn1240(m, b+288, b+40, b+136)
	a = m.M
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if kQ == -1 {
		goto dp
	}
	kR = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = kR
	o7 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = o7
	bD = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eq = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < eq {
		goto V
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = er
	if er != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
V:
	es = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < es {
		goto W
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = et
	if et != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
W:
	Fn367(m, b+72)
	a = m.M
	goto a
do:
	en = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < en {
		goto X
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eo
	if eo != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
X:
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = o6
	bz = b + 288
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if kJ == 1 {
		goto dq
	}
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+1)))
	if kK == 0 {
		goto dr
	}
	K = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	kL = *(*int32)(unsafe.Add(a, uint32(K)))
	bA = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if kL != bA {
		bC = bA
		goto ds
	}
	bB = 1
	Fn255(m, K, bA, bB, bB, bB)
	a = m.M
	kM = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bC = kM
ds:
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = bC + 1
	kN = *(*int32)(unsafe.Add(a, uint32(K)+4))
	kO = 93
	*(*uint8)(unsafe.Add(a, uint32(kN+bC))) = uint8(kO)
dr:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	Fn367(m, b+72)
	a = m.M
	goto a
dq:
	ep = m.G1
	Fn296(m, ep+211340, 40, ep+516052)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dp:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eu = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < eu {
		goto n
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = ev
	if ev != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	goto n
bQ:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gJ
	ao = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	ap = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	if ap == 0 {
		goto i
	}
	eB = *(*int32)(unsafe.Add(a, uint32(ap)))
	if eB < 1073741824 {
		goto bk
	}
	goto i
bL:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
bJ:
	pe = *(*int64)(unsafe.Add(a, uint32(b)+292))
	*(*int64)(unsafe.Add(a, uint32(b))) = pe
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k5
	Fn1242(m, b+288, b, l4, l3)
	a = m.M
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if k6 != -1 {
		k7 = *(*int32)(unsafe.Add(a, uint32(b)+296))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k7
		pf = *(*int64)(unsafe.Add(a, uint32(b)+288))
		*(*int64)(unsafe.Add(a, uint32(l0))) = pf
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
G:
	lg = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	lh = 123
	*(*uint8)(unsafe.Add(a, uint32(lg+bQ))) = uint8(lh)
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = bQ + 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = base.I64_extend_i32_u(l3)<<32 | 256
	li = m.G1
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(li)+uint32(_consts[13]))))
	if lj == 3 {
		goto dt
	}
	Fn406(m)
	a = m.M
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	lk = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if bL != lk {
		goto Y
	}
	eK = t
du:
	ll = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ll == -1 {
		goto bj
	}
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bR
	lm = m.Env.PyDict_Next(m, eK, b+76, b+136, b+288)
	a = m.M
	if lm == bR {
		goto dv
	}
	ln = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ln + -1
	q = *(*int32)(unsafe.Add(a, uint32(b)+136))
	eL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eL {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = eL + 1
dw:
	r = *(*int32)(unsafe.Add(a, uint32(b)+288))
	eM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eM {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = eM + 1
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	Fn454(m, b+288, b+244, l4)
	a = m.M
	lo = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if lo != 1 {
		goto dy
	}
	pg = *(*int64)(unsafe.Add(a, uint32(b)+296))
	ph = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ph
	pi = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = pi
	pj = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = pj
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = pg
	Fn626(m, b+40, b+136)
	a = m.M
f:
	e1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < e1 {
		goto Z
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = e2
	if e2 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Z:
	e3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e3 {
		goto aa
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = e4
	if e4 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aa:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	e5 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < e5 {
		goto ab
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = e6
	if e6 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
ab:
	lG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if lG == -1 {
		goto j
	}
	lH = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = lH
	pl = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0))) = pl
	goto a
dz:
	lf = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	bQ = lf
	goto G
bH:
	eH = *(*int32)(unsafe.Add(a, uint32(l3)))
	la = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	eI = 8
	eJ = eH << 1
	if uint32(bN) < uint32(eJ) {
		goto dA
	}
	bO = bN
dB:
	if uint32(bO) < uint32(eI) {
		goto dC
	}
	bP = bO
dD:
	Fn259(m, B+4, eH, la, bP, aq, aq)
	a = m.M
	lb = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if lb != 1 {
		goto dE
	}
	lc = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ld = *(*int32)(unsafe.Add(a, uint32(B)+12))
	Fn257(m, lc, ld)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dA:
	bO = eJ
	goto dB
dC:
	bP = eI
	goto dD
dE:
	le = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = bP
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = le
	m.G0 = B + 16
	goto dz
Y:
	fg = m.G1
	lK = m.G0
	u = lK - 32
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = fg + 50908
	lL = 1
	*(*uint16)(unsafe.Add(a, uint32(u)+28)) = uint16(lL)
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = fg + 495620
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = u + 12
	Fn2772(m, u+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dF:
	goto Y
c:
	fb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fb {
		goto ac
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fc
	if fc != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ac:
	fd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fd {
		goto ad
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fe
	if fe != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ad:
	lI = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ff = *(*int32)(unsafe.Add(a, uint32(b)+72))
	lJ = *(*int32)(unsafe.Add(a, uint32(ff)+8))
	if lI == lJ {
		eK = ff
		goto du
	}
	goto dF
dG:
	au = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = eU
	av = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = eV
	if av == 0 {
		goto o
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < e7 {
		goto o
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = e8
	if e8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
o:
	if au == 0 {
		goto c
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < e9 {
		goto c
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fa
	if fa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	goto c
dy:
	lz = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if lz != 1 {
		goto c
	}
	lA = *(*int32)(unsafe.Add(a, uint32(b)+296))
	eU = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	lB = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = lB
	eV = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = lA
	lC = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[14])))
	eW = lD + 8
	Fn1243(m, b+288, b+120, b+244, eW, b+32, eW, l4)
	a = m.M
	lE = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if lE == -1 {
		goto dG
	}
	lF = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lF
	pk = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = pk
	as = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = eU
	at = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = eV
	if at == 0 {
		goto p
	}
	eX = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eX {
		goto p
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eY
	if eY != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
p:
	if as == 0 {
		goto f
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eZ {
		goto f
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = e0
	if e0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	goto f
dv:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	eN = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < eN {
		goto ae
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = eO
	if eO != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
ae:
	eP = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if eP&1 != 0 {
		goto bi
	}
	if eP&65280 == 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+124))
	lp = *(*int32)(unsafe.Add(a, uint32(s)))
	bT = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if lp != bT {
		bX = bT
		goto af
	}
	ar = 1
	lq = m.G0
	C = lq - 16
	m.G0 = C
	bU = ar + bT
	if uint32(ar) <= uint32(bU) {
		goto dH
	}
	eQ = 0
	Fn257(m, eQ, eQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = bX + 1
	lx = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ly = 125
	*(*uint8)(unsafe.Add(a, uint32(lx+bX))) = uint8(ly)
	goto j
dI:
	lw = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bX = lw
	goto af
dH:
	eR = *(*int32)(unsafe.Add(a, uint32(s)))
	lr = *(*int32)(unsafe.Add(a, uint32(s)+4))
	eS = 8
	eT = eR << 1
	if uint32(bU) < uint32(eT) {
		goto dJ
	}
	bV = bU
dK:
	if uint32(bV) < uint32(eS) {
		goto dL
	}
	bW = bV
dM:
	Fn259(m, C+4, eR, lr, bW, ar, ar)
	a = m.M
	ls = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if ls != 1 {
		goto dN
	}
	lt = *(*int32)(unsafe.Add(a, uint32(C)+8))
	lu = *(*int32)(unsafe.Add(a, uint32(C)+12))
	Fn257(m, lt, lu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dJ:
	bV = eT
	goto dK
dL:
	bW = eS
	goto dM
dN:
	lv = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(s))) = bW
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = lv
	m.G0 = C + 16
	goto dI
by:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gM
	ax = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	ay = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	if ay == 0 {
		goto k
	}
	fl = *(*int32)(unsafe.Add(a, uint32(ay)))
	if fl < 1073741824 {
		goto bh
	}
	goto k
bu:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	mc = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if mc == 0 {
		goto a
	}
	m.Env.Free(m, b2)
	a = m.M
	goto a
bt:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
br:
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+197)))
	if mj != 0 {
		goto dO
	}
	mk = *(*int32)(unsafe.Add(a, uint32(l2)))
	L = *(*int32)(unsafe.Add(a, uint32(mk)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741824 <= fr {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = fr + 1
dP:
	fs = m.G2
	ft = b + 136
	Fn349(m, ft, L)
	a = m.M
	gN = 32
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_extend_i32_u(fs+43)<<(uint(gN)%64) | base.I64_extend_i32_u(ft)
	fu = m.G1
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = base.I64_extend_i32_u(fs+8)<<(uint(gN)%64) | base.I64_extend_i32_u(fu+500504)
	Fn837(m, b+108, fu+2937, b+288)
	a = m.M
	ml = *(*int32)(unsafe.Add(a, uint32(b)+136))
	mm = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn352(m, ml, mm)
	a = m.M
	fv = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fv {
		goto ag
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fw
	if fw != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ag:
	Fn656(m, b+288, b+108)
	a = m.M
	mn = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = mn
	pv = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = pv
	goto a
bs:
	az = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = az
	Fn624(m, l0, b+40, l3, l4)
	a = m.M
	fp = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fp {
		goto a
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fq
	if fq != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	goto a
dO:
	mo = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn397(m, b+288, mo)
	a = m.M
	mp = *(*int32)(unsafe.Add(a, uint32(b)+288))
	fx = *(*int32)(unsafe.Add(a, uint32(b)+292))
	mq = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Fn647(m, l0, l3, fx, mq)
	a = m.M
	if mp < 1 {
		goto a
	}
	m.Env.Free(m, fx)
	a = m.M
	goto a
bf:
	D = *(*int32)(unsafe.Add(a, uint32(b)+292))
	w = b + 296
	b6 = 0
dQ:
	Fn297(m, b+288, D)
	a = m.M
	fI = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if fI == 2 {
		goto dR
	}
	mC = *(*int32)(unsafe.Add(a, uint32(b)+292))
	pO = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = pO
	pP = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = pP
	pQ = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = pQ
	pR = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = pR
	if fI&1 == 0 {
		goto dS
	}
	pS = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = pS
	pT = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = pT
	pU = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = pU
	pV = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = pV
	Fn623(m, b+136, b+288)
	a = m.M
	pW = *(*int64)(unsafe.Add(a, uint32(b)+136))
	mD = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = mD
	*(*int64)(unsafe.Add(a, uint32(l0))) = pW
q:
	fO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fO {
		goto ah
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fP
	if fP != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ah:
	Fn411(m, b+40)
	a = m.M
	goto a
ai:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+244))
	fQ = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < fQ {
		goto aj
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = fR
	if fR != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
aj:
	b6 = b6 + 1
	goto dQ
dT:
	Fn367(m, b+288)
	a = m.M
	goto ai
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = mC
	Fn414(m, b+288, b+40, b6)
	a = m.M
	mK = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if mK != 1 {
		goto dU
	}
	pY = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = pY
	pZ = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = pZ
	p0 = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = p0
	p1 = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p1
	Fn623(m, b+120, b+136)
	a = m.M
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	mL = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = mL
	*(*int64)(unsafe.Add(a, uint32(l0))) = p2
dV:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+244))
	fM = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < fM {
		goto q
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = fN
	if fN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	goto q
dR:
	fJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fJ {
		goto ak
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fK
	if fK != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ak:
	pX = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = pX
	b7 = b + 288
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if mE == 1 {
		goto dW
	}
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+1)))
	if mF == 0 {
		goto dX
	}
	N = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	mG = *(*int32)(unsafe.Add(a, uint32(N)))
	b8 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if mG != b8 {
		ca = b8
		goto dY
	}
	b9 = 1
	Fn255(m, N, b8, b9, b9, b9)
	a = m.M
	mH = *(*int32)(unsafe.Add(a, uint32(N)+8))
	ca = mH
dY:
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ca + 1
	mI = *(*int32)(unsafe.Add(a, uint32(N)+4))
	mJ = 93
	*(*uint8)(unsafe.Add(a, uint32(mI+ca))) = uint8(mJ)
dX:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	Fn411(m, b+40)
	a = m.M
	goto a
dW:
	fL = m.G1
	Fn296(m, fL+211340, 40, fL+516052)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dU:
	mM = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if mM != 1 {
		goto ai
	}
	mN = *(*int32)(unsafe.Add(a, uint32(b)+296))
	p3 = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	mO = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = mO
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = mN
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = p3
	mP = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = mP + 44
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 244
	Fn1240(m, b+136, b+32, b+120)
	a = m.M
	mQ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if mQ == -1 {
		goto dT
	}
	mR = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = mR
	p4 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0))) = p4
	Fn367(m, b+288)
	a = m.M
	goto dV
bd:
	E = *(*int32)(unsafe.Add(a, uint32(b)+292))
	x = b + 296
	cd = 0
dZ:
	Fn297(m, b+288, E)
	a = m.M
	fV = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if fV == 2 {
		goto d0
	}
	mU = *(*int32)(unsafe.Add(a, uint32(b)+292))
	qe = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = qe
	qf = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = qf
	qg = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = qg
	qh = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = qh
	if fV&1 == 0 {
		goto d1
	}
	qi = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = qi
	qj = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = qj
	qk = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = qk
	ql = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ql
	Fn623(m, b+136, b+288)
	a = m.M
	qm = *(*int64)(unsafe.Add(a, uint32(b)+136))
	mV = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = mV
	*(*int64)(unsafe.Add(a, uint32(l0))) = qm
r:
	f1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < f1 {
		goto al
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = f2
	if f2 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
al:
	Fn411(m, b+40)
	a = m.M
	goto a
am:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+244))
	f3 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < f3 {
		goto an
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = f4
	if f4 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
an:
	cd = cd + 1
	goto dZ
d2:
	Fn367(m, b+288)
	a = m.M
	goto am
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = mU
	Fn414(m, b+288, b+40, cd)
	a = m.M
	m2 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if m2 != 1 {
		goto d3
	}
	qo = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = qo
	qp = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = qp
	qq = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = qq
	qr = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = qr
	Fn623(m, b+120, b+136)
	a = m.M
	qs = *(*int64)(unsafe.Add(a, uint32(b)+120))
	m3 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = m3
	*(*int64)(unsafe.Add(a, uint32(l0))) = qs
d4:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+244))
	fZ = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < fZ {
		goto r
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = f0
	if f0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
	goto r
d0:
	fW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fW {
		goto ao
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fX
	if fX != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ao:
	qn = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = qn
	ce = b + 288
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	if mW == 1 {
		goto d5
	}
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+1)))
	if mX == 0 {
		goto d6
	}
	O = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	mY = *(*int32)(unsafe.Add(a, uint32(O)))
	cf = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if mY != cf {
		ch = cf
		goto d7
	}
	cg = 1
	Fn255(m, O, cf, cg, cg, cg)
	a = m.M
	mZ = *(*int32)(unsafe.Add(a, uint32(O)+8))
	ch = mZ
d7:
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = ch + 1
	m0 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	m1 = 93
	*(*uint8)(unsafe.Add(a, uint32(m0+ch))) = uint8(m1)
d6:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	Fn411(m, b+40)
	a = m.M
	goto a
d5:
	fY = m.G1
	Fn296(m, fY+211340, 40, fY+516052)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d3:
	m4 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if m4 != 1 {
		goto am
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	qt = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	m6 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = m6
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = m5
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = qt
	m7 = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = m7 + 44
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 244
	Fn1240(m, b+136, b+32, b+120)
	a = m.M
	m8 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if m8 == -1 {
		goto d2
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = m9
	qu = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0))) = qu
	Fn367(m, b+288)
	a = m.M
	goto d4
z:
	if 1073741823 < cq {
		goto ap
	}
	gh = cq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gh
	if gh != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ap:
	qC = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = qC
	cr = b + 288
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	if nj == 1 {
		goto d8
	}
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+1)))
	if nk == 0 {
		goto d9
	}
	P = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	nl = *(*int32)(unsafe.Add(a, uint32(P)))
	cs = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if nl != cs {
		cu = cs
		goto ea
	}
	ct = 1
	Fn255(m, P, cs, ct, ct, ct)
	a = m.M
	nm = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cu = nm
ea:
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = cu + 1
	nn = *(*int32)(unsafe.Add(a, uint32(P)+4))
	no = 93
	*(*uint8)(unsafe.Add(a, uint32(nn+cu))) = uint8(no)
d9:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	Fn411(m, b+72)
	a = m.M
	goto a
eb:
	ni = *(*int32)(unsafe.Add(a, uint32(i)))
	cq = ni
	goto z
aq:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ge = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < ge {
		goto ar
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = gf
	if gf != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
ar:
	gg = cl + 1
	if f8 != gg {
		cl = gg
		cm = cm + 4
		goto a9
	}
	goto eb
ec:
	Fn367(m, b+288)
	a = m.M
	goto aq
bb:
	nc = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if nc != 1 {
		goto aq
	}
	nd = *(*int32)(unsafe.Add(a, uint32(b)+296))
	qA = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	ne = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = ne
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = nd
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = qA
	nf = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = nf + 44
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 32
	Fn1240(m, b+136, b+120, b+40)
	a = m.M
	ng = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ng == -1 {
		goto ec
	}
	nh = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = nh
	qB = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0))) = qB
	Fn367(m, b+288)
	a = m.M
	goto bc
d8:
	gi = m.G1
	Fn296(m, gi+211340, 40, gi+516052)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if 1073741823 < cC {
		goto as
	}
	gy = cC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gy
	if gy != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
as:
	qK = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = qK
	cD = b + 288
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	if nz == 1 {
		goto ed
	}
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+1)))
	if nA == 0 {
		goto ee
	}
	Q = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	nB = *(*int32)(unsafe.Add(a, uint32(Q)))
	cE = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if nB != cE {
		cG = cE
		goto ef
	}
	cF = 1
	Fn255(m, Q, cE, cF, cF, cF)
	a = m.M
	nC = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	cG = nC
ef:
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = cG + 1
	nD = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	nE = 93
	*(*uint8)(unsafe.Add(a, uint32(nD+cG))) = uint8(nE)
ee:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	Fn411(m, b+72)
	a = m.M
	goto a
eg:
	ny = *(*int32)(unsafe.Add(a, uint32(d)))
	cC = ny
	goto v
at:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+32))
	gt = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < gt {
		goto au
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = gu
	if gu != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
au:
	gv = cy + 1
	gw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(cw) < uint32(gw) {
		goto eh
	}
	gx = gw
ei:
	if uint32(gv) < uint32(gx) {
		cx = cx + 4
		cy = gv
		goto a4
	}
	goto eg
ej:
	Fn367(m, b+288)
	a = m.M
	goto at
a6:
	ns = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if ns != 1 {
		goto at
	}
	nt = *(*int32)(unsafe.Add(a, uint32(b)+296))
	qI = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	nu = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = nu
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = nt
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = qI
	nv = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = nv + 44
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 32
	Fn1240(m, b+136, b+120, b+40)
	a = m.M
	nw = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if nw == -1 {
		goto ej
	}
	nx = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = nx
	qJ = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0))) = qJ
	Fn367(m, b+288)
	a = m.M
	goto a7
eh:
	gx = cw
	goto ei
ed:
	gz = m.G1
	Fn296(m, gz+211340, 40, gz+516052)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
}
func Fn1915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var kX, b, bn, cd, kY, fv, fw, fx, bg, fy, kZ, k0, k1, k2, bo, k3 int32
	var k4, k5, fz, k6, k7, k8, bp, k9, la, lb, fA, lc, dv, ld, le, lf int32
	var lg, lh, fB, ce, bq, r, fC, fD, br, fE, cf, fF, li, lj, lk, ll int32
	var bs, lm, ln, lo, s, fG, fH, bt, fI, fJ, lp, dw, dx, lq, D, fK int32
	var fL, lr, ak, bh, bi, dy, ls, dz, dA, dB, lt, lu, fM, bj, lv, dC int32
	var dD, bk, dE, bl, dF, fN, dG, dH, lw, dI, fO, fP, E, dJ, fQ, fR int32
	var dK, al, fS, aE, t, F, u, ad, dL, lx, j, c, ly, lz, fT, fU int32
	var cg, lA, fV, fW, ch, fX, ci, dM, dN, v, cj, lB, bu, fY, lC, lD int32
	var dO, ck, lE, aF, dP, fZ, lF, f0, dQ, lG, lH, lI, lJ, lK, dR, bv int32
	var f1, f2, f3, f4, f5, dS, lL, aG, dT, f6, lM, f7, dU, lN, lO, lP int32
	var lQ, lR, f8, cl, f9, lS, cm, lT, aH, dV, ga, lU, gb, dW, lV, lW int32
	var lX, lY, gc, dX, cn, gd, bw, ge, lZ, dY, gf, l4, l5, l6, co, gg int32
	var l7, dZ, G, gh, gi, l8, l9, ma, mb, d0, d1, d2, d3, d4, o, d5 int32
	var ae, bm, f, af, gj, gk, mc, md, gl, gm, gn, gp, gq, gr, gs, gt int32
	var me, cp, cq, cr, gu, gv, gw, gx, cs, bx, mf, mg, mh, mi, mj, d6 int32
	var ct, mk, cu, gy, ml, d7, H, gz, gA, am, gB, gC, gD, gE, aI, d8 int32
	var gF, mm, by, mn, cv, mo, aJ, d9, gG, ea, gH, mp, gI, eb, ec, mq int32
	var mr, ms, mt, mu, mv, ed, ee, gJ, ef, eg, gK, gL, gM, gN, gO, gP int32
	var eh, mw, aK, ei, gQ, mx, gR, ej, my, mz, mA, mB, mC, gS, cw, gT int32
	var cx, gU, gV, gW, gX, gY, cy, ek, mD, bz, bA, mE, mF, gZ, g0, aL int32
	var aM, aN, aO, aP, mG, mH, g1, g2, an, ao, ap, aq, ar, g3, g4, g5 int32
	var g6, I, J, K, g7, g8, g9, ha, hb, hc, hd, he, hf, mI, mJ, hg int32
	var hh, el, mK, L, cz, hi, hj, em, as, aQ, w, N, x, mL, d, en int32
	var k, mM, mN, mO, mP, mQ, mR, hk, hl, cA, mS, hm, hn, cB, ho, cC int32
	var eo, y, cD, mT, bB, hp, mU, mV, ep, cE, mW, aR, eq, hq, mX, hr int32
	var er, mY, mZ, m0, m1, m2, es, bC, hs, ht, hu, hv, hw, et, m3, aS int32
	var eu, hx, m4, hy, ev, m5, m6, m7, m8, m9, hz, cF, hA, na, cG, nb int32
	var aT, ew, hB, nc, hC, ex, nd, ne, nf, ng, nh, cH, hD, bD, hE, ni int32
	var ey, hF, nj, nk, nl, cI, hG, nm, ez, O, hH, hI, nn, no, np, nq int32
	var eA, eB, eC, eD, p, eE, ag, g, hJ, ah, hK, hL, nr, ns, hM, hN int32
	var hO, hP, hQ, hR, hS, hT, nt, cJ, cK, cL, hU, hV, hW, hX, cM, bE int32
	var nu, nv, nw, nx, ny, eF, cN, nz, cO, hY, nA, eG, P, hZ, h0, at int32
	var h1, h2, h3, h4, aU, eH, h5, nB, bF, nC, cP, nD, aV, eI, h6, eJ int32
	var h7, nE, h8, eK, eL, nF, nG, nH, nI, nJ, nK, eM, eN, h9, eO, eP int32
	var ia, ib, ic, id, ie, ig, eQ, nL, aW, eR, ih, nM, ii, eS, nN, nO int32
	var nP, nQ, nR, ij, cQ, ik, cR, il, im, in, io, ip, cS, iq, nS, bG int32
	var bH, nT, nU, ir, is, aX, aY, aZ, a0, nV, nW, it, iu, au, av, aw int32
	var ax, iv, iw, ix, iy, Q, R, S, iz, iA, iB, iC, iD, iE, iF, iG int32
	var nX, cT, cU, cV, bI, bJ, bK, iH, iI, iJ, iK, iL, bL, bM, bN, nY int32
	var nZ, eT, cW, iM, n0, n1, n2, n3, cX, iN, n4, iO, l, n5, iP, eU int32
	var n6, n7, n8, iQ, iR, iS, iT, n9, oa, eV, iU, iV, cY, iW, iX, ob int32
	var T, bO, iY, iZ, i0, eW, ay, a1, z, U, A, oc, e, eX, n, od int32
	var oe, of, og, oh, oi, i1, i2, cZ, oj, i3, i4, c0, i5, c1, eY, B int32
	var c2, ok, bP, i6, ol, om, eZ, c3, on, a2, e0, i7, oo, i8, e1, op int32
	var oq, or, os, ot, e2, bQ, i9, ja, jb, jc, jd, e3, ou, a3, e4, je int32
	var ov, jf, e5, ow, ox, oy, oz, oA, jg, c4, jh, oB, c5, oC, a4, e6 int32
	var ji, oD, jj, e7, oE, oF, oG, oH, oI, c6, jk, bR, jl, oJ, e8, jm int32
	var oK, oL, oM, c7, jn, oN, e9, V, jo, jp, oO, oP, oQ, oR, fa, fb int32
	var fc, fd, q, fe, ai, h, jq, aj, jr, js, oS, oT, jt, ju, jv, jw int32
	var jx, jy, jz, jA, oU, c8, c9, da, jB, jC, jD, jE, db, bS, oV, oW int32
	var oX, oY, oZ, ff, dc, o0, dd, jF, o1, fg, W, jG, jH, az, jI, jJ int32
	var jK, jL, a5, fh, jM, o2, bT, o3, de, o4, a6, fi, jN, fj, jO, o5 int32
	var jP, fk, fl, o6, o7, o8, o9, pa, pb, fm, fn, jQ, fo, fp, jR, jS int32
	var jT, jU, jV, jW, fq, pc, a7, fr, jX, pd, jY, fs, pe, pf, pg, ph int32
	var pi, jZ, df, j0, dg, j1, j2, j3, j4, j5, dh, j6, pj, bU, bV, pk int32
	var pl, j7, j8, a8, a9, ba, bb, pm, pn, j9, ka, aA, aB, aC, aD, kb int32
	var kc, kd, ke, X, Y, Z, kf, kg, kh, ki, kj, kk, kl, km, po, di int32
	var dj, dk, bW, bX, bY, kn, ko, kp, kq, kr, bZ, b0, b1, pp, dl, dm int32
	var dn, b2, b3, b4, ks, kt, ku, kv, kw, bc, i, bd, be, pq, pr, ft int32
	var kx, ky, do, kz, kA, C int32
	var ps, kB, kC, kD, kE, kF, pt, kG, kH, kI, kJ, kK, pu, pv, pw, px int64
	var py, pz, pA, pB, kL, kM, pC, pD, pE, pF, pG, pH, pI, pJ, pK, pL int64
	var pM, pN, pO, pP, pQ, pR, pS, pT, pU, pV, pW, pX, pY, pZ, p0, p1 int64
	var p2, p3, p4, p5, dp, p6, p7, p8, p9, qa, qb, qc, qd, qe, qf, b5 int64
	var aa, fu, qg, qh, kN, kO, qi, qj, qk, ql, qm, qn, qo, qp, qq, qr int64
	var kP, qs, qt, qu, qv, qw, qx, qy, qz, qA, qB, qC, qD, qE, qF, qG int64
	var qH, qI, qJ, qK, qL, qM, qN, qO, qP, qQ, qR, dq, qS, qT, qU, qV int64
	var qW, qX, qY, qZ, q0, q1, b6, ab, dr, b7, kQ, b8, q2, q3, q4, q5 int64
	var q6, q7, q8, q9, ra, kR, rb, rc, kS, kT, rd, re, rf, rg, rh, ri int64
	var rj, rk, rl, rm, kU, rn, ro, rp, rq, rr, rs, rt, ru, rv, rw, rx int64
	var ry, rz, rA, rB, rC, rD, rE, rF, rG, rH, rI, rJ, rK, rL, rM, ds int64
	var rN, rO, rP, rQ, rR, rS, rT, rU, rV, rW, b9, ac, dt, ca, kV, cb int64
	var rX, rY, du, cc, kW, bf, rZ, r0 int64
	kX = m.G0
	b = kX - 640
	m.G0 = b
	bn = 2
	cd = 1
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+36)))
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if fv == bn {
		goto a5
	}
	fw = fv
a6:
	if fw&1 != 0 {
		goto a7
	}
	fx = 0
	bg = *(*int32)(unsafe.Add(a, uint32(l2)))
	fy = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	kZ = m.G27
	if fy == kZ {
		ak = bn
		bh = cd
		bi = fx
		goto l
	}
	k0 = m.G27
	k1 = m.Env.PyType_IsSubtype(m, fy, k0)
	a = m.M
	if k1 != 0 {
		ak = bn
		bh = cd
		bi = fx
		goto l
	}
	k2 = m.G27
	bo = *(*int32)(unsafe.Add(a, uint32(k2)))
	if 1073741823 < bo {
		goto v
	}
	k3 = m.G27
	*(*int32)(unsafe.Add(a, uint32(k3))) = bo + 1
	if bo == 1073741823 {
		goto v
	}
	k4 = m.G27
	*(*int32)(unsafe.Add(a, uint32(k4))) = bo
	if bo != 0 {
		goto v
	}
	k5 = m.G27
	m.Env.X_Py_Dealloc(m, k5)
	a = m.M
v:
	fz = 0
	k6 = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	k7 = m.G14
	if k6 != k7 {
		goto a8
	}
	ak = fz
	bh = 0
	bi = 1
l:
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	dy = b + 16 | 4
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch ls {
	default:
		dB = ak
	case 1:
		goto a9
	case 2:
		dA = ak
		goto I
	}
J:
	lt = *(*int32)(unsafe.Add(a, uint32(dy)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = lt
	kM = *(*int64)(unsafe.Add(a, uint32(dy)))
	*(*int64)(unsafe.Add(a, uint32(b))) = kM
	lu = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	fM = 8
	bj = lu + fM
	lv = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	dC = lv + fM
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+37)))
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch base.I32_wrap_i64(kM) {
	default:
	case 1:
		goto ba
	case 2:
		goto bb
	}
	fN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(fN)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741824 <= dH {
		dI = dG
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = dH + 1
	lw = *(*int32)(unsafe.Add(a, uint32(fN)))
	dI = lw
bc:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fO
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dI
	fP = *(*int32)(unsafe.Add(a, uint32(dI)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fP
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fP
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == fO {
		goto bd
	}
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 34359738368
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+37)))
	Fn2037(m, b+152, fQ, b+80)
	a = m.M
	pC = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = pC
	pD = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = pD
	pE = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = pE
	pF = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = pF
	pG = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = pG
	pH = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = pH
	pI = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = pI
	pJ = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = pJ
	fR = b + 436
	dK = b + 308
	al = b + 576
	fS = 8
	aE = dH
	t = dJ
	F = dJ
	u = fS
	ad = fS
m:
	Fn2038(m, b+280, b+216)
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if dL == -2 {
		goto be
	}
	lx = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(lx)
	j = *(*int32)(unsafe.Add(a, uint32(b)+296))
	c = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if dL == -1 {
		goto bf
	}
	pK = *(*int64)(unsafe.Add(a, uint32(b)+300))
	ly = *(*int32)(unsafe.Add(a, uint32(dK)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ly
	pL = *(*int64)(unsafe.Add(a, uint32(dK)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = pL
	pM = *(*int64)(unsafe.Add(a, uint32(dK)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = pM
	dl = dL
	dm = c
	du = pK
	dn = j
w:
	Fn2039(m, b+216)
	a = m.M
	b2 = dl
	b3 = dm
	cc = du
	b4 = dn
K:
	Fn1268(m, b+136)
	a = m.M
	ks = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ks {
		bc = b2
		i = b
		bd = b3
		bf = cc
		be = b4
		goto e
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = kt
	if kt != 0 {
		bc = b2
		i = b
		bd = b3
		bf = cc
		be = b4
		goto e
	}
	ku = b2
	kv = b3
	kW = cc
	kw = b4
bg:
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	bc = ku
	i = b
	bd = kv
	bf = kW
	be = kw
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bf
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(l0))) = bc
	rZ = *(*int64)(unsafe.Add(a, uint32(i)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = rZ
	r0 = *(*int64)(unsafe.Add(a, uint32(i)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = r0
	pq = *(*int32)(unsafe.Add(a, uint32(i)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = pq
	pr = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(pr) < 2 {
		C = i
		goto a
	}
	ft = *(*int32)(unsafe.Add(a, uint32(i)+8))
	kx = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < kx {
		goto L
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = ky
	if ky != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
L:
	do = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if do == 0 {
		C = i
		goto a
	}
	kz = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < kz {
		C = i
		goto a
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = kA
	if kA != 0 {
		C = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
	C = i
a:
	m.G0 = C + 640
	return
bh:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	py = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = py
	pz = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = pz
	pA = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = pA
	pB = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = pB
	dx = m.G1
	lq = m.G0
	D = lq - 32
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(D))) = dx + 475994
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = dx + 492800
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = b + 448
	fK = m.G2
	kL = 32
	fL = 8
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = base.I64_extend_i32_u(fK+28)<<(uint(kL)%64) | base.I64_extend_i32_u(D+fL)
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = base.I64_extend_i32_u(fK+fL)<<(uint(kL)%64) | base.I64_extend_i32_u(D)
	lr = m.G1
	Fn217(m, lr+3518, D+16, dx+515212)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	fJ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = fJ
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(lp)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	dw = b + 33
	pu = *(*int64)(unsafe.Add(a, uint32(dw)))
	*(*int64)(unsafe.Add(a, uint32(l0)+17)) = pu
	pv = *(*int64)(unsafe.Add(a, uint32(dw)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+25)) = pv
	pw = *(*int64)(unsafe.Add(a, uint32(dw)+15))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = pw
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fI
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	px = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = px
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fJ
	C = b
	goto a
a7:
	fE = 0
	cf = *(*int32)(unsafe.Add(a, uint32(l2)))
	fF = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	li = m.G27
	if fF == li {
		ak = bn
		bh = cd
		bi = fE
		goto l
	}
	lj = m.G27
	lk = m.Env.PyType_IsSubtype(m, fF, lj)
	a = m.M
	if lk != 0 {
		ak = bn
		bh = cd
		bi = fE
		goto l
	}
	ll = m.G27
	bs = *(*int32)(unsafe.Add(a, uint32(ll)))
	if 1073741823 < bs {
		goto x
	}
	lm = m.G27
	*(*int32)(unsafe.Add(a, uint32(lm))) = bs + 1
	if bs == 1073741823 {
		goto x
	}
	ln = m.G27
	*(*int32)(unsafe.Add(a, uint32(ln))) = bs
	if bs != 0 {
		goto x
	}
	lo = m.G27
	m.Env.X_Py_Dealloc(m, lo)
	a = m.M
x:
	s = m.Env.Malloc(m, int32(72))
	a = m.M
	if s == 0 {
		goto bh
	}
	fG = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < fG {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = fG + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = cf
	fH = -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fH
	pt = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = pt
	bt = m.G1
	kG = *(*int64)(unsafe.Add(a, uint32(bt)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(bt)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(bt)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(bt)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(bt)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(s)+48)) = kK
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = kK
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = kJ
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = kI
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = kH
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = kG
	*(*int32)(unsafe.Add(a, uint32(s)+56)) = fH
	fI = s
	goto M
a5:
	fw = kY
	goto a6
a8:
	k8 = m.G14
	bp = *(*int32)(unsafe.Add(a, uint32(k8)))
	if 1073741823 < bp {
		goto y
	}
	k9 = m.G14
	*(*int32)(unsafe.Add(a, uint32(k9))) = bp + 1
	if bp == 1073741823 {
		goto y
	}
	la = m.G14
	*(*int32)(unsafe.Add(a, uint32(la))) = bp
	if bp != 0 {
		goto y
	}
	lb = m.G14
	m.Env.X_Py_Dealloc(m, lb)
	a = m.M
y:
	fA = 1
	lc = Fn448(m, bg)
	a = m.M
	if lc != 0 {
		ak = fz
		bh = fA
		bi = fA
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 15
	dv = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dv + 202508
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = dv + 60672
	ld = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = b + 376
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = b + 216
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = b + 639
	if ld != 2 {
		goto bl
	}
	le = m.G1
	fB = le + 604904
bm:
	ce = *(*int32)(unsafe.Add(a, uint32(fB)))
	bq = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < bq {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = bq + 1
	if bq == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = bq
	if bq != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
z:
	r = m.Env.Malloc(m, int32(72))
	a = m.M
	if r == 0 {
		goto bi
	}
	fC = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fC {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = fC + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = bg
	fD = -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fD
	ps = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = ps
	br = m.G1
	kB = *(*int64)(unsafe.Add(a, uint32(br)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(br)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(br)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(br)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(br)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(r)+48)) = kF
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = kF
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = kE
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = kD
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = kC
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = kB
	*(*int32)(unsafe.Add(a, uint32(r)+56)) = fD
	fI = r
	goto M
bl:
	lf = m.G1
	Fn449(m, b+520, lf+604900, b+448)
	a = m.M
	lg = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if lg != 0 {
		goto bj
	}
	lh = *(*int32)(unsafe.Add(a, uint32(b)+524))
	fB = lh
	goto bm
I:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(dA)
	dB = dA
	goto J
a9:
	dz = 0
	if bi == dz {
		dB = dz
		goto J
	}
	dA = dz
	goto I
n:
	rX = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = rX
	rY = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = rY
	pp = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = pp
	bc = bZ
	i = b
	bd = b0
	bf = cb
	be = b1
	goto e
N:
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	bZ = kp
	b0 = kq
	cb = kV
	b1 = kr
	goto n
A:
	Fn1268(m, b+100)
	a = m.M
	kn = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < kn {
		bZ = bW
		b0 = bX
		cb = ca
		b1 = bY
		goto n
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ko
	if ko != 0 {
		bZ = bW
		b0 = bX
		cb = ca
		b1 = bY
		goto n
	}
	kp = bW
	kq = bX
	kV = ca
	kr = bY
	goto N
q:
	Fn2039(m, b+216)
	a = m.M
	bW = di
	bX = dj
	ca = dt
	bY = dk
	goto A
bo:
	Fn193(m, cW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	ob = *(*int32)(unsafe.Add(a, uint32(eT)+8))
	T = m.Env.PyDict_New(m)
	a = m.M
	if T == 0 {
		goto bq
	}
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = 34359738368
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+37)))
	iZ = 8
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = b + iZ
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ob
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = eT
	Fn1975(m, b+152, b+520)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+212)) = uint8(iY)
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bO
	kS = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = kT
	rd = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = rd
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = kS
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = kT
	re = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = re
	rf = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = rf
	rg = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = rg
	rh = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = rh
	ri = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ri
	i0 = b + 436
	eW = b + 236
	ay = b + 576
	a1 = dB
	z = bO
	U = bO
	A = iZ
o:
	Fn1975(m, b+520, b+256)
	a = m.M
	rj = *(*int64)(unsafe.Add(a, uint32(eW)+8))
	rk = *(*int64)(unsafe.Add(a, uint32(eW)))
	rl = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = rl
	oc = *(*int32)(unsafe.Add(a, uint32(eW)+16))
	rm = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = rm
	kU = *(*int64)(unsafe.Add(a, uint32(b)+228))
	rn = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = rn
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = rk
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = rj
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = oc
	e = *(*int32)(unsafe.Add(a, uint32(b)+220))
	eX = *(*int32)(unsafe.Add(a, uint32(b)+216))
	ro = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ro
	n = *(*int32)(unsafe.Add(a, uint32(b)+224))
	rp = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = rp
	if eX == -2 {
		goto br
	}
	od = *(*int32)(unsafe.Add(a, uint32(b)+464))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = od
	rq = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = rq
	rr = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = rr
	oe = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(oe)
	of = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = of + 1
	if eX == -1 {
		goto bs
	}
	og = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = og
	rs = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = rs
	rt = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = rt
	di = eX
	dj = e
	dt = kU
	dk = n
	goto q
O:
	n9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = n9
	rb = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = rb
	rc = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = rc
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = iQ
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = iT
	*(*int32)(unsafe.Add(a, uint32(l0))) = iR
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = kR<<32 | base.I64_extend_i32_u(iS)
	oa = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(oa) < 2 {
		C = b
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	iU = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < iU {
		goto P
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = iV
	if iV != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
P:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cY == 0 {
		C = b
		goto a
	}
	iW = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < iW {
		C = b
		goto a
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = iX
	if iX != 0 {
		C = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
	C = b
	goto a
bb:
	nZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eT = m.Env.PyObject_Dir(m, nZ)
	a = m.M
	if eT != 0 {
		goto bp
	}
	cW = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if cW == 0 {
		goto bt
	}
	iM = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	n1 = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[10])))
	if n1 == 2 {
		goto bu
	}
	Fn187(m, b+639)
	a = m.M
bu:
	n2 = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[11])))
	if n0 == n3 {
		goto bo
	}
	cX = b + 600
	iN = 0
	n4 = m.G0
	iO = 48
	l = n4 - iO
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = cW
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(iN)
	*(*uint8)(unsafe.Add(a, uint32(l)+36)) = uint8(iN)
	n5 = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+47)) = uint8(n5)
	Fn3039(m, l+36, l+47)
	a = m.M
	q4 = *(*int64)(unsafe.Add(a, uint32(l)+32))
	*(*int64)(unsafe.Add(a, uint32(cX)+24)) = q4
	q5 = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(cX)+16)) = q5
	q6 = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(cX)+8)) = q6
	q7 = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(cX))) = q7
	m.G0 = l + iO
	iP = iM
bv:
	eU = b + 612
	q8 = *(*int64)(unsafe.Add(a, uint32(eU)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q8
	q9 = *(*int64)(unsafe.Add(a, uint32(eU)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q9
	n6 = *(*int32)(unsafe.Add(a, uint32(eU)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n6
	ra = int64(*(*uint32)(unsafe.Add(a, uint32(b)+608)))
	n7 = *(*int32)(unsafe.Add(a, uint32(b)+604))
	n8 = *(*int32)(unsafe.Add(a, uint32(b)+600))
	iQ = n8
	iR = 1
	iS = n7
	iT = iP
	kR = ra
	goto O
ba:
	mJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn1972(m, b+520, mJ)
	a = m.M
	fu = *(*int64)(unsafe.Add(a, uint32(b)+532))
	hg = *(*int32)(unsafe.Add(a, uint32(b)+528))
	hh = *(*int32)(unsafe.Add(a, uint32(b)+524))
	el = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if el == -1 {
		goto bw
	}
	mK = *(*int32)(unsafe.Add(a, uint32(b)+556))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mK
	qg = *(*int64)(unsafe.Add(a, uint32(b)+548))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = qg
	qh = *(*int64)(unsafe.Add(a, uint32(b)+540))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = qh
	iQ = hg
	iR = el
	iS = base.I32_wrap_i64(fu)
	iT = hh
	kR = int64(uint64(fu) >> 32)
	goto O
bd:
	mI = m.G1
	Fn167(m, mI+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aE = hb
	t = hc
	F = hd
	u = he
	ad = hf
	goto m
b:
	g7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < g7 {
		goto R
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = g8
	if g8 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
R:
	g9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g9 {
		dl = I
		dm = J
		du = aa
		dn = K
		goto w
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ha
	if ha != 0 {
		dl = I
		dm = J
		du = aa
		dn = K
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	dl = I
	dm = J
	du = aa
	dn = K
	goto w
f:
	g3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < g3 {
		goto S
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = g4
	if g4 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
S:
	g5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g5 {
		aE = an
		t = ao
		F = ap
		u = aq
		ad = ar
		goto m
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g6
	if g6 != 0 {
		aE = an
		t = ao
		F = ap
		u = aq
		ad = ar
		goto m
	}
	hb = an
	hc = ao
	hd = ap
	he = aq
	hf = ar
	goto Q
T:
	switch aI {
	case 0:
		goto bx
	default:
	case 2:
		goto by
	}
	qe = *(*int64)(unsafe.Add(a, uint32(b)+396))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = qe
	qf = *(*int64)(unsafe.Add(a, uint32(b)+404))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = qf
	mD = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mD
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+388))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+384))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if f == 0 {
		I = aI
		J = bA
		aa = b5
		K = bz
		goto b
	}
	mE = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[20])))
	if 0 < mF {
		goto bz
	}
	Fn224(m, f)
	a = m.M
	I = aI
	J = bA
	aa = b5
	K = bz
	goto b
U:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if f == 0 {
		goto bA
	}
	Fn547(m, b+520, E, f, bx)
	a = m.M
	mf = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if mf == 0 {
		goto bB
	}
	p6 = *(*int64)(unsafe.Add(a, uint32(b)+540))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p6
	p7 = *(*int64)(unsafe.Add(a, uint32(b)+548))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p7
	mg = *(*int32)(unsafe.Add(a, uint32(b)+556))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mg
	p8 = *(*int64)(unsafe.Add(a, uint32(b)+532))
	mh = *(*int32)(unsafe.Add(a, uint32(b)+528))
	I = 1
	J = af
	aa = p8
	K = mh
	goto b
bC:
	Fn1891(m, b+376, bj, b+100, l3)
	a = m.M
	gw = 0
	gx = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if gx != -1 {
		aI = gx
		d8 = gw
		goto T
	}
	cs = gw
	goto U
V:
	gu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gu {
		bc = cp
		i = b
		bd = cq
		bf = dp
		be = cr
		goto e
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gv
	if gv != 0 {
		bc = cp
		i = b
		bd = cq
		bf = dp
		be = cr
		goto e
	}
	ku = cp
	kv = cq
	kW = dp
	kw = cr
	goto bg
W:
	me = *(*int32)(unsafe.Add(a, uint32(b)+136))
	cp = 0
	cq = me
	dp = base.I64_extend_i32_u(gs)
	cr = gt
	goto V
X:
	af = lz & 1
	if af != 0 {
		goto bD
	}
	gj = 0
bE:
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(gj)
	if dD&1 != 0 {
		goto bF
	}
	Fn1891(m, b+376, bj, b+100, l3)
	a = m.M
	gk = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if gk == -1 {
		cs = d5
		goto U
	}
	aI = gk
	d8 = d5
	goto T
B:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d4
	Fn1887(m, b+112)
	a = m.M
	o = d0
	d5 = d1
	ae = d2
	bm = d3
	f = 0
	goto X
bG:
	d0 = fX
	d1 = ci
	d2 = dM
	d3 = dN
	d4 = v + 72
	goto B
bH:
	mb = *(*int32)(unsafe.Add(a, uint32(b)+524))
	Fn1268(m, b+136)
	a = m.M
	cp = -1
	cq = mb
	dp = 0
	cr = u
	goto V
bI:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	Fn194(m, 1, 10)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	Fn194(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	Fn1261(m, b+336)
	a = m.M
	an = aE
	ao = t
	ap = F
	aq = u
	ar = ad
	goto f
bO:
	p3 = *(*int64)(unsafe.Add(a, uint32(b)+356))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p3
	p4 = *(*int64)(unsafe.Add(a, uint32(b)+364))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p4
	l8 = *(*int32)(unsafe.Add(a, uint32(b)+372))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l8
	p5 = *(*int64)(unsafe.Add(a, uint32(b)+348))
	l9 = *(*int32)(unsafe.Add(a, uint32(b)+344))
	ma = *(*int32)(unsafe.Add(a, uint32(b)+340))
	I = fT
	J = ma
	aa = p5
	K = l9
	goto b
be:
	Fn2039(m, b+216)
	a = m.M
	if t != 0 {
		gs = t
		gt = u
		goto W
	}
	if dF == 0 {
		gf = aE
		goto bP
	}
	dY = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(dY) < uint32(bl) {
		goto bQ
	}
	gf = dY
bP:
	Fn401(m, b+520, E)
	a = m.M
	l4 = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if l4 == 0 {
		goto bH
	}
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+540))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = pZ
	p0 = *(*int64)(unsafe.Add(a, uint32(b)+548))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p0
	l5 = *(*int32)(unsafe.Add(a, uint32(b)+556))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l5
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+532))
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+528))
	b2 = 1
	b3 = gf
	cc = p1
	b4 = l6
	goto K
bf:
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+284)))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
	Fn1891(m, b+336, dC, b+332, l3)
	a = m.M
	fT = *(*int32)(unsafe.Add(a, uint32(b)+336))
	switch fT + 1 {
	case 0:
	case 1:
		goto bR
	default:
		goto bO
	case 3:
		goto bN
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+340))
	o = t
	d5 = F
	ae = u
	bm = ad
	f = lZ
	goto X
bR:
	fU = *(*int32)(unsafe.Add(a, uint32(b)+348))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+344))
	lA = *(*int32)(unsafe.Add(a, uint32(b)+340))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = lA
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cg
	fV = fU * 72
	fW = cg + fV
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fW
	if fU == 0 {
		d0 = t
		d1 = F
		d2 = u
		d3 = ad
		d4 = cg
		goto B
	}
	ch = 0
	fX = t
	ci = F
	dM = u
	dN = ad
bS:
	v = cg + ch
	cj = *(*int32)(unsafe.Add(a, uint32(v+56)))
	if cj == -2 {
		goto bG
	}
	pN = *(*int64)(unsafe.Add(a, uint32(v+60)))
	*(*int64)(unsafe.Add(a, uint32(fR))) = pN
	lB = *(*int32)(unsafe.Add(a, uint32(v+68)))
	*(*int32)(unsafe.Add(a, uint32(fR)+8)) = lB
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = cj
	pO = *(*int64)(unsafe.Add(a, uint32(v)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = pO
	pP = *(*int64)(unsafe.Add(a, uint32(v)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = pP
	pQ = *(*int64)(unsafe.Add(a, uint32(v)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = pQ
	pR = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = pR
	pS = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = pS
	pT = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = pT
	pU = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = pU
	bu = m.Env.Malloc(m, int32(5))
	a = m.M
	if bu == 0 {
		goto bM
	}
	fY = m.G1
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(fY)+uint32(_consts[21]))))
	*(*uint8)(unsafe.Add(a, uint32(bu)+4)) = uint8(lC)
	lD = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(bu))) = lD
	if cj == -1 {
		goto bT
	}
	dO = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if dO != cj {
		goto Y
	}
	ck = b + 432
	lE = m.G0
	aF = lE - 16
	m.G0 = aF
	dP = 4
	fZ = *(*int32)(unsafe.Add(a, uint32(ck)))
	lF = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	f0 = fZ << 1
	if uint32(dP) < uint32(f0) {
		goto bU
	}
	dQ = dP
bV:
	Fn259(m, aF+dP, fZ, lF, dQ, 8, 16)
	a = m.M
	lG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if lG != 1 {
		goto bW
	}
	lH = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	lI = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	Fn257(m, lH, lI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	d0 = bw
	d1 = bw
	d2 = dX
	d3 = cn
	d4 = fW
	goto B
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = f1
	base.MemoryCopy(m, b+520, b+376, int32(72))
	f2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f2 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f2 + 1
bY:
	Fn1314(m, b+448, c)
	a = m.M
	f3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f3 {
		goto aa
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f4
	if f4 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+576))
	if f5 == -1 {
		goto bZ
	}
	dS = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if dS != f5 {
		goto ab
	}
	lL = m.G0
	aG = lL - 16
	m.G0 = aG
	dT = 4
	f6 = *(*int32)(unsafe.Add(a, uint32(al)))
	lM = *(*int32)(unsafe.Add(a, uint32(al)+4))
	f7 = f6 << 1
	if uint32(dT) < uint32(f7) {
		goto b0
	}
	dU = dT
b1:
	Fn259(m, aG+dT, f6, lM, dU, 8, 16)
	a = m.M
	lN = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if lN != 1 {
		goto b2
	}
	lO = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	lP = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	Fn257(m, lO, lP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	bv = m.Env.Malloc(m, int32(48))
	a = m.M
	if bv == 0 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = bu
	*(*int64)(unsafe.Add(a, uint32(bv))) = 21474836480
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = 3
	f1 = 1
	goto Z
Y:
	lK = *(*int32)(unsafe.Add(a, uint32(b)+436))
	dR = lK + dO<<4
	*(*int32)(unsafe.Add(a, uint32(dR)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(dR)+8)) = bu
	*(*int64)(unsafe.Add(a, uint32(dR))) = 21474836480
	f1 = dO + 1
	goto Z
bU:
	dQ = f0
	goto bV
bW:
	lJ = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	*(*int32)(unsafe.Add(a, uint32(ck))) = dQ
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = lJ
	m.G0 = aF + 16
	goto Y
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = f9
	base.MemoryCopy(m, b+448, b+520, int32(72))
	lS = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ci != lS {
		dX = dM
		cn = dN
		goto ad
	}
	cm = b + 136
	lT = m.G0
	aH = lT - 16
	m.G0 = aH
	dV = 4
	ga = *(*int32)(unsafe.Add(a, uint32(cm)))
	lU = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	gb = ga << 1
	if uint32(dV) < uint32(gb) {
		goto b3
	}
	dW = dV
b4:
	Fn259(m, aH+dV, ga, lU, dW, 8, 72)
	a = m.M
	lV = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if lV != 1 {
		goto b5
	}
	lW = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	lX = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	Fn257(m, lW, lX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	cl = m.Env.Malloc(m, int32(48))
	a = m.M
	if cl == 0 {
		goto bK
	}
	pX = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(cl)+8)) = pX
	pY = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(cl))) = pY
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = 3
	f9 = 1
	goto ac
ab:
	lR = *(*int32)(unsafe.Add(a, uint32(b)+580))
	f8 = lR + dS<<4
	pV = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(f8))) = pV
	pW = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(f8)+8)) = pW
	f9 = dS + 1
	goto ac
b0:
	dU = f7
	goto b1
b2:
	lQ = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	*(*int32)(unsafe.Add(a, uint32(al))) = dU
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = lQ
	m.G0 = aG + 16
	goto ab
ad:
	gd = 72
	base.MemoryCopy(m, cn+F*72+ch, b+448, gd)
	bw = ci + 1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bw
	ge = ch + gd
	if fV != ge {
		ch = ge
		fX = bw
		ci = bw
		dM = dX
		dN = cn
		goto bS
	}
	goto bX
b6:
	gc = *(*int32)(unsafe.Add(a, uint32(b)+140))
	dX = gc
	cn = gc
	goto ad
b3:
	dW = gb
	goto b4
b5:
	lY = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	*(*int32)(unsafe.Add(a, uint32(cm))) = dW
	*(*int32)(unsafe.Add(a, uint32(cm)+4)) = lY
	m.G0 = aH + 16
	goto b6
bQ:
	co = m.Env.Malloc(m, int32(10))
	a = m.M
	if co == 0 {
		goto bJ
	}
	gg = m.G1
	l7 = int32(*(*uint16)(unsafe.Add(a, uint32(gg)+uint32(_consts[23]))))
	*(*uint16)(unsafe.Add(a, uint32(co)+8)) = uint16(l7)
	p2 = *(*int64)(unsafe.Add(a, uint32(gg)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(co))) = p2
	dZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	G = m.Env.Malloc(m, int32(72))
	a = m.M
	if G == 0 {
		goto bI
	}
	gh = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < gh {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = gh + 1
b7:
	gi = -1
	*(*int32)(unsafe.Add(a, uint32(G)+56)) = gi
	*(*int32)(unsafe.Add(a, uint32(G)+40)) = dY
	*(*int32)(unsafe.Add(a, uint32(G)+36)) = bl
	*(*int64)(unsafe.Add(a, uint32(G)+28)) = 10
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = co
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = 45097156633
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = dZ
	*(*int32)(unsafe.Add(a, uint32(G))) = gi
	b2 = 0
	b3 = 1
	cc = 1
	b4 = G
	goto K
bD:
	gj = fQ
	goto bE
bF:
	if o == 0 {
		goto bC
	}
	if f == 0 {
		goto r
	}
	mc = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[20])))
	if 0 < md {
		goto b8
	}
	Fn224(m, f)
	a = m.M
r:
	gn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gn {
		goto ae
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gp
	if gp != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ae:
	gq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gq {
		goto af
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gr
	if gr != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	Fn2039(m, b+216)
	a = m.M
	gs = o
	gt = ae
	goto W
b8:
	gl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gl {
		goto r
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gm
	if gm != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto r
g:
	gB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gB {
		goto ag
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gC
	if gC != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ag:
	gD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gD {
		aE = am
		t = o
		F = cs
		u = ae
		ad = bm
		goto m
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gE
	if gE != 0 {
		aE = am
		t = o
		F = cs
		u = ae
		ad = bm
		goto m
	}
	hb = am
	hc = o
	hd = cs
	he = ae
	hf = bm
	goto Q
bB:
	if dE == 0 {
		am = af
		goto g
	}
	mk = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(mk) <= uint32(bk) {
		am = af
		goto g
	}
	cu = m.Env.Malloc(m, int32(10))
	a = m.M
	if cu == 0 {
		goto b9
	}
	gy = m.G1
	ml = int32(*(*uint16)(unsafe.Add(a, uint32(gy)+uint32(_consts[23]))))
	*(*uint16)(unsafe.Add(a, uint32(cu)+8)) = uint16(ml)
	p9 = *(*int64)(unsafe.Add(a, uint32(gy)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(cu))) = p9
	d7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	H = m.Env.Malloc(m, int32(72))
	a = m.M
	if H == 0 {
		goto ca
	}
	gz = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < gz {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = gz + 1
cb:
	gA = -1
	*(*int32)(unsafe.Add(a, uint32(H)+56)) = gA
	*(*int32)(unsafe.Add(a, uint32(H)+44)) = bk
	*(*int64)(unsafe.Add(a, uint32(H)+36)) = 10
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = cu
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = 10
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = 2147483674
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = d7
	*(*int32)(unsafe.Add(a, uint32(H))) = gA
	I = 0
	J = 1
	aa = 1
	K = H
	goto b
bA:
	mi = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[20])))
	if !(0 < mj) {
		Fn224(m, bx)
		a = m.M
		am = af
		goto g
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < d6 {
		am = d6
		goto g
	}
	ct = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = ct
	if ct != 0 {
		am = ct
		goto g
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	am = ct
	goto g
ca:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	Fn194(m, 1, 10)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	if f == 0 {
		an = aL
		ao = aM
		ap = aN
		aq = aO
		ar = aP
		goto f
	}
	mG = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[20])))
	if 0 < mH {
		goto cc
	}
	Fn224(m, f)
	a = m.M
	an = aL
	ao = aM
	ap = aN
	aq = aO
	ar = aP
	goto f
by:
	Fn1261(m, b+376)
	a = m.M
	aL = af
	aM = o
	aN = d8
	aO = ae
	aP = bm
	goto C
cd:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	if af != 0 {
		goto ce
	}
	gF = *(*int32)(unsafe.Add(a, uint32(b)+384))
	mm = *(*int32)(unsafe.Add(a, uint32(b)+380))
	by = *(*int32)(unsafe.Add(a, uint32(b)+388))
	mn = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if uint32(by) <= uint32(mn-o) {
		goto cf
	}
	cv = b + 136
	mo = m.G0
	aJ = mo - 16
	m.G0 = aJ
	d9 = by + o
	if uint32(by) <= uint32(d9) {
		goto cg
	}
	gG = 0
	Fn257(m, gG, gG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	Fn1268(m, b+376|4)
	a = m.M
	aL = af
	aM = o
	aN = d8
	aO = ae
	aP = bm
	goto C
ah:
	if mm == 0 {
		goto ch
	}
	m.Env.Free(m, gF)
	a = m.M
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cy
	aL = gY
	aM = cy
	aN = cy
	aO = ek
	aP = ek
	goto C
ai:
	gJ = 72
	ef = gF
	eg = ee + ed*gJ
	gK = by * gJ
	gL = ed
ci:
	base.MemoryCopy(m, b+520, ef, int32(72))
	gM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gM {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gM + 1
cj:
	Fn1314(m, b+448, c)
	a = m.M
	gN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gN {
		goto aj
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gO
	if gO != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aj:
	gP = *(*int32)(unsafe.Add(a, uint32(b)+576))
	if gP == -1 {
		goto ck
	}
	eh = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if eh != gP {
		goto ak
	}
	mw = m.G0
	aK = mw - 16
	m.G0 = aK
	ei = 4
	gQ = *(*int32)(unsafe.Add(a, uint32(al)))
	mx = *(*int32)(unsafe.Add(a, uint32(al)+4))
	gR = gQ << 1
	if uint32(ei) < uint32(gR) {
		goto cl
	}
	ej = ei
cm:
	Fn259(m, aK+ei, gQ, mx, ej, 8, 16)
	a = m.M
	my = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if my != 1 {
		goto cn
	}
	mz = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	mA = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	Fn257(m, mz, mA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cf:
	if by == 0 {
		gY = af
		cy = o
		ek = ae
		goto ah
	}
	ed = o
	ee = ae
	goto ai
co:
	mu = *(*int32)(unsafe.Add(a, uint32(b)+140))
	mv = *(*int32)(unsafe.Add(a, uint32(b)+144))
	ed = mv
	ee = mu
	goto ai
cg:
	ea = 4
	gH = *(*int32)(unsafe.Add(a, uint32(cv)))
	mp = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	gI = gH << 1
	if uint32(d9) < uint32(gI) {
		goto cp
	}
	eb = d9
cq:
	if uint32(eb) < uint32(ea) {
		goto cr
	}
	ec = eb
cs:
	Fn259(m, aJ+ea, gH, mp, ec, 8, 72)
	a = m.M
	mq = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if mq != 1 {
		goto ct
	}
	mr = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	ms = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	Fn257(m, mr, ms)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	eb = gI
	goto cq
cr:
	ec = ea
	goto cs
ct:
	mt = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	*(*int32)(unsafe.Add(a, uint32(cv))) = ec
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = mt
	m.G0 = aJ + 16
	goto co
cu:
	gY = gV
	cy = gW
	ek = ee
	goto ah
al:
	cx = 72
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = gT
	gU = b + 448
	base.MemoryCopy(m, gU, b+520, cx)
	base.MemoryCopy(m, eg, gU, cx)
	gV = eg + cx
	gW = gL + 1
	gX = gK + -72
	if gX != 0 {
		ef = ef + cx
		eg = gV
		gK = gX
		gL = gW
		goto ci
	}
	goto cu
ck:
	cw = m.Env.Malloc(m, int32(48))
	a = m.M
	if cw == 0 {
		goto cd
	}
	qc = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(cw)+8)) = qc
	qd = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(cw))) = qd
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = 3
	gT = 1
	goto al
ak:
	mC = *(*int32)(unsafe.Add(a, uint32(b)+580))
	gS = mC + eh<<4
	qa = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(gS))) = qa
	qb = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(gS)+8)) = qb
	gT = eh + 1
	goto al
cl:
	ej = gR
	goto cm
cn:
	mB = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	*(*int32)(unsafe.Add(a, uint32(al))) = ej
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = mB
	m.G0 = aK + 16
	goto ak
bz:
	gZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gZ {
		I = aI
		J = bA
		aa = b5
		K = bz
		goto b
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = g0
	if g0 != 0 {
		I = aI
		J = bA
		aa = b5
		K = bz
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	I = aI
	J = bA
	aa = b5
	K = bz
	goto b
cc:
	g1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < g1 {
		an = aL
		ao = aM
		ap = aN
		aq = aO
		ar = aP
		goto f
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = g2
	if g2 != 0 {
		an = aL
		ao = aM
		ap = aN
		aq = aO
		ar = aP
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	an = aL
	ao = aM
	ap = aN
	aq = aO
	ar = aP
	goto f
bw:
	L = m.Env.PyDict_New(m)
	a = m.M
	if L == 0 {
		goto cv
	}
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = 34359738368
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+37)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fu
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = hg
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = hh
	Fn2000(m, b+152, b+520)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+212)) = uint8(hi)
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cz
	kN = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = kO
	qi = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = qi
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = kN
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = kO
	qj = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = qj
	qk = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = qk
	ql = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ql
	qm = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = qm
	qn = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = qn
	hj = b + 436
	em = b + 236
	as = b + 576
	aQ = el
	w = cz
	N = cz
	x = 8
p:
	Fn2000(m, b+520, b+256)
	a = m.M
	qo = *(*int64)(unsafe.Add(a, uint32(em)+8))
	qp = *(*int64)(unsafe.Add(a, uint32(em)))
	qq = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = qq
	mL = *(*int32)(unsafe.Add(a, uint32(em)+16))
	qr = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = qr
	kP = *(*int64)(unsafe.Add(a, uint32(b)+228))
	qs = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = qs
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = qp
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = qo
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = mL
	d = *(*int32)(unsafe.Add(a, uint32(b)+220))
	en = *(*int32)(unsafe.Add(a, uint32(b)+216))
	qt = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = qt
	k = *(*int32)(unsafe.Add(a, uint32(b)+224))
	qu = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = qu
	if en == -2 {
		goto cw
	}
	mM = *(*int32)(unsafe.Add(a, uint32(b)+464))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = mM
	qv = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = qv
	qw = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = qw
	mN = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(mN)
	mO = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = mO + 1
	if en == -1 {
		goto cx
	}
	mP = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = mP
	qx = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = qx
	qy = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = qy
	cT = en
	cU = d
	dr = kP
	cV = k
D:
	Fn2039(m, b+216)
	a = m.M
	bI = cT
	bJ = cU
	b7 = dr
	bK = cV
am:
	Fn1268(m, b+100)
	a = m.M
	iH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < iH {
		bL = bI
		bM = bJ
		b8 = b7
		bN = bK
		goto s
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = iI
	if iI != 0 {
		bL = bI
		bM = bJ
		b8 = b7
		bN = bK
		goto s
	}
	iJ = bI
	iK = bJ
	kQ = b7
	iL = bK
cy:
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	bL = iJ
	bM = iK
	b8 = kQ
	bN = iL
s:
	q2 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q2
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q3
	nY = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = nY
	bc = bL
	i = b
	bd = bM
	bf = b8
	be = bN
	goto e
cv:
	nX = m.G1
	Fn167(m, nX+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aQ = iD
	w = iE
	N = iF
	x = iG
	goto p
c:
	iz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < iz {
		goto ao
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = iA
	if iA != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ao:
	iB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iB {
		cT = Q
		cU = R
		dr = ab
		cV = S
		goto D
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = iC
	if iC != 0 {
		cT = Q
		cU = R
		dr = ab
		cV = S
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	cT = Q
	cU = R
	dr = ab
	cV = S
	goto D
h:
	iv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < iv {
		goto ap
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = iw
	if iw != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ap:
	ix = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ix {
		aQ = au
		w = av
		N = aw
		x = ax
		goto p
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = iy
	if iy != 0 {
		aQ = au
		w = av
		N = aw
		x = ax
		goto p
	}
	iD = au
	iE = av
	iF = aw
	iG = ax
	goto an
aq:
	switch aU {
	case 0:
		goto cz
	default:
	case 2:
		goto cA
	}
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+396))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q0
	q1 = *(*int64)(unsafe.Add(a, uint32(b)+404))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q1
	nS = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = nS
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+388))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+384))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if g == 0 {
		Q = aU
		R = bH
		ab = b6
		S = bG
		goto c
	}
	nT = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[20])))
	if 0 < nU {
		goto cB
	}
	Fn224(m, g)
	a = m.M
	Q = aU
	R = bH
	ab = b6
	S = bG
	goto c
ar:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if g == 0 {
		goto cC
	}
	Fn547(m, b+520, L, g, bE)
	a = m.M
	nu = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if nu == 0 {
		goto cD
	}
	qS = *(*int64)(unsafe.Add(a, uint32(b)+540))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = qS
	qT = *(*int64)(unsafe.Add(a, uint32(b)+548))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = qT
	nv = *(*int32)(unsafe.Add(a, uint32(b)+556))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = nv
	qU = *(*int64)(unsafe.Add(a, uint32(b)+532))
	nw = *(*int32)(unsafe.Add(a, uint32(b)+528))
	Q = 1
	R = ah
	ab = qU
	S = nw
	goto c
cE:
	Fn1891(m, b+376, bj, b+332, l3)
	a = m.M
	hW = 0
	hX = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if hX != -1 {
		aU = hX
		eH = hW
		goto aq
	}
	cM = hW
	goto ar
as:
	hU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hU {
		bL = cJ
		bM = cK
		b8 = dq
		bN = cL
		goto s
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hV
	if hV != 0 {
		bL = cJ
		bM = cK
		b8 = dq
		bN = cL
		goto s
	}
	iJ = cJ
	iK = cK
	kQ = dq
	iL = cL
	goto cy
at:
	nt = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cJ = 0
	cK = nt
	dq = base.I64_extend_i32_u(hS)
	cL = hT
	goto as
au:
	hJ = 0
	ah = base.B2i32(mQ != hJ) & base.B2i32(mR == -2)
	if ah != 0 {
		goto cF
	}
	hK = hJ
cG:
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(hK)
	if dD&1 != 0 {
		goto cH
	}
	Fn1891(m, b+376, bj, b+332, l3)
	a = m.M
	hL = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if hL == -1 {
		cM = eE
		goto ar
	}
	aU = hL
	eH = eE
	goto aq
E:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eD
	Fn1887(m, b+136)
	a = m.M
	p = eA
	eE = eB
	ag = eC
	g = 0
	goto au
cI:
	eA = ho
	eB = cC
	eC = eo
	eD = y + 72
	goto E
cJ:
	nq = *(*int32)(unsafe.Add(a, uint32(b)+524))
	Fn1268(m, b+100)
	a = m.M
	cJ = -1
	cK = nq
	dq = kP
	cL = x
	goto as
cK:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cL:
	Fn194(m, 1, 10)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cO:
	Fn194(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cP:
	Fn1261(m, b+336)
	a = m.M
	au = aQ
	av = w
	aw = N
	ax = x
	goto h
cQ:
	qP = *(*int64)(unsafe.Add(a, uint32(b)+356))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = qP
	qQ = *(*int64)(unsafe.Add(a, uint32(b)+364))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = qQ
	nn = *(*int32)(unsafe.Add(a, uint32(b)+372))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = nn
	qR = *(*int64)(unsafe.Add(a, uint32(b)+348))
	no = *(*int32)(unsafe.Add(a, uint32(b)+344))
	np = *(*int32)(unsafe.Add(a, uint32(b)+340))
	Q = hk
	R = np
	ab = qR
	S = no
	goto c
cw:
	Fn2039(m, b+216)
	a = m.M
	if w != 0 {
		hS = w
		hT = x
		goto at
	}
	if dF == 0 {
		hF = aQ
		goto cR
	}
	ey = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if uint32(ey) < uint32(bl) {
		goto cS
	}
	hF = ey
cR:
	Fn401(m, b+520, L)
	a = m.M
	nj = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if nj == 0 {
		goto cJ
	}
	qL = *(*int64)(unsafe.Add(a, uint32(b)+540))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = qL
	qM = *(*int64)(unsafe.Add(a, uint32(b)+548))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = qM
	nk = *(*int32)(unsafe.Add(a, uint32(b)+556))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = nk
	qN = *(*int64)(unsafe.Add(a, uint32(b)+532))
	nl = *(*int32)(unsafe.Add(a, uint32(b)+528))
	bI = 1
	bJ = hF
	b7 = qN
	bK = nl
	goto am
cx:
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+276)))
	mR = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = k
	Fn1891(m, b+336, dC, b+132, l3)
	a = m.M
	hk = *(*int32)(unsafe.Add(a, uint32(b)+336))
	switch hk + 1 {
	case 0:
	case 1:
		goto cT
	default:
		goto cQ
	case 3:
		goto cP
	}
	ni = *(*int32)(unsafe.Add(a, uint32(b)+340))
	p = w
	eE = N
	ag = x
	g = ni
	goto au
cT:
	hl = *(*int32)(unsafe.Add(a, uint32(b)+348))
	cA = *(*int32)(unsafe.Add(a, uint32(b)+344))
	mS = *(*int32)(unsafe.Add(a, uint32(b)+340))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = mS
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cA
	hm = hl * 72
	hn = cA + hm
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = hn
	if hl == 0 {
		eA = w
		eB = N
		eC = x
		eD = cA
		goto E
	}
	cB = 0
	ho = w
	cC = N
	eo = x
cU:
	y = cA + cB
	cD = *(*int32)(unsafe.Add(a, uint32(y+56)))
	if cD == -2 {
		goto cI
	}
	qz = *(*int64)(unsafe.Add(a, uint32(y+60)))
	*(*int64)(unsafe.Add(a, uint32(hj))) = qz
	mT = *(*int32)(unsafe.Add(a, uint32(y+68)))
	*(*int32)(unsafe.Add(a, uint32(hj)+8)) = mT
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = cD
	qA = *(*int64)(unsafe.Add(a, uint32(y)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = qA
	qB = *(*int64)(unsafe.Add(a, uint32(y)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = qB
	qC = *(*int64)(unsafe.Add(a, uint32(y)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = qC
	qD = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = qD
	qE = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = qE
	qF = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = qF
	qG = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = qG
	bB = m.Env.Malloc(m, int32(5))
	a = m.M
	if bB == 0 {
		goto cO
	}
	hp = m.G1
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(hp)+uint32(_consts[21]))))
	*(*uint8)(unsafe.Add(a, uint32(bB)+4)) = uint8(mU)
	mV = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(bB))) = mV
	if cD == -1 {
		goto cV
	}
	ep = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if ep != cD {
		goto av
	}
	cE = b + 432
	mW = m.G0
	aR = mW - 16
	m.G0 = aR
	eq = 4
	hq = *(*int32)(unsafe.Add(a, uint32(cE)))
	mX = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	hr = hq << 1
	if uint32(eq) < uint32(hr) {
		goto cW
	}
	er = eq
cX:
	Fn259(m, aR+eq, hq, mX, er, 8, 16)
	a = m.M
	mY = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if mY != 1 {
		goto cY
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	m0 = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	Fn257(m, mZ, m0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cZ:
	eA = bD
	eB = bD
	eC = cH
	eD = hn
	goto E
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = hs
	base.MemoryCopy(m, b+520, b+376, int32(72))
	ht = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ht {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ht + 1
c0:
	Fn1314(m, b+448, d)
	a = m.M
	hu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hu {
		goto ax
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hv
	if hv != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ax:
	hw = *(*int32)(unsafe.Add(a, uint32(b)+576))
	if hw == -1 {
		goto c1
	}
	et = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if et != hw {
		goto ay
	}
	m3 = m.G0
	aS = m3 - 16
	m.G0 = aS
	eu = 4
	hx = *(*int32)(unsafe.Add(a, uint32(as)))
	m4 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	hy = hx << 1
	if uint32(eu) < uint32(hy) {
		goto c2
	}
	ev = eu
c3:
	Fn259(m, aS+eu, hx, m4, ev, 8, 16)
	a = m.M
	m5 = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if m5 != 1 {
		goto c4
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	m7 = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	Fn257(m, m6, m7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cV:
	bC = m.Env.Malloc(m, int32(48))
	a = m.M
	if bC == 0 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = bB
	*(*int64)(unsafe.Add(a, uint32(bC))) = 21474836480
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = 3
	hs = 1
	goto aw
av:
	m2 = *(*int32)(unsafe.Add(a, uint32(b)+436))
	es = m2 + ep<<4
	*(*int32)(unsafe.Add(a, uint32(es)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(es)+8)) = bB
	*(*int64)(unsafe.Add(a, uint32(es))) = 21474836480
	hs = ep + 1
	goto aw
cW:
	er = hr
	goto cX
cY:
	m1 = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	*(*int32)(unsafe.Add(a, uint32(cE))) = er
	*(*int32)(unsafe.Add(a, uint32(cE)+4)) = m1
	m.G0 = aR + 16
	goto av
az:
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = hA
	base.MemoryCopy(m, b+448, b+520, int32(72))
	na = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cC != na {
		cH = eo
		goto aA
	}
	cG = b + 100
	nb = m.G0
	aT = nb - 16
	m.G0 = aT
	ew = 4
	hB = *(*int32)(unsafe.Add(a, uint32(cG)))
	nc = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	hC = hB << 1
	if uint32(ew) < uint32(hC) {
		goto c5
	}
	ex = ew
c6:
	Fn259(m, aT+ew, hB, nc, ex, 8, 72)
	a = m.M
	nd = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if nd != 1 {
		goto c7
	}
	ne = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	nf = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	Fn257(m, ne, nf)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c1:
	cF = m.Env.Malloc(m, int32(48))
	a = m.M
	if cF == 0 {
		goto cM
	}
	qJ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(cF)+8)) = qJ
	qK = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(cF))) = qK
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = 3
	hA = 1
	goto az
ay:
	m9 = *(*int32)(unsafe.Add(a, uint32(b)+580))
	hz = m9 + et<<4
	qH = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(hz))) = qH
	qI = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(hz)+8)) = qI
	hA = et + 1
	goto az
c2:
	ev = hy
	goto c3
c4:
	m8 = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	*(*int32)(unsafe.Add(a, uint32(as))) = ev
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = m8
	m.G0 = aS + 16
	goto ay
aA:
	hD = 72
	base.MemoryCopy(m, cH+N*72+cB, b+448, hD)
	bD = cC + 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bD
	hE = cB + hD
	if hm != hE {
		cB = hE
		ho = bD
		cC = bD
		eo = cH
		goto cU
	}
	goto cZ
c8:
	nh = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cH = nh
	goto aA
c5:
	ex = hC
	goto c6
c7:
	ng = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	*(*int32)(unsafe.Add(a, uint32(cG))) = ex
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = ng
	m.G0 = aT + 16
	goto c8
cS:
	cI = m.Env.Malloc(m, int32(10))
	a = m.M
	if cI == 0 {
		goto cL
	}
	hG = m.G1
	nm = int32(*(*uint16)(unsafe.Add(a, uint32(hG)+uint32(_consts[23]))))
	*(*uint16)(unsafe.Add(a, uint32(cI)+8)) = uint16(nm)
	qO = *(*int64)(unsafe.Add(a, uint32(hG)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(cI))) = qO
	ez = *(*int32)(unsafe.Add(a, uint32(l2)))
	O = m.Env.Malloc(m, int32(72))
	a = m.M
	if O == 0 {
		goto cK
	}
	hH = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < hH {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = hH + 1
c9:
	hI = -1
	*(*int32)(unsafe.Add(a, uint32(O)+56)) = hI
	*(*int32)(unsafe.Add(a, uint32(O)+40)) = ey
	*(*int32)(unsafe.Add(a, uint32(O)+36)) = bl
	*(*int64)(unsafe.Add(a, uint32(O)+28)) = 10
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = cI
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = 45097156633
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = ez
	*(*int32)(unsafe.Add(a, uint32(O))) = hI
	bI = 0
	bJ = 1
	b7 = 1
	bK = O
	goto am
cF:
	hK = hi
	goto cG
cH:
	if p == 0 {
		goto cE
	}
	if g == 0 {
		goto t
	}
	nr = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[20])))
	if 0 < ns {
		goto da
	}
	Fn224(m, g)
	a = m.M
t:
	hO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hO {
		goto aB
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hP
	if hP != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aB:
	hQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hQ {
		goto aC
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hR
	if hR != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aC:
	Fn2039(m, b+216)
	a = m.M
	hS = p
	hT = ag
	goto at
da:
	hM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hM {
		goto t
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hN
	if hN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto t
i:
	h1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < h1 {
		goto aD
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = h2
	if h2 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aD:
	h3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h3 {
		aQ = at
		w = p
		N = cM
		x = ag
		goto p
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = h4
	if h4 != 0 {
		aQ = at
		w = p
		N = cM
		x = ag
		goto p
	}
	iD = at
	iE = p
	iF = cM
	iG = ag
	goto an
cD:
	if dE == 0 {
		at = ah
		goto i
	}
	nz = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if uint32(nz) <= uint32(bk) {
		at = ah
		goto i
	}
	cO = m.Env.Malloc(m, int32(10))
	a = m.M
	if cO == 0 {
		goto db
	}
	hY = m.G1
	nA = int32(*(*uint16)(unsafe.Add(a, uint32(hY)+uint32(_consts[23]))))
	*(*uint16)(unsafe.Add(a, uint32(cO)+8)) = uint16(nA)
	qV = *(*int64)(unsafe.Add(a, uint32(hY)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(cO))) = qV
	eG = *(*int32)(unsafe.Add(a, uint32(l2)))
	P = m.Env.Malloc(m, int32(72))
	a = m.M
	if P == 0 {
		goto dc
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < hZ {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(eG))) = hZ + 1
dd:
	h0 = -1
	*(*int32)(unsafe.Add(a, uint32(P)+56)) = h0
	*(*int32)(unsafe.Add(a, uint32(P)+44)) = bk
	*(*int64)(unsafe.Add(a, uint32(P)+36)) = 10
	*(*int32)(unsafe.Add(a, uint32(P)+32)) = cO
	*(*int32)(unsafe.Add(a, uint32(P)+28)) = 10
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = 2147483674
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = eG
	*(*int32)(unsafe.Add(a, uint32(P))) = h0
	Q = 0
	R = 1
	ab = 1
	S = P
	goto c
cC:
	nx = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[20])))
	if !(0 < ny) {
		Fn224(m, bE)
		a = m.M
		at = ah
		goto i
	}
	eF = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < eF {
		at = eF
		goto i
	}
	cN = eF + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = cN
	if cN != 0 {
		at = cN
		goto i
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	at = cN
	goto i
dc:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
db:
	Fn194(m, 1, 10)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	if g == 0 {
		au = aX
		av = aY
		aw = aZ
		ax = a0
		goto h
	}
	nV = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[20])))
	if 0 < nW {
		goto de
	}
	Fn224(m, g)
	a = m.M
	au = aX
	av = aY
	aw = aZ
	ax = a0
	goto h
cA:
	Fn1261(m, b+376)
	a = m.M
	aX = ah
	aY = p
	aZ = eH
	a0 = ag
	goto F
df:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	if ah != 0 {
		goto dg
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+384))
	nB = *(*int32)(unsafe.Add(a, uint32(b)+380))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+388))
	nC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if uint32(bF) <= uint32(nC-p) {
		goto dh
	}
	cP = b + 100
	nD = m.G0
	aV = nD - 16
	m.G0 = aV
	eI = bF + p
	if uint32(bF) <= uint32(eI) {
		goto di
	}
	h6 = 0
	Fn257(m, h6, h6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dg:
	Fn1268(m, b+376|4)
	a = m.M
	aX = ah
	aY = p
	aZ = eH
	a0 = ag
	goto F
aE:
	if nB == 0 {
		goto dj
	}
	m.Env.Free(m, h5)
	a = m.M
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cS
	aX = ip
	aY = cS
	aZ = cS
	a0 = iq
	goto F
aF:
	h9 = 72
	eO = h5
	eP = eN + eM*h9
	ia = bF * h9
	ib = eM
dk:
	base.MemoryCopy(m, b+520, eO, int32(72))
	ic = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ic {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ic + 1
dl:
	Fn1314(m, b+448, d)
	a = m.M
	id = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < id {
		goto aG
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ie
	if ie != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aG:
	ig = *(*int32)(unsafe.Add(a, uint32(b)+576))
	if ig == -1 {
		goto dm
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if eQ != ig {
		goto aH
	}
	nL = m.G0
	aW = nL - 16
	m.G0 = aW
	eR = 4
	ih = *(*int32)(unsafe.Add(a, uint32(as)))
	nM = *(*int32)(unsafe.Add(a, uint32(as)+4))
	ii = ih << 1
	if uint32(eR) < uint32(ii) {
		goto dn
	}
	eS = eR
do:
	Fn259(m, aW+eR, ih, nM, eS, 8, 16)
	a = m.M
	nN = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if nN != 1 {
		goto dp
	}
	nO = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	nP = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	Fn257(m, nO, nP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dh:
	if bF == 0 {
		ip = ah
		cS = p
		iq = ag
		goto aE
	}
	eM = p
	eN = ag
	goto aF
dq:
	nJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	nK = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eM = nK
	eN = nJ
	goto aF
di:
	eJ = 4
	h7 = *(*int32)(unsafe.Add(a, uint32(cP)))
	nE = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	h8 = h7 << 1
	if uint32(eI) < uint32(h8) {
		goto dr
	}
	eK = eI
ds:
	if uint32(eK) < uint32(eJ) {
		goto dt
	}
	eL = eK
du:
	Fn259(m, aV+eJ, h7, nE, eL, 8, 72)
	a = m.M
	nF = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if nF != 1 {
		goto dv
	}
	nG = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	nH = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	Fn257(m, nG, nH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dr:
	eK = h8
	goto ds
dt:
	eL = eJ
	goto du
dv:
	nI = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	*(*int32)(unsafe.Add(a, uint32(cP))) = eL
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = nI
	m.G0 = aV + 16
	goto dq
dw:
	ip = im
	cS = in
	iq = eN
	goto aE
aI:
	cR = 72
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = ik
	il = b + 448
	base.MemoryCopy(m, il, b+520, cR)
	base.MemoryCopy(m, eP, il, cR)
	im = eP + cR
	in = ib + 1
	io = ia + -72
	if io != 0 {
		eO = eO + cR
		eP = im
		ia = io
		ib = in
		goto dk
	}
	goto dw
dm:
	cQ = m.Env.Malloc(m, int32(48))
	a = m.M
	if cQ == 0 {
		goto df
	}
	qY = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(cQ)+8)) = qY
	qZ = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(cQ))) = qZ
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = 3
	ik = 1
	goto aI
aH:
	nR = *(*int32)(unsafe.Add(a, uint32(b)+580))
	ij = nR + eQ<<4
	qW = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(ij))) = qW
	qX = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(ij)+8)) = qX
	ik = eQ + 1
	goto aI
dn:
	eS = ii
	goto do
dp:
	nQ = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	*(*int32)(unsafe.Add(a, uint32(as))) = eS
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = nQ
	m.G0 = aW + 16
	goto aH
cB:
	ir = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ir {
		Q = aU
		R = bH
		ab = b6
		S = bG
		goto c
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = is
	if is != 0 {
		Q = aU
		R = bH
		ab = b6
		S = bG
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	Q = aU
	R = bH
	ab = b6
	S = bG
	goto c
de:
	it = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < it {
		au = aX
		av = aY
		aw = aZ
		ax = a0
		goto h
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = iu
	if iu != 0 {
		au = aX
		av = aY
		aw = aZ
		ax = a0
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	au = aX
	av = aY
	aw = aZ
	ax = a0
	goto h
bt:
	Fn189(m, b+600)
	a = m.M
	iP = dy
	goto bv
bq:
	po = m.G1
	Fn167(m, po+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	a1 = kj
	z = kk
	U = kl
	A = km
	goto o
d:
	kf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < kf {
		goto aK
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = kg
	if kg != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aK:
	kh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < kh {
		di = X
		dj = Y
		dt = ac
		dk = Z
		goto q
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ki
	if ki != 0 {
		di = X
		dj = Y
		dt = ac
		dk = Z
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	di = X
	dj = Y
	dt = ac
	dk = Z
	goto q
j:
	kb = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < kb {
		goto aL
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = kc
	if kc != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aL:
	kd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < kd {
		a1 = aA
		z = aB
		U = aC
		A = aD
		goto o
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ke
	if ke != 0 {
		a1 = aA
		z = aB
		U = aC
		A = aD
		goto o
	}
	kj = aA
	kk = aB
	kl = aC
	km = aD
	goto aJ
aM:
	switch a5 {
	case 0:
		goto dx
	default:
	case 2:
		goto dy
	}
	rV = *(*int64)(unsafe.Add(a, uint32(b)+396))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = rV
	rW = *(*int64)(unsafe.Add(a, uint32(b)+404))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = rW
	pj = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = pj
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+388))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+384))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if h == 0 {
		X = a5
		Y = bV
		ac = b9
		Z = bU
		goto d
	}
	pk = m.G1
	pl = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[20])))
	if 0 < pl {
		goto dz
	}
	Fn224(m, h)
	a = m.M
	X = a5
	Y = bV
	ac = b9
	Z = bU
	goto d
aN:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if h == 0 {
		goto dA
	}
	Fn547(m, b+520, T, h, bS)
	a = m.M
	oV = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if oV == 0 {
		goto dB
	}
	rN = *(*int64)(unsafe.Add(a, uint32(b)+540))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = rN
	rO = *(*int64)(unsafe.Add(a, uint32(b)+548))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = rO
	oW = *(*int32)(unsafe.Add(a, uint32(b)+556))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = oW
	rP = *(*int64)(unsafe.Add(a, uint32(b)+532))
	oX = *(*int32)(unsafe.Add(a, uint32(b)+528))
	X = 1
	Y = aj
	ac = rP
	Z = oX
	goto d
dC:
	Fn1891(m, b+376, bj, b+332, l3)
	a = m.M
	jD = 0
	jE = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if jE != -1 {
		a5 = jE
		fh = jD
		goto aM
	}
	db = jD
	goto aN
aO:
	jB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jB {
		bZ = c8
		b0 = c9
		cb = ds
		b1 = da
		goto n
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = jC
	if jC != 0 {
		bZ = c8
		b0 = c9
		cb = ds
		b1 = da
		goto n
	}
	kp = c8
	kq = c9
	kV = ds
	kr = da
	goto N
aP:
	oU = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c8 = 0
	c9 = oU
	ds = base.I64_extend_i32_u(jz)
	da = jA
	goto aO
aQ:
	jq = 0
	aj = base.B2i32(oh != jq) & base.B2i32(oi == -2)
	if aj != 0 {
		goto dD
	}
	jr = jq
dE:
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(jr)
	if dD&1 != 0 {
		goto dF
	}
	Fn1891(m, b+376, bj, b+332, l3)
	a = m.M
	js = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if js == -1 {
		db = fe
		goto aN
	}
	a5 = js
	fh = fe
	goto aM
G:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fd
	Fn1887(m, b+136)
	a = m.M
	q = fa
	fe = fb
	ai = fc
	h = 0
	goto aQ
dG:
	fa = i5
	fb = c1
	fc = eY
	fd = B + 72
	goto G
dH:
	oR = *(*int32)(unsafe.Add(a, uint32(b)+524))
	Fn1268(m, b+100)
	a = m.M
	c8 = -1
	c9 = oR
	ds = kU
	da = A
	goto aO
dI:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dJ:
	Fn194(m, 1, 10)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dK:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dL:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dM:
	Fn194(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dN:
	Fn1261(m, b+336)
	a = m.M
	aA = a1
	aB = z
	aC = U
	aD = A
	goto j
dO:
	rK = *(*int64)(unsafe.Add(a, uint32(b)+356))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = rK
	rL = *(*int64)(unsafe.Add(a, uint32(b)+364))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = rL
	oO = *(*int32)(unsafe.Add(a, uint32(b)+372))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = oO
	rM = *(*int64)(unsafe.Add(a, uint32(b)+348))
	oP = *(*int32)(unsafe.Add(a, uint32(b)+344))
	oQ = *(*int32)(unsafe.Add(a, uint32(b)+340))
	X = i1
	Y = oQ
	ac = rM
	Z = oP
	goto d
br:
	Fn2039(m, b+216)
	a = m.M
	if z != 0 {
		jz = z
		jA = A
		goto aP
	}
	if dF == 0 {
		jm = a1
		goto dP
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if uint32(e8) < uint32(bl) {
		goto dQ
	}
	jm = e8
dP:
	Fn401(m, b+520, T)
	a = m.M
	oK = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if oK == 0 {
		goto dH
	}
	rG = *(*int64)(unsafe.Add(a, uint32(b)+540))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = rG
	rH = *(*int64)(unsafe.Add(a, uint32(b)+548))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = rH
	oL = *(*int32)(unsafe.Add(a, uint32(b)+556))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = oL
	rI = *(*int64)(unsafe.Add(a, uint32(b)+532))
	oM = *(*int32)(unsafe.Add(a, uint32(b)+528))
	bW = 1
	bX = jm
	ca = rI
	bY = oM
	goto A
bs:
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+276)))
	oi = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = n
	Fn1891(m, b+336, dC, b+132, l3)
	a = m.M
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+336))
	switch i1 + 1 {
	case 0:
	case 1:
		goto dR
	default:
		goto dO
	case 3:
		goto dN
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(b)+340))
	q = z
	fe = U
	ai = A
	h = oJ
	goto aQ
dR:
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+348))
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+344))
	oj = *(*int32)(unsafe.Add(a, uint32(b)+340))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = oj
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cZ
	i3 = i2 * 72
	i4 = cZ + i3
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = i4
	if i2 == 0 {
		fa = z
		fb = U
		fc = A
		fd = cZ
		goto G
	}
	c0 = 0
	i5 = z
	c1 = U
	eY = A
dS:
	B = cZ + c0
	c2 = *(*int32)(unsafe.Add(a, uint32(B+56)))
	if c2 == -2 {
		goto dG
	}
	ru = *(*int64)(unsafe.Add(a, uint32(B+60)))
	*(*int64)(unsafe.Add(a, uint32(i0))) = ru
	ok = *(*int32)(unsafe.Add(a, uint32(B+68)))
	*(*int32)(unsafe.Add(a, uint32(i0)+8)) = ok
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = c2
	rv = *(*int64)(unsafe.Add(a, uint32(B)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = rv
	rw = *(*int64)(unsafe.Add(a, uint32(B)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = rw
	rx = *(*int64)(unsafe.Add(a, uint32(B)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = rx
	ry = *(*int64)(unsafe.Add(a, uint32(B)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ry
	rz = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = rz
	rA = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = rA
	rB = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = rB
	bP = m.Env.Malloc(m, int32(5))
	a = m.M
	if bP == 0 {
		goto dM
	}
	i6 = m.G1
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(i6)+uint32(_consts[21]))))
	*(*uint8)(unsafe.Add(a, uint32(bP)+4)) = uint8(ol)
	om = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(bP))) = om
	if c2 == -1 {
		goto dT
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if eZ != c2 {
		goto aR
	}
	c3 = b + 432
	on = m.G0
	a2 = on - 16
	m.G0 = a2
	e0 = 4
	i7 = *(*int32)(unsafe.Add(a, uint32(c3)))
	oo = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	i8 = i7 << 1
	if uint32(e0) < uint32(i8) {
		goto dU
	}
	e1 = e0
dV:
	Fn259(m, a2+e0, i7, oo, e1, 8, 16)
	a = m.M
	op = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if op != 1 {
		goto dW
	}
	oq = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	or = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	Fn257(m, oq, or)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dX:
	fa = bR
	fb = bR
	fc = c6
	fd = i4
	goto G
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = i9
	base.MemoryCopy(m, b+520, b+376, int32(72))
	ja = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ja {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ja + 1
dY:
	Fn1314(m, b+448, e)
	a = m.M
	jb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < jb {
		goto aT
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = jc
	if jc != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aT:
	jd = *(*int32)(unsafe.Add(a, uint32(b)+576))
	if jd == -1 {
		goto dZ
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if e3 != jd {
		goto aU
	}
	ou = m.G0
	a3 = ou - 16
	m.G0 = a3
	e4 = 4
	je = *(*int32)(unsafe.Add(a, uint32(ay)))
	ov = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	jf = je << 1
	if uint32(e4) < uint32(jf) {
		goto d0
	}
	e5 = e4
d1:
	Fn259(m, a3+e4, je, ov, e5, 8, 16)
	a = m.M
	ow = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if ow != 1 {
		goto d2
	}
	ox = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	oy = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	Fn257(m, ox, oy)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dT:
	bQ = m.Env.Malloc(m, int32(48))
	a = m.M
	if bQ == 0 {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(bQ)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = bP
	*(*int64)(unsafe.Add(a, uint32(bQ))) = 21474836480
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = 3
	i9 = 1
	goto aS
aR:
	ot = *(*int32)(unsafe.Add(a, uint32(b)+436))
	e2 = ot + eZ<<4
	*(*int32)(unsafe.Add(a, uint32(e2)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(e2)+8)) = bP
	*(*int64)(unsafe.Add(a, uint32(e2))) = 21474836480
	i9 = eZ + 1
	goto aS
dU:
	e1 = i8
	goto dV
dW:
	os = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	*(*int32)(unsafe.Add(a, uint32(c3))) = e1
	*(*int32)(unsafe.Add(a, uint32(c3)+4)) = os
	m.G0 = a2 + 16
	goto aR
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = jh
	base.MemoryCopy(m, b+448, b+520, int32(72))
	oB = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if c1 != oB {
		c6 = eY
		goto aW
	}
	c5 = b + 100
	oC = m.G0
	a4 = oC - 16
	m.G0 = a4
	e6 = 4
	ji = *(*int32)(unsafe.Add(a, uint32(c5)))
	oD = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	jj = ji << 1
	if uint32(e6) < uint32(jj) {
		goto d3
	}
	e7 = e6
d4:
	Fn259(m, a4+e6, ji, oD, e7, 8, 72)
	a = m.M
	oE = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if oE != 1 {
		goto d5
	}
	oF = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	oG = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	Fn257(m, oF, oG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dZ:
	c4 = m.Env.Malloc(m, int32(48))
	a = m.M
	if c4 == 0 {
		goto dK
	}
	rE = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(c4)+8)) = rE
	rF = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(c4))) = rF
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = 3
	jh = 1
	goto aV
aU:
	oA = *(*int32)(unsafe.Add(a, uint32(b)+580))
	jg = oA + e3<<4
	rC = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(jg))) = rC
	rD = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(jg)+8)) = rD
	jh = e3 + 1
	goto aV
d0:
	e5 = jf
	goto d1
d2:
	oz = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	*(*int32)(unsafe.Add(a, uint32(ay))) = e5
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = oz
	m.G0 = a3 + 16
	goto aU
aW:
	jk = 72
	base.MemoryCopy(m, c6+U*72+c0, b+448, jk)
	bR = c1 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bR
	jl = c0 + jk
	if i3 != jl {
		c0 = jl
		i5 = bR
		c1 = bR
		eY = c6
		goto dS
	}
	goto dX
d6:
	oI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c6 = oI
	goto aW
d3:
	e7 = jj
	goto d4
d5:
	oH = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	*(*int32)(unsafe.Add(a, uint32(c5))) = e7
	*(*int32)(unsafe.Add(a, uint32(c5)+4)) = oH
	m.G0 = a4 + 16
	goto d6
dQ:
	c7 = m.Env.Malloc(m, int32(10))
	a = m.M
	if c7 == 0 {
		goto dJ
	}
	jn = m.G1
	oN = int32(*(*uint16)(unsafe.Add(a, uint32(jn)+uint32(_consts[23]))))
	*(*uint16)(unsafe.Add(a, uint32(c7)+8)) = uint16(oN)
	rJ = *(*int64)(unsafe.Add(a, uint32(jn)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(c7))) = rJ
	e9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	V = m.Env.Malloc(m, int32(72))
	a = m.M
	if V == 0 {
		goto dI
	}
	jo = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < jo {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(e9))) = jo + 1
d7:
	jp = -1
	*(*int32)(unsafe.Add(a, uint32(V)+56)) = jp
	*(*int32)(unsafe.Add(a, uint32(V)+40)) = e8
	*(*int32)(unsafe.Add(a, uint32(V)+36)) = bl
	*(*int64)(unsafe.Add(a, uint32(V)+28)) = 10
	*(*int32)(unsafe.Add(a, uint32(V)+24)) = c7
	*(*int64)(unsafe.Add(a, uint32(V)+16)) = 45097156633
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = e9
	*(*int32)(unsafe.Add(a, uint32(V))) = jp
	bW = 0
	bX = 1
	ca = 1
	bY = V
	goto A
dD:
	jr = iY
	goto dE
dF:
	if q == 0 {
		goto dC
	}
	if h == 0 {
		goto u
	}
	oS = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[20])))
	if 0 < oT {
		goto d8
	}
	Fn224(m, h)
	a = m.M
u:
	jv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jv {
		goto aX
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jw
	if jw != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aX:
	jx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < jx {
		goto aY
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = jy
	if jy != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aY:
	Fn2039(m, b+216)
	a = m.M
	jz = q
	jA = ai
	goto aP
d8:
	jt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jt {
		goto u
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ju
	if ju != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto u
k:
	jI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jI {
		goto aZ
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jJ
	if jJ != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aZ:
	jK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < jK {
		a1 = az
		z = q
		U = db
		A = ai
		goto o
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = jL
	if jL != 0 {
		a1 = az
		z = q
		U = db
		A = ai
		goto o
	}
	kj = az
	kk = q
	kl = db
	km = ai
	goto aJ
dB:
	if dE == 0 {
		az = aj
		goto k
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if uint32(o0) <= uint32(bk) {
		az = aj
		goto k
	}
	dd = m.Env.Malloc(m, int32(10))
	a = m.M
	if dd == 0 {
		goto d9
	}
	jF = m.G1
	o1 = int32(*(*uint16)(unsafe.Add(a, uint32(jF)+uint32(_consts[23]))))
	*(*uint16)(unsafe.Add(a, uint32(dd)+8)) = uint16(o1)
	rQ = *(*int64)(unsafe.Add(a, uint32(jF)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(dd))) = rQ
	fg = *(*int32)(unsafe.Add(a, uint32(l2)))
	W = m.Env.Malloc(m, int32(72))
	a = m.M
	if W == 0 {
		goto ea
	}
	jG = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < jG {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(fg))) = jG + 1
eb:
	jH = -1
	*(*int32)(unsafe.Add(a, uint32(W)+56)) = jH
	*(*int32)(unsafe.Add(a, uint32(W)+44)) = bk
	*(*int64)(unsafe.Add(a, uint32(W)+36)) = 10
	*(*int32)(unsafe.Add(a, uint32(W)+32)) = dd
	*(*int32)(unsafe.Add(a, uint32(W)+28)) = 10
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = 2147483674
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = fg
	*(*int32)(unsafe.Add(a, uint32(W))) = jH
	X = 0
	Y = 1
	ac = 1
	Z = W
	goto d
dA:
	oY = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[20])))
	if !(0 < oZ) {
		Fn224(m, bS)
		a = m.M
		az = aj
		goto k
	}
	ff = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ff {
		az = ff
		goto k
	}
	dc = ff + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = dc
	if dc != 0 {
		az = dc
		goto k
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	az = dc
	goto k
ea:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d9:
	Fn194(m, 1, 10)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	if h == 0 {
		aA = a8
		aB = a9
		aC = ba
		aD = bb
		goto j
	}
	pm = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[20])))
	if 0 < pn {
		goto ec
	}
	Fn224(m, h)
	a = m.M
	aA = a8
	aB = a9
	aC = ba
	aD = bb
	goto j
dy:
	Fn1261(m, b+376)
	a = m.M
	a8 = aj
	a9 = q
	ba = fh
	bb = ai
	goto H
ed:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dx:
	if aj != 0 {
		goto ee
	}
	jM = *(*int32)(unsafe.Add(a, uint32(b)+384))
	o2 = *(*int32)(unsafe.Add(a, uint32(b)+380))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+388))
	o3 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if uint32(bT) <= uint32(o3-q) {
		goto ef
	}
	de = b + 100
	o4 = m.G0
	a6 = o4 - 16
	m.G0 = a6
	fi = bT + q
	if uint32(bT) <= uint32(fi) {
		goto eg
	}
	jN = 0
	Fn257(m, jN, jN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ee:
	Fn1268(m, b+376|4)
	a = m.M
	a8 = aj
	a9 = q
	ba = fh
	bb = ai
	goto H
a0:
	if o2 == 0 {
		goto eh
	}
	m.Env.Free(m, jM)
	a = m.M
eh:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dh
	a8 = j5
	a9 = dh
	ba = dh
	bb = j6
	goto H
a1:
	jQ = 72
	fo = jM
	fp = fn + fm*jQ
	jR = bT * jQ
	jS = fm
ei:
	base.MemoryCopy(m, b+520, fo, int32(72))
	jT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < jT {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = jT + 1
ej:
	Fn1314(m, b+448, e)
	a = m.M
	jU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < jU {
		goto a2
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = jV
	if jV != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a2:
	jW = *(*int32)(unsafe.Add(a, uint32(b)+576))
	if jW == -1 {
		goto ek
	}
	fq = *(*int32)(unsafe.Add(a, uint32(b)+584))
	if fq != jW {
		goto a3
	}
	pc = m.G0
	a7 = pc - 16
	m.G0 = a7
	fr = 4
	jX = *(*int32)(unsafe.Add(a, uint32(ay)))
	pd = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	jY = jX << 1
	if uint32(fr) < uint32(jY) {
		goto el
	}
	fs = fr
em:
	Fn259(m, a7+fr, jX, pd, fs, 8, 16)
	a = m.M
	pe = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if pe != 1 {
		goto en
	}
	pf = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	pg = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	Fn257(m, pf, pg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ef:
	if bT == 0 {
		j5 = aj
		dh = q
		j6 = ai
		goto a0
	}
	fm = q
	fn = ai
	goto a1
eo:
	pa = *(*int32)(unsafe.Add(a, uint32(b)+104))
	pb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fm = pb
	fn = pa
	goto a1
eg:
	fj = 4
	jO = *(*int32)(unsafe.Add(a, uint32(de)))
	o5 = *(*int32)(unsafe.Add(a, uint32(de)+4))
	jP = jO << 1
	if uint32(fi) < uint32(jP) {
		goto ep
	}
	fk = fi
eq:
	if uint32(fk) < uint32(fj) {
		goto er
	}
	fl = fk
es:
	Fn259(m, a6+fj, jO, o5, fl, 8, 72)
	a = m.M
	o6 = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	if o6 != 1 {
		goto et
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	o8 = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	Fn257(m, o7, o8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ep:
	fk = jP
	goto eq
er:
	fl = fj
	goto es
et:
	o9 = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	*(*int32)(unsafe.Add(a, uint32(de))) = fl
	*(*int32)(unsafe.Add(a, uint32(de)+4)) = o9
	m.G0 = a6 + 16
	goto eo
eu:
	j5 = j2
	dh = j3
	j6 = fn
	goto a0
a4:
	dg = 72
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = j0
	j1 = b + 448
	base.MemoryCopy(m, j1, b+520, dg)
	base.MemoryCopy(m, fp, j1, dg)
	j2 = fp + dg
	j3 = jS + 1
	j4 = jR + -72
	if j4 != 0 {
		fo = fo + dg
		fp = j2
		jR = j4
		jS = j3
		goto ei
	}
	goto eu
ek:
	df = m.Env.Malloc(m, int32(48))
	a = m.M
	if df == 0 {
		goto ed
	}
	rT = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(df)+8)) = rT
	rU = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(df))) = rU
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = df
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = 3
	j0 = 1
	goto a4
a3:
	pi = *(*int32)(unsafe.Add(a, uint32(b)+580))
	jZ = pi + fq<<4
	rR = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(jZ))) = rR
	rS = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(jZ)+8)) = rS
	j0 = fq + 1
	goto a4
el:
	fs = jY
	goto em
en:
	ph = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	*(*int32)(unsafe.Add(a, uint32(ay))) = fs
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = ph
	m.G0 = a7 + 16
	goto a3
dz:
	j7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < j7 {
		X = a5
		Y = bV
		ac = b9
		Z = bU
		goto d
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = j8
	if j8 != 0 {
		X = a5
		Y = bV
		ac = b9
		Z = bU
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	X = a5
	Y = bV
	ac = b9
	Z = bU
	goto d
ec:
	j9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < j9 {
		aA = a8
		aB = a9
		aC = ba
		aD = bb
		goto j
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ka
	if ka != 0 {
		aA = a8
		aB = a9
		aC = ba
		aD = bb
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aA = a8
	aB = a9
	aC = ba
	aD = bb
	goto j
}
func Fn1997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bt, nR, b, ev, g7, nS, f, Y, c3, c4, ew, g8, nT, K, c5, c6 int32
	var c7, ex, g9, Z, c8, ey, ha, hb, nU, ez, eA, eB, hc, bZ, nV, L int32
	var nW, hd, c9, w, eC, x, bu, b0, nX, nY, aX, he, hf, hg, nZ, eD int32
	var n0, y, hh, hi, n1, hj, n2, eE, n3, z, hk, hl, n4, n5, n6, n7 int32
	var n8, n9, hm, eF, eG, b1, b2, da, db, b3, bv, oa, aa, hn, ho, eH int32
	var hp, ob, oc, eI, od, dc, dd, oe, aY, hq, of, hr, eJ, hs, og, oh int32
	var oi, oj, ok, eK, ht, bw, b4, ol, hu, de, om, aZ, eL, hv, on, hw int32
	var eM, oo, op, oq, or, os, eN, q, hx, hy, ot, hz, r, ab, N, eO int32
	var hA, ou, hB, hC, ov, df, ow, eP, ox, dg, dh, oy, a0, hD, oz, hE int32
	var eQ, hF, oA, oB, oC, oD, oE, oF, hG, b5, oG, hH, di, oH, a1, eR int32
	var hI, eS, hJ, oI, hK, eT, eU, oJ, oK, oL, oM, oN, oO, eV, eW, hL int32
	var eX, eY, hM, hN, oP, oQ, hO, hP, eZ, oR, a2, e0, hQ, oS, hR, e1 int32
	var oT, oU, oV, oW, oX, e2, b6, hS, b7, hT, hU, hV, e3, hW, dj, dk int32
	var dl, hX, hY, hZ, h0, e4, e5, e6, dm, h1, h2, h3, h4, oY, oZ, o0 int32
	var o1, o2, o3, ac, g, ad, dn, ae, o4, o5, h5, h6, a3, bx, by, bz int32
	var h7, do, o6, o7, h8, dp, h9, o8, o9, pa, pb, e7, pc, h, ia, ib int32
	var ic, id, ie, ig, ih, e8, ii, pd, dq, pe, ij, ik, il, e9, pf, pg int32
	var ph, pi, b8, b9, ca, cb, im, in, fa, io, pj, A, ip, iq, pk, ir int32
	var is, pl, fb, fc, fd, it, cc, pm, O, pn, iu, dr, iv, B, fe, C int32
	var ds, a4, ff, iw, ix, po, pp, pq, bA, fg, iy, fh, iz, iA, iB, iC int32
	var P, a5, Q, iD, fi, iE, pr, iF, iG, ps, dt, pt, pu, pv, fj, fk int32
	var cd, ce, du, dv, cf, bB, pw, af, iH, iI, fl, iJ, px, py, fm, pz int32
	var dw, dx, pA, a6, iK, pB, iL, fn, iM, pC, pD, pE, pF, pG, fo, iN int32
	var bC, cg, pH, iO, dy, pI, a7, fp, iP, pJ, iQ, fq, pK, pL, pM, pN int32
	var pO, fr, s, iR, iS, pP, fs, pQ, dz, dA, pR, a8, iT, pS, iU, ft int32
	var iV, pT, pU, pV, pW, pX, pY, iW, ch, pZ, iX, dB, p0, a9, fu, iY int32
	var fv, iZ, p1, i0, fw, fx, p2, p3, p4, p5, p6, p7, i1, fy, fz, i2 int32
	var fA, fB, i3, i4, p8, p9, i5, i6, fC, qa, ba, fD, i7, qb, i8, fE int32
	var qc, qd, qe, qf, qg, fF, ci, i9, cj, ja, jb, jc, fG, jd, je, jf int32
	var dC, jg, jh, ji, jj, fH, fI, fJ, dD, jk, jl, jm, jn, qh, qi, qj int32
	var qk, ql, qm, bD, D, bE, bF, jo, bG, qn, qo, jp, jq, R, bH, bI int32
	var ag, bJ, jr, qp, qq, qr, js, jt, ju, jv, fK, jw, qs, dE, qt, jx int32
	var jy, jz, fL, qu, ah, ai, aj, ak, bb, dF, qv, qw, jA, jB, jC, fM int32
	var jD, jE, dG, jF, qx, qy, qz, qA, fN, qB, i, jG, jH, jI, jJ, jK int32
	var jL, ck, cl, cm, cn, jM, jN, al, am, an, ao, jO, jP, fO, jQ, qC int32
	var dH, qD, jR, jS, jT, qE, jU, jV, jW, jX, jY, jZ, j0, j1, j, ap int32
	var co, cp, cq, cr, j2, j3, qF, fP, fQ, fR, j4, cs, qG, S, qH, j5 int32
	var dI, j6, E, fS, F, dJ, fT, bc, j7, j8, j9, ka, qI, qJ, qK, bK int32
	var fU, kb, fV, kc, kd, ke, kf, kg, kh, T, bd, qL, U, ki, fW, kj int32
	var qM, kk, kl, qN, dK, qO, qP, qQ, fX, fY, ct, dL, cu, dM, cv, bL int32
	var qR, aq, km, kn, fZ, ko, qS, qT, f0, qU, dN, dO, qV, be, kp, qW int32
	var kq, f1, kr, qX, qY, qZ, q0, q1, f2, ks, bM, cw, q2, kt, dP, q3 int32
	var bf, f3, ku, q4, kv, f4, q5, q6, q7, q8, q9, f5, t, kw, kx, ra int32
	var f6, rb, dQ, dR, rc, bg, ky, rd, kz, f7, kA, re, rf, rg, rh, ri int32
	var rj, kB, cx, rk, kC, dS, rl, bh, f8, kD, f9, kE, rm, kF, ga, gb int32
	var rn, ro, rp, rq, rr, rs, kG, gc, gd, kH, ge, gf, kI, kJ, rt, ru int32
	var kK, kL, gg, rv, bi, gh, kM, rw, kN, gi, rx, ry, rz, rA, rB, gj int32
	var cy, kO, cz, kP, kQ, kR, gk, kS, kT, kU, dT, kV, kW, kX, kY, gl int32
	var gm, gn, dU, kZ, k0, k1, k2, rC, rD, rE, rF, rG, rH, bN, G, bO int32
	var bP, bQ, k3, rI, rJ, k4, k5, V, bR, bS, bT, ar, k6, k7, k8, rK int32
	var rL, rM, k9, la, lb, lc, gp, ld, rN, dV, rO, le, lf, lg, gq, rP int32
	var as, at, au, bj, av, dW, rQ, rR, lh, li, lj, lk, ll, rS, gr, lm int32
	var ln, dX, lo, rT, rU, rV, rW, gs, rX, k, lp, lq, lr, ls, lt, lu int32
	var cA, cB, cC, cD, lv, lw, aw, ax, ay, az, lx, ly, gt, lz, rY, dY int32
	var rZ, lA, lB, lC, r0, lD, lE, lF, lG, lH, lI, lJ, lK, l, aA, cE int32
	var cF, cG, cH, lL, dZ, r1, r2, r3, r4, r5, d0, lM, r6, lN, d, r7 int32
	var d1, r8, lO, lP, lQ, lR, r9, lS, d2, sa, sb, sc, sd, se, d3, lT int32
	var sf, lU, e, sg, d4, sh, si, bk, d5, gu, lV, lW, sj, gv, gw, gx int32
	var lX, cI, sk, W, lY, d6, d7, H, lZ, X, bU, cJ, sl, sm, gy, l4 int32
	var sn, so, d8, d9, c, cK, sp, gz, sq, I, l5, l6, sr, gA, ss, st int32
	var l7, cL, cM, bV, su, aB, l8, l9, gB, ma, sv, sw, gC, sx, ea, eb int32
	var sy, bl, mb, sz, mc, gD, md, sA, sB, sC, sD, sE, gE, me, bW, cN int32
	var sF, mf, ec, sG, bm, gF, mg, sH, mh, gG, sI, sJ, sK, sL, sM, gH int32
	var u, mi, mj, bn, gI, mk, sN, ml, mm, sO, ed, sP, gJ, sQ, ee, ef int32
	var sR, bo, mn, sS, mo, gK, mp, sT, sU, sV, sW, sX, sY, mq, cO, sZ int32
	var mr, eg, s0, bp, gL, ms, gM, mt, s1, mu, gN, gO, s2, s3, s4, s5 int32
	var s6, s7, gP, gQ, mv, gR, gS, mw, mx, s8, s9, my, mz, gT, ta, bq int32
	var gU, mA, tb, mB, gV, tc, td, te, tf, tg, gW, cP, mC, cQ, mD, mE int32
	var mF, gX, mG, eh, ei, ej, mH, mI, mJ, mK, gY, gZ, g0, ek, mL, mM int32
	var mN, mO, th, ti, tj, tk, tl, tm, aC, aD, aE, tn, to, mP, mQ, br int32
	var bX, bY, mR, el, tp, tq, mS, em, mT, tr, ts, tt, tu, g1, tv, n int32
	var mU, mV, mW, mX, mY, mZ, m0, g2, m1, tw, en, tx, m2, m3, m4, g3 int32
	var ty, tz, tA, tB, cR, cS, cT, cU, m5, m6, g4, m7, tC, J, m8, m9 int32
	var tD, aF, aG, aH, aI, tE, tF, na, nb, aJ, aK, aL, aM, nc, nd, g5 int32
	var ne, tG, eo, tH, nf, ng, nh, tI, ni, nj, nk, nl, nm, nn, no, np int32
	var o, aN, cV, cW, cX, cY, aO, aP, aQ, bs, aR, ep, tJ, tK, nq, nr int32
	var aS, aT, aU, aV, ns, nt, g6, nu, tL, eq, tM, nv, nw, nx, tN, ny int32
	var nz, nA, nB, nC, nD, nE, nF, p, aW, cZ, c0, c1, c2, v int32
	var er, tO, tP, tQ, tR, nG, nH, tS, tT, tU, tV, nI, tW, tX, tY, tZ int64
	var t0, t1, t2, t3, t4, t5, t6, t7, t8, t9, ua, ub, nJ, nK, uc, ud int64
	var ue, uf, ug, uh, ui, uj, nL, es, uk, ul, um, un, uo, up, uq, ur int64
	var us, ut, uu, uv, uw, ux, uy, uz, nM, uA, uB, uC, uD, uE, uF, uG int64
	var et, uH, uI, uJ, uK, uL, uM, uN, uO, uP, uQ, uR, uS, uT, uU, uV int64
	var uW, nN, uX, uY, uZ, u0, u1, u2, u3, u4, u5, u6, u7, u8, u9, va int64
	var vb, vc, vd, ve, vf, vg, vh, vi, vj, vk, vl, vm, vn, vo, vp, vq int64
	var vr, eu, vs, vt, vu, vv, nO, vw, vx, vy, vz, vA, vB, vC, vD, vE int64
	var vF, vG, vH, vI, vJ, vK, vL, nP, vM, vN, vO, vP, vQ, vR, vS, vT int64
	var nQ, vU, vV, vW, vX, vY, vZ int64
	bt = 0
	nR = m.G0
	b = nR - 304
	m.G0 = b
	switch l1 {
	default:
	case 1:
		goto aV
	case 2:
		goto aW
	case 3:
		goto aX
	case 4:
		goto aY
	case 5:
		goto aZ
	}
	ev = *(*int32)(unsafe.Add(a, uint32(l2)))
	g7 = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741824 <= g7 {
		f = ev
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = g7 + 1
	nS = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = nS
a0:
	Y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+8))
	if c4 != 0 {
		goto a1
	}
	fP = 0
	fQ = 4
a2:
	fR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fR
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fQ
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fR
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 34359738368
	if fP == fR {
		goto a3
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	cs = b + 152
	qG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	S = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+20)))
	j5 = qH & 1
	dI = b + 200
	j6 = 0
	E = j6
	fS = bt
	F = j4
	dJ = 8
	et = 0
	fT = bt
	bc = j6
a4:
	if j5 != 0 {
		goto a5
	}
	j7 = base.I32_wrap_i64(int64(uint64(et) >> 32))
	j8 = base.I32_wrap_i64(et)
	j9 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(Y) < uint32(j9) {
		goto a6
	}
	ka = j9
a7:
	if uint32(bc) < uint32(ka) {
		kg = j7
		kh = j8
		T = fS
		bd = 2
		goto P
	}
	qI = *(*int32)(unsafe.Add(a, uint32(F)+68))
	fX = j7
	fY = j8
	ct = fS
	dL = fT
	cu = 2
	dM = qI
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fX
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fY
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cu
	cv = b + 144
	bL = b + 72
	qR = m.G0
	aq = qR - 32
	m.G0 = aq
	km = *(*int32)(unsafe.Add(a, uint32(dM+8)))
	if 2 < km {
		goto a9
	}
	kn = 44
ba:
	switch kn {
	default:
	case 2, 12:
		goto bb
	case 52:
		goto bc
	case 58, 59:
		goto bd
	case 61:
		goto be
	}
	Fn2377(m, cv, bL)
	a = m.M
m:
	m.G0 = aq + 32
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ko = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ko == -1 {
		goto bf
	}
	uJ = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = uJ
	uK = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = uK
	uL = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = uL
	qS = *(*int32)(unsafe.Add(a, uint32(b)+156))
	qT = *(*int32)(unsafe.Add(a, uint32(b)+152))
	as = fZ
	at = qT
	au = qS
	bj = ct
	av = ko
	dW = cu
w:
	if dW != 1 {
		aw = as
		ax = at
		ay = au
		az = av
		goto i
	}
	rQ = m.G1
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[20])))
	if 0 < rR {
		goto bg
	}
	Fn224(m, bj)
	a = m.M
	aw = as
	ax = at
	ay = au
	az = av
i:
	Fn1268(m, b+16)
	a = m.M
	lx = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ly = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ly == 0 {
		goto bh
	}
	gt = lx
	lz = ly
bi:
	rY = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(gt)))
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[20])))
	if 0 < rZ {
		goto bj
	}
	Fn224(m, dY)
	a = m.M
x:
	lC = lz + -1
	if lC != 0 {
		gt = gt + 4
		lz = lC
		goto bi
	}
bh:
	r0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if r0 == 0 {
		goto bk
	}
	m.Env.Free(m, lx)
	a = m.M
bk:
	lD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < lD {
		l = l0
		aA = b
		cE = aw
		cF = ax
		cG = ay
		cH = az
		goto n
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = lE
	if lE != 0 {
		l = l0
		aA = b
		cE = aw
		cF = ax
		cG = ay
		cH = az
		goto n
	}
	lF = l0
	lG = b
	lH = aw
	lI = ax
	lJ = ay
	lK = az
bl:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = lF
	aA = lG
	cE = lH
	cF = lI
	cG = lJ
	cH = lK
n:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = cG
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = cF
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = cE
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = cH
	u1 = *(*int64)(unsafe.Add(a, uint32(aA)+72))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = u1
	u2 = *(*int64)(unsafe.Add(a, uint32(aA)+80))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = u2
	u3 = *(*int64)(unsafe.Add(a, uint32(aA)+88))
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = u3
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	v = aA
a:
	m.G0 = v + 304
	return
j:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = c1
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = c2
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = c0
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = cZ
	vX = *(*int64)(unsafe.Add(a, uint32(aW)+72))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = vX
	vY = *(*int64)(unsafe.Add(a, uint32(aW)+80))
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = vY
	vZ = *(*int64)(unsafe.Add(a, uint32(aW)+88))
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = vZ
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	v = aW
	goto a
Q:
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	p = nA
	aW = nB
	cZ = nC
	c0 = nD
	c1 = nE
	c2 = nF
	goto j
b:
	Fn1268(m, b+16)
	a = m.M
	ns = *(*int32)(unsafe.Add(a, uint32(b)+8))
	nt = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if nt == 0 {
		goto bm
	}
	g6 = ns
	nu = nt
bn:
	tL = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(g6)))
	tM = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[20])))
	if 0 < tM {
		goto bo
	}
	Fn224(m, eq)
	a = m.M
y:
	nx = nu + -1
	if nx != 0 {
		g6 = g6 + 4
		nu = nx
		goto bn
	}
bm:
	tN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if tN == 0 {
		goto bp
	}
	m.Env.Free(m, ns)
	a = m.M
bp:
	ny = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ny {
		p = l0
		aW = b
		cZ = aS
		c0 = aT
		c1 = aU
		c2 = aV
		goto j
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = nz
	if nz != 0 {
		p = l0
		aW = b
		cZ = aS
		c0 = aT
		c1 = aU
		c2 = aV
		goto j
	}
	nA = l0
	nB = b
	nC = aS
	nD = aT
	nE = aU
	nF = aV
	goto Q
o:
	if ep != 1 {
		aS = aO
		aT = aP
		aU = aQ
		aV = aR
		goto b
	}
	tJ = m.G1
	tK = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[20])))
	if 0 < tK {
		goto bq
	}
	Fn224(m, bs)
	a = m.M
	aS = aO
	aT = aP
	aU = aQ
	aV = aR
	goto b
aX:
	si = *(*int32)(unsafe.Add(a, uint32(l2)))
	bk = Fn370(m, si)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	gu = *(*int32)(unsafe.Add(a, uint32(d5)+8))
	if gu != 0 {
		goto br
	}
	gv = 0
	gw = 4
bs:
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gx
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gw
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gu
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 34359738368
	if gv == gx {
		el = 0
		goto R
	}
	lX = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	cI = b + 152
	sk = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	W = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+20)))
	d6 = lY & 1
	d7 = b + 200
	H = 0
	lZ = gw
	X = lX
	eu = 0
	bU = 8
	cJ = bt
bt:
	if d6 != 0 {
		goto bu
	}
	d8 = base.I32_wrap_i64(int64(uint64(eu) >> 32))
	d9 = base.I32_wrap_i64(eu)
	c = lZ
	cK = 2
bv:
	Fn297(m, b+144, bk)
	a = m.M
	sp = *(*int32)(unsafe.Add(a, uint32(b)+144))
	switch sp {
	case 0:
		goto bw
	default:
	case 2:
		goto bx
	}
	vs = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = vs
	vt = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = vt
	vu = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = vu
	vv = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = vv
	gz = m.G1
	sq = m.G0
	I = sq - 32
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(I))) = gz + 206377
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = gz + 525636
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = b + 72
	l5 = m.G2
	nO = 32
	l6 = 8
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = base.I64_extend_i32_u(l5+28)<<(uint(nO)%64) | base.I64_extend_i32_u(I+l6)
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = base.I64_extend_i32_u(l5+l6)<<(uint(nO)%64) | base.I64_extend_i32_u(I)
	sr = m.G1
	Fn217(m, sr+3518, I+16, gz+526596)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	r9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	lS = m.Env.PyObject_GetIter(m, r9)
	a = m.M
	if lS != 0 {
		goto by
	}
	d2 = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if d2 == 0 {
		goto bz
	}
	sa = m.G1
	sb = *(*int32)(unsafe.Add(a, uint32(d2)+4))
	sc = *(*int32)(unsafe.Add(a, uint32(sa)+uint32(_consts[10])))
	if sc == 2 {
		goto bA
	}
	Fn187(m, b+303)
	a = m.M
bA:
	sd = m.G1
	se = *(*int32)(unsafe.Add(a, uint32(sd)+uint32(_consts[11])))
	if sb == se {
		goto bB
	}
	d3 = b + 224
	lT = 0
	sf = m.G0
	lU = 48
	e = sf - lU
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = d2
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(lT)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(lT)
	sg = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(sg)
	Fn3039(m, e+36, e+47)
	a = m.M
	vg = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(d3)+24)) = vg
	vh = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(d3)+16)) = vh
	vi = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(d3)+8)) = vi
	vj = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(d3))) = vj
	m.G0 = e + lU
bC:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	d4 = b + 224
	vk = *(*int64)(unsafe.Add(a, uint32(d4)))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = vk
	vl = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = vl
	vm = *(*int64)(unsafe.Add(a, uint32(d4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = vm
	vn = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = vn
	vo = *(*int64)(unsafe.Add(a, uint32(d4)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = vo
	vp = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = vp
	vq = *(*int64)(unsafe.Add(a, uint32(d4)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = vq
	vr = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = vr
	sh = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = sh
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	v = b
	goto a
aZ:
	lL = m.Env.PyObject_GetIter(m, l2)
	a = m.M
	if lL != 0 {
		goto bD
	}
	dZ = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if dZ == 0 {
		goto bE
	}
	r1 = m.G1
	r2 = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	r3 = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[10])))
	if r3 == 2 {
		goto bF
	}
	Fn187(m, b+303)
	a = m.M
bF:
	r4 = m.G1
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[11])))
	if r2 == r5 {
		goto bG
	}
	d0 = b + 264
	lM = 0
	r6 = m.G0
	lN = 48
	d = r6 - lN
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = dZ
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(lM)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(lM)
	r7 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(r7)
	Fn3039(m, d+36, d+47)
	a = m.M
	u4 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d0)+24)) = u4
	u5 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d0)+16)) = u5
	u6 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d0)+8)) = u6
	u7 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d0))) = u7
	m.G0 = d + lN
bH:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	d1 = b + 264
	u8 = *(*int64)(unsafe.Add(a, uint32(d1)))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = u8
	u9 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = u9
	va = *(*int64)(unsafe.Add(a, uint32(d1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = va
	vb = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = vb
	vc = *(*int64)(unsafe.Add(a, uint32(d1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = vc
	vd = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = vd
	ve = *(*int64)(unsafe.Add(a, uint32(d1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = ve
	vf = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = vf
	r8 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = r8
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	lO = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < lO {
		v = b
		goto a
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = lP
	if lP == 0 {
		goto S
	}
	v = b
	goto a
bI:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	Fn194(m, 1, 10)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	lv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < lv {
		l = l0
		aA = b
		cE = cA
		cF = cB
		cG = cC
		cH = cD
		goto n
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = lw
	if lw != 0 {
		l = l0
		aA = b
		cE = cA
		cF = cB
		cG = cC
		cH = cD
		goto n
	}
	lF = l0
	lG = b
	lH = cA
	lI = cB
	lJ = cC
	lK = cD
	goto bl
T:
	Fn1268(m, b+16)
	a = m.M
	cA = ls
	cB = lt
	cC = lu
	cD = -1
	goto z
U:
	rS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	gr = *(*int32)(unsafe.Add(a, uint32(rS+ll<<2)))
	lm = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < lm {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(gr))) = lm + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gr
	ln = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ln
	Fn440(m, b+144)
	a = m.M
	dX = m.Env.Malloc(m, int32(10))
	a = m.M
	if dX == ln {
		goto bJ
	}
	lo = m.G1
	rT = int32(*(*uint16)(unsafe.Add(a, uint32(lo)+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(dX)+8)) = uint16(rT)
	u0 = *(*int64)(unsafe.Add(a, uint32(lo)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(dX))) = u0
	rU = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	rV = *(*int32)(unsafe.Add(a, uint32(l3)))
	rW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	gs = *(*int32)(unsafe.Add(a, uint32(rW)))
	rX = *(*int32)(unsafe.Add(a, uint32(c3)+8))
	k = m.Env.Malloc(m, int32(72))
	a = m.M
	if k == 0 {
		goto bI
	}
	lp = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < lp {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(gs))) = lp + 1
bL:
	lq = -1
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = lq
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = rX
	*(*int64)(unsafe.Add(a, uint32(k)+36)) = 10
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = dX
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = 10
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = rU
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = rV
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = -2147483622
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = gs
	*(*int32)(unsafe.Add(a, uint32(k))) = lq
	lr = 1
	aw = lr
	ax = k
	ay = lr
	az = 0
	goto i
a3:
	lj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(Y) < uint32(lj) {
		goto bM
	}
	lk = lj
bN:
	if lk != 0 {
		ll = 0
		goto U
	}
	ls = c4
	lt = fQ
	lu = 0
	goto T
bO:
	Fn194(m, 4, j2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	j2 = c4 << 2
	j3 = m.Env.Malloc(m, j2)
	a = m.M
	if j3 == 0 {
		goto bO
	}
	qF = *(*int32)(unsafe.Add(a, uint32(c3)+8))
	fP = qF
	fQ = j3
	goto a2
k:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = cr
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = cq
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cp
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = co
	uE = *(*int64)(unsafe.Add(a, uint32(ap)+72))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = uE
	uF = *(*int64)(unsafe.Add(a, uint32(ap)+80))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = uF
	uG = *(*int64)(unsafe.Add(a, uint32(ap)+88))
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = uG
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	v = ap
	goto a
V:
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	j = jW
	ap = jX
	co = jY
	cp = jZ
	cq = j0
	cr = j1
	goto k
c:
	Fn1268(m, b+16)
	a = m.M
	jO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	jP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if jP == 0 {
		goto bP
	}
	fO = jO
	jQ = jP
bQ:
	qC = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(fO)))
	qD = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[20])))
	if 0 < qD {
		goto bR
	}
	Fn224(m, dH)
	a = m.M
A:
	jT = jQ + -1
	if jT != 0 {
		fO = fO + 4
		jQ = jT
		goto bQ
	}
bP:
	qE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if qE == 0 {
		goto bS
	}
	m.Env.Free(m, jO)
	a = m.M
bS:
	jU = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < jU {
		j = l0
		ap = b
		co = al
		cp = am
		cq = an
		cr = ao
		goto k
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = jV
	if jV != 0 {
		j = l0
		ap = b
		co = al
		cp = am
		cq = an
		cr = ao
		goto k
	}
	jW = l0
	jX = b
	jY = al
	jZ = am
	j0 = an
	j1 = ao
	goto V
bT:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	Fn194(m, 1, 10)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	jM = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < jM {
		j = l0
		ap = b
		co = ck
		cp = cl
		cq = cm
		cr = cn
		goto k
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = jN
	if jN != 0 {
		j = l0
		ap = b
		co = ck
		cp = cl
		cq = cm
		cr = cn
		goto k
	}
	jW = l0
	jX = b
	jY = ck
	jZ = cl
	j0 = cm
	j1 = cn
	goto V
W:
	Fn1268(m, b+16)
	a = m.M
	ck = -1
	cl = jJ
	cm = jK
	cn = jL
	goto B
X:
	fM = *(*int32)(unsafe.Add(a, uint32(K+jC<<2+16)))
	jD = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < jD {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(fM))) = jD + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fM
	jE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = jE
	Fn440(m, b+144)
	a = m.M
	dG = m.Env.Malloc(m, int32(10))
	a = m.M
	if dG == jE {
		goto bU
	}
	jF = m.G1
	qx = int32(*(*uint16)(unsafe.Add(a, uint32(jF)+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(dG)+8)) = uint16(qx)
	uD = *(*int64)(unsafe.Add(a, uint32(jF)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(dG))) = uD
	qy = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	qz = *(*int32)(unsafe.Add(a, uint32(l3)))
	qA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(qA)))
	qB = *(*int32)(unsafe.Add(a, uint32(c6)+8))
	i = m.Env.Malloc(m, int32(72))
	a = m.M
	if i == 0 {
		goto bT
	}
	jG = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < jG {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(fN))) = jG + 1
bW:
	jH = -1
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = jH
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = qB
	*(*int64)(unsafe.Add(a, uint32(i)+36)) = 10
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = dG
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 10
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = qy
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = qz
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = -2147483622
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = fN
	*(*int32)(unsafe.Add(a, uint32(i))) = jH
	jI = 1
	al = 0
	am = jI
	an = i
	ao = jI
	goto c
bX:
	if c5 != 0 {
		jC = 0
		goto X
	}
	jJ = c7
	jK = fc
	jL = 0
	goto W
p:
	if dF != 1 {
		al = ah
		am = ai
		an = aj
		ao = ak
		goto c
	}
	qv = m.G1
	qw = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[20])))
	if 0 < qw {
		goto bY
	}
	Fn224(m, bb)
	a = m.M
	al = ah
	am = ai
	an = aj
	ao = ak
	goto c
bZ:
	Fn194(m, 4, ir)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fd
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fc
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 34359738368
	if fb == fd {
		goto bX
	}
	it = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	cc = b + 152
	pm = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	O = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	pn = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+20)))
	iu = pn & 1
	dr = b + 200
	iv = 0
	B = iv
	fe = bt
	C = it
	es = 0
	ds = 8
	a4 = iv
	ff = bt
b0:
	if iu != 0 {
		goto b1
	}
	iw = base.I32_wrap_i64(int64(uint64(es) >> 32))
	ix = base.I32_wrap_i64(es)
	if uint32(a4) < uint32(c5) {
		iB = iw
		iC = ix
		P = fe
		a5 = 2
		goto Z
	}
	po = *(*int32)(unsafe.Add(a, uint32(C)+68))
	fj = iw
	fk = ix
	cd = fe
	ce = 2
	du = po
	dv = ff
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fj
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fk
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dv
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ce
	cf = b + 144
	bB = b + 72
	pw = m.G0
	af = pw - 32
	m.G0 = af
	iH = *(*int32)(unsafe.Add(a, uint32(du+8)))
	if 2 < iH {
		goto b3
	}
	iI = 44
b4:
	switch iI {
	default:
	case 2, 12:
		goto b5
	case 52:
		goto b6
	case 58, 59:
		goto b7
	case 61:
		goto b8
	}
	Fn2377(m, cf, bB)
	a = m.M
q:
	m.G0 = af + 32
	fl = *(*int32)(unsafe.Add(a, uint32(b)+148))
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if iJ == -1 {
		goto b9
	}
	um = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = um
	un = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = un
	uo = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = uo
	px = *(*int32)(unsafe.Add(a, uint32(b)+156))
	py = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ah = iJ
	ai = fl
	aj = py
	ak = px
	bb = cd
	dF = ce
	goto p
ca:
	ir = c7 << 2
	is = m.Env.Malloc(m, ir)
	a = m.M
	if is == 0 {
		goto bZ
	}
	pl = *(*int32)(unsafe.Add(a, uint32(c6)+8))
	fb = pl
	fc = is
	goto Y
aW:
	ex = *(*int32)(unsafe.Add(a, uint32(l2)))
	g9 = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < g9 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = g9 + 1
cb:
	Z = Fn365(m, ex)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	ey = *(*int32)(unsafe.Add(a, uint32(c8)+8))
	if ey != 0 {
		goto cc
	}
	ez = 0
	eA = 4
cd:
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 34359738368
	if ez == eB {
		do = 0
		goto aa
	}
	hc = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	bZ = b + 152
	nV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	L = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+20)))
	hd = nW & 1
	c9 = b + 200
	w = 0
	eC = eA
	x = hc
	er = 0
	bu = 8
	b0 = bt
ce:
	if hd == 0 {
		goto cf
	}
	nX = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[20])))
	if nY <= 0 {
		goto cg
	}
	aX = *(*int32)(unsafe.Add(a, uint32(x)+56))
	he = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < he {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = he + 1
ch:
	hf = *(*int32)(unsafe.Add(a, uint32(x)+64))
	hg = *(*int32)(unsafe.Add(a, uint32(x)+60))
	Fn297(m, b+144, Z)
	a = m.M
	nZ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	switch nZ {
	case 0:
		goto ci
	default:
	case 2:
		goto cj
	}
	tO = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = tO
	tP = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = tP
	tQ = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = tQ
	tR = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = tR
	eD = m.G1
	n0 = m.G0
	y = n0 - 32
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(y))) = eD + 206343
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = eD + 525636
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = b + 72
	hh = m.G2
	nG = 32
	hi = 8
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = base.I64_extend_i32_u(hh+28)<<(uint(nG)%64) | base.I64_extend_i32_u(y+hi)
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = base.I64_extend_i32_u(hh+hi)<<(uint(nG)%64) | base.I64_extend_i32_u(y)
	n1 = m.G1
	Fn217(m, n1+3518, y+16, eD+526580)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	ew = *(*int32)(unsafe.Add(a, uint32(l2)))
	g8 = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741824 <= g8 {
		K = ew
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(ew))) = g8 + 1
	nT = *(*int32)(unsafe.Add(a, uint32(l2)))
	K = nT
ck:
	c5 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+8))
	if c7 != 0 {
		goto ca
	}
	fb = 0
	fc = 4
	goto Y
cl:
	Fn194(m, 4, ha)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	ha = ey << 2
	hb = m.Env.Malloc(m, ha)
	a = m.M
	if hb == 0 {
		goto cl
	}
	nU = *(*int32)(unsafe.Add(a, uint32(c8)+8))
	ez = nU
	eA = hb
	goto cd
aa:
	Fn297(m, b+144, Z)
	a = m.M
	o6 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	switch o6 {
	case 0:
		goto cm
	default:
	case 2:
		goto cn
	}
	ug = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ug
	uh = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = uh
	ui = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ui
	uj = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = uj
	fa = m.G1
	io = 32
	pj = m.G0
	A = pj - io
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(A))) = fa + 206343
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = fa + 525636
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = b + io
	ip = m.G2
	nL = 32
	iq = 8
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = base.I64_extend_i32_u(ip+28)<<(uint(nL)%64) | base.I64_extend_i32_u(A+iq)
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = base.I64_extend_i32_u(ip+iq)<<(uint(nL)%64) | base.I64_extend_i32_u(A)
	pk = m.G1
	Fn217(m, pk+3518, A+16, fa+526580)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
co:
	do = a3
	goto aa
d:
	h7 = x + 72
	if h7 != hc+ez*72 {
		w = a3
		eC = bx
		x = h7
		er = er + 1
		bu = by
		b0 = bz
		goto ce
	}
	goto co
r:
	if dn != 1 {
		a3 = ac
		bx = g
		by = ad
		bz = ae
		goto d
	}
	o4 = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[20])))
	if 0 < o5 {
		goto cp
	}
	Fn224(m, g)
	a = m.M
	a3 = ac
	bx = g
	by = ad
	bz = ae
	goto d
cq:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	o2 = m.G1
	o3 = m.G1
	Fn217(m, o3+206209, 145, o2+518612)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	o0 = m.G1
	o1 = m.G1
	Fn217(m, o1+206209, 145, o0+518612)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	oY = m.G1
	oZ = m.G1
	Fn217(m, oZ+206209, 145, oY+518612)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ab
	eO = *(*int32)(unsafe.Add(a, uint32(x)+56))
	hA = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < hA {
		hB = eO
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(eO))) = hA + 1
	ou = *(*int32)(unsafe.Add(a, uint32(x)+56))
	hB = ou
cu:
	hC = *(*int32)(unsafe.Add(a, uint32(L)+24))
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = hB
	ov = *(*int32)(unsafe.Add(a, uint32(x)+68))
	Fn1891(m, b+32, ov+8, b+28, L)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(b)+32))
	switch df + 1 {
	case 0:
		goto cv
	case 1:
		goto cw
	default:
	}
	uc = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = uc
	ud = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ud
	ue = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ue
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dm = *(*int32)(unsafe.Add(a, uint32(L)+24))
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = hC
	if dm == 0 {
		goto C
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < h1 {
		goto C
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = h2
	if h2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
C:
	h3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < h3 {
		aO = df
		aP = e6
		aQ = e4
		bs = r
		aR = e5
		ep = N
		goto o
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = h4
	if h4 != 0 {
		aO = df
		aP = e6
		aQ = e4
		bs = r
		aR = e5
		ep = N
		goto o
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	aO = df
	aP = e6
	aQ = e4
	bs = r
	aR = e5
	ep = N
	goto o
ci:
	ot = *(*int32)(unsafe.Add(a, uint32(b)+148))
	hz = hg
	r = aX
	nJ = base.I64_extend_i32_u(hf)
	ab = ot
	N = 1
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eF
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = db
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b2
	b3 = b + 144
	bv = b + 72
	oa = m.G0
	aa = oa - 32
	m.G0 = aa
	hn = *(*int32)(unsafe.Add(a, uint32(da+8)))
	if 2 < hn {
		goto cx
	}
	ho = 44
cy:
	switch ho {
	default:
	case 2, 12:
		goto cz
	case 52:
		goto cA
	case 58, 59:
		goto cB
	case 61:
		goto cC
	}
	Fn2377(m, b3, bv)
	a = m.M
s:
	m.G0 = aa + 32
	eH = *(*int32)(unsafe.Add(a, uint32(b)+148))
	hp = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if hp == -1 {
		goto cD
	}
	tY = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = tY
	tZ = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = tZ
	t0 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t0
	ob = *(*int32)(unsafe.Add(a, uint32(b)+156))
	oc = *(*int32)(unsafe.Add(a, uint32(b)+152))
	aO = hp
	aP = eH
	aQ = ob
	bs = b1
	aR = oc
	ep = b2
	goto o
cj:
	n7 = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[20])))
	if n8 <= 0 {
		goto ct
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(x)+68))
	hm = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < hm {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = hm + 1
cE:
	eF = hf
	eG = hg
	b1 = aX
	b2 = 1
	da = n9
	db = aX
	goto ac
cf:
	Fn297(m, b+144, Z)
	a = m.M
	nH = int64(uint64(er) >> 32)
	hj = base.I32_wrap_i64(er)
	n2 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	switch n2 {
	case 0:
		goto cF
	default:
	case 2:
		goto cG
	}
	tS = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = tS
	tT = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = tT
	tU = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = tU
	tV = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = tV
	eE = m.G1
	n3 = m.G0
	z = n3 - 32
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(z))) = eE + 206343
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = eE + 525636
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = b + 72
	hk = m.G2
	nI = 32
	hl = 8
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = base.I64_extend_i32_u(hk+28)<<(uint(nI)%64) | base.I64_extend_i32_u(z+hl)
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = base.I64_extend_i32_u(hk+hl)<<(uint(nI)%64) | base.I64_extend_i32_u(z)
	n4 = m.G1
	Fn217(m, n4+3518, z+16, eE+526580)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cG:
	n6 = *(*int32)(unsafe.Add(a, uint32(x)+68))
	eF = base.I32_wrap_i64(nH)
	eG = hj
	b1 = eC
	b2 = 2
	da = n6
	db = b0
	goto ac
cF:
	n5 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	hz = hj
	r = eC
	nJ = nH
	ab = n5
	N = 2
	goto ab
cC:
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = L
	tW = *(*int64)(unsafe.Add(a, uint32(bv)))
	*(*int64)(unsafe.Add(a, uint32(aa))) = tW
	tX = *(*int64)(unsafe.Add(a, uint32(bv)+8))
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = tX
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = aa + 31
	Fn2376(m, b3, da+12, aa)
	a = m.M
	goto s
cB:
	Fn2374(m, b3, bv)
	a = m.M
	goto s
cA:
	Fn2375(m, b3, da+12, bv, L)
	a = m.M
	goto s
cz:
	Fn2374(m, b3, bv)
	a = m.M
	goto s
cx:
	ho = hn + -3
	goto cy
cD:
	if eH == 0 {
		goto cH
	}
	eI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	od = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if eI != od {
		goto ad
	}
	dc = 4
	dd = b + dc
	oe = m.G0
	aY = oe - 16
	m.G0 = aY
	hq = *(*int32)(unsafe.Add(a, uint32(dd)))
	of = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	hr = hq << 1
	if uint32(dc) < uint32(hr) {
		goto cI
	}
	eJ = dc
cJ:
	hs = 4
	Fn3040(m, aY+dc, hq, of, eJ, hs, hs)
	a = m.M
	og = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if og != 1 {
		goto cK
	}
	oh = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	oi = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	Fn257(m, oh, oi)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	eK = *(*int32)(unsafe.Add(a, uint32(nV)))
	ht = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < ht {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(eK))) = ht + 1
cL:
	bw = m.Env.Malloc(m, int32(48))
	a = m.M
	if bw == 0 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = eF
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = eG
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(bw))) = b2
	b4 = m.G1
	t1 = *(*int64)(unsafe.Add(a, uint32(b4)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(bZ))) = t1
	t2 = *(*int64)(unsafe.Add(a, uint32(b4)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(bZ)+8)) = t2
	t3 = *(*int64)(unsafe.Add(a, uint32(b4)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(bZ)+16)) = t3
	t4 = *(*int64)(unsafe.Add(a, uint32(b4)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(bZ)+24)) = t4
	t5 = *(*int64)(unsafe.Add(a, uint32(b4)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(bZ)+32)) = t5
	ol = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if w != ol {
		eN = bu
		goto ae
	}
	hu = 16
	de = b + hu
	om = m.G0
	aZ = om - hu
	m.G0 = aZ
	eL = 4
	hv = *(*int32)(unsafe.Add(a, uint32(de)))
	on = *(*int32)(unsafe.Add(a, uint32(de)+4))
	hw = hv << 1
	if uint32(eL) < uint32(hw) {
		goto cM
	}
	eM = eL
cN:
	Fn259(m, aZ+eL, hv, on, eM, 8, 72)
	a = m.M
	oo = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if oo != 1 {
		goto cO
	}
	op = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	oq = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	Fn257(m, op, oq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	ok = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(ok+eI<<2))) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eI + 1
	ac = w
	g = b1
	ad = bu
	dn = b2
	ae = db
	goto r
cI:
	eJ = hr
	goto cJ
cK:
	oj = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	*(*int32)(unsafe.Add(a, uint32(dd))) = eJ
	*(*int32)(unsafe.Add(a, uint32(dd)+4)) = oj
	m.G0 = aY + 16
	goto ad
ae:
	q = eN + w*72
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = eK
	*(*int32)(unsafe.Add(a, uint32(q))) = -1
	t6 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = t6
	t7 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	t8 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	t9 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	ua = *(*int64)(unsafe.Add(a, uint32(b)+160))
	ub = *(*int64)(unsafe.Add(a, uint32(b)+152))
	hx = 1
	*(*int32)(unsafe.Add(a, uint32(q)+64)) = hx
	*(*int32)(unsafe.Add(a, uint32(q)+60)) = bw
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = 3
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = ub
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = ua
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = t9
	*(*int64)(unsafe.Add(a, uint32(q)+40)) = t8
	*(*int64)(unsafe.Add(a, uint32(q)+48)) = t7
	hy = w + hx
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hy
	a3 = hy
	bx = b1
	by = eN
	bz = db
	goto d
cP:
	os = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eN = os
	goto ae
cM:
	eM = hw
	goto cN
cO:
	or = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	*(*int32)(unsafe.Add(a, uint32(de))) = eM
	*(*int32)(unsafe.Add(a, uint32(de)+4)) = or
	m.G0 = aZ + 16
	goto cP
af:
	dl = *(*int32)(unsafe.Add(a, uint32(L)+24))
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = hC
	if dl == 0 {
		goto D
	}
	hX = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < hX {
		goto D
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = hY
	if hY != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
D:
	hZ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hZ {
		ac = dj
		g = r
		ad = dk
		dn = N
		ae = b0
		goto r
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = h0
	if h0 != 0 {
		ac = dj
		g = r
		ad = dk
		dn = N
		ae = b0
		goto r
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	ac = dj
	g = r
	ad = dk
	dn = N
	ae = b0
	goto r
cw:
	oF = *(*int32)(unsafe.Add(a, uint32(b)+36))
	hG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	oG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(b5) <= uint32(oG-w) {
		goto cQ
	}
	hH = 16
	di = b + hH
	oH = m.G0
	a1 = oH - hH
	m.G0 = a1
	eR = b5 + w
	if uint32(b5) <= uint32(eR) {
		goto cR
	}
	hI = 0
	Fn257(m, hI, hI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	ow = *(*int32)(unsafe.Add(a, uint32(b)+36))
	eP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ox = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if eP != ox {
		goto ag
	}
	dg = 4
	dh = b + dg
	oy = m.G0
	a0 = oy - 16
	m.G0 = a0
	hD = *(*int32)(unsafe.Add(a, uint32(dh)))
	oz = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	hE = hD << 1
	if uint32(dg) < uint32(hE) {
		goto cS
	}
	eQ = dg
cT:
	hF = 4
	Fn3040(m, a0+dg, hD, oz, eQ, hF, hF)
	a = m.M
	oA = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if oA != 1 {
		goto cU
	}
	oB = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	oC = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	Fn257(m, oB, oC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	oE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(oE+eP<<2))) = ow
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eP + 1
	dj = w
	dk = bu
	goto af
cS:
	eQ = hE
	goto cT
cU:
	oD = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	*(*int32)(unsafe.Add(a, uint32(dh))) = eQ
	*(*int32)(unsafe.Add(a, uint32(dh)+4)) = oD
	m.G0 = a0 + 16
	goto ag
ah:
	if oF == 0 {
		goto cV
	}
	m.Env.Free(m, hG)
	a = m.M
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e3
	dj = e3
	dk = hW
	goto af
ai:
	hL = 72
	nK = nJ<<32 | base.I64_extend_i32_u(hz)
	eX = eW + eV*hL
	eY = hG
	hM = eV
	hN = b5 * hL
cW:
	base.MemoryCopy(m, b+144, eY, int32(72))
	if hd == 0 {
		goto aj
	}
	oP = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[20])))
	if oQ <= 0 {
		goto cr
	}
	hO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hO {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = hO + 1
aj:
	hP = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if hP == -1 {
		goto cX
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if eZ != hP {
		goto ak
	}
	oR = m.G0
	a2 = oR - 16
	m.G0 = a2
	e0 = 4
	hQ = *(*int32)(unsafe.Add(a, uint32(c9)))
	oS = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	hR = hQ << 1
	if uint32(e0) < uint32(hR) {
		goto cY
	}
	e1 = e0
cZ:
	Fn259(m, a2+e0, hQ, oS, e1, 8, 16)
	a = m.M
	oT = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if oT != 1 {
		goto c0
	}
	oU = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	oV = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	Fn257(m, oU, oV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cQ:
	if b5 == 0 {
		e3 = w
		hW = bu
		goto ah
	}
	eV = w
	eW = bu
	goto ai
c1:
	oN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	oO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	eV = oO
	eW = oN
	goto ai
cR:
	eS = 4
	hJ = *(*int32)(unsafe.Add(a, uint32(di)))
	oI = *(*int32)(unsafe.Add(a, uint32(di)+4))
	hK = hJ << 1
	if uint32(eR) < uint32(hK) {
		goto c2
	}
	eT = eR
c3:
	if uint32(eT) < uint32(eS) {
		goto c4
	}
	eU = eT
c5:
	Fn259(m, a1+eS, hJ, oI, eU, 8, 72)
	a = m.M
	oJ = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if oJ != 1 {
		goto c6
	}
	oK = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	oL = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	Fn257(m, oK, oL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c2:
	eT = hK
	goto c3
c4:
	eU = eS
	goto c5
c6:
	oM = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	*(*int32)(unsafe.Add(a, uint32(di))) = eU
	*(*int32)(unsafe.Add(a, uint32(di)+4)) = oM
	m.G0 = a1 + 16
	goto c1
c7:
	e3 = hU
	hW = eW
	goto ah
al:
	b7 = 72
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = hS
	hT = b + b7
	base.MemoryCopy(m, hT, b+144, b7)
	base.MemoryCopy(m, eX, hT, b7)
	hU = hM + 1
	hV = hN + -72
	if hV != 0 {
		eX = eX + b7
		eY = eY + b7
		hM = hU
		hN = hV
		goto cW
	}
	goto c7
cX:
	b6 = m.Env.Malloc(m, int32(48))
	a = m.M
	if b6 == 0 {
		goto cq
	}
	*(*int64)(unsafe.Add(a, uint32(b6)+8)) = nK
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b6))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 3
	hS = 1
	goto al
ak:
	oX = *(*int32)(unsafe.Add(a, uint32(b)+204))
	e2 = oX + eZ<<4
	*(*int64)(unsafe.Add(a, uint32(e2)+8)) = nK
	*(*int32)(unsafe.Add(a, uint32(e2)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(e2))) = N
	hS = eZ + 1
	goto al
cY:
	e1 = hR
	goto cZ
c0:
	oW = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	*(*int32)(unsafe.Add(a, uint32(c9))) = e1
	*(*int32)(unsafe.Add(a, uint32(c9)+4)) = oW
	m.G0 = a2 + 16
	goto ak
cp:
	h5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h5 {
		a3 = ac
		bx = g
		by = ad
		bz = ae
		goto d
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = h6
	if h6 != 0 {
		a3 = ac
		bx = g
		by = ad
		bz = ae
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	a3 = ac
	bx = g
	by = ad
	bz = ae
	goto d
c8:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c9:
	Fn194(m, 1, 10)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cn:
	if do == 0 {
		goto da
	}
	id = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ie = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ig = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ih = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ih == 0 {
		goto db
	}
	e8 = ig
	ii = ih
dc:
	pd = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(e8)))
	pe = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[20])))
	if 0 < pe {
		goto dd
	}
	Fn224(m, dq)
	a = m.M
E:
	il = ii + -1
	if il != 0 {
		e8 = e8 + 4
		ii = il
		goto dc
	}
db:
	e9 = 0
	pf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if pf == e9 {
		b8 = e9
		b9 = ie
		ca = do
		cb = id
		goto am
	}
	m.Env.Free(m, ig)
	a = m.M
	b8 = e9
	b9 = ie
	ca = do
	cb = id
am:
	im = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < im {
		p = l0
		aW = b
		cZ = b8
		c0 = b9
		c1 = ca
		c2 = cb
		goto j
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = in
	if in != 0 {
		p = l0
		aW = b
		cZ = b8
		c0 = b9
		c1 = ca
		c2 = cb
		goto j
	}
	nA = l0
	nB = b
	nC = b8
	nD = b9
	nE = ca
	nF = cb
	goto Q
cm:
	o7 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o7
	h8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h8
	Fn440(m, b+72)
	a = m.M
	dp = m.Env.Malloc(m, int32(10))
	a = m.M
	if dp == h8 {
		goto c9
	}
	h9 = m.G1
	o8 = int32(*(*uint16)(unsafe.Add(a, uint32(h9)+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(dp)+8)) = uint16(o8)
	uf = *(*int64)(unsafe.Add(a, uint32(h9)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(dp))) = uf
	o9 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	pa = *(*int32)(unsafe.Add(a, uint32(l3)))
	pb = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	e7 = *(*int32)(unsafe.Add(a, uint32(pb)))
	pc = *(*int32)(unsafe.Add(a, uint32(c8)+8))
	h = m.Env.Malloc(m, int32(72))
	a = m.M
	if h == 0 {
		goto c8
	}
	ia = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < ia {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(e7))) = ia + 1
de:
	ib = -1
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = ib
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = pc
	*(*int64)(unsafe.Add(a, uint32(h)+36)) = 10
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = dp
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = 10
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = o9
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = pa
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = -2147483622
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e7
	*(*int32)(unsafe.Add(a, uint32(h))) = ib
	ic = 1
	aS = 0
	aT = ic
	aU = ic
	aV = h
	goto b
da:
	pg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ph = *(*int32)(unsafe.Add(a, uint32(b)+8))
	pi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn1268(m, b+16)
	a = m.M
	b8 = -1
	b9 = pi
	ca = pg
	cb = ph
	goto am
dd:
	ij = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < ij {
		goto E
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = ik
	if ik != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
	goto E
df:
	if uint32(ag) < uint32(c5) {
		jC = ag
		goto X
	}
	if R != 0 {
		goto dg
	}
	qp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	qq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	qr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jJ = qr
	jK = qq
	jL = qp
	goto W
e:
	jr = C + 72
	if jr != it+fb*72 {
		B = R
		fe = bH
		C = jr
		es = es + 1
		ds = bI
		a4 = ag
		ff = bJ
		goto b0
	}
	goto df
an:
	if jo != 1 {
		R = bD
		bH = D
		bI = bE
		ag = bF
		bJ = bG
		goto e
	}
	qn = m.G1
	qo = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[20])))
	if 0 < qo {
		goto dh
	}
	Fn224(m, D)
	a = m.M
	R = bD
	bH = D
	bI = bE
	ag = bF
	bJ = bG
	goto e
di:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dj:
	ql = m.G1
	qm = m.G1
	Fn217(m, qm+206209, 145, ql+518612)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dk:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dl:
	qj = m.G1
	qk = m.G1
	Fn217(m, qk+206209, 145, qj+518612)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dm:
	qh = m.G1
	qi = m.G1
	Fn217(m, qi+206209, 145, qh+518612)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dn:
	uA = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = uA
	uB = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = uB
	uC = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = uC
	fH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fI = *(*int32)(unsafe.Add(a, uint32(b)+40))
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dD = *(*int32)(unsafe.Add(a, uint32(O)+24))
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = iG
	if dD == 0 {
		goto F
	}
	jk = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < jk {
		goto F
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = jl
	if jl != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
F:
	jm = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < jm {
		ah = dt
		ai = fJ
		aj = fI
		ak = fH
		bb = P
		dF = a5
		goto p
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = jn
	if jn != 0 {
		ah = dt
		ai = fJ
		aj = fI
		ak = fH
		bb = P
		dF = a5
		goto p
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	ah = dt
	ai = fJ
	aj = fI
	ak = fH
	bb = P
	dF = a5
	goto p
ao:
	dC = *(*int32)(unsafe.Add(a, uint32(O)+24))
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = iG
	if dC == 0 {
		goto G
	}
	jg = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < jg {
		goto G
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = jh
	if jh != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
G:
	ji = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ji {
		goto ap
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = jj
	if jj != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ap:
	bD = je
	D = P
	bE = jf
	bF = a4 + 1
	jo = a5
	bG = ff
	goto an
do:
	pY = *(*int32)(unsafe.Add(a, uint32(b)+36))
	iW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ch = *(*int32)(unsafe.Add(a, uint32(b)+44))
	pZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(ch) <= uint32(pZ-B) {
		goto dp
	}
	iX = 16
	dB = b + iX
	p0 = m.G0
	a9 = p0 - iX
	m.G0 = a9
	fu = ch + B
	if uint32(ch) <= uint32(fu) {
		goto dq
	}
	iY = 0
	Fn257(m, iY, iY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dr:
	pP = *(*int32)(unsafe.Add(a, uint32(b)+36))
	fs = *(*int32)(unsafe.Add(a, uint32(b)+12))
	pQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if fs != pQ {
		goto aq
	}
	dz = 4
	dA = b + dz
	pR = m.G0
	a8 = pR - 16
	m.G0 = a8
	iT = *(*int32)(unsafe.Add(a, uint32(dA)))
	pS = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	iU = iT << 1
	if uint32(dz) < uint32(iU) {
		goto ds
	}
	ft = dz
dt:
	iV = 4
	Fn3040(m, a8+dz, iT, pS, ft, iV, iV)
	a = m.M
	pT = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if pT != 1 {
		goto du
	}
	pU = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	pV = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	Fn257(m, pU, pV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dv:
	pt = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[20])))
	if pu <= 0 {
		goto dl
	}
	pv = *(*int32)(unsafe.Add(a, uint32(C)+68))
	if 1073741823 < fh {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = fh + 1
dw:
	fj = iA
	fk = iz
	cd = bA
	ce = 1
	du = pv
	dv = bA
	goto b2
Z:
	Q = *(*int32)(unsafe.Add(a, uint32(K+16+a4<<2)))
	iD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < iD {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = iD + 1
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q
	fi = *(*int32)(unsafe.Add(a, uint32(C)+56))
	iE = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < iE {
		iF = fi
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(fi))) = iE + 1
	pr = *(*int32)(unsafe.Add(a, uint32(C)+56))
	iF = pr
dy:
	iG = *(*int32)(unsafe.Add(a, uint32(O)+24))
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = iF
	ps = *(*int32)(unsafe.Add(a, uint32(C)+68))
	Fn1891(m, b+32, ps+8, b+28, O)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(b)+32))
	switch dt + 1 {
	case 0:
		goto dr
	case 1:
		goto do
	default:
		goto dn
	}
b1:
	pp = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[20])))
	if pq <= 0 {
		goto dm
	}
	bA = *(*int32)(unsafe.Add(a, uint32(C)+56))
	fg = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fg {
		fh = fg
		goto dz
	}
	iy = fg + 1
	*(*int32)(unsafe.Add(a, uint32(bA))) = iy
	fh = iy
dz:
	iz = *(*int32)(unsafe.Add(a, uint32(C)+60))
	iA = *(*int32)(unsafe.Add(a, uint32(C)+64))
	if uint32(c5) <= uint32(a4) {
		goto dv
	}
	iB = iA
	iC = iz
	P = bA
	a5 = 1
	goto Z
b8:
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = O
	uk = *(*int64)(unsafe.Add(a, uint32(bB)))
	*(*int64)(unsafe.Add(a, uint32(af))) = uk
	ul = *(*int64)(unsafe.Add(a, uint32(bB)+8))
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = ul
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = af + 31
	Fn2376(m, cf, du+12, af)
	a = m.M
	goto q
b7:
	Fn2374(m, cf, bB)
	a = m.M
	goto q
b6:
	Fn2375(m, cf, du+12, bB, O)
	a = m.M
	goto q
b5:
	Fn2374(m, cf, bB)
	a = m.M
	goto q
b3:
	iI = iH + -3
	goto b4
b9:
	if fl == 0 {
		goto dA
	}
	fm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	pz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if fm != pz {
		goto ar
	}
	dw = 4
	dx = b + dw
	pA = m.G0
	a6 = pA - 16
	m.G0 = a6
	iK = *(*int32)(unsafe.Add(a, uint32(dx)))
	pB = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	iL = iK << 1
	if uint32(dw) < uint32(iL) {
		goto dB
	}
	fn = dw
dC:
	iM = 4
	Fn3040(m, a6+dw, iK, pB, fn, iM, iM)
	a = m.M
	pC = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	if pC != 1 {
		goto dD
	}
	pD = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	pE = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	Fn257(m, pD, pE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dA:
	fo = *(*int32)(unsafe.Add(a, uint32(pm)))
	iN = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < iN {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(fo))) = iN + 1
dE:
	bC = m.Env.Malloc(m, int32(48))
	a = m.M
	if bC == 0 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = fj
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = fk
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = cd
	*(*int32)(unsafe.Add(a, uint32(bC))) = ce
	cg = m.G1
	up = *(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(cc))) = up
	uq = *(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(cc)+8)) = uq
	ur = *(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(cc)+16)) = ur
	us = *(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(cc)+24)) = us
	ut = *(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(cc)+32)) = ut
	pH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if B != pH {
		fr = ds
		goto as
	}
	iO = 16
	dy = b + iO
	pI = m.G0
	a7 = pI - iO
	m.G0 = a7
	fp = 4
	iP = *(*int32)(unsafe.Add(a, uint32(dy)))
	pJ = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	iQ = iP << 1
	if uint32(fp) < uint32(iQ) {
		goto dF
	}
	fq = fp
dG:
	Fn259(m, a7+fp, iP, pJ, fq, 8, 72)
	a = m.M
	pK = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if pK != 1 {
		goto dH
	}
	pL = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	pM = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	Fn257(m, pL, pM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	pG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(pG+fm<<2))) = fl
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fm + 1
	bD = B
	D = cd
	bE = ds
	bF = a4
	jo = ce
	bG = dv
	goto an
dB:
	fn = iL
	goto dC
dD:
	pF = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	*(*int32)(unsafe.Add(a, uint32(dx))) = fn
	*(*int32)(unsafe.Add(a, uint32(dx)+4)) = pF
	m.G0 = a6 + 16
	goto ar
as:
	s = fr + B*72
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = fo
	*(*int32)(unsafe.Add(a, uint32(s))) = -1
	uu = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = uu
	uv = *(*int64)(unsafe.Add(a, uint32(b)+184))
	uw = *(*int64)(unsafe.Add(a, uint32(b)+176))
	ux = *(*int64)(unsafe.Add(a, uint32(b)+168))
	uy = *(*int64)(unsafe.Add(a, uint32(b)+160))
	uz = *(*int64)(unsafe.Add(a, uint32(b)+152))
	iR = 1
	*(*int32)(unsafe.Add(a, uint32(s)+64)) = iR
	*(*int32)(unsafe.Add(a, uint32(s)+60)) = bC
	*(*int32)(unsafe.Add(a, uint32(s)+56)) = 3
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = uz
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = uy
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = ux
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = uw
	*(*int64)(unsafe.Add(a, uint32(s)+48)) = uv
	iS = B + iR
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = iS
	R = iS
	bH = cd
	bI = fr
	ag = a4
	bJ = dv
	goto e
dI:
	pO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fr = pO
	goto as
dF:
	fq = iQ
	goto dG
dH:
	pN = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	*(*int32)(unsafe.Add(a, uint32(dy))) = fq
	*(*int32)(unsafe.Add(a, uint32(dy)+4)) = pN
	m.G0 = a7 + 16
	goto dI
aq:
	pX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(pX+fs<<2))) = pP
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fs + 1
	je = B
	jf = ds
	goto ao
ds:
	ft = iU
	goto dt
du:
	pW = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	*(*int32)(unsafe.Add(a, uint32(dA))) = ft
	*(*int32)(unsafe.Add(a, uint32(dA)+4)) = pW
	m.G0 = a8 + 16
	goto aq
at:
	if pY == 0 {
		goto dJ
	}
	m.Env.Free(m, iW)
	a = m.M
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fG
	je = fG
	jf = jd
	goto ao
au:
	i2 = 72
	nM = base.I64_extend_i32_u(iB)<<32 | base.I64_extend_i32_u(iC)
	fA = fz + fy*i2
	fB = iW
	i3 = fy
	i4 = ch * i2
dK:
	base.MemoryCopy(m, b+144, fB, int32(72))
	if iu == 0 {
		goto av
	}
	p8 = m.G1
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[20])))
	if p9 <= 0 {
		goto dj
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < i5 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = i5 + 1
av:
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if i6 == -1 {
		goto dL
	}
	fC = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if fC != i6 {
		goto aw
	}
	qa = m.G0
	ba = qa - 16
	m.G0 = ba
	fD = 4
	i7 = *(*int32)(unsafe.Add(a, uint32(dr)))
	qb = *(*int32)(unsafe.Add(a, uint32(dr)+4))
	i8 = i7 << 1
	if uint32(fD) < uint32(i8) {
		goto dM
	}
	fE = fD
dN:
	Fn259(m, ba+fD, i7, qb, fE, 8, 16)
	a = m.M
	qc = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	if qc != 1 {
		goto dO
	}
	qd = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	qe = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	Fn257(m, qd, qe)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dp:
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ch == 0 {
		fG = B
		jd = i1
		goto at
	}
	fy = B
	fz = i1
	goto au
dP:
	p6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	p7 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	fy = p7
	fz = p6
	goto au
dq:
	fv = 4
	iZ = *(*int32)(unsafe.Add(a, uint32(dB)))
	p1 = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	i0 = iZ << 1
	if uint32(fu) < uint32(i0) {
		goto dQ
	}
	fw = fu
dR:
	if uint32(fw) < uint32(fv) {
		goto dS
	}
	fx = fw
dT:
	Fn259(m, a9+fv, iZ, p1, fx, 8, 72)
	a = m.M
	p2 = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if p2 != 1 {
		goto dU
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	p4 = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	Fn257(m, p3, p4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dQ:
	fw = i0
	goto dR
dS:
	fx = fv
	goto dT
dU:
	p5 = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	*(*int32)(unsafe.Add(a, uint32(dB))) = fx
	*(*int32)(unsafe.Add(a, uint32(dB)+4)) = p5
	m.G0 = a9 + 16
	goto dP
dV:
	fG = jb
	jd = fz
	goto at
ax:
	cj = 72
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = i9
	ja = b + cj
	base.MemoryCopy(m, ja, b+144, cj)
	base.MemoryCopy(m, fA, ja, cj)
	jb = i3 + 1
	jc = i4 + -72
	if jc != 0 {
		fA = fA + cj
		fB = fB + cj
		i3 = jb
		i4 = jc
		goto dK
	}
	goto dV
dL:
	ci = m.Env.Malloc(m, int32(48))
	a = m.M
	if ci == 0 {
		goto di
	}
	*(*int64)(unsafe.Add(a, uint32(ci)+8)) = nM
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(ci))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 3
	i9 = 1
	goto ax
aw:
	qg = *(*int32)(unsafe.Add(a, uint32(b)+204))
	fF = qg + fC<<4
	*(*int64)(unsafe.Add(a, uint32(fF)+8)) = nM
	*(*int32)(unsafe.Add(a, uint32(fF)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(fF))) = a5
	i9 = fC + 1
	goto ax
dM:
	fE = i8
	goto dN
dO:
	qf = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	*(*int32)(unsafe.Add(a, uint32(dr))) = fE
	*(*int32)(unsafe.Add(a, uint32(dr)+4)) = qf
	m.G0 = ba + 16
	goto aw
dh:
	jp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < jp {
		R = bD
		bH = D
		bI = bE
		ag = bF
		bJ = bG
		goto e
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = jq
	if jq != 0 {
		R = bD
		bH = D
		bI = bE
		ag = bF
		bJ = bG
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	R = bD
	bH = D
	bI = bE
	ag = bF
	bJ = bG
	goto e
dg:
	js = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jt = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ju = *(*int32)(unsafe.Add(a, uint32(b)+8))
	jv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if jv == 0 {
		goto dW
	}
	fK = ju
	jw = jv
dX:
	qs = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(fK)))
	qt = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[20])))
	if 0 < qt {
		goto dY
	}
	Fn224(m, dE)
	a = m.M
H:
	jz = jw + -1
	if jz != 0 {
		fK = fK + 4
		jw = jz
		goto dX
	}
dW:
	fL = 0
	qu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if qu == fL {
		ck = fL
		cl = jt
		cm = js
		cn = R
		goto B
	}
	m.Env.Free(m, ju)
	a = m.M
	ck = fL
	cl = jt
	cm = js
	cn = R
	goto B
dY:
	jx = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < jx {
		goto H
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = jy
	if jy != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
	goto H
bY:
	jA = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < jA {
		al = ah
		am = ai
		an = aj
		ao = ak
		goto c
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = jB
	if jB != 0 {
		al = ah
		am = ai
		an = aj
		ao = ak
		goto c
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	al = ah
	am = ai
	an = aj
	ao = ak
	goto c
bR:
	jR = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < jR {
		goto A
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = jS
	if jS != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
	goto A
dZ:
	k7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(Y) < uint32(k7) {
		goto d0
	}
	k8 = k7
d1:
	if uint32(ar) < uint32(k8) {
		ll = ar
		goto U
	}
	if V != 0 {
		goto d2
	}
	rK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	rL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	rM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ls = rM
	lt = rL
	lu = rK
	goto T
f:
	k6 = F + 72
	if k6 != j4+fP*72 {
		E = V
		fS = bR
		F = k6
		dJ = bS
		et = et + 1
		fT = bT
		bc = ar
		goto a4
	}
	goto dZ
ay:
	if k3 != 1 {
		V = bN
		bR = G
		bS = bO
		bT = bP
		ar = bQ
		goto f
	}
	rI = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[20])))
	if 0 < rJ {
		goto d3
	}
	Fn224(m, G)
	a = m.M
	V = bN
	bR = G
	bS = bO
	bT = bP
	ar = bQ
	goto f
d4:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d5:
	rG = m.G1
	rH = m.G1
	Fn217(m, rH+206209, 145, rG+518612)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d6:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d7:
	rE = m.G1
	rF = m.G1
	Fn217(m, rF+206209, 145, rE+518612)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d8:
	rC = m.G1
	rD = m.G1
	Fn217(m, rD+206209, 145, rC+518612)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d9:
	uX = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = uX
	uY = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = uY
	uZ = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = uZ
	gl = *(*int32)(unsafe.Add(a, uint32(b)+44))
	gm = *(*int32)(unsafe.Add(a, uint32(b)+40))
	gn = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dU = *(*int32)(unsafe.Add(a, uint32(S)+24))
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = kl
	if dU == 0 {
		goto I
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < kZ {
		goto I
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = k0
	if k0 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
I:
	k1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < k1 {
		as = gn
		at = gm
		au = gl
		bj = T
		av = dK
		dW = bd
		goto w
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = k2
	if k2 != 0 {
		as = gn
		at = gm
		au = gl
		bj = T
		av = dK
		dW = bd
		goto w
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	as = gn
	at = gm
	au = gl
	bj = T
	av = dK
	dW = bd
	goto w
az:
	dT = *(*int32)(unsafe.Add(a, uint32(S)+24))
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = kl
	if dT == 0 {
		goto J
	}
	kV = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < kV {
		goto J
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = kW
	if kW != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
J:
	kX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < kX {
		goto aA
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = kY
	if kY != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aA:
	bN = kT
	G = T
	bO = kU
	bP = fT
	bQ = bc + 1
	k3 = bd
	goto ay
ea:
	rj = *(*int32)(unsafe.Add(a, uint32(b)+36))
	kB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	rk = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(cx) <= uint32(rk-E) {
		goto eb
	}
	kC = 16
	dS = b + kC
	rl = m.G0
	bh = rl - kC
	m.G0 = bh
	f8 = cx + E
	if uint32(cx) <= uint32(f8) {
		goto ec
	}
	kD = 0
	Fn257(m, kD, kD)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ed:
	ra = *(*int32)(unsafe.Add(a, uint32(b)+36))
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	rb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f6 != rb {
		goto aB
	}
	dQ = 4
	dR = b + dQ
	rc = m.G0
	bg = rc - 16
	m.G0 = bg
	ky = *(*int32)(unsafe.Add(a, uint32(dR)))
	rd = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	kz = ky << 1
	if uint32(dQ) < uint32(kz) {
		goto ee
	}
	f7 = dQ
ef:
	kA = 4
	Fn3040(m, bg+dQ, ky, rd, f7, kA, kA)
	a = m.M
	re = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if re != 1 {
		goto eg
	}
	rf = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	rg = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	Fn257(m, rf, rg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eh:
	qO = m.G1
	qP = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[20])))
	if qP <= 0 {
		goto d7
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(F)+68))
	if 1073741823 < fV {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = fV + 1
ei:
	fX = kd
	fY = kc
	ct = bK
	dL = bK
	cu = 1
	dM = qQ
	goto a8
P:
	qL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	U = *(*int32)(unsafe.Add(a, uint32(qL+bc<<2)))
	ki = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ki {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ki + 1
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = U
	fW = *(*int32)(unsafe.Add(a, uint32(F)+56))
	kj = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < kj {
		kk = fW
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(fW))) = kj + 1
	qM = *(*int32)(unsafe.Add(a, uint32(F)+56))
	kk = qM
ek:
	kl = *(*int32)(unsafe.Add(a, uint32(S)+24))
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = kk
	qN = *(*int32)(unsafe.Add(a, uint32(F)+68))
	Fn1891(m, b+32, qN+8, b+28, S)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(b)+32))
	switch dK + 1 {
	case 0:
		goto ed
	case 1:
		goto ea
	default:
		goto d9
	}
a5:
	qJ = m.G1
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[20])))
	if qK <= 0 {
		goto d8
	}
	bK = *(*int32)(unsafe.Add(a, uint32(F)+56))
	fU = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < fU {
		fV = fU
		goto el
	}
	kb = fU + 1
	*(*int32)(unsafe.Add(a, uint32(bK))) = kb
	fV = kb
el:
	kc = *(*int32)(unsafe.Add(a, uint32(F)+60))
	kd = *(*int32)(unsafe.Add(a, uint32(F)+64))
	ke = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(Y) < uint32(ke) {
		goto em
	}
	kf = ke
en:
	if uint32(kf) <= uint32(bc) {
		goto eh
	}
	kg = kd
	kh = kc
	T = bK
	bd = 1
	goto P
a6:
	ka = Y
	goto a7
em:
	kf = Y
	goto en
be:
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = S
	uH = *(*int64)(unsafe.Add(a, uint32(bL)))
	*(*int64)(unsafe.Add(a, uint32(aq))) = uH
	uI = *(*int64)(unsafe.Add(a, uint32(bL)+8))
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = uI
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = aq + 31
	Fn2376(m, cv, dM+12, aq)
	a = m.M
	goto m
bd:
	Fn2374(m, cv, bL)
	a = m.M
	goto m
bc:
	Fn2375(m, cv, dM+12, bL, S)
	a = m.M
	goto m
bb:
	Fn2374(m, cv, bL)
	a = m.M
	goto m
a9:
	kn = km + -3
	goto ba
bf:
	if fZ == 0 {
		goto eo
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	qU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f0 != qU {
		goto aC
	}
	dN = 4
	dO = b + dN
	qV = m.G0
	be = qV - 16
	m.G0 = be
	kp = *(*int32)(unsafe.Add(a, uint32(dO)))
	qW = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	kq = kp << 1
	if uint32(dN) < uint32(kq) {
		goto ep
	}
	f1 = dN
eq:
	kr = 4
	Fn3040(m, be+dN, kp, qW, f1, kr, kr)
	a = m.M
	qX = *(*int32)(unsafe.Add(a, uint32(be)+4))
	if qX != 1 {
		goto er
	}
	qY = *(*int32)(unsafe.Add(a, uint32(be)+8))
	qZ = *(*int32)(unsafe.Add(a, uint32(be)+12))
	Fn257(m, qY, qZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eo:
	f2 = *(*int32)(unsafe.Add(a, uint32(qG)))
	ks = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < ks {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(f2))) = ks + 1
es:
	bM = m.Env.Malloc(m, int32(48))
	a = m.M
	if bM == 0 {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = fX
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = fY
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = ct
	*(*int32)(unsafe.Add(a, uint32(bM))) = cu
	cw = m.G1
	uM = *(*int64)(unsafe.Add(a, uint32(cw)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(cs))) = uM
	uN = *(*int64)(unsafe.Add(a, uint32(cw)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(cs)+8)) = uN
	uO = *(*int64)(unsafe.Add(a, uint32(cw)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(cs)+16)) = uO
	uP = *(*int64)(unsafe.Add(a, uint32(cw)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(cs)+24)) = uP
	uQ = *(*int64)(unsafe.Add(a, uint32(cw)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(cs)+32)) = uQ
	q2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if E != q2 {
		f5 = dJ
		goto aD
	}
	kt = 16
	dP = b + kt
	q3 = m.G0
	bf = q3 - kt
	m.G0 = bf
	f3 = 4
	ku = *(*int32)(unsafe.Add(a, uint32(dP)))
	q4 = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	kv = ku << 1
	if uint32(f3) < uint32(kv) {
		goto et
	}
	f4 = f3
eu:
	Fn259(m, bf+f3, ku, q4, f4, 8, 72)
	a = m.M
	q5 = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if q5 != 1 {
		goto ev
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	q7 = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	Fn257(m, q6, q7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	q1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(q1+f0<<2))) = fZ
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f0 + 1
	bN = E
	G = ct
	bO = dJ
	bP = dL
	bQ = bc
	k3 = cu
	goto ay
ep:
	f1 = kq
	goto eq
er:
	q0 = *(*int32)(unsafe.Add(a, uint32(be)+8))
	*(*int32)(unsafe.Add(a, uint32(dO))) = f1
	*(*int32)(unsafe.Add(a, uint32(dO)+4)) = q0
	m.G0 = be + 16
	goto aC
aD:
	t = f5 + E*72
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = f2
	*(*int32)(unsafe.Add(a, uint32(t))) = -1
	uR = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = uR
	uS = *(*int64)(unsafe.Add(a, uint32(b)+184))
	uT = *(*int64)(unsafe.Add(a, uint32(b)+176))
	uU = *(*int64)(unsafe.Add(a, uint32(b)+168))
	uV = *(*int64)(unsafe.Add(a, uint32(b)+160))
	uW = *(*int64)(unsafe.Add(a, uint32(b)+152))
	kw = 1
	*(*int32)(unsafe.Add(a, uint32(t)+64)) = kw
	*(*int32)(unsafe.Add(a, uint32(t)+60)) = bM
	*(*int32)(unsafe.Add(a, uint32(t)+56)) = 3
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = uW
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = uV
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = uU
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = uT
	*(*int64)(unsafe.Add(a, uint32(t)+48)) = uS
	kx = E + kw
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = kx
	V = kx
	bR = ct
	bS = f5
	bT = dL
	ar = bc
	goto f
ew:
	q9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f5 = q9
	goto aD
et:
	f4 = kv
	goto eu
ev:
	q8 = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	*(*int32)(unsafe.Add(a, uint32(dP))) = f4
	*(*int32)(unsafe.Add(a, uint32(dP)+4)) = q8
	m.G0 = bf + 16
	goto ew
aB:
	ri = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(ri+f6<<2))) = ra
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f6 + 1
	kT = E
	kU = dJ
	goto az
ee:
	f7 = kz
	goto ef
eg:
	rh = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	*(*int32)(unsafe.Add(a, uint32(dR))) = f7
	*(*int32)(unsafe.Add(a, uint32(dR)+4)) = rh
	m.G0 = bg + 16
	goto aB
aE:
	if rj == 0 {
		goto ex
	}
	m.Env.Free(m, kB)
	a = m.M
ex:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gk
	kT = gk
	kU = kS
	goto az
aF:
	kH = 72
	nN = base.I64_extend_i32_u(kg)<<32 | base.I64_extend_i32_u(kh)
	ge = gd + gc*kH
	gf = kB
	kI = gc
	kJ = cx * kH
ey:
	base.MemoryCopy(m, b+144, gf, int32(72))
	if j5 == 0 {
		goto aG
	}
	rt = m.G1
	ru = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[20])))
	if ru <= 0 {
		goto d5
	}
	kK = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < kK {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = kK + 1
aG:
	kL = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if kL == -1 {
		goto ez
	}
	gg = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if gg != kL {
		goto aH
	}
	rv = m.G0
	bi = rv - 16
	m.G0 = bi
	gh = 4
	kM = *(*int32)(unsafe.Add(a, uint32(dI)))
	rw = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	kN = kM << 1
	if uint32(gh) < uint32(kN) {
		goto eA
	}
	gi = gh
eB:
	Fn259(m, bi+gh, kM, rw, gi, 8, 16)
	a = m.M
	rx = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	if rx != 1 {
		goto eC
	}
	ry = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	rz = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	Fn257(m, ry, rz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eb:
	kG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cx == 0 {
		gk = E
		kS = kG
		goto aE
	}
	gc = E
	gd = kG
	goto aF
eD:
	rr = *(*int32)(unsafe.Add(a, uint32(b)+20))
	rs = *(*int32)(unsafe.Add(a, uint32(b)+24))
	gc = rs
	gd = rr
	goto aF
ec:
	f9 = 4
	kE = *(*int32)(unsafe.Add(a, uint32(dS)))
	rm = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	kF = kE << 1
	if uint32(f8) < uint32(kF) {
		goto eE
	}
	ga = f8
eF:
	if uint32(ga) < uint32(f9) {
		goto eG
	}
	gb = ga
eH:
	Fn259(m, bh+f9, kE, rm, gb, 8, 72)
	a = m.M
	rn = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	if rn != 1 {
		goto eI
	}
	ro = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	rp = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	Fn257(m, ro, rp)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eE:
	ga = kF
	goto eF
eG:
	gb = f9
	goto eH
eI:
	rq = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	*(*int32)(unsafe.Add(a, uint32(dS))) = gb
	*(*int32)(unsafe.Add(a, uint32(dS)+4)) = rq
	m.G0 = bh + 16
	goto eD
eJ:
	gk = kQ
	kS = gd
	goto aE
aI:
	cz = 72
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = kO
	kP = b + cz
	base.MemoryCopy(m, kP, b+144, cz)
	base.MemoryCopy(m, ge, kP, cz)
	kQ = kI + 1
	kR = kJ + -72
	if kR != 0 {
		ge = ge + cz
		gf = gf + cz
		kI = kQ
		kJ = kR
		goto ey
	}
	goto eJ
ez:
	cy = m.Env.Malloc(m, int32(48))
	a = m.M
	if cy == 0 {
		goto d4
	}
	*(*int64)(unsafe.Add(a, uint32(cy)+8)) = nN
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(cy))) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 3
	kO = 1
	goto aI
aH:
	rB = *(*int32)(unsafe.Add(a, uint32(b)+204))
	gj = rB + gg<<4
	*(*int64)(unsafe.Add(a, uint32(gj)+8)) = nN
	*(*int32)(unsafe.Add(a, uint32(gj)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(gj))) = bd
	kO = gg + 1
	goto aI
eA:
	gi = kN
	goto eB
eC:
	rA = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	*(*int32)(unsafe.Add(a, uint32(dI))) = gi
	*(*int32)(unsafe.Add(a, uint32(dI)+4)) = rA
	m.G0 = bi + 16
	goto aH
d3:
	k4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < k4 {
		V = bN
		bR = G
		bS = bO
		bT = bP
		ar = bQ
		goto f
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = k5
	if k5 != 0 {
		V = bN
		bR = G
		bS = bO
		bT = bP
		ar = bQ
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	V = bN
	bR = G
	bS = bO
	bT = bP
	ar = bQ
	goto f
d0:
	k8 = Y
	goto d1
d2:
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	la = *(*int32)(unsafe.Add(a, uint32(b)+16))
	lb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	lc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if lc == 0 {
		goto eK
	}
	gp = lb
	ld = lc
eL:
	rN = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(gp)))
	rO = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[20])))
	if 0 < rO {
		goto eM
	}
	Fn224(m, dV)
	a = m.M
K:
	lg = ld + -1
	if lg != 0 {
		gp = gp + 4
		ld = lg
		goto eL
	}
eK:
	gq = 0
	rP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if rP == gq {
		cA = la
		cB = k9
		cC = V
		cD = gq
		goto z
	}
	m.Env.Free(m, lb)
	a = m.M
	cA = la
	cB = k9
	cC = V
	cD = gq
	goto z
eM:
	le = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < le {
		goto K
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = lf
	if lf != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
	goto K
bg:
	lh = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < lh {
		aw = as
		ax = at
		ay = au
		az = av
		goto i
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = li
	if li != 0 {
		aw = as
		ax = at
		ay = au
		az = av
		goto i
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	aw = as
	ax = at
	ay = au
	az = av
	goto i
bM:
	lk = Y
	goto bN
bj:
	lA = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < lA {
		goto x
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = lB
	if lB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
	goto x
bG:
	Fn193(m, dZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
	v = b
	goto a
bD:
	Fn2400(m, l0+8, l3, lL)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	lQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < lQ {
		v = b
		goto a
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = lR
	if lR != 0 {
		v = b
		goto a
	}
	goto S
bE:
	Fn189(m, b+264)
	a = m.M
	goto bH
bB:
	Fn193(m, d2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
by:
	Fn2400(m, l0+8, l3, lS)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	v = b
	goto a
bz:
	Fn189(m, b+224)
	a = m.M
	goto bC
l:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = cY
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = cW
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = cV
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = cX
	vU = *(*int64)(unsafe.Add(a, uint32(aN)+72))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = vU
	vV = *(*int64)(unsafe.Add(a, uint32(aN)+80))
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = vV
	vW = *(*int64)(unsafe.Add(a, uint32(aN)+88))
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = vW
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
	v = aN
	goto a
aJ:
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	o = nk
	aN = nl
	cV = nm
	cW = nn
	cX = no
	cY = np
	goto l
g:
	Fn1268(m, b+16)
	a = m.M
	nc = *(*int32)(unsafe.Add(a, uint32(b)+8))
	nd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if nd == 0 {
		goto eN
	}
	g5 = nc
	ne = nd
eO:
	tG = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(g5)))
	tH = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[20])))
	if 0 < tH {
		goto eP
	}
	Fn224(m, eo)
	a = m.M
L:
	nh = ne + -1
	if nh != 0 {
		g5 = g5 + 4
		ne = nh
		goto eO
	}
eN:
	tI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if tI == 0 {
		goto eQ
	}
	m.Env.Free(m, nc)
	a = m.M
eQ:
	ni = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ni {
		o = l0
		aN = b
		cV = aJ
		cW = aK
		cX = aL
		cY = aM
		goto l
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = nj
	if nj != 0 {
		o = l0
		aN = b
		cV = aJ
		cW = aK
		cX = aL
		cY = aM
		goto l
	}
	nk = l0
	nl = b
	nm = aJ
	nn = aK
	no = aL
	np = aM
	goto aJ
t:
	if lY&1 == 0 {
		aJ = aF
		aK = aG
		aL = aH
		aM = aI
		goto g
	}
	tE = m.G1
	tF = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[20])))
	if 0 < tF {
		goto eR
	}
	Fn224(m, c)
	a = m.M
	aJ = aF
	aK = aG
	aL = aH
	aM = aI
	goto g
eS:
	Fn194(m, 4, lV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
br:
	lV = gu << 2
	lW = m.Env.Malloc(m, lV)
	a = m.M
	if lW == 0 {
		goto eS
	}
	sj = *(*int32)(unsafe.Add(a, uint32(d5)+8))
	gv = sj
	gw = lW
	goto bs
R:
	Fn297(m, b+144, bk)
	a = m.M
	tp = *(*int32)(unsafe.Add(a, uint32(b)+144))
	switch tp {
	case 0:
		goto eT
	default:
	case 2:
		goto eU
	}
	vQ = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = vQ
	vR = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = vR
	vS = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = vS
	vT = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = vT
	g4 = m.G1
	m7 = 32
	tC = m.G0
	J = tC - m7
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(J))) = g4 + 206377
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = g4 + 525636
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = b + m7
	m8 = m.G2
	nQ = 32
	m9 = 8
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = base.I64_extend_i32_u(m8+28)<<(uint(nQ)%64) | base.I64_extend_i32_u(J+m9)
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = base.I64_extend_i32_u(m8+m9)<<(uint(nQ)%64) | base.I64_extend_i32_u(J)
	tD = m.G1
	Fn217(m, tD+3518, J+16, g4+526596)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eV:
	el = br
	goto R
h:
	mR = X + 72
	if mR != lX+gv*72 {
		H = br
		lZ = c
		X = mR
		eu = eu + 1
		bU = bX
		cJ = bY
		goto bt
	}
	goto eV
u:
	if d6 == 0 {
		br = aC
		bX = aD
		bY = aE
		goto h
	}
	tn = m.G1
	to = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[20])))
	if 0 < to {
		goto eW
	}
	Fn224(m, c)
	a = m.M
	br = aC
	bX = aD
	bY = aE
	goto h
eX:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eY:
	tl = m.G1
	tm = m.G1
	Fn217(m, tm+206209, 145, tl+518612)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eZ:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e0:
	tj = m.G1
	tk = m.G1
	Fn217(m, tk+206209, 145, tj+518612)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e1:
	th = m.G1
	ti = m.G1
	Fn217(m, ti+206209, 145, th+518612)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	sl = m.G1
	sm = *(*int32)(unsafe.Add(a, uint32(sl)+uint32(_consts[20])))
	if sm <= 0 {
		goto e1
	}
	gy = *(*int32)(unsafe.Add(a, uint32(X)+56))
	l4 = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < l4 {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(gy))) = l4 + 1
e2:
	sn = *(*int32)(unsafe.Add(a, uint32(X)+60))
	so = *(*int32)(unsafe.Add(a, uint32(X)+64))
	d8 = so
	d9 = sn
	c = gy
	cK = 1
	goto bv
bw:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bn
	gI = *(*int32)(unsafe.Add(a, uint32(X)+56))
	mk = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < mk {
		ml = gI
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(gI))) = mk + 1
	sN = *(*int32)(unsafe.Add(a, uint32(X)+56))
	ml = sN
e3:
	mm = *(*int32)(unsafe.Add(a, uint32(W)+24))
	*(*int32)(unsafe.Add(a, uint32(W)+24)) = ml
	sO = *(*int32)(unsafe.Add(a, uint32(X)+68))
	Fn1891(m, b+32, sO+8, b+28, W)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(b)+32))
	switch ed + 1 {
	case 0:
		goto e4
	case 1:
		goto e5
	default:
	}
	vM = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = vM
	vN = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = vN
	vO = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = vO
	gY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ek = *(*int32)(unsafe.Add(a, uint32(W)+24))
	*(*int32)(unsafe.Add(a, uint32(W)+24)) = mm
	if ek == 0 {
		goto M
	}
	mL = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < mL {
		goto M
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = mM
	if mM != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
M:
	mN = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < mN {
		aF = g0
		aG = gZ
		aH = ed
		aI = gY
		goto t
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = mO
	if mO != 0 {
		aF = g0
		aG = gZ
		aH = ed
		aI = gY
		goto t
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	aF = g0
	aG = gZ
	aH = ed
	aI = gY
	goto t
bx:
	gA = *(*int32)(unsafe.Add(a, uint32(X)+68))
	if d6 == 0 {
		cL = cJ
		goto aK
	}
	ss = m.G1
	st = *(*int32)(unsafe.Add(a, uint32(ss)+uint32(_consts[20])))
	if st <= 0 {
		goto e0
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l7 {
		cL = c
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l7 + 1
	cL = c
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cK
	cM = b + 144
	bV = b + 72
	su = m.G0
	aB = su - 32
	m.G0 = aB
	l8 = *(*int32)(unsafe.Add(a, uint32(gA+8)))
	if 2 < l8 {
		goto e6
	}
	l9 = 44
e7:
	switch l9 {
	default:
	case 2, 12:
		goto e8
	case 52:
		goto e9
	case 58, 59:
		goto fa
	case 61:
		goto fb
	}
	Fn2377(m, cM, bV)
	a = m.M
v:
	m.G0 = aB + 32
	gB = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ma = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ma == -1 {
		goto fc
	}
	vy = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = vy
	vz = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = vz
	vA = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = vA
	sv = *(*int32)(unsafe.Add(a, uint32(b)+156))
	sw = *(*int32)(unsafe.Add(a, uint32(b)+152))
	aF = gB
	aG = sw
	aH = ma
	aI = sv
	goto t
fb:
	*(*int32)(unsafe.Add(a, uint32(aB)+20)) = W
	vw = *(*int64)(unsafe.Add(a, uint32(bV)))
	*(*int64)(unsafe.Add(a, uint32(aB))) = vw
	vx = *(*int64)(unsafe.Add(a, uint32(bV)+8))
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = vx
	*(*int32)(unsafe.Add(a, uint32(aB)+16)) = aB + 31
	Fn2376(m, cM, gA+12, aB)
	a = m.M
	goto v
fa:
	Fn2374(m, cM, bV)
	a = m.M
	goto v
e9:
	Fn2375(m, cM, gA+12, bV, W)
	a = m.M
	goto v
e8:
	Fn2374(m, cM, bV)
	a = m.M
	goto v
e6:
	l9 = l8 + -3
	goto e7
fc:
	if gB == 0 {
		goto fd
	}
	gC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	sx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if gC != sx {
		goto aL
	}
	ea = 4
	eb = b + ea
	sy = m.G0
	bl = sy - 16
	m.G0 = bl
	mb = *(*int32)(unsafe.Add(a, uint32(eb)))
	sz = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	mc = mb << 1
	if uint32(ea) < uint32(mc) {
		goto fe
	}
	gD = ea
ff:
	md = 4
	Fn3040(m, bl+ea, mb, sz, gD, md, md)
	a = m.M
	sA = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	if sA != 1 {
		goto fg
	}
	sB = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	sC = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	Fn257(m, sB, sC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fd:
	gE = *(*int32)(unsafe.Add(a, uint32(sk)))
	me = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < me {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(gE))) = me + 1
fh:
	bW = m.Env.Malloc(m, int32(48))
	a = m.M
	if bW == 0 {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(bW)+12)) = d8
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = d9
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(bW))) = cK
	cN = m.G1
	vB = *(*int64)(unsafe.Add(a, uint32(cN)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(cI))) = vB
	vC = *(*int64)(unsafe.Add(a, uint32(cN)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(cI)+8)) = vC
	vD = *(*int64)(unsafe.Add(a, uint32(cN)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(cI)+16)) = vD
	vE = *(*int64)(unsafe.Add(a, uint32(cN)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(cI)+24)) = vE
	vF = *(*int64)(unsafe.Add(a, uint32(cN)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(cI)+32)) = vF
	sF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if H != sF {
		gH = bU
		goto aM
	}
	mf = 16
	ec = b + mf
	sG = m.G0
	bm = sG - mf
	m.G0 = bm
	gF = 4
	mg = *(*int32)(unsafe.Add(a, uint32(ec)))
	sH = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	mh = mg << 1
	if uint32(gF) < uint32(mh) {
		goto fi
	}
	gG = gF
fj:
	Fn259(m, bm+gF, mg, sH, gG, 8, 72)
	a = m.M
	sI = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	if sI != 1 {
		goto fk
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	sK = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	Fn257(m, sJ, sK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	sE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(sE+gC<<2))) = gB
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gC + 1
	aC = H
	aD = bU
	aE = cL
	goto u
fe:
	gD = mc
	goto ff
fg:
	sD = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	*(*int32)(unsafe.Add(a, uint32(eb))) = gD
	*(*int32)(unsafe.Add(a, uint32(eb)+4)) = sD
	m.G0 = bl + 16
	goto aL
aM:
	u = gH + H*72
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = gE
	*(*int32)(unsafe.Add(a, uint32(u))) = -1
	vG = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = vG
	vH = *(*int64)(unsafe.Add(a, uint32(b)+184))
	vI = *(*int64)(unsafe.Add(a, uint32(b)+176))
	vJ = *(*int64)(unsafe.Add(a, uint32(b)+168))
	vK = *(*int64)(unsafe.Add(a, uint32(b)+160))
	vL = *(*int64)(unsafe.Add(a, uint32(b)+152))
	mi = 1
	*(*int32)(unsafe.Add(a, uint32(u)+64)) = mi
	*(*int32)(unsafe.Add(a, uint32(u)+60)) = bW
	*(*int32)(unsafe.Add(a, uint32(u)+56)) = 3
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = vL
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = vK
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = vJ
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = vI
	*(*int64)(unsafe.Add(a, uint32(u)+48)) = vH
	mj = H + mi
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = mj
	br = mj
	bX = gH
	bY = cL
	goto h
fl:
	sM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gH = sM
	goto aM
fi:
	gG = mh
	goto fj
fk:
	sL = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	*(*int32)(unsafe.Add(a, uint32(ec))) = gG
	*(*int32)(unsafe.Add(a, uint32(ec)+4)) = sL
	m.G0 = bm + 16
	goto fl
aN:
	ej = *(*int32)(unsafe.Add(a, uint32(W)+24))
	*(*int32)(unsafe.Add(a, uint32(W)+24)) = mm
	if ej == 0 {
		goto N
	}
	mH = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < mH {
		goto N
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = mI
	if mI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
N:
	mJ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < mJ {
		aC = eh
		aD = ei
		aE = cJ
		goto u
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = mK
	if mK != 0 {
		aC = eh
		aD = ei
		aE = cJ
		goto u
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	aC = eh
	aD = ei
	aE = cJ
	goto u
e5:
	sY = *(*int32)(unsafe.Add(a, uint32(b)+36))
	mq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	sZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(cO) <= uint32(sZ-H) {
		goto fm
	}
	mr = 16
	eg = b + mr
	s0 = m.G0
	bp = s0 - mr
	m.G0 = bp
	gL = cO + H
	if uint32(cO) <= uint32(gL) {
		goto fn
	}
	ms = 0
	Fn257(m, ms, ms)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e4:
	sP = *(*int32)(unsafe.Add(a, uint32(b)+36))
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	sQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if gJ != sQ {
		goto aO
	}
	ee = 4
	ef = b + ee
	sR = m.G0
	bo = sR - 16
	m.G0 = bo
	mn = *(*int32)(unsafe.Add(a, uint32(ef)))
	sS = *(*int32)(unsafe.Add(a, uint32(ef)+4))
	mo = mn << 1
	if uint32(ee) < uint32(mo) {
		goto fo
	}
	gK = ee
fp:
	mp = 4
	Fn3040(m, bo+ee, mn, sS, gK, mp, mp)
	a = m.M
	sT = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	if sT != 1 {
		goto fq
	}
	sU = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	sV = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	Fn257(m, sU, sV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	sX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(sX+gJ<<2))) = sP
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gJ + 1
	eh = H
	ei = bU
	goto aN
fo:
	gK = mo
	goto fp
fq:
	sW = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	*(*int32)(unsafe.Add(a, uint32(ef))) = gK
	*(*int32)(unsafe.Add(a, uint32(ef)+4)) = sW
	m.G0 = bo + 16
	goto aO
aP:
	if sY == 0 {
		goto fr
	}
	m.Env.Free(m, mq)
	a = m.M
fr:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gX
	eh = gX
	ei = mG
	goto aN
aQ:
	mv = 72
	nP = base.I64_extend_i32_u(d8)<<32 | base.I64_extend_i32_u(d9)
	gR = gQ + gP*mv
	gS = mq
	mw = gP
	mx = cO * mv
fs:
	base.MemoryCopy(m, b+144, gS, int32(72))
	if d6 == 0 {
		goto aR
	}
	s8 = m.G1
	s9 = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[20])))
	if s9 <= 0 {
		goto eY
	}
	my = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < my {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = my + 1
aR:
	mz = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if mz == -1 {
		goto ft
	}
	gT = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if gT != mz {
		goto aS
	}
	ta = m.G0
	bq = ta - 16
	m.G0 = bq
	gU = 4
	mA = *(*int32)(unsafe.Add(a, uint32(d7)))
	tb = *(*int32)(unsafe.Add(a, uint32(d7)+4))
	mB = mA << 1
	if uint32(gU) < uint32(mB) {
		goto fu
	}
	gV = gU
fv:
	Fn259(m, bq+gU, mA, tb, gV, 8, 16)
	a = m.M
	tc = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	if tc != 1 {
		goto fw
	}
	td = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	te = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	Fn257(m, td, te)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fm:
	if cO == 0 {
		gX = H
		mG = bU
		goto aP
	}
	gP = H
	gQ = bU
	goto aQ
fx:
	s6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	s7 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	gP = s7
	gQ = s6
	goto aQ
fn:
	gM = 4
	mt = *(*int32)(unsafe.Add(a, uint32(eg)))
	s1 = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	mu = mt << 1
	if uint32(gL) < uint32(mu) {
		goto fy
	}
	gN = gL
fz:
	if uint32(gN) < uint32(gM) {
		goto fA
	}
	gO = gN
fB:
	Fn259(m, bp+gM, mt, s1, gO, 8, 72)
	a = m.M
	s2 = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if s2 != 1 {
		goto fC
	}
	s3 = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	s4 = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	Fn257(m, s3, s4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fy:
	gN = mu
	goto fz
fA:
	gO = gM
	goto fB
fC:
	s5 = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	*(*int32)(unsafe.Add(a, uint32(eg))) = gO
	*(*int32)(unsafe.Add(a, uint32(eg)+4)) = s5
	m.G0 = bp + 16
	goto fx
fD:
	gX = mE
	mG = gQ
	goto aP
aT:
	cQ = 72
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = mC
	mD = b + cQ
	base.MemoryCopy(m, mD, b+144, cQ)
	base.MemoryCopy(m, gR, mD, cQ)
	mE = mw + 1
	mF = mx + -72
	if mF != 0 {
		gR = gR + cQ
		gS = gS + cQ
		mw = mE
		mx = mF
		goto fs
	}
	goto fD
ft:
	cP = m.Env.Malloc(m, int32(48))
	a = m.M
	if cP == 0 {
		goto eX
	}
	*(*int64)(unsafe.Add(a, uint32(cP)+8)) = nP
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(cP))) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 3
	mC = 1
	goto aT
aS:
	tg = *(*int32)(unsafe.Add(a, uint32(b)+204))
	gW = tg + gT<<4
	*(*int64)(unsafe.Add(a, uint32(gW)+8)) = nP
	*(*int32)(unsafe.Add(a, uint32(gW)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(gW))) = cK
	mC = gT + 1
	goto aT
fu:
	gV = mB
	goto fv
fw:
	tf = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	*(*int32)(unsafe.Add(a, uint32(d7))) = gV
	*(*int32)(unsafe.Add(a, uint32(d7)+4)) = tf
	m.G0 = bq + 16
	goto aS
eW:
	mP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < mP {
		br = aC
		bX = aD
		bY = aE
		goto h
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = mQ
	if mQ != 0 {
		br = aC
		bX = aD
		bY = aE
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	br = aC
	bX = aD
	bY = aE
	goto h
fE:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fF:
	Fn194(m, 1, 10)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eU:
	if el == 0 {
		goto fG
	}
	mX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	mY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if m0 == 0 {
		goto fH
	}
	g2 = mZ
	m1 = m0
fI:
	tw = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(g2)))
	tx = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[20])))
	if 0 < tx {
		goto fJ
	}
	Fn224(m, en)
	a = m.M
O:
	m4 = m1 + -1
	if m4 != 0 {
		g2 = g2 + 4
		m1 = m4
		goto fI
	}
fH:
	g3 = 0
	ty = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ty == g3 {
		cR = mY
		cS = mX
		cT = g3
		cU = el
		goto aU
	}
	m.Env.Free(m, mZ)
	a = m.M
	cR = mY
	cS = mX
	cT = g3
	cU = el
aU:
	m5 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < m5 {
		o = l0
		aN = b
		cV = cR
		cW = cS
		cX = cT
		cY = cU
		goto l
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = m6
	if m6 != 0 {
		o = l0
		aN = b
		cV = cR
		cW = cS
		cX = cT
		cY = cU
		goto l
	}
	nk = l0
	nl = b
	nm = cR
	nn = cS
	no = cT
	np = cU
	goto aJ
eT:
	tq = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = tq
	mS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mS
	Fn440(m, b+72)
	a = m.M
	em = m.Env.Malloc(m, int32(10))
	a = m.M
	if em == mS {
		goto fF
	}
	mT = m.G1
	tr = int32(*(*uint16)(unsafe.Add(a, uint32(mT)+uint32(_consts[25]))))
	*(*uint16)(unsafe.Add(a, uint32(em)+8)) = uint16(tr)
	vP = *(*int64)(unsafe.Add(a, uint32(mT)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(em))) = vP
	ts = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	tt = *(*int32)(unsafe.Add(a, uint32(l3)))
	tu = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	g1 = *(*int32)(unsafe.Add(a, uint32(tu)))
	tv = *(*int32)(unsafe.Add(a, uint32(d5)+8))
	n = m.Env.Malloc(m, int32(72))
	a = m.M
	if n == 0 {
		goto fE
	}
	mU = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < mU {
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(g1))) = mU + 1
fK:
	mV = -1
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = mV
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = tv
	*(*int64)(unsafe.Add(a, uint32(n)+36)) = 10
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = em
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = 10
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = ts
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = tt
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = -2147483622
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = g1
	*(*int32)(unsafe.Add(a, uint32(n))) = mV
	mW = 1
	aJ = mW
	aK = n
	aL = 0
	aM = mW
	goto g
fG:
	tz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	tA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	tB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn1268(m, b+16)
	a = m.M
	cR = tB
	cS = tA
	cT = -1
	cU = tz
	goto aU
fJ:
	m2 = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < m2 {
		goto O
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = m3
	if m3 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
	goto O
eR:
	na = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < na {
		aJ = aF
		aK = aG
		aL = aH
		aM = aI
		goto g
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = nb
	if nb != 0 {
		aJ = aF
		aK = aG
		aL = aH
		aM = aI
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aJ = aF
	aK = aG
	aL = aH
	aM = aI
	goto g
eP:
	nf = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < nf {
		goto L
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = ng
	if ng != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
	goto L
bq:
	nq = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < nq {
		aS = aO
		aT = aP
		aU = aQ
		aV = aR
		goto b
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = nr
	if nr != 0 {
		aS = aO
		aT = aP
		aU = aQ
		aV = aR
		goto b
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	aS = aO
	aT = aP
	aU = aQ
	aV = aR
	goto b
bo:
	nv = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < nv {
		goto y
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = nw
	if nw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
	goto y
}
func Fn2125(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var du, hg, u, hh, a0, hi, a1, hj, bz, ch, ci, dv, dw, hk, cj, bA int32
	var dx, dy, dz, dA, hl, bm, dB, hm, ck, hn, ho, hp, dC, hq, a2, hr int32
	var hs, dD, dE, cl, cm, ht, hu, dF, cn, dG, dH, hv, dI, co, dJ, bB int32
	var dK, cp, dL, dM, bC, bD, dN, dO, dP, s, dQ, cq, w, c, D, dR int32
	var W, X, dS, dT, dU, v, dV, y, dW, dX, hw, hx, dY, bn, cr, hy int32
	var cs, bE, hz, hA, hB, hC, hD, a3, hE, hF, hG, dZ, hH, d0, ct, bF int32
	var hI, a4, cu, d1, hJ, d2, cv, d3, hK, hL, hM, hN, hO, d4, hP, hQ int32
	var d5, d6, hR, d7, bh, hS, bG, bH, hT, a5, cw, d8, cx, d9, hU, ea int32
	var cy, cz, hV, hW, hX, hY, hZ, bI, eb, h0, cA, cB, ec, ed, ee, ef int32
	var h1, eg, eh, ei, cC, bJ, bK, cD, ej, h2, a6, ek, el, cE, cF, cG int32
	var h3, h4, h5, em, en, eo, ep, cH, au, bi, eq, er, h6, h7, es, h8 int32
	var h9, et, cI, cJ, ia, ib, ic, eu, ev, ew, id, ex, ie, ig, bL, ey int32
	var av, bo, ez, ih, ii, cK, eA, ij, ik, il, im, eB, eC, eD, eE, cL int32
	var bM, bN, cM, eF, in, eG, eH, io, ip, iq, ir, is, it, bO, iu, iv int32
	var iw, ix, iy, eI, iz, iA, eJ, eK, eL, cN, bP, iB, a7, cO, eM, iC int32
	var eN, cP, eO, iD, iE, iF, iG, iH, iI, iJ, bQ, eP, eQ, eR, B, eS int32
	var eT, iK, cQ, iL, bR, iM, a8, cR, eU, iN, eV, cS, iO, iP, iQ, iR int32
	var eW, iS, F, iT, eX, cT, bj, iU, iV, iW, iX, eY, cU, bS, iY, a9 int32
	var cV, eZ, iZ, e0, cW, e1, i0, i1, i2, i3, i4, e2, i5, i6, e3, e4 int32
	var i7, i8, i9, e5, bp, ja, bT, bU, jb, ba, cX, e6, cY, e7, jc, e8 int32
	var cZ, c0, jd, je, jf, jg, jh, ji, jj, e9, c1, fa, c2, c3, fb, fc int32
	var fd, bV, fe, ff, jk, jl, fg, fh, fi, bW, fj, fk, fl, jm, fm, bX int32
	var bq, jn, c4, jo, bY, jp, bb, c5, fn, jq, fo, c6, jr, js, jt, ju int32
	var jv, fp, E, bZ, fq, fr, aw, t, c7, c8, x, b, z, bk, G, H int32
	var b0, c9, da, db, fs, dc, jw, ft, fu, fv, fw, fx, br, ax, ay, jx int32
	var dd, jy, jz, fy, jA, de, jB, jC, jD, fz, jE, bc, fA, jF, jG, jH int32
	var fB, fC, jI, b1, fD, jJ, jK, fE, jL, jM, jN, jO, jP, bs, jQ, jR int32
	var fF, fG, jS, jT, jU, jV, fH, jW, fI, b2, jX, fJ, fK, C, fL, fM int32
	var jY, df, jZ, b3, j0, bd, dg, fN, j1, fO, dh, j2, j3, j4, j5, di int32
	var j6, fP, j7, j8, fQ, dj, fR, j9, dk, ka, b4, kb, be, dl, fS, kc int32
	var fT, dm, kd, ke, kf, kg, kh, fU, dn, fV, I, J, K, L, N, fW int32
	var do, fX, ki, kj, fY, fZ, kk, f0, b5, f1, f2, dp, f3, kl, f4, km int32
	var kn, ko, kp, f5, f6, kq, kr, ks, kt, ku, f7, kv, b6, kw, bf, A int32
	var bg, bt, bu, bl, b7, f8, f9, dq, ga, kx, gb, gc, gd, dr, ge, ky int32
	var b8, kz, gf, gg, gh, kA, gi, gj, gk, b9, gl, gm, ds, gn, kB, gp int32
	var gq, gr, gs, dt, gt, kC, ca, kD, gu, gv, gw, gx, gy, gz, gA, az int32
	var bv, bw, d, e, f, g, h, i, j, Y, aA, Z, cb, gB, aa, aB int64
	var gC, ab, aC, O, ac, cc, aD, cd, gD, ad, aE, gE, ae, aF, P, aG int64
	var af, aH, ag, aI, Q, aJ, ah, aK, ai, aL, R, aM, kE, kF, kG, kH int64
	var kI, kJ, gF, gG, gH, gI, kK, kL, kM, kN, kO, kP, kQ, kR, kS, kT int64
	var kU, kV, gJ, gK, gL, gM, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5 int64
	var k6, k7, k8, k9, la, lb, lc, ld, le, lf, lg, lh, li, lj, lk, gN int64
	var gO, gP, gQ, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx int64
	var ly, lz, gR, lA, bx, by, k, l, n, o, p, q, r, aj, aN, ak int64
	var ce, gS, al, aO, gT, am, aP, S, an, cf, aQ, cg, gU, ao, aR, gV int64
	var ap, aS, T, aT, aq, aU, ar, aV, U, aW, as, aX, at, aY, V, aZ int64
	var lB, lC, lD, lE, lF, lG, gW, gX, gY, gZ, lH, lI, lJ, lK, lL, g0 int64
	var g1, g2, g3, lM, lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY int64
	var g4, g5, g6, g7, lZ, l4, l5, l6, l7, l8, l9, ma, mb, mc, g8, g9 int64
	var ha, hb, md, me, mf, mg, hc, hd, he, hf, mh, mi, mj, mk int64
	_ = jI
	du = 0
	hg = m.G0
	u = hg - 336
	m.G0 = u
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(du)
	hh = *(*int32)(unsafe.Add(a, uint32(l2)))
	if hh != -2147483641 {
		goto ac
	}
	a0 = m.Env.PyDict_New(m)
	a = m.M
	if a0 != 0 {
		goto ad
	}
	hi = m.G1
	Fn167(m, hi+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = az + 336
	return
z:
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(u)+12)) = 34359738368
	hl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dB = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[32])))
	if dB != 0 {
		ck = dB
		goto ae
	}
	hm = Fn267(m)
	a = m.M
	ck = hm
ae:
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(ck)))
	dC = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[33])))
	if dC != 0 {
		a2 = dC
		goto af
	}
	hq = Fn268(m)
	a = m.M
	a2 = hq
af:
	hr = *(*int32)(unsafe.Add(a, uint32(ho)+12))
	hs = m.T0[hr].(func(*base.Module, int32) int32)(m, hp)
	a = m.M
	dD = 8
	bv = *(*int64)(unsafe.Add(a, uint32(a2+dD)))
	bw = bv ^ base.I64_extend_i32_u(hs)
	d = 56
	e = 65280
	f = 40
	g = 16711680
	h = 24
	i = 4278190080
	j = 8
	Y = -6364136223846793006
	aA = (bw<<(uint(d)%64) | bw&e<<(uint(f)%64) | (bw&g<<(uint(h)%64) | bw&i<<(uint(j)%64)) | (int64(uint64(bv)>>(uint(j)%64))&i | int64(uint64(bv)>>(uint(h)%64))&g | (int64(uint64(bv)>>(uint(f)%64))&e | int64(uint64(bv)>>(uint(d)%64))))) * Y
	Z = 3278503208170049880
	cb = aA<<(uint(d)%64) | aA&e<<(uint(f)%64) | (aA&g<<(uint(h)%64) | aA&i<<(uint(j)%64)) | (int64(uint64(aA)>>(uint(j)%64))&i | int64(uint64(aA)>>(uint(h)%64))&g | (int64(uint64(aA)>>(uint(f)%64))&e | int64(uint64(aA)>>(uint(d)%64)))) ^ bw*Z
	gB = *(*int64)(unsafe.Add(a, uint32(a2)+56))
	aa = cb ^ gB
	aB = (aa<<(uint(d)%64) | aa&e<<(uint(f)%64) | (aa&g<<(uint(h)%64) | aa&i<<(uint(j)%64)) | (int64(uint64(aa)>>(uint(j)%64))&i | int64(uint64(aa)>>(uint(h)%64))&g | (int64(uint64(aa)>>(uint(f)%64))&e | int64(uint64(aa)>>(uint(d)%64))))) * Y
	gC = *(*int64)(unsafe.Add(a, uint32(a2)+32))
	ab = aa*Z ^ (aB<<(uint(d)%64) | aB&e<<(uint(f)%64) | (aB&g<<(uint(h)%64) | aB&i<<(uint(j)%64)) | (int64(uint64(aB)>>(uint(j)%64))&i | int64(uint64(aB)>>(uint(h)%64))&g | (int64(uint64(aB)>>(uint(f)%64))&e | int64(uint64(aB)>>(uint(d)%64))))) ^ gC
	aC = (ab<<(uint(d)%64) | ab&e<<(uint(f)%64) | (ab&g<<(uint(h)%64) | ab&i<<(uint(j)%64)) | (int64(uint64(ab)>>(uint(j)%64))&i | int64(uint64(ab)>>(uint(h)%64))&g | (int64(uint64(ab)>>(uint(f)%64))&e | int64(uint64(ab)>>(uint(d)%64))))) * Y
	O = aC<<(uint(d)%64) | aC&e<<(uint(f)%64) | (aC&g<<(uint(h)%64) | aC&i<<(uint(j)%64)) | (int64(uint64(aC)>>(uint(j)%64))&i | int64(uint64(aC)>>(uint(h)%64))&g | (int64(uint64(aC)>>(uint(f)%64))&e | int64(uint64(aC)>>(uint(d)%64)))) ^ ab*Z
	ac = *(*int64)(unsafe.Add(a, uint32(a2)))
	cc = ac ^ -1
	aD = (O<<(uint(d)%64) | O&e<<(uint(f)%64) | (O&g<<(uint(h)%64) | O&i<<(uint(j)%64)) | (int64(uint64(O)>>(uint(j)%64))&i | int64(uint64(O)>>(uint(h)%64))&g | (int64(uint64(O)>>(uint(f)%64))&e | int64(uint64(O)>>(uint(d)%64))))) * cc
	cd = ac<<(uint(d)%64) | ac&e<<(uint(f)%64) | (ac&g<<(uint(h)%64) | ac&i<<(uint(j)%64)) | (int64(uint64(ac)>>(uint(j)%64))&i | int64(uint64(ac)>>(uint(h)%64))&g | (int64(uint64(ac)>>(uint(f)%64))&e | int64(uint64(ac)>>(uint(d)%64))))
	*(*int64)(unsafe.Add(a, uint32(u)+304)) = base.I64_rotl(aD<<(uint(d)%64)|aD&e<<(uint(f)%64)|(aD&g<<(uint(h)%64)|aD&i<<(uint(j)%64))|(int64(uint64(aD)>>(uint(j)%64))&i|int64(uint64(aD)>>(uint(h)%64))&g|(int64(uint64(aD)>>(uint(f)%64))&e|int64(uint64(aD)>>(uint(d)%64))))^O*cd, O)
	gD = *(*int64)(unsafe.Add(a, uint32(a2)+48))
	ad = cb ^ gD
	aE = (ad<<(uint(d)%64) | ad&e<<(uint(f)%64) | (ad&g<<(uint(h)%64) | ad&i<<(uint(j)%64)) | (int64(uint64(ad)>>(uint(j)%64))&i | int64(uint64(ad)>>(uint(h)%64))&g | (int64(uint64(ad)>>(uint(f)%64))&e | int64(uint64(ad)>>(uint(d)%64))))) * Y
	gE = *(*int64)(unsafe.Add(a, uint32(a2)+40))
	ae = ad*Z ^ (aE<<(uint(d)%64) | aE&e<<(uint(f)%64) | (aE&g<<(uint(h)%64) | aE&i<<(uint(j)%64)) | (int64(uint64(aE)>>(uint(j)%64))&i | int64(uint64(aE)>>(uint(h)%64))&g | (int64(uint64(aE)>>(uint(f)%64))&e | int64(uint64(aE)>>(uint(d)%64))))) ^ gE
	aF = (ae<<(uint(d)%64) | ae&e<<(uint(f)%64) | (ae&g<<(uint(h)%64) | ae&i<<(uint(j)%64)) | (int64(uint64(ae)>>(uint(j)%64))&i | int64(uint64(ae)>>(uint(h)%64))&g | (int64(uint64(ae)>>(uint(f)%64))&e | int64(uint64(ae)>>(uint(d)%64))))) * Y
	P = aF<<(uint(d)%64) | aF&e<<(uint(f)%64) | (aF&g<<(uint(h)%64) | aF&i<<(uint(j)%64)) | (int64(uint64(aF)>>(uint(j)%64))&i | int64(uint64(aF)>>(uint(h)%64))&g | (int64(uint64(aF)>>(uint(f)%64))&e | int64(uint64(aF)>>(uint(d)%64)))) ^ ae*Z
	aG = (P<<(uint(d)%64) | P&e<<(uint(f)%64) | (P&g<<(uint(h)%64) | P&i<<(uint(j)%64)) | (int64(uint64(P)>>(uint(j)%64))&i | int64(uint64(P)>>(uint(h)%64))&g | (int64(uint64(P)>>(uint(f)%64))&e | int64(uint64(P)>>(uint(d)%64))))) * cc
	*(*int64)(unsafe.Add(a, uint32(u)+296)) = base.I64_rotl(aG<<(uint(d)%64)|aG&e<<(uint(f)%64)|(aG&g<<(uint(h)%64)|aG&i<<(uint(j)%64))|(int64(uint64(aG)>>(uint(j)%64))&i|int64(uint64(aG)>>(uint(h)%64))&g|(int64(uint64(aG)>>(uint(f)%64))&e|int64(uint64(aG)>>(uint(d)%64))))^P*cd, P)
	af = cb ^ gE
	aH = (af<<(uint(d)%64) | af&e<<(uint(f)%64) | (af&g<<(uint(h)%64) | af&i<<(uint(j)%64)) | (int64(uint64(af)>>(uint(j)%64))&i | int64(uint64(af)>>(uint(h)%64))&g | (int64(uint64(af)>>(uint(f)%64))&e | int64(uint64(af)>>(uint(d)%64))))) * Y
	ag = gB ^ (af*Z ^ (aH<<(uint(d)%64) | aH&e<<(uint(f)%64) | (aH&g<<(uint(h)%64) | aH&i<<(uint(j)%64)) | (int64(uint64(aH)>>(uint(j)%64))&i | int64(uint64(aH)>>(uint(h)%64))&g | (int64(uint64(aH)>>(uint(f)%64))&e | int64(uint64(aH)>>(uint(d)%64))))))
	aI = (ag<<(uint(d)%64) | ag&e<<(uint(f)%64) | (ag&g<<(uint(h)%64) | ag&i<<(uint(j)%64)) | (int64(uint64(ag)>>(uint(j)%64))&i | int64(uint64(ag)>>(uint(h)%64))&g | (int64(uint64(ag)>>(uint(f)%64))&e | int64(uint64(ag)>>(uint(d)%64))))) * Y
	Q = aI<<(uint(d)%64) | aI&e<<(uint(f)%64) | (aI&g<<(uint(h)%64) | aI&i<<(uint(j)%64)) | (int64(uint64(aI)>>(uint(j)%64))&i | int64(uint64(aI)>>(uint(h)%64))&g | (int64(uint64(aI)>>(uint(f)%64))&e | int64(uint64(aI)>>(uint(d)%64)))) ^ ag*Z
	aJ = (Q<<(uint(d)%64) | Q&e<<(uint(f)%64) | (Q&g<<(uint(h)%64) | Q&i<<(uint(j)%64)) | (int64(uint64(Q)>>(uint(j)%64))&i | int64(uint64(Q)>>(uint(h)%64))&g | (int64(uint64(Q)>>(uint(f)%64))&e | int64(uint64(Q)>>(uint(d)%64))))) * cc
	*(*int64)(unsafe.Add(a, uint32(u)+288)) = base.I64_rotl(aJ<<(uint(d)%64)|aJ&e<<(uint(f)%64)|(aJ&g<<(uint(h)%64)|aJ&i<<(uint(j)%64))|(int64(uint64(aJ)>>(uint(j)%64))&i|int64(uint64(aJ)>>(uint(h)%64))&g|(int64(uint64(aJ)>>(uint(f)%64))&e|int64(uint64(aJ)>>(uint(d)%64))))^Q*cd, Q)
	ah = cb ^ gC
	aK = (ah<<(uint(d)%64) | ah&e<<(uint(f)%64) | (ah&g<<(uint(h)%64) | ah&i<<(uint(j)%64)) | (int64(uint64(ah)>>(uint(j)%64))&i | int64(uint64(ah)>>(uint(h)%64))&g | (int64(uint64(ah)>>(uint(f)%64))&e | int64(uint64(ah)>>(uint(d)%64))))) * Y
	ai = gD ^ (ah*Z ^ (aK<<(uint(d)%64) | aK&e<<(uint(f)%64) | (aK&g<<(uint(h)%64) | aK&i<<(uint(j)%64)) | (int64(uint64(aK)>>(uint(j)%64))&i | int64(uint64(aK)>>(uint(h)%64))&g | (int64(uint64(aK)>>(uint(f)%64))&e | int64(uint64(aK)>>(uint(d)%64))))))
	aL = (ai<<(uint(d)%64) | ai&e<<(uint(f)%64) | (ai&g<<(uint(h)%64) | ai&i<<(uint(j)%64)) | (int64(uint64(ai)>>(uint(j)%64))&i | int64(uint64(ai)>>(uint(h)%64))&g | (int64(uint64(ai)>>(uint(f)%64))&e | int64(uint64(ai)>>(uint(d)%64))))) * Y
	R = aL<<(uint(d)%64) | aL&e<<(uint(f)%64) | (aL&g<<(uint(h)%64) | aL&i<<(uint(j)%64)) | (int64(uint64(aL)>>(uint(j)%64))&i | int64(uint64(aL)>>(uint(h)%64))&g | (int64(uint64(aL)>>(uint(f)%64))&e | int64(uint64(aL)>>(uint(d)%64)))) ^ ai*Z
	aM = (R<<(uint(d)%64) | R&e<<(uint(f)%64) | (R&g<<(uint(h)%64) | R&i<<(uint(j)%64)) | (int64(uint64(R)>>(uint(j)%64))&i | int64(uint64(R)>>(uint(h)%64))&g | (int64(uint64(R)>>(uint(f)%64))&e | int64(uint64(R)>>(uint(d)%64))))) * cc
	*(*int64)(unsafe.Add(a, uint32(u)+280)) = base.I64_rotl(aM<<(uint(d)%64)|aM&e<<(uint(f)%64)|(aM&g<<(uint(h)%64)|aM&i<<(uint(j)%64))|(int64(uint64(aM)>>(uint(j)%64))&i|int64(uint64(aM)>>(uint(h)%64))&g|(int64(uint64(aM)>>(uint(f)%64))&e|int64(uint64(aM)>>(uint(d)%64))))^R*cd, R)
	Fn293(m, u+264, dD, bm)
	a = m.M
	kE = *(*int64)(unsafe.Add(a, uint32(u)+304))
	*(*int64)(unsafe.Add(a, uint32(u)+64)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(u)+296))
	*(*int64)(unsafe.Add(a, uint32(u)+56)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(u)+288))
	*(*int64)(unsafe.Add(a, uint32(u)+48)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(u)+280))
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(u)+272))
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(u)+264))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = kJ
	dE = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741824 <= dE {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = dE + 1
ag:
	cl = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = a0
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+36)))
	ht = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+36)) = uint8(ht)
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+55)))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+18)))
	if dF == 2 {
		goto ah
	}
	cn = dF
ai:
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+12)))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+54)))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+17)))
	if dI == 2 {
		goto aj
	}
	co = dI
ak:
	if co&3 == 2 {
		goto A
	}
	dJ = 1
	if co&dJ != 0 {
		goto A
	}
	if cn&1 != 0 {
		bC = dJ
		goto B
	}
	bB = m.Env.Malloc(m, int32(8))
	a = m.M
	if bB == 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = 73
	dK = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(dK)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bB
	cp = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = cp
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(dK)
	*(*int32)(unsafe.Add(a, uint32(l0))) = cp
	dL = m.G1
	*(*int32)(unsafe.Add(a, uint32(bB))) = dL + 53106
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = dL + 493680
	bf = l3
	A = u
	bg = a0
	bt = cl
	bu = cm
	bl = cp
i:
	*(*uint8)(unsafe.Add(a, uint32(bf)+36)) = uint8(bu)
	b7 = *(*int32)(unsafe.Add(a, uint32(bf)+28))
	*(*int32)(unsafe.Add(a, uint32(bf)+28)) = bt
	if b7 == 0 {
		goto l
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < f8 {
		goto l
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = f9
	if f9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
l:
	dq = *(*int32)(unsafe.Add(a, uint32(A)+28))
	if dq == 0 {
		goto C
	}
	ga = dq << 3
	if ga+dq == -17 {
		goto C
	}
	kx = *(*int32)(unsafe.Add(a, uint32(A)+24))
	m.Env.Free(m, kx-ga+-8)
	a = m.M
C:
	Fn1268(m, A+12)
	a = m.M
	gb = *(*int32)(unsafe.Add(a, uint32(A)+180))
	if bl&base.B2i32(gb != -1) == 0 {
		goto D
	}
	gc = *(*int32)(unsafe.Add(a, uint32(A)+184))
	gd = *(*int32)(unsafe.Add(a, uint32(A)+188))
	if gd == 0 {
		goto am
	}
	dr = gc
	ge = gd
an:
	ky = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(dr)))
	kz = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[20])))
	if 0 < kz {
		goto ao
	}
	Fn224(m, b8)
	a = m.M
m:
	gh = ge + -1
	if gh != 0 {
		dr = dr + 4
		ge = gh
		goto an
	}
am:
	if gb == 0 {
		goto D
	}
	m.Env.Free(m, gc)
	a = m.M
D:
	if bl == 0 {
		az = A
		goto c
	}
	gi = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gi {
		az = A
		goto c
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gj
	if gj != 0 {
		az = A
		goto c
	}
	gz = A
	gA = bg
ap:
	m.Env.X_Py_Dealloc(m, gA)
	a = m.M
	az = gz
	goto c
E:
	*(*int32)(unsafe.Add(a, uint32(u)+188)) = 0
	*(*int32)(unsafe.Add(a, uint32(u)+184)) = dA
	*(*int32)(unsafe.Add(a, uint32(u)+180)) = dz
	goto z
F:
	dy = m.G1
	Fn217(m, dy+202154, 35, dy+521508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn194(m, 1, a1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	hk = *(*int32)(unsafe.Add(a, uint32(l1)))
	if hk != 1 {
		goto as
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 1073741823 < uint32(cj) {
		goto F
	}
	bA = cj << 2
	if 2147483645 <= uint32(bA) {
		goto F
	}
	if bA != 0 {
		goto at
	}
	dz = 0
	dA = 4
	goto E
ac:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if a1 != 0 {
		goto au
	}
	ch = 1
G:
	ci = m.Env.Malloc(m, int32(72))
	a = m.M
	if ci == 0 {
		goto aq
	}
	dv = u + 192
	Fn2183(m, dv, l2)
	a = m.M
	dw = u + 264
	Fn2184(m, dw, dv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+320)) = -1
	*(*int32)(unsafe.Add(a, uint32(u)+296)) = 0
	*(*int32)(unsafe.Add(a, uint32(u)+292)) = a1
	*(*int32)(unsafe.Add(a, uint32(u)+288)) = ch
	*(*int32)(unsafe.Add(a, uint32(u)+284)) = a1
	*(*int32)(unsafe.Add(a, uint32(u)+280)) = -2147483634
	base.MemoryCopy(m, ci, dw, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ci
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	az = u
	goto c
au:
	hj = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bz = m.Env.Malloc(m, a1)
	a = m.M
	if bz == 0 {
		goto ar
	}
	if a1 == 0 {
		ch = bz
		goto G
	}
	base.MemoryCopy(m, bz, hj, a1)
	ch = bz
	goto G
as:
	*(*int32)(unsafe.Add(a, uint32(u)+180)) = -1
	goto z
at:
	dx = m.Env.Malloc(m, bA)
	a = m.M
	if dx != 0 {
		dz = cj
		dA = dx
		goto E
	}
	Fn194(m, 4, bA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	cn = hu
	goto ai
H:
	if gp == 0 {
		goto n
	}
	gq = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if gq == -1 {
		goto n
	}
	gr = *(*int32)(unsafe.Add(a, uint32(b)+184))
	gs = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if gs == 0 {
		goto av
	}
	dt = gr
	gt = gs
aw:
	kC = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(dt)))
	kD = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[20])))
	if 0 < kD {
		goto ax
	}
	Fn224(m, ca)
	a = m.M
o:
	gw = gt + -1
	if gw != 0 {
		dt = dt + 4
		gt = gw
		goto aw
	}
av:
	if gq == 0 {
		goto n
	}
	m.Env.Free(m, gr)
	a = m.M
n:
	if fZ == 0 {
		az = b
		goto c
	}
	gx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gx {
		az = b
		goto c
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gy
	if gy != 0 {
		az = b
		goto c
	}
	gz = b
	gA = z
	goto ap
I:
	*(*int32)(unsafe.Add(a, uint32(t))) = -1
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = gk
	*(*uint8)(unsafe.Add(a, uint32(x)+36)) = uint8(H)
	b9 = *(*int32)(unsafe.Add(a, uint32(x)+28))
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = G
	if b9 == 0 {
		goto p
	}
	gl = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < gl {
		goto p
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = gm
	if gm != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
p:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ds == 0 {
		goto J
	}
	gn = ds << 3
	if gn+ds == -17 {
		goto J
	}
	kB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m.Env.Free(m, kB-gn+-8)
	a = m.M
J:
	Fn1268(m, b+12)
	a = m.M
	gp = km
	goto H
ay:
	kA = m.G1
	Fn167(m, kA+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ki = *(*int32)(unsafe.Add(a, uint32(x)))
	if ki != 1 {
		goto az
	}
	kj = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fY = kj
aA:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = fY + db
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if fZ == 0 {
		goto aB
	}
	kk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = kk
	mc = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = mc
	f0 = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = f0
	*(*uint8)(unsafe.Add(a, uint32(x)+36)) = uint8(H)
	b5 = *(*int32)(unsafe.Add(a, uint32(x)+28))
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = G
	if b5 == f0 {
		goto q
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < f1 {
		goto q
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = f2
	if f2 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
q:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if dp == 0 {
		goto K
	}
	f3 = dp << 3
	if f3+dp == -17 {
		goto K
	}
	kl = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m.Env.Free(m, kl-f3+-8)
	a = m.M
K:
	gp = 1
	goto H
aC:
	fW = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if fW == 0 {
		goto g
	}
	do = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if do == 0 {
		goto g
	}
	fX = do << 3
	if fX+do == -17 {
		goto g
	}
	m.Env.Free(m, fW-fX+-8)
	a = m.M
	goto g
a:
	bf = I
	A = J
	bg = K
	bt = L
	bu = N
	bl = 1
	goto i
al:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bm != 0 {
		goto aD
	}
	t = l0
	c7 = l1
	c8 = l2
	x = l3
	b = u
	z = a0
	bk = bm
	G = cl
	H = cm
	b0 = dG
	c9 = dH
	da = bD
	db = 0
L:
	fs = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(fs)+16))
	jw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if dc == jw {
		goto g
	}
	ft = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ft
	if dc == ft {
		goto g
	}
	fu = *(*int32)(unsafe.Add(a, uint32(fs)+12))
	fv = *(*int32)(unsafe.Add(a, uint32(c7)+48))
	fw = b + 252
	if b0 == 255 {
		goto aE
	}
	fx = b0
aF:
	br = fu
aG:
	ax = *(*int32)(unsafe.Add(a, uint32(br)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(br)+8))
	jx = Fn1968(m, b+24, ax, ay)
	a = m.M
	if jx != 0 {
		goto d
	}
	dd = br + 16
	switch fx & 255 {
	default:
	case 1:
		goto aH
	case 2:
		goto d
	}
	jy = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if jy != 0 {
		goto aI
	}
	jz = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[32])))
	if fy != 0 {
		de = fy
		goto aJ
	}
	jA = Fn267(m)
	a = m.M
	de = jA
aJ:
	jB = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(de)+4))
	jD = *(*int32)(unsafe.Add(a, uint32(de)))
	fz = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[33])))
	if fz != 0 {
		bc = fz
		goto aK
	}
	jE = Fn268(m)
	a = m.M
	bc = jE
aK:
	fA = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(jC)+12))
	jG = m.T0[jF].(func(*base.Module, int32) int32)(m, jD)
	a = m.M
	gR = *(*int64)(unsafe.Add(a, uint32(fA)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gR
	lA = *(*int64)(unsafe.Add(a, uint32(fA)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = lA
	bx = *(*int64)(unsafe.Add(a, uint32(bc+8)))
	by = bx ^ base.I64_extend_i32_u(jG)
	k = 56
	l = 65280
	n = 40
	o = 16711680
	p = 24
	q = 4278190080
	r = 8
	aj = -6364136223846793006
	aN = (by<<(uint(k)%64) | by&l<<(uint(n)%64) | (by&o<<(uint(p)%64) | by&q<<(uint(r)%64)) | (int64(uint64(bx)>>(uint(r)%64))&q | int64(uint64(bx)>>(uint(p)%64))&o | (int64(uint64(bx)>>(uint(n)%64))&l | int64(uint64(bx)>>(uint(k)%64))))) * aj
	ak = 3278503208170049880
	ce = aN<<(uint(k)%64) | aN&l<<(uint(n)%64) | (aN&o<<(uint(p)%64) | aN&q<<(uint(r)%64)) | (int64(uint64(aN)>>(uint(r)%64))&q | int64(uint64(aN)>>(uint(p)%64))&o | (int64(uint64(aN)>>(uint(n)%64))&l | int64(uint64(aN)>>(uint(k)%64)))) ^ by*ak
	gS = *(*int64)(unsafe.Add(a, uint32(bc)+56))
	al = ce ^ gS
	aO = (al<<(uint(k)%64) | al&l<<(uint(n)%64) | (al&o<<(uint(p)%64) | al&q<<(uint(r)%64)) | (int64(uint64(al)>>(uint(r)%64))&q | int64(uint64(al)>>(uint(p)%64))&o | (int64(uint64(al)>>(uint(n)%64))&l | int64(uint64(al)>>(uint(k)%64))))) * aj
	gT = *(*int64)(unsafe.Add(a, uint32(bc)+32))
	am = al*ak ^ (aO<<(uint(k)%64) | aO&l<<(uint(n)%64) | (aO&o<<(uint(p)%64) | aO&q<<(uint(r)%64)) | (int64(uint64(aO)>>(uint(r)%64))&q | int64(uint64(aO)>>(uint(p)%64))&o | (int64(uint64(aO)>>(uint(n)%64))&l | int64(uint64(aO)>>(uint(k)%64))))) ^ gT
	aP = (am<<(uint(k)%64) | am&l<<(uint(n)%64) | (am&o<<(uint(p)%64) | am&q<<(uint(r)%64)) | (int64(uint64(am)>>(uint(r)%64))&q | int64(uint64(am)>>(uint(p)%64))&o | (int64(uint64(am)>>(uint(n)%64))&l | int64(uint64(am)>>(uint(k)%64))))) * aj
	S = aP<<(uint(k)%64) | aP&l<<(uint(n)%64) | (aP&o<<(uint(p)%64) | aP&q<<(uint(r)%64)) | (int64(uint64(aP)>>(uint(r)%64))&q | int64(uint64(aP)>>(uint(p)%64))&o | (int64(uint64(aP)>>(uint(n)%64))&l | int64(uint64(aP)>>(uint(k)%64)))) ^ am*ak
	an = *(*int64)(unsafe.Add(a, uint32(bc)))
	cf = an ^ -1
	aQ = (S<<(uint(k)%64) | S&l<<(uint(n)%64) | (S&o<<(uint(p)%64) | S&q<<(uint(r)%64)) | (int64(uint64(S)>>(uint(r)%64))&q | int64(uint64(S)>>(uint(p)%64))&o | (int64(uint64(S)>>(uint(n)%64))&l | int64(uint64(S)>>(uint(k)%64))))) * cf
	cg = an<<(uint(k)%64) | an&l<<(uint(n)%64) | (an&o<<(uint(p)%64) | an&q<<(uint(r)%64)) | (int64(uint64(an)>>(uint(r)%64))&q | int64(uint64(an)>>(uint(p)%64))&o | (int64(uint64(an)>>(uint(n)%64))&l | int64(uint64(an)>>(uint(k)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = base.I64_rotl(aQ<<(uint(k)%64)|aQ&l<<(uint(n)%64)|(aQ&o<<(uint(p)%64)|aQ&q<<(uint(r)%64))|(int64(uint64(aQ)>>(uint(r)%64))&q|int64(uint64(aQ)>>(uint(p)%64))&o|(int64(uint64(aQ)>>(uint(n)%64))&l|int64(uint64(aQ)>>(uint(k)%64))))^S*cg, S)
	gU = *(*int64)(unsafe.Add(a, uint32(bc)+48))
	ao = ce ^ gU
	aR = (ao<<(uint(k)%64) | ao&l<<(uint(n)%64) | (ao&o<<(uint(p)%64) | ao&q<<(uint(r)%64)) | (int64(uint64(ao)>>(uint(r)%64))&q | int64(uint64(ao)>>(uint(p)%64))&o | (int64(uint64(ao)>>(uint(n)%64))&l | int64(uint64(ao)>>(uint(k)%64))))) * aj
	gV = *(*int64)(unsafe.Add(a, uint32(bc)+40))
	ap = ao*ak ^ (aR<<(uint(k)%64) | aR&l<<(uint(n)%64) | (aR&o<<(uint(p)%64) | aR&q<<(uint(r)%64)) | (int64(uint64(aR)>>(uint(r)%64))&q | int64(uint64(aR)>>(uint(p)%64))&o | (int64(uint64(aR)>>(uint(n)%64))&l | int64(uint64(aR)>>(uint(k)%64))))) ^ gV
	aS = (ap<<(uint(k)%64) | ap&l<<(uint(n)%64) | (ap&o<<(uint(p)%64) | ap&q<<(uint(r)%64)) | (int64(uint64(ap)>>(uint(r)%64))&q | int64(uint64(ap)>>(uint(p)%64))&o | (int64(uint64(ap)>>(uint(n)%64))&l | int64(uint64(ap)>>(uint(k)%64))))) * aj
	T = aS<<(uint(k)%64) | aS&l<<(uint(n)%64) | (aS&o<<(uint(p)%64) | aS&q<<(uint(r)%64)) | (int64(uint64(aS)>>(uint(r)%64))&q | int64(uint64(aS)>>(uint(p)%64))&o | (int64(uint64(aS)>>(uint(n)%64))&l | int64(uint64(aS)>>(uint(k)%64)))) ^ ap*ak
	aT = (T<<(uint(k)%64) | T&l<<(uint(n)%64) | (T&o<<(uint(p)%64) | T&q<<(uint(r)%64)) | (int64(uint64(T)>>(uint(r)%64))&q | int64(uint64(T)>>(uint(p)%64))&o | (int64(uint64(T)>>(uint(n)%64))&l | int64(uint64(T)>>(uint(k)%64))))) * cf
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_rotl(aT<<(uint(k)%64)|aT&l<<(uint(n)%64)|(aT&o<<(uint(p)%64)|aT&q<<(uint(r)%64))|(int64(uint64(aT)>>(uint(r)%64))&q|int64(uint64(aT)>>(uint(p)%64))&o|(int64(uint64(aT)>>(uint(n)%64))&l|int64(uint64(aT)>>(uint(k)%64))))^T*cg, T)
	aq = ce ^ gV
	aU = (aq<<(uint(k)%64) | aq&l<<(uint(n)%64) | (aq&o<<(uint(p)%64) | aq&q<<(uint(r)%64)) | (int64(uint64(aq)>>(uint(r)%64))&q | int64(uint64(aq)>>(uint(p)%64))&o | (int64(uint64(aq)>>(uint(n)%64))&l | int64(uint64(aq)>>(uint(k)%64))))) * aj
	ar = gS ^ (aq*ak ^ (aU<<(uint(k)%64) | aU&l<<(uint(n)%64) | (aU&o<<(uint(p)%64) | aU&q<<(uint(r)%64)) | (int64(uint64(aU)>>(uint(r)%64))&q | int64(uint64(aU)>>(uint(p)%64))&o | (int64(uint64(aU)>>(uint(n)%64))&l | int64(uint64(aU)>>(uint(k)%64))))))
	aV = (ar<<(uint(k)%64) | ar&l<<(uint(n)%64) | (ar&o<<(uint(p)%64) | ar&q<<(uint(r)%64)) | (int64(uint64(ar)>>(uint(r)%64))&q | int64(uint64(ar)>>(uint(p)%64))&o | (int64(uint64(ar)>>(uint(n)%64))&l | int64(uint64(ar)>>(uint(k)%64))))) * aj
	U = aV<<(uint(k)%64) | aV&l<<(uint(n)%64) | (aV&o<<(uint(p)%64) | aV&q<<(uint(r)%64)) | (int64(uint64(aV)>>(uint(r)%64))&q | int64(uint64(aV)>>(uint(p)%64))&o | (int64(uint64(aV)>>(uint(n)%64))&l | int64(uint64(aV)>>(uint(k)%64)))) ^ ar*ak
	aW = (U<<(uint(k)%64) | U&l<<(uint(n)%64) | (U&o<<(uint(p)%64) | U&q<<(uint(r)%64)) | (int64(uint64(U)>>(uint(r)%64))&q | int64(uint64(U)>>(uint(p)%64))&o | (int64(uint64(U)>>(uint(n)%64))&l | int64(uint64(U)>>(uint(k)%64))))) * cf
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = base.I64_rotl(aW<<(uint(k)%64)|aW&l<<(uint(n)%64)|(aW&o<<(uint(p)%64)|aW&q<<(uint(r)%64))|(int64(uint64(aW)>>(uint(r)%64))&q|int64(uint64(aW)>>(uint(p)%64))&o|(int64(uint64(aW)>>(uint(n)%64))&l|int64(uint64(aW)>>(uint(k)%64))))^U*cg, U)
	as = ce ^ gT
	aX = (as<<(uint(k)%64) | as&l<<(uint(n)%64) | (as&o<<(uint(p)%64) | as&q<<(uint(r)%64)) | (int64(uint64(as)>>(uint(r)%64))&q | int64(uint64(as)>>(uint(p)%64))&o | (int64(uint64(as)>>(uint(n)%64))&l | int64(uint64(as)>>(uint(k)%64))))) * aj
	at = gU ^ (as*ak ^ (aX<<(uint(k)%64) | aX&l<<(uint(n)%64) | (aX&o<<(uint(p)%64) | aX&q<<(uint(r)%64)) | (int64(uint64(aX)>>(uint(r)%64))&q | int64(uint64(aX)>>(uint(p)%64))&o | (int64(uint64(aX)>>(uint(n)%64))&l | int64(uint64(aX)>>(uint(k)%64))))))
	aY = (at<<(uint(k)%64) | at&l<<(uint(n)%64) | (at&o<<(uint(p)%64) | at&q<<(uint(r)%64)) | (int64(uint64(at)>>(uint(r)%64))&q | int64(uint64(at)>>(uint(p)%64))&o | (int64(uint64(at)>>(uint(n)%64))&l | int64(uint64(at)>>(uint(k)%64))))) * aj
	V = aY<<(uint(k)%64) | aY&l<<(uint(n)%64) | (aY&o<<(uint(p)%64) | aY&q<<(uint(r)%64)) | (int64(uint64(aY)>>(uint(r)%64))&q | int64(uint64(aY)>>(uint(p)%64))&o | (int64(uint64(aY)>>(uint(n)%64))&l | int64(uint64(aY)>>(uint(k)%64)))) ^ at*ak
	aZ = (V<<(uint(k)%64) | V&l<<(uint(n)%64) | (V&o<<(uint(p)%64) | V&q<<(uint(r)%64)) | (int64(uint64(V)>>(uint(r)%64))&q | int64(uint64(V)>>(uint(p)%64))&o | (int64(uint64(V)>>(uint(n)%64))&l | int64(uint64(V)>>(uint(k)%64))))) * cf
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = base.I64_rotl(aZ<<(uint(k)%64)|aZ&l<<(uint(n)%64)|(aZ&o<<(uint(p)%64)|aZ&q<<(uint(r)%64))|(int64(uint64(aZ)>>(uint(r)%64))&q|int64(uint64(aZ)>>(uint(p)%64))&o|(int64(uint64(aZ)>>(uint(n)%64))&l|int64(uint64(aZ)>>(uint(k)%64))))^V*cg, V)
	jH = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if jH != 0 {
		goto aL
	}
	fB = 0
aM:
	fC = bk - fB
	if uint32(fC) <= uint32(base.I32_wrap_i64(gR)) {
		goto aN
	}
	jI = Fn1969(m, b+264, fC, b+280)
	a = m.M
aN:
	if bk == 0 {
		goto aO
	}
	b1 = da + 64
	fD = bk
aP:
	jJ = *(*int32)(unsafe.Add(a, uint32(b1+-4)))
	jK = *(*int32)(unsafe.Add(a, uint32(b1)))
	Fn1960(m, b+264, jJ, jK)
	a = m.M
	fE = fD + -1
	if fE != 0 {
		b1 = b1 + 76
		fD = fE
		goto aP
	}
aO:
	lB = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = lG
aI:
	jL = Fn1968(m, b+72, ax, ay)
	a = m.M
	if jL != 0 {
		goto d
	}
	if fv == 0 {
		goto aQ
	}
	Fn1873(m, b+120, fv+8, dd, x)
	a = m.M
	jM = *(*int32)(unsafe.Add(a, uint32(b)+120))
	switch jM + 1 {
	case 0:
		goto aR
	case 1:
		goto aS
	default:
	}
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = l8
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(t))) = mb
h:
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if fQ == 0 {
		I = x
		J = b
		K = z
		L = G
		N = H
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dj == 0 {
		I = x
		J = b
		K = z
		L = G
		N = H
		goto a
	}
	fR = dj << 3
	if fR+dj == -17 {
		I = x
		J = b
		K = z
		L = G
		N = H
		goto a
	}
	m.Env.Free(m, fQ-fR+-8)
	a = m.M
	I = x
	J = b
	K = z
	L = G
	N = H
	goto a
A:
	if cn&1 != 0 {
		goto aT
	}
	dM = 2
aU:
	bC = dM
	goto B
aj:
	co = hv
	goto ak
aT:
	dM = 3
	goto aU
aD:
	dN = 1
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+52)))
	dP = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	s = l0
	dQ = l1
	cq = l2
	w = l3
	c = u
	D = a0
	dR = bm
	W = cl
	X = cm
	dS = dG
	dT = dH
	dU = bC
	v = bD
	dV = bD
	y = 0
	dW = bD + bm*76
	dX = bC & dN
	hw = dO
	hx = base.B2i32(uint32(dN) < uint32(bC)) & dO
	dY = u + 320
	bn = u + 280
	cr = dP
	hy = dP + 12
	cs = du
M:
	bE = v + 76
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(v+73))))
	if hz != 0 {
		goto aV
	}
	hA = *(*int32)(unsafe.Add(a, uint32(v+68)))
	hB = *(*int32)(unsafe.Add(a, uint32(v+60)))
	hC = *(*int32)(unsafe.Add(a, uint32(v+64)))
	Fn1965(m, c+192, hA+8, hB, hC, w)
	a = m.M
	hD = *(*int32)(unsafe.Add(a, uint32(c)+192))
	switch hD + 1 {
	case 0:
		goto aW
	case 1:
		goto aX
	default:
	case 3:
		goto aY
	}
	kR = *(*int64)(unsafe.Add(a, uint32(c)+224))
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(c)+216))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(c)+208))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(c)+200))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(c)+192))
	*(*int64)(unsafe.Add(a, uint32(s))) = kV
	I = w
	J = c
	K = D
	L = W
	N = X
	goto a
aZ:
	t = s
	c7 = dQ
	c8 = cq
	x = w
	b = c
	z = D
	bk = dR
	G = W
	H = X
	b0 = dS
	c9 = dT
	da = dV
	db = aw
	goto L
e:
	if bE != dW {
		v = bE
		y = aw
		goto M
	}
	goto aZ
r:
	cM = *(*int32)(unsafe.Add(a, uint32(v)+56))
	eF = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < eF {
		eG = cM
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = eF + 1
	in = *(*int32)(unsafe.Add(a, uint32(v)+56))
	eG = in
a0:
	eH = *(*int32)(unsafe.Add(a, uint32(w)+24))
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = eG
	if bM == 0 {
		goto a1
	}
	io = *(*int32)(unsafe.Add(a, uint32(v)+68))
	Fn1873(m, c+72, io+8, bN, w)
	a = m.M
	ip = *(*int32)(unsafe.Add(a, uint32(c)+72))
	switch ip + 1 {
	case 0:
		goto a2
	case 1:
		goto a3
	default:
	}
	lp = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(s))) = lt
s:
	bW = *(*int32)(unsafe.Add(a, uint32(w)+24))
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = eH
	if bW == 0 {
		I = w
		J = c
		K = D
		L = W
		N = X
		goto a
	}
	fj = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < fj {
		I = w
		J = c
		K = D
		L = W
		N = X
		goto a
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = fk
	if fk != 0 {
		I = w
		J = c
		K = D
		L = W
		N = X
		goto a
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
	I = w
	J = c
	K = D
	L = W
	N = X
	goto a
N:
	Fn1960(m, c+24, eE, eC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = cL
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = eD
	bM = c + 164
	bN = cL
	goto r
O:
	eC = cE
	eD = a6
	eE = el
	cL = eB
	goto N
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = 0
	cB = *(*int32)(unsafe.Add(a, uint32(v)+28))
	if uint32(cB) < 2 {
		goto a4
	}
	ec = v + 32
	ed = 0
	ee = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ef = base.B2i32(dX == ed) & base.B2i32(ee != ed)
	if uint32(dU) < 2 {
		av = ec
		bo = ef
		goto j
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cC = ee
	bJ = ec
	bK = ef
	cD = h1
a5:
	if cC == 0 {
		av = bJ
		bo = bK
		goto j
	}
	ej = *(*int32)(unsafe.Add(a, uint32(cr)+16))
	if ej == 0 {
		av = bJ
		bo = bK
		goto j
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	a6 = cD
a6:
	ek = a6 + 24
	el = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	cE = *(*int32)(unsafe.Add(a, uint32(a6)+20))
	cF = ej << 5
a7:
	cG = h2 + cF
	h3 = *(*int32)(unsafe.Add(a, uint32(cG+-24)))
	if h3 != cE {
		goto a8
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(cG+-28)))
	h5 = m.Env.Memcmp(m, h4, el, cE)
	a = m.M
	if h5 == 0 {
		goto a9
	}
a8:
	em = cF + -32
	if em != 0 {
		cF = em
		goto a7
	}
f:
	if ek != cD+cC*24 {
		a6 = ek
		goto a6
	}
	av = bJ
	bo = bK
j:
	ez = 0
	if bo != 0 {
		bM = ez
		bN = cs
		goto r
	}
	ih = *(*int32)(unsafe.Add(a, uint32(hy)))
	ii = *(*int32)(unsafe.Add(a, uint32(cr+16)))
	Fn2185(m, c+264, av, ih, ii)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(c)+268))
	eA = *(*int32)(unsafe.Add(a, uint32(c)+264))
	if eA != -1 {
		goto ba
	}
	if cK == 0 {
		bM = ez
		bN = cs
		goto r
	}
	ij = *(*int32)(unsafe.Add(a, uint32(av+20)))
	ik = *(*int32)(unsafe.Add(a, uint32(av+16)))
	eC = ij
	eD = av
	eE = ik
	cL = cK
	goto N
aY:
	Fn1261(m, c+192)
	a = m.M
	aw = y
	goto e
aX:
	hR = *(*int32)(unsafe.Add(a, uint32(c)+196))
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+200))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+204))
	hS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(bh) <= uint32(hS-bG) {
		goto bb
	}
	bH = c + 12
	hT = m.G0
	a5 = hT - 16
	m.G0 = a5
	cw = bh + bG
	if uint32(bh) <= uint32(cw) {
		goto bc
	}
	d8 = 0
	Fn257(m, d8, d8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if a3 == 0 {
		aw = y
		goto e
	}
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(v+74))))
	if hE != 0 {
		goto bd
	}
	hF = *(*int32)(unsafe.Add(a, uint32(v+56)))
	Fn579(m, c+264, D, hF, a3)
	a = m.M
	hG = *(*int32)(unsafe.Add(a, uint32(c)+264))
	if hG != 0 {
		gF = *(*int64)(unsafe.Add(a, uint32(c)+296))
		*(*int64)(unsafe.Add(a, uint32(c)+96)) = gF
		gG = *(*int64)(unsafe.Add(a, uint32(c)+288))
		*(*int64)(unsafe.Add(a, uint32(c)+88)) = gG
		gH = *(*int64)(unsafe.Add(a, uint32(c)+280))
		*(*int64)(unsafe.Add(a, uint32(c)+80)) = gH
		gI = *(*int64)(unsafe.Add(a, uint32(c)+272))
		*(*int64)(unsafe.Add(a, uint32(c)+72)) = gI
		dZ = 1
		*(*int32)(unsafe.Add(a, uint32(s))) = dZ
		*(*int64)(unsafe.Add(a, uint32(c)+268)) = gI
		kK = *(*int64)(unsafe.Add(a, uint32(c)+264))
		*(*int64)(unsafe.Add(a, uint32(s)+4)) = kK
		*(*int64)(unsafe.Add(a, uint32(c)+276)) = gH
		kL = *(*int64)(unsafe.Add(a, uint32(c)+272))
		*(*int64)(unsafe.Add(a, uint32(s)+12)) = kL
		*(*int64)(unsafe.Add(a, uint32(c)+284)) = gG
		kM = *(*int64)(unsafe.Add(a, uint32(c)+280))
		*(*int64)(unsafe.Add(a, uint32(s)+20)) = kM
		*(*int64)(unsafe.Add(a, uint32(c)+292)) = gF
		kN = *(*int64)(unsafe.Add(a, uint32(c)+288))
		*(*int64)(unsafe.Add(a, uint32(s)+28)) = kN
		hH = *(*int32)(unsafe.Add(a, uint32(c)+296))
		*(*int32)(unsafe.Add(a, uint32(s)+36)) = hH
		bf = w
		A = c
		bg = D
		bt = W
		bu = X
		bl = dZ
		goto i
	}
t:
	aw = y + 1
	goto e
bd:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if d0 == -1 {
		goto be
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if ct != d0 {
		goto P
	}
	bF = c + 180
	hI = m.G0
	a4 = hI - 16
	m.G0 = a4
	cu = 4
	d1 = *(*int32)(unsafe.Add(a, uint32(bF)))
	hJ = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	d2 = d1 << 1
	if uint32(cu) < uint32(d2) {
		goto bf
	}
	cv = cu
bg:
	d3 = 4
	Fn3040(m, a4+cu, d1, hJ, cv, d3, d3)
	a = m.M
	hK = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if hK != 1 {
		goto bh
	}
	hL = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	hM = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	Fn257(m, hL, hM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
be:
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[20])))
	if 0 < hQ {
		goto bi
	}
	Fn224(m, a3)
	a = m.M
	aw = y + 1
	goto e
P:
	hO = *(*int32)(unsafe.Add(a, uint32(c)+184))
	*(*int32)(unsafe.Add(a, uint32(hO+ct<<2))) = a3
	d4 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = ct + d4
	aw = y + d4
	goto e
bf:
	cv = d2
	goto bg
bh:
	hN = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	*(*int32)(unsafe.Add(a, uint32(bF))) = cv
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = hN
	m.G0 = a4 + 16
	goto P
bi:
	d5 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < d5 {
		goto t
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = d6
	if d6 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cA + bh
	if hR == 0 {
		aw = y
		goto e
	}
	m.Env.Free(m, d7)
	a = m.M
	aw = y
	goto e
Q:
	eb = bh * 72
	if eb == 0 {
		cA = bI
		goto u
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryCopy(m, h0+bI*72, d7, eb)
	cA = bI
	goto u
bb:
	if bh == 0 {
		cA = bG
		goto u
	}
	bI = bG
	goto Q
bj:
	hZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bI = hZ
	goto Q
bc:
	cx = 4
	d9 = *(*int32)(unsafe.Add(a, uint32(bH)))
	hU = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	ea = d9 << 1
	if uint32(cw) < uint32(ea) {
		goto bk
	}
	cy = cw
bl:
	if uint32(cy) < uint32(cx) {
		goto bm
	}
	cz = cy
bn:
	Fn259(m, a5+cx, d9, hU, cz, 8, 72)
	a = m.M
	hV = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	if hV != 1 {
		goto bo
	}
	hW = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	hX = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	Fn257(m, hW, hX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	cy = ea
	goto bl
bm:
	cz = cx
	goto bn
bo:
	hY = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	*(*int32)(unsafe.Add(a, uint32(bH))) = cz
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = hY
	m.G0 = a5 + 16
	goto bj
a4:
	eg = v + 32
	eh = 0
	ei = base.B2i32(dX == eh) & base.B2i32(cB != eh)
	if uint32(dU) < 2 {
		av = eg
		bo = ei
		goto j
	}
	cC = cB
	bJ = eg
	bK = ei
	cD = v + 4
	goto a5
a9:
	en = cG + -16
	eo = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	if eo == 0 {
		eB = en
		goto O
	}
	ep = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	cH = en
	au = ep
bp:
	bi = *(*int32)(unsafe.Add(a, uint32(cH+4)))
	eq = *(*int32)(unsafe.Add(a, uint32(cH)))
	if eq < 0 {
		goto bq
	}
	er = 3
br:
	switch er + -6 {
	case 0:
		goto bs
	case 1:
		goto bt
	default:
		goto f
	}
v:
	ey = au + 16
	if ey == ep+eo<<4 {
		eB = bL
		goto O
	}
	cH = bL
	au = ey
	goto bp
bu:
	ex = *(*int32)(unsafe.Add(a, uint32(au)+4))
	ie = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	if uint32(ie) <= uint32(ex) {
		goto f
	}
	ig = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	bL = ig + ex<<4
	goto v
bv:
	ev = *(*int32)(unsafe.Add(a, uint32(au)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	if uint32(ew) <= uint32(ev+-1) {
		goto f
	}
	id = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	bL = id + (ew-ev)<<4
	goto v
bt:
	h7 = *(*int32)(unsafe.Add(a, uint32(au)))
	if h7 != 0 {
		goto f
	}
	es = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	if es == 0 {
		goto f
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	h9 = *(*int32)(unsafe.Add(a, uint32(au)+8))
	et = *(*int32)(unsafe.Add(a, uint32(au)+12))
	cI = es << 5
bw:
	cJ = h8 + cI
	ia = *(*int32)(unsafe.Add(a, uint32(cJ+-24)))
	if ia != et {
		goto bx
	}
	ib = *(*int32)(unsafe.Add(a, uint32(cJ+-28)))
	ic = m.Env.Memcmp(m, ib, h9, et)
	a = m.M
	if ic == 0 {
		goto by
	}
bx:
	eu = cI + -32
	if eu != 0 {
		cI = eu
		goto bw
	}
	goto f
bs:
	h6 = *(*int32)(unsafe.Add(a, uint32(au)))
	switch h6 {
	default:
		goto f
	case 1:
		goto bu
	case 2:
		goto bv
	}
bq:
	er = eq ^ -2147483648
	goto br
by:
	bL = cJ + -16
	goto v
ba:
	kO = *(*int64)(unsafe.Add(a, uint32(c)+276))
	*(*int64)(unsafe.Add(a, uint32(s)+12)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(c)+284))
	*(*int64)(unsafe.Add(a, uint32(s)+20)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(c)+292))
	*(*int64)(unsafe.Add(a, uint32(s)+28)) = kQ
	il = *(*int32)(unsafe.Add(a, uint32(c)+300))
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = il
	im = *(*int32)(unsafe.Add(a, uint32(c)+272))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = im
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = cK
	*(*int32)(unsafe.Add(a, uint32(s))) = eA
	I = w
	J = c
	K = D
	L = W
	N = X
	goto a
b:
	bZ = *(*int32)(unsafe.Add(a, uint32(w)+24))
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = eH
	if bZ == 0 {
		goto w
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < fq {
		goto w
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = fr
	if fr != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
w:
	if bE != dW {
		v = bE
		y = E
		cs = bN
		goto M
	}
	t = s
	c7 = dQ
	c8 = cq
	x = w
	b = c
	z = D
	bk = dR
	G = W
	H = X
	b0 = dS
	c9 = dT
	da = dV
	db = E
	goto L
R:
	Fn1966(m, c+72, fl)
	a = m.M
	jm = m.G0
	fm = 16
	bX = jm - fm
	m.G0 = bX
	Fn2183(m, bX, cq)
	a = m.M
	Fn2184(m, c+264, bX)
	a = m.M
	m.G0 = bX + fm
	bq = m.G1
	lu = *(*int64)(unsafe.Add(a, uint32(bq)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(bn)+32)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(bq)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(bn)+24)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(bq)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(bn)+16)) = lw
	lx = *(*int64)(unsafe.Add(a, uint32(bq)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(bn)+8)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(bq)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(bn))) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(dY))) = lz
	jn = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(dY)+8)) = jn
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	jo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if c4 != jo {
		goto S
	}
	bY = c + 12
	jp = m.G0
	bb = jp - 16
	m.G0 = bb
	c5 = 4
	fn = *(*int32)(unsafe.Add(a, uint32(bY)))
	jq = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	fo = fn << 1
	if uint32(c5) < uint32(fo) {
		goto bz
	}
	c6 = c5
bA:
	Fn259(m, bb+c5, fn, jq, c6, 8, 72)
	a = m.M
	jr = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if jr != 1 {
		goto bB
	}
	js = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	jt = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	Fn257(m, js, jt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	fl = v + 32
	goto R
bC:
	Fn402(m, c+120)
	a = m.M
	E = y
	goto b
a3:
	i7 = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+36)) = uint8(i7)
	i8 = *(*int32)(unsafe.Add(a, uint32(bM)))
	i9 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+84))
	ja = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(bp) <= uint32(ja-bT) {
		goto bD
	}
	bU = c + 12
	jb = m.G0
	ba = jb - 16
	m.G0 = ba
	cX = bp + bT
	if uint32(bp) <= uint32(cX) {
		goto bE
	}
	e6 = 0
	Fn257(m, e6, e6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+76))
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(v)+74)))
	if iU != 0 {
		goto bF
	}
	iV = *(*int32)(unsafe.Add(a, uint32(v)+56))
	Fn579(m, c+264, D, iV, bj)
	a = m.M
	iW = *(*int32)(unsafe.Add(a, uint32(c)+264))
	if iW == 0 {
		goto k
	}
	gN = *(*int64)(unsafe.Add(a, uint32(c)+296))
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(c)+288))
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(c)+280))
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(c)+272))
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = gQ
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+268)) = gQ
	ll = *(*int64)(unsafe.Add(a, uint32(c)+264))
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = ll
	*(*int64)(unsafe.Add(a, uint32(c)+276)) = gP
	lm = *(*int64)(unsafe.Add(a, uint32(c)+272))
	*(*int64)(unsafe.Add(a, uint32(s)+12)) = lm
	*(*int64)(unsafe.Add(a, uint32(c)+284)) = gO
	ln = *(*int64)(unsafe.Add(a, uint32(c)+280))
	*(*int64)(unsafe.Add(a, uint32(s)+20)) = ln
	*(*int64)(unsafe.Add(a, uint32(c)+292)) = gN
	lo = *(*int64)(unsafe.Add(a, uint32(c)+288))
	*(*int64)(unsafe.Add(a, uint32(s)+28)) = lo
	iX = *(*int32)(unsafe.Add(a, uint32(c)+296))
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = iX
	goto s
a1:
	iq = *(*int32)(unsafe.Add(a, uint32(v)+68))
	ir = *(*int32)(unsafe.Add(a, uint32(v)+60))
	is = *(*int32)(unsafe.Add(a, uint32(v)+64))
	Fn1965(m, c+192, iq+8, ir, is, w)
	a = m.M
	it = *(*int32)(unsafe.Add(a, uint32(c)+192))
	switch it + 1 {
	case 0:
		goto bG
	case 1:
		goto bH
	default:
	case 3:
		goto bI
	}
	lg = *(*int64)(unsafe.Add(a, uint32(c)+224))
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(c)+216))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(c)+208))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = li
	lj = *(*int64)(unsafe.Add(a, uint32(c)+200))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(c)+192))
	*(*int64)(unsafe.Add(a, uint32(s))) = lk
	goto s
bI:
	Fn1261(m, c+192)
	a = m.M
	E = y
	goto b
bH:
	iI = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+36)) = uint8(iI)
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+196))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+200))
	eP = *(*int32)(unsafe.Add(a, uint32(c)+204))
	eQ = eP * 72
	eR = bQ + eQ
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = eR
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = iJ
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bQ
	if eP == 0 {
		cT = bQ
		goto x
	}
	B = bQ
	eS = eQ
bJ:
	eT = *(*int32)(unsafe.Add(a, uint32(B+56)))
	if eT == -2 {
		goto bK
	}
	k0 = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+272)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(B)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(B)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+296)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(B)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(B)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+312)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(B+60)))
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = k7
	iK = *(*int32)(unsafe.Add(a, uint32(B+68)))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = iK
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	iL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cQ != iL {
		goto U
	}
	bR = c + 12
	iM = m.G0
	a8 = iM - 16
	m.G0 = a8
	cR = 4
	eU = *(*int32)(unsafe.Add(a, uint32(bR)))
	iN = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	eV = eU << 1
	if uint32(cR) < uint32(eV) {
		goto bL
	}
	cS = cR
bM:
	Fn259(m, a8+cR, eU, iN, cS, 8, 72)
	a = m.M
	iO = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if iO != 1 {
		goto bN
	}
	iP = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	iQ = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	Fn257(m, iP, iQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if bO == 0 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = bO
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(v)+74)))
	if iu != 0 {
		goto bP
	}
	iv = *(*int32)(unsafe.Add(a, uint32(v)+56))
	Fn579(m, c+264, D, iv, bO)
	a = m.M
	iw = *(*int32)(unsafe.Add(a, uint32(c)+264))
	if iw == 0 {
		E = y
		goto b
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(c)+296))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(c)+288))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(c)+280))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(c)+272))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = gM
	*(*int32)(unsafe.Add(a, uint32(s))) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+268)) = gM
	kW = *(*int64)(unsafe.Add(a, uint32(c)+264))
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = kW
	*(*int64)(unsafe.Add(a, uint32(c)+276)) = gL
	kX = *(*int64)(unsafe.Add(a, uint32(c)+272))
	*(*int64)(unsafe.Add(a, uint32(s)+12)) = kX
	*(*int64)(unsafe.Add(a, uint32(c)+284)) = gK
	kY = *(*int64)(unsafe.Add(a, uint32(c)+280))
	*(*int64)(unsafe.Add(a, uint32(s)+20)) = kY
	*(*int64)(unsafe.Add(a, uint32(c)+292)) = gJ
	kZ = *(*int64)(unsafe.Add(a, uint32(c)+288))
	*(*int64)(unsafe.Add(a, uint32(s)+28)) = kZ
	ix = *(*int32)(unsafe.Add(a, uint32(c)+296))
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = ix
	goto s
bP:
	eL = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if eL == -1 {
		goto bC
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if cN != eL {
		goto V
	}
	bP = c + 180
	iB = m.G0
	a7 = iB - 16
	m.G0 = a7
	cO = 4
	eM = *(*int32)(unsafe.Add(a, uint32(bP)))
	iC = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	eN = eM << 1
	if uint32(cO) < uint32(eN) {
		goto bQ
	}
	cP = cO
bR:
	eO = 4
	Fn3040(m, a7+cO, eM, iC, cP, eO, eO)
	a = m.M
	iD = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if iD != 1 {
		goto bS
	}
	iE = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	iF = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	Fn257(m, iE, iF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	iy = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+36)) = uint8(iy)
	if hx == 0 {
		goto T
	}
	eI = *(*int32)(unsafe.Add(a, uint32(v)+28))
	if uint32(eI) < 2 {
		goto bT
	}
	iz = *(*int32)(unsafe.Add(a, uint32(v)+4))
	iA = *(*int32)(unsafe.Add(a, uint32(v)+8))
	eJ = iA
	eK = iz
bU:
	if eK == 0 {
		goto T
	}
	fl = eJ
	goto R
bT:
	eJ = v + 4
	eK = eI
	goto bU
V:
	iH = *(*int32)(unsafe.Add(a, uint32(c)+184))
	*(*int32)(unsafe.Add(a, uint32(iH+cN<<2))) = bO
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = cN + 1
	E = y
	goto b
bQ:
	cP = eN
	goto bR
bS:
	iG = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	*(*int32)(unsafe.Add(a, uint32(bP))) = cP
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = iG
	m.G0 = a7 + 16
	goto V
x:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = cT
	Fn1887(m, c+72)
	a = m.M
	E = y
	goto b
bK:
	cT = B + 72
	goto x
bV:
	cT = eR
	goto x
U:
	eW = 72
	iS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = iS + cQ*eW
	k8 = *(*int64)(unsafe.Add(a, uint32(c)+264))
	*(*int64)(unsafe.Add(a, uint32(F))) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(c)+272))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = k9
	la = *(*int64)(unsafe.Add(a, uint32(c)+280))
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(c)+288))
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(c)+296))
	*(*int64)(unsafe.Add(a, uint32(F)+32)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(c)+304))
	*(*int64)(unsafe.Add(a, uint32(F)+40)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(c)+312))
	*(*int64)(unsafe.Add(a, uint32(F)+48)) = le
	*(*int32)(unsafe.Add(a, uint32(F)+56)) = eT
	lf = *(*int64)(unsafe.Add(a, uint32(c)+120))
	*(*int64)(unsafe.Add(a, uint32(F)+60)) = lf
	iT = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(F)+68)) = iT
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cQ + 1
	eX = eS + -72
	if eX != 0 {
		B = B + eW
		eS = eX
		goto bJ
	}
	goto bV
bL:
	cS = eV
	goto bM
bN:
	iR = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	*(*int32)(unsafe.Add(a, uint32(bR))) = cS
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = iR
	m.G0 = a8 + 16
	goto U
k:
	E = y + 1
	goto b
bF:
	eY = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if eY == -1 {
		goto bW
	}
	cU = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if cU != eY {
		goto W
	}
	bS = c + 180
	iY = m.G0
	a9 = iY - 16
	m.G0 = a9
	cV = 4
	eZ = *(*int32)(unsafe.Add(a, uint32(bS)))
	iZ = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	e0 = eZ << 1
	if uint32(cV) < uint32(e0) {
		goto bX
	}
	cW = cV
bY:
	e1 = 4
	Fn3040(m, a9+cV, eZ, iZ, cW, e1, e1)
	a = m.M
	i0 = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if i0 != 1 {
		goto bZ
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	i2 = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	Fn257(m, i1, i2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	i5 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[20])))
	if 0 < i6 {
		goto b0
	}
	Fn224(m, bj)
	a = m.M
	E = y + 1
	goto b
W:
	i4 = *(*int32)(unsafe.Add(a, uint32(c)+184))
	*(*int32)(unsafe.Add(a, uint32(i4+cU<<2))) = bj
	e2 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = cU + e2
	E = y + e2
	goto b
bX:
	cW = e0
	goto bY
bZ:
	i3 = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	*(*int32)(unsafe.Add(a, uint32(bS))) = cW
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = i3
	m.G0 = a9 + 16
	goto W
b0:
	e3 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < e3 {
		goto k
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = e4
	if e4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	goto k
X:
	if i9 == 0 {
		goto b1
	}
	m.Env.Free(m, e5)
	a = m.M
b1:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fi
	E = y
	goto b
Y:
	fa = 72
	c2 = e9 + c1*fa
	c3 = e5
	fb = c1
	fc = bp * fa
b2:
	fd = c + 264
	bV = 72
	base.MemoryCopy(m, fd, c3, bV)
	fe = c + 192
	ff = 1
	jk = *(*int32)(unsafe.Add(a, uint32(v)+60))
	jl = *(*int32)(unsafe.Add(a, uint32(v)+64))
	Fn1963(m, fe, i8, fd, hw&ff, jk, jl)
	a = m.M
	base.MemoryCopy(m, c2, fe, bV)
	fg = fb + ff
	fh = fc + -72
	if fh != 0 {
		c2 = c2 + bV
		c3 = c3 + bV
		fb = fg
		fc = fh
		goto b2
	}
	fi = fg
	goto X
bD:
	if bp == 0 {
		fi = bT
		goto X
	}
	jj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e9 = jj
	c1 = bT
	goto Y
b3:
	jh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ji = *(*int32)(unsafe.Add(a, uint32(c)+20))
	e9 = jh
	c1 = ji
	goto Y
bE:
	cY = 4
	e7 = *(*int32)(unsafe.Add(a, uint32(bU)))
	jc = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	e8 = e7 << 1
	if uint32(cX) < uint32(e8) {
		goto b4
	}
	cZ = cX
b5:
	if uint32(cZ) < uint32(cY) {
		goto b6
	}
	c0 = cZ
b7:
	Fn259(m, ba+cY, e7, jc, c0, 8, 72)
	a = m.M
	jd = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	if jd != 1 {
		goto b8
	}
	je = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	jf = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	Fn257(m, je, jf)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	cZ = e8
	goto b5
b6:
	c0 = cY
	goto b7
b8:
	jg = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	*(*int32)(unsafe.Add(a, uint32(bU))) = c0
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = jg
	m.G0 = ba + 16
	goto b3
S:
	jv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fp = 72
	base.MemoryCopy(m, jv+c4*fp, c+264, fp)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c4 + 1
	E = y
	goto b
bz:
	c6 = fo
	goto bA
bB:
	ju = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	*(*int32)(unsafe.Add(a, uint32(bY))) = c6
	*(*int32)(unsafe.Add(a, uint32(bY)+4)) = ju
	m.G0 = bb + 16
	goto S
aE:
	fx = c9
	goto aF
d:
	fV = br + 32
	if fV == fu+dc<<5 {
		goto aC
	}
	br = fV
	goto aG
y:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dn
	Fn1887(m, b+164)
	a = m.M
	goto d
b9:
	dn = C + 72
	goto y
aH:
	j9 = m.G1
	Fn2188(m, b+264, j9+39776, dd, ax, ay)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ka = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if dk != ka {
		goto Z
	}
	b4 = b + 12
	kb = m.G0
	be = kb - 16
	m.G0 = be
	dl = 4
	fS = *(*int32)(unsafe.Add(a, uint32(b4)))
	kc = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	fT = fS << 1
	if uint32(dl) < uint32(fT) {
		goto ca
	}
	dm = dl
cb:
	Fn259(m, be+dl, fS, kc, dm, 8, 72)
	a = m.M
	kd = *(*int32)(unsafe.Add(a, uint32(be)+4))
	if kd != 1 {
		goto cc
	}
	ke = *(*int32)(unsafe.Add(a, uint32(be)+8))
	kf = *(*int32)(unsafe.Add(a, uint32(be)+12))
	Fn257(m, ke, kf)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	fB = int32(uint32(bk) >> 1)
	goto aM
cd:
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+268))
	Fn547(m, b+192, z, bs, j7)
	a = m.M
	lY = *(*int64)(unsafe.Add(a, uint32(b)+192))
	if lY != 1 {
		goto d
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g7
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+268)) = g7
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = lZ
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = g6
	l4 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(t)+12)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = g5
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(t)+20)) = l5
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = g4
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(t)+28)) = l6
	j8 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(t)+36)) = j8
	goto h
aS:
	fI = *(*int32)(unsafe.Add(a, uint32(b)+132))
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	jX = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = jX
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b2
	fJ = fI * 72
	fK = b2 + fJ
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fK
	if fI == 0 {
		dn = b2
		goto y
	}
	C = b2
	fL = fJ
ce:
	fM = *(*int32)(unsafe.Add(a, uint32(C+56)))
	if fM == -2 {
		goto b9
	}
	lQ = *(*int64)(unsafe.Add(a, uint32(C+60)))
	*(*int64)(unsafe.Add(a, uint32(fw))) = lQ
	jY = *(*int32)(unsafe.Add(a, uint32(C+68)))
	*(*int32)(unsafe.Add(a, uint32(fw)+8)) = jY
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fM
	lR = *(*int64)(unsafe.Add(a, uint32(C)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(C)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(C)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(C)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = lX
	Fn2186(m, b+264, b+192, ax, ay)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if df != jZ {
		goto aa
	}
	b3 = b + 12
	j0 = m.G0
	bd = j0 - 16
	m.G0 = bd
	dg = 4
	fN = *(*int32)(unsafe.Add(a, uint32(b3)))
	j1 = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	fO = fN << 1
	if uint32(dg) < uint32(fO) {
		goto cf
	}
	dh = dg
cg:
	Fn259(m, bd+dg, fN, j1, dh, 8, 72)
	a = m.M
	j2 = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	if j2 != 1 {
		goto ch
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	j4 = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	Fn257(m, j3, j4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	jS = *(*int32)(unsafe.Add(a, uint32(b)+124))
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if jT == 0 {
		goto ci
	}
	jU = Fn357(m, ax, ay)
	a = m.M
	fH = jU
cj:
	Fn547(m, b+264, z, fH, jS)
	a = m.M
	lL = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if lL != 1 {
		goto d
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g3
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+268)) = g3
	lM = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = lM
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = g2
	lN = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(t)+12)) = lN
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = g1
	lO = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(t)+20)) = lO
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = g0
	lP = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(t)+28)) = lP
	jW = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(t)+36)) = jW
	goto h
aQ:
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if jN == 0 {
		goto ck
	}
	jO = Fn357(m, ax, ay)
	a = m.M
	bs = jO
cl:
	Fn2187(m, b+264, dd)
	a = m.M
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if jQ == 0 {
		goto cd
	}
	gW = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gZ
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+268)) = gZ
	lH = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = lH
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = gY
	lI = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(t)+12)) = lI
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = gX
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(t)+20)) = lJ
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = gW
	lK = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(t)+28)) = lK
	jR = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(t)+36)) = jR
	fF = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fF {
		goto h
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fG
	if fG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	goto h
ck:
	jP = Fn1970(m, ax, ay)
	a = m.M
	bs = jP
	goto cl
ci:
	jV = Fn1970(m, ax, ay)
	a = m.M
	fH = jV
	goto cj
cm:
	dn = fK
	goto y
aa:
	di = 72
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, j6+df*di, b+264, di)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = df + 1
	fP = fL + -72
	if fP != 0 {
		C = C + di
		fL = fP
		goto ce
	}
	goto cm
cf:
	dh = fO
	goto cg
ch:
	j5 = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	*(*int32)(unsafe.Add(a, uint32(b3))) = dh
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = j5
	m.G0 = bd + 16
	goto aa
Z:
	kh = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fU = 72
	base.MemoryCopy(m, kh+dk*fU, b+264, fU)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dk + 1
	goto d
ca:
	dm = fT
	goto cb
cc:
	kg = *(*int32)(unsafe.Add(a, uint32(be)+8))
	*(*int32)(unsafe.Add(a, uint32(b4))) = dm
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = kg
	m.G0 = be + 16
	goto Z
az:
	*(*int32)(unsafe.Add(a, uint32(x))) = 1
	fY = 0
	goto aA
aB:
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	km = base.B2i32(f4 == -1)
	if f4 == -1 {
		goto cn
	}
	kn = m.G1
	Fn416(m, b+264, b+180, kn+494464)
	a = m.M
	ko = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if ko == 0 {
		goto co
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hb
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+268)) = hb
	md = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = md
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = ha
	me = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(t)+12)) = me
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = g9
	mf = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(t)+20)) = mf
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = g8
	mg = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(t)+28)) = mg
	kp = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(t)+36)) = kp
	f5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < f5 {
		goto ab
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = f6
	if f6 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ab:
	bf = x
	A = b
	bg = z
	bt = G
	bu = H
	bl = 0
	goto i
cn:
	ku = m.G15
	f7 = *(*int32)(unsafe.Add(a, uint32(ku)))
	if 1073741824 <= f7 {
		goto cp
	}
	kv = m.G15
	*(*int32)(unsafe.Add(a, uint32(kv))) = f7 + 1
cp:
	b6 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if b6 == 0 {
		goto ay
	}
	kw = m.G15
	*(*int32)(unsafe.Add(a, uint32(b6)+20)) = kw
	*(*int32)(unsafe.Add(a, uint32(b6)+16)) = z
	gk = b6
	goto I
co:
	kq = *(*int32)(unsafe.Add(a, uint32(b)+268))
	Fn1991(m, b+192, z, kq)
	a = m.M
	kr = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if kr == 1 {
		hc = *(*int64)(unsafe.Add(a, uint32(b)+224))
		*(*int64)(unsafe.Add(a, uint32(b)+96)) = hc
		hd = *(*int64)(unsafe.Add(a, uint32(b)+216))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = hd
		he = *(*int64)(unsafe.Add(a, uint32(b)+208))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = he
		hf = *(*int64)(unsafe.Add(a, uint32(b)+200))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = hf
		*(*int32)(unsafe.Add(a, uint32(t))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+268)) = hf
		mh = *(*int64)(unsafe.Add(a, uint32(b)+264))
		*(*int64)(unsafe.Add(a, uint32(t)+4)) = mh
		*(*int64)(unsafe.Add(a, uint32(b)+276)) = he
		mi = *(*int64)(unsafe.Add(a, uint32(b)+272))
		*(*int64)(unsafe.Add(a, uint32(t)+12)) = mi
		*(*int64)(unsafe.Add(a, uint32(b)+284)) = hd
		mj = *(*int64)(unsafe.Add(a, uint32(b)+280))
		*(*int64)(unsafe.Add(a, uint32(t)+20)) = mj
		*(*int64)(unsafe.Add(a, uint32(b)+292)) = hc
		mk = *(*int64)(unsafe.Add(a, uint32(b)+288))
		*(*int64)(unsafe.Add(a, uint32(t)+28)) = mk
		ks = *(*int32)(unsafe.Add(a, uint32(b)+296))
		*(*int32)(unsafe.Add(a, uint32(t)+36)) = ks
		bf = x
		A = b
		bg = z
		bt = G
		bu = H
		bl = 0
		goto i
	}
	kt = *(*int32)(unsafe.Add(a, uint32(b)+196))
	gk = kt
	goto I
ao:
	gf = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < gf {
		goto m
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = gg
	if gg != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
	goto m
ax:
	gu = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < gu {
		goto o
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = gv
	if gv != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	goto o
}
func Fn2182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bN, gE, s, gF, cv, du, dv, bh, dw, gG, cw, aj, dx, dy, dz, dA int32
	var dB, dC, bO, dD, dE, dF, gH, dG, a8, cx, gI, cy, dH, gJ, aQ, bi int32
	var a9, bj, aR, ba, gK, dI, cz, gL, dJ, cA, dK, bP, dL, bQ, bR, gM int32
	var dM, gN, cB, gO, gP, gQ, dN, gR, aS, gS, gT, dO, gU, dP, dQ, dR int32
	var bS, dS, gV, dT, dU, dV, cC, bT, dW, dX, dY, dZ, d0, t, d1, cD int32
	var w, b, d2, aT, d3, aU, cE, ak, aV, d4, d5, cF, cG, aW, d6, d7 int32
	var d8, gW, gX, gY, al, gZ, d9, g0, ea, bk, bU, eb, ec, u, bV, cH int32
	var ed, ee, ef, eg, g1, eh, ei, ej, cI, bW, bX, cJ, ek, g2, am, el int32
	var g3, em, cK, cL, g4, g5, g6, en, eo, ep, eq, cM, an, bb, er, es int32
	var g7, g8, et, g9, ha, eu, cN, cO, hb, hc, hd, ev, ew, ex, he, ey int32
	var hf, hg, bY, ez, aX, bl, hh, hi, cP, cQ, bZ, aY, hj, eA, hk, hl int32
	var eB, bc, hm, bm, hn, ho, hp, hq, eC, hr, hs, ht, hu, eD, hv, eE int32
	var hw, hx, eF, eG, hy, hz, b0, eH, eI, eJ, z, eK, eL, hA, cR, hB int32
	var b1, b2, hC, aZ, eM, hD, eN, cS, hE, hF, hG, hH, eO, hI, D, hJ int32
	var eP, eQ, eR, hK, eS, bn, bo, cT, eT, hL, eU, eV, hM, hN, eW, hO int32
	var hP, hQ, hR, hS, eX, bp, hT, hU, hV, hW, bq, br, hX, hY, hZ, h0 int32
	var eY, eZ, A, e0, e1, h1, h2, h3, cU, h4, b3, b4, h5, a0, e2, h6 int32
	var e3, cV, h7, h8, h9, ia, cW, ib, e4, cX, a1, b5, e5, e6, bd, b6 int32
	var e7, e8, e9, cY, fa, cZ, fb, fc, bs, ic, c0, id, b7, b8, ie, a2 int32
	var fd, ig, fe, c1, ih, ii, ij, ik, il, ff, be, bt, bu, bv, bw, v int32
	var c2, c3, x, c, a3, bx, c4, by, b9, ao, bf, ca, c5, c6, c7, cb int32
	var im, in, fg, cc, fh, fi, io, c8, c9, fj, fk, bz, fl, fm, cd, bA int32
	var fn, bB, bg, y, ip, iq, ir, fo, is, da, it, iu, iv, fp, iw, a4 int32
	var fq, ix, iy, iz, fr, fs, iA, ft, ce, iB, iC, fu, iD, iE, fv, iF int32
	var iG, C, db, cf, cg, iH, fw, fx, iI, fy, fz, ch, iJ, fA, fB, B int32
	var fC, fD, iK, dc, iL, ci, cj, iM, a5, fE, iN, fF, dd, iO, iP, iQ int32
	var iR, de, iS, fG, df, fH, fI, iT, iU, iV, iW, iX, iY, iZ, i0, i1 int32
	var dg, fJ, dh, fK, bC, fL, fM, fN, i2, i3, di, i4, ck, cl, i5, a6 int32
	var fO, i6, fP, dj, i7, i8, i9, ja, jb, fQ, fR, cm, fS, jc, jd, je int32
	var fT, cn, fU, jf, jg, jh, fV, co, dk, dl, dm, fW, fX, dn, do, fY int32
	var fZ, ji, jj, bD, bE, bF, bG, bH, bI, f0, dp, f1, jk, f2, f3, jl int32
	var jm, f4, dq, f5, f6, f7, f8, jn, f9, jo, dr, ga, gb, gc, gd, ge int32
	var gf, jp, a7, ds, gg, gh, ap int32
	var jq, jr, js, jt, ju, bJ, bK, d, e, f, g, h, i, j, N, aq int64
	var O, cp, gi, P, ar, gj, Q, as, E, R, cq, at, cr, gk, S, au int64
	var gl, T, av, F, aw, U, ax, V, ay, G, az, W, aA, X, aB, H int64
	var aC, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, gm, gn, gp, gq, gr int64
	var gs, gt, gu, jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR int64
	var jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, gv, gw, gx int64
	var gy, j5, j6, j7, j8, j9, ka, kb, kc, kd, dt, ke, kf, kg, kh, ki int64
	var kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw, kx, ky int64
	var kz, kA, kB, kC, kD, kE, kF, kG, kH, kI, gz, kJ, bL, bM, k, l int64
	var n, o, p, q, r, Y, aD, Z, cs, gA, aa, aE, gB, ab, aF, I int64
	var ac, ct, aG, cu, gC, ad, aH, gD, ae, aI, J, aJ, af, aK, ag, aL int64
	var K, aM, ah, aN, ai, aO, L, aP, kK, kL, kM, kN, kO, kP, kQ, kR int64
	var kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7 int64
	var k8, k9, la, lb, lc, ld, le int64
	_, _, _ = iA, je, jh
	bN = 0
	gE = m.G0
	s = gE - 448
	m.G0 = s
	gF = *(*int32)(unsafe.Add(a, uint32(l2)))
	if gF == -2147483641 {
		goto Y
	}
	cv = m.Env.Malloc(m, int32(72))
	a = m.M
	if cv == 0 {
		goto Z
	}
	du = s + 376
	Fn2183(m, du, l2)
	a = m.M
	dv = s + 80
	Fn2184(m, dv, du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+136)) = -1
	bh = m.G1
	jq = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(s)+96)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(s)+104)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(s)+112)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(s)+120)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(s)+128)) = ju
	base.MemoryCopy(m, cv, dv, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cv
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	ap = s
a:
	m.G0 = ap + 448
	return
j:
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+18)))
	if dI == 2 {
		goto aa
	}
	cz = dI
ab:
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+31)))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+17)))
	if dJ == 2 {
		goto ac
	}
	cA = dJ
ad:
	if cA&3 == 2 {
		goto y
	}
	dK = 1
	if cA&dK != 0 {
		goto y
	}
	if cz&1 != 0 {
		bQ = dK
		goto z
	}
	bP = m.Env.Malloc(m, int32(8))
	a = m.M
	if bP != 0 {
		goto ae
	}
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	Fn194(m, 1, a8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn194(m, 8, dx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	gJ = m.G1
	Fn167(m, gJ+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+12)))
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	cw = m.Env.PyDict_New(m)
	a = m.M
	if cw == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cw
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aj != 0 {
		goto ai
	}
	dz = 8
aj:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = dA
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = dz
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = aj
	dB = -1
	dC = 1
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+37)))
	if bO != 0 {
		goto ak
	}
	aQ = dA
	bi = dB
	a9 = dC
	bj = 0
	aR = bN
	ba = bN
	goto j
ai:
	dx = aj * 72
	dy = m.Env.Malloc(m, dx)
	a = m.M
	if dy == 0 {
		goto ag
	}
	dz = dy
	goto aj
ak:
	dD = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+16))
	if dE == 0 {
		aQ = 0
		bi = dB
		a9 = dC
		bj = bO
		aR = bN
		ba = bN
		goto j
	}
	dF = 1
	gH = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	dG = gH + dE<<5
	a8 = *(*int32)(unsafe.Add(a, uint32(dG+-24)))
	if a8 == 0 {
		cx = 0
		aQ = dF
		bi = cx
		a9 = cx
		bj = bO
		aR = cx
		ba = 1
		goto j
	}
	gI = *(*int32)(unsafe.Add(a, uint32(dG+-28)))
	cy = m.Env.Malloc(m, a8)
	a = m.M
	if cy == 0 {
		goto af
	}
	if a8 == 0 {
		goto al
	}
	base.MemoryCopy(m, cy, gI, a8)
al:
	dH = 0
	aQ = dF
	bi = dH
	a9 = dH
	bj = bO
	aR = a8
	ba = cy
	goto j
aa:
	cz = gK
	goto ab
p:
	Fn1268(m, a7+4)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(a7)))
	gg = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < gg {
		ap = a7
		goto a
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = gh
	if gh != 0 {
		ap = a7
		goto a
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
	ap = a7
	goto a
q:
	im = *(*int32)(unsafe.Add(a, uint32(x)))
	if im != 1 {
		goto am
	}
	in = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fg = in
an:
	*(*uint8)(unsafe.Add(a, uint32(x)+36)) = uint8(c6)
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = fg + c7
	cc = *(*int32)(unsafe.Add(a, uint32(x)+28))
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = c5
	if cc == 0 {
		goto r
	}
	fh = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < fh {
		goto r
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = fi
	if fi != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
r:
	io = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if io == 0 {
		goto ao
	}
	kD = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = kI
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = ao
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = bf
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = ao
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = c4
	c8 = *(*int32)(unsafe.Add(a, uint32(c2)+24))
	c9 = c8 + 8
	if c8 != 0 {
		goto ap
	}
	fj = 0
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = fj
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = c + 4
	*(*uint8)(unsafe.Add(a, uint32(c)+169)) = uint8(b9)
	*(*uint8)(unsafe.Add(a, uint32(c)+168)) = uint8(ca)
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = cb
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = a3
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = c
	fk = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(fk)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+16))
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = fm
	if fl == fm {
		goto d
	}
	cd = fl << 5
	bA = c + 96
	switch ca & 255 {
	case 0:
		goto ar
	case 1:
		goto as
	case 2:
		goto at
	default:
	}
	cn = bz + 4
	fU = cd
au:
	jf = *(*int32)(unsafe.Add(a, uint32(cn)))
	jg = *(*int32)(unsafe.Add(a, uint32(cn+4)))
	jh = Fn1968(m, bA, jf, jg)
	a = m.M
	fV = fU + -32
	if fV != 0 {
		cn = cn + 32
		fU = fV
		goto au
	}
d:
	Fn1973(m, c+80)
	a = m.M
av:
	jn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if jn == 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	f9 = v + 4
	lb = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(f9))) = lb
	jo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(f9)+8)) = jo
A:
	dr = *(*int32)(unsafe.Add(a, uint32(c)))
	ga = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < ga {
		ap = c
		goto a
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = gb
	if gb != 0 {
		ap = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
	ap = c
	goto a
e:
	if base.B2i32(bv == 0)|(bt^1)|bu != 0 {
		a7 = be
		goto p
	}
	m.Env.Free(m, bw)
	a = m.M
	a7 = be
	goto p
B:
	dS = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741824 <= dS {
		dT = bS
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = dS + 1
	gV = *(*int32)(unsafe.Add(a, uint32(s)))
	dT = gV
ax:
	dU = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = dT
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+36)))
	cC = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+36)) = uint8(cC)
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aj == cC {
		v = l0
		c2 = l1
		c3 = l2
		x = l3
		c = s
		a3 = aj
		bx = aQ
		c4 = bi
		by = a9
		b9 = bj
		ao = aR
		bf = ba
		ca = bR
		c5 = dU
		c6 = dV
		c7 = cC
		cb = bT
		goto q
	}
	dW = 1
	dX = 0
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	dZ = 4
	d0 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	t = l0
	d1 = l1
	cD = l2
	w = l3
	b = s
	d2 = aj
	aT = aQ
	d3 = bi
	aU = a9
	cE = bj
	ak = aR
	aV = ba
	d4 = bQ
	d5 = bR
	cF = dU
	cG = dV
	aW = dX
	d6 = bT
	d7 = bT + aj*76
	d8 = bQ & dW
	gW = aQ & base.B2i32(aR == dX)
	gX = dY
	gY = base.B2i32(uint32(dW) < uint32(bQ)) & dY
	al = s + 208
	gZ = s + 304 | dZ
	d9 = s + 436
	g0 = s + 200 | dZ
	ea = s + 136
	bk = s + 96
	bU = s + 88
	eb = d0
	ec = d0 + 12
	u = bT
C:
	bV = u + 76
	cH = *(*int32)(unsafe.Add(a, uint32(u)+28))
	if uint32(cH) < 2 {
		goto ay
	}
	ed = u + 32
	ee = 0
	ef = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eg = base.B2i32(d8 == ee) & base.B2i32(ef != ee)
	if uint32(d4) < 2 {
		aX = ed
		bl = eg
		goto k
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cI = ef
	bW = ed
	bX = eg
	cJ = g1
az:
	if cI == 0 {
		aX = bW
		bl = bX
		goto k
	}
	ek = *(*int32)(unsafe.Add(a, uint32(eb+16)))
	if ek == 0 {
		aX = bW
		bl = bX
		goto k
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(ec)))
	am = cJ
aA:
	el = am + 24
	g3 = *(*int32)(unsafe.Add(a, uint32(am)+16))
	em = *(*int32)(unsafe.Add(a, uint32(am)+20))
	cK = ek << 5
aB:
	cL = g2 + cK
	g4 = *(*int32)(unsafe.Add(a, uint32(cL+-24)))
	if g4 != em {
		goto aC
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(cL+-28)))
	g6 = m.Env.Memcmp(m, g5, g3, em)
	a = m.M
	if g6 == 0 {
		goto aD
	}
aC:
	en = cK + -32
	if en != 0 {
		cK = en
		goto aB
	}
b:
	if el != cJ+cI*24 {
		am = el
		goto aA
	}
	aX = bW
	bl = bX
k:
	if bl != 0 {
		goto D
	}
	hh = *(*int32)(unsafe.Add(a, uint32(ec)))
	hi = *(*int32)(unsafe.Add(a, uint32(eb+16)))
	Fn2185(m, b+80, aX, hh, hi)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cQ != -1 {
		goto aE
	}
	if cP == 0 {
		goto D
	}
	jB = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = jE
	bZ = cP
	aY = aX
E:
	gm = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gq
	*(*int64)(unsafe.Add(a, uint32(al))) = gm
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = gn
	*(*int64)(unsafe.Add(a, uint32(al)+16)) = gp
	*(*int64)(unsafe.Add(a, uint32(al)+24)) = gq
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = -1
	hj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if hj == 0 {
		goto aF
	}
	eA = 16
	hk = *(*int32)(unsafe.Add(a, uint32(aY+eA)))
	hl = *(*int32)(unsafe.Add(a, uint32(aY+20)))
	Fn1960(m, b+eA, hk, hl)
	a = m.M
aF:
	eB = 0
	if aU != 0 {
		bn = eB
		bo = eB
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(aY+20)))
	if bc == 0 {
		goto aG
	}
	hm = *(*int32)(unsafe.Add(a, uint32(aY+16)))
	bm = m.Env.Malloc(m, bc)
	a = m.M
	if bm != 0 {
		goto aH
	}
	Fn194(m, 1, bc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 0
	bS = cw
	goto B
ae:
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = 73
	dP = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(dP)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bP
	dQ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = dQ
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(dP)
	*(*int32)(unsafe.Add(a, uint32(l0))) = dQ
	dR = m.G1
	*(*int32)(unsafe.Add(a, uint32(bP))) = dR + 53106
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = dR + 493680
	be = s
	bt = aQ
	bu = a9
	bv = aR
	bw = ba
	goto e
z:
	if dw == 255 {
		goto aJ
	}
	bR = dw
aK:
	if bR&255 == 2 {
		goto aI
	}
	gM = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[32])))
	if dM != 0 {
		cB = dM
		goto aL
	}
	gN = Fn267(m)
	a = m.M
	cB = gN
aL:
	gO = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	gQ = *(*int32)(unsafe.Add(a, uint32(cB)))
	dN = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[33])))
	if dN != 0 {
		aS = dN
		goto aM
	}
	gR = Fn268(m)
	a = m.M
	aS = gR
aM:
	gS = *(*int32)(unsafe.Add(a, uint32(gP)+12))
	gT = m.T0[gS].(func(*base.Module, int32) int32)(m, gQ)
	a = m.M
	dO = 8
	bJ = *(*int64)(unsafe.Add(a, uint32(aS+dO)))
	bK = bJ ^ base.I64_extend_i32_u(gT)
	d = 56
	e = 65280
	f = 40
	g = 16711680
	h = 24
	i = 4278190080
	j = 8
	N = -6364136223846793006
	aq = (bK<<(uint(d)%64) | bK&e<<(uint(f)%64) | (bK&g<<(uint(h)%64) | bK&i<<(uint(j)%64)) | (int64(uint64(bJ)>>(uint(j)%64))&i | int64(uint64(bJ)>>(uint(h)%64))&g | (int64(uint64(bJ)>>(uint(f)%64))&e | int64(uint64(bJ)>>(uint(d)%64))))) * N
	O = 3278503208170049880
	cp = aq<<(uint(d)%64) | aq&e<<(uint(f)%64) | (aq&g<<(uint(h)%64) | aq&i<<(uint(j)%64)) | (int64(uint64(aq)>>(uint(j)%64))&i | int64(uint64(aq)>>(uint(h)%64))&g | (int64(uint64(aq)>>(uint(f)%64))&e | int64(uint64(aq)>>(uint(d)%64)))) ^ bK*O
	gi = *(*int64)(unsafe.Add(a, uint32(aS)+56))
	P = cp ^ gi
	ar = (P<<(uint(d)%64) | P&e<<(uint(f)%64) | (P&g<<(uint(h)%64) | P&i<<(uint(j)%64)) | (int64(uint64(P)>>(uint(j)%64))&i | int64(uint64(P)>>(uint(h)%64))&g | (int64(uint64(P)>>(uint(f)%64))&e | int64(uint64(P)>>(uint(d)%64))))) * N
	gj = *(*int64)(unsafe.Add(a, uint32(aS)+32))
	Q = P*O ^ (ar<<(uint(d)%64) | ar&e<<(uint(f)%64) | (ar&g<<(uint(h)%64) | ar&i<<(uint(j)%64)) | (int64(uint64(ar)>>(uint(j)%64))&i | int64(uint64(ar)>>(uint(h)%64))&g | (int64(uint64(ar)>>(uint(f)%64))&e | int64(uint64(ar)>>(uint(d)%64))))) ^ gj
	as = (Q<<(uint(d)%64) | Q&e<<(uint(f)%64) | (Q&g<<(uint(h)%64) | Q&i<<(uint(j)%64)) | (int64(uint64(Q)>>(uint(j)%64))&i | int64(uint64(Q)>>(uint(h)%64))&g | (int64(uint64(Q)>>(uint(f)%64))&e | int64(uint64(Q)>>(uint(d)%64))))) * N
	E = as<<(uint(d)%64) | as&e<<(uint(f)%64) | (as&g<<(uint(h)%64) | as&i<<(uint(j)%64)) | (int64(uint64(as)>>(uint(j)%64))&i | int64(uint64(as)>>(uint(h)%64))&g | (int64(uint64(as)>>(uint(f)%64))&e | int64(uint64(as)>>(uint(d)%64)))) ^ Q*O
	R = *(*int64)(unsafe.Add(a, uint32(aS)))
	cq = R ^ -1
	at = (E<<(uint(d)%64) | E&e<<(uint(f)%64) | (E&g<<(uint(h)%64) | E&i<<(uint(j)%64)) | (int64(uint64(E)>>(uint(j)%64))&i | int64(uint64(E)>>(uint(h)%64))&g | (int64(uint64(E)>>(uint(f)%64))&e | int64(uint64(E)>>(uint(d)%64))))) * cq
	cr = R<<(uint(d)%64) | R&e<<(uint(f)%64) | (R&g<<(uint(h)%64) | R&i<<(uint(j)%64)) | (int64(uint64(R)>>(uint(j)%64))&i | int64(uint64(R)>>(uint(h)%64))&g | (int64(uint64(R)>>(uint(f)%64))&e | int64(uint64(R)>>(uint(d)%64))))
	*(*int64)(unsafe.Add(a, uint32(s)+120)) = base.I64_rotl(at<<(uint(d)%64)|at&e<<(uint(f)%64)|(at&g<<(uint(h)%64)|at&i<<(uint(j)%64))|(int64(uint64(at)>>(uint(j)%64))&i|int64(uint64(at)>>(uint(h)%64))&g|(int64(uint64(at)>>(uint(f)%64))&e|int64(uint64(at)>>(uint(d)%64))))^E*cr, E)
	gk = *(*int64)(unsafe.Add(a, uint32(aS)+48))
	S = cp ^ gk
	au = (S<<(uint(d)%64) | S&e<<(uint(f)%64) | (S&g<<(uint(h)%64) | S&i<<(uint(j)%64)) | (int64(uint64(S)>>(uint(j)%64))&i | int64(uint64(S)>>(uint(h)%64))&g | (int64(uint64(S)>>(uint(f)%64))&e | int64(uint64(S)>>(uint(d)%64))))) * N
	gl = *(*int64)(unsafe.Add(a, uint32(aS)+40))
	T = S*O ^ (au<<(uint(d)%64) | au&e<<(uint(f)%64) | (au&g<<(uint(h)%64) | au&i<<(uint(j)%64)) | (int64(uint64(au)>>(uint(j)%64))&i | int64(uint64(au)>>(uint(h)%64))&g | (int64(uint64(au)>>(uint(f)%64))&e | int64(uint64(au)>>(uint(d)%64))))) ^ gl
	av = (T<<(uint(d)%64) | T&e<<(uint(f)%64) | (T&g<<(uint(h)%64) | T&i<<(uint(j)%64)) | (int64(uint64(T)>>(uint(j)%64))&i | int64(uint64(T)>>(uint(h)%64))&g | (int64(uint64(T)>>(uint(f)%64))&e | int64(uint64(T)>>(uint(d)%64))))) * N
	F = av<<(uint(d)%64) | av&e<<(uint(f)%64) | (av&g<<(uint(h)%64) | av&i<<(uint(j)%64)) | (int64(uint64(av)>>(uint(j)%64))&i | int64(uint64(av)>>(uint(h)%64))&g | (int64(uint64(av)>>(uint(f)%64))&e | int64(uint64(av)>>(uint(d)%64)))) ^ T*O
	aw = (F<<(uint(d)%64) | F&e<<(uint(f)%64) | (F&g<<(uint(h)%64) | F&i<<(uint(j)%64)) | (int64(uint64(F)>>(uint(j)%64))&i | int64(uint64(F)>>(uint(h)%64))&g | (int64(uint64(F)>>(uint(f)%64))&e | int64(uint64(F)>>(uint(d)%64))))) * cq
	*(*int64)(unsafe.Add(a, uint32(s)+112)) = base.I64_rotl(aw<<(uint(d)%64)|aw&e<<(uint(f)%64)|(aw&g<<(uint(h)%64)|aw&i<<(uint(j)%64))|(int64(uint64(aw)>>(uint(j)%64))&i|int64(uint64(aw)>>(uint(h)%64))&g|(int64(uint64(aw)>>(uint(f)%64))&e|int64(uint64(aw)>>(uint(d)%64))))^F*cr, F)
	U = cp ^ gl
	ax = (U<<(uint(d)%64) | U&e<<(uint(f)%64) | (U&g<<(uint(h)%64) | U&i<<(uint(j)%64)) | (int64(uint64(U)>>(uint(j)%64))&i | int64(uint64(U)>>(uint(h)%64))&g | (int64(uint64(U)>>(uint(f)%64))&e | int64(uint64(U)>>(uint(d)%64))))) * N
	V = gi ^ (U*O ^ (ax<<(uint(d)%64) | ax&e<<(uint(f)%64) | (ax&g<<(uint(h)%64) | ax&i<<(uint(j)%64)) | (int64(uint64(ax)>>(uint(j)%64))&i | int64(uint64(ax)>>(uint(h)%64))&g | (int64(uint64(ax)>>(uint(f)%64))&e | int64(uint64(ax)>>(uint(d)%64))))))
	ay = (V<<(uint(d)%64) | V&e<<(uint(f)%64) | (V&g<<(uint(h)%64) | V&i<<(uint(j)%64)) | (int64(uint64(V)>>(uint(j)%64))&i | int64(uint64(V)>>(uint(h)%64))&g | (int64(uint64(V)>>(uint(f)%64))&e | int64(uint64(V)>>(uint(d)%64))))) * N
	G = ay<<(uint(d)%64) | ay&e<<(uint(f)%64) | (ay&g<<(uint(h)%64) | ay&i<<(uint(j)%64)) | (int64(uint64(ay)>>(uint(j)%64))&i | int64(uint64(ay)>>(uint(h)%64))&g | (int64(uint64(ay)>>(uint(f)%64))&e | int64(uint64(ay)>>(uint(d)%64)))) ^ V*O
	az = (G<<(uint(d)%64) | G&e<<(uint(f)%64) | (G&g<<(uint(h)%64) | G&i<<(uint(j)%64)) | (int64(uint64(G)>>(uint(j)%64))&i | int64(uint64(G)>>(uint(h)%64))&g | (int64(uint64(G)>>(uint(f)%64))&e | int64(uint64(G)>>(uint(d)%64))))) * cq
	*(*int64)(unsafe.Add(a, uint32(s)+104)) = base.I64_rotl(az<<(uint(d)%64)|az&e<<(uint(f)%64)|(az&g<<(uint(h)%64)|az&i<<(uint(j)%64))|(int64(uint64(az)>>(uint(j)%64))&i|int64(uint64(az)>>(uint(h)%64))&g|(int64(uint64(az)>>(uint(f)%64))&e|int64(uint64(az)>>(uint(d)%64))))^G*cr, G)
	W = cp ^ gj
	aA = (W<<(uint(d)%64) | W&e<<(uint(f)%64) | (W&g<<(uint(h)%64) | W&i<<(uint(j)%64)) | (int64(uint64(W)>>(uint(j)%64))&i | int64(uint64(W)>>(uint(h)%64))&g | (int64(uint64(W)>>(uint(f)%64))&e | int64(uint64(W)>>(uint(d)%64))))) * N
	X = gk ^ (W*O ^ (aA<<(uint(d)%64) | aA&e<<(uint(f)%64) | (aA&g<<(uint(h)%64) | aA&i<<(uint(j)%64)) | (int64(uint64(aA)>>(uint(j)%64))&i | int64(uint64(aA)>>(uint(h)%64))&g | (int64(uint64(aA)>>(uint(f)%64))&e | int64(uint64(aA)>>(uint(d)%64))))))
	aB = (X<<(uint(d)%64) | X&e<<(uint(f)%64) | (X&g<<(uint(h)%64) | X&i<<(uint(j)%64)) | (int64(uint64(X)>>(uint(j)%64))&i | int64(uint64(X)>>(uint(h)%64))&g | (int64(uint64(X)>>(uint(f)%64))&e | int64(uint64(X)>>(uint(d)%64))))) * N
	H = aB<<(uint(d)%64) | aB&e<<(uint(f)%64) | (aB&g<<(uint(h)%64) | aB&i<<(uint(j)%64)) | (int64(uint64(aB)>>(uint(j)%64))&i | int64(uint64(aB)>>(uint(h)%64))&g | (int64(uint64(aB)>>(uint(f)%64))&e | int64(uint64(aB)>>(uint(d)%64)))) ^ X*O
	aC = (H<<(uint(d)%64) | H&e<<(uint(f)%64) | (H&g<<(uint(h)%64) | H&i<<(uint(j)%64)) | (int64(uint64(H)>>(uint(j)%64))&i | int64(uint64(H)>>(uint(h)%64))&g | (int64(uint64(H)>>(uint(f)%64))&e | int64(uint64(H)>>(uint(d)%64))))) * cq
	*(*int64)(unsafe.Add(a, uint32(s)+96)) = base.I64_rotl(aC<<(uint(d)%64)|aC&e<<(uint(f)%64)|(aC&g<<(uint(h)%64)|aC&i<<(uint(j)%64))|(int64(uint64(aC)>>(uint(j)%64))&i|int64(uint64(aC)>>(uint(h)%64))&g|(int64(uint64(aC)>>(uint(f)%64))&e|int64(uint64(aC)>>(uint(d)%64))))^H*cr, H)
	Fn293(m, s+80, dO, aj)
	a = m.M
	jv = *(*int64)(unsafe.Add(a, uint32(s)+120))
	*(*int64)(unsafe.Add(a, uint32(s)+56)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(s)+112))
	*(*int64)(unsafe.Add(a, uint32(s)+48)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(s)+104))
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(s)+96))
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(s)+88))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(s)+80))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = jA
	gU = *(*int32)(unsafe.Add(a, uint32(s)))
	bS = gU
	goto B
y:
	if cz&1 != 0 {
		goto aN
	}
	dL = 2
aO:
	bQ = dL
	goto z
ac:
	cA = gL
	goto ad
aN:
	dL = 3
	goto aO
aJ:
	bR = gG
	goto aK
g:
	if bV != d7 {
		u = bV
		goto C
	}
	v = t
	c2 = d1
	c3 = cD
	x = w
	c = b
	a3 = d2
	bx = aT
	c4 = d3
	by = aU
	b9 = cE
	ao = ak
	bf = aV
	ca = d5
	c5 = cF
	c6 = cG
	c7 = aW
	cb = d6
	goto q
F:
	Fn1966(m, b+200, fb)
	a = m.M
	fc = b + 304
	Fn2183(m, fc, cD)
	a = m.M
	bs = m.G1
	Fn2184(m, b+80, fc)
	a = m.M
	kx = *(*int64)(unsafe.Add(a, uint32(bs)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(bk)+32)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(bs)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(bk)+24)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(bs)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(bk)+16)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(bs)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(bk)+8)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(bs)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(bk))) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(ea))) = kC
	ic = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(ea)+8)) = ic
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	id = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c0 != id {
		goto G
	}
	b7 = 4
	b8 = b + b7
	ie = m.G0
	a2 = ie - 16
	m.G0 = a2
	fd = *(*int32)(unsafe.Add(a, uint32(b8)))
	ig = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	fe = fd << 1
	if uint32(b7) < uint32(fe) {
		goto aP
	}
	c1 = b7
aQ:
	Fn259(m, a2+b7, fd, ig, c1, 8, 72)
	a = m.M
	ih = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if ih != 1 {
		goto aR
	}
	ii = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	ij = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	Fn257(m, ii, ij)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	fb = aX
	goto F
s:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cZ
	Fn1887(m, b+304)
	a = m.M
	goto g
aS:
	cZ = z + 72
	goto s
l:
	*(*uint8)(unsafe.Add(a, uint32(w)+36)) = uint8(cG)
	b6 = *(*int32)(unsafe.Add(a, uint32(w)+28))
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = cF
	if b6 == 0 {
		goto t
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < e7 {
		goto t
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = e8
	if e8 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
t:
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e9 == 0 {
		be = b
		bt = aT
		bu = aU
		bv = ak
		bw = aV
		goto e
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cY == 0 {
		be = b
		bt = aT
		bu = aU
		bv = ak
		bw = aV
		goto e
	}
	fa = cY << 3
	if fa+cY == -17 {
		be = b
		bt = aT
		bu = aU
		bv = ak
		bw = aV
		goto e
	}
	m.Env.Free(m, e9-fa+-8)
	a = m.M
	be = b
	bt = aT
	bu = aU
	bv = ak
	bw = aV
	goto e
h:
	if bV != d7 {
		aW = bd
		u = bV
		goto C
	}
	v = t
	c2 = d1
	c3 = cD
	x = w
	c = b
	a3 = d2
	bx = aT
	c4 = d3
	by = aU
	b9 = cE
	ao = ak
	bf = aV
	ca = d5
	c5 = cF
	c6 = cG
	c7 = bd
	cb = d6
	goto q
m:
	b5 = *(*int32)(unsafe.Add(a, uint32(w)+24))
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = eV
	if b5 == 0 {
		bd = a1
		goto h
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < e5 {
		bd = a1
		goto h
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = e6
	if e6 != 0 {
		bd = a1
		goto h
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	bd = a1
	goto h
I:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hT
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bp
	eY = eX * 72
	eZ = bp + eY
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = eZ
	if eX == 0 {
		cX = bp
		goto u
	}
	A = bp
	e0 = eY
aT:
	e1 = *(*int32)(unsafe.Add(a, uint32(A+56)))
	if e1 == -2 {
		goto aU
	}
	kp = *(*int64)(unsafe.Add(a, uint32(A+60)))
	*(*int64)(unsafe.Add(a, uint32(d9))) = kp
	h1 = *(*int32)(unsafe.Add(a, uint32(A+68)))
	*(*int32)(unsafe.Add(a, uint32(d9)+8)) = h1
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = e1
	kq = *(*int64)(unsafe.Add(a, uint32(A)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(A)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(A)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = kw
	h2 = *(*int32)(unsafe.Add(a, uint32(u)+60))
	h3 = *(*int32)(unsafe.Add(a, uint32(u)+64))
	Fn1963(m, b+80, aY, b+376, gX&1, h2, h3)
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cU != h4 {
		goto J
	}
	b3 = 4
	b4 = b + b3
	h5 = m.G0
	a0 = h5 - 16
	m.G0 = a0
	e2 = *(*int32)(unsafe.Add(a, uint32(b4)))
	h6 = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	e3 = e2 << 1
	if uint32(b3) < uint32(e3) {
		goto aV
	}
	cV = b3
aW:
	Fn259(m, a0+b3, e2, h6, cV, 8, 72)
	a = m.M
	h7 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if h7 != 1 {
		goto aX
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	h9 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	Fn257(m, h8, h9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	dt = *(*int64)(unsafe.Add(a, uint32(bU)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dt
	ke = *(*int64)(unsafe.Add(a, uint32(bU)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(bU)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(bU)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = kg
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cQ
	*(*int64)(unsafe.Add(a, uint32(al))) = dt
	kh = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(al)+16)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(al)+24)) = kj
	if cQ == 0 {
		goto aY
	}
	kk = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(t))) = ko
	goto l
f:
	*(*uint8)(unsafe.Add(a, uint32(w)+37)) = uint8(bn)
	cT = *(*int32)(unsafe.Add(a, uint32(u)+56))
	eT = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < eT {
		eU = cT
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = eT + 1
	hL = *(*int32)(unsafe.Add(a, uint32(u)+56))
	eU = hL
aZ:
	eV = *(*int32)(unsafe.Add(a, uint32(w)+24))
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = eU
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eV
	hM = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hM + 297
	hN = *(*int32)(unsafe.Add(a, uint32(u)+68))
	Fn1873(m, b+304, hN+8, bZ, w)
	a = m.M
	eW = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if eW == -1 {
		goto a0
	}
	hO = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+36)) = uint8(hO)
	switch eW {
	case 0:
		goto a1
	default:
	case 2:
		goto a2
	}
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(t))) = kd
a3:
	Fn1964(m, b+68)
	a = m.M
	goto l
K:
	bn = cE
	bo = 1
	goto f
aH:
	if bc == 0 {
		goto a4
	}
	base.MemoryCopy(m, bm, hm, bc)
a4:
	if aT&base.B2i32(bc == ak) != 0 {
		goto a5
	}
	m.Env.Free(m, bm)
	a = m.M
	eR = 0
	bn = eR
	bo = eR
	goto f
aG:
	eQ = 0
	if gW != 0 {
		goto K
	}
	bn = eQ
	bo = eQ
	goto f
D:
	hn = *(*int32)(unsafe.Add(a, uint32(u)+68))
	ho = *(*int32)(unsafe.Add(a, uint32(u)+60))
	hp = *(*int32)(unsafe.Add(a, uint32(u)+64))
	Fn1965(m, b+376, hn+8, ho, hp, w)
	a = m.M
	hq = *(*int32)(unsafe.Add(a, uint32(b)+376))
	switch hq + 1 {
	case 0:
		goto a6
	case 1:
		goto a7
	default:
	case 3:
		goto a8
	}
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(t)+32)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(t))) = j3
	goto l
ay:
	eh = u + 32
	ei = 0
	ej = base.B2i32(d8 == ei) & base.B2i32(cH != ei)
	if uint32(d4) < 2 {
		aX = eh
		bl = ej
		goto k
	}
	cI = cH
	bW = eh
	bX = ej
	cJ = u + 4
	goto az
aD:
	eo = cL + -16
	ep = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if ep == 0 {
		bZ = eo
		aY = am
		goto E
	}
	eq = *(*int32)(unsafe.Add(a, uint32(am)+4))
	cM = eo
	an = eq
a9:
	bb = *(*int32)(unsafe.Add(a, uint32(cM+4)))
	er = *(*int32)(unsafe.Add(a, uint32(cM)))
	if er < 0 {
		goto ba
	}
	es = 3
bb:
	switch es + -6 {
	case 0:
		goto bc
	case 1:
		goto bd
	default:
		goto b
	}
be:
	bZ = bY
	aY = am
	goto E
v:
	ez = an + 16
	if ez != eq+ep<<4 {
		cM = bY
		an = ez
		goto a9
	}
	goto be
bf:
	ey = *(*int32)(unsafe.Add(a, uint32(an)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	if uint32(hf) <= uint32(ey) {
		goto b
	}
	hg = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	bY = hg + ey<<4
	goto v
bg:
	ew = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	if uint32(ex) <= uint32(ew+-1) {
		goto b
	}
	he = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	bY = he + (ex-ew)<<4
	goto v
bd:
	g8 = *(*int32)(unsafe.Add(a, uint32(an)))
	if g8 != 0 {
		goto b
	}
	et = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	if et == 0 {
		goto b
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	ha = *(*int32)(unsafe.Add(a, uint32(an)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(an)+12))
	cN = et << 5
bh:
	cO = g9 + cN
	hb = *(*int32)(unsafe.Add(a, uint32(cO+-24)))
	if hb != eu {
		goto bi
	}
	hc = *(*int32)(unsafe.Add(a, uint32(cO+-28)))
	hd = m.Env.Memcmp(m, hc, ha, eu)
	a = m.M
	if hd == 0 {
		goto bj
	}
bi:
	ev = cN + -32
	if ev != 0 {
		cN = ev
		goto bh
	}
	goto b
bc:
	g7 = *(*int32)(unsafe.Add(a, uint32(an)))
	switch g7 {
	default:
		goto b
	case 1:
		goto bf
	case 2:
		goto bg
	}
ba:
	es = er ^ -2147483648
	goto bb
bj:
	bY = cO + -16
	goto v
a8:
	Fn1261(m, b+376)
	a = m.M
	goto g
a7:
	hy = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+36)) = uint8(hy)
	hz = *(*int32)(unsafe.Add(a, uint32(b)+380))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+384))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+388))
	eI = eH * 72
	eJ = b0 + eI
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = hz
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = b0
	if eH == 0 {
		cZ = b0
		goto s
	}
	z = b0
	eK = eI
bk:
	eL = *(*int32)(unsafe.Add(a, uint32(z+56)))
	if eL == -2 {
		goto aS
	}
	jJ = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(z)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(z)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(z)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(z+60)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = jQ
	hA = *(*int32)(unsafe.Add(a, uint32(z+68)))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = hA
	cR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	hB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cR != hB {
		goto L
	}
	b1 = 4
	b2 = b + b1
	hC = m.G0
	aZ = hC - 16
	m.G0 = aZ
	eM = *(*int32)(unsafe.Add(a, uint32(b2)))
	hD = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	eN = eM << 1
	if uint32(b1) < uint32(eN) {
		goto bl
	}
	cS = b1
bm:
	Fn259(m, aZ+b1, eM, hD, cS, 8, 72)
	a = m.M
	hE = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if hE != 1 {
		goto bn
	}
	hF = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	hG = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	Fn257(m, hF, hG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	eC = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if eC == 0 {
		goto bo
	}
	hr = *(*int32)(unsafe.Add(a, uint32(b)))
	hs = *(*int32)(unsafe.Add(a, uint32(u)+56))
	Fn579(m, b+80, hr, hs, eC)
	a = m.M
	ht = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ht == 0 {
		goto g
	}
	gr = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gu
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = gu
	jF = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = jF
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = gt
	jG = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(t)+12)) = jG
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = gs
	jH = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(t)+20)) = jH
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = gr
	jI = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(t)+28)) = jI
	hu = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(t)+36)) = hu
	goto l
bo:
	eD = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+36)) = uint8(eD)
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(u)+72)))
	if hv != eD {
		goto g
	}
	if gY == 0 {
		goto H
	}
	eE = *(*int32)(unsafe.Add(a, uint32(u)+28))
	if uint32(eE) < 2 {
		goto bp
	}
	hw = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hx = *(*int32)(unsafe.Add(a, uint32(u)+8))
	eF = hw
	eG = hx
bq:
	if eF == 0 {
		goto H
	}
	fb = eG
	goto F
bp:
	eF = eE
	eG = u + 4
	goto bq
br:
	cZ = eJ
	goto s
L:
	eO = 72
	hI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	D = hI + cR*eO
	jR = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(D)+32)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(D)+40)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(D)+48)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(D))) = jX
	*(*int32)(unsafe.Add(a, uint32(D)+56)) = eL
	jY = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(D)+60)) = jY
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(D)+68)) = hJ
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cR + 1
	eP = eK + -72
	if eP != 0 {
		z = z + eO
		eK = eP
		goto bk
	}
	goto br
bl:
	cS = eN
	goto bm
bn:
	hH = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	*(*int32)(unsafe.Add(a, uint32(b2))) = cS
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = hH
	m.G0 = aZ + 16
	goto L
a5:
	hK = m.Env.Memcmp(m, bm, aV, ak)
	a = m.M
	m.Env.Free(m, bm)
	a = m.M
	eS = 0
	if hK != 0 {
		bn = eS
		bo = eS
		goto f
	}
	goto K
a2:
	Fn1261(m, b+304)
	a = m.M
	a1 = aW
	goto m
a1:
	eX = *(*int32)(unsafe.Add(a, uint32(b)+316))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+312))
	hT = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if bo == 0 {
		goto I
	}
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(u)+72)))
	if hU != 0 {
		goto I
	}
	Fn1268(m, gZ)
	a = m.M
	a1 = aW
	goto m
a0:
	hP = *(*int32)(unsafe.Add(a, uint32(b)))
	hQ = *(*int32)(unsafe.Add(a, uint32(u)+56))
	hR = *(*int32)(unsafe.Add(a, uint32(b)+308))
	Fn579(m, b+80, hP, hQ, hR)
	a = m.M
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	if j4 == 1 {
		gv = *(*int64)(unsafe.Add(a, uint32(b)+112))
		*(*int64)(unsafe.Add(a, uint32(b)+400)) = gv
		gw = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(b)+392)) = gw
		gx = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(b)+384)) = gx
		gy = *(*int64)(unsafe.Add(a, uint32(b)+88))
		*(*int64)(unsafe.Add(a, uint32(b)+376)) = gy
		*(*int32)(unsafe.Add(a, uint32(t))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+84)) = gy
		j5 = *(*int64)(unsafe.Add(a, uint32(b)+80))
		*(*int64)(unsafe.Add(a, uint32(t)+4)) = j5
		*(*int64)(unsafe.Add(a, uint32(b)+92)) = gx
		j6 = *(*int64)(unsafe.Add(a, uint32(b)+88))
		*(*int64)(unsafe.Add(a, uint32(t)+12)) = j6
		*(*int64)(unsafe.Add(a, uint32(b)+100)) = gw
		j7 = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(t)+20)) = j7
		*(*int64)(unsafe.Add(a, uint32(b)+108)) = gv
		j8 = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(t)+28)) = j8
		hS = *(*int32)(unsafe.Add(a, uint32(b)+112))
		*(*int32)(unsafe.Add(a, uint32(t)+36)) = hS
		goto a3
	}
	a1 = aW + 1
	goto m
aY:
	hV = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[20])))
	if hW <= 0 {
		goto bs
	}
	bq = *(*int32)(unsafe.Add(a, uint32(u)+56))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < br {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = br + 1
	hX = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[20])))
	if 0 < hY {
		goto bt
	}
	Fn224(m, bq)
	a = m.M
n:
	Fn1268(m, g0)
	a = m.M
	bd = aW
	goto h
bs:
	hZ = m.G1
	h0 = m.G1
	Fn217(m, h0+206209, 145, hZ+518612)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	if br == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = br
	if br != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	goto n
u:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cX
	Fn1887(m, b+288)
	a = m.M
	a1 = aW
	goto m
aU:
	cX = A + 72
	goto u
bu:
	cX = eZ
	goto u
J:
	cW = 72
	ib = *(*int32)(unsafe.Add(a, uint32(b)+8))
	base.MemoryCopy(m, ib+cU*cW, b+80, cW)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cU + 1
	e4 = e0 + -72
	if e4 != 0 {
		A = A + cW
		e0 = e4
		goto aT
	}
	goto bu
aV:
	cV = e3
	goto aW
aX:
	ia = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	*(*int32)(unsafe.Add(a, uint32(b4))) = cV
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = ia
	m.G0 = a0 + 16
	goto J
G:
	il = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ff = 72
	base.MemoryCopy(m, il+c0*ff, b+80, ff)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c0 + 1
	goto g
aP:
	c1 = fe
	goto aQ
aR:
	ik = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	*(*int32)(unsafe.Add(a, uint32(b8))) = c1
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = ik
	m.G0 = a2 + 16
	goto G
am:
	*(*int32)(unsafe.Add(a, uint32(x))) = 1
	fg = 0
	goto an
w:
	Fn1268(m, c+4)
	a = m.M
	ap = c
	goto a
aw:
	jp = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = jp
	*(*int32)(unsafe.Add(a, uint32(v))) = -1
	goto w
M:
	lc = *(*int64)(unsafe.Add(a, uint32(c)+192))
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(c)+184))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(c)+176))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = le
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ge
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = gf
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = gd
	*(*int32)(unsafe.Add(a, uint32(v))) = gc
	a7 = c
	goto p
N:
	m.Env.Free(m, f4-f8+-8)
	a = m.M
	Fn1973(m, c+80)
	a = m.M
	if dq != -1 {
		gc = dq
		gd = f5
		ge = f6
		gf = f7
		goto M
	}
	goto av
ao:
	jk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if jk == 0 {
		goto bv
	}
	f2 = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = f2
	f3 = v + 4
	la = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(f3))) = la
	jl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(f3)+8)) = jl
	if base.B2i32(ao == f2)|(bx^1)|by != 0 {
		goto A
	}
	m.Env.Free(m, bf)
	a = m.M
	goto A
ap:
	fj = c9
	goto aq
o:
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+200))
	if f0 == 0 {
		goto O
	}
	dp = *(*int32)(unsafe.Add(a, uint32(c)+204))
	if dp == 0 {
		goto O
	}
	f1 = dp << 3
	if f1+dp != -17 {
		f4 = f0
		dq = bF
		f5 = bG
		f6 = bH
		f7 = bI
		f8 = f1
		goto N
	}
O:
	Fn1973(m, c+80)
	a = m.M
	gc = bF
	gd = bG
	ge = bH
	gf = bI
	goto M
i:
	bF = 1
	bG = y
	bH = bD
	bI = bE
	goto o
bw:
	k7 = *(*int64)(unsafe.Add(a, uint32(c)+320))
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(c)+328))
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(c)+336))
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = k9
	ji = *(*int32)(unsafe.Add(a, uint32(c)+316))
	jj = *(*int32)(unsafe.Add(a, uint32(c)+312))
	bD = ji
	bE = jj
	goto i
bx:
	k4 = *(*int64)(unsafe.Add(a, uint32(c)+392))
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(c)+400))
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(c)+408))
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = k6
	dn = *(*int32)(unsafe.Add(a, uint32(c)+388))
	do = *(*int32)(unsafe.Add(a, uint32(c)+384))
	fY = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fY {
		bD = dn
		bE = do
		goto i
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fZ
	if fZ != 0 {
		bD = dn
		bE = do
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	bD = dn
	bE = do
	goto i
P:
	k1 = *(*int64)(unsafe.Add(a, uint32(c)+264))
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(c)+272))
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(c)+280))
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = k3
	dk = *(*int32)(unsafe.Add(a, uint32(c)+260))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+256))
	dm = *(*int32)(unsafe.Add(a, uint32(c)+252))
	fW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fW {
		bF = co
		bG = dm
		bH = dk
		bI = dl
		goto o
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fX
	if fX != 0 {
		bF = co
		bG = dm
		bH = dk
		bI = dl
		goto o
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	bF = co
	bG = dm
	bH = dk
	bI = dl
	goto o
by:
	Fn194(m, 1, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	cm = bz + 4
	fS = cd
bz:
	jc = *(*int32)(unsafe.Add(a, uint32(cm)))
	jd = *(*int32)(unsafe.Add(a, uint32(cm+4)))
	je = Fn1968(m, bA, jc, jd)
	a = m.M
	fT = fS + -32
	if fT != 0 {
		cm = cm + 32
		fS = fT
		goto bz
	}
	goto d
as:
	bC = bz + 16
	fL = cd
bA:
	fM = *(*int32)(unsafe.Add(a, uint32(bC+-12)))
	fN = *(*int32)(unsafe.Add(a, uint32(bC+-8)))
	i2 = Fn1968(m, bA, fM, fN)
	a = m.M
	if i2 != 0 {
		goto Q
	}
	i3 = m.G1
	Fn2188(m, c+376, i3+39856, bC, fM, fN)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if di != i4 {
		goto R
	}
	ck = 4
	cl = c + ck
	i5 = m.G0
	a6 = i5 - 16
	m.G0 = a6
	fO = *(*int32)(unsafe.Add(a, uint32(cl)))
	i6 = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	fP = fO << 1
	if uint32(ck) < uint32(fP) {
		goto bB
	}
	dj = ck
bC:
	Fn259(m, a6+ck, fO, i6, dj, 8, 72)
	a = m.M
	i7 = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	if i7 != 1 {
		goto bD
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	i9 = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	Fn257(m, i8, i9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	fn = c + 364
	bB = bz
bE:
	bg = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	y = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	ip = Fn1968(m, bA, bg, y)
	a = m.M
	if ip != 0 {
		goto c
	}
	iq = *(*int32)(unsafe.Add(a, uint32(c)+200))
	if iq != 0 {
		goto bF
	}
	ir = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[32])))
	if fo != 0 {
		da = fo
		goto bG
	}
	is = Fn267(m)
	a = m.M
	da = is
bG:
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(da)+4))
	iv = *(*int32)(unsafe.Add(a, uint32(da)))
	fp = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[33])))
	if fp != 0 {
		a4 = fp
		goto bH
	}
	iw = Fn268(m)
	a = m.M
	a4 = iw
bH:
	fq = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(iu)+12))
	iy = m.T0[ix].(func(*base.Module, int32) int32)(m, iv)
	a = m.M
	gz = *(*int64)(unsafe.Add(a, uint32(fq)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(c)+384)) = gz
	kJ = *(*int64)(unsafe.Add(a, uint32(fq)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(c)+376)) = kJ
	bL = *(*int64)(unsafe.Add(a, uint32(a4+8)))
	bM = bL ^ base.I64_extend_i32_u(iy)
	k = 56
	l = 65280
	n = 40
	o = 16711680
	p = 24
	q = 4278190080
	r = 8
	Y = -6364136223846793006
	aD = (bM<<(uint(k)%64) | bM&l<<(uint(n)%64) | (bM&o<<(uint(p)%64) | bM&q<<(uint(r)%64)) | (int64(uint64(bL)>>(uint(r)%64))&q | int64(uint64(bL)>>(uint(p)%64))&o | (int64(uint64(bL)>>(uint(n)%64))&l | int64(uint64(bL)>>(uint(k)%64))))) * Y
	Z = 3278503208170049880
	cs = aD<<(uint(k)%64) | aD&l<<(uint(n)%64) | (aD&o<<(uint(p)%64) | aD&q<<(uint(r)%64)) | (int64(uint64(aD)>>(uint(r)%64))&q | int64(uint64(aD)>>(uint(p)%64))&o | (int64(uint64(aD)>>(uint(n)%64))&l | int64(uint64(aD)>>(uint(k)%64)))) ^ bM*Z
	gA = *(*int64)(unsafe.Add(a, uint32(a4)+56))
	aa = cs ^ gA
	aE = (aa<<(uint(k)%64) | aa&l<<(uint(n)%64) | (aa&o<<(uint(p)%64) | aa&q<<(uint(r)%64)) | (int64(uint64(aa)>>(uint(r)%64))&q | int64(uint64(aa)>>(uint(p)%64))&o | (int64(uint64(aa)>>(uint(n)%64))&l | int64(uint64(aa)>>(uint(k)%64))))) * Y
	gB = *(*int64)(unsafe.Add(a, uint32(a4)+32))
	ab = aa*Z ^ (aE<<(uint(k)%64) | aE&l<<(uint(n)%64) | (aE&o<<(uint(p)%64) | aE&q<<(uint(r)%64)) | (int64(uint64(aE)>>(uint(r)%64))&q | int64(uint64(aE)>>(uint(p)%64))&o | (int64(uint64(aE)>>(uint(n)%64))&l | int64(uint64(aE)>>(uint(k)%64))))) ^ gB
	aF = (ab<<(uint(k)%64) | ab&l<<(uint(n)%64) | (ab&o<<(uint(p)%64) | ab&q<<(uint(r)%64)) | (int64(uint64(ab)>>(uint(r)%64))&q | int64(uint64(ab)>>(uint(p)%64))&o | (int64(uint64(ab)>>(uint(n)%64))&l | int64(uint64(ab)>>(uint(k)%64))))) * Y
	I = aF<<(uint(k)%64) | aF&l<<(uint(n)%64) | (aF&o<<(uint(p)%64) | aF&q<<(uint(r)%64)) | (int64(uint64(aF)>>(uint(r)%64))&q | int64(uint64(aF)>>(uint(p)%64))&o | (int64(uint64(aF)>>(uint(n)%64))&l | int64(uint64(aF)>>(uint(k)%64)))) ^ ab*Z
	ac = *(*int64)(unsafe.Add(a, uint32(a4)))
	ct = ac ^ -1
	aG = (I<<(uint(k)%64) | I&l<<(uint(n)%64) | (I&o<<(uint(p)%64) | I&q<<(uint(r)%64)) | (int64(uint64(I)>>(uint(r)%64))&q | int64(uint64(I)>>(uint(p)%64))&o | (int64(uint64(I)>>(uint(n)%64))&l | int64(uint64(I)>>(uint(k)%64))))) * ct
	cu = ac<<(uint(k)%64) | ac&l<<(uint(n)%64) | (ac&o<<(uint(p)%64) | ac&q<<(uint(r)%64)) | (int64(uint64(ac)>>(uint(r)%64))&q | int64(uint64(ac)>>(uint(p)%64))&o | (int64(uint64(ac)>>(uint(n)%64))&l | int64(uint64(ac)>>(uint(k)%64))))
	*(*int64)(unsafe.Add(a, uint32(c)+416)) = base.I64_rotl(aG<<(uint(k)%64)|aG&l<<(uint(n)%64)|(aG&o<<(uint(p)%64)|aG&q<<(uint(r)%64))|(int64(uint64(aG)>>(uint(r)%64))&q|int64(uint64(aG)>>(uint(p)%64))&o|(int64(uint64(aG)>>(uint(n)%64))&l|int64(uint64(aG)>>(uint(k)%64))))^I*cu, I)
	gC = *(*int64)(unsafe.Add(a, uint32(a4)+48))
	ad = cs ^ gC
	aH = (ad<<(uint(k)%64) | ad&l<<(uint(n)%64) | (ad&o<<(uint(p)%64) | ad&q<<(uint(r)%64)) | (int64(uint64(ad)>>(uint(r)%64))&q | int64(uint64(ad)>>(uint(p)%64))&o | (int64(uint64(ad)>>(uint(n)%64))&l | int64(uint64(ad)>>(uint(k)%64))))) * Y
	gD = *(*int64)(unsafe.Add(a, uint32(a4)+40))
	ae = ad*Z ^ (aH<<(uint(k)%64) | aH&l<<(uint(n)%64) | (aH&o<<(uint(p)%64) | aH&q<<(uint(r)%64)) | (int64(uint64(aH)>>(uint(r)%64))&q | int64(uint64(aH)>>(uint(p)%64))&o | (int64(uint64(aH)>>(uint(n)%64))&l | int64(uint64(aH)>>(uint(k)%64))))) ^ gD
	aI = (ae<<(uint(k)%64) | ae&l<<(uint(n)%64) | (ae&o<<(uint(p)%64) | ae&q<<(uint(r)%64)) | (int64(uint64(ae)>>(uint(r)%64))&q | int64(uint64(ae)>>(uint(p)%64))&o | (int64(uint64(ae)>>(uint(n)%64))&l | int64(uint64(ae)>>(uint(k)%64))))) * Y
	J = aI<<(uint(k)%64) | aI&l<<(uint(n)%64) | (aI&o<<(uint(p)%64) | aI&q<<(uint(r)%64)) | (int64(uint64(aI)>>(uint(r)%64))&q | int64(uint64(aI)>>(uint(p)%64))&o | (int64(uint64(aI)>>(uint(n)%64))&l | int64(uint64(aI)>>(uint(k)%64)))) ^ ae*Z
	aJ = (J<<(uint(k)%64) | J&l<<(uint(n)%64) | (J&o<<(uint(p)%64) | J&q<<(uint(r)%64)) | (int64(uint64(J)>>(uint(r)%64))&q | int64(uint64(J)>>(uint(p)%64))&o | (int64(uint64(J)>>(uint(n)%64))&l | int64(uint64(J)>>(uint(k)%64))))) * ct
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = base.I64_rotl(aJ<<(uint(k)%64)|aJ&l<<(uint(n)%64)|(aJ&o<<(uint(p)%64)|aJ&q<<(uint(r)%64))|(int64(uint64(aJ)>>(uint(r)%64))&q|int64(uint64(aJ)>>(uint(p)%64))&o|(int64(uint64(aJ)>>(uint(n)%64))&l|int64(uint64(aJ)>>(uint(k)%64))))^J*cu, J)
	af = cs ^ gD
	aK = (af<<(uint(k)%64) | af&l<<(uint(n)%64) | (af&o<<(uint(p)%64) | af&q<<(uint(r)%64)) | (int64(uint64(af)>>(uint(r)%64))&q | int64(uint64(af)>>(uint(p)%64))&o | (int64(uint64(af)>>(uint(n)%64))&l | int64(uint64(af)>>(uint(k)%64))))) * Y
	ag = gA ^ (af*Z ^ (aK<<(uint(k)%64) | aK&l<<(uint(n)%64) | (aK&o<<(uint(p)%64) | aK&q<<(uint(r)%64)) | (int64(uint64(aK)>>(uint(r)%64))&q | int64(uint64(aK)>>(uint(p)%64))&o | (int64(uint64(aK)>>(uint(n)%64))&l | int64(uint64(aK)>>(uint(k)%64))))))
	aL = (ag<<(uint(k)%64) | ag&l<<(uint(n)%64) | (ag&o<<(uint(p)%64) | ag&q<<(uint(r)%64)) | (int64(uint64(ag)>>(uint(r)%64))&q | int64(uint64(ag)>>(uint(p)%64))&o | (int64(uint64(ag)>>(uint(n)%64))&l | int64(uint64(ag)>>(uint(k)%64))))) * Y
	K = aL<<(uint(k)%64) | aL&l<<(uint(n)%64) | (aL&o<<(uint(p)%64) | aL&q<<(uint(r)%64)) | (int64(uint64(aL)>>(uint(r)%64))&q | int64(uint64(aL)>>(uint(p)%64))&o | (int64(uint64(aL)>>(uint(n)%64))&l | int64(uint64(aL)>>(uint(k)%64)))) ^ ag*Z
	aM = (K<<(uint(k)%64) | K&l<<(uint(n)%64) | (K&o<<(uint(p)%64) | K&q<<(uint(r)%64)) | (int64(uint64(K)>>(uint(r)%64))&q | int64(uint64(K)>>(uint(p)%64))&o | (int64(uint64(K)>>(uint(n)%64))&l | int64(uint64(K)>>(uint(k)%64))))) * ct
	*(*int64)(unsafe.Add(a, uint32(c)+400)) = base.I64_rotl(aM<<(uint(k)%64)|aM&l<<(uint(n)%64)|(aM&o<<(uint(p)%64)|aM&q<<(uint(r)%64))|(int64(uint64(aM)>>(uint(r)%64))&q|int64(uint64(aM)>>(uint(p)%64))&o|(int64(uint64(aM)>>(uint(n)%64))&l|int64(uint64(aM)>>(uint(k)%64))))^K*cu, K)
	ah = cs ^ gB
	aN = (ah<<(uint(k)%64) | ah&l<<(uint(n)%64) | (ah&o<<(uint(p)%64) | ah&q<<(uint(r)%64)) | (int64(uint64(ah)>>(uint(r)%64))&q | int64(uint64(ah)>>(uint(p)%64))&o | (int64(uint64(ah)>>(uint(n)%64))&l | int64(uint64(ah)>>(uint(k)%64))))) * Y
	ai = gC ^ (ah*Z ^ (aN<<(uint(k)%64) | aN&l<<(uint(n)%64) | (aN&o<<(uint(p)%64) | aN&q<<(uint(r)%64)) | (int64(uint64(aN)>>(uint(r)%64))&q | int64(uint64(aN)>>(uint(p)%64))&o | (int64(uint64(aN)>>(uint(n)%64))&l | int64(uint64(aN)>>(uint(k)%64))))))
	aO = (ai<<(uint(k)%64) | ai&l<<(uint(n)%64) | (ai&o<<(uint(p)%64) | ai&q<<(uint(r)%64)) | (int64(uint64(ai)>>(uint(r)%64))&q | int64(uint64(ai)>>(uint(p)%64))&o | (int64(uint64(ai)>>(uint(n)%64))&l | int64(uint64(ai)>>(uint(k)%64))))) * Y
	L = aO<<(uint(k)%64) | aO&l<<(uint(n)%64) | (aO&o<<(uint(p)%64) | aO&q<<(uint(r)%64)) | (int64(uint64(aO)>>(uint(r)%64))&q | int64(uint64(aO)>>(uint(p)%64))&o | (int64(uint64(aO)>>(uint(n)%64))&l | int64(uint64(aO)>>(uint(k)%64)))) ^ ai*Z
	aP = (L<<(uint(k)%64) | L&l<<(uint(n)%64) | (L&o<<(uint(p)%64) | L&q<<(uint(r)%64)) | (int64(uint64(L)>>(uint(r)%64))&q | int64(uint64(L)>>(uint(p)%64))&o | (int64(uint64(L)>>(uint(n)%64))&l | int64(uint64(L)>>(uint(k)%64))))) * ct
	*(*int64)(unsafe.Add(a, uint32(c)+392)) = base.I64_rotl(aP<<(uint(k)%64)|aP&l<<(uint(n)%64)|(aP&o<<(uint(p)%64)|aP&q<<(uint(r)%64))|(int64(uint64(aP)>>(uint(r)%64))&q|int64(uint64(aP)>>(uint(p)%64))&o|(int64(uint64(aP)>>(uint(n)%64))&l|int64(uint64(aP)>>(uint(k)%64))))^L*cu, L)
	iz = *(*int32)(unsafe.Add(a, uint32(c)+388))
	if iz != 0 {
		goto bI
	}
	fr = 0
bJ:
	fs = a3 - fr
	if uint32(fs) <= uint32(base.I32_wrap_i64(gz)) {
		goto bK
	}
	iA = Fn1969(m, c+376, fs, c+392)
	a = m.M
bK:
	if a3 == 0 {
		goto bL
	}
	ft = a3
	ce = cb + 64
bM:
	iB = *(*int32)(unsafe.Add(a, uint32(ce+-4)))
	iC = *(*int32)(unsafe.Add(a, uint32(ce)))
	Fn1960(m, c+376, iB, iC)
	a = m.M
	fu = ft + -1
	if fu != 0 {
		ft = fu
		ce = ce + 76
		goto bM
	}
bL:
	kK = *(*int64)(unsafe.Add(a, uint32(c)+416))
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(c)+408))
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(c)+400))
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(c)+392))
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(c)+384))
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(c)+376))
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = kP
bF:
	iD = Fn1968(m, c+200, bg, y)
	a = m.M
	if iD != 0 {
		goto c
	}
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if iE == 0 {
		goto bN
	}
	fv = m.Env.PyUnicode_FromStringAndSize(m, bg, y)
	a = m.M
	if fv != 0 {
		C = fv
		goto S
	}
	iF = m.G1
	Fn167(m, iF+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+200))
	if fJ == 0 {
		goto d
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c)+204))
	if dh == 0 {
		goto d
	}
	fK = dh << 3
	if fK+dh == -17 {
		goto d
	}
	f4 = fJ
	dq = -1
	f5 = y
	f6 = bA
	f7 = dg
	f8 = fK
	goto N
c:
	dg = bB + 32
	if dg != bz+cd {
		bB = dg
		goto bE
	}
	goto bO
bI:
	fr = int32(uint32(a3) >> 1)
	goto bJ
S:
	db = bB + 16
	if c8 == 0 {
		goto bP
	}
	if by != 0 {
		goto T
	}
	if y != 0 {
		goto bQ
	}
	cg = 1
U:
	if bx^1|base.B2i32(ao != y) != 0 {
		fw = 0
		goto bR
	}
	iH = m.Env.Memcmp(m, bf, cg, ao)
	a = m.M
	fw = base.B2i32(iH == 0)
bR:
	if y == 0 {
		goto bS
	}
	m.Env.Free(m, cg)
	a = m.M
bS:
	if fw == 0 {
		goto T
	}
	*(*uint8)(unsafe.Add(a, uint32(x)+37)) = uint8(b9)
	Fn1873(m, c+248, c9, db, x)
	a = m.M
	fx = *(*int32)(unsafe.Add(a, uint32(c)+248))
	switch fx + 1 {
	case 0:
		goto V
	case 1:
		goto bT
	default:
		co = fx
		goto P
	}
bN:
	iG = Fn1970(m, bg, y)
	a = m.M
	C = iG
	goto S
bP:
	Fn2187(m, c+376, db)
	a = m.M
	iY = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if iY != 0 {
		goto bx
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(c)))
	i0 = *(*int32)(unsafe.Add(a, uint32(c)+380))
	Fn547(m, c+304, iZ, C, i0)
	a = m.M
	i1 = *(*int32)(unsafe.Add(a, uint32(c)+304))
	if i1 != 0 {
		goto bw
	}
	goto c
V:
	iT = *(*int32)(unsafe.Add(a, uint32(c)))
	iU = *(*int32)(unsafe.Add(a, uint32(c)+252))
	Fn547(m, c+376, iT, C, iU)
	a = m.M
	iV = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if iV == 0 {
		goto c
	}
	kY = *(*int64)(unsafe.Add(a, uint32(c)+392))
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(c)+400))
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(c)+408))
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = k0
	iW = *(*int32)(unsafe.Add(a, uint32(c)+388))
	iX = *(*int32)(unsafe.Add(a, uint32(c)+384))
	bD = iW
	bE = iX
	goto i
W:
	fH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fH {
		goto c
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fI
	if fI != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto c
T:
	iI = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+37)) = uint8(iI)
	Fn1873(m, c+248, c9, db, x)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(c)+248))
	switch fy + 1 {
	case 0:
		goto V
	case 1:
		goto bU
	default:
		co = fy
		goto P
	}
bQ:
	cf = m.Env.Malloc(m, y)
	a = m.M
	if cf == 0 {
		goto by
	}
	if y == 0 {
		cg = cf
		goto U
	}
	base.MemoryCopy(m, cf, bg, y)
	cg = cf
	goto U
bT:
	Fn1268(m, c+248|4)
	a = m.M
	goto W
bU:
	fz = *(*int32)(unsafe.Add(a, uint32(c)+260))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+256))
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+252))
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = iJ
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = ch
	fA = fz * 72
	fB = ch + fA
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = fB
	if fz == 0 {
		df = ch
		goto x
	}
	B = ch
	fC = fA
bV:
	fD = *(*int32)(unsafe.Add(a, uint32(B+56)))
	if fD == -2 {
		goto bW
	}
	kQ = *(*int64)(unsafe.Add(a, uint32(B+60)))
	*(*int64)(unsafe.Add(a, uint32(fn))) = kQ
	iK = *(*int32)(unsafe.Add(a, uint32(B+68)))
	*(*int32)(unsafe.Add(a, uint32(fn)+8)) = iK
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = fD
	kR = *(*int64)(unsafe.Add(a, uint32(B)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+352)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(B)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+344)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(B)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+336)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(B)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+320)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+312)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = kX
	Fn2186(m, c+376, c+304, bg, y)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	iL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dc != iL {
		goto X
	}
	ci = 4
	cj = c + ci
	iM = m.G0
	a5 = iM - 16
	m.G0 = a5
	fE = *(*int32)(unsafe.Add(a, uint32(cj)))
	iN = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	fF = fE << 1
	if uint32(ci) < uint32(fF) {
		goto bX
	}
	dd = ci
bY:
	Fn259(m, a5+ci, fE, iN, dd, 8, 72)
	a = m.M
	iO = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	if iO != 1 {
		goto bZ
	}
	iP = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	iQ = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	Fn257(m, iP, iQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, uint32(c)+292)) = df
	Fn1887(m, c+288)
	a = m.M
	goto W
bW:
	df = B + 72
	goto x
b0:
	df = fB
	goto x
X:
	de = 72
	iS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	base.MemoryCopy(m, iS+dc*de, c+376, de)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dc + 1
	fG = fC + -72
	if fG != 0 {
		B = B + de
		fC = fG
		goto bV
	}
	goto b0
bX:
	dd = fF
	goto bY
bZ:
	iR = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	*(*int32)(unsafe.Add(a, uint32(cj))) = dd
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = iR
	m.G0 = a5 + 16
	goto X
Q:
	fR = fL + -32
	if fR != 0 {
		bC = bC + 32
		fL = fR
		goto bA
	}
	goto d
R:
	jb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fQ = 72
	base.MemoryCopy(m, jb+di*fQ, c+376, fQ)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = di + 1
	goto Q
bB:
	dj = fP
	goto bC
bD:
	ja = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	*(*int32)(unsafe.Add(a, uint32(cl))) = dj
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = ja
	m.G0 = a6 + 16
	goto R
bv:
	jm = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = jm
	*(*int32)(unsafe.Add(a, uint32(v))) = -1
	if base.B2i32(ao == 0)|(bx^1)|by != 0 {
		goto w
	}
	m.Env.Free(m, bf)
	a = m.M
	goto w
}
