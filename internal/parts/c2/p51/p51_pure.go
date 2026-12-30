//go:build !arm64 && !amd64

package p51

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p50"
	"unsafe"
)

func Fn586(m *base.Module) int32 {
	a := m.M
	var g, k, n, dI, dJ, dK, o, dL, dM, dN, p, dO, dP, dQ, q, dR int32
	var dS, dT, r, dU, dV, dW, s, dX, dY, dZ, t, u, d0, d1, d2, v int32
	var d3, d4, d5, w, x, h, l, y, d6, d7, d8, z, d9, ea, eb, A int32
	var ec, ed, ee, B, ef, eg, eh, C, ei, ej, ek, D, E, el, em, en int32
	var F, eo, ep, eq, G, H, b, e, I, er, es, et, J, eu, ev, ew int32
	var K, ex, ey, ez, L, eA, eB, eC, N, eD, eE, eF, O, eG, eH, eI int32
	var P, eJ, eK, eL, Q, eM, eN, eO, R, eP, eQ, eR, S, eS, eT, eU int32
	var T, eV, eW, eX, U, eY, eZ, e0, V, e1, e2, e3, W, e4, e5, e6 int32
	var X, e7, e8, e9, Y, fa, fb, fc, Z, fd, fe, ff, aa, fg, fh, fi int32
	var ab, fj, fk, fl, ac, fm, fn, fo, ad, fp, fq, fr, ae, fs, ft, fu int32
	var af, fv, fw, fx, ag, fy, fz, fA, ah, fB, fC, fD, ai, fE, fF, fG int32
	var aj, fH, fI, fJ, ak, fK, fL, fM, al, fN, fO, fP, am, fQ, fR, fS int32
	var an, fT, fU, fV, ao, fW, fX, fY, ap, fZ, f0, f1, aq, f2, f3, f4 int32
	var ar, f5, f6, f7, as, f8, f9, ga, at, gb, gc, gd, au, ge, gf, gg int32
	var av, gh, gi, gj, aw, gk, gl, gm, ax, gn, gp, gq, ay, gr, gs, gt int32
	var az, gu, gv, gw, aA, gx, gy, gz, aB, gA, gB, gC, aC, gD, gE, gF int32
	var aD, gG, gH, gI, aE, gJ, gK, gL, aF, gM, gN, gO, aG, gP, gQ, gR int32
	var aH, gS, gT, gU, aI, gV, gW, gX, aJ, gY, gZ, g0, aK, g1, g2, g3 int32
	var aL, g4, g5, g6, aM, g7, g8, g9, aN, ha, hb, hc, aO, hd, he, hf int32
	var aP, hg, hh, hi, aQ, hj, hk, hl, aR, hm, hn, ho, aS, hp, hq, hr int32
	var aT, hs, ht, hu, aU, hv, hw, hx, aV, hy, hz, hA, aW, hB, hC, hD int32
	var aX, hE, hF, hG, aY, hH, hI, hJ, aZ, hK, hL, hM, a0, hN, hO, hP int32
	var a1, hQ, hR, hS, a2, hT, hU, hV, a3, hW, hX, hY, a4, hZ, h0, h1 int32
	var a5, h2, h3, h4, a6, h5, h6, h7, a7, h8, h9, ia, a8, ib, ic, id int32
	var a9, ie, ig, ih, ba, ii, ij, ik, bb, il, im, in, bc, io, ip, iq int32
	var bd, ir, is, it, be, iu, iv, iw, bf, ix, iy, iz, bg, iA, iB, iC int32
	var bh, iD, iE, iF, bi, iG, iH, iI, bj, iJ, iK, iL, bk, iM, iN, iO int32
	var bl, iP, iQ, iR, bm, iS, iT, iU, bn, iV, iW, iX, bo, iY, iZ, i0 int32
	var bp, i1, i2, i3, bq, i4, i5, i6, br, i7, i8, i9, bs, ja, jb, jc int32
	var bt, jd, je, jf, bu, jg, jh, ji, bv, jj, jk, jl, bw, jm, jn, jo int32
	var bx, jp, jq, jr, by, js, jt, ju, bz, jv, jw, jx, bA, jy, jz, jA int32
	var bB, jB, jC, jD, bC, jE, jF, jG, bD, jH, jI, jJ, bE, jK, jL, jM int32
	var bF, jN, jO, jP, bG, jQ, jR, jS, bH, jT, jU, jV, bI, jW, jX, jY int32
	var bJ, jZ, j0, j1, bK, j2, j3, j4, bL, j5, j6, j7, bM, j8, j9, ka int32
	var bN, kb, kc, kd, bO, ke, kf, kg, bP, kh, ki, kj, bQ, kk, kl, km int32
	var bR, kn, ko, kp, bS, kq, kr, ks, bT, kt, ku, kv, bU, kw, kx, ky int32
	var bV, kz, kA, kB, bW, kC, kD, kE, bX, kF, kG, kH, bY, kI, kJ, kK int32
	var bZ, kL, kM, kN, b0, kO, kP, kQ, b1, kR, kS, kT, b2, kU, kV, kW int32
	var b3, kX, kY, kZ, b4, k0, k1, k2, b5, k3, k4, k5, b6, k6, k7, k8 int32
	var b7, k9, la, lb, b8, lc, ld, le, b9, lf, lg, lh, ca, li, lj, lk int32
	var cb, ll, lm, ln, cc, lo, lp, lq, cd, lr, ls, lt, ce, lu, lv, lw int32
	var cf, lx, ly, lz, cg, lA, lB, lC, ch, lD, lE, lF, ci, lG, lH, lI int32
	var cj, lJ, lK, lL, ck, lM, lN, lO, cl, lP, lQ, lR, cm, lS, lT, lU int32
	var cn, lV, lW, lX, co, lY, lZ, l0, cp, l1, l2, l3, cq, l4, l5, l6 int32
	var cr, l7, l8, l9, cs, ma, mb, mc, ct, md, me, mf, cu, mg, mh, mi int32
	var cv, mj, mk, ml, cw, mm, mn, mo, cx, mp, mq, mr, cy, ms, mt, mu int32
	var cz, mv, mw, mx, cA, my, mz, mA, cB, mB, mC, mD, cC, mE, mF, mG int32
	var cD, mH, mI, mJ, cE, mK, mL, mM, cF, mN, mO, mP, cG, mQ, mR, mS int32
	var cH, mT, mU, mV, cI, mW, mX, mY, cJ, mZ, m0, m1, cK, m2, m3, m4 int32
	var cL, m5, m6, m7, cM, m8, m9, na, cN, nb, nc, nd, cO, ne, nf, ng int32
	var cP, nh, ni, nj, cQ, nk, nl, nm, cR, nn, no, np, cS, nq, nr, ns int32
	var cT, nt, nu, nv, cU, nw, nx, ny, cV, nz, nA, nB, cW, nC, nD, nE int32
	var cX, nF, nG, nH, cY, nI, nJ, nK, cZ, nL, nM, nN, c0, nO, nP, nQ int32
	var c1, nR, nS, nT, c2, nU, nV, nW, c3, nX, nY, nZ, c4, n0, n1, n2 int32
	var c5, n3, n4, n5, c6, n6, n7, n8, c7, n9, oa, ob, c8, oc, od, oe int32
	var c9, of, og, oh, da, oi, oj, ok, db, ol, om, on, dc, oo, op, oq int32
	var dd, or, os, ot, de, ou, ov, ow, df, ox, oy, oz, dg, oA, oB, oC int32
	var dh, oD, oE, oF, di, oG, oH, oI, dj, oJ, oK, oL, dk, dl, oM, oN int32
	var oO, dm, oP, oQ, oR, dn, do, f, i, dp, oS, oT, oU, dq, oV, oW int32
	var oX, dr, oY, oZ, o0, ds, o1, o2, o3, dt, o4, o5, o6, du, o7, o8 int32
	var o9, dv, pa, pb, pc, dw, dx, pd, pe, pf, dy, pg, ph, pi, dz, dA int32
	var dB, dC, dD, c, d, dE, dF, j, dG, dH int32
	g = m.Env.PyDict_New(m)
	a = m.M
	if g != 0 {
		goto g
	}
	j = 462
b:
	dG = m.G1
	Fn433(m, dG+24702, j, dG+2336)
	a = m.M
	dH = 0
h:
	return dH
g:
	k = 462
	n = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[0])))
	dJ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[1])))
	dK = m.Env.PyDict_SetItem(m, g, dI, dJ)
	a = m.M
	if dK < 0 {
		c = g
		d = k
		goto a
	}
	o = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[2])))
	dM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[3])))
	dN = m.Env.PyDict_SetItem(m, g, dL, dM)
	a = m.M
	if dN < 0 {
		c = g
		d = k
		goto a
	}
	p = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[4])))
	dP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[3])))
	dQ = m.Env.PyDict_SetItem(m, g, dO, dP)
	a = m.M
	if dQ < 0 {
		c = g
		d = k
		goto a
	}
	q = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[5])))
	dS = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[3])))
	dT = m.Env.PyDict_SetItem(m, g, dR, dS)
	a = m.M
	if dT < 0 {
		c = g
		d = k
		goto a
	}
	r = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[6])))
	dV = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[7])))
	dW = m.Env.PyDict_SetItem(m, g, dU, dV)
	a = m.M
	if dW < 0 {
		c = g
		d = k
		goto a
	}
	s = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[8])))
	dY = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[9])))
	dZ = m.Env.PyDict_SetItem(m, g, dX, dY)
	a = m.M
	if dZ < 0 {
		c = g
		d = k
		goto a
	}
	t = 461
	u = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[10])))
	d1 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[11])))
	d2 = m.Env.PyDict_SetItem(m, d0, d1, g)
	a = m.M
	if d2 < 0 {
		c = g
		d = t
		goto a
	}
	v = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[10])))
	d4 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[12])))
	d5 = m.Env.PyDict_SetItem(m, d3, d4, g)
	a = m.M
	if d5 < 0 {
		c = g
		d = t
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto c
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
c:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h != 0 {
		goto i
	}
	j = 471
	goto b
a:
	dE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dE {
		j = d
		goto b
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dF
	if dF != 0 {
		j = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = d
	goto b
i:
	l = 471
	y = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[13])))
	d7 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[14])))
	d8 = m.Env.PyDict_SetItem(m, h, d6, d7)
	a = m.M
	if d8 < 0 {
		c = h
		d = l
		goto a
	}
	z = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[15])))
	ea = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[16])))
	eb = m.Env.PyDict_SetItem(m, h, d9, ea)
	a = m.M
	if eb < 0 {
		c = h
		d = l
		goto a
	}
	A = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[17])))
	ed = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[18])))
	ee = m.Env.PyDict_SetItem(m, h, ec, ed)
	a = m.M
	if ee < 0 {
		c = h
		d = l
		goto a
	}
	B = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[19])))
	eg = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[20])))
	eh = m.Env.PyDict_SetItem(m, h, ef, eg)
	a = m.M
	if eh < 0 {
		c = h
		d = l
		goto a
	}
	C = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[21])))
	ej = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[22])))
	ek = m.Env.PyDict_SetItem(m, h, ei, ej)
	a = m.M
	if ek < 0 {
		c = h
		d = l
		goto a
	}
	D = 470
	E = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[10])))
	em = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[23])))
	en = m.Env.PyDict_SetItem(m, el, em, h)
	a = m.M
	if en < 0 {
		c = h
		d = D
		goto a
	}
	F = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[10])))
	ep = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[24])))
	eq = m.Env.PyDict_SetItem(m, eo, ep, h)
	a = m.M
	if eq < 0 {
		c = h
		d = D
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto d
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	b = m.Env.X_PyDict_NewPresized(m, int32(213))
	a = m.M
	if b == 0 {
		j = 486
		goto b
	}
	e = 486
	I = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[25])))
	es = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[26])))
	et = m.Env.PyDict_SetItem(m, b, er, es)
	a = m.M
	if et < 0 {
		c = b
		d = e
		goto a
	}
	J = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[27])))
	ev = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[26])))
	ew = m.Env.PyDict_SetItem(m, b, eu, ev)
	a = m.M
	if ew < 0 {
		c = b
		d = e
		goto a
	}
	K = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[28])))
	ey = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[29])))
	ez = m.Env.PyDict_SetItem(m, b, ex, ey)
	a = m.M
	if ez < 0 {
		c = b
		d = e
		goto a
	}
	L = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[30])))
	eB = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[31])))
	eC = m.Env.PyDict_SetItem(m, b, eA, eB)
	a = m.M
	if eC < 0 {
		c = b
		d = e
		goto a
	}
	N = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[32])))
	eE = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[33])))
	eF = m.Env.PyDict_SetItem(m, b, eD, eE)
	a = m.M
	if eF < 0 {
		c = b
		d = e
		goto a
	}
	O = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[13])))
	eH = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[34])))
	eI = m.Env.PyDict_SetItem(m, b, eG, eH)
	a = m.M
	if eI < 0 {
		c = b
		d = e
		goto a
	}
	P = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[35])))
	eK = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[36])))
	eL = m.Env.PyDict_SetItem(m, b, eJ, eK)
	a = m.M
	if eL < 0 {
		c = b
		d = e
		goto a
	}
	Q = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[37])))
	eN = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[38])))
	eO = m.Env.PyDict_SetItem(m, b, eM, eN)
	a = m.M
	if eO < 0 {
		c = b
		d = e
		goto a
	}
	R = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[39])))
	eQ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[40])))
	eR = m.Env.PyDict_SetItem(m, b, eP, eQ)
	a = m.M
	if eR < 0 {
		c = b
		d = e
		goto a
	}
	S = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[41])))
	eT = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[40])))
	eU = m.Env.PyDict_SetItem(m, b, eS, eT)
	a = m.M
	if eU < 0 {
		c = b
		d = e
		goto a
	}
	T = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[42])))
	eW = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[40])))
	eX = m.Env.PyDict_SetItem(m, b, eV, eW)
	a = m.M
	if eX < 0 {
		c = b
		d = e
		goto a
	}
	U = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[43])))
	eZ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[44])))
	e0 = m.Env.PyDict_SetItem(m, b, eY, eZ)
	a = m.M
	if e0 < 0 {
		c = b
		d = e
		goto a
	}
	V = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[45])))
	e2 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[46])))
	e3 = m.Env.PyDict_SetItem(m, b, e1, e2)
	a = m.M
	if e3 < 0 {
		c = b
		d = e
		goto a
	}
	W = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[47])))
	e5 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[48])))
	e6 = m.Env.PyDict_SetItem(m, b, e4, e5)
	a = m.M
	if e6 < 0 {
		c = b
		d = e
		goto a
	}
	X = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[49])))
	e8 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[50])))
	e9 = m.Env.PyDict_SetItem(m, b, e7, e8)
	a = m.M
	if e9 < 0 {
		c = b
		d = e
		goto a
	}
	Y = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[51])))
	fb = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[50])))
	fc = m.Env.PyDict_SetItem(m, b, fa, fb)
	a = m.M
	if fc < 0 {
		c = b
		d = e
		goto a
	}
	Z = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[52])))
	fe = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[50])))
	ff = m.Env.PyDict_SetItem(m, b, fd, fe)
	a = m.M
	if ff < 0 {
		c = b
		d = e
		goto a
	}
	aa = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[53])))
	fh = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[50])))
	fi = m.Env.PyDict_SetItem(m, b, fg, fh)
	a = m.M
	if fi < 0 {
		c = b
		d = e
		goto a
	}
	ab = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[54])))
	fk = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[50])))
	fl = m.Env.PyDict_SetItem(m, b, fj, fk)
	a = m.M
	if fl < 0 {
		c = b
		d = e
		goto a
	}
	ac = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[55])))
	fn = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[56])))
	fo = m.Env.PyDict_SetItem(m, b, fm, fn)
	a = m.M
	if fo < 0 {
		c = b
		d = e
		goto a
	}
	ad = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[57])))
	fq = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[58])))
	fr = m.Env.PyDict_SetItem(m, b, fp, fq)
	a = m.M
	if fr < 0 {
		c = b
		d = e
		goto a
	}
	ae = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[59])))
	ft = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[60])))
	fu = m.Env.PyDict_SetItem(m, b, fs, ft)
	a = m.M
	if fu < 0 {
		c = b
		d = e
		goto a
	}
	af = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[61])))
	fw = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[60])))
	fx = m.Env.PyDict_SetItem(m, b, fv, fw)
	a = m.M
	if fx < 0 {
		c = b
		d = e
		goto a
	}
	ag = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[62])))
	fz = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[63])))
	fA = m.Env.PyDict_SetItem(m, b, fy, fz)
	a = m.M
	if fA < 0 {
		c = b
		d = e
		goto a
	}
	ah = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[64])))
	fC = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[65])))
	fD = m.Env.PyDict_SetItem(m, b, fB, fC)
	a = m.M
	if fD < 0 {
		c = b
		d = e
		goto a
	}
	ai = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[66])))
	fF = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[65])))
	fG = m.Env.PyDict_SetItem(m, b, fE, fF)
	a = m.M
	if fG < 0 {
		c = b
		d = e
		goto a
	}
	aj = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[67])))
	fI = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[68])))
	fJ = m.Env.PyDict_SetItem(m, b, fH, fI)
	a = m.M
	if fJ < 0 {
		c = b
		d = e
		goto a
	}
	ak = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[69])))
	fL = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[70])))
	fM = m.Env.PyDict_SetItem(m, b, fK, fL)
	a = m.M
	if fM < 0 {
		c = b
		d = e
		goto a
	}
	al = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[71])))
	fO = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[72])))
	fP = m.Env.PyDict_SetItem(m, b, fN, fO)
	a = m.M
	if fP < 0 {
		c = b
		d = e
		goto a
	}
	am = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[73])))
	fR = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[72])))
	fS = m.Env.PyDict_SetItem(m, b, fQ, fR)
	a = m.M
	if fS < 0 {
		c = b
		d = e
		goto a
	}
	an = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[74])))
	fU = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[75])))
	fV = m.Env.PyDict_SetItem(m, b, fT, fU)
	a = m.M
	if fV < 0 {
		c = b
		d = e
		goto a
	}
	ao = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[76])))
	fX = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[77])))
	fY = m.Env.PyDict_SetItem(m, b, fW, fX)
	a = m.M
	if fY < 0 {
		c = b
		d = e
		goto a
	}
	ap = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[78])))
	f0 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[79])))
	f1 = m.Env.PyDict_SetItem(m, b, fZ, f0)
	a = m.M
	if f1 < 0 {
		c = b
		d = e
		goto a
	}
	aq = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[80])))
	f3 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[79])))
	f4 = m.Env.PyDict_SetItem(m, b, f2, f3)
	a = m.M
	if f4 < 0 {
		c = b
		d = e
		goto a
	}
	ar = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[81])))
	f6 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[82])))
	f7 = m.Env.PyDict_SetItem(m, b, f5, f6)
	a = m.M
	if f7 < 0 {
		c = b
		d = e
		goto a
	}
	as = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[83])))
	f9 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[82])))
	ga = m.Env.PyDict_SetItem(m, b, f8, f9)
	a = m.M
	if ga < 0 {
		c = b
		d = e
		goto a
	}
	at = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[84])))
	gc = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[85])))
	gd = m.Env.PyDict_SetItem(m, b, gb, gc)
	a = m.M
	if gd < 0 {
		c = b
		d = e
		goto a
	}
	au = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[86])))
	gf = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[87])))
	gg = m.Env.PyDict_SetItem(m, b, ge, gf)
	a = m.M
	if gg < 0 {
		c = b
		d = e
		goto a
	}
	av = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[88])))
	gi = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[87])))
	gj = m.Env.PyDict_SetItem(m, b, gh, gi)
	a = m.M
	if gj < 0 {
		c = b
		d = e
		goto a
	}
	aw = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[89])))
	gl = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[90])))
	gm = m.Env.PyDict_SetItem(m, b, gk, gl)
	a = m.M
	if gm < 0 {
		c = b
		d = e
		goto a
	}
	ax = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[91])))
	gp = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[92])))
	gq = m.Env.PyDict_SetItem(m, b, gn, gp)
	a = m.M
	if gq < 0 {
		c = b
		d = e
		goto a
	}
	ay = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[93])))
	gs = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[94])))
	gt = m.Env.PyDict_SetItem(m, b, gr, gs)
	a = m.M
	if gt < 0 {
		c = b
		d = e
		goto a
	}
	az = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[95])))
	gv = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[96])))
	gw = m.Env.PyDict_SetItem(m, b, gu, gv)
	a = m.M
	if gw < 0 {
		c = b
		d = e
		goto a
	}
	aA = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[97])))
	gy = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[96])))
	gz = m.Env.PyDict_SetItem(m, b, gx, gy)
	a = m.M
	if gz < 0 {
		c = b
		d = e
		goto a
	}
	aB = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[98])))
	gB = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[96])))
	gC = m.Env.PyDict_SetItem(m, b, gA, gB)
	a = m.M
	if gC < 0 {
		c = b
		d = e
		goto a
	}
	aC = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[99])))
	gE = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[96])))
	gF = m.Env.PyDict_SetItem(m, b, gD, gE)
	a = m.M
	if gF < 0 {
		c = b
		d = e
		goto a
	}
	aD = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[100])))
	gH = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[96])))
	gI = m.Env.PyDict_SetItem(m, b, gG, gH)
	a = m.M
	if gI < 0 {
		c = b
		d = e
		goto a
	}
	aE = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[101])))
	gK = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[102])))
	gL = m.Env.PyDict_SetItem(m, b, gJ, gK)
	a = m.M
	if gL < 0 {
		c = b
		d = e
		goto a
	}
	aF = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[103])))
	gN = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[104])))
	gO = m.Env.PyDict_SetItem(m, b, gM, gN)
	a = m.M
	if gO < 0 {
		c = b
		d = e
		goto a
	}
	aG = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[105])))
	gQ = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[106])))
	gR = m.Env.PyDict_SetItem(m, b, gP, gQ)
	a = m.M
	if gR < 0 {
		c = b
		d = e
		goto a
	}
	aH = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[107])))
	gT = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[108])))
	gU = m.Env.PyDict_SetItem(m, b, gS, gT)
	a = m.M
	if gU < 0 {
		c = b
		d = e
		goto a
	}
	aI = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[109])))
	gW = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[110])))
	gX = m.Env.PyDict_SetItem(m, b, gV, gW)
	a = m.M
	if gX < 0 {
		c = b
		d = e
		goto a
	}
	aJ = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[111])))
	gZ = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[112])))
	g0 = m.Env.PyDict_SetItem(m, b, gY, gZ)
	a = m.M
	if g0 < 0 {
		c = b
		d = e
		goto a
	}
	aK = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[113])))
	g2 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[114])))
	g3 = m.Env.PyDict_SetItem(m, b, g1, g2)
	a = m.M
	if g3 < 0 {
		c = b
		d = e
		goto a
	}
	aL = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[115])))
	g5 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[116])))
	g6 = m.Env.PyDict_SetItem(m, b, g4, g5)
	a = m.M
	if g6 < 0 {
		c = b
		d = e
		goto a
	}
	aM = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[117])))
	g8 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[118])))
	g9 = m.Env.PyDict_SetItem(m, b, g7, g8)
	a = m.M
	if g9 < 0 {
		c = b
		d = e
		goto a
	}
	aN = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[119])))
	hb = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[118])))
	hc = m.Env.PyDict_SetItem(m, b, ha, hb)
	a = m.M
	if hc < 0 {
		c = b
		d = e
		goto a
	}
	aO = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[120])))
	he = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[121])))
	hf = m.Env.PyDict_SetItem(m, b, hd, he)
	a = m.M
	if hf < 0 {
		c = b
		d = e
		goto a
	}
	aP = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[122])))
	hh = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[123])))
	hi = m.Env.PyDict_SetItem(m, b, hg, hh)
	a = m.M
	if hi < 0 {
		c = b
		d = e
		goto a
	}
	aQ = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[124])))
	hk = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[125])))
	hl = m.Env.PyDict_SetItem(m, b, hj, hk)
	a = m.M
	if hl < 0 {
		c = b
		d = e
		goto a
	}
	aR = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[126])))
	hn = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[127])))
	ho = m.Env.PyDict_SetItem(m, b, hm, hn)
	a = m.M
	if ho < 0 {
		c = b
		d = e
		goto a
	}
	aS = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[128])))
	hq = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[129])))
	hr = m.Env.PyDict_SetItem(m, b, hp, hq)
	a = m.M
	if hr < 0 {
		c = b
		d = e
		goto a
	}
	aT = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[130])))
	ht = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[131])))
	hu = m.Env.PyDict_SetItem(m, b, hs, ht)
	a = m.M
	if hu < 0 {
		c = b
		d = e
		goto a
	}
	aU = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[132])))
	hw = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[133])))
	hx = m.Env.PyDict_SetItem(m, b, hv, hw)
	a = m.M
	if hx < 0 {
		c = b
		d = e
		goto a
	}
	aV = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[134])))
	hz = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[135])))
	hA = m.Env.PyDict_SetItem(m, b, hy, hz)
	a = m.M
	if hA < 0 {
		c = b
		d = e
		goto a
	}
	aW = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[136])))
	hC = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[137])))
	hD = m.Env.PyDict_SetItem(m, b, hB, hC)
	a = m.M
	if hD < 0 {
		c = b
		d = e
		goto a
	}
	aX = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[138])))
	hF = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[139])))
	hG = m.Env.PyDict_SetItem(m, b, hE, hF)
	a = m.M
	if hG < 0 {
		c = b
		d = e
		goto a
	}
	aY = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[140])))
	hI = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[141])))
	hJ = m.Env.PyDict_SetItem(m, b, hH, hI)
	a = m.M
	if hJ < 0 {
		c = b
		d = e
		goto a
	}
	aZ = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[142])))
	hL = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[143])))
	hM = m.Env.PyDict_SetItem(m, b, hK, hL)
	a = m.M
	if hM < 0 {
		c = b
		d = e
		goto a
	}
	a0 = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[144])))
	hO = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[145])))
	hP = m.Env.PyDict_SetItem(m, b, hN, hO)
	a = m.M
	if hP < 0 {
		c = b
		d = e
		goto a
	}
	a1 = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[146])))
	hR = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[145])))
	hS = m.Env.PyDict_SetItem(m, b, hQ, hR)
	a = m.M
	if hS < 0 {
		c = b
		d = e
		goto a
	}
	a2 = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[147])))
	hU = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[148])))
	hV = m.Env.PyDict_SetItem(m, b, hT, hU)
	a = m.M
	if hV < 0 {
		c = b
		d = e
		goto a
	}
	a3 = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[149])))
	hX = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[150])))
	hY = m.Env.PyDict_SetItem(m, b, hW, hX)
	a = m.M
	if hY < 0 {
		c = b
		d = e
		goto a
	}
	a4 = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[151])))
	h0 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[148])))
	h1 = m.Env.PyDict_SetItem(m, b, hZ, h0)
	a = m.M
	if h1 < 0 {
		c = b
		d = e
		goto a
	}
	a5 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[152])))
	h3 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[153])))
	h4 = m.Env.PyDict_SetItem(m, b, h2, h3)
	a = m.M
	if h4 < 0 {
		c = b
		d = e
		goto a
	}
	a6 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[154])))
	h6 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[155])))
	h7 = m.Env.PyDict_SetItem(m, b, h5, h6)
	a = m.M
	if h7 < 0 {
		c = b
		d = e
		goto a
	}
	a7 = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[156])))
	h9 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[155])))
	ia = m.Env.PyDict_SetItem(m, b, h8, h9)
	a = m.M
	if ia < 0 {
		c = b
		d = e
		goto a
	}
	a8 = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[157])))
	ic = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[158])))
	id = m.Env.PyDict_SetItem(m, b, ib, ic)
	a = m.M
	if id < 0 {
		c = b
		d = e
		goto a
	}
	a9 = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[159])))
	ig = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[160])))
	ih = m.Env.PyDict_SetItem(m, b, ie, ig)
	a = m.M
	if ih < 0 {
		c = b
		d = e
		goto a
	}
	ba = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[161])))
	ij = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[162])))
	ik = m.Env.PyDict_SetItem(m, b, ii, ij)
	a = m.M
	if ik < 0 {
		c = b
		d = e
		goto a
	}
	bb = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[163])))
	im = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[164])))
	in = m.Env.PyDict_SetItem(m, b, il, im)
	a = m.M
	if in < 0 {
		c = b
		d = e
		goto a
	}
	bc = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[165])))
	ip = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[166])))
	iq = m.Env.PyDict_SetItem(m, b, io, ip)
	a = m.M
	if iq < 0 {
		c = b
		d = e
		goto a
	}
	bd = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[167])))
	is = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[168])))
	it = m.Env.PyDict_SetItem(m, b, ir, is)
	a = m.M
	if it < 0 {
		c = b
		d = e
		goto a
	}
	be = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[169])))
	iv = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[170])))
	iw = m.Env.PyDict_SetItem(m, b, iu, iv)
	a = m.M
	if iw < 0 {
		c = b
		d = e
		goto a
	}
	bf = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[171])))
	iy = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[172])))
	iz = m.Env.PyDict_SetItem(m, b, ix, iy)
	a = m.M
	if iz < 0 {
		c = b
		d = e
		goto a
	}
	bg = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[173])))
	iB = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[174])))
	iC = m.Env.PyDict_SetItem(m, b, iA, iB)
	a = m.M
	if iC < 0 {
		c = b
		d = e
		goto a
	}
	bh = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[175])))
	iE = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[176])))
	iF = m.Env.PyDict_SetItem(m, b, iD, iE)
	a = m.M
	if iF < 0 {
		c = b
		d = e
		goto a
	}
	bi = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[177])))
	iH = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[176])))
	iI = m.Env.PyDict_SetItem(m, b, iG, iH)
	a = m.M
	if iI < 0 {
		c = b
		d = e
		goto a
	}
	bj = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[178])))
	iK = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[176])))
	iL = m.Env.PyDict_SetItem(m, b, iJ, iK)
	a = m.M
	if iL < 0 {
		c = b
		d = e
		goto a
	}
	bk = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[179])))
	iN = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[180])))
	iO = m.Env.PyDict_SetItem(m, b, iM, iN)
	a = m.M
	if iO < 0 {
		c = b
		d = e
		goto a
	}
	bl = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[181])))
	iQ = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[182])))
	iR = m.Env.PyDict_SetItem(m, b, iP, iQ)
	a = m.M
	if iR < 0 {
		c = b
		d = e
		goto a
	}
	bm = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[183])))
	iT = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[184])))
	iU = m.Env.PyDict_SetItem(m, b, iS, iT)
	a = m.M
	if iU < 0 {
		c = b
		d = e
		goto a
	}
	bn = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[185])))
	iW = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[186])))
	iX = m.Env.PyDict_SetItem(m, b, iV, iW)
	a = m.M
	if iX < 0 {
		c = b
		d = e
		goto a
	}
	bo = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[187])))
	iZ = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[188])))
	i0 = m.Env.PyDict_SetItem(m, b, iY, iZ)
	a = m.M
	if i0 < 0 {
		c = b
		d = e
		goto a
	}
	bp = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[189])))
	i2 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[190])))
	i3 = m.Env.PyDict_SetItem(m, b, i1, i2)
	a = m.M
	if i3 < 0 {
		c = b
		d = e
		goto a
	}
	bq = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[191])))
	i5 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[190])))
	i6 = m.Env.PyDict_SetItem(m, b, i4, i5)
	a = m.M
	if i6 < 0 {
		c = b
		d = e
		goto a
	}
	br = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[192])))
	i8 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[190])))
	i9 = m.Env.PyDict_SetItem(m, b, i7, i8)
	a = m.M
	if i9 < 0 {
		c = b
		d = e
		goto a
	}
	bs = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[193])))
	jb = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[190])))
	jc = m.Env.PyDict_SetItem(m, b, ja, jb)
	a = m.M
	if jc < 0 {
		c = b
		d = e
		goto a
	}
	bt = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[194])))
	je = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[195])))
	jf = m.Env.PyDict_SetItem(m, b, jd, je)
	a = m.M
	if jf < 0 {
		c = b
		d = e
		goto a
	}
	bu = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[196])))
	jh = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[195])))
	ji = m.Env.PyDict_SetItem(m, b, jg, jh)
	a = m.M
	if ji < 0 {
		c = b
		d = e
		goto a
	}
	bv = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[197])))
	jk = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[198])))
	jl = m.Env.PyDict_SetItem(m, b, jj, jk)
	a = m.M
	if jl < 0 {
		c = b
		d = e
		goto a
	}
	bw = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[199])))
	jn = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[200])))
	jo = m.Env.PyDict_SetItem(m, b, jm, jn)
	a = m.M
	if jo < 0 {
		c = b
		d = e
		goto a
	}
	bx = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[201])))
	jq = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[200])))
	jr = m.Env.PyDict_SetItem(m, b, jp, jq)
	a = m.M
	if jr < 0 {
		c = b
		d = e
		goto a
	}
	by = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[202])))
	jt = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[203])))
	ju = m.Env.PyDict_SetItem(m, b, js, jt)
	a = m.M
	if ju < 0 {
		c = b
		d = e
		goto a
	}
	bz = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[204])))
	jw = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[203])))
	jx = m.Env.PyDict_SetItem(m, b, jv, jw)
	a = m.M
	if jx < 0 {
		c = b
		d = e
		goto a
	}
	bA = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[205])))
	jz = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[206])))
	jA = m.Env.PyDict_SetItem(m, b, jy, jz)
	a = m.M
	if jA < 0 {
		c = b
		d = e
		goto a
	}
	bB = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[207])))
	jC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[206])))
	jD = m.Env.PyDict_SetItem(m, b, jB, jC)
	a = m.M
	if jD < 0 {
		c = b
		d = e
		goto a
	}
	bC = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[208])))
	jF = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[206])))
	jG = m.Env.PyDict_SetItem(m, b, jE, jF)
	a = m.M
	if jG < 0 {
		c = b
		d = e
		goto a
	}
	bD = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[209])))
	jI = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[206])))
	jJ = m.Env.PyDict_SetItem(m, b, jH, jI)
	a = m.M
	if jJ < 0 {
		c = b
		d = e
		goto a
	}
	bE = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[210])))
	jL = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[211])))
	jM = m.Env.PyDict_SetItem(m, b, jK, jL)
	a = m.M
	if jM < 0 {
		c = b
		d = e
		goto a
	}
	bF = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[212])))
	jO = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[211])))
	jP = m.Env.PyDict_SetItem(m, b, jN, jO)
	a = m.M
	if jP < 0 {
		c = b
		d = e
		goto a
	}
	bG = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[213])))
	jR = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[214])))
	jS = m.Env.PyDict_SetItem(m, b, jQ, jR)
	a = m.M
	if jS < 0 {
		c = b
		d = e
		goto a
	}
	bH = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[215])))
	jU = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[216])))
	jV = m.Env.PyDict_SetItem(m, b, jT, jU)
	a = m.M
	if jV < 0 {
		c = b
		d = e
		goto a
	}
	bI = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[217])))
	jX = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[218])))
	jY = m.Env.PyDict_SetItem(m, b, jW, jX)
	a = m.M
	if jY < 0 {
		c = b
		d = e
		goto a
	}
	bJ = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[219])))
	j0 = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[220])))
	j1 = m.Env.PyDict_SetItem(m, b, jZ, j0)
	a = m.M
	if j1 < 0 {
		c = b
		d = e
		goto a
	}
	bK = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[221])))
	j3 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[220])))
	j4 = m.Env.PyDict_SetItem(m, b, j2, j3)
	a = m.M
	if j4 < 0 {
		c = b
		d = e
		goto a
	}
	bL = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[222])))
	j6 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[223])))
	j7 = m.Env.PyDict_SetItem(m, b, j5, j6)
	a = m.M
	if j7 < 0 {
		c = b
		d = e
		goto a
	}
	bM = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[224])))
	j9 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[225])))
	ka = m.Env.PyDict_SetItem(m, b, j8, j9)
	a = m.M
	if ka < 0 {
		c = b
		d = e
		goto a
	}
	bN = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[226])))
	kc = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[227])))
	kd = m.Env.PyDict_SetItem(m, b, kb, kc)
	a = m.M
	if kd < 0 {
		c = b
		d = e
		goto a
	}
	bO = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[228])))
	kf = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[227])))
	kg = m.Env.PyDict_SetItem(m, b, ke, kf)
	a = m.M
	if kg < 0 {
		c = b
		d = e
		goto a
	}
	bP = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[229])))
	ki = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[227])))
	kj = m.Env.PyDict_SetItem(m, b, kh, ki)
	a = m.M
	if kj < 0 {
		c = b
		d = e
		goto a
	}
	bQ = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[230])))
	kl = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[231])))
	km = m.Env.PyDict_SetItem(m, b, kk, kl)
	a = m.M
	if km < 0 {
		c = b
		d = e
		goto a
	}
	bR = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[232])))
	ko = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[233])))
	kp = m.Env.PyDict_SetItem(m, b, kn, ko)
	a = m.M
	if kp < 0 {
		c = b
		d = e
		goto a
	}
	bS = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[234])))
	kr = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[235])))
	ks = m.Env.PyDict_SetItem(m, b, kq, kr)
	a = m.M
	if ks < 0 {
		c = b
		d = e
		goto a
	}
	bT = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[236])))
	ku = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[237])))
	kv = m.Env.PyDict_SetItem(m, b, kt, ku)
	a = m.M
	if kv < 0 {
		c = b
		d = e
		goto a
	}
	bU = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[238])))
	kx = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[239])))
	ky = m.Env.PyDict_SetItem(m, b, kw, kx)
	a = m.M
	if ky < 0 {
		c = b
		d = e
		goto a
	}
	bV = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[240])))
	kA = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[241])))
	kB = m.Env.PyDict_SetItem(m, b, kz, kA)
	a = m.M
	if kB < 0 {
		c = b
		d = e
		goto a
	}
	bW = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[242])))
	kD = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[243])))
	kE = m.Env.PyDict_SetItem(m, b, kC, kD)
	a = m.M
	if kE < 0 {
		c = b
		d = e
		goto a
	}
	bX = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[244])))
	kG = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[245])))
	kH = m.Env.PyDict_SetItem(m, b, kF, kG)
	a = m.M
	if kH < 0 {
		c = b
		d = e
		goto a
	}
	bY = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[246])))
	kJ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[247])))
	kK = m.Env.PyDict_SetItem(m, b, kI, kJ)
	a = m.M
	if kK < 0 {
		c = b
		d = e
		goto a
	}
	bZ = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[248])))
	kM = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[249])))
	kN = m.Env.PyDict_SetItem(m, b, kL, kM)
	a = m.M
	if kN < 0 {
		c = b
		d = e
		goto a
	}
	b0 = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[250])))
	kP = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[251])))
	kQ = m.Env.PyDict_SetItem(m, b, kO, kP)
	a = m.M
	if kQ < 0 {
		c = b
		d = e
		goto a
	}
	b1 = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[252])))
	kS = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[253])))
	kT = m.Env.PyDict_SetItem(m, b, kR, kS)
	a = m.M
	if kT < 0 {
		c = b
		d = e
		goto a
	}
	b2 = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[254])))
	kV = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[255])))
	kW = m.Env.PyDict_SetItem(m, b, kU, kV)
	a = m.M
	if kW < 0 {
		c = b
		d = e
		goto a
	}
	b3 = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[256])))
	kY = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[257])))
	kZ = m.Env.PyDict_SetItem(m, b, kX, kY)
	a = m.M
	if kZ < 0 {
		c = b
		d = e
		goto a
	}
	b4 = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[258])))
	k1 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[259])))
	k2 = m.Env.PyDict_SetItem(m, b, k0, k1)
	a = m.M
	if k2 < 0 {
		c = b
		d = e
		goto a
	}
	b5 = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[260])))
	k4 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[261])))
	k5 = m.Env.PyDict_SetItem(m, b, k3, k4)
	a = m.M
	if k5 < 0 {
		c = b
		d = e
		goto a
	}
	b6 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[262])))
	k7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[263])))
	k8 = m.Env.PyDict_SetItem(m, b, k6, k7)
	a = m.M
	if k8 < 0 {
		c = b
		d = e
		goto a
	}
	b7 = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[264])))
	la = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[265])))
	lb = m.Env.PyDict_SetItem(m, b, k9, la)
	a = m.M
	if lb < 0 {
		c = b
		d = e
		goto a
	}
	b8 = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[266])))
	ld = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[267])))
	le = m.Env.PyDict_SetItem(m, b, lc, ld)
	a = m.M
	if le < 0 {
		c = b
		d = e
		goto a
	}
	b9 = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[268])))
	lg = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[269])))
	lh = m.Env.PyDict_SetItem(m, b, lf, lg)
	a = m.M
	if lh < 0 {
		c = b
		d = e
		goto a
	}
	ca = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[270])))
	lj = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[269])))
	lk = m.Env.PyDict_SetItem(m, b, li, lj)
	a = m.M
	if lk < 0 {
		c = b
		d = e
		goto a
	}
	cb = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[271])))
	lm = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[269])))
	ln = m.Env.PyDict_SetItem(m, b, ll, lm)
	a = m.M
	if ln < 0 {
		c = b
		d = e
		goto a
	}
	cc = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[272])))
	lp = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[273])))
	lq = m.Env.PyDict_SetItem(m, b, lo, lp)
	a = m.M
	if lq < 0 {
		c = b
		d = e
		goto a
	}
	cd = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[274])))
	ls = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[275])))
	lt = m.Env.PyDict_SetItem(m, b, lr, ls)
	a = m.M
	if lt < 0 {
		c = b
		d = e
		goto a
	}
	ce = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[276])))
	lv = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[277])))
	lw = m.Env.PyDict_SetItem(m, b, lu, lv)
	a = m.M
	if lw < 0 {
		c = b
		d = e
		goto a
	}
	cf = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[278])))
	ly = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[279])))
	lz = m.Env.PyDict_SetItem(m, b, lx, ly)
	a = m.M
	if lz < 0 {
		c = b
		d = e
		goto a
	}
	cg = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[280])))
	lB = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[281])))
	lC = m.Env.PyDict_SetItem(m, b, lA, lB)
	a = m.M
	if lC < 0 {
		c = b
		d = e
		goto a
	}
	ch = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[282])))
	lE = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[283])))
	lF = m.Env.PyDict_SetItem(m, b, lD, lE)
	a = m.M
	if lF < 0 {
		c = b
		d = e
		goto a
	}
	ci = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[284])))
	lH = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[285])))
	lI = m.Env.PyDict_SetItem(m, b, lG, lH)
	a = m.M
	if lI < 0 {
		c = b
		d = e
		goto a
	}
	cj = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[286])))
	lK = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[287])))
	lL = m.Env.PyDict_SetItem(m, b, lJ, lK)
	a = m.M
	if lL < 0 {
		c = b
		d = e
		goto a
	}
	ck = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[288])))
	lN = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[289])))
	lO = m.Env.PyDict_SetItem(m, b, lM, lN)
	a = m.M
	if lO < 0 {
		c = b
		d = e
		goto a
	}
	cl = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[290])))
	lQ = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[289])))
	lR = m.Env.PyDict_SetItem(m, b, lP, lQ)
	a = m.M
	if lR < 0 {
		c = b
		d = e
		goto a
	}
	cm = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[291])))
	lT = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[292])))
	lU = m.Env.PyDict_SetItem(m, b, lS, lT)
	a = m.M
	if lU < 0 {
		c = b
		d = e
		goto a
	}
	cn = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[293])))
	lW = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[294])))
	lX = m.Env.PyDict_SetItem(m, b, lV, lW)
	a = m.M
	if lX < 0 {
		c = b
		d = e
		goto a
	}
	co = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[295])))
	lZ = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[296])))
	l0 = m.Env.PyDict_SetItem(m, b, lY, lZ)
	a = m.M
	if l0 < 0 {
		c = b
		d = e
		goto a
	}
	cp = m.G1
	l1 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[297])))
	l2 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[298])))
	l3 = m.Env.PyDict_SetItem(m, b, l1, l2)
	a = m.M
	if l3 < 0 {
		c = b
		d = e
		goto a
	}
	cq = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[299])))
	l5 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[300])))
	l6 = m.Env.PyDict_SetItem(m, b, l4, l5)
	a = m.M
	if l6 < 0 {
		c = b
		d = e
		goto a
	}
	cr = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[301])))
	l8 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[302])))
	l9 = m.Env.PyDict_SetItem(m, b, l7, l8)
	a = m.M
	if l9 < 0 {
		c = b
		d = e
		goto a
	}
	cs = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[303])))
	mb = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[304])))
	mc = m.Env.PyDict_SetItem(m, b, ma, mb)
	a = m.M
	if mc < 0 {
		c = b
		d = e
		goto a
	}
	ct = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[305])))
	me = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[306])))
	mf = m.Env.PyDict_SetItem(m, b, md, me)
	a = m.M
	if mf < 0 {
		c = b
		d = e
		goto a
	}
	cu = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[307])))
	mh = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[308])))
	mi = m.Env.PyDict_SetItem(m, b, mg, mh)
	a = m.M
	if mi < 0 {
		c = b
		d = e
		goto a
	}
	cv = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[309])))
	mk = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[310])))
	ml = m.Env.PyDict_SetItem(m, b, mj, mk)
	a = m.M
	if ml < 0 {
		c = b
		d = e
		goto a
	}
	cw = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[311])))
	mn = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[312])))
	mo = m.Env.PyDict_SetItem(m, b, mm, mn)
	a = m.M
	if mo < 0 {
		c = b
		d = e
		goto a
	}
	cx = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[313])))
	mq = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[314])))
	mr = m.Env.PyDict_SetItem(m, b, mp, mq)
	a = m.M
	if mr < 0 {
		c = b
		d = e
		goto a
	}
	cy = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[315])))
	mt = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[316])))
	mu = m.Env.PyDict_SetItem(m, b, ms, mt)
	a = m.M
	if mu < 0 {
		c = b
		d = e
		goto a
	}
	cz = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[317])))
	mw = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[318])))
	mx = m.Env.PyDict_SetItem(m, b, mv, mw)
	a = m.M
	if mx < 0 {
		c = b
		d = e
		goto a
	}
	cA = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[319])))
	mz = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[318])))
	mA = m.Env.PyDict_SetItem(m, b, my, mz)
	a = m.M
	if mA < 0 {
		c = b
		d = e
		goto a
	}
	cB = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[320])))
	mC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[318])))
	mD = m.Env.PyDict_SetItem(m, b, mB, mC)
	a = m.M
	if mD < 0 {
		c = b
		d = e
		goto a
	}
	cC = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[321])))
	mF = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[318])))
	mG = m.Env.PyDict_SetItem(m, b, mE, mF)
	a = m.M
	if mG < 0 {
		c = b
		d = e
		goto a
	}
	cD = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[322])))
	mI = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[323])))
	mJ = m.Env.PyDict_SetItem(m, b, mH, mI)
	a = m.M
	if mJ < 0 {
		c = b
		d = e
		goto a
	}
	cE = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[324])))
	mL = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[325])))
	mM = m.Env.PyDict_SetItem(m, b, mK, mL)
	a = m.M
	if mM < 0 {
		c = b
		d = e
		goto a
	}
	cF = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[326])))
	mO = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[327])))
	mP = m.Env.PyDict_SetItem(m, b, mN, mO)
	a = m.M
	if mP < 0 {
		c = b
		d = e
		goto a
	}
	cG = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[328])))
	mR = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[329])))
	mS = m.Env.PyDict_SetItem(m, b, mQ, mR)
	a = m.M
	if mS < 0 {
		c = b
		d = e
		goto a
	}
	cH = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[330])))
	mU = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[331])))
	mV = m.Env.PyDict_SetItem(m, b, mT, mU)
	a = m.M
	if mV < 0 {
		c = b
		d = e
		goto a
	}
	cI = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[332])))
	mX = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[333])))
	mY = m.Env.PyDict_SetItem(m, b, mW, mX)
	a = m.M
	if mY < 0 {
		c = b
		d = e
		goto a
	}
	cJ = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[334])))
	m0 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[333])))
	m1 = m.Env.PyDict_SetItem(m, b, mZ, m0)
	a = m.M
	if m1 < 0 {
		c = b
		d = e
		goto a
	}
	cK = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[335])))
	m3 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[336])))
	m4 = m.Env.PyDict_SetItem(m, b, m2, m3)
	a = m.M
	if m4 < 0 {
		c = b
		d = e
		goto a
	}
	cL = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[337])))
	m6 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[336])))
	m7 = m.Env.PyDict_SetItem(m, b, m5, m6)
	a = m.M
	if m7 < 0 {
		c = b
		d = e
		goto a
	}
	cM = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[338])))
	m9 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[339])))
	na = m.Env.PyDict_SetItem(m, b, m8, m9)
	a = m.M
	if na < 0 {
		c = b
		d = e
		goto a
	}
	cN = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[340])))
	nc = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[341])))
	nd = m.Env.PyDict_SetItem(m, b, nb, nc)
	a = m.M
	if nd < 0 {
		c = b
		d = e
		goto a
	}
	cO = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[342])))
	nf = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[341])))
	ng = m.Env.PyDict_SetItem(m, b, ne, nf)
	a = m.M
	if ng < 0 {
		c = b
		d = e
		goto a
	}
	cP = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[343])))
	ni = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[341])))
	nj = m.Env.PyDict_SetItem(m, b, nh, ni)
	a = m.M
	if nj < 0 {
		c = b
		d = e
		goto a
	}
	cQ = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[344])))
	nl = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[341])))
	nm = m.Env.PyDict_SetItem(m, b, nk, nl)
	a = m.M
	if nm < 0 {
		c = b
		d = e
		goto a
	}
	cR = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[345])))
	no = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[341])))
	np = m.Env.PyDict_SetItem(m, b, nn, no)
	a = m.M
	if np < 0 {
		c = b
		d = e
		goto a
	}
	cS = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[346])))
	nr = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[341])))
	ns = m.Env.PyDict_SetItem(m, b, nq, nr)
	a = m.M
	if ns < 0 {
		c = b
		d = e
		goto a
	}
	cT = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[347])))
	nu = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[341])))
	nv = m.Env.PyDict_SetItem(m, b, nt, nu)
	a = m.M
	if nv < 0 {
		c = b
		d = e
		goto a
	}
	cU = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[348])))
	nx = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[349])))
	ny = m.Env.PyDict_SetItem(m, b, nw, nx)
	a = m.M
	if ny < 0 {
		c = b
		d = e
		goto a
	}
	cV = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[350])))
	nA = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[351])))
	nB = m.Env.PyDict_SetItem(m, b, nz, nA)
	a = m.M
	if nB < 0 {
		c = b
		d = e
		goto a
	}
	cW = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[352])))
	nD = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[353])))
	nE = m.Env.PyDict_SetItem(m, b, nC, nD)
	a = m.M
	if nE < 0 {
		c = b
		d = e
		goto a
	}
	cX = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[354])))
	nG = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[355])))
	nH = m.Env.PyDict_SetItem(m, b, nF, nG)
	a = m.M
	if nH < 0 {
		c = b
		d = e
		goto a
	}
	cY = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[356])))
	nJ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[357])))
	nK = m.Env.PyDict_SetItem(m, b, nI, nJ)
	a = m.M
	if nK < 0 {
		c = b
		d = e
		goto a
	}
	cZ = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[358])))
	nM = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[359])))
	nN = m.Env.PyDict_SetItem(m, b, nL, nM)
	a = m.M
	if nN < 0 {
		c = b
		d = e
		goto a
	}
	c0 = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[360])))
	nP = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[361])))
	nQ = m.Env.PyDict_SetItem(m, b, nO, nP)
	a = m.M
	if nQ < 0 {
		c = b
		d = e
		goto a
	}
	c1 = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[362])))
	nS = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[361])))
	nT = m.Env.PyDict_SetItem(m, b, nR, nS)
	a = m.M
	if nT < 0 {
		c = b
		d = e
		goto a
	}
	c2 = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[363])))
	nV = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[364])))
	nW = m.Env.PyDict_SetItem(m, b, nU, nV)
	a = m.M
	if nW < 0 {
		c = b
		d = e
		goto a
	}
	c3 = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[365])))
	nY = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[366])))
	nZ = m.Env.PyDict_SetItem(m, b, nX, nY)
	a = m.M
	if nZ < 0 {
		c = b
		d = e
		goto a
	}
	c4 = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[367])))
	n1 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[368])))
	n2 = m.Env.PyDict_SetItem(m, b, n0, n1)
	a = m.M
	if n2 < 0 {
		c = b
		d = e
		goto a
	}
	c5 = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[369])))
	n4 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[370])))
	n5 = m.Env.PyDict_SetItem(m, b, n3, n4)
	a = m.M
	if n5 < 0 {
		c = b
		d = e
		goto a
	}
	c6 = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[371])))
	n7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[372])))
	n8 = m.Env.PyDict_SetItem(m, b, n6, n7)
	a = m.M
	if n8 < 0 {
		c = b
		d = e
		goto a
	}
	c7 = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[373])))
	oa = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[374])))
	ob = m.Env.PyDict_SetItem(m, b, n9, oa)
	a = m.M
	if ob < 0 {
		c = b
		d = e
		goto a
	}
	c8 = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[375])))
	od = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[374])))
	oe = m.Env.PyDict_SetItem(m, b, oc, od)
	a = m.M
	if oe < 0 {
		c = b
		d = e
		goto a
	}
	c9 = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[376])))
	og = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[374])))
	oh = m.Env.PyDict_SetItem(m, b, of, og)
	a = m.M
	if oh < 0 {
		c = b
		d = e
		goto a
	}
	da = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[377])))
	oj = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[374])))
	ok = m.Env.PyDict_SetItem(m, b, oi, oj)
	a = m.M
	if ok < 0 {
		c = b
		d = e
		goto a
	}
	db = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[378])))
	om = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[374])))
	on = m.Env.PyDict_SetItem(m, b, ol, om)
	a = m.M
	if on < 0 {
		c = b
		d = e
		goto a
	}
	dc = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[379])))
	op = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[380])))
	oq = m.Env.PyDict_SetItem(m, b, oo, op)
	a = m.M
	if oq < 0 {
		c = b
		d = e
		goto a
	}
	dd = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[381])))
	os = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[382])))
	ot = m.Env.PyDict_SetItem(m, b, or, os)
	a = m.M
	if ot < 0 {
		c = b
		d = e
		goto a
	}
	de = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[383])))
	ov = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[382])))
	ow = m.Env.PyDict_SetItem(m, b, ou, ov)
	a = m.M
	if ow < 0 {
		c = b
		d = e
		goto a
	}
	df = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[384])))
	oy = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[385])))
	oz = m.Env.PyDict_SetItem(m, b, ox, oy)
	a = m.M
	if oz < 0 {
		c = b
		d = e
		goto a
	}
	dg = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[386])))
	oB = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[387])))
	oC = m.Env.PyDict_SetItem(m, b, oA, oB)
	a = m.M
	if oC < 0 {
		c = b
		d = e
		goto a
	}
	dh = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[388])))
	oE = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[389])))
	oF = m.Env.PyDict_SetItem(m, b, oD, oE)
	a = m.M
	if oF < 0 {
		c = b
		d = e
		goto a
	}
	di = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[390])))
	oH = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[391])))
	oI = m.Env.PyDict_SetItem(m, b, oG, oH)
	a = m.M
	if oI < 0 {
		c = b
		d = e
		goto a
	}
	dj = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[392])))
	oK = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[393])))
	oL = m.Env.PyDict_SetItem(m, b, oJ, oK)
	a = m.M
	if oL < 0 {
		c = b
		d = e
		goto a
	}
	dk = 485
	dl = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[10])))
	oN = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[394])))
	oO = m.Env.PyDict_SetItem(m, oM, oN, b)
	a = m.M
	if oO < 0 {
		c = b
		d = dk
		goto a
	}
	dm = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[10])))
	oQ = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[395])))
	oR = m.Env.PyDict_SetItem(m, oP, oQ, b)
	a = m.M
	if oR < 0 {
		c = b
		d = dk
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dn {
		goto e
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = do
	if do != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
e:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		j = 706
		goto b
	}
	i = 706
	dp = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[396])))
	oT = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[397])))
	oU = m.Env.PyDict_SetItem(m, f, oS, oT)
	a = m.M
	if oU < 0 {
		c = f
		d = i
		goto a
	}
	dq = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[398])))
	oW = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[399])))
	oX = m.Env.PyDict_SetItem(m, f, oV, oW)
	a = m.M
	if oX < 0 {
		c = f
		d = i
		goto a
	}
	dr = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[400])))
	oZ = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[399])))
	o0 = m.Env.PyDict_SetItem(m, f, oY, oZ)
	a = m.M
	if o0 < 0 {
		c = f
		d = i
		goto a
	}
	ds = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[401])))
	o2 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[402])))
	o3 = m.Env.PyDict_SetItem(m, f, o1, o2)
	a = m.M
	if o3 < 0 {
		c = f
		d = i
		goto a
	}
	dt = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[403])))
	o5 = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[402])))
	o6 = m.Env.PyDict_SetItem(m, f, o4, o5)
	a = m.M
	if o6 < 0 {
		c = f
		d = i
		goto a
	}
	du = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[404])))
	o8 = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[402])))
	o9 = m.Env.PyDict_SetItem(m, f, o7, o8)
	a = m.M
	if o9 < 0 {
		c = f
		d = i
		goto a
	}
	dv = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[405])))
	pb = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[406])))
	pc = m.Env.PyDict_SetItem(m, f, pa, pb)
	a = m.M
	if pc < 0 {
		c = f
		d = i
		goto a
	}
	dw = 705
	dx = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[10])))
	pe = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[407])))
	pf = m.Env.PyDict_SetItem(m, pd, pe, f)
	a = m.M
	if pf < 0 {
		c = f
		d = dw
		goto a
	}
	dy = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[10])))
	ph = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[408])))
	pi = m.Env.PyDict_SetItem(m, pg, ph, f)
	a = m.M
	if pi < 0 {
		c = f
		d = dw
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dz {
		goto f
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dA
	if dA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	dB = m.G5
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < dC {
		dH = dB
		goto h
	}
	dD = m.G5
	*(*int32)(unsafe.Add(a, uint32(dD))) = dC + 1
	return dD
}
func Fn824(m *base.Module, l0 int32) int32 {
	Fn818(m, l0)
	return 0
}
func Fn2226(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, iN, b, c, iO, iP, cS, iQ, iR, iS, cT, iT, b1, X, iU, cU int32
	var b2, cV, b3, cW, iV, cX, cY, cZ, iW, b4, iX, aE, c0, c1, iY, iZ int32
	var i0, b5, b6, aF, c2, aG, aH, Y, Z, i1, i2, R, c3, i3, b7, i4 int32
	var aI, c4, c5, i5, i6, i7, b8, b9, i8, c6, i9, c7, ja, jb, w, c8 int32
	var c9, jc, jd, bg, bh, da, db, dc, dd, de, aJ, df, ca, je, aK, dg int32
	var dh, cb, di, dj, H, jf, jg, jh, ji, jj, jk, aa, jl, dk, jm, dl int32
	var jn, jo, x, dm, dn, do, dp, jp, jq, bi, cc, dq, dr, ds, dt, du int32
	var an, dv, aL, jr, aM, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG int32
	var dH, dI, aN, js, jt, ju, jv, dJ, dK, ao, dL, dM, jw, jx, bj, dN int32
	var dO, dP, dQ, dR, dS, dT, cd, jy, jz, jA, jB, ab, jC, jD, ac, jE int32
	var dU, jF, dV, jG, jH, f, S, bk, dW, dX, dY, dZ, d0, jI, ce, jJ int32
	var aO, d1, d2, jK, jL, jM, d3, I, jN, d4, jO, d5, jP, jQ, u, d6 int32
	var d7, d8, jR, cf, jS, aP, d9, ea, jT, jU, jV, eb, ap, jW, jX, cg int32
	var ch, ec, ed, ee, ef, aQ, eg, aq, eh, jY, jZ, ei, ej, ek, el, em int32
	var en, eo, j0, j1, j2, bl, ci, ep, eq, er, es, et, eu, ev, aR, j3 int32
	var bm, ew, ex, cj, ey, ez, eA, eB, eC, eD, ck, eE, j4, eF, j5, j6 int32
	var j7, bn, eG, eH, cl, eI, eJ, g, h, i, j, bo, eK, eL, y, T int32
	var J, U, eM, bp, eN, eO, eP, bq, eQ, eR, eS, eT, eU, eV, eW, eX int32
	var j8, ad, V, j9, eY, ka, kb, kc, kd, ke, cm, eZ, cn, e0, kf, e1 int32
	var co, e2, kg, kh, cp, e3, cq, e4, e5, ki, cr, kj, aS, e6, e7, kk int32
	var kl, km, e8, ae, e9, kn, fa, fb, fc, ar, fd, v, ko, kp, z, fe int32
	var ff, br, kq, kr, ks, kt, fg, fh, fi, fj, as, fk, fl, fm, aT, ku int32
	var kv, kw, kx, fn, fo, fp, at, fq, ky, kz, kA, fr, bs, fs, ft, fu int32
	var fv, aU, kB, kC, kD, kE, fw, fx, fy, n, fz, fA, kF, cs, kG, aV int32
	var fB, fC, kH, kI, kJ, fD, d, fE, kK, ct, kL, aW, fF, fG, kM, kN int32
	var kO, fH, K, kP, fI, kQ, fJ, kR, kS, o, fK, fL, fM, kT, fN, kU int32
	var cu, kV, fO, kW, kX, p, af, fP, cv, kY, fQ, fR, kZ, k0, k1, k2 int32
	var k3, k4, k5, k6, k7, k8, k9, bt, la, cw, bu, fS, e, ag, cx, lb int32
	var fT, lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm, ln, aX, k, fU int32
	var fV, fW, aY, lo, lp, cy, fX, fY, fZ, f0, f1, f2, cz, lq, l, ah int32
	var f3, f4, lr, bv, bw, cA, L, cB, f5, ls, f6, f7, cC, lt, aZ, cD int32
	var f8, lu, f9, ga, lv, gb, bx, by, cE, gc, lw, gd, ge, lx, gf, ly int32
	var lz, lA, gg, gh, gi, gj, gk, gl, lB, lC, cF, cG, gm, gn, gp, gq int32
	var au, gr, gs, ai, lD, aj, gt, a0, gu, gv, gw, gx, gy, gz, gA, gB int32
	var gC, gD, bz, gE, gF, gG, gH, gI, lE, lF, gJ, bA, gK, gL, gM, gN int32
	var gO, av, bB, bC, lG, lH, bD, gP, gQ, gR, gS, gT, gU, bE, gV, gW int32
	var cH, aw, ax, bF, gX, gY, gZ, g0, g1, g2, A, B, C, D, E, F int32
	var G, g3, g4, g5, g6, g7, g8, g9, ha, a1, a2, hb, a3, a4, a5, a6 int32
	var a7, a8, ay, ak, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn int32
	var ho, hp, hq, hr, hs, N, lI, lJ, ht, hu, hv, cI, hw, a9, hx, cJ int32
	var hy, az, aA, cK, cL, hz, hA, hB, hC, bG, hD, hE, hF, hG, hH, hI int32
	var aB, bH, bI, lK, lL, bJ, hJ, hK, hL, hM, hN, hO, aC, ba, W, hP int32
	var bK, lM, bL, bM, hQ, hR, hS, hT, hU, hV, q, al, bN, hW, hX, hY int32
	var bO, hZ, h0, h1, bP, h2, h3, h4, O, cM, lN, h5, h6, h7, cN, h8 int32
	var bb, h9, cO, ia, P, Q, cP, bc, lO, lP, lQ, lR, ib, ic, am, id int32
	var ie, lS, lT, bQ, ig, ih, bd, ii, bR, ij, ik, il, im, in, io, bS int32
	var ip, iq, bT, ir, is, bU, it, iu, iv, iw, ix, bV, iy, iz, iA, iB int32
	var iC, iD, aD, bW, bX, lU, lV, bY, iE, iF, iG, iH, iI, iJ, r, s int32
	var bZ, iK, iL, be, bf, cQ, lW, iM, b0, cR int32
	_, _, _ = lH, lL, lV
	t = 0
	iN = m.G0
	b = iN - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	iO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch iO {
	case 0:
		goto bw
	case 1:
		goto bx
	default:
		cR = t
	}
ar:
	m.G0 = b + 64
	return cR
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2100(m, l0)
	a = m.M
	cR = b0
	goto ar
f:
	cQ = 0
	lW = *(*int32)(unsafe.Add(a, uint32(be)+88))
	if lW == cQ {
		b0 = cQ
		goto h
	}
	iM = m.G1
	Fn2216(m)
	a = m.M
	Fn2087(m, iM+50255, bf, iM+4378)
	a = m.M
	b0 = cQ
	goto h
b:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bZ == 0 {
		be = r
		bf = s
		goto f
	}
	iK = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < iK {
		be = r
		bf = s
		goto f
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = iL
	if iL != 0 {
		be = r
		bf = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	be = r
	bf = s
	goto f
g:
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eM
	bp = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bp == eM {
		goto q
	}
	eN = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < eN {
		goto q
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = eO
	if eO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
q:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eP
	bq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bq == eP {
		goto r
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < eQ {
		goto r
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = eR
	if eR != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
r:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eS
	if U == eS {
		goto s
	}
	eT = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eT {
		goto s
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eU
	if eU != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
s:
	if T == 0 {
		goto t
	}
	eV = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eV {
		goto t
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eW
	if eW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
t:
	eX = *(*int32)(unsafe.Add(a, uint32(y)+88))
	j8 = m.G22
	if eX == 0 {
		ba = y
		W = J
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(eX)+4))
	V = *(*int32)(unsafe.Add(a, uint32(j8)))
	if ad == V {
		goto u
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(j9)+84))
	if eY&67108864 == 0 {
		goto by
	}
	ka = Fn2228(m, ad, V)
	a = m.M
	cp = ka
as:
	if cp == 0 {
		ba = y
		W = J
		goto i
	}
u:
	e3 = m.G1
	Fn2087(m, e3+50235, J, e3+4378)
	a = m.M
	Fn2214(m, y, b+48, b+40, b+44)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	e4 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < e4 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = e4 + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cq
	e5 = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[409])))
	cr = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[410])))
	kj = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, ki, cr, kj)
	a = m.M
	if aS == 0 {
		goto bA
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < e6 {
		ae = aS
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = e6 + 1
	ae = aS
at:
	e9 = 642
	kn = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fa = m.Env.PyObject_IsInstance(m, kn, ae)
	a = m.M
	if fa != -1 {
		goto bB
	}
	fi = 0
	fj = ae
bC:
	as = 0
	a1 = fi
	a2 = fj
	hb = e9
	a3 = as
	a4 = as
	a5 = as
	a6 = as
	a7 = as
	a8 = as
bD:
	ay = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ak
	if a4 == ak {
		goto v
	}
	hc = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < hc {
		goto v
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = hd
	if hd != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
v:
	if a1 == 0 {
		goto w
	}
	he = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < he {
		goto w
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = hf
	if hf != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
w:
	if a5 == 0 {
		goto x
	}
	hg = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < hg {
		goto x
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = hh
	if hh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
x:
	if a3 == 0 {
		goto y
	}
	hi = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < hi {
		goto y
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = hj
	if hj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
y:
	if a6 == 0 {
		goto z
	}
	hk = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hk {
		goto z
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = hl
	if hl != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
z:
	if a8 == 0 {
		goto A
	}
	hm = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < hm {
		goto A
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = hn
	if hn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
A:
	if a2 == 0 {
		goto B
	}
	ho = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ho {
		goto B
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = hp
	if hp != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
B:
	if a7 == 0 {
		goto C
	}
	hq = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < hq {
		goto C
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = hr
	if hr != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
C:
	hs = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	N = *(*int32)(unsafe.Add(a, uint32(hs)))
	lI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(hs))) = lI
	if N == 0 {
		goto bE
	}
	lJ = m.G5
	if N != lJ {
		goto bF
	}
bE:
	ht = 0
	if N == ht {
		goto D
	}
	hu = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hu {
		goto D
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hv
	if hv != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
D:
	hy = 0
	az = hy
	aA = hy
	cK = ht
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aA
	Fn2214(m, ay, b+16, b+20, b+24)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hz = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < hz {
		goto au
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = hA
	if hA != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
au:
	hB = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	bG = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = cK
	if bG == hB {
		goto E
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < hD {
		goto E
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = hE
	if hE != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
E:
	if az == 0 {
		goto F
	}
	hF = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hF {
		goto F
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hG
	if hG != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
F:
	if aA == 0 {
		goto G
	}
	hH = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hH {
		goto G
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hI
	if hI != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
G:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bI == 0 {
		goto av
	}
	lK = *(*int32)(unsafe.Add(a, uint32(bI)+20))
	if lK == aB {
		goto av
	}
	lL = m.Env.PyException_SetTraceback(m, bI, aB)
	a = m.M
av:
	bJ = *(*int32)(unsafe.Add(a, uint32(ay)+88))
	*(*int32)(unsafe.Add(a, uint32(ay)+88)) = bI
	if bJ == 0 {
		goto H
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < hJ {
		goto H
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hK
	if hK != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
H:
	if bH == 0 {
		goto I
	}
	hL = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hL {
		goto I
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hM
	if hM != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
I:
	if aB == 0 {
		goto J
	}
	hN = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < hN {
		goto J
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = hO
	if hO != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
J:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC
	ba = ay
	W = hb
i:
	hP = *(*int32)(unsafe.Add(a, uint32(ba)+92))
	bK = *(*int32)(unsafe.Add(a, uint32(hP)))
	lM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(hP))) = lM
	bL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bK == 0 {
		goto K
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < hQ {
		goto K
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = hR
	if hR != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
K:
	if bM == 0 {
		goto L
	}
	hS = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hS {
		goto L
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hT
	if hT != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
L:
	if bL == 0 {
		goto M
	}
	hU = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hU {
		goto M
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hV
	if hV != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
M:
	q = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = al
	bN = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bN == al {
		goto N
	}
	hW = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hW {
		goto N
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = hX
	if hX != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
N:
	hY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hY
	bO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bO == hY {
		goto O
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hZ {
		goto O
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = h0
	if h0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
O:
	h1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h1
	bP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bP == h1 {
		goto P
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < h2 {
		goto P
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = h3
	if h3 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
P:
	h4 = *(*int32)(unsafe.Add(a, uint32(q)+92))
	O = *(*int32)(unsafe.Add(a, uint32(h4)))
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(h4))) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cM
	if O == cM {
		goto bH
	}
	lN = m.G5
	if O != lN {
		goto bI
	}
bH:
	h5 = 0
	if O == h5 {
		goto Q
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < h6 {
		goto Q
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = h7
	if h7 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Q:
	ia = 0
	P = ia
	Q = ia
	cP = h5
bJ:
	Fn2214(m, q, b+52, b+56, b+60)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	lO = m.G18
	if bc == lO {
		goto aw
	}
	lP = m.G17
	if bc == lP {
		goto aw
	}
	lQ = m.G5
	if bc != lQ {
		goto bK
	}
aw:
	lR = m.G18
	ic = base.B2i32(bc == lR)
bL:
	if ic == 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = am
	id = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < id {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = id + 1
bM:
	ie = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ie
	lS = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am
	bQ = m.Env.PyObject_VectorcallMethod(m, lT, b+4, int32(-2147483647), ie)
	a = m.M
	ig = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ig {
		goto ax
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ih
	if ih != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if bQ != 0 {
		goto bN
	}
	bd = 664
bO:
	ii = *(*int32)(unsafe.Add(a, uint32(q)+92))
	bR = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = cP
	if bR == 0 {
		goto R
	}
	ij = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ij {
		goto R
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = ik
	if ik != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
R:
	if P == 0 {
		goto S
	}
	il = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < il {
		goto S
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = im
	if im != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
S:
	if Q == 0 {
		goto T
	}
	in = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < in {
		goto T
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = io
	if io != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
T:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bS == 0 {
		goto U
	}
	ip = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ip {
		goto U
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = iq
	if iq != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
U:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bT == 0 {
		goto V
	}
	ir = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ir {
		goto V
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = is
	if is != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
V:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bU == 0 {
		r = q
		s = bd
		goto b
	}
	it = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < it {
		r = q
		s = bd
		goto b
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = iu
	if iu != 0 {
		r = q
		s = bd
		goto b
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	r = q
	s = bd
	goto b
a:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bo == 0 {
		y = g
		T = h
		J = i
		U = j
		goto g
	}
	eK = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < eK {
		y = g
		T = h
		J = i
		U = j
		goto g
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = eL
	if eL != 0 {
		y = g
		T = h
		J = i
		U = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	y = g
	T = h
	J = i
	U = j
	goto g
bP:
	dX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dX {
		goto ay
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dY
	if dY != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ay:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dZ
	d0 = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[409])))
	ce = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[412])))
	jJ = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, jI, ce, jJ)
	a = m.M
	if aO == dZ {
		goto bQ
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < d1 {
		I = aO
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = d1 + 1
	I = aO
az:
	jN = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[413])))
	jO = *(*int32)(unsafe.Add(a, uint32(I)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(jO)+72))
	if d5 == 0 {
		goto bR
	}
	jP = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, I, d4)
	a = m.M
	u = jP
bS:
	if u == 0 {
		g = l1
		h = I
		i = S
		j = f
		goto a
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d6 {
		goto aA
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d7
	if d7 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aA:
	d8 = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[409])))
	cf = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[414])))
	jS = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, jR, cf, jS)
	a = m.M
	if aP == 0 {
		goto bT
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < d9 {
		ap = aP
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = d9 + 1
	ap = aP
aB:
	jW = *(*int32)(unsafe.Add(a, uint32(u)+4))
	jX = m.G12
	if jW == jX {
		goto bU
	}
	aQ = u
	eg = cT
	aq = 0
	eh = -2147483646
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq
	jY = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = jY
	jZ = Fn2073(m, aQ, eg, eh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jZ
	if aq == 0 {
		goto W
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ei {
		goto W
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ej
	if ej != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
W:
	ek = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ek {
		goto aC
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = el
	if el != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aC:
	em = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < em {
		goto aD
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = en
	if en != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aD:
	eo = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if eo != 0 {
		goto bW
	}
	g = l1
	h = 0
	i = S
	j = f
	goto a
k:
	dW = 0
	g = l1
	h = dW
	i = bk
	j = dW
	goto a
aE:
	jE = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[415])))
	jF = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(jF)+72))
	if dV == 0 {
		goto bX
	}
	jG = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, ac, dU)
	a = m.M
	f = jG
bY:
	S = 632
	if f != 0 {
		goto bP
	}
	bk = S
	goto k
bx:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c2
	aG = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG
	if l2 != 0 {
		goto bZ
	}
	Y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Z
	Fn2058(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	Fn2058(m, Z)
	a = m.M
	Fn2058(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Z
	Fn2227(m, Y, b+24, b+20, b+16)
	a = m.M
	Fn2214(m, Y, b+36, b+32, b+28)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z
	i1 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[412])))
	R = Fn2072(m, i2)
	a = m.M
	if R != 0 {
		goto b0
	}
	cd = c2
aF:
	jy = *(*int32)(unsafe.Add(a, uint32(b)+24))
	jz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn2215(m, Y, jy, jz, jA)
	a = m.M
	jB = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn2058(m, jB)
	a = m.M
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ab
	jC = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn2058(m, jC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab
	jD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn2058(m, jD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab
	g = Y
	h = ab
	i = 636
	j = cd
	goto a
bw:
	iP = m.G5
	if l2 == iP {
		goto b1
	}
	cS = 610
	if l2 == 0 {
		r = l1
		s = cS
		goto b
	}
	iQ = m.G1
	iR = m.G15
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	m.Env.PyErr_SetString(m, iS, iQ+36494)
	a = m.M
	r = l1
	s = cS
	goto b
b1:
	cT = b + 8
	iT = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	b1 = iT
b2:
	X = *(*int32)(unsafe.Add(a, uint32(b1)))
	if X == 0 {
		goto b3
	}
	iU = m.G5
	if X != iU {
		goto b4
	}
b3:
	cU = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	if cU != 0 {
		b1 = cU
		goto b2
	}
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b2
	cX = b2
b5:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cX
	cZ = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[409])))
	b4 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[412])))
	iX = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, iW, b4, iX)
	a = m.M
	if aE == cY {
		goto b6
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < c0 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = c0 + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aE
	ac = aE
	goto aE
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	cV = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cV {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cV + 1
b8:
	b3 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b3
	cW = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < cW {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = cW + 1
b9:
	iV = m.Env.PyException_GetTraceback(m, X)
	a = m.M
	cX = iV
	goto b5
b6:
	c1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c1 == 0 {
		goto aG
	}
	iY = m.G22
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = m.Env.PyErr_GivenExceptionMatches(m, c1, iZ)
	a = m.M
	if i0 != 0 {
		goto ca
	}
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b5
	g = l1
	h = b5
	i = 632
	j = b5
	goto a
aG:
	b6 = Fn2090(m, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b6
	if b6 != 0 {
		ac = b6
		goto aE
	}
	bk = 632
	goto k
ca:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aG
aH:
	jl = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[416])))
	jm = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(jm)+72))
	if dl == 0 {
		goto cb
	}
	jn = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, aa, dk)
	a = m.M
	x = jn
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x
	dm = 636
	if x == 0 {
		bk = dm
		goto k
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dn {
		goto aI
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = do
	if do != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aI:
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dp
	jp = *(*int32)(unsafe.Add(a, uint32(x)+4))
	jq = m.G12
	if jp == jq {
		goto cd
	}
	du = b + 8
	an = dp
	dv = -2147483647
	aL = x
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an
	jr = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jr
	aM = Fn2073(m, aL, du, dv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aM
	if an == 0 {
		goto X
	}
	dw = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dw {
		goto X
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dx
	if dx != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
X:
	dy = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dy {
		goto aJ
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dz
	if dz != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aJ:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dA
	if aM != 0 {
		goto cf
	}
	g = l1
	h = 0
	i = dm
	j = dA
	goto a
b0:
	i8 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[416])))
	i9 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(i9)+72))
	if c7 == 0 {
		goto cg
	}
	ja = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, R, c6)
	a = m.M
	w = ja
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	if w != 0 {
		goto ci
	}
	cd = R
	goto aF
bZ:
	c3 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[409])))
	b7 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[412])))
	i4 = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, i3, b7, i4)
	a = m.M
	if aI == 0 {
		goto cj
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < c4 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = c4 + 1
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aI
	aa = aI
	goto aH
cj:
	c5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c5 == 0 {
		goto aK
	}
	i5 = m.G22
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = m.Env.PyErr_GivenExceptionMatches(m, c5, i6)
	a = m.M
	if i7 != 0 {
		goto cl
	}
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b8
	g = l1
	h = b8
	i = 636
	j = b8
	goto a
aK:
	b9 = Fn2090(m, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b9
	if b9 != 0 {
		aa = b9
		goto aH
	}
	bk = 636
	goto k
cl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aK
cg:
	jb = m.Env.PyObject_GetAttr(m, R, c6)
	a = m.M
	w = jb
	goto ch
ci:
	c8 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c8 {
		goto aL
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = c9
	if c9 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aL:
	jc = *(*int32)(unsafe.Add(a, uint32(w)+4))
	jd = m.G12
	if jc == jd {
		goto cm
	}
	de = b + 8
	aJ = w
	df = -2147483647
	ca = 0
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ca
	je = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = je
	aK = Fn2073(m, aJ, de, df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aK
	Fn2058(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	dg = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dg {
		goto aM
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dh
	if dh != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aM:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cb
	if aK == cb {
		cd = cb
		goto aF
	}
	di = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < di {
		goto aN
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dj
	if dj != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aN:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H
	jf = *(*int32)(unsafe.Add(a, uint32(b)+24))
	jg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jh = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn2215(m, Y, jf, jg, jh)
	a = m.M
	ji = *(*int32)(unsafe.Add(a, uint32(b)+36))
	jj = *(*int32)(unsafe.Add(a, uint32(b)+32))
	jk = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn2112(m, Y, ji, jj, jk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	g = Y
	h = H
	i = 634
	j = H
	goto a
cm:
	bg = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(w)+8))
	da = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < da {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = da + 1
co:
	db = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < db {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = db + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bh
	dc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dc {
		goto aO
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dd
	if dd != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aO:
	de = b + 4
	aJ = bh
	df = 2
	ca = bg
	goto cn
cb:
	jo = m.Env.PyObject_GetAttr(m, aa, dk)
	a = m.M
	x = jo
	goto cc
cd:
	bi = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < dq {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = dq + 1
cq:
	dr = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < dr {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = dr + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bi
	ds = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ds {
		goto aP
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dt
	if dt != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aP:
	du = b + 4
	an = cc
	dv = 2
	aL = bi
	goto ce
cf:
	dB = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dB {
		goto aQ
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dC
	if dC != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aQ:
	if aF == 0 {
		goto Y
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dD {
		goto Y
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dE
	if dE != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
Y:
	if aH == 0 {
		goto Z
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dF {
		goto Z
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dG
	if dG != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
Z:
	if aG == 0 {
		goto aa
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dH {
		goto aa
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dI
	if dI != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aa:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	js = m.G18
	if aN == js {
		goto aR
	}
	jt = m.G17
	if aN == jt {
		goto aR
	}
	ju = m.G5
	if aN != ju {
		goto cs
	}
aR:
	jv = m.G18
	dK = base.B2i32(aN == jv)
ct:
	if dK == 0 {
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dL = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dL {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dL + 1
cu:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dM
	jw = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao
	bj = m.Env.PyObject_VectorcallMethod(m, jx, b+4, int32(-2147483647), dM)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dN {
		goto aS
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dO
	if dO != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aS:
	if bj != 0 {
		goto cv
	}
	be = l1
	bf = 664
	goto f
cs:
	dJ = m.Env.PyObject_IsTrue(m, aN)
	a = m.M
	if 0 <= dJ {
		dK = dJ
		goto ct
	}
	r = l1
	s = 663
	goto b
l:
	dR = m.G5
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < dS {
		b0 = dR
		goto h
	}
	dT = m.G5
	*(*int32)(unsafe.Add(a, uint32(dT))) = dS + 1
	b0 = dT
	goto h
cv:
	dP = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dP {
		goto l
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = dQ
	if dQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	goto l
bX:
	jH = m.Env.PyObject_GetAttr(m, ac, dU)
	a = m.M
	f = jH
	goto bY
bQ:
	d2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d2 == 0 {
		goto aT
	}
	jK = m.G22
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	jM = m.Env.PyErr_GivenExceptionMatches(m, d2, jL)
	a = m.M
	if jM != 0 {
		goto cw
	}
	g = l1
	h = 0
	i = S
	j = f
	goto a
aT:
	d3 = Fn2090(m, ce)
	a = m.M
	if d3 != 0 {
		I = d3
		goto az
	}
	g = l1
	h = 0
	i = S
	j = f
	goto a
cw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aT
bR:
	jQ = m.Env.PyObject_GetAttr(m, I, d4)
	a = m.M
	u = jQ
	goto bS
aU:
	cl = 0
	eI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eI {
		g = l1
		h = cl
		i = S
		j = f
		goto a
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eJ
	if eJ != 0 {
		g = l1
		h = cl
		i = S
		j = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	g = l1
	h = cl
	i = S
	j = f
	goto a
bT:
	ea = m.Env.PyErr_Occurred(m)
	a = m.M
	if ea == 0 {
		goto cx
	}
	jT = m.G22
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	jV = m.Env.PyErr_GivenExceptionMatches(m, ea, jU)
	a = m.M
	if jV == 0 {
		goto aU
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cx:
	eb = Fn2090(m, cf)
	a = m.M
	if eb == 0 {
		goto aU
	}
	ap = eb
	goto aB
bU:
	cg = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < ec {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = ec + 1
cy:
	ed = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ed {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = ed + 1
cz:
	ee = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ee {
		goto aV
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ef
	if ef != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aV:
	aQ = cg
	eg = b + 4
	aq = ch
	eh = 3
	goto bV
bW:
	j0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j1 = m.G12
	if j0 == j1 {
		goto cA
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	et = j2
	eu = -2147483647
	ev = cT
	aR = f
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = et
	j3 = Fn2073(m, aR, ev, eu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j3
	bm = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bm == 0 {
		goto ab
	}
	ew = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ew {
		goto ab
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ex
	if ex != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	cj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ey = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ey {
		goto aW
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = ez
	if ez != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	eA = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eA {
		goto aX
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eB
	if eB != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aX:
	eC = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if eC != 0 {
		goto cC
	}
	eD = 0
	y = l1
	T = eD
	J = 632
	U = eD
	goto g
cA:
	bl = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bl
	ci = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ep {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = ep + 1
cD:
	eq = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < eq {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = eq + 1
cE:
	er = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < er {
		goto aY
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = es
	if es != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aY:
	et = bl
	eu = 2
	ev = b + 4
	aR = ci
	goto cB
cC:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = eC
	ck = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eE = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < eE {
		eF = ck
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = eE + 1
	j4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eF = j4
cF:
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = j6
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = j7
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bn == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	eG = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < eG {
		goto ac
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = eH
	if eH != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	cR = eF
	goto ar
by:
	kb = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+84))
	if -1 < kc {
		goto m
	}
	if -1 < eY {
		goto m
	}
	kd = *(*int32)(unsafe.Add(a, uint32(ad)+84))
	if kd&1073741824 == 0 {
		goto m
	}
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(V)+87)))
	if ke&64 == 0 {
		goto m
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ad)+172))
	if cm == 0 {
		goto cG
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	if eZ < 1 {
		ba = y
		W = J
		goto i
	}
	cn = cm + 16
	e0 = eZ
cH:
	kf = *(*int32)(unsafe.Add(a, uint32(cn)))
	if kf == V {
		goto u
	}
	e1 = e0 + -1
	if e1 == 0 {
		ba = y
		W = J
		goto i
	}
	cn = cn + 4
	e0 = e1
	goto cH
m:
	kh = m.Env.PyErr_GivenExceptionMatches(m, ad, V)
	a = m.M
	cp = kh
	goto as
cG:
	co = ad
cI:
	if co == 0 {
		goto cJ
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(co)+128))
	if e2 != V {
		co = e2
		goto cI
	}
	goto u
cJ:
	kg = m.G24
	cp = base.B2i32(V == kg)
	goto as
aZ:
	a1 = g3
	a2 = 0
	hb = g4
	a3 = g5
	a4 = g6
	a5 = g7
	a6 = g8
	a7 = g9
	a8 = ha
	goto bD
c:
	g3 = A
	g4 = B
	g5 = C
	g6 = D
	g7 = E
	g8 = F
	g9 = 0
	ha = G
	goto aZ
a0:
	A = gX
	B = gY
	C = gZ
	D = 0
	E = g0
	F = g1
	G = g2
	goto c
d:
	bF = 0
	gX = aw
	gY = ax
	gZ = bF
	g0 = bF
	g1 = bF
	g2 = bF
	goto a0
a1:
	aw = 0
	ax = 642
	goto d
bA:
	e7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e7 == 0 {
		goto cK
	}
	kk = m.G22
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	km = m.Env.PyErr_GivenExceptionMatches(m, e7, kl)
	a = m.M
	if km == 0 {
		goto a1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cK:
	e8 = Fn2090(m, cr)
	a = m.M
	if e8 == 0 {
		goto a1
	}
	ae = e8
	goto at
a2:
	cH = 0
	A = gV
	B = gW
	C = cH
	D = n
	E = cH
	F = cH
	G = v
	goto c
a3:
	gV = 0
	gW = 650
	goto a2
a4:
	gV = d
	gW = 651
	goto a2
e:
	gO = m.Env.PyThreadState_Get(m)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bC == 0 {
		goto a5
	}
	lG = *(*int32)(unsafe.Add(a, uint32(bC)+20))
	if lG == av {
		goto a5
	}
	lH = m.Env.PyException_SetTraceback(m, bC, av)
	a = m.M
a5:
	bD = *(*int32)(unsafe.Add(a, uint32(gO)+88))
	*(*int32)(unsafe.Add(a, uint32(gO)+88)) = bC
	if bD == 0 {
		goto ad
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gP {
		goto ad
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gQ
	if gQ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
ad:
	if bB == 0 {
		goto ae
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gR {
		goto ae
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gS
	if gS != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
ae:
	if av == 0 {
		goto af
	}
	gT = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gT {
		goto af
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gU
	if gU != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
af:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bE
	aw = bE
	ax = 660
	goto d
a6:
	fl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fl {
		goto a7
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fm
	if fm != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a7:
	if fk == 0 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ku = m.G18
	if aT == ku {
		goto a8
	}
	kv = m.G17
	if aT == kv {
		goto a8
	}
	kw = m.G5
	if aT != kw {
		goto cL
	}
a8:
	kx = m.G18
	fp = base.B2i32(aT == kx)
cM:
	if fp == 0 {
		goto n
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fq = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fq {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = fq + 1
cN:
	ky = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ky
	kz = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[417])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at
	fr = 0
	bs = m.Env.PyObject_VectorcallMethod(m, kA, b+4, int32(-2147483646), fr)
	a = m.M
	fs = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fs {
		goto a9
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ft
	if ft != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
a9:
	if bs != 0 {
		goto cO
	}
	aw = fr
	ax = 645
	goto d
bB:
	fb = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fb {
		goto ba
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fc
	if fc != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ba:
	if fa == 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fd = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fd {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = fd + 1
cP:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	ko = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	z = m.Env.PyObject_VectorcallMethod(m, kp, b+4, int32(-2147483647), v)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fe {
		goto bb
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ff
	if ff != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bb:
	if z == 0 {
		br = 0
		gX = br
		gY = e9
		gZ = br
		g0 = br
		g1 = br
		g2 = v
		goto a0
	}
	kq = m.G18
	if z == kq {
		goto bc
	}
	kr = m.G17
	if z == kr {
		goto bc
	}
	ks = m.G5
	if z != ks {
		goto cQ
	}
bc:
	kt = m.G18
	fk = base.B2i32(z == kt)
	goto a6
cQ:
	fg = 0
	fh = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if fg <= fh {
		fk = fh
		goto a6
	}
	fi = fg
	fj = z
	goto bC
cL:
	fn = 0
	fo = m.Env.PyObject_IsTrue(m, aT)
	a = m.M
	if fn <= fo {
		fp = fo
		goto cM
	}
	aw = fn
	ax = 644
	goto d
n:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	kB = m.G18
	if aU == kB {
		goto bd
	}
	kC = m.G17
	if aU == kC {
		goto bd
	}
	kD = m.G5
	if aU != kD {
		goto cR
	}
bd:
	kE = m.G18
	fy = base.B2i32(aU == kE)
cS:
	if fy == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fz = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fz {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = fz + 1
cT:
	fA = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[409])))
	cs = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[419])))
	kG = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	aV = m.Env.X_PyDict_GetItem_KnownHash(m, kF, cs, kG)
	a = m.M
	if aV == 0 {
		goto cU
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fB {
		d = aV
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = fB + 1
	d = aV
be:
	fE = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[409])))
	ct = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[420])))
	kL = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, kK, ct, kL)
	a = m.M
	if aW == 0 {
		goto cV
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fF {
		K = aW
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = fF + 1
	K = aW
bf:
	kP = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[421])))
	kQ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(kQ)+72))
	if fJ == 0 {
		goto cW
	}
	kR = m.T0[fJ].(func(*base.Module, int32, int32) int32)(m, K, fI)
	a = m.M
	o = kR
cX:
	if o != 0 {
		goto cY
	}
	fK = 0
	A = d
	B = 651
	C = fK
	D = n
	E = K
	F = fK
	G = v
	goto c
cO:
	fu = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fu {
		goto n
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fv
	if fv != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	goto n
cR:
	fw = 0
	fx = m.Env.PyObject_IsTrue(m, aU)
	a = m.M
	if fw <= fx {
		fy = fx
		goto cS
	}
	aw = fw
	ax = 648
	goto d
cU:
	fC = m.Env.PyErr_Occurred(m)
	a = m.M
	if fC == 0 {
		goto cZ
	}
	kH = m.G22
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	kJ = m.Env.PyErr_GivenExceptionMatches(m, fC, kI)
	a = m.M
	if kJ == 0 {
		goto a3
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cZ:
	fD = Fn2090(m, cs)
	a = m.M
	if fD == 0 {
		goto a3
	}
	d = fD
	goto be
cV:
	fG = m.Env.PyErr_Occurred(m)
	a = m.M
	if fG == 0 {
		goto c0
	}
	kM = m.G22
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	kO = m.Env.PyErr_GivenExceptionMatches(m, fG, kN)
	a = m.M
	if kO == 0 {
		goto a4
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c0:
	fH = Fn2090(m, ct)
	a = m.M
	if fH == 0 {
		goto a4
	}
	K = fH
	goto bf
cW:
	kS = m.Env.PyObject_GetAttr(m, K, fI)
	a = m.M
	o = kS
	goto cX
cY:
	fL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fL {
		goto bg
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fM
	if fM != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bg:
	kT = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[422])))
	kU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(kU)+4))
	kV = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(kV)+72))
	if fO == 0 {
		goto c1
	}
	kW = m.T0[fO].(func(*base.Module, int32, int32) int32)(m, cu, fN)
	a = m.M
	p = kW
c2:
	af = 652
	if p != 0 {
		goto c3
	}
	fP = 0
	A = d
	B = af
	C = o
	D = n
	E = fP
	F = fP
	G = v
	goto c
c1:
	kX = m.Env.PyObject_GetAttr(m, cu, fN)
	a = m.M
	p = kX
	goto c2
c3:
	cv = *(*int32)(unsafe.Add(a, uint32(p)+4))
	kY = m.G27
	if cv != kY {
		goto c4
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if fQ <= 1073741823 {
		goto c5
	}
	e = p
ag:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	lb = m.G27
	if cx != lb {
		goto c6
	}
	fT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fT {
		k = ag
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = fT + 1
	lc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aX = lc
ah:
	if aX != 0 {
		k = aX
		goto bh
	}
	A = d
	B = af
	C = o
	D = n
	E = 0
	F = e
	G = v
	goto c
bi:
	if 1073741823 < cw {
		e = bu
		goto ag
	}
	fS = cw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fS
	if fS != 0 {
		e = bu
		goto ag
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	e = bu
	goto ag
c4:
	kZ = m.G26
	if cv != kZ {
		goto c7
	}
	k0 = m.G26
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+44))
	k2 = m.T0[k1].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	bt = k2
bj:
	if bt != 0 {
		goto c8
	}
	A = d
	B = af
	C = o
	D = n
	E = p
	F = 0
	G = v
	goto c
c5:
	fR = fQ + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = fR
	cw = fR
	bu = p
	goto bi
c7:
	k3 = m.G10
	if cv == k3 {
		k4 = m.G10
		k5 = *(*int32)(unsafe.Add(a, uint32(k4)+44))
		k6 = m.T0[k5].(func(*base.Module, int32) int32)(m, p)
		a = m.M
		bt = k6
		goto bj
	}
	k7 = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[423])))
	k9 = m.Env.PyObject_Format(m, p, k8)
	a = m.M
	bt = k9
	goto bj
c8:
	la = *(*int32)(unsafe.Add(a, uint32(p)))
	cw = la
	bu = bt
	goto bi
bh:
	fU = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fV = *(*int32)(unsafe.Add(a, uint32(k)+16))
	fW = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[424])))
	lo = *(*int32)(unsafe.Add(a, uint32(e)+8))
	lp = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cy = 2
	fX = lo + lp + cy
	fY = 25
	fZ = 31
	f0 = 7
	f1 = fV<<(uint(fY)%32)>>(uint(fZ)%32) + int32(uint32(fV)>>(uint(cy)%32))&f0 | (fU<<(uint(fY)%32)>>(uint(fZ)%32) + int32(uint32(fU)>>(uint(cy)%32))&f0)
	f2 = 4
	if f1 < f2 {
		goto c9
	}
	cz = f2
da:
	lq = *(*int32)(unsafe.Add(a, uint32(fW+246064+cz<<2)))
	l = m.Env.PyUnicode_New(m, fX, lq)
	a = m.M
	if l == 0 {
		A = d
		B = af
		C = o
		D = n
		E = k
		F = e
		G = v
		goto c
	}
	ah = cz >> 1
	f3 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if f3&32 == 0 {
		goto db
	}
	if f3&64 != 0 {
		goto dc
	}
	f4 = 28
dd:
	bv = l + f4
de:
	bw = int32(base.Ui32(int32(2147483647)) >> (uint(ah) % 32))
	if bw < fX {
		goto o
	}
	cA = int32(1) << (uint(ah) % 32)
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if L == 0 {
		goto ai
	}
	if bw < L {
		goto o
	}
	cB = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if cB&32 == 0 {
		goto df
	}
	if cB&64 != 0 {
		goto dg
	}
	f5 = 28
dh:
	f6 = e + f5
di:
	if int32(uint32(cB)>>2)&7 != cA {
		goto dj
	}
	f7 = L << (uint(ah) % 32)
	if f7 == 0 {
		goto ai
	}
	base.MemoryCopy(m, bv, f6, f7)
ai:
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if aZ == 0 {
		bx = L
		goto bk
	}
	if bw-aZ < L {
		goto o
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aY)+16))
	if cD&32 == 0 {
		goto dk
	}
	if cD&64 != 0 {
		goto dl
	}
	f8 = 28
dm:
	f9 = aY + f8
dn:
	if int32(uint32(cD)>>2)&7 == cA {
		goto do
	}
	ga = 0
	lv = m.Env.PyUnicode_CopyCharacters(m, l, L, aY, ga, aZ)
	a = m.M
	if ga <= lv {
		goto aj
	}
ak:
	gg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gg {
		A = d
		B = af
		C = o
		D = n
		E = k
		F = e
		G = v
		goto c
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gh
	if gh != 0 {
		A = d
		B = af
		C = o
		D = n
		E = k
		F = e
		G = v
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	A = d
	B = af
	C = o
	D = n
	E = k
	F = e
	G = v
	goto c
c6:
	ld = m.G26
	if cx == ld {
		le = m.G26
		lf = *(*int32)(unsafe.Add(a, uint32(le)+44))
		lg = m.T0[lf].(func(*base.Module, int32) int32)(m, ag)
		a = m.M
		aX = lg
		goto ah
	}
	lh = m.G10
	if cx == lh {
		li = m.G10
		lj = *(*int32)(unsafe.Add(a, uint32(li)+44))
		lk = m.T0[lj].(func(*base.Module, int32) int32)(m, ag)
		a = m.M
		aX = lk
		goto ah
	}
	ll = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[423])))
	ln = m.Env.PyObject_Format(m, ag, lm)
	a = m.M
	aX = ln
	goto ah
c9:
	cz = f1
	goto da
db:
	lr = *(*int32)(unsafe.Add(a, uint32(l)+28))
	bv = lr
	goto de
dc:
	f4 = 20
	goto dd
p:
	gi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gi {
		goto bl
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gj
	if gj != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bl:
	gk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gk {
		goto bm
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gl
	if gl != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bm:
	lB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lC = m.G12
	if lB == lC {
		goto dp
	}
	au = d
	gr = -2147483648
	gs = b + 8
	ai = 0
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	lD = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[425])))
	if aj != 0 {
		goto dr
	}
	gE = au
	gF = o
	gG = ai
	gH = l
ds:
	gI = 0
	g3 = gE
	g4 = 650
	g5 = gF
	g6 = n
	g7 = gI
	g8 = gI
	g9 = gG
	ha = gH
	goto aZ
o:
	ly = m.G1
	lz = m.G34
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	m.Env.PyErr_SetString(m, lA, ly+55153)
	a = m.M
	goto ak
df:
	ls = *(*int32)(unsafe.Add(a, uint32(e)+28))
	f6 = ls
	goto di
dg:
	f5 = 20
	goto dh
dj:
	cC = 0
	lt = m.Env.PyUnicode_CopyCharacters(m, l, cC, e, cC, L)
	a = m.M
	if lt < cC {
		goto ak
	}
	goto ai
bk:
	by = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if by == 0 {
		goto p
	}
	if bw-by < bx {
		goto o
	}
	cE = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if cE&32 == 0 {
		goto dt
	}
	if cE&64 != 0 {
		goto du
	}
	gc = 28
dv:
	gd = k + gc
dw:
	if int32(uint32(cE)>>2)&7 == cA {
		goto dx
	}
	ge = 0
	lx = m.Env.PyUnicode_CopyCharacters(m, l, bx, k, ge, by)
	a = m.M
	if lx < ge {
		goto ak
	}
	goto p
dk:
	lu = *(*int32)(unsafe.Add(a, uint32(aY)+28))
	f9 = lu
	goto dn
dl:
	f8 = 20
	goto dm
aj:
	bx = aZ + L
	goto bk
do:
	gb = aZ << (uint(ah) % 32)
	if gb == 0 {
		goto aj
	}
	base.MemoryCopy(m, int32(int64(bv)+int64(L<<(uint(ah)%32))), f9, gb)
	goto aj
dt:
	lw = *(*int32)(unsafe.Add(a, uint32(k)+28))
	gd = lw
	goto dw
du:
	gc = 20
	goto dv
dx:
	gf = by << (uint(ah) % 32)
	if gf == 0 {
		goto p
	}
	base.MemoryCopy(m, int32(int64(bv)+int64(bx<<(uint(ah)%32))), gd, gf)
	goto p
dp:
	cF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	gm = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < gm {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = gm + 1
dy:
	gn = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < gn {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = gn + 1
dz:
	gp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gp {
		goto bn
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gq
	if gq != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bn:
	au = cF
	gr = 1
	gs = b + 4
	ai = cG
	goto dq
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	lE = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a0
	gJ = 0
	bA = m.Env.PyObject_VectorcallMethod(m, lF, b+4, int32(-2147483646), gJ)
	a = m.M
	Fn2058(m, n)
	a = m.M
	gK = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gK {
		goto bo
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gL
	if gL != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bo:
	if bA != 0 {
		goto dB
	}
	aw = gJ
	ax = 649
	goto d
dr:
	gt = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gt {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = gt + 1
dC:
	a0 = m.Env.PyObject_Vectorcall(m, au, gs, gr, aj)
	a = m.M
	if ai == 0 {
		goto al
	}
	gu = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gu {
		goto al
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gv
	if gv != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
al:
	gw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gw {
		goto bp
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gx
	if gx != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bp:
	gy = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gy {
		goto bq
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gz
	if gz != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bq:
	gA = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gA {
		goto br
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gB
	if gB != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
br:
	gC = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gC {
		goto bs
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gD
	if gD != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bs:
	if a0 != 0 {
		goto dA
	}
	bz = 0
	gE = bz
	gF = bz
	gG = bz
	gH = bz
	goto ds
dB:
	gM = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gM {
		goto e
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gN
	if gN != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	goto e
bF:
	cI = *(*int32)(unsafe.Add(a, uint32(N)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < hw {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = hw + 1
dD:
	a9 = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if a9 != 0 {
		goto dE
	}
	cJ = 0
bt:
	az = cI
	aA = cJ
	cK = N
	goto bG
dE:
	hx = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hx {
		cJ = a9
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = hx + 1
	cJ = a9
	goto bt
bI:
	cN = *(*int32)(unsafe.Add(a, uint32(O)+4))
	h8 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < h8 {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = h8 + 1
dF:
	bb = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if bb != 0 {
		goto dG
	}
	cO = 0
bu:
	P = cN
	Q = cO
	cP = O
	goto bJ
dG:
	h9 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < h9 {
		cO = bb
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = h9 + 1
	cO = bb
	goto bu
j:
	ix = *(*int32)(unsafe.Add(a, uint32(q)+92))
	bV = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = cP
	if bV == 0 {
		goto am
	}
	iy = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < iy {
		goto am
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = iz
	if iz != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
am:
	if P == 0 {
		goto an
	}
	iA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < iA {
		goto an
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = iB
	if iB != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
an:
	if Q == 0 {
		goto ao
	}
	iC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < iC {
		goto ao
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = iD
	if iD != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ao:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bX == 0 {
		goto bv
	}
	lU = *(*int32)(unsafe.Add(a, uint32(bX)+20))
	if lU == aD {
		goto bv
	}
	lV = m.Env.PyException_SetTraceback(m, bX, aD)
	a = m.M
bv:
	bY = *(*int32)(unsafe.Add(a, uint32(q)+88))
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = bX
	if bY == 0 {
		goto ap
	}
	iE = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < iE {
		goto ap
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = iF
	if iF != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
ap:
	if bW == 0 {
		goto aq
	}
	iG = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < iG {
		goto aq
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = iH
	if iH != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
aq:
	if aD == 0 {
		r = q
		s = W
		goto b
	}
	iI = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iI {
		r = q
		s = W
		goto b
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = iJ
	if iJ != 0 {
		r = q
		s = W
		goto b
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	r = q
	s = W
	goto b
bN:
	iv = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < iv {
		goto j
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = iw
	if iw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	goto j
bK:
	ib = m.Env.PyObject_IsTrue(m, bc)
	a = m.M
	if 0 <= ib {
		ic = ib
		goto bL
	}
	bd = 663
	goto bO
}
func Fn6030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var br, hN, b, cu, cv, bs, bt, cw, bu, cx, bv, cy, hO, hP, cz, aL int32
	var cA, aM, hQ, bw, hR, aN, cB, bx, by, cC, bz, cD, aO, cE, al, hS int32
	var cF, cG, hT, hU, hV, n, d, s, am, cH, cI, cJ, hW, bA, hX, an int32
	var cK, cL, hY, hZ, h0, cM, bB, cN, Z, h1, cO, h2, cP, h3, h4, z int32
	var bC, cQ, cR, cS, h5, h6, aP, bD, cT, cU, cV, cW, ad, cX, ao, cY int32
	var A, cZ, c0, c1, c2, c3, h7, h8, h9, ia, c4, c5, c6, c7, c8, c9 int32
	var ib, ic, da, ae, db, dc, dd, de, bE, df, id, bF, ie, ap, dg, dh int32
	var ig, ih, ii, di, H, ij, ik, aQ, bG, dj, dk, dl, dm, dn, do, aq int32
	var dp, il, aR, dq, dr, ds, dt, du, dv, dw, dx, t, f, dy, im, bH int32
	var in, ar, dz, dA, dB, io, ip, iq, bI, ir, bJ, as, dC, dD, dE, dF int32
	var dG, is, bK, it, at, dH, dI, iu, iv, iw, dJ, bL, R, ix, iy, aS int32
	var aT, dK, dL, dM, dN, dO, au, af, dP, dQ, dR, dS, dT, dU, dV, dW int32
	var iz, bM, aU, dX, c, dY, dZ, iA, bN, iB, av, d0, d1, iC, iD, iE int32
	var d2, bO, S, iF, iG, aV, bP, d3, d4, d5, d6, d7, d8, aw, ag, B int32
	var d9, ea, eb, ec, bQ, ed, iH, iI, iJ, iK, ee, ef, eg, eh, ei, ej int32
	var ek, iL, iM, el, bR, em, en, eo, ep, iN, bS, iO, ax, eq, er, iP int32
	var iQ, iR, es, I, iS, et, iT, eu, iU, iV, C, bT, ev, ew, iW, iX int32
	var aW, aX, ex, ey, ez, eA, eB, eC, ay, ah, D, eD, eE, eF, eG, eH int32
	var eI, iY, iZ, i0, i1, eJ, eK, eL, eM, eN, aY, eO, i2, i3, eP, bU int32
	var eQ, eR, eS, i4, i5, T, eT, i6, eU, i7, eV, i8, i9, J, eW, eX int32
	var ja, jb, aZ, bV, eY, eZ, e0, e1, e2, e3, az, e4, jc, jd, e5, e6 int32
	var K, je, jf, jg, jh, e7, e8, e9, fa, fb, fc, fd, ji, jj, fe, bW int32
	var ff, fg, jk, fh, fi, fj, jl, jm, L, fk, jn, jo, a0, bX, fl, fm int32
	var fn, fo, fp, fq, aA, bY, aB, fr, fs, bZ, ft, fu, e, jp, jq, b0 int32
	var fv, fw, b1, fx, fy, b2, a1, jr, js, fz, aC, fA, fB, fC, jt, ju int32
	var b3, fD, fE, fF, fG, jv, jw, N, fH, jx, jy, a2, b4, fI, fJ, fK int32
	var fL, fM, aD, b5, fN, l, fO, fP, fQ, b6, jz, jA, U, jB, jC, b7 int32
	var b8, fR, fS, fT, fU, fV, b9, aE, fW, E, fX, fY, fZ, f0, jD, jE int32
	var jF, jG, f1, f2, f3, f4, f5, f6, jH, f7, jI, f8, jJ, jK, u, V int32
	var f9, jL, jM, ai, aa, ga, ca, gb, gc, gd, ge, jN, jO, v, jP, jQ int32
	var O, jR, jS, a3, cb, gf, gg, gh, gi, aF, cc, gj, gk, aG, gl, gm int32
	var gn, gp, gq, gr, gs, aH, gt, jT, jU, cd, gu, gv, gw, ce, cf, cg int32
	var aI, P, gx, gy, gz, gA, jV, jW, jX, jY, jZ, ch, gB, gC, j0, ci int32
	var j1, j2, j3, gD, j4, j5, j6, j7, j8, aJ, gE, gF, gG, gH, gI, gJ int32
	var gK, j9, ka, kb, kc, kd, cj, gL, gM, ck, gN, gO, gP, ke, kf, W int32
	var kg, gQ, kh, gR, ki, kj, F, gS, gT, gU, kk, gV, kl, gW, km, kn int32
	var a4, ko, kp, kq, a5, cl, gX, gY, gZ, g0, aj, g1, g2, g3, kr, ab int32
	var g4, ks, kt, cm, g5, g6, g7, g8, g9, ha, hb, hc, hd, ku, kv, he int32
	var cn, hf, hg, co, cp, cq, o, p, q, r, hh, hi, hj, hk, g, h int32
	var i, j, k, a6, hl, hm, a7, a8, a9, ba, bb, hn, ho, w, x, y int32
	var G, bc, hp, hq, bd, hr, hs, ht, cr, be, bf, bg, bh, hu, hv, Q int32
	var X, Y, kw, cs, bi, ct, bj, hw, ac, ak, hx, hy, bk, hz, hA, bl int32
	var hB, hC, bm, hD, hE, hF, bn, kx, ky, kz, bo, hG, hH, bp, hI, hJ int32
	var bq, hK, hL, hM, aK int32
	var kA, kB int64
	_, _, _ = hS, hV, kz
	br = 0
	hN = m.G0
	b = hN - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	cu = m.G1
	kA = *(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[427])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[428])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kB
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == br {
		goto D
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bs < 0 {
		goto h
	}
	if bs == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto a5
	default:
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = al + 42014
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al + 27538
	hS = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto a7
	}
	cF = al + 6718
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cF
	if l2 < 2 {
		goto a9
	}
	cG = 3
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cG
	hT = m.G15
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = m.Env.PyErr_Format(m, hU, al+124398, b)
	a = m.M
f:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bp == 0 {
		goto i
	}
	hI = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < hI {
		goto i
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = hJ
	if hJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
i:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bq == 0 {
		goto j
	}
	hK = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < hK {
		goto j
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = hL
	if hL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
j:
	hM = m.G1
	Fn5680(m, hM+41963, 1144, hM+3791)
	a = m.M
	aK = 0
g:
	m.G0 = b + 128
	return aK
h:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bo == 0 {
		goto f
	}
	hG = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hG {
		goto f
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hH
	if hH != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	goto f
H:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = hF
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bn + 42014
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bn + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bn + 27538
	kx = m.G15
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	kz = m.Env.PyErr_Format(m, ky, bn+124398, b+32)
	a = m.M
	goto h
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	s = *(*int32)(unsafe.Add(a, uint32(b)+92))
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	cH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cH {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cH + 1
bb:
	cI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cI {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cI + 1
bc:
	cJ = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[429])))
	bA = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[430])))
	hX = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, hW, bA, hX)
	a = m.M
	if an == 0 {
		goto bd
	}
	cK = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cK {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cK + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = an
	Z = an
bf:
	h1 = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[431])))
	h2 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(h2)+72))
	if cP == 0 {
		goto bg
	}
	h3 = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, Z, cO)
	a = m.M
	z = h3
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = z
	bC = 1145
	if z == 0 {
		hh = s
		hi = n
		hj = bC
		goto I
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cQ {
		goto J
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cR
	if cR != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
J:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cS
	h5 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	h6 = m.G12
	if h5 == h6 {
		goto bi
	}
	ad = cS
	cX = b + 68
	ao = z
	cY = -2147483647
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	A = Fn5667(m, ao, cX, cY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = A
	if ad == 0 {
		goto k
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cZ {
		goto k
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = c0
	if c0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
k:
	c1 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c1 {
		goto K
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c2
	if c2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
K:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c3
	if A != 0 {
		goto bk
	}
	g = 0
	h = s
	i = c3
	j = n
	k = bC
a:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a6 == 0 {
		goto l
	}
	hl = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hl {
		goto l
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = hm
	if hm != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
l:
	if i == 0 {
		w = g
		x = h
		y = j
		G = k
		goto c
	}
	a7 = g
	a8 = h
	a9 = i
	ba = j
	bb = k
bl:
	hn = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hn {
		w = a7
		x = a8
		y = ba
		G = bb
		goto c
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ho
	if ho != 0 {
		w = a7
		x = a8
		y = ba
		G = bb
		goto c
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	w = a7
	x = a8
	y = ba
	G = bb
c:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bc == 0 {
		goto m
	}
	hp = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hp {
		goto m
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = hq
	if hq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
m:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bd == 0 {
		goto n
	}
	hr = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < hr {
		goto n
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = hs
	if hs != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
n:
	ht = m.G1
	Fn5680(m, ht+41963, G, ht+3791)
	a = m.M
	cr = 0
	if w == cr {
		Q = x
		X = cr
		Y = y
		goto d
	}
	be = w
	bf = x
	bg = cr
	bh = y
bm:
	hu = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < hu {
		Q = bf
		X = bg
		Y = bh
		goto d
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = hv
	if hv != 0 {
		Q = bf
		X = bg
		Y = bh
		goto d
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	Q = bf
	X = bg
	Y = bh
d:
	kw = *(*int32)(unsafe.Add(a, uint32(Q)))
	cs = Q
	bi = X
	ct = kw
	bj = Y
bn:
	if 1073741823 < ct {
		ac = bi
		ak = bj
		goto o
	}
	hw = ct + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = hw
	if hw != 0 {
		ac = bi
		ak = bj
		goto o
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
	ac = bi
	ak = bj
o:
	hx = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hx {
		goto L
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hy
	if hy != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
L:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bk == 0 {
		goto p
	}
	hz = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hz {
		goto p
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = hA
	if hA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
p:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bl == 0 {
		goto q
	}
	hB = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hB {
		goto q
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = hC
	if hC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
q:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bm == 0 {
		aK = ac
		goto g
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < hD {
		aK = ac
		goto g
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = hE
	if hE != 0 {
		aK = ac
		goto g
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	aK = ac
	goto g
D:
	switch l2 + -2 {
	case 0:
		bx = br
		goto M
	case 1:
		goto bo
	default:
		goto a6
	}
E:
	hO = m.G1
	hP = Fn5882(m, l3, l1+l2<<2, b+64, b+88, l2, bs, hO+42014)
	a = m.M
	if hP < 0 {
		goto h
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cz != 0 {
		aM = cz
		goto bp
	}
	aL = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cA {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cA + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aL
	aM = aL
bp:
	if 1 < uint32(l2) {
		n = aM
		goto e
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(b+88+l2<<2)))
	if hQ == 0 {
		hF = l2
		goto H
	}
	bw = l2 + 1
	if bw == 2 {
		n = aM
		goto e
	}
	hR = *(*int32)(unsafe.Add(a, uint32(b+88+bw<<2)))
	if hR == 0 {
		hF = bw
		goto H
	}
	n = aM
	goto e
F:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	cy = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cy {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cy + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bv
	goto E
G:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cx {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cx + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bu
	goto F
a5:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cw {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cw + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bt
	goto G
M:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cC {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cC + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	cD = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cD {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cD + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bz
	if bx != 0 {
		n = bx
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cE {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cE + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aO
	n = aO
	goto e
bo:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cB {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cB + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aN
	bx = aN
	goto M
a7:
	cF = al + 7192
	goto a8
a9:
	cG = 2
	goto ba
bd:
	cL = m.Env.PyErr_Occurred(m)
	a = m.M
	if cL == 0 {
		goto N
	}
	hY = m.G22
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = m.Env.PyErr_GivenExceptionMatches(m, cL, hZ)
	a = m.M
	if h0 != 0 {
		goto by
	}
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cM
	cN = cM
bz:
	g = 0
	h = s
	i = cN
	j = n
	k = 1145
	goto a
N:
	bB = Fn5683(m, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bB
	if bB != 0 {
		Z = bB
		goto bf
	}
	cN = 0
	goto bz
by:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
bg:
	h4 = m.Env.PyObject_GetAttr(m, Z, cO)
	a = m.M
	z = h4
	goto bh
I:
	hk = 0
	g = hk
	h = hh
	i = hk
	j = hi
	k = hj
	goto a
bi:
	aP = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cT {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cT + 1
bA:
	cU = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cU {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cU + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aP
	cV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cV {
		goto O
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cW
	if cW != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
O:
	ad = bD
	cX = b + 64
	ao = aP
	cY = 2
	goto bj
bk:
	h7 = m.G18
	if A == h7 {
		goto P
	}
	h8 = m.G17
	if A == h8 {
		goto P
	}
	h9 = m.G5
	if A != h9 {
		goto bC
	}
P:
	ia = m.G18
	c6 = base.B2i32(A == ia)
bD:
	c7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c7 {
		goto Q
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c8
	if c8 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if c6 != 0 {
		goto bE
	}
	t = n
	f = s
bF:
	dy = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[429])))
	bH = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[434])))
	in = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, im, bH, in)
	a = m.M
	if ar == 0 {
		goto bG
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ar)))
	if dz < 1073741824 {
		goto bH
	}
	if t != ar {
		goto r
	}
R:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dF
	dG = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[429])))
	bK = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[433])))
	it = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, is, bK, it)
	a = m.M
	if at == dF {
		goto bI
	}
	dH = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dH {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = dH + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = at
	R = at
bK:
	ix = *(*int32)(unsafe.Add(a, uint32(R)+4))
	iy = m.G12
	if ix == iy {
		goto bL
	}
	dO = -2147483647
	au = R
	af = 0
	dP = b + 68
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	dQ = Fn5667(m, au, dP, dO)
	a = m.M
	if af == 0 {
		goto s
	}
	dR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dR {
		goto s
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dS
	if dS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
s:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dU {
		goto S
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dV
	if dV != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
S:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dW
	if dQ == dW {
		cq = dT
		goto t
	}
	iz = *(*int32)(unsafe.Add(a, uint32(t)))
	bM = iz
	aU = dQ
bN:
	if 1073741823 < bM {
		c = aU
		goto u
	}
	dX = bM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dX
	if dX != 0 {
		c = aU
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	c = aU
u:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dY
	dZ = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[429])))
	bN = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[435])))
	iB = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, iA, bN, iB)
	a = m.M
	if av == dY {
		goto bO
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < d0 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = d0 + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = av
	S = av
bQ:
	iF = *(*int32)(unsafe.Add(a, uint32(S)+4))
	iG = m.G12
	if iF == iG {
		goto bR
	}
	d7 = -2147483647
	d8 = b + 68
	aw = S
	ag = 0
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	B = Fn5667(m, aw, d8, d7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = B
	if ag == 0 {
		goto v
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < d9 {
		goto v
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ea
	if ea != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
v:
	eb = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eb {
		goto T
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ec
	if ec != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
T:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bQ
	ed = 1153
	if B == bQ {
		o = bQ
		p = c
		q = ed
		r = f
		goto b
	}
	iH = m.G18
	if B == iH {
		goto U
	}
	iI = m.G17
	if B == iI {
		goto U
	}
	iJ = m.G5
	if B != iJ {
		goto bT
	}
U:
	iK = m.G18
	eg = base.B2i32(B == iK)
bU:
	eh = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eh {
		goto V
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ei
	if ei != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
V:
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ej
	if eg == ej {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	ek = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ek {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ek + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	iL = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[436])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	el = 0
	bR = m.Env.PyObject_VectorcallMethod(m, iM, b+64, int32(-2147483646), el)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bR
	em = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < em {
		goto W
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = en
	if en != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if bR != 0 {
		goto bX
	}
	o = el
	p = c
	q = 1154
	r = f
b:
	g = 0
	h = r
	i = o
	j = p
	k = q
	goto a
bC:
	c4 = 0
	c5 = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if c4 <= c5 {
		c6 = c5
		goto bD
	}
	g = 0
	h = s
	i = c4
	j = n
	k = bC
	goto a
X:
	o = 0
	p = n
	q = 1149
	r = ae
	goto b
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	c9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c9 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c9 + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	da = 0
	ae = m.Env.PyObject_VectorcallMethod(m, ic, b+64, int32(-2147483646), da)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ae
	db = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < db {
		goto Y
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dc
	if dc != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if ae == 0 {
		g = 0
		h = s
		i = da
		j = n
		k = 1146
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dd {
		goto Z
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = de
	if de != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Z:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bE
	df = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[429])))
	bF = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[433])))
	ie = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, id, bF, ie)
	a = m.M
	if ap == bE {
		goto bZ
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dg {
		H = ap
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dg + 1
	H = ap
aa:
	ij = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ik = m.G12
	if ij == ik {
		goto b0
	}
	dn = -2147483647
	do = 0
	aq = H
	dp = b + 68
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = do
	il = Fn5667(m, aq, dp, dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = il
	aR = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aR == 0 {
		goto w
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dq {
		goto w
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dr
	if dr != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
w:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dt {
		goto ab
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = du
	if du != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ab:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dv != 0 {
		goto b2
	}
	w = ds
	x = ae
	y = n
	G = 1149
	goto c
bZ:
	dh = m.Env.PyErr_Occurred(m)
	a = m.M
	if dh == 0 {
		goto b3
	}
	ig = m.G22
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = m.Env.PyErr_GivenExceptionMatches(m, dh, ih)
	a = m.M
	if ii == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b3:
	di = Fn5683(m, bF)
	a = m.M
	if di == 0 {
		goto X
	}
	H = di
	goto aa
b0:
	aQ = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aQ
	bG = *(*int32)(unsafe.Add(a, uint32(H)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dj {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dj + 1
b4:
	dk = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dk {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = dk + 1
b5:
	dl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dl {
		goto ac
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dm
	if dm != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ac:
	dn = 2
	do = aQ
	aq = bG
	dp = b + 64
	goto b1
b2:
	dw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dw {
		goto ad
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dx
	if dx != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	t = dv
	f = ae
	goto bF
t:
	g = 0
	h = f
	i = cq
	j = t
	k = 1151
	goto a
x:
	cq = 0
	goto t
r:
	dD = *(*int32)(unsafe.Add(a, uint32(t)))
	if dD <= 1073741823 {
		goto b6
	}
	c = t
	goto u
ae:
	if 1073741823 < bJ {
		goto af
	}
	dC = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dC
	if dC != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	if t == as {
		goto R
	}
	goto r
bG:
	dB = m.Env.PyErr_Occurred(m)
	a = m.M
	if dB == 0 {
		goto b7
	}
	io = m.G22
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = m.Env.PyErr_GivenExceptionMatches(m, dB, ip)
	a = m.M
	if iq == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b7:
	bI = Fn5683(m, bH)
	a = m.M
	if bI == 0 {
		goto x
	}
	ir = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = ir
	as = bI
	goto ae
bH:
	dA = dz + 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dA
	bJ = dA
	as = ar
	goto ae
af:
	if t == as {
		goto R
	}
	goto r
b6:
	dE = dD + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = dE
	bM = dE
	aU = t
	goto bN
bI:
	dI = m.Env.PyErr_Occurred(m)
	a = m.M
	if dI == 0 {
		goto ag
	}
	iu = m.G22
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iw = m.Env.PyErr_GivenExceptionMatches(m, dI, iv)
	a = m.M
	if iw != 0 {
		goto b8
	}
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dJ
	cq = dJ
	goto t
ag:
	bL = Fn5683(m, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bL
	if bL == 0 {
		goto x
	}
	R = bL
	goto bK
b8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
bL:
	aS = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dK {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = dK + 1
b9:
	dL = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dL {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = dL + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aT
	dM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dM {
		goto ah
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dN
	if dN != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ah:
	dO = 2
	au = aT
	af = aS
	dP = b + 64
	goto bM
bO:
	d1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d1 == 0 {
		goto ai
	}
	iC = m.G22
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = m.Env.PyErr_GivenExceptionMatches(m, d1, iD)
	a = m.M
	if iE != 0 {
		goto cb
	}
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d2
	o = d2
	p = c
	q = 1153
	r = f
	goto b
ai:
	bO = Fn5683(m, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bO
	if bO != 0 {
		S = bO
		goto bQ
	}
	o = 0
	p = c
	q = 1153
	r = f
	goto b
cb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ai
bR:
	aV = *(*int32)(unsafe.Add(a, uint32(S)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(S)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < d3 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = d3 + 1
cc:
	d4 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < d4 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = d4 + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aV
	d5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < d5 {
		goto aj
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d6
	if d6 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aj:
	d7 = 2
	d8 = b + 64
	aw = aV
	ag = bP
	goto bS
bT:
	ee = 0
	ef = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if ef < ee {
		o = ee
		p = c
		q = ed
		r = f
		goto b
	}
	eg = ef
	goto bU
bV:
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eo
	ep = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[429])))
	bS = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[430])))
	iO = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, iN, bS, iO)
	a = m.M
	if ax == eo {
		goto ce
	}
	eq = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eq {
		I = ax
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = eq + 1
	I = ax
ak:
	iS = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[437])))
	iT = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(iT)+72))
	if eu == 0 {
		goto cf
	}
	iU = m.T0[eu].(func(*base.Module, int32, int32) int32)(m, I, et)
	a = m.M
	C = iU
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = C
	bT = 1156
	if C == 0 {
		o = I
		p = c
		q = bT
		r = f
		goto b
	}
	ev = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ev {
		goto al
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ew
	if ew != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
al:
	iW = *(*int32)(unsafe.Add(a, uint32(C)+4))
	iX = m.G12
	if iW == iX {
		goto ch
	}
	eB = -2147483647
	eC = b + 68
	ay = C
	ah = 0
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	D = Fn5667(m, ay, eC, eB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = D
	if ah == 0 {
		goto y
	}
	eD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eD {
		goto y
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eE
	if eE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
y:
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eG {
		goto am
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eH
	if eH != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
am:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eI
	if D == eI {
		o = eF
		p = c
		q = bT
		r = f
		goto b
	}
	iY = m.G18
	if D == iY {
		goto an
	}
	iZ = m.G17
	if D == iZ {
		goto an
	}
	i0 = m.G5
	if D != i0 {
		goto cj
	}
an:
	i1 = m.G18
	eL = base.B2i32(D == i1)
ck:
	eM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eM {
		goto ao
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eN
	if eN != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ao:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aY
	if eL == aY {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	eO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eO {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eO + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	eP = 0
	bU = m.Env.PyObject_VectorcallMethod(m, i3, b+64, int32(-2147483646), eP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bU
	eQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eQ {
		goto ap
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eR
	if eR != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if bU != 0 {
		goto cn
	}
	o = eP
	p = c
	q = 1157
	r = f
	goto b
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	Q = f
	X = bR
	Y = c
	goto d
aq:
	o = 0
	p = c
	q = 1156
	r = f
	goto b
ce:
	er = m.Env.PyErr_Occurred(m)
	a = m.M
	if er == 0 {
		goto co
	}
	iP = m.G22
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	iR = m.Env.PyErr_GivenExceptionMatches(m, er, iQ)
	a = m.M
	if iR == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
co:
	es = Fn5683(m, bS)
	a = m.M
	if es == 0 {
		goto aq
	}
	I = es
	goto ak
cf:
	iV = m.Env.PyObject_GetAttr(m, I, et)
	a = m.M
	C = iV
	goto cg
ch:
	aW = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ex {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = ex + 1
cp:
	ey = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ey {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = ey + 1
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aX
	ez = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ez {
		goto ar
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eA
	if eA != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ar:
	eB = 2
	eC = b + 64
	ay = aX
	ah = aW
	goto ci
cj:
	eJ = 0
	eK = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if eK < eJ {
		o = eJ
		p = c
		q = bT
		r = f
		goto b
	}
	eL = eK
	goto ck
cl:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eS
	i4 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[430])))
	T = Fn5661(m, i5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = T
	eT = 1159
	if T == eS {
		o = aY
		p = c
		q = eT
		r = f
		goto b
	}
	i6 = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[439])))
	i7 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(i7)+72))
	if eV == 0 {
		goto cr
	}
	i8 = m.T0[eV].(func(*base.Module, int32, int32) int32)(m, T, eU)
	a = m.M
	J = i8
cs:
	if J == 0 {
		o = aY
		p = c
		q = eT
		r = f
		goto b
	}
	eW = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eW {
		goto as
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eX
	if eX != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	ja = *(*int32)(unsafe.Add(a, uint32(J)+4))
	jb = m.G12
	if ja == jb {
		goto ct
	}
	e2 = -2147483647
	e3 = 0
	az = J
	e4 = b + 68
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e3
	jc = Fn5667(m, az, e4, e2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn5630(m, jd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	e5 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < e5 {
		goto at
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = e6
	if e6 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
at:
	K = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if K != 0 {
		goto cv
	}
	w = 0
	x = f
	y = c
	G = 1159
	goto c
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	Q = f
	X = bU
	Y = c
	goto d
cr:
	i9 = m.Env.PyObject_GetAttr(m, T, eU)
	a = m.M
	J = i9
	goto cs
ct:
	aZ = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aZ
	bV = *(*int32)(unsafe.Add(a, uint32(J)+8))
	eY = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eY {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eY + 1
cw:
	eZ = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < eZ {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = eZ + 1
cx:
	e0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e0 {
		goto au
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e1
	if e1 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
au:
	e2 = 2
	e3 = aZ
	az = bV
	e4 = b + 64
	goto cu
cv:
	je = m.G18
	if K == je {
		goto av
	}
	jf = m.G17
	if K == jf {
		goto av
	}
	jg = m.G5
	if K != jg {
		goto cy
	}
av:
	jh = m.G18
	e9 = base.B2i32(K == jh)
cz:
	fa = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fa {
		goto aw
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fb
	if fb != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aw:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fc
	if e9 == fc {
		goto cA
	}
	fd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fd {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fd + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	ji = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	fe = 0
	bW = m.Env.PyObject_VectorcallMethod(m, jj, b+64, int32(-2147483646), fe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bW
	ff = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ff {
		goto ax
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fg
	if fg != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ax:
	if bW != 0 {
		goto cC
	}
	w = fe
	x = f
	y = c
	G = 1160
	goto c
cy:
	e7 = 0
	e8 = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	if e7 <= e8 {
		e9 = e8
		goto cz
	}
	o = e7
	p = c
	q = 1159
	r = f
	goto b
cA:
	jk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(jk)+84))
	if fh&536870912 == 0 {
		goto cD
	}
	fi = *(*int32)(unsafe.Add(a, uint32(f)))
	if fi <= 1073741823 {
		goto cE
	}
	ac = f
	ak = c
	goto o
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	Q = f
	X = bW
	Y = c
	goto d
cD:
	if fh&268435456 != 0 {
		goto cF
	}
	e = f
z:
	jp = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[441])))
	b0 = Fn5661(m, jq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b0
	if b0 != 0 {
		goto cG
	}
	w = 0
	x = e
	y = c
	G = 1169
	goto c
cE:
	fj = fi + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = fj
	cs = f
	bi = f
	ct = fj
	bj = c
	goto bn
cF:
	jl = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[441])))
	L = Fn5661(m, jm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = L
	fk = 1167
	if L == 0 {
		o = 0
		p = c
		q = fk
		r = f
		goto b
	}
	jn = *(*int32)(unsafe.Add(a, uint32(L)+4))
	jo = m.G12
	if jn == jo {
		goto cH
	}
	fp = -2147483647
	fq = b + 68
	aA = L
	bY = 0
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bY
	aB = Fn5667(m, aA, fq, fp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aB
	Fn5630(m, bY)
	a = m.M
	fr = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fr {
		goto ay
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fs
	if fs != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ay:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bZ
	if aB == bZ {
		o = bZ
		p = c
		q = fk
		r = f
		goto b
	}
	ft = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ft {
		e = aB
		goto z
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fu
	if fu != 0 {
		e = aB
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = aB
	goto z
cH:
	a0 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(L)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < fl {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = fl + 1
cJ:
	fm = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fm {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = fm + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a0
	fn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fn {
		goto az
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fo
	if fo != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
az:
	fp = 2
	fq = b + 64
	aA = a0
	bY = bX
	goto cI
cG:
	fv = m.Env.PyObject_IsInstance(m, e, b0)
	a = m.M
	if fv == -1 {
		fw = 0
		g = fw
		h = e
		i = fw
		j = c
		k = 1169
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	fx = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < fx {
		goto aA
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = fy
	if fy != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
aA:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b2
	if fv == b2 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a1 + 1
	if a1 == 1073741823 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a1 + 2
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	jr = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[442])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	fz = 0
	aC = m.Env.PyObject_VectorcallMethod(m, js, b+64, int32(-2147483646), fz)
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fA {
		goto aC
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fB
	if fB != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	fC = 1170
	if aC != 0 {
		goto cM
	}
	g = 0
	h = e
	i = fz
	j = c
	k = fC
	goto a
cL:
	jv = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[443])))
	N = Fn5661(m, jw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = N
	fH = 1172
	if N != 0 {
		goto cN
	}
	g = 0
	h = e
	i = b2
	j = c
	k = fH
	goto a
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aC
	jt = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	b3 = m.Env.PyObject_VectorcallMethod(m, ju, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b3
	fD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fD {
		goto aD
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fE
	if fE != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	fF = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fF {
		goto aE
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fG
	if fG != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aE:
	if b3 == 0 {
		hh = e
		hi = c
		hj = fC
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	Q = e
	X = b3
	Y = c
	goto d
cN:
	jx = *(*int32)(unsafe.Add(a, uint32(N)+4))
	jy = m.G12
	if jx == jy {
		goto cO
	}
	fM = b + 68
	aD = N
	b5 = 0
	fN = -2147483648
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b5
	l = Fn5667(m, aD, fM, fN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l
	Fn5630(m, b5)
	a = m.M
	fO = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fO {
		goto aF
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fP
	if fP != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aF:
	fQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fQ
	if l != 0 {
		goto cQ
	}
	g = 0
	h = e
	i = fQ
	j = c
	k = fH
	goto a
cO:
	a2 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	fI = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < fI {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = fI + 1
cR:
	fJ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fJ {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = fJ + 1
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a2
	fK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fK {
		goto aG
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fL
	if fL != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aG:
	fM = b + 64
	aD = a2
	b5 = b4
	fN = 1
	goto cP
cQ:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b6
	jz = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[445])))
	U = Fn5661(m, jA)
	a = m.M
	if U == 0 {
		w = l
		x = e
		y = c
		G = 1174
		goto c
	}
	jB = *(*int32)(unsafe.Add(a, uint32(U)+4))
	jC = m.G12
	if jB == jC {
		goto cT
	}
	fV = b + 68
	b9 = b6
	aE = U
	fW = -2147483646
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b9
	E = Fn5667(m, aE, fV, fW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = E
	Fn5630(m, b9)
	a = m.M
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fY {
		goto aH
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fZ
	if fZ != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aH:
	f0 = 1174
	if E == 0 {
		g = l
		h = e
		i = fX
		j = c
		k = f0
		goto a
	}
	jD = m.G18
	if E == jD {
		goto aI
	}
	jE = m.G17
	if E == jE {
		goto aI
	}
	jF = m.G5
	if E != jF {
		goto cV
	}
aI:
	jG = m.G18
	f3 = base.B2i32(E == jG)
cW:
	f4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < f4 {
		goto aJ
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = f5
	if f5 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aJ:
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f6
	if f3 == f6 {
		goto aK
	}
	jH = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[446])))
	jI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(jI)+72))
	if f8 == 0 {
		goto cX
	}
	jJ = m.T0[f8].(func(*base.Module, int32, int32) int32)(m, d, f7)
	a = m.M
	u = jJ
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = u
	V = 1175
	if u != 0 {
		goto cZ
	}
	g = l
	h = e
	i = 0
	j = c
	k = V
	goto a
cT:
	b7 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	fR = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < fR {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = fR + 1
c0:
	fS = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < fS {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = fS + 1
c1:
	fT = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fT {
		goto aL
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fU
	if fU != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aL:
	fV = b + 64
	b9 = b8
	aE = b7
	fW = 3
	goto cU
cV:
	f1 = 0
	f2 = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if f2 < f1 {
		g = l
		h = e
		i = f1
		j = c
		k = f0
		goto a
	}
	f3 = f2
	goto cW
A:
	*(*int32)(unsafe.Add(a, uint32(cp))) = 0
	be = l
	bf = e
	bg = co
	bh = c
	goto bm
aK:
	kc = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[447])))
	cj = Fn5661(m, kd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cj
	gL = 1178
	if cj != 0 {
		goto c2
	}
	g = l
	h = e
	i = 0
	j = c
	k = gL
	goto a
cX:
	jK = m.Env.PyObject_GetAttr(m, d, f7)
	a = m.M
	u = jK
	goto cY
cZ:
	f9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < f9 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = f9 + 1
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	jL = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	ai = 0
	aa = m.Env.PyObject_VectorcallMethod(m, jM, b+64, int32(-2147483646), ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aa
	ga = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ga {
		goto B
	}
	ca = ga + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ca
	if ca != 0 {
		gc = ca
		goto c4
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	gb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gb {
		goto B
	}
	gc = gb
c4:
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gd
	if gd != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	ge = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ge
	if aa == ge {
		g = l
		h = e
		i = ai
		j = c
		k = V
		goto a
	}
	jN = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[449])))
	v = Fn6000(m, aa, jO)
	a = m.M
	if v == 0 {
		g = l
		h = e
		i = ai
		j = c
		k = V
		goto a
	}
	jP = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[450])))
	O = Fn6000(m, aa, jQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = O
	if O == 0 {
		goto aM
	}
	jR = *(*int32)(unsafe.Add(a, uint32(O)+4))
	jS = m.G12
	if jR == jS {
		goto c5
	}
	aF = O
	cc = 0
	gj = b + 68
	gk = -2147483648
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cc
	aG = Fn5667(m, aF, gj, gk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aG
	Fn5630(m, cc)
	a = m.M
	gl = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gl {
		goto aN
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gm
	if gm != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aN:
	gn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gn
	if aG == gn {
		goto aM
	}
	gp = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gp {
		goto aO
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gq
	if gq != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aO:
	gr = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gr {
		goto aP
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gs
	if gs != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aP:
	aH = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn5991(m, aH, b+112, b+108, b+104)
	a = m.M
	gt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gt {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gt + 1
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	jT = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	cd = m.Env.PyObject_VectorcallMethod(m, jU, b+64, int32(-2147483646), int32(0))
	a = m.M
	gu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gu {
		goto aQ
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gv
	if gv != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if cd != 0 {
		goto c8
	}
	gw = m.G1
	Fn5680(m, gw+41963, 1176, gw+3791)
	a = m.M
	Fn5990(m, aH, b+124, b+116, b+120)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cg
	aI = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if aI == 0 {
		goto C
	}
	P = Fn5716(m, v, aI)
	a = m.M
	gx = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gx {
		goto aR
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gy
	if gy != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aR:
	gz = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gz {
		goto aS
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gA
	if gA != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aS:
	if P == 0 {
		goto C
	}
	jV = m.G18
	if P == jV {
		goto aT
	}
	jW = m.G17
	if P == jW {
		goto aT
	}
	jX = m.G5
	if P != jX {
		goto c9
	}
aT:
	jY = m.G18
	ch = base.B2i32(P == jY)
da:
	gB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gB {
		goto aU
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gC
	if gC != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aU:
	if ch < 0 {
		goto C
	}
	if ch != 0 {
		goto db
	}
	j0 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn5705(m, j0, ce, cf, cg)
	a = m.M
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ci
C:
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn5994(m, aH, j1, j2, j3)
	a = m.M
	g = l
	h = e
	i = 0
	j = c
	k = V
	goto a
db:
	Fn5630(m, ce)
	a = m.M
	gK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gK
	Fn5630(m, cf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gK
	Fn5630(m, cg)
	a = m.M
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ka = *(*int32)(unsafe.Add(a, uint32(b)+108))
	kb = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn5994(m, aH, j9, ka, kb)
	a = m.M
	goto aK
aM:
	gI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gI {
		g = l
		h = e
		i = ai
		j = c
		k = V
		goto a
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gJ
	if gJ != 0 {
		g = l
		h = e
		i = ai
		j = c
		k = V
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	g = l
	h = e
	i = ai
	j = c
	k = V
	goto a
c5:
	a3 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(O)+12))
	gf = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < gf {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = gf + 1
dc:
	gg = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gg {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = gg + 1
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a3
	gh = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gh {
		goto aV
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gi
	if gi != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aV:
	aF = a3
	cc = cb
	gj = b + 64
	gk = 1
	goto c6
c8:
	gD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gD
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn5994(m, aH, j4, j5, j6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cd
	j7 = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[452])))
	aJ = Fn5716(m, v, j8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aJ
	gE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gE {
		goto aW
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gF
	if gF != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aW:
	if aJ == 0 {
		g = l
		h = e
		i = gD
		j = c
		k = V
		goto a
	}
	gG = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gG {
		goto aX
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gH
	if gH != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	co = cd
	cp = b + 104
	goto A
c9:
	jZ = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	ch = jZ
	goto da
c2:
	gM = m.Env.PyObject_IsInstance(m, e, cj)
	a = m.M
	if gM == -1 {
		g = l
		h = e
		i = 0
		j = c
		k = gL
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+120))
	gN = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < gN {
		goto aY
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = gO
	if gO != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
aY:
	gP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gP
	if gM == gP {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[453])))
	W = Fn5661(m, kf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = W
	if W != 0 {
		goto df
	}
	w = l
	x = e
	y = c
	G = 1179
	goto c
dg:
	co = hb
	cp = b + 120
	goto A
de:
	hd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hd {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hd + 1
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	ku = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[454])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	he = 0
	cn = m.Env.PyObject_VectorcallMethod(m, kv, b+64, int32(-2147483645), he)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cn
	hf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hf {
		goto aZ
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hg
	if hg != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aZ:
	if cn != 0 {
		co = cn
		cp = b + 120
		goto A
	}
	g = l
	h = e
	i = he
	j = c
	k = 1181
	goto a
df:
	kg = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[455])))
	kh = *(*int32)(unsafe.Add(a, uint32(W)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(kh)+72))
	if gR == 0 {
		goto di
	}
	ki = m.T0[gR].(func(*base.Module, int32, int32) int32)(m, W, gQ)
	a = m.M
	F = ki
dj:
	if F != 0 {
		goto dk
	}
	g = l
	h = e
	i = 0
	j = c
	k = 1179
	goto a
di:
	kj = m.Env.PyObject_GetAttr(m, W, gQ)
	a = m.M
	F = kj
	goto dj
dk:
	gS = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gS {
		goto a0
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gT
	if gT != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
a0:
	gU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gU
	kk = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[456])))
	kl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gW = *(*int32)(unsafe.Add(a, uint32(kl)+72))
	if gW == gU {
		goto dl
	}
	km = m.T0[gW].(func(*base.Module, int32, int32) int32)(m, e, gV)
	a = m.M
	a4 = km
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a4
	if a4 != 0 {
		goto dn
	}
	a7 = l
	a8 = e
	a9 = F
	ba = c
	bb = 1179
	goto bl
dl:
	kn = m.Env.PyObject_GetAttr(m, e, gV)
	a = m.M
	a4 = kn
	goto dm
dn:
	ko = *(*int32)(unsafe.Add(a, uint32(F)+4))
	kp = m.G12
	if ko == kp {
		goto do
	}
	kq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aj = F
	g1 = kq
	g2 = b + 68
	g3 = -2147483648
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g1
	kr = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[457])))
	if ab == 0 {
		hc = aj
		goto dq
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < g4 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = g4 + 1
dr:
	ks = m.Env.PyObject_Vectorcall(m, aj, g2, g3, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ks
	kt = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn5630(m, kt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	cm = *(*int32)(unsafe.Add(a, uint32(b)+124))
	g5 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < g5 {
		goto a1
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = g6
	if g6 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	g7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < g7 {
		goto a2
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = g8
	if g8 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
a2:
	g9 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < g9 {
		goto a3
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ha
	if ha != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
a3:
	hb = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if hb != 0 {
		goto dg
	}
	hc = 0
dq:
	g = l
	h = e
	i = hc
	j = c
	k = 1179
	goto a
do:
	a5 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a5
	cl = *(*int32)(unsafe.Add(a, uint32(F)+8))
	gX = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gX {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = gX + 1
ds:
	gY = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < gY {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = gY + 1
dt:
	gZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gZ {
		goto a4
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = g0
	if g0 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
a4:
	aj = cl
	g1 = a5
	g2 = b + 64
	g3 = 1
	goto dp
}
func Fn6841(m *base.Module, l0 int32) int32 {
	a := m.M
	var hM, c, hN, cJ, hO, hP, hQ, cK, cL, bP, b4, cM, cN, cO, cP, cQ int32
	var cR, b5, hR, hS, hT, hU, b6, cS, b7, cT, hV, cU, b8, hW, cV, hX int32
	var cW, cX, cY, cZ, c0, c1, c2, b9, u, a8, c3, c4, ca, hY, hZ, ax int32
	var bQ, ap, h0, h1, c5, c6, h2, c7, c8, cb, a9, h3, h4, cc, bR, cd int32
	var ce, bS, bT, cf, cg, bU, ch, h5, c9, da, bV, h6, bW, db, dc, h7 int32
	var dd, de, ci, bX, df, h8, dg, dh, cj, ck, di, dj, dk, dl, dm, cl int32
	var cm, h9, ia, ib, dn, ba, ic, do, id, dp, dq, ie, dr, ig, ih, ds int32
	var bb, dt, du, dv, dw, ii, ij, dx, ik, il, cn, im, dy, in, io, ip int32
	var co, iq, ir, is, it, cp, iu, iv, dz, iw, ix, iy, dA, iz, dB, dC int32
	var iA, iB, iC, iD, iE, iF, iG, aj, iH, iI, bY, ay, dD, dE, iJ, iK int32
	var iL, dF, dG, dH, cq, cr, iM, q, bZ, dI, dJ, dK, ak, dL, az, dM int32
	var iN, iO, iP, dN, dO, aA, dP, iQ, iR, iS, dQ, dR, aB, dS, iT, iU int32
	var iV, dT, dU, aC, dV, iW, iX, iY, dW, dX, dY, dZ, aD, iZ, i0, i1 int32
	var i2, i3, cs, i4, n, bc, d0, d1, d2, d3, J, d4, aE, d5, i5, i6 int32
	var i7, d6, d7, aF, d8, i8, i9, ja, d9, ea, aG, eb, jb, jc, jd, ec int32
	var ed, aH, ee, je, jf, jg, ef, eg, aI, eh, jh, ji, jj, ei, ej, ek int32
	var el, bd, jk, jl, aJ, em, jm, jn, jo, en, eo, ep, eq, jp, ct, jq int32
	var aq, er, jr, es, aK, et, js, jt, ju, eu, ev, ew, ex, ey, jv, cu int32
	var jw, ar, ez, jx, eA, aL, eB, jy, jz, jA, eC, eD, eE, eF, cv, jB int32
	var jC, eG, jD, as, eH, jE, eI, aM, eJ, jF, jG, jH, eK, eL, eM, eN int32
	var jI, jJ, K, jK, jL, jM, jN, eO, eP, eQ, eR, eS, eT, jO, jP, L int32
	var aN, be, jQ, jR, at, jS, jT, aO, aP, eU, eV, eW, eX, jU, aQ, eY int32
	var eZ, aR, e0, e1, e2, e3, cw, e4, jV, jW, jX, e5, e6, jY, jZ, r int32
	var j0, j1, al, j2, j3, aS, j4, aT, e7, e8, T, e9, fa, fb, fc, bf int32
	var b0, j5, j6, aU, j7, aV, fd, fe, j8, aW, ff, fg, N, fh, fi, fj int32
	var fk, j9, ka, au, kb, kc, aX, kd, aY, fl, fm, fn, fo, ke, aZ, fp int32
	var fq, a0, fr, fs, ft, fu, a1, fv, fw, fx, fy, fz, fA, kf, kg, kh int32
	var fB, fC, fD, ki, o, fE, b1, p, fF, fG, fH, fI, t, fJ, cx, fK int32
	var kj, kk, s, fL, kl, km, fM, fN, U, fO, fP, kn, ko, kp, bg, kq int32
	var kr, ks, kt, V, ku, bh, kv, kw, kx, fQ, ky, kz, fR, fS, fT, kA int32
	var kB, av, kC, fU, kD, kE, kF, fV, fW, fX, fY, fZ, f0, f1, f2, f3 int32
	var cy, kG, f4, kH, b, kI, kJ, f5, f6, f7, kK, kL, f8, cz, cA, W int32
	var f9, kM, kN, kO, bi, kP, kQ, kR, kS, X, kT, bj, kU, kV, kW, ga int32
	var kX, kY, gb, gc, gd, ge, Y, gf, gg, kZ, k0, k1, bk, k2, k3, k4 int32
	var k5, Z, k6, bl, k7, k8, k9, gh, la, lb, gi, gj, gk, b2, F, gl int32
	var lc, ld, le, gm, lf, lg, lh, bm, li, lj, lk, ll, aa, lm, bn, ln int32
	var lo, lp, gn, lq, lr, gp, gq, gr, gs, G, gt, cB, gu, ls, lt, lu int32
	var gv, lv, lw, lx, bo, ly, lz, lA, lB, ab, lC, bp, lD, lE, lF, gw int32
	var lG, lH, gx, gy, gz, bq, v, gA, lI, lJ, lK, gB, lL, lM, lN, gC int32
	var lO, lP, lQ, br, lR, lS, lT, lU, ac, lV, bs, lW, lX, lY, gD, lZ int32
	var l1, gE, gF, gG, gH, ad, gI, gJ, l2, l3, l4, bt, l5, l6, l7, l8 int32
	var ae, l9, bu, ma, mb, mc, gK, md, me, gL, gM, gN, cC, af, gO, mf int32
	var mg, mh, bv, mi, mj, mk, ml, ag, mm, bw, mn, mo, mp, gP, mq, mr int32
	var gQ, gR, gS, gT, ah, gU, gV, ms, mt, mu, bx, mv, mw, mx, my, ai int32
	var mz, by, mA, mB, mC, gW, mD, mE, gX, gY, gZ, g0, mF, mG, g1, mH int32
	var aw, mI, g2, mJ, mK, mL, g3, g4, g5, g6, H, g7, cD, g8, mM, mN int32
	var mO, g9, mP, mQ, mR, bz, mS, mT, mU, mV, am, mW, bA, ha, mX, mY int32
	var mZ, hb, hc, a2, hd, m0, m1, m2, he, hf, hg, hh, hi, hj, hk, hl int32
	var hm, hn, ho, an, ao, cE, w, x, y, z, hp, bB, bC, bD, hq, A int32
	var B, C, D, E, O, I, P, Q, R, S, hr, hs, a3, a4, a5, a6 int32
	var a7, ht, hu, bE, bF, bG, bH, i, j, k, l, hv, hw, bI, bJ, bK int32
	var f, g, h, hx, hy, bL, bM, bN, bO, hz, hA, hB, m3, m4, m5, cF int32
	var cG, hC, hD, hE, hF, hG, d, e, m6, hH, m7, m8, cH, hI, b3, m9 int32
	var hJ, hK, na, nb, nc, nd, ne, nf, hL, cI int32
	var ng, nh int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = hV, ku, kC, kT, k6, lm, lC, lV, l9, mm, mz, mI, mW
	hM = m.G0
	c = hM - 256
	m.G0 = c
	hN = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[458])))
	if cJ == 0 {
		goto aT
	}
	if cJ != l0 {
		goto aU
	}
	cI = 0
z:
	m.G0 = c + 256
	return cI
aT:
	cK = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cK {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cK + 1
aV:
	cL = m.G1
	*(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[458]))) = l0
	bP = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[459]))) = bP
	b4 = 0
	if bP != 0 {
		goto aW
	}
	d = b4
	e = 1
a:
	m6 = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[458])))
	if hH == 0 {
		goto aX
	}
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[459])))
	if d^1|base.B2i32(m8 == 0) != 0 {
		b3 = hH
		goto aY
	}
	cH = m.G1
	Fn6861(m, cH+35905, e, cH+2570)
	a = m.M
	hI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[458])))
	if hI == 0 {
		goto g
	}
	b3 = hI
aY:
	m9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[458]))) = 0
	hJ = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < hJ {
		goto g
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = hK
	if hK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
g:
	ne = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[458])))
	if nf != 0 {
		goto aZ
	}
	hL = -1
a0:
	cI = hL
	goto z
aU:
	hO = m.G1
	hP = m.G6
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	m.Env.PyErr_SetString(m, hQ, hO+120934)
	a = m.M
	cI = -1
	goto z
aW:
	cM = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < cM {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = cM + 1
a1:
	cN = m.G1
	cO = m.Env.PyImport_AddModuleRef(m, cN+19590)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[460]))) = cO
	if cO == 0 {
		d = b4
		e = 1
		goto a
	}
	cP = m.G1
	cQ = m.Env.PyImport_AddModuleRef(m, cP+63221)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[461]))) = cQ
	if cQ == 0 {
		d = b4
		e = 1
		goto a
	}
	cR = 0
	b5 = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[458])))
	hS = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[460])))
	hT = m.Env.PyObject_SetAttrString(m, hR, b5+95542, hS)
	a = m.M
	if !(cR <= hT) {
		d = cR
		e = 1
		goto a
	}
	hU = m.G7
	b6 = *(*int32)(unsafe.Add(a, uint32(hU)))
	if b6&-65536 == 51314688 {
		goto a2
	}
	cS = 16
	*(*int32)(unsafe.Add(a, uint32(c+32))) = int32(uint32(b6) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = int32(uint32(b6)>>(uint(cS)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509443
	b7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b7 + 35910
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b7 + 54148
	cT = c + 48
	hV = m.Env.PyOS_snprintf(m, cT, int32(200), b7+72410, c+cS)
	a = m.M
	cU = 1
	b8 = 0
	hW = m.Env.PyErr_WarnEx(m, b8, cT, cU)
	a = m.M
	if hW < b8 {
		d = b8
		e = cU
		goto a
	}
a2:
	cV = 0
	hX = m.G1
	cW = m.Env.PyTuple_New(m, cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[462]))) = cW
	if cW == 0 {
		d = cV
		e = 1
		goto a
	}
	cX = 0
	cY = m.G1
	cZ = m.Env.PyBytes_FromStringAndSize(m, cY+124857, cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[463]))) = cZ
	if cZ == 0 {
		d = cX
		e = 1
		goto a
	}
	c0 = 0
	c1 = m.G1
	c2 = m.Env.PyUnicode_FromStringAndSize(m, c1+124857, c0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[464]))) = c2
	if c2 == 0 {
		d = c0
		e = 1
		goto a
	}
	b9 = 0
	u = m.Env.PyBytes_FromStringAndSize(m, b9, int32(2127))
	a = m.M
	if u == b9 {
		d = b9
		e = 1
		goto a
	}
	a8 = u + 16
	c3 = 0
	c4 = c3
	ca = c3
a3:
	hY = m.G1
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(hY+470464+ca))))
	ax = c4
	bQ = hZ | 65280
	ap = ca + 1
a4:
	if bQ&1 == 0 {
		goto a5
	}
	h0 = m.G1
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(h0+470464+ap))))
	*(*uint8)(unsafe.Add(a, uint32(a8+ax))) = uint8(h1)
	c5 = 1
	bS = ax + c5
	bT = ap + c5
a6:
	if 2127 <= uint32(bS) {
		goto a7
	}
	if bQ&512 == 0 {
		c4 = bS
		ca = bT
		goto a3
	}
	ax = bS
	bQ = int32(uint32(bQ) >> 1)
	ap = bT
	goto a4
a7:
	if bT != 1530 {
		goto a8
	}
	cf = 0
	cg = cf
	bU = cf
	ch = cf
a9:
	h5 = m.G1
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(h5+469888+bU))))
	da = 0
	bV = m.Env.PyUnicode_DecodeUTF8(m, a8+cg, c9, da)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bV
	if bV == da {
		bW = bV
		goto A
	}
	if uint32(ch) < 28 {
		bW = bV
		goto A
	}
	m.Env.PyUnicode_InternInPlace(m, c+48)
	a = m.M
	h6 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bW = h6
A:
	if bW != 0 {
		goto ba
	}
	db = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < db {
		goto B
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dc
	if dc != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	hG = 1
bb:
	d = 0
	e = hG
	goto a
a5:
	c6 = ap + 2
	h2 = m.G1
	c7 = h2 + 470464 + ap
	c8 = int32(*(*int8)(unsafe.Add(a, uint32(c7))))
	cb = c8 & 255
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c7+1))))
	if c8 <= -1 {
		goto bc
	}
	cc = c6
	bR = a9
	cd = cb
C:
	ce = bR + 3
	if ce == 0 {
		goto bd
	}
	base.MemoryCopy(m, a8+ax, a8+(ax-(cd+bR))+-3, ce)
bd:
	bS = ce + ax
	bT = cc
	goto a6
bc:
	if !(base.I32_extend8_s(a9) < 0) {
		cc = c6
		bR = a9 & 31
		cd = a9<<2&384 + cb
		goto C
	}
	h3 = m.G1
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(h3+470464+ap+2))))
	cc = ap + 3
	bR = h4
	cd = a9<<7&16256 + cb
	goto C
D:
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	d = hE
	e = hF
	goto a
a8:
	m3 = m.G1
	m4 = m.G6
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)))
	m.Env.PyErr_SetString(m, m5, m3+71391)
	a = m.M
	cF = 1
	cG = 0
	hC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hC {
		d = cG
		e = cF
		goto a
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hD
	if hD != 0 {
		d = cG
		e = cF
		goto a
	}
	hE = cG
	hF = cF
	goto D
be:
	ci = dd
	bX = -48
bf:
	df = m.G1
	h8 = int32(*(*uint16)(unsafe.Add(a, uint32(df+470416+bX+48))))
	dg = h8 & 511
	dh = m.Env.PyBytes_FromStringAndSize(m, a8+ci, dg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(df+1009764+bX+744))) = dh
	if dh != 0 {
		goto bg
	}
	cj = 1
	ck = 0
	di = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < di {
		d = ck
		e = cj
		goto a
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dj
	if dj == 0 {
		hE = ck
		hF = cj
		goto D
	}
	d = ck
	e = cj
	goto a
ba:
	h7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(h7+1009764+bU+176))) = bW
	dd = cg + c9
	de = ch + 1
	if de != 130 {
		cg = dd
		bU = bU + 4
		ch = de
		goto a9
	}
	goto be
bh:
	dl = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dl {
		goto E
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dm
	if dm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
E:
	cl = 176
bi:
	cm = 1
	h9 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(h9+1009764+cl)))
	ib = m.Env.PyObject_Hash(m, ia)
	a = m.M
	if ib == -1 {
		hG = cm
		goto bb
	}
	dn = cl + 4
	if dn != 744 {
		cl = dn
		goto bi
	}
	ba = 0
	ic = m.G1
	do = m.Env.PyLong_FromLong(m, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[465]))) = do
	if do == ba {
		d = ba
		e = cm
		goto a
	}
	id = m.G1
	dp = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[466]))) = dp
	if dp == 0 {
		d = ba
		e = cm
		goto a
	}
	dq = 1
	ie = m.G1
	dr = m.Env.PyLong_FromLong(m, dq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[467]))) = dr
	if dr == 0 {
		d = ba
		e = dq
		goto a
	}
	ig = m.Env.PyErr_Occurred(m)
	a = m.M
	if ig != 0 {
		goto d
	}
	ih = m.G8
	*(*int32)(unsafe.Add(a, uint32(c))) = ih
	ds = 1
	bb = m.Env.PyTuple_Pack(m, ds, c)
	a = m.M
	if bb == 0 {
		goto bj
	}
	dt = m.G1
	du = Fn6842(m, 0, dt+865984, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[468]))) = du
	dv = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dv {
		dx = du
		goto bk
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = dw
	if dw != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bl:
	ii = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[468])))
	dx = ij
bk:
	if dx != 0 {
		goto F
	}
bj:
	ik = m.Env.PyErr_Occurred(m)
	a = m.M
	if ik == 0 {
		goto F
	}
	d = ds
	e = 1
	goto a
bg:
	dk = bX + 4
	if dk != 0 {
		ci = ci + dg
		bX = dk
		goto bf
	}
	goto bh
d:
	hB = 1
	d = hB
	e = hB
	goto a
F:
	il = m.Env.PyErr_Occurred(m)
	a = m.M
	if il != 0 {
		goto d
	}
	cn = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[468])))
	dy = Fn6842(m, im, cn+866072, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[469]))) = dy
	if dy != 0 {
		goto bm
	}
	in = m.Env.PyErr_Occurred(m)
	a = m.M
	if in != 0 {
		goto d
	}
bm:
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[470])))
	if ip == 0 {
		goto bn
	}
	co = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[458])))
	ir = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[471])))
	is = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[472])))
	it = m.Env.PyObject_SetAttr(m, iq, ir, is)
	a = m.M
	if it < 0 {
		goto d
	}
bn:
	cp = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cp == 0 {
		goto d
	}
	iu = m.G1
	iv = m.Env.PyDict_GetItemString(m, cp, iu+35910)
	a = m.M
	if iv != 0 {
		goto bo
	}
	dz = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[458])))
	ix = m.Env.PyDict_SetItemString(m, cp, dz+35910, iw)
	a = m.M
	if ix < 0 {
		goto d
	}
bo:
	iy = Fn6843(m)
	a = m.M
	if iy < 0 {
		goto d
	}
	dA = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[473])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = iz
	dB = 1
	dC = m.Env.PyTuple_FromArray(m, c+48, dB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[474]))) = dC
	if dC == 0 {
		d = dB
		e = 1
		goto a
	}
	iA = Fn6844(m)
	a = m.M
	if iA < 0 {
		goto d
	}
	iB = Fn6845(m)
	a = m.M
	if iB < 0 {
		goto d
	}
	iC = Fn6846(m)
	a = m.M
	if iC < 0 {
		goto d
	}
	iD = Fn6847(m)
	a = m.M
	if iD < 0 {
		goto d
	}
	iE = Fn6848(m)
	a = m.M
	if iE < 0 {
		goto d
	}
	iF = Fn6849(m)
	a = m.M
	if iF < 0 {
		goto d
	}
	iG = Fn6850(m)
	a = m.M
	if iG < 0 {
		goto d
	}
	aj = 1
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[475])))
	bY = 0
	ay = Fn6851(m, iI, bY, bY, bY, bY)
	a = m.M
	if ay == 0 {
		d = aj
		e = 5
		goto a
	}
	dD = 0
	dE = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[459])))
	iK = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[475])))
	iL = m.Env.PyDict_SetItem(m, iJ, iK, ay)
	a = m.M
	if dD <= iL {
		goto bp
	}
	dF = 0
	A = 5
	B = ay
	C = dD
	D = dF
	E = dF
f:
	O = A
	I = B
	P = 0
	Q = C
	R = D
	S = E
h:
	hr = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hr {
		goto G
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hs
	if hs != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
G:
	if P == 0 {
		bE = O
		bF = Q
		bG = R
		bH = S
		goto l
	}
	a3 = O
	a4 = P
	a5 = Q
	a6 = R
	a7 = S
m:
	ht = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ht {
		bE = a3
		bF = a5
		bG = a6
		bH = a7
		goto l
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = hu
	if hu != 0 {
		bE = a3
		bF = a5
		bG = a6
		bH = a7
		goto l
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	bE = a3
	bF = a5
	bG = a6
	bH = a7
l:
	if bG == 0 {
		bI = bE
		bJ = bF
		bK = bH
		goto n
	}
	i = bE
	j = bF
	k = bG
	l = bH
c:
	hv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hv {
		bI = i
		bJ = j
		bK = l
		goto n
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hw
	if hw != 0 {
		bI = i
		bJ = j
		bK = l
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	bI = i
	bJ = j
	bK = l
n:
	if bK == 0 {
		bL = bI
		bM = bJ
		goto o
	}
	f = bI
	g = bJ
	h = bK
b:
	hx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hx {
		bL = f
		bM = g
		goto o
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hy
	if hy != 0 {
		bL = f
		bM = g
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	bL = f
	bM = g
o:
	if bM == 0 {
		d = aj
		e = bL
		goto a
	}
	bN = bL
	bO = bM
H:
	hz = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hz {
		d = aj
		e = bN
		goto a
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hA
	if hA != 0 {
		d = aj
		e = bN
		goto a
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	d = aj
	e = bN
	goto a
bp:
	dG = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dG {
		goto I
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dH
	if dH != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
I:
	cq = m.G1
	ng = *(*int64)(unsafe.Add(a, uint32(cq)+uint32(_consts[476])))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(cq)+uint32(_consts[477])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = nh
	cr = 0
	iM = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[478])))
	q = Fn6851(m, iM, c+48, 4, cr, cr)
	a = m.M
	if q == 0 {
		d = aj
		e = 6
		goto a
	}
	bZ = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[479])))
	dJ = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[477])))
	dK = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[480])))
	ak = 6
	dL = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[476])))
	az = Fn6852(m, q, dL)
	a = m.M
	if az == 0 {
		bB = ak
		bC = q
		bD = cr
		goto j
	}
	dM = 0
	iN = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[459])))
	iP = m.Env.PyDict_SetItem(m, iO, dL, az)
	a = m.M
	if iP < dM {
		w = ak
		x = q
		y = az
		z = dM
		goto e
	}
	dN = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dN {
		goto J
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dO
	if dO != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
J:
	aA = Fn6852(m, q, dK)
	a = m.M
	if aA == 0 {
		an = ak
		ao = q
		goto i
	}
	dP = 0
	iQ = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[459])))
	iS = m.Env.PyDict_SetItem(m, iR, dK, aA)
	a = m.M
	if iS < dP {
		w = ak
		x = q
		y = aA
		z = dP
		goto e
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dQ {
		goto K
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dR
	if dR != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
K:
	aB = Fn6852(m, q, dJ)
	a = m.M
	if aB == 0 {
		an = ak
		ao = q
		goto i
	}
	dS = 0
	iT = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[459])))
	iV = m.Env.PyDict_SetItem(m, iU, dJ, aB)
	a = m.M
	if iV < dS {
		w = ak
		x = q
		y = aB
		z = dS
		goto e
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dT {
		goto L
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dU
	if dU != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
L:
	aC = Fn6852(m, q, dI)
	a = m.M
	if aC == 0 {
		an = ak
		ao = q
		goto i
	}
	dV = 0
	iW = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[459])))
	iY = m.Env.PyDict_SetItem(m, iX, dI, aC)
	a = m.M
	if iY < dV {
		w = ak
		x = q
		y = aC
		z = dV
		goto e
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dW {
		goto M
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dX
	if dX != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
M:
	dY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dY {
		goto N
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dZ
	if dZ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
N:
	aD = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[481])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = iZ
	i0 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[482])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[483])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[484])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[485])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = i3
	cs = 0
	i4 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[486])))
	n = Fn6851(m, i4, c+48, 5, cs, cs)
	a = m.M
	if n != 0 {
		goto bq
	}
	d = aj
	e = 7
	goto a
j:
	hq = 0
	A = bB
	B = bC
	C = bD
	D = hq
	E = hq
	goto f
e:
	hp = 0
	O = w
	I = x
	P = y
	Q = z
	R = hp
	S = hp
	goto h
i:
	cE = 0
	A = an
	B = ao
	C = cE
	D = cE
	E = cE
	goto f
bq:
	bc = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[485])))
	d1 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[484])))
	d2 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[483])))
	d3 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[482])))
	J = 7
	d4 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[481])))
	aE = Fn6852(m, n, d4)
	a = m.M
	if aE == 0 {
		bB = J
		bC = n
		bD = cs
		goto j
	}
	d5 = 0
	i5 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[459])))
	i7 = m.Env.PyDict_SetItem(m, i6, d4, aE)
	a = m.M
	if i7 < d5 {
		w = J
		x = n
		y = aE
		z = d5
		goto e
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < d6 {
		goto O
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = d7
	if d7 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
O:
	aF = Fn6852(m, n, d3)
	a = m.M
	if aF == 0 {
		an = J
		ao = n
		goto i
	}
	d8 = 0
	i8 = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[459])))
	ja = m.Env.PyDict_SetItem(m, i9, d3, aF)
	a = m.M
	if ja < d8 {
		w = J
		x = n
		y = aF
		z = d8
		goto e
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < d9 {
		goto P
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ea
	if ea != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
P:
	aG = Fn6852(m, n, d2)
	a = m.M
	if aG == 0 {
		an = J
		ao = n
		goto i
	}
	eb = 0
	jb = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[459])))
	jd = m.Env.PyDict_SetItem(m, jc, d2, aG)
	a = m.M
	if jd < eb {
		w = J
		x = n
		y = aG
		z = eb
		goto e
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ec {
		goto Q
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ed
	if ed != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
Q:
	aH = Fn6852(m, n, d1)
	a = m.M
	if aH == 0 {
		an = J
		ao = n
		goto i
	}
	ee = 0
	je = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[459])))
	jg = m.Env.PyDict_SetItem(m, jf, d1, aH)
	a = m.M
	if jg < ee {
		w = J
		x = n
		y = aH
		z = ee
		goto e
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ef {
		goto R
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eg
	if eg != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
R:
	aI = Fn6852(m, n, d0)
	a = m.M
	if aI == 0 {
		an = J
		ao = n
		goto i
	}
	eh = 0
	jh = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[459])))
	jj = m.Env.PyDict_SetItem(m, ji, d0, aI)
	a = m.M
	if jj < eh {
		w = J
		x = n
		y = aI
		z = eh
		goto e
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ei {
		goto S
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ej
	if ej != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
S:
	ek = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ek {
		goto T
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = el
	if el != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
T:
	bd = 0
	jk = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[487])))
	aJ = Fn6851(m, jl, bd, bd, bd, bd)
	a = m.M
	if aJ == 0 {
		d = aj
		e = 9
		goto a
	}
	em = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[459])))
	jn = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[487])))
	jo = m.Env.PyDict_SetItem(m, jm, jn, aJ)
	a = m.M
	if !(0 <= jo) {
		en = 0
		A = 9
		B = aJ
		C = bd
		D = en
		E = en
		goto f
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eo {
		goto U
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ep
	if ep != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
U:
	eq = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[488])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jp
	ct = 0
	jq = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[489])))
	aq = Fn6851(m, jq, c+48, 1, ct, ct)
	a = m.M
	if aq == 0 {
		d = 1
		e = 10
		goto a
	}
	er = 10
	jr = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[488])))
	aK = Fn6852(m, aq, es)
	a = m.M
	if aK == 0 {
		bB = er
		bC = aq
		bD = ct
		goto j
	}
	et = 0
	js = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[459])))
	ju = m.Env.PyDict_SetItem(m, jt, es, aK)
	a = m.M
	if ju < et {
		w = er
		x = aq
		y = aK
		z = et
		goto e
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eu {
		goto V
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ev
	if ev != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
V:
	ew = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ew {
		goto W
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ex
	if ex != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
W:
	ey = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[490])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jv
	cu = 0
	jw = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[491])))
	ar = Fn6851(m, jw, c+48, 1, cu, cu)
	a = m.M
	if ar == 0 {
		d = 1
		e = 11
		goto a
	}
	ez = 11
	jx = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[490])))
	aL = Fn6852(m, ar, eA)
	a = m.M
	if aL == 0 {
		bB = ez
		bC = ar
		bD = cu
		goto j
	}
	eB = 0
	jy = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[459])))
	jA = m.Env.PyDict_SetItem(m, jz, eA, aL)
	a = m.M
	if jA < eB {
		w = ez
		x = ar
		y = aL
		z = eB
		goto e
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eC {
		goto X
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eD
	if eD != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
X:
	eE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eE {
		goto Y
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eF
	if eF != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
Y:
	cv = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[492])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jB
	jC = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[493])))
	eG = 1
	jD = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[494])))
	as = Fn6851(m, jC, c+48, eG, jD, eG)
	a = m.M
	if as == 0 {
		d = 1
		e = 13
		goto a
	}
	eH = 13
	jE = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[492])))
	aM = Fn6852(m, as, eI)
	a = m.M
	if aM == 0 {
		an = eH
		ao = as
		goto i
	}
	eJ = 0
	jF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[459])))
	jH = m.Env.PyDict_SetItem(m, jG, eI, aM)
	a = m.M
	if jH < eJ {
		w = eH
		x = as
		y = aM
		z = eJ
		goto e
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eK {
		goto Z
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eL
	if eL != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
Z:
	eM = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eM {
		goto aa
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eN
	if eN != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aa:
	jI = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[481])))
	K = Fn6853(m, jJ)
	a = m.M
	if K == 0 {
		d = 1
		e = 15
		goto a
	}
	jK = m.G18
	if K == jK {
		goto ab
	}
	jL = m.G17
	if K == jL {
		goto ab
	}
	jM = m.G5
	if K != jM {
		goto br
	}
ab:
	jN = m.G18
	eR = base.B2i32(K == jN)
bs:
	eS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eS {
		goto ac
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eT
	if eT != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ac:
	if eR == 0 {
		goto k
	}
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[479])))
	L = Fn6853(m, jP)
	a = m.M
	if L != 0 {
		goto bt
	}
	d = 1
	e = 16
	goto a
br:
	eO = 0
	eP = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	if eO <= eP {
		eR = eP
		goto bs
	}
	eQ = 0
	A = 15
	B = K
	C = eO
	D = eQ
	E = eQ
	goto f
ad:
	A = hl
	B = hm
	C = hn
	D = 0
	E = ho
	goto f
ae:
	i = 17
	j = 0
	k = hk
	l = r
	goto c
af:
	A = 17
	B = hi
	C = 0
	D = hj
	E = r
	goto f
ag:
	a3 = 17
	a4 = hg
	a5 = 0
	a6 = hh
	a7 = r
	goto m
k:
	ki = m.G27
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ki
	o = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if o != 0 {
		goto bu
	}
	d = 1
	e = 20
	goto a
bt:
	aN = 0
	be = 16
	jQ = m.G5
	jR = m.G27
	at = m.Env.PyNumber_Or(m, jR, jQ)
	a = m.M
	if at == aN {
		bB = be
		bC = L
		bD = aN
		goto j
	}
	jS = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[482])))
	aO = Fn6853(m, jT)
	a = m.M
	if aO == 0 {
		w = be
		x = L
		y = at
		z = aN
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aO
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = at
	aP = m.Env.PyTuple_FromArray(m, c+48, int32(2))
	a = m.M
	if aP == 0 {
		O = be
		I = L
		P = at
		Q = aN
		R = aO
		S = 0
		goto h
	}
	eU = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eU {
		goto ah
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eV
	if eV != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ah:
	eW = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eW {
		goto ai
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eX
	if eX != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ai:
	jU = m.G13
	aQ = Fn6854(m, jU, aP)
	a = m.M
	if aQ == 0 {
		hl = be
		hm = L
		hn = aN
		ho = aP
		goto ad
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eY {
		goto aj
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eZ
	if eZ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aj:
	aR = Fn6854(m, L, aQ)
	a = m.M
	if aR == 0 {
		A = be
		B = L
		C = aN
		D = aQ
		E = 0
		goto f
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < e0 {
		goto ak
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = e1
	if e1 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ak:
	e2 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < e2 {
		goto al
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = e3
	if e3 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
al:
	cw = 0
	e4 = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[459])))
	jW = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[495])))
	jX = m.Env.PyDict_SetItem(m, jV, jW, aR)
	a = m.M
	if !(cw <= jX) {
		f = 16
		g = cw
		h = aR
		goto b
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < e5 {
		goto am
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = e6
	if e6 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
am:
	jY = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[479])))
	r = Fn6853(m, jZ)
	a = m.M
	if r == 0 {
		d = 1
		e = 17
		goto a
	}
	j0 = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[482])))
	al = Fn6853(m, j1)
	a = m.M
	if al == 0 {
		f = 17
		g = cw
		h = r
		goto b
	}
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[482])))
	aS = Fn6853(m, j3)
	a = m.M
	if aS == 0 {
		hk = al
		goto ae
	}
	j4 = m.G13
	aT = Fn6854(m, j4, aS)
	a = m.M
	if aT == 0 {
		hi = aS
		hj = al
		goto af
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < e7 {
		goto an
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = e8
	if e8 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
an:
	T = Fn6855(m, al, aT)
	a = m.M
	if T == 0 {
		hg = aT
		hh = al
		goto ag
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < e9 {
		goto ao
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fa
	if fa != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ao:
	fb = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fb {
		goto ap
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fc
	if fc != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ap:
	bf = 0
	b0 = 17
	j5 = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[482])))
	aU = Fn6853(m, j6)
	a = m.M
	if aU == bf {
		hl = b0
		hm = T
		hn = bf
		ho = r
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aU
	j7 = m.G27
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = j7
	aV = m.Env.PyTuple_FromArray(m, c+48, int32(2))
	a = m.M
	if aV == 0 {
		O = b0
		I = T
		P = aU
		Q = bf
		R = 0
		S = r
		goto h
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fd {
		goto aq
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fe
	if fe != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aq:
	j8 = m.G13
	aW = Fn6854(m, j8, aV)
	a = m.M
	if aW == 0 {
		A = b0
		B = T
		C = bf
		D = aV
		E = r
		goto f
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ff {
		goto ar
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fg
	if fg != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
ar:
	N = Fn6855(m, T, aW)
	a = m.M
	if N == 0 {
		O = b0
		I = T
		P = aW
		Q = bf
		R = 0
		S = r
		goto h
	}
	fh = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fh {
		goto as
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fi
	if fi != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
as:
	fj = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fj {
		goto at
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fk
	if fk != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
at:
	j9 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[482])))
	au = Fn6853(m, ka)
	a = m.M
	if au == 0 {
		hk = N
		goto ae
	}
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[482])))
	aX = Fn6853(m, kc)
	a = m.M
	if aX == 0 {
		hg = au
		hh = N
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aX
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = au
	kd = m.G27
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = kd
	aY = m.Env.PyTuple_FromArray(m, c+48, int32(3))
	a = m.M
	if aY == 0 {
		O = 17
		I = aX
		P = au
		Q = 0
		R = N
		S = r
		goto h
	}
	fl = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fl {
		goto au
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fm
	if fm != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
au:
	fn = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fn {
		goto av
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fo
	if fo != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
av:
	ke = m.G13
	aZ = Fn6854(m, ke, aY)
	a = m.M
	if aZ == 0 {
		i = 17
		j = aY
		k = N
		l = r
		goto c
	}
	fp = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fp {
		goto aw
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fq
	if fq != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aw:
	a0 = Fn6855(m, N, aZ)
	a = m.M
	if a0 == 0 {
		hi = aZ
		hj = N
		goto af
	}
	fr = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fr {
		goto ax
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fs
	if fs != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ax:
	ft = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ft {
		goto ay
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fu
	if fu != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ay:
	a1 = Fn6854(m, r, a0)
	a = m.M
	if a1 == 0 {
		f = 17
		g = a0
		h = r
		goto b
	}
	fv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fv {
		goto az
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fw
	if fw != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
az:
	fx = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fx {
		goto aA
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fy
	if fy != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aA:
	fz = 0
	fA = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[459])))
	kg = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[496])))
	kh = m.Env.PyDict_SetItem(m, kf, kg, a1)
	a = m.M
	if !(fz <= kh) {
		fB = 0
		A = 17
		B = a1
		C = fz
		D = fB
		E = fB
		goto f
	}
	fC = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fC {
		goto k
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fD
	if fD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	goto k
bu:
	fE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fE {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = fE + 1
bv:
	b1 = 20
	p = Fn6856(m, o)
	a = m.M
	if p == 0 {
		fF = 0
		A = b1
		B = o
		C = o
		D = fF
		E = fF
		goto f
	}
	fG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fG {
		goto aB
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fH
	if fH != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aB:
	fI = 0
	t = Fn6857(m, p)
	a = m.M
	if t == 0 {
		fJ = 0
		O = b1
		I = o
		P = fI
		Q = fJ
		R = fJ
		S = p
		goto h
	}
	cx = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[497])))
	kj = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[498])))
	kk = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[499])))
	s = Fn6858(m, t, p, fK, fK, kj, kk)
	a = m.M
	if s == 0 {
		O = b1
		I = o
		P = fI
		Q = t
		R = 0
		S = p
		goto h
	}
	if p == o {
		goto bw
	}
	fL = 0
	kl = m.G1
	km = m.Env.PyDict_SetItemString(m, s, kl+96495, o)
	a = m.M
	if km < fL {
		O = b1
		I = o
		P = fL
		Q = t
		R = s
		S = p
		goto h
	}
bw:
	fM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fM {
		goto aC
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fN
	if fN != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aC:
	U = m.Env.PyDict_New(m)
	a = m.M
	if U == 0 {
		i = 25
		j = t
		k = s
		l = p
		goto c
	}
	fO = 25
	fP = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[500])))
	ko = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[501])))
	kp = m.Env.PyDict_SetItem(m, U, kn, ko)
	a = m.M
	if kp < 0 {
		A = fO
		B = U
		C = t
		D = s
		E = p
		goto f
	}
	bg = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[502])))
	kr = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[498])))
	ks = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[459])))
	kt = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[503])))
	V = Fn6859(m, bg+865824, kq, kr, ks, kt)
	a = m.M
	if V == 0 {
		A = fO
		B = U
		C = t
		D = s
		E = p
		goto f
	}
	ku = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+76)) = U
	bh = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bh {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bh + 1
	if bh == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bh
	if bh != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
p:
	kv = *(*int32)(unsafe.Add(a, uint32(s)+4))
	kw = m.G16
	kx = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[504])))
	if kv != kw {
		goto bx
	}
	ky = m.Env.PyDict_SetItem(m, s, fQ, V)
	a = m.M
	fR = ky
by:
	if 0 <= fR {
		goto bz
	}
	a3 = 25
	a4 = V
	a5 = t
	a6 = s
	a7 = p
	goto m
bx:
	kz = m.Env.PyObject_SetItem(m, s, fQ, V)
	a = m.M
	fR = kz
	goto by
bz:
	fS = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fS {
		goto aD
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fT
	if fT != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aD:
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[497])))
	av = Fn6860(m, t, kB, p, s)
	a = m.M
	if av == 0 {
		i = 20
		j = t
		k = s
		l = p
		goto c
	}
	kC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	fU = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[459])))
	kE = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[497])))
	kF = m.Env.PyDict_SetItem(m, kD, kE, av)
	a = m.M
	if !(0 <= kF) {
		a3 = 20
		a4 = av
		a5 = t
		a6 = s
		a7 = p
		goto m
	}
	fV = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fV {
		goto aE
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fW
	if fW != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aE:
	fX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fX {
		goto aF
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fY
	if fY != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aF:
	fZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fZ {
		goto aG
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = f0
	if f0 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aG:
	f1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f1 {
		goto aH
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = f2
	if f2 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aH:
	f3 = 0
	cy = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[462])))
	f4 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[505])))
	kH = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[498])))
	b = Fn6858(m, f3, kG, f4, f4, kH, f3)
	a = m.M
	if b == 0 {
		d = 1
		e = 29
		goto a
	}
	kI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kJ = m.G16
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[462])))
	f7 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[506])))
	if kI != kJ {
		goto bA
	}
	kK = m.Env.PyDict_SetItem(m, b, f7, f6)
	a = m.M
	f8 = kK
bB:
	cz = 0
	if cz <= f8 {
		goto bC
	}
	f = 35
	g = cz
	h = b
	goto b
bA:
	kL = m.Env.PyObject_SetItem(m, b, f7, f6)
	a = m.M
	f8 = kL
	goto bB
bC:
	cA = 37
	W = m.Env.PyDict_New(m)
	a = m.M
	if W == 0 {
		f = cA
		g = cz
		h = b
		goto b
	}
	f9 = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[500])))
	kN = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[495])))
	kO = m.Env.PyDict_SetItem(m, W, kM, kN)
	a = m.M
	if !(0 <= kO) {
		f = cA
		g = W
		h = b
		goto b
	}
	bi = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[507])))
	kQ = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[498])))
	kR = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[459])))
	kS = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[508])))
	X = Fn6859(m, bi+865840, kP, kQ, kR, kS)
	a = m.M
	if X == 0 {
		f = cA
		g = W
		h = b
		goto b
	}
	kT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+76)) = W
	bj = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bj {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bj + 1
	if bj == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bj
	if bj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
q:
	kU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kV = m.G16
	kW = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[509])))
	if kU != kV {
		goto bD
	}
	kX = m.Env.PyDict_SetItem(m, b, ga, X)
	a = m.M
	gb = kX
bE:
	gc = 0
	if gc <= gb {
		goto bF
	}
	i = 37
	j = gc
	k = X
	l = b
	goto c
bD:
	kY = m.Env.PyObject_SetItem(m, b, ga, X)
	a = m.M
	gb = kY
	goto bE
bF:
	gd = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gd {
		goto aI
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ge
	if ge != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aI:
	Y = m.Env.PyDict_New(m)
	a = m.M
	if Y == 0 {
		f = 50
		g = 0
		h = b
		goto b
	}
	gf = 50
	gg = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[500])))
	k0 = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[501])))
	k1 = m.Env.PyDict_SetItem(m, Y, kZ, k0)
	a = m.M
	if !(0 <= k1) {
		i = gf
		j = 0
		k = Y
		l = b
		goto c
	}
	bk = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[510])))
	k3 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[498])))
	k4 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[459])))
	k5 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[511])))
	Z = Fn6859(m, bk+865856, k2, k3, k4, k5)
	a = m.M
	if Z == 0 {
		i = gf
		j = 0
		k = Y
		l = b
		goto c
	}
	k6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+76)) = Y
	bl = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bl {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bl + 1
	if bl == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bl
	if bl != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
r:
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k8 = m.G16
	k9 = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[512])))
	if k7 != k8 {
		goto bG
	}
	la = m.Env.PyDict_SetItem(m, b, gh, Z)
	a = m.M
	gi = la
bH:
	if 0 <= gi {
		goto bI
	}
	f = 50
	g = Z
	h = b
	goto b
bG:
	lb = m.Env.PyObject_SetItem(m, b, gh, Z)
	a = m.M
	gi = lb
	goto bH
bI:
	gj = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gj {
		goto aJ
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gk
	if gk != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aJ:
	b2 = 54
	F = m.Env.PyDict_New(m)
	a = m.M
	if F == 0 {
		f = b2
		g = 0
		h = b
		goto b
	}
	gl = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[513])))
	ld = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[482])))
	le = m.Env.PyDict_SetItem(m, F, lc, ld)
	a = m.M
	if le < 0 {
		f = b2
		g = F
		h = b
		goto b
	}
	gm = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[500])))
	lg = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[501])))
	lh = m.Env.PyDict_SetItem(m, F, lf, lg)
	a = m.M
	if lh < 0 {
		f = b2
		g = F
		h = b
		goto b
	}
	bm = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[514])))
	lj = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[498])))
	lk = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[459])))
	ll = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[515])))
	aa = Fn6859(m, bm+865872, li, lj, lk, ll)
	a = m.M
	if aa == 0 {
		f = b2
		g = F
		h = b
		goto b
	}
	lm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+76)) = F
	bn = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bn {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bn + 1
	if bn == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bn
	if bn != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	ln = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lo = m.G16
	lp = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[516])))
	if ln != lo {
		goto bJ
	}
	lq = m.Env.PyDict_SetItem(m, b, gn, aa)
	a = m.M
	gp = lq
bK:
	gq = 0
	if gq <= gp {
		goto bL
	}
	i = 54
	j = gq
	k = aa
	l = b
	goto c
bJ:
	lr = m.Env.PyObject_SetItem(m, b, gn, aa)
	a = m.M
	gp = lr
	goto bK
bL:
	gr = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gr {
		goto aK
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gs
	if gs != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aK:
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		f = 59
		g = 0
		h = b
		goto b
	}
	gt = 0
	cB = 59
	gu = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[517])))
	lt = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[501])))
	lu = m.Env.PyDict_SetItem(m, G, ls, lt)
	a = m.M
	if lu < gt {
		i = cB
		j = gt
		k = G
		l = b
		goto c
	}
	gv = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[500])))
	lw = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[501])))
	lx = m.Env.PyDict_SetItem(m, G, lv, lw)
	a = m.M
	if !(0 <= lx) {
		i = cB
		j = 0
		k = G
		l = b
		goto c
	}
	bo = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[518])))
	lz = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[498])))
	lA = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[459])))
	lB = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[519])))
	ab = Fn6859(m, bo+865888, ly, lz, lA, lB)
	a = m.M
	if ab == 0 {
		i = cB
		j = 0
		k = G
		l = b
		goto c
	}
	lC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+76)) = G
	bp = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bp {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bp + 1
	if bp == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bp
	if bp != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
t:
	lD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lE = m.G16
	lF = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[520])))
	if lD != lE {
		goto bM
	}
	lG = m.Env.PyDict_SetItem(m, b, gw, ab)
	a = m.M
	gx = lG
bN:
	if 0 <= gx {
		goto bO
	}
	f = 59
	g = ab
	h = b
	goto b
bM:
	lH = m.Env.PyObject_SetItem(m, b, gw, ab)
	a = m.M
	gx = lH
	goto bN
bO:
	gy = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gy {
		goto aL
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gz
	if gz != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aL:
	bq = 62
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		f = bq
		g = 0
		h = b
		goto b
	}
	gA = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[521])))
	lJ = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[522])))
	lK = m.Env.PyDict_SetItem(m, v, lI, lJ)
	a = m.M
	if lK < 0 {
		f = bq
		g = v
		h = b
		goto b
	}
	gB = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[523])))
	lM = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[482])))
	lN = m.Env.PyDict_SetItem(m, v, lL, lM)
	a = m.M
	if lN < 0 {
		f = bq
		g = v
		h = b
		goto b
	}
	gC = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[500])))
	lP = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[524])))
	lQ = m.Env.PyDict_SetItem(m, v, lO, lP)
	a = m.M
	if lQ < 0 {
		f = bq
		g = v
		h = b
		goto b
	}
	br = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[525])))
	lS = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[498])))
	lT = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[459])))
	lU = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[526])))
	ac = Fn6859(m, br+865904, lR, lS, lT, lU)
	a = m.M
	if ac == 0 {
		f = bq
		g = v
		h = b
		goto b
	}
	lV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+76)) = v
	bs = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bs {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bs + 1
	if bs == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bs
	if bs != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	lW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lX = m.G16
	lY = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[527])))
	if lW != lX {
		goto bP
	}
	lZ = m.Env.PyDict_SetItem(m, b, gD, ac)
	a = m.M
	gE = lZ
bQ:
	gF = 0
	if gF <= gE {
		goto bR
	}
	i = 62
	j = gF
	k = ac
	l = b
	goto c
bP:
	l1 = m.Env.PyObject_SetItem(m, b, gD, ac)
	a = m.M
	gE = l1
	goto bQ
bR:
	gG = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gG {
		goto aM
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gH
	if gH != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aM:
	ad = m.Env.PyDict_New(m)
	a = m.M
	if ad == 0 {
		f = 75
		g = 0
		h = b
		goto b
	}
	gI = 75
	gJ = m.G1
	l2 = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[500])))
	l3 = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[496])))
	l4 = m.Env.PyDict_SetItem(m, ad, l2, l3)
	a = m.M
	if !(0 <= l4) {
		i = gI
		j = 0
		k = ad
		l = b
		goto c
	}
	bt = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[528])))
	l6 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[498])))
	l7 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[459])))
	l8 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[529])))
	ae = Fn6859(m, bt+865920, l5, l6, l7, l8)
	a = m.M
	if ae == 0 {
		i = gI
		j = 0
		k = ad
		l = b
		goto c
	}
	l9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+76)) = ad
	bu = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bu {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bu + 1
	if bu == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bu
	if bu != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
v:
	ma = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mb = m.G16
	mc = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[530])))
	if ma != mb {
		goto bS
	}
	md = m.Env.PyDict_SetItem(m, b, gK, ae)
	a = m.M
	gL = md
bT:
	if 0 <= gL {
		goto bU
	}
	f = 75
	g = ae
	h = b
	goto b
bS:
	me = m.Env.PyObject_SetItem(m, b, gK, ae)
	a = m.M
	gL = me
	goto bT
bU:
	gM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gM {
		goto aN
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gN
	if gN != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aN:
	cC = 83
	af = m.Env.PyDict_New(m)
	a = m.M
	if af == 0 {
		f = cC
		g = 0
		h = b
		goto b
	}
	gO = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[500])))
	mg = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[501])))
	mh = m.Env.PyDict_SetItem(m, af, mf, mg)
	a = m.M
	if mh < 0 {
		f = cC
		g = af
		h = b
		goto b
	}
	bv = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[531])))
	mj = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[498])))
	mk = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[459])))
	ml = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[532])))
	ag = Fn6859(m, bv+865936, mi, mj, mk, ml)
	a = m.M
	if ag == 0 {
		f = cC
		g = af
		h = b
		goto b
	}
	mm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+76)) = af
	bw = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bw {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bw + 1
	if bw == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bw
	if bw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
w:
	mn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mo = m.G16
	mp = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[533])))
	if mn != mo {
		goto bV
	}
	mq = m.Env.PyDict_SetItem(m, b, gP, ag)
	a = m.M
	gQ = mq
bW:
	gR = 0
	if gR <= gQ {
		goto bX
	}
	i = 83
	j = gR
	k = ag
	l = b
	goto c
bV:
	mr = m.Env.PyObject_SetItem(m, b, gP, ag)
	a = m.M
	gQ = mr
	goto bW
bX:
	gS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gS {
		goto aO
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gT
	if gT != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aO:
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		f = 86
		g = 0
		h = b
		goto b
	}
	gU = 86
	gV = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[500])))
	mt = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[501])))
	mu = m.Env.PyDict_SetItem(m, ah, ms, mt)
	a = m.M
	if !(0 <= mu) {
		i = gU
		j = 0
		k = ah
		l = b
		goto c
	}
	bx = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[534])))
	mw = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[498])))
	mx = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[459])))
	my = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[535])))
	ai = Fn6859(m, bx+865952, mv, mw, mx, my)
	a = m.M
	if ai == 0 {
		i = gU
		j = 0
		k = ah
		l = b
		goto c
	}
	mz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+76)) = ah
	by = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < by {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = by + 1
	if by == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = by
	if by != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
x:
	mA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mB = m.G16
	mC = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[504])))
	if mA != mB {
		goto bY
	}
	mD = m.Env.PyDict_SetItem(m, b, gW, ai)
	a = m.M
	gX = mD
bZ:
	if 0 <= gX {
		goto b0
	}
	f = 86
	g = ai
	h = b
	goto b
bY:
	mE = m.Env.PyObject_SetItem(m, b, gW, ai)
	a = m.M
	gX = mE
	goto bZ
b0:
	gY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gY {
		goto aP
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gZ
	if gZ != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aP:
	g0 = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[462])))
	mG = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[505])))
	g1 = 29
	mH = m.G8
	aw = Fn6860(m, mH, mG, mF, b)
	a = m.M
	if aw == 0 {
		f = g1
		g = 0
		h = b
		goto b
	}
	mI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	g2 = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[459])))
	mK = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[505])))
	mL = m.Env.PyDict_SetItem(m, mJ, mK, aw)
	a = m.M
	if mL < 0 {
		f = g1
		g = aw
		h = b
		goto b
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < g3 {
		goto aQ
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = g4
	if g4 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aQ:
	g5 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g5 {
		goto aR
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g6
	if g6 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aR:
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		d = 1
		e = 90
		goto a
	}
	g7 = 0
	cD = 90
	g8 = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[536])))
	mN = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[482])))
	mO = m.Env.PyDict_SetItem(m, H, mM, mN)
	a = m.M
	if mO < g7 {
		f = cD
		g = g7
		h = H
		goto b
	}
	g9 = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[500])))
	mQ = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[501])))
	mR = m.Env.PyDict_SetItem(m, H, mP, mQ)
	a = m.M
	if !(0 <= mR) {
		f = cD
		g = 0
		h = H
		goto b
	}
	bz = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[537])))
	mT = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[498])))
	mU = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[459])))
	mV = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[538])))
	am = Fn6859(m, bz+865968, mS, mT, mU, mV)
	a = m.M
	if am == 0 {
		f = cD
		g = 0
		h = H
		goto b
	}
	mW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+76)) = H
	bA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bA {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bA + 1
	if bA == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bA
	if bA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
y:
	ha = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[459])))
	mY = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[537])))
	mZ = m.Env.PyDict_SetItem(m, mX, mY, am)
	a = m.M
	if !(0 <= mZ) {
		bN = 90
		bO = am
		goto H
	}
	hb = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hb {
		goto aS
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hc
	if hc != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aS:
	a2 = m.Env.PyDict_New(m)
	a = m.M
	if a2 == 0 {
		goto d
	}
	hd = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[459])))
	m1 = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[539])))
	m2 = m.Env.PyDict_SetItem(m, m0, m1, a2)
	a = m.M
	if !(0 <= m2) {
		bN = 1
		bO = a2
		goto H
	}
	he = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < he {
		goto g
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = hf
	if hf != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	goto g
aX:
	na = m.Env.PyErr_Occurred(m)
	a = m.M
	if na != 0 {
		goto g
	}
	nb = m.G1
	nc = m.G3
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	m.Env.PyErr_SetString(m, nd, nb+35905)
	a = m.M
	goto g
aZ:
	hL = 0
	goto a0
}
func Fn7696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dO, i4, b, i5, cO, cP, dP, i6, i7, ao, b1, i8, i9, ja, b2, dQ int32
	var f, jb, bn, jc, A, dR, b3, jd, je, jf, dS, dT, cQ, jg, jh, ji int32
	var jj, dU, B, jk, jl, jm, jn, jo, cR, dV, dW, dX, dY, dZ, d0, jp int32
	var jq, jr, js, d1, b4, jt, ju, jv, d2, C, jw, d3, cS, b5, jx, jy int32
	var jz, d4, L, d5, jA, jB, d6, jC, jD, cT, d7, d8, d9, ea, bo, eb int32
	var ec, ed, ee, ef, jE, jF, bp, eg, eh, b6, ei, ej, bq, jG, jH, e int32
	var cU, jI, jJ, ek, jK, a3, el, jL, jM, c, br, em, en, N, eo, jN int32
	var jO, jP, cV, jQ, ep, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1 int32
	var j2, bs, D, cW, j3, eq, j4, j5, j6, j7, j8, j9, ka, kb, kc, kd int32
	var ke, b7, E, kf, kg, er, kh, ki, es, et, eu, ev, ew, d, b8, ex int32
	var ey, ez, eA, eB, kj, cX, kk, bt, eC, eD, kl, km, kn, eE, ap, cY int32
	var eF, eG, eH, ko, eI, kp, cZ, kq, bu, eJ, eK, kr, ks, kt, eL, F int32
	var eM, ku, kv, kw, kx, l, eN, eO, eP, c0, ky, eQ, kz, kA, kB, kC int32
	var kD, kE, kF, kG, kH, kI, kJ, b9, kK, c1, kL, bv, eR, eS, kM, kN int32
	var kO, eT, aq, eU, eV, eW, eX, eY, eZ, kP, c2, kQ, bw, e0, e1, kR int32
	var kS, kT, e2, G, e3, kU, kV, kW, kX, a4, e4, e5, kY, kZ, bx, by int32
	var e6, e7, c3, c4, e8, e9, ar, O, ca, cb, fa, fb, fc, fd, fe, ff int32
	var fg, c5, fh, k0, c6, k1, bz, fi, fj, k2, k3, k4, fk, as, cc, fl int32
	var fm, fn, fo, k5, c7, k6, bA, fp, fq, k7, k8, k9, fr, H, fs, la int32
	var lb, lc, ld, g, ft, fu, fv, c8, le, fw, lf, lg, lh, li, lj, lk int32
	var ll, lm, ln, lo, lp, cd, lq, lr, ce, ls, lt, lu, cf, fx, lv, lw int32
	var lx, fy, ly, v, c9, da, lz, lA, a5, db, o, fz, fA, dc, lB, fB int32
	var fC, lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, cg, fD, lN, dd int32
	var ch, fE, x, fF, lO, lP, lQ, fG, bB, fH, fI, lR, lS, de, df, fJ int32
	var fK, fL, fM, dg, fN, bC, fO, bD, fP, fQ, fR, fS, ci, bE, fT, fU int32
	var fV, fW, fX, lT, lU, a6, fY, fZ, f0, f1, cj, f2, lV, lW, lX, f3 int32
	var lY, I, f4, lZ, l4, l5, f5, bF, f6, l6, l7, dh, di, f7, f8, f9 int32
	var ga, bG, gb, dj, gc, bH, gd, ge, gf, gg, ck, bI, gh, gi, l8, l9 int32
	var P, ma, gj, mb, gk, mc, md, at, gl, gm, gn, gp, me, mf, mg, Q int32
	var gq, gr, gs, mh, gt, mi, gu, mj, mk, n, gv, gw, bJ, gx, gy, gz int32
	var gA, gB, ml, mm, mn, mo, gC, cl, mp, mq, mr, gD, J, ms, gE, dk int32
	var cm, mt, mu, mv, gF, R, gG, mw, mx, gH, my, mz, dl, gI, gJ, gK int32
	var gL, bK, gM, gN, gO, gP, bL, mA, mB, bM, gQ, gR, cn, gS, gT, gU int32
	var w, gV, mC, dm, mD, bN, gW, gX, mE, mF, mG, gY, au, p, gZ, g0 int32
	var dn, mH, g1, g2, mI, mJ, mK, mL, mM, mN, mO, mP, mQ, mR, mS, co int32
	var mT, do, cp, g3, y, cq, mU, mV, mW, mX, g4, cr, mY, mZ, m0, g5 int32
	var dp, dq, dr, g6, av, g7, g8, g9, ha, hb, m1, ds, m2, bO, hc, hd int32
	var m3, m4, m5, he, aw, hf, m6, ax, hg, m7, m8, cs, hh, hi, hj, hk int32
	var hl, hm, hn, ho, dt, hp, hq, hr, hs, ht, hu, m9, na, bP, bQ, hv int32
	var hw, du, dv, hx, hy, ct, ay, bR, cu, hz, hA, hB, hC, hD, hE, hF int32
	var hG, hH, K, dw, nb, nc, nd, hI, ne, nf, hJ, hK, hL, hM, hN, az int32
	var hO, hP, hQ, ng, dx, nh, bS, hR, hS, ni, nj, nk, hT, aA, hU, nl int32
	var aB, hV, nm, nn, cv, hW, hX, hY, hZ, h0, h1, h2, h3, dy, h4, h5 int32
	var h6, h7, h8, h9, no, np, bT, bU, ia, ib, dz, dA, ic, id, cw, S int32
	var aC, cx, ie, ig, ih, ii, ij, ik, dB, dC, dD, dE, dF, dG, dH, il int32
	var im, in, io, ip, dI, iq, ir, dJ, cy, cz, cA, cB, cC, cD, is, a7 int32
	var a8, a9, ba, bb, bc, bd, be, it, iu, T, U, V, W, X, Y, Z int32
	var aD, aE, aF, aG, aH, aI, aJ, iv, iw, dK, dL, ix, h, i, j, k int32
	var q, r, s, t, u, iy, z, iz, dM, aK, aL, aM, aN, aO, aP, iA int32
	var iB, iC, bf, iD, iE, iF, iG, iH, iI, iJ, iK, iL, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, cE, cF, cG, cH, cI, cJ, cK, cL, iM, iN, bg, bh int32
	var bi, bj, bk, bl, bm, aa, ab, ac, ad, ae, af, ag, iO, iP, bV, bW int32
	var bX, cM, bY, bZ, iQ, dN, ah, ai, aj, ak, al, am, iR, iS, aY, aZ int32
	var a0, a1, a2, iT, iU, iV, iW, iX, iY, iZ, i0, an, cN, i1, i2, i3 int32
	var b0 int32
	var nq int64
	_, _, _, _, _, _, _, _ = ja, jf, jr, jP, lx, lX, mg, mn
	dO = 0
	i4 = m.G0
	b = i4 - 224
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dO
	i5 = m.G1
	nq = *(*int64)(unsafe.Add(a, uint32(i5)+uint32(_consts[540])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = nq
	if l3 == dO {
		goto K
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cO < 0 {
		goto d
	}
	if cO == 0 {
		goto K
	}
	switch l2 {
	case 0:
		goto L
	case 1:
		goto bj
	default:
	}
bk:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	b3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b3 + 41710
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b3 + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b3 + 124857
	jd = m.G15
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = m.Env.PyErr_Format(m, je, b3+124398, b+96)
	a = m.M
d:
	i3 = m.G1
	Fn7645(m, i3+41672, 265, i3+3107)
	a = m.M
	b0 = 0
l:
	m.G0 = b + 224
	return b0
i:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cN == 0 {
		b0 = an
		goto l
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < i1 {
		b0 = an
		goto l
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = i2
	if i2 != 0 {
		b0 = an
		goto l
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
	b0 = an
	goto l
m:
	if aZ == 0 {
		goto q
	}
	iT = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < iT {
		goto q
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = iU
	if iU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
q:
	if a1 == 0 {
		goto r
	}
	iV = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < iV {
		goto r
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = iW
	if iW != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
r:
	if a0 == 0 {
		goto s
	}
	iX = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < iX {
		goto s
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = iY
	if iY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
s:
	if a2 == 0 {
		an = aY
		goto i
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < iZ {
		an = aY
		goto i
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = i0
	if i0 != 0 {
		an = aY
		goto i
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	an = aY
	goto i
e:
	iR = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < iR {
		aY = ah
		aZ = ai
		a0 = aj
		a1 = ak
		a2 = am
		goto m
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = iS
	if iS != 0 {
		aY = ah
		aZ = ai
		a0 = aj
		a1 = ak
		a2 = am
		goto m
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	aY = ah
	aZ = ai
	a0 = aj
	a1 = ak
	a2 = am
	goto m
n:
	iQ = m.G1
	Fn7645(m, iQ+41672, cM, iQ+3107)
	a = m.M
	dN = 0
	if bY == dN {
		aY = dN
		aZ = bV
		a0 = bW
		a1 = bX
		a2 = bZ
		goto m
	}
	ah = dN
	ai = bV
	aj = bW
	ak = bX
	al = bY
	am = bZ
	goto e
f:
	iO = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < iO {
		bV = ab
		bW = ac
		bX = ad
		cM = ae
		bY = af
		bZ = ag
		goto n
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = iP
	if iP != 0 {
		bV = ab
		bW = ac
		bX = ad
		cM = ae
		bY = af
		bZ = ag
		goto n
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	bV = ab
	bW = ac
	bX = ad
	cM = ae
	bY = af
	bZ = ag
	goto n
j:
	if bg == 0 {
		bV = bh
		bW = bi
		bX = bj
		cM = bk
		bY = bl
		bZ = bm
		goto n
	}
	aa = bg
	ab = bh
	ac = bi
	ad = bj
	ae = bk
	af = bl
	ag = bm
	goto f
M:
	iM = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < iM {
		bg = cE
		bh = cF
		bi = cG
		bj = cH
		bk = cI
		bl = cJ
		bm = cL
		goto j
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = iN
	if iN != 0 {
		bg = cE
		bh = cF
		bi = cG
		bj = cH
		bk = cI
		bl = cJ
		bm = cL
		goto j
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
	bg = cE
	bh = cF
	bi = cG
	bj = cH
	bk = cI
	bl = cJ
	bm = cL
	goto j
g:
	if aW == 0 {
		bg = aQ
		bh = aR
		bi = aS
		bj = aT
		bk = aU
		bl = aV
		bm = aX
		goto j
	}
	cE = aQ
	cF = aR
	cG = aS
	cH = aT
	cI = aU
	cJ = aV
	cK = aW
	cL = aX
	goto M
N:
	m.Env.X_Py_Dealloc(m, iE)
	a = m.M
	aQ = iD
	aR = iF
	aS = iG
	aT = iH
	aU = iI
	aV = iJ
	aW = iK
	aX = iL
	goto g
k:
	iA = *(*int32)(unsafe.Add(a, uint32(aK)))
	if iA <= 1073741823 {
		goto bl
	}
	iB = 0
	aQ = iB
	aR = aL
	aS = 0
	aT = aM
	aU = aN
	aV = aO
	aW = aP
	aX = iB
	goto g
O:
	dM = 0
	aK = C
	aL = dM
	aM = dM
	aN = d3
	aO = cS
	aP = dM
	goto k
c:
	iz = m.G1
	Fn7645(m, iz+41672, z, iz+3107)
	a = m.M
	an = 0
	goto i
bm:
	bq = 0
	jG = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[542])))
	e = Fn7642(m, jH, bq, bq, bq, bq)
	a = m.M
	if e != 0 {
		goto bn
	}
	z = 279
	goto c
P:
	dZ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if dZ != 0 {
		goto bo
	}
	d0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d0 + 64591
	jp = m.G11
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = m.Env.PyErr_Format(m, jq, d0+62460, b)
	a = m.M
	z = 277
	goto c
t:
	dY = f
	goto P
Q:
	if dX == 0 {
		goto bm
	}
	goto t
o:
	dU = 276
	B = m.Env.PyObject_RichCompare(m, f, bn, int32(2))
	a = m.M
	if B == 0 {
		z = dU
		goto c
	}
	jk = m.G18
	if B == jk {
		goto R
	}
	jl = m.G17
	if B == jl {
		goto R
	}
	jm = m.G5
	if B != jm {
		goto bp
	}
R:
	jn = m.G18
	cR = base.B2i32(B == jn)
bq:
	dV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dV {
		goto S
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dW
	if dW != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
S:
	if cR < 0 {
		z = dU
		goto c
	}
	dX = cR
	goto Q
br:
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	jg = m.G10
	if cQ == jg {
		goto o
	}
	jh = m.G26
	if cQ != jh {
		goto bs
	}
	if f == bn {
		goto t
	}
	goto o
bt:
	if ao == 0 {
		goto d
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dS {
		goto d
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dT
	if dT != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto d
u:
	jb = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[541])))
	jc = m.G5
	A = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if bn != jc {
		goto br
	}
	dR = m.G5
	if f != dR {
		goto o
	}
	dY = dR
	goto P
K:
	if l2 != 1 {
		goto bk
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	dQ = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < dQ {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = dQ + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b2
	f = b2
	goto u
L:
	i6 = m.G1
	i7 = Fn7691(m, l3, l1+l2<<2, b+176, b+156, l2, cO, i6+41710)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if i7 < 0 {
		goto bt
	}
	if l2 != 0 {
		f = ao
		goto u
	}
	if ao != 0 {
		f = ao
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b+144))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	b1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b1 + 41710
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b1 + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b1 + 124857
	i8 = m.G15
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	ja = m.Env.PyErr_Format(m, i9, b1+124398, b+128)
	a = m.M
	goto d
bj:
	cP = *(*int32)(unsafe.Add(a, uint32(l1)))
	dP = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < dP {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = dP + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cP
	goto L
bs:
	ji = m.G27
	if cQ != ji {
		goto o
	}
	if f == bn {
		goto t
	}
	jj = m.Env.PyUnicode_Equal(m, f, bn)
	a = m.M
	dX = base.B2i32(jj != 0)
	goto Q
bp:
	jo = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	cR = jo
	goto bq
bo:
	js = m.G1
	d1 = 277
	b4 = m.Env.PyObject_Repr(m, dZ)
	a = m.M
	if b4 == 0 {
		z = d1
		goto c
	}
	jt = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[543])))
	ju = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	jv = m.G27
	if ju == jv {
		C = b4
		goto bw
	}
	d2 = Fn7697(m, b4, jt)
	a = m.M
	if d2 == 0 {
		z = d1
		goto c
	}
	C = d2
bw:
	jw = m.G1
	d3 = 277
	cS = 0
	b5 = m.Env.PyObject_Repr(m, dY)
	a = m.M
	if b5 == cS {
		goto O
	}
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[543])))
	jy = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	jz = m.G27
	if jy == jz {
		L = b5
		goto bx
	}
	d4 = Fn7697(m, b5, jx)
	a = m.M
	if d4 == 0 {
		goto O
	}
	L = d4
bx:
	d5 = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[544])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = jA
	jB = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[545])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = jB
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = C
	d6 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = L
	jC = *(*int32)(unsafe.Add(a, uint32(C)+8))
	jD = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cT = 25
	d7 = *(*int32)(unsafe.Add(a, uint32(L)+16))
	d8 = 31
	d9 = 2
	ea = 7
	bo = Fn7698(m, b+176, 4, jC+jD+cT, d7<<(uint(cT)%32)>>(uint(d8)%32)+int32(uint32(d7)>>(uint(d9)%32))&ea|(d6<<(uint(cT)%32)>>(uint(d8)%32)+int32(uint32(d6)>>(uint(d9)%32))&ea))
	a = m.M
	if bo == 0 {
		eb = 0
		aK = C
		aL = eb
		aM = eb
		aN = d3
		aO = cS
		aP = L
		goto k
	}
	ec = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ec {
		goto T
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ed
	if ed != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
T:
	ee = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ee {
		goto U
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ef
	if ef != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bo
	jE = m.G4
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	bp = Fn7671(m, jF, b+164, -2147483647)
	a = m.M
	eg = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < eg {
		goto V
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = eh
	if eh != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
V:
	b6 = 277
	if bp == 0 {
		z = b6
		goto c
	}
	Fn7699(m, bp)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ei {
		z = b6
		goto c
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = ej
	if ej != 0 {
		z = b6
		goto c
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	z = b6
	goto c
bn:
	cU = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[546])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = jI
	jJ = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[547])))
	ek = 1
	jK = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[548])))
	a3 = Fn7642(m, jJ, b+176, ek, jK, ek)
	a = m.M
	if a3 != 0 {
		goto by
	}
	dK = 281
	dL = bq
W:
	ix = 0
	h = dK
	i = dL
	j = ix
	k = ix
a:
	q = h
	r = i
	s = j
	t = k
	u = 0
b:
	iy = m.G1
	Fn7645(m, iy+41672, q, iy+3107)
	a = m.M
	ah = 0
	ai = r
	aj = s
	ak = t
	al = e
	am = u
	goto e
by:
	el = 0
	jL = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[546])))
	c = Fn7643(m, a3, jM)
	a = m.M
	if c != 0 {
		goto bz
	}
	iq = a3
	ir = 281
bA:
	dJ = 0
	cy = dJ
	cz = iq
	cA = el
	cB = dJ
	cC = ir
	cD = dJ
v:
	is = 0
	a7 = is
	a8 = cy
	a9 = cz
	ba = cA
	bb = cB
	bc = cC
	bd = is
	be = cD
w:
	it = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < it {
		T = a7
		U = a8
		V = ba
		W = bb
		X = bc
		Y = bd
		Z = be
		goto h
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = iu
	if iu != 0 {
		T = a7
		U = a8
		V = ba
		W = bb
		X = bc
		Y = bd
		Z = be
		goto h
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	T = a7
	U = a8
	V = ba
	W = bb
	X = bc
	Y = bd
	Z = be
h:
	if U == 0 {
		aQ = T
		aR = c
		aS = V
		aT = W
		aU = X
		aV = e
		aW = Y
		aX = Z
		goto g
	}
	aD = T
	aE = U
	aF = V
	aG = W
	aH = X
	aI = Y
	aJ = Z
p:
	iv = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < iv {
		aQ = aD
		aR = c
		aS = aF
		aT = aG
		aU = aH
		aV = e
		aW = aI
		aX = aJ
		goto g
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = iw
	if iw == 0 {
		iD = aD
		iE = aE
		iF = c
		iG = aF
		iH = aG
		iI = aH
		iJ = e
		iK = aI
		iL = aJ
		goto N
	}
	aQ = aD
	aR = c
	aS = aF
	aT = aG
	aU = aH
	aV = e
	aW = aI
	aX = aJ
	goto g
bz:
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = br + 1
	if br == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = br
	if br != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	em = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < em {
		goto X
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = en
	if en != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
X:
	N = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if N == 0 {
		eo = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = eo + 64591
		jN = m.G11
		jO = *(*int32)(unsafe.Add(a, uint32(jN)))
		jP = m.Env.PyErr_Format(m, jO, eo+62460, b+16)
		a = m.M
		dK = 283
		dL = c
		goto W
	}
	cV = *(*int32)(unsafe.Add(a, uint32(N)+4))
	jQ = m.G27
	if cV != jQ {
		goto bB
	}
	ep = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ep {
		D = N
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ep + 1
	jR = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bs = jR
y:
	if bs != 0 {
		D = bs
		goto Y
	}
	dK = 283
	dL = c
	goto W
Y:
	cW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j3 = m.G27
	if cW != j3 {
		goto bC
	}
	eq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eq {
		E = f
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eq + 1
	E = f
Z:
	kf = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[549])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = kg
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = D
	er = *(*int32)(unsafe.Add(a, uint32(D)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = E
	kh = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ki = *(*int32)(unsafe.Add(a, uint32(E)+8))
	es = *(*int32)(unsafe.Add(a, uint32(E)+16))
	et = 25
	eu = 31
	ev = 2
	ew = 7
	d = Fn7698(m, b+212, 3, kh+ki+1, es<<(uint(et)%32)>>(uint(eu)%32)+int32(uint32(es)>>(uint(ev)%32))&ew|(er<<(uint(et)%32)>>(uint(eu)%32)+int32(uint32(er)>>(uint(ev)%32))&ew))
	a = m.M
	if d != 0 {
		goto bD
	}
	b8 = 0
	a7 = E
	a8 = b8
	a9 = D
	ba = el
	bb = b8
	bc = 283
	bd = b8
	be = b8
	goto w
bB:
	jS = m.G26
	if cV == jS {
		jT = m.G26
		jU = *(*int32)(unsafe.Add(a, uint32(jT)+44))
		jV = m.T0[jU].(func(*base.Module, int32) int32)(m, N)
		a = m.M
		bs = jV
		goto y
	}
	jW = m.G10
	if cV == jW {
		jX = m.G10
		jY = *(*int32)(unsafe.Add(a, uint32(jX)+44))
		jZ = m.T0[jY].(func(*base.Module, int32) int32)(m, N)
		a = m.M
		bs = jZ
		goto y
	}
	j0 = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[543])))
	j2 = m.Env.PyObject_Format(m, N, j1)
	a = m.M
	bs = j2
	goto y
bC:
	j4 = m.G26
	if cW != j4 {
		goto bE
	}
	j5 = m.G26
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)+44))
	j7 = m.T0[j6].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b7 = j7
aa:
	if b7 != 0 {
		E = b7
		goto Z
	}
	iq = D
	ir = 283
	goto bA
bE:
	j8 = m.G10
	if cW == j8 {
		j9 = m.G10
		ka = *(*int32)(unsafe.Add(a, uint32(j9)+44))
		kb = m.T0[ka].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		b7 = kb
		goto aa
	}
	kc = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[543])))
	ke = m.Env.PyObject_Format(m, f, kd)
	a = m.M
	b7 = ke
	goto aa
bD:
	ex = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ex {
		goto ab
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ey
	if ey != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ab:
	ez = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ez {
		goto ac
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eA
	if eA != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ac:
	eB = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[550])))
	cX = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[551])))
	kk = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	bt = m.Env.X_PyDict_GetItem_KnownHash(m, kj, cX, kk)
	a = m.M
	if bt == 0 {
		goto bF
	}
	eC = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < eC {
		ap = bt
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = eC + 1
	ap = bt
ad:
	cY = 0
	eF = m.Env.PySequence_Contains(m, ap, d)
	a = m.M
	if cY <= eF {
		goto bG
	}
	io = ap
	ip = 284
bH:
	dI = 0
	aD = cY
	aE = io
	aF = dI
	aG = d
	aH = ip
	aI = dI
	aJ = dI
	goto p
ae:
	h = 284
	i = c
	j = 0
	k = d
	goto a
bF:
	eD = m.Env.PyErr_Occurred(m)
	a = m.M
	if eD == 0 {
		goto bI
	}
	kl = m.G22
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	kn = m.Env.PyErr_GivenExceptionMatches(m, eD, km)
	a = m.M
	if kn == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	eE = Fn7700(m, cX)
	a = m.M
	if eE == 0 {
		goto ae
	}
	ap = eE
	goto ad
bG:
	eG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eG {
		goto af
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eH
	if eH != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
af:
	ko = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[550])))
	if eF != 1 {
		goto bJ
	}
	kp = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[551])))
	kq = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	bu = m.Env.X_PyDict_GetItem_KnownHash(m, eI, cZ, kq)
	a = m.M
	if bu == 0 {
		goto bK
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < eJ {
		F = bu
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = eJ + 1
	F = bu
ag:
	eM = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ku = m.G16
	if eM == ku {
		goto bL
	}
	kv = m.G35
	if eM != kv {
		goto bM
	}
bL:
	kw = Fn7701(m, F, d)
	a = m.M
	l = kw
bN:
	if l != 0 {
		goto bO
	}
	io = F
	ip = 285
	goto bH
ah:
	h = 285
	i = c
	j = 0
	k = d
	goto a
ai:
	aD = il
	aE = e
	aF = l
	aG = d
	aH = im
	aI = in
	aJ = 0
	goto p
aj:
	il = 0
	im = 288
	in = az
	goto ai
ak:
	dH = 0
	if dD == dH {
		T = dB
		U = dC
		V = dE
		W = d
		X = dF
		Y = dG
		Z = dH
		goto h
	}
	a7 = dB
	a8 = dC
	a9 = dD
	ba = dE
	bb = d
	bc = dF
	bd = dG
	be = dH
	goto w
z:
	dw = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[552])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = nb
	nc = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[553])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = nc
	nd = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[554])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = nd
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d
	hI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = K
	ne = *(*int32)(unsafe.Add(a, uint32(d)+8))
	nf = *(*int32)(unsafe.Add(a, uint32(K)+8))
	hJ = *(*int32)(unsafe.Add(a, uint32(K)+16))
	hK = 25
	hL = 31
	hM = 2
	hN = 7
	az = Fn7698(m, b+176, 5, ne+nf+24, hJ<<(uint(hK)%32)>>(uint(hL)%32)+int32(uint32(hJ)>>(uint(hM)%32))&hN|(hI<<(uint(hK)%32)>>(uint(hL)%32)+int32(uint32(hI)>>(uint(hM)%32))&hN))
	a = m.M
	if az != 0 {
		goto bP
	}
	cy = e
	cz = K
	cA = l
	cB = d
	cC = 287
	cD = 0
	goto v
bJ:
	kK = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[555])))
	kL = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	bv = m.Env.X_PyDict_GetItem_KnownHash(m, eI, c1, kL)
	a = m.M
	if bv == 0 {
		goto bQ
	}
	eR = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < eR {
		aq = bv
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = eR + 1
	aq = bv
al:
	eU = 0
	eV = m.Env.PySequence_Contains(m, aq, d)
	a = m.M
	if eU <= eV {
		goto bR
	}
	aa = aq
	ab = c
	ac = eU
	ad = d
	ae = 292
	af = e
	ag = 0
	goto f
bK:
	eK = m.Env.PyErr_Occurred(m)
	a = m.M
	if eK == 0 {
		goto bS
	}
	kr = m.G22
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	kt = m.Env.PyErr_GivenExceptionMatches(m, eK, ks)
	a = m.M
	if kt == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bS:
	eL = Fn7700(m, cZ)
	a = m.M
	if eL == 0 {
		goto ah
	}
	F = eL
	goto ag
bM:
	kx = m.Env.PyObject_GetItem(m, F, d)
	a = m.M
	l = kx
	goto bN
bO:
	eN = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eN {
		goto am
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eO
	if eO != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
am:
	eP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eP {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eP + 1
bT:
	c0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ky = m.G27
	if c0 != ky {
		goto bU
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eQ {
		K = l
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = eQ + 1
	K = l
	goto z
bU:
	kz = m.G26
	if c0 != kz {
		goto bV
	}
	kA = m.G26
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+44))
	kC = m.T0[kB].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b9 = kC
an:
	if b9 != 0 {
		K = b9
		goto z
	}
	il = cY
	im = 287
	in = 0
	goto ai
bV:
	kD = m.G10
	if c0 == kD {
		kE = m.G10
		kF = *(*int32)(unsafe.Add(a, uint32(kE)+44))
		kG = m.T0[kF].(func(*base.Module, int32) int32)(m, l)
		a = m.M
		b9 = kG
		goto an
	}
	kH = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[543])))
	kJ = m.Env.PyObject_Format(m, l, kI)
	a = m.M
	b9 = kJ
	goto an
ao:
	h = 292
	i = c
	j = 0
	k = d
	goto a
bQ:
	eS = m.Env.PyErr_Occurred(m)
	a = m.M
	if eS == 0 {
		goto bW
	}
	kM = m.G22
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	kO = m.Env.PyErr_GivenExceptionMatches(m, eS, kN)
	a = m.M
	if kO == 0 {
		goto ao
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	eT = Fn7700(m, c1)
	a = m.M
	if eT == 0 {
		goto ao
	}
	aq = eT
	goto al
bR:
	eW = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eW {
		goto ap
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eX
	if eX != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ap:
	if eV != 1 {
		goto bX
	}
	eY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eY {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eY + 1
bY:
	eZ = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[550])))
	c2 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[555])))
	kQ = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, kP, c2, kQ)
	a = m.M
	if bw == 0 {
		goto bZ
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < e0 {
		G = bw
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = e0 + 1
	G = bw
aq:
	e3 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	kU = m.G16
	if e3 == kU {
		goto b0
	}
	kV = m.G35
	if e3 != kV {
		goto b1
	}
b0:
	kW = Fn7701(m, G, d)
	a = m.M
	a4 = kW
b2:
	if a4 != 0 {
		goto b3
	}
	hG = 294
	hH = G
b4:
	aK = c
	aL = c
	aM = d
	aN = hG
	aO = e
	aP = hH
	goto k
ar:
	hG = 294
	hH = 0
	goto b4
as:
	h = 295
	i = c
	j = 0
	k = d
	goto a
at:
	h = 296
	i = c
	j = 0
	k = d
	goto a
A:
	gV = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[550])))
	dm = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[556])))
	mD = *(*int32)(unsafe.Add(a, uint32(dm)+12))
	bN = m.Env.X_PyDict_GetItem_KnownHash(m, mC, dm, mD)
	a = m.M
	if bN == 0 {
		goto b5
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < gW {
		au = bN
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = gW + 1
	au = bN
au:
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 0
	p = Fn7671(m, au, b+176|4, -2147483648)
	a = m.M
	if p != 0 {
		goto b6
	}
	hD = au
	hE = 299
b7:
	a7 = e
	a8 = w
	a9 = hD
	ba = g
	bb = d
	bc = hE
	bd = 0
	be = 0
	goto w
B:
	lT = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[557])))
	a6 = Fn7702(m, lU)
	a = m.M
	if a6 != 0 {
		goto b8
	}
	h = 310
	i = c
	j = 0
	k = d
	goto a
av:
	fX = 0
	T = fX
	U = v
	V = da
	W = d
	X = fV
	Y = fW
	Z = fX
	goto h
b9:
	h = 294
	i = c
	j = c5
	k = d
	goto a
bX:
	fh = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[550])))
	c6 = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[558])))
	k1 = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	bz = m.Env.X_PyDict_GetItem_KnownHash(m, k0, c6, k1)
	a = m.M
	if bz == 0 {
		goto ca
	}
	fi = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < fi {
		as = bz
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = fi + 1
	as = bz
aw:
	cc = 0
	fl = m.Env.PySequence_Contains(m, as, d)
	a = m.M
	if cc <= fl {
		goto cb
	}
	aa = as
	ab = c
	ac = 0
	ad = d
	ae = 295
	af = e
	ag = cc
	goto f
bZ:
	e1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e1 == 0 {
		goto cc
	}
	kR = m.G22
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	kT = m.Env.PyErr_GivenExceptionMatches(m, e1, kS)
	a = m.M
	if kT == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cc:
	e2 = Fn7700(m, c2)
	a = m.M
	if e2 == 0 {
		goto ar
	}
	G = e2
	goto aq
b1:
	kX = m.Env.PyObject_GetItem(m, G, d)
	a = m.M
	a4 = kX
	goto b2
b3:
	e4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < e4 {
		goto ax
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e5
	if e5 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ax:
	kY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kZ = m.G12
	if kY == kZ {
		goto cd
	}
	ar = c
	O = 0
	ca = b + 180
	cb = -2147483647
C:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = O
	fa = Fn7671(m, ar, ca, cb)
	a = m.M
	if O == 0 {
		goto D
	}
	fb = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fb {
		goto D
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fc
	if fc != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
D:
	fd = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fd {
		goto ay
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fe
	if fe != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ay:
	ff = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ff {
		goto az
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fg
	if fg != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
az:
	c5 = 0
	if fa == c5 {
		goto b9
	}
	ah = fa
	ai = c
	aj = c5
	ak = d
	al = e
	am = 0
	goto e
cd:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	by = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e6 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < e6 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = e6 + 1
ce:
	e7 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < e7 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = e7 + 1
cf:
	c3 = 2
	c4 = b + 176
	e8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e8 {
		ar = bx
		O = by
		ca = c4
		cb = c3
		goto C
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e9
	if e9 != 0 {
		ar = bx
		O = by
		ca = c4
		cb = c3
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ar = bx
	O = by
	ca = c4
	cb = c3
	goto C
ca:
	fj = m.Env.PyErr_Occurred(m)
	a = m.M
	if fj == 0 {
		goto cg
	}
	k2 = m.G22
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	k4 = m.Env.PyErr_GivenExceptionMatches(m, fj, k3)
	a = m.M
	if k4 == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cg:
	fk = Fn7700(m, c6)
	a = m.M
	if fk == 0 {
		goto as
	}
	as = fk
	goto aw
cb:
	fm = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fm {
		goto aA
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fn
	if fn != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aA:
	if fl != 1 {
		goto ch
	}
	fo = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[550])))
	c7 = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[558])))
	k6 = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	bA = m.Env.X_PyDict_GetItem_KnownHash(m, k5, c7, k6)
	a = m.M
	if bA == 0 {
		goto ci
	}
	fp = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fp {
		H = bA
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = fp + 1
	H = bA
aB:
	fs = *(*int32)(unsafe.Add(a, uint32(H)+4))
	la = m.G16
	if fs == la {
		goto cj
	}
	lb = m.G35
	if fs != lb {
		goto ck
	}
cj:
	lc = Fn7701(m, H, d)
	a = m.M
	g = lc
cl:
	if g != 0 {
		goto cm
	}
	aa = H
	ab = c
	ac = 0
	ad = d
	ae = 296
	af = e
	ag = cc
	goto f
ch:
	lq = m.G5
	lr = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[559])))
	if d != lq {
		goto cn
	}
	ls = m.G5
	if ce == ls {
		goto E
	}
	goto B
ci:
	fq = m.Env.PyErr_Occurred(m)
	a = m.M
	if fq == 0 {
		goto co
	}
	k7 = m.G22
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = m.Env.PyErr_GivenExceptionMatches(m, fq, k8)
	a = m.M
	if k9 == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
co:
	fr = Fn7700(m, c7)
	a = m.M
	if fr == 0 {
		goto at
	}
	H = fr
	goto aB
ck:
	ld = m.Env.PyObject_GetItem(m, H, d)
	a = m.M
	g = ld
	goto cl
cm:
	ft = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ft {
		goto aC
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fu
	if fu != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aC:
	fv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fv {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fv + 1
cp:
	c8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	le = m.G27
	if c8 != le {
		goto cq
	}
	fw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fw {
		w = g
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fw + 1
	w = g
	goto A
cq:
	lf = m.G26
	if c8 != lf {
		goto cr
	}
	lg = m.G26
	lh = *(*int32)(unsafe.Add(a, uint32(lg)+44))
	li = m.T0[lh].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	cd = li
aD:
	if cd != 0 {
		w = cd
		goto A
	}
	aa = e
	ab = c
	ac = g
	ad = d
	ae = 298
	af = e
	ag = cc
	goto f
cr:
	lj = m.G10
	if c8 == lj {
		lk = m.G10
		ll = *(*int32)(unsafe.Add(a, uint32(lk)+44))
		lm = m.T0[ll].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		cd = lm
		goto aD
	}
	ln = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[543])))
	lp = m.Env.PyObject_Format(m, g, lo)
	a = m.M
	cd = lp
	goto aD
E:
	cf = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if cf != 0 {
		goto cs
	}
	fx = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fx + 39061
	lv = m.G11
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	lx = m.Env.PyErr_Format(m, lw, fx+62460, b+32)
	a = m.M
	h = 305
	i = c
	j = 0
	k = d
	goto a
cn:
	lt = m.G5
	if ce == lt {
		goto B
	}
	if d == ce {
		goto E
	}
	lu = m.Env.PyUnicode_Equal(m, d, ce)
	a = m.M
	if lu == 0 {
		goto B
	}
	goto E
cs:
	fy = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < fy {
		v = cf
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = fy + 1
	ly = *(*int32)(unsafe.Add(a, uint32(A)+8))
	v = ly
ct:
	c9 = 307
	da = 0
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[556])))
	a5 = Fn7702(m, lA)
	a = m.M
	if a5 == 0 {
		db = 0
		T = db
		U = v
		V = da
		W = d
		X = c9
		Y = db
		Z = db
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 0
	o = Fn7671(m, a5, b+176|4, -2147483648)
	a = m.M
	if o == 0 {
		fV = c9
		fW = a5
		goto av
	}
	fz = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fz {
		goto aE
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fA
	if fA != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aE:
	dc = *(*int32)(unsafe.Add(a, uint32(o)+4))
	lB = m.G27
	if dc != lB {
		goto cu
	}
	fB = *(*int32)(unsafe.Add(a, uint32(o)))
	if fB <= 1073741823 {
		goto cv
	}
	x = o
F:
	fF = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[560])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = lO
	lP = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[561])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = lP
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = x
	lQ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	fG = *(*int32)(unsafe.Add(a, uint32(x)+16))
	bB = Fn7698(m, b+212, 3, lQ+180, fG<<25>>31+int32(uint32(fG)>>2)&7)
	a = m.M
	if bB != 0 {
		goto cw
	}
	fV = 306
	fW = x
	goto av
aF:
	if 1073741823 < dd {
		x = ch
		goto F
	}
	fE = dd + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fE
	if fE != 0 {
		x = ch
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	x = ch
	goto F
cu:
	lC = m.G26
	if dc != lC {
		goto cx
	}
	lD = m.G26
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+44))
	lF = m.T0[lE].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	cg = lF
aG:
	if cg != 0 {
		goto cy
	}
	fD = 0
	T = o
	U = v
	V = da
	W = d
	X = c9
	Y = fD
	Z = fD
	goto h
cv:
	fC = fB + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = fC
	dd = fC
	ch = o
	goto aF
cx:
	lG = m.G10
	if dc == lG {
		lH = m.G10
		lI = *(*int32)(unsafe.Add(a, uint32(lH)+44))
		lJ = m.T0[lI].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		cg = lJ
		goto aG
	}
	lK = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[543])))
	lM = m.Env.PyObject_Format(m, o, lL)
	a = m.M
	cg = lM
	goto aG
cy:
	lN = *(*int32)(unsafe.Add(a, uint32(o)))
	dd = lN
	ch = cg
	goto aF
cw:
	fH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fH {
		goto aH
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fI
	if fI != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aH:
	lR = *(*int32)(unsafe.Add(a, uint32(v)+4))
	lS = m.G12
	if lR == lS {
		goto cz
	}
	dg = 0
	fN = b + 180
	bC = v
	fO = -2147483647
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bB
	bD = Fn7671(m, bC, fN, fO)
	a = m.M
	Fn7635(m, dg)
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fP {
		goto aI
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = fQ
	if fQ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
aI:
	fR = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fR {
		goto aJ
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = fS
	if fS != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
aJ:
	ci = 305
	bE = 0
	if bD == bE {
		h = ci
		i = c
		j = bE
		k = d
		goto a
	}
	Fn7699(m, bD)
	a = m.M
	fT = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < fT {
		h = ci
		i = c
		j = bE
		k = d
		goto a
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = fU
	if fU != 0 {
		h = ci
		i = c
		j = bE
		k = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	h = ci
	i = c
	j = bE
	k = d
	goto a
cz:
	de = *(*int32)(unsafe.Add(a, uint32(v)+8))
	df = *(*int32)(unsafe.Add(a, uint32(v)+12))
	fJ = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < fJ {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = fJ + 1
cB:
	fK = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < fK {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = fK + 1
cC:
	fL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fL {
		goto aK
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fM
	if fM != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aK:
	dg = df
	fN = b + 176
	bC = de
	fO = 2
	goto cA
b8:
	fY = 0
	fZ = m.Env.PySequence_Contains(m, a6, d)
	a = m.M
	if !(fY <= fZ) {
		aK = a6
		aL = c
		aM = d
		aN = 310
		aO = e
		aP = fY
		goto k
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < f0 {
		goto aL
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = f1
	if f1 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aL:
	if fZ != 1 {
		goto cD
	}
	cj = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if cj != 0 {
		goto cE
	}
	f2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f2 + 39061
	lV = m.G11
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	lX = m.Env.PyErr_Format(m, lW, f2+62460, b+48)
	a = m.M
	h = 311
	i = c
	j = 0
	k = d
	goto a
cD:
	l8 = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[562])))
	P = Fn7702(m, l9)
	a = m.M
	if P != 0 {
		goto cF
	}
	h = 312
	i = c
	j = 0
	k = d
	goto a
cE:
	f3 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < f3 {
		I = cj
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = f3 + 1
	lY = *(*int32)(unsafe.Add(a, uint32(A)+8))
	I = lY
cG:
	f4 = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[553])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = lZ
	l4 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[563])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	l5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f5 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bF = Fn7698(m, b+212, 3, l5+26, f5<<25>>31+int32(uint32(f5)>>2)&7)
	a = m.M
	if bF == 0 {
		f6 = 0
		bg = I
		bh = c
		bi = f6
		bj = d
		bk = 311
		bl = e
		bm = f6
		goto j
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	l7 = m.G12
	if l6 == l7 {
		goto cH
	}
	bG = I
	gb = b + 180
	dj = 0
	gc = -2147483647
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bF
	bH = Fn7671(m, bG, gb, gc)
	a = m.M
	Fn7635(m, dj)
	a = m.M
	gd = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gd {
		goto aM
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = ge
	if ge != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aM:
	gf = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gf {
		goto aN
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gg
	if gg != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
aN:
	ck = 311
	bI = 0
	if bH == bI {
		h = ck
		i = c
		j = bI
		k = d
		goto a
	}
	Fn7699(m, bH)
	a = m.M
	gh = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gh {
		h = ck
		i = c
		j = bI
		k = d
		goto a
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gi
	if gi != 0 {
		h = ck
		i = c
		j = bI
		k = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	h = ck
	i = c
	j = bI
	k = d
	goto a
cH:
	dh = *(*int32)(unsafe.Add(a, uint32(I)+8))
	di = *(*int32)(unsafe.Add(a, uint32(I)+12))
	f7 = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < f7 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = f7 + 1
cJ:
	f8 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < f8 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = f8 + 1
cK:
	f9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < f9 {
		goto aO
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ga
	if ga != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aO:
	bG = dh
	gb = b + 176
	dj = di
	gc = 2
	goto cI
cF:
	ma = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[564])))
	mb = *(*int32)(unsafe.Add(a, uint32(P)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(mb)+72))
	if gk == 0 {
		goto cL
	}
	mc = m.T0[gk].(func(*base.Module, int32, int32) int32)(m, P, gj)
	a = m.M
	at = mc
cM:
	if at == 0 {
		gU = P
		goto aP
	}
	gl = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gl {
		goto aQ
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gm
	if gm != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aQ:
	gn = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if gn != 0 {
		goto cN
	}
	gp = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gp + 64591
	me = m.G11
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	mg = m.Env.PyErr_Format(m, mf, gp+62460, b+64)
	a = m.M
cO:
	gq = 0
	aa = at
	ab = c
	ac = gq
	ad = d
	ae = 312
	af = e
	ag = gq
	goto f
cL:
	md = m.Env.PyObject_GetAttr(m, P, gj)
	a = m.M
	at = md
	goto cM
aP:
	aK = gU
	aL = c
	aM = d
	aN = 312
	aO = e
	aP = 0
	goto k
cP:
	gr = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gr {
		goto aR
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gs
	if gs != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aR:
	mh = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[565])))
	mi = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(mi)+72))
	if gu == 0 {
		goto cQ
	}
	mj = m.T0[gu].(func(*base.Module, int32, int32) int32)(m, Q, gt)
	a = m.M
	n = mj
cR:
	if n == 0 {
		gU = Q
		goto aP
	}
	gv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gv {
		goto aS
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gw
	if gw != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aS:
	bJ = 0
	gx = m.Env.PySequence_Contains(m, n, f)
	a = m.M
	if bJ <= gx {
		goto cS
	}
	q = 313
	r = c
	s = bJ
	t = d
	u = n
	goto b
cN:
	Q = Fn7703(m, at, gn)
	a = m.M
	if Q != 0 {
		goto cP
	}
	goto cO
cQ:
	mk = m.Env.PyObject_GetAttr(m, Q, gt)
	a = m.M
	n = mk
	goto cR
cS:
	if gx != 1 {
		goto cT
	}
	gy = 0
	gz = Fn7703(m, n, f)
	a = m.M
	if gz != 0 {
		ah = gz
		ai = c
		aj = gy
		ak = d
		al = e
		am = n
		goto e
	}
	q = 314
	r = c
	s = gy
	t = d
	u = n
	goto b
cT:
	gA = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if gA == 0 {
		gB = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = gB + 64591
		ml = m.G11
		mm = *(*int32)(unsafe.Add(a, uint32(ml)))
		mn = m.Env.PyErr_Format(m, mm, gB+62460, b+80)
		a = m.M
		q = 315
		r = c
		s = bJ
		t = d
		u = n
		goto b
	}
	mo = m.G1
	gC = 315
	cl = m.Env.PyObject_Repr(m, gA)
	a = m.M
	if cl == 0 {
		q = gC
		r = c
		s = bJ
		t = d
		u = n
		goto b
	}
	mp = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[543])))
	mq = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	mr = m.G27
	if mq == mr {
		J = cl
		goto cU
	}
	gD = Fn7697(m, cl, mp)
	a = m.M
	if gD == 0 {
		q = gC
		r = c
		s = bJ
		t = d
		u = n
		goto b
	}
	J = gD
cU:
	ms = m.G1
	gE = 315
	dk = 0
	cm = m.Env.PyObject_Repr(m, f)
	a = m.M
	if cm == dk {
		goto aT
	}
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[543])))
	mu = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	mv = m.G27
	if mu == mv {
		R = cm
		goto cV
	}
	gF = Fn7697(m, cm, mt)
	a = m.M
	if gF == 0 {
		goto aT
	}
	R = gF
cV:
	gG = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[544])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = mw
	mx = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[545])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = mx
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = J
	gH = *(*int32)(unsafe.Add(a, uint32(J)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = R
	my = *(*int32)(unsafe.Add(a, uint32(J)+8))
	mz = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dl = 25
	gI = *(*int32)(unsafe.Add(a, uint32(R)+16))
	gJ = 31
	gK = 2
	gL = 7
	bK = Fn7698(m, b+176, 4, my+mz+dl, gI<<(uint(dl)%32)>>(uint(gJ)%32)+int32(uint32(gI)>>(uint(gK)%32))&gL|(gH<<(uint(dl)%32)>>(uint(gJ)%32)+int32(uint32(gH)>>(uint(gK)%32))&gL))
	a = m.M
	if bK == 0 {
		cy = R
		cz = J
		cA = dk
		cB = d
		cC = gE
		cD = n
		goto v
	}
	gM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gM {
		goto aU
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gN
	if gN != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aU:
	gO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gO {
		goto aV
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gP
	if gP != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aV:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bK
	mA = m.G4
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	bM = Fn7671(m, mB, b+164, -2147483647)
	a = m.M
	gQ = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gQ {
		goto aW
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gR
	if gR != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aW:
	cn = 315
	if bM == 0 {
		q = cn
		r = c
		s = bL
		t = d
		u = n
		goto b
	}
	Fn7699(m, bM)
	a = m.M
	gS = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gS {
		q = cn
		r = c
		s = bL
		t = d
		u = n
		goto b
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = gT
	if gT != 0 {
		q = cn
		r = c
		s = bL
		t = d
		u = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	q = cn
	r = c
	s = bL
	t = d
	u = n
	goto b
aT:
	cy = 0
	cz = J
	cA = dk
	cB = d
	cC = gE
	cD = n
	goto v
aX:
	hF = 0
	aD = e
	aE = w
	aF = g
	aG = d
	aH = 299
	aI = hF
	aJ = hF
	goto p
b5:
	gX = m.Env.PyErr_Occurred(m)
	a = m.M
	if gX == 0 {
		goto cW
	}
	mE = m.G22
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	mG = m.Env.PyErr_GivenExceptionMatches(m, gX, mF)
	a = m.M
	if mG == 0 {
		goto aX
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cW:
	gY = Fn7700(m, dm)
	a = m.M
	if gY == 0 {
		goto aX
	}
	au = gY
	goto au
b6:
	gZ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gZ {
		goto aY
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = g0
	if g0 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aY:
	dn = *(*int32)(unsafe.Add(a, uint32(p)+4))
	mH = m.G27
	if dn != mH {
		goto cX
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if g1 <= 1073741823 {
		goto cY
	}
	y = p
G:
	cq = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[566])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = mU
	mV = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[567])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = mV
	mW = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[553])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = mW
	mX = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[568])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = mX
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d
	g4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = w
	cr = 7
	mY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	mZ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	m0 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	g5 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	dp = 25
	dq = 31
	dr = 2
	g6 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	av = Fn7698(m, b+176, cr, mY+mZ+m0+145, g5<<(uint(dp)%32)>>(uint(dq)%32)+int32(uint32(g5)>>(uint(dr)%32))&cr|(g4<<(uint(dp)%32)>>(uint(dq)%32)+int32(uint32(g4)>>(uint(dr)%32))&cr)|(g6<<(uint(dp)%32)>>(uint(dq)%32)+int32(uint32(g6)>>(uint(dr)%32))&cr))
	a = m.M
	if av != 0 {
		goto cZ
	}
	hD = y
	hE = 298
	goto b7
aZ:
	if 1073741823 < do {
		y = cp
		goto G
	}
	g3 = do + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = g3
	if g3 != 0 {
		y = cp
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	y = cp
	goto G
cX:
	mI = m.G26
	if dn != mI {
		goto c0
	}
	mJ = m.G26
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)+44))
	mL = m.T0[mK].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	co = mL
a0:
	if co != 0 {
		goto c1
	}
	aD = e
	aE = w
	aF = g
	aG = d
	aH = 299
	aI = p
	aJ = 0
	goto p
cY:
	g2 = g1 + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = g2
	do = g2
	cp = p
	goto aZ
c0:
	mM = m.G10
	if dn == mM {
		mN = m.G10
		mO = *(*int32)(unsafe.Add(a, uint32(mN)+44))
		mP = m.T0[mO].(func(*base.Module, int32) int32)(m, p)
		a = m.M
		co = mP
		goto a0
	}
	mQ = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[543])))
	mS = m.Env.PyObject_Format(m, p, mR)
	a = m.M
	co = mS
	goto a0
c1:
	mT = *(*int32)(unsafe.Add(a, uint32(p)))
	do = mT
	cp = co
	goto aZ
cZ:
	g7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < g7 {
		goto a1
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = g8
	if g8 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
a1:
	g9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < g9 {
		goto a2
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ha
	if ha != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a2:
	hb = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[550])))
	ds = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[569])))
	m2 = *(*int32)(unsafe.Add(a, uint32(ds)+12))
	bO = m.Env.X_PyDict_GetItem_KnownHash(m, m1, ds, m2)
	a = m.M
	if bO == 0 {
		goto c2
	}
	hc = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hc {
		aw = bO
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = hc + 1
	aw = bO
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e
	hf = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[570])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = m6
	ax = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[571])))
	if ax != 0 {
		goto c3
	}
	hp = e
	hq = aw
	hr = av
c4:
	dB = hp
	dC = 0
	dD = hq
	dE = g
	dF = 297
	dG = hr
	goto ak
a4:
	cE = e
	cF = c
	cG = g
	cH = d
	cI = 300
	cJ = e
	cK = av
	cL = 0
	goto M
c2:
	hd = m.Env.PyErr_Occurred(m)
	a = m.M
	if hd == 0 {
		goto c5
	}
	m3 = m.G22
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	m5 = m.Env.PyErr_GivenExceptionMatches(m, hd, m4)
	a = m.M
	if m5 == 0 {
		goto a4
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c5:
	he = Fn7700(m, ds)
	a = m.M
	if he == 0 {
		goto a4
	}
	aw = he
	goto a3
c6:
	hs = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < hs {
		goto a5
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = ht
	if ht != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
a5:
	hu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hu {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hu + 1
c7:
	m9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	na = m.G12
	if m9 == na {
		goto c8
	}
	ct = -2147483647
	ay = c
	bR = 0
	cu = b + 164
H:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bR
	hz = Fn7671(m, ay, cu, ct)
	a = m.M
	Fn7635(m, bR)
	a = m.M
	hA = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hA {
		goto a6
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hB
	if hB != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
a6:
	hC = 0
	if hz != 0 {
		ah = hz
		ai = c
		aj = g
		ak = d
		al = e
		am = hC
		goto e
	}
	q = 303
	r = c
	s = g
	t = d
	u = hC
	goto b
c3:
	hg = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hg {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = hg + 1
c9:
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[572])))
	cs = m.Env.PyObject_VectorcallMethod(m, m8, b+160, int32(-2147483646), ax)
	a = m.M
	hh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hh {
		goto a7
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hi
	if hi != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a7:
	hj = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hj {
		goto a8
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hk
	if hk != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
a8:
	hl = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hl {
		goto a9
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hm
	if hm != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
a9:
	hn = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hn {
		goto ba
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ho
	if ho != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ba:
	if cs != 0 {
		goto c6
	}
	dt = 0
	hp = dt
	hq = dt
	hr = dt
	goto c4
c8:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hv = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hv {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hv + 1
da:
	hw = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hw {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = hw + 1
db:
	du = 2
	dv = b + 160
	hx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hx {
		ct = du
		ay = bP
		bR = bQ
		cu = dv
		goto H
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hy
	if hy != 0 {
		ct = du
		ay = bP
		bR = bQ
		cu = dv
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ct = du
	ay = bP
	bR = bQ
	cu = dv
	goto H
bP:
	hO = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hO {
		goto bb
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hP
	if hP != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bb:
	hQ = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[550])))
	dx = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[569])))
	nh = *(*int32)(unsafe.Add(a, uint32(dx)+12))
	bS = m.Env.X_PyDict_GetItem_KnownHash(m, ng, dx, nh)
	a = m.M
	if bS == 0 {
		goto dc
	}
	hR = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hR {
		aA = bS
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = hR + 1
	aA = bS
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e
	hU = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[570])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = nl
	aB = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[571])))
	if aB != 0 {
		goto dd
	}
	h4 = e
	h5 = aA
	h6 = az
de:
	dB = 0
	dC = h4
	dD = h5
	dE = l
	dF = 286
	dG = h6
	goto ak
dc:
	hS = m.Env.PyErr_Occurred(m)
	a = m.M
	if hS == 0 {
		goto df
	}
	ni = m.G22
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	nk = m.Env.PyErr_GivenExceptionMatches(m, hS, nj)
	a = m.M
	if nk == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
df:
	hT = Fn7700(m, dx)
	a = m.M
	if hT == 0 {
		goto aj
	}
	aA = hT
	goto bc
dg:
	h7 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < h7 {
		goto bd
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = h8
	if h8 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
bd:
	h9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h9 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h9 + 1
dh:
	no = *(*int32)(unsafe.Add(a, uint32(c)+4))
	np = m.G12
	if no == np {
		goto di
	}
	cw = -2147483647
	S = 0
	aC = c
	cx = b + 164
I:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = S
	ie = Fn7671(m, aC, cx, cw)
	a = m.M
	if S == 0 {
		goto J
	}
	ig = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ig {
		goto J
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ih
	if ih != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
J:
	ii = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ii {
		goto be
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ij
	if ij != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
be:
	ik = 0
	if ie != 0 {
		ah = ie
		ai = c
		aj = l
		ak = d
		al = e
		am = ik
		goto e
	}
	q = 291
	r = c
	s = l
	t = d
	u = ik
	goto b
dd:
	hV = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < hV {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = hV + 1
dj:
	nm = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[572])))
	cv = m.Env.PyObject_VectorcallMethod(m, nn, b+160, int32(-2147483646), aB)
	a = m.M
	hW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hW {
		goto bf
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hX
	if hX != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bf:
	hY = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hY {
		goto bg
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hZ
	if hZ != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bg:
	h0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < h0 {
		goto bh
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = h1
	if h1 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bh:
	h2 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < h2 {
		goto bi
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = h3
	if h3 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bi:
	if cv != 0 {
		goto dg
	}
	dy = 0
	h4 = dy
	h5 = dy
	h6 = dy
	goto de
di:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ia = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ia {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = ia + 1
dk:
	ib = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ib {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = ib + 1
dl:
	dz = 2
	dA = b + 160
	ic = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ic {
		cw = dz
		S = bU
		aC = bT
		cx = dA
		goto I
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = id
	if id != 0 {
		cw = dz
		S = bU
		aC = bT
		cx = dA
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	cw = dz
	S = bU
	aC = bT
	cx = dA
	goto I
bl:
	iC = iA + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = iC
	bf = 0
	if iC != 0 {
		aQ = bf
		aR = aL
		aS = bf
		aT = aM
		aU = aN
		aV = aO
		aW = aP
		aX = bf
		goto g
	}
	iD = bf
	iE = aK
	iF = aL
	iG = bf
	iH = aM
	iI = aN
	iJ = aO
	iK = aP
	iL = bf
	goto N
}
func Fn10741(m *base.Module, l0 int32) int32 {
	a := m.M
	var by, hm, b, hn, co, ho, hp, hq, cp, cq, be, T, cr, cs, ct, cu int32
	var cv, cw, bz, hr, hs, ht, hu, bA, cx, bB, cy, hv, bC, hw, cz, hx int32
	var cA, cB, cC, cD, cE, cF, cG, cH, q, aQ, cI, cJ, bD, hy, hz, ap int32
	var bf, ah, hA, hB, cK, cL, hC, cM, cN, bE, aR, hD, hE, bF, bg, bG int32
	var bH, bh, bi, bI, bj, bJ, bK, hF, cO, cP, bk, hG, bl, cQ, cR, hH int32
	var cS, cT, hI, ai, cU, hJ, cV, hK, cW, hL, cX, hM, cY, hN, cZ, hO int32
	var c0, c1, c2, bL, bM, hP, hQ, hR, c3, hS, c4, hT, c5, c6, aS, bN int32
	var bO, hU, hV, hW, bP, c7, c8, bm, hX, hY, c9, aT, da, db, dc, dd int32
	var hZ, h0, de, h1, h2, h3, h4, bQ, h5, h6, h7, h8, bR, h9, ia, df int32
	var dg, ib, ic, N, bS, dh, id, di, ie, dj, O, ig, bT, ih, ii, aq int32
	var dk, dl, ij, ik, il, dm, dn, bn, im, do, in, l, aU, dp, dq, dr int32
	var ds, I, dt, ar, du, io, ip, iq, dv, dw, as, dx, ir, is, it, dy int32
	var dz, at, dA, iu, iv, iw, dB, dC, au, dD, ix, iy, iz, dE, dF, av int32
	var dG, iA, iB, iC, dH, dI, dJ, dK, bo, iD, iE, iF, o, bp, dL, dM int32
	var dN, U, dO, aw, dP, iG, iH, iI, dQ, dR, ax, dS, iJ, iK, iL, dT int32
	var dU, ay, dV, iM, iN, iO, dW, dX, az, dY, iP, iQ, iR, dZ, d0, d1 int32
	var d2, d3, iS, iT, aj, d4, iU, d5, aA, d6, iV, iW, iX, d7, d8, d9 int32
	var ea, eb, bU, iY, iZ, i0, i1, bV, bW, i2, i3, i4, i5, i6, i7, V int32
	var i8, ec, i9, ed, ja, jb, P, ee, ef, eg, bX, jc, jd, y, bY, je int32
	var eh, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, bq, ei, ej, jq int32
	var jr, aV, bZ, ek, el, em, aB, en, eo, ep, eq, er, es, js, jt, ju int32
	var et, eu, jv, jw, W, jx, ev, jy, ew, jz, jA, ak, ex, ey, jB, jC int32
	var aW, aC, ez, eA, eB, eC, eD, eE, jD, jE, jF, eF, eG, jG, jH, X int32
	var jI, eH, jJ, eI, jK, jL, C, eJ, eK, b0, b1, jM, jN, z, b2, jO int32
	var eL, jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, br, eM, eN, j0 int32
	var j1, r, b3, j2, eO, eP, j3, j4, j5, j6, j7, j8, j9, ka, kb, kc int32
	var kd, bs, ke, bt, b4, eQ, J, b5, kf, kg, eR, kh, ki, eS, eT, eU int32
	var eV, eW, aX, b6, eX, eY, eZ, e0, aD, e1, e2, e3, e4, e5, e6, kj int32
	var kk, kl, e7, e8, km, kn, Y, ko, e9, kp, fa, kq, kr, aE, fb, fc int32
	var fd, ks, kt, aF, fe, ff, fg, fh, ku, kv, kw, fi, fj, kx, ky, Z int32
	var kz, fk, kA, fl, kB, kC, aG, fm, fn, fo, kD, kE, aH, fp, fq, fr int32
	var fs, kF, kG, kH, ft, fu, kI, kJ, aI, fv, kK, kL, aJ, fw, fx, fy int32
	var fz, kM, kN, kO, fA, fB, kP, aK, kQ, kR, fC, fD, al, fE, fF, kS int32
	var kT, kU, fG, fH, kV, aL, kW, kX, fI, fJ, am, fK, fL, kY, kZ, k0 int32
	var fM, fN, k1, k2, an, fO, aM, aN, fP, fQ, fR, fS, fT, fU, k3, k4 int32
	var k5, fV, fW, s, fX, bu, fY, k6, k7, k8, fZ, f0, k9, la, lb, b7 int32
	var f1, lc, ld, le, aY, lf, lg, lh, li, aa, lj, aZ, f2, f3, lk, ll int32
	var lm, f4, f5, D, f6, b8, f7, ln, lo, lp, b9, f8, lq, lr, ls, a0 int32
	var lt, lu, lv, lw, ab, lx, a1, f9, ga, ly, lz, lA, gb, gc, t, gd int32
	var bv, ge, lB, lC, lD, gf, gg, lE, lF, lG, ca, gh, lH, lI, lJ, a2 int32
	var lK, lL, lM, lN, ac, lO, a3, gi, gj, lP, lQ, lR, gk, gl, E, gm int32
	var cb, gn, lS, lT, lU, cc, gp, lV, lW, lX, a4, lY, lZ, l1, l2, ad int32
	var l3, a5, gq, gr, l4, l5, l6, gs, gt, F, gu, cd, gv, l7, l8, l9 int32
	var ce, gw, ma, mb, mc, a6, md, me, mf, mg, ae, mh, a7, gx, gy, mi int32
	var mj, mk, gz, gA, G, gB, cf, gC, ml, mm, mn, cg, gD, mo, mp, mq int32
	var a8, mr, ms, mt, mu, af, mv, a9, gE, gF, mw, mx, my, gG, gH, H int32
	var gI, ch, gJ, mz, mA, mB, ci, gK, mC, mD, mE, ba, mF, mG, mH, mI int32
	var ag, mJ, bb, gL, gM, mK, mL, mM, gN, gO, aO, gP, gQ, mN, mO, mP int32
	var gR, gS, gT, gU, K, L, f, g, h, u, v, p, w, gV, gW, i int32
	var j, k, gX, gY, bc, bd, A, x, B, gZ, g0, cj, Q, R, S, g1 int32
	var g2, n, aP, g3, ck, g4, g5, g6, mQ, mR, mS, cl, g7, g8, g9, ha int32
	var hb, ao, hc, c, d, e, bw, hd, he, hf, hg, mT, hh, mU, mV, cm int32
	var hi, bx, mW, hj, hk, mX, mY, mZ, m0, m1, m2, hl, cn int32
	var m3, m4, m5, m6 int64
	_, _, _, _, _, _, _, _ = hv, lj, lx, lO, l3, mh, mv, mJ
	by = 0
	hm = m.G0
	b = hm - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = by
	hn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[573])))
	if co == by {
		goto aQ
	}
	if co == l0 {
		cn = by
		goto y
	}
	ho = m.G1
	hp = m.G6
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	m.Env.PyErr_SetString(m, hq, ho+122930)
	a = m.M
	cn = -1
y:
	m.G0 = b + 272
	return cn
aQ:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cp {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cp + 1
aR:
	cq = m.G1
	*(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[573]))) = l0
	be = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[574]))) = be
	T = 1
	if be == 0 {
		ao = T
		goto i
	}
	cr = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cr {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cr + 1
aS:
	cs = m.G1
	ct = m.Env.PyImport_AddModuleRef(m, cs+19590)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[575]))) = ct
	if ct == 0 {
		ao = T
		goto i
	}
	cu = m.G1
	cv = m.Env.PyImport_AddModuleRef(m, cu+63221)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[576]))) = cv
	if cv == 0 {
		ao = T
		goto i
	}
	cw = 0
	bz = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[573])))
	hs = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[575])))
	ht = m.Env.PyObject_SetAttrString(m, hr, bz+95542, hs)
	a = m.M
	if cw <= ht {
		goto aT
	}
	c = cw
	d = T
	e = 0
a:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bw == 0 {
		goto m
	}
	hd = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < hd {
		goto m
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = he
	if he != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
m:
	if c == 0 {
		goto n
	}
	hf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hf {
		goto n
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hg
	if hg != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	mT = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[573])))
	if hh == 0 {
		goto aU
	}
	mU = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[574])))
	if e^1|base.B2i32(mV == 0) != 0 {
		bx = hh
		goto aV
	}
	cm = m.G1
	Fn10755(m, cm+60755, d, cm+3402)
	a = m.M
	hi = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[573])))
	if hi == 0 {
		goto h
	}
	bx = hi
aV:
	mW = m.G1
	*(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[573]))) = 0
	hj = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hj {
		goto h
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hk
	if hk != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
h:
	m1 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[573])))
	if m2 != 0 {
		goto aW
	}
	hl = -1
aX:
	cn = hl
	goto y
i:
	hc = 0
	c = hc
	d = ao
	e = hc
	goto a
aT:
	hu = m.G7
	bA = *(*int32)(unsafe.Add(a, uint32(hu)))
	if bA&-65536 == 51314688 {
		goto aY
	}
	cx = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(bA) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(bA)>>(uint(cx)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	bB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bB + 60760
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bB + 54148
	cy = b + 64
	hv = m.Env.PyOS_snprintf(m, cy, int32(200), bB+72410, b+cx)
	a = m.M
	bC = 0
	hw = m.Env.PyErr_WarnEx(m, bC, cy, int32(1))
	a = m.M
	if hw < bC {
		hb = bC
		goto z
	}
aY:
	cz = 0
	hx = m.G1
	cA = m.Env.PyTuple_New(m, cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[577]))) = cA
	if cA != 0 {
		goto aZ
	}
	c = cz
	d = T
	e = 0
	goto a
z:
	c = hb
	d = 1
	e = 0
	goto a
aZ:
	cB = 0
	cC = m.G1
	cD = m.Env.PyBytes_FromStringAndSize(m, cC+124857, cB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[578]))) = cD
	if cD == 0 {
		c = cB
		d = T
		e = 0
		goto a
	}
	cE = 0
	cF = m.G1
	cG = m.Env.PyUnicode_FromStringAndSize(m, cF+124857, cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[579]))) = cG
	if cG == 0 {
		c = cE
		d = T
		e = 0
		goto a
	}
	cH = 0
	q = m.Env.PyBytes_FromStringAndSize(m, cH, int32(2800))
	a = m.M
	if q == 0 {
		c = cH
		d = T
		e = 0
		goto a
	}
	aQ = q + 16
	cI = 0
	cJ = cI
	bD = cI
a0:
	hy = m.G1
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(hy+729456+bD))))
	ap = cJ
	bf = hz | 65280
	ah = bD + 1
a1:
	if bf&1 == 0 {
		goto a2
	}
	hA = m.G1
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(hA+729456+ah))))
	*(*uint8)(unsafe.Add(a, uint32(aQ+ap))) = uint8(hB)
	cK = 1
	bh = ap + cK
	bi = ah + cK
a3:
	if 2800 <= uint32(bh) {
		goto a4
	}
	if bf&512 == 0 {
		cJ = bh
		bD = bi
		goto a0
	}
	ap = bh
	bf = int32(uint32(bf) >> 1)
	ah = bi
	goto a1
a4:
	if bi != 1837 {
		goto a5
	}
	bI = 0
	bj = bI
	bJ = bI
	bK = bI
a6:
	hF = m.G1
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(hF+729024+bj))))
	cP = 0
	bk = m.Env.PyUnicode_DecodeUTF8(m, aQ+bJ, cO, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bk
	if bk == cP {
		bl = bk
		goto A
	}
	if uint32(bK) < 23 {
		bl = bk
		goto A
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	hG = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bl = hG
A:
	if bl != 0 {
		goto a7
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cQ {
		goto o
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cR
	if cR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	hb = 0
	goto z
a2:
	cL = ah + 2
	hC = m.G1
	cM = hC + 729456 + ah
	cN = int32(*(*int8)(unsafe.Add(a, uint32(cM))))
	bE = cN & 255
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(cM+1))))
	if cN <= -1 {
		goto a8
	}
	bF = cL
	bg = aR
	bG = bE
B:
	bH = bg + 3
	if bH == 0 {
		goto a9
	}
	base.MemoryCopy(m, aQ+ap, aQ+(ap-(bG+bg))+-3, bH)
a9:
	bh = bH + ap
	bi = bF
	goto a3
a8:
	if !(base.I32_extend8_s(aR) < 0) {
		bF = cL
		bg = aR & 31
		bG = aR<<2&384 + bE
		goto B
	}
	hD = m.G1
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(hD+729456+ah+2))))
	bF = ah + 3
	bg = hE
	bG = aR<<7&16256 + bE
	goto B
C:
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	ao = ha
	goto i
a5:
	mQ = m.G1
	mR = m.G6
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	m.Env.PyErr_SetString(m, mS, mQ+71391)
	a = m.M
	cl = 1
	g7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if g7 <= 1073741823 {
		goto ba
	}
	c = 0
	d = cl
	e = 0
	goto a
bb:
	hI = m.G1
	ai = aQ + cS
	cU = m.Env.PyBytes_FromStringAndSize(m, ai, int32(182))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[580]))) = cU
	if cU == 0 {
		goto j
	}
	hJ = m.G1
	cV = m.Env.PyBytes_FromStringAndSize(m, ai+182, int32(264))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[581]))) = cV
	if cV == 0 {
		goto j
	}
	hK = m.G1
	cW = m.Env.PyBytes_FromStringAndSize(m, ai+446, int32(65))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[582]))) = cW
	if cW == 0 {
		goto j
	}
	hL = m.G1
	cX = m.Env.PyBytes_FromStringAndSize(m, ai+511, int32(289))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[583]))) = cX
	if cX == 0 {
		goto j
	}
	hM = m.G1
	cY = m.Env.PyBytes_FromStringAndSize(m, ai+800, int32(235))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[584]))) = cY
	if cY == 0 {
		goto j
	}
	hN = m.G1
	cZ = m.Env.PyBytes_FromStringAndSize(m, ai+1035, int32(135))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[585]))) = cZ
	if cZ == 0 {
		goto j
	}
	hO = m.G1
	c0 = m.Env.PyBytes_FromStringAndSize(m, ai+1170, int32(88))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[586]))) = c0
	if c0 == 0 {
		goto j
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c1 {
		goto D
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c2
	if c2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	bL = 144
bc:
	bM = 1
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(hP+1052484+bL)))
	hR = m.Env.PyObject_Hash(m, hQ)
	a = m.M
	if hR == -1 {
		ao = bM
		goto i
	}
	c3 = bL + 4
	if c3 != 600 {
		bL = c3
		goto bc
	}
	hS = m.G1
	c4 = m.Env.PyFloat_FromDouble(m, float64(2e+10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[587]))) = c4
	if c4 == 0 {
		ao = bM
		goto i
	}
	hT = m.G1
	c5 = m.Env.PyFloat_FromDouble(m, float64(3e+20))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[588]))) = c5
	if c5 == 0 {
		ao = bM
		goto i
	}
	c6 = m.G1
	aS = 0
	bN = c6 + 1053092
	bO = c6 + 731288
bd:
	if 6 < uint32(aS) {
		goto be
	}
	hU = m.G1
	hV = int32(*(*int8)(unsafe.Add(a, uint32(hU+731294+aS))))
	bP = hV
E:
	c7 = m.Env.PyLong_FromLong(m, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bN))) = c7
	if c7 == 0 {
		goto o
	}
	c8 = aS + 1
	if c8 != 10 {
		aS = c8
		bN = bN + 4
		bO = bO + 2
		goto bd
	}
	bm = 0
	hX = m.Env.PyErr_Occurred(m)
	a = m.M
	if hX != 0 {
		aP = bm
		goto l
	}
	hY = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = hY
	c9 = 1
	aT = m.Env.PyTuple_Pack(m, c9, b)
	a = m.M
	if aT == 0 {
		goto bf
	}
	da = m.G1
	db = Fn10742(m, 0, da+925952, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[589]))) = db
	dc = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dc {
		de = db
		goto bg
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dd
	if dd != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bh:
	hZ = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[589])))
	de = h0
bg:
	if de != 0 {
		goto F
	}
bf:
	h1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h1 == 0 {
		goto F
	}
	c = bm
	d = c9
	e = 1
	goto a
a7:
	hH = m.G1
	*(*int32)(unsafe.Add(a, uint32(hH+1052484+bj+144))) = bl
	cS = bJ + cO
	cT = bK + 1
	if cT != 107 {
		bj = bj + 4
		bJ = cS
		bK = cT
		goto a6
	}
	goto bb
j:
	ck = 1
	g4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if g4 <= 1073741823 {
		goto bi
	}
	c = 0
	d = ck
	e = 0
	goto a
be:
	if aS == 9 {
		bP = 86400
		goto E
	}
	hW = int32(*(*int16)(unsafe.Add(a, uint32(bO))))
	bP = hW
	goto E
l:
	g3 = 1
	c = aP
	d = g3
	e = g3
	goto a
F:
	h2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h2 != 0 {
		aP = bm
		goto l
	}
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[590])))
	if h4 == 0 {
		goto bj
	}
	bQ = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[573])))
	h6 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[591])))
	h7 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[592])))
	h8 = m.Env.PyObject_SetAttr(m, h5, h6, h7)
	a = m.M
	if h8 < 0 {
		goto G
	}
bj:
	bR = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bR == 0 {
		aP = bm
		goto l
	}
	h9 = m.G1
	ia = m.Env.PyDict_GetItemString(m, bR, h9+60760)
	a = m.M
	if ia != 0 {
		goto bk
	}
	df = 0
	dg = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[573])))
	ic = m.Env.PyDict_SetItemString(m, bR, dg+60760, ib)
	a = m.M
	if ic < df {
		aP = df
		goto l
	}
bk:
	N = m.G1
	bS = m.G16
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[593]))) = bS
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[594]))) = bS
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[595]))) = bS
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[596]))) = N + 1053052
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[597]))) = N + 1052964
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[598]))) = N + 1052888
	dh = 0
	id = Fn10743(m)
	a = m.M
	if id < dh {
		aP = dh
		goto l
	}
	di = 0
	ie = Fn10744(m)
	a = m.M
	if ie < di {
		aP = di
		goto l
	}
	dj = 0
	O = 1
	ig = Fn10745(m)
	a = m.M
	if dj <= ig {
		goto bl
	}
	c = dj
	d = 1
	e = O
	goto a
d:
	c = 0
	d = n
	e = 1
	goto a
G:
	n = 1
	goto d
bl:
	bT = 0
	ih = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[599])))
	aq = Fn10746(m, ii, bT, bT)
	a = m.M
	if aq == 0 {
		c = bT
		d = 17
		e = O
		goto a
	}
	dk = 0
	dl = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[574])))
	ik = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[599])))
	il = m.Env.PyDict_SetItem(m, ij, ik, aq)
	a = m.M
	if dk <= il {
		goto bm
	}
	f = 17
	g = aq
	h = dk
b:
	u = 0
	v = f
	p = g
	w = h
e:
	gV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gV {
		goto H
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gW
	if gW != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	if u == 0 {
		bc = v
		bd = w
		goto p
	}
	i = u
	j = v
	k = w
c:
	gX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gX {
		bc = j
		bd = k
		goto p
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gY
	if gY != 0 {
		bc = j
		bd = k
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	bc = j
	bd = k
p:
	if bd != 0 {
		A = bc
		x = bd
		B = 0
		goto f
	}
	c = 0
	d = bc
	e = O
	goto a
k:
	g1 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < g1 {
		c = Q
		d = R
		e = O
		goto a
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = g2
	if g2 != 0 {
		c = Q
		d = R
		e = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	c = Q
	d = R
	e = O
	goto a
f:
	gZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gZ {
		goto I
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = g0
	if g0 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
I:
	cj = 0
	if B == cj {
		c = cj
		d = A
		e = O
		goto a
	}
	Q = cj
	R = A
	S = B
	goto k
bm:
	dm = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dm {
		goto J
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dn
	if dn != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
J:
	bn = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[600])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = im
	do = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[601])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = do
	in = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[602])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = in
	m3 = *(*int64)(unsafe.Add(a, uint32(bn)+uint32(_consts[603])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = m3
	l = Fn10746(m, do, b+64, 5)
	a = m.M
	if l == 0 {
		c = 0
		d = 18
		e = O
		goto a
	}
	aU = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[604])))
	dq = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[603])))
	dr = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[602])))
	ds = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[601])))
	I = 18
	dt = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[600])))
	ar = Fn10747(m, l, dt)
	a = m.M
	if ar == 0 {
		K = I
		L = l
		goto g
	}
	du = 0
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[574])))
	iq = m.Env.PyDict_SetItem(m, ip, dt, ar)
	a = m.M
	if iq < du {
		u = ar
		v = I
		p = l
		w = du
		goto e
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dv {
		goto K
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dw
	if dw != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
K:
	as = Fn10747(m, l, ds)
	a = m.M
	if as == 0 {
		K = I
		L = l
		goto g
	}
	dx = 0
	ir = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[574])))
	it = m.Env.PyDict_SetItem(m, is, ds, as)
	a = m.M
	if it < dx {
		u = as
		v = I
		p = l
		w = dx
		goto e
	}
	dy = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dy {
		goto L
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dz
	if dz != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
L:
	at = Fn10747(m, l, dr)
	a = m.M
	if at == 0 {
		K = I
		L = l
		goto g
	}
	dA = 0
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[574])))
	iw = m.Env.PyDict_SetItem(m, iv, dr, at)
	a = m.M
	if iw < dA {
		u = at
		v = I
		p = l
		w = dA
		goto e
	}
	dB = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dB {
		goto M
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dC
	if dC != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
M:
	au = Fn10747(m, l, dq)
	a = m.M
	if au == 0 {
		K = I
		L = l
		goto g
	}
	dD = 0
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[574])))
	iz = m.Env.PyDict_SetItem(m, iy, dq, au)
	a = m.M
	if iz < dD {
		u = au
		v = I
		p = l
		w = dD
		goto e
	}
	dE = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dE {
		goto N
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dF
	if dF != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
N:
	av = Fn10747(m, l, dp)
	a = m.M
	if av == 0 {
		K = I
		L = l
		goto g
	}
	dG = 0
	iA = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[574])))
	iC = m.Env.PyDict_SetItem(m, iB, dp, av)
	a = m.M
	if iC < dG {
		u = av
		v = I
		p = l
		w = dG
		goto e
	}
	dH = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dH {
		goto O
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dI
	if dI != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
O:
	dJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dJ {
		goto P
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dK
	if dK != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
P:
	bo = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[605])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = iD
	iE = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[606])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iE
	m4 = *(*int64)(unsafe.Add(a, uint32(bo)+uint32(_consts[607])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = m4
	iF = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[608])))
	o = Fn10746(m, iF, b+64, 4)
	a = m.M
	if o != 0 {
		goto bn
	}
	c = 0
	d = 19
	e = O
	goto a
g:
	f = K
	g = L
	h = 0
	goto b
bn:
	bp = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[609])))
	dM = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[607])))
	dN = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[606])))
	U = 19
	dO = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[605])))
	aw = Fn10747(m, o, dO)
	a = m.M
	if aw == 0 {
		K = U
		L = o
		goto g
	}
	dP = 0
	iG = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[574])))
	iI = m.Env.PyDict_SetItem(m, iH, dO, aw)
	a = m.M
	if iI < dP {
		u = aw
		v = U
		p = o
		w = dP
		goto e
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dQ {
		goto Q
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dR
	if dR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
Q:
	ax = Fn10747(m, o, dN)
	a = m.M
	if ax == 0 {
		K = U
		L = o
		goto g
	}
	dS = 0
	iJ = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[574])))
	iL = m.Env.PyDict_SetItem(m, iK, dN, ax)
	a = m.M
	if iL < dS {
		u = ax
		v = U
		p = o
		w = dS
		goto e
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dT {
		goto R
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dU
	if dU != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
R:
	ay = Fn10747(m, o, dM)
	a = m.M
	if ay == 0 {
		K = U
		L = o
		goto g
	}
	dV = 0
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[574])))
	iO = m.Env.PyDict_SetItem(m, iN, dM, ay)
	a = m.M
	if iO < dV {
		u = ay
		v = U
		p = o
		w = dV
		goto e
	}
	dW = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dW {
		goto S
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dX
	if dX != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
S:
	az = Fn10747(m, o, dL)
	a = m.M
	if az == 0 {
		K = U
		L = o
		goto g
	}
	dY = 0
	iP = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[574])))
	iR = m.Env.PyDict_SetItem(m, iQ, dL, az)
	a = m.M
	if iR < dY {
		u = az
		v = U
		p = o
		w = dY
		goto e
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dZ {
		goto T
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = d0
	if d0 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
T:
	d1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d1 {
		goto U
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d2
	if d2 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
U:
	d3 = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[610])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[611])))
	aj = Fn10746(m, iT, b+64, 1)
	a = m.M
	if aj == 0 {
		n = 21
		goto d
	}
	d4 = 21
	iU = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[610])))
	aA = Fn10747(m, aj, d5)
	a = m.M
	if aA == 0 {
		K = d4
		L = aj
		goto g
	}
	d6 = 0
	iV = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[574])))
	iX = m.Env.PyDict_SetItem(m, iW, d5, aA)
	a = m.M
	if iX < d6 {
		u = aA
		v = d4
		p = aj
		w = d6
		goto e
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < d7 {
		goto V
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = d8
	if d8 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
V:
	d9 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < d9 {
		goto W
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ea
	if ea != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
W:
	eb = 0
	bU = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[574])))
	iZ = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[612])))
	i0 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[613])))
	i1 = m.Env.PyDict_SetItem(m, iY, iZ, i0)
	a = m.M
	if !(eb <= i1) {
		c = eb
		d = 23
		e = 1
		goto a
	}
	bV = 0
	bW = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[574])))
	i3 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[614])))
	i4 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[615])))
	i5 = m.Env.PyDict_SetItem(m, i2, i3, i4)
	a = m.M
	if !(bV <= i5) {
		c = bV
		d = 24
		e = 1
		goto a
	}
	i6 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[599])))
	V = Fn10748(m, i7)
	a = m.M
	if V == 0 {
		c = bV
		d = 30
		e = 1
		goto a
	}
	i8 = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[616])))
	i9 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(i9)+72))
	if ed == 0 {
		goto bo
	}
	ja = m.T0[ed].(func(*base.Module, int32, int32) int32)(m, V, ec)
	a = m.M
	P = ja
bp:
	if P != 0 {
		goto bq
	}
	gT = V
	gU = 0
br:
	A = 30
	x = gT
	B = gU
	goto f
bo:
	jb = m.Env.PyObject_GetAttr(m, V, ec)
	a = m.M
	P = jb
	goto bp
bq:
	ee = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ee {
		goto X
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ef
	if ef != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
X:
	eg = 30
	bX = 0
	jc = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[612])))
	y = Fn10748(m, jd)
	a = m.M
	if y == bX {
		Q = bX
		R = eg
		S = P
		goto k
	}
	bY = *(*int32)(unsafe.Add(a, uint32(y)+4))
	je = m.G27
	if bY != je {
		goto bs
	}
	eh = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eh {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = eh + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
bu:
	ei = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ei {
		goto Y
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ej
	if ej != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Y:
	jq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[617])))
	aV = Fn10749(m, b+60, jr)
	a = m.M
	if aV == 0 {
		Q = bX
		R = eg
		S = P
		goto k
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ek = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ek {
		goto Z
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = el
	if el != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
Z:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aV
	aB = Fn10750(m, P, b+68, -2147483647)
	a = m.M
	en = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < en {
		goto aa
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eo
	if eo != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aa:
	ep = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ep {
		goto ab
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eq
	if eq != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ab:
	if aB != 0 {
		goto bv
	}
	n = 30
	goto d
bs:
	jf = m.G26
	if bY != jf {
		goto bw
	}
	jg = m.G26
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+44))
	ji = m.T0[jh].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	bq = ji
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bq
	if bq == 0 {
		gT = y
		gU = P
		goto br
	}
	goto bu
bw:
	jj = m.G10
	if bY == jj {
		jk = m.G10
		jl = *(*int32)(unsafe.Add(a, uint32(jk)+44))
		jm = m.T0[jl].(func(*base.Module, int32) int32)(m, y)
		a = m.M
		bq = jm
		goto ac
	}
	jn = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[579])))
	jp = m.Env.PyObject_Format(m, y, jo)
	a = m.M
	bq = jp
	goto ac
bv:
	er = 0
	es = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[574])))
	jt = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[618])))
	ju = m.Env.PyDict_SetItem(m, js, jt, aB)
	a = m.M
	if !(er <= ju) {
		f = 30
		g = aB
		h = er
		goto b
	}
	et = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < et {
		goto ad
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eu
	if eu != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ad:
	jv = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[599])))
	W = Fn10748(m, jw)
	a = m.M
	if W == 0 {
		goto ae
	}
	jx = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[616])))
	jy = *(*int32)(unsafe.Add(a, uint32(W)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(jy)+72))
	if ew == 0 {
		goto bx
	}
	jz = m.T0[ew].(func(*base.Module, int32, int32) int32)(m, W, ev)
	a = m.M
	ak = jz
by:
	if ak != 0 {
		goto bz
	}
	A = 31
	x = W
	B = 0
	goto f
ae:
	n = 31
	goto d
bx:
	jA = m.Env.PyObject_GetAttr(m, W, ev)
	a = m.M
	ak = jA
	goto by
bz:
	ex = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ex {
		goto af
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ey
	if ey != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
af:
	jB = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[614])))
	aW = Fn10748(m, jC)
	a = m.M
	if aW == 0 {
		i = ak
		j = 31
		k = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aW
	aC = Fn10750(m, ak, b+68, -2147483647)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ez {
		goto ag
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eA
	if eA != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ag:
	eB = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eB {
		goto ah
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eC
	if eC != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ah:
	if aC == 0 {
		goto ae
	}
	eD = 0
	eE = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[574])))
	jE = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[619])))
	jF = m.Env.PyDict_SetItem(m, jD, jE, aC)
	a = m.M
	if !(eD <= jF) {
		f = 31
		g = aC
		h = eD
		goto b
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eF {
		goto ai
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eG
	if eG != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ai:
	jG = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[599])))
	X = Fn10748(m, jH)
	a = m.M
	if X == 0 {
		goto aj
	}
	jI = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[616])))
	jJ = *(*int32)(unsafe.Add(a, uint32(X)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(jJ)+72))
	if eI == 0 {
		goto bA
	}
	jK = m.T0[eI].(func(*base.Module, int32, int32) int32)(m, X, eH)
	a = m.M
	C = jK
bB:
	if C != 0 {
		goto bC
	}
	A = 32
	x = X
	B = 0
	goto f
aj:
	n = 32
	goto d
bA:
	jL = m.Env.PyObject_GetAttr(m, X, eH)
	a = m.M
	C = jL
	goto bB
bC:
	eJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eJ {
		goto ak
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eK
	if eK != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ak:
	b0 = 32
	b1 = 0
	jM = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[612])))
	z = Fn10748(m, jN)
	a = m.M
	if z == b1 {
		Q = b1
		R = b0
		S = C
		goto k
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	jO = m.G27
	if b2 != jO {
		goto bD
	}
	eL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eL {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = eL + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
bF:
	eM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eM {
		goto al
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eN
	if eN != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
al:
	j0 = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[614])))
	r = Fn10748(m, j1)
	a = m.M
	if r == 0 {
		Q = b1
		R = b0
		S = C
		goto k
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	j2 = m.G27
	if b3 != j2 {
		goto bG
	}
	eO = *(*int32)(unsafe.Add(a, uint32(r)))
	if eO <= 1073741823 {
		goto bH
	}
	J = r
q:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b5
	kf = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[620])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kg
	eR = *(*int32)(unsafe.Add(a, uint32(b5)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	kh = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	ki = *(*int32)(unsafe.Add(a, uint32(J)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(J)+16))
	eT = 25
	eU = 31
	eV = 2
	eW = 7
	aX = Fn10751(m, b+48, kh+ki+4, eS<<(uint(eT)%32)>>(uint(eU)%32)+int32(uint32(eS)>>(uint(eV)%32))&eW|(eR<<(uint(eT)%32)>>(uint(eU)%32)+int32(uint32(eR)>>(uint(eV)%32))&eW))
	a = m.M
	if aX == 0 {
		Q = J
		R = b0
		S = C
		goto k
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	eX = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < eX {
		goto am
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = eY
	if eY != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	eZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eZ {
		goto an
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e0
	if e0 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	aD = Fn10750(m, C, b+68, -2147483647)
	a = m.M
	e1 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < e1 {
		goto ao
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = e2
	if e2 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ao:
	e3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < e3 {
		goto ap
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = e4
	if e4 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ap:
	if aD == 0 {
		goto aj
	}
	e5 = 0
	e6 = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[574])))
	kk = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[621])))
	kl = m.Env.PyDict_SetItem(m, kj, kk, aD)
	a = m.M
	if e5 <= kl {
		goto bI
	}
	f = 32
	g = aD
	h = e5
	goto b
bD:
	jP = m.G26
	if b2 != jP {
		goto bJ
	}
	jQ = m.G26
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+44))
	jS = m.T0[jR].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	br = jS
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = br
	if br != 0 {
		goto bF
	}
	A = 32
	x = z
	B = C
	goto f
bJ:
	jT = m.G10
	if b2 == jT {
		jU = m.G10
		jV = *(*int32)(unsafe.Add(a, uint32(jU)+44))
		jW = m.T0[jV].(func(*base.Module, int32) int32)(m, z)
		a = m.M
		br = jW
		goto aq
	}
	jX = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[579])))
	jZ = m.Env.PyObject_Format(m, z, jY)
	a = m.M
	br = jZ
	goto aq
ar:
	if 1073741823 < b4 {
		J = bt
		goto q
	}
	eQ = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eQ
	if eQ != 0 {
		J = bt
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	J = bt
	goto q
bG:
	j3 = m.G26
	if b3 != j3 {
		goto bK
	}
	j4 = m.G26
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+44))
	j6 = m.T0[j5].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	bs = j6
as:
	if bs != 0 {
		goto bL
	}
	A = 32
	x = r
	B = C
	goto f
bH:
	eP = eO + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = eP
	bt = r
	b4 = eP
	goto ar
bK:
	j7 = m.G10
	if b3 == j7 {
		j8 = m.G10
		j9 = *(*int32)(unsafe.Add(a, uint32(j8)+44))
		ka = m.T0[j9].(func(*base.Module, int32) int32)(m, r)
		a = m.M
		bs = ka
		goto as
	}
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[579])))
	kd = m.Env.PyObject_Format(m, r, kc)
	a = m.M
	bs = kd
	goto as
bL:
	ke = *(*int32)(unsafe.Add(a, uint32(r)))
	bt = bs
	b4 = ke
	goto ar
bI:
	e7 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < e7 {
		goto at
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = e8
	if e8 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
at:
	km = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[599])))
	Y = Fn10748(m, kn)
	a = m.M
	if Y == 0 {
		n = 34
		goto d
	}
	ko = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[616])))
	kp = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(kp)+72))
	if fa == 0 {
		goto bM
	}
	kq = m.T0[fa].(func(*base.Module, int32, int32) int32)(m, Y, e9)
	a = m.M
	aE = kq
bN:
	if aE != 0 {
		goto bO
	}
	A = 34
	x = Y
	B = 0
	goto f
bM:
	kr = m.Env.PyObject_GetAttr(m, Y, e9)
	a = m.M
	aE = kr
	goto bN
bO:
	fb = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fb {
		goto au
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fc
	if fc != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
au:
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fd
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[622])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kt
	aF = Fn10750(m, aE, b+68, -2147483647)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fe {
		goto av
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ff
	if ff != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
av:
	if aF == 0 {
		c = fd
		d = 34
		e = 1
		goto a
	}
	fg = 0
	fh = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[574])))
	kv = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[623])))
	kw = m.Env.PyDict_SetItem(m, ku, kv, aF)
	a = m.M
	if !(fg <= kw) {
		f = 34
		g = aF
		h = fg
		goto b
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fi {
		goto aw
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fj
	if fj != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aw:
	kx = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[599])))
	Z = Fn10748(m, ky)
	a = m.M
	if Z == 0 {
		n = 45
		goto d
	}
	kz = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[616])))
	kA = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(kA)+72))
	if fl == 0 {
		goto bP
	}
	kB = m.T0[fl].(func(*base.Module, int32, int32) int32)(m, Z, fk)
	a = m.M
	aG = kB
bQ:
	if aG != 0 {
		goto bR
	}
	Q = 0
	R = 45
	S = Z
	goto k
bP:
	kC = m.Env.PyObject_GetAttr(m, Z, fk)
	a = m.M
	aG = kC
	goto bQ
bR:
	fm = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fm {
		goto ax
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fn
	if fn != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ax:
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fo
	kD = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[624])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kE
	aH = Fn10750(m, aG, b+68, -2147483647)
	a = m.M
	fp = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fp {
		goto ay
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fq
	if fq != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ay:
	if aH == 0 {
		c = fo
		d = 45
		e = 1
		goto a
	}
	fr = 0
	fs = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[574])))
	kG = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[625])))
	kH = m.Env.PyDict_SetItem(m, kF, kG, aH)
	a = m.M
	if !(fr <= kH) {
		f = 45
		g = aH
		h = fr
		goto b
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ft {
		goto az
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fu
	if fu != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
az:
	kI = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[601])))
	aI = Fn10748(m, kJ)
	a = m.M
	if aI == 0 {
		n = 57
		goto d
	}
	fv = 0
	kK = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[626])))
	aJ = Fn10752(m, aI, kL, fv)
	a = m.M
	if aJ == 0 {
		f = 57
		g = aI
		h = fv
		goto b
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fw {
		goto aA
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fx
	if fx != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aA:
	fy = 0
	fz = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[574])))
	kN = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[627])))
	kO = m.Env.PyDict_SetItem(m, kM, kN, aJ)
	a = m.M
	if !(fy <= kO) {
		A = 57
		x = aJ
		B = fy
		goto f
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fA {
		goto aB
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fB
	if fB != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aB:
	kP = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[587])))
	kQ = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	kR = m.G26
	if kQ != kR {
		goto bS
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fC {
		al = aK
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = fC + 1
	al = aK
aC:
	fE = 0
	fF = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[574])))
	kT = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[628])))
	kU = m.Env.PyDict_SetItem(m, kS, kT, al)
	a = m.M
	if fE <= kU {
		goto bT
	}
	A = 60
	x = al
	B = fE
	goto f
bS:
	fD = m.Env.PyNumber_Long(m, aK)
	a = m.M
	if fD != 0 {
		al = fD
		goto aC
	}
	n = 60
	goto d
bT:
	fG = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fG {
		goto aD
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fH
	if fH != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aD:
	kV = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[588])))
	kW = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	kX = m.G26
	if kW != kX {
		goto bU
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fI {
		am = aL
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = fI + 1
	am = aL
aE:
	fK = 0
	fL = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[574])))
	kZ = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[629])))
	k0 = m.Env.PyDict_SetItem(m, kY, kZ, am)
	a = m.M
	if fK <= k0 {
		goto bV
	}
	A = 62
	x = am
	B = fK
	goto f
bU:
	fJ = m.Env.PyNumber_Long(m, aL)
	a = m.M
	if fJ != 0 {
		am = fJ
		goto aE
	}
	n = 62
	goto d
bV:
	fM = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fM {
		goto aF
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fN
	if fN != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aF:
	k1 = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[609])))
	an = Fn10748(m, k2)
	a = m.M
	if an == 0 {
		n = 63
		goto d
	}
	fO = m.G1
	m5 = *(*int64)(unsafe.Add(a, uint32(fO)+uint32(_consts[630])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(fO)+uint32(_consts[631])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = m6
	aM = m.Env.PyTuple_FromArray(m, b+64, int32(4))
	a = m.M
	if aM == 0 {
		A = 63
		x = an
		B = 0
		goto f
	}
	aN = Fn10753(m, an, aM)
	a = m.M
	if aN == 0 {
		u = 0
		v = 63
		p = aM
		w = an
		goto e
	}
	fP = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fP {
		goto aG
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fQ
	if fQ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aG:
	fR = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fR {
		goto aH
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fS
	if fS != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aH:
	fT = 0
	fU = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[574])))
	k4 = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[632])))
	k5 = m.Env.PyDict_SetItem(m, k3, k4, aN)
	a = m.M
	if !(fT <= k5) {
		i = aN
		j = 63
		k = fT
		goto c
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fV {
		goto aI
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fW
	if fW != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aI:
	s = m.Env.PyDict_New(m)
	a = m.M
	if s == 0 {
		n = 66
		goto d
	}
	fX = 0
	bu = 66
	fY = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[633])))
	k7 = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[632])))
	k8 = m.Env.PyDict_SetItem(m, s, k6, k7)
	a = m.M
	if k8 < fX {
		i = s
		j = bu
		k = fX
		goto c
	}
	fZ = 0
	f0 = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[634])))
	la = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[635])))
	lb = m.Env.PyDict_SetItem(m, s, k9, la)
	a = m.M
	if lb < fZ {
		i = s
		j = bu
		k = fZ
		goto c
	}
	b7 = 0
	f1 = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[636])))
	ld = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[637])))
	le = m.Env.PyDict_SetItem(m, s, lc, ld)
	a = m.M
	if le < b7 {
		i = s
		j = bu
		k = b7
		goto c
	}
	aY = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[638])))
	lg = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[639])))
	lh = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[574])))
	li = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[640])))
	aa = Fn10754(m, aY+925840, lf, lg, lh, li)
	a = m.M
	if aa == 0 {
		i = s
		j = bu
		k = b7
		goto c
	}
	lj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+76)) = s
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aZ {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ + 1
	if aZ == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ
	if aZ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	f2 = 0
	f3 = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[574])))
	ll = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[638])))
	lm = m.Env.PyDict_SetItem(m, lk, ll, aa)
	a = m.M
	if !(f2 <= lm) {
		f = 66
		g = aa
		h = f2
		goto b
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < f4 {
		goto aJ
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = f5
	if f5 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aJ:
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		n = 77
		goto d
	}
	f6 = 0
	b8 = 77
	f7 = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[641])))
	lo = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[642])))
	lp = m.Env.PyDict_SetItem(m, D, ln, lo)
	a = m.M
	if lp < f6 {
		f = b8
		g = D
		h = f6
		goto b
	}
	b9 = 0
	f8 = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[636])))
	lr = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[601])))
	ls = m.Env.PyDict_SetItem(m, D, lq, lr)
	a = m.M
	if ls < b9 {
		f = b8
		g = D
		h = b9
		goto b
	}
	a0 = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[643])))
	lu = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[639])))
	lv = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[574])))
	lw = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[644])))
	ab = Fn10754(m, a0+925856, lt, lu, lv, lw)
	a = m.M
	if ab == 0 {
		f = b8
		g = D
		h = b9
		goto b
	}
	lx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+76)) = D
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a1 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a1 + 1
	if a1 == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a1
	if a1 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	f9 = 0
	ga = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[574])))
	lz = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[643])))
	lA = m.Env.PyDict_SetItem(m, ly, lz, ab)
	a = m.M
	if !(f9 <= lA) {
		i = ab
		j = 77
		k = f9
		goto c
	}
	gb = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gb {
		goto aK
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gc
	if gc != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aK:
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		n = 89
		goto d
	}
	gd = 0
	bv = 89
	ge = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[633])))
	lC = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[645])))
	lD = m.Env.PyDict_SetItem(m, t, lB, lC)
	a = m.M
	if lD < gd {
		i = t
		j = bv
		k = gd
		goto c
	}
	gf = 0
	gg = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[646])))
	lF = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[647])))
	lG = m.Env.PyDict_SetItem(m, t, lE, lF)
	a = m.M
	if lG < gf {
		i = t
		j = bv
		k = gf
		goto c
	}
	ca = 0
	gh = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[636])))
	lI = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[648])))
	lJ = m.Env.PyDict_SetItem(m, t, lH, lI)
	a = m.M
	if lJ < ca {
		i = t
		j = bv
		k = ca
		goto c
	}
	a2 = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[649])))
	lL = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[639])))
	lM = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[574])))
	lN = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[650])))
	ac = Fn10754(m, a2+925872, lK, lL, lM, lN)
	a = m.M
	if ac == 0 {
		i = t
		j = bv
		k = ca
		goto c
	}
	lO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+76)) = t
	a3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a3 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = a3 + 1
	if a3 == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = a3
	if a3 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	gi = 0
	gj = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[574])))
	lQ = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[649])))
	lR = m.Env.PyDict_SetItem(m, lP, lQ, ac)
	a = m.M
	if !(gi <= lR) {
		f = 89
		g = ac
		h = gi
		goto b
	}
	gk = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gk {
		goto aL
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gl
	if gl != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aL:
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		n = 105
		goto d
	}
	gm = 0
	cb = 105
	gn = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[633])))
	lT = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[651])))
	lU = m.Env.PyDict_SetItem(m, E, lS, lT)
	a = m.M
	if lU < gm {
		f = cb
		g = E
		h = gm
		goto b
	}
	cc = 0
	gp = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[636])))
	lW = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[600])))
	lX = m.Env.PyDict_SetItem(m, E, lV, lW)
	a = m.M
	if lX < cc {
		f = cb
		g = E
		h = cc
		goto b
	}
	a4 = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[652])))
	lZ = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[639])))
	l1 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[574])))
	l2 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[653])))
	ad = Fn10754(m, a4+925888, lY, lZ, l1, l2)
	a = m.M
	if ad == 0 {
		f = cb
		g = E
		h = cc
		goto b
	}
	l3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+76)) = E
	a5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a5 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a5 + 1
	if a5 == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a5
	if a5 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
u:
	gq = 0
	gr = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[574])))
	l5 = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[652])))
	l6 = m.Env.PyDict_SetItem(m, l4, l5, ad)
	a = m.M
	if !(gq <= l6) {
		i = ad
		j = 105
		k = gq
		goto c
	}
	gs = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gs {
		goto aM
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gt
	if gt != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aM:
	F = m.Env.PyDict_New(m)
	a = m.M
	if F == 0 {
		n = 137
		goto d
	}
	gu = 0
	cd = 137
	gv = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[633])))
	l8 = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[654])))
	l9 = m.Env.PyDict_SetItem(m, F, l7, l8)
	a = m.M
	if l9 < gu {
		i = F
		j = cd
		k = gu
		goto c
	}
	ce = 0
	gw = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[636])))
	mb = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[602])))
	mc = m.Env.PyDict_SetItem(m, F, ma, mb)
	a = m.M
	if mc < ce {
		i = F
		j = cd
		k = ce
		goto c
	}
	a6 = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[655])))
	me = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[639])))
	mf = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[574])))
	mg = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[656])))
	ae = Fn10754(m, a6+925904, md, me, mf, mg)
	a = m.M
	if ae == 0 {
		i = F
		j = cd
		k = ce
		goto c
	}
	mh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+76)) = F
	a7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a7 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a7 + 1
	if a7 == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a7
	if a7 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
v:
	gx = 0
	gy = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[574])))
	mj = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[655])))
	mk = m.Env.PyDict_SetItem(m, mi, mj, ae)
	a = m.M
	if !(gx <= mk) {
		f = 137
		g = ae
		h = gx
		goto b
	}
	gz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gz {
		goto aN
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gA
	if gA != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aN:
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		n = 175
		goto d
	}
	gB = 0
	cf = 175
	gC = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[633])))
	mm = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[657])))
	mn = m.Env.PyDict_SetItem(m, G, ml, mm)
	a = m.M
	if mn < gB {
		f = cf
		g = G
		h = gB
		goto b
	}
	cg = 0
	gD = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[636])))
	mp = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[601])))
	mq = m.Env.PyDict_SetItem(m, G, mo, mp)
	a = m.M
	if mq < cg {
		f = cf
		g = G
		h = cg
		goto b
	}
	a8 = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[658])))
	ms = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[639])))
	mt = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[574])))
	mu = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[659])))
	af = Fn10754(m, a8+925920, mr, ms, mt, mu)
	a = m.M
	if af == 0 {
		f = cf
		g = G
		h = cg
		goto b
	}
	mv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+76)) = G
	a9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a9 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = a9 + 1
	if a9 == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = a9
	if a9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
w:
	gE = 0
	gF = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[574])))
	mx = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[658])))
	my = m.Env.PyDict_SetItem(m, mw, mx, af)
	a = m.M
	if !(gE <= my) {
		i = af
		j = 175
		k = gE
		goto c
	}
	gG = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gG {
		goto aO
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gH
	if gH != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aO:
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		n = 213
		goto d
	}
	gI = 0
	ch = 213
	gJ = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[633])))
	mA = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[632])))
	mB = m.Env.PyDict_SetItem(m, H, mz, mA)
	a = m.M
	if mB < gI {
		i = H
		j = ch
		k = gI
		goto c
	}
	ci = 0
	gK = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[636])))
	mD = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[603])))
	mE = m.Env.PyDict_SetItem(m, H, mC, mD)
	a = m.M
	if mE < ci {
		i = H
		j = ch
		k = ci
		goto c
	}
	ba = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[660])))
	mG = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[639])))
	mH = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[574])))
	mI = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[661])))
	ag = Fn10754(m, ba+925936, mF, mG, mH, mI)
	a = m.M
	if ag == 0 {
		i = H
		j = ch
		k = ci
		goto c
	}
	mJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+76)) = H
	bb = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bb {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bb + 1
	if bb == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bb
	if bb != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
x:
	gL = 0
	gM = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[574])))
	mL = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[660])))
	mM = m.Env.PyDict_SetItem(m, mK, mL, ag)
	a = m.M
	if !(gL <= mM) {
		f = 213
		g = ag
		h = gL
		goto b
	}
	gN = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gN {
		goto aP
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gO
	if gO != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aP:
	aO = m.Env.PyDict_New(m)
	a = m.M
	if aO == 0 {
		goto G
	}
	gP = 0
	gQ = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[574])))
	mO = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[662])))
	mP = m.Env.PyDict_SetItem(m, mN, mO, aO)
	a = m.M
	if !(gP <= mP) {
		f = 1
		g = aO
		h = gP
		goto b
	}
	gR = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gR {
		goto h
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gS
	if gS != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	goto h
bi:
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = g5
	g6 = 0
	if g5 == g6 {
		ha = ck
		goto C
	}
	c = g6
	d = ck
	e = 0
	goto a
ba:
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = g8
	g9 = 0
	if g8 == g9 {
		ha = cl
		goto C
	}
	c = g9
	d = cl
	e = 0
	goto a
aU:
	mX = m.Env.PyErr_Occurred(m)
	a = m.M
	if mX != 0 {
		goto h
	}
	mY = m.G1
	mZ = m.G3
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	m.Env.PyErr_SetString(m, m0, mY+60755)
	a = m.M
	goto h
aW:
	hl = 0
	goto aX
}
