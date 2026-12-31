//go:build !arm64 && !amd64

package p14

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/p13"
	"math"
	"unsafe"
)

func Fn760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var fB, b, fC, ap, bL, bM, fD, z, aq, bN, bO, fE, bP, bQ, ar, as int32
	var fF, fG, fH, fI, fJ, at, fK, bR, bS, bT, bU, fL, fM, fN, bV, fO int32
	var au, fP, fQ, fR, bW, fS, fT, fU, T, fV, fW, fX, bX, fY, fZ, f0 int32
	var bY, bZ, f1, f2, f3, f4, b0, f5, f6, f7, e, f8, f9, ga, b1, gb int32
	var gc, gd, j, ge, gf, gg, b2, gh, gi, gj, gk, F, b3, gl, gm, gn int32
	var gp, b4, gq, gr, gs, gt, U, b5, gu, gv, gw, gx, b6, gy, gz, gA int32
	var b7, av, V, gB, gC, gD, gE, gF, W, b8, gG, b9, f, gH, u, gI int32
	var gJ, gK, ca, gL, gM, gN, G, cb, gO, gP, gQ, gR, cc, gS, gT, cd int32
	var aw, gU, ax, gV, gW, gX, gY, gZ, ce, ay, cf, g0, cg, g1, g2, g int32
	var g3, az, g4, aA, ch, g5, ci, g6, g7, h, g8, aB, g9, aC, cj, ha int32
	var ck, hb, hc, i, hd, aD, he, aE, cl, hf, hg, N, aF, hh, H, hi int32
	var cm, hj, hk, hl, hm, cn, co, cp, hn, ho, hp, hq, aG, hr, hs, ht int32
	var cq, hu, hv, k, hw, hx, hy, cr, hz, cs, hA, I, hB, c, aH, hC int32
	var hD, hE, hF, hG, ct, cu, hH, hI, cv, cw, cx, cy, aI, hJ, hK, hL int32
	var cz, hM, hN, O, aJ, hO, aK, hP, hQ, hR, hS, hT, cA, aL, cB, hU int32
	var aM, hV, hW, hX, cC, hY, hZ, P, cD, cE, h0, h1, aN, cF, h2, h3 int32
	var h4, h5, cG, h6, h7, h8, h9, Q, ia, ib, ic, id, ie, ig, ih, aO int32
	var cH, ii, aP, ij, cI, cJ, ik, il, im, aQ, cK, in, aR, io, cL, ip int32
	var iq, cM, ir, is, it, iu, aS, cN, iv, aT, iw, cO, ix, iy, iz, iA int32
	var iB, iC, iD, iE, iF, cP, cQ, X, Y, cR, cS, cT, Z, aa, cU, iG int32
	var cV, cW, A, iH, aU, iI, l, cX, cY, iJ, cZ, c0, iK, iL, iM, aV int32
	var c1, c2, c3, c4, aW, c5, c6, iN, c7, B, iO, aX, iP, n, c8, c9 int32
	var iQ, da, db, iR, iS, iT, aY, dc, dd, de, df, aZ, dg, dh, iU, di int32
	var ab, ac, dj, dk, dl, iV, a0, iW, iX, iY, dm, iZ, i0, i1, dn, a1 int32
	var i2, i3, i4, a2, ad, i5, C, a3, do, dp, i6, dq, dr, a4, a5, i7 int32
	var i8, i9, ja, jb, a6, jc, jd, je, jf, jg, ds, jh, a7, ji, jj, s int32
	var dt, t, du, jk, a8, dv, dw, dx, d, R, jl, a9, jm, jn, jo, ba int32
	var bb, jp, bc, ae, dy, jq, J, jr, js, bd, dz, af, dA, dB, jt, ju int32
	var jv, dC, be, bf, bg, dD, K, jw, bh, jx, bi, jy, jz, jA, jB, jC int32
	var jD, dE, dF, jE, jF, jG, dG, jH, dH, jI, jJ, dI, jK, jL, ag, ah int32
	var dJ, dK, dL, dM, dN, dO, dP, dQ, bj, dR, dS, jM, jN, ai, aj, dT int32
	var dU, dV, dW, dX, dY, dZ, d0, jO, d1, jP, d2, jQ, v, jR, jS, jT int32
	var jU, jV, jW, jX, jY, jZ, j0, j1, j2, d3, d4, d5, ak, al, d6, j3 int32
	var j4, d7, j5, bk, j6, d8, j7, j8, j9, ka, kb, d9, kc, kd, ke, am int32
	var ea, eb, kf, kg, L, ec, ed, ee, ef, kh, ki, eg, eh, kj, kk, kl int32
	var ei, km, bl, kn, o, ej, ek, ko, bm, kp, p, el, em, kq, bn, kr int32
	var q, en, eo, ks, ep, kt, w, ku, eq, bo, kv, r, er, es, kw, kx int32
	var et, eu, ky, kz, D, x, bp, ev, kA, kB, ew, ex, kC, kD, kE, kF int32
	var kG, kH, kI, kJ, bq, ey, ez, eA, eB, br, eC, eD, eE, eF, eG, kK int32
	var kL, E, y, bs, eH, kM, kN, eI, eJ, kO, kP, kQ, kR, kS, kT, kU int32
	var kV, bt, eK, eL, eM, eN, bu, eO, eP, eQ, bv, eR, eS, eT, an, bw int32
	var bx, by, eU, kW, kX, kY, kZ, k0, k1, k2, k3, bz, eV, eW, eX, eY int32
	var bA, eZ, e0, e1, k4, bB, e2, e3, bC, e4, e5, bD, ao, e6, bE, bF int32
	var k5, bG, e7, k6, k7, k8, k9, la, lb, lc, ld, bH, e8, e9, fa, fb int32
	var bI, fc, fd, fe, ff, fg, le, bJ, fh, lf, lg, lh, fi, fj, li, lj int32
	var lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, lz int64
	var lA, lB, lC, lD, lE, lF, fk, lG, lH, lI, lJ, lK, lL, lM, lN, lO int64
	var lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l5, l6, l7, l8, l9 int64
	var ma, mb, mc, md, me, mf, mg, mh, mi, mj, mk, ml, mm, mn, mo, mp int64
	var mq, mr, ms, mt, mu, mv, mw, mx, my, mz, mA, fl, fm, fn, mB, mC int64
	var mD, mE, fo, mF, mG, fp, mH, mI, mJ, mK, fq, mL, mM, mN, fr, fs int64
	var mO, mP, mQ, mR, mS, ft, mT, mU, mV, mW, mX, mY, bK, mZ, m0, m1 int64
	var m2, m3, fu, m4, m5, m6, m7, m8, m9, na, fv, nb, fw, nc, nd, ne int64
	var nf, fx, ng, nh, ni, nj, fy, fz, nk, nl, nm, nn, no, np, nq, nr int64
	var ns, nt, nu, nv, nw, nx, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH int64
	var nI, nJ, nK, nL, nM, nN, nO, fA, nP, nQ, nR, nS, nT, nU, nV, nW int64
	var nX, nY, nZ, n0, n1, n2, n3, n4, n5, n6, n7, n8, n9, oa, ob, oc int64
	var od, oe, of, og, oh, oi, oj, ok, ol, om, on, oo, op, oq, or, os int64
	var ot, ou, ov, ow, ox, oy, oz, oA, oB, oC, oD, oE, oF, oG, oH, oI int64
	var oJ int64
	var S, oK float64
	fB = m.G0
	b = fB - 336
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
	fC = *(*int32)(unsafe.Add(a, uint32(l3)))
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 3 < uint32(fC-ap) {
		at = ap
		goto t
	}
	bL = 4
	bM = 1
	fD = m.G0
	z = fD - 16
	m.G0 = z
	aq = bL + ap
	if uint32(bL) <= uint32(aq) {
		goto aX
	}
	bN = 0
	Fn257(m, bN, bN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 336
	return
b:
	li = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if li == -1 {
		goto aY
	}
	lj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = lj
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = oJ
	goto a
u:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
aZ:
	oF = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = oF
	oG = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = oG
	oH = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = oI
	Fn623(m, b+64, b+128)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fi {
		goto b
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fj
	if fj != 0 {
		goto b
	}
	goto u
a0:
	oA = *(*int64)(unsafe.Add(a, uint32(Q)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = oA
	oB = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = oD
	Fn620(m, b+64, b+128)
	a = m.M
	lh = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = lh
	oE = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = oE
	goto a
a1:
	ov = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ow
	ox = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = oy
	Fn620(m, b+64, b+128)
	a = m.M
	lg = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = lg
	oz = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = oz
	goto a
a2:
	or = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = or
	os = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = os
	ot = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ou
	Fn620(m, b+64, b+128)
	a = m.M
	lf = *(*int32)(unsafe.Add(a, uint32(b)+64))
	oK = *(*float64)(unsafe.Add(a, uint32(b)+68))
	*(*float64)(unsafe.Add(a, uint32(l0)+4)) = oK
	*(*int32)(unsafe.Add(a, uint32(l0))) = lf
	goto a
h:
	if X == 0 {
		goto v
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e3 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = e3 + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 335
	bC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bC {
		e5 = bC
		goto a3
	}
	e4 = bC + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = e4
	e5 = e4
a3:
	bD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bD == 0 {
		bJ = e5
		goto w
	}
	ao = b + 296
	e6 = 0
	bE = e6
	bF = e6
a4:
	k5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(k5+bE)))
	e7 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < e7 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = e7 + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bG
	Fn410(m, b+288, b+64, bF)
	a = m.M
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if k6 != 1 {
		goto a6
	}
	oj = *(*int64)(unsafe.Add(a, uint32(ao)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(ao)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ok
	ol = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ol
	om = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = om
	Fn620(m, b+32, b+128)
	a = m.M
	on = *(*int64)(unsafe.Add(a, uint32(b)+32))
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k7
	*(*int64)(unsafe.Add(a, uint32(l0))) = on
a7:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+232))
	e8 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < e8 {
		goto x
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = e9
	if e9 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
x:
	fa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fa {
		goto y
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fb
	if fb != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	Fn407(m, b+64)
	a = m.M
	goto a
i:
	if Z == 0 {
		goto z
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eQ {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = eQ + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 335
	bv = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bv {
		eS = bv
		goto a8
	}
	eR = bv + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = eR
	eS = eR
a8:
	eT = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if eT == 0 {
		bB = eS
		goto A
	}
	an = b + 296
	bw = 0
	bx = j + 16
a9:
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	eU = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < eU {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = eU + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = by
	Fn410(m, b+288, b+64, bw)
	a = m.M
	kW = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if kW != 1 {
		goto bb
	}
	ob = *(*int64)(unsafe.Add(a, uint32(an)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(an)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = oc
	od = *(*int64)(unsafe.Add(a, uint32(an)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = od
	oe = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = oe
	Fn620(m, b+32, b+128)
	a = m.M
	of = *(*int64)(unsafe.Add(a, uint32(b)+32))
	kX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = kX
	*(*int64)(unsafe.Add(a, uint32(l0))) = of
bc:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+232))
	eV = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < eV {
		goto B
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = eW
	if eW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
B:
	eX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eX {
		goto C
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eY
	if eY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	Fn407(m, b+64)
	a = m.M
	goto a
j:
	if ab == 0 {
		goto D
	}
	eF = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eF {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = eF + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 335
	eG = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eG
	Fn406(m, b+288, b7)
	a = m.M
	kK = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if kK != eG {
		goto bd
	}
	nP = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = nQ
	nR = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = nS
	Fn620(m, b+64, b+128)
	a = m.M
	nT = *(*int64)(unsafe.Add(a, uint32(b)+64))
	kL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = kL
	*(*int64)(unsafe.Add(a, uint32(l0))) = nT
	Fn407(m, b+32)
	a = m.M
	goto a
be:
	nL = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = nN
	nO = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = nO
	Fn620(m, b+64, b+128)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eE
	fA = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fA
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = eE
	*(*int64)(unsafe.Add(a, uint32(l0))) = fA
	goto a
k:
	if ak == 0 {
		goto E
	}
	et = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < et {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = et + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = al
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 335
	Fn406(m, b+288, aJ)
	a = m.M
	ky = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if ky != 1 {
		goto bf
	}
	np = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ns
	Fn620(m, b+64, b+128)
	a = m.M
	nt = *(*int64)(unsafe.Add(a, uint32(b)+64))
	kz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = kz
	*(*int64)(unsafe.Add(a, uint32(l0))) = nt
	Fn407(m, b+32)
	a = m.M
	goto a
bg:
	nk = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = nn
	Fn620(m, b+64, b+128)
	a = m.M
	no = *(*int64)(unsafe.Add(a, uint32(b)+64))
	kx = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = kx
	*(*int64)(unsafe.Add(a, uint32(l0))) = no
	goto a
bh:
	*(*int32)(unsafe.Add(a, uint32(al))) = d6 + 1
	goto k
bi:
	bo = m.G1
	kv = m.G0
	r = kv - 32
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(r))) = bo + 461777
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = bo + 495332
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = b + 335
	er = m.G2
	fz = 32
	es = 8
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = base.I64_extend_i32_u(er+28)<<(uint(fz)%64) | base.I64_extend_i32_u(r+es)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = base.I64_extend_i32_u(er+es)<<(uint(fz)%64) | base.I64_extend_i32_u(r)
	kw = m.G1
	Fn217(m, kw+3518, r+16, bo+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	eq = m.G1
	Fn217(m, eq+211140, 81, eq+517260)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	ep = m.G1
	kt = m.G0
	w = kt - 32
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ep + 50028
	ku = 1
	*(*uint16)(unsafe.Add(a, uint32(w)+28)) = uint16(ku)
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = ep + 495412
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = w + 12
	Fn2771(m, w+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	*(*int32)(unsafe.Add(a, uint32(ac))) = dj + 1
	goto j
bm:
	*(*int32)(unsafe.Add(a, uint32(aa))) = cU + 1
	goto i
bn:
	*(*int32)(unsafe.Add(a, uint32(Y))) = cR + 1
	goto h
bo:
	ng = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = nj
	bn = m.G1
	kr = m.G0
	q = kr - 32
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(q))) = bn + 475794
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bn + 492608
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = b + 128
	en = m.G2
	fy = 32
	eo = 8
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = base.I64_extend_i32_u(en+28)<<(uint(fy)%64) | base.I64_extend_i32_u(q+eo)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = base.I64_extend_i32_u(en+eo)<<(uint(fy)%64) | base.I64_extend_i32_u(q)
	ks = m.G1
	Fn217(m, ks+3518, q+16, bn+494656)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	nc = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = nf
	bm = m.G1
	kp = m.G0
	p = kp - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(p))) = bm + 475794
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bm + 492608
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = b + 128
	el = m.G2
	fx = 32
	em = 8
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = base.I64_extend_i32_u(el+28)<<(uint(fx)%64) | base.I64_extend_i32_u(p+em)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = base.I64_extend_i32_u(el+em)<<(uint(fx)%64) | base.I64_extend_i32_u(p)
	kq = m.G1
	Fn217(m, kq+3518, p+16, bm+514844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	Fn193(m, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
br:
	bl = m.G1
	kn = m.G0
	o = kn - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(o))) = bl + 461777
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bl + 495332
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = b + 335
	ej = m.G2
	fw = 32
	ek = 8
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = base.I64_extend_i32_u(ej+28)<<(uint(fw)%64) | base.I64_extend_i32_u(o+ek)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = base.I64_extend_i32_u(ej+ek)<<(uint(fw)%64) | base.I64_extend_i32_u(o)
	ko = m.G1
	Fn217(m, ko+3518, o+16, bl+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	d9 = *(*int32)(unsafe.Add(a, uint32(l4)+184))
	if d9 == 0 {
		goto bs
	}
	kc = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn391(m, b+288, kc, d9)
	a = m.M
	kd = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if kd == 0 {
		goto bt
	}
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = m9
	Fn620(m, b+64, b+128)
	a = m.M
	na = *(*int64)(unsafe.Add(a, uint32(b)+64))
	ke = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ke
	*(*int64)(unsafe.Add(a, uint32(l0))) = na
	goto a
aO:
	j9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn743(m, b+288, j9, l3)
	a = m.M
	ka = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if ka == -1 {
		goto bu
	}
	kb = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = kb
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = m5
	goto a
F:
	Fn390(m, b+128, aN)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(b)+132))
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn740(m, b+288, l3, bk, j6)
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if d8 == -1 {
		goto bv
	}
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+292))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = m4
	*(*int32)(unsafe.Add(a, uint32(l0))) = d8
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if j7 == 0 {
		goto a
	}
	m.Env.Free(m, bk)
	a = m.M
	goto a
aU:
	Fn388(m, b+288, l2)
	a = m.M
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if j3 != 0 {
		goto bg
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	Fn742(m, l0, l3, d7, j5)
	a = m.M
	if j4 == 0 {
		goto a
	}
	m.Env.Free(m, d7)
	a = m.M
	goto a
bw:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
bx:
	Fn726(m, b+288, l3, 0, b)
	a = m.M
	fu = *(*int64)(unsafe.Add(a, uint32(b)+292))
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if d5 == -1 {
		goto by
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fu
	*(*int32)(unsafe.Add(a, uint32(l0))) = d5
	goto a
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = O
	Fn718(m, l0, b+128, l3, l4)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < d3 {
		goto a
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = d4
	if d4 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto a
G:
	Fn620(m, b+288, b+168)
	a = m.M
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j2
	*(*int64)(unsafe.Add(a, uint32(l0))) = m3
	goto a
bA:
	Fn189(m, b+168)
	a = m.M
	goto G
bB:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
aN:
	jV = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn381(m, b+288, jV)
	a = m.M
	jW = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if jW != 0 {
		goto be
	}
	jX = int32(*(*uint16)(unsafe.Add(a, uint32(b)+305)))
	*(*uint16)(unsafe.Add(a, uint32(b)+29)) = uint16(jX)
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+307)))
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(jY)
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+292))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = m2
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = jZ
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+304)))
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(j0)
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+205)))
	Fn736(m, l0, j1, b+16, l3)
	a = m.M
	goto a
bC:
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+204)))
	Fn735(m, l0, jU, l2, l3)
	a = m.M
	goto a
bD:
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+204)))
	Fn725(m, l0, jT, l2, l3)
	a = m.M
	goto a
bE:
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+204)))
	Fn737(m, l0, jS, l2, l3)
	a = m.M
	goto a
bF:
	dn = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dn {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = dn + 1
bG:
	a1 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	i2 = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+24)) = uint8(i2)
	i3 = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = i3 + 1
	i4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i4 != a2 {
		a6 = a2
		goto H
	}
	ad = 1
	i5 = m.G0
	C = i5 - 16
	m.G0 = C
	a3 = ad + a2
	if uint32(ad) <= uint32(a3) {
		goto bH
	}
	do = 0
	Fn257(m, do, do)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	Fn372(m, b+288, aw)
	a = m.M
	iY = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if iY != 1 {
		goto bJ
	}
	mP = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = mS
	Fn620(m, b+64, b+128)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dm
	ft = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ft
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dm
	*(*int64)(unsafe.Add(a, uint32(l0))) = ft
	goto a
I:
	dk = b + 288 | 4
	dl = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dl {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dl + 1
bK:
	iV = m.Env.PyDict_Size(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = iV
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = G
	a0 = *(*int32)(unsafe.Add(a, uint32(dk)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a0
	fs = *(*int64)(unsafe.Add(a, uint32(dk)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fs
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fs
	Fn832(m, b+128, b+288, l4, l3)
	a = m.M
	iW = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if iW == -1 {
		goto bL
	}
	iX = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = iX
	mO = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mO
	goto a
bM:
	Fn726(m, b+288, l3, 1, av)
	a = m.M
	fr = *(*int64)(unsafe.Add(a, uint32(b)+292))
	di = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if di == -1 {
		goto bN
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fr
	*(*int32)(unsafe.Add(a, uint32(l0))) = di
	goto a
J:
	Fn620(m, b+288, b+256)
	a = m.M
	mN = *(*int64)(unsafe.Add(a, uint32(b)+288))
	iU = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = iU
	*(*int64)(unsafe.Add(a, uint32(l0))) = mN
	goto a
bO:
	Fn189(m, b+256)
	a = m.M
	goto J
K:
	iN = *(*int32)(unsafe.Add(a, uint32(U)+12))
	Fn726(m, b+288, l3, 1, iN)
	a = m.M
	fp = *(*int64)(unsafe.Add(a, uint32(b)+292))
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if c7 == -1 {
		goto bP
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fp
	*(*int32)(unsafe.Add(a, uint32(l0))) = c7
	Fn363(m, b+64)
	a = m.M
	goto a
L:
	iG = *(*int32)(unsafe.Add(a, uint32(F)+12))
	Fn726(m, b+288, l3, 1, iG)
	a = m.M
	fn = *(*int64)(unsafe.Add(a, uint32(b)+292))
	cV = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if cV == -1 {
		goto bQ
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fn
	*(*int32)(unsafe.Add(a, uint32(l0))) = cV
	Fn363(m, b+64)
	a = m.M
	goto a
bR:
	cS = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Fn726(m, b+288, l3, 1, cS)
	a = m.M
	fm = *(*int64)(unsafe.Add(a, uint32(b)+292))
	cT = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if cT == -1 {
		goto bS
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fm
	*(*int32)(unsafe.Add(a, uint32(l0))) = cT
	goto a
bT:
	cP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Fn726(m, b+288, l3, 1, cP)
	a = m.M
	fl = *(*int64)(unsafe.Add(a, uint32(b)+292))
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if cQ == -1 {
		goto bU
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fl
	*(*int32)(unsafe.Add(a, uint32(l0))) = cQ
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = l4 + 206
	Fn830(m, l0, b+288)
	a = m.M
	goto a
bV:
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+206)))
	iF = *(*int32)(unsafe.Add(a, uint32(T)+8))
	Fn738(m, l0, iE, T+16, iF, l3)
	a = m.M
	goto a
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	cO = m.Env.PyUnicode_AsUTF8AndSize(m, au, b+128)
	a = m.M
	if cO != 0 {
		goto bX
	}
	Fn239(m, b+296)
	a = m.M
	ix = *(*int32)(unsafe.Add(a, uint32(b)+296))
	iy = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = iy
	mw = *(*int64)(unsafe.Add(a, uint32(b)+316))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(b)+308))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(b)+300))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = my
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ix
	Fn623(m, b+64, b+128)
	a = m.M
N:
	iC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if iC == -1 {
		goto bY
	}
	iD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = iD
	mA = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mA
	goto a
ax:
	ip = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn349(m, b+288, ip)
	a = m.M
	iq = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if iq != 0 {
		goto a2
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+296))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+207)))
	if base.F64_ne(S, S) != 0 {
		goto bZ
	}
	if base.F64_eq(base.F64_abs(S), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto b0
	}
O:
	Fn759(m, l0, l3, S)
	a = m.M
d:
	goto a
aw:
	id = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn310(m, b+288, id)
	a = m.M
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(b)+288)))
	if ie != 0 {
		goto a1
	}
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(b)+289)))
	if ig != 0 {
		goto b1
	}
	ih = *(*int32)(unsafe.Add(a, uint32(l3)))
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 4 < uint32(ih-aO) {
		aP = aO
		goto b2
	}
	cH = 1
	Fn255(m, l3, aO, 5, cH, cH)
	a = m.M
	ii = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aP = ii
b2:
	ij = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	cI = ij + aP
	cJ = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(cI))) = ik
	il = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+uint32(_consts[1]))))
	*(*uint8)(unsafe.Add(a, uint32(cI)+4)) = uint8(il)
	cL = aP + 5
b3:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = cL
	goto a
av:
	h9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn342(m, b+288, h9)
	a = m.M
	Q = b + 296
	ia = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if ia != 0 {
		goto a0
	}
	ib = *(*int32)(unsafe.Add(a, uint32(b)+300))
	ic = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Fn692(m, l0, Q, l3)
	a = m.M
	if ic < 1 {
		goto a
	}
	m.Env.Free(m, ib)
	a = m.M
	goto a
aV:
	aN = *(*int32)(unsafe.Add(a, uint32(l2)))
	cF = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	h2 = m.G24
	if cF == h2 {
		goto F
	}
	h3 = m.G24
	h4 = m.Env.PyType_IsSubtype(m, cF, h3)
	a = m.M
	if h4 != 0 {
		goto F
	}
	h5 = m.G24
	cG = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < cG {
		goto b4
	}
	h6 = m.G24
	*(*int32)(unsafe.Add(a, uint32(h6))) = cG + 1
b4:
	h7 = m.G24
	Fn659(m, b+288, aN, h7)
	a = m.M
	mv = *(*int64)(unsafe.Add(a, uint32(b)+288))
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h8
	*(*int64)(unsafe.Add(a, uint32(l0))) = mv
	goto a
aT:
	aM = m.G1
	mo = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = mo
	hV = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b + 335
	if hV != 2 {
		goto b5
	}
	cC = aM + 503340
b6:
	hY = *(*int32)(unsafe.Add(a, uint32(l2)))
	hZ = *(*int32)(unsafe.Add(a, uint32(cC)))
	P = m.Env.PyObject_GetAttr(m, hY, hZ)
	a = m.M
	if P != 0 {
		goto b7
	}
	Fn286(m, b+288)
	a = m.M
	mp = *(*int64)(unsafe.Add(a, uint32(b)+288))
	if mp != 1 {
		goto b8
	}
	mq = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = mt
b9:
	Fn623(m, b+64, b+128)
	a = m.M
l:
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if h0 == -1 {
		goto bw
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h1
	mu = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mu
	goto a
aS:
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	hO = m.Env.PyIter_Check(m, aJ)
	a = m.M
	if 0 < hO {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 15
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aK + 202308
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK + 43254
	hP = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b + 64
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 335
	if hP != 2 {
		goto ca
	}
	hQ = m.G1
	cA = hQ + 604692
cb:
	aL = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cB {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cB + 1
cc:
	Fn659(m, b+288, aJ, aL)
	a = m.M
	mn = *(*int64)(unsafe.Add(a, uint32(b)+288))
	hU = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = hU
	*(*int64)(unsafe.Add(a, uint32(l0))) = mn
	goto a
aR:
	aI = m.G1
	mh = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = mh
	hJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b + 335
	if hJ != 2 {
		goto cd
	}
	cz = aI + 503484
ce:
	hM = *(*int32)(unsafe.Add(a, uint32(l2)))
	hN = *(*int32)(unsafe.Add(a, uint32(cz)))
	O = m.Env.PyObject_GetAttr(m, hM, hN)
	a = m.M
	if O != 0 {
		goto bz
	}
	Fn286(m, b+288)
	a = m.M
	mi = *(*int64)(unsafe.Add(a, uint32(b)+288))
	if mi != 1 {
		goto bA
	}
	mj = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = mm
	goto G
aQ:
	aG = m.G1
	l7 = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = l7
	hr = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b + 335
	if hr != 2 {
		goto cf
	}
	cq = aG + 503468
cg:
	hu = *(*int32)(unsafe.Add(a, uint32(l2)))
	hv = *(*int32)(unsafe.Add(a, uint32(cq)))
	k = m.Env.PyObject_GetAttr(m, hu, hv)
	a = m.M
	if k != 0 {
		goto ch
	}
	Fn286(m, b+288)
	a = m.M
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	if l8 != 1 {
		goto ci
	}
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = mc
cj:
	Fn623(m, b+64, b+200)
	a = m.M
	goto b
aP:
	Fn448(m, b+288, l2)
	a = m.M
	hg = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if hg != 1 {
		goto ck
	}
	lW = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = lZ
	Fn623(m, b+64, b+128)
	a = m.M
e:
	hp = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if hp == -1 {
		goto bB
	}
	hq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = hq
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = l6
	goto a
aM:
	ck = *(*int32)(unsafe.Add(a, uint32(l2)))
	hb = Fn336(m, ck)
	a = m.M
	if hb != 0 {
		goto bC
	}
	hc = m.G0
	i = hc - 80
	m.G0 = i
	Fn447(m, i+8)
	a = m.M
	hd = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if hd != 1 {
		goto cl
	}
	lR = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+72)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+64)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+56)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = lU
	aD = m.G1
	Fn223(m, aD+205864, 33, i+48, aD+525444, aD+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	ci = *(*int32)(unsafe.Add(a, uint32(l2)))
	g6 = Fn335(m, ci)
	a = m.M
	if g6 != 0 {
		goto bD
	}
	g7 = m.G0
	h = g7 - 80
	m.G0 = h
	Fn447(m, h+8)
	a = m.M
	g8 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if g8 != 1 {
		goto cm
	}
	lM = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(h)+72)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+64)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+56)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = lP
	aB = m.G1
	Fn223(m, aB+205864, 33, h+48, aB+525444, aB+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	cg = *(*int32)(unsafe.Add(a, uint32(l2)))
	g1 = Fn334(m, cg)
	a = m.M
	if g1 != 0 {
		goto bE
	}
	g2 = m.G0
	g = g2 - 80
	m.G0 = g
	Fn447(m, g+8)
	a = m.M
	g3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if g3 != 1 {
		goto cn
	}
	lH = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+72)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+64)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = lK
	az = m.G1
	Fn223(m, az+205864, 33, g+48, az+525444, az+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	aw = *(*int32)(unsafe.Add(a, uint32(l2)))
	gU = Fn445(m, aw)
	a = m.M
	if gU != 0 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 15
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ax + 202308
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax + 59405
	gV = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b + 64
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 335
	if gV != 2 {
		goto co
	}
	gW = m.G1
	ce = gW + 604712
cp:
	ay = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cf {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cf + 1
cq:
	Fn659(m, b+288, aw, ay)
	a = m.M
	lG = *(*int64)(unsafe.Add(a, uint32(b)+288))
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g0
	*(*int64)(unsafe.Add(a, uint32(l0))) = lG
	goto a
aI:
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	cb = *(*int32)(unsafe.Add(a, uint32(G)+4))
	gO = m.G27
	if cb == gO {
		goto I
	}
	gP = m.G27
	gQ = m.Env.PyType_IsSubtype(m, cb, gP)
	a = m.M
	if gQ != 0 {
		goto I
	}
	gR = m.G27
	cc = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < cc {
		goto cr
	}
	gS = m.G27
	*(*int32)(unsafe.Add(a, uint32(gS))) = cc + 1
cr:
	gT = m.G27
	Fn274(m, b+296, G, gT)
	a = m.M
	lC = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = lF
	Fn620(m, b+64, b+128)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cd
	fk = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fk
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cd
	*(*int64)(unsafe.Add(a, uint32(l0))) = fk
	goto a
aH:
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	gI = *(*int32)(unsafe.Add(a, uint32(u)+4))
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(gI)+87)))
	if gJ&32 != 0 {
		goto bF
	}
	gK = m.G14
	ca = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < ca {
		goto cs
	}
	gL = m.G14
	*(*int32)(unsafe.Add(a, uint32(gL))) = ca + 1
cs:
	gM = m.G14
	Fn659(m, b+288, u, gM)
	a = m.M
	lB = *(*int64)(unsafe.Add(a, uint32(b)+288))
	gN = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = gN
	*(*int64)(unsafe.Add(a, uint32(l0))) = lB
	goto a
aG:
	b7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	av = m.Env.PyObject_Size(m, b7)
	a = m.M
	if -1 < av {
		goto bM
	}
	V = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if V == 0 {
		goto bO
	}
	gB = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(V)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[10])))
	if gD == 2 {
		goto ct
	}
	Fn187(m, b+335)
	a = m.M
ct:
	gE = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[11])))
	if gC == gF {
		goto bq
	}
	W = b + 256
	b8 = 0
	gG = m.G0
	b9 = 48
	f = gG - b9
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = V
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(b8)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(b8)
	gH = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(gH)
	Fn3039(m, f+36, f+47)
	a = m.M
	lx = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(W)+24)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(W))) = lA
	m.G0 = f + b9
	goto J
aF:
	lv = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	*(*int64)(unsafe.Add(a, uint32(l4)+160)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = lv
	gt = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gt + 43
	U = *(*int32)(unsafe.Add(a, uint32(l2)))
	b5 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	gu = m.G23
	if b5 == gu {
		goto K
	}
	gv = m.G23
	gw = m.Env.PyType_IsSubtype(m, b5, gv)
	a = m.M
	if gw != 0 {
		goto K
	}
	gx = m.G23
	b6 = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < b6 {
		goto cu
	}
	gy = m.G23
	*(*int32)(unsafe.Add(a, uint32(gy))) = b6 + 1
cu:
	gz = m.G23
	Fn659(m, b+288, U, gz)
	a = m.M
	lw = *(*int64)(unsafe.Add(a, uint32(b)+288))
	gA = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = gA
	*(*int64)(unsafe.Add(a, uint32(l0))) = lw
	Fn363(m, b+64)
	a = m.M
	goto a
aE:
	lt = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	*(*int64)(unsafe.Add(a, uint32(l4)+160)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = lt
	gk = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gk + 43
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	gl = m.G22
	if b3 == gl {
		goto L
	}
	gm = m.G22
	gn = m.Env.PyType_IsSubtype(m, b3, gm)
	a = m.M
	if gn != 0 {
		goto L
	}
	gp = m.G22
	b4 = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < b4 {
		goto cv
	}
	gq = m.G22
	*(*int32)(unsafe.Add(a, uint32(gq))) = b4 + 1
cv:
	gr = m.G22
	Fn659(m, b+288, F, gr)
	a = m.M
	lu = *(*int64)(unsafe.Add(a, uint32(b)+288))
	gs = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = gs
	*(*int64)(unsafe.Add(a, uint32(l0))) = lu
	Fn363(m, b+64)
	a = m.M
	goto a
aD:
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	ge = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(ge)+87)))
	if gf&4 != 0 {
		goto bR
	}
	gg = m.G16
	b2 = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < b2 {
		goto cw
	}
	gh = m.G16
	*(*int32)(unsafe.Add(a, uint32(gh))) = b2 + 1
cw:
	gi = m.G16
	Fn659(m, b+288, j, gi)
	a = m.M
	ls = *(*int64)(unsafe.Add(a, uint32(b)+288))
	gj = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = gj
	*(*int64)(unsafe.Add(a, uint32(l0))) = ls
	goto a
aC:
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	f8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(f8)+87)))
	if f9&2 != 0 {
		goto bT
	}
	ga = m.G5
	b1 = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < b1 {
		goto cx
	}
	gb = m.G5
	*(*int32)(unsafe.Add(a, uint32(gb))) = b1 + 1
cx:
	gc = m.G5
	Fn659(m, b+288, e, gc)
	a = m.M
	lr = *(*int64)(unsafe.Add(a, uint32(b)+288))
	gd = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = gd
	*(*int64)(unsafe.Add(a, uint32(l0))) = lr
	goto a
aB:
	bY = *(*int32)(unsafe.Add(a, uint32(l2)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	f1 = m.G21
	if bZ == f1 {
		goto M
	}
	f2 = m.G21
	f3 = m.Env.PyType_IsSubtype(m, bZ, f2)
	a = m.M
	if f3 != 0 {
		goto M
	}
	f4 = m.G21
	b0 = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < b0 {
		goto cy
	}
	f5 = m.G21
	*(*int32)(unsafe.Add(a, uint32(f5))) = b0 + 1
cy:
	f6 = m.G21
	Fn659(m, b+288, bY, f6)
	a = m.M
	lq = *(*int64)(unsafe.Add(a, uint32(b)+288))
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f7
	*(*int64)(unsafe.Add(a, uint32(l0))) = lq
	goto a
aA:
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	fV = *(*int32)(unsafe.Add(a, uint32(T)+4))
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(fV)+87)))
	if fW&8 != 0 {
		goto bV
	}
	fX = m.G25
	bX = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < bX {
		goto cz
	}
	fY = m.G25
	*(*int32)(unsafe.Add(a, uint32(fY))) = bX + 1
cz:
	fZ = m.G25
	Fn659(m, b+288, T, fZ)
	a = m.M
	lp = *(*int64)(unsafe.Add(a, uint32(b)+288))
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f0
	*(*int64)(unsafe.Add(a, uint32(l0))) = lp
	goto a
az:
	au = *(*int32)(unsafe.Add(a, uint32(l2)))
	fP = *(*int32)(unsafe.Add(a, uint32(au)+4))
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(fP)+87)))
	if fQ&16 != 0 {
		goto bW
	}
	fR = m.G6
	bW = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < bW {
		goto cA
	}
	fS = m.G6
	*(*int32)(unsafe.Add(a, uint32(fS))) = bW + 1
cA:
	fT = m.G6
	Fn659(m, b+288, au, fT)
	a = m.M
	lo = *(*int64)(unsafe.Add(a, uint32(b)+288))
	fU = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fU
	*(*int64)(unsafe.Add(a, uint32(l0))) = lo
	goto a
ay:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 4294967296
	bS = *(*int32)(unsafe.Add(a, uint32(l2)))
	bT = m.Env.PyObject_Str(m, bS)
	a = m.M
	if bT != 0 {
		goto cB
	}
	Fn239(m, b+296)
	a = m.M
	lk = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ln
	bU = 1
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bU
	fL = m.G1
	fM = Fn422(m, bS, b+128, b+64, fL+517956)
	a = m.M
	if fM != 0 {
		goto br
	}
	fN = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	fO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn742(m, l0, l3, bV, fO)
	a = m.M
	if fN == 0 {
		goto a
	}
	m.Env.Free(m, bV)
	a = m.M
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = at + 4
	fK = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(fK+at))) = 1819047278
	goto a
cD:
	fJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	at = fJ
	goto t
aX:
	bO = *(*int32)(unsafe.Add(a, uint32(l3)))
	fE = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bP = 8
	bQ = bO << 1
	if uint32(aq) < uint32(bQ) {
		goto cE
	}
	ar = aq
cF:
	if uint32(ar) < uint32(bP) {
		goto cG
	}
	as = ar
cH:
	Fn259(m, z+4, bO, fE, as, bM, bM)
	a = m.M
	fF = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if fF != 1 {
		goto cI
	}
	fG = *(*int32)(unsafe.Add(a, uint32(z)+8))
	fH = *(*int32)(unsafe.Add(a, uint32(z)+12))
	Fn257(m, fG, fH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cE:
	ar = bQ
	goto cF
cG:
	as = bP
	goto cH
cI:
	fI = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = as
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = fI
	m.G0 = z + 16
	goto cD
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bT
	bU = bR
	goto cC
co:
	gX = m.G1
	Fn446(m, b+288, gX+604708, b+128)
	a = m.M
	gY = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if gY != 0 {
		goto bp
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+292))
	ce = gZ
	goto cp
P:
	Fn659(m, b+288, cg, aA)
	a = m.M
	lL = *(*int64)(unsafe.Add(a, uint32(b)+288))
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g5
	*(*int64)(unsafe.Add(a, uint32(l0))) = lL
	goto a
cJ:
	aA = *(*int32)(unsafe.Add(a, uint32(g4)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ch {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = ch + 1
	goto P
cn:
	g4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.G0 = g + 80
	goto cJ
Q:
	Fn659(m, b+288, ci, aC)
	a = m.M
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+288))
	ha = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ha
	*(*int64)(unsafe.Add(a, uint32(l0))) = lQ
	goto a
cK:
	aC = *(*int32)(unsafe.Add(a, uint32(g9)))
	cj = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cj {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cj + 1
	goto Q
cm:
	g9 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.G0 = h + 80
	goto cK
R:
	Fn659(m, b+288, ck, aE)
	a = m.M
	lV = *(*int64)(unsafe.Add(a, uint32(b)+288))
	hf = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = hf
	*(*int64)(unsafe.Add(a, uint32(l0))) = lV
	goto a
cL:
	aE = *(*int32)(unsafe.Add(a, uint32(he)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cl {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cl + 1
	goto R
cl:
	he = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.G0 = i + 80
	goto cL
ck:
	N = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if N == 0 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = N
	aF = b + 64
	hh = m.G0
	H = hh - 16
	m.G0 = H
	hi = *(*int32)(unsafe.Add(a, uint32(l4)+204))
	cm = *(*int32)(unsafe.Add(a, uint32(b+288)))
	hj = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	*(*int32)(unsafe.Add(a, uint32(l4)+204)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(cm)+64))
	Fn619(m, H+4, hk+8, l2, l3, l4)
	a = m.M
	hl = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if hl == -1 {
		goto cN
	}
	hm = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = hm
	l5 = *(*int64)(unsafe.Add(a, uint32(H)+4))
	*(*int64)(unsafe.Add(a, uint32(aF))) = l5
cO:
	*(*int32)(unsafe.Add(a, uint32(l4)+204)) = hi
	m.G0 = H + 16
	cn = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cn {
		goto e
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = co
	if co != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto e
cM:
	cp = b + 288
	hn = *(*int32)(unsafe.Add(a, uint32(l2)))
	ho = *(*int32)(unsafe.Add(a, uint32(hn+4)))
	Fn392(m, cp, ho)
	a = m.M
	Fn623(m, b+64, cp)
	a = m.M
	goto e
cN:
	*(*int32)(unsafe.Add(a, uint32(aF))) = -1
	goto cO
cf:
	hs = m.G1
	ht = Fn272(m, hs+503464, b+288)
	a = m.M
	cq = ht
	goto cg
ch:
	hw = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(hw)+87)))
	if hx&32 != 0 {
		goto cP
	}
	hy = m.G14
	cr = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741824 <= cr {
		goto cQ
	}
	hz = m.G14
	*(*int32)(unsafe.Add(a, uint32(hz))) = cr + 1
cQ:
	cs = b + 288
	hA = m.G14
	Fn271(m, cs, k, hA)
	a = m.M
	Fn623(m, b+64, cs)
	a = m.M
	goto b
ci:
	Fn189(m, b+200)
	a = m.M
	goto cj
cP:
	I = b + 288
	hB = m.G0
	c = hB - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 6
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 11
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aH + 54611
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aH + 54622
	hC = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = c + 79
	if hC != 2 {
		goto cR
	}
	hD = m.G1
	ct = hD + 604532
cS:
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ct
	cu = 0
cT:
	*(*int32)(unsafe.Add(a, uint32(I))) = cu
	m.G0 = c + 80
	hH = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if hH != 0 {
		goto aZ
	}
	hI = *(*int32)(unsafe.Add(a, uint32(b)+292))
	cv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cv {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cv + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = hI
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = k
	cw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cw
	Fn829(m, b+64, b+288, l4, l3)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cx {
		goto b
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cy
	if cy != 0 {
		goto b
	}
	goto u
cV:
	md = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(I)+32)) = md
	me = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = mg
	cu = 1
	goto cT
cR:
	hE = m.G1
	Fn450(m, c+24, hE+604528, c+64)
	a = m.M
	hF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if hF != 0 {
		goto cV
	}
	hG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ct = hG
	goto cS
cd:
	hK = m.G1
	hL = Fn272(m, hK+503480, b+288)
	a = m.M
	cz = hL
	goto ce
ca:
	hR = m.G1
	Fn446(m, b+288, hR+604688, b+128)
	a = m.M
	hS = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if hS != 0 {
		goto bo
	}
	hT = *(*int32)(unsafe.Add(a, uint32(b)+292))
	cA = hT
	goto cb
b5:
	hW = m.G1
	hX = Fn272(m, hW+503336, b+288)
	a = m.M
	cC = hX
	goto b6
b7:
	Fn743(m, b+64, P, l3)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cD {
		goto l
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cE
	if cE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto l
b8:
	Fn189(m, b+128)
	a = m.M
	goto b9
b1:
	im = *(*int32)(unsafe.Add(a, uint32(l3)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 3 < uint32(im-aQ) {
		aR = aQ
		goto cW
	}
	cK = 1
	Fn255(m, l3, aQ, 4, cK, cK)
	a = m.M
	in = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aR = in
cW:
	io = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(io+aR))) = 1702195828
	cL = aR + 4
	goto b3
S:
	iu = *(*int32)(unsafe.Add(a, uint32(l3)))
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 3 < uint32(iu-aS) {
		aT = aS
		goto cX
	}
	cN = 1
	Fn255(m, l3, aS, 4, cN, cN)
	a = m.M
	iv = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aT = iv
cX:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = aT + 4
	iw = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(iw+aT))) = 1819047278
	goto d
cY:
	if -1 < base.I64_reinterpret_f64(S) {
		goto cZ
	}
	is = m.G1
	Fn742(m, l0, l3, is+41899, 9)
	a = m.M
	goto d
c0:
	ir = m.G1
	Fn742(m, l0, l3, ir+75025, 3)
	a = m.M
	goto d
b0:
	switch cM & 255 {
	default:
		goto S
	case 1:
		goto O
	case 2:
		goto cY
	}
bZ:
	switch cM & 255 {
	default:
		goto S
	case 1:
		goto O
	case 2:
		goto c0
	}
cZ:
	it = m.G1
	Fn742(m, l0, l3, it+41908, 8)
	a = m.M
	goto d
bX:
	iz = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn742(m, b+288, l3, cO, iz)
	a = m.M
	iA = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if iA != -1 {
		iB = *(*int32)(unsafe.Add(a, uint32(b)+296))
		*(*int32)(unsafe.Add(a, uint32(b)+72)) = iB
		mz = *(*int64)(unsafe.Add(a, uint32(b)+288))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = mz
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	goto N
bY:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
bU:
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fl
	X = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	Y = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	if Y == 0 {
		goto h
	}
	cR = *(*int32)(unsafe.Add(a, uint32(Y)))
	if cR < 1073741824 {
		goto bn
	}
	goto h
bS:
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fm
	Z = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	aa = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	if aa == 0 {
		goto i
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aa)))
	if cU < 1073741824 {
		goto bm
	}
	goto i
bQ:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fn
	cW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cW {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cW + 1
c1:
	A = Fn361(m, F)
	a = m.M
m:
	Fn297(m, b+288, A)
	a = m.M
	iH = *(*int32)(unsafe.Add(a, uint32(b)+288))
	switch iH {
	case 0:
		goto c2
	default:
	case 2:
		goto c3
	}
	mB = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = mE
	aU = m.G1
	iI = m.G0
	l = iI - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(l))) = aU + 206143
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aU + 525444
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = b + 128
	cX = m.G2
	fo = 32
	cY = 8
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = base.I64_extend_i32_u(cX+28)<<(uint(fo)%64) | base.I64_extend_i32_u(l+cY)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = base.I64_extend_i32_u(cX+cY)<<(uint(fo)%64) | base.I64_extend_i32_u(l)
	iJ = m.G1
	Fn217(m, iJ+3518, l+16, aU+526388)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c2:
	iK = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = iK
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 112
	Fn831(m, b+288, b+32, b+128)
	a = m.M
	iL = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if iL == -1 {
		goto c4
	}
	iM = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = iM
	mG = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mG
	aV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	c1 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < c1 {
		goto T
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = c2
	if c2 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
T:
	c3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c3 {
		goto U
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c4
	if c4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
U:
	Fn363(m, b+64)
	a = m.M
	goto a
c3:
	cZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cZ {
		goto V
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c0
	if c0 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
V:
	mF = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = mF
	Fn728(m, l0, b+288)
	a = m.M
	Fn363(m, b+64)
	a = m.M
	goto a
c4:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+112))
	c5 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < c5 {
		goto m
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = c6
	if c6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	goto m
bP:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fp
	B = Fn366(m, U)
	a = m.M
n:
	Fn297(m, b+288, B)
	a = m.M
	iO = *(*int32)(unsafe.Add(a, uint32(b)+288))
	switch iO {
	case 0:
		goto c5
	default:
	case 2:
		goto c6
	}
	mH = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = mK
	aX = m.G1
	iP = m.G0
	n = iP - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(n))) = aX + 206177
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aX + 525444
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = b + 128
	c8 = m.G2
	fq = 32
	c9 = 8
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = base.I64_extend_i32_u(c8+28)<<(uint(fq)%64) | base.I64_extend_i32_u(n+c9)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = base.I64_extend_i32_u(c8+c9)<<(uint(fq)%64) | base.I64_extend_i32_u(n)
	iQ = m.G1
	Fn217(m, iQ+3518, n+16, aX+526404)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c5:
	iR = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = iR
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 112
	Fn831(m, b+288, b+32, b+128)
	a = m.M
	iS = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if iS == -1 {
		goto c7
	}
	iT = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = iT
	mM = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mM
	aY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dc = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < dc {
		goto W
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = dd
	if dd != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
W:
	de = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < de {
		goto X
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = df
	if df != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
X:
	Fn363(m, b+64)
	a = m.M
	goto a
c6:
	da = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < da {
		goto Y
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = db
	if db != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Y:
	mL = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = mL
	Fn728(m, l0, b+288)
	a = m.M
	Fn363(m, b+64)
	a = m.M
	goto a
c7:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dg = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dg {
		goto n
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dh
	if dh != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	goto n
bN:
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fr
	ab = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	ac = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	if ac == 0 {
		goto j
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ac)))
	if dj < 1073741824 {
		goto bl
	}
	goto j
bL:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
bJ:
	mT = *(*int64)(unsafe.Add(a, uint32(b)+292))
	*(*int64)(unsafe.Add(a, uint32(b))) = mT
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iZ
	Fn833(m, b+288, b, l4, l3)
	a = m.M
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if i0 != -1 {
		i1 = *(*int32)(unsafe.Add(a, uint32(b)+296))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i1
		mU = *(*int64)(unsafe.Add(a, uint32(b)+288))
		*(*int64)(unsafe.Add(a, uint32(l0))) = mU
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
H:
	jc = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	jd = 123
	*(*uint8)(unsafe.Add(a, uint32(jc+a6))) = uint8(jd)
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = a6 + 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = base.I64_extend_i32_u(l3)<<32 | 256
	je = m.G1
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(je)+uint32(_consts[13]))))
	if jf == 3 {
		goto c8
	}
	Fn402(m)
	a = m.M
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	jg = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if a1 != jg {
		goto Z
	}
	ds = u
c9:
	jh = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if jh == -1 {
		goto bk
	}
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = a7
	ji = m.Env.PyDict_Next(m, ds, b+68, b+128, b+288)
	a = m.M
	if ji == a7 {
		goto da
	}
	jj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = jj + -1
	s = *(*int32)(unsafe.Add(a, uint32(b)+128))
	dt = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dt {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = dt + 1
db:
	t = *(*int32)(unsafe.Add(a, uint32(b)+288))
	du = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < du {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = du + 1
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	Fn451(m, b+288, b+244, l4)
	a = m.M
	jk = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if jk != 1 {
		goto dd
	}
	mV = *(*int64)(unsafe.Add(a, uint32(b)+296))
	mW = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = mY
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = mV
	Fn623(m, b+32, b+128)
	a = m.M
f:
	dN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dN {
		goto aa
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dO
	if dO != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aa:
	dP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dP {
		goto ab
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dQ
	if dQ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ab:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dR = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dR {
		goto ac
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = dS
	if dS != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
ac:
	jM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if jM == -1 {
		goto g
	}
de:
	jN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = jN
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = m1
	goto a
df:
	jb = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	a6 = jb
	goto H
bH:
	dp = *(*int32)(unsafe.Add(a, uint32(l3)))
	i6 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	dq = 8
	dr = dp << 1
	if uint32(a3) < uint32(dr) {
		goto dg
	}
	a4 = a3
dh:
	if uint32(a4) < uint32(dq) {
		goto di
	}
	a5 = a4
dj:
	Fn259(m, C+4, dp, i6, a5, ad, ad)
	a = m.M
	i7 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if i7 != 1 {
		goto dk
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	i9 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	Fn257(m, i8, i9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dg:
	a4 = dr
	goto dh
di:
	a5 = dq
	goto dj
dk:
	ja = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = a5
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = ja
	m.G0 = C + 16
	goto df
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
Z:
	d2 = m.G1
	jQ = m.G0
	v = jQ - 32
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = d2 + 50068
	jR = 1
	*(*uint16)(unsafe.Add(a, uint32(v)+28)) = uint16(jR)
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = d2 + 495428
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = v + 12
	Fn2771(m, v+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dl:
	goto Z
c:
	dX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dX {
		goto ad
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dY
	if dY != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ad:
	dZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dZ {
		goto ae
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d0
	if d0 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ae:
	jO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	jP = *(*int32)(unsafe.Add(a, uint32(d1)+8))
	if jO == jP {
		ds = d1
		goto c9
	}
	goto dl
dm:
	ai = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = dG
	aj = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = dH
	if aj == 0 {
		goto o
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dT {
		goto o
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dU
	if dU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
o:
	if ai == 0 {
		goto c
	}
	dV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dV {
		goto c
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dW
	if dW != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto c
dd:
	jF = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if jF != 1 {
		goto c
	}
	jG = *(*int32)(unsafe.Add(a, uint32(b)+296))
	dG = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	jH = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = jH
	dH = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = jG
	jI = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[14])))
	dI = jJ + 8
	Fn834(m, b+288, b+232, b+244, dI, b+112, dI, l4)
	a = m.M
	jK = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if jK == -1 {
		goto dm
	}
	jL = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jL
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = m0
	ag = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = dG
	ah = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = dH
	if ah == 0 {
		goto p
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dJ {
		goto p
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dK
	if dK != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
p:
	if ag == 0 {
		goto f
	}
	dL = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dL {
		goto f
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dM
	if dM != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto f
da:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dv = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < dv {
		goto af
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = dw
	if dw != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
af:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if dx&1 != 0 {
		goto bj
	}
	if dx&65280 == 0 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+236))
	R = d + 12
	jl = *(*int32)(unsafe.Add(a, uint32(R)+8))
	a9 = jl + -1
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = a9
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(R)+12)))
	if jm != 0 {
		goto dn
	}
	jn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = jn
q:
	jw = *(*int32)(unsafe.Add(a, uint32(d)))
	if jw != K {
		bi = K
		goto do
	}
	bh = 1
	Fn255(m, d, K, bh, bh, bh)
	a = m.M
	jx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bi = jx
do:
	jy = 255
	*(*uint8)(unsafe.Add(a, uint32(b+112))) = uint8(jy)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bi + 1
	jz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jA = 125
	*(*uint8)(unsafe.Add(a, uint32(jz+bi))) = uint8(jA)
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	if jB == 255 {
		goto g
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 4294967296
	jC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = jC + 517956
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b + 128
	jD = Fn753(m, b+64, b+288)
	a = m.M
	if jD != 0 {
		goto bi
	}
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+132))
	dE = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bK&255 != 3 {
		goto dp
	}
	dF = base.I32_wrap_i64(int64(uint64(bK) >> 32))
	jE = *(*int32)(unsafe.Add(a, uint32(dF)+12))
	m.T0[jE].(func(*base.Module, int32))(m, dF)
	a = m.M
dp:
	if dE == -1 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = mZ
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dE
	goto de
dn:
	jo = *(*int32)(unsafe.Add(a, uint32(d)))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if jo != ba {
		bc = ba
		goto dq
	}
	bb = 1
	Fn255(m, d, ba, bb, bb, bb)
	a = m.M
	jp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bc = jp
dq:
	ae = bc + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ae
	dy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jq = 10
	*(*uint8)(unsafe.Add(a, uint32(dy+bc))) = uint8(jq)
	if a9 == 0 {
		K = ae
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if J == 0 {
		K = ae
		goto q
	}
	jr = *(*int32)(unsafe.Add(a, uint32(R)))
	js = *(*int32)(unsafe.Add(a, uint32(d)))
	bd = js
	dz = a9
	af = ae
	dA = dy
dr:
	if uint32(J) <= uint32(bd-af) {
		dC = bd
		be = af
		bf = dA
		goto ds
	}
	dB = 1
	Fn255(m, d, af, J, dB, dB)
	a = m.M
	jt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ju = *(*int32)(unsafe.Add(a, uint32(d)))
	jv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dC = ju
	be = jv
	bf = jt
ds:
	if J == 0 {
		goto dt
	}
	base.MemoryCopy(m, bf+be, jr, J)
dt:
	bg = be + J
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bg
	dD = dz + -1
	if dD != 0 {
		bd = dC
		dz = dD
		af = bg
		dA = bf
		goto dr
	}
	K = bg
	goto q
by:
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fu
	ak = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	al = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	if al == 0 {
		goto k
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(al)))
	if d6 < 1073741824 {
		goto bh
	}
	goto k
bv:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	j8 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if j8 == 0 {
		goto a
	}
	m.Env.Free(m, bk)
	a = m.M
	goto a
bu:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
bs:
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+197)))
	if kf != 0 {
		goto du
	}
	kg = *(*int32)(unsafe.Add(a, uint32(l2)))
	L = *(*int32)(unsafe.Add(a, uint32(kg)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741824 <= ec {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ec + 1
dv:
	ed = m.G2
	ee = b + 128
	Fn345(m, ee, L)
	a = m.M
	fv = 32
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_extend_i32_u(ed+42)<<(uint(fv)%64) | base.I64_extend_i32_u(ee)
	ef = m.G1
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = base.I64_extend_i32_u(ed+8)<<(uint(fv)%64) | base.I64_extend_i32_u(ef+500312)
	Fn835(m, b+100, ef+2937, b+288)
	a = m.M
	kh = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ki = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn348(m, kh, ki)
	a = m.M
	eg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eg {
		goto ag
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eh
	if eh != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ag:
	Fn653(m, b+288, b+100)
	a = m.M
	kj = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = kj
	nb = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = nb
	goto a
bt:
	am = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am
	Fn718(m, l0, b+32, l3, l4)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ea {
		goto a
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eb
	if eb != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	goto a
du:
	kk = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn393(m, b+288, kk)
	a = m.M
	kl = *(*int32)(unsafe.Add(a, uint32(b)+288))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+292))
	km = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Fn742(m, l0, l3, ei, km)
	a = m.M
	if kl < 1 {
		goto a
	}
	m.Env.Free(m, ei)
	a = m.M
	goto a
bf:
	D = *(*int32)(unsafe.Add(a, uint32(b)+292))
	x = b + 296
	bp = 0
dw:
	Fn297(m, b+288, D)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if ev == 2 {
		goto dx
	}
	kA = *(*int32)(unsafe.Add(a, uint32(b)+292))
	nu = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = nx
	if ev&1 == 0 {
		goto dy
	}
	ny = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = nA
	nB = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = nB
	Fn620(m, b+128, b+288)
	a = m.M
	nC = *(*int64)(unsafe.Add(a, uint32(b)+128))
	kB = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = kB
	*(*int64)(unsafe.Add(a, uint32(l0))) = nC
r:
	eA = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eA {
		goto ah
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eB
	if eB != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ah:
	Fn407(m, b+32)
	a = m.M
	goto a
ai:
	br = *(*int32)(unsafe.Add(a, uint32(b)+244))
	eC = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < eC {
		goto aj
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = eD
	if eD != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aj:
	bp = bp + 1
	goto dw
dz:
	Fn363(m, b+288)
	a = m.M
	goto ai
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = kA
	Fn410(m, b+288, b+32, bp)
	a = m.M
	kC = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if kC != 1 {
		goto dA
	}
	nE = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = nF
	nG = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = nG
	nH = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = nH
	Fn620(m, b+112, b+128)
	a = m.M
	nI = *(*int64)(unsafe.Add(a, uint32(b)+112))
	kD = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = kD
	*(*int64)(unsafe.Add(a, uint32(l0))) = nI
dB:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+244))
	ey = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ey {
		goto r
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = ez
	if ez != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	goto r
dx:
	ew = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ew {
		goto ak
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ex
	if ex != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ak:
	nD = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = nD
	Fn728(m, l0, b+288)
	a = m.M
	Fn407(m, b+32)
	a = m.M
	goto a
dA:
	kE = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if kE != 1 {
		goto ai
	}
	kF = *(*int32)(unsafe.Add(a, uint32(b)+296))
	nJ = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	kG = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = kG
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = kF
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = nJ
	kH = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = kH + 43
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b + 244
	Fn831(m, b+128, b+232, b+112)
	a = m.M
	kI = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if kI == -1 {
		goto dz
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = kJ
	nK = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = nK
	Fn363(m, b+288)
	a = m.M
	goto dB
bd:
	E = *(*int32)(unsafe.Add(a, uint32(b)+292))
	y = b + 296
	bs = 0
dC:
	Fn297(m, b+288, E)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if eH == 2 {
		goto dD
	}
	kM = *(*int32)(unsafe.Add(a, uint32(b)+292))
	nU = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = nW
	nX = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = nX
	if eH&1 == 0 {
		goto dE
	}
	nY = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = nY
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n0
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = n1
	Fn620(m, b+128, b+288)
	a = m.M
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	kN = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = kN
	*(*int64)(unsafe.Add(a, uint32(l0))) = n2
s:
	eM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eM {
		goto al
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eN
	if eN != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
al:
	Fn407(m, b+32)
	a = m.M
	goto a
am:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+244))
	eO = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < eO {
		goto an
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = eP
	if eP != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
an:
	bs = bs + 1
	goto dC
dF:
	Fn363(m, b+288)
	a = m.M
	goto am
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = kM
	Fn410(m, b+288, b+32, bs)
	a = m.M
	kO = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if kO != 1 {
		goto dG
	}
	n4 = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = n7
	Fn620(m, b+112, b+128)
	a = m.M
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	kP = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = kP
	*(*int64)(unsafe.Add(a, uint32(l0))) = n8
dH:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+244))
	eK = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < eK {
		goto s
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = eL
	if eL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	goto s
dD:
	eI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eI {
		goto ao
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eJ
	if eJ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ao:
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = n3
	Fn728(m, l0, b+288)
	a = m.M
	Fn407(m, b+32)
	a = m.M
	goto a
dG:
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if kQ != 1 {
		goto am
	}
	kR = *(*int32)(unsafe.Add(a, uint32(b)+296))
	n9 = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	kS = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = kS
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = kR
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n9
	kT = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = kT + 43
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b + 244
	Fn831(m, b+128, b+232, b+112)
	a = m.M
	kU = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if kU == -1 {
		goto dF
	}
	kV = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = kV
	oa = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = oa
	Fn363(m, b+288)
	a = m.M
	goto dH
A:
	if 1073741823 < bB {
		goto ap
	}
	e2 = bB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = e2
	if e2 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ap:
	oi = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = oi
	Fn728(m, l0, b+288)
	a = m.M
	Fn407(m, b+64)
	a = m.M
	goto a
dI:
	k4 = *(*int32)(unsafe.Add(a, uint32(j)))
	bB = k4
	goto A
aq:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+232))
	eZ = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < eZ {
		goto ar
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = e0
	if e0 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
ar:
	e1 = bw + 1
	if eT != e1 {
		bw = e1
		bx = bx + 4
		goto a9
	}
	goto dI
dJ:
	Fn363(m, b+288)
	a = m.M
	goto aq
bb:
	kY = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if kY != 1 {
		goto aq
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	og = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = k0
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = kZ
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = og
	k1 = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = k1 + 43
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 232
	Fn831(m, b+128, b+112, b+32)
	a = m.M
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if k2 == -1 {
		goto dJ
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k3
	oh = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = oh
	Fn363(m, b+288)
	a = m.M
	goto bc
w:
	if 1073741823 < bJ {
		goto as
	}
	fh = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fh
	if fh != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
as:
	oq = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = oq
	Fn728(m, l0, b+288)
	a = m.M
	Fn407(m, b+64)
	a = m.M
	goto a
dK:
	le = *(*int32)(unsafe.Add(a, uint32(e)))
	bJ = le
	goto w
at:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+232))
	fc = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < fc {
		goto au
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = fd
	if fd != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
au:
	fe = bF + 1
	ff = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(bD) < uint32(ff) {
		goto dL
	}
	fg = ff
dM:
	if uint32(fe) < uint32(fg) {
		bE = bE + 4
		bF = fe
		goto a4
	}
	goto dK
dN:
	Fn363(m, b+288)
	a = m.M
	goto at
a6:
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if k8 != 1 {
		goto at
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	oo = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	la = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = la
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = k9
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = oo
	lb = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = lb + 43
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 232
	Fn831(m, b+128, b+112, b+32)
	a = m.M
	lc = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if lc == -1 {
		goto dN
	}
	ld = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ld
	op = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = op
	Fn363(m, b+288)
	a = m.M
	goto a7
dL:
	fg = bD
	goto dM
aY:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
}
func Fn1218(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var fB, b, fC, ap, bL, bM, fD, z, aq, bN, bO, fE, bP, bQ, ar, as int32
	var fF, fG, fH, fI, fJ, at, fK, bR, bS, bT, bU, fL, fM, fN, bV, fO int32
	var au, fP, fQ, fR, bW, fS, fT, fU, T, fV, fW, fX, bX, fY, fZ, f0 int32
	var bY, bZ, f1, f2, f3, f4, b0, f5, f6, f7, e, f8, f9, ga, b1, gb int32
	var gc, gd, j, ge, gf, gg, b2, gh, gi, gj, gk, F, b3, gl, gm, gn int32
	var gp, b4, gq, gr, gs, gt, U, b5, gu, gv, gw, gx, b6, gy, gz, gA int32
	var b7, av, V, gB, gC, gD, gE, gF, W, b8, gG, b9, f, gH, u, gI int32
	var gJ, gK, ca, gL, gM, gN, G, cb, gO, gP, gQ, gR, cc, gS, gT, cd int32
	var aw, gU, ax, gV, gW, gX, gY, gZ, ce, ay, cf, g0, cg, g1, g2, g int32
	var g3, az, g4, aA, ch, g5, ci, g6, g7, h, g8, aB, g9, aC, cj, ha int32
	var ck, hb, hc, i, hd, aD, he, aE, cl, hf, hg, N, aF, hh, H, hi int32
	var cm, hj, hk, hl, hm, cn, co, cp, hn, ho, hp, hq, aG, hr, hs, ht int32
	var cq, hu, hv, k, hw, hx, hy, cr, hz, cs, hA, I, hB, c, aH, hC int32
	var hD, hE, hF, hG, ct, cu, hH, hI, cv, cw, cx, cy, aI, hJ, hK, hL int32
	var cz, hM, hN, O, aJ, hO, aK, hP, hQ, hR, hS, hT, cA, aL, cB, hU int32
	var aM, hV, hW, hX, cC, hY, hZ, P, cD, cE, h0, h1, aN, cF, h2, h3 int32
	var h4, h5, cG, h6, h7, h8, h9, Q, ia, ib, ic, id, ie, ig, ih, aO int32
	var cH, ii, aP, ij, cI, cJ, ik, il, im, aQ, cK, in, aR, io, cL, ip int32
	var iq, cM, ir, is, it, iu, aS, cN, iv, aT, iw, cO, ix, iy, iz, iA int32
	var iB, iC, iD, iE, iF, cP, cQ, X, Y, cR, cS, cT, Z, aa, cU, iG int32
	var cV, cW, A, iH, aU, iI, l, cX, cY, iJ, cZ, c0, iK, iL, iM, aV int32
	var c1, c2, c3, c4, aW, c5, c6, iN, c7, B, iO, aX, iP, n, c8, c9 int32
	var iQ, da, db, iR, iS, iT, aY, dc, dd, de, df, aZ, dg, dh, iU, di int32
	var ab, ac, dj, dk, dl, iV, a0, iW, iX, iY, dm, iZ, i0, i1, dn, a1 int32
	var i2, i3, i4, a2, ad, i5, C, a3, do, dp, i6, dq, dr, a4, a5, i7 int32
	var i8, i9, ja, jb, a6, jc, jd, je, jf, jg, ds, jh, a7, ji, jj, s int32
	var dt, t, du, jk, a8, dv, dw, dx, d, R, jl, a9, jm, jn, jo, ba int32
	var bb, jp, bc, ae, dy, jq, J, jr, js, bd, dz, af, dA, dB, jt, ju int32
	var jv, dC, be, bf, bg, dD, K, jw, bh, jx, bi, jy, jz, jA, jB, jC int32
	var jD, dE, dF, jE, jF, jG, dG, jH, dH, jI, jJ, dI, jK, jL, ag, ah int32
	var dJ, dK, dL, dM, dN, dO, dP, dQ, bj, dR, dS, jM, jN, ai, aj, dT int32
	var dU, dV, dW, dX, dY, dZ, d0, jO, d1, jP, d2, jQ, v, jR, jS, jT int32
	var jU, jV, jW, jX, jY, jZ, j0, j1, j2, d3, d4, d5, ak, al, d6, j3 int32
	var j4, d7, j5, bk, j6, d8, j7, j8, j9, ka, kb, d9, kc, kd, ke, am int32
	var ea, eb, kf, kg, L, ec, ed, ee, ef, kh, ki, eg, eh, kj, kk, kl int32
	var ei, km, bl, kn, o, ej, ek, ko, bm, kp, p, el, em, kq, bn, kr int32
	var q, en, eo, ks, ep, kt, w, ku, eq, bo, kv, r, er, es, kw, kx int32
	var et, eu, ky, kz, D, x, bp, ev, kA, kB, ew, ex, kC, kD, kE, kF int32
	var kG, kH, kI, kJ, bq, ey, ez, eA, eB, br, eC, eD, eE, eF, eG, kK int32
	var kL, E, y, bs, eH, kM, kN, eI, eJ, kO, kP, kQ, kR, kS, kT, kU int32
	var kV, bt, eK, eL, eM, eN, bu, eO, eP, eQ, bv, eR, eS, eT, an, bw int32
	var bx, by, eU, kW, kX, kY, kZ, k0, k1, k2, k3, bz, eV, eW, eX, eY int32
	var bA, eZ, e0, e1, k4, bB, e2, e3, bC, e4, e5, bD, ao, e6, bE, bF int32
	var k5, bG, e7, k6, k7, k8, k9, la, lb, lc, ld, bH, e8, e9, fa, fb int32
	var bI, fc, fd, fe, ff, fg, le, bJ, fh, lf, lg, lh, fi, fj, li, lj int32
	var lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, lz int64
	var lA, lB, lC, lD, lE, lF, fk, lG, lH, lI, lJ, lK, lL, lM, lN, lO int64
	var lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l5, l6, l7, l8, l9 int64
	var ma, mb, mc, md, me, mf, mg, mh, mi, mj, mk, ml, mm, mn, mo, mp int64
	var mq, mr, ms, mt, mu, mv, mw, mx, my, mz, mA, fl, fm, fn, mB, mC int64
	var mD, mE, fo, mF, mG, fp, mH, mI, mJ, mK, fq, mL, mM, mN, fr, fs int64
	var mO, mP, mQ, mR, mS, ft, mT, mU, mV, mW, mX, mY, bK, mZ, m0, m1 int64
	var m2, m3, fu, m4, m5, m6, m7, m8, m9, na, fv, nb, fw, nc, nd, ne int64
	var nf, fx, ng, nh, ni, nj, fy, fz, nk, nl, nm, nn, no, np, nq, nr int64
	var ns, nt, nu, nv, nw, nx, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH int64
	var nI, nJ, nK, nL, nM, nN, nO, fA, nP, nQ, nR, nS, nT, nU, nV, nW int64
	var nX, nY, nZ, n0, n1, n2, n3, n4, n5, n6, n7, n8, n9, oa, ob, oc int64
	var od, oe, of, og, oh, oi, oj, ok, ol, om, on, oo, op, oq, or, os int64
	var ot, ou, ov, ow, ox, oy, oz, oA, oB, oC, oD, oE, oF, oG, oH, oI int64
	var oJ int64
	var S, oK float64
	fB = m.G0
	b = fB - 336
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
	fC = *(*int32)(unsafe.Add(a, uint32(l3)))
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 3 < uint32(fC-ap) {
		at = ap
		goto t
	}
	bL = 4
	bM = 1
	fD = m.G0
	z = fD - 16
	m.G0 = z
	aq = bL + ap
	if uint32(bL) <= uint32(aq) {
		goto aX
	}
	bN = 0
	Fn257(m, bN, bN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 336
	return
b:
	li = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if li == -1 {
		goto aY
	}
	lj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = lj
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = oJ
	goto a
u:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
aZ:
	oF = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = oF
	oG = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = oG
	oH = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = oI
	Fn623(m, b+64, b+128)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fi {
		goto b
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fj
	if fj != 0 {
		goto b
	}
	goto u
a0:
	oA = *(*int64)(unsafe.Add(a, uint32(Q)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = oA
	oB = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = oD
	Fn620(m, b+64, b+128)
	a = m.M
	lh = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = lh
	oE = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = oE
	goto a
a1:
	ov = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ow
	ox = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = oy
	Fn620(m, b+64, b+128)
	a = m.M
	lg = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = lg
	oz = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = oz
	goto a
a2:
	or = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = or
	os = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = os
	ot = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ou
	Fn620(m, b+64, b+128)
	a = m.M
	lf = *(*int32)(unsafe.Add(a, uint32(b)+64))
	oK = *(*float64)(unsafe.Add(a, uint32(b)+68))
	*(*float64)(unsafe.Add(a, uint32(l0)+4)) = oK
	*(*int32)(unsafe.Add(a, uint32(l0))) = lf
	goto a
h:
	if X == 0 {
		goto v
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e3 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = e3 + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 335
	bC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bC {
		e5 = bC
		goto a3
	}
	e4 = bC + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = e4
	e5 = e4
a3:
	bD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bD == 0 {
		bJ = e5
		goto w
	}
	ao = b + 296
	e6 = 0
	bE = e6
	bF = e6
a4:
	k5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(k5+bE)))
	e7 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < e7 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = e7 + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bG
	Fn410(m, b+288, b+64, bF)
	a = m.M
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if k6 != 1 {
		goto a6
	}
	oj = *(*int64)(unsafe.Add(a, uint32(ao)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(ao)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ok
	ol = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ol
	om = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = om
	Fn620(m, b+32, b+128)
	a = m.M
	on = *(*int64)(unsafe.Add(a, uint32(b)+32))
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k7
	*(*int64)(unsafe.Add(a, uint32(l0))) = on
a7:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+232))
	e8 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < e8 {
		goto x
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = e9
	if e9 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
x:
	fa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fa {
		goto y
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fb
	if fb != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	Fn407(m, b+64)
	a = m.M
	goto a
i:
	if Z == 0 {
		goto z
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eQ {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = eQ + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 335
	bv = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bv {
		eS = bv
		goto a8
	}
	eR = bv + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = eR
	eS = eR
a8:
	eT = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if eT == 0 {
		bB = eS
		goto A
	}
	an = b + 296
	bw = 0
	bx = j + 16
a9:
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	eU = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < eU {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = eU + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = by
	Fn410(m, b+288, b+64, bw)
	a = m.M
	kW = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if kW != 1 {
		goto bb
	}
	ob = *(*int64)(unsafe.Add(a, uint32(an)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(an)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = oc
	od = *(*int64)(unsafe.Add(a, uint32(an)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = od
	oe = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = oe
	Fn620(m, b+32, b+128)
	a = m.M
	of = *(*int64)(unsafe.Add(a, uint32(b)+32))
	kX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = kX
	*(*int64)(unsafe.Add(a, uint32(l0))) = of
bc:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+232))
	eV = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < eV {
		goto B
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = eW
	if eW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
B:
	eX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eX {
		goto C
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eY
	if eY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	Fn407(m, b+64)
	a = m.M
	goto a
j:
	if ab == 0 {
		goto D
	}
	eF = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eF {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = eF + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 335
	eG = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eG
	Fn406(m, b+288, b7)
	a = m.M
	kK = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if kK != eG {
		goto bd
	}
	nP = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = nQ
	nR = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = nS
	Fn620(m, b+64, b+128)
	a = m.M
	nT = *(*int64)(unsafe.Add(a, uint32(b)+64))
	kL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = kL
	*(*int64)(unsafe.Add(a, uint32(l0))) = nT
	Fn407(m, b+32)
	a = m.M
	goto a
be:
	nL = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = nN
	nO = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = nO
	Fn620(m, b+64, b+128)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eE
	fA = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fA
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = eE
	*(*int64)(unsafe.Add(a, uint32(l0))) = fA
	goto a
k:
	if ak == 0 {
		goto E
	}
	et = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < et {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = et + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = al
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 335
	Fn406(m, b+288, aJ)
	a = m.M
	ky = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if ky != 1 {
		goto bf
	}
	np = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ns
	Fn620(m, b+64, b+128)
	a = m.M
	nt = *(*int64)(unsafe.Add(a, uint32(b)+64))
	kz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = kz
	*(*int64)(unsafe.Add(a, uint32(l0))) = nt
	Fn407(m, b+32)
	a = m.M
	goto a
bg:
	nk = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = nn
	Fn620(m, b+64, b+128)
	a = m.M
	no = *(*int64)(unsafe.Add(a, uint32(b)+64))
	kx = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = kx
	*(*int64)(unsafe.Add(a, uint32(l0))) = no
	goto a
bh:
	*(*int32)(unsafe.Add(a, uint32(al))) = d6 + 1
	goto k
bi:
	bo = m.G1
	kv = m.G0
	r = kv - 32
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(r))) = bo + 461777
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = bo + 495332
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = b + 335
	er = m.G2
	fz = 32
	es = 8
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = base.I64_extend_i32_u(er+28)<<(uint(fz)%64) | base.I64_extend_i32_u(r+es)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = base.I64_extend_i32_u(er+es)<<(uint(fz)%64) | base.I64_extend_i32_u(r)
	kw = m.G1
	Fn217(m, kw+3518, r+16, bo+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	eq = m.G1
	Fn217(m, eq+211140, 81, eq+517260)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	ep = m.G1
	kt = m.G0
	w = kt - 32
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ep + 50028
	ku = 1
	*(*uint16)(unsafe.Add(a, uint32(w)+28)) = uint16(ku)
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = ep + 495412
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = w + 12
	Fn2771(m, w+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	*(*int32)(unsafe.Add(a, uint32(ac))) = dj + 1
	goto j
bm:
	*(*int32)(unsafe.Add(a, uint32(aa))) = cU + 1
	goto i
bn:
	*(*int32)(unsafe.Add(a, uint32(Y))) = cR + 1
	goto h
bo:
	ng = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = nj
	bn = m.G1
	kr = m.G0
	q = kr - 32
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(q))) = bn + 475794
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bn + 492608
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = b + 128
	en = m.G2
	fy = 32
	eo = 8
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = base.I64_extend_i32_u(en+28)<<(uint(fy)%64) | base.I64_extend_i32_u(q+eo)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = base.I64_extend_i32_u(en+eo)<<(uint(fy)%64) | base.I64_extend_i32_u(q)
	ks = m.G1
	Fn217(m, ks+3518, q+16, bn+494656)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	nc = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = nf
	bm = m.G1
	kp = m.G0
	p = kp - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(p))) = bm + 475794
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bm + 492608
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = b + 128
	el = m.G2
	fx = 32
	em = 8
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = base.I64_extend_i32_u(el+28)<<(uint(fx)%64) | base.I64_extend_i32_u(p+em)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = base.I64_extend_i32_u(el+em)<<(uint(fx)%64) | base.I64_extend_i32_u(p)
	kq = m.G1
	Fn217(m, kq+3518, p+16, bm+514844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	Fn193(m, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
br:
	bl = m.G1
	kn = m.G0
	o = kn - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(o))) = bl + 461777
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bl + 495332
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = b + 335
	ej = m.G2
	fw = 32
	ek = 8
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = base.I64_extend_i32_u(ej+28)<<(uint(fw)%64) | base.I64_extend_i32_u(o+ek)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = base.I64_extend_i32_u(ej+ek)<<(uint(fw)%64) | base.I64_extend_i32_u(o)
	ko = m.G1
	Fn217(m, ko+3518, o+16, bl+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	d9 = *(*int32)(unsafe.Add(a, uint32(l4)+184))
	if d9 == 0 {
		goto bs
	}
	kc = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn391(m, b+288, kc, d9)
	a = m.M
	kd = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if kd == 0 {
		goto bt
	}
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = m9
	Fn620(m, b+64, b+128)
	a = m.M
	na = *(*int64)(unsafe.Add(a, uint32(b)+64))
	ke = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ke
	*(*int64)(unsafe.Add(a, uint32(l0))) = na
	goto a
aO:
	j9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn716(m, b+288, j9, l3)
	a = m.M
	ka = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if ka == -1 {
		goto bu
	}
	kb = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = kb
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = m5
	goto a
F:
	Fn390(m, b+128, aN)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(b)+132))
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn712(m, b+288, l3, bk, j6)
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if d8 == -1 {
		goto bv
	}
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+292))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = m4
	*(*int32)(unsafe.Add(a, uint32(l0))) = d8
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if j7 == 0 {
		goto a
	}
	m.Env.Free(m, bk)
	a = m.M
	goto a
aU:
	Fn388(m, b+288, l2)
	a = m.M
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if j3 != 0 {
		goto bg
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	Fn715(m, l0, l3, d7, j5)
	a = m.M
	if j4 == 0 {
		goto a
	}
	m.Env.Free(m, d7)
	a = m.M
	goto a
bw:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
bx:
	Fn698(m, b+288, l3, 0, b)
	a = m.M
	fu = *(*int64)(unsafe.Add(a, uint32(b)+292))
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if d5 == -1 {
		goto by
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fu
	*(*int32)(unsafe.Add(a, uint32(l0))) = d5
	goto a
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = O
	Fn687(m, l0, b+128, l3, l4)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < d3 {
		goto a
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = d4
	if d4 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto a
G:
	Fn620(m, b+288, b+168)
	a = m.M
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j2
	*(*int64)(unsafe.Add(a, uint32(l0))) = m3
	goto a
bA:
	Fn189(m, b+168)
	a = m.M
	goto G
bB:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
aN:
	jV = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn381(m, b+288, jV)
	a = m.M
	jW = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if jW != 0 {
		goto be
	}
	jX = int32(*(*uint16)(unsafe.Add(a, uint32(b)+305)))
	*(*uint16)(unsafe.Add(a, uint32(b)+29)) = uint16(jX)
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+307)))
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(jY)
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+292))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = m2
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = jZ
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+304)))
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(j0)
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+205)))
	Fn708(m, l0, j1, b+16, l3)
	a = m.M
	goto a
bC:
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+204)))
	Fn707(m, l0, jU, l2, l3)
	a = m.M
	goto a
bD:
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+204)))
	Fn697(m, l0, jT, l2, l3)
	a = m.M
	goto a
bE:
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+204)))
	Fn709(m, l0, jS, l2, l3)
	a = m.M
	goto a
bF:
	dn = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dn {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = dn + 1
bG:
	a1 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	i2 = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+24)) = uint8(i2)
	i3 = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = i3 + 1
	i4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i4 != a2 {
		a6 = a2
		goto H
	}
	ad = 1
	i5 = m.G0
	C = i5 - 16
	m.G0 = C
	a3 = ad + a2
	if uint32(ad) <= uint32(a3) {
		goto bH
	}
	do = 0
	Fn257(m, do, do)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	Fn372(m, b+288, aw)
	a = m.M
	iY = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if iY != 1 {
		goto bJ
	}
	mP = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = mS
	Fn620(m, b+64, b+128)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dm
	ft = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ft
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dm
	*(*int64)(unsafe.Add(a, uint32(l0))) = ft
	goto a
I:
	dk = b + 288 | 4
	dl = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dl {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dl + 1
bK:
	iV = m.Env.PyDict_Size(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = iV
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = G
	a0 = *(*int32)(unsafe.Add(a, uint32(dk)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a0
	fs = *(*int64)(unsafe.Add(a, uint32(dk)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fs
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fs
	Fn1223(m, b+128, b+288, l4, l3)
	a = m.M
	iW = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if iW == -1 {
		goto bL
	}
	iX = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = iX
	mO = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mO
	goto a
bM:
	Fn698(m, b+288, l3, 1, av)
	a = m.M
	fr = *(*int64)(unsafe.Add(a, uint32(b)+292))
	di = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if di == -1 {
		goto bN
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fr
	*(*int32)(unsafe.Add(a, uint32(l0))) = di
	goto a
J:
	Fn620(m, b+288, b+256)
	a = m.M
	mN = *(*int64)(unsafe.Add(a, uint32(b)+288))
	iU = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = iU
	*(*int64)(unsafe.Add(a, uint32(l0))) = mN
	goto a
bO:
	Fn189(m, b+256)
	a = m.M
	goto J
K:
	iN = *(*int32)(unsafe.Add(a, uint32(U)+12))
	Fn698(m, b+288, l3, 1, iN)
	a = m.M
	fp = *(*int64)(unsafe.Add(a, uint32(b)+292))
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if c7 == -1 {
		goto bP
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fp
	*(*int32)(unsafe.Add(a, uint32(l0))) = c7
	Fn363(m, b+64)
	a = m.M
	goto a
L:
	iG = *(*int32)(unsafe.Add(a, uint32(F)+12))
	Fn698(m, b+288, l3, 1, iG)
	a = m.M
	fn = *(*int64)(unsafe.Add(a, uint32(b)+292))
	cV = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if cV == -1 {
		goto bQ
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fn
	*(*int32)(unsafe.Add(a, uint32(l0))) = cV
	Fn363(m, b+64)
	a = m.M
	goto a
bR:
	cS = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Fn698(m, b+288, l3, 1, cS)
	a = m.M
	fm = *(*int64)(unsafe.Add(a, uint32(b)+292))
	cT = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if cT == -1 {
		goto bS
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fm
	*(*int32)(unsafe.Add(a, uint32(l0))) = cT
	goto a
bT:
	cP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Fn698(m, b+288, l3, 1, cP)
	a = m.M
	fl = *(*int64)(unsafe.Add(a, uint32(b)+292))
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if cQ == -1 {
		goto bU
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fl
	*(*int32)(unsafe.Add(a, uint32(l0))) = cQ
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = l4 + 206
	Fn1221(m, l0, b+288)
	a = m.M
	goto a
bV:
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+206)))
	iF = *(*int32)(unsafe.Add(a, uint32(T)+8))
	Fn710(m, l0, iE, T+16, iF, l3)
	a = m.M
	goto a
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	cO = m.Env.PyUnicode_AsUTF8AndSize(m, au, b+128)
	a = m.M
	if cO != 0 {
		goto bX
	}
	Fn239(m, b+296)
	a = m.M
	ix = *(*int32)(unsafe.Add(a, uint32(b)+296))
	iy = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = iy
	mw = *(*int64)(unsafe.Add(a, uint32(b)+316))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(b)+308))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(b)+300))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = my
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ix
	Fn623(m, b+64, b+128)
	a = m.M
N:
	iC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if iC == -1 {
		goto bY
	}
	iD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = iD
	mA = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mA
	goto a
ax:
	ip = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn349(m, b+288, ip)
	a = m.M
	iq = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if iq != 0 {
		goto a2
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+296))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+207)))
	if base.F64_ne(S, S) != 0 {
		goto bZ
	}
	if base.F64_eq(base.F64_abs(S), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto b0
	}
O:
	Fn759(m, l0, l3, S)
	a = m.M
d:
	goto a
aw:
	id = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn310(m, b+288, id)
	a = m.M
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(b)+288)))
	if ie != 0 {
		goto a1
	}
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(b)+289)))
	if ig != 0 {
		goto b1
	}
	ih = *(*int32)(unsafe.Add(a, uint32(l3)))
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 4 < uint32(ih-aO) {
		aP = aO
		goto b2
	}
	cH = 1
	Fn255(m, l3, aO, 5, cH, cH)
	a = m.M
	ii = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aP = ii
b2:
	ij = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	cI = ij + aP
	cJ = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(cI))) = ik
	il = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+uint32(_consts[1]))))
	*(*uint8)(unsafe.Add(a, uint32(cI)+4)) = uint8(il)
	cL = aP + 5
b3:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = cL
	goto a
av:
	h9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn342(m, b+288, h9)
	a = m.M
	Q = b + 296
	ia = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if ia != 0 {
		goto a0
	}
	ib = *(*int32)(unsafe.Add(a, uint32(b)+300))
	ic = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Fn692(m, l0, Q, l3)
	a = m.M
	if ic < 1 {
		goto a
	}
	m.Env.Free(m, ib)
	a = m.M
	goto a
aV:
	aN = *(*int32)(unsafe.Add(a, uint32(l2)))
	cF = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	h2 = m.G24
	if cF == h2 {
		goto F
	}
	h3 = m.G24
	h4 = m.Env.PyType_IsSubtype(m, cF, h3)
	a = m.M
	if h4 != 0 {
		goto F
	}
	h5 = m.G24
	cG = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < cG {
		goto b4
	}
	h6 = m.G24
	*(*int32)(unsafe.Add(a, uint32(h6))) = cG + 1
b4:
	h7 = m.G24
	Fn659(m, b+288, aN, h7)
	a = m.M
	mv = *(*int64)(unsafe.Add(a, uint32(b)+288))
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h8
	*(*int64)(unsafe.Add(a, uint32(l0))) = mv
	goto a
aT:
	aM = m.G1
	mo = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = mo
	hV = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b + 335
	if hV != 2 {
		goto b5
	}
	cC = aM + 503340
b6:
	hY = *(*int32)(unsafe.Add(a, uint32(l2)))
	hZ = *(*int32)(unsafe.Add(a, uint32(cC)))
	P = m.Env.PyObject_GetAttr(m, hY, hZ)
	a = m.M
	if P != 0 {
		goto b7
	}
	Fn286(m, b+288)
	a = m.M
	mp = *(*int64)(unsafe.Add(a, uint32(b)+288))
	if mp != 1 {
		goto b8
	}
	mq = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = mt
b9:
	Fn623(m, b+64, b+128)
	a = m.M
l:
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if h0 == -1 {
		goto bw
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h1
	mu = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mu
	goto a
aS:
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	hO = m.Env.PyIter_Check(m, aJ)
	a = m.M
	if 0 < hO {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 15
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aK + 202308
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK + 43254
	hP = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b + 64
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 335
	if hP != 2 {
		goto ca
	}
	hQ = m.G1
	cA = hQ + 604692
cb:
	aL = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cB {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cB + 1
cc:
	Fn659(m, b+288, aJ, aL)
	a = m.M
	mn = *(*int64)(unsafe.Add(a, uint32(b)+288))
	hU = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = hU
	*(*int64)(unsafe.Add(a, uint32(l0))) = mn
	goto a
aR:
	aI = m.G1
	mh = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = mh
	hJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b + 335
	if hJ != 2 {
		goto cd
	}
	cz = aI + 503484
ce:
	hM = *(*int32)(unsafe.Add(a, uint32(l2)))
	hN = *(*int32)(unsafe.Add(a, uint32(cz)))
	O = m.Env.PyObject_GetAttr(m, hM, hN)
	a = m.M
	if O != 0 {
		goto bz
	}
	Fn286(m, b+288)
	a = m.M
	mi = *(*int64)(unsafe.Add(a, uint32(b)+288))
	if mi != 1 {
		goto bA
	}
	mj = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = mm
	goto G
aQ:
	aG = m.G1
	l7 = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = l7
	hr = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b + 335
	if hr != 2 {
		goto cf
	}
	cq = aG + 503468
cg:
	hu = *(*int32)(unsafe.Add(a, uint32(l2)))
	hv = *(*int32)(unsafe.Add(a, uint32(cq)))
	k = m.Env.PyObject_GetAttr(m, hu, hv)
	a = m.M
	if k != 0 {
		goto ch
	}
	Fn286(m, b+288)
	a = m.M
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	if l8 != 1 {
		goto ci
	}
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = mc
cj:
	Fn623(m, b+64, b+200)
	a = m.M
	goto b
aP:
	Fn448(m, b+288, l2)
	a = m.M
	hg = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if hg != 1 {
		goto ck
	}
	lW = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = lZ
	Fn623(m, b+64, b+128)
	a = m.M
e:
	hp = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if hp == -1 {
		goto bB
	}
	hq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = hq
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = l6
	goto a
aM:
	ck = *(*int32)(unsafe.Add(a, uint32(l2)))
	hb = Fn336(m, ck)
	a = m.M
	if hb != 0 {
		goto bC
	}
	hc = m.G0
	i = hc - 80
	m.G0 = i
	Fn447(m, i+8)
	a = m.M
	hd = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if hd != 1 {
		goto cl
	}
	lR = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+72)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+64)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+56)) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = lU
	aD = m.G1
	Fn223(m, aD+205864, 33, i+48, aD+525444, aD+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	ci = *(*int32)(unsafe.Add(a, uint32(l2)))
	g6 = Fn335(m, ci)
	a = m.M
	if g6 != 0 {
		goto bD
	}
	g7 = m.G0
	h = g7 - 80
	m.G0 = h
	Fn447(m, h+8)
	a = m.M
	g8 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if g8 != 1 {
		goto cm
	}
	lM = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(h)+72)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+64)) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+56)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = lP
	aB = m.G1
	Fn223(m, aB+205864, 33, h+48, aB+525444, aB+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	cg = *(*int32)(unsafe.Add(a, uint32(l2)))
	g1 = Fn334(m, cg)
	a = m.M
	if g1 != 0 {
		goto bE
	}
	g2 = m.G0
	g = g2 - 80
	m.G0 = g
	Fn447(m, g+8)
	a = m.M
	g3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if g3 != 1 {
		goto cn
	}
	lH = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+72)) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+64)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = lK
	az = m.G1
	Fn223(m, az+205864, 33, g+48, az+525444, az+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	aw = *(*int32)(unsafe.Add(a, uint32(l2)))
	gU = Fn445(m, aw)
	a = m.M
	if gU != 0 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 15
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ax + 202308
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax + 59405
	gV = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b + 64
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 335
	if gV != 2 {
		goto co
	}
	gW = m.G1
	ce = gW + 604712
cp:
	ay = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cf {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cf + 1
cq:
	Fn659(m, b+288, aw, ay)
	a = m.M
	lG = *(*int64)(unsafe.Add(a, uint32(b)+288))
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g0
	*(*int64)(unsafe.Add(a, uint32(l0))) = lG
	goto a
aI:
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	cb = *(*int32)(unsafe.Add(a, uint32(G)+4))
	gO = m.G27
	if cb == gO {
		goto I
	}
	gP = m.G27
	gQ = m.Env.PyType_IsSubtype(m, cb, gP)
	a = m.M
	if gQ != 0 {
		goto I
	}
	gR = m.G27
	cc = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < cc {
		goto cr
	}
	gS = m.G27
	*(*int32)(unsafe.Add(a, uint32(gS))) = cc + 1
cr:
	gT = m.G27
	Fn274(m, b+296, G, gT)
	a = m.M
	lC = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = lF
	Fn620(m, b+64, b+128)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cd
	fk = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fk
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cd
	*(*int64)(unsafe.Add(a, uint32(l0))) = fk
	goto a
aH:
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	gI = *(*int32)(unsafe.Add(a, uint32(u)+4))
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(gI)+87)))
	if gJ&32 != 0 {
		goto bF
	}
	gK = m.G14
	ca = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < ca {
		goto cs
	}
	gL = m.G14
	*(*int32)(unsafe.Add(a, uint32(gL))) = ca + 1
cs:
	gM = m.G14
	Fn659(m, b+288, u, gM)
	a = m.M
	lB = *(*int64)(unsafe.Add(a, uint32(b)+288))
	gN = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = gN
	*(*int64)(unsafe.Add(a, uint32(l0))) = lB
	goto a
aG:
	b7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	av = m.Env.PyObject_Size(m, b7)
	a = m.M
	if -1 < av {
		goto bM
	}
	V = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if V == 0 {
		goto bO
	}
	gB = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(V)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[10])))
	if gD == 2 {
		goto ct
	}
	Fn187(m, b+335)
	a = m.M
ct:
	gE = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[11])))
	if gC == gF {
		goto bq
	}
	W = b + 256
	b8 = 0
	gG = m.G0
	b9 = 48
	f = gG - b9
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = V
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(b8)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(b8)
	gH = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(gH)
	Fn3039(m, f+36, f+47)
	a = m.M
	lx = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(W)+24)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = ly
	lz = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(W))) = lA
	m.G0 = f + b9
	goto J
aF:
	lv = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	*(*int64)(unsafe.Add(a, uint32(l4)+160)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = lv
	gt = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gt + 43
	U = *(*int32)(unsafe.Add(a, uint32(l2)))
	b5 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	gu = m.G23
	if b5 == gu {
		goto K
	}
	gv = m.G23
	gw = m.Env.PyType_IsSubtype(m, b5, gv)
	a = m.M
	if gw != 0 {
		goto K
	}
	gx = m.G23
	b6 = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < b6 {
		goto cu
	}
	gy = m.G23
	*(*int32)(unsafe.Add(a, uint32(gy))) = b6 + 1
cu:
	gz = m.G23
	Fn659(m, b+288, U, gz)
	a = m.M
	lw = *(*int64)(unsafe.Add(a, uint32(b)+288))
	gA = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = gA
	*(*int64)(unsafe.Add(a, uint32(l0))) = lw
	Fn363(m, b+64)
	a = m.M
	goto a
aE:
	lt = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	*(*int64)(unsafe.Add(a, uint32(l4)+160)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = lt
	gk = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gk + 43
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	gl = m.G22
	if b3 == gl {
		goto L
	}
	gm = m.G22
	gn = m.Env.PyType_IsSubtype(m, b3, gm)
	a = m.M
	if gn != 0 {
		goto L
	}
	gp = m.G22
	b4 = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < b4 {
		goto cv
	}
	gq = m.G22
	*(*int32)(unsafe.Add(a, uint32(gq))) = b4 + 1
cv:
	gr = m.G22
	Fn659(m, b+288, F, gr)
	a = m.M
	lu = *(*int64)(unsafe.Add(a, uint32(b)+288))
	gs = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = gs
	*(*int64)(unsafe.Add(a, uint32(l0))) = lu
	Fn363(m, b+64)
	a = m.M
	goto a
aD:
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	ge = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(ge)+87)))
	if gf&4 != 0 {
		goto bR
	}
	gg = m.G16
	b2 = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < b2 {
		goto cw
	}
	gh = m.G16
	*(*int32)(unsafe.Add(a, uint32(gh))) = b2 + 1
cw:
	gi = m.G16
	Fn659(m, b+288, j, gi)
	a = m.M
	ls = *(*int64)(unsafe.Add(a, uint32(b)+288))
	gj = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = gj
	*(*int64)(unsafe.Add(a, uint32(l0))) = ls
	goto a
aC:
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	f8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(f8)+87)))
	if f9&2 != 0 {
		goto bT
	}
	ga = m.G5
	b1 = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < b1 {
		goto cx
	}
	gb = m.G5
	*(*int32)(unsafe.Add(a, uint32(gb))) = b1 + 1
cx:
	gc = m.G5
	Fn659(m, b+288, e, gc)
	a = m.M
	lr = *(*int64)(unsafe.Add(a, uint32(b)+288))
	gd = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = gd
	*(*int64)(unsafe.Add(a, uint32(l0))) = lr
	goto a
aB:
	bY = *(*int32)(unsafe.Add(a, uint32(l2)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	f1 = m.G21
	if bZ == f1 {
		goto M
	}
	f2 = m.G21
	f3 = m.Env.PyType_IsSubtype(m, bZ, f2)
	a = m.M
	if f3 != 0 {
		goto M
	}
	f4 = m.G21
	b0 = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < b0 {
		goto cy
	}
	f5 = m.G21
	*(*int32)(unsafe.Add(a, uint32(f5))) = b0 + 1
cy:
	f6 = m.G21
	Fn659(m, b+288, bY, f6)
	a = m.M
	lq = *(*int64)(unsafe.Add(a, uint32(b)+288))
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f7
	*(*int64)(unsafe.Add(a, uint32(l0))) = lq
	goto a
aA:
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	fV = *(*int32)(unsafe.Add(a, uint32(T)+4))
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(fV)+87)))
	if fW&8 != 0 {
		goto bV
	}
	fX = m.G25
	bX = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < bX {
		goto cz
	}
	fY = m.G25
	*(*int32)(unsafe.Add(a, uint32(fY))) = bX + 1
cz:
	fZ = m.G25
	Fn659(m, b+288, T, fZ)
	a = m.M
	lp = *(*int64)(unsafe.Add(a, uint32(b)+288))
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f0
	*(*int64)(unsafe.Add(a, uint32(l0))) = lp
	goto a
az:
	au = *(*int32)(unsafe.Add(a, uint32(l2)))
	fP = *(*int32)(unsafe.Add(a, uint32(au)+4))
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(fP)+87)))
	if fQ&16 != 0 {
		goto bW
	}
	fR = m.G6
	bW = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < bW {
		goto cA
	}
	fS = m.G6
	*(*int32)(unsafe.Add(a, uint32(fS))) = bW + 1
cA:
	fT = m.G6
	Fn659(m, b+288, au, fT)
	a = m.M
	lo = *(*int64)(unsafe.Add(a, uint32(b)+288))
	fU = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fU
	*(*int64)(unsafe.Add(a, uint32(l0))) = lo
	goto a
ay:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 4294967296
	bS = *(*int32)(unsafe.Add(a, uint32(l2)))
	bT = m.Env.PyObject_Str(m, bS)
	a = m.M
	if bT != 0 {
		goto cB
	}
	Fn239(m, b+296)
	a = m.M
	lk = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ln
	bU = 1
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bU
	fL = m.G1
	fM = Fn422(m, bS, b+128, b+64, fL+517956)
	a = m.M
	if fM != 0 {
		goto br
	}
	fN = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	fO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn715(m, l0, l3, bV, fO)
	a = m.M
	if fN == 0 {
		goto a
	}
	m.Env.Free(m, bV)
	a = m.M
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = at + 4
	fK = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(fK+at))) = 1819047278
	goto a
cD:
	fJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	at = fJ
	goto t
aX:
	bO = *(*int32)(unsafe.Add(a, uint32(l3)))
	fE = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bP = 8
	bQ = bO << 1
	if uint32(aq) < uint32(bQ) {
		goto cE
	}
	ar = aq
cF:
	if uint32(ar) < uint32(bP) {
		goto cG
	}
	as = ar
cH:
	Fn259(m, z+4, bO, fE, as, bM, bM)
	a = m.M
	fF = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if fF != 1 {
		goto cI
	}
	fG = *(*int32)(unsafe.Add(a, uint32(z)+8))
	fH = *(*int32)(unsafe.Add(a, uint32(z)+12))
	Fn257(m, fG, fH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cE:
	ar = bQ
	goto cF
cG:
	as = bP
	goto cH
cI:
	fI = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = as
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = fI
	m.G0 = z + 16
	goto cD
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bT
	bU = bR
	goto cC
co:
	gX = m.G1
	Fn446(m, b+288, gX+604708, b+128)
	a = m.M
	gY = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if gY != 0 {
		goto bp
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+292))
	ce = gZ
	goto cp
P:
	Fn659(m, b+288, cg, aA)
	a = m.M
	lL = *(*int64)(unsafe.Add(a, uint32(b)+288))
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g5
	*(*int64)(unsafe.Add(a, uint32(l0))) = lL
	goto a
cJ:
	aA = *(*int32)(unsafe.Add(a, uint32(g4)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ch {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = ch + 1
	goto P
cn:
	g4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.G0 = g + 80
	goto cJ
Q:
	Fn659(m, b+288, ci, aC)
	a = m.M
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+288))
	ha = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ha
	*(*int64)(unsafe.Add(a, uint32(l0))) = lQ
	goto a
cK:
	aC = *(*int32)(unsafe.Add(a, uint32(g9)))
	cj = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cj {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cj + 1
	goto Q
cm:
	g9 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	m.G0 = h + 80
	goto cK
R:
	Fn659(m, b+288, ck, aE)
	a = m.M
	lV = *(*int64)(unsafe.Add(a, uint32(b)+288))
	hf = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = hf
	*(*int64)(unsafe.Add(a, uint32(l0))) = lV
	goto a
cL:
	aE = *(*int32)(unsafe.Add(a, uint32(he)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cl {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cl + 1
	goto R
cl:
	he = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.G0 = i + 80
	goto cL
ck:
	N = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if N == 0 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = N
	aF = b + 64
	hh = m.G0
	H = hh - 16
	m.G0 = H
	hi = *(*int32)(unsafe.Add(a, uint32(l4)+204))
	cm = *(*int32)(unsafe.Add(a, uint32(b+288)))
	hj = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	*(*int32)(unsafe.Add(a, uint32(l4)+204)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(cm)+64))
	Fn618(m, H+4, hk+8, l2, l3, l4)
	a = m.M
	hl = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if hl == -1 {
		goto cN
	}
	hm = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = hm
	l5 = *(*int64)(unsafe.Add(a, uint32(H)+4))
	*(*int64)(unsafe.Add(a, uint32(aF))) = l5
cO:
	*(*int32)(unsafe.Add(a, uint32(l4)+204)) = hi
	m.G0 = H + 16
	cn = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cn {
		goto e
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = co
	if co != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto e
cM:
	cp = b + 288
	hn = *(*int32)(unsafe.Add(a, uint32(l2)))
	ho = *(*int32)(unsafe.Add(a, uint32(hn+4)))
	Fn392(m, cp, ho)
	a = m.M
	Fn623(m, b+64, cp)
	a = m.M
	goto e
cN:
	*(*int32)(unsafe.Add(a, uint32(aF))) = -1
	goto cO
cf:
	hs = m.G1
	ht = Fn272(m, hs+503464, b+288)
	a = m.M
	cq = ht
	goto cg
ch:
	hw = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(hw)+87)))
	if hx&32 != 0 {
		goto cP
	}
	hy = m.G14
	cr = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741824 <= cr {
		goto cQ
	}
	hz = m.G14
	*(*int32)(unsafe.Add(a, uint32(hz))) = cr + 1
cQ:
	cs = b + 288
	hA = m.G14
	Fn271(m, cs, k, hA)
	a = m.M
	Fn623(m, b+64, cs)
	a = m.M
	goto b
ci:
	Fn189(m, b+200)
	a = m.M
	goto cj
cP:
	I = b + 288
	hB = m.G0
	c = hB - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 6
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 11
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aH + 54611
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aH + 54622
	hC = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = c + 79
	if hC != 2 {
		goto cR
	}
	hD = m.G1
	ct = hD + 604532
cS:
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ct
	cu = 0
cT:
	*(*int32)(unsafe.Add(a, uint32(I))) = cu
	m.G0 = c + 80
	hH = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if hH != 0 {
		goto aZ
	}
	hI = *(*int32)(unsafe.Add(a, uint32(b)+292))
	cv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cv {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cv + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = hI
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = k
	cw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cw
	Fn1220(m, b+64, b+288, l4, l3)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cx {
		goto b
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cy
	if cy != 0 {
		goto b
	}
	goto u
cV:
	md = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(I)+32)) = md
	me = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = mg
	cu = 1
	goto cT
cR:
	hE = m.G1
	Fn450(m, c+24, hE+604528, c+64)
	a = m.M
	hF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if hF != 0 {
		goto cV
	}
	hG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ct = hG
	goto cS
cd:
	hK = m.G1
	hL = Fn272(m, hK+503480, b+288)
	a = m.M
	cz = hL
	goto ce
ca:
	hR = m.G1
	Fn446(m, b+288, hR+604688, b+128)
	a = m.M
	hS = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if hS != 0 {
		goto bo
	}
	hT = *(*int32)(unsafe.Add(a, uint32(b)+292))
	cA = hT
	goto cb
b5:
	hW = m.G1
	hX = Fn272(m, hW+503336, b+288)
	a = m.M
	cC = hX
	goto b6
b7:
	Fn716(m, b+64, P, l3)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cD {
		goto l
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cE
	if cE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto l
b8:
	Fn189(m, b+128)
	a = m.M
	goto b9
b1:
	im = *(*int32)(unsafe.Add(a, uint32(l3)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 3 < uint32(im-aQ) {
		aR = aQ
		goto cW
	}
	cK = 1
	Fn255(m, l3, aQ, 4, cK, cK)
	a = m.M
	in = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aR = in
cW:
	io = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(io+aR))) = 1702195828
	cL = aR + 4
	goto b3
S:
	iu = *(*int32)(unsafe.Add(a, uint32(l3)))
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 3 < uint32(iu-aS) {
		aT = aS
		goto cX
	}
	cN = 1
	Fn255(m, l3, aS, 4, cN, cN)
	a = m.M
	iv = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aT = iv
cX:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = aT + 4
	iw = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(iw+aT))) = 1819047278
	goto d
cY:
	if -1 < base.I64_reinterpret_f64(S) {
		goto cZ
	}
	is = m.G1
	Fn715(m, l0, l3, is+41899, 9)
	a = m.M
	goto d
c0:
	ir = m.G1
	Fn715(m, l0, l3, ir+75025, 3)
	a = m.M
	goto d
b0:
	switch cM & 255 {
	default:
		goto S
	case 1:
		goto O
	case 2:
		goto cY
	}
bZ:
	switch cM & 255 {
	default:
		goto S
	case 1:
		goto O
	case 2:
		goto c0
	}
cZ:
	it = m.G1
	Fn715(m, l0, l3, it+41908, 8)
	a = m.M
	goto d
bX:
	iz = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn715(m, b+288, l3, cO, iz)
	a = m.M
	iA = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if iA != -1 {
		iB = *(*int32)(unsafe.Add(a, uint32(b)+296))
		*(*int32)(unsafe.Add(a, uint32(b)+72)) = iB
		mz = *(*int64)(unsafe.Add(a, uint32(b)+288))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = mz
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	goto N
bY:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
bU:
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fl
	X = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	Y = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	if Y == 0 {
		goto h
	}
	cR = *(*int32)(unsafe.Add(a, uint32(Y)))
	if cR < 1073741824 {
		goto bn
	}
	goto h
bS:
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fm
	Z = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	aa = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	if aa == 0 {
		goto i
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aa)))
	if cU < 1073741824 {
		goto bm
	}
	goto i
bQ:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fn
	cW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cW {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cW + 1
c1:
	A = Fn361(m, F)
	a = m.M
m:
	Fn297(m, b+288, A)
	a = m.M
	iH = *(*int32)(unsafe.Add(a, uint32(b)+288))
	switch iH {
	case 0:
		goto c2
	default:
	case 2:
		goto c3
	}
	mB = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = mE
	aU = m.G1
	iI = m.G0
	l = iI - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(l))) = aU + 206143
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aU + 525444
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = b + 128
	cX = m.G2
	fo = 32
	cY = 8
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = base.I64_extend_i32_u(cX+28)<<(uint(fo)%64) | base.I64_extend_i32_u(l+cY)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = base.I64_extend_i32_u(cX+cY)<<(uint(fo)%64) | base.I64_extend_i32_u(l)
	iJ = m.G1
	Fn217(m, iJ+3518, l+16, aU+526388)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c2:
	iK = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = iK
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 112
	Fn1222(m, b+288, b+32, b+128)
	a = m.M
	iL = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if iL == -1 {
		goto c4
	}
	iM = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = iM
	mG = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mG
	aV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	c1 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < c1 {
		goto T
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = c2
	if c2 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
T:
	c3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c3 {
		goto U
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c4
	if c4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
U:
	Fn363(m, b+64)
	a = m.M
	goto a
c3:
	cZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cZ {
		goto V
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c0
	if c0 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
V:
	mF = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = mF
	Fn700(m, l0, b+288)
	a = m.M
	Fn363(m, b+64)
	a = m.M
	goto a
c4:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+112))
	c5 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < c5 {
		goto m
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = c6
	if c6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	goto m
bP:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fp
	B = Fn366(m, U)
	a = m.M
n:
	Fn297(m, b+288, B)
	a = m.M
	iO = *(*int32)(unsafe.Add(a, uint32(b)+288))
	switch iO {
	case 0:
		goto c5
	default:
	case 2:
		goto c6
	}
	mH = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = mK
	aX = m.G1
	iP = m.G0
	n = iP - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(n))) = aX + 206177
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aX + 525444
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = b + 128
	c8 = m.G2
	fq = 32
	c9 = 8
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = base.I64_extend_i32_u(c8+28)<<(uint(fq)%64) | base.I64_extend_i32_u(n+c9)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = base.I64_extend_i32_u(c8+c9)<<(uint(fq)%64) | base.I64_extend_i32_u(n)
	iQ = m.G1
	Fn217(m, iQ+3518, n+16, aX+526404)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c5:
	iR = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = iR
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 112
	Fn1222(m, b+288, b+32, b+128)
	a = m.M
	iS = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if iS == -1 {
		goto c7
	}
	iT = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = iT
	mM = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = mM
	aY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dc = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < dc {
		goto W
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = dd
	if dd != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
W:
	de = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < de {
		goto X
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = df
	if df != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
X:
	Fn363(m, b+64)
	a = m.M
	goto a
c6:
	da = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < da {
		goto Y
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = db
	if db != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Y:
	mL = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = mL
	Fn700(m, l0, b+288)
	a = m.M
	Fn363(m, b+64)
	a = m.M
	goto a
c7:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dg = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dg {
		goto n
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dh
	if dh != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	goto n
bN:
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fr
	ab = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	ac = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	if ac == 0 {
		goto j
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ac)))
	if dj < 1073741824 {
		goto bl
	}
	goto j
bL:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
bJ:
	mT = *(*int64)(unsafe.Add(a, uint32(b)+292))
	*(*int64)(unsafe.Add(a, uint32(b))) = mT
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iZ
	Fn1224(m, b+288, b, l4, l3)
	a = m.M
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if i0 != -1 {
		i1 = *(*int32)(unsafe.Add(a, uint32(b)+296))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i1
		mU = *(*int64)(unsafe.Add(a, uint32(b)+288))
		*(*int64)(unsafe.Add(a, uint32(l0))) = mU
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
H:
	jc = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	jd = 123
	*(*uint8)(unsafe.Add(a, uint32(jc+a6))) = uint8(jd)
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = a6 + 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = base.I64_extend_i32_u(l3)<<32 | 256
	je = m.G1
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(je)+uint32(_consts[13]))))
	if jf == 3 {
		goto c8
	}
	Fn402(m)
	a = m.M
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	jg = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if a1 != jg {
		goto Z
	}
	ds = u
c9:
	jh = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if jh == -1 {
		goto bk
	}
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = a7
	ji = m.Env.PyDict_Next(m, ds, b+68, b+128, b+288)
	a = m.M
	if ji == a7 {
		goto da
	}
	jj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = jj + -1
	s = *(*int32)(unsafe.Add(a, uint32(b)+128))
	dt = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dt {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = dt + 1
db:
	t = *(*int32)(unsafe.Add(a, uint32(b)+288))
	du = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < du {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = du + 1
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	Fn451(m, b+288, b+244, l4)
	a = m.M
	jk = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if jk != 1 {
		goto dd
	}
	mV = *(*int64)(unsafe.Add(a, uint32(b)+296))
	mW = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = mY
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = mV
	Fn623(m, b+32, b+128)
	a = m.M
f:
	dN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dN {
		goto aa
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dO
	if dO != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aa:
	dP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dP {
		goto ab
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dQ
	if dQ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ab:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dR = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dR {
		goto ac
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = dS
	if dS != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
ac:
	jM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if jM == -1 {
		goto g
	}
de:
	jN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = jN
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = m1
	goto a
df:
	jb = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	a6 = jb
	goto H
bH:
	dp = *(*int32)(unsafe.Add(a, uint32(l3)))
	i6 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	dq = 8
	dr = dp << 1
	if uint32(a3) < uint32(dr) {
		goto dg
	}
	a4 = a3
dh:
	if uint32(a4) < uint32(dq) {
		goto di
	}
	a5 = a4
dj:
	Fn259(m, C+4, dp, i6, a5, ad, ad)
	a = m.M
	i7 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if i7 != 1 {
		goto dk
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	i9 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	Fn257(m, i8, i9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dg:
	a4 = dr
	goto dh
di:
	a5 = dq
	goto dj
dk:
	ja = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = a5
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = ja
	m.G0 = C + 16
	goto df
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
Z:
	d2 = m.G1
	jQ = m.G0
	v = jQ - 32
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = d2 + 50068
	jR = 1
	*(*uint16)(unsafe.Add(a, uint32(v)+28)) = uint16(jR)
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = d2 + 495428
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = v + 12
	Fn2771(m, v+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dl:
	goto Z
c:
	dX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dX {
		goto ad
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dY
	if dY != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ad:
	dZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dZ {
		goto ae
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d0
	if d0 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ae:
	jO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	jP = *(*int32)(unsafe.Add(a, uint32(d1)+8))
	if jO == jP {
		ds = d1
		goto c9
	}
	goto dl
dm:
	ai = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = dG
	aj = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = dH
	if aj == 0 {
		goto o
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dT {
		goto o
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dU
	if dU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
o:
	if ai == 0 {
		goto c
	}
	dV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dV {
		goto c
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dW
	if dW != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto c
dd:
	jF = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if jF != 1 {
		goto c
	}
	jG = *(*int32)(unsafe.Add(a, uint32(b)+296))
	dG = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	jH = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = jH
	dH = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = jG
	jI = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[14])))
	dI = jJ + 8
	Fn1225(m, b+288, b+232, b+244, dI, b+112, dI, l4)
	a = m.M
	jK = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if jK == -1 {
		goto dm
	}
	jL = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jL
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = m0
	ag = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = dG
	ah = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = dH
	if ah == 0 {
		goto p
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dJ {
		goto p
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dK
	if dK != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
p:
	if ag == 0 {
		goto f
	}
	dL = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dL {
		goto f
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dM
	if dM != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto f
da:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dv = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < dv {
		goto af
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = dw
	if dw != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
af:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if dx&1 != 0 {
		goto bj
	}
	if dx&65280 == 0 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+236))
	R = d + 12
	jl = *(*int32)(unsafe.Add(a, uint32(R)+8))
	a9 = jl + -1
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = a9
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(R)+12)))
	if jm != 0 {
		goto dn
	}
	jn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = jn
q:
	jw = *(*int32)(unsafe.Add(a, uint32(d)))
	if jw != K {
		bi = K
		goto do
	}
	bh = 1
	Fn255(m, d, K, bh, bh, bh)
	a = m.M
	jx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bi = jx
do:
	jy = 255
	*(*uint8)(unsafe.Add(a, uint32(b+112))) = uint8(jy)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bi + 1
	jz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jA = 125
	*(*uint8)(unsafe.Add(a, uint32(jz+bi))) = uint8(jA)
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	if jB == 255 {
		goto g
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 4294967296
	jC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = jC + 517956
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b + 128
	jD = Fn753(m, b+64, b+288)
	a = m.M
	if jD != 0 {
		goto bi
	}
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+132))
	dE = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bK&255 != 3 {
		goto dp
	}
	dF = base.I32_wrap_i64(int64(uint64(bK) >> 32))
	jE = *(*int32)(unsafe.Add(a, uint32(dF)+12))
	m.T0[jE].(func(*base.Module, int32))(m, dF)
	a = m.M
dp:
	if dE == -1 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = mZ
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dE
	goto de
dn:
	jo = *(*int32)(unsafe.Add(a, uint32(d)))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if jo != ba {
		bc = ba
		goto dq
	}
	bb = 1
	Fn255(m, d, ba, bb, bb, bb)
	a = m.M
	jp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bc = jp
dq:
	ae = bc + 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ae
	dy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jq = 10
	*(*uint8)(unsafe.Add(a, uint32(dy+bc))) = uint8(jq)
	if a9 == 0 {
		K = ae
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if J == 0 {
		K = ae
		goto q
	}
	jr = *(*int32)(unsafe.Add(a, uint32(R)))
	js = *(*int32)(unsafe.Add(a, uint32(d)))
	bd = js
	dz = a9
	af = ae
	dA = dy
dr:
	if uint32(J) <= uint32(bd-af) {
		dC = bd
		be = af
		bf = dA
		goto ds
	}
	dB = 1
	Fn255(m, d, af, J, dB, dB)
	a = m.M
	jt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ju = *(*int32)(unsafe.Add(a, uint32(d)))
	jv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dC = ju
	be = jv
	bf = jt
ds:
	if J == 0 {
		goto dt
	}
	base.MemoryCopy(m, bf+be, jr, J)
dt:
	bg = be + J
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bg
	dD = dz + -1
	if dD != 0 {
		bd = dC
		dz = dD
		af = bg
		dA = bf
		goto dr
	}
	K = bg
	goto q
by:
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fu
	ak = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	al = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	if al == 0 {
		goto k
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(al)))
	if d6 < 1073741824 {
		goto bh
	}
	goto k
bv:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	j8 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if j8 == 0 {
		goto a
	}
	m.Env.Free(m, bk)
	a = m.M
	goto a
bu:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
bs:
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+197)))
	if kf != 0 {
		goto du
	}
	kg = *(*int32)(unsafe.Add(a, uint32(l2)))
	L = *(*int32)(unsafe.Add(a, uint32(kg)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741824 <= ec {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ec + 1
dv:
	ed = m.G2
	ee = b + 128
	Fn345(m, ee, L)
	a = m.M
	fv = 32
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_extend_i32_u(ed+42)<<(uint(fv)%64) | base.I64_extend_i32_u(ee)
	ef = m.G1
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = base.I64_extend_i32_u(ed+8)<<(uint(fv)%64) | base.I64_extend_i32_u(ef+500312)
	Fn835(m, b+100, ef+2937, b+288)
	a = m.M
	kh = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ki = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn348(m, kh, ki)
	a = m.M
	eg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eg {
		goto ag
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eh
	if eh != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ag:
	Fn653(m, b+288, b+100)
	a = m.M
	kj = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = kj
	nb = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = nb
	goto a
bt:
	am = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am
	Fn687(m, l0, b+32, l3, l4)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ea {
		goto a
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eb
	if eb != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	goto a
du:
	kk = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn393(m, b+288, kk)
	a = m.M
	kl = *(*int32)(unsafe.Add(a, uint32(b)+288))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+292))
	km = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Fn715(m, l0, l3, ei, km)
	a = m.M
	if kl < 1 {
		goto a
	}
	m.Env.Free(m, ei)
	a = m.M
	goto a
bf:
	D = *(*int32)(unsafe.Add(a, uint32(b)+292))
	x = b + 296
	bp = 0
dw:
	Fn297(m, b+288, D)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if ev == 2 {
		goto dx
	}
	kA = *(*int32)(unsafe.Add(a, uint32(b)+292))
	nu = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = nx
	if ev&1 == 0 {
		goto dy
	}
	ny = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = nA
	nB = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = nB
	Fn620(m, b+128, b+288)
	a = m.M
	nC = *(*int64)(unsafe.Add(a, uint32(b)+128))
	kB = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = kB
	*(*int64)(unsafe.Add(a, uint32(l0))) = nC
r:
	eA = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eA {
		goto ah
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eB
	if eB != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ah:
	Fn407(m, b+32)
	a = m.M
	goto a
ai:
	br = *(*int32)(unsafe.Add(a, uint32(b)+244))
	eC = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < eC {
		goto aj
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = eD
	if eD != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aj:
	bp = bp + 1
	goto dw
dz:
	Fn363(m, b+288)
	a = m.M
	goto ai
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = kA
	Fn410(m, b+288, b+32, bp)
	a = m.M
	kC = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if kC != 1 {
		goto dA
	}
	nE = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = nF
	nG = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = nG
	nH = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = nH
	Fn620(m, b+112, b+128)
	a = m.M
	nI = *(*int64)(unsafe.Add(a, uint32(b)+112))
	kD = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = kD
	*(*int64)(unsafe.Add(a, uint32(l0))) = nI
dB:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+244))
	ey = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ey {
		goto r
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = ez
	if ez != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	goto r
dx:
	ew = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ew {
		goto ak
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ex
	if ex != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ak:
	nD = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = nD
	Fn700(m, l0, b+288)
	a = m.M
	Fn407(m, b+32)
	a = m.M
	goto a
dA:
	kE = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if kE != 1 {
		goto ai
	}
	kF = *(*int32)(unsafe.Add(a, uint32(b)+296))
	nJ = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	kG = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = kG
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = kF
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = nJ
	kH = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = kH + 43
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b + 244
	Fn1222(m, b+128, b+232, b+112)
	a = m.M
	kI = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if kI == -1 {
		goto dz
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = kJ
	nK = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = nK
	Fn363(m, b+288)
	a = m.M
	goto dB
bd:
	E = *(*int32)(unsafe.Add(a, uint32(b)+292))
	y = b + 296
	bs = 0
dC:
	Fn297(m, b+288, E)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if eH == 2 {
		goto dD
	}
	kM = *(*int32)(unsafe.Add(a, uint32(b)+292))
	nU = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = nW
	nX = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = nX
	if eH&1 == 0 {
		goto dE
	}
	nY = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = nY
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n0
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = n1
	Fn620(m, b+128, b+288)
	a = m.M
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	kN = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = kN
	*(*int64)(unsafe.Add(a, uint32(l0))) = n2
s:
	eM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eM {
		goto al
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eN
	if eN != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
al:
	Fn407(m, b+32)
	a = m.M
	goto a
am:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+244))
	eO = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < eO {
		goto an
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = eP
	if eP != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
an:
	bs = bs + 1
	goto dC
dF:
	Fn363(m, b+288)
	a = m.M
	goto am
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = kM
	Fn410(m, b+288, b+32, bs)
	a = m.M
	kO = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if kO != 1 {
		goto dG
	}
	n4 = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = n7
	Fn620(m, b+112, b+128)
	a = m.M
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	kP = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = kP
	*(*int64)(unsafe.Add(a, uint32(l0))) = n8
dH:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+244))
	eK = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < eK {
		goto s
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = eL
	if eL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	goto s
dD:
	eI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eI {
		goto ao
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eJ
	if eJ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ao:
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = n3
	Fn700(m, l0, b+288)
	a = m.M
	Fn407(m, b+32)
	a = m.M
	goto a
dG:
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if kQ != 1 {
		goto am
	}
	kR = *(*int32)(unsafe.Add(a, uint32(b)+296))
	n9 = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	kS = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = kS
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = kR
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n9
	kT = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = kT + 43
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b + 244
	Fn1222(m, b+128, b+232, b+112)
	a = m.M
	kU = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if kU == -1 {
		goto dF
	}
	kV = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = kV
	oa = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = oa
	Fn363(m, b+288)
	a = m.M
	goto dH
A:
	if 1073741823 < bB {
		goto ap
	}
	e2 = bB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = e2
	if e2 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ap:
	oi = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = oi
	Fn700(m, l0, b+288)
	a = m.M
	Fn407(m, b+64)
	a = m.M
	goto a
dI:
	k4 = *(*int32)(unsafe.Add(a, uint32(j)))
	bB = k4
	goto A
aq:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+232))
	eZ = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < eZ {
		goto ar
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = e0
	if e0 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
ar:
	e1 = bw + 1
	if eT != e1 {
		bw = e1
		bx = bx + 4
		goto a9
	}
	goto dI
dJ:
	Fn363(m, b+288)
	a = m.M
	goto aq
bb:
	kY = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if kY != 1 {
		goto aq
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	og = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = k0
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = kZ
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = og
	k1 = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = k1 + 43
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 232
	Fn1222(m, b+128, b+112, b+32)
	a = m.M
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if k2 == -1 {
		goto dJ
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k3
	oh = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = oh
	Fn363(m, b+288)
	a = m.M
	goto bc
w:
	if 1073741823 < bJ {
		goto as
	}
	fh = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fh
	if fh != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
as:
	oq = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = oq
	Fn700(m, l0, b+288)
	a = m.M
	Fn407(m, b+64)
	a = m.M
	goto a
dK:
	le = *(*int32)(unsafe.Add(a, uint32(e)))
	bJ = le
	goto w
at:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+232))
	fc = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < fc {
		goto au
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = fd
	if fd != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
au:
	fe = bF + 1
	ff = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(bD) < uint32(ff) {
		goto dL
	}
	fg = ff
dM:
	if uint32(fe) < uint32(fg) {
		bE = bE + 4
		bF = fe
		goto a4
	}
	goto dK
dN:
	Fn363(m, b+288)
	a = m.M
	goto at
a6:
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if k8 != 1 {
		goto at
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	oo = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	la = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = la
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = k9
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = oo
	lb = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = lb + 43
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 232
	Fn1222(m, b+128, b+112, b+32)
	a = m.M
	lc = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if lc == -1 {
		goto dN
	}
	ld = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ld
	op = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = op
	Fn363(m, b+288)
	a = m.M
	goto a7
dL:
	fg = bD
	goto dM
aY:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
}
func Fn1228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn623(m, b+72, b+136)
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
	Fn620(m, b+72, b+136)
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
	Fn620(m, b+72, b+136)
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
	Fn620(m, b+72, b+136)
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
	Fn410(m, b+288, b+72, cy)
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
	Fn620(m, b+40, b+136)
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
	Fn407(m, b+72)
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
	Fn410(m, b+288, b+72, cl)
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
	Fn620(m, b+40, b+136)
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
	Fn407(m, b+72)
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
	Fn406(m, b+288, c3)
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
	Fn620(m, b+72, b+136)
	a = m.M
	qd = *(*int64)(unsafe.Add(a, uint32(b)+72))
	mT = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = mT
	*(*int64)(unsafe.Add(a, uint32(l0))) = qd
	Fn407(m, b+40)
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
	Fn620(m, b+72, b+136)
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
	Fn406(m, b+288, aW)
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
	Fn620(m, b+72, b+136)
	a = m.M
	pN = *(*int64)(unsafe.Add(a, uint32(b)+72))
	mB = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = mB
	*(*int64)(unsafe.Add(a, uint32(l0))) = pN
	Fn407(m, b+40)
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
	Fn620(m, b+72, b+136)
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
	Fn217(m, fF+211140, 81, fF+517260)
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
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = fE + 50028
	my = 1
	*(*uint16)(unsafe.Add(a, uint32(v)+28)) = uint16(my)
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = fE + 495412
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = v + 12
	Fn2771(m, v+20)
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
	*(*int32)(unsafe.Add(a, uint32(p))) = b5 + 475794
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b5 + 492608
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = b + 136
	fC = m.G2
	gQ = 32
	fD = 8
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = base.I64_extend_i32_u(fC+28)<<(uint(gQ)%64) | base.I64_extend_i32_u(p+fD)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = base.I64_extend_i32_u(fC+fD)<<(uint(gQ)%64) | base.I64_extend_i32_u(p)
	mw = m.G1
	Fn217(m, mw+3518, p+16, b5+494656)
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
	*(*int32)(unsafe.Add(a, uint32(o))) = b4 + 475794
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = b4 + 492608
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = b + 136
	fA = m.G2
	gP = 32
	fB = 8
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = base.I64_extend_i32_u(fA+28)<<(uint(gP)%64) | base.I64_extend_i32_u(o+fB)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = base.I64_extend_i32_u(fA+fB)<<(uint(gP)%64) | base.I64_extend_i32_u(o)
	mu = m.G1
	Fn217(m, mu+3518, o+16, b4+514844)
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
	*(*int32)(unsafe.Add(a, uint32(n))) = b3 + 461777
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = b3 + 495332
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = b + 335
	fy = m.G2
	gO = 32
	fz = 8
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = base.I64_extend_i32_u(fy+28)<<(uint(gO)%64) | base.I64_extend_i32_u(n+fz)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = base.I64_extend_i32_u(fy+fz)<<(uint(gO)%64) | base.I64_extend_i32_u(n)
	ms = m.G1
	Fn217(m, ms+3518, n+16, b3+594476)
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
	Fn391(m, b+288, mg, fo)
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
	Fn620(m, b+72, b+136)
	a = m.M
	pu = *(*int64)(unsafe.Add(a, uint32(b)+72))
	mi = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = mi
	*(*int64)(unsafe.Add(a, uint32(l0))) = pu
	goto a
aO:
	md = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn682(m, b+288, md, l3)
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
	Fn390(m, b+136, a0)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ma = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn680(m, b+288, l3, b2, ma)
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
	Fn388(m, b+288, l2)
	a = m.M
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if l7 != 0 {
		goto bg
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	fm = *(*int32)(unsafe.Add(a, uint32(b)+296))
	l9 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	Fn673(m, l0, l3, fm, l9)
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
	Fn663(m, l0, b+136, l3, l4)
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
	Fn620(m, b+288, b+176)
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
	Fn381(m, b+288, lP)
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
	Fn676(m, l0, lV, b+16, l3)
	a = m.M
	goto a
bC:
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+204)))
	Fn675(m, l0, lO, l2, l3)
	a = m.M
	goto a
bD:
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+204)))
	Fn670(m, l0, lN, l2, l3)
	a = m.M
	goto a
bE:
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+204)))
	Fn677(m, l0, lM, l2, l3)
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
	Fn372(m, b+288, aJ)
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
	Fn620(m, b+72, b+136)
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
	Fn1232(m, b+136, b+288, l4, l3)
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
	Fn620(m, b+288, b+256)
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
	Fn363(m, b+72)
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
	Fn363(m, b+72)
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
	Fn1230(m, l0, b+288)
	a = m.M
	goto a
ca:
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+206)))
	jV = *(*int32)(unsafe.Add(a, uint32(W)+8))
	Fn678(m, l0, jU, W+16, jV, l3)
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
	Fn623(m, b+72, b+136)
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
	Fn349(m, b+288, jF)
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
	Fn1227(m, l0, l3, V)
	a = m.M
d:
	goto a
aw:
	ju = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn310(m, b+288, ju)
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
	Fn342(m, b+288, jq)
	a = m.M
	U = b + 296
	jr = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if jr != 0 {
		goto a0
	}
	js = *(*int32)(unsafe.Add(a, uint32(b)+300))
	jt = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Fn628(m, l0, U, l3)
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
	Fn659(m, b+288, a0, jo)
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
	dy = aZ + 503340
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
	Fn623(m, b+72, b+136)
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
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aX + 202308
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX + 43254
	i6 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b + 335
	if i6 != 2 {
		goto cp
	}
	i7 = m.G1
	dw = i7 + 604692
cq:
	aY = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < dx {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = dx + 1
cr:
	Fn659(m, b+288, aW, aY)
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
	dv = aV + 503484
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
	dm = aT + 503468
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
	Fn623(m, b+72, b+208)
	a = m.M
	goto b
aP:
	Fn448(m, b+288, l2)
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
	Fn623(m, b+72, b+136)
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
	is = Fn336(m, dg)
	a = m.M
	if is != 0 {
		goto bC
	}
	it = m.G0
	h = it - 80
	m.G0 = h
	Fn447(m, h+8)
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
	Fn223(m, aQ+205864, 33, h+48, aQ+525444, aQ+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	de = *(*int32)(unsafe.Add(a, uint32(l2)))
	in = Fn335(m, de)
	a = m.M
	if in != 0 {
		goto bD
	}
	io = m.G0
	g = io - 80
	m.G0 = g
	Fn447(m, g+8)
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
	Fn223(m, aO+205864, 33, g+48, aO+525444, aO+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	dc = *(*int32)(unsafe.Add(a, uint32(l2)))
	ii = Fn334(m, dc)
	a = m.M
	if ii != 0 {
		goto bE
	}
	ij = m.G0
	f = ij - 80
	m.G0 = f
	Fn447(m, f+8)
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
	Fn223(m, aM+205864, 33, f+48, aM+525444, aM+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	ia = Fn445(m, aJ)
	a = m.M
	if ia != 0 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 15
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aK + 202308
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK + 59405
	ib = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b + 335
	if ib != 2 {
		goto cD
	}
	ic = m.G1
	da = ic + 604712
cE:
	aL = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < db {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = db + 1
cF:
	Fn659(m, b+288, aJ, aL)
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
	Fn620(m, b+72, b+136)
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
	Fn659(m, b+288, t, h2)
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
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hJ + 43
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
	Fn659(m, b+288, X, hP)
	a = m.M
	nW = *(*int64)(unsafe.Add(a, uint32(b)+288))
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = hQ
	*(*int64)(unsafe.Add(a, uint32(l0))) = nW
	Fn363(m, b+72)
	a = m.M
	goto a
aE:
	nT = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	*(*int64)(unsafe.Add(a, uint32(l4)+160)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = nT
	hB = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hB + 43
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
	Fn659(m, b+288, F, hH)
	a = m.M
	nU = *(*int64)(unsafe.Add(a, uint32(b)+288))
	hI = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = hI
	*(*int64)(unsafe.Add(a, uint32(l0))) = nU
	Fn363(m, b+72)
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
	Fn659(m, b+288, i, hz)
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
	Fn659(m, b+288, d, ht)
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
	Fn659(m, b+288, cU, hn)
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
	Fn659(m, b+288, W, hg)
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
	Fn659(m, b+288, aH, ha)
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
	g3 = Fn422(m, cO, b+136, b+72, g2+517956)
	a = m.M
	if g3 != 0 {
		goto bq
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn673(m, l0, l3, cR, g5)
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
	Fn446(m, b+288, id+604708, b+136)
	a = m.M
	ie = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if ie != 0 {
		goto bo
	}
	ig = *(*int32)(unsafe.Add(a, uint32(b)+292))
	da = ig
	goto cE
O:
	Fn659(m, b+288, dc, aN)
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
	Fn659(m, b+288, de, aP)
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
	Fn659(m, b+288, dg, aR)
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
	Fn617(m, H+4, iB+8, l2, l3, l4)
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
	Fn392(m, dl, iF)
	a = m.M
	Fn623(m, b+72, dl)
	a = m.M
	goto e
c2:
	*(*int32)(unsafe.Add(a, uint32(aS))) = -1
	goto c3
cu:
	iJ = m.G1
	iK = Fn272(m, iJ+503464, b+288)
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
	Fn623(m, b+72, do)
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
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aU + 54611
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aU + 54622
	iT = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = c + 79
	if iT != 2 {
		goto c6
	}
	iU = m.G1
	dp = iU + 604532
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
	Fn1229(m, b+72, b+288, l4, l3)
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
	Fn450(m, c+24, iV+604528, c+64)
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
	i2 = Fn272(m, i1+503480, b+288)
	a = m.M
	dv = i2
	goto ct
cp:
	i8 = m.G1
	Fn446(m, b+288, i8+604688, b+136)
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
	je = Fn272(m, jd+503336, b+288)
	a = m.M
	dy = je
	goto cl
cm:
	Fn682(m, b+72, T, l3)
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
	Fn673(m, l0, l3, jI+41899, 9)
	a = m.M
	goto d
df:
	jH = m.G1
	Fn673(m, l0, l3, jH+75025, 3)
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
	Fn673(m, l0, l3, jJ+41908, 8)
	a = m.M
	goto d
cc:
	jP = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn673(m, b+288, l3, dK, jP)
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
	z = Fn361(m, F)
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
	*(*int32)(unsafe.Add(a, uint32(k))) = bm + 206143
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bm + 525444
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b + 136
	d5 = m.G2
	gG = 32
	d6 = 8
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = base.I64_extend_i32_u(d5+28)<<(uint(gG)%64) | base.I64_extend_i32_u(k+d6)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = base.I64_extend_i32_u(d5+d6)<<(uint(gG)%64) | base.I64_extend_i32_u(k)
	kn = m.G1
	Fn217(m, kn+3518, k+16, bm+526388)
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
	Fn1231(m, b+288, b+40, b+136)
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
	Fn363(m, b+72)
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
	Fn363(m, b+72)
	a = m.M
	goto a
dk:
	d9 = m.G1
	Fn296(m, d9+211140, 40, d9+515860)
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
	A = Fn366(m, X)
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
	*(*int32)(unsafe.Add(a, uint32(l))) = by + 206177
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = by + 525444
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = b + 136
	el = m.G2
	gI = 32
	em = 8
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = base.I64_extend_i32_u(el+28)<<(uint(gI)%64) | base.I64_extend_i32_u(l+em)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = base.I64_extend_i32_u(el+em)<<(uint(gI)%64) | base.I64_extend_i32_u(l)
	kI = m.G1
	Fn217(m, kI+3518, l+16, by+526404)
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
	Fn1231(m, b+288, b+40, b+136)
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
	Fn363(m, b+72)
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
	Fn363(m, b+72)
	a = m.M
	goto a
dq:
	ep = m.G1
	Fn296(m, ep+211140, 40, ep+515860)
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
	Fn1233(m, b+288, b, l4, l3)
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
	Fn402(m)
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
	Fn451(m, b+288, b+244, l4)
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
	Fn623(m, b+40, b+136)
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
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = fg + 50068
	lL = 1
	*(*uint16)(unsafe.Add(a, uint32(u)+28)) = uint16(lL)
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = fg + 495428
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = u + 12
	Fn2771(m, u+20)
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
	Fn1234(m, b+288, b+120, b+244, eW, b+32, eW, l4)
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
	Fn345(m, ft, L)
	a = m.M
	gN = 32
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_extend_i32_u(fs+42)<<(uint(gN)%64) | base.I64_extend_i32_u(ft)
	fu = m.G1
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = base.I64_extend_i32_u(fs+8)<<(uint(gN)%64) | base.I64_extend_i32_u(fu+500312)
	Fn835(m, b+108, fu+2937, b+288)
	a = m.M
	ml = *(*int32)(unsafe.Add(a, uint32(b)+136))
	mm = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn348(m, ml, mm)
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
	Fn653(m, b+288, b+108)
	a = m.M
	mn = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = mn
	pv = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = pv
	goto a
bs:
	az = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = az
	Fn663(m, l0, b+40, l3, l4)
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
	Fn393(m, b+288, mo)
	a = m.M
	mp = *(*int32)(unsafe.Add(a, uint32(b)+288))
	fx = *(*int32)(unsafe.Add(a, uint32(b)+292))
	mq = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Fn673(m, l0, l3, fx, mq)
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
	Fn620(m, b+136, b+288)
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
	Fn407(m, b+40)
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
	Fn363(m, b+288)
	a = m.M
	goto ai
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = mC
	Fn410(m, b+288, b+40, b6)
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
	Fn620(m, b+120, b+136)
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
	Fn407(m, b+40)
	a = m.M
	goto a
dW:
	fL = m.G1
	Fn296(m, fL+211140, 40, fL+515860)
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
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = mP + 43
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 244
	Fn1231(m, b+136, b+32, b+120)
	a = m.M
	mQ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if mQ == -1 {
		goto dT
	}
	mR = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = mR
	p4 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0))) = p4
	Fn363(m, b+288)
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
	Fn620(m, b+136, b+288)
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
	Fn407(m, b+40)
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
	Fn363(m, b+288)
	a = m.M
	goto am
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = mU
	Fn410(m, b+288, b+40, cd)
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
	Fn620(m, b+120, b+136)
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
	Fn407(m, b+40)
	a = m.M
	goto a
d5:
	fY = m.G1
	Fn296(m, fY+211140, 40, fY+515860)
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
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = m7 + 43
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 244
	Fn1231(m, b+136, b+32, b+120)
	a = m.M
	m8 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if m8 == -1 {
		goto d2
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = m9
	qu = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0))) = qu
	Fn363(m, b+288)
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
	Fn407(m, b+72)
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
	Fn363(m, b+288)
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
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = nf + 43
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 32
	Fn1231(m, b+136, b+120, b+40)
	a = m.M
	ng = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ng == -1 {
		goto ec
	}
	nh = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = nh
	qB = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0))) = qB
	Fn363(m, b+288)
	a = m.M
	goto bc
d8:
	gi = m.G1
	Fn296(m, gi+211140, 40, gi+515860)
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
	Fn407(m, b+72)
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
	Fn363(m, b+288)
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
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = nv + 43
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 32
	Fn1231(m, b+136, b+120, b+40)
	a = m.M
	nw = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if nw == -1 {
		goto ej
	}
	nx = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = nx
	qJ = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0))) = qJ
	Fn363(m, b+288)
	a = m.M
	goto a7
eh:
	gx = cw
	goto ei
ed:
	gz = m.G1
	Fn296(m, gz+211140, 40, gz+515860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
}
func Fn2168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var jp, jq, e, jr, b8, dX, dY, aQ, dZ, b9, bc, ca, bd, d0, d1, d2 int32
	var d3, aL, js, d4, cb, jt, d5, cc, d6, be, d7, d8, d9, ea, eb, ec int32
	var bf, ju, ed, bg, jv, jw, ee, jx, cd, jy, jz, jA, ef, jB, aq, jC int32
	var jD, eg, eh, ei, aR, ej, jE, ek, el, em, en, eo, d, jF, F, b int32
	var jG, U, ep, jH, n, bh, bi, jI, eq, ar, jJ, p, y, aS, r, er int32
	var jK, es, et, ce, eu, ev, ew, ex, jL, ey, ez, eA, cf, bj, bk, cg int32
	var eB, jM, V, eC, jN, eD, ch, ci, jO, jP, jQ, eE, eF, eG, eH, cj int32
	var W, aM, eI, eJ, jR, jS, eK, jT, jU, eL, ck, cl, jV, jW, jX, eM int32
	var eN, eO, jY, eP, jZ, j0, bl, eQ, aN, aT, j1, j2, cm, eR, w, x int32
	var j3, j4, j5, j6, j7, j8, j9, cn, ka, kb, kc, kd, ke, co, kf, bm int32
	var kg, as, cp, eS, kh, eT, cq, eU, ki, kj, kk, kl, km, kn, eV, aU int32
	var ko, bn, bo, kp, at, cr, eW, cs, eX, kq, eY, ct, cu, kr, ks, kt int32
	var ku, kv, kw, kx, eZ, cv, e0, cw, cx, e1, e2, e3, bp, e4, e5, ky int32
	var kz, e6, e7, e8, kA, e9, kB, kC, fa, fb, fc, cy, kD, fd, kE, cz int32
	var kF, bq, kG, au, cA, fe, kH, ff, cB, fg, kI, kJ, kK, kL, kM, kN int32
	var fh, aV, kO, br, bs, kP, av, cC, fi, cD, fj, kQ, fk, cE, cF, kR int32
	var kS, kT, kU, kV, kW, kX, fl, cG, fm, cH, cI, fn, fo, fp, cJ, kY int32
	var aw, cK, fq, kZ, fr, cL, k0, k1, k2, k3, k4, fs, bt, ft, bu, fu int32
	var cM, fv, k5, k6, fw, fx, fy, fz, k7, bv, aW, aX, fA, fB, k8, k9 int32
	var cN, la, bw, lb, ax, cO, fC, lc, fD, cP, ld, le, lf, lg, lh, fE int32
	var li, lj, lk, ll, lm, ln, fF, aY, lo, bx, by, lp, ay, cQ, fG, cR int32
	var fH, lq, fI, cS, cT, lr, ls, lt, lu, lv, lw, lx, fJ, cU, fK, cV int32
	var cW, fL, fM, fN, bz, fO, fP, ly, lz, fQ, fR, fS, lA, lB, aZ, cX int32
	var lC, cY, a0, fT, lD, lE, cZ, lF, bA, lG, az, c0, fU, lH, fV, c1 int32
	var lI, lJ, lK, lL, lM, fW, fX, lN, c2, lO, lP, o, fY, s, fZ, f0 int32
	var lQ, c3, f1, f2, bB, f3, f4, f5, lR, lS, lT, lU, f6, f7, lV, f8 int32
	var a1, lW, bC, bD, lX, aA, c4, f9, c5, ga, lY, gb, c6, c7, lZ, l4 int32
	var l5, l6, l7, l8, l9, gc, c8, gd, c9, da, ge, gf, gg, gh, gi, gj int32
	var db, ma, aB, dc, gk, mb, gl, dd, mc, md, me, mf, mg, gm, bE, gn int32
	var bF, gp, de, gq, mh, mi, gr, gs, gt, gu, gv, gw, gx, gy, gz, mj int32
	var X, mk, gA, bG, ml, gB, gC, v, gD, gE, mm, gF, mn, mo, bH, gG int32
	var gH, gI, gJ, df, mp, aC, dg, gK, mq, gL, dh, mr, ms, mt, mu, mv int32
	var bI, gM, aO, gN, gO, gP, gQ, gR, a2, di, mw, bJ, mx, aD, dj, gS int32
	var my, gT, dk, mz, mA, mB, mC, dl, mD, gU, mE, mF, dm, gV, gW, gX int32
	var gY, mG, gZ, mH, mI, mJ, mK, mL, bK, g0, g1, mM, mN, g2, mO, dn int32
	var mP, bL, mQ, aE, do, g3, mR, g4, dp, g5, mS, mT, mU, mV, mW, a3 int32
	var a4, a5, g6, mX, mY, g7, g8, g9, ha, mZ, dq, m0, bM, m1, aF, dr int32
	var hb, m2, hc, ds, m3, m4, m5, m6, m7, hd, he, m8, Y, m9, Z, na int32
	var nb, nc, hf, nd, ne, dt, nf, z, hg, hh, ng, nh, bN, ni, nj, nk int32
	var nl, nm, bO, hi, nn, hj, t, no, np, nq, nr, hk, hl, ns, hm, a6 int32
	var nt, bP, bQ, nu, aG, du, hn, dv, ho, nv, hp, dw, dx, nw, nx, ny int32
	var nz, nA, nB, nC, hq, dy, hr, dz, dA, hs, ht, nD, nE, bR, hu, hv int32
	var hw, hx, dB, nF, aH, dC, hy, nG, hz, dD, nH, nI, nJ, nK, nL, bS int32
	var hA, aP, hB, hC, bT, hD, hE, hF, hG, hH, hI, nM, nN, nO, hJ, hK int32
	var nP, hL, a7, nQ, bU, bV, nR, aI, dE, hM, dF, hN, nS, hO, dG, dH int32
	var nT, nU, nV, nW, nX, nY, nZ, hP, dI, hQ, dJ, dK, hR, hS, hT, bW int32
	var hU, hV, n0, n1, hW, hX, hY, aa, n2, n3, n4, hZ, n5, n6, dL, n7 int32
	var A, h0, h1, n8, n9, bX, oa, ob, oc, od, oe, bY, h2, of, h3, u int32
	var og, oh, oi, oj, h4, h5, h6, q, c, h7, aJ, dM, h8, h9, ia, ib int32
	var ic, bZ, id, ok, ol, om, ie, a8, ig, ih, ii, on, oo, dN, op, b0 int32
	var oq, aK, dO, ij, or, ik, dP, os, ot, ou, ov, ow, il, im, dQ, in int32
	var ox, oy, oz, io, ip, iq, ir, dR, is, oA, b1, oB, it, iu, iv, oC int32
	var iw, oD, ix, oE, iy, oF, oG, oH, iz, oI, oJ, iA, iB, iC, iD, dS int32
	var iE, iF, iG, oK, ab, oL, iH, iI, iJ, b2, G, dT, dU, a9, iK, dV int32
	var iL, iM, iN, H, iO, iP, dW, iQ, oM, b3, oN, iR, iS, iT, oO, ac int32
	var oP, oQ, oR, oS, oT, ba, bb, f, g, h, i, j, k, l, I, ad int64
	var J, b4, iU, K, ae, iV, L, af, B, N, b5, ag, b6, iW, O, ah int64
	var iX, P, ai, C, aj, Q, ak, R, al, D, am, S, an, T, ao, E int64
	var ap, oU, oV, oW, oX, oY, oZ, o0, o1, o2, o3, o4, o5, o6, o7, o8 int64
	var o9, b7, pa, pb, pc, pd, iY, iZ, i0, i1, i2, pe, i3, i4, i5, i6 int64
	var pf, pg, ph, pi, pj, pk, pl, pm, pn, po, pp, pq, pr, ps, pt, pu int64
	var pv, pw, i7, i8, i9, ja, px, py, pz, pA, pB, pC, pD, pE, pF, pG int64
	var pH, pI, pJ, pK, pL, pM, pN, pO, pP, pQ, pR, pS, pT, pU, pV, pW int64
	var pX, pY, pZ, p0, p1, p2, p3, p4, p5, p6, p7, p8, p9, qa, jb, jc int64
	var jd, je, qb, qc, qd, qe, qf, qg, qh, qi, qj, qk, ql, qm, qn, qo int64
	var qp, qq, qr, qs, qt, qu, qv, qw, qx, qy, qz, jf, qA, qB, qC, qD int64
	var qE, qF, qG, qH, qI, qJ, qK, qL, qM, qN, qO, qP, qQ, jg, qR, qS int64
	var qT, qU, qV, qW, qX, qY, qZ, q0, q1, q2, q3, q4, q5, q6, q7, q8 int64
	var q9, jh, ji, jj, jk, ra, rb, rc, rd, jl, jm, jn, jo, re, rf, rg int64
	var rh int64
	_ = om
	jp = 0
	jq = m.G0
	e = jq - 576
	m.G0 = e
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(jp)
	jr = *(*int32)(unsafe.Add(a, uint32(l2)))
	if jr == -2147483641 {
		goto ao
	}
	b8 = m.Env.Malloc(m, int32(72))
	a = m.M
	if b8 == 0 {
		goto ap
	}
	dX = e + 344
	Fn2181(m, dX, l2)
	a = m.M
	dY = e + 416
	Fn2182(m, dY, dX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+472)) = -1
	aQ = m.G1
	oP = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(e)+432)) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(e)+440)) = oQ
	oR = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(e)+448)) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(e)+456)) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(e)+464)) = oT
	dZ = 72
	base.MemoryCopy(m, b8, dY, dZ)
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b8
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 4294967296
	b9 = m.Env.Malloc(m, dZ)
	a = m.M
	if b9 != 0 {
		goto aq
	}
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = ac + 576
	return
g:
	iO = *(*int32)(unsafe.Add(a, uint32(H)+296))
	iP = *(*int32)(unsafe.Add(a, uint32(H)+300))
	if iP == 0 {
		goto ar
	}
	dW = iO
	iQ = iP
as:
	oM = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(dW)))
	oN = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[20])))
	if 0 < oN {
		goto at
	}
	Fn224(m, b3)
	a = m.M
m:
	iT = iQ + -1
	if iT != 0 {
		dW = dW + 4
		iQ = iT
		goto as
	}
ar:
	oO = *(*int32)(unsafe.Add(a, uint32(H)+292))
	if oO == 0 {
		ac = H
		goto c
	}
	m.Env.Free(m, iO)
	a = m.M
	ac = H
	goto c
t:
	ek = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ek == 0 {
		q = l0
		c = e
		h7 = bc
		aJ = aL
		dM = bg
		goto u
	}
	el = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	em = 1
	en = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	eo = *(*int32)(unsafe.Add(a, uint32(bc)))
	d = l0
	jF = l2
	F = l3
	b = e
	jG = bc
	U = aL
	ep = bf
	jH = bg
	n = el
	bh = e + 496
	bi = e + 536
	jI = el + ek*76
	eq = bf & em
	ar = en
	jJ = base.B2i32(uint32(em) < uint32(bf)) & en
	p = e + 472
	y = e + 432
	aS = e + 176 | 4
	r = e + 360
	er = e + 236
	jK = e + 156
	es = eo
	et = eo + 12
au:
	ce = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if uint32(ce) < 2 {
		goto av
	}
	eu = n + 32
	ev = 0
	ew = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ex = base.B2i32(eq == ev) & base.B2i32(ew != ev)
	if uint32(ep) < 2 {
		aN = eu
		aT = ex
		goto i
	}
	jL = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cf = ew
	bj = eu
	bk = ex
	cg = jL
aw:
	if cf == 0 {
		aN = bj
		aT = bk
		goto i
	}
	eB = *(*int32)(unsafe.Add(a, uint32(es+16)))
	if eB == 0 {
		aN = bj
		aT = bk
		goto i
	}
	jM = *(*int32)(unsafe.Add(a, uint32(et)))
	V = cg
ax:
	eC = V + 24
	jN = *(*int32)(unsafe.Add(a, uint32(V)+16))
	eD = *(*int32)(unsafe.Add(a, uint32(V)+20))
	ch = eB << 5
ay:
	ci = jM + ch
	jO = *(*int32)(unsafe.Add(a, uint32(ci+-24)))
	if jO != eD {
		goto az
	}
	jP = *(*int32)(unsafe.Add(a, uint32(ci+-28)))
	jQ = m.Env.Memcmp(m, jP, jN, eD)
	a = m.M
	if jQ == 0 {
		goto aA
	}
az:
	eE = ch + -32
	if eE != 0 {
		ch = eE
		goto ay
	}
d:
	if eC != cg+cf*24 {
		V = eC
		goto ax
	}
	aN = bj
	aT = bk
i:
	if aT != 0 {
		goto v
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(et)))
	j2 = *(*int32)(unsafe.Add(a, uint32(es+16)))
	Fn2183(m, b+416, aN, j1, j2)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(b)+420))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if eR != -1 {
		goto aB
	}
	if cm == 0 {
		goto v
	}
	w = cm
	x = aN
w:
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if j3 == 0 {
		goto aC
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(x+16)))
	j5 = *(*int32)(unsafe.Add(a, uint32(x+20)))
	Fn1958(m, b+64, j4, j5)
	a = m.M
aC:
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+72)))
	switch j6 {
	default:
	case 2:
		goto aD
	case 3:
		goto aE
	case 4:
		goto aF
	case 5:
		goto aG
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(n)+68))
	Fn1871(m, b+176, j7+8, w, F)
	a = m.M
	j8 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	switch j8 + 1 {
	case 0:
		goto aH
	case 1:
		goto aI
	default:
	}
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = o5
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = o6
	o7 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = o7
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = o8
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(d))) = o9
b:
	iH = b
	iI = 1
	iJ = U
aJ:
	b2 = 0
	G = iH
	dT = 1
	dU = iI
	a9 = iJ
x:
	if dT == 0 {
		goto j
	}
	iK = *(*int32)(unsafe.Add(a, uint32(G)+64))
	if iK == 0 {
		goto j
	}
	dV = *(*int32)(unsafe.Add(a, uint32(G)+68))
	if dV == 0 {
		goto j
	}
	iL = dV << 3
	if iL+dV == -17 {
		goto j
	}
	m.Env.Free(m, iK-iL+-8)
	a = m.M
j:
	Fn1266(m, G+52)
	a = m.M
	if dU == 0 {
		goto n
	}
	iM = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < iM {
		goto n
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = iN
	if iN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	if b2 == 0 {
		H = G
		goto g
	}
	ac = G
	goto c
aK:
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = 0
	goto t
aL:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	jE = m.G1
	Fn167(m, jE+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	Fn194(m, 4, bd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ej = m.G1
	Fn217(m, ej+201954, 35, ej+521316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	eh = e + 344
	Fn2181(m, eh, l2)
	a = m.M
	ei = e + 416
	Fn2182(m, ei, eh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+472)) = -1
	aR = m.G1
	o0 = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(e)+432)) = o0
	o1 = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(e)+440)) = o1
	o2 = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(e)+448)) = o2
	o3 = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(e)+456)) = o3
	o4 = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(e)+464)) = o4
	base.MemoryCopy(m, b9, ei, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b9
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	Fn1259(m, e+8)
	a = m.M
	ac = e
	goto c
ao:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = -1
	bc = l2 + 4
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bc
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if 1073741823 < uint32(ca) {
		goto y
	}
	bd = ca << 2
	if 2147483645 <= uint32(bd) {
		goto y
	}
	if bd != 0 {
		goto aO
	}
	d1 = 0
	d2 = 4
aP:
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+300)) = d3
	*(*int32)(unsafe.Add(a, uint32(e)+296)) = d2
	*(*int32)(unsafe.Add(a, uint32(e)+292)) = d1
	aL = m.Env.PyDict_New(m)
	a = m.M
	if aL == d3 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+52)) = 34359738368
	js = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+18)))
	if d4 == 2 {
		goto aQ
	}
	cb = d4
aR:
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+18)))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+17)))
	if d5 == 2 {
		goto aS
	}
	cc = d5
aT:
	if cc&3 == 2 {
		goto z
	}
	d6 = 1
	if cc&d6 != 0 {
		goto z
	}
	if cb&1 != 0 {
		bf = d6
		goto A
	}
	be = m.Env.Malloc(m, int32(8))
	a = m.M
	if be == 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = 73
	d7 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(d7)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = be
	d8 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d8
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(d7)
	*(*int32)(unsafe.Add(a, uint32(l0))) = d8
	d9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(be))) = d9 + 52914
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d9 + 493488
	Fn1266(m, e+52)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ea {
		H = e
		goto g
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eb
	if eb != 0 {
		H = e
		goto g
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	H = e
	goto g
aO:
	d0 = m.Env.Malloc(m, bd)
	a = m.M
	if d0 == 0 {
		goto aN
	}
	d1 = ca
	d2 = d0
	goto aP
aQ:
	cb = js
	goto aR
A:
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+12)))
	if ed == 255 {
		goto aU
	}
	bg = ed
aV:
	if bg&255 == 2 {
		goto aK
	}
	jv = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[26])))
	if ee != 0 {
		cd = ee
		goto aW
	}
	jx = Fn267(m)
	a = m.M
	cd = jx
aW:
	jy = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	jA = *(*int32)(unsafe.Add(a, uint32(cd)))
	ef = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[27])))
	if ef != 0 {
		aq = ef
		goto aX
	}
	jB = Fn268(m)
	a = m.M
	aq = jB
aX:
	jC = *(*int32)(unsafe.Add(a, uint32(jz)+12))
	jD = m.T0[jC].(func(*base.Module, int32) int32)(m, jA)
	a = m.M
	eg = 8
	ba = *(*int64)(unsafe.Add(a, uint32(aq+eg)))
	bb = ba ^ base.I64_extend_i32_u(jD)
	f = 56
	g = 65280
	h = 40
	i = 16711680
	j = 24
	k = 4278190080
	l = 8
	I = -6364136223846793006
	ad = (bb<<(uint(f)%64) | bb&g<<(uint(h)%64) | (bb&i<<(uint(j)%64) | bb&k<<(uint(l)%64)) | (int64(uint64(ba)>>(uint(l)%64))&k | int64(uint64(ba)>>(uint(j)%64))&i | (int64(uint64(ba)>>(uint(h)%64))&g | int64(uint64(ba)>>(uint(f)%64))))) * I
	J = 3278503208170049880
	b4 = ad<<(uint(f)%64) | ad&g<<(uint(h)%64) | (ad&i<<(uint(j)%64) | ad&k<<(uint(l)%64)) | (int64(uint64(ad)>>(uint(l)%64))&k | int64(uint64(ad)>>(uint(j)%64))&i | (int64(uint64(ad)>>(uint(h)%64))&g | int64(uint64(ad)>>(uint(f)%64)))) ^ bb*J
	iU = *(*int64)(unsafe.Add(a, uint32(aq)+56))
	K = b4 ^ iU
	ae = (K<<(uint(f)%64) | K&g<<(uint(h)%64) | (K&i<<(uint(j)%64) | K&k<<(uint(l)%64)) | (int64(uint64(K)>>(uint(l)%64))&k | int64(uint64(K)>>(uint(j)%64))&i | (int64(uint64(K)>>(uint(h)%64))&g | int64(uint64(K)>>(uint(f)%64))))) * I
	iV = *(*int64)(unsafe.Add(a, uint32(aq)+32))
	L = K*J ^ (ae<<(uint(f)%64) | ae&g<<(uint(h)%64) | (ae&i<<(uint(j)%64) | ae&k<<(uint(l)%64)) | (int64(uint64(ae)>>(uint(l)%64))&k | int64(uint64(ae)>>(uint(j)%64))&i | (int64(uint64(ae)>>(uint(h)%64))&g | int64(uint64(ae)>>(uint(f)%64))))) ^ iV
	af = (L<<(uint(f)%64) | L&g<<(uint(h)%64) | (L&i<<(uint(j)%64) | L&k<<(uint(l)%64)) | (int64(uint64(L)>>(uint(l)%64))&k | int64(uint64(L)>>(uint(j)%64))&i | (int64(uint64(L)>>(uint(h)%64))&g | int64(uint64(L)>>(uint(f)%64))))) * I
	B = af<<(uint(f)%64) | af&g<<(uint(h)%64) | (af&i<<(uint(j)%64) | af&k<<(uint(l)%64)) | (int64(uint64(af)>>(uint(l)%64))&k | int64(uint64(af)>>(uint(j)%64))&i | (int64(uint64(af)>>(uint(h)%64))&g | int64(uint64(af)>>(uint(f)%64)))) ^ L*J
	N = *(*int64)(unsafe.Add(a, uint32(aq)))
	b5 = N ^ -1
	ag = (B<<(uint(f)%64) | B&g<<(uint(h)%64) | (B&i<<(uint(j)%64) | B&k<<(uint(l)%64)) | (int64(uint64(B)>>(uint(l)%64))&k | int64(uint64(B)>>(uint(j)%64))&i | (int64(uint64(B)>>(uint(h)%64))&g | int64(uint64(B)>>(uint(f)%64))))) * b5
	b6 = N<<(uint(f)%64) | N&g<<(uint(h)%64) | (N&i<<(uint(j)%64) | N&k<<(uint(l)%64)) | (int64(uint64(N)>>(uint(l)%64))&k | int64(uint64(N)>>(uint(j)%64))&i | (int64(uint64(N)>>(uint(h)%64))&g | int64(uint64(N)>>(uint(f)%64))))
	*(*int64)(unsafe.Add(a, uint32(e)+456)) = base.I64_rotl(ag<<(uint(f)%64)|ag&g<<(uint(h)%64)|(ag&i<<(uint(j)%64)|ag&k<<(uint(l)%64))|(int64(uint64(ag)>>(uint(l)%64))&k|int64(uint64(ag)>>(uint(j)%64))&i|(int64(uint64(ag)>>(uint(h)%64))&g|int64(uint64(ag)>>(uint(f)%64))))^B*b6, B)
	iW = *(*int64)(unsafe.Add(a, uint32(aq)+48))
	O = b4 ^ iW
	ah = (O<<(uint(f)%64) | O&g<<(uint(h)%64) | (O&i<<(uint(j)%64) | O&k<<(uint(l)%64)) | (int64(uint64(O)>>(uint(l)%64))&k | int64(uint64(O)>>(uint(j)%64))&i | (int64(uint64(O)>>(uint(h)%64))&g | int64(uint64(O)>>(uint(f)%64))))) * I
	iX = *(*int64)(unsafe.Add(a, uint32(aq)+40))
	P = O*J ^ (ah<<(uint(f)%64) | ah&g<<(uint(h)%64) | (ah&i<<(uint(j)%64) | ah&k<<(uint(l)%64)) | (int64(uint64(ah)>>(uint(l)%64))&k | int64(uint64(ah)>>(uint(j)%64))&i | (int64(uint64(ah)>>(uint(h)%64))&g | int64(uint64(ah)>>(uint(f)%64))))) ^ iX
	ai = (P<<(uint(f)%64) | P&g<<(uint(h)%64) | (P&i<<(uint(j)%64) | P&k<<(uint(l)%64)) | (int64(uint64(P)>>(uint(l)%64))&k | int64(uint64(P)>>(uint(j)%64))&i | (int64(uint64(P)>>(uint(h)%64))&g | int64(uint64(P)>>(uint(f)%64))))) * I
	C = ai<<(uint(f)%64) | ai&g<<(uint(h)%64) | (ai&i<<(uint(j)%64) | ai&k<<(uint(l)%64)) | (int64(uint64(ai)>>(uint(l)%64))&k | int64(uint64(ai)>>(uint(j)%64))&i | (int64(uint64(ai)>>(uint(h)%64))&g | int64(uint64(ai)>>(uint(f)%64)))) ^ P*J
	aj = (C<<(uint(f)%64) | C&g<<(uint(h)%64) | (C&i<<(uint(j)%64) | C&k<<(uint(l)%64)) | (int64(uint64(C)>>(uint(l)%64))&k | int64(uint64(C)>>(uint(j)%64))&i | (int64(uint64(C)>>(uint(h)%64))&g | int64(uint64(C)>>(uint(f)%64))))) * b5
	*(*int64)(unsafe.Add(a, uint32(e)+448)) = base.I64_rotl(aj<<(uint(f)%64)|aj&g<<(uint(h)%64)|(aj&i<<(uint(j)%64)|aj&k<<(uint(l)%64))|(int64(uint64(aj)>>(uint(l)%64))&k|int64(uint64(aj)>>(uint(j)%64))&i|(int64(uint64(aj)>>(uint(h)%64))&g|int64(uint64(aj)>>(uint(f)%64))))^C*b6, C)
	Q = b4 ^ iX
	ak = (Q<<(uint(f)%64) | Q&g<<(uint(h)%64) | (Q&i<<(uint(j)%64) | Q&k<<(uint(l)%64)) | (int64(uint64(Q)>>(uint(l)%64))&k | int64(uint64(Q)>>(uint(j)%64))&i | (int64(uint64(Q)>>(uint(h)%64))&g | int64(uint64(Q)>>(uint(f)%64))))) * I
	R = iU ^ (Q*J ^ (ak<<(uint(f)%64) | ak&g<<(uint(h)%64) | (ak&i<<(uint(j)%64) | ak&k<<(uint(l)%64)) | (int64(uint64(ak)>>(uint(l)%64))&k | int64(uint64(ak)>>(uint(j)%64))&i | (int64(uint64(ak)>>(uint(h)%64))&g | int64(uint64(ak)>>(uint(f)%64))))))
	al = (R<<(uint(f)%64) | R&g<<(uint(h)%64) | (R&i<<(uint(j)%64) | R&k<<(uint(l)%64)) | (int64(uint64(R)>>(uint(l)%64))&k | int64(uint64(R)>>(uint(j)%64))&i | (int64(uint64(R)>>(uint(h)%64))&g | int64(uint64(R)>>(uint(f)%64))))) * I
	D = al<<(uint(f)%64) | al&g<<(uint(h)%64) | (al&i<<(uint(j)%64) | al&k<<(uint(l)%64)) | (int64(uint64(al)>>(uint(l)%64))&k | int64(uint64(al)>>(uint(j)%64))&i | (int64(uint64(al)>>(uint(h)%64))&g | int64(uint64(al)>>(uint(f)%64)))) ^ R*J
	am = (D<<(uint(f)%64) | D&g<<(uint(h)%64) | (D&i<<(uint(j)%64) | D&k<<(uint(l)%64)) | (int64(uint64(D)>>(uint(l)%64))&k | int64(uint64(D)>>(uint(j)%64))&i | (int64(uint64(D)>>(uint(h)%64))&g | int64(uint64(D)>>(uint(f)%64))))) * b5
	*(*int64)(unsafe.Add(a, uint32(e)+440)) = base.I64_rotl(am<<(uint(f)%64)|am&g<<(uint(h)%64)|(am&i<<(uint(j)%64)|am&k<<(uint(l)%64))|(int64(uint64(am)>>(uint(l)%64))&k|int64(uint64(am)>>(uint(j)%64))&i|(int64(uint64(am)>>(uint(h)%64))&g|int64(uint64(am)>>(uint(f)%64))))^D*b6, D)
	S = b4 ^ iV
	an = (S<<(uint(f)%64) | S&g<<(uint(h)%64) | (S&i<<(uint(j)%64) | S&k<<(uint(l)%64)) | (int64(uint64(S)>>(uint(l)%64))&k | int64(uint64(S)>>(uint(j)%64))&i | (int64(uint64(S)>>(uint(h)%64))&g | int64(uint64(S)>>(uint(f)%64))))) * I
	T = iW ^ (S*J ^ (an<<(uint(f)%64) | an&g<<(uint(h)%64) | (an&i<<(uint(j)%64) | an&k<<(uint(l)%64)) | (int64(uint64(an)>>(uint(l)%64))&k | int64(uint64(an)>>(uint(j)%64))&i | (int64(uint64(an)>>(uint(h)%64))&g | int64(uint64(an)>>(uint(f)%64))))))
	ao = (T<<(uint(f)%64) | T&g<<(uint(h)%64) | (T&i<<(uint(j)%64) | T&k<<(uint(l)%64)) | (int64(uint64(T)>>(uint(l)%64))&k | int64(uint64(T)>>(uint(j)%64))&i | (int64(uint64(T)>>(uint(h)%64))&g | int64(uint64(T)>>(uint(f)%64))))) * I
	E = ao<<(uint(f)%64) | ao&g<<(uint(h)%64) | (ao&i<<(uint(j)%64) | ao&k<<(uint(l)%64)) | (int64(uint64(ao)>>(uint(l)%64))&k | int64(uint64(ao)>>(uint(j)%64))&i | (int64(uint64(ao)>>(uint(h)%64))&g | int64(uint64(ao)>>(uint(f)%64)))) ^ T*J
	ap = (E<<(uint(f)%64) | E&g<<(uint(h)%64) | (E&i<<(uint(j)%64) | E&k<<(uint(l)%64)) | (int64(uint64(E)>>(uint(l)%64))&k | int64(uint64(E)>>(uint(j)%64))&i | (int64(uint64(E)>>(uint(h)%64))&g | int64(uint64(E)>>(uint(f)%64))))) * b5
	*(*int64)(unsafe.Add(a, uint32(e)+432)) = base.I64_rotl(ap<<(uint(f)%64)|ap&g<<(uint(h)%64)|(ap&i<<(uint(j)%64)|ap&k<<(uint(l)%64))|(int64(uint64(ap)>>(uint(l)%64))&k|int64(uint64(ap)>>(uint(j)%64))&i|(int64(uint64(ap)>>(uint(h)%64))&g|int64(uint64(ap)>>(uint(f)%64))))^E*b6, E)
	Fn293(m, e+416, eg, jw)
	a = m.M
	oU = *(*int64)(unsafe.Add(a, uint32(e)+456))
	*(*int64)(unsafe.Add(a, uint32(e)+104)) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(e)+448))
	*(*int64)(unsafe.Add(a, uint32(e)+96)) = oV
	oW = *(*int64)(unsafe.Add(a, uint32(e)+440))
	*(*int64)(unsafe.Add(a, uint32(e)+88)) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(e)+432))
	*(*int64)(unsafe.Add(a, uint32(e)+80)) = oX
	oY = *(*int64)(unsafe.Add(a, uint32(e)+424))
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(e)+416))
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = oZ
	goto t
z:
	if cb&1 != 0 {
		goto aY
	}
	ec = 2
aZ:
	bf = ec
	goto A
aS:
	cc = jt
	goto aT
aY:
	ec = 3
	goto aZ
aU:
	bg = ju
	goto aV
B:
	iG = m.G1
	oK = m.G0
	ab = oK - 32
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = iG + 50068
	oL = 1
	*(*uint16)(unsafe.Add(a, uint32(ab)+28)) = uint16(oL)
	*(*int32)(unsafe.Add(a, uint32(ab)+24)) = iG + 495428
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = ab + 12
	Fn2771(m, ab+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+152))
	iE = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < iE {
		goto b
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = iF
	if iF != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
	goto b
C:
	iA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < iA {
		goto D
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = iB
	if iB != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
D:
	iC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iC {
		goto e
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iD
	if iD != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto e
k:
	oy = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if oy == 0 {
		goto a0
	}
	oz = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = oz
	q9 = *(*int64)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = q9
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	io = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < io {
		goto E
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ip
	if ip != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
E:
	iq = *(*int32)(unsafe.Add(a, uint32(c)+296))
	ir = *(*int32)(unsafe.Add(a, uint32(c)+300))
	if ir == 0 {
		goto a1
	}
	dR = iq
	is = ir
a2:
	oA = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(dR)))
	oB = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[20])))
	if 0 < oB {
		goto a3
	}
	Fn224(m, b1)
	a = m.M
o:
	iv = is + -1
	if iv != 0 {
		dR = dR + 4
		is = iv
		goto a2
	}
a1:
	oC = *(*int32)(unsafe.Add(a, uint32(c)+292))
	if oC == 0 {
		ac = c
		goto c
	}
	m.Env.Free(m, iq)
	a = m.M
	ac = c
	goto c
p:
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+348))
	if dQ == 0 {
		goto k
	}
	in = dQ << 3
	if in+dQ == -17 {
		goto k
	}
	ox = *(*int32)(unsafe.Add(a, uint32(c)+344))
	m.Env.Free(m, ox-in+-8)
	a = m.M
	goto k
a4:
	Fn193(m, bX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	h8 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if h8 == 0 {
		goto k
	}
	q3 = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(c)+384)) = q3
	q4 = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+376)) = q4
	q5 = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+368)) = q5
	q6 = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+360)) = q6
	q7 = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+352)) = q7
	q8 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+344)) = q8
	*(*uint8)(unsafe.Add(a, uint32(c)+396)) = uint8(dM)
	h9 = *(*int32)(unsafe.Add(a, uint32(h7)))
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = c + 52
	if ia == 0 {
		goto p
	}
	ib = ia << 5
	ic = *(*int32)(unsafe.Add(a, uint32(h9)+12))
	if dM&255 == 1 {
		goto a5
	}
	bZ = ic + 4
	id = ib
a6:
	ok = *(*int32)(unsafe.Add(a, uint32(bZ)))
	ol = *(*int32)(unsafe.Add(a, uint32(bZ+4)))
	om = Fn1966(m, c+344, ok, ol)
	a = m.M
	ie = id + -32
	if ie != 0 {
		bZ = bZ + 32
		id = ie
		goto a6
	}
	goto p
a7:
	q = d
	c = b
	h7 = jG
	aJ = U
	dM = jH
	goto u
a:
	h6 = n + 76
	if h6 != jI {
		n = h6
		goto au
	}
	goto a7
a8:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = aa
	n2 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(n2)+87)))
	if n3&32 != 0 {
		goto a9
	}
	n4 = m.G14
	hZ = *(*int32)(unsafe.Add(a, uint32(n4)))
	if 1073741823 < hZ {
		goto ba
	}
	n5 = m.G14
	*(*int32)(unsafe.Add(a, uint32(n5))) = hZ + 1
ba:
	n6 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = n6
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = aa
	dL = m.G1
	n7 = m.G0
	A = n7 - 32
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(A))) = dL + 475794
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = dL + 492816
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = b + 416
	h0 = m.G2
	jg = 32
	h1 = 8
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = base.I64_extend_i32_u(h0+28)<<(uint(jg)%64) | base.I64_extend_i32_u(A+h1)
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = base.I64_extend_i32_u(h0+h1)<<(uint(jg)%64) | base.I64_extend_i32_u(A)
	n8 = m.G1
	Fn217(m, n8+3518, A+16, dL+492832)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	nP = *(*int32)(unsafe.Add(a, uint32(b)+180))
	hL = *(*int32)(unsafe.Add(a, uint32(b)+184))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	nQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(a7) <= uint32(nQ-bU) {
		goto bc
	}
	bV = b + 52
	nR = m.G0
	aI = nR - 16
	m.G0 = aI
	dE = a7 + bU
	if uint32(a7) <= uint32(dE) {
		goto bd
	}
	hM = 0
	Fn257(m, hM, hM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(n)+72)))
	switch mI {
	case 0, 1, 3:
		goto be
	default:
		goto a
	case 5:
		goto bf
	}
bg:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = p2
	p3 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = p3
	p4 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = p4
	p5 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = p5
	p6 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(d))) = p6
	goto b
aF:
	lA = *(*int32)(unsafe.Add(a, uint32(w)))
	lB = *(*int32)(unsafe.Add(a, uint32(w+4)))
	aZ = Fn2191(m, lA, lB)
	a = m.M
	if aZ == 0 {
		goto bi
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aZ
	lC = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	if cX == lC {
		goto bj
	}
	goto B
bk:
	pm = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = pm
	pn = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = pn
	po = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = po
	pp = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = pp
	pq = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(d))) = pq
	goto b
bl:
	ln = *(*int32)(unsafe.Add(a, uint32(b)+180))
	fF = *(*int32)(unsafe.Add(a, uint32(b)+184))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+188))
	lo = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(aY) <= uint32(lo-bx) {
		goto bm
	}
	by = b + 52
	lp = m.G0
	ay = lp - 16
	m.G0 = ay
	cQ = aY + bx
	if uint32(aY) <= uint32(cQ) {
		goto bn
	}
	fG = 0
	Fn257(m, fG, fG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	pj = *(*int64)(unsafe.Add(a, uint32(b)+428))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = pj
	pk = *(*int64)(unsafe.Add(a, uint32(b)+436))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = pk
	pl = *(*int64)(unsafe.Add(a, uint32(b)+444))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = pl
	ll = *(*int32)(unsafe.Add(a, uint32(b)+452))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ll
	lm = *(*int32)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = lm
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cm
	*(*int32)(unsafe.Add(a, uint32(d))) = eR
	goto b
av:
	ey = n + 32
	ez = 0
	eA = base.B2i32(eq == ez) & base.B2i32(ce != ez)
	if uint32(ep) < 2 {
		aN = ey
		aT = eA
		goto i
	}
	cf = ce
	bj = ey
	bk = eA
	cg = n + 4
	goto aw
aA:
	eF = ci + -16
	eG = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if eG == 0 {
		w = eF
		x = V
		goto w
	}
	eH = *(*int32)(unsafe.Add(a, uint32(V)+4))
	cj = eF
	W = eH
bo:
	aM = *(*int32)(unsafe.Add(a, uint32(cj+4)))
	eI = *(*int32)(unsafe.Add(a, uint32(cj)))
	if eI < 0 {
		goto bp
	}
	eJ = 3
bq:
	switch eJ + -6 {
	case 0:
		goto br
	case 1:
		goto bs
	default:
		goto d
	}
bt:
	w = bl
	x = V
	goto w
q:
	eQ = W + 16
	if eQ != eH+eG<<4 {
		cj = bl
		W = eQ
		goto bo
	}
	goto bt
bu:
	eP = *(*int32)(unsafe.Add(a, uint32(W)+4))
	jZ = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	if uint32(jZ) <= uint32(eP) {
		goto d
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	bl = j0 + eP<<4
	goto q
bv:
	eN = *(*int32)(unsafe.Add(a, uint32(W)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	if uint32(eO) <= uint32(eN+-1) {
		goto d
	}
	jY = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	bl = jY + (eO-eN)<<4
	goto q
bs:
	jS = *(*int32)(unsafe.Add(a, uint32(W)))
	if jS != 0 {
		goto d
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	if eK == 0 {
		goto d
	}
	jT = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	jU = *(*int32)(unsafe.Add(a, uint32(W)+8))
	eL = *(*int32)(unsafe.Add(a, uint32(W)+12))
	ck = eK << 5
bw:
	cl = jT + ck
	jV = *(*int32)(unsafe.Add(a, uint32(cl+-24)))
	if jV != eL {
		goto bx
	}
	jW = *(*int32)(unsafe.Add(a, uint32(cl+-28)))
	jX = m.Env.Memcmp(m, jW, jU, eL)
	a = m.M
	if jX == 0 {
		goto by
	}
bx:
	eM = ck + -32
	if eM != 0 {
		ck = eM
		goto bw
	}
	goto d
br:
	jR = *(*int32)(unsafe.Add(a, uint32(W)))
	switch jR {
	default:
		goto d
	case 1:
		goto bu
	case 2:
		goto bv
	}
bp:
	eJ = eI ^ -2147483648
	goto bq
by:
	bl = cl + -16
	goto q
bz:
	li = *(*int32)(unsafe.Add(a, uint32(n)+56))
	lj = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn576(m, b+416, U, li, lj)
	a = m.M
	pe = *(*int64)(unsafe.Add(a, uint32(b)+416))
	if pe != 1 {
		goto a
	}
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = i6
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = i6
	pf = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = pf
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = i5
	pg = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = pg
	*(*int64)(unsafe.Add(a, uint32(b)+436)) = i4
	ph = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = ph
	*(*int64)(unsafe.Add(a, uint32(b)+444)) = i3
	pi = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = pi
	lk = *(*int32)(unsafe.Add(a, uint32(b)+448))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = lk
	goto b
bA:
	bv = b + 344
	Fn2181(m, bv, w)
	a = m.M
	aW = m.G1
	aX = b + 416
	Fn2182(m, aX, bv)
	a = m.M
	iY = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(y))) = i2
	fA = -1
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = fA
	base.MemoryCopy(m, cn, aX, int32(72))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 4294967296
	fB = 1
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fB
	Fn2181(m, aX, w)
	a = m.M
	Fn2182(m, bv, aX)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = iY
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = iZ
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = i0
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = i1
	*(*int64)(unsafe.Add(a, uint32(r))) = i2
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = fA
	k8 = *(*int32)(unsafe.Add(a, uint32(n)+60))
	k9 = *(*int32)(unsafe.Add(a, uint32(n)+64))
	Fn1961(m, aX, x, bv, ar&fB, k8, k9)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	la = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cN != la {
		goto F
	}
	bw = b + 52
	lb = m.G0
	ax = lb - 16
	m.G0 = ax
	cO = 4
	fC = *(*int32)(unsafe.Add(a, uint32(bw)))
	lc = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	fD = fC << 1
	if uint32(cO) < uint32(fD) {
		goto bB
	}
	cP = cO
bC:
	Fn259(m, ax+cO, fC, lc, cP, 8, 72)
	a = m.M
	ld = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if ld != 1 {
		goto bD
	}
	le = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	lf = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	Fn257(m, le, lf)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	kA = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+120)) = uint8(kA)
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = -1
	e9 = w + 4
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e9
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(F)+38)))
	if kB != 2 {
		goto bF
	}
	kC = 1
	*(*uint8)(unsafe.Add(a, uint32(F)+38)) = uint8(kC)
bF:
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+16))
	if fb == 0 {
		goto a
	}
	fc = *(*int32)(unsafe.Add(a, uint32(fa)+12))
	b7 = 0
	cy = fc
bG:
	kD = *(*int32)(unsafe.Add(a, uint32(n)+68))
	Fn1871(m, b+176, kD+8, cy, F)
	a = m.M
	fd = *(*int32)(unsafe.Add(a, uint32(b)+176))
	switch fd + 1 {
	case 0:
		goto bH
	case 1:
		goto bI
	default:
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(aS)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = k7
	pa = *(*int64)(unsafe.Add(a, uint32(aS)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = pa
	pb = *(*int64)(unsafe.Add(a, uint32(aS)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = pb
	pc = *(*int64)(unsafe.Add(a, uint32(aS)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = pc
	pd = *(*int64)(unsafe.Add(a, uint32(aS)))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = pd
	*(*int32)(unsafe.Add(a, uint32(d))) = fd
	goto b
aI:
	kn = *(*int32)(unsafe.Add(a, uint32(b)+180))
	eV = *(*int32)(unsafe.Add(a, uint32(b)+184))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+188))
	ko = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(aU) <= uint32(ko-bn) {
		goto bJ
	}
	bo = b + 52
	kp = m.G0
	at = kp - 16
	m.G0 = at
	cr = aU + bn
	if uint32(aU) <= uint32(cr) {
		goto bK
	}
	eW = 0
	Fn257(m, eW, eW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	ke = *(*int32)(unsafe.Add(a, uint32(b)+180))
	co = *(*int32)(unsafe.Add(a, uint32(b)+300))
	kf = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if co != kf {
		goto G
	}
	bm = b + 292
	kg = m.G0
	as = kg - 16
	m.G0 = as
	cp = 4
	eS = *(*int32)(unsafe.Add(a, uint32(bm)))
	kh = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	eT = eS << 1
	if uint32(cp) < uint32(eT) {
		goto bL
	}
	cq = cp
bM:
	eU = 4
	Fn3040(m, as+cp, eS, kh, cq, eU, eU)
	a = m.M
	ki = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if ki != 1 {
		goto bN
	}
	kj = *(*int32)(unsafe.Add(a, uint32(as)+8))
	kk = *(*int32)(unsafe.Add(a, uint32(as)+12))
	Fn257(m, kj, kk)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	kc = *(*int32)(unsafe.Add(a, uint32(n)+68))
	Fn1871(m, b+176, kc+8, w, F)
	a = m.M
	kd = *(*int32)(unsafe.Add(a, uint32(b)+176))
	switch kd + 1 {
	case 0:
		goto a8
	case 1:
		goto bb
	default:
		goto bh
	}
aE:
	ka = *(*int32)(unsafe.Add(a, uint32(n)+68))
	Fn1871(m, b+176, ka+8, w, F)
	a = m.M
	kb = *(*int32)(unsafe.Add(a, uint32(b)+176))
	switch kb + 1 {
	case 0:
		goto bz
	case 1:
		goto bl
	default:
		goto bk
	}
aD:
	j9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if j9 == -2147483642 {
		goto bE
	}
	cn = m.Env.Malloc(m, int32(72))
	a = m.M
	if cn != 0 {
		goto bA
	}
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	km = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(km+co<<2))) = ke
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = co + 1
	goto a
bL:
	cq = eT
	goto bM
bN:
	kl = *(*int32)(unsafe.Add(a, uint32(as)+8))
	*(*int32)(unsafe.Add(a, uint32(bm))) = cq
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = kl
	m.G0 = as + 16
	goto G
H:
	if kn == 0 {
		goto bO
	}
	m.Env.Free(m, eV)
	a = m.M
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e8
	goto a
I:
	e0 = 72
	cw = eZ + cv*e0
	cx = eV
	e1 = cv
	e2 = aU * e0
bP:
	e3 = b + 416
	bp = 72
	base.MemoryCopy(m, e3, cx, bp)
	e4 = b + 344
	e5 = 1
	ky = *(*int32)(unsafe.Add(a, uint32(n)+60))
	kz = *(*int32)(unsafe.Add(a, uint32(n)+64))
	Fn1961(m, e4, x, e3, ar&e5, ky, kz)
	a = m.M
	base.MemoryCopy(m, cw, e4, bp)
	e6 = e1 + e5
	e7 = e2 + -72
	if e7 != 0 {
		cw = cw + bp
		cx = cx + bp
		e1 = e6
		e2 = e7
		goto bP
	}
	e8 = e6
	goto H
bJ:
	if aU == 0 {
		e8 = bn
		goto H
	}
	kx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eZ = kx
	cv = bn
	goto I
bQ:
	kv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	eZ = kv
	cv = kw
	goto I
bK:
	cs = 4
	eX = *(*int32)(unsafe.Add(a, uint32(bo)))
	kq = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	eY = eX << 1
	if uint32(cr) < uint32(eY) {
		goto bR
	}
	ct = cr
bS:
	if uint32(ct) < uint32(cs) {
		goto bT
	}
	cu = ct
bU:
	Fn259(m, at+cs, eX, kq, cu, 8, 72)
	a = m.M
	kr = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if kr != 1 {
		goto bV
	}
	ks = *(*int32)(unsafe.Add(a, uint32(at)+8))
	kt = *(*int32)(unsafe.Add(a, uint32(at)+12))
	Fn257(m, ks, kt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	ct = eY
	goto bS
bT:
	cu = cs
	goto bU
bV:
	ku = *(*int32)(unsafe.Add(a, uint32(at)+8))
	*(*int32)(unsafe.Add(a, uint32(bo))) = cu
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = ku
	m.G0 = at + 16
	goto bQ
J:
	fz = cy + 16
	if fz != fc+fb<<4 {
		b7 = b7 + 1
		cy = fz
		goto bG
	}
	goto a
bI:
	kN = *(*int32)(unsafe.Add(a, uint32(b)+180))
	fh = *(*int32)(unsafe.Add(a, uint32(b)+184))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+188))
	kO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	br = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(aV) <= uint32(kO-br) {
		goto bW
	}
	bs = b + 52
	kP = m.G0
	av = kP - 16
	m.G0 = av
	cC = aV + br
	if uint32(aV) <= uint32(cC) {
		goto bX
	}
	fi = 0
	Fn257(m, fi, fi)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	kE = *(*int32)(unsafe.Add(a, uint32(b)+180))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+300))
	kF = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if cz != kF {
		goto K
	}
	bq = b + 292
	kG = m.G0
	au = kG - 16
	m.G0 = au
	cA = 4
	fe = *(*int32)(unsafe.Add(a, uint32(bq)))
	kH = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	ff = fe << 1
	if uint32(cA) < uint32(ff) {
		goto bY
	}
	cB = cA
bZ:
	fg = 4
	Fn3040(m, au+cA, fe, kH, cB, fg, fg)
	a = m.M
	kI = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if kI != 1 {
		goto b0
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(au)+8))
	kK = *(*int32)(unsafe.Add(a, uint32(au)+12))
	Fn257(m, kJ, kK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	kM = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(kM+cz<<2))) = kE
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cz + 1
	goto J
bY:
	cB = ff
	goto bZ
b0:
	kL = *(*int32)(unsafe.Add(a, uint32(au)+8))
	*(*int32)(unsafe.Add(a, uint32(bq))) = cB
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = kL
	m.G0 = au + 16
	goto K
L:
	if kN == 0 {
		goto b1
	}
	m.Env.Free(m, fh)
	a = m.M
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fy
	goto J
M:
	fm = 72
	cH = fl + cG*fm
	cI = fh
	fn = cG
	fo = aV * fm
b2:
	base.MemoryCopy(m, b+416, cI, int32(72))
	fp = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if fp == -1 {
		goto b3
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+480))
	if cJ != fp {
		goto N
	}
	kY = m.G0
	aw = kY - 16
	m.G0 = aw
	cK = 4
	fq = *(*int32)(unsafe.Add(a, uint32(p)))
	kZ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fr = fq << 1
	if uint32(cK) < uint32(fr) {
		goto b4
	}
	cL = cK
b5:
	Fn259(m, aw+cK, fq, kZ, cL, 8, 16)
	a = m.M
	k0 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if k0 != 1 {
		goto b6
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	k2 = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	Fn257(m, k1, k2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	if aV == 0 {
		fy = br
		goto L
	}
	kX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fl = kX
	cG = br
	goto M
b7:
	kV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kW = *(*int32)(unsafe.Add(a, uint32(b)+60))
	fl = kV
	cG = kW
	goto M
bX:
	cD = 4
	fj = *(*int32)(unsafe.Add(a, uint32(bs)))
	kQ = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	fk = fj << 1
	if uint32(cC) < uint32(fk) {
		goto b8
	}
	cE = cC
b9:
	if uint32(cE) < uint32(cD) {
		goto ca
	}
	cF = cE
cb:
	Fn259(m, av+cD, fj, kQ, cF, 8, 72)
	a = m.M
	kR = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if kR != 1 {
		goto cc
	}
	kS = *(*int32)(unsafe.Add(a, uint32(av)+8))
	kT = *(*int32)(unsafe.Add(a, uint32(av)+12))
	Fn257(m, kS, kT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	cE = fk
	goto b9
ca:
	cF = cD
	goto cb
cc:
	kU = *(*int32)(unsafe.Add(a, uint32(av)+8))
	*(*int32)(unsafe.Add(a, uint32(bs))) = cF
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = kU
	m.G0 = av + 16
	goto b7
cd:
	fy = fw
	goto L
O:
	bu = 72
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = ft
	fu = b + 344
	cM = b + 416
	base.MemoryCopy(m, fu, cM, bu)
	fv = 1
	k5 = *(*int32)(unsafe.Add(a, uint32(n)+60))
	k6 = *(*int32)(unsafe.Add(a, uint32(n)+64))
	Fn1961(m, cM, x, fu, ar&fv, k5, k6)
	a = m.M
	base.MemoryCopy(m, cH, cM, bu)
	fw = fn + fv
	fx = fo + -72
	if fx != 0 {
		cH = cH + bu
		cI = cI + bu
		fn = fw
		fo = fx
		goto b2
	}
	goto cd
b3:
	bt = m.Env.Malloc(m, int32(48))
	a = m.M
	if bt == 0 {
		goto bg
	}
	*(*int64)(unsafe.Add(a, uint32(bt)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(bt))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = 3
	ft = 1
	goto O
N:
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+476))
	fs = k4 + cJ<<4
	*(*int64)(unsafe.Add(a, uint32(fs)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(fs))) = 2
	ft = cJ + 1
	goto O
b4:
	cL = fr
	goto b5
b6:
	k3 = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	*(*int32)(unsafe.Add(a, uint32(p))) = cL
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = k3
	m.G0 = aw + 16
	goto N
F:
	lh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fE = 72
	base.MemoryCopy(m, lh+cN*fE, b+416, fE)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cN + 1
	Fn1259(m, b+112)
	a = m.M
	goto a
bB:
	cP = fD
	goto bC
bD:
	lg = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	*(*int32)(unsafe.Add(a, uint32(bw))) = cP
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = lg
	m.G0 = ax + 16
	goto F
P:
	if ln == 0 {
		goto ce
	}
	m.Env.Free(m, fF)
	a = m.M
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fS
	goto a
Q:
	fK = 72
	cV = fJ + cU*fK
	cW = fF
	fL = cU
	fM = aY * fK
cf:
	fN = b + 416
	bz = 72
	base.MemoryCopy(m, fN, cW, bz)
	fO = b + 344
	fP = 1
	ly = *(*int32)(unsafe.Add(a, uint32(n)+60))
	lz = *(*int32)(unsafe.Add(a, uint32(n)+64))
	Fn1961(m, fO, x, fN, ar&fP, ly, lz)
	a = m.M
	base.MemoryCopy(m, cV, fO, bz)
	fQ = fL + fP
	fR = fM + -72
	if fR != 0 {
		cV = cV + bz
		cW = cW + bz
		fL = fQ
		fM = fR
		goto cf
	}
	fS = fQ
	goto P
bm:
	if aY == 0 {
		fS = bx
		goto P
	}
	lx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fJ = lx
	cU = bx
	goto Q
cg:
	lv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	lw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	fJ = lv
	cU = lw
	goto Q
bn:
	cR = 4
	fH = *(*int32)(unsafe.Add(a, uint32(by)))
	lq = *(*int32)(unsafe.Add(a, uint32(by)+4))
	fI = fH << 1
	if uint32(cQ) < uint32(fI) {
		goto ch
	}
	cS = cQ
ci:
	if uint32(cS) < uint32(cR) {
		goto cj
	}
	cT = cS
ck:
	Fn259(m, ay+cR, fH, lq, cT, 8, 72)
	a = m.M
	lr = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if lr != 1 {
		goto cl
	}
	ls = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	lt = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	Fn257(m, ls, lt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	cS = fI
	goto ci
cj:
	cT = cR
	goto ck
cl:
	lu = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	*(*int32)(unsafe.Add(a, uint32(by))) = cT
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = lu
	m.G0 = ay + 16
	goto cg
bj:
	fX = aZ
cm:
	lN = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if lN == -1 {
		goto cn
	}
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = c2
	lO = m.Env.PyDict_Next(m, fX, jK, b+344, b+416)
	a = m.M
	if lO == c2 {
		goto co
	}
	lP = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = lP + -1
	o = *(*int32)(unsafe.Add(a, uint32(b)+344))
	fY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fY {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = fY + 1
cp:
	s = *(*int32)(unsafe.Add(a, uint32(b)+416))
	fZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fZ {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = fZ + 1
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = s
	f0 = 1
	Fn1965(m, b+304, b+168, f0, 0)
	a = m.M
	lQ = *(*int32)(unsafe.Add(a, uint32(b)+304))
	switch lQ + f0 {
	case 0:
		goto cr
	case 1:
		goto cs
	default:
	}
	pX = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = pX
	pY = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = pY
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = pZ
	p0 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = p0
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(d))) = p1
	goto C
bi:
	cY = b + 416
	Fn2181(m, cY, w)
	a = m.M
	a0 = m.G1
	fT = b + 344
	Fn2182(m, fT, cY)
	a = m.M
	pr = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = pr
	ps = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = ps
	pt = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = pt
	pu = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = pu
	pv = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(r))) = pv
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = -1
	lD = *(*int32)(unsafe.Add(a, uint32(n)+60))
	lE = *(*int32)(unsafe.Add(a, uint32(n)+64))
	Fn1961(m, cY, x, fT, ar&1, lD, lE)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	lF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cZ != lF {
		goto R
	}
	bA = b + 52
	lG = m.G0
	az = lG - 16
	m.G0 = az
	c0 = 4
	fU = *(*int32)(unsafe.Add(a, uint32(bA)))
	lH = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	fV = fU << 1
	if uint32(c0) < uint32(fV) {
		goto ct
	}
	c1 = c0
cu:
	Fn259(m, az+c0, fU, lH, c1, 8, 72)
	a = m.M
	lI = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if lI != 1 {
		goto cv
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(az)+8))
	lK = *(*int32)(unsafe.Add(a, uint32(az)+12))
	Fn257(m, lJ, lK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	lM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fW = 72
	base.MemoryCopy(m, lM+cZ*fW, b+416, fW)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cZ + 1
	goto a
ct:
	c1 = fV
	goto cu
cv:
	lL = *(*int32)(unsafe.Add(a, uint32(az)+8))
	*(*int32)(unsafe.Add(a, uint32(bA))) = c1
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = lL
	m.G0 = az + 16
	goto R
f:
	mG = *(*int32)(unsafe.Add(a, uint32(b)+160))
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	mH = *(*int32)(unsafe.Add(a, uint32(gZ)+8))
	if mG != mH {
		goto B
	}
	fX = gZ
	goto cm
S:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto f
r:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dm
	Fn1885(m, b+112)
	a = m.M
	gV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gV {
		goto T
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gW
	if gW != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
T:
	gX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gX {
		goto f
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gY
	if gY != 0 {
		goto f
	}
	goto S
cw:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	mE = m.G1
	mF = m.G1
	Fn217(m, mF+206009, 145, mE+518420)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	gA = *(*int32)(unsafe.Add(a, uint32(b)+316))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+312))
	ml = *(*int32)(unsafe.Add(a, uint32(b)+308))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ml
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bG
	gB = gA * 72
	gC = bG + gB
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gC
	if gA == 0 {
		dm = bG
		goto r
	}
	v = bG
	gD = gB
cz:
	gE = *(*int32)(unsafe.Add(a, uint32(v+56)))
	if gE == -2 {
		goto cA
	}
	pK = *(*int64)(unsafe.Add(a, uint32(v+60)))
	*(*int64)(unsafe.Add(a, uint32(er))) = pK
	mm = *(*int32)(unsafe.Add(a, uint32(v+68)))
	*(*int32)(unsafe.Add(a, uint32(er)+8)) = mm
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = gE
	pL = *(*int64)(unsafe.Add(a, uint32(v)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = pL
	pM = *(*int64)(unsafe.Add(a, uint32(v)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = pM
	pN = *(*int64)(unsafe.Add(a, uint32(v)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = pN
	pO = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = pO
	pP = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = pP
	pQ = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = pQ
	pR = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = pR
	gF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741824 <= gF {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = gF + 1
cB:
	Fn1969(m, b+416, b+176, o)
	a = m.M
	mn = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[20])))
	if mo <= 0 {
		goto cx
	}
	bH = *(*int32)(unsafe.Add(a, uint32(n)+56))
	gG = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gG {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = gG + 1
cC:
	gH = *(*int32)(unsafe.Add(a, uint32(n)+64))
	gI = *(*int32)(unsafe.Add(a, uint32(n)+60))
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if gJ == -1 {
		goto cD
	}
	df = *(*int32)(unsafe.Add(a, uint32(b)+480))
	if df != gJ {
		goto U
	}
	mp = m.G0
	aC = mp - 16
	m.G0 = aC
	dg = 4
	gK = *(*int32)(unsafe.Add(a, uint32(p)))
	mq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gL = gK << 1
	if uint32(dg) < uint32(gL) {
		goto cE
	}
	dh = dg
cF:
	Fn259(m, aC+dg, gK, mq, dh, 8, 16)
	a = m.M
	mr = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if mr != 1 {
		goto cG
	}
	ms = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	mt = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	Fn257(m, ms, mt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	pF = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = pF
	pG = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = pG
	pH = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = pH
	pI = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = pI
	pJ = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(d))) = pJ
	goto C
cn:
	gz = m.G1
	mj = m.G0
	X = mj - 32
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = gz + 50028
	mk = 1
	*(*uint16)(unsafe.Add(a, uint32(X)+28)) = uint16(mk)
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = gz + 495412
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = X + 12
	Fn2771(m, X+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+312))
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if f3 == -2 {
		goto cI
	}
	if f3 < 1 {
		goto l
	}
	m.Env.Free(m, bB)
	a = m.M
l:
	lR = *(*int32)(unsafe.Add(a, uint32(n)+68))
	Fn1889(m, b+176, lR+8, b+172, F)
	a = m.M
	lS = *(*int32)(unsafe.Add(a, uint32(b)+176))
	switch lS + 1 {
	case 0:
		goto cJ
	case 1:
		goto cK
	default:
		goto cH
	}
co:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	f1 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < f1 {
		goto a
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = f2
	if f2 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
	goto a
cI:
	f4 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < f4 {
		goto l
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = f5
	if f5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	goto l
V:
	gv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gv {
		goto W
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gw
	if gw != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
W:
	if gu == 0 {
		goto f
	}
	gx = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gx {
		goto f
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gy
	if gy != 0 {
		goto f
	}
	goto S
cL:
	gu = 0
	goto V
cK:
	lV = *(*int32)(unsafe.Add(a, uint32(b)+180))
	f8 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	lW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(a1) <= uint32(lW-bC) {
		goto cM
	}
	bD = b + 52
	lX = m.G0
	aA = lX - 16
	m.G0 = aA
	c4 = a1 + bC
	if uint32(a1) <= uint32(c4) {
		goto cN
	}
	f9 = 0
	Fn257(m, f9, f9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cJ:
	lT = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn544(m, b+416, U, o, lT)
	a = m.M
	pw = *(*int64)(unsafe.Add(a, uint32(b)+416))
	if pw != 1 {
		goto cL
	}
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ja
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = ja
	px = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = px
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = i9
	py = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = py
	*(*int64)(unsafe.Add(a, uint32(b)+436)) = i8
	pz = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = pz
	*(*int64)(unsafe.Add(a, uint32(b)+444)) = i7
	pA = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = pA
	lU = *(*int32)(unsafe.Add(a, uint32(b)+448))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = lU
	f6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < f6 {
		goto e
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = f7
	if f7 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto e
X:
	if lV == 0 {
		goto cO
	}
	m.Env.Free(m, f8)
	a = m.M
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gt
	gu = 1
	goto V
Y:
	gd = 72
	c9 = f8
	da = gc + c8*gd
	ge = c8
	gf = a1 * gd
cP:
	base.MemoryCopy(m, b+416, c9, int32(72))
	gg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gg {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = gg + 1
cQ:
	Fn1312(m, b+344, o)
	a = m.M
	gh = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gh {
		goto Z
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gi
	if gi != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Z:
	gj = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if gj == -1 {
		goto cR
	}
	db = *(*int32)(unsafe.Add(a, uint32(b)+480))
	if db != gj {
		goto aa
	}
	ma = m.G0
	aB = ma - 16
	m.G0 = aB
	dc = 4
	gk = *(*int32)(unsafe.Add(a, uint32(p)))
	mb = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gl = gk << 1
	if uint32(dc) < uint32(gl) {
		goto cS
	}
	dd = dc
cT:
	Fn259(m, aB+dc, gk, mb, dd, 8, 16)
	a = m.M
	mc = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	if mc != 1 {
		goto cU
	}
	md = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	me = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	Fn257(m, md, me)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	if a1 == 0 {
		gt = bC
		goto X
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gc = l9
	c8 = bC
	goto Y
cV:
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	l8 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	gc = l7
	c8 = l8
	goto Y
cN:
	c5 = 4
	ga = *(*int32)(unsafe.Add(a, uint32(bD)))
	lY = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	gb = ga << 1
	if uint32(c4) < uint32(gb) {
		goto cW
	}
	c6 = c4
cX:
	if uint32(c6) < uint32(c5) {
		goto cY
	}
	c7 = c6
cZ:
	Fn259(m, aA+c5, ga, lY, c7, 8, 72)
	a = m.M
	lZ = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if lZ != 1 {
		goto c0
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	l5 = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	Fn257(m, l4, l5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cW:
	c6 = gb
	goto cX
cY:
	c7 = c5
	goto cZ
c0:
	l6 = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	*(*int32)(unsafe.Add(a, uint32(bD))) = c7
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = l6
	m.G0 = aA + 16
	goto cV
c1:
	gt = gr
	goto X
ab:
	bF = 72
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = gn
	gp = b + 344
	de = b + 416
	base.MemoryCopy(m, gp, de, bF)
	gq = 1
	mh = *(*int32)(unsafe.Add(a, uint32(n)+60))
	mi = *(*int32)(unsafe.Add(a, uint32(n)+64))
	Fn1961(m, de, x, gp, ar&gq, mh, mi)
	a = m.M
	base.MemoryCopy(m, da, de, bF)
	gr = ge + gq
	gs = gf + -72
	if gs != 0 {
		c9 = c9 + bF
		da = da + bF
		ge = gr
		gf = gs
		goto cP
	}
	goto c1
cR:
	bE = m.Env.Malloc(m, int32(48))
	a = m.M
	if bE == 0 {
		goto cy
	}
	pD = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(bE)+8)) = pD
	pE = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(bE))) = pE
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = 3
	gn = 1
	goto ab
aa:
	mg = *(*int32)(unsafe.Add(a, uint32(b)+476))
	gm = mg + db<<4
	pB = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(gm))) = pB
	pC = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(gm)+8)) = pC
	gn = db + 1
	goto ab
cS:
	dd = gl
	goto cT
cU:
	mf = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	*(*int32)(unsafe.Add(a, uint32(p))) = dd
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = mf
	m.G0 = aB + 16
	goto aa
c2:
	dm = gC
	goto r
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = gO
	gP = b + 344
	gQ = b + 416
	gR = 72
	base.MemoryCopy(m, gP, gQ, gR)
	Fn979(m, r)
	a = m.M
	a2 = m.G1
	pS = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = pS
	pT = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = pT
	pU = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = pU
	pV = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = pV
	pW = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(r))) = pW
	base.MemoryCopy(m, gQ, gP, gR)
	di = *(*int32)(unsafe.Add(a, uint32(b)+60))
	mw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if di != mw {
		goto ad
	}
	bJ = b + 52
	mx = m.G0
	aD = mx - 16
	m.G0 = aD
	dj = 4
	gS = *(*int32)(unsafe.Add(a, uint32(bJ)))
	my = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	gT = gS << 1
	if uint32(dj) < uint32(gT) {
		goto c3
	}
	dk = dj
c4:
	Fn259(m, aD+dj, gS, my, dk, 8, 72)
	a = m.M
	mz = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if mz != 1 {
		goto c5
	}
	mA = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	mB = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	Fn257(m, mA, mB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cD:
	aO = m.Env.Malloc(m, int32(48))
	a = m.M
	if aO == 0 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = gH
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = gI
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = bH
	gN = 1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gN
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = 3
	gO = gN
	goto ac
cA:
	dm = v + 72
	goto r
U:
	mv = *(*int32)(unsafe.Add(a, uint32(b)+476))
	bI = mv + df<<4
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = gH
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = gI
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = bH
	gM = 1
	*(*int32)(unsafe.Add(a, uint32(bI))) = gM
	gO = df + gM
	goto ac
cE:
	dh = gL
	goto cF
cG:
	mu = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	*(*int32)(unsafe.Add(a, uint32(p))) = dh
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = mu
	m.G0 = aC + 16
	goto U
ad:
	dl = 72
	mD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	base.MemoryCopy(m, mD+di*dl, b+416, dl)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = di + 1
	gU = gD + -72
	if gU != 0 {
		v = v + dl
		gD = gU
		goto cz
	}
	goto c2
c3:
	dk = gT
	goto c4
c5:
	mC = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dk
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = mC
	m.G0 = aD + 16
	goto ad
bf:
	m8 = *(*int32)(unsafe.Add(a, uint32(n)+68))
	Y = m.Env.PyDict_New(m)
	a = m.M
	if Y == 0 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Y
	Fn1889(m, b+176, m8+8, b+112, F)
	a = m.M
	m9 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	switch m9 + 1 {
	case 0:
		goto c7
	case 1:
		goto c8
	default:
	}
	qM = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = qM
	qN = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = qN
	qO = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = qO
	qP = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = qP
	qQ = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(d))) = qQ
c9:
	hJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hJ {
		goto b
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hK
	if hK != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto b
be:
	mJ = *(*int32)(unsafe.Add(a, uint32(n)+68))
	mK = *(*int32)(unsafe.Add(a, uint32(n)+60))
	mL = *(*int32)(unsafe.Add(a, uint32(n)+64))
	Fn1963(m, b+416, mJ+8, mK, mL, F)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(b)+420))
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if g0 != -1 {
		p7 = *(*int64)(unsafe.Add(a, uint32(b)+448))
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = p7
		p8 = *(*int64)(unsafe.Add(a, uint32(b)+440))
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = p8
		p9 = *(*int64)(unsafe.Add(a, uint32(b)+432))
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = p9
		qa = *(*int64)(unsafe.Add(a, uint32(b)+424))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = qa
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = bK
		*(*int32)(unsafe.Add(a, uint32(d))) = g0
		goto b
	}
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+72)))
	if bK == 0 {
		goto da
	}
	if uint32(g1) < 2 {
		goto db
	}
	mM = *(*int32)(unsafe.Add(a, uint32(n)+56))
	Fn576(m, b+416, U, mM, bK)
	a = m.M
	mN = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if mN == 0 {
		goto a
	}
	jb = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = je
	g2 = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = g2
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = je
	qb = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = qb
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = jd
	qc = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = qc
	*(*int64)(unsafe.Add(a, uint32(b)+436)) = jc
	qd = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = qd
	*(*int64)(unsafe.Add(a, uint32(b)+444)) = jb
	qe = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = qe
	mO = *(*int32)(unsafe.Add(a, uint32(b)+448))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = mO
	iH = b
	iI = g2
	iJ = U
	goto aJ
da:
	switch g1 {
	case 0:
		goto dc
	case 1:
		goto dd
	default:
	case 3:
		goto de
	}
	he = m.G1
	Fn217(m, he+211140, 81, he+492848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
db:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+300))
	mP = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if dn != mP {
		goto ae
	}
	bL = b + 292
	mQ = m.G0
	aE = mQ - 16
	m.G0 = aE
	do = 4
	g3 = *(*int32)(unsafe.Add(a, uint32(bL)))
	mR = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	g4 = g3 << 1
	if uint32(do) < uint32(g4) {
		goto df
	}
	dp = do
dg:
	g5 = 4
	Fn3040(m, aE+do, g3, mR, dp, g5, g5)
	a = m.M
	mS = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if mS != 1 {
		goto dh
	}
	mT = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	mU = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	Fn257(m, mT, mU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	mW = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(mW+dn<<2))) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = dn + 1
	goto a
df:
	dp = g4
	goto dg
dh:
	mV = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	*(*int32)(unsafe.Add(a, uint32(bL))) = dp
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = mV
	m.G0 = aE + 16
	goto ae
s:
	if jJ == 0 {
		goto di
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if uint32(g6) < 2 {
		goto dj
	}
	mX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	mY = *(*int32)(unsafe.Add(a, uint32(n)+8))
	g7 = mY
	g8 = mX
dk:
	if g8 != 0 {
		g9 = g7
		goto dl
	}
di:
	g9 = n + 32
dl:
	Fn1964(m, b+176, g9)
	a = m.M
	ha = b + 344
	Fn2181(m, ha, jF)
	a = m.M
	Fn2182(m, b+416, ha)
	a = m.M
	qu = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = qu
	qv = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = qv
	qw = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = qw
	qx = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = qx
	qy = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(y))) = qy
	qz = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(p))) = qz
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = mZ
	dq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dq != m0 {
		goto af
	}
	bM = b + 52
	m1 = m.G0
	aF = m1 - 16
	m.G0 = aF
	dr = 4
	hb = *(*int32)(unsafe.Add(a, uint32(bM)))
	m2 = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	hc = hb << 1
	if uint32(dr) < uint32(hc) {
		goto dm
	}
	ds = dr
dn:
	Fn259(m, aF+dr, hb, m2, ds, 8, 72)
	a = m.M
	m3 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if m3 != 1 {
		goto do
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	m5 = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	Fn257(m, m4, m5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dc:
	a5 = m.G1
	qp = *(*int64)(unsafe.Add(a, uint32(a5)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = qp
	qq = *(*int64)(unsafe.Add(a, uint32(a5)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = qq
	qr = *(*int64)(unsafe.Add(a, uint32(a5)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = qr
	qs = *(*int64)(unsafe.Add(a, uint32(a5)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = qs
	qt = *(*int64)(unsafe.Add(a, uint32(a5)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = qt
	goto s
dd:
	a4 = m.G1
	qk = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = qk
	ql = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ql
	qm = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = qm
	qn = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = qn
	qo = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = qo
	goto s
de:
	a3 = m.G1
	qf = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = qf
	qg = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = qg
	qh = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = qh
	qi = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = qi
	qj = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = qj
	goto s
dj:
	g7 = n + 4
	g8 = g6
	goto dk
af:
	m7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hd = 72
	base.MemoryCopy(m, m7+dq*hd, b+416, hd)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dq + 1
	goto a
dm:
	ds = hc
	goto dn
do:
	m6 = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	*(*int32)(unsafe.Add(a, uint32(bM))) = ds
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = m6
	m.G0 = aF + 16
	goto af
dp:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dq:
	nN = m.G1
	nO = m.G1
	Fn217(m, nO+206009, 145, nN+518420)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dr:
	Fn193(m, bN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c6:
	nM = m.G1
	Fn167(m, nM+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	hH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hH {
		goto a
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hI
	if hI != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto a
c8:
	ns = *(*int32)(unsafe.Add(a, uint32(b)+180))
	hm = *(*int32)(unsafe.Add(a, uint32(b)+184))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	nt = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(a6) <= uint32(nt-bP) {
		goto ds
	}
	bQ = b + 52
	nu = m.G0
	aG = nu - 16
	m.G0 = aG
	du = a6 + bP
	if uint32(a6) <= uint32(du) {
		goto dt
	}
	hn = 0
	Fn257(m, hn, hn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c7:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = Z
	na = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(na)+87)))
	if nb&32 != 0 {
		goto du
	}
	nc = m.G14
	hf = *(*int32)(unsafe.Add(a, uint32(nc)))
	if 1073741823 < hf {
		goto dv
	}
	nd = m.G14
	*(*int32)(unsafe.Add(a, uint32(nd))) = hf + 1
dv:
	ne = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = ne
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = Z
	dt = m.G1
	nf = m.G0
	z = nf - 32
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(z))) = dt + 475794
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = dt + 492816
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = b + 416
	hg = m.G2
	jf = 32
	hh = 8
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = base.I64_extend_i32_u(hg+28)<<(uint(jf)%64) | base.I64_extend_i32_u(z+hh)
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = base.I64_extend_i32_u(hg+hh)<<(uint(jf)%64) | base.I64_extend_i32_u(z)
	ng = m.G1
	Fn217(m, ng+3518, z+16, dt+492864)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
du:
	nh = m.Env.PyDict_Update(m, U, Z)
	a = m.M
	if -1 < nh {
		goto dw
	}
	bN = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if bN == 0 {
		goto dx
	}
	ni = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	nk = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[10])))
	if nk == 2 {
		goto dy
	}
	Fn187(m, b+575)
	a = m.M
dy:
	nl = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[11])))
	if nj == nm {
		goto dr
	}
	bO = b + 536
	hi = 0
	nn = m.G0
	hj = 48
	t = nn - hj
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = bN
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+8)) = uint8(hi)
	*(*uint8)(unsafe.Add(a, uint32(t)+36)) = uint8(hi)
	no = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+47)) = uint8(no)
	Fn3039(m, t+36, t+47)
	a = m.M
	qA = *(*int64)(unsafe.Add(a, uint32(t)+32))
	*(*int64)(unsafe.Add(a, uint32(bO)+24)) = qA
	qB = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(bO)+16)) = qB
	qC = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(bO)+8)) = qC
	qD = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(bO))) = qD
	m.G0 = t + hj
dz:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	qE = *(*int64)(unsafe.Add(a, uint32(bi)))
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = qE
	qF = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = qF
	qG = *(*int64)(unsafe.Add(a, uint32(bi)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = qG
	qH = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = qH
	qI = *(*int64)(unsafe.Add(a, uint32(bi)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+436)) = qI
	qJ = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = qJ
	qK = *(*int64)(unsafe.Add(a, uint32(bi)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+444)) = qK
	qL = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = qL
	np = *(*int32)(unsafe.Add(a, uint32(b)+448))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = np
	Fn398(m, b+344)
	a = m.M
	goto c9
dw:
	nq = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[20])))
	if 0 < nr {
		goto dA
	}
	Fn224(m, Z)
	a = m.M
	goto h
dx:
	Fn189(m, b+536)
	a = m.M
	goto dz
dA:
	hk = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hk {
		goto h
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hl
	if hl != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	goto h
ag:
	if ns == 0 {
		goto dB
	}
	m.Env.Free(m, hm)
	a = m.M
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hG
	goto h
ah:
	hr = 72
	dz = hm
	dA = hq + dy*hr
	hs = dy
	ht = a6 * hr
dC:
	base.MemoryCopy(m, b+416, dz, int32(72))
	nD = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[20])))
	if nE <= 0 {
		goto dq
	}
	bR = *(*int32)(unsafe.Add(a, uint32(n)+56))
	hu = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hu {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = hu + 1
dD:
	hv = *(*int32)(unsafe.Add(a, uint32(n)+64))
	hw = *(*int32)(unsafe.Add(a, uint32(n)+60))
	hx = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if hx == -1 {
		goto dE
	}
	dB = *(*int32)(unsafe.Add(a, uint32(b)+480))
	if dB != hx {
		goto ai
	}
	nF = m.G0
	aH = nF - 16
	m.G0 = aH
	dC = 4
	hy = *(*int32)(unsafe.Add(a, uint32(p)))
	nG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hz = hy << 1
	if uint32(dC) < uint32(hz) {
		goto dF
	}
	dD = dC
dG:
	Fn259(m, aH+dC, hy, nG, dD, 8, 16)
	a = m.M
	nH = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if nH != 1 {
		goto dH
	}
	nI = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	nJ = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	Fn257(m, nI, nJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ds:
	if a6 == 0 {
		hG = bP
		goto ag
	}
	nC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hq = nC
	dy = bP
	goto ah
dI:
	nA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	nB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hq = nA
	dy = nB
	goto ah
dt:
	dv = 4
	ho = *(*int32)(unsafe.Add(a, uint32(bQ)))
	nv = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	hp = ho << 1
	if uint32(du) < uint32(hp) {
		goto dJ
	}
	dw = du
dK:
	if uint32(dw) < uint32(dv) {
		goto dL
	}
	dx = dw
dM:
	Fn259(m, aG+dv, ho, nv, dx, 8, 72)
	a = m.M
	nw = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if nw != 1 {
		goto dN
	}
	nx = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	ny = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	Fn257(m, nx, ny)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dJ:
	dw = hp
	goto dK
dL:
	dx = dv
	goto dM
dN:
	nz = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dx
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = nz
	m.G0 = aG + 16
	goto dI
dO:
	hG = hE
	goto ag
aj:
	bT = 72
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = hC
	hD = b + 344
	base.MemoryCopy(m, hD, b+416, bT)
	base.MemoryCopy(m, dA, hD, bT)
	hE = hs + 1
	hF = ht + -72
	if hF != 0 {
		dz = dz + bT
		dA = dA + bT
		hs = hE
		ht = hF
		goto dC
	}
	goto dO
dE:
	aP = m.Env.Malloc(m, int32(48))
	a = m.M
	if aP == 0 {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = hv
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = hw
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = bR
	hB = 1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hB
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = 3
	hC = hB
	goto aj
ai:
	nL = *(*int32)(unsafe.Add(a, uint32(b)+476))
	bS = nL + dB<<4
	*(*int32)(unsafe.Add(a, uint32(bS)+12)) = hv
	*(*int32)(unsafe.Add(a, uint32(bS)+8)) = hw
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = bR
	hA = 1
	*(*int32)(unsafe.Add(a, uint32(bS))) = hA
	hC = dB + hA
	goto aj
dF:
	dD = hz
	goto dG
dH:
	nK = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	*(*int32)(unsafe.Add(a, uint32(p))) = dD
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = nK
	m.G0 = aH + 16
	goto ai
ak:
	if nP == 0 {
		goto dP
	}
	m.Env.Free(m, hL)
	a = m.M
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hY
	goto a
al:
	hQ = 72
	dJ = hP + dI*hQ
	dK = hL
	hR = dI
	hS = a7 * hQ
dQ:
	hT = b + 416
	bW = 72
	base.MemoryCopy(m, hT, dK, bW)
	hU = b + 344
	hV = 1
	n0 = *(*int32)(unsafe.Add(a, uint32(n)+60))
	n1 = *(*int32)(unsafe.Add(a, uint32(n)+64))
	Fn1961(m, hU, x, hT, ar&hV, n0, n1)
	a = m.M
	base.MemoryCopy(m, dJ, hU, bW)
	hW = hR + hV
	hX = hS + -72
	if hX != 0 {
		dJ = dJ + bW
		dK = dK + bW
		hR = hW
		hS = hX
		goto dQ
	}
	hY = hW
	goto ak
bc:
	if a7 == 0 {
		hY = bU
		goto ak
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hP = nZ
	dI = bU
	goto al
dR:
	nX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	nY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hP = nX
	dI = nY
	goto al
bd:
	dF = 4
	hN = *(*int32)(unsafe.Add(a, uint32(bV)))
	nS = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	hO = hN << 1
	if uint32(dE) < uint32(hO) {
		goto dS
	}
	dG = dE
dT:
	if uint32(dG) < uint32(dF) {
		goto dU
	}
	dH = dG
dV:
	Fn259(m, aI+dF, hN, nS, dH, 8, 72)
	a = m.M
	nT = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if nT != 1 {
		goto dW
	}
	nU = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	nV = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	Fn257(m, nU, nV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dS:
	dG = hO
	goto dT
dU:
	dH = dF
	goto dV
dW:
	nW = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	*(*int32)(unsafe.Add(a, uint32(bV))) = dH
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = nW
	m.G0 = aI + 16
	goto dR
a9:
	n9 = m.Env.PyDict_Update(m, U, aa)
	a = m.M
	if -1 < n9 {
		goto dX
	}
	bX = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if bX == 0 {
		goto dY
	}
	oa = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	oc = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[10])))
	if oc == 2 {
		goto dZ
	}
	Fn187(m, b+575)
	a = m.M
dZ:
	od = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[11])))
	if ob == oe {
		goto a4
	}
	bY = b + 496
	h2 = 0
	of = m.G0
	h3 = 48
	u = of - h3
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = bX
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+8)) = uint8(h2)
	*(*uint8)(unsafe.Add(a, uint32(u)+36)) = uint8(h2)
	og = 1
	*(*uint8)(unsafe.Add(a, uint32(u)+47)) = uint8(og)
	Fn3039(m, u+36, u+47)
	a = m.M
	qR = *(*int64)(unsafe.Add(a, uint32(u)+32))
	*(*int64)(unsafe.Add(a, uint32(bY)+24)) = qR
	qS = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, uint32(bY)+16)) = qS
	qT = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(bY)+8)) = qT
	qU = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(bY))) = qU
	m.G0 = u + h3
d0:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	qV = *(*int64)(unsafe.Add(a, uint32(bh)))
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = qV
	qW = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = qW
	qX = *(*int64)(unsafe.Add(a, uint32(bh)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = qX
	qY = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = qY
	qZ = *(*int64)(unsafe.Add(a, uint32(bh)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+436)) = qZ
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = q0
	q1 = *(*int64)(unsafe.Add(a, uint32(bh)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+444)) = q1
	q2 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = q2
	oh = *(*int32)(unsafe.Add(a, uint32(b)+448))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = oh
	Fn398(m, b+344)
	a = m.M
	goto b
dX:
	oi = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[20])))
	if 0 < oj {
		goto d1
	}
	Fn224(m, aa)
	a = m.M
	goto a
dY:
	Fn189(m, b+496)
	a = m.M
	goto d0
d1:
	h4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < h4 {
		goto a
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = h5
	if h5 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto a
a5:
	a8 = ic + 16
	ig = ib
d2:
	ih = *(*int32)(unsafe.Add(a, uint32(a8+-12)))
	ii = *(*int32)(unsafe.Add(a, uint32(a8+-8)))
	on = Fn1966(m, c+344, ih, ii)
	a = m.M
	if on != 0 {
		goto am
	}
	oo = m.G1
	Fn2186(m, c+416, oo+39664, a8, ih, ii)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(c)+60))
	op = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if dN != op {
		goto an
	}
	b0 = c + 52
	oq = m.G0
	aK = oq - 16
	m.G0 = aK
	dO = 4
	ij = *(*int32)(unsafe.Add(a, uint32(b0)))
	or = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	ik = ij << 1
	if uint32(dO) < uint32(ik) {
		goto d3
	}
	dP = dO
d4:
	Fn259(m, aK+dO, ij, or, dP, 8, 72)
	a = m.M
	os = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if os != 1 {
		goto d5
	}
	ot = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	ou = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	Fn257(m, ot, ou)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	im = ig + -32
	if im == 0 {
		goto p
	}
	a8 = a8 + 32
	ig = im
	goto d2
an:
	ow = *(*int32)(unsafe.Add(a, uint32(c)+56))
	il = 72
	base.MemoryCopy(m, ow+dN*il, c+416, il)
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dN + 1
	goto am
d3:
	dP = ik
	goto d4
d5:
	ov = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	*(*int32)(unsafe.Add(a, uint32(b0))) = dP
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = ov
	m.G0 = aK + 16
	goto an
a0:
	iw = base.B2i32(h8 == 0)
	oD = m.G1
	Fn412(m, c+416, c+292, oD+492880)
	a = m.M
	ix = 1
	oE = *(*int32)(unsafe.Add(a, uint32(c)+416))
	if oE != ix {
		goto d6
	}
	jh = *(*int64)(unsafe.Add(a, uint32(c)+448))
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(c)+440))
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(c)+432))
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(c)+424))
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = jk
	iy = 1
	*(*int32)(unsafe.Add(a, uint32(q))) = iy
	*(*int64)(unsafe.Add(a, uint32(c)+420)) = jk
	ra = *(*int64)(unsafe.Add(a, uint32(c)+416))
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = ra
	*(*int64)(unsafe.Add(a, uint32(c)+428)) = jj
	rb = *(*int64)(unsafe.Add(a, uint32(c)+424))
	*(*int64)(unsafe.Add(a, uint32(q)+12)) = rb
	*(*int64)(unsafe.Add(a, uint32(c)+436)) = ji
	rc = *(*int64)(unsafe.Add(a, uint32(c)+432))
	*(*int64)(unsafe.Add(a, uint32(q)+20)) = rc
	*(*int64)(unsafe.Add(a, uint32(c)+444)) = jh
	rd = *(*int64)(unsafe.Add(a, uint32(c)+440))
	*(*int64)(unsafe.Add(a, uint32(q)+28)) = rd
	oF = *(*int32)(unsafe.Add(a, uint32(c)+448))
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = oF
	b2 = ix
	G = c
	dT = iw
	dU = iy
	a9 = aJ
	goto x
a3:
	it = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < it {
		goto o
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = iu
	if iu != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	goto o
d6:
	oG = *(*int32)(unsafe.Add(a, uint32(c)+420))
	Fn1989(m, c+344, oG, aJ)
	a = m.M
	oH = *(*int32)(unsafe.Add(a, uint32(c)+344))
	if oH == 1 {
		jl = *(*int64)(unsafe.Add(a, uint32(c)+376))
		*(*int64)(unsafe.Add(a, uint32(c)+200)) = jl
		jm = *(*int64)(unsafe.Add(a, uint32(c)+368))
		*(*int64)(unsafe.Add(a, uint32(c)+192)) = jm
		jn = *(*int64)(unsafe.Add(a, uint32(c)+360))
		*(*int64)(unsafe.Add(a, uint32(c)+184)) = jn
		jo = *(*int64)(unsafe.Add(a, uint32(c)+352))
		*(*int64)(unsafe.Add(a, uint32(c)+176)) = jo
		iz = 1
		*(*int32)(unsafe.Add(a, uint32(q))) = iz
		*(*int64)(unsafe.Add(a, uint32(c)+420)) = jo
		re = *(*int64)(unsafe.Add(a, uint32(c)+416))
		*(*int64)(unsafe.Add(a, uint32(q)+4)) = re
		*(*int64)(unsafe.Add(a, uint32(c)+428)) = jn
		rf = *(*int64)(unsafe.Add(a, uint32(c)+424))
		*(*int64)(unsafe.Add(a, uint32(q)+12)) = rf
		*(*int64)(unsafe.Add(a, uint32(c)+436)) = jm
		rg = *(*int64)(unsafe.Add(a, uint32(c)+432))
		*(*int64)(unsafe.Add(a, uint32(q)+20)) = rg
		*(*int64)(unsafe.Add(a, uint32(c)+444)) = jl
		rh = *(*int64)(unsafe.Add(a, uint32(c)+440))
		*(*int64)(unsafe.Add(a, uint32(q)+28)) = rh
		oI = *(*int32)(unsafe.Add(a, uint32(c)+448))
		*(*int32)(unsafe.Add(a, uint32(q)+36)) = oI
		b2 = iz
		G = c
		dT = iw
		dU = 0
		a9 = aJ
		goto x
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(c)+348))
	*(*int32)(unsafe.Add(a, uint32(q))) = -1
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = oJ
	Fn1266(m, c+52)
	a = m.M
	ac = c
	goto c
n:
	if b2 != 0 {
		ac = G
		goto c
	}
	H = G
	goto g
at:
	iR = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < iR {
		goto m
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = iS
	if iS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
	goto m
}
func Fn3069(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, b, i, y, z, A, g, h, j, B, c, k, d, l, n, C int32
	var D, o, E, p, F, e, q, r, G, s, t, f, u, H, I, v int32
	var J, w, K, L int32
	var N, O, P, Q, R, S, T, U int64
	x = m.G0
	b = x - 80
	m.G0 = b
	m.T0[l2].(func(*base.Module, int32))(m, b+8)
	a = m.M
	i = 1
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if y != i {
		goto e
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	w = i
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	m.G0 = b + 80
	return
g:
	K = m.G1
	L = m.G1
	Fn296(m, L+76155, 43, K+525212)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	R = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	if A == 3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b + 48
	g = l1 + 20
	h = b + 72
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32(j) < 2 {
		goto h
	}
	switch j + -2 {
	default:
	case 1:
		goto c
	}
	o = m.G1
	Fn217(m, o+204326, 113, o+525852)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if p == -1 {
		goto d
	}
	F = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[20])))
	if 0 < G {
		goto i
	}
	Fn224(m, e)
	a = m.M
a:
	if q == 0 {
		goto j
	}
	f = r
	u = q
k:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(H) < 2 {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(f+4)))
	m.Env.Free(m, I)
	a = m.M
l:
	v = u + -1
	if v != 0 {
		f = f + 8
		u = v
		goto k
	}
j:
	if p == 0 {
		goto d
	}
	m.Env.Free(m, r)
	a = m.M
d:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	if J != 3 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	w = 0
	goto f
c:
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	T = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = T
	U = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = U
	E = 3
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(E)
	goto c
h:
	B = 2
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(B)
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	if c == k {
		goto n
	}
	d = *(*int32)(unsafe.Add(a, uint32(h)+4))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if l != n {
		goto m
	}
	C = m.G1
	Fn247(m, C+525524)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	D = m.G1
	Fn247(m, D+525460)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn3213(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var iR, b, af, em, en, e, iS, iT, eo, iU, iV, ar, iW, iX, iY, ep int32
	var iZ, i0, as, i1, i2, eq, er, i3, at, cy, es, cz, et, i4, i5, i6 int32
	var eu, ev, i7, au, cA, i8, i9, f, ja, jb, ew, jc, jd, av, je, jf int32
	var jg, ex, jh, ji, aw, jj, jk, ey, ez, jl, ax, cB, eA, eB, eC, jm int32
	var eD, eE, jn, eF, eG, jo, jp, eH, eI, jq, ay, cC, jr, js, d, jt int32
	var ju, jv, eJ, az, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG, eK int32
	var jH, jI, jJ, eL, jK, eM, aA, jL, jM, jN, jO, jP, jQ, jR, jS, jT int32
	var jU, jV, cD, jW, jX, jY, eN, q, aB, eO, eP, jZ, j0, j1, h, j2 int32
	var eQ, j3, j4, aC, j5, j6, eR, cE, j7, aD, cF, eS, aE, j8, aF, aG int32
	var eT, j9, ka, eU, kb, kc, eV, eW, eX, kd, aH, ke, N, cG, eY, cH int32
	var eZ, kf, e0, cI, cJ, kg, kh, ki, kj, kk, cK, kl, km, e1, kn, cL int32
	var ko, aI, aJ, kp, O, e2, kq, e3, cM, kr, ks, kt, ku, e4, g, kv int32
	var e5, r, aK, e6, e7, kw, kx, ky, e8, kz, ak, kA, e9, fa, kB, aL int32
	var kC, kD, kE, kF, fb, aM, kG, aN, kH, kI, fc, p, cN, P, fd, aO int32
	var kJ, aP, fe, aQ, kK, kL, ff, kM, fg, kN, fh, fi, fj, kO, kP, cO int32
	var kQ, kR, kS, fk, aR, kT, cP, kU, kV, aS, kW, fl, kX, kY, kZ, k0 int32
	var k1, k2, k3, fm, k4, k5, aT, k6, k7, fn, cQ, k8, aU, cR, fo, aV int32
	var k9, fp, aW, aX, la, lb, fq, lc, ld, fr, fs, ft, le, aY, lf, Q int32
	var cS, fu, cT, fv, lg, fw, cU, cV, lh, li, lj, lk, ll, cW, lm, ln int32
	var fx, lo, cX, lp, aZ, a0, lq, R, fy, lr, fz, cY, ls, lt, lu, lv int32
	var c, lw, lx, fA, ly, lz, a1, lA, lB, lC, fB, lD, lE, a2, lF, lG int32
	var fC, fD, lH, a3, cZ, fE, fF, lI, lJ, n, lK, c0, a4, c1, S, c2 int32
	var fG, a5, fH, c3, a6, fI, c4, fJ, lL, lM, lN, lO, c5, fK, fL, fM int32
	var fN, al, fO, c6, fP, c7, fQ, lP, lQ, lR, lS, fR, fS, fT, fU, fV int32
	var fW, lT, lU, fX, fY, lV, a7, c8, lW, lX, lY, fZ, lZ, s, l3, a8 int32
	var l4, c9, l5, l6, a9, l7, f0, l8, l9, ma, f1, mb, t, mc, f2, ba int32
	var bb, f3, f4, bc, md, da, me, mf, bd, mg, f5, mh, mi, mj, f6, mk int32
	var u, ml, mm, mn, be, mo, mp, mq, f7, mr, v, ms, mt, mu, bf, mv int32
	var mw, mx, f8, my, w, mz, f9, mA, mB, mC, mD, ga, db, bg, gb, mE int32
	var gc, mF, mG, gd, mH, mI, ge, mJ, mK, bh, mL, mM, gf, dc, mN, bi int32
	var dd, gg, x, gh, bj, mO, bk, bl, gi, mP, mQ, gj, mR, mS, gk, gl int32
	var gm, mT, bm, mU, T, de, gn, df, gp, mV, gq, dg, dh, mW, mX, mY int32
	var mZ, m0, di, m1, m2, m3, gr, m4, dj, m5, bn, bo, m6, U, gs, m7 int32
	var gt, dk, m8, m9, na, nb, nc, gu, nd, y, ne, nf, ng, gv, z, nh int32
	var ni, nj, gw, nk, A, nl, nm, nn, bp, no, np, bq, nq, dl, gx, nr int32
	var ns, nt, nu, nv, nw, gy, gz, gA, nx, ag, B, ny, dm, gB, nz, nA int32
	var nB, gC, gD, gE, nC, br, dn, gF, C, gG, bs, nD, bt, bu, gH, nE int32
	var nF, gI, nG, gJ, nH, gK, gL, gM, nI, bv, nJ, V, do, gN, dp, gO int32
	var nK, gP, dq, dr, nL, nM, nN, nO, nP, ds, nQ, nR, nS, gQ, nT, dt int32
	var nU, bw, bx, nV, W, gR, nW, gS, du, nX, nY, nZ, n0, n1, dv, gT int32
	var n2, n3, n4, n5, n6, by, n7, n8, n9, gU, oa, D, ob, oc, od, bz int32
	var oe, of, og, oh, oi, oj, bA, ok, dw, gV, ol, om, on, bB, oo, dx int32
	var gW, op, oq, or, gX, dy, ah, gY, dz, dA, gZ, dB, dC, dD, dE, dF int32
	var j, bC, bD, bE, ai, bF, g0, k, bG, bH, g1, g2, bI, bJ, g3, g4 int32
	var bK, bL, g5, g6, bM, bN, g7, g8, bO, bP, g9, ha, bQ, bR, hb, hc int32
	var hd, os, ot, o, ou, dG, bS, dH, X, dI, he, bT, hf, dJ, bU, hg int32
	var dK, hh, ov, ow, ox, oy, dL, hi, hj, hk, hl, am, hm, dM, hn, dN int32
	var ho, oz, oA, oB, oC, hp, hq, hr, hs, ht, hu, oD, oE, oF, hv, hw int32
	var hx, oG, E, oH, dO, hy, oI, oJ, oK, oL, dP, hz, hA, hB, oM, bV int32
	var dQ, hC, F, bW, oN, hD, bX, bY, oO, oP, hE, oQ, hF, oR, hG, hH int32
	var hI, oS, bZ, oT, Y, dR, hJ, dS, hK, oU, hL, dT, dU, oV, oW, oX int32
	var oY, oZ, dV, o0, o1, hM, o2, dW, o3, b0, b1, o4, Z, hN, o5, hO int32
	var dX, o6, o7, o8, o9, pa, dY, hP, pb, pc, pd, b2, pe, pf, pg, hQ int32
	var ph, G, pi, pj, pk, b3, pl, pm, pn, po, hR, dZ, aj, hS, d0, d1 int32
	var hT, hU, hV, hW, hX, aa, i, an, ao, ap, aq, hY, l, b4, b5, hZ int32
	var h0, b6, b7, h1, h2, b8, b9, h3, h4, ca, cb, h5, h6, cc, cd, h7 int32
	var h8, ce, cf, h9, ia, ib, d2, pp, ic, cg, d3, id, pq, ie, pr, ps int32
	var ig, ih, d4, pt, ii, pu, H, d5, pv, ij, pw, px, ch, py, pz, ik int32
	var d6, pA, ci, d7, il, cj, pB, im, ck, cl, pC, pD, in, pE, pF, io int32
	var ip, iq, pG, cm, pH, ab, d8, ir, d9, is, pI, it, ea, eb, pJ, pK int32
	var pL, pM, pN, ec, pO, pP, iu, pQ, ed, pR, cn, co, pS, ac, iv, pT int32
	var iw, ee, pU, pV, pW, pX, pY, pZ, ix, I, p0, p1, p2, iy, p3, J int32
	var p4, p5, p6, cp, p7, p8, cq, p9, ef, iz, qa, qb, qc, iA, cr, iB int32
	var iC, qd, eg, qe, cs, ct, qf, ad, iD, qg, iE, eh, qh, qi, qj, qk int32
	var ql, ei, iF, qm, qn, iG, qo, K, qp, qq, qr, cu, qs, qt, qu, qv int32
	var iH, iI, qw, ej, qx, cv, cw, qy, ae, iJ, qz, iK, ek, qA, qB, qC int32
	var qD, qE, el, iL, qF, qG, iM, qH, L, qI, qJ, qK, cx, qL, qM, qN int32
	var qO int32
	var qP, qQ, qR, qS, qT, qU, qV, qW, qX, qY, qZ, q0, q1, q2, q3, q4 int64
	var q5, q6, q7, q8, q9, ra, rb, rc, rd, re, rf, rg, rh, ri, rj, rk int64
	var rl, rm, rn, ro, rp, rq, rr, rs, rt, ru, rv, rw, rx, ry, rz, rA int64
	var rB, rC, rD, rE, rF, rG, rH, rI, rJ, rK, rL, rM, rN, rO, rP, rQ int64
	var rR, rS, rT, rU, rV, rW, rX, rY, rZ, r0, r1, r2, r3, r4, r5, r6 int64
	var r7, r8, r9, sa, sb, sc, sd, se, sf, sg, sh, si, sj, sk, sl, sm int64
	var sn, so, sp, sq, sr, ss, st, su, sv, sw, sx, sy, sz, sA, sB, sC int64
	var sD, sE, sF, sG, sH, sI, sJ, iN, sK, sL, sM, sN, sO, sP, sQ, sR int64
	var sS, sT, sU, sV, sW, sX, sY, sZ, s0, s1, s2, s3, s4, s5, s6, s7 int64
	var s8, s9, ta, tb, tc, td, te, tf, tg, iO, th, ti, tj, tk, iP, tl int64
	var tm, tn, to, tp, tq, tr, ts, tt, tu, tv, tw, tx, ty, tz, tA, tB int64
	var tC, tD, tE, iQ, tF, tG, tH, tI, tJ, tK, tL, tM, tN, tO, tP, tQ int64
	var tR, tS, tT, tU, tV, tW int64
	iR = m.G0
	b = iR - 192
	m.G0 = b
	af = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1114111 < uint32(af) {
		goto ae
	}
	em = 2
af:
	switch em {
	default:
	case 1:
		goto ag
	case 2:
		goto ah
	case 3:
		goto ai
	case 4:
		goto aj
	case 5:
		goto ak
	case 6:
		goto al
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
b:
	m.G0 = b + 192
	return
z:
	qN = m.G1
	qO = m.G1
	Fn296(m, qO+76155, 43, qN+594020)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	qJ = m.G1
	qK = m.G0
	cx = qK - 16
	m.G0 = cx
	qL = m.G2
	*(*int64)(unsafe.Add(a, uint32(cx))) = base.I64_extend_i32_u(qL+68)<<32 | base.I64_extend_i32_u(cx+15)
	qM = m.G1
	Fn217(m, qM+3861, cx, qJ+571524)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	qG = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_u(qG+357)<<32 | base.I64_extend_i32_u(b+56)
	iM = m.G1
	qH = m.G0
	L = qH - 32
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = iM + 2345
	qI = 1
	*(*uint16)(unsafe.Add(a, uint32(L)+28)) = uint16(qI)
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = iM + 534700
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = L + 12
	Fn2771(m, L+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	tQ = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = tQ
	tR = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = tR
	tS = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = tS
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cA
	if cA != 9 {
		goto an
	}
	iH = b + 60
	tT = *(*int64)(unsafe.Add(a, uint32(iH)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = tT
	tU = *(*int64)(unsafe.Add(a, uint32(iH)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = tU
	iI = *(*int32)(unsafe.Add(a, uint32(en)))
	Fn3711(m, b+8, iI, iI)
	a = m.M
	qw = *(*int32)(unsafe.Add(a, uint32(e)))
	if qw != 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = -1
	ej = *(*int32)(unsafe.Add(a, uint32(e)+12))
	qx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ej != qx {
		goto A
	}
	cv = 4
	cw = e + cv
	qy = m.G0
	ae = qy - 16
	m.G0 = ae
	iJ = *(*int32)(unsafe.Add(a, uint32(cw)))
	qz = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	iK = iJ << 1
	if uint32(cv) < uint32(iK) {
		goto ap
	}
	ek = cv
aq:
	Fn3691(m, ae+cv, iJ, qz, ek, 4, 28)
	a = m.M
	qA = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if qA != 1 {
		goto ar
	}
	qB = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	qC = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	Fn257(m, qB, qC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	qu = m.G1
	qv = m.G1
	Fn296(m, qv+76155, 43, qu+594052)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	tJ = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = tJ
	tK = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = tK
	tL = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = tL
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cC
	if cC != 9 {
		goto at
	}
	iA = b + 60
	tM = *(*int64)(unsafe.Add(a, uint32(iA)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = tM
	tN = *(*int64)(unsafe.Add(a, uint32(iA)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = tN
	cr = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if uint32(af) < uint32(cr) {
		goto au
	}
	iB = cr
av:
	if uint32(cr) < uint32(af) {
		goto aw
	}
	iC = cr
ax:
	Fn3711(m, b+24, iB, iC)
	a = m.M
	qd = *(*int32)(unsafe.Add(a, uint32(f)))
	if qd != 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = -1
	eg = *(*int32)(unsafe.Add(a, uint32(f)+12))
	qe = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if eg != qe {
		goto C
	}
	cs = 4
	ct = f + cs
	qf = m.G0
	ad = qf - 16
	m.G0 = ad
	iD = *(*int32)(unsafe.Add(a, uint32(ct)))
	qg = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	iE = iD << 1
	if uint32(cs) < uint32(iE) {
		goto az
	}
	eh = cs
aA:
	Fn3691(m, ad+cs, iD, qg, eh, 4, 28)
	a = m.M
	qh = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if qh != 1 {
		goto aB
	}
	qi = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	qj = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	Fn257(m, qi, qj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	hY = aa << 3
	l = m.Env.Malloc(m, hY)
	a = m.M
	if l == 0 {
		goto aC
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	if uint32(b5) < uint32(b4) {
		goto aD
	}
	hZ = b5
aE:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = hZ
	if uint32(b4) < uint32(b5) {
		goto aF
	}
	h0 = b5
aG:
	*(*int32)(unsafe.Add(a, uint32(l))) = h0
	if ao != 0 {
		goto f
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(i+3))))
	if uint32(b7) < uint32(b6) {
		goto aH
	}
	h1 = b7
aI:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = h1
	if uint32(b6) < uint32(b7) {
		goto aJ
	}
	h2 = b7
aK:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = h2
	if ap != 0 {
		goto f
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(i+5))))
	if uint32(b9) < uint32(b8) {
		goto aL
	}
	h3 = b9
aM:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = h3
	if uint32(b8) < uint32(b9) {
		goto aN
	}
	h4 = b9
aO:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = h4
	if an != 0 {
		goto f
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(i)+6)))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(i+7))))
	if uint32(cb) < uint32(ca) {
		goto aP
	}
	h5 = cb
aQ:
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = h5
	if uint32(ca) < uint32(cb) {
		goto aR
	}
	h6 = cb
aS:
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = h6
	if aq != 0 {
		goto f
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(i+9))))
	if uint32(cd) < uint32(cc) {
		goto aT
	}
	h7 = cd
aU:
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = h7
	if uint32(cc) < uint32(cd) {
		goto aV
	}
	h8 = cd
aW:
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = h8
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(i)+10)))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(i+11))))
	if uint32(cf) < uint32(ce) {
		goto aX
	}
	h9 = cf
aY:
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = h9
	if uint32(ce) < uint32(cf) {
		goto aZ
	}
	ia = cf
a0:
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = ia
f:
	ib = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(ib)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	Fn3211(m, b+56)
	a = m.M
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	pp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if pp&1 == ib {
		d4 = d2
		goto D
	}
	if d2&1 != 0 {
		d4 = d2
		goto D
	}
	ic = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ic == 0 {
		goto a1
	}
	cg = 0
	d3 = 4
a2:
	id = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if uint32(id) <= uint32(cg) {
		goto a3
	}
	pq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ie = pq + d3
	pr = *(*int32)(unsafe.Add(a, uint32(ie+-4)))
	ps = *(*int32)(unsafe.Add(a, uint32(ie)))
	Fn3215(m, pr, ps, b+56)
	a = m.M
	ig = cg + 1
	if ic != ig {
		cg = ig
		d3 = d3 + 8
		goto a2
	}
a1:
	Fn3211(m, b+56)
	a = m.M
	ih = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(ih)
	d4 = ih
D:
	if jv&1 == 0 {
		ii = d4
		goto a4
	}
	Fn3710(m, b+56)
	a = m.M
	pt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	ii = pt
a4:
	pu = *(*int32)(unsafe.Add(a, uint32(d)))
	if pu != 0 {
		goto a5
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+64))
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	pv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	ij = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ij != 0 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
a7:
	qb = m.G1
	qc = m.G1
	Fn296(m, qc+76155, 43, qb+594100)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	hX = 0
	aa = hT
	i = hU
	an = hX
	ao = hV
	ap = hW
	aq = hX
	goto e
k:
	hT = 2
	hU = d1
	hV = 0
	hW = 1
	goto E
c:
	hS = 1
	d0 = 0
	aa = hS
	i = aj
	an = d0
	ao = hS
	ap = d0
	aq = d0
	goto e
F:
	dZ = 0
	aa = 4
	i = hR
	an = dZ
	ao = dZ
	ap = dZ
	aq = 1
	goto e
g:
	g0 = ai << 1
	k = m.Env.Malloc(m, g0)
	a = m.M
	if k == 0 {
		goto a8
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	if uint32(bH) < uint32(bG) {
		goto a9
	}
	g1 = bH
ba:
	*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(g1)
	if uint32(bG) < uint32(bH) {
		goto bb
	}
	g2 = bH
bc:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(g2)
	if bD != 0 {
		goto h
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(j+3))))
	if uint32(bJ) < uint32(bI) {
		goto bd
	}
	g3 = bJ
be:
	*(*uint8)(unsafe.Add(a, uint32(k)+3)) = uint8(g3)
	if uint32(bI) < uint32(bJ) {
		goto bf
	}
	g4 = bJ
bg:
	*(*uint8)(unsafe.Add(a, uint32(k)+2)) = uint8(g4)
	if bE != 0 {
		goto h
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(j+5))))
	if uint32(bL) < uint32(bK) {
		goto bh
	}
	g5 = bL
bi:
	*(*uint8)(unsafe.Add(a, uint32(k)+5)) = uint8(g5)
	if uint32(bK) < uint32(bL) {
		goto bj
	}
	g6 = bL
bk:
	*(*uint8)(unsafe.Add(a, uint32(k)+4)) = uint8(g6)
	if bC != 0 {
		goto h
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(j)+6)))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(j+7))))
	if uint32(bN) < uint32(bM) {
		goto bl
	}
	g7 = bN
bm:
	*(*uint8)(unsafe.Add(a, uint32(k)+7)) = uint8(g7)
	if uint32(bM) < uint32(bN) {
		goto bn
	}
	g8 = bN
bo:
	*(*uint8)(unsafe.Add(a, uint32(k)+6)) = uint8(g8)
	if bF != 0 {
		goto h
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(j+9))))
	if uint32(bP) < uint32(bO) {
		goto bp
	}
	g9 = bP
bq:
	*(*uint8)(unsafe.Add(a, uint32(k)+9)) = uint8(g9)
	if uint32(bO) < uint32(bP) {
		goto br
	}
	ha = bP
bs:
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(ha)
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+10)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(j+11))))
	if uint32(bR) < uint32(bQ) {
		goto bt
	}
	hb = bR
bu:
	*(*uint8)(unsafe.Add(a, uint32(k)+11)) = uint8(hb)
	if uint32(bQ) < uint32(bR) {
		goto bv
	}
	hc = bR
bw:
	*(*uint8)(unsafe.Add(a, uint32(k)+10)) = uint8(hc)
h:
	hd = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(hd)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai
	Fn3212(m, b+56)
	a = m.M
	os = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+29)))
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ot&1 == hd {
		goto G
	}
	o = b + 56
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(o)+12)))
	if ou != 0 {
		goto G
	}
	dG = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if dG == 0 {
		goto bx
	}
	bS = 0
	dH = 1
	X = dG
by:
	if uint32(X) <= uint32(bS) {
		goto bz
	}
	dI = *(*int32)(unsafe.Add(a, uint32(o)+4))
	he = dI + dH
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(he+-1))))
	hf = 97
	if uint32(hf) < uint32(bT) {
		goto bA
	}
	dJ = hf
bB:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(he))))
	hg = 122
	if uint32(bU) < uint32(hg) {
		goto bC
	}
	dK = hg
bD:
	if uint32(dJ) <= uint32(dK) {
		goto bE
	}
	hl = dI
	am = X
bF:
	hm = 65
	if uint32(hm) < uint32(bT) {
		goto bG
	}
	dM = hm
bH:
	hn = 90
	if uint32(bU) < uint32(hn) {
		goto bI
	}
	dN = hn
bJ:
	if uint32(dM) <= uint32(dN) {
		goto bK
	}
	ht = am
bL:
	hu = bS + 1
	if dG != hu {
		bS = hu
		dH = dH + 2
		X = ht
		goto by
	}
bx:
	Fn3212(m, o)
	a = m.M
	oD = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+12)) = uint8(oD)
G:
	if os&1 != 0 {
		goto bM
	}
bN:
	oF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+23)))
	if oF == 0 {
		goto i
	}
	hv = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if hv == 0 {
		goto i
	}
	hw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hx = -1
	oG = int32(*(*int8)(unsafe.Add(a, uint32(hw+hv<<1+hx))))
	if hx < oG {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if E != 0 {
		goto bO
	}
	tb = *(*int64)(unsafe.Add(a, uint32(l2)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = tb
	tc = *(*int64)(unsafe.Add(a, uint32(l2)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = tc
	td = *(*int64)(unsafe.Add(a, uint32(l2)+4))
	hy = 1
	iO = td
bP:
	th = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = th
	ti = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ti
	oI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if oI == 0 {
		goto bQ
	}
	m.Env.Free(m, hw)
	a = m.M
bQ:
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = iO
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = hy
	*(*int32)(unsafe.Add(a, uint32(l0))) = E
	tj = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = tj
	tk = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = tk
	oJ = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(oJ)
	goto b
l:
	j = dB
	bC = dC
	bD = dD
	bE = dE
	ai = dF
	bF = 0
	goto g
m:
	gZ = 0
	dB = dA
	dC = gZ
	dD = gZ
	dE = 1
	dF = 2
	goto l
d:
	gY = 1
	dz = 0
	j = ah
	bC = dz
	bD = gY
	bE = dz
	ai = gY
	bF = dz
	goto g
H:
	dy = 0
	j = gX
	bC = dy
	bD = dy
	bE = dy
	ai = 4
	bF = 1
	goto g
I:
	oq = m.G1
	or = m.G1
	Fn296(m, or+76155, 43, oq+594116)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	oo = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dx = oo + bB*28
	s9 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(dx)+4)) = s9
	*(*int32)(unsafe.Add(a, uint32(dx))) = 9
	ta = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(dx)+12)) = ta
	gW = 1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bB + gW
	op = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = op + gW
	if eO == 0 {
		goto a
	}
	m.Env.Free(m, aB)
	a = m.M
	goto a
J:
	om = m.G1
	on = m.G1
	Fn296(m, on+76155, 43, om+594148)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ok = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dw = ok + bA*28
	s7 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(dw)+4)) = s7
	*(*int32)(unsafe.Add(a, uint32(dw))) = 9
	s8 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(dw)+12)) = s8
	gV = 1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bA + gV
	ol = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ol + gV
	if e6 == 0 {
		goto a
	}
	m.Env.Free(m, aK)
	a = m.M
	goto a
K:
	oi = m.G1
	oj = m.G1
	Fn296(m, oj+76155, 43, oi+594164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	if nw == 0 {
		goto j
	}
	gy = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if gy == 0 {
		goto j
	}
	gz = *(*int32)(unsafe.Add(a, uint32(b)+148))
	gA = -1
	nx = int32(*(*int8)(unsafe.Add(a, uint32(gz+gy<<1+gA))))
	if gA < nx {
		goto j
	}
	ag = fF + 88
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if B != 0 {
		goto bR
	}
	sO = *(*int64)(unsafe.Add(a, uint32(ag)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = sO
	sP = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = sP
	sQ = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = sQ
	gB = 1
bS:
	sU = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = sU
	sV = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = sV
	sW = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = sW
	nz = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(nz)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gB
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	nA = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if nA == 0 {
		goto b
	}
	m.Env.Free(m, gz)
	a = m.M
	goto b
bT:
	sv = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = sv
	sw = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = sw
	sx = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = sx
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c8
	if c8 != 9 {
		goto bU
	}
	f9 = b + 60
	sy = *(*int64)(unsafe.Add(a, uint32(f9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = sy
	sz = *(*int64)(unsafe.Add(a, uint32(f9)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = sz
	mA = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(mA)+112)))
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if mC&1 == 0 {
		goto M
	}
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+156)))
	if mD != 0 {
		goto M
	}
	ga = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ga == 0 {
		goto bV
	}
	db = 4
	bg = 0
bW:
	gb = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if uint32(gb) <= uint32(bg) {
		goto bX
	}
	mE = *(*int32)(unsafe.Add(a, uint32(b)+148))
	gc = mE + db
	mF = *(*int32)(unsafe.Add(a, uint32(gc+-4)))
	mG = *(*int32)(unsafe.Add(a, uint32(gc)))
	Fn3215(m, mF, mG, b+144)
	a = m.M
	gd = bg + 1
	if ga != gd {
		db = db + 8
		bg = gd
		goto bW
	}
bV:
	Fn3211(m, b+144)
	a = m.M
	mH = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+156)) = uint8(mH)
M:
	if mB&1 == 0 {
		goto bY
	}
	Fn3710(m, b+144)
	a = m.M
bY:
	mI = *(*int32)(unsafe.Add(a, uint32(c)))
	if mI != 0 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	ge = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ge != 0 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
b1:
	nu = m.G1
	nv = m.G1
	Fn296(m, nv+76155, 43, nu+594212)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	Fn3709(m, b+144)
	a = m.M
	goto L
b3:
	mx = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_u(mx+357)<<32 | base.I64_extend_i32_u(b+56)
	f8 = m.G1
	my = m.G0
	w = my - 32
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = f8 + 2295
	mz = 1
	*(*uint16)(unsafe.Add(a, uint32(w)+28)) = uint16(mz)
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = f8 + 534684
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = w + 12
	Fn2771(m, w+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	mt = m.G1
	mu = m.G0
	bf = mu - 16
	m.G0 = bf
	mv = m.G2
	*(*int64)(unsafe.Add(a, uint32(bf))) = base.I64_extend_i32_u(mv+68)<<32 | base.I64_extend_i32_u(bf+15)
	mw = m.G1
	Fn217(m, mw+3861, bf, mt+571524)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	*(*int32)(unsafe.Add(a, uint32(g))) = -1
	st = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = st
	su = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = su
	bA = cQ
	goto o
b5:
	mq = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_u(mq+357)<<32 | base.I64_extend_i32_u(b+56)
	f7 = m.G1
	mr = m.G0
	v = mr - 32
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = f7 + 2345
	ms = 1
	*(*uint16)(unsafe.Add(a, uint32(v)+28)) = uint16(ms)
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = f7 + 534700
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = v + 12
	Fn2771(m, v+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b6:
	mm = m.G1
	mn = m.G0
	be = mn - 16
	m.G0 = be
	mo = m.G2
	*(*int64)(unsafe.Add(a, uint32(be))) = base.I64_extend_i32_u(mo+68)<<32 | base.I64_extend_i32_u(be+15)
	mp = m.G1
	Fn217(m, mp+3861, be, mm+571524)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	sr = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = sr
	ss = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ss
	bB = cE
	goto n
b7:
	mj = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_u(mj+357)<<32 | base.I64_extend_i32_u(b+56)
	f6 = m.G1
	mk = m.G0
	u = mk - 32
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = f6 + 2345
	ml = 1
	*(*uint16)(unsafe.Add(a, uint32(u)+28)) = uint16(ml)
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = f6 + 534700
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = u + 12
	Fn2771(m, u+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	f2 = 255
	ba = eB & f2
	bb = eD & f2
	if uint32(ba) < uint32(bb) {
		goto b9
	}
	f3 = bb
ca:
	if uint32(bb) < uint32(ba) {
		goto cb
	}
	f4 = bb
cc:
	Fn3708(m, b+144, f3, f4)
	a = m.M
	sm = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = sm
	sn = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = sn
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 10
	bc = b + 56
	md = *(*int32)(unsafe.Add(a, uint32(f)))
	if md != 0 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = -1
	da = *(*int32)(unsafe.Add(a, uint32(f)+12))
	me = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if da != me {
		goto ce
	}
	Fn3210(m, f+4)
	a = m.M
ce:
	mf = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bd = mf + da*28
	mg = *(*int32)(unsafe.Add(a, uint32(bc)+24))
	*(*int32)(unsafe.Add(a, uint32(bd)+24)) = mg
	so = *(*int64)(unsafe.Add(a, uint32(bc)+16))
	*(*int64)(unsafe.Add(a, uint32(bd)+16)) = so
	sp = *(*int64)(unsafe.Add(a, uint32(bc)+8))
	*(*int64)(unsafe.Add(a, uint32(bd)+8)) = sp
	sq = *(*int64)(unsafe.Add(a, uint32(bc)))
	*(*int64)(unsafe.Add(a, uint32(bd))) = sq
	f5 = 1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = da + f5
	mh = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = mh + f5
	goto a
cf:
	ma = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_u(ma+357)<<32 | base.I64_extend_i32_u(b+56)
	f1 = m.G1
	mb = m.G0
	t = mb - 32
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = f1 + 2295
	mc = 1
	*(*uint16)(unsafe.Add(a, uint32(t)+28)) = uint16(mc)
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = f1 + 534684
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = t + 12
	Fn2771(m, t+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	Fn3708(m, b+144, cz, cz)
	a = m.M
	sh = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = sh
	si = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = si
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 10
	a8 = b + 56
	l4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if l4 != 0 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = -1
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	l5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if c9 != l5 {
		goto ci
	}
	Fn3210(m, e+4)
	a = m.M
ci:
	l6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a9 = l6 + c9*28
	l7 = *(*int32)(unsafe.Add(a, uint32(a8)+24))
	*(*int32)(unsafe.Add(a, uint32(a9)+24)) = l7
	sj = *(*int64)(unsafe.Add(a, uint32(a8)+16))
	*(*int64)(unsafe.Add(a, uint32(a9)+16)) = sj
	sk = *(*int64)(unsafe.Add(a, uint32(a8)+8))
	*(*int64)(unsafe.Add(a, uint32(a9)+8)) = sk
	sl = *(*int64)(unsafe.Add(a, uint32(a8)))
	*(*int64)(unsafe.Add(a, uint32(a9))) = sl
	f0 = 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c9 + f0
	l8 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = l8 + f0
	goto a
cj:
	lY = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_u(lY+357)<<32 | base.I64_extend_i32_u(b+56)
	fZ = m.G1
	lZ = m.G0
	s = lZ - 32
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = fZ + 2295
	l3 = 1
	*(*uint16)(unsafe.Add(a, uint32(s)+28)) = uint16(l3)
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = fZ + 534684
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = s + 12
	Fn2771(m, s+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if lw == 0 {
		goto ck
	}
	lx = *(*int32)(unsafe.Add(a, uint32(c)))
	if lx != 0 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	fA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if fA != 0 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
cn:
	lW = m.G1
	lX = m.G1
	Fn296(m, lX+76155, 43, lW+594196)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	e4 = l2 + 4
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(g)+20)))
	if kv == 0 {
		goto co
	}
	Fn3702(m, b+56, l1, e4)
	a = m.M
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	r = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+64))
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if e7 == -1 {
		goto cp
	}
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+75)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(kw)
	kx = int32(*(*uint16)(unsafe.Add(a, uint32(b)+73)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+17)) = uint16(kx)
	rz = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = rz
	rA = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = rA
	ky = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ky
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(e5)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e6
	*(*int32)(unsafe.Add(a, uint32(l0))) = e7
	goto b
aj:
	Fn3701(m, b+56, l1, l2+4)
	a = m.M
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+64))
	eO = *(*int32)(unsafe.Add(a, uint32(b)+60))
	eP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if eP == -1 {
		goto cq
	}
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+75)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(jZ)
	j0 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+73)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+17)) = uint16(j0)
	rn = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = rn
	ro = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ro
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = j1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(eN)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eO
	*(*int32)(unsafe.Add(a, uint32(l0))) = eP
	goto b
ai:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if jt == 0 {
		goto cr
	}
	ju = m.G1
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+29)))
	eJ = 1
	az = 0
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+28)))
	switch jw {
	default:
		aa = 3
		i = ju + 225485
		an = eJ
		ao = az
		ap = az
		aq = az
		goto e
	case 1:
		goto cs
	case 2:
		goto ct
	case 3:
		goto cu
	case 4:
		goto cv
	case 5:
		goto cw
	case 6:
		goto cx
	case 7:
		goto cy
	case 8:
		goto cz
	case 9:
		goto cA
	case 10:
		goto cB
	case 11:
		goto cC
	case 12:
		goto cD
	case 13:
		goto cE
	}
ah:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(f)+20)))
	if ja == 0 {
		goto cF
	}
	jb = *(*int32)(unsafe.Add(a, uint32(f)))
	if jb != 0 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = -1
	ew = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ew != 0 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
cI:
	jr = m.G1
	js = m.G1
	Fn296(m, js+76155, 43, jr+594068)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	en = l2 + 4
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	if iS == 0 {
		goto cJ
	}
	iT = *(*int32)(unsafe.Add(a, uint32(e)))
	if iT != 0 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = -1
	eo = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if eo != 0 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
cM:
	i8 = m.G1
	i9 = m.G1
	Fn296(m, i9+76155, 43, i8+594036)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	em = af + -1114112
	goto af
cL:
	eu = -1
	ev = eo + eu
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ev
	i7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	au = i7 + ev*28
	cA = *(*int32)(unsafe.Add(a, uint32(au)))
	q1 = *(*int64)(unsafe.Add(a, uint32(au)+20))
	q2 = *(*int64)(unsafe.Add(a, uint32(au)+12))
	q3 = *(*int64)(unsafe.Add(a, uint32(au)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q3
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q2
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = q1
	if cA != eu {
		goto ao
	}
	goto cM
cJ:
	iY = *(*int32)(unsafe.Add(a, uint32(e)))
	if iY != 0 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = -1
	ep = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ep != 0 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto z
cK:
	iU = m.G1
	iV = m.G0
	ar = iV - 16
	m.G0 = ar
	iW = m.G2
	*(*int64)(unsafe.Add(a, uint32(ar))) = base.I64_extend_i32_u(iW+68)<<32 | base.I64_extend_i32_u(ar+15)
	iX = m.G1
	Fn217(m, iX+3861, ar, iU+571508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cO:
	eq = -1
	er = ep + eq
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = er
	i3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	at = i3 + er*28
	cy = *(*int32)(unsafe.Add(a, uint32(at)))
	qP = *(*int64)(unsafe.Add(a, uint32(at)+20))
	qQ = *(*int64)(unsafe.Add(a, uint32(at)+12))
	qR = *(*int64)(unsafe.Add(a, uint32(at)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = qR
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = qQ
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = qP
	if cy == eq {
		goto z
	}
	qS = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = qS
	qT = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = qT
	qU = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = qU
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cy
	if cy != 10 {
		goto cj
	}
	es = b + 60
	qV = *(*int64)(unsafe.Add(a, uint32(es)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = qV
	qW = *(*int64)(unsafe.Add(a, uint32(es)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = qW
	Fn3700(m, b+56, l1, en)
	a = m.M
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	et = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if et == -1 {
		goto cg
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = i4
	qX = *(*int64)(unsafe.Add(a, uint32(b)+85))
	*(*int64)(unsafe.Add(a, uint32(l0)+29)) = qX
	qY = *(*int64)(unsafe.Add(a, uint32(b)+77))
	*(*int64)(unsafe.Add(a, uint32(l0)+21)) = qY
	qZ = *(*int64)(unsafe.Add(a, uint32(b)+69))
	*(*int64)(unsafe.Add(a, uint32(l0)+13)) = qZ
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+61))
	*(*int64)(unsafe.Add(a, uint32(l0)+5)) = q0
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(cz)
	*(*int32)(unsafe.Add(a, uint32(l0))) = et
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if i5 == 0 {
		goto b
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	m.Env.Free(m, i6)
	a = m.M
	goto b
cN:
	iZ = m.G1
	i0 = m.G0
	as = i0 - 16
	m.G0 = as
	i1 = m.G2
	*(*int64)(unsafe.Add(a, uint32(as))) = base.I64_extend_i32_u(i1+68)<<32 | base.I64_extend_i32_u(as+15)
	i2 = m.G1
	Fn217(m, i2+3861, as, iZ+571508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	eH = -1
	eI = ew + eH
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = eI
	jq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ay = jq + eI*28
	cC = *(*int32)(unsafe.Add(a, uint32(ay)))
	rk = *(*int64)(unsafe.Add(a, uint32(ay)+20))
	rl = *(*int64)(unsafe.Add(a, uint32(ay)+12))
	rm = *(*int64)(unsafe.Add(a, uint32(ay)+4))
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = rm
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = rl
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = rk
	if cC != eH {
		goto as
	}
	goto cI
cF:
	jg = *(*int32)(unsafe.Add(a, uint32(f)))
	if jg != 0 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = -1
	ex = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ex != 0 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	goto B
cG:
	jc = m.G1
	jd = m.G0
	av = jd - 16
	m.G0 = av
	je = m.G2
	*(*int64)(unsafe.Add(a, uint32(av))) = base.I64_extend_i32_u(je+68)<<32 | base.I64_extend_i32_u(av+15)
	jf = m.G1
	Fn217(m, jf+3861, av, jc+571508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cQ:
	ey = -1
	ez = ex + ey
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ez
	jl = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ax = jl + ez*28
	cB = *(*int32)(unsafe.Add(a, uint32(ax)))
	q4 = *(*int64)(unsafe.Add(a, uint32(ax)+20))
	q5 = *(*int64)(unsafe.Add(a, uint32(ax)+12))
	q6 = *(*int64)(unsafe.Add(a, uint32(ax)+4))
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q6
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q5
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = q4
	if cB == ey {
		goto B
	}
	q7 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = q7
	q8 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = q8
	q9 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = q9
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cB
	if cB != 10 {
		goto cf
	}
	eA = b + 60
	ra = *(*int64)(unsafe.Add(a, uint32(eA)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ra
	rb = *(*int64)(unsafe.Add(a, uint32(eA)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = rb
	Fn3700(m, b+56, l1, l2)
	a = m.M
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if eC == -1 {
		goto cR
	}
	jm = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = jm
	rc = *(*int64)(unsafe.Add(a, uint32(b)+85))
	*(*int64)(unsafe.Add(a, uint32(l0)+29)) = rc
	rd = *(*int64)(unsafe.Add(a, uint32(b)+77))
	*(*int64)(unsafe.Add(a, uint32(l0)+21)) = rd
	re = *(*int64)(unsafe.Add(a, uint32(b)+69))
	*(*int64)(unsafe.Add(a, uint32(l0)+13)) = re
	rf = *(*int64)(unsafe.Add(a, uint32(b)+61))
	*(*int64)(unsafe.Add(a, uint32(l0)+5)) = rf
	eF = eB
	eG = eC
cS:
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(eF)
	*(*int32)(unsafe.Add(a, uint32(l0))) = eG
	jo = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if jo == 0 {
		goto b
	}
	jp = *(*int32)(unsafe.Add(a, uint32(b)+148))
	m.Env.Free(m, jp)
	a = m.M
	goto b
cP:
	jh = m.G1
	ji = m.G0
	aw = ji - 16
	m.G0 = aw
	jj = m.G2
	*(*int64)(unsafe.Add(a, uint32(aw))) = base.I64_extend_i32_u(jj+68)<<32 | base.I64_extend_i32_u(aw+15)
	jk = m.G1
	Fn217(m, jk+3861, aw, jh+571508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cR:
	Fn3700(m, b+56, l1, l2+32)
	a = m.M
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if eE == -1 {
		goto b8
	}
	jn = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = jn
	rg = *(*int64)(unsafe.Add(a, uint32(b)+85))
	*(*int64)(unsafe.Add(a, uint32(l0)+29)) = rg
	rh = *(*int64)(unsafe.Add(a, uint32(b)+77))
	*(*int64)(unsafe.Add(a, uint32(l0)+21)) = rh
	ri = *(*int64)(unsafe.Add(a, uint32(b)+69))
	*(*int64)(unsafe.Add(a, uint32(l0)+13)) = ri
	rj = *(*int64)(unsafe.Add(a, uint32(b)+61))
	*(*int64)(unsafe.Add(a, uint32(l0)+5)) = rj
	eF = eD
	eG = eE
	goto cS
cr:
	jK = m.G1
	eM = 3
	aA = 0
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+28)))
	switch jL {
	default:
		j = jK + 225485
		bC = 1
		bD = aA
		bE = aA
		ai = eM
		bF = aA
		goto g
	case 1:
		goto cT
	case 2:
		goto cU
	case 3:
		goto cV
	case 4:
		goto cW
	case 5:
		goto cX
	case 6:
		goto cY
	case 7:
		goto cZ
	case 8:
		goto c0
	case 9:
		goto c1
	case 10:
		goto c2
	case 11:
		goto c3
	case 12:
		goto c4
	case 13:
		goto c5
	}
cE:
	jJ = m.G1
	eL = 0
	aa = 3
	i = jJ + 225543
	an = eJ
	ao = az
	ap = eL
	aq = eL
	goto e
cD:
	jI = m.G1
	hR = jI + 225535
	goto F
cC:
	jH = m.G1
	aj = jH + 225533
	goto c
cB:
	jG = m.G1
	eK = 0
	hT = 6
	hU = jG + 225521
	hV = eK
	hW = eK
	goto E
cA:
	jF = m.G1
	hR = jF + 225513
	goto F
cz:
	jE = m.G1
	aj = jE + 225511
	goto c
cy:
	jD = m.G1
	aj = jD + 225509
	goto c
cx:
	jC = m.G1
	aj = jC + 225507
	goto c
cw:
	jB = m.G1
	aj = jB + 225505
	goto c
cv:
	jA = m.G1
	d1 = jA + 225501
	goto k
cu:
	jz = m.G1
	d1 = jz + 225497
	goto k
ct:
	jy = m.G1
	aj = jy + 225495
	goto c
cs:
	jx = m.G1
	d1 = jx + 225491
	goto k
c5:
	jY = m.G1
	dB = jY + 225543
	dC = 1
	dD = aA
	dE = 0
	dF = eM
	goto l
c4:
	jX = m.G1
	gX = jX + 225535
	goto H
c3:
	jW = m.G1
	ah = jW + 225533
	goto d
c2:
	jV = m.G1
	cD = 0
	dB = jV + 225521
	dC = cD
	dD = cD
	dE = cD
	dF = 6
	goto l
c1:
	jU = m.G1
	gX = jU + 225513
	goto H
c0:
	jT = m.G1
	ah = jT + 225511
	goto d
cZ:
	jS = m.G1
	ah = jS + 225509
	goto d
cY:
	jR = m.G1
	ah = jR + 225507
	goto d
cX:
	jQ = m.G1
	ah = jQ + 225505
	goto d
cW:
	jP = m.G1
	dA = jP + 225501
	goto m
cV:
	jO = m.G1
	dA = jO + 225497
	goto m
cU:
	jN = m.G1
	ah = jN + 225495
	goto d
cT:
	jM = m.G1
	dA = jM + 225491
	goto m
cq:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	j2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if j2 != 0 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	eQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if eQ == 0 {
		*(*int32)(unsafe.Add(a, uint32(h))) = 0
		goto I
	}
	eR = -1
	cE = eQ + eR
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cE
	j7 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aD = j7 + cE*28
	cF = *(*int32)(unsafe.Add(a, uint32(aD)))
	rp = *(*int64)(unsafe.Add(a, uint32(aD)+20))
	rq = *(*int64)(unsafe.Add(a, uint32(aD)+12))
	rr = *(*int64)(unsafe.Add(a, uint32(aD)+4))
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = rr
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = rq
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = rp
	if cF == eR {
		goto I
	}
	rs = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = rs
	rt = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = rt
	ru = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = ru
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cF
	if cF != 9 {
		goto b7
	}
	eS = b + 60
	rv = *(*int64)(unsafe.Add(a, uint32(eS)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = rv
	rw = *(*int64)(unsafe.Add(a, uint32(eS)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = rw
	if q == 0 {
		goto O
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aE != q {
		goto p
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aF = j8
	aG = aB
	eT = q
c7:
	j9 = *(*int32)(unsafe.Add(a, uint32(aF)))
	ka = *(*int32)(unsafe.Add(a, uint32(aG)))
	if j9 != ka {
		goto p
	}
	eU = 4
	kb = *(*int32)(unsafe.Add(a, uint32(aF+eU)))
	kc = *(*int32)(unsafe.Add(a, uint32(aG+eU)))
	if kb != kc {
		goto p
	}
	eV = 8
	eW = eT + -1
	if eW == 0 {
		goto O
	}
	aF = aF + eV
	aG = aG + eV
	eT = eW
	goto c7
c6:
	j3 = m.G1
	j4 = m.G0
	aC = j4 - 16
	m.G0 = aC
	j5 = m.G2
	*(*int64)(unsafe.Add(a, uint32(aC))) = base.I64_extend_i32_u(j5+68)<<32 | base.I64_extend_i32_u(aC+15)
	j6 = m.G1
	Fn217(m, j6+3861, aC, j3+571508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	eX = q << 3
	kd = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if uint32(q) <= uint32(kd-aE) {
		cK = aE
		goto P
	}
	aH = b + 96
	ke = m.G0
	N = ke - 16
	m.G0 = N
	cG = q + aE
	if uint32(q) <= uint32(cG) {
		goto c8
	}
	eY = 0
	Fn257(m, eY, eY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	if eX == 0 {
		goto c9
	}
	kl = *(*int32)(unsafe.Add(a, uint32(b)+100))
	base.MemoryCopy(m, kl+cK<<3, aB, eX)
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cK + q
	Fn3211(m, b+96)
	a = m.M
	km = int32(*(*uint8)(unsafe.Add(a, uint32(b)+108)))
	if km != 0 {
		goto da
	}
	e1 = 0
db:
	*(*uint8)(unsafe.Add(a, uint32(b)+108)) = uint8(e1)
	kn = *(*int32)(unsafe.Add(a, uint32(h)))
	rx = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = rx
	ry = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ry
	if kn != 0 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	cL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ko = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if cL != ko {
		bB = cL
		goto n
	}
	aI = 4
	aJ = h + aI
	kp = m.G0
	O = kp - 16
	m.G0 = O
	e2 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	kq = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	e3 = e2 << 1
	if uint32(aI) < uint32(e3) {
		goto dc
	}
	cM = aI
dd:
	Fn3691(m, O+aI, e2, kq, cM, 4, 28)
	a = m.M
	kr = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if kr != 1 {
		goto de
	}
	ks = *(*int32)(unsafe.Add(a, uint32(O)+8))
	kt = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Fn257(m, ks, kt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
df:
	kk = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cK = kk
	goto P
c8:
	cH = 4
	eZ = *(*int32)(unsafe.Add(a, uint32(aH)))
	kf = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	e0 = eZ << 1
	if uint32(cG) < uint32(e0) {
		goto dg
	}
	cI = cG
dh:
	if uint32(cI) < uint32(cH) {
		goto di
	}
	cJ = cI
dj:
	Fn3691(m, N+cH, eZ, kf, cJ, 4, 8)
	a = m.M
	kg = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if kg != 1 {
		goto dk
	}
	kh = *(*int32)(unsafe.Add(a, uint32(N)+8))
	ki = *(*int32)(unsafe.Add(a, uint32(N)+12))
	Fn257(m, kh, ki)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dg:
	cI = e0
	goto dh
di:
	cJ = cH
	goto dj
dk:
	kj = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(aH))) = cJ
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = kj
	m.G0 = N + 16
	goto df
da:
	e1 = eN
	goto db
dl:
	bB = cL
	goto n
dc:
	cM = e3
	goto dd
de:
	ku = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cM
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = ku
	m.G0 = O + 16
	goto dl
cp:
	k3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if k3 != 0 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = -1
	fm = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if fm != 0 {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	goto J
co:
	Fn3703(m, b+56, l1, e4)
	a = m.M
	rB = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = rB
	rC = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = rC
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if e8 != -1 {
		kz = *(*int32)(unsafe.Add(a, uint32(b)+92))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = kz
		rD = *(*int64)(unsafe.Add(a, uint32(b)+84))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = rD
		rE = *(*int64)(unsafe.Add(a, uint32(b)+76))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = rE
		rF = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = rF
		rG = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = rG
		*(*int32)(unsafe.Add(a, uint32(l0))) = e8
		goto b
	}
	rH = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = rH
	rI = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = rI
	ak = b + 56
	kA = *(*int32)(unsafe.Add(a, uint32(g)))
	if kA != 0 {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = -1
	e9 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if e9 != 0 {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = -1
dq:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	kE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if kE == -1 {
		goto dr
	}
	kF = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = kF
	rM = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = rM
	rN = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = rN
	rO = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = rO
	fb = b + 128
	aM = b + 96
	kG = m.G0
	aN = kG - 16
	m.G0 = aN
	kH = *(*int32)(unsafe.Add(a, uint32(aM)))
	if kH == 10 {
		goto ds
	}
	kI = m.G2
	*(*int64)(unsafe.Add(a, uint32(aN)+8)) = base.I64_extend_i32_u(kI+357)<<32 | base.I64_extend_i32_u(aM)
	fc = m.G1
	Fn217(m, fc+2295, aN+8, fc+534684)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
do:
	kD = m.G1
	Fn765(m, kD+571508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dp:
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = fa
	kB = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aL = kB + fa*28
	rJ = *(*int64)(unsafe.Add(a, uint32(aL)))
	*(*int64)(unsafe.Add(a, uint32(ak))) = rJ
	rK = *(*int64)(unsafe.Add(a, uint32(aL)+8))
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = rK
	rL = *(*int64)(unsafe.Add(a, uint32(aL)+16))
	*(*int64)(unsafe.Add(a, uint32(ak)+16)) = rL
	kC = *(*int32)(unsafe.Add(a, uint32(aL)+24))
	*(*int32)(unsafe.Add(a, uint32(ak)+24)) = kC
	goto dq
dr:
	k1 = m.G1
	k2 = m.G1
	Fn296(m, k2+76155, 43, k1+594132)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dt:
	p = b + 128
	cN = b + 144
	P = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	if P == 0 {
		goto q
	}
	fd = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if aO != P {
		goto r
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aP = kJ
	fe = P
	aQ = fd
du:
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if kK != kL {
		goto r
	}
	ff = 1
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(aP+ff))))
	fg = 255
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+ff))))
	if kM&fg != kN&fg {
		goto r
	}
	fh = 2
	fi = fe + -1
	if fi == 0 {
		goto q
	}
	aP = aP + fh
	fe = fi
	aQ = aQ + fh
	goto du
ds:
	rP = *(*int64)(unsafe.Add(a, uint32(aM)+12))
	*(*int64)(unsafe.Add(a, uint32(fb)+8)) = rP
	rQ = *(*int64)(unsafe.Add(a, uint32(aM)+4))
	*(*int64)(unsafe.Add(a, uint32(fb))) = rQ
	m.G0 = aN + 16
	goto dt
dv:
	rR = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = rR
	rS = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = rS
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 10
	aR = b + 56
	kT = *(*int32)(unsafe.Add(a, uint32(g)))
	if kT != 0 {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = -1
	cP = *(*int32)(unsafe.Add(a, uint32(g)+12))
	kU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if cP != kU {
		goto dx
	}
	Fn3210(m, g+4)
	a = m.M
dx:
	kV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aS = kV + cP*28
	kW = *(*int32)(unsafe.Add(a, uint32(aR)+24))
	*(*int32)(unsafe.Add(a, uint32(aS)+24)) = kW
	rT = *(*int64)(unsafe.Add(a, uint32(aR)+16))
	*(*int64)(unsafe.Add(a, uint32(aS)+16)) = rT
	rU = *(*int64)(unsafe.Add(a, uint32(aR)+8))
	*(*int64)(unsafe.Add(a, uint32(aS)+8)) = rU
	rV = *(*int64)(unsafe.Add(a, uint32(aR)))
	*(*int64)(unsafe.Add(a, uint32(aS))) = rV
	fl = 1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = cP + fl
	kX = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = kX + fl
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if kZ == 0 {
		goto a
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	m.Env.Free(m, k0)
	a = m.M
	goto a
q:
	goto dv
r:
	fj = P << 1
	kO = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(P) <= uint32(kO-aO) {
		cO = aO
		goto dy
	}
	Fn3128(m, p, aO, P, 1, 2)
	a = m.M
	kP = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cO = kP
dy:
	if fj == 0 {
		goto dz
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	base.MemoryCopy(m, kQ+cO<<1, fd, fj)
dz:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = cO + P
	Fn3212(m, p)
	a = m.M
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+12)))
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(p)+12)))
	if kS != 0 {
		goto dA
	}
	fk = 0
dB:
	*(*uint8)(unsafe.Add(a, uint32(p)+12)) = uint8(fk)
	goto q
dA:
	fk = kR
	goto dB
dw:
	kY = m.G1
	Fn765(m, kY+571524)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dn:
	fn = -1
	cQ = fm + fn
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = cQ
	k8 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aU = k8 + cQ*28
	cR = *(*int32)(unsafe.Add(a, uint32(aU)))
	rW = *(*int64)(unsafe.Add(a, uint32(aU)+20))
	rX = *(*int64)(unsafe.Add(a, uint32(aU)+12))
	rY = *(*int64)(unsafe.Add(a, uint32(aU)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = rY
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = rX
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = rW
	if cR == fn {
		goto J
	}
	rZ = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = rZ
	r0 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = r0
	r1 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = r1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cR
	if cR != 9 {
		goto b5
	}
	fo = b + 60
	r2 = *(*int64)(unsafe.Add(a, uint32(fo)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r2
	r3 = *(*int64)(unsafe.Add(a, uint32(fo)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r3
	if r == 0 {
		goto N
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aV != r {
		goto s
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	fp = r
	aW = k9
	aX = aK
dC:
	la = *(*int32)(unsafe.Add(a, uint32(aW)))
	lb = *(*int32)(unsafe.Add(a, uint32(aX)))
	if la != lb {
		goto s
	}
	fq = 4
	lc = *(*int32)(unsafe.Add(a, uint32(aW+fq)))
	ld = *(*int32)(unsafe.Add(a, uint32(aX+fq)))
	if lc != ld {
		goto s
	}
	fr = 8
	fs = fp + -1
	if fs == 0 {
		goto N
	}
	fp = fs
	aW = aW + fr
	aX = aX + fr
	goto dC
dm:
	k4 = m.G1
	k5 = m.G0
	aT = k5 - 16
	m.G0 = aT
	k6 = m.G2
	*(*int64)(unsafe.Add(a, uint32(aT))) = base.I64_extend_i32_u(k6+68)<<32 | base.I64_extend_i32_u(aT+15)
	k7 = m.G1
	Fn217(m, k7+3861, aT, k4+571508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ft = r << 3
	le = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if uint32(r) <= uint32(le-aV) {
		cW = aV
		goto Q
	}
	aY = b + 96
	lf = m.G0
	Q = lf - 16
	m.G0 = Q
	cS = r + aV
	if uint32(r) <= uint32(cS) {
		goto dD
	}
	fu = 0
	Fn257(m, fu, fu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	if ft == 0 {
		goto dE
	}
	lm = *(*int32)(unsafe.Add(a, uint32(b)+100))
	base.MemoryCopy(m, lm+cW<<3, aK, ft)
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cW + r
	Fn3211(m, b+96)
	a = m.M
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(b)+108)))
	if ln != 0 {
		goto dF
	}
	fx = 0
dG:
	*(*uint8)(unsafe.Add(a, uint32(b)+108)) = uint8(fx)
	lo = *(*int32)(unsafe.Add(a, uint32(g)))
	r4 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r4
	r5 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r5
	if lo != 0 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = -1
	cX = *(*int32)(unsafe.Add(a, uint32(g)+12))
	lp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if cX != lp {
		bA = cX
		goto o
	}
	aZ = 4
	a0 = g + aZ
	lq = m.G0
	R = lq - 16
	m.G0 = R
	fy = *(*int32)(unsafe.Add(a, uint32(a0)))
	lr = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	fz = fy << 1
	if uint32(aZ) < uint32(fz) {
		goto dH
	}
	cY = aZ
dI:
	Fn3691(m, R+aZ, fy, lr, cY, 4, 28)
	a = m.M
	ls = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if ls != 1 {
		goto dJ
	}
	lt = *(*int32)(unsafe.Add(a, uint32(R)+8))
	lu = *(*int32)(unsafe.Add(a, uint32(R)+12))
	Fn257(m, lt, lu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dK:
	ll = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cW = ll
	goto Q
dD:
	cT = 4
	fv = *(*int32)(unsafe.Add(a, uint32(aY)))
	lg = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	fw = fv << 1
	if uint32(cS) < uint32(fw) {
		goto dL
	}
	cU = cS
dM:
	if uint32(cU) < uint32(cT) {
		goto dN
	}
	cV = cU
dO:
	Fn3691(m, Q+cT, fv, lg, cV, 4, 8)
	a = m.M
	lh = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if lh != 1 {
		goto dP
	}
	li = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	lj = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	Fn257(m, li, lj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dL:
	cU = fw
	goto dM
dN:
	cV = cT
	goto dO
dP:
	lk = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(aY))) = cV
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = lk
	m.G0 = Q + 16
	goto dK
dF:
	fx = e5
	goto dG
dQ:
	bA = cX
	goto o
dH:
	cY = fz
	goto dI
dJ:
	lv = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(a0))) = cY
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = lv
	m.G0 = R + 16
	goto dQ
cm:
	fX = -1
	fY = fA + fX
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = fY
	lV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a7 = lV + fY*28
	c8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	se = *(*int64)(unsafe.Add(a, uint32(a7)+20))
	sf = *(*int64)(unsafe.Add(a, uint32(a7)+12))
	sg = *(*int64)(unsafe.Add(a, uint32(a7)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = sg
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = sf
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = se
	if c8 != fX {
		goto bT
	}
	goto cn
ck:
	lC = *(*int32)(unsafe.Add(a, uint32(c)))
	if lC != 0 {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	fB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if fB != 0 {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto K
cl:
	ly = m.G1
	lz = m.G0
	a1 = lz - 16
	m.G0 = a1
	lA = m.G2
	*(*int64)(unsafe.Add(a, uint32(a1))) = base.I64_extend_i32_u(lA+68)<<32 | base.I64_extend_i32_u(a1+15)
	lB = m.G1
	Fn217(m, lB+3861, a1, ly+571508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dS:
	fC = -1
	fD = fB + fC
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = fD
	lH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a3 = lH + fD*28
	cZ = *(*int32)(unsafe.Add(a, uint32(a3)))
	r6 = *(*int64)(unsafe.Add(a, uint32(a3)+20))
	r7 = *(*int64)(unsafe.Add(a, uint32(a3)+12))
	r8 = *(*int64)(unsafe.Add(a, uint32(a3)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r8
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r7
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r6
	if cZ == fC {
		goto K
	}
	r9 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = r9
	sa = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = sa
	sb = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = sb
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cZ
	if cZ != 10 {
		goto b3
	}
	fE = b + 60
	sc = *(*int64)(unsafe.Add(a, uint32(fE)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = sc
	sd = *(*int64)(unsafe.Add(a, uint32(fE)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = sd
	fF = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(fF)+112)))
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if lJ&1 == 0 {
		goto R
	}
	n = b + 144
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(n)+12)))
	if lK != 0 {
		goto R
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if c0 == 0 {
		goto dT
	}
	a4 = 0
	c1 = 1
	S = c0
dU:
	if uint32(S) <= uint32(a4) {
		goto dV
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fG = c2 + c1
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(fG+-1))))
	fH = 97
	if uint32(fH) < uint32(a5) {
		goto dW
	}
	c3 = fH
dX:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(fG))))
	fI = 122
	if uint32(a6) < uint32(fI) {
		goto dY
	}
	c4 = fI
dZ:
	if uint32(c3) <= uint32(c4) {
		goto d0
	}
	fN = c2
	al = S
d1:
	fO = 65
	if uint32(fO) < uint32(a5) {
		goto d2
	}
	c6 = fO
d3:
	fP = 90
	if uint32(a6) < uint32(fP) {
		goto d4
	}
	c7 = fP
d5:
	if uint32(c6) <= uint32(c7) {
		goto d6
	}
	fV = al
d7:
	fW = a4 + 1
	if c0 != fW {
		a4 = fW
		c1 = c1 + 2
		S = fV
		goto dU
	}
dT:
	Fn3212(m, n)
	a = m.M
	lT = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+12)) = uint8(lT)
R:
	if lI&1 != 0 {
		goto b2
	}
	goto L
dR:
	lD = m.G1
	lE = m.G0
	a2 = lE - 16
	m.G0 = a2
	lF = m.G2
	*(*int64)(unsafe.Add(a, uint32(a2))) = base.I64_extend_i32_u(lF+68)<<32 | base.I64_extend_i32_u(a2+15)
	lG = m.G1
	Fn217(m, lG+3861, a2, lD+571508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dV:
	lU = m.G1
	Fn234(m, a4, S, lU+534524)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d0:
	fJ = -32
	lL = c4 + fJ
	lM = c3 + fJ
	lN = *(*int32)(unsafe.Add(a, uint32(n)))
	if S != lN {
		c5 = c2
		goto d8
	}
	Fn3550(m, n)
	a = m.M
	lO = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c5 = lO
d8:
	fK = 1
	fL = S + fK
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = fL
	fM = c5 + S<<(uint(fK)%32)
	*(*uint8)(unsafe.Add(a, uint32(fM)+1)) = uint8(lL)
	*(*uint8)(unsafe.Add(a, uint32(fM))) = uint8(lM)
	fN = c5
	al = fL
	goto d1
dW:
	c3 = a5
	goto dX
dY:
	c4 = a6
	goto dZ
d6:
	fQ = 32
	lP = c7 + fQ
	lQ = c6 + fQ
	lR = *(*int32)(unsafe.Add(a, uint32(n)))
	if al != lR {
		fR = fN
		goto d9
	}
	Fn3550(m, n)
	a = m.M
	lS = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fR = lS
d9:
	fS = 1
	fT = al + fS
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = fT
	fU = fR + al<<(uint(fS)%32)
	*(*uint8)(unsafe.Add(a, uint32(fU)+1)) = uint8(lP)
	*(*uint8)(unsafe.Add(a, uint32(fU))) = uint8(lQ)
	fV = fT
	goto d7
d2:
	c6 = a5
	goto d3
d4:
	c7 = a6
	goto d5
ch:
	l9 = m.G1
	Fn765(m, l9+571524)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	f3 = ba
	goto ca
cb:
	f4 = ba
	goto cc
cd:
	mi = m.G1
	Fn765(m, mi+571524)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	nq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dl = nq + bq*28
	sM = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(dl)+4)) = sM
	*(*int32)(unsafe.Add(a, uint32(dl))) = 9
	sN = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(dl)+12)) = sN
	gx = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bq + gx
	nr = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = nr + gx
	ns = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ns == 0 {
		goto a
	}
	nt = *(*int32)(unsafe.Add(a, uint32(b)+148))
	m.Env.Free(m, nt)
	a = m.M
	goto a
ea:
	nm = m.G1
	nn = m.G0
	bp = nn - 16
	m.G0 = bp
	no = m.G2
	*(*int64)(unsafe.Add(a, uint32(bp))) = base.I64_extend_i32_u(no+68)<<32 | base.I64_extend_i32_u(bp+15)
	np = m.G1
	Fn217(m, np+3861, bp, nm+571524)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	sK = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = sK
	sL = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = sL
	bq = dc
	goto t
eb:
	nj = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_u(nj+357)<<32 | base.I64_extend_i32_u(b+56)
	gw = m.G1
	nk = m.G0
	A = nk - 32
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = gw + 2345
	nl = 1
	*(*uint16)(unsafe.Add(a, uint32(A)+28)) = uint16(nl)
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = gw + 534700
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = A + 12
	Fn2771(m, A+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	nf = m.G1
	ng = m.G0
	gv = 32
	z = ng - gv
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = gb
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bg
	nh = m.G2
	iN = base.I64_extend_i32_u(nh+gv) << 32
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = iN | base.I64_extend_i32_u(z+8)
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = iN | base.I64_extend_i32_u(z+12)
	ni = m.G1
	Fn217(m, ni+1375, z+16, nf+534524)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	nc = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_u(nc+357)<<32 | base.I64_extend_i32_u(b+56)
	gu = m.G1
	nd = m.G0
	y = nd - 32
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = gu + 2345
	ne = 1
	*(*uint16)(unsafe.Add(a, uint32(y)+28)) = uint16(ne)
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = gu + 534700
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = y + 12
	Fn2771(m, y+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	gf = -1
	dc = ge + gf
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dc
	mN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bi = mN + dc*28
	dd = *(*int32)(unsafe.Add(a, uint32(bi)))
	sA = *(*int64)(unsafe.Add(a, uint32(bi)+20))
	sB = *(*int64)(unsafe.Add(a, uint32(bi)+12))
	sC = *(*int64)(unsafe.Add(a, uint32(bi)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = sC
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = sB
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = sA
	if dd == gf {
		goto b1
	}
	sD = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = sD
	sE = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = sE
	sF = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = sF
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dd
	if dd != 9 {
		goto eb
	}
	gg = b + 60
	sG = *(*int64)(unsafe.Add(a, uint32(gg)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = sG
	sH = *(*int64)(unsafe.Add(a, uint32(gg)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = sH
	x = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if x == 0 {
		goto S
	}
	gh = *(*int32)(unsafe.Add(a, uint32(b)+148))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bj != x {
		goto u
	}
	mO = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bk = gh
	bl = mO
	gi = x
ec:
	mP = *(*int32)(unsafe.Add(a, uint32(bl)))
	mQ = *(*int32)(unsafe.Add(a, uint32(bk)))
	if mP != mQ {
		goto u
	}
	gj = 4
	mR = *(*int32)(unsafe.Add(a, uint32(bl+gj)))
	mS = *(*int32)(unsafe.Add(a, uint32(bk+gj)))
	if mR != mS {
		goto u
	}
	gk = 8
	gl = gi + -1
	if gl == 0 {
		goto S
	}
	bk = bk + gk
	bl = bl + gk
	gi = gl
	goto ec
bZ:
	mJ = m.G1
	mK = m.G0
	bh = mK - 16
	m.G0 = bh
	mL = m.G2
	*(*int64)(unsafe.Add(a, uint32(bh))) = base.I64_extend_i32_u(mL+68)<<32 | base.I64_extend_i32_u(bh+15)
	mM = m.G1
	Fn217(m, mM+3861, bh, mJ+571508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	gm = x << 3
	mT = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if uint32(x) <= uint32(mT-bj) {
		di = bj
		goto T
	}
	bm = b + 96
	mU = m.G0
	T = mU - 16
	m.G0 = T
	de = x + bj
	if uint32(x) <= uint32(de) {
		goto ed
	}
	gn = 0
	Fn257(m, gn, gn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	if gm == 0 {
		goto ee
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	base.MemoryCopy(m, m1+di<<3, gh, gm)
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = di + x
	Fn3211(m, b+96)
	a = m.M
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+156)))
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+108)))
	if m3 != 0 {
		goto ef
	}
	gr = 0
eg:
	*(*uint8)(unsafe.Add(a, uint32(b)+108)) = uint8(gr)
	m4 = *(*int32)(unsafe.Add(a, uint32(c)))
	sI = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = sI
	sJ = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = sJ
	if m4 != 0 {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	dj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dj != m5 {
		bq = dj
		goto t
	}
	bn = 4
	bo = c + bn
	m6 = m.G0
	U = m6 - 16
	m.G0 = U
	gs = *(*int32)(unsafe.Add(a, uint32(bo)))
	m7 = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	gt = gs << 1
	if uint32(bn) < uint32(gt) {
		goto eh
	}
	dk = bn
ei:
	Fn3691(m, U+bn, gs, m7, dk, 4, 28)
	a = m.M
	m8 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if m8 != 1 {
		goto ej
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	na = *(*int32)(unsafe.Add(a, uint32(U)+12))
	Fn257(m, m9, na)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ek:
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	di = m0
	goto T
ed:
	df = 4
	gp = *(*int32)(unsafe.Add(a, uint32(bm)))
	mV = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	gq = gp << 1
	if uint32(de) < uint32(gq) {
		goto el
	}
	dg = de
em:
	if uint32(dg) < uint32(df) {
		goto en
	}
	dh = dg
eo:
	Fn3691(m, T+df, gp, mV, dh, 4, 8)
	a = m.M
	mW = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if mW != 1 {
		goto ep
	}
	mX = *(*int32)(unsafe.Add(a, uint32(T)+8))
	mY = *(*int32)(unsafe.Add(a, uint32(T)+12))
	Fn257(m, mX, mY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
el:
	dg = gq
	goto em
en:
	dh = df
	goto eo
ep:
	mZ = *(*int32)(unsafe.Add(a, uint32(T)+8))
	*(*int32)(unsafe.Add(a, uint32(bm))) = dh
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = mZ
	m.G0 = T + 16
	goto ek
ef:
	gr = m2
	goto eg
eq:
	bq = dj
	goto t
eh:
	dk = gt
	goto ei
ej:
	nb = *(*int32)(unsafe.Add(a, uint32(U)+8))
	*(*int32)(unsafe.Add(a, uint32(bo))) = dk
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = nb
	m.G0 = U + 16
	goto eq
U:
	og = m.G1
	oh = m.G1
	Fn296(m, oh+76155, 43, og+594180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
er:
	oc = m.G1
	od = m.G0
	bz = od - 16
	m.G0 = bz
	oe = m.G2
	*(*int64)(unsafe.Add(a, uint32(bz))) = base.I64_extend_i32_u(oe+68)<<32 | base.I64_extend_i32_u(bz+15)
	of = m.G1
	Fn217(m, of+3861, bz, oc+571524)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
es:
	n9 = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_u(n9+357)<<32 | base.I64_extend_i32_u(b+56)
	gU = m.G1
	oa = m.G0
	D = oa - 32
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = gU + 2295
	ob = 1
	*(*uint16)(unsafe.Add(a, uint32(D)+28)) = uint16(ob)
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = gU + 534684
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = D + 12
	Fn2771(m, D+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
et:
	n5 = m.G1
	n6 = m.G0
	by = n6 - 16
	m.G0 = by
	n7 = m.G2
	*(*int64)(unsafe.Add(a, uint32(by))) = base.I64_extend_i32_u(n7+68)<<32 | base.I64_extend_i32_u(by+15)
	n8 = m.G1
	Fn217(m, n8+3861, by, n5+571508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eu:
	Fn194(m, 1, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	nB = *(*int32)(unsafe.Add(a, uint32(c)))
	if nB != 0 {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	gC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if gC != 0 {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto U
bR:
	ny = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dm = Fn252(m, B, 1)
	a = m.M
	if dm == 0 {
		goto eu
	}
	if B == 0 {
		goto ew
	}
	base.MemoryCopy(m, dm, ny, B)
ew:
	sR = *(*int64)(unsafe.Add(a, uint32(ag)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = sR
	sS = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = sS
	sT = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = sT
	if B == -1 {
		goto j
	}
	gB = dm
	goto bS
ev:
	gD = -1
	gE = gC + gD
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = gE
	nC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	br = nC + gE*28
	dn = *(*int32)(unsafe.Add(a, uint32(br)))
	sX = *(*int64)(unsafe.Add(a, uint32(br)+20))
	sY = *(*int64)(unsafe.Add(a, uint32(br)+12))
	sZ = *(*int64)(unsafe.Add(a, uint32(br)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = sZ
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = sY
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = sX
	if dn == gD {
		goto U
	}
	s0 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = s0
	s1 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = s1
	s2 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = s2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dn
	if dn != 10 {
		goto es
	}
	gF = b + 60
	s3 = *(*int64)(unsafe.Add(a, uint32(gF)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s3
	s4 = *(*int64)(unsafe.Add(a, uint32(gF)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = s4
	C = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if C == 0 {
		goto V
	}
	gG = *(*int32)(unsafe.Add(a, uint32(b)+148))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bs != C {
		goto v
	}
	nD = *(*int32)(unsafe.Add(a, uint32(b)+164))
	bt = gG
	bu = nD
	gH = C
ex:
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if nE != nF {
		goto v
	}
	gI = 1
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(bu+gI))))
	gJ = 255
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(bt+gI))))
	if nG&gJ != nH&gJ {
		goto v
	}
	gK = 2
	gL = gH + -1
	if gL != 0 {
		bt = bt + gK
		bu = bu + gK
		gH = gL
		goto ex
	}
V:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	dt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	nU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if dt != nU {
		goto W
	}
	bw = 4
	bx = c + bw
	nV = m.G0
	W = nV - 16
	m.G0 = W
	gR = *(*int32)(unsafe.Add(a, uint32(bx)))
	nW = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	gS = gR << 1
	if uint32(bw) < uint32(gS) {
		goto ey
	}
	du = bw
ez:
	Fn3691(m, W+bw, gR, nW, du, 4, 28)
	a = m.M
	nX = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if nX != 1 {
		goto eA
	}
	nY = *(*int32)(unsafe.Add(a, uint32(W)+8))
	nZ = *(*int32)(unsafe.Add(a, uint32(W)+12))
	Fn257(m, nY, nZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	gM = C << 1
	nI = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if uint32(C) <= uint32(nI-bs) {
		ds = bs
		goto X
	}
	bv = b + 160
	nJ = m.G0
	V = nJ - 16
	m.G0 = V
	do = C + bs
	if uint32(C) <= uint32(do) {
		goto eB
	}
	gN = 0
	Fn257(m, gN, gN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	if gM == 0 {
		goto eC
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(b)+164))
	base.MemoryCopy(m, nQ+ds<<1, gG, gM)
eC:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ds + C
	Fn3212(m, b+160)
	a = m.M
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+156)))
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	if nS != 0 {
		goto eD
	}
	gQ = 0
eE:
	*(*uint8)(unsafe.Add(a, uint32(b)+172)) = uint8(gQ)
	nT = *(*int32)(unsafe.Add(a, uint32(c)))
	if nT != 0 {
		goto er
	}
	goto V
eF:
	nP = *(*int32)(unsafe.Add(a, uint32(b)+168))
	ds = nP
	goto X
eB:
	dp = 4
	gO = *(*int32)(unsafe.Add(a, uint32(bv)))
	nK = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	gP = gO << 1
	if uint32(do) < uint32(gP) {
		goto eG
	}
	dq = do
eH:
	if uint32(dq) < uint32(dp) {
		goto eI
	}
	dr = dq
eJ:
	Fn3691(m, V+dp, gO, nK, dr, 1, 2)
	a = m.M
	nL = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if nL != 1 {
		goto eK
	}
	nM = *(*int32)(unsafe.Add(a, uint32(V)+8))
	nN = *(*int32)(unsafe.Add(a, uint32(V)+12))
	Fn257(m, nM, nN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eG:
	dq = gP
	goto eH
eI:
	dr = dp
	goto eJ
eK:
	nO = *(*int32)(unsafe.Add(a, uint32(V)+8))
	*(*int32)(unsafe.Add(a, uint32(bv))) = dr
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = nO
	m.G0 = V + 16
	goto eF
eD:
	gQ = nR
	goto eE
W:
	n1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dv = n1 + dt*28
	s5 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(dv)+4)) = s5
	*(*int32)(unsafe.Add(a, uint32(dv))) = 10
	s6 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(dv)+12)) = s6
	gT = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dt + gT
	n2 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = n2 + gT
	n3 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if n3 == 0 {
		goto a
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	m.Env.Free(m, n4)
	a = m.M
	goto a
ey:
	du = gS
	goto ez
eA:
	n0 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	*(*int32)(unsafe.Add(a, uint32(bx))) = du
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = n0
	m.G0 = W + 16
	goto W
bM:
	Fn3709(m, b+56)
	a = m.M
	goto bN
a8:
	Fn194(m, 1, g0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	g1 = bG
	goto ba
bb:
	g2 = bG
	goto bc
bd:
	g3 = bI
	goto be
bf:
	g4 = bI
	goto bg
bh:
	g5 = bK
	goto bi
bj:
	g6 = bK
	goto bk
bl:
	g7 = bM
	goto bm
bn:
	g8 = bM
	goto bo
bp:
	g9 = bO
	goto bq
br:
	ha = bO
	goto bs
bt:
	hb = bQ
	goto bu
bv:
	hc = bQ
	goto bw
bz:
	oE = m.G1
	Fn234(m, bS, X, oE+534524)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	hh = -32
	ov = dK + hh
	ow = dJ + hh
	ox = *(*int32)(unsafe.Add(a, uint32(o)))
	if X != ox {
		dL = dI
		goto eL
	}
	Fn3550(m, o)
	a = m.M
	oy = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dL = oy
eL:
	hi = 1
	hj = X + hi
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = hj
	hk = dL + X<<(uint(hi)%32)
	*(*uint8)(unsafe.Add(a, uint32(hk)+1)) = uint8(ov)
	*(*uint8)(unsafe.Add(a, uint32(hk))) = uint8(ow)
	hl = dL
	am = hj
	goto bF
bA:
	dJ = bT
	goto bB
bC:
	dK = bU
	goto bD
bK:
	ho = 32
	oz = dN + ho
	oA = dM + ho
	oB = *(*int32)(unsafe.Add(a, uint32(o)))
	if am != oB {
		hp = hl
		goto eM
	}
	Fn3550(m, o)
	a = m.M
	oC = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hp = oC
eM:
	hq = 1
	hr = am + hq
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = hr
	hs = hp + am<<(uint(hq)%32)
	*(*uint8)(unsafe.Add(a, uint32(hs)+1)) = uint8(oz)
	*(*uint8)(unsafe.Add(a, uint32(hs))) = uint8(oA)
	ht = hr
	goto bL
bG:
	dM = bT
	goto bH
bI:
	dN = bU
	goto bJ
Y:
	pn = m.G1
	po = m.G1
	Fn296(m, po+76155, 43, pn+594084)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eN:
	pj = m.G1
	pk = m.G0
	b3 = pk - 16
	m.G0 = b3
	pl = m.G2
	*(*int64)(unsafe.Add(a, uint32(b3))) = base.I64_extend_i32_u(pl+68)<<32 | base.I64_extend_i32_u(b3+15)
	pm = m.G1
	Fn217(m, pm+3861, b3, pj+571524)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eO:
	pg = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_u(pg+357)<<32 | base.I64_extend_i32_u(b+56)
	hQ = m.G1
	ph = m.G0
	G = ph - 32
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = hQ + 2295
	pi = 1
	*(*uint16)(unsafe.Add(a, uint32(G)+28)) = uint16(pi)
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = hQ + 534684
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = G + 12
	Fn2771(m, G+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eP:
	pc = m.G1
	pd = m.G0
	b2 = pd - 16
	m.G0 = b2
	pe = m.G2
	*(*int64)(unsafe.Add(a, uint32(b2))) = base.I64_extend_i32_u(pe+68)<<32 | base.I64_extend_i32_u(b2+15)
	pf = m.G1
	Fn217(m, pf+3861, b2, pc+571508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eQ:
	Fn194(m, 1, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	oK = *(*int32)(unsafe.Add(a, uint32(d)))
	if oK != 0 {
		goto eP
	}
	oL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	iP = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	hz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if hz != 0 {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto Y
bO:
	oH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dO = Fn252(m, E, 1)
	a = m.M
	if dO == 0 {
		goto eQ
	}
	if E == 0 {
		goto eS
	}
	base.MemoryCopy(m, dO, oH, E)
eS:
	te = *(*int64)(unsafe.Add(a, uint32(l2)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = te
	tf = *(*int64)(unsafe.Add(a, uint32(l2)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = tf
	if E == -1 {
		goto i
	}
	tg = *(*int64)(unsafe.Add(a, uint32(l2)+4))
	hy = dO
	iO = tg
	goto bP
eR:
	hA = -1
	hB = hz + hA
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = hB
	oM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bV = oM + hB*28
	dQ = *(*int32)(unsafe.Add(a, uint32(bV)))
	tl = *(*int64)(unsafe.Add(a, uint32(bV)+20))
	tm = *(*int64)(unsafe.Add(a, uint32(bV)+12))
	tn = *(*int64)(unsafe.Add(a, uint32(bV)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = tn
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = tm
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = tl
	if dQ == hA {
		goto Y
	}
	to = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = to
	tp = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = tp
	tq = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = tq
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dQ
	if dQ != 10 {
		goto eO
	}
	hC = b + 60
	tr = *(*int64)(unsafe.Add(a, uint32(hC)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = tr
	ts = *(*int64)(unsafe.Add(a, uint32(hC)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ts
	F = base.I32_wrap_i64(iP)
	if F == 0 {
		goto Z
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bW != F {
		goto w
	}
	oN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	hD = F
	bX = oN
	bY = dP
eT:
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	if oO != oP {
		goto w
	}
	hE = 1
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(bX+hE))))
	hF = 255
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(bY+hE))))
	if oQ&hF != oR&hF {
		goto w
	}
	hG = 2
	hH = hD + -1
	if hH != 0 {
		hD = hH
		bX = bX + hG
		bY = bY + hG
		goto eT
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	dW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if dW != o3 {
		goto aa
	}
	b0 = 4
	b1 = d + b0
	o4 = m.G0
	Z = o4 - 16
	m.G0 = Z
	hN = *(*int32)(unsafe.Add(a, uint32(b1)))
	o5 = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	hO = hN << 1
	if uint32(b0) < uint32(hO) {
		goto eU
	}
	dX = b0
eV:
	Fn3691(m, Z+b0, hN, o5, dX, 4, 28)
	a = m.M
	o6 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if o6 != 1 {
		goto eW
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	o8 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	Fn257(m, o7, o8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	hI = F << 1
	oS = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if uint32(F) <= uint32(oS-bW) {
		dV = bW
		goto ab
	}
	bZ = b + 40
	oT = m.G0
	Y = oT - 16
	m.G0 = Y
	dR = F + bW
	if uint32(F) <= uint32(dR) {
		goto eX
	}
	hJ = 0
	Fn257(m, hJ, hJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	if hI == 0 {
		goto eY
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	base.MemoryCopy(m, o0+dV<<1, dP, hI)
eY:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dV + F
	Fn3212(m, b+40)
	a = m.M
	o1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	if o1 != 0 {
		goto eZ
	}
	hM = 0
e0:
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(hM)
	o2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if o2 != 0 {
		goto eN
	}
	goto Z
e1:
	oZ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	dV = oZ
	goto ab
eX:
	dS = 4
	hK = *(*int32)(unsafe.Add(a, uint32(bZ)))
	oU = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	hL = hK << 1
	if uint32(dR) < uint32(hL) {
		goto e2
	}
	dT = dR
e3:
	if uint32(dT) < uint32(dS) {
		goto e4
	}
	dU = dT
e5:
	Fn3691(m, Y+dS, hK, oU, dU, 1, 2)
	a = m.M
	oV = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if oV != 1 {
		goto e6
	}
	oW = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	oX = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	Fn257(m, oW, oX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e2:
	dT = hL
	goto e3
e4:
	dU = dS
	goto e5
e6:
	oY = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = dU
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = oY
	m.G0 = Y + 16
	goto e1
eZ:
	hM = base.I32_wrap_i64(int64(uint64(iP) >> 32))
	goto e0
aa:
	pa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dY = pa + dW*28
	tt = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(dY)+4)) = tt
	*(*int32)(unsafe.Add(a, uint32(dY))) = 10
	tu = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(dY)+12)) = tu
	hP = 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dW + hP
	pb = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = pb + hP
	if oL == 0 {
		goto a
	}
	m.Env.Free(m, dP)
	a = m.M
	goto a
eU:
	dX = hO
	goto eV
eW:
	o9 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	*(*int32)(unsafe.Add(a, uint32(b1))) = dX
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = o9
	m.G0 = Z + 16
	goto aa
x:
	p9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ef = p9 + cq*28
	tH = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(ef)+4)) = tH
	*(*int32)(unsafe.Add(a, uint32(ef))) = 9
	tI = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(ef)+12)) = tI
	iz = 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cq + iz
	qa = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = qa + iz
	if pv == 0 {
		goto a
	}
	m.Env.Free(m, d5)
	a = m.M
	goto a
e7:
	p5 = m.G1
	p6 = m.G0
	cp = p6 - 16
	m.G0 = cp
	p7 = m.G2
	*(*int64)(unsafe.Add(a, uint32(cp))) = base.I64_extend_i32_u(p7+68)<<32 | base.I64_extend_i32_u(cp+15)
	p8 = m.G1
	Fn217(m, p8+3861, cp, p5+571524)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	tF = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = tF
	tG = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = tG
	cq = d6
	goto x
e8:
	p2 = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_u(p2+357)<<32 | base.I64_extend_i32_u(b+56)
	iy = m.G1
	p3 = m.G0
	J = p3 - 32
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = iy + 2345
	p4 = 1
	*(*uint16)(unsafe.Add(a, uint32(J)+28)) = uint16(p4)
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = iy + 534700
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = J + 12
	Fn2771(m, J+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	pY = m.G1
	pZ = m.G0
	ix = 32
	I = pZ - ix
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = id
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = cg
	p0 = m.G2
	iQ = base.I64_extend_i32_u(p0+ix) << 32
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = iQ | base.I64_extend_i32_u(I+8)
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = iQ | base.I64_extend_i32_u(I+12)
	p1 = m.G1
	Fn217(m, p1+1375, I+16, pY+534524)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	Fn194(m, 4, hY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	hZ = b4
	goto aE
aF:
	h0 = b4
	goto aG
aH:
	h1 = b6
	goto aI
aJ:
	h2 = b6
	goto aK
aL:
	h3 = b8
	goto aM
aN:
	h4 = b8
	goto aO
aP:
	h5 = ca
	goto aQ
aR:
	h6 = ca
	goto aS
aT:
	h7 = cc
	goto aU
aV:
	h8 = cc
	goto aW
aX:
	h9 = ce
	goto aY
aZ:
	ia = ce
	goto a0
a6:
	ik = -1
	d6 = ij + ik
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d6
	pA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ci = pA + d6*28
	d7 = *(*int32)(unsafe.Add(a, uint32(ci)))
	tv = *(*int64)(unsafe.Add(a, uint32(ci)+20))
	tw = *(*int64)(unsafe.Add(a, uint32(ci)+12))
	tx = *(*int64)(unsafe.Add(a, uint32(ci)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = tx
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = tw
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = tv
	if d7 == ik {
		goto a7
	}
	ty = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = ty
	tz = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = tz
	tA = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = tA
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d7
	if d7 != 9 {
		goto e8
	}
	il = b + 60
	tB = *(*int64)(unsafe.Add(a, uint32(il)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = tB
	tC = *(*int64)(unsafe.Add(a, uint32(il)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = tC
	if H == 0 {
		goto ac
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cj != H {
		goto y
	}
	pB = *(*int32)(unsafe.Add(a, uint32(b)+100))
	im = H
	ck = pB
	cl = d5
e9:
	pC = *(*int32)(unsafe.Add(a, uint32(ck)))
	pD = *(*int32)(unsafe.Add(a, uint32(cl)))
	if pC != pD {
		goto y
	}
	in = 4
	pE = *(*int32)(unsafe.Add(a, uint32(ck+in)))
	pF = *(*int32)(unsafe.Add(a, uint32(cl+in)))
	if pE != pF {
		goto y
	}
	io = 8
	ip = im + -1
	if ip == 0 {
		goto ac
	}
	im = ip
	ck = ck + io
	cl = cl + io
	goto e9
a5:
	pw = m.G1
	px = m.G0
	ch = px - 16
	m.G0 = ch
	py = m.G2
	*(*int64)(unsafe.Add(a, uint32(ch))) = base.I64_extend_i32_u(py+68)<<32 | base.I64_extend_i32_u(ch+15)
	pz = m.G1
	Fn217(m, pz+3861, ch, pw+571508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	iq = H << 3
	pG = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if uint32(H) <= uint32(pG-cj) {
		ec = cj
		goto ad
	}
	cm = b + 96
	pH = m.G0
	ab = pH - 16
	m.G0 = ab
	d8 = H + cj
	if uint32(H) <= uint32(d8) {
		goto fa
	}
	ir = 0
	Fn257(m, ir, ir)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	if iq == 0 {
		goto fb
	}
	pO = *(*int32)(unsafe.Add(a, uint32(b)+100))
	base.MemoryCopy(m, pO+ec<<3, d5, iq)
fb:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ec + H
	Fn3211(m, b+96)
	a = m.M
	pP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+108)))
	if pP != 0 {
		goto fc
	}
	iu = 0
fd:
	*(*uint8)(unsafe.Add(a, uint32(b)+108)) = uint8(iu)
	pQ = *(*int32)(unsafe.Add(a, uint32(d)))
	tD = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = tD
	tE = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = tE
	if pQ != 0 {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	ed = *(*int32)(unsafe.Add(a, uint32(d)+12))
	pR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ed != pR {
		cq = ed
		goto x
	}
	cn = 4
	co = d + cn
	pS = m.G0
	ac = pS - 16
	m.G0 = ac
	iv = *(*int32)(unsafe.Add(a, uint32(co)))
	pT = *(*int32)(unsafe.Add(a, uint32(co)+4))
	iw = iv << 1
	if uint32(cn) < uint32(iw) {
		goto fe
	}
	ee = cn
ff:
	Fn3691(m, ac+cn, iv, pT, ee, 4, 28)
	a = m.M
	pU = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if pU != 1 {
		goto fg
	}
	pV = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	pW = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	Fn257(m, pV, pW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fh:
	pN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ec = pN
	goto ad
fa:
	d9 = 4
	is = *(*int32)(unsafe.Add(a, uint32(cm)))
	pI = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	it = is << 1
	if uint32(d8) < uint32(it) {
		goto fi
	}
	ea = d8
fj:
	if uint32(ea) < uint32(d9) {
		goto fk
	}
	eb = ea
fl:
	Fn3691(m, ab+d9, is, pI, eb, 4, 8)
	a = m.M
	pJ = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if pJ != 1 {
		goto fm
	}
	pK = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	pL = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	Fn257(m, pK, pL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fi:
	ea = it
	goto fj
fk:
	eb = d9
	goto fl
fm:
	pM = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	*(*int32)(unsafe.Add(a, uint32(cm))) = eb
	*(*int32)(unsafe.Add(a, uint32(cm)+4)) = pM
	m.G0 = ab + 16
	goto fh
fc:
	iu = ii
	goto fd
fn:
	cq = ed
	goto x
fe:
	ee = iw
	goto ff
fg:
	pX = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	*(*int32)(unsafe.Add(a, uint32(co))) = ee
	*(*int32)(unsafe.Add(a, uint32(co)+4)) = pX
	m.G0 = ac + 16
	goto fn
ay:
	qq = m.G1
	qr = m.G0
	cu = qr - 16
	m.G0 = cu
	qs = m.G2
	*(*int64)(unsafe.Add(a, uint32(cu))) = base.I64_extend_i32_u(qs+68)<<32 | base.I64_extend_i32_u(cu+15)
	qt = m.G1
	Fn217(m, qt+3861, cu, qq+571524)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	qn = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_u(qn+357)<<32 | base.I64_extend_i32_u(b+56)
	iG = m.G1
	qo = m.G0
	K = qo - 32
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = iG + 2345
	qp = 1
	*(*uint16)(unsafe.Add(a, uint32(K)+28)) = uint16(qp)
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = iG + 534700
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = K + 12
	Fn2771(m, K+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	iB = af
	goto av
aw:
	iC = af
	goto ax
C:
	ql = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ei = ql + eg*28
	tO = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(ei)+4)) = tO
	*(*int32)(unsafe.Add(a, uint32(ei))) = 9
	tP = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(ei)+12)) = tP
	iF = 1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = eg + iF
	qm = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = qm + iF
	goto a
az:
	eh = iE
	goto aA
aB:
	qk = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	*(*int32)(unsafe.Add(a, uint32(ct))) = eh
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = qk
	m.G0 = ad + 16
	goto C
A:
	qE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	el = qE + ej*28
	tV = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(el)+4)) = tV
	*(*int32)(unsafe.Add(a, uint32(el))) = 9
	tW = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(el)+12)) = tW
	iL = 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ej + iL
	qF = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = qF + iL
	goto a
ap:
	ek = iK
	goto aq
ar:
	qD = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	*(*int32)(unsafe.Add(a, uint32(cw))) = ek
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = qD
	m.G0 = ae + 16
	goto A
}
