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
	*(*int32)(unsafe.Add(a, uint32(b))) = ag + 70685
	jJ = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto bh
	}
	d8 = ag + 7696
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
	ea = ag + 29040
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ea
	jK = m.G16
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	jM = m.Env.PyErr_Format(m, jL, ag+106044, b)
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
	Fn277(m, en+70681, 822, en+2009)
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
	Fn277(m, iM+70681, v, iM+2009)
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
	Fn277(m, eV+70681, 825, eV+2009)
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
	jf = Fn411(m, l3, l1+l2<<2, b+96, cL, b+64, l2, cI, je+70685, cL)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bL + 70685
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bL + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bL + 106664
	js = m.G16
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	ju = m.Env.PyErr_Format(m, jt, bL+106044, b+32)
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
	d8 = ag + 8377
	goto bi
bj:
	d9 = 1
	goto bk
bl:
	ea = ag + 106664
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
	Fn277(m, iF+70681, cv, iF+2009)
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
func Fn599(m *base.Module, l0 int32) int32 {
	a := m.M
	var g4, d, g5, cn, g6, g7, g8, co, cp, bb, bp, cq, cr, cs, ct, cu int32
	var cv, bq, g9, ha, hb, hc, br, cw, bs, cx, hd, cy, bt, he, cz, hf int32
	var cA, cB, cC, cD, cE, cF, cG, bu, l, aM, cH, cI, bv, hg, hh, ag int32
	var bc, J, hi, hj, cJ, cK, hk, cL, cM, bw, aN, hl, hm, bx, bd, by int32
	var bz, be, bf, bA, bB, bg, bC, hn, ho, cN, cO, bh, hp, bi, cP, cQ int32
	var hq, cR, cS, bD, bj, cT, cU, cV, bE, bF, cW, cX, cY, cZ, c0, bG int32
	var c1, hr, hs, ht, c2, ah, hu, c3, bk, hv, c4, hw, c5, hx, c6, hy int32
	var hz, c7, aO, c8, c9, da, db, hA, hB, dc, hC, hD, bH, hE, dd, hF int32
	var hG, hH, bI, hI, hJ, hK, hL, bJ, hM, hN, de, hO, hP, hQ, hR, hS int32
	var hT, hU, r, hV, bK, hW, hX, ai, df, hY, hZ, h0, dg, dh, bL, h1 int32
	var h2, aj, di, h3, h4, h5, dj, dk, bM, h6, h7, ak, dl, h8, h9, ia int32
	var dm, dn, bl, ib, ic, al, do, id, ie, ig, dp, dq, bN, ih, ii, ij int32
	var s, dr, ds, bm, dt, am, du, ik, il, im, dv, dw, an, dx, in, io int32
	var ip, dy, dz, dA, dB, dC, iq, ir, K, dD, is, dE, ao, dF, it, iu int32
	var iv, dG, dH, dI, dJ, z, iw, ix, iy, iz, iA, iB, iC, iD, ap, dK int32
	var dL, iE, iF, iG, dM, dN, iH, iI, A, iJ, dO, iK, dP, iL, iM, t int32
	var dQ, dR, dS, bO, iN, iO, B, iP, dT, iQ, dU, iR, iS, aq, dV, dW int32
	var dX, iT, iU, C, dY, dZ, iV, d0, iW, d1, iX, iY, L, d2, d3, d4 int32
	var aP, iZ, i0, i1, i2, ar, bP, i3, as, d5, d6, d7, d8, d9, ea, eb int32
	var ec, i4, i5, i6, ed, ee, aQ, i7, i8, i9, ja, N, jb, aR, ef, jc int32
	var jd, je, eg, eh, jf, j, ei, bn, k, ej, ek, n, bQ, el, em, jg int32
	var i, en, eo, jh, ji, ep, eq, bR, bS, jj, jk, D, jl, er, jm, es int32
	var jn, jo, at, et, eu, ev, jp, jq, au, ew, ex, jr, js, u, ey, ez int32
	var bT, bU, jt, ju, E, jv, eA, jw, eB, jx, jy, av, eC, eD, eE, jz int32
	var jA, aw, eF, eG, O, eH, eI, eJ, eK, jB, jC, jD, eL, jE, jF, eM int32
	var eN, eO, eP, eQ, aS, jG, jH, jI, jJ, F, jK, jL, jM, jN, eR, jO int32
	var jP, eS, eT, eU, eV, eW, jQ, jR, P, jS, eX, eY, jT, jU, jV, eZ int32
	var e0, e1, e2, e3, e4, e5, e6, e7, jW, jX, aT, ax, e8, e9, fa, fb int32
	var jY, jZ, j0, fc, fd, j1, j2, ay, fe, j3, j4, j5, ff, fg, aU, j6 int32
	var j7, j8, j9, Q, ka, fh, fi, kb, kc, kd, fj, fk, aV, ke, kf, kg int32
	var kh, R, ki, fl, fm, kj, kk, kl, fn, fo, aW, km, kn, ko, kp, S int32
	var kq, fp, fq, kr, ks, kt, fr, fs, aX, ku, kv, kw, kx, T, ky, ft int32
	var fu, kz, kA, kB, fv, fw, aY, kC, kD, kE, kF, U, kG, bV, fx, kH int32
	var kI, kJ, fy, fz, o, bW, kK, kL, az, fA, kM, kN, kO, fB, fC, kP int32
	var kQ, aA, fD, fE, kR, kS, kT, fF, fG, fH, fI, kU, kV, kW, fJ, fK int32
	var aZ, kX, kY, kZ, k0, V, k1, bX, fL, k2, k3, k4, fM, fN, p, bY int32
	var k5, k6, aB, fO, k7, k8, k9, fP, fQ, la, lb, aC, fR, fS, lc, ld int32
	var le, fT, fU, bZ, fV, lf, lg, lh, fW, fX, q, b0, li, lj, aD, fY int32
	var lk, ll, lm, fZ, f0, ln, lo, aE, f1, f2, lp, lq, lr, f3, f4, f5 int32
	var f6, ls, lt, lu, f7, f8, a0, lv, lw, lx, ly, G, lz, lA, b1, f9 int32
	var ga, gb, lB, lC, lD, gc, gd, aF, ge, gf, lE, lF, lG, gg, gh, b2 int32
	var b3, b4, e, f, g, h, b5, gi, a1, a2, a3, b6, b7, gj, gk, gl int32
	var gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, b8, b9, ca, cb int32
	var cc, v, w, x, gz, gA, gB, gC, gD, gE, gF, W, H, X, Y, y int32
	var Z, aa, gG, gH, gI, gJ, a4, aG, aH, aI, aJ, aK, I, aL, gK, gL int32
	var cd, ce, cf, cg, ch, ci, a5, a6, a7, a8, a9, ba, gM, gN, ab, ac int32
	var ad, ae, af, gO, gP, gQ, gR, gS, gT, gU, gV, gW, lH, lI, lJ, cj int32
	var ck, gX, gY, b, c, lK, gZ, lL, lM, cl, g0, bo, lN, g1, g2, lO int32
	var lP, lQ, lR, lS, lT, g3, cm int32
	_, _, _, _, _, _, _, _, _, _, _, _ = hd, i3, jb, jK, jS, ka, ki, kq, ky, kG, k1, lz
	g4 = m.G0
	d = g4 - 256
	m.G0 = d
	g5 = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[377])))
	if cn == 0 {
		goto aJ
	}
	if cn != l0 {
		goto aK
	}
	cm = 0
r:
	m.G0 = d + 256
	return cm
aJ:
	co = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < co {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = co + 1
aL:
	cp = m.G1
	*(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[377]))) = l0
	bb = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[378]))) = bb
	bp = 0
	if bb != 0 {
		goto aM
	}
	b = bp
	c = 1
a:
	lK = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[377])))
	if gZ == 0 {
		goto aN
	}
	lL = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[378])))
	if b^1|base.B2i32(lM == 0) != 0 {
		bo = gZ
		goto aO
	}
	cl = m.G1
	Fn619(m, cl+27556, c, cl+2155)
	a = m.M
	g0 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[377])))
	if g0 == 0 {
		goto e
	}
	bo = g0
aO:
	lN = m.G1
	*(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[377]))) = 0
	g1 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < g1 {
		goto e
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = g2
	if g2 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
e:
	lS = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[377])))
	if lT != 0 {
		goto aP
	}
	g3 = -1
aQ:
	cm = g3
	goto r
aK:
	g6 = m.G1
	g7 = m.G6
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	m.Env.PyErr_SetString(m, g8, g6+102424)
	a = m.M
	cm = -1
	goto r
aM:
	cq = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cq {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cq + 1
aR:
	cr = m.G1
	cs = m.Env.PyImport_AddModuleRef(m, cr+20925)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[379]))) = cs
	if cs == 0 {
		b = bp
		c = 1
		goto a
	}
	ct = m.G1
	cu = m.Env.PyImport_AddModuleRef(m, ct+68205)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[380]))) = cu
	if cu == 0 {
		b = bp
		c = 1
		goto a
	}
	cv = 0
	bq = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[377])))
	ha = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[379])))
	hb = m.Env.PyObject_SetAttrString(m, g9, bq+87812, ha)
	a = m.M
	if !(cv <= hb) {
		b = cv
		c = 1
		goto a
	}
	hc = m.G7
	br = *(*int32)(unsafe.Add(a, uint32(hc)))
	if br&-65536 == 51314688 {
		goto aS
	}
	cw = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(br) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(br)>>(uint(cw)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	bs = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bs + 27561
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bs + 57452
	cx = d + 48
	hd = m.Env.PyOS_snprintf(m, cx, int32(200), bs+78831, d+cw)
	a = m.M
	cy = 1
	bt = 0
	he = m.Env.PyErr_WarnEx(m, bt, cx, cy)
	a = m.M
	if he < bt {
		b = bt
		c = cy
		goto a
	}
aS:
	cz = 0
	hf = m.G1
	cA = m.Env.PyTuple_New(m, cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[381]))) = cA
	if cA == 0 {
		b = cz
		c = 1
		goto a
	}
	cB = 0
	cC = m.G1
	cD = m.Env.PyBytes_FromStringAndSize(m, cC+106664, cB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[382]))) = cD
	if cD == 0 {
		b = cB
		c = 1
		goto a
	}
	cE = 0
	cF = m.G1
	cG = m.Env.PyUnicode_FromStringAndSize(m, cF+106664, cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[383]))) = cG
	if cG == 0 {
		b = cE
		c = 1
		goto a
	}
	bu = 0
	l = m.Env.PyBytes_FromStringAndSize(m, bu, int32(1842))
	a = m.M
	if l == bu {
		b = bu
		c = 1
		goto a
	}
	aM = l + 16
	cH = 0
	cI = cH
	bv = cH
aT:
	hg = m.G1
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(hg+125024+bv))))
	ag = cI
	bc = hh | 65280
	J = bv + 1
aU:
	if bc&1 == 0 {
		goto aV
	}
	hi = m.G1
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(hi+125024+J))))
	*(*uint8)(unsafe.Add(a, uint32(aM+ag))) = uint8(hj)
	cJ = 1
	be = ag + cJ
	bf = J + cJ
aW:
	if 1842 <= uint32(be) {
		goto aX
	}
	if bc&512 == 0 {
		cI = be
		bv = bf
		goto aT
	}
	ag = be
	bc = int32(uint32(bc) >> 1)
	J = bf
	goto aU
aX:
	if bf != 1512 {
		goto aY
	}
	bA = 0
	bB = bA
	bg = bA
	bC = bA
aZ:
	hn = m.G1
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(hn+124464+bg))))
	cN = ho & 63
	cO = 0
	bh = m.Env.PyUnicode_DecodeUTF8(m, aM+bB, cN, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bh
	if bh == cO {
		bi = bh
		goto s
	}
	if uint32(bC) < 17 {
		bi = bh
		goto s
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	hp = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bi = hp
s:
	if bi != 0 {
		goto a0
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cP {
		goto t
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cQ
	if cQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	b = 0
	c = 1
	goto a
aV:
	cK = J + 2
	hk = m.G1
	cL = hk + 125024 + J
	cM = int32(*(*int8)(unsafe.Add(a, uint32(cL))))
	bw = cM & 255
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(cL+1))))
	if cM <= -1 {
		goto a1
	}
	bx = cK
	bd = aN
	by = bw
u:
	bz = bd + 3
	if bz == 0 {
		goto a2
	}
	base.MemoryCopy(m, aM+ag, aM+(ag-(by+bd))+-3, bz)
a2:
	be = bz + ag
	bf = bx
	goto aW
a1:
	if !(base.I32_extend8_s(aN) < 0) {
		bx = cK
		bd = aN & 31
		by = aN<<2&384 + bw
		goto u
	}
	hl = m.G1
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(hl+125024+J+2))))
	bx = J + 3
	bd = hm
	by = aN<<7&16256 + bw
	goto u
aY:
	lH = m.G1
	lI = m.G6
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	m.Env.PyErr_SetString(m, lJ, lH+77335)
	a = m.M
	cj = 0
	ck = 1
	gX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gX {
		b = cj
		c = ck
		goto a
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gY
	if gY != 0 {
		b = cj
		c = ck
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	b = cj
	c = ck
	goto a
a3:
	bD = cR
	bj = -76
a4:
	cT = m.G1
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(cT+124944+bj+76))))
	cV = m.Env.PyBytes_FromStringAndSize(m, aM+bD, cU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cT+907412+bj+720))) = cV
	if cV != 0 {
		goto a5
	}
	bE = 0
	bF = 1
	cW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cW {
		b = bE
		c = bF
		goto a
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cX
	if cX != 0 {
		b = bE
		c = bF
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	b = bE
	c = bF
	goto a
a0:
	hq = m.G1
	*(*int32)(unsafe.Add(a, uint32(hq+907412+bg+168))) = bi
	cR = bB + cN
	cS = bC + 1
	if cS != 119 {
		bB = cR
		bg = bg + 4
		bC = cS
		goto aZ
	}
	goto a3
a6:
	cZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cZ {
		goto v
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c0
	if c0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	bG = 168
a7:
	c1 = 1
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr+907412+bG)))
	ht = m.Env.PyObject_Hash(m, hs)
	a = m.M
	if ht == -1 {
		goto a8
	}
	c2 = bG + 4
	if c2 != 720 {
		bG = c2
		goto a7
	}
	ah = 0
	hu = m.G1
	c3 = m.Env.PyLong_FromLong(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[384]))) = c3
	if c3 == ah {
		b = ah
		c = c1
		goto a
	}
	bk = 1
	hv = m.G1
	c4 = m.Env.PyLong_FromLong(m, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[385]))) = c4
	if c4 == 0 {
		b = ah
		c = bk
		goto a
	}
	hw = m.G1
	c5 = m.Env.PyLong_FromLong(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[386]))) = c5
	if c5 == 0 {
		b = ah
		c = bk
		goto a
	}
	hx = m.G1
	c6 = m.Env.PyLong_FromLong(m, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[387]))) = c6
	if c6 == 0 {
		b = ah
		c = bk
		goto a
	}
	hy = m.Env.PyErr_Occurred(m)
	a = m.M
	if hy != 0 {
		goto c
	}
	hz = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = hz
	c7 = 1
	aO = m.Env.PyTuple_Pack(m, c7, d)
	a = m.M
	if aO == 0 {
		goto a9
	}
	c8 = m.G1
	c9 = Fn600(m, 0, c8+710272, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[388]))) = c9
	da = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < da {
		dc = c9
		goto ba
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = db
	if db != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bb:
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[388])))
	dc = hB
ba:
	if dc != 0 {
		goto w
	}
a9:
	hC = m.Env.PyErr_Occurred(m)
	a = m.M
	if hC == 0 {
		goto w
	}
	b = 1
	c = c7
	goto a
a5:
	cY = bj + 4
	if cY != 0 {
		bD = bD + cU
		bj = cY
		goto a4
	}
	goto a6
c:
	gW = 1
	b = gW
	c = gW
	goto a
i:
	if ac == 0 {
		goto j
	}
	gO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gO {
		goto j
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gP
	if gP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
j:
	if af == 0 {
		goto k
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gQ {
		goto k
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gR
	if gR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
k:
	if ad == 0 {
		goto l
	}
	gS = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gS {
		goto l
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gT
	if gT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
l:
	if ae == 0 {
		b = r
		c = ab
		goto a
	}
	gU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gU {
		b = r
		c = ab
		goto a
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gV
	if gV != 0 {
		b = r
		c = ab
		goto a
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	b = r
	c = ab
	goto a
m:
	gM = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gM {
		ab = a5
		ac = a6
		ad = a7
		ae = a9
		af = ba
		goto i
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gN
	if gN != 0 {
		ab = a5
		ac = a6
		ad = a7
		ae = a9
		af = ba
		goto i
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	ab = a5
	ac = a6
	ad = a7
	ae = a9
	af = ba
	goto i
x:
	if cg == 0 {
		ab = cd
		ac = ce
		ad = cf
		ae = ch
		af = ci
		goto i
	}
	a5 = cd
	a6 = ce
	a7 = cf
	a8 = cg
	a9 = ch
	ba = ci
	goto m
f:
	gK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gK {
		goto y
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gL
	if gL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
y:
	cd = aG
	ce = aH
	cf = aI
	cg = aJ
	ch = aK
	ci = aL
	goto x
g:
	gG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gG {
		goto z
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gH
	if gH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
z:
	if y == 0 {
		goto n
	}
	gI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gI {
		goto n
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gJ
	if gJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	a4 = 0
	if Z == a4 {
		cd = W
		ce = a4
		cf = X
		cg = Y
		ch = a4
		ci = aa
		goto x
	}
	aG = W
	aH = a4
	aI = X
	aJ = Y
	aK = a4
	I = Z
	aL = aa
	goto f
A:
	gF = 0
	W = gA
	H = gB
	X = gC
	Y = gD
	y = gF
	Z = gF
	aa = gE
	goto g
d:
	gz = 0
	gA = v
	gB = w
	gC = x
	gD = gz
	gE = gz
	goto A
o:
	cc = 0
	W = b8
	H = b9
	X = ca
	Y = cc
	y = cb
	Z = cc
	aa = cc
	goto g
B:
	v = gx
	w = gy
	x = 0
	goto d
C:
	b = 1
	c = 64
	goto a
D:
	gw = 0
	a5 = 64
	a6 = gu
	a7 = gw
	a8 = t
	a9 = gw
	ba = gv
	goto m
E:
	gu = gt
	gv = 0
	goto D
F:
	W = gq
	H = gr
	X = i
	Y = n
	y = 0
	Z = k
	aa = gs
	goto g
G:
	gp = 0
	aG = gj
	aH = gp
	aI = gk
	aJ = gl
	aK = gm
	I = gn
	aL = gp
	goto f
p:
	gj = b6
	gk = i
	gl = n
	gm = b7
	gn = k
	goto G
h:
	aG = a1
	aH = 0
	aI = i
	aJ = n
	aK = a2
	I = k
	aL = a3
	goto f
H:
	b6 = gi
	b7 = 0
	goto p
b:
	b5 = 0
	aG = e
	aH = b5
	aI = f
	aJ = b5
	aK = g
	I = h
	aL = b5
	goto f
q:
	e = b2
	f = 0
	g = b3
	h = b4
	goto b
a8:
	b = 0
	c = c1
	goto a
w:
	hD = m.Env.PyErr_Occurred(m)
	a = m.M
	if hD != 0 {
		goto c
	}
	bH = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[388])))
	dd = Fn600(m, hE, bH+710360, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[389]))) = dd
	if dd != 0 {
		goto bc
	}
	hF = m.Env.PyErr_Occurred(m)
	a = m.M
	if hF != 0 {
		goto c
	}
bc:
	hG = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[390])))
	if hH == 0 {
		goto bd
	}
	bI = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[377])))
	hJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[391])))
	hK = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[392])))
	hL = m.Env.PyObject_SetAttr(m, hI, hJ, hK)
	a = m.M
	if hL < 0 {
		goto c
	}
bd:
	bJ = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bJ == 0 {
		goto c
	}
	hM = m.G1
	hN = m.Env.PyDict_GetItemString(m, bJ, hM+27561)
	a = m.M
	if hN != 0 {
		goto be
	}
	de = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[377])))
	hP = m.Env.PyDict_SetItemString(m, bJ, de+27561, hO)
	a = m.M
	if hP < 0 {
		goto c
	}
be:
	hQ = Fn601(m)
	a = m.M
	if hQ < 0 {
		goto c
	}
	hR = Fn602(m)
	a = m.M
	if hR < 0 {
		goto c
	}
	hS = Fn603(m)
	a = m.M
	if hS < 0 {
		goto c
	}
	hT = Fn604(m)
	a = m.M
	if hT < 0 {
		goto c
	}
	hU = Fn605(m)
	a = m.M
	if hU < 0 {
		goto c
	}
	r = 1
	hV = Fn606(m)
	a = m.M
	if !(0 <= hV) {
		b = r
		c = 1
		goto a
	}
	bK = 0
	hW = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[393])))
	ai = Fn607(m, hX, bK, bK)
	a = m.M
	if ai == 0 {
		b = r
		c = 42
		goto a
	}
	df = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[378])))
	hZ = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[393])))
	h0 = m.Env.PyDict_SetItem(m, hY, hZ, ai)
	a = m.M
	if !(0 <= h0) {
		v = 42
		w = ai
		x = bK
		goto d
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dg {
		goto I
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dh
	if dh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
I:
	bL = 0
	h1 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[394])))
	aj = Fn607(m, h2, bL, bL)
	a = m.M
	if aj == 0 {
		b = r
		c = 43
		goto a
	}
	di = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[378])))
	h4 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[394])))
	h5 = m.Env.PyDict_SetItem(m, h3, h4, aj)
	a = m.M
	if !(0 <= h5) {
		v = 43
		w = aj
		x = bL
		goto d
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dj {
		goto J
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dk
	if dk != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
J:
	bM = 0
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[395])))
	ak = Fn607(m, h7, bM, bM)
	a = m.M
	if ak == 0 {
		b = r
		c = 44
		goto a
	}
	dl = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[378])))
	h9 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[395])))
	ia = m.Env.PyDict_SetItem(m, h8, h9, ak)
	a = m.M
	if !(0 <= ia) {
		v = 44
		w = ak
		x = bM
		goto d
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dm {
		goto K
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dn
	if dn != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
K:
	bl = 0
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[396])))
	al = Fn607(m, ic, bl, bl)
	a = m.M
	if al == 0 {
		b = r
		c = 45
		goto a
	}
	do = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[378])))
	ie = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[396])))
	ig = m.Env.PyDict_SetItem(m, id, ie, al)
	a = m.M
	if !(0 <= ig) {
		v = 45
		w = al
		x = bl
		goto d
	}
	dp = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dp {
		goto L
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dq
	if dq != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
L:
	bN = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[399])))
	s = Fn607(m, ij, d+48, 2)
	a = m.M
	if s == 0 {
		b = r
		c = 46
		goto a
	}
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[398])))
	bm = 46
	dt = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[397])))
	am = Fn608(m, s, dt)
	a = m.M
	if am == 0 {
		v = bm
		w = s
		x = bl
		goto d
	}
	du = 0
	ik = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[378])))
	im = m.Env.PyDict_SetItem(m, il, dt, am)
	a = m.M
	if im < du {
		b8 = bm
		b9 = s
		ca = du
		cb = am
		goto o
	}
	dv = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dv {
		goto M
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dw
	if dw != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
M:
	an = Fn608(m, s, ds)
	a = m.M
	if an == 0 {
		gx = bm
		gy = s
		goto B
	}
	dx = 0
	in = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[378])))
	ip = m.Env.PyDict_SetItem(m, io, ds, an)
	a = m.M
	if ip < dx {
		b8 = bm
		b9 = s
		ca = dx
		cb = an
		goto o
	}
	dy = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dy {
		goto N
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dz
	if dz != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
N:
	dA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dA {
		goto O
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dB
	if dB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
O:
	dC = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[401])))
	K = Fn607(m, ir, d+48, 1)
	a = m.M
	if K == 0 {
		b = 1
		c = 47
		goto a
	}
	dD = 47
	is = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[400])))
	ao = Fn608(m, K, dE)
	a = m.M
	if ao == 0 {
		gx = dD
		gy = K
		goto B
	}
	dF = 0
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[378])))
	iv = m.Env.PyDict_SetItem(m, iu, dE, ao)
	a = m.M
	if iv < dF {
		b8 = dD
		b9 = K
		ca = dF
		cb = ao
		goto o
	}
	dG = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dG {
		goto P
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dH
	if dH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
P:
	dI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dI {
		goto Q
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dJ
	if dJ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Q:
	z = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ix
	iy = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = iy
	iz = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[408])))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = iC
	iD = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = iD
	ap = Fn609(m, d+48, 8)
	a = m.M
	if ap == 0 {
		b = 1
		c = 49
		goto a
	}
	dK = 0
	dL = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[378])))
	iF = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[410])))
	iG = m.Env.PyDict_SetItem(m, iE, iF, ap)
	a = m.M
	if !(dK <= iG) {
		v = 49
		w = ap
		x = dK
		goto d
	}
	dM = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dM {
		goto R
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dN
	if dN != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
R:
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[396])))
	A = Fn610(m, iI)
	a = m.M
	if A == 0 {
		goto C
	}
	iJ = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[411])))
	iK = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(iK)+72))
	if dP == 0 {
		goto bf
	}
	iL = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, A, dO)
	a = m.M
	t = iL
bg:
	if t != 0 {
		goto bh
	}
	dQ = 0
	e = 64
	f = dQ
	g = dQ
	h = A
	goto b
bf:
	iM = m.Env.PyObject_GetAttr(m, A, dO)
	a = m.M
	t = iM
	goto bg
bh:
	dR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dR {
		goto S
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dS
	if dS != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
S:
	bO = 0
	iN = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[393])))
	B = Fn610(m, iO)
	a = m.M
	if B == bO {
		gt = bO
		goto E
	}
	iP = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[412])))
	iQ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(iQ)+72))
	if dU == 0 {
		goto bi
	}
	iR = m.T0[dU].(func(*base.Module, int32, int32) int32)(m, B, dT)
	a = m.M
	aq = iR
bj:
	if aq == 0 {
		gu = bO
		gv = B
		goto D
	}
	dV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dV {
		goto T
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dW
	if dW != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
T:
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dX
	iT = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = iU
	C = Fn611(m, aq, d+52, -2147483647)
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dY {
		goto U
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dZ
	if dZ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
U:
	if C == 0 {
		gt = dX
		goto E
	}
	iV = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[414])))
	iW = *(*int32)(unsafe.Add(a, uint32(C)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(iW)+72))
	if d1 == 0 {
		goto bk
	}
	iX = m.T0[d1].(func(*base.Module, int32, int32) int32)(m, C, d0)
	a = m.M
	L = iX
bl:
	if L != 0 {
		goto bm
	}
	d2 = 0
	gj = 64
	gk = d2
	gl = t
	gm = d2
	gn = C
	goto G
bi:
	iS = m.Env.PyObject_GetAttr(m, B, dT)
	a = m.M
	aq = iS
	goto bj
bk:
	iY = m.Env.PyObject_GetAttr(m, C, d0)
	a = m.M
	L = iY
	goto bl
bm:
	d3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d3 {
		goto V
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d4
	if d4 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
V:
	aP = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[415])))
	i0 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[416])))
	i1 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[378])))
	i2 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[417])))
	ar = Fn612(m, aP+710112, iZ, i0, i1, i2)
	a = m.M
	if ar == 0 {
		bP = 0
		a5 = 65
		a6 = bP
		a7 = L
		a8 = t
		a9 = bP
		ba = bP
		goto m
	}
	i3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = L
	as = Fn611(m, t, d+52, -2147483646)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d5 {
		goto W
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d6
	if d6 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
W:
	d7 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < d7 {
		goto X
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = d8
	if d8 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
X:
	d9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d9 {
		goto Y
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ea
	if ea != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Y:
	if as == 0 {
		goto C
	}
	eb = 0
	ec = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[378])))
	i5 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[418])))
	i6 = m.Env.PyDict_SetItem(m, i4, i5, as)
	a = m.M
	if !(eb <= i6) {
		v = 64
		w = as
		x = eb
		goto d
	}
	ed = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ed {
		goto Z
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ee
	if ee != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
Z:
	aQ = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[402])))
	i8 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[416])))
	i9 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[378])))
	ja = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[419])))
	N = Fn612(m, aQ+710128, i7, i8, i9, ja)
	a = m.M
	if N == 0 {
		b = 1
		c = 67
		goto a
	}
	jb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	aR = 0
	ef = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[378])))
	jd = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[402])))
	je = m.Env.PyDict_SetItem(m, jc, jd, N)
	a = m.M
	if !(aR <= je) {
		v = 67
		w = N
		x = aR
		goto d
	}
	eg = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eg {
		goto aa
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eh
	if eh != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aa:
	jf = m.G9
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = jf
	j = m.Env.PyTuple_FromArray(m, d+48, int32(1))
	a = m.M
	if j == 0 {
		b = 1
		c = 73
		goto a
	}
	ei = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ei {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ei + 1
bn:
	bn = 73
	k = Fn613(m, j)
	a = m.M
	if k == 0 {
		gA = bn
		gB = j
		gC = aR
		gD = j
		gE = 0
		goto A
	}
	ej = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ej {
		goto ab
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ek
	if ek != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ab:
	n = Fn614(m, k)
	a = m.M
	if n == 0 {
		bQ = 0
		W = bn
		H = j
		X = aR
		Y = bQ
		y = bQ
		Z = k
		aa = bQ
		goto g
	}
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[420])))
	jg = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[416])))
	i = Fn615(m, n, k, em, em, jg)
	a = m.M
	if i == 0 {
		en = 0
		W = bn
		H = j
		X = aR
		Y = n
		y = en
		Z = k
		aa = en
		goto g
	}
	if k == j {
		goto bo
	}
	eo = 0
	jh = m.G1
	ji = m.Env.PyDict_SetItemString(m, i, jh+88144, j)
	a = m.M
	if ji < eo {
		gq = bn
		gr = j
		gs = eo
		goto F
	}
bo:
	ep = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ep {
		goto ac
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eq
	if eq != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ac:
	bR = 0
	bS = 75
	jj = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[397])))
	D = Fn610(m, jk)
	a = m.M
	if D == bR {
		b6 = bS
		b7 = bR
		goto p
	}
	jl = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[409])))
	jm = *(*int32)(unsafe.Add(a, uint32(D)+4))
	es = *(*int32)(unsafe.Add(a, uint32(jm)+72))
	if es == 0 {
		goto bp
	}
	jn = m.T0[es].(func(*base.Module, int32, int32) int32)(m, D, er)
	a = m.M
	at = jn
bq:
	if at != 0 {
		goto br
	}
	aG = bS
	aH = D
	aI = i
	aJ = n
	aK = bR
	I = k
	aL = 0
	goto f
bp:
	jo = m.Env.PyObject_GetAttr(m, D, er)
	a = m.M
	at = jo
	goto bq
br:
	et = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < et {
		goto ad
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eu
	if eu != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ad:
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ev
	jp = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[421])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = jq
	au = Fn611(m, at, d+52, -2147483647)
	a = m.M
	ew = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ew {
		goto ae
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ex
	if ex != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ae:
	if au == 0 {
		b6 = bS
		b7 = ev
		goto p
	}
	jr = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[422])))
	u = m.Env.PyNumber_Add(m, js, au)
	a = m.M
	if u == 0 {
		gq = 75
		gr = au
		gs = 0
		goto F
	}
	ey = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ey {
		goto af
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ez
	if ez != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
af:
	bT = 0
	bU = 75
	jt = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[398])))
	E = Fn610(m, ju)
	a = m.M
	if E == bT {
		a1 = bU
		a2 = bT
		a3 = u
		goto h
	}
	jv = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[409])))
	jw = *(*int32)(unsafe.Add(a, uint32(E)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(jw)+72))
	if eB == 0 {
		goto bs
	}
	jx = m.T0[eB].(func(*base.Module, int32, int32) int32)(m, E, eA)
	a = m.M
	av = jx
bt:
	if av != 0 {
		goto bu
	}
	aG = bU
	aH = E
	aI = i
	aJ = n
	aK = bT
	I = k
	aL = u
	goto f
bs:
	jy = m.Env.PyObject_GetAttr(m, E, eA)
	a = m.M
	av = jy
	goto bt
bu:
	eC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eC {
		goto ag
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eD
	if eD != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ag:
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = eE
	jz = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[421])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = jA
	aw = Fn611(m, av, d+52, -2147483647)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eF {
		goto ah
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eG
	if eG != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ah:
	if aw == 0 {
		a1 = bU
		a2 = eE
		a3 = u
		goto h
	}
	O = Fn616(m, u, aw)
	a = m.M
	if O == 0 {
		W = 75
		H = aw
		X = i
		Y = n
		y = 0
		Z = k
		aa = u
		goto g
	}
	eH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eH {
		goto ai
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eI
	if eI != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ai:
	eJ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eJ {
		goto aj
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eK
	if eK != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aj:
	jB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jC = m.G9
	jD = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[423])))
	if jB != jC {
		goto bv
	}
	jE = m.Env.PyDict_SetItem(m, i, eL, O)
	a = m.M
	eM = jE
bw:
	eN = 0
	if eN <= eM {
		goto bx
	}
	a1 = 75
	a2 = O
	a3 = eN
	goto h
bv:
	jF = m.Env.PyObject_SetItem(m, i, eL, O)
	a = m.M
	eM = jF
	goto bw
bx:
	eO = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eO {
		goto ak
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eP
	if eP != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ak:
	eQ = 77
	aS = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[424])))
	jH = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[416])))
	jI = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[378])))
	jJ = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[425])))
	F = Fn612(m, aS+710144, jG, jH, jI, jJ)
	a = m.M
	if F == 0 {
		gi = eQ
		goto H
	}
	jK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	jL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jM = m.G9
	jN = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[426])))
	if jL != jM {
		goto by
	}
	jO = m.Env.PyDict_SetItem(m, i, eR, F)
	a = m.M
	eS = jO
bz:
	eT = 0
	if eS < eT {
		a1 = eQ
		a2 = F
		a3 = eT
		goto h
	}
	eU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eU {
		goto al
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eV
	if eV != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
al:
	eW = 73
	jQ = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[420])))
	P = Fn617(m, n, jR, k, i)
	a = m.M
	if P == 0 {
		gi = eW
		goto H
	}
	jS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	eX = 0
	eY = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[378])))
	jU = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[420])))
	jV = m.Env.PyDict_SetItem(m, jT, jU, P)
	a = m.M
	if jV < eX {
		a1 = eW
		a2 = P
		a3 = eX
		goto h
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eZ {
		goto am
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = e0
	if e0 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
am:
	e1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e1 {
		goto an
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e2
	if e2 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
an:
	e3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < e3 {
		goto ao
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = e4
	if e4 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ao:
	e5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e5 {
		goto ap
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e6
	if e6 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ap:
	e7 = 84
	jW = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[420])))
	aT = Fn610(m, jX)
	a = m.M
	if aT != 0 {
		goto bA
	}
	b = 1
	c = e7
	goto a
by:
	jP = m.Env.PyObject_SetItem(m, i, eR, F)
	a = m.M
	eS = jP
	goto bz
bA:
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 0
	ax = Fn611(m, aT, d+52, -2147483648)
	a = m.M
	e8 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < e8 {
		goto aq
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = e9
	if e9 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aq:
	if ax == 0 {
		b = 1
		c = e7
		goto a
	}
	fa = 0
	fb = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[378])))
	jZ = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[427])))
	j0 = m.Env.PyDict_SetItem(m, jY, jZ, ax)
	a = m.M
	if !(fa <= j0) {
		e = 84
		f = 0
		g = fa
		h = ax
		goto b
	}
	fc = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fc {
		goto ar
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fd
	if fd != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ar:
	j1 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[427])))
	ay = Fn610(m, j2)
	a = m.M
	if ay == 0 {
		b = 1
		c = 87
		goto a
	}
	fe = 0
	j3 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[428])))
	j5 = Fn618(m, ay, j4)
	a = m.M
	if !(fe <= j5) {
		e = 87
		f = 0
		g = fe
		h = ay
		goto b
	}
	ff = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ff {
		goto as
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fg
	if fg != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
as:
	aU = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[403])))
	j7 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[416])))
	j8 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[378])))
	j9 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[429])))
	Q = Fn612(m, aU+710160, j6, j7, j8, j9)
	a = m.M
	if Q == 0 {
		b = 1
		c = 89
		goto a
	}
	ka = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	fh = 0
	fi = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[378])))
	kc = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[403])))
	kd = m.Env.PyDict_SetItem(m, kb, kc, Q)
	a = m.M
	if !(fh <= kd) {
		e = 89
		f = 0
		g = fh
		h = Q
		goto b
	}
	fj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fj {
		goto at
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fk
	if fk != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
at:
	aV = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[406])))
	kf = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[416])))
	kg = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[378])))
	kh = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[430])))
	R = Fn612(m, aV+710176, ke, kf, kg, kh)
	a = m.M
	if R == 0 {
		b = 1
		c = 92
		goto a
	}
	ki = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	fl = 0
	fm = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[378])))
	kk = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[406])))
	kl = m.Env.PyDict_SetItem(m, kj, kk, R)
	a = m.M
	if !(fl <= kl) {
		e = 92
		f = 0
		g = fl
		h = R
		goto b
	}
	fn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fn {
		goto au
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fo
	if fo != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
au:
	aW = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[404])))
	kn = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[416])))
	ko = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[378])))
	kp = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[431])))
	S = Fn612(m, aW+710192, km, kn, ko, kp)
	a = m.M
	if S == 0 {
		b = 1
		c = 100
		goto a
	}
	kq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	fp = 0
	fq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[378])))
	ks = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[404])))
	kt = m.Env.PyDict_SetItem(m, kr, ks, S)
	a = m.M
	if !(fp <= kt) {
		e = 100
		f = 0
		g = fp
		h = S
		goto b
	}
	fr = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fr {
		goto av
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fs
	if fs != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
av:
	aX = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[405])))
	kv = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[416])))
	kw = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[378])))
	kx = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[432])))
	T = Fn612(m, aX+710208, ku, kv, kw, kx)
	a = m.M
	if T == 0 {
		b = 1
		c = 138
		goto a
	}
	ky = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	ft = 0
	fu = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[378])))
	kA = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[405])))
	kB = m.Env.PyDict_SetItem(m, kz, kA, T)
	a = m.M
	if !(ft <= kB) {
		e = 138
		f = 0
		g = ft
		h = T
		goto b
	}
	fv = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fv {
		goto aw
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fw
	if fw != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aw:
	aY = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[407])))
	kD = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[416])))
	kE = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[378])))
	kF = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[433])))
	U = Fn612(m, aY+710224, kC, kD, kE, kF)
	a = m.M
	if U == 0 {
		b = 1
		c = 141
		goto a
	}
	kG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	bV = 0
	fx = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[378])))
	kI = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[407])))
	kJ = m.Env.PyDict_SetItem(m, kH, kI, U)
	a = m.M
	if !(bV <= kJ) {
		e = 141
		f = 0
		g = bV
		h = U
		goto b
	}
	fy = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fy {
		goto ax
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fz
	if fz != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ax:
	o = m.Env.PyDict_New(m)
	a = m.M
	if o == 0 {
		b = 1
		c = 148
		goto a
	}
	bW = 148
	kK = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[402])))
	az = Fn610(m, kL)
	a = m.M
	if az == 0 {
		b2 = bW
		b3 = bV
		b4 = o
		goto q
	}
	fA = 0
	kM = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[434])))
	kO = m.Env.PyDict_SetItem(m, o, kN, az)
	a = m.M
	if kO < fA {
		e = bW
		f = az
		g = fA
		h = o
		goto b
	}
	fB = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fB {
		goto ay
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fC
	if fC != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ay:
	kP = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[404])))
	aA = Fn610(m, kQ)
	a = m.M
	if aA == 0 {
		fD = 0
		e = 149
		f = fD
		g = fD
		h = o
		goto b
	}
	fE = 0
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[435])))
	kT = m.Env.PyDict_SetItem(m, o, kS, aA)
	a = m.M
	if kT < fE {
		e = bW
		f = aA
		g = fE
		h = o
		goto b
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fF {
		goto az
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fG
	if fG != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
az:
	fH = 0
	fI = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[378])))
	kV = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[436])))
	kW = m.Env.PyDict_SetItem(m, kU, kV, o)
	a = m.M
	if !(fH <= kW) {
		e = 147
		f = 0
		g = fH
		h = o
		goto b
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fJ {
		goto aA
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fK
	if fK != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aA:
	aZ = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[408])))
	kY = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[416])))
	kZ = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[378])))
	k0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[437])))
	V = Fn612(m, aZ+710240, kX, kY, kZ, k0)
	a = m.M
	if V == 0 {
		b = 1
		c = 152
		goto a
	}
	k1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	bX = 0
	fL = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[378])))
	k3 = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[408])))
	k4 = m.Env.PyDict_SetItem(m, k2, k3, V)
	a = m.M
	if !(bX <= k4) {
		e = 152
		f = 0
		g = bX
		h = V
		goto b
	}
	fM = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fM {
		goto aB
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fN
	if fN != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aB:
	p = m.Env.PyDict_New(m)
	a = m.M
	if p == 0 {
		b = 1
		c = 195
		goto a
	}
	bY = 195
	k5 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[403])))
	aB = Fn610(m, k6)
	a = m.M
	if aB == 0 {
		b2 = bY
		b3 = bX
		b4 = p
		goto q
	}
	fO = 0
	k7 = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[434])))
	k9 = m.Env.PyDict_SetItem(m, p, k8, aB)
	a = m.M
	if k9 < fO {
		e = bY
		f = aB
		g = fO
		h = p
		goto b
	}
	fP = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fP {
		goto aC
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fQ
	if fQ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aC:
	la = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[405])))
	aC = Fn610(m, lb)
	a = m.M
	if aC == 0 {
		fR = 0
		e = 196
		f = fR
		g = fR
		h = p
		goto b
	}
	fS = 0
	lc = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[435])))
	le = m.Env.PyDict_SetItem(m, p, ld, aC)
	a = m.M
	if le < fS {
		e = bY
		f = aC
		g = fS
		h = p
		goto b
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fT {
		goto aD
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fU
	if fU != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aD:
	bZ = 0
	fV = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[378])))
	lg = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[438])))
	lh = m.Env.PyDict_SetItem(m, lf, lg, p)
	a = m.M
	if !(bZ <= lh) {
		e = 194
		f = 0
		g = bZ
		h = p
		goto b
	}
	fW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fW {
		goto aE
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fX
	if fX != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aE:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		b = 1
		c = 200
		goto a
	}
	b0 = 200
	li = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[406])))
	aD = Fn610(m, lj)
	a = m.M
	if aD == 0 {
		b2 = b0
		b3 = bZ
		b4 = q
		goto q
	}
	fY = 0
	lk = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[434])))
	lm = m.Env.PyDict_SetItem(m, q, ll, aD)
	a = m.M
	if lm < fY {
		e = b0
		f = aD
		g = fY
		h = q
		goto b
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fZ {
		goto aF
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = f0
	if f0 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aF:
	ln = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[407])))
	aE = Fn610(m, lo)
	a = m.M
	if aE == 0 {
		f1 = 0
		e = 201
		f = f1
		g = f1
		h = q
		goto b
	}
	f2 = 0
	lp = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[435])))
	lr = m.Env.PyDict_SetItem(m, q, lq, aE)
	a = m.M
	if lr < f2 {
		e = b0
		f = aE
		g = f2
		h = q
		goto b
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < f3 {
		goto aG
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = f4
	if f4 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aG:
	f5 = 0
	f6 = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[378])))
	lt = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[439])))
	lu = m.Env.PyDict_SetItem(m, ls, lt, q)
	a = m.M
	if !(f5 <= lu) {
		e = 199
		f = 0
		g = f5
		h = q
		goto b
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < f7 {
		goto aH
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = f8
	if f8 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aH:
	a0 = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[409])))
	lw = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[416])))
	lx = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[378])))
	ly = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[440])))
	G = Fn612(m, a0+710256, lv, lw, lx, ly)
	a = m.M
	if G == 0 {
		b = 1
		c = 204
		goto a
	}
	lz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	lA = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[441])))
	*(*int32)(unsafe.Add(a, uint32(G)+64)) = b1
	f9 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < f9 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = f9 + 1
bB:
	ga = 0
	gb = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[378])))
	lC = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[409])))
	lD = m.Env.PyDict_SetItem(m, lB, lC, G)
	a = m.M
	if !(ga <= lD) {
		e = 204
		f = 0
		g = ga
		h = G
		goto b
	}
	gc = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gc {
		goto aI
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gd
	if gd != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aI:
	aF = m.Env.PyDict_New(m)
	a = m.M
	if aF == 0 {
		goto c
	}
	ge = 0
	gf = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[378])))
	lF = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[442])))
	lG = m.Env.PyDict_SetItem(m, lE, lF, aF)
	a = m.M
	if !(ge <= lG) {
		e = 1
		f = 0
		g = ge
		h = aF
		goto b
	}
	gg = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gg {
		goto e
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gh
	if gh != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	goto e
aN:
	lO = m.Env.PyErr_Occurred(m)
	a = m.M
	if lO != 0 {
		goto e
	}
	lP = m.G1
	lQ = m.G3
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	m.Env.PyErr_SetString(m, lR, lP+27556)
	a = m.M
	goto e
aP:
	g3 = 0
	goto aQ
}
func Fn2398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var es, b, bq, et, ao, br, aU, bs, aV, eu, ev, aW, ew, ex, ey, ez int32
	var ap, eA, eB, eC, aX, eD, eE, eF, aq, eG, eH, eI, bt, bu, eJ, eK int32
	var eL, eM, eN, ar, bv, bw, as, bx, by, bz, bA, p, eO, aY, eP, Y int32
	var bB, bC, eQ, eR, eS, bD, q, eT, bE, eU, bF, eV, eW, d, bG, aZ int32
	var bH, bI, bJ, eX, a0, eY, Z, bK, bL, eZ, e0, e1, bM, r, e2, bN int32
	var e3, bO, e4, e5, e, at, bP, bQ, bR, e6, a1, e7, aa, bS, bT, e8 int32
	var e9, fa, bU, s, fb, bV, fc, bW, fd, fe, n, bX, bY, ff, bZ, fg int32
	var b0, fh, fi, O, fj, fk, a2, a3, b1, b2, b3, b4, ab, b5, P, b6 int32
	var fl, fm, b7, E, b8, b9, ca, cb, cc, cd, ac, a4, ce, fn, a5, fo int32
	var ad, cf, cg, fp, fq, fr, ch, t, fs, ci, ft, cj, fu, fv, o, ck int32
	var cl, fw, cm, fx, cn, fy, fz, a6, co, fA, fB, fC, fD, a7, cp, a8 int32
	var cq, cr, Q, cs, fE, fF, a9, ba, ct, cu, cv, cw, ae, cx, R, cy int32
	var cz, bb, cA, cB, cC, cD, cE, cF, cG, S, cH, fG, fH, fI, bc, bd int32
	var cI, cJ, cK, cL, cM, T, cN, af, cO, c, cP, cQ, cR, cS, cT, cU int32
	var fJ, cV, fK, cW, fL, fM, j, fN, fO, fP, fQ, cX, cY, cZ, c0, c1 int32
	var c2, fR, be, fS, ag, c3, c4, fT, fU, fV, c5, u, fW, c6, fX, c7 int32
	var fY, fZ, f, c8, c9, da, db, f0, bf, f1, ah, dc, dd, f2, f3, f4 int32
	var de, v, f5, df, f6, dg, f7, f8, g, U, dh, di, f9, dj, ga, dk int32
	var gb, gc, bg, dl, gd, ge, gf, gg, bh, dm, bi, dn, do, V, gh, gi int32
	var gj, bj, bk, dp, dq, dr, ds, W, dt, ai, du, dv, k, dw, dx, dy int32
	var dz, dA, dB, gk, gl, dC, au, dD, gm, gn, gp, gq, av, dE, dF, dG int32
	var dH, gr, dI, gs, dJ, gt, gu, h, gv, gw, dK, aw, dL, gx, gy, gz int32
	var gA, ax, dM, dN, dO, dP, dQ, gB, F, dR, gC, gD, dS, dT, dU, dV int32
	var dW, bl, bm, bn, G, H, C, I, dX, dY, ay, az, aj, aA, aB, aC int32
	var dZ, d0, X, J, K, d1, d2, w, d3, bo, d4, d5, d6, d7, d8, d9 int32
	var aD, aE, aF, aG, ea, x, y, z, i, A, l, B, eb, ec, ed, ee int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, ef, eg, L, ak, N, aR int32
	var eh, ei, ej, ek, el, bp, al, am, em, en, D, aS, eo, ep, aT, eq int32
	var er, an int32
	var gE int64
	_, _, _, _ = ez, eC, eI, eN
	es = m.G0
	b = es - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	bq = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = et
	gE = *(*int64)(unsafe.Add(a, uint32(bq)+uint32(_consts[444])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gE
	if l3 == 0 {
		goto z
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao < 0 {
		goto c
	}
	if ao == 0 {
		goto z
	}
	br = l1 + l2<<2
	switch l2 {
	case 0:
		goto ax
	case 1:
		goto ay
	default:
	}
az:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ap + 75360
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ap + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ap + 106664
	eA = m.G16
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_Format(m, eB, ap+106044, b+16)
	a = m.M
f:
	as = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if as == 0 {
		goto m
	}
	bx = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bx {
		goto m
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = by
	if by != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
m:
	bz = m.G1
	Fn2266(m, bz+75258, 225, bz+777)
	a = m.M
	an = 0
g:
	m.G0 = b + 112
	return an
aA:
	bA = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	eO = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[446])))
	aY = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[447])))
	eP = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, eO, aY, eP)
	a = m.M
	if Y == 0 {
		goto aB
	}
	bB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bB {
		q = Y
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bB + 1
	q = Y
A:
	eT = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[448])))
	eU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(eU)+72))
	if bF == 0 {
		goto aC
	}
	eV = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, q, bE)
	a = m.M
	d = eV
aD:
	bG = 242
	if d != 0 {
		goto aE
	}
	aZ = 0
	az = aZ
	aj = q
	aA = aZ
	aB = aZ
	aC = bG
B:
	dZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dZ {
		goto C
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = d0
	if d0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
C:
	X = 0
	if aB == X {
		aH = az
		aI = X
		aJ = aA
		aK = X
		aL = aC
		goto D
	}
	x = az
	y = X
	z = X
	i = X
	A = aA
	l = aB
	B = aC
b:
	eb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eb {
		goto E
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ec
	if ec != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	if i == 0 {
		goto n
	}
	ed = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ed {
		goto n
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ee
	if ee != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	aH = x
	aI = y
	aJ = A
	aK = z
	aL = B
D:
	if aH == 0 {
		L = aI
		ak = aJ
		N = aK
		aR = aL
		goto o
	}
	aM = aH
	aN = aI
	aO = aJ
	aP = aK
	aQ = aL
aF:
	ef = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ef {
		L = aN
		ak = aO
		N = aP
		aR = aQ
		goto o
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eg
	if eg != 0 {
		L = aN
		ak = aO
		N = aP
		aR = aQ
		goto o
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	L = aN
	ak = aO
	N = aP
	aR = aQ
o:
	if L == 0 {
		goto p
	}
	eh = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eh {
		goto p
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ei
	if ei != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
p:
	if N == 0 {
		goto q
	}
	ej = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ej {
		goto q
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ek
	if ek != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
q:
	el = m.G1
	Fn2266(m, el+75258, aR, el+777)
	a = m.M
	bp = 0
	if ak == bp {
		D = bp
		goto h
	}
	al = bp
	am = ak
F:
	em = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < em {
		D = al
		goto h
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = en
	if en != 0 {
		D = al
		goto h
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	D = al
h:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aS == 0 {
		goto r
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eo {
		goto r
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ep
	if ep != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
r:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aT == 0 {
		an = D
		goto g
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eq {
		an = D
		goto g
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = er
	if er != 0 {
		an = D
		goto g
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	an = D
	goto g
c:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ar == 0 {
		goto f
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bv {
		goto f
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bw
	if bw != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	goto f
G:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bt != 0 {
		goto aA
	}
	bu = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bu + 75360
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eK
	eL = m.G16
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, bu+96156, b+48)
	a = m.M
	goto c
ax:
	aX = 0
	eD = m.G1
	eE = Fn2356(m, l3, br, b+96, aX, b+88, l2, ao, eD+75360, aX)
	a = m.M
	if eE < aX {
		goto c
	}
	eF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if eF != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq + 75360
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aq + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq + 106664
	eG = m.G16
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_Format(m, eH, aq+106044, b+64)
	a = m.M
	goto c
z:
	if l2 != 1 {
		goto az
	}
	aW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aW + 75360
	ew = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[445])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ew
	ex = m.G16
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = m.Env.PyErr_Format(m, ey, aW+96156, b)
	a = m.M
	goto c
ay:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bs {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bs + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aU
	aV = 0
	eu = m.G1
	ev = Fn2356(m, l3, br, b+96, aV, b+88, l2, ao, eu+75360, aV)
	a = m.M
	if ev < aV {
		goto c
	}
	goto G
i:
	ea = 0
	x = aD
	y = aE
	z = aF
	i = ea
	A = ea
	l = d
	B = aG
	goto b
H:
	aD = 0
	aE = d7
	aF = d8
	aG = d9
	goto i
I:
	d6 = 0
	d7 = d6
	d8 = d6
	d9 = 243
	goto H
J:
	d5 = 0
	aD = e
	aE = d5
	aF = d5
	aG = 244
	goto i
K:
	d4 = 0
	x = e
	y = d4
	z = d4
	i = E
	A = ac
	l = d
	B = 245
	goto b
s:
	x = e
	y = o
	z = bo
	i = E
	A = 0
	l = d
	B = 245
	goto b
a:
	d3 = m.G1
	Fn2266(m, d3+75258, w, d3+777)
	a = m.M
	al = 0
	am = c
	goto F
e:
	d1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < d1 {
		w = K
		goto a
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = d2
	if d2 != 0 {
		w = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	w = K
	goto a
L:
	c0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c0 {
		goto M
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c1
	if c1 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	if cZ == 0 {
		goto j
	}
	c2 = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[446])))
	be = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[447])))
	fS = *(*int32)(unsafe.Add(a, uint32(be)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, fR, be, fS)
	a = m.M
	if ag == 0 {
		goto aH
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c3 {
		u = ag
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = c3 + 1
	u = ag
N:
	fW = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[449])))
	fX = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(fX)+72))
	if c7 == 0 {
		goto aI
	}
	fY = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, u, c6)
	a = m.M
	f = fY
aJ:
	if f != 0 {
		goto aK
	}
	c8 = 0
	aM = u
	aN = c8
	aO = c
	aP = c8
	aQ = 249
	goto aF
t:
	cY = m.G1
	Fn2266(m, cY+75258, 242, cY+777)
	a = m.M
	D = 0
	goto h
aB:
	bC = m.Env.PyErr_Occurred(m)
	a = m.M
	if bC == 0 {
		goto aL
	}
	eQ = m.G20
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = m.Env.PyErr_GivenExceptionMatches(m, bC, eR)
	a = m.M
	if eS == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aL:
	bD = Fn2273(m, aY)
	a = m.M
	if bD == 0 {
		goto t
	}
	q = bD
	goto A
aC:
	eW = m.Env.PyObject_GetAttr(m, q, bE)
	a = m.M
	d = eW
	goto aD
aE:
	bH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bH {
		goto O
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bI
	if bI != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
O:
	bJ = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[446])))
	a0 = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[447])))
	eY = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, eX, a0, eY)
	a = m.M
	if Z == 0 {
		goto aM
	}
	bK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bK {
		r = Z
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bK + 1
	r = Z
P:
	e2 = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[450])))
	e3 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(e3)+72))
	if bO == 0 {
		goto aN
	}
	e4 = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, r, bN)
	a = m.M
	e = e4
aO:
	if e != 0 {
		goto aP
	}
	at = 0
	x = at
	y = at
	z = at
	i = r
	A = at
	l = d
	B = 243
	goto b
aM:
	bL = m.Env.PyErr_Occurred(m)
	a = m.M
	if bL == 0 {
		goto aQ
	}
	eZ = m.G20
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_GivenExceptionMatches(m, bL, e0)
	a = m.M
	if e1 == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	bM = Fn2273(m, a0)
	a = m.M
	if bM == 0 {
		goto I
	}
	r = bM
	goto P
aN:
	e5 = m.Env.PyObject_GetAttr(m, r, bN)
	a = m.M
	e = e5
	goto aO
aP:
	bP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bP {
		goto Q
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bQ
	if bQ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Q:
	bR = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[446])))
	a1 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[447])))
	e7 = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, e6, a1, e7)
	a = m.M
	if aa == 0 {
		goto aR
	}
	bS = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bS {
		s = aa
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bS + 1
	s = aa
R:
	fb = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[451])))
	fc = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(fc)+72))
	if bW == 0 {
		goto aS
	}
	fd = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, s, bV)
	a = m.M
	n = fd
aT:
	if n != 0 {
		goto aU
	}
	aD = e
	aE = s
	aF = 0
	aG = 244
	goto i
aR:
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT == 0 {
		goto aV
	}
	e8 = m.G20
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_GivenExceptionMatches(m, bT, e9)
	a = m.M
	if fa == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aV:
	bU = Fn2273(m, a1)
	a = m.M
	if bU == 0 {
		goto J
	}
	s = bU
	goto R
aS:
	fe = m.Env.PyObject_GetAttr(m, s, bV)
	a = m.M
	n = fe
	goto aT
aU:
	bX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bX {
		goto S
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bY
	if bY != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
S:
	ff = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[452])))
	fg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(fg)+72))
	if b0 == 0 {
		goto aW
	}
	fh = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, p, bZ)
	a = m.M
	O = fh
aX:
	if O != 0 {
		goto aY
	}
	aD = e
	aE = 0
	aF = n
	aG = 244
	goto i
aW:
	fi = m.Env.PyObject_GetAttr(m, p, bZ)
	a = m.M
	O = fi
	goto aX
aY:
	fj = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fk = m.G32
	if fj == fk {
		goto aZ
	}
	ab = n
	b5 = b + 100
	P = 0
	b6 = -2147483646
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[453])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fm
	b7 = 0
	E = Fn2257(m, ab, b5, b6, b7)
	a = m.M
	if P == b7 {
		goto u
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b8 {
		goto u
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b9
	if b9 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
u:
	ca = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ca {
		goto T
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cb
	if cb != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
T:
	cc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cc {
		goto U
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cd
	if cd != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
U:
	ac = 0
	if E != 0 {
		goto a1
	}
	a4 = 0
	x = e
	y = a4
	z = a4
	i = a4
	A = ac
	l = d
	B = 244
	goto b
aZ:
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < b1 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = b1 + 1
a2:
	b2 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < b2 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = b2 + 1
a3:
	b3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b3 {
		goto V
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b4
	if b4 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
V:
	ab = a2
	b5 = b + 96
	P = a3
	b6 = 3
	goto a0
a1:
	ce = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[446])))
	a5 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[447])))
	fo = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, fn, a5, fo)
	a = m.M
	if ad == 0 {
		goto a4
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cf {
		t = ad
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cf + 1
	t = ad
W:
	fs = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[451])))
	ft = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ft)+72))
	if cj == 0 {
		goto a5
	}
	fu = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, t, ci)
	a = m.M
	o = fu
a6:
	if o != 0 {
		goto a7
	}
	x = e
	y = 0
	z = t
	i = E
	A = ac
	l = d
	B = 245
	goto b
a4:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto a8
	}
	fp = m.G20
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = m.Env.PyErr_GivenExceptionMatches(m, cg, fq)
	a = m.M
	if fr == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a8:
	ch = Fn2273(m, a5)
	a = m.M
	if ch == 0 {
		goto K
	}
	t = ch
	goto W
a5:
	fv = m.Env.PyObject_GetAttr(m, t, ci)
	a = m.M
	o = fv
	goto a6
a7:
	ck = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ck {
		goto X
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cl
	if cl != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
X:
	fw = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[454])))
	fx = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(fx)+64))
	if cn == 0 {
		goto a9
	}
	fy = m.G1
	fz = m.Env.Py_EnterRecursiveCall(m, fy+14034)
	a = m.M
	if fz == 0 {
		goto ba
	}
	x = e
	y = o
	z = 0
	i = E
	A = ac
	l = d
	B = 245
	goto b
Y:
	cq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cq {
		goto Z
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cr
	if cr != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Z:
	Q = m.Env.PyList_New(m, int32(2))
	a = m.M
	if Q != 0 {
		goto bb
	}
	x = e
	y = 0
	z = a8
	i = E
	A = ac
	l = d
	B = 243
	goto b
a9:
	a7 = 0
	cp = m.Env.PyObject_Call(m, o, cm, a7)
	a = m.M
	if cp == a7 {
		bo = a7
		goto s
	}
	a8 = cp
	goto Y
ba:
	a6 = 0
	co = m.T0[cn].(func(*base.Module, int32, int32, int32) int32)(m, o, cm, a6)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if co != 0 {
		a8 = co
		goto Y
	}
	fA = m.Env.PyErr_Occurred(m)
	a = m.M
	if fA != 0 {
		bo = a6
		goto s
	}
	fB = m.G1
	fC = m.G24
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	m.Env.PyErr_SetString(m, fD, fB+52899)
	a = m.M
	bo = a6
	goto s
bb:
	cs = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(cs))) = E
	fE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fF = m.G32
	if fE == fF {
		goto bc
	}
	ae = e
	cx = b + 100
	R = 0
	cy = -2147483647
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	cz = 0
	bb = Fn2257(m, ae, cx, cy, cz)
	a = m.M
	if R == cz {
		goto v
	}
	cA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cA {
		goto v
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cB
	if cB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
v:
	cC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cC {
		goto aa
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cD
	if cD != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aa:
	cE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cE {
		goto ab
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cF
	if cF != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ab:
	if bb != 0 {
		goto be
	}
	cG = 0
	d7 = cG
	d8 = cG
	d9 = 243
	goto H
bc:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ct {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = ct + 1
bf:
	cu = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cu {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cu + 1
bg:
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cv {
		goto ac
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cw
	if cw != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ac:
	ae = a9
	cx = b + 96
	R = ba
	cy = 2
	goto bd
be:
	S = m.Env.PyList_New(m, int32(1))
	a = m.M
	if S == 0 {
		cH = 0
		az = cH
		aj = bb
		aA = cH
		aB = d
		aC = bG
		goto B
	}
	fG = *(*int32)(unsafe.Add(a, uint32(S)+12))
	*(*int32)(unsafe.Add(a, uint32(fG))) = bb
	fH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fI = m.G32
	if fH == fI {
		goto bh
	}
	cM = -2147483647
	T = 0
	cN = b + 100
	af = d
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	cO = 0
	c = Fn2257(m, af, cN, cM, cO)
	a = m.M
	if T == cO {
		goto w
	}
	cP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cP {
		goto w
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cQ
	if cQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
w:
	cR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cR {
		goto ad
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cS
	if cS != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ad:
	cT = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cT {
		goto ae
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cU
	if cU != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ae:
	if c == 0 {
		goto t
	}
	fJ = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[455])))
	fK = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(fK)+72))
	if cW == 0 {
		goto bj
	}
	fL = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, p, cV)
	a = m.M
	j = fL
bk:
	if j != 0 {
		goto bl
	}
	w = 247
	goto a
bh:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cI {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cI + 1
bm:
	cJ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cJ {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cJ + 1
bn:
	cK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cK {
		goto af
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cL
	if cL != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
af:
	cM = 2
	T = bd
	cN = b + 96
	af = bc
	goto bi
bj:
	fM = m.Env.PyObject_GetAttr(m, p, cV)
	a = m.M
	j = fM
	goto bk
bl:
	fN = m.G26
	if j == fN {
		goto ag
	}
	fO = m.G14
	if j == fO {
		goto ag
	}
	fP = m.G5
	if j != fP {
		goto bo
	}
ag:
	fQ = m.G26
	cZ = base.B2i32(j == fQ)
	goto L
bo:
	cX = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= cX {
		cZ = cX
		goto L
	}
	J = j
	K = 247
	goto e
d:
	dX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dX {
		goto ah
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dY
	if dY != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ah:
	ay = 0
	if H == ay {
		aH = G
		aI = ay
		aJ = c
		aK = ay
		aL = I
		goto D
	}
	az = G
	aj = H
	aA = c
	aB = ay
	aC = I
	goto B
x:
	G = 0
	H = bl
	C = bm
	I = bn
	goto d
ai:
	bl = 0
	bm = f
	bn = 249
	goto x
j:
	gr = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[455])))
	gs = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(gs)+72))
	if dJ == 0 {
		goto bp
	}
	gt = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, p, dI)
	a = m.M
	h = gt
bq:
	if h != 0 {
		goto br
	}
	w = 250
	goto a
aH:
	c4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c4 == 0 {
		goto aj
	}
	fT = m.G20
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = m.Env.PyErr_GivenExceptionMatches(m, c4, fU)
	a = m.M
	if fV != 0 {
		goto bs
	}
	w = 249
	goto a
aj:
	c5 = Fn2273(m, be)
	a = m.M
	if c5 != 0 {
		u = c5
		goto N
	}
	w = 249
	goto a
bs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
aI:
	fZ = m.Env.PyObject_GetAttr(m, u, c6)
	a = m.M
	f = fZ
	goto aJ
aK:
	c9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c9 {
		goto ak
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = da
	if da != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ak:
	db = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[446])))
	bf = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[447])))
	f1 = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, f0, bf, f1)
	a = m.M
	if ah == 0 {
		goto bt
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dc {
		v = ah
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = dc + 1
	v = ah
al:
	f5 = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[456])))
	f6 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(f6)+72))
	if dg == 0 {
		goto bu
	}
	f7 = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, v, df)
	a = m.M
	g = f7
bv:
	U = 249
	if g != 0 {
		goto bw
	}
	G = v
	H = 0
	C = f
	I = U
	goto d
bt:
	dd = m.Env.PyErr_Occurred(m)
	a = m.M
	if dd == 0 {
		goto bx
	}
	f2 = m.G20
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_GivenExceptionMatches(m, dd, f3)
	a = m.M
	if f4 == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bx:
	de = Fn2273(m, bf)
	a = m.M
	if de == 0 {
		goto ai
	}
	v = de
	goto al
bu:
	f8 = m.Env.PyObject_GetAttr(m, v, df)
	a = m.M
	g = f8
	goto bv
bw:
	dh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dh {
		goto am
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = di
	if di != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
am:
	f9 = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[457])))
	ga = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(ga)+64))
	if dk == 0 {
		goto by
	}
	gb = m.G1
	gc = m.Env.Py_EnterRecursiveCall(m, gb+14034)
	a = m.M
	if gc != 0 {
		bl = g
		bm = f
		bn = U
		goto x
	}
	bg = 0
	dl = m.T0[dk].(func(*base.Module, int32, int32, int32) int32)(m, g, dj, bg)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dl != 0 {
		bi = dl
		goto an
	}
	gd = m.Env.PyErr_Occurred(m)
	a = m.M
	if gd != 0 {
		G = bg
		H = g
		C = f
		I = U
		goto d
	}
	ge = m.G1
	gf = m.G24
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	m.Env.PyErr_SetString(m, gg, ge+52899)
	a = m.M
	G = bg
	H = g
	C = f
	I = U
	goto d
an:
	dn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dn {
		goto ao
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = do
	if do != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ao:
	V = m.Env.PyList_New(m, int32(1))
	a = m.M
	if V != 0 {
		goto bz
	}
	G = bi
	H = 0
	C = f
	I = U
	goto d
by:
	bh = 0
	dm = m.Env.PyObject_Call(m, g, dj, bh)
	a = m.M
	if dm == bh {
		G = bh
		H = g
		C = f
		I = U
		goto d
	}
	bi = dm
	goto an
bz:
	gh = *(*int32)(unsafe.Add(a, uint32(V)+12))
	*(*int32)(unsafe.Add(a, uint32(gh))) = bi
	gi = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gj = m.G32
	if gi == gj {
		goto bA
	}
	W = 0
	dt = b + 100
	ai = f
	du = -2147483647
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = W
	dv = 0
	k = Fn2257(m, ai, dt, du, dv)
	a = m.M
	if W == dv {
		goto y
	}
	dw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dw {
		goto y
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dx
	if dx != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
y:
	dy = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dy {
		goto ap
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dz
	if dz != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ap:
	dA = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dA {
		goto aq
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dB
	if dB != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aq:
	if k != 0 {
		goto bC
	}
	w = 249
	goto a
bA:
	bj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dp {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dp + 1
bD:
	dq = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dq {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dq + 1
bE:
	dr = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dr {
		goto ar
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ds
	if ds != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ar:
	W = bk
	dt = b + 96
	ai = bj
	du = 2
	goto bB
bC:
	gk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gl = m.G11
	if gk != gl {
		goto bF
	}
	dC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dC <= au {
		goto as
	}
	if au <= dC>>1 {
		goto as
	}
	dD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dD {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dD + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = au + 1
	gm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gm+au<<2))) = k
k:
	dG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dG {
		goto j
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dH
	if dH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto j
bF:
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[458])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	av = m.Env.PyObject_VectorcallMethod(m, gq, b+96, int32(-2147483646), int32(0))
	a = m.M
	if av != 0 {
		goto bH
	}
	J = k
	K = 248
	goto e
as:
	gn = m.Env.PyList_Append(m, c, k)
	a = m.M
	if 0 <= gn {
		goto k
	}
	J = k
	K = 248
	goto e
bH:
	dE = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dE {
		goto k
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dF
	if dF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	goto k
bp:
	gu = m.Env.PyObject_GetAttr(m, p, dI)
	a = m.M
	h = gu
	goto bq
br:
	gv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gw = m.G11
	if gv != gw {
		goto bI
	}
	dK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dK <= aw {
		goto at
	}
	if aw <= dK>>1 {
		goto at
	}
	dL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dL {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dL + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aw + 1
	gx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gx+aw<<2))) = h
l:
	dO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dO {
		goto au
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dP
	if dP != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
au:
	dQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dQ {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dQ + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	gB = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[459])))
	if F == 0 {
		goto bL
	}
	dR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dR {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = dR + 1
bM:
	gC = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[460])))
	dS = m.Env.PyObject_VectorcallMethod(m, gD, b+96, int32(-2147483647), F)
	a = m.M
	dT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dT {
		goto av
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dU
	if dU != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
av:
	dV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dV {
		goto aw
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dW
	if dW != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aw:
	if dS != 0 {
		al = dS
		am = c
		goto F
	}
	w = 251
	goto a
bI:
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[458])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	ax = m.Env.PyObject_VectorcallMethod(m, gA, b+96, int32(-2147483646), int32(0))
	a = m.M
	if ax != 0 {
		goto bN
	}
	J = h
	K = 250
	goto e
at:
	gy = m.Env.PyList_Append(m, c, h)
	a = m.M
	if 0 <= gy {
		goto l
	}
	J = h
	K = 250
	goto e
bN:
	dM = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dM {
		goto l
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dN
	if dN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	goto l
bL:
	bl = 0
	bm = c
	bn = 251
	goto x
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
	kG = *(*int64)(unsafe.Add(a, uint32(hQ)+uint32(_consts[461])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = bf + 82030
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bf + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bf + 106664
	hY = m.G16
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = m.Env.PyErr_Format(m, hZ, bf+106044, b)
	a = m.M
c:
	hO = m.G1
	Fn3552(m, hO+82000, 141, hO+3459)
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
	Fn3552(m, hF+82000, 142, hF+3459)
	a = m.M
	aM = 0
	aN = aJ
	aO = aK
	aP = aL
	goto l
W:
	h4 = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[462])))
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
	hW = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[463])))
	b3 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[464])))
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
	hS = Fn3650(m, l3, l1+l2<<2, b+56, b+52, l2, b0, hR+82030)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bd + 82030
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bd + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bd + 106664
	hT = m.G16
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = m.Env.PyErr_Format(m, hU, bd+106044, b+32)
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
	df = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[465])))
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
	dk = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[466])))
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
	ij = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[463])))
	cd = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[467])))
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
	dL = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[468])))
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
	Fn3552(m, gS+82000, bQ, gS+3459)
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
	iU = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[463])))
	co = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[469])))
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
	ey = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[470])))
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
	d8 = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[471])))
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
	iS = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[472])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iS
	aY = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[473])))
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
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[474])))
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
	iz = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[475])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iz
	cg = 0
	dV = 148
	iA = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[476])))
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
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[475])))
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
	iD = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[463])))
	ch = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[464])))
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
	eN = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[477])))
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
	eR = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[478])))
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
	jh = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[463])))
	ct = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[479])))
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
	e0 = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[480])))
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
	fh = jr + 66863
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
	e6 = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[481])))
	jy = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(jy)+64))
	if e7 == 0 {
		goto cC
	}
	jz = m.G1
	jA = m.Env.Py_EnterRecursiveCall(m, jz+14034)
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
	fh = jB + 52899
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
	jI = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[463])))
	cy = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[482])))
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
	jN = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[463])))
	cz = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[483])))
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
	jS = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[463])))
	cA = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[484])))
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
	jX = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[463])))
	cB = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[485])))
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
	fZ = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[486])))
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
	N = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[487])))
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
	gi = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[488])))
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
	gq = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[489])))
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
	kn = m.Env.Py_EnterRecursiveCall(m, km+14034)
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
	m.Env.PyErr_SetString(m, kr, kp+52899)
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
	kv = m.Env.Py_EnterRecursiveCall(m, ku+14034)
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
	m.Env.PyErr_SetString(m, kz, kx+52899)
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
	hL = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[490])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hL
	kZ = *(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[491])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = be + 68197
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = be + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = be + 29040
	hO = m.G16
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = m.Env.PyErr_Format(m, hP, be+106044, b+16)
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
	Fn6255(m, hJ+68159, 1499, hJ+2714)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bx + 68197
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bx + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bx + 29040
	kW = m.G16
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	kY = m.Env.PyErr_Format(m, kX, bx+106044, b+48)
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
	hY = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[492])))
	bJ = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[493])))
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
	cH = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[494])))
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
	Fn6255(m, hA+68159, aF, hA+2714)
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
	hS = Fn6687(m, l3, ct, b+80, bF, b+72, l2, bd, hR+68197, bF)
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
	hN = Fn6687(m, l3, ct, b+80, bC, b+72, l2, bd, hM+68197, bC)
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
	cJ = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[495])))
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
	cL = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[496])))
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
	df = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[497])))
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
	dk = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[498])))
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
	cN = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[496])))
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
	cU = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[497])))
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
	ds = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[498])))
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
	iK = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[492])))
	bR = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[499])))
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
	dB = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[500])))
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
	dF = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[500])))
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
	dW = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[501])))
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
		m.Env.PyErr_SetString(m, i6, i4+66863)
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
	d6 = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[501])))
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
	m.Env.PyErr_SetString(m, jj, jh+66863)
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
	ju = m.Env.PyErr_Format(m, jt, jr+58502, b)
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
	ea = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[502])))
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
	eg = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[502])))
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
	el = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[503])))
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
	er = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[503])))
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
	et = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[504])))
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
	eA = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[504])))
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
	j6 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[492])))
	b1 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[499])))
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
	eG = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[505])))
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
	eI = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[505])))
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
	fa = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[506])))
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
	kl = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[492])))
	b4 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[499])))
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
	e3 = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[506])))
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
	fr = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[507])))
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
	kE = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[492])))
	b7 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[508])))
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
	fx = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[509])))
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
	fA = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[509])))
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
	aE = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[510])))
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
func Fn9114(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cy = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[511])))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[512])))
	if eT < 1 {
		goto L
	}
	kv = *(*int32)(unsafe.Add(a, uint32(cy)+16))
	if kv != 16 {
		goto L
	}
	eU = m.G1
	eV = eT + -1
	*(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[512]))) = eV
	bA = *(*int32)(unsafe.Add(a, uint32(eU+980980+eV<<2)+2940))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = e5 + 66551
	kA = m.G17
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = m.Env.PyErr_Format(m, kB, e5+67147, b)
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
	Fn8824(m, kc+40613, n, kc+1770)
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
	kI = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[513])))
	kJ = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[514])))
	kK = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[515])))
	kL = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[516])))
	fe = 0
	ff = m.G5
	fg = Fn8808(m, bC+851900, fe, kL, c, kK, kJ, kI)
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
	Q = Fn9111(m, aq)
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
	nJ = Fn9020(m)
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
	jC = 29040
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = jB + jC
	nK = m.G34
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	nM = m.Env.PyErr_Format(m, nL, jB+55209, b+128)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i0 + 50542
	nq = m.G17
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	ns = m.Env.PyErr_Format(m, nr, i0+67147, b+48)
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
	ni = m.Env.PyErr_Format(m, nh, iY+67147, b+32)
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
	m9 = m.Env.PyErr_Format(m, m8, iW+67147, b+80)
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
	mN = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[514])))
	d1 = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[517])))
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
	kO = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[518])))
	kP = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	kQ = m.G33
	if kP == kQ {
		aa = cz
		goto bC
	}
	fi = Fn9047(m, cz, kO)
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
	kR = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[519])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = kR
	kS = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[520])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = kS
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aa
	kT = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	bD = Fn9039(m, b+144, 3, kT+70, fk<<25>>31+int32(uint32(fk)>>2)&7)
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
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[521])))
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
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[518])))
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
	fy = Fn9047(m, cD, k5)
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
	la = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[522])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = la
	lb = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[523])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = lb
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ab
	fA = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	lc = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	fB = m.G5
	bF = Fn9039(m, b+144, 3, lc+123, fA<<25>>31+int32(uint32(fA)>>2)&7)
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
	bE = Fn8812(m, kV, b+140, -2147483647)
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
	Fn8857(m, bE, aT, aT, aT)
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
	l3 = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[517])))
	aZ = Fn8809(m, l3)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gY + 66551
	lS = m.G17
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	lU = m.Env.PyErr_Format(m, lT, gY+67147, b+16)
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
	lm = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[524])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = lm
	ln = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[525])))
	aV = Fn8806(m, ln, b+144, 1)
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
	bG = Fn8812(m, le, b+140, -2147483647)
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
	Fn8857(m, bG, aU, aU, aU)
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
	lp = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[524])))
	d = Fn8807(m, aV, lp)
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
	nN = *(*int64)(unsafe.Add(a, uint32(fQ)+uint32(_consts[526])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = nN
	lq = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[527])))
	ac = Fn8806(m, lq, b+144, 2)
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
	lr = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[528])))
	fS = 970
	fT = 0
	ls = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[526])))
	e = Fn8807(m, ac, ls)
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
	h = Fn8807(m, ac, lr)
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
	fX = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[529])))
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
	f4 = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[530])))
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
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[531])))
	aX = m.Env.PyObject_VectorcallMethod(m, lC, b+144, int32(-2147483647), dJ)
	a = m.M
	Fn8783(m, ad)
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
	f5 = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[530])))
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
	v = Fn9037(m, aY)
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
	lJ = m.Env.PyErr_Format(m, lI, lG+106128, b+96)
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
	gG = 29040
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gF + gG
	lK = m.G34
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	lM = m.Env.PyErr_Format(m, lL, gF+55209, b+112)
	a = m.M
	ex = v
	ey = gE
	ez = dM
	goto B
cd:
	gG = 106664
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
	lP = Fn9018(m, lO, 2)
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
	R = Fn9111(m, at)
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
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[518])))
	l6 = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	l7 = m.G33
	if l6 == l7 {
		U = cK
		goto ci
	}
	he = Fn9047(m, cK, l5)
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
	ma = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[518])))
	mb = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	mc = m.G33
	if mb == mc {
		ag = cL
		goto cj
	}
	hf = Fn9047(m, cL, ma)
	a = m.M
	if hf == 0 {
		goto Y
	}
	ag = hf
cj:
	dV = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[532])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = md
	me = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[533])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = me
	mf = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[534])))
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
	bS = Fn9039(m, b+144, 5, mg+mh+56, hh<<(uint(hi)%32)>>(uint(hj)%32)+int32(uint32(hh)>>(uint(hk)%32))&hl|(hg<<(uint(hi)%32)>>(uint(hj)%32)+int32(uint32(hg)>>(uint(hk)%32))&hl))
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
	bT = Fn8812(m, mj, b+140, -2147483647)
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
	Fn8857(m, bT, a0, a0, a0)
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
	hz = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[518])))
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
	hB = Fn9047(m, ah, hz)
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
	mp = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[518])))
	mq = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	mr = m.G33
	if mq == mr {
		ai = cN
		goto cp
	}
	hC = Fn9047(m, cN, mp)
	a = m.M
	if hC == 0 {
		goto Z
	}
	ai = hC
cp:
	dY = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[532])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ms
	mt = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[533])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = mt
	mu = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[535])))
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
	bU = Fn9039(m, b+144, 5, mv+mw+61, hE<<(uint(hF)%32)>>(uint(hG)%32)+int32(uint32(hE)>>(uint(hH)%32))&hI|(hD<<(uint(hF)%32)>>(uint(hG)%32)+int32(uint32(hD)>>(uint(hH)%32))&hI))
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
	hT = Fn9047(m, ah, hz)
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
	bV = Fn8812(m, my, b+140, -2147483647)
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
	Fn8857(m, bV, a1, a1, a1)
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
	mD = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[518])))
	mE = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	mF = m.G33
	if mE == mF {
		aj = cP
		goto aQ
	}
	hW = Fn9047(m, cP, mD)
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
	mG = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[532])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = mG
	mH = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[533])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = mH
	mI = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[536])))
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
	bW = Fn9039(m, b+144, 5, mJ+mK+41, hY<<(uint(hZ)%32)>>(uint(h0)%32)+int32(uint32(hY)>>(uint(h1)%32))&h2|(hX<<(uint(hZ)%32)>>(uint(h0)%32)+int32(uint32(hX)>>(uint(h1)%32))&h2))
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
	bX = Fn8812(m, mM, b+140, -2147483647)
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
	Fn8857(m, bX, a2, a2, a2)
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
	ii = Fn8822(m, d1)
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
	io = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[537])))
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
	m5 = Fn8848(m, iQ, m4)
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
	m.Env.PyErr_SetString(m, nd, nb+70734)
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
	m.Env.PyErr_SetString(m, nm, nk+70734)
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
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[538])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jo + 71453
	nE = m.G17
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	nG = m.Env.PyErr_Format(m, nF, jo+67147, b+64)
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
	nw = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[514])))
	eb = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[539])))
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
	jg = Fn8812(m, b2, jd, je)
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
	i8 = Fn8822(m, eb)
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
	nI = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[540])))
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
	jC = 106664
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
