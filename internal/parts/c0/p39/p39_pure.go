//go:build !arm64 && !amd64

package p39

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p38"
	"unsafe"
)

func Fn3775(m *base.Module) int32 {
	a := m.M
	var ck, b, aQ, c, e, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv int32
	var cw, cx, cy, cz, cA, aR, x, cB, cC, cD, cE, cF, cG, cH, cI, cJ int32
	var aS, y, cK, cL, cM, cN, cO, cP, cQ, cR, cS, aT, z, cT, cU, cV int32
	var cW, cX, cY, cZ, c0, c1, aU, n, c2, c3, c4, c5, c6, c7, c8, c9 int32
	var da, db, aV, o, dc, dd, de, df, dg, dh, di, dj, dk, dl, aW, p int32
	var dm, dn, do, dp, dq, dr, ds, dt, du, dv, aX, A, dw, dx, dy, dz int32
	var dA, dB, dC, dD, dE, aY, aa, dF, dG, dH, dI, dJ, dK, aZ, B, dL int32
	var dM, dN, dO, dP, dQ, dR, dS, dT, a0, K, dU, dV, dW, dX, dY, dZ int32
	var d0, a1, ai, d1, d2, d3, d4, d5, a2, q, d6, d7, d8, d9, ea, eb int32
	var ec, ed, ee, ef, a3, f, eg, eh, ei, ej, ek, el, em, en, eo, ep int32
	var eq, er, es, et, eu, ev, a4, C, ew, ex, ey, ez, eA, eB, eC, eD int32
	var eE, a5, au, eF, eG, eH, eI, a6, av, eJ, eK, eL, eM, a7, aw, eN int32
	var eO, eP, eQ, a8, aj, eR, eS, eT, eU, eV, a9, ak, eW, eX, eY, eZ int32
	var e0, ba, al, e1, e2, e3, e4, e5, bb, i, e6, e7, e8, e9, fa, fb int32
	var fc, fd, fe, ff, fg, fh, bc, d, fi, fj, fk, fl, fm, fn, fo, fp int32
	var fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, bd, L, fB, fC, fD int32
	var fE, fF, fG, fH, be, g, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR int32
	var fS, fT, fU, bf, D, fV, fW, fX, fY, fZ, f0, f1, f2, f3, bg, h int32
	var f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, bh, E, gh int32
	var gi, gj, gk, gl, gm, gn, gp, gq, bi, N, gr, gs, gt, gu, gv, gw int32
	var gx, bj, am, gy, gz, gA, gB, gC, bk, O, gD, gE, gF, gG, gH, gI int32
	var gJ, bl, an, gK, gL, gM, gN, gO, bm, P, gP, gQ, gR, gS, gT, gU int32
	var gV, bn, F, gW, gX, gY, gZ, g0, g1, g2, g3, g4, bo, G, g5, g6 int32
	var g7, g8, g9, ha, hb, hc, hd, bp, H, he, hf, hg, hh, hi, hj, hk int32
	var hl, hm, bq, r, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, br, j int32
	var hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, bs, s, hI, hJ, hK int32
	var hL, hM, hN, hO, hP, hQ, hR, bt, t, hS, hT, hU, hV, hW, hX, hY int32
	var hZ, h0, h1, bu, Q, h2, h3, h4, h5, h6, h7, h8, bv, I, h9, ia int32
	var ib, ic, id, ie, ig, ih, ii, bw, k, ij, ik, il, im, in, io, ip int32
	var iq, ir, is, it, bx, u, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD int32
	var by, ao, iE, iF, iG, iH, iI, bz, v, iJ, iK, iL, iM, iN, iO, iP int32
	var iQ, iR, iS, bA, J, iT, iU, iV, iW, iX, iY, iZ, i0, bB, ax, i1 int32
	var i2, i3, i4, bC, ap, i5, i6, i7, i8, i9, bD, ay, ja, jb, jc, jd int32
	var bE, az, je, jf, jg, jh, bF, aA, ji, jj, jk, jl, bG, aB, jm, jn int32
	var jo, jp, bH, aC, jq, jr, js, jt, bI, aD, ju, jv, jw, jx, bJ, aq int32
	var jy, jz, jA, jB, jC, bK, ab, jD, jE, jF, jG, jH, jI, bL, ar, jJ int32
	var jK, jL, jM, jN, bM, ac, jO, jP, jQ, jR, jS, jT, bN, aE, jU, jV int32
	var jW, jX, bO, R, jY, jZ, j0, j1, j2, j3, j4, bP, S, j5, j6, j7 int32
	var j8, j9, ka, kb, bQ, ad, kc, kd, ke, kf, kg, kh, bR, l, ki, kj int32
	var kk, kl, km, kn, ko, kp, kq, kr, ks, bS, as, kt, ku, kv, kw, kx int32
	var bT, aF, ky, kz, kA, kB, bU, T, kC, kD, kE, kF, kG, kH, kI, bV int32
	var ae, kJ, kK, kL, kM, kN, kO, bW, af, kP, kQ, kR, kS, kT, kU, bX int32
	var U, kV, kW, kX, kY, kZ, k0, k1, bY, aG, k2, k3, k4, k5, bZ, ag int32
	var k6, k7, k8, k9, la, lb, b0, V, lc, ld, le, lf, lg, lh, b1, W int32
	var li, lj, lk, ll, lm, ln, lo, b2, aH, lp, lq, lr, ls, b3, ah, lt int32
	var lu, lv, lw, lx, ly, b4, aI, lz, lA, lB, lC, b5, at, lD, lE, lF int32
	var lG, lH, b6, aJ, lI, lJ, lK, lL, b7, aK, lM, lN, lO, lP, b8, aL int32
	var lQ, lR, lS, lT, b9, w, lU, lV, lW, lX, lY, lZ, l0, l1, l2, l3 int32
	var ca, aM, l4, l5, l6, l7, cb, X, l8, l9, ma, mb, mc, md, me, cc int32
	var Y, mf, mg, mh, mi, mj, mk, ml, cd, Z, mm, mn, mo, mp, mq, mr int32
	var ms, ce, cf, cg, aO, ch, aP, ci, cj, aN int32
	var mt, mu, mv, mw, mx, my, mz, mA, mB, mC, mD, mE, mF, mG, mH, mI int64
	var mJ, mK, mL, mM, mN, mO, mP, mQ, mR, mS, mT, mU, mV, mW, mX, mY int64
	var mZ, m0, m1, m2, m3, m4, m5, m6, m7, m8, m9, na, nb, nc, nd, ne int64
	var nf, ng, nh, ni, nj, nk, nl, nm, nn, no, np, nq, nr, ns, nt, nu int64
	var nv, nw, nx, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ, nK int64
	var nL, nM, nN, nO, nP, nQ, nR int64
	ck = m.G0
	b = ck - 752
	m.G0 = b
	aQ = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		aN = aQ
		goto b
	}
	e = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = cx
	mt = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = mt
	cy = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[14])))
	cz = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[15])))
	cA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[16])))
	aR = Fn3809(m, b+680, b+688, cy, cz, cA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[17]))) = aR
	if aR == 0 {
		goto a
	}
	x = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = cG
	mu = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = mu
	cH = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[14])))
	cI = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[24])))
	cJ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[25])))
	aS = Fn3809(m, b+672, b+688, cH, cI, cJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[26]))) = aS
	if aS == 0 {
		goto a
	}
	y = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = cP
	mv = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = mv
	cQ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[14])))
	cR = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[29])))
	cS = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[25])))
	aT = Fn3809(m, b+664, b+688, cQ, cR, cS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[30]))) = aT
	if aT == 0 {
		goto a
	}
	z = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = cY
	mw = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = mw
	cZ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[14])))
	c0 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[33])))
	c1 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[25])))
	aU = Fn3809(m, b+656, b+688, cZ, c0, c1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[34]))) = aU
	if aU == 0 {
		goto a
	}
	n = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[14])))
	da = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[36])))
	db = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[37])))
	mx = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = mx
	aV = Fn3809(m, b+648, b+688, c9, da, db, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[39]))) = aV
	if aV == 0 {
		goto a
	}
	o = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = de
	df = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[14])))
	dk = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[41])))
	dl = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[25])))
	my = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = my
	aW = Fn3809(m, b+640, b+688, dj, dk, dl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[43]))) = aW
	if aW == 0 {
		goto a
	}
	p = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[14])))
	du = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[45])))
	dv = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[25])))
	mz = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = mz
	aX = Fn3809(m, b+632, b+688, dt, du, dv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[47]))) = aX
	if aX == 0 {
		goto a
	}
	A = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = dB
	mA = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = mA
	dC = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[14])))
	dD = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[51])))
	dE = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[25])))
	aY = Fn3809(m, b+624, b+688, dC, dD, dE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[52]))) = aY
	if aY == 0 {
		goto a
	}
	aa = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = dH
	mB = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = mB
	dI = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[14])))
	dJ = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[54])))
	dK = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[25])))
	aZ = Fn3809(m, b+616, b+688, dI, dJ, dK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[55]))) = aZ
	if aZ == 0 {
		goto a
	}
	B = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = dQ
	mC = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = mC
	dR = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[14])))
	dS = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[62])))
	dT = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[25])))
	a0 = Fn3809(m, b+608, b+688, dR, dS, dT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[63]))) = a0
	if a0 == 0 {
		goto a
	}
	K = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = dX
	mD = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = mD
	dY = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[14])))
	dZ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[68])))
	d0 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[69])))
	a1 = Fn3809(m, b+600, b+688, dY, dZ, d0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[70]))) = a1
	if a1 == 0 {
		goto a
	}
	ai = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = d2
	mE = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = mE
	d3 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[14])))
	d4 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[72])))
	d5 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[73])))
	a2 = Fn3809(m, b+592, b+688, d3, d4, d5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[74]))) = a2
	if a2 == 0 {
		goto a
	}
	q = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[14])))
	ee = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[75])))
	ef = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[76])))
	mF = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = mF
	a3 = Fn3809(m, b+584, b+688, ed, ee, ef, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[78]))) = a3
	if a3 == 0 {
		goto a
	}
	f = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = el
	em = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = em
	en = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = er
	es = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = es
	mG = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = mG
	et = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[14])))
	eu = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[84])))
	ev = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[85])))
	a4 = Fn3809(m, b+576, b+688, et, eu, ev, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[86]))) = a4
	if a4 == 0 {
		goto a
	}
	C = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = eB
	mH = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = mH
	eC = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[14])))
	eD = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[88])))
	eE = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[89])))
	a5 = Fn3809(m, b+568, b+688, eC, eD, eE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[90]))) = a5
	if a5 == 0 {
		goto a
	}
	au = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = eF
	mI = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = mI
	eG = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[14])))
	eH = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[92])))
	eI = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[93])))
	a6 = Fn3809(m, b+560, b+688, eG, eH, eI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[94]))) = a6
	if a6 == 0 {
		goto a
	}
	av = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = eJ
	mJ = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = mJ
	eK = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[14])))
	eL = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[96])))
	eM = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[97])))
	a7 = Fn3809(m, b+552, b+688, eK, eL, eM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[98]))) = a7
	if a7 == 0 {
		goto a
	}
	aw = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = eN
	mK = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = mK
	eO = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[14])))
	eP = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[100])))
	eQ = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[101])))
	a8 = Fn3809(m, b+544, b+688, eO, eP, eQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[102]))) = a8
	if a8 == 0 {
		goto a
	}
	aj = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = eS
	mL = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = mL
	eT = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[14])))
	eU = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[104])))
	eV = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[105])))
	a9 = Fn3809(m, b+536, b+688, eT, eU, eV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[106]))) = a9
	if a9 == 0 {
		goto a
	}
	ak = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = eX
	mM = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = mM
	eY = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[14])))
	eZ = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[108])))
	e0 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[109])))
	ba = Fn3809(m, b+528, b+688, eY, eZ, e0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[110]))) = ba
	if ba == 0 {
		goto a
	}
	al = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = e2
	mN = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = mN
	e3 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[14])))
	e4 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[113])))
	e5 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[114])))
	bb = Fn3809(m, b+520, b+688, e3, e4, e5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[115]))) = bb
	if bb == 0 {
		goto a
	}
	i = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = fe
	mO = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = mO
	ff = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[14])))
	fg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[118])))
	fh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[119])))
	bc = Fn3809(m, b+512, b+688, ff, fg, fh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[120]))) = bc
	if bc == 0 {
		goto a
	}
	d = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = fx
	mP = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = mP
	fy = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[14])))
	fz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[125])))
	fA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[126])))
	bd = Fn3809(m, b+504, b+688, fy, fz, fA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[127]))) = bd
	if bd == 0 {
		goto a
	}
	L = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = fE
	mQ = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = mQ
	fF = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[14])))
	fG = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[130])))
	fH = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[131])))
	be = Fn3809(m, b+496, b+688, fF, fG, fH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[132]))) = be
	if be == 0 {
		goto a
	}
	g = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = fR
	mR = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = mR
	fS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14])))
	fT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[139])))
	fU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[140])))
	bf = Fn3809(m, b+488, b+688, fS, fT, fU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[141]))) = bf
	if bf == 0 {
		goto a
	}
	D = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = f0
	mS = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = mS
	f1 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[14])))
	f2 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[143])))
	f3 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[144])))
	bg = Fn3809(m, b+480, b+688, f1, f2, f3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[145]))) = bg
	if bg == 0 {
		goto a
	}
	h = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = gd
	mT = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = mT
	ge = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[14])))
	gf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[147])))
	gg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[148])))
	bh = Fn3809(m, b+472, b+688, ge, gf, gg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[149]))) = bh
	if bh == 0 {
		goto a
	}
	E = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = gm
	mU = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = mU
	gn = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[14])))
	gp = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[151])))
	gq = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[152])))
	bi = Fn3809(m, b+464, b+688, gn, gp, gq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[153]))) = bi
	if bi == 0 {
		goto a
	}
	N = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = gu
	mV = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = mV
	gv = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[14])))
	gw = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[155])))
	gx = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[156])))
	bj = Fn3809(m, b+456, b+688, gv, gw, gx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[157]))) = bj
	if bj == 0 {
		goto a
	}
	am = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = gz
	mW = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = mW
	gA = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[14])))
	gB = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[159])))
	gC = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[160])))
	bk = Fn3809(m, b+448, b+688, gA, gB, gC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[161]))) = bk
	if bk == 0 {
		goto a
	}
	O = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = gG
	mX = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = mX
	gH = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[14])))
	gI = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[163])))
	gJ = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[156])))
	bl = Fn3809(m, b+440, b+688, gH, gI, gJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[164]))) = bl
	if bl == 0 {
		goto a
	}
	an = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = gL
	mY = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = mY
	gM = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[14])))
	gN = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[166])))
	gO = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[160])))
	bm = Fn3809(m, b+432, b+688, gM, gN, gO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[167]))) = bm
	if bm == 0 {
		goto a
	}
	P = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = gS
	mZ = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = mZ
	gT = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[14])))
	gU = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[169])))
	gV = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[170])))
	bn = Fn3809(m, b+424, b+688, gT, gU, gV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[171]))) = bn
	if bn == 0 {
		goto a
	}
	F = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = g1
	m0 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = m0
	g2 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[14])))
	g3 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[173])))
	g4 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[174])))
	bo = Fn3809(m, b+416, b+688, g2, g3, g4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[175]))) = bo
	if bo == 0 {
		goto a
	}
	G = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = ha
	m1 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = m1
	hb = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[14])))
	hc = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[177])))
	hd = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[178])))
	bp = Fn3809(m, b+408, b+688, hb, hc, hd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[179]))) = bp
	if bp == 0 {
		goto a
	}
	H = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = hj
	m2 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = m2
	hk = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[14])))
	hl = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[182])))
	hm = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[183])))
	bq = Fn3809(m, b+400, b+688, hk, hl, hm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[184]))) = bq
	if bq == 0 {
		goto a
	}
	r = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[14])))
	hv = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[185])))
	hw = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[186])))
	m3 = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = m3
	br = Fn3809(m, b+392, b+688, hu, hv, hw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[188]))) = br
	if br == 0 {
		goto a
	}
	j = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[14])))
	hG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[192])))
	hH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[193])))
	m4 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[194])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = m4
	bs = Fn3809(m, b+384, b+688, hF, hG, hH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[195]))) = bs
	if bs == 0 {
		goto a
	}
	s = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[14])))
	hQ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[196])))
	hR = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[197])))
	m5 = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = m5
	bt = Fn3809(m, b+376, b+688, hP, hQ, hR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[199]))) = bt
	if bt == 0 {
		goto a
	}
	t = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = hU
	hV = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = hV
	hW = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[14])))
	h0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[200])))
	h1 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[201])))
	m6 = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = m6
	bu = Fn3809(m, b+368, b+688, hZ, h0, h1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[203]))) = bu
	if bu == 0 {
		goto a
	}
	Q = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = h2
	h3 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = h5
	m7 = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = m7
	h6 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[14])))
	h7 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[205])))
	h8 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[206])))
	bv = Fn3809(m, b+360, b+688, h6, h7, h8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[207]))) = bv
	if bv == 0 {
		goto a
	}
	I = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = ie
	m8 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = m8
	ig = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[14])))
	ih = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[210])))
	ii = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[211])))
	bw = Fn3809(m, b+352, b+688, ig, ih, ii, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[212]))) = bw
	if bw == 0 {
		goto a
	}
	k = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = il
	im = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = im
	in = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = in
	io = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[14])))
	is = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[213])))
	it = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[214])))
	m9 = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = m9
	bx = Fn3809(m, b+344, b+688, ir, is, it, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[216]))) = bx
	if bx == 0 {
		goto a
	}
	u = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = iv
	iw = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = ix
	iy = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = iy
	iz = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[14])))
	iC = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[219])))
	iD = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[220])))
	na = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = na
	by = Fn3809(m, b+336, b+688, iB, iC, iD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[222]))) = by
	if by == 0 {
		goto a
	}
	ao = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = iF
	nb = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = nb
	iG = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[14])))
	iH = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[224])))
	iI = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[225])))
	bz = Fn3809(m, b+328, b+688, iG, iH, iI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[226]))) = bz
	if bz == 0 {
		goto a
	}
	v = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = iJ
	iK = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = iO
	iP = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = iP
	iQ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[14])))
	iR = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[72])))
	iS = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[228])))
	nc = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = nc
	bA = Fn3809(m, b+320, b+688, iQ, iR, iS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[230]))) = bA
	if bA == 0 {
		goto a
	}
	J = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = iV
	iW = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = iW
	iX = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = iX
	nd = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = nd
	iY = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[14])))
	iZ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[235])))
	i0 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[236])))
	bB = Fn3809(m, b+312, b+688, iY, iZ, i0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[237]))) = bB
	if bB == 0 {
		goto a
	}
	ax = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = i1
	ne = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ne
	i2 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[14])))
	i3 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[239])))
	i4 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[240])))
	bC = Fn3809(m, b+304, b+688, i2, i3, i4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[241]))) = bC
	if bC == 0 {
		goto a
	}
	ap = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = i5
	i6 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = i6
	nf = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = nf
	i7 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[14])))
	i8 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[243])))
	i9 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[244])))
	bD = Fn3809(m, b+296, b+688, i7, i8, i9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[245]))) = bD
	if bD == 0 {
		goto a
	}
	ay = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = ja
	ng = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[246])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ng
	jb = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[14])))
	jc = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[247])))
	jd = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[248])))
	bE = Fn3809(m, b+288, b+688, jb, jc, jd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[249]))) = bE
	if bE == 0 {
		goto a
	}
	az = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = je
	nh = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = nh
	jf = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[14])))
	jg = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[251])))
	jh = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[248])))
	bF = Fn3809(m, b+280, b+688, jf, jg, jh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[252]))) = bF
	if bF == 0 {
		goto a
	}
	aA = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = ji
	ni = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ni
	jj = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[14])))
	jk = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[254])))
	jl = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[255])))
	bG = Fn3809(m, b+272, b+688, jj, jk, jl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[256]))) = bG
	if bG == 0 {
		goto a
	}
	aB = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = jm
	nj = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = nj
	jn = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[14])))
	jo = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[258])))
	jp = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[259])))
	bH = Fn3809(m, b+264, b+688, jn, jo, jp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[260]))) = bH
	if bH == 0 {
		goto a
	}
	aC = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = jq
	nk = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = nk
	jr = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[14])))
	js = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[60])))
	jt = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[262])))
	bI = Fn3809(m, b+256, b+688, jr, js, jt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[263]))) = bI
	if bI == 0 {
		goto a
	}
	aD = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = ju
	nl = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = nl
	jv = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[14])))
	jw = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[92])))
	jx = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[265])))
	bJ = Fn3809(m, b+248, b+688, jv, jw, jx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[266]))) = bJ
	if bJ == 0 {
		goto a
	}
	aq = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = jz
	nm = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = nm
	jA = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[14])))
	jB = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[269])))
	jC = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[270])))
	bK = Fn3809(m, b+240, b+688, jA, jB, jC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[271]))) = bK
	if bK == 0 {
		goto a
	}
	ab = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = jD
	jE = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = jE
	jF = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = jF
	nn = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[273])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = nn
	jG = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[14])))
	jH = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[274])))
	jI = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[275])))
	bL = Fn3809(m, b+232, b+688, jG, jH, jI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[276]))) = bL
	if bL == 0 {
		goto a
	}
	ar = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = jJ
	jK = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = jK
	no = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[277])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = no
	jL = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[14])))
	jM = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[278])))
	jN = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[279])))
	bM = Fn3809(m, b+224, b+688, jL, jM, jN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[280]))) = bM
	if bM == 0 {
		goto a
	}
	ac = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = jP
	jQ = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = jQ
	np = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = np
	jR = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[14])))
	jS = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[282])))
	jT = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[283])))
	bN = Fn3809(m, b+216, b+688, jR, jS, jT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[284]))) = bN
	if bN == 0 {
		goto a
	}
	aE = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = jU
	nq = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[285])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = nq
	jV = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[14])))
	jW = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[286])))
	jX = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[248])))
	bO = Fn3809(m, b+208, b+688, jV, jW, jX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[287]))) = bO
	if bO == 0 {
		goto a
	}
	R = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = jY
	jZ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = jZ
	j0 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = j0
	j1 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = j1
	nr = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[288])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = nr
	j2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[14])))
	j3 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[139])))
	j4 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[289])))
	bP = Fn3809(m, b+200, b+688, j2, j3, j4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[290]))) = bP
	if bP == 0 {
		goto a
	}
	S = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = j6
	j7 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = j7
	j8 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = j8
	ns = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ns
	j9 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[14])))
	ka = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[147])))
	kb = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[292])))
	bQ = Fn3809(m, b+192, b+688, j9, ka, kb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[293]))) = bQ
	if bQ == 0 {
		goto a
	}
	ad = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = kc
	kd = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = kd
	ke = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = ke
	nt = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = nt
	kf = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[14])))
	kg = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[295])))
	kh = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[296])))
	bR = Fn3809(m, b+184, b+688, kf, kg, kh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[297]))) = bR
	if bR == 0 {
		goto a
	}
	l = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = kj
	kk = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = kk
	kl = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = kl
	km = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = km
	kn = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = kn
	ko = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = ko
	kp = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = kp
	kq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[14])))
	kr = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[72])))
	ks = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[298])))
	nu = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = nu
	bS = Fn3809(m, b+176, b+688, kq, kr, ks, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[300]))) = bS
	if bS == 0 {
		goto a
	}
	as = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = kt
	ku = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = ku
	nv = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[301])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = nv
	kv = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[14])))
	kw = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[243])))
	kx = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[302])))
	bT = Fn3809(m, b+168, b+688, kv, kw, kx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[303]))) = bT
	if bT == 0 {
		goto a
	}
	aF = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = ky
	nw = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[304])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = nw
	kz = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[14])))
	kA = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[305])))
	kB = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[306])))
	bU = Fn3809(m, b+160, b+688, kz, kA, kB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[307]))) = bU
	if bU == 0 {
		goto a
	}
	T = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = kC
	kD = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = kD
	kE = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = kE
	kF = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = kF
	nx = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = nx
	kG = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[14])))
	kH = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[309])))
	kI = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[310])))
	bV = Fn3809(m, b+152, b+688, kG, kH, kI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[311]))) = bV
	if bV == 0 {
		goto a
	}
	ae = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = kJ
	kK = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = kK
	kL = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = kL
	ny = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ny
	kM = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[14])))
	kN = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[313])))
	kO = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[314])))
	bW = Fn3809(m, b+144, b+688, kM, kN, kO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[315]))) = bW
	if bW == 0 {
		goto a
	}
	af = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = kP
	kQ = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = kQ
	kR = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = kR
	nz = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = nz
	kS = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[14])))
	kT = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[318])))
	kU = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[319])))
	bX = Fn3809(m, b+136, b+688, kS, kT, kU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[320]))) = bX
	if bX == 0 {
		goto a
	}
	U = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = kV
	kW = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = kW
	kX = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = kX
	kY = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = kY
	nA = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = nA
	kZ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[14])))
	k0 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[322])))
	k1 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[323])))
	bY = Fn3809(m, b+128, b+688, kZ, k0, k1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[324]))) = bY
	if bY == 0 {
		goto a
	}
	aG = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = k2
	nB = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[325])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = nB
	k3 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[14])))
	k4 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[326])))
	k5 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[327])))
	bZ = Fn3809(m, b+120, b+688, k3, k4, k5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[328]))) = bZ
	if bZ == 0 {
		goto a
	}
	ag = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = k6
	k7 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = k7
	k8 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = k8
	nC = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = nC
	k9 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[14])))
	la = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[330])))
	lb = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[331])))
	b0 = Fn3809(m, b+112, b+688, k9, la, lb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[332]))) = b0
	if b0 == 0 {
		goto a
	}
	V = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = lc
	ld = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = ld
	le = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = le
	nD = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(a, uint32(b)+700)) = nD
	nE = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[335])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = nE
	lf = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[14])))
	lg = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[336])))
	lh = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[337])))
	b1 = Fn3809(m, b+104, b+688, lf, lg, lh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[338]))) = b1
	if b1 == 0 {
		goto a
	}
	W = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = li
	lj = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = lj
	lk = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = lk
	ll = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = ll
	nF = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = nF
	lm = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[14])))
	ln = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[340])))
	lo = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[341])))
	b2 = Fn3809(m, b+96, b+688, lm, ln, lo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[342]))) = b2
	if b2 == 0 {
		goto a
	}
	aH = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = lp
	nG = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[343])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = nG
	lq = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[14])))
	lr = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[344])))
	ls = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[345])))
	b3 = Fn3809(m, b+88, b+688, lq, lr, ls, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[346]))) = b3
	if b3 == 0 {
		goto a
	}
	ah = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = lt
	lu = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = lu
	lv = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = lv
	nH = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[348])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = nH
	lw = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[14])))
	lx = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[349])))
	ly = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[350])))
	b4 = Fn3809(m, b+80, b+688, lw, lx, ly, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[351]))) = b4
	if b4 == 0 {
		goto a
	}
	aI = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = lz
	nI = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = nI
	lA = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[14])))
	lB = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[353])))
	lC = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[354])))
	b5 = Fn3809(m, b+72, b+688, lA, lB, lC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[355]))) = b5
	if b5 == 0 {
		goto a
	}
	at = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = lD
	lE = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = lE
	nJ = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[356])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = nJ
	lF = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[14])))
	lG = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[282])))
	lH = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[357])))
	b6 = Fn3809(m, b+64, b+688, lF, lG, lH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[358]))) = b6
	if b6 == 0 {
		goto a
	}
	aJ = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = lI
	nK = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[359])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = nK
	lJ = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[14])))
	lK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[360])))
	lL = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[361])))
	b7 = Fn3809(m, b+56, b+688, lJ, lK, lL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[362]))) = b7
	if b7 == 0 {
		goto a
	}
	aK = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = lM
	nL = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = nL
	lN = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[14])))
	lO = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[364])))
	lP = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[365])))
	b8 = Fn3809(m, b+48, b+688, lN, lO, lP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[366]))) = b8
	if b8 == 0 {
		goto a
	}
	aL = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = lQ
	nM = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[367])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = nM
	lR = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[14])))
	lS = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[92])))
	lT = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[368])))
	b9 = Fn3809(m, b+40, b+688, lR, lS, lT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[369]))) = b9
	if b9 == 0 {
		goto a
	}
	w = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = lU
	lV = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = lV
	lW = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = lW
	lX = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = lX
	lY = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = lY
	lZ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = lZ
	l0 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = l0
	l1 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[14])))
	l2 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[72])))
	l3 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[370])))
	nN = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[371])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = nN
	ca = Fn3809(m, b+32, b+688, l1, l2, l3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[372]))) = ca
	if ca == 0 {
		goto a
	}
	aM = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = l4
	nO = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[373])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = nO
	l5 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[14])))
	l6 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[286])))
	l7 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[248])))
	cb = Fn3809(m, b+24, b+688, l5, l6, l7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[374]))) = cb
	if cb == 0 {
		goto a
	}
	X = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = l8
	l9 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = l9
	ma = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = ma
	mb = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = mb
	nP = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[375])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = nP
	mc = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[14])))
	md = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[305])))
	me = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[376])))
	cc = Fn3809(m, b+16, b+688, mc, md, me, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[377]))) = cc
	if cc == 0 {
		goto a
	}
	Y = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = mf
	mg = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = mg
	mh = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = mh
	mi = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = mi
	nQ = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[378])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = nQ
	mj = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[14])))
	mk = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[379])))
	ml = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[380])))
	cd = Fn3809(m, b+8, b+688, mj, mk, ml, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[381]))) = cd
	if cd == 0 {
		goto a
	}
	Z = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = mm
	mn = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = mn
	mo = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = mo
	mp = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = mp
	nR = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[382])))
	*(*int64)(unsafe.Add(a, uint32(b))) = nR
	mq = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[14])))
	mr = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[383])))
	ms = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[384])))
	ce = Fn3809(m, b, b+688, mq, mr, ms, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[385]))) = ce
	if ce == 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cf {
		aN = 0
		goto b
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cg
	aO = 0
	if cg == aO {
		cj = aO
		goto c
	}
	aN = aO
b:
	m.G0 = b + 752
	return aN
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aN = cj
	goto b
a:
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ch {
		aN = aQ
		goto b
	}
	aP = -1
	ci = ch + aP
	*(*int32)(unsafe.Add(a, uint32(c))) = ci
	if ci != 0 {
		aN = aP
		goto b
	}
	cj = aP
	goto c
}
func Fn4085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eN, b, bi, eO, aA, bj, aQ, bk, aR, bl, eP, eQ, aS, bm, aT, bn int32
	var aB, eR, eS, eT, eU, eV, bo, aU, aV, bp, eW, bq, br, aW, W, X int32
	var eX, eY, eZ, e0, bs, e1, bt, u, c, e2, bu, e3, e4, p, d, e5 int32
	var e6, e7, e8, bv, bw, bx, by, bz, aX, e9, fa, bA, fb, fc, aj, aC int32
	var bB, bC, bD, bE, fd, bF, fe, bG, ff, fg, Y, bH, bI, fh, aY, fi int32
	var fj, bJ, fk, fl, ak, aD, bK, bL, aZ, bM, fm, fn, fo, fp, bN, bO int32
	var bP, bQ, bR, bS, fq, bT, fr, bU, fs, ft, q, fu, fv, fw, fx, bV int32
	var bW, bX, bY, bZ, fy, b0, fz, b1, fA, fB, x, b2, fC, a0, fD, al int32
	var b3, b4, fE, fF, fG, b5, y, fH, b6, fI, b7, fJ, fK, J, b8, b9 int32
	var ca, cb, cc, cd, ce, cf, cg, ch, ci, fL, a1, fM, am, cj, ck, fN int32
	var fO, fP, cl, z, fQ, cm, fR, cn, fS, fT, A, a2, co, cp, fU, fV int32
	var a3, a4, cq, cr, cs, ct, Z, an, cu, cv, fW, fX, aE, cw, cx, cy int32
	var cz, cA, cB, fY, cC, fZ, cD, f0, f1, l, cE, f2, f3, aa, a5, cF int32
	var cG, cH, f4, f5, f6, f7, f8, f9, ga, gb, cI, gc, gd, cJ, cK, aF int32
	var ge, cL, cM, cN, gf, k, cO, a6, i, v, gg, gh, cP, gi, a7, cQ int32
	var a8, cR, a9, cS, ba, cT, cU, gj, gk, gl, cV, cW, gm, cX, gn, cY int32
	var gp, gq, r, gr, gs, gt, gu, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int32
	var gv, gw, aG, c8, c9, da, db, gx, dc, gy, dd, gz, gA, s, gB, gC int32
	var gD, gE, de, df, dg, dh, di, gF, dj, gG, dk, gH, gI, K, dl, dm int32
	var gJ, dn, gK, do, gL, gM, ab, gN, gO, aH, dp, dq, dr, ds, dt, du int32
	var dv, dw, dx, dy, gP, gQ, aI, dz, dA, dB, dC, dD, dE, dF, j, ao int32
	var dG, dH, gR, gS, gT, gU, dI, dJ, gV, dK, gW, dL, gX, gY, n, w int32
	var gZ, g0, dM, aJ, dN, g1, dO, g2, g3, g4, bb, aK, dP, dQ, dR, dS int32
	var dT, dU, g5, dV, g6, dW, g7, g8, E, dX, dY, ac, L, dZ, d0, d1 int32
	var d2, g9, d3, ha, d4, hb, hc, d5, d6, d7, d8, d9, ad, ea, F, eb int32
	var ec, hd, ed, he, ee, hf, hg, ef, eg, eh, ei, ej, ek, el, bc, bd int32
	var be, em, en, eo, ep, eq, N, ae, af, ag, ah, ai, er, es, O, P int32
	var Q, R, S, et, eu, ap, aq, ar, as, at, au, av, aw, ev, ew, T int32
	var U, V, B, C, D, ex, ey, bf, bg, bh, e, f, g, h, ez, G int32
	var H, I, eA, eB, o, t, aL, eC, eD, aM, eE, eF, ax, aN, hh, hi int32
	var hj, aO, eG, eH, aP, eI, eJ, eK, ay, az int32
	var hk, hl, hm, eL, eM int64
	var hn float64
	_, _ = eT, hj
	eN = m.G0
	b = eN - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bi = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eO
	hk = *(*int64)(unsafe.Add(a, uint32(bi)+uint32(_consts[387])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hk
	if l3 == 0 {
		goto B
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aA < 0 {
		goto i
	}
	if aA == 0 {
		goto B
	}
	bj = l1 + l2<<2
	switch l2 {
	case 0:
		goto av
	case 1:
		goto C
	case 2:
		goto aw
	default:
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aB + 23814
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aB + 24710
	eR = m.G10
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = m.Env.PyErr_Format(m, eS, aB+98279, b)
	a = m.M
j:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aP == 0 {
		goto t
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eI {
		goto t
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eJ
	if eJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
t:
	eK = m.G1
	Fn3792(m, eK+23670, 1189, eK+969)
	a = m.M
	ay = b
	az = 0
k:
	m.G0 = ay + 80
	return az
i:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aO == 0 {
		goto j
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eG {
		goto j
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eH
	if eH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aN + 23814
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aN + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aN + 24710
	hh = m.G10
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = m.Env.PyErr_Format(m, hi, aN+98279, b+32)
	a = m.M
	goto i
ay:
	ax = W + 2
	goto e
az:
	ax = W + 3
	goto e
l:
	e1 = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[388])))
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(e2)+72))
	if bu == 0 {
		goto aA
	}
	e3 = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, c, bt)
	a = m.M
	p = e3
aB:
	d = 0
	if p != 0 {
		goto aC
	}
	e = b
	f = 0
	g = d
	h = 1190
a:
	ez = m.G1
	Fn3792(m, ez+23670, h, ez+969)
	a = m.M
	G = e
	H = f
	I = g
m:
	if H == 0 {
		o = G
		t = I
		goto b
	}
	eA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eA {
		o = G
		t = I
		goto b
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eB
	if eB != 0 {
		o = G
		t = I
		goto b
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	o = G
	t = I
b:
	aL = *(*int32)(unsafe.Add(a, uint32(o)+56))
	if aL == 0 {
		goto u
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eC {
		goto u
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eD
	if eD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
u:
	aM = *(*int32)(unsafe.Add(a, uint32(o)+60))
	if aM == 0 {
		ay = o
		az = t
		goto k
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eE {
		ay = o
		az = t
		goto k
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eF
	if eF != 0 {
		ay = o
		az = t
		goto k
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	ay = o
	az = t
	goto k
D:
	bo = (2 - l2) & 3
	if bo == 0 {
		aW = l2
		goto aD
	}
	aU = l2
	aV = b + 56 + l2<<2
	bp = bo
aE:
	eW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if eW == 0 {
		ax = aU
		goto e
	}
	bq = aU + 1
	br = bp + -1
	if br != 0 {
		aU = bq
		aV = aV + 4
		bp = br
		goto aE
	}
	aW = bq
aD:
	if uint32(l2+1) < 3 {
		goto l
	}
	W = aW
	X = b + 56 + aW<<2
aF:
	eX = *(*int32)(unsafe.Add(a, uint32(X)))
	if eX == 0 {
		ax = W
		goto e
	}
	eY = *(*int32)(unsafe.Add(a, uint32(X+4)))
	if eY != 0 {
		goto aG
	}
	ax = W + 1
	goto e
av:
	eU = m.G1
	eV = Fn3958(m, l3, bj, b+64, b+56, l2, aA, eU+23814)
	a = m.M
	if eV < 0 {
		goto i
	}
	goto D
B:
	if l2 != 2 {
		goto ax
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bm {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bm + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bn {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bn + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aT
	goto l
C:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	bl = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bl {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bl + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aR
	eP = m.G1
	eQ = Fn3958(m, l3, bj, b+64, b+56, l2, aA, eP+23814)
	a = m.M
	if eQ < 0 {
		goto i
	}
	if 1 < uint32(l2) {
		goto l
	}
	goto D
aw:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bk {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bk + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aQ
	goto C
aG:
	eZ = *(*int32)(unsafe.Add(a, uint32(X+8)))
	if eZ == 0 {
		goto ay
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(X+12)))
	if e0 == 0 {
		goto az
	}
	bs = W + 4
	if bs != 2 {
		W = bs
		X = X + 16
		goto aF
	}
	goto l
aA:
	e4 = m.Env.PyObject_GetAttr(m, c, bt)
	a = m.M
	p = e4
	goto aB
aC:
	e5 = m.G31
	if p == e5 {
		goto E
	}
	e6 = m.G30
	if p == e6 {
		goto E
	}
	e7 = m.G5
	if p != e7 {
		goto aL
	}
E:
	e8 = m.G31
	bx = base.B2i32(p == e8)
aM:
	by = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < by {
		goto F
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bz
	if bz != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
F:
	if bx == 0 {
		goto aN
	}
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aX
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fa
	bA = 1191
	fb = m.G6
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	aj = Fn3797(m, fc, b+68, -2147483647)
	a = m.M
	if aj == aX {
		e = b
		f = aX
		g = d
		h = bA
		goto a
	}
	aC = 0
	Fn3842(m, aj, aC, aC, aC)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bB {
		e = b
		f = aC
		g = d
		h = bA
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bC
	bD = 0
	bE = 1191
	if bC != 0 {
		e = b
		f = bD
		g = d
		h = bE
		goto a
	}
	bf = aj
	bg = bD
	bh = bE
G:
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	e = b
	f = bg
	g = d
	h = bh
	goto a
c:
	ex = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ex {
		e = b
		f = C
		g = d
		h = D
		goto a
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ey
	if ey != 0 {
		e = b
		f = C
		g = d
		h = D
		goto a
	}
	bf = B
	bg = C
	bh = D
	goto G
d:
	if T == 0 {
		e = b
		f = U
		g = d
		h = V
		goto a
	}
	B = T
	C = U
	D = V
	goto c
v:
	ev = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ev {
		T = au
		U = av
		V = aw
		goto d
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ew
	if ew != 0 {
		T = au
		U = av
		V = aw
		goto d
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	T = au
	U = av
	V = aw
	goto d
n:
	if ap == 0 {
		T = aq
		U = ar
		V = as
		goto d
	}
	at = ap
	au = aq
	av = ar
	aw = as
	goto v
f:
	et = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < et {
		ap = O
		aq = P
		ar = Q
		as = R
		goto n
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eu
	if eu != 0 {
		ap = O
		aq = P
		ar = Q
		as = R
		goto n
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	ap = O
	aq = P
	ar = Q
	as = R
	goto n
g:
	er = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < er {
		goto H
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = es
	if es != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
H:
	if ai == 0 {
		ap = ae
		aq = af
		ar = ag
		as = ah
		goto n
	}
	O = ae
	P = af
	Q = ag
	R = ah
	S = ai
	goto f
I:
	eq = 0
	N = em
	ae = eq
	af = eq
	ag = en
	ah = eo
	ai = ep
	goto g
w:
	em = bc
	en = bd
	eo = be
	ep = 0
	goto I
aL:
	bv = 0
	bw = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if bv <= bw {
		bx = bw
		goto aM
	}
	bc = p
	bd = bv
	be = 1190
	goto w
aN:
	fd = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[390])))
	fe = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(fe)+72))
	if bG == 0 {
		goto aO
	}
	ff = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, c, bF)
	a = m.M
	Y = ff
aP:
	if Y != 0 {
		goto aQ
	}
	e = b
	f = 0
	g = d
	h = 1192
	goto a
aO:
	fg = m.Env.PyObject_GetAttr(m, c, bF)
	a = m.M
	Y = fg
	goto aP
aQ:
	bH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bH {
		goto J
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bI
	if bI != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
J:
	fh = m.G5
	if Y == fh {
		goto aR
	}
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aY
	fi = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fj
	bJ = 1193
	fk = m.G6
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	ak = Fn3797(m, fl, b+68, -2147483647)
	a = m.M
	if ak == aY {
		e = b
		f = aY
		g = d
		h = bJ
		goto a
	}
	aD = 0
	Fn3842(m, ak, aD, aD, aD)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bK {
		e = b
		f = aD
		g = d
		h = bJ
		goto a
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = bL
	aZ = 0
	bM = 1193
	if bL == aZ {
		bf = ak
		bg = aZ
		bh = bM
		goto G
	}
	e = b
	f = aZ
	g = d
	h = bM
	goto a
aR:
	fm = m.G31
	if u == fm {
		goto K
	}
	fn = m.G30
	if u == fn {
		goto K
	}
	fo = m.G5
	if u != fo {
		goto aS
	}
K:
	fp = m.G31
	bP = base.B2i32(u == fp)
aT:
	if bP != 0 {
		goto aU
	}
	bQ = m.G5
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < bR {
		o = b
		t = bQ
		goto b
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = bR + 1
	o = b
	t = bS
	goto b
aS:
	bN = 0
	bO = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if bN <= bO {
		bP = bO
		goto aT
	}
	e = b
	f = bN
	g = d
	h = 1194
	goto a
aU:
	fq = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[392])))
	fr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(fr)+72))
	if bU == 0 {
		goto aV
	}
	fs = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, c, bT)
	a = m.M
	q = fs
aW:
	if q != 0 {
		goto aX
	}
	e = b
	f = 0
	g = d
	h = 1197
	goto a
aV:
	ft = m.Env.PyObject_GetAttr(m, c, bT)
	a = m.M
	q = ft
	goto aW
aX:
	fu = m.G31
	if q == fu {
		goto L
	}
	fv = m.G30
	if q == fv {
		goto L
	}
	fw = m.G5
	if q != fw {
		goto aY
	}
L:
	fx = m.G31
	bX = base.B2i32(q == fx)
aZ:
	bY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bY {
		goto M
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bZ
	if bZ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
M:
	if bX == 0 {
		goto a0
	}
	fy = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[392])))
	fz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(fz)+72))
	if b1 == 0 {
		goto a1
	}
	fA = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, c, b0)
	a = m.M
	x = fA
a2:
	if x != 0 {
		goto a3
	}
	e = b
	f = 0
	g = d
	h = 1198
	goto a
aY:
	bV = 0
	bW = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if bV <= bW {
		bX = bW
		goto aZ
	}
	bc = q
	bd = bV
	be = 1197
	goto w
N:
	bc = x
	bd = 0
	be = 1198
	goto w
x:
	e = b
	f = 0
	g = d
	h = 1199
	goto a
y:
	eb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eb {
		goto O
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ec
	if ec != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
O:
	hd = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[392])))
	he = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(he)+76))
	if ee == 0 {
		goto a4
	}
	hf = m.T0[ee].(func(*base.Module, int32, int32, int32) int32)(m, c, ed, F)
	a = m.M
	ef = hf
a5:
	eg = 0
	if eg <= ef {
		goto a6
	}
	B = F
	C = eg
	D = 1200
	goto c
h:
	if ad != 0 {
		F = ad
		goto y
	}
	ea = 0
	at = l
	au = ea
	av = ea
	aw = 1200
	goto v
P:
	i = 0
	v = cO
o:
	if a6 != 0 {
		goto a7
	}
	gg = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gh = m.G20
	cP = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gg != gh {
		goto a8
	}
	if cP <= v {
		goto p
	}
	gi = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(gi+v<<2)))
	cQ = *(*int32)(unsafe.Add(a, uint32(a7)))
	if cQ < 1073741824 {
		a9 = a7
		cS = cQ
		goto Q
	}
	ba = a7
R:
	j = ba
	ao = v + 1
a9:
	if i == 0 {
		goto z
	}
	dG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dG {
		goto z
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dH
	if dH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	gR = m.G31
	if j == gR {
		goto S
	}
	gS = m.G30
	if j == gS {
		goto S
	}
	gT = m.G5
	if j != gT {
		goto ba
	}
S:
	gU = m.G31
	dJ = base.B2i32(j == gU)
bb:
	if dJ == 0 {
		i = j
		v = ao
		goto o
	}
	gV = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[393])))
	gW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(gW)+72))
	if dL == 0 {
		goto bc
	}
	gX = m.T0[dL].(func(*base.Module, int32, int32) int32)(m, c, dK)
	a = m.M
	n = gX
bd:
	if n != 0 {
		goto be
	}
	B = k
	C = j
	D = 1207
	goto c
bf:
	cM = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if cG != 0 {
		goto bg
	}
	cN = cM
bh:
	gf = m.Env.PyLong_FromLong(m, cN+1)
	a = m.M
	ad = gf
	goto h
a0:
	cI = *(*int32)(unsafe.Add(a, uint32(u)+4))
	gc = m.G20
	if cI == gc {
		goto bi
	}
	gd = m.G21
	if cI != gd {
		goto bj
	}
bi:
	cJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cJ {
		cK = 0
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cJ + 1
	cK = 0
bk:
	k = u
	cO = 0
	a6 = cK
	goto P
a1:
	fB = m.Env.PyObject_GetAttr(m, c, b0)
	a = m.M
	x = fB
	goto a2
a3:
	b2 = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[394])))
	a0 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[395])))
	fD = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, fC, a0, fD)
	a = m.M
	if al == 0 {
		goto bl
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < b3 {
		y = al
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = b3 + 1
	y = al
T:
	fH = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[396])))
	fI = *(*int32)(unsafe.Add(a, uint32(y)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(fI)+72))
	if b7 == 0 {
		goto bm
	}
	fJ = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, y, b6)
	a = m.M
	J = fJ
bn:
	b8 = 1198
	if J != 0 {
		goto bo
	}
	em = x
	en = 0
	eo = b8
	ep = y
	goto I
bl:
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 == 0 {
		goto bp
	}
	fE = m.G11
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_GivenExceptionMatches(m, b4, fF)
	a = m.M
	if fG == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	b5 = Fn3813(m, a0)
	a = m.M
	if b5 == 0 {
		goto N
	}
	y = b5
	goto T
bm:
	fK = m.Env.PyObject_GetAttr(m, y, b6)
	a = m.M
	J = fK
	goto bn
bo:
	b9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b9 {
		goto U
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ca
	if ca != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
U:
	cb = 0
	cc = Fn4069(m, x, J)
	a = m.M
	if !(cb <= cc) {
		cd = 0
		N = x
		ae = J
		af = cd
		ag = cb
		ah = b8
		ai = cd
		goto g
	}
	ce = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ce {
		goto V
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cf
	if cf != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
V:
	cg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cg {
		goto W
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ch
	if ch != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
W:
	if cc == 0 {
		goto q
	}
	ci = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[394])))
	a1 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[397])))
	fM = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, fL, a1, fM)
	a = m.M
	if am == 0 {
		goto bq
	}
	cj = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cj {
		z = am
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cj + 1
	z = am
X:
	fQ = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[398])))
	fR = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(fR)+72))
	if cn == 0 {
		goto br
	}
	fS = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, z, cm)
	a = m.M
	A = fS
bs:
	if A != 0 {
		goto bt
	}
	a2 = 0
	O = a2
	P = a2
	Q = a2
	R = 1199
	S = z
	goto f
q:
	fY = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[392])))
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(fZ)+72))
	if cD == 0 {
		goto bu
	}
	f0 = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, c, cC)
	a = m.M
	l = f0
bv:
	if l != 0 {
		goto bw
	}
	e = b
	f = 0
	g = d
	h = 1200
	goto a
bq:
	ck = m.Env.PyErr_Occurred(m)
	a = m.M
	if ck == 0 {
		goto bx
	}
	fN = m.G11
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = m.Env.PyErr_GivenExceptionMatches(m, ck, fO)
	a = m.M
	if fP == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bx:
	cl = Fn3813(m, a1)
	a = m.M
	if cl == 0 {
		goto x
	}
	z = cl
	goto X
br:
	fT = m.Env.PyObject_GetAttr(m, z, cm)
	a = m.M
	A = fT
	goto bs
bt:
	co = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < co {
		goto Y
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cp
	if cp != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Y:
	fU = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fV = m.G43
	if fU == fV {
		goto by
	}
	Z = 0
	an = A
	cu = b + 68
	cv = -2147483647
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	fW = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fX
	aE = Fn3797(m, an, cu, cv)
	a = m.M
	if Z == 0 {
		goto A
	}
	cw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cw {
		goto A
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cx
	if cx != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
A:
	cy = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cy {
		goto Z
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cz
	if cz != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
Z:
	if aE == 0 {
		goto x
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cA {
		goto q
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cB
	if cB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	goto q
by:
	a3 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < cq {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = cq + 1
bA:
	cr = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cr {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cr + 1
bB:
	cs = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cs {
		goto aa
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ct
	if ct != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aa:
	Z = a4
	an = a3
	cu = b + 64
	cv = 2
	goto bz
bu:
	f1 = m.Env.PyObject_GetAttr(m, c, cC)
	a = m.M
	l = f1
	goto bv
bw:
	cE = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f2 = m.G36
	f3 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[400])))
	if cE != f2 {
		goto bC
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if a5&1 == 0 {
		goto bD
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cF {
		F = aa
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cF + 1
	F = aa
	goto y
bC:
	f9 = m.G35
	if cE != f9 {
		goto bE
	}
	hn = *(*float64)(unsafe.Add(a, uint32(l)+8))
	ga = m.Env.PyFloat_FromDouble(m, base.F64_add(hn, float64(1)))
	a = m.M
	ad = ga
	goto h
bD:
	cG = a5 & 2
	cH = int32(uint32(a5) >> 3)
	if cH == 1 {
		goto bf
	}
	if cH != 2 {
		goto bF
	}
	hl = int64(*(*uint32)(unsafe.Add(a, uint32(l)+16)))
	hm = int64(*(*uint32)(unsafe.Add(a, uint32(l)+12)))
	eL = hl<<30 | hm
	if cG != 0 {
		goto bG
	}
	eM = eL
bH:
	f4 = m.Env.PyLong_FromLongLong(m, eM+1)
	a = m.M
	ad = f4
	goto h
bF:
	f5 = m.G36
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+48))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = m.T0[f7].(func(*base.Module, int32, int32) int32)(m, l, aa)
	a = m.M
	ad = f8
	goto h
bG:
	eM = 0 - eL
	goto bH
bE:
	gb = m.Env.PyNumber_InPlaceAdd(m, l, aa)
	a = m.M
	ad = gb
	goto h
bj:
	aF = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if aF == 0 {
		e = b
		f = 0
		g = d
		h = 1203
		goto a
	}
	ge = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(ge)+112))
	if cL != 0 {
		k = aF
		cO = -1
		a6 = cL
		goto P
	}
	B = aF
	C = 0
	D = 1203
	goto c
bg:
	cN = 0 - cM
	goto bh
ab:
	N = w
	ae = n
	af = k
	ag = j
	ah = 1207
	ai = d9
	goto g
bI:
	N = E
	ae = 0
	af = k
	ag = j
	ah = dX
	ai = 0
	goto g
p:
	cV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cV {
		goto ac
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cW
	if cW != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ac:
	gm = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[393])))
	gn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(gn)+72))
	if cY == 0 {
		goto bJ
	}
	gp = m.T0[cY].(func(*base.Module, int32, int32) int32)(m, c, cX)
	a = m.M
	r = gp
bK:
	if r != 0 {
		goto bL
	}
	e = b
	f = i
	g = d
	h = 1209
	goto a
a7:
	cT = m.T0[a6].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if cT != 0 {
		j = cT
		ao = v
		goto a9
	}
	cU = m.Env.PyErr_Occurred(m)
	a = m.M
	if cU == 0 {
		goto p
	}
	gj = m.G22
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = Fn3843(m, cU, gk)
	a = m.M
	if gl != 0 {
		goto bM
	}
	B = k
	C = i
	D = 1203
	goto c
Q:
	*(*int32)(unsafe.Add(a, uint32(a9))) = cS + 1
	ba = a9
	goto R
a8:
	if cP <= v {
		goto p
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(k+16+v<<2)))
	cR = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cR {
		ba = a8
		goto R
	}
	a9 = a8
	cS = cR
	goto Q
bM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
bJ:
	gq = m.Env.PyObject_GetAttr(m, c, cX)
	a = m.M
	r = gq
	goto bK
bL:
	gr = m.G31
	if r == gr {
		goto ad
	}
	gs = m.G30
	if r == gs {
		goto ad
	}
	gt = m.G5
	if r != gt {
		goto bN
	}
ad:
	gu = m.G31
	c0 = base.B2i32(r == gu)
bO:
	c1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c1 {
		goto ae
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c2
	if c2 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ae:
	if c0 != 0 {
		goto bP
	}
	c3 = m.G5
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < c4 {
		G = b
		H = i
		I = c3
		goto m
	}
	c5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c5))) = c4 + 1
	G = b
	H = i
	I = c5
	goto m
bN:
	cZ = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if 0 <= cZ {
		c0 = cZ
		goto bO
	}
	T = r
	U = i
	V = 1209
	goto d
bP:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c6 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c6 + 1
bQ:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c7
	gv = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aG = m.Env.PyObject_VectorcallMethod(m, gw, b+64, int32(-2147483647), c7)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c8 {
		goto af
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c9
	if c9 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	if aG == 0 {
		e = b
		f = i
		g = d
		h = 1211
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < da {
		goto ag
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = db
	if db != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ag:
	gx = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[393])))
	gy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(gy)+72))
	if dd == 0 {
		goto bR
	}
	gz = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, c, dc)
	a = m.M
	s = gz
bS:
	if s != 0 {
		goto bT
	}
	e = b
	f = i
	g = d
	h = 1213
	goto a
bR:
	gA = m.Env.PyObject_GetAttr(m, c, dc)
	a = m.M
	s = gA
	goto bS
bT:
	gB = m.G31
	if s == gB {
		goto ah
	}
	gC = m.G30
	if s == gC {
		goto ah
	}
	gD = m.G5
	if s != gD {
		goto bU
	}
ah:
	gE = m.G31
	df = base.B2i32(s == gE)
bV:
	dg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dg {
		goto ai
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dh
	if dh != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ai:
	if df == 0 {
		goto r
	}
	di = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < di {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = di + 1
bW:
	gF = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[402])))
	gG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(gG)+72))
	if dk == 0 {
		goto bX
	}
	gH = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, c, dj)
	a = m.M
	K = gH
bY:
	dl = 0
	dm = 1214
	if K != 0 {
		goto bZ
	}
	O = 0
	P = dl
	Q = i
	R = dm
	S = c
	goto f
bU:
	de = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if 0 <= de {
		df = de
		goto bV
	}
	T = s
	U = i
	V = 1213
	goto d
r:
	dD = m.G5
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < dE {
		G = b
		H = i
		I = dD
		goto m
	}
	dF = m.G5
	*(*int32)(unsafe.Add(a, uint32(dF))) = dE + 1
	G = b
	H = i
	I = dF
	goto m
bX:
	gI = m.Env.PyObject_GetAttr(m, c, dj)
	a = m.M
	K = gI
	goto bY
bZ:
	gJ = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[401])))
	gK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	do = *(*int32)(unsafe.Add(a, uint32(gK)+72))
	if do == 0 {
		goto b0
	}
	gL = m.T0[do].(func(*base.Module, int32, int32) int32)(m, c, dn)
	a = m.M
	ab = gL
b1:
	if ab != 0 {
		goto b2
	}
	O = K
	P = dl
	Q = i
	R = dm
	S = c
	goto f
b0:
	gM = m.Env.PyObject_GetAttr(m, c, dn)
	a = m.M
	ab = gM
	goto b1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aH = m.Env.PyObject_VectorcallMethod(m, gO, b+64, int32(-2147483645), int32(0))
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dp {
		goto aj
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dq
	if dq != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aj:
	dr = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dr {
		goto ak
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ds
	if ds != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ak:
	dt = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dt {
		goto al
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = du
	if du != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
al:
	if aH == 0 {
		e = b
		f = i
		g = d
		h = 1214
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dv {
		goto am
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dw
	if dw != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
am:
	dx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dx {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dx + 1
b3:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dy
	gP = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aI = m.Env.PyObject_VectorcallMethod(m, gQ, b+64, int32(-2147483647), dy)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dz {
		goto an
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dA
	if dA != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
an:
	if aI == 0 {
		e = b
		f = i
		g = d
		h = 1215
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dB {
		goto r
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dC
	if dC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	goto r
ba:
	dI = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= dI {
		dJ = dI
		goto bb
	}
	B = k
	C = j
	D = 1205
	goto c
bc:
	gY = m.Env.PyObject_GetAttr(m, c, dK)
	a = m.M
	n = gY
	goto bd
be:
	w = m.Env.PyMemoryView_FromObject(m, j)
	a = m.M
	if w == 0 {
		at = n
		au = k
		av = j
		aw = 1207
		goto v
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g0 = m.G20
	if gZ != g0 {
		goto b4
	}
	dM = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if dM <= aJ {
		goto ao
	}
	if aJ <= dM>>1 {
		goto ao
	}
	dN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dN {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = dN + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aJ + 1
	g1 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(g1+aJ<<2))) = w
s:
	dR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dR {
		goto ap
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dS
	if dS != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ap:
	dT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dT {
		goto aq
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dU
	if dU != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aq:
	g5 = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[404])))
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(g6)+72))
	if dW == 0 {
		goto b6
	}
	g7 = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, c, dV)
	a = m.M
	E = g7
b7:
	if E != 0 {
		goto b8
	}
	B = k
	C = j
	D = 1208
	goto c
b4:
	g3 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	bb = 0
	aK = m.Env.PyObject_VectorcallMethod(m, g4, b+64, int32(-2147483646), bb)
	a = m.M
	if aK == bb {
		d9 = bb
		goto ab
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dP {
		goto s
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dQ
	if dQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	goto s
ao:
	dO = 0
	g2 = m.Env.PyList_Append(m, n, w)
	a = m.M
	if dO <= g2 {
		goto s
	}
	d9 = dO
	goto ab
b6:
	g8 = m.Env.PyObject_GetAttr(m, c, dV)
	a = m.M
	E = g8
	goto b7
b8:
	dX = 1208
	dY = m.Env.PyObject_Size(m, j)
	a = m.M
	if dY == -1 {
		goto ar
	}
	ac = m.Env.PyLong_FromSsize_t(m, dY)
	a = m.M
	if ac == 0 {
		goto ar
	}
	L = Fn4071(m, E, ac)
	a = m.M
	if L != 0 {
		goto b9
	}
	N = E
	ae = ac
	af = k
	ag = j
	ah = dX
	ai = 0
	goto g
ar:
	goto bI
b9:
	dZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dZ {
		goto as
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d0
	if d0 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
as:
	d1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < d1 {
		goto at
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = d2
	if d2 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
at:
	g9 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[404])))
	ha = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(ha)+76))
	if d4 == 0 {
		goto ca
	}
	hb = m.T0[d4].(func(*base.Module, int32, int32, int32) int32)(m, c, d3, L)
	a = m.M
	d5 = hb
cb:
	d6 = 0
	if d6 <= d5 {
		goto cc
	}
	O = d6
	P = k
	Q = j
	R = 1208
	S = L
	goto f
ca:
	hc = m.Env.PyObject_SetAttr(m, c, d3, L)
	a = m.M
	d5 = hc
	goto cb
cc:
	d7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d7 {
		i = j
		v = ao
		goto o
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d8
	if d8 != 0 {
		i = j
		v = ao
		goto o
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	i = j
	v = ao
	goto o
a4:
	hg = m.Env.PyObject_SetAttr(m, c, ed, F)
	a = m.M
	ef = hg
	goto a5
a6:
	eh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eh {
		goto au
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ei
	if ei != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
au:
	ej = m.G5
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < ek {
		o = b
		t = ej
		goto b
	}
	el = m.G5
	*(*int32)(unsafe.Add(a, uint32(el))) = ek + 1
	o = b
	t = el
	goto b
}
func Fn4271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var iH, b, cR, iI, a1, cS, bL, cT, bM, cU, iJ, iK, bN, cV, bO, cW int32
	var a2, iL, iM, iN, iO, iP, cX, bP, bQ, cY, iQ, cZ, c0, bR, ad, ae int32
	var iR, iS, iT, iU, c1, c, l, at, c2, iV, c3, iW, c4, iX, iY, L int32
	var c5, c6, iZ, i0, c7, i1, c8, i2, i3, n, c9, da, bS, i4, i5, au int32
	var db, bT, dc, dd, de, df, dg, dh, di, i6, dj, i7, dk, i8, i9, ja int32
	var jb, dl, dm, jc, dn, jd, do, je, jf, d, av, jg, bU, N, jh, dp int32
	var bV, dq, bW, dr, ji, O, h, i, jj, ds, dt, jk, bX, jl, aw, du int32
	var dv, jm, jn, jo, dw, q, jp, dx, jq, dy, jr, js, P, dz, dA, jt int32
	var ju, ax, dB, dC, dD, dE, dF, dG, dH, dI, jv, jw, ay, dJ, dK, dL int32
	var dM, dN, dO, dP, dQ, jx, dR, jy, dS, jz, dT, dU, bY, bZ, dV, dW int32
	var C, af, a3, dX, dY, dZ, d0, jA, Q, D, jB, d1, jC, jD, jE, jF int32
	var jG, b0, d2, b1, d3, jH, d4, b2, d5, jI, jJ, b3, d6, g, d7, jK int32
	var d8, jL, d9, ea, eb, ec, jM, b4, jN, az, ed, ee, jO, jP, jQ, ef int32
	var z, jR, eg, jS, eh, jT, jU, ag, ei, ej, ek, el, jV, jW, a4, em int32
	var en, eo, ep, eq, er, es, et, jX, b5, jY, aA, eu, ev, jZ, j0, j1 int32
	var ew, A, j2, ex, j3, ey, j4, j5, R, ez, eA, eB, eC, eD, eE, eF int32
	var eG, b6, eH, eI, b7, eJ, eK, eL, eM, j6, ah, eN, j7, j8, eO, a5 int32
	var eP, eQ, eR, eS, eT, j9, ka, eU, a6, eV, eW, eX, eY, kb, eZ, kc int32
	var b8, e0, e1, b9, e2, e3, e4, ca, e5, e6, e7, e8, a7, e9, fa, fb int32
	var fc, cb, kd, fd, ke, fe, kf, kg, kh, o, ki, cc, ff, fg, kj, kk int32
	var x, fh, cd, fi, fj, fk, ce, kl, km, kn, ko, kp, fl, fm, kq, fn int32
	var fo, fp, cf, kr, fq, ks, fr, kt, ku, p, kv, a8, fs, ft, kw, kx int32
	var ai, fu, cg, fv, fw, fx, a9, ky, kz, fy, kA, fz, kB, kC, S, kD int32
	var ch, j, kE, fA, fB, fC, fD, ci, fE, kF, cj, kG, aB, fF, fG, kH int32
	var kI, kJ, ba, kK, ck, kL, T, kM, fH, kN, fI, kO, kP, y, kQ, cl int32
	var cm, fJ, fK, fL, kR, kS, bb, kT, kU, kV, kW, kX, kY, aj, kZ, k0 int32
	var k1, bc, cn, fM, fN, fO, fP, aC, fQ, fR, fS, k2, k3, k4, bd, fT int32
	var fU, co, fV, fW, fX, fY, be, k5, fZ, f0, e, k6, f1, k7, f2, k8 int32
	var k9, f, la, f3, f4, f5, cp, lb, lc, ak, f6, f7, ld, f8, bf, le int32
	var lf, al, f9, ga, lg, lh, U, gb, li, lj, aD, gc, gd, ge, gf, gg int32
	var gh, gi, gj, gk, gl, cq, gm, gn, lk, gp, gq, ll, gr, lm, gs, ln int32
	var lo, V, lp, bg, bh, lq, lr, E, ls, lt, gt, lu, gu, lv, lw, W int32
	var lx, gv, gw, cr, gx, ly, gy, gz, gA, gB, lz, lA, lB, cs, ct, F int32
	var lC, gC, lD, gD, lE, lF, G, lG, gE, gF, lH, gG, lI, gH, lJ, lK int32
	var gI, gJ, lL, gK, gL, gM, lM, gN, lN, gO, lO, lP, k, lQ, cu, gP int32
	var gQ, cv, lR, lS, aE, gR, gS, gT, lT, lU, lV, aF, gU, gV, gW, gX int32
	var gY, gZ, cw, lW, g0, g1, g2, cx, lX, lY, aG, g3, g4, lZ, g5, g6 int32
	var g7, g8, cy, l4, l5, aH, g9, ha, l6, hb, hc, hd, he, hf, hg, hh int32
	var cz, cA, cB, cC, cD, bi, bj, bk, cE, X, Y, Z, aa, hi, hj, hk int32
	var am, an, ao, cF, r, s, t, u, v, w, ab, hl, hm, hn, cG, cH int32
	var cI, ho, cJ, bl, bm, bn, bo, bp, aI, aJ, aK, aL, hp, hq, aM, bq int32
	var hr, hs, ht, hu, hv, hw, hx, hy, hz, B, cK, l7, hA, hB, cL, hC int32
	var aN, hD, cM, hE, aO, aP, hF, hG, hH, hI, br, hJ, hK, hL, hM, hN int32
	var hO, ap, bs, bt, l8, l9, bu, hP, hQ, hR, hS, hT, hU, cN, ma, aQ int32
	var aR, aS, hV, bv, hW, hX, hY, hZ, h0, h1, h2, bw, cO, h3, h4, h5 int32
	var h6, h7, h8, h9, bx, aq, by, ar, bz, bA, bB, cP, as, bC, bD, ia int32
	var ib, ic, id, bE, ie, ig, bF, ih, ii, ij, ik, il, im, in, cQ, aT int32
	var aU, aV, aW, aX, aY, io, ip, ac, H, I, J, K, iq, ir, is, it int32
	var iu, iv, iw, ix, bG, iy, iz, bH, iA, iB, aZ, bI, mb, mc, md, bJ int32
	var iC, iD, bK, iE, iF, iG, a0 int32
	var me int64
	var mf, mg float64
	_, _, _ = iN, l9, md
	iH = m.G0
	b = iH - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	cR = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iI
	me = *(*int64)(unsafe.Add(a, uint32(cR)+uint32(_consts[407])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = me
	if l3 == 0 {
		goto af
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a1 < 0 {
		goto e
	}
	if a1 == 0 {
		goto af
	}
	cS = l1 + l2<<2
	switch l2 {
	case 0:
		goto bs
	case 1:
		goto ag
	case 2:
		goto bt
	default:
	}
bu:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	a2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a2 + 58956
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a2 + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a2 + 24710
	iL = m.G10
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = m.Env.PyErr_Format(m, iM, a2+98279, b)
	a = m.M
f:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bK == 0 {
		goto o
	}
	iE = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < iE {
		goto o
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = iF
	if iF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
o:
	iG = m.G1
	Fn4117(m, iG+58927, 571, iG+1880)
	a = m.M
	a0 = 0
g:
	m.G0 = b + 112
	return a0
e:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bJ == 0 {
		goto f
	}
	iC = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < iC {
		goto f
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = iD
	if iD != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bI + 58956
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bI + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bI + 24710
	mb = m.G10
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	md = m.Env.PyErr_Format(m, mc, bI+98279, b+32)
	a = m.M
	goto e
bv:
	aZ = ad + 2
	goto d
bw:
	aZ = ad + 3
	goto d
h:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = at
	c2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c2 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = c2 + 1
bx:
	iV = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[408])))
	iW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(iW)+72))
	if c4 == 0 {
		goto by
	}
	iX = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, c, c3)
	a = m.M
	L = iX
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	if L != 0 {
		goto bA
	}
	cO = 572
ah:
	h3 = 0
	h4 = cO
bB:
	h5 = 0
	h6 = h5
	h7 = h3
	h8 = h4
	h9 = h5
bC:
	bx = 0
	aq = h6
	by = l
	ar = h7
	bz = bx
	bA = bx
	bB = bx
	cP = h8
	as = h9
	bC = bx
ai:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bD == 0 {
		goto p
	}
	ia = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ia {
		goto p
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = ib
	if ib != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
p:
	if ar == 0 {
		goto q
	}
	ic = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ic {
		goto q
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = id
	if id != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
q:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bE == 0 {
		goto r
	}
	ie = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ie {
		goto r
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = ig
	if ig != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
r:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bF == 0 {
		goto s
	}
	ih = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ih {
		goto s
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = ii
	if ii != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
s:
	if as == 0 {
		goto t
	}
	ij = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ij {
		goto t
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ik
	if ik != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
t:
	if aq == 0 {
		goto u
	}
	il = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < il {
		goto u
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = im
	if im != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
u:
	in = m.G1
	Fn4117(m, in+58927, cP, in+1880)
	a = m.M
	cQ = 0
	if bz == cQ {
		ac = by
		H = cQ
		I = bA
		J = bB
		K = bC
		goto i
	}
	aT = by
	aU = cQ
	aV = bz
	aW = bA
	aX = bB
	aY = bC
aj:
	io = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < io {
		ac = aT
		H = aU
		I = aW
		J = aX
		K = aY
		goto i
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ip
	if ip != 0 {
		ac = aT
		H = aU
		I = aW
		J = aX
		K = aY
		goto i
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	ac = aT
	H = aU
	I = aW
	J = aX
	K = aY
i:
	if I == 0 {
		goto v
	}
	iq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < iq {
		goto v
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ir
	if ir != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
v:
	if J == 0 {
		goto w
	}
	is = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < is {
		goto w
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = it
	if it != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
w:
	if K == 0 {
		goto x
	}
	iu = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < iu {
		goto x
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = iv
	if iv != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
x:
	iw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iw {
		goto ak
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ix
	if ix != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ak:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bG == 0 {
		goto y
	}
	iy = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < iy {
		goto y
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = iz
	if iz != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
y:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bH == 0 {
		a0 = H
		goto g
	}
	iA = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < iA {
		a0 = H
		goto g
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = iB
	if iB != 0 {
		a0 = H
		goto g
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	a0 = H
	goto g
al:
	cX = (2 - l2) & 3
	if cX == 0 {
		bR = l2
		goto bD
	}
	bP = l2
	bQ = b + 56 + l2<<2
	cY = cX
bE:
	iQ = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if iQ == 0 {
		aZ = bP
		goto d
	}
	cZ = bP + 1
	c0 = cY + -1
	if c0 != 0 {
		bP = cZ
		bQ = bQ + 4
		cY = c0
		goto bE
	}
	bR = cZ
bD:
	if uint32(l2+1) < 3 {
		goto h
	}
	ad = bR
	ae = b + 56 + bR<<2
bF:
	iR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if iR == 0 {
		aZ = ad
		goto d
	}
	iS = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	if iS != 0 {
		goto bG
	}
	aZ = ad + 1
	goto d
bs:
	iO = m.G1
	iP = Fn4188(m, l3, cS, b+64, b+56, l2, a1, iO+58956)
	a = m.M
	if iP < 0 {
		goto e
	}
	goto al
af:
	if l2 != 2 {
		goto bu
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l1)))
	cV = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cV {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cV + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < cW {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = cW + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bO
	goto h
ag:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)))
	cU = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < cU {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = cU + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bM
	iJ = m.G1
	iK = Fn4188(m, l3, cS, b+64, b+56, l2, a1, iJ+58956)
	a = m.M
	if iK < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto al
bt:
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < cT {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = cT + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bL
	goto ag
bG:
	iT = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	if iT == 0 {
		goto bv
	}
	iU = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	if iU == 0 {
		goto bw
	}
	c1 = ad + 4
	if c1 != 2 {
		ad = c1
		ae = ae + 16
		goto bF
	}
	goto h
by:
	iY = m.Env.PyObject_GetAttr(m, c, c3)
	a = m.M
	L = iY
	goto bz
bA:
	c5 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c5 {
		goto am
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = c6
	if c6 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	iZ = m.G5
	if L == iZ {
		goto an
	}
	i0 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[408])))
	i1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(i1)+72))
	if c8 == 0 {
		goto bL
	}
	i2 = m.T0[c8].(func(*base.Module, int32, int32) int32)(m, c, c7)
	a = m.M
	n = i2
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	c9 = 573
	if n == 0 {
		cO = c9
		goto ah
	}
	da = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < da {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = da + 1
bN:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bS
	i4 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	au = m.Env.PyObject_VectorcallMethod(m, i5, b+64, int32(-2147483647), bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = au
	db = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < db {
		goto z
	}
	bT = db + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bT
	if bT != 0 {
		dd = bT
		goto bO
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dc {
		goto z
	}
	dd = dc
bO:
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = de
	if de != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if au != 0 {
		goto bP
	}
	df = 0
	h6 = bS
	h7 = df
	h8 = c9
	h9 = df
	goto bC
an:
	jc = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[410])))
	jd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	do = *(*int32)(unsafe.Add(a, uint32(jd)+72))
	if do == 0 {
		goto bQ
	}
	je = m.T0[do].(func(*base.Module, int32, int32) int32)(m, c, dn)
	a = m.M
	d = je
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	if d != 0 {
		goto bS
	}
	cO = 576
	goto ah
bL:
	i3 = m.Env.PyObject_GetAttr(m, c, c7)
	a = m.M
	n = i3
	goto bM
bP:
	dg = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dg {
		goto ao
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dh
	if dh != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ao:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = di
	i6 = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[408])))
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(i7)+76))
	if dk == di {
		goto bT
	}
	i8 = m.G5
	i9 = m.T0[dk].(func(*base.Module, int32, int32, int32) int32)(m, c, dj, i8)
	a = m.M
	dl = i9
bU:
	dm = 0
	if dm <= dl {
		goto an
	}
	h3 = dm
	h4 = 574
	goto bB
bT:
	ja = m.G5
	jb = m.Env.PyObject_SetAttr(m, c, dj, ja)
	a = m.M
	dl = jb
	goto bU
bQ:
	jf = m.Env.PyObject_GetAttr(m, c, dn)
	a = m.M
	d = jf
	goto bR
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	av = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jg = *(*int32)(unsafe.Add(a, uint32(av)+92))
	bU = jg
bV:
	N = *(*int32)(unsafe.Add(a, uint32(bU)))
	if N == 0 {
		goto bW
	}
	jh = m.G5
	if N != jh {
		goto bX
	}
bW:
	dp = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	if dp != 0 {
		bU = dp
		goto bV
	}
	bV = 0
	O = bV
	h = bV
	i = bV
bY:
	jj = m.G5
	if l != jj {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	ds = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ds {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ds + 1
b0:
	dt = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[411])))
	bX = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[412])))
	jl = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, jk, bX, jl)
	a = m.M
	if aw == 0 {
		goto b1
	}
	du = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < du {
		q = aw
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = du + 1
	q = aw
ap:
	jp = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[413])))
	jq = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(jq)+72))
	if dy == 0 {
		goto b2
	}
	jr = m.T0[dy].(func(*base.Module, int32, int32) int32)(m, q, dx)
	a = m.M
	P = jr
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	if P == 0 {
		goto b4
	}
	dz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dz {
		goto aq
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dA
	if dA != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	jt = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ax = m.Env.PyObject_VectorcallMethod(m, ju, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax
	dB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dB {
		goto ar
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dC
	if dC != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dD {
		goto as
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dE
	if dE != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if ax != 0 {
		goto b5
	}
	bY = 579
at:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	C = bY
A:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = af
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a3 == af {
		goto B
	}
	dX = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dX {
		goto B
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = dY
	if dY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
B:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(av)+88))
	jA = m.G11
	if d0 == dZ {
		aQ = l
		aR = af
		aS = C
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	D = *(*int32)(unsafe.Add(a, uint32(jA)))
	if Q == D {
		goto C
	}
	jB = *(*int32)(unsafe.Add(a, uint32(D)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(jB)+84))
	if d1&67108864 == 0 {
		goto b6
	}
	jC = Fn4131(m, Q, D)
	a = m.M
	b3 = jC
au:
	if b3 == 0 {
		aQ = l
		aR = af
		aS = C
		goto j
	}
C:
	d6 = m.G1
	Fn4117(m, d6+58927, C, d6+1880)
	a = m.M
	Fn4118(m, av, b+108, b+100, b+104)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+100))
	d7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d7 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = d7 + 1
b7:
	jK = m.G5
	d8 = *(*int32)(unsafe.Add(a, uint32(jK)))
	if 1073741823 < d8 {
		goto b8
	}
	jL = m.G5
	*(*int32)(unsafe.Add(a, uint32(jL))) = d8 + 1
b8:
	d9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d9 {
		goto av
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ea
	if ea != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
av:
	eb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eb {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eb + 1
b9:
	ec = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[411])))
	b4 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[412])))
	jN = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, jM, b4, jN)
	a = m.M
	if az == 0 {
		goto ca
	}
	ed = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ed {
		z = az
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = ed + 1
	z = az
aw:
	jR = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[415])))
	jS = *(*int32)(unsafe.Add(a, uint32(z)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(jS)+72))
	if eh == 0 {
		goto cb
	}
	jT = m.T0[eh].(func(*base.Module, int32, int32) int32)(m, z, eg)
	a = m.M
	ag = jT
cc:
	ei = 586
	if ag != 0 {
		goto cd
	}
	ej = 0
	bl = ej
	bm = z
	bn = c
	bo = ej
	bp = ei
D:
	aI = bl
	aJ = bm
	aK = bn
	aL = bo
	hp = 0
	hq = bp
ce:
	aM = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bq
	if aK == bq {
		goto E
	}
	hr = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hr {
		goto E
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = hs
	if hs != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
E:
	if aJ == 0 {
		goto F
	}
	ht = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ht {
		goto F
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hu
	if hu != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
F:
	if aL == 0 {
		goto G
	}
	hv = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hv {
		goto G
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = hw
	if hw != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
G:
	if aI == 0 {
		goto H
	}
	hx = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hx {
		goto H
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hy
	if hy != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
H:
	hz = *(*int32)(unsafe.Add(a, uint32(aM)+92))
	B = *(*int32)(unsafe.Add(a, uint32(hz)))
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(hz))) = cK
	if B == cK {
		goto cf
	}
	l7 = m.G5
	if B != l7 {
		goto cg
	}
cf:
	if B == 0 {
		goto I
	}
	hA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hA {
		goto I
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hB
	if hB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
I:
	hE = 0
	aO = hE
	aP = hE
	hF = cK
ch:
	Fn4118(m, aM, b+96, b+92, b+88)
	a = m.M
	hG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hG {
		goto ax
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hH
	if hH != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ax:
	hI = *(*int32)(unsafe.Add(a, uint32(aM)+92))
	br = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hF
	if br == 0 {
		goto J
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hJ {
		goto J
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = hK
	if hK != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
J:
	if aO == 0 {
		goto K
	}
	hL = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < hL {
		goto K
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = hM
	if hM != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
K:
	if aP == 0 {
		goto L
	}
	hN = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hN {
		goto L
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hO
	if hO != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
L:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bt == 0 {
		goto ay
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(bt)+20))
	if l8 == ap {
		goto ay
	}
	l9 = m.Env.PyException_SetTraceback(m, bt, ap)
	a = m.M
ay:
	bu = *(*int32)(unsafe.Add(a, uint32(aM)+88))
	*(*int32)(unsafe.Add(a, uint32(aM)+88)) = bt
	if bu == 0 {
		goto M
	}
	hP = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hP {
		goto M
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = hQ
	if hQ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
M:
	if bs == 0 {
		goto N
	}
	hR = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hR {
		goto N
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hS
	if hS != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
N:
	if ap == 0 {
		goto O
	}
	hT = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hT {
		goto O
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hU
	if hU != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
O:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cN
	ma = m.G5
	aQ = ma
	aR = hp
	aS = hq
j:
	hV = *(*int32)(unsafe.Add(a, uint32(av)+92))
	bv = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = O
	if bv == 0 {
		goto P
	}
	hW = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < hW {
		goto P
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = hX
	if hX != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
P:
	if h == 0 {
		goto Q
	}
	hY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hY {
		goto Q
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hZ
	if hZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	h0 = 0
	if i == h0 {
		goto R
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < h1 {
		goto R
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = h2
	if h2 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
R:
	bw = 0
	aq = bw
	by = aQ
	ar = h0
	bz = d
	bA = bw
	bB = aR
	cP = aS
	as = bw
	bC = bw
	goto ai
bX:
	dq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dq {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = dq + 1
ci:
	bW = *(*int32)(unsafe.Add(a, uint32(N)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < dr {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = dr + 1
cj:
	ji = m.Env.PyException_GetTraceback(m, N)
	a = m.M
	O = N
	h = bW
	i = ji
	goto bY
az:
	cJ = 0
	bl = cJ
	bm = cJ
	bn = c
	bo = cJ
	bp = 586
	goto D
S:
	ho = 0
	bl = cH
	bm = eq
	bn = ho
	bo = ho
	bp = cI
	goto D
aA:
	cH = 0
	cI = 587
	goto S
aB:
	cG = 0
	aI = hm
	aJ = cG
	aK = cG
	aL = cG
	hp = ah
	hq = hn
	goto ce
k:
	hl = 0
	if d != 0 {
		aT = ab
		aU = ab
		aV = d
		aW = hl
		aX = ah
		aY = cb
		goto aj
	}
	ac = ab
	H = ab
	I = hl
	J = ah
	K = cb
	goto i
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o
	ki = m.G5
	cc = 595
	if o == 0 {
		hj = ki
		hk = cc
		goto aD
	}
	ff = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ff {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ff + 1
ck:
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fg
	kj = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	x = m.Env.PyObject_VectorcallMethod(m, kk, b+64, int32(-2147483647), fg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	fh = *(*int32)(unsafe.Add(a, uint32(o)))
	if fh < 1073741824 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
T:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ce
	kl = m.G5
	if x == ce {
		am = kl
		an = ce
		ao = cc
		goto c
	}
	km = m.G31
	if x == km {
		goto aE
	}
	kn = m.G30
	if x == kn {
		goto aE
	}
	ko = m.G5
	if x != ko {
		goto cm
	}
aE:
	kp = m.G31
	fn = base.B2i32(x == kp)
cn:
	fo = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fo {
		goto aF
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fp
	if fp != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aF:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cf
	if fn == cf {
		e = cf
		goto aG
	}
	kr = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[417])))
	ks = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(ks)+72))
	if fr == 0 {
		goto co
	}
	kt = m.T0[fr].(func(*base.Module, int32, int32) int32)(m, c, fq)
	a = m.M
	p = kt
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = p
	kv = m.G5
	a8 = 596
	if p == 0 {
		hj = kv
		hk = a8
		goto aD
	}
	fs = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fs {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = fs + 1
cq:
	ft = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ft
	kw = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	ai = m.Env.PyObject_VectorcallMethod(m, kx, b+64, int32(-2147483647), ft)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ai
	fu = *(*int32)(unsafe.Add(a, uint32(p)))
	if fu < 1073741824 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
U:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a9
	ky = m.G5
	if ai == a9 {
		am = ky
		an = a9
		ao = a8
		goto c
	}
	kz = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[419])))
	kA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(kA)+72))
	if fz == 0 {
		goto cs
	}
	kB = m.T0[fz].(func(*base.Module, int32, int32) int32)(m, c, fy)
	a = m.M
	S = kB
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	kD = m.G5
	if S == 0 {
		am = kD
		an = a9
		ao = a8
		goto c
	}
	ch = 0
	j = Fn4272(m, ai, S, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
	kE = m.G5
	if j == ch {
		am = kE
		an = ch
		ao = a8
		goto c
	}
	fA = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fA {
		goto aH
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fB
	if fB != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aH:
	fC = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fC {
		goto aI
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fD
	if fD != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aI:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ci
	fE = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[411])))
	cj = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[420])))
	kG = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, kF, cj, kG)
	a = m.M
	if aB == ci {
		goto cu
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fF {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = fF + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aB
	T = aB
cw:
	kM = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[421])))
	kN = *(*int32)(unsafe.Add(a, uint32(T)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(kN)+72))
	if fI == 0 {
		goto cx
	}
	kO = m.T0[fI].(func(*base.Module, int32, int32) int32)(m, T, fH)
	a = m.M
	y = kO
cy:
	kQ = m.G5
	cl = 597
	cm = 0
	if y == cm {
		X = kQ
		Y = cm
		Z = cl
		aa = j
		goto b
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fJ {
		goto aJ
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fK
	if fK != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aJ:
	fL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	kR = m.G35
	kS = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[422])))
	if fL != kR {
		goto cz
	}
	kT = m.G5
	if bb == kT {
		goto cA
	}
	mf = *(*float64)(unsafe.Add(a, uint32(bb)+8))
	mg = *(*float64)(unsafe.Add(a, uint32(j)+8))
	kU = m.Env.PyFloat_FromDouble(m, base.F64_mul(mf, mg))
	a = m.M
	aj = kU
V:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	kZ = m.G5
	if aj != 0 {
		goto cB
	}
	r = y
	s = kZ
	t = cm
	u = cl
	v = 0
	w = j
a:
	aq = r
	by = s
	ar = t
	bz = d
	bA = ay
	bB = 0
	cP = u
	as = v
	bC = w
	goto ai
cC:
	kh = m.Env.PyObject_GetAttr(m, c, dR)
	a = m.M
	o = kh
	goto aC
l:
	bZ = 579
	dV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dV {
		C = bZ
		goto A
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dW
	if dW != 0 {
		C = bZ
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	C = bZ
	goto A
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto l
bZ:
	Fn4189(m, l)
	a = m.M
	bY = 581
	goto at
b1:
	dv = m.Env.PyErr_Occurred(m)
	a = m.M
	if dv == 0 {
		goto cD
	}
	jm = m.G11
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = m.Env.PyErr_GivenExceptionMatches(m, dv, jn)
	a = m.M
	if jo == 0 {
		goto aK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cD:
	dw = Fn4133(m, bX)
	a = m.M
	if dw == 0 {
		goto aK
	}
	q = dw
	goto ap
b2:
	js = m.Env.PyObject_GetAttr(m, q, dx)
	a = m.M
	P = js
	goto b3
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dT {
		goto l
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dU
	if dU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto l
b5:
	dF = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dF {
		goto aL
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dG
	if dG != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	dH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dH {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dH + 1
cE:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dI
	jv = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[423])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ay = m.Env.PyObject_VectorcallMethod(m, jw, b+64, int32(-2147483647), dI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ay
	dJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dJ {
		goto aM
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dK
	if dK != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if ay == 0 {
		bY = 583
		goto at
	}
	if h == 0 {
		goto W
	}
	dL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dL {
		goto W
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dM
	if dM != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
W:
	if O == 0 {
		goto X
	}
	dN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dN {
		goto X
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dO
	if dO != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
X:
	if i == 0 {
		goto Y
	}
	dP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dP {
		goto Y
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dQ
	if dQ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Y:
	jx = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[417])))
	jy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(jy)+72))
	if dS == 0 {
		goto cC
	}
	jz = m.T0[dS].(func(*base.Module, int32, int32) int32)(m, c, dR)
	a = m.M
	o = jz
	goto aC
b6:
	jD = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+84))
	if -1 < jE {
		goto m
	}
	if -1 < d1 {
		goto m
	}
	jF = *(*int32)(unsafe.Add(a, uint32(Q)+84))
	if jF&1073741824 == 0 {
		goto m
	}
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(D)+87)))
	if jG&64 == 0 {
		goto m
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(Q)+172))
	if b0 == 0 {
		goto cF
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	if d2 < 1 {
		aQ = l
		aR = af
		aS = C
		goto j
	}
	b1 = b0 + 16
	d3 = d2
cG:
	jH = *(*int32)(unsafe.Add(a, uint32(b1)))
	if jH == D {
		goto C
	}
	d4 = d3 + -1
	if d4 == 0 {
		aQ = l
		aR = af
		aS = C
		goto j
	}
	b1 = b1 + 4
	d3 = d4
	goto cG
m:
	jJ = m.Env.PyErr_GivenExceptionMatches(m, Q, D)
	a = m.M
	b3 = jJ
	goto au
cF:
	b2 = Q
cH:
	if b2 == 0 {
		goto cI
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(b2)+128))
	if d5 != D {
		b2 = d5
		goto cH
	}
	goto C
cI:
	jI = m.G14
	b3 = base.B2i32(D == jI)
	goto au
ca:
	ee = m.Env.PyErr_Occurred(m)
	a = m.M
	if ee == 0 {
		goto cJ
	}
	jO = m.G11
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	jQ = m.Env.PyErr_GivenExceptionMatches(m, ee, jP)
	a = m.M
	if jQ == 0 {
		goto az
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cJ:
	ef = Fn4133(m, b4)
	a = m.M
	if ef == 0 {
		goto az
	}
	z = ef
	goto aw
cb:
	jU = m.Env.PyObject_GetAttr(m, z, eg)
	a = m.M
	ag = jU
	goto cc
cd:
	ek = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ek {
		goto aN
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = el
	if el != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	jV = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	a4 = m.Env.PyObject_VectorcallMethod(m, jW, b+64, int32(-2147483646), int32(0))
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < em {
		goto aO
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = en
	if en != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aO:
	eo = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eo {
		goto aP
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ep
	if ep != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aP:
	eq = 0
	if a4 == 0 {
		cH = 0
		cI = ei
		goto S
	}
	er = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < er {
		goto aQ
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = es
	if es != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aQ:
	et = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[411])))
	b5 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[424])))
	jY = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, jX, b5, jY)
	a = m.M
	if aA == 0 {
		goto cK
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eu {
		A = aA
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = eu + 1
	A = aA
aR:
	j2 = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[425])))
	j3 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(j3)+72))
	if ey == 0 {
		goto cL
	}
	j4 = m.T0[ey].(func(*base.Module, int32, int32) int32)(m, A, ex)
	a = m.M
	R = j4
cM:
	ez = 587
	if R == 0 {
		cH = A
		cI = ez
		goto S
	}
	eA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eA {
		goto aS
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eB
	if eB != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aS:
	eC = m.Env.PyObject_IsInstance(m, g, R)
	a = m.M
	if eC != -1 {
		goto cN
	}
	eD = 0
	bl = eD
	bm = eq
	bn = eD
	bo = R
	bp = ez
	goto D
cK:
	ev = m.Env.PyErr_Occurred(m)
	a = m.M
	if ev == 0 {
		goto cO
	}
	jZ = m.G11
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j1 = m.Env.PyErr_GivenExceptionMatches(m, ev, j0)
	a = m.M
	if j1 == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cO:
	ew = Fn4133(m, b5)
	a = m.M
	if ew == 0 {
		goto aA
	}
	A = ew
	goto aR
cL:
	j5 = m.Env.PyObject_GetAttr(m, A, ex)
	a = m.M
	R = j5
	goto cM
cN:
	eE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eE {
		goto aT
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eF
	if eF != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aT:
	if eC == 0 {
		goto cP
	}
	eG = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[426])))
	eH = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741824 <= eH {
		ah = b6
		goto aU
	}
	eK = eG + 806092
	eL = eH
	eM = b6
cQ:
	*(*int32)(unsafe.Add(a, uint32(eM))) = eL + 1
	j6 = *(*int32)(unsafe.Add(a, uint32(eK)))
	ah = j6
aU:
	eN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eN {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eN + 1
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	j7 = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[427])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	eO = 0
	a5 = m.Env.PyObject_VectorcallMethod(m, j8, b+64, int32(-2147483645), eO)
	a = m.M
	eP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eP {
		goto aV
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eQ
	if eQ != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aV:
	if a5 != 0 {
		goto cS
	}
	hm = eO
	hn = 591
	goto aB
cP:
	eI = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[428])))
	eJ = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < eJ {
		ah = b7
		goto aU
	}
	eK = eI + 806088
	eL = eJ
	eM = b7
	goto cQ
cS:
	eR = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eR {
		goto aW
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eS
	if eS != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aW:
	eT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eT {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eT + 1
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	j9 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[429])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	eU = 0
	a6 = m.Env.PyObject_VectorcallMethod(m, ka, b+64, int32(-2147483646), eU)
	a = m.M
	eV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eV {
		goto aX
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eW
	if eW != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aX:
	if a6 == 0 {
		hm = eU
		hn = 592
		goto aB
	}
	eX = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eX {
		goto aY
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eY
	if eY != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aY:
	kb = m.G5
	eZ = *(*int32)(unsafe.Add(a, uint32(kb)))
	if 1073741823 < eZ {
		goto cU
	}
	kc = m.G5
	*(*int32)(unsafe.Add(a, uint32(kc))) = eZ + 1
cU:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	e0 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < e0 {
		goto aZ
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = e1
	if e1 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	e2 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < e2 {
		goto a0
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = e3
	if e3 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	e4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if e4 < 1073741824 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
Z:
	e8 = *(*int32)(unsafe.Add(a, uint32(av)+92))
	a7 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = O
	if a7 == 0 {
		goto aa
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < e9 {
		goto aa
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fa
	if fa != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aa:
	if h == 0 {
		goto ab
	}
	fb = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fb {
		goto ab
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fc
	if fc != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ab:
	cb = 0
	kd = m.G5
	if i == cb {
		ab = kd
		goto k
	}
	fd = *(*int32)(unsafe.Add(a, uint32(i)))
	ke = m.G5
	if 1073741823 < fd {
		ab = ke
		goto k
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fe
	kf = m.G5
	if fe != 0 {
		ab = kf
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	kg = m.G5
	ab = kg
	goto k
cV:
	ca = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ca
	if ca == 0 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	e6 = ca
cX:
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = e7
	if e7 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto Z
cW:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	e5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < e5 {
		goto Z
	}
	e6 = e5
	goto cX
c:
	cF = 0
	r = cF
	s = am
	t = an
	u = ao
	v = cF
	w = cF
	goto a
aD:
	am = hj
	an = 0
	ao = hk
	goto c
cl:
	cd = fh + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cd
	if cd == 0 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	fj = cd
cZ:
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fk
	if fk != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto T
cY:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	fi = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fi {
		goto T
	}
	fj = fi
	goto cZ
cm:
	fl = 0
	fm = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	kq = m.G5
	if fm < fl {
		am = kq
		an = fl
		ao = cc
		goto c
	}
	fn = fm
	goto cn
b:
	hi = 0
	r = hi
	s = X
	t = Y
	u = Z
	v = hi
	w = aa
	goto a
n:
	cE = 0
	r = cE
	s = bi
	t = cE
	u = bj
	v = cE
	w = bk
	goto a
aG:
	k6 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[430])))
	k7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(k7)+72))
	if f2 == 0 {
		goto c0
	}
	k8 = m.T0[f2].(func(*base.Module, int32, int32) int32)(m, c, f1)
	a = m.M
	f = k8
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	la = m.G5
	f3 = 600
	if f == 0 {
		bi = la
		bj = f3
		bk = e
		goto n
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f4 {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = f4 + 1
c2:
	f5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f5 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f5 + 1
c3:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cp
	lb = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ak = m.Env.PyObject_VectorcallMethod(m, lc, b+64, int32(-2147483647), cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ak
	f6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f6 {
		goto a1
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = f7
	if f7 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a1:
	ld = m.G5
	if ak != 0 {
		goto c4
	}
	r = f
	s = ld
	t = cp
	u = 601
	v = 0
	w = e
	goto a
co:
	ku = m.Env.PyObject_GetAttr(m, c, fq)
	a = m.M
	p = ku
	goto cp
cr:
	cg = fu + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cg
	if cg == 0 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	fw = cg
c6:
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fx
	if fx != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto U
c5:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	fv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fv {
		goto U
	}
	fw = fv
	goto c6
cs:
	kC = m.Env.PyObject_GetAttr(m, c, fy)
	a = m.M
	S = kC
	goto ct
cu:
	fG = m.Env.PyErr_Occurred(m)
	a = m.M
	if fG == 0 {
		goto a2
	}
	kH = m.G11
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	kJ = m.Env.PyErr_GivenExceptionMatches(m, fG, kI)
	a = m.M
	if kJ != 0 {
		goto c7
	}
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ba
	kK = m.G5
	r = ba
	s = kK
	t = ba
	u = 597
	v = ba
	w = j
	goto a
a2:
	ck = Fn4133(m, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ck
	kL = m.G5
	if ck != 0 {
		T = ck
		goto cw
	}
	bi = kL
	bj = 597
	bk = j
	goto n
c7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a2
cx:
	kP = m.Env.PyObject_GetAttr(m, T, fH)
	a = m.M
	y = kP
	goto cy
cz:
	kW = m.G36
	if fL != kW {
		goto c8
	}
	kX = Fn4274(m, j, bb)
	a = m.M
	aj = kX
	goto V
cA:
	kV = Fn4273(m, j)
	a = m.M
	aj = kV
	goto V
c8:
	kY = m.Env.PyNumber_Multiply(m, j, bb)
	a = m.M
	aj = kY
	goto V
cB:
	k0 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	k1 = m.G43
	if k0 == k1 {
		goto c9
	}
	aC = y
	fQ = -2147483645
	fR = 0
	fS = b + 64 | 4
da:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fR
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	k2 = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k3
	k4 = Fn4128(m, aC, fS, fQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k4
	bd = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bd == 0 {
		goto ac
	}
	fT = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fT {
		goto ac
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fU
	if fU != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	co = *(*int32)(unsafe.Add(a, uint32(b)+104))
	fV = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < fV {
		goto a3
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = fW
	if fW != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	fX = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fX {
		goto a4
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fY
	if fY != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
a4:
	be = *(*int32)(unsafe.Add(a, uint32(b)+108))
	k5 = m.G5
	if be == 0 {
		bi = k5
		bj = cl
		bk = j
		goto n
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fZ {
		goto a5
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = f0
	if f0 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	e = j
	goto aG
c9:
	bc = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bc
	cn = *(*int32)(unsafe.Add(a, uint32(y)+8))
	fM = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fM {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = fM + 1
db:
	fN = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < fN {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = fN + 1
dc:
	fO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fO {
		goto a6
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fP
	if fP != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a6:
	aC = cn
	fQ = 4
	fR = bc
	fS = b + 64
	goto da
c0:
	k9 = m.Env.PyObject_GetAttr(m, c, f1)
	a = m.M
	f = k9
	goto c1
c4:
	f8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f8 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f8 + 1
dd:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bf
	le = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[433])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	al = m.Env.PyObject_VectorcallMethod(m, lf, b+64, int32(-2147483647), bf)
	a = m.M
	f9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f9 {
		goto a7
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ga
	if ga != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a7:
	lg = m.G5
	if al == 0 {
		r = f
		s = lg
		t = 0
		u = 602
		v = bf
		w = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	lh = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[434])))
	if U == 0 {
		gm = f
		gn = al
		goto de
	}
	gb = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gb {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = gb + 1
df:
	li = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[435])))
	aD = m.Env.PyObject_VectorcallMethod(m, lj, b+64, int32(-2147483647), U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aD
	gc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gc {
		goto a8
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gd
	if gd != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a8:
	ge = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ge {
		goto a9
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gf
	if gf != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	gg = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gg {
		goto ba
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gh
	if gh != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ba:
	gi = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gi {
		goto bb
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gj
	if gj != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bb:
	gk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gk {
		goto bc
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gl
	if gl != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bc:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cq
	if aD != 0 {
		goto dg
	}
	gm = cq
	gn = cq
de:
	lk = m.G5
	r = gm
	s = lk
	t = gn
	u = f3
	v = bf
	w = e
	goto a
dg:
	gp = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gp {
		goto bd
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gq
	if gq != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bd:
	ll = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[436])))
	lm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(lm)+72))
	if gs == 0 {
		goto dh
	}
	ln = m.T0[gs].(func(*base.Module, int32, int32) int32)(m, c, gr)
	a = m.M
	V = ln
di:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	lp = m.G5
	bg = 604
	bh = 0
	if V == bh {
		X = lp
		Y = bh
		Z = bg
		aa = e
		goto b
	}
	lq = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[437])))
	E = Fn4121(m, lr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	ls = m.G5
	if E == 0 {
		X = ls
		Y = bh
		Z = bg
		aa = e
		goto b
	}
	lt = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[438])))
	lu = *(*int32)(unsafe.Add(a, uint32(E)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(lu)+72))
	if gu == 0 {
		goto dj
	}
	lv = m.T0[gu].(func(*base.Module, int32, int32) int32)(m, E, gt)
	a = m.M
	W = lv
dk:
	lx = m.G5
	if W == 0 {
		X = lx
		Y = bh
		Z = bg
		aa = e
		goto b
	}
	gv = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gv {
		goto be
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gw
	if gw != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
be:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cr
	gx = Fn4240(m, V, W)
	a = m.M
	ly = m.G5
	if gx < cr {
		cA = ly
		cB = cr
		cC = bg
		cD = W
		goto ad
	}
	gy = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gy {
		goto bf
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gz
	if gz != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	gA = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gA {
		goto bg
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gB
	if gB != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bg:
	if gx == 0 {
		goto ae
	}
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[437])))
	lB = m.G5
	cs = 605
	ct = 0
	F = Fn4121(m, lA)
	a = m.M
	if F == ct {
		X = lB
		Y = ct
		Z = cs
		aa = e
		goto b
	}
	lC = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[439])))
	lD = *(*int32)(unsafe.Add(a, uint32(F)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(lD)+72))
	if gD == 0 {
		goto dl
	}
	lE = m.T0[gD].(func(*base.Module, int32, int32) int32)(m, F, gC)
	a = m.M
	G = lE
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	lG = m.G5
	if G == 0 {
		cA = lG
		cB = ct
		cC = cs
		cD = F
		goto ad
	}
	gE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gE {
		goto bh
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gF
	if gF != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bh:
	lH = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[436])))
	lI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(lI)+76))
	if gH == 0 {
		goto dn
	}
	lJ = m.T0[gH].(func(*base.Module, int32, int32, int32) int32)(m, c, gG, G)
	a = m.M
	gI = lJ
do:
	gJ = 0
	lL = m.G5
	if gI < gJ {
		X = lL
		Y = gJ
		Z = cs
		aa = e
		goto b
	}
	gK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gK {
		goto bi
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gL
	if gL != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bi:
	gM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gM
	lM = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[440])))
	lN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(lN)+72))
	if gO == gM {
		goto dp
	}
	lO = m.T0[gO].(func(*base.Module, int32, int32) int32)(m, c, gN)
	a = m.M
	k = lO
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	lQ = m.G5
	cu = 606
	if k == 0 {
		bi = lQ
		bj = cu
		bk = e
		goto n
	}
	gP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gP {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = gP + 1
dr:
	gQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gQ {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gQ + 1
ds:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cv
	lR = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[441])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aE = m.Env.PyObject_VectorcallMethod(m, lS, b+64, int32(-2147483647), cv)
	a = m.M
	gR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gR {
		goto bj
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gS
	if gS != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bj:
	gT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gT
	lT = m.G5
	if aE == gT {
		cA = lT
		cB = cv
		cC = cu
		cD = k
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	lU = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[442])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	aF = m.Env.PyObject_VectorcallMethod(m, lV, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aF
	gU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gU {
		goto bk
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gV
	if gV != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bk:
	gW = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gW {
		goto bl
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gX
	if gX != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bl:
	gY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gY {
		goto bm
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gZ
	if gZ != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bm:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cw
	lW = m.G5
	if aF == cw {
		X = lW
		Y = cw
		Z = cu
		aa = e
		goto b
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < g0 {
		goto ae
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = g1
	if g1 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ae:
	g2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g2 {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g2 + 1
dt:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cx
	lX = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[429])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aG = m.Env.PyObject_VectorcallMethod(m, lY, b+64, int32(-2147483647), cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aG
	g3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g3 {
		goto bn
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g4
	if g4 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	lZ = m.G5
	if aG != 0 {
		goto du
	}
	g5 = 0
	r = g5
	s = lZ
	t = cx
	u = 607
	v = g5
	w = e
	goto a
dh:
	lo = m.Env.PyObject_GetAttr(m, c, gr)
	a = m.M
	V = lo
	goto di
dj:
	lw = m.Env.PyObject_GetAttr(m, E, gt)
	a = m.M
	W = lw
	goto dk
ad:
	r = 0
	s = cA
	t = cB
	u = cC
	v = cD
	w = e
	goto a
dl:
	lF = m.Env.PyObject_GetAttr(m, F, gC)
	a = m.M
	G = lF
	goto dm
dn:
	lK = m.Env.PyObject_SetAttr(m, c, gG, G)
	a = m.M
	gI = lK
	goto do
dp:
	lP = m.Env.PyObject_GetAttr(m, c, gN)
	a = m.M
	k = lP
	goto dq
du:
	g6 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < g6 {
		goto bo
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = g7
	if g7 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bo:
	g8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g8 {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g8 + 1
dv:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cy
	l4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aH = m.Env.PyObject_VectorcallMethod(m, l5, b+64, int32(-2147483647), cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aH
	g9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g9 {
		goto bp
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ha
	if ha != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	l6 = m.G5
	if aH == 0 {
		hb = 0
		r = hb
		s = l6
		t = cy
		u = 608
		v = hb
		w = e
		goto a
	}
	hc = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hc {
		goto bq
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hd
	if hd != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bq:
	he = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = he
	hf = m.G5
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < hg {
		cz = hf
		goto dw
	}
	hh = m.G5
	*(*int32)(unsafe.Add(a, uint32(hh))) = hg + 1
	cz = hh
dw:
	aT = cz
	aU = cz
	aV = d
	aW = ay
	aX = he
	aY = e
	goto aj
cg:
	cL = *(*int32)(unsafe.Add(a, uint32(B)+4))
	hC = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < hC {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = hC + 1
dx:
	aN = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if aN != 0 {
		goto dy
	}
	cM = 0
br:
	aO = cL
	aP = cM
	hF = B
	goto ch
dy:
	hD = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hD {
		cM = aN
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = hD + 1
	cM = aN
	goto br
}
func Fn4318(m *base.Module, l0 int32) int32 {
	a := m.M
	var hS, f, hT, cA, hU, hV, hW, cB, cC, bh, bB, cD, cE, cF, cG, cH int32
	var cI, bC, hX, hY, hZ, h0, bD, cJ, bE, cK, h1, cL, bF, h2, cM, h3 int32
	var cN, cO, cP, cQ, cR, cS, cT, bG, y, aI, cU, cV, bH, h4, h5, ay int32
	var bi, ad, h6, h7, cW, cX, h8, cY, cZ, bI, aJ, h9, ia, bJ, bj, bK int32
	var bL, bk, bl, bM, bN, bm, bO, ib, ic, c0, c1, bn, id, bo, c2, c3 int32
	var ie, c4, c5, bP, bp, c6, c7, c8, bQ, bR, c9, da, db, dc, dd, bS int32
	var de, ig, ih, ii, df, aK, ij, dg, bT, ik, dh, il, di, im, dj, aL int32
	var dk, dl, dm, dn, in, io, bU, ip, iq, ir, do, dp, dq, dr, ds, dt int32
	var du, is, it, dv, iu, aM, aN, dw, dx, dy, dz, dA, iv, dB, iw, ix int32
	var iy, iz, iA, iB, bV, iC, iD, iE, iF, bW, iG, iH, dC, iI, iJ, iK int32
	var iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, bX, iW, iX, iY, iZ int32
	var aO, i0, i1, bq, az, bY, dD, i2, i3, i4, dE, dF, bZ, i5, i6, dG int32
	var i7, ae, dH, i8, dI, aA, dJ, i9, ja, jb, dK, dL, dM, dN, b0, jc int32
	var jd, dO, je, af, dP, jf, dQ, aB, dR, jg, jh, ji, dS, dT, dU, dV int32
	var b1, jj, jk, dW, jl, ag, dX, jm, dY, aC, dZ, jn, jo, jp, d0, d1 int32
	var d2, d3, b2, jq, jr, d4, js, ah, d5, jt, d6, aD, d7, ju, jv, jw int32
	var d8, d9, ea, eb, b3, jx, jy, ec, jz, ai, ed, jA, ee, aE, ef, jB int32
	var jC, jD, eg, eh, ei, ej, jE, jF, E, jG, ek, jH, el, jI, jJ, aj int32
	var em, en, b4, eo, jK, jL, jM, ep, eq, jN, jO, F, jP, er, jQ, es int32
	var jR, jS, ak, et, eu, b5, ev, jT, jU, jV, ew, ex, jW, jX, G, jY int32
	var ey, jZ, ez, j0, j1, al, eA, eB, b6, eC, j2, j3, j4, eD, eE, j5 int32
	var j6, H, j7, eF, j8, eG, j9, ka, B, eH, eI, eJ, b7, kb, kc, I int32
	var eK, kd, eL, ke, eM, kf, kg, am, eN, eO, t, eP, eQ, eR, eS, eT int32
	var g, eU, eV, eW, aF, eX, h, eY, b8, eZ, kh, ki, c, e0, kj, kk int32
	var e1, e2, e3, p, b9, aP, kl, km, kn, ko, C, kp, kq, kr, ks, kt int32
	var e4, ku, kv, e5, e6, e7, ca, aQ, kw, kx, ky, kz, J, kA, kB, kC int32
	var kD, e8, kE, kF, e9, fa, fb, cb, aR, kG, kH, kI, kJ, K, kK, kL int32
	var kM, kN, fc, kO, kP, fd, fe, ff, cc, aS, kQ, kR, kS, kT, L, kU int32
	var kV, kW, kX, fg, kY, kZ, fh, fi, fj, cd, aT, k0, k1, k2, k3, N int32
	var k4, k5, k6, k7, fk, k8, k9, fl, fm, fn, ce, aU, la, lb, lc, ld int32
	var O, le, lf, lg, lh, fo, li, lj, fp, fq, fr, cf, aV, lk, ll, lm int32
	var ln, P, lo, lp, lq, lr, fs, ls, lt, ft, fu, fv, cg, aW, lu, lv int32
	var lw, lx, Q, ly, lz, lA, lB, fw, lC, lD, fx, fy, fz, lE, lF, R int32
	var lG, fA, fB, fC, fD, lH, lI, lJ, fE, fF, fG, fH, fI, fJ, fK, fL int32
	var ch, ci, lK, fM, lL, b, fN, aX, cj, lM, lN, lO, lP, S, lQ, lR int32
	var lS, lT, fO, lU, lV, fP, fQ, fR, fS, fT, br, aY, lW, lX, lY, lZ int32
	var T, l1, l2, l3, l4, fU, l5, l6, fV, fW, fX, fY, ck, bs, aZ, l7 int32
	var l8, l9, ma, aG, mb, cl, mc, md, an, fZ, f0, me, mf, mg, f1, mh int32
	var mi, f2, f3, f4, f5, f6, cm, a0, mj, mk, ml, mm, U, mn, mo, mp int32
	var mq, f7, mr, ms, f8, f9, ga, gb, gc, bt, a1, mt, mu, mv, mw, V int32
	var mx, my, mz, mA, gd, mB, mC, ge, gf, gg, gh, gi, bu, a2, mD, mE int32
	var mF, mG, W, mH, mI, mJ, mK, gj, mL, mM, gk, gl, gm, gn, gp, bv int32
	var a3, mN, mO, mP, mQ, X, mR, mS, mT, mU, gq, mV, mW, gr, gs, gt int32
	var gu, gv, cn, a4, mX, mY, mZ, m0, Y, m1, m2, m3, m4, gw, m5, m6 int32
	var gx, gy, gz, gA, gB, co, a5, m7, m8, m9, na, Z, nb, nc, nd, ne int32
	var gC, nf, ng, gD, gE, gF, gG, gH, cp, a6, nh, ni, nj, nk, aa, nl int32
	var nm, nn, no, gI, np, nq, gJ, gK, gL, gM, gN, cq, a7, nr, ns, nt int32
	var nu, D, nv, nw, cr, gO, nx, ny, nz, gP, nA, nB, gQ, gR, gS, gT int32
	var gU, nC, nD, gV, nE, ao, nF, gW, gX, nG, nH, nI, gY, gZ, g0, g1 int32
	var cs, a8, nJ, nK, nL, nM, A, nN, nO, nP, g2, g3, g4, nQ, nR, ab int32
	var nS, g5, nT, g6, nU, nV, ct, g7, g8, g9, ha, nW, nX, hb, hc, nY int32
	var nZ, n0, hd, he, bw, a9, n1, n2, n3, n4, z, n5, n6, n7, hf, hg int32
	var hh, n8, n9, ac, cu, oa, hi, ob, hj, oc, od, cv, hk, hl, hm, oe int32
	var of, hn, ho, og, oh, oi, hp, hq, aH, hr, hs, oj, ok, ol, ht, hu int32
	var bx, by, bz, hv, u, v, w, x, ba, bb, q, r, s, hw, ap, aq int32
	var ar, as, at, j, i, k, l, n, o, hx, hy, bc, bd, be, bf, bg int32
	var hz, hA, au, av, aw, ax, hB, hC, hD, hE, hF, hG, hH, om, on, oo int32
	var cw, cx, hI, hJ, hK, hL, hM, d, e, op, hN, oq, or, cy, hO, bA int32
	var os, hP, hQ, ot, ou, ov, ow, ox, oy, hR, cz int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = h1, kp, kq, kA, kK, kU, k4, le, lo, ly, lG, lQ, l1, mb, mn, mx
	_, _, _, _, _, _, _, _, _ = mH, mR, m1, nb, nl, nv, nF, nN, n5
	hS = m.G0
	f = hS - 256
	m.G0 = f
	hT = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[444])))
	if cA == 0 {
		goto aA
	}
	if cA != l0 {
		goto aB
	}
	cz = 0
n:
	m.G0 = f + 256
	return cz
aA:
	cB = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cB {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cB + 1
aC:
	cC = m.G1
	*(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[444]))) = l0
	bh = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[445]))) = bh
	bB = 0
	if bh != 0 {
		goto aD
	}
	d = bB
	e = 1
a:
	op = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[444])))
	if hN == 0 {
		goto aE
	}
	oq = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[445])))
	if d^1|base.B2i32(or == 0) != 0 {
		bA = hN
		goto aF
	}
	cy = m.G1
	Fn4344(m, cy+19392, e, cy+1095)
	a = m.M
	hO = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[444])))
	if hO == 0 {
		goto f
	}
	bA = hO
aF:
	os = m.G1
	*(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[444]))) = 0
	hP = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hP {
		goto f
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hQ
	if hQ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
f:
	ox = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[444])))
	if oy != 0 {
		goto aG
	}
	hR = -1
aH:
	cz = hR
	goto n
aB:
	hU = m.G1
	hV = m.G6
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	m.Env.PyErr_SetString(m, hW, hU+94133)
	a = m.M
	cz = -1
	goto n
aD:
	cD = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cD {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cD + 1
aI:
	cE = m.G1
	cF = m.Env.PyImport_AddModuleRef(m, cE+20492)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[446]))) = cF
	if cF == 0 {
		d = bB
		e = 1
		goto a
	}
	cG = m.G1
	cH = m.Env.PyImport_AddModuleRef(m, cG+64981)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[447]))) = cH
	if cH == 0 {
		d = bB
		e = 1
		goto a
	}
	cI = 0
	bC = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[444])))
	hY = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[446])))
	hZ = m.Env.PyObject_SetAttrString(m, hX, bC+83040, hY)
	a = m.M
	if !(cI <= hZ) {
		d = cI
		e = 1
		goto a
	}
	h0 = m.G7
	bD = *(*int32)(unsafe.Add(a, uint32(h0)))
	if bD&-65536 == 51314688 {
		goto aJ
	}
	cJ = 16
	*(*int32)(unsafe.Add(a, uint32(f+32))) = int32(uint32(bD) >> 24)
	*(*int32)(unsafe.Add(a, uint32(f+36))) = int32(uint32(bD)>>(uint(cJ)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 64424509443
	bE = m.G1
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bE + 19397
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = bE + 50801
	cK = f + 48
	h1 = m.Env.PyOS_snprintf(m, cK, int32(200), bE+74492, f+cJ)
	a = m.M
	cL = 1
	bF = 0
	h2 = m.Env.PyErr_WarnEx(m, bF, cK, cL)
	a = m.M
	if h2 < bF {
		d = bF
		e = cL
		goto a
	}
aJ:
	cM = 0
	h3 = m.G1
	cN = m.Env.PyTuple_New(m, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[448]))) = cN
	if cN == 0 {
		d = cM
		e = 1
		goto a
	}
	cO = 0
	cP = m.G1
	cQ = m.Env.PyBytes_FromStringAndSize(m, cP+98896, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[449]))) = cQ
	if cQ == 0 {
		d = cO
		e = 1
		goto a
	}
	cR = 0
	cS = m.G1
	cT = m.Env.PyUnicode_FromStringAndSize(m, cS+98896, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[450]))) = cT
	if cT == 0 {
		d = cR
		e = 1
		goto a
	}
	bG = 0
	y = m.Env.PyBytes_FromStringAndSize(m, bG, int32(2939))
	a = m.M
	if y == bG {
		d = bG
		e = 1
		goto a
	}
	aI = y + 16
	cU = 0
	cV = cU
	bH = cU
aK:
	h4 = m.G1
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(h4+352944+bH))))
	ay = cV
	bi = h5 | 65280
	ad = bH + 1
aL:
	if bi&1 == 0 {
		goto aM
	}
	h6 = m.G1
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(h6+352944+ad))))
	*(*uint8)(unsafe.Add(a, uint32(aI+ay))) = uint8(h7)
	cW = 1
	bk = ay + cW
	bl = ad + cW
aN:
	if 2939 <= uint32(bk) {
		goto aO
	}
	if bi&512 == 0 {
		cV = bk
		bH = bl
		goto aK
	}
	ay = bk
	bi = int32(uint32(bi) >> 1)
	ad = bl
	goto aL
aO:
	if bl != 1767 {
		goto aP
	}
	bM = 0
	bN = bM
	bm = bM
	bO = bM
aQ:
	ib = m.G1
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(ib+352176+bm))))
	c0 = ic & 63
	c1 = 0
	bn = m.Env.PyUnicode_DecodeUTF8(m, aI+bN, c0, c1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = bn
	if bn == c1 {
		bo = bn
		goto o
	}
	if uint32(bO) < 22 {
		bo = bn
		goto o
	}
	m.Env.PyUnicode_InternInPlace(m, f+48)
	a = m.M
	id = *(*int32)(unsafe.Add(a, uint32(f)+48))
	bo = id
o:
	if bo != 0 {
		goto aR
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c2 {
		goto p
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c3
	if c3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
p:
	hM = 1
aS:
	d = 0
	e = hM
	goto a
aM:
	cX = ad + 2
	h8 = m.G1
	cY = h8 + 352944 + ad
	cZ = int32(*(*int8)(unsafe.Add(a, uint32(cY))))
	bI = cZ & 255
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(cY+1))))
	if cZ <= -1 {
		goto aT
	}
	bJ = cX
	bj = aJ
	bK = bI
q:
	bL = bj + 3
	if bL == 0 {
		goto aU
	}
	base.MemoryCopy(m, aI+ay, aI+(ay-(bK+bj))+-3, bL)
aU:
	bk = bL + ay
	bl = bJ
	goto aN
aT:
	if !(base.I32_extend8_s(aJ) < 0) {
		bJ = cX
		bj = aJ & 31
		bK = aJ<<2&384 + bI
		goto q
	}
	h9 = m.G1
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(h9+352944+ad+2))))
	bJ = ad + 3
	bj = ia
	bK = aJ<<7&16256 + bI
	goto q
r:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	d = hK
	e = hL
	goto a
aP:
	om = m.G1
	on = m.G6
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	m.Env.PyErr_SetString(m, oo, om+73750)
	a = m.M
	cw = 1
	cx = 0
	hI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hI {
		d = cx
		e = cw
		goto a
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hJ
	if hJ != 0 {
		d = cx
		e = cw
		goto a
	}
	hK = cx
	hL = cw
	goto r
aV:
	bP = c4
	bp = -76
aW:
	c6 = m.G1
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(c6+352864+bp+76))))
	c8 = m.Env.PyBytes_FromStringAndSize(m, aI+bP, c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c6+807844+bp+1016))) = c8
	if c8 != 0 {
		goto aX
	}
	bQ = 1
	bR = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c9 {
		d = bR
		e = bQ
		goto a
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = da
	if da == 0 {
		hK = bR
		hL = bQ
		goto r
	}
	d = bR
	e = bQ
	goto a
aR:
	ie = m.G1
	*(*int32)(unsafe.Add(a, uint32(ie+807844+bm+260))) = bo
	c4 = bN + c0
	c5 = bO + 1
	if c5 != 170 {
		bN = c4
		bm = bm + 4
		bO = c5
		goto aQ
	}
	goto aV
aY:
	dc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dc {
		goto s
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dd
	if dd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	bS = 260
aZ:
	de = 1
	ig = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ig+807844+bS)))
	ii = m.Env.PyObject_Hash(m, ih)
	a = m.M
	if ii == -1 {
		hM = de
		goto aS
	}
	df = bS + 4
	if df != 1016 {
		bS = df
		goto aZ
	}
	aK = 0
	ij = m.G1
	dg = m.Env.PyLong_FromLong(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[451]))) = dg
	if dg == aK {
		d = aK
		e = de
		goto a
	}
	bT = 1
	ik = m.G1
	dh = m.Env.PyLong_FromLong(m, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[452]))) = dh
	if dh == 0 {
		d = aK
		e = bT
		goto a
	}
	il = m.G1
	di = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[453]))) = di
	if di == 0 {
		d = aK
		e = bT
		goto a
	}
	im = m.G8
	*(*int32)(unsafe.Add(a, uint32(f))) = im
	dj = 1
	aL = m.Env.PyTuple_Pack(m, dj, f)
	a = m.M
	if aL == 0 {
		goto a0
	}
	dk = m.G1
	dl = Fn4319(m, 0, dk+681456, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[454]))) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dm {
		bU = dl
		goto a1
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dn
	if dn != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
a2:
	in = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[454])))
	bU = io
a1:
	if bU != 0 {
		do = bU
		goto t
	}
a0:
	ip = m.Env.PyErr_Occurred(m)
	a = m.M
	if ip == 0 {
		goto a3
	}
	d = dj
	e = 1
	goto a
aX:
	db = bp + 4
	if db != 0 {
		bP = bP + c7
		bp = db
		goto aW
	}
	goto aY
t:
	dp = m.G1
	dq = 0
	dr = Fn4319(m, do, dp+681544, dq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[455]))) = dr
	if dr == dq {
		goto a4
	}
	ds = m.G1
	dt = 0
	du = Fn4319(m, dt, ds+681564, dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[456]))) = du
	if du != 0 {
		goto a5
	}
a4:
	is = m.Env.PyErr_Occurred(m)
	a = m.M
	if is != 0 {
		goto d
	}
a5:
	it = m.Env.PyErr_Occurred(m)
	a = m.M
	if it != 0 {
		goto d
	}
	dv = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if dv == 0 {
		goto i
	}
	iu = m.G1
	aM = m.Env.PyUnicode_FromStringAndSize(m, iu+89535, int32(9))
	a = m.M
	if aM == 0 {
		goto i
	}
	aN = m.Env.PyObject_GetItem(m, dv, aM)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dw {
		goto u
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dx
	if dx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
u:
	if aN == 0 {
		goto i
	}
	dy = m.Env.PyObject_IsTrue(m, aN)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dz {
		goto v
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dA
	if dA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
v:
	if dy == -1 {
		goto i
	}
	iv = m.G1
	*(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[457]))) = dy
a6:
	iy = m.Env.PyErr_Occurred(m)
	a = m.M
	if iy != 0 {
		goto d
	}
	iz = m.Env.PyErr_Occurred(m)
	a = m.M
	if iz != 0 {
		goto d
	}
	iA = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[458])))
	if iB == 0 {
		goto a7
	}
	bV = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[444])))
	iD = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[459])))
	iE = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[460])))
	iF = m.Env.PyObject_SetAttr(m, iC, iD, iE)
	a = m.M
	if iF < 0 {
		goto d
	}
a7:
	bW = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bW == 0 {
		goto d
	}
	iG = m.G1
	iH = m.Env.PyDict_GetItemString(m, bW, iG+19397)
	a = m.M
	if iH != 0 {
		goto a8
	}
	dC = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[444])))
	iJ = m.Env.PyDict_SetItemString(m, bW, dC+19397, iI)
	a = m.M
	if iJ < 0 {
		goto d
	}
a8:
	iK = Fn4320(m)
	a = m.M
	if iK < 0 {
		goto d
	}
	iL = Fn4321(m)
	a = m.M
	if iL < 0 {
		goto d
	}
	iM = Fn4322(m)
	a = m.M
	if iM < 0 {
		goto d
	}
	iN = Fn4323(m)
	a = m.M
	if iN < 0 {
		goto d
	}
	iO = Fn4324(m)
	a = m.M
	if iO < 0 {
		goto d
	}
	iP = Fn4325(m)
	a = m.M
	if iP < 0 {
		goto d
	}
	iQ = Fn4326(m)
	a = m.M
	if iQ < 0 {
		goto d
	}
	iR = Fn4327(m)
	a = m.M
	if iR < 0 {
		goto d
	}
	iS = Fn4328(m)
	a = m.M
	if iS < 0 {
		goto d
	}
	iT = Fn4329(m)
	a = m.M
	if iT < 0 {
		goto d
	}
	iU = Fn4330(m)
	a = m.M
	if iU < 0 {
		goto d
	}
	iV = Fn4331(m)
	a = m.M
	if iV < 0 {
		goto d
	}
	bX = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[445])))
	iX = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[461])))
	iY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[462])))
	iZ = m.Env.PyDict_SetItem(m, iW, iX, iY)
	a = m.M
	if iZ < 0 {
		goto d
	}
	aO = 1
	i0 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[463])))
	bq = 0
	az = Fn4332(m, i1, bq, bq, bq, bq)
	a = m.M
	if az != 0 {
		goto a9
	}
	d = aO
	e = 3
	goto a
a3:
	iq = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[454])))
	do = ir
	goto t
d:
	hH = 1
	d = hH
	e = hH
	goto a
i:
	dB = 1
	iw = m.G1
	*(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[457]))) = dB
	ix = m.Env.PyErr_Occurred(m)
	a = m.M
	if ix == 0 {
		goto a6
	}
	d = dB
	e = 1
	goto a
a9:
	bY = 0
	dD = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[445])))
	i3 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[463])))
	i4 = m.Env.PyDict_SetItem(m, i2, i3, az)
	a = m.M
	if bY <= i4 {
		goto ba
	}
	q = 3
	r = az
	s = bY
c:
	hw = 0
	ap = q
	aq = r
	ar = s
	as = hw
	at = hw
g:
	j = ap
	i = aq
	k = ar
	l = as
	n = at
	o = 0
b:
	hx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hx {
		goto w
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hy
	if hy != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	if k == 0 {
		au = j
		av = l
		aw = n
		ax = o
		goto j
	}
	bc = j
	bd = k
	be = l
	bf = n
	bg = o
x:
	hz = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < hz {
		au = bc
		av = be
		aw = bf
		ax = bg
		goto j
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = hA
	if hA != 0 {
		au = bc
		av = be
		aw = bf
		ax = bg
		goto j
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	au = bc
	av = be
	aw = bf
	ax = bg
j:
	if av == 0 {
		goto k
	}
	hB = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hB {
		goto k
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hC
	if hC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
k:
	if aw == 0 {
		goto l
	}
	hD = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hD {
		goto l
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hE
	if hE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
l:
	if ax == 0 {
		d = aO
		e = au
		goto a
	}
	hF = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hF {
		d = aO
		e = au
		goto a
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hG
	if hG != 0 {
		d = aO
		e = au
		goto a
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	d = aO
	e = au
	goto a
ba:
	dE = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dE {
		goto y
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dF
	if dF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
y:
	bZ = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[464])))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = i5
	i6 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[465])))
	dG = 1
	i7 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[466])))
	ae = Fn4332(m, i6, f+48, dG, i7, dG)
	a = m.M
	if ae == 0 {
		d = 1
		e = 5
		goto a
	}
	dH = 5
	i8 = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[464])))
	aA = Fn4333(m, ae, dI)
	a = m.M
	if aA == 0 {
		q = dH
		r = ae
		s = bY
		goto c
	}
	dJ = 0
	i9 = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[445])))
	jb = m.Env.PyDict_SetItem(m, ja, dI, aA)
	a = m.M
	if !(dJ <= jb) {
		ap = dH
		aq = ae
		ar = aA
		as = dJ
		at = 0
		goto g
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dK {
		goto z
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dL
	if dL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
z:
	dM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dM {
		goto A
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dN
	if dN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
A:
	b0 = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[467])))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[465])))
	dO = 1
	je = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[466])))
	af = Fn4332(m, jd, f+48, dO, je, dO)
	a = m.M
	if af == 0 {
		d = 1
		e = 6
		goto a
	}
	dP = 6
	jf = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[467])))
	aB = Fn4333(m, af, dQ)
	a = m.M
	if aB == 0 {
		ba = dP
		bb = af
		goto h
	}
	dR = 0
	jg = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[445])))
	ji = m.Env.PyDict_SetItem(m, jh, dQ, aB)
	a = m.M
	if ji < dR {
		u = dP
		v = af
		w = aB
		x = dR
		goto e
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dS {
		goto B
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dT
	if dT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
B:
	dU = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dU {
		goto C
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dV
	if dV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
C:
	b1 = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[468])))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = jj
	jk = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[465])))
	dW = 1
	jl = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[466])))
	ag = Fn4332(m, jk, f+48, dW, jl, dW)
	a = m.M
	if ag != 0 {
		goto bb
	}
	d = 1
	e = 7
	goto a
h:
	q = ba
	r = bb
	s = 0
	goto c
e:
	ap = u
	aq = v
	ar = w
	as = x
	at = 0
	goto g
bb:
	dX = 7
	jm = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[468])))
	aC = Fn4333(m, ag, dY)
	a = m.M
	if aC == 0 {
		ba = dX
		bb = ag
		goto h
	}
	dZ = 0
	jn = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[445])))
	jp = m.Env.PyDict_SetItem(m, jo, dY, aC)
	a = m.M
	if jp < dZ {
		u = dX
		v = ag
		w = aC
		x = dZ
		goto e
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < d0 {
		goto D
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = d1
	if d1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
D:
	d2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < d2 {
		goto E
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = d3
	if d3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
E:
	b2 = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[469])))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = jq
	jr = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[465])))
	d4 = 1
	js = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[466])))
	ah = Fn4332(m, jr, f+48, d4, js, d4)
	a = m.M
	if ah == 0 {
		d = 1
		e = 8
		goto a
	}
	d5 = 8
	jt = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[469])))
	aD = Fn4333(m, ah, d6)
	a = m.M
	if aD == 0 {
		ba = d5
		bb = ah
		goto h
	}
	d7 = 0
	ju = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[445])))
	jw = m.Env.PyDict_SetItem(m, jv, d6, aD)
	a = m.M
	if jw < d7 {
		u = d5
		v = ah
		w = aD
		x = d7
		goto e
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < d8 {
		goto F
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = d9
	if d9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
F:
	ea = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ea {
		goto G
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eb
	if eb != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
G:
	b3 = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[471])))
	ec = 1
	jz = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[472])))
	ai = Fn4332(m, jy, f+48, ec, jz, ec)
	a = m.M
	if ai == 0 {
		d = 1
		e = 9
		goto a
	}
	ed = 9
	jA = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[470])))
	aE = Fn4333(m, ai, ee)
	a = m.M
	if aE == 0 {
		ba = ed
		bb = ai
		goto h
	}
	ef = 0
	jB = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[445])))
	jD = m.Env.PyDict_SetItem(m, jC, ee, aE)
	a = m.M
	if jD < ef {
		u = ed
		v = ai
		w = aE
		x = ef
		goto e
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eg {
		goto H
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eh
	if eh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
H:
	ei = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ei {
		goto I
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ej
	if ej != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
I:
	jE = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[463])))
	E = Fn4334(m, jF)
	a = m.M
	if E == 0 {
		d = 1
		e = 12
		goto a
	}
	jG = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[473])))
	jH = *(*int32)(unsafe.Add(a, uint32(E)+4))
	el = *(*int32)(unsafe.Add(a, uint32(jH)+72))
	if el == 0 {
		goto bc
	}
	jI = m.T0[el].(func(*base.Module, int32, int32) int32)(m, E, ek)
	a = m.M
	aj = jI
bd:
	if aj != 0 {
		goto be
	}
	q = 12
	r = E
	s = 0
	goto c
bc:
	jJ = m.Env.PyObject_GetAttr(m, E, ek)
	a = m.M
	aj = jJ
	goto bd
be:
	em = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < em {
		goto J
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = en
	if en != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
J:
	b4 = 0
	eo = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[445])))
	jL = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[473])))
	jM = m.Env.PyDict_SetItem(m, jK, jL, aj)
	a = m.M
	if b4 <= jM {
		goto bf
	}
	bx = 12
	by = aj
	bz = b4
m:
	hv = 0
	bc = bx
	bd = by
	be = bz
	bf = hv
	bg = hv
	goto x
bf:
	ep = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ep {
		goto K
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eq
	if eq != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
K:
	jN = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[463])))
	F = Fn4334(m, jO)
	a = m.M
	if F == 0 {
		d = 1
		e = 13
		goto a
	}
	jP = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[474])))
	jQ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	es = *(*int32)(unsafe.Add(a, uint32(jQ)+72))
	if es == 0 {
		goto bg
	}
	jR = m.T0[es].(func(*base.Module, int32, int32) int32)(m, F, er)
	a = m.M
	ak = jR
bh:
	if ak != 0 {
		goto bi
	}
	bx = 13
	by = F
	bz = b4
	goto m
bg:
	jS = m.Env.PyObject_GetAttr(m, F, er)
	a = m.M
	ak = jS
	goto bh
bi:
	et = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < et {
		goto L
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eu
	if eu != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
L:
	b5 = 0
	ev = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[445])))
	jU = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[474])))
	jV = m.Env.PyDict_SetItem(m, jT, jU, ak)
	a = m.M
	if !(b5 <= jV) {
		q = 13
		r = ak
		s = b5
		goto c
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ew {
		goto M
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ex
	if ex != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
M:
	jW = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[463])))
	G = Fn4334(m, jX)
	a = m.M
	if G == 0 {
		d = 1
		e = 14
		goto a
	}
	jY = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[475])))
	jZ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(jZ)+72))
	if ez == 0 {
		goto bj
	}
	j0 = m.T0[ez].(func(*base.Module, int32, int32) int32)(m, G, ey)
	a = m.M
	al = j0
bk:
	if al != 0 {
		goto bl
	}
	q = 14
	r = G
	s = b5
	goto c
bj:
	j1 = m.Env.PyObject_GetAttr(m, G, ey)
	a = m.M
	al = j1
	goto bk
bl:
	eA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eA {
		goto N
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eB
	if eB != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
N:
	b6 = 0
	eC = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[445])))
	j3 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[475])))
	j4 = m.Env.PyDict_SetItem(m, j2, j3, al)
	a = m.M
	if !(b6 <= j4) {
		bx = 14
		by = al
		bz = b6
		goto m
	}
	eD = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eD {
		goto O
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eE
	if eE != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
O:
	j5 = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[468])))
	H = Fn4334(m, j6)
	a = m.M
	if H == 0 {
		d = 1
		e = 17
		goto a
	}
	j7 = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[476])))
	j8 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(j8)+72))
	if eG == 0 {
		goto bm
	}
	j9 = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, H, eF)
	a = m.M
	B = j9
bn:
	if B != 0 {
		goto bo
	}
	bx = 17
	by = H
	bz = b6
	goto m
bm:
	ka = m.Env.PyObject_GetAttr(m, H, eF)
	a = m.M
	B = ka
	goto bn
bo:
	eH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eH {
		goto P
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eI
	if eI != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
P:
	eJ = 18
	b7 = 0
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[467])))
	I = Fn4334(m, kc)
	a = m.M
	if I == 0 {
		eK = 0
		ap = eJ
		aq = B
		ar = eK
		as = eK
		at = b7
		goto g
	}
	kd = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[477])))
	ke = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(ke)+72))
	if eM == 0 {
		goto bp
	}
	kf = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, I, eL)
	a = m.M
	am = kf
bq:
	if am != 0 {
		goto br
	}
	ap = eJ
	aq = B
	ar = I
	as = 0
	at = b7
	goto g
bp:
	kg = m.Env.PyObject_GetAttr(m, I, eL)
	a = m.M
	am = kg
	goto bq
br:
	eN = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eN {
		goto Q
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eO
	if eO != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = am
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = B
	t = m.Env.PyTuple_FromArray(m, f+48, int32(2))
	a = m.M
	if t == 0 {
		ap = 17
		aq = B
		ar = 0
		as = am
		at = b7
		goto g
	}
	eP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eP {
		goto R
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eQ
	if eQ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
R:
	eR = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eR {
		goto S
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eS
	if eS != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
S:
	eT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eT {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = eT + 1
bs:
	g = Fn4335(m, t)
	a = m.M
	if g == 0 {
		eU = 0
		bc = 17
		bd = t
		be = t
		bf = eU
		bg = eU
		goto x
	}
	eV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eV {
		goto T
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eW
	if eW != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
T:
	aF = 17
	eX = 0
	h = Fn4336(m, g)
	a = m.M
	if h == 0 {
		eY = 0
		j = aF
		i = g
		k = t
		l = eY
		n = eY
		o = eX
		goto b
	}
	b8 = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[478])))
	kh = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[479])))
	ki = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[480])))
	c = Fn4337(m, h, g, eZ, eZ, kh, ki)
	a = m.M
	if c == 0 {
		j = aF
		i = g
		k = t
		l = h
		n = 0
		o = eX
		goto b
	}
	if g == t {
		goto bt
	}
	e0 = 0
	kj = m.G1
	kk = m.Env.PyDict_SetItemString(m, c, kj+83216, t)
	a = m.M
	if kk < e0 {
		j = aF
		i = g
		k = t
		l = h
		n = c
		o = e0
		goto b
	}
bt:
	e1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < e1 {
		goto U
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = e2
	if e2 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
U:
	e3 = 0
	p = m.Env.PyList_New(m, e3)
	a = m.M
	if p == 0 {
		j = aF
		i = g
		k = 0
		l = h
		n = c
		o = e3
		goto b
	}
	b9 = 0
	aP = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[481])))
	km = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[479])))
	kn = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[445])))
	ko = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[482])))
	C = Fn4338(m, aP+681120, b9, kl, b9, km, kn, ko)
	a = m.M
	if C == 0 {
		j = 21
		i = g
		k = p
		l = h
		n = c
		o = b9
		goto b
	}
	kp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	kq = m.Env.PyList_Append(m, p, C)
	a = m.M
	kr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ks = m.G9
	kt = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[483])))
	if kr != ks {
		goto bu
	}
	ku = m.Env.PyDict_SetItem(m, c, e4, C)
	a = m.M
	e5 = ku
bv:
	if 0 <= e5 {
		goto bw
	}
	j = 21
	i = g
	k = p
	l = h
	n = c
	o = C
	goto b
bu:
	kv = m.Env.PyObject_SetItem(m, c, e4, C)
	a = m.M
	e5 = kv
	goto bv
bw:
	e6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < e6 {
		goto V
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = e7
	if e7 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
V:
	ca = 0
	aQ = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[484])))
	kx = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[479])))
	ky = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[445])))
	kz = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[485])))
	J = Fn4338(m, aQ+681136, ca, kw, ca, kx, ky, kz)
	a = m.M
	if J == 0 {
		j = 30
		i = g
		k = p
		l = h
		n = c
		o = ca
		goto b
	}
	kA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	kB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kC = m.G9
	kD = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[486])))
	if kB != kC {
		goto bx
	}
	kE = m.Env.PyDict_SetItem(m, c, e8, J)
	a = m.M
	e9 = kE
by:
	if 0 <= e9 {
		goto bz
	}
	j = 30
	i = g
	k = p
	l = h
	n = c
	o = J
	goto b
bx:
	kF = m.Env.PyObject_SetItem(m, c, e8, J)
	a = m.M
	e9 = kF
	goto by
bz:
	fa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fa {
		goto W
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fb
	if fb != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
W:
	cb = 0
	aR = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[487])))
	kH = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[479])))
	kI = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[445])))
	kJ = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[488])))
	K = Fn4338(m, aR+681152, cb, kG, cb, kH, kI, kJ)
	a = m.M
	if K == 0 {
		j = 40
		i = g
		k = p
		l = h
		n = c
		o = cb
		goto b
	}
	kK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	kL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kM = m.G9
	kN = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[489])))
	if kL != kM {
		goto bA
	}
	kO = m.Env.PyDict_SetItem(m, c, fc, K)
	a = m.M
	fd = kO
bB:
	if 0 <= fd {
		goto bC
	}
	j = 40
	i = g
	k = p
	l = h
	n = c
	o = K
	goto b
bA:
	kP = m.Env.PyObject_SetItem(m, c, fc, K)
	a = m.M
	fd = kP
	goto bB
bC:
	fe = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fe {
		goto X
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ff
	if ff != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
X:
	cc = 0
	aS = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[490])))
	kR = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[479])))
	kS = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[445])))
	kT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[491])))
	L = Fn4338(m, aS+681168, cc, kQ, cc, kR, kS, kT)
	a = m.M
	if L == 0 {
		j = 64
		i = g
		k = p
		l = h
		n = c
		o = cc
		goto b
	}
	kU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	kV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kW = m.G9
	kX = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[492])))
	if kV != kW {
		goto bD
	}
	kY = m.Env.PyDict_SetItem(m, c, fg, L)
	a = m.M
	fh = kY
bE:
	if 0 <= fh {
		goto bF
	}
	j = 64
	i = g
	k = p
	l = h
	n = c
	o = L
	goto b
bD:
	kZ = m.Env.PyObject_SetItem(m, c, fg, L)
	a = m.M
	fh = kZ
	goto bE
bF:
	fi = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fi {
		goto Y
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fj
	if fj != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Y:
	cd = 0
	aT = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[493])))
	k1 = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[479])))
	k2 = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[445])))
	k3 = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[494])))
	N = Fn4338(m, aT+681184, cd, k0, cd, k1, k2, k3)
	a = m.M
	if N == 0 {
		j = 74
		i = g
		k = p
		l = h
		n = c
		o = cd
		goto b
	}
	k4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	k5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k6 = m.G9
	k7 = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[495])))
	if k5 != k6 {
		goto bG
	}
	k8 = m.Env.PyDict_SetItem(m, c, fk, N)
	a = m.M
	fl = k8
bH:
	if 0 <= fl {
		goto bI
	}
	j = 74
	i = g
	k = p
	l = h
	n = c
	o = N
	goto b
bG:
	k9 = m.Env.PyObject_SetItem(m, c, fk, N)
	a = m.M
	fl = k9
	goto bH
bI:
	fm = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fm {
		goto Z
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fn
	if fn != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
Z:
	ce = 0
	aU = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[496])))
	lb = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[479])))
	lc = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[445])))
	ld = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[497])))
	O = Fn4338(m, aU+681200, ce, la, ce, lb, lc, ld)
	a = m.M
	if O == 0 {
		j = 104
		i = g
		k = p
		l = h
		n = c
		o = ce
		goto b
	}
	le = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	lf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lg = m.G9
	lh = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[498])))
	if lf != lg {
		goto bJ
	}
	li = m.Env.PyDict_SetItem(m, c, fo, O)
	a = m.M
	fp = li
bK:
	if 0 <= fp {
		goto bL
	}
	j = 104
	i = g
	k = p
	l = h
	n = c
	o = O
	goto b
bJ:
	lj = m.Env.PyObject_SetItem(m, c, fo, O)
	a = m.M
	fp = lj
	goto bK
bL:
	fq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fq {
		goto aa
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fr
	if fr != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aa:
	cf = 0
	aV = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[499])))
	ll = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[479])))
	lm = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[445])))
	ln = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[500])))
	P = Fn4338(m, aV+681216, cf, lk, cf, ll, lm, ln)
	a = m.M
	if P == 0 {
		j = 108
		i = g
		k = p
		l = h
		n = c
		o = cf
		goto b
	}
	lo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	lp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lq = m.G9
	lr = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[501])))
	if lp != lq {
		goto bM
	}
	ls = m.Env.PyDict_SetItem(m, c, fs, P)
	a = m.M
	ft = ls
bN:
	if 0 <= ft {
		goto bO
	}
	j = 108
	i = g
	k = p
	l = h
	n = c
	o = P
	goto b
bM:
	lt = m.Env.PyObject_SetItem(m, c, fs, P)
	a = m.M
	ft = lt
	goto bN
bO:
	fu = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fu {
		goto ab
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fv
	if fv != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ab:
	cg = 0
	aW = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[502])))
	lv = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[479])))
	lw = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[445])))
	lx = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[503])))
	Q = Fn4338(m, aW+681232, cg, lu, cg, lv, lw, lx)
	a = m.M
	if Q == 0 {
		j = 113
		i = g
		k = p
		l = h
		n = c
		o = cg
		goto b
	}
	ly = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	lz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lA = m.G9
	lB = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[504])))
	if lz != lA {
		goto bP
	}
	lC = m.Env.PyDict_SetItem(m, c, fw, Q)
	a = m.M
	fx = lC
bQ:
	if 0 <= fx {
		goto bR
	}
	j = 113
	i = g
	k = p
	l = h
	n = c
	o = Q
	goto b
bP:
	lD = m.Env.PyObject_SetItem(m, c, fw, Q)
	a = m.M
	fx = lD
	goto bQ
bR:
	fy = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fy {
		goto ac
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fz
	if fz != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ac:
	lE = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[478])))
	R = Fn4339(m, h, lF, g, c)
	a = m.M
	if R == 0 {
		ap = aF
		aq = g
		ar = p
		as = h
		at = c
		goto g
	}
	lG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	Fn4340(m, p, R)
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fA {
		goto ad
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fB
	if fB != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ad:
	fC = 0
	fD = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[445])))
	lI = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[478])))
	lJ = m.Env.PyDict_SetItem(m, lH, lI, R)
	a = m.M
	if lJ < fC {
		j = aF
		i = g
		k = fC
		l = h
		n = c
		o = R
		goto b
	}
	fE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fE {
		goto ae
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fF
	if fF != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ae:
	fG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fG {
		goto af
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fH
	if fH != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	fI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fI {
		goto ag
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fJ
	if fJ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ag:
	fK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fK {
		goto ah
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fL
	if fL != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ah:
	ch = 0
	ci = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[448])))
	fM = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[505])))
	lL = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[479])))
	b = Fn4337(m, ch, lK, fM, fM, lL, ch)
	a = m.M
	if b == 0 {
		d = 1
		e = 118
		goto a
	}
	fN = 119
	aX = m.G1
	cj = 0
	lM = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[506])))
	lN = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[479])))
	lO = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[445])))
	lP = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[507])))
	S = Fn4338(m, aX+681248, cj, lM, cj, lN, lO, lP)
	a = m.M
	if S == cj {
		q = fN
		r = b
		s = ch
		goto c
	}
	lQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	lR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lS = m.G9
	lT = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[483])))
	if lR != lS {
		goto bS
	}
	lU = m.Env.PyDict_SetItem(m, b, fO, S)
	a = m.M
	fP = lU
bT:
	fQ = 0
	if fP < fQ {
		u = fN
		v = b
		w = fQ
		x = S
		goto e
	}
	fR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fR {
		goto ai
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fS
	if fS != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ai:
	fT = 128
	br = 0
	aY = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[508])))
	lX = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[479])))
	lY = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[445])))
	lZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[509])))
	T = Fn4338(m, aY+681264, br, lW, br, lX, lY, lZ)
	a = m.M
	if T == br {
		q = fT
		r = b
		s = br
		goto c
	}
	l1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	l2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l3 = m.G9
	l4 = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[486])))
	if l2 != l3 {
		goto bU
	}
	l5 = m.Env.PyDict_SetItem(m, b, fU, T)
	a = m.M
	fV = l5
bV:
	fW = 0
	if fV < fW {
		u = fT
		v = b
		w = fW
		x = T
		goto e
	}
	fX = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fX {
		goto aj
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fY
	if fY != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aj:
	ck = 131
	bs = 0
	aZ = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[510])))
	l8 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[479])))
	l9 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[445])))
	ma = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[511])))
	aG = Fn4338(m, aZ+681280, bs, l7, bs, l8, l9, ma)
	a = m.M
	if aG == bs {
		q = ck
		r = b
		s = bs
		goto c
	}
	mb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = aG
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = cl
	mc = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[512])))
	an = Fn4341(m, md, f+52, -2147483647, cl)
	a = m.M
	fZ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fZ {
		goto ak
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = f0
	if f0 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ak:
	if an == 0 {
		q = ck
		r = b
		s = cl
		goto c
	}
	me = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mf = m.G9
	mg = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[513])))
	if me != mf {
		goto bW
	}
	mh = m.Env.PyDict_SetItem(m, b, f1, an)
	a = m.M
	f2 = mh
bX:
	f3 = 0
	if f2 < f3 {
		u = ck
		v = b
		w = f3
		x = an
		goto e
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < f4 {
		goto al
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = f5
	if f5 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
al:
	f6 = 135
	cm = 0
	a0 = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[514])))
	mk = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[479])))
	ml = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[445])))
	mm = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[515])))
	U = Fn4338(m, a0+681296, 8, mj, cm, mk, ml, mm)
	a = m.M
	if U == cm {
		q = f6
		r = b
		s = cm
		goto c
	}
	mn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	mo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mp = m.G9
	mq = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[516])))
	if mo != mp {
		goto bY
	}
	mr = m.Env.PyDict_SetItem(m, b, f7, U)
	a = m.M
	f8 = mr
bZ:
	f9 = 0
	if f8 < f9 {
		u = f6
		v = b
		w = f9
		x = U
		goto e
	}
	ga = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ga {
		goto am
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gb
	if gb != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
am:
	gc = 139
	bt = 0
	a1 = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[517])))
	mu = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[479])))
	mv = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[445])))
	mw = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[518])))
	V = Fn4338(m, a1+681312, bt, mt, bt, mu, mv, mw)
	a = m.M
	if V == bt {
		q = gc
		r = b
		s = bt
		goto c
	}
	mx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	my = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mz = m.G9
	mA = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[519])))
	if my != mz {
		goto b0
	}
	mB = m.Env.PyDict_SetItem(m, b, gd, V)
	a = m.M
	ge = mB
b1:
	gf = 0
	if ge < gf {
		u = gc
		v = b
		w = gf
		x = V
		goto e
	}
	gg = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gg {
		goto an
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gh
	if gh != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
an:
	gi = 142
	bu = 0
	a2 = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[520])))
	mE = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[479])))
	mF = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[445])))
	mG = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[521])))
	W = Fn4338(m, a2+681328, bu, mD, bu, mE, mF, mG)
	a = m.M
	if W == bu {
		q = gi
		r = b
		s = bu
		goto c
	}
	mH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	mI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mJ = m.G9
	mK = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[522])))
	if mI != mJ {
		goto b2
	}
	mL = m.Env.PyDict_SetItem(m, b, gj, W)
	a = m.M
	gk = mL
b3:
	gl = 0
	if gk < gl {
		u = gi
		v = b
		w = gl
		x = W
		goto e
	}
	gm = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gm {
		goto ao
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gn
	if gn != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ao:
	gp = 145
	bv = 0
	a3 = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[523])))
	mO = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[479])))
	mP = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[445])))
	mQ = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[524])))
	X = Fn4338(m, a3+681344, bv, mN, bv, mO, mP, mQ)
	a = m.M
	if X == bv {
		q = gp
		r = b
		s = bv
		goto c
	}
	mR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	mS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mT = m.G9
	mU = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[525])))
	if mS != mT {
		goto b4
	}
	mV = m.Env.PyDict_SetItem(m, b, gq, X)
	a = m.M
	gr = mV
b5:
	gs = 0
	if gr < gs {
		u = gp
		v = b
		w = gs
		x = X
		goto e
	}
	gt = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gt {
		goto ap
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gu
	if gu != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ap:
	gv = 148
	cn = 0
	a4 = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[526])))
	mY = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[479])))
	mZ = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[445])))
	m0 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[527])))
	Y = Fn4338(m, a4+681360, 8, mX, cn, mY, mZ, m0)
	a = m.M
	if Y == cn {
		q = gv
		r = b
		s = cn
		goto c
	}
	m1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	m2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m3 = m.G9
	m4 = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[528])))
	if m2 != m3 {
		goto b6
	}
	m5 = m.Env.PyDict_SetItem(m, b, gw, Y)
	a = m.M
	gx = m5
b7:
	gy = 0
	if gx < gy {
		u = gv
		v = b
		w = gy
		x = Y
		goto e
	}
	gz = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gz {
		goto aq
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gA
	if gA != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aq:
	gB = 168
	co = 0
	a5 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[529])))
	m8 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[479])))
	m9 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[445])))
	na = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[530])))
	Z = Fn4338(m, a5+681376, 8, m7, co, m8, m9, na)
	a = m.M
	if Z == co {
		q = gB
		r = b
		s = co
		goto c
	}
	nb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	nc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nd = m.G9
	ne = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[531])))
	if nc != nd {
		goto b8
	}
	nf = m.Env.PyDict_SetItem(m, b, gC, Z)
	a = m.M
	gD = nf
b9:
	gE = 0
	if gD < gE {
		u = gB
		v = b
		w = gE
		x = Z
		goto e
	}
	gF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gF {
		goto ar
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gG
	if gG != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ar:
	gH = 171
	cp = 0
	a6 = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[532])))
	ni = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[479])))
	nj = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[445])))
	nk = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[533])))
	aa = Fn4338(m, a6+681392, 8, nh, cp, ni, nj, nk)
	a = m.M
	if aa == cp {
		q = gH
		r = b
		s = cp
		goto c
	}
	nl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	nm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nn = m.G9
	no = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[534])))
	if nm != nn {
		goto ca
	}
	np = m.Env.PyDict_SetItem(m, b, gI, aa)
	a = m.M
	gJ = np
cb:
	gK = 0
	if gJ < gK {
		u = gH
		v = b
		w = gK
		x = aa
		goto e
	}
	gL = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gL {
		goto as
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gM
	if gM != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
as:
	gN = 188
	cq = 0
	a7 = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[535])))
	ns = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[479])))
	nt = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[445])))
	nu = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[536])))
	D = Fn4338(m, a7+681408, 8, nr, cq, ns, nt, nu)
	a = m.M
	if D == cq {
		q = gN
		r = b
		s = cq
		goto c
	}
	nv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	nw = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[537])))
	*(*int32)(unsafe.Add(a, uint32(D)+64)) = cr
	gO = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < gO {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = gO + 1
cc:
	nx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ny = m.G9
	nz = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[538])))
	if nx != ny {
		goto cd
	}
	nA = m.Env.PyDict_SetItem(m, b, gP, D)
	a = m.M
	gQ = nA
ce:
	gR = 0
	if gQ < gR {
		u = gN
		v = b
		w = gR
		x = D
		goto e
	}
	gS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gS {
		goto at
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gT
	if gT != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
at:
	gU = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[448])))
	nD = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[505])))
	gV = 118
	nE = m.G8
	ao = Fn4339(m, nE, nD, nC, b)
	a = m.M
	if ao == 0 {
		ba = gV
		bb = b
		goto h
	}
	nF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	gW = 0
	gX = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[445])))
	nH = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[505])))
	nI = m.Env.PyDict_SetItem(m, nG, nH, ao)
	a = m.M
	if nI < gW {
		u = gV
		v = b
		w = gW
		x = ao
		goto e
	}
	gY = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gY {
		goto au
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gZ
	if gZ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
au:
	g0 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g0 {
		goto av
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g1
	if g1 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
av:
	cs = 0
	a8 = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[539])))
	nK = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[479])))
	nL = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[445])))
	nM = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[540])))
	A = Fn4338(m, a8+681424, 8, nJ, cs, nK, nL, nM)
	a = m.M
	if A != 0 {
		goto cf
	}
	d = 1
	e = 206
	goto a
bS:
	lV = m.Env.PyObject_SetItem(m, b, fO, S)
	a = m.M
	fP = lV
	goto bT
bU:
	l6 = m.Env.PyObject_SetItem(m, b, fU, T)
	a = m.M
	fV = l6
	goto bV
bW:
	mi = m.Env.PyObject_SetItem(m, b, f1, an)
	a = m.M
	f2 = mi
	goto bX
bY:
	ms = m.Env.PyObject_SetItem(m, b, f7, U)
	a = m.M
	f8 = ms
	goto bZ
b0:
	mC = m.Env.PyObject_SetItem(m, b, gd, V)
	a = m.M
	ge = mC
	goto b1
b2:
	mM = m.Env.PyObject_SetItem(m, b, gj, W)
	a = m.M
	gk = mM
	goto b3
b4:
	mW = m.Env.PyObject_SetItem(m, b, gq, X)
	a = m.M
	gr = mW
	goto b5
b6:
	m6 = m.Env.PyObject_SetItem(m, b, gw, Y)
	a = m.M
	gx = m6
	goto b7
b8:
	ng = m.Env.PyObject_SetItem(m, b, gC, Z)
	a = m.M
	gD = ng
	goto b9
ca:
	nq = m.Env.PyObject_SetItem(m, b, gI, aa)
	a = m.M
	gJ = nq
	goto cb
cd:
	nB = m.Env.PyObject_SetItem(m, b, gP, D)
	a = m.M
	gQ = nB
	goto ce
cf:
	nN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	nO = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[541])))
	g2 = 0
	g3 = m.Env.PyObject_CallObject(m, nP, g2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+56)) = g3
	g4 = 206
	if g3 == g2 {
		q = g4
		r = A
		s = cs
		goto c
	}
	nQ = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[468])))
	ab = Fn4334(m, nR)
	a = m.M
	if ab != 0 {
		goto cg
	}
	g7 = 0
ch:
	g8 = 0
	j = 207
	i = A
	k = cs
	l = g7
	n = g8
	o = g8
	goto b
ci:
	g9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < g9 {
		goto aw
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ha
	if ha != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aw:
	nW = *(*int32)(unsafe.Add(a, uint32(A)+56))
	*(*int32)(unsafe.Add(a, uint32(nW)+8)) = ct
	nX = m.G2
	*(*int32)(unsafe.Add(a, uint32(A)+72)) = nX + 2443
	hb = 0
	hc = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[445])))
	nZ = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[539])))
	n0 = m.Env.PyDict_SetItem(m, nY, nZ, A)
	a = m.M
	if n0 < hb {
		q = g4
		r = A
		s = hb
		goto c
	}
	hd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hd {
		goto ax
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = he
	if he != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ax:
	bw = 0
	a9 = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[542])))
	n2 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[479])))
	n3 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[445])))
	n4 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[543])))
	z = Fn4338(m, a9+681440, 8, n1, bw, n2, n3, n4)
	a = m.M
	if z != 0 {
		goto cj
	}
	d = 1
	e = 218
	goto a
cg:
	nS = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[544])))
	nT = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(nT)+72))
	if g6 == 0 {
		goto ck
	}
	nU = m.T0[g6].(func(*base.Module, int32, int32) int32)(m, ab, g5)
	a = m.M
	ct = nU
cl:
	if ct != 0 {
		goto ci
	}
	g7 = ab
	goto ch
ck:
	nV = m.Env.PyObject_GetAttr(m, ab, g5)
	a = m.M
	ct = nV
	goto cl
cj:
	n5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	n6 = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[541])))
	hf = 0
	hg = m.Env.PyObject_CallObject(m, n7, hf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+56)) = hg
	hh = 218
	if hg == hf {
		q = hh
		r = z
		s = bw
		goto c
	}
	n8 = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[468])))
	ac = Fn4334(m, n9)
	a = m.M
	if ac == 0 {
		cu = 0
		j = 219
		i = z
		k = bw
		l = cu
		n = cu
		o = cu
		goto b
	}
	oa = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[544])))
	ob = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(ob)+72))
	if hj == 0 {
		goto cm
	}
	oc = m.T0[hj].(func(*base.Module, int32, int32) int32)(m, ac, hi)
	a = m.M
	cv = oc
cn:
	if cv != 0 {
		goto co
	}
	hk = 0
	j = 219
	i = z
	k = bw
	l = hk
	n = hk
	o = ac
	goto b
cm:
	od = m.Env.PyObject_GetAttr(m, ac, hi)
	a = m.M
	cv = od
	goto cn
co:
	hl = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hl {
		goto ay
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hm
	if hm != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ay:
	oe = *(*int32)(unsafe.Add(a, uint32(z)+56))
	*(*int32)(unsafe.Add(a, uint32(oe)+8)) = cv
	of = m.G2
	*(*int32)(unsafe.Add(a, uint32(z)+72)) = of + 2444
	hn = 0
	ho = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[445])))
	oh = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[542])))
	oi = m.Env.PyDict_SetItem(m, og, oh, z)
	a = m.M
	if oi < hn {
		q = hh
		r = z
		s = hn
		goto c
	}
	hp = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hp {
		goto az
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hq
	if hq != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
az:
	aH = m.Env.PyDict_New(m)
	a = m.M
	if aH == 0 {
		goto d
	}
	hr = 0
	hs = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[445])))
	ok = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[545])))
	ol = m.Env.PyDict_SetItem(m, oj, ok, aH)
	a = m.M
	if !(hr <= ol) {
		q = 1
		r = aH
		s = hr
		goto c
	}
	ht = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ht {
		goto f
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hu
	if hu != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	goto f
aE:
	ot = m.Env.PyErr_Occurred(m)
	a = m.M
	if ot != 0 {
		goto f
	}
	ou = m.G1
	ov = m.G3
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	m.Env.PyErr_SetString(m, ow, ou+19392)
	a = m.M
	goto f
aG:
	hR = 0
	goto aH
}
func Fn9961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var jF, b, a1, jG, cy, cz, dR, cA, dS, cB, dT, cC, dU, cD, dV, cE int32
	var dW, cF, dX, cG, dY, cH, jH, jI, jJ, jK, cI, dZ, jL, jM, d0, jN int32
	var jO, jP, jQ, d1, jR, jS, d2, jT, bG, d3, a2, d4, jU, d5, jV, d6 int32
	var a3, jW, cJ, jX, cK, jY, cL, d7, cM, d8, cN, d9, cO, ea, cP, eb int32
	var cQ, ec, cR, ed, cS, ee, jZ, j0, cT, ef, j1, j2, eg, j3, j4, j5 int32
	var j6, eh, j7, j8, ei, j9, bH, ej, cU, ek, ka, el, kb, em, a4, kc int32
	var en, eo, kd, ke, kf, P, B, Q, a5, q, C, c, s, ep, kg, kh int32
	var ki, kj, kk, kl, eq, er, es, R, et, eu, ev, ew, ex, e, ey, ez int32
	var eA, cV, km, kn, w, eB, eC, ko, a6, kp, kq, cW, kr, ks, kt, eD int32
	var G, eE, ku, kv, kw, kx, ky, cX, eF, eG, eH, kz, a7, eI, eJ, kA int32
	var cY, eK, kB, kC, eL, kD, kE, eM, eN, eO, eP, f, eQ, kF, S, eR int32
	var kG, kH, D, eS, eT, eU, eV, eW, bI, kI, kJ, kK, kL, eX, eY, eZ int32
	var e0, e1, kM, kN, kO, kP, e2, e3, kQ, cZ, e4, kR, kS, a8, e5, e6 int32
	var e7, kT, T, e8, kU, kV, x, e9, fa, fb, fc, fd, bJ, fe, kW, kX int32
	var ff, fg, fh, fi, fj, bK, bL, bM, bN, bO, bP, kY, fk, fl, kZ, c0 int32
	var bQ, bR, bS, fm, g, bT, a9, fn, c1, j, k, l, d, z, k0, k1 int32
	var fo, k2, c2, fp, c3, fq, c4, fr, c5, fs, ft, k3, k4, k5, fu, fv int32
	var n, av, fw, k6, k7, fx, fy, bU, fz, k8, fA, c6, fB, fC, ba, k9 int32
	var la, lb, lc, fD, fE, fF, ld, le, lf, bV, fG, c7, fH, fI, fJ, c8 int32
	var bb, bc, fK, fL, y, fM, fN, lg, c9, U, bd, lh, li, fO, fP, fQ int32
	var fR, fS, h, o, fT, fU, fV, fW, lj, da, fX, lk, ll, H, fY, fZ int32
	var f0, f1, lm, ln, V, f2, f3, f4, f5, lo, lp, aw, f6, f7, f8, f9 int32
	var ga, gb, gc, gd, ge, lq, bW, lr, E, gf, gg, ls, lt, lu, gh, I int32
	var lv, lw, db, dc, gi, gj, gk, gl, be, gm, ax, gn, bX, gp, gq, gr int32
	var gs, gt, gu, gv, gw, lx, ly, lz, gx, J, lA, lB, dd, de, gy, gz int32
	var gA, gB, bf, gC, ay, gD, bY, gE, gF, gG, gH, gI, gJ, gK, i, lC int32
	var lD, lE, lF, gL, gM, gN, gO, gP, gQ, lG, df, lH, bg, gR, gS, lI int32
	var lJ, lK, gT, K, lL, gU, lM, gV, lN, lO, F, gW, gX, W, gY, gZ int32
	var g0, lP, g1, lQ, lR, dg, dh, g2, g3, g4, g5, az, g6, g7, bh, bZ int32
	var g8, g9, ha, hb, hc, hd, he, hf, hg, hh, di, hi, hj, hk, hl, hm int32
	var lS, hn, ho, lT, lU, lV, hp, hq, hr, hs, ht, hu, hv, X, bi, bj int32
	var bk, bl, bm, bn, bo, hw, hx, hy, lW, hz, lX, dj, lY, bp, hA, hB int32
	var lZ, l4, l5, hC, L, l6, l7, dk, dl, hD, hE, hF, hG, bq, aA, hH int32
	var hI, b0, hJ, hK, hL, hM, hN, hO, Y, l8, dm, l9, br, hP, hQ, ma int32
	var mb, mc, hR, N, md, hS, me, hT, mf, mg, A, bs, hU, hV, hW, mh int32
	var dn, mi, bt, hX, hY, mj, mk, ml, hZ, O, mm, mn, do, dp, h0, h1 int32
	var h2, h3, aB, h4, bu, h5, dq, h6, h7, h8, h9, aC, b1, ia, ib, mo int32
	var mp, dr, ds, ic, id, ie, ig, bv, aD, ih, ii, b2, ij, ik, il, im int32
	var in, io, ip, iq, aE, dt, du, dv, dw, dx, b3, ir, dy, t, p, u int32
	var v, is, mq, mr, aF, it, iu, iv, iw, ix, ms, mt, mu, mv, iy, iz int32
	var iA, mw, mx, b4, iB, iC, iD, iE, my, mz, iF, iG, iH, dz, dA, dB int32
	var dC, dD, dE, dF, dG, dH, iI, dI, dJ, dK, dL, dM, dN, dO, dP, b5 int32
	var iJ, iK, aG, aH, aI, aJ, aK, aL, aM, aN, iL, iM, Z, aa, ab, ac int32
	var ad, ae, af, bw, bx, by, bz, bA, bB, bC, iN, iO, ag, ah, ai, aj int32
	var ak, al, am, an, aO, aP, aQ, aR, aS, aT, aU, aV, iP, iQ, b6, b7 int32
	var b8, b9, ca, cb, cc, iR, cd, ce, cf, iS, iT, iU, iV, iW, ao, ap int32
	var aq, ar, as, at, au, iX, bD, aW, aX, r, aY, aZ, a0, iY, iZ, i0 int32
	var i1, i2, i3, i4, i5, i6, i7, cg, i8, i9, ch, ja, jb, ci, jc, jd int32
	var cj, je, jf, ck, jg, jh, cl, ji, jj, cm, jk, jl, cn, jm, jn, dQ int32
	var co, mA, mB, mC, cp, jo, jp, cq, jq, jr, cr, js, jt, cs, ju, jv int32
	var ct, jw, jx, cu, jy, jz, cv, jA, jB, cw, jC, jD, jE, bE, bF int32
	var cx, mD, mE, mF, mG int64
	_, _, _, _, _, _ = kc, kf, lc, lf, lV, mC
	jF = m.G0
	b = jF - 192
	m.G0 = b
	cx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cx
	a1 = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[546])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = jG
	mD = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[547])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[548])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[549])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[550])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = mG
	if l3 == 0 {
		goto ah
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cy < 0 {
		goto u
	}
	if cy == 0 {
		goto ah
	}
	switch l2 {
	case 0:
		goto ai
	case 1:
		goto aj
	case 2:
		goto ak
	case 3:
		goto al
	case 4:
		goto am
	case 5:
		goto an
	case 6:
		goto ao
	case 7:
		goto ap
	case 8:
		goto bF
	default:
	}
bG:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	a4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a4 + 44694
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a4 + 24710
	kc = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto bH
	}
	en = a4 + 5792
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = en
	if l2 < 3 {
		goto bJ
	}
	eo = 8
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eo
	kd = m.G10
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	kf = m.Env.PyErr_Format(m, ke, a4+98279, b)
	a = m.M
i:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if cq == 0 {
		goto v
	}
	jq = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < jq {
		goto v
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = jr
	if jr != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
v:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cr == 0 {
		goto w
	}
	js = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < js {
		goto w
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = jt
	if jt != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
w:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if cs == 0 {
		goto x
	}
	ju = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < ju {
		goto x
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = jv
	if jv != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
x:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if ct == 0 {
		goto y
	}
	jw = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < jw {
		goto y
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = jx
	if jx != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
y:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if cu == 0 {
		goto z
	}
	jy = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < jy {
		goto z
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = jz
	if jz != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
z:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cv == 0 {
		goto A
	}
	jA = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < jA {
		goto A
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = jB
	if jB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
A:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if cw == 0 {
		goto B
	}
	jC = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < jC {
		goto B
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = jD
	if jD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
B:
	jE = m.G1
	Fn9771(m, jE+44672, 745, jE+2156)
	a = m.M
	bE = 0
	bF = b
j:
	m.G0 = bF + 192
	return bE
u:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if cp == 0 {
		goto i
	}
	jo = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < jo {
		goto i
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = jp
	if jp != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	goto i
C:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = dQ
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	co = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = co + 44694
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = co + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = co + 24710
	mA = m.G10
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	mC = m.Env.PyErr_Format(m, mB, co+98279, b+80)
	a = m.M
	goto u
a:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+180))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	q = *(*int32)(unsafe.Add(a, uint32(b)+172))
	C = *(*int32)(unsafe.Add(a, uint32(b)+164))
	c = *(*int32)(unsafe.Add(a, uint32(b)+160))
	s = *(*int32)(unsafe.Add(a, uint32(b)+168))
	ep = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ep {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ep + 1
bL:
	kg = *(*int32)(unsafe.Add(a, uint32(s)+4))
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(kg)+87)))
	if kh&4 == 0 {
		goto bM
	}
	e = s
k:
	ey = 0
	ez = m.Env.PySequence_Contains(m, c, q)
	a = m.M
	if ez < ey {
		iR = ey
		goto aq
	}
	if ez != 0 {
		goto ar
	}
	eA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eA {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = eA + 1
bN:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cV
	km = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[551])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	w = m.Env.PyObject_VectorcallMethod(m, kn, b+112, int32(-2147483647), cV)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eB {
		goto as
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eC
	if eC != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
as:
	if w == 0 {
		iR = cV
		goto aq
	}
	ko = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[552])))
	kp = m.G5
	if a6 != kp {
		goto bO
	}
	kq = m.G5
	if w != kq {
		goto l
	}
	a7 = 1
m:
	eI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eI {
		goto at
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eJ
	if eJ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
at:
	if a7 == 0 {
		goto ar
	}
	kA = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[553])))
	eK = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < eK {
		f = cY
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = eK + 1
	kB = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[553])))
	f = kC
au:
	eQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eQ {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eQ + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	kF = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[554])))
	if S == 0 {
		eW = c
		goto bQ
	}
	eR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eR {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = eR + 1
bR:
	kG = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[555])))
	D = m.Env.PyObject_VectorcallMethod(m, kH, b+112, int32(-2147483646), S)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eS {
		goto av
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eT
	if eT != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
av:
	eU = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eU {
		goto aw
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eV
	if eV != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aw:
	if D != 0 {
		goto bS
	}
	eW = 0
bQ:
	bI = 0
	dB = bI
	dC = bI
	dD = bI
	dE = eW
	dF = 770
	dG = f
	dH = bI
bT:
	if dE != 0 {
		goto bU
	}
	ag = dB
	ah = b
	ai = dC
	aj = dD
	ak = e
	al = dF
	am = dH
	an = dG
e:
	if ai == 0 {
		b6 = ag
		b7 = ah
		b8 = aj
		b9 = ak
		ca = al
		cb = am
		cc = an
		goto D
	}
	aO = ag
	aP = ah
	aQ = ai
	aR = aj
	aS = ak
	aT = al
	aU = am
	aV = an
E:
	iP = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < iP {
		b6 = aO
		b7 = aP
		b8 = aR
		b9 = aS
		ca = aT
		cb = aU
		cc = aV
		goto D
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = iQ
	if iQ != 0 {
		b6 = aO
		b7 = aP
		b8 = aR
		b9 = aS
		ca = aT
		cb = aU
		cc = aV
		goto D
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	b6 = aO
	b7 = aP
	b8 = aR
	b9 = aS
	ca = aT
	cb = aU
	cc = aV
D:
	ao = b9
	ap = b6
	aq = b7
	ar = cc
	as = b8
	at = ca
	au = cb
b:
	iX = m.G1
	Fn9771(m, iX+44672, at, iX+2156)
	a = m.M
	bD = ao
	aW = 0
	aX = ap
	r = aq
	aY = ar
	aZ = as
	a0 = au
ax:
	if aY == 0 {
		goto F
	}
	iY = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < iY {
		goto F
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = iZ
	if iZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
F:
	if aZ == 0 {
		goto G
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < i0 {
		goto G
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = i1
	if i1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
G:
	if a0 == 0 {
		goto H
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < i2 {
		goto H
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = i3
	if i3 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
H:
	if aX == 0 {
		goto I
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < i4 {
		goto I
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = i5
	if i5 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
I:
	i6 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < i6 {
		goto ay
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = i7
	if i7 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
ay:
	cg = *(*int32)(unsafe.Add(a, uint32(r)+160))
	if cg == 0 {
		goto J
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < i8 {
		goto J
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = i9
	if i9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
J:
	ch = *(*int32)(unsafe.Add(a, uint32(r)+164))
	if ch == 0 {
		goto K
	}
	ja = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < ja {
		goto K
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = jb
	if jb != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
K:
	ci = *(*int32)(unsafe.Add(a, uint32(r)+168))
	if ci == 0 {
		goto L
	}
	jc = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < jc {
		goto L
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = jd
	if jd != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
L:
	cj = *(*int32)(unsafe.Add(a, uint32(r)+172))
	if cj == 0 {
		goto M
	}
	je = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < je {
		goto M
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = jf
	if jf != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
M:
	ck = *(*int32)(unsafe.Add(a, uint32(r)+176))
	if ck == 0 {
		goto N
	}
	jg = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < jg {
		goto N
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = jh
	if jh != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
N:
	cl = *(*int32)(unsafe.Add(a, uint32(r)+180))
	if cl == 0 {
		goto O
	}
	ji = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < ji {
		goto O
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = jj
	if jj != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
O:
	cm = *(*int32)(unsafe.Add(a, uint32(r)+184))
	if cm == 0 {
		goto P
	}
	jk = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < jk {
		goto P
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = jl
	if jl != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
P:
	cn = *(*int32)(unsafe.Add(a, uint32(r)+188))
	if cn == 0 {
		bE = aW
		bF = r
		goto j
	}
	jm = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < jm {
		bE = aW
		bF = r
		goto j
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = jn
	if jn != 0 {
		bE = aW
		bF = r
		goto j
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
	bE = aW
	bF = r
	goto j
ah:
	switch l2 + -3 {
	case 0:
		goto az
	case 1:
		goto aA
	case 2:
		goto aB
	case 3:
		goto aC
	case 4:
		goto aD
	case 5:
		goto bV
	default:
		goto bG
	}
ai:
	cH = 0
	jH = m.G1
	jI = Fn9873(m, l3, l1+l2<<2, b+112, cH, b+160, l2, cy, jH+44694, cH)
	a = m.M
	if jI < cH {
		goto u
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if jJ != 0 {
		goto bW
	}
	jK = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[556])))
	dZ = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < dZ {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = dZ + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cI
bW:
	jL = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if jL != 0 {
		goto bY
	}
	jM = m.G31
	d0 = *(*int32)(unsafe.Add(a, uint32(jM)))
	if 1073741823 < d0 {
		goto bZ
	}
	jN = m.G31
	*(*int32)(unsafe.Add(a, uint32(jN))) = d0 + 1
bZ:
	jO = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = jO
bY:
	jP = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if jP != 0 {
		goto b0
	}
	jQ = m.G5
	d1 = *(*int32)(unsafe.Add(a, uint32(jQ)))
	if 1073741823 < d1 {
		goto b1
	}
	jR = m.G5
	*(*int32)(unsafe.Add(a, uint32(jR))) = d1 + 1
b1:
	jS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = jS
b0:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if d2 != 0 {
		a2 = d2
		goto b2
	}
	jT = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[557])))
	d3 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < d3 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = d3 + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bG
	a2 = bG
b2:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if d4 != 0 {
		a3 = d4
		goto b4
	}
	jU = m.G30
	d5 = *(*int32)(unsafe.Add(a, uint32(jU)))
	if 1073741823 < d5 {
		goto b5
	}
	jV = m.G30
	*(*int32)(unsafe.Add(a, uint32(jV))) = d5 + 1
b5:
	d6 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d6
	a3 = d6
b4:
	if 2 < uint32(l2) {
		P = a2
		B = a3
		goto a
	}
	jW = *(*int32)(unsafe.Add(a, uint32(b+160+l2<<2)))
	if jW != 0 {
		goto b6
	}
	dQ = l2
	goto C
aj:
	cG = *(*int32)(unsafe.Add(a, uint32(l1)))
	dY = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < dY {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = dY + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cG
	goto ai
ak:
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < dX {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = dX + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cF
	goto aj
al:
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < dW {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = dW + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cE
	goto ak
am:
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < dV {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = dV + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cD
	goto al
an:
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dU = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < dU {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = dU + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cC
	goto am
ao:
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dT = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < dT {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = dT + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cB
	goto an
ap:
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	dS = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < dS {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = dS + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cA
	goto ao
bF:
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	dR = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < dR {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = dR + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cz
	goto ap
b6:
	cJ = l2 + 1
	if cJ == 3 {
		P = a2
		B = a3
		goto a
	}
	jX = *(*int32)(unsafe.Add(a, uint32(b+160+cJ<<2)))
	if jX == 0 {
		dQ = cJ
		goto C
	}
	cK = l2 + 2
	if cK == 3 {
		P = a2
		B = a3
		goto a
	}
	jY = *(*int32)(unsafe.Add(a, uint32(b+160+cK<<2)))
	if jY == 0 {
		dQ = cK
		goto C
	}
	P = a2
	B = a3
	goto a
az:
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < ec {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ec + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < ed {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = ed + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(l1)))
	ee = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < ee {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = ee + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cS
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if jZ != 0 {
		goto ci
	}
	j0 = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[556])))
	ef = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < ef {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = ef + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cT
ci:
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if j1 != 0 {
		goto ck
	}
	j2 = m.G31
	eg = *(*int32)(unsafe.Add(a, uint32(j2)))
	if 1073741823 < eg {
		goto cl
	}
	j3 = m.G31
	*(*int32)(unsafe.Add(a, uint32(j3))) = eg + 1
cl:
	j4 = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = j4
ck:
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if j5 != 0 {
		goto cm
	}
	j6 = m.G5
	eh = *(*int32)(unsafe.Add(a, uint32(j6)))
	if 1073741823 < eh {
		goto cn
	}
	j7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(j7))) = eh + 1
cn:
	j8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = j8
cm:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if ei != 0 {
		cU = ei
		goto co
	}
	j9 = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[557])))
	ej = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ej {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = ej + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bH
	cU = bH
co:
	ek = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if ek != 0 {
		P = cU
		B = ek
		goto a
	}
	ka = m.G30
	el = *(*int32)(unsafe.Add(a, uint32(ka)))
	if 1073741823 < el {
		goto cq
	}
	kb = m.G30
	*(*int32)(unsafe.Add(a, uint32(kb))) = el + 1
cq:
	em = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = em
	P = cU
	B = em
	goto a
aA:
	cP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < eb {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = eb + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cP
	goto az
aB:
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ea = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < ea {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = ea + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cO
	goto aA
aC:
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	d9 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < d9 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = d9 + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cN
	goto aB
aD:
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	d8 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < d8 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = d8 + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cM
	goto aC
bV:
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	d7 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < d7 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = d7 + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cL
	goto aD
bH:
	en = a4 + 6863
	goto bI
bJ:
	eo = 3
	goto bK
aE:
	iW = 0
	ao = iS
	ap = iW
	aq = b
	ar = iT
	as = iU
	at = iV
	au = iW
	goto b
n:
	iS = cd
	iT = ce
	iU = 0
	iV = cf
	goto aE
bM:
	ki = m.G31
	if Q == ki {
		goto aF
	}
	kj = m.G30
	if Q == kj {
		goto aF
	}
	kk = m.G5
	if Q != kk {
		goto cw
	}
aF:
	kl = m.G31
	es = base.B2i32(Q == kl)
cx:
	if es != 0 {
		goto cy
	}
	e = s
	goto k
cw:
	eq = 0
	er = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	if eq <= er {
		es = er
		goto cx
	}
	cd = s
	ce = eq
	cf = 763
	goto n
cy:
	R = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if R == 0 {
		cd = s
		ce = 0
		cf = 764
		goto n
	}
	et = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < et {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = et + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = Q
	eu = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eu {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = eu + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = P
	ev = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ev {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ev + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = s
	ew = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ew {
		e = R
		goto k
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ex
	if ex != 0 {
		e = R
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	e = R
	goto k
aq:
	cd = e
	ce = iR
	cf = 766
	goto n
Q:
	iN = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < iN {
		ag = bx
		ah = b
		ai = by
		aj = bz
		ak = e
		al = bA
		am = bB
		an = bC
		goto e
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = iO
	if iO != 0 {
		ag = bx
		ah = b
		ai = by
		aj = bz
		ak = e
		al = bA
		am = bB
		an = bC
		goto e
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	ag = bx
	ah = b
	ai = by
	aj = bz
	ak = e
	al = bA
	am = bB
	an = bC
	goto e
c:
	if Z == 0 {
		ag = aa
		ah = b
		ai = ab
		aj = ac
		ak = e
		al = ad
		am = ae
		an = af
		goto e
	}
	bw = Z
	bx = aa
	by = ab
	bz = ac
	bA = ad
	bB = ae
	bC = af
	goto Q
o:
	iL = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < iL {
		Z = aG
		aa = aH
		ab = aI
		ac = aJ
		ad = aK
		ae = aL
		af = aM
		goto c
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = iM
	if iM != 0 {
		Z = aG
		aa = aH
		ab = aI
		ac = aJ
		ad = aK
		ae = aL
		af = aM
		goto c
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	Z = aG
	aa = aH
	ab = aI
	ac = aJ
	ad = aK
	ae = aL
	af = aM
	goto c
aG:
	iJ = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < iJ {
		goto aH
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = iK
	if iK != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
aH:
	if dP == 0 {
		Z = dI
		aa = dJ
		ab = dK
		ac = dL
		ad = dM
		ae = dN
		af = dO
		goto c
	}
	aG = dI
	aH = dJ
	aI = dK
	aJ = dL
	aK = dM
	aL = dN
	aM = dO
	aN = dP
	goto o
R:
	iS = e
	iT = f
	iU = dz
	iV = dA
	goto aE
S:
	dz = 0
	dA = 772
	goto R
d:
	is = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < is {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = is + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	mq = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[558])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	aF = m.Env.PyObject_VectorcallMethod(m, mr, b+112, int32(-2147483646), int32(0))
	a = m.M
	it = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < it {
		goto aI
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iu
	if iu != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aI:
	if aF != 0 {
		goto cD
	}
	ao = e
	ap = t
	aq = b
	ar = p
	as = u
	at = 789
	au = v
	goto b
aJ:
	dy = 0
	t = dy
	p = ir
	u = dy
	v = dy
	goto d
T:
	dz = 0
	dA = 774
	goto R
U:
	b3 = 0
	bw = A
	bx = b3
	by = b3
	bz = b3
	bA = 775
	bB = b3
	bC = f
	goto Q
V:
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
	t = dt
	p = du
	u = dv
	v = dx
	goto d
aK:
	lW = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[559])))
	if hy != 0 {
		goto cE
	}
	lX = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[560])))
	lY = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	bp = m.Env.X_PyDict_GetItem_KnownHash(m, hz, dj, lY)
	a = m.M
	if bp == 0 {
		goto cF
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < hA {
		L = bp
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = hA + 1
	L = bp
aL:
	l6 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	l7 = m.G43
	if l6 == l7 {
		goto cG
	}
	bq = L
	aA = 0
	hH = -2147483645
	hI = b + 112 | 4
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aA
	b0 = Fn9763(m, bq, hI, hH)
	a = m.M
	if aA == 0 {
		goto W
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hJ {
		goto W
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hK
	if hK != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
W:
	hL = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < hL {
		goto aM
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = hM
	if hM != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aM:
	if b0 == 0 {
		goto S
	}
	hN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hN {
		ir = b0
		goto aJ
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hO
	Y = 0
	if hO == Y {
		dt = Y
		du = b0
		dv = Y
		dw = f
		dx = Y
		goto V
	}
	t = Y
	p = b0
	u = Y
	v = Y
	goto d
f:
	hw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hw {
		goto aN
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hx
	if hx != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aN:
	dB = bi
	dC = bk
	dD = bl
	dE = bm
	dF = bn
	dG = bj
	dH = bo
	goto bT
aO:
	X = hp
	bi = hq
	bj = hr
	bk = hu
	bl = hs
	bm = 0
	bn = ht
	bo = hv
	goto f
p:
	fn = b + 112 | 4
	c1 = 0
	j = c1
	k = c1
	l = c1
	d = a8
	z = bT
g:
	if a9 != 0 {
		goto cI
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	k1 = m.G20
	fo = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if k0 != k1 {
		goto cJ
	}
	if fo <= z {
		goto q
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(k2+z<<2)))
	fp = *(*int32)(unsafe.Add(a, uint32(c2)))
	if fp < 1073741824 {
		c4 = c2
		fr = fp
		goto aP
	}
	c5 = c2
aQ:
	n = c5
	av = z + 1
cK:
	fw = *(*int32)(unsafe.Add(a, uint32(n)+4))
	k6 = m.G21
	if fw == k6 {
		goto cL
	}
	k7 = m.G20
	if fw != k7 {
		goto cM
	}
	fx = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if fx != 2 {
		ba = fx
		goto aR
	}
	fy = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(fy)))
	fz = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < fz {
		fA = fy
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = fz + 1
	k8 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	fA = k8
cN:
	c6 = *(*int32)(unsafe.Add(a, uint32(fA)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(c6)))
	if fB <= 1073741823 {
		fI = bU
		fJ = fB
		c8 = c6
		goto aS
	}
	bb = bU
	bc = c6
aT:
	fK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fK {
		h = bb
		o = bc
		goto r
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fL
	if fL == 0 {
		fQ = n
		fR = bb
		fS = bc
		goto aU
	}
	h = bb
	o = bc
r:
	if k == 0 {
		goto X
	}
	fT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fT {
		goto X
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fU
	if fU != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
X:
	if l == 0 {
		goto Y
	}
	fV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fV {
		goto Y
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fW
	if fW != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Y:
	lj = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[557])))
	fX = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < fX {
		H = da
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = fX + 1
	lk = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[557])))
	H = ll
cO:
	if j == 0 {
		goto Z
	}
	fY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fY {
		goto Z
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fZ
	if fZ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Z:
	f0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < f0 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = f0 + 1
cP:
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f1
	lm = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[551])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	V = m.Env.PyObject_VectorcallMethod(m, ln, b+112, int32(-2147483647), f1)
	a = m.M
	f2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < f2 {
		goto aV
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = f3
	if f3 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aV:
	if V != 0 {
		goto cQ
	}
	di = 781
aW:
	hi = H
	hj = di
cR:
	ag = hi
	ah = b
	ai = g
	aj = h
	ak = e
	al = hj
	am = o
	an = d
	goto e
aX:
	if 1073741823 < c0 {
		g = bQ
		bT = bR
		a9 = bS
		goto p
	}
	fm = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fm
	if fm != 0 {
		g = bQ
		bT = bR
		a9 = bS
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	g = bQ
	bT = bR
	a9 = bS
	goto p
cS:
	kY = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(kY)+112))
	if fk != 0 {
		goto cT
	}
	fl = 0
	hp = x
	hq = fl
	hr = a8
	hs = fj
	ht = fi
	hu = bK
	hv = fl
	goto aO
s:
	bP = 0
	X = bL
	bi = bP
	bj = bM
	bk = bP
	bl = bN
	bm = bP
	bn = bO
	bo = bP
	goto f
ar:
	eL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eL {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eL + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	kD = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[558])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	eM = 0
	eN = m.Env.PyObject_VectorcallMethod(m, kE, b+112, int32(-2147483646), eM)
	a = m.M
	eO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eO {
		goto aY
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eP
	if eP != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aY:
	if eN != 0 {
		f = eN
		goto au
	}
	cd = e
	ce = eM
	cf = 769
	goto n
cV:
	kz = m.Env.PyUnicode_Equal(m, w, a6)
	a = m.M
	a7 = base.B2i32(kz != 0)
	goto m
l:
	eD = 766
	G = m.Env.PyObject_RichCompare(m, w, a6, int32(2))
	a = m.M
	if G != 0 {
		goto cW
	}
	eE = 0
	bL = w
	bM = eE
	bN = eE
	bO = eD
	goto s
bO:
	cW = *(*int32)(unsafe.Add(a, uint32(w)+4))
	kr = m.G35
	if cW == kr {
		goto l
	}
	ks = m.G36
	if cW != ks {
		goto cX
	}
	if w != a6 {
		goto l
	}
	a7 = 1
	goto m
cX:
	kt = m.G17
	if cW != kt {
		goto l
	}
	if w != a6 {
		goto cV
	}
	a7 = 1
	goto m
cW:
	ku = m.G31
	if G == ku {
		goto aZ
	}
	kv = m.G30
	if G == kv {
		goto aZ
	}
	kw = m.G5
	if G != kw {
		goto cY
	}
aZ:
	kx = m.G31
	cX = base.B2i32(G == kx)
cZ:
	eF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eF {
		goto a0
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eG
	if eG != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a0:
	eH = 0
	if eH <= cX {
		a7 = cX
		goto m
	}
	bL = w
	bM = eH
	bN = 0
	bO = eD
	goto s
cY:
	ky = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	cX = ky
	goto cZ
bS:
	kI = m.G31
	if D == kI {
		goto a1
	}
	kJ = m.G30
	if D == kJ {
		goto a1
	}
	kK = m.G5
	if D != kK {
		goto c0
	}
a1:
	kL = m.G31
	eZ = base.B2i32(D == kL)
c1:
	e0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < e0 {
		goto a2
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = e1
	if e1 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a2:
	if eZ != 0 {
		goto c2
	}
	kM = m.G31
	if f == kM {
		goto a3
	}
	kN = m.G30
	if f == kN {
		goto a3
	}
	kO = m.G5
	if f != kO {
		goto c3
	}
a3:
	kP = m.G31
	hy = base.B2i32(f == kP)
	goto aK
c0:
	eX = 0
	eY = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if eX <= eY {
		eZ = eY
		goto c1
	}
	bL = D
	bM = f
	bN = eX
	bO = 770
	goto s
c2:
	kQ = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[557])))
	e4 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < e4 {
		a8 = cZ
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = e4 + 1
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[557])))
	a8 = kS
c4:
	e5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < e5 {
		goto a4
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = e6
	if e6 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a4:
	e7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e7 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e7 + 1
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	kT = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[561])))
	if T != 0 {
		goto c6
	}
	fd = c
c7:
	bJ = 0
	Z = fd
	aa = bJ
	ab = bJ
	ac = bJ
	ad = 778
	ae = bJ
	af = a8
	goto c
c3:
	e2 = 0
	e3 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if e2 <= e3 {
		hy = e3
		goto aK
	}
	dz = e2
	dA = 771
	goto R
c8:
	fe = *(*int32)(unsafe.Add(a, uint32(x)+4))
	kW = m.G20
	if fe == kW {
		goto c9
	}
	kX = m.G21
	if fe != kX {
		goto da
	}
c9:
	ff = *(*int32)(unsafe.Add(a, uint32(x)))
	if ff <= 1073741823 {
		goto db
	}
	g = x
	bT = 0
	a9 = 0
	goto p
c6:
	e8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < e8 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = e8 + 1
dc:
	kU = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[562])))
	x = m.Env.PyObject_VectorcallMethod(m, kV, b+112, int32(-2147483647), T)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e9 {
		goto a5
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fa
	if fa != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a5:
	fb = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fb {
		goto a6
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fc
	if fc != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
a6:
	if x != 0 {
		goto c8
	}
	fd = 0
	goto c7
da:
	fi = 778
	fj = 0
	bK = m.Env.PyObject_GetIter(m, x)
	a = m.M
	if bK != 0 {
		goto cS
	}
	bL = x
	bM = a8
	bN = fj
	bO = fi
	goto s
db:
	fg = ff + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = fg
	fh = 0
	c0 = fg
	bQ = x
	bR = fh
	bS = fh
	goto aX
cT:
	kZ = *(*int32)(unsafe.Add(a, uint32(x)))
	c0 = kZ
	bQ = bK
	bR = -1
	bS = fk
	goto aX
a7:
	hl = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hl {
		goto a8
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hm
	if hm != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a8:
	lS = Fn9908(m)
	a = m.M
	if lS != 0 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hk
	hn = m.G1
	if U != 0 {
		goto de
	}
	ho = 24710
df:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hn + ho
	lT = m.G25
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	lV = m.Env.PyErr_Format(m, lU, hn+49421, b+64)
	a = m.M
dd:
	Z = U
	aa = j
	ab = g
	ac = k
	ad = 778
	ae = l
	af = d
	goto c
aa:
	di = 782
	goto aW
ab:
	di = 784
	goto aW
a9:
	hi = i
	hj = hh
	goto cR
dg:
	hh = 788
	goto a9
q:
	fu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fu {
		t = j
		p = d
		u = k
		v = l
		goto d
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fv
	if fv != 0 {
		t = j
		p = d
		u = k
		v = l
		goto d
	}
	dt = j
	du = d
	dv = k
	dw = g
	dx = l
	goto V
cI:
	fs = m.T0[a9].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if fs != 0 {
		n = fs
		av = z
		goto cK
	}
	ft = m.Env.PyErr_Occurred(m)
	a = m.M
	if ft == 0 {
		goto q
	}
	k3 = m.G22
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	k5 = Fn9795(m, ft, k4)
	a = m.M
	if k5 != 0 {
		goto dh
	}
	aO = j
	aP = b
	aQ = g
	aR = k
	aS = e
	aT = 778
	aU = l
	aV = d
	goto E
aP:
	*(*int32)(unsafe.Add(a, uint32(c4))) = fr + 1
	c5 = c4
	goto aQ
cJ:
	if fo <= z {
		goto q
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(g+16+z<<2)))
	fq = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < fq {
		c5 = c3
		goto aQ
	}
	c4 = c3
	fr = fq
	goto aP
dh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
aU:
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
	h = fR
	o = fS
	goto r
di:
	fM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fM {
		goto ba
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fN
	if fN != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ba:
	lg = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(lg)+112))
	U = m.T0[c9].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if U != 0 {
		goto dj
	}
	hk = 0
	goto a7
bb:
	hp = n
	hq = j
	hr = d
	hs = k
	ht = 778
	hu = g
	hv = l
	goto aO
cM:
	y = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if y != 0 {
		goto di
	}
	goto bb
aS:
	*(*int32)(unsafe.Add(a, uint32(c8))) = fJ + 1
	bb = fI
	bc = c8
	goto aT
dk:
	bV = *(*int32)(unsafe.Add(a, uint32(n)+16))
	fG = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < fG {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = fG + 1
dl:
	c7 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	fH = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741824 <= fH {
		bb = bV
		bc = c7
		goto aT
	}
	fI = bV
	fJ = fH
	c8 = c7
	goto aS
aR:
	if ba < 3 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	k9 = m.G1
	la = m.G25
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	lc = m.Env.PyErr_Format(m, lb, k9+98363, b+32)
	a = m.M
	goto bb
cL:
	fC = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if fC == 2 {
		goto dk
	}
	ba = fC
	goto aR
dm:
	fD = 0
	if ba < fD {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ba
	fE = m.G1
	if ba == 1 {
		goto do
	}
	fF = 24710
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fE + fF
	ld = m.G25
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	lf = m.Env.PyErr_Format(m, le, fE+49421, b+48)
	a = m.M
dn:
	X = n
	bi = j
	bj = d
	bk = g
	bl = k
	bm = fD
	bn = 778
	bo = l
	goto f
do:
	fF = 98896
	goto dp
dj:
	bd = m.T0[c9].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if bd == 0 {
		hk = 1
		goto a7
	}
	lh = m.T0[c9].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	li = Fn9907(m, lh, 2)
	a = m.M
	if !(0 <= li) {
		dI = U
		dJ = j
		dK = g
		dL = k
		dM = 778
		dN = l
		dO = d
		dP = y
		b5 = bd
		goto aG
	}
	fO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fO {
		h = U
		o = bd
		goto r
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fP
	if fP != 0 {
		h = U
		o = bd
		goto r
	}
	fQ = y
	fR = U
	fS = bd
	goto aU
cQ:
	f4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < f4 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = f4 + 1
dq:
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f5
	lo = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[551])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	aw = m.Env.PyObject_VectorcallMethod(m, lp, b+112, int32(-2147483647), f5)
	a = m.M
	f6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < f6 {
		goto bc
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = f7
	if f7 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bc:
	f8 = 781
	if aw == 0 {
		X = V
		bi = H
		bj = d
		bk = g
		bl = h
		bm = 0
		bn = f8
		bo = o
		goto f
	}
	f9 = Fn9895(m, V, aw)
	a = m.M
	if !(0 <= f9) {
		X = V
		bi = H
		bj = d
		bk = g
		bl = h
		bm = aw
		bn = f8
		bo = o
		goto f
	}
	ga = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ga {
		goto bd
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gb
	if gb != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bd:
	gc = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gc {
		goto be
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gd
	if gd != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
be:
	ge = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[559])))
	bW = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[560])))
	lr = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, lq, bW, lr)
	a = m.M
	if f9 == 0 {
		goto dr
	}
	if E == 0 {
		goto ds
	}
	gf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gf {
		I = E
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = gf + 1
	I = E
bf:
	lv = *(*int32)(unsafe.Add(a, uint32(I)+4))
	lw = m.G43
	if lv == lw {
		goto dt
	}
	be = I
	gm = -2147483645
	ax = 0
	gn = fn
du:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ax
	bX = Fn9763(m, be, gn, gm)
	a = m.M
	if ax == 0 {
		goto ac
	}
	gp = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gp {
		goto ac
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gq
	if gq != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ac:
	gr = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gr {
		goto bg
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gs
	if gs != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bg:
	if bX == 0 {
		goto aa
	}
	gt = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gt {
		i = bX
		goto t
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gu
	if gu == 0 {
		gK = bX
		goto bh
	}
	i = bX
t:
	lC = m.G31
	if d == lC {
		goto bi
	}
	lD = m.G30
	if d == lD {
		goto bi
	}
	lE = m.G5
	if d != lE {
		goto dv
	}
bi:
	lF = m.G31
	gM = base.B2i32(d == lF)
dw:
	if gM != 0 {
		goto dx
	}
	gN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gN {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gN + 1
dy:
	gO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gO {
		j = i
		k = h
		l = o
		d = i
		z = av
		goto g
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gP
	if gP != 0 {
		j = i
		k = h
		l = o
		d = i
		z = av
		goto g
	}
	hg = i
dz:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = i
	k = h
	l = o
	d = hg
	z = av
	goto g
bh:
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	i = gK
	goto t
dr:
	if E == 0 {
		goto dA
	}
	gv = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gv {
		J = E
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = gv + 1
	J = E
bj:
	lA = *(*int32)(unsafe.Add(a, uint32(J)+4))
	lB = m.G43
	if lA == lB {
		goto dB
	}
	bf = J
	gC = -2147483645
	ay = 0
	gD = fn
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ay
	bY = Fn9763(m, bf, gD, gC)
	a = m.M
	if ay == 0 {
		goto ad
	}
	gE = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gE {
		goto ad
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gF
	if gF != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ad:
	gG = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gG {
		goto bk
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gH
	if gH != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bk:
	if bY == 0 {
		goto ab
	}
	gI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gI {
		i = bY
		goto t
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gJ
	if gJ != 0 {
		i = bY
		goto t
	}
	gK = bY
	goto bh
ds:
	gg = m.Env.PyErr_Occurred(m)
	a = m.M
	if gg == 0 {
		goto dD
	}
	ls = m.G11
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	lu = m.Env.PyErr_GivenExceptionMatches(m, gg, lt)
	a = m.M
	if lu == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dD:
	gh = Fn9774(m, bW)
	a = m.M
	if gh == 0 {
		goto aa
	}
	I = gh
	goto bf
dt:
	db = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(I)+12))
	gi = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < gi {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = gi + 1
dE:
	gj = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < gj {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = gj + 1
dF:
	gk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gk {
		goto bl
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gl
	if gl != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bl:
	be = db
	gm = 4
	ax = dc
	gn = b + 112
	goto du
dA:
	gw = m.Env.PyErr_Occurred(m)
	a = m.M
	if gw == 0 {
		goto dG
	}
	lx = m.G11
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	lz = m.Env.PyErr_GivenExceptionMatches(m, gw, ly)
	a = m.M
	if lz == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dG:
	gx = Fn9774(m, bW)
	a = m.M
	if gx == 0 {
		goto ab
	}
	J = gx
	goto bj
dB:
	dd = *(*int32)(unsafe.Add(a, uint32(J)+8))
	de = *(*int32)(unsafe.Add(a, uint32(J)+12))
	gy = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < gy {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = gy + 1
dH:
	gz = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < gz {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = gz + 1
dI:
	gA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gA {
		goto bm
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gB
	if gB != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bm:
	bf = dd
	gC = 4
	ay = de
	gD = b + 112
	goto dC
dv:
	gL = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= gL {
		gM = gL
		goto dw
	}
	hh = 785
	goto a9
bn:
	goto dg
dx:
	gQ = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[559])))
	df = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[563])))
	lH = *(*int32)(unsafe.Add(a, uint32(df)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, lG, df, lH)
	a = m.M
	if bg == 0 {
		goto dJ
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gR {
		K = bg
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = gR + 1
	K = bg
bo:
	lL = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[564])))
	lM = *(*int32)(unsafe.Add(a, uint32(K)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(lM)+72))
	if gV == 0 {
		goto dK
	}
	lN = m.T0[gV].(func(*base.Module, int32, int32) int32)(m, K, gU)
	a = m.M
	F = lN
dL:
	if F != 0 {
		goto dM
	}
	bw = K
	bx = i
	by = g
	bz = h
	bA = 788
	bB = o
	bC = d
	goto Q
dJ:
	gS = m.Env.PyErr_Occurred(m)
	a = m.M
	if gS == 0 {
		goto dN
	}
	lI = m.G11
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	lK = m.Env.PyErr_GivenExceptionMatches(m, gS, lJ)
	a = m.M
	if lK == 0 {
		goto bn
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dN:
	gT = Fn9774(m, df)
	a = m.M
	if gT == 0 {
		goto bn
	}
	K = gT
	goto bo
dK:
	lO = m.Env.PyObject_GetAttr(m, K, gU)
	a = m.M
	F = lO
	goto dL
dM:
	gW = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gW {
		goto bp
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gX
	if gX != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bp:
	W = m.Env.PyList_New(m, int32(2))
	a = m.M
	if W == 0 {
		aG = 0
		aH = i
		aI = g
		aJ = h
		aK = 788
		aL = o
		aM = d
		aN = F
		goto o
	}
	gY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gY {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gY + 1
dO:
	gZ = *(*int32)(unsafe.Add(a, uint32(W)+12))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = d
	g0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < g0 {
		g1 = gZ
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = g0 + 1
	lP = *(*int32)(unsafe.Add(a, uint32(W)+12))
	g1 = lP
dP:
	*(*int32)(unsafe.Add(a, uint32(g1)+4)) = i
	lQ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	lR = m.G43
	if lQ == lR {
		goto dQ
	}
	az = 0
	g6 = -2147483647
	g7 = b + 116
	bh = F
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = az
	bZ = Fn9763(m, bh, g7, g6)
	a = m.M
	if az == 0 {
		goto ae
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < g8 {
		goto ae
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = g9
	if g9 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ae:
	ha = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ha {
		goto bq
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hb
	if hb != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bq:
	hc = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hc {
		goto br
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = hd
	if hd != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
br:
	if bZ != 0 {
		goto dS
	}
	aO = i
	aP = b
	aQ = g
	aR = h
	aS = e
	aT = 788
	aU = o
	aV = d
	goto E
dQ:
	dg = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(F)+12))
	g2 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < g2 {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = g2 + 1
dT:
	g3 = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < g3 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = g3 + 1
dU:
	g4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < g4 {
		goto bs
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = g5
	if g5 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bs:
	az = dh
	g6 = 2
	g7 = b + 112
	bh = dg
	goto dR
dS:
	he = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < he {
		j = i
		k = h
		l = o
		d = bZ
		z = av
		goto g
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hf
	if hf != 0 {
		j = i
		k = h
		l = o
		d = bZ
		z = av
		goto g
	}
	hg = bZ
	goto dz
de:
	ho = 98896
	goto df
cE:
	l8 = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[563])))
	l9 = *(*int32)(unsafe.Add(a, uint32(dm)+12))
	br = m.Env.X_PyDict_GetItem_KnownHash(m, hz, dm, l9)
	a = m.M
	if br == 0 {
		goto dV
	}
	hP = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hP {
		N = br
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = hP + 1
	N = br
bt:
	md = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[564])))
	me = *(*int32)(unsafe.Add(a, uint32(N)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(me)+72))
	if hT == 0 {
		goto dW
	}
	mf = m.T0[hT].(func(*base.Module, int32, int32) int32)(m, N, hS)
	a = m.M
	A = mf
dX:
	if A != 0 {
		goto dY
	}
	bs = 0
	aG = bs
	aH = bs
	aI = bs
	aJ = bs
	aK = 774
	aL = bs
	aM = f
	aN = N
	goto o
cF:
	hB = m.Env.PyErr_Occurred(m)
	a = m.M
	if hB == 0 {
		goto dZ
	}
	lZ = m.G11
	l4 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	l5 = m.Env.PyErr_GivenExceptionMatches(m, hB, l4)
	a = m.M
	if l5 == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dZ:
	hC = Fn9774(m, dj)
	a = m.M
	if hC == 0 {
		goto S
	}
	L = hC
	goto aL
cG:
	dk = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(L)+12))
	hD = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < hD {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = hD + 1
d0:
	hE = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < hE {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = hE + 1
d1:
	hF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hF {
		goto bu
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hG
	if hG != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bu:
	bq = dk
	aA = dl
	hH = 4
	hI = b + 112
	goto cH
dV:
	hQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hQ == 0 {
		goto d2
	}
	ma = m.G11
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	mc = m.Env.PyErr_GivenExceptionMatches(m, hQ, mb)
	a = m.M
	if mc == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d2:
	hR = Fn9774(m, dm)
	a = m.M
	if hR == 0 {
		goto T
	}
	N = hR
	goto bt
dW:
	mg = m.Env.PyObject_GetAttr(m, N, hS)
	a = m.M
	A = mg
	goto dX
dY:
	hU = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hU {
		goto bv
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hV
	if hV != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bv:
	hW = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[559])))
	dn = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[560])))
	mi = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	bt = m.Env.X_PyDict_GetItem_KnownHash(m, mh, dn, mi)
	a = m.M
	if bt == 0 {
		goto d3
	}
	hX = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hX {
		O = bt
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = hX + 1
	O = bt
bw:
	mm = *(*int32)(unsafe.Add(a, uint32(O)+4))
	mn = m.G43
	if mm == mn {
		goto d4
	}
	aB = 0
	h4 = b + 112 | 4
	bu = O
	h5 = -2147483645
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aB
	dq = Fn9763(m, bu, h4, h5)
	a = m.M
	if aB == 0 {
		goto af
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < h6 {
		goto af
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = h7
	if h7 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
af:
	h8 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < h8 {
		goto bx
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = h9
	if h9 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bx:
	if dq == 0 {
		goto U
	}
	aC = m.Env.PyList_New(m, int32(2))
	a = m.M
	if aC != 0 {
		goto d6
	}
	b1 = 0
	aG = A
	aH = b1
	aI = b1
	aJ = b1
	aK = 775
	aL = b1
	aM = f
	aN = dq
	goto o
d3:
	hY = m.Env.PyErr_Occurred(m)
	a = m.M
	if hY == 0 {
		goto d7
	}
	mj = m.G11
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	ml = m.Env.PyErr_GivenExceptionMatches(m, hY, mk)
	a = m.M
	if ml == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d7:
	hZ = Fn9774(m, dn)
	a = m.M
	if hZ == 0 {
		goto U
	}
	O = hZ
	goto bw
d4:
	do = *(*int32)(unsafe.Add(a, uint32(O)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(O)+12))
	h0 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < h0 {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = h0 + 1
d8:
	h1 = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < h1 {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = h1 + 1
d9:
	h2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < h2 {
		goto by
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = h3
	if h3 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
by:
	aB = dp
	h4 = b + 112
	bu = do
	h5 = 4
	goto d5
d6:
	ia = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ia {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ia + 1
ea:
	ib = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	*(*int32)(unsafe.Add(a, uint32(ib)+4)) = dq
	*(*int32)(unsafe.Add(a, uint32(ib))) = f
	mo = *(*int32)(unsafe.Add(a, uint32(A)+4))
	mp = m.G43
	if mo == mp {
		goto eb
	}
	bv = A
	aD = 0
	ih = b + 116
	ii = -2147483647
ec:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD
	b2 = Fn9763(m, bv, ih, ii)
	a = m.M
	if aD == 0 {
		goto ag
	}
	ij = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ij {
		goto ag
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ik
	if ik != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ag:
	il = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < il {
		goto bz
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = im
	if im != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bz:
	in = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < in {
		goto bA
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = io
	if io != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bA:
	if b2 == 0 {
		goto T
	}
	ip = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ip {
		ir = b2
		goto aJ
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = iq
	aE = 0
	if iq != 0 {
		t = aE
		p = b2
		u = aE
		v = aE
		goto d
	}
	dt = aE
	du = b2
	dv = aE
	dw = f
	dx = aE
	goto V
eb:
	dr = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ic = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < ic {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = ic + 1
ed:
	id = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < id {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = id + 1
ee:
	ie = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ie {
		goto bB
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ig
	if ig != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bB:
	bv = dr
	aD = ds
	ih = b + 112
	ii = 2
	goto ec
cD:
	iv = Fn9925(m, p, aF)
	a = m.M
	if !(0 <= iv) {
		aO = t
		aP = b
		aQ = aF
		aR = u
		aS = e
		aT = 789
		aU = v
		aV = p
		goto E
	}
	iw = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < iw {
		goto bC
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ix
	if ix != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bC:
	if iv == 0 {
		goto h
	}
	ms = m.G31
	if B == ms {
		goto bD
	}
	mt = m.G30
	if B == mt {
		goto bD
	}
	mu = m.G5
	if B != mu {
		goto ef
	}
bD:
	mv = m.G31
	iz = base.B2i32(B == mv)
eg:
	if iz == 0 {
		goto eh
	}
	iA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iA {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iA + 1
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[565])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	b4 = m.Env.PyObject_VectorcallMethod(m, mx, b+112, int32(-2147483645), int32(0))
	a = m.M
	iB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iB {
		goto bE
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iC
	if iC != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bE:
	if b4 != 0 {
		goto ej
	}
	ao = e
	ap = t
	aq = b
	ar = p
	as = u
	at = 791
	au = v
	goto b
h:
	iF = m.G5
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	if iG <= 1073741823 {
		goto ek
	}
	bD = e
	aW = iF
	aX = t
	r = b
	aY = p
	aZ = u
	a0 = v
	goto ax
ef:
	iy = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if 0 <= iy {
		iz = iy
		goto eg
	}
	ao = e
	ap = t
	aq = b
	ar = p
	as = u
	at = 790
	au = v
	goto b
eh:
	my = m.Env.PyObject_DelItem(m, c, q)
	a = m.M
	if 0 <= my {
		goto el
	}
	ao = e
	ap = t
	aq = b
	ar = p
	as = u
	at = 793
	au = v
	goto b
ej:
	iD = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < iD {
		goto h
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = iE
	if iE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	goto h
el:
	mz = m.Env.PyObject_SetItem(m, c, q, p)
	a = m.M
	if 0 <= mz {
		goto h
	}
	ao = e
	ap = t
	aq = b
	ar = p
	as = u
	at = 794
	au = v
	goto b
ek:
	iH = m.G5
	*(*int32)(unsafe.Add(a, uint32(iH))) = iG + 1
	bD = e
	aW = iH
	aX = t
	r = b
	aY = p
	aZ = u
	a0 = v
	goto ax
bU:
	iI = 0
	dI = iI
	dJ = dB
	dK = dC
	dL = dD
	dM = dF
	dN = dH
	dO = dG
	dP = iI
	b5 = dE
	goto aG
}
func Fn9966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var lu, b, eU, lv, cw, eV, dC, eW, dD, eX, dE, lw, lx, dF, eY, dG int32
	var eZ, cx, ly, lz, lA, dH, lB, lC, e0, dI, dJ, e1, lD, e2, e3, dK int32
	var bm, bn, lE, lF, lG, lH, e4, bo, y, P, lI, lJ, e5, A, e6, e7 int32
	var lK, lL, dL, o, e8, e9, fa, fb, af, lM, lN, aB, lO, fc, lP, fd int32
	var lQ, lR, ag, dM, fe, ff, lS, lT, dN, dO, fg, fh, fi, fj, dP, fk int32
	var bJ, fl, lU, lV, bK, fm, fn, fo, dQ, fp, fq, fr, Q, fs, dR, e int32
	var ft, lW, lX, fu, fv, fw, cy, aX, lY, fx, fy, v, dS, cz, dT, H int32
	var c, d, bL, lZ, l4, fz, l5, dU, fA, dV, fB, fC, dW, dX, fD, fE int32
	var l6, l7, l8, fF, fG, l9, dY, ma, fH, mb, mc, md, me, cA, I, mf int32
	var dZ, fI, mg, mh, fJ, fK, cB, fL, mi, mj, fM, fN, d0, f, fO, fP int32
	var bM, mk, fQ, ml, fR, mm, mn, B, cC, fS, mo, mp, fT, fU, fV, cD int32
	var mq, fW, bp, mr, d1, cE, cF, cG, fX, h, cH, bN, bO, r, i, l int32
	var s, J, t, ms, mt, fY, mu, d2, fZ, d3, f0, d4, f1, d5, f2, f3 int32
	var mv, mw, mx, f4, f5, my, f6, mz, f7, mA, mB, f8, f9, ga, gb, gc int32
	var p, bq, gd, mC, mD, ge, gf, cI, gg, mE, gh, d6, gi, gj, bP, mF int32
	var mG, mH, mI, d7, gk, gl, gm, mJ, mK, mL, cJ, gn, d8, gp, d9, gq int32
	var gr, bQ, bR, gs, gt, ea, C, gu, gv, gw, mM, eb, aY, bS, gx, mN int32
	var mO, gy, gz, gA, gB, gC, z, g, gD, gE, gF, gG, gH, gI, mP, mQ int32
	var D, gJ, gK, ec, cK, mR, bT, mS, mT, ed, mU, mV, mW, ah, mX, mY int32
	var mZ, m0, m1, ee, gL, gM, gN, gO, m2, bU, gP, gQ, cL, j, gR, gS int32
	var ef, gT, gU, m3, gV, aZ, gW, eg, aC, m4, u, gX, gY, m5, m6, gZ int32
	var g0, cM, g1, m7, g2, eh, g3, g4, bV, m8, m9, na, nb, ei, g5, g6 int32
	var g7, nc, nd, ne, cN, g8, ej, g9, ek, ha, hb, bW, bX, hc, hd, el int32
	var E, he, hf, nf, em, a0, bY, ng, nh, hg, hh, hi, hj, hk, q, w int32
	var hl, hm, hn, ho, ni, bZ, nj, nk, en, nl, nm, nn, no, hp, ai, np int32
	var nq, nr, ns, nt, eo, hq, hr, hs, ht, nu, ep, cO, cP, nv, nw, nx int32
	var hu, aj, ny, cQ, nz, nA, nB, hv, aD, nC, nD, hw, nE, nF, hx, hy int32
	var hz, hA, hB, ak, hC, hD, hE, hF, hG, cR, hH, nG, nH, hI, hJ, hK int32
	var hL, hM, hN, cS, hO, nI, nJ, hP, nK, nL, eq, aE, aF, hQ, hR, nM int32
	var er, nN, b0, hS, hT, nO, nP, nQ, hU, al, nR, hV, nS, hW, nT, nU int32
	var am, hX, hY, hZ, h0, nV, nW, es, et, h1, h2, h3, h4, b1, h5, br int32
	var h6, a1, h7, h8, h9, ia, cT, ib, ic, nX, id, nY, ie, nZ, n0, K int32
	var ig, ih, n1, n2, an, ii, eu, ij, ik, il, im, cU, in, n3, n4, io int32
	var L, ip, iq, ir, cV, is, n5, n6, it, iu, iv, iw, ix, iy, iz, iA int32
	var iB, iC, iD, iE, iF, iG, iH, n7, iI, iJ, n8, n9, oa, cW, cX, iK int32
	var iL, iM, iN, iO, iP, iQ, ev, ew, iR, iS, iT, ob, iU, iV, oc, od int32
	var oe, ex, ey, ez, eA, eB, eC, n, bs, iW, of, og, iX, iY, cY, iZ int32
	var oh, i0, eD, i1, i2, b2, oi, oj, ok, ol, eE, i3, i4, i5, om, on int32
	var oo, cZ, i6, eF, i7, eG, i8, i9, b3, b4, ja, jb, eH, F, jc, jd int32
	var op, eI, a2, b5, je, oq, or, bt, jf, jg, jh, ji, jj, x, k, jk int32
	var jl, jm, jn, jo, jp, os, ot, G, jq, jr, eJ, c0, ou, b6, ov, ow int32
	var eK, ox, oy, oz, ao, oA, oB, oC, oD, oE, eL, js, jt, ju, oF, b7 int32
	var jv, jw, oG, eM, oH, jx, oI, oJ, oK, oL, c1, eN, N, oM, eO, jy int32
	var oN, oO, jz, jA, c2, jB, oP, oQ, jC, O, jD, jE, jF, c3, jG, oR int32
	var oS, jH, jI, jJ, jK, bu, jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU int32
	var jV, jW, jX, jY, jZ, j0, aG, j1, j2, eP, j3, j4, j5, oT, j6, j7 int32
	var oU, oV, oW, b8, b9, ca, cb, cc, cd, j8, j9, ka, kb, kc, kd, ce int32
	var ke, kf, kg, kh, ki, kj, kk, kl, km, kn, ko, kp, kq, eQ, eR, eS int32
	var eT, kr, ks, kt, ku, kv, bv, c4, c5, c6, c7, c8, c9, da, db, dc int32
	var dd, de, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, kw, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, bw, bx, aV int32
	var a3, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, kx, ky, kz, kA int32
	var df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du int32
	var dv, dw, kB, kC, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, bk, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN int32
	var kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, cf, cg, aW, R, S, T int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, kY, bl, ch, ci, cj int32
	var ck, cl, cm, cn, co, cp, cq, cr, cs, kZ, k0, k1, k2, k3, k4, k5 int32
	var k6, k7, k8, k9, la, lb, lc, ld, le, lf, lg, lh, li, lj, lk, dx int32
	var ll, lm, dy, ln, lo, ct, dz, oX, oY, oZ, dA, lp, lq, dB, lr, ls int32
	var lt, cu, cv int32
	var o0 int64
	_, _, _, _, _, _, _, _, _, _, _ = lA, mI, mL, nb, ne, oa, oe, ol, oo, oW, oZ
	lu = m.G0
	b = lu - 240
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 0
	eU = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[566])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = lv
	o0 = *(*int64)(unsafe.Add(a, uint32(eU)+uint32(_consts[567])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = o0
	if l3 == 0 {
		goto af
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cw < 0 {
		goto i
	}
	if cw == 0 {
		goto af
	}
	eV = l1 + l2<<2
	switch l2 {
	case 0:
		goto bF
	case 1:
		goto ag
	case 2:
		goto bG
	default:
	}
bH:
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 2
	cx = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cx + 577
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cx + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cx + 24710
	ly = m.G10
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	lA = m.Env.PyErr_Format(m, lz, cx+98279, b+144)
	a = m.M
j:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if dB == 0 {
		goto C
	}
	lr = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < lr {
		goto C
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = ls
	if ls != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
C:
	lt = m.G1
	Fn9771(m, lt+555, 879, lt+2156)
	a = m.M
	cu = b
	cv = 0
k:
	m.G0 = cu + 240
	return cv
i:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if dA == 0 {
		goto j
	}
	lp = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < lp {
		goto j
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = lq
	if lq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
	goto j
d:
	*(*int32)(unsafe.Add(a, uint32(b+192))) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 2
	dz = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dz + 577
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dz + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dz + 24710
	oX = m.G10
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	oZ = m.Env.PyErr_Format(m, oY, dz+98279, b+176)
	a = m.M
	goto i
bI:
	ct = bm + 2
	goto d
bJ:
	ct = bm + 3
	goto d
l:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+204))
	y = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = 0
	P = 0
	lI = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[568])))
	e5 = b + 228
	A = Fn9763(m, lJ, e5, -2147483648)
	a = m.M
	if A != 0 {
		goto bK
	}
	fa = 889
	fb = 0
bL:
	af = 0
	R = b
	S = af
	T = af
	U = af
	V = P
	W = A
	X = fa
	Y = fb
	Z = af
	aa = af
	ab = af
	ac = af
	ad = af
	ae = af
a:
	kY = m.G1
	Fn9771(m, kY+555, X, kY+2156)
	a = m.M
	bl = R
	ch = S
	ci = T
	cj = U
	ck = V
	cl = W
	cm = Y
	cn = Z
	co = aa
	cp = ab
	cq = ac
	cr = ad
	cs = ae
bM:
	if cl == 0 {
		goto D
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < kZ {
		goto D
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = k0
	if k0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
D:
	if cn == 0 {
		goto E
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < k1 {
		goto E
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = k2
	if k2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
E:
	if ch == 0 {
		goto F
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < k3 {
		goto F
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = k4
	if k4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
F:
	if cs == 0 {
		goto G
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < k5 {
		goto G
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = k6
	if k6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
G:
	if cr == 0 {
		goto H
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < k7 {
		goto H
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = k8
	if k8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
H:
	if cq == 0 {
		goto I
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < k9 {
		goto I
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = la
	if la != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
I:
	if cp == 0 {
		goto J
	}
	lb = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < lb {
		goto J
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = lc
	if lc != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
J:
	if ci == 0 {
		goto K
	}
	ld = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ld {
		goto K
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = le
	if le != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
K:
	if co == 0 {
		goto L
	}
	lf = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < lf {
		goto L
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = lg
	if lg != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
L:
	if cj == 0 {
		goto M
	}
	lh = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < lh {
		goto M
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = li
	if li != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
M:
	if cm == 0 {
		goto N
	}
	lj = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < lj {
		goto N
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = lk
	if lk != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
N:
	dx = *(*int32)(unsafe.Add(a, uint32(bl)+200))
	if dx == 0 {
		goto O
	}
	ll = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < ll {
		goto O
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = lm
	if lm != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
O:
	dy = *(*int32)(unsafe.Add(a, uint32(bl)+204))
	if dy == 0 {
		cu = bl
		cv = ck
		goto k
	}
	ln = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < ln {
		cu = bl
		cv = ck
		goto k
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = lo
	if lo != 0 {
		cu = bl
		cv = ck
		goto k
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
	cu = bl
	cv = ck
	goto k
ah:
	e0 = (2 - l2) & 3
	if e0 == 0 {
		dK = l2
		goto bN
	}
	dI = l2
	dJ = b + 200 + l2<<2
	e1 = e0
bO:
	lD = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if lD == 0 {
		ct = dI
		goto d
	}
	e2 = dI + 1
	e3 = e1 + -1
	if e3 != 0 {
		dI = e2
		dJ = dJ + 4
		e1 = e3
		goto bO
	}
	dK = e2
bN:
	if uint32(l2+1) < 3 {
		goto l
	}
	bm = dK
	bn = b + 200 + dK<<2
bP:
	lE = *(*int32)(unsafe.Add(a, uint32(bn)))
	if lE == 0 {
		ct = bm
		goto d
	}
	lF = *(*int32)(unsafe.Add(a, uint32(bn+4)))
	if lF != 0 {
		goto bQ
	}
	ct = bm + 1
	goto d
bF:
	dH = 0
	lB = m.G1
	lC = Fn9873(m, l3, eV, b+224, dH, b+200, l2, cw, lB+577, dH)
	a = m.M
	if lC < dH {
		goto i
	}
	goto ah
af:
	if l2 != 2 {
		goto bH
	}
	dF = *(*int32)(unsafe.Add(a, uint32(l1)))
	eY = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < eY {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = eY + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < eZ {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = eZ + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dG
	goto l
ag:
	dD = *(*int32)(unsafe.Add(a, uint32(l1)))
	eX = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < eX {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = eX + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dD
	dE = 0
	lw = m.G1
	lx = Fn9873(m, l3, eV, b+224, dE, b+200, l2, cw, lw+577, dE)
	a = m.M
	if lx < dE {
		goto i
	}
	if 1 < uint32(l2) {
		goto l
	}
	goto ah
bG:
	dC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < eW {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = eW + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dC
	goto ag
bQ:
	lG = *(*int32)(unsafe.Add(a, uint32(bn+8)))
	if lG == 0 {
		goto bI
	}
	lH = *(*int32)(unsafe.Add(a, uint32(bn+12)))
	if lH == 0 {
		goto bJ
	}
	e4 = bm + 4
	if e4 != 2 {
		bm = e4
		bn = bn + 16
		goto bP
	}
	goto l
bV:
	if o != A {
		goto bW
	}
	lM = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[569])))
	aB = Fn9762(m, lN)
	a = m.M
	if aB != 0 {
		goto bX
	}
	cf = 894
	cg = dL
m:
	aW = 0
	R = b
	S = aW
	T = aW
	U = aW
	V = P
	W = A
	X = cf
	Y = cg
	Z = o
	aa = aW
	ab = aW
	ac = aW
	ad = aW
	ae = aW
	goto a
bK:
	e6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < e6 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = e6 + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = A
	e7 = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[552])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = lK
	lL = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[570])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = y
	dL = 0
	o = m.Env.PyObject_VectorcallMethod(m, lL, b+224, int32(-2147483645), dL)
	a = m.M
	e8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < e8 {
		goto ai
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = e9
	if e9 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ai:
	if o != 0 {
		goto bV
	}
	fa = 890
	fb = dL
	goto bL
aj:
	m.Env.X_Py_Dealloc(m, kX)
	a = m.M
	R = kJ
	S = kK
	T = kL
	U = kM
	V = kN
	W = kO
	X = kP
	Y = kQ
	Z = kR
	aa = kS
	ab = kT
	ac = kU
	ad = kV
	ae = kW
	goto a
n:
	if a4 == 0 {
		goto P
	}
	kD = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < kD {
		goto P
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = kE
	if kE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
P:
	if bk == 0 {
		goto Q
	}
	kF = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < kF {
		goto Q
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = kG
	if kG != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
Q:
	if bj == 0 {
		R = a5
		S = a6
		T = a7
		U = a8
		V = a9
		W = ba
		X = bb
		Y = bc
		Z = bd
		aa = be
		ab = bf
		ac = bg
		ad = bh
		ae = bi
		goto a
	}
	kH = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < kH {
		R = a5
		S = a6
		T = a7
		U = a8
		V = a9
		W = ba
		X = bb
		Y = bc
		Z = bd
		aa = be
		ab = bf
		ac = bg
		ad = bh
		ae = bi
		goto a
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = kI
	if kI != 0 {
		R = a5
		S = a6
		T = a7
		U = a8
		V = a9
		W = ba
		X = bb
		Y = bc
		Z = bd
		aa = be
		ab = bf
		ac = bg
		ad = bh
		ae = bi
		goto a
	}
	kJ = a5
	kK = a6
	kL = a7
	kM = a8
	kN = a9
	kO = ba
	kP = bb
	kQ = bc
	kR = bd
	kS = be
	kT = bf
	kU = bg
	kV = bh
	kW = bi
	kX = bj
	goto aj
ak:
	kB = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < kB {
		a4 = dg
		a5 = dh
		a6 = di
		a7 = dj
		a8 = dk
		a9 = dl
		ba = dm
		bb = dn
		bc = do
		bd = dp
		be = dq
		bf = dr
		bg = ds
		bh = dt
		bi = du
		bj = dv
		bk = dw
		goto n
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = kC
	if kC != 0 {
		a4 = dg
		a5 = dh
		a6 = di
		a7 = dj
		a8 = dk
		a9 = dl
		ba = dm
		bb = dn
		bc = do
		bd = dp
		be = dq
		bf = dr
		bg = ds
		bh = dt
		bi = du
		bj = dv
		bk = dw
		goto n
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
	a4 = dg
	a5 = dh
	a6 = di
	a7 = dj
	a8 = dk
	a9 = dl
	ba = dm
	bb = dn
	bc = do
	bd = dp
	be = dq
	bf = dr
	bg = ds
	bh = dt
	bi = du
	bj = dv
	bk = dw
	goto n
e:
	kx = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < kx {
		goto al
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = ky
	if ky != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
al:
	if aV == 0 {
		goto R
	}
	kz = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < kz {
		goto R
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = kA
	if kA != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
R:
	if bw == 0 {
		a4 = bx
		a5 = b
		a6 = e
		a7 = by
		a8 = bz
		a9 = P
		ba = A
		bb = bA
		bc = bB
		bd = o
		be = bC
		bf = bD
		bg = bE
		bh = bF
		bi = bG
		bj = bH
		bk = bI
		goto n
	}
	df = bw
	dg = bx
	dh = b
	di = e
	dj = by
	dk = bz
	dl = P
	dm = A
	dn = bA
	do = bB
	dp = o
	dq = bC
	dr = bD
	ds = bE
	dt = bF
	du = bG
	dv = bH
	dw = bI
	goto ak
c:
	bw = aH
	bx = aI
	aV = aJ
	a3 = aK
	by = aL
	bz = aM
	bA = aN
	bB = aO
	bC = aP
	bD = aQ
	bE = aR
	bF = aS
	bG = aT
	bH = 0
	bI = aU
	goto e
b:
	kw = 0
	aH = ap
	aI = kw
	aJ = aq
	aK = ar
	aL = as
	aM = at
	aN = au
	aO = av
	aP = aw
	aQ = ax
	aR = ay
	aS = az
	aT = aA
	aU = kw
	goto c
o:
	ap = 0
	aq = c4
	ar = c5
	as = c6
	at = c7
	au = c8
	av = c9
	aw = da
	ax = db
	ay = dc
	az = dd
	aA = de
	goto b
am:
	bv = 0
	c4 = bv
	c5 = kr
	c6 = bv
	c7 = bv
	c8 = ks
	c9 = bv
	da = bv
	db = bv
	dc = kt
	dd = ku
	de = kv
	goto o
S:
	kr = eQ
	ks = eR
	kt = 0
	ku = eS
	kv = eT
	goto am
an:
	kq = 0
	aH = kq
	aI = ke
	aJ = kf
	aK = kg
	aL = kh
	aM = ki
	aN = kj
	aO = kk
	aP = kl
	aQ = km
	aR = kn
	aS = ko
	aT = kp
	aU = kq
	goto c
ao:
	ce = 0
	ke = j8
	kf = ce
	kg = v
	kh = ce
	ki = ce
	kj = j9
	kk = ce
	kl = ce
	km = ka
	kn = kb
	ko = kc
	kp = kd
	goto an
f:
	j8 = b9
	j9 = ca
	ka = 0
	kb = cb
	kc = cc
	kd = cd
	goto ao
ap:
	j4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < j4 {
		goto aq
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = j5
	if j5 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aq:
	oT = Fn9908(m)
	a = m.M
	if oT != 0 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j3
	j6 = m.G1
	if a2 != 0 {
		goto b0
	}
	j7 = 24710
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j6 + j7
	oU = m.G25
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	oW = m.Env.PyErr_Format(m, oV, j6+49421, b+32)
	a = m.M
bZ:
	b8 = 0
	c4 = a2
	c5 = v
	c6 = b8
	c7 = b8
	c8 = eH
	c9 = b8
	da = b8
	db = b8
	dc = 0
	dd = c
	de = d
	goto o
T:
	kr = v
	ks = eP
	kt = c0
	ku = x
	kv = k
	goto am
ar:
	b9 = j1
	ca = j2
	cb = c0
	cc = x
	cd = k
	goto f
as:
	aG = 0
	df = jV
	dg = aG
	dh = b
	di = jW
	dj = aG
	dk = aG
	dl = P
	dm = A
	dn = jX
	do = aG
	dp = o
	dq = aG
	dr = aG
	ds = jY
	dt = jZ
	du = j0
	dv = aG
	dw = aG
	goto ak
at:
	jV = jQ
	jW = jR
	jX = jS
	jY = 0
	jZ = jT
	j0 = jU
	goto as
bW:
	dR = 0
	e = m.Env.PyList_New(m, dR)
	a = m.M
	if e != 0 {
		goto b2
	}
	cf = 895
	cg = dR
	goto m
bX:
	lO = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[571])))
	lP = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(lP)+72))
	if fd == 0 {
		goto b3
	}
	lQ = m.T0[fd].(func(*base.Module, int32, int32) int32)(m, aB, fc)
	a = m.M
	ag = lQ
b4:
	if ag != 0 {
		goto b5
	}
	dM = 0
	jQ = aB
	jR = dM
	jS = 894
	jT = dM
	jU = dM
	goto at
b3:
	lR = m.Env.PyObject_GetAttr(m, aB, fc)
	a = m.M
	ag = lR
	goto b4
b5:
	fe = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fe {
		goto au
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ff
	if ff != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
au:
	lS = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	lT = m.G43
	if lS == lT {
		goto b6
	}
	dP = 0
	fk = -2147483647
	bJ = ag
	fl = e5
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dP
	lU = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[572])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = lV
	bK = Fn9763(m, bJ, fl, fk)
	a = m.M
	Fn9747(m, dP)
	a = m.M
	fm = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < fm {
		goto av
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fn
	if fn != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
av:
	fo = 894
	dQ = 0
	if bK == dQ {
		cf = fo
		cg = dQ
		goto m
	}
	fp = 0
	Fn9806(m, bK, fp, fp)
	a = m.M
	fq = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < fq {
		cf = fo
		cg = dQ
		goto m
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = fr
	Q = 0
	fs = 894
	if fr != 0 {
		cf = fs
		cg = Q
		goto m
	}
	kJ = b
	kK = Q
	kL = Q
	kM = Q
	kN = P
	kO = A
	kP = fs
	kQ = Q
	kR = o
	kS = Q
	kT = Q
	kU = Q
	kV = Q
	kW = Q
	kX = bK
	goto aj
b6:
	dN = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	fg = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < fg {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = fg + 1
b8:
	fh = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < fh {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(dN))) = fh + 1
b9:
	fi = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fi {
		goto aw
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fj
	if fj != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aw:
	dP = dO
	fk = 2
	bJ = dN
	fl = b + 224
	goto b7
b2:
	ft = *(*int32)(unsafe.Add(a, uint32(o)+4))
	lW = m.G20
	if ft == lW {
		goto ca
	}
	lX = m.G21
	if ft != lX {
		goto cb
	}
ca:
	fu = 0
	fv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fv {
		v = o
		dS = fu
		cz = fu
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = fv + 1
	fw = 0
	v = o
	dS = fw
	cz = fw
ax:
	dT = 0
	H = dS
	c = dT
	d = dT
	bL = dT
g:
	if cz != 0 {
		goto cc
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	l4 = m.G20
	fz = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if lZ != l4 {
		goto cd
	}
	if fz <= H {
		goto p
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dU = *(*int32)(unsafe.Add(a, uint32(l5+H<<2)))
	fA = *(*int32)(unsafe.Add(a, uint32(dU)))
	if fA < 1073741824 {
		fC = fA
		dW = dU
		goto ay
	}
	dX = dU
az:
	n = dX
	bs = H + 1
ce:
	iW = *(*int32)(unsafe.Add(a, uint32(n)+4))
	of = m.G21
	if iW == of {
		goto cf
	}
	og = m.G20
	if iW != og {
		goto cg
	}
	iX = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if iX != 2 {
		b2 = iX
		goto aA
	}
	iY = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(iY)))
	iZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < iZ {
		i0 = iY
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = iZ + 1
	oh = *(*int32)(unsafe.Add(a, uint32(n)+12))
	i0 = oh
ch:
	eD = *(*int32)(unsafe.Add(a, uint32(i0)+4))
	i1 = *(*int32)(unsafe.Add(a, uint32(eD)))
	if i1 <= 1073741823 {
		eG = eD
		i8 = i1
		i9 = cY
		goto aB
	}
	b3 = eD
	b4 = cY
aC:
	ja = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ja {
		x = b3
		k = b4
		goto q
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jb
	if jb == 0 {
		jh = b3
		ji = n
		jj = b4
		goto aD
	}
	x = b3
	k = b4
q:
	if d == 0 {
		goto U
	}
	jk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jk {
		goto U
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jl
	if jl != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
	if c == 0 {
		goto V
	}
	jm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jm {
		goto V
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jn
	if jn != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
V:
	jo = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < jo {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = jo + 1
ci:
	jp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = jp
	os = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[551])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = k
	G = m.Env.PyObject_VectorcallMethod(m, ot, b+224, int32(-2147483647), jp)
	a = m.M
	jq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < jq {
		goto aE
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = jr
	if jr != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aE:
	eJ = 898
	c0 = 0
	if G == c0 {
		eP = eJ
		goto T
	}
	ou = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[573])))
	ov = m.G5
	if b6 != ov {
		goto cj
	}
	ow = m.G5
	if G != ow {
		goto r
	}
	b7 = 1
s:
	jv = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jv {
		goto aF
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jw
	if jw != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aF:
	if b7 == 0 {
		goto ck
	}
	oG = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[574])))
	oH = m.G5
	if eM == oH {
		goto cl
	}
	jx = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	oI = *(*int32)(unsafe.Add(a, uint32(jx)+84))
	oJ = m.G17
	if jx == oJ {
		goto aG
	}
	if oI&268435456 == 0 {
		goto aG
	}
cl:
	oK = m.Env.PyNumber_Remainder(m, eM, bo)
	a = m.M
	c1 = oK
cm:
	eN = 899
	if c1 == 0 {
		eP = eN
		goto T
	}
	N = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if N == 0 {
		j1 = c1
		j2 = eN
		goto ar
	}
	oM = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[573])))
	jy = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < jy {
		jz = eO
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(eO))) = jy + 1
	oN = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[573])))
	jz = oO
cn:
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = c1
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = jz
	jA = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if jA <= c2 {
		goto aH
	}
	if c2 <= jA>>1 {
		goto aH
	}
	jB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < jB {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = jB + 1
co:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c2 + 1
	oP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(oP+c2<<2))) = N
cp:
	jL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < jL {
		H = bs
		c = x
		d = k
		bL = 1
		goto g
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = jM
	jN = 1
	if jM != 0 {
		H = bs
		c = x
		d = k
		bL = jN
		goto g
	}
	jO = N
	jP = jN
cq:
	m.Env.X_Py_Dealloc(m, jO)
	a = m.M
	H = bs
	c = x
	d = k
	bL = jP
	goto g
cb:
	cy = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if cy == 0 {
		aX = 0
		R = b
		S = e
		T = aX
		U = aX
		V = P
		W = A
		X = 897
		Y = dR
		Z = o
		aa = aX
		ab = aX
		ac = aX
		ad = aX
		ae = aX
		goto a
	}
	lY = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(lY)+112))
	if fx != 0 {
		v = cy
		dS = -1
		cz = fx
		goto ax
	}
	fy = 0
	eQ = cy
	eR = 897
	eS = fy
	eT = fy
	goto S
p:
	fF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fF {
		goto aI
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fG
	if fG != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aI:
	if bL != 0 {
		goto t
	}
	l9 = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[574])))
	ma = m.G5
	if dY == ma {
		goto cr
	}
	fH = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	mb = *(*int32)(unsafe.Add(a, uint32(fH)+84))
	mc = m.G17
	if fH == mc {
		goto aJ
	}
	if mb&268435456 == 0 {
		goto aJ
	}
cr:
	md = m.Env.PyNumber_Remainder(m, dY, bo)
	a = m.M
	cA = md
cs:
	if cA != 0 {
		goto ct
	}
	fO = 907
	fP = 0
cu:
	bM = 0
	R = b
	S = e
	T = bM
	U = bM
	V = P
	W = A
	X = fO
	Y = fP
	Z = o
	aa = bM
	ab = bM
	ac = bM
	ad = c
	ae = d
	goto a
cc:
	fD = m.T0[cz].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if fD != 0 {
		n = fD
		bs = H
		goto ce
	}
	fE = m.Env.PyErr_Occurred(m)
	a = m.M
	if fE == 0 {
		goto p
	}
	l6 = m.G22
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	l8 = Fn9795(m, fE, l7)
	a = m.M
	if l8 != 0 {
		goto cv
	}
	eQ = v
	eR = 897
	eS = c
	eT = d
	goto S
ay:
	*(*int32)(unsafe.Add(a, uint32(dW))) = fC + 1
	dX = dW
	goto az
cd:
	if fz <= H {
		goto p
	}
	dV = *(*int32)(unsafe.Add(a, uint32(v+16+H<<2)))
	fB = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < fB {
		dX = dV
		goto az
	}
	fC = fB
	dW = dV
	goto ay
cv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
cw:
	mk = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[575])))
	ml = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(ml)+72))
	if fR == 0 {
		goto cx
	}
	mm = m.T0[fR].(func(*base.Module, int32, int32) int32)(m, y, fQ)
	a = m.M
	B = mm
cy:
	if B != 0 {
		goto cz
	}
	cC = 0
	R = b
	S = e
	T = cC
	U = cC
	V = P
	W = A
	X = 910
	Y = d0
	Z = o
	aa = cC
	ab = cC
	ac = f
	ad = c
	ae = d
	goto a
t:
	d0 = 0
	f = m.Env.PyList_New(m, d0)
	a = m.M
	if f != 0 {
		goto cw
	}
	fO = 909
	fP = d0
	goto cu
aJ:
	me = m.Env.PyUnicode_Format(m, dY, bo)
	a = m.M
	cA = me
	goto cs
ct:
	I = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if I == 0 {
		eQ = cA
		eR = 907
		eS = c
		eT = d
		goto S
	}
	mf = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[573])))
	fI = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < fI {
		fJ = dZ
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = fI + 1
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[573])))
	fJ = mh
cA:
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = cA
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fK <= cB {
		goto aK
	}
	if cB <= fK>>1 {
		goto aK
	}
	fL = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fL {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = fL + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cB + 1
	mi = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(mi+cB<<2))) = I
cC:
	fM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fM {
		goto t
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fN
	if fN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto t
aK:
	mj = m.Env.PyList_Append(m, e, I)
	a = m.M
	if mj != -1 {
		goto cC
	}
	jQ = I
	jR = e
	jS = 907
	jT = c
	jU = d
	goto at
cx:
	mn = m.Env.PyObject_GetAttr(m, y, fQ)
	a = m.M
	B = mn
	goto cy
cz:
	fS = *(*int32)(unsafe.Add(a, uint32(B)+4))
	mo = m.G20
	if fS == mo {
		goto cD
	}
	mp = m.G21
	if fS != mp {
		goto cE
	}
cD:
	fT = *(*int32)(unsafe.Add(a, uint32(B)))
	if fT <= 1073741823 {
		goto cF
	}
	h = B
	cH = 0
	bN = 0
W:
	bO = 0
	r = bO
	i = bO
	l = bO
	s = bO
	J = cH
	t = bO
h:
	if bN != 0 {
		goto cG
	}
	ms = *(*int32)(unsafe.Add(a, uint32(h)+4))
	mt = m.G20
	fY = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ms != mt {
		goto cH
	}
	if fY <= J {
		goto u
	}
	mu = *(*int32)(unsafe.Add(a, uint32(h)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(mu+J<<2)))
	fZ = *(*int32)(unsafe.Add(a, uint32(d2)))
	if fZ < 1073741824 {
		d4 = d2
		f1 = fZ
		goto aL
	}
	d5 = d2
aM:
	p = d5
	bq = J + 1
cI:
	gd = *(*int32)(unsafe.Add(a, uint32(p)+4))
	mC = m.G21
	if gd == mC {
		goto cJ
	}
	mD = m.G20
	if gd != mD {
		goto cK
	}
	ge = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if ge != 2 {
		bP = ge
		goto aN
	}
	gf = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(gf)))
	gg = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < gg {
		gh = gf
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = gg + 1
	mE = *(*int32)(unsafe.Add(a, uint32(p)+12))
	gh = mE
cL:
	d6 = *(*int32)(unsafe.Add(a, uint32(gh)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(d6)))
	if gi <= 1073741823 {
		d9 = d6
		gq = cI
		gr = gi
		goto aO
	}
	bQ = d6
	bR = cI
aP:
	gs = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gs {
		z = bQ
		g = bR
		goto v
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gt
	if gt == 0 {
		gA = p
		gB = bQ
		gC = bR
		goto aQ
	}
	z = bQ
	g = bR
v:
	if s == 0 {
		goto X
	}
	gD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gD {
		goto X
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gE
	if gE != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
X:
	if r == 0 {
		goto Y
	}
	gF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gF {
		goto Y
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gG
	if gG != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Y:
	gH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gH {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = gH + 1
cM:
	gI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = gI
	mP = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[551])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = g
	D = m.Env.PyObject_VectorcallMethod(m, mQ, b+212, int32(-2147483647), gI)
	a = m.M
	gJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gJ {
		goto aR
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gK
	if gK != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aR:
	ec = 911
	cK = 0
	if D == cK {
		ev = cK
		ew = ec
		goto aS
	}
	mR = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[552])))
	mS = m.G5
	if bT != mS {
		goto cN
	}
	mT = m.G5
	if D != mT {
		goto w
	}
	bU = 1
x:
	gP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gP {
		goto aT
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gQ
	if gQ != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aT:
	if bU == 0 {
		goto cO
	}
	cL = 0
	j = m.Env.PyList_New(m, cL)
	a = m.M
	if j != 0 {
		goto cP
	}
	ev = cL
	ew = 912
aS:
	ex = ev
	ey = z
	ez = ew
	eA = l
	eB = g
	eC = t
aU:
	c4 = ex
	c5 = h
	c6 = ey
	c7 = eC
	c8 = ez
	c9 = i
	da = eA
	db = eB
	dc = f
	dd = c
	de = d
	goto o
aV:
	if 1073741823 < d1 {
		h = cE
		cH = cF
		bN = cG
		goto W
	}
	fX = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fX
	if fX != 0 {
		h = cE
		cH = cF
		bN = cG
		goto W
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	h = cE
	cH = cF
	bN = cG
	goto W
cE:
	cD = m.Env.PyObject_GetIter(m, B)
	a = m.M
	if cD != 0 {
		goto cQ
	}
	jV = B
	jW = e
	jX = 910
	jY = f
	jZ = c
	j0 = d
	goto as
cF:
	fU = fT + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = fU
	fV = 0
	d1 = fU
	cE = B
	cF = fV
	cG = fV
	goto aV
cQ:
	mq = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(mq)+112))
	if fW == 0 {
		bp = 0
		ap = B
		aq = bp
		ar = cD
		as = bp
		at = bp
		au = 910
		av = bp
		aw = bp
		ax = bp
		ay = f
		az = c
		aA = d
		goto b
	}
	mr = *(*int32)(unsafe.Add(a, uint32(B)))
	d1 = mr
	cE = cD
	cF = -1
	cG = fW
	goto aV
aW:
	iS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < iS {
		goto aX
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = iT
	if iT != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aX:
	ob = Fn9908(m)
	a = m.M
	if ob != 0 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = iR
	iU = m.G1
	if aY != 0 {
		goto cS
	}
	iV = 24710
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = iU + iV
	oc = m.G25
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	oe = m.Env.PyErr_Format(m, od, iU+49421, b+128)
	a = m.M
cR:
	ke = aY
	kf = 0
	kg = h
	kh = r
	ki = t
	kj = ea
	kk = i
	kl = l
	km = s
	kn = f
	ko = c
	kp = d
	goto an
aY:
	ap = iP
	aq = cK
	ar = h
	as = z
	at = t
	au = iQ
	av = i
	aw = l
	ax = g
	ay = f
	az = c
	aA = d
	goto b
aZ:
	aH = e
	aI = 0
	aJ = iK
	aK = h
	aL = iL
	aM = iM
	aN = iN
	aO = i
	aP = j
	aQ = g
	aR = f
	aS = c
	aT = d
	aU = iO
	goto c
y:
	iK = u
	iL = aZ
	iM = aC
	iN = cW
	iO = cX
	goto aZ
a0:
	iG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iG {
		goto a1
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = iH
	if iH != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a1:
	n7 = Fn9908(m)
	a = m.M
	if n7 != 0 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = iF
	iI = m.G1
	if a0 != 0 {
		goto cV
	}
	iJ = 24710
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iI + iJ
	n8 = m.G25
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	oa = m.Env.PyErr_Format(m, n9, iI+49421, b+80)
	a = m.M
cU:
	aH = e
	aI = a0
	aJ = 0
	aK = h
	aL = aZ
	aM = aC
	aN = el
	aO = i
	aP = j
	aQ = g
	aR = f
	aS = c
	aT = d
	aU = 0
	goto c
a2:
	ap = e
	aq = 0
	ar = h
	as = q
	at = w
	au = iE
	av = i
	aw = j
	ax = g
	ay = f
	az = c
	aA = d
	goto b
a3:
	ex = iC
	ey = aE
	ez = iD
	eA = j
	eB = g
	eC = aF
	goto aU
a4:
	iC = cL
	iD = 918
	goto a3
cX:
	c4 = cT
	c5 = h
	c6 = aE
	c7 = aF
	c8 = ig
	c9 = a1
	da = j
	db = g
	dc = f
	dd = c
	de = d
	goto o
u:
	f4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < f4 {
		goto a5
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = f5
	if f5 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a5:
	my = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[575])))
	mz = *(*int32)(unsafe.Add(a, uint32(y)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(mz)+76))
	if f7 == 0 {
		goto cY
	}
	mA = m.T0[f7].(func(*base.Module, int32, int32, int32) int32)(m, y, f6, f)
	a = m.M
	f8 = mA
cZ:
	if 0 <= f8 {
		goto c0
	}
	R = b
	S = e
	T = r
	U = t
	V = P
	W = A
	X = 923
	Y = i
	Z = o
	aa = l
	ab = s
	ac = f
	ad = c
	ae = d
	goto a
cG:
	f2 = m.T0[bN].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if f2 != 0 {
		p = f2
		bq = J
		goto cI
	}
	f3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f3 == 0 {
		goto u
	}
	mv = m.G22
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	mx = Fn9795(m, f3, mw)
	a = m.M
	if mx != 0 {
		goto c1
	}
	ex = 0
	ey = r
	ez = 910
	eA = l
	eB = s
	eC = t
	goto aU
aL:
	*(*int32)(unsafe.Add(a, uint32(d4))) = f1 + 1
	d5 = d4
	goto aM
cH:
	if fY <= J {
		goto u
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(h+16+J<<2)))
	f0 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < f0 {
		d5 = d3
		goto aM
	}
	d4 = d3
	f1 = f0
	goto aL
c1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
cY:
	mB = m.Env.PyObject_SetAttr(m, y, f6, f)
	a = m.M
	f8 = mB
	goto cZ
c0:
	f9 = m.G5
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < ga {
		gc = f9
		goto c2
	}
	gb = m.G5
	*(*int32)(unsafe.Add(a, uint32(gb))) = ga + 1
	gc = gb
c2:
	bl = b
	ch = e
	ci = r
	cj = t
	ck = gc
	cl = A
	cm = i
	cn = o
	co = l
	cp = s
	cq = f
	cr = c
	cs = d
	goto bM
aQ:
	m.Env.X_Py_Dealloc(m, gA)
	a = m.M
	z = gB
	g = gC
	goto v
c3:
	gv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gv {
		goto a6
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gw
	if gw != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a6:
	mM = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(mM)+112))
	aY = m.T0[eb].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if aY != 0 {
		goto c4
	}
	iR = 0
	goto aW
a7:
	ap = p
	aq = 0
	ar = h
	as = r
	at = t
	au = gu
	av = i
	aw = l
	ax = s
	ay = f
	az = c
	aA = d
	goto b
cK:
	ea = 910
	C = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if C != 0 {
		goto c3
	}
	gu = ea
	goto a7
aO:
	*(*int32)(unsafe.Add(a, uint32(d9))) = gr + 1
	bQ = d9
	bR = gq
	goto aP
c5:
	cJ = *(*int32)(unsafe.Add(a, uint32(p)+16))
	gn = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < gn {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = gn + 1
c6:
	d8 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	gp = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741824 <= gp {
		bQ = d8
		bR = cJ
		goto aP
	}
	d9 = d8
	gq = cJ
	gr = gp
	goto aO
aN:
	if bP < 3 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	mF = m.G1
	mG = m.G25
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	mI = m.Env.PyErr_Format(m, mH, mF+98363, b+96)
	a = m.M
	gu = 910
	goto a7
cJ:
	gj = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if gj == 2 {
		goto c5
	}
	bP = gj
	goto aN
c7:
	d7 = 0
	gk = 910
	if !(d7 <= bP) {
		ap = p
		aq = d7
		ar = h
		as = r
		at = t
		au = gk
		av = i
		aw = l
		ax = s
		ay = f
		az = c
		aA = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bP
	gl = m.G1
	if bP == 1 {
		goto c8
	}
	gm = 24710
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gl + gm
	mJ = m.G25
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)))
	mL = m.Env.PyErr_Format(m, mK, gl+49421, b+112)
	a = m.M
	ap = p
	aq = d7
	ar = h
	as = r
	at = t
	au = gk
	av = i
	aw = l
	ax = s
	ay = f
	az = c
	aA = d
	goto b
c8:
	gm = 98896
	goto c9
c4:
	bS = m.T0[eb].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if bS == 0 {
		iR = 1
		goto aW
	}
	gx = 0
	mN = m.T0[eb].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	mO = Fn9907(m, mN, 2)
	a = m.M
	if !(gx <= mO) {
		aH = gx
		aI = aY
		aJ = bS
		aK = h
		aL = r
		aM = t
		aN = ea
		aO = i
		aP = l
		aQ = s
		aR = f
		aS = c
		aT = d
		aU = C
		goto c
	}
	gy = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gy {
		z = bS
		g = aY
		goto v
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gz
	if gz != 0 {
		z = bS
		g = aY
		goto v
	}
	gA = C
	gB = bS
	gC = aY
	goto aQ
da:
	m2 = m.Env.PyUnicode_Equal(m, D, bT)
	a = m.M
	bU = base.B2i32(m2 != 0)
	goto x
w:
	ah = m.Env.PyObject_RichCompare(m, D, bT, int32(2))
	a = m.M
	if ah == 0 {
		iP = D
		iQ = ec
		goto aY
	}
	mX = m.G31
	if ah == mX {
		goto a8
	}
	mY = m.G30
	if ah == mY {
		goto a8
	}
	mZ = m.G5
	if ah != mZ {
		goto db
	}
a8:
	m0 = m.G31
	ee = base.B2i32(ah == m0)
dc:
	gL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gL {
		goto a9
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gM
	if gM != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a9:
	gN = 0
	if gN <= ee {
		bU = ee
		goto x
	}
	gO = 0
	aH = D
	aI = gO
	aJ = gO
	aK = h
	aL = z
	aM = t
	aN = ec
	aO = i
	aP = l
	aQ = g
	aR = f
	aS = c
	aT = d
	aU = gN
	goto c
cN:
	ed = *(*int32)(unsafe.Add(a, uint32(D)+4))
	mU = m.G35
	if ed == mU {
		goto w
	}
	mV = m.G36
	if ed != mV {
		goto dd
	}
	if D != bT {
		goto w
	}
	bU = 1
	goto x
dd:
	mW = m.G17
	if ed != mW {
		goto w
	}
	if D != bT {
		goto da
	}
	bU = 1
	goto x
db:
	m1 = m.Env.PyObject_IsTrue(m, ah)
	a = m.M
	ee = m1
	goto dc
ba:
	goto cX
bb:
	m.Env.X_Py_Dealloc(m, ix)
	a = m.M
	r = iy
	i = iB
	l = iz
	s = g
	J = bq
	t = iA
	goto h
bc:
	iv = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < iv {
		r = aE
		i = a1
		l = j
		s = g
		J = bq
		t = aF
		goto h
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = iw
	if iw != 0 {
		r = aE
		i = a1
		l = j
		s = g
		J = bq
		t = aF
		goto h
	}
	ix = an
	iy = aE
	iz = j
	iA = aF
	iB = a1
	goto bb
cO:
	io = 922
	L = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if L == 0 {
		ev = cK
		ew = io
		goto aS
	}
	ip = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ip {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ip + 1
de:
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = g
	iq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iq {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = iq + 1
df:
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = z
	ir = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ir <= cV {
		goto bd
	}
	if cV <= ir>>1 {
		goto bd
	}
	is = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < is {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = is + 1
dg:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cV + 1
	n5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(n5+cV<<2))) = L
dh:
	it = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < it {
		r = z
		s = g
		J = bq
		goto h
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = iu
	if iu != 0 {
		r = z
		s = g
		J = bq
		goto h
	}
	ix = L
	iy = z
	iz = l
	iA = t
	iB = i
	goto bb
cP:
	if l == 0 {
		goto Z
	}
	gR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gR {
		goto Z
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gS
	if gS != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Z:
	ef = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ef {
		gU = ef
		goto di
	}
	gT = ef + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = gT
	gU = gT
di:
	m3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if m3 < 1 {
		eq = gU
		aE = z
		aF = t
		goto dj
	}
	gV = 0
	aZ = z
	gW = gV
	eg = gV
	aC = t
dk:
	m4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	u = *(*int32)(unsafe.Add(a, uint32(m4+eg)))
	gX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gX {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = gX + 1
dl:
	gY = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m5 = m.G21
	if gY == m5 {
		goto dm
	}
	m6 = m.G20
	if gY != m6 {
		goto dn
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if gZ != 2 {
		bV = gZ
		goto be
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(g0)))
	g1 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < g1 {
		g2 = g0
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = g1 + 1
	m7 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	g2 = m7
do:
	eh = *(*int32)(unsafe.Add(a, uint32(g2)+4))
	g3 = *(*int32)(unsafe.Add(a, uint32(eh)))
	if g3 <= 1073741823 {
		ek = eh
		ha = g3
		hb = cM
		goto bf
	}
	bW = eh
	bX = cM
bg:
	hc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hc {
		q = bW
		w = bX
		goto z
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hd
	if hd == 0 {
		hi = u
		hj = bW
		hk = bX
		goto bh
	}
	q = bW
	w = bX
z:
	if aC == 0 {
		goto aa
	}
	hl = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < hl {
		goto aa
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = hm
	if hm != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aa:
	hn = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hn {
		goto bi
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ho
	if ho != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bi:
	ni = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[557])))
	nj = m.G5
	if bZ != nj {
		goto dp
	}
	nk = m.G5
	if q != nk {
		goto A
	}
ab:
	hN = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if hN <= cS {
		goto bj
	}
	if cS <= hN>>1 {
		goto bj
	}
	hO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hO {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = hO + 1
dq:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = cS + 1
	nI = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(nI+cS<<2))) = w
B:
	hP = gW + 1
	nK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if hP < nK {
		aZ = q
		gW = hP
		eg = eg + 4
		aC = w
		goto dk
	}
	nL = *(*int32)(unsafe.Add(a, uint32(e)))
	eq = nL
	aE = q
	aF = w
dj:
	if 1073741823 < eq {
		goto bk
	}
	hQ = eq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hQ
	if hQ != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bk:
	hR = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[559])))
	er = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[563])))
	nN = *(*int32)(unsafe.Add(a, uint32(er)+12))
	b0 = m.Env.X_PyDict_GetItem_KnownHash(m, nM, er, nN)
	a = m.M
	if b0 == 0 {
		goto dr
	}
	hS = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < hS {
		al = b0
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = hS + 1
	al = b0
bl:
	nR = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[564])))
	nS = *(*int32)(unsafe.Add(a, uint32(al)+4))
	hW = *(*int32)(unsafe.Add(a, uint32(nS)+72))
	if hW == 0 {
		goto ds
	}
	nT = m.T0[hW].(func(*base.Module, int32, int32) int32)(m, al, hV)
	a = m.M
	am = nT
dt:
	hX = 918
	if am != 0 {
		goto du
	}
	hY = 0
	aH = hY
	aI = hY
	aJ = cL
	aK = h
	aL = aE
	aM = aF
	aN = hX
	aO = i
	aP = j
	aQ = g
	aR = f
	aS = c
	aT = d
	aU = al
	goto c
bh:
	m.Env.X_Py_Dealloc(m, hi)
	a = m.M
	q = hj
	w = hk
	goto z
dn:
	el = 913
	E = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if E != 0 {
		goto dv
	}
	cW = el
	cX = 0
	goto y
bf:
	*(*int32)(unsafe.Add(a, uint32(ek))) = ha + 1
	bW = ek
	bX = hb
	goto bg
dw:
	cN = *(*int32)(unsafe.Add(a, uint32(u)+16))
	g8 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < g8 {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = g8 + 1
dx:
	ej = *(*int32)(unsafe.Add(a, uint32(u)+20))
	g9 = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741824 <= g9 {
		bW = ej
		bX = cN
		goto bg
	}
	ek = ej
	ha = g9
	hb = cN
	goto bf
be:
	if bV < 3 {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	m8 = m.G1
	m9 = m.G25
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	nb = m.Env.PyErr_Format(m, na, m8+98363, b+48)
	a = m.M
	cW = 913
	cX = 0
	goto y
dm:
	g4 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if g4 == 2 {
		goto dw
	}
	bV = g4
	goto be
dy:
	ei = 0
	g5 = 913
	if bV < ei {
		cW = g5
		cX = ei
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bV
	g6 = m.G1
	if bV == 1 {
		goto dz
	}
	g7 = 24710
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g6 + g7
	nc = m.G25
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	ne = m.Env.PyErr_Format(m, nd, g6+49421, b+64)
	a = m.M
	cW = g5
	cX = ei
	goto y
dz:
	g7 = 98896
	goto dA
dv:
	he = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < he {
		goto bm
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hf
	if hf != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bm:
	nf = *(*int32)(unsafe.Add(a, uint32(E)+4))
	em = *(*int32)(unsafe.Add(a, uint32(nf)+112))
	a0 = m.T0[em].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if a0 == 0 {
		iF = 0
		goto a0
	}
	bY = m.T0[em].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if bY == 0 {
		iF = 1
		goto a0
	}
	ng = m.T0[em].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	nh = Fn9907(m, ng, 2)
	a = m.M
	if !(0 <= nh) {
		bw = e
		bx = a0
		aV = 0
		a3 = h
		by = aZ
		bz = aC
		bA = el
		bB = i
		bC = j
		bD = g
		bE = f
		bF = c
		bG = d
		bH = E
		bI = bY
		goto e
	}
	hg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hg {
		q = bY
		w = a0
		goto z
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hh
	if hh != 0 {
		q = bY
		w = a0
		goto z
	}
	hi = E
	hj = bY
	hk = a0
	goto bh
bn:
	if ht != 0 {
		goto ab
	}
	nu = m.G1
	ep = 917
	cO = 0
	cP = m.Env.PyObject_Str(m, w)
	a = m.M
	if cP == cO {
		goto bo
	}
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[576])))
	nw = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	nx = m.G17
	if nw == nx {
		aj = cP
		goto dB
	}
	hu = Fn9885(m, cP, nv)
	a = m.M
	if hu == 0 {
		goto bo
	}
	aj = hu
dB:
	ny = m.G1
	cQ = m.Env.PyObject_Str(m, q)
	a = m.M
	if cQ == 0 {
		goto bp
	}
	nz = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[576])))
	nA = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	nB = m.G17
	if nA == nB {
		aD = cQ
		goto dC
	}
	hv = Fn9885(m, cQ, nz)
	a = m.M
	if hv == 0 {
		goto bp
	}
	aD = hv
dC:
	nC = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[577])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = nD
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aj
	hw = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aD
	nE = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	nF = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	hx = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	hy = 25
	hz = 31
	hA = 2
	hB = 7
	ak = Fn9886(m, b+224, 3, nE+nF+1, hx<<(uint(hy)%32)>>(uint(hz)%32)+int32(uint32(hx)>>(uint(hA)%32))&hB|(hw<<(uint(hy)%32)>>(uint(hz)%32)+int32(uint32(hw)>>(uint(hA)%32))&hB))
	a = m.M
	if ak != 0 {
		goto dD
	}
	bw = e
	bx = 0
	aV = aj
	a3 = h
	by = q
	bz = w
	bA = ep
	bB = i
	bC = j
	bD = g
	bE = f
	bF = c
	bG = d
	bH = cO
	bI = aD
	goto e
A:
	hp = 914
	ai = m.Env.PyObject_RichCompare(m, q, bZ, int32(2))
	a = m.M
	if ai == 0 {
		iE = hp
		goto a2
	}
	np = m.G31
	if ai == np {
		goto bq
	}
	nq = m.G30
	if ai == nq {
		goto bq
	}
	nr = m.G5
	if ai != nr {
		goto dE
	}
bq:
	ns = m.G31
	eo = base.B2i32(ai == ns)
dF:
	hq = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hq {
		goto br
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hr
	if hr != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
br:
	hs = 0
	if hs <= eo {
		ht = eo
		goto bn
	}
	iK = 0
	iL = q
	iM = w
	iN = hp
	iO = hs
	goto aZ
dp:
	en = *(*int32)(unsafe.Add(a, uint32(q)+4))
	nl = m.G35
	if en == nl {
		goto A
	}
	nm = m.G36
	if en != nm {
		goto dG
	}
	if q == bZ {
		goto ab
	}
	goto A
dG:
	nn = m.G17
	if en != nn {
		goto A
	}
	if q == bZ {
		goto ab
	}
	no = m.Env.PyUnicode_Equal(m, q, bZ)
	a = m.M
	ht = base.B2i32(no != 0)
	goto bn
dE:
	nt = m.Env.PyObject_IsTrue(m, ai)
	a = m.M
	eo = nt
	goto dF
bs:
	hM = 0
	bw = e
	bx = hM
	aV = hL
	a3 = h
	by = q
	bz = w
	bA = ep
	bB = i
	bC = j
	bD = g
	bE = f
	bF = c
	bG = d
	bH = cO
	bI = hM
	goto e
bo:
	hL = 0
	goto bs
bp:
	hL = aj
	goto bs
dD:
	hC = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hC {
		goto bt
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hD
	if hD != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bt:
	hE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hE {
		goto bu
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = hF
	if hF != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bu:
	hG = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if hG <= cR {
		goto bv
	}
	if cR <= hG>>1 {
		goto bv
	}
	hH = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hH {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = hH + 1
dH:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = cR + 1
	nG = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(nG+cR<<2))) = ak
dI:
	hJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hJ {
		goto B
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hK
	if hK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto B
bv:
	nH = m.Env.PyList_Append(m, j, ak)
	a = m.M
	if nH != -1 {
		goto dI
	}
	hI = 0
	bw = e
	bx = ak
	aV = hI
	a3 = h
	by = q
	bz = w
	bA = ep
	bB = i
	bC = j
	bD = g
	bE = f
	bF = c
	bG = d
	bH = cO
	bI = hI
	goto e
bj:
	nJ = m.Env.PyList_Append(m, j, w)
	a = m.M
	if nJ != -1 {
		goto B
	}
	iE = 915
	goto a2
dr:
	hT = m.Env.PyErr_Occurred(m)
	a = m.M
	if hT == 0 {
		goto dJ
	}
	nO = m.G11
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	nQ = m.Env.PyErr_GivenExceptionMatches(m, hT, nP)
	a = m.M
	if nQ == 0 {
		goto a4
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dJ:
	hU = Fn9774(m, er)
	a = m.M
	if hU == 0 {
		goto a4
	}
	al = hU
	goto bl
ds:
	nU = m.Env.PyObject_GetAttr(m, al, hV)
	a = m.M
	am = nU
	goto dt
du:
	hZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hZ {
		goto bw
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = h0
	if h0 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bw:
	nV = *(*int32)(unsafe.Add(a, uint32(am)+4))
	nW = m.G43
	if nV == nW {
		goto dK
	}
	b1 = am
	h5 = -2147483647
	br = 0
	h6 = b + 216
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = br
	a1 = Fn9763(m, b1, h6, h5)
	a = m.M
	if br == 0 {
		goto ac
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < h7 {
		goto ac
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = h8
	if h8 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ac:
	h9 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < h9 {
		goto bx
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = ia
	if ia != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
bx:
	cT = 0
	if a1 == cT {
		iC = cT
		iD = hX
		goto a3
	}
	if i == 0 {
		goto ad
	}
	ib = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ib {
		goto ad
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ic
	if ic != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ad:
	nX = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[578])))
	nY = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ie = *(*int32)(unsafe.Add(a, uint32(nY)+72))
	if ie == 0 {
		goto dM
	}
	nZ = m.T0[ie].(func(*base.Module, int32, int32) int32)(m, y, id)
	a = m.M
	K = nZ
dN:
	ig = 919
	if K == 0 {
		goto ba
	}
	ih = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ih {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ih + 1
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g
	n1 = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[579])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = K
	an = m.Env.PyObject_VectorcallMethod(m, n2, b+212, int32(-2147483645), int32(0))
	a = m.M
	ii = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ii {
		goto ae
	}
	eu = ii + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eu
	if eu != 0 {
		ik = eu
		goto dP
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	ij = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ij {
		goto ae
	}
	ik = ij
dP:
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = il
	if il != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ae:
	if an == 0 {
		goto ba
	}
	im = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if im <= cU {
		goto by
	}
	if cU <= im>>1 {
		goto by
	}
	in = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < in {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = in + 1
dQ:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cU + 1
	n3 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(n3+cU<<2))) = an
	goto bc
dK:
	es = *(*int32)(unsafe.Add(a, uint32(am)+8))
	et = *(*int32)(unsafe.Add(a, uint32(am)+12))
	h1 = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < h1 {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = h1 + 1
dR:
	h2 = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < h2 {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = h2 + 1
dS:
	h3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < h3 {
		goto bz
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = h4
	if h4 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bz:
	b1 = es
	h5 = 2
	br = et
	h6 = b + 212
	goto dL
dM:
	n0 = m.Env.PyObject_GetAttr(m, y, id)
	a = m.M
	K = n0
	goto dN
by:
	n4 = m.Env.PyList_Append(m, f, an)
	a = m.M
	if n4 != -1 {
		goto bc
	}
	ap = an
	aq = cT
	ar = h
	as = aE
	at = aF
	au = ig
	av = a1
	aw = j
	ax = g
	ay = f
	az = c
	aA = d
	goto b
bd:
	n6 = m.Env.PyList_Append(m, f, L)
	a = m.M
	if n6 == -1 {
		iP = L
		iQ = io
		goto aY
	}
	goto dh
cV:
	iJ = 98896
	goto cW
cS:
	iV = 98896
	goto cT
aD:
	m.Env.X_Py_Dealloc(m, ji)
	a = m.M
	x = jh
	k = jj
	goto q
cg:
	eH = 897
	F = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if F != 0 {
		goto dT
	}
	b9 = n
	ca = eH
	cb = 0
	cc = c
	cd = d
	goto f
aB:
	*(*int32)(unsafe.Add(a, uint32(eG))) = i8 + 1
	b3 = eG
	b4 = i9
	goto aC
dU:
	cZ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	i6 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < i6 {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = i6 + 1
dV:
	eF = *(*int32)(unsafe.Add(a, uint32(n)+20))
	i7 = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741824 <= i7 {
		b3 = eF
		b4 = cZ
		goto aC
	}
	eG = eF
	i8 = i7
	i9 = cZ
	goto aB
aA:
	if b2 < 3 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	oi = m.G1
	oj = m.G25
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	ol = m.Env.PyErr_Format(m, ok, oi+98363, b)
	a = m.M
	b9 = n
	ca = 897
	cb = 0
	cc = c
	cd = d
	goto f
cf:
	i2 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if i2 == 2 {
		goto dU
	}
	b2 = i2
	goto aA
dW:
	eE = 0
	i3 = 897
	if b2 < eE {
		b9 = n
		ca = i3
		cb = eE
		cc = c
		cd = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b2
	i4 = m.G1
	if b2 == 1 {
		goto dX
	}
	i5 = 24710
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i4 + i5
	om = m.G25
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	oo = m.Env.PyErr_Format(m, on, i4+49421, b+16)
	a = m.M
	b9 = n
	ca = i3
	cb = eE
	cc = c
	cd = d
	goto f
dX:
	i5 = 98896
	goto dY
dT:
	jc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jc {
		goto bA
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jd
	if jd != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bA:
	op = *(*int32)(unsafe.Add(a, uint32(F)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(op)+112))
	a2 = m.T0[eI].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	if a2 == 0 {
		j3 = 0
		goto ap
	}
	b5 = m.T0[eI].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	if b5 == 0 {
		j3 = 1
		goto ap
	}
	je = 0
	oq = m.T0[eI].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	or = Fn9907(m, oq, 2)
	a = m.M
	if !(je <= or) {
		bt = 0
		aH = b5
		aI = bt
		aJ = a2
		aK = v
		aL = bt
		aM = bt
		aN = eH
		aO = bt
		aP = bt
		aQ = bt
		aR = je
		aS = c
		aT = d
		aU = F
		goto c
	}
	jf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < jf {
		x = b5
		k = a2
		goto q
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = jg
	if jg != 0 {
		x = b5
		k = a2
		goto q
	}
	jh = b5
	ji = F
	jj = a2
	goto aD
dZ:
	oF = m.Env.PyUnicode_Equal(m, G, b6)
	a = m.M
	b7 = base.B2i32(oF != 0)
	goto s
r:
	ao = m.Env.PyObject_RichCompare(m, G, b6, int32(2))
	a = m.M
	if ao == 0 {
		j1 = G
		j2 = eJ
		goto ar
	}
	oA = m.G31
	if ao == oA {
		goto bB
	}
	oB = m.G30
	if ao == oB {
		goto bB
	}
	oC = m.G5
	if ao != oC {
		goto d0
	}
bB:
	oD = m.G31
	eL = base.B2i32(ao == oD)
d1:
	js = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < js {
		goto bC
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = jt
	if jt != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bC:
	ju = 0
	if ju <= eL {
		b7 = eL
		goto s
	}
	j8 = G
	j9 = eJ
	ka = ju
	kb = 0
	kc = x
	kd = k
	goto ao
cj:
	eK = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ox = m.G35
	if eK == ox {
		goto r
	}
	oy = m.G36
	if eK != oy {
		goto d2
	}
	if G != b6 {
		goto r
	}
	b7 = 1
	goto s
d2:
	oz = m.G17
	if eK != oz {
		goto r
	}
	if G != b6 {
		goto dZ
	}
	b7 = 1
	goto s
d0:
	oE = m.Env.PyObject_IsTrue(m, ao)
	a = m.M
	eL = oE
	goto d1
bD:
	bu = 0
	ap = jJ
	aq = bu
	ar = v
	as = bu
	at = bu
	au = jK
	av = bu
	aw = bu
	ax = bu
	ay = c0
	az = x
	aA = k
	goto b
ck:
	jC = 902
	O = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if O == 0 {
		eP = jC
		goto T
	}
	jD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < jD {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = jD + 1
d3:
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = k
	jE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jE {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = jE + 1
d4:
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = x
	jF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if jF <= c3 {
		goto bE
	}
	if c3 <= jF>>1 {
		goto bE
	}
	jG = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < jG {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = jG + 1
d5:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c3 + 1
	oR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(oR+c3<<2))) = O
d6:
	jH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < jH {
		H = bs
		c = x
		d = k
		goto g
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = jI
	if jI != 0 {
		H = bs
		c = x
		d = k
		goto g
	}
	jO = O
	jP = bL
	goto cq
aG:
	oL = m.Env.PyUnicode_Format(m, eM, bo)
	a = m.M
	c1 = oL
	goto cm
aH:
	oQ = m.Env.PyList_Append(m, e, N)
	a = m.M
	if oQ != -1 {
		goto cp
	}
	jJ = N
	jK = eN
	goto bD
bE:
	oS = m.Env.PyList_Append(m, e, O)
	a = m.M
	if oS == -1 {
		jJ = O
		jK = jC
		goto bD
	}
	goto d6
b0:
	j7 = 98896
	goto b1
}
