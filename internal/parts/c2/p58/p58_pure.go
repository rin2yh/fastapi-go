//go:build !arm64 && !amd64

package p58

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p57"
	"unsafe"
)

func Fn576(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, h, e, i, f, j, g, k, c int32
	d = 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != h {
		c = d
		goto a
	}
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if i != j {
		c = d
		goto a
	}
	g = 1
	if b == g {
		goto b
	}
	k = m.Env.Memcmp(m, e, f, b)
	a = m.M
	if k != 0 {
		c = g
		goto a
	}
b:
	c = 0
a:
	return c
}
func Fn589(m *base.Module) int32 {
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
	Fn435(m, dG+24793, j, dG+2336)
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
func Fn897(m *base.Module, l0 int32) int32 {
	a := m.M
	var fH, e, fI, bX, fJ, fK, fL, bY, bZ, aS, a9, b0, b1, b2, b3, b4 int32
	var b5, ba, fM, fN, fO, fP, bb, b6, bc, b7, fQ, b8, bd, fR, b9, fS int32
	var ca, cb, cc, cd, ce, cf, cg, be, l, ar, ch, ci, bf, fT, fU, V int32
	var aT, P, fV, fW, cj, ck, fX, cl, cm, bg, as, fY, fZ, bh, aU, bi int32
	var bj, aV, aW, bk, bl, aX, bm, f0, f1, cn, co, aY, f2, aZ, cp, cq int32
	var f3, cr, cs, bn, a0, ct, f4, cu, cv, bo, bp, cw, cx, cy, cz, cA int32
	var bq, br, bs, f5, f6, f7, cB, f8, cC, f9, cD, ga, cE, at, cF, cG int32
	var cH, cI, gb, gc, cJ, gd, ge, gf, gg, bt, gh, gi, gj, gk, bu, gl int32
	var gm, cK, gn, gp, gq, gr, gs, gt, cL, gu, W, gv, Q, cM, gw, cN int32
	var X, gx, gy, gz, cO, cP, cQ, cR, cS, gA, gB, R, cT, gC, cU, Y int32
	var gD, gE, gF, cV, cW, cX, cY, bv, gG, gH, gI, z, cZ, c0, a1, c1 int32
	var Z, gJ, gK, gL, c2, c3, aa, gM, gN, gO, c4, c5, c6, c7, c8, gP int32
	var gQ, S, c9, gR, da, ab, gS, gT, gU, db, dc, dd, de, a2, gV, gW int32
	var gX, gY, n, bw, df, dg, ac, dh, ad, gZ, g0, g1, di, dj, ae, g2 int32
	var g3, g4, dk, dl, af, g5, g6, g7, dm, dn, do, dp, dq, g8, g9, T int32
	var dr, ha, ds, ag, hb, hc, hd, dt, du, dv, dw, dx, he, hf, au, hg int32
	var hh, ah, dy, dz, dA, dB, hi, hj, hk, dC, dD, hl, hm, ai, hn, ho int32
	var av, aj, dE, dF, dG, dH, bx, dI, hp, hq, hr, dJ, dK, hs, ht, ak int32
	var hu, hv, U, dL, dM, hw, hx, al, dN, r, dO, dP, dQ, dR, hy, hz int32
	var dS, dT, dU, by, a3, bz, dV, I, dW, dX, hA, hB, hC, dY, dZ, hD int32
	var hE, am, hF, hG, hH, aw, hI, hJ, s, d0, d1, d2, d3, hK, hL, d4 int32
	var d5, d6, hM, bA, a4, d7, J, hN, hO, an, d8, d9, ea, eb, hP, hQ int32
	var hR, ec, ed, t, ee, bB, ef, hS, hT, hU, bC, eg, hV, hW, hX, ax int32
	var hY, hZ, h0, h1, A, h2, h3, bD, eh, ay, ei, h4, h5, h6, ej, ek int32
	var o, a5, el, h7, h8, h9, em, ia, ib, ic, en, id, ie, ig, az, ih int32
	var ii, ij, ik, B, il, im, bE, eo, aA, ep, eq, in, io, ip, er, es int32
	var k, et, aB, eu, iq, ir, is, ev, ew, it, iu, iv, ex, ey, iw, ix int32
	var iy, bF, ez, iz, iA, iB, aC, iC, iD, iE, iF, C, iG, iH, bG, eA int32
	var aD, eB, iI, iJ, iK, eC, eD, p, a6, eE, iL, iM, iN, eF, iO, iP int32
	var iQ, eG, iR, iS, iT, aE, iU, iV, iW, iX, D, iY, iZ, bH, eH, aF int32
	var eI, eJ, i0, i1, i2, eK, eL, u, eM, bI, eN, i3, i4, i5, bJ, eO int32
	var i6, i7, i8, aG, i9, ja, jb, jc, E, jd, je, bK, eP, aH, eQ, jf int32
	var jg, jh, eR, eS, v, bL, eT, ji, jj, jk, eU, jl, jm, jn, aI, jo int32
	var jp, jq, jr, F, js, jt, bM, eV, aJ, eW, eX, ju, jv, jw, eY, eZ int32
	var w, e0, bN, e1, jx, jy, jz, bO, e2, jA, jB, jC, aK, jD, jE, jF int32
	var jG, K, jH, aL, e3, jI, jJ, jK, e4, e5, x, bP, e6, jL, jM, jN int32
	var e7, jO, jP, jQ, aM, jR, jS, jT, jU, L, jV, aN, e8, e9, jW, jX int32
	var jY, fa, fb, y, fc, bQ, fd, jZ, j0, j1, bR, fe, j2, j3, j4, aO int32
	var j5, j6, j7, j8, N, j9, aP, ff, ka, kb, kc, fg, fh, q, a7, fi int32
	var kd, ke, kf, fj, kg, kh, ki, fk, kj, kk, kl, aQ, km, kn, ko, kp int32
	var O, kq, aR, fl, fm, kr, ks, kt, fn, fo, ao, fp, fq, ku, kv, kw int32
	var fr, fs, bS, ft, g, h, fu, fv, G, H, b, c, d, fw, fx, ap int32
	var aq, fy, fz, f, kx, ky, kz, bT, bU, fA, fB, i, j, kA, fC, kB int32
	var kC, bV, fD, a8, kD, fE, fF, kE, kF, kG, kH, kI, kJ, fG, bW int32
	_, _, _, _, _, _, _, _, _, _, _ = fQ, h2, il, iG, iY, jd, js, jH, jV, j9, kq
	fH = m.G0
	e = fH - 256
	m.G0 = e
	fI = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[409])))
	if bX == 0 {
		goto aq
	}
	if bX != l0 {
		goto ar
	}
	bW = 0
u:
	m.G0 = e + 256
	return bW
aq:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bY {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bY + 1
as:
	bZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[409]))) = l0
	aS = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[410]))) = aS
	a9 = 0
	if aS != 0 {
		goto at
	}
	i = a9
	j = 1
c:
	kA = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[409])))
	if fC == 0 {
		goto au
	}
	kB = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[410])))
	if i^1|base.B2i32(kC == 0) != 0 {
		a8 = fC
		goto av
	}
	bV = m.G1
	Fn911(m, bV+66920, j, bV+4364)
	a = m.M
	fD = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[409])))
	if fD == 0 {
		goto g
	}
	a8 = fD
av:
	kD = m.G1
	*(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[409]))) = 0
	fE = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fE {
		goto g
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fF
	if fF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
g:
	kI = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[409])))
	if kJ != 0 {
		goto aw
	}
	fG = -1
ax:
	bW = fG
	goto u
ar:
	fJ = m.G1
	fK = m.G6
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	m.Env.PyErr_SetString(m, fL, fJ+123721)
	a = m.M
	bW = -1
	goto u
at:
	b0 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < b0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = b0 + 1
ay:
	b1 = m.G1
	b2 = m.Env.PyImport_AddModuleRef(m, b1+19681)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[411]))) = b2
	if b2 == 0 {
		i = a9
		j = 1
		goto c
	}
	b3 = m.G1
	b4 = m.Env.PyImport_AddModuleRef(m, b3+63466)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[412]))) = b4
	if b4 == 0 {
		i = a9
		j = 1
		goto c
	}
	b5 = 0
	ba = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[409])))
	fN = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[411])))
	fO = m.Env.PyObject_SetAttrString(m, fM, ba+95811, fN)
	a = m.M
	if !(b5 <= fO) {
		i = b5
		j = 1
		goto c
	}
	fP = m.G7
	bb = *(*int32)(unsafe.Add(a, uint32(fP)))
	if bb&-65536 == 51314688 {
		goto az
	}
	b6 = 16
	*(*int32)(unsafe.Add(a, uint32(e+32))) = int32(uint32(bb) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+36))) = int32(uint32(bb)>>(uint(b6)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 64424509443
	bc = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bc + 66925
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = bc + 54375
	b7 = e + 48
	fQ = m.Env.PyOS_snprintf(m, b7, int32(200), bc+72655, e+b6)
	a = m.M
	b8 = 1
	bd = 0
	fR = m.Env.PyErr_WarnEx(m, bd, b7, b8)
	a = m.M
	if fR < bd {
		i = bd
		j = b8
		goto c
	}
az:
	b9 = 0
	fS = m.G1
	ca = m.Env.PyTuple_New(m, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[413]))) = ca
	if ca == 0 {
		i = b9
		j = 1
		goto c
	}
	cb = 0
	cc = m.G1
	cd = m.Env.PyBytes_FromStringAndSize(m, cc+125320, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[414]))) = cd
	if cd == 0 {
		i = cb
		j = 1
		goto c
	}
	ce = 0
	cf = m.G1
	cg = m.Env.PyUnicode_FromStringAndSize(m, cf+125320, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[415]))) = cg
	if cg == 0 {
		i = ce
		j = 1
		goto c
	}
	be = 0
	l = m.Env.PyBytes_FromStringAndSize(m, be, int32(1179))
	a = m.M
	if l == be {
		i = be
		j = 1
		goto c
	}
	ar = l + 16
	ch = 0
	ci = ch
	bf = ch
aA:
	fT = m.G1
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(fT+174384+bf))))
	V = ci
	aT = fU | 65280
	P = bf + 1
aB:
	if aT&1 == 0 {
		goto aC
	}
	fV = m.G1
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(fV+174384+P))))
	*(*uint8)(unsafe.Add(a, uint32(ar+V))) = uint8(fW)
	cj = 1
	aV = V + cj
	aW = P + cj
aD:
	if 1179 <= uint32(aV) {
		goto aE
	}
	if aT&512 == 0 {
		ci = aV
		bf = aW
		goto aA
	}
	V = aV
	aT = int32(uint32(aT) >> 1)
	P = aW
	goto aB
aE:
	if aW != 936 {
		goto aF
	}
	bk = 0
	bl = bk
	aX = bk
	bm = bk
aG:
	f0 = m.G1
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(f0+174016+aX))))
	cn = f1 & 63
	co = 0
	aY = m.Env.PyUnicode_DecodeUTF8(m, ar+bl, cn, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aY
	if aY == co {
		aZ = aY
		goto v
	}
	if uint32(bm) < 12 {
		aZ = aY
		goto v
	}
	m.Env.PyUnicode_InternInPlace(m, e+48)
	a = m.M
	f2 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	aZ = f2
v:
	if aZ != 0 {
		goto aH
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cp {
		goto w
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cq
	if cq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	i = 0
	j = 1
	goto c
aC:
	ck = P + 2
	fX = m.G1
	cl = fX + 174384 + P
	cm = int32(*(*int8)(unsafe.Add(a, uint32(cl))))
	bg = cm & 255
	as = int32(*(*uint8)(unsafe.Add(a, uint32(cl+1))))
	if cm <= -1 {
		goto aI
	}
	bh = ck
	aU = as
	bi = bg
x:
	bj = aU + 3
	if bj == 0 {
		goto aJ
	}
	base.MemoryCopy(m, ar+V, ar+(V-(bi+aU))+-3, bj)
aJ:
	aV = bj + V
	aW = bh
	goto aD
aI:
	if !(base.I32_extend8_s(as) < 0) {
		bh = ck
		aU = as & 31
		bi = as<<2&384 + bg
		goto x
	}
	fY = m.G1
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(fY+174384+P+2))))
	bh = P + 3
	aU = fZ
	bi = as<<7&16256 + bg
	goto x
aF:
	kx = m.G1
	ky = m.G6
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	m.Env.PyErr_SetString(m, kz, kx+71636)
	a = m.M
	bT = 0
	bU = 1
	fA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fA {
		i = bT
		j = bU
		goto c
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fB
	if fB != 0 {
		i = bT
		j = bU
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	i = bT
	j = bU
	goto c
aK:
	bn = cr
	a0 = -40
aL:
	ct = m.G1
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(ct+174336+a0+40))))
	cu = f4 & 127
	cv = m.Env.PyBytes_FromStringAndSize(m, ar+bn, cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ct+958756+a0+492))) = cv
	if cv != 0 {
		goto aM
	}
	bo = 0
	bp = 1
	cw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cw {
		i = bo
		j = bp
		goto c
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cx
	if cx != 0 {
		i = bo
		j = bp
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	i = bo
	j = bp
	goto c
aH:
	f3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(f3+958756+aX+140))) = aZ
	cr = bl + cn
	cs = bm + 1
	if cs != 78 {
		bl = cr
		aX = aX + 4
		bm = cs
		goto aG
	}
	goto aK
aN:
	cz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cz {
		goto y
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cA
	if cA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	bq = 140
aO:
	br = 0
	bs = 1
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5+958756+bq)))
	f7 = m.Env.PyObject_Hash(m, f6)
	a = m.M
	if f7 == -1 {
		i = br
		j = bs
		goto c
	}
	cB = bq + 4
	if cB != 492 {
		bq = cB
		goto aO
	}
	f8 = m.G1
	cC = m.Env.PyLong_FromLong(m, int32(33))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[416]))) = cC
	if cC == 0 {
		i = br
		j = bs
		goto c
	}
	f9 = m.G1
	cD = m.Env.PyLong_FromLong(m, int32(127))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[417]))) = cD
	if cD == 0 {
		i = br
		j = bs
		goto c
	}
	ga = m.G8
	*(*int32)(unsafe.Add(a, uint32(e))) = ga
	cE = 1
	at = m.Env.PyTuple_Pack(m, cE, e)
	a = m.M
	if at == 0 {
		goto aP
	}
	cF = m.G1
	cG = Fn898(m, 0, cF+780976, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[418]))) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cH {
		cJ = cG
		goto aQ
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cI
	if cI != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aR:
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[418])))
	cJ = gc
aQ:
	if cJ != 0 {
		goto aS
	}
aP:
	gd = m.Env.PyErr_Occurred(m)
	a = m.M
	if gd != 0 {
		f = cE
		goto b
	}
aS:
	ge = m.Env.PyErr_Occurred(m)
	a = m.M
	if ge != 0 {
		goto e
	}
	gf = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[419])))
	if gg == 0 {
		goto aT
	}
	bt = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[409])))
	gi = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[420])))
	gj = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[421])))
	gk = m.Env.PyObject_SetAttr(m, gh, gi, gj)
	a = m.M
	if gk < 0 {
		goto e
	}
aT:
	bu = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bu == 0 {
		goto e
	}
	gl = m.G1
	gm = m.Env.PyDict_GetItemString(m, bu, gl+66925)
	a = m.M
	if gm != 0 {
		goto aU
	}
	cK = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[409])))
	gp = m.Env.PyDict_SetItemString(m, bu, cK+66925, gn)
	a = m.M
	if gp < 0 {
		goto e
	}
aU:
	gq = Fn899(m)
	a = m.M
	if gq < 0 {
		goto e
	}
	gr = Fn900(m)
	a = m.M
	if gr < 0 {
		goto e
	}
	gs = Fn901(m)
	a = m.M
	if gs < 0 {
		goto e
	}
	gt = Fn902(m)
	a = m.M
	if gt < 0 {
		goto e
	}
	cL = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[422])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = gu
	W = 1
	gv = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[423])))
	Q = Fn903(m, gv, e+48, W)
	a = m.M
	if Q != 0 {
		goto aV
	}
	i = W
	j = 4
	goto c
aM:
	cy = a0 + 4
	if cy != 0 {
		bn = bn + cu
		a0 = cy
		goto aL
	}
	goto aN
b:
	i = 1
	j = f
	goto c
e:
	f = 1
	goto b
aV:
	cM = 4
	gw = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[422])))
	X = Fn904(m, Q, cN)
	a = m.M
	if X == 0 {
		G = Q
		H = cM
		goto f
	}
	gx = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[410])))
	gz = m.Env.PyDict_SetItem(m, gy, cN, X)
	a = m.M
	if gz < 0 {
		b = Q
		c = cM
		d = X
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cO {
		goto z
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cP
	if cP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
z:
	cQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cQ {
		goto A
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cR
	if cR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
A:
	cS = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[424])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[425])))
	R = Fn903(m, gB, e+48, 1)
	a = m.M
	if R != 0 {
		goto aW
	}
	f = 5
	goto b
h:
	fy = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fy {
		i = W
		j = ap
		goto c
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fz
	if fz != 0 {
		i = W
		j = ap
		goto c
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	i = W
	j = ap
	goto c
a:
	fw = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fw {
		goto B
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fx
	if fx != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
B:
	if d == 0 {
		i = W
		j = c
		goto c
	}
	ap = c
	aq = d
	goto h
f:
	b = G
	c = H
	d = 0
	goto a
aW:
	cT = 5
	gC = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[424])))
	Y = Fn904(m, R, cU)
	a = m.M
	if Y == 0 {
		G = R
		H = cT
		goto f
	}
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[410])))
	gF = m.Env.PyDict_SetItem(m, gE, cU, Y)
	a = m.M
	if gF < 0 {
		b = R
		c = cT
		d = Y
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cV {
		goto C
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cW
	if cW != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
C:
	cX = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cX {
		goto D
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cY
	if cY != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
D:
	bv = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[427])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[428])))
	z = Fn903(m, gI, e+48, 2)
	a = m.M
	if z == 0 {
		f = 6
		goto b
	}
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[427])))
	a1 = 6
	c1 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[426])))
	Z = Fn904(m, z, c1)
	a = m.M
	if Z == 0 {
		G = z
		H = a1
		goto f
	}
	gJ = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[410])))
	gL = m.Env.PyDict_SetItem(m, gK, c1, Z)
	a = m.M
	if gL < 0 {
		b = z
		c = a1
		d = Z
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c2 {
		goto E
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c3
	if c3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
E:
	aa = Fn904(m, z, c0)
	a = m.M
	if aa == 0 {
		G = z
		H = a1
		goto f
	}
	gM = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[410])))
	gO = m.Env.PyDict_SetItem(m, gN, c0, aa)
	a = m.M
	if gO < 0 {
		b = z
		c = a1
		d = aa
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c4 {
		goto F
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = c5
	if c5 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
F:
	c6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c6 {
		goto G
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c7
	if c7 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
G:
	c8 = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[429])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[430])))
	S = Fn903(m, gQ, e+48, 1)
	a = m.M
	if S == 0 {
		f = 7
		goto b
	}
	c9 = 7
	gR = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[429])))
	ab = Fn904(m, S, da)
	a = m.M
	if ab == 0 {
		G = S
		H = c9
		goto f
	}
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[410])))
	gU = m.Env.PyDict_SetItem(m, gT, da, ab)
	a = m.M
	if gU < 0 {
		b = S
		c = c9
		d = ab
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < db {
		goto H
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dc
	if dc != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
H:
	dd = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dd {
		goto I
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = de
	if de != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
I:
	a2 = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[433])))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[434])))
	n = Fn903(m, gY, e+48, 3)
	a = m.M
	if n == 0 {
		f = 9
		goto b
	}
	bw = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[433])))
	dg = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[432])))
	ac = 9
	dh = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[431])))
	ad = Fn904(m, n, dh)
	a = m.M
	if ad == 0 {
		G = n
		H = ac
		goto f
	}
	gZ = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[410])))
	g1 = m.Env.PyDict_SetItem(m, g0, dh, ad)
	a = m.M
	if g1 < 0 {
		b = n
		c = ac
		d = ad
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < di {
		goto J
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dj
	if dj != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
J:
	ae = Fn904(m, n, dg)
	a = m.M
	if ae == 0 {
		G = n
		H = ac
		goto f
	}
	g2 = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[410])))
	g4 = m.Env.PyDict_SetItem(m, g3, dg, ae)
	a = m.M
	if g4 < 0 {
		b = n
		c = ac
		d = ae
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dk {
		goto K
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dl
	if dl != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
K:
	af = Fn904(m, n, df)
	a = m.M
	if af == 0 {
		G = n
		H = ac
		goto f
	}
	g5 = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[410])))
	g7 = m.Env.PyDict_SetItem(m, g6, df, af)
	a = m.M
	if g7 < 0 {
		b = n
		c = ac
		d = af
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dm {
		goto L
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dn
	if dn != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
L:
	do = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < do {
		goto M
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dp
	if dp != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
M:
	dq = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[436])))
	T = Fn903(m, g9, e+48, 1)
	a = m.M
	if T == 0 {
		f = 10
		goto b
	}
	dr = 10
	ha = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[435])))
	ag = Fn904(m, T, ds)
	a = m.M
	if ag == 0 {
		G = T
		H = dr
		goto f
	}
	hb = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[410])))
	hd = m.Env.PyDict_SetItem(m, hc, ds, ag)
	a = m.M
	if hd < 0 {
		b = T
		c = dr
		d = ag
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dt {
		goto N
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = du
	if du != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
N:
	dv = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dv {
		goto O
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dw
	if dw != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
O:
	dx = 12
	he = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[431])))
	au = Fn905(m, hf)
	a = m.M
	if au == 0 {
		f = dx
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	hg = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = hh
	ah = Fn906(m, au, e+52, -2147483647)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dy {
		goto P
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dz
	if dz != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
P:
	if ah == 0 {
		f = dx
		goto b
	}
	dA = 0
	dB = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[410])))
	hj = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[438])))
	hk = m.Env.PyDict_SetItem(m, hi, hj, ah)
	a = m.M
	if !(dA <= hk) {
		b = ah
		c = 12
		d = dA
		goto a
	}
	dC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dC {
		goto Q
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dD
	if dD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
Q:
	hl = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[424])))
	ai = Fn905(m, hm)
	a = m.M
	if ai == 0 {
		goto R
	}
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[420])))
	av = Fn905(m, ho)
	a = m.M
	if av != 0 {
		goto aX
	}
	ap = 13
	aq = ai
	goto h
R:
	f = 13
	goto b
aX:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = av
	aj = Fn906(m, ai, e+52, -2147483647)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dE {
		goto S
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dF
	if dF != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
S:
	dG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dG {
		goto T
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dH
	if dH != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
T:
	if aj == 0 {
		goto R
	}
	bx = 0
	dI = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[410])))
	hq = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[439])))
	hr = m.Env.PyDict_SetItem(m, hp, hq, aj)
	a = m.M
	if !(bx <= hr) {
		b = aj
		c = 13
		d = bx
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dJ {
		goto U
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dK
	if dK != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
U:
	hs = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[427])))
	ak = Fn905(m, ht)
	a = m.M
	if ak == 0 {
		f = 16
		goto b
	}
	hu = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[440])))
	U = m.Env.PyNumber_Add(m, hv, ak)
	a = m.M
	if U == 0 {
		b = ak
		c = 16
		d = bx
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dL {
		goto V
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dM
	if dM != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
V:
	hw = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[426])))
	al = Fn905(m, hx)
	a = m.M
	if al == 0 {
		ap = 16
		aq = U
		goto h
	}
	dN = 16
	r = Fn907(m, U, al)
	a = m.M
	if r == 0 {
		b = al
		c = dN
		d = U
		goto a
	}
	dO = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dO {
		goto W
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dP
	if dP != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
W:
	dQ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dQ {
		goto X
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dR
	if dR != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
X:
	hy = *(*int32)(unsafe.Add(a, uint32(r)+4))
	hz = m.G48
	if hy != hz {
		goto aY
	}
	dS = *(*int32)(unsafe.Add(a, uint32(r)))
	if dS <= 1073741823 {
		goto aZ
	}
	I = r
i:
	dW = 0
	dX = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[410])))
	hB = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[441])))
	hC = m.Env.PyDict_SetItem(m, hA, hB, I)
	a = m.M
	if hC < dW {
		b = I
		c = dN
		d = dW
		goto a
	}
	dY = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dY {
		goto Y
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dZ
	if dZ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Y:
	hD = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[442])))
	am = Fn908(m, hE)
	a = m.M
	if am == 0 {
		goto Z
	}
	hF = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[443])))
	hH = m.G46
	aw = Fn909(m, hH, hG)
	a = m.M
	if aw != 0 {
		goto a0
	}
	ap = 18
	aq = am
	goto h
Z:
	f = 18
	goto b
d:
	fu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fu {
		f = g
		goto b
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fv
	if fv != 0 {
		f = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	f = g
	goto b
a1:
	bS = 16
	if 1073741823 < by {
		f = bS
		goto b
	}
	ft = by + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ft
	if ft != 0 {
		f = bS
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	f = bS
	goto b
aa:
	if 1073741823 < bz {
		I = a3
		goto i
	}
	dV = bz + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dV
	if dV != 0 {
		I = a3
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	I = a3
	goto i
aY:
	dU = m.Env.PyFrozenSet_New(m, r)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(r)))
	if dU == 0 {
		goto a1
	}
	a3 = dU
	bz = by
	goto aa
aZ:
	dT = dS + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = dT
	a3 = r
	bz = dT
	goto aa
a0:
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = aw
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = am
	s = Fn906(m, hJ, e+52, -2147483646)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < d0 {
		goto ab
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = d1
	if d1 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ab:
	d2 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d2 {
		goto ac
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d3
	if d3 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ac:
	if s == 0 {
		goto Z
	}
	hK = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hL = m.G48
	if hK != hL {
		goto a2
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if d4 <= 1073741823 {
		goto a3
	}
	J = s
j:
	hN = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[445])))
	an = m.Env.PyNumber_Subtract(m, J, hO)
	a = m.M
	if an != 0 {
		goto a4
	}
	g = 18
	h = J
	goto d
ad:
	if 1073741823 < bA {
		J = a4
		goto j
	}
	d7 = bA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d7
	if d7 != 0 {
		J = a4
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	J = a4
	goto j
a2:
	d6 = m.Env.PyFrozenSet_New(m, s)
	a = m.M
	if d6 != 0 {
		goto a5
	}
	b = s
	c = 18
	d = 0
	goto a
a3:
	d5 = d4 + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = d5
	bA = d5
	a4 = s
	goto ad
a5:
	hM = *(*int32)(unsafe.Add(a, uint32(s)))
	bA = hM
	a4 = d6
	goto ad
a4:
	d8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < d8 {
		goto ae
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = d9
	if d9 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ae:
	ea = 0
	eb = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[410])))
	hQ = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[446])))
	hR = m.Env.PyDict_SetItem(m, hP, hQ, an)
	a = m.M
	if !(ea <= hR) {
		b = an
		c = 18
		d = ea
		goto a
	}
	ec = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ec {
		goto af
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ed
	if ed != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
af:
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		f = 21
		goto b
	}
	ee = 0
	bB = 21
	ef = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[447])))
	hT = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[448])))
	hU = m.Env.PyDict_SetItem(m, t, hS, hT)
	a = m.M
	if hU < ee {
		b = t
		c = bB
		d = ee
		goto a
	}
	bC = 0
	eg = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[449])))
	hW = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[450])))
	hX = m.Env.PyDict_SetItem(m, t, hV, hW)
	a = m.M
	if hX < bC {
		b = t
		c = bB
		d = bC
		goto a
	}
	ax = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[451])))
	hZ = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[452])))
	h0 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[410])))
	h1 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[453])))
	A = Fn910(m, ax+780816, hY, hZ, h0, h1)
	a = m.M
	if A == 0 {
		b = t
		c = bB
		d = bC
		goto a
	}
	h2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	h3 = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[454])))
	*(*int32)(unsafe.Add(a, uint32(A)+64)) = bD
	eh = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < eh {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = eh + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(A)+76)) = t
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ay {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ay + 1
	if ay == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	ei = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[410])))
	h5 = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[451])))
	h6 = m.Env.PyDict_SetItem(m, h4, h5, A)
	a = m.M
	if !(0 <= h6) {
		g = 21
		h = A
		goto d
	}
	ej = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ej {
		goto ag
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ek
	if ek != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ag:
	o = m.Env.PyDict_New(m)
	a = m.M
	if o == 0 {
		f = 35
		goto b
	}
	a5 = 35
	el = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[455])))
	h8 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[456])))
	h9 = m.Env.PyDict_SetItem(m, o, h7, h8)
	a = m.M
	if h9 < 0 {
		g = a5
		h = o
		goto d
	}
	em = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[447])))
	ib = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[448])))
	ic = m.Env.PyDict_SetItem(m, o, ia, ib)
	a = m.M
	if ic < 0 {
		g = a5
		h = o
		goto d
	}
	en = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[449])))
	ie = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[457])))
	ig = m.Env.PyDict_SetItem(m, o, id, ie)
	a = m.M
	if ig < 0 {
		g = a5
		h = o
		goto d
	}
	az = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[458])))
	ii = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[452])))
	ij = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[410])))
	ik = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[459])))
	B = Fn910(m, az+780832, ih, ii, ij, ik)
	a = m.M
	if B == 0 {
		g = a5
		h = o
		goto d
	}
	il = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	im = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[454])))
	*(*int32)(unsafe.Add(a, uint32(B)+64)) = bE
	eo = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < eo {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = eo + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(B)+76)) = o
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aA {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aA + 1
	if aA == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aA
	if aA != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	ep = 0
	eq = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[410])))
	io = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[458])))
	ip = m.Env.PyDict_SetItem(m, in, io, B)
	a = m.M
	if !(ep <= ip) {
		b = B
		c = 35
		d = ep
		goto a
	}
	er = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < er {
		goto ah
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = es
	if es != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ah:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		f = 50
		goto b
	}
	et = 0
	aB = 50
	eu = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[455])))
	ir = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[456])))
	is = m.Env.PyDict_SetItem(m, k, iq, ir)
	a = m.M
	if is < et {
		b = k
		c = aB
		d = et
		goto a
	}
	ev = 0
	ew = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[460])))
	iu = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[461])))
	iv = m.Env.PyDict_SetItem(m, k, it, iu)
	a = m.M
	if iv < ev {
		b = k
		c = aB
		d = ev
		goto a
	}
	ex = 0
	ey = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[447])))
	ix = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[448])))
	iy = m.Env.PyDict_SetItem(m, k, iw, ix)
	a = m.M
	if iy < ex {
		b = k
		c = aB
		d = ex
		goto a
	}
	bF = 0
	ez = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[449])))
	iA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[435])))
	iB = m.Env.PyDict_SetItem(m, k, iz, iA)
	a = m.M
	if iB < bF {
		b = k
		c = aB
		d = bF
		goto a
	}
	aC = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[462])))
	iD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[452])))
	iE = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[410])))
	iF = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[463])))
	C = Fn910(m, aC+780848, iC, iD, iE, iF)
	a = m.M
	if C == 0 {
		b = k
		c = aB
		d = bF
		goto a
	}
	iG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	iH = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[454])))
	*(*int32)(unsafe.Add(a, uint32(C)+64)) = bG
	eA = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < eA {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = eA + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(C)+76)) = k
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aD + 1
	if aD == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aD
	if aD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	eB = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[410])))
	iJ = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[462])))
	iK = m.Env.PyDict_SetItem(m, iI, iJ, C)
	a = m.M
	if !(0 <= iK) {
		g = 50
		h = C
		goto d
	}
	eC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eC {
		goto ai
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eD
	if eD != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ai:
	p = m.Env.PyDict_New(m)
	a = m.M
	if p == 0 {
		f = 66
		goto b
	}
	a6 = 66
	eE = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[455])))
	iM = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[456])))
	iN = m.Env.PyDict_SetItem(m, p, iL, iM)
	a = m.M
	if iN < 0 {
		g = a6
		h = p
		goto d
	}
	eF = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[447])))
	iP = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[448])))
	iQ = m.Env.PyDict_SetItem(m, p, iO, iP)
	a = m.M
	if iQ < 0 {
		g = a6
		h = p
		goto d
	}
	eG = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[449])))
	iS = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[435])))
	iT = m.Env.PyDict_SetItem(m, p, iR, iS)
	a = m.M
	if iT < 0 {
		g = a6
		h = p
		goto d
	}
	aE = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[464])))
	iV = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[452])))
	iW = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[410])))
	iX = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[465])))
	D = Fn910(m, aE+780864, iU, iV, iW, iX)
	a = m.M
	if D == 0 {
		g = a6
		h = p
		goto d
	}
	iY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	iZ = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[454])))
	*(*int32)(unsafe.Add(a, uint32(D)+64)) = bH
	eH = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < eH {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = eH + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(D)+76)) = p
	aF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aF {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aF + 1
	if aF == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	eI = 0
	eJ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[410])))
	i1 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[464])))
	i2 = m.Env.PyDict_SetItem(m, i0, i1, D)
	a = m.M
	if !(eI <= i2) {
		b = D
		c = 66
		d = eI
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eK {
		goto aj
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eL
	if eL != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aj:
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		f = 82
		goto b
	}
	eM = 0
	bI = 82
	eN = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[447])))
	i4 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[448])))
	i5 = m.Env.PyDict_SetItem(m, u, i3, i4)
	a = m.M
	if i5 < eM {
		b = u
		c = bI
		d = eM
		goto a
	}
	bJ = 0
	eO = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[449])))
	i7 = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[435])))
	i8 = m.Env.PyDict_SetItem(m, u, i6, i7)
	a = m.M
	if i8 < bJ {
		b = u
		c = bI
		d = bJ
		goto a
	}
	aG = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[466])))
	ja = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[452])))
	jb = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[410])))
	jc = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[467])))
	E = Fn910(m, aG+780880, i9, ja, jb, jc)
	a = m.M
	if E == 0 {
		b = u
		c = bI
		d = bJ
		goto a
	}
	jd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	je = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[454])))
	*(*int32)(unsafe.Add(a, uint32(E)+64)) = bK
	eP = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < eP {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = eP + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(E)+76)) = u
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aH {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aH + 1
	if aH == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aH
	if aH != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	eQ = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[410])))
	jg = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[466])))
	jh = m.Env.PyDict_SetItem(m, jf, jg, E)
	a = m.M
	if !(0 <= jh) {
		g = 82
		h = E
		goto d
	}
	eR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eR {
		goto ak
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eS
	if eS != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ak:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		f = 94
		goto b
	}
	bL = 94
	eT = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[447])))
	jj = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[448])))
	jk = m.Env.PyDict_SetItem(m, v, ji, jj)
	a = m.M
	if jk < 0 {
		g = bL
		h = v
		goto d
	}
	eU = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[449])))
	jm = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[468])))
	jn = m.Env.PyDict_SetItem(m, v, jl, jm)
	a = m.M
	if jn < 0 {
		g = bL
		h = v
		goto d
	}
	aI = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[469])))
	jp = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[452])))
	jq = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[410])))
	jr = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[470])))
	F = Fn910(m, aI+780896, jo, jp, jq, jr)
	a = m.M
	if F == 0 {
		g = bL
		h = v
		goto d
	}
	js = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	jt = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[454])))
	*(*int32)(unsafe.Add(a, uint32(F)+64)) = bM
	eV = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < eV {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = eV + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(F)+76)) = v
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ + 1
	if aJ == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	eW = 0
	eX = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[410])))
	jv = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[469])))
	jw = m.Env.PyDict_SetItem(m, ju, jv, F)
	a = m.M
	if !(eW <= jw) {
		b = F
		c = 94
		d = eW
		goto a
	}
	eY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eY {
		goto al
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eZ
	if eZ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
al:
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		f = 101
		goto b
	}
	e0 = 0
	bN = 101
	e1 = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[455])))
	jy = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[456])))
	jz = m.Env.PyDict_SetItem(m, w, jx, jy)
	a = m.M
	if jz < e0 {
		b = w
		c = bN
		d = e0
		goto a
	}
	bO = 0
	e2 = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[449])))
	jB = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[471])))
	jC = m.Env.PyDict_SetItem(m, w, jA, jB)
	a = m.M
	if jC < bO {
		b = w
		c = bN
		d = bO
		goto a
	}
	aK = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[472])))
	jE = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[452])))
	jF = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[410])))
	jG = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[473])))
	K = Fn910(m, aK+780912, jD, jE, jF, jG)
	a = m.M
	if K == 0 {
		b = w
		c = bN
		d = bO
		goto a
	}
	jH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+76)) = w
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aL + 1
	if aL == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
q:
	e3 = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[410])))
	jJ = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[472])))
	jK = m.Env.PyDict_SetItem(m, jI, jJ, K)
	a = m.M
	if !(0 <= jK) {
		g = 101
		h = K
		goto d
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e4 {
		goto am
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e5
	if e5 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
am:
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		f = 105
		goto b
	}
	bP = 105
	e6 = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[474])))
	jM = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[456])))
	jN = m.Env.PyDict_SetItem(m, x, jL, jM)
	a = m.M
	if jN < 0 {
		g = bP
		h = x
		goto d
	}
	e7 = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[449])))
	jP = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[471])))
	jQ = m.Env.PyDict_SetItem(m, x, jO, jP)
	a = m.M
	if jQ < 0 {
		g = bP
		h = x
		goto d
	}
	aM = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[475])))
	jS = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[452])))
	jT = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[410])))
	jU = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[476])))
	L = Fn910(m, aM+780928, jR, jS, jT, jU)
	a = m.M
	if L == 0 {
		g = bP
		h = x
		goto d
	}
	jV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+76)) = x
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aN + 1
	if aN == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	e8 = 0
	e9 = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[410])))
	jX = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[475])))
	jY = m.Env.PyDict_SetItem(m, jW, jX, L)
	a = m.M
	if !(e8 <= jY) {
		b = L
		c = 105
		d = e8
		goto a
	}
	fa = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fa {
		goto an
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fb
	if fb != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
an:
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		f = 110
		goto b
	}
	fc = 0
	bQ = 110
	fd = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[460])))
	j0 = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[461])))
	j1 = m.Env.PyDict_SetItem(m, y, jZ, j0)
	a = m.M
	if j1 < fc {
		b = y
		c = bQ
		d = fc
		goto a
	}
	bR = 0
	fe = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[449])))
	j3 = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[471])))
	j4 = m.Env.PyDict_SetItem(m, y, j2, j3)
	a = m.M
	if j4 < bR {
		b = y
		c = bQ
		d = bR
		goto a
	}
	aO = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[477])))
	j6 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[452])))
	j7 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[410])))
	j8 = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[478])))
	N = Fn910(m, aO+780944, j5, j6, j7, j8)
	a = m.M
	if N == 0 {
		b = y
		c = bQ
		d = bR
		goto a
	}
	j9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+76)) = y
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aP + 1
	if aP == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	ff = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[410])))
	kb = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[477])))
	kc = m.Env.PyDict_SetItem(m, ka, kb, N)
	a = m.M
	if !(0 <= kc) {
		g = 110
		h = N
		goto d
	}
	fg = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fg {
		goto ao
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fh
	if fh != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ao:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		f = 116
		goto b
	}
	a7 = 116
	fi = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[479])))
	ke = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[456])))
	kf = m.Env.PyDict_SetItem(m, q, kd, ke)
	a = m.M
	if kf < 0 {
		g = a7
		h = q
		goto d
	}
	fj = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[460])))
	kh = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[456])))
	ki = m.Env.PyDict_SetItem(m, q, kg, kh)
	a = m.M
	if ki < 0 {
		g = a7
		h = q
		goto d
	}
	fk = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[449])))
	kk = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[471])))
	kl = m.Env.PyDict_SetItem(m, q, kj, kk)
	a = m.M
	if kl < 0 {
		g = a7
		h = q
		goto d
	}
	aQ = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[480])))
	kn = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[452])))
	ko = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[410])))
	kp = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[481])))
	O = Fn910(m, aQ+780960, km, kn, ko, kp)
	a = m.M
	if O == 0 {
		g = a7
		h = q
		goto d
	}
	kq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+76)) = q
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aR {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aR + 1
	if aR == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aR
	if aR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	fl = 0
	fm = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[410])))
	ks = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[480])))
	kt = m.Env.PyDict_SetItem(m, kr, ks, O)
	a = m.M
	if !(fl <= kt) {
		b = O
		c = 116
		d = fl
		goto a
	}
	fn = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fn {
		goto ap
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fo
	if fo != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ap:
	ao = m.Env.PyDict_New(m)
	a = m.M
	if ao == 0 {
		goto e
	}
	fp = 0
	fq = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[410])))
	kv = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[482])))
	kw = m.Env.PyDict_SetItem(m, ku, kv, ao)
	a = m.M
	if !(fp <= kw) {
		b = ao
		c = 1
		d = fp
		goto a
	}
	fr = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fr {
		goto g
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fs
	if fs != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto g
au:
	kE = m.Env.PyErr_Occurred(m)
	a = m.M
	if kE != 0 {
		goto g
	}
	kF = m.G1
	kG = m.G3
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	m.Env.PyErr_SetString(m, kH, kF+66920)
	a = m.M
	goto g
aw:
	fG = 0
	goto ax
}
func Fn5914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gK, b, cg, gL, aU, ch, bh, ci, bi, cj, gM, gN, bj, ck, bk, cl int32
	var aV, gO, gP, gQ, gR, gS, cm, bl, bm, cn, gT, co, cp, bn, R, S int32
	var gU, gV, gW, gX, cq, gY, c, q, gZ, g0, g1, cr, cs, ct, cu, cv int32
	var g2, g3, cw, g4, g5, g6, i, T, g7, am, g8, g9, bo, ha, hb, hc int32
	var cx, v, hd, he, hf, hg, hh, bp, cy, cz, cA, hi, an, cB, cC, cD int32
	var hj, bq, hk, ao, cE, cF, hl, hm, hn, cG, r, cH, ho, hp, cI, hq int32
	var hr, hs, U, ht, hu, br, bs, cJ, cK, cL, cM, ap, cN, V, cO, W int32
	var cP, cQ, cR, cS, cT, cU, cV, hv, hw, hx, cW, cX, cY, cZ, hy, hz int32
	var c0, hA, hB, hC, j, hD, aq, hE, hF, bt, hG, hH, hI, c1, w, hJ int32
	var hK, hL, hM, hN, bu, c2, c3, c4, hO, ar, c5, c6, bv, hP, hQ, c7 int32
	var c8, hR, bw, hS, as, c9, da, hT, hU, hV, db, s, dc, hW, hX, dd int32
	var hY, hZ, h0, X, h1, h2, bx, by, de, df, dg, dh, at, di, Y, dj int32
	var Z, dk, dl, dm, dn, do, dp, dq, h3, h4, h5, dr, ds, dt, du, h6 int32
	var h7, dv, h8, h9, ia, k, ib, au, ic, id, bz, ie, ig, ih, dw, x int32
	var ii, ij, ik, il, im, bA, dx, dy, dz, in, av, dA, dB, dC, dD, io int32
	var ip, aW, g, dE, dF, aw, dG, dH, dI, dJ, iq, bB, ir, ax, dK, dL int32
	var is, it, iu, dM, dN, iv, bC, iw, ay, dO, dP, ix, iy, iz, dQ, y int32
	var iA, iB, bD, bE, dR, dS, dT, dU, az, dV, aa, dW, t, dX, dY, dZ int32
	var d0, bF, iC, iD, iE, iF, d1, d2, d3, d4, d5, d6, d7, iG, bG, iH int32
	var aA, d8, d9, iI, iJ, iK, ea, z, iL, eb, iM, ec, iN, iO, A, ed int32
	var ee, ef, iP, iQ, bH, bI, eg, eh, ei, ej, ab, aB, ek, el, em, aC int32
	var en, eo, ep, eq, er, iR, iS, G, es, et, eu, ev, ew, ex, iT, iU int32
	var H, iV, iW, bJ, bK, ey, ez, eA, eB, aD, eC, bL, eD, ac, eE, eF int32
	var eG, iX, iY, iZ, eH, eI, bM, eJ, i0, i1, eK, i2, i3, i4, N, eL int32
	var i5, i6, eM, eN, eO, eP, i7, i8, I, i9, eQ, ja, eR, jb, jc, B int32
	var eS, eT, jd, je, bN, bO, eU, eV, eW, eX, eY, aE, bP, eZ, aF, e0 int32
	var e1, e2, jf, jg, J, e3, e4, e5, e6, e7, e8, jh, ji, K, jj, jk int32
	var bQ, bR, e9, fa, fb, fc, aG, fd, bS, fe, ad, ff, fg, fh, jl, jm int32
	var jn, fi, fj, bT, fk, jo, jp, fl, jq, jr, js, h, bU, jt, fm, fn int32
	var ju, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, aX, bV, jF, aY, bW int32
	var fo, L, jG, jH, aH, fp, fq, fr, jI, jJ, aI, fs, ft, fu, aJ, fv int32
	var fw, fx, aK, fy, fz, bX, n, fA, jK, jL, fB, jM, jN, jO, u, bY int32
	var fC, fD, fE, fF, fG, jP, jQ, jR, jS, O, fH, fI, jT, jU, bZ, b0 int32
	var fJ, fK, fL, fM, ae, fN, fO, aL, P, fP, fQ, fR, fS, fT, fU, fV int32
	var jV, jW, fW, jX, jY, jZ, Q, fX, b1, j0, fY, fZ, f0, f1, f2, b2 int32
	var b3, b4, o, p, f3, aZ, a0, a1, f4, f5, a2, b5, f6, f7, f8, b6 int32
	var b7, b8, b9, ca, cb, f9, C, D, E, F, a3, cc, cd, ce, cf, ga int32
	var gb, gc, gd, ge, gf, a4, a5, a6, a7, aM, gg, gh, aN, aO, aP, aQ int32
	var aR, gi, gj, gk, gl, gm, gn, gp, af, ag, ah, ai, a8, a9, ba, bb int32
	var gq, gr, gs, gt, gu, gv, d, e, f, gw, aj, ak, al, gx, gy, gz int32
	var gA, l, bc, gB, gC, bd, gD, gE, aS, be, j1, j2, j3, bf, gF, gG int32
	var bg, gH, gI, gJ, aT int32
	var j4 int64
	_, _ = gQ, j3
	gK = m.G0
	b = gK - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	cg = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[483])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gL
	j4 = *(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[484])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j4
	if l3 == 0 {
		goto I
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aU < 0 {
		goto f
	}
	if aU == 0 {
		goto I
	}
	ch = l1 + l2<<2
	switch l2 {
	case 0:
		goto a0
	case 1:
		goto J
	case 2:
		goto a1
	default:
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aV = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aV + 17520
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aV + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aV + 27635
	gO = m.G15
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = m.Env.PyErr_Format(m, gP, aV+124861, b)
	a = m.M
g:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bg == 0 {
		goto q
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gH {
		goto q
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gI
	if gI != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
q:
	gJ = m.G1
	Fn5700(m, gJ+17484, 264, gJ+3818)
	a = m.M
	aT = 0
h:
	m.G0 = b + 80
	return aT
f:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bf == 0 {
		goto g
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gF {
		goto g
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gG
	if gG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = be + 17520
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = be + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = be + 27635
	j1 = m.G15
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	j3 = m.Env.PyErr_Format(m, j2, be+124861, b+32)
	a = m.M
	goto f
a3:
	aS = R + 2
	goto e
a4:
	aS = R + 3
	goto e
i:
	gY = m.G18
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if gY == q {
		goto K
	}
	gZ = m.G17
	if q == gZ {
		goto K
	}
	g0 = m.G5
	if q != g0 {
		goto a5
	}
K:
	g1 = m.G18
	ct = base.B2i32(q == g1)
a6:
	if ct != 0 {
		goto a7
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cu {
		l = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cu + 1
	l = c
c:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bc == 0 {
		goto r
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gB {
		goto r
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gC
	if gC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
r:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bd == 0 {
		aT = l
		goto h
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gD {
		aT = l
		goto h
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gE
	if gE != 0 {
		aT = l
		goto h
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	aT = l
	goto h
L:
	cm = (2 - l2) & 3
	if cm == 0 {
		bn = l2
		goto a8
	}
	bl = l2
	bm = b + 56 + l2<<2
	cn = cm
a9:
	gT = *(*int32)(unsafe.Add(a, uint32(bm)))
	if gT == 0 {
		aS = bl
		goto e
	}
	co = bl + 1
	cp = cn + -1
	if cp != 0 {
		bl = co
		bm = bm + 4
		cn = cp
		goto a9
	}
	bn = co
a8:
	if uint32(l2+1) < 3 {
		goto i
	}
	R = bn
	S = b + 56 + bn<<2
ba:
	gU = *(*int32)(unsafe.Add(a, uint32(S)))
	if gU == 0 {
		aS = R
		goto e
	}
	gV = *(*int32)(unsafe.Add(a, uint32(S+4)))
	if gV != 0 {
		goto bb
	}
	aS = R + 1
	goto e
a0:
	gR = m.G1
	gS = Fn5903(m, l3, ch, b+64, b+56, l2, aU, gR+17520)
	a = m.M
	if gS < 0 {
		goto f
	}
	goto L
I:
	if l2 != 2 {
		goto a2
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	ck = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ck {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = ck + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cl {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cl + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bk
	goto i
J:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	cj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cj {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cj + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bi
	gM = m.G1
	gN = Fn5903(m, l3, ch, b+64, b+56, l2, aU, gM+17520)
	a = m.M
	if gN < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto L
a1:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ci {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = ci + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bh
	goto J
bb:
	gW = *(*int32)(unsafe.Add(a, uint32(S+8)))
	if gW == 0 {
		goto a3
	}
	gX = *(*int32)(unsafe.Add(a, uint32(S+12)))
	if gX == 0 {
		goto a4
	}
	cq = R + 4
	if cq != 2 {
		R = cq
		S = S + 16
		goto ba
	}
	goto i
s:
	if ak == 0 {
		goto t
	}
	gx = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gx {
		goto t
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gy
	if gy != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
t:
	if al == 0 {
		l = aj
		goto c
	}
	gz = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gz {
		l = aj
		goto c
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gA
	if gA != 0 {
		l = aj
		goto c
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	l = aj
	goto c
a:
	gw = m.G1
	Fn5700(m, gw+17484, f, gw+3818)
	a = m.M
	aj = 0
	ak = d
	al = e
	goto s
a5:
	cr = 0
	cs = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if cr <= cs {
		ct = cs
		goto a6
	}
	d = cr
	e = 0
	f = 271
	goto a
a7:
	cv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g2 = m.G16
	g3 = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[485])))
	if cv == g2 {
		goto bg
	}
	g4 = m.G35
	if cv != g4 {
		goto bh
	}
bg:
	g5 = Fn5686(m, c, cw)
	a = m.M
	i = g5
bi:
	T = 0
	if i != 0 {
		goto bj
	}
	d = T
	e = 0
	f = 277
	goto a
bh:
	g6 = m.Env.PyObject_GetItem(m, c, cw)
	a = m.M
	i = g6
	goto bi
bj:
	g7 = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[486])))
	g8 = m.G5
	if am != g8 {
		goto bk
	}
	g9 = m.G5
	if i != g9 {
		goto j
	}
	an = 1
k:
	cB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cB {
		goto M
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cC
	if cC != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	if an == 0 {
		goto bl
	}
	cD = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[487])))
	bq = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[488])))
	hk = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, hj, bq, hk)
	a = m.M
	if ao == 0 {
		goto bm
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cE {
		r = ao
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cE + 1
	r = ao
N:
	cH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ho = m.G16
	hp = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[489])))
	if cH == ho {
		goto bn
	}
	hq = m.G35
	if cH != hq {
		goto bo
	}
bn:
	hr = Fn5686(m, c, cI)
	a = m.M
	U = hr
bp:
	if U != 0 {
		goto bq
	}
	f7 = r
	f8 = 278
br:
	b6 = 0
	aN = b6
	aO = f7
	aP = b6
	aQ = b6
	aR = f8
O:
	gi = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gi {
		af = aN
		ag = aP
		ah = aQ
		ai = aR
		goto l
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gj
	if gj != 0 {
		af = aN
		ag = aP
		ah = aQ
		ai = aR
		goto l
	}
	gk = aN
	gl = aO
	gm = aP
	gn = aQ
	gp = aR
bs:
	m.Env.X_Py_Dealloc(m, gl)
	a = m.M
	af = gk
	ag = gm
	ah = gn
	ai = gp
l:
	if af == 0 {
		d = ag
		e = ah
		f = ai
		goto a
	}
	a8 = af
	a9 = ag
	ba = ah
	bb = ai
bt:
	gq = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gq {
		d = a9
		e = ba
		f = bb
		goto a
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gr
	if gr != 0 {
		d = a9
		e = ba
		f = bb
		goto a
	}
	gs = a8
	gt = ba
	gu = a9
	gv = bb
bu:
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
	d = gu
	e = gt
	f = gv
	goto a
u:
	gg = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gg {
		goto P
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gh
	if gh != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
P:
	if a4 != 0 {
		goto bv
	}
	d = a7
	e = a5
	f = a6
	goto a
Q:
	a4 = 0
	a5 = gc
	a6 = gd
	a7 = ge
	aM = gf
	goto u
R:
	ga = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ga {
		goto S
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gb
	if gb != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
S:
	if cf != 0 {
		gc = cc
		gd = cd
		ge = ce
		gf = cf
		goto Q
	}
	d = ce
	e = cc
	f = cd
	goto a
d:
	a3 = C
	cc = D
	cd = E
	ce = F
	cf = 0
	goto R
v:
	f9 = 0
	C = ca
	D = f9
	E = cb
	F = f9
	goto d
w:
	C = b7
	D = 0
	E = b8
	F = b9
	goto d
bw:
	hi = m.Env.PyUnicode_Equal(m, i, am)
	a = m.M
	an = base.B2i32(hi != 0)
	goto k
j:
	cx = 277
	v = m.Env.PyObject_RichCompare(m, i, am, int32(2))
	a = m.M
	if v == 0 {
		ca = i
		cb = cx
		goto v
	}
	hd = m.G18
	if v == hd {
		goto T
	}
	he = m.G17
	if v == he {
		goto T
	}
	hf = m.G5
	if v != hf {
		goto bx
	}
T:
	hg = m.G18
	bp = base.B2i32(v == hg)
by:
	cy = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cy {
		goto U
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cz
	if cz != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
U:
	cA = 0
	if cA <= bp {
		an = bp
		goto k
	}
	b7 = i
	b8 = cx
	b9 = cA
	goto w
bk:
	bo = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ha = m.G10
	if bo == ha {
		goto j
	}
	hb = m.G26
	if bo != hb {
		goto bz
	}
	if i != am {
		goto j
	}
	an = 1
	goto k
bz:
	hc = m.G27
	if bo != hc {
		goto j
	}
	if i != am {
		goto bw
	}
	an = 1
	goto k
bx:
	hh = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	bp = hh
	goto by
V:
	d = T
	e = 0
	f = 278
	goto a
x:
	f6 = 0
	d = f6
	e = f6
	f = b5
	goto a
bl:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hy = m.G16
	hz = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[485])))
	if cZ == hy {
		goto bA
	}
	hA = m.G35
	if cZ != hA {
		goto bB
	}
bA:
	hB = Fn5686(m, c, c0)
	a = m.M
	j = hB
bC:
	if j != 0 {
		goto bD
	}
	d = T
	e = 0
	f = 280
	goto a
bm:
	cF = m.Env.PyErr_Occurred(m)
	a = m.M
	if cF == 0 {
		goto bE
	}
	hl = m.G22
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hn = m.Env.PyErr_GivenExceptionMatches(m, cF, hm)
	a = m.M
	if hn == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bE:
	cG = Fn5703(m, bq)
	a = m.M
	if cG == 0 {
		goto V
	}
	r = cG
	goto N
bo:
	hs = m.Env.PyObject_GetItem(m, c, cI)
	a = m.M
	U = hs
	goto bp
bq:
	ht = *(*int32)(unsafe.Add(a, uint32(r)+4))
	hu = m.G12
	if ht == hu {
		goto bF
	}
	ap = r
	cN = b + 68
	V = 0
	cO = -2147483646
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	W = Fn5687(m, ap, cN, cO)
	a = m.M
	if V == 0 {
		goto y
	}
	cP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cP {
		goto y
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cQ
	if cQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
y:
	cR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cR {
		goto W
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cS
	if cS != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
W:
	cT = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cT {
		goto X
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cU
	if cU != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
X:
	if W != 0 {
		goto bH
	}
	b5 = 278
	goto x
bF:
	br = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cJ {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cJ + 1
bI:
	cK = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cK {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cK + 1
bJ:
	cL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cL {
		goto Y
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cM
	if cM != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Y:
	ap = br
	cN = b + 64
	V = bs
	cO = 3
	goto bG
bH:
	cV = 0
	hv = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[489])))
	hx = m.Env.PyObject_SetItem(m, c, hw, W)
	a = m.M
	if !(cV <= hx) {
		C = W
		D = 0
		E = 278
		F = cV
		goto d
	}
	cW = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cW {
		goto Z
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cX
	if cX != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
Z:
	cY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cY {
		l = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cY + 1
	l = c
	goto c
bB:
	hC = m.Env.PyObject_GetItem(m, c, c0)
	a = m.M
	j = hC
	goto bC
bD:
	hD = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[490])))
	hE = m.G5
	if aq != hE {
		goto bK
	}
	hF = m.G5
	if j != hF {
		goto m
	}
	ar = 1
n:
	c5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c5 {
		goto aa
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c6
	if c6 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aa:
	if ar == 0 {
		goto ab
	}
	bv = 0
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[489])))
	c7 = m.Env.PySequence_Contains(m, c, hQ)
	a = m.M
	if bv <= c7 {
		goto bL
	}
	d = 0
	e = bv
	f = 280
	goto a
bM:
	hO = m.Env.PyUnicode_Equal(m, j, aq)
	a = m.M
	ar = base.B2i32(hO != 0)
	goto n
m:
	c1 = 280
	w = m.Env.PyObject_RichCompare(m, j, aq, int32(2))
	a = m.M
	if w == 0 {
		ca = j
		cb = c1
		goto v
	}
	hJ = m.G18
	if w == hJ {
		goto ac
	}
	hK = m.G17
	if w == hK {
		goto ac
	}
	hL = m.G5
	if w != hL {
		goto bN
	}
ac:
	hM = m.G18
	bu = base.B2i32(w == hM)
bO:
	c2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c2 {
		goto ad
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c3
	if c3 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ad:
	c4 = 0
	if bu < c4 {
		b7 = j
		b8 = c1
		b9 = c4
		goto w
	}
	ar = bu
	goto n
bK:
	bt = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hG = m.G10
	if bt == hG {
		goto m
	}
	hH = m.G26
	if bt != hH {
		goto bP
	}
	if j != aq {
		goto m
	}
	ar = 1
	goto n
bP:
	hI = m.G27
	if bt != hI {
		goto m
	}
	if j != aq {
		goto bM
	}
	ar = 1
	goto n
bN:
	hN = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	bu = hN
	goto bO
ae:
	d = 0
	e = bv
	f = 281
	goto a
af:
	f4 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if f4 <= 1073741823 {
		goto bQ
	}
	af = aZ
	ag = 0
	ah = 0
	ai = a1
	goto l
ab:
	du = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h6 = m.G16
	h7 = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[485])))
	if du == h6 {
		goto bR
	}
	h8 = m.G35
	if du != h8 {
		goto bS
	}
bR:
	h9 = Fn5686(m, c, dv)
	a = m.M
	k = h9
bT:
	if k != 0 {
		goto bU
	}
	d = T
	e = 0
	f = 283
	goto a
bL:
	if c7 != 1 {
		goto ab
	}
	c8 = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[487])))
	bw = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[488])))
	hS = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, hR, bw, hS)
	a = m.M
	if as == 0 {
		goto bV
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c9 {
		s = as
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = c9 + 1
	s = as
ag:
	dc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hW = m.G16
	hX = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[489])))
	if dc == hW {
		goto bW
	}
	hY = m.G35
	if dc != hY {
		goto bX
	}
bW:
	hZ = Fn5686(m, c, dd)
	a = m.M
	X = hZ
bY:
	if X != 0 {
		goto bZ
	}
	aZ = 0
	a0 = s
	a1 = 281
	goto af
bV:
	da = m.Env.PyErr_Occurred(m)
	a = m.M
	if da == 0 {
		goto b0
	}
	hT = m.G22
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = m.Env.PyErr_GivenExceptionMatches(m, da, hU)
	a = m.M
	if hV == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b0:
	db = Fn5703(m, bw)
	a = m.M
	if db == 0 {
		goto ae
	}
	s = db
	goto ag
bX:
	h0 = m.Env.PyObject_GetItem(m, c, dd)
	a = m.M
	X = h0
	goto bY
bZ:
	h1 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	h2 = m.G12
	if h1 == h2 {
		goto b1
	}
	at = s
	di = b + 68
	Y = 0
	dj = -2147483646
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = Fn5687(m, at, di, dj)
	a = m.M
	if Y == 0 {
		goto z
	}
	dk = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dk {
		goto z
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dl
	if dl != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
z:
	dm = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dm {
		goto ah
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dn
	if dn != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ah:
	do = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < do {
		goto ai
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dp
	if dp != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ai:
	if Z != 0 {
		goto b3
	}
	b5 = 281
	goto x
b1:
	bx = *(*int32)(unsafe.Add(a, uint32(s)+8))
	by = *(*int32)(unsafe.Add(a, uint32(s)+12))
	de = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < de {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = de + 1
b4:
	df = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < df {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = df + 1
b5:
	dg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dg {
		goto aj
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dh
	if dh != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aj:
	at = bx
	di = b + 64
	Y = by
	dj = 3
	goto b2
b3:
	dq = 0
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[489])))
	h5 = m.Env.PyObject_SetItem(m, c, h4, Z)
	a = m.M
	if !(dq <= h5) {
		C = Z
		D = 0
		E = 281
		F = dq
		goto d
	}
	dr = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dr {
		goto ak
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ds
	if ds != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ak:
	dt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dt {
		l = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dt + 1
	l = c
	goto c
bS:
	ia = m.Env.PyObject_GetItem(m, c, dv)
	a = m.M
	k = ia
	goto bT
bU:
	ib = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[491])))
	ic = m.G5
	if au != ic {
		goto b6
	}
	id = m.G5
	if k != id {
		goto o
	}
	av = 1
p:
	dA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dA {
		goto al
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dB
	if dB != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
al:
	if av == 0 {
		goto b7
	}
	dC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dC {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dC + 1
b8:
	dD = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[492])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[493])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aW = 0
	g = m.Env.PyObject_VectorcallMethod(m, ip, b+64, int32(-2147483646), aW)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dE {
		goto am
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dF
	if dF != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
am:
	if g != 0 {
		goto b9
	}
	d = aW
	e = 0
	f = 284
	goto a
ca:
	in = m.Env.PyUnicode_Equal(m, k, au)
	a = m.M
	av = base.B2i32(in != 0)
	goto p
o:
	dw = 283
	x = m.Env.PyObject_RichCompare(m, k, au, int32(2))
	a = m.M
	if x == 0 {
		ca = k
		cb = dw
		goto v
	}
	ii = m.G18
	if x == ii {
		goto an
	}
	ij = m.G17
	if x == ij {
		goto an
	}
	ik = m.G5
	if x != ik {
		goto cb
	}
an:
	il = m.G18
	bA = base.B2i32(x == il)
cc:
	dx = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dx {
		goto ao
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dy
	if dy != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ao:
	dz = 0
	if bA < dz {
		b7 = k
		b8 = dw
		b9 = dz
		goto w
	}
	av = bA
	goto p
b6:
	bz = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ie = m.G10
	if bz == ie {
		goto o
	}
	ig = m.G26
	if bz != ig {
		goto cd
	}
	if k != au {
		goto o
	}
	av = 1
	goto p
cd:
	ih = m.G27
	if bz != ih {
		goto o
	}
	if k != au {
		goto ca
	}
	av = 1
	goto p
cb:
	im = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	bA = im
	goto cc
b:
	f3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f3 {
		aj = c
		ak = o
		al = p
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f3 + 1
	aj = c
	ak = o
	al = p
	goto s
A:
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	o = b3
	p = b4
	goto b
B:
	fA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jK = m.G16
	jL = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[494])))
	if fA == jK {
		goto ce
	}
	jM = m.G35
	if fA != jM {
		goto cf
	}
ce:
	jN = Fn5686(m, c, fB)
	a = m.M
	u = jN
cg:
	bY = 0
	fC = 286
	if u == bY {
		gc = g
		gd = fC
		ge = bY
		gf = n
		goto Q
	}
	fD = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+52))
	fF = *(*int32)(unsafe.Add(a, uint32(fD)+56))
	if fF == 0 {
		goto ap
	}
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+4))
	if fG == 0 {
		goto ap
	}
	jP = m.T0[fG].(func(*base.Module, int32, int32) int32)(m, u, g)
	a = m.M
	O = jP
aq:
	if O == 0 {
		a4 = u
		a5 = g
		a6 = fC
		a7 = bY
		aM = n
		goto u
	}
	fH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fH {
		goto ar
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fI
	if fI != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ar:
	jT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	jU = m.G12
	if jT == jU {
		goto ch
	}
	ae = 0
	fN = b + 68
	fO = -2147483646
	aL = n
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	P = Fn5687(m, aL, fN, fO)
	a = m.M
	if ae == 0 {
		goto C
	}
	fP = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fP {
		goto C
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fQ
	if fQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
C:
	fR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fR {
		goto as
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fS
	if fS != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
as:
	fT = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fT {
		goto at
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fU
	if fU != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
at:
	if P != 0 {
		goto cj
	}
	d = 0
	e = g
	f = 285
	goto a
b7:
	dN = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[487])))
	bC = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[495])))
	iw = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, iv, bC, iw)
	a = m.M
	if ay == 0 {
		goto ck
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dO {
		y = ay
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = dO + 1
	y = ay
au:
	iA = *(*int32)(unsafe.Add(a, uint32(y)+4))
	iB = m.G12
	if iA == iB {
		goto cl
	}
	az = y
	dV = b + 68
	aa = 0
	dW = -2147483647
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	t = Fn5687(m, az, dV, dW)
	a = m.M
	if aa == 0 {
		goto D
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dX {
		goto D
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dY
	if dY != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
D:
	dZ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dZ {
		goto av
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = d0
	if d0 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
av:
	bF = 0
	if t == bF {
		bX = bF
		goto E
	}
	iC = m.G18
	if t == iC {
		goto aw
	}
	iD = m.G17
	if t == iD {
		goto aw
	}
	iE = m.G5
	if t != iE {
		goto cn
	}
aw:
	iF = m.G18
	d3 = base.B2i32(t == iF)
co:
	d4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d4 {
		goto ax
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d5
	if d5 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ax:
	if d3 == 0 {
		goto cp
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d6 {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d6 + 1
cq:
	d7 = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[487])))
	bG = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[496])))
	iH = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, iG, bG, iH)
	a = m.M
	if aA == 0 {
		goto cr
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < d8 {
		z = aA
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = d8 + 1
	z = aA
ay:
	iL = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[497])))
	iM = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(iM)+72))
	if ec == 0 {
		goto cs
	}
	iN = m.T0[ec].(func(*base.Module, int32, int32) int32)(m, z, eb)
	a = m.M
	A = iN
ct:
	if A != 0 {
		goto cu
	}
	ed = 0
	aN = c
	aO = z
	aP = ed
	aQ = ed
	aR = 290
	goto O
b9:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if aw < 1073741824 {
		goto cv
	}
	dG = m.G5
	if g == dG {
		o = 0
		p = dG
		goto b
	}
az:
	dJ = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[487])))
	bB = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[498])))
	ir = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, iq, bB, ir)
	a = m.M
	if ax == 0 {
		goto cw
	}
	dK = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dK {
		n = ax
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dK + 1
	n = ax
	goto B
cv:
	*(*int32)(unsafe.Add(a, uint32(g))) = aw + 1
	if aw == 1073741823 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	if aw != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	dH = m.G5
	if g != dH {
		goto az
	}
	o = 0
	p = dH
	goto b
aA:
	dI = m.G5
	if g != dI {
		goto az
	}
	o = 0
	p = dI
	goto b
cw:
	dL = m.Env.PyErr_Occurred(m)
	a = m.M
	if dL == 0 {
		goto aB
	}
	is = m.G22
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = m.Env.PyErr_GivenExceptionMatches(m, dL, it)
	a = m.M
	if iu != 0 {
		goto cx
	}
	d = aW
	e = g
	f = 285
	goto a
aB:
	dM = Fn5703(m, bB)
	a = m.M
	if dM != 0 {
		n = dM
		goto B
	}
	d = aW
	e = g
	f = 285
	goto a
cx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aB
E:
	d = bX
	e = 0
	f = 289
	goto a
ck:
	dP = m.Env.PyErr_Occurred(m)
	a = m.M
	if dP == 0 {
		goto cy
	}
	ix = m.G22
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	iz = m.Env.PyErr_GivenExceptionMatches(m, dP, iy)
	a = m.M
	if iz == 0 {
		bX = T
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cy:
	dQ = Fn5703(m, bC)
	a = m.M
	if dQ == 0 {
		bX = T
		goto E
	}
	y = dQ
	goto au
cl:
	bD = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dR {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dR + 1
cz:
	dS = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dS {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dS + 1
cA:
	dT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dT {
		goto aC
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dU
	if dU != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aC:
	az = bD
	dV = b + 64
	aa = bE
	dW = 2
	goto cm
cn:
	d1 = 0
	d2 = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if d1 <= d2 {
		d3 = d2
		goto co
	}
	C = t
	D = 0
	E = 289
	F = d1
	goto d
aD:
	fz = 0
	a8 = c
	a9 = fz
	ba = fz
	bb = fy
	goto bt
F:
	fy = 290
	goto aD
cp:
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i0 = m.G16
	i1 = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[485])))
	if eJ == i0 {
		goto cB
	}
	i2 = m.G35
	if eJ != i2 {
		goto cC
	}
cB:
	i3 = Fn5686(m, c, eK)
	a = m.M
	N = i3
cD:
	if N != 0 {
		goto cE
	}
	d = bF
	e = 0
	f = 292
	goto a
cr:
	d9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d9 == 0 {
		goto cF
	}
	iI = m.G22
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	iK = m.Env.PyErr_GivenExceptionMatches(m, d9, iJ)
	a = m.M
	if iK == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cF:
	ea = Fn5703(m, bG)
	a = m.M
	if ea == 0 {
		goto F
	}
	z = ea
	goto ay
cs:
	iO = m.Env.PyObject_GetAttr(m, z, eb)
	a = m.M
	A = iO
	goto ct
cu:
	ee = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ee {
		goto aE
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ef
	if ef != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aE:
	iP = *(*int32)(unsafe.Add(a, uint32(A)+4))
	iQ = m.G12
	if iP == iQ {
		goto cG
	}
	ab = 0
	aB = A
	ek = b + 68
	el = -2147483648
cH:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	aC = Fn5687(m, aB, ek, el)
	a = m.M
	if ab == em {
		goto G
	}
	en = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < en {
		goto G
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eo
	if eo != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
G:
	ep = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ep {
		goto aF
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eq
	if eq != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aF:
	if aC == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	er = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[494])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iR
	iS = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[493])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	G = m.Env.PyObject_VectorcallMethod(m, iS, b+64, int32(-2147483645), int32(0))
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < es {
		goto aG
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = et
	if et != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aG:
	eu = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eu {
		goto aH
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ev
	if ev != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aH:
	ew = 0
	if G != 0 {
		goto cI
	}
	d = 0
	e = ew
	f = 290
	goto a
cG:
	bH = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(A)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < eg {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = eg + 1
cJ:
	eh = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < eh {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = eh + 1
cK:
	ei = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ei {
		goto aI
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ej
	if ej != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aI:
	ab = bI
	aB = bH
	ek = b + 64
	el = 1
	goto cH
cI:
	ex = 291
	iT = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[498])))
	H = Fn5681(m, iU)
	a = m.M
	if H == 0 {
		d = G
		e = ew
		f = ex
		goto a
	}
	iV = *(*int32)(unsafe.Add(a, uint32(H)+4))
	iW = m.G12
	if iV == iW {
		goto cL
	}
	aD = H
	eC = b + 68
	bL = 0
	eD = -2147483646
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bL
	ac = Fn5687(m, aD, eC, eD)
	a = m.M
	Fn5650(m, bL)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eE {
		goto aJ
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eF
	if eF != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aJ:
	if ac != 0 {
		goto cN
	}
	d = G
	e = 0
	f = ex
	goto a
cL:
	bJ = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ey = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ey {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = ey + 1
cO:
	ez = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ez {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ez + 1
cP:
	eA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eA {
		goto aK
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eB
	if eB != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aK:
	aD = bJ
	eC = b + 64
	bL = bK
	eD = 3
	goto cM
cN:
	eG = 0
	iX = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[494])))
	iZ = m.Env.PyObject_SetItem(m, c, iY, ac)
	a = m.M
	if !(eG <= iZ) {
		C = ac
		D = eG
		E = 291
		F = G
		goto d
	}
	eH = *(*int32)(unsafe.Add(a, uint32(ac)))
	if !(eH <= 1073741823) {
		o = G
		p = 0
		goto b
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eI
	bM = 0
	if eI == bM {
		b2 = ac
		b3 = G
		b4 = bM
		goto A
	}
	o = G
	p = bM
	goto b
cC:
	i4 = m.Env.PyObject_GetItem(m, c, eK)
	a = m.M
	N = i4
	goto cD
cE:
	eL = 0
	i5 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[499])))
	eM = Fn5915(m, N, i6)
	a = m.M
	if !(eL <= eM) {
		C = N
		D = 0
		E = 292
		F = eL
		goto d
	}
	eN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eN {
		goto aL
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eO
	if eO != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aL:
	if eM == 0 {
		goto cQ
	}
	eP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eP {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eP + 1
cR:
	i7 = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[496])))
	I = Fn5681(m, i8)
	a = m.M
	if I == 0 {
		goto aM
	}
	i9 = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[497])))
	ja = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(ja)+72))
	if eR == 0 {
		goto cS
	}
	jb = m.T0[eR].(func(*base.Module, int32, int32) int32)(m, I, eQ)
	a = m.M
	B = jb
cT:
	if B != 0 {
		goto cU
	}
	aZ = c
	a0 = I
	a1 = 293
	goto af
aM:
	fy = 293
	goto aD
cQ:
	fk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jo = m.G16
	jp = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[485])))
	if fk == jo {
		goto cV
	}
	jq = m.G35
	if fk != jq {
		goto cW
	}
cV:
	jr = Fn5686(m, c, fl)
	a = m.M
	h = jr
cX:
	if h != 0 {
		goto cY
	}
	b5 = 297
	goto x
cS:
	jc = m.Env.PyObject_GetAttr(m, I, eQ)
	a = m.M
	B = jc
	goto cT
cU:
	eS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eS {
		goto aN
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eT
	if eT != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aN:
	jd = *(*int32)(unsafe.Add(a, uint32(B)+4))
	je = m.G12
	if jd == je {
		goto cZ
	}
	eY = b + 68
	aE = B
	bP = 0
	eZ = -2147483648
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bP
	aF = Fn5687(m, aE, eY, eZ)
	a = m.M
	Fn5650(m, bP)
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < e0 {
		goto aO
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = e1
	if e1 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aO:
	if aF == 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	e2 = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[500])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jf
	jg = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[493])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	J = m.Env.PyObject_VectorcallMethod(m, jg, b+64, int32(-2147483645), int32(0))
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e3 {
		goto aP
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e4
	if e4 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aP:
	e5 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < e5 {
		goto aQ
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = e6
	if e6 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aQ:
	e7 = 0
	if J != 0 {
		goto c1
	}
	d = 0
	e = e7
	f = 293
	goto a
cZ:
	bN = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(B)+12))
	eU = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < eU {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = eU + 1
c2:
	eV = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < eV {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = eV + 1
c3:
	eW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eW {
		goto aR
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eX
	if eX != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aR:
	eY = b + 64
	aE = bN
	bP = bO
	eZ = 1
	goto c0
c1:
	e8 = 294
	jh = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[498])))
	K = Fn5681(m, ji)
	a = m.M
	if K == 0 {
		d = J
		e = e7
		f = e8
		goto a
	}
	jj = *(*int32)(unsafe.Add(a, uint32(K)+4))
	jk = m.G12
	if jj == jk {
		goto c4
	}
	aG = K
	fd = b + 68
	bS = 0
	fe = -2147483646
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bS
	ad = Fn5687(m, aG, fd, fe)
	a = m.M
	Fn5650(m, bS)
	a = m.M
	ff = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ff {
		goto aS
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fg
	if fg != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aS:
	if ad != 0 {
		goto c6
	}
	d = J
	e = 0
	f = e8
	goto a
c4:
	bQ = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(K)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < e9 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = e9 + 1
c7:
	fa = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < fa {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = fa + 1
c8:
	fb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fb {
		goto aT
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fc
	if fc != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aT:
	aG = bQ
	fd = b + 64
	bS = bR
	fe = 3
	goto c5
c6:
	fh = 0
	jl = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[500])))
	jn = m.Env.PyObject_SetItem(m, c, jm, ad)
	a = m.M
	if !(fh <= jn) {
		C = ad
		D = fh
		E = 294
		F = J
		goto d
	}
	fi = *(*int32)(unsafe.Add(a, uint32(ad)))
	if !(fi <= 1073741823) {
		o = J
		p = 0
		goto b
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fj
	bT = 0
	if fj == bT {
		b2 = ad
		b3 = J
		b4 = bT
		goto A
	}
	o = J
	p = bT
	goto b
cW:
	js = m.Env.PyObject_GetItem(m, c, fl)
	a = m.M
	h = js
	goto cX
cY:
	bU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jt = m.G27
	if bU != jt {
		goto c9
	}
	fm = *(*int32)(unsafe.Add(a, uint32(h)))
	if fm <= 1073741823 {
		goto da
	}
	L = h
H:
	jG = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[501])))
	aH = m.Env.PyUnicode_Concat(m, jH, L)
	a = m.M
	if aH != 0 {
		goto db
	}
	f7 = L
	f8 = 297
	goto br
aU:
	if 1073741823 < bW {
		L = aY
		goto H
	}
	fo = bW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fo
	if fo != 0 {
		L = aY
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	L = aY
	goto H
c9:
	ju = m.G26
	if bU != ju {
		goto dc
	}
	jv = m.G26
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+44))
	jx = m.T0[jw].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	aX = jx
aV:
	if aX != 0 {
		goto dd
	}
	bV = 0
	a4 = bV
	a5 = bV
	a6 = 297
	a7 = bV
	aM = h
	goto u
da:
	fn = fm + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = fn
	aY = h
	bW = fn
	goto aU
dc:
	jy = m.G10
	if bU == jy {
		jz = m.G10
		jA = *(*int32)(unsafe.Add(a, uint32(jz)+44))
		jB = m.T0[jA].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		aX = jB
		goto aV
	}
	jC = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[502])))
	jE = m.Env.PyObject_Format(m, h, jD)
	a = m.M
	aX = jE
	goto aV
dd:
	jF = *(*int32)(unsafe.Add(a, uint32(h)))
	aY = aX
	bW = jF
	goto aU
db:
	fp = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fp {
		goto aW
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fq
	if fq != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aW:
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fr
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH
	jI = m.G15
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	aI = Fn5687(m, jJ, b+68, -2147483647)
	a = m.M
	fs = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fs {
		goto aX
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ft
	if ft != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aX:
	fu = 296
	if aI == 0 {
		d = fr
		e = 0
		f = fu
		goto a
	}
	aJ = 0
	Fn5735(m, aI, aJ, aJ, aJ)
	a = m.M
	fv = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fv {
		d = aJ
		e = aJ
		f = fu
		goto a
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fw
	fx = 296
	aK = 0
	if fw == aK {
		gs = aI
		gt = aK
		gu = aK
		gv = fx
		goto bu
	}
	d = aK
	e = aK
	f = fx
	goto a
cf:
	jO = m.Env.PyObject_GetItem(m, c, fB)
	a = m.M
	u = jO
	goto cg
ap:
	if fE == 0 {
		goto de
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(fE)+12))
	if jQ != 0 {
		jR = Fn5704(m, u, g)
		a = m.M
		O = jR
		goto aq
	}
de:
	jS = Fn5705(m, u, g)
	a = m.M
	O = jS
	goto aq
ch:
	bZ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	fJ = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < fJ {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = fJ + 1
df:
	fK = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < fK {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = fK + 1
dg:
	fL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fL {
		goto aY
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fM
	if fM != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aY:
	ae = b0
	fN = b + 64
	fO = 3
	aL = bZ
	goto ci
cj:
	fV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jV = m.G16
	jW = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[494])))
	if fV == jV {
		goto dh
	}
	jX = m.G35
	if fV != jX {
		goto di
	}
dh:
	jY = Fn5686(m, c, fW)
	a = m.M
	Q = jY
dj:
	fX = 285
	b1 = 0
	if Q == b1 {
		C = P
		D = g
		E = fX
		F = b1
		goto d
	}
	j0 = m.Env.PyObject_SetItem(m, Q, g, P)
	a = m.M
	if j0 < 0 {
		a3 = P
		cc = g
		cd = fX
		ce = b1
		cf = Q
		goto R
	}
	fY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fY {
		goto aZ
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fZ
	if fZ != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aZ:
	f0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if f0 <= 1073741823 {
		goto dk
	}
	o = 0
	p = g
	goto b
di:
	jZ = m.Env.PyObject_GetItem(m, c, fW)
	a = m.M
	Q = jZ
	goto dj
dk:
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = f1
	f2 = 0
	if f1 != 0 {
		o = f2
		p = g
		goto b
	}
	b2 = P
	b3 = f2
	b4 = g
	goto A
bQ:
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = f5
	a2 = 0
	if f5 != 0 {
		af = aZ
		ag = a2
		ah = a2
		ai = a1
		goto l
	}
	gk = aZ
	gl = a0
	gm = a2
	gn = a2
	gp = a1
	goto bs
bv:
	aN = 0
	aO = a4
	aP = a7
	aQ = a5
	aR = a6
	goto O
}
func Fn7444(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c6, hv, d, c7, bh, c8, bO, c9, bP, da, bQ, db, bR, hw, hx, bS int32
	var dc, bT, dd, bU, de, bi, hy, hz, hA, bV, hB, hC, df, dg, bW, bX int32
	var hD, bY, bZ, az, aA, hE, hF, hG, hH, dh, hI, B, hJ, b0, b1, hK int32
	var di, hL, dj, hM, dk, hN, hO, hP, dl, hQ, hR, dm, hS, dn, do, dp int32
	var dq, W, dr, ds, hT, dt, hU, hV, b2, b3, du, dv, hW, bj, bk, aS int32
	var b4, b5, hX, dw, dx, dy, aT, hY, n, e, b, f, h, o, g, aB int32
	var aC, i, j, k, b6, hZ, c, dz, dA, dB, l, dC, dD, dE, h0, b7 int32
	var h1, aU, dF, dG, h2, h3, h4, dH, b8, dI, dJ, dK, h5, h6, h7, h8 int32
	var dL, dM, dN, dO, dP, h9, ia, dQ, w, dR, dS, ib, ic, id, ie, dT int32
	var dU, dV, dW, dX, b9, ig, X, aV, dY, ca, ih, cb, dZ, d0, d1, aW int32
	var cc, aX, cd, d2, d3, ii, ij, bl, d4, d5, d6, d7, bm, ik, aD, d8 int32
	var t, d9, il, ce, ea, eb, cf, aY, cg, aE, ch, F, ci, ec, ed, aF int32
	var ee, im, G, ef, eg, eh, ei, ej, in, io, x, ek, el, cj, ip, iq int32
	var ir, is, em, en, eo, ep, eq, er, it, iu, aG, es, et, ck, eu, iv int32
	var ev, ew, cl, ex, ey, bn, bo, ez, iw, ix, iy, eA, eB, eC, eD, bp int32
	var bq, eE, iz, iA, iB, eF, eG, eH, eI, eJ, cm, aZ, aH, eK, eL, eM int32
	var eN, iC, cn, iD, a0, eO, eP, iE, iF, iG, co, a1, eQ, eR, eS, eT int32
	var iH, iI, y, eU, eV, cp, iJ, iK, iL, iM, eW, eX, eY, eZ, e0, cq int32
	var iN, e1, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, br, iZ, a2 int32
	var i0, i1, cr, i2, i3, i4, i5, e2, C, i6, i7, i8, i9, ja, cs, e3 int32
	var e4, e5, e6, e7, jb, jc, a3, e8, e9, fa, fb, ct, jd, cu, je, jf int32
	var jg, jh, aI, bs, fc, fd, ji, D, jj, jk, cv, jl, fe, cw, E, jm int32
	var jn, jo, jp, jq, bt, ff, fg, jr, a4, cx, fh, cy, fi, fj, fk, fl int32
	var a5, fm, fn, cz, cA, cB, js, jt, cC, fo, ju, jv, a6, fp, jw, jx int32
	var a7, fq, fr, bu, fs, jy, bv, jz, jA, jB, ft, jC, fu, fv, jD, jE int32
	var jF, jG, fw, fx, jH, fy, fz, jI, fA, jJ, fB, jK, fC, jL, jM, jN int32
	var jO, jP, jQ, jR, jS, jT, jU, cD, jV, fD, jW, fE, fF, fG, jX, fH int32
	var fI, jY, jZ, fJ, j0, fK, fL, j1, j2, fM, j3, fN, fO, j4, j5, fP int32
	var fQ, j6, fR, j7, fS, j8, fT, j9, ka, kb, kc, kd, ke, kf, kg, kh int32
	var ki, z, fU, fV, aJ, Y, p, fW, fX, fY, fZ, kj, kk, Z, f0, kl int32
	var km, cE, f1, f2, f3, f4, cF, f5, kn, cG, f6, f7, f8, f9, ga, gb int32
	var gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, cH, cI, bw, cJ, cK int32
	var cL, cM, cN, cO, cP, cQ, cR, bx, gn, u, ko, gp, kp, gq, kq, kr int32
	var q, aa, cS, cT, ks, gr, gs, kt, ku, kv, kw, kx, ky, kz, kA, kB int32
	var kC, kD, by, kE, cU, bz, gt, A, gu, kF, kG, gv, kH, kI, gw, gx int32
	var gy, gz, gA, a8, gB, gC, gD, gE, gF, kJ, kK, aK, gG, gH, gI, gJ int32
	var gK, bA, bB, ab, gL, r, s, aL, aM, aN, aO, aP, ac, ad, ae, af int32
	var ag, ah, ai, gM, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var gN, gO, gP, gQ, gR, gS, gT, cV, H, I, J, K, L, N, O, P int32
	var cW, a9, av, aQ, aw, ba, bb, bC, bc, bd, ax, ay, bD, gU, gV, bE int32
	var gW, gX, gY, gZ, g0, g1, g2, g3, g4, kL, cX, cY, bF, cZ, bG, c0 int32
	var c1, c2, c3, g5, Q, v, R, S, T, U, V, g6, g7, g8, g9, ha int32
	var hb, hc, hd, he, hf, bH, hg, hh, bI, hi, hj, bJ, hk, hl, be, bK int32
	var kM, kN, kO, bL, hm, hn, bM, ho, hp, bN, hq, hr, hs, bf, bg int32
	var kP, kQ int64
	var aR, kR, kS, ht, c4, kT, hu, c5, kU float64
	_, _, _, _, _, _, _ = hA, hP, ij, im, jT, kh, kO
	c6 = 0
	hv = m.G0
	d = hv - 160
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = c6
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = 0
	c7 = m.G1
	kP = *(*int64)(unsafe.Add(a, uint32(c7)+uint32(_consts[503])))
	*(*int64)(unsafe.Add(a, uint32(d)+136)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(c7)+uint32(_consts[504])))
	*(*int64)(unsafe.Add(a, uint32(d)+128)) = kQ
	if l3 == c6 {
		goto ae
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bh < 0 {
		goto l
	}
	if bh == 0 {
		goto ae
	}
	c8 = l1 + l2<<2
	switch l2 {
	case 0:
		goto ba
	case 1:
		goto af
	case 2:
		goto ag
	case 3:
		goto bb
	default:
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(d+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 3
	bi = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bi + 22673
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = bi + 4681
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = bi + 27635
	hy = m.G15
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	hA = m.Env.PyErr_Format(m, hz, bi+124861, d+48)
	a = m.M
m:
	bM = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if bM == 0 {
		goto y
	}
	ho = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ho {
		goto y
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hp
	if hp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
y:
	bN = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if bN == 0 {
		goto z
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hq {
		goto z
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = hr
	if hr != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
z:
	hs = m.G1
	Fn7353(m, hs+22636, 205, hs+2057)
	a = m.M
	bf = d
	bg = 0
n:
	m.G0 = bf + 160
	return bg
l:
	bL = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if bL == 0 {
		goto m
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hm {
		goto m
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hn
	if hn != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	goto m
i:
	*(*int32)(unsafe.Add(a, uint32(d+96))) = be
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = 3
	bK = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = bK + 22673
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = bK + 4681
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = bK + 27635
	kM = m.G15
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	kO = m.Env.PyErr_Format(m, kN, bK+124861, d+80)
	a = m.M
	goto l
bd:
	be = aA + 2
	goto i
be:
	be = aA + 3
	goto i
bf:
	be = l2 + bX
	goto i
o:
	hI = *(*int32)(unsafe.Add(a, uint32(d)+112))
	B = *(*int32)(unsafe.Add(a, uint32(d)+108))
	hJ = *(*int32)(unsafe.Add(a, uint32(d)+104))
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = b0
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = b0
	b1 = m.Env.PyDict_New(m)
	a = m.M
	if b1 != 0 {
		goto bg
	}
	gP = b0
	gQ = 214
bh:
	gR = 0
	gS = gP
	gT = gQ
bi:
	cV = 0
	H = gR
	I = d
	J = b1
	K = gS
	L = cV
	N = gT
	O = cV
	P = cV
c:
	cW = 0
	a9 = H
	av = I
	aQ = J
	aw = cW
	ba = K
	bb = L
	bC = N
	bc = O
	bd = P
	ax = cW
	ay = cW
A:
	bD = *(*int32)(unsafe.Add(a, uint32(av)+152))
	if bD == 0 {
		goto B
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gU {
		goto B
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gV
	if gV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
B:
	bE = *(*int32)(unsafe.Add(a, uint32(av)+148))
	if bE == 0 {
		goto C
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gW {
		goto C
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gX
	if gX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
C:
	if aw == 0 {
		goto D
	}
	gY = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gY {
		goto D
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gZ
	if gZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
D:
	if ay == 0 {
		goto E
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < g0 {
		goto E
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = g1
	if g1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
E:
	if ax == 0 {
		goto F
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < g2 {
		goto F
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = g3
	if g3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
F:
	g4 = m.G1
	Fn7353(m, g4+22636, bC, g4+2057)
	a = m.M
	if aQ != 0 {
		goto bj
	}
	Q = a9
	v = av
	R = 0
	S = ba
	T = bb
	U = bc
	V = bd
p:
	if S == 0 {
		goto G
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < g6 {
		goto G
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = g7
	if g7 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
G:
	if Q == 0 {
		goto H
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < g8 {
		goto H
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = g9
	if g9 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
H:
	if V == 0 {
		goto I
	}
	ha = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ha {
		goto I
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hb
	if hb != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
I:
	if U == 0 {
		goto J
	}
	hc = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hc {
		goto J
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hd
	if hd != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
J:
	if T == 0 {
		goto K
	}
	he = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < he {
		goto K
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hf
	if hf != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
K:
	bH = *(*int32)(unsafe.Add(a, uint32(v)+104))
	if bH == 0 {
		goto L
	}
	hg = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hg {
		goto L
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hh
	if hh != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
L:
	bI = *(*int32)(unsafe.Add(a, uint32(v)+108))
	if bI == 0 {
		goto M
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hi {
		goto M
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hj
	if hj != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
M:
	bJ = *(*int32)(unsafe.Add(a, uint32(v)+112))
	if bJ == 0 {
		bf = v
		bg = R
		goto n
	}
	hk = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < hk {
		bf = v
		bg = R
		goto n
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hl
	if hl != 0 {
		bf = v
		bg = R
		goto n
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	bf = v
	bg = R
	goto n
ah:
	df = 3
	dg = l2 & df
	if dg == df {
		bZ = l2
		goto bk
	}
	bW = d + 104 + l2<<2
	bX = 0
bl:
	hD = *(*int32)(unsafe.Add(a, uint32(bW)))
	if hD == 0 {
		goto bf
	}
	bY = bX + 1
	if dg^bY != 3 {
		bW = bW + 4
		bX = bY
		goto bl
	}
	bZ = l2 + bY
bk:
	if uint32(l2) < 3 {
		goto o
	}
	az = d + 104 + bZ<<2
	aA = bZ
bm:
	hE = *(*int32)(unsafe.Add(a, uint32(az)))
	if hE == 0 {
		be = aA
		goto i
	}
	hF = *(*int32)(unsafe.Add(a, uint32(az+4)))
	if hF != 0 {
		goto bn
	}
	be = aA + 1
	goto i
ba:
	bV = 0
	hB = m.G1
	hC = Fn7404(m, l3, c8, d+128, bV, d+104, l2, bh, hB+22673, bV)
	a = m.M
	if hC < bV {
		goto l
	}
	goto ah
ae:
	if l2 != 3 {
		goto bc
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l1)))
	dc = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < dc {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = dc + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < dd {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = dd + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	de = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < de {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = de + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = bU
	goto o
af:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	db = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < db {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = db + 1
br:
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = bQ
	bR = 0
	hw = m.G1
	hx = Fn7404(m, l3, c8, d+128, bR, d+104, l2, bh, hw+22673, bR)
	a = m.M
	if hx < bR {
		goto l
	}
	if 2 < uint32(l2) {
		goto o
	}
	goto ah
ag:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	da = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < da {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = da + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = bP
	goto af
bb:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < c9 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = c9 + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = bO
	goto ag
bn:
	hG = *(*int32)(unsafe.Add(a, uint32(az+8)))
	if hG == 0 {
		goto bd
	}
	hH = *(*int32)(unsafe.Add(a, uint32(az+12)))
	if hH == 0 {
		goto be
	}
	dh = aA + 4
	if dh != 3 {
		az = az + 16
		aA = dh
		goto bm
	}
	goto o
N:
	if 1073741823 < bF {
		goto ai
	}
	g5 = bF + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = g5
	if g5 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
ai:
	Q = cX
	v = cZ
	R = cY
	S = c0
	T = c1
	U = c2
	V = c3
	goto p
bg:
	hK = m.G5
	di = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < di {
		goto bu
	}
	hL = m.G5
	*(*int32)(unsafe.Add(a, uint32(hL))) = di + 1
bu:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = dj
	hM = m.G5
	if B != hM {
		goto bv
	}
	dk = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = dk + 20102
	hN = m.G4
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = m.Env.PyErr_Format(m, hO, dk+125025, d)
	a = m.M
	ds = dj
bw:
	hT = m.G5
	gR = ds
	gS = hT
	gT = 216
	goto bi
aj:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = aT
	hY = m.G5
	n = dw
	e = hJ
	b = d
	f = b1
	h = hY
	o = aT
	g = hI
	aB = dx
	aC = dy
	i = aT
	j = aT
	k = aT
ak:
	b6 = 0
	hZ = Fn7430(m, n, aB, b+156, b+152, b+148, aC)
	a = m.M
	switch hZ + 1 {
	case 0:
		aj = k
		ak = n
		al = b
		am = f
		an = b6
		ao = h
		ap = o
		aq = 216
		ar = i
		as = j
		at = b6
		au = b6
		goto q
	case 1:
		goto bx
	default:
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if k == 0 {
		goto O
	}
	dz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dz {
		goto O
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dA
	if dA != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
O:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dB
	l = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if j == dB {
		goto P
	}
	dC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dC {
		goto P
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dD
	if dD != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	dE = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[505])))
	b7 = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[506])))
	h1 = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, h0, b7, h1)
	a = m.M
	if aU == 0 {
		goto by
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dF {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = dF + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aU
	aZ = aU
bA:
	aH = 217
	eK = m.Env.PyObject_IsInstance(m, l, aZ)
	a = m.M
	if eK == -1 {
		r = o
		s = aH
		goto a
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eL {
		goto al
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eM
	if eM != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	if eK != 0 {
		goto Q
	}
	eN = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[505])))
	cn = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[507])))
	iD = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, iC, cn, iD)
	a = m.M
	if a0 == 0 {
		goto bB
	}
	eO = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eO {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = eO + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a0
	a1 = a0
bD:
	eQ = m.Env.PyObject_IsInstance(m, l, a1)
	a = m.M
	if eQ == -1 {
		r = o
		s = aH
		goto a
	}
	eR = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eR {
		goto am
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eS
	if eS != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	if eQ != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = e
	eT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eT {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eT + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[508])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e
	y = m.Env.PyObject_VectorcallMethod(m, iI, b+128, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = y
	eU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eU {
		goto an
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eV
	if eV != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
an:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cp
	if y == cp {
		bA = cp
		bB = aH
		goto r
	}
	iJ = m.G18
	if y == iJ {
		goto ao
	}
	iK = m.G17
	if y == iK {
		goto ao
	}
	iL = m.G5
	if y != iL {
		goto bF
	}
ao:
	iM = m.G18
	eY = base.B2i32(y == iM)
bG:
	eZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eZ {
		goto ap
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = e0
	if e0 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	if eY != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	cq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iN = m.G27
	if cq != iN {
		goto bH
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e1 {
		u = c
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e1 + 1
	u = c
aq:
	ko = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[509])))
	kp = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(kp)+72))
	if gq == 0 {
		goto bI
	}
	kq = m.T0[gq].(func(*base.Module, int32, int32) int32)(m, l, gp)
	a = m.M
	q = kq
bJ:
	aa = 218
	cS = 0
	if q != 0 {
		goto bK
	}
	ac = c
	ad = n
	ae = u
	af = cS
	ag = aa
	ah = i
	ai = l
g:
	gM = 0
	aj = ac
	ak = ad
	al = b
	am = f
	an = ae
	ao = h
	ap = af
	aq = ag
	ar = ah
	as = ai
	at = gM
	au = gM
q:
	gN = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gN {
		a9 = aj
		av = al
		aQ = am
		aw = an
		ba = ao
		bb = ap
		bC = aq
		bc = ar
		bd = as
		ax = at
		ay = au
		goto A
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gO
	if gO != 0 {
		a9 = aj
		av = al
		aQ = am
		aw = an
		ba = ao
		bb = ap
		bC = aq
		bc = ar
		bd = as
		ax = at
		ay = au
		goto A
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	a9 = aj
	av = al
	aQ = am
	aw = an
	ba = ao
	bb = ap
	bC = aq
	bc = ar
	bd = as
	ax = at
	ay = au
	goto A
ar:
	dw = W
	dx = 0
	dy = dq
	goto aj
R:
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = aS
	hX = m.G5
	if aS != 0 {
		dw = aS
		dx = b4
		dy = b5
		goto aj
	}
	gP = hX
	gQ = 216
	goto bh
s:
	aS = bj
	b4 = bk
	b5 = 0
	goto R
bL:
	hW = m.Env.PyObject_GetIter(m, B)
	a = m.M
	bj = hW
	bk = 0
	goto s
bM:
	dt = *(*int32)(unsafe.Add(a, uint32(W)+4))
	hU = m.G13
	if dt == hU {
		goto ar
	}
	hV = m.G14
	if dt == hV {
		goto ar
	}
	b2 = m.Env.PyObject_GetIter(m, W)
	a = m.M
	b3 = 0
	du = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < du {
		bj = b2
		bk = b3
		goto s
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dv
	if dv != 0 {
		bj = b2
		bk = b3
		goto s
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	bj = b2
	bk = b3
	goto s
bv:
	dl = *(*int32)(unsafe.Add(a, uint32(B)+4))
	hQ = m.G16
	hR = m.G1
	if dl == hQ {
		goto bN
	}
	dm = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[510])))
	hS = m.G35
	if dl != hS {
		goto bO
	}
bN:
	dn = m.Env.PyDict_Size(m, B)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < do {
		aS = B
		b4 = dn
		b5 = 1
		goto R
	}
	dp = 1
	*(*int32)(unsafe.Add(a, uint32(B))) = do + dp
	aS = B
	b4 = dn
	b5 = dp
	goto R
bO:
	if dm == 0 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = B
	dq = 0
	W = m.Env.PyObject_VectorcallMethod(m, dm, d+128, int32(-2147483647), dq)
	a = m.M
	if W != 0 {
		goto bM
	}
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = dr
	ds = dr
	goto bw
h:
	ac = aL
	ad = aM
	ae = 0
	af = aN
	ag = aO
	ah = i
	ai = aP
	goto g
a:
	aL = c
	aM = n
	aN = r
	aO = s
	aP = l
	goto h
d:
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gL
	r = gL
	s = ab
	goto a
r:
	ac = c
	ad = n
	ae = bA
	af = 0
	ag = bB
	ah = i
	ai = l
	goto g
as:
	ac = c
	ad = n
	ae = gn
	af = 0
	ag = 228
	ah = p
	ai = l
	goto g
bP:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bx
	aj = c
	ak = n
	al = b
	am = f
	an = bx
	ao = h
	ap = bx
	aq = 228
	ar = p
	as = l
	at = bx
	au = e
	goto q
bx:
	dJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dJ {
		goto at
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dK
	if dK != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
at:
	h5 = m.G18
	if h == h5 {
		goto au
	}
	h6 = m.G17
	if h == h6 {
		goto au
	}
	h7 = m.G5
	if h != h7 {
		goto bQ
	}
au:
	h8 = m.G18
	dN = base.B2i32(h == h8)
bR:
	if dN != 0 {
		goto bS
	}
	dO = *(*int32)(unsafe.Add(a, uint32(f)))
	if dO <= 1073741823 {
		goto bT
	}
	Q = k
	v = b
	R = f
	S = h
	T = 0
	U = i
	V = j
	goto p
by:
	dG = m.Env.PyErr_Occurred(m)
	a = m.M
	if dG == 0 {
		goto av
	}
	h2 = m.G22
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = m.Env.PyErr_GivenExceptionMatches(m, dG, h3)
	a = m.M
	if h4 != 0 {
		goto bU
	}
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dH
	dI = dH
bV:
	r = dI
	s = 217
	goto a
av:
	b8 = Fn7355(m, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b8
	if b8 != 0 {
		aZ = b8
		goto bA
	}
	dI = o
	goto bV
bU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto av
bQ:
	dL = 0
	dM = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if dL <= dM {
		dN = dM
		goto bR
	}
	H = k
	I = b
	J = f
	K = h
	L = dL
	N = 230
	O = i
	P = j
	goto c
aw:
	*(*int32)(unsafe.Add(a, uint32(f))) = cm
	cX = eJ
	cY = f
	bF = cm
	cZ = b
	bG = f
	c0 = h
	c1 = 0
	c2 = i
	c3 = j
	goto N
bS:
	dP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dP {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dP + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h
	h9 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[508])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e
	dQ = 0
	w = m.Env.PyObject_VectorcallMethod(m, ia, b+128, int32(-2147483646), dQ)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dR {
		goto ax
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dS
	if dS != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	if w != 0 {
		goto bX
	}
	H = k
	I = b
	J = f
	K = h
	L = dQ
	N = 232
	O = i
	P = j
	goto c
bT:
	eJ = k
	cm = dO + 1
	goto aw
bX:
	ib = m.G18
	if w == ib {
		goto ay
	}
	ic = m.G17
	if w == ic {
		goto ay
	}
	id = m.G5
	if w != id {
		goto bY
	}
ay:
	ie = m.G18
	dV = base.B2i32(w == ie)
bZ:
	dW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dW {
		goto az
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dX
	if dX != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
az:
	if dV == 0 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b9
	ig = m.G46
	X = Fn7346(m, ig, b+132, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b9
	if X != 0 {
		goto b1
	}
	H = k
	I = b
	J = f
	K = h
	L = b9
	N = 233
	O = i
	P = j
	goto c
bY:
	dT = 0
	dU = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if dT <= dU {
		dV = dU
		goto bZ
	}
	aL = k
	aM = w
	aN = dT
	aO = 232
	aP = j
	goto h
aA:
	eE = m.Env.PyErr_Occurred(m)
	a = m.M
	if eE == 0 {
		goto aB
	}
	iz = m.G25
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = Fn7424(m, eE, iA)
	a = m.M
	if iB != 0 {
		goto b2
	}
	H = bp
	I = b
	J = f
	K = h
	L = 0
	N = 233
	O = i
	P = j
	goto c
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bm
	ik = m.G46
	aD = Fn7346(m, ik, b+132, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aD
	d8 = 236
	if aD == bm {
		H = k
		I = b
		J = f
		K = h
		L = bm
		N = d8
		O = i
		P = j
		goto c
	}
	t = m.Env.PyObject_GetIter(m, aD)
	a = m.M
	if t == 0 {
		H = k
		I = b
		J = f
		K = h
		L = bm
		N = d8
		O = i
		P = j
		goto c
	}
	d9 = 236
	il = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(il)+112))
	if ce != 0 {
		goto b3
	}
	aL = k
	aM = t
	aN = 0
	aO = d9
	aP = j
	goto h
b1:
	aV = m.Env.PyObject_GetIter(m, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aV
	dY = 233
	ca = 0
	if aV == ca {
		aL = k
		aM = X
		aN = ca
		aO = dY
		aP = j
		goto h
	}
	ih = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(ih)+112))
	if cb == 0 {
		aL = k
		aM = X
		aN = ca
		aO = dY
		aP = j
		goto h
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dZ {
		goto aC
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = d0
	if d0 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aC:
	d1 = m.T0[cb].(func(*base.Module, int32) int32)(m, aV)
	a = m.M
	if d1 == 0 {
		bp = k
		bq = aV
		goto aA
	}
	cc = k
	cd = d1
	aW = cc
	aX = cd
b4:
	if aW == 0 {
		goto S
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < d2 {
		goto S
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = d3
	if d3 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
S:
	ii = m.G52
	ij = m.Env.PyDict_SetDefaultRef(m, f, aX, ii, b+128)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bl == 0 {
		H = aX
		I = b
		J = f
		K = h
		L = 0
		N = 234
		O = i
		P = j
		goto c
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < d4 {
		goto aD
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = d5
	if d5 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aD:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	d7 = m.T0[cb].(func(*base.Module, int32) int32)(m, d6)
	a = m.M
	if d7 != 0 {
		cc = aX
		cd = d7
		aW = cc
		aX = cd
		goto b4
	}
	bp = aX
	bq = d6
	goto aA
b3:
	ea = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ea {
		goto aE
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eb
	if eb != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aE:
	cf = m.T0[ce].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cf
	if cf != 0 {
		goto b5
	}
	bn = k
	bo = 0
b6:
	ez = m.Env.PyErr_Occurred(m)
	a = m.M
	if ez == 0 {
		goto b7
	}
	iw = m.G25
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	iy = Fn7424(m, ez, ix)
	a = m.M
	if iy == 0 {
		aL = bn
		aM = t
		aN = bo
		aO = d9
		aP = j
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b7:
	eA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eA {
		goto aF
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eB
	if eB != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aF:
	eC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eC {
		Q = bn
		v = b
		R = f
		S = h
		T = bo
		U = i
		V = j
		goto p
	}
	eD = eC + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = eD
	cX = bn
	cY = f
	bF = eD
	cZ = b
	bG = f
	c0 = h
	c1 = bo
	c2 = i
	c3 = j
	goto N
b5:
	cg = k
	ch = 0
	ci = cf
	aY = cg
	aE = ch
	F = ci
b8:
	if aY == 0 {
		goto T
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ec {
		goto T
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ed
	if ed != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
T:
	aF = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aF
	ee = 0
	if aF == ee {
		goto aG
	}
	im = m.Env.PyDict_SetDefaultRef(m, f, F, aF, b+128)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = G
	if G == 0 {
		goto aG
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ef {
		goto aH
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eg
	if eg != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aH:
	if aE == 0 {
		goto U
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eh {
		goto U
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ei
	if ei != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e
	ej = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ej {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ej + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = G
	in = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[508])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e
	x = m.Env.PyObject_VectorcallMethod(m, io, b+128, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = x
	ek = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ek {
		goto aI
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = el
	if el != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aI:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cj
	if x == cj {
		ey = cj
		goto aJ
	}
	ip = m.G18
	if x == ip {
		goto aK
	}
	iq = m.G17
	if x == iq {
		goto aK
	}
	ir = m.G5
	if x != ir {
		goto ca
	}
aK:
	is = m.G18
	eo = base.B2i32(x == is)
cb:
	ep = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ep {
		goto aL
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eq
	if eq != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if eo != 0 {
		goto cc
	}
	er = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < er {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = er + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[511])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e
	aG = m.Env.PyObject_VectorcallMethod(m, iu, b+128, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aG
	es = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < es {
		goto aM
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = et
	if et != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aM:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ck
	if aG == ck {
		ex = ck
		goto aN
	}
	eu = 0
	iv = m.Env.PyDict_SetItem(m, f, F, aG)
	a = m.M
	if iv < eu {
		ex = eu
		goto aN
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ev {
		goto aO
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ew
	if ew != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
cc:
	cl = m.T0[ce].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cl
	if cl == 0 {
		bn = F
		bo = G
		goto b6
	}
	cg = F
	ch = G
	ci = cl
	aY = cg
	aE = ch
	F = ci
	goto b8
aG:
	ac = F
	ad = t
	ae = ee
	af = aE
	ag = 237
	ah = i
	ai = j
	goto g
aJ:
	ac = F
	ad = t
	ae = ey
	af = G
	ag = 238
	ah = i
	ai = j
	goto g
ce:
	ac = F
	ad = t
	ae = ex
	af = G
	ag = 239
	ah = i
	ai = j
	goto g
ca:
	em = 0
	en = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if en < em {
		ey = em
		goto aJ
	}
	eo = en
	goto cb
aN:
	goto ce
aB:
	eF = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < eF {
		goto aP
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = eG
	if eG != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aP:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eI {
		Q = bp
		v = b
		R = f
		S = h
		T = eH
		U = i
		V = j
		goto p
	}
	eJ = bp
	cm = eI + 1
	goto aw
b2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aB
Q:
	iZ = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[512])))
	i0 = m.G5
	if a2 != i0 {
		goto cf
	}
	i1 = m.G5
	if c != i1 {
		goto t
	}
V:
	e7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e7 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = e7 + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l
	jb = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[513])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e
	a3 = m.Env.PyObject_VectorcallMethod(m, jc, b+128, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a3
	e8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e8 {
		goto aQ
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = e9
	if e9 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aQ:
	if a3 != 0 {
		goto ch
	}
	r = o
	s = 220
	goto a
bB:
	eP = m.Env.PyErr_Occurred(m)
	a = m.M
	if eP == 0 {
		goto ci
	}
	iE = m.G22
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	iG = m.Env.PyErr_GivenExceptionMatches(m, eP, iF)
	a = m.M
	if iG == 0 {
		ab = aH
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ci:
	co = Fn7355(m, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = co
	if co == 0 {
		r = o
		s = aH
		goto a
	}
	a1 = co
	goto bD
bF:
	eW = 0
	eX = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if eX < eW {
		bA = eW
		bB = aH
		goto r
	}
	eY = eX
	goto bG
bH:
	iO = m.G26
	if cq != iO {
		goto cj
	}
	iP = m.G26
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+44))
	iR = m.T0[iQ].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	br = iR
aR:
	if br != 0 {
		u = br
		goto aq
	}
	r = 0
	s = 218
	goto a
cj:
	iS = m.G10
	if cq == iS {
		iT = m.G10
		iU = *(*int32)(unsafe.Add(a, uint32(iT)+44))
		iV = m.T0[iU].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		br = iV
		goto aR
	}
	iW = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[514])))
	iY = m.Env.PyObject_Format(m, c, iX)
	a = m.M
	br = iY
	goto aR
W:
	*(*int32)(unsafe.Add(a, uint32(bw)+148)) = 0
	n = cH
	e = cI
	b = bw
	f = cJ
	h = cK
	o = cL
	g = cM
	aB = cN
	aC = cO
	i = cP
	j = cQ
	k = cR
	goto ak
aS:
	cH = gc
	cI = gd
	bw = ge
	cJ = gf
	cK = gb
	cL = gg
	cM = gh
	cN = gi
	cO = gj
	cP = gk
	cQ = gl
	cR = gm
	goto W
aT:
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
	gb = f8
	gc = n
	gd = e
	ge = b
	gf = f
	gg = o
	gh = g
	gi = aB
	gj = aC
	gk = ga
	gl = l
	gm = c
	goto aS
ck:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+87)))
	if jd&1 != 0 {
		goto cl
	}
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cu
	je = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[515])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = jf
	jg = m.G15
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	aI = Fn7346(m, jh, b+132, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aI
	bs = 223
	if aI == cu {
		r = cu
		s = bs
		goto a
	}
	Fn7445(m, aI)
	a = m.M
	fc = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fc {
		ab = bs
		goto d
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fd
	if fd != 0 {
		ab = bs
		goto d
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	ab = bs
	goto d
aU:
	if e6 == 0 {
		goto ck
	}
	goto V
t:
	e2 = 219
	C = m.Env.PyObject_RichCompare(m, c, a2, int32(2))
	a = m.M
	if C == 0 {
		r = o
		s = e2
		goto a
	}
	i6 = m.G18
	if C == i6 {
		goto aV
	}
	i7 = m.G17
	if C == i7 {
		goto aV
	}
	i8 = m.G5
	if C != i8 {
		goto cm
	}
aV:
	i9 = m.G18
	cs = base.B2i32(C == i9)
cn:
	e3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < e3 {
		goto aW
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = e4
	if e4 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aW:
	e5 = 0
	if cs < e5 {
		bA = e5
		bB = e2
		goto r
	}
	e6 = cs
	goto aU
cf:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i2 = m.G10
	if cr == i2 {
		goto t
	}
	i3 = m.G26
	if cr != i3 {
		goto co
	}
	if c == a2 {
		goto V
	}
	goto t
co:
	i4 = m.G27
	if cr != i4 {
		goto t
	}
	if c == a2 {
		goto V
	}
	i5 = m.Env.PyUnicode_Equal(m, c, a2)
	a = m.M
	e6 = base.B2i32(i5 != 0)
	goto aU
cm:
	ja = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	cs = ja
	goto cn
ch:
	fa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fa {
		gb = a3
		gc = n
		gd = e
		ge = b
		gf = f
		gg = o
		gh = g
		gi = aB
		gj = aC
		gk = i
		gl = l
		gm = c
		goto aS
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fb
	if fb == 0 {
		f8 = a3
		f9 = h
		ga = i
		goto aT
	}
	cH = n
	cI = e
	bw = b
	cJ = f
	cK = a3
	cL = o
	cM = g
	cN = aB
	cO = aC
	cP = i
	cQ = l
	cR = c
	goto W
cl:
	ji = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[516])))
	jj = m.G5
	if D == jj {
		goto aX
	}
	if c == D {
		goto e
	}
	jk = m.G10
	if ct != jk {
		goto cp
	}
	aR = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if 15 < uint32(cv) {
		goto cq
	}
	jl = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if base.F64_lt(aR, base.F64_convert_i32_s(jl*(1-cv&3))) != 0 {
		goto j
	}
e:
	fV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fV {
		p = c
		goto f
	}
	aJ = fV
	Y = c
k:
	*(*int32)(unsafe.Add(a, uint32(Y))) = aJ + 1
	p = Y
f:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = p
	if i == 0 {
		goto X
	}
	fW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fW {
		goto X
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fX
	if fX != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	fY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fY {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fY + 1
cr:
	fZ = m.Env.PyDict_GetItemWithError(m, f, p)
	a = m.M
	if fZ != 0 {
		Z = fZ
		goto cs
	}
	kj = m.G5
	kk = m.Env.PyErr_Occurred(m)
	a = m.M
	if kk != 0 {
		goto bP
	}
	Z = kj
cs:
	f0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < f0 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = f0 + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l
	kl = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[511])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e
	cE = m.Env.PyObject_VectorcallMethod(m, km, b+128, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cE
	f1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f1 {
		goto aY
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = f2
	if f2 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aY:
	f3 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < f3 {
		goto aZ
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = f4
	if f4 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aZ:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cF
	if cE == cF {
		gn = cF
		goto as
	}
	f5 = 0
	kn = m.Env.PyDict_SetItem(m, f, p, cE)
	a = m.M
	if kn < f5 {
		gn = f5
		goto as
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)+148))
	f6 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if f6 <= 1073741823 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	i = p
	j = l
	k = c
	goto ak
a0:
	bA = fU
	bB = 227
	goto r
j:
	fs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	jy = m.G10
	if fs != jy {
		goto cv
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jz = m.G10
	if bv != jz {
		goto cw
	}
	kR = *(*float64)(unsafe.Add(a, uint32(c)+8))
	kS = *(*float64)(unsafe.Add(a, uint32(g)+8))
	jA = m.Env.PyFloat_FromDouble(m, base.F64_add(kR, kS))
	a = m.M
	z = jA
b:
	if z != 0 {
		p = z
		goto f
	}
a1:
	r = o
	s = 227
	goto a
u:
	if bu == 0 {
		goto e
	}
	goto j
a2:
	bu = int32(uint32(fr) >> 31)
	goto u
Y:
	if a7 == 0 {
		goto e
	}
	if a4&2 != 0 {
		goto cx
	}
	fq = a7
cy:
	fr = fq
	goto a2
cz:
	jw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	jx = *(*int32)(unsafe.Add(a, uint32(D)+12))
	a7 = jw - jx
	goto Y
v:
	fp = 0
	if a6 < fp {
		fU = fp
		goto a0
	}
	bu = a6
	goto u
aX:
	ju = m.Env.PyObject_RichCompare(m, c, D, int32(0))
	a = m.M
	jv = Fn7415(m, ju)
	a = m.M
	a6 = jv
	goto v
cp:
	jr = m.G26
	if ct != jr {
		goto aX
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if a4 != cx {
		goto cA
	}
	a5 = int32(uint32(a4) >> 3)
cB:
	if a5 == 0 {
		goto e
	}
	if a5 == 1 {
		goto cz
	}
	fm = a5 << 2
	fn = 8
	cz = a5
	cA = c + fm + fn
	cB = D + fm + fn
cC:
	js = *(*int32)(unsafe.Add(a, uint32(cA)))
	jt = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = js - jt
	if uint32(cz) < 2 {
		a7 = cC
		goto Y
	}
	fo = -4
	if cC == 0 {
		cz = cz + -1
		cA = cA + fo
		cB = cB + fo
		goto cC
	}
	a7 = cC
	goto Y
cq:
	if uint64(base.I64_reinterpret_f64(aR)<<1) < 18437736874454810624 {
		goto cD
	}
	if base.F64_lt(aR, float64(0)) == 0 {
		goto e
	}
	goto j
cD:
	fe = cv & 3
	if base.F64_ge(aR, float64(0)) == 0 {
		goto cE
	}
	if 1 < uint32(fe) {
		goto e
	}
	if base.F64_lt(aR, float64(1.073741824e+09)) != 0 {
		goto j
	}
cF:
	cw = 0
	E = m.Env.PyObject_RichCompare(m, c, D, cw)
	a = m.M
	if E == cw {
		fU = cw
		goto a0
	}
	jm = m.G18
	if E == jm {
		goto a3
	}
	jn = m.G17
	if E == jn {
		goto a3
	}
	jo = m.G5
	if E != jo {
		goto cG
	}
a3:
	jp = m.G18
	bt = base.B2i32(E == jp)
cH:
	ff = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ff {
		a6 = bt
		goto v
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fg
	if fg != 0 {
		a6 = bt
		goto v
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	a6 = bt
	goto v
cE:
	if fe == 0 {
		goto j
	}
	if base.F64_gt(aR, float64(-1.073741824e+09)) != 0 {
		goto e
	}
	goto cF
cG:
	jq = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	bt = jq
	goto cH
cA:
	fh = 3
	cy = a4 & fh
	fi = cx & fh
	if !(uint32(cy) <= uint32(fi)) {
		bu = 1
		goto u
	}
	if !(uint32(fi) <= uint32(cy)) {
		bu = 0
		goto u
	}
	fj = 3
	fk = int32(uint32(a4) >> (uint(fj) % 32))
	fl = (fk - int32(uint32(cx)>>(uint(fj)%32))) * (1 - cy)
	if fl != 0 {
		fr = fl
		goto a2
	}
	a5 = fk
	goto cB
cx:
	fq = 0 - a7
	goto cy
cv:
	jU = m.G26
	if fs != jU {
		goto cI
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jV = m.G26
	if cD != jV {
		goto cJ
	}
	fD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(fD) {
		goto cK
	}
	jW = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fE = jW * (1 - fD&3)
	if fE != 0 {
		goto cL
	}
	fF = *(*int32)(unsafe.Add(a, uint32(c)))
	if fF < 1073741824 {
		aJ = fF
		Y = c
		goto k
	}
	p = c
	goto f
cw:
	jB = m.G26
	if bv != jB {
		goto cM
	}
	ft = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(ft) {
		goto cN
	}
	jC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fu = jC * (1 - ft&3)
	if fu != 0 {
		goto cO
	}
	fv = *(*int32)(unsafe.Add(a, uint32(g)))
	if fv < 1073741824 {
		aJ = fv
		Y = g
		goto k
	}
	p = g
	goto f
cM:
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+87)))
	if jF&1 == 0 {
		goto Z
	}
	jG = m.G10
	fw = *(*int32)(unsafe.Add(a, uint32(jG)+48))
	if fw == 0 {
		goto Z
	}
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	if fx == 0 {
		goto Z
	}
	jH = m.T0[fx].(func(*base.Module, int32, int32) int32)(m, g, c)
	a = m.M
	z = jH
	goto b
aa:
	kT = *(*float64)(unsafe.Add(a, uint32(g)+8))
	jE = m.Env.PyFloat_FromDouble(m, base.F64_add(c4, kT))
	a = m.M
	z = jE
	goto b
cO:
	c4 = base.F64_convert_i32_s(fu)
	goto aa
cN:
	ht = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(ht, float64(-1)) != 0 {
		c4 = ht
		goto aa
	}
	jD = m.Env.PyErr_Occurred(m)
	a = m.M
	if jD == 0 {
		c4 = float64(-1)
		goto aa
	}
	goto a1
Z:
	fy = *(*int32)(unsafe.Add(a, uint32(bv)+48))
	if fy == 0 {
		goto w
	}
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	if fz == 0 {
		goto w
	}
	jI = m.G33
	fA = m.T0[fz].(func(*base.Module, int32, int32) int32)(m, g, c)
	a = m.M
	if jI != fA {
		z = fA
		goto b
	}
	jJ = m.G33
	fB = *(*int32)(unsafe.Add(a, uint32(jJ)))
	if 1073741823 < fB {
		goto w
	}
	jK = m.G33
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(jK))) = fC
	if fC != 0 {
		goto w
	}
	jL = m.G33
	m.Env.X_Py_Dealloc(m, jL)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 43
	jM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+12))
	jO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jP
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = jN
	jQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 128
	jR = m.G15
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	jT = m.Env.PyErr_Format(m, jS, jQ+125165, b+16)
	a = m.M
	r = o
	s = 227
	goto a
cI:
	ki = m.Env.PyNumber_Add(m, g, c)
	a = m.M
	z = ki
	goto b
ab:
	fP = *(*int32)(unsafe.Add(a, uint32(cD)+48))
	if fP == 0 {
		goto x
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	if fQ == 0 {
		goto x
	}
	j6 = m.G33
	fR = m.T0[fQ].(func(*base.Module, int32, int32) int32)(m, g, c)
	a = m.M
	if j6 != fR {
		z = fR
		goto b
	}
	j7 = m.G33
	fS = *(*int32)(unsafe.Add(a, uint32(j7)))
	if 1073741823 < fS {
		goto x
	}
	j8 = m.G33
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(j8))) = fT
	if fT != 0 {
		goto x
	}
	j9 = m.G33
	m.Env.X_Py_Dealloc(m, j9)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 43
	ka = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+12))
	kc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kd
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kb
	ke = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 128
	kf = m.G15
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	kh = m.Env.PyErr_Format(m, kg, ke+125165, b+32)
	a = m.M
	r = o
	s = 227
	goto a
cJ:
	j2 = m.G10
	if cD != j2 {
		goto ab
	}
	fM = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(fM) {
		goto cP
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fN = j3 * (1 - fM&3)
	if fN != 0 {
		goto cQ
	}
	fO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= fO {
		p = c
		goto f
	}
	aJ = fO
	Y = c
	goto k
a4:
	j0 = m.G26
	fK = *(*int32)(unsafe.Add(a, uint32(j0)+48))
	if fK == 0 {
		goto ab
	}
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	if fL == 0 {
		goto ab
	}
	j1 = m.T0[fL].(func(*base.Module, int32, int32) int32)(m, g, c)
	a = m.M
	z = j1
	goto b
cK:
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if jZ&1 == 0 {
		goto a4
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if fJ < 1073741824 {
		aJ = fJ
		Y = g
		goto k
	}
	p = g
	goto f
cL:
	fG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(fG) {
		goto a4
	}
	jX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fH = jX * (1 - fG&3)
	if fH != 0 {
		goto cR
	}
	fI = *(*int32)(unsafe.Add(a, uint32(g)))
	if fI < 1073741824 {
		aJ = fI
		Y = g
		goto k
	}
	p = g
	goto f
cR:
	jY = m.Env.PyLong_FromSsize_t(m, fH+fE)
	a = m.M
	z = jY
	goto b
ac:
	kU = *(*float64)(unsafe.Add(a, uint32(c)+8))
	j5 = m.Env.PyFloat_FromDouble(m, base.F64_add(c5, kU))
	a = m.M
	z = j5
	goto b
cQ:
	c5 = base.F64_convert_i32_s(fN)
	goto ac
cP:
	hu = m.Env.PyLong_AsDouble(m, g)
	a = m.M
	if base.F64_ne(hu, float64(-1)) != 0 {
		c5 = hu
		goto ac
	}
	j4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j4 != 0 {
		goto a1
	}
	c5 = float64(-1)
	goto ac
cu:
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = f7
	if f7 != 0 {
		cH = n
		cI = e
		bw = b
		cJ = f
		cK = h
		cL = o
		cM = g
		cN = aB
		cO = aC
		cP = p
		cQ = l
		cR = c
		goto W
	}
	f8 = h
	f9 = cG
	ga = p
	goto aT
bI:
	kr = m.Env.PyObject_GetAttr(m, l, gp)
	a = m.M
	q = kr
	goto bJ
bK:
	cT = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ks = m.G27
	if cT != ks {
		goto cS
	}
	gr = *(*int32)(unsafe.Add(a, uint32(q)))
	if gr <= 1073741823 {
		goto cT
	}
	A = q
ad:
	gu = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[517])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = kF
	kG = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[518])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = kG
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = u
	gv = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = A
	kH = *(*int32)(unsafe.Add(a, uint32(u)+8))
	kI = *(*int32)(unsafe.Add(a, uint32(A)+8))
	gw = *(*int32)(unsafe.Add(a, uint32(A)+16))
	gx = 25
	gy = 31
	gz = 2
	gA = 7
	a8 = Fn7446(m, b+128, 4, kH+kI+46, gw<<(uint(gx)%32)>>(uint(gy)%32)+int32(uint32(gw)>>(uint(gz)%32))&gA|(gv<<(uint(gx)%32)>>(uint(gy)%32)+int32(uint32(gv)>>(uint(gz)%32))&gA))
	a = m.M
	if a8 != 0 {
		goto cU
	}
	aj = c
	ak = n
	al = b
	am = f
	an = u
	ao = h
	ap = cS
	aq = aa
	ar = i
	as = l
	at = A
	au = 0
	goto q
a5:
	if 1073741823 < cU {
		A = bz
		goto ad
	}
	gt = cU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gt
	if gt != 0 {
		A = bz
		goto ad
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	A = bz
	goto ad
cS:
	kt = m.G26
	if cT != kt {
		goto cV
	}
	ku = m.G26
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+44))
	kw = m.T0[kv].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	by = kw
a6:
	if by != 0 {
		goto cW
	}
	aj = c
	ak = n
	al = b
	am = f
	an = u
	ao = h
	ap = cS
	aq = aa
	ar = i
	as = l
	at = 0
	au = q
	goto q
cT:
	gs = gr + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = gs
	cU = gs
	bz = q
	goto a5
cV:
	kx = m.G10
	if cT == kx {
		ky = m.G10
		kz = *(*int32)(unsafe.Add(a, uint32(ky)+44))
		kA = m.T0[kz].(func(*base.Module, int32) int32)(m, q)
		a = m.M
		by = kA
		goto a6
	}
	kB = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[514])))
	kD = m.Env.PyObject_Format(m, q, kC)
	a = m.M
	by = kD
	goto a6
cW:
	kE = *(*int32)(unsafe.Add(a, uint32(q)))
	cU = kE
	bz = by
	goto a5
cU:
	gB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gB {
		goto a7
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gC
	if gC != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
a7:
	gD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gD {
		goto a8
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gE
	if gE != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
a8:
	gF = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gF
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a8
	kJ = m.G15
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	aK = Fn7346(m, kK, b+124, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aK
	Fn7332(m, gF)
	a = m.M
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gH {
		goto a9
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gI
	if gI != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
a9:
	if aK == 0 {
		r = gG
		s = aa
		goto a
	}
	Fn7445(m, aK)
	a = m.M
	gJ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gJ {
		ab = aa
		goto d
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gK
	if gK != 0 {
		ab = aa
		goto d
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	ab = aa
	goto d
bj:
	kL = *(*int32)(unsafe.Add(a, uint32(aQ)))
	cX = a9
	cY = 0
	bF = kL
	cZ = av
	bG = aQ
	c0 = ba
	c1 = bb
	c2 = bc
	c3 = bd
	goto N
}
func Fn9017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hs, b, cR, ht, bc, cS, bM, cT, bN, cU, hu, hv, bO, cV, bP, cW int32
	var bd, hw, hx, hy, hz, hA, cX, bQ, bR, cY, hB, cZ, c0, bS, aw, ax int32
	var hC, hD, hE, hF, c1, ad, c, c2, c3, c4, hG, hH, c5, hI, hJ, hK int32
	var ay, hL, hM, g, c6, c7, c8, c9, da, hN, hO, aM, f, db, dc, az int32
	var dd, hP, bT, hQ, aN, de, df, dg, hR, hS, hT, be, hU, aO, bU, dh int32
	var di, hV, bV, hW, aP, dj, dk, dl, hX, hY, hZ, bf, h0, aQ, bW, dm int32
	var dn, do, dp, bX, h1, dq, h2, dr, h3, h4, o, bY, h5, aR, h6, h7 int32
	var bZ, h8, h9, ia, s, ib, ic, id, ie, ig, b0, ds, dt, du, ih, aS int32
	var dv, dw, dx, dy, ii, b1, ij, aT, dz, dA, ik, il, im, dB, b2, G int32
	var dC, in, io, dD, ip, iq, ir, ae, dE, is, it, bg, b3, dF, dG, dH int32
	var dI, aU, dJ, aA, dK, e, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU int32
	var dV, dW, iu, iv, dX, d, dY, dZ, d0, b4, b5, d1, d2, iw, ix, iy int32
	var iz, d3, d4, iA, b6, d5, d6, iB, d7, d8, iC, iD, d9, af, ea, eb int32
	var iE, b7, b8, ec, iF, iG, ed, iH, b9, ee, iI, iJ, ef, iK, ca, eg int32
	var eh, ei, ej, iL, t, iM, cb, ag, iN, ek, cc, el, cd, em, iO, H int32
	var I, J, en, iP, iQ, aB, aC, eo, ep, ce, cf, eq, er, K, ah, bh int32
	var bi, es, et, eu, ev, ew, aV, ex, ey, h, l, n, ez, iR, cg, iS int32
	var aW, eA, ch, iT, iU, iV, eB, eC, eD, iW, ci, bj, iX, iY, iZ, eE int32
	var L, eF, i0, i1, eG, i2, eH, aX, eI, eJ, eK, i3, i4, bk, eL, eM int32
	var eN, eO, cj, eP, eQ, eR, ck, eS, eT, cl, eU, eV, cm, eW, eX, eY int32
	var eZ, i5, i6, i7, e0, cn, ai, i8, e1, i9, e2, ja, jb, u, bl, co int32
	var e3, e4, jc, e5, jd, e6, je, jf, aj, e7, e8, e9, fa, fb, fc, cp int32
	var fd, aD, jg, cq, ak, jh, fe, cr, ff, cs, fg, ji, al, am, an, bm int32
	var jj, fh, fi, fj, fk, fl, fm, fn, fo, fp, aY, jk, jl, jm, bn, fq int32
	var fr, fs, j, N, jn, ct, ao, jo, ft, cu, fu, cv, fv, jp, ap, aq int32
	var ar, fw, jq, jr, aZ, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH int32
	var js, jt, ju, fI, O, cw, fJ, aE, fK, aF, fL, v, i, fM, jv, cx int32
	var jw, a0, fN, fO, jx, jy, jz, fP, w, jA, fQ, jB, fR, jC, jD, k int32
	var fS, fT, jE, jF, jG, jH, fU, jI, fV, cy, fW, cz, cA, fX, fY, cB int32
	var fZ, jJ, a1, f0, cC, cD, f1, jK, f2, cE, aG, jL, jM, jN, bo, cF int32
	var f3, cG, f4, jO, f5, cH, f6, jP, f7, a2, cI, jQ, bp, f8, f9, jR int32
	var jS, bq, ga, gb, gc, gd, ge, gf, a3, gg, gh, cJ, jT, gi, jU, jV int32
	var jW, jX, jY, jZ, j0, j1, j2, j3, j4, br, gj, gk, gl, gm, gn, gp int32
	var gq, x, gr, j5, j6, j7, gs, a4, gt, gu, gv, j8, j9, bs, gw, gx int32
	var gy, gz, gA, gB, gC, cK, gD, gE, cL, gF, gG, cM, gH, gI, gJ, gK int32
	var gL, a5, a6, a7, P, Q, R, S, T, gM, U, V, W, X, Y, Z int32
	var aa, gN, gO, gP, gQ, gR, y, z, a8, ab, A, B, C, D, E, p int32
	var ac, q, r, bt, gS, gT, bu, gU, gV, gW, gX, bv, gY, gZ, g0, g1 int32
	var g2, g3, g4, cN, g5, g6, g7, cO, g8, g9, ka, bw, bx, by, cP, bz int32
	var bA, cQ, ha, aH, aI, aJ, aK, aL, bB, bC, bD, bE, bF, bG, hb, hc int32
	var as, at, F, au, av, hd, he, hf, hg, hh, hi, bH, hj, hk, bI, hl int32
	var hm, a9, bJ, kb, kc, kd, bK, hn, ho, bL, hp, hq, hr, ba, bb int32
	var ke int64
	_, _, _ = hy, jS, kd
	hs = m.G0
	b = hs - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	cR = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[519])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ht
	ke = *(*int64)(unsafe.Add(a, uint32(cR)+uint32(_consts[520])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ke
	if l3 == 0 {
		goto Y
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bc < 0 {
		goto k
	}
	if bc == 0 {
		goto Y
	}
	cS = l1 + l2<<2
	switch l2 {
	case 0:
		goto a8
	case 1:
		goto Z
	case 2:
		goto a9
	default:
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	bd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bd + 75738
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bd + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bd + 27635
	hw = m.G15
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = m.Env.PyErr_Format(m, hx, bd+124861, b)
	a = m.M
l:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bL == 0 {
		goto s
	}
	hp = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hp {
		goto s
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hq
	if hq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
s:
	hr = m.G1
	Fn8765(m, hr+75698, 1314, hr+3787)
	a = m.M
	ba = 0
	bb = b
m:
	m.G0 = bb + 112
	return ba
k:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bK == 0 {
		goto l
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < hn {
		goto l
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = ho
	if ho != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	goto l
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bJ + 75738
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bJ + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bJ + 27635
	kb = m.G15
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	kd = m.Env.PyErr_Format(m, kc, bJ+124861, b+32)
	a = m.M
	goto k
bb:
	a9 = aw + 2
	goto e
bc:
	a9 = aw + 3
	goto e
n:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	c3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c3 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c3 + 1
bd:
	c4 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	hG = m.G16
	hH = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[521])))
	if c4 == hG {
		goto be
	}
	hI = m.G35
	if c4 != hI {
		goto bf
	}
be:
	hJ = Fn8924(m, ad, c5)
	a = m.M
	ay = hJ
bg:
	if ay == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ay
	hL = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[522])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	g = m.Env.PyObject_VectorcallMethod(m, hM, b+88, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g
	c6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c6 {
		goto ab
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c7
	if c7 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c8 {
		goto ac
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = c9
	if c9 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ac:
	if g == 0 {
		goto aa
	}
	da = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < da {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = da + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad
	hN = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[523])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	aM = 0
	f = m.Env.PyObject_VectorcallMethod(m, hO, b+88, int32(-2147483646), aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	db = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < db {
		goto ad
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dc
	if dc != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ad:
	if f != 0 {
		goto bi
	}
	az = 0
	A = az
	B = az
	C = g
	D = az
	E = az
	p = aM
	ac = 1325
	q = az
	r = az
d:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bt == 0 {
		goto t
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gS {
		goto t
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gT
	if gT != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
t:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bu == 0 {
		goto u
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gU {
		goto u
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gV
	if gV != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
u:
	if r == 0 {
		goto v
	}
	gW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gW {
		goto v
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gX
	if gX != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bv == 0 {
		goto w
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gY {
		goto w
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gZ
	if gZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
w:
	if p == 0 {
		goto x
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < g0 {
		goto x
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = g1
	if g1 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	if q == 0 {
		goto y
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < g2 {
		goto y
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = g3
	if g3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	g4 = m.G1
	Fn8765(m, g4+75698, ac, g4+3787)
	a = m.M
	cN = 0
	if C == cN {
		aH = A
		aI = B
		aJ = cN
		aK = D
		aL = E
		goto o
	}
	g5 = A
	g6 = B
	g7 = cN
	cO = C
	g8 = D
	g9 = E
bj:
	ka = *(*int32)(unsafe.Add(a, uint32(cO)))
	bw = g5
	bx = g6
	by = g7
	cP = cO
	bz = g8
	bA = g9
	cQ = ka
bk:
	if 1073741823 < cQ {
		aH = bw
		aI = bx
		aJ = by
		aK = bz
		aL = bA
		goto o
	}
	ha = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = ha
	if ha != 0 {
		aH = bw
		aI = bx
		aJ = by
		aK = bz
		aL = bA
		goto o
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
	aH = bw
	aI = bx
	aJ = by
	aK = bz
	aL = bA
o:
	if aH == 0 {
		as = aI
		at = aJ
		F = b
		au = aK
		av = aL
		goto z
	}
	bB = aH
	bC = aI
	bD = aJ
	bE = b
	bF = aK
	bG = aL
bl:
	hb = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hb {
		as = bC
		at = bD
		F = bE
		au = bF
		av = bG
		goto z
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hc
	if hc != 0 {
		as = bC
		at = bD
		F = bE
		au = bF
		av = bG
		goto z
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	as = bC
	at = bD
	F = bE
	au = bF
	av = bG
z:
	if av == 0 {
		goto A
	}
	hd = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hd {
		goto A
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = he
	if he != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
A:
	if as == 0 {
		goto B
	}
	hf = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hf {
		goto B
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hg
	if hg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
B:
	if au == 0 {
		goto C
	}
	hh = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hh {
		goto C
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hi
	if hi != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
C:
	bH = *(*int32)(unsafe.Add(a, uint32(F)+64))
	if bH == 0 {
		goto D
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hj {
		goto D
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hk
	if hk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
D:
	bI = *(*int32)(unsafe.Add(a, uint32(F)+68))
	if bI == 0 {
		ba = at
		bb = F
		goto m
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hl {
		ba = at
		bb = F
		goto m
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hm
	if hm != 0 {
		ba = at
		bb = F
		goto m
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	ba = at
	bb = F
	goto m
ae:
	cX = (2 - l2) & 3
	if cX == 0 {
		bS = l2
		goto bm
	}
	bQ = l2
	bR = b + 64 + l2<<2
	cY = cX
bn:
	hB = *(*int32)(unsafe.Add(a, uint32(bR)))
	if hB == 0 {
		a9 = bQ
		goto e
	}
	cZ = bQ + 1
	c0 = cY + -1
	if c0 != 0 {
		bQ = cZ
		bR = bR + 4
		cY = c0
		goto bn
	}
	bS = cZ
bm:
	if uint32(l2+1) < 3 {
		goto n
	}
	aw = bS
	ax = b + 64 + bS<<2
bo:
	hC = *(*int32)(unsafe.Add(a, uint32(ax)))
	if hC == 0 {
		a9 = aw
		goto e
	}
	hD = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	if hD != 0 {
		goto bp
	}
	a9 = aw + 1
	goto e
a8:
	hz = m.G1
	hA = Fn8903(m, l3, cS, b+88, b+64, l2, bc, hz+75738)
	a = m.M
	if hA < 0 {
		goto k
	}
	goto ae
Y:
	if l2 != 2 {
		goto ba
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l1)))
	cV = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < cV {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = cV + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < cW {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = cW + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bP
	goto n
Z:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)))
	cU = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cU {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cU + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bN
	hu = m.G1
	hv = Fn8903(m, l3, cS, b+88, b+64, l2, bc, hu+75738)
	a = m.M
	if hv < 0 {
		goto k
	}
	if 1 < uint32(l2) {
		goto n
	}
	goto ae
a9:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < cT {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = cT + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bM
	goto Z
bp:
	hE = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	if hE == 0 {
		goto bb
	}
	hF = *(*int32)(unsafe.Add(a, uint32(ax+12)))
	if hF == 0 {
		goto bc
	}
	c1 = aw + 4
	if c1 != 2 {
		aw = c1
		ax = ax + 16
		goto bo
	}
	goto n
bf:
	hK = m.Env.PyObject_GetItem(m, ad, c5)
	a = m.M
	ay = hK
	goto bg
aa:
	ab = 0
	A = ab
	B = ab
	C = ab
	D = ab
	E = ab
	p = ab
	ac = 1323
	q = ab
	r = ab
	goto d
bi:
	dd = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[524])))
	bT = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[525])))
	hQ = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, hP, bT, hQ)
	a = m.M
	if aN == 0 {
		goto bu
	}
	de = *(*int32)(unsafe.Add(a, uint32(aN)))
	if de < 1073741824 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if f != aN {
		goto E
	}
f:
	dn = *(*int32)(unsafe.Add(a, uint32(g)))
	if dn <= 1073741823 {
		goto bw
	}
	do = 0
	bB = f
	bC = do
	bD = g
	bE = b
	bF = 0
	bG = do
	goto bl
a:
	a8 = 0
	A = f
	B = a8
	C = g
	D = a8
	E = a8
	p = y
	ac = z
	q = a8
	r = a8
	goto d
af:
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gR
	y = gR
	z = 1326
	goto a
ag:
	y = aM
	z = 1326
	goto a
ah:
	g5 = gN
	g6 = gO
	g7 = g
	cO = g
	g8 = gP
	g9 = gQ
	goto bj
b:
	A = U
	B = 0
	C = g
	D = V
	E = W
	p = X
	ac = Y
	q = Z
	r = aa
	goto d
c:
	gM = 0
	U = P
	V = Q
	W = R
	X = S
	Y = T
	Z = gM
	aa = gM
	goto b
g:
	Fn8939(m, N, ar, ap, aq)
	a = m.M
	U = j
	V = l
	W = n
	X = a5
	Y = a6
	Z = 0
	aa = a7
	goto b
ai:
	gL = 0
	a5 = gL
	a6 = gK
	a7 = gL
	goto g
aj:
	gK = 1366
	goto ai
F:
	gr = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[526])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[527])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j6
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = x
	j7 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	gs = *(*int32)(unsafe.Add(a, uint32(x)+16))
	a4 = Fn8938(m, b+88, 3, j7+75, gs<<25>>31+int32(uint32(gs)>>2)&7)
	a = m.M
	if a4 != 0 {
		goto bx
	}
	a5 = x
	a6 = 1369
	a7 = c
	goto g
ak:
	bw = gl
	bx = gm
	by = g
	cP = g
	bz = gn
	bA = gp
	cQ = gq
	goto bk
G:
	h1 = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[528])))
	h2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(h2)+72))
	if dr == 0 {
		goto by
	}
	h3 = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, c, dq)
	a = m.M
	o = h3
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o
	bY = 1332
	if o == 0 {
		y = aM
		z = bY
		goto a
	}
	h5 = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[529])))
	h6 = m.G5
	if aR != h6 {
		goto bA
	}
	h7 = m.G5
	if o != h7 {
		goto p
	}
	aS = 1
q:
	dv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dv {
		goto al
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dw
	if dw != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
al:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dx
	if aS != 0 {
		goto bB
	}
	h = f
	l = dx
	n = 0
r:
	ez = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[524])))
	cg = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[530])))
	iS = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, iR, cg, iS)
	a = m.M
	if aW == 0 {
		goto bC
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eA {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = eA + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aW
	ai = aW
bE:
	i8 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[531])))
	i9 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(i9)+72))
	if e2 == 0 {
		goto bF
	}
	ja = m.T0[e2].(func(*base.Module, int32, int32) int32)(m, ai, e1)
	a = m.M
	u = ja
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	bl = 1357
	co = 0
	if u == co {
		P = h
		Q = l
		R = n
		S = co
		T = bl
		goto c
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < e3 {
		goto am
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = e4
	if e4 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
am:
	jc = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[532])))
	jd = *(*int32)(unsafe.Add(a, uint32(u)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(jd)+72))
	if e6 == 0 {
		goto bH
	}
	je = m.T0[e6].(func(*base.Module, int32, int32) int32)(m, u, e5)
	a = m.M
	aj = je
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	if aj == 0 {
		P = h
		Q = l
		R = n
		S = co
		T = bl
		goto c
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e7 {
		goto an
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e8
	if e8 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
an:
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e9
	fa = m.Env.PyObject_IsInstance(m, h, aj)
	a = m.M
	if fa == -1 {
		P = h
		Q = l
		R = n
		S = e9
		T = bl
		goto c
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fb {
		goto ao
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fc
	if fc != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ao:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cp
	if fa == cp {
		j = h
		goto H
	}
	fd = m.Env.PyObject_Size(m, h)
	a = m.M
	if fd == -1 {
		P = h
		Q = l
		R = n
		S = cp
		T = bl
		goto c
	}
	if fd < 2 {
		j = h
		goto H
	}
	aD = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jg = *(*int32)(unsafe.Add(a, uint32(aD)+92))
	cq = jg
bJ:
	ak = *(*int32)(unsafe.Add(a, uint32(cq)))
	if ak == 0 {
		goto bK
	}
	jh = m.G5
	if ak != jh {
		goto bL
	}
bK:
	fe = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	if fe != 0 {
		cq = fe
		goto bJ
	}
	cr = 0
	al = cr
	am = cr
	an = cr
bM:
	bm = m.Env.PySequence_List(m, h)
	a = m.M
	if bm == 0 {
		goto ap
	}
	jj = m.Env.PyList_Sort(m, bm)
	a = m.M
	if jj < 0 {
		goto ap
	}
	fh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fh {
		goto aq
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fi
	if fi != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aq:
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fj
	if al == fj {
		goto I
	}
	fk = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fk {
		goto I
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fl
	if fl != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
I:
	if an == 0 {
		goto J
	}
	fm = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fm {
		goto J
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fn
	if fn != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
J:
	if am == 0 {
		goto K
	}
	fo = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fo {
		goto K
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fp
	if fp != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
K:
	j = bm
H:
	N = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jn = *(*int32)(unsafe.Add(a, uint32(N)+92))
	ct = jn
bN:
	ao = *(*int32)(unsafe.Add(a, uint32(ct)))
	if ao == 0 {
		goto bO
	}
	jo = m.G5
	if ao != jo {
		goto bP
	}
bO:
	ft = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	if ft != 0 {
		ct = ft
		goto bN
	}
	cu = 0
	ap = cu
	aq = cu
	ar = cu
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	fw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fw {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fw + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	jq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[533])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	aZ = m.Env.PyObject_VectorcallMethod(m, jr, b+88, int32(-2147483646), int32(0))
	a = m.M
	fx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fx {
		goto ar
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fy
	if fy != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ar:
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fz
	if aZ == fz {
		goto bS
	}
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fA
	if ar == fA {
		goto L
	}
	fB = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fB {
		goto L
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fC
	if fC != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
L:
	if ap == 0 {
		goto M
	}
	fD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fD {
		goto M
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fE
	if fE != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
M:
	if aq == 0 {
		goto N
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fF {
		goto N
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fG
	if fG != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
N:
	fH = 0
	js = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[534])))
	ju = m.Env.PyObject_SetItem(m, g, jt, aZ)
	a = m.M
	if fH <= ju {
		goto bT
	}
	fI = 0
	A = j
	B = aZ
	C = g
	D = l
	E = n
	p = fH
	ac = 1374
	q = fI
	r = fI
	goto d
E:
	di = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[524])))
	bV = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[535])))
	hW = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, hV, bV, hW)
	a = m.M
	if aP == 0 {
		goto bU
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aP)))
	if dj < 1073741824 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if f == aP {
		goto f
	}
	goto G
as:
	if 1073741823 < bU {
		goto at
	}
	dh = bU + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dh
	if dh != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if f != aO {
		goto E
	}
	goto f
bu:
	dg = m.Env.PyErr_Occurred(m)
	a = m.M
	if dg == 0 {
		goto bW
	}
	hR = m.G22
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	hT = m.Env.PyErr_GivenExceptionMatches(m, dg, hS)
	a = m.M
	if hT == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	be = Fn8768(m, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = be
	if be == 0 {
		goto ag
	}
	hU = *(*int32)(unsafe.Add(a, uint32(be)))
	aO = be
	bU = hU
	goto as
bv:
	df = de + 1
	*(*int32)(unsafe.Add(a, uint32(aN))) = df
	aO = aN
	bU = df
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if f == aO {
		goto f
	}
	goto E
au:
	if 1073741823 < bW {
		goto av
	}
	dm = bW + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dm
	if dm != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if f != aQ {
		goto G
	}
	goto f
bU:
	dl = m.Env.PyErr_Occurred(m)
	a = m.M
	if dl == 0 {
		goto bX
	}
	hX = m.G22
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = m.Env.PyErr_GivenExceptionMatches(m, dl, hY)
	a = m.M
	if hZ == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bX:
	bf = Fn8768(m, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bf
	if bf == 0 {
		goto ag
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(bf)))
	aQ = bf
	bW = h0
	goto au
bV:
	dk = dj + 1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dk
	aQ = aP
	bW = dk
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if f != aQ {
		goto G
	}
	goto f
bw:
	dp = dn + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = dp
	bX = 0
	gl = f
	gm = bX
	gn = bX
	gp = bX
	gq = dp
	goto ak
by:
	h4 = m.Env.PyObject_GetAttr(m, c, dq)
	a = m.M
	o = h4
	goto bz
bY:
	ih = m.Env.PyUnicode_Equal(m, o, aR)
	a = m.M
	aS = base.B2i32(ih != 0)
	goto q
p:
	s = m.Env.PyObject_RichCompare(m, o, aR, int32(2))
	a = m.M
	if s == 0 {
		y = aM
		z = bY
		goto a
	}
	ib = m.G18
	if s == ib {
		goto aw
	}
	ic = m.G17
	if s == ic {
		goto aw
	}
	id = m.G5
	if s != id {
		goto bZ
	}
aw:
	ie = m.G18
	b0 = base.B2i32(s == ie)
b0:
	ds = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ds {
		goto ax
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dt
	if dt != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ax:
	du = 0
	if b0 < du {
		y = du
		z = bY
		goto a
	}
	aS = b0
	goto q
bA:
	bZ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	h8 = m.G10
	if bZ == h8 {
		goto p
	}
	h9 = m.G26
	if bZ != h9 {
		goto b1
	}
	if o != aR {
		goto p
	}
	aS = 1
	goto q
b1:
	ia = m.G27
	if bZ != ia {
		goto p
	}
	if o != aR {
		goto bY
	}
	aS = 1
	goto q
bZ:
	ig = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	b0 = ig
	goto b0
bC:
	eZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eZ == 0 {
		goto ay
	}
	i5 = m.G22
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = m.Env.PyErr_GivenExceptionMatches(m, eZ, i6)
	a = m.M
	if i7 != 0 {
		goto b2
	}
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e0
	P = h
	Q = l
	R = n
	S = e0
	T = 1357
	goto c
b3:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ch
	iT = m.G22
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = Fn8936(m, t, iU)
	a = m.M
	if iV != 0 {
		goto b4
	}
	eB = 0
	Fn8939(m, t, I, H, J)
	a = m.M
	U = f
	V = d
	W = e
	X = eB
	Y = 1341
	Z = aV
	aa = eB
	goto b
bB:
	dy = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[524])))
	b1 = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[536])))
	ij = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, ii, b1, ij)
	a = m.M
	if aT == 0 {
		goto b5
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dz {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = dz + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aT
	G = aT
b7:
	dC = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	in = m.G16
	io = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[521])))
	if dC == in {
		goto b8
	}
	ip = m.G35
	if dC != ip {
		goto b9
	}
b8:
	iq = Fn8924(m, ad, dD)
	a = m.M
	ae = iq
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	dE = 1334
	if ae != 0 {
		goto cb
	}
	y = 0
	z = dE
	goto a
b5:
	dA = m.Env.PyErr_Occurred(m)
	a = m.M
	if dA == 0 {
		goto az
	}
	ik = m.G22
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	im = m.Env.PyErr_GivenExceptionMatches(m, dA, il)
	a = m.M
	if im != 0 {
		goto cc
	}
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dB
	y = dB
	z = 1334
	goto a
az:
	b2 = Fn8768(m, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b2
	if b2 != 0 {
		G = b2
		goto b7
	}
	y = 0
	z = 1334
	goto a
cc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto az
b9:
	ir = m.Env.PyObject_GetItem(m, ad, dD)
	a = m.M
	ae = ir
	goto ca
cb:
	is = *(*int32)(unsafe.Add(a, uint32(G)+4))
	it = m.G12
	if is == it {
		goto cd
	}
	aU = G
	dJ = b + 92
	aA = 0
	dK = -2147483647
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aA
	e = Fn8758(m, aU, dJ, dK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	if aA == 0 {
		goto O
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dL {
		goto O
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dM
	if dM != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
O:
	dN = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dN {
		goto aA
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dO
	if dO != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aA:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dQ {
		goto aB
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = dR
	if dR != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aB:
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dS
	if e == dS {
		y = dP
		z = dE
		goto a
	}
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dT
	dU = m.G5
	if e != dU {
		goto cf
	}
	h = f
	l = dT
	n = dU
	goto r
cd:
	bg = *(*int32)(unsafe.Add(a, uint32(G)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < dF {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = dF + 1
cg:
	dG = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < dG {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = dG + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bg
	dH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dH {
		goto aC
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dI
	if dI != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aC:
	aU = bg
	dJ = b + 88
	aA = b3
	dK = 2
	goto ce
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	dV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dV {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dV + 1
ci:
	dW = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[537])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[538])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	dX = 0
	d = m.Env.PyObject_VectorcallMethod(m, iv, b+88, int32(-2147483646), dX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	dY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dY {
		goto aD
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dZ
	if dZ != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	d0 = 1337
	if d == 0 {
		b4 = 0
		U = f
		V = b4
		W = e
		X = dX
		Y = d0
		Z = b4
		aa = b4
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b5 {
		d2 = b5
		goto cj
	}
	d1 = b5 + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = d1
	d2 = d1
cj:
	iw = m.G18
	if d == iw {
		goto aE
	}
	ix = m.G17
	if d == ix {
		goto aE
	}
	iy = m.G5
	if d != iy {
		goto ck
	}
aE:
	iz = m.G18
	b6 = d2
	d5 = base.B2i32(d != iz)
cl:
	if 1073741823 < b6 {
		goto aF
	}
	d6 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d6
	if d6 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if d5 != 0 {
		h = f
		l = d
		n = e
		goto r
	}
	iB = m.G5
	if f != iB {
		goto aG
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d7 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = d7 + 1
cm:
	d8 = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[539])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = iC
	iD = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[538])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	d9 = 0
	af = m.Env.PyObject_VectorcallMethod(m, iD, b+88, int32(-2147483646), d9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af
	ea = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ea {
		goto aH
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eb
	if eb != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	iE = m.G5
	b7 = 1338
	if af != 0 {
		goto cn
	}
	b8 = 0
	A = iE
	B = b8
	C = g
	D = d
	E = e
	p = d9
	ac = b7
	q = b8
	r = b8
	goto d
ck:
	d3 = 0
	d4 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if d4 < d3 {
		P = f
		Q = d
		R = e
		S = d3
		T = d0
		goto c
	}
	iA = *(*int32)(unsafe.Add(a, uint32(d)))
	b6 = iA
	d5 = base.B2i32(d4 == 0)
	goto cl
aG:
	t = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iM = *(*int32)(unsafe.Add(a, uint32(t)+92))
	cb = iM
co:
	ag = *(*int32)(unsafe.Add(a, uint32(cb)))
	if ag == 0 {
		goto cp
	}
	iN = m.G5
	if ag != iN {
		goto cq
	}
cp:
	ek = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	if ek != 0 {
		cb = ek
		goto co
	}
	cc = 0
	H = cc
	I = cc
	J = cc
cr:
	en = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < en {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = en + 1
cs:
	iP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iQ = m.G12
	if iP == iQ {
		goto ct
	}
	K = 0
	ah = d
	bh = -2147483647
	bi = b + 92
P:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	es = Fn8758(m, ah, bi, bh)
	a = m.M
	if K == 0 {
		goto Q
	}
	et = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < et {
		goto Q
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eu
	if eu != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Q:
	ev = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ev {
		goto aI
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ew
	if ew != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aI:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aV
	if es == aV {
		goto b3
	}
	ex = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ex {
		goto aJ
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ey
	if ey != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	Fn8733(m, I)
	a = m.M
	Fn8733(m, H)
	a = m.M
	Fn8733(m, J)
	a = m.M
	h = es
	l = d
	n = e
	goto r
cn:
	ec = 0
	iF = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[540])))
	ed = Fn8929(m, af, iG)
	a = m.M
	iH = m.G5
	if !(ec <= ed) {
		b9 = 0
		A = iH
		B = b9
		C = g
		D = d
		E = e
		p = ec
		ac = b7
		q = b9
		r = b9
		goto d
	}
	if ed != 0 {
		eg = 1
		goto aK
	}
	ee = 0
	iI = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[541])))
	ef = Fn8929(m, af, iJ)
	a = m.M
	iK = m.G5
	if ee <= ef {
		goto cu
	}
	ca = 0
	A = iK
	B = ca
	C = g
	D = d
	E = e
	p = ee
	ac = b7
	q = ca
	r = ca
	goto d
aK:
	eh = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eh {
		goto aL
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ei
	if ei != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aL:
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ej
	iL = m.G5
	if eg == ej {
		goto aG
	}
	h = iL
	l = d
	n = e
	goto r
cu:
	eg = base.B2i32(ef != 0)
	goto aK
cq:
	el = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < el {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = el + 1
cv:
	cd = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	em = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < em {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = em + 1
cw:
	iO = m.Env.PyException_GetTraceback(m, ag)
	a = m.M
	H = ag
	I = cd
	J = iO
	goto cr
ct:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eo {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = eo + 1
cx:
	ep = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ep {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = ep + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aC
	ce = 2
	cf = b + 88
	eq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eq {
		K = aB
		ah = aC
		bh = ce
		bi = cf
		goto P
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = er
	if er != 0 {
		K = aB
		ah = aC
		bh = ce
		bi = cf
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	K = aB
	ah = aC
	bh = ce
	bi = cf
	goto P
b4:
	eC = m.G1
	Fn8765(m, eC+75698, 1341, eC+3787)
	a = m.M
	Fn8918(m, t, b+108, b+100, b+104)
	a = m.M
	eD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eD {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eD + 1
cz:
	iW = m.G1
	ci = 1351
	bj = m.Env.PyObject_Repr(m, f)
	a = m.M
	if bj == 0 {
		Fn8939(m, t, I, H, J)
		a = m.M
		U = f
		V = d
		W = e
		X = c
		Y = ci
		Z = aV
		aa = 0
		goto b
	}
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[542])))
	iY = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	iZ = m.G27
	if iY == iZ {
		L = bj
		goto aM
	}
	eE = Fn8937(m, bj, iX)
	a = m.M
	if eE != 0 {
		L = eE
		goto aM
	}
	Fn8939(m, t, I, H, J)
	a = m.M
	U = f
	V = d
	W = e
	X = c
	Y = ci
	Z = aV
	aa = 0
	goto b
aM:
	eF = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[543])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[544])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i1
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	eG = 88
	i2 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	eH = *(*int32)(unsafe.Add(a, uint32(L)+16))
	aX = Fn8938(m, b+eG, 3, i2+eG, eH<<25>>31+int32(uint32(eH)>>2)&7)
	a = m.M
	if aX == 0 {
		Fn8939(m, t, I, H, J)
		a = m.M
		U = f
		V = d
		W = e
		X = c
		Y = ci
		Z = L
		aa = 0
		goto b
	}
	eI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eI {
		goto aN
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eJ
	if eJ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aX
	eK = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[545])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i3
	i4 = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[546])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	bk = m.Env.PyObject_VectorcallMethod(m, i4, b+76, int32(-2147483645), int32(0))
	a = m.M
	eL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eL {
		goto aO
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eM
	if eM != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aO:
	eN = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eN {
		goto aP
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eO
	if eO != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aP:
	if bk == 0 {
		cj = 0
		Fn8939(m, t, I, H, J)
		a = m.M
		U = f
		V = d
		W = e
		X = cj
		Y = 1349
		Z = cj
		aa = cj
		goto b
	}
	eP = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eP {
		goto aQ
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = eQ
	if eQ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aQ:
	eR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eR {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eR + 1
cA:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eS = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < eS {
		goto aR
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = eT
	if eT != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	cl = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eU = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < eU {
		goto aS
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = eV
	if eV != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cm = *(*int32)(unsafe.Add(a, uint32(b)+100))
	eW = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < eW {
		goto aT
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = eX
	if eX != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
aT:
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eY
	Fn8939(m, t, I, H, J)
	a = m.M
	gN = f
	gO = eY
	gP = d
	gQ = e
	goto ah
ay:
	cn = Fn8768(m, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cn
	if cn != 0 {
		ai = cn
		goto bE
	}
	P = h
	Q = l
	R = n
	S = 0
	T = 1357
	goto c
b2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
bF:
	jb = m.Env.PyObject_GetAttr(m, ai, e1)
	a = m.M
	u = jb
	goto bG
bH:
	jf = m.Env.PyObject_GetAttr(m, u, e5)
	a = m.M
	aj = jf
	goto bI
bP:
	fu = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fu {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = fu + 1
cB:
	cv = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < fv {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = fv + 1
cC:
	jp = m.Env.PyException_GetTraceback(m, ao)
	a = m.M
	ap = ao
	aq = jp
	ar = cv
	goto bQ
cD:
	Fn8939(m, aD, al, an, am)
	a = m.M
	P = h
	Q = l
	R = n
	S = aY
	T = 1359
	goto c
bL:
	ff = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ff {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = ff + 1
cE:
	cs = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < fg {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = fg + 1
cF:
	ji = m.Env.PyException_GetTraceback(m, ak)
	a = m.M
	al = cs
	am = ji
	an = ak
	goto bM
ap:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
	Fn8733(m, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aY
	jk = m.G15
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	jm = Fn8936(m, aD, jl)
	a = m.M
	if jm == aY {
		goto cD
	}
	bn = *(*int32)(unsafe.Add(a, uint32(aD)+88))
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(aD)+88)) = fq
	if bn == fq {
		goto R
	}
	fr = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fr {
		goto R
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fs
	if fs != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
R:
	Fn8939(m, aD, al, an, am)
	a = m.M
	j = h
	goto H
bT:
	gj = *(*int32)(unsafe.Add(a, uint32(g)))
	if gj <= 1073741823 {
		goto cG
	}
	aH = j
	aI = aZ
	aJ = g
	aK = l
	aL = n
	goto o
bS:
	O = *(*int32)(unsafe.Add(a, uint32(N)+88))
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(N)+88)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	if O != 0 {
		goto cH
	}
	fJ = 0
	v = fJ
	i = fJ
S:
	fM = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[524])))
	cx = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[547])))
	jw = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, jv, cx, jw)
	a = m.M
	if a0 == 0 {
		goto cI
	}
	fN = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fN {
		w = a0
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = fN + 1
	w = a0
aU:
	jA = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[548])))
	jB = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(jB)+72))
	if fR == 0 {
		goto cJ
	}
	jC = m.T0[fR].(func(*base.Module, int32, int32) int32)(m, w, fQ)
	a = m.M
	k = jC
cK:
	if k != 0 {
		goto cL
	}
	a5 = 0
	a6 = 1366
	a7 = w
	goto g
cH:
	aE = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	fK = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fK {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = fK + 1
cM:
	aF = *(*int32)(unsafe.Add(a, uint32(O)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aF
	if aF == 0 {
		v = 0
		i = aE
		goto S
	}
	fL = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fL {
		v = aF
		i = aE
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = fL + 1
	v = aF
	i = aE
	goto S
cI:
	fO = m.Env.PyErr_Occurred(m)
	a = m.M
	if fO == 0 {
		goto cN
	}
	jx = m.G22
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	jz = m.Env.PyErr_GivenExceptionMatches(m, fO, jy)
	a = m.M
	if jz == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cN:
	fP = Fn8768(m, cx)
	a = m.M
	if fP == 0 {
		goto aj
	}
	w = fP
	goto aU
cJ:
	jD = m.Env.PyObject_GetAttr(m, w, fQ)
	a = m.M
	k = jD
	goto cK
cL:
	fS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fS {
		goto aV
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fT
	if fT != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aV:
	if i == k {
		bp = 1
		goto T
	}
	jE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+84))
	if -1 < jF {
		goto U
	}
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if jG&64 == 0 {
		goto U
	}
	jH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(jH)+84))
	if -1 < fU {
		goto aW
	}
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if jI&64 == 0 {
		goto aW
	}
	fV = 1
	if i == k {
		a1 = fV
		goto h
	}
	cy = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if cy == 0 {
		goto cO
	}
	fW = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	if 1 <= fW {
		goto cP
	}
	f0 = 0
cQ:
	bp = f0
T:
	f8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < f8 {
		goto aX
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = f9
	if f9 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aX:
	if O == 0 {
		goto aY
	}
	jR = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if jR == v {
		goto aY
	}
	jS = m.Env.PyException_SetTraceback(m, O, v)
	a = m.M
aY:
	bq = *(*int32)(unsafe.Add(a, uint32(N)+88))
	*(*int32)(unsafe.Add(a, uint32(N)+88)) = O
	if bq == 0 {
		goto V
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ga {
		goto V
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gb
	if gb != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
V:
	if i == 0 {
		goto W
	}
	gc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gc {
		goto W
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gd
	if gd != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
W:
	if v == 0 {
		goto X
	}
	ge = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ge {
		goto X
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gf
	if gf != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
X:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a3
	if bp != 0 {
		goto cR
	}
	a5 = a3
	a6 = 1365
	a7 = 0
	goto g
U:
	jQ = m.Env.PyErr_GivenExceptionMatches(m, i, k)
	a = m.M
	bp = jQ
	goto T
aW:
	if fU&67108864 == 0 {
		goto U
	}
	cC = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 1 <= cC {
		goto cS
	}
	cI = 0
aZ:
	bp = cI
	goto T
h:
	f0 = a1
	goto cQ
cO:
	cB = i
cT:
	if cB == 0 {
		goto cU
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(cB)+128))
	if fZ != k {
		cB = fZ
		goto cT
	}
	a1 = fV
	goto h
cP:
	cz = cy + 16
	cA = fW + -1
cV:
	fX = *(*int32)(unsafe.Add(a, uint32(cz)))
	fY = base.B2i32(fX == k)
	if fX == k {
		a1 = fY
		goto h
	}
	if cA != 0 {
		cz = cz + 4
		cA = cA + -1
		goto cV
	}
	a1 = fY
	goto h
cU:
	jJ = m.G24
	a1 = base.B2i32(k == jJ)
	goto h
cS:
	cD = k + 16
	f1 = cC
cW:
	jK = *(*int32)(unsafe.Add(a, uint32(cD)))
	if i == jK {
		goto cX
	}
	f2 = f1 + -1
	if f2 != 0 {
		cD = cD + 4
		f1 = f2
		goto cW
	}
	cE = 0
cY:
	aG = *(*int32)(unsafe.Add(a, uint32(k+16+cE<<2)))
	jL = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+84))
	if -1 < jM {
		goto i
	}
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+87)))
	if jN&64 == 0 {
		goto i
	}
	bo = 1
	if i == aG {
		a2 = bo
		goto j
	}
	cF = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if cF == 0 {
		goto cZ
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	if f3 < 1 {
		goto i
	}
	cG = cF + 16
	f4 = f3
c0:
	jO = *(*int32)(unsafe.Add(a, uint32(cG)))
	if jO == aG {
		a2 = bo
		goto j
	}
	f5 = f4 + -1
	if f5 == 0 {
		goto i
	}
	cG = cG + 4
	f4 = f5
	goto c0
cX:
	cI = 1
	goto aZ
j:
	cI = a2
	goto aZ
c1:
	a2 = 0
	goto j
i:
	f7 = cE + 1
	if f7 != cC {
		cE = f7
		goto cY
	}
	goto c1
cZ:
	cH = i
c2:
	if cH == 0 {
		goto c3
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(cH)+128))
	if f6 != aG {
		cH = f6
		goto c2
	}
	a2 = bo
	goto j
c3:
	jP = m.G24
	if aG == jP {
		a2 = bo
		goto j
	}
	goto i
cR:
	gg = m.G1
	Fn8765(m, gg+75698, 1365, gg+3787)
	a = m.M
	Fn8918(m, N, b+108, b+100, b+104)
	a = m.M
	gh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gh {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gh + 1
c4:
	cJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	jT = m.G27
	if cJ != jT {
		goto c5
	}
	gi = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gi {
		x = j
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = gi + 1
	x = j
	goto F
c5:
	jU = m.G26
	if cJ != jU {
		goto c6
	}
	jV = m.G26
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+44))
	jX = m.T0[jW].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	br = jX
a0:
	if br != 0 {
		x = br
		goto F
	}
	a5 = a3
	a6 = 1369
	a7 = c
	goto g
c6:
	jY = m.G10
	if cJ == jY {
		jZ = m.G10
		j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+44))
		j1 = m.T0[j0].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		br = j1
		goto a0
	}
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[542])))
	j4 = m.Env.PyObject_Format(m, j, j3)
	a = m.M
	br = j4
	goto a0
cG:
	gk = gj + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = gk
	gl = j
	gm = aZ
	gn = l
	gp = n
	gq = gk
	goto ak
bx:
	gt = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gt {
		goto a1
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gu
	if gu != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a4
	gv = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[545])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j8
	j9 = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[546])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	bs = m.Env.PyObject_VectorcallMethod(m, j9, b+76, int32(-2147483645), int32(0))
	a = m.M
	gw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gw {
		goto a2
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gx
	if gx != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a2:
	gy = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gy {
		goto a3
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gz
	if gz != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
a3:
	if bs == 0 {
		gK = 1367
		goto ai
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gA {
		goto a4
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gB
	if gB != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
a4:
	gC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gC {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = gC + 1
c7:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gD = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < gD {
		goto a5
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = gE
	if gE != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	cL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	gF = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < gF {
		goto a6
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = gG
	if gG != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cM = *(*int32)(unsafe.Add(a, uint32(b)+100))
	gH = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < gH {
		goto a7
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = gI
	if gI != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
a7:
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gJ
	Fn8939(m, N, ar, ap, aq)
	a = m.M
	gN = j
	gO = gJ
	gP = l
	gQ = n
	goto ah
}
func Fn9091(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dE, iR, b, by, bz, cE, cF, dF, iS, iT, dG, iU, dH, iV, dI, cG int32
	var dJ, iW, dK, iX, dL, cH, dM, iY, dN, iZ, dO, cI, dP, bA, dQ, cJ int32
	var dR, i0, bB, dS, cK, dT, bC, dU, cL, i1, bD, i2, i3, i4, bE, dV int32
	var dW, cM, dX, i5, aq, i6, dY, i7, dZ, i8, i9, bF, d0, ja, bG, d1 int32
	var bH, d2, cN, cO, P, Q, cP, cQ, v, w, d3, jb, jc, d4, d5, d6 int32
	var bI, jd, je, jf, bJ, d7, d8, bK, d9, ea, bL, eb, ec, bM, ed, ee int32
	var bN, ef, eg, bO, eh, ei, ej, bP, ae, jg, ek, el, o, bQ, cR, em int32
	var c, d, J, jh, ji, en, jj, cS, eo, cT, ep, eq, cU, cV, er, es int32
	var jk, jl, jm, et, eu, ev, jn, jo, cW, cX, ew, ex, ey, ez, eA, af int32
	var ar, eB, jp, ag, eC, e, eD, eE, eF, eG, eH, eI, eJ, eK, eL, bR int32
	var eM, f, cY, eN, jq, jr, eO, eP, eQ, cZ, bS, js, eR, eS, c0, p int32
	var eT, eU, x, y, ah, jt, ju, eV, jv, c1, eW, c2, eX, eY, c3, c4 int32
	var eZ, e0, jw, jx, jy, c5, e1, e2, e3, e4, e5, e6, e7, jz, jA, h int32
	var e8, e9, fa, jB, jC, fb, fc, bT, fd, jD, fe, c6, ff, fg, at, jE int32
	var jF, jG, jH, c7, fh, fi, fj, jI, jJ, jK, bU, fk, c8, fl, fm, c9 int32
	var fn, au, av, fo, fp, r, fq, fr, jL, da, ai, aw, fs, jM, jN, ft int32
	var fu, fv, fw, fx, g, i, l, jO, jP, jQ, jR, fy, fz, jS, jT, jU int32
	var jV, jW, jX, jY, fA, fB, jZ, j0, j1, j2, j3, j4, j5, fC, fD, j6 int32
	var j7, j8, bV, fE, fF, fG, fH, fI, j9, fJ, fK, ka, kb, kc, db, dc int32
	var j, fL, fM, kd, ke, fN, fO, bW, fP, kf, fQ, dd, fR, fS, ax, kg int32
	var kh, ki, kj, de, fT, fU, kk, kl, km, bX, fV, df, fW, dg, fX, fY int32
	var ay, az, fZ, f0, s, f1, f2, kn, dh, R, aA, f3, ko, kp, f4, f5 int32
	var f6, f7, f8, K, q, f9, ga, gb, gc, kq, gd, kr, ge, ks, kt, bY int32
	var gf, L, gg, gh, gi, gj, ku, di, kv, dj, gk, gl, bZ, gm, gn, gp int32
	var gq, dk, kw, gr, gs, kx, ky, kz, b0, gt, dl, dm, dn, b1, b2, b3 int32
	var b4, gu, aB, aC, aD, aE, aF, aG, aH, gv, gw, aj, ak, al, am, an int32
	var ao, gx, gy, k, aI, gz, kA, kB, gA, gB, b5, gC, kC, gD, do, gE int32
	var gF, aJ, kD, kE, kF, kG, dp, gG, gH, gI, kH, kI, kJ, b6, gJ, dq int32
	var gK, gL, gM, dr, aK, aL, gN, gO, gP, t, gQ, gR, kK, ds, as, aM int32
	var gS, kL, kM, gT, gU, gV, gW, gX, n, N, gY, gZ, g0, g1, kN, g2 int32
	var kO, g3, kP, kQ, S, dt, g4, g5, kR, du, kS, aN, g6, g7, kT, kU int32
	var kV, g8, O, kW, g9, kX, ha, kY, kZ, ap, hb, hc, hd, he, hf, hg int32
	var hh, hi, k0, hj, k1, hk, k2, k3, z, hl, hm, hn, k4, k5, b7, ho int32
	var dv, hp, hq, hr, hs, ht, hu, hv, hw, dw, b8, dx, dy, dz, dA, dB int32
	var hx, hy, hz, k6, hA, hB, k7, k8, k9, hC, hD, hE, hF, hG, b9, ca int32
	var cb, T, U, V, W, X, Y, Z, aa, ab, ac, dC, hH, hI, hJ, hK int32
	var hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0 int32
	var h1, h2, h3, h4, h5, h6, h7, h8, h9, cc, cd, ce, cf, cg, ch, ci int32
	var cj, ck, cl, cm, ia, ib, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var cn, co, cp, cq, cr, cs, ct, cu, cv, cw, ic, id, aY, aZ, ad, a0 int32
	var a1, a2, a3, a4, a5, a6, ie, ig, a7, a8, a9, ba, bb, bc, bd, be int32
	var bf, ih, ii, ij, ik, bg, il, im, bh, bi, bj, bk, bl, bm, bn, in int32
	var A, B, C, D, E, F, G, H, I, io, bo, bp, bq, u, br, bs int32
	var bt, bu, bv, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB int32
	var iC, cx, iD, iE, cy, iF, iG, cz, iH, iI, cA, iJ, iK, cB, iL, iM int32
	var cC, iN, iO, cD, iP, iQ, bw, bx int32
	var dD, la, lb, lc, ld int64
	_, _, _, _, _, _, _, _, _, _, _ = i4, jf, jH, jK, kc, kj, km, kz, kG, kJ, k9
	dE = 0
	iR = m.G0
	b = iR - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dE
	dD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dD
	by = m.G1
	la = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[549])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[550])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[551])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[552])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ld
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == dE {
		goto ac
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cE < 0 {
		goto p
	}
	if cE == 0 {
		goto ac
	}
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto a7
	default:
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	bI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bI + 79464
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bI + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bI + 125320
	jd = m.G15
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = m.Env.PyErr_Format(m, je, bI+124861, b+144)
	a = m.M
e:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if bJ == 0 {
		goto q
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < d7 {
		goto q
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = d8
	if d8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
q:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if bK == 0 {
		goto r
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < d9 {
		goto r
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = ea
	if ea != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
r:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if bL == 0 {
		goto s
	}
	eb = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < eb {
		goto s
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = ec
	if ec != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
s:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if bM == 0 {
		goto t
	}
	ed = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ed {
		goto t
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = ee
	if ee != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
t:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if bN == 0 {
		goto u
	}
	ef = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < ef {
		goto u
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = eg
	if eg != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
u:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if bO == 0 {
		goto v
	}
	eh = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < eh {
		goto v
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = ei
	if ei != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
v:
	ej = m.G1
	Fn8765(m, ej+79443, 2776, ej+3787)
	a = m.M
	bw = 0
	bx = b
f:
	m.G0 = bx + 272
	return bw
ae:
	if bt == 0 {
		goto w
	}
	ip = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ip {
		goto w
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = iq
	if iq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
w:
	if bo == 0 {
		goto x
	}
	ir = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ir {
		goto x
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = is
	if is != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
x:
	if bu == 0 {
		goto y
	}
	it = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < it {
		goto y
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = iu
	if iu != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
y:
	if bp == 0 {
		goto z
	}
	iv = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < iv {
		goto z
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = iw
	if iw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
z:
	if bv == 0 {
		goto A
	}
	ix = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ix {
		goto A
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = iy
	if iy != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
A:
	if bs == 0 {
		goto B
	}
	iz = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < iz {
		goto B
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = iA
	if iA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
B:
	if br == 0 {
		goto C
	}
	iB = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < iB {
		goto C
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = iC
	if iC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
C:
	cx = *(*int32)(unsafe.Add(a, uint32(u)+240))
	if cx == 0 {
		goto D
	}
	iD = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < iD {
		goto D
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = iE
	if iE != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
D:
	cy = *(*int32)(unsafe.Add(a, uint32(u)+244))
	if cy == 0 {
		goto E
	}
	iF = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < iF {
		goto E
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = iG
	if iG != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
E:
	cz = *(*int32)(unsafe.Add(a, uint32(u)+248))
	if cz == 0 {
		goto F
	}
	iH = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < iH {
		goto F
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = iI
	if iI != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
F:
	cA = *(*int32)(unsafe.Add(a, uint32(u)+252))
	if cA == 0 {
		goto G
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < iJ {
		goto G
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = iK
	if iK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
G:
	cB = *(*int32)(unsafe.Add(a, uint32(u)+256))
	if cB == 0 {
		goto H
	}
	iL = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < iL {
		goto H
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = iM
	if iM != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
H:
	cC = *(*int32)(unsafe.Add(a, uint32(u)+260))
	if cC == 0 {
		goto I
	}
	iN = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < iN {
		goto I
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = iO
	if iO != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
I:
	cD = *(*int32)(unsafe.Add(a, uint32(u)+264))
	if cD == 0 {
		bw = bq
		bx = u
		goto f
	}
	iP = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < iP {
		bw = bq
		bx = u
		goto f
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = iQ
	if iQ != 0 {
		bw = bq
		bx = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
	bw = bq
	bx = u
	goto f
a:
	io = m.G1
	Fn8765(m, io+79443, I, io+3787)
	a = m.M
	bo = A
	bp = B
	bq = 0
	u = C
	br = D
	bs = E
	bt = F
	bu = G
	bv = H
	goto ae
c:
	in = 0
	A = bh
	B = bi
	C = bj
	D = bk
	E = in
	F = bl
	G = bm
	H = in
	I = bn
	goto a
af:
	if bd == 0 {
		goto J
	}
	ih = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ih {
		goto J
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ii
	if ii != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
J:
	if ba == 0 {
		goto K
	}
	ij = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ij {
		goto K
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = ik
	if ik != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
K:
	bg = 0
	if bf == bg {
		bh = a7
		bi = a8
		bj = a9
		bk = bg
		bl = bb
		bm = bc
		bn = be
		goto c
	}
	il = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < il {
		bh = a7
		bi = a8
		bj = a9
		bk = bg
		bl = bb
		bm = bc
		bn = be
		goto c
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = im
	if im != 0 {
		bh = a7
		bi = a8
		bj = a9
		bk = bg
		bl = bb
		bm = bc
		bn = be
		goto c
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	bh = a7
	bi = a8
	bj = a9
	bk = bg
	bl = bb
	bm = bc
	bn = be
	goto c
d:
	if ad == 0 {
		goto L
	}
	ie = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ie {
		goto L
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ig
	if ig != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
L:
	a7 = aY
	a8 = aZ
	a9 = a0
	ba = a1
	bb = a2
	bc = a3
	bd = a4
	be = a5
	bf = a6
	goto af
ag:
	ic = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ic {
		aY = cn
		aZ = co
		ad = cp
		a0 = b
		a1 = cr
		a2 = cs
		a3 = ct
		a4 = cu
		a5 = cv
		a6 = cw
		goto d
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = id
	if id != 0 {
		aY = cn
		aZ = co
		ad = cp
		a0 = b
		a1 = cr
		a2 = cs
		a3 = ct
		a4 = cu
		a5 = cv
		a6 = cw
		goto d
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
	aY = cn
	aZ = co
	ad = cp
	a0 = b
	a1 = cr
	a2 = cs
	a3 = ct
	a4 = cu
	a5 = cv
	a6 = cw
	goto d
g:
	if aR == 0 {
		aY = aO
		aZ = aP
		ad = aQ
		a0 = b
		a1 = aS
		a2 = aT
		a3 = aU
		a4 = aV
		a5 = aW
		a6 = aX
		goto d
	}
	cn = aO
	co = aP
	cp = aQ
	cq = aR
	cr = aS
	cs = aT
	ct = aU
	cu = aV
	cv = aW
	cw = aX
	goto ag
ah:
	ia = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ia {
		aO = cc
		aP = cd
		aQ = cf
		aR = cg
		aS = ch
		aT = ci
		aU = cj
		aV = ck
		aW = cl
		aX = cm
		goto g
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = ib
	if ib != 0 {
		aO = cc
		aP = cd
		aQ = cf
		aR = cg
		aS = ch
		aT = ci
		aU = cj
		aV = ck
		aW = cl
		aX = cm
		goto g
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
	aO = cc
	aP = cd
	aQ = cf
	aR = cg
	aS = ch
	aT = ci
	aU = cj
	aV = ck
	aW = cl
	aX = cm
	goto g
ai:
	h9 = 0
	cc = h0
	cd = h1
	ce = h2
	cf = h3
	cg = h4
	ch = h9
	ci = h5
	cj = h6
	ck = h7
	cl = h8
	cm = h9
	goto ah
aj:
	hZ = 0
	h0 = hS
	h1 = hT
	h2 = hU
	h3 = hZ
	h4 = hV
	h5 = hW
	h6 = hX
	h7 = hZ
	h8 = hY
	goto ai
ak:
	hS = hM
	hT = hN
	hU = hO
	hV = 0
	hW = hP
	hX = hQ
	hY = hR
	goto aj
al:
	hL = 0
	hM = hH
	hN = hL
	hO = hI
	hP = hJ
	hQ = hL
	hR = hK
	goto ak
M:
	em = 0
	c = em
	d = em
	J = cR
h:
	if bQ != 0 {
		goto a9
	}
	jh = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ji = m.G14
	en = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if jh != ji {
		goto ba
	}
	if en <= J {
		goto i
	}
	jj = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(jj+J<<2)))
	eo = *(*int32)(unsafe.Add(a, uint32(cS)))
	if eo < 1073741824 {
		eq = eo
		cU = cS
		goto am
	}
	cV = cS
an:
	k = cV
	aI = J + 1
bb:
	gz = *(*int32)(unsafe.Add(a, uint32(k)+4))
	kA = m.G13
	if gz == kA {
		goto bc
	}
	kB = m.G14
	if gz != kB {
		goto bd
	}
	gA = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gA != 2 {
		aJ = gA
		goto ao
	}
	gB = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(gB)))
	gC = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < gC {
		gD = gB
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = gC + 1
	kC = *(*int32)(unsafe.Add(a, uint32(k)+12))
	gD = kC
be:
	do = *(*int32)(unsafe.Add(a, uint32(gD)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(do)))
	if gE <= 1073741823 {
		gL = b5
		gM = gE
		dr = do
		goto ap
	}
	aK = b5
	aL = do
aq:
	gN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gN {
		n = aK
		N = aL
		goto j
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gO
	if gO == 0 {
		gV = aK
		gW = k
		gX = aL
		goto ar
	}
	n = aK
	N = aL
j:
	if d == 0 {
		goto N
	}
	gY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gY {
		goto N
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gZ
	if gZ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	if c == 0 {
		goto O
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g0 {
		goto O
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g1
	if g1 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	kN = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[553])))
	kO = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g3 = *(*int32)(unsafe.Add(a, uint32(kO)+72))
	if g3 == 0 {
		goto bf
	}
	kP = m.T0[g3].(func(*base.Module, int32, int32) int32)(m, n, g2)
	a = m.M
	S = kP
bg:
	dt = 2815
	g4 = 0
	if S == g4 {
		dw = dt
		goto P
	}
	g5 = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[524])))
	du = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[554])))
	kS = *(*int32)(unsafe.Add(a, uint32(du)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, kR, du, kS)
	a = m.M
	if aN == 0 {
		goto bh
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < g6 {
		O = aN
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = g6 + 1
	O = aN
as:
	kW = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[555])))
	kX = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(kX)+72))
	if ha == 0 {
		goto bi
	}
	kY = m.T0[ha].(func(*base.Module, int32, int32) int32)(m, O, g9)
	a = m.M
	ap = kY
bj:
	if ap != 0 {
		goto bk
	}
	hv = 0
	hw = O
bl:
	dx = 0
	dy = S
	dz = hv
	dA = hw
	dB = dt
at:
	T = N
	U = o
	V = dx
	W = dy
	X = dz
	Y = n
	Z = 0
	aa = dA
	ab = dB
	ac = g4
b:
	dC = 0
	if U == dC {
		aO = T
		aP = dC
		aQ = V
		aR = W
		aS = X
		aT = Y
		aU = Z
		aV = aa
		aW = ab
		aX = ac
		goto g
	}
	cc = T
	cd = dC
	ce = U
	cf = V
	cg = W
	ch = X
	ci = Y
	cj = Z
	ck = aa
	cl = ab
	cm = ac
	goto ah
bm:
	bP = m.Env.PyObject_GetIter(m, w)
	a = m.M
	if bP != 0 {
		goto bn
	}
	ae = 0
	A = ae
	B = ae
	C = b
	D = ae
	E = ae
	F = ae
	G = ae
	H = ae
	I = 2814
	goto a
Q:
	w = *(*int32)(unsafe.Add(a, uint32(b)+240))
	d3 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	jb = m.G14
	if d3 == jb {
		goto bo
	}
	jc = m.G13
	if d3 != jc {
		goto bm
	}
bo:
	d4 = 0
	d5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d5 {
		o = w
		bQ = d4
		cR = d4
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = d5 + 1
	d6 = 0
	o = w
	bQ = d6
	cR = d6
	goto M
ac:
	if l2 != 1 {
		goto a8
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l1)))
	dX = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < dX {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = dX + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cM
	i5 = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(i5)))
	if aq < 1073741824 {
		goto bq
	}
	i6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = i6
br:
	i7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = i7
au:
	i9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = i9
	bF = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < d0 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = d0 + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bF
	ja = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[556])))
	d1 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < d1 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = d1 + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < d2 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = d2 + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bH
	cN = m.G5
	cO = cN
	P = cN
	Q = cN
	cP = bF
	cQ = bG
	v = bH
	goto Q
p:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if bE == 0 {
		goto e
	}
	dV = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dV {
		goto e
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = dW
	if dW != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	goto e
ad:
	iS = m.G1
	iT = Fn8903(m, l3, l1+l2<<2, b+208, b+240, l2, cE, iS+79464)
	a = m.M
	if iT < 0 {
		goto p
	}
	dG = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if dG != 0 {
		cG = dG
		goto bv
	}
	iU = m.G5
	dH = *(*int32)(unsafe.Add(a, uint32(iU)))
	if 1073741823 < dH {
		goto bw
	}
	iV = m.G5
	*(*int32)(unsafe.Add(a, uint32(iV))) = dH + 1
bw:
	dI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dI
	cG = dI
bv:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if dJ != 0 {
		cH = dJ
		goto bx
	}
	iW = m.G5
	dK = *(*int32)(unsafe.Add(a, uint32(iW)))
	if 1073741823 < dK {
		goto by
	}
	iX = m.G5
	*(*int32)(unsafe.Add(a, uint32(iX))) = dK + 1
by:
	dL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dL
	cH = dL
bx:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if dM != 0 {
		cI = dM
		goto bz
	}
	iY = m.G5
	dN = *(*int32)(unsafe.Add(a, uint32(iY)))
	if 1073741823 < dN {
		goto bA
	}
	iZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(iZ))) = dN + 1
bA:
	dO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dO
	cI = dO
bz:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if dP != 0 {
		cJ = dP
		goto bB
	}
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dQ {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = dQ + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bA
	cJ = bA
bB:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if dR != 0 {
		cK = dR
		goto bD
	}
	i0 = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[556])))
	dS = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < dS {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = dS + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bB
	cK = bB
bD:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if dT != 0 {
		cL = dT
		goto bF
	}
	bC = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	dU = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < dU {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = dU + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bC
	cL = bC
bF:
	if l2 != 0 {
		cO = cG
		P = cH
		Q = cI
		cP = cJ
		cQ = cK
		v = cL
		goto Q
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if i1 != 0 {
		cO = cG
		P = cH
		Q = cI
		cP = cJ
		cQ = cK
		v = cL
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b+192))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 1
	bD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bD + 79464
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bD + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bD + 125320
	i2 = m.G15
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	i4 = m.Env.PyErr_Format(m, i3, bD+124861, b+176)
	a = m.M
	goto p
a7:
	cF = *(*int32)(unsafe.Add(a, uint32(l1)))
	dF = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < dF {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = dF + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cF
	goto ad
bI:
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(dZ))) = aq + 2
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dZ
	if 1073741821 < aq {
		goto au
	}
	i8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(i8))) = aq + 3
	goto au
bq:
	dY = m.G5
	*(*int32)(unsafe.Add(a, uint32(dY))) = aq + 1
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dY
	if aq != 1073741823 {
		goto bI
	}
	goto br
bn:
	jg = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(jg)+112))
	if ek != 0 {
		o = bP
		bQ = ek
		cR = -1
		goto M
	}
	el = 0
	hH = el
	hI = bP
	hJ = el
	hK = 2814
	goto al
k:
	cb = 0
	T = c
	U = o
	V = cb
	W = k
	X = cb
	Y = d
	Z = cb
	aa = cb
	ab = b9
	ac = ca
	goto b
av:
	hG = 0
	T = c
	U = o
	V = as
	W = hG
	X = hD
	Y = d
	Z = hG
	aa = hE
	ab = gP
	ac = hF
	goto b
aw:
	hy = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hy {
		goto ax
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hz
	if hz != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ax:
	k6 = Fn8926(m)
	a = m.M
	if k6 != 0 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hx
	hA = m.G1
	if as != 0 {
		goto bK
	}
	hB = 27635
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hA + hB
	k7 = m.G9
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = m.Env.PyErr_Format(m, k8, hA+53039, b+32)
	a = m.M
bJ:
	hC = 0
	hD = hC
	hE = hC
	hF = 0
	goto av
P:
	b8 = 0
	dx = b8
	dy = b8
	dz = b8
	dA = b8
	dB = dw
	goto at
bM:
	hu = 0
	hv = hu
	hw = hu
	goto bl
i:
	et = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < et {
		goto ay
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eu
	if eu != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ay:
	ev = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ev {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ev + 1
bN:
	jn = *(*int32)(unsafe.Add(a, uint32(v)+4))
	jo = m.G12
	if jn == jo {
		goto bO
	}
	eA = -2147483648
	af = 0
	ar = v
	eB = b + 208 | 4
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = af
	jp = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[557])))
	if ag != 0 {
		goto bQ
	}
	eK = af
	eL = ar
bR:
	bR = 0
	aY = c
	aZ = bR
	ad = eK
	a0 = b
	a1 = bR
	a2 = d
	a3 = bR
	a4 = eL
	a5 = 2818
	a6 = bR
	goto d
a9:
	er = m.T0[bQ].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if er != 0 {
		k = er
		aI = J
		goto bb
	}
	es = m.Env.PyErr_Occurred(m)
	a = m.M
	if es == 0 {
		goto i
	}
	jk = m.G25
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	jm = Fn8789(m, es, jl)
	a = m.M
	if jm != 0 {
		goto bS
	}
	hH = c
	hI = o
	hJ = d
	hK = 2814
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(cU))) = eq + 1
	cV = cU
	goto an
ba:
	if en <= J {
		goto i
	}
	cT = *(*int32)(unsafe.Add(a, uint32(o+16+J<<2)))
	ep = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < ep {
		cV = cT
		goto an
	}
	eq = ep
	cU = cT
	goto am
bS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
bO:
	cW = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < ew {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = ew + 1
bT:
	ex = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < ex {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = ex + 1
bU:
	ey = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ey {
		goto az
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ez
	if ez != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
az:
	eA = 1
	af = cX
	ar = cW
	eB = b + 208
	goto bP
bV:
	eM = 0
	f = m.Env.PyList_New(m, eM)
	a = m.M
	if f != 0 {
		goto bW
	}
	cY = 0
	A = c
	B = cY
	C = b
	D = eM
	E = cY
	F = d
	G = e
	H = cY
	I = 2819
	goto a
bQ:
	eC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eC {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = eC + 1
bX:
	e = m.Env.PyObject_Vectorcall(m, ar, eB, eA, ag)
	a = m.M
	if af == 0 {
		goto R
	}
	eD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eD {
		goto R
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eE
	if eE != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
R:
	eF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eF {
		goto aA
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eG
	if eG != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aA:
	eH = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eH {
		goto aB
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eI
	if eI != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aB:
	if e != 0 {
		goto bV
	}
	eJ = 0
	eK = eJ
	eL = eJ
	goto bR
bW:
	eN = *(*int32)(unsafe.Add(a, uint32(w)+4))
	jq = m.G14
	if eN == jq {
		goto bY
	}
	jr = m.G13
	if eN != jr {
		goto bZ
	}
bY:
	eO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eO {
		eP = 0
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = eO + 1
	eP = 0
b0:
	c0 = eP
	p = w
	eT = 0
b1:
	eU = 0
	x = eU
	y = eU
	ah = eT
b2:
	if c0 != 0 {
		goto b3
	}
	jt = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ju = m.G14
	eV = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if jt != ju {
		goto b4
	}
	if eV <= ah {
		goto l
	}
	jv = *(*int32)(unsafe.Add(a, uint32(p)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(jv+ah<<2)))
	eW = *(*int32)(unsafe.Add(a, uint32(c1)))
	if eW < 1073741824 {
		eY = eW
		c3 = c1
		goto aC
	}
	c4 = c1
aD:
	j = c4
	fL = ah + 1
b5:
	fM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	kd = m.G13
	if fM == kd {
		goto b6
	}
	ke = m.G14
	if fM != ke {
		goto b7
	}
	fN = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if fN != 2 {
		ax = fN
		goto aE
	}
	fO = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(fO)))
	fP = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < fP {
		fQ = fO
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = fP + 1
	kf = *(*int32)(unsafe.Add(a, uint32(j)+12))
	fQ = kf
b8:
	dd = *(*int32)(unsafe.Add(a, uint32(fQ)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(dd)))
	if fR <= 1073741823 {
		dg = dd
		fX = bW
		fY = fR
		goto aF
	}
	ay = dd
	az = bW
aG:
	fZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fZ {
		K = ay
		q = az
		goto m
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = f0
	if f0 == 0 {
		f6 = ay
		f7 = az
		f8 = j
		goto aH
	}
	K = ay
	q = az
m:
	if y == 0 {
		goto S
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < f9 {
		goto S
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ga
	if ga != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
S:
	if x == 0 {
		goto T
	}
	gb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gb {
		goto T
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gc
	if gc != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
T:
	kq = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[553])))
	kr = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(kr)+72))
	if ge == 0 {
		goto b9
	}
	ks = m.T0[ge].(func(*base.Module, int32, int32) int32)(m, q, gd)
	a = m.M
	bY = ks
ca:
	gf = 0
	if bY != 0 {
		goto cb
	}
	gg = 0
cc:
	gh = 0
	aB = gh
	aC = gg
	aD = gh
	aE = q
	aF = 2820
	aG = gf
	aH = K
aI:
	gv = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gv {
		aj = aB
		ak = aC
		al = aD
		am = aF
		an = aG
		ao = aH
		goto U
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gw
	if gw != 0 {
		aj = aB
		ak = aC
		al = aD
		am = aF
		an = aG
		ao = aH
		goto U
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	aj = aB
	ak = aC
	al = aD
	am = aF
	an = aG
	ao = aH
U:
	if ao == 0 {
		T = c
		U = f
		V = aj
		W = ak
		X = al
		Y = d
		Z = e
		aa = p
		ab = am
		ac = an
		goto b
	}
	gx = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gx {
		T = c
		U = f
		V = aj
		W = ak
		X = al
		Y = d
		Z = e
		aa = p
		ab = am
		ac = an
		goto b
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gy
	if gy != 0 {
		T = c
		U = f
		V = aj
		W = ak
		X = al
		Y = d
		Z = e
		aa = p
		ab = am
		ac = an
		goto b
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	T = c
	U = f
	V = aj
	W = ak
	X = al
	Y = d
	Z = e
	aa = p
	ab = am
	ac = an
	goto b
bZ:
	eQ = 2820
	cZ = 0
	bS = m.Env.PyObject_GetIter(m, w)
	a = m.M
	if bS == cZ {
		hM = c
		hN = cZ
		hO = f
		hP = d
		hQ = e
		hR = eQ
		goto ak
	}
	js = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(js)+112))
	if eR != 0 {
		c0 = eR
		p = bS
		eT = -1
		goto b1
	}
	eS = 0
	h0 = c
	h1 = cZ
	h2 = f
	h3 = eS
	h4 = eS
	h5 = d
	h6 = e
	h7 = bS
	h8 = eQ
	goto ai
V:
	gu = 2820
	if y == 0 {
		aj = b1
		ak = b2
		al = b3
		am = gu
		an = b4
		ao = x
		goto U
	}
	aB = b1
	aC = b2
	aD = b3
	aE = y
	aF = gu
	aG = b4
	aH = x
	goto aI
W:
	b1 = dl
	b2 = 0
	b3 = dm
	b4 = dn
	goto V
n:
	gt = 0
	b1 = gt
	b2 = j
	b3 = gt
	b4 = b0
	goto V
aJ:
	gp = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gp {
		goto aK
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gq
	if gq != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aK:
	dk = 0
	kw = Fn8926(m)
	a = m.M
	if kw == dk {
		goto cd
	}
	dl = R
	dm = 0
	dn = dk
	goto W
ce:
	gm = 0
	aB = gm
	aC = gm
	aD = L
	aE = q
	aF = 2819
	aG = gf
	aH = K
	goto aI
l:
	e1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < e1 {
		goto aL
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = e2
	if e2 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aL:
	if y == 0 {
		goto X
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < e3 {
		goto X
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = e4
	if e4 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
X:
	if x == 0 {
		goto Y
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e5 {
		goto Y
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e6
	if e6 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	e7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e7 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = e7 + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f
	jz = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[558])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e
	h = m.Env.PyObject_VectorcallMethod(m, jA, b+208, int32(-2147483646), int32(0))
	a = m.M
	e8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e8 {
		goto aM
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = e9
	if e9 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aM:
	if h != 0 {
		goto cg
	}
	bh = c
	bi = f
	bj = b
	bk = 0
	bl = d
	bm = e
	bn = 2822
	goto c
b3:
	eZ = m.T0[c0].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if eZ != 0 {
		j = eZ
		fL = ah
		goto b5
	}
	e0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e0 == 0 {
		goto l
	}
	jw = m.G25
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	jy = Fn8789(m, e0, jx)
	a = m.M
	if jy != 0 {
		goto ch
	}
	c5 = 0
	dl = c5
	dm = c5
	dn = c5
	goto W
aC:
	*(*int32)(unsafe.Add(a, uint32(c3))) = eY + 1
	c4 = c3
	goto aD
b4:
	if eV <= ah {
		goto l
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(p+16+ah<<2)))
	eX = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < eX {
		c4 = c2
		goto aD
	}
	eY = eX
	c3 = c2
	goto aC
ch:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
cg:
	fa = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jB = m.G13
	if fa == jB {
		goto ci
	}
	jC = m.G14
	if fa != jC {
		goto cj
	}
	fb = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fb != 2 {
		at = fb
		goto aN
	}
	fc = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(fc)))
	fd = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < fd {
		fe = fc
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = fd + 1
	jD = *(*int32)(unsafe.Add(a, uint32(h)+12))
	fe = jD
ck:
	c6 = *(*int32)(unsafe.Add(a, uint32(fe)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(c6)))
	if ff <= 1073741823 {
		fm = ff
		c9 = c6
		fn = bT
		goto aO
	}
	au = c6
	av = bT
aP:
	fo = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fo {
		g = au
		i = av
		goto o
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fp
	if fp == 0 {
		fv = h
		fw = au
		fx = av
		goto aQ
	}
	g = au
	i = av
o:
	l = m.Env.PyDict_New(m)
	a = m.M
	if l != 0 {
		goto cl
	}
	A = c
	B = f
	C = b
	D = 0
	E = g
	F = d
	G = e
	H = i
	I = 2824
	goto a
Z:
	hS = c
	hT = f
	hU = h
	hV = db
	hW = d
	hX = e
	hY = dc
	goto aj
aR:
	fH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fH {
		goto aS
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fI
	if fI != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aS:
	j9 = Fn8926(m)
	a = m.M
	if j9 != 0 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fG
	fJ = m.G1
	if ai != 0 {
		goto cn
	}
	fK = 27635
co:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fJ + fK
	ka = m.G9
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	kc = m.Env.PyErr_Format(m, kb, fJ+53039, b+128)
	a = m.M
cm:
	a7 = c
	a8 = f
	a9 = b
	ba = 0
	bb = d
	bc = e
	bd = ai
	be = 2822
	bf = 0
	goto af
aQ:
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
	g = fw
	i = fx
	goto o
cp:
	fq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fq {
		goto aT
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fr
	if fr != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aT:
	jL = *(*int32)(unsafe.Add(a, uint32(r)+4))
	da = *(*int32)(unsafe.Add(a, uint32(jL)+112))
	ai = m.T0[da].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if ai != 0 {
		goto cq
	}
	fG = 0
	goto aR
aU:
	db = 0
	dc = 2822
	goto Z
cj:
	r = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if r != 0 {
		goto cp
	}
	goto aU
aO:
	*(*int32)(unsafe.Add(a, uint32(c9))) = fm + 1
	au = c9
	av = fn
	goto aP
cr:
	bU = *(*int32)(unsafe.Add(a, uint32(h)+16))
	fk = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < fk {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = fk + 1
cs:
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	fl = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741824 <= fl {
		au = c8
		av = bU
		goto aP
	}
	fm = fl
	c9 = c8
	fn = bU
	goto aO
aN:
	if at < 3 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	jE = m.G1
	jF = m.G9
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	jH = m.Env.PyErr_Format(m, jG, jE+124945, b+96)
	a = m.M
	goto aU
ci:
	fg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fg == 2 {
		goto cr
	}
	at = fg
	goto aN
ct:
	c7 = 0
	fh = 2822
	if at < c7 {
		db = c7
		dc = fh
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = at
	fi = m.G1
	if at == 1 {
		goto cu
	}
	fj = 27635
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fi + fj
	jI = m.G9
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	jK = m.Env.PyErr_Format(m, jJ, fi+53039, b+112)
	a = m.M
	db = c7
	dc = fh
	goto Z
cu:
	fj = 125320
	goto cv
cq:
	aw = m.T0[da].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if aw == 0 {
		fG = 1
		goto aR
	}
	fs = 0
	jM = m.T0[da].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	jN = Fn8930(m, jM, 2)
	a = m.M
	if !(fs <= jN) {
		cn = c
		co = f
		cp = 0
		cq = r
		cr = aw
		cs = d
		ct = e
		cu = ai
		cv = 2822
		cw = fs
		goto ag
	}
	ft = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ft {
		g = aw
		i = ai
		goto o
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fu
	if fu != 0 {
		g = aw
		i = ai
		goto o
	}
	fv = r
	fw = aw
	fx = ai
	goto aQ
cl:
	jO = m.G18
	if g == jO {
		goto aV
	}
	jP = m.G17
	if g == jP {
		goto aV
	}
	jQ = m.G5
	if g != jQ {
		goto cw
	}
aV:
	jR = m.G18
	fz = base.B2i32(g == jR)
cx:
	if fz == 0 {
		goto aW
	}
	jS = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[559])))
	jU = m.Env.PyDict_SetItem(m, l, jT, g)
	a = m.M
	if 0 <= jU {
		goto aW
	}
	A = c
	B = f
	C = b
	D = l
	E = g
	F = d
	G = e
	H = i
	I = 2826
	goto a
cw:
	fy = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= fy {
		fz = fy
		goto cx
	}
	A = c
	B = f
	C = b
	D = l
	E = g
	F = d
	G = e
	H = i
	I = 2825
	goto a
aW:
	jV = m.G18
	if P == jV {
		goto aX
	}
	jW = m.G17
	if P == jW {
		goto aX
	}
	jX = m.G5
	if P != jX {
		goto cy
	}
aX:
	jY = m.G18
	fB = base.B2i32(P == jY)
cz:
	if fB == 0 {
		goto aY
	}
	jZ = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[560])))
	j1 = m.Env.PyDict_SetItem(m, l, j0, P)
	a = m.M
	if 0 <= j1 {
		goto aY
	}
	A = c
	B = f
	C = b
	D = l
	E = g
	F = d
	G = e
	H = i
	I = 2828
	goto a
cy:
	fA = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	if 0 <= fA {
		fB = fA
		goto cz
	}
	A = c
	B = f
	C = b
	D = l
	E = g
	F = d
	G = e
	H = i
	I = 2827
	goto a
aY:
	j2 = m.G18
	if Q == j2 {
		goto aZ
	}
	j3 = m.G17
	if Q == j3 {
		goto aZ
	}
	j4 = m.G5
	if Q != j4 {
		goto cA
	}
aZ:
	j5 = m.G18
	fD = base.B2i32(Q == j5)
cB:
	if fD == 0 {
		goto a0
	}
	j6 = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[561])))
	j8 = m.Env.PyDict_SetItem(m, l, j7, Q)
	a = m.M
	if 0 <= j8 {
		goto a0
	}
	A = c
	B = f
	C = b
	D = l
	E = g
	F = d
	G = e
	H = i
	I = 2830
	goto a
cA:
	fC = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	if 0 <= fC {
		fD = fC
		goto cB
	}
	A = c
	B = f
	C = b
	D = l
	E = g
	F = d
	G = e
	H = i
	I = 2829
	goto a
a0:
	bV = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bV == 0 {
		A = c
		B = f
		C = b
		D = l
		E = g
		F = d
		G = e
		H = i
		I = 2832
		goto a
	}
	fE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fE {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = fE + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(bV)+16)) = i
	fF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fF {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = fF + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(bV)+20)) = l
	bo = c
	bp = f
	bq = bV
	u = b
	br = l
	bs = g
	bt = d
	bu = e
	bv = i
	goto ae
cn:
	fK = 125320
	goto co
aH:
	m.Env.X_Py_Dealloc(m, f8)
	a = m.M
	K = f6
	q = f7
	goto m
b7:
	s = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if s != 0 {
		goto cE
	}
	b0 = 0
	goto n
aF:
	*(*int32)(unsafe.Add(a, uint32(dg))) = fY + 1
	ay = dg
	az = fX
	goto aG
cF:
	bX = *(*int32)(unsafe.Add(a, uint32(j)+16))
	fV = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < fV {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = fV + 1
cG:
	df = *(*int32)(unsafe.Add(a, uint32(j)+20))
	fW = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741824 <= fW {
		ay = df
		az = bX
		goto aG
	}
	dg = df
	fX = bX
	fY = fW
	goto aF
aE:
	if ax < 3 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	kg = m.G1
	kh = m.G9
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	kj = m.Env.PyErr_Format(m, ki, kg+124945, b+48)
	a = m.M
	b0 = 0
	goto n
b6:
	fS = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if fS == 2 {
		goto cF
	}
	ax = fS
	goto aE
cH:
	de = 0
	if ax < de {
		b0 = de
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	fT = m.G1
	if ax == 1 {
		goto cI
	}
	fU = 27635
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fT + fU
	kk = m.G9
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	km = m.Env.PyErr_Format(m, kl, fT+53039, b+64)
	a = m.M
	b0 = de
	goto n
cI:
	fU = 125320
	goto cJ
cE:
	f1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < f1 {
		goto a1
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = f2
	if f2 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
a1:
	kn = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(kn)+112))
	R = m.T0[dh].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if R == 0 {
		gn = 0
		goto aJ
	}
	aA = m.T0[dh].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if aA == 0 {
		gn = 1
		goto aJ
	}
	f3 = 0
	ko = m.T0[dh].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	kp = Fn8930(m, ko, 2)
	a = m.M
	if !(f3 <= kp) {
		b1 = R
		b2 = f3
		b3 = aA
		b4 = s
		goto V
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < f4 {
		K = aA
		q = R
		goto m
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = f5
	if f5 != 0 {
		K = aA
		q = R
		goto m
	}
	f6 = aA
	f7 = R
	f8 = s
	goto aH
b9:
	kt = m.Env.PyObject_GetAttr(m, q, gd)
	a = m.M
	bY = kt
	goto ca
cK:
	gi = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gi {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = gi + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = q
	gj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gj {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = gj + 1
cM:
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = bY
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = K
	ku = *(*int32)(unsafe.Add(a, uint32(f)+16))
	di = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ku <= di {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = di + 1
	kv = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(kv+di<<2))) = L
	bZ = 0
aa:
	if bZ == 0 {
		x = K
		y = q
		ah = fL
		goto b2
	}
	goto ce
cb:
	L = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if L != 0 {
		goto cK
	}
	gg = bY
	goto cc
cN:
	dj = m.Env.PyList_Append(m, f, L)
	a = m.M
	gk = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gk {
		bZ = dj
		goto aa
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gl
	if gl != 0 {
		bZ = dj
		goto aa
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	bZ = dj
	goto aa
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gn
	gr = m.G1
	if R != 0 {
		goto cO
	}
	gs = 27635
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gr + gs
	kx = m.G9
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	kz = m.Env.PyErr_Format(m, ky, gr+53039, b+80)
	a = m.M
	dl = R
	dm = 0
	dn = dk
	goto W
cO:
	gs = 125320
	goto cP
ar:
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
	n = gV
	N = gX
	goto j
bd:
	gP = 2814
	t = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if t != 0 {
		goto cQ
	}
	b9 = gP
	ca = 0
	goto k
ap:
	*(*int32)(unsafe.Add(a, uint32(dr))) = gM + 1
	aK = gL
	aL = dr
	goto aq
cR:
	b6 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	gJ = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < gJ {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = gJ + 1
cS:
	dq = *(*int32)(unsafe.Add(a, uint32(k)+20))
	gK = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741824 <= gK {
		aK = b6
		aL = dq
		goto aq
	}
	gL = b6
	gM = gK
	dr = dq
	goto ap
ao:
	if aJ < 3 {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	kD = m.G1
	kE = m.G9
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	kG = m.Env.PyErr_Format(m, kF, kD+124945, b)
	a = m.M
	b9 = 2814
	ca = 0
	goto k
bc:
	gF = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if gF == 2 {
		goto cR
	}
	aJ = gF
	goto ao
cT:
	dp = 0
	gG = 2814
	if aJ < dp {
		b9 = gG
		ca = dp
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aJ
	gH = m.G1
	if aJ == 1 {
		goto cU
	}
	gI = 27635
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gH + gI
	kH = m.G9
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	kJ = m.Env.PyErr_Format(m, kI, gH+53039, b+16)
	a = m.M
	b9 = gG
	ca = dp
	goto k
cU:
	gI = 125320
	goto cV
cQ:
	gQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gQ {
		goto a2
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gR
	if gR != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a2:
	kK = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(kK)+112))
	as = m.T0[ds].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if as == 0 {
		hx = 0
		goto aw
	}
	aM = m.T0[ds].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if aM == 0 {
		hx = 1
		goto aw
	}
	gS = 0
	kL = m.T0[ds].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	kM = Fn8930(m, kL, 2)
	a = m.M
	if !(gS <= kM) {
		hD = t
		hE = aM
		hF = gS
		goto av
	}
	gT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gT {
		n = as
		N = aM
		goto j
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gU
	if gU != 0 {
		n = as
		N = aM
		goto j
	}
	gV = as
	gW = t
	gX = aM
	goto ar
bf:
	kQ = m.Env.PyObject_GetAttr(m, n, g2)
	a = m.M
	S = kQ
	goto bg
a3:
	goto bM
bh:
	g7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g7 == 0 {
		goto cW
	}
	kT = m.G22
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	kV = m.Env.PyErr_GivenExceptionMatches(m, g7, kU)
	a = m.M
	if kV == 0 {
		goto a3
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cW:
	g8 = Fn8768(m, du)
	a = m.M
	if g8 == 0 {
		goto a3
	}
	O = g8
	goto as
bi:
	kZ = m.Env.PyObject_GetAttr(m, O, g9)
	a = m.M
	ap = kZ
	goto bj
bk:
	hb = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hb {
		goto a4
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hc
	if hc != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a4:
	hd = m.Env.PyObject_IsInstance(m, S, ap)
	a = m.M
	if hd == -1 {
		he = 0
		dx = ap
		dy = S
		dz = he
		dA = he
		dB = dt
		goto at
	}
	hf = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hf {
		goto a5
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hg
	if hg != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a5:
	hh = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hh {
		goto a6
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hi
	if hi != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
a6:
	if hd == 0 {
		c = N
		d = n
		J = aI
		goto h
	}
	k0 = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[553])))
	k1 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(k1)+72))
	if hk == 0 {
		goto cX
	}
	k2 = m.T0[hk].(func(*base.Module, int32, int32) int32)(m, n, hj)
	a = m.M
	z = k2
cY:
	hl = 2816
	if z == 0 {
		dw = hl
		goto P
	}
	hm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hm {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = hm + 1
cZ:
	hn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = hn
	k4 = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[562])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = z
	b7 = m.Env.PyObject_VectorcallMethod(m, k5, b+208, int32(-2147483647), hn)
	a = m.M
	ho = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ho {
		goto ab
	}
	dv = ho + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dv
	if dv != 0 {
		hq = dv
		goto c0
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	hp = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hp {
		goto ab
	}
	hq = hp
c0:
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hr
	if hr != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ab:
	if b7 == 0 {
		dw = hl
		goto P
	}
	hs = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < hs {
		c = N
		d = n
		J = aI
		goto h
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = ht
	if ht != 0 {
		c = N
		d = n
		J = aI
		goto h
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
	c = N
	d = n
	J = aI
	goto h
cX:
	k3 = m.Env.PyObject_GetAttr(m, n, hj)
	a = m.M
	z = k3
	goto cY
bK:
	hB = 125320
	goto bL
}
func Fn9138(m *base.Module) int32 {
	a := m.M
	var ce, b, aM, c, j, cf, cg, ch, ci, cj, ck, cl, aN, k, cm, cn int32
	var co, cp, cq, cr, cs, aO, Z, ct, cu, cv, cw, aP, x, cx, cy, cz int32
	var cA, cB, cC, aQ, i, cD, cE, cF, cG, cH, cI, cJ, aR, G, cK, cL int32
	var cM, cN, cO, aS, aa, cP, cQ, cR, cS, aT, ab, cT, cU, cV, cW, aU int32
	var ac, cX, cY, cZ, c0, aV, ad, c1, c2, c3, c4, aW, ae, c5, c6, c7 int32
	var c8, aX, af, c9, da, db, dc, aY, ag, dd, de, df, dg, aZ, ah, dh int32
	var di, dj, dk, a0, ai, dl, dm, dn, do, a1, aj, dp, dq, dr, ds, a2 int32
	var ak, dt, du, dv, dw, a3, al, dx, dy, dz, dA, a4, am, dB, dC, dD int32
	var dE, a5, an, dF, dG, dH, dI, a6, H, dJ, dK, dL, dM, dN, a7, I int32
	var dO, dP, dQ, dR, dS, a8, J, dT, dU, dV, dW, dX, a9, K, dY, dZ int32
	var d0, d1, d2, ba, L, d3, d4, d5, d6, d7, bb, N, d8, d9, ea, eb int32
	var ec, bc, ao, ed, ee, ef, eg, bd, ap, eh, ei, ej, ek, be, g, el int32
	var em, en, eo, ep, eq, er, es, et, eu, ev, ew, bf, y, ex, ey, ez int32
	var eA, eB, eC, bg, l, eD, eE, eF, bh, eG, eH, eI, bi, n, eJ, eK int32
	var eL, eM, eN, eO, eP, bj, O, eQ, eR, eS, eT, eU, bk, aq, eV, eW int32
	var eX, eY, bl, ar, eZ, e0, e1, e2, bm, as, e3, e4, e5, e6, bn, at int32
	var e7, e8, e9, fa, bo, au, fb, fc, fd, fe, bp, av, ff, fg, fh, fi int32
	var bq, aw, fj, fk, fl, fm, br, ax, fn, fo, fp, fq, bs, ay, fr, fs int32
	var ft, fu, bt, az, fv, fw, fx, fy, bu, P, fz, fA, fB, fC, fD, bv int32
	var Q, fE, fF, fG, fH, fI, bw, aA, fJ, fK, fL, fM, bx, aB, fN, fO int32
	var fP, fQ, by, d, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2 int32
	var f3, bz, e, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg int32
	var bA, f, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, bB int32
	var z, gv, gw, gx, gy, gz, gA, bC, o, gB, gC, gD, bD, gE, gF, gG int32
	var bE, p, gH, gI, gJ, gK, gL, gM, gN, bF, aC, gO, gP, gQ, gR, bG int32
	var aD, gS, gT, gU, gV, bH, aE, gW, gX, gY, gZ, bI, aF, g0, g1, g2 int32
	var g3, bJ, aG, g4, g5, g6, g7, bK, aH, g8, g9, ha, hb, bL, A, hc int32
	var hd, he, hf, hg, hh, bM, q, hi, hj, hk, hl, hm, hn, ho, bN, R int32
	var hp, hq, hr, hs, ht, bO, B, hu, hv, hw, hx, hy, hz, bP, S, hA int32
	var hB, hC, hD, hE, bQ, r, hF, hG, hH, hI, hJ, hK, hL, bR, C, hM int32
	var hN, hO, hP, hQ, hR, bS, s, hS, hT, hU, hV, hW, hX, hY, bT, aI int32
	var hZ, h0, h1, h2, bU, T, h3, h4, h5, h6, h7, bV, t, h8, h9, ia int32
	var ib, ic, id, ie, bW, D, ig, ih, ii, ij, ik, il, bX, U, im, in int32
	var io, ip, iq, bY, V, ir, is, it, iu, iv, bZ, u, iw, ix, iy, iz int32
	var iA, iB, iC, b0, E, iD, iE, iF, iG, iH, iI, b1, W, iJ, iK, iL int32
	var iM, iN, b2, X, iO, iP, iQ, iR, iS, b3, v, iT, iU, iV, iW, iX int32
	var iY, iZ, b4, F, i0, i1, i2, i3, i4, i5, b5, Y, i6, i7, i8, i9 int32
	var ja, b6, w, jb, jc, jd, je, jf, jg, jh, b7, h, ji, jj, jk, jl int32
	var jm, jn, jo, jp, jq, jr, js, b8, b9, ca, aK, cb, aL, cc, cd, aJ int32
	var jt, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG, jH, jI int64
	var jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY int64
	var jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, ka, kb, kc, kd, ke int64
	var kf, kg, kh, ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, ku int64
	var kv, kw, kx, ky, kz, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK int64
	var kL, kM, kN, kO int64
	ce = m.G0
	b = ce - 704
	m.G0 = b
	aM = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		aJ = aM
		goto b
	}
	j = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[563])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[564])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[565])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[566])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = ci
	jt = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[567])))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = jt
	cj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[568])))
	ck = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[569])))
	cl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[570])))
	aN = Fn9156(m, b+648, b+656, cj, ck, cl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[571]))) = aN
	if aN == 0 {
		goto a
	}
	k = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[563])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[564])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[565])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[566])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = cp
	ju = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[572])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ju
	cq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[568])))
	cr = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[569])))
	cs = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[570])))
	aO = Fn9156(m, b+640, b+656, cq, cr, cs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[573]))) = aO
	if aO == 0 {
		goto a
	}
	Z = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[574])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = ct
	jv = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[575])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = jv
	cu = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[568])))
	cv = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[576])))
	cw = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[577])))
	aP = Fn9156(m, b+632, b+656, cu, cv, cw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[578]))) = aP
	if aP == 0 {
		goto a
	}
	x = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[574])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[579])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[580])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = cz
	jw = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[581])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = jw
	cA = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[568])))
	cB = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[582])))
	cC = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[583])))
	aQ = Fn9156(m, b+624, b+656, cA, cB, cC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[584]))) = aQ
	if aQ == 0 {
		goto a
	}
	i = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[574])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[585])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[586])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = cF
	jx = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[587])))
	*(*int64)(unsafe.Add(a, uint32(b)+668)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[588])))
	*(*int64)(unsafe.Add(a, uint32(b)+676)) = jy
	cG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[589])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = cG
	jz = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[590])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = jz
	cH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[568])))
	cI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[591])))
	cJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[592])))
	aR = Fn9156(m, b+616, b+656, cH, cI, cJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[593]))) = aR
	if aR == 0 {
		goto a
	}
	G = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[574])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[594])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = cL
	jA = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[595])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = jA
	cM = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[568])))
	cN = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[596])))
	cO = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[597])))
	aS = Fn9156(m, b+608, b+656, cM, cN, cO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[598]))) = aS
	if aS == 0 {
		goto a
	}
	aa = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[574])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = cP
	jB = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[599])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = jB
	cQ = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[568])))
	cR = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[600])))
	cS = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[601])))
	aT = Fn9156(m, b+600, b+656, cQ, cR, cS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[602]))) = aT
	if aT == 0 {
		goto a
	}
	ab = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[574])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = cT
	jC = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[603])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = jC
	cU = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[568])))
	cV = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[604])))
	cW = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[605])))
	aU = Fn9156(m, b+592, b+656, cU, cV, cW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[606]))) = aU
	if aU == 0 {
		goto a
	}
	ac = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[574])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = cX
	jD = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[607])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = jD
	cY = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[568])))
	cZ = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[608])))
	c0 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[605])))
	aV = Fn9156(m, b+584, b+656, cY, cZ, c0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[609]))) = aV
	if aV == 0 {
		goto a
	}
	ad = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[574])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = c1
	jE = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[610])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = jE
	c2 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[568])))
	c3 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[611])))
	c4 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[612])))
	aW = Fn9156(m, b+576, b+656, c2, c3, c4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[613]))) = aW
	if aW == 0 {
		goto a
	}
	ae = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[574])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = c5
	jF = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[614])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = jF
	c6 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[568])))
	c7 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[615])))
	c8 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[616])))
	aX = Fn9156(m, b+568, b+656, c6, c7, c8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[617]))) = aX
	if aX == 0 {
		goto a
	}
	af = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[574])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = c9
	jG = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[618])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = jG
	da = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[568])))
	db = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[619])))
	dc = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[620])))
	aY = Fn9156(m, b+560, b+656, da, db, dc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[621]))) = aY
	if aY == 0 {
		goto a
	}
	ag = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[574])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = dd
	jH = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[622])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = jH
	de = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[568])))
	df = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[623])))
	dg = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[620])))
	aZ = Fn9156(m, b+552, b+656, de, df, dg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[624]))) = aZ
	if aZ == 0 {
		goto a
	}
	ah = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[574])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = dh
	jI = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[625])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = jI
	di = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[568])))
	dj = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[626])))
	dk = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[627])))
	a0 = Fn9156(m, b+544, b+656, di, dj, dk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[628]))) = a0
	if a0 == 0 {
		goto a
	}
	ai = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[574])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = dl
	jJ = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[629])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = jJ
	dm = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[568])))
	dn = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[630])))
	do = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[631])))
	a1 = Fn9156(m, b+536, b+656, dm, dn, do, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[632]))) = a1
	if a1 == 0 {
		goto a
	}
	aj = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[574])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = dp
	jK = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[633])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = jK
	dq = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[568])))
	dr = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[634])))
	ds = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[605])))
	a2 = Fn9156(m, b+528, b+656, dq, dr, ds, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[635]))) = a2
	if a2 == 0 {
		goto a
	}
	ak = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[574])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = dt
	jL = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[636])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = jL
	du = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[568])))
	dv = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[637])))
	dw = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[638])))
	a3 = Fn9156(m, b+520, b+656, du, dv, dw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[639]))) = a3
	if a3 == 0 {
		goto a
	}
	al = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[574])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = dx
	jM = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[640])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = jM
	dy = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[568])))
	dz = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[641])))
	dA = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[642])))
	a4 = Fn9156(m, b+512, b+656, dy, dz, dA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[643]))) = a4
	if a4 == 0 {
		goto a
	}
	am = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[574])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = dB
	jN = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[644])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = jN
	dC = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[568])))
	dD = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[645])))
	dE = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[646])))
	a5 = Fn9156(m, b+504, b+656, dC, dD, dE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[647]))) = a5
	if a5 == 0 {
		goto a
	}
	an = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[574])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = dF
	jO = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[648])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = jO
	dG = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[568])))
	dH = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[649])))
	dI = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[650])))
	a6 = Fn9156(m, b+496, b+656, dG, dH, dI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[651]))) = a6
	if a6 == 0 {
		goto a
	}
	H = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[574])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[652])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = dK
	jP = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[653])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = jP
	dL = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[568])))
	dM = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[654])))
	dN = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[655])))
	a7 = Fn9156(m, b+488, b+656, dL, dM, dN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[656]))) = a7
	if a7 == 0 {
		goto a
	}
	I = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[574])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[657])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = dP
	jQ = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[658])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = jQ
	dQ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[568])))
	dR = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[659])))
	dS = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[660])))
	a8 = Fn9156(m, b+480, b+656, dQ, dR, dS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[661]))) = a8
	if a8 == 0 {
		goto a
	}
	J = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[574])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[657])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = dU
	jR = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[662])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = jR
	dV = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[568])))
	dW = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[663])))
	dX = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[664])))
	a9 = Fn9156(m, b+472, b+656, dV, dW, dX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[665]))) = a9
	if a9 == 0 {
		goto a
	}
	K = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[574])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[657])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = dZ
	jS = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[666])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = jS
	d0 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[568])))
	d1 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[667])))
	d2 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[664])))
	ba = Fn9156(m, b+464, b+656, d0, d1, d2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[668]))) = ba
	if ba == 0 {
		goto a
	}
	L = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[574])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[657])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = d4
	jT = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[669])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = jT
	d5 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[568])))
	d6 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[670])))
	d7 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[660])))
	bb = Fn9156(m, b+456, b+656, d5, d6, d7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[671]))) = bb
	if bb == 0 {
		goto a
	}
	N = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[574])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[657])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = d9
	jU = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[672])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = jU
	ea = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[568])))
	eb = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[673])))
	ec = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[660])))
	bc = Fn9156(m, b+448, b+656, ea, eb, ec, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[674]))) = bc
	if bc == 0 {
		goto a
	}
	ao = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[574])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = ed
	jV = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[675])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = jV
	ee = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[568])))
	ef = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[576])))
	eg = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[676])))
	bd = Fn9156(m, b+440, b+656, ee, ef, eg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[677]))) = bd
	if bd == 0 {
		goto a
	}
	ap = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[574])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = eh
	jW = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[678])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = jW
	ei = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[568])))
	ej = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[679])))
	ek = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[680])))
	be = Fn9156(m, b+432, b+656, ei, ej, ek, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[681]))) = be
	if be == 0 {
		goto a
	}
	g = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[682])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = el
	em = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[600])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = em
	en = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[604])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[608])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[611])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[619])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[623])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = er
	es = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[626])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = es
	et = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[634])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = et
	jX = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[683])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = jX
	eu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[568])))
	ev = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[684])))
	ew = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[685])))
	bf = Fn9156(m, b+424, b+656, eu, ev, ew, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[686]))) = bf
	if bf == 0 {
		goto a
	}
	y = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[682])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[594])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[687])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = ez
	jY = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[688])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = jY
	eA = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[568])))
	eB = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[689])))
	eC = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[690])))
	bg = Fn9156(m, b+416, b+656, eA, eB, eC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[691]))) = bg
	if bg == 0 {
		goto a
	}
	l = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[682])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[585])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[586])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = eF
	bh = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[569])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = bh
	jZ = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[692])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = jZ
	eG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[568])))
	eH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[591])))
	eI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[693])))
	bi = Fn9156(m, b+408, b+656, eG, eH, eI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[694]))) = bi
	if bi == 0 {
		goto a
	}
	n = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[682])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[695])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[586])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[696])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = eM
	j0 = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[697])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = j0
	eN = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[568])))
	eO = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[698])))
	eP = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[699])))
	bj = Fn9156(m, b+400, b+656, eN, eO, eP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[700]))) = bj
	if bj == 0 {
		goto a
	}
	O = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[574])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[594])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = eR
	j1 = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[701])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j1
	eS = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[568])))
	eT = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[596])))
	eU = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[702])))
	bk = Fn9156(m, b+392, b+656, eS, eT, eU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[703]))) = bk
	if bk == 0 {
		goto a
	}
	aq = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[574])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = eV
	j2 = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[704])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = j2
	eW = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[568])))
	eX = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[600])))
	eY = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[601])))
	bl = Fn9156(m, b+384, b+656, eW, eX, eY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[705]))) = bl
	if bl == 0 {
		goto a
	}
	ar = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[574])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = eZ
	j3 = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[706])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = j3
	e0 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[568])))
	e1 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[623])))
	e2 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[620])))
	bm = Fn9156(m, b+376, b+656, e0, e1, e2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[707]))) = bm
	if bm == 0 {
		goto a
	}
	as = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[574])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = e3
	j4 = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[708])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = j4
	e4 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[568])))
	e5 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[626])))
	e6 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[627])))
	bn = Fn9156(m, b+368, b+656, e4, e5, e6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[709]))) = bn
	if bn == 0 {
		goto a
	}
	at = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[574])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = e7
	j5 = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[710])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j5
	e8 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[568])))
	e9 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[630])))
	fa = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[631])))
	bo = Fn9156(m, b+360, b+656, e8, e9, fa, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[711]))) = bo
	if bo == 0 {
		goto a
	}
	au = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[574])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = fb
	j6 = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[712])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = j6
	fc = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[568])))
	fd = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[634])))
	fe = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[605])))
	bp = Fn9156(m, b+352, b+656, fc, fd, fe, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[713]))) = bp
	if bp == 0 {
		goto a
	}
	av = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[574])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = ff
	j7 = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[714])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = j7
	fg = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[568])))
	fh = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[715])))
	fi = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[716])))
	bq = Fn9156(m, b+344, b+656, fg, fh, fi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[717]))) = bq
	if bq == 0 {
		goto a
	}
	aw = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[574])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = fj
	j8 = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[718])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = j8
	fk = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[568])))
	fl = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[641])))
	fm = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[642])))
	br = Fn9156(m, b+336, b+656, fk, fl, fm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[719]))) = br
	if br == 0 {
		goto a
	}
	ax = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[574])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = fn
	j9 = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[720])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = j9
	fo = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[568])))
	fp = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[637])))
	fq = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[721])))
	bs = Fn9156(m, b+328, b+656, fo, fp, fq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[722]))) = bs
	if bs == 0 {
		goto a
	}
	ay = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[574])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = fr
	ka = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[723])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ka
	fs = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[568])))
	ft = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[645])))
	fu = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[646])))
	bt = Fn9156(m, b+320, b+656, fs, ft, fu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[724]))) = bt
	if bt == 0 {
		goto a
	}
	az = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[574])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = fv
	kb = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[725])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = kb
	fw = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[568])))
	fx = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[649])))
	fy = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[650])))
	bu = Fn9156(m, b+312, b+656, fw, fx, fy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[726]))) = bu
	if bu == 0 {
		goto a
	}
	P = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[574])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[652])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = fA
	kc = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[727])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = kc
	fB = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[568])))
	fC = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[654])))
	fD = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[655])))
	bv = Fn9156(m, b+304, b+656, fB, fC, fD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[728]))) = bv
	if bv == 0 {
		goto a
	}
	Q = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[574])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[657])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = fF
	kd = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[729])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = kd
	fG = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[568])))
	fH = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[659])))
	fI = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[660])))
	bw = Fn9156(m, b+296, b+656, fG, fH, fI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[730]))) = bw
	if bw == 0 {
		goto a
	}
	aA = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[574])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = fJ
	ke = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[731])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ke
	fK = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[568])))
	fL = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[576])))
	fM = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[676])))
	bx = Fn9156(m, b+288, b+656, fK, fL, fM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[732]))) = bx
	if bx == 0 {
		goto a
	}
	aB = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[574])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = fN
	kf = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[733])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = kf
	fO = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[568])))
	fP = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[679])))
	fQ = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[680])))
	by = Fn9156(m, b+280, b+656, fO, fP, fQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[734]))) = by
	if by == 0 {
		goto a
	}
	d = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[682])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[600])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[715])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[604])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[608])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[611])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[619])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[623])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[626])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[634])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = f0
	kg = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[735])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = kg
	f1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[568])))
	f2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[684])))
	f3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[736])))
	bz = Fn9156(m, b+272, b+656, f1, f2, f3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[737]))) = bz
	if bz == 0 {
		goto a
	}
	e = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[682])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[600])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[715])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[611])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[604])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[608])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[619])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[623])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[626])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[634])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = gd
	kh = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[738])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = kh
	ge = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[568])))
	gf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[684])))
	gg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[739])))
	bA = Fn9156(m, b+264, b+656, ge, gf, gg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[740]))) = bA
	if bA == 0 {
		goto a
	}
	f = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[682])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[600])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[715])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[604])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[608])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[611])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[619])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[623])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[626])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[634])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = gr
	ki = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[741])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ki
	gs = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[568])))
	gt = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[684])))
	gu = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[742])))
	bB = Fn9156(m, b+256, b+656, gs, gt, gu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[743]))) = bB
	if bB == 0 {
		goto a
	}
	z = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[682])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[594])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[687])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = gx
	kj = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[744])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = kj
	gy = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[568])))
	gz = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[689])))
	gA = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[690])))
	bC = Fn9156(m, b+248, b+656, gy, gz, gA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[745]))) = bC
	if bC == 0 {
		goto a
	}
	o = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[682])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[585])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[586])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = gD
	bD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[569])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = bD
	kk = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[746])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = kk
	gE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[568])))
	gF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[591])))
	gG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[747])))
	bE = Fn9156(m, b+240, b+656, gE, gF, gG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[748]))) = bE
	if bE == 0 {
		goto a
	}
	p = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[682])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[695])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[586])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[696])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = gK
	kl = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[749])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = kl
	gL = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[568])))
	gM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[698])))
	gN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[699])))
	bF = Fn9156(m, b+232, b+656, gL, gM, gN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[750]))) = bF
	if bF == 0 {
		goto a
	}
	aC = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[682])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = gO
	km = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[751])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = km
	gP = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[568])))
	gQ = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[752])))
	gR = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[753])))
	bG = Fn9156(m, b+224, b+656, gP, gQ, gR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[754]))) = bG
	if bG == 0 {
		goto a
	}
	aD = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[574])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = gS
	kn = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[755])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = kn
	gT = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[568])))
	gU = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[611])))
	gV = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[756])))
	bH = Fn9156(m, b+216, b+656, gT, gU, gV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[757]))) = bH
	if bH == 0 {
		goto a
	}
	aE = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[574])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = gW
	ko = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[758])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ko
	gX = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[568])))
	gY = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[611])))
	gZ = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[756])))
	bI = Fn9156(m, b+208, b+656, gX, gY, gZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[759]))) = bI
	if bI == 0 {
		goto a
	}
	aF = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[574])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = g0
	kp = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[760])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = kp
	g1 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[568])))
	g2 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[611])))
	g3 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[756])))
	bJ = Fn9156(m, b+200, b+656, g1, g2, g3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[761]))) = bJ
	if bJ == 0 {
		goto a
	}
	aG = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[574])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = g4
	kq = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[762])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = kq
	g5 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[568])))
	g6 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[611])))
	g7 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[756])))
	bK = Fn9156(m, b+192, b+656, g5, g6, g7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[763]))) = bK
	if bK == 0 {
		goto a
	}
	aH = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[764])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = g8
	kr = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[765])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = kr
	g9 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[568])))
	ha = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[766])))
	hb = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[767])))
	bL = Fn9156(m, b+184, b+656, g9, ha, hb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[768]))) = bL
	if bL == 0 {
		goto a
	}
	A = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[682])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[769])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[770])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = he
	ks = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[771])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ks
	hf = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[568])))
	hg = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[591])))
	hh = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[772])))
	bM = Fn9156(m, b+176, b+656, hf, hg, hh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[773]))) = bM
	if bM == 0 {
		goto a
	}
	q = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[682])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[695])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[586])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[774])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = hl
	kt = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[775])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = kt
	hm = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[568])))
	hn = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[698])))
	ho = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[776])))
	bN = Fn9156(m, b+168, b+656, hm, hn, ho, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[777]))) = bN
	if bN == 0 {
		goto a
	}
	R = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[682])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[778])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = hq
	ku = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[779])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ku
	hr = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[568])))
	hs = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[780])))
	ht = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[781])))
	bO = Fn9156(m, b+160, b+656, hr, hs, ht, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[782]))) = bO
	if bO == 0 {
		goto a
	}
	B = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[574])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[783])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[784])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = hw
	kv = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[785])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = kv
	hx = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[568])))
	hy = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[596])))
	hz = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[786])))
	bP = Fn9156(m, b+152, b+656, hx, hy, hz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[787]))) = bP
	if bP == 0 {
		goto a
	}
	S = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[574])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[657])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = hB
	kw = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[788])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = kw
	hC = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[568])))
	hD = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[659])))
	hE = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[789])))
	bQ = Fn9156(m, b+144, b+656, hC, hD, hE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[790]))) = bQ
	if bQ == 0 {
		goto a
	}
	r = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[682])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[695])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[586])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[774])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = hI
	kx = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[791])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = kx
	hJ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[568])))
	hK = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[698])))
	hL = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[792])))
	bR = Fn9156(m, b+136, b+656, hJ, hK, hL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[793]))) = bR
	if bR == 0 {
		goto a
	}
	C = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[682])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[769])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[770])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = hO
	ky = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[794])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ky
	hP = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[568])))
	hQ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[591])))
	hR = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[795])))
	bS = Fn9156(m, b+128, b+656, hP, hQ, hR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[796]))) = bS
	if bS == 0 {
		goto a
	}
	s = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[682])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[778])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[783])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = hU
	hV = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[784])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = hV
	kz = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[797])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = kz
	hW = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[568])))
	hX = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[780])))
	hY = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[798])))
	bT = Fn9156(m, b+120, b+656, hW, hX, hY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[799]))) = bT
	if bT == 0 {
		goto a
	}
	aI = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[574])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = hZ
	kA = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[800])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kA
	h0 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[568])))
	h1 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[645])))
	h2 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[801])))
	bU = Fn9156(m, b+112, b+656, h0, h1, h2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[802]))) = bU
	if bU == 0 {
		goto a
	}
	T = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[682])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[580])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = h4
	kB = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[803])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = kB
	h5 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[568])))
	h6 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[804])))
	h7 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[805])))
	bV = Fn9156(m, b+104, b+656, h5, h6, h7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[806]))) = bV
	if bV == 0 {
		goto a
	}
	t = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[682])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[695])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[586])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[774])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = ib
	kC = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[807])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kC
	ic = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[568])))
	id = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[698])))
	ie = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[808])))
	bW = Fn9156(m, b+96, b+656, ic, id, ie, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[809]))) = bW
	if bW == 0 {
		goto a
	}
	D = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[682])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[769])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[770])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = ii
	kD = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[810])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kD
	ij = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[568])))
	ik = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[591])))
	il = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[811])))
	bX = Fn9156(m, b+88, b+656, ij, ik, il, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[812]))) = bX
	if bX == 0 {
		goto a
	}
	U = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[682])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = im
	in = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[778])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = in
	kE = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[813])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kE
	io = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[568])))
	ip = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[780])))
	iq = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[814])))
	bY = Fn9156(m, b+80, b+656, io, ip, iq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[815]))) = bY
	if bY == 0 {
		goto a
	}
	V = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[682])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = ir
	is = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[580])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = is
	kF = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[816])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = kF
	it = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[568])))
	iu = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[804])))
	iv = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[817])))
	bZ = Fn9156(m, b+72, b+656, it, iu, iv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[818]))) = bZ
	if bZ == 0 {
		goto a
	}
	u = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[682])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[695])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = ix
	iy = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[586])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = iy
	iz = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[774])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = iz
	kG = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[819])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kG
	iA = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[568])))
	iB = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[698])))
	iC = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[808])))
	b0 = Fn9156(m, b+64, b+656, iA, iB, iC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[820]))) = b0
	if b0 == 0 {
		goto a
	}
	E = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[682])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = iD
	iE = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[769])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[770])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = iF
	kH = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[821])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = kH
	iG = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[568])))
	iH = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[591])))
	iI = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[811])))
	b1 = Fn9156(m, b+56, b+656, iG, iH, iI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[822]))) = b1
	if b1 == 0 {
		goto a
	}
	W = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[682])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = iJ
	iK = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[778])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = iK
	kI = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[823])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = kI
	iL = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[568])))
	iM = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[780])))
	iN = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[824])))
	b2 = Fn9156(m, b+48, b+656, iL, iM, iN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[825]))) = b2
	if b2 == 0 {
		goto a
	}
	X = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[682])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = iO
	iP = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[580])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = iP
	kJ = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[826])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = kJ
	iQ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[568])))
	iR = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[804])))
	iS = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[827])))
	b3 = Fn9156(m, b+40, b+656, iQ, iR, iS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[828]))) = b3
	if b3 == 0 {
		goto a
	}
	v = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[682])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[695])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[586])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = iV
	iW = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[774])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = iW
	kK = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[829])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = kK
	iX = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[568])))
	iY = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[698])))
	iZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[808])))
	b4 = Fn9156(m, b+32, b+656, iX, iY, iZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[830]))) = b4
	if b4 == 0 {
		goto a
	}
	F = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[682])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[769])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[770])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = i2
	kL = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[831])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = kL
	i3 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[568])))
	i4 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[591])))
	i5 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[811])))
	b5 = Fn9156(m, b+24, b+656, i3, i4, i5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[832]))) = b5
	if b5 == 0 {
		goto a
	}
	Y = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[682])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[778])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = i7
	kM = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[833])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = kM
	i8 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[568])))
	i9 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[780])))
	ja = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[824])))
	b6 = Fn9156(m, b+16, b+656, i8, i9, ja, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[834]))) = b6
	if b6 == 0 {
		goto a
	}
	w = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[835])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = jb
	jc = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[836])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[837])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = jd
	je = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[838])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = je
	kN = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[839])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = kN
	jf = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[568])))
	jg = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[840])))
	jh = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[841])))
	b7 = Fn9156(m, b+8, b+656, jf, jg, jh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[842]))) = b7
	if b7 == 0 {
		goto a
	}
	h = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[580])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[843])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = jj
	jk = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[783])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = jk
	jl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[844])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = jl
	jm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[845])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = jm
	jn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[784])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = jn
	jo = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[846])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = jo
	jp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[764])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = jp
	jq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[568])))
	jr = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[847])))
	js = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[848])))
	kO = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[849])))
	*(*int64)(unsafe.Add(a, uint32(b))) = kO
	b8 = Fn9156(m, b, b+656, jq, jr, js, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[850]))) = b8
	if b8 == 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b9 {
		aJ = 0
		goto b
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ca
	aK = 0
	if ca == aK {
		cd = aK
		goto c
	}
	aJ = aK
b:
	m.G0 = b + 704
	return aJ
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aJ = cd
	goto b
a:
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cb {
		aJ = aM
		goto b
	}
	aL = -1
	cc = cb + aL
	*(*int32)(unsafe.Add(a, uint32(c))) = cc
	if cc != 0 {
		aJ = aL
		goto b
	}
	cd = aL
	goto c
}
