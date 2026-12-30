//go:build !arm64 && !amd64

package p52

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p51"
	"unsafe"
)

func Fn2767(m *base.Module) int32 {
	a := m.M
	var cz, b, aL, c, S, cA, cB, cC, cD, aM, T, cE, cF, cG, cH, aN int32
	var p, cI, cJ, cK, cL, cM, cN, cO, aO, aP, ay, cP, cQ, cR, aQ, y int32
	var cS, cT, cU, cV, cW, cX, aR, aS, az, cY, cZ, c0, aT, aU, aA, c1 int32
	var c2, c3, aV, z, c4, c5, c6, c7, c8, c9, aW, A, da, db, dc, dd int32
	var de, df, aX, aY, aB, dg, dh, di, aZ, a0, aC, dj, dk, dl, a1, a2 int32
	var aD, dm, dn, do, a3, B, dp, dq, dr, ds, dt, du, a4, a5, aE, dv int32
	var dw, dx, a6, C, dy, dz, dA, dB, dC, dD, a7, D, dE, dF, dG, dH int32
	var dI, dJ, a8, a9, aF, dK, dL, dM, ba, k, dN, dO, dP, dQ, dR, dS int32
	var dT, dU, dV, dW, dX, bb, bc, aG, dY, dZ, d0, bd, K, d1, d2, d3 int32
	var d4, d5, be, bf, aH, d6, d7, d8, bg, E, d9, ea, eb, ec, ed, ee int32
	var bh, g, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es int32
	var et, eu, bi, l, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, bj int32
	var F, eG, eH, eI, eJ, eK, eL, bk, t, eM, eN, eO, eP, eQ, eR, eS int32
	var bl, L, eT, eU, eV, eW, eX, bm, N, eY, eZ, e0, e1, e2, bn, U int32
	var e3, e4, e5, e6, bo, V, e7, e8, e9, fa, bp, W, fb, fc, fd, fe int32
	var bq, X, ff, fg, fh, fi, br, Y, fj, fk, fl, fm, bs, Z, fn, fo int32
	var fp, fq, bt, aa, fr, fs, ft, fu, bu, O, fv, fw, fx, fy, fz, bv int32
	var P, fA, fB, fC, fD, fE, bw, h, fF, fG, fH, fI, fJ, fK, fL, fM int32
	var fN, fO, fP, fQ, fR, bx, ab, fS, fT, fU, fV, by, ac, fW, fX, fY int32
	var fZ, bz, ad, f0, f1, f2, f3, bA, ae, f4, f5, f6, f7, bB, af, f8 int32
	var f9, ga, gb, bC, ag, gc, gd, ge, gf, bD, ah, gg, gh, gi, gj, bE int32
	var G, gk, gl, gm, gn, gp, gq, bF, i, gr, gs, gt, gu, gv, gw, gx int32
	var gy, gz, gA, gB, gC, gD, bG, Q, gE, gF, gG, gH, gI, bH, u, gJ int32
	var gK, gL, gM, gN, gO, gP, bI, ai, gQ, gR, gS, gT, bJ, aj, gU, gV int32
	var gW, gX, bK, ak, gY, gZ, g0, g1, bL, al, g2, g3, g4, g5, bM, am int32
	var g6, g7, g8, g9, bN, o, ha, hb, hc, hd, he, hf, hg, hh, hi, bO int32
	var H, hj, hk, hl, hm, hn, ho, bP, an, hp, hq, hr, hs, bQ, ao, ht int32
	var hu, hv, hw, bR, ap, hx, hy, hz, hA, bS, I, hB, hC, hD, hE, hF int32
	var hG, bT, v, hH, hI, hJ, hK, hL, hM, hN, bU, aq, hO, hP, hQ, hR int32
	var bV, ar, hS, hT, hU, hV, bW, w, hW, hX, hY, hZ, h0, h1, h2, bX int32
	var q, h3, h4, h5, h6, h7, h8, h9, ia, bY, f, ib, ic, id, ie, ig int32
	var ih, ii, ij, ik, il, im, in, io, ip, iq, ir, is, it, bZ, x, iu int32
	var iv, iw, ix, iy, iz, iA, b0, as, iB, iC, iD, iE, b1, r, iF, iG int32
	var iH, iI, iJ, iK, iL, b2, s, iM, iN, iO, iP, iQ, iR, iS, iT, b3 int32
	var e, iU, iV, iW, iX, iY, iZ, i0, b4, b5, i1, i2, i3, i4, i5, i6 int32
	var i7, i8, i9, ja, jb, jc, jd, b6, je, jf, jg, b7, J, jh, ji, jj int32
	var jk, jl, jm, b8, at, jn, jo, jp, jq, b9, d, jr, js, jt, ju, jv int32
	var jw, jx, jy, jz, jA, jB, jC, jD, jE, ca, cb, aI, jF, jG, jH, jI int32
	var cc, cd, ce, cf, jJ, jK, jL, jM, jN, jO, cg, ch, ci, cj, ck, cl int32
	var cm, jP, jQ, jR, cn, R, jS, jT, jU, jV, jW, co, au, jX, jY, jZ int32
	var j0, cp, av, j1, j2, j3, j4, cq, aw, j5, j6, j7, j8, cr, n, j9 int32
	var ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, cs, j, kk, kl, km, kn int32
	var ko, kp, kq, kr, ks, kt, ku, kv, kw, ct, cu, cv, aJ, cw, aK, cx int32
	var cy, ax int32
	var kx, ky, kz, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM int64
	var kN, kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2 int64
	var k3, k4, k5, k6, k7, k8, k9, la, lb, lc, ld, le, lf, lg, lh, li int64
	var lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx, ly int64
	var lz, lA, lB, lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO int64
	var lP, lQ, lR, lS, lT, lU int64
	cz = m.G0
	b = cz - 864
	m.G0 = b
	aL = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		ax = aL
		goto b
	}
	S = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = cA
	kx = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = kx
	cB = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[2])))
	cC = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[3])))
	cD = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[4])))
	aM = Fn2795(m, b+632, b+640, cB, cC, cD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[5]))) = aM
	if aM == 0 {
		goto a
	}
	T = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = cE
	ky = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ky
	cF = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[2])))
	cG = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[8])))
	cH = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[9])))
	aN = Fn2795(m, b+624, b+640, cF, cG, cH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[10]))) = aN
	if aN == 0 {
		goto a
	}
	p = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = cL
	kz = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = base.I64_rotl(kA, int64(32))
	cM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[2])))
	cN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[17])))
	cO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[18])))
	aO = Fn2795(m, b+616, b+640, cM, cN, cO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[19]))) = aO
	if aO == 0 {
		goto a
	}
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = aP
	ay = m.G1
	kB = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = kB
	cP = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[2])))
	cQ = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[21])))
	cR = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[22])))
	aQ = Fn2795(m, b+608, b+640, cP, cQ, cR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[23]))) = aQ
	if aQ == aP {
		goto a
	}
	y = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = cU
	kC = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = kC
	cV = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[2])))
	cW = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[28])))
	cX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[29])))
	aR = Fn2795(m, b+600, b+640, cV, cW, cX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[30]))) = aR
	if aR == 0 {
		goto a
	}
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = aS
	az = m.G1
	kD = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = kD
	cY = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[2])))
	cZ = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[32])))
	c0 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[33])))
	aT = Fn2795(m, b+592, b+640, cY, cZ, c0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[34]))) = aT
	if aT == aS {
		goto a
	}
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = aU
	aA = m.G1
	kE = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = kE
	c1 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[2])))
	c2 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[36])))
	c3 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[37])))
	aV = Fn2795(m, b+584, b+640, c1, c2, c3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[38]))) = aV
	if aV == aU {
		goto a
	}
	z = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = c6
	kF = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = kF
	c7 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[2])))
	c8 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[40])))
	c9 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[41])))
	aW = Fn2795(m, b+576, b+640, c7, c8, c9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[42]))) = aW
	if aW == 0 {
		goto a
	}
	A = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = da
	db = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = dc
	kG = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = kG
	dd = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[2])))
	de = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[44])))
	df = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[45])))
	aX = Fn2795(m, b+568, b+640, dd, de, df, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[46]))) = aX
	if aX == 0 {
		goto a
	}
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = aY
	aB = m.G1
	kH = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = kH
	dg = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[2])))
	dh = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[48])))
	di = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[49])))
	aZ = Fn2795(m, b+560, b+640, dg, dh, di, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[50]))) = aZ
	if aZ == aY {
		goto a
	}
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = a0
	aC = m.G1
	kI = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = kI
	dj = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[2])))
	dk = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[32])))
	dl = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[52])))
	a1 = Fn2795(m, b+552, b+640, dj, dk, dl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[53]))) = a1
	if a1 == a0 {
		goto a
	}
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = a2
	aD = m.G1
	kJ = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = kJ
	dm = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[2])))
	dn = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[55])))
	do = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[56])))
	a3 = Fn2795(m, b+544, b+640, dm, dn, do, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[57]))) = a3
	if a3 == a2 {
		goto a
	}
	B = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = dr
	kK = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = kK
	ds = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[2])))
	dt = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[59])))
	du = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[60])))
	a4 = Fn2795(m, b+536, b+640, ds, dt, du, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[61]))) = a4
	if a4 == 0 {
		goto a
	}
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = a5
	aE = m.G1
	kL = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = kL
	dv = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[2])))
	dw = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[63])))
	dx = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[64])))
	a6 = Fn2795(m, b+528, b+640, dv, dw, dx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[65]))) = a6
	if a6 == a5 {
		goto a
	}
	C = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = dA
	kM = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = kM
	dB = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[2])))
	dC = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[67])))
	dD = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[68])))
	a7 = Fn2795(m, b+520, b+640, dB, dC, dD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[69]))) = a7
	if a7 == 0 {
		goto a
	}
	D = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = dG
	kN = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = kN
	dH = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[2])))
	dI = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[71])))
	dJ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[72])))
	a8 = Fn2795(m, b+512, b+640, dH, dI, dJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[73]))) = a8
	if a8 == 0 {
		goto a
	}
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = a9
	aF = m.G1
	kO = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = kO
	dK = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[2])))
	dL = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[75])))
	dM = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[76])))
	ba = Fn2795(m, b+504, b+640, dK, dL, dM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[77]))) = ba
	if ba == a9 {
		goto a
	}
	k = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[2])))
	dW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[86])))
	dX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[87])))
	kP = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = kP
	bb = Fn2795(m, b+496, b+640, dV, dW, dX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[89]))) = bb
	if bb == 0 {
		goto a
	}
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = bc
	aG = m.G1
	kQ = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = kQ
	dY = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[2])))
	dZ = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[32])))
	d0 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[52])))
	bd = Fn2795(m, b+488, b+640, dY, dZ, d0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[91]))) = bd
	if bd == bc {
		goto a
	}
	K = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = d2
	kR = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = kR
	d3 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[2])))
	d4 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[95])))
	d5 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[96])))
	be = Fn2795(m, b+480, b+640, d3, d4, d5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[97]))) = be
	if be == 0 {
		goto a
	}
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = bf
	aH = m.G1
	kS = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = kS
	d6 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[2])))
	d7 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[99])))
	d8 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[100])))
	bg = Fn2795(m, b+472, b+640, d6, d7, d8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[101]))) = bg
	if bg == bf {
		goto a
	}
	E = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = eb
	kT = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = kT
	ec = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[2])))
	ed = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[106])))
	ee = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[107])))
	bh = Fn2795(m, b+464, b+640, ec, ed, ee, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[108]))) = bh
	if bh == 0 {
		goto a
	}
	g = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = el
	em = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = em
	en = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = er
	kU = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = kU
	es = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[2])))
	et = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[121])))
	eu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[122])))
	bi = Fn2795(m, b+456, b+640, es, et, eu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[123]))) = bi
	if bi == 0 {
		goto a
	}
	l = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[2])))
	eE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[127])))
	eF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[128])))
	kV = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = kV
	bj = Fn2795(m, b+448, b+640, eD, eE, eF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[130]))) = bj
	if bj == 0 {
		goto a
	}
	F = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = eI
	kW = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = kW
	eJ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[2])))
	eK = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[132])))
	eL = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[133])))
	bk = Fn2795(m, b+440, b+640, eJ, eK, eL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[134]))) = bk
	if bk == 0 {
		goto a
	}
	t = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = eP
	kX = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = kX
	eQ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[2])))
	eR = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[137])))
	eS = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[138])))
	bl = Fn2795(m, b+432, b+640, eQ, eR, eS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[139]))) = bl
	if bl == 0 {
		goto a
	}
	L = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = eU
	kY = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = kY
	eV = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[2])))
	eW = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[141])))
	eX = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[142])))
	bm = Fn2795(m, b+424, b+640, eV, eW, eX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[143]))) = bm
	if bm == 0 {
		goto a
	}
	N = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = eZ
	kZ = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = kZ
	e0 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[2])))
	e1 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[28])))
	e2 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[145])))
	bn = Fn2795(m, b+416, b+640, e0, e1, e2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[146]))) = bn
	if bn == 0 {
		goto a
	}
	U = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = e3
	k0 = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = k0
	e4 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[2])))
	e5 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[148])))
	e6 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[149])))
	bo = Fn2795(m, b+408, b+640, e4, e5, e6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[150]))) = bo
	if bo == 0 {
		goto a
	}
	V = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = e7
	k1 = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = k1
	e8 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[2])))
	e9 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[152])))
	fa = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[153])))
	bp = Fn2795(m, b+400, b+640, e8, e9, fa, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[154]))) = bp
	if bp == 0 {
		goto a
	}
	W = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = fb
	k2 = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = k2
	fc = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[2])))
	fd = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[156])))
	fe = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[157])))
	bq = Fn2795(m, b+392, b+640, fc, fd, fe, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[158]))) = bq
	if bq == 0 {
		goto a
	}
	X = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = ff
	k3 = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = k3
	fg = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[2])))
	fh = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[160])))
	fi = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[161])))
	br = Fn2795(m, b+384, b+640, fg, fh, fi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[162]))) = br
	if br == 0 {
		goto a
	}
	Y = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = fj
	k4 = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = k4
	fk = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[2])))
	fl = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[81])))
	fm = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[164])))
	bs = Fn2795(m, b+376, b+640, fk, fl, fm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[165]))) = bs
	if bs == 0 {
		goto a
	}
	Z = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = fn
	k5 = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = k5
	fo = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[2])))
	fp = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[124])))
	fq = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[167])))
	bt = Fn2795(m, b+368, b+640, fo, fp, fq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[168]))) = bt
	if bt == 0 {
		goto a
	}
	aa = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = fr
	k6 = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = k6
	fs = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[2])))
	ft = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[84])))
	fu = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[170])))
	bu = Fn2795(m, b+360, b+640, fs, ft, fu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[171]))) = bu
	if bu == 0 {
		goto a
	}
	O = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = fw
	k7 = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = k7
	fx = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[2])))
	fy = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[174])))
	fz = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[175])))
	bv = Fn2795(m, b+352, b+640, fx, fy, fz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[176]))) = bv
	if bv == 0 {
		goto a
	}
	P = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = fB
	k8 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k8
	fC = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[2])))
	fD = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[179])))
	fE = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[180])))
	bw = Fn2795(m, b+344, b+640, fC, fD, fE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[181]))) = bw
	if bw == 0 {
		goto a
	}
	h = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = fO
	k9 = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k9
	fP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[2])))
	fQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[132])))
	fR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[189])))
	bx = Fn2795(m, b+336, b+640, fP, fQ, fR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[190]))) = bx
	if bx == 0 {
		goto a
	}
	ab = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = fS
	la = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = la
	fT = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[2])))
	fU = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[81])))
	fV = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[192])))
	by = Fn2795(m, b+328, b+640, fT, fU, fV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[193]))) = by
	if by == 0 {
		goto a
	}
	ac = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = fW
	lb = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[194])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = lb
	fX = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[2])))
	fY = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[82])))
	fZ = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[195])))
	bz = Fn2795(m, b+320, b+640, fX, fY, fZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[196]))) = bz
	if bz == 0 {
		goto a
	}
	ad = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = f0
	lc = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = lc
	f1 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[2])))
	f2 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[198])))
	f3 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[199])))
	bA = Fn2795(m, b+312, b+640, f1, f2, f3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[200]))) = bA
	if bA == 0 {
		goto a
	}
	ae = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = f4
	ld = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ld
	f5 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[2])))
	f6 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[202])))
	f7 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[203])))
	bB = Fn2795(m, b+304, b+640, f5, f6, f7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[204]))) = bB
	if bB == 0 {
		goto a
	}
	af = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = f8
	le = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = le
	f9 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[2])))
	ga = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[206])))
	gb = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[207])))
	bC = Fn2795(m, b+296, b+640, f9, ga, gb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[208]))) = bC
	if bC == 0 {
		goto a
	}
	ag = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = gc
	lf = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = lf
	gd = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[2])))
	ge = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[210])))
	gf = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[211])))
	bD = Fn2795(m, b+288, b+640, gd, ge, gf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[212]))) = bD
	if bD == 0 {
		goto a
	}
	ah = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = gg
	lg = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = lg
	gh = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[2])))
	gi = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[84])))
	gj = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[170])))
	bE = Fn2795(m, b+280, b+640, gh, gi, gj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[214]))) = bE
	if bE == 0 {
		goto a
	}
	G = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = gm
	lh = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = lh
	gn = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[2])))
	gp = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[218])))
	gq = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[219])))
	bF = Fn2795(m, b+272, b+640, gn, gp, gq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[220]))) = bF
	if bF == 0 {
		goto a
	}
	i = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = gA
	li = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = li
	gB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[2])))
	gC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[231])))
	gD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[232])))
	bG = Fn2795(m, b+264, b+640, gB, gC, gD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[233]))) = bG
	if bG == 0 {
		goto a
	}
	Q = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = gF
	lj = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = lj
	gG = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[2])))
	gH = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[141])))
	gI = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[235])))
	bH = Fn2795(m, b+256, b+640, gG, gH, gI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[236]))) = bH
	if bH == 0 {
		goto a
	}
	u = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = gM
	lk = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[239])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = lk
	gN = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[2])))
	gO = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[28])))
	gP = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[240])))
	bI = Fn2795(m, b+248, b+640, gN, gO, gP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[241]))) = bI
	if bI == 0 {
		goto a
	}
	ai = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = gQ
	ll = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ll
	gR = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[2])))
	gS = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[148])))
	gT = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[243])))
	bJ = Fn2795(m, b+240, b+640, gR, gS, gT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[244]))) = bJ
	if bJ == 0 {
		goto a
	}
	aj = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = gU
	lm = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = lm
	gV = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[2])))
	gW = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[152])))
	gX = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[246])))
	bK = Fn2795(m, b+232, b+640, gV, gW, gX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[247]))) = bK
	if bK == 0 {
		goto a
	}
	ak = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = gY
	ln = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ln
	gZ = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[2])))
	g0 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[156])))
	g1 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[249])))
	bL = Fn2795(m, b+224, b+640, gZ, g0, g1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[250]))) = bL
	if bL == 0 {
		goto a
	}
	al = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = g2
	lo = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = lo
	g3 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[2])))
	g4 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[179])))
	g5 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[252])))
	bM = Fn2795(m, b+216, b+640, g3, g4, g5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[253]))) = bM
	if bM == 0 {
		goto a
	}
	am = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = g6
	lp = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[254])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = lp
	g7 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[2])))
	g8 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[132])))
	g9 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[255])))
	bN = Fn2795(m, b+208, b+640, g7, g8, g9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[256]))) = bN
	if bN == 0 {
		goto a
	}
	o = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = hf
	lq = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = lq
	hg = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[2])))
	hh = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[259])))
	hi = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[260])))
	bO = Fn2795(m, b+200, b+640, hg, hh, hi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[261]))) = bO
	if bO == 0 {
		goto a
	}
	H = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = hl
	lr = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = lr
	hm = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[2])))
	hn = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[264])))
	ho = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[265])))
	bP = Fn2795(m, b+192, b+640, hm, hn, ho, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[266]))) = bP
	if bP == 0 {
		goto a
	}
	an = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = hp
	ls = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ls
	hq = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[2])))
	hr = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[156])))
	hs = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[268])))
	bQ = Fn2795(m, b+184, b+640, hq, hr, hs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[269]))) = bQ
	if bQ == 0 {
		goto a
	}
	ao = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = ht
	lt = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = lt
	hu = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[2])))
	hv = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[152])))
	hw = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[271])))
	bR = Fn2795(m, b+176, b+640, hu, hv, hw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[272]))) = bR
	if bR == 0 {
		goto a
	}
	ap = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = hx
	lu = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[273])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = lu
	hy = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[2])))
	hz = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[179])))
	hA = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[274])))
	bS = Fn2795(m, b+168, b+640, hy, hz, hA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[275]))) = bS
	if bS == 0 {
		goto a
	}
	I = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = hD
	lv = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = lv
	hE = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[2])))
	hF = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[132])))
	hG = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[279])))
	bT = Fn2795(m, b+160, b+640, hE, hF, hG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[280]))) = bT
	if bT == 0 {
		goto a
	}
	v = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = hK
	lw = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[283])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = lw
	hL = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[2])))
	hM = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[141])))
	hN = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[284])))
	bU = Fn2795(m, b+152, b+640, hL, hM, hN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[285]))) = bU
	if bU == 0 {
		goto a
	}
	aq = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = hO
	lx = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = lx
	hP = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[2])))
	hQ = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[152])))
	hR = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[287])))
	bV = Fn2795(m, b+144, b+640, hP, hQ, hR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[288]))) = bV
	if bV == 0 {
		goto a
	}
	ar = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = hS
	ly = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[289])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ly
	hT = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[2])))
	hU = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[179])))
	hV = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[274])))
	bW = Fn2795(m, b+136, b+640, hT, hU, hV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[290]))) = bW
	if bW == 0 {
		goto a
	}
	w = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = hZ
	lz = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = lz
	h0 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[2])))
	h1 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[132])))
	h2 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[293])))
	bX = Fn2795(m, b+128, b+640, h0, h1, h2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[294]))) = bX
	if bX == 0 {
		goto a
	}
	q = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = h5
	h6 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = h7
	lA = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[296])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = lA
	h8 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[2])))
	h9 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[141])))
	ia = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[297])))
	bY = Fn2795(m, b+120, b+640, h8, h9, ia, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[298]))) = bY
	if bY == 0 {
		goto a
	}
	f = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = ij
	lB = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+668)) = base.I64_rotl(lB, int64(32))
	ik = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = il
	im = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = im
	in = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = in
	io = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = iq
	lC = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[307])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = lC
	ir = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[2])))
	is = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[308])))
	it = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[309])))
	bZ = Fn2795(m, b+112, b+640, ir, is, it, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[310]))) = bZ
	if bZ == 0 {
		goto a
	}
	x = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = iv
	iw = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = ix
	lD = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[311])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = lD
	iy = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[2])))
	iz = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[152])))
	iA = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[312])))
	b0 = Fn2795(m, b+104, b+640, iy, iz, iA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[313]))) = b0
	if b0 == 0 {
		goto a
	}
	as = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = iB
	lE = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[314])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = lE
	iC = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[2])))
	iD = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[179])))
	iE = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[315])))
	b1 = Fn2795(m, b+96, b+640, iC, iD, iE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[316]))) = b1
	if b1 == 0 {
		goto a
	}
	r = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = iH
	iI = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = iI
	lF = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[318])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = lG
	iJ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[2])))
	iK = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[132])))
	iL = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[320])))
	b2 = Fn2795(m, b+88, b+640, iJ, iK, iL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[321]))) = b2
	if b2 == 0 {
		goto a
	}
	s = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = iO
	iP = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = iP
	iQ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = iQ
	lH = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = lH
	iR = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[2])))
	iS = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[141])))
	iT = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[297])))
	b3 = Fn2795(m, b+80, b+640, iR, iS, iT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[323]))) = b3
	if b3 == 0 {
		goto a
	}
	e = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = iV
	iW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = iW
	lI = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(a, uint32(b)+652)) = lI
	iX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = iX
	iY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = iY
	iZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = iZ
	lJ = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[326])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = lJ
	i0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = i0
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = b5
	i1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = i3
	i4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = i4
	i5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = i5
	i6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = i8
	i9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = i9
	lK = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[333])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = lK
	ja = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = ja
	jb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = jb
	jc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = jd
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = b6
	je = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[338])))
	jf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[308])))
	jg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[2])))
	lL = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = lL
	b7 = Fn2795(m, b+72, b+640, jg, jf, je, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[340]))) = b7
	if b7 == 0 {
		goto a
	}
	J = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = jj
	lM = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[342])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = lM
	jk = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[2])))
	jl = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[152])))
	jm = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[343])))
	b8 = Fn2795(m, b+64, b+640, jk, jl, jm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[344]))) = b8
	if b8 == 0 {
		goto a
	}
	at = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = jn
	lN = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = lN
	jo = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[2])))
	jp = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[179])))
	jq = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[346])))
	b9 = Fn2795(m, b+56, b+640, jo, jp, jq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[347]))) = b9
	if b9 == 0 {
		goto a
	}
	d = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = jr
	js = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = js
	jt = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = jt
	ju = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = ju
	jv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = jv
	jw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = jw
	jx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = jz
	jA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = jA
	jB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = jB
	jC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = jC
	jD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = jD
	jE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = jE
	ca = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = cb
	aI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = aI
	jF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = jF
	jG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = jG
	jH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = jI
	cc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+756)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = cf
	jJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+772)) = jJ
	jK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+776)) = jK
	jL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+784)) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+788)) = jN
	jO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+792)) = jO
	cg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+800)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+796)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+808)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+804)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+812)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+824)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+832)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+828)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+840)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+836)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+852)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+848)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+844)) = cm
	jP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[364])))
	jQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[132])))
	jR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[2])))
	lO = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[365])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = lO
	cn = Fn2795(m, b+48, b+640, jR, jQ, jP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[366]))) = cn
	if cn == 0 {
		goto a
	}
	R = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = jS
	jT = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = jT
	lP = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[367])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = lP
	jU = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[2])))
	jV = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[141])))
	jW = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[368])))
	co = Fn2795(m, b+40, b+640, jU, jV, jW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[369]))) = co
	if co == 0 {
		goto a
	}
	au = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = jX
	lQ = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[370])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = lQ
	jY = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[2])))
	jZ = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[152])))
	j0 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[371])))
	cp = Fn2795(m, b+32, b+640, jY, jZ, j0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[372]))) = cp
	if cp == 0 {
		goto a
	}
	av = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = j1
	lR = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[373])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = lR
	j2 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[2])))
	j3 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[156])))
	j4 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[374])))
	cq = Fn2795(m, b+24, b+640, j2, j3, j4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[375]))) = cq
	if cq == 0 {
		goto a
	}
	aw = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = j5
	lS = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[376])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = lS
	j6 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[2])))
	j7 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[179])))
	j8 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[377])))
	cr = Fn2795(m, b+16, b+640, j6, j7, j8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[378]))) = cr
	if cr == 0 {
		goto a
	}
	n = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = j9
	ka = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = ka
	kb = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = kb
	kc = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = kc
	kd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = kd
	ke = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = ke
	kf = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = kf
	kg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = kg
	kh = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[2])))
	ki = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[381])))
	kj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[382])))
	lT = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[383])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = lT
	cs = Fn2795(m, b+8, b+640, kh, ki, kj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[384]))) = cs
	if cs == 0 {
		goto a
	}
	j = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = kk
	kl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = kl
	km = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = km
	kn = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = kn
	ko = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = ko
	kp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = kp
	kq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = kq
	kr = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = kr
	ks = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = ks
	kt = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = kt
	lU = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[391])))
	*(*int64)(unsafe.Add(a, uint32(b))) = lU
	ku = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[2])))
	kv = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[392])))
	kw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[393])))
	ct = Fn2795(m, b, b+640, ku, kv, kw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[394]))) = ct
	if ct == 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cu {
		ax = 0
		goto b
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cv
	aJ = 0
	if cv == aJ {
		cy = aJ
		goto c
	}
	ax = aJ
b:
	m.G0 = b + 864
	return ax
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ax = cy
	goto b
a:
	cw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cw {
		ax = aL
		goto b
	}
	aK = -1
	cx = cw + aK
	*(*int32)(unsafe.Add(a, uint32(c))) = cx
	if cx != 0 {
		ax = aK
		goto b
	}
	cy = aK
	goto c
}
func Fn3165(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a5, hN, b, cz, bS, bT, cA, bU, cB, bV, cC, hO, hP, cD, hQ, cE int32
	var hR, cF, bW, cG, hS, cH, hT, cI, bX, hU, a6, hV, hW, hX, a7, cJ int32
	var cK, a8, cL, cM, a9, cN, bY, bZ, b0, cO, hY, cP, hZ, cQ, b1, h0 int32
	var cR, h1, cS, am, L, c, b2, h2, cT, h3, cU, h4, an, h5, cV, cW int32
	var cX, h6, h7, h8, ba, cY, cZ, bb, c0, c1, c2, h9, w, bc, ia, c3 int32
	var c4, Y, ib, c5, c6, ic, id, c7, e, ie, c8, c9, Z, da, db, dc int32
	var bd, ig, aa, dd, ih, be, b3, de, df, dg, dh, aG, ao, di, dj, dk int32
	var aH, dl, dm, dn, do, dp, dq, dr, ds, dt, du, aI, ii, b4, ab, ij int32
	var dv, b5, dw, b6, dx, ik, bf, i, j, il, dy, im, dz, in, io, n int32
	var ip, iq, ir, is, dA, dB, it, iu, b7, dC, dD, aJ, b8, dE, dF, dG int32
	var dH, dI, b9, iv, iw, x, dJ, dK, dL, dM, ix, iy, iz, iA, bg, dN int32
	var dO, dP, dQ, aK, bh, iB, iC, aL, dR, dS, iD, iE, iF, iG, dT, dU int32
	var dV, dW, ca, iH, iI, y, dX, dY, dZ, d0, iJ, iK, iL, iM, bi, d1 int32
	var d2, d3, d4, d5, bj, aM, iN, iO, aN, d6, d7, iP, d8, d9, iQ, iR int32
	var z, ea, eb, ec, iS, iT, iU, iV, ed, ee, ef, eg, eh, iW, ei, iX int32
	var ej, iY, iZ, o, ek, el, em, i0, i1, bk, en, cb, eo, ep, eq, er int32
	var es, i2, et, i3, eu, i4, i5, p, i6, i7, i8, i9, ev, cc, ew, ex int32
	var ey, ez, eA, ja, jb, A, eB, eC, eD, jc, jd, je, jf, eE, eF, eG int32
	var eH, N, bl, jg, jh, aO, eI, eJ, eK, ji, jj, eL, cd, jk, jl, jm int32
	var jn, aP, eM, ce, cf, eN, eO, eP, eQ, jo, cg, jp, aQ, eR, eS, jq int32
	var jr, js, eT, ch, O, jt, ju, ap, aq, eU, eV, ci, cj, eW, eX, P int32
	var bm, ac, bn, eY, ar, eZ, e0, ck, e1, e2, e3, e4, h, cl, e5, e6 int32
	var cm, jv, bo, k, e7, e8, jw, jx, B, e9, fa, jy, jz, jA, jB, fb int32
	var fc, fd, fe, ff, jC, cn, jD, aR, fg, fh, jE, jF, jG, fi, fj, E int32
	var jH, jI, co, cp, fk, fl, fm, fn, aS, fo, as, fp, fq, ad, fr, fs int32
	var ft, fu, d, aT, bp, bq, br, fv, fw, fx, fy, fz, fA, jJ, aU, jK int32
	var fB, jL, jM, jN, jO, jP, cq, fC, cr, jQ, jR, at, jS, fD, fE, fF int32
	var fG, jT, fH, jU, fI, jV, jW, q, fJ, fK, fL, jX, jY, bs, fM, cs int32
	var fN, fO, fP, fQ, fR, jZ, fS, j0, fT, j1, j2, r, fU, j3, j4, j5 int32
	var j6, fV, fW, fX, fY, fZ, f0, f1, j7, j8, C, f2, f3, j9, ka, kb int32
	var kc, f4, f5, f6, f7, ct, kd, ke, au, kf, f8, f9, ga, gb, gc, gd int32
	var cu, cv, av, aV, aW, ge, bt, bu, bv, gf, bw, bx, by, bz, gg, bA int32
	var bB, bC, bD, kg, Q, ae, bE, gh, gi, aX, aY, gj, cw, kh, ki, R int32
	var gk, gl, gm, kj, gn, kk, gp, kl, km, l, gq, gr, kn, ko, aZ, gs int32
	var cx, gt, gu, gv, gw, gx, gy, gz, gA, bF, gB, gC, gD, gE, gF, gG int32
	var kp, gH, kq, gI, kr, ks, kt, gJ, ku, kv, kw, kx, aw, gK, gL, gM int32
	var gN, ky, f, g, gO, af, ag, gP, kz, F, ax, ay, az, aA, gQ, gR int32
	var bG, bH, bI, bJ, kA, S, T, U, V, W, gS, gT, gU, s, t, u int32
	var aB, gV, G, aC, aD, aE, kB, gW, kC, kD, kE, gX, kF, kG, kH, kI int32
	var v, gY, gZ, g0, g1, kJ, kK, kL, kM, kN, cy, g2, g3, kO, bK, ah int32
	var g4, bL, g5, g6, g7, g8, g9, ha, H, I, J, K, bM, hb, hc, X int32
	var aF, a0, a1, a2, bN, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn int32
	var ho, hp, hq, bO, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, ai, D int32
	var aj, ak, al, hB, hC, hD, hE, hF, hG, bP, hH, hI, bQ, hJ, hK, bR int32
	var hL, hM, a3, a4 int32
	var kP, kQ int64
	var kR, kS float64
	_, _, _ = hX, h5, h8
	a5 = 0
	hN = m.G0
	b = hN - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	cz = m.G1
	kP = *(*int64)(unsafe.Add(a, uint32(cz)+uint32(_consts[395])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(cz)+uint32(_consts[396])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kQ
	if l3 == a5 {
		goto aa
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bS < 0 {
		goto p
	}
	if bS == 0 {
		goto aa
	}
	switch l2 {
	case 0:
		goto ab
	case 1:
		goto ac
	case 2:
		goto ad
	case 3:
		goto bi
	default:
	}
bj:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = an + 9686
	h5 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto bk
	}
	cV = an + 4790
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cV
	if l2 < 1 {
		goto bm
	}
	cW = 3
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cW
	if l2 < 1 {
		goto bo
	}
	cX = an + 20997
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cX
	h6 = m.G15
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h8 = m.Env.PyErr_Format(m, h7, an+99579, b)
	a = m.M
i:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ba == 0 {
		goto q
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cY {
		goto q
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = cZ
	if cZ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
q:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bb == 0 {
		goto r
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < c0 {
		goto r
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = c1
	if c1 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
r:
	c2 = m.G1
	Fn3082(m, c2+9674, 177, c2+2307)
	a = m.M
	a3 = 0
	a4 = b
j:
	m.G0 = a4 + 112
	return a3
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	if w != 0 {
		goto bq
	}
	bc = 0
	X = bc
	aF = b
	a0 = bc
	a1 = bc
	a2 = bc
k:
	bN = *(*int32)(unsafe.Add(a, uint32(aF)+104))
	if bN == 0 {
		goto s
	}
	hd = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hd {
		goto s
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = he
	if he != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
s:
	if X == 0 {
		goto t
	}
	hf = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hf {
		goto t
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hg
	if hg != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
t:
	hh = m.G1
	Fn3082(m, hh+9674, 191, hh+2307)
	a = m.M
	ai = 0
	D = aF
	aj = a0
	ak = a1
	al = a2
u:
	if ak == 0 {
		goto v
	}
	hB = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hB {
		goto v
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hC
	if hC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
v:
	if al == 0 {
		goto w
	}
	hD = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hD {
		goto w
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hE
	if hE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
w:
	if aj == 0 {
		goto x
	}
	hF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hF {
		goto x
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hG
	if hG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
x:
	bP = *(*int32)(unsafe.Add(a, uint32(D)+88))
	if bP == 0 {
		goto y
	}
	hH = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hH {
		goto y
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = hI
	if hI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
y:
	bQ = *(*int32)(unsafe.Add(a, uint32(D)+92))
	if bQ == 0 {
		goto z
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hJ {
		goto z
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hK
	if hK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
z:
	bR = *(*int32)(unsafe.Add(a, uint32(D)+96))
	if bR == 0 {
		a3 = ai
		a4 = D
		goto j
	}
	hL = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hL {
		a3 = ai
		a4 = D
		goto j
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hM
	if hM != 0 {
		a3 = ai
		a4 = D
		goto j
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	a3 = ai
	a4 = D
	goto j
br:
	h9 = m.Env.PyObject_GetAttr(m, c, cT)
	a = m.M
	w = h9
	goto ae
l:
	c = *(*int32)(unsafe.Add(a, uint32(b)+88))
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b2
	h2 = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[397])))
	h3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(h3)+72))
	if cU == b2 {
		goto br
	}
	h4 = m.T0[cU].(func(*base.Module, int32, int32) int32)(m, c, cT)
	a = m.M
	w = h4
	goto ae
aa:
	switch l2 + -1 {
	case 0:
		bY = a5
		bZ = 0
		goto af
	case 1:
		cM = a5
		goto ag
	case 2:
		goto bs
	default:
		goto bj
	}
p:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a7 == 0 {
		goto i
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cJ {
		goto i
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = cK
	if cK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	goto i
ab:
	hO = m.G1
	hP = Fn3137(m, l3, l1+l2<<2, b+64, b+88, l2, bS, hO+9686)
	a = m.M
	if hP < 0 {
		goto p
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cD != 0 {
		bW = cD
		goto bt
	}
	hQ = m.G9
	cE = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if 1073741823 < cE {
		goto bu
	}
	hR = m.G9
	*(*int32)(unsafe.Add(a, uint32(hR))) = cE + 1
bu:
	cF = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cF
	bW = cF
bt:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cG != 0 {
		bX = cG
		goto bv
	}
	hS = m.G5
	cH = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741823 < cH {
		goto bw
	}
	hT = m.G5
	*(*int32)(unsafe.Add(a, uint32(hT))) = cH + 1
bw:
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cI
	bX = cI
bv:
	if l2 != 0 {
		am = bX
		L = bW
		goto l
	}
	hU = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if hU != 0 {
		am = bX
		L = bW
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	a6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a6 + 9686
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a6 + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a6 + 100125
	hV = m.G15
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = m.Env.PyErr_Format(m, hW, a6+99579, b+32)
	a = m.M
	goto p
ac:
	bV = *(*int32)(unsafe.Add(a, uint32(l1)))
	cC = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < cC {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = cC + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bV
	goto ab
ad:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < cB {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = cB + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bU
	goto ac
bi:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < cA {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = cA + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bT
	goto ad
af:
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cO = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < cO {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = cO + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b0
	if bZ != 0 {
		b1 = bZ
		goto bB
	}
	hY = m.G9
	cP = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < cP {
		goto bC
	}
	hZ = m.G9
	*(*int32)(unsafe.Add(a, uint32(hZ))) = cP + 1
bC:
	cQ = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cQ
	b1 = cQ
bB:
	if bY != 0 {
		am = bY
		L = b1
		goto l
	}
	h0 = m.G5
	cR = *(*int32)(unsafe.Add(a, uint32(h0)))
	if 1073741823 < cR {
		goto bD
	}
	h1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(h1))) = cR + 1
bD:
	cS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cS
	am = cS
	L = b1
	goto l
ag:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cN {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cN + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a9
	bY = cM
	bZ = a9
	goto af
bs:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cL {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cL + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a8
	cM = a8
	goto ag
bk:
	cV = an + 5543
	goto bl
bm:
	cW = 1
	goto bn
bo:
	cX = an + 100125
	goto bp
bG:
	if G == 0 {
		goto A
	}
	hi = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hi {
		goto A
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hj
	if hj != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
A:
	hk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hk
	if aC == hk {
		goto B
	}
	hl = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < hl {
		goto B
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = hm
	if hm != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
B:
	hn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hn
	if aD == hn {
		goto C
	}
	ho = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ho {
		goto C
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = hp
	if hp != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
C:
	hq = *(*int32)(unsafe.Add(a, uint32(aI)+92))
	bO = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = bf
	hr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hr
	if bO == hr {
		goto D
	}
	hs = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hs {
		goto D
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = ht
	if ht != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
D:
	if i == 0 {
		goto E
	}
	hu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hu {
		goto E
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hv
	if hv != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	if j == 0 {
		goto F
	}
	hw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hw {
		goto F
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hx
	if hx != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	hy = m.G5
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < hz {
		ai = hy
		D = b
		aj = s
		ak = t
		al = u
		goto u
	}
	hA = m.G5
	*(*int32)(unsafe.Add(a, uint32(hA))) = hz + 1
	ai = hA
	D = b
	aj = s
	ak = t
	al = u
	goto u
bq:
	ia = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[398])))
	Y = m.Env.X_PyType_Lookup(m, c3, c4)
	a = m.M
	if Y == 0 {
		goto bH
	}
	ib = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(ib)+136))
	if c5 != 0 {
		goto bI
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c6 {
		e = Y
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = c6 + 1
	e = Y
ah:
	ie = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[399])))
	Z = m.Env.X_PyType_Lookup(m, c8, c9)
	a = m.M
	if Z == 0 {
		goto bJ
	}
	da = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	db = *(*int32)(unsafe.Add(a, uint32(da)+136))
	if db != 0 {
		goto bK
	}
	dc = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dc {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = dc + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Z
	aa = Z
	dd = da
bM:
	ih = m.G23
	if dd == ih {
		goto bN
	}
	aG = aa
	ao = 0
	di = b + 68
	dj = -2147483648
bO:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dk
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	aH = Fn3096(m, aG, di, dj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aH
	if ao == dk {
		goto G
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dl {
		goto G
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dm
	if dm != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
G:
	dn = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dn {
		goto ai
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = do
	if do != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ai:
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dp
	if aH == dp {
		goto H
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dq {
		goto aj
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dr
	if dr != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	ds = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ds {
		goto ak
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dt
	if dt != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ak:
	du = b + 68
	aI = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ii = *(*int32)(unsafe.Add(a, uint32(aI)+92))
	b4 = ii
bP:
	ab = *(*int32)(unsafe.Add(a, uint32(b4)))
	if ab == 0 {
		goto bQ
	}
	ij = m.G5
	if ab != ij {
		goto bR
	}
bQ:
	dv = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	if dv != 0 {
		b4 = dv
		goto bP
	}
	b5 = 0
	bf = b5
	i = b5
	j = b5
bS:
	il = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[400])))
	im = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(im)+72))
	if dz == 0 {
		goto bT
	}
	in = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, c, dy)
	a = m.M
	n = in
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n
	if n != 0 {
		goto bV
	}
	f = 0
	g = 192
a:
	gO = 0
	bG = gO
	bH = f
	bI = gO
	bJ = g
I:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	kA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	S = kA
	T = bG
	U = bH
	V = bI
	W = bJ
m:
	gS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gS
	if S == gS {
		s = T
		t = U
		u = V
		aB = W
		goto e
	}
	gT = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gT {
		s = T
		t = U
		u = V
		aB = W
		goto e
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gU
	if gU != 0 {
		s = T
		t = U
		u = V
		aB = W
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	s = T
	t = U
	u = V
	aB = W
e:
	gV = m.G1
	Fn3082(m, gV+9674, aB, gV+2307)
	a = m.M
	Fn3083(m, aI, b+100, b+104, b+108)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	aC = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aD
	aE = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if aE == 0 {
		ah = G
		goto J
	}
	kB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gW = *(*int32)(unsafe.Add(a, uint32(kB)+64))
	if gW != 0 {
		goto bW
	}
	kC = m.Env.PyObject_Call(m, e, aE, int32(0))
	a = m.M
	v = kC
al:
	gY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gY {
		goto am
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gZ
	if gZ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
am:
	g0 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < g0 {
		goto an
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = g1
	if g1 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
an:
	if v == 0 {
		ah = G
		goto J
	}
	kJ = m.G9
	if v == kJ {
		goto ao
	}
	kK = m.G10
	if v == kK {
		goto ao
	}
	kL = m.G5
	if v != kL {
		goto bX
	}
ao:
	kM = m.G9
	cy = base.B2i32(v == kM)
bY:
	g2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < g2 {
		goto ap
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = g3
	if g3 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ap:
	if cy < 0 {
		ah = G
		goto J
	}
	if cy != 0 {
		goto bG
	}
	kO = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn3135(m, kO, G, aC, aD)
	a = m.M
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bK
	ah = bK
J:
	g4 = *(*int32)(unsafe.Add(a, uint32(aI)+92))
	bL = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = bf
	if bL == 0 {
		goto K
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < g5 {
		goto K
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = g6
	if g6 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
K:
	if i == 0 {
		goto L
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < g7 {
		goto L
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = g8
	if g8 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	if j == 0 {
		H = ah
		I = s
		J = t
		K = u
		goto f
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < g9 {
		H = ah
		I = s
		J = t
		K = u
		goto f
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ha
	if ha != 0 {
		H = ah
		I = s
		J = t
		K = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	H = ah
	I = s
	J = t
	K = u
f:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bM == 0 {
		X = H
		aF = b
		a0 = I
		a1 = J
		a2 = K
		goto k
	}
	hb = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hb {
		X = H
		aF = b
		a0 = I
		a1 = J
		a2 = K
		goto k
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hc
	if hc != 0 {
		X = H
		aF = b
		a0 = I
		a1 = J
		a2 = K
		goto k
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	X = H
	aF = b
	a0 = I
	a1 = J
	a2 = K
	goto k
d:
	if F == 0 {
		goto M
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gQ {
		goto M
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gR
	if gR != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
M:
	bG = ax
	bH = ay
	bI = aA
	bJ = az
	goto I
b:
	gP = 0
	kz = *(*int32)(unsafe.Add(a, uint32(b)+108))
	F = kz
	ax = af
	ay = gP
	az = ag
	aA = gP
	goto d
aq:
	dF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dF {
		goto ar
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dG
	if dG != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ar:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dH
	if dE == dH {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	dI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dI {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dI + 1
bZ:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b9
	iv = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	x = m.Env.PyObject_VectorcallMethod(m, iw, b+64, int32(-2147483647), b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	dJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dJ {
		goto at
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dK
	if dK != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
at:
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dL
	dM = 192
	if x == dL {
		af = b9
		ag = dM
		goto b
	}
	ix = m.G9
	if x == ix {
		goto au
	}
	iy = m.G10
	if x == iy {
		goto au
	}
	iz = m.G5
	if x != iz {
		goto b0
	}
au:
	iA = m.G9
	dO = base.B2i32(x == iA)
b1:
	dP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dP {
		goto av
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dQ
	if dQ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
av:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aK
	if dO != 0 {
		goto as
	}
	bh = 193
	iB = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[402])))
	aL = Fn3091(m, iC)
	a = m.M
	if aL == 0 {
		f = aK
		g = bh
		goto a
	}
	Fn3145(m, aL)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dR {
		f = aK
		g = bh
		goto a
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dS
	if dS != 0 {
		f = aK
		g = bh
		goto a
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	f = aK
	g = bh
	goto a
g:
	b8 = 0
	H = aJ
	I = b8
	J = b8
	K = b8
	goto f
bI:
	c7 = m.T0[c5].(func(*base.Module, int32, int32, int32) int32)(m, Y, w, c3)
	a = m.M
	if c7 != 0 {
		e = c7
		goto ah
	}
	aJ = 0
	goto g
bH:
	ic = m.G4
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	m.Env.PyErr_SetObject(m, id, c4)
	a = m.M
	aJ = 0
	goto g
H:
	b7 = 0
	dC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dC {
		aJ = b7
		goto g
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dD
	if dD != 0 {
		aJ = b7
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aJ = b7
	goto g
bJ:
	it = m.G4
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	m.Env.PyErr_SetObject(m, iu, c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	goto H
bK:
	bd = m.T0[db].(func(*base.Module, int32, int32, int32) int32)(m, Z, w, c8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bd
	if bd == 0 {
		goto H
	}
	ig = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	aa = bd
	dd = ig
	goto bM
bN:
	be = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	de = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < de {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = de + 1
b2:
	df = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < df {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = df + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = be
	dg = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dg {
		goto aw
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dh
	if dh != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aw:
	aG = be
	ao = b3
	di = b + 64
	dj = 1
	goto bO
bR:
	dw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dw {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dw + 1
b4:
	b6 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < dx {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = dx + 1
b5:
	ik = m.Env.PyException_GetTraceback(m, ab)
	a = m.M
	bf = ab
	i = b6
	j = ik
	goto bS
bT:
	io = m.Env.PyObject_GetAttr(m, c, dy)
	a = m.M
	n = io
	goto bU
bV:
	ip = m.G9
	if n == ip {
		goto ax
	}
	iq = m.G10
	if n == iq {
		goto ax
	}
	ir = m.G5
	if n != ir {
		goto b6
	}
ax:
	is = m.G9
	dE = base.B2i32(n == is)
	goto aq
b6:
	dA = 0
	dB = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if dA <= dB {
		dE = dB
		goto aq
	}
	af = dA
	ag = 192
	goto b
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	gj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gj {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gj + 1
b7:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cw
	kh = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	R = m.Env.PyObject_VectorcallMethod(m, ki, b+64, int32(-2147483647), cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = R
	gk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gk {
		goto az
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gl
	if gl != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if R != 0 {
		goto b8
	}
	bG = cw
	bH = aX
	bI = aY
	bJ = 213
	goto I
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	aX = gh
	aY = gi
	goto ay
c:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bE
	F = Q
	ax = 0
	ay = bE
	az = ae
	aA = bE
	goto d
n:
	kg = *(*int32)(unsafe.Add(a, uint32(b)+108))
	F = kg
	ax = bA
	ay = bB
	az = bC
	aA = bD
	goto d
as:
	iD = m.G9
	if L == iD {
		goto aB
	}
	iE = m.G10
	if L == iE {
		goto aB
	}
	iF = m.G5
	if L != iF {
		goto b9
	}
aB:
	iG = m.G9
	dV = base.B2i32(L == iG)
ca:
	if dV != 0 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	dW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dW {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dW + 1
cc:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ca
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	y = m.Env.PyObject_VectorcallMethod(m, iI, b+64, int32(-2147483647), ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	dX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dX {
		goto aC
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dY
	if dY != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aC:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dZ
	d0 = 195
	if y == dZ {
		af = ca
		ag = d0
		goto b
	}
	iJ = m.G9
	if y == iJ {
		goto aD
	}
	iK = m.G10
	if y == iK {
		goto aD
	}
	iL = m.G5
	if y != iL {
		goto cd
	}
aD:
	iM = m.G9
	d2 = base.B2i32(y == iM)
ce:
	d3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d3 {
		goto aE
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d4
	if d4 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aE:
	d5 = 0
	if d2 != 0 {
		aX = d5
		aY = d5
		goto ay
	}
	bj = 196
	aM = 0
	iN = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[404])))
	aN = Fn3091(m, iO)
	a = m.M
	if aN == aM {
		f = aM
		g = bj
		goto a
	}
	Fn3145(m, aN)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d6 {
		f = aM
		g = bj
		goto a
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = d7
	if d7 != 0 {
		f = aM
		g = bj
		goto a
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	f = aM
	g = bj
	goto a
b0:
	bg = 0
	dN = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if dN < bg {
		bA = bg
		bB = bg
		bC = dM
		bD = bg
		goto n
	}
	dO = dN
	goto b1
b9:
	dT = 0
	dU = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	if dT <= dU {
		dV = dU
		goto ca
	}
	af = dT
	ag = 194
	goto b
cb:
	iP = m.G5
	if am != iP {
		goto cf
	}
aF:
	d8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d8 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d8 + 1
cg:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d9
	iQ = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	z = m.Env.PyObject_VectorcallMethod(m, iR, b+64, int32(-2147483647), d9)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ea {
		goto aG
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eb
	if eb != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aG:
	ec = 198
	if z != 0 {
		goto ch
	}
	Q = 0
	ae = ec
	goto c
cd:
	bi = 0
	d1 = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if d1 < bi {
		bA = bi
		bB = bi
		bC = d0
		bD = bi
		goto n
	}
	d2 = d1
	goto ce
cf:
	eK = 0
	ji = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[405])))
	eL = Fn3144(m, am, jj)
	a = m.M
	if eK <= eL {
		goto ci
	}
	af = eK
	ag = 202
	goto b
cj:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N
	bl = 201
	jg = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[402])))
	aO = Fn3091(m, jh)
	a = m.M
	if aO == N {
		f = N
		g = bl
		goto a
	}
	Fn3145(m, aO)
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eI {
		f = N
		g = bl
		goto a
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eJ
	if eJ != 0 {
		f = N
		g = bl
		goto a
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	f = N
	g = bl
	goto a
ch:
	iS = m.G9
	if z == iS {
		goto aH
	}
	iT = m.G10
	if z == iT {
		goto aH
	}
	iU = m.G5
	if z != iU {
		goto ck
	}
aH:
	iV = m.G9
	ee = base.B2i32(z == iV)
cl:
	ef = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ef {
		goto aI
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eg
	if eg != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aI:
	if ee == 0 {
		goto cm
	}
	eh = 0
	gh = eh
	gi = eh
	goto aA
ck:
	ed = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if ed < 0 {
		Q = z
		ae = ec
		goto c
	}
	ee = ed
	goto cl
cm:
	iW = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[397])))
	iX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(iX)+72))
	if ej == 0 {
		goto cn
	}
	iY = m.T0[ej].(func(*base.Module, int32, int32) int32)(m, c, ei)
	a = m.M
	o = iY
co:
	ek = 199
	if o != 0 {
		goto cp
	}
	Q = 0
	ae = ek
	goto c
cn:
	iZ = m.Env.PyObject_GetAttr(m, c, ei)
	a = m.M
	o = iZ
	goto co
cp:
	el = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < el {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = el + 1
cq:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = em
	i0 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	bk = m.Env.PyObject_VectorcallMethod(m, i1, b+64, int32(-2147483647), em)
	a = m.M
	en = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < en {
		goto N
	}
	cb = en + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cb
	if cb != 0 {
		ep = cb
		goto cr
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	eo = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eo {
		goto N
	}
	ep = eo
cr:
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eq
	if eq != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
N:
	if bk == 0 {
		Q = 0
		ae = ek
		goto c
	}
	er = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < er {
		goto aJ
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = es
	if es != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aJ:
	i2 = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[400])))
	i3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(i3)+72))
	if eu == 0 {
		goto cs
	}
	i4 = m.T0[eu].(func(*base.Module, int32, int32) int32)(m, c, et)
	a = m.M
	p = i4
ct:
	if p == 0 {
		goto cu
	}
	i6 = m.G9
	if p == i6 {
		goto aK
	}
	i7 = m.G10
	if p == i7 {
		goto aK
	}
	i8 = m.G5
	if p != i8 {
		goto cv
	}
aK:
	i9 = m.G9
	ew = base.B2i32(p == i9)
cw:
	ex = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ex {
		goto aL
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ey
	if ey != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aL:
	if ew == 0 {
		goto aF
	}
	ez = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ez {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ez + 1
cx:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eA
	ja = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	A = m.Env.PyObject_VectorcallMethod(m, jb, b+64, int32(-2147483647), eA)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eB {
		goto aM
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eC
	if eC != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aM:
	eD = 200
	if A != 0 {
		goto cy
	}
	Q = 0
	ae = eD
	goto c
cs:
	i5 = m.Env.PyObject_GetAttr(m, c, et)
	a = m.M
	p = i5
	goto ct
cu:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cc
	f = cc
	g = 200
	goto a
cv:
	ev = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= ev {
		ew = ev
		goto cw
	}
	Q = p
	ae = 200
	goto c
cy:
	jc = m.G9
	if A == jc {
		goto aN
	}
	jd = m.G10
	if A == jd {
		goto aN
	}
	je = m.G5
	if A != je {
		goto cz
	}
aN:
	jf = m.G9
	eF = base.B2i32(A == jf)
cA:
	eG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eG {
		goto aO
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eH
	if eH != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aO:
	if eF != 0 {
		goto aF
	}
	goto cj
cz:
	eE = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if eE < 0 {
		Q = A
		ae = eD
		goto c
	}
	eF = eE
	goto cA
ci:
	if eL == 0 {
		goto cB
	}
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cd
	jk = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jl
	jm = m.G26
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	aP = Fn3096(m, jn, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cd
	if aP != 0 {
		goto cC
	}
	eM = 0
	s = eM
	t = cd
	u = eM
	aB = 203
	goto e
cB:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eP
	eQ = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[408])))
	cg = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[409])))
	jp = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, jo, cg, jp)
	a = m.M
	if aQ == eP {
		goto cD
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eR {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eR + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aQ
	O = aQ
cF:
	jt = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ju = m.G23
	if jt == ju {
		goto cG
	}
	P = 0
	bm = -2147483648
	ac = O
	bn = du
O:
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eY
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	ar = Fn3096(m, ac, bn, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ar
	if P == eY {
		goto P
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eZ {
		goto P
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = e0
	if e0 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
P:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ck
	e1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < e1 {
		goto aP
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = e2
	if e2 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aP:
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e3
	e4 = 205
	if ar == e3 {
		af = ck
		ag = e4
		goto b
	}
	h = Fn3158(m, ar, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	cl = 0
	if h == cl {
		bA = ck
		bB = cl
		bC = e4
		bD = cl
		goto n
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < e5 {
		goto aQ
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = e6
	if e6 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aQ:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cm
	jv = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bo = jv
	k = cm
aR:
	e7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e7 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e7 + 1
cH:
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e8
	jw = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	B = m.Env.PyObject_VectorcallMethod(m, jx, b+64, int32(-2147483647), e8)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e9 {
		goto aS
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fa
	if fa != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aS:
	if B != 0 {
		goto cI
	}
	bt = bo
	bu = k
	bv = 206
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bt
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gf
	bG = gf
	bH = h
	bI = bu
	bJ = bv
	goto I
cC:
	Fn3145(m, aP)
	a = m.M
	ce = 203
	cf = 0
	eN = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eN {
		f = cf
		g = ce
		goto a
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eO
	if eO != 0 {
		f = cf
		g = ce
		goto a
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	f = cf
	g = ce
	goto a
o:
	gg = 0
	*(*int32)(unsafe.Add(a, uint32(bw))) = gg
	bA = gg
	bB = bx
	bC = by
	bD = bz
	goto n
cD:
	eS = m.Env.PyErr_Occurred(m)
	a = m.M
	if eS == 0 {
		goto aT
	}
	jq = m.G18
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	js = m.Env.PyErr_GivenExceptionMatches(m, eS, jr)
	a = m.M
	if js != 0 {
		goto cJ
	}
	eT = 0
	bw = b + 104
	bx = eT
	by = 205
	bz = eT
	goto o
aT:
	ch = Fn3101(m, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ch
	if ch != 0 {
		O = ch
		goto cF
	}
	af = 0
	ag = 205
	goto b
cJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aT
cG:
	ap = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(O)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eU {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = eU + 1
cK:
	eV = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eV {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = eV + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aq
	ci = 1
	cj = b + 64
	eW = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eW {
		P = ap
		bm = ci
		ac = aq
		bn = cj
		goto O
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eX
	if eX != 0 {
		P = ap
		bm = ci
		ac = aq
		bn = cj
		goto O
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	P = ap
	bm = ci
	ac = aq
	bn = cj
	goto O
h:
	ge = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ge
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = av
	S = av
	T = ge
	U = h
	V = aV
	W = aW
	goto m
aU:
	av = 0
	aV = k
	aW = 207
	goto h
R:
	bw = cu
	bx = h
	by = cv
	bz = d
	goto o
aV:
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
	cu = b + 100
	cv = gd
	goto R
cM:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ct
	kd = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[402])))
	au = Fn3091(m, ke)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = au
	if au != 0 {
		goto cN
	}
	kf = *(*int32)(unsafe.Add(a, uint32(b)+108))
	F = kf
	ax = ct
	ay = h
	az = 212
	aA = d
	goto d
cI:
	jy = m.G9
	if B == jy {
		goto aW
	}
	jz = m.G10
	if B == jz {
		goto aW
	}
	jA = m.G5
	if B != jA {
		goto cO
	}
aW:
	jB = m.G9
	fc = base.B2i32(B == jB)
cP:
	fd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fd {
		goto aX
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fe
	if fe != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aX:
	if fc != 0 {
		gh = h
		gi = k
		goto aA
	}
	ff = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[408])))
	cn = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[409])))
	jD = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, jC, cn, jD)
	a = m.M
	if aR == 0 {
		goto cQ
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fg {
		E = aR
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = fg + 1
	E = aR
aY:
	jH = *(*int32)(unsafe.Add(a, uint32(E)+4))
	jI = m.G23
	if jH == jI {
		goto cR
	}
	aS = E
	fo = -2147483648
	as = 0
	fp = du
cS:
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fq
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	ad = Fn3096(m, aS, fp, fo)
	a = m.M
	if as == fq {
		goto S
	}
	fr = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fr {
		goto S
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fs
	if fs != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
S:
	ft = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ft {
		goto aZ
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fu
	if fu != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aZ:
	if ad == 0 {
		goto aU
	}
	d = Fn3159(m, h, ad)
	a = m.M
	if d != 0 {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ad
	aT = 0
	bp = ad
	bq = 207
cU:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aT
	fv = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fv {
		S = aT
		T = br
		U = h
		V = k
		W = bq
		goto m
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fw
	if fw != 0 {
		S = aT
		T = br
		U = h
		V = k
		W = bq
		goto m
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	S = aT
	T = br
	U = h
	V = k
	W = bq
	goto m
cT:
	fx = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fx {
		goto a0
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fy
	if fy != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
a0:
	if k == 0 {
		goto T
	}
	fz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fz {
		goto T
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fA
	if fA != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	jJ = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[410])))
	jK = m.G5
	if aU == jK {
		goto a1
	}
	fB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jL = m.G34
	if fB != jL {
		goto cV
	}
	kR = *(*float64)(unsafe.Add(a, uint32(d)+8))
	kS = *(*float64)(unsafe.Add(a, uint32(aU)+8))
	if base.F64_le(kR, kS) != 0 {
		goto U
	}
cW:
	jT = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[397])))
	jU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(jU)+72))
	if fI == 0 {
		goto cX
	}
	jV = m.T0[fI].(func(*base.Module, int32, int32) int32)(m, c, fH)
	a = m.M
	q = jV
cY:
	fJ = 210
	fK = 0
	if q != 0 {
		goto cZ
	}
	bt = fK
	bu = d
	bv = fJ
	goto Q
cO:
	fb = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if 0 <= fb {
		fc = fb
		goto cP
	}
	aT = bo
	bp = B
	bq = 206
	goto cU
cQ:
	fh = m.Env.PyErr_Occurred(m)
	a = m.M
	if fh == 0 {
		goto a2
	}
	jE = m.G18
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	jG = m.Env.PyErr_GivenExceptionMatches(m, fh, jF)
	a = m.M
	if jG != 0 {
		goto c0
	}
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fi
	s = fi
	t = h
	u = k
	aB = 207
	goto e
a2:
	fj = Fn3101(m, cn)
	a = m.M
	if fj == 0 {
		goto aU
	}
	E = fj
	goto aY
c0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a2
cR:
	co = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fk = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < fk {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = fk + 1
c1:
	fl = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < fl {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = fl + 1
c2:
	fm = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fm {
		goto a3
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fn
	if fn != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a3:
	aS = co
	fo = 1
	as = cp
	fp = b + 64
	goto cS
U:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cr
	jQ = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[404])))
	at = Fn3091(m, jR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at
	if at != 0 {
		goto c3
	}
	jS = *(*int32)(unsafe.Add(a, uint32(b)+108))
	F = jS
	ax = cr
	ay = h
	az = 209
	aA = d
	goto d
a4:
	fC = 0
	if fC <= cq {
		goto c4
	}
	av = fC
	aV = d
	aW = 208
	goto h
a1:
	jO = m.Env.PyObject_RichCompare(m, d, aU, int32(1))
	a = m.M
	jP = Fn3143(m, jO)
	a = m.M
	cq = jP
	goto a4
cV:
	jM = m.G12
	if fB != jM {
		goto a1
	}
	if d == aU {
		goto U
	}
	jN = Fn3160(m, d, aU)
	a = m.M
	cq = jN
	goto a4
c4:
	if cq == 0 {
		goto cW
	}
	goto U
c3:
	Fn3145(m, at)
	a = m.M
	fD = b + 100
	fE = *(*int32)(unsafe.Add(a, uint32(at)))
	if !(fE <= 1073741823) {
		bw = fD
		bx = h
		by = 209
		bz = d
		goto o
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fF
	fG = 209
	if fF != 0 {
		cu = fD
		cv = fG
		goto R
	}
	gc = at
	gd = fG
	goto aV
cX:
	jW = m.Env.PyObject_GetAttr(m, c, fH)
	a = m.M
	q = jW
	goto cY
cZ:
	fL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fL {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = fL + 1
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	jX = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	bs = m.Env.PyObject_VectorcallMethod(m, jY, b+64, int32(-2147483646), int32(0))
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fM {
		goto V
	}
	cs = fM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cs
	if cs != 0 {
		fO = cs
		goto c6
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	fN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fN {
		goto V
	}
	fO = fN
c6:
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fP
	if fP != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
V:
	if bs == 0 {
		bt = fK
		bu = d
		bv = fJ
		goto Q
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fQ {
		goto a5
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fR
	if fR != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
a5:
	jZ = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[400])))
	j0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(j0)+72))
	if fT == 0 {
		goto c7
	}
	j1 = m.T0[fT].(func(*base.Module, int32, int32) int32)(m, c, fS)
	a = m.M
	r = j1
c8:
	fU = 211
	if r != 0 {
		goto c9
	}
	av = 0
	aV = d
	aW = fU
	goto h
c7:
	j2 = m.Env.PyObject_GetAttr(m, c, fS)
	a = m.M
	r = j2
	goto c8
c9:
	j3 = m.G9
	if r == j3 {
		goto a6
	}
	j4 = m.G10
	if r == j4 {
		goto a6
	}
	j5 = m.G5
	if r != j5 {
		goto da
	}
a6:
	j6 = m.G9
	fW = base.B2i32(r == j6)
db:
	fX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fX {
		goto a7
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fY
	if fY != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
a7:
	fZ = 0
	if fW == fZ {
		bo = fZ
		k = d
		goto aR
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f0 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f0 + 1
dc:
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f1
	j7 = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	C = m.Env.PyObject_VectorcallMethod(m, j8, b+64, int32(-2147483647), f1)
	a = m.M
	f2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f2 {
		goto a8
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f3
	if f3 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a8:
	if C != 0 {
		goto dd
	}
	bt = 0
	bu = d
	bv = 211
	goto Q
da:
	fV = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if 0 <= fV {
		fW = fV
		goto db
	}
	av = r
	aV = d
	aW = fU
	goto h
dd:
	j9 = m.G9
	if C == j9 {
		goto a9
	}
	ka = m.G10
	if C == ka {
		goto a9
	}
	kb = m.G5
	if C != kb {
		goto de
	}
a9:
	kc = m.G9
	f5 = base.B2i32(C == kc)
df:
	f6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < f6 {
		goto ba
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = f7
	if f7 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ba:
	if f5 != 0 {
		bo = 0
		k = d
		goto aR
	}
	goto cM
de:
	f4 = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if 0 <= f4 {
		f5 = f4
		goto df
	}
	av = C
	aV = d
	aW = 211
	goto h
cN:
	Fn3145(m, au)
	a = m.M
	f8 = b + 100
	f9 = *(*int32)(unsafe.Add(a, uint32(au)))
	if !(f9 <= 1073741823) {
		bw = f8
		bx = h
		by = 212
		bz = d
		goto o
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ga
	gb = 212
	if ga != 0 {
		cu = f8
		cv = gb
		goto R
	}
	gc = au
	gd = gb
	goto aV
b8:
	gm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gm
	kj = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[411])))
	kk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(kk)+72))
	if gp == gm {
		goto dg
	}
	kl = m.T0[gp].(func(*base.Module, int32, int32) int32)(m, c, gn)
	a = m.M
	l = kl
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	if l == 0 {
		goto bb
	}
	gq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gq {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = gq + 1
di:
	gr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gr
	kn = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[412])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	aZ = m.Env.PyObject_VectorcallMethod(m, ko, b+64, int32(-2147483647), gr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aZ
	gs = *(*int32)(unsafe.Add(a, uint32(l)))
	if gs < 1073741824 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
W:
	gw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gw
	if aZ == gw {
		goto bb
	}
	gx = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gx {
		goto bc
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gy
	if gy != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	gz = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gz {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = gz + 1
dk:
	gA = *(*int32)(unsafe.Add(a, uint32(aI)+92))
	bF = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = bf
	if bF == 0 {
		goto X
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gB {
		goto X
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gC
	if gC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
X:
	if i == 0 {
		goto Y
	}
	gD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gD {
		goto Y
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gE
	if gE != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Y:
	if j == 0 {
		goto Z
	}
	gF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gF {
		goto Z
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gG
	if gG != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Z:
	kp = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[413])))
	kq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(kq)+64))
	if gI != 0 {
		goto dl
	}
	kr = m.Env.PyObject_Call(m, e, gH, int32(0))
	a = m.M
	aw = kr
bd:
	gK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gK {
		goto be
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gL
	if gL != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
be:
	if aw != 0 {
		goto dm
	}
	H = 0
	I = R
	J = aX
	K = aY
	goto f
dg:
	km = m.Env.PyObject_GetAttr(m, c, gn)
	a = m.M
	l = km
	goto dh
bb:
	ky = *(*int32)(unsafe.Add(a, uint32(b)+108))
	F = ky
	ax = R
	ay = aX
	az = 214
	aA = aY
	goto d
dj:
	cx = gs + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cx
	if cx == 0 {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	gu = cx
do:
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gv
	if gv != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto W
dn:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	gt = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gt {
		goto W
	}
	gu = gt
	goto do
dl:
	ks = m.G1
	kt = m.Env.Py_EnterRecursiveCall(m, ks+10430)
	a = m.M
	if kt != 0 {
		goto bf
	}
	gJ = m.T0[gI].(func(*base.Module, int32, int32, int32) int32)(m, e, gH, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gJ != 0 {
		aw = gJ
		goto bd
	}
	ku = m.Env.PyErr_Occurred(m)
	a = m.M
	if ku != 0 {
		goto bf
	}
	kv = m.G1
	kw = m.G19
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	m.Env.PyErr_SetString(m, kx, kv+41256)
	a = m.M
bf:
	aw = 0
	goto bd
dm:
	gM = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gM {
		goto bg
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gN
	if gN != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bg:
	ai = R
	D = b
	aj = R
	ak = aX
	al = aY
	goto u
bW:
	kD = m.G1
	kE = m.Env.Py_EnterRecursiveCall(m, kD+10430)
	a = m.M
	if kE != 0 {
		goto bh
	}
	gX = m.T0[gW].(func(*base.Module, int32, int32, int32) int32)(m, e, aE, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gX != 0 {
		v = gX
		goto al
	}
	kF = m.Env.PyErr_Occurred(m)
	a = m.M
	if kF != 0 {
		goto bh
	}
	kG = m.G1
	kH = m.G19
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	m.Env.PyErr_SetString(m, kI, kG+41256)
	a = m.M
bh:
	v = 0
	goto al
bX:
	kN = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	cy = kN
	goto bY
}
func Fn4043(m *base.Module) int32 {
	a := m.M
	var bR, b, aA, c, aj, bS, bT, bU, bV, aB, O, bW, bX, bY, bZ, b0 int32
	var b1, aC, ak, b2, b3, b4, b5, aD, V, b6, b7, b8, b9, ca, aE, H int32
	var cb, cc, cd, ce, cf, cg, ch, aF, al, ci, cj, ck, cl, aG, W, cm int32
	var cn, co, cp, cq, aH, X, cr, cs, ct, cu, cv, aI, Y, cw, cx, cy int32
	var cz, cA, aJ, B, cB, cC, cD, cE, cF, cG, cH, aK, I, cI, cJ, cK int32
	var cL, cM, cN, cO, aL, am, cP, cQ, cR, cS, aM, an, cT, cU, cV, cW int32
	var aN, y, cX, cY, cZ, c0, c1, c2, c3, c4, c5, aO, Z, c6, c7, c8 int32
	var c9, da, aP, o, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, aQ int32
	var p, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, aR, s, dx, dy int32
	var dz, dA, dB, dC, dD, dE, dF, aS, z, dG, dH, dI, dJ, dK, dL, dM int32
	var dN, dO, aT, aa, dP, dQ, dR, dS, dT, aU, ao, dU, dV, dW, dX, aV int32
	var ap, dY, dZ, d0, d1, aW, k, d2, d3, d4, d5, d6, d7, d8, d9, ea int32
	var eb, ec, ed, ee, aX, A, ef, eg, eh, ei, aY, ej, ek, el, em, aZ int32
	var t, en, eo, ep, eq, er, es, et, eu, ev, ew, a0, ab, ex, ey, ez int32
	var eA, eB, a1, l, eC, eD, eE, a2, eF, aw, eG, eH, eI, eJ, eK, eL int32
	var eM, a3, P, eN, eO, eP, eQ, eR, eS, a4, u, eT, eU, eV, eW, eX int32
	var eY, eZ, e0, e1, e2, a5, ac, e3, a6, e4, e5, e6, a7, d, e7, e8 int32
	var e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo int32
	var fp, fq, fr, fs, a8, n, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC int32
	var fD, fE, a9, aq, fF, fG, fH, fI, ba, ar, fJ, fK, fL, fM, bb, j int32
	var fN, fO, fP, fQ, fR, bc, fS, fT, fU, fV, fW, fX, fY, bd, q, fZ int32
	var f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, be, i, ga, gb, gc, gd int32
	var ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, bf, v, gr, gs int32
	var gt, as, gu, gv, gw, gx, gy, gz, bg, ad, gA, gB, gC, gD, gE, bh int32
	var C, gF, gG, gH, gI, gJ, gK, gL, gM, bi, ae, gN, gO, gP, gQ, gR int32
	var bj, Q, gS, gT, gU, gV, gW, gX, bk, R, gY, gZ, g0, g1, g2, g3 int32
	var bl, S, g4, g5, g6, g7, g8, g9, bm, f, ha, hb, hc, hd, he, hf int32
	var hg, hh, hi, hj, hk, hl, hm, hn, bn, ho, hp, hq, hr, hs, bo, e int32
	var ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI int32
	var hJ, hK, hL, hM, hN, hO, bp, T, hP, hQ, hR, hS, hT, hU, bq, D int32
	var hV, hW, hX, hY, hZ, h0, h1, h2, br, at, h3, h4, h5, h6, bs, g int32
	var h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in int32
	var io, ip, iq, ir, is, bt, U, it, iu, iv, iw, ix, iy, bu, r, iz int32
	var iA, iB, iC, iD, iE, iF, iG, iH, iI, bv, E, iJ, iK, iL, iM, iN int32
	var iO, iP, iQ, bw, au, iR, iS, iT, iU, bx, af, iV, iW, iX, iY, iZ int32
	var by, J, i0, i1, i2, i3, i4, i5, i6, bz, F, i7, i8, i9, ja, jb int32
	var jc, jd, je, bA, K, jf, jg, jh, ji, jj, jk, jl, bB, w, jm, jn int32
	var jo, jp, jq, jr, js, jt, ju, bC, G, jv, jw, jx, jy, jz, jA, jB int32
	var jC, bD, L, jD, jE, jF, jG, jH, jI, jJ, bE, x, jK, jL, jM, jN int32
	var jO, jP, jQ, jR, jS, jT, bF, N, jU, jV, jW, jX, jY, jZ, j0, bG int32
	var ag, j1, j2, j3, j4, j5, bH, ah, j6, j7, j8, j9, ka, bI, h, kb int32
	var kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, km, kn, ko, kp, ax, bJ int32
	var kq, kr, ks, bK, ai, kt, ku, kv, kw, kx, bL, bM, bN, ay, bO, az int32
	var bP, bQ, av int32
	var ky, kz, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN int64
	var kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3 int64
	var k4, k5, k6, k7, k8, k9, la, lb, lc, ld, le, lf, lg, lh, li, lj int64
	var lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, lz int64
	var lA, lB, lC, lD, lE, lF, lG, lH, lI, lJ, lK int64
	bR = m.G0
	b = bR - 640
	m.G0 = b
	aA = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		av = aA
		goto b
	}
	aj = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = bS
	ky = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[415])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ky
	bT = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[416])))
	bU = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[417])))
	bV = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[418])))
	aB = Fn4076(m, b+536, b+544, bT, bU, bV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[419]))) = aB
	if aB == 0 {
		goto a
	}
	O = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[420])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[421])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = bY
	kz = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[422])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = kz
	bZ = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[416])))
	b0 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[423])))
	b1 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[424])))
	aC = Fn4076(m, b+528, b+544, bZ, b0, b1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[425]))) = aC
	if aC == 0 {
		goto a
	}
	ak = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = b2
	kA = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[427])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = kA
	b3 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[416])))
	b4 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[428])))
	b5 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[429])))
	aD = Fn4076(m, b+520, b+544, b3, b4, b5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[430]))) = aD
	if aD == 0 {
		goto a
	}
	V = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = b7
	kB = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = kB
	b8 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[416])))
	b9 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[428])))
	ca = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[433])))
	aE = Fn4076(m, b+512, b+544, b8, b9, ca, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[434]))) = aE
	if aE == 0 {
		goto a
	}
	H = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[436])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = ce
	kC = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[439])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = kC
	cf = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[416])))
	cg = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[440])))
	ch = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[441])))
	aF = Fn4076(m, b+504, b+544, cf, cg, ch, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[442]))) = aF
	if aF == 0 {
		goto a
	}
	al = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = ci
	kD = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[444])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = kD
	cj = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[416])))
	ck = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[445])))
	cl = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[446])))
	aG = Fn4076(m, b+496, b+544, cj, ck, cl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[447]))) = aG
	if aG == 0 {
		goto a
	}
	W = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = cn
	kE = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[449])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = kE
	co = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[416])))
	cp = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[450])))
	cq = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[451])))
	aH = Fn4076(m, b+488, b+544, co, cp, cq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[452]))) = aH
	if aH == 0 {
		goto a
	}
	X = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = cs
	kF = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[453])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = kF
	ct = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[416])))
	cu = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[450])))
	cv = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[454])))
	aI = Fn4076(m, b+480, b+544, ct, cu, cv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[455]))) = aI
	if aI == 0 {
		goto a
	}
	Y = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = cx
	kG = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[456])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = kG
	cy = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[416])))
	cz = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[450])))
	cA = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[457])))
	aJ = Fn4076(m, b+472, b+544, cy, cz, cA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[458]))) = aJ
	if aJ == 0 {
		goto a
	}
	B = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[459])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = cE
	kH = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[460])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = kI
	cF = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[416])))
	cG = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[450])))
	cH = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[462])))
	aK = Fn4076(m, b+464, b+544, cF, cG, cH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[463]))) = aK
	if aK == 0 {
		goto a
	}
	I = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[459])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = cL
	kJ = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[464])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = kJ
	cM = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[416])))
	cN = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[450])))
	cO = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[465])))
	aL = Fn4076(m, b+456, b+544, cM, cN, cO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[466]))) = aL
	if aL == 0 {
		goto a
	}
	am = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[467])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = cP
	kK = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[468])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = kK
	cQ = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[416])))
	cR = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[469])))
	cS = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[470])))
	aM = Fn4076(m, b+448, b+544, cQ, cR, cS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[471]))) = aM
	if aM == 0 {
		goto a
	}
	an = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[472])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = cT
	kL = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[473])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = kL
	cU = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[416])))
	cV = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[474])))
	cW = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[475])))
	aN = Fn4076(m, b+440, b+544, cU, cV, cW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[476]))) = aN
	if aN == 0 {
		goto a
	}
	y = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[477])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[478])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[479])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[480])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[481])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = c2
	kM = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[482])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = kM
	c3 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[416])))
	c4 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[483])))
	c5 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[484])))
	aO = Fn4076(m, b+432, b+544, c3, c4, c5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[485]))) = aO
	if aO == 0 {
		goto a
	}
	Z = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[480])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[486])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = c7
	kN = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[487])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = kN
	c8 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[416])))
	c9 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[488])))
	da = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[489])))
	aP = Fn4076(m, b+424, b+544, c8, c9, da, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[490]))) = aP
	if aP == 0 {
		goto a
	}
	o = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[477])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[478])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[480])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[481])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = de
	df = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[486])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[491])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[492])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[416])))
	dk = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[493])))
	dl = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[494])))
	kO = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = kO
	aQ = Fn4076(m, b+416, b+544, dj, dk, dl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[496]))) = aQ
	if aQ == 0 {
		goto a
	}
	p = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[477])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[478])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[480])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[481])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[486])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[491])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[497])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[416])))
	dv = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[498])))
	dw = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[499])))
	kP = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[500])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = kP
	aR = Fn4076(m, b+408, b+544, du, dv, dw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[501]))) = aR
	if aR == 0 {
		goto a
	}
	s = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[477])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[478])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[502])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[503])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[504])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = dB
	kQ = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[505])))
	*(*int64)(unsafe.Add(a, uint32(b)+564)) = kQ
	dC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[506])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[416])))
	dE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[507])))
	dF = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[508])))
	kR = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[509])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = kR
	aS = Fn4076(m, b+400, b+544, dD, dE, dF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[510]))) = aS
	if aS == 0 {
		goto a
	}
	z = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[477])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[478])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[502])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[511])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[504])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[512])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = dL
	kS = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[513])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = kS
	dM = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[416])))
	dN = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[514])))
	dO = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[515])))
	aT = Fn4076(m, b+392, b+544, dM, dN, dO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[516]))) = aT
	if aT == 0 {
		goto a
	}
	aa = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[517])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[518])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = dQ
	kT = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[519])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = kT
	dR = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[416])))
	dS = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[520])))
	dT = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[521])))
	aU = Fn4076(m, b+384, b+544, dR, dS, dT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[522]))) = aU
	if aU == 0 {
		goto a
	}
	ao = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = dU
	kU = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[523])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = kU
	dV = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[416])))
	dW = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[524])))
	dX = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[525])))
	aV = Fn4076(m, b+376, b+544, dV, dW, dX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[526]))) = aV
	if aV == 0 {
		goto a
	}
	ap = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = dY
	kV = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[527])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = kV
	dZ = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[416])))
	d0 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[528])))
	d1 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[529])))
	aW = Fn4076(m, b+368, b+544, dZ, d0, d1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[530]))) = aW
	if aW == 0 {
		goto a
	}
	k = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[517])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[518])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[421])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[531])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[532])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[533])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[477])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[478])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[534])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = eb
	kW = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[535])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = kW
	ec = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[416])))
	ed = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[536])))
	ee = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[537])))
	aX = Fn4076(m, b+360, b+544, ec, ed, ee, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[538]))) = aX
	if aX == 0 {
		goto a
	}
	A = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[517])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[518])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[421])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[539])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = ei
	aY = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[417])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = aY
	ej = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[533])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = ej
	kX = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[540])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = kX
	ek = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[416])))
	el = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[541])))
	em = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[542])))
	aZ = Fn4076(m, b+352, b+544, ek, el, em, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[543]))) = aZ
	if aZ == 0 {
		goto a
	}
	t = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[517])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[518])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[421])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[436])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[534])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = er
	es = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = es
	et = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[544])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[416])))
	ev = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[545])))
	ew = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[546])))
	kY = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[547])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = kY
	a0 = Fn4076(m, b+344, b+544, eu, ev, ew, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[548]))) = a0
	if a0 == 0 {
		goto a
	}
	ab = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = ey
	kZ = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[549])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = kZ
	ez = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[416])))
	eA = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[545])))
	eB = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[550])))
	a1 = Fn4076(m, b+336, b+544, ez, eA, eB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[551]))) = a1
	if a1 == 0 {
		goto a
	}
	l = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[517])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[518])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[421])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = eE
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[423])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = a2
	eF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[552])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = eF
	aw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = aw
	eG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[533])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[553])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[554])))
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = eJ
	k0 = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[555])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k0
	eK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[416])))
	eL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[556])))
	eM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[557])))
	a3 = Fn4076(m, b+328, b+544, eK, eL, eM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[558]))) = a3
	if a3 == 0 {
		goto a
	}
	P = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[517])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[518])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[421])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = eP
	k1 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[559])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k1
	eQ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[416])))
	eR = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[560])))
	eS = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[561])))
	a4 = Fn4076(m, b+320, b+544, eQ, eR, eS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[562]))) = a4
	if a4 == 0 {
		goto a
	}
	u = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[517])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[518])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[421])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[563])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[564])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[479])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[460])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[416])))
	e1 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[565])))
	e2 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[566])))
	k2 = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[567])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = k2
	a5 = Fn4076(m, b+312, b+544, e0, e1, e2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[568]))) = a5
	if a5 == 0 {
		goto a
	}
	ac = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[569])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = e3
	a6 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = a6
	k3 = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[570])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = k3
	e4 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[416])))
	e5 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[571])))
	e6 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[572])))
	a7 = Fn4076(m, b+304, b+544, e4, e5, e6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[573]))) = a7
	if a7 == 0 {
		goto a
	}
	d = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[574])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[517])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[518])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[575])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[576])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[577])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[578])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[579])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[580])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[581])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = fh
	k4 = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[582])))
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = k4
	fi = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[583])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[584])))
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[585])))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[586])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[587])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[554])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[588])))
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[589])))
	fr = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[590])))
	fs = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[416])))
	k5 = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[591])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k5
	a8 = Fn4076(m, b+296, b+544, fs, fr, fq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[592]))) = a8
	if a8 == 0 {
		goto a
	}
	n = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[517])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[518])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[575])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[576])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[577])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[578])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[579])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[593])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[574])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = fB
	k6 = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[594])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = k6
	fC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[416])))
	fD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[595])))
	fE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[596])))
	a9 = Fn4076(m, b+288, b+544, fC, fD, fE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[597]))) = a9
	if a9 == 0 {
		goto a
	}
	aq = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[533])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = fF
	k7 = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[598])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k7
	fG = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[416])))
	fH = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[599])))
	fI = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[600])))
	ba = Fn4076(m, b+280, b+544, fG, fH, fI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[601]))) = ba
	if ba == 0 {
		goto a
	}
	ar = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[533])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = fJ
	k8 = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[602])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = k8
	fK = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[416])))
	fL = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[599])))
	fM = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[603])))
	bb = Fn4076(m, b+272, b+544, fK, fL, fM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[604]))) = bb
	if bb == 0 {
		goto a
	}
	j = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[605])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[533])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = fR
	bc = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[445])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = bc
	fS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[606])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = fS
	k9 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[607])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = base.I64_rotl(k9, int64(32))
	fT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[608])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[609])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = fV
	la = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[610])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = la
	fW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[416])))
	fX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[611])))
	fY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[612])))
	bd = Fn4076(m, b+264, b+544, fW, fX, fY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[613]))) = bd
	if bd == 0 {
		goto a
	}
	q = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[605])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[614])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[459])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[615])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[616])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[416])))
	f8 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[617])))
	f9 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[618])))
	lb = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[619])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = lb
	be = Fn4076(m, b+256, b+544, f7, f8, f9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[620]))) = be
	if be == 0 {
		goto a
	}
	i = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[614])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[459])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[621])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[622])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[623])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[624])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[625])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[626])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = gk
	lc = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[574])))
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = lc
	gl = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[609])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = gm
	ld = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[627])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ld
	gn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[416])))
	gp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[628])))
	gq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[629])))
	bf = Fn4076(m, b+248, b+544, gn, gp, gq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[630]))) = bf
	if bf == 0 {
		goto a
	}
	v = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[631])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[445])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = gt
	as = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = as
	gu = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[605])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = gu
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = as
	gv = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[632])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = gv
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = as
	gw = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[633])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = gw
	le = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[634])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = le
	gx = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[416])))
	gy = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[635])))
	gz = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[636])))
	bg = Fn4076(m, b+240, b+544, gx, gy, gz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[637]))) = bg
	if bg == 0 {
		goto a
	}
	ad = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[638])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = gB
	lf = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[639])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = lf
	gC = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[416])))
	gD = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[640])))
	gE = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[641])))
	bh = Fn4076(m, b+232, b+544, gC, gD, gE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[642]))) = bh
	if bh == 0 {
		goto a
	}
	C = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[517])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[518])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[577])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[643])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[587])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = gJ
	lg = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[644])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = lg
	gK = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[416])))
	gL = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[645])))
	gM = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[646])))
	bi = Fn4076(m, b+224, b+544, gK, gL, gM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[647]))) = bi
	if bi == 0 {
		goto a
	}
	ae = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[517])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[518])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = gO
	lh = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[648])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = lh
	gP = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[416])))
	gQ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[649])))
	gR = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[650])))
	bj = Fn4076(m, b+216, b+544, gP, gQ, gR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[651]))) = bj
	if bj == 0 {
		goto a
	}
	Q = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[517])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[533])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[652])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = gU
	li = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[653])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = li
	gV = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[416])))
	gW = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[654])))
	gX = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[655])))
	bk = Fn4076(m, b+208, b+544, gV, gW, gX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[656]))) = bk
	if bk == 0 {
		goto a
	}
	R = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[657])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[658])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = g0
	lj = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[659])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = lj
	g1 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[416])))
	g2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[660])))
	g3 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[661])))
	bl = Fn4076(m, b+200, b+544, g1, g2, g3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[662]))) = bl
	if bl == 0 {
		goto a
	}
	S = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[663])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[658])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = g6
	lk = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[664])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = lk
	g7 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[416])))
	g8 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[665])))
	g9 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[661])))
	bm = Fn4076(m, b+192, b+544, g7, g8, g9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[666]))) = bm
	if bm == 0 {
		goto a
	}
	f = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[667])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[668])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[669])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[670])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[671])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[672])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[673])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[674])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[675])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = hi
	ll = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[676])))
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = ll
	hj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[677])))
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[678])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[679])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[680])))
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[681])))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = hn
	bn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[469])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = bn
	ho = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[682])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[683])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[684])))
	hr = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[685])))
	hs = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[416])))
	lm = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[686])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = lm
	bo = Fn4076(m, b+184, b+544, hs, hr, hq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[687]))) = bo
	if bo == 0 {
		goto a
	}
	e = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[667])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[668])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[670])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[671])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[674])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[672])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[673])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[675])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[688])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[689])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[679])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[690])))
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[683])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[691])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[607])))
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[608])))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[692])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[693])))
	hN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[694])))
	hO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[416])))
	ln = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[695])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ln
	bp = Fn4076(m, b+176, b+544, hO, hN, hM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[696]))) = bp
	if bp == 0 {
		goto a
	}
	T = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[697])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[698])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = hR
	lo = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[699])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = lo
	hS = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[416])))
	hT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[700])))
	hU = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[701])))
	bq = Fn4076(m, b+168, b+544, hS, hT, hU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[702]))) = bq
	if bq == 0 {
		goto a
	}
	D = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = hV
	hW = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[703])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[704])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[705])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[706])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = hZ
	lp = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[707])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = lp
	h0 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[416])))
	h1 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[708])))
	h2 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[709])))
	br = Fn4076(m, b+160, b+544, h0, h1, h2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[710]))) = br
	if br == 0 {
		goto a
	}
	at = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = h3
	lq = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[711])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = lq
	h4 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[416])))
	h5 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[712])))
	h6 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[713])))
	bs = Fn4076(m, b+152, b+544, h4, h5, h6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[714]))) = bs
	if bs == 0 {
		goto a
	}
	g = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[667])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[715])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[675])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[668])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[670])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[671])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[672])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[673])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[674])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[716])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[459])))
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[717])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[718])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = il
	im = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[719])))
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = im
	in = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[720])))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = in
	io = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[721])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[722])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[416])))
	ir = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[723])))
	is = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[724])))
	lr = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[725])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = lr
	bt = Fn4076(m, b+144, b+544, iq, ir, is, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[726]))) = bt
	if bt == 0 {
		goto a
	}
	U = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[697])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = it
	iu = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[727])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = iv
	ls = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[728])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ls
	iw = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[416])))
	ix = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[729])))
	iy = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[730])))
	bu = Fn4076(m, b+136, b+544, iw, ix, iy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[731]))) = bu
	if bu == 0 {
		goto a
	}
	r = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[732])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[703])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[704])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[733])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = iC
	iD = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = iD
	iE = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[727])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = iE
	lt = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[472])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = lt
	iF = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[734])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[735])))
	iH = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[736])))
	iI = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[416])))
	lu = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[737])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = lu
	bv = Fn4076(m, b+128, b+544, iI, iH, iG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[738]))) = bv
	if bv == 0 {
		goto a
	}
	E = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = iJ
	iK = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[732])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[703])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[704])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[705])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = iN
	lv = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[739])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = lv
	iO = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[416])))
	iP = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[740])))
	iQ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[741])))
	bw = Fn4076(m, b+120, b+544, iO, iP, iQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[742]))) = bw
	if bw == 0 {
		goto a
	}
	au = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = iR
	lw = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[743])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = lw
	iS = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[416])))
	iT = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[744])))
	iU = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[745])))
	bx = Fn4076(m, b+112, b+544, iS, iT, iU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[746]))) = bx
	if bx == 0 {
		goto a
	}
	af = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = iV
	iW = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[747])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = iW
	lx = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[748])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = lx
	iX = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[416])))
	iY = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[749])))
	iZ = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[750])))
	by = Fn4076(m, b+104, b+544, iX, iY, iZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[751]))) = by
	if by == 0 {
		goto a
	}
	J = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[722])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[752])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[688])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[753])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = i3
	ly = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[754])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ly
	i4 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[416])))
	i5 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[755])))
	i6 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[756])))
	bz = Fn4076(m, b+96, b+544, i4, i5, i6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[757]))) = bz
	if bz == 0 {
		goto a
	}
	F = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[722])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[752])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = i8
	i9 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[758])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = i9
	ja = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[759])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = ja
	jb = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[760])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = jb
	lz = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[761])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = lz
	jc = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[416])))
	jd = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[762])))
	je = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[763])))
	bA = Fn4076(m, b+88, b+544, jc, jd, je, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[764]))) = bA
	if bA == 0 {
		goto a
	}
	K = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[722])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = jf
	jg = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = jg
	jh = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[727])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[765])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = ji
	lA = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[766])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = lA
	jj = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[416])))
	jk = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[767])))
	jl = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[768])))
	bB = Fn4076(m, b+80, b+544, jj, jk, jl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[769]))) = bB
	if bB == 0 {
		goto a
	}
	w = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[722])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = jm
	jn = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[752])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = jn
	jo = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[715])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = jo
	lB = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[758])))
	*(*int64)(unsafe.Add(a, uint32(b)+556)) = lB
	jp = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[716])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = jp
	jq = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[459])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = jq
	jr = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = jr
	js = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[416])))
	jt = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[770])))
	ju = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[771])))
	lC = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[772])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = lC
	bC = Fn4076(m, b+72, b+544, js, jt, ju, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[773]))) = bC
	if bC == 0 {
		goto a
	}
	G = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = jv
	jw = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[533])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = jw
	jx = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[774])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[775])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[776])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = jz
	lD = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[777])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = lD
	jA = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[416])))
	jB = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[778])))
	jC = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[779])))
	bD = Fn4076(m, b+64, b+544, jA, jB, jC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[780]))) = bD
	if bD == 0 {
		goto a
	}
	L = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = jD
	jE = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[775])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = jE
	jF = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[774])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = jF
	jG = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[776])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = jG
	lE = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[781])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = lE
	jH = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[416])))
	jI = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[778])))
	jJ = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[782])))
	bE = Fn4076(m, b+56, b+544, jH, jI, jJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[783]))) = bE
	if bE == 0 {
		goto a
	}
	x = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = jK
	jL = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[784])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[673])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[605])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = jN
	jO = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[421])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[785])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = jP
	jQ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[786])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = jQ
	jR = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[416])))
	jS = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[787])))
	jT = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[788])))
	lF = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[789])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = lF
	bF = Fn4076(m, b+48, b+544, jR, jS, jT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[790]))) = bF
	if bF == 0 {
		goto a
	}
	N = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[791])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = jU
	jV = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[792])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = jV
	jW = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[793])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = jW
	jX = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[794])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = jX
	lG = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[795])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = lG
	jY = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[416])))
	jZ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[796])))
	j0 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[797])))
	bG = Fn4076(m, b+40, b+544, jY, jZ, j0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[798]))) = bG
	if bG == 0 {
		goto a
	}
	ag = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = j1
	j2 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[553])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = j2
	lH = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[799])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = lH
	j3 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[416])))
	j4 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[800])))
	j5 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[801])))
	bH = Fn4076(m, b+32, b+544, j3, j4, j5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[802]))) = bH
	if bH == 0 {
		goto a
	}
	ah = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[803])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = j6
	j7 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[553])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = j7
	lI = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[804])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = lI
	j8 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[416])))
	j9 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[805])))
	ka = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[806])))
	bI = Fn4076(m, b+24, b+544, j8, j9, ka, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[807]))) = bI
	if bI == 0 {
		goto a
	}
	h = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[803])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = kb
	kc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[553])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = kc
	kd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = kd
	ke = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[808])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = ke
	kf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[747])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = kf
	kg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[809])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = kg
	kh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[810])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = kh
	ki = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[811])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[812])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = kj
	kk = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[813])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = kk
	kl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[814])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = kl
	km = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[815])))
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = km
	kn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[816])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = kn
	ko = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[817])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = ko
	kp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = kp
	ax = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[472])))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = ax
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[474])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = bJ
	kq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[818])))
	kr = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[819])))
	ks = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[416])))
	lJ = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[820])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = lJ
	bK = Fn4076(m, b+16, b+544, ks, kr, kq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[821]))) = bK
	if bK == 0 {
		goto a
	}
	ai = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = kt
	ku = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[822])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = ku
	lK = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[823])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = lK
	kv = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[416])))
	kw = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[824])))
	kx = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[825])))
	bL = Fn4076(m, b+8, b+544, kv, kw, kx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[826]))) = bL
	if bL == 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bM {
		av = 0
		goto b
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bN
	ay = 0
	if bN == ay {
		bQ = ay
		goto c
	}
	av = ay
b:
	m.G0 = b + 640
	return av
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	av = bQ
	goto b
a:
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		av = aA
		goto b
	}
	az = -1
	bP = bO + az
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	if bP != 0 {
		av = az
		goto b
	}
	bQ = az
	goto c
}
func Fn4599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hA, b, bV, hB, bW, bX, cQ, bY, cR, bZ, cS, b0, cT, hC, hD, cU int32
	var hE, a3, cV, a4, cW, hF, cX, hG, cY, a5, hH, b1, hI, b2, a6, cZ int32
	var c0, a7, c1, b3, b4, b5, c2, b6, c3, hJ, a8, c4, b7, hK, c5, hL int32
	var c6, aK, hM, c7, c8, hN, hO, hP, e, n, h, j, a9, c9, hQ, hR int32
	var aL, da, db, dc, hS, dd, de, df, b8, hT, hU, v, dg, dh, hV, di int32
	var hW, dj, dk, hX, hY, hZ, dl, h0, dm, h1, ba, dn, do, av, dp, dq int32
	var h2, h3, h4, aw, dr, h5, ds, dt, h6, h7, h8, h9, ia, ib, ic, du int32
	var dv, dw, dx, id, ie, dy, aM, dz, dA, ig, dB, dC, ih, ii, ij, dD int32
	var ik, il, dE, dF, dG, dH, im, b9, ax, in, dI, dJ, dK, dL, io, dM int32
	var dN, ip, dO, dP, ca, aN, dQ, y, aO, iq, cb, dR, ir, is, aP, it int32
	var cc, dS, iu, iv, bb, iw, dT, ix, dU, iy, iz, f, iA, bc, iB, dV int32
	var iC, dW, iD, iE, g, iF, cd, dX, aQ, iG, i, d, l, k, aR, aS int32
	var iH, dY, dZ, d0, p, iI, d1, iJ, aj, d2, d3, iK, d4, d5, ce, cf int32
	var d6, w, d7, d8, aT, d9, ea, eb, iL, ec, ed, q, ee, iM, iN, ay int32
	var az, ef, eg, cg, ch, eh, ei, ak, bd, I, be, aA, ej, ek, el, em int32
	var iO, en, x, iP, eo, ep, eq, er, es, iQ, iR, iS, iT, iU, et, eu int32
	var J, o, z, ev, ew, A, B, aB, iV, ci, al, iW, ex, cj, ey, ck int32
	var ez, iX, eA, eB, iY, iZ, aC, aD, eC, eD, cl, cm, eE, eF, bf, am int32
	var K, bg, c, eG, eH, eI, eJ, L, i0, N, eK, eL, r, i1, eM, eN int32
	var i2, cn, eO, aE, i3, i4, eP, eQ, eR, eS, eT, i5, i6, i7, eU, eV int32
	var eW, eX, i8, aU, co, eY, eZ, aF, i9, ja, bh, e0, e1, cp, jb, e2 int32
	var e3, e4, bi, e5, e6, e7, bj, e8, e9, fa, bk, fb, fc, cq, jc, fd int32
	var jd, fe, an, O, je, ff, jf, jg, jh, ji, jj, cr, jk, fg, fh, cs int32
	var jl, fi, ct, fj, jm, jn, cu, jo, cv, fk, fl, cw, fm, fn, fo, bl int32
	var fp, fq, fr, bm, jp, fs, bn, bo, ft, fu, fv, fw, fx, fy, fz, bp int32
	var jq, bq, br, fA, fB, fC, fD, fE, fF, fG, P, Q, R, S, fH, bs int32
	var jr, bt, bu, fI, fJ, fK, fL, fM, fN, T, U, fO, cx, fP, fQ, js int32
	var fR, fS, jt, ju, fT, fU, aG, jv, fV, fW, jw, jx, cy, aV, fX, fY int32
	var jy, fZ, f0, C, s, V, W, D, E, aH, bv, bw, f1, f2, f3, bx int32
	var f4, f5, f6, by, f7, f8, f9, F, cz, jz, ga, gb, gc, cA, gd, aW int32
	var ge, cB, gf, G, cC, H, gg, jA, jB, gh, jC, jD, jE, gi, gj, aI int32
	var gk, aX, jF, jG, gl, aY, gm, gn, gp, gq, gr, gs, gt, gu, bz, gv int32
	var gw, gx, gy, gz, gA, aJ, bA, bB, jH, jI, bC, gB, gC, gD, gE, gF int32
	var gG, gH, bD, gI, bE, gJ, gK, gL, gM, gN, gO, bF, gP, gQ, gR, bG int32
	var gS, gT, jJ, bH, jK, gU, gV, jL, jM, bI, cD, cE, cF, X, Y, Z int32
	var aa, aZ, cG, a0, cH, cI, cJ, cK, cL, cM, cN, cO, cP, gW, ab, ac int32
	var ad, t, ae, af, ag, ah, ai, bJ, gX, gY, bK, gZ, g0, bL, g1, g2 int32
	var g3, g4, jN, ao, ap, aq, u, ar, as, at, au, g5, g6, g7, g8, g9 int32
	var ha, hb, hc, hd, he, hf, hg, bM, hh, hi, bN, hj, hk, bO, hl, hm int32
	var bP, hn, ho, hp, bQ, jO, jP, jQ, bR, hq, hr, bS, hs, ht, bT, hu int32
	var hv, bU, hw, hx, hy, a1, a2 int32
	var hz, jR, jS int64
	var jT float64
	_, _, _, _ = hM, hP, jI, jQ
	hA = m.G0
	b = hA - 144
	m.G0 = b
	hz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hz
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hz
	bV = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[827])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hB
	jR = *(*int64)(unsafe.Add(a, uint32(bV)+uint32(_consts[828])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(bV)+uint32(_consts[829])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jS
	if l3 == 0 {
		goto av
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bW < 0 {
		goto n
	}
	if bW == 0 {
		goto av
	}
	switch l2 {
	case 0:
		goto aw
	case 1:
		goto ax
	case 2:
		goto ay
	case 3:
		goto az
	case 4:
		goto be
	default:
	}
bf:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aK + 61571
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aK + 20997
	hM = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto bg
	}
	c7 = aK + 4790
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c7
	if l2 < 2 {
		goto bi
	}
	c8 = 4
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c8
	hN = m.G15
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = m.Env.PyErr_Format(m, hO, aK+99579, b)
	a = m.M
f:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bS == 0 {
		goto o
	}
	hs = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hs {
		goto o
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = ht
	if ht != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
o:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bT == 0 {
		goto p
	}
	hu = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hu {
		goto p
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hv
	if hv != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
p:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bU == 0 {
		goto q
	}
	hw = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hw {
		goto q
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = hx
	if hx != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
q:
	hy = m.G1
	Fn4474(m, hy+61557, 434, hy+858)
	a = m.M
	a1 = 0
	a2 = b
g:
	m.G0 = a2 + 144
	return a1
n:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bR == 0 {
		goto f
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hq {
		goto f
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hr
	if hr != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	goto f
aA:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = hp
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bQ + 61571
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bQ + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bQ + 20997
	jO = m.G15
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	jQ = m.Env.PyErr_Format(m, jP, bQ+99579, b+32)
	a = m.M
	goto n
e:
	h = *(*int32)(unsafe.Add(a, uint32(b)+100))
	j = *(*int32)(unsafe.Add(a, uint32(b)+96))
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a9
	c9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c9 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = c9 + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	hQ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[830])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	aL = m.Env.PyObject_VectorcallMethod(m, hR, b+64, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aL
	da = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < da {
		goto aB
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = db
	if db != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aB:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dc
	hS = m.G1
	if aL != 0 {
		goto bl
	}
	X = 0
	Y = dc
	Z = hS + 858
	aa = 435
b:
	aZ = 0
	ab = X
	ac = aZ
	ad = aZ
	t = Y
	ae = Z
	af = aa
	ag = aZ
	ah = aZ
	ai = aZ
c:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bJ == 0 {
		goto r
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gX {
		goto r
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gY
	if gY != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
r:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bK == 0 {
		goto s
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gZ {
		goto s
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = g0
	if g0 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
s:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bL == 0 {
		goto t
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < g1 {
		goto t
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = g2
	if g2 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
t:
	if t == 0 {
		goto u
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < g3 {
		goto u
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = g4
	if g4 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	jN = m.G1
	Fn4474(m, jN+61557, af, ae)
	a = m.M
	ao = ab
	ap = 0
	aq = ac
	u = b
	ar = ad
	as = ag
	at = ah
	au = ai
v:
	if at == 0 {
		goto w
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < g5 {
		goto w
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = g6
	if g6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
w:
	if ar == 0 {
		goto x
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < g7 {
		goto x
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = g8
	if g8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
x:
	if as == 0 {
		goto y
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < g9 {
		goto y
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ha
	if ha != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
y:
	if aq == 0 {
		goto z
	}
	hb = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hb {
		goto z
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hc
	if hc != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
z:
	if au == 0 {
		goto A
	}
	hd = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hd {
		goto A
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = he
	if he != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
A:
	if ao == 0 {
		goto B
	}
	hf = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hf {
		goto B
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hg
	if hg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
B:
	bM = *(*int32)(unsafe.Add(a, uint32(u)+96))
	if bM == 0 {
		goto C
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hh {
		goto C
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hi
	if hi != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
C:
	bN = *(*int32)(unsafe.Add(a, uint32(u)+100))
	if bN == 0 {
		goto D
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hj {
		goto D
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = hk
	if hk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
D:
	bO = *(*int32)(unsafe.Add(a, uint32(u)+104))
	if bO == 0 {
		goto E
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hl {
		goto E
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hm
	if hm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
E:
	bP = *(*int32)(unsafe.Add(a, uint32(u)+108))
	if bP == 0 {
		a1 = ap
		a2 = u
		goto g
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hn {
		a1 = ap
		a2 = u
		goto g
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = ho
	if ho != 0 {
		a1 = ap
		a2 = u
		goto g
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	a1 = ap
	a2 = u
	goto g
av:
	b2 = 0
	switch l2 + -2 {
	case 0:
		b3 = b2
		b4 = b2
		goto aC
	case 1:
		c0 = b2
		goto aD
	case 2:
		goto bm
	default:
		goto bf
	}
aw:
	hC = m.G1
	hD = Fn4553(m, l3, l1+l2<<2, b+64, b+96, l2, bW, hC+61571)
	a = m.M
	if hD < 0 {
		goto n
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cU != 0 {
		a4 = cU
		goto bn
	}
	hE = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[831])))
	cV = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cV {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cV + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a3
	a4 = a3
bn:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cW != 0 {
		a5 = cW
		goto bp
	}
	hF = m.G5
	cX = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < cX {
		goto bq
	}
	hG = m.G5
	*(*int32)(unsafe.Add(a, uint32(hG))) = cX + 1
bq:
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cY
	a5 = cY
bp:
	if 1 < uint32(l2) {
		e = a5
		n = a4
		goto e
	}
	hH = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if hH == 0 {
		hp = l2
		goto aA
	}
	b1 = l2 + 1
	if b1 == 2 {
		e = a5
		n = a4
		goto e
	}
	hI = *(*int32)(unsafe.Add(a, uint32(b+96+b1<<2)))
	if hI == 0 {
		hp = b1
		goto aA
	}
	e = a5
	n = a4
	goto e
ax:
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cT = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < cT {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = cT + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b0
	goto aw
ay:
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < cS {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = cS + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bZ
	goto ax
az:
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < cR {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = cR + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bY
	goto ay
be:
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < cQ {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = cQ + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bX
	goto az
aC:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < c2 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = c2 + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < c3 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = c3 + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b6
	if b4 != 0 {
		b7 = b4
		goto bx
	}
	hJ = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[831])))
	c4 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < c4 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = c4 + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a8
	b7 = a8
bx:
	if b3 != 0 {
		e = b3
		n = b7
		goto e
	}
	hK = m.G5
	c5 = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < c5 {
		goto bz
	}
	hL = m.G5
	*(*int32)(unsafe.Add(a, uint32(hL))) = c5 + 1
bz:
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c6
	e = c6
	n = b7
	goto e
aD:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < c1 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = c1 + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a7
	b3 = c0
	b4 = a7
	goto aC
bm:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cZ {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cZ + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a6
	c0 = a6
	goto aD
bg:
	c7 = aK + 5543
	goto bh
bi:
	c8 = 2
	goto bj
F:
	gW = 0
	*(*int32)(unsafe.Add(a, uint32(cI))) = gW
	ab = cH
	ac = cJ
	ad = cK
	t = gW
	ae = cL
	af = cM
	ag = cN
	ah = cO
	ai = cP
	goto c
G:
	a0 = 0
	cH = dr
	cI = b + 140
	cJ = a0
	cK = a0
	cL = cG
	cM = 437
	cN = a0
	cO = a0
	cP = a0
	goto F
bl:
	dd = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dd {
		goto aE
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = de
	if de != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = j
	df = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < df {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = df + 1
bC:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b8
	hT = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[832])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	v = m.Env.PyObject_VectorcallMethod(m, hU, b+64, int32(-2147483647), b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = v
	dg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dg {
		goto aF
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dh
	if dh != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	hV = m.G1
	di = 436
	if v == 0 {
		X = 0
		Y = b8
		Z = hV + 858
		aa = di
		goto b
	}
	hW = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[831])))
	if v != dj {
		goto bD
	}
	ba = 1
H:
	dn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dn {
		goto aG
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = do
	if do != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aG:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = av
	if ba == av {
		goto bE
	}
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dp
	dq = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[833])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h2
	h3 = m.G26
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	aw = Fn4480(m, h4, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dp
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aw
	if aw != 0 {
		goto bF
	}
	X = 0
	Y = av
	Z = dq + 858
	aa = 437
	goto b
bD:
	dk = *(*int32)(unsafe.Add(a, uint32(v)+4))
	hX = m.G12
	if dk == hX {
		hY = *(*int32)(unsafe.Add(a, uint32(v)+8))
		ba = hY & 1
		goto H
	}
	hZ = m.G34
	if dk == hZ {
		jT = *(*float64)(unsafe.Add(a, uint32(v)+8))
		ba = base.F64_eq(jT, float64(0))
		goto H
	}
	dl = 0
	h0 = m.Env.PyObject_RichCompare(m, v, dj, int32(2))
	a = m.M
	dm = Fn4563(m, h0)
	a = m.M
	h1 = m.G1
	if dl <= dm {
		ba = dm
		goto H
	}
	X = 0
	Y = dl
	Z = h1 + 858
	aa = di
	goto b
bE:
	h8 = m.G9
	if n == h8 {
		goto aH
	}
	h9 = m.G10
	if n == h9 {
		goto aH
	}
	ia = m.G5
	if n != ia {
		goto bG
	}
aH:
	ib = m.G9
	dw = base.B2i32(n == ib)
bH:
	if dw == 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = h
	dx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dx {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dx + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	id = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[834])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	dy = 0
	aM = m.Env.PyObject_VectorcallMethod(m, ie, b+64, int32(-2147483646), dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aM
	dz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dz {
		goto aJ
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dA
	if dA != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	ig = m.G1
	if aM != 0 {
		goto bJ
	}
	cD = dy
	cE = ig + 858
	cF = 439
aK:
	X = cD
	Y = 0
	Z = cE
	aa = cF
	goto b
bF:
	dr = 0
	Fn4573(m, aw, dr)
	a = m.M
	h5 = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(aw)))
	if !(ds <= 1073741823) {
		cG = h5 + 858
		goto G
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dt
	h6 = m.G1
	if dt != 0 {
		cG = h6 + 858
		goto G
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	h7 = m.G1
	cG = h7 + 858
	goto G
bG:
	ic = m.G1
	du = 0
	dv = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if du <= dv {
		dw = dv
		goto bH
	}
	cD = du
	cE = ic + 858
	cF = 438
	goto aK
aI:
	ih = m.G5
	ii = m.G10
	ij = m.G9
	dD = base.B2i32(e == ij) | (base.B2i32(e == ii) | base.B2i32(e == ih))
	if dD != 1 {
		goto bK
	}
	ik = m.G9
	dG = base.B2i32(e == ik)
bL:
	if dG == 0 {
		goto bM
	}
	dH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dH {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dH + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e
	im = m.G1
	b9 = 440
	ax = m.Env.PyLong_FromLong(m, int32(8192))
	a = m.M
	if ax != 0 {
		goto bO
	}
	X = 0
	Y = av
	Z = im + 858
	aa = b9
	goto b
bJ:
	dB = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dB {
		goto aL
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dC
	if dC != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	goto aI
bK:
	il = m.G1
	dE = 0
	dF = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if dE <= dF {
		dG = dF
		goto bL
	}
	cD = dE
	cE = il + 858
	cF = 440
	goto aK
I:
	it = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[831])))
	dS = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < dS {
		bb = cc
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = dS + 1
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[831])))
	bb = iv
bP:
	iw = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[835])))
	ix = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(ix)+72))
	if dU == 0 {
		goto bQ
	}
	iy = m.T0[dU].(func(*base.Module, int32, int32) int32)(m, h, dT)
	a = m.M
	f = iy
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
	iA = m.G1
	if f != 0 {
		goto bS
	}
	bc = 0
	ab = bc
	ac = bc
	ad = bb
	t = av
	ae = iA + 858
	af = 443
	ag = bc
	ah = aP
	ai = bc
	goto c
bM:
	iq = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[836])))
	dR = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < dR {
		aP = cb
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = dR + 1
	ir = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[836])))
	aP = is
	goto I
bO:
	in = m.G1
	dI = 0
	dJ = Fn4583(m, ax, e)
	a = m.M
	if !(dI <= dJ) {
		X = dI
		Y = ax
		Z = in + 858
		aa = b9
		goto b
	}
	dK = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dK {
		goto aM
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dL
	if dL != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aM:
	if dJ == 0 {
		goto bT
	}
	io = m.G1
	dM = m.Env.PyLong_FromLong(m, int32(8192))
	a = m.M
	if dM != 0 {
		goto bU
	}
	dN = 0
	X = dN
	Y = dN
	Z = io + 858
	aa = b9
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aO + 1
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = y
	if aO == 1073741823 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	aP = y
	goto I
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aN
	if 1073741823 < ca {
		y = aN
		goto h
	}
	dQ = ca + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dQ
	if dQ != 0 {
		y = aN
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	y = aN
	goto h
bT:
	dO = *(*int32)(unsafe.Add(a, uint32(e)))
	if dO < 1073741824 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = e
	y = e
	goto h
bU:
	ip = *(*int32)(unsafe.Add(a, uint32(e)))
	ca = ip
	aN = dM
	goto aN
bV:
	dP = dO + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = dP
	ca = dP
	aN = e
	goto aN
bQ:
	iz = m.Env.PyObject_GetAttr(m, h, dT)
	a = m.M
	f = iz
	goto bR
bS:
	iB = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[837])))
	iC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(iC)+72))
	if dW == 0 {
		goto bW
	}
	iD = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, j, dV)
	a = m.M
	g = iD
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = g
	iF = m.G1
	if g != 0 {
		goto bY
	}
	cd = 0
	ab = cd
	ac = cd
	ad = bb
	t = av
	ae = iF + 858
	af = 444
	ag = f
	ah = aP
	ai = cd
	goto c
bW:
	iE = m.Env.PyObject_GetAttr(m, j, dV)
	a = m.M
	g = iE
	goto bX
bY:
	dX = b + 68
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aQ
	iG = m.G9
	i = aQ
	d = bb
	l = aP
	k = aQ
	aR = aQ
	aS = aQ
i:
	if dD != 0 {
		dZ = base.B2i32(e == iG)
		goto aO
	}
	iH = m.G1
	dY = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= dY {
		dZ = dY
		goto aO
	}
	C = i
	s = d
	V = iH + 858
	W = 447
	D = l
	E = k
d:
	aH = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bw == bv {
		goto K
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < f1 {
		goto K
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = f2
	if f2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
K:
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f3
	bx = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bx == f3 {
		goto L
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < f4 {
		goto L
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = f5
	if f5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
L:
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f6
	by = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if by == f6 {
		goto M
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < f7 {
		goto M
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = f8
	if f8 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
M:
	f9 = *(*int32)(unsafe.Add(a, uint32(aH)+92))
	F = *(*int32)(unsafe.Add(a, uint32(f9)))
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(f9))) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cz
	if F == cz {
		goto bZ
	}
	jz = m.G5
	if F != jz {
		goto b0
	}
bZ:
	ga = 0
	if F == ga {
		goto N
	}
	gb = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gb {
		goto N
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gc
	if gc != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
N:
	gf = 0
	G = gf
	cC = ga
	H = gf
b1:
	Fn4475(m, aH, b+120, b+124, b+128)
	a = m.M
	gg = 467
	jA = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[831])))
	gh = Fn4589(m, s, jB)
	a = m.M
	if gh < 0 {
		bD = gg
		goto j
	}
	if gh == 0 {
		goto aP
	}
	jC = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[834])))
	jE = m.Env.PyObject_HasAttrWithError(m, h, jD)
	a = m.M
	switch jE + 1 {
	case 0:
		bD = gg
		goto j
	case 1:
		goto aP
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = h
	gi = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gi {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = gi + 1
b2:
	gj = 0
	aI = Fn4588(m, n, s, gj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aI
	gk = 468
	if aI == gj {
		bD = gk
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	aX = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aX
	jF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[834])))
	gl = 0
	aY = m.Env.PyObject_VectorcallMethod(m, jG, b+64, int32(-2147483646), gl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aY
	if aX == gl {
		goto O
	}
	gm = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < gm {
		goto O
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = gn
	if gn != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	gp = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gp {
		goto aQ
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gq
	if gq != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aQ:
	gr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gr
	if aY == gr {
		bD = gk
		goto j
	}
	gs = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gs {
		goto aR
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = gt
	if gt != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
aP:
	gu = *(*int32)(unsafe.Add(a, uint32(aH)+92))
	bz = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = cC
	if bz == 0 {
		goto P
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gv {
		goto P
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gw
	if gw != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
P:
	if H == 0 {
		goto Q
	}
	gx = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gx {
		goto Q
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gy
	if gy != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Q:
	if G == 0 {
		goto R
	}
	gz = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gz {
		goto R
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gA
	if gA != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
R:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bB == 0 {
		goto aS
	}
	jH = *(*int32)(unsafe.Add(a, uint32(bB)+20))
	if jH == aJ {
		goto aS
	}
	jI = m.Env.PyException_SetTraceback(m, bB, aJ)
	a = m.M
aS:
	bC = *(*int32)(unsafe.Add(a, uint32(aH)+88))
	*(*int32)(unsafe.Add(a, uint32(aH)+88)) = bB
	if bC == 0 {
		goto S
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gB {
		goto S
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gC
	if gC != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
S:
	if bA == 0 {
		goto T
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gD {
		goto T
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gE
	if gE != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
T:
	if aJ == 0 {
		goto U
	}
	gF = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gF {
		goto U
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gG
	if gG != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
U:
	gH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gH
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gH
	cH = C
	cI = b + 128
	cJ = g
	cK = s
	cL = V
	cM = W
	cN = f
	cO = D
	cP = E
	goto F
aT:
	fO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fO {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fO + 1
b3:
	cx = 0
	fP = 467
	fQ = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[831])))
	fR = Fn4589(m, d, js)
	a = m.M
	if cx <= fR {
		goto b4
	}
	ab = i
	ac = g
	ad = d
	t = cx
	ae = fQ + 858
	af = fP
	ag = f
	ah = T
	ai = U
	goto c
a:
	fH = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	bs = *(*int32)(unsafe.Add(a, uint32(fH)))
	jr = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(fH))) = jr
	bt = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bs == 0 {
		goto V
	}
	fI = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fI {
		goto V
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fJ
	if fJ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
V:
	if bu == 0 {
		goto W
	}
	fK = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fK {
		goto W
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = fL
	if fL != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
W:
	if bt == 0 {
		goto X
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fM {
		goto X
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = fN
	if fN != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
X:
	C = P
	s = S
	V = Q
	W = R
	D = q
	E = o
	goto d
aU:
	P = c
	Q = fG
	R = 462
	S = r
	goto a
b5:
	P = J
	Q = N
	R = L
	S = z
	goto a
aO:
	if dZ == 0 {
		q = l
		goto aV
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d0 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = d0 + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l
	p = Fn4584(m, e, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = p
	iI = m.G1
	d1 = 448
	if p != 0 {
		goto b7
	}
	C = i
	s = d
	V = iI + 858
	W = d1
	D = l
	E = k
	goto d
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	ee = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ee {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ee + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f
	iM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iN = m.G23
	if iM == iN {
		goto b9
	}
	ak = f
	bd = -2147483647
	I = 0
	be = dX
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	aA = Fn4480(m, ak, be, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aA
	if I == 0 {
		goto Z
	}
	ej = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ej {
		goto Z
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ek
	if ek != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	el = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < el {
		goto aW
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = em
	if em != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	iO = m.G1
	en = 451
	if aA != 0 {
		goto ca
	}
	C = i
	s = d
	V = iO + 858
	W = en
	D = q
	E = k
	goto d
b7:
	iJ = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(b)+140))
	d2 = Fn4585(m, aj, p)
	a = m.M
	if !(0 <= d2) {
		C = i
		s = d
		V = iJ + 858
		W = d1
		D = l
		E = k
		goto d
	}
	if d2 == 0 {
		goto cb
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < d3 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = d3 + 1
cc:
	iK = *(*int32)(unsafe.Add(a, uint32(p)))
	ce = aj
	cf = iK
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ce
	if 1073741823 < cf {
		goto aX
	}
	d6 = cf + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d6
	if d6 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aX:
	w = ce
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	d7 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < d7 {
		goto aY
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = d8
	if d8 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = w
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aT {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aT + 1
	if aT == 1073741823 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	if aT != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	d9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d9 {
		goto aZ
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ea
	if ea != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aZ:
	eb = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[831])))
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ec
	ed = Fn4586(m, w, iL)
	a = m.M
	if ec <= ed {
		goto cf
	}
	C = i
	s = d
	V = eb + 858
	W = 449
	D = w
	E = k
	goto d
cb:
	d4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if !(d4 < 1073741824) {
		*(*int32)(unsafe.Add(a, uint32(b)+136)) = p
		w = p
		goto ce
	}
	d5 = d4 + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = d5
	ce = p
	cf = d5
	goto cd
cf:
	if ed == 0 {
		q = w
		goto aV
	}
	T = w
	U = k
	goto aT
b9:
	ay = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ef {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = ef + 1
cg:
	eg = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eg {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = eg + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = az
	cg = 2
	ch = b + 64
	eh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eh {
		ak = az
		bd = cg
		I = ay
		be = ch
		goto Y
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ei
	if ei != 0 {
		ak = az
		bd = cg
		I = ay
		be = ch
		goto Y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ak = az
	bd = cg
	I = ay
	be = ch
	goto Y
ca:
	x = m.Env.PyMemoryView_FromObject(m, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = x
	iP = m.G1
	if x == 0 {
		C = i
		s = d
		V = iP + 858
		W = en
		D = q
		E = k
		goto d
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eo {
		goto a0
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ep
	if ep != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
a0:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eq
	if k == eq {
		goto ab
	}
	er = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < er {
		goto ab
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = es
	if es != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	iQ = m.G9
	if x == iQ {
		goto a1
	}
	iR = m.G10
	if x == iR {
		goto a1
	}
	iS = m.G5
	if x != iS {
		goto ci
	}
a1:
	iT = m.G9
	eu = base.B2i32(x == iT)
cj:
	if eu != 0 {
		goto ck
	}
	T = q
	U = x
	goto aT
ci:
	iU = m.G1
	et = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if 0 <= et {
		eu = et
		goto cj
	}
	C = i
	s = d
	V = iU + 858
	W = 452
	D = q
	E = x
	goto d
ck:
	J = i
	o = x
	z = d
	ev = aR
	ew = aS
cl:
	A = ev
	B = ew
k:
	aB = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iV = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	ci = iV
cm:
	al = *(*int32)(unsafe.Add(a, uint32(ci)))
	if al == 0 {
		goto cn
	}
	iW = m.G5
	if al != iW {
		goto co
	}
cn:
	ex = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	if ex != 0 {
		ci = ex
		goto cm
	}
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cj
	eA = cj
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eB {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eB + 1
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = g
	iY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iZ = m.G23
	if iY == iZ {
		goto cr
	}
	bf = -2147483647
	am = g
	K = 0
	bg = dX
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	c = Fn4480(m, am, bg, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	if K == 0 {
		goto ad
	}
	eG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eG {
		goto ad
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eH
	if eH != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	eI = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eI {
		goto a2
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eJ
	if eJ != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	if c != 0 {
		goto cs
	}
	L = 456
ct:
	i0 = m.G1
	if c != 0 {
		goto cu
	}
	N = i0 + 858
cv:
	if c == 0 {
		goto cw
	}
	if J == 0 {
		goto ae
	}
	eK = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eK {
		goto ae
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eL
	if eL != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	r = Fn4588(m, z, c, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = r
	i1 = m.G1
	if r != 0 {
		goto cx
	}
	P = c
	Q = i1 + 858
	R = 460
	S = z
	goto a
a3:
	goto b5
cy:
	fz = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	bp = *(*int32)(unsafe.Add(a, uint32(fz)))
	jq = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(fz))) = jq
	bq = *(*int32)(unsafe.Add(a, uint32(b)+120))
	br = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bp == 0 {
		goto af
	}
	fA = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fA {
		goto af
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fB
	if fB != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
af:
	if br == 0 {
		goto ag
	}
	fC = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fC {
		goto ag
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fD
	if fD != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ag:
	if bq == 0 {
		i = c
		d = r
		l = q
		k = o
		aR = A
		aS = B
		goto i
	}
	fE = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fE {
		i = c
		d = r
		l = q
		k = o
		aR = A
		aS = B
		goto i
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fF
	if fF != 0 {
		i = c
		d = r
		l = q
		k = o
		aR = A
		aS = B
		goto i
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	i = c
	d = r
	l = q
	k = o
	aR = A
	aS = B
	goto i
co:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = al
	ey = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ey {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = ey + 1
cz:
	ck = *(*int32)(unsafe.Add(a, uint32(al)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ck
	ez = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ez {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = ez + 1
cA:
	iX = m.Env.PyException_GetTraceback(m, al)
	a = m.M
	eA = iX
	goto cp
cr:
	aC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eC {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = eC + 1
cB:
	eD = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eD {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = eD + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aD
	cl = 2
	cm = b + 64
	eE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eE {
		bf = cl
		am = aD
		K = aC
		bg = cm
		goto ac
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eF
	if eF != 0 {
		bf = cl
		am = aD
		K = aC
		bg = cm
		goto ac
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	bf = cl
	am = aD
	K = aC
	bg = cm
	goto ac
cs:
	L = A
	goto ct
cu:
	N = B
	goto cv
cw:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cq
	jc = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(aB)+88))
	jd = m.G70
	fe = 456
	if fd != 0 {
		goto cD
	}
	P = J
	Q = jc + 858
	R = fe
	S = z
	goto a
cx:
	eM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eM {
		goto a4
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eN
	if eN != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	i2 = m.G1
	cn = 461
	eO = m.Env.PyObject_Size(m, o)
	a = m.M
	if eO == -1 {
		P = c
		Q = i2 + 858
		R = cn
		S = r
		goto a
	}
	aE = m.Env.PyLong_FromSsize_t(m, eO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aE
	i3 = m.G1
	if aE == 0 {
		P = c
		Q = i3 + 858
		R = cn
		S = r
		goto a
	}
	i4 = m.G1
	eP = Fn4579(m, c, aE)
	a = m.M
	if !(0 <= eP) {
		P = c
		Q = i4 + 858
		R = cn
		S = r
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eQ {
		goto a5
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eR
	if eR != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
a5:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eS
	if eP == eS {
		goto cy
	}
	eT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eT {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eT + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	i5 = m.G5
	if c != i5 {
		goto cF
	}
	bh = 0
ah:
	e0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e0 {
		goto a6
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e1
	if e1 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	cp = m.Env.PySequence_GetSlice(m, o, bh, int32(2147483647))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cp
	jb = m.G1
	if cp != 0 {
		goto cG
	}
	fG = jb + 858
	goto aU
cF:
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(i6)+87)))
	if i7&1 == 0 {
		goto cH
	}
	eU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eV = int32(uint32(eU) >> 3)
	switch eV {
	case 0:
		bh = eV
		goto ah
	case 1:
		goto cI
	default:
	}
	i8 = m.Env.PyLong_AsSsize_t(m, c)
	a = m.M
	aF = i8
l:
	if aF != -1 {
		bh = aF
		goto ah
	}
cJ:
	i9 = m.G1
	ja = m.Env.PyErr_Occurred(m)
	a = m.M
	if ja == 0 {
		goto cK
	}
	fG = i9 + 858
	goto aU
cH:
	aU = m.Env.PyNumber_Index(m, c)
	a = m.M
	if aU == 0 {
		goto cJ
	}
	co = Fn4600(m, aU)
	a = m.M
	eY = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eY {
		aF = co
		goto l
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eZ
	if eZ != 0 {
		aF = co
		goto l
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	aF = co
	goto l
cI:
	eW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if eU&2 != 0 {
		goto cL
	}
	eX = eW
cM:
	aF = eX
	goto l
cL:
	eX = 0 - eW
	goto cM
cK:
	bh = -1
	goto ah
cG:
	e2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < e2 {
		goto a7
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = e3
	if e3 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
a7:
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = e4
	bi = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bi == e4 {
		goto ai
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < e5 {
		goto ai
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = e6
	if e6 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
ai:
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e7
	bj = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bj == e7 {
		goto aj
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < e8 {
		goto aj
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = e9
	if e9 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aj:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fa
	bk = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bk == fa {
		goto ak
	}
	fb = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fb {
		goto ak
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fc
	if fc != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	J = c
	o = cp
	z = r
	ev = L
	ew = N
	goto cl
cD:
	an = *(*int32)(unsafe.Add(a, uint32(fd)+4))
	O = *(*int32)(unsafe.Add(a, uint32(jd)))
	if an == O {
		goto al
	}
	je = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(je)+84))
	if ff&67108864 == 0 {
		goto cN
	}
	jf = Fn4496(m, an, O)
	a = m.M
	cu = jf
a8:
	if cu == 0 {
		goto a3
	}
al:
	jo = m.G1
	Fn4474(m, jo+61557, L, N)
	a = m.M
	Fn4475(m, aB, b+132, b+136, b+140)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(b)+132))
	fk = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < fk {
		goto a9
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = fl
	if fl != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	cw = *(*int32)(unsafe.Add(a, uint32(b)+136))
	fm = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < fm {
		goto ba
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = fn
	if fn != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
ba:
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fo
	bl = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bl == fo {
		goto am
	}
	fp = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fp {
		goto am
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fq
	if fq != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
am:
	fr = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	bm = *(*int32)(unsafe.Add(a, uint32(fr)))
	jp = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(fr))) = jp
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fs
	bn = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bm == fs {
		goto an
	}
	ft = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ft {
		goto an
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fu
	if fu != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
an:
	if bo == 0 {
		goto ao
	}
	fv = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fv {
		goto ao
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fw
	if fw != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ao:
	if bn == 0 {
		A = L
		B = N
		goto k
	}
	fx = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fx {
		A = L
		B = N
		goto k
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fy
	if fy != 0 {
		A = L
		B = N
		goto k
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	A = L
	B = N
	goto k
cN:
	jg = *(*int32)(unsafe.Add(a, uint32(an)+4))
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+84))
	if -1 < jh {
		goto m
	}
	if -1 < ff {
		goto m
	}
	ji = *(*int32)(unsafe.Add(a, uint32(an)+84))
	if ji&1073741824 == 0 {
		goto m
	}
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(O)+87)))
	if jj&64 == 0 {
		goto m
	}
	cr = *(*int32)(unsafe.Add(a, uint32(an)+172))
	if cr == 0 {
		goto cO
	}
	jk = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	if 1 <= fg {
		goto cP
	}
	P = J
	Q = jk + 858
	R = fe
	S = z
	goto a
m:
	jn = m.Env.PyErr_GivenExceptionMatches(m, an, O)
	a = m.M
	cu = jn
	goto a8
cO:
	ct = an
cQ:
	if ct == 0 {
		goto cR
	}
	fj = *(*int32)(unsafe.Add(a, uint32(ct)+128))
	if fj != O {
		ct = fj
		goto cQ
	}
	goto al
cP:
	fh = fg
	cs = cr + 16
cS:
	jl = *(*int32)(unsafe.Add(a, uint32(cs)))
	if jl == O {
		goto al
	}
	fi = fh + -1
	if fi != 0 {
		fh = fi
		cs = cs + 4
		goto cS
	}
	goto a3
cR:
	jm = m.G21
	cu = base.B2i32(O == jm)
	goto a8
b4:
	if fR == 0 {
		ao = i
		ap = d
		aq = g
		u = b
		ar = d
		as = f
		at = T
		au = U
		goto v
	}
	fS = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[834])))
	ju = m.Env.PyObject_HasAttrWithError(m, h, jt)
	a = m.M
	switch ju + 1 {
	case 0:
		ab = i
		ac = g
		ad = d
		t = cx
		ae = fS + 858
		af = fP
		ag = f
		ah = T
		ai = U
		goto c
	case 1:
		ao = i
		ap = d
		aq = g
		u = b
		ar = d
		as = f
		at = T
		au = U
		goto v
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h
	fT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fT {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = fT + 1
cT:
	fU = 0
	aG = Fn4588(m, n, d, fU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aG
	jv = m.G1
	fV = 468
	if aG == 0 {
		ab = i
		ac = g
		ad = d
		t = fU
		ae = jv + 858
		af = fV
		ag = f
		ah = T
		ai = U
		goto c
	}
	fW = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fW
	jw = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[834])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aG
	cy = 0
	aV = m.Env.PyObject_VectorcallMethod(m, jx, b+64, int32(-2147483646), cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aV
	Fn4460(m, fW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cy
	fX = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fX {
		goto bb
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fY
	if fY != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	jy = m.G1
	if aV == 0 {
		ab = i
		ac = g
		ad = d
		t = cy
		ae = jy + 858
		af = fV
		ag = f
		ah = T
		ai = U
		goto c
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fZ {
		goto bc
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = f0
	if f0 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	ao = i
	ap = d
	aq = g
	u = b
	ar = d
	as = f
	at = T
	au = U
	goto v
b0:
	cA = *(*int32)(unsafe.Add(a, uint32(F)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < gd {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = gd + 1
cU:
	aW = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if aW != 0 {
		goto cV
	}
	cB = 0
bd:
	G = cB
	cC = F
	H = cA
	goto b1
cV:
	ge = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ge {
		cB = aW
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = ge + 1
	cB = aW
	goto bd
j:
	gI = *(*int32)(unsafe.Add(a, uint32(aH)+92))
	bE = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = cC
	if bE == 0 {
		goto ap
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gJ {
		goto ap
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gK
	if gK != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
ap:
	if H == 0 {
		goto aq
	}
	gL = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gL {
		goto aq
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gM
	if gM != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aq:
	if G == 0 {
		goto ar
	}
	gN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gN {
		goto ar
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gO
	if gO != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ar:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bF == 0 {
		goto as
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gP {
		goto as
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gQ
	if gQ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
as:
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gR
	bG = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bG == gR {
		goto at
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gS {
		goto at
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gT
	if gT != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	jJ = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bH != 0 {
		goto cW
	}
	bI = jJ + 858
au:
	cH = C
	cI = b + 128
	cJ = g
	cK = s
	cL = bI
	cM = bD
	cN = f
	cO = D
	cP = E
	goto F
cW:
	jK = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(bH)))
	if !(gU <= 1073741823) {
		bI = jK + 858
		goto au
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gV
	jL = m.G1
	if gV != 0 {
		bI = jL + 858
		goto au
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	jM = m.G1
	bI = jM + 858
	goto au
}
func Fn7640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cX, hH, b, hI, bV, bW, cY, hJ, hK, N, ba, hL, hM, hN, bb, cZ int32
	var c, bc, c0, hO, bX, hP, aC, c1, bd, hQ, hR, hS, c2, c3, c4, hT int32
	var hU, hV, c5, bY, c6, O, hW, c7, hX, c8, hY, hZ, P, aD, Q, c9 int32
	var da, db, h0, bZ, h1, aE, dc, dd, h2, h3, h4, de, b0, aF, df, be int32
	var h5, h6, dg, b1, aG, dh, di, aj, dj, dk, dl, dm, dn, h7, b2, h8 int32
	var aH, do, dp, h9, ia, ib, dq, b3, aI, dr, bf, ic, id, ds, b4, aJ int32
	var dt, du, R, dv, dw, dx, dy, b5, ak, ie, b6, S, ig, dz, b7, dA int32
	var b8, dB, ih, al, r, s, dC, dD, ii, b9, ij, aK, dE, dF, ik, il int32
	var im, ca, E, in, dG, io, dH, ip, iq, i, dI, dJ, dK, ir, is, am int32
	var an, dL, dM, cb, cc, dN, dO, F, T, bg, bh, j, dP, dQ, dR, dS int32
	var dT, dU, dV, dW, dX, dY, dZ, d0, bi, it, cd, U, iu, d1, ce, d2 int32
	var bj, d3, d4, d5, bk, d6, d7, d8, bl, d9, ea, e, bm, eb, ec, ed int32
	var bn, iv, aL, V, G, iw, ee, ix, iy, iz, iA, iB, cf, ef, eg, cg int32
	var iC, eh, ch, ei, iD, iE, ci, iF, cj, ej, iG, W, H, iH, ek, iI int32
	var iJ, iK, iL, iM, ck, el, em, cl, iN, en, cm, eo, iO, iP, cn, bo int32
	var iQ, co, iR, aM, ep, eq, iS, iT, iU, er, t, iV, es, iW, et, iX int32
	var iY, f, cp, eu, ev, ew, iZ, i0, ex, k, ey, cq, ez, eA, eB, i1 int32
	var i2, i3, i4, bp, eC, eD, eE, eF, eG, cr, i5, eH, i6, i7, i8, i9 int32
	var ja, jb, jc, jd, je, jf, jg, bq, eI, ao, br, bs, jh, ji, bt, eJ int32
	var eK, eL, eM, eN, eO, eP, eQ, cs, eR, jj, ap, u, v, eS, eT, jk int32
	var ct, jl, aN, eU, eV, jm, jn, jo, cu, X, jp, eW, jq, eX, jr, js int32
	var l, eY, eZ, e0, e1, jt, ju, aq, ar, e2, e3, cv, cw, e4, e5, bu int32
	var I, bv, Y, d, e6, e7, e8, e9, fa, cx, fb, jv, cy, jw, aO, fc int32
	var fd, jx, jy, jz, cz, Z, jA, fe, jB, ff, jC, jD, n, bw, fg, fh int32
	var jE, fi, jF, fj, jG, jH, aa, jI, jJ, bx, by, fk, fl, fm, fn, aP int32
	var as, fo, fp, o, fq, fr, fs, ft, fu, fv, fw, jK, jL, jM, jN, fx int32
	var fy, fz, fA, cA, jO, fB, jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY int32
	var jZ, aQ, fC, fD, fE, fF, fG, fH, aR, cB, fI, fJ, ab, fK, j0, j1 int32
	var j2, fL, at, fM, fN, fO, cC, j3, j4, au, fP, fQ, fR, fS, cD, cE int32
	var fT, fU, aS, aT, aU, g, h, bz, fV, fW, av, aw, ac, cF, fX, bA int32
	var fY, fZ, f0, bB, f1, f2, J, bC, f3, f4, f5, f6, j5, ad, K, j6 int32
	var f7, j7, j8, j9, ka, kb, cG, f8, cH, f9, kc, ga, cI, gb, kd, ke int32
	var cJ, bD, kf, cK, kg, aV, gc, gd, kh, ki, kj, ge, w, kk, gf, kl int32
	var gg, km, kn, x, gh, gi, gj, ko, kp, cL, cM, gk, gl, gm, gn, ax int32
	var aW, gp, gq, kq, gr, gs, gt, gu, bE, gv, gw, gx, gy, ay, bF, bG int32
	var kr, ks, bH, gz, gA, gB, gC, gD, gE, bI, y, z, gF, bJ, gG, gH int32
	var gI, gJ, gK, gL, gM, A, gN, kt, ku, gO, kv, gP, aX, gQ, gR, gS int32
	var kw, kx, az, gT, gU, cN, gV, cO, cP, gW, gX, gY, cQ, ky, gZ, kz int32
	var kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, bK, B, g0, kK, kL, g1 int32
	var kM, g2, aY, g3, g4, g5, kN, kO, aA, g6, g7, cR, g8, cS, cT, g9 int32
	var ha, ae, af, hb, p, q, cU, cV, cW, aZ, a0, a1, a2, hc, bL, hd int32
	var he, hf, hg, hh, hi, hj, C, D, a3, bM, bN, L, bO, ag, ah, bP int32
	var ai, bQ, hk, hl, bR, hm, hn, bS, ho, hp, bT, hq, hr, hs, ht, hu int32
	var hv, hw, hx, hy, a4, a5, a6, aB, a7, hz, hA, hB, hC, hD, hE, bU int32
	var hF, hG, a8, a9 int32
	var kP int64
	_, _, _, _ = hN, hS, ji, ks
	cX = 0
	hH = m.G0
	b = hH - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cX
	hI = m.G1
	kP = *(*int64)(unsafe.Add(a, uint32(hI)+uint32(_consts[838])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kP
	if l3 == cX {
		goto al
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bV < 0 {
		goto f
	}
	if bV == 0 {
		goto al
	}
	switch l2 {
	case 0:
		goto am
	case 1:
		goto bd
	default:
	}
be:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	bd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bd + 56990
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bd + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bd + 100125
	hQ = m.G15
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = m.Env.PyErr_Format(m, hR, bd+99579, b)
	a = m.M
f:
	c6 = m.G1
	Fn7374(m, c6+56970, 303, c6+1651)
	a = m.M
	a8 = 0
	a9 = b
k:
	m.G0 = a9 + 96
	return a8
an:
	if a7 == 0 {
		goto q
	}
	hz = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < hz {
		goto q
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = hA
	if hA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
q:
	if a4 == 0 {
		goto r
	}
	hB = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < hB {
		goto r
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = hC
	if hC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
r:
	if a6 == 0 {
		goto s
	}
	hD = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hD {
		goto s
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = hE
	if hE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
s:
	bU = *(*int32)(unsafe.Add(a, uint32(aB)+52))
	if bU == 0 {
		a8 = a5
		a9 = aB
		goto k
	}
	hF = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hF {
		a8 = a5
		a9 = aB
		goto k
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = hG
	if hG != 0 {
		a8 = a5
		a9 = aB
		goto k
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	a8 = a5
	a9 = aB
	goto k
l:
	bQ = *(*int32)(unsafe.Add(a, uint32(L)+92))
	if bQ == 0 {
		goto t
	}
	hk = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hk {
		goto t
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hl
	if hl != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
t:
	bR = *(*int32)(unsafe.Add(a, uint32(L)+88))
	if bR == 0 {
		goto u
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hm {
		goto u
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hn
	if hn != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
u:
	bS = *(*int32)(unsafe.Add(a, uint32(L)+84))
	if bS == 0 {
		goto v
	}
	ho = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ho {
		goto v
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = hp
	if hp != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
v:
	bT = *(*int32)(unsafe.Add(a, uint32(L)+80))
	if bT == 0 {
		goto w
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hq {
		goto w
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hr
	if hr != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
w:
	if ag == 0 {
		goto x
	}
	hs = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hs {
		goto x
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ht
	if ht != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
x:
	if ai == 0 {
		goto y
	}
	hu = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hu {
		goto y
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hv
	if hv != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
y:
	if ah == 0 {
		goto z
	}
	hw = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hw {
		goto z
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hx
	if hx != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
z:
	hy = m.G1
	Fn7374(m, hy+56970, bP, hy+1651)
	a = m.M
	a4 = bM
	a5 = 0
	a6 = bN
	aB = L
	a7 = bO
	goto an
b:
	a3 = 0
	bM = a3
	bN = a3
	L = b
	bO = a3
	ag = a3
	ah = C
	bP = D
	ai = a3
	goto l
ao:
	hW = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[839])))
	hX = *(*int32)(unsafe.Add(a, uint32(O)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(hX)+72))
	if c8 == 0 {
		goto bf
	}
	hY = m.T0[c8].(func(*base.Module, int32, int32) int32)(m, O, c7)
	a = m.M
	P = hY
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	aD = 0
	Q = 304
	if P == aD {
		C = aD
		D = Q
		goto b
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < c9 {
		goto ap
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = da
	if da != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ap:
	db = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[840])))
	bZ = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[841])))
	h1 = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, h0, bZ, h1)
	a = m.M
	if aE == 0 {
		goto bh
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dc {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = dc + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aE
	aF = aE
bj:
	df = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[842])))
	h5 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[843])))
	h6 = m.Env.PyObject_GetOptionalAttr(m, aF, h5, b+64)
	a = m.M
	if h6 != 0 {
		goto bk
	}
	dg = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < dg {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = dg + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = be
	aG = be
bm:
	dh = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dh {
		goto aq
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = di
	if di != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aq:
	aj = Fn7372(m, P, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aj
	if aj == 0 {
		C = aD
		D = Q
		goto b
	}
	dj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dj {
		goto ar
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dk
	if dk != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	dl = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dl {
		goto as
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dm
	if dm != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
as:
	dn = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[840])))
	b2 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[841])))
	h8 = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, h7, b2, h8)
	a = m.M
	if aH == 0 {
		goto bn
	}
	do = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < do {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = do + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aH
	aI = aH
bp:
	dr = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[842])))
	ic = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[844])))
	id = m.Env.PyObject_GetOptionalAttr(m, aI, ic, b+64)
	a = m.M
	if id != 0 {
		goto bq
	}
	ds = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ds {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = ds + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bf
	aJ = bf
bs:
	dt = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dt {
		goto at
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = du
	if du != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
at:
	R = Fn7372(m, aj, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	if R == 0 {
		goto A
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dv {
		goto au
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dw
	if dw != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
au:
	dx = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dx {
		goto av
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dy
	if dy != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
av:
	b5 = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	ak = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ie = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	b6 = ie
bt:
	S = *(*int32)(unsafe.Add(a, uint32(b6)))
	if S == 0 {
		goto bu
	}
	ig = m.G5
	if S != ig {
		goto bv
	}
bu:
	dz = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	if dz != 0 {
		b6 = dz
		goto bt
	}
	b7 = 0
	al = b7
	r = b7
	s = b7
bw:
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dC
	dD = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[840])))
	b9 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[841])))
	ij = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, ii, b9, ij)
	a = m.M
	if aK == dC {
		goto bx
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dE {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = dE + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK
	E = aK
bz:
	in = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[845])))
	io = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(io)+72))
	if dH == 0 {
		goto bA
	}
	ip = m.T0[dH].(func(*base.Module, int32, int32) int32)(m, E, dG)
	a = m.M
	i = ip
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	if i == 0 {
		bj = E
		goto aw
	}
	dI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dI {
		goto ax
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dJ
	if dJ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ax:
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dK
	ir = *(*int32)(unsafe.Add(a, uint32(i)+4))
	is = m.G23
	if ir == is {
		goto bC
	}
	F = dK
	T = i
	bg = -2147483646
	bh = b5
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	j = Fn7365(m, T, bh, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	if F == 0 {
		goto C
	}
	dP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dP {
		goto C
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dQ
	if dQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	dR = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dR {
		goto ay
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dS
	if dS != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ay:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dT
	if j == dT {
		goto bD
	}
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dU
	if r == dU {
		goto D
	}
	dV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dV {
		goto D
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dW
	if dW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	if al == 0 {
		goto E
	}
	dX = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dX {
		goto E
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dY
	if dY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
E:
	if s == 0 {
		goto F
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dZ {
		goto F
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d0
	if d0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
F:
	bi = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	it = *(*int32)(unsafe.Add(a, uint32(bi)+92))
	cd = it
bE:
	U = *(*int32)(unsafe.Add(a, uint32(cd)))
	if U == 0 {
		goto bF
	}
	iu = m.G5
	if U != iu {
		goto bG
	}
bF:
	d1 = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	if d1 != 0 {
		cd = d1
		goto bE
	}
	ce = 0
	ap = ce
	u = ce
	v = ce
bH:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eS
	eT = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[840])))
	ct = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[841])))
	jl = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, jk, ct, jl)
	a = m.M
	if aN == eS {
		goto bI
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eU {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = eU + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aN
	X = aN
bK:
	jp = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[846])))
	jq = *(*int32)(unsafe.Add(a, uint32(X)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(jq)+72))
	if eX == 0 {
		goto bL
	}
	jr = m.T0[eX].(func(*base.Module, int32, int32) int32)(m, X, eW)
	a = m.M
	l = jr
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	eY = 314
	if l != 0 {
		goto bN
	}
	ac = eY
	cF = 0
az:
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fX
	bA = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bA == fX {
		goto G
	}
	fY = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fY {
		goto G
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = fZ
	if fZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
G:
	f0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f0
	bB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bB == f0 {
		goto H
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < f1 {
		goto H
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = f2
	if f2 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
H:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	bC = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bC == J {
		goto I
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < f3 {
		goto I
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = f4
	if f4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
I:
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(bi)+88))
	j5 = m.G65
	if f6 == f5 {
		y = ac
		z = J
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f6)+4))
	K = *(*int32)(unsafe.Add(a, uint32(j5)))
	if ad == K {
		goto J
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(j6)+84))
	if f7&67108864 == 0 {
		goto bO
	}
	j7 = Fn7635(m, ad, K)
	a = m.M
	cJ = j7
aA:
	if cJ == 0 {
		y = ac
		z = J
		goto c
	}
J:
	bD = m.G1
	Fn7374(m, bD+56970, ac, bD+1651)
	a = m.M
	Fn7616(m, bi, b+84, b+92, b+88)
	a = m.M
	kf = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[840])))
	cK = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[841])))
	kg = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	aV = m.Env.X_PyDict_GetItem_KnownHash(m, kf, cK, kg)
	a = m.M
	if aV == 0 {
		goto bP
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gc {
		w = aV
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = gc + 1
	w = aV
aB:
	kk = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[847])))
	kl = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(kl)+72))
	if gg == 0 {
		goto bQ
	}
	km = m.T0[gg].(func(*base.Module, int32, int32) int32)(m, w, gf)
	a = m.M
	x = km
bR:
	gh = 318
	if x != 0 {
		goto bS
	}
	y = gh
	z = w
c:
	gF = *(*int32)(unsafe.Add(a, uint32(bi)+92))
	bJ = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = ap
	if bJ == 0 {
		goto K
	}
	gG = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gG {
		goto K
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gH
	if gH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
K:
	if v == 0 {
		goto L
	}
	gI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gI {
		goto L
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gJ
	if gJ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
L:
	gK = 0
	if u == gK {
		goto M
	}
	gL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gL {
		goto M
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gM
	if gM != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
M:
	bM = j
	bN = cF
	L = b
	bO = R
	ag = 0
	ah = gK
	bP = y
	ai = z
	goto l
bT:
	c4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c4 == 0 {
		goto aC
	}
	hT = m.G18
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = m.Env.PyErr_GivenExceptionMatches(m, c4, hU)
	a = m.M
	if hV != 0 {
		goto bU
	}
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c5
	C = c5
	D = 304
	goto b
bV:
	if N == 0 {
		goto f
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c2 {
		goto f
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c3
	if c3 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto f
N:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bc
	c0 = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[840])))
	bX = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[841])))
	hP = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, hO, bX, hP)
	a = m.M
	if aC == bc {
		goto bT
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < c1 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = c1 + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aC
	O = aC
	goto ao
al:
	if l2 != 1 {
		goto be
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	cZ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cZ {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cZ + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bb
	c = bb
	goto N
am:
	hJ = m.G1
	hK = Fn7584(m, l3, l1+l2<<2, b+64, b+52, l2, bV, hJ+56990)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if hK < 0 {
		goto bV
	}
	if l2 != 0 {
		c = N
		goto N
	}
	if N != 0 {
		c = N
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ba = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ba + 56990
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ba + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ba + 100125
	hL = m.G15
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = m.Env.PyErr_Format(m, hM, ba+99579, b+32)
	a = m.M
	goto f
bd:
	bW = *(*int32)(unsafe.Add(a, uint32(l1)))
	cY = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < cY {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = cY + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bW
	goto am
aC:
	bY = Fn7381(m, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bY
	if bY != 0 {
		O = bY
		goto ao
	}
	C = 0
	D = 304
	goto b
bU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aC
bf:
	hZ = m.Env.PyObject_GetAttr(m, O, c7)
	a = m.M
	P = hZ
	goto bg
bh:
	dd = m.Env.PyErr_Occurred(m)
	a = m.M
	if dd == 0 {
		goto aD
	}
	h2 = m.G18
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = m.Env.PyErr_GivenExceptionMatches(m, dd, h3)
	a = m.M
	if h4 != 0 {
		goto bZ
	}
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = de
	C = de
	D = Q
	goto b
aD:
	b0 = Fn7381(m, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b0
	if b0 == 0 {
		C = aD
		D = Q
		goto b
	}
	aF = b0
	goto bj
bZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
bk:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b1
	if b1 == 0 {
		C = aD
		D = Q
		goto b
	}
	aG = b1
	goto bm
A:
	C = 0
	D = Q
	goto b
bn:
	dp = m.Env.PyErr_Occurred(m)
	a = m.M
	if dp == 0 {
		goto aE
	}
	h9 = m.G18
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = m.Env.PyErr_GivenExceptionMatches(m, dp, ia)
	a = m.M
	if ib != 0 {
		goto b0
	}
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dq
	C = dq
	D = Q
	goto b
aE:
	b3 = Fn7381(m, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b3
	if b3 == 0 {
		goto A
	}
	aI = b3
	goto bp
b0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aE
bq:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b4
	if b4 == 0 {
		goto A
	}
	aJ = b4
	goto bs
bv:
	dA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dA {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = dA + 1
b1:
	b8 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < dB {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = dB + 1
b2:
	ih = m.Env.PyException_GetTraceback(m, S)
	a = m.M
	al = S
	r = b8
	s = ih
	goto bw
i:
	hc = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	bL = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = al
	if bL == 0 {
		goto O
	}
	hd = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hd {
		goto O
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = he
	if he != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
O:
	if r == 0 {
		goto P
	}
	hf = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hf {
		goto P
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hg
	if hg != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
P:
	hh = 0
	if s == hh {
		goto Q
	}
	hi = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hi {
		goto Q
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hj
	if hj != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Q:
	bM = 0
	bN = hh
	L = b
	bO = R
	ag = aZ
	ah = a0
	bP = a1
	ai = a2
	goto l
R:
	aZ = 0
	a0 = cU
	a1 = cV
	a2 = cW
	goto i
a:
	cU = p
	cV = q
	cW = 0
	goto R
e:
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(ae))) = hb
	p = hb
	q = af
	goto a
m:
	gY = m.G1
	Fn7374(m, gY+56970, 306, gY+1651)
	a = m.M
	Fn7616(m, ak, b+84, b+80, b+88)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ky = m.G14
	if cQ != ky {
		goto b3
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gZ {
		B = c
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gZ + 1
	B = c
aF:
	g0 = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[848])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kK
	kL = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[849])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = kL
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	g1 = 308
	kM = *(*int32)(unsafe.Add(a, uint32(B)+8))
	g2 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	aY = Fn7641(m, b+64, 3, kM+29, g2<<25>>31+int32(uint32(g2)>>2)&7)
	a = m.M
	if aY != 0 {
		goto b4
	}
	cU = e
	cV = g1
	cW = B
	goto R
aG:
	p = e
	q = 310
	goto a
S:
	gN = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[848])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kt
	ku = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[850])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ku
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	gO = 311
	kv = *(*int32)(unsafe.Add(a, uint32(A)+8))
	gP = *(*int32)(unsafe.Add(a, uint32(A)+16))
	aX = Fn7641(m, b+64, 3, kv+28, gP<<25>>31+int32(uint32(gP)>>2)&7)
	a = m.M
	if aX != 0 {
		goto b5
	}
	cU = A
	cV = gO
	cW = 0
	goto R
bG:
	eQ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eQ {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = eQ + 1
b6:
	cs = *(*int32)(unsafe.Add(a, uint32(U)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < eR {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = eR + 1
b7:
	jj = m.Env.PyException_GetTraceback(m, U)
	a = m.M
	ap = U
	u = jj
	v = cs
	goto bH
g:
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d5
	bk = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bk == d5 {
		goto T
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < d6 {
		goto T
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = d7
	if d7 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
T:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d8
	bl = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bl == d8 {
		goto U
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < d9 {
		goto U
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = ea
	if ea != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
U:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	bm = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bm == e {
		goto V
	}
	eb = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < eb {
		goto V
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ec
	if ec != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
V:
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ed
	bn = *(*int32)(unsafe.Add(a, uint32(ak)+88))
	iv = m.G62
	aL = 306
	if bn == ed {
		p = e
		q = aL
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	G = *(*int32)(unsafe.Add(a, uint32(iv)))
	if V == G {
		goto m
	}
	iw = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(iw)+84))
	if ee&67108864 == 0 {
		goto b8
	}
	ix = Fn7635(m, V, G)
	a = m.M
	ci = ix
aH:
	if ci != 0 {
		goto m
	}
	iF = *(*int32)(unsafe.Add(a, uint32(ak)+88))
	cj = iF
b9:
	if cj == 0 {
		p = e
		q = aL
		goto a
	}
	ej = cj
ca:
	iG = m.G66
	W = *(*int32)(unsafe.Add(a, uint32(ej)+4))
	H = *(*int32)(unsafe.Add(a, uint32(iG)))
	if W == H {
		goto W
	}
	iH = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(iH)+84))
	if ek&67108864 == 0 {
		goto cb
	}
	iI = Fn7635(m, W, H)
	a = m.M
	cn = iI
aI:
	if cn == 0 {
		p = e
		q = aL
		goto a
	}
W:
	bo = m.G1
	Fn7374(m, bo+56970, 306, bo+1651)
	a = m.M
	Fn7616(m, ak, b+88, b+80, b+84)
	a = m.M
	iQ = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[840])))
	co = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[841])))
	iR = *(*int32)(unsafe.Add(a, uint32(co)+12))
	aM = m.Env.X_PyDict_GetItem_KnownHash(m, iQ, co, iR)
	a = m.M
	if aM == 0 {
		goto cc
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ep {
		t = aM
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = ep + 1
	t = aM
aJ:
	iV = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[851])))
	iW = *(*int32)(unsafe.Add(a, uint32(t)+4))
	et = *(*int32)(unsafe.Add(a, uint32(iW)+72))
	if et == 0 {
		goto cd
	}
	iX = m.T0[et].(func(*base.Module, int32, int32) int32)(m, t, es)
	a = m.M
	f = iX
ce:
	cp = 310
	if f != 0 {
		goto cf
	}
	aZ = t
	a0 = e
	a1 = cp
	a2 = 0
	goto i
bx:
	dF = m.Env.PyErr_Occurred(m)
	a = m.M
	if dF == 0 {
		goto cg
	}
	ik = m.G18
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	im = m.Env.PyErr_GivenExceptionMatches(m, dF, il)
	a = m.M
	if im == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cg:
	ca = Fn7381(m, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ca
	if ca == 0 {
		goto g
	}
	E = ca
	goto bz
bA:
	iq = m.Env.PyObject_GetAttr(m, E, dG)
	a = m.M
	i = iq
	goto bB
aw:
	d3 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < d3 {
		goto g
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = d4
	if d4 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	goto g
bC:
	am = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = am
	an = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dL {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dL + 1
ch:
	dM = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dM {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dM + 1
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an
	cb = 3
	cc = b + 64
	dN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dN {
		F = am
		T = an
		bg = cb
		bh = cc
		goto B
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dO
	if dO != 0 {
		F = am
		T = an
		bg = cb
		bh = cc
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	F = am
	T = an
	bg = cb
	bh = cc
	goto B
bD:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if d2 == 0 {
		goto g
	}
	bj = d2
	goto aw
b8:
	iy = *(*int32)(unsafe.Add(a, uint32(V)+4))
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+84))
	if -1 < iz {
		goto n
	}
	if -1 < ee {
		goto n
	}
	iA = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if iA&1073741824 == 0 {
		goto n
	}
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(G)+87)))
	if iB&64 == 0 {
		goto n
	}
	cf = *(*int32)(unsafe.Add(a, uint32(V)+172))
	if cf == 0 {
		goto cj
	}
	ef = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	if ef < 1 {
		ej = bn
		goto ca
	}
	eg = ef
	cg = cf + 16
ck:
	iC = *(*int32)(unsafe.Add(a, uint32(cg)))
	if iC == G {
		goto m
	}
	eh = eg + -1
	if eh == 0 {
		cj = bn
		goto b9
	}
	eg = eh
	cg = cg + 4
	goto ck
n:
	iE = m.Env.PyErr_GivenExceptionMatches(m, V, G)
	a = m.M
	ci = iE
	goto aH
cj:
	ch = V
cl:
	if ch == 0 {
		goto cm
	}
	ei = *(*int32)(unsafe.Add(a, uint32(ch)+128))
	if ei == G {
		goto m
	}
	ch = ei
	goto cl
cm:
	iD = m.G21
	ci = base.B2i32(G == iD)
	goto aH
cb:
	iJ = *(*int32)(unsafe.Add(a, uint32(W)+4))
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+84))
	if -1 < iK {
		goto o
	}
	if -1 < ek {
		goto o
	}
	iL = *(*int32)(unsafe.Add(a, uint32(W)+84))
	if iL&1073741824 == 0 {
		goto o
	}
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(H)+87)))
	if iM&64 == 0 {
		goto o
	}
	ck = *(*int32)(unsafe.Add(a, uint32(W)+172))
	if ck == 0 {
		goto cn
	}
	el = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	if el < 1 {
		p = e
		q = aL
		goto a
	}
	em = el
	cl = ck + 16
co:
	iN = *(*int32)(unsafe.Add(a, uint32(cl)))
	if iN == H {
		goto W
	}
	en = em + -1
	if en == 0 {
		p = e
		q = aL
		goto a
	}
	em = en
	cl = cl + 4
	goto co
o:
	iP = m.Env.PyErr_GivenExceptionMatches(m, W, H)
	a = m.M
	cn = iP
	goto aI
cn:
	cm = W
cp:
	if cm == 0 {
		goto cq
	}
	eo = *(*int32)(unsafe.Add(a, uint32(cm)+128))
	if eo != H {
		cm = eo
		goto cp
	}
	goto W
cq:
	iO = m.G21
	cn = base.B2i32(H == iO)
	goto aI
cc:
	eq = m.Env.PyErr_Occurred(m)
	a = m.M
	if eq == 0 {
		goto cr
	}
	iS = m.G18
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	iU = m.Env.PyErr_GivenExceptionMatches(m, eq, iT)
	a = m.M
	if iU == 0 {
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cr:
	er = Fn7381(m, co)
	a = m.M
	if er == 0 {
		goto aG
	}
	t = er
	goto aJ
cd:
	iY = m.Env.PyObject_GetAttr(m, t, es)
	a = m.M
	f = iY
	goto ce
cf:
	eu = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eu {
		goto aK
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ev
	if ev != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aK:
	ew = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ew {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ew + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	iZ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[852])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	ex = 0
	k = m.Env.PyObject_VectorcallMethod(m, i0, b+64, int32(-2147483646), ex)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	ey = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ey {
		goto X
	}
	cq = ey + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cq
	if cq != 0 {
		eA = cq
		goto ct
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ez {
		goto X
	}
	eA = ez
ct:
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eB
	if eB != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
X:
	if k == 0 {
		p = ex
		q = cp
		goto a
	}
	i1 = m.G9
	if k == i1 {
		goto aL
	}
	i2 = m.G10
	if k == i2 {
		goto aL
	}
	i3 = m.G5
	if k != i3 {
		goto cu
	}
aL:
	i4 = m.G9
	eD = base.B2i32(k == i4)
cv:
	eE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eE {
		goto aM
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eF
	if eF != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aM:
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eG
	if eD == eG {
		goto cw
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i5 = m.G14
	if cr != i5 {
		goto cx
	}
	eH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eH {
		A = c
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eH + 1
	A = c
	goto S
cu:
	bp = 0
	eC = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if eC < bp {
		aZ = bp
		a0 = bp
		a1 = cp
		a2 = bp
		goto i
	}
	eD = eC
	goto cv
cw:
	eI = m.Env.PyThreadState_Get(m)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(b)+84))
	br = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bs == 0 {
		goto aN
	}
	jh = *(*int32)(unsafe.Add(a, uint32(bs)+20))
	if jh == ao {
		goto aN
	}
	ji = m.Env.PyException_SetTraceback(m, bs, ao)
	a = m.M
aN:
	bt = *(*int32)(unsafe.Add(a, uint32(eI)+88))
	*(*int32)(unsafe.Add(a, uint32(eI)+88)) = bs
	if bt == 0 {
		goto Y
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < eJ {
		goto Y
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = eK
	if eK != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
Y:
	if br == 0 {
		goto Z
	}
	eL = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < eL {
		goto Z
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = eM
	if eM != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
Z:
	if ao == 0 {
		goto aa
	}
	eN = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eN {
		goto aa
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eO
	if eO != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aa:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eP
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eP
	ae = b + 84
	af = 312
	goto e
cx:
	i6 = m.G12
	if cr != i6 {
		goto cy
	}
	i7 = m.G12
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)+44))
	i9 = m.T0[i8].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	bq = i9
aO:
	if bq != 0 {
		A = bq
		goto S
	}
	p = 0
	q = 311
	goto a
cy:
	ja = m.G34
	if cr == ja {
		jb = m.G34
		jc = *(*int32)(unsafe.Add(a, uint32(jb)+44))
		jd = m.T0[jc].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		bq = jd
		goto aO
	}
	je = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[853])))
	jg = m.Env.PyObject_Format(m, c, jf)
	a = m.M
	bq = jg
	goto aO
h:
	ac = aw
	cF = av
	goto az
d:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bz == 0 {
		av = g
		aw = h
		goto h
	}
	fV = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < fV {
		av = g
		aw = h
		goto h
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = fW
	if fW != 0 {
		av = g
		aw = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	av = g
	aw = h
	goto h
j:
	*(*int32)(unsafe.Add(a, uint32(aT))) = 0
	g = aS
	h = aU
	goto d
bI:
	eV = m.Env.PyErr_Occurred(m)
	a = m.M
	if eV == 0 {
		goto aP
	}
	jm = m.G18
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = m.Env.PyErr_GivenExceptionMatches(m, eV, jn)
	a = m.M
	if jo != 0 {
		goto cz
	}
	aS = 0
	aT = b + 88
	aU = 314
	goto j
aP:
	cu = Fn7381(m, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cu
	if cu != 0 {
		X = cu
		goto bK
	}
	g = 0
	h = 314
	goto d
cz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aP
bL:
	js = m.Env.PyObject_GetAttr(m, X, eW)
	a = m.M
	l = js
	goto bM
bN:
	eZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eZ {
		goto aQ
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = e0
	if e0 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aQ:
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e1
	jt = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ju = m.G23
	if jt == ju {
		goto cA
	}
	bu = -2147483647
	I = e1
	bv = b5
	Y = l
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	d = Fn7365(m, Y, bv, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	if I == 0 {
		goto ac
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e6 {
		goto ac
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = e7
	if e7 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ac:
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < e9 {
		goto aR
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fa
	if fa != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aR:
	if d == 0 {
		ac = eY
		cF = e8
		goto az
	}
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cx
	fb = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[840])))
	cy = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[854])))
	jw = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, jv, cy, jw)
	a = m.M
	if aO == cx {
		goto cB
	}
	fc = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fc {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = fc + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aO
	Z = aO
cD:
	jA = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[855])))
	jB = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(jB)+72))
	if ff == 0 {
		goto cE
	}
	jC = m.T0[ff].(func(*base.Module, int32, int32) int32)(m, Z, fe)
	a = m.M
	n = jC
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	bw = 315
	if n == 0 {
		g = d
		h = bw
		goto d
	}
	fg = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fg {
		goto aS
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fh
	if fh != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aS:
	jE = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[856])))
	jF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(jF)+72))
	if fj == 0 {
		goto cG
	}
	jG = m.T0[fj].(func(*base.Module, int32, int32) int32)(m, d, fi)
	a = m.M
	aa = jG
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aa
	if aa == 0 {
		g = d
		h = bw
		goto d
	}
	jI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	jJ = m.G23
	if jI == jJ {
		goto cI
	}
	aP = n
	as = 0
	fo = b5
	fp = -2147483647
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	o = Fn7365(m, aP, fo, fp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	if as == 0 {
		goto ad
	}
	fq = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fq {
		goto ad
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fr
	if fr != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	fs = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fs {
		goto aT
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ft
	if ft != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	fu = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fu {
		goto aU
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fv
	if fv != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aU:
	fw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fw
	if o == fw {
		g = d
		h = bw
		goto d
	}
	jK = m.G9
	if o == jK {
		goto aV
	}
	jL = m.G10
	if o == jL {
		goto aV
	}
	jM = m.G5
	if o != jM {
		goto cK
	}
aV:
	jN = m.G9
	fy = base.B2i32(o == jN)
cL:
	fz = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fz {
		goto aW
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fA
	if fA != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if fy != 0 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	cA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jO = m.G14
	if cA != jO {
		goto cN
	}
	fB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fB {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fB + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	ab = c
cP:
	fK = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[848])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j0
	j1 = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[850])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	j2 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	fL = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	at = Fn7641(m, b+64, 3, j2+28, fL<<25>>31+int32(uint32(fL)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = at
	fM = 316
	if at == 0 {
		av = d
		aw = fM
		goto h
	}
	fN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fN {
		goto aX
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fO
	if fO != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aX:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	j3 = m.G6
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	au = Fn7365(m, j4, b+60, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = au
	fP = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fP {
		goto aY
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fQ
	if fQ != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aY:
	fR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fR
	if au == fR {
		av = d
		aw = fM
		goto h
	}
	fS = 0
	Fn7410(m, au, fS, fS)
	a = m.M
	cD = 316
	cE = b + 84
	fT = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fT {
		aS = d
		aT = cE
		aU = cD
		goto j
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fU
	if fU != 0 {
		aS = d
		aT = cE
		aU = cD
		goto j
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	aS = d
	aT = cE
	aU = cD
	goto j
cA:
	aq = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < e2 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = e2 + 1
cQ:
	e3 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < e3 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = e3 + 1
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ar
	cv = 2
	cw = b + 64
	e4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < e4 {
		bu = cv
		I = aq
		bv = cw
		Y = ar
		goto ab
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = e5
	if e5 != 0 {
		bu = cv
		I = aq
		bv = cw
		Y = ar
		goto ab
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	bu = cv
	I = aq
	bv = cw
	Y = ar
	goto ab
cB:
	fd = m.Env.PyErr_Occurred(m)
	a = m.M
	if fd == 0 {
		goto aZ
	}
	jx = m.G18
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	jz = m.Env.PyErr_GivenExceptionMatches(m, fd, jy)
	a = m.M
	if jz != 0 {
		goto cS
	}
	aS = d
	aT = b + 80
	aU = 315
	goto j
aZ:
	cz = Fn7381(m, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cz
	if cz != 0 {
		Z = cz
		goto cD
	}
	g = d
	h = 315
	goto d
cS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aZ
cE:
	jD = m.Env.PyObject_GetAttr(m, Z, fe)
	a = m.M
	n = jD
	goto cF
cG:
	jH = m.Env.PyObject_GetAttr(m, d, fi)
	a = m.M
	aa = jH
	goto cH
cI:
	bx = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(n)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fk {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = fk + 1
cT:
	fl = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fl {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = fl + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = by
	fm = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fm {
		goto a0
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fn
	if fn != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
a0:
	aP = by
	as = bx
	fo = b + 64
	fp = 2
	goto cJ
cK:
	fx = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if fx < 0 {
		g = d
		h = bw
		goto d
	}
	fy = fx
	goto cL
cM:
	if v == 0 {
		goto ae
	}
	fC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fC {
		goto ae
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fD
	if fD != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ae:
	if ap == 0 {
		goto af
	}
	fE = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fE {
		goto af
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fF
	if fF != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
af:
	if u == 0 {
		goto ag
	}
	fG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fG {
		goto ag
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fH
	if fH != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ag:
	aR = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aR
	if aR != 0 {
		goto cV
	}
	cB = 0
	bM = j
	bN = d
	L = b
	bO = R
	ag = cB
	ah = cB
	bP = 320
	ai = cB
	goto l
cN:
	jP = m.G12
	if cA != jP {
		goto cW
	}
	jQ = m.G12
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+44))
	jS = m.T0[jR].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aQ = jS
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aQ
	if aQ != 0 {
		ab = aQ
		goto cP
	}
	g = d
	h = 316
	goto d
cW:
	jT = m.G34
	if cA == jT {
		jU = m.G34
		jV = *(*int32)(unsafe.Add(a, uint32(jU)+44))
		jW = m.T0[jV].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		aQ = jW
		goto a1
	}
	jX = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[853])))
	jZ = m.Env.PyObject_Format(m, c, jY)
	a = m.M
	aQ = jZ
	goto a1
cV:
	fI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fI {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = fI + 1
cX:
	*(*int32)(unsafe.Add(a, uint32(aR)+16)) = j
	fJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fJ {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fJ + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(aR)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	a4 = j
	a5 = aR
	a6 = d
	aB = b
	a7 = R
	goto an
bO:
	j8 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+84))
	if -1 < j9 {
		goto p
	}
	if -1 < f7 {
		goto p
	}
	ka = *(*int32)(unsafe.Add(a, uint32(ad)+84))
	if ka&1073741824 == 0 {
		goto p
	}
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(K)+87)))
	if kb&64 == 0 {
		goto p
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ad)+172))
	if cG == 0 {
		goto cZ
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	if f8 < 1 {
		y = ac
		z = J
		goto c
	}
	cH = cG + 16
	f9 = f8
c0:
	kc = *(*int32)(unsafe.Add(a, uint32(cH)))
	if kc == K {
		goto J
	}
	ga = f9 + -1
	if ga == 0 {
		y = ac
		z = J
		goto c
	}
	cH = cH + 4
	f9 = ga
	goto c0
p:
	ke = m.Env.PyErr_GivenExceptionMatches(m, ad, K)
	a = m.M
	cJ = ke
	goto aA
cZ:
	cI = ad
c1:
	if cI == 0 {
		goto c2
	}
	gb = *(*int32)(unsafe.Add(a, uint32(cI)+128))
	if gb != K {
		cI = gb
		goto c1
	}
	goto J
c2:
	kd = m.G21
	cJ = base.B2i32(K == kd)
	goto aA
bP:
	gd = m.Env.PyErr_Occurred(m)
	a = m.M
	if gd == 0 {
		goto a2
	}
	kh = m.G18
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	kj = m.Env.PyErr_GivenExceptionMatches(m, gd, ki)
	a = m.M
	if kj != 0 {
		goto c3
	}
	y = 318
	z = J
	goto c
a2:
	ge = Fn7381(m, cK)
	a = m.M
	if ge != 0 {
		w = ge
		goto aB
	}
	y = 318
	z = J
	goto c
c3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a2
bQ:
	kn = m.Env.PyObject_GetAttr(m, w, gf)
	a = m.M
	x = kn
	goto bR
bS:
	gi = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gi {
		goto a3
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gj
	if gj != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
a3:
	ko = *(*int32)(unsafe.Add(a, uint32(x)+4))
	kp = m.G23
	if ko == kp {
		goto c4
	}
	ax = 0
	aW = x
	gp = -2147483647
	gq = b + 60
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ax
	kq = Fn7365(m, aW, gq, gp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kq
	if ax == 0 {
		goto ah
	}
	gr = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gr {
		goto ah
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gs
	if gs != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ah:
	gt = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gt {
		goto a4
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = gu
	if gu != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
a4:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bE != 0 {
		goto c6
	}
	y = gh
	z = 0
	goto c
c4:
	cL = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(x)+12))
	gk = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < gk {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = gk + 1
c7:
	gl = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < gl {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = gl + 1
c8:
	gm = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gm {
		goto a5
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gn
	if gn != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
a5:
	ax = cM
	aW = cL
	gp = 2
	gq = b + 56
	goto c5
c6:
	gv = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gv {
		goto a6
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gw
	if gw != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
a6:
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gx
	gy = m.Env.PyThreadState_Get(m)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bG == gx {
		goto a7
	}
	kr = *(*int32)(unsafe.Add(a, uint32(bG)+20))
	if kr == ay {
		goto a7
	}
	ks = m.Env.PyException_SetTraceback(m, bG, ay)
	a = m.M
a7:
	bH = *(*int32)(unsafe.Add(a, uint32(gy)+88))
	*(*int32)(unsafe.Add(a, uint32(gy)+88)) = bG
	if bH == 0 {
		goto ai
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gz {
		goto ai
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gA
	if gA != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
ai:
	if bF == 0 {
		goto aj
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gB {
		goto aj
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gC
	if gC != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aj:
	if ay == 0 {
		goto ak
	}
	gD = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gD {
		goto ak
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gE
	if gE != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ak:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bI
	y = 319
	z = bI
	goto c
b5:
	gQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gQ {
		goto a8
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gR
	if gR != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
a8:
	gS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gS
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aX
	kw = m.G6
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	az = Fn7365(m, kx, b+60, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = az
	gT = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < gT {
		goto a9
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = gU
	if gU != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
a9:
	cN = 0
	if az == cN {
		aZ = cN
		a0 = gS
		a1 = gO
		a2 = cN
		goto i
	}
	gV = 0
	Fn7410(m, az, gV, gV)
	a = m.M
	cO = 311
	cP = b + 92
	gW = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gW {
		ae = cP
		af = cO
		goto e
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gX
	if gX != 0 {
		ae = cP
		af = cO
		goto e
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	ae = cP
	af = cO
	goto e
b3:
	kz = m.G12
	if cQ != kz {
		goto c9
	}
	kA = m.G12
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+44))
	kC = m.T0[kB].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	bK = kC
ba:
	if bK != 0 {
		B = bK
		goto aF
	}
	p = e
	q = 308
	goto a
c9:
	kD = m.G34
	if cQ == kD {
		kE = m.G34
		kF = *(*int32)(unsafe.Add(a, uint32(kE)+44))
		kG = m.T0[kF].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		bK = kG
		goto ba
	}
	kH = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[853])))
	kJ = m.Env.PyObject_Format(m, c, kI)
	a = m.M
	bK = kJ
	goto ba
b4:
	g3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < g3 {
		goto bb
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = g4
	if g4 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bb:
	g5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aY
	kN = m.G6
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	aA = Fn7365(m, kO, b+60, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aA
	g6 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < g6 {
		goto bc
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = g7
	if g7 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bc:
	cR = 0
	if aA == cR {
		aZ = cR
		a0 = g5
		a1 = g1
		a2 = cR
		goto i
	}
	g8 = 0
	Fn7410(m, aA, g8, g8)
	a = m.M
	cS = 308
	cT = b + 92
	g9 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < g9 {
		ae = cT
		af = cS
		goto e
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ha
	if ha != 0 {
		ae = cT
		af = cS
		goto e
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	ae = cT
	af = cS
	goto e
}
func Fn11139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var jv, b, cQ, jw, cR, cS, dR, cT, dS, cU, dT, jx, jy, dU, jz, dV int32
	var jA, dW, ci, dX, jB, dY, jC, dZ, cj, jD, cV, jE, ck, d0, cW, cX int32
	var d1, cY, d2, jF, d3, jG, d4, d5, jH, d6, jI, d7, a7, jJ, d8, d9 int32
	var jK, jL, jM, i, A, k, ea, L, eb, ec, jN, cZ, jO, a8, ed, ee int32
	var jP, jQ, jR, ef, N, jS, eg, jT, eh, jU, jV, ad, ei, ej, ek, O int32
	var el, em, en, jW, c0, jX, a9, eo, ep, jY, jZ, j0, eq, P, j1, er int32
	var j2, es, j3, j4, Q, et, eu, ev, j5, j6, c1, c2, ew, ex, ey, ez int32
	var eA, ba, az, eB, eC, eD, eE, eF, eG, eH, eI, e, eJ, j7, c3, j8 int32
	var bb, eK, eL, j9, ka, kb, eM, R, kc, eN, kd, eO, ke, kf, S, eP int32
	var eQ, kg, kh, c4, c5, eR, eS, eT, eU, eV, aA, bc, eW, d, eX, eY int32
	var eZ, e0, e1, ki, c6, kj, bd, e2, e3, kk, kl, km, e4, T, kn, e5 int32
	var ko, e6, kp, kq, B, aB, e7, e8, kr, e9, ks, fa, kt, ku, aC, ae int32
	var kv, kw, c7, c8, fb, fc, fd, fe, aD, be, ff, fg, c, fh, fi, fj int32
	var fk, fl, fm, cl, fn, kx, c9, ky, bf, fo, fp, kz, kA, kB, fq, U int32
	var kC, fr, kD, fs, kE, kF, C, bg, ft, fu, kG, fv, kH, fw, kI, kJ int32
	var aE, fx, fy, fz, fA, fB, aF, kK, kL, da, db, fC, fD, fE, fF, fG int32
	var aG, fH, bh, g, fI, fJ, fK, fL, fM, fN, bi, fO, fP, fQ, kM, kN int32
	var kO, kP, kQ, kR, kS, p, kT, kU, kV, fR, kW, fS, fT, dc, aH, fU int32
	var kX, kY, fV, fW, fX, kZ, dd, fY, k0, k1, cm, fZ, f0, k2, f1, f2 int32
	var de, aI, f3, k3, k4, f4, f5, f6, k5, df, f7, k6, k7, cn, f8, f9 int32
	var ga, f, k8, gb, k9, gc, la, gd, lb, q, ge, lc, dg, ld, bj, gf int32
	var gg, le, lf, lg, gh, V, lh, gi, li, gj, lj, lk, o, dh, gk, gl int32
	var gm, gn, ll, di, lm, bk, gp, gq, ln, lo, lp, gr, W, lq, gs, lr int32
	var gt, ls, lt, y, gu, gv, gw, gx, lu, lv, gy, aJ, gz, dj, gA, gB int32
	var gC, dk, bl, gD, gE, lw, lx, co, gF, gG, gH, gI, gJ, gK, gL, gM int32
	var cp, gN, z, j, gO, ly, dl, lz, bm, gP, gQ, lA, lB, lC, gR, X int32
	var lD, gS, lE, gT, lF, lG, af, gU, gV, dm, cq, gW, gX, gY, gZ, lH int32
	var dn, lI, bn, g0, g1, lJ, lK, lL, g2, Y, lM, g3, lN, g4, lO, lP int32
	var ag, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, lQ, lR, lS, hg int32
	var lT, hh, hi, hj, hk, hl, lU, lV, lW, lX, lY, lZ, l4, cr, hm, hn int32
	var do, ho, hp, hq, hr, hs, l5, l6, cs, ht, hu, l, hv, l7, l8, dp int32
	var dq, hw, hx, hy, hz, aK, hA, bo, hB, h, hC, hD, hE, hF, l9, hG int32
	var ma, hH, mb, mc, n, md, me, hI, hJ, hK, hL, hM, mf, mg, mh, mi int32
	var dr, mj, ds, ct, hN, aa, mk, ml, ah, hO, hP, mm, hQ, mn, hR, mo int32
	var mp, hS, hT, hU, hV, mq, hW, hX, hY, hZ, h0, mr, h1, ms, mt, h2 int32
	var mu, h3, mv, h4, mw, mx, ai, my, mz, aj, h5, h6, mA, h7, mB, h8 int32
	var mC, mD, h9, ia, ib, mE, ic, mF, id, mG, mH, ab, mI, ie, mJ, ig int32
	var mK, mL, ih, ii, ij, ik, il, im, in, io, ip, iq, dt, du, ir, dv int32
	var dw, dx, dy, is, it, dz, dA, dB, iu, iv, iw, ix, cu, dC, iy, iz int32
	var dD, r, s, t, u, v, w, iA, iB, iC, iD, iE, iF, iG, iH, iI int32
	var iJ, ak, bp, aL, bq, br, bs, bt, bu, bv, bw, bx, by, bz, iK, iL int32
	var bA, al, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, iM, iN int32
	var dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, cv, cw, cx, cy int32
	var cz, cA, cB, cC, cD, cE, cF, cG, iO, iP, bN, bO, bP, bQ, bR, bS int32
	var bT, bU, bV, bW, bX, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var iQ, iR, bY, bZ, am, b0, b1, b2, b3, b4, b5, b6, iS, iT, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, iU, iV, D, E, F, G, Z, H int32
	var I, J, K, iW, dQ, b7, b8, b9, ca, cb, cc, cd, ce, cf, iX, iY int32
	var an, ao, ap, aq, ar, as, at, au, iZ, i0, i1, i2, i3, i4, i5, i6 int32
	var av, aw, i7, ac, ax, x, ay, i8, i9, ja, jb, cH, jc, jd, cI, je int32
	var jf, cJ, jg, jh, cK, ji, jj, jk, cL, mM, mN, mO, cM, jl, jm, cN int32
	var jn, jo, cO, jp, jq, cP, jr, js, jt, cg, ch int32
	var ju, mP, mQ int64
	_, _, _, _, _ = jJ, jM, kQ, lY, mO
	jv = m.G0
	b = jv - 144
	m.G0 = b
	ju = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ju
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ju
	cQ = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[857])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = jw
	mP = *(*int64)(unsafe.Add(a, uint32(cQ)+uint32(_consts[858])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(cQ)+uint32(_consts[859])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = mQ
	if l3 == 0 {
		goto P
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cR < 0 {
		goto l
	}
	if cR == 0 {
		goto P
	}
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto R
	case 2:
		goto S
	case 3:
		goto bg
	default:
	}
bh:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	a7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a7 + 57168
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a7 + 20997
	jJ = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto bi
	}
	d8 = a7 + 4790
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d8
	if l2 < 2 {
		goto bk
	}
	d9 = 3
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d9
	jK = m.G15
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	jM = m.Env.PyErr_Format(m, jL, a7+99579, b)
	a = m.M
f:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cN == 0 {
		goto m
	}
	jn = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < jn {
		goto m
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = jo
	if jo != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
m:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cO == 0 {
		goto n
	}
	jp = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < jp {
		goto n
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = jq
	if jq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
n:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cP == 0 {
		goto o
	}
	jr = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < jr {
		goto o
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = js
	if js != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
o:
	jt = m.G1
	Fn10885(m, jt+57152, 623, jt+2805)
	a = m.M
	cg = 0
	ch = b
g:
	m.G0 = ch + 144
	return cg
l:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if cM == 0 {
		goto f
	}
	jl = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < jl {
		goto f
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = jm
	if jm != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
	goto f
T:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = jk
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	cL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cL + 57168
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cL + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cL + 20997
	mM = m.G15
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	mO = m.Env.PyErr_Format(m, mN, cL+99579, b+64)
	a = m.M
	goto l
h:
	k = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ea = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ea {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ea + 1
bm:
	L = *(*int32)(unsafe.Add(a, uint32(b)+128))
	eb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eb {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = eb + 1
bn:
	ec = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[860])))
	cZ = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[861])))
	jO = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	a8 = m.Env.X_PyDict_GetItem_KnownHash(m, jN, cZ, jO)
	a = m.M
	if a8 == 0 {
		goto bo
	}
	ed = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ed {
		N = a8
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = ed + 1
	N = a8
U:
	jS = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[862])))
	jT = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(jT)+72))
	if eh == 0 {
		goto bp
	}
	jU = m.T0[eh].(func(*base.Module, int32, int32) int32)(m, N, eg)
	a = m.M
	ad = jU
bq:
	if ad != 0 {
		goto br
	}
	iG = N
	iH = 0
	iI = k
	iJ = 634
bs:
	ak = 0
	bp = ak
	aL = iG
	bq = i
	br = iH
	bs = iI
	bt = iJ
	bu = ak
	bv = ak
	bw = ak
	bx = ak
	by = ak
	bz = ak
p:
	iK = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < iK {
		goto V
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = iL
	if iL != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
V:
	bA = 0
	if bp == bA {
		dE = bq
		dF = bA
		dG = br
		dH = bA
		dI = bs
		dJ = bt
		dK = bu
		dL = bv
		dM = bw
		dN = bx
		dO = by
		dP = bz
		goto bt
	}
	al = bp
	bB = bA
	bC = bq
	bD = bA
	bE = br
	bF = bs
	bG = bt
	bH = bu
	bI = bv
	bJ = bw
	bK = bx
	bL = by
	bM = bz
i:
	iM = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < iM {
		goto W
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = iN
	if iN != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
W:
	dE = bC
	dF = bD
	dG = bE
	dH = bB
	dI = bF
	dJ = bG
	dK = bH
	dL = bI
	dM = bJ
	dN = bK
	dO = bL
	dP = bM
bt:
	if dL == 0 {
		bN = dE
		bO = dF
		bP = dG
		bQ = dH
		bR = dI
		bS = dJ
		bT = dK
		bU = dM
		bV = dN
		bW = dO
		bX = dP
		goto q
	}
	cv = dE
	cw = dF
	cx = dG
	cy = dH
	cz = dI
	cA = dJ
	cB = dK
	cC = dL
	cD = dM
	cE = dN
	cF = dO
	cG = dP
bu:
	iO = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < iO {
		bN = cv
		bO = cw
		bP = cx
		bQ = cy
		bR = cz
		bS = cA
		bT = cB
		bU = cD
		bV = cE
		bW = cF
		bX = cG
		goto q
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = iP
	if iP != 0 {
		bN = cv
		bO = cw
		bP = cx
		bQ = cy
		bR = cz
		bS = cA
		bT = cB
		bU = cD
		bV = cE
		bW = cF
		bX = cG
		goto q
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
	bN = cv
	bO = cw
	bP = cx
	bQ = cy
	bR = cz
	bS = cA
	bT = cB
	bU = cD
	bV = cE
	bW = cF
	bX = cG
q:
	if bT == 0 {
		bY = bN
		bZ = bO
		am = bP
		b0 = bQ
		b1 = bR
		b2 = bS
		b3 = bU
		b4 = bV
		b5 = bW
		b6 = bX
		goto r
	}
	aM = bN
	aN = bO
	aO = bP
	aP = bQ
	aQ = bR
	aR = bS
	aS = bT
	aT = bU
	aU = bV
	aV = bW
	aW = bX
s:
	iQ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < iQ {
		bY = aM
		bZ = aN
		am = aO
		b0 = aP
		b1 = aQ
		b2 = aR
		b3 = aT
		b4 = aU
		b5 = aV
		b6 = aW
		goto r
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = iR
	if iR != 0 {
		bY = aM
		bZ = aN
		am = aO
		b0 = aP
		b1 = aQ
		b2 = aR
		b3 = aT
		b4 = aU
		b5 = aV
		b6 = aW
		goto r
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	bY = aM
	bZ = aN
	am = aO
	b0 = aP
	b1 = aQ
	b2 = aR
	b3 = aT
	b4 = aU
	b5 = aV
	b6 = aW
r:
	if am == 0 {
		goto t
	}
	iS = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < iS {
		goto t
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = iT
	if iT != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
t:
	if bZ == 0 {
		D = bY
		E = b
		F = b0
		G = b1
		Z = b2
		H = b3
		I = b4
		J = b5
		K = b6
		goto b
	}
	aX = bY
	aY = b
	aZ = bZ
	a0 = b0
	a1 = b1
	a2 = b2
	a3 = b3
	a4 = b4
	a5 = b5
	a6 = b6
u:
	iU = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < iU {
		D = aX
		E = aY
		F = a0
		G = a1
		Z = a2
		H = a3
		I = a4
		J = a5
		K = a6
		goto b
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = iV
	if iV != 0 {
		D = aX
		E = aY
		F = a0
		G = a1
		Z = a2
		H = a3
		I = a4
		J = a5
		K = a6
		goto b
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	D = aX
	E = aY
	F = a0
	G = a1
	Z = a2
	H = a3
	I = a4
	J = a5
	K = a6
b:
	iW = m.G1
	Fn10885(m, iW+57152, Z, iW+2805)
	a = m.M
	dQ = 0
	if K == dQ {
		an = dQ
		ao = D
		ap = E
		aq = F
		ar = G
		as = H
		at = I
		au = J
		goto v
	}
	b7 = dQ
	b8 = D
	b9 = E
	ca = F
	cb = G
	cc = H
	cd = I
	ce = J
	cf = K
X:
	iX = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < iX {
		an = b7
		ao = b8
		ap = b9
		aq = ca
		ar = cb
		as = cc
		at = cd
		au = ce
		goto v
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = iY
	if iY != 0 {
		an = b7
		ao = b8
		ap = b9
		aq = ca
		ar = cb
		as = cc
		at = cd
		au = ce
		goto v
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
	an = b7
	ao = b8
	ap = b9
	aq = ca
	ar = cb
	as = cc
	at = cd
	au = ce
v:
	if au == 0 {
		goto w
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < iZ {
		goto w
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = i0
	if i0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
w:
	if at == 0 {
		goto x
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < i1 {
		goto x
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = i2
	if i2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
x:
	if as == 0 {
		goto y
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < i3 {
		goto y
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = i4
	if i4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
y:
	if aq == 0 {
		ac = an
		ax = ao
		x = ap
		ay = ar
		goto j
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < i5 {
		ac = an
		ax = ao
		x = ap
		ay = ar
		goto j
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = i6
	if i6 != 0 {
		ac = an
		ax = ao
		x = ap
		ay = ar
		goto j
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	ac = an
	ax = ao
	x = ap
	ay = ar
j:
	i8 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < i8 {
		goto Y
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = i9
	if i9 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
Y:
	ja = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ja {
		goto Z
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = jb
	if jb != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
Z:
	cH = *(*int32)(unsafe.Add(a, uint32(x)+128))
	if cH == 0 {
		goto z
	}
	jc = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < jc {
		goto z
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = jd
	if jd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
z:
	cI = *(*int32)(unsafe.Add(a, uint32(x)+132))
	if cI == 0 {
		goto A
	}
	je = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < je {
		goto A
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = jf
	if jf != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
A:
	cJ = *(*int32)(unsafe.Add(a, uint32(x)+136))
	if cJ == 0 {
		goto B
	}
	jg = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < jg {
		goto B
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = jh
	if jh != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
B:
	cK = *(*int32)(unsafe.Add(a, uint32(x)+140))
	if cK == 0 {
		cg = ac
		ch = x
		goto g
	}
	ji = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < ji {
		cg = ac
		ch = x
		goto g
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = jj
	if jj != 0 {
		cg = ac
		ch = x
		goto g
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
	cg = ac
	ch = x
	goto g
P:
	switch l2 + -2 {
	case 0:
		cW = 0
		goto aa
	case 1:
		goto bv
	default:
		goto bh
	}
Q:
	jx = m.G1
	jy = Fn11038(m, l3, l1+l2<<2, b+96, b+128, l2, cR, jx+57168)
	a = m.M
	if jy < 0 {
		goto l
	}
	dU = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if dU != 0 {
		ci = dU
		goto bw
	}
	jz = m.G5
	dV = *(*int32)(unsafe.Add(a, uint32(jz)))
	if 1073741823 < dV {
		goto bx
	}
	jA = m.G5
	*(*int32)(unsafe.Add(a, uint32(jA))) = dV + 1
bx:
	dW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dW
	ci = dW
bw:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if dX != 0 {
		cj = dX
		goto by
	}
	jB = m.G9
	dY = *(*int32)(unsafe.Add(a, uint32(jB)))
	if 1073741823 < dY {
		goto bz
	}
	jC = m.G9
	*(*int32)(unsafe.Add(a, uint32(jC))) = dY + 1
bz:
	dZ = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dZ
	cj = dZ
by:
	if 1 < uint32(l2) {
		i = ci
		A = cj
		goto h
	}
	jD = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if jD == 0 {
		jk = l2
		goto T
	}
	cV = l2 + 1
	if cV == 2 {
		i = ci
		A = cj
		goto h
	}
	jE = *(*int32)(unsafe.Add(a, uint32(b+128+cV<<2)))
	if jE == 0 {
		jk = cV
		goto T
	}
	i = ci
	A = cj
	goto h
R:
	cU = *(*int32)(unsafe.Add(a, uint32(l1)))
	dT = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < dT {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = dT + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cU
	goto Q
S:
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < dS {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = dS + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cT
	goto R
bg:
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < dR {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = dR + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cS
	goto S
aa:
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < d1 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = d1 + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(l1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < d2 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = d2 + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cY
	if cW != 0 {
		d5 = cW
		goto bF
	}
	jF = m.G5
	d3 = *(*int32)(unsafe.Add(a, uint32(jF)))
	if 1073741823 < d3 {
		goto bG
	}
	jG = m.G5
	*(*int32)(unsafe.Add(a, uint32(jG))) = d3 + 1
bG:
	d4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d4
	d5 = d4
bF:
	jH = m.G9
	d6 = *(*int32)(unsafe.Add(a, uint32(jH)))
	if 1073741823 < d6 {
		goto bH
	}
	jI = m.G9
	*(*int32)(unsafe.Add(a, uint32(jI))) = d6 + 1
bH:
	d7 = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d7
	i = d5
	A = d7
	goto h
bv:
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < d0 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = d0 + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ck
	cW = ck
	goto aa
bi:
	d8 = a7 + 5543
	goto bj
bk:
	d9 = 2
	goto bl
c:
	i7 = m.G1
	Fn10885(m, i7+57152, av, i7+2805)
	a = m.M
	ac = 0
	ax = i
	x = b
	ay = aw
	goto j
ab:
	av = 634
	aw = k
	goto c
bo:
	ee = m.Env.PyErr_Occurred(m)
	a = m.M
	if ee == 0 {
		goto bJ
	}
	jP = m.G18
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	jR = m.Env.PyErr_GivenExceptionMatches(m, ee, jQ)
	a = m.M
	if jR == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bJ:
	ef = Fn10904(m, cZ)
	a = m.M
	if ef == 0 {
		goto ab
	}
	N = ef
	goto U
bp:
	jV = m.Env.PyObject_GetAttr(m, N, eg)
	a = m.M
	ad = jV
	goto bq
br:
	ei = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ei {
		goto ac
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ej
	if ej != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ac:
	ek = m.Env.PyObject_IsInstance(m, k, ad)
	a = m.M
	if ek == -1 {
		O = 0
		al = ad
		bB = O
		bC = i
		bD = O
		bE = O
		bF = k
		bG = 634
		bH = O
		bI = O
		bJ = O
		bK = O
		bL = O
		bM = O
		goto i
	}
	el = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < el {
		goto ad
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = em
	if em != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ad:
	if ek == 0 {
		e = k
		goto ae
	}
	en = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[860])))
	c0 = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[861])))
	jX = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	a9 = m.Env.X_PyDict_GetItem_KnownHash(m, jW, c0, jX)
	a = m.M
	if a9 == 0 {
		goto bK
	}
	eo = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eo {
		P = a9
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = eo + 1
	P = a9
af:
	j1 = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[863])))
	j2 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	es = *(*int32)(unsafe.Add(a, uint32(j2)+72))
	if es == 0 {
		goto bL
	}
	j3 = m.T0[es].(func(*base.Module, int32, int32) int32)(m, P, er)
	a = m.M
	Q = j3
bM:
	if Q != 0 {
		goto bN
	}
	et = 0
	fx = k
	fy = 635
	fz = P
	fA = et
	fB = et
bO:
	aF = 0
	cv = i
	cw = aF
	cx = aF
	cy = aF
	cz = fx
	cA = fy
	cB = aF
	cC = fz
	cD = aF
	cE = aF
	cF = fA
	cG = fB
	goto bu
ag:
	b7 = 0
	b8 = iB
	b9 = b
	ca = iC
	cb = e
	cc = iD
	cd = iE
	ce = iF
	cf = d
	goto X
a:
	iA = m.G1
	Fn10885(m, iA+57152, r, iA+2805)
	a = m.M
	iB = s
	iC = t
	iD = u
	iE = v
	iF = w
	goto ag
ah:
	dD = 0
	r = 637
	s = i
	t = iz
	u = dD
	v = dD
	w = dD
	goto a
ai:
	iz = 0
	goto ah
C:
	iy = 0
	r = 638
	s = i
	t = dC
	u = iy
	v = iy
	w = c
	goto a
bP:
	kK = *(*int32)(unsafe.Add(a, uint32(C)+4))
	kL = m.G23
	if kK == kL {
		goto bQ
	}
	fG = b + 100
	aG = 0
	fH = -2147483647
	bh = C
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aG
	g = Fn10894(m, bh, fG, fH)
	a = m.M
	if aG == 0 {
		goto D
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fI {
		goto D
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fJ
	if fJ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
D:
	fK = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fK {
		goto aj
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fL
	if fL != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aj:
	fM = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fM {
		goto ak
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fN
	if fN != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
ak:
	bi = 0
	if g == bi {
		dC = bi
		goto C
	}
	fO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+56))
	if fP == 0 {
		goto bS
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+4))
	if fQ != 0 {
		goto bT
	}
bS:
	kM = *(*int32)(unsafe.Add(a, uint32(fO)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = kM
	kN = m.G1
	kO = m.G15
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	kQ = m.Env.PyErr_Format(m, kP, kN+58385, b+32)
	a = m.M
bU:
	r = 639
	s = i
	t = bi
	u = 0
	v = g
	w = c
	goto a
ae:
	eJ = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[860])))
	c3 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[861])))
	j8 = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	bb = m.Env.X_PyDict_GetItem_KnownHash(m, j7, c3, j8)
	a = m.M
	if bb == 0 {
		goto bV
	}
	eK = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eK {
		R = bb
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = eK + 1
	R = bb
al:
	kc = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[864])))
	kd = *(*int32)(unsafe.Add(a, uint32(R)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(kd)+72))
	if eO == 0 {
		goto bW
	}
	ke = m.T0[eO].(func(*base.Module, int32, int32) int32)(m, R, eN)
	a = m.M
	S = ke
bX:
	if S != 0 {
		goto bY
	}
	iG = R
	iH = 0
	iI = e
	iJ = 636
	goto bs
bK:
	ep = m.Env.PyErr_Occurred(m)
	a = m.M
	if ep == 0 {
		goto am
	}
	jY = m.G18
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	j0 = m.Env.PyErr_GivenExceptionMatches(m, ep, jZ)
	a = m.M
	if j0 != 0 {
		goto bZ
	}
	av = 635
	aw = k
	goto c
am:
	eq = Fn10904(m, c0)
	a = m.M
	if eq != 0 {
		P = eq
		goto af
	}
	av = 635
	aw = k
	goto c
bZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
bL:
	j4 = m.Env.PyObject_GetAttr(m, P, er)
	a = m.M
	Q = j4
	goto bM
bN:
	eu = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eu {
		goto an
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ev
	if ev != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
an:
	j5 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	j6 = m.G23
	if j5 == j6 {
		goto b0
	}
	eA = b + 100
	ba = Q
	az = 0
	eB = -2147483647
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = az
	eC = Fn10894(m, ba, eA, eB)
	a = m.M
	if az == 0 {
		goto E
	}
	eD = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eD {
		goto E
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eE
	if eE != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
E:
	eF = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eF {
		goto ao
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = eG
	if eG != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
ao:
	if eC != 0 {
		goto b2
	}
	av = 635
	aw = k
	goto c
b0:
	c1 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < ew {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = ew + 1
b3:
	ex = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < ex {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = ex + 1
b4:
	ey = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ey {
		goto ap
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ez
	if ez != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ap:
	eA = b + 96
	ba = c1
	az = c2
	eB = 2
	goto b1
b2:
	eH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eH {
		goto aq
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eI
	if eI != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aq:
	e = eC
	goto ae
bV:
	eL = m.Env.PyErr_Occurred(m)
	a = m.M
	if eL == 0 {
		goto ar
	}
	j9 = m.G18
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	kb = m.Env.PyErr_GivenExceptionMatches(m, eL, ka)
	a = m.M
	if kb != 0 {
		goto b5
	}
	av = 636
	aw = e
	goto c
ar:
	eM = Fn10904(m, c3)
	a = m.M
	if eM != 0 {
		R = eM
		goto al
	}
	av = 636
	aw = e
	goto c
b5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ar
bW:
	kf = m.Env.PyObject_GetAttr(m, R, eN)
	a = m.M
	S = kf
	goto bX
bY:
	eP = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eP {
		goto as
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eQ
	if eQ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
as:
	kg = *(*int32)(unsafe.Add(a, uint32(S)+4))
	kh = m.G23
	if kg == kh {
		goto b6
	}
	eV = b + 100
	aA = 0
	bc = S
	eW = -2147483647
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aA
	d = Fn10894(m, bc, eV, eW)
	a = m.M
	if aA == 0 {
		goto F
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eX {
		goto F
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eY
	if eY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
F:
	eZ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eZ {
		goto at
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = e0
	if e0 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
at:
	if d != 0 {
		goto b8
	}
	av = 636
	aw = e
	goto c
b6:
	c4 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	eR = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < eR {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = eR + 1
b9:
	eS = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < eS {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = eS + 1
ca:
	eT = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eT {
		goto au
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eU
	if eU != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
au:
	eV = b + 96
	aA = c5
	bc = c4
	eW = 2
	goto b7
b8:
	e1 = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[860])))
	c6 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[864])))
	kj = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, ki, c6, kj)
	a = m.M
	if bd == 0 {
		goto cb
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < e2 {
		T = bd
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = e2 + 1
	T = bd
av:
	kn = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[865])))
	ko = *(*int32)(unsafe.Add(a, uint32(T)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(ko)+72))
	if e6 == 0 {
		goto cc
	}
	kp = m.T0[e6].(func(*base.Module, int32, int32) int32)(m, T, e5)
	a = m.M
	B = kp
cd:
	if B != 0 {
		goto ce
	}
	aB = 0
	aM = i
	aN = aB
	aO = aB
	aP = aB
	aQ = e
	aR = 637
	aS = T
	aT = aB
	aU = aB
	aV = aB
	aW = d
	goto s
cb:
	e3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e3 == 0 {
		goto cf
	}
	kk = m.G18
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	km = m.Env.PyErr_GivenExceptionMatches(m, e3, kl)
	a = m.M
	if km == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cf:
	e4 = Fn10904(m, c6)
	a = m.M
	if e4 == 0 {
		goto ai
	}
	T = e4
	goto av
cc:
	kq = m.Env.PyObject_GetAttr(m, T, e5)
	a = m.M
	B = kq
	goto cd
ce:
	e7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < e7 {
		goto aw
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = e8
	if e8 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aw:
	kr = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[866])))
	ks = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(ks)+72))
	if fa == 0 {
		goto cg
	}
	kt = m.T0[fa].(func(*base.Module, int32, int32) int32)(m, d, e9)
	a = m.M
	aC = kt
ch:
	if aC != 0 {
		goto ci
	}
	ae = 0
	bp = ae
	aL = B
	bq = i
	br = ae
	bs = e
	bt = 637
	bu = ae
	bv = ae
	bw = ae
	bx = ae
	by = ae
	bz = d
	goto p
cg:
	ku = m.Env.PyObject_GetAttr(m, d, e9)
	a = m.M
	aC = ku
	goto ch
ci:
	kv = *(*int32)(unsafe.Add(a, uint32(B)+4))
	kw = m.G23
	if kv == kw {
		goto cj
	}
	aD = 0
	be = B
	ff = b + 100
	fg = -2147483647
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aD
	c = Fn10894(m, be, ff, fg)
	a = m.M
	if aD == 0 {
		goto G
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fh {
		goto G
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fi
	if fi != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
G:
	fj = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fj {
		goto ax
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fk
	if fk != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ax:
	fl = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fl {
		goto ay
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fm
	if fm != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ay:
	cl = 0
	if c == cl {
		iz = cl
		goto ah
	}
	fn = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[860])))
	c9 = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[867])))
	ky = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	bf = m.Env.X_PyDict_GetItem_KnownHash(m, kx, c9, ky)
	a = m.M
	if bf == 0 {
		goto cl
	}
	fo = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fo {
		U = bf
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = fo + 1
	U = bf
az:
	kC = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[868])))
	kD = *(*int32)(unsafe.Add(a, uint32(U)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(kD)+72))
	if fs == 0 {
		goto cm
	}
	kE = m.T0[fs].(func(*base.Module, int32, int32) int32)(m, U, fr)
	a = m.M
	C = kE
cn:
	if C != 0 {
		goto co
	}
	bg = 0
	aM = i
	aN = bg
	aO = bg
	aP = bg
	aQ = e
	aR = 638
	aS = U
	aT = bg
	aU = bg
	aV = c
	aW = d
	goto s
cj:
	c7 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	fb = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < fb {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = fb + 1
cp:
	fc = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < fc {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = fc + 1
cq:
	fd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fd {
		goto aA
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fe
	if fe != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aA:
	aD = c8
	be = c7
	ff = b + 96
	fg = 2
	goto ck
cl:
	fp = m.Env.PyErr_Occurred(m)
	a = m.M
	if fp == 0 {
		goto cr
	}
	kz = m.G18
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	kB = m.Env.PyErr_GivenExceptionMatches(m, fp, kA)
	a = m.M
	if kB == 0 {
		dC = cl
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cr:
	fq = Fn10904(m, c9)
	a = m.M
	if fq == 0 {
		dC = cl
		goto C
	}
	U = fq
	goto az
cm:
	kF = m.Env.PyObject_GetAttr(m, U, fr)
	a = m.M
	C = kF
	goto cn
co:
	ft = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ft {
		goto aB
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fu
	if fu != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aB:
	kG = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[869])))
	kH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(kH)+72))
	if fw == 0 {
		goto cs
	}
	kI = m.T0[fw].(func(*base.Module, int32, int32) int32)(m, d, fv)
	a = m.M
	aE = kI
ct:
	if aE != 0 {
		goto bP
	}
	fx = e
	fy = 638
	fz = C
	fA = c
	fB = d
	goto bO
cs:
	kJ = m.Env.PyObject_GetAttr(m, d, fv)
	a = m.M
	aE = kJ
	goto ct
bQ:
	da = *(*int32)(unsafe.Add(a, uint32(C)+8))
	db = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fC = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < fC {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = fC + 1
cu:
	fD = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < fD {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = fD + 1
cv:
	fE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fE {
		goto aC
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fF
	if fF != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aC:
	fG = b + 96
	aG = db
	fH = 2
	bh = da
	goto bR
cw:
	kT = m.G5
	kU = m.G10
	kV = m.G9
	fR = base.B2i32(A == kV) | (base.B2i32(A == kU) | base.B2i32(A == kT))
	if fR != 1 {
		goto cx
	}
	kW = m.G9
	fT = base.B2i32(A == kW)
cy:
	if fT != 0 {
		goto aD
	}
	dc = 0
	aH = Fn11075(m, p, dc, dc)
	a = m.M
	if aH == dc {
		goto aE
	}
	fU = 0
	kX = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[870])))
	fV = Fn11091(m, aH, kY)
	a = m.M
	if fU <= fV {
		goto cz
	}
	iv = aH
	iw = fU
	ix = 640
cA:
	cu = 0
	al = iv
	bB = cu
	bC = i
	bD = iw
	bE = cu
	bF = e
	bG = ix
	bH = cu
	bI = cu
	bJ = p
	bK = g
	bL = c
	bM = d
	goto i
bT:
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[871])))
	p = m.T0[fQ].(func(*base.Module, int32, int32) int32)(m, g, kS)
	a = m.M
	if p != 0 {
		goto cw
	}
	goto bU
aF:
	r = iu
	s = i
	t = 0
	u = p
	v = g
	w = c
	goto a
aG:
	iu = 642
	goto aF
d:
	k8 = m.G5
	if i != k8 {
		q = i
		goto H
	}
	gb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gb {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = gb + 1
cB:
	k9 = m.G5
	gc = *(*int32)(unsafe.Add(a, uint32(k9)))
	if 1073741823 < gc {
		q = e
		goto H
	}
	la = m.G5
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(la))) = gd
	if gd != 0 {
		q = e
		goto H
	}
	lb = m.G5
	m.Env.X_Py_Dealloc(m, lb)
	a = m.M
	q = e
H:
	ge = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[860])))
	dg = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[861])))
	ld = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, lc, dg, ld)
	a = m.M
	if bj == 0 {
		goto cC
	}
	gf = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gf {
		V = bj
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = gf + 1
	V = bj
aH:
	lh = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[872])))
	li = *(*int32)(unsafe.Add(a, uint32(V)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(li)+72))
	if gj == 0 {
		goto cD
	}
	lj = m.T0[gj].(func(*base.Module, int32, int32) int32)(m, V, gi)
	a = m.M
	o = lj
cE:
	if o != 0 {
		goto cF
	}
	dh = 0
	aM = q
	aN = dh
	aO = dh
	aP = dh
	aQ = e
	aR = 647
	aS = V
	aT = f
	aU = g
	aV = c
	aW = d
	goto s
aI:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	f = ga
	goto d
aD:
	if fR == 0 {
		goto cG
	}
	k2 = m.G9
	f2 = base.B2i32(A == k2)
cH:
	if f2 == 0 {
		goto cI
	}
	f = p
	goto d
cz:
	fW = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fW {
		goto aJ
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fX
	if fX != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aJ:
	if fV == 0 {
		goto aD
	}
	kZ = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[873])))
	fY = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < fY {
		cm = dd
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = fY + 1
	k0 = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[873])))
	cm = k1
cJ:
	fZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fZ {
		f = cm
		goto d
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = f0
	if f0 == 0 {
		ga = cm
		goto aI
	}
	f = cm
	goto d
aE:
	iu = 640
	goto aF
cx:
	fS = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if fS < 0 {
		goto aE
	}
	fT = fS
	goto cy
cG:
	f1 = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if f1 < 0 {
		goto aG
	}
	f2 = f1
	goto cH
cI:
	de = 0
	aI = Fn11075(m, p, de, de)
	a = m.M
	if aI == de {
		goto aG
	}
	f3 = 0
	k3 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[874])))
	f4 = Fn11084(m, aI, k4)
	a = m.M
	if !(f3 <= f4) {
		iv = aI
		iw = f3
		ix = 642
		goto cA
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < f5 {
		goto aK
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = f6
	if f6 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aK:
	if f4 == 0 {
		f = p
		goto d
	}
	k5 = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[875])))
	f7 = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < f7 {
		cn = df
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = f7 + 1
	k6 = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[875])))
	cn = k7
cK:
	f8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f8 {
		f = cn
		goto d
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = f9
	if f9 != 0 {
		f = cn
		goto d
	}
	ga = cn
	goto aI
cC:
	gg = m.Env.PyErr_Occurred(m)
	a = m.M
	if gg == 0 {
		goto aL
	}
	le = m.G18
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	lg = m.Env.PyErr_GivenExceptionMatches(m, gg, lf)
	a = m.M
	if lg != 0 {
		goto cL
	}
	r = 647
	s = q
	t = bi
	u = f
	v = g
	w = c
	goto a
aL:
	gh = Fn10904(m, dg)
	a = m.M
	if gh != 0 {
		V = gh
		goto aH
	}
	r = 647
	s = q
	t = bi
	u = f
	v = g
	w = c
	goto a
cL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aL
cD:
	lk = m.Env.PyObject_GetAttr(m, V, gi)
	a = m.M
	o = lk
	goto cE
cF:
	gk = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gk {
		goto aM
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gl
	if gl != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aM:
	gm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gm {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = gm + 1
cM:
	gn = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[860])))
	di = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[861])))
	lm = *(*int32)(unsafe.Add(a, uint32(di)+12))
	bk = m.Env.X_PyDict_GetItem_KnownHash(m, ll, di, lm)
	a = m.M
	if bk == 0 {
		goto cN
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gp {
		W = bk
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = gp + 1
	W = bk
aN:
	lq = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[872])))
	lr = *(*int32)(unsafe.Add(a, uint32(W)+4))
	gt = *(*int32)(unsafe.Add(a, uint32(lr)+72))
	if gt == 0 {
		goto cO
	}
	ls = m.T0[gt].(func(*base.Module, int32, int32) int32)(m, W, gs)
	a = m.M
	y = ls
cP:
	gu = 647
	if y == 0 {
		is = W
		goto aO
	}
	gv = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gv {
		goto aP
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gw
	if gw != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aP:
	gx = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gx {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = gx + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = q
	lu = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[876])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	gy = 0
	aJ = m.Env.PyObject_VectorcallMethod(m, lv, b+96, int32(-2147483646), gy)
	a = m.M
	gz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gz {
		goto I
	}
	dj = gz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dj
	if dj != 0 {
		gB = dj
		goto cR
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	gA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gA {
		goto I
	}
	gB = gA
cR:
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gC
	if gC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
I:
	if aJ == 0 {
		is = gy
		goto aO
	}
	dk = 0
	bl = Fn11075(m, aJ, 1, dk)
	a = m.M
	if bl == dk {
		dz = dk
		dA = gu
		dB = aJ
		goto J
	}
	gD = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gD {
		goto aQ
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gE
	if gE != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bl
	lw = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[877])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = o
	co = m.Env.PyObject_VectorcallMethod(m, lx, b+96, int32(-2147483646), int32(0))
	a = m.M
	gF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gF {
		goto aR
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gG
	if gG != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aR:
	gH = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gH {
		goto aS
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gI
	if gI != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aS:
	gJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gJ {
		goto aT
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gK
	if gK != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aT:
	if co != 0 {
		goto cS
	}
	r = 647
	s = q
	t = 0
	u = f
	v = g
	w = c
	goto a
J:
	bp = 0
	aL = o
	bq = q
	br = dz
	bs = e
	bt = dA
	bu = dB
	bv = o
	bw = f
	bx = g
	by = c
	bz = d
	goto p
aU:
	it = 0
	dz = it
	dA = 647
	dB = it
	goto J
cN:
	gq = m.Env.PyErr_Occurred(m)
	a = m.M
	if gq == 0 {
		goto cT
	}
	ln = m.G18
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	lp = m.Env.PyErr_GivenExceptionMatches(m, gq, lo)
	a = m.M
	if lp == 0 {
		goto aU
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cT:
	gr = Fn10904(m, di)
	a = m.M
	if gr == 0 {
		goto aU
	}
	W = gr
	goto aN
cO:
	lt = m.Env.PyObject_GetAttr(m, W, gs)
	a = m.M
	y = lt
	goto cP
aO:
	dz = is
	dA = gu
	dB = 0
	goto J
cS:
	gL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gL {
		goto aV
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gM
	if gM != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aV:
	cp = 0
	gN = Fn11075(m, co, cp, cp)
	a = m.M
	if gN == cp {
		goto cU
	}
	z = gN
	j = co
cV:
	gO = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[860])))
	dl = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[861])))
	lz = *(*int32)(unsafe.Add(a, uint32(dl)+12))
	bm = m.Env.X_PyDict_GetItem_KnownHash(m, ly, dl, lz)
	a = m.M
	if bm == 0 {
		goto cW
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gP {
		X = bm
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = gP + 1
	X = bm
aW:
	lD = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[878])))
	lE = *(*int32)(unsafe.Add(a, uint32(X)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(lE)+72))
	if gT == 0 {
		goto cX
	}
	lF = m.T0[gT].(func(*base.Module, int32, int32) int32)(m, X, gS)
	a = m.M
	af = lF
cY:
	if af != 0 {
		goto cZ
	}
	g9 = X
	ha = 0
c0:
	hb = 0
	bp = z
	aL = g9
	bq = j
	br = ha
	bs = e
	bt = 648
	bu = hb
	bv = hb
	bw = f
	bx = g
	by = c
	bz = d
	goto p
K:
	dy = 0
	al = z
	bB = dy
	bC = j
	bD = dv
	bE = dw
	bF = e
	bG = dx
	bH = dy
	bI = dy
	bJ = f
	bK = g
	bL = c
	bM = d
	goto i
L:
	ir = 0
	dv = ir
	dw = ir
	dx = du
	goto K
aX:
	du = 648
	goto L
aY:
	if hs != 0 {
		goto c1
	}
	l = j
M:
	hv = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hv {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = hv + 1
c2:
	l7 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	l8 = m.G23
	if l7 == l8 {
		goto c3
	}
	aK = 0
	hA = -2147483646
	bo = L
	hB = b + 100
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aK
	h = Fn10894(m, bo, hB, hA)
	a = m.M
	if aK == 0 {
		goto N
	}
	hC = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hC {
		goto N
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = hD
	if hD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
N:
	hE = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hE {
		goto aZ
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hF
	if hF != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aZ:
	if h != 0 {
		goto c5
	}
	D = l
	E = b
	F = 0
	G = e
	Z = 652
	H = f
	I = g
	J = c
	K = d
	goto b
cU:
	hr = m.G1
	Fn10885(m, hr+57152, 648, hr+2805)
	a = m.M
	iB = co
	iC = cp
	iD = f
	iE = g
	iF = c
	goto ag
c6:
	hp = 0
	hq = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if hp <= hq {
		hs = hq
		goto aY
	}
	D = j
	E = b
	F = hp
	G = e
	Z = 650
	H = f
	I = g
	J = c
	K = d
	goto b
c7:
	D = cr
	E = b
	F = do
	G = e
	Z = 648
	H = f
	I = g
	J = c
	K = d
	goto b
cW:
	gQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if gQ == 0 {
		goto c8
	}
	lA = m.G18
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	lC = m.Env.PyErr_GivenExceptionMatches(m, gQ, lB)
	a = m.M
	if lC == 0 {
		goto aX
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c8:
	gR = Fn10904(m, dl)
	a = m.M
	if gR == 0 {
		goto aX
	}
	X = gR
	goto aW
cX:
	lG = m.Env.PyObject_GetAttr(m, X, gS)
	a = m.M
	af = lG
	goto cY
k:
	hj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+56))
	if hk == 0 {
		goto c9
	}
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+4))
	if hl != 0 {
		goto da
	}
c9:
	lU = *(*int32)(unsafe.Add(a, uint32(hj)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lU
	lV = m.G1
	lW = m.G15
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	lY = m.Env.PyErr_Format(m, lX, lV+58385, b+48)
	a = m.M
db:
	D = j
	E = b
	F = 0
	G = e
	Z = 649
	H = f
	I = g
	J = c
	K = d
	goto b
dc:
	hh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hh {
		goto k
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hi
	if hi != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto k
dd:
	hc = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hc {
		goto a0
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hd
	if hd != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a0:
	he = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < he {
		goto a1
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hf
	if hf != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a1:
	if g8 != 0 {
		goto k
	}
	lQ = m.G5
	lR = m.G10
	lS = m.G9
	hg = base.B2i32(c == lS) | (base.B2i32(c == lR) | base.B2i32(c == lQ))
	if hg != 1 {
		goto c6
	}
	lT = m.G9
	hs = base.B2i32(c == lT)
	goto aY
cZ:
	gU = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gU {
		goto a2
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gV
	if gV != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a2:
	dm = 0
	cq = 648
	gW = Fn11059(m, z, af)
	a = m.M
	if gW < dm {
		dv = af
		dw = dm
		dx = cq
		goto K
	}
	gX = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gX {
		goto a3
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gY
	if gY != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
a3:
	if gW != 0 {
		goto dc
	}
	gZ = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[860])))
	dn = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[861])))
	lI = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	bn = m.Env.X_PyDict_GetItem_KnownHash(m, lH, dn, lI)
	a = m.M
	if bn == 0 {
		goto de
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < g0 {
		Y = bn
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = g0 + 1
	Y = bn
a4:
	lM = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[879])))
	lN = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(lN)+72))
	if g4 == 0 {
		goto df
	}
	lO = m.T0[g4].(func(*base.Module, int32, int32) int32)(m, Y, g3)
	a = m.M
	ag = lO
dg:
	if ag == 0 {
		dv = Y
		dw = dm
		dx = cq
		goto K
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < g5 {
		goto a5
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = g6
	if g6 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
a5:
	g7 = 0
	g8 = Fn11059(m, z, ag)
	a = m.M
	if g7 <= g8 {
		goto dd
	}
	g9 = ag
	ha = g7
	goto c0
de:
	g1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g1 == 0 {
		goto dh
	}
	lJ = m.G18
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	lL = m.Env.PyErr_GivenExceptionMatches(m, g1, lK)
	a = m.M
	if lL == 0 {
		du = cq
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dh:
	g2 = Fn10904(m, dn)
	a = m.M
	if g2 == 0 {
		du = cq
		goto L
	}
	Y = g2
	goto a4
df:
	lP = m.Env.PyObject_GetAttr(m, Y, g3)
	a = m.M
	ag = lP
	goto dg
di:
	hm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hm {
		goto a6
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hn
	if hn != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
a6:
	do = 0
	ho = Fn11075(m, cr, do, do)
	a = m.M
	if ho != 0 {
		z = ho
		j = cr
		goto cV
	}
	goto c7
da:
	lZ = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[880])))
	cr = m.T0[hl].(func(*base.Module, int32, int32) int32)(m, j, l4)
	a = m.M
	if cr != 0 {
		goto di
	}
	goto db
c1:
	l5 = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[881])))
	cs = m.Env.PyNumber_InPlaceAdd(m, j, l6)
	a = m.M
	if cs == 0 {
		D = j
		E = b
		F = 0
		G = e
		Z = 651
		H = f
		I = g
		J = c
		K = d
		goto b
	}
	ht = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ht {
		l = cs
		goto M
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hu
	if hu != 0 {
		l = cs
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = cs
	goto M
c3:
	dp = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(L)+12))
	hw = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < hw {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = hw + 1
dj:
	hx = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < hx {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = hx + 1
dk:
	hy = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hy {
		goto a7
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hz
	if hz != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
a7:
	aK = dq
	hA = 3
	bo = dp
	hB = b + 96
	goto c4
c5:
	l9 = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[866])))
	ma = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(ma)+72))
	if hH == 0 {
		goto dl
	}
	mb = m.T0[hH].(func(*base.Module, int32, int32) int32)(m, d, hG)
	a = m.M
	n = mb
dm:
	if n != 0 {
		goto dn
	}
	r = 653
	s = l
	t = h
	u = f
	v = g
	w = c
	goto a
dl:
	mc = m.Env.PyObject_GetAttr(m, d, hG)
	a = m.M
	n = mc
	goto dm
dn:
	md = *(*int32)(unsafe.Add(a, uint32(n)+4))
	me = m.G12
	if md != me {
		goto do
	}
	hI = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if hI&1 == 0 {
		goto dp
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if hJ <= 1073741823 {
		goto dq
	}
	aa = n
O:
	mk = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[882])))
	ah = Fn11126(m, aa, ml, 16)
	a = m.M
	if ah != 0 {
		goto dr
	}
	aX = l
	aY = b
	aZ = aa
	a0 = h
	a1 = e
	a2 = 653
	a3 = f
	a4 = g
	a5 = c
	a6 = d
	goto u
a8:
	dt = 0
	al = io
	bB = h
	bC = l
	bD = ip
	bE = dt
	bF = e
	bG = iq
	bH = dt
	bI = dt
	bJ = f
	bK = g
	bL = c
	bM = d
	goto i
a9:
	io = im
	ip = 0
	iq = in
	goto a8
ba:
	if 1073741823 < ds {
		aa = ct
		goto O
	}
	hN = ds + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hN
	if hN != 0 {
		aa = ct
		goto O
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	aa = ct
	goto O
bb:
	if dr != 0 {
		goto ds
	}
	im = n
	in = 653
	goto a9
do:
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[883])))
	mi = m.Env.PyNumber_And(m, n, mh)
	a = m.M
	dr = mi
	goto bb
dp:
	hL = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if hI&2 == 0 {
		hM = hL
		goto dt
	}
	hM = 1073741824 - hL
dt:
	mf = m.Env.PyLong_FromLong(m, hM&65535)
	a = m.M
	dr = mf
	goto bb
dq:
	hK = hJ + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = hK
	ds = hK
	ct = n
	goto ba
ds:
	mj = *(*int32)(unsafe.Add(a, uint32(n)))
	ds = mj
	ct = dr
	goto ba
dr:
	hO = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hO {
		goto bc
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hP
	if hP != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bc:
	mm = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[884])))
	mn = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hR = *(*int32)(unsafe.Add(a, uint32(mn)+76))
	if hR == 0 {
		goto du
	}
	mo = m.T0[hR].(func(*base.Module, int32, int32, int32) int32)(m, h, hQ, ah)
	a = m.M
	hS = mo
dv:
	hT = 0
	if hT <= hS {
		goto dw
	}
	io = ah
	ip = hT
	iq = 653
	goto a8
du:
	mp = m.Env.PyObject_SetAttr(m, h, hQ, ah)
	a = m.M
	hS = mp
	goto dv
dw:
	hU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hU {
		goto bd
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hV
	if hV != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bd:
	if hg == 0 {
		goto dx
	}
	mq = m.G9
	hX = base.B2i32(c == mq)
dy:
	if hX == 0 {
		goto dz
	}
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[885])))
	h0 = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[886])))
	mr = *(*int32)(unsafe.Add(a, uint32(h)+4))
	h1 = *(*int32)(unsafe.Add(a, uint32(mr)+76))
	if h1 == 0 {
		goto dA
	}
	ms = m.T0[h1].(func(*base.Module, int32, int32, int32) int32)(m, h, h0, hZ)
	a = m.M
	h2 = ms
dB:
	if 0 <= h2 {
		goto dC
	}
	r = 655
	s = l
	t = h
	u = f
	v = g
	w = c
	goto a
dx:
	hW = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= hW {
		hX = hW
		goto dy
	}
	r = 654
	s = l
	t = h
	u = f
	v = g
	w = c
	goto a
e:
	il = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < il {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = il + 1
dD:
	b7 = h
	b8 = l
	b9 = b
	ca = h
	cb = e
	cc = f
	cd = g
	ce = c
	cf = d
	goto X
be:
	m.Env.X_Py_Dealloc(m, ik)
	a = m.M
	goto e
dz:
	mE = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[887])))
	mF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	id = *(*int32)(unsafe.Add(a, uint32(mF)+72))
	if id == 0 {
		goto dE
	}
	mG = m.T0[id].(func(*base.Module, int32, int32) int32)(m, d, ic)
	a = m.M
	ab = mG
dF:
	if ab != 0 {
		goto dG
	}
	r = 658
	s = l
	t = h
	u = f
	v = g
	w = c
	goto a
dA:
	mt = m.Env.PyObject_SetAttr(m, h, h0, hZ)
	a = m.M
	h2 = mt
	goto dB
dC:
	mu = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[884])))
	mv = *(*int32)(unsafe.Add(a, uint32(h)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(mv)+72))
	if h4 == 0 {
		goto dH
	}
	mw = m.T0[h4].(func(*base.Module, int32, int32) int32)(m, h, h3)
	a = m.M
	ai = mw
dI:
	if ai != 0 {
		goto dJ
	}
	r = 656
	s = l
	t = h
	u = f
	v = g
	w = c
	goto a
dH:
	mx = m.Env.PyObject_GetAttr(m, h, h3)
	a = m.M
	ai = mx
	goto dI
dJ:
	my = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[882])))
	aj = Fn11140(m, ai, mz, 16, 1)
	a = m.M
	if aj == 0 {
		im = ai
		in = 656
		goto a9
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < h5 {
		goto bf
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = h6
	if h6 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bf:
	mA = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[884])))
	mB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	h8 = *(*int32)(unsafe.Add(a, uint32(mB)+76))
	if h8 == 0 {
		goto dK
	}
	mC = m.T0[h8].(func(*base.Module, int32, int32, int32) int32)(m, h, h7, aj)
	a = m.M
	h9 = mC
dL:
	if 0 <= h9 {
		goto dM
	}
	aX = l
	aY = b
	aZ = aj
	a0 = h
	a1 = e
	a2 = 656
	a3 = f
	a4 = g
	a5 = c
	a6 = d
	goto u
dK:
	mD = m.Env.PyObject_SetAttr(m, h, h7, aj)
	a = m.M
	h9 = mD
	goto dL
dM:
	ia = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ia {
		goto e
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ib
	if ib == 0 {
		ik = aj
		goto be
	}
	goto e
dE:
	mH = m.Env.PyObject_GetAttr(m, d, ic)
	a = m.M
	ab = mH
	goto dF
dG:
	mI = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[886])))
	mJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ig = *(*int32)(unsafe.Add(a, uint32(mJ)+76))
	if ig == 0 {
		goto dN
	}
	mK = m.T0[ig].(func(*base.Module, int32, int32, int32) int32)(m, h, ie, ab)
	a = m.M
	ih = mK
dO:
	if 0 <= ih {
		goto dP
	}
	aX = l
	aY = b
	aZ = ab
	a0 = h
	a1 = e
	a2 = 658
	a3 = f
	a4 = g
	a5 = c
	a6 = d
	goto u
dN:
	mL = m.Env.PyObject_SetAttr(m, h, ie, ab)
	a = m.M
	ih = mL
	goto dO
dP:
	ii = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ii {
		goto e
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ij
	if ij != 0 {
		goto e
	}
	ik = ab
	goto be
}
func Fn11161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, bI, b, bJ, Q, R, ag, bK, bL, j, N, bM, bN, bO, O, ah int32
	var i, ai, bP, S, bQ, s, aj, P, bR, bS, bT, ak, al, am, bU, bV int32
	var bW, an, k, ao, ap, aq, ar, bX, T, bY, t, as, at, bZ, b0, b1 int32
	var au, l, av, aw, ax, b2, ay, b3, U, b4, u, az, aA, b5, b6, b7 int32
	var aB, e, b8, b9, ca, cb, aC, cc, V, cd, v, aD, aE, ce, cf, cg int32
	var aF, n, aG, aH, aI, ch, aJ, ci, W, cj, w, aK, aL, ck, cl, cm int32
	var aM, f, cn, co, cp, cq, aN, cr, X, cs, x, aO, aP, ct, cu, cv int32
	var aQ, o, aR, aS, aT, aU, cw, Y, cx, y, aV, aW, cy, cz, cA, aX int32
	var g, cB, cC, cD, cE, aY, aZ, cF, cG, p, a0, a1, a2, a3, cH, cI int32
	var h, cJ, cK, cL, cM, a4, a5, a6, a7, Z, cN, cO, a8, cP, cQ, z int32
	var A, a9, ba, bb, aa, cR, cS, bc, cT, cU, B, C, bd, be, bf, bg int32
	var bh, bi, ab, cV, cW, bj, cX, cY, D, E, bk, bl, bm, bn, bo, bp int32
	var ac, cZ, c0, bq, c1, c2, F, G, br, bs, bt, bu, bv, bw, ad, c3 int32
	var c4, bx, c5, c6, H, I, by, bz, bA, J, K, ae, bB, bC, bD, c int32
	var d, bE, c7, q, r, bF, bG, bH, L int32
	var c8 int64
	_, _ = bO, bT
	af = 0
	bI = m.G0
	b = bI - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af
	bJ = m.G1
	c8 = *(*int64)(unsafe.Add(a, uint32(bJ)+uint32(_consts[888])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c8
	if l3 == af {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto b
	}
	if Q == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 38185
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 100125
	bR = m.G15
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, P+99579, b)
	a = m.M
b:
	bH = m.G1
	Fn10885(m, bH+38177, 840, bH+2805)
	a = m.M
	L = 0
d:
	m.G0 = b + 64
	return L
f:
	if q == 0 {
		L = r
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bF {
		L = r
		goto d
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bG
	if bG != 0 {
		L = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	L = r
	goto d
a:
	Fn10863(m, d)
	a = m.M
	bE = m.G1
	Fn10885(m, bE+38177, c, bE+2805)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	q = c7
	r = 0
	goto f
k:
	c = 841
	d = 0
	goto a
g:
	ao = Fn11059(m, i, k)
	a = m.M
	if 0 <= ao {
		goto N
	}
	c = 841
	d = k
	goto a
O:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto P
	}
	bU = m.G18
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_GivenExceptionMatches(m, am, bV)
	a = m.M
	if bW == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	an = Fn10904(m, S)
	a = m.M
	if an == 0 {
		goto k
	}
	k = an
	goto g
Q:
	if j == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	if al != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
h:
	ai = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[860])))
	S = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[889])))
	bQ = *(*int32)(unsafe.Add(a, uint32(S)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bP, S, bQ)
	a = m.M
	if s == 0 {
		goto O
	}
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		k = s
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aj + 1
	k = s
	goto g
i:
	if l2 != 1 {
		goto M
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ah {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ah + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	i = O
	goto h
j:
	bK = m.G1
	bL = Fn11038(m, l3, l1+l2<<2, b+56, b+52, l2, Q, bK+38185)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bL < 0 {
		goto Q
	}
	if l2 != 0 {
		i = j
		goto h
	}
	if j != 0 {
		i = j
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 38185
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 100125
	bM = m.G15
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, N+99579, b+32)
	a = m.M
	goto b
L:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ag {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ag + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	goto j
N:
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ap {
		goto l
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aq
	if aq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	if ao != 0 {
		goto c
	}
	ar = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[860])))
	T = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[890])))
	bY = *(*int32)(unsafe.Add(a, uint32(T)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bX, T, bY)
	a = m.M
	if t == 0 {
		goto T
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		l = t
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = as + 1
	l = t
m:
	av = Fn11059(m, i, l)
	a = m.M
	if 0 <= av {
		goto U
	}
	c = 843
	d = l
	goto a
n:
	c = 843
	d = 0
	goto a
o:
	c = 844
	d = 0
	goto a
c:
	bB = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < bC {
		q = i
		r = bB
		goto f
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = bC + 1
	q = i
	r = bD
	goto f
T:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto V
	}
	bZ = m.G18
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_GivenExceptionMatches(m, at, b0)
	a = m.M
	if b1 == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	au = Fn10904(m, T)
	a = m.M
	if au == 0 {
		goto n
	}
	l = au
	goto m
U:
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aw {
		goto p
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	if ax != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	b2 = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[860])))
	if av == 0 {
		goto W
	}
	b3 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[891])))
	b4 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, ay, U, b4)
	a = m.M
	if u == 0 {
		goto X
	}
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < az {
		e = u
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = az + 1
	e = u
q:
	b8 = m.G9
	if e == b8 {
		goto r
	}
	b9 = m.G10
	if e == b9 {
		goto r
	}
	ca = m.G5
	if e != ca {
		goto Y
	}
r:
	cb = m.G9
	bu = base.B2i32(e == cb)
Z:
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bv {
		goto s
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bw
	if bw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if bu != 0 {
		goto c
	}
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[892])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c4
	bx = 845
	c5 = m.G6
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	H = Fn10894(m, c6, b+60, -2147483647)
	a = m.M
	if H == ad {
		c = bx
		d = ad
		goto a
	}
	I = 0
	Fn10935(m, H, I, I, I)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < by {
		c = bx
		d = I
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bz
	bA = 845
	if bz != 0 {
		c = bA
		d = I
		goto a
	}
	J = H
	K = bA
e:
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	ae = K
t:
	c = ae
	d = 0
	goto a
W:
	cc = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[893])))
	cd = *(*int32)(unsafe.Add(a, uint32(V)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, ay, V, cd)
	a = m.M
	if v == 0 {
		goto aa
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		n = v
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aD + 1
	n = v
u:
	aG = Fn11059(m, i, n)
	a = m.M
	if 0 <= aG {
		goto ab
	}
	c = 847
	d = n
	goto a
X:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto ac
	}
	b5 = m.G18
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_GivenExceptionMatches(m, aA, b6)
	a = m.M
	if b7 == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	aB = Fn10904(m, U)
	a = m.M
	if aB == 0 {
		goto o
	}
	e = aB
	goto q
Y:
	aC = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= aC {
		bu = aC
		goto Z
	}
	c = 844
	d = e
	goto a
v:
	c = 847
	d = 0
	goto a
aa:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto ad
	}
	ce = m.G18
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_GivenExceptionMatches(m, aE, cf)
	a = m.M
	if cg == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	aF = Fn10904(m, V)
	a = m.M
	if aF == 0 {
		goto v
	}
	n = aF
	goto u
ab:
	aH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aH {
		goto w
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aI
	if aI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	ch = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[860])))
	if aG == 0 {
		goto ae
	}
	ci = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[894])))
	cj = *(*int32)(unsafe.Add(a, uint32(W)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, aJ, W, cj)
	a = m.M
	if w == 0 {
		goto af
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		f = w
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aK + 1
	f = w
x:
	cn = m.G9
	if f == cn {
		goto y
	}
	co = m.G10
	if f == co {
		goto y
	}
	cp = m.G5
	if f != cp {
		goto ag
	}
y:
	cq = m.G9
	bn = base.B2i32(f == cq)
ah:
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		goto z
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	if bp != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	if bn != 0 {
		goto c
	}
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[895])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c0
	bq = 849
	c1 = m.G6
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	F = Fn10894(m, c2, b+60, -2147483647)
	a = m.M
	if F == ac {
		c = bq
		d = ac
		goto a
	}
	G = 0
	Fn10935(m, F, G, G, G)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < br {
		c = bq
		d = G
		goto a
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bs
	bt = 849
	if bs == 0 {
		J = F
		K = bt
		goto e
	}
	c = bt
	d = G
	goto a
A:
	c = 848
	d = 0
	goto a
ae:
	cr = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[896])))
	cs = *(*int32)(unsafe.Add(a, uint32(X)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, aJ, X, cs)
	a = m.M
	if x == 0 {
		goto ai
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aO {
		o = x
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aO + 1
	o = x
B:
	aR = Fn11059(m, i, o)
	a = m.M
	if 0 <= aR {
		goto aj
	}
	c = 851
	d = o
	goto a
af:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto ak
	}
	ck = m.G18
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_GivenExceptionMatches(m, aL, cl)
	a = m.M
	if cm == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ak:
	aM = Fn10904(m, W)
	a = m.M
	if aM == 0 {
		goto A
	}
	f = aM
	goto x
ag:
	aN = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= aN {
		bn = aN
		goto ah
	}
	c = 848
	d = f
	goto a
C:
	c = 851
	d = 0
	goto a
ai:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto al
	}
	ct = m.G18
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_GivenExceptionMatches(m, aP, cu)
	a = m.M
	if cv == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	aQ = Fn10904(m, X)
	a = m.M
	if aQ == 0 {
		goto C
	}
	o = aQ
	goto B
aj:
	aS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aS {
		goto D
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aT
	if aT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	if aR == 0 {
		goto am
	}
	aU = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[860])))
	Y = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[897])))
	cx = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cw, Y, cx)
	a = m.M
	if y == 0 {
		goto an
	}
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aV {
		g = y
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aV + 1
	g = y
E:
	cB = m.G9
	if g == cB {
		goto F
	}
	cC = m.G10
	if g == cC {
		goto F
	}
	cD = m.G5
	if g != cD {
		goto ao
	}
F:
	cE = m.G9
	bg = base.B2i32(g == cE)
ap:
	bh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bh {
		goto G
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bi
	if bi != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	if bg != 0 {
		goto c
	}
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[898])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cW
	bj = 853
	cX = m.G6
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	D = Fn10894(m, cY, b+60, -2147483647)
	a = m.M
	if D == ab {
		c = bj
		d = ab
		goto a
	}
	E = 0
	Fn10935(m, D, E, E, E)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bk {
		c = bj
		d = E
		goto a
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bl
	bm = 853
	if bl == 0 {
		J = D
		K = bm
		goto e
	}
	c = bm
	d = E
	goto a
H:
	c = 852
	d = 0
	goto a
am:
	aZ = 855
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[899])))
	p = Fn10883(m, cG)
	a = m.M
	if p == 0 {
		ae = aZ
		goto t
	}
	a0 = Fn11059(m, i, p)
	a = m.M
	if a0 < 0 {
		c = aZ
		d = p
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a1 {
		goto I
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a2
	if a2 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
I:
	if a0 == 0 {
		goto aq
	}
	a3 = 856
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[900])))
	h = Fn10883(m, cI)
	a = m.M
	if h == 0 {
		ae = a3
		goto t
	}
	cJ = m.G9
	if h == cJ {
		goto J
	}
	cK = m.G10
	if h == cK {
		goto J
	}
	cL = m.G5
	if h != cL {
		goto ar
	}
J:
	cM = m.G9
	a5 = base.B2i32(h == cM)
as:
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a6 {
		goto K
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a7
	if a7 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	if a5 != 0 {
		goto c
	}
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[901])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cO
	a8 = 857
	cP = m.G6
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	z = Fn10894(m, cQ, b+60, -2147483647)
	a = m.M
	if z == Z {
		c = a8
		d = Z
		goto a
	}
	A = 0
	Fn10935(m, z, A, A, A)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a9 {
		c = a8
		d = A
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ba
	bb = 857
	if ba == 0 {
		J = z
		K = bb
		goto e
	}
	c = bb
	d = A
	goto a
an:
	aW = m.Env.PyErr_Occurred(m)
	a = m.M
	if aW == 0 {
		goto at
	}
	cy = m.G18
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_GivenExceptionMatches(m, aW, cz)
	a = m.M
	if cA == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	aX = Fn10904(m, Y)
	a = m.M
	if aX == 0 {
		goto H
	}
	g = aX
	goto E
ao:
	aY = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= aY {
		bg = aY
		goto ap
	}
	c = 852
	d = g
	goto a
aq:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[902])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cS
	bc = 860
	cT = m.G59
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	B = Fn10894(m, cU, b+60, -2147483647)
	a = m.M
	if B == aa {
		c = bc
		d = aa
		goto a
	}
	C = 0
	Fn10935(m, B, C, C, C)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bd {
		c = bc
		d = C
		goto a
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = be
	bf = 860
	if be == 0 {
		J = B
		K = bf
		goto e
	}
	c = bf
	d = C
	goto a
ar:
	a4 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if a4 < 0 {
		c = a3
		d = h
		goto a
	}
	a5 = a4
	goto as
}
