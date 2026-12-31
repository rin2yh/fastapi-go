//go:build !arm64 && !amd64

package p57

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p56"
	"unsafe"
)

func Fn241(m *base.Module) int32 {
	a := m.M
	var bE, b, av, c, Y, bF, bG, bH, bI, aw, Z, bJ, bK, bL, bM, ax int32
	var S, bN, bO, bP, bQ, bR, ay, d, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf int32
	var cg, ch, ci, cj, az, aa, ck, cl, cm, cn, aA, ab, co, cp, cq, cr int32
	var aB, s, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, aC, E, cC, cD int32
	var cE, cF, cG, cH, cI, cJ, aD, g, cK, cL, cM, cN, cO, cP, aE, cQ int32
	var cR, cS, cT, cU, cV, cW, cX, cY, cZ, aF, A, c0, c1, c2, c3, c4 int32
	var c5, c6, c7, c8, aG, T, c9, da, db, dc, dd, aH, h, de, df, dg int32
	var dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, aI, F, du int32
	var dv, dw, dx, dy, dz, dA, aJ, J, dB, dC, dD, dE, dF, dG, dH, aK int32
	var ac, dI, dJ, dK, dL, aL, ad, dM, dN, dO, dP, aM, U, dQ, dR, dS int32
	var dT, dU, aN, p, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6 int32
	var aO, ae, d7, d8, d9, ea, aP, O, eb, ec, ed, ee, ef, aQ, V, eg int32
	var eh, ei, ej, ek, aR, af, el, em, en, eo, aS, B, ep, eq, er, es int32
	var et, eu, ev, ew, ex, aT, l, ey, ez, eA, eB, eC, eD, eE, eF, eG int32
	var eH, eI, eJ, aU, ag, eK, eL, eM, eN, aV, ah, eO, eP, eQ, eR, aW int32
	var ai, eS, eT, eU, eV, aX, aj, eW, eX, eY, eZ, aY, ak, e0, e1, e2 int32
	var e3, aZ, al, e4, e5, e6, e7, a0, am, e8, e9, fa, fb, a1, P, fc int32
	var fd, fe, ff, fg, fh, a2, t, fi, fj, fk, fl, fm, fn, fo, fp, fq int32
	var fr, fs, a3, q, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE int32
	var a4, f, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS int32
	var fT, ar, fU, fV, fW, a5, u, fX, fY, fZ, f0, f1, f2, f3, f4, f5 int32
	var f6, f7, a6, G, f8, f9, ga, gb, gc, gd, ge, gf, a7, v, gg, gh int32
	var gi, gj, gk, gl, gm, gn, gp, gq, gr, a8, W, gs, gt, gu, gv, gw int32
	var a9, e, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK int32
	var gL, gM, ba, gN, gO, gP, bb, r, gQ, gR, gS, gT, gU, gV, gW, gX int32
	var gY, gZ, g0, g1, bc, K, g2, g3, g4, g5, g6, g7, g8, bd, H, g9 int32
	var ha, hb, hc, hd, he, hf, hg, be, L, hh, hi, hj, hk, hl, hm, hn int32
	var bf, Q, ho, hp, hq, hr, hs, ht, bg, n, hu, hv, hw, hx, hy, hz int32
	var hA, hB, hC, hD, hE, hF, hG, bh, an, hH, hI, hJ, hK, bi, i, hL int32
	var hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, bj, x int32
	var h0, h1, h2, h3, h4, h5, h6, h7, h8, bk, j, h9, ia, ib, ic, id int32
	var ie, ig, ih, ii, ij, ik, il, im, in, io, bl, R, ip, iq, ir, is int32
	var it, iu, bm, C, iv, iw, ix, iy, iz, as, iA, iB, iC, bn, o, iD int32
	var iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, bo, D, iQ, iR int32
	var iS, iT, iU, iV, iW, iX, iY, bp, X, iZ, i0, i1, i2, i3, bq, y int32
	var i4, i5, i6, i7, i8, i9, ja, jb, jc, jd, br, w, je, jf, jg, jh int32
	var ji, jj, jk, jl, jm, jn, bs, I, jo, jp, jq, jr, js, jt, ju, jv int32
	var bt, ao, jw, jx, jy, jz, bu, N, jA, jB, jC, jD, jE, jF, jG, bv int32
	var ap, jH, jI, jJ, jK, bw, k, jL, jM, jN, jO, jP, jQ, jR, jS, jT int32
	var jU, jV, jW, jX, jY, bx, z, jZ, j0, j1, j2, j3, j4, j5, j6, j7 int32
	var j8, by, bz, bA, at, bB, au, bC, bD, aq int32
	var j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, km, kn, ko int64
	var kp, kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD, kE int64
	var kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS, kT, kU int64
	var kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7, k8, k9, la int64
	var lb, lc, ld, le, lf, lg, lh, li int64
	bE = m.G0
	b = bE - 624
	m.G0 = b
	av = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		aq = av
		goto b
	}
	Y = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = bF
	j9 = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = j9
	bG = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[2])))
	bH = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[3])))
	bI = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[4])))
	aw = Fn279(m, b+504, b+512, bG, bH, bI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[5]))) = aw
	if aw == 0 {
		goto a
	}
	Z = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = bJ
	ka = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ka
	bK = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[2])))
	bL = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[3])))
	bM = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[7])))
	ax = Fn279(m, b+496, b+512, bK, bL, bM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[8]))) = ax
	if ax == 0 {
		goto a
	}
	S = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = bO
	kb = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = kb
	bP = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[2])))
	bQ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[3])))
	bR = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[12])))
	ay = Fn279(m, b+488, b+512, bP, bQ, bR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[13]))) = ay
	if ay == 0 {
		goto a
	}
	d = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39])))
	ci = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[40])))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[2])))
	kc = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = kc
	az = Fn279(m, b+480, b+512, cj, ci, ch, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42]))) = az
	if az == 0 {
		goto a
	}
	aa = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = ck
	kd = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = kd
	cl = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[2])))
	cm = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[3])))
	cn = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[7])))
	aA = Fn279(m, b+472, b+512, cl, cm, cn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[44]))) = aA
	if aA == 0 {
		goto a
	}
	ab = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = co
	ke = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ke
	cp = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[2])))
	cq = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[3])))
	cr = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[46])))
	aB = Fn279(m, b+464, b+512, cp, cq, cr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[47]))) = aB
	if aB == 0 {
		goto a
	}
	s = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = cs
	kf = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+516)) = kf
	ct = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[49])))
	cA = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[50])))
	cB = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[2])))
	kg = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = kg
	aC = Fn279(m, b+456, b+512, cB, cA, cz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[52]))) = aC
	if aC == 0 {
		goto a
	}
	E = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = cG
	kh = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = kh
	cH = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[2])))
	cI = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[58])))
	cJ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[49])))
	aD = Fn279(m, b+448, b+512, cH, cI, cJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[59]))) = aD
	if aD == 0 {
		goto a
	}
	g = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = cP
	aE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = aE
	cQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = aE
	cS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = cW
	ki = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ki
	cX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[2])))
	cY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[71])))
	cZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[49])))
	aF = Fn279(m, b+440, b+512, cX, cY, cZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[72]))) = aF
	if aF == 0 {
		goto a
	}
	A = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = c5
	kj = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = kj
	c6 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[2])))
	c7 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[75])))
	c8 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[49])))
	aG = Fn279(m, b+432, b+512, c6, c7, c8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[76]))) = aG
	if aG == 0 {
		goto a
	}
	T = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = da
	kk = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = kk
	db = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[2])))
	dc = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[79])))
	dd = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[80])))
	aH = Fn279(m, b+424, b+512, db, dc, dd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[81]))) = aH
	if aH == 0 {
		goto a
	}
	h = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = de
	df = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = di
	kl = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+532)) = kl
	dj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = dq
	km = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = km
	dr = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[2])))
	ds = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[95])))
	dt = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[96])))
	aI = Fn279(m, b+416, b+512, dr, ds, dt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[97]))) = aI
	if aI == 0 {
		goto a
	}
	F = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = dx
	kn = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ko
	dy = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[2])))
	dz = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[100])))
	dA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[101])))
	aJ = Fn279(m, b+408, b+512, dy, dz, dA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[102]))) = aJ
	if aJ == 0 {
		goto a
	}
	J = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = dE
	kp = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = kp
	dF = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[2])))
	dG = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[106])))
	dH = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[107])))
	aK = Fn279(m, b+400, b+512, dF, dG, dH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[108]))) = aK
	if aK == 0 {
		goto a
	}
	ac = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = dI
	kq = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = kq
	dJ = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[2])))
	dK = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[111])))
	dL = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[112])))
	aL = Fn279(m, b+392, b+512, dJ, dK, dL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[113]))) = aL
	if aL == 0 {
		goto a
	}
	ad = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = dM
	kr = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = kr
	dN = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[2])))
	dO = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[115])))
	dP = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[116])))
	aM = Fn279(m, b+384, b+512, dN, dO, dP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[117]))) = aM
	if aM == 0 {
		goto a
	}
	U = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = dR
	ks = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ks
	dS = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[2])))
	dT = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[119])))
	dU = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[120])))
	aN = Fn279(m, b+376, b+512, dS, dT, dU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[121]))) = aN
	if aN == 0 {
		goto a
	}
	p = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = d3
	kt = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = kt
	d4 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[2])))
	d5 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[126])))
	d6 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[127])))
	aO = Fn279(m, b+368, b+512, d4, d5, d6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[128]))) = aO
	if aO == 0 {
		goto a
	}
	ae = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = d7
	ku = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ku
	d8 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[2])))
	d9 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[130])))
	ea = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[131])))
	aP = Fn279(m, b+360, b+512, d8, d9, ea, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[132]))) = aP
	if aP == 0 {
		goto a
	}
	O = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = ec
	kv = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = kw
	ed = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[2])))
	ee = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[136])))
	ef = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[137])))
	aQ = Fn279(m, b+352, b+512, ed, ee, ef, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[138]))) = aQ
	if aQ == 0 {
		goto a
	}
	V = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = eh
	kx = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = kx
	ei = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[2])))
	ej = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[140])))
	ek = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[141])))
	aR = Fn279(m, b+344, b+512, ei, ej, ek, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[142]))) = aR
	if aR == 0 {
		goto a
	}
	af = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = el
	ky = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ky
	em = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[2])))
	en = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[145])))
	eo = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[146])))
	aS = Fn279(m, b+336, b+512, em, en, eo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[147]))) = aS
	if aS == 0 {
		goto a
	}
	B = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = er
	es = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = es
	et = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = eu
	kz = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = kz
	ev = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[2])))
	ew = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[150])))
	ex = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[151])))
	aT = Fn279(m, b+328, b+512, ev, ew, ex, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[152]))) = aT
	if aT == 0 {
		goto a
	}
	l = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = eC
	kA = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+532)) = kA
	eD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = eG
	kB = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = kB
	eH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[2])))
	eI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[154])))
	eJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[155])))
	aU = Fn279(m, b+320, b+512, eH, eI, eJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[156]))) = aU
	if aU == 0 {
		goto a
	}
	ag = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = eK
	kC = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = kC
	eL = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[2])))
	eM = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[65])))
	eN = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[158])))
	aV = Fn279(m, b+312, b+512, eL, eM, eN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[159]))) = aV
	if aV == 0 {
		goto a
	}
	ah = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = eO
	kD = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = kD
	eP = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[2])))
	eQ = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[161])))
	eR = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[162])))
	aW = Fn279(m, b+304, b+512, eP, eQ, eR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[163]))) = aW
	if aW == 0 {
		goto a
	}
	ai = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = eS
	kE = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = kE
	eT = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[2])))
	eU = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[165])))
	eV = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[166])))
	aX = Fn279(m, b+296, b+512, eT, eU, eV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[167]))) = aX
	if aX == 0 {
		goto a
	}
	aj = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = eW
	kF = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = kF
	eX = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[2])))
	eY = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[34])))
	eZ = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[169])))
	aY = Fn279(m, b+288, b+512, eX, eY, eZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[170]))) = aY
	if aY == 0 {
		goto a
	}
	ak = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = e0
	kG = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = kG
	e1 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[2])))
	e2 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[172])))
	e3 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[173])))
	aZ = Fn279(m, b+280, b+512, e1, e2, e3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[174]))) = aZ
	if aZ == 0 {
		goto a
	}
	al = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = e4
	kH = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = kH
	e5 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[2])))
	e6 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[176])))
	e7 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[177])))
	a0 = Fn279(m, b+272, b+512, e5, e6, e7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[178]))) = a0
	if a0 == 0 {
		goto a
	}
	am = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = e8
	kI = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = kI
	e9 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[2])))
	fa = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[180])))
	fb = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[181])))
	a1 = Fn279(m, b+264, b+512, e9, fa, fb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[182]))) = a1
	if a1 == 0 {
		goto a
	}
	P = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = fe
	kJ = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = kJ
	ff = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[2])))
	fg = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[185])))
	fh = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[186])))
	a2 = Fn279(m, b+256, b+512, ff, fg, fh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[187]))) = a2
	if a2 == 0 {
		goto a
	}
	t = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[2])))
	fr = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[191])))
	fs = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[192])))
	kK = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = kK
	a3 = Fn279(m, b+248, b+512, fq, fr, fs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[194]))) = a3
	if a3 == 0 {
		goto a
	}
	q = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = fB
	kL = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = kL
	fC = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[2])))
	fD = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[198])))
	fE = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[199])))
	a4 = Fn279(m, b+240, b+512, fC, fD, fE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[200]))) = a4
	if a4 == 0 {
		goto a
	}
	f = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = fT
	ar = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = ar
	fU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[2])))
	fV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[210])))
	fW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[211])))
	kM = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = kM
	a5 = Fn279(m, b+232, b+512, fU, fV, fW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[213]))) = a5
	if a5 == 0 {
		goto a
	}
	u = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[2])))
	f6 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[217])))
	f7 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[218])))
	kN = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = kN
	a6 = Fn279(m, b+224, b+512, f5, f6, f7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[220]))) = a6
	if a6 == 0 {
		goto a
	}
	G = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = gc
	kO = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = kO
	gd = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[2])))
	ge = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[191])))
	gf = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[224])))
	a7 = Fn279(m, b+216, b+512, gd, ge, gf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[225]))) = a7
	if a7 == 0 {
		goto a
	}
	v = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[2])))
	gq = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[227])))
	gr = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[228])))
	kP = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = kP
	a8 = Fn279(m, b+208, b+512, gp, gq, gr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[230]))) = a8
	if a8 == 0 {
		goto a
	}
	W = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = gt
	kQ = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = kQ
	gu = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[2])))
	gv = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[232])))
	gw = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[233])))
	a9 = Fn279(m, b+200, b+512, gu, gv, gw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[234]))) = a9
	if a9 == 0 {
		goto a
	}
	e = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = gG
	kR = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = kR
	gH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = gM
	ba = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = ba
	gN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[243])))
	gO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[244])))
	gP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[2])))
	kS = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = kS
	bb = Fn279(m, b+192, b+512, gP, gO, gN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[246]))) = bb
	if bb == 0 {
		goto a
	}
	r = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = gY
	kT = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = kT
	gZ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[2])))
	g0 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[249])))
	g1 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[250])))
	bc = Fn279(m, b+184, b+512, gZ, g0, g1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[251]))) = bc
	if bc == 0 {
		goto a
	}
	K = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = g5
	kU = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = kU
	g6 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[2])))
	g7 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[253])))
	g8 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[254])))
	bd = Fn279(m, b+176, b+512, g6, g7, g8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[255]))) = bd
	if bd == 0 {
		goto a
	}
	H = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hd
	kV = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = kV
	he = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[2])))
	hf = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[257])))
	hg = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[258])))
	be = Fn279(m, b+168, b+512, he, hf, hg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[259]))) = be
	if be == 0 {
		goto a
	}
	L = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = hk
	kW = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = kW
	hl = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[2])))
	hm = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[263])))
	hn = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[264])))
	bf = Fn279(m, b+160, b+512, hl, hm, hn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[265]))) = bf
	if bf == 0 {
		goto a
	}
	Q = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = hq
	kX = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = kX
	hr = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[2])))
	hs = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[270])))
	ht = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[271])))
	bg = Fn279(m, b+152, b+512, hr, hs, ht, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[272]))) = bg
	if bg == 0 {
		goto a
	}
	n = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = hD
	kY = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[276])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = kY
	hE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[2])))
	hF = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[277])))
	hG = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[278])))
	bh = Fn279(m, b+144, b+512, hE, hF, hG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[279]))) = bh
	if bh == 0 {
		goto a
	}
	an = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = hH
	kZ = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = kZ
	hI = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[2])))
	hJ = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[281])))
	hK = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[282])))
	bi = Fn279(m, b+136, b+512, hI, hJ, hK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[283]))) = bi
	if bi == 0 {
		goto a
	}
	i = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hP
	k0 = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+532)) = k0
	hQ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = hU
	hV = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = hV
	hW = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = hW
	k1 = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[284])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = k1
	hX = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[2])))
	hY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[285])))
	hZ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[286])))
	bj = Fn279(m, b+128, b+512, hX, hY, hZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[287]))) = bj
	if bj == 0 {
		goto a
	}
	x = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = h2
	h3 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = h4
	k2 = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+532)) = k2
	h5 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = h5
	h6 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[2])))
	h7 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[288])))
	h8 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[289])))
	k3 = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[290])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k3
	bk = Fn279(m, b+120, b+512, h6, h7, h8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[291]))) = bk
	if bk == 0 {
		goto a
	}
	j = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = il
	k4 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[295])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k4
	im = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[2])))
	in = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[296])))
	io = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[297])))
	bl = Fn279(m, b+112, b+512, im, in, io, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[298]))) = bl
	if bl == 0 {
		goto a
	}
	R = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = ir
	k5 = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[300])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k5
	is = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[2])))
	it = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[301])))
	iu = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[302])))
	bm = Fn279(m, b+104, b+512, is, it, iu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[303]))) = bm
	if bm == 0 {
		goto a
	}
	C = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = iv
	iw = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = ix
	iy = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = iy
	iz = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = iz
	as = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = as
	iA = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[2])))
	iB = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[307])))
	iC = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[308])))
	k6 = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k6
	bn = Fn279(m, b+96, b+512, iA, iB, iC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[310]))) = bn
	if bn == 0 {
		goto a
	}
	o = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = iD
	iE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = iH
	iI = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = iI
	iJ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = iJ
	iK = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = iM
	k7 = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k7
	iN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[2])))
	iO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[313])))
	iP = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[314])))
	bo = Fn279(m, b+88, b+512, iN, iO, iP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[315]))) = bo
	if bo == 0 {
		goto a
	}
	D = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = iR
	iS = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = iV
	k8 = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k8
	iW = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[2])))
	iX = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[318])))
	iY = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[319])))
	bp = Fn279(m, b+80, b+512, iW, iX, iY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[320]))) = bp
	if bp == 0 {
		goto a
	}
	X = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = iZ
	i0 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = i0
	k9 = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k9
	i1 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[2])))
	i2 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[323])))
	i3 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[324])))
	bq = Fn279(m, b+72, b+512, i1, i2, i3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[325]))) = bq
	if bq == 0 {
		goto a
	}
	y = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = i4
	i5 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = i5
	i6 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = i8
	i9 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = i9
	ja = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = ja
	jb = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[2])))
	jc = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[326])))
	jd = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[327])))
	la = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[328])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = la
	br = Fn279(m, b+64, b+512, jb, jc, jd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[329]))) = br
	if br == 0 {
		goto a
	}
	w = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = je
	jf = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = jf
	jg = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = jg
	jh = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = jj
	lb = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = lb
	jk = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = jk
	jl = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[331])))
	jm = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[191])))
	jn = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[2])))
	lc = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[332])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = lc
	bs = Fn279(m, b+56, b+512, jn, jm, jl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[333]))) = bs
	if bs == 0 {
		goto a
	}
	I = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = jo
	jp = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = jp
	jq = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = jq
	jr = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = jr
	js = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = js
	ld = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ld
	jt = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[2])))
	ju = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[335])))
	jv = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[336])))
	bt = Fn279(m, b+48, b+512, jt, ju, jv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[337]))) = bt
	if bt == 0 {
		goto a
	}
	ao = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = jw
	le = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = le
	jx = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[2])))
	jy = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[111])))
	jz = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[339])))
	bu = Fn279(m, b+40, b+512, jx, jy, jz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[340]))) = bu
	if bu == 0 {
		goto a
	}
	N = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = jA
	jB = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = jB
	jC = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = jC
	jD = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = jD
	lf = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[342])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = lf
	jE = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[2])))
	jF = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[343])))
	jG = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[344])))
	bv = Fn279(m, b+32, b+512, jE, jF, jG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[345]))) = bv
	if bv == 0 {
		goto a
	}
	ap = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = jH
	lg = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = lg
	jI = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[2])))
	jJ = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[347])))
	jK = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[348])))
	bw = Fn279(m, b+24, b+512, jI, jJ, jK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[349]))) = bw
	if bw == 0 {
		goto a
	}
	k = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = jN
	jO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = jP
	jQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = jQ
	jR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = jR
	jS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = jS
	jT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = jT
	jU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = jU
	jV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = jV
	lh = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[350])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = lh
	jW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[2])))
	jX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[95])))
	jY = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[351])))
	bx = Fn279(m, b+16, b+512, jW, jX, jY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[352]))) = bx
	if bx == 0 {
		goto a
	}
	z = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = jZ
	j0 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = j0
	j1 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = j1
	j2 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = j2
	j3 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = j3
	j4 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = j4
	j5 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[2])))
	j7 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[357])))
	j8 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[358])))
	li = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[359])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = li
	by = Fn279(m, b+8, b+512, j6, j7, j8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[360]))) = by
	if by == 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bz {
		aq = 0
		goto b
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bA
	at = 0
	if bA == at {
		bD = at
		goto c
	}
	aq = at
b:
	m.G0 = b + 624
	return aq
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aq = bD
	goto b
a:
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		aq = av
		goto b
	}
	au = -1
	bC = bB + au
	*(*int32)(unsafe.Add(a, uint32(c))) = bC
	if bC != 0 {
		aq = au
		goto b
	}
	bD = au
	goto c
}
func Fn499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cH, jd, b, bJ, cI, cJ, dC, cK, dD, cL, je, jf, dE, jg, bK, dF int32
	var cM, dG, jh, dH, ji, dI, cN, dJ, jj, dK, jk, dL, cO, dM, jl, dN int32
	var jm, dO, cP, dP, jn, dQ, jo, dR, cQ, dS, jp, dT, jq, dU, cR, jr int32
	var bL, js, jt, ju, bM, dV, dW, bN, dX, cS, cT, dY, jv, bO, dZ, d0 int32
	var jw, d1, jx, jy, jz, af, jA, d2, d3, jB, d4, jC, jD, d5, cU, jE int32
	var jF, aU, jG, B, cV, cW, cX, cY, I, d6, c, jH, cZ, jI, aV, d7 int32
	var ag, jJ, d8, d9, ea, jK, jL, jM, bP, eb, ec, bQ, ed, ee, bR, ef int32
	var eg, bS, eh, ei, bT, ej, ek, bU, el, em, en, eo, jN, jO, jP, ep int32
	var p, jQ, jR, c0, c1, eq, er, es, et, ah, aW, eu, ev, ew, aX, ex int32
	var ey, ez, eA, eB, jS, ai, eC, eD, eE, jT, c2, jU, aY, eF, eG, jV int32
	var jW, jX, eH, q, jY, jZ, c3, c4, eI, eJ, eK, eL, aj, aZ, eM, eN int32
	var eO, f, eP, eQ, eR, eS, ak, j0, j1, j2, j3, eT, eU, eV, eW, j4 int32
	var eX, j5, c5, j6, a0, eY, eZ, j7, j8, j9, e0, r, ka, kb, c6, c7 int32
	var e1, e2, e3, e4, al, a1, e5, e6, e7, e8, e9, fa, fb, fc, kc, c8 int32
	var kd, a2, fd, fe, ke, kf, kg, ff, s, kh, ki, c9, da, fg, fh, fi int32
	var fj, am, a3, fk, fl, fm, fn, fo, fp, fq, fr, h, fs, kj, db, kk int32
	var a4, ft, fu, kl, km, kn, fv, n, ko, fw, kp, fx, kq, kr, J, ks int32
	var kt, dc, dd, fy, fz, fA, fB, K, fC, fD, an, ku, L, fE, d, fF int32
	var fG, fH, fI, fJ, fK, fL, fM, de, fN, fO, fP, ao, fQ, fR, fS, j int32
	var kv, kw, fT, fU, fV, N, kx, df, bV, fW, C, fX, fY, fZ, f0, ap int32
	var f1, f2, f3, ky, dg, kz, a5, f4, f5, kA, kB, kC, f6, k, kD, kE int32
	var kF, kG, f7, f8, f9, kH, ga, kI, gb, kJ, kK, O, gc, dh, gd, ge int32
	var gf, gg, gh, gi, l, kL, kM, gj, gk, gl, kN, di, bW, gm, D, gn int32
	var gp, gq, gr, kO, dj, gs, kP, kQ, E, aq, gt, kR, kS, dk, dl, gu int32
	var gv, gw, gx, P, gy, gz, ar, kT, Q, gA, e, gB, gC, gD, gE, gF int32
	var gG, gH, gI, gJ, gK, bX, gL, gM, gN, gO, bY, gP, kU, dm, kV, a6 int32
	var gQ, gR, kW, kX, kY, gS, o, kZ, gT, k0, gU, k1, k2, t, k3, gV int32
	var k4, gW, k5, k6, F, gX, gY, k7, gZ, k8, g0, k9, la, R, lb, lc int32
	var dn, do, g1, g2, g3, g4, as, g5, g6, S, ld, T, g7, i, g8, g9 int32
	var ha, hb, hc, hd, he, hf, hg, hh, hi, hj, a7, hk, hl, hm, hn, ho int32
	var hp, hq, le, dp, lf, a8, hr, hs, lg, lh, li, ht, g, hu, lj, dq int32
	var lk, a9, hv, hw, ll, lm, ln, hx, u, lo, lp, dr, ds, hy, hz, hA int32
	var hB, hC, at, ba, hD, hE, G, hF, hG, hH, hI, hJ, bZ, lq, lr, U int32
	var hK, hL, dt, ls, hM, lt, hN, lu, lv, V, hO, lw, lx, du, dv, hP int32
	var hQ, hR, hS, hT, b0, hU, au, ly, W, hV, b1, hW, hX, hY, hZ, h0 int32
	var h1, h2, h3, h4, h5, bb, h6, h7, h8, h9, ia, b2, b3, b4, b5, b6 int32
	var b7, b8, b9, ca, ib, ic, id, ie, ig, ih, ii, ij, dw, cb, cc, cd int32
	var ik, il, im, in, io, ip, av, iq, aw, ax, ay, az, aA, aB, aC, aD int32
	var aE, dx, ir, is, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, bc, bd int32
	var be, bf, bg, bh, bi, bj, bk, bl, it, iu, bm, bn, bo, bp, bq, br int32
	var bs, bt, bu, ce, cf, cg, ch, ci, cj, ck, cl, cm, iv, iw, bv, bw int32
	var bx, by, bz, bA, bB, bC, cn, co, cp, cq, cr, cs, ct, cu, ix, iy int32
	var X, bD, Y, bE, bF, bG, bH, iz, iA, iB, iC, aP, aQ, aR, aS, aT int32
	var iD, iE, cv, cw, cx, cy, iF, iG, dy, dz, dA, iH, iI, iJ, iK, iL int32
	var cz, v, w, x, y, z, A, iM, Z, aa, ab, ac, ad, ae, iN, iO int32
	var iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, H, cA, iZ, i0, cB, i1 int32
	var i2, cC, i3, i4, cD, i5, i6, cE, i7, i8, cF, i9, ja, cG, jb, jc int32
	var bI int32
	var dB, lz, lA, lB, lC int64
	_, _, _ = ju, jJ, jM
	cH = 0
	jd = m.G0
	b = jd - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cH
	dB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dB
	bJ = m.G1
	lz = *(*int64)(unsafe.Add(a, uint32(bJ)+uint32(_consts[361])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(bJ)+uint32(_consts[362])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(bJ)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(bJ)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = lC
	if l3 == cH {
		goto V
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cI < 0 {
		goto j
	}
	if cI == 0 {
		goto V
	}
	switch l2 {
	case 0:
		goto W
	case 1:
		goto X
	case 2:
		goto bf
	default:
	}
bg:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ag + 70984
	jJ = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto bh
	}
	d8 = ag + 7868
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d8
	if l2 < 1 {
		goto bj
	}
	d9 = 2
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d9
	if l2 < 1 {
		goto bl
	}
	ea = ag + 29262
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ea
	jK = m.G16
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	jM = m.Env.PyErr_Format(m, jL, ag+106450, b)
	a = m.M
d:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bP == 0 {
		goto k
	}
	eb = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < eb {
		goto k
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = ec
	if ec != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
k:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bQ == 0 {
		goto l
	}
	ed = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ed {
		goto l
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ee
	if ee != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
l:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bR == 0 {
		goto m
	}
	ef = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ef {
		goto m
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = eg
	if eg != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
m:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bS == 0 {
		goto n
	}
	eh = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < eh {
		goto n
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = ei
	if ei != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
n:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bT == 0 {
		goto o
	}
	ej = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ej {
		goto o
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = ek
	if ek != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
o:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bU == 0 {
		goto p
	}
	el = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < el {
		goto p
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = em
	if em != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
p:
	en = m.G1
	Fn277(m, en+70980, 822, en+2009)
	a = m.M
	bI = 0
e:
	m.G0 = b + 144
	return bI
b:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cA == 0 {
		goto q
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < iZ {
		goto q
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = i0
	if i0 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
q:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cB == 0 {
		goto r
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < i1 {
		goto r
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = i2
	if i2 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
r:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cC == 0 {
		goto s
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < i3 {
		goto s
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = i4
	if i4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
s:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cD == 0 {
		goto t
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < i5 {
		goto t
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = i6
	if i6 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
t:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cE == 0 {
		goto u
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < i7 {
		goto u
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = i8
	if i8 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
u:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cF == 0 {
		goto v
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < i9 {
		goto v
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = ja
	if ja != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
v:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cG == 0 {
		bI = H
		goto e
	}
	jb = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < jb {
		bI = H
		goto e
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = jc
	if jc != 0 {
		bI = H
		goto e
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
	bI = H
	goto e
f:
	iN = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < iN {
		goto Y
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = iO
	if iO != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
Y:
	if aa == 0 {
		goto w
	}
	iP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < iP {
		goto w
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = iQ
	if iQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
w:
	if ad == 0 {
		goto x
	}
	iR = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < iR {
		goto x
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = iS
	if iS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
x:
	if ae == 0 {
		goto y
	}
	iT = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < iT {
		goto y
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = iU
	if iU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
y:
	if ac == 0 {
		goto z
	}
	iV = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iV {
		goto z
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = iW
	if iW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
z:
	if ab == 0 {
		H = Z
		goto b
	}
	iX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < iX {
		H = Z
		goto b
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = iY
	if iY != 0 {
		H = Z
		goto b
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	H = Z
	goto b
a:
	iM = m.G1
	Fn277(m, iM+70980, v, iM+2009)
	a = m.M
	Z = 0
	aa = w
	ab = x
	ac = y
	ad = z
	ae = A
	goto f
Z:
	cz = 0
	v = 826
	w = cz
	x = iL
	y = cz
	z = cz
	A = cz
	goto a
aa:
	iL = 0
	goto Z
ab:
	iK = 0
	v = iH
	w = f
	x = iI
	y = iJ
	z = iK
	A = iK
	goto a
ac:
	j4 = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[366])))
	if eW == 0 {
		goto bn
	}
	j5 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[307])))
	j6 = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, eX, c5, j6)
	a = m.M
	if a0 == 0 {
		goto bo
	}
	eY = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eY {
		r = a0
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = eY + 1
	r = a0
ad:
	ka = *(*int32)(unsafe.Add(a, uint32(r)+4))
	kb = m.G32
	if ka == kb {
		goto bp
	}
	al = 0
	a1 = r
	e5 = b + 100
	e6 = -2147483647
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	e7 = 0
	e8 = Fn261(m, a1, e5, e6, e7)
	a = m.M
	if al == e7 {
		goto A
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < e9 {
		goto A
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fa
	if fa != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
A:
	fb = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fb {
		goto ae
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fc
	if fc != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
ae:
	if e8 != 0 {
		h = e8
		goto af
	}
	dy = 0
ag:
	dz = 828
	dA = dy
ah:
	iH = dz
	iI = dA
	iJ = 0
	goto ab
g:
	eV = m.G1
	Fn277(m, eV+70980, 825, eV+2009)
	a = m.M
	H = 0
	goto b
B:
	jQ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	jR = m.G32
	if jQ == jR {
		goto br
	}
	ah = 0
	aW = p
	eu = b + 100
	ev = -2147483647
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ah
	ew = 0
	aX = Fn261(m, aW, eu, ev, ew)
	a = m.M
	if ah == ew {
		goto C
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ex {
		goto C
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ey
	if ey != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
C:
	ez = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ez {
		goto ai
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eA
	if eA != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ai:
	if aX == 0 {
		goto g
	}
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aX
	jS = m.G9
	ai = Fn261(m, jS, b+100, -2147483647, eB)
	a = m.M
	eC = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eC {
		goto aj
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eD
	if eD != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aj:
	if ai == 0 {
		goto g
	}
	eE = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[366])))
	c2 = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[277])))
	jU = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, jT, c2, jU)
	a = m.M
	if aY == 0 {
		goto bt
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eF {
		q = aY
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = eF + 1
	q = aY
ak:
	jY = *(*int32)(unsafe.Add(a, uint32(q)+4))
	jZ = m.G32
	if jY == jZ {
		goto bu
	}
	aj = 0
	aZ = q
	eM = b + 100
	eN = -2147483647
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aj
	eO = 0
	f = Fn261(m, aZ, eM, eN, eO)
	a = m.M
	if aj == eO {
		goto D
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eP {
		goto D
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eQ
	if eQ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
D:
	eR = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eR {
		goto al
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eS
	if eS != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
al:
	ak = 0
	if f == ak {
		iL = ak
		goto Z
	}
	j0 = m.G26
	if B == j0 {
		goto am
	}
	j1 = m.G14
	if B == j1 {
		goto am
	}
	j2 = m.G5
	if B != j2 {
		goto bw
	}
am:
	j3 = m.G26
	eW = base.B2i32(B == j3)
	goto ac
bx:
	eo = m.Env.PyErr_Occurred(m)
	a = m.M
	if eo == 0 {
		goto by
	}
	jN = m.G20
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	jP = m.Env.PyErr_GivenExceptionMatches(m, eo, jO)
	a = m.M
	if jP == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
by:
	ep = Fn278(m, cZ)
	a = m.M
	if ep == 0 {
		goto g
	}
	p = ep
	goto B
E:
	d6 = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	jH = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[366])))
	cZ = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[58])))
	jI = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	aV = m.Env.X_PyDict_GetItem_KnownHash(m, jH, cZ, jI)
	a = m.M
	if aV == 0 {
		goto bx
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < d7 {
		p = aV
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = d7 + 1
	p = aV
	goto B
V:
	switch l2 + -1 {
	case 0:
		cS = cH
		goto an
	case 1:
		goto bz
	default:
		goto bg
	}
j:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bM == 0 {
		goto d
	}
	dV = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < dV {
		goto d
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = dW
	if dW != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	goto d
W:
	cL = 0
	je = m.G1
	jf = Fn411(m, l3, l1+l2<<2, b+96, cL, b+64, l2, cI, je+70984, cL)
	a = m.M
	if jf < cL {
		goto j
	}
	dE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dE != 0 {
		cM = dE
		goto bA
	}
	jg = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[365])))
	dF = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < dF {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = dF + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bK
	cM = bK
bA:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dG != 0 {
		cN = dG
		goto bC
	}
	jh = m.G5
	dH = *(*int32)(unsafe.Add(a, uint32(jh)))
	if 1073741823 < dH {
		goto bD
	}
	ji = m.G5
	*(*int32)(unsafe.Add(a, uint32(ji))) = dH + 1
bD:
	dI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dI
	cN = dI
bC:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dJ != 0 {
		cO = dJ
		goto bE
	}
	jj = m.G14
	dK = *(*int32)(unsafe.Add(a, uint32(jj)))
	if 1073741823 < dK {
		goto bF
	}
	jk = m.G14
	*(*int32)(unsafe.Add(a, uint32(jk))) = dK + 1
bF:
	dL = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dL
	cO = dL
bE:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dM != 0 {
		cP = dM
		goto bG
	}
	jl = m.G14
	dN = *(*int32)(unsafe.Add(a, uint32(jl)))
	if 1073741823 < dN {
		goto bH
	}
	jm = m.G14
	*(*int32)(unsafe.Add(a, uint32(jm))) = dN + 1
bH:
	dO = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dO
	cP = dO
bG:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if dP != 0 {
		cQ = dP
		goto bI
	}
	jn = m.G14
	dQ = *(*int32)(unsafe.Add(a, uint32(jn)))
	if 1073741823 < dQ {
		goto bJ
	}
	jo = m.G14
	*(*int32)(unsafe.Add(a, uint32(jo))) = dQ + 1
bJ:
	dR = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dR
	cQ = dR
bI:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dS != 0 {
		cR = dS
		goto bK
	}
	jp = m.G14
	dT = *(*int32)(unsafe.Add(a, uint32(jp)))
	if 1073741823 < dT {
		goto bL
	}
	jq = m.G14
	*(*int32)(unsafe.Add(a, uint32(jq))) = dT + 1
bL:
	dU = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dU
	cR = dU
bK:
	if l2 != 0 {
		B = cR
		cV = cM
		cW = cN
		cX = cO
		cY = cP
		I = cQ
		goto E
	}
	jr = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if jr != 0 {
		B = cR
		cV = cM
		cW = cN
		cX = cO
		cY = cP
		I = cQ
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	bL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bL + 70984
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bL + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bL + 107070
	js = m.G16
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	ju = m.Env.PyErr_Format(m, jt, bL+106450, b+32)
	a = m.M
	goto j
X:
	cK = *(*int32)(unsafe.Add(a, uint32(l1)))
	dD = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < dD {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = dD + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cK
	goto W
bf:
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < dC {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = dC + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cJ
	goto X
an:
	cT = *(*int32)(unsafe.Add(a, uint32(l1)))
	dY = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < dY {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = dY + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cT
	if cS != 0 {
		d0 = cS
		goto bP
	}
	jv = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[365])))
	dZ = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < dZ {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = dZ + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bO
	d0 = bO
bP:
	jw = m.G5
	d1 = *(*int32)(unsafe.Add(a, uint32(jw)))
	if 1073741823 < d1 {
		goto bR
	}
	jx = m.G5
	*(*int32)(unsafe.Add(a, uint32(jx))) = d1 + 1
bR:
	jy = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jy
	jz = m.G14
	af = *(*int32)(unsafe.Add(a, uint32(jz)))
	if af < 1073741824 {
		goto bS
	}
	jA = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = jA
bT:
	d3 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d3
	jB = *(*int32)(unsafe.Add(a, uint32(d3)))
	cU = jB
bU:
	jE = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jE
	if 1073741823 < cU {
		goto ao
	}
	jF = m.G14
	*(*int32)(unsafe.Add(a, uint32(jF))) = cU + 1
ao:
	aU = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aU
	jG = m.G5
	B = aU
	cV = d0
	cW = jG
	cX = aU
	cY = aU
	I = aU
	goto E
bz:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < dX {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = dX + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bN
	cS = bN
	goto an
bW:
	d4 = m.G14
	*(*int32)(unsafe.Add(a, uint32(d4))) = af + 2
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d4
	if af < 1073741822 {
		goto bX
	}
	jC = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jC
	goto ao
bS:
	d2 = m.G14
	*(*int32)(unsafe.Add(a, uint32(d2))) = af + 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d2
	if af != 1073741823 {
		goto bW
	}
	goto bT
bX:
	jD = m.G14
	d5 = af + 3
	*(*int32)(unsafe.Add(a, uint32(jD))) = d5
	cU = d5
	goto bU
bh:
	d8 = ag + 8549
	goto bi
bj:
	d9 = 1
	goto bk
bl:
	ea = ag + 107070
	goto bm
br:
	c0 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	eq = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < eq {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = eq + 1
bY:
	er = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < er {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = er + 1
bZ:
	es = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < es {
		goto ap
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = et
	if et != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ap:
	ah = c1
	aW = c0
	eu = b + 96
	ev = 2
	goto bs
bt:
	eG = m.Env.PyErr_Occurred(m)
	a = m.M
	if eG == 0 {
		goto b0
	}
	jV = m.G20
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	jX = m.Env.PyErr_GivenExceptionMatches(m, eG, jW)
	a = m.M
	if jX == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b0:
	eH = Fn278(m, c2)
	a = m.M
	if eH == 0 {
		goto aa
	}
	q = eH
	goto ak
bu:
	c3 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	eI = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < eI {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = eI + 1
b1:
	eJ = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < eJ {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = eJ + 1
b2:
	eK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eK {
		goto aq
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eL
	if eL != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aq:
	aj = c4
	aZ = c3
	eM = b + 96
	eN = 2
	goto bv
bw:
	eT = 0
	eU = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if eT <= eU {
		eW = eU
		goto ac
	}
	iH = 827
	iI = 0
	iJ = eT
	goto ab
ar:
	dz = 830
	dA = ak
	goto ah
af:
	fs = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[366])))
	db = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[296])))
	kk = *(*int32)(unsafe.Add(a, uint32(db)+12))
	a4 = m.Env.X_PyDict_GetItem_KnownHash(m, kj, db, kk)
	a = m.M
	if a4 == 0 {
		goto b3
	}
	ft = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ft {
		n = a4
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = ft + 1
	n = a4
as:
	ko = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[367])))
	kp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(kp)+72))
	if fx == 0 {
		goto b4
	}
	kq = m.T0[fx].(func(*base.Module, int32, int32) int32)(m, c, fw)
	a = m.M
	J = kq
b5:
	if J != 0 {
		goto b6
	}
	fY = 831
	fZ = n
	f0 = 0
b7:
	ap = 0
	ce = ap
	cf = fY
	cg = ap
	ch = ap
	ci = ap
	cj = ap
	ck = fZ
	cl = f0
	cm = ap
b8:
	iv = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < iv {
		bv = ce
		bw = cf
		bx = cg
		by = ch
		bz = ci
		bA = cj
		bB = cl
		bC = cm
		goto F
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = iw
	if iw != 0 {
		bv = ce
		bw = cf
		bx = cg
		by = ch
		bz = ci
		bA = cj
		bB = cl
		bC = cm
		goto F
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
	bv = ce
	bw = cf
	bx = cg
	by = ch
	bz = ci
	bA = cj
	bB = cl
	bC = cm
F:
	if bA == 0 {
		X = bv
		bD = bw
		Y = bx
		bE = by
		bF = bz
		bG = bB
		bH = bC
		goto G
	}
	cn = bv
	co = bw
	cp = bx
	cq = by
	cr = bz
	cs = bA
	ct = bB
	cu = bC
b9:
	ix = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < ix {
		X = cn
		bD = co
		Y = cp
		bE = cq
		bF = cr
		bG = ct
		bH = cu
		goto G
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = iy
	if iy != 0 {
		X = cn
		bD = co
		Y = cp
		bE = cq
		bF = cr
		bG = ct
		bH = cu
		goto G
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
	X = cn
	bD = co
	Y = cp
	bE = cq
	bF = cr
	bG = ct
	bH = cu
G:
	if X == 0 {
		goto H
	}
	iz = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < iz {
		goto H
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = iA
	if iA != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
H:
	if Y == 0 {
		goto I
	}
	iB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < iB {
		goto I
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = iC
	if iC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
I:
	if bH == 0 {
		cv = bD
		cw = bE
		cx = bF
		cy = bG
		goto J
	}
	aP = bD
	aQ = bE
	aR = bF
	aS = bG
	aT = bH
K:
	iD = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < iD {
		cv = aP
		cw = aQ
		cx = aR
		cy = aS
		goto J
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = iE
	if iE != 0 {
		cv = aP
		cw = aQ
		cx = aR
		cy = aS
		goto J
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	cv = aP
	cw = aQ
	cx = aR
	cy = aS
J:
	iF = m.G1
	Fn277(m, iF+70980, cv, iF+2009)
	a = m.M
	Z = 0
	aa = f
	ab = cw
	ac = cx
	ad = h
	ae = cy
	goto f
bn:
	kc = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[301])))
	kd = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, eX, c8, kd)
	a = m.M
	if a2 == 0 {
		goto ca
	}
	fd = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fd {
		s = a2
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = fd + 1
	s = a2
at:
	kh = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ki = m.G32
	if kh == ki {
		goto cb
	}
	am = 0
	a3 = s
	fk = b + 100
	fl = -2147483647
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = am
	fm = 0
	fn = Fn261(m, a3, fk, fl, fm)
	a = m.M
	if am == fm {
		goto L
	}
	fo = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fo {
		goto L
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fp
	if fp != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
L:
	fq = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fq {
		goto au
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fr
	if fr != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
au:
	if fn != 0 {
		h = fn
		goto af
	}
	dz = 830
	dA = 0
	goto ah
bo:
	eZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eZ == 0 {
		goto cd
	}
	j7 = m.G20
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = m.Env.PyErr_GivenExceptionMatches(m, eZ, j8)
	a = m.M
	if j9 == 0 {
		dy = ak
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cd:
	e0 = Fn278(m, c5)
	a = m.M
	if e0 == 0 {
		dy = ak
		goto ag
	}
	r = e0
	goto ad
bp:
	c6 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	e1 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < e1 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = e1 + 1
ce:
	e2 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < e2 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = e2 + 1
cf:
	e3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < e3 {
		goto av
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = e4
	if e4 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
av:
	al = c7
	a1 = c6
	e5 = b + 96
	e6 = 2
	goto bq
ca:
	fe = m.Env.PyErr_Occurred(m)
	a = m.M
	if fe == 0 {
		goto cg
	}
	ke = m.G20
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	kg = m.Env.PyErr_GivenExceptionMatches(m, fe, kf)
	a = m.M
	if kg == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cg:
	ff = Fn278(m, c8)
	a = m.M
	if ff == 0 {
		goto ar
	}
	s = ff
	goto at
cb:
	c9 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	da = *(*int32)(unsafe.Add(a, uint32(s)+12))
	fg = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < fg {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = fg + 1
ch:
	fh = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < fh {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = fh + 1
ci:
	fi = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fi {
		goto aw
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fj
	if fj != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aw:
	am = da
	a3 = c9
	fk = b + 96
	fl = 2
	goto cc
ax:
	iG = 0
	v = 831
	w = f
	x = ak
	y = iG
	z = h
	A = iG
	goto a
b3:
	fu = m.Env.PyErr_Occurred(m)
	a = m.M
	if fu == 0 {
		goto cj
	}
	kl = m.G20
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	kn = m.Env.PyErr_GivenExceptionMatches(m, fu, km)
	a = m.M
	if kn == 0 {
		goto ax
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cj:
	fv = Fn278(m, db)
	a = m.M
	if fv == 0 {
		goto ax
	}
	n = fv
	goto as
b4:
	kr = m.Env.PyObject_GetAttr(m, c, fw)
	a = m.M
	J = kr
	goto b5
h:
	if bs == 0 {
		bv = bm
		bw = bn
		bx = bo
		by = bp
		bz = bq
		bA = br
		bB = bt
		bC = bu
		goto F
	}
	ce = bm
	cf = bn
	cg = bo
	ch = bp
	ci = bq
	cj = br
	ck = bs
	cl = bt
	cm = bu
	goto b8
M:
	it = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < it {
		bm = bd
		bn = be
		bo = bf
		bp = bg
		bq = bh
		br = bi
		bs = bj
		bt = bk
		bu = bl
		goto h
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = iu
	if iu != 0 {
		bm = bd
		bn = be
		bo = bf
		bp = bg
		bq = bh
		br = bi
		bs = bj
		bt = bk
		bu = bl
		goto h
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	bm = bd
	bn = be
	bo = bf
	bp = bg
	bq = bh
	br = bi
	bs = bj
	bt = bk
	bu = bl
	goto h
c:
	if aF == 0 {
		bm = aG
		bn = aH
		bo = aI
		bp = aJ
		bq = aK
		br = aL
		bs = aM
		bt = aN
		bu = aO
		goto h
	}
	bc = aF
	bd = aG
	be = aH
	bf = aI
	bg = aJ
	bh = aK
	bi = aL
	bj = aM
	bk = aN
	bl = aO
	goto M
i:
	dx = 0
	ir = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ir {
		aF = ax
		aG = ay
		aH = az
		aI = aA
		aJ = aB
		aK = aC
		aL = aD
		aM = dx
		aN = d
		aO = aE
		goto c
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = is
	if is != 0 {
		aF = ax
		aG = ay
		aH = az
		aI = aA
		aJ = aB
		aK = aC
		aL = aD
		aM = dx
		aN = d
		aO = aE
		goto c
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	aF = ax
	aG = ay
	aH = az
	aI = aA
	aJ = aB
	aK = aC
	aL = aD
	aM = dx
	aN = d
	aO = aE
	goto c
ck:
	f1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < f1 {
		goto ay
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = f2
	if f2 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ay:
	f3 = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[366])))
	dg = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[368])))
	kz = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, ky, dg, kz)
	a = m.M
	if a5 == 0 {
		goto cl
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < f4 {
		k = a5
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = f4 + 1
	k = a5
az:
	kD = m.G26
	if I == kD {
		goto aA
	}
	kE = m.G14
	if I == kE {
		goto aA
	}
	kF = m.G5
	if I != kF {
		goto cm
	}
aA:
	kG = m.G26
	f9 = base.B2i32(I == kG)
cn:
	if f9 == 0 {
		goto co
	}
	kH = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[367])))
	kI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(kI)+72))
	if gb == 0 {
		goto cp
	}
	kJ = m.T0[gb].(func(*base.Module, int32, int32) int32)(m, c, ga)
	a = m.M
	O = kJ
cq:
	if O != 0 {
		goto cr
	}
	gc = 0
	cb = 835
	cc = gc
	cd = gc
N:
	ik = 0
	il = cb
	im = cc
	in = cd
cs:
	io = 0
	cn = ik
	co = il
	cp = im
	cq = io
	cr = io
	cs = k
	ct = d
	cu = in
	goto b9
b6:
	ks = *(*int32)(unsafe.Add(a, uint32(n)+4))
	kt = m.G32
	if ks == kt {
		goto ct
	}
	K = 0
	fC = b + 100
	fD = -2147483647
	an = n
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	ku = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[369])))
	if L == 0 {
		fN = K
		fO = J
		fP = an
		goto cv
	}
	fE = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fE {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = fE + 1
cw:
	d = m.Env.PyObject_Vectorcall(m, an, fC, fD, L)
	a = m.M
	if K == 0 {
		goto O
	}
	fF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fF {
		goto O
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fG
	if fG != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
O:
	fH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fH {
		goto aB
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fI
	if fI != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aB:
	fJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fJ {
		goto aC
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fK
	if fK != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aC:
	fL = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fL {
		goto aD
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fM
	if fM != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aD:
	if d != 0 {
		goto cx
	}
	de = 0
	fN = de
	fO = de
	fP = de
cv:
	ao = 0
	aF = fN
	aG = fO
	aH = 831
	aI = ao
	aJ = ao
	aK = ao
	aL = ao
	aM = fP
	aN = ao
	aO = ao
	goto c
ct:
	dc = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(n)+12))
	fy = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < fy {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = fy + 1
cy:
	fz = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < fz {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = fz + 1
cz:
	fA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fA {
		goto aE
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fB
	if fB != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aE:
	K = dd
	fC = b + 96
	fD = 2
	an = dc
	goto cu
cx:
	fQ = 0
	fR = 832
	fS = m.Env.PyObject_Size(m, d)
	a = m.M
	if fS == -1 {
		v = fR
		w = f
		x = fQ
		y = 0
		z = h
		A = d
		goto a
	}
	j = m.Env.PyLong_FromSsize_t(m, fS)
	a = m.M
	if j == 0 {
		v = fR
		w = f
		x = fQ
		y = 0
		z = h
		A = d
		goto a
	}
	kv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	kw = m.G33
	if kv != kw {
		goto cA
	}
	fT = *(*int32)(unsafe.Add(a, uint32(j)))
	if fT <= 1073741823 {
		goto cB
	}
	C = j
P:
	fX = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if fX != -1 {
		goto ck
	}
	fY = 832
	fZ = C
	f0 = d
	goto b7
aF:
	if 1073741823 < df {
		C = bV
		goto P
	}
	fW = df + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fW
	if fW != 0 {
		C = bV
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	C = bV
	goto P
cA:
	fV = m.Env.PyObject_Str(m, j)
	a = m.M
	if fV != 0 {
		goto cC
	}
	N = 0
	aw = j
	ax = N
	ay = N
	az = 832
	aA = N
	aB = N
	aC = N
	aD = N
	aE = N
	goto i
cB:
	fU = fT + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = fU
	df = fU
	bV = j
	goto aF
cC:
	kx = *(*int32)(unsafe.Add(a, uint32(j)))
	df = kx
	bV = fV
	goto aF
aG:
	iq = 0
	v = 833
	w = f
	x = iq
	y = iq
	z = h
	A = d
	goto a
cl:
	f5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f5 == 0 {
		goto cD
	}
	kA = m.G20
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = m.Env.PyErr_GivenExceptionMatches(m, f5, kB)
	a = m.M
	if kC == 0 {
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cD:
	f6 = Fn278(m, dg)
	a = m.M
	if f6 == 0 {
		goto aG
	}
	k = f6
	goto az
aH:
	av = 0
	bc = ip
	bd = av
	be = 835
	bf = av
	bg = av
	bh = av
	bi = k
	bj = av
	bk = d
	bl = av
	goto M
cm:
	f7 = 0
	f8 = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	if f7 <= f8 {
		f9 = f8
		goto cn
	}
	cb = 835
	cc = 0
	cd = f7
	goto N
aI:
	cb = gg
	cc = 0
	cd = gf
	goto N
Q:
	aq = m.Env.PyLong_FromSsize_t(m, fX+4)
	a = m.M
	if aq != 0 {
		goto cE
	}
	gt = 0
	ik = E
	il = 836
	im = gt
	in = gt
	goto cs
co:
	kO = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[370])))
	gs = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < gs {
		E = dj
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = gs + 1
	kP = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[370])))
	E = kQ
	goto Q
cp:
	kK = m.Env.PyObject_GetAttr(m, c, ga)
	a = m.M
	O = kK
	goto cq
cr:
	dh = m.Env.PyObject_Size(m, O)
	a = m.M
	if dh == -1 {
		ip = O
		goto aH
	}
	gd = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gd {
		goto aJ
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ge
	if ge != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aJ:
	gf = 0
	gg = 835
	gh = 10001
	if gh < dh {
		goto cF
	}
	gi = gh
cG:
	l = m.Env.PyLong_FromSsize_t(m, gi+-2)
	a = m.M
	if l == 0 {
		goto aI
	}
	kL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	kM = m.G33
	if kL != kM {
		goto cH
	}
	gj = *(*int32)(unsafe.Add(a, uint32(l)))
	if gj <= 1073741823 {
		goto cI
	}
	D = l
R:
	gn = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if gn == -1 {
		cb = gg
		cc = D
		cd = gf
		goto N
	}
	gp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gp {
		goto aK
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gq
	if gq != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aK:
	gr = m.Env.PyLong_FromSsize_t(m, gn)
	a = m.M
	if gr == 0 {
		goto aI
	}
	E = gr
	goto Q
cF:
	gi = dh
	goto cG
aL:
	if 1073741823 < di {
		D = bW
		goto R
	}
	gm = di + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gm
	if gm != 0 {
		D = bW
		goto R
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	D = bW
	goto R
cH:
	gl = m.Env.PyObject_Str(m, l)
	a = m.M
	if gl == 0 {
		ip = l
		goto aH
	}
	kN = *(*int32)(unsafe.Add(a, uint32(l)))
	di = kN
	bW = gl
	goto aL
cI:
	gk = gj + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = gk
	di = gk
	bW = l
	goto aL
cE:
	kR = *(*int32)(unsafe.Add(a, uint32(k)+4))
	kS = m.G32
	if kR == kS {
		goto cJ
	}
	P = 0
	gy = -2147483648
	gz = b + 96 | 4
	ar = k
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	kT = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[371])))
	if Q == 0 {
		gL = P
		gM = E
		gN = aq
		gO = ar
		goto cL
	}
	gA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gA {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = gA + 1
cM:
	e = m.Env.PyObject_Vectorcall(m, ar, gz, gy, Q)
	a = m.M
	if P == 0 {
		goto S
	}
	gB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gB {
		goto S
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gC
	if gC != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
S:
	gD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gD {
		goto aM
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gE
	if gE != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aM:
	gF = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gF {
		goto aN
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gG
	if gG != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aN:
	gH = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gH {
		goto aO
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gI
	if gI != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aO:
	gJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gJ {
		goto aP
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gK
	if gK != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aP:
	if e != 0 {
		goto cN
	}
	bX = 0
	gL = bX
	gM = bX
	gN = bX
	gO = bX
cL:
	bY = 0
	b2 = gL
	b3 = bY
	b4 = gM
	b5 = 833
	b6 = gN
	b7 = bY
	b8 = bY
	b9 = gO
	ca = bY
aQ:
	if b2 != 0 {
		aw = b2
		ax = b3
		ay = b4
		az = b5
		aA = b6
		aB = b7
		aC = b8
		aD = b9
		aE = ca
		goto i
	}
	aF = b3
	aG = b4
	aH = b5
	aI = b6
	aJ = b7
	aK = b8
	aL = b9
	aM = 0
	aN = d
	aO = ca
	goto c
cJ:
	dk = *(*int32)(unsafe.Add(a, uint32(k)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(k)+12))
	gu = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < gu {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = gu + 1
cO:
	gv = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < gv {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = gv + 1
cP:
	gw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gw {
		goto aR
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gx
	if gx != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aR:
	P = dl
	gy = 1
	gz = b + 96
	ar = dk
	goto cK
aS:
	v = 839
	w = f
	x = 0
	y = e
	z = h
	A = d
	goto a
aT:
	dw = 0
	bc = o
	bd = ih
	be = ii
	bf = ij
	bg = dw
	bh = e
	bi = dw
	bj = dw
	bk = d
	bl = 0
	goto M
cQ:
	ib = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ib {
		goto aU
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = ic
	if ic != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
aU:
	id = m.G5
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	if 1073741823 < ie {
		Z = id
		aa = f
		ab = i
		ac = e
		ad = h
		ae = d
		goto f
	}
	ig = m.G5
	*(*int32)(unsafe.Add(a, uint32(ig))) = ie + 1
	Z = ig
	aa = f
	ab = i
	ac = e
	ad = h
	ae = d
	goto f
cN:
	gP = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[366])))
	dm = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[372])))
	kV = *(*int32)(unsafe.Add(a, uint32(dm)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, kU, dm, kV)
	a = m.M
	if a6 == 0 {
		goto cR
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gQ {
		o = a6
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = gQ + 1
	o = a6
aV:
	kZ = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[221])))
	k0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(k0)+72))
	if gU == 0 {
		goto cS
	}
	k1 = m.T0[gU].(func(*base.Module, int32, int32) int32)(m, c, gT)
	a = m.M
	t = k1
cT:
	if t != 0 {
		goto cU
	}
	gX = 839
	gY = 0
cV:
	ih = 0
	ii = gX
	ij = gY
	goto aT
cR:
	gR = m.Env.PyErr_Occurred(m)
	a = m.M
	if gR == 0 {
		goto cW
	}
	kW = m.G20
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	kY = m.Env.PyErr_GivenExceptionMatches(m, gR, kX)
	a = m.M
	if kY == 0 {
		goto aS
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cW:
	gS = Fn278(m, dm)
	a = m.M
	if gS == 0 {
		goto aS
	}
	o = gS
	goto aV
cS:
	k2 = m.Env.PyObject_GetAttr(m, c, gT)
	a = m.M
	t = k2
	goto cT
cX:
	k7 = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[373])))
	k8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(k8)+72))
	if g0 == 0 {
		goto cY
	}
	k9 = m.T0[g0].(func(*base.Module, int32, int32) int32)(m, c, gZ)
	a = m.M
	R = k9
cZ:
	if R != 0 {
		goto c0
	}
	ih = F
	ii = 841
	ij = t
	goto aT
cU:
	k3 = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[374])))
	k4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gW = *(*int32)(unsafe.Add(a, uint32(k4)+72))
	if gW == 0 {
		goto c1
	}
	k5 = m.T0[gW].(func(*base.Module, int32, int32) int32)(m, c, gV)
	a = m.M
	F = k5
c2:
	if F != 0 {
		goto cX
	}
	gX = 840
	gY = t
	goto cV
c1:
	k6 = m.Env.PyObject_GetAttr(m, c, gV)
	a = m.M
	F = k6
	goto c2
cY:
	la = m.Env.PyObject_GetAttr(m, c, gZ)
	a = m.M
	R = la
	goto cZ
c0:
	lb = *(*int32)(unsafe.Add(a, uint32(o)+4))
	lc = m.G32
	if lb == lc {
		goto c3
	}
	as = o
	g5 = -2147483648
	g6 = b + 96 | 4
	S = 0
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = S
	ld = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[375])))
	if T == 0 {
		hk = R
		hl = as
		hm = F
		hn = t
		ho = S
		goto c5
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < g7 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = g7 + 1
c6:
	i = m.Env.PyObject_Vectorcall(m, as, g6, g5, T)
	a = m.M
	if S == 0 {
		goto T
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < g8 {
		goto T
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = g9
	if g9 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
T:
	ha = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ha {
		goto aW
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hb
	if hb != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aW:
	hc = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hc {
		goto aX
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hd
	if hd != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aX:
	he = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < he {
		goto aY
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hf
	if hf != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aY:
	hg = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hg {
		goto aZ
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hh
	if hh != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aZ:
	hi = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hi {
		goto a0
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hj
	if hj != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
a0:
	if i != 0 {
		goto c7
	}
	a7 = 0
	hk = a7
	hl = a7
	hm = a7
	hn = a7
	ho = a7
c5:
	hp = 0
	b2 = hk
	b3 = hl
	b4 = hm
	b5 = 839
	b6 = hn
	b7 = hp
	b8 = e
	b9 = ho
	ca = hp
	goto aQ
c3:
	dn = *(*int32)(unsafe.Add(a, uint32(o)+8))
	do = *(*int32)(unsafe.Add(a, uint32(o)+12))
	g1 = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < g1 {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = g1 + 1
c8:
	g2 = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < g2 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = g2 + 1
c9:
	g3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < g3 {
		goto a1
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = g4
	if g4 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
a1:
	as = dn
	g5 = 1
	g6 = b + 96
	S = do
	goto c4
c7:
	hq = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[366])))
	dp = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[313])))
	lf = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	a8 = m.Env.X_PyDict_GetItem_KnownHash(m, le, dp, lf)
	a = m.M
	if a8 == 0 {
		goto da
	}
	hr = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < hr {
		g = a8
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = hr + 1
	g = a8
a2:
	hu = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[366])))
	dq = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[126])))
	lk = *(*int32)(unsafe.Add(a, uint32(dq)+12))
	a9 = m.Env.X_PyDict_GetItem_KnownHash(m, lj, dq, lk)
	a = m.M
	if a9 == 0 {
		goto db
	}
	hv = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hv {
		u = a9
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = hv + 1
	u = a9
a3:
	lo = *(*int32)(unsafe.Add(a, uint32(u)+4))
	lp = m.G32
	if lo == lp {
		goto dc
	}
	hC = b + 100
	at = 0
	ba = u
	hD = -2147483646
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = at
	hE = 0
	G = Fn261(m, ba, hC, hD, hE)
	a = m.M
	if at == hE {
		goto U
	}
	hF = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hF {
		goto U
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hG
	if hG != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
U:
	hH = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < hH {
		goto a4
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = hI
	if hI != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
a4:
	if G != 0 {
		goto de
	}
	aP = 843
	aQ = i
	aR = e
	aS = d
	aT = g
	goto K
da:
	hs = m.Env.PyErr_Occurred(m)
	a = m.M
	if hs == 0 {
		goto a5
	}
	lg = m.G20
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	li = m.Env.PyErr_GivenExceptionMatches(m, hs, lh)
	a = m.M
	if li != 0 {
		goto df
	}
	v = 843
	w = f
	x = i
	y = e
	z = h
	A = d
	goto a
a5:
	ht = Fn278(m, dp)
	a = m.M
	if ht != 0 {
		g = ht
		goto a2
	}
	v = 843
	w = f
	x = i
	y = e
	z = h
	A = d
	goto a
df:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a5
db:
	hw = m.Env.PyErr_Occurred(m)
	a = m.M
	if hw == 0 {
		goto a6
	}
	ll = m.G20
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	ln = m.Env.PyErr_GivenExceptionMatches(m, hw, lm)
	a = m.M
	if ln != 0 {
		goto dg
	}
	aP = 843
	aQ = i
	aR = e
	aS = d
	aT = g
	goto K
a6:
	hx = Fn278(m, dq)
	a = m.M
	if hx != 0 {
		u = hx
		goto a3
	}
	aP = 843
	aQ = i
	aR = e
	aS = d
	aT = g
	goto K
dg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a6
dc:
	dr = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(u)+12))
	hy = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < hy {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = hy + 1
dh:
	hz = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < hz {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = hz + 1
di:
	hA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hA {
		goto a7
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hB
	if hB != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
a7:
	hC = b + 96
	at = ds
	ba = dr
	hD = 3
	goto dd
de:
	hJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hJ {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hJ + 1
dj:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bZ
	lq = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	U = m.Env.PyObject_VectorcallMethod(m, lr, b+96, int32(-2147483647), bZ)
	a = m.M
	hK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hK {
		goto a8
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hL
	if hL != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a8:
	if U == 0 {
		dt = 0
		aw = G
		ax = bZ
		ay = dt
		az = 844
		aA = dt
		aB = i
		aC = e
		aD = dt
		aE = g
		goto i
	}
	ls = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[367])))
	lt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hN = *(*int32)(unsafe.Add(a, uint32(lt)+72))
	if hN == 0 {
		goto dk
	}
	lu = m.T0[hN].(func(*base.Module, int32, int32) int32)(m, c, hM)
	a = m.M
	V = lu
dl:
	if V != 0 {
		goto dm
	}
	hO = 0
	aw = G
	ax = bZ
	ay = hO
	az = 845
	aA = U
	aB = i
	aC = e
	aD = hO
	aE = g
	goto i
dk:
	lv = m.Env.PyObject_GetAttr(m, c, hM)
	a = m.M
	V = lv
	goto dl
dm:
	lw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	lx = m.G32
	if lw == lx {
		goto dn
	}
	hT = b + 96 | 4
	b0 = 0
	hU = -2147483645
	au = g
do:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b0
	ly = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[376])))
	if W == 0 {
		h6 = G
		h7 = b0
		h8 = V
		h9 = U
		ia = au
		goto dp
	}
	hV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hV {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = hV + 1
dq:
	b1 = m.Env.PyObject_Vectorcall(m, au, hT, hU, W)
	a = m.M
	Fn236(m, b0)
	a = m.M
	hW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hW {
		goto a9
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hX
	if hX != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a9:
	hY = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hY {
		goto ba
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hZ
	if hZ != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ba:
	h0 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < h0 {
		goto bb
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = h1
	if h1 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bb:
	h2 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < h2 {
		goto bc
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = h3
	if h3 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bc:
	h4 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < h4 {
		goto bd
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = h5
	if h5 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bd:
	if b1 != 0 {
		goto cQ
	}
	bb = 0
	h6 = bb
	h7 = bb
	h8 = bb
	h9 = bb
	ia = bb
dp:
	b2 = h6
	b3 = h7
	b4 = h8
	b5 = 843
	b6 = h9
	b7 = i
	b8 = e
	b9 = 0
	ca = ia
	goto aQ
dn:
	du = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(g)+12))
	hP = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < hP {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = hP + 1
dr:
	hQ = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < hQ {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = hQ + 1
ds:
	hR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hR {
		goto be
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hS
	if hS != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
be:
	hT = b + 96
	b0 = dv
	hU = 4
	au = du
	goto do
}
func Fn1087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cT, hX, b, hY, b0, b1, cU, b2, hZ, h0, ad, bo, h1, h2, h3, bp int32
	var cV, f, cW, h4, h5, h6, h7, bq, h8, h9, ia, cX, cY, cZ, c0, c1 int32
	var br, j, ib, c2, ic, id, ie, ig, aB, b3, c3, c4, ih, c5, ii, ij int32
	var ik, il, im, c6, in, c7, io, aC, c8, ip, c9, bs, da, db, iq, ir int32
	var T, is, dc, it, dd, iu, iv, J, b4, de, df, iw, an, dg, ix, iy int32
	var dh, U, di, dj, dk, iz, iA, dl, iB, iC, iD, iE, dm, iF, iG, b5 int32
	var b6, dn, do, dp, dq, dr, b7, ds, aD, aE, dt, du, dv, dw, bt, dx int32
	var dy, dz, dA, iH, b8, iI, aF, dB, dC, iJ, iK, iL, dD, N, iM, iN int32
	var b9, ca, dE, dF, dG, dH, dI, ao, aG, dJ, dK, e, dL, dM, dN, dO int32
	var dP, dQ, dR, iO, iP, iQ, iR, iS, iT, iU, dS, dT, dU, bu, c, d int32
	var iV, iW, iX, dV, iY, dW, dX, dY, k, dZ, iZ, d0, i0, i1, i2, i3 int32
	var aH, cb, d1, d2, i4, d3, i5, i6, i7, i8, i9, d4, ja, d5, jb, aI int32
	var d6, jc, d7, bv, d8, d9, ea, ae, eb, jd, cc, je, aJ, ec, ed, jf int32
	var jg, jh, ee, af, ef, eg, eh, ei, ej, ek, el, ji, cd, jj, aK, em int32
	var en, jk, jl, jm, eo, ep, l, eq, jn, er, jo, jp, jq, jr, aL, ce int32
	var es, et, js, eu, jt, ju, jv, jw, jx, ev, jy, ew, jz, aM, ex, jA int32
	var ey, aN, ez, eA, jB, eB, jC, cf, jD, aO, eC, eD, jE, jF, jG, eE int32
	var jH, cg, jI, aP, eF, eG, jJ, jK, jL, eH, jM, eI, eJ, jN, eK, jO int32
	var eL, jP, jQ, s, eM, jR, ch, jS, aQ, eN, eO, jT, jU, jV, eP, O int32
	var jW, eQ, jX, eR, jY, jZ, P, eS, eT, j0, j1, ci, cj, eU, eV, eW int32
	var eX, eY, aR, ap, eZ, j2, j3, K, e0, e1, e2, e3, j4, j5, e4, bw int32
	var e5, j6, e6, j7, j8, j9, ck, bx, e7, e8, e9, fa, fb, fc, by, fd int32
	var fe, ff, fg, fh, ka, kb, kc, kd, ke, kf, kg, cl, bz, fi, cm, fj int32
	var fk, Q, kh, ki, cn, co, fl, fm, fn, fo, aS, fp, aq, fq, g, fr int32
	var fs, ft, fu, fv, kj, kk, fw, fx, bA, fy, kl, fz, cp, fA, fB, aT int32
	var km, kn, ko, kp, cq, fC, fD, fE, kq, kr, ks, bB, fF, cr, fG, cs int32
	var fH, fI, aU, aV, fJ, fK, A, fL, fM, kt, ct, V, aW, fN, ku, kv int32
	var fO, fP, fQ, fR, fS, ag, ah, fT, fU, fV, fW, fX, fY, fZ, f0, kw int32
	var f1, f2, kx, ky, kz, R, kA, kB, cu, cv, f3, f4, f5, f6, aX, f7 int32
	var ar, f8, h, f9, ga, gb, gc, gd, kC, kD, ge, gf, bC, gg, kE, gh int32
	var cw, gi, gj, aY, kF, kG, kH, kI, cx, gk, gl, gm, kJ, kK, kL, bD int32
	var gn, cy, gp, cz, gq, gr, aZ, a0, gs, gt, B, gu, gv, kM, cA, W int32
	var a1, gw, kN, kO, gx, gy, gz, gA, gB, ai, aj, gC, gD, gE, gF, gG int32
	var gH, gI, gJ, kP, gK, gL, kQ, kR, kS, S, kT, kU, cB, cC, gM, gN int32
	var gO, gP, a2, gQ, as, gR, i, gS, gT, gU, gV, gW, kV, kW, gX, gY int32
	var bE, gZ, kX, g0, cD, g1, g2, a3, kY, kZ, k0, k1, cE, g3, g4, g5 int32
	var k2, k3, k4, bF, g6, cF, g7, cG, g8, g9, a4, a5, ha, hb, C, hc int32
	var hd, k5, cH, X, a6, he, k6, k7, hf, hg, hh, hi, hj, ak, al, hk int32
	var hl, hm, hn, cI, cJ, D, n, k8, k9, ho, bG, hp, la, lb, lc, ld int32
	var hq, bH, hr, hs, ht, hu, hv, hw, le, hx, hy, lf, lg, lh, cK, cL int32
	var cM, cN, cO, hz, bI, bJ, bK, bL, bM, bN, bO, a7, at, a8, a9, ba int32
	var bb, bc, bd, hA, hB, be, bf, bg, bh, bi, bP, bj, hC, hD, cP, cQ int32
	var cR, hE, hF, hG, hH, hI, L, hJ, au, av, aw, ax, ay, az, t, u int32
	var v, w, x, y, hK, hL, E, F, G, H, I, bQ, bR, bS, bT, bU int32
	var bV, hM, hN, o, p, q, r, z, hO, cS, Y, Z, aa, ab, ac, hP int32
	var hQ, bW, bX, bY, am, hR, hS, bk, aA, bl, hT, hU, bZ, hV, hW, bm int32
	var bn int32
	var li int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = h3, ia, iE, iS, ke, kp, ks, kz, kI, kL, kS, k1, k4, lh
	cT = 0
	hX = m.G0
	b = hX - 256
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cT
	hY = m.G1
	li = *(*int64)(unsafe.Add(a, uint32(hY)+uint32(_consts[377])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = li
	if l3 == cT {
		goto P
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b0 < 0 {
		goto f
	}
	if b0 == 0 {
		goto P
	}
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto bb
	default:
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(b+208))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 1
	bq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bq + 10879
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bq + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bq + 107070
	h8 = m.G16
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = m.Env.PyErr_Format(m, h9, bq+106450, b+192)
	a = m.M
f:
	c0 = m.G1
	Fn780(m, c0+10852, 1286, c0+2244)
	a = m.M
	bm = 0
	bn = b
j:
	m.G0 = bn + 256
	return bm
R:
	if bl == 0 {
		goto v
	}
	hT = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hT {
		goto v
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = hU
	if hU != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
v:
	bZ = *(*int32)(unsafe.Add(a, uint32(aA)+244))
	if bZ == 0 {
		bm = bk
		bn = aA
		goto j
	}
	hV = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < hV {
		bm = bk
		bn = aA
		goto j
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = hW
	if hW != 0 {
		bm = bk
		bn = aA
		goto j
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	bm = bk
	bn = aA
	goto j
k:
	if am == 0 {
		goto w
	}
	hR = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hR {
		goto w
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hS
	if hS != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
w:
	bk = bX
	aA = bY
	bl = bW
	goto R
g:
	hP = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hP {
		bW = Y
		bX = Z
		bY = aa
		am = ac
		goto k
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hQ
	if hQ != 0 {
		bW = Y
		bX = Z
		bY = aa
		am = ac
		goto k
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	bW = Y
	bX = Z
	bY = aa
	am = ac
	goto k
a:
	hO = m.G1
	Fn780(m, hO+10852, z, hO+2244)
	a = m.M
	cS = 0
	if q == cS {
		bW = o
		bX = cS
		bY = p
		am = r
		goto k
	}
	Y = o
	Z = cS
	aa = p
	ab = q
	ac = r
	goto g
S:
	hM = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hM {
		o = bQ
		p = bR
		q = bS
		r = bT
		z = bV
		goto a
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = hN
	if hN != 0 {
		o = bQ
		p = bR
		q = bS
		r = bT
		z = bV
		goto a
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	o = bQ
	p = bR
	q = bS
	r = bT
	z = bV
	goto a
c:
	if H == 0 {
		o = E
		p = b
		q = F
		r = G
		z = I
		goto a
	}
	bQ = E
	bR = b
	bS = F
	bT = G
	bU = H
	bV = I
	goto S
b:
	hK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hK {
		E = t
		F = v
		G = w
		H = x
		I = y
		goto c
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hL
	if hL != 0 {
		E = t
		F = v
		G = w
		H = x
		I = y
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	E = t
	F = v
	G = w
	H = x
	I = y
	goto c
h:
	if av == 0 {
		E = au
		F = aw
		G = ax
		H = ay
		I = az
		goto c
	}
	t = au
	u = av
	v = aw
	w = ax
	x = ay
	y = az
	goto b
d:
	hJ = m.G1
	Fn780(m, hJ+10852, L, hJ+2244)
	a = m.M
	bk = 0
	aA = b
	bl = f
	goto R
T:
	if c1 == 0 {
		goto U
	}
	br = 0
	j = Fn948(m, f, br, br)
	a = m.M
	if j != 0 {
		goto bd
	}
	L = 1292
	goto d
be:
	cZ = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= cZ {
		c1 = cZ
		goto T
	}
	L = 1292
	goto d
bf:
	if ad == 0 {
		goto f
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cX {
		goto f
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cY
	if cY != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto f
x:
	cW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cW {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cW + 1
bg:
	h4 = m.G26
	if f == h4 {
		goto V
	}
	h5 = m.G14
	if f == h5 {
		goto V
	}
	h6 = m.G5
	if f != h6 {
		goto be
	}
V:
	h7 = m.G26
	c1 = base.B2i32(f == h7)
	goto T
P:
	if l2 != 1 {
		goto bc
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	cV = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cV {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cV + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bp
	f = bp
	goto x
Q:
	b2 = 0
	hZ = m.G1
	h0 = Fn927(m, l3, l1+l2<<2, b+248, b2, b+244, l2, b0, hZ+10879, b2)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if h0 < b2 {
		goto bf
	}
	if l2 != 0 {
		f = ad
		goto x
	}
	if ad != 0 {
		f = ad
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b+240))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 1
	bo = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bo + 10879
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bo + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bo + 107070
	h1 = m.G16
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	h3 = m.Env.PyErr_Format(m, h2, bo+106450, b+224)
	a = m.M
	goto f
bb:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cU = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < cU {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = cU + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = b1
	goto Q
W:
	hI = m.G1
	Fn780(m, hI+10852, hG, hI+2244)
	a = m.M
	Y = hF
	Z = 0
	aa = b
	ab = e
	ac = hH
	goto g
y:
	hE = m.G1
	Fn780(m, hE+10852, cQ, hE+2244)
	a = m.M
	Y = cP
	Z = 0
	aa = b
	ab = e
	ac = cR
	goto g
X:
	hC = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hC {
		au = be
		av = bf
		aw = bg
		ax = bh
		ay = bi
		az = bj
		goto h
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = hD
	if hD != 0 {
		au = be
		av = bf
		aw = bg
		ax = bh
		ay = bi
		az = bj
		goto h
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	if bf != 0 {
		t = be
		u = bf
		v = bg
		w = bh
		x = bi
		y = bj
		goto b
	}
	E = be
	F = bg
	G = bh
	H = bi
	I = bj
	goto c
l:
	hA = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hA {
		goto Y
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hB
	if hB != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
Y:
	if bc == 0 {
		au = a7
		av = a8
		aw = a9
		ax = ba
		ay = bb
		az = bd
		goto h
	}
	be = a7
	bf = a8
	bg = a9
	bh = ba
	bi = bb
	bP = bc
	bj = bd
	goto X
m:
	a7 = bI
	at = bJ
	a8 = bK
	a9 = bL
	ba = bM
	bb = 0
	bc = bN
	bd = bO
	goto l
z:
	hz = 0
	bI = cK
	bJ = cL
	bK = hz
	bL = cM
	bM = cN
	bN = hz
	bO = cO
	goto m
U:
	dA = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[378])))
	b8 = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[379])))
	iI = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, iH, b8, iI)
	a = m.M
	if aF == 0 {
		goto bj
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dB {
		N = aF
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dB + 1
	N = aF
Z:
	iM = *(*int32)(unsafe.Add(a, uint32(N)+4))
	iN = m.G32
	if iM == iN {
		goto bk
	}
	dI = b + 252
	ao = 0
	aG = N
	dJ = -2147483648
bl:
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dK
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ao
	e = Fn772(m, aG, dI, dJ)
	a = m.M
	if ao == dK {
		goto A
	}
	dL = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dL {
		goto A
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dM
	if dM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
A:
	dN = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dN {
		goto aa
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dO
	if dO != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aa:
	if e != 0 {
		goto bm
	}
	L = 1295
	goto d
bd:
	ib = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[380])))
	if j == c2 {
		bs = br
		goto B
	}
	ic = m.G5
	if j == ic {
		goto ab
	}
	id = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ie = m.G33
	if id != ie {
		goto bn
	}
	ig = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ig != 1 {
		goto ab
	}
	aB = *(*int32)(unsafe.Add(a, uint32(j)+16))
	b3 = aB & 32
	c3 = int32(uint32(aB)>>2) & 7
	if c3 == 1 {
		goto bo
	}
	if c3 != 2 {
		goto bp
	}
	if b3 == 0 {
		goto bq
	}
	if aB&64 != 0 {
		goto br
	}
	c4 = 28
bs:
	ih = int32(*(*uint16)(unsafe.Add(a, uint32(j+c4))))
	aC = ih
n:
	if aC == 40 {
		bs = br
		goto B
	}
ab:
	bs = 1
B:
	da = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < da {
		goto ac
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = db
	if db != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ac:
	if bs == 0 {
		goto U
	}
	iq = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[381])))
	T = Fn769(m, ir)
	a = m.M
	if T != 0 {
		goto bt
	}
	L = 1293
	goto d
bn:
	c8 = 0
	ip = m.Env.PyObject_RichCompare(m, j, c2, int32(3))
	a = m.M
	c9 = Fn963(m, ip)
	a = m.M
	if c8 <= c9 {
		bs = c9
		goto B
	}
	cK = f
	cL = j
	cM = c8
	cN = 0
	cO = 1292
	goto z
bp:
	if b3 == 0 {
		goto bu
	}
	if aB&64 != 0 {
		goto bv
	}
	c6 = 28
bw:
	c7 = j + c6
bx:
	io = *(*int32)(unsafe.Add(a, uint32(c7)))
	aC = io
	goto n
bq:
	il = *(*int32)(unsafe.Add(a, uint32(j)+28))
	im = int32(*(*uint16)(unsafe.Add(a, uint32(il))))
	aC = im
	goto n
bo:
	if b3 == 0 {
		goto by
	}
	if aB&64 != 0 {
		goto bz
	}
	c5 = 28
bA:
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(j+c5))))
	aC = ii
	goto n
br:
	c4 = 20
	goto bs
by:
	ij = *(*int32)(unsafe.Add(a, uint32(j)+28))
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(ij))))
	aC = ik
	goto n
bz:
	c5 = 20
	goto bA
bu:
	in = *(*int32)(unsafe.Add(a, uint32(j)+28))
	c7 = in
	goto bx
bv:
	c6 = 20
	goto bw
bt:
	is = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[382])))
	it = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(it)+72))
	if dd == 0 {
		goto bB
	}
	iu = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, T, dc)
	a = m.M
	J = iu
bC:
	if J != 0 {
		goto bD
	}
	b4 = 0
	t = f
	u = T
	v = b4
	w = b4
	x = b4
	y = 1293
	goto b
bB:
	iv = m.Env.PyObject_GetAttr(m, T, dc)
	a = m.M
	J = iv
	goto bC
bD:
	de = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < de {
		goto ad
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = df
	if df != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ad:
	iw = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[383])))
	dg = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dg {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dg + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = f
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = an
	dh = 0
	U = m.Env.PyObject_VectorcallMethod(m, iy, b+248, int32(-2147483646), dh)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < di {
		goto ae
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dj
	if dj != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ae:
	if U == 0 {
		bQ = f
		bR = b
		bS = 0
		bT = dh
		bU = J
		bV = 1294
		goto S
	}
	dk = *(*int32)(unsafe.Add(a, uint32(U)+4))
	iz = m.G33
	if dk == iz {
		goto bF
	}
	iA = m.G5
	if U != iA {
		dl = m.G1
		iB = *(*int32)(unsafe.Add(a, uint32(dk)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+176)) = dl + 29536
		*(*int32)(unsafe.Add(a, uint32(b)+180)) = iB
		iC = m.G16
		iD = *(*int32)(unsafe.Add(a, uint32(iC)))
		iE = m.Env.PyErr_Format(m, iD, dl+29027, b+176)
		a = m.M
		dm = 0
		au = f
		av = U
		aw = dm
		ax = dm
		ay = J
		az = 1294
		goto h
	}
bF:
	iF = *(*int32)(unsafe.Add(a, uint32(J)+4))
	iG = m.G32
	if iF == iG {
		goto bG
	}
	dr = b + 252
	b7 = 0
	ds = -2147483647
	aD = J
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = U
	aE = Fn772(m, aD, dr, ds)
	a = m.M
	Fn746(m, b7)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dt {
		goto af
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = du
	if du != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
af:
	dv = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dv {
		goto ag
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dw
	if dw != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ag:
	bt = 1293
	if aE == 0 {
		L = bt
		goto d
	}
	dx = 0
	Fn815(m, aE, dx, dx)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dy {
		L = bt
		goto d
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dz
	if dz != 0 {
		L = bt
		goto d
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	L = bt
	goto d
bG:
	b5 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < dn {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = dn + 1
bI:
	do = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < do {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = do + 1
bJ:
	dp = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dp {
		goto ah
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dq
	if dq != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ah:
	dr = b + 248
	b7 = b6
	ds = 2
	aD = b5
	goto bH
bj:
	dC = m.Env.PyErr_Occurred(m)
	a = m.M
	if dC == 0 {
		goto ai
	}
	iJ = m.G20
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iL = m.Env.PyErr_GivenExceptionMatches(m, dC, iK)
	a = m.M
	if iL != 0 {
		goto bK
	}
	L = 1295
	goto d
ai:
	dD = Fn783(m, b8)
	a = m.M
	if dD != 0 {
		N = dD
		goto Z
	}
	L = 1295
	goto d
bK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ai
bk:
	b9 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(N)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < dE {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = dE + 1
bL:
	dF = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < dF {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = dF + 1
bM:
	dG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dG {
		goto aj
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dH
	if dH != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aj:
	dI = b + 248
	ao = ca
	aG = b9
	dJ = 1
	goto bl
bm:
	dP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+56))
	if dQ == 0 {
		goto bN
	}
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	if dR != 0 {
		goto bO
	}
bN:
	iO = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = iO
	iP = m.G1
	iQ = m.G16
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iS = m.Env.PyErr_Format(m, iR, iP+71406, b)
	a = m.M
bP:
	hF = f
	hG = 1296
	hH = 0
	goto W
bQ:
	dT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dT {
		goto ak
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dU
	if dU != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ak:
	bu = b + 252
	c = dS
	d = 0
i:
	iV = m.G5
	iW = m.G14
	iX = m.G26
	dV = base.B2i32(c == iX) | (base.B2i32(c == iW) | base.B2i32(c == iV))
	if dV != 1 {
		goto bR
	}
	iY = m.G26
	dX = base.B2i32(c == iY)
bS:
	if dX == 0 {
		goto al
	}
	dY = 0
	k = Fn948(m, c, dY, dY)
	a = m.M
	if k != 0 {
		goto bT
	}
	cm = 1297
am:
	fj = m.G1
	Fn780(m, fj+10852, cm, fj+2244)
	a = m.M
	Y = c
	Z = 0
	aa = b
	ab = e
	ac = d
	goto g
bO:
	iT = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[385])))
	dS = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, f, iU)
	a = m.M
	if dS != 0 {
		goto bQ
	}
	goto bP
an:
	cK = c
	cL = ae
	cM = e
	cN = d
	cO = 1298
	goto z
ao:
	hu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hu {
		goto ap
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hv
	if hv != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ap:
	hw = 1299
	le = Fn1035(m)
	a = m.M
	if le != 0 {
		E = c
		F = e
		G = d
		H = X
		I = hw
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ht
	hx = m.G1
	if X != 0 {
		goto bU
	}
	hy = 29262
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hx + hy
	lf = m.G34
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	lh = m.Env.PyErr_Format(m, lg, hx+55352, b+64)
	a = m.M
	E = c
	F = e
	G = d
	H = X
	I = hw
	goto c
bW:
	cP = D
	cQ = 1304
	cR = n
	goto y
bR:
	dW = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= dW {
		dX = dW
		goto bS
	}
	cP = c
	cQ = 1297
	cR = d
	goto y
e:
	k8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	k9 = m.G11
	if k8 != k9 {
		goto bX
	}
	ho = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ho <= bG {
		goto aq
	}
	if bG <= ho>>1 {
		goto aq
	}
	hp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hp {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = hp + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bG + 1
	la = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(la+bG<<2))) = n
	c = D
	d = n
	goto i
C:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	D = cI
	n = cJ
	goto e
D:
	kT = *(*int32)(unsafe.Add(a, uint32(S)+4))
	kU = m.G32
	if kT == kU {
		goto bZ
	}
	a2 = S
	gQ = -2147483647
	as = 0
	gR = bu
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = as
	i = Fn772(m, a2, gR, gQ)
	a = m.M
	if as == 0 {
		goto E
	}
	gS = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gS {
		goto E
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gT
	if gT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
E:
	gU = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gU {
		goto ar
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gV
	if gV != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
ar:
	if i != 0 {
		goto b1
	}
	o = c
	p = b
	q = e
	r = d
	z = 1299
	goto a
F:
	kA = *(*int32)(unsafe.Add(a, uint32(R)+4))
	kB = m.G32
	if kA == kB {
		goto b2
	}
	aX = R
	f7 = -2147483647
	ar = 0
	f8 = bu
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ar
	h = Fn772(m, aX, f8, f7)
	a = m.M
	if ar == 0 {
		goto G
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < f9 {
		goto G
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ga
	if ga != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
G:
	gb = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < gb {
		goto as
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = gc
	if gc != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
as:
	if h != 0 {
		goto b4
	}
	o = c
	p = b
	q = e
	r = d
	z = 1301
	goto a
H:
	kh = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ki = m.G32
	if kh == ki {
		goto b5
	}
	aS = Q
	fp = -2147483647
	aq = 0
	fq = bu
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aq
	g = Fn772(m, aS, fq, fp)
	a = m.M
	if aq == 0 {
		goto I
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fr {
		goto I
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fs
	if fs != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
I:
	ft = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ft {
		goto at
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fu
	if fu != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
at:
	if g != 0 {
		goto b7
	}
	o = c
	p = b
	q = e
	r = d
	z = 1303
	goto a
J:
	t = c
	u = s
	v = e
	w = d
	x = 0
	y = 1306
	goto b
au:
	bI = c
	bJ = K
	bK = s
	bL = e
	bM = d
	bN = fk
	bO = 1306
	goto m
al:
	if dV == 0 {
		goto b8
	}
	jM = m.G26
	eJ = base.B2i32(c == jM)
b9:
	if eJ != 0 {
		goto ca
	}
	jN = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[386])))
	jO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(jO)+72))
	if eL == 0 {
		goto cb
	}
	jP = m.T0[eL].(func(*base.Module, int32, int32) int32)(m, e, eK)
	a = m.M
	s = jP
cc:
	if s != 0 {
		goto cd
	}
	cP = c
	cQ = 1306
	cR = d
	goto y
bT:
	dZ = 0
	iZ = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[387])))
	if k == d0 {
		bv = dZ
		goto K
	}
	i0 = m.G5
	if k == i0 {
		goto av
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	i2 = m.G33
	if i1 != i2 {
		goto ce
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if i3 != 1 {
		goto av
	}
	aH = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cb = aH & 32
	d1 = int32(uint32(aH)>>2) & 7
	if d1 == 1 {
		goto cf
	}
	if d1 != 2 {
		goto cg
	}
	if cb == 0 {
		goto ch
	}
	if aH&64 != 0 {
		goto ci
	}
	d2 = 28
cj:
	i4 = int32(*(*uint16)(unsafe.Add(a, uint32(k+d2))))
	aI = i4
o:
	if aI == 41 {
		bv = dZ
		goto K
	}
av:
	bv = 1
K:
	d8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d8 {
		goto aw
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d9
	if d9 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aw:
	if bv == 0 {
		goto al
	}
	ea = 0
	ae = Fn948(m, c, ea, ea)
	a = m.M
	if ae != 0 {
		goto ck
	}
	o = c
	p = b
	q = e
	r = d
	z = 1298
	goto a
ce:
	d6 = 0
	jc = m.Env.PyObject_RichCompare(m, k, d0, int32(3))
	a = m.M
	d7 = Fn963(m, jc)
	a = m.M
	if d6 <= d7 {
		bv = d7
		goto K
	}
	bI = c
	bJ = k
	bK = 0
	bL = e
	bM = d
	bN = d6
	bO = 1297
	goto m
cg:
	if cb == 0 {
		goto cl
	}
	if aH&64 != 0 {
		goto cm
	}
	d4 = 28
cn:
	d5 = k + d4
co:
	jb = *(*int32)(unsafe.Add(a, uint32(d5)))
	aI = jb
	goto o
ch:
	i8 = *(*int32)(unsafe.Add(a, uint32(k)+28))
	i9 = int32(*(*uint16)(unsafe.Add(a, uint32(i8))))
	aI = i9
	goto o
cf:
	if cb == 0 {
		goto cp
	}
	if aH&64 != 0 {
		goto cq
	}
	d3 = 28
cr:
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(k+d3))))
	aI = i5
	goto o
ci:
	d2 = 20
	goto cj
cp:
	i6 = *(*int32)(unsafe.Add(a, uint32(k)+28))
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(i6))))
	aI = i7
	goto o
cq:
	d3 = 20
	goto cr
cl:
	ja = *(*int32)(unsafe.Add(a, uint32(k)+28))
	d5 = ja
	goto co
cm:
	d4 = 20
	goto cn
ck:
	eb = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[378])))
	cc = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[388])))
	je = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, jd, cc, je)
	a = m.M
	if aJ == 0 {
		goto cs
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ec {
		af = aJ
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ec + 1
	af = aJ
ax:
	ef = 0
	eg = m.Env.PySequence_Contains(m, af, ae)
	a = m.M
	if ef <= eg {
		goto ct
	}
	bI = c
	bJ = ae
	bK = af
	bL = e
	bM = d
	bN = ef
	bO = 1298
	goto m
cs:
	ed = m.Env.PyErr_Occurred(m)
	a = m.M
	if ed == 0 {
		goto cu
	}
	jf = m.G20
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	jh = m.Env.PyErr_GivenExceptionMatches(m, ed, jg)
	a = m.M
	if jh == 0 {
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cu:
	ee = Fn783(m, cc)
	a = m.M
	if ee == 0 {
		goto an
	}
	af = ee
	goto ax
ct:
	eh = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eh {
		goto ay
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ei
	if ei != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ay:
	ej = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ej {
		goto az
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ek
	if ek != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
az:
	if eg != 1 {
		goto cv
	}
	el = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[378])))
	cd = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[389])))
	jj = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, ji, cd, jj)
	a = m.M
	if aK == 0 {
		goto cw
	}
	em = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < em {
		S = aK
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = em + 1
	S = aK
	goto D
cv:
	ep = 0
	l = Fn948(m, c, ep, ep)
	a = m.M
	if l != 0 {
		goto cx
	}
	o = c
	p = b
	q = e
	r = d
	z = 1300
	goto a
cw:
	en = m.Env.PyErr_Occurred(m)
	a = m.M
	if en == 0 {
		goto aA
	}
	jk = m.G20
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	jm = m.Env.PyErr_GivenExceptionMatches(m, en, jl)
	a = m.M
	if jm != 0 {
		goto cy
	}
	o = c
	p = b
	q = e
	r = d
	z = 1299
	goto a
aA:
	eo = Fn783(m, cd)
	a = m.M
	if eo != 0 {
		S = eo
		goto D
	}
	o = c
	p = b
	q = e
	r = d
	z = 1299
	goto a
cy:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aA
cx:
	eq = 1
	jn = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[380])))
	if l == er {
		aN = eq
		goto p
	}
	jo = m.G5
	if l != jo {
		goto cz
	}
	aN = 0
p:
	ez = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ez {
		goto aB
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eA
	if eA != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aB:
	jB = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[378])))
	if aN == 0 {
		goto cA
	}
	jC = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[390])))
	jD = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, eB, cf, jD)
	a = m.M
	if aO == 0 {
		goto cB
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eC {
		R = aO
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = eC + 1
	R = aO
	goto F
cz:
	jp = *(*int32)(unsafe.Add(a, uint32(l)+4))
	jq = m.G33
	if jp != jq {
		goto cC
	}
	jr = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if jr != 1 {
		goto cD
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ce = aL & 32
	es = int32(uint32(aL)>>2) & 7
	if es == 1 {
		goto cE
	}
	if es != 2 {
		goto cF
	}
	if ce == 0 {
		goto cG
	}
	if aL&64 != 0 {
		goto cH
	}
	et = 28
cI:
	js = int32(*(*uint16)(unsafe.Add(a, uint32(l+et))))
	aM = js
q:
	if aM == 40 {
		aN = eq
		goto p
	}
cD:
	aN = 0
	goto p
cC:
	ex = 0
	jA = m.Env.PyObject_RichCompare(m, l, er, int32(2))
	a = m.M
	ey = Fn963(m, jA)
	a = m.M
	if ey < ex {
		au = c
		av = l
		aw = e
		ax = d
		ay = ex
		az = 1300
		goto h
	}
	aN = ey
	goto p
cF:
	if ce == 0 {
		goto cJ
	}
	if aL&64 != 0 {
		goto cK
	}
	ev = 28
cL:
	ew = l + ev
cM:
	jz = *(*int32)(unsafe.Add(a, uint32(ew)))
	aM = jz
	goto q
cG:
	jw = *(*int32)(unsafe.Add(a, uint32(l)+28))
	jx = int32(*(*uint16)(unsafe.Add(a, uint32(jw))))
	aM = jx
	goto q
cE:
	if ce == 0 {
		goto cN
	}
	if aL&64 != 0 {
		goto cO
	}
	eu = 28
cP:
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(l+eu))))
	aM = jt
	goto q
cH:
	et = 20
	goto cI
cN:
	ju = *(*int32)(unsafe.Add(a, uint32(l)+28))
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(ju))))
	aM = jv
	goto q
cO:
	eu = 20
	goto cP
cJ:
	jy = *(*int32)(unsafe.Add(a, uint32(l)+28))
	ew = jy
	goto cM
cK:
	ev = 20
	goto cL
cA:
	jH = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[391])))
	jI = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, eB, cg, jI)
	a = m.M
	if aP == 0 {
		goto cQ
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eF {
		Q = aP
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = eF + 1
	Q = aP
	goto H
cB:
	eD = m.Env.PyErr_Occurred(m)
	a = m.M
	if eD == 0 {
		goto aC
	}
	jE = m.G20
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	jG = m.Env.PyErr_GivenExceptionMatches(m, eD, jF)
	a = m.M
	if jG != 0 {
		goto cR
	}
	o = c
	p = b
	q = e
	r = d
	z = 1301
	goto a
aC:
	eE = Fn783(m, cf)
	a = m.M
	if eE != 0 {
		R = eE
		goto F
	}
	o = c
	p = b
	q = e
	r = d
	z = 1301
	goto a
cR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aC
cQ:
	eG = m.Env.PyErr_Occurred(m)
	a = m.M
	if eG == 0 {
		goto aD
	}
	jJ = m.G20
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	jL = m.Env.PyErr_GivenExceptionMatches(m, eG, jK)
	a = m.M
	if jL != 0 {
		goto cS
	}
	o = c
	p = b
	q = e
	r = d
	z = 1303
	goto a
aD:
	eH = Fn783(m, cg)
	a = m.M
	if eH != 0 {
		Q = eH
		goto H
	}
	o = c
	p = b
	q = e
	r = d
	z = 1303
	goto a
cS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
b8:
	eI = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= eI {
		eJ = eI
		goto b9
	}
	cm = 1305
	goto am
ca:
	ff = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+56))
	if fg == 0 {
		goto cT
	}
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+4))
	if fh != 0 {
		goto cU
	}
cT:
	ka = *(*int32)(unsafe.Add(a, uint32(ff)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ka
	kb = m.G1
	kc = m.G16
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	ke = m.Env.PyErr_Format(m, kd, kb+71406, b+16)
	a = m.M
cV:
	cm = 1309
	goto am
cb:
	jQ = m.Env.PyObject_GetAttr(m, e, eK)
	a = m.M
	s = jQ
	goto cc
cd:
	eM = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[378])))
	ch = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[381])))
	jS = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, jR, ch, jS)
	a = m.M
	if aQ == 0 {
		goto cW
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eN {
		O = aQ
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eN + 1
	O = aQ
aE:
	jW = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[392])))
	jX = *(*int32)(unsafe.Add(a, uint32(O)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(jX)+72))
	if eR == 0 {
		goto cX
	}
	jY = m.T0[eR].(func(*base.Module, int32, int32) int32)(m, O, eQ)
	a = m.M
	P = jY
cY:
	if P != 0 {
		goto cZ
	}
	be = c
	bf = s
	bg = e
	bh = d
	bi = 0
	bP = O
	bj = 1306
	goto X
cW:
	eO = m.Env.PyErr_Occurred(m)
	a = m.M
	if eO == 0 {
		goto c0
	}
	jT = m.G20
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	jV = m.Env.PyErr_GivenExceptionMatches(m, eO, jU)
	a = m.M
	if jV == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c0:
	eP = Fn783(m, ch)
	a = m.M
	if eP == 0 {
		goto J
	}
	O = eP
	goto aE
cX:
	jZ = m.Env.PyObject_GetAttr(m, O, eQ)
	a = m.M
	P = jZ
	goto cY
cZ:
	eS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eS {
		goto aF
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eT
	if eT != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aF:
	j0 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	j1 = m.G32
	if j0 == j1 {
		goto c1
	}
	eY = -2147483647
	aR = P
	ap = 0
	eZ = bu
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ap
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = j3
	K = Fn772(m, aR, eZ, eY)
	a = m.M
	if ap == 0 {
		goto L
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < e0 {
		goto L
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = e1
	if e1 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
L:
	e2 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < e2 {
		goto aG
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = e3
	if e3 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aG:
	if K == 0 {
		goto J
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	j5 = m.G11
	if j4 != j5 {
		goto c3
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if e4 <= bw {
		goto aH
	}
	if bw <= e4>>1 {
		goto aH
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e5 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = e5 + 1
c4:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = bw + 1
	j6 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(j6+bw<<2))) = K
r:
	e9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e9 {
		goto aI
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fa
	if fa != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aI:
	fb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fb {
		goto aJ
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fc
	if fc != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aJ:
	by = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if by != 0 {
		goto c5
	}
	hF = c
	hG = 1308
	hH = d
	goto W
c1:
	ci = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(P)+12))
	eU = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < eU {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = eU + 1
c6:
	eV = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < eV {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = eV + 1
c7:
	eW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eW {
		goto aK
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eX
	if eX != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aK:
	eY = 2
	aR = ci
	ap = cj
	eZ = b + 248
	goto c2
c3:
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = s
	ck = 0
	bx = m.Env.PyObject_VectorcallMethod(m, j9, b+248, int32(-2147483646), ck)
	a = m.M
	if bx == ck {
		fk = ck
		goto au
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < e7 {
		goto r
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = e8
	if e8 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	goto r
aH:
	e6 = 0
	j7 = m.Env.PyList_Append(m, s, K)
	a = m.M
	if e6 <= j7 {
		goto r
	}
	fk = e6
	goto au
c5:
	fd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fd {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fd + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(by)+16)) = e
	fe = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fe {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fe + 1
c9:
	*(*int32)(unsafe.Add(a, uint32(by)+20)) = c
	Y = c
	Z = by
	aa = b
	ab = e
	ac = d
	goto g
cU:
	kf = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[385])))
	cl = m.T0[fh].(func(*base.Module, int32, int32) int32)(m, c, kg)
	a = m.M
	if cl == 0 {
		goto cV
	}
	bz = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bz == 0 {
		cK = c
		cL = cl
		cM = e
		cN = d
		cO = 1309
		goto z
	}
	fi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fi {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fi + 1
da:
	*(*int32)(unsafe.Add(a, uint32(bz)+20)) = cl
	*(*int32)(unsafe.Add(a, uint32(bz)+16)) = e
	Y = c
	Z = bz
	aa = b
	ab = e
	ac = d
	goto g
b5:
	cn = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	co = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < fl {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = fl + 1
db:
	fm = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < fm {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = fm + 1
dc:
	fn = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fn {
		goto aL
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fo
	if fo != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aL:
	aS = cn
	fp = 2
	aq = co
	fq = b + 248
	goto b6
b7:
	fv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	kj = m.G13
	if fv == kj {
		goto dd
	}
	kk = m.G11
	if fv != kk {
		goto de
	}
	fw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fw != 2 {
		aT = fw
		goto aM
	}
	fx = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(fx)))
	fy = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fy {
		fz = fx
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = fy + 1
	kl = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fz = kl
df:
	cp = *(*int32)(unsafe.Add(a, uint32(fz)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(cp)))
	if fA <= 1073741823 {
		cs = cp
		fH = bA
		fI = fA
		goto aN
	}
	aU = cp
	aV = bA
aO:
	fJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fJ {
		ag = aU
		ah = aV
		goto s
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fK
	if fK == 0 {
		fQ = aU
		fR = g
		fS = aV
		goto aP
	}
	ag = aU
	ah = aV
s:
	if d == 0 {
		goto M
	}
	fT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fT {
		goto M
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fU
	if fU != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	fV = *(*int32)(unsafe.Add(a, uint32(c)))
	if fV <= 1073741823 {
		goto dg
	}
	D = ag
	n = ah
	goto e
aQ:
	fY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fY {
		goto aR
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fZ
	if fZ != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aR:
	f0 = 1303
	kw = Fn1035(m)
	a = m.M
	if kw != 0 {
		E = c
		F = e
		G = d
		H = V
		I = f0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fX
	f1 = m.G1
	if V != 0 {
		goto dh
	}
	f2 = 29262
di:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f1 + f2
	kx = m.G34
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	kz = m.Env.PyErr_Format(m, ky, f1+55352, b+112)
	a = m.M
	E = c
	F = e
	G = d
	H = V
	I = f0
	goto c
aP:
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
	ag = fQ
	ah = fS
	goto s
dj:
	fL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fL {
		goto aS
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fM
	if fM != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aS:
	kt = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(kt)+112))
	V = m.T0[ct].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if V != 0 {
		goto dk
	}
	fX = 0
	goto aQ
aT:
	t = c
	u = g
	v = e
	w = d
	x = 0
	y = 1303
	goto b
de:
	A = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if A != 0 {
		goto dj
	}
	goto aT
aN:
	*(*int32)(unsafe.Add(a, uint32(cs))) = fI + 1
	aU = cs
	aV = fH
	goto aO
dl:
	bB = *(*int32)(unsafe.Add(a, uint32(g)+16))
	fF = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fF {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = fF + 1
dm:
	cr = *(*int32)(unsafe.Add(a, uint32(g)+20))
	fG = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741824 <= fG {
		aU = cr
		aV = bB
		goto aO
	}
	cs = cr
	fH = bB
	fI = fG
	goto aN
aM:
	if aT < 3 {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	km = m.G1
	kn = m.G34
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	kp = m.Env.PyErr_Format(m, ko, km+106534, b+80)
	a = m.M
	goto aT
dd:
	fB = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fB == 2 {
		goto dl
	}
	aT = fB
	goto aM
dn:
	cq = 0
	fC = 1303
	if aT < cq {
		t = c
		u = g
		v = e
		w = d
		x = cq
		y = fC
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aT
	fD = m.G1
	if aT == 1 {
		goto do
	}
	fE = 29262
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fD + fE
	kq = m.G34
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ks = m.Env.PyErr_Format(m, kr, fD+55352, b+96)
	a = m.M
	t = c
	u = g
	v = e
	w = d
	x = cq
	y = fC
	goto b
do:
	fE = 107070
	goto dp
dk:
	aW = m.T0[ct].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if aW == 0 {
		fX = 1
		goto aQ
	}
	fN = 0
	ku = m.T0[ct].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	kv = Fn1038(m, ku, 2)
	a = m.M
	if !(fN <= kv) {
		a7 = c
		at = aW
		a8 = fN
		a9 = e
		ba = d
		bb = V
		bc = A
		bd = 1303
		goto l
	}
	fO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fO {
		ag = aW
		ah = V
		goto s
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fP
	if fP != 0 {
		ag = aW
		ah = V
		goto s
	}
	fQ = aW
	fR = A
	fS = V
	goto aP
dg:
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fW
	if fW != 0 {
		D = ag
		n = ah
		goto e
	}
	cI = ag
	cJ = ah
	goto C
dh:
	f2 = 107070
	goto di
b2:
	cu = *(*int32)(unsafe.Add(a, uint32(R)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(R)+12))
	f3 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < f3 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = f3 + 1
dq:
	f4 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < f4 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = f4 + 1
dr:
	f5 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < f5 {
		goto aU
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = f6
	if f6 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aU:
	aX = cu
	f7 = 2
	ar = cv
	f8 = b + 248
	goto b3
b4:
	gd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	kC = m.G13
	if gd == kC {
		goto ds
	}
	kD = m.G11
	if gd != kD {
		goto dt
	}
	ge = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ge != 2 {
		aY = ge
		goto aV
	}
	gf = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(gf)))
	gg = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gg {
		gh = gf
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = gg + 1
	kE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	gh = kE
du:
	cw = *(*int32)(unsafe.Add(a, uint32(gh)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(cw)))
	if gi <= 1073741823 {
		cz = cw
		gq = bC
		gr = gi
		goto aW
	}
	aZ = cw
	a0 = bC
aX:
	gs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gs {
		ai = aZ
		aj = a0
		goto t
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gt
	if gt == 0 {
		gz = aZ
		gA = h
		gB = a0
		goto aY
	}
	ai = aZ
	aj = a0
t:
	if d == 0 {
		goto N
	}
	gC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gC {
		goto N
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gD
	if gD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	gE = *(*int32)(unsafe.Add(a, uint32(c)))
	if gE <= 1073741823 {
		goto dv
	}
	D = ai
	n = aj
	goto e
aZ:
	gH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gH {
		goto a0
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gI
	if gI != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
a0:
	gJ = 1301
	kP = Fn1035(m)
	a = m.M
	if kP != 0 {
		E = c
		F = e
		G = d
		H = W
		I = gJ
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gG
	gK = m.G1
	if W != 0 {
		goto dw
	}
	gL = 29262
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gK + gL
	kQ = m.G34
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	kS = m.Env.PyErr_Format(m, kR, gK+55352, b+160)
	a = m.M
	E = c
	F = e
	G = d
	H = W
	I = gJ
	goto c
aY:
	m.Env.X_Py_Dealloc(m, gA)
	a = m.M
	ai = gz
	aj = gB
	goto t
dy:
	gu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gu {
		goto a1
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gv
	if gv != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a1:
	kM = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(kM)+112))
	W = m.T0[cA].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if W != 0 {
		goto dz
	}
	gG = 0
	goto aZ
a2:
	t = c
	u = h
	v = e
	w = d
	x = 0
	y = 1301
	goto b
dt:
	B = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if B != 0 {
		goto dy
	}
	goto a2
aW:
	*(*int32)(unsafe.Add(a, uint32(cz))) = gr + 1
	aZ = cz
	a0 = gq
	goto aX
dA:
	bD = *(*int32)(unsafe.Add(a, uint32(h)+16))
	gn = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gn {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = gn + 1
dB:
	cy = *(*int32)(unsafe.Add(a, uint32(h)+20))
	gp = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741824 <= gp {
		aZ = cy
		a0 = bD
		goto aX
	}
	cz = cy
	gq = bD
	gr = gp
	goto aW
aV:
	if aY < 3 {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 2
	kF = m.G1
	kG = m.G34
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	kI = m.Env.PyErr_Format(m, kH, kF+106534, b+128)
	a = m.M
	goto a2
ds:
	gj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if gj == 2 {
		goto dA
	}
	aY = gj
	goto aV
dC:
	cx = 0
	gk = 1301
	if aY < cx {
		t = c
		u = h
		v = e
		w = d
		x = cx
		y = gk
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aY
	gl = m.G1
	if aY == 1 {
		goto dD
	}
	gm = 29262
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gl + gm
	kJ = m.G34
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	kL = m.Env.PyErr_Format(m, kK, gl+55352, b+144)
	a = m.M
	t = c
	u = h
	v = e
	w = d
	x = cx
	y = gk
	goto b
dD:
	gm = 107070
	goto dE
dz:
	a1 = m.T0[cA].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if a1 == 0 {
		gG = 1
		goto aZ
	}
	gw = 0
	kN = m.T0[cA].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	kO = Fn1038(m, kN, 2)
	a = m.M
	if !(gw <= kO) {
		a7 = c
		at = a1
		a8 = gw
		a9 = e
		ba = d
		bb = W
		bc = B
		bd = 1301
		goto l
	}
	gx = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gx {
		ai = a1
		aj = W
		goto t
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gy
	if gy != 0 {
		ai = a1
		aj = W
		goto t
	}
	gz = a1
	gA = B
	gB = W
	goto aY
dv:
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gF
	if gF == 0 {
		cI = ai
		cJ = aj
		goto C
	}
	D = ai
	n = aj
	goto e
dw:
	gL = 107070
	goto dx
bZ:
	cB = *(*int32)(unsafe.Add(a, uint32(S)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(S)+12))
	gM = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < gM {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = gM + 1
dF:
	gN = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < gN {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = gN + 1
dG:
	gO = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gO {
		goto a3
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gP
	if gP != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a3:
	a2 = cB
	gQ = 2
	as = cC
	gR = b + 248
	goto b0
b1:
	gW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	kV = m.G13
	if gW == kV {
		goto dH
	}
	kW = m.G11
	if gW != kW {
		goto dI
	}
	gX = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if gX != 2 {
		a3 = gX
		goto a4
	}
	gY = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(gY)))
	gZ = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gZ {
		g0 = gY
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = gZ + 1
	kX = *(*int32)(unsafe.Add(a, uint32(i)+12))
	g0 = kX
dJ:
	cD = *(*int32)(unsafe.Add(a, uint32(g0)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if g1 <= 1073741823 {
		cG = cD
		g8 = bE
		g9 = g1
		goto a5
	}
	a4 = cD
	a5 = bE
a6:
	ha = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ha {
		ak = a4
		al = a5
		goto u
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hb
	if hb == 0 {
		hh = a4
		hi = i
		hj = a5
		goto a7
	}
	ak = a4
	al = a5
u:
	if d == 0 {
		goto O
	}
	hk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hk {
		goto O
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hl
	if hl != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	hm = *(*int32)(unsafe.Add(a, uint32(c)))
	if hm <= 1073741823 {
		goto dK
	}
	D = ak
	n = al
	goto e
a7:
	m.Env.X_Py_Dealloc(m, hi)
	a = m.M
	ak = hh
	al = hj
	goto u
dL:
	hc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hc {
		goto a8
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hd
	if hd != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a8:
	k5 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(k5)+112))
	X = m.T0[cH].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if X != 0 {
		goto dM
	}
	ht = 0
	goto ao
a9:
	t = c
	u = i
	v = e
	w = d
	x = 0
	y = 1299
	goto b
dI:
	C = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if C != 0 {
		goto dL
	}
	goto a9
a5:
	*(*int32)(unsafe.Add(a, uint32(cG))) = g9 + 1
	a4 = cG
	a5 = g8
	goto a6
dN:
	bF = *(*int32)(unsafe.Add(a, uint32(i)+16))
	g6 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < g6 {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = g6 + 1
dO:
	cF = *(*int32)(unsafe.Add(a, uint32(i)+20))
	g7 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741824 <= g7 {
		a4 = cF
		a5 = bF
		goto a6
	}
	cG = cF
	g8 = bF
	g9 = g7
	goto a5
a4:
	if a3 < 3 {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	kY = m.G1
	kZ = m.G34
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k1 = m.Env.PyErr_Format(m, k0, kY+106534, b+32)
	a = m.M
	goto a9
dH:
	g2 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if g2 == 2 {
		goto dN
	}
	a3 = g2
	goto a4
dP:
	cE = 0
	g3 = 1299
	if a3 < cE {
		t = c
		u = i
		v = e
		w = d
		x = cE
		y = g3
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a3
	g4 = m.G1
	if a3 == 1 {
		goto dQ
	}
	g5 = 29262
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g4 + g5
	k2 = m.G34
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	k4 = m.Env.PyErr_Format(m, k3, g4+55352, b+48)
	a = m.M
	t = c
	u = i
	v = e
	w = d
	x = cE
	y = g3
	goto b
dQ:
	g5 = 107070
	goto dR
dM:
	a6 = m.T0[cH].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if a6 == 0 {
		ht = 1
		goto ao
	}
	he = 0
	k6 = m.T0[cH].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	k7 = Fn1038(m, k6, 2)
	a = m.M
	if !(he <= k7) {
		a7 = c
		at = a6
		a8 = he
		a9 = e
		ba = d
		bb = X
		bc = C
		bd = 1299
		goto l
	}
	hf = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hf {
		ak = a6
		al = X
		goto u
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hg
	if hg != 0 {
		ak = a6
		al = X
		goto u
	}
	hh = a6
	hi = C
	hj = X
	goto a7
dK:
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hn
	if hn != 0 {
		D = ak
		n = al
		goto e
	}
	cI = ak
	cJ = al
	goto C
ba:
	goto bW
bX:
	lc = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = e
	hq = 0
	bH = m.Env.PyObject_VectorcallMethod(m, ld, b+248, int32(-2147483646), hq)
	a = m.M
	if bH == hq {
		goto ba
	}
	hr = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hr {
		c = D
		d = n
		goto i
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hs
	if hs != 0 {
		c = D
		d = n
		goto i
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	c = D
	d = n
	goto i
aq:
	lb = m.Env.PyList_Append(m, e, n)
	a = m.M
	if 0 <= lb {
		c = D
		d = n
		goto i
	}
	goto ba
bU:
	hy = 107070
	goto bV
}
func Fn3665(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cQ, hP, b, hQ, b0, b1, cR, hR, hS, O, bd, hT, hU, hV, be, cS int32
	var q, b2, cT, hW, b3, hX, aQ, cU, bf, hY, hZ, h0, cV, cW, cX, h1 int32
	var h2, h3, bg, b4, bh, P, h4, cY, h5, cZ, h6, h7, A, c0, c1, h8 int32
	var h9, bi, b5, c2, c3, c4, c5, c6, aR, as, c7, b6, r, c8, c9, da int32
	var db, b7, dc, dd, ia, de, df, Q, ib, dg, dh, di, f, ic, dj, dk int32
	var R, dl, dm, dn, bj, id, do, S, ie, bk, b8, dp, dq, dr, ds, at int32
	var aS, dt, du, b9, aT, dv, dw, dx, dy, dz, dA, dB, dC, dD, bl, bm int32
	var ig, ca, T, ih, dE, cb, dF, cc, dG, ii, B, bn, C, dH, ij, cd int32
	var ik, aU, dI, dJ, il, im, in, dK, E, io, dL, ip, dM, iq, ir, U int32
	var bo, dN, dO, dP, is, it, F, iu, iv, iw, ix, iy, ce, dQ, dR, aV int32
	var dS, dT, cf, dU, iz, cg, dV, iA, au, bp, iB, iC, s, aW, dW, dX int32
	var dY, dZ, iD, ch, iE, aX, d0, d1, iF, iG, iH, d2, ci, iI, iJ, d3 int32
	var d4, iK, iL, d5, d6, d7, av, V, iM, d8, iN, d9, iO, iP, G, ea int32
	var eb, iQ, iR, cj, ck, ec, ed, ee, ef, W, aw, eg, eh, ei, iS, aY int32
	var ej, iT, ek, el, cl, em, en, eo, ep, eq, bq, cm, cn, ax, er, es int32
	var et, d, eu, iU, co, iV, aZ, ev, ew, iW, iX, iY, ex, cp, I, iZ int32
	var ey, i0, ez, i1, i2, ay, eA, i3, i4, az, a0, eB, eC, cq, cr, eD int32
	var eE, br, J, X, bs, eF, c, eG, eH, eI, eJ, eK, eL, cs, eM, i5 int32
	var i6, eN, i7, i8, i9, bt, eO, eP, h, ja, eQ, jb, jc, eR, jd, je int32
	var jf, Y, eS, a1, jg, eT, eU, eV, jh, ct, ji, a2, eW, eX, jj, jk int32
	var jl, eY, i, eZ, jm, jn, e0, jo, jp, jq, g, a3, jr, e1, js, jt int32
	var ju, jv, a4, e2, e3, cu, jw, cv, e4, e5, H, jx, e6, jy, e7, jz int32
	var jA, e8, jB, cw, jC, jD, e9, Z, fa, fb, fc, fd, jE, cx, jF, jG int32
	var fe, ff, fg, fh, fi, fj, jH, e, fk, fl, fm, fn, fo, jI, cy, jJ int32
	var bu, fp, fq, jK, jL, jM, fr, fs, ft, jN, cz, jO, a5, fu, fv, jP int32
	var jQ, jR, fw, p, fx, jS, cA, jT, a6, fy, fz, jU, jV, jW, fA, K int32
	var fB, jX, cB, jY, a7, fC, fD, jZ, j0, j1, fE, D, fF, fG, fH, fI int32
	var j2, j3, j4, j5, a8, fJ, fK, j6, j7, a9, ba, fL, fM, cC, cD, fN int32
	var fO, bv, L, aa, bw, fP, ab, fQ, fR, fS, fT, cE, fU, fV, fW, fX int32
	var fY, j8, fZ, j9, f0, ka, kb, ac, ad, kc, kd, bx, cF, f1, f2, f3 int32
	var f4, by, f5, f6, bb, ke, N, f7, ae, f8, f9, ga, gb, gc, gd, ge int32
	var gf, gg, cG, cH, cI, cJ, gh, kf, gi, kg, gj, kh, ki, gk, gl, gm int32
	var gn, gp, kj, gq, kk, gr, kl, km, kn, gs, ko, kp, kq, kr, af, gt int32
	var gu, gv, gw, gx, cK, ag, ah, ai, aj, ak, al, aA, bz, bA, bB, bC int32
	var bD, bE, gy, gz, bF, bG, bH, bI, bJ, bK, gA, am, bL, bM, aB, bN int32
	var bO, bP, an, gB, gC, gD, gE, gF, gG, gH, aC, aD, aE, gI, j, k int32
	var l, n, o, cL, cM, cN, t, u, v, ao, bQ, bR, gJ, gK, gL, gM int32
	var gN, bS, gO, gP, bT, gQ, gR, gS, aF, aG, aH, aI, ks, gT, kt, ku int32
	var kv, gU, kw, kx, ky, kz, w, gV, gW, gX, gY, kA, kB, kC, kD, kE int32
	var cO, gZ, g0, kF, cP, g1, bU, g2, g3, g4, g5, g6, g7, g8, g9, ha int32
	var hb, hc, hd, he, hf, hg, bV, hh, hi, hj, hk, hl, hm, hn, ho, hp int32
	var hq, hr, ap, aq, ar, hs, ht, hu, hv, hw, hx, hy, x, y, z, bW int32
	var hz, hA, aJ, aK, aL, bX, hB, hC, bY, hD, hE, hF, aM, aN, aO, aP int32
	var hG, hH, hI, hJ, hK, hL, bZ, hM, hN, hO, bc int32
	var kG int64
	_, _ = hV, h0
	cQ = 0
	hP = m.G0
	b = hP - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cQ
	hQ = m.G1
	kG = *(*int64)(unsafe.Add(a, uint32(hQ)+uint32(_consts[395])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = kG
	if l3 == cQ {
		goto U
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b0 < 0 {
		goto c
	}
	if b0 == 0 {
		goto U
	}
	switch l2 {
	case 0:
		goto V
	case 1:
		goto bf
	default:
	}
bg:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	bf = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bf + 82403
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bf + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bf + 107070
	hY = m.G16
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = m.Env.PyErr_Format(m, hZ, bf+106450, b)
	a = m.M
c:
	hO = m.G1
	Fn3552(m, hO+82373, 141, hO+3459)
	a = m.M
	bc = 0
i:
	m.G0 = b + 80
	return bc
l:
	if aP == 0 {
		goto m
	}
	hG = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hG {
		goto m
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hH
	if hH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
m:
	if aN == 0 {
		goto n
	}
	hI = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hI {
		goto n
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = hJ
	if hJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
n:
	if aO == 0 {
		goto o
	}
	hK = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < hK {
		goto o
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = hL
	if hL != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
o:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bZ == 0 {
		bc = aM
		goto i
	}
	hM = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < hM {
		bc = aM
		goto i
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = hN
	if hN != 0 {
		bc = aM
		goto i
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	bc = aM
	goto i
d:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bX == 0 {
		goto p
	}
	hB = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < hB {
		goto p
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = hC
	if hC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
p:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bY == 0 {
		goto q
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < hD {
		goto q
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = hE
	if hE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
q:
	hF = m.G1
	Fn3552(m, hF+82373, 142, hF+3459)
	a = m.M
	aM = 0
	aN = aJ
	aO = aK
	aP = aL
	goto l
W:
	h4 = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[396])))
	h5 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(h5)+72))
	if cZ == 0 {
		goto bh
	}
	h6 = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, P, cY)
	a = m.M
	A = h6
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	if A != 0 {
		goto bj
	}
	dc = 0
bk:
	dd = 0
	x = dd
	y = dd
	z = dc
b:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bW == 0 {
		aJ = x
		aK = y
		aL = z
		goto d
	}
	hz = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < hz {
		aJ = x
		aK = y
		aL = z
		goto d
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = hA
	if hA != 0 {
		aJ = x
		aK = y
		aL = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
	aJ = x
	aK = y
	aL = z
	goto d
bl:
	cX = m.Env.PyErr_Occurred(m)
	a = m.M
	if cX == 0 {
		goto X
	}
	h1 = m.G20
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	h3 = m.Env.PyErr_GivenExceptionMatches(m, cX, h2)
	a = m.M
	if h3 != 0 {
		goto bm
	}
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bg
	aJ = bg
	aK = bg
	aL = bg
	goto d
bn:
	if O == 0 {
		goto c
	}
	cV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cV {
		goto c
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cW
	if cW != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto c
r:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b2
	cT = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[397])))
	b3 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[398])))
	hX = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, hW, b3, hX)
	a = m.M
	if aQ == b2 {
		goto bl
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cU {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cU + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aQ
	P = aQ
	goto W
U:
	if l2 != 1 {
		goto bg
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	cS = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cS {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cS + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = be
	q = be
	goto r
V:
	hR = m.G1
	hS = Fn3650(m, l3, l1+l2<<2, b+56, b+52, l2, b0, hR+82403)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if hS < 0 {
		goto bn
	}
	if l2 != 0 {
		q = O
		goto r
	}
	if O != 0 {
		q = O
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	bd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bd + 82403
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bd + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bd + 107070
	hT = m.G16
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = m.Env.PyErr_Format(m, hU, bd+106450, b+32)
	a = m.M
	goto c
bf:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cR = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < cR {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = cR + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b1
	goto V
X:
	b4 = Fn3555(m, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b4
	bh = 0
	if b4 == bh {
		aJ = bh
		aK = bh
		aL = bh
		goto d
	}
	P = b4
	goto W
bm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
bh:
	h7 = m.Env.PyObject_GetAttr(m, P, cY)
	a = m.M
	A = h7
	goto bi
br:
	ia = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(r)+4))
	df = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[399])))
	Q = m.Env.X_PyType_Lookup(m, de, df)
	a = m.M
	if Q == 0 {
		goto bs
	}
	ib = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(ib)+136))
	if dg != 0 {
		goto bt
	}
	dh = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dh {
		f = Q
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = dh + 1
	f = Q
Y:
	ic = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[400])))
	R = m.Env.X_PyType_Lookup(m, dj, dk)
	a = m.M
	if R == 0 {
		goto bu
	}
	dl = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+136))
	if dm != 0 {
		goto bv
	}
	dn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dn {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = dn + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	do = dl
	S = R
bx:
	ie = m.G32
	if do == ie {
		goto by
	}
	at = 0
	aS = S
	dt = b + 60
	du = -2147483648
bz:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = at
	aT = Fn3548(m, aS, dt, du, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	if at == b9 {
		goto s
	}
	dv = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dv {
		goto s
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dw
	if dw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
s:
	dx = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dx {
		goto Z
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dy
	if dy != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
Z:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dz
	if aT == dz {
		goto t
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dA {
		goto aa
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dB
	if dB != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	dC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dC {
		goto ab
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dD
	if dD != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ab:
	bl = b + 60
	bm = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ig = *(*int32)(unsafe.Add(a, uint32(bm)+92))
	ca = ig
bA:
	T = *(*int32)(unsafe.Add(a, uint32(ca)))
	if T == 0 {
		goto bB
	}
	ih = m.G5
	if T != ih {
		goto bC
	}
bB:
	dE = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	if dE != 0 {
		ca = dE
		goto bA
	}
	cb = 0
	B = cb
	bn = cb
	C = cb
bD:
	dH = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[397])))
	cd = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[401])))
	ik = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, ij, cd, ik)
	a = m.M
	if aU == 0 {
		goto bE
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dI {
		E = aU
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = dI + 1
	E = aU
ac:
	io = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[402])))
	ip = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(ip)+72))
	if dM == 0 {
		goto bF
	}
	iq = m.T0[dM].(func(*base.Module, int32, int32) int32)(m, E, dL)
	a = m.M
	U = iq
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	if U != 0 {
		goto bH
	}
	bo = 0
	ag = E
	ah = bo
	ai = bo
	aj = bo
	ak = bo
	al = 147
e:
	aA = ag
	bz = ah
	bA = ai
	bB = aj
	bC = ak
	bD = al
	bE = 0
u:
	gy = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gy {
		goto ad
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gz
	if gz != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ad:
	bF = bz
	bG = bE
	bH = bA
	bI = bB
	bJ = bC
	bK = bD
ae:
	if bG != 0 {
		goto bI
	}
	j = bF
	k = bH
	l = bI
	n = bJ
	o = bK
a:
	t = j
	u = k
	v = n
	ao = l
	bQ = o
v:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bR == 0 {
		goto w
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < gJ {
		goto w
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = gK
	if gK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
w:
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gL
	if ao == gL {
		goto x
	}
	gM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gM {
		goto x
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gN
	if gN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
x:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bS == 0 {
		goto y
	}
	gO = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < gO {
		goto y
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = gP
	if gP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
y:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bT == 0 {
		goto z
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < gQ {
		goto z
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = gR
	if gR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
z:
	gS = m.G1
	Fn3552(m, gS+82373, bQ, gS+3459)
	a = m.M
	Fn3667(m, bm, b+72, b+76, b+68)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	aI = m.Env.PyTuple_FromArray(m, b+56, int32(3))
	a = m.M
	if aI == 0 {
		goto A
	}
	ks = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(ks)+64))
	if gT != 0 {
		goto bJ
	}
	kt = m.Env.PyObject_Call(m, f, aI, int32(0))
	a = m.M
	w = kt
af:
	gV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gV {
		goto ag
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gW
	if gW != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ag:
	gX = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gX {
		goto ah
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gY
	if gY != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ah:
	if w == 0 {
		goto A
	}
	kA = m.G26
	if w == kA {
		goto ai
	}
	kB = m.G14
	if w == kB {
		goto ai
	}
	kC = m.G5
	if w != kC {
		goto bK
	}
ai:
	kD = m.G26
	cO = base.B2i32(w == kD)
bL:
	gZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gZ {
		goto aj
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = g0
	if g0 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aj:
	if cO < 0 {
		goto A
	}
	if cO != 0 {
		goto bM
	}
	kF = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn3577(m, kF, aF, aG, aH)
	a = m.M
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cP
A:
	g1 = *(*int32)(unsafe.Add(a, uint32(bm)+92))
	bU = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = bn
	if bU == 0 {
		goto B
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < g2 {
		goto B
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = g3
	if g3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
B:
	if C == 0 {
		goto C
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < g4 {
		goto C
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = g5
	if g5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
C:
	if B == 0 {
		x = t
		y = u
		z = v
		goto b
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < g6 {
		x = t
		y = u
		z = v
		goto b
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = g7
	if g7 == 0 {
		hv = B
		hw = t
		hx = u
		hy = v
		goto ak
	}
	x = t
	y = u
	z = v
	goto b
bj:
	c0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c0 {
		goto al
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c1
	if c1 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	h8 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	h9 = m.G32
	if h8 == h9 {
		goto bN
	}
	c6 = b + 60
	aR = A
	as = 0
	c7 = -2147483648
bO:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = as
	r = Fn3548(m, aR, c6, c7, b6)
	a = m.M
	if as == b6 {
		goto D
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c8 {
		goto D
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c9
	if c9 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
D:
	da = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < da {
		goto am
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = db
	if db != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
am:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b7
	if r != 0 {
		goto br
	}
	dc = b7
	goto bk
bN:
	bi = *(*int32)(unsafe.Add(a, uint32(A)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < c2 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = c2 + 1
bP:
	c3 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < c3 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = c3 + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	c4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c4 {
		goto an
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c5
	if c5 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
an:
	c6 = b + 56
	aR = bi
	as = b5
	c7 = 1
	goto bO
ak:
	m.Env.X_Py_Dealloc(m, hv)
	a = m.M
	x = hw
	y = hx
	z = hy
	goto b
f:
	hs = m.G5
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	if 1073741823 < ht {
		aM = hs
		aN = ap
		aO = aq
		aP = ar
		goto l
	}
	hu = m.G5
	*(*int32)(unsafe.Add(a, uint32(hu))) = ht + 1
	aM = hu
	aN = ap
	aO = aq
	aP = ar
	goto l
ao:
	m.Env.X_Py_Dealloc(m, ho)
	a = m.M
	ap = hp
	aq = hq
	ar = hr
	goto f
E:
	cN = 0
	t = cN
	u = cN
	v = cN
	ao = cL
	bQ = cM
	goto v
ap:
	cL = 0
	cM = 147
	goto E
g:
	gI = 0
	j = gI
	k = gI
	l = aC
	n = aD
	o = aE
	goto a
aq:
	aC = 0
	aD = s
	aE = 150
	goto g
ar:
	j = c
	k = 0
	l = eO
	n = d
	o = eP
	goto a
as:
	gH = 0
	j = c
	k = gH
	l = gH
	n = d
	o = 161
	goto a
j:
	gB = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gB {
		goto at
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gC
	if gC != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
at:
	if an == 0 {
		goto F
	}
	gD = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gD {
		goto F
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gE
	if gE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
F:
	if am == 0 {
		goto G
	}
	gF = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gF {
		goto G
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gG
	if gG != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
G:
	j = bL
	k = bM
	l = bN
	n = bO
	o = bP
	goto a
au:
	eu = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[397])))
	co = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[403])))
	iV = *(*int32)(unsafe.Add(a, uint32(co)+12))
	aZ = m.Env.X_PyDict_GetItem_KnownHash(m, iU, co, iV)
	a = m.M
	if aZ == 0 {
		goto bR
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ev {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ev + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aZ
	I = aZ
bT:
	iZ = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[404])))
	i0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(i0)+72))
	if ez == 0 {
		goto bU
	}
	i1 = m.T0[ez].(func(*base.Module, int32, int32) int32)(m, q, ey)
	a = m.M
	ay = i1
bV:
	eA = 155
	if ay != 0 {
		goto bW
	}
	aC = 0
	aD = d
	aE = eA
	goto g
av:
	iM = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[405])))
	iN = *(*int32)(unsafe.Add(a, uint32(V)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(iN)+72))
	if d9 == 0 {
		goto bX
	}
	iO = m.T0[d9].(func(*base.Module, int32, int32) int32)(m, V, d8)
	a = m.M
	G = iO
bY:
	if G == 0 {
		goto aq
	}
	ea = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ea {
		goto aw
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eb
	if eb != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aw:
	iQ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	iR = m.G32
	if iQ == iR {
		goto bZ
	}
	W = 0
	aw = G
	eg = -2147483647
	eh = bl
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	ei = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iS
	aY = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aY
	if aY != 0 {
		goto b1
	}
	cm = W
	cn = aw
b2:
	ax = 0
	er = 150
	if cm != 0 {
		aA = cm
		bz = ax
		bA = ax
		bB = cn
		bC = s
		bD = er
		bE = ax
		goto u
	}
	bF = ax
	bG = ax
	bH = ax
	bI = cn
	bJ = s
	bK = er
	goto ae
h:
	d5 = 0
	d6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d6 {
		x = d5
		y = d5
		z = b7
		goto b
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d7
	av = 0
	if d7 != 0 {
		x = av
		y = av
		z = av
		goto b
	}
	hv = r
	hw = av
	hx = av
	hy = av
	goto ak
bs:
	iK = m.G4
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	m.Env.PyErr_SetObject(m, iL, df)
	a = m.M
	goto h
bt:
	di = m.T0[dg].(func(*base.Module, int32, int32, int32) int32)(m, Q, r, de)
	a = m.M
	if di == 0 {
		goto h
	}
	f = di
	goto Y
t:
	d3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d3 {
		goto h
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d4
	if d4 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto h
bu:
	iI = m.G4
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	m.Env.PyErr_SetObject(m, iJ, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto t
bv:
	bj = m.T0[dm].(func(*base.Module, int32, int32, int32) int32)(m, R, r, dj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bj
	if bj == 0 {
		goto t
	}
	id = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	do = id
	S = bj
	goto bx
by:
	bk = *(*int32)(unsafe.Add(a, uint32(S)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < dp {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = dp + 1
b3:
	dq = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dq {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dq + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bk
	dr = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dr {
		goto ax
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ds
	if ds != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ax:
	at = b8
	aS = bk
	dt = b + 56
	du = 1
	goto bz
bC:
	dF = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dF {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = dF + 1
b5:
	cc = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < dG {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = dG + 1
b6:
	ii = m.Env.PyException_GetTraceback(m, T)
	a = m.M
	B = ii
	bn = T
	C = cc
	goto bD
bE:
	dJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dJ == 0 {
		goto b7
	}
	il = m.G20
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = m.Env.PyErr_GivenExceptionMatches(m, dJ, im)
	a = m.M
	if in == 0 {
		goto ap
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b7:
	dK = Fn3555(m, cd)
	a = m.M
	if dK == 0 {
		goto ap
	}
	E = dK
	goto ac
bF:
	ir = m.Env.PyObject_GetAttr(m, E, dL)
	a = m.M
	U = ir
	goto bG
bH:
	dN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dN {
		goto ay
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dO
	if dO != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ay:
	dP = 147
	is = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[408])))
	F = m.Env.PyObject_RichCompare(m, U, it, int32(5))
	a = m.M
	if F == 0 {
		cL = 0
		cM = dP
		goto E
	}
	iu = m.G26
	if F == iu {
		goto az
	}
	iv = m.G14
	if F == iv {
		goto az
	}
	iw = m.G5
	if F != iw {
		goto b8
	}
az:
	ix = m.G26
	ce = base.B2i32(F == ix)
b9:
	dQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dQ {
		goto aA
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dR
	if dR != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aA:
	aV = 0
	if ce < aV {
		t = aV
		u = aV
		v = aV
		ao = aV
		bQ = dP
		goto v
	}
	dS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dS {
		goto aB
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dT
	if dT != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aB:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cf
	if ce == cf {
		d = cf
		goto au
	}
	dU = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iz
	cg = 0
	dV = 148
	iA = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[410])))
	au = Fn3540(m, iA, b+56, 1)
	a = m.M
	if au == cg {
		cL = cg
		cM = dV
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	bp = 0
	iB = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[409])))
	s = Fn3541(m, au, iC)
	a = m.M
	if s == bp {
		t = bp
		u = bp
		v = bp
		ao = cg
		bQ = dV
		goto v
	}
	aW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aW {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aW + 1
	if aW == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aW
	if aW != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	dW = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dW {
		goto aC
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dX
	if dX != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aC:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dY
	dZ = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[397])))
	ch = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[398])))
	iE = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	aX = m.Env.X_PyDict_GetItem_KnownHash(m, iD, ch, iE)
	a = m.M
	if aX == dY {
		goto ca
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < d0 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = d0 + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aX
	V = aX
	goto av
b8:
	iy = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	ce = iy
	goto b9
ca:
	d1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d1 == 0 {
		goto aD
	}
	iF = m.G20
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = m.Env.PyErr_GivenExceptionMatches(m, d1, iG)
	a = m.M
	if iH != 0 {
		goto cc
	}
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d2
	aC = d2
	aD = s
	aE = 150
	goto g
aD:
	ci = Fn3555(m, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ci
	if ci != 0 {
		V = ci
		goto av
	}
	goto aq
cc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
bX:
	iP = m.Env.PyObject_GetAttr(m, V, d8)
	a = m.M
	G = iP
	goto bY
bZ:
	cj = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ec {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = ec + 1
cd:
	ed = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ed {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = ed + 1
ce:
	ee = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ee {
		goto aE
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ef
	if ef != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aE:
	W = ck
	aw = cj
	eg = 2
	eh = b + 56
	goto b0
cf:
	es = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < es {
		goto aF
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = et
	if et != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	d = s
	goto au
b1:
	ej = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ej {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = ej + 1
cg:
	iT = m.Env.PyObject_Vectorcall(m, aw, eh, eg, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iT
	if W == 0 {
		goto I
	}
	ek = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ek {
		goto I
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = el
	if el != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
I:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+76))
	em = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < em {
		goto aG
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = en
	if en != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
aG:
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ep {
		goto aH
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eq
	if eq != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aH:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bq != 0 {
		goto cf
	}
	cm = 0
	cn = eo
	goto b2
bR:
	ew = m.Env.PyErr_Occurred(m)
	a = m.M
	if ew == 0 {
		goto aI
	}
	iW = m.G20
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = m.Env.PyErr_GivenExceptionMatches(m, ew, iX)
	a = m.M
	if iY != 0 {
		goto ch
	}
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ex
	aC = ex
	aD = d
	aE = 155
	goto g
aI:
	cp = Fn3555(m, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cp
	if cp != 0 {
		I = cp
		goto bT
	}
	aC = 0
	aD = d
	aE = 155
	goto g
ch:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aI
bU:
	i2 = m.Env.PyObject_GetAttr(m, q, ey)
	a = m.M
	ay = i2
	goto bV
bW:
	i3 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	i4 = m.G32
	if i3 == i4 {
		goto ci
	}
	br = -2147483647
	J = 0
	X = I
	bs = bl
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	eF = 0
	c = Fn3548(m, X, bs, br, eF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	if J == eF {
		goto K
	}
	eG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eG {
		goto K
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eH
	if eH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
K:
	eI = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eI {
		goto aJ
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eJ
	if eJ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aJ:
	eK = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eK {
		goto aK
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eL
	if eL != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aK:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cs
	if c == cs {
		aC = cs
		aD = d
		aE = eA
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	eM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i5 = m.G9
	i6 = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[411])))
	if eM == i5 {
		goto cj
	}
	i7 = m.G10
	if eM != i7 {
		goto ck
	}
cj:
	i8 = Fn3666(m, c, eN)
	a = m.M
	bt = i8
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bt
	eO = 0
	eP = 157
	if bt == eO {
		goto ar
	}
	h = m.Env.PyList_New(m, int32(1))
	a = m.M
	if h == 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	ja = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(ja))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jb = m.G9
	jc = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[412])))
	if eQ == jb {
		goto cm
	}
	jd = m.G10
	if eQ != jd {
		goto cn
	}
cm:
	je = Fn3666(m, c, eR)
	a = m.M
	Y = je
co:
	if Y != 0 {
		goto cp
	}
	eS = 0
	j = c
	k = eS
	l = eS
	n = d
	o = 158
	goto a
ci:
	az = *(*int32)(unsafe.Add(a, uint32(I)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	eB = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eB {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = eB + 1
cq:
	eC = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eC {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = eC + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = az
	cq = 2
	cr = b + 56
	eD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eD {
		br = cq
		J = a0
		X = az
		bs = cr
		goto J
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eE
	if eE != 0 {
		br = cq
		J = a0
		X = az
		bs = cr
		goto J
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	br = cq
	J = a0
	X = az
	bs = cr
	goto J
ck:
	i9 = m.Env.PyObject_GetItem(m, c, eN)
	a = m.M
	bt = i9
	goto cl
cn:
	jf = m.Env.PyObject_GetItem(m, c, eR)
	a = m.M
	Y = jf
	goto co
cp:
	a1 = 0
	jg = m.Env.PyList_Extend(m, h, Y)
	a = m.M
	if !(a1 <= jg) {
		ag = Y
		ah = c
		ai = a1
		aj = 0
		ak = d
		al = 158
		goto e
	}
	eT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eT {
		goto aL
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eU
	if eU != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aL:
	eV = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[397])))
	ct = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[413])))
	ji = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, jh, ct, ji)
	a = m.M
	if a2 == 0 {
		goto cs
	}
	eW = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eW {
		i = a2
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = eW + 1
	i = a2
aM:
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jm = m.G9
	jn = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[414])))
	if eZ == jm {
		goto ct
	}
	jo = m.G10
	if eZ != jo {
		goto cu
	}
ct:
	jp = Fn3666(m, c, e0)
	a = m.M
	g = jp
cv:
	a3 = 161
	if g == 0 {
		goto L
	}
	jr = m.G1
	e1 = m.G5
	js = m.G16
	if g != e1 {
		goto cw
	}
	fh = jr + 67162
	fi = e1
	fj = js
cx:
	jH = *(*int32)(unsafe.Add(a, uint32(fj)))
	m.Env.PyErr_SetString(m, jH, fh)
	a = m.M
	ag = i
	ah = c
	ai = a1
	aj = fi
	ak = d
	al = a3
	goto e
cs:
	eX = m.Env.PyErr_Occurred(m)
	a = m.M
	if eX == 0 {
		goto cy
	}
	jj = m.G20
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	jl = m.Env.PyErr_GivenExceptionMatches(m, eX, jk)
	a = m.M
	if jl == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cy:
	eY = Fn3555(m, ct)
	a = m.M
	if eY == 0 {
		goto as
	}
	i = eY
	goto aM
cu:
	jq = m.Env.PyObject_GetItem(m, c, e0)
	a = m.M
	g = jq
	goto cv
L:
	ag = i
	ah = c
	ai = a1
	aj = 0
	ak = d
	al = a3
	goto e
aN:
	e = m.Env.PyList_AsTuple(m, h)
	a = m.M
	fk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fk {
		goto aO
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fl
	if fl != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	if e != 0 {
		goto cz
	}
	fm = 0
	j = c
	k = fm
	l = fm
	n = d
	o = eP
	goto a
cw:
	jt = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ju = m.G9
	if jt != ju {
		goto cA
	}
	jv = *(*int32)(unsafe.Add(a, uint32(g)))
	if jv != 1 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	H = g
k:
	jx = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[415])))
	jy = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(jy)+64))
	if e7 == 0 {
		goto cC
	}
	jz = m.G1
	jA = m.Env.Py_EnterRecursiveCall(m, jz+14230)
	a = m.M
	if jA != 0 {
		goto L
	}
	e8 = m.T0[e7].(func(*base.Module, int32, int32, int32) int32)(m, i, e6, H)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if e8 != 0 {
		Z = e8
		goto aP
	}
	jB = m.G1
	cw = 0
	jC = m.G24
	jD = m.Env.PyErr_Occurred(m)
	a = m.M
	if jD == cw {
		goto cD
	}
	ag = i
	ah = c
	ai = 0
	aj = cw
	ak = d
	al = a3
	goto e
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cu
	jw = m.G9
	cv = Fn3548(m, jw, b+60, -2147483647, cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cv
	if cv != 0 {
		goto cE
	}
	aA = i
	bz = c
	bA = 0
	bB = g
	bC = d
	bD = a3
	bE = cu
	goto u
cB:
	a4 = m.Env.PyDict_Copy(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a4
	if a4 == 0 {
		ag = i
		ah = c
		ai = a1
		aj = g
		ak = d
		al = a3
		goto e
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if !(e2 <= 1073741823) {
		H = a4
		goto k
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = e3
	if e3 != 0 {
		H = a4
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	H = a4
	goto k
cE:
	e4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < e4 {
		goto aQ
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = e5
	if e5 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aQ:
	H = cv
	goto k
cD:
	fh = jB + 53042
	fi = cw
	fj = jC
	goto cx
aP:
	fa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fa {
		goto aR
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fb
	if fb != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aR:
	fc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fc {
		goto aS
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fd
	if fd != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	jE = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cx = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if jE <= cx {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cx + 1
	jF = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(jF+cx<<2))) = Z
	goto aN
cC:
	e9 = m.Env.PyObject_Call(m, i, e6, H)
	a = m.M
	if e9 == 0 {
		goto L
	}
	Z = e9
	goto aP
cF:
	jG = m.Env.PyList_Append(m, h, Z)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fe {
		goto aT
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ff
	if ff != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aT:
	fg = 0
	if fg <= jG {
		goto aN
	}
	j = c
	k = fg
	l = Z
	n = d
	o = 161
	goto a
cz:
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fn
	fo = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[397])))
	cy = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[416])))
	jJ = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	bu = m.Env.X_PyDict_GetItem_KnownHash(m, jI, cy, jJ)
	a = m.M
	if bu == fn {
		goto cG
	}
	fp = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fp {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = fp + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bu
cI:
	ft = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[397])))
	cz = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[417])))
	jO = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, jN, cz, jO)
	a = m.M
	if a5 == 0 {
		goto cJ
	}
	fu = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fu {
		p = a5
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = fu + 1
	p = a5
aU:
	fx = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[397])))
	cA = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[418])))
	jT = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, jS, cA, jT)
	a = m.M
	if a6 == 0 {
		goto cK
	}
	fy = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fy {
		K = a6
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = fy + 1
	K = a6
aV:
	fB = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[397])))
	cB = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[419])))
	jY = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	a7 = m.Env.X_PyDict_GetItem_KnownHash(m, jX, cB, jY)
	a = m.M
	if a7 == 0 {
		goto cL
	}
	fC = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fC {
		D = a7
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = fC + 1
	D = a7
aW:
	fF = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+52))
	fH = *(*int32)(unsafe.Add(a, uint32(fF)+56))
	if fH == 0 {
		goto aX
	}
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+4))
	if fI == 0 {
		goto aX
	}
	j2 = m.T0[fI].(func(*base.Module, int32, int32) int32)(m, D, e)
	a = m.M
	a8 = j2
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	if a8 != 0 {
		goto cM
	}
	am = D
	bL = c
	bM = e
	aB = p
	bN = 0
	bO = d
	bP = 164
	an = K
	goto j
cG:
	fq = m.Env.PyErr_Occurred(m)
	a = m.M
	if fq == 0 {
		goto aZ
	}
	jK = m.G20
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	jM = m.Env.PyErr_GivenExceptionMatches(m, fq, jL)
	a = m.M
	if jM != 0 {
		goto cN
	}
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fr
	j = c
	k = e
	l = fr
	n = d
	o = 163
	goto a
aZ:
	fs = Fn3555(m, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fs
	if fs != 0 {
		goto cI
	}
	j = c
	k = e
	l = 0
	n = d
	o = 163
	goto a
cN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aZ
a0:
	j = c
	k = e
	l = 0
	n = d
	o = 164
	goto a
cJ:
	fv = m.Env.PyErr_Occurred(m)
	a = m.M
	if fv == 0 {
		goto cO
	}
	jP = m.G20
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	jR = m.Env.PyErr_GivenExceptionMatches(m, fv, jQ)
	a = m.M
	if jR == 0 {
		goto a0
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cO:
	fw = Fn3555(m, cz)
	a = m.M
	if fw == 0 {
		goto a0
	}
	p = fw
	goto aU
a1:
	cK = 0
	am = cK
	bL = c
	bM = e
	aB = p
	bN = cK
	bO = d
	bP = 164
	an = cK
	goto j
cK:
	fz = m.Env.PyErr_Occurred(m)
	a = m.M
	if fz == 0 {
		goto cP
	}
	jU = m.G20
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	jW = m.Env.PyErr_GivenExceptionMatches(m, fz, jV)
	a = m.M
	if jW == 0 {
		goto a1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cP:
	fA = Fn3555(m, cA)
	a = m.M
	if fA == 0 {
		goto a1
	}
	K = fA
	goto aV
a2:
	gx = 0
	am = gx
	bL = c
	bM = e
	aB = p
	bN = gx
	bO = d
	bP = 164
	an = K
	goto j
cL:
	fD = m.Env.PyErr_Occurred(m)
	a = m.M
	if fD == 0 {
		goto cQ
	}
	jZ = m.G20
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j1 = m.Env.PyErr_GivenExceptionMatches(m, fD, j0)
	a = m.M
	if j1 == 0 {
		goto a2
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cQ:
	fE = Fn3555(m, cB)
	a = m.M
	if fE == 0 {
		goto a2
	}
	D = fE
	goto aW
aX:
	if fG == 0 {
		goto cR
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(fG)+12))
	if j3 != 0 {
		j4 = Fn3560(m, D, e)
		a = m.M
		a8 = j4
		goto aY
	}
cR:
	j5 = Fn3561(m, D, e)
	a = m.M
	a8 = j5
	goto aY
cM:
	fJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fJ {
		goto a3
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fK
	if fK != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a3:
	j6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	j7 = m.G32
	if j6 == j7 {
		goto cS
	}
	bv = -2147483646
	L = 0
	aa = p
	bw = bl
M:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	fP = 0
	ab = Fn3548(m, aa, bw, bv, fP)
	a = m.M
	if L == fP {
		goto N
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fQ {
		goto N
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fR
	if fR != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
N:
	fS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fS {
		goto a4
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fT
	if fT != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
a4:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	fU = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < fU {
		goto a5
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = fV
	if fV != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
a5:
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fX {
		goto a6
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fY
	if fY != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
a6:
	if ab != 0 {
		goto cT
	}
	j = c
	k = e
	l = fW
	n = d
	o = 164
	goto a
cS:
	a9 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(p)+12))
	fL = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fL {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = fL + 1
cU:
	fM = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fM {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = fM + 1
cV:
	cC = 3
	cD = b + 56
	fN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fN {
		bv = cC
		L = ba
		aa = a9
		bw = cD
		goto M
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fO
	if fO != 0 {
		bv = cC
		L = ba
		aa = a9
		bw = cD
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	bv = cC
	L = ba
	aa = a9
	bw = cD
	goto M
cT:
	j8 = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[420])))
	j9 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(j9)+72))
	if f0 == 0 {
		goto cW
	}
	ka = m.T0[f0].(func(*base.Module, int32, int32) int32)(m, q, fZ)
	a = m.M
	ac = ka
cX:
	if ac != 0 {
		goto cY
	}
	ag = ab
	ah = c
	ai = e
	aj = 0
	ak = d
	al = 165
	goto e
cW:
	kb = m.Env.PyObject_GetAttr(m, q, fZ)
	a = m.M
	ac = kb
	goto cX
cY:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+76))
	kc = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	kd = m.G32
	if kc == kd {
		goto cZ
	}
	by = 0
	f5 = bl
	f6 = -2147483647
	bb = ad
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = by
	ke = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[421])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	if N == 0 {
		cH = ab
		cI = by
		cJ = ac
		goto c1
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < f7 {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = f7 + 1
c2:
	ae = m.Env.PyObject_Vectorcall(m, bb, f5, f6, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	Fn3529(m, by)
	a = m.M
	f8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < f8 {
		goto a7
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = f9
	if f9 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
a7:
	ga = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ga {
		goto a8
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gb
	if gb != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a8:
	gc = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gc {
		goto a9
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gd
	if gd != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
a9:
	ge = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gf {
		goto ba
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gg
	if gg != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ba:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cG
	if ae != 0 {
		goto c3
	}
	cH = cG
	cI = cG
	cJ = ge
c1:
	gh = 163
	if cH != 0 {
		aA = cH
		bz = c
		bA = e
		bB = cI
		bC = d
		bD = gh
		bE = cJ
		goto u
	}
	bF = c
	bG = cJ
	bH = e
	bI = cI
	bJ = d
	bK = gh
	goto ae
cZ:
	bx = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	f1 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < f1 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = f1 + 1
c4:
	f2 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < f2 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = f2 + 1
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bx
	f3 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < f3 {
		goto bb
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = f4
	if f4 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bb:
	by = cF
	f5 = b + 56
	f6 = 2
	bb = bx
	goto c0
c3:
	kf = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[422])))
	kg = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(kg)+76))
	if gj == 0 {
		goto c6
	}
	kh = m.T0[gj].(func(*base.Module, int32, int32, int32) int32)(m, q, gi, ae)
	a = m.M
	gk = kh
c7:
	gl = 0
	if gl <= gk {
		goto c8
	}
	j = c
	k = e
	l = gl
	n = d
	o = 163
	goto a
c6:
	ki = m.Env.PyObject_SetAttr(m, q, gi, ae)
	a = m.M
	gk = ki
	goto c7
c8:
	gm = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gm {
		goto bc
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gn
	if gn != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bc:
	gp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gp
	Fn3529(m, C)
	a = m.M
	Fn3529(m, bn)
	a = m.M
	Fn3529(m, B)
	a = m.M
	kj = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[423])))
	kk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(kk)+64))
	if gr != 0 {
		goto c9
	}
	kl = m.Env.PyObject_Call(m, f, gq, int32(0))
	a = m.M
	af = kl
O:
	gt = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gt {
		goto bd
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gu
	if gu != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bd:
	if af != 0 {
		goto da
	}
	x = c
	y = e
	z = d
	goto b
c9:
	km = m.G1
	kn = m.Env.Py_EnterRecursiveCall(m, km+14230)
	a = m.M
	if kn != 0 {
		af = gp
		goto O
	}
	gs = m.T0[gr].(func(*base.Module, int32, int32, int32) int32)(m, f, gq, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gs != 0 {
		af = gs
		goto O
	}
	ko = m.Env.PyErr_Occurred(m)
	a = m.M
	if ko != 0 {
		goto db
	}
	kp = m.G1
	kq = m.G24
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	m.Env.PyErr_SetString(m, kr, kp+53042)
	a = m.M
db:
	af = 0
	goto O
da:
	gv = *(*int32)(unsafe.Add(a, uint32(af)))
	if !(gv <= 1073741823) {
		ap = c
		aq = e
		ar = d
		goto f
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gw
	if gw != 0 {
		ap = c
		aq = e
		ar = d
		goto f
	}
	ho = af
	hp = c
	hq = e
	hr = d
	goto ao
bI:
	gA = 0
	am = gA
	bL = bF
	bM = bH
	aB = bG
	bN = bI
	bO = bJ
	bP = bK
	an = gA
	goto j
bM:
	if aF == 0 {
		goto P
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < g8 {
		goto P
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = g9
	if g9 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
P:
	ha = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ha
	if aG == ha {
		goto Q
	}
	hb = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hb {
		goto Q
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = hc
	if hc != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
Q:
	hd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hd
	if aH == hd {
		goto R
	}
	he = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < he {
		goto R
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hf
	if hf != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
R:
	hg = *(*int32)(unsafe.Add(a, uint32(bm)+92))
	bV = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = bn
	hh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hh
	if bV == hh {
		goto S
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hi {
		goto S
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = hj
	if hj != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
S:
	if C == 0 {
		goto T
	}
	hk = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hk {
		goto T
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hl
	if hl != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
T:
	if B == 0 {
		ap = t
		aq = u
		ar = v
		goto f
	}
	hm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hm {
		ap = t
		aq = u
		ar = v
		goto f
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hn
	if hn != 0 {
		ap = t
		aq = u
		ar = v
		goto f
	}
	ho = B
	hp = t
	hq = u
	hr = v
	goto ao
bJ:
	ku = m.G1
	kv = m.Env.Py_EnterRecursiveCall(m, ku+14230)
	a = m.M
	if kv != 0 {
		goto be
	}
	gU = m.T0[gT].(func(*base.Module, int32, int32, int32) int32)(m, f, aI, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gU != 0 {
		w = gU
		goto af
	}
	kw = m.Env.PyErr_Occurred(m)
	a = m.M
	if kw != 0 {
		goto be
	}
	kx = m.G1
	ky = m.G24
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	m.Env.PyErr_SetString(m, kz, kx+53042)
	a = m.M
be:
	w = 0
	goto af
bK:
	kE = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	cO = kE
	goto bL
}
func Fn5832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bZ, fE, b, fF, bo, bp, b0, fG, fH, ae, ba, fI, fJ, fK, bb, b1 int32
	var af, C, b2, bc, fL, fM, fN, b3, b4, h, b5, fO, fP, b6, b7, bd int32
	var fQ, b8, D, c, bq, ap, d, j, k, i, f, e, fR, fS, b9, aq int32
	var fT, br, ca, bs, cb, cc, bt, fU, bu, bv, cd, ce, fV, fW, fX, cf int32
	var cg, ch, q, ci, cj, ck, fY, cl, ar, as, fZ, bw, cm, f0, ag, bx int32
	var cn, f1, ah, co, cp, cq, cr, cs, z, f2, f3, by, f4, f5, ct, cu int32
	var cv, cw, be, cx, cy, f6, cz, cA, f7, f8, f9, cB, cC, cD, at, au int32
	var bf, bg, cE, cF, bz, cG, cH, l, cI, ga, gb, cJ, cK, bh, cL, gc int32
	var cM, bA, cN, cO, aZ, gd, ge, gf, gg, bB, cP, cQ, cR, gh, gi, gj int32
	var bi, cS, bC, cT, cU, cV, bD, a0, a1, cW, cX, bE, r, cY, cZ, c0 int32
	var c1, gk, bF, ai, a2, c2, gl, gm, c3, c4, c5, c6, c7, o, g, c8 int32
	var c9, da, db, dc, gn, bG, gp, a3, dd, de, gq, gr, gs, df, A, gt int32
	var gu, bH, bI, dg, dh, di, dj, aj, av, dk, dl, gv, ak, dm, n, dn int32
	var do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, gw, bJ, gx, a4 int32
	var dA, dB, gy, gz, gA, dC, w, gB, dD, gC, dE, gD, gE, al, gF, gG int32
	var bK, bL, dF, dG, dH, dI, am, dJ, dK, aw, dL, gH, an, dM, x, dN int32
	var dO, dP, dQ, dR, dS, dT, dU, bM, dV, dW, dX, dY, dZ, d0, d1, d2 int32
	var d3, d4, d5, gI, d6, gJ, d7, gK, gL, p, d8, d9, ea, eb, gM, a5 int32
	var ec, ed, ee, ax, ef, gN, bN, eg, eh, ei, gO, gP, ej, ek, el, em int32
	var bj, bO, bP, en, eo, ep, gQ, eq, bQ, s, bk, t, y, gR, gS, er int32
	var gT, bR, es, bS, et, bT, eu, bU, ev, ew, gU, gV, gW, ex, ey, a6 int32
	var u, ez, eA, eB, ay, eC, eD, eE, eF, eG, v, gX, gY, eH, bl, eI int32
	var gZ, eJ, g0, g1, g2, eK, bm, eL, eM, eN, eO, eP, eQ, eR, bV, bW int32
	var bX, eS, eT, eU, eV, eW, eX, eY, eZ, e0, g3, e1, e2, g4, g5, g6 int32
	var bY, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, E, F, G, H, I int32
	var J, K, L, N, O, P, e3, Q, R, S, T, U, V, ao, W, X int32
	var Y, Z, aa, ab, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, a7, fe int32
	var ff, aJ, aK, aL, aM, aN, aO, aP, aQ, fg, fh, fi, ac, aR, aS, aT int32
	var aU, aV, aW, aX, aY, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft int32
	var fu, fv, fw, fx, fy, fz, fA, ad, B, bn, fB, fC, fD, a8, a9 int32
	var g7 int64
	_, _, _, _, _ = fK, fN, gg, gj, g6
	bZ = 0
	fE = m.G0
	b = fE - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bZ
	fF = m.G1
	g7 = *(*int64)(unsafe.Add(a, uint32(fF)+uint32(_consts[424])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g7
	if l3 == bZ {
		goto O
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bo < 0 {
		goto b
	}
	if bo == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	bc = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bc + 20874
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bc + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bc + 107070
	fL = m.G16
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = m.Env.PyErr_Format(m, fM, bc+106450, b+48)
	a = m.M
b:
	fD = m.G1
	Fn5720(m, fD+20852, 132, fD+1906)
	a = m.M
	a8 = 0
	a9 = b
f:
	m.G0 = a9 + 144
	return a8
d:
	bn = *(*int32)(unsafe.Add(a, uint32(B)+108))
	if bn == 0 {
		a8 = ad
		a9 = B
		goto f
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fB {
		a8 = ad
		a9 = B
		goto f
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fC
	if fC != 0 {
		a8 = ad
		a9 = B
		goto f
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	a8 = ad
	a9 = B
	goto f
aD:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h != 0 {
		goto aE
	}
	fh = 137
aF:
	fi = m.G1
	Fn5720(m, fi+20852, fh, fi+1906)
	a = m.M
	ac = 0
	aR = ac
	aS = ac
	aT = ac
	aU = ac
	aV = ac
	aW = ac
	aX = ac
	aY = ac
Q:
	fj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fj {
		goto R
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fk
	if fk != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
R:
	if h == 0 {
		goto n
	}
	fl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fl {
		goto n
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fm
	if fm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	if aT == 0 {
		goto o
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fn {
		goto o
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fo
	if fo != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
o:
	if aV == 0 {
		goto p
	}
	fp = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fp {
		goto p
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fq
	if fq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
p:
	if aW == 0 {
		goto q
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fr {
		goto q
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fs
	if fs != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
q:
	if aX == 0 {
		goto r
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ft {
		goto r
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fu
	if fu != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
r:
	if aY == 0 {
		goto s
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fv {
		goto s
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fw
	if fw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
s:
	if aR == 0 {
		goto t
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fx {
		goto t
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fy
	if fy != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
t:
	if aU == 0 {
		ad = aS
		B = b
		goto d
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fz {
		ad = aS
		B = b
		goto d
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fA
	if fA != 0 {
		ad = aS
		B = b
		goto d
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	ad = aS
	B = b
	goto d
aG:
	if ae == 0 {
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b3 {
		goto b
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = b4
	if b4 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto b
u:
	C = m.Env.PyDict_New(m)
	a = m.M
	if C != 0 {
		goto aD
	}
	b2 = m.G1
	Fn5720(m, b2+20852, 135, b2+1906)
	a = m.M
	ad = 0
	B = b
	goto d
O:
	if l2 != 1 {
		goto aC
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	b1 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < b1 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = b1 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bb
	af = bb
	goto u
P:
	fG = m.G1
	fH = Fn5817(m, l3, l1+l2<<2, b+112, b+108, l2, bo, fG+20874)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if fH < 0 {
		goto aG
	}
	if l2 != 0 {
		af = ae
		goto u
	}
	if ae != 0 {
		af = ae
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	ba = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ba + 20874
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ba + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ba + 107070
	fI = m.G16
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = m.Env.PyErr_Format(m, fJ, ba+106450, b+80)
	a = m.M
	goto b
aB:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < b0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = b0 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp
	goto P
aE:
	b5 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	fO = m.G11
	if b5 == fO {
		goto aJ
	}
	fP = m.G13
	if b5 != fP {
		goto aK
	}
aJ:
	b6 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b6 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = b6 + 1
aL:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b7
	c = af
	bq = b7
aM:
	ap = 0
	d = ap
	j = ap
	k = ap
	i = ap
	f = ap
	e = ap
v:
	if bq != 0 {
		goto aN
	}
	fR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fS = m.G11
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if fR != fS {
		goto aO
	}
	if b9 <= aq {
		goto g
	}
	fT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	br = *(*int32)(unsafe.Add(a, uint32(fT+aq<<2)))
	ca = *(*int32)(unsafe.Add(a, uint32(br)))
	if ca < 1073741824 {
		cc = ca
		bt = br
		goto S
	}
	bu = aq
	bv = br
T:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bu + 1
	l = bv
aP:
	cI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ga = m.G13
	if cI == ga {
		goto aQ
	}
	gb = m.G11
	if cI != gb {
		goto aR
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if cJ != 2 {
		aZ = cJ
		goto U
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cL {
		cM = cK
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cL + 1
	gc = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cM = gc
aS:
	bA = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(bA)))
	if cN <= 1073741823 {
		cU = cN
		cV = bh
		bD = bA
		goto V
	}
	a0 = bh
	a1 = bA
W:
	cW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cW {
		o = a0
		g = a1
		goto h
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cX
	if cX == 0 {
		c5 = l
		c6 = a0
		c7 = a1
		goto X
	}
	o = a0
	g = a1
h:
	if j == 0 {
		goto w
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c8 {
		goto w
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c9
	if c9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	if k == 0 {
		goto x
	}
	da = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < da {
		goto x
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = db
	if db != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	dc = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[425])))
	bG = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[426])))
	gp = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, gn, bG, gp)
	a = m.M
	if a3 == 0 {
		goto aT
	}
	dd = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dd {
		A = a3
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = dd + 1
	A = a3
Y:
	gt = *(*int32)(unsafe.Add(a, uint32(A)+4))
	gu = m.G32
	if gt == gu {
		goto aU
	}
	aj = 0
	av = A
	dk = -2147483648
	dl = b + 116
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aj
	gv = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[427])))
	if ak == 0 {
		du = aj
		dv = av
		goto aW
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dm {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = dm + 1
aX:
	n = m.Env.PyObject_Vectorcall(m, av, dl, dk, ak)
	a = m.M
	if aj == 0 {
		goto y
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dn {
		goto y
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = do
	if do != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
y:
	dp = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dp {
		goto Z
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dq
	if dq != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
Z:
	dr = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dr {
		goto aa
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ds
	if ds != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aa:
	if n != 0 {
		goto aY
	}
	dt = 0
	du = dt
	dv = dt
aW:
	dw = 0
	dY = du
	dZ = dv
	d0 = 139
	d1 = dw
	d2 = dw
	d3 = i
aZ:
	Q = d
	R = dY
	S = dZ
	T = 0
	U = o
	V = d0
	ao = c
	W = d1
	X = d2
	Y = g
	Z = d3
	aa = f
	ab = e
i:
	e4 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < e4 {
		goto ab
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = e5
	if e5 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ab:
	if T == 0 {
		goto z
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < e6 {
		goto z
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = e7
	if e7 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
z:
	if S == 0 {
		goto A
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < e8 {
		goto A
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = e9
	if e9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
A:
	if R == 0 {
		goto B
	}
	fa = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fa {
		goto B
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fb
	if fb != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
B:
	if W == 0 {
		goto C
	}
	fc = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fc {
		goto C
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fd
	if fd != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
C:
	a7 = 0
	if X == a7 {
		aJ = Q
		aK = U
		aL = V
		aM = a7
		aN = Y
		aO = Z
		aP = aa
		aQ = ab
		goto e
	}
	fe = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fe {
		aJ = Q
		aK = U
		aL = V
		aM = a7
		aN = Y
		aO = Z
		aP = aa
		aQ = ab
		goto e
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ff
	if ff != 0 {
		aJ = Q
		aK = U
		aL = V
		aM = a7
		aN = Y
		aO = Z
		aP = aa
		aQ = ab
		goto e
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	aJ = Q
	aK = U
	aL = V
	aM = a7
	aN = Y
	aO = Z
	aP = aa
	aQ = ab
e:
	fg = m.G1
	Fn5720(m, fg+20852, aL, fg+1906)
	a = m.M
	aR = aJ
	aS = 0
	aT = aK
	aU = aM
	aV = aN
	aW = aO
	aX = aP
	aY = aQ
	goto Q
a:
	e3 = 0
	Q = E
	R = e3
	S = e3
	T = F
	U = G
	V = H
	ao = I
	W = J
	X = K
	Y = L
	Z = N
	aa = O
	ab = P
	goto i
c:
	E = az
	F = 0
	G = aA
	H = aB
	I = aC
	J = aD
	K = aE
	L = aF
	N = aG
	O = aH
	P = aI
	goto a
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = -1
	bd = m.Env.PyObject_GetIter(m, af)
	a = m.M
	if bd == 0 {
		fh = 138
		goto aF
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(fQ)+112))
	if b8 != 0 {
		c = bd
		bq = b8
		goto aM
	}
	D = 0
	az = D
	aA = D
	aB = 138
	aC = bd
	aD = D
	aE = D
	aF = D
	aG = D
	aH = D
	aI = D
	goto c
ac:
	eZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eZ {
		goto ad
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = e0
	if e0 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ad:
	g3 = Fn5822(m)
	a = m.M
	if g3 != 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eY
	e1 = m.G1
	if ai != 0 {
		goto a1
	}
	e2 = 29262
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e1 + e2
	g4 = m.G34
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = m.Env.PyErr_Format(m, g5, e1+55352, b+32)
	a = m.M
a0:
	bY = 0
	Q = d
	R = bY
	S = ai
	T = bY
	U = j
	V = bE
	ao = c
	W = 0
	X = bY
	Y = k
	Z = i
	aa = f
	ab = e
	goto i
ae:
	eX = 0
	az = d
	aA = o
	aB = 139
	aC = c
	aD = eX
	aE = eX
	aF = g
	aG = i
	aH = f
	aI = e
	goto c
af:
	az = d
	aA = o
	aB = eV
	aC = c
	aD = eW
	aE = 0
	aF = g
	aG = n
	aH = f
	aI = e
	goto c
ag:
	eV = 140
	eW = 0
	goto af
ah:
	E = eS
	F = eT
	G = o
	H = eU
	I = c
	J = a5
	K = 0
	L = g
	N = n
	O = x
	P = p
	goto a
D:
	E = u
	F = s
	G = o
	H = bV
	I = c
	J = bW
	K = bX
	L = g
	N = n
	O = x
	P = p
	goto a
a3:
	bV = eQ
	bW = eR
	bX = 0
	goto D
g:
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cg {
		goto ai
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ch
	if ch != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ai:
	q = m.Env.PyList_New(m, int32(0))
	a = m.M
	if q != 0 {
		goto a4
	}
	aJ = d
	aK = j
	aL = 153
	aM = 0
	aN = k
	aO = i
	aP = f
	aQ = e
	goto e
aN:
	cd = m.T0[bq].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if cd != 0 {
		l = cd
		goto aP
	}
	ce = m.Env.PyErr_Occurred(m)
	a = m.M
	if ce == 0 {
		goto g
	}
	fV = m.G15
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = Fn5742(m, ce, fW)
	a = m.M
	if fX != 0 {
		goto a5
	}
	cf = 0
	az = d
	aA = j
	aB = 138
	aC = c
	aD = cf
	aE = cf
	aF = k
	aG = i
	aH = f
	aI = e
	goto c
S:
	*(*int32)(unsafe.Add(a, uint32(bt))) = cc + 1
	fU = *(*int32)(unsafe.Add(a, uint32(b)+136))
	bu = fU
	bv = bt
	goto T
aO:
	if b9 <= aq {
		goto g
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c+16+aq<<2)))
	cb = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cb {
		bu = aq
		bv = bs
		goto T
	}
	cc = cb
	bt = bs
	goto S
a5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
a4:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ci
	cj = m.Env.PyDict_Size(m, h)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ck {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ck + 1
a6:
	fY = m.Env.PyDict_Size(m, h)
	a = m.M
	if cj != fY {
		cz = ci
		cA = 0
		goto a7
	}
	cl = 0
	ar = cl
	as = cl
a8:
	fZ = m.Env.PyDict_Next(m, h, b+136, b+112, b+140)
	a = m.M
	if fZ == 0 {
		goto a9
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cm = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cm {
		ag = bw
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cm + 1
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ag = f0
ba:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+140))
	cn = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cn {
		ah = bx
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cn + 1
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ah = f1
bb:
	if ar == 0 {
		goto E
	}
	co = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < co {
		goto E
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cp
	if cp != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
E:
	if as == 0 {
		goto F
	}
	cq = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cq {
		goto F
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cr
	if cr != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
F:
	cs = 154
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		cB = ah
		cC = ag
		cD = cs
		goto bc
	}
	f2 = m.Env.PyDict_SetItem(m, z, ag, ah)
	a = m.M
	if f2 < 0 {
		at = ah
		au = ag
		bf = cs
		bg = z
		goto aj
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	by = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if f3 <= by {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = by + 1
	f4 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(f4+by<<2))) = z
be:
	f6 = m.Env.PyDict_Size(m, h)
	a = m.M
	if cj == f6 {
		ar = ag
		as = ah
		goto a8
	}
	cz = ah
	cA = ag
a7:
	f7 = m.G1
	f8 = m.G6
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	m.Env.PyErr_SetString(m, f9, f7+49079)
	a = m.M
	cB = cz
	cC = cA
	cD = 154
bc:
	at = cB
	au = cC
	bf = cD
	bg = 0
aj:
	if au == 0 {
		goto G
	}
	cE = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cE {
		goto G
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cF
	if cF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
G:
	bz = 0
	if at == bz {
		goto H
	}
	cG = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cG {
		goto H
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cH
	if cH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	E = d
	F = h
	G = j
	H = bf
	I = q
	J = bz
	K = bg
	L = k
	N = i
	O = f
	P = e
	goto a
a9:
	cv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cv {
		goto ak
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cw
	if cw != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ak:
	Fn5701(m, ar)
	a = m.M
	Fn5701(m, as)
	a = m.M
	be = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if be != 0 {
		goto bf
	}
	aJ = d
	aK = j
	aL = 156
	aM = q
	aN = k
	aO = i
	aP = f
	aQ = e
	goto e
bd:
	f5 = m.Env.PyList_Append(m, q, z)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ct {
		goto al
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cu
	if cu != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
al:
	if f5 == 0 {
		goto be
	}
	at = ah
	au = ag
	bf = 153
	bg = z
	goto aj
bf:
	cx = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cx {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cx + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(be)+16)) = C
	cy = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cy {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = cy + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(be)+20)) = q
	aR = d
	aS = be
	aT = j
	aU = q
	aV = k
	aW = i
	aX = f
	aY = e
	goto Q
H:
	E = d
	F = h
	G = j
	H = bf
	I = q
	J = bz
	K = bg
	L = k
	N = i
	O = f
	P = e
	goto a
X:
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
	o = c6
	g = c7
	goto h
bi:
	c0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c0 {
		goto am
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c1
	if c1 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
am:
	gk = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(gk)+112))
	ai = m.T0[bF].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if ai != 0 {
		goto bj
	}
	eY = 0
	goto ac
an:
	cZ = 0
	E = d
	F = l
	G = j
	H = cY
	I = c
	J = cZ
	K = cZ
	L = k
	N = i
	O = f
	P = e
	goto a
aR:
	bE = 138
	r = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if r != 0 {
		goto bi
	}
	cY = bE
	goto an
V:
	*(*int32)(unsafe.Add(a, uint32(bD))) = cU + 1
	a0 = cV
	a1 = bD
	goto W
bk:
	bi = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cS {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cS + 1
bl:
	bC = *(*int32)(unsafe.Add(a, uint32(l)+20))
	cT = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741824 <= cT {
		a0 = bi
		a1 = bC
		goto W
	}
	cU = cT
	cV = bi
	bD = bC
	goto V
U:
	if aZ < 3 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	gd = m.G1
	ge = m.G34
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = m.Env.PyErr_Format(m, gf, gd+106534, b)
	a = m.M
	cY = 138
	goto an
aQ:
	cO = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if cO == 2 {
		goto bk
	}
	aZ = cO
	goto U
bm:
	bB = 0
	cP = 138
	if !(bB <= aZ) {
		E = d
		F = l
		G = j
		H = cP
		I = c
		J = bB
		K = 0
		L = k
		N = i
		O = f
		P = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aZ
	cQ = m.G1
	if aZ == 1 {
		goto bn
	}
	cR = 29262
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cQ + cR
	gh = m.G34
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = m.Env.PyErr_Format(m, gi, cQ+55352, b+16)
	a = m.M
	E = d
	F = l
	G = j
	H = cP
	I = c
	J = bB
	K = 0
	L = k
	N = i
	O = f
	P = e
	goto a
bn:
	cR = 107070
	goto bo
bj:
	a2 = m.T0[bF].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if a2 == 0 {
		eY = 1
		goto ac
	}
	c2 = 0
	gl = m.T0[bF].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	gm = Fn5819(m, gl, 2)
	a = m.M
	if !(c2 <= gm) {
		Q = d
		R = a2
		S = ai
		T = 0
		U = j
		V = bE
		ao = c
		W = r
		X = c2
		Y = k
		Z = i
		aa = f
		ab = e
		goto i
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c3 {
		o = ai
		g = a2
		goto h
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c4
	if c4 != 0 {
		o = ai
		g = a2
		goto h
	}
	c5 = r
	c6 = ai
	c7 = a2
	goto X
aT:
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de == 0 {
		goto bp
	}
	gq = m.G20
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = m.Env.PyErr_GivenExceptionMatches(m, de, gr)
	a = m.M
	if gs == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	df = Fn5723(m, bG)
	a = m.M
	if df == 0 {
		goto ae
	}
	A = df
	goto Y
aU:
	bH = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < dg {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = dg + 1
bq:
	dh = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dh {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = dh + 1
br:
	di = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < di {
		goto ao
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dj
	if dj != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ao:
	aj = bI
	av = bH
	dk = 1
	dl = b + 112
	goto aV
bs:
	if f == 0 {
		goto I
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d4 {
		goto I
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d5
	if d5 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	gI = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[428])))
	gJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(gJ)+72))
	if d7 == 0 {
		goto bt
	}
	gK = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, n, d6)
	a = m.M
	p = gK
bu:
	if p != 0 {
		goto bv
	}
	d8 = 0
	az = d
	aA = o
	aB = 145
	aC = c
	aD = d8
	aE = d8
	aF = g
	aG = n
	aH = x
	aI = e
	goto c
aY:
	if i == 0 {
		goto J
	}
	dx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dx {
		goto J
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dy
	if dy != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	dz = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[425])))
	bJ = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[429])))
	gx = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	a4 = m.Env.X_PyDict_GetItem_KnownHash(m, gw, bJ, gx)
	a = m.M
	if a4 == 0 {
		goto bw
	}
	dA = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dA {
		w = a4
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = dA + 1
	w = a4
ap:
	gB = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[430])))
	gC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(gC)+72))
	if dE == 0 {
		goto bx
	}
	gD = m.T0[dE].(func(*base.Module, int32, int32) int32)(m, n, dD)
	a = m.M
	al = gD
by:
	if al != 0 {
		goto bz
	}
	eV = 141
	eW = w
	goto af
bw:
	dB = m.Env.PyErr_Occurred(m)
	a = m.M
	if dB == 0 {
		goto bA
	}
	gy = m.G20
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = m.Env.PyErr_GivenExceptionMatches(m, dB, gz)
	a = m.M
	if gA == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bA:
	dC = Fn5723(m, bJ)
	a = m.M
	if dC == 0 {
		goto ag
	}
	w = dC
	goto ap
bx:
	gE = m.Env.PyObject_GetAttr(m, n, dD)
	a = m.M
	al = gE
	goto by
bz:
	gF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gG = m.G32
	if gF == gG {
		goto bB
	}
	am = 0
	dJ = -2147483647
	dK = b + 112 | 4
	aw = w
bC:
	dL = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = am
	gH = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[431])))
	if an == 0 {
		dV = al
		dW = am
		dX = aw
		goto bD
	}
	dM = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dM {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dM + 1
bE:
	x = m.Env.PyObject_Vectorcall(m, aw, dK, dJ, an)
	a = m.M
	if am == 0 {
		goto K
	}
	dN = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dN {
		goto K
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dO
	if dO != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
K:
	dP = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dP {
		goto aq
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dQ
	if dQ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aq:
	dR = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dR {
		goto ar
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dS
	if dS != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ar:
	dT = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dT {
		goto as
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dU
	if dU != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
as:
	if x != 0 {
		goto bs
	}
	bM = 0
	dV = bM
	dW = bM
	dX = bM
bD:
	dY = dV
	dZ = dW
	d0 = 140
	d1 = dX
	d2 = 0
	d3 = n
	goto aZ
bB:
	bK = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < dF {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = dF + 1
bF:
	dG = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < dG {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = dG + 1
bG:
	dH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dH {
		goto at
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dI
	if dI != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
at:
	am = bL
	dJ = 2
	dK = b + 112
	aw = bK
	goto bC
bt:
	gL = m.Env.PyObject_GetAttr(m, n, d6)
	a = m.M
	p = gL
	goto bu
bv:
	if e == 0 {
		goto L
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d9 {
		goto L
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ea
	if ea != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	eb = 0
	gM = m.Env.PyDict_SetItem(m, C, p, x)
	a = m.M
	if eb <= gM {
		goto bH
	}
	bO = 146
	bP = eb
au:
	en = bO
	eo = bP
	ep = 0
bI:
	az = d
	aA = o
	aB = en
	aC = c
	aD = eo
	aE = ep
	aF = g
	aG = n
	aH = x
	aI = p
	goto c
M:
	t = d
	y = bQ
j:
	if bk != 0 {
		goto bJ
	}
	gR = *(*int32)(unsafe.Add(a, uint32(s)+4))
	gS = m.G11
	er = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if gR != gS {
		goto bK
	}
	if er <= y {
		goto k
	}
	gT = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(gT+y<<2)))
	es = *(*int32)(unsafe.Add(a, uint32(bR)))
	if es < 1073741824 {
		bT = bR
		eu = es
		goto av
	}
	bU = bR
aw:
	a6 = y + 1
	u = bU
bL:
	if t == 0 {
		goto N
	}
	ez = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ez {
		goto N
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eA
	if eA != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
N:
	eB = 151
	ay = Fn5833(m, h, p)
	a = m.M
	if ay == 0 {
		eQ = eB
		eR = a5
		goto ax
	}
	eC = 0
	eD = m.Env.PySequence_Contains(m, ay, u)
	a = m.M
	if eC <= eD {
		goto bM
	}
	bV = eB
	bW = ay
	bX = eC
	goto D
bN:
	gQ = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(gQ)+112))
	if eq == 0 {
		eS = d
		eT = bj
		eU = em
		goto ah
	}
	bQ = -1
	s = bj
	bk = eq
	goto M
bH:
	a5 = 0
	ec = m.Env.PyDict_Contains(m, h, p)
	a = m.M
	if !(a5 <= ec) {
		bO = 148
		bP = a5
		goto au
	}
	if ec != 0 {
		goto l
	}
	ed = 149
	ee = 0
	ax = m.Env.PyList_New(m, ee)
	a = m.M
	if ax != 0 {
		goto bO
	}
	en = ed
	eo = 0
	ep = ee
	goto bI
l:
	ei = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gO = m.G11
	if ei == gO {
		goto bP
	}
	gP = m.G13
	if ei != gP {
		goto bQ
	}
bP:
	ej = 0
	ek = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ek {
		bQ = ej
		s = g
		bk = ej
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ek + 1
	el = 0
	bQ = el
	s = g
	bk = el
	goto M
bO:
	ef = 0
	gN = m.Env.PyDict_SetItem(m, h, p, ax)
	a = m.M
	if !(ef <= gN) {
		bN = 0
		Q = d
		R = bN
		S = ef
		T = ax
		U = o
		V = ed
		ao = c
		W = bN
		X = bN
		Y = g
		Z = n
		aa = x
		ab = p
		goto i
	}
	eg = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eg {
		goto l
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eh
	if eh != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	goto l
bQ:
	em = 150
	bj = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if bj != 0 {
		goto bN
	}
	bO = em
	bP = a5
	goto au
k:
	ex = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ex {
		d = t
		j = o
		k = g
		i = n
		f = x
		e = p
		goto v
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ey
	if ey != 0 {
		d = t
		j = o
		k = g
		i = n
		f = x
		e = p
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	d = t
	j = o
	k = g
	i = n
	f = x
	e = p
	goto v
bJ:
	ev = m.T0[bk].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if ev != 0 {
		a6 = y
		u = ev
		goto bL
	}
	ew = m.Env.PyErr_Occurred(m)
	a = m.M
	if ew == 0 {
		goto k
	}
	gU = m.G15
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = Fn5742(m, ew, gV)
	a = m.M
	if gW != 0 {
		goto bR
	}
	eS = t
	eT = s
	eU = 150
	goto ah
av:
	*(*int32)(unsafe.Add(a, uint32(bT))) = eu + 1
	bU = bT
	goto aw
bK:
	if er <= y {
		goto k
	}
	bS = *(*int32)(unsafe.Add(a, uint32(s+16+y<<2)))
	et = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < et {
		bU = bS
		goto aw
	}
	bT = bS
	eu = et
	goto av
bR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
ax:
	goto a3
bM:
	eE = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eE {
		goto ay
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eF
	if eF != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ay:
	if eD != 0 {
		t = u
		y = a6
		goto j
	}
	eG = 152
	v = Fn5833(m, h, p)
	a = m.M
	if v == 0 {
		eQ = eG
		eR = 0
		goto ax
	}
	gX = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gY = m.G11
	if gX != gY {
		goto bS
	}
	eH = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if eH <= bl {
		goto az
	}
	if bl <= eH>>1 {
		goto az
	}
	eI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eI {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = eI + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bl + 1
	gZ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(gZ+bl<<2))) = u
m:
	eO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eO {
		t = u
		y = a6
		goto j
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eP
	if eP != 0 {
		t = u
		y = a6
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	t = u
	y = a6
	goto j
bU:
	eM = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < eM {
		goto m
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = eN
	if eN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	goto m
aA:
	bV = eG
	bW = v
	bX = eL
	goto D
bS:
	g1 = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	eK = 0
	bm = m.Env.PyObject_VectorcallMethod(m, g2, b+112, int32(-2147483646), eK)
	a = m.M
	if bm != 0 {
		goto bU
	}
	eL = eK
	goto aA
az:
	eJ = 0
	g0 = m.Env.PyList_Append(m, v, u)
	a = m.M
	if g0 < eJ {
		eL = eJ
		goto aA
	}
	goto m
a1:
	e2 = 107070
	goto a2
}
func Fn6819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hK, b, cs, hL, bd, ct, bA, cu, bB, cv, bC, hM, hN, bD, cw, bE int32
	var cx, be, hO, hP, hQ, bF, hR, hS, cy, bG, bH, cz, hT, cA, cB, bI int32
	var aG, aH, hU, hV, hW, hX, cC, cD, c, d, hY, bJ, hZ, aT, cE, cF int32
	var h0, h1, h2, cG, e, h3, cH, h4, cI, h5, h6, aj, bK, h7, cJ, h8 int32
	var cK, h9, ia, i, ib, cL, ic, cM, id, ie, ap, bL, W, ig, cN, ih int32
	var cO, ii, ij, at, L, cP, J, X, cQ, cR, cS, cT, ik, cU, il, cV int32
	var im, in, N, bf, bM, ab, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int32
	var c6, c7, c8, c9, da, io, ip, iq, db, dc, dd, Y, ir, bN, bg, de int32
	var n, is, df, it, dg, iu, iv, au, dh, iw, di, dj, ix, dk, iy, dl int32
	var iz, iA, O, bh, bO, dm, dn, Z, iB, iC, iD, do, dp, dq, ac, iE int32
	var bi, bP, dr, j, iF, ds, iG, dt, iH, iI, av, du, iJ, bQ, dv, dw int32
	var dx, iK, bR, iL, aU, dy, dz, iM, iN, iO, dA, ad, iP, dB, iQ, dC int32
	var iR, iS, aw, dD, dE, iT, dF, iU, dG, iV, iW, aI, iX, iY, bS, bT int32
	var dH, dI, dJ, dK, dL, aV, dM, aJ, dN, g, dO, dP, dQ, dR, dS, dT int32
	var dU, dV, ak, bU, iZ, dW, i0, dX, i1, i2, o, aq, bV, i3, i4, i5 int32
	var i6, i7, dY, i8, i9, ja, bj, dZ, d0, d1, bW, jb, bk, d2, d3, d4 int32
	var d5, f, jc, d6, jd, d7, je, jf, al, jg, jh, ji, jj, jk, jl, jm int32
	var jn, jo, jp, jq, jr, js, jt, ju, d8, d9, jv, ea, jw, eb, jx, jy int32
	var P, bl, jz, jA, jB, ec, ed, ee, jC, bm, bX, ef, h, jD, eg, jE int32
	var eh, jF, jG, ax, ei, jH, ej, ek, jI, el, jJ, em, jK, jL, k, bY int32
	var ar, jM, jN, jO, jP, en, eo, ay, ep, az, eq, jQ, er, jR, es, jS int32
	var jT, an, aW, bZ, p, jU, et, jV, eu, jW, jX, l, ev, jY, jZ, j0 int32
	var j1, ew, ex, ey, aA, ez, j2, eA, j3, eB, j4, j5, ao, aX, b0, aa int32
	var eC, j6, b1, j7, aY, eD, eE, j8, j9, ka, eF, ae, kb, eG, kc, eH int32
	var kd, ke, aB, kf, eI, kg, eJ, kh, ki, aK, kj, kk, b2, b3, eK, eL int32
	var eM, eN, aL, eO, eP, aZ, eQ, q, eR, eS, eT, eU, eV, eW, eX, eY int32
	var bn, eZ, kl, b4, km, a0, e0, e1, kn, ko, kp, e2, af, kq, e3, kr int32
	var e4, ks, kt, aC, e5, e6, e7, e8, e9, ku, fa, kv, fb, kw, kx, aM int32
	var ky, kz, b5, b6, fc, fd, fe, ff, aN, fg, a1, fh, fi, ag, fj, fk int32
	var fl, fm, fn, fo, fp, fq, a2, kA, fr, kB, fs, kC, kD, ah, ft, kE int32
	var b7, kF, a3, fu, fv, kG, kH, kI, fw, ai, kJ, fx, kK, fy, kL, kM int32
	var aD, fz, kN, fA, kO, fB, kP, kQ, aO, kR, kS, b8, b9, fC, fD, fE int32
	var fF, fG, aP, fH, a4, fI, aQ, fJ, fK, fL, fM, fN, fO, fP, fQ, kT int32
	var kU, ca, cb, fR, fS, fT, fU, fV, aR, fW, am, kV, aE, fX, fY, fZ int32
	var f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf int32
	var gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw int32
	var gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, bo, bp, bq, br, a5 int32
	var a6, a7, a8, a9, gI, cc, cd, ce, cf, cg, ch, ci, cj, bs, bt, bu int32
	var gJ, gK, Q, R, S, T, U, V, gL, gM, gN, gO, gP, gQ, gR, aS int32
	var ck, cl, cm, gS, cn, co, cp, cq, cr, gT, gU, gV, gW, gX, gY, as int32
	var gZ, r, s, t, u, v, w, x, y, K, z, A, B, C, D, E int32
	var F, G, H, I, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb int32
	var hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr int32
	var hs, ht, hu, hv, hw, hx, hy, hz, aF, hA, ba, bv, hB, hC, bw, hD int32
	var hE, bb, bx, kW, kX, kY, by, hF, hG, bz, hH, hI, hJ, bc int32
	var kZ int64
	_, _, _ = hQ, ju, kY
	hK = m.G0
	b = hK - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	cs = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[433])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hL
	kZ = *(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[434])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kZ
	if l3 == 0 {
		goto R
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bd < 0 {
		goto h
	}
	if bd == 0 {
		goto R
	}
	ct = l1 + l2<<2
	switch l2 {
	case 0:
		goto a8
	case 1:
		goto S
	case 2:
		goto a9
	default:
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = be + 68496
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = be + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = be + 29262
	hO = m.G16
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = m.Env.PyErr_Format(m, hP, be+106450, b+16)
	a = m.M
i:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bz == 0 {
		goto n
	}
	hH = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hH {
		goto n
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = hI
	if hI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
n:
	hJ = m.G1
	Fn6255(m, hJ+68458, 1499, hJ+2714)
	a = m.M
	bc = 0
j:
	m.G0 = b + 144
	return bc
h:
	by = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if by == 0 {
		goto i
	}
	hF = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hF {
		goto i
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hG
	if hG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	goto i
f:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	bx = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bx + 68496
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bx + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bx + 29262
	kW = m.G16
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	kY = m.Env.PyErr_Format(m, kX, bx+106450, b+48)
	a = m.M
	goto h
bb:
	bb = aG + 2
	goto f
bc:
	bb = aG + 3
	goto f
k:
	cD = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	hY = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[435])))
	bJ = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[436])))
	hZ = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, hY, bJ, hZ)
	a = m.M
	if aT == 0 {
		goto bd
	}
	cE = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cE {
		e = aT
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cE + 1
	e = aT
T:
	h3 = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[437])))
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(h4)+72))
	if cI == 0 {
		goto be
	}
	h5 = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, c, cH)
	a = m.M
	aj = h5
bf:
	bK = 0
	if aj != 0 {
		goto bg
	}
	gZ = 1503
bh:
	r = 0
	s = r
	t = r
	u = r
	v = bK
	w = r
	x = r
	y = r
	K = e
	z = gZ
	A = r
	B = r
	C = r
	D = r
	E = r
	F = r
	G = r
	H = r
	I = r
b:
	g0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < g0 {
		goto U
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = g1
	if g1 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
U:
	if aj == 0 {
		goto o
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < g2 {
		goto o
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = g3
	if g3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
o:
	if A == 0 {
		goto p
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < g4 {
		goto p
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = g5
	if g5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
p:
	if u == 0 {
		goto q
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < g6 {
		goto q
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = g7
	if g7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	if x == 0 {
		goto r
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < g8 {
		goto r
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = g9
	if g9 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	if I == 0 {
		goto s
	}
	ha = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ha {
		goto s
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hb
	if hb != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
s:
	if t == 0 {
		goto t
	}
	hc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hc {
		goto t
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hd
	if hd != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	if H == 0 {
		goto u
	}
	he = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < he {
		goto u
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hf
	if hf != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
u:
	if v == 0 {
		goto v
	}
	hg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hg {
		goto v
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hh
	if hh != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
v:
	if y == 0 {
		goto w
	}
	hi = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hi {
		goto w
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hj
	if hj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	if B == 0 {
		goto x
	}
	hk = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hk {
		goto x
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hl
	if hl != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	if C == 0 {
		goto y
	}
	hm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hm {
		goto y
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hn
	if hn != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
y:
	if D == 0 {
		goto z
	}
	ho = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ho {
		goto z
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hp
	if hp != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
z:
	if E == 0 {
		goto A
	}
	hq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hq {
		goto A
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hr
	if hr != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
A:
	if F == 0 {
		goto B
	}
	hs = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hs {
		goto B
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ht
	if ht != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
B:
	if G == 0 {
		goto C
	}
	hu = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hu {
		goto C
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hv
	if hv != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
C:
	if w == 0 {
		goto D
	}
	hw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hw {
		goto D
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hx
	if hx != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	if s == 0 {
		aF = z
		goto d
	}
	hy = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hy {
		aF = z
		goto d
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hz
	if hz != 0 {
		aF = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	aF = z
d:
	hA = m.G1
	Fn6255(m, hA+68458, aF, hA+2714)
	a = m.M
	ba = 0
bi:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bv == 0 {
		goto E
	}
	hB = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < hB {
		goto E
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = hC
	if hC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
E:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bw == 0 {
		bc = ba
		goto j
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < hD {
		bc = ba
		goto j
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = hE
	if hE != 0 {
		bc = ba
		goto j
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	bc = ba
	goto j
V:
	cy = (2 - l2) & 3
	if cy == 0 {
		bI = l2
		goto bj
	}
	bG = l2
	bH = b + 72 + l2<<2
	cz = cy
bk:
	hT = *(*int32)(unsafe.Add(a, uint32(bH)))
	if hT == 0 {
		bb = bG
		goto f
	}
	cA = bG + 1
	cB = cz + -1
	if cB != 0 {
		bG = cA
		bH = bH + 4
		cz = cB
		goto bk
	}
	bI = cA
bj:
	if uint32(l2+1) < 3 {
		goto k
	}
	aG = bI
	aH = b + 72 + bI<<2
bl:
	hU = *(*int32)(unsafe.Add(a, uint32(aH)))
	if hU == 0 {
		bb = aG
		goto f
	}
	hV = *(*int32)(unsafe.Add(a, uint32(aH+4)))
	if hV != 0 {
		goto bm
	}
	bb = aG + 1
	goto f
a8:
	bF = 0
	hR = m.G1
	hS = Fn6687(m, l3, ct, b+80, bF, b+72, l2, bd, hR+68496, bF)
	a = m.M
	if hS < bF {
		goto h
	}
	goto V
R:
	if l2 != 2 {
		goto ba
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l1)))
	cw = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cw {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cw + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < cx {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = cx + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bE
	goto k
S:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)))
	cv = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cv {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cv + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bB
	bC = 0
	hM = m.G1
	hN = Fn6687(m, l3, ct, b+80, bC, b+72, l2, bd, hM+68496, bC)
	a = m.M
	if hN < bC {
		goto h
	}
	if 1 < uint32(l2) {
		goto k
	}
	goto V
a9:
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cu {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cu + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bA
	goto S
bm:
	hW = *(*int32)(unsafe.Add(a, uint32(aH+8)))
	if hW == 0 {
		goto bb
	}
	hX = *(*int32)(unsafe.Add(a, uint32(aH+12)))
	if hX == 0 {
		goto bc
	}
	cC = aG + 4
	if cC != 2 {
		aG = cC
		aH = aH + 16
		goto bl
	}
	goto k
bd:
	cF = m.Env.PyErr_Occurred(m)
	a = m.M
	if cF == 0 {
		goto W
	}
	h0 = m.G20
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = m.Env.PyErr_GivenExceptionMatches(m, cF, h1)
	a = m.M
	if h2 != 0 {
		goto br
	}
	aF = 1502
	goto d
W:
	cG = Fn6258(m, bJ)
	a = m.M
	if cG != 0 {
		e = cG
		goto T
	}
	aF = 1502
	goto d
br:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
be:
	h6 = m.Env.PyObject_GetAttr(m, c, cH)
	a = m.M
	aj = h6
	goto bf
bg:
	h7 = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[438])))
	h8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(h8)+72))
	if cK == 0 {
		goto bs
	}
	h9 = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, c, cJ)
	a = m.M
	i = h9
bt:
	if i != 0 {
		goto bu
	}
	gZ = 1505
	goto bh
bs:
	ia = m.Env.PyObject_GetAttr(m, c, cJ)
	a = m.M
	i = ia
	goto bt
bu:
	ib = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[439])))
	ic = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(ic)+72))
	if cM == 0 {
		goto bv
	}
	id = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, d, cL)
	a = m.M
	ap = id
bw:
	bL = 1506
	if ap != 0 {
		goto bx
	}
	W = 0
	cW = W
	cX = W
	cY = bK
	cZ = W
	c0 = W
	c1 = bL
	c2 = W
	c3 = W
	c4 = W
	c5 = W
	c6 = W
	c7 = W
	c8 = W
	c9 = W
by:
	da = 0
	s = cW
	t = cX
	u = da
	v = cY
	w = cZ
	x = da
	y = c0
	K = e
	z = c1
	A = i
	B = c2
	C = c3
	D = c4
	E = c5
	F = c6
	G = c7
	H = c8
	I = c9
	goto b
bv:
	ie = m.Env.PyObject_GetAttr(m, d, cL)
	a = m.M
	ap = ie
	goto bw
bz:
	io = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ip = m.G11
	if io != ip {
		goto X
	}
	iq = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, N)
	a = m.M
	if iq == 0 {
		goto X
	}
	db = *(*int32)(unsafe.Add(a, uint32(N)))
	if db <= 1073741823 {
		goto bA
	}
	n = N
F:
	is = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[440])))
	it = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(it)+72))
	if dg == 0 {
		goto bB
	}
	iu = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, c, df)
	a = m.M
	au = iu
bC:
	if au == 0 {
		dm = bM
		dn = bf
		goto bD
	}
	dh = 0
	iw = m.Env.PyList_Extend(m, n, au)
	a = m.M
	if iw < dh {
		ck = au
		cl = dh
		cm = bf
		goto G
	}
	di = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < di {
		goto Y
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dj
	if dj != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
Y:
	ix = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[441])))
	iy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(iy)+72))
	if dl == 0 {
		goto bE
	}
	iz = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, d, dk)
	a = m.M
	O = iz
bF:
	bh = 1508
	bO = 0
	if O != 0 {
		goto bG
	}
	dm = bO
	dn = bh
bD:
	Z = 0
	s = Z
	t = Z
	u = Z
	v = dm
	w = Z
	x = n
	y = Z
	K = e
	z = dn
	A = i
	B = Z
	C = Z
	D = Z
	E = Z
	F = Z
	G = Z
	H = Z
	I = J
	goto b
bx:
	ig = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[439])))
	ih = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(ih)+72))
	if cO == 0 {
		goto bH
	}
	ii = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, c, cN)
	a = m.M
	at = ii
bI:
	if at != 0 {
		goto bJ
	}
	L = 0
	s = L
	t = L
	u = ap
	v = bK
	w = L
	x = L
	y = L
	K = e
	z = bL
	A = i
	B = L
	C = L
	D = L
	E = L
	F = L
	G = L
	H = L
	I = L
	goto b
bH:
	ij = m.Env.PyObject_GetAttr(m, c, cN)
	a = m.M
	at = ij
	goto bI
bJ:
	cP = 0
	J = Fn6818(m, ap, at, cP)
	a = m.M
	if J == 0 {
		X = 0
		s = X
		t = X
		u = ap
		v = cP
		w = X
		x = at
		y = X
		K = e
		z = bL
		A = i
		B = X
		C = X
		D = X
		E = X
		F = X
		G = X
		H = X
		I = X
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cQ {
		goto Z
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cR
	if cR != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
Z:
	cS = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cS {
		goto aa
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cT
	if cT != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aa:
	ik = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[440])))
	il = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(il)+72))
	if cV == 0 {
		goto bK
	}
	im = m.T0[cV].(func(*base.Module, int32, int32) int32)(m, d, cU)
	a = m.M
	N = im
bL:
	bf = 1507
	bM = 0
	if N != 0 {
		goto bz
	}
	ab = 0
	cW = ab
	cX = ab
	cY = bM
	cZ = ab
	c0 = ab
	c1 = bf
	c2 = ab
	c3 = ab
	c4 = ab
	c5 = ab
	c6 = ab
	c7 = ab
	c8 = ab
	c9 = J
	goto by
bK:
	in = m.Env.PyObject_GetAttr(m, d, cU)
	a = m.M
	N = in
	goto bL
ab:
	if 1073741823 < bN {
		n = bg
		goto F
	}
	de = bN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = de
	if de != 0 {
		n = bg
		goto F
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	n = bg
	goto F
X:
	dd = m.Env.PySequence_List(m, N)
	a = m.M
	if dd != 0 {
		goto bM
	}
	Y = 0
	s = Y
	t = Y
	u = N
	v = bM
	w = Y
	x = Y
	y = Y
	K = e
	z = bf
	A = i
	B = Y
	C = Y
	D = Y
	E = Y
	F = Y
	G = Y
	H = Y
	I = J
	goto b
bA:
	dc = db + 1
	*(*int32)(unsafe.Add(a, uint32(N))) = dc
	bN = dc
	bg = N
	goto ab
bM:
	ir = *(*int32)(unsafe.Add(a, uint32(N)))
	bN = ir
	bg = dd
	goto ab
bB:
	iv = m.Env.PyObject_GetAttr(m, c, df)
	a = m.M
	au = iv
	goto bC
ac:
	as = 0
	s = as
	t = as
	u = gT
	v = gU
	w = as
	x = n
	y = gV
	K = e
	z = gW
	A = i
	B = gX
	C = gY
	D = as
	E = as
	F = as
	G = as
	H = as
	I = J
	goto b
H:
	gT = cn
	gU = co
	gV = cp
	gW = cq
	gX = cr
	gY = 0
	goto ac
G:
	gS = 0
	cn = ck
	co = cl
	cp = gS
	cq = cm
	cr = gS
	goto H
bG:
	iB = *(*int32)(unsafe.Add(a, uint32(O)+4))
	iC = m.G11
	if iB != iC {
		goto ad
	}
	iD = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, O)
	a = m.M
	if iD == 0 {
		goto ad
	}
	do = *(*int32)(unsafe.Add(a, uint32(O)))
	if do <= 1073741823 {
		goto bN
	}
	j = O
I:
	iF = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[441])))
	iG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(iG)+72))
	if dt == 0 {
		goto bO
	}
	iH = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, c, ds)
	a = m.M
	av = iH
bP:
	if av == 0 {
		ck = j
		cl = bO
		cm = bh
		goto G
	}
	du = 0
	iJ = m.Env.PyList_Extend(m, j, av)
	a = m.M
	if du <= iJ {
		goto bQ
	}
	bQ = 0
	Q = av
	R = du
	S = bQ
	T = bh
	U = bQ
	V = bQ
a:
	gL = Q
	gM = R
	gN = S
	gO = T
	gP = U
	gQ = V
	gR = 0
bR:
	aS = 0
	s = aS
	t = gL
	u = j
	v = gM
	w = aS
	x = n
	y = gN
	K = e
	z = gO
	A = i
	B = gP
	C = gQ
	D = gR
	E = aS
	F = aS
	G = aS
	H = aS
	I = J
	goto b
bE:
	iA = m.Env.PyObject_GetAttr(m, d, dk)
	a = m.M
	O = iA
	goto bF
ae:
	if 1073741823 < bP {
		j = bi
		goto I
	}
	dr = bP + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dr
	if dr != 0 {
		j = bi
		goto I
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	j = bi
	goto I
ad:
	dq = m.Env.PySequence_List(m, O)
	a = m.M
	if dq != 0 {
		goto bS
	}
	ac = 0
	s = ac
	t = O
	u = ac
	v = bO
	w = ac
	x = n
	y = ac
	K = e
	z = bh
	A = i
	B = ac
	C = ac
	D = ac
	E = ac
	F = ac
	G = ac
	H = ac
	I = J
	goto b
bN:
	dp = do + 1
	*(*int32)(unsafe.Add(a, uint32(O))) = dp
	bi = O
	bP = dp
	goto ae
bS:
	iE = *(*int32)(unsafe.Add(a, uint32(O)))
	bi = dq
	bP = iE
	goto ae
bO:
	iI = m.Env.PyObject_GetAttr(m, c, ds)
	a = m.M
	av = iI
	goto bP
af:
	ck = j
	cl = 0
	cm = 1509
	goto G
bQ:
	dv = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dv {
		goto ag
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dw
	if dw != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ag:
	dx = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[435])))
	bR = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[442])))
	iL = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, iK, bR, iL)
	a = m.M
	if aU == 0 {
		goto bT
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dy {
		ad = aU
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = dy + 1
	ad = aU
ah:
	iP = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[443])))
	iQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(iQ)+72))
	if dC == 0 {
		goto bU
	}
	iR = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, c, dB)
	a = m.M
	aw = iR
bV:
	dD = 1510
	dE = 0
	if aw != 0 {
		goto bW
	}
	cn = j
	co = ad
	cp = 0
	cq = dD
	cr = dE
	goto H
bT:
	dz = m.Env.PyErr_Occurred(m)
	a = m.M
	if dz == 0 {
		goto bX
	}
	iM = m.G20
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	iO = m.Env.PyErr_GivenExceptionMatches(m, dz, iN)
	a = m.M
	if iO == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bX:
	dA = Fn6258(m, bR)
	a = m.M
	if dA == 0 {
		goto af
	}
	ad = dA
	goto ah
bU:
	iS = m.Env.PyObject_GetAttr(m, c, dB)
	a = m.M
	aw = iS
	goto bV
bW:
	iT = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[443])))
	iU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(iU)+72))
	if dG == 0 {
		goto bY
	}
	iV = m.T0[dG].(func(*base.Module, int32, int32) int32)(m, d, dF)
	a = m.M
	aI = iV
bZ:
	if aI == 0 {
		cn = j
		co = ad
		cp = aw
		cq = dD
		cr = dE
		goto H
	}
	iX = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	iY = m.G32
	if iX == iY {
		goto b0
	}
	dL = b + 84
	aV = ad
	dM = -2147483646
	aJ = 0
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aJ
	dN = 0
	g = Fn6235(m, aV, dL, dM, dN)
	a = m.M
	if aJ == dN {
		goto J
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dO {
		goto J
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dP
	if dP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
J:
	dQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dQ {
		goto ai
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dR
	if dR != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ai:
	dS = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dS {
		goto aj
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dT
	if dT != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aj:
	dU = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dU {
		goto ak
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dV
	if dV != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
ak:
	ak = 0
	if g != 0 {
		goto b2
	}
	bU = 0
	gT = j
	gU = bU
	gV = bU
	gW = 1509
	gX = bU
	gY = ak
	goto ac
bY:
	iW = m.Env.PyObject_GetAttr(m, d, dF)
	a = m.M
	aI = iW
	goto bZ
b0:
	bS = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < dH {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = dH + 1
b3:
	dI = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < dI {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = dI + 1
b4:
	dJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dJ {
		goto al
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dK
	if dK != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
al:
	dL = b + 80
	aV = bS
	dM = 3
	aJ = bT
	goto b1
b2:
	iZ = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[444])))
	i0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(i0)+72))
	if dX == 0 {
		goto b5
	}
	i1 = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, d, dW)
	a = m.M
	o = i1
b6:
	aq = 1512
	if o != 0 {
		goto b7
	}
	bV = 0
	Q = g
	R = bV
	S = bV
	T = aq
	U = bV
	V = ak
	goto a
b5:
	i2 = m.Env.PyObject_GetAttr(m, d, dW)
	a = m.M
	o = i2
	goto b6
b7:
	i3 = m.G5
	if o == i3 {
		i4 = m.G1
		i5 = m.G16
		i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
		m.Env.PyErr_SetString(m, i6, i4+67162)
		a = m.M
		i7 = m.G5
		dY = 0
		Q = g
		R = dY
		S = dY
		T = aq
		U = i7
		V = ak
		goto a
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	i9 = m.G9
	if i8 != i9 {
		goto b8
	}
	ja = *(*int32)(unsafe.Add(a, uint32(o)))
	if ja != 1 {
		goto b9
	}
	f = o
g:
	jc = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[444])))
	jd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(jd)+72))
	if d7 == 0 {
		goto ca
	}
	je = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, c, d6)
	a = m.M
	al = je
cb:
	if al == 0 {
		gJ = aq
		goto am
	}
	jg = m.G5
	if al != jg {
		goto cc
	}
	jh = m.G1
	ji = m.G16
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	m.Env.PyErr_SetString(m, jj, jh+67162)
	a = m.M
	jk = m.G5
	Q = g
	R = f
	S = 0
	T = aq
	U = jk
	V = ak
	goto a
an:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	f = d5
	goto g
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bW
	jb = m.G9
	bk = Fn6235(m, jb, b+84, -2147483647, bW)
	a = m.M
	if bk != 0 {
		goto cd
	}
	d2 = 0
	Q = g
	R = d2
	S = bW
	T = aq
	U = o
	V = d2
	goto a
b9:
	bj = m.Env.PyDict_Copy(m, o)
	a = m.M
	if bj == 0 {
		dZ = 0
		Q = g
		R = dZ
		S = dZ
		T = aq
		U = o
		V = ak
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d0 {
		f = bj
		goto g
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d1
	if d1 == 0 {
		d5 = bj
		goto an
	}
	f = bj
	goto g
cd:
	d3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d3 {
		f = bk
		goto g
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d4
	if d4 != 0 {
		f = bk
		goto g
	}
	d5 = bk
	goto an
ca:
	jf = m.Env.PyObject_GetAttr(m, c, d6)
	a = m.M
	al = jf
	goto cb
am:
	gK = 0
	Q = g
	R = f
	S = gK
	T = gJ
	U = gK
	V = ak
	goto a
cc:
	jl = m.Env.PyDict_Update(m, f, al)
	a = m.M
	if -1 < jl {
		goto ce
	}
	jm = m.G4
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = m.Env.PyErr_ExceptionMatches(m, jn)
	a = m.M
	if jo == 0 {
		bs = aq
		bt = al
		bu = ak
		goto l
	}
	jp = *(*int32)(unsafe.Add(a, uint32(al)+4))
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = jq
	jr = m.G1
	js = m.G16
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	ju = m.Env.PyErr_Format(m, jt, jr+58801, b)
	a = m.M
	Q = g
	R = f
	S = 0
	T = aq
	U = al
	V = ak
	goto a
l:
	Q = g
	R = f
	S = 0
	T = bs
	U = bt
	V = bu
	goto a
ce:
	d8 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < d8 {
		goto ao
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = d9
	if d9 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ao:
	jv = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[445])))
	jw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(jw)+72))
	if eb == 0 {
		goto cf
	}
	jx = m.T0[eb].(func(*base.Module, int32, int32) int32)(m, d, ea)
	a = m.M
	P = jx
cg:
	bl = 1513
	if P == 0 {
		gJ = bl
		goto am
	}
	jz = *(*int32)(unsafe.Add(a, uint32(P)+4))
	jA = m.G11
	if jz != jA {
		goto ap
	}
	jB = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, P)
	a = m.M
	if jB == 0 {
		goto ap
	}
	ec = *(*int32)(unsafe.Add(a, uint32(P)))
	if ec <= 1073741823 {
		goto ch
	}
	h = P
K:
	jD = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[445])))
	jE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(jE)+72))
	if eh == 0 {
		goto ci
	}
	jF = m.T0[eh].(func(*base.Module, int32, int32) int32)(m, c, eg)
	a = m.M
	ax = jF
cj:
	if ax == 0 {
		bs = bl
		bt = h
		bu = ak
		goto l
	}
	ei = 0
	jH = m.Env.PyList_Extend(m, h, ax)
	a = m.M
	if jH < ei {
		Q = g
		R = f
		S = ax
		T = bl
		U = h
		V = ei
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ej {
		goto aq
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ek
	if ek != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aq:
	jI = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[446])))
	jJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	em = *(*int32)(unsafe.Add(a, uint32(jJ)+72))
	if em == 0 {
		goto ck
	}
	jK = m.T0[em].(func(*base.Module, int32, int32) int32)(m, d, el)
	a = m.M
	k = jK
cl:
	bY = 1514
	ar = 0
	if k == ar {
		bs = bY
		bt = h
		bu = ar
		goto l
	}
	jM = m.G26
	if k == jM {
		goto ar
	}
	jN = m.G14
	if k == jN {
		goto ar
	}
	jO = m.G5
	if k != jO {
		goto cm
	}
ar:
	jP = m.G26
	ep = base.B2i32(k == jP)
cn:
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if ep != 0 {
		goto co
	}
	if 1073741823 < az {
		goto as
	}
	eq = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eq
	if eq != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
as:
	jQ = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[446])))
	jR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	es = *(*int32)(unsafe.Add(a, uint32(jR)+72))
	if es == 0 {
		goto cp
	}
	jS = m.T0[es].(func(*base.Module, int32, int32) int32)(m, c, er)
	a = m.M
	an = jS
cq:
	if an == 0 {
		bs = bY
		bt = h
		bu = ar
		goto l
	}
	aW = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aW {
		p = an
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aW + 1
	if aW == 1073741823 {
		p = an
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aW
	if aW == 0 {
		bZ = an
		goto at
	}
	p = an
e:
	jU = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[447])))
	jV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(jV)+72))
	if eu == 0 {
		goto cr
	}
	jW = m.T0[eu].(func(*base.Module, int32, int32) int32)(m, d, et)
	a = m.M
	l = jW
cs:
	ev = 1515
	if l != 0 {
		goto ct
	}
	Q = g
	R = f
	S = p
	T = ev
	U = h
	V = ar
	goto a
cf:
	jy = m.Env.PyObject_GetAttr(m, d, ea)
	a = m.M
	P = jy
	goto cg
au:
	if 1073741823 < bX {
		h = bm
		goto K
	}
	ef = bX + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ef
	if ef != 0 {
		h = bm
		goto K
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	h = bm
	goto K
ap:
	ee = m.Env.PySequence_List(m, P)
	a = m.M
	if ee != 0 {
		goto cu
	}
	Q = g
	R = f
	S = P
	T = bl
	U = 0
	V = ak
	goto a
ch:
	ed = ec + 1
	*(*int32)(unsafe.Add(a, uint32(P))) = ed
	bm = P
	bX = ed
	goto au
cu:
	jC = *(*int32)(unsafe.Add(a, uint32(P)))
	bm = ee
	bX = jC
	goto au
ci:
	jG = m.Env.PyObject_GetAttr(m, c, eg)
	a = m.M
	ax = jG
	goto cj
ck:
	jL = m.Env.PyObject_GetAttr(m, d, el)
	a = m.M
	k = jL
	goto cl
cm:
	en = 0
	eo = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if en <= eo {
		ep = eo
		goto cn
	}
	ay = 0
	s = ay
	t = g
	u = j
	v = f
	w = ay
	x = n
	y = en
	K = e
	z = bY
	A = i
	B = h
	C = ay
	D = ay
	E = ay
	F = ay
	G = ay
	H = k
	I = J
	goto b
at:
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	p = bZ
	goto e
co:
	if 1073741823 < az {
		p = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = az + 1
	if az == 1073741823 {
		p = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = az
	if az != 0 {
		p = k
		goto e
	}
	bZ = k
	goto at
cp:
	jT = m.Env.PyObject_GetAttr(m, c, er)
	a = m.M
	an = jT
	goto cq
cr:
	jX = m.Env.PyObject_GetAttr(m, d, et)
	a = m.M
	l = jX
	goto cs
ct:
	jY = m.G26
	if l == jY {
		goto av
	}
	jZ = m.G14
	if l == jZ {
		goto av
	}
	j0 = m.G5
	if l != j0 {
		goto cv
	}
av:
	j1 = m.G26
	ey = base.B2i32(l == j1)
cw:
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if ey == 0 {
		goto cx
	}
	if 1073741823 < aA {
		goto aw
	}
	ez = aA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ez
	if ez != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aw:
	j2 = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[447])))
	j3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(j3)+72))
	if eB == 0 {
		goto cy
	}
	j4 = m.T0[eB].(func(*base.Module, int32, int32) int32)(m, c, eA)
	a = m.M
	ao = j4
cz:
	if ao != 0 {
		goto cA
	}
	Q = g
	R = f
	S = p
	T = 1516
	U = h
	V = ar
	goto a
cv:
	ew = 0
	ex = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if ew <= ex {
		ey = ex
		goto cw
	}
	gL = g
	gM = f
	gN = p
	gO = ev
	gP = h
	gQ = l
	gR = ew
	goto bR
c:
	eC = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[435])))
	b1 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[442])))
	j7 = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, j6, b1, j7)
	a = m.M
	if aY == 0 {
		goto cB
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eD {
		ae = aY
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = eD + 1
	ae = aY
ax:
	kb = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[448])))
	kc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(kc)+72))
	if eH == 0 {
		goto cC
	}
	kd = m.T0[eH].(func(*base.Module, int32, int32) int32)(m, c, eG)
	a = m.M
	aB = kd
cD:
	if aB != 0 {
		goto cE
	}
	gB = 1518
	gC = ar
	gD = ae
cF:
	gE = gB
	gF = gC
	gG = gD
cG:
	bo = gE
	bp = gF
	bq = 0
	br = gG
L:
	a5 = bo
	a6 = bp
	a7 = bq
	a8 = br
	a9 = 0
m:
	gI = 0
	cc = gI
	cd = e
	ce = a5
	cf = a6
	cg = a7
	ch = a8
	ci = a9
	cj = gI
ay:
	s = 0
	t = g
	u = j
	v = f
	w = cc
	x = n
	y = p
	K = cd
	z = ce
	A = i
	B = h
	C = cf
	D = cg
	E = ch
	F = ci
	G = cj
	H = aa
	I = J
	goto b
az:
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	aa = b0
	goto c
cA:
	aX = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aX {
		aa = ao
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aX + 1
	if aX == 1073741823 {
		aa = ao
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aX
	if aX != 0 {
		aa = ao
		goto c
	}
	b0 = ao
	goto az
cx:
	if 1073741823 < aA {
		aa = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aA + 1
	if aA == 1073741823 {
		aa = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aA
	if aA == 0 {
		b0 = l
		goto az
	}
	aa = l
	goto c
cy:
	j5 = m.Env.PyObject_GetAttr(m, c, eA)
	a = m.M
	ao = j5
	goto cz
aA:
	gH = 0
	bo = 1517
	bp = ar
	bq = gH
	br = gH
	goto L
cB:
	eE = m.Env.PyErr_Occurred(m)
	a = m.M
	if eE == 0 {
		goto cH
	}
	j8 = m.G20
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	ka = m.Env.PyErr_GivenExceptionMatches(m, eE, j9)
	a = m.M
	if ka == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cH:
	eF = Fn6258(m, b1)
	a = m.M
	if eF == 0 {
		goto aA
	}
	ae = eF
	goto ax
cC:
	ke = m.Env.PyObject_GetAttr(m, c, eG)
	a = m.M
	aB = ke
	goto cD
cE:
	kf = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[448])))
	kg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(kg)+72))
	if eJ == 0 {
		goto cI
	}
	kh = m.T0[eJ].(func(*base.Module, int32, int32) int32)(m, d, eI)
	a = m.M
	aK = kh
cJ:
	if aK != 0 {
		goto cK
	}
	e6 = 1519
	e7 = ar
	e8 = ae
	e9 = aB
cL:
	a5 = e6
	a6 = e7
	a7 = 0
	a8 = e8
	a9 = e9
	goto m
cI:
	ki = m.Env.PyObject_GetAttr(m, d, eI)
	a = m.M
	aK = ki
	goto cJ
aB:
	gB = 1521
	gC = q
	gD = bn
	goto cF
cM:
	ku = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[449])))
	kv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(kv)+72))
	if fb == 0 {
		goto cN
	}
	kw = m.T0[fb].(func(*base.Module, int32, int32) int32)(m, d, fa)
	a = m.M
	aM = kw
cO:
	if aM != 0 {
		goto cP
	}
	a5 = e5
	a6 = q
	a7 = aC
	a8 = bn
	a9 = af
	goto m
cK:
	kj = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	kk = m.G32
	if kj == kk {
		goto cQ
	}
	aL = 0
	eO = b + 84
	eP = -2147483646
	aZ = ae
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL
	eQ = 0
	q = Fn6235(m, aZ, eO, eP, eQ)
	a = m.M
	if aL == eQ {
		goto M
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eR {
		goto M
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eS
	if eS != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
M:
	eT = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eT {
		goto aC
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eU
	if eU != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aC:
	eV = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eV {
		goto aD
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eW
	if eW != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aD:
	eX = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eX {
		goto aE
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eY
	if eY != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aE:
	bn = 0
	if q != 0 {
		goto cS
	}
	gE = 1517
	gF = 0
	gG = bn
	goto cG
cQ:
	b2 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	eK = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < eK {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = eK + 1
cT:
	eL = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < eL {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = eL + 1
cU:
	eM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eM {
		goto aF
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eN
	if eN != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aF:
	aL = b3
	eO = b + 80
	eP = 3
	aZ = b2
	goto cR
cS:
	eZ = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[435])))
	b4 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[442])))
	km = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, kl, b4, km)
	a = m.M
	if a0 == 0 {
		goto cV
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e0 {
		af = a0
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = e0 + 1
	af = a0
aG:
	kq = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[449])))
	kr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(kr)+72))
	if e4 == 0 {
		goto cW
	}
	ks = m.T0[e4].(func(*base.Module, int32, int32) int32)(m, c, e3)
	a = m.M
	aC = ks
cX:
	e5 = 1522
	if aC != 0 {
		goto cM
	}
	e6 = e5
	e7 = q
	e8 = bn
	e9 = af
	goto cL
cV:
	e1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e1 == 0 {
		goto cY
	}
	kn = m.G20
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	kp = m.Env.PyErr_GivenExceptionMatches(m, e1, ko)
	a = m.M
	if kp == 0 {
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cY:
	e2 = Fn6258(m, b4)
	a = m.M
	if e2 == 0 {
		goto aB
	}
	af = e2
	goto aG
cW:
	kt = m.Env.PyObject_GetAttr(m, c, e3)
	a = m.M
	aC = kt
	goto cX
cN:
	kx = m.Env.PyObject_GetAttr(m, d, fa)
	a = m.M
	aM = kx
	goto cO
cP:
	ky = *(*int32)(unsafe.Add(a, uint32(af)+4))
	kz = m.G32
	if ky == kz {
		goto cZ
	}
	aN = 0
	fg = b + 84
	a1 = af
	fh = -2147483646
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aN
	fi = 0
	ag = Fn6235(m, a1, fg, fh, fi)
	a = m.M
	if aN == fi {
		goto N
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fj {
		goto N
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fk
	if fk != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
N:
	fl = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fl {
		goto aH
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fm
	if fm != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aH:
	fn = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fn {
		goto aI
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fo
	if fo != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aI:
	fp = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fp {
		goto aJ
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fq
	if fq != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aJ:
	a2 = 0
	if ag != 0 {
		goto c1
	}
	bo = 1521
	bp = q
	bq = a2
	br = 0
	goto L
cZ:
	b5 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	fc = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < fc {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = fc + 1
c2:
	fd = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < fd {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = fd + 1
c3:
	fe = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fe {
		goto aK
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ff
	if ff != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aK:
	aN = b6
	fg = b + 80
	a1 = b5
	fh = 3
	goto c0
c1:
	kA = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[450])))
	kB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(kB)+72))
	if fs == 0 {
		goto c4
	}
	kC = m.T0[fs].(func(*base.Module, int32, int32) int32)(m, d, fr)
	a = m.M
	ah = kC
c5:
	if ah != 0 {
		goto c6
	}
	bo = 1524
	bp = q
	bq = a2
	br = ag
	goto L
c4:
	kD = m.Env.PyObject_GetAttr(m, d, fr)
	a = m.M
	ah = kD
	goto c5
c6:
	ft = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[435])))
	b7 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[451])))
	kF = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, kE, b7, kF)
	a = m.M
	if a3 == 0 {
		goto c7
	}
	fu = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fu {
		ai = a3
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = fu + 1
	ai = a3
aL:
	kJ = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[452])))
	kK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(kK)+72))
	if fy == 0 {
		goto c8
	}
	kL = m.T0[fy].(func(*base.Module, int32, int32) int32)(m, c, fx)
	a = m.M
	aD = kL
c9:
	fz = 1526
	if aD != 0 {
		goto da
	}
	cc = 0
	cd = e
	ce = fz
	cf = q
	cg = a2
	ch = ag
	ci = ah
	cj = ai
	goto ay
aM:
	a5 = 1525
	a6 = q
	a7 = a2
	a8 = ag
	a9 = ah
	goto m
c7:
	fv = m.Env.PyErr_Occurred(m)
	a = m.M
	if fv == 0 {
		goto db
	}
	kG = m.G20
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	kI = m.Env.PyErr_GivenExceptionMatches(m, fv, kH)
	a = m.M
	if kI == 0 {
		goto aM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
db:
	fw = Fn6258(m, b7)
	a = m.M
	if fw == 0 {
		goto aM
	}
	ai = fw
	goto aL
c8:
	kM = m.Env.PyObject_GetAttr(m, c, fx)
	a = m.M
	aD = kM
	goto c9
da:
	kN = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[452])))
	kO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(kO)+72))
	if fB == 0 {
		goto dc
	}
	kP = m.T0[fB].(func(*base.Module, int32, int32) int32)(m, d, fA)
	a = m.M
	aO = kP
dd:
	if aO != 0 {
		goto de
	}
	s = aD
	t = g
	u = j
	v = f
	w = 0
	x = n
	y = p
	K = e
	z = fz
	A = i
	B = h
	C = q
	D = a2
	E = ag
	F = ah
	G = ai
	H = aa
	I = J
	goto b
dc:
	kQ = m.Env.PyObject_GetAttr(m, d, fA)
	a = m.M
	aO = kQ
	goto dd
de:
	kR = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	kS = m.G32
	if kR == kS {
		goto df
	}
	fG = b + 84
	aP = 0
	fH = -2147483646
	a4 = ai
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aP
	fI = 0
	aQ = Fn6235(m, a4, fG, fH, fI)
	a = m.M
	if aP == fI {
		goto O
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fJ {
		goto O
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fK
	if fK != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
O:
	fL = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fL {
		goto aN
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fM
	if fM != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aN:
	fN = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fN {
		goto aO
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fO
	if fO != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aO:
	fP = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fP {
		goto aP
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fQ
	if fQ != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aP:
	if aQ != 0 {
		goto dh
	}
	a5 = 1525
	a6 = q
	a7 = 0
	a8 = ag
	a9 = ah
	goto m
df:
	b8 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	fC = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < fC {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = fC + 1
di:
	fD = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < fD {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = fD + 1
dj:
	fE = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fE {
		goto aQ
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fF
	if fF != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aQ:
	fG = b + 80
	aP = b9
	fH = 3
	a4 = b8
	goto dg
dh:
	kT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kU = m.G32
	if kT == kU {
		goto dk
	}
	fV = b + 80 | 4
	aR = e
	fW = -2147483648
	am = 0
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = am
	kV = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[453])))
	if aE == 0 {
		goto dm
	}
	fX = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fX {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = fX + 1
dn:
	fY = m.Env.PyObject_Vectorcall(m, aR, fV, fW, aE)
	a = m.M
	if am == 0 {
		goto P
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fZ {
		goto P
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = f0
	if f0 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
P:
	f1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < f1 {
		goto aR
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = f2
	if f2 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aR:
	f3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < f3 {
		goto aS
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = f4
	if f4 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aS:
	f5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < f5 {
		goto aT
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = f6
	if f6 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aT:
	f7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < f7 {
		goto aU
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = f8
	if f8 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aU:
	f9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < f9 {
		goto aV
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ga
	if ga != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aV:
	gb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gb {
		goto aW
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gc
	if gc != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aW:
	gd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gd {
		goto aX
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ge
	if ge != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aX:
	gf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gf {
		goto aY
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gg
	if gg != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aY:
	gh = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gh {
		goto aZ
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gi
	if gi != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aZ:
	gj = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gj {
		goto a0
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gk
	if gk != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
a0:
	gl = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gl {
		goto a1
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gm
	if gm != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
a1:
	gn = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gn {
		goto a2
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gp
	if gp != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a2:
	gq = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gq {
		goto a3
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gr
	if gr != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a3:
	gs = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gs {
		goto a4
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gt
	if gt != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
a4:
	gu = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gu {
		goto a5
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gv
	if gv != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
a5:
	gw = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gw {
		goto a6
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gx
	if gx != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
a6:
	if fY != 0 {
		ba = fY
		goto bi
	}
	aF = 1502
	goto d
dk:
	ca = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fR = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < fR {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = fR + 1
do:
	fS = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < fS {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = fS + 1
dp:
	fT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fT {
		goto a7
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fU
	if fU != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a7:
	fV = b + 80
	aR = ca
	fW = 1
	am = cb
	goto dl
dm:
	gy = 0
	if am == gy {
		goto Q
	}
	gz = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gz {
		goto Q
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gA
	if gA != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
Q:
	cc = aQ
	cd = aR
	ce = 1502
	cf = q
	cg = gy
	ch = ag
	ci = ah
	cj = 0
	goto ay
}
func Fn9145(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ku, b, eS, cy, eT, kv, eU, eV, bA, kw, dC, kx, eW, eX, eY, eZ int32
	var e0, c, dD, e1, e2, e3, aq, e4, ky, kz, e5, kA, kB, kC, Q, e6 int32
	var e7, e8, kD, kE, kF, kG, e9, fa, dE, fb, fc, fd, bB, kH, bC, kI int32
	var kJ, kK, kL, fe, ff, fg, kM, Z, kN, fh, dF, cz, kO, kP, kQ, fi int32
	var aa, fj, kR, kS, kT, fk, bD, ar, fl, fm, fn, kU, kV, bE, fo, fp int32
	var cA, aT, fq, fr, fs, kW, kX, kY, kZ, ft, k0, k1, fu, k2, cB, g int32
	var fv, fw, k3, cC, k4, cD, k5, fx, dG, k6, k7, k8, k9, fy, ab, fz int32
	var la, lb, fA, lc, fB, bF, fC, fD, fE, ld, le, bG, fF, fG, cE, lf int32
	var aU, fH, lg, fI, lh, fJ, fK, li, f, lj, fL, lk, fM, ll, fN, lm int32
	var ln, aV, lo, lp, d, aW, bH, fO, fP, fQ, lq, ac, fR, lr, fS, fT int32
	var ls, e, cF, bI, h, dH, bJ, fU, fV, fW, lt, fX, lu, fY, lv, lw int32
	var T, fZ, cG, lx, ly, cH, bK, f0, f1, f2, f3, lz, f4, dI, lA, f5 int32
	var as, bL, f6, f7, bM, f8, ad, f9, ga, gb, gc, gd, ge, gf, gg, gh int32
	var gi, dJ, lB, lC, aX, gj, gk, aY, gl, gm, v, gn, gp, gq, gr, gs int32
	var gt, gu, dK, gv, gw, gx, lD, lE, gy, gz, cI, gA, lF, gB, dL, gC int32
	var gD, bN, lG, lH, lI, lJ, dM, gE, gF, gG, lK, lL, lM, cJ, gH, dN int32
	var gI, gJ, dO, gK, bO, bP, gL, gM, D, gN, gO, lN, dP, ae, bQ, gP int32
	var lO, lP, gQ, gR, gS, gT, gU, bR, i, dQ, gV, gW, at, gX, lQ, lR int32
	var gY, lS, lT, lU, R, gZ, g0, lV, lW, lX, lY, g1, g2, dR, g3, g4 int32
	var g5, af, g6, dS, g7, lZ, l3, aZ, g8, g9, ha, hb, hc, l4, hd, dT int32
	var cK, l5, l6, l7, he, U, l8, dU, l9, cL, ma, mb, mc, hf, ag, dV int32
	var md, me, mf, hg, mg, mh, hh, hi, hj, hk, hl, bS, hm, hn, ho, hp int32
	var hq, mi, mj, bT, hr, hs, cM, a0, ht, hu, au, hv, hw, hx, hy, mk int32
	var ah, hz, hA, dW, ml, mm, hB, V, mn, dX, mo, cN, mp, mq, mr, hC int32
	var ai, dY, ms, mt, mu, hD, mv, mw, hE, hF, hG, hH, hI, bU, hJ, hK int32
	var hL, hM, hN, mx, my, bV, hO, hP, cO, a1, hQ, hR, hS, dZ, mz, mA int32
	var hT, S, mB, hU, hV, mC, cP, mD, mE, mF, hW, aj, d0, mG, mH, mI int32
	var hX, mJ, mK, hY, hZ, h0, h1, h2, bW, h3, h4, h5, h6, h7, h8, mL int32
	var mM, bX, h9, ia, cQ, a2, ib, ic, u, w, x, y, z, A, ak, id int32
	var ie, mN, d1, mO, bY, ig, ih, mP, mQ, mR, ii, av, ij, ik, il, im int32
	var in, mS, io, d2, mT, ip, mU, mV, C, iq, mW, mX, ir, is, it, iu int32
	var iv, cR, iw, ix, iy, iz, iA, iB, iC, iD, iE, mY, iF, iG, iH, iI int32
	var iJ, mZ, cS, d3, cT, cU, iK, B, cV, bZ, W, aw, m0, m1, iL, m2 int32
	var d4, iM, d5, iN, d6, iO, d7, iP, iQ, m3, m4, m5, iR, iS, b0, iT int32
	var iU, iV, m6, d8, iW, m7, m8, m9, na, nb, nc, nd, iX, ne, nf, d9 int32
	var iY, ng, nh, ni, nj, nk, nl, nm, ea, nn, no, E, np, iZ, i0, nq int32
	var nr, ns, nt, ax, i1, nu, nv, i2, i3, i4, i5, nw, eb, nx, b1, i6 int32
	var i7, ny, nz, nA, i8, X, nB, nC, ec, ed, i9, ja, jb, jc, b2, jd int32
	var a3, je, jf, jg, jh, ji, jj, jk, jl, cW, jm, jn, nD, ay, jo, nE int32
	var nF, nG, jp, jq, nH, nI, cX, jr, js, jt, ju, jv, ee, ef, eg, eh int32
	var ei, ej, ek, el, jw, jx, jy, jz, jA, nJ, jB, jC, nK, nL, nM, cY int32
	var cZ, c0, c1, c2, c3, c4, c5, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, jD, jE, b3, b4, b5, b6, b7, b8, b9, ca, cb, c6, aJ, aK, Y int32
	var aL, aM, aN, aO, aP, aQ, aR, jF, jG, em, en, eo, ep, eq, er, es int32
	var et, eu, ev, ew, ex, ey, ez, jH, F, G, H, I, J, K, L, N int32
	var O, P, jI, jJ, jK, a4, cc, cd, jL, jM, jN, jO, jP, c7, c8, c9 int32
	var da, db, dc, dd, de, df, dg, jQ, jR, jS, dh, jT, jU, jV, jW, jX int32
	var jY, jZ, j0, j1, j2, j3, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ int32
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, eK, bf, bg, bh, bi, bj int32
	var bk, bl, bm, bn, bo, bp, j4, j5, ce, cf, cg, ch, ci, cj, ck, cl int32
	var cm, aS, j6, j7, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, j8 int32
	var j9, di, dj, dk, dl, dm, dn, do, dp, dq, dr, bq, br, bs, al, am int32
	var an, ao, ap, ka, eL, eM, eN, eO, eP, eQ, eR, kb, j, k, l, n int32
	var o, p, q, r, s, t, kc, bt, ds, dt, du, dv, bu, bv, bw, bx int32
	var by, kd, ke, kf, kg, kh, ki, kj, kk, kl, km, kn, ko, dw, dx, dy int32
	var dz, kp, kq, dA, dB, bz, kr, ks int32
	var kt, nN int64
	_, _, _, _, _, _, _, _, _, _ = kw, kC, lJ, lM, lU, m9, ni, ns, nG, nM
	ku = m.G0
	b = ku - 176
	m.G0 = b
	eS = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[454])))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[455])))
	if eT < 1 {
		goto L
	}
	kv = *(*int32)(unsafe.Add(a, uint32(cy)+16))
	if kv != 16 {
		goto L
	}
	eU = m.G1
	eV = eT + -1
	*(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[455]))) = eV
	bA = *(*int32)(unsafe.Add(a, uint32(eU+982836+eV<<2)+2940))
	kt = 0
	*(*int64)(unsafe.Add(a, uint32(bA)+8)) = kt
	*(*int64)(unsafe.Add(a, uint32(bA))) = kt
	kw = m.Env.PyObject_Init(m, bA, cy)
	a = m.M
	m.Env.PyObject_GC_Track(m, bA)
	a = m.M
	c = bA
a3:
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dD
	e1 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < e1 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = e1 + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	e2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < e2 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e2 + 1
a5:
	e3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < e3 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = e3 + 1
a6:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e4 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < e4 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = e4 + 1
a7:
	ky = *(*int32)(unsafe.Add(a, uint32(c)+8))
	kz = *(*int32)(unsafe.Add(a, uint32(ky)+8))
	if kz != 0 {
		goto a8
	}
	e5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e5 + 66850
	kA = m.G17
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = m.Env.PyErr_Format(m, kB, e5+67446, b)
	a = m.M
a9:
	e6 = 0
	jL = aq
	jM = l2
	jN = 950
	jO = e6
	jP = e6
ba:
	c7 = 0
	c8 = jL
	c9 = jM
	da = jN
	db = jO
	dc = jP
	dd = c7
	de = c7
	df = c7
	dg = c7
bb:
	jQ = *(*int32)(unsafe.Add(a, uint32(c8)))
	if jQ <= 1073741823 {
		goto bc
	}
	jR = 0
	a5 = jR
	a6 = c9
	a7 = da
	a8 = db
	a9 = dc
	ba = dd
	bb = de
	bc = jR
	bd = df
	be = dg
i:
	eK = 0
	if bd == eK {
		ce = a5
		cf = a6
		cg = a7
		ch = eK
		ci = a8
		cj = a9
		ck = ba
		cl = bb
		cm = bc
		aS = be
		goto o
	}
	bf = a5
	bg = a6
	bh = a7
	bi = eK
	bj = a8
	bk = a9
	bl = ba
	bm = bb
	bn = bc
	bo = bd
	bp = be
p:
	j4 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < j4 {
		ce = bf
		cf = bg
		cg = bh
		ch = bi
		ci = bj
		cj = bk
		ck = bl
		cl = bm
		cm = bn
		aS = bp
		goto o
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = j5
	if j5 != 0 {
		ce = bf
		cf = bg
		cg = bh
		ch = bi
		ci = bj
		cj = bk
		ck = bl
		cl = bm
		cm = bn
		aS = bp
		goto o
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	ce = bf
	cf = bg
	cg = bh
	ch = bi
	ci = bj
	cj = bk
	ck = bl
	cl = bm
	cm = bn
	aS = bp
o:
	if aS == 0 {
		goto q
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < j6 {
		goto q
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = j7
	if j7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
q:
	if ch == 0 {
		di = ce
		dj = cf
		dk = b
		dl = cg
		dm = c
		dn = ci
		do = cj
		dp = ck
		dq = cl
		dr = cm
		goto r
	}
	cn = ce
	co = cf
	cp = b
	cq = cg
	cr = ch
	cs = c
	ct = ci
	cu = cj
	cv = ck
	cw = cl
	cx = cm
M:
	j8 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < j8 {
		di = cn
		dj = co
		dk = cp
		dl = cq
		dm = cs
		dn = ct
		do = cu
		dp = cv
		dq = cw
		dr = cx
		goto r
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = j9
	if j9 != 0 {
		di = cn
		dj = co
		dk = cp
		dl = cq
		dm = cs
		dn = ct
		do = cu
		dp = cv
		dq = cw
		dr = cx
		goto r
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
	di = cn
	dj = co
	dk = cp
	dl = cq
	dm = cs
	dn = ct
	do = cu
	dp = cv
	dq = cw
	dr = cx
r:
	j = di
	k = dj
	l = dk
	n = dl
	o = dm
	p = dn
	q = do
	r = dr
	s = dp
	t = dq
a:
	kc = m.G1
	Fn8855(m, kc+40756, n, kc+1770)
	a = m.M
	bt = j
	ds = 0
	dt = k
	du = l
	dv = o
	bu = p
	bv = q
	bw = r
	bx = s
	by = t
N:
	if bu == 0 {
		goto s
	}
	kd = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < kd {
		goto s
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = ke
	if ke != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
s:
	if bv == 0 {
		goto t
	}
	kf = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < kf {
		goto t
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = kg
	if kg != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
t:
	if by == 0 {
		goto u
	}
	kh = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < kh {
		goto u
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = ki
	if ki != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
u:
	if bx == 0 {
		goto v
	}
	kj = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < kj {
		goto v
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = kk
	if kk != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
v:
	if bw == 0 {
		goto w
	}
	kl = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < kl {
		goto w
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = km
	if km != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
w:
	if bt == 0 {
		goto x
	}
	kn = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < kn {
		goto x
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = ko
	if ko != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
x:
	if dt == 0 {
		dA = ds
		dB = du
		bz = dv
		goto y
	}
	dw = ds
	dx = dt
	dy = du
	dz = dv
bd:
	kp = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < kp {
		dA = dw
		dB = dy
		bz = dz
		goto y
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = kq
	if kq != 0 {
		dA = dw
		dB = dy
		bz = dz
		goto y
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
	dA = dw
	dB = dy
	bz = dz
y:
	kr = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < kr {
		goto O
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = ks
	if ks != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
O:
	m.G0 = dB + 176
	return dA
z:
	kb = 0
	j = kb
	k = eL
	l = b
	n = eM
	o = eN
	p = eO
	q = eP
	r = kb
	s = eQ
	t = eR
	goto a
c:
	ka = 0
	eL = al
	eM = am
	eN = an
	eO = ao
	eP = ap
	eQ = ka
	eR = ka
	goto z
e:
	al = l2
	am = bq
	an = br
	ao = bs
	ap = 0
	goto c
L:
	dC = 0
	kx = *(*int32)(unsafe.Add(a, uint32(cy)+152))
	eW = m.T0[kx].(func(*base.Module, int32, int32) int32)(m, cy, dC)
	a = m.M
	if eW != 0 {
		c = eW
		goto a3
	}
	eX = 943
	eY = m.G5
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < eZ {
		bq = eX
		br = eY
		bs = dC
		goto e
	}
	e0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e0))) = eZ + 1
	al = l2
	am = eX
	an = e0
	ao = dC
	ap = 0
	goto c
A:
	a5 = eA
	a6 = eB
	a7 = eC
	a8 = eD
	a9 = eE
	ba = eG
	bb = eH
	bc = eF
	bd = eI
	be = eJ
	goto i
P:
	m.Env.X_Py_Dealloc(m, jU)
	a = m.M
	eA = jT
	eB = jV
	eC = jW
	eD = jX
	eE = jY
	eF = jZ
	eG = j0
	eH = j1
	eI = j2
	eJ = j3
	goto A
be:
	e7 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < e7 {
		goto Q
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = e8
	if e8 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
Q:
	kD = m.G26
	if Q == kD {
		goto R
	}
	kE = m.G14
	if Q == kE {
		goto R
	}
	kF = m.G5
	if Q != kF {
		goto bf
	}
R:
	kG = m.G26
	fb = base.B2i32(Q == kG)
bg:
	fc = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fc {
		goto S
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fd
	if fd != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
S:
	if fb == 0 {
		goto bh
	}
	bB = 0
	kH = m.G5
	if l2 != kH {
		u = l2
		w = bB
		x = bB
		y = bB
		z = bB
		A = bB
		goto T
	}
	bC = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[456])))
	kJ = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[457])))
	kK = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[458])))
	kL = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[459])))
	fe = 0
	ff = m.G5
	fg = Fn8839(m, bC+853452, fe, kL, c, kK, kJ, kI)
	a = m.M
	if fg != 0 {
		dw = fg
		dx = ff
		dy = b
		dz = c
		goto bd
	}
	al = ff
	am = 952
	an = c
	ao = fe
	ap = 0
	goto c
a8:
	Q = Fn9142(m, aq)
	a = m.M
	if Q != 0 {
		goto be
	}
	goto a9
g:
	al = a4
	am = cc
	an = c
	ao = a4
	ap = cd
	goto c
b:
	jI = *(*int32)(unsafe.Add(a, uint32(G)))
	if jI <= 1073741823 {
		goto bi
	}
	eA = F
	eB = H
	eC = I
	eD = J
	eE = K
	eF = L
	eG = N
	eH = O
	eI = P
	eJ = 0
	goto A
B:
	jH = 0
	F = jH
	G = ex
	H = f
	I = ey
	J = g
	K = d
	L = jH
	N = h
	O = e
	P = ez
	goto b
C:
	ex = ew
	ey = 971
	ez = 0
	goto B
U:
	if em == 0 {
		goto bj
	}
	F = eo
	G = em
	H = en
	I = ep
	J = eq
	K = er
	L = es
	N = et
	O = eu
	P = ev
	goto b
d:
	jF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < jF {
		goto V
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = jG
	if jG != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
V:
	em = aR
	en = aJ
	eo = 0
	ep = aK
	eq = aL
	er = aM
	es = aP
	et = aN
	eu = aO
	ev = aQ
	goto U
j:
	c6 = 0
	if b5 == c6 {
		a5 = c6
		a6 = b3
		a7 = b4
		a8 = b6
		a9 = b7
		ba = b8
		bb = b9
		bc = ca
		bd = cb
		be = c6
		goto i
	}
	aJ = b3
	aK = b4
	Y = b5
	aL = b6
	aM = b7
	aN = b8
	aO = b9
	aP = ca
	aQ = cb
	aR = c6
	goto d
h:
	jD = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jD {
		b3 = az
		b4 = aA
		b5 = aB
		b6 = aC
		b7 = aD
		b8 = aF
		b9 = aG
		ca = aH
		cb = aI
		goto j
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = jE
	if jE != 0 {
		b3 = az
		b4 = aA
		b5 = aB
		b6 = aC
		b7 = aD
		b8 = aF
		b9 = aG
		ca = aH
		cb = aI
		goto j
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	b3 = az
	b4 = aA
	b5 = aB
	b6 = aC
	b7 = aD
	b8 = aF
	b9 = aG
	ca = aH
	cb = aI
	goto j
D:
	c5 = 0
	if c2 == c5 {
		eL = cY
		eM = cZ
		eN = c
		eO = c0
		eP = c1
		eQ = c3
		eR = c4
		goto z
	}
	az = cY
	aA = cZ
	aB = c5
	aC = c0
	aD = c1
	aE = c2
	aF = c3
	aG = c4
	aH = c5
	aI = c5
	goto h
bf:
	e9 = 0
	fa = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	if e9 <= fa {
		fb = fa
		goto bg
	}
	dE = 0
	cY = l2
	cZ = 950
	c0 = dE
	c1 = dE
	c2 = Q
	c3 = e9
	c4 = dE
	goto D
W:
	jy = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < jy {
		goto X
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = jz
	if jz != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
X:
	jA = 971
	nJ = Fn9051(m)
	a = m.M
	if nJ != 0 {
		cY = f
		cZ = jA
		c0 = g
		c1 = d
		c2 = ae
		c3 = h
		c4 = e
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = jx
	jB = m.G1
	if ae != 0 {
		goto bk
	}
	jC = 29262
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = jB + jC
	nK = m.G34
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	nM = m.Env.PyErr_Format(m, nL, jB+55352, b+128)
	a = m.M
	cY = f
	cZ = jA
	c0 = g
	c1 = d
	c2 = ae
	c3 = h
	c4 = e
	goto D
E:
	jw = 0
	F = jw
	G = ee
	H = ef
	I = eg
	J = eh
	K = ei
	L = ej
	N = ek
	O = el
	P = jw
	goto b
Y:
	az = f
	aA = 976
	aB = dU
	aC = g
	aD = d
	aE = U
	aF = h
	aG = e
	aH = i
	aI = 0
	goto h
Z:
	aJ = f
	aK = 981
	Y = V
	aL = g
	aM = d
	aN = h
	aO = e
	aP = i
	aQ = 0
	aR = dX
	goto d
aa:
	ee = ak
	ef = u
	eg = 989
	eh = w
	ei = x
	ej = y
	ek = z
	el = A
	goto E
k:
	np = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iZ = *(*int32)(unsafe.Add(a, uint32(np)+12))
	if iZ != 0 {
		goto bm
	}
	i0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i0 + 50685
	nq = m.G17
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	ns = m.Env.PyErr_Format(m, nr, i0+67446, b+48)
	a = m.M
	j = E
	k = u
	l = b
	n = 994
	o = c
	p = w
	q = x
	r = y
	s = z
	t = A
	goto a
bn:
	nf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(nf)+32))
	if d9 != 0 {
		goto bo
	}
	iY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iY + 293
	ng = m.G17
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	ni = m.Env.PyErr_Format(m, nh, iY+67446, b+32)
	a = m.M
bp:
	j = 0
	k = u
	l = b
	n = 993
	o = c
	p = w
	q = x
	r = y
	s = z
	t = A
	goto a
l:
	W = 0
	aw = cV
bq:
	if bZ != 0 {
		goto br
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	m1 = m.G11
	iL = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if m0 != m1 {
		goto bs
	}
	if iL <= aw {
		goto m
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(m2+aw<<2)))
	iM = *(*int32)(unsafe.Add(a, uint32(d4)))
	if iM < 1073741824 {
		d6 = d4
		iO = iM
		goto ab
	}
	d7 = d4
ac:
	b0 = d7
	iT = aw + 1
bt:
	if W == 0 {
		goto F
	}
	iU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < iU {
		goto F
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = iV
	if iV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
F:
	m6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(m6)+32))
	if d8 != 0 {
		goto bu
	}
	iW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = iW + 293
	m7 = m.G17
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	m9 = m.Env.PyErr_Format(m, m8, iW+67446, b+80)
	a = m.M
bv:
	F = b0
	G = B
	H = u
	I = 991
	J = w
	K = x
	L = y
	N = z
	O = A
	P = 0
	goto b
ad:
	if 1073741823 < d3 {
		B = cS
		cV = cT
		bZ = cU
		goto l
	}
	iK = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = iK
	if iK != 0 {
		B = cS
		cV = cT
		bZ = cU
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	B = cS
	cV = cT
	bZ = cU
	goto l
bw:
	mZ = *(*int32)(unsafe.Add(a, uint32(C)))
	cS = cR
	d3 = mZ
	cT = -1
	cU = iF
	goto ad
ae:
	aJ = u
	aK = iH
	Y = iI
	aL = w
	aM = x
	aN = z
	aO = A
	aP = y
	aQ = iJ
	aR = iG
	goto d
bx:
	mY = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	iF = *(*int32)(unsafe.Add(a, uint32(mY)+112))
	if iF != 0 {
		goto bw
	}
	iG = cR
	iH = iv
	iI = C
	iJ = iu
	goto ae
af:
	aJ = iw
	aK = ix
	Y = iy
	aL = iz
	aM = iA
	aN = iC
	aO = iD
	aP = iB
	aQ = iE
	aR = 0
	goto d
T:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	id = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < id {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = id + 1
by:
	ie = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[457])))
	d1 = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[460])))
	mO = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	bY = m.Env.X_PyDict_GetItem_KnownHash(m, mN, d1, mO)
	a = m.M
	if bY == 0 {
		goto bz
	}
	ig = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ig {
		av = bY
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = ig + 1
	av = bY
ag:
	ij = m.Env.PyObject_IsInstance(m, ak, av)
	a = m.M
	if ij != -1 {
		goto bA
	}
	iG = ak
	iH = 989
	iI = av
	iJ = 0
	goto ae
bh:
	kM = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l2 == kM {
		goto bB
	}
	kN = m.G1
	fh = 957
	dF = 0
	cz = m.Env.PyObject_Repr(m, Z)
	a = m.M
	if cz == dF {
		bq = fh
		br = c
		bs = dF
		goto e
	}
	kO = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[461])))
	kP = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	kQ = m.G33
	if kP == kQ {
		aa = cz
		goto bC
	}
	fi = Fn9078(m, cz, kO)
	a = m.M
	if fi == 0 {
		bq = fh
		br = c
		bs = dF
		goto e
	}
	aa = fi
bC:
	fj = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[462])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = kR
	kS = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[463])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = kS
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aa
	kT = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	bD = Fn9070(m, b+144, 3, kT+70, fk<<25>>31+int32(uint32(fk)>>2)&7)
	a = m.M
	if bD != 0 {
		goto bD
	}
	ar = 0
	aJ = l2
	aK = 956
	Y = aa
	aL = ar
	aM = ar
	aN = ar
	aO = ar
	aP = ar
	aQ = ar
	aR = ar
	goto d
bB:
	fs = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fs {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = fs + 1
bE:
	kW = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[464])))
	kY = m.Env.PyObject_GetOptionalAttr(m, Z, kX, b+144)
	a = m.M
	if kY != 0 {
		goto bF
	}
	kZ = m.G5
	ft = *(*int32)(unsafe.Add(a, uint32(kZ)))
	if 1073741823 < ft {
		goto bG
	}
	k0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(k0))) = ft + 1
bG:
	k1 = m.G5
	g = k1
bH:
	fv = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fv {
		goto ah
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fw
	if fw != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ah:
	k3 = m.G5
	cC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != k3 {
		goto bI
	}
	k4 = m.G1
	cD = m.Env.PyObject_Repr(m, cC)
	a = m.M
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[461])))
	fx = 962
	dG = 0
	k6 = m.G5
	if cD == dG {
		a4 = k6
		cc = fx
		cd = dG
		goto g
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	k8 = m.G33
	if k7 == k8 {
		ab = cD
		goto bJ
	}
	k9 = m.G5
	fy = Fn9078(m, cD, k5)
	a = m.M
	if fy == 0 {
		a4 = k9
		cc = fx
		cd = dG
		goto g
	}
	ab = fy
bJ:
	fz = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[465])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = la
	lb = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[466])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = lb
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ab
	fA = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	lc = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	fB = m.G5
	bF = Fn9070(m, b+144, 3, lc+123, fA<<25>>31+int32(uint32(fA)>>2)&7)
	a = m.M
	if bF != 0 {
		goto bK
	}
	jL = ab
	jM = fB
	jN = 962
	jO = fB
	jP = 0
	goto ba
bD:
	fl = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fl {
		goto ai
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fm
	if fm != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ai:
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fn
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bD
	kU = m.G16
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	bE = Fn8843(m, kV, b+140, -2147483647)
	a = m.M
	fo = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < fo {
		goto aj
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = fp
	if fp != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
aj:
	cA = 955
	if bE == 0 {
		bq = cA
		br = c
		bs = fn
		goto e
	}
	aT = 0
	Fn8888(m, bE, aT, aT, aT)
	a = m.M
	fq = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < fq {
		bq = cA
		br = c
		bs = aT
		goto e
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = fr
	if fr != 0 {
		bq = cA
		br = c
		bs = aT
		goto e
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	al = l2
	am = cA
	an = c
	ao = aT
	ap = 0
	goto c
ak:
	g4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < g4 {
		goto al
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = g5
	if g5 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
al:
	if g3 != 0 {
		u = f
		w = g
		x = d
		y = i
		z = h
		A = e
		goto T
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g6 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < g6 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = g6 + 1
bL:
	dS = 0
	g7 = 973
	lZ = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[460])))
	aZ = Fn8840(m, l3)
	a = m.M
	if aZ == dS {
		iw = f
		ix = g7
		iy = af
		iz = g
		iA = d
		iB = i
		iC = h
		iD = e
		iE = dS
		goto af
	}
	g8 = m.Env.PyObject_IsInstance(m, af, aZ)
	a = m.M
	if g8 != -1 {
		goto bM
	}
	aJ = f
	aK = g7
	Y = af
	aL = g
	aM = d
	aN = h
	aO = e
	aP = i
	aQ = dS
	aR = aZ
	goto d
bN:
	dR = 0
	bf = dR
	bg = f
	bh = fZ
	bi = dR
	bj = g
	bk = d
	bl = h
	bm = e
	bn = dR
	bo = d
	bp = T
	goto p
bO:
	c8 = bK
	c9 = f
	da = 971
	db = g
	dc = d
	dd = h
	de = e
	df = cH
	dg = T
	goto bb
bP:
	gv = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gv {
		goto am
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = gw
	if gw != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
am:
	gx = *(*int32)(unsafe.Add(a, uint32(v)+4))
	lD = m.G13
	if gx == lD {
		goto bQ
	}
	lE = m.G11
	if gx != lE {
		goto bR
	}
	gy = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if gy != 2 {
		bN = gy
		goto an
	}
	gz = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(gz)))
	gA = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < gA {
		gB = gz
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = gA + 1
	lF = *(*int32)(unsafe.Add(a, uint32(v)+12))
	gB = lF
bS:
	dL = *(*int32)(unsafe.Add(a, uint32(gB)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(dL)))
	if gC <= 1073741823 {
		gJ = gC
		dO = dL
		gK = cI
		goto ao
	}
	bO = dL
	bP = cI
ap:
	gL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gL {
		bR = bO
		i = bP
		goto n
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gM
	if gM == 0 {
		gS = v
		gT = bO
		gU = bP
		goto aq
	}
	bR = bO
	i = bP
n:
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bR
	gV = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < gV {
		goto ar
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = gW
	if gW != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
ar:
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gX = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gX {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = gX + 1
bT:
	lQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+8))
	if lR != 0 {
		goto bU
	}
	gY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gY + 66850
	lS = m.G17
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	lU = m.Env.PyErr_Format(m, lT, gY+67446, b+16)
	a = m.M
bV:
	ee = at
	ef = f
	eg = 972
	eh = g
	ei = d
	ej = i
	ek = h
	el = e
	goto E
as:
	dK = 0
	az = gn
	aA = gp
	aB = dK
	aC = gq
	aD = gr
	aE = gs
	aF = gt
	aG = gu
	aH = dK
	aI = dK
	goto h
bF:
	fu = *(*int32)(unsafe.Add(a, uint32(b)+144))
	k2 = m.G5
	if fu != 0 {
		g = fu
		goto bH
	}
	cB = 0
	gn = k2
	gp = 959
	gq = cB
	gr = cB
	gs = Z
	gt = cB
	gu = cB
	goto as
bI:
	fK = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < fK {
		f = cC
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = fK + 1
	li = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = li
bW:
	lj = m.G5
	fL = *(*int32)(unsafe.Add(a, uint32(lj)))
	if 1073741823 < fL {
		goto at
	}
	lk = m.G5
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(lk))) = fM
	if fM != 0 {
		goto at
	}
	ll = m.G5
	m.Env.X_Py_Dealloc(m, ll)
	a = m.M
at:
	fN = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[467])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = lm
	ln = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[468])))
	aV = Fn8837(m, ln, b+144, 1)
	a = m.M
	if aV != 0 {
		goto bX
	}
	al = f
	am = 969
	an = c
	ao = g
	ap = 0
	goto c
bK:
	fC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fC {
		goto au
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fD
	if fD != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
au:
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fE
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bF
	ld = m.G16
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	bG = Fn8843(m, le, b+140, -2147483647)
	a = m.M
	fF = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < fF {
		goto av
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = fG
	if fG != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
av:
	cE = 961
	lf = m.G5
	if bG == 0 {
		a4 = lf
		cc = cE
		cd = fE
		goto g
	}
	aU = 0
	Fn8888(m, bG, aU, aU, aU)
	a = m.M
	fH = *(*int32)(unsafe.Add(a, uint32(bG)))
	lg = m.G5
	if 1073741823 < fH {
		a4 = lg
		cc = cE
		cd = aU
		goto g
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = fI
	lh = m.G5
	if fI != 0 {
		a4 = lh
		cc = cE
		cd = aU
		goto g
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	fJ = m.G5
	al = fJ
	am = cE
	an = c
	ao = fJ
	ap = aU
	goto c
bX:
	lo = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[467])))
	d = Fn8838(m, aV, lp)
	a = m.M
	if d == 0 {
		aW = 0
		F = aW
		G = aV
		H = f
		I = 969
		J = g
		K = aW
		L = aW
		N = aW
		O = aW
		P = aW
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bH {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bH + 1
	if bH == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bH
	if bH != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	fO = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fO {
		goto aw
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fP
	if fP != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aw:
	fQ = m.G1
	nN = *(*int64)(unsafe.Add(a, uint32(fQ)+uint32(_consts[469])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = nN
	lq = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[470])))
	ac = Fn8837(m, lq, b+144, 2)
	a = m.M
	if ac == 0 {
		al = f
		am = 970
		an = c
		ao = g
		ap = d
		goto c
	}
	fR = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[471])))
	fS = 970
	fT = 0
	ls = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[469])))
	e = Fn8838(m, ac, ls)
	a = m.M
	if e == 0 {
		cF = 0
		F = cF
		G = ac
		H = f
		I = fS
		J = g
		K = d
		L = cF
		N = cF
		O = cF
		P = fT
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bI {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bI + 1
	if bI == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bI
	if bI != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	h = Fn8838(m, ac, lr)
	a = m.M
	if h == 0 {
		dH = 0
		F = dH
		G = ac
		H = f
		I = fS
		J = g
		K = d
		L = dH
		N = dH
		O = e
		P = fT
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bJ {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bJ + 1
	if bJ == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bJ
	if bJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	fU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fU {
		goto ax
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fV
	if fV != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ax:
	fW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fW {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fW + 1
bY:
	lt = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[472])))
	lu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(lu)+72))
	if fY == 0 {
		goto bZ
	}
	lv = m.T0[fY].(func(*base.Module, int32, int32) int32)(m, e, fX)
	a = m.M
	T = lv
b0:
	fZ = 971
	if T != 0 {
		goto b1
	}
	cG = 0
	bf = cG
	bg = f
	bh = fZ
	bi = cG
	bj = g
	bk = d
	bl = h
	bm = e
	bn = cG
	bo = d
	bp = cG
	goto p
bZ:
	lw = m.Env.PyObject_GetAttr(m, e, fX)
	a = m.M
	T = lw
	goto b0
b1:
	lx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ly = m.G32
	if lx != ly {
		goto b2
	}
	cH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f0 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < f0 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = f0 + 1
b3:
	f1 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < f1 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = f1 + 1
b4:
	f2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f2 {
		goto ay
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = f3
	if f3 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bK
	lz = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[473])))
	if f4 == 0 {
		goto bO
	}
	as = f4
	bL = bK
	f6 = 2
	f7 = b + 144
	bM = cH
b5:
	f8 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < f8 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = f8 + 1
b6:
	ad = m.Env.PyObject_Vectorcall(m, bM, f7, f6, as)
	a = m.M
	if bL == 0 {
		goto J
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < f9 {
		goto J
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = ga
	if ga != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
J:
	gb = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gb {
		goto az
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gc
	if gc != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
az:
	gd = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gd {
		goto aA
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ge
	if ge != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aA:
	gf = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gf {
		goto aB
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = gg
	if gg != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
aB:
	gh = 971
	if ad == 0 {
		eL = f
		eM = gh
		eN = c
		eO = g
		eP = d
		eQ = h
		eR = e
		goto z
	}
	gi = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gi {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = gi + 1
b7:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ad
	lB = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[474])))
	aX = m.Env.PyObject_VectorcallMethod(m, lC, b+144, int32(-2147483647), dJ)
	a = m.M
	Fn8814(m, ad)
	a = m.M
	gj = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gj {
		goto aC
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gk
	if gk != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aC:
	if aX != 0 {
		goto b8
	}
	j = 0
	k = f
	l = b
	n = gh
	o = c
	p = g
	q = d
	r = dJ
	s = h
	t = e
	goto a
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = f
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dI
	lA = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[473])))
	if f5 == dI {
		goto bN
	}
	as = f5
	bL = dI
	f6 = -2147483647
	f7 = b + 148
	bM = d
	goto b5
b8:
	aY = m.Env.PyObject_GetIter(m, aX)
	a = m.M
	if aY == 0 {
		ew = aX
		goto C
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < gl {
		goto aD
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = gm
	if gm != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aD:
	v = Fn9068(m, aY)
	a = m.M
	if v != 0 {
		goto bP
	}
	gn = f
	gp = 971
	gq = g
	gr = d
	gs = aY
	gt = h
	gu = e
	goto as
aq:
	m.Env.X_Py_Dealloc(m, gS)
	a = m.M
	bR = gT
	i = gU
	goto n
bR:
	D = m.Env.PyObject_GetIter(m, v)
	a = m.M
	if D == 0 {
		ew = v
		goto C
	}
	gN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gN {
		goto aE
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gO
	if gO != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aE:
	lN = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(lN)+112))
	ae = m.T0[dP].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if ae != 0 {
		goto b9
	}
	jx = 0
	goto W
ao:
	*(*int32)(unsafe.Add(a, uint32(dO))) = gJ + 1
	bO = dO
	bP = gK
	goto ap
ca:
	cJ = *(*int32)(unsafe.Add(a, uint32(v)+16))
	gH = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < gH {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = gH + 1
cb:
	dN = *(*int32)(unsafe.Add(a, uint32(v)+20))
	gI = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741824 <= gI {
		bO = dN
		bP = cJ
		goto ap
	}
	gJ = gI
	dO = dN
	gK = cJ
	goto ao
an:
	if bN < 3 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	lG = m.G1
	lH = m.G34
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	lJ = m.Env.PyErr_Format(m, lI, lG+106534, b+96)
	a = m.M
	ew = v
	goto C
bQ:
	gD = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if gD == 2 {
		goto ca
	}
	bN = gD
	goto an
cc:
	dM = 0
	gE = 971
	if bN < dM {
		ex = v
		ey = gE
		ez = dM
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bN
	gF = m.G1
	if bN == 1 {
		goto cd
	}
	gG = 29262
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gF + gG
	lK = m.G34
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	lM = m.Env.PyErr_Format(m, lL, gF+55352, b+112)
	a = m.M
	ex = v
	ey = gE
	ez = dM
	goto B
cd:
	gG = 107070
	goto ce
b9:
	bQ = m.T0[dP].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if bQ == 0 {
		jx = 1
		goto W
	}
	gP = 0
	lO = m.T0[dP].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	lP = Fn9049(m, lO, 2)
	a = m.M
	if !(gP <= lP) {
		az = f
		aA = 971
		aB = bQ
		aC = g
		aD = d
		aE = ae
		aF = h
		aG = e
		aH = gP
		aI = D
		goto h
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gQ {
		bR = bQ
		i = ae
		goto n
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gR
	if gR != 0 {
		bR = bQ
		i = ae
		goto n
	}
	gS = D
	gT = bQ
	gU = ae
	goto aq
cf:
	gZ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gZ {
		goto aF
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = g0
	if g0 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aF:
	lV = m.G26
	if R == lV {
		goto aG
	}
	lW = m.G14
	if R == lW {
		goto aG
	}
	lX = m.G5
	if R != lX {
		goto cg
	}
aG:
	lY = m.G26
	g3 = base.B2i32(R == lY)
	goto ak
bU:
	R = Fn9142(m, at)
	a = m.M
	if R != 0 {
		goto cf
	}
	goto bV
cg:
	g1 = 0
	g2 = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	if g1 <= g2 {
		g3 = g2
		goto ak
	}
	b3 = f
	b4 = 972
	b5 = R
	b6 = g
	b7 = d
	b8 = h
	b9 = e
	ca = i
	cb = g1
	goto j
bM:
	g9 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < g9 {
		goto aH
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ha
	if ha != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aH:
	hb = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hb {
		goto aI
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hc
	if hc != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aI:
	if g8 == 0 {
		goto ch
	}
	l4 = m.G1
	hd = 975
	dT = 0
	cK = m.Env.PyObject_Repr(m, i)
	a = m.M
	if cK == dT {
		j = dT
		k = f
		l = b
		n = hd
		o = c
		p = g
		q = d
		r = i
		s = h
		t = e
		goto a
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[461])))
	l6 = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	l7 = m.G33
	if l6 == l7 {
		U = cK
		goto ci
	}
	he = Fn9078(m, cK, l5)
	a = m.M
	if he == 0 {
		j = dT
		k = f
		l = b
		n = hd
		o = c
		p = g
		q = d
		r = i
		s = h
		t = e
		goto a
	}
	U = he
ci:
	l8 = m.G1
	dU = 0
	l9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cL = m.Env.PyObject_Repr(m, l9)
	a = m.M
	if cL == dU {
		goto Y
	}
	ma = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[461])))
	mb = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	mc = m.G33
	if mb == mc {
		ag = cL
		goto cj
	}
	hf = Fn9078(m, cL, ma)
	a = m.M
	if hf == 0 {
		goto Y
	}
	ag = hf
cj:
	dV = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[475])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = md
	me = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[476])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = me
	mf = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[477])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = mf
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = U
	hg = *(*int32)(unsafe.Add(a, uint32(U)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ag
	mg = *(*int32)(unsafe.Add(a, uint32(U)+8))
	mh = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	hh = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	hi = 25
	hj = 31
	hk = 2
	hl = 7
	bS = Fn9070(m, b+144, 5, mg+mh+56, hh<<(uint(hi)%32)>>(uint(hj)%32)+int32(uint32(hh)>>(uint(hk)%32))&hl|(hg<<(uint(hi)%32)>>(uint(hj)%32)+int32(uint32(hg)>>(uint(hk)%32))&hl))
	a = m.M
	if bS != 0 {
		goto ck
	}
	az = f
	aA = 975
	aB = dU
	aC = g
	aD = d
	aE = U
	aF = h
	aG = e
	aH = i
	aI = ag
	goto h
ch:
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hv = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hv {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = hv + 1
cl:
	hw = m.Env.PyObject_IsInstance(m, au, h)
	a = m.M
	if hw != -1 {
		goto cm
	}
	ee = au
	ef = f
	eg = 978
	eh = g
	ei = d
	ej = i
	ek = h
	el = e
	goto E
ck:
	hm = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hm {
		goto aJ
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hn
	if hn != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aJ:
	ho = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ho {
		goto aK
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hp
	if hp != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aK:
	hq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = hq
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bS
	mi = m.G16
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	bT = Fn8843(m, mj, b+140, -2147483647)
	a = m.M
	hr = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hr {
		goto aL
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = hs
	if hs != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
aL:
	cM = 974
	if bT == 0 {
		j = hq
		k = f
		l = b
		n = cM
		o = c
		p = g
		q = d
		r = i
		s = h
		t = e
		goto a
	}
	a0 = 0
	Fn8888(m, bT, a0, a0, a0)
	a = m.M
	ht = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ht {
		j = a0
		k = f
		l = b
		n = cM
		o = c
		p = g
		q = d
		r = i
		s = h
		t = e
		goto a
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hu
	if hu != 0 {
		j = a0
		k = f
		l = b
		n = cM
		o = c
		p = g
		q = d
		r = i
		s = h
		t = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	j = a0
	k = f
	l = b
	n = cM
	o = c
	p = g
	q = d
	r = i
	s = h
	t = e
	goto a
cm:
	hx = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hx {
		goto aM
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hy
	if hy != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aM:
	mk = m.G1
	ah = m.Env.PyObject_Repr(m, i)
	a = m.M
	hz = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[461])))
	if hw == 0 {
		goto cn
	}
	hA = 980
	dW = 0
	if ah == dW {
		j = dW
		k = f
		l = b
		n = hA
		o = c
		p = g
		q = d
		r = i
		s = h
		t = e
		goto a
	}
	ml = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	mm = m.G33
	if ml == mm {
		V = ah
		goto co
	}
	hB = Fn9078(m, ah, hz)
	a = m.M
	if hB == 0 {
		j = dW
		k = f
		l = b
		n = hA
		o = c
		p = g
		q = d
		r = i
		s = h
		t = e
		goto a
	}
	V = hB
co:
	mn = m.G1
	dX = 0
	mo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cN = m.Env.PyObject_Repr(m, mo)
	a = m.M
	if cN == dX {
		goto Z
	}
	mp = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[461])))
	mq = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	mr = m.G33
	if mq == mr {
		ai = cN
		goto cp
	}
	hC = Fn9078(m, cN, mp)
	a = m.M
	if hC == 0 {
		goto Z
	}
	ai = hC
cp:
	dY = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[475])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ms
	mt = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[476])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = mt
	mu = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[478])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = mu
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = V
	hD = *(*int32)(unsafe.Add(a, uint32(V)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ai
	mv = *(*int32)(unsafe.Add(a, uint32(V)+8))
	mw = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	hE = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	hF = 25
	hG = 31
	hH = 2
	hI = 7
	bU = Fn9070(m, b+144, 5, mv+mw+61, hE<<(uint(hF)%32)>>(uint(hG)%32)+int32(uint32(hE)>>(uint(hH)%32))&hI|(hD<<(uint(hF)%32)>>(uint(hG)%32)+int32(uint32(hD)>>(uint(hH)%32))&hI))
	a = m.M
	if bU != 0 {
		goto cq
	}
	aJ = f
	aK = 980
	Y = V
	aL = g
	aM = d
	aN = h
	aO = e
	aP = i
	aQ = ai
	aR = dX
	goto d
cn:
	hS = 985
	dZ = 0
	if ah == dZ {
		j = dZ
		k = f
		l = b
		n = hS
		o = c
		p = g
		q = d
		r = i
		s = h
		t = e
		goto a
	}
	mz = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	mA = m.G33
	if mz == mA {
		S = ah
		goto cr
	}
	hT = Fn9078(m, ah, hz)
	a = m.M
	if hT == 0 {
		j = dZ
		k = f
		l = b
		n = hS
		o = c
		p = g
		q = d
		r = i
		s = h
		t = e
		goto a
	}
	S = hT
cr:
	mB = m.G1
	hU = 986
	hV = 0
	mC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cP = m.Env.PyObject_Repr(m, mC)
	a = m.M
	if cP != 0 {
		goto cs
	}
	cn = hV
	co = f
	cp = b
	cq = hU
	cr = S
	cs = c
	ct = g
	cu = d
	cv = h
	cw = e
	cx = i
	goto M
cq:
	hJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hJ {
		goto aN
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hK
	if hK != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aN:
	hL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hL {
		goto aO
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hM
	if hM != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aO:
	hN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = hN
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bU
	mx = m.G16
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	bV = Fn8843(m, my, b+140, -2147483647)
	a = m.M
	hO = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hO {
		goto aP
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = hP
	if hP != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
aP:
	cO = 979
	if bV == 0 {
		j = hN
		k = f
		l = b
		n = cO
		o = c
		p = g
		q = d
		r = i
		s = h
		t = e
		goto a
	}
	a1 = 0
	Fn8888(m, bV, a1, a1, a1)
	a = m.M
	hQ = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hQ {
		j = a1
		k = f
		l = b
		n = cO
		o = c
		p = g
		q = d
		r = i
		s = h
		t = e
		goto a
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = hR
	if hR != 0 {
		j = a1
		k = f
		l = b
		n = cO
		o = c
		p = g
		q = d
		r = i
		s = h
		t = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	j = a1
	k = f
	l = b
	n = cO
	o = c
	p = g
	q = d
	r = i
	s = h
	t = e
	goto a
cs:
	mD = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[461])))
	mE = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	mF = m.G33
	if mE == mF {
		aj = cP
		goto aQ
	}
	hW = Fn9078(m, cP, mD)
	a = m.M
	if hW != 0 {
		aj = hW
		goto aQ
	}
	cn = hV
	co = f
	cp = b
	cq = hU
	cr = S
	cs = c
	ct = g
	cu = d
	cv = h
	cw = e
	cx = i
	goto M
aQ:
	d0 = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[475])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = mG
	mH = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[476])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = mH
	mI = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[479])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = mI
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = S
	hX = *(*int32)(unsafe.Add(a, uint32(S)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aj
	mJ = *(*int32)(unsafe.Add(a, uint32(S)+8))
	mK = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	hY = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	hZ = 25
	h0 = 31
	h1 = 2
	h2 = 7
	bW = Fn9070(m, b+144, 5, mJ+mK+41, hY<<(uint(hZ)%32)>>(uint(h0)%32)+int32(uint32(hY)>>(uint(h1)%32))&h2|(hX<<(uint(hZ)%32)>>(uint(h0)%32)+int32(uint32(hX)>>(uint(h1)%32))&h2))
	a = m.M
	if bW == 0 {
		h3 = 0
		bf = h3
		bg = f
		bh = 985
		bi = S
		bj = g
		bk = d
		bl = h
		bm = e
		bn = i
		bo = aj
		bp = h3
		goto p
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < h4 {
		goto aR
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = h5
	if h5 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aR:
	h6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < h6 {
		goto aS
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = h7
	if h7 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aS:
	h8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = h8
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bW
	mL = m.G16
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	bX = Fn8843(m, mM, b+140, -2147483647)
	a = m.M
	h9 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < h9 {
		goto aT
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = ia
	if ia != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
aT:
	cQ = 984
	if bX == 0 {
		j = h8
		k = f
		l = b
		n = cQ
		o = c
		p = g
		q = d
		r = i
		s = h
		t = e
		goto a
	}
	a2 = 0
	Fn8888(m, bX, a2, a2, a2)
	a = m.M
	ib = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ib {
		j = a2
		k = f
		l = b
		n = cQ
		o = c
		p = g
		q = d
		r = i
		s = h
		t = e
		goto a
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = ic
	if ic != 0 {
		j = a2
		k = f
		l = b
		n = cQ
		o = c
		p = g
		q = d
		r = i
		s = h
		t = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	j = a2
	k = f
	l = b
	n = cQ
	o = c
	p = g
	q = d
	r = i
	s = h
	t = e
	goto a
bz:
	ih = m.Env.PyErr_Occurred(m)
	a = m.M
	if ih == 0 {
		goto ct
	}
	mP = m.G20
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	mR = m.Env.PyErr_GivenExceptionMatches(m, ih, mQ)
	a = m.M
	if mR == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ct:
	ii = Fn8853(m, d1)
	a = m.M
	if ii == 0 {
		goto aa
	}
	av = ii
	goto ag
bA:
	ik = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ik {
		goto aU
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = il
	if il != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aU:
	im = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < im {
		goto aV
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = in
	if in != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aV:
	if ij == 0 {
		goto bn
	}
	mS = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[480])))
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	mT = *(*int32)(unsafe.Add(a, uint32(d2)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(mT)+72))
	if ip == 0 {
		goto cu
	}
	mU = m.T0[ip].(func(*base.Module, int32, int32) int32)(m, d2, io)
	a = m.M
	C = mU
cv:
	if C != 0 {
		goto cw
	}
	j = 0
	k = u
	l = b
	n = 990
	o = c
	p = w
	q = x
	r = y
	s = z
	t = A
	goto a
cu:
	mV = m.Env.PyObject_GetAttr(m, d2, io)
	a = m.M
	C = mV
	goto cv
cw:
	iq = *(*int32)(unsafe.Add(a, uint32(C)+4))
	mW = m.G11
	if iq == mW {
		goto cx
	}
	mX = m.G13
	if iq != mX {
		goto cy
	}
cx:
	ir = *(*int32)(unsafe.Add(a, uint32(C)))
	if ir <= 1073741823 {
		goto cz
	}
	B = C
	cV = 0
	bZ = 0
	goto l
cy:
	iu = 0
	iv = 990
	cR = m.Env.PyObject_GetIter(m, C)
	a = m.M
	if cR != 0 {
		goto bx
	}
	iw = u
	ix = iv
	iy = C
	iz = w
	iA = x
	iB = y
	iC = z
	iD = A
	iE = iu
	goto af
cz:
	is = ir + 1
	*(*int32)(unsafe.Add(a, uint32(C))) = is
	it = 0
	cS = C
	d3 = is
	cT = it
	cU = it
	goto ad
cA:
	em = B
	en = u
	eo = b0
	ep = 991
	eq = w
	er = x
	es = y
	et = z
	eu = A
	ev = iX
	goto U
m:
	iR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iR {
		E = W
		goto k
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = iS
	if iS != 0 {
		E = W
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	E = W
	goto k
br:
	iP = m.T0[bZ].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if iP != 0 {
		b0 = iP
		iT = aw
		goto bt
	}
	iQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if iQ == 0 {
		goto m
	}
	m3 = m.G15
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	m5 = Fn8879(m, iQ, m4)
	a = m.M
	if m5 != 0 {
		goto cB
	}
	F = W
	G = B
	H = u
	I = 990
	J = w
	K = x
	L = y
	N = z
	O = A
	P = 0
	goto b
ab:
	*(*int32)(unsafe.Add(a, uint32(d6))) = iO + 1
	d7 = d6
	goto ac
bs:
	if iL <= aw {
		goto m
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(B+16+aw<<2)))
	iN = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < iN {
		d7 = d5
		goto ac
	}
	d6 = d5
	iO = iN
	goto ab
cB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
cC:
	iX = 0
	ne = m.Env.PyDict_SetItem(m, d8, b0, u)
	a = m.M
	if iX <= ne {
		W = b0
		aw = iT
		goto bq
	}
	goto cA
bu:
	na = m.G5
	if d8 != na {
		goto cC
	}
	nb = m.G1
	nc = m.G16
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	m.Env.PyErr_SetString(m, nd, nb+71033)
	a = m.M
	goto bv
cD:
	ea = 0
	nn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	no = m.Env.PyDict_SetItem(m, d9, nn, u)
	a = m.M
	if ea <= no {
		E = ea
		goto k
	}
	j = ea
	k = u
	l = b
	n = 993
	o = c
	p = w
	q = x
	r = y
	s = z
	t = A
	goto a
bo:
	nj = m.G5
	if d9 != nj {
		goto cD
	}
	nk = m.G1
	nl = m.G16
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	m.Env.PyErr_SetString(m, nm, nk+71033)
	a = m.M
	goto bp
bm:
	nt = m.G5
	if iZ != nt {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < i1 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = i1 + 1
cE:
	nu = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[481])))
	i2 = m.Env.PyObject_HasAttrWithError(m, ax, nv)
	a = m.M
	if i2 != -1 {
		goto cF
	}
	F = E
	G = ax
	H = u
	I = 994
	J = w
	K = x
	L = y
	N = z
	O = A
	P = 0
	goto b
f:
	nD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(nD)+20))
	if ay != 0 {
		goto cG
	}
	jo = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jo + 71752
	nE = m.G17
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	nG = m.Env.PyErr_Format(m, nF, jo+67446, b+64)
	a = m.M
	j = E
	k = u
	l = b
	n = 996
	o = c
	p = w
	q = x
	r = y
	s = z
	t = A
	goto a
cF:
	i3 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < i3 {
		goto aW
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = i4
	if i4 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aW:
	if i2 == 0 {
		goto f
	}
	i5 = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[457])))
	eb = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[482])))
	nx = *(*int32)(unsafe.Add(a, uint32(eb)+12))
	b1 = m.Env.X_PyDict_GetItem_KnownHash(m, nw, eb, nx)
	a = m.M
	if b1 == 0 {
		goto cH
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < i6 {
		X = b1
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = i6 + 1
	X = b1
aX:
	nB = *(*int32)(unsafe.Add(a, uint32(X)+4))
	nC = m.G32
	if nB == nC {
		goto cI
	}
	b2 = X
	jd = b + 148
	a3 = 0
	je = -2147483648
cJ:
	jf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jf
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a3
	jg = Fn8843(m, b2, jd, je)
	a = m.M
	if a3 == jf {
		goto K
	}
	jh = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < jh {
		goto K
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = ji
	if ji != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
K:
	jj = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < jj {
		goto aY
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = jk
	if jk != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
aY:
	if jg != 0 {
		goto cK
	}
	j = E
	k = u
	l = b
	n = 995
	o = c
	p = w
	q = x
	r = y
	s = z
	t = A
	goto a
cH:
	i7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i7 == 0 {
		goto aZ
	}
	ny = m.G20
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	nA = m.Env.PyErr_GivenExceptionMatches(m, i7, nz)
	a = m.M
	if nA != 0 {
		goto cL
	}
	j = E
	k = u
	l = b
	n = 995
	o = c
	p = w
	q = x
	r = y
	s = z
	t = A
	goto a
aZ:
	i8 = Fn8853(m, eb)
	a = m.M
	if i8 != 0 {
		X = i8
		goto aX
	}
	j = E
	k = u
	l = b
	n = 995
	o = c
	p = w
	q = x
	r = y
	s = z
	t = A
	goto a
cL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aZ
cI:
	ec = *(*int32)(unsafe.Add(a, uint32(X)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(X)+12))
	i9 = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < i9 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = i9 + 1
cM:
	ja = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < ja {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = ja + 1
cN:
	jb = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < jb {
		goto a0
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = jc
	if jc != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a0:
	b2 = ec
	jd = b + 144
	a3 = ed
	je = 1
	goto cJ
cK:
	jl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(jl)+12))
	*(*int32)(unsafe.Add(a, uint32(jl)+12)) = jg
	if cW == 0 {
		goto f
	}
	jm = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < jm {
		goto f
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = jn
	if jn != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
	goto f
cG:
	jp = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < jp {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = jp + 1
cO:
	jq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jq
	nH = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[483])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ay
	cX = m.Env.PyObject_VectorcallMethod(m, nI, b+144, int32(-2147483647), jq)
	a = m.M
	jr = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < jr {
		goto a1
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = js
	if js != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
a1:
	if cX == 0 {
		j = E
		k = u
		l = b
		n = 996
		o = c
		p = w
		q = x
		r = y
		s = z
		t = A
		goto a
	}
	jt = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < jt {
		goto a2
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = ju
	if ju != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
a2:
	jv = *(*int32)(unsafe.Add(a, uint32(u)))
	if !(jv <= 1073741823) {
		bt = E
		ds = u
		dt = u
		du = b
		dv = c
		bu = w
		bv = x
		bw = y
		bx = z
		by = A
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = jv + 1
	bt = E
	ds = u
	dt = u
	du = b
	dv = c
	bu = w
	bv = x
	bw = y
	bx = z
	by = A
	goto N
bk:
	jC = 107070
	goto bl
bj:
	eA = eo
	eB = en
	eC = ep
	eD = eq
	eE = er
	eF = es
	eG = et
	eH = eu
	eI = ev
	eJ = 0
	goto A
bi:
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jJ
	jK = 0
	if jJ != 0 {
		a5 = F
		a6 = H
		a7 = I
		a8 = J
		a9 = K
		ba = N
		bb = O
		bc = L
		bd = P
		be = jK
		goto i
	}
	jT = F
	jU = G
	jV = H
	jW = I
	jX = J
	jY = K
	jZ = L
	j0 = N
	j1 = O
	j2 = P
	j3 = jK
	goto P
bc:
	jS = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = jS
	dh = 0
	if jS != 0 {
		a5 = dh
		a6 = c9
		a7 = da
		a8 = db
		a9 = dc
		ba = dd
		bb = de
		bc = dh
		bd = df
		be = dg
		goto i
	}
	jT = dh
	jU = c8
	jV = c9
	jW = da
	jX = db
	jY = dc
	jZ = dh
	j0 = dd
	j1 = de
	j2 = df
	j3 = dg
	goto P
}
