//go:build !arm64 && !amd64

package p53

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p52"
	"unsafe"
)

func Fn1107(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, i, j, k, l, d, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, E, F, G, c, H, e, I, J, f int32
	var g, h int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		goto b
	}
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[0])))
	k = m.G5
	l = m.Env.PyDict_SetItem(m, b, j, k)
	a = m.M
	if l < 0 {
		goto a
	}
	d = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[1])))
	o = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[2])))
	p = m.Env.PyDict_SetItem(m, b, n, o)
	a = m.M
	if p < 0 {
		goto a
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[3])))
	s = m.G5
	t = m.Env.PyDict_SetItem(m, b, r, s)
	a = m.M
	if t < 0 {
		goto a
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4])))
	w = m.G10
	x = m.Env.PyDict_SetItem(m, b, v, w)
	a = m.M
	if x < 0 {
		goto a
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[5])))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	C = m.Env.PyDict_SetItem(m, b, z, B)
	a = m.M
	if C < 0 {
		goto a
	}
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[6])))
	F = m.G5
	G = m.Env.PyDict_SetItem(m, b, E, F)
	a = m.M
	if G < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	H = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < e {
		goto c
	}
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(I))) = e + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = J
	return c
b:
	h = m.G1
	Fn1109(m, h+80702, 41, h+1554)
	a = m.M
	return 0
a:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn2637(m *base.Module) int32 {
	a := m.M
	var bX, b, aA, bY, aB, T, bZ, b0, b1, b2, b3, b4, aC, H, b5, b6 int32
	var b7, b8, b9, ca, cb, aD, an, cc, cd, ce, aE, ao, cf, cg, ch, aF int32
	var ap, ci, cj, ck, aG, U, cl, cm, cn, co, cp, cq, aH, aj, cr, cs int32
	var ct, cu, aI, ac, cv, cw, cx, cy, cz, aJ, s, cA, cB, cC, cD, cE int32
	var cF, cG, cH, cI, cJ, aK, o, cK, cL, cM, cN, cO, cP, cQ, cR, cS int32
	var cT, cU, aL, i, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6 int32
	var c7, aM, t, c8, c9, da, db, dc, dd, de, df, dg, dh, aN, h, di int32
	var dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, aO, I, dw int32
	var dx, dy, dz, dA, dB, dC, aP, u, dD, dE, dF, dG, dH, dI, dJ, dK int32
	var dL, aQ, p, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, aR, j int32
	var dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, aS, q, ea int32
	var eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, aT, ad, el, em, en, eo int32
	var ep, aU, aV, eq, aW, A, er, es, et, eu, ev, ew, ex, ey, ez, aX int32
	var ak, eA, eB, eC, eD, aY, aq, eE, eF, eG, aZ, V, eH, eI, eJ, eK int32
	var eL, eM, a0, W, eN, eO, eP, eQ, eR, eS, a1, ar, eT, eU, eV, a2 int32
	var B, eW, eX, eY, eZ, e0, e1, e2, e3, e4, a3, X, e5, e6, e7, e8 int32
	var e9, fa, a4, E, fb, fc, fd, fe, ff, fg, fh, fi, a5, v, fj, fk int32
	var fl, fm, fn, fo, fp, fq, fr, fs, a6, J, ft, fu, fv, fw, fx, fy int32
	var fz, a7, w, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, a8, K, fK int32
	var fL, fM, fN, fO, fP, fQ, a9, as, fR, fS, fT, ba, Y, fU, fV, fW int32
	var fX, fY, fZ, bb, L, f0, f1, f2, f3, f4, f5, f6, bc, Z, f7, f8 int32
	var f9, ga, gb, gc, bd, x, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm int32
	var be, aa, gn, gp, gq, gr, gs, gt, bf, y, gu, gv, gw, gx, gy, gz int32
	var gA, gB, gC, gD, bg, r, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN int32
	var gO, bh, ae, gP, gQ, gR, gS, gT, bi, N, gU, gV, gW, gX, gY, gZ int32
	var g0, bj, ab, g1, g2, g3, g4, g5, g6, bk, O, g7, g8, g9, ha, hb int32
	var hc, bl, k, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, bm, P int32
	var ho, hp, hq, hr, hs, ht, bn, l, hu, hv, hw, hx, hy, hz, hA, hB int32
	var hC, hD, hE, hF, bo, f, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP int32
	var hQ, hR, hS, hT, hU, bp, z, hV, hW, hX, hY, hZ, h0, h1, h2, bq int32
	var C, h3, h4, h5, h6, h7, h8, h9, ia, ib, br, g, ic, id, ie, ig int32
	var ih, ii, ij, ik, il, im, in, io, ip, iq, ir, bs, af, is, it, iu int32
	var iv, iw, bt, Q, ix, iy, iz, iA, iB, iC, iD, bu, al, iE, iF, iG int32
	var iH, bv, D, iI, iJ, iK, iL, iM, iN, iO, iP, bw, F, iQ, iR, iS int32
	var iT, iU, iV, iW, iX, bx, R, iY, iZ, i0, i1, i2, i3, by, G, i4 int32
	var i5, i6, i7, i8, i9, ja, jb, bz, ag, jc, jd, je, jf, jg, bA, n int32
	var jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, jr, js, bB, at, jt, ju int32
	var jv, bC, ah, jw, jx, jy, jz, jA, bD, av, jB, jC, bE, bF, bG, au int32
	var jD, jE, jF, bH, aw, jG, jH, bI, e, jI, jJ, jK, jL, jM, jN, jO int32
	var jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4 int32
	var j5, j6, j7, bJ, am, j8, j9, ka, kb, bK, kc, kd, bL, bM, bN, ax int32
	var bO, S, ke, kf, kg, kh, ki, kj, kk, bP, ay, kl, km, bQ, az, kn int32
	var bR, d, ko, kp, kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB int32
	var kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR int32
	var kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7 int32
	var k8, k9, la, lb, lc, ld, le, lf, lg, lh, li, lj, lk, bS, ai, ll int32
	var lm, ln, lo, lp, bT, c, lq, lr, ls, lt, lu, lv, lw, lx, ly, lz int32
	var lA, lB, lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP int32
	var lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l0, l1, l2, l3, l4, l5 int32
	var l6, l7, l8, l9, ma, mb, mc, md, me, mf, mg, mh, mi, mj, mk, ml int32
	var mm, mn, mo, mp, mq, mr, ms, mt, mu, mv, mw, mx, my, mz, mA, mB int32
	var mC, mD, mE, mF, mG, mH, mI, mJ, mK, mL, mM, mN, mO, mP, mQ, mR int32
	var mS, mT, mU, mV, mW, mX, mY, mZ, m0, m1, bU, bV int32
	var m2, m3, m4, m5, m6, m7, m8, m9, na, nb, nc, nd, ne, nf, ng, nh int64
	var ni, nj, bW, nk int64
	bX = m.G0
	b = bX - 448
	m.G0 = b
	aA = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bY
	aB = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[8]))) = aB
	if aB == 0 {
		goto a
	}
	T = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b4
	aC = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[14]))) = aC
	if aC == 0 {
		goto a
	}
	H = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cb
	aD = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[16]))) = aD
	if aD == 0 {
		goto a
	}
	an = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ce
	aE = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[18]))) = aE
	if aE == 0 {
		goto a
	}
	ao = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ch
	aF = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[20]))) = aF
	if aF == 0 {
		goto a
	}
	ap = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ck
	aG = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[23]))) = aG
	if aG == 0 {
		goto a
	}
	U = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cq
	aH = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[27]))) = aH
	if aH == 0 {
		goto a
	}
	aj = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cu
	aI = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[29]))) = aI
	if aI == 0 {
		goto a
	}
	ac = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cz
	aJ = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[31]))) = aJ
	if aJ == 0 {
		goto a
	}
	s = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cJ
	aK = m.Env.PyTuple_FromArray(m, b, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[37]))) = aK
	if aK == 0 {
		goto a
	}
	o = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cU
	aL = m.Env.PyTuple_FromArray(m, b, int32(11))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[39]))) = aL
	if aL == 0 {
		goto a
	}
	i = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c7
	aM = m.Env.PyTuple_FromArray(m, b, int32(13))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[42]))) = aM
	if aM == 0 {
		goto a
	}
	t = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = da
	db = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = de
	df = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dh
	aN = m.Env.PyTuple_FromArray(m, b, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[43]))) = aN
	if aN == 0 {
		goto a
	}
	h = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = di
	dj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dv
	aO = m.Env.PyTuple_FromArray(m, b, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[53]))) = aO
	if aO == 0 {
		goto a
	}
	I = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dC
	aP = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[54]))) = aP
	if aP == 0 {
		goto a
	}
	u = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dI
	m2 = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = m2
	dJ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dL
	aQ = m.Env.PyTuple_FromArray(m, b, int32(11))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[56]))) = aQ
	if aQ == 0 {
		goto a
	}
	p = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dW
	aR = m.Env.PyTuple_FromArray(m, b, int32(11))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[59]))) = aR
	if aR == 0 {
		goto a
	}
	j = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d9
	aS = m.Env.PyTuple_FromArray(m, b, int32(13))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[61]))) = aS
	if aS == 0 {
		goto a
	}
	q = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ek
	aT = m.Env.PyTuple_FromArray(m, b, int32(11))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[62]))) = aT
	if aT == 0 {
		goto a
	}
	ad = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = el
	em = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = em
	en = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ep
	aU = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[64]))) = aU
	if aU == 0 {
		goto a
	}
	aV = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eq
	aW = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[66]))) = aW
	if aW == 0 {
		goto a
	}
	A = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = er
	es = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = es
	et = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ez
	aX = m.Env.PyTuple_FromArray(m, b, int32(9))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[70]))) = aX
	if aX == 0 {
		goto a
	}
	ak = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eD
	aY = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[71]))) = aY
	if aY == 0 {
		goto a
	}
	aq = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eG
	aZ = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[72]))) = aZ
	if aZ == 0 {
		goto a
	}
	V = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eM
	a0 = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[74]))) = a0
	if a0 == 0 {
		goto a
	}
	W = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eS
	a1 = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[76]))) = a1
	if a1 == 0 {
		goto a
	}
	ar = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eV
	a2 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[79]))) = a2
	if a2 == 0 {
		goto a
	}
	B = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e4
	a3 = m.Env.PyTuple_FromArray(m, b, int32(9))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[82]))) = a3
	if a3 == 0 {
		goto a
	}
	X = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fa
	a4 = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[84]))) = a4
	if a4 == 0 {
		goto a
	}
	E = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fi
	a5 = m.Env.PyTuple_FromArray(m, b, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[85]))) = a5
	if a5 == 0 {
		goto a
	}
	v = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fs
	a6 = m.Env.PyTuple_FromArray(m, b, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[86]))) = a6
	if a6 == 0 {
		goto a
	}
	J = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fz
	a7 = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[87]))) = a7
	if a7 == 0 {
		goto a
	}
	w = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fJ
	a8 = m.Env.PyTuple_FromArray(m, b, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[90]))) = a8
	if a8 == 0 {
		goto a
	}
	K = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fQ
	a9 = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[92]))) = a9
	if a9 == 0 {
		goto a
	}
	as = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fT
	ba = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[94]))) = ba
	if ba == 0 {
		goto a
	}
	Y = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fZ
	bb = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[95]))) = bb
	if bb == 0 {
		goto a
	}
	L = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f6
	bc = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[96]))) = bc
	if bc == 0 {
		goto a
	}
	Z = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gc
	bd = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[97]))) = bd
	if bd == 0 {
		goto a
	}
	x = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gm
	be = m.Env.PyTuple_FromArray(m, b, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[102]))) = be
	if be == 0 {
		goto a
	}
	aa = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gt
	bf = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[103]))) = bf
	if bf == 0 {
		goto a
	}
	y = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gD
	bg = m.Env.PyTuple_FromArray(m, b, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[110]))) = bg
	if bg == 0 {
		goto a
	}
	r = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gO
	bh = m.Env.PyTuple_FromArray(m, b, int32(11))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[113]))) = bh
	if bh == 0 {
		goto a
	}
	ae = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gT
	bi = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[115]))) = bi
	if bi == 0 {
		goto a
	}
	N = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g0
	bj = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[118]))) = bj
	if bj == 0 {
		goto a
	}
	ab = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g6
	bk = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[121]))) = bk
	if bk == 0 {
		goto a
	}
	O = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hb
	m3 = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = m3
	hc = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hc
	bl = m.Env.PyTuple_FromArray(m, b, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[126]))) = bl
	if bl == 0 {
		goto a
	}
	k = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hd
	he = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = he
	m4 = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = m4
	hf = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hn
	bm = m.Env.PyTuple_FromArray(m, b, int32(13))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[133]))) = bm
	if bm == 0 {
		goto a
	}
	P = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = hr
	m5 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = m5
	hs = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ht
	bn = m.Env.PyTuple_FromArray(m, b, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[135]))) = bn
	if bn == 0 {
		goto a
	}
	l = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hF
	bo = m.Env.PyTuple_FromArray(m, b, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[138]))) = bo
	if bo == 0 {
		goto a
	}
	f = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hU
	bp = m.Env.PyTuple_FromArray(m, b, int32(15))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[144]))) = bp
	if bp == 0 {
		goto a
	}
	z = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hV
	hW = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = hY
	m6 = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = m6
	hZ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hZ
	m7 = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = m7
	h0 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h2
	bq = m.Env.PyTuple_FromArray(m, b, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[148]))) = bq
	if bq == 0 {
		goto a
	}
	C = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h5
	h6 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ib
	br = m.Env.PyTuple_FromArray(m, b, int32(9))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[151]))) = br
	if br == 0 {
		goto a
	}
	g = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ic
	id = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = il
	im = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = im
	in = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = in
	io = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ir
	bs = m.Env.PyTuple_FromArray(m, b, int32(15))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[154]))) = bs
	if bs == 0 {
		goto a
	}
	af = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = is
	it = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = it
	iu = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = iv
	iw = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = iw
	bt = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[155]))) = bt
	if bt == 0 {
		goto a
	}
	Q = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ix
	iy = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iy
	iz = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iC
	iD = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = iD
	bu = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[156]))) = bu
	if bu == 0 {
		goto a
	}
	al = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b))) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = iH
	bv = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[157]))) = bv
	if bv == 0 {
		goto a
	}
	D = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = iI
	iJ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iJ
	iK = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = iM
	m8 = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = m8
	iN = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iO
	iP = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = iP
	bw = m.Env.PyTuple_FromArray(m, b, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[163]))) = bw
	if bw == 0 {
		goto a
	}
	F = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iR
	iS = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iV
	iW = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = iW
	iX = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = iX
	bx = m.Env.PyTuple_FromArray(m, b, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[164]))) = bx
	if bx == 0 {
		goto a
	}
	R = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = iY
	iZ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iZ
	m9 = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = m9
	i0 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i3
	by = m.Env.PyTuple_FromArray(m, b, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[165]))) = by
	if by == 0 {
		goto a
	}
	G = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = i4
	i5 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i5
	i6 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i8
	i9 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i9
	ja = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ja
	jb = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = jb
	bz = m.Env.PyTuple_FromArray(m, b, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[166]))) = bz
	if bz == 0 {
		goto a
	}
	ag = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jd
	je = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = je
	jf = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = jf
	jg = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = jg
	bA = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[167]))) = bA
	if bA == 0 {
		goto a
	}
	n = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jj
	jk = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = jk
	jl = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = jl
	jm = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jm
	jn = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = jn
	jo = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = jo
	jp = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jp
	jq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jq
	jr = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jr
	js = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = js
	bB = m.Env.PyTuple_FromArray(m, b, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[174]))) = bB
	if bB == 0 {
		goto a
	}
	at = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jt
	ju = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ju
	jv = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jv
	bC = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[176]))) = bC
	if bC == 0 {
		goto a
	}
	ah = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jw
	jx = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = jz
	jA = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = jA
	bD = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[178]))) = bD
	if bD == 0 {
		goto a
	}
	av = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jB
	jC = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jC
	bE = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[181]))) = bE
	if bE == 0 {
		goto a
	}
	bF = m.G1
	na = *(*int64)(unsafe.Add(a, uint32(bF)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b))) = na
	bG = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[182]))) = bG
	if bG == 0 {
		goto a
	}
	au = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jD
	jE = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jE
	jF = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jF
	bH = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[186]))) = bH
	if bH == 0 {
		goto a
	}
	aw = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jG
	jH = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jH
	bI = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[189]))) = bI
	if bI == 0 {
		goto a
	}
	e = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jI
	jJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jJ
	jK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jK
	jL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jN
	jO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = jP
	jQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jQ
	jR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jR
	jS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jS
	jT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = jT
	jU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jU
	jV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jV
	jW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jW
	jX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jY
	jZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jZ
	j0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j0
	j1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j1
	j2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j2
	j3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j3
	j4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j4
	j5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j6
	j7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j7
	bJ = m.Env.PyTuple_FromArray(m, b, int32(26))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[216]))) = bJ
	if bJ == 0 {
		goto a
	}
	am = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b))) = j8
	j9 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j9
	ka = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ka
	kb = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = kb
	bK = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[220]))) = bK
	if bK == 0 {
		goto a
	}
	kc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = kc
	kd = m.G1
	bL = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[221]))) = bL
	if bL == 0 {
		goto a
	}
	bM = m.G1
	nb = *(*int64)(unsafe.Add(a, uint32(bM)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(a, uint32(b))) = nb
	bN = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[223]))) = bN
	if bN == 0 {
		goto a
	}
	ax = m.G1
	nc = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(a, uint32(b))) = nd
	bO = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[226]))) = bO
	if bO == 0 {
		goto a
	}
	S = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ke
	kf = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kf
	kg = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = kg
	kh = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = kh
	ki = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = kj
	kk = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = kk
	bP = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[228]))) = bP
	if bP == 0 {
		goto a
	}
	ay = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b))) = kl
	km = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = km
	bQ = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[231]))) = bQ
	if bQ == 0 {
		goto a
	}
	az = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = kn
	ne = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b))) = ne
	bR = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[234]))) = bR
	if bR == 0 {
		goto a
	}
	d = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ko
	kp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kp
	kq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = kq
	kr = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = kr
	ks = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ks
	kt = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = kt
	ku = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ku
	kv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = kv
	kw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = kw
	kx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kx
	ky = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ky
	kz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kz
	kA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kA
	kB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kB
	kC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kC
	kD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = kD
	kE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kE
	kF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kF
	kG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = kG
	kH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = kH
	kI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kI
	kJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kJ
	kK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = kK
	kL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = kL
	kM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = kM
	kN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kN
	kO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = kO
	kP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = kP
	kQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = kQ
	kR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = kR
	kS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = kS
	kT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = kT
	kU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = kU
	kV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = kV
	kW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = kW
	kX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = kX
	kY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = kY
	kZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = kZ
	k0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = k0
	k1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = k1
	k2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = k2
	k3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = k3
	k4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = k4
	k5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = k5
	k6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = k6
	k7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = k7
	k8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = k8
	k9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = k9
	la = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = la
	lb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = lb
	lc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = lc
	ld = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ld
	le = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = le
	lf = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = lf
	lg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = lg
	lh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = lh
	li = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = li
	lj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = lj
	lk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = lk
	bS = m.Env.PyTuple_FromArray(m, b, int32(59))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[267]))) = bS
	if bS == 0 {
		goto a
	}
	ai = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ll
	lm = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = lm
	ln = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ln
	lo = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = lo
	lp = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = lp
	bT = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[273]))) = bT
	if bT == 0 {
		goto a
	}
	c = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b))) = lq
	lr = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = lr
	ls = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ls
	lt = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = lt
	lu = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = lu
	lv = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = lv
	lw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = lw
	nf = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = nf
	lx = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = lx
	ly = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ly
	lz = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lz
	lA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lA
	lB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lB
	lC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lC
	lD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = lD
	lE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = lE
	lF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lF
	lG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lG
	lH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = lH
	lI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lI
	ng = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = ng
	lJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = lJ
	lK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = lK
	nh = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[295])))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[296])))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = ni
	lL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = lL
	nj = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[298])))
	bW = 32
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = base.I64_rotl(nj, bW)
	nk = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = base.I64_rotl(nk, bW)
	lM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = lM
	lN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = lN
	lO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = lO
	lP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = lP
	lQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = lQ
	lR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = lR
	lS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = lS
	lT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = lT
	lU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = lU
	lV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = lV
	lW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = lW
	lX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = lX
	lY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = lY
	lZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = lZ
	l0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l0
	l1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l1
	l2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l2
	l3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = l3
	l4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = l4
	l5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = l5
	l6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = l6
	l7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = l7
	l8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = l8
	l9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = l9
	ma = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ma
	mb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = mb
	mc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = mc
	md = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = md
	me = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = me
	mf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = mf
	mg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = mg
	mh = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = mh
	mi = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = mi
	mj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = mj
	mk = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = mk
	ml = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ml
	mm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = mm
	mn = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = mn
	mo = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = mo
	mp = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = mp
	mq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = mq
	mr = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = mr
	ms = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ms
	mt = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = mt
	mu = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = mu
	mv = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = mv
	mw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = mw
	mx = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = mx
	my = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = my
	mz = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = mz
	mA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = mA
	mB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = mB
	mC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = mC
	mD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = mD
	mE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = mE
	mF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = mF
	mG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = mG
	mH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = mH
	mI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = mI
	mJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = mJ
	mK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = mK
	mL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = mL
	mM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = mM
	mN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = mN
	mO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = mO
	mP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = mP
	mQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = mQ
	mR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = mR
	mS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = mS
	mT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = mT
	mU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = mU
	mV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = mV
	mW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = mW
	mX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = mX
	mY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = mY
	mZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = mZ
	m0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = m0
	m1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = m1
	bU = m.Env.PyTuple_FromArray(m, b, int32(112))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[377]))) = bU
	if bU != 0 {
		bV = 0
		goto b
	}
a:
	bV = -1
b:
	m.G0 = b + 448
	return bV
}
func Fn3573(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d1, jS, jT, jU, jV, d2, d3, jW, jX, d4, d5 int64
	var jY, b, cQ, jZ, cR, cS, d6, cT, d7, cU, d8, cV, d9, j0, j1, ea int32
	var j2, eb, j3, ec, a1, j4, cW, j5, cX, j6, b8, ed, cY, cZ, ee, c0 int32
	var ef, c1, eg, j7, eh, j8, ei, a2, j9, ej, ek, ka, kb, kc, K, el int32
	var em, P, I, kd, c2, ke, a3, en, kf, eo, ep, kg, kh, ki, c3, kj int32
	var a4, c4, eq, kk, kl, er, c5, km, kn, aF, es, et, eu, ko, c6, kp int32
	var a5, ev, ew, kq, kr, ks, ex, Q, kt, ku, c7, c8, ey, ez, eA, eB int32
	var aa, eC, eD, as, kv, at, eE, b9, eF, eG, eH, eI, eJ, eK, eL, eM int32
	var kw, kx, ca, eN, eO, eP, eQ, eR, eS, eT, eU, n, eV, aG, eW, eX int32
	var eY, eZ, ab, a6, ky, kz, kA, kB, d, c9, da, aH, e0, kC, kD, db int32
	var R, e1, kE, e2, kF, kG, e3, kH, cb, e4, kI, kJ, e5, a7, D, c int32
	var o, h, p, ac, e6, e7, kK, kL, e, e8, e9, fa, fb, fc, kM, kN int32
	var kO, kP, fd, fe, ff, fg, fh, f, fi, fj, kQ, dc, fk, kR, kS, S int32
	var fl, fm, fn, dd, fo, fp, kT, kU, aI, a8, kV, kW, fq, fr, fs, ft int32
	var de, fu, fv, kX, kY, cc, fw, fx, kZ, df, fy, k0, k1, cd, fz, fA int32
	var k, j, fB, k2, k3, fC, fD, fE, ce, k4, fF, k5, T, fG, dg, ad int32
	var fH, fI, k6, k7, k8, fJ, fK, k9, la, lb, cf, fL, fM, fN, fO, fP int32
	var fQ, fR, fS, fT, cg, ch, lc, ld, le, lf, lg, fU, l, ci, dh, i int32
	var U, lh, li, fV, lj, di, fW, dj, fX, dk, fY, dl, fZ, f0, lk, ll int32
	var lm, f1, f2, ln, cj, f3, f4, f5, lo, dm, lp, a9, f6, f7, lq, lr int32
	var ls, f8, V, lt, f9, lu, ga, lv, lw, W, gb, gc, gd, lx, ly, dn int32
	var do, ge, gf, gg, gh, gi, ba, aJ, gj, ck, gk, gl, gm, gn, gp, gq int32
	var gr, gs, g, gt, E, gu, lz, dp, lA, bb, gv, gw, lB, lC, lD, gx int32
	var F, lE, dq, gy, lF, bc, dr, gz, ds, gA, gB, gC, gD, bd, gE, gF int32
	var dt, du, dv, lG, lH, dw, gG, lI, lJ, lK, lL, dx, gH, lM, lN, be int32
	var gI, cl, bf, gJ, gK, gL, gM, gN, lO, dy, lP, bg, gO, gP, lQ, lR int32
	var lS, gQ, q, gR, lT, lU, gS, dz, lV, gT, gU, lW, lX, lY, lZ, l4 int32
	var l5, l6, l7, gV, gW, gX, gY, gZ, l8, G, g0, g1, g2, dA, l9, g3 int32
	var dB, g4, bh, ma, dC, g5, g6, g7, g8, X, g9, ae, ha, hb, mb, mc int32
	var md, me, hc, mf, mg, hd, mh, mi, mj, mk, he, cm, hf, hg, hh, hi int32
	var hj, hk, hl, ml, dD, mm, bi, hm, hn, mn, mo, mp, ho, r, hp, mq int32
	var mr, hq, dE, ms, hr, hs, mt, mu, mv, mw, mx, my, mz, mA, mB, mC int32
	var mD, mE, mF, ht, hu, mG, J, hv, hw, hx, hy, dF, mH, hz, bj, mI int32
	var cn, hA, hB, hC, hD, hE, hF, hG, mJ, mK, mL, mM, mN, hH, hI, hJ int32
	var hK, hL, af, co, hM, hN, aK, hO, mO, N, hP, hQ, hR, hS, hT, mP int32
	var dG, mQ, bk, hU, hV, mR, mS, mT, hW, Y, mU, mV, dH, dI, hX, hY int32
	var hZ, h0, bl, aL, h1, h2, O, h3, h4, h5, h6, h7, dJ, mW, mX, mY int32
	var mZ, h8, h9, ia, ib, ic, m0, dK, m1, bm, id, ie, m2, m3, m4, ig int32
	var Z, m5, m6, dL, dM, ih, ii, ij, ik, il, bn, aM, im, cp, in, io int32
	var ip, iq, ir, is, H, it, iu, m7, m8, iv, iw, cq, m9, cr, ix, na int32
	var iy, cs, iz, nb, dN, iA, iB, dO, ct, nc, cu, cv, cw, cx, cy, cz int32
	var cA, cB, cC, cD, cE, iC, iD, iE, au, av, aw, iF, iG, iH, iI, iJ int32
	var iK, iL, aN, aO, aP, aQ, aR, dP, dQ, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, iM, s, t, u, v, w, x, y, z, A, B, C, iN, iO, iP int32
	var iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5 int32
	var i6, i7, i8, i9, ja, jb, jc, jd, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var je, jf, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, bV, jg, jh, bW, bX, bY, bZ, b0, b1 int32
	var b2, b3, cF, b4, ji, cG, dR, a0, dS, dT, dU, dV, dW, dX, b5, dY int32
	var dZ, jj, jk, jl, jm, ax, ay, L, az, aA, aB, aC, aD, aE, jn, jo int32
	var jp, jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, cH, jB, jC, cI int32
	var jD, jE, cJ, jF, jG, cK, jH, jI, d0, cL, nd, ne, nf, cM, jJ, jK int32
	var cN, jL, jM, cO, jN, jO, cP, jP, jQ, jR, b6, b7 int32
	var ng, nh float64
	_, _, _, _, _, _, _ = j9, kc, k8, lg, mF, mN, nf
	d1 = 0
	jY = m.G0
	b = jY - 176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d1
	cQ = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = jZ
	jS = *(*int64)(unsafe.Add(a, uint32(cQ)+uint32(_consts[379])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(cQ)+uint32(_consts[380])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jT
	if l3 == 0 {
		goto ae
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cR < 0 {
		goto t
	}
	if cR == 0 {
		goto ae
	}
	switch l2 {
	case 0:
		goto af
	case 1:
		goto ag
	case 2:
		goto ah
	case 3:
		goto ai
	case 4:
		goto bH
	default:
	}
bI:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	a2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a2 + 63089
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a2 + 21920
	j9 = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto bJ
	}
	ej = a2 + 5130
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ej
	if l2 < 3 {
		goto bL
	}
	ek = 4
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ek
	ka = m.G12
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	kc = m.Env.PyErr_Format(m, kb, a2+104287, b)
	a = m.M
j:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if cN == 0 {
		goto u
	}
	jL = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < jL {
		goto u
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = jM
	if jM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
u:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cO == 0 {
		goto v
	}
	jN = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < jN {
		goto v
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = jO
	if jO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
v:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if cP == 0 {
		goto w
	}
	jP = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < jP {
		goto w
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = jQ
	if jQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
w:
	jR = m.G1
	Fn3496(m, jR+63082, 42, jR+2259)
	a = m.M
	b6 = 0
	b7 = b
k:
	m.G0 = b7 + 176
	return b6
t:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if cM == 0 {
		goto j
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < jJ {
		goto j
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = jK
	if jK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
	goto j
x:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = d0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 3
	cL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cL + 63089
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cL + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cL + 21920
	nd = m.G12
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	nf = m.Env.PyErr_Format(m, ne, cL+104287, b+96)
	a = m.M
	goto t
c:
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(b)+168))
	P = *(*int32)(unsafe.Add(a, uint32(b)+164))
	I = *(*int32)(unsafe.Add(a, uint32(b)+160))
	kd = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[381])))
	c2 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[382])))
	ke = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, kd, c2, ke)
	a = m.M
	if a3 == 0 {
		goto bN
	}
	en = *(*int32)(unsafe.Add(a, uint32(a3)))
	if en < 1073741824 {
		goto bO
	}
	kf = m.G5
	if a3 != kf {
		goto y
	}
aj:
	a6 = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[383])))
	kz = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[384])))
	kA = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[381])))
	kB = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[385])))
	d = Fn3499(m, a6+730436, ky, kz, kA, kB)
	a = m.M
	if d != 0 {
		goto bP
	}
	c9 = 0
	da = 57
ak:
	aH = 0
	aS = aH
	aT = aH
	aU = aH
	aV = aH
	aW = c9
	aX = da
	aY = aH
	aZ = aH
g:
	iM = m.G1
	Fn3496(m, iM+63082, aX, iM+2259)
	a = m.M
	ax = 0
	ay = aS
	L = b
	az = aT
	aA = aU
	aB = aV
	aC = aW
	aD = aY
	aE = aZ
z:
	if aD == 0 {
		goto A
	}
	jn = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < jn {
		goto A
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = jo
	if jo != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
A:
	if aE == 0 {
		goto B
	}
	jp = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jp {
		goto B
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = jq
	if jq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
B:
	if aB == 0 {
		goto C
	}
	jr = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < jr {
		goto C
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = js
	if js != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
C:
	if aA == 0 {
		goto D
	}
	jt = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < jt {
		goto D
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ju
	if ju != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
D:
	if az == 0 {
		goto E
	}
	jv = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < jv {
		goto E
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = jw
	if jw != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
E:
	if ay == 0 {
		goto F
	}
	jx = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < jx {
		goto F
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = jy
	if jy != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
F:
	if aC == 0 {
		goto G
	}
	jz = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < jz {
		goto G
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jA
	if jA != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
G:
	cH = *(*int32)(unsafe.Add(a, uint32(L)+160))
	if cH == 0 {
		goto H
	}
	jB = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < jB {
		goto H
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = jC
	if jC != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
H:
	cI = *(*int32)(unsafe.Add(a, uint32(L)+164))
	if cI == 0 {
		goto I
	}
	jD = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < jD {
		goto I
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = jE
	if jE != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
I:
	cJ = *(*int32)(unsafe.Add(a, uint32(L)+168))
	if cJ == 0 {
		goto J
	}
	jF = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < jF {
		goto J
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = jG
	if jG != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
J:
	cK = *(*int32)(unsafe.Add(a, uint32(L)+172))
	if cK == 0 {
		b6 = ax
		b7 = L
		goto k
	}
	jH = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < jH {
		b6 = ax
		b7 = L
		goto k
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = jI
	if jI != 0 {
		b6 = ax
		b7 = L
		goto k
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
	b6 = ax
	b7 = L
	goto k
ae:
	switch l2 + -3 {
	case 0:
		cY = 0
		goto al
	case 1:
		goto bQ
	default:
		goto bI
	}
af:
	j0 = m.G1
	j1 = Fn3552(m, l3, l1+l2<<2, b+128, b+160, l2, cR, j0+63089)
	a = m.M
	if j1 < 0 {
		goto t
	}
	ea = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ea != 0 {
		a1 = ea
		goto bR
	}
	j2 = m.G10
	eb = *(*int32)(unsafe.Add(a, uint32(j2)))
	if 1073741823 < eb {
		goto bS
	}
	j3 = m.G10
	*(*int32)(unsafe.Add(a, uint32(j3))) = eb + 1
bS:
	ec = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ec
	a1 = ec
bR:
	if 2 < uint32(l2) {
		K = a1
		goto c
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(b+160+l2<<2)))
	if j4 != 0 {
		goto bT
	}
	d0 = l2
	goto x
ag:
	cV = *(*int32)(unsafe.Add(a, uint32(l1)))
	d9 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < d9 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = d9 + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cV
	goto af
ah:
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < d8 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = d8 + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cU
	goto ag
ai:
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d7 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < d7 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = d7 + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cT
	goto ah
bH:
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d6 = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < d6 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = d6 + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cS
	goto ai
bT:
	cW = l2 + 1
	if cW == 3 {
		K = a1
		goto c
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(b+160+cW<<2)))
	if j5 == 0 {
		d0 = cW
		goto x
	}
	cX = l2 + 2
	if cX == 3 {
		K = a1
		goto c
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(b+160+cX<<2)))
	if j6 == 0 {
		d0 = cX
		goto x
	}
	K = a1
	goto c
al:
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < ee {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = ee + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < ef {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = ef + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	eg = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < eg {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = eg + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c1
	if cY != 0 {
		K = cY
		goto c
	}
	j7 = m.G10
	eh = *(*int32)(unsafe.Add(a, uint32(j7)))
	if 1073741823 < eh {
		goto b1
	}
	j8 = m.G10
	*(*int32)(unsafe.Add(a, uint32(j8))) = eh + 1
b1:
	ei = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ei
	K = ei
	goto c
bQ:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ed {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = ed + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b8
	cY = b8
	goto al
bJ:
	ej = a2 + 5883
	goto bK
bL:
	ek = 3
	goto bM
K:
	jj = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < jj {
		goto am
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = jk
	if jk != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
am:
	if a0 == 0 {
		goto L
	}
	jl = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < jl {
		goto L
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = jm
	if jm != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
L:
	ax = dR
	ay = dS
	L = dT
	az = dU
	aA = dV
	aB = dW
	aC = dX
	aD = dY
	aE = dZ
	goto z
l:
	ji = m.G1
	Fn3496(m, ji+63082, cF, ji+2259)
	a = m.M
	cG = 0
	if b2 == cG {
		ax = cG
		ay = bW
		L = bX
		az = bY
		aA = bZ
		aB = b0
		aC = b1
		aD = b3
		aE = b4
		goto z
	}
	dR = cG
	a0 = cG
	dS = bW
	dT = bX
	dU = bY
	dV = bZ
	dW = b0
	dX = b1
	b5 = b2
	dY = b3
	dZ = b4
	goto K
M:
	jg = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < jg {
		bW = bM
		bX = bN
		bY = bO
		bZ = bP
		b0 = bQ
		b1 = bR
		b2 = bS
		b3 = bT
		cF = bU
		b4 = bV
		goto l
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = jh
	if jh != 0 {
		bW = bM
		bX = bN
		bY = bO
		bZ = bP
		b0 = bQ
		b1 = bR
		b2 = bS
		b3 = bT
		cF = bU
		b4 = bV
		goto l
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	bW = bM
	bX = bN
	bY = bO
	bZ = bP
	b0 = bQ
	b1 = bR
	b2 = bS
	b3 = bT
	cF = bU
	b4 = bV
	goto l
m:
	if bA == 0 {
		bW = bB
		bX = bC
		bY = bD
		bZ = bE
		b0 = bF
		b1 = bG
		b2 = bH
		b3 = bI
		cF = bJ
		b4 = bK
		goto l
	}
	bL = bA
	bM = bB
	bN = bC
	bO = bD
	bP = bE
	bQ = bF
	bR = bG
	bS = bH
	bT = bI
	bU = bJ
	bV = bK
	goto M
d:
	je = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < je {
		bA = ag
		bB = ah
		bC = ai
		bD = aj
		bE = ak
		bF = al
		bG = am
		bH = an
		bI = ap
		bJ = aq
		bK = ar
		goto m
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = jf
	if jf != 0 {
		bA = ag
		bB = ah
		bC = ai
		bD = aj
		bE = ak
		bF = al
		bG = am
		bH = an
		bI = ap
		bJ = aq
		bK = ar
		goto m
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	bA = ag
	bB = ah
	bC = ai
	bD = aj
	bE = ak
	bF = al
	bG = am
	bH = an
	bI = ap
	bJ = aq
	bK = ar
	goto m
n:
	if bw == 0 {
		bA = bo
		bB = bp
		bC = bq
		bD = br
		bE = bs
		bF = bt
		bG = bu
		bH = bv
		bI = bx
		bJ = by
		bK = bz
		goto m
	}
	ag = bo
	ah = bp
	ai = bq
	aj = br
	ak = bs
	al = bt
	am = bu
	an = bv
	ao = bw
	ap = bx
	aq = by
	ar = bz
	goto d
an:
	bo = i2
	bp = i3
	bq = i4
	br = jc
	bs = jb
	bt = i5
	bu = i6
	bv = i7
	bw = i8
	bx = ja
	by = i9
	bz = jd
	goto n
ao:
	m.Env.X_Py_Dealloc(m, iQ)
	a = m.M
	i2 = iR
	i3 = iS
	i4 = b
	i5 = iT
	i6 = iU
	i7 = iV
	i8 = iW
	i9 = iX
	ja = iY
	jb = iZ
	jc = i0
	jd = i1
	goto an
a:
	iN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < iN {
		i2 = t
		i3 = u
		i4 = b
		i5 = v
		i6 = w
		i7 = e0
		i8 = x
		i9 = y
		ja = z
		jb = A
		jc = B
		jd = C
		goto an
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = iO
	iP = 0
	if iO != 0 {
		bo = t
		bp = u
		bq = b
		br = B
		bs = A
		bt = v
		bu = w
		bv = iP
		bw = x
		bx = z
		by = y
		bz = C
		goto n
	}
	iQ = s
	iR = t
	iS = u
	iT = v
	iU = w
	iV = iP
	iW = x
	iX = y
	iY = z
	iZ = A
	i0 = B
	i1 = C
	goto ao
N:
	aS = o
	aT = dP
	aU = p
	aV = D
	aW = h
	aX = dQ
	aY = d
	aZ = c
	goto g
e:
	s = aN
	t = 0
	u = aO
	v = f
	w = aP
	x = aQ
	y = aR
	z = d
	A = k
	B = j
	C = c
	goto a
ap:
	aN = iK
	aO = iL
	aP = h
	aQ = a8
	aR = 76
	goto e
aq:
	s = l
	t = 0
	u = af
	v = f
	w = h
	x = a8
	y = 77
	z = d
	A = k
	B = j
	C = c
	goto a
ar:
	s = l
	t = 0
	u = N
	v = f
	w = h
	x = iI
	y = iJ
	z = d
	A = k
	B = j
	C = c
	goto a
as:
	iI = a8
	iJ = 78
	goto ar
at:
	s = l
	t = dJ
	u = N
	v = f
	w = h
	x = 0
	y = iH
	z = d
	A = k
	B = j
	C = c
	goto a
au:
	iH = 79
	goto at
av:
	iG = 0
	s = l
	t = iG
	u = H
	v = f
	w = h
	x = iG
	y = iF
	z = d
	A = k
	B = j
	C = c
	goto a
aw:
	iF = 80
	goto av
b:
	aS = au
	aT = j
	aU = k
	aV = f
	aW = av
	aX = aw
	aY = d
	aZ = c
	goto g
ax:
	iC = *(*int32)(unsafe.Add(a, uint32(cu)))
	if iC <= 1073741823 {
		goto b3
	}
	bo = 0
	bp = cx
	bq = b
	br = cE
	bs = cD
	bt = cv
	bu = cw
	bv = cy
	bw = cz
	bx = cA
	by = cB
	bz = cC
	goto n
bP:
	e0 = 0
	kC = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[386])))
	db = m.Env.PyObject_CallObject(m, kD, e0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = db
	if db != 0 {
		goto b4
	}
	R = 0
	s = d
	t = R
	u = R
	v = R
	w = R
	x = R
	y = 57
	z = R
	A = R
	B = R
	C = R
	goto a
ay:
	c9 = 0
	da = 51
	goto ak
y:
	er = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < er {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = er + 1
b5:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c5
	km = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = I
	aF = m.Env.PyObject_VectorcallMethod(m, kn, b+128, int32(-2147483647), c5)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < es {
		goto az
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = et
	if et != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
az:
	if aF != 0 {
		goto b6
	}
	c9 = c5
	da = 52
	goto ak
aA:
	if 1073741823 < c4 {
		goto aB
	}
	eq = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eq
	if eq != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	kk = m.G5
	if a4 == kk {
		goto aj
	}
	goto y
bN:
	ep = m.Env.PyErr_Occurred(m)
	a = m.M
	if ep == 0 {
		goto b7
	}
	kg = m.G16
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	ki = m.Env.PyErr_GivenExceptionMatches(m, ep, kh)
	a = m.M
	if ki == 0 {
		goto ay
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b7:
	c3 = Fn3510(m, c2)
	a = m.M
	if c3 == 0 {
		goto ay
	}
	kj = *(*int32)(unsafe.Add(a, uint32(c3)))
	a4 = c3
	c4 = kj
	goto aA
bO:
	eo = en + 1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eo
	a4 = a3
	c4 = eo
	goto aA
aB:
	kl = m.G5
	if a4 == kl {
		goto aj
	}
	goto y
b6:
	eu = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[381])))
	c6 = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[382])))
	kp = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, ko, c6, kp)
	a = m.M
	if a5 == 0 {
		goto b8
	}
	ev = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ev {
		Q = a5
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = ev + 1
	Q = a5
aC:
	kt = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ku = m.G21
	if kt == ku {
		goto b9
	}
	aa = 0
	eC = b + 128 | 4
	eD = -2147483647
	as = Q
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aa
	kv = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[388])))
	if at == 0 {
		goto cb
	}
	eE = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eE {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = eE + 1
cc:
	b9 = m.Env.PyObject_Vectorcall(m, as, eC, eD, at)
	a = m.M
	if aa == 0 {
		goto O
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eF {
		goto O
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eG
	if eG != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
O:
	eH = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eH {
		goto aD
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eI
	if eI != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aD:
	eJ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eJ {
		goto aE
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eK
	if eK != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aE:
	if b9 != 0 {
		goto cd
	}
	eL = m.G1
	Fn3496(m, eL+63082, 53, eL+2259)
	a = m.M
	eZ = 0
ce:
	ab = 0
	dR = ab
	a0 = eZ
	dS = ab
	dT = b
	dU = ab
	dV = ab
	dW = ab
	dX = ab
	b5 = aF
	dY = ab
	dZ = ab
	goto K
aF:
	eY = m.G1
	Fn3496(m, eY+63082, eW, eY+2259)
	a = m.M
	eZ = eX
	goto ce
aG:
	eW = 53
	eX = 0
	goto aF
b8:
	ew = m.Env.PyErr_Occurred(m)
	a = m.M
	if ew == 0 {
		goto cf
	}
	kq = m.G16
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ks = m.Env.PyErr_GivenExceptionMatches(m, ew, kr)
	a = m.M
	if ks == 0 {
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cf:
	ex = Fn3510(m, c6)
	a = m.M
	if ex == 0 {
		goto aG
	}
	Q = ex
	goto aC
b9:
	c7 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	ey = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < ey {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = ey + 1
cg:
	ez = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < ez {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = ez + 1
ch:
	eA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eA {
		goto aH
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eB
	if eB != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aH:
	aa = c8
	eC = b + 128
	eD = 2
	as = c7
	goto ca
aI:
	aG = 0
	dR = eV
	a0 = b9
	dS = aG
	dT = b
	dU = aG
	dV = aG
	dW = aG
	dX = aG
	b5 = aF
	dY = 0
	dZ = aG
	goto K
cb:
	eU = 53
	n = 0
	if aa == n {
		ag = n
		ah = n
		ai = b
		aj = n
		ak = n
		al = n
		am = n
		an = aF
		ao = as
		ap = n
		aq = eU
		ar = n
		goto d
	}
	cu = aa
	cv = n
	cw = n
	cx = n
	cy = aF
	cz = as
	cA = n
	cB = eU
	cC = n
	cD = n
	cE = n
	goto ax
cd:
	eM = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eM {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = eM + 1
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b9
	kw = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = P
	ca = m.Env.PyObject_VectorcallMethod(m, kx, b+128, int32(-2147483646), int32(0))
	a = m.M
	eN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eN {
		goto aJ
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eO
	if eO != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aJ:
	if ca == 0 {
		eW = 54
		eX = b9
		goto aF
	}
	eP = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < eP {
		goto aK
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = eQ
	if eQ != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
aK:
	eR = m.G5
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < eS {
		eV = eR
		goto aI
	}
	eT = m.G5
	*(*int32)(unsafe.Add(a, uint32(eT))) = eS + 1
	eV = eT
	goto aI
b4:
	e1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < e1 {
		e2 = db
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = e1 + 1
	kE = *(*int32)(unsafe.Add(a, uint32(d)+56))
	e2 = kE
cj:
	*(*int32)(unsafe.Add(a, uint32(e2)+8)) = P
	kF = m.G2
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = kF + 1909
	kG = m.G5
	e3 = *(*int32)(unsafe.Add(a, uint32(kG)))
	if 1073741823 < e3 {
		goto ck
	}
	kH = m.G5
	*(*int32)(unsafe.Add(a, uint32(kH))) = e3 + 1
ck:
	cb = b + 132
	e4 = m.G5
	kI = m.G10
	kJ = m.G9
	e5 = base.B2i32(K == kJ)
	a7 = 0
	D = a7
	c = e4
	o = a7
	h = a7
	p = a7
	ac = a7
P:
	e6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e6 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = e6 + 1
cl:
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = e7
	kK = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = I
	e = m.Env.PyObject_VectorcallMethod(m, kL, b+128, int32(-2147483647), e7)
	a = m.M
	e8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e8 {
		goto aL
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = e9
	if e9 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aL:
	if e == 0 {
		dP = ac
		dQ = 68
		goto N
	}
	fa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fa {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fa + 1
cm:
	if ac == 0 {
		goto Q
	}
	fb = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fb {
		goto Q
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fc
	if fc != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
Q:
	kM = m.G9
	if e == kM {
		goto aM
	}
	kN = m.G10
	if e == kN {
		goto aM
	}
	kO = m.G5
	if e != kO {
		goto cn
	}
aM:
	kP = m.G9
	ff = base.B2i32(e == kP)
co:
	fg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fg {
		goto aN
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fh
	if fh != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aN:
	if ff == 0 {
		goto cp
	}
	f = m.Env.PyList_New(m, int32(0))
	a = m.M
	if f != 0 {
		goto cq
	}
	dP = e
	dQ = 69
	goto N
cn:
	fd = 0
	fe = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if fd <= fe {
		ff = fe
		goto co
	}
	s = e
	t = 0
	u = o
	v = D
	w = h
	x = fd
	y = 68
	z = d
	A = p
	B = e
	C = c
	goto a
R:
	i = o
	U = dh
S:
	if ci != 0 {
		goto cr
	}
	lh = *(*int32)(unsafe.Add(a, uint32(l)+4))
	li = m.G32
	fV = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if lh != li {
		goto cs
	}
	if fV <= U {
		goto o
	}
	lj = *(*int32)(unsafe.Add(a, uint32(l)+12))
	di = *(*int32)(unsafe.Add(a, uint32(lj+U<<2)))
	fW = *(*int32)(unsafe.Add(a, uint32(di)))
	if fW < 1073741824 {
		dk = di
		fY = fW
		goto aO
	}
	dl = di
aP:
	af = dl
	co = U + 1
ct:
	if i == 0 {
		goto T
	}
	hM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hM {
		goto T
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hN
	if hN != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
T:
	aK = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if aK == 0 {
		goto aq
	}
	hO = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hO {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = hO + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(aK)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	mO = m.G35
	N = Fn3502(m, mO, cb, -2147483647)
	a = m.M
	hP = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hP {
		goto aQ
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = hQ
	if hQ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aQ:
	if N == 0 {
		goto aq
	}
	hR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hR {
		goto aR
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hS
	if hS != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aR:
	hT = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[381])))
	dG = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[391])))
	mQ = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	bk = m.Env.X_PyDict_GetItem_KnownHash(m, mP, dG, mQ)
	a = m.M
	if bk == 0 {
		goto cv
	}
	hU = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hU {
		Y = bk
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = hU + 1
	Y = bk
aS:
	mU = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	mV = m.G21
	if mU == mV {
		goto cw
	}
	bl = Y
	aL = 0
	h1 = -2147483645
	h2 = b + 128 | 4
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aL
	O = Fn3502(m, bl, h2, h1)
	a = m.M
	if aL == 0 {
		goto U
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < h3 {
		goto U
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = h4
	if h4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
U:
	h5 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < h5 {
		goto aT
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = h6
	if h6 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aT:
	h7 = 78
	dJ = 0
	if O == dJ {
		iH = h7
		goto at
	}
	mW = m.G9
	if O == mW {
		goto aU
	}
	mX = m.G10
	if O == mX {
		goto aU
	}
	mY = m.G5
	if O != mY {
		goto cy
	}
aU:
	mZ = m.G9
	h9 = base.B2i32(O == mZ)
cz:
	ia = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ia {
		goto aV
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ib
	if ib != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aV:
	if h9 != 0 {
		goto cA
	}
	H = N
V:
	if e5|(base.B2i32(K == kI)|base.B2i32(K == e4)) != 0 {
		iu = e5
		goto cB
	}
	it = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	if it < 0 {
		goto aw
	}
	iu = it
cB:
	if iu == 0 {
		goto aW
	}
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[392])))
	iv = Fn3554(m, H, m8)
	a = m.M
	if iv < 0 {
		goto aw
	}
	if iv == 0 {
		goto aW
	}
	iw = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m9 = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[393])))
	if iw <= cq {
		goto aX
	}
	if cq <= iw>>1 {
		goto aX
	}
	ix = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741824 <= ix {
		dO = cr
		ct = cq
		goto aY
	}
	dN = cr
	iA = cq
	iB = ix
cC:
	*(*int32)(unsafe.Add(a, uint32(dN))) = iB + 1
	dO = dN
	ct = iA
aY:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ct + 1
	nc = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(nc+ct<<2))) = dO
	i = H
	U = co
	goto S
aZ:
	ag = ad
	ah = o
	ai = b
	aj = e
	ak = p
	al = D
	am = h
	an = fK
	ao = T
	ap = d
	aq = dg
	ar = c
	goto d
a0:
	ax = fU
	ay = o
	L = b
	az = e
	aA = p
	aB = D
	aC = h
	aD = d
	aE = c
	goto z
p:
	lc = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lc
	ld = m.G1
	le = m.G12
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	lg = m.Env.PyErr_Format(m, lf, ld+61493, b+48)
	a = m.M
	aS = o
	aT = e
	aU = S
	aV = f
	aW = h
	aX = ch
	aY = d
	aZ = c
	goto g
cp:
	k5 = m.G5
	if c == k5 {
		goto q
	}
	T = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if T != 0 {
		goto cD
	}
	dP = e
	dQ = 99
	goto N
cq:
	if D == 0 {
		goto W
	}
	fi = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fi {
		goto W
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fj
	if fj != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
W:
	kQ = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[394])))
	fk = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < fk {
		S = dc
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = fk + 1
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[394])))
	S = kS
cE:
	if p == 0 {
		goto X
	}
	fl = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fl {
		goto X
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fm
	if fm != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
X:
	fn = 72
	dd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(dd)+56))
	if fo == 0 {
		cg = dd
		ch = fn
		goto p
	}
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+4))
	if fp == 0 {
		cg = dd
		ch = fn
		goto p
	}
	kT = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[395])))
	aI = m.T0[fp].(func(*base.Module, int32, int32) int32)(m, e, kU)
	a = m.M
	if aI == 0 {
		aS = o
		aT = e
		aU = S
		aV = f
		aW = h
		aX = 72
		aY = d
		aZ = c
		goto g
	}
	a8 = 0
	kV = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[396])))
	fq = Fn3554(m, aI, kW)
	a = m.M
	if !(a8 <= fq) {
		s = aI
		t = 0
		u = o
		v = f
		w = h
		x = a8
		y = 72
		z = d
		A = S
		B = e
		C = c
		goto a
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fr {
		goto a1
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fs
	if fs != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
a1:
	if fq != 0 {
		goto cF
	}
	k = S
	j = e
Y:
	fB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k2 = m.G32
	if fB == k2 {
		goto cG
	}
	k3 = m.G31
	if fB != k3 {
		goto cH
	}
cG:
	fC = 0
	fD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fD {
		l = j
		ci = fC
		dh = fC
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = fD + 1
	fE = 0
	l = j
	ci = fE
	dh = fE
	goto R
cF:
	ft = 73
	de = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(de)+56))
	if fu == 0 {
		cg = de
		ch = ft
		goto p
	}
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+4))
	if fv == 0 {
		cg = de
		ch = ft
		goto p
	}
	kX = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[397])))
	cc = m.T0[fv].(func(*base.Module, int32, int32) int32)(m, e, kY)
	a = m.M
	if cc == 0 {
		aS = o
		aT = e
		aU = S
		aV = f
		aW = h
		aX = 73
		aY = d
		aZ = c
		goto g
	}
	fw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fw {
		goto a2
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fx
	if fx != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a2:
	kZ = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[396])))
	fy = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < fy {
		cd = df
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = fy + 1
	k0 = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[396])))
	cd = k1
cI:
	fz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fz {
		k = cd
		j = cc
		goto Y
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fA
	if fA != 0 {
		k = cd
		j = cc
		goto Y
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	k = cd
	j = cc
	goto Y
cH:
	ce = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if ce == 0 {
		au = o
		av = h
		aw = 76
		goto b
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(k4)+112))
	if fF != 0 {
		l = ce
		ci = fF
		dh = -1
		goto R
	}
	iK = ce
	iL = o
	goto ap
q:
	fR = m.G5
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < fS {
		fU = fR
		goto a0
	}
	fT = m.G5
	*(*int32)(unsafe.Add(a, uint32(fT))) = fS + 1
	fU = fT
	goto a0
cD:
	fG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fG {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fG + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = c
	dg = 99
	ad = m.Env.PyDict_New(m)
	a = m.M
	if ad == 0 {
		fH = 0
		ag = fH
		ah = o
		ai = b
		aj = e
		ak = p
		al = D
		am = h
		an = fH
		ao = T
		ap = d
		aq = dg
		ar = c
		goto d
	}
	if p == 0 {
		fI = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = fI + 67282
		k6 = m.G38
		k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
		k8 = m.Env.PyErr_Format(m, k7, fI+7505, b+32)
		a = m.M
		fJ = 0
		ag = ad
		ah = o
		ai = b
		aj = e
		ak = fJ
		al = D
		am = h
		an = fJ
		ao = T
		ap = d
		aq = dg
		ar = c
		goto d
	}
	fK = 0
	k9 = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[398])))
	lb = m.Env.PyDict_SetItem(m, ad, la, p)
	a = m.M
	if lb < fK {
		goto aZ
	}
	cf = Fn3575(m, d, T, ad)
	a = m.M
	if cf == 0 {
		goto aZ
	}
	fL = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fL {
		goto a3
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fM
	if fM != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
a3:
	fN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fN {
		goto a4
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fO
	if fO != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
a4:
	fP = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < fP {
		goto q
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = fQ
	if fQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
	goto q
o:
	f1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < f1 {
		goto a5
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = f2
	if f2 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a5:
	ln = m.G5
	if c == ln {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	cj = Fn3502(m, d, cb, -2147483647)
	a = m.M
	if cj != 0 {
		goto cK
	}
	au = i
	av = h
	aw = 86
	goto b
cr:
	fZ = m.T0[ci].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if fZ != 0 {
		af = fZ
		co = U
		goto ct
	}
	f0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f0 == 0 {
		goto o
	}
	lk = m.G23
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	lm = Fn3550(m, f0, ll)
	a = m.M
	if lm == 0 {
		iK = l
		iL = i
		goto ap
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
aO:
	*(*int32)(unsafe.Add(a, uint32(dk))) = fY + 1
	dl = dk
	goto aP
cs:
	if fV <= U {
		goto o
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l+16+U<<2)))
	fX = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < fX {
		dl = dj
		goto aP
	}
	dk = dj
	fY = fX
	goto aO
r:
	f5 = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[381])))
	dm = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[399])))
	lp = *(*int32)(unsafe.Add(a, uint32(dm)+12))
	a9 = m.Env.X_PyDict_GetItem_KnownHash(m, lo, dm, lp)
	a = m.M
	if a9 == 0 {
		goto cL
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < f6 {
		V = a9
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = f6 + 1
	V = a9
a6:
	lt = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[400])))
	lu = *(*int32)(unsafe.Add(a, uint32(V)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(lu)+72))
	if ga == 0 {
		goto cM
	}
	lv = m.T0[ga].(func(*base.Module, int32, int32) int32)(m, V, f9)
	a = m.M
	W = lv
cN:
	if W != 0 {
		goto cO
	}
	gb = 0
	cu = V
	cv = f
	cw = h
	cx = i
	cy = gb
	cz = gb
	cA = d
	cB = 89
	cC = c
	cD = k
	cE = j
	goto ax
cK:
	f3 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < f3 {
		goto r
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = f4
	if f4 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	goto r
Z:
	au = i
	av = h
	aw = 89
	goto b
cL:
	f7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f7 == 0 {
		goto cP
	}
	lq = m.G16
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	ls = m.Env.PyErr_GivenExceptionMatches(m, f7, lr)
	a = m.M
	if ls == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cP:
	f8 = Fn3510(m, dm)
	a = m.M
	if f8 == 0 {
		goto Z
	}
	V = f8
	goto a6
cM:
	lw = m.Env.PyObject_GetAttr(m, V, f9)
	a = m.M
	W = lw
	goto cN
cO:
	gc = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gc {
		goto a7
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gd
	if gd != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a7:
	lx = *(*int32)(unsafe.Add(a, uint32(W)+4))
	ly = m.G21
	if lx == ly {
		goto cQ
	}
	gi = -2147483647
	ba = W
	aJ = 0
	gj = cb
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aJ
	ck = Fn3502(m, ba, gj, gi)
	a = m.M
	if aJ == 0 {
		goto aa
	}
	gk = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gk {
		goto aa
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gl
	if gl != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aa:
	gm = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gm {
		goto a8
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gn
	if gn != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
a8:
	if ck == 0 {
		goto Z
	}
	if h == 0 {
		goto ab
	}
	gp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gp {
		goto ab
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gq
	if gq != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ab:
	gr = 90
	gs = m.Env.PyObject_Size(m, ck)
	a = m.M
	if gs == -1 {
		hL = ck
		goto a9
	}
	g = ck
	gt = gs
cS:
	E = m.Env.PyLong_FromSsize_t(m, gt)
	a = m.M
	if E == 0 {
		au = i
		av = g
		aw = gr
		goto b
	}
	gu = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[381])))
	dp = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[401])))
	lA = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	bb = m.Env.X_PyDict_GetItem_KnownHash(m, lz, dp, lA)
	a = m.M
	if bb == 0 {
		goto cT
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gv {
		F = bb
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = gv + 1
	F = bb
ba:
	lE = m.G5
	if E == lE {
		goto bb
	}
	dq = 0
	if E == F {
		bf = dq
		goto s
	}
	gy = *(*int32)(unsafe.Add(a, uint32(F)+4))
	lF = m.G28
	if gy != lF {
		goto cU
	}
	bc = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if bc != dr {
		goto cV
	}
	bd = int32(uint32(bc) >> 3)
cW:
	if bd == 0 {
		bf = dq
		goto s
	}
	if bd == 1 {
		goto cX
	}
	gE = bd << 2
	gF = 8
	dt = bd
	du = E + gE + gF
	dv = F + gE + gF
cY:
	lG = *(*int32)(unsafe.Add(a, uint32(du)))
	lH = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = lG - lH
	if uint32(dt) < 2 {
		be = dw
		goto bc
	}
	gG = -4
	if dw == 0 {
		dt = dt + -1
		du = du + gG
		dv = dv + gG
		goto cY
	}
	be = dw
bc:
	if be == 0 {
		bf = dq
		goto s
	}
	if bc&2 != 0 {
		goto cZ
	}
	gI = be
c0:
	cl = gI
ac:
	bf = base.B2i32(0 < cl)
s:
	gJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gJ {
		goto bd
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gK
	if gK != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bd:
	gL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gL {
		goto be
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gM
	if gM != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
be:
	if bf == 0 {
		goto c1
	}
	gN = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[381])))
	dy = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[401])))
	lP = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, lO, dy, lP)
	a = m.M
	if bg == 0 {
		goto c2
	}
	gO = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gO {
		q = bg
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = gO + 1
	q = bg
bf:
	gR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	lT = m.G28
	lU = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[402])))
	if gR != lT {
		goto c3
	}
	dz = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if dz&1 == 0 {
		goto c4
	}
	lV = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	G = lV
h:
	if G == 0 {
		hH = q
		goto bg
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < g0 {
		goto bh
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = g1
	if g1 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bh:
	g2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(g2)+56))
	if dA == 0 {
		goto bi
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	if l9 == 0 {
		goto bi
	}
	g3 = 93
	dB = 0
	g4 = m.G5
	bh = m.Env.PySlice_New(m, g4, G, g4)
	a = m.M
	if bh == dB {
		aN = G
		aO = i
		aP = g
		aQ = dB
		aR = g3
		goto e
	}
	ma = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	dC = m.T0[ma].(func(*base.Module, int32, int32) int32)(m, g, bh)
	a = m.M
	g5 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < g5 {
		goto bj
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = g6
	if g6 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bj:
	if dC == 0 {
		aN = G
		aO = i
		aP = g
		aQ = dB
		aR = g3
		goto e
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < g7 {
		goto bk
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = g8
	if g8 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bk:
	X = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if X == 0 {
		hH = dC
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = dC
	g9 = 93
	ae = m.Env.PyDict_New(m)
	a = m.M
	if ae != 0 {
		goto c5
	}
	aN = X
	aO = i
	aP = g
	aQ = 0
	aR = g9
	goto e
cQ:
	dn = *(*int32)(unsafe.Add(a, uint32(W)+8))
	do = *(*int32)(unsafe.Add(a, uint32(W)+12))
	ge = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < ge {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = ge + 1
c6:
	gf = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < gf {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = gf + 1
c7:
	gg = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gg {
		goto bl
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gh
	if gh != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bl:
	gi = 2
	ba = dn
	aJ = do
	gj = b + 128
	goto cR
a9:
	au = i
	av = hL
	aw = gr
	goto b
bm:
	aN = E
	aO = i
	aP = g
	aQ = 0
	aR = 90
	goto e
bn:
	au = i
	av = g
	aw = 93
	goto b
bo:
	bL = hI
	bM = i
	bN = b
	bO = j
	bP = k
	bQ = f
	bR = g
	bS = hJ
	bT = d
	bU = hK
	bV = c
	goto M
bg:
	hI = hH
	hJ = 0
	hK = 93
	goto bo
i:
	s = X
	t = ae
	u = i
	v = f
	w = g
	x = ha
	y = g9
	z = d
	A = k
	B = j
	C = c
	goto a
bp:
	au = i
	av = g
	aw = 94
	goto b
bq:
	bL = J
	bM = i
	bN = b
	bO = j
	bP = k
	bQ = f
	bR = g
	bS = 0
	bT = d
	bU = 94
	bV = c
	goto M
c8:
	mJ = *(*int32)(unsafe.Add(a, uint32(hy)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = mJ
	mK = m.G1
	mL = m.G12
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	mN = m.Env.PyErr_Format(m, mM, mK+61493, b+80)
	a = m.M
	hI = J
	hJ = 0
	hK = 94
	goto bo
cT:
	gw = m.Env.PyErr_Occurred(m)
	a = m.M
	if gw == 0 {
		goto c9
	}
	lB = m.G16
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	lD = m.Env.PyErr_GivenExceptionMatches(m, gw, lC)
	a = m.M
	if lD == 0 {
		goto bm
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c9:
	gx = Fn3510(m, dp)
	a = m.M
	if gx == 0 {
		goto bm
	}
	F = gx
	goto ba
cX:
	lM = *(*int32)(unsafe.Add(a, uint32(E)+12))
	lN = *(*int32)(unsafe.Add(a, uint32(F)+12))
	be = lM - lN
	goto bc
br:
	gH = 0
	if gH <= dx {
		bf = dx
		goto s
	}
	s = E
	t = F
	u = i
	v = f
	w = g
	x = gH
	y = 90
	z = d
	A = k
	B = j
	C = c
	goto a
bb:
	lK = m.Env.PyObject_RichCompare(m, E, F, int32(4))
	a = m.M
	lL = Fn3560(m, lK)
	a = m.M
	dx = lL
	goto br
cU:
	lI = m.G29
	if gy != lI {
		goto bb
	}
	lJ = Fn3576(m, E, F)
	a = m.M
	dx = lJ
	goto br
cV:
	gz = 3
	ds = bc & gz
	gA = dr & gz
	if !(uint32(ds) <= uint32(gA)) {
		cl = -1
		goto ac
	}
	if !(uint32(gA) <= uint32(ds)) {
		cl = 1
		goto ac
	}
	gB = 3
	gC = int32(uint32(bc) >> (uint(gB) % 32))
	gD = (gC - int32(uint32(dr)>>(uint(gB)%32))) * (1 - ds)
	if gD != 0 {
		cl = gD
		goto ac
	}
	bd = gC
	goto cW
cZ:
	gI = 0 - be
	goto c0
da:
	gY = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if gT != 0 {
		goto db
	}
	gZ = gY
dc:
	l8 = m.Env.PyLong_FromLong(m, gZ+-1)
	a = m.M
	G = l8
	goto h
c1:
	gV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gV {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = gV + 1
dd:
	gW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gW {
		D = f
		c = g
		o = i
		h = g
		p = k
		ac = j
		goto P
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gX
	if gX != 0 {
		D = f
		c = g
		o = i
		h = g
		p = k
		ac = j
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	D = f
	c = g
	o = i
	h = g
	p = k
	ac = j
	goto P
c2:
	gP = m.Env.PyErr_Occurred(m)
	a = m.M
	if gP == 0 {
		goto de
	}
	lQ = m.G16
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	lS = m.Env.PyErr_GivenExceptionMatches(m, gP, lR)
	a = m.M
	if lS == 0 {
		goto bn
	}
	m.Env.PyErr_Clear(m)
	a = m.M
de:
	gQ = Fn3510(m, dy)
	a = m.M
	if gQ == 0 {
		goto bn
	}
	q = gQ
	goto bf
c3:
	l5 = m.G29
	if gR != l5 {
		goto df
	}
	ng = *(*float64)(unsafe.Add(a, uint32(q)+8))
	l6 = m.Env.PyFloat_FromDouble(m, base.F64_add(ng, float64(-1)))
	a = m.M
	G = l6
	goto h
c4:
	gT = dz & 2
	gU = int32(uint32(dz) >> 3)
	if gU == 1 {
		goto da
	}
	if gU != 2 {
		goto dg
	}
	jU = int64(*(*uint32)(unsafe.Add(a, uint32(q)+16)))
	jV = int64(*(*uint32)(unsafe.Add(a, uint32(q)+12)))
	d2 = jU<<30 | jV
	if gT != 0 {
		goto dh
	}
	d3 = d2
di:
	lW = m.Env.PyLong_FromLongLong(m, d3+-1)
	a = m.M
	G = lW
	goto h
dg:
	lX = m.G28
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+48))
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)+4))
	l4 = m.T0[lZ].(func(*base.Module, int32, int32) int32)(m, q, gS)
	a = m.M
	G = l4
	goto h
dh:
	d3 = 0 - d2
	goto di
df:
	l7 = m.Env.PyNumber_Subtract(m, q, gS)
	a = m.M
	G = l7
	goto h
db:
	gZ = 0 - gY
	goto dc
f:
	if J != 0 {
		goto dj
	}
	hv = 0
	ag = hv
	ah = i
	ai = b
	aj = j
	ak = k
	al = f
	am = g
	an = hv
	ao = r
	ap = d
	aq = 94
	ar = c
	goto d
dk:
	ht = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if hr != 0 {
		goto dl
	}
	hu = ht
dm:
	mG = m.Env.PyLong_FromLong(m, hu+-1)
	a = m.M
	J = mG
	goto f
bi:
	mB = *(*int32)(unsafe.Add(a, uint32(g2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mB
	mC = m.G1
	mD = m.G12
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	mF = m.Env.PyErr_Format(m, mE, mC+61493, b+64)
	a = m.M
	aN = G
	aO = i
	aP = g
	aQ = 0
	aR = 93
	goto e
c5:
	ha = 0
	hb = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[398])))
	mc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[403])))
	md = m.Env.PyDict_SetItem(m, ae, mb, mc)
	a = m.M
	if md < ha {
		goto i
	}
	me = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hc = *(*int32)(unsafe.Add(a, uint32(me)+64))
	if hc == 0 {
		goto dn
	}
	mf = m.G1
	mg = m.Env.Py_EnterRecursiveCall(m, mf+11065)
	a = m.M
	if mg != 0 {
		goto i
	}
	hd = m.T0[hc].(func(*base.Module, int32, int32, int32) int32)(m, d, X, ae)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hd != 0 {
		cm = hd
		goto bs
	}
	mh = m.Env.PyErr_Occurred(m)
	a = m.M
	if mh != 0 {
		goto i
	}
	mi = m.G1
	mj = m.G19
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	m.Env.PyErr_SetString(m, mk, mi+43629)
	a = m.M
	goto i
bs:
	hf = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hf {
		goto bt
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hg
	if hg != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bt:
	hh = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hh {
		goto bu
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hi
	if hi != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bu:
	hj = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < hj {
		goto bv
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = hk
	if hk != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
bv:
	hl = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[381])))
	dD = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[401])))
	mm = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	bi = m.Env.X_PyDict_GetItem_KnownHash(m, ml, dD, mm)
	a = m.M
	if bi == 0 {
		goto do
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hm {
		r = bi
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = hm + 1
	r = bi
bw:
	hp = *(*int32)(unsafe.Add(a, uint32(r)+4))
	mq = m.G28
	mr = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[402])))
	if hp != mq {
		goto dp
	}
	dE = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if dE&1 == 0 {
		goto dq
	}
	ms = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	J = ms
	goto f
dn:
	he = m.Env.PyObject_Call(m, d, X, ae)
	a = m.M
	if he == 0 {
		goto i
	}
	cm = he
	goto bs
do:
	hn = m.Env.PyErr_Occurred(m)
	a = m.M
	if hn == 0 {
		goto dr
	}
	mn = m.G16
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	mp = m.Env.PyErr_GivenExceptionMatches(m, hn, mo)
	a = m.M
	if mp == 0 {
		goto bp
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dr:
	ho = Fn3510(m, dD)
	a = m.M
	if ho == 0 {
		goto bp
	}
	r = ho
	goto bw
dp:
	my = m.G29
	if hp != my {
		goto ds
	}
	nh = *(*float64)(unsafe.Add(a, uint32(r)+8))
	mz = m.Env.PyFloat_FromDouble(m, base.F64_add(nh, float64(-1)))
	a = m.M
	J = mz
	goto f
dq:
	hr = dE & 2
	hs = int32(uint32(dE) >> 3)
	if hs == 1 {
		goto dk
	}
	if hs != 2 {
		goto dt
	}
	jW = int64(*(*uint32)(unsafe.Add(a, uint32(r)+16)))
	jX = int64(*(*uint32)(unsafe.Add(a, uint32(r)+12)))
	d4 = jW<<30 | jX
	if hr != 0 {
		goto du
	}
	d5 = d4
dv:
	mt = m.Env.PyLong_FromLongLong(m, d5+-1)
	a = m.M
	J = mt
	goto f
dt:
	mu = m.G28
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+48))
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+4))
	mx = m.T0[mw].(func(*base.Module, int32, int32) int32)(m, r, hq)
	a = m.M
	J = mx
	goto f
du:
	d5 = 0 - d4
	goto dv
ds:
	mA = m.Env.PyNumber_Subtract(m, r, hq)
	a = m.M
	J = mA
	goto f
dl:
	hu = 0 - ht
	goto dm
dj:
	hw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hw {
		goto bx
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hx
	if hx != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bx:
	hy = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(hy)+56))
	if dF == 0 {
		goto by
	}
	mH = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	if mH == 0 {
		goto by
	}
	hz = m.G5
	bj = m.Env.PySlice_New(m, J, hz, hz)
	a = m.M
	if bj == 0 {
		goto bq
	}
	mI = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	cn = m.T0[mI].(func(*base.Module, int32, int32) int32)(m, g, bj)
	a = m.M
	hA = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hA {
		goto bz
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = hB
	if hB != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bz:
	if cn == 0 {
		goto bq
	}
	hC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hC {
		goto bA
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hD
	if hD != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bA:
	hE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hE {
		goto bB
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hF
	if hF != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bB:
	hG = m.Env.PyObject_Size(m, cn)
	a = m.M
	if hG == -1 {
		hL = cn
		goto a9
	}
	g = cn
	gt = hG
	goto cS
by:
	goto c8
cv:
	hV = m.Env.PyErr_Occurred(m)
	a = m.M
	if hV == 0 {
		goto dw
	}
	mR = m.G16
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	mT = m.Env.PyErr_GivenExceptionMatches(m, hV, mS)
	a = m.M
	if mT == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dw:
	hW = Fn3510(m, dG)
	a = m.M
	if hW == 0 {
		goto as
	}
	Y = hW
	goto aS
cw:
	dH = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	hX = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < hX {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = hX + 1
dx:
	hY = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < hY {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = hY + 1
dy:
	hZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hZ {
		goto bC
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = h0
	if h0 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bC:
	bl = dH
	aL = dI
	h1 = 4
	h2 = b + 128
	goto cx
cy:
	h8 = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	if 0 <= h8 {
		h9 = h8
		goto cz
	}
	s = l
	t = 0
	u = N
	v = f
	w = h
	x = O
	y = h7
	z = d
	A = k
	B = j
	C = c
	goto a
cA:
	ic = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[381])))
	dK = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[404])))
	m1 = *(*int32)(unsafe.Add(a, uint32(dK)+12))
	bm = m.Env.X_PyDict_GetItem_KnownHash(m, m0, dK, m1)
	a = m.M
	if bm == 0 {
		goto dz
	}
	id = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < id {
		Z = bm
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = id + 1
	Z = bm
bD:
	m5 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	m6 = m.G21
	if m5 == m6 {
		goto dA
	}
	il = -2147483647
	bn = Z
	aM = 0
	im = cb
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aM
	cp = Fn3502(m, bn, im, il)
	a = m.M
	if aM == 0 {
		goto ad
	}
	in = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < in {
		goto ad
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = io
	if io != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ad:
	ip = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ip {
		goto bE
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = iq
	if iq != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bE:
	if cp != 0 {
		goto dC
	}
	iI = 0
	iJ = 79
	goto ar
dz:
	ie = m.Env.PyErr_Occurred(m)
	a = m.M
	if ie == 0 {
		goto dD
	}
	m2 = m.G16
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	m4 = m.Env.PyErr_GivenExceptionMatches(m, ie, m3)
	a = m.M
	if m4 == 0 {
		goto au
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dD:
	ig = Fn3510(m, dK)
	a = m.M
	if ig == 0 {
		goto au
	}
	Z = ig
	goto bD
dA:
	dL = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	ih = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < ih {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = ih + 1
dE:
	ii = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < ii {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = ii + 1
dF:
	ij = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ij {
		goto bF
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ik
	if ik != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bF:
	il = 2
	bn = dL
	aM = dM
	im = b + 128
	goto dB
dC:
	ir = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ir {
		H = cp
		goto V
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = is
	if is != 0 {
		H = cp
		goto V
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	H = cp
	goto V
aW:
	iy = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cs = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if iy <= cs {
		goto bG
	}
	if cs <= iy>>1 {
		goto bG
	}
	iz = *(*int32)(unsafe.Add(a, uint32(H)))
	if iz < 1073741824 {
		dN = H
		iA = cs
		iB = iz
		goto cC
	}
	dO = H
	ct = cs
	goto aY
aX:
	na = m.Env.PyList_Append(m, f, cr)
	a = m.M
	if na != -1 {
		i = H
		U = co
		goto S
	}
	iF = 81
	goto av
bG:
	nb = m.Env.PyList_Append(m, f, H)
	a = m.M
	if nb != -1 {
		i = H
		U = co
		goto S
	}
	s = l
	t = dJ
	u = H
	v = f
	w = h
	x = 0
	y = 83
	z = d
	A = k
	B = j
	C = c
	goto a
b3:
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = iD
	iE = 0
	if iD != 0 {
		bo = iE
		bp = cx
		bq = b
		br = cE
		bs = cD
		bt = cv
		bu = cw
		bv = cy
		bw = cz
		bx = cA
		by = cB
		bz = cC
		goto n
	}
	iQ = cu
	iR = iE
	iS = cx
	iT = cv
	iU = cw
	iV = cy
	iW = cz
	iX = cB
	iY = cA
	iZ = cD
	i0 = cE
	i1 = cC
	goto ao
}
func Fn3830(m *base.Module, l0 int32) int32 {
	a := m.M
	var hD, b, cm, hE, bf, hF, ab, cn, co, hG, hH, hI, cp, g, cq, hJ int32
	var bg, hK, ac, cr, cs, hL, hM, hN, ct, F, hO, hP, bh, bi, cu, cv int32
	var cw, cx, ad, cy, G, cz, hQ, hR, aU, cA, cB, cC, cD, cE, cF, cG int32
	var cH, cI, hS, bj, hT, ae, cJ, cK, hU, hV, hW, cL, h, cM, hX, bk int32
	var hY, af, cN, cO, hZ, h0, h1, cP, H, h2, h3, bl, bm, cQ, cR, cS int32
	var cT, ag, cU, I, cV, h4, h5, aV, cW, cX, cY, cZ, c0, c1, c2, c3 int32
	var c4, h6, bn, h7, ah, c5, c6, h8, h9, ia, c7, i, c8, ib, bo, ic int32
	var ai, c9, da, id, ie, ig, db, J, ih, ii, bp, bq, dc, dd, de, df int32
	var K, dg, aj, dh, ij, ik, aW, di, dj, dk, dl, dm, dn, do, dp, dq int32
	var il, br, im, ak, dr, ds, in, io, ip, dt, j, du, iq, bs, ir, al int32
	var dv, dw, is, it, iu, dx, L, iv, iw, bt, bu, dy, dz, dA, dB, am int32
	var dC, N, dD, ix, iy, aX, dE, dF, dG, dH, dI, dJ, dK, dL, dM, iz int32
	var bv, iA, an, dN, dO, iB, iC, iD, dP, d, dQ, iE, bw, iF, ao, dR int32
	var dS, iG, iH, iI, dT, O, iJ, iK, bx, by, dU, dV, dW, dX, ap, dY int32
	var P, dZ, iL, iM, aY, d0, d1, d2, d3, d4, d5, d6, d7, d8, iN, bz int32
	var iO, aq, d9, ea, iP, iQ, iR, eb, k, ec, iS, bA, iT, ar, ed, ee int32
	var iU, iV, iW, ef, Q, iX, iY, bB, bC, eg, eh, ei, ej, R, ek, as int32
	var el, iZ, i0, aZ, em, en, eo, ep, eq, er, es, et, eu, i1, bD, i2 int32
	var at, ev, ew, i3, i4, i5, ex, l, ey, i6, bE, i7, au, ez, eA, i8 int32
	var i9, ja, eB, S, jb, jc, bF, bG, eC, eD, eE, eF, av, eG, T, eH int32
	var jd, je, a0, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, jf, bH, jg, aw int32
	var eR, eS, jh, ji, jj, eT, e, eU, jk, bI, jl, ax, eV, eW, jm, jn int32
	var jo, eX, U, jp, jq, bJ, bK, eY, eZ, e0, e1, ay, e2, V, e3, jr int32
	var js, a1, e4, e5, e6, e7, e8, e9, fa, fb, fc, jt, bL, ju, az, fd int32
	var fe, jv, jw, jx, ff, n, fg, jy, bM, jz, aA, fh, fi, jA, jB, jC int32
	var fj, W, jD, jE, bN, bO, fk, fl, fm, fn, X, fo, aB, fp, jF, jG int32
	var a2, fq, fr, fs, ft, fu, fv, fw, fx, jH, jI, q, jJ, jK, aC, jL int32
	var jM, bP, bQ, fy, fz, fA, fB, aD, bR, fC, fD, jN, jO, a3, fE, fF int32
	var fG, fH, fI, fJ, jP, jQ, r, jR, jS, aE, jT, jU, bS, bT, fK, fL int32
	var fM, fN, aF, bU, fO, fP, jV, jW, a4, fQ, fR, fS, fT, fU, fV, jX int32
	var jY, s, jZ, j0, aG, j1, j2, bV, bW, fW, fX, fY, fZ, f0, bX, aH int32
	var f1, j3, j4, a5, f2, f3, f4, f5, f6, f7, j5, j6, t, j7, j8, aI int32
	var j9, ka, bY, bZ, f8, f9, ga, gb, aJ, b0, gc, gd, kb, kc, a6, ge int32
	var gf, gg, gh, gi, gj, kd, ke, u, kf, kg, aK, kh, ki, b1, b2, gk int32
	var gl, gm, gn, aL, b3, gp, gq, kj, kk, a7, gr, gs, gt, gu, gv, gw int32
	var kl, km, v, kn, ko, aM, kp, kq, b4, b5, gx, gy, gz, gA, gB, b6 int32
	var aN, gC, kr, ks, a8, gD, gE, gF, gG, gH, gI, kt, ku, w, kv, kw int32
	var aO, kx, ky, b7, b8, gJ, gK, gL, gM, aP, b9, gN, gO, kz, kA, a9 int32
	var gP, gQ, gR, gS, gT, gU, kB, kC, x, kD, kE, aQ, kF, kG, ca, cb int32
	var gV, gW, gX, gY, aR, cc, gZ, g0, kH, kI, ba, g1, g2, g3, g4, g5 int32
	var g6, kJ, kK, f, cd, ce, kL, kM, C, cf, B, kN, cg, g7, kO, kP int32
	var g8, kQ, ch, g9, kR, kS, ha, kT, kU, ci, cj, hb, hc, hd, he, ck int32
	var aS, hf, hg, bb, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, Y int32
	var Z, aa, bc, bd, be, aT, hs, ht, o, p, hu, hv, y, z, A, hw int32
	var hx, D, E, hy, hz, hA, hB, c, hC, cl int32
	hD = m.G0
	b = hD - 16
	m.G0 = b
	cm = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[405])))
	bf = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[406])))
	hF = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, hE, bf, hF)
	a = m.M
	if ab == 0 {
		goto bm
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cn {
		g = ab
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cn + 1
	g = ab
p:
	cq = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[405])))
	bg = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[407])))
	hK = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, hJ, bg, hK)
	a = m.M
	if ac == 0 {
		goto bn
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cr {
		F = ac
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cr + 1
	F = ac
q:
	hO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hP = m.G21
	if hO == hP {
		goto bo
	}
	ad = g
	cy = b | 4
	G = 0
	cz = -2147483645
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	hQ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[408])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = hR
	aU = Fn3608(m, ad, cy, cz)
	a = m.M
	if G == 0 {
		goto f
	}
	cA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cA {
		goto f
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cB
	if cB != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
f:
	cC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cC {
		goto r
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cD
	if cD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
r:
	cE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cE {
		goto s
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cF
	if cF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
s:
	if aU != 0 {
		goto bq
	}
	c = 989
a:
	hC = m.G1
	Fn3622(m, hC+5870, c, hC+2194)
	a = m.M
	cl = 0
t:
	m.G0 = b + 16
	return cl
bm:
	co = m.Env.PyErr_Occurred(m)
	a = m.M
	if co == 0 {
		goto u
	}
	hG = m.G16
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = m.Env.PyErr_GivenExceptionMatches(m, co, hH)
	a = m.M
	if hI != 0 {
		goto br
	}
	c = 989
	goto a
u:
	cp = Fn3625(m, bf)
	a = m.M
	if cp != 0 {
		g = cp
		goto p
	}
	c = 989
	goto a
br:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
v:
	m.Env.X_Py_Dealloc(m, hA)
	a = m.M
	c = hB
	goto a
e:
	if D == 0 {
		c = E
		goto a
	}
	hy = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hy {
		c = E
		goto a
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hz
	if hz != 0 {
		c = E
		goto a
	}
	hA = D
	hB = E
	goto v
c:
	hw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hw {
		D = z
		E = A
		goto e
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hx
	if hx != 0 {
		D = z
		E = A
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	D = z
	E = A
	goto e
w:
	y = g
	z = 0
	A = 989
	goto c
bn:
	cs = m.Env.PyErr_Occurred(m)
	a = m.M
	if cs == 0 {
		goto bs
	}
	hL = m.G16
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = m.Env.PyErr_GivenExceptionMatches(m, cs, hM)
	a = m.M
	if hN == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bs:
	ct = Fn3625(m, bg)
	a = m.M
	if ct == 0 {
		goto w
	}
	F = ct
	goto q
bo:
	bh = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cu {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cu + 1
bt:
	cv = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cv {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cv + 1
bu:
	cw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cw {
		goto x
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cx
	if cx != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	ad = bh
	cy = b
	G = bi
	cz = 4
	goto bp
bq:
	cG = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cG {
		goto y
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = cH
	if cH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
y:
	cI = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[405])))
	bj = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[406])))
	hT = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, hS, bj, hT)
	a = m.M
	if ae == 0 {
		goto bv
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cJ {
		h = ae
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cJ + 1
	h = ae
z:
	cM = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[405])))
	bk = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[409])))
	hY = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, hX, bk, hY)
	a = m.M
	if af == 0 {
		goto bw
	}
	cN = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cN {
		H = af
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cN + 1
	H = af
A:
	h2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	h3 = m.G21
	if h2 == h3 {
		goto bx
	}
	ag = h
	cU = b | 4
	I = 0
	cV = -2147483645
by:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h5
	aV = Fn3608(m, ag, cU, cV)
	a = m.M
	if I == 0 {
		goto g
	}
	cW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cW {
		goto g
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cX
	if cX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
g:
	cY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cY {
		goto B
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cZ
	if cZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
B:
	c0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c0 {
		goto C
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c1
	if c1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
C:
	if aV != 0 {
		goto bz
	}
	c = 990
	goto a
bv:
	cK = m.Env.PyErr_Occurred(m)
	a = m.M
	if cK == 0 {
		goto D
	}
	hU = m.G16
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	hW = m.Env.PyErr_GivenExceptionMatches(m, cK, hV)
	a = m.M
	if hW != 0 {
		goto bA
	}
	c = 990
	goto a
D:
	cL = Fn3625(m, bj)
	a = m.M
	if cL != 0 {
		h = cL
		goto z
	}
	c = 990
	goto a
bA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
b:
	hu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hu {
		c = p
		goto a
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hv
	if hv != 0 {
		c = p
		goto a
	}
	hA = o
	hB = p
	goto v
bw:
	cO = m.Env.PyErr_Occurred(m)
	a = m.M
	if cO == 0 {
		goto bB
	}
	hZ = m.G16
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h1 = m.Env.PyErr_GivenExceptionMatches(m, cO, h0)
	a = m.M
	if h1 == 0 {
		goto bC
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bB:
	cP = Fn3625(m, bk)
	a = m.M
	if cP != 0 {
		H = cP
		goto A
	}
bC:
	o = h
	p = 990
	goto b
bx:
	bl = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cQ {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cQ + 1
bD:
	cR = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cR {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cR + 1
bE:
	cS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cS {
		goto E
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cT
	if cT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	ag = bl
	cU = b
	I = bm
	cV = 4
	goto by
bz:
	c2 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < c2 {
		goto F
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = c3
	if c3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
F:
	c4 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[405])))
	bn = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[406])))
	h7 = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, h6, bn, h7)
	a = m.M
	if ah == 0 {
		goto bF
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c5 {
		i = ah
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = c5 + 1
	i = ah
G:
	c8 = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[405])))
	bo = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[411])))
	ic = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, ib, bo, ic)
	a = m.M
	if ai == 0 {
		goto bG
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c9 {
		J = ai
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = c9 + 1
	J = ai
H:
	ih = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ii = m.G21
	if ih == ii {
		goto bH
	}
	K = 0
	dg = b | 4
	aj = i
	dh = -2147483645
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	ij = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ik
	aW = Fn3608(m, aj, dg, dh)
	a = m.M
	if K == 0 {
		goto h
	}
	di = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < di {
		goto h
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dj
	if dj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	dk = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dk {
		goto I
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dl
	if dl != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
I:
	dm = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dm {
		goto J
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dn
	if dn != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
J:
	if aW != 0 {
		goto bJ
	}
	c = 991
	goto a
bF:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto K
	}
	h8 = m.G16
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = m.Env.PyErr_GivenExceptionMatches(m, c6, h9)
	a = m.M
	if ia != 0 {
		goto bK
	}
	c = 991
	goto a
K:
	c7 = Fn3625(m, bn)
	a = m.M
	if c7 != 0 {
		i = c7
		goto G
	}
	c = 991
	goto a
bK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
i:
	hs = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < hs {
		goto L
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ht
	if ht != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
L:
	if bc == 0 {
		D = bd
		E = be
		goto e
	}
	y = bc
	z = bd
	A = be
	goto c
d:
	bc = 0
	bd = Y
	be = Z
	aT = aa
	goto i
M:
	Y = 0
	Z = 991
	aa = i
	goto d
bG:
	da = m.Env.PyErr_Occurred(m)
	a = m.M
	if da == 0 {
		goto bL
	}
	id = m.G16
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	ig = m.Env.PyErr_GivenExceptionMatches(m, da, ie)
	a = m.M
	if ig == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bL:
	db = Fn3625(m, bo)
	a = m.M
	if db == 0 {
		goto M
	}
	J = db
	goto H
bH:
	bp = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < dc {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = dc + 1
bM:
	dd = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dd {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = dd + 1
bN:
	de = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < de {
		goto N
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = df
	if df != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	K = bq
	dg = b
	aj = bp
	dh = 4
	goto bI
bJ:
	do = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < do {
		goto O
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = dp
	if dp != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
O:
	dq = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[405])))
	br = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[406])))
	im = *(*int32)(unsafe.Add(a, uint32(br)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, il, br, im)
	a = m.M
	if ak == 0 {
		goto bO
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dr {
		j = ak
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = dr + 1
	j = ak
P:
	du = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[405])))
	bs = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[412])))
	ir = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, iq, bs, ir)
	a = m.M
	if al == 0 {
		goto bP
	}
	dv = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dv {
		L = al
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dv + 1
	L = al
Q:
	iv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iw = m.G21
	if iv == iw {
		goto bQ
	}
	am = j
	dC = b | 4
	N = 0
	dD = -2147483645
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = iy
	aX = Fn3608(m, am, dC, dD)
	a = m.M
	if N == 0 {
		goto j
	}
	dE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dE {
		goto j
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dF
	if dF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
j:
	dG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dG {
		goto R
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dH
	if dH != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
R:
	dI = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dI {
		goto S
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dJ
	if dJ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
S:
	if aX != 0 {
		goto bS
	}
	c = 992
	goto a
bO:
	ds = m.Env.PyErr_Occurred(m)
	a = m.M
	if ds == 0 {
		goto T
	}
	in = m.G16
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = m.Env.PyErr_GivenExceptionMatches(m, ds, io)
	a = m.M
	if ip != 0 {
		goto bT
	}
	c = 992
	goto a
T:
	dt = Fn3625(m, br)
	a = m.M
	if dt != 0 {
		j = dt
		goto P
	}
	c = 992
	goto a
bT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
U:
	y = j
	z = 0
	A = 992
	goto c
bP:
	dw = m.Env.PyErr_Occurred(m)
	a = m.M
	if dw == 0 {
		goto bU
	}
	is = m.G16
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = m.Env.PyErr_GivenExceptionMatches(m, dw, it)
	a = m.M
	if iu == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bU:
	dx = Fn3625(m, bs)
	a = m.M
	if dx == 0 {
		goto U
	}
	L = dx
	goto Q
bQ:
	bt = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dy {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dy + 1
bV:
	dz = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < dz {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = dz + 1
bW:
	dA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dA {
		goto V
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dB
	if dB != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
V:
	am = bt
	dC = b
	N = bu
	dD = 4
	goto bR
bS:
	dK = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dK {
		goto W
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = dL
	if dL != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
W:
	dM = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[405])))
	bv = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[406])))
	iA = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, iz, bv, iA)
	a = m.M
	if an == 0 {
		goto bX
	}
	dN = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dN {
		d = an
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dN + 1
	d = an
X:
	dQ = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[405])))
	bw = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[413])))
	iF = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, iE, bw, iF)
	a = m.M
	if ao == 0 {
		goto bY
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dR {
		O = ao
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dR + 1
	O = ao
Y:
	iJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iK = m.G21
	if iJ == iK {
		goto bZ
	}
	ap = d
	dY = b | 4
	P = 0
	dZ = -2147483645
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	iL = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = iM
	aY = Fn3608(m, ap, dY, dZ)
	a = m.M
	if P == 0 {
		goto k
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d0 {
		goto k
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d1
	if d1 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
k:
	d2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < d2 {
		goto Z
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = d3
	if d3 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Z:
	d4 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < d4 {
		goto aa
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = d5
	if d5 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aa:
	if aY != 0 {
		goto b1
	}
	c = 993
	goto a
bX:
	dO = m.Env.PyErr_Occurred(m)
	a = m.M
	if dO == 0 {
		goto ab
	}
	iB = m.G16
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = m.Env.PyErr_GivenExceptionMatches(m, dO, iC)
	a = m.M
	if iD != 0 {
		goto b2
	}
	c = 993
	goto a
ab:
	dP = Fn3625(m, bv)
	a = m.M
	if dP != 0 {
		d = dP
		goto X
	}
	c = 993
	goto a
b2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ab
bY:
	dS = m.Env.PyErr_Occurred(m)
	a = m.M
	if dS == 0 {
		goto ac
	}
	iG = m.G16
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	iI = m.Env.PyErr_GivenExceptionMatches(m, dS, iH)
	a = m.M
	if iI != 0 {
		goto b3
	}
	o = d
	p = 993
	goto b
ac:
	dT = Fn3625(m, bw)
	a = m.M
	if dT != 0 {
		O = dT
		goto Y
	}
	o = d
	p = 993
	goto b
b3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
bZ:
	bx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	by = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dU = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dU {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dU + 1
b4:
	dV = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dV {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = dV + 1
b5:
	dW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dW {
		goto ad
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dX
	if dX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ad:
	ap = bx
	dY = b
	P = by
	dZ = 4
	goto b0
b1:
	d6 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < d6 {
		goto ae
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = d7
	if d7 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ae:
	d8 = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[405])))
	bz = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[406])))
	iO = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, iN, bz, iO)
	a = m.M
	if aq == 0 {
		goto b6
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < d9 {
		k = aq
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = d9 + 1
	k = aq
af:
	ec = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[405])))
	bA = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[413])))
	iT = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, iS, bA, iT)
	a = m.M
	if ar == 0 {
		goto b7
	}
	ed = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ed {
		Q = ar
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = ed + 1
	Q = ar
ag:
	iX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	iY = m.G21
	if iX == iY {
		goto b8
	}
	R = 0
	ek = b | 4
	as = k
	el = -2147483645
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	iZ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i0
	aZ = Fn3608(m, as, ek, el)
	a = m.M
	if R == 0 {
		goto l
	}
	em = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < em {
		goto l
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = en
	if en != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
l:
	eo = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eo {
		goto ah
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ep
	if ep != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ah:
	eq = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eq {
		goto ai
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = er
	if er != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ai:
	if aZ != 0 {
		goto ca
	}
	c = 994
	goto a
b6:
	ea = m.Env.PyErr_Occurred(m)
	a = m.M
	if ea == 0 {
		goto aj
	}
	iP = m.G16
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	iR = m.Env.PyErr_GivenExceptionMatches(m, ea, iQ)
	a = m.M
	if iR != 0 {
		goto cb
	}
	c = 994
	goto a
aj:
	eb = Fn3625(m, bz)
	a = m.M
	if eb != 0 {
		k = eb
		goto af
	}
	c = 994
	goto a
cb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
ak:
	Y = 0
	Z = 994
	aa = k
	goto d
b7:
	ee = m.Env.PyErr_Occurred(m)
	a = m.M
	if ee == 0 {
		goto cc
	}
	iU = m.G16
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	iW = m.Env.PyErr_GivenExceptionMatches(m, ee, iV)
	a = m.M
	if iW == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cc:
	ef = Fn3625(m, bA)
	a = m.M
	if ef == 0 {
		goto ak
	}
	Q = ef
	goto ag
b8:
	bB = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(k)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < eg {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = eg + 1
cd:
	eh = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < eh {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = eh + 1
ce:
	ei = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ei {
		goto al
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ej
	if ej != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
al:
	R = bC
	ek = b
	as = bB
	el = 4
	goto b9
ca:
	es = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < es {
		goto am
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = et
	if et != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
am:
	eu = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[405])))
	bD = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[406])))
	i2 = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, i1, bD, i2)
	a = m.M
	if at == 0 {
		goto cf
	}
	ev = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ev {
		l = at
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = ev + 1
	l = at
an:
	ey = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[405])))
	bE = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[416])))
	i7 = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, i6, bE, i7)
	a = m.M
	if au == 0 {
		goto cg
	}
	ez = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ez {
		S = au
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = ez + 1
	S = au
ao:
	jb = *(*int32)(unsafe.Add(a, uint32(l)+4))
	jc = m.G21
	if jb == jc {
		goto ch
	}
	av = l
	eG = b | 4
	T = 0
	eH = -2147483645
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	jd = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[417])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = je
	a0 = Fn3608(m, av, eG, eH)
	a = m.M
	if T == 0 {
		goto m
	}
	eI = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eI {
		goto m
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eJ
	if eJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
m:
	eK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eK {
		goto ap
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eL
	if eL != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ap:
	eM = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eM {
		goto aq
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eN
	if eN != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aq:
	if a0 != 0 {
		goto cj
	}
	c = 995
	goto a
cf:
	ew = m.Env.PyErr_Occurred(m)
	a = m.M
	if ew == 0 {
		goto ar
	}
	i3 = m.G16
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	i5 = m.Env.PyErr_GivenExceptionMatches(m, ew, i4)
	a = m.M
	if i5 != 0 {
		goto ck
	}
	c = 995
	goto a
ar:
	ex = Fn3625(m, bD)
	a = m.M
	if ex != 0 {
		l = ex
		goto an
	}
	c = 995
	goto a
ck:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ar
as:
	y = l
	z = 0
	A = 995
	goto c
cg:
	eA = m.Env.PyErr_Occurred(m)
	a = m.M
	if eA == 0 {
		goto cl
	}
	i8 = m.G16
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	ja = m.Env.PyErr_GivenExceptionMatches(m, eA, i9)
	a = m.M
	if ja == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cl:
	eB = Fn3625(m, bE)
	a = m.M
	if eB == 0 {
		goto as
	}
	S = eB
	goto ao
ch:
	bF = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(l)+12))
	eC = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < eC {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = eC + 1
cm:
	eD = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < eD {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = eD + 1
cn:
	eE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eE {
		goto at
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eF
	if eF != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
at:
	av = bF
	eG = b
	T = bG
	eH = 4
	goto ci
cj:
	eO = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eO {
		goto au
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eP
	if eP != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
au:
	eQ = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[405])))
	bH = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[406])))
	jg = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, jf, bH, jg)
	a = m.M
	if aw == 0 {
		goto co
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eR {
		e = aw
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = eR + 1
	e = aw
av:
	eU = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[405])))
	bI = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[416])))
	jl = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, jk, bI, jl)
	a = m.M
	if ax == 0 {
		goto cp
	}
	eV = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eV {
		U = ax
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = eV + 1
	U = ax
aw:
	jp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jq = m.G21
	if jp == jq {
		goto cq
	}
	ay = e
	e2 = b | 4
	V = 0
	e3 = -2147483645
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	jr = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = js
	a1 = Fn3608(m, ay, e2, e3)
	a = m.M
	if V == 0 {
		goto n
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < e4 {
		goto n
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = e5
	if e5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
n:
	e6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < e6 {
		goto ax
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = e7
	if e7 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ax:
	e8 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < e8 {
		goto ay
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = e9
	if e9 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ay:
	if a1 != 0 {
		goto cs
	}
	c = 996
	goto a
co:
	eS = m.Env.PyErr_Occurred(m)
	a = m.M
	if eS == 0 {
		goto az
	}
	jh = m.G16
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	jj = m.Env.PyErr_GivenExceptionMatches(m, eS, ji)
	a = m.M
	if jj != 0 {
		goto ct
	}
	c = 996
	goto a
az:
	eT = Fn3625(m, bH)
	a = m.M
	if eT != 0 {
		e = eT
		goto av
	}
	c = 996
	goto a
ct:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto az
cp:
	eW = m.Env.PyErr_Occurred(m)
	a = m.M
	if eW == 0 {
		goto aA
	}
	jm = m.G16
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = m.Env.PyErr_GivenExceptionMatches(m, eW, jn)
	a = m.M
	if jo != 0 {
		goto cu
	}
	o = e
	p = 996
	goto b
aA:
	eX = Fn3625(m, bI)
	a = m.M
	if eX != 0 {
		U = eX
		goto aw
	}
	o = e
	p = 996
	goto b
cu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aA
cq:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eY = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < eY {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = eY + 1
cv:
	eZ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < eZ {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = eZ + 1
cw:
	e0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e0 {
		goto aB
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = e1
	if e1 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aB:
	ay = bJ
	e2 = b
	V = bK
	e3 = 4
	goto cr
cs:
	fa = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fa {
		goto aC
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fb
	if fb != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aC:
	fc = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[405])))
	bL = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[406])))
	ju = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, jt, bL, ju)
	a = m.M
	if az == 0 {
		goto cx
	}
	fd = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fd {
		n = az
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = fd + 1
	n = az
aD:
	fg = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[405])))
	bM = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[416])))
	jz = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, jy, bM, jz)
	a = m.M
	if aA == 0 {
		goto cy
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fh {
		W = aA
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = fh + 1
	W = aA
aE:
	jD = *(*int32)(unsafe.Add(a, uint32(n)+4))
	jE = m.G21
	if jD == jE {
		goto cz
	}
	X = 0
	fo = b | 4
	aB = n
	fp = -2147483645
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	jF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = jG
	a2 = Fn3608(m, aB, fo, fp)
	a = m.M
	if X == 0 {
		goto o
	}
	fq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fq {
		goto o
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fr
	if fr != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
o:
	fs = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fs {
		goto aF
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ft
	if ft != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aF:
	fu = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fu {
		goto aG
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fv
	if fv != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aG:
	if a2 != 0 {
		goto cB
	}
	c = 997
	goto a
cx:
	fe = m.Env.PyErr_Occurred(m)
	a = m.M
	if fe == 0 {
		goto aH
	}
	jv = m.G16
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	jx = m.Env.PyErr_GivenExceptionMatches(m, fe, jw)
	a = m.M
	if jx != 0 {
		goto cC
	}
	c = 997
	goto a
aH:
	ff = Fn3625(m, bL)
	a = m.M
	if ff != 0 {
		n = ff
		goto aD
	}
	c = 997
	goto a
cC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aH
aI:
	Y = 0
	Z = 997
	aa = n
	goto d
cy:
	fi = m.Env.PyErr_Occurred(m)
	a = m.M
	if fi == 0 {
		goto cD
	}
	jA = m.G16
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	jC = m.Env.PyErr_GivenExceptionMatches(m, fi, jB)
	a = m.M
	if jC == 0 {
		goto aI
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cD:
	fj = Fn3625(m, bM)
	a = m.M
	if fj == 0 {
		goto aI
	}
	W = fj
	goto aE
cz:
	bN = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(n)+12))
	fk = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < fk {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = fk + 1
cE:
	fl = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < fl {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = fl + 1
cF:
	fm = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fm {
		goto aJ
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fn
	if fn != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aJ:
	X = bO
	fo = b
	aB = bN
	fp = 4
	goto cA
cB:
	fw = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fw {
		goto aK
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fx
	if fx != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aK:
	jH = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[406])))
	q = Fn3607(m, jI)
	a = m.M
	if q == 0 {
		c = 998
		goto a
	}
	jJ = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[416])))
	aC = Fn3607(m, jK)
	a = m.M
	if aC == 0 {
		y = q
		z = 0
		A = 998
		goto c
	}
	jL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	jM = m.G21
	if jL == jM {
		goto cG
	}
	aD = q
	bR = 0
	fC = b | 4
	fD = -2147483645
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = bR
	jN = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[420])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = jO
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aC
	a3 = Fn3608(m, aD, fC, fD)
	a = m.M
	Fn3595(m, bR)
	a = m.M
	fE = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fE {
		goto aL
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fF
	if fF != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aL:
	fG = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fG {
		goto aM
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fH
	if fH != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aM:
	if a3 != 0 {
		goto cI
	}
	c = 998
	goto a
cG:
	bP = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	fy = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < fy {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = fy + 1
cJ:
	fz = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < fz {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = fz + 1
cK:
	fA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fA {
		goto aN
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fB
	if fB != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aN:
	aD = bP
	bR = bQ
	fC = b
	fD = 4
	goto cH
cI:
	fI = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fI {
		goto aO
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fJ
	if fJ != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aO:
	jP = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[406])))
	r = Fn3607(m, jQ)
	a = m.M
	if r == 0 {
		c = 999
		goto a
	}
	jR = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[416])))
	aE = Fn3607(m, jS)
	a = m.M
	if aE == 0 {
		o = r
		p = 999
		goto b
	}
	jT = *(*int32)(unsafe.Add(a, uint32(r)+4))
	jU = m.G21
	if jT == jU {
		goto cL
	}
	aF = r
	bU = 0
	fO = b | 4
	fP = -2147483645
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = bU
	jV = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[421])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = jW
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aE
	a4 = Fn3608(m, aF, fO, fP)
	a = m.M
	Fn3595(m, bU)
	a = m.M
	fQ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fQ {
		goto aP
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fR
	if fR != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aP:
	fS = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fS {
		goto aQ
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fT
	if fT != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aQ:
	if a4 != 0 {
		goto cN
	}
	c = 999
	goto a
cL:
	bS = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(r)+12))
	fK = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < fK {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = fK + 1
cO:
	fL = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < fL {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = fL + 1
cP:
	fM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fM {
		goto aR
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fN
	if fN != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aR:
	aF = bS
	bU = bT
	fO = b
	fP = 4
	goto cM
cN:
	fU = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fU {
		goto aS
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fV
	if fV != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aS:
	jX = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[406])))
	s = Fn3607(m, jY)
	a = m.M
	if s == 0 {
		c = 1000
		goto a
	}
	jZ = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[416])))
	aG = Fn3607(m, j0)
	a = m.M
	if aG == 0 {
		Y = 0
		Z = 1000
		aa = s
		goto d
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	j2 = m.G21
	if j1 == j2 {
		goto cQ
	}
	f0 = b | 4
	bX = 0
	aH = s
	f1 = -2147483645
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = bX
	j3 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[422])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aG
	a5 = Fn3608(m, aH, f0, f1)
	a = m.M
	Fn3595(m, bX)
	a = m.M
	f2 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < f2 {
		goto aT
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = f3
	if f3 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aT:
	f4 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < f4 {
		goto aU
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = f5
	if f5 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aU:
	if a5 != 0 {
		goto cS
	}
	c = 1000
	goto a
cQ:
	bV = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(s)+12))
	fW = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < fW {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = fW + 1
cT:
	fX = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < fX {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = fX + 1
cU:
	fY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fY {
		goto aV
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fZ
	if fZ != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aV:
	f0 = b
	bX = bW
	aH = bV
	f1 = 4
	goto cR
cS:
	f6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < f6 {
		goto aW
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = f7
	if f7 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aW:
	j5 = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[406])))
	t = Fn3607(m, j6)
	a = m.M
	if t == 0 {
		c = 1001
		goto a
	}
	j7 = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[416])))
	aI = Fn3607(m, j8)
	a = m.M
	if aI == 0 {
		y = t
		z = 0
		A = 1001
		goto c
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ka = m.G21
	if j9 == ka {
		goto cV
	}
	aJ = t
	b0 = 0
	gc = b | 4
	gd = -2147483645
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = b0
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[423])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = kc
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aI
	a6 = Fn3608(m, aJ, gc, gd)
	a = m.M
	Fn3595(m, b0)
	a = m.M
	ge = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ge {
		goto aX
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gf
	if gf != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aX:
	gg = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gg {
		goto aY
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gh
	if gh != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aY:
	if a6 != 0 {
		goto cX
	}
	c = 1001
	goto a
cV:
	bY = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	f8 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < f8 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = f8 + 1
cY:
	f9 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < f9 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = f9 + 1
cZ:
	ga = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ga {
		goto aZ
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gb
	if gb != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aZ:
	aJ = bY
	b0 = bZ
	gc = b
	gd = 4
	goto cW
cX:
	gi = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gi {
		goto a0
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gj
	if gj != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
a0:
	kd = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[406])))
	u = Fn3607(m, ke)
	a = m.M
	if u == 0 {
		c = 1002
		goto a
	}
	kf = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[416])))
	aK = Fn3607(m, kg)
	a = m.M
	if aK == 0 {
		o = u
		p = 1002
		goto b
	}
	kh = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ki = m.G21
	if kh == ki {
		goto c0
	}
	aL = u
	b3 = 0
	gp = b | 4
	gq = -2147483645
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = b3
	kj = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[424])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = kk
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aK
	a7 = Fn3608(m, aL, gp, gq)
	a = m.M
	Fn3595(m, b3)
	a = m.M
	gr = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gr {
		goto a1
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gs
	if gs != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
a1:
	gt = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gt {
		goto a2
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gu
	if gu != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
a2:
	if a7 != 0 {
		goto c2
	}
	c = 1002
	goto a
c0:
	b1 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	gk = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < gk {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = gk + 1
c3:
	gl = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < gl {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = gl + 1
c4:
	gm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gm {
		goto a3
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gn
	if gn != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
a3:
	aL = b1
	b3 = b2
	gp = b
	gq = 4
	goto c1
c2:
	gv = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gv {
		goto a4
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gw
	if gw != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
a4:
	kl = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[406])))
	v = Fn3607(m, km)
	a = m.M
	if v == 0 {
		c = 1003
		goto a
	}
	kn = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[416])))
	aM = Fn3607(m, ko)
	a = m.M
	if aM == 0 {
		Y = 0
		Z = 1003
		aa = v
		goto d
	}
	kp = *(*int32)(unsafe.Add(a, uint32(v)+4))
	kq = m.G21
	if kp == kq {
		goto c5
	}
	gB = b | 4
	b6 = 0
	aN = v
	gC = -2147483645
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = b6
	kr = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[425])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ks
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aM
	a8 = Fn3608(m, aN, gB, gC)
	a = m.M
	Fn3595(m, b6)
	a = m.M
	gD = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gD {
		goto a5
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gE
	if gE != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
a5:
	gF = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gF {
		goto a6
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gG
	if gG != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
a6:
	if a8 != 0 {
		goto c7
	}
	c = 1003
	goto a
c5:
	b4 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	gx = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < gx {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = gx + 1
c8:
	gy = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < gy {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = gy + 1
c9:
	gz = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gz {
		goto a7
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gA
	if gA != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a7:
	gB = b
	b6 = b5
	aN = b4
	gC = 4
	goto c6
c7:
	gH = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gH {
		goto a8
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gI
	if gI != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
a8:
	kt = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[406])))
	w = Fn3607(m, ku)
	a = m.M
	if w == 0 {
		c = 1004
		goto a
	}
	kv = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[426])))
	aO = Fn3607(m, kw)
	a = m.M
	if aO == 0 {
		y = w
		z = 0
		A = 1004
		goto c
	}
	kx = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ky = m.G21
	if kx == ky {
		goto da
	}
	aP = w
	b9 = 0
	gN = b | 4
	gO = -2147483645
db:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = b9
	kz = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = kA
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aO
	a9 = Fn3608(m, aP, gN, gO)
	a = m.M
	Fn3595(m, b9)
	a = m.M
	gP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gP {
		goto a9
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gQ
	if gQ != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
a9:
	gR = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gR {
		goto ba
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gS
	if gS != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ba:
	if a9 != 0 {
		goto dc
	}
	c = 1004
	goto a
da:
	b7 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	gJ = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < gJ {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = gJ + 1
dd:
	gK = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < gK {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = gK + 1
de:
	gL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gL {
		goto bb
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gM
	if gM != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bb:
	aP = b7
	b9 = b8
	gN = b
	gO = 4
	goto db
dc:
	gT = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gT {
		goto bc
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gU
	if gU != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bc:
	kB = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[406])))
	x = Fn3607(m, kC)
	a = m.M
	if x == 0 {
		c = 1005
		goto a
	}
	kD = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[427])))
	aQ = Fn3607(m, kE)
	a = m.M
	if aQ == 0 {
		o = x
		p = 1005
		goto b
	}
	kF = *(*int32)(unsafe.Add(a, uint32(x)+4))
	kG = m.G21
	if kF == kG {
		goto df
	}
	aR = x
	cc = 0
	gZ = b | 4
	g0 = -2147483645
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = cc
	kH = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = kI
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aQ
	ba = Fn3608(m, aR, gZ, g0)
	a = m.M
	Fn3595(m, cc)
	a = m.M
	g1 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < g1 {
		goto bd
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = g2
	if g2 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bd:
	g3 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < g3 {
		goto be
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = g4
	if g4 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
be:
	if ba != 0 {
		goto dh
	}
	c = 1005
	goto a
df:
	ca = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(x)+12))
	gV = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < gV {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = gV + 1
di:
	gW = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < gW {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = gW + 1
dj:
	gX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gX {
		goto bf
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gY
	if gY != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bf:
	aR = ca
	cc = cb
	gZ = b
	g0 = 4
	goto dg
dh:
	g5 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < g5 {
		goto bg
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = g6
	if g6 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bg:
	kJ = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[406])))
	f = Fn3607(m, kK)
	a = m.M
	if f == 0 {
		c = 1006
		goto a
	}
	cd = 0
	ce = 1006
	kL = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[429])))
	C = Fn3607(m, kM)
	a = m.M
	if C == cd {
		Y = cd
		Z = ce
		aa = f
		goto d
	}
	cf = m.Env.PyFloat_FromDouble(m, float64(0.3333333333333333))
	a = m.M
	if cf == 0 {
		bc = C
		bd = cd
		be = ce
		aT = f
		goto i
	}
	B = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if B == 0 {
		bc = C
		bd = cf
		be = ce
		aT = f
		goto i
	}
	kN = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[430])))
	g7 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < g7 {
		g8 = cg
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = g7 + 1
	kO = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[430])))
	g8 = kP
dk:
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = g8
	kQ = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[431])))
	g9 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < g9 {
		ha = ch
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = g9 + 1
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[431])))
	ha = kS
dl:
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = cf
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = ha
	kT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kU = m.G21
	if kT == kU {
		goto dm
	}
	ck = 0
	aS = f
	hf = b | 4
	hg = -2147483645
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	bb = Fn3608(m, aS, hf, hg)
	a = m.M
	Fn3595(m, ck)
	a = m.M
	hh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hh {
		goto bh
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hi
	if hi != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bh:
	hj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hj {
		goto bi
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hk
	if hk != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bi:
	hl = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hl {
		goto bj
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = hm
	if hm != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bj:
	if bb != 0 {
		goto do
	}
	c = 1006
	goto a
dm:
	ci = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	hb = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < hb {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = hb + 1
dp:
	hc = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < hc {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = hc + 1
dq:
	hd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hd {
		goto bk
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = he
	if he != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bk:
	ck = cj
	aS = ci
	hf = b
	hg = 4
	goto dn
do:
	hn = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < hn {
		goto bl
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = ho
	if ho != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bl:
	hp = m.G5
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < hq {
		cl = hp
		goto t
	}
	hr = m.G5
	*(*int32)(unsafe.Add(a, uint32(hr))) = hq + 1
	cl = hr
	goto t
}
func Fn6698(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, hU, b, c, hV, hW, bR, cU, hX, hY, hZ, h0, cV, bS, h1, cW int32
	var h2, h3, z, aH, h4, h5, h6, h7, cX, cY, cZ, bT, c0, h8, h9, bU int32
	var ia, c1, ib, c2, ic, id, bV, bW, bX, bY, c3, ie, ig, ih, ii, ij int32
	var ik, c4, a0, bZ, b0, b1, c5, il, im, in, c6, c7, c8, c9, da, a1 int32
	var db, dc, io, ip, iq, ir, dd, b2, is, de, it, iu, A, iv, iw, ix int32
	var iy, df, dg, dh, di, dj, a2, iz, dk, iA, dl, iB, iC, B, iD, iE int32
	var iF, iG, dm, dn, iH, iI, iJ, iK, b3, iL, do, dp, iM, a3, iN, b4 int32
	var a4, dq, iO, aI, dr, iP, ds, dt, iQ, iR, iS, iT, du, dv, ai, b5 int32
	var b6, dw, iU, iV, iW, iX, dx, b7, iY, dy, iZ, i0, Y, dz, i1, i2 int32
	var i3, dA, dB, b8, i4, i5, i6, i7, i8, dC, dD, i9, ja, C, jb, jc int32
	var jd, je, dE, dF, dG, dH, dI, dJ, jf, dK, b9, jg, dL, jh, ji, jj int32
	var jk, dM, dN, aj, dO, ca, dP, jl, jm, jn, dQ, dR, jo, jp, jq, dS int32
	var jr, js, jt, ju, dT, jv, jw, G, a5, a6, dU, a7, dV, jx, jy, aJ int32
	var jz, jA, a8, a9, dW, dX, dY, dZ, aK, d0, cb, d1, ak, d2, d3, d4 int32
	var d5, d6, jB, jC, al, jD, jE, H, jF, jG, ba, cc, d7, d8, d9, ea int32
	var aL, cd, eb, ec, am, ed, ee, ef, eg, eh, ei, jH, jI, jJ, jK, E int32
	var aM, an, ej, ek, jL, ce, Z, jM, el, cf, em, cg, en, jN, aN, aO int32
	var aP, eo, ep, jO, jP, ao, eq, er, es, et, eu, ev, jQ, jR, jS, jT int32
	var bb, ew, ex, ch, ap, aq, ar, as, ey, ez, eA, eB, eC, eD, eE, aa int32
	var ab, P, ac, eF, jU, jV, jW, at, jX, eG, jY, jZ, j0, eH, j1, j2 int32
	var j3, j4, ad, eI, eJ, eK, eL, eM, eN, eO, j5, eP, j6, j7, j8, j9 int32
	var ka, eQ, kb, F, Q, aQ, au, R, kc, kd, ke, kf, kg, ci, eR, eS int32
	var kh, ki, kj, kk, cj, I, av, J, eT, bc, eU, eV, eW, eX, bd, eY int32
	var eZ, be, e0, e1, e2, bf, e3, e4, e5, bg, e6, e7, e8, bh, e9, fa int32
	var fb, fc, fd, fe, ff, fg, fh, w, kl, fi, km, fj, kn, ko, kp, fk int32
	var kq, kr, ks, kt, ae, fl, fm, fn, fo, fp, fq, ck, ku, kv, kw, kx int32
	var bi, fr, fs, cl, cm, ft, ky, fu, cn, kz, fv, kA, aw, co, fw, fx int32
	var kB, S, fy, kC, fz, cp, kD, fA, kE, kF, fB, fC, fD, ax, cq, fE int32
	var kG, kH, kI, fF, fG, kJ, kK, kL, kM, kN, kO, kP, fH, cr, kQ, fI int32
	var kR, kS, D, kT, kU, kV, kW, fJ, fK, fL, fM, kX, kY, K, fN, kZ int32
	var k0, k1, fO, fP, bj, fQ, fR, fS, bk, k2, bl, bm, fT, fU, fV, fW int32
	var fX, fY, j, fZ, bn, bo, bp, bq, br, bs, f0, f1, x, t, d, aR int32
	var ay, bt, f2, f3, bu, f4, f5, T, cs, f6, az, f7, aA, f8, L, k int32
	var f9, k3, ct, k4, aS, ga, gb, k5, k6, k7, gc, l, k8, k9, la, lb int32
	var gd, lc, ge, cu, gf, cv, cw, gg, gh, cx, gi, ld, aT, gj, cy, cz int32
	var gk, le, gl, cA, aB, lf, lg, lh, bv, cB, gm, cC, gn, li, gp, cD int32
	var gq, lj, gr, aU, cE, lk, bw, gs, gt, ll, lm, bx, gu, gv, gw, gx int32
	var gy, gz, aV, cF, gA, cG, ln, gB, lo, lp, lq, lr, gC, cH, gD, by int32
	var gE, ls, lt, lu, bz, gF, gG, cI, gH, gI, cJ, gJ, gK, cK, gL, gM int32
	var gN, bA, lv, bB, bC, gO, gP, gQ, gR, gS, gT, U, V, gU, bD, lw int32
	var bE, bF, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, af, lx, g5, ly int32
	var g6, lz, lA, lB, lC, g7, g8, bG, g9, ha, lD, lE, lF, hb, bH, lG int32
	var lH, aC, hc, hd, he, hf, lI, aD, hg, lJ, lK, hh, lL, lM, lN, y int32
	var lO, aW, lP, lQ, cL, lR, lS, lT, lU, hi, N, lV, lW, lX, lY, lZ int32
	var cM, hj, hk, hl, aX, hm, hn, ho, cN, hp, l3, l4, hq, l5, l6, l7 int32
	var v, cO, bI, cP, l8, hr, hs, l9, ma, mb, mc, md, me, mf, mg, mh int32
	var mi, mj, bJ, mk, bK, cQ, ht, W, ml, mm, aE, hu, hv, bL, mn, mo int32
	var aF, hw, hx, hy, bM, hz, hA, mp, hB, cR, mq, hC, mr, ms, mt, mu int32
	var hD, hE, cS, hF, mv, hG, f, g, e, h, i, bN, hH, hI, o, p int32
	var n, q, r, bO, hJ, hK, aG, aY, ag, aZ, X, bP, hL, hM, hN, hO int32
	var mw, hP, s, u, ah, mx, hQ, hR int32
	var hS, cT, bQ, hT int64
	_, _ = kL, lm
	O = 0
	hU = m.G0
	b = hU - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O
	hV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch hV {
	case 0:
		goto a7
	case 1:
		goto a8
	case 2:
		goto a9
	case 3:
		goto ba
	case 4:
		goto bb
	case 5:
		goto bc
	default:
		hQ = b
		hR = O
	}
bd:
	m.G0 = hQ + 48
	return hR
f:
	mx = *(*int32)(unsafe.Add(a, uint32(ah)+44))
	hQ = ah
	hR = mx
	goto bd
c:
	*(*int32)(unsafe.Add(a, uint32(s)+56)) = -1
	Fn6535(m, s)
	a = m.M
	ah = u
	goto f
h:
	bP = *(*int32)(unsafe.Add(a, uint32(ag)+32))
	if bP == 0 {
		goto r
	}
	hL = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hL {
		goto r
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = hM
	if hM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
r:
	if X == 0 {
		goto s
	}
	hN = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hN {
		goto s
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hO
	if hO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
s:
	mw = *(*int32)(unsafe.Add(a, uint32(aY)+88))
	if mw == 0 {
		s = aG
		u = ag
		goto c
	}
	Fn6705(m, 0)
	a = m.M
	hP = m.G1
	Fn6522(m, hP+49184, aZ, hP+2465)
	a = m.M
	s = aG
	u = ag
	goto c
d:
	bO = *(*int32)(unsafe.Add(a, uint32(n)+36))
	if bO == 0 {
		aG = o
		aY = p
		ag = n
		aZ = q
		X = r
		goto h
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hJ {
		aG = o
		aY = p
		ag = n
		aZ = q
		X = r
		goto h
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hK
	if hK != 0 {
		aG = o
		aY = p
		ag = n
		aZ = q
		X = r
		goto h
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	aG = o
	aY = p
	ag = n
	aZ = q
	X = r
	goto h
a:
	bN = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if bN == 0 {
		goto t
	}
	hH = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hH {
		goto t
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = hI
	if hI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
t:
	o = f
	p = g
	n = e
	q = i
	r = h
	goto d
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aD
	hg = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	lJ = m.G11
	lK = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[432])))
	if hg == lJ {
		goto be
	}
	lL = m.G33
	if hg != lL {
		goto bf
	}
be:
	lM = Fn6704(m, aD, hh)
	a = m.M
	y = lM
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	if y != 0 {
		goto bh
	}
	o = l0
	p = l1
	n = b
	q = 54
	r = 0
	goto d
ab:
	g2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < g2 {
		goto ac
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = g3
	if g3 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ac:
	g4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g4
	af = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if g1 == g4 {
		goto bi
	}
	lx = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[433])))
	ly = *(*int32)(unsafe.Add(a, uint32(af)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(ly)+76))
	if g6 == 0 {
		goto bj
	}
	lz = m.G9
	lA = m.T0[g6].(func(*base.Module, int32, int32, int32) int32)(m, af, g5, lz)
	a = m.M
	g7 = lA
bk:
	g8 = 0
	if g8 <= g7 {
		goto bl
	}
	f = l0
	g = l1
	e = b
	h = g8
	i = 49
	goto a
i:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if bt == 0 {
		goto v
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < f2 {
		goto v
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = f3
	if f3 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
v:
	bu = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if bu == 0 {
		goto w
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < f4 {
		goto w
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = f5
	if f5 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
w:
	T = *(*int32)(unsafe.Add(a, uint32(t)+88))
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(t)+88)) = cs
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = cs
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = cs
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = T
	if T != 0 {
		goto bm
	}
	f6 = 0
	L = f6
	k = f6
x:
	f9 = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[434])))
	ct = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[435])))
	k4 = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, k3, ct, k4)
	a = m.M
	if aS == 0 {
		goto bn
	}
	ga = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ga {
		l = aS
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = ga + 1
	l = aS
ad:
	if k == l {
		bw = 1
		goto y
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+84))
	if -1 < k9 {
		goto z
	}
	la = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if la&64 == 0 {
		goto z
	}
	lb = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(lb)+84))
	if -1 < gd {
		goto ae
	}
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(l)+87)))
	if lc&64 == 0 {
		goto ae
	}
	ge = 1
	if k == l {
		aT = ge
		goto j
	}
	cu = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if cu == 0 {
		goto bo
	}
	gf = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	if 1 <= gf {
		goto bp
	}
	gj = 0
bq:
	bw = gj
y:
	gs = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gs {
		goto af
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gt
	if gt != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
af:
	if T == 0 {
		goto ag
	}
	ll = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if ll == L {
		goto ag
	}
	lm = m.Env.PyException_SetTraceback(m, T, L)
	a = m.M
ag:
	bx = *(*int32)(unsafe.Add(a, uint32(t)+88))
	*(*int32)(unsafe.Add(a, uint32(t)+88)) = T
	if bx == 0 {
		goto A
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gu {
		goto A
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gv
	if gv != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
A:
	if k == 0 {
		goto B
	}
	gw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gw {
		goto B
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gx
	if gx != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	if L == 0 {
		goto C
	}
	gy = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gy {
		goto C
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gz
	if gz != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
C:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aV
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aV
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aV
	if bw == aV {
		U = aV
		V = ay
		goto n
	}
	cF = m.G1
	Fn6522(m, cF+49143, ay, cF+2465)
	a = m.M
	Fn6703(m, t, d+32, d+40, d+36)
	a = m.M
	gA = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[433])))
	cG = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	ln = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(ln)+76))
	if gB == 0 {
		goto br
	}
	lo = m.G9
	lp = m.T0[gB].(func(*base.Module, int32, int32, int32) int32)(m, cG, gA, lo)
	a = m.M
	gC = lp
bs:
	cH = 0
	if cH <= gC {
		goto bt
	}
	U = cH
	V = 92
n:
	gU = *(*int32)(unsafe.Add(a, uint32(t)+92))
	bD = *(*int32)(unsafe.Add(a, uint32(gU)))
	lw = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(gU))) = lw
	bE = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if bD == 0 {
		goto D
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gV {
		goto D
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gW
	if gW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
D:
	if bF == 0 {
		goto E
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gX {
		goto E
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gY
	if gY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
E:
	if bE == 0 {
		f = x
		g = t
		e = d
		h = U
		i = V
		goto a
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gZ {
		f = x
		g = t
		e = d
		h = U
		i = V
		goto a
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = g0
	if g0 != 0 {
		f = x
		g = t
		e = d
		h = U
		i = V
		goto a
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	f = x
	g = t
	e = d
	h = U
	i = V
	goto a
ah:
	f0 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < f0 {
		x = bn
		t = bo
		d = bp
		aR = bq
		ay = bs
		goto i
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = f1
	if f1 != 0 {
		x = bn
		t = bo
		d = bp
		aR = bq
		ay = bs
		goto i
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	x = bn
	t = bo
	d = bp
	aR = bq
	ay = bs
	goto i
b:
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if fZ == 0 {
		x = l0
		t = l1
		d = b
		aR = c
		ay = j
		goto i
	}
	bn = l0
	bo = l1
	bp = b
	bq = c
	br = fZ
	bs = j
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S
	fy = 85
	if S == 0 {
		j = fy
		goto b
	}
	kC = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[436])))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	kD = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(kD)+76))
	if fA == 0 {
		goto bu
	}
	kE = m.T0[fA].(func(*base.Module, int32, int32, int32) int32)(m, cp, fz, S)
	a = m.M
	fB = kE
bv:
	if fB < 0 {
		j = fy
		goto b
	}
	fC = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fC {
		goto aj
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fD
	if fD != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aj:
	ax = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax
	cq = 87
	if ax == 0 {
		j = cq
		goto b
	}
	fE = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[432])))
	kH = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[437])))
	kI = m.Env.PyDict_SetItem(m, ax, kG, kH)
	a = m.M
	if kI < 0 {
		j = cq
		goto b
	}
	fF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fF != 0 {
		goto bw
	}
	fG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = fG + 44691
	kJ = m.G38
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	kL = m.Env.PyErr_Format(m, kK, fG+7505, b)
	a = m.M
	j = 88
	goto b
bx:
	kB = m.Env.PyObject_GetAttr(m, cn, fu)
	a = m.M
	S = kB
	goto ai
o:
	co = 83
	fw = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fw {
		j = co
		goto b
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fx
	if fx != 0 {
		j = co
		goto b
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	j = co
	goto b
k:
	ky = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[438])))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+16))
	kz = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(kz)+72))
	if fv == 0 {
		goto bx
	}
	kA = m.T0[fv].(func(*base.Module, int32, int32) int32)(m, cn, fu)
	a = m.M
	S = kA
	goto ai
ak:
	if 1073741823 < cm {
		goto k
	}
	ft = cm + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = ft
	if ft != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
	goto k
e:
	if w == 0 {
		goto k
	}
	kl = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[439])))
	km = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(km)+64))
	if fj != 0 {
		goto by
	}
	kn = m.Env.PyObject_Call(m, w, fi, int32(0))
	a = m.M
	ae = kn
al:
	fl = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fl {
		goto am
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fm
	if fm != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
am:
	fn = 83
	if ae == 0 {
		j = fn
		goto b
	}
	fo = Fn6702(m, l0, ae, b+44)
	a = m.M
	fp = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fp {
		goto an
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fq
	if fq != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
an:
	if fo == 1 {
		goto bz
	}
	if fo != 0 {
		j = fn
		goto b
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	ku = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = ck
	cm = ku
	goto ak
ao:
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
	w = fg
	goto e
bA:
	be = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if be == 0 {
		goto F
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < e0 {
		goto F
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = e1
	if e1 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
F:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e2
	bf = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bf == e2 {
		goto G
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < e3 {
		goto G
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = e4
	if e4 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
G:
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e5
	bg = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bg == e5 {
		goto H
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < e6 {
		goto H
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = e7
	if e7 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
H:
	e8 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bh = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = aQ
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e9
	if bh == e9 {
		goto I
	}
	fa = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fa {
		goto I
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fb
	if fb != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
I:
	if Q == 0 {
		goto J
	}
	fc = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fc {
		goto J
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fd
	if fd != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
J:
	if R == 0 {
		w = au
		goto e
	}
	fe = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fe {
		w = au
		goto e
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ff
	if ff != 0 {
		w = au
		goto e
	}
	fg = au
	fh = R
	goto ao
g:
	eT = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bc = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = av
	if bc == 0 {
		goto K
	}
	eU = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eU {
		goto K
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = eV
	if eV != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
K:
	if I == 0 {
		goto L
	}
	eW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eW {
		goto L
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eX
	if eX != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
L:
	bd = 83
	if J == 0 {
		j = bd
		goto b
	}
	eY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eY {
		j = bd
		goto b
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eZ
	if eZ != 0 {
		j = bd
		goto b
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	j = bd
	goto b
M:
	kc = m.G9
	if F == kc {
		goto ap
	}
	kd = m.G10
	if F == kd {
		goto ap
	}
	ke = m.G5
	if F != ke {
		goto bB
	}
ap:
	kf = m.G9
	ci = base.B2i32(F == kf)
bC:
	eR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eR {
		goto aq
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eS
	if eS != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aq:
	if ci < 0 {
		I = Q
		av = aQ
		J = R
		goto g
	}
	if ci != 0 {
		goto bA
	}
	kh = m.Env.PyThreadState_Get(m)
	a = m.M
	ki = *(*int32)(unsafe.Add(a, uint32(b)+32))
	kj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	kk = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn6553(m, kh, ki, kj, kk)
	a = m.M
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cj
	I = Q
	av = aQ
	J = R
	goto g
N:
	eF = m.G1
	Fn6522(m, eF+49143, 84, eF+2465)
	a = m.M
	Fn6703(m, l1, b+32, b+40, b+36)
	a = m.M
	jU = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jU
	jV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = jV
	jW = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = jW
	at = m.Env.PyTuple_FromArray(m, b+8, int32(3))
	a = m.M
	if at == 0 {
		I = aa
		av = ab
		J = ac
		goto g
	}
	jX = *(*int32)(unsafe.Add(a, uint32(P)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(jX)+64))
	if eG != 0 {
		goto bD
	}
	jY = m.Env.PyObject_Call(m, P, at, int32(0))
	a = m.M
	ad = jY
ar:
	eI = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eI {
		goto as
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eJ
	if eJ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
as:
	eK = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eK {
		goto at
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eL
	if eL != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
at:
	if ad == 0 {
		I = aa
		av = ab
		J = ac
		goto g
	}
	eM = Fn6702(m, l0, ad, b+44)
	a = m.M
	eN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eN {
		goto au
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eO
	if eO != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
au:
	if eM == 1 {
		goto bE
	}
	if eM != 0 {
		I = aa
		av = ab
		J = ac
		goto g
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eP
	F = j5
	Q = aa
	aQ = ab
	au = eP
	R = ac
	goto M
O:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ch
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ey
	if ap == ey {
		goto P
	}
	ez = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ez {
		goto P
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eA
	if eA != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
P:
	if aq == 0 {
		goto Q
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eB {
		goto Q
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eC
	if eC != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
Q:
	if as == 0 {
		w = ar
		goto e
	}
	eD = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eD {
		w = ar
		goto e
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eE
	if eE == 0 {
		fg = ar
		fh = as
		goto ao
	}
	w = ar
	goto e
R:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	ej = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ej {
		goto av
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ek
	if ek != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
av:
	jL = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ce = jL
bF:
	Z = *(*int32)(unsafe.Add(a, uint32(ce)))
	if Z == 0 {
		goto bG
	}
	jM = m.G5
	if Z != jM {
		goto bH
	}
bG:
	el = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	if el != 0 {
		ce = el
		goto bF
	}
	cf = 0
	aN = cf
	aO = cf
	aP = cf
bI:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	eo = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eo {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = eo + 1
bJ:
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ep
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	ao = m.Env.PyObject_VectorcallMethod(m, jP, b+8, int32(-2147483647), ep)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao
	eq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eq {
		goto aw
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = er
	if er != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aw:
	es = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = es
	if ao == es {
		aa = aN
		ab = aO
		P = an
		ac = aP
		goto N
	}
	et = Fn6702(m, l0, ao, b+44)
	a = m.M
	eu = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eu {
		goto ax
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ev
	if ev != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ax:
	if et == 1 {
		goto bK
	}
	if et != 0 {
		aa = aN
		ab = aO
		P = an
		ac = aP
		goto N
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	ch = jQ
	ap = aN
	aq = aO
	ar = an
	as = aP
	goto O
ay:
	c9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c9 {
		goto az
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = da
	if da != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
az:
	if c8 == 0 {
		goto bL
	}
	a1 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a1
	if a1 != 0 {
		goto bM
	}
	o = l0
	p = l1
	n = b
	q = 40
	r = aH
	goto d
bc:
	hT = 0
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = hT
	il = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	im = *(*int32)(unsafe.Add(a, uint32(c)+32))
	in = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = hT
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = il
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = in
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = im
	if l2 != 0 {
		goto bN
	}
	j = 83
	goto b
bb:
	ie = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ig = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bQ = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bQ
	ih = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ii = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bQ
	ij = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ik = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ig
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ie
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ii
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ih
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ik
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ij
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a0
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a0
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = a0
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = bQ
	if l2 == a0 {
		I = bZ
		av = b0
		J = b1
		goto g
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < c5 {
		F = l2
		Q = bZ
		aQ = b0
		au = c4
		R = b1
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = c5 + 1
	F = l2
	Q = bZ
	aQ = b0
	au = c4
	R = b1
	goto M
ba:
	ib = *(*int32)(unsafe.Add(a, uint32(c)+24))
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c2
	ic = *(*int32)(unsafe.Add(a, uint32(c)+32))
	id = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cT = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = cT
	bV = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = cT
	bX = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ib
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = id
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ic
	if l2 == c2 {
		aa = bV
		ab = bY
		P = bW
		ac = bX
		goto N
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < c3 {
		ch = l2
		ap = bV
		aq = bY
		ar = bW
		as = bX
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = c3 + 1
	ch = l2
	ap = bV
	aq = bY
	ar = bW
	as = bX
	goto O
a9:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c0
	h8 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	h9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	hS = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = hS
	bU = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ia = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = hS
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h9
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h8
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ia
	if l2 == c0 {
		aw = bU
		goto o
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < c1 {
		E = l2
		aM = bT
		an = bU
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = c1 + 1
	E = l2
	aM = bT
	an = bU
	goto R
a8:
	if l2 != 0 {
		goto bO
	}
	f = l0
	g = l1
	e = b
	h = 0
	i = 53
	goto a
a7:
	hW = m.G5
	if l2 == hW {
		goto bP
	}
	bR = 0
	cU = 34
	if l2 == bR {
		f = l0
		g = l1
		e = b
		h = bR
		i = cU
		goto a
	}
	hX = m.G1
	hY = m.G12
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	m.Env.PyErr_SetString(m, hZ, hX+57674)
	a = m.M
	f = l0
	g = l1
	e = b
	h = bR
	i = cU
	goto a
bP:
	h0 = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[433])))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	h1 = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(h1)+72))
	if cW == 0 {
		goto bQ
	}
	h2 = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, bS, cV)
	a = m.M
	z = h2
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	aH = 0
	if z != 0 {
		goto bS
	}
	o = l0
	p = l1
	n = b
	q = 36
	r = aH
	goto d
bQ:
	h3 = m.Env.PyObject_GetAttr(m, bS, cV)
	a = m.M
	z = h3
	goto bR
bS:
	h4 = m.G9
	if z == h4 {
		goto aA
	}
	h5 = m.G10
	if z == h5 {
		goto aA
	}
	h6 = m.G5
	if z != h6 {
		goto bT
	}
aA:
	h7 = m.G9
	c8 = base.B2i32(z == h7)
	goto ay
bT:
	cX = 0
	cY = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if cX <= cY {
		c8 = cY
		goto ay
	}
	f = l0
	g = l1
	e = b
	h = cX
	i = 36
	goto a
bO:
	cZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cZ {
		aD = l2
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cZ + 1
	aD = l2
	goto u
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	c6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < c6 {
		goto k
	}
	c7 = c6 + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = c7
	cl = l2
	cm = c7
	goto ak
bL:
	ir = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[436])))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	is = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	de = *(*int32)(unsafe.Add(a, uint32(is)+72))
	if de == 0 {
		goto bU
	}
	it = m.T0[de].(func(*base.Module, int32, int32) int32)(m, b2, dd)
	a = m.M
	A = it
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	if A != 0 {
		goto bW
	}
	o = l0
	p = l1
	n = b
	q = 42
	r = aH
	goto d
bM:
	db = 0
	dc = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[432])))
	ip = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[441])))
	iq = m.Env.PyDict_SetItem(m, a1, io, ip)
	a = m.M
	if !(db <= iq) {
		f = l0
		g = l1
		e = b
		h = db
		i = 40
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a1
	s = l0
	u = b
	goto c
bU:
	iu = m.Env.PyObject_GetAttr(m, b2, dd)
	a = m.M
	A = iu
	goto bV
bW:
	iv = m.G9
	if A == iv {
		goto aB
	}
	iw = m.G10
	if A == iw {
		goto aB
	}
	ix = m.G5
	if A != ix {
		goto bX
	}
aB:
	iy = m.G9
	dh = base.B2i32(A == iy)
bY:
	di = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < di {
		goto aC
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dj
	if dj != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aC:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if dh == 0 {
		goto bZ
	}
	iz = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[442])))
	iA = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(iA)+72))
	if dl == 0 {
		goto b0
	}
	iB = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, a2, dk)
	a = m.M
	B = iB
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	if B != 0 {
		goto b2
	}
	o = l0
	p = l1
	n = b
	q = 45
	r = aH
	goto d
bX:
	df = 0
	dg = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if df <= dg {
		dh = dg
		goto bY
	}
	f = l0
	g = l1
	e = b
	h = df
	i = 42
	goto a
bZ:
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[443])))
	iJ = m.Env.PyObject_GetOptionalAttr(m, a2, iI, b+8)
	a = m.M
	if iJ != 0 {
		goto b3
	}
	iK = m.G5
	b3 = *(*int32)(unsafe.Add(a, uint32(iK)))
	if 1073741823 < b3 {
		dp = b3
		goto b4
	}
	iL = m.G5
	do = b3 + 1
	*(*int32)(unsafe.Add(a, uint32(iL))) = do
	dp = do
b4:
	iM = m.G5
	b4 = dp
	a4 = iM
b5:
	if 1073741823 < b4 {
		goto aD
	}
	dq = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = dq
	if dq != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	iO = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dr = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if a4 == iO {
		goto b6
	}
	iP = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[436])))
	dt = *(*int32)(unsafe.Add(a, uint32(dr)+76))
	if dt == 0 {
		goto b7
	}
	iQ = m.G9
	iR = m.T0[dt].(func(*base.Module, int32, int32, int32) int32)(m, aI, ds, iQ)
	a = m.M
	du = iR
b8:
	dv = 0
	if dv <= du {
		goto b9
	}
	f = l0
	g = l1
	e = b
	h = dv
	i = 64
	goto a
b0:
	iC = m.Env.PyObject_GetAttr(m, a2, dk)
	a = m.M
	B = iC
	goto b1
b2:
	iD = m.G9
	if B == iD {
		goto aE
	}
	iE = m.G10
	if B == iE {
		goto aE
	}
	iF = m.G5
	if B != iF {
		goto ca
	}
aE:
	iG = m.G9
	g1 = base.B2i32(B == iG)
	goto ab
ca:
	dm = 0
	dn = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if dm <= dn {
		g1 = dn
		goto ab
	}
	f = l0
	g = l1
	e = b
	h = dm
	i = 45
	goto a
b3:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a3
	if a3 == 0 {
		o = l0
		p = l1
		n = b
		q = 62
		r = aH
		goto d
	}
	iN = *(*int32)(unsafe.Add(a, uint32(a3)))
	b4 = iN
	a4 = a3
	goto b5
b6:
	i8 = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[438])))
	dD = *(*int32)(unsafe.Add(a, uint32(dr)+72))
	if dD == 0 {
		goto cb
	}
	i9 = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, aI, dC)
	a = m.M
	C = i9
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	if C != 0 {
		goto cd
	}
	o = l0
	p = l1
	n = b
	q = 70
	r = 0
	goto d
b7:
	iS = m.G9
	iT = m.Env.PyObject_SetAttr(m, aI, ds, iS)
	a = m.M
	du = iT
	goto b8
b9:
	ai = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ai
	if ai == 0 {
		o = l0
		p = l1
		n = b
		q = 66
		r = 0
		goto d
	}
	b5 = 0
	b6 = 66
	dw = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[432])))
	iV = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[437])))
	iW = m.Env.PyDict_SetItem(m, ai, iU, iV)
	a = m.M
	if iW < b5 {
		f = l0
		g = l1
		e = b
		h = b5
		i = b6
		goto a
	}
	iX = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[443])))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	iY = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(iY)+72))
	if dy == 0 {
		goto ce
	}
	iZ = m.T0[dy].(func(*base.Module, int32, int32) int32)(m, b7, dx)
	a = m.M
	Y = iZ
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y
	if Y != 0 {
		goto cg
	}
	f = l0
	g = l1
	e = b
	h = b5
	i = 67
	goto a
ce:
	i0 = m.Env.PyObject_GetAttr(m, b7, dx)
	a = m.M
	Y = i0
	goto cf
cg:
	dz = 0
	i1 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[444])))
	i3 = m.Env.PyDict_SetItem(m, ai, i2, Y)
	a = m.M
	if i3 < dz {
		f = l0
		g = l1
		e = b
		h = dz
		i = b6
		goto a
	}
	dA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dA {
		goto aF
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dB
	if dB != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aF:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b8
	i4 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[445])))
	i6 = m.G10
	i7 = m.Env.PyDict_SetItem(m, ai, i5, i6)
	a = m.M
	if i7 < b8 {
		f = l0
		g = l1
		e = b
		h = b8
		i = b6
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ai
	Fn6492(m, 0)
	a = m.M
	s = l0
	u = b
	goto c
cb:
	ja = m.Env.PyObject_GetAttr(m, aI, dC)
	a = m.M
	C = ja
	goto cc
cd:
	jb = m.G9
	if C == jb {
		goto aG
	}
	jc = m.G10
	if C == jc {
		goto aG
	}
	jd = m.G5
	if C != jd {
		goto ch
	}
aG:
	je = m.G9
	dG = base.B2i32(C == je)
ci:
	dH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dH {
		goto aH
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dI
	if dI != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aH:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dJ
	if dG == dJ {
		goto cj
	}
	jf = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[436])))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jg = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(jg)+76))
	if dL == 0 {
		goto ck
	}
	jh = m.G9
	ji = m.T0[dL].(func(*base.Module, int32, int32, int32) int32)(m, b9, dK, jh)
	a = m.M
	dM = ji
cl:
	dN = 0
	if dN <= dM {
		goto cm
	}
	f = l0
	g = l1
	e = b
	h = dN
	i = 74
	goto a
ch:
	dE = 0
	dF = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if dE <= dF {
		dG = dF
		goto ci
	}
	f = l0
	g = l1
	e = b
	h = dE
	i = 70
	goto a
cj:
	Fn6700(m, l1, b+28, b+24, b+20)
	a = m.M
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dT
	jv = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[446])))
	G = Fn6511(m, jw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G
	a5 = 83
	if G == dT {
		j = a5
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dU = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dU {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = dU + 1
cn:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a6
	dV = -2147483647
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[447])))
	aJ = m.Env.PyObject_VectorcallMethod(m, jy, b+8, dV, a7)
	a = m.M
	Fn6492(m, a6)
	a = m.M
	if aJ == a7 {
		j = a5
		goto b
	}
	jz = *(*int32)(unsafe.Add(a, uint32(G)+4))
	jA = m.G21
	if jz == jA {
		goto co
	}
	aK = G
	d0 = b + 12
	cb = a7
	d1 = dV
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aJ
	ak = Fn6515(m, aK, d0, d1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ak
	Fn6492(m, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	d2 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d2 {
		goto aI
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d3
	if d3 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aI:
	d4 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < d4 {
		goto aJ
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = d5
	if d5 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aJ:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d6
	if ak == d6 {
		j = a5
		goto b
	}
	jB = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[448])))
	al = Fn6701(m, ak, jC)
	a = m.M
	if al == 0 {
		j = a5
		goto b
	}
	jD = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[449])))
	H = Fn6701(m, ak, jE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	if H == 0 {
		aw = al
		goto o
	}
	jF = *(*int32)(unsafe.Add(a, uint32(H)+4))
	jG = m.G21
	if jF == jG {
		goto cq
	}
	aL = H
	cd = 0
	eb = b + 12
	ec = -2147483648
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cd
	am = Fn6515(m, aL, eb, ec)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = am
	Fn6492(m, cd)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ed {
		goto aK
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ee
	if ee != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aK:
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ef
	if am == ef {
		aw = al
		goto o
	}
	eg = Fn6702(m, l0, am, b+44)
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eh {
		goto aL
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ei
	if ei != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	if eg == 1 {
		goto cs
	}
	if eg != 0 {
		aw = al
		goto o
	}
	jH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	E = jH
	aM = ak
	an = al
	goto R
ck:
	jj = m.G9
	jk = m.Env.PyObject_SetAttr(m, b9, dK, jj)
	a = m.M
	dM = jk
	goto cl
cm:
	aj = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aj
	if aj == 0 {
		o = l0
		p = l1
		n = b
		q = 76
		r = 0
		goto d
	}
	dO = 0
	ca = 76
	dP = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[432])))
	jm = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[437])))
	jn = m.Env.PyDict_SetItem(m, aj, jl, jm)
	a = m.M
	if jn < dO {
		f = l0
		g = l1
		e = b
		h = dO
		i = ca
		goto a
	}
	dQ = 0
	dR = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[444])))
	jp = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[450])))
	jq = m.Env.PyDict_SetItem(m, aj, jo, jp)
	a = m.M
	if jq < dQ {
		f = l0
		g = l1
		e = b
		h = dQ
		i = ca
		goto a
	}
	dS = 0
	jr = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[445])))
	jt = m.G10
	ju = m.Env.PyDict_SetItem(m, aj, js, jt)
	a = m.M
	if ju < dS {
		f = l0
		g = l1
		e = b
		h = dS
		i = ca
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj
	Fn6492(m, 0)
	a = m.M
	s = l0
	u = b
	goto c
co:
	a8 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < dW {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = dW + 1
ct:
	dX = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dX {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = dX + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a9
	dY = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dY {
		goto aM
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dZ
	if dZ != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aM:
	aK = a9
	d0 = b + 8
	cb = a8
	d1 = 2
	goto cp
cq:
	ba = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(H)+12))
	d7 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < d7 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = d7 + 1
cv:
	d8 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < d8 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = d8 + 1
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ba
	d9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < d9 {
		goto aN
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ea
	if ea != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aN:
	aL = ba
	cd = cc
	eb = b + 8
	ec = 1
	goto cr
cs:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ak
	jI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = jI
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = jJ
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = al
	jK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = jK
	Fn6546(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	ah = b
	goto f
bH:
	em = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < em {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = em + 1
cx:
	cg = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	en = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < en {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = en + 1
cy:
	jN = m.Env.PyException_GetTraceback(m, Z)
	a = m.M
	aN = cg
	aO = Z
	aP = jN
	goto bI
bK:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aP
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aO
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = an
	jR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = jR
	jS = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = jS
	jT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = jT
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bb == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ew = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ew {
		goto S
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = ex
	if ex != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	ah = b
	goto f
bD:
	jZ = m.G1
	j0 = m.Env.Py_EnterRecursiveCall(m, jZ+11065)
	a = m.M
	if j0 != 0 {
		goto aO
	}
	eH = m.T0[eG].(func(*base.Module, int32, int32, int32) int32)(m, P, at, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eH != 0 {
		ad = eH
		goto ar
	}
	j1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j1 != 0 {
		goto aO
	}
	j2 = m.G1
	j3 = m.G19
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	m.Env.PyErr_SetString(m, j4, j2+43629)
	a = m.M
aO:
	ad = 0
	goto ar
bE:
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j6
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = j7
	j8 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j8
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = j9
	ka = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ka
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = eQ
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = eQ
	kb = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = kb
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	ah = b
	goto f
bB:
	kg = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	ci = kg
	goto bC
by:
	ko = m.G1
	kp = m.Env.Py_EnterRecursiveCall(m, ko+11065)
	a = m.M
	if kp != 0 {
		goto aP
	}
	fk = m.T0[fj].(func(*base.Module, int32, int32, int32) int32)(m, w, fi, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fk != 0 {
		ae = fk
		goto al
	}
	kq = m.Env.PyErr_Occurred(m)
	a = m.M
	if kq != 0 {
		goto aP
	}
	kr = m.G1
	ks = m.G19
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	m.Env.PyErr_SetString(m, kt, kr+43629)
	a = m.M
aP:
	ae = 0
	goto al
bz:
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	kv = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = kv
	kw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = kw
	kx = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = kx
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bi == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	fr = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fr {
		goto T
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fs
	if fs != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	ah = b
	goto f
bu:
	kF = m.Env.PyObject_SetAttr(m, cp, fz, S)
	a = m.M
	fB = kF
	goto bv
bw:
	kM = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[444])))
	kO = m.Env.PyDict_SetItem(m, ax, kN, fF)
	a = m.M
	if kO < 0 {
		j = cq
		goto b
	}
	kP = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[438])))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+16))
	kQ = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(kQ)+72))
	if fI == 0 {
		goto cz
	}
	kR = m.T0[fI].(func(*base.Module, int32, int32) int32)(m, cr, fH)
	a = m.M
	D = kR
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	if D != 0 {
		goto cB
	}
	x = l0
	t = l1
	d = b
	aR = c
	ay = 89
	goto i
cz:
	kS = m.Env.PyObject_GetAttr(m, cr, fH)
	a = m.M
	D = kS
	goto cA
cB:
	kT = m.G9
	if D == kT {
		goto aQ
	}
	kU = m.G10
	if D == kU {
		goto aQ
	}
	kV = m.G5
	if D != kV {
		goto cC
	}
aQ:
	kW = m.G9
	fK = base.B2i32(D == kW)
cD:
	fL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fL {
		goto aR
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fM
	if fM != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aR:
	kX = m.G9
	kY = m.G10
	if fK != 0 {
		goto cE
	}
	K = kX
cF:
	fN = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fN {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = fN + 1
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = K
	kZ = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[445])))
	k1 = m.Env.PyDict_SetItem(m, ax, k0, K)
	a = m.M
	if 0 <= k1 {
		goto cH
	}
	bn = l0
	bo = l1
	bp = b
	bq = c
	br = K
	bs = 87
	goto ah
cC:
	fJ = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if 0 <= fJ {
		fK = fJ
		goto cD
	}
	j = 89
	goto b
cE:
	K = kY
	goto cF
cH:
	fO = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fO {
		goto aS
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fP
	if fP != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aS:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ax
	if bj == 0 {
		goto U
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fQ {
		goto U
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fR
	if fR != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
U:
	fS = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bk = *(*int32)(unsafe.Add(a, uint32(fS)))
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(fS))) = k2
	bl = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bk == 0 {
		goto V
	}
	fT = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fT {
		goto V
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fU
	if fU != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
V:
	if bm == 0 {
		goto W
	}
	fV = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fV {
		goto W
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fW
	if fW != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
W:
	if bl == 0 {
		s = l0
		u = b
		goto c
	}
	fX = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fX {
		s = l0
		u = b
		goto c
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fY
	if fY != 0 {
		s = l0
		u = b
		goto c
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	s = l0
	u = b
	goto c
bm:
	az = *(*int32)(unsafe.Add(a, uint32(T)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = az
	f7 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < f7 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = f7 + 1
cI:
	aA = *(*int32)(unsafe.Add(a, uint32(T)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aA
	if aA == 0 {
		L = 0
		k = az
		goto x
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < f8 {
		L = aA
		k = az
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = f8 + 1
	L = aA
	k = az
	goto x
aT:
	U = 0
	V = 91
	goto n
bn:
	gb = m.Env.PyErr_Occurred(m)
	a = m.M
	if gb == 0 {
		goto cJ
	}
	k5 = m.G16
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	k7 = m.Env.PyErr_GivenExceptionMatches(m, gb, k6)
	a = m.M
	if k7 == 0 {
		goto aT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cJ:
	gc = Fn6525(m, ct)
	a = m.M
	if gc == 0 {
		goto aT
	}
	l = gc
	goto ad
z:
	lk = m.Env.PyErr_GivenExceptionMatches(m, k, l)
	a = m.M
	bw = lk
	goto y
ae:
	if gd&67108864 == 0 {
		goto z
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if 1 <= cy {
		goto cK
	}
	cE = 0
aU:
	bw = cE
	goto y
j:
	gj = aT
	goto bq
bo:
	cx = k
cL:
	if cx == 0 {
		goto cM
	}
	gi = *(*int32)(unsafe.Add(a, uint32(cx)+128))
	if gi != l {
		cx = gi
		goto cL
	}
	aT = ge
	goto j
bp:
	cv = cu + 16
	cw = gf + -1
cN:
	gg = *(*int32)(unsafe.Add(a, uint32(cv)))
	gh = base.B2i32(gg == l)
	if gg == l {
		aT = gh
		goto j
	}
	if cw != 0 {
		cv = cv + 4
		cw = cw + -1
		goto cN
	}
	aT = gh
	goto j
cM:
	ld = m.G18
	aT = base.B2i32(l == ld)
	goto j
cK:
	cz = l + 16
	gk = cy
cO:
	le = *(*int32)(unsafe.Add(a, uint32(cz)))
	if k == le {
		goto cP
	}
	gl = gk + -1
	if gl != 0 {
		cz = cz + 4
		gk = gl
		goto cO
	}
	cA = 0
cQ:
	aB = *(*int32)(unsafe.Add(a, uint32(l+16+cA<<2)))
	lf = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	lg = *(*int32)(unsafe.Add(a, uint32(lf)+84))
	if -1 < lg {
		goto l
	}
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+87)))
	if lh&64 == 0 {
		goto l
	}
	bv = 1
	if k == aB {
		aU = bv
		goto m
	}
	cB = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if cB == 0 {
		goto cR
	}
	gm = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	if gm < 1 {
		goto l
	}
	cC = cB + 16
	gn = gm
cS:
	li = *(*int32)(unsafe.Add(a, uint32(cC)))
	if li == aB {
		aU = bv
		goto m
	}
	gp = gn + -1
	if gp == 0 {
		goto l
	}
	cC = cC + 4
	gn = gp
	goto cS
cP:
	cE = 1
	goto aU
m:
	cE = aU
	goto aU
cT:
	aU = 0
	goto m
l:
	gr = cA + 1
	if gr != cy {
		cA = gr
		goto cQ
	}
	goto cT
cR:
	cD = k
cU:
	if cD == 0 {
		goto cV
	}
	gq = *(*int32)(unsafe.Add(a, uint32(cD)+128))
	if gq != aB {
		cD = gq
		goto cU
	}
	aU = bv
	goto m
cV:
	lj = m.G18
	if aB == lj {
		aU = bv
		goto m
	}
	goto l
br:
	lq = m.G9
	lr = m.Env.PyObject_SetAttr(m, cG, gA, lq)
	a = m.M
	gC = lr
	goto bs
bt:
	gD = 93
	by = m.Env.PyDict_New(m)
	a = m.M
	if by == 0 {
		U = cH
		V = gD
		goto n
	}
	gE = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[432])))
	lt = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[441])))
	lu = m.Env.PyDict_SetItem(m, by, ls, lt)
	a = m.M
	if !(0 <= lu) {
		U = by
		V = gD
		goto n
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = by
	if bz == 0 {
		goto X
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gF {
		goto X
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gG
	if gG != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
X:
	cI = *(*int32)(unsafe.Add(a, uint32(d)+40))
	gH = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < gH {
		goto aV
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = gI
	if gI != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
aV:
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+36))
	gJ = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < gJ {
		goto aW
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = gK
	if gK != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
aW:
	cK = *(*int32)(unsafe.Add(a, uint32(d)+32))
	gL = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < gL {
		goto aX
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = gM
	if gM != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
aX:
	gN = *(*int32)(unsafe.Add(a, uint32(t)+92))
	bA = *(*int32)(unsafe.Add(a, uint32(gN)))
	lv = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(gN))) = lv
	bB = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if bA == 0 {
		goto Y
	}
	gO = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gO {
		goto Y
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gP
	if gP != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
Y:
	if bC == 0 {
		goto Z
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gQ {
		goto Z
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gR
	if gR != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
Z:
	if bB == 0 {
		s = x
		u = d
		goto c
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gS {
		s = x
		u = d
		goto c
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gT
	if gT != 0 {
		s = x
		u = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	s = x
	u = d
	goto c
bi:
	hb = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hb {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = hb + 1
cW:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = af
	lG = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[451])))
	aC = m.Env.PyObject_VectorcallMethod(m, lH, b+8, int32(-2147483647), bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aC
	Fn6492(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bH
	if aC != 0 {
		goto cX
	}
	aG = l0
	aY = l1
	ag = b
	aZ = 53
	X = bH
	goto h
bj:
	lB = m.G9
	lC = m.Env.PyObject_SetAttr(m, af, g5, lB)
	a = m.M
	g7 = lC
	goto bk
bl:
	bG = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bG
	if bG == 0 {
		o = l0
		p = l1
		n = b
		q = 50
		r = 0
		goto d
	}
	g9 = 0
	ha = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[432])))
	lE = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[441])))
	lF = m.Env.PyDict_SetItem(m, bG, lD, lE)
	a = m.M
	if !(g9 <= lF) {
		f = l0
		g = l1
		e = b
		h = g9
		i = 50
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bG
	Fn6492(m, 0)
	a = m.M
	s = l0
	u = b
	goto c
cX:
	hc = Fn6702(m, l0, aC, b+44)
	a = m.M
	hd = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < hd {
		goto aY
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = he
	if he != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aY:
	hf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hf
	if hc == 1 {
		goto cY
	}
	if hc != 0 {
		o = l0
		p = l1
		n = b
		q = 53
		r = hf
		goto d
	}
	lI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	aD = lI
	goto u
cY:
	Fn6546(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ah = b
	goto f
bf:
	lN = m.Env.PyObject_GetItem(m, aD, hh)
	a = m.M
	y = lN
	goto bg
bh:
	lO = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[441])))
	lP = m.G5
	if aW != lP {
		goto cZ
	}
	lQ = m.G5
	if y != lQ {
		goto p
	}
	aX = 0
q:
	hm = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hm {
		goto aZ
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hn
	if hn != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aZ:
	ho = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ho
	if aX == ho {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	cN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hp = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	l3 = m.G11
	l4 = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[432])))
	if hp == l3 {
		goto c1
	}
	l5 = m.G33
	if hp != l5 {
		goto c2
	}
c1:
	l6 = Fn6704(m, cN, hq)
	a = m.M
	v = l6
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	cO = 0
	bI = 57
	if v == cO {
		f = l0
		g = l1
		e = b
		h = cO
		i = bI
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(v)+4))
	l8 = m.G27
	if cP != l8 {
		goto c4
	}
	hr = *(*int32)(unsafe.Add(a, uint32(v)))
	if hr <= 1073741823 {
		goto c5
	}
	W = v
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	ml = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[452])))
	aE = m.Env.PyUnicode_Concat(m, mm, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aE
	if aE != 0 {
		goto c6
	}
	f = l0
	g = l1
	e = b
	h = W
	i = bI
	goto a
p:
	hi = 54
	N = m.Env.PyObject_RichCompare(m, y, aW, int32(3))
	a = m.M
	if N != 0 {
		goto c7
	}
	f = l0
	g = l1
	e = b
	h = 0
	i = hi
	goto a
cZ:
	cL = *(*int32)(unsafe.Add(a, uint32(y)+4))
	lR = m.G29
	if cL == lR {
		goto p
	}
	lS = m.G28
	if cL != lS {
		goto c8
	}
	if y != aW {
		goto p
	}
	aX = 0
	goto q
c8:
	lT = m.G27
	if cL != lT {
		goto p
	}
	if y == aW {
		aX = 0
		goto q
	}
	lU = m.Env.PyUnicode_Equal(m, y, aW)
	a = m.M
	aX = base.B2i32(lU == 0)
	goto q
c7:
	lV = m.G9
	if N == lV {
		goto a0
	}
	lW = m.G10
	if N == lW {
		goto a0
	}
	lX = m.G5
	if N != lX {
		goto c9
	}
a0:
	lY = m.G9
	cM = base.B2i32(N == lY)
da:
	hj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hj {
		goto a1
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hk
	if hk != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
a1:
	hl = 0
	if cM < hl {
		f = l0
		g = l1
		e = b
		h = hl
		i = hi
		goto a
	}
	aX = cM
	goto q
c9:
	lZ = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	cM = lZ
	goto da
c0:
	mp = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[433])))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	mq = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	hC = *(*int32)(unsafe.Add(a, uint32(mq)+76))
	if hC == 0 {
		goto db
	}
	mr = m.G9
	ms = m.T0[hC].(func(*base.Module, int32, int32, int32) int32)(m, cR, hB, mr)
	a = m.M
	hD = ms
dc:
	hE = 0
	if hE <= hD {
		goto dd
	}
	f = l0
	g = l1
	e = b
	h = hE
	i = 58
	goto a
c2:
	l7 = m.Env.PyObject_GetItem(m, cN, hq)
	a = m.M
	v = l7
	goto c3
a2:
	if 1073741823 < cQ {
		W = bK
		goto aa
	}
	ht = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ht
	if ht != 0 {
		W = bK
		goto aa
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	W = bK
	goto aa
c4:
	l9 = m.G28
	if cP != l9 {
		goto de
	}
	ma = m.G28
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+44))
	mc = m.T0[mb].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	bJ = mc
a3:
	if bJ == 0 {
		f = l0
		g = l1
		e = b
		h = cO
		i = bI
		goto a
	}
	mk = *(*int32)(unsafe.Add(a, uint32(v)))
	bK = bJ
	cQ = mk
	goto a2
c5:
	hs = hr + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = hs
	bK = v
	cQ = hs
	goto a2
de:
	md = m.G29
	if cP == md {
		me = m.G29
		mf = *(*int32)(unsafe.Add(a, uint32(me)+44))
		mg = m.T0[mf].(func(*base.Module, int32) int32)(m, v)
		a = m.M
		bJ = mg
		goto a3
	}
	mh = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[453])))
	mj = m.Env.PyObject_Format(m, v, mi)
	a = m.M
	bJ = mj
	goto a3
c6:
	hu = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hu {
		goto a4
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hv
	if hv != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
a4:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aE
	mn = m.G6
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	aF = Fn6515(m, mo, b+12, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aF
	Fn6492(m, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bL
	hw = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hw {
		goto a5
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = hx
	if hx != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
a5:
	hy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hy
	if aF == hy {
		f = l0
		g = l1
		e = b
		h = bL
		i = bI
		goto a
	}
	bM = 0
	Fn6558(m, aF, bM, bM, bM)
	a = m.M
	hz = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < hz {
		goto a6
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = hA
	if hA != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	o = l0
	p = l1
	n = b
	q = 57
	r = bM
	goto d
db:
	mt = m.G9
	mu = m.Env.PyObject_SetAttr(m, cR, hB, mt)
	a = m.M
	hD = mu
	goto dc
dd:
	cS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hF = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < hF {
		hG = cS
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = hF + 1
	mv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hG = mv
df:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hG
	s = l0
	u = b
	goto c
}
func Fn8799(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cP, iK, b, c, iL, iM, cQ, iN, iO, iP, iQ, iR, bI, cR, iS, iT int32
	var cS, iU, iV, iW, n, cT, bJ, iX, iY, cU, cV, iZ, i0, cW, cX, i1 int32
	var i2, cY, cZ, c0, i3, i4, c1, c2, c3, i5, i6, i7, c4, i8, i9, ja int32
	var jb, jc, bK, c5, jd, je, c6, jf, jg, jh, p, ji, ax, jj, jk, bL int32
	var jl, jm, jn, c7, L, jo, jp, jq, jr, js, bM, c8, c9, da, jt, ay int32
	var db, dc, aj, dd, ju, jv, jw, jx, jy, az, de, df, dg, dh, di, dj int32
	var bN, dk, dl, a6, dm, dn, jz, do, jA, jB, jC, dp, bO, jD, dq, jE int32
	var jF, q, dr, jG, jH, ds, dt, du, dv, bP, a7, jI, dw, jJ, a8, bQ int32
	var a9, ba, dx, bb, f, ak, bR, x, jK, jL, dy, jM, bS, dz, bT, dA int32
	var dB, bU, bV, dC, dD, jN, jO, jP, dE, dF, dG, jQ, jR, jS, jT, jU int32
	var aA, dH, dI, dJ, jV, jW, jX, jY, jZ, bc, dK, dL, bd, dM, j0, j1 int32
	var j2, j3, j4, dN, aB, dO, dP, dQ, dR, bW, dS, dT, dU, j5, j6, R int32
	var j7, j8, aC, aD, dV, dW, bX, bY, dX, dY, be, ab, aE, bf, j9, dZ int32
	var d0, d1, bZ, d2, ka, kb, d3, kc, kd, ke, ac, d4, kf, kg, d5, d6 int32
	var d7, kh, d8, b0, ki, d9, kj, kk, B, ea, kl, km, kn, ko, eb, ec int32
	var ed, ee, ef, kp, y, eg, kq, kr, ks, kt, aF, b1, eh, ei, ku, ej int32
	var kv, kw, kx, ky, kz, ek, kA, el, kB, aG, em, kC, en, eo, ep, kD int32
	var kE, eq, bg, er, es, kF, kG, C, kH, kI, kJ, kK, et, eu, ev, ew int32
	var ex, kL, kM, kN, i, ey, ez, eA, kO, kP, al, eB, b2, eC, eD, eE int32
	var kQ, eF, kR, kS, kT, eG, eH, kU, kV, am, b3, eI, eJ, kW, eK, kX int32
	var kY, kZ, eL, eM, eN, eO, k0, eP, b4, k1, eQ, k2, k3, r, eR, k4 int32
	var k5, eS, eT, eU, eV, b5, bh, k6, eW, k7, bi, b6, bj, bk, eX, bl int32
	var e, an, ad, k8, k9, eY, la, b7, eZ, b8, e0, b9, e1, ca, e2, e3 int32
	var lb, lc, ld, e4, e5, cb, e6, le, bm, e7, lf, cc, lg, lh, g, e8 int32
	var li, lj, e9, fa, bn, fb, lk, fc, cd, fd, fe, aH, ll, lm, ln, lo int32
	var ce, ff, fg, fh, lp, lq, lr, bo, fi, cf, fj, fk, fl, cg, aI, aJ int32
	var fm, fn, z, fo, fp, fq, ls, ch, S, aK, lt, lu, fr, fs, ft, fu int32
	var fv, aL, aM, lv, lw, lx, ly, T, lz, fw, lA, fx, lB, lC, ao, fy int32
	var fz, fA, lD, fB, fC, lE, lF, U, lG, lH, ci, cj, fD, fE, fF, fG int32
	var bp, fH, ap, fI, lI, lJ, ae, fJ, fK, fL, fM, fN, fO, fP, fQ, fR int32
	var fS, fT, lK, lL, N, fU, aq, lM, lN, fV, fW, bq, fX, lO, lP, lQ int32
	var lR, lS, fY, aN, fZ, f0, f1, f2, ck, f3, f4, af, lT, lU, cl, cm int32
	var f5, f6, f7, f8, br, f9, ga, ar, lV, ag, gb, aO, gc, gd, ge, gf int32
	var gg, gh, cn, gi, gj, gk, co, cp, cq, cr, gl, lW, V, lX, lY, aP int32
	var aQ, gm, gn, cs, ct, gp, gq, ah, aR, bs, bt, lZ, l3, l4, aS, gr int32
	var gs, cu, gt, gu, gv, gw, cv, gx, gy, gz, gA, gB, gC, gD, l5, W int32
	var gE, bu, gF, gG, as, gH, l6, l7, l8, h, gI, gJ, gK, gL, l9, ma int32
	var gM, gN, bv, gO, mb, gP, cw, gQ, gR, aT, mc, md, me, mf, cx, gS int32
	var gT, gU, mg, mh, mi, bw, gV, cy, gW, gX, cz, gY, aU, aV, gZ, g0 int32
	var A, g1, g2, g3, mj, cA, X, aW, mk, ml, g4, g5, g6, g7, g8, aX int32
	var aY, bx, g9, ha, by, hb, hc, hd, mm, cB, mn, aZ, he, hf, mo, mp int32
	var mq, hg, O, mr, hh, ms, hi, mt, mu, at, hj, hk, hl, mv, hm, hn int32
	var mw, ho, mx, my, mz, mA, bz, hp, mB, hq, mC, mD, bA, hr, hs, bB int32
	var ht, mE, mF, mG, bC, mH, mI, a0, hu, hv, hw, hx, cC, hy, hz, hA int32
	var mJ, cD, mK, a1, hB, hC, mL, mM, mN, hD, P, mO, hE, mP, hF, mQ int32
	var mR, au, hG, hH, mS, hI, hJ, mT, mU, cE, hK, mV, mW, mX, bD, hL int32
	var hM, hN, cF, hO, mY, hP, bE, hQ, hR, hS, hT, mZ, hU, hV, av, hW int32
	var hX, m0, hY, hZ, h0, h1, m1, h2, h3, h4, aw, h5, h6, m2, h7, h8 int32
	var j, k, l, h9, ia, ib, ic, id, ie, m3, ig, ih, ii, ij, ik, il int32
	var im, in, m4, m5, m6, cG, cH, cI, cJ, a2, a3, a4, a5, io, ip, iq int32
	var ir, is, it, m7, iu, iv, cK, bF, bG, bH, iw, s, t, u, v, w int32
	var ix, iy, D, E, F, G, cL, cM, cN, cO, H, I, Q, J, K, iz int32
	var iA, iB, iC, Y, Z, aa, iD, iE, iF, iG, d, m8, iH, o, ai, m9 int32
	var iI, iJ int32
	_, _, _, _, _, _ = jX, lo, lr, mf, mi, m6
	cP = 0
	iK = m.G0
	b = iK - 128
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cP
	iL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch iL {
	case 0:
		goto a4
	case 1:
		goto a5
	case 2:
		goto a6
	case 3:
		goto a7
	case 4:
		goto a8
	case 5:
		goto a9
	default:
		iI = b
		iJ = cP
	}
ba:
	m.G0 = iI + 128
	return iJ
h:
	m9 = *(*int32)(unsafe.Add(a, uint32(ai)+124))
	iI = ai
	iJ = m9
	goto ba
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8491(m, l0)
	a = m.M
	ai = o
	goto h
a:
	m8 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if m8 == 0 {
		o = b
		goto c
	}
	iH = m.G1
	Fn8688(m)
	a = m.M
	Fn8478(m, iH+34857, d, iH+2303)
	a = m.M
	o = b
	goto c
j:
	if Z == 0 {
		goto A
	}
	iD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < iD {
		goto A
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = iE
	if iE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
A:
	if aa == 0 {
		d = Y
		goto a
	}
	iF = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < iF {
		d = Y
		goto a
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = iG
	if iG != 0 {
		d = Y
		goto a
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	d = Y
	goto a
f:
	iz = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < iz {
		goto N
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = iA
	if iA != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
N:
	if J == 0 {
		Y = H
		Z = I
		aa = K
		goto j
	}
	iB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < iB {
		Y = H
		Z = I
		aa = K
		goto j
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = iC
	if iC != 0 {
		Y = H
		Z = I
		aa = K
		goto j
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	Y = H
	Z = I
	aa = K
	goto j
B:
	H = cL
	I = cM
	Q = cN
	J = 0
	K = cO
	goto f
e:
	if F == 0 {
		Y = D
		Z = E
		aa = G
		goto j
	}
	cL = D
	cM = E
	cN = F
	cO = G
	goto B
d:
	ix = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ix {
		D = t
		E = u
		F = v
		G = w
		goto e
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = iy
	if iy != 0 {
		D = t
		E = u
		F = v
		G = w
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	D = t
	E = u
	F = v
	G = w
	goto e
n:
	iw = 0
	s = bF
	t = bG
	u = iw
	v = bH
	w = iw
	goto d
O:
	cK = 0
	s = iu
	t = iv
	u = cK
	v = cK
	w = cK
	goto d
o:
	is = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = is
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	if 1073741823 < it {
		o = b
		goto c
	}
	m7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(m7))) = it + 1
	o = b
	goto c
P:
	ir = 0
	s = io
	t = ip
	u = iq
	v = ir
	w = ir
	goto d
k:
	s = a2
	t = a3
	u = a4
	v = a5
	w = 0
	goto d
C:
	H = cG
	I = cH
	Q = cI
	J = cJ
	K = 0
	goto f
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ih
	im = m.G1
	if ig != 0 {
		goto bb
	}
	in = 104833
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = im + in
	m4 = m.G22
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	m6 = m.Env.PyErr_Format(m, m5, im+45284, b+32)
	a = m.M
	cG = ii
	cH = ij
	cI = ik
	cJ = il
	goto C
R:
	ib = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ib {
		goto S
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ic
	if ic != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
S:
	id = 0
	ie = 714
	m3 = Fn8710(m)
	a = m.M
	if m3 != 0 {
		cG = ie
		cH = id
		cI = f
		cJ = X
		goto C
	}
	ig = base.B2i32(X == 0)
	ih = ia
	ii = ie
	ij = id
	ik = f
	il = X
	goto Q
b:
	h9 = 0
	H = j
	I = h9
	Q = k
	J = h9
	K = l
	goto f
T:
	j = 715
	k = f
	l = gK
	goto b
p:
	h5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h5
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < h6 {
		goto bd
	}
	m2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(m2))) = h6 + 1
bd:
	h7 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < h7 {
		o = b
		goto c
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = h8
	if h8 != 0 {
		o = b
		goto c
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	o = b
	goto c
a6:
	h3 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	h4 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = h4
	if l2 != 0 {
		aw = h3
		goto p
	}
	D = 718
	E = h4
	F = h3
	G = 0
	goto e
U:
	h2 = 0
	D = 720
	E = h2
	F = f
	G = h2
	goto e
q:
	h0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	if 1073741823 < h1 {
		o = b
		goto c
	}
	m1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(m1))) = h1 + 1
	o = b
	goto c
a7:
	if l2 != 0 {
		goto q
	}
	d = 730
	goto a
r:
	hW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < hX {
		goto be
	}
	m0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(m0))) = hX + 1
be:
	hY = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hY {
		o = b
		goto c
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hZ
	if hZ != 0 {
		o = b
		goto c
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	o = b
	goto c
a8:
	hU = *(*int32)(unsafe.Add(a, uint32(c)+60))
	hV = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = hV
	if l2 != 0 {
		av = hU
		goto r
	}
	D = 746
	E = hV
	F = hU
	G = 0
	goto e
s:
	hS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741823 < hT {
		o = b
		goto c
	}
	mZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(mZ))) = hT + 1
	o = b
	goto c
a9:
	if l2 != 0 {
		goto s
	}
	d = 749
	goto a
bf:
	jz = m.G5
	do = *(*int32)(unsafe.Add(a, uint32(jz)))
	if 1073741823 < do {
		goto bg
	}
	jA = m.G5
	*(*int32)(unsafe.Add(a, uint32(jA))) = do + 1
bg:
	jB = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = jB
	jC = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[454])))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+52))
	jD = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(jD)+72))
	if dq == 0 {
		goto bh
	}
	jE = m.T0[dq].(func(*base.Module, int32, int32) int32)(m, bO, dp)
	a = m.M
	q = jE
bi:
	if q != 0 {
		goto bj
	}
	d = 711
	goto a
a5:
	if l2 != 0 {
		goto o
	}
	d = 706
	goto a
a4:
	iM = m.G5
	if l2 == iM {
		goto bk
	}
	cQ = 699
	if l2 == 0 {
		d = cQ
		goto a
	}
	iN = m.G1
	iO = m.G12
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	m.Env.PyErr_SetString(m, iP, iN+57674)
	a = m.M
	d = cQ
	goto a
bk:
	iQ = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[455])))
	if iR == 0 {
		goto l
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cR = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	iS = m.G11
	iT = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[456])))
	if cR == iS {
		goto bl
	}
	iU = m.G33
	if cR != iU {
		goto bm
	}
bl:
	iV = Fn8720(m, bI, cS)
	a = m.M
	n = iV
bn:
	if n != 0 {
		goto bo
	}
	d = 700
	goto a
l:
	i5 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	i7 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[457])))
	c4 = m.Env.PySequence_Contains(m, i6, i7)
	a = m.M
	if 0 <= c4 {
		goto bp
	}
	d = 702
	goto a
bm:
	iW = m.Env.PyObject_GetItem(m, bI, cS)
	a = m.M
	n = iW
	goto bn
bo:
	cT = 0
	bJ = 700
	iX = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[458])))
	cU = Fn8712(m, n, iY)
	a = m.M
	if cU < cT {
		bF = n
		bG = bJ
		bH = cT
		goto n
	}
	if cU != 0 {
		goto V
	}
	cV = 0
	iZ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[459])))
	cW = Fn8712(m, n, i0)
	a = m.M
	if cW < cV {
		bF = n
		bG = bJ
		bH = cV
		goto n
	}
	if cW != 0 {
		goto V
	}
	cX = 0
	i1 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[460])))
	cY = Fn8712(m, n, i2)
	a = m.M
	if cY < cX {
		bF = n
		bG = bJ
		bH = cX
		goto n
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cZ {
		goto W
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c0
	if c0 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
W:
	if cY != 0 {
		goto l
	}
	i3 = m.G40
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	c1 = 0
	Fn8513(m, i4, c1, c1)
	a = m.M
	d = 700
	goto a
V:
	c2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c2 {
		goto l
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c3
	if c3 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto l
bp:
	if c4 != 0 {
		goto bq
	}
	i8 = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ja = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[457])))
	jb = *(*int32)(unsafe.Add(a, uint32(c)+52))
	jc = m.Env.PyObject_SetItem(m, i9, ja, jb)
	a = m.M
	if !(0 <= jc) {
		d = 703
		goto a
	}
bq:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+48))
	c5 = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	jd = m.G11
	je = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[456])))
	if c5 == jd {
		goto br
	}
	jf = m.G33
	if c5 != jf {
		goto bs
	}
br:
	jg = Fn8720(m, bK, c6)
	a = m.M
	p = jg
bt:
	if p != 0 {
		goto bu
	}
	d = 705
	goto a
bs:
	jh = m.Env.PyObject_GetItem(m, bK, c6)
	a = m.M
	p = jh
	goto bt
bu:
	ji = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[460])))
	jj = m.G5
	if ax != jj {
		goto bv
	}
	jk = m.G5
	if p != jk {
		goto t
	}
	ay = 1
u:
	db = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < db {
		goto X
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dc
	if dc != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
X:
	if ay == 0 {
		goto bf
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+52))
	dd = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dd {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = dd + 1
bw:
	ju = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ju
	jv = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = jv
	jw = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = jw
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[460])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aj
	az = m.Env.PyObject_VectorcallMethod(m, jy, b+96, int32(-2147483644), int32(0))
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < de {
		goto Y
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = df
	if df != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
Y:
	dg = 706
	if az == 0 {
		d = dg
		goto a
	}
	dh = Fn8687(m, l0, az, b+124)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < di {
		goto Z
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dj
	if dj != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
Z:
	if dh == 1 {
		goto bx
	}
	if dh != 0 {
		d = dg
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	dk = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < dk {
		goto o
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = dl
	if dl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
	goto o
by:
	jt = m.Env.PyUnicode_Equal(m, p, ax)
	a = m.M
	ay = base.B2i32(jt != 0)
	goto u
t:
	c7 = 705
	L = m.Env.PyObject_RichCompare(m, p, ax, int32(2))
	a = m.M
	if L == 0 {
		iu = p
		iv = c7
		goto O
	}
	jo = m.G9
	if L == jo {
		goto aa
	}
	jp = m.G10
	if L == jp {
		goto aa
	}
	jq = m.G5
	if L != jq {
		goto bz
	}
aa:
	jr = m.G9
	bM = base.B2i32(L == jr)
bA:
	c8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c8 {
		goto ab
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = c9
	if c9 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ab:
	da = 0
	if bM < da {
		bF = p
		bG = c7
		bH = da
		goto n
	}
	ay = bM
	goto u
bv:
	bL = *(*int32)(unsafe.Add(a, uint32(p)+4))
	jl = m.G29
	if bL == jl {
		goto t
	}
	jm = m.G28
	if bL != jm {
		goto bB
	}
	if p != ax {
		goto t
	}
	ay = 1
	goto u
bB:
	jn = m.G27
	if bL != jn {
		goto t
	}
	if p != ax {
		goto by
	}
	ay = 1
	goto u
bz:
	js = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	bM = js
	goto bA
bx:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a6 == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dm = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dm {
		goto D
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = dn
	if dn != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ai = b
	goto h
bh:
	jF = m.Env.PyObject_GetAttr(m, bO, dp)
	a = m.M
	q = jF
	goto bi
bj:
	dr = *(*int32)(unsafe.Add(a, uint32(q)+4))
	jG = m.G32
	if dr == jG {
		goto bC
	}
	jH = m.G31
	if dr != jH {
		goto bD
	}
bC:
	ds = *(*int32)(unsafe.Add(a, uint32(q)))
	if ds <= 1073741823 {
		goto bE
	}
	bb = 0
	f = q
	ak = 0
E:
	bR = b + 100
	x = bb
i:
	if ak != 0 {
		goto bF
	}
	jK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	jL = m.G32
	dy = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if jK != jL {
		goto bG
	}
	if dy <= x {
		goto v
	}
	jM = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(jM+x<<2)))
	dz = *(*int32)(unsafe.Add(a, uint32(bS)))
	if dz < 1073741824 {
		dB = dz
		bU = bS
		goto ac
	}
	bV = bS
ad:
	W = x + 1
	gE = bV
bH:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = gE
	if bu == 0 {
		goto F
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gF {
		goto F
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gG
	if gG != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
F:
	as = *(*int32)(unsafe.Add(a, uint32(c)+40))
	gH = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gH {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = gH + 1
bI:
	l6 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l6
	l7 = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[461])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = as
	h = m.Env.PyObject_VectorcallMethod(m, l8, b+96, int32(-2147483646), int32(0))
	a = m.M
	gI = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gI {
		goto ae
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gJ
	if gJ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ae:
	gK = 0
	if h != 0 {
		goto bJ
	}
	j = 714
	k = f
	l = gK
	goto b
af:
	if 1073741823 < bQ {
		bb = a8
		f = a9
		ak = ba
		goto E
	}
	dx = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dx
	if dx != 0 {
		bb = a8
		f = a9
		ak = ba
		goto E
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	bb = a8
	f = a9
	ak = ba
	goto E
bD:
	dv = 711
	bP = 0
	a7 = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if a7 == bP {
		io = q
		ip = dv
		iq = bP
		goto P
	}
	jI = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(jI)+112))
	if dw == 0 {
		a2 = q
		a3 = dv
		a4 = bP
		a5 = a7
		goto k
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(q)))
	a8 = -1
	bQ = jJ
	a9 = a7
	ba = dw
	goto af
bE:
	dt = ds + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = dt
	du = 0
	a8 = du
	bQ = dt
	a9 = q
	ba = du
	goto af
v:
	dE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dE {
		goto ag
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dF
	if dF != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ag:
	dG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jQ = m.G5
	if dG == jQ {
		goto bK
	}
	jR = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(c)+48))
	jT = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[462])))
	jU = m.Env.PyObject_SetItem(m, jS, jT, dG)
	a = m.M
	if 0 <= jU {
		goto bL
	}
	d = 728
	goto a
bF:
	dC = m.T0[ak].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if dC != 0 {
		W = x
		gE = dC
		goto bH
	}
	dD = m.Env.PyErr_Occurred(m)
	a = m.M
	if dD == 0 {
		goto v
	}
	jN = m.G23
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	jP = Fn8514(m, dD, jO)
	a = m.M
	if jP != 0 {
		goto bM
	}
	j = 711
	k = f
	l = 0
	goto b
ac:
	*(*int32)(unsafe.Add(a, uint32(bU))) = dB + 1
	bV = bU
	goto ad
bG:
	if dy <= x {
		goto v
	}
	bT = *(*int32)(unsafe.Add(a, uint32(f+16+x<<2)))
	dA = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < dA {
		bV = bT
		goto ad
	}
	dB = dA
	bU = bT
	goto ac
bM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
bK:
	dU = 733
	j5 = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[463])))
	R = Fn8475(m, j6)
	a = m.M
	if R == 0 {
		d = dU
		goto a
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	j8 = m.G21
	if j7 == j8 {
		goto bN
	}
	be = -2147483647
	ab = R
	aE = 0
	bf = bR
G:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aE
	j9 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j9
	dZ = Fn8476(m, ab, bf, be, 0)
	a = m.M
	Fn8439(m, aE)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < d0 {
		goto ah
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = d1
	if d1 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ah:
	if dZ == 0 {
		d = dU
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = dZ
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	d2 = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	ka = m.G11
	kb = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[456])))
	if d2 == ka {
		goto bO
	}
	kc = m.G33
	if d2 != kc {
		goto bP
	}
bO:
	kd = Fn8720(m, bZ, d3)
	a = m.M
	ac = kd
bQ:
	if ac != 0 {
		goto bR
	}
	d = 734
	goto a
bL:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dH = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dH {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = dH + 1
bS:
	dI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if dI == 0 {
		dJ = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = dJ + 57041
		jV = m.G38
		jW = *(*int32)(unsafe.Add(a, uint32(jV)))
		jX = m.Env.PyErr_Format(m, jW, dJ+7505, b+80)
		a = m.M
		iu = aA
		iv = 729
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dI
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aA
	jY = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[464])))
	bc = m.Env.PyObject_VectorcallMethod(m, jZ, b+96, int32(-2147483646), int32(0))
	a = m.M
	Fn8439(m, aA)
	a = m.M
	if bc == 0 {
		d = 729
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dK {
		goto ai
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = dL
	if dL != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ai:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dM = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < dM {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = dM + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bd
	j0 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j0
	j1 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j1
	j2 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j2
	j3 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[465])))
	dN = 0
	aB = m.Env.PyObject_VectorcallMethod(m, j4, b+96, int32(-2147483644), dN)
	a = m.M
	Fn8439(m, bd)
	a = m.M
	dO = 730
	if aB == dN {
		d = dO
		goto a
	}
	dP = Fn8687(m, l0, aB, b+124)
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dQ {
		goto aj
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dR
	if dR != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aj:
	if dP == 1 {
		goto bU
	}
	if dP != 0 {
		d = dO
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+124))
	dS = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < dS {
		goto q
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = dT
	if dT != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
	goto q
bU:
	Fn8501(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	ai = b
	goto h
bN:
	aC = *(*int32)(unsafe.Add(a, uint32(R)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(R)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dV {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dV + 1
bV:
	dW = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dW {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = dW + 1
bW:
	bX = 2
	bY = b + 96
	dX = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dX {
		be = bX
		ab = aC
		aE = aD
		bf = bY
		goto G
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dY
	if dY != 0 {
		be = bX
		ab = aC
		aE = aD
		bf = bY
		goto G
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	be = bX
	ab = aC
	aE = aD
	bf = bY
	goto G
bP:
	ke = m.Env.PyObject_GetItem(m, bZ, d3)
	a = m.M
	ac = ke
	goto bQ
bR:
	d4 = 0
	kf = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[458])))
	d5 = Fn8712(m, ac, kg)
	a = m.M
	if !(d4 <= d5) {
		j = 734
		k = ac
		l = d4
		goto b
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < d6 {
		goto ak
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = d7
	if d7 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ak:
	if d5 == 0 {
		goto g
	}
	kh = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[466])))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ki = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(ki)+72))
	if d9 == 0 {
		goto bX
	}
	kj = m.T0[d9].(func(*base.Module, int32, int32) int32)(m, b0, d8)
	a = m.M
	B = kj
bY:
	ea = 734
	if B == 0 {
		d = ea
		goto a
	}
	kl = m.G9
	if B == kl {
		goto al
	}
	km = m.G10
	if B == km {
		goto al
	}
	kn = m.G5
	if B != kn {
		goto bZ
	}
al:
	ko = m.G9
	ed = base.B2i32(B == ko)
b0:
	ee = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ee {
		goto am
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ef
	if ef != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
am:
	if ed == 0 {
		goto g
	}
	kp = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(c)+44))
	eg = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[467])))
	if y == eg {
		goto g
	}
	kq = m.G5
	if y == kq {
		goto b1
	}
	kr = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ks = m.G27
	if kr != ks {
		goto b2
	}
	kt = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if kt != 1 {
		goto b3
	}
	aF = *(*int32)(unsafe.Add(a, uint32(y)+16))
	b1 = aF & 32
	eh = int32(uint32(aF)>>2) & 7
	if eh == 1 {
		goto b4
	}
	if eh != 2 {
		goto b5
	}
	if b1 == 0 {
		goto b6
	}
	if aF&64 != 0 {
		goto b7
	}
	ei = 28
b8:
	ku = int32(*(*uint16)(unsafe.Add(a, uint32(y+ei))))
	aG = ku
w:
	if aG == 47 {
		em = 0
		goto b9
	}
b3:
	em = 1
b9:
	eo = em
ca:
	if eo == 0 {
		goto g
	}
b1:
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ep
	kD = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kD
	kE = m.G11
	eq = Fn8476(m, kE, b+100, -2147483647, ep)
	a = m.M
	if eq != 0 {
		goto cb
	}
	d = 735
	goto a
an:
	gA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gA {
		goto ao
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gB
	if gB != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ao:
	gC = 0
	gD = 742
	l5 = Fn8710(m)
	a = m.M
	if l5 != 0 {
		cG = gD
		cH = S
		cI = e
		cJ = gC
		goto C
	}
	ig = base.B2i32(S == 0)
	ih = gz
	ii = gD
	ij = S
	ik = e
	il = gC
	goto Q
cc:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aO
	gl = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gl {
		V = aO
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = gl + 1
	lW = *(*int32)(unsafe.Add(a, uint32(c)+36))
	V = lW
cd:
	lX = *(*int32)(unsafe.Add(a, uint32(V)+4))
	lY = m.G21
	if lX == lY {
		goto ce
	}
	ah = V
	aR = 0
	bs = -2147483645
	bt = b + 96 | 4
H:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aR
	lZ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lZ
	l3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l3
	l4 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l4
	aS = Fn8476(m, ah, bt, bs, 0)
	a = m.M
	Fn8439(m, aR)
	a = m.M
	gr = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gr {
		goto ap
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gs
	if gs != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ap:
	cu = 0
	gt = 746
	if aS == cu {
		j = gt
		k = e
		l = cu
		goto b
	}
	gu = Fn8687(m, l0, aS, b+124)
	a = m.M
	gv = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gv {
		goto aq
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gw
	if gw != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aq:
	if gu == 1 {
		goto cf
	}
	if gu != 0 {
		j = gt
		k = e
		l = cu
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+124))
	gx = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < gx {
		av = e
		goto r
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = gy
	if gy != 0 {
		av = e
		goto r
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
	av = e
	goto r
ar:
	if co == 0 {
		cL = cp
		cM = cq
		cN = e
		cO = cr
		goto B
	}
	s = co
	t = cp
	u = cq
	v = e
	w = cr
	goto d
I:
	lT = *(*int32)(unsafe.Add(a, uint32(N)+4))
	lU = m.G21
	if lT == lU {
		goto cg
	}
	br = 0
	f9 = bR
	ga = -2147483648
	ar = N
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = br
	lV = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[468])))
	if ag == 0 {
		gi = af
		gj = br
		gk = ar
		goto ci
	}
	gb = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gb {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = gb + 1
cj:
	aO = m.Env.PyObject_Vectorcall(m, ar, f9, ga, ag)
	a = m.M
	Fn8439(m, br)
	a = m.M
	gc = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gc {
		goto as
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gd
	if gd != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
as:
	ge = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ge {
		goto at
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gf
	if gf != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
at:
	gg = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gg {
		goto au
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gh
	if gh != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
au:
	if aO != 0 {
		goto cc
	}
	cn = 0
	gi = cn
	gj = cn
	gk = cn
ci:
	co = gi
	cp = 745
	cq = gj
	cr = gk
	goto ar
g:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+52))
	fX = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fX {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = fX + 1
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bq
	lO = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lO
	lP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = lP
	lQ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = lQ
	lR = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[469])))
	fY = 0
	aN = m.Env.PyObject_VectorcallMethod(m, lS, b+96, int32(-2147483644), fY)
	a = m.M
	Fn8439(m, bq)
	a = m.M
	fZ = 749
	if aN == fY {
		d = fZ
		goto a
	}
	f0 = Fn8687(m, l0, aN, b+124)
	a = m.M
	f1 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < f1 {
		goto av
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = f2
	if f2 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
av:
	if f0 == 1 {
		goto cl
	}
	if f0 != 0 {
		d = fZ
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+124))
	f3 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < f3 {
		goto s
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = f4
	if f4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
	goto s
bX:
	kk = m.Env.PyObject_GetAttr(m, b0, d8)
	a = m.M
	B = kk
	goto bY
bZ:
	eb = 0
	ec = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if eb <= ec {
		ed = ec
		goto b0
	}
	D = 734
	E = eb
	F = B
	G = 0
	goto e
b2:
	kC = m.Env.PyObject_RichCompare(m, y, eg, int32(3))
	a = m.M
	en = Fn8713(m, kC)
	a = m.M
	if en < 0 {
		d = ea
		goto a
	}
	eo = en
	goto ca
b5:
	if b1 == 0 {
		goto cm
	}
	if aF&64 != 0 {
		goto cn
	}
	ek = 28
co:
	el = y + ek
cp:
	kB = *(*int32)(unsafe.Add(a, uint32(el)))
	aG = kB
	goto w
b6:
	ky = *(*int32)(unsafe.Add(a, uint32(y)+28))
	kz = int32(*(*uint16)(unsafe.Add(a, uint32(ky))))
	aG = kz
	goto w
b4:
	if b1 == 0 {
		goto cq
	}
	if aF&64 != 0 {
		goto cr
	}
	ej = 28
cs:
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(y+ej))))
	aG = kv
	goto w
b7:
	ei = 20
	goto b8
cq:
	kw = *(*int32)(unsafe.Add(a, uint32(y)+28))
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(kw))))
	aG = kx
	goto w
cr:
	ej = 20
	goto cs
cm:
	kA = *(*int32)(unsafe.Add(a, uint32(y)+28))
	el = kA
	goto cp
cn:
	ek = 20
	goto co
cb:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = eq
	bg = *(*int32)(unsafe.Add(a, uint32(c)+44))
	er = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < er {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = er + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bg
	es = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[467])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kF
	kG = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[470])))
	C = m.Env.PyObject_VectorcallMethod(m, kG, b+96, int32(-2147483646), int32(0))
	a = m.M
	Fn8439(m, bg)
	a = m.M
	if C == 0 {
		d = 736
		goto a
	}
	kH = m.G9
	if C == kH {
		goto aw
	}
	kI = m.G10
	if C == kI {
		goto aw
	}
	kJ = m.G5
	if C != kJ {
		goto cu
	}
aw:
	kK = m.G9
	ev = base.B2i32(C == kK)
cv:
	ew = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ew {
		goto ax
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ex
	if ex != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ax:
	kL = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	kN = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[471])))
	i = Fn8720(m, kM, kN)
	a = m.M
	if ev == 0 {
		goto cw
	}
	ey = 737
	if i == 0 {
		d = ey
		goto a
	}
	ez = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ez {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ez + 1
cx:
	eA = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[467])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kO
	kP = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[472])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	al = m.Env.PyObject_VectorcallMethod(m, kP, b+96, int32(-2147483646), int32(0))
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eB {
		goto J
	}
	b2 = eB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b2
	if b2 != 0 {
		eD = b2
		goto cy
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	eC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eC {
		goto J
	}
	eD = eC
cy:
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eE
	if eE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	if al == 0 {
		d = ey
		goto a
	}
	kQ = m.G1
	eF = 0
	kR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	kS = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[471])))
	kT = m.Env.PyDict_SetItem(m, kR, kS, al)
	a = m.M
	if eF <= kT {
		goto cz
	}
	j = 737
	k = al
	l = eF
	goto b
cu:
	et = 0
	eu = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if et <= eu {
		ev = eu
		goto cv
	}
	D = 736
	E = et
	F = C
	G = 0
	goto e
m:
	k0 = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[454])))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	k1 = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(k1)+72))
	if eQ == 0 {
		goto cA
	}
	k2 = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, b4, eP)
	a = m.M
	r = k2
cB:
	if r != 0 {
		goto cC
	}
	d = 741
	goto a
ay:
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
	goto m
cw:
	if i != 0 {
		goto cD
	}
	d = 739
	goto a
cz:
	eG = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eG {
		goto m
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eH
	if eH == 0 {
		eO = al
		goto ay
	}
	goto m
cD:
	kU = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[467])))
	am = m.Env.PyNumber_Add(m, i, kV)
	a = m.M
	if am == 0 {
		b3 = 0
		H = 739
		I = b3
		Q = i
		J = b3
		K = b3
		goto f
	}
	eI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eI {
		goto az
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eJ
	if eJ != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
az:
	kW = m.G1
	eK = 0
	kX = *(*int32)(unsafe.Add(a, uint32(c)+28))
	kY = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[471])))
	kZ = m.Env.PyDict_SetItem(m, kX, kY, am)
	a = m.M
	if !(eK <= kZ) {
		eL = 0
		s = am
		t = 739
		u = eK
		v = eL
		w = eL
		goto d
	}
	eM = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eM {
		goto m
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eN
	if eN != 0 {
		goto m
	}
	eO = am
	goto ay
cA:
	k3 = m.Env.PyObject_GetAttr(m, b4, eP)
	a = m.M
	r = k3
	goto cB
cC:
	eR = *(*int32)(unsafe.Add(a, uint32(r)+4))
	k4 = m.G32
	if eR == k4 {
		goto cE
	}
	k5 = m.G31
	if eR != k5 {
		goto cF
	}
cE:
	eS = *(*int32)(unsafe.Add(a, uint32(r)))
	if eS <= 1073741823 {
		goto cG
	}
	bl = 0
	e = r
	an = 0
K:
	ad = bl
cH:
	if an != 0 {
		goto cI
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	k9 = m.G32
	eY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if k8 != k9 {
		goto cJ
	}
	if eY <= ad {
		goto x
	}
	la = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(la+ad<<2)))
	eZ = *(*int32)(unsafe.Add(a, uint32(b7)))
	if eZ < 1073741824 {
		b9 = b7
		e1 = eZ
		goto aA
	}
	ca = b7
aB:
	cb = ad + 1
	e6 = ca
cK:
	le = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e6
	Fn8439(m, le)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(c)+40))
	e7 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < e7 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = e7 + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bm
	lf = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lf
	cc = 0
	lg = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[461])))
	g = m.Env.PyObject_VectorcallMethod(m, lh, b+96, int32(-2147483646), cc)
	a = m.M
	Fn8439(m, bm)
	a = m.M
	if g != 0 {
		goto cM
	}
	j = 742
	k = e
	l = cc
	goto b
aC:
	if 1073741823 < b6 {
		bl = bi
		e = bj
		an = bk
		goto K
	}
	eX = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eX
	if eX != 0 {
		bl = bi
		e = bj
		an = bk
		goto K
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	bl = bi
	e = bj
	an = bk
	goto K
cF:
	eV = 741
	b5 = 0
	bh = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if bh == b5 {
		io = r
		ip = eV
		iq = b5
		goto P
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(k6)+112))
	if eW == 0 {
		a2 = r
		a3 = eV
		a4 = b5
		a5 = bh
		goto k
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(r)))
	bi = -1
	b6 = k7
	bj = bh
	bk = eW
	goto aC
cG:
	eT = eS + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = eT
	eU = 0
	bi = eU
	b6 = eT
	bj = r
	bk = eU
	goto aC
cN:
	lE = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[473])))
	U = Fn8475(m, lF)
	a = m.M
	if U != 0 {
		goto cO
	}
	j = 744
	k = e
	l = 0
	goto b
x:
	e4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e4 {
		goto g
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = e5
	if e5 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto g
cI:
	e2 = m.T0[an].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if e2 != 0 {
		cb = ad
		e6 = e2
		goto cK
	}
	e3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e3 == 0 {
		goto x
	}
	lb = m.G23
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	ld = Fn8514(m, e3, lc)
	a = m.M
	if ld != 0 {
		goto cP
	}
	j = 741
	k = e
	l = 0
	goto b
aA:
	*(*int32)(unsafe.Add(a, uint32(b9))) = e1 + 1
	ca = b9
	goto aB
cJ:
	if eY <= ad {
		goto x
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(e+16+ad<<2)))
	e0 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < e0 {
		ca = b8
		goto aB
	}
	b9 = b8
	e1 = e0
	goto aA
cP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
cM:
	e8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	li = m.G31
	if e8 == li {
		goto cQ
	}
	lj = m.G32
	if e8 != lj {
		goto cR
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if e9 != 2 {
		aH = e9
		goto aD
	}
	fa = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(fa)))
	fb = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fb {
		fc = fa
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = fb + 1
	lk = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fc = lk
cS:
	cd = *(*int32)(unsafe.Add(a, uint32(fc)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(cd)))
	if fd <= 1073741823 {
		fk = fd
		fl = bn
		cg = cd
		goto aE
	}
	aI = bn
	aJ = cd
aF:
	fm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fm {
		aL = aI
		aM = aJ
		goto y
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fn
	if fn == 0 {
		ft = g
		fu = aI
		fv = aJ
		goto aG
	}
	aL = aI
	aM = aJ
y:
	lv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aL
	Fn8439(m, lv)
	a = m.M
	lw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aM
	Fn8439(m, lw)
	a = m.M
	lx = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[474])))
	T = Fn8475(m, ly)
	a = m.M
	if T != 0 {
		goto cT
	}
	j = 743
	k = e
	l = cc
	goto b
aG:
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
	aL = fu
	aM = fv
	goto y
cU:
	fp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fp {
		goto aH
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fq
	if fq != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aH:
	ls = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(ls)+112))
	S = m.T0[ch].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if S != 0 {
		goto cV
	}
	gz = 0
	goto an
aI:
	fo = 0
	s = g
	t = 742
	u = fo
	v = e
	w = fo
	goto d
cR:
	z = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if z != 0 {
		goto cU
	}
	goto aI
aE:
	*(*int32)(unsafe.Add(a, uint32(cg))) = fk + 1
	aI = fl
	aJ = cg
	goto aF
cW:
	bo = *(*int32)(unsafe.Add(a, uint32(g)+16))
	fi = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fi {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = fi + 1
cX:
	cf = *(*int32)(unsafe.Add(a, uint32(g)+20))
	fj = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741824 <= fj {
		aI = bo
		aJ = cf
		goto aF
	}
	fk = fj
	fl = bo
	cg = cf
	goto aE
aD:
	if aH < 3 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	ll = m.G1
	lm = m.G22
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	lo = m.Env.PyErr_Format(m, ln, ll+104371, b+48)
	a = m.M
	goto aI
cQ:
	fe = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fe == 2 {
		goto cW
	}
	aH = fe
	goto aD
cY:
	ce = 0
	ff = 742
	if aH < ce {
		a2 = g
		a3 = ff
		a4 = ce
		a5 = e
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	fg = m.G1
	if aH == 1 {
		goto cZ
	}
	fh = 21920
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fg + fh
	lp = m.G22
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	lr = m.Env.PyErr_Format(m, lq, fg+45284, b+64)
	a = m.M
	s = g
	t = ff
	u = ce
	v = e
	w = 0
	goto d
cZ:
	fh = 104833
	goto c0
cV:
	aK = m.T0[ch].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if aK == 0 {
		gz = 1
		goto an
	}
	lt = m.T0[ch].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	lu = Fn8709(m, lt, 2)
	a = m.M
	if !(0 <= lu) {
		H = 742
		I = S
		Q = e
		J = aK
		K = z
		goto f
	}
	fr = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fr {
		aL = S
		aM = aK
		goto y
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fs
	if fs != 0 {
		aL = S
		aM = aK
		goto y
	}
	ft = z
	fu = S
	fv = aK
	goto aG
cT:
	lz = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[475])))
	lA = *(*int32)(unsafe.Add(a, uint32(T)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(lA)+72))
	if fx == 0 {
		goto c1
	}
	lB = m.T0[fx].(func(*base.Module, int32, int32) int32)(m, T, fw)
	a = m.M
	ao = lB
c2:
	if ao != 0 {
		goto c3
	}
	fy = 0
	s = T
	t = 743
	u = fy
	v = e
	w = fy
	goto d
c1:
	lC = m.Env.PyObject_GetAttr(m, T, fw)
	a = m.M
	ao = lC
	goto c2
c3:
	fz = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fz {
		goto aJ
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fA
	if fA != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aJ:
	lD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fB = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fB {
		goto aK
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fC
	if fC != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aK:
	if lD == ao {
		ad = cb
		goto cH
	}
	goto cN
cO:
	lG = *(*int32)(unsafe.Add(a, uint32(U)+4))
	lH = m.G21
	if lG == lH {
		goto c4
	}
	bp = 0
	fH = -2147483648
	ap = U
	fI = bR
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bp
	lI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lI
	lJ = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[476])))
	if ae == 0 {
		fQ = bp
		fR = ap
		goto c6
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fJ {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = fJ + 1
c7:
	fK = m.Env.PyObject_Vectorcall(m, ap, fI, fH, ae)
	a = m.M
	Fn8439(m, bp)
	a = m.M
	fL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fL {
		goto aL
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fM
	if fM != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aL:
	fN = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fN {
		goto aM
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fO
	if fO != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aM:
	if fK != 0 {
		goto c8
	}
	fP = 0
	fQ = fP
	fR = fP
c6:
	co = fQ
	cp = 744
	cq = fR
	cr = 0
	goto ar
c4:
	ci = *(*int32)(unsafe.Add(a, uint32(U)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(U)+12))
	fD = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < fD {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = fD + 1
c9:
	fE = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < fE {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = fE + 1
da:
	fF = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fF {
		goto aN
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fG
	if fG != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aN:
	bp = cj
	fH = 1
	ap = ci
	fI = b + 96
	goto c5
c8:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = fK
	fS = 0
	fT = 745
	lK = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[477])))
	N = Fn8475(m, lL)
	a = m.M
	if N == 0 {
		fU = 0
		H = fT
		I = fS
		Q = e
		J = fU
		K = fU
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	lM = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	lN = m.G27
	if lM != lN {
		goto db
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fV {
		af = aq
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = fV + 1
	af = aq
	goto I
db:
	fW = m.Env.PyObject_Str(m, aq)
	a = m.M
	if fW != 0 {
		af = fW
		goto I
	}
	cL = fT
	cM = fS
	cN = e
	cO = N
	goto B
cl:
	Fn8501(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	ai = b
	goto h
cg:
	cl = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(N)+12))
	f5 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < f5 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = f5 + 1
dc:
	f6 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < f6 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = f6 + 1
dd:
	f7 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < f7 {
		goto aO
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = f8
	if f8 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aO:
	br = cm
	f9 = b + 96
	ga = 1
	ar = cl
	goto ch
ce:
	aP = *(*int32)(unsafe.Add(a, uint32(V)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(V)+12))
	gm = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gm {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gm + 1
de:
	gn = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gn {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = gn + 1
df:
	cs = 4
	ct = b + 96
	gp = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gp {
		ah = aP
		aR = aQ
		bs = cs
		bt = ct
		goto H
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gq
	if gq != 0 {
		ah = aP
		aR = aQ
		bs = cs
		bt = ct
		goto H
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	ah = aP
	aR = aQ
	bs = cs
	bt = ct
	goto H
cf:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = an
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cb
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = e
	Fn8501(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	ai = b
	goto h
bJ:
	gL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	l9 = m.G31
	if gL == l9 {
		goto dg
	}
	ma = m.G32
	if gL != ma {
		goto dh
	}
	gM = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if gM != 2 {
		aT = gM
		goto aP
	}
	gN = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(gN)))
	gO = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gO {
		gP = gN
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = gO + 1
	mb = *(*int32)(unsafe.Add(a, uint32(h)+12))
	gP = mb
di:
	cw = *(*int32)(unsafe.Add(a, uint32(gP)+4))
	gQ = *(*int32)(unsafe.Add(a, uint32(cw)))
	if gQ <= 1073741823 {
		gX = gQ
		cz = cw
		gY = bv
		goto aQ
	}
	aU = cw
	aV = bv
aR:
	gZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gZ {
		aX = aU
		aY = aV
		goto z
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = g0
	if g0 == 0 {
		g6 = h
		g7 = aU
		g8 = aV
		goto aS
	}
	aX = aU
	aY = aV
z:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aY
	if bx == 0 {
		goto L
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < g9 {
		goto L
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = ha
	if ha != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
L:
	by = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aX
	if by == 0 {
		goto M
	}
	hb = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < hb {
		goto M
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = hc
	if hc != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
M:
	hd = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[478])))
	cB = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[474])))
	mn = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	aZ = m.Env.X_PyDict_GetItem_KnownHash(m, mm, cB, mn)
	a = m.M
	if aZ == 0 {
		goto dj
	}
	he = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < he {
		O = aZ
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = he + 1
	O = aZ
aT:
	mr = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[479])))
	ms = *(*int32)(unsafe.Add(a, uint32(O)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(ms)+72))
	if hi == 0 {
		goto dk
	}
	mt = m.T0[hi].(func(*base.Module, int32, int32) int32)(m, O, hh)
	a = m.M
	at = mt
dl:
	if at != 0 {
		goto dm
	}
	hj = 0
	s = O
	t = 715
	u = hj
	v = f
	w = hj
	goto d
aS:
	m.Env.X_Py_Dealloc(m, g6)
	a = m.M
	aX = g7
	aY = g8
	goto z
dn:
	g2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < g2 {
		goto aU
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = g3
	if g3 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aU:
	mj = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(mj)+112))
	X = m.T0[cA].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if X != 0 {
		goto do
	}
	ia = 0
	goto R
aV:
	g1 = 0
	s = h
	t = 714
	u = g1
	v = f
	w = g1
	goto d
dh:
	A = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if A != 0 {
		goto dn
	}
	goto aV
aQ:
	*(*int32)(unsafe.Add(a, uint32(cz))) = gX + 1
	aU = cz
	aV = gY
	goto aR
dp:
	bw = *(*int32)(unsafe.Add(a, uint32(h)+16))
	gV = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gV {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = gV + 1
dq:
	cy = *(*int32)(unsafe.Add(a, uint32(h)+20))
	gW = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741824 <= gW {
		aU = cy
		aV = bw
		goto aR
	}
	gX = gW
	cz = cy
	gY = bw
	goto aQ
aP:
	if aT < 3 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	mc = m.G1
	md = m.G22
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	mf = m.Env.PyErr_Format(m, me, mc+104371, b)
	a = m.M
	goto aV
dg:
	gR = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if gR == 2 {
		goto dp
	}
	aT = gR
	goto aP
dr:
	cx = 0
	gS = 714
	if aT < cx {
		a2 = h
		a3 = gS
		a4 = cx
		a5 = f
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aT
	gT = m.G1
	if aT == 1 {
		goto ds
	}
	gU = 21920
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gT + gU
	mg = m.G22
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	mi = m.Env.PyErr_Format(m, mh, gT+45284, b+16)
	a = m.M
	a2 = h
	a3 = gS
	a4 = cx
	a5 = f
	goto k
ds:
	gU = 104833
	goto dt
do:
	aW = m.T0[cA].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if aW == 0 {
		ia = 1
		goto R
	}
	mk = m.T0[cA].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	ml = Fn8709(m, mk, 2)
	a = m.M
	if !(0 <= ml) {
		H = 714
		I = aW
		Q = f
		J = X
		K = A
		goto f
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < g4 {
		aX = aW
		aY = X
		goto z
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = g5
	if g5 != 0 {
		aX = aW
		aY = X
		goto z
	}
	g6 = A
	g7 = aW
	g8 = X
	goto aS
dj:
	hf = m.Env.PyErr_Occurred(m)
	a = m.M
	if hf == 0 {
		goto du
	}
	mo = m.G16
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	mq = m.Env.PyErr_GivenExceptionMatches(m, hf, mp)
	a = m.M
	if mq == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
du:
	hg = Fn8485(m, cB)
	a = m.M
	if hg == 0 {
		goto T
	}
	O = hg
	goto aT
dk:
	mu = m.Env.PyObject_GetAttr(m, O, hh)
	a = m.M
	at = mu
	goto dl
dm:
	hk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hk {
		goto aW
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hl
	if hl != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aW:
	mv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hm = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hm {
		goto aX
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hn
	if hn != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aX:
	if mv != at {
		goto dv
	}
	mw = m.G1
	ho = 0
	mx = *(*int32)(unsafe.Add(a, uint32(c)+48))
	my = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[462])))
	mz = *(*int32)(unsafe.Add(a, uint32(c)+40))
	mA = m.Env.PyObject_SetItem(m, mx, my, mz)
	a = m.M
	if ho <= mA {
		goto dw
	}
	j = 716
	k = f
	l = ho
	goto b
dv:
	hA = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[478])))
	cD = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[474])))
	mK = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, mJ, cD, mK)
	a = m.M
	if a1 == 0 {
		goto dx
	}
	hB = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < hB {
		P = a1
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = hB + 1
	P = a1
aY:
	mO = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[480])))
	mP = *(*int32)(unsafe.Add(a, uint32(P)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(mP)+72))
	if hF == 0 {
		goto dy
	}
	mQ = m.T0[hF].(func(*base.Module, int32, int32) int32)(m, P, hE)
	a = m.M
	au = mQ
dz:
	if au != 0 {
		goto dA
	}
	D = 720
	E = P
	F = f
	G = 0
	goto e
dw:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+48))
	hp = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hp {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = hp + 1
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bz
	mB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mB
	hq = 0
	mC = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[464])))
	bA = m.Env.PyObject_VectorcallMethod(m, mD, b+96, int32(-2147483646), hq)
	a = m.M
	Fn8439(m, bz)
	a = m.M
	if bA == 0 {
		j = 717
		k = f
		l = hq
		goto b
	}
	hr = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hr {
		goto aZ
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hs
	if hs != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
aZ:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ht = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ht {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = ht + 1
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bB
	mE = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mE
	mF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = mF
	mG = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = mG
	bC = 0
	mH = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[465])))
	a0 = m.Env.PyObject_VectorcallMethod(m, mI, b+96, int32(-2147483644), bC)
	a = m.M
	Fn8439(m, bB)
	a = m.M
	hu = 718
	if a0 == bC {
		j = hu
		k = f
		l = bC
		goto b
	}
	hv = Fn8687(m, l0, a0, b+124)
	a = m.M
	hw = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < hw {
		goto a0
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = hx
	if hx != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
a0:
	if hv == 1 {
		goto dD
	}
	if hv != 0 {
		j = hu
		k = f
		l = bC
		goto b
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b)+124))
	hy = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < hy {
		aw = f
		goto p
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = hz
	if hz != 0 {
		aw = f
		goto p
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
	aw = f
	goto p
dD:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = f
	Fn8501(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	ai = b
	goto h
dx:
	hC = m.Env.PyErr_Occurred(m)
	a = m.M
	if hC == 0 {
		goto dE
	}
	mL = m.G16
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	mN = m.Env.PyErr_GivenExceptionMatches(m, hC, mM)
	a = m.M
	if mN == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dE:
	hD = Fn8485(m, cD)
	a = m.M
	if hD == 0 {
		goto U
	}
	P = hD
	goto aY
dy:
	mR = m.Env.PyObject_GetAttr(m, P, hE)
	a = m.M
	au = mR
	goto dz
dA:
	hG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hG {
		goto a1
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hH
	if hH != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
a1:
	mS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hI = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hI {
		goto a2
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hJ
	if hJ != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
a2:
	if mS != au {
		x = W
		goto i
	}
	mT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	mU = m.G5
	if mT != mU {
		x = W
		goto i
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c)+40))
	hK = *(*int32)(unsafe.Add(a, uint32(cE)))
	mV = m.G5
	if 1073741823 < hK {
		bD = mV
		hL = cE
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = hK + 1
	mW = *(*int32)(unsafe.Add(a, uint32(c)+40))
	mX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bD = mX
	hL = mW
dF:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < hM {
		goto a3
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = hN
	if hN != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
a3:
	cF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hO = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < hO {
		hP = cF
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = hO + 1
	mY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hP = mY
dG:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = hP
	if bE == 0 {
		x = W
		goto i
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < hQ {
		x = W
		goto i
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = hR
	if hR != 0 {
		x = W
		goto i
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	x = W
	goto i
bb:
	in = 21920
	goto bc
}
func Fn9343(m *base.Module, l0 int32) int32 {
	a := m.M
	var g2, l, g3, cf, g4, g5, g6, cg, ch, a2, bl, ci, cj, ck, cl, cm int32
	var cn, bm, g7, g8, g9, ha, bn, co, bo, cp, hb, cq, bp, hc, cr, hd int32
	var cs, ct, cu, cv, cw, cx, cy, bq, s, ay, cz, cA, br, he, hf, ai int32
	var a3, S, hg, hh, cB, cC, hi, cD, cE, bs, az, hj, hk, bt, a4, bu int32
	var bv, a5, a6, bw, bx, a7, by, hl, cF, cG, a8, hm, a9, cH, cI, hn int32
	var cJ, cK, bz, ba, cL, ho, cM, cN, bA, bB, cO, cP, cQ, cR, cS, bC int32
	var bD, hp, hq, hr, cT, aj, hs, cU, ht, cV, bE, hu, cW, hv, cX, hw int32
	var hx, cY, aA, cZ, c0, c1, c2, hy, hz, c3, hA, hB, hC, hD, bF, hE int32
	var hF, hG, hH, bG, hI, hJ, c4, hK, hL, hM, hN, hO, hP, hQ, hR, r int32
	var hS, w, hT, hU, hV, hW, hX, hY, hZ, h0, ak, c5, c6, h1, h2, h3 int32
	var c7, c8, bH, h4, h5, al, c9, h6, h7, h8, da, db, bI, h9, ia, ib int32
	var ic, bJ, id, ie, ig, ih, bK, ii, ij, ik, il, im, in, T, dc, bL int32
	var io, ip, am, an, dd, de, df, dg, dh, di, iq, ir, is, dj, dk, bM int32
	var it, iu, iv, iw, ix, iy, ao, iz, iA, ap, dl, dm, iB, iC, aq, dn int32
	var do, dp, dq, dr, iD, iE, iF, ds, dt, bN, iG, iH, iI, iJ, bO, iK int32
	var iL, iM, iN, iO, iP, U, iQ, iR, ar, V, du, dv, dw, dx, dy, bP int32
	var iS, iT, as, W, dz, dA, dB, dC, iU, iV, at, au, dD, dE, dF, dG int32
	var dH, dI, iW, iX, iY, dJ, dK, aB, dL, iZ, i0, i1, i2, C, i3, i4 int32
	var bQ, dM, dN, dO, i5, i6, i7, dP, dQ, av, dR, dS, i8, i9, ja, dT int32
	var dU, dV, dW, jb, jc, v, dX, aC, bR, jd, je, jf, jg, A, jh, ji int32
	var bS, dY, jj, jk, jl, dZ, jm, jn, d0, d1, d2, d3, d4, d5, jo, jp int32
	var X, jq, d6, d7, jr, js, jt, d8, d9, ea, eb, ec, ju, jv, aD, aw int32
	var ed, ee, ef, eg, jw, jx, jy, eh, ei, bT, jz, jA, jB, b, bU, ej int32
	var f, jC, jD, ek, el, em, jE, jF, en, eo, jG, jH, ep, eq, er, jI int32
	var jJ, es, et, jK, jL, jM, eu, jN, jO, jP, jQ, ev, ew, jR, jS, jT int32
	var ex, jU, jV, jW, jX, ey, bV, jY, jZ, Y, j0, j1, j2, ez, j3, j4 int32
	var eA, eB, eC, eD, bW, aE, j5, j6, j7, j8, D, j9, ka, Z, eE, eF int32
	var kb, kc, kd, eG, ke, kf, eH, eI, eJ, eK, bX, aF, kg, kh, ki, kj int32
	var aa, kk, ab, eL, eM, kl, km, kn, eN, ko, kp, eO, eP, eQ, eR, bY int32
	var aG, kq, kr, ks, kt, E, ku, kv, kw, kx, eS, ky, kz, eT, eU, eV int32
	var eW, bZ, aH, kA, kB, kC, kD, F, kE, kF, kG, kH, eX, kI, kJ, eY int32
	var eZ, e0, e1, b0, aI, kK, kL, kM, kN, t, kO, b1, kP, kQ, e2, kR int32
	var kS, e3, kT, kU, kV, kW, kX, e4, kY, kZ, e5, e6, e7, e8, b2, aJ int32
	var k0, k1, k2, k3, u, k4, b3, k5, k6, e9, k7, k8, fa, k9, la, lb int32
	var lc, ld, fb, le, lf, fc, fd, fe, ff, b4, aK, lg, lh, li, lj, G int32
	var lk, ll, lm, ln, fg, lo, lp, fh, fi, fj, fk, b5, aL, lq, lr, ls int32
	var lt, H, lu, lv, lw, lx, fl, ly, lz, fm, fn, fo, fp, fq, lA, lB int32
	var I, lC, fr, fs, ft, fu, lD, lE, lF, fv, fw, fx, fy, b6, lG, lH int32
	var lI, c, fz, bb, aM, lJ, lK, lL, lM, J, lN, lO, lP, lQ, fA, lR int32
	var lS, fB, fC, fD, fE, fF, bc, aN, lT, lU, lV, lW, K, lX, lY, lZ int32
	var l1, fG, l2, l3, fH, fI, fJ, fK, fL, bd, aO, l4, l5, l6, l7, B int32
	var l8, l9, b7, fM, ma, mb, mc, fN, md, me, fO, fP, fQ, fR, fS, be int32
	var aP, mf, mg, mh, mi, L, mj, mk, ml, mm, fT, mn, mo, fU, fV, fW int32
	var fX, fY, bf, aQ, mp, mq, mr, ms, N, mt, mu, mv, mw, fZ, mx, my int32
	var f0, f1, f2, f3, f4, bg, aR, mz, mA, mB, mC, O, mD, mE, mF, mG int32
	var f5, mH, mI, f6, f7, f8, f9, ga, bh, aS, mJ, mK, mL, mM, P, mN int32
	var mO, mP, mQ, gb, mR, mS, gc, gd, ge, gf, gg, bi, aT, mT, mU, mV int32
	var mW, Q, mX, mY, mZ, m0, gh, m1, m2, gi, gj, gk, gl, gm, bj, aU int32
	var m3, m4, m5, m6, R, m7, m8, m9, na, gn, nb, nc, gp, gq, gr, gs int32
	var gt, gu, nd, ne, ac, nf, gv, gw, ng, nh, ni, gx, gy, gz, gA, ax int32
	var gB, gC, nj, nk, nl, gD, gE, x, y, z, gF, gG, gH, n, o, p int32
	var q, gI, gJ, gK, b8, b9, ca, gL, h, g, i, j, k, gM, gN, aV int32
	var aW, aX, aY, gO, gP, aZ, a0, a1, ad, ae, af, gQ, gR, ag, ah, gS int32
	var gT, gU, nm, nn, no, cb, cc, gV, gW, d, e, np, gX, nq, nr, cd int32
	var gY, bk, ns, gZ, g0, nt, nu, nv, nw, nx, ny, g1, ce int32
	var nz, nA int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hb, i3, jh, jq, j9, ka, kk, ku, kE, kO, k4, lk, lu, lC, lN, lX
	_, _, _, _, _, _, _, _ = l8, mj, mt, mD, mN, mX, m7, nf
	g2 = m.G0
	l = g2 - 256
	m.G0 = l
	g3 = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[481])))
	if cf == 0 {
		goto aq
	}
	if cf != l0 {
		goto ar
	}
	ce = 0
l:
	m.G0 = l + 256
	return ce
aq:
	cg = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cg {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cg + 1
as:
	ch = m.G1
	*(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[481]))) = l0
	a2 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[482]))) = a2
	bl = 0
	if a2 != 0 {
		goto at
	}
	d = bl
	e = 1
a:
	np = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[481])))
	if gX == 0 {
		goto au
	}
	nq = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[482])))
	if d^1|base.B2i32(nr == 0) != 0 {
		bk = gX
		goto av
	}
	cd = m.G1
	Fn9364(m, cd+47116, e, cd+2775)
	a = m.M
	gY = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[481])))
	if gY == 0 {
		goto f
	}
	bk = gY
av:
	ns = m.G1
	*(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[481]))) = 0
	gZ = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gZ {
		goto f
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = g0
	if g0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
f:
	nx = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[481])))
	if ny != 0 {
		goto aw
	}
	g1 = -1
ax:
	ce = g1
	goto l
ar:
	g4 = m.G1
	g5 = m.G6
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	m.Env.PyErr_SetString(m, g6, g4+102672)
	a = m.M
	ce = -1
	goto l
at:
	ci = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ci {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = ci + 1
ay:
	cj = m.G1
	ck = m.Env.PyImport_AddModuleRef(m, cj+15978)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[483]))) = ck
	if ck == 0 {
		d = bl
		e = 1
		goto a
	}
	cl = m.G1
	cm = m.Env.PyImport_AddModuleRef(m, cl+57963)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[484]))) = cm
	if cm == 0 {
		d = bl
		e = 1
		goto a
	}
	cn = 0
	bm = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[481])))
	g8 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[483])))
	g9 = m.Env.PyObject_SetAttrString(m, g7, bm+84169, g8)
	a = m.M
	if !(cn <= g9) {
		d = cn
		e = 1
		goto a
	}
	ha = m.G7
	bn = *(*int32)(unsafe.Add(a, uint32(ha)))
	if bn&-65536 == 51314688 {
		goto az
	}
	co = 16
	*(*int32)(unsafe.Add(a, uint32(l+32))) = int32(uint32(bn) >> 24)
	*(*int32)(unsafe.Add(a, uint32(l+36))) = int32(uint32(bn)>>(uint(co)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = 64424509443
	bo = m.G1
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = bo + 47167
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = bo + 46433
	cp = l + 48
	hb = m.Env.PyOS_snprintf(m, cp, int32(200), bo+68343, l+co)
	a = m.M
	cq = 1
	bp = 0
	hc = m.Env.PyErr_WarnEx(m, bp, cp, cq)
	a = m.M
	if hc < bp {
		d = bp
		e = cq
		goto a
	}
az:
	cr = 0
	hd = m.G1
	cs = m.Env.PyTuple_New(m, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[485]))) = cs
	if cs == 0 {
		d = cr
		e = 1
		goto a
	}
	ct = 0
	cu = m.G1
	cv = m.Env.PyBytes_FromStringAndSize(m, cu+104833, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[486]))) = cv
	if cv == 0 {
		d = ct
		e = 1
		goto a
	}
	cw = 0
	cx = m.G1
	cy = m.Env.PyUnicode_FromStringAndSize(m, cx+104833, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[487]))) = cy
	if cy == 0 {
		d = cw
		e = 1
		goto a
	}
	bq = 0
	s = m.Env.PyBytes_FromStringAndSize(m, bq, int32(3906))
	a = m.M
	if s == bq {
		d = bq
		e = 1
		goto a
	}
	ay = s + 16
	cz = 0
	cA = cz
	br = cz
aA:
	he = m.G1
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(he+495264+br))))
	ai = cA
	a3 = hf | 65280
	S = br + 1
aB:
	if a3&1 == 0 {
		goto aC
	}
	hg = m.G1
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(hg+495264+S))))
	*(*uint8)(unsafe.Add(a, uint32(ay+ai))) = uint8(hh)
	cB = 1
	a5 = ai + cB
	a6 = S + cB
aD:
	if 3906 <= uint32(a5) {
		goto aE
	}
	if a3&512 == 0 {
		cA = a5
		br = a6
		goto aA
	}
	ai = a5
	a3 = int32(uint32(a3) >> 1)
	S = a6
	goto aB
aE:
	if a6 != 2663 {
		goto aF
	}
	bw = 0
	bx = bw
	a7 = bw
	by = bw
aG:
	hl = m.G1
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(hl+494432+a7))))
	cG = 0
	a8 = m.Env.PyUnicode_DecodeUTF8(m, ay+bx, cF, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = a8
	if a8 == cG {
		a9 = a8
		goto m
	}
	if uint32(by) < 29 {
		a9 = a8
		goto m
	}
	m.Env.PyUnicode_InternInPlace(m, l+48)
	a = m.M
	hm = *(*int32)(unsafe.Add(a, uint32(l)+48))
	a9 = hm
m:
	if a9 != 0 {
		goto aH
	}
	cH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cH {
		goto n
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cI
	if cI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	d = 0
	e = 1
	goto a
aC:
	cC = S + 2
	hi = m.G1
	cD = hi + 495264 + S
	cE = int32(*(*int8)(unsafe.Add(a, uint32(cD))))
	bs = cE & 255
	az = int32(*(*uint8)(unsafe.Add(a, uint32(cD+1))))
	if cE <= -1 {
		goto aI
	}
	bt = cC
	a4 = az
	bu = bs
o:
	bv = a4 + 3
	if bv == 0 {
		goto aJ
	}
	base.MemoryCopy(m, ay+ai, ay+(ai-(bu+a4))+-3, bv)
aJ:
	a5 = bv + ai
	a6 = bt
	goto aD
aI:
	if !(base.I32_extend8_s(az) < 0) {
		bt = cC
		a4 = az & 31
		bu = az<<2&384 + bs
		goto o
	}
	hj = m.G1
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(hj+495264+S+2))))
	bt = S + 3
	a4 = hk
	bu = az<<7&16256 + bs
	goto o
aF:
	nm = m.G1
	nn = m.G6
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	m.Env.PyErr_SetString(m, no, nm+67512)
	a = m.M
	cb = 0
	cc = 1
	gV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gV {
		d = cb
		e = cc
		goto a
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gW
	if gW != 0 {
		d = cb
		e = cc
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	d = cb
	e = cc
	goto a
aK:
	bz = cJ
	ba = -84
aL:
	cL = m.G1
	ho = int32(*(*uint16)(unsafe.Add(a, uint32(cL+495168+ba+84))))
	cM = ho & 511
	cN = m.Env.PyBytes_FromStringAndSize(m, ay+bz, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cL+953620+ba+1024))) = cN
	if cN != 0 {
		goto aM
	}
	bA = 0
	bB = 1
	cO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cO {
		d = bA
		e = bB
		goto a
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cP
	if cP != 0 {
		d = bA
		e = bB
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	d = bA
	e = bB
	goto a
aH:
	hn = m.G1
	*(*int32)(unsafe.Add(a, uint32(hn+953620+a7+212))) = a9
	cJ = bx + cF
	cK = by + 1
	if cK != 182 {
		bx = cJ
		a7 = a7 + 4
		by = cK
		goto aG
	}
	goto aK
aN:
	cR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cR {
		goto p
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cS
	if cS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	bC = 212
aO:
	bD = 1
	hp = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(hp+953620+bC)))
	hr = m.Env.PyObject_Hash(m, hq)
	a = m.M
	if hr == -1 {
		goto aP
	}
	cT = bC + 4
	if cT != 1024 {
		bC = cT
		goto aO
	}
	aj = 0
	hs = m.G1
	cU = m.Env.PyLong_FromLong(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[488]))) = cU
	if cU == aj {
		d = aj
		e = bD
		goto a
	}
	ht = m.G1
	cV = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[489]))) = cV
	if cV == 0 {
		d = aj
		e = bD
		goto a
	}
	bE = 1
	hu = m.G1
	cW = m.Env.PyLong_FromLong(m, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[490]))) = cW
	if cW == 0 {
		d = aj
		e = bE
		goto a
	}
	hv = m.G1
	cX = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[491]))) = cX
	if cX == 0 {
		d = aj
		e = bE
		goto a
	}
	hw = m.Env.PyErr_Occurred(m)
	a = m.M
	if hw != 0 {
		goto d
	}
	hx = m.G8
	*(*int32)(unsafe.Add(a, uint32(l))) = hx
	cY = 1
	aA = m.Env.PyTuple_Pack(m, cY, l)
	a = m.M
	if aA == 0 {
		goto aQ
	}
	cZ = m.G1
	c0 = Fn9344(m, 0, cZ+823600, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[492]))) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < c1 {
		c3 = c0
		goto aR
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = c2
	if c2 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aS:
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[492])))
	c3 = hz
aR:
	if c3 != 0 {
		goto q
	}
aQ:
	hA = m.Env.PyErr_Occurred(m)
	a = m.M
	if hA == 0 {
		goto q
	}
	d = 1
	e = cY
	goto a
aM:
	cQ = ba + 4
	if cQ != 0 {
		bz = bz + cM
		ba = cQ
		goto aL
	}
	goto aN
d:
	gU = 1
	d = gU
	e = gU
	goto a
h:
	if ah == 0 {
		d = r
		e = ag
		goto a
	}
	gS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gS {
		d = r
		e = ag
		goto a
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gT
	if gT != 0 {
		d = r
		e = ag
		goto a
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	d = r
	e = ag
	goto a
g:
	gQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gQ {
		ag = ad
		ah = af
		goto h
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gR
	if gR != 0 {
		ag = ad
		ah = af
		goto h
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	ag = ad
	ah = af
	goto h
i:
	if a0 == 0 {
		ag = aZ
		ah = a1
		goto h
	}
	ad = aZ
	ae = a0
	af = a1
	goto g
j:
	gO = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gO {
		aZ = aV
		a0 = aX
		a1 = aY
		goto i
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = gP
	if gP != 0 {
		aZ = aV
		a0 = aX
		a1 = aY
		goto i
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	aZ = aV
	a0 = aX
	a1 = aY
	goto i
b:
	gM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gM {
		goto r
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gN
	if gN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if i == 0 {
		aZ = h
		a0 = j
		a1 = k
		goto i
	}
	aV = h
	aW = i
	aX = j
	aY = k
	goto j
k:
	gL = 0
	h = b8
	g = b9
	i = gL
	j = gL
	k = ca
	goto b
s:
	ad = 32
	ae = gK
	af = 0
	goto g
t:
	aV = 32
	aW = gI
	aX = gJ
	aY = 0
	goto j
c:
	h = n
	g = o
	i = p
	j = q
	k = 0
	goto b
u:
	gH = 0
	n = gF
	o = gG
	p = gH
	q = gH
	goto c
e:
	n = x
	o = y
	p = 0
	q = z
	goto c
aP:
	d = 0
	e = bD
	goto a
q:
	hB = m.Env.PyErr_Occurred(m)
	a = m.M
	if hB != 0 {
		goto d
	}
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[493])))
	if hD == 0 {
		goto aT
	}
	bF = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[481])))
	hF = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[494])))
	hG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[495])))
	hH = m.Env.PyObject_SetAttr(m, hE, hF, hG)
	a = m.M
	if hH < 0 {
		goto d
	}
aT:
	bG = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bG == 0 {
		goto d
	}
	hI = m.G1
	hJ = m.Env.PyDict_GetItemString(m, bG, hI+47167)
	a = m.M
	if hJ != 0 {
		goto aU
	}
	c4 = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[481])))
	hL = m.Env.PyDict_SetItemString(m, bG, c4+47167, hK)
	a = m.M
	if hL < 0 {
		goto d
	}
aU:
	hM = Fn9345(m)
	a = m.M
	if hM < 0 {
		goto d
	}
	hN = Fn9346(m)
	a = m.M
	if hN < 0 {
		goto d
	}
	hO = Fn9347(m)
	a = m.M
	if hO < 0 {
		goto d
	}
	hP = Fn9348(m)
	a = m.M
	if hP < 0 {
		goto d
	}
	hQ = Fn9349(m)
	a = m.M
	if hQ < 0 {
		goto d
	}
	hR = Fn9350(m)
	a = m.M
	if hR < 0 {
		goto d
	}
	r = 1
	hS = Fn9351(m)
	a = m.M
	if !(0 <= hS) {
		d = r
		e = 1
		goto a
	}
	w = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[496])))
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = hT
	nz = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[497])))
	*(*int64)(unsafe.Add(a, uint32(l)+52)) = nz
	hU = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[498])))
	*(*int32)(unsafe.Add(a, uint32(l)+60)) = hU
	hV = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[499])))
	*(*int32)(unsafe.Add(a, uint32(l)+64)) = hV
	hW = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[500])))
	*(*int32)(unsafe.Add(a, uint32(l)+68)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[501])))
	*(*int32)(unsafe.Add(a, uint32(l)+72)) = hX
	nA = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[502])))
	*(*int64)(unsafe.Add(a, uint32(l)+76)) = nA
	hY = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[503])))
	*(*int32)(unsafe.Add(a, uint32(l)+84)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[504])))
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[505])))
	*(*int32)(unsafe.Add(a, uint32(l)+92)) = h0
	ak = Fn9352(m, l+48, 12)
	a = m.M
	if ak == 0 {
		d = r
		e = 17
		goto a
	}
	c5 = 0
	c6 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[482])))
	h2 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[506])))
	h3 = m.Env.PyDict_SetItem(m, h1, h2, ak)
	a = m.M
	if !(c5 <= h3) {
		n = 17
		o = ak
		p = c5
		q = 0
		goto c
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c7 {
		goto v
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c8
	if c8 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
v:
	bH = 0
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[507])))
	al = Fn9353(m, h5, bH, bH)
	a = m.M
	if al == 0 {
		d = r
		e = 21
		goto a
	}
	c9 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[482])))
	h7 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[507])))
	h8 = m.Env.PyDict_SetItem(m, h6, h7, al)
	a = m.M
	if !(0 <= h8) {
		n = 21
		o = al
		p = bH
		q = 0
		goto c
	}
	da = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < da {
		goto w
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = db
	if db != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
w:
	bI = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[482])))
	ia = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[503])))
	ib = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[508])))
	ic = m.Env.PyDict_SetItem(m, h9, ia, ib)
	a = m.M
	if !(0 <= ic) {
		d = r
		e = 24
		goto a
	}
	bJ = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[482])))
	ie = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[497])))
	ig = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[509])))
	ih = m.Env.PyDict_SetItem(m, id, ie, ig)
	a = m.M
	if !(0 <= ih) {
		d = r
		e = 25
		goto a
	}
	bK = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[482])))
	ij = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[510])))
	ik = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[511])))
	il = m.Env.PyDict_SetItem(m, ii, ij, ik)
	a = m.M
	if !(0 <= il) {
		d = r
		e = 26
		goto a
	}
	im = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[497])))
	T = Fn9354(m, in)
	a = m.M
	if T == 0 {
		d = r
		e = 27
		goto a
	}
	dc = 27
	bL = 0
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[510])))
	am = Fn9354(m, ip)
	a = m.M
	if am == bL {
		b8 = dc
		b9 = T
		ca = bL
		goto k
	}
	an = Fn9355(m, T, am)
	a = m.M
	if an == 0 {
		h = dc
		g = T
		i = am
		j = 0
		k = bL
		goto b
	}
	dd = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dd {
		goto x
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = de
	if de != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
x:
	df = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < df {
		goto y
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dg
	if dg != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
y:
	dh = 0
	di = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[482])))
	ir = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[496])))
	is = m.Env.PyDict_SetItem(m, iq, ir, an)
	a = m.M
	if !(dh <= is) {
		ad = 27
		ae = an
		af = dh
		goto g
	}
	dj = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dj {
		goto z
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dk
	if dk != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
z:
	bM = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[482])))
	iu = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[499])))
	iv = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[512])))
	iw = m.Env.PyDict_SetItem(m, it, iu, iv)
	a = m.M
	if !(0 <= iw) {
		d = r
		e = 28
		goto a
	}
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[499])))
	ao = Fn9354(m, iy)
	a = m.M
	if ao == 0 {
		d = r
		e = 29
		goto a
	}
	iz = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[513])))
	ap = m.Env.PyNumber_Add(m, ao, iA)
	a = m.M
	if ap == 0 {
		ad = 29
		ae = ao
		af = 0
		goto g
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dl {
		goto A
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dm
	if dm != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
A:
	iB = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[514])))
	aq = m.Env.PyNumber_Add(m, ap, iC)
	a = m.M
	if aq == 0 {
		dn = 0
		aV = 29
		aW = ap
		aX = dn
		aY = dn
		goto j
	}
	do = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < do {
		goto B
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dp
	if dp != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
B:
	dq = 0
	dr = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[482])))
	iE = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[500])))
	iF = m.Env.PyDict_SetItem(m, iD, iE, aq)
	a = m.M
	if !(dq <= iF) {
		ad = 29
		ae = aq
		af = dq
		goto g
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ds {
		goto C
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dt
	if dt != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
C:
	bN = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[482])))
	iH = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[501])))
	iI = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[515])))
	iJ = m.Env.PyDict_SetItem(m, iG, iH, iI)
	a = m.M
	if !(0 <= iJ) {
		d = r
		e = 30
		goto a
	}
	bO = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[482])))
	iL = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[516])))
	iM = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[517])))
	iN = m.Env.PyDict_SetItem(m, iK, iL, iM)
	a = m.M
	if !(0 <= iN) {
		d = r
		e = 31
		goto a
	}
	iO = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[499])))
	U = Fn9354(m, iP)
	a = m.M
	if U == 0 {
		d = r
		e = 32
		goto a
	}
	iQ = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[496])))
	ar = Fn9354(m, iR)
	a = m.M
	if ar == 0 {
		gK = U
		goto s
	}
	V = Fn9355(m, U, ar)
	a = m.M
	if V == 0 {
		gI = ar
		gJ = U
		goto t
	}
	du = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < du {
		goto D
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dv
	if dv != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
D:
	dw = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dw {
		goto E
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dx
	if dx != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
E:
	dy = 32
	bP = 0
	iS = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[516])))
	as = Fn9354(m, iT)
	a = m.M
	if as == bP {
		b8 = dy
		b9 = V
		ca = bP
		goto k
	}
	W = Fn9355(m, V, as)
	a = m.M
	if W == 0 {
		h = dy
		g = V
		i = as
		j = 0
		k = bP
		goto b
	}
	dz = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dz {
		goto F
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dA
	if dA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
F:
	dB = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dB {
		goto G
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dC
	if dC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
G:
	iU = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[503])))
	at = Fn9354(m, iV)
	a = m.M
	if at == 0 {
		gK = W
		goto s
	}
	au = Fn9355(m, W, at)
	a = m.M
	if au == 0 {
		gI = at
		gJ = W
		goto t
	}
	dD = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dD {
		goto H
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dE
	if dE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
H:
	dF = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dF {
		goto I
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dG
	if dG != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
I:
	dH = 0
	dI = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[482])))
	iX = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[502])))
	iY = m.Env.PyDict_SetItem(m, iW, iX, au)
	a = m.M
	if !(dH <= iY) {
		n = 32
		o = au
		p = dH
		q = 0
		goto c
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dJ {
		goto J
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dK
	if dK != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
J:
	aB = m.G1
	dL = 0
	iZ = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[498])))
	i0 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[518])))
	i1 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[482])))
	i2 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[519])))
	C = Fn9356(m, aB+823296, dL, iZ, dL, i0, i1, i2)
	a = m.M
	if C == 0 {
		d = r
		e = 37
		goto a
	}
	i3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	i4 = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[520])))
	*(*int32)(unsafe.Add(a, uint32(C)+64)) = bQ
	dM = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < dM {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dM + 1
aV:
	dN = 0
	dO = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[482])))
	i6 = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[498])))
	i7 = m.Env.PyDict_SetItem(m, i5, i6, C)
	a = m.M
	if !(dN <= i7) {
		n = 37
		o = C
		p = dN
		q = 0
		goto c
	}
	dP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dP {
		goto K
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dQ
	if dQ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
K:
	av = m.Env.PyDict_New(m)
	a = m.M
	if av == 0 {
		d = r
		e = 52
		goto a
	}
	dR = 0
	dS = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[482])))
	i9 = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[521])))
	ja = m.Env.PyDict_SetItem(m, i8, i9, av)
	a = m.M
	if !(dR <= ja) {
		n = 52
		o = av
		p = dR
		q = 0
		goto c
	}
	dT = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dT {
		goto L
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dU
	if dU != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
L:
	dV = 0
	dW = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[522])))
	jc = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[518])))
	v = Fn9357(m, jb, jc, dV)
	a = m.M
	if v == 0 {
		d = r
		e = 55
		goto a
	}
	dX = 57
	aC = m.G1
	bR = 0
	jd = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[523])))
	je = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[518])))
	jf = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[482])))
	jg = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[524])))
	A = Fn9356(m, aC+823312, bR, jd, bR, je, jf, jg)
	a = m.M
	if A == bR {
		x = dX
		y = v
		z = dV
		goto e
	}
	jh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	ji = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[520])))
	*(*int32)(unsafe.Add(a, uint32(A)+64)) = bS
	dY = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < dY {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = dY + 1
aW:
	jj = *(*int32)(unsafe.Add(a, uint32(v)+4))
	jk = m.G11
	jl = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[525])))
	if jj != jk {
		goto aX
	}
	jm = m.Env.PyDict_SetItem(m, v, dZ, A)
	a = m.M
	d0 = jm
aY:
	d1 = 0
	if d0 < d1 {
		n = dX
		o = v
		p = A
		q = d1
		goto c
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d2 {
		goto M
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d3
	if d3 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
M:
	d4 = 55
	d5 = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[522])))
	jp = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[485])))
	X = Fn9358(m, jo, jp, v)
	a = m.M
	if X == 0 {
		gF = d4
		gG = v
		goto u
	}
	jq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	d6 = 0
	d7 = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[482])))
	js = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[522])))
	jt = m.Env.PyDict_SetItem(m, jr, js, X)
	a = m.M
	if jt < d6 {
		n = d4
		o = v
		p = X
		q = d6
		goto c
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < d8 {
		goto N
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = d9
	if d9 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
N:
	ea = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ea {
		goto O
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eb
	if eb != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
O:
	ec = 61
	ju = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[522])))
	aD = Fn9354(m, jv)
	a = m.M
	if aD == 0 {
		d = r
		e = ec
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l)+48)) = 0
	aw = Fn9359(m, aD, l+52, -2147483648)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ed {
		goto P
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ee
	if ee != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
P:
	if aw == 0 {
		d = r
		e = ec
		goto a
	}
	ef = 0
	eg = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[482])))
	jx = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[522])))
	jy = m.Env.PyDict_SetItem(m, jw, jx, aw)
	a = m.M
	if ef <= jy {
		goto aZ
	}
	n = 61
	o = aw
	p = ef
	q = 0
	goto c
aX:
	jn = m.Env.PyObject_SetItem(m, v, dZ, A)
	a = m.M
	d0 = jn
	goto aY
aZ:
	eh = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eh {
		goto Q
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ei
	if ei != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
Q:
	bT = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[505])))
	jA = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[518])))
	jB = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[526])))
	b = Fn9357(m, jz, jA, jB)
	a = m.M
	if b == 0 {
		d = r
		e = 64
		goto a
	}
	bU = 64
	ej = 0
	f = m.Env.PyList_New(m, ej)
	a = m.M
	if f == 0 {
		n = bU
		o = b
		p = ej
		q = 0
		goto c
	}
	jC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jD = m.G11
	ek = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[527])))
	em = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[528])))
	if jC != jD {
		goto a0
	}
	jE = m.Env.PyDict_SetItem(m, b, em, el)
	a = m.M
	en = jE
a1:
	eo = 0
	if eo <= en {
		goto a2
	}
	n = 67
	o = b
	p = eo
	q = f
	goto c
a0:
	jF = m.Env.PyObject_SetItem(m, b, em, el)
	a = m.M
	en = jF
	goto a1
a2:
	jG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jH = m.G11
	ep = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[529])))
	er = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[530])))
	if jG != jH {
		goto a3
	}
	jI = m.Env.PyDict_SetItem(m, b, er, eq)
	a = m.M
	es = jI
a4:
	et = 0
	if et <= es {
		goto a5
	}
	n = 72
	o = b
	p = et
	q = f
	goto c
a3:
	jJ = m.Env.PyObject_SetItem(m, b, er, eq)
	a = m.M
	es = jJ
	goto a4
a5:
	jK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jL = m.G11
	jM = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[531])))
	if jK != jL {
		goto a6
	}
	jN = m.G5
	jO = m.Env.PyDict_SetItem(m, b, eu, jN)
	a = m.M
	ev = jO
a7:
	ew = 0
	if ew <= ev {
		goto a8
	}
	n = 73
	o = b
	p = ew
	q = f
	goto c
a6:
	jP = m.G5
	jQ = m.Env.PyObject_SetItem(m, b, eu, jP)
	a = m.M
	ev = jQ
	goto a7
a8:
	jR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jS = m.G11
	jT = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[532])))
	if jR != jS {
		goto a9
	}
	jU = m.G5
	jV = m.Env.PyDict_SetItem(m, b, ex, jU)
	a = m.M
	ey = jV
ba:
	bV = 0
	if bV <= ey {
		goto bb
	}
	n = 74
	o = b
	p = bV
	q = f
	goto c
a9:
	jW = m.G5
	jX = m.Env.PyObject_SetItem(m, b, ex, jW)
	a = m.M
	ey = jX
	goto ba
bb:
	jY = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[522])))
	Y = Fn9354(m, jZ)
	a = m.M
	if Y == 0 {
		h = 76
		g = b
		i = bV
		j = f
		k = 0
		goto b
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j1 = m.G11
	j2 = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[533])))
	if j0 != j1 {
		goto bc
	}
	j3 = m.Env.PyDict_SetItem(m, b, ez, Y)
	a = m.M
	eA = j3
bd:
	eB = 0
	if eB <= eA {
		goto be
	}
	h = 76
	g = b
	i = Y
	j = f
	k = eB
	goto b
bc:
	j4 = m.Env.PyObject_SetItem(m, b, ez, Y)
	a = m.M
	eA = j4
	goto bd
be:
	eC = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eC {
		goto R
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eD
	if eD != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
R:
	bW = 0
	aE = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[534])))
	j6 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[518])))
	j7 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[482])))
	j8 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[535])))
	D = Fn9356(m, aE+823328, 2, j5, bW, j6, j7, j8)
	a = m.M
	if D == 0 {
		h = 78
		g = b
		i = 0
		j = f
		k = bW
		goto b
	}
	j9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	ka = m.Env.PyList_Append(m, f, D)
	a = m.M
	Z = Fn9360(m, D)
	a = m.M
	if Z == 0 {
		h = 78
		g = b
		i = D
		j = f
		k = bW
		goto b
	}
	eE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eE {
		goto S
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eF
	if eF != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
S:
	kb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kc = m.G11
	kd = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[536])))
	if kb != kc {
		goto bf
	}
	ke = m.Env.PyDict_SetItem(m, b, eG, Z)
	a = m.M
	eH = ke
bg:
	eI = 0
	if eI <= eH {
		goto bh
	}
	h = 78
	g = b
	i = eI
	j = f
	k = Z
	goto b
bf:
	kf = m.Env.PyObject_SetItem(m, b, eG, Z)
	a = m.M
	eH = kf
	goto bg
bh:
	eJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eJ {
		goto T
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eK
	if eK != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
T:
	bX = 0
	aF = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[537])))
	kh = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[518])))
	ki = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[482])))
	kj = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[538])))
	aa = Fn9356(m, aF+823344, 2, kg, bX, kh, ki, kj)
	a = m.M
	if aa == 0 {
		h = 82
		g = b
		i = bX
		j = f
		k = 0
		goto b
	}
	kk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	ab = Fn9360(m, aa)
	a = m.M
	if ab == 0 {
		h = 82
		g = b
		i = bX
		j = f
		k = aa
		goto b
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eL {
		goto U
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eM
	if eM != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
U:
	kl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	km = m.G11
	kn = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[539])))
	if kl != km {
		goto bi
	}
	ko = m.Env.PyDict_SetItem(m, b, eN, ab)
	a = m.M
	eO = ko
bj:
	eP = 0
	if eP <= eO {
		goto bk
	}
	h = 82
	g = b
	i = ab
	j = f
	k = eP
	goto b
bi:
	kp = m.Env.PyObject_SetItem(m, b, eN, ab)
	a = m.M
	eO = kp
	goto bj
bk:
	eQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eQ {
		goto V
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eR
	if eR != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
V:
	bY = 0
	aG = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[540])))
	kr = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[518])))
	ks = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[482])))
	kt = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[541])))
	E = Fn9356(m, aG+823360, bY, kq, bY, kr, ks, kt)
	a = m.M
	if E == 0 {
		h = 111
		g = b
		i = 0
		j = f
		k = bY
		goto b
	}
	ku = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	kv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kw = m.G11
	kx = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[542])))
	if kv != kw {
		goto bl
	}
	ky = m.Env.PyDict_SetItem(m, b, eS, E)
	a = m.M
	eT = ky
bm:
	eU = 0
	if eU <= eT {
		goto bn
	}
	h = 111
	g = b
	i = E
	j = f
	k = eU
	goto b
bl:
	kz = m.Env.PyObject_SetItem(m, b, eS, E)
	a = m.M
	eT = kz
	goto bm
bn:
	eV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eV {
		goto W
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eW
	if eW != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
W:
	bZ = 0
	aH = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[543])))
	kB = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[518])))
	kC = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[482])))
	kD = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[544])))
	F = Fn9356(m, aH+823376, bZ, kA, bZ, kB, kC, kD)
	a = m.M
	if F == 0 {
		h = 116
		g = b
		i = 0
		j = f
		k = bZ
		goto b
	}
	kE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	kF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kG = m.G11
	kH = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[545])))
	if kF != kG {
		goto bo
	}
	kI = m.Env.PyDict_SetItem(m, b, eX, F)
	a = m.M
	eY = kI
bp:
	eZ = 0
	if eZ <= eY {
		goto bq
	}
	h = 116
	g = b
	i = F
	j = f
	k = eZ
	goto b
bo:
	kJ = m.Env.PyObject_SetItem(m, b, eX, F)
	a = m.M
	eY = kJ
	goto bp
bq:
	e0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < e0 {
		goto X
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = e1
	if e1 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
X:
	b0 = 0
	aI = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[546])))
	kL = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[518])))
	kM = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[482])))
	kN = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[547])))
	t = Fn9356(m, aI+823392, b0, kK, b0, kL, kM, kN)
	a = m.M
	if t == 0 {
		h = 128
		g = b
		i = 0
		j = f
		k = b0
		goto b
	}
	kO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t)
	a = m.M
	b1 = 0
	kP = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[548])))
	e2 = m.Env.PyObject_CallObject(m, kQ, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+56)) = e2
	if e2 == 0 {
		h = 128
		g = b
		i = t
		j = f
		k = b1
		goto b
	}
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[521])))
	e3 = Fn9354(m, kS)
	a = m.M
	if e3 == 0 {
		h = 128
		g = b
		i = t
		j = f
		k = b1
		goto b
	}
	kT = *(*int32)(unsafe.Add(a, uint32(t)+56))
	*(*int32)(unsafe.Add(a, uint32(kT)+8)) = e3
	kU = m.G2
	*(*int32)(unsafe.Add(a, uint32(t)+72)) = kU + 5245
	kV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kW = m.G11
	kX = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[549])))
	if kV != kW {
		goto br
	}
	kY = m.Env.PyDict_SetItem(m, b, e4, t)
	a = m.M
	e5 = kY
bs:
	e6 = 0
	if e6 <= e5 {
		goto bt
	}
	h = 128
	g = b
	i = t
	j = f
	k = e6
	goto b
br:
	kZ = m.Env.PyObject_SetItem(m, b, e4, t)
	a = m.M
	e5 = kZ
	goto bs
bt:
	e7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < e7 {
		goto Y
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = e8
	if e8 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Y:
	b2 = 0
	aJ = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[550])))
	k1 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[518])))
	k2 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[482])))
	k3 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[551])))
	u = Fn9356(m, aJ+823408, b2, k0, b2, k1, k2, k3)
	a = m.M
	if u == 0 {
		h = 148
		g = b
		i = 0
		j = f
		k = b2
		goto b
	}
	k4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u)
	a = m.M
	b3 = 0
	k5 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[548])))
	e9 = m.Env.PyObject_CallObject(m, k6, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+56)) = e9
	if e9 == 0 {
		h = 148
		g = b
		i = u
		j = f
		k = b3
		goto b
	}
	k7 = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[521])))
	fa = Fn9354(m, k8)
	a = m.M
	if fa == 0 {
		h = 148
		g = b
		i = u
		j = f
		k = b3
		goto b
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(u)+56))
	*(*int32)(unsafe.Add(a, uint32(k9)+8)) = fa
	la = m.G2
	*(*int32)(unsafe.Add(a, uint32(u)+72)) = la + 5246
	lb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lc = m.G11
	ld = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[552])))
	if lb != lc {
		goto bu
	}
	le = m.Env.PyDict_SetItem(m, b, fb, u)
	a = m.M
	fc = le
bv:
	fd = 0
	if fd <= fc {
		goto bw
	}
	h = 148
	g = b
	i = u
	j = f
	k = fd
	goto b
bu:
	lf = m.Env.PyObject_SetItem(m, b, fb, u)
	a = m.M
	fc = lf
	goto bv
bw:
	fe = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fe {
		goto Z
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ff
	if ff != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Z:
	b4 = 0
	aK = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[553])))
	lh = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[518])))
	li = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[482])))
	lj = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[554])))
	G = Fn9356(m, aK+823424, b4, lg, b4, lh, li, lj)
	a = m.M
	if G == 0 {
		h = 170
		g = b
		i = 0
		j = f
		k = b4
		goto b
	}
	lk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	ll = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lm = m.G11
	ln = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[555])))
	if ll != lm {
		goto bx
	}
	lo = m.Env.PyDict_SetItem(m, b, fg, G)
	a = m.M
	fh = lo
by:
	fi = 0
	if fi <= fh {
		goto bz
	}
	h = 170
	g = b
	i = G
	j = f
	k = fi
	goto b
bx:
	lp = m.Env.PyObject_SetItem(m, b, fg, G)
	a = m.M
	fh = lp
	goto by
bz:
	fj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fj {
		goto aa
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fk
	if fk != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aa:
	b5 = 0
	aL = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[556])))
	lr = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[518])))
	ls = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[482])))
	lt = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[557])))
	H = Fn9356(m, aL+823440, b5, lq, b5, lr, ls, lt)
	a = m.M
	if H == 0 {
		h = 183
		g = b
		i = 0
		j = f
		k = b5
		goto b
	}
	lu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	lv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lw = m.G11
	lx = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[558])))
	if lv != lw {
		goto bA
	}
	ly = m.Env.PyDict_SetItem(m, b, fl, H)
	a = m.M
	fm = ly
bB:
	fn = 0
	if fn <= fm {
		goto bC
	}
	h = 183
	g = b
	i = H
	j = f
	k = fn
	goto b
bA:
	lz = m.Env.PyObject_SetItem(m, b, fl, H)
	a = m.M
	fm = lz
	goto bB
bC:
	fo = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fo {
		goto ab
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fp
	if fp != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ab:
	fq = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[505])))
	lB = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[485])))
	I = Fn9358(m, lA, lB, b)
	a = m.M
	if I == 0 {
		x = bU
		y = b
		z = f
		goto e
	}
	lC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	Fn9363(m, f, I)
	a = m.M
	fr = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fr {
		goto ac
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fs
	if fs != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ac:
	ft = 0
	fu = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[482])))
	lE = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[505])))
	lF = m.Env.PyDict_SetItem(m, lD, lE, I)
	a = m.M
	if lF < ft {
		n = bU
		o = b
		p = I
		q = ft
		goto c
	}
	fv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fv {
		goto ad
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fw
	if fw != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ad:
	fx = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fx {
		goto ae
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fy
	if fy != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ae:
	b6 = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[504])))
	lH = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[518])))
	lI = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[559])))
	c = Fn9357(m, lG, lH, lI)
	a = m.M
	if c == 0 {
		d = r
		e = 206
		goto a
	}
	fz = 209
	bb = 0
	aM = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[560])))
	lK = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[518])))
	lL = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[482])))
	lM = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[561])))
	J = Fn9356(m, aM+823456, bb, lJ, bb, lK, lL, lM)
	a = m.M
	if J == bb {
		x = fz
		y = c
		z = bb
		goto e
	}
	lN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	lO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lP = m.G11
	lQ = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[562])))
	if lO != lP {
		goto bD
	}
	lR = m.Env.PyDict_SetItem(m, c, fA, J)
	a = m.M
	fB = lR
bE:
	fC = 0
	if fB < fC {
		n = fz
		o = c
		p = J
		q = fC
		goto c
	}
	fD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fD {
		goto af
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fE
	if fE != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
af:
	fF = 212
	bc = 0
	aN = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[563])))
	lU = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[518])))
	lV = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[482])))
	lW = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[564])))
	K = Fn9356(m, aN+823472, bc, lT, bc, lU, lV, lW)
	a = m.M
	if K == bc {
		x = fF
		y = c
		z = bc
		goto e
	}
	lX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	lY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lZ = m.G11
	l1 = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[565])))
	if lY != lZ {
		goto bF
	}
	l2 = m.Env.PyDict_SetItem(m, c, fG, K)
	a = m.M
	fH = l2
bG:
	fI = 0
	if fH < fI {
		n = fF
		o = c
		p = K
		q = fI
		goto c
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fJ {
		goto ag
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fK
	if fK != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ag:
	fL = 218
	bd = 0
	aO = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[566])))
	l5 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[518])))
	l6 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[482])))
	l7 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[567])))
	B = Fn9356(m, aO+823488, bd, l4, bd, l5, l6, l7)
	a = m.M
	if B == bd {
		x = fL
		y = c
		z = bd
		goto e
	}
	l8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	l9 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[568])))
	*(*int32)(unsafe.Add(a, uint32(B)+64)) = b7
	fM = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < fM {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = fM + 1
bH:
	ma = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mb = m.G11
	mc = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[569])))
	if ma != mb {
		goto bI
	}
	md = m.Env.PyDict_SetItem(m, c, fN, B)
	a = m.M
	fO = md
bJ:
	fP = 0
	if fO < fP {
		n = fL
		o = c
		p = B
		q = fP
		goto c
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fQ {
		goto ah
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fR
	if fR != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ah:
	fS = 272
	be = 0
	aP = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[570])))
	mg = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[518])))
	mh = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[482])))
	mi = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[571])))
	L = Fn9356(m, aP+823504, be, mf, be, mg, mh, mi)
	a = m.M
	if L == be {
		x = fS
		y = c
		z = be
		goto e
	}
	mj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	mk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ml = m.G11
	mm = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[572])))
	if mk != ml {
		goto bK
	}
	mn = m.Env.PyDict_SetItem(m, c, fT, L)
	a = m.M
	fU = mn
bL:
	fV = 0
	if fU < fV {
		n = fS
		o = c
		p = L
		q = fV
		goto c
	}
	fW = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fW {
		goto ai
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fX
	if fX != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ai:
	fY = 278
	bf = 0
	aQ = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[573])))
	mq = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[518])))
	mr = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[482])))
	ms = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[574])))
	N = Fn9356(m, aQ+823520, bf, mp, bf, mq, mr, ms)
	a = m.M
	if N == bf {
		x = fY
		y = c
		z = bf
		goto e
	}
	mt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	mu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mv = m.G11
	mw = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[575])))
	if mu != mv {
		goto bM
	}
	mx = m.Env.PyDict_SetItem(m, c, fZ, N)
	a = m.M
	f0 = mx
bN:
	f1 = 0
	if f0 < f1 {
		n = fY
		o = c
		p = N
		q = f1
		goto c
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < f2 {
		goto aj
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = f3
	if f3 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aj:
	f4 = 281
	bg = 0
	aR = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[576])))
	mA = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[518])))
	mB = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[482])))
	mC = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[577])))
	O = Fn9356(m, aR+823536, bg, mz, bg, mA, mB, mC)
	a = m.M
	if O == bg {
		x = f4
		y = c
		z = bg
		goto e
	}
	mD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	mE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mF = m.G11
	mG = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[578])))
	if mE != mF {
		goto bO
	}
	mH = m.Env.PyDict_SetItem(m, c, f5, O)
	a = m.M
	f6 = mH
bP:
	f7 = 0
	if f6 < f7 {
		n = f4
		o = c
		p = O
		q = f7
		goto c
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < f8 {
		goto ak
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = f9
	if f9 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ak:
	ga = 284
	bh = 0
	aS = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[579])))
	mK = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[518])))
	mL = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[482])))
	mM = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[580])))
	P = Fn9356(m, aS+823552, bh, mJ, bh, mK, mL, mM)
	a = m.M
	if P == bh {
		x = ga
		y = c
		z = bh
		goto e
	}
	mN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	mO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mP = m.G11
	mQ = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[581])))
	if mO != mP {
		goto bQ
	}
	mR = m.Env.PyDict_SetItem(m, c, gb, P)
	a = m.M
	gc = mR
bR:
	gd = 0
	if gc < gd {
		n = ga
		o = c
		p = P
		q = gd
		goto c
	}
	ge = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ge {
		goto al
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gf
	if gf != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
al:
	gg = 296
	bi = 0
	aT = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[582])))
	mU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[518])))
	mV = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[482])))
	mW = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[583])))
	Q = Fn9356(m, aT+823568, bi, mT, bi, mU, mV, mW)
	a = m.M
	if Q == bi {
		x = gg
		y = c
		z = bi
		goto e
	}
	mX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	mY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mZ = m.G11
	m0 = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[584])))
	if mY != mZ {
		goto bS
	}
	m1 = m.Env.PyDict_SetItem(m, c, gh, Q)
	a = m.M
	gi = m1
bT:
	gj = 0
	if gi < gj {
		n = gg
		o = c
		p = Q
		q = gj
		goto c
	}
	gk = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gk {
		goto am
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gl
	if gl != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
am:
	gm = 307
	bj = 0
	aU = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[585])))
	m4 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[518])))
	m5 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[482])))
	m6 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[586])))
	R = Fn9356(m, aU+823584, bj, m3, bj, m4, m5, m6)
	a = m.M
	if R == bj {
		b8 = gm
		b9 = c
		ca = bj
		goto k
	}
	m7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	m8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m9 = m.G11
	na = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[587])))
	if m8 != m9 {
		goto bU
	}
	nb = m.Env.PyDict_SetItem(m, c, gn, R)
	a = m.M
	gp = nb
bV:
	gq = 0
	if gp < gq {
		n = gm
		o = c
		p = R
		q = gq
		goto c
	}
	gr = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gr {
		goto an
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gs
	if gs != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
an:
	gt = 206
	gu = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[504])))
	ne = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[485])))
	ac = Fn9358(m, nd, ne, c)
	a = m.M
	if ac == 0 {
		gF = gt
		gG = c
		goto u
	}
	nf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	gv = 0
	gw = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[482])))
	nh = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[504])))
	ni = m.Env.PyDict_SetItem(m, ng, nh, ac)
	a = m.M
	if ni < gv {
		n = gt
		o = c
		p = ac
		q = gv
		goto c
	}
	gx = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gx {
		goto ao
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gy
	if gy != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ao:
	gz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gz {
		goto ap
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gA
	if gA != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ap:
	ax = m.Env.PyDict_New(m)
	a = m.M
	if ax == 0 {
		goto d
	}
	gB = 0
	gC = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[482])))
	nk = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[588])))
	nl = m.Env.PyDict_SetItem(m, nj, nk, ax)
	a = m.M
	if gB <= nl {
		goto bW
	}
	n = 1
	o = ax
	p = gB
	q = 0
	goto c
bD:
	lS = m.Env.PyObject_SetItem(m, c, fA, J)
	a = m.M
	fB = lS
	goto bE
bF:
	l3 = m.Env.PyObject_SetItem(m, c, fG, K)
	a = m.M
	fH = l3
	goto bG
bI:
	me = m.Env.PyObject_SetItem(m, c, fN, B)
	a = m.M
	fO = me
	goto bJ
bK:
	mo = m.Env.PyObject_SetItem(m, c, fT, L)
	a = m.M
	fU = mo
	goto bL
bM:
	my = m.Env.PyObject_SetItem(m, c, fZ, N)
	a = m.M
	f0 = my
	goto bN
bO:
	mI = m.Env.PyObject_SetItem(m, c, f5, O)
	a = m.M
	f6 = mI
	goto bP
bQ:
	mS = m.Env.PyObject_SetItem(m, c, gb, P)
	a = m.M
	gc = mS
	goto bR
bS:
	m2 = m.Env.PyObject_SetItem(m, c, gh, Q)
	a = m.M
	gi = m2
	goto bT
bU:
	nc = m.Env.PyObject_SetItem(m, c, gn, R)
	a = m.M
	gp = nc
	goto bV
bW:
	gD = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gD {
		goto f
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gE
	if gE != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	goto f
au:
	nt = m.Env.PyErr_Occurred(m)
	a = m.M
	if nt != 0 {
		goto f
	}
	nu = m.G1
	nv = m.G3
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	m.Env.PyErr_SetString(m, nw, nu+47116)
	a = m.M
	goto f
aw:
	g1 = 0
	goto ax
}
