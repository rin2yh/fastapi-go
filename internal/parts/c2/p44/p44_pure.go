//go:build !arm64 && !amd64

package p44

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p43"
	"unsafe"
)

func Fn476(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, G, b, g, l, H, n, o, h, p, q, r, i, s, t, I int32
	var j, e, c, u, J, v, w, x, y, k, z, A, d, B, C, D int32
	var E, f int32
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[0])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b == 0 {
		goto f
	}
	g = l1
	l = l2
g:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	n = m.Env.PyObject_HasAttrWithError(m, b, H)
	a = m.M
	if n != 0 {
		goto h
	}
	o = 6
i:
	if n == -1 {
		goto j
	}
	h = o
k:
	if h == 0 {
		goto l
	}
	switch h + -5 {
	default:
	case 1:
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if q <= 1073741823 {
		goto n
	}
	return 0
a:
	return f
d:
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	f = E
	goto a
b:
	j = 0
	e = m.Env.PyFrozenDict_New(m, j)
	a = m.M
	if e == j {
		f = j
		goto a
	}
	c = m.Env.PyList_New(m, l2)
	a = m.M
	if c != 0 {
		goto o
	}
	d = 0
c:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		f = d
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		f = d
		goto a
	}
	D = e
	E = d
	goto d
f:
	I = m.Env.PyErr_Occurred(m)
	a = m.M
	if I == 0 {
		goto b
	}
	return 0
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
p:
	return b
l:
	p = l + -1
	if p != 0 {
		g = g + 4
		l = p
		goto g
	}
	goto p
h:
	o = 0
	goto i
j:
	h = 5
	goto k
n:
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	i = 0
	if r == i {
		D = b
		E = i
		goto d
	}
	f = i
	goto a
o:
	u = l2 << 2
	if u == 0 {
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, J, l1, u)
q:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < w {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = w + 1
r:
	if l2 == 1 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < y {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = y + 1
e:
	k = m.Env.PyImport_ImportModuleLevelObject(m, l0, G, e, c, int32(0))
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		d = k
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		d = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = k
	goto c
}
func Fn5385(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dR, kF, b, dS, bJ, dT, cC, dU, cD, dV, cE, dW, kG, kH, cF, dX int32
	var cG, dY, cH, dZ, bK, kI, kJ, kK, kL, kM, d0, d1, cI, cJ, kN, cK int32
	var cL, a2, a3, kO, kP, kQ, kR, d2, u, d3, o, bj, kS, d4, kT, d5 int32
	var kU, kV, F, d6, kW, d7, kX, d8, cM, kY, kZ, cN, d9, k0, k1, k2 int32
	var k3, ea, eb, f, ec, ed, ee, k4, k5, ef, eg, bL, eh, cO, k6, ei int32
	var aj, ej, g, cP, a4, ek, j, i, d, h, k7, k8, el, k9, cQ, em int32
	var cR, en, eo, cS, cT, ep, eq, la, lb, lc, bk, er, es, ld, le, lf int32
	var lg, et, eu, lh, li, lj, ev, ew, ex, c, k, ey, ez, lk, bl, ll int32
	var lm, cU, ln, lo, lp, lq, eA, G, lr, ls, lt, lu, lv, cV, eB, eC int32
	var eD, eE, lw, eF, lx, eG, ly, lz, H, eH, lA, eI, lB, eJ, lC, lD int32
	var p, eK, eL, lE, bm, lF, lG, cW, lH, lI, lJ, I, lK, lL, lM, lN int32
	var lO, cX, eM, eN, eO, eP, lP, bn, eQ, eR, lQ, bo, lR, lS, cY, lT int32
	var lU, lV, lW, eS, J, lX, lY, lZ, l4, l5, cZ, eT, eU, eV, eW, l6 int32
	var eX, l7, eY, l8, l9, K, eZ, e0, ma, e1, mb, e2, mc, md, l, e3 int32
	var e4, me, bp, mf, mg, c0, mh, mi, mj, e5, L, mk, ml, mm, mn, mo int32
	var c1, e6, e7, e8, c2, c3, c4, mp, bq, e9, fa, fb, mq, c5, mr, br int32
	var fc, fd, ms, mt, mu, fe, q, mv, ff, mw, fg, mx, my, N, c6, bM int32
	var c7, mz, fh, mA, fi, mB, mC, O, fj, mD, fk, mE, fl, mF, mG, ak int32
	var fm, fn, mH, mI, c8, c9, fo, fp, fq, fr, al, a5, fs, ft, fu, mJ int32
	var am, fv, e, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, bN, fG, fH int32
	var fI, fJ, fK, fL, mK, fM, mL, fN, mM, mN, P, mO, fO, mP, fP, mQ int32
	var mR, r, fQ, fR, mS, bs, mT, mU, da, mV, mW, mX, Q, mY, mZ, m0 int32
	var m1, m2, db, fS, fT, fU, fV, dc, m3, bt, fW, fX, m4, m5, m6, m7 int32
	var fY, fZ, m8, f0, m9, f1, na, nb, R, an, bO, nc, f2, nd, f3, ne int32
	var nf, n, dd, f4, f5, ng, bu, nh, ni, de, nj, nk, nl, S, nm, nn int32
	var no, np, nq, df, f6, f7, f8, nr, bv, f9, ga, ns, nt, nu, nv, gb int32
	var gc, nw, nx, ny, gd, nz, ge, nA, nB, T, gf, dg, nC, gg, nD, gh int32
	var nE, nF, ao, gi, gj, gk, gl, nG, nH, gm, gn, gp, bP, nI, nJ, nK int32
	var nL, nM, nN, gq, gr, gs, gt, nO, bQ, nP, v, gu, gv, nQ, nR, nS int32
	var gw, U, nT, gx, nU, gy, nV, nW, w, dh, gz, gA, nX, gB, nY, gC int32
	var nZ, n0, ap, di, n1, n2, dj, dk, gD, gE, gF, gG, gH, aq, gI, a6 int32
	var n3, ar, gJ, bR, gK, gL, gM, gN, gO, gP, gQ, gR, dl, gS, gT, gU int32
	var gV, gW, gX, gY, n4, n5, n6, gZ, V, n7, g0, n8, g1, n9, oa, x int32
	var dm, g2, g3, ob, g4, oc, g5, od, oe, as, of, og, dn, do, g6, g7 int32
	var g8, g9, ha, a7, hb, at, oh, au, hc, bS, hd, he, hf, hg, hh, hi int32
	var hj, hk, dp, hl, hm, hn, ho, hp, a8, a9, dq, dr, ds, hq, hr, hs int32
	var oi, bT, oj, y, ht, hu, ok, ol, om, hv, W, on, hw, oo, hx, op int32
	var oq, z, hy, hz, or, hA, os, hB, ot, ou, av, hC, ov, ow, dt, du int32
	var hD, hE, hF, hG, aw, hH, hI, ba, ox, ax, hJ, bU, hK, hL, hM, hN int32
	var hO, hP, hQ, hR, dv, hS, hT, hU, hV, hW, hX, hY, hZ, oy, oz, oA int32
	var h0, X, oB, h1, oC, h2, oD, oE, A, h3, h4, oF, h5, oG, h6, oH int32
	var oI, ay, oJ, oK, dw, dx, h7, h8, h9, ia, bb, ib, ic, az, oL, aA int32
	var id, bV, ie, ig, ih, ii, ij, ik, il, im, dy, in, io, ip, iq, ir int32
	var is, it, oM, bW, oN, B, iu, iv, oO, oP, oQ, iw, Y, oR, ix, oS int32
	var iy, oT, oU, C, iz, iA, iB, oV, iC, oW, iD, oX, oY, aB, oZ, o0 int32
	var dz, dA, iE, iF, iG, iH, bc, aC, iI, iJ, o1, aD, iK, bX, iL, iM int32
	var iN, iO, iP, iQ, iR, iS, dB, iT, iU, iV, iW, iX, iY, iZ, i0, dC int32
	var dD, dE, dF, dG, dH, i1, i2, i3, i4, o2, o3, o4, i5, Z, o5, i6 int32
	var o6, i7, o7, o8, D, bY, bZ, b0, i8, i9, ja, o9, jb, pa, jc, pb int32
	var pc, aE, pd, pe, dI, dJ, jd, je, jf, jg, aF, jh, bd, ji, pf, aG int32
	var jj, b1, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, be, aH, aI, b2 int32
	var b3, b4, bf, bg, bh, bi, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD int32
	var jE, jF, jG, jH, jI, jJ, bw, bx, by, dK, b5, b6, b7, b8, b9, ca int32
	var cb, cc, cd, ce, cf, dL, cg, jK, jL, jM, jN, jO, jP, jQ, jR, jS int32
	var jT, jU, jV, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, jW, jX, jY int32
	var jZ, j0, j1, j2, j3, j4, j5, ch, ci, cj, ck, cl, cm, cn, co, cp int32
	var cq, cr, aa, ab, s, ac, ad, t, ae, af, ag, ah, ai, j6, j7, j8 int32
	var j9, bz, bA, bB, dM, dN, ka, dO, dP, bC, kb, kc, kd, ke, kf, kg int32
	var kh, ki, kj, dQ, aT, aU, aV, aW, aX, aY, kk, kl, bD, bE, aZ, bF int32
	var a0, km, kn, ko, kp, cs, ct, cu, kq, kr, a1, E, cv, ks, kt, cw int32
	var ku, kv, cx, kw, kx, bG, cy, pg, ph, pi, cz, ky, kz, cA, kA, kB int32
	var cB, kC, kD, kE, bH, bI int32
	var pj, pk int64
	_, _ = kK, pi
	dR = 0
	kF = m.G0
	b = kF - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	dS = m.G1
	pj = *(*int64)(unsafe.Add(a, uint32(dS)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = pj
	pk = *(*int64)(unsafe.Add(a, uint32(dS)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = pk
	if l3 == dR {
		goto ae
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bJ < 0 {
		goto j
	}
	if bJ == 0 {
		goto ae
	}
	dT = l1 + l2<<2
	switch l2 {
	case 0:
		goto bR
	case 1:
		goto af
	case 2:
		goto ag
	case 3:
		goto bS
	default:
	}
bT:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	bK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bK + 17488
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bK + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bK + 27185
	kI = m.G10
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	kK = m.Env.PyErr_Format(m, kJ, bK+122245, b)
	a = m.M
k:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cA == 0 {
		goto B
	}
	kA = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < kA {
		goto B
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = kB
	if kB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
B:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cB == 0 {
		goto C
	}
	kC = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < kC {
		goto C
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = kD
	if kD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
C:
	kE = m.G1
	Fn4944(m, kE+17452, 2721, kE+3579)
	a = m.M
	bH = 0
	bI = b
l:
	m.G0 = bI + 96
	return bH
j:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cz == 0 {
		goto k
	}
	ky = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < ky {
		goto k
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = kz
	if kz != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
	goto k
g:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	cy = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cy + 17488
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cy + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cy + 27185
	pg = m.G10
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	pi = m.Env.PyErr_Format(m, ph, cy+122245, b+32)
	a = m.M
	goto j
bU:
	bG = a3 + 2
	goto g
bV:
	bG = a3 + 3
	goto g
bW:
	bG = l2 + cJ
	goto g
m:
	u = *(*int32)(unsafe.Add(a, uint32(b)+64))
	d3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d3 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = d3 + 1
bX:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	kS = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[3])))
	kT = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(kT)+72))
	if d5 == 0 {
		goto bY
	}
	kU = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, u, d4)
	a = m.M
	F = kU
bZ:
	if F != 0 {
		goto b0
	}
	d6 = m.G1
	Fn4944(m, d6+17452, 2740, d6+3579)
	a = m.M
	cs = 0
	ct = b
	cu = u
b1:
	kq = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < kq {
		a1 = cs
		E = ct
		goto D
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = kr
	if kr != 0 {
		a1 = cs
		E = ct
		goto D
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
	a1 = cs
	E = ct
D:
	cv = *(*int32)(unsafe.Add(a, uint32(E)+64))
	if cv == 0 {
		goto E
	}
	ks = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < ks {
		goto E
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = kt
	if kt != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
E:
	cw = *(*int32)(unsafe.Add(a, uint32(E)+68))
	if cw == 0 {
		goto F
	}
	ku = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < ku {
		goto F
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = kv
	if kv != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
F:
	cx = *(*int32)(unsafe.Add(a, uint32(E)+72))
	if cx == 0 {
		bH = a1
		bI = E
		goto l
	}
	kw = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < kw {
		bH = a1
		bI = E
		goto l
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = kx
	if kx != 0 {
		bH = a1
		bI = E
		goto l
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
	bH = a1
	bI = E
	goto l
ah:
	d0 = 3
	d1 = l2 & d0
	if d1 == d0 {
		cL = l2
		goto b2
	}
	cI = b + 64 + l2<<2
	cJ = 0
b3:
	kN = *(*int32)(unsafe.Add(a, uint32(cI)))
	if kN == 0 {
		goto bW
	}
	cK = cJ + 1
	if d1^cK != 3 {
		cI = cI + 4
		cJ = cK
		goto b3
	}
	cL = l2 + cK
b2:
	if uint32(l2) < 3 {
		goto m
	}
	a2 = b + 64 + cL<<2
	a3 = cL
b4:
	kO = *(*int32)(unsafe.Add(a, uint32(a2)))
	if kO == 0 {
		bG = a3
		goto g
	}
	kP = *(*int32)(unsafe.Add(a, uint32(a2+4)))
	if kP != 0 {
		goto b5
	}
	bG = a3 + 1
	goto g
bR:
	kL = m.G1
	kM = Fn5146(m, l3, dT, b+80, b+64, l2, bJ, kL+17488)
	a = m.M
	if kM < 0 {
		goto j
	}
	goto ah
ae:
	if l2 != 3 {
		goto bT
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l1)))
	dX = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < dX {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = dX + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < dY {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = dY + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < dZ {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = dZ + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cH
	goto m
af:
	cE = *(*int32)(unsafe.Add(a, uint32(l1)))
	dW = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < dW {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = dW + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cE
	kG = m.G1
	kH = Fn5146(m, l3, dT, b+80, b+64, l2, bJ, kG+17488)
	a = m.M
	if kH < 0 {
		goto j
	}
	if 2 < uint32(l2) {
		goto m
	}
	goto ah
ag:
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < dV {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = dV + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cD
	goto af
bS:
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < dU {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = dU + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cC
	goto ag
b5:
	kQ = *(*int32)(unsafe.Add(a, uint32(a2+8)))
	if kQ == 0 {
		goto bU
	}
	kR = *(*int32)(unsafe.Add(a, uint32(a2+12)))
	if kR == 0 {
		goto bV
	}
	d2 = a3 + 4
	if d2 != 3 {
		a2 = a2 + 16
		a3 = d2
		goto b4
	}
	goto m
bY:
	kV = m.Env.PyObject_GetAttr(m, u, d4)
	a = m.M
	F = kV
	goto bZ
b0:
	kW = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[4])))
	kX = *(*int32)(unsafe.Add(a, uint32(F)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(kX)+64))
	if d8 == 0 {
		goto cc
	}
	cM = 2740
	kY = m.G1
	kZ = m.Env.Py_EnterRecursiveCall(m, kY+12537)
	a = m.M
	if kZ == 0 {
		goto cd
	}
	b5 = 0
	b6 = cM
G:
	b7 = 0
	b8 = F
	b9 = b7
	ca = b7
	cb = b5
	cc = u
	cd = b7
	ce = b6
	cf = b7
H:
	dL = 0
	cg = b8
	jK = b9
	jL = ca
	jM = cb
	jN = dL
	jO = cc
	jP = cd
	jQ = ce
	jR = cf
	jS = dL
	jT = dL
ce:
	jU = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < jU {
		goto ai
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = jV
	if jV != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
ai:
	aJ = jK
	aK = jL
	aL = jN
	aM = jP
	aN = jO
	aO = jQ
	aP = jM
	aQ = jS
	aR = jR
	aS = jT
h:
	if aM != 0 {
		jW = aJ
		jX = aK
		jY = aL
		jZ = aM
		j0 = aN
		j1 = aO
		j2 = aP
		j3 = aQ
		j4 = aR
		j5 = aS
		goto aj
	}
	bz = aS
	bA = aK
	bB = aL
	dM = aJ
	dN = aN
	ka = aO
	dO = aP
	dP = aR
	bC = aQ
cf:
	if bA == 0 {
		goto I
	}
	kb = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < kb {
		goto I
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = kc
	if kc != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
I:
	if bC == 0 {
		goto J
	}
	kd = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < kd {
		goto J
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = ke
	if ke != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
J:
	if bB == 0 {
		goto K
	}
	kf = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < kf {
		goto K
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = kg
	if kg != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
K:
	if bz == 0 {
		goto L
	}
	kh = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < kh {
		goto L
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = ki
	if ki != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
L:
	kj = m.G1
	Fn4944(m, kj+17452, ka, kj+3579)
	a = m.M
	dQ = 0
	if dO == dQ {
		bD = dQ
		bE = b
		aZ = dM
		bF = dN
		a0 = dP
		goto M
	}
	aT = dQ
	aU = b
	aV = dM
	aW = dN
	aX = dO
	aY = dP
n:
	kk = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < kk {
		bD = aT
		bE = aU
		aZ = aV
		bF = aW
		a0 = aY
		goto M
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = kl
	if kl != 0 {
		bD = aT
		bE = aU
		aZ = aV
		bF = aW
		a0 = aY
		goto M
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	bD = aT
	bE = aU
	aZ = aV
	bF = aW
	a0 = aY
M:
	if aZ == 0 {
		goto N
	}
	km = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < km {
		goto N
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = kn
	if kn != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
N:
	if a0 == 0 {
		goto O
	}
	ko = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ko {
		goto O
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = kp
	if kp != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
O:
	if bF == 0 {
		a1 = bD
		E = bE
		goto D
	}
	cs = bD
	ct = bE
	cu = bF
	goto b1
b:
	j6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < j6 {
		goto ak
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = j7
	if j7 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ak:
	if s == 0 {
		goto P
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < j8 {
		goto P
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = j9
	if j9 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
P:
	bz = aa
	bA = ac
	bB = ad
	dM = ab
	dN = ae
	ka = af
	dO = ag
	dP = ah
	bC = ai
	goto cf
o:
	aa = ch
	ab = ci
	s = cj
	ac = ck
	ad = cl
	t = cm
	ae = cn
	af = co
	ag = cp
	ah = cr
	ai = cq
	goto b
aj:
	ch = j5
	ci = jW
	cj = 0
	ck = jX
	cl = jY
	cm = jZ
	cn = j0
	co = j1
	cp = j2
	cq = j3
	cr = j4
	goto o
al:
	ec = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ec {
		goto am
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ed
	if ed != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
am:
	ee = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	k4 = m.G28
	if ee == k4 {
		goto cg
	}
	k5 = m.G29
	if ee != k5 {
		goto ch
	}
cg:
	ef = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ef {
		eg = 0
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = ef + 1
	eg = 0
ci:
	ej = 0
	g = bj
	cP = eg
cj:
	a4 = b + 84
	ek = 0
	j = ej
	i = ek
	d = u
	h = ek
a:
	if cP != 0 {
		goto ck
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	k8 = m.G28
	el = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if k7 != k8 {
		goto cl
	}
	if el <= j {
		goto p
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(k9+j<<2)))
	em = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if em < 1073741824 {
		eo = em
		cS = cQ
		goto an
	}
	cT = cQ
ao:
	c = cT
	k = j + 1
cm:
	if i == 0 {
		goto Q
	}
	ey = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ey {
		goto Q
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ez
	if ez != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Q:
	lk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[5])))
	ll = m.G5
	if bl != ll {
		goto cn
	}
	lm = m.G5
	if o != lm {
		goto q
	}
R:
	lw = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[6])))
	lx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(lx)+72))
	if eG == 0 {
		goto co
	}
	ly = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, c, eF)
	a = m.M
	H = ly
cp:
	if H != 0 {
		goto cq
	}
	eH = 0
	bw = eH
	bx = eH
	by = 2742
r:
	dK = 0
	aa = bw
	ab = c
	s = dK
	ac = dK
	ad = bx
	t = g
	ae = d
	af = by
	ag = f
	ah = h
	ai = dK
	goto b
cc:
	ea = 0
	eb = m.Env.PyObject_Call(m, F, d7, ea)
	a = m.M
	if eb != 0 {
		f = eb
		goto al
	}
	b5 = ea
	b6 = 2740
	goto G
cd:
	cN = 0
	d9 = m.T0[d8].(func(*base.Module, int32, int32, int32) int32)(m, F, d7, cN)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if d9 != 0 {
		f = d9
		goto al
	}
	k0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k0 != 0 {
		b5 = cN
		b6 = cM
		goto G
	}
	k1 = m.G1
	k2 = m.G16
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	m.Env.PyErr_SetString(m, k3, k1+50997)
	a = m.M
	b5 = cN
	b6 = cM
	goto G
ch:
	bL = m.Env.PyObject_GetIter(m, bj)
	a = m.M
	if bL == 0 {
		eh = m.G1
		Fn4944(m, eh+17452, 2741, eh+3579)
		a = m.M
		cO = 0
		aT = cO
		aU = b
		aV = cO
		aW = u
		aX = f
		aY = cO
		goto n
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(k6)+112))
	if ei != 0 {
		ej = -1
		g = bL
		cP = ei
		goto cj
	}
	aj = 0
	aa = aj
	ab = aj
	s = aj
	ac = aj
	ad = aj
	t = bL
	ae = u
	af = 2741
	ag = f
	ah = aj
	ai = aj
	goto b
ap:
	jJ = 0
	bw = jJ
	bx = jJ
	by = jI
	goto r
aq:
	bw = jG
	bx = 0
	by = jH
	goto r
ar:
	jF = 0
	aa = jB
	ab = c
	s = jC
	ac = jF
	ad = jD
	t = g
	ae = d
	af = jE
	ag = f
	ah = h
	ai = jF
	goto b
as:
	jA = 0
	bw = jA
	bx = jA
	by = 2746
	goto r
at:
	b8 = jx
	b9 = c
	ca = jy
	cb = f
	cc = d
	cd = g
	ce = jz
	cf = e
	goto H
au:
	jx = jv
	jy = 0
	jz = jw
	goto at
d:
	ju = 0
	ch = bf
	ci = c
	cj = ju
	ck = ju
	cl = bg
	cm = g
	cn = d
	co = bh
	cp = f
	cq = bi
	cr = e
	goto o
s:
	bf = b2
	bg = b3
	bh = b4
	bi = 0
	goto d
c:
	b2 = aH
	b3 = 0
	b4 = aI
	goto s
av:
	aH = 0
	aI = 2749
	goto c
cr:
	aH = 0
	aI = 2751
	goto c
p:
	er = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < er {
		goto aw
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = es
	if es != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aw:
	ld = m.G22
	if f == ld {
		goto ax
	}
	le = m.G21
	if f == le {
		goto ax
	}
	lf = m.G5
	if f != lf {
		goto cs
	}
ax:
	lg = m.G22
	eu = base.B2i32(f == lg)
ct:
	if eu == 0 {
		goto ay
	}
	lh = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[7])))
	lj = m.Env.PyObject_SetItem(m, d, li, f)
	a = m.M
	if 0 <= lj {
		goto ay
	}
	ev = 2764
cu:
	ew = m.G1
	Fn4944(m, ew+17452, ev, ew+3579)
	a = m.M
	aT = 0
	aU = b
	aV = i
	aW = d
	aX = f
	aY = h
	goto n
ck:
	ep = m.T0[cP].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if ep != 0 {
		c = ep
		k = j
		goto cm
	}
	eq = m.Env.PyErr_Occurred(m)
	a = m.M
	if eq == 0 {
		goto p
	}
	la = m.G18
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	lc = Fn4968(m, eq, lb)
	a = m.M
	if lc != 0 {
		goto cv
	}
	bk = 0
	aa = bk
	ab = i
	s = bk
	ac = bk
	ad = bk
	t = g
	ae = d
	af = 2741
	ag = f
	ah = h
	ai = bk
	goto b
an:
	*(*int32)(unsafe.Add(a, uint32(cS))) = eo + 1
	cT = cS
	goto ao
cl:
	if el <= j {
		goto p
	}
	cR = *(*int32)(unsafe.Add(a, uint32(g+16+j<<2)))
	en = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < en {
		cT = cR
		goto ao
	}
	eo = en
	cS = cR
	goto an
cv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
ay:
	ex = *(*int32)(unsafe.Add(a, uint32(d)))
	if ex <= 1073741823 {
		goto cw
	}
	aT = d
	aU = b
	aV = i
	aW = d
	aX = f
	aY = h
	goto n
cs:
	et = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= et {
		eu = et
		goto ct
	}
	ev = 2763
	goto cu
cw:
	*(*int32)(unsafe.Add(a, uint32(d))) = ex + 1
	aT = d
	aU = b
	aV = i
	aW = d
	aX = f
	aY = h
	goto n
az:
	fb = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[8])))
	c5 = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[9])))
	mr = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	br = m.Env.X_PyDict_GetItem_KnownHash(m, mq, c5, mr)
	a = m.M
	if br == 0 {
		goto cx
	}
	fc = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fc {
		q = br
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = fc + 1
	q = br
aA:
	mv = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[10])))
	mw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(mw)+72))
	if fg == 0 {
		goto cy
	}
	mx = m.T0[fg].(func(*base.Module, int32, int32) int32)(m, c, ff)
	a = m.M
	N = mx
cz:
	c6 = 0
	bM = 2746
	if N != 0 {
		goto cA
	}
	c7 = 0
	aa = c7
	ab = c
	s = c6
	ac = q
	ad = c7
	t = g
	ae = d
	af = bM
	ag = f
	ah = h
	ai = c7
	goto b
i:
	e9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < e9 {
		goto aB
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fa
	if fa != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aB:
	if bq != 0 {
		j = k
		i = c
		goto a
	}
	goto az
cB:
	mp = m.Env.PyUnicode_Equal(m, l, bp)
	a = m.M
	bq = base.B2i32(mp != 0)
	goto i
S:
	b8 = c2
	b9 = c
	ca = c3
	cb = f
	cc = d
	cd = g
	ce = c4
	cf = h
	goto H
aC:
	lQ = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[11])))
	lR = m.G5
	if bo != lR {
		goto cC
	}
	lS = m.G5
	if o != lS {
		goto t
	}
T:
	l6 = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[6])))
	l7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(l7)+72))
	if eY == 0 {
		goto cD
	}
	l8 = m.T0[eY].(func(*base.Module, int32, int32) int32)(m, c, eX)
	a = m.M
	K = l8
cE:
	eZ = 0
	e0 = 2744
	if K != 0 {
		goto cF
	}
	bw = 0
	bx = eZ
	by = e0
	goto r
aD:
	if eE == 0 {
		goto aC
	}
	goto R
q:
	eA = 2742
	G = m.Env.PyObject_RichCompare(m, o, bl, int32(2))
	a = m.M
	if G == 0 {
		jI = eA
		goto ap
	}
	lr = m.G22
	if G == lr {
		goto aE
	}
	ls = m.G21
	if G == ls {
		goto aE
	}
	lt = m.G5
	if G != lt {
		goto cG
	}
aE:
	lu = m.G22
	cV = base.B2i32(G == lu)
cH:
	eB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eB {
		goto aF
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eC
	if eC != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aF:
	eD = 0
	if cV < eD {
		jG = eD
		jH = eA
		goto aq
	}
	eE = cV
	goto aD
cn:
	cU = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ln = m.G25
	if cU == ln {
		goto q
	}
	lo = m.G24
	if cU != lo {
		goto cI
	}
	if o == bl {
		goto R
	}
	goto q
cI:
	lp = m.G26
	if cU != lp {
		goto q
	}
	if o == bl {
		goto R
	}
	lq = m.Env.PyUnicode_Equal(m, o, bl)
	a = m.M
	eE = base.B2i32(lq != 0)
	goto aD
cG:
	lv = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	cV = lv
	goto cH
co:
	lz = m.Env.PyObject_GetAttr(m, c, eF)
	a = m.M
	H = lz
	goto cp
cq:
	lA = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[12])))
	lB = *(*int32)(unsafe.Add(a, uint32(H)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(lB)+72))
	if eJ == 0 {
		goto cJ
	}
	lC = m.T0[eJ].(func(*base.Module, int32, int32) int32)(m, H, eI)
	a = m.M
	p = lC
cK:
	if p != 0 {
		goto cL
	}
	c2 = H
	c3 = 0
	c4 = 2742
	goto S
cJ:
	lD = m.Env.PyObject_GetAttr(m, H, eI)
	a = m.M
	p = lD
	goto cK
cL:
	eK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eK {
		goto aG
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eL
	if eL != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aG:
	lE = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[13])))
	lF = m.G5
	if bm != lF {
		goto cM
	}
	lG = m.G5
	if p != lG {
		goto u
	}
	bn = 0
v:
	eQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eQ {
		goto aH
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eR
	if eR != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aH:
	if bn != 0 {
		j = k
		i = c
		goto a
	}
	goto aC
cN:
	lP = m.Env.PyUnicode_Equal(m, p, bm)
	a = m.M
	bn = base.B2i32(lP == 0)
	goto v
u:
	I = m.Env.PyObject_RichCompare(m, p, bm, int32(3))
	a = m.M
	if I != 0 {
		goto cO
	}
	eP = 0
cP:
	jB = eP
	jC = p
	jD = 0
	jE = 2742
	goto ar
cM:
	cW = *(*int32)(unsafe.Add(a, uint32(p)+4))
	lH = m.G25
	if cW == lH {
		goto u
	}
	lI = m.G24
	if cW != lI {
		goto cQ
	}
	if p != bm {
		goto u
	}
	bn = 0
	goto v
cQ:
	lJ = m.G26
	if cW != lJ {
		goto u
	}
	if p != bm {
		goto cN
	}
	bn = 0
	goto v
cO:
	lK = m.G22
	if I == lK {
		goto aI
	}
	lL = m.G21
	if I == lL {
		goto aI
	}
	lM = m.G5
	if I != lM {
		goto cR
	}
aI:
	lN = m.G22
	cX = base.B2i32(I == lN)
cS:
	eM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eM {
		goto aJ
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eN
	if eN != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aJ:
	eO = 0
	if eO <= cX {
		bn = cX
		goto v
	}
	eP = eO
	goto cP
cR:
	lO = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	cX = lO
	goto cS
aK:
	if eW == 0 {
		goto az
	}
	goto T
t:
	eS = 2744
	J = m.Env.PyObject_RichCompare(m, o, bo, int32(2))
	a = m.M
	if J == 0 {
		jI = eS
		goto ap
	}
	lX = m.G22
	if J == lX {
		goto aL
	}
	lY = m.G21
	if J == lY {
		goto aL
	}
	lZ = m.G5
	if J != lZ {
		goto cT
	}
aL:
	l4 = m.G22
	cZ = base.B2i32(J == l4)
cU:
	eT = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eT {
		goto aM
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eU
	if eU != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aM:
	eV = 0
	if cZ < eV {
		jG = eV
		jH = eS
		goto aq
	}
	eW = cZ
	goto aK
cC:
	cY = *(*int32)(unsafe.Add(a, uint32(o)+4))
	lT = m.G25
	if cY == lT {
		goto t
	}
	lU = m.G24
	if cY != lU {
		goto cV
	}
	if o == bo {
		goto T
	}
	goto t
cV:
	lV = m.G26
	if cY != lV {
		goto t
	}
	if o == bo {
		goto T
	}
	lW = m.Env.PyUnicode_Equal(m, o, bo)
	a = m.M
	eW = base.B2i32(lW != 0)
	goto aK
cT:
	l5 = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	cZ = l5
	goto cU
cD:
	l9 = m.Env.PyObject_GetAttr(m, c, eX)
	a = m.M
	K = l9
	goto cE
cF:
	ma = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[12])))
	mb = *(*int32)(unsafe.Add(a, uint32(K)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(mb)+72))
	if e2 == 0 {
		goto cW
	}
	mc = m.T0[e2].(func(*base.Module, int32, int32) int32)(m, K, e1)
	a = m.M
	l = mc
cX:
	if l != 0 {
		goto cY
	}
	jB = 0
	jC = K
	jD = eZ
	jE = e0
	goto ar
cW:
	md = m.Env.PyObject_GetAttr(m, K, e1)
	a = m.M
	l = md
	goto cX
cY:
	e3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e3 {
		goto aN
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e4
	if e4 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aN:
	me = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[13])))
	mf = m.G5
	if bp != mf {
		goto cZ
	}
	mg = m.G5
	if l == mg {
		bq = 1
		goto i
	}
U:
	e5 = 2744
	L = m.Env.PyObject_RichCompare(m, l, bp, int32(2))
	a = m.M
	if L != 0 {
		goto c0
	}
	c2 = l
	c3 = 0
	c4 = e5
	goto S
cZ:
	c0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	mh = m.G25
	if c0 == mh {
		goto U
	}
	mi = m.G24
	if c0 != mi {
		goto c1
	}
	if l != bp {
		goto U
	}
	bq = 1
	goto i
c1:
	mj = m.G26
	if c0 != mj {
		goto U
	}
	if l != bp {
		goto cB
	}
	bq = 1
	goto i
c0:
	mk = m.G22
	if L == mk {
		goto aO
	}
	ml = m.G21
	if L == ml {
		goto aO
	}
	mm = m.G5
	if L != mm {
		goto c2
	}
aO:
	mn = m.G22
	c1 = base.B2i32(L == mn)
c3:
	e6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < e6 {
		goto aP
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = e7
	if e7 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aP:
	e8 = 0
	if e8 <= c1 {
		bq = c1
		goto i
	}
	c2 = l
	c3 = e8
	c4 = e5
	goto S
c2:
	mo = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	c1 = mo
	goto c3
cx:
	fd = m.Env.PyErr_Occurred(m)
	a = m.M
	if fd == 0 {
		goto c4
	}
	ms = m.G13
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	mu = m.Env.PyErr_GivenExceptionMatches(m, fd, mt)
	a = m.M
	if mu == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c4:
	fe = Fn4947(m, c5)
	a = m.M
	if fe == 0 {
		goto as
	}
	q = fe
	goto aA
cy:
	my = m.Env.PyObject_GetAttr(m, c, ff)
	a = m.M
	N = my
	goto cz
cA:
	mz = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[6])))
	mA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(mA)+72))
	if fi == 0 {
		goto c5
	}
	mB = m.T0[fi].(func(*base.Module, int32, int32) int32)(m, c, fh)
	a = m.M
	O = mB
c6:
	if O != 0 {
		goto c7
	}
	fj = 0
	aa = fj
	ab = c
	s = c6
	ac = q
	ad = fj
	t = g
	ae = d
	af = bM
	ag = f
	ah = h
	ai = N
	goto b
c5:
	mC = m.Env.PyObject_GetAttr(m, c, fh)
	a = m.M
	O = mC
	goto c6
c7:
	mD = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[12])))
	mE = *(*int32)(unsafe.Add(a, uint32(O)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(mE)+72))
	if fl == 0 {
		goto c8
	}
	mF = m.T0[fl].(func(*base.Module, int32, int32) int32)(m, O, fk)
	a = m.M
	ak = mF
c9:
	if ak != 0 {
		goto da
	}
	aa = 0
	ab = c
	s = c6
	ac = q
	ad = O
	t = g
	ae = d
	af = bM
	ag = f
	ah = h
	ai = N
	goto b
c8:
	mG = m.Env.PyObject_GetAttr(m, O, fk)
	a = m.M
	ak = mG
	goto c9
da:
	fm = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fm {
		goto aQ
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fn
	if fn != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aQ:
	mH = *(*int32)(unsafe.Add(a, uint32(q)+4))
	mI = m.G27
	if mH == mI {
		goto db
	}
	al = 0
	a5 = q
	fs = -2147483647
	ft = b + 80 | 4
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al
	fu = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = mJ
	am = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[15])))
	if am == 0 {
		fG = ak
		fH = al
		fI = a5
		fJ = N
		goto dd
	}
	fv = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fv {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = fv + 1
de:
	e = m.Env.PyObject_Vectorcall(m, a5, ft, fs, am)
	a = m.M
	if al == 0 {
		goto V
	}
	fw = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fw {
		goto V
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fx
	if fx != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
V:
	fy = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fy {
		goto aR
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fz
	if fz != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aR:
	fA = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fA {
		goto aS
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fB
	if fB != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aS:
	fC = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fC {
		goto aT
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fD
	if fD != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aT:
	fE = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fE {
		goto aU
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fF
	if fF != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aU:
	if e != 0 {
		goto df
	}
	bN = 0
	fG = bN
	fH = bN
	fI = bN
	fJ = bN
dd:
	aa = fG
	ab = c
	s = fH
	ac = fI
	ad = 0
	t = g
	ae = d
	af = bM
	ag = f
	ah = h
	ai = fJ
	goto b
db:
	c8 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	fo = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < fo {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = fo + 1
dg:
	fp = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < fp {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = fp + 1
dh:
	fq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fq {
		goto aV
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fr
	if fr != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aV:
	al = c9
	a5 = c8
	fs = 2
	ft = b + 80
	goto dc
df:
	if h == 0 {
		goto W
	}
	fK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fK {
		goto W
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fL
	if fL != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
W:
	mK = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[6])))
	mL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(mL)+72))
	if fN == 0 {
		goto di
	}
	mM = m.T0[fN].(func(*base.Module, int32, int32) int32)(m, c, fM)
	a = m.M
	P = mM
dj:
	if P != 0 {
		goto dk
	}
	aH = 0
	aI = 2747
	goto c
di:
	mN = m.Env.PyObject_GetAttr(m, c, fM)
	a = m.M
	P = mN
	goto dj
dk:
	mO = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[12])))
	mP = *(*int32)(unsafe.Add(a, uint32(P)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(mP)+72))
	if fP == 0 {
		goto dl
	}
	mQ = m.T0[fP].(func(*base.Module, int32, int32) int32)(m, P, fO)
	a = m.M
	r = mQ
dm:
	if r != 0 {
		goto dn
	}
	jv = P
	jw = 2747
	goto au
dl:
	mR = m.Env.PyObject_GetAttr(m, P, fO)
	a = m.M
	r = mR
	goto dm
dn:
	fQ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fQ {
		goto aW
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fR
	if fR != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aW:
	mS = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[16])))
	mT = m.G5
	if bs != mT {
		goto do
	}
	mU = m.G5
	if r != mU {
		goto w
	}
	bt = 1
x:
	fW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fW {
		goto aX
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fX
	if fX != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aX:
	if bt == 0 {
		goto dp
	}
	m4 = m.G22
	if e == m4 {
		goto aY
	}
	m5 = m.G21
	if e == m5 {
		goto aY
	}
	m6 = m.G5
	if e != m6 {
		goto dq
	}
aY:
	m7 = m.G22
	is = base.B2i32(e == m7)
dr:
	it = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[8])))
	bW = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[17])))
	oN = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, oM, bW, oN)
	a = m.M
	if is == 0 {
		goto ds
	}
	if B == 0 {
		goto dt
	}
	iu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iu {
		Y = B
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = iu + 1
	Y = B
aZ:
	oR = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[18])))
	oS = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(oS)+72))
	if iy == 0 {
		goto du
	}
	oT = m.T0[iy].(func(*base.Module, int32, int32) int32)(m, Y, ix)
	a = m.M
	C = oT
dv:
	iz = 2749
	if C != 0 {
		goto dw
	}
	b2 = 0
	b3 = Y
	b4 = iz
	goto s
dx:
	m3 = m.Env.PyUnicode_Equal(m, r, bs)
	a = m.M
	bt = base.B2i32(m3 != 0)
	goto x
w:
	Q = m.Env.PyObject_RichCompare(m, r, bs, int32(2))
	a = m.M
	if Q != 0 {
		goto dy
	}
	fV = 0
dz:
	dc = 0
	ch = fV
	ci = c
	cj = dc
	ck = r
	cl = dc
	cm = g
	cn = d
	co = 2747
	cp = f
	cq = dc
	cr = e
	goto o
do:
	da = *(*int32)(unsafe.Add(a, uint32(r)+4))
	mV = m.G25
	if da == mV {
		goto w
	}
	mW = m.G24
	if da != mW {
		goto dA
	}
	if r != bs {
		goto w
	}
	bt = 1
	goto x
dA:
	mX = m.G26
	if da != mX {
		goto w
	}
	if r != bs {
		goto dx
	}
	bt = 1
	goto x
dy:
	mY = m.G22
	if Q == mY {
		goto a0
	}
	mZ = m.G21
	if Q == mZ {
		goto a0
	}
	m0 = m.G5
	if Q != m0 {
		goto dB
	}
a0:
	m1 = m.G22
	db = base.B2i32(Q == m1)
dC:
	fS = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fS {
		goto a1
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fT
	if fT != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a1:
	fU = 0
	if fU <= db {
		bt = db
		goto x
	}
	fV = fU
	goto dz
dB:
	m2 = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	db = m2
	goto dC
a2:
	goto cr
e:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = k
	i = c
	d = be
	h = e
	goto a
dD:
	i9 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < i9 {
		goto a3
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ja
	if ja != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
a3:
	o9 = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[10])))
	pa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jc = *(*int32)(unsafe.Add(a, uint32(pa)+72))
	if jc == 0 {
		goto dE
	}
	pb = m.T0[jc].(func(*base.Module, int32, int32) int32)(m, c, jb)
	a = m.M
	aE = pb
dF:
	if aE != 0 {
		goto dG
	}
	b2 = 0
	b3 = D
	b4 = bY
	goto s
y:
	i8 = 0
	bf = i8
	bg = i8
	bh = bZ
	bi = b0
	goto d
ds:
	if B == 0 {
		goto dH
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < i3 {
		Z = B
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = i3 + 1
	Z = B
a4:
	o5 = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[19])))
	o6 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	i7 = *(*int32)(unsafe.Add(a, uint32(o6)+72))
	if i7 == 0 {
		goto dI
	}
	o7 = m.T0[i7].(func(*base.Module, int32, int32) int32)(m, Z, i6)
	a = m.M
	D = o7
dJ:
	bY = 2751
	if D != 0 {
		goto dD
	}
	bZ = bY
	b0 = Z
	goto y
dK:
	i1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i1 {
		j = k
		i = c
		d = bX
		h = e
		goto a
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i2
	if i2 != 0 {
		j = k
		i = c
		d = bX
		h = e
		goto a
	}
	be = bX
	goto e
a5:
	if dC == 0 {
		jW = c
		jX = dD
		jY = dE
		jZ = g
		j0 = d
		j1 = dF
		j2 = f
		j3 = dG
		j4 = e
		j5 = dH
		goto aj
	}
	cg = dC
	jK = c
	jL = dD
	jM = f
	jN = dE
	jO = d
	jP = g
	jQ = dF
	jR = e
	jS = dG
	jT = dH
	goto ce
a6:
	dC = iW
	dD = 0
	dE = iX
	dF = iY
	dG = iZ
	dH = i0
	goto a5
dp:
	m8 = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[6])))
	m9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(m9)+72))
	if f1 == 0 {
		goto dL
	}
	na = m.T0[f1].(func(*base.Module, int32, int32) int32)(m, c, f0)
	a = m.M
	R = na
dM:
	an = 0
	bO = 2752
	if R == an {
		bZ = bO
		b0 = an
		goto y
	}
	nc = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[12])))
	nd = *(*int32)(unsafe.Add(a, uint32(R)+4))
	f3 = *(*int32)(unsafe.Add(a, uint32(nd)+72))
	if f3 == 0 {
		goto dN
	}
	ne = m.T0[f3].(func(*base.Module, int32, int32) int32)(m, R, f2)
	a = m.M
	n = ne
dO:
	if n != 0 {
		goto dP
	}
	dd = 0
	ch = dd
	ci = c
	cj = dd
	ck = R
	cl = dd
	cm = g
	cn = d
	co = bO
	cp = f
	cq = an
	cr = e
	goto o
dq:
	fY = 0
	fZ = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if fY <= fZ {
		is = fZ
		goto dr
	}
	aH = fY
	aI = 2748
	goto c
dL:
	nb = m.Env.PyObject_GetAttr(m, c, f0)
	a = m.M
	R = nb
	goto dM
dN:
	nf = m.Env.PyObject_GetAttr(m, R, f2)
	a = m.M
	n = nf
	goto dO
dP:
	f4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < f4 {
		goto a7
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = f5
	if f5 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a7:
	ng = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[13])))
	nh = m.G5
	if bu != nh {
		goto dQ
	}
	ni = m.G5
	if n != ni {
		goto z
	}
	bv = 1
A:
	f9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < f9 {
		goto a8
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ga
	if ga != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
a8:
	if bv == 0 {
		goto dR
	}
	ns = m.G22
	if e == ns {
		goto a9
	}
	nt = m.G21
	if e == nt {
		goto a9
	}
	nu = m.G5
	if e != nu {
		goto dS
	}
a9:
	nv = m.G22
	hr = base.B2i32(e == nv)
dT:
	hs = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[8])))
	bT = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[17])))
	oj = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, oi, bT, oj)
	a = m.M
	if hr == 0 {
		goto dU
	}
	if y == 0 {
		goto dV
	}
	ht = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ht {
		W = y
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ht + 1
	W = y
ba:
	on = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[20])))
	oo = *(*int32)(unsafe.Add(a, uint32(W)+4))
	hx = *(*int32)(unsafe.Add(a, uint32(oo)+72))
	if hx == 0 {
		goto dW
	}
	op = m.T0[hx].(func(*base.Module, int32, int32) int32)(m, W, hw)
	a = m.M
	z = op
dX:
	if z != 0 {
		goto dY
	}
	jv = W
	jw = 2754
	goto au
dZ:
	nr = m.Env.PyUnicode_Equal(m, n, bu)
	a = m.M
	bv = base.B2i32(nr != 0)
	goto A
z:
	S = m.Env.PyObject_RichCompare(m, n, bu, int32(2))
	a = m.M
	if S != 0 {
		goto d0
	}
	bf = 0
	bg = n
	bh = bO
	bi = an
	goto d
dQ:
	de = *(*int32)(unsafe.Add(a, uint32(n)+4))
	nj = m.G25
	if de == nj {
		goto z
	}
	nk = m.G24
	if de != nk {
		goto d1
	}
	if n != bu {
		goto z
	}
	bv = 1
	goto A
d1:
	nl = m.G26
	if de != nl {
		goto z
	}
	if n != bu {
		goto dZ
	}
	bv = 1
	goto A
d0:
	nm = m.G22
	if S == nm {
		goto bb
	}
	nn = m.G21
	if S == nn {
		goto bb
	}
	no = m.G5
	if S != no {
		goto d2
	}
bb:
	np = m.G22
	df = base.B2i32(S == np)
d3:
	f6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < f6 {
		goto bc
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = f7
	if f7 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bc:
	f8 = 0
	if df < f8 {
		b2 = f8
		b3 = n
		b4 = bO
		goto s
	}
	bv = df
	goto A
d2:
	nq = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	df = nq
	goto d3
dR:
	nw = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[21])))
	if nx == 0 {
		goto bd
	}
	ny = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[6])))
	nz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(nz)+72))
	if ge == 0 {
		goto d4
	}
	nA = m.T0[ge].(func(*base.Module, int32, int32) int32)(m, c, gd)
	a = m.M
	T = nA
d5:
	gf = 2758
	dg = 0
	if T == dg {
		a8 = dg
		a9 = gf
		goto f
	}
	nC = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[12])))
	nD = *(*int32)(unsafe.Add(a, uint32(T)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(nD)+72))
	if gh == 0 {
		goto d6
	}
	nE = m.T0[gh].(func(*base.Module, int32, int32) int32)(m, T, gg)
	a = m.M
	ao = nE
d7:
	if ao != 0 {
		goto d8
	}
	gi = 0
	aJ = c
	aK = dg
	aL = T
	aM = g
	aN = d
	aO = gf
	aP = f
	aQ = gi
	aR = e
	aS = gi
	goto h
dS:
	gb = 0
	gc = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if gb <= gc {
		hr = gc
		goto dT
	}
	aH = gb
	aI = 2753
	goto c
X:
	hq = 0
	aJ = c
	aK = dq
	aL = hq
	aM = g
	aN = d
	aO = dr
	aP = f
	aQ = ds
	aR = e
	aS = hq
	goto h
f:
	dq = a8
	dr = a9
	ds = 0
	goto X
bd:
	nK = m.G22
	if e == nK {
		goto be
	}
	nL = m.G21
	if e == nL {
		goto be
	}
	nM = m.G5
	if e != nM {
		goto d9
	}
be:
	nN = m.G22
	gs = base.B2i32(e == nN)
ea:
	gt = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[8])))
	bQ = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[17])))
	nP = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, nO, bQ, nP)
	a = m.M
	if gs == 0 {
		goto eb
	}
	if v == 0 {
		goto ec
	}
	gu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gu {
		U = v
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = gu + 1
	U = v
bf:
	nT = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[22])))
	nU = *(*int32)(unsafe.Add(a, uint32(U)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(nU)+72))
	if gy == 0 {
		goto ed
	}
	nV = m.T0[gy].(func(*base.Module, int32, int32) int32)(m, U, gx)
	a = m.M
	w = nV
ee:
	dh = 2760
	if w != 0 {
		goto ef
	}
	dq = U
	dr = dh
	ds = 0
	goto X
d4:
	nB = m.Env.PyObject_GetAttr(m, c, gd)
	a = m.M
	T = nB
	goto d5
d6:
	nF = m.Env.PyObject_GetAttr(m, T, gg)
	a = m.M
	ao = nF
	goto d7
d8:
	gj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gj {
		goto bg
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gk
	if gk != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bg:
	gl = 0
	nG = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[23])))
	gm = Fn5158(m, ao, nH)
	a = m.M
	if !(gl <= gm) {
		jx = ao
		jy = gl
		jz = 2758
		goto at
	}
	gn = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gn {
		goto bh
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gp
	if gp != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bh:
	if gm != 0 {
		goto bd
	}
	bP = 0
	nI = m.G55
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	Fn4979(m, nJ, bP, bP, bP)
	a = m.M
	a8 = bP
	a9 = 2758
	goto f
d9:
	gq = 0
	gr = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if gq <= gr {
		gs = gr
		goto ea
	}
	a8 = gq
	a9 = 2759
	goto f
bi:
	a8 = 0
	a9 = 2760
	goto f
eb:
	if v == 0 {
		goto eg
	}
	gX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gX {
		V = v
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = gX + 1
	V = v
bj:
	n7 = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[24])))
	n8 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(n8)+72))
	if g1 == 0 {
		goto eh
	}
	n9 = m.T0[g1].(func(*base.Module, int32, int32) int32)(m, V, g0)
	a = m.M
	x = n9
ei:
	dm = 2762
	if x != 0 {
		goto ej
	}
	dq = 0
	dr = dm
	ds = V
	goto X
ec:
	gv = m.Env.PyErr_Occurred(m)
	a = m.M
	if gv == 0 {
		goto ek
	}
	nQ = m.G13
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	nS = m.Env.PyErr_GivenExceptionMatches(m, gv, nR)
	a = m.M
	if nS == 0 {
		goto bi
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ek:
	gw = Fn4947(m, bQ)
	a = m.M
	if gw == 0 {
		goto bi
	}
	U = gw
	goto bf
ed:
	nW = m.Env.PyObject_GetAttr(m, U, gx)
	a = m.M
	w = nW
	goto ee
ef:
	gz = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gz {
		goto bk
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gA
	if gA != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bk:
	nX = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[10])))
	nY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(nY)+72))
	if gC == 0 {
		goto el
	}
	nZ = m.T0[gC].(func(*base.Module, int32, int32) int32)(m, c, gB)
	a = m.M
	ap = nZ
em:
	if ap != 0 {
		goto en
	}
	di = 0
	aJ = c
	aK = di
	aL = di
	aM = g
	aN = d
	aO = dh
	aP = f
	aQ = di
	aR = e
	aS = w
	goto h
el:
	n0 = m.Env.PyObject_GetAttr(m, c, gB)
	a = m.M
	ap = n0
	goto em
en:
	n1 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	n2 = m.G27
	if n1 == n2 {
		goto eo
	}
	gH = -2147483648
	aq = 0
	gI = a4
	a6 = w
ep:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq
	n3 = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[25])))
	if ar == 0 {
		gS = ap
		gT = aq
		gU = a6
		goto eq
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gJ {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = gJ + 1
er:
	bR = m.Env.PyObject_Vectorcall(m, a6, gI, gH, ar)
	a = m.M
	if aq == 0 {
		goto Y
	}
	gK = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gK {
		goto Y
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gL
	if gL != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
Y:
	gM = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gM {
		goto bl
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gN
	if gN != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bl:
	gO = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gO {
		goto bm
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gP
	if gP != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bm:
	gQ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gQ {
		goto bn
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gR
	if gR != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bn:
	if bR != 0 {
		goto es
	}
	dl = 0
	gS = dl
	gT = dl
	gU = dl
eq:
	aJ = c
	aK = gS
	aL = gT
	aM = g
	aN = d
	aO = dh
	aP = f
	aQ = 0
	aR = e
	aS = gU
	goto h
eo:
	dj = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(w)+12))
	gD = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < gD {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = gD + 1
et:
	gE = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < gE {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = gE + 1
eu:
	gF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gF {
		goto bo
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gG
	if gG != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bo:
	gH = 1
	aq = dk
	gI = b + 80
	a6 = dj
	goto ep
es:
	gV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gV {
		j = k
		i = c
		d = bR
		h = e
		goto a
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gW
	if gW != 0 {
		j = k
		i = c
		d = bR
		h = e
		goto a
	}
	be = bR
	goto e
bp:
	a8 = 0
	a9 = 2762
	goto f
eg:
	gY = m.Env.PyErr_Occurred(m)
	a = m.M
	if gY == 0 {
		goto ev
	}
	n4 = m.G13
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	n6 = m.Env.PyErr_GivenExceptionMatches(m, gY, n5)
	a = m.M
	if n6 == 0 {
		goto bp
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ev:
	gZ = Fn4947(m, bQ)
	a = m.M
	if gZ == 0 {
		goto bp
	}
	V = gZ
	goto bj
eh:
	oa = m.Env.PyObject_GetAttr(m, V, g0)
	a = m.M
	x = oa
	goto ei
ej:
	g2 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < g2 {
		goto bq
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = g3
	if g3 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bq:
	ob = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[10])))
	oc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g5 = *(*int32)(unsafe.Add(a, uint32(oc)+72))
	if g5 == 0 {
		goto ew
	}
	od = m.T0[g5].(func(*base.Module, int32, int32) int32)(m, c, g4)
	a = m.M
	as = od
ex:
	if as == 0 {
		a8 = x
		a9 = dm
		goto f
	}
	of = *(*int32)(unsafe.Add(a, uint32(x)+4))
	og = m.G27
	if of == og {
		goto ey
	}
	ha = -2147483648
	a7 = x
	hb = a4
	at = 0
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = at
	oh = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[25])))
	if au == 0 {
		hl = a7
		hm = as
		hn = at
		goto eA
	}
	hc = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hc {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = hc + 1
eB:
	bS = m.Env.PyObject_Vectorcall(m, a7, hb, ha, au)
	a = m.M
	if at == 0 {
		goto Z
	}
	hd = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hd {
		goto Z
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = he
	if he != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
Z:
	hf = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hf {
		goto br
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hg
	if hg != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
br:
	hh = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hh {
		goto bs
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hi
	if hi != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bs:
	hj = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < hj {
		goto bt
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = hk
	if hk != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bt:
	if bS != 0 {
		goto eC
	}
	dp = 0
	hl = dp
	hm = dp
	hn = dp
eA:
	aJ = c
	aK = hl
	aL = 0
	aM = g
	aN = d
	aO = dm
	aP = f
	aQ = hm
	aR = e
	aS = hn
	goto h
ew:
	oe = m.Env.PyObject_GetAttr(m, c, g4)
	a = m.M
	as = oe
	goto ex
ey:
	dn = *(*int32)(unsafe.Add(a, uint32(x)+8))
	do = *(*int32)(unsafe.Add(a, uint32(x)+12))
	g6 = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < g6 {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = g6 + 1
eD:
	g7 = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < g7 {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = g7 + 1
eE:
	g8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < g8 {
		goto bu
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = g9
	if g9 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bu:
	ha = 1
	a7 = dn
	hb = b + 80
	at = do
	goto ez
eC:
	ho = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ho {
		j = k
		i = c
		d = bS
		h = e
		goto a
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hp
	if hp != 0 {
		j = k
		i = c
		d = bS
		h = e
		goto a
	}
	be = bS
	goto e
bv:
	bZ = 2754
	b0 = an
	goto y
dU:
	if y == 0 {
		goto eF
	}
	hY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hY {
		X = y
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = hY + 1
	X = y
bw:
	oB = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[26])))
	oC = *(*int32)(unsafe.Add(a, uint32(X)+4))
	h2 = *(*int32)(unsafe.Add(a, uint32(oC)+72))
	if h2 == 0 {
		goto eG
	}
	oD = m.T0[h2].(func(*base.Module, int32, int32) int32)(m, X, h1)
	a = m.M
	A = oD
eH:
	if A != 0 {
		goto eI
	}
	bf = X
	bg = 0
	bh = 2756
	bi = an
	goto d
dV:
	hu = m.Env.PyErr_Occurred(m)
	a = m.M
	if hu == 0 {
		goto eJ
	}
	ok = m.G13
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	om = m.Env.PyErr_GivenExceptionMatches(m, hu, ol)
	a = m.M
	if om == 0 {
		goto bv
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eJ:
	hv = Fn4947(m, bT)
	a = m.M
	if hv == 0 {
		goto bv
	}
	W = hv
	goto ba
dW:
	oq = m.Env.PyObject_GetAttr(m, W, hw)
	a = m.M
	z = oq
	goto dX
dY:
	hy = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hy {
		goto bx
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hz
	if hz != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bx:
	or = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[10])))
	os = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hB = *(*int32)(unsafe.Add(a, uint32(os)+72))
	if hB == 0 {
		goto eK
	}
	ot = m.T0[hB].(func(*base.Module, int32, int32) int32)(m, c, hA)
	a = m.M
	av = ot
eL:
	if av != 0 {
		goto eM
	}
	hC = 0
	bf = hC
	bg = hC
	bh = 2754
	bi = z
	goto d
eK:
	ou = m.Env.PyObject_GetAttr(m, c, hA)
	a = m.M
	av = ou
	goto eL
eM:
	ov = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ow = m.G27
	if ov == ow {
		goto eN
	}
	aw = 0
	hH = -2147483648
	hI = a4
	ba = z
eO:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aw
	ox = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[25])))
	if ax == 0 {
		hS = av
		hT = aw
		hU = ba
		goto eP
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hJ {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = hJ + 1
eQ:
	bU = m.Env.PyObject_Vectorcall(m, ba, hI, hH, ax)
	a = m.M
	if aw == 0 {
		goto aa
	}
	hK = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hK {
		goto aa
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hL
	if hL != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aa:
	hM = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hM {
		goto by
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hN
	if hN != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
by:
	hO = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hO {
		goto bz
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hP
	if hP != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bz:
	hQ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < hQ {
		goto bA
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = hR
	if hR != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bA:
	if bU != 0 {
		goto eR
	}
	dv = 0
	hS = dv
	hT = dv
	hU = dv
eP:
	hV = 0
	dC = hS
	dD = hT
	dE = hV
	dF = 2754
	dG = hU
	dH = hV
	goto a5
eN:
	dt = *(*int32)(unsafe.Add(a, uint32(z)+8))
	du = *(*int32)(unsafe.Add(a, uint32(z)+12))
	hD = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < hD {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = hD + 1
eS:
	hE = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < hE {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = hE + 1
eT:
	hF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hF {
		goto bB
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hG
	if hG != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bB:
	aw = du
	hH = 1
	hI = b + 80
	ba = dt
	goto eO
eR:
	hW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hW {
		j = k
		i = c
		d = bU
		h = e
		goto a
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hX
	if hX != 0 {
		j = k
		i = c
		d = bU
		h = e
		goto a
	}
	be = bU
	goto e
bC:
	bZ = 2756
	b0 = an
	goto y
eF:
	hZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hZ == 0 {
		goto eU
	}
	oy = m.G13
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	oA = m.Env.PyErr_GivenExceptionMatches(m, hZ, oz)
	a = m.M
	if oA == 0 {
		goto bC
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eU:
	h0 = Fn4947(m, bT)
	a = m.M
	if h0 == 0 {
		goto bC
	}
	X = h0
	goto bw
eG:
	oE = m.Env.PyObject_GetAttr(m, X, h1)
	a = m.M
	A = oE
	goto eH
eI:
	h3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < h3 {
		goto bD
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = h4
	if h4 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bD:
	oF = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[10])))
	oG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h6 = *(*int32)(unsafe.Add(a, uint32(oG)+72))
	if h6 == 0 {
		goto eV
	}
	oH = m.T0[h6].(func(*base.Module, int32, int32) int32)(m, c, h5)
	a = m.M
	ay = oH
eW:
	if ay != 0 {
		goto eX
	}
	b8 = A
	b9 = c
	ca = 0
	cb = f
	cc = d
	cd = g
	ce = 2756
	cf = e
	goto H
eV:
	oI = m.Env.PyObject_GetAttr(m, c, h5)
	a = m.M
	ay = oI
	goto eW
eX:
	oJ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	oK = m.G27
	if oJ == oK {
		goto eY
	}
	bb = A
	ib = -2147483648
	ic = a4
	az = 0
eZ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = az
	oL = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[25])))
	if aA == 0 {
		in = bb
		io = az
		ip = ay
		goto e0
	}
	id = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < id {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = id + 1
e1:
	bV = m.Env.PyObject_Vectorcall(m, bb, ic, ib, aA)
	a = m.M
	if az == 0 {
		goto ab
	}
	ie = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ie {
		goto ab
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ig
	if ig != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ab:
	ih = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ih {
		goto bE
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ii
	if ii != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bE:
	ij = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ij {
		goto bF
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ik
	if ik != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bF:
	il = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < il {
		goto bG
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = im
	if im != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bG:
	if bV != 0 {
		goto e2
	}
	dy = 0
	in = dy
	io = dy
	ip = dy
e0:
	iW = in
	iX = 0
	iY = 2756
	iZ = io
	i0 = ip
	goto a6
eY:
	dw = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(A)+12))
	h7 = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < h7 {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = h7 + 1
e3:
	h8 = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < h8 {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = h8 + 1
e4:
	h9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < h9 {
		goto bH
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ia
	if ia != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bH:
	bb = dw
	ib = 1
	ic = b + 80
	az = dx
	goto eZ
e2:
	iq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iq {
		j = k
		i = c
		d = bV
		h = e
		goto a
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ir
	if ir != 0 {
		j = k
		i = c
		d = bV
		h = e
		goto a
	}
	be = bV
	goto e
dt:
	iv = m.Env.PyErr_Occurred(m)
	a = m.M
	if iv == 0 {
		goto e5
	}
	oO = m.G13
	oP = *(*int32)(unsafe.Add(a, uint32(oO)))
	oQ = m.Env.PyErr_GivenExceptionMatches(m, iv, oP)
	a = m.M
	if oQ == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
e5:
	iw = Fn4947(m, bW)
	a = m.M
	if iw == 0 {
		goto av
	}
	Y = iw
	goto aZ
du:
	oU = m.Env.PyObject_GetAttr(m, Y, ix)
	a = m.M
	C = oU
	goto dv
dw:
	iA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < iA {
		goto bI
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = iB
	if iB != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bI:
	oV = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[10])))
	oW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iD = *(*int32)(unsafe.Add(a, uint32(oW)+72))
	if iD == 0 {
		goto e6
	}
	oX = m.T0[iD].(func(*base.Module, int32, int32) int32)(m, c, iC)
	a = m.M
	aB = oX
e7:
	if aB == 0 {
		aH = C
		aI = iz
		goto c
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	o0 = m.G27
	if oZ == o0 {
		goto e8
	}
	bc = C
	aC = 0
	iI = -2147483648
	iJ = a4
e9:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aC
	o1 = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[25])))
	if aD != 0 {
		goto fa
	}
	iT = aC
	iU = aB
	iV = bc
fb:
	iW = iT
	iX = iU
	iY = 2749
	iZ = 0
	i0 = iV
	goto a6
e6:
	oY = m.Env.PyObject_GetAttr(m, c, iC)
	a = m.M
	aB = oY
	goto e7
e8:
	dz = *(*int32)(unsafe.Add(a, uint32(C)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(C)+12))
	iE = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < iE {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = iE + 1
fc:
	iF = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < iF {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = iF + 1
fd:
	iG = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < iG {
		goto bJ
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = iH
	if iH != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bJ:
	bc = dz
	aC = dA
	iI = 1
	iJ = b + 80
	goto e9
fa:
	iK = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iK {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = iK + 1
fe:
	bX = m.Env.PyObject_Vectorcall(m, bc, iJ, iI, aD)
	a = m.M
	if aC == 0 {
		goto ac
	}
	iL = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < iL {
		goto ac
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = iM
	if iM != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ac:
	iN = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < iN {
		goto bK
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = iO
	if iO != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bK:
	iP = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iP {
		goto bL
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = iQ
	if iQ != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bL:
	iR = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < iR {
		goto bM
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = iS
	if iS != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bM:
	if bX != 0 {
		goto dK
	}
	dB = 0
	iT = dB
	iU = dB
	iV = dB
	goto fb
dH:
	i4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i4 == 0 {
		goto ff
	}
	o2 = m.G13
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	o4 = m.Env.PyErr_GivenExceptionMatches(m, i4, o3)
	a = m.M
	if o4 == 0 {
		goto a2
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ff:
	i5 = Fn4947(m, bW)
	a = m.M
	if i5 == 0 {
		goto a2
	}
	Z = i5
	goto a4
dI:
	o8 = m.Env.PyObject_GetAttr(m, Z, i6)
	a = m.M
	D = o8
	goto dJ
dE:
	pc = m.Env.PyObject_GetAttr(m, c, jb)
	a = m.M
	aE = pc
	goto dF
dG:
	pd = *(*int32)(unsafe.Add(a, uint32(D)+4))
	pe = m.G27
	if pd == pe {
		goto fg
	}
	aF = 0
	jh = -2147483648
	bd = D
	ji = a4
fh:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aF
	pf = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[25])))
	if aG == 0 {
		bf = aF
		bg = bd
		bh = bY
		bi = aE
		goto d
	}
	jj = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < jj {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = jj + 1
fi:
	b1 = m.Env.PyObject_Vectorcall(m, bd, ji, jh, aG)
	a = m.M
	if aF == 0 {
		goto ad
	}
	jk = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < jk {
		goto ad
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = jl
	if jl != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ad:
	jm = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jm {
		goto bN
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = jn
	if jn != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bN:
	jo = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < jo {
		goto bO
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = jp
	if jp != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bO:
	jq = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < jq {
		goto bP
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = jr
	if jr != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bP:
	if b1 != 0 {
		goto fj
	}
	aH = 0
	aI = bY
	goto c
fg:
	dI = *(*int32)(unsafe.Add(a, uint32(D)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	jd = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < jd {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = jd + 1
fk:
	je = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < je {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = je + 1
fl:
	jf = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < jf {
		goto bQ
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = jg
	if jg != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bQ:
	aF = dJ
	jh = 1
	bd = dI
	ji = b + 80
	goto fh
fj:
	js = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < js {
		j = k
		i = c
		d = b1
		h = e
		goto a
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jt
	if jt != 0 {
		j = k
		i = c
		d = b1
		h = e
		goto a
	}
	be = b1
	goto e
}
func Fn5974(m *base.Module, l0 int32) int32 {
	a := m.M
	var j2, b, j3, d2, j4, j5, j6, d3, d4, b9, cH, d5, d6, d7, d8, d9 int32
	var ea, cI, j7, j8, j9, ka, cJ, eb, cK, ec, kb, ed, cL, kc, ee, kd int32
	var ef, eg, eh, ei, ej, ek, el, cM, q, bC, em, en, cN, ke, kf, aX int32
	var ca, al, kg, kh, eo, ep, ki, eq, er, cO, bD, kj, kk, cP, cb, cQ int32
	var cR, cc, cd, cS, ce, cT, cU, kl, km, es, et, cf, kn, cg, eu, ev int32
	var ko, ew, ex, kp, v, ey, kq, ez, kr, eA, ks, eB, kt, eC, ku, eD int32
	var kv, eE, kw, eF, kx, eG, ky, eH, kz, eI, eJ, eK, cV, kA, kB, kC int32
	var eL, kD, kE, eM, bE, eN, eO, eP, eQ, kF, kG, eR, kH, kI, cW, kJ int32
	var eS, kK, kL, kM, cX, kN, kO, kP, kQ, cY, kR, kS, eT, kT, kU, kV int32
	var kW, kX, kY, am, kZ, k0, k1, ch, aY, eU, eV, k2, k3, k4, eW, eX int32
	var ci, k5, k6, cj, eY, k7, l, ck, eZ, e0, e1, ac, e2, aZ, e3, k8 int32
	var k9, la, e4, e5, a0, e6, lb, lc, ld, e7, e8, a1, e9, le, lf, lg int32
	var fa, fb, a2, fc, lh, li, lj, fd, fe, ff, fg, fh, lk, cZ, ll, an int32
	var fi, lm, fj, a3, fk, ln, lo, lp, fl, fm, fn, fo, fp, lq, c0, lr int32
	var ao, fq, ls, fr, a4, fs, lt, lu, lv, ft, fu, fv, fw, bF, lw, lx int32
	var ly, lz, c1, lA, n, cl, fx, fy, fz, ad, fA, a5, fB, lB, lC, lD int32
	var fC, fD, a6, fE, lE, lF, lG, fF, fG, a7, fH, lH, lI, lJ, fI, fJ int32
	var a8, fK, lK, lL, lM, fL, fM, fN, fO, cm, lN, lO, lP, c2, lQ, r int32
	var c3, fP, fQ, a9, fR, ba, fS, lR, lS, lT, fT, fU, bb, fV, lU, lV int32
	var lW, fW, fX, bc, fY, lX, lY, lZ, fZ, f0, f1, f2, c4, l1, l2, f3 int32
	var l3, ap, f4, l4, f5, bd, f6, l5, l6, l7, f7, f8, f9, ga, c5, l8 int32
	var l9, ma, mb, mc, md, ae, cn, c6, me, mf, be, mg, bf, gb, gc, bg int32
	var gd, ge, gf, gg, gh, gi, mh, mi, mj, gj, gk, c7, mk, ml, mm, mn int32
	var mo, mp, bh, gl, c8, i, gm, gn, gp, j, gq, gr, c9, I, p, da int32
	var gs, mq, mr, o, gt, ms, mt, gu, gv, w, gw, gx, mu, mv, mw, gy int32
	var gz, mx, my, mz, mA, mB, mC, gA, mD, mE, gB, gC, gD, gE, mF, mG int32
	var aq, mH, gF, gG, mI, mJ, mK, gH, gI, gJ, gK, gL, gM, gN, gO, x int32
	var gP, db, gQ, mL, mM, mN, dc, gR, mO, mP, mQ, bG, mR, mS, mT, mU int32
	var af, mV, bH, dd, gS, mW, mX, mY, gT, gU, mZ, m0, ag, m1, m2, bi int32
	var m3, bj, gV, gW, bk, gX, gY, gZ, g0, de, g1, k, g2, g3, g4, g int32
	var bI, g5, g6, h, co, df, g7, m4, m5, e, g8, m6, m7, g9, ha, J int32
	var hb, hc, m8, m9, na, dg, hd, nb, nc, nd, bJ, ne, nf, ng, nh, K int32
	var ni, bK, nj, nk, nl, he, nm, nn, hf, hg, hh, hi, hj, no, np, ar int32
	var ah, hk, hl, nq, nr, ns, bL, nt, nu, nv, nw, as, nx, bM, at, hm int32
	var hn, ho, hp, ny, nz, nA, hq, nB, nC, hr, hs, ht, hu, ai, hv, hw int32
	var nD, nE, nF, bN, nG, nH, nI, nJ, L, nK, bO, nL, nM, nN, hx, nO int32
	var nP, hy, hz, hA, hB, N, hC, hD, nQ, nR, nS, dh, hE, nT, nU, nV int32
	var bP, nW, nX, nY, nZ, O, n0, bQ, n1, n2, n3, hF, n4, n5, hG, hH int32
	var hI, hJ, P, hK, hL, n6, n7, n8, di, hM, n9, oa, ob, bR, oc, od int32
	var oe, of, Q, og, bS, oh, oi, oj, hN, ok, ol, hO, hP, hQ, hR, aj int32
	var hS, hT, om, on, oo, bT, op, oq, or, os, R, ot, bU, ou, ov, ow int32
	var hU, ox, oy, hV, hW, hX, hY, oz, oA, au, av, aw, dj, dk, dl, dm int32
	var dn, do, oB, hZ, h0, oC, oD, oE, h1, h2, h3, h4, h5, h6, h7, h8 int32
	var y, h9, ia, oF, oG, oH, ib, ic, oI, oJ, oK, dp, id, oL, oM, oN int32
	var bV, oO, oP, oQ, oR, S, oS, oT, dq, ie, bW, ig, ih, oU, oV, oW int32
	var ii, ij, ik, cp, oX, il, oY, oZ, f, bl, s, im, in, o0, o1, o2 int32
	var io, ip, o3, o4, o5, dr, iq, o6, o7, o8, bX, o9, pa, pb, pc, z int32
	var pd, pe, ds, ir, bY, pf, pg, ph, is, pi, pj, it, iu, iv, iw, dt int32
	var bZ, pk, pl, ax, ak, ix, iy, iz, pm, pn, po, b0, pp, pq, pr, ps int32
	var ay, pt, b1, az, iA, iB, iC, iD, pu, pv, pw, iE, px, py, iF, iG int32
	var iH, iI, du, b2, pz, pA, aA, T, iJ, iK, pB, pC, pD, dv, iL, pE int32
	var pF, pG, b3, pH, pI, pJ, pK, aB, pL, b4, aC, iM, iN, iO, iP, pM int32
	var pN, pO, iQ, pP, pQ, iR, iS, iT, iU, iV, pR, pS, iW, pT, aD, pU int32
	var iX, iY, pV, pW, pX, iZ, i0, i1, i2, bm, i3, i4, pY, pZ, p0, i5 int32
	var i6, dw, bn, bo, bp, bq, cq, dx, dy, br, bs, bt, bu, bv, bw, bx int32
	var i7, aE, aF, aG, dz, i8, dA, i9, ja, aH, aI, aJ, dB, dC, dD, dE int32
	var cr, aK, aL, aM, aN, aO, aP, dF, b5, b6, b7, b8, jb, jc, jd, je int32
	var jf, cs, jg, jh, ji, by, bz, bA, bB, ct, cu, cv, cw, cx, jj, t int32
	var u, A, B, C, D, dG, dH, dI, dJ, dK, jk, jl, jm, jn, jo, jp int32
	var jq, jr, js, jt, ju, jv, jw, jx, jy, E, F, G, dL, dM, dN, dO int32
	var jz, dP, dQ, dR, dS, dT, dU, dV, U, H, V, W, X, Y, Z, aa int32
	var ab, jA, jB, cy, cz, cA, cB, cC, cD, cE, cF, jC, jD, aQ, aR, aS int32
	var aT, aU, aV, aW, jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP int32
	var jQ, dW, dX, jR, jS, p1, p2, p3, dY, dZ, jT, jU, jV, jW, c, d int32
	var p4, jX, p5, p6, d0, jY, cG, p7, jZ, j0, p8, p9, qa, qb, qc, qd int32
	var j1, d1 int32
	var qe int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kb, mH, mV, ni, nx, nK, n0, og, ot, oB, oS, pd, pt, pL, pU
	j2 = m.G0
	b = j2 - 256
	m.G0 = b
	j3 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[27])))
	if d2 == 0 {
		goto bj
	}
	if d2 != l0 {
		goto bk
	}
	d1 = 0
Q:
	m.G0 = b + 256
	return d1
bj:
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < d3 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d3 + 1
bl:
	d4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[27]))) = l0
	b9 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[28]))) = b9
	cH = 0
	if b9 != 0 {
		goto bm
	}
	c = cH
	d = 1
a:
	p4 = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[27])))
	if jX == 0 {
		goto bn
	}
	p5 = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[28])))
	if c^1|base.B2i32(p6 == 0) != 0 {
		cG = jX
		goto bo
	}
	d0 = m.G1
	Fn5991(m, d0+20327, d, d0+1799)
	a = m.M
	jY = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[27])))
	if jY == 0 {
		goto g
	}
	cG = jY
bo:
	p7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[27]))) = 0
	jZ = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < jZ {
		goto g
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = j0
	if j0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
g:
	qc = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[27])))
	if qd != 0 {
		goto bp
	}
	j1 = -1
bq:
	d1 = j1
	goto Q
bk:
	j4 = m.G1
	j5 = m.G6
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	m.Env.PyErr_SetString(m, j6, j4+117543)
	a = m.M
	d1 = -1
	goto Q
bm:
	d5 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < d5 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = d5 + 1
br:
	d6 = m.G1
	d7 = m.Env.PyImport_AddModuleRef(m, d6+19450)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[29]))) = d7
	if d7 == 0 {
		c = cH
		d = 1
		goto a
	}
	d8 = m.G1
	d9 = m.Env.PyImport_AddModuleRef(m, d8+62459)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[30]))) = d9
	if d9 == 0 {
		c = cH
		d = 1
		goto a
	}
	ea = 0
	cI = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[27])))
	j8 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[29])))
	j9 = m.Env.PyObject_SetAttrString(m, j7, cI+93996, j8)
	a = m.M
	if !(ea <= j9) {
		c = ea
		d = 1
		goto a
	}
	ka = m.G7
	cJ = *(*int32)(unsafe.Add(a, uint32(ka)))
	if cJ&-65536 == 51314688 {
		goto bs
	}
	eb = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(cJ) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(cJ)>>(uint(eb)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	cK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cK + 20332
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cK + 53884
	ec = b + 48
	kb = m.Env.PyOS_snprintf(m, ec, int32(200), cK+71310, b+eb)
	a = m.M
	ed = 1
	cL = 0
	kc = m.Env.PyErr_WarnEx(m, cL, ec, ed)
	a = m.M
	if kc < cL {
		c = cL
		d = ed
		goto a
	}
bs:
	ee = 0
	kd = m.G1
	ef = m.Env.PyTuple_New(m, ee)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[31]))) = ef
	if ef == 0 {
		c = ee
		d = 1
		goto a
	}
	eg = 0
	eh = m.G1
	ei = m.Env.PyBytes_FromStringAndSize(m, eh+122704, eg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[32]))) = ei
	if ei == 0 {
		c = eg
		d = 1
		goto a
	}
	ej = 0
	ek = m.G1
	el = m.Env.PyUnicode_FromStringAndSize(m, ek+122704, ej)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[33]))) = el
	if el == 0 {
		c = ej
		d = 1
		goto a
	}
	cM = 0
	q = m.Env.PyBytes_FromStringAndSize(m, cM, int32(6784))
	a = m.M
	if q == cM {
		c = cM
		d = 1
		goto a
	}
	bC = q + 16
	em = 0
	en = em
	cN = em
bt:
	ke = m.G1
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(ke+411472+cN))))
	aX = en
	ca = kf | 65280
	al = cN + 1
bu:
	if ca&1 == 0 {
		goto bv
	}
	kg = m.G1
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(kg+411472+al))))
	*(*uint8)(unsafe.Add(a, uint32(bC+aX))) = uint8(kh)
	eo = 1
	cc = aX + eo
	cd = al + eo
bw:
	if 6784 <= uint32(cc) {
		goto bx
	}
	if ca&512 == 0 {
		en = cc
		cN = cd
		goto bt
	}
	aX = cc
	ca = int32(uint32(ca) >> 1)
	al = cd
	goto bu
bx:
	if cd != 3838 {
		goto by
	}
	cS = 0
	ce = cS
	cT = cS
	cU = cS
bz:
	kl = m.G1
	km = int32(*(*uint16)(unsafe.Add(a, uint32(kl+410960+ce))))
	es = km & 4095
	et = 0
	cf = m.Env.PyUnicode_DecodeUTF8(m, bC+cT, es, et)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cf
	if cf == et {
		cg = cf
		goto R
	}
	if uint32(cU) < 19 {
		cg = cf
		goto R
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	kn = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cg = kn
R:
	if cg != 0 {
		goto bA
	}
	eu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eu {
		goto s
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ev
	if ev != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	c = 0
	d = 1
	goto a
bv:
	ep = al + 2
	ki = m.G1
	eq = ki + 411472 + al
	er = int32(*(*int8)(unsafe.Add(a, uint32(eq))))
	cO = er & 255
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(eq+1))))
	if er <= -1 {
		goto bB
	}
	cP = ep
	cb = bD
	cQ = cO
S:
	cR = cb + 3
	if cR == 0 {
		goto bC
	}
	base.MemoryCopy(m, bC+aX, bC+(aX-(cQ+cb))+-3, cR)
bC:
	cc = cR + aX
	cd = cP
	goto bw
bB:
	if !(base.I32_extend8_s(bD) < 0) {
		cP = ep
		cb = bD & 31
		cQ = bD<<2&384 + cO
		goto S
	}
	kj = m.G1
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(kj+411472+al+2))))
	cP = al + 3
	cb = kk
	cQ = bD<<7&16256 + cO
	goto S
T:
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	c = jV
	d = jW
	goto a
by:
	p1 = m.G1
	p2 = m.G6
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	m.Env.PyErr_SetString(m, p3, p1+70322)
	a = m.M
	dY = 0
	dZ = 1
	jT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < jT {
		c = dY
		d = dZ
		goto a
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = jU
	if jU != 0 {
		c = dY
		d = dZ
		goto a
	}
	jV = dY
	jW = dZ
	goto T
bD:
	kp = m.G1
	v = bC + ew
	ey = m.Env.PyBytes_FromStringAndSize(m, v, int32(59))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[34]))) = ey
	if ey == 0 {
		goto c
	}
	kq = m.G1
	ez = m.Env.PyBytes_FromStringAndSize(m, v+59, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[35]))) = ez
	if ez == 0 {
		goto c
	}
	kr = m.G1
	eA = m.Env.PyBytes_FromStringAndSize(m, v+66, int32(214))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[36]))) = eA
	if eA == 0 {
		goto c
	}
	ks = m.G1
	eB = m.Env.PyBytes_FromStringAndSize(m, v+280, int32(49))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[37]))) = eB
	if eB == 0 {
		goto c
	}
	kt = m.G1
	eC = m.Env.PyBytes_FromStringAndSize(m, v+329, int32(133))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[38]))) = eC
	if eC == 0 {
		goto c
	}
	ku = m.G1
	eD = m.Env.PyBytes_FromStringAndSize(m, v+462, int32(56))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[39]))) = eD
	if eD == 0 {
		goto c
	}
	kv = m.G1
	eE = m.Env.PyBytes_FromStringAndSize(m, v+518, int32(16))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[40]))) = eE
	if eE == 0 {
		goto c
	}
	kw = m.G1
	eF = m.Env.PyBytes_FromStringAndSize(m, v+534, int32(16))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[41]))) = eF
	if eF == 0 {
		goto c
	}
	kx = m.G1
	eG = m.Env.PyBytes_FromStringAndSize(m, v+550, int32(18))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[42]))) = eG
	if eG == 0 {
		goto c
	}
	ky = m.G1
	eH = m.Env.PyBytes_FromStringAndSize(m, v+568, int32(18))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[43]))) = eH
	if eH == 0 {
		goto c
	}
	kz = m.G1
	eI = m.Env.PyBytes_FromStringAndSize(m, v+586, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[44]))) = eI
	if eI == 0 {
		goto c
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eJ {
		goto U
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eK
	if eK != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
U:
	cV = 172
bE:
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA+953844+cV)))
	kC = m.Env.PyObject_Hash(m, kB)
	a = m.M
	if kC == -1 {
		goto s
	}
	eL = cV + 4
	if eL != 724 {
		cV = eL
		goto bE
	}
	kD = m.Env.PyErr_Occurred(m)
	a = m.M
	if kD != 0 {
		goto d
	}
	kE = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = kE
	eM = 1
	bE = m.Env.PyTuple_Pack(m, eM, b)
	a = m.M
	if bE == 0 {
		goto bF
	}
	eN = m.G1
	eO = Fn5975(m, 0, eN+818176, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[45]))) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < eP {
		eR = eO
		goto bG
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = eQ
	if eQ != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bH:
	kF = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[45])))
	eR = kG
bG:
	if eR != 0 {
		goto V
	}
bF:
	kH = m.Env.PyErr_Occurred(m)
	a = m.M
	if kH == 0 {
		goto V
	}
	c = 1
	d = eM
	goto a
bA:
	ko = m.G1
	*(*int32)(unsafe.Add(a, uint32(ko+953844+ce+172))) = cg
	ew = cT + es
	ex = cU + 1
	if ex != 127 {
		ce = ce + 4
		cT = ew
		cU = ex
		goto bz
	}
	goto bD
c:
	dW = 0
	dX = 1
	jR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < jR {
		c = dW
		d = dX
		goto a
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = jS
	if jS == 0 {
		jV = dW
		jW = dX
		goto T
	}
	c = dW
	d = dX
	goto a
d:
	jQ = 1
	c = jQ
	d = jQ
	goto a
V:
	kI = m.Env.PyErr_Occurred(m)
	a = m.M
	if kI != 0 {
		goto d
	}
	cW = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[45])))
	eS = Fn5975(m, kJ, cW+818264, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[46]))) = eS
	if eS != 0 {
		goto bI
	}
	kK = m.Env.PyErr_Occurred(m)
	a = m.M
	if kK != 0 {
		goto d
	}
bI:
	kL = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[47])))
	if kM == 0 {
		goto bJ
	}
	cX = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[27])))
	kO = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[48])))
	kP = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[49])))
	kQ = m.Env.PyObject_SetAttr(m, kN, kO, kP)
	a = m.M
	if kQ < 0 {
		goto d
	}
bJ:
	cY = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cY == 0 {
		goto d
	}
	kR = m.G1
	kS = m.Env.PyDict_GetItemString(m, cY, kR+20332)
	a = m.M
	if kS != 0 {
		goto bK
	}
	eT = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[27])))
	kU = m.Env.PyDict_SetItemString(m, cY, eT+20332, kT)
	a = m.M
	if kU < 0 {
		goto d
	}
bK:
	kV = Fn5976(m)
	a = m.M
	if kV < 0 {
		goto d
	}
	kW = Fn5977(m)
	a = m.M
	if kW < 0 {
		goto d
	}
	kX = Fn5978(m)
	a = m.M
	if kX < 0 {
		goto d
	}
	kY = Fn5979(m)
	a = m.M
	if kY < 0 {
		goto d
	}
	am = 1
	kZ = Fn5980(m)
	a = m.M
	if !(0 <= kZ) {
		c = am
		d = 1
		goto a
	}
	k0 = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[50])))
	ch = 0
	aY = Fn5981(m, k1, ch, ch, ch, ch)
	a = m.M
	if aY == 0 {
		c = am
		d = 3
		goto a
	}
	eU = 0
	eV = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[28])))
	k3 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[50])))
	k4 = m.Env.PyDict_SetItem(m, k2, k3, aY)
	a = m.M
	if eU <= k4 {
		goto bL
	}
	E = 3
	F = aY
	G = eU
f:
	dL = E
	dM = F
	dN = G
	dO = 0
W:
	jz = 0
	dP = dL
	dQ = dM
	dR = dN
	dS = dO
	dT = jz
	dU = jz
X:
	dV = 0
	U = dP
	H = dQ
	V = dV
	W = dR
	X = dV
	Y = dV
	Z = dS
	aa = dT
	ab = dU
h:
	jA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jA {
		goto Y
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = jB
	if jB != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Y:
	if Y == 0 {
		aQ = U
		aR = V
		aS = W
		aT = X
		aU = Z
		aV = aa
		aW = ab
		goto t
	}
	cy = U
	cz = V
	cA = W
	cB = X
	cC = Y
	cD = Z
	cE = aa
	cF = ab
bM:
	jC = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < jC {
		aQ = cy
		aR = cz
		aS = cA
		aT = cB
		aU = cD
		aV = cE
		aW = cF
		goto t
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = jD
	if jD != 0 {
		aQ = cy
		aR = cz
		aS = cA
		aT = cB
		aU = cD
		aV = cE
		aW = cF
		goto t
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
	aQ = cy
	aR = cz
	aS = cA
	aT = cB
	aU = cD
	aV = cE
	aW = cF
t:
	if aT == 0 {
		goto u
	}
	jE = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < jE {
		goto u
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = jF
	if jF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
u:
	if aR == 0 {
		goto v
	}
	jG = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < jG {
		goto v
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = jH
	if jH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
v:
	if aW == 0 {
		goto w
	}
	jI = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < jI {
		goto w
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = jJ
	if jJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
w:
	if aV == 0 {
		goto x
	}
	jK = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < jK {
		goto x
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = jL
	if jL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
x:
	if aU == 0 {
		goto y
	}
	jM = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < jM {
		goto y
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = jN
	if jN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
y:
	if aS == 0 {
		c = am
		d = aQ
		goto a
	}
	jO = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jO {
		c = am
		d = aQ
		goto a
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = jP
	if jP != 0 {
		c = am
		d = aQ
		goto a
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	c = am
	d = aQ
	goto a
bL:
	eW = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eW {
		goto Z
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eX
	if eX != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
Z:
	ci = m.G1
	qe = *(*int64)(unsafe.Add(a, uint32(ci)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = qe
	k5 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k5
	k6 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k6
	cj = 0
	eY = 4
	k7 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[54])))
	l = Fn5981(m, k7, b+48, eY, cj, cj)
	a = m.M
	if l == cj {
		c = am
		d = eY
		goto a
	}
	ck = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[53])))
	e0 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[52])))
	e1 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[55])))
	ac = 4
	e2 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[51])))
	aZ = Fn5982(m, l, e2)
	a = m.M
	if aZ == 0 {
		E = ac
		F = l
		G = cj
		goto f
	}
	e3 = 0
	k8 = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[28])))
	la = m.Env.PyDict_SetItem(m, k9, e2, aZ)
	a = m.M
	if la < e3 {
		A = ac
		B = l
		C = e3
		D = aZ
		goto e
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e4 {
		goto aa
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e5
	if e5 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aa:
	a0 = Fn5982(m, l, e1)
	a = m.M
	if a0 == 0 {
		t = ac
		u = l
		goto b
	}
	e6 = 0
	lb = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[28])))
	ld = m.Env.PyDict_SetItem(m, lc, e1, a0)
	a = m.M
	if ld < e6 {
		A = ac
		B = l
		C = e6
		D = a0
		goto e
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e7 {
		goto ab
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = e8
	if e8 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ab:
	a1 = Fn5982(m, l, e0)
	a = m.M
	if a1 == 0 {
		t = ac
		u = l
		goto b
	}
	e9 = 0
	le = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[28])))
	lg = m.Env.PyDict_SetItem(m, lf, e0, a1)
	a = m.M
	if lg < e9 {
		A = ac
		B = l
		C = e9
		D = a1
		goto e
	}
	fa = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fa {
		goto ac
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fb
	if fb != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
ac:
	a2 = Fn5982(m, l, eZ)
	a = m.M
	if a2 == 0 {
		t = ac
		u = l
		goto b
	}
	fc = 0
	lh = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[28])))
	lj = m.Env.PyDict_SetItem(m, li, eZ, a2)
	a = m.M
	if lj < fc {
		bn = ac
		bo = l
		bp = a2
		bq = fc
		goto l
	}
	fd = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fd {
		goto ad
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fe
	if fe != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
ad:
	ff = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ff {
		goto ae
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fg
	if fg != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ae:
	fh = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lk
	cZ = 0
	ll = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[57])))
	an = Fn5981(m, ll, b+48, 1, cZ, cZ)
	a = m.M
	if an != 0 {
		goto bN
	}
	c = 1
	d = 5
	goto a
af:
	U = jr
	H = js
	V = jt
	W = ju
	X = 0
	Y = jv
	Z = jw
	aa = jx
	ab = jy
	goto h
ag:
	jq = 0
	jr = jk
	js = jl
	jt = jq
	ju = jm
	jv = jn
	jw = jo
	jx = jp
	jy = jq
	goto af
z:
	jk = dG
	jl = dH
	jm = dI
	jn = dJ
	jo = dK
	jp = 0
	goto ag
e:
	dG = A
	dH = B
	dI = C
	dJ = D
	dK = 0
	goto z
b:
	E = t
	F = u
	G = 0
	goto f
q:
	jj = 0
	jk = cu
	jl = cv
	jm = jj
	jn = cw
	jo = jj
	jp = cx
	goto ag
m:
	ct = 0
	cy = by
	cz = bz
	cA = ct
	cB = bA
	cC = bB
	cD = ct
	cE = ct
	cF = ct
	goto bM
ah:
	by = jg
	bz = jh
	bA = 0
	bB = ji
	goto m
ai:
	cs = 0
	U = jb
	H = jc
	V = cs
	W = jd
	X = je
	Y = cs
	Z = jf
	aa = cs
	ab = cs
	goto h
p:
	jb = b5
	jc = b6
	jd = 0
	je = b7
	jf = b8
	goto ai
i:
	dF = 0
	U = aK
	H = aL
	V = aM
	W = dF
	X = aN
	Y = aO
	Z = aP
	aa = dF
	ab = dF
	goto h
A:
	cr = 0
	jr = dB
	js = dC
	jt = dD
	ju = cr
	jv = dE
	jw = cr
	jx = cr
	jy = cr
	goto af
j:
	dL = aH
	dM = aI
	dN = 0
	dO = aJ
	goto W
aj:
	jg = 68
	jh = i9
	ji = ja
	goto ah
B:
	aK = 88
	aL = h
	aM = J
	aN = e
	aO = g
	aP = dA
	goto i
ak:
	i8 = 0
	U = 91
	H = h
	V = i8
	W = i8
	X = e
	Y = g
	Z = ah
	aa = ar
	ab = hk
	goto h
k:
	dz = 0
	U = aE
	H = h
	V = dz
	W = dz
	X = e
	Y = g
	Z = aF
	aa = dz
	ab = aG
	goto h
al:
	aE = 100
	aF = hv
	aG = ai
	goto k
n:
	i7 = 0
	U = br
	H = bs
	V = i7
	W = bt
	X = bu
	Y = bv
	Z = bw
	aa = bx
	ab = i7
	goto h
C:
	br = 103
	bs = h
	bt = 0
	bu = e
	bv = g
	bw = dy
	bx = N
	goto n
D:
	aE = 106
	aF = dx
	aG = P
	goto k
am:
	br = 109
	bs = h
	bt = 0
	bu = e
	bv = g
	bw = hS
	bx = aj
	goto n
r:
	by = 113
	bz = 0
	bA = cq
	bB = y
	goto m
l:
	dG = bn
	dH = bo
	dI = 0
	dJ = bp
	dK = bq
	goto z
bN:
	fi = 5
	lm = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[56])))
	a3 = Fn5982(m, an, fj)
	a = m.M
	if a3 == 0 {
		E = fi
		F = an
		G = cZ
		goto f
	}
	fk = 0
	ln = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[28])))
	lp = m.Env.PyDict_SetItem(m, lo, fj, a3)
	a = m.M
	if lp < fk {
		bn = fi
		bo = an
		bp = a3
		bq = fk
		goto l
	}
	fl = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fl {
		goto an
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fm
	if fm != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
an:
	fn = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fn {
		goto ao
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fo
	if fo != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ao:
	fp = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lq
	c0 = 0
	lr = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[59])))
	ao = Fn5981(m, lr, b+48, 1, c0, c0)
	a = m.M
	if ao == 0 {
		c = 1
		d = 6
		goto a
	}
	fq = 6
	ls = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[58])))
	a4 = Fn5982(m, ao, fr)
	a = m.M
	if a4 == 0 {
		E = fq
		F = ao
		G = c0
		goto f
	}
	fs = 0
	lt = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[28])))
	lv = m.Env.PyDict_SetItem(m, lu, fr, a4)
	a = m.M
	if lv < fs {
		cu = fq
		cv = ao
		cw = a4
		cx = fs
		goto q
	}
	ft = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ft {
		goto ap
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fu
	if fu != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ap:
	fv = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fv {
		goto aq
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fw
	if fw != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aq:
	bF = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lw
	lx = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lx
	ly = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ly
	lz = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = lz
	c1 = 0
	lA = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[64])))
	n = Fn5981(m, lA, b+48, 4, c1, c1)
	a = m.M
	if n == 0 {
		c = 1
		d = 7
		goto a
	}
	cl = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[63])))
	fy = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[62])))
	fz = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[61])))
	ad = 7
	fA = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[60])))
	a5 = Fn5982(m, n, fA)
	a = m.M
	if a5 == 0 {
		E = ad
		F = n
		G = c1
		goto f
	}
	fB = 0
	lB = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[28])))
	lD = m.Env.PyDict_SetItem(m, lC, fA, a5)
	a = m.M
	if lD < fB {
		A = ad
		B = n
		C = fB
		D = a5
		goto e
	}
	fC = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fC {
		goto ar
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fD
	if fD != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
ar:
	a6 = Fn5982(m, n, fz)
	a = m.M
	if a6 == 0 {
		t = ad
		u = n
		goto b
	}
	fE = 0
	lE = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[28])))
	lG = m.Env.PyDict_SetItem(m, lF, fz, a6)
	a = m.M
	if lG < fE {
		A = ad
		B = n
		C = fE
		D = a6
		goto e
	}
	fF = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fF {
		goto as
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fG
	if fG != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
as:
	a7 = Fn5982(m, n, fy)
	a = m.M
	if a7 == 0 {
		t = ad
		u = n
		goto b
	}
	fH = 0
	lH = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[28])))
	lJ = m.Env.PyDict_SetItem(m, lI, fy, a7)
	a = m.M
	if lJ < fH {
		A = ad
		B = n
		C = fH
		D = a7
		goto e
	}
	fI = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fI {
		goto at
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fJ
	if fJ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
at:
	a8 = Fn5982(m, n, fx)
	a = m.M
	if a8 == 0 {
		t = ad
		u = n
		goto b
	}
	fK = 0
	lK = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[28])))
	lM = m.Env.PyDict_SetItem(m, lL, fx, a8)
	a = m.M
	if lM < fK {
		cu = ad
		cv = n
		cw = a8
		cx = fK
		goto q
	}
	fL = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fL {
		goto au
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fM
	if fM != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
au:
	fN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fN {
		goto av
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fO
	if fO != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
av:
	cm = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lN
	lO = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lO
	lP = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lP
	c2 = 0
	lQ = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[68])))
	r = Fn5981(m, lQ, b+48, 3, c2, c2)
	a = m.M
	if r == 0 {
		c = 1
		d = 9
		goto a
	}
	c3 = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[67])))
	fQ = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[66])))
	a9 = 9
	fR = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[65])))
	ba = Fn5982(m, r, fR)
	a = m.M
	if ba == 0 {
		E = a9
		F = r
		G = c2
		goto f
	}
	fS = 0
	lR = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[28])))
	lT = m.Env.PyDict_SetItem(m, lS, fR, ba)
	a = m.M
	if lT < fS {
		A = a9
		B = r
		C = fS
		D = ba
		goto e
	}
	fT = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fT {
		goto aw
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fU
	if fU != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aw:
	bb = Fn5982(m, r, fQ)
	a = m.M
	if bb == 0 {
		t = a9
		u = r
		goto b
	}
	fV = 0
	lU = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[28])))
	lW = m.Env.PyDict_SetItem(m, lV, fQ, bb)
	a = m.M
	if lW < fV {
		A = a9
		B = r
		C = fV
		D = bb
		goto e
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fW {
		goto ax
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fX
	if fX != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ax:
	bc = Fn5982(m, r, fP)
	a = m.M
	if bc == 0 {
		t = a9
		u = r
		goto b
	}
	fY = 0
	lX = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[28])))
	lZ = m.Env.PyDict_SetItem(m, lY, fP, bc)
	a = m.M
	if lZ < fY {
		cu = a9
		cv = r
		cw = bc
		cx = fY
		goto q
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fZ {
		goto ay
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = f0
	if f0 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ay:
	f1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < f1 {
		goto az
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = f2
	if f2 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
az:
	c4 = m.G1
	l1 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	l2 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[70])))
	f3 = 1
	l3 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[71])))
	ap = Fn5981(m, l2, b+48, f3, l3, f3)
	a = m.M
	if ap == 0 {
		c = 1
		d = 11
		goto a
	}
	f4 = 11
	l4 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[69])))
	bd = Fn5982(m, ap, f5)
	a = m.M
	if bd == 0 {
		t = f4
		u = ap
		goto b
	}
	f6 = 0
	l5 = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[28])))
	l7 = m.Env.PyDict_SetItem(m, l6, f5, bd)
	a = m.M
	if l7 < f6 {
		cu = f4
		cv = ap
		cw = bd
		cx = f6
		goto q
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < f7 {
		goto aA
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = f8
	if f8 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aA:
	f9 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < f9 {
		goto aB
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ga
	if ga != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aB:
	c5 = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[28])))
	l9 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[72])))
	ma = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[73])))
	mb = m.Env.PyDict_SetItem(m, l8, l9, ma)
	a = m.M
	if !(0 <= mb) {
		c = 1
		d = 13
		goto a
	}
	mc = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[53])))
	ae = Fn5983(m, md)
	a = m.M
	if ae == 0 {
		c = 1
		d = 20
		goto a
	}
	cn = 0
	c6 = 20
	me = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[60])))
	be = Fn5983(m, mf)
	a = m.M
	if be == cn {
		E = c6
		F = ae
		G = cn
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = be
	mg = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mg
	bf = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if bf == 0 {
		A = c6
		B = ae
		C = cn
		D = be
		goto e
	}
	gb = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gb {
		goto aC
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gc
	if gc != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aC:
	bg = Fn5984(m, ae, bf)
	a = m.M
	if bg == 0 {
		jb = c6
		jc = ae
		jd = cn
		je = bf
		jf = 0
		goto ai
	}
	gd = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gd {
		goto aD
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ge
	if ge != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aD:
	gf = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gf {
		goto aE
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gg
	if gg != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aE:
	gh = 0
	gi = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[28])))
	mi = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[74])))
	mj = m.Env.PyDict_SetItem(m, mh, mi, bg)
	a = m.M
	if !(gh <= mj) {
		by = 20
		bz = 0
		bA = gh
		bB = bg
		goto m
	}
	gj = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gj {
		goto aF
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gk
	if gk != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aF:
	c7 = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[28])))
	ml = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[75])))
	mm = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[76])))
	mn = m.Env.PyDict_SetItem(m, mk, ml, mm)
	a = m.M
	if !(0 <= mn) {
		c = 1
		d = 29
		goto a
	}
	mo = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[61])))
	bh = Fn5983(m, mp)
	a = m.M
	if bh == 0 {
		c = 1
		d = 32
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bh
	gl = 32
	c8 = 0
	i = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if i == c8 {
		jg = gl
		jh = c8
		ji = bh
		goto ah
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gm {
		goto aG
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gn
	if gn != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aG:
	gp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gp {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gp + 1
bO:
	j = Fn5985(m, i)
	a = m.M
	if j == 0 {
		by = gl
		bz = c8
		bA = i
		bB = i
		goto m
	}
	gq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gq {
		goto aH
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gr
	if gr != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aH:
	c9 = 0
	I = 32
	p = Fn5986(m, j)
	a = m.M
	if p == c9 {
		b5 = I
		b6 = j
		b7 = i
		b8 = c9
		goto p
	}
	da = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[77])))
	mq = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[78])))
	mr = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[79])))
	o = Fn5987(m, p, j, gs, gs, mq, mr)
	a = m.M
	if o != 0 {
		goto bP
	}
	dj = I
	dk = j
	dl = 0
	dm = i
	dn = p
	do = c9
aI:
	br = dj
	bs = dk
	bt = dl
	bu = dm
	bv = dn
	bw = do
	bx = 0
	goto n
bQ:
	oB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	hZ = 0
	h0 = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[28])))
	oD = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[80])))
	oE = m.Env.PyDict_SetItem(m, oC, oD, au)
	a = m.M
	if oE < hZ {
		aE = co
		aF = hZ
		aG = au
		goto k
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < h1 {
		goto aJ
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = h2
	if h2 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aJ:
	h3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h3 {
		goto aK
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = h4
	if h4 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aK:
	h5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < h5 {
		goto aL
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = h6
	if h6 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aL:
	h7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h7 {
		goto aM
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = h8
	if h8 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aM:
	y = m.Env.PyDict_New(m)
	a = m.M
	if y != 0 {
		goto bR
	}
	c = 1
	d = 113
	goto a
bP:
	if j == i {
		goto bS
	}
	gt = 0
	ms = m.G1
	mt = m.Env.PyDict_SetItemString(m, o, ms+95045, i)
	a = m.M
	if mt < gt {
		aK = I
		aL = j
		aM = o
		aN = i
		aO = p
		aP = gt
		goto i
	}
bS:
	gu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gu {
		goto aN
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gv
	if gv != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aN:
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		dB = I
		dC = j
		dD = o
		dE = p
		goto A
	}
	gw = 0
	gx = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[81])))
	mv = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[72])))
	mw = m.Env.PyDict_SetItem(m, w, mu, mv)
	a = m.M
	if mw < gw {
		aK = I
		aL = j
		aM = o
		aN = w
		aO = p
		aP = gw
		goto i
	}
	gy = 0
	gz = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[82])))
	my = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[74])))
	mz = m.Env.PyDict_SetItem(m, w, mx, my)
	a = m.M
	if mz < gy {
		aK = I
		aL = j
		aM = o
		aN = w
		aO = p
		aP = gy
		goto i
	}
	mA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	mB = m.G9
	mC = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[83])))
	if mA != mB {
		goto bT
	}
	mD = m.Env.PyDict_SetItem(m, o, gA, w)
	a = m.M
	gB = mD
bU:
	gC = 0
	if gB < gC {
		aK = I
		aL = j
		aM = o
		aN = w
		aO = p
		aP = gC
		goto i
	}
	gD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gD {
		goto aO
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gE
	if gE != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aO:
	mF = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[77])))
	aq = Fn5988(m, p, mG, j, o)
	a = m.M
	if aq == 0 {
		dB = I
		dC = j
		dD = o
		dE = p
		goto A
	}
	mH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	gF = 0
	gG = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[28])))
	mJ = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[77])))
	mK = m.Env.PyDict_SetItem(m, mI, mJ, aq)
	a = m.M
	if mK < gF {
		aK = I
		aL = j
		aM = o
		aN = aq
		aO = p
		aP = gF
		goto i
	}
	gH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gH {
		goto aP
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gI
	if gI != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aP:
	gJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gJ {
		goto aQ
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gK
	if gK != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aQ:
	gL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gL {
		goto aR
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gM
	if gM != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aR:
	gN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gN {
		goto aS
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gO
	if gO != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aS:
	x = m.Env.PyDict_New(m)
	a = m.M
	if x != 0 {
		goto bV
	}
	c = 1
	d = 50
	goto a
bT:
	mE = m.Env.PyObject_SetItem(m, o, gA, w)
	a = m.M
	gB = mE
	goto bU
bV:
	gP = 0
	db = 50
	gQ = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[84])))
	mM = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[60])))
	mN = m.Env.PyDict_SetItem(m, x, mL, mM)
	a = m.M
	if mN < gP {
		aH = db
		aI = x
		aJ = gP
		goto j
	}
	dc = 0
	gR = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[85])))
	mP = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[73])))
	mQ = m.Env.PyDict_SetItem(m, x, mO, mP)
	a = m.M
	if mQ < dc {
		aH = db
		aI = x
		aJ = dc
		goto j
	}
	bG = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[86])))
	mS = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[78])))
	mT = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[28])))
	mU = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[87])))
	af = Fn5989(m, bG+818000, mR, mS, mT, mU)
	a = m.M
	if af == 0 {
		aH = db
		aI = x
		aJ = dc
		goto j
	}
	mV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+76)) = x
	bH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bH {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bH + 1
	if bH == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bH
	if bH != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
E:
	dd = 0
	gS = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[28])))
	mX = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[86])))
	mY = m.Env.PyDict_SetItem(m, mW, mX, af)
	a = m.M
	if !(dd <= mY) {
		by = 50
		bz = 0
		bA = dd
		bB = af
		goto m
	}
	gT = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gT {
		goto aT
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gU
	if gU != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aT:
	mZ = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[53])))
	ag = Fn5983(m, m0)
	a = m.M
	if ag == 0 {
		c = 1
		d = 68
		goto a
	}
	m1 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[60])))
	bi = Fn5983(m, m2)
	a = m.M
	if bi == 0 {
		by = 68
		bz = 0
		bA = dd
		bB = ag
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bi
	m3 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = m3
	bj = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if bj == 0 {
		A = 68
		B = bi
		C = 0
		D = ag
		goto e
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gV {
		goto aU
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gW
	if gW != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aU:
	bk = Fn5984(m, ag, bj)
	a = m.M
	if bk == 0 {
		i9 = bj
		ja = ag
		goto aj
	}
	gX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gX {
		goto aV
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gY
	if gY != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aV:
	gZ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gZ {
		goto aW
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = g0
	if g0 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bk
	de = 0
	g1 = 68
	k = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if k == de {
		aH = g1
		aI = bk
		aJ = de
		goto j
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < g2 {
		goto aX
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = g3
	if g3 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aX:
	g4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < g4 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = g4 + 1
bW:
	g = Fn5985(m, k)
	a = m.M
	if g == 0 {
		bI = 0
		U = g1
		H = k
		V = k
		W = bI
		X = bI
		Y = bI
		Z = de
		aa = bI
		ab = bI
		goto h
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < g5 {
		goto aY
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = g6
	if g6 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aY:
	h = Fn5986(m, g)
	a = m.M
	if h == 0 {
		i9 = k
		ja = g
		goto aj
	}
	co = 68
	df = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[80])))
	m4 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[78])))
	m5 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[88])))
	e = Fn5987(m, h, g, g7, g7, m4, m5)
	a = m.M
	if e == 0 {
		dB = co
		dC = h
		dD = k
		dE = g
		goto A
	}
	if g == k {
		goto bX
	}
	g8 = 0
	m6 = m.G1
	m7 = m.Env.PyDict_SetItemString(m, e, m6+95045, k)
	a = m.M
	if m7 < g8 {
		aK = co
		aL = h
		aM = k
		aN = e
		aO = g
		aP = g8
		goto i
	}
bX:
	g9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < g9 {
		goto aZ
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ha
	if ha != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aZ:
	J = m.Env.PyDict_New(m)
	a = m.M
	if J != 0 {
		goto bY
	}
	av = 88
	aw = 0
o:
	dj = av
	dk = h
	dl = aw
	dm = e
	dn = g
	do = 0
	goto aI
bY:
	hb = 0
	hc = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[89])))
	m9 = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[74])))
	na = m.Env.PyDict_SetItem(m, J, m8, m9)
	a = m.M
	if na < hb {
		dA = hb
		goto B
	}
	dg = 0
	hd = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[85])))
	nc = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[90])))
	nd = m.Env.PyDict_SetItem(m, J, nb, nc)
	a = m.M
	if nd < dg {
		dA = dg
		goto B
	}
	bJ = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[91])))
	nf = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[78])))
	ng = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[28])))
	nh = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[92])))
	K = Fn5989(m, bJ+818016, ne, nf, ng, nh)
	a = m.M
	if K == 0 {
		dA = dg
		goto B
	}
	ni = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+76)) = J
	bK = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bK {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bK + 1
	if bK == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bK
	if bK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
F:
	nj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	nk = m.G9
	nl = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[93])))
	if nj != nk {
		goto bZ
	}
	nm = m.Env.PyDict_SetItem(m, e, he, K)
	a = m.M
	hf = nm
b0:
	hg = 0
	if hg <= hf {
		goto b1
	}
	aE = 88
	aF = hg
	aG = K
	goto k
bZ:
	nn = m.Env.PyObject_SetItem(m, e, he, K)
	a = m.M
	hf = nn
	goto b0
b1:
	hh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hh {
		goto a0
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hi
	if hi != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
a0:
	hj = 0
	no = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[56])))
	ar = Fn5983(m, np)
	a = m.M
	if ar == 0 {
		dj = 91
		dk = h
		dl = 0
		dm = e
		dn = g
		do = hj
		goto aI
	}
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		br = 91
		bs = h
		bt = 0
		bu = e
		bv = g
		bw = hj
		bx = ar
		goto n
	}
	hk = 0
	hl = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[85])))
	nr = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[73])))
	ns = m.Env.PyDict_SetItem(m, ah, nq, nr)
	a = m.M
	if ns < hk {
		goto ak
	}
	bL = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[94])))
	nu = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[78])))
	nv = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[28])))
	nw = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[95])))
	as = Fn5989(m, bL+818032, nt, nu, nv, nw)
	a = m.M
	if as == 0 {
		goto ak
	}
	nx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+76)) = ah
	bM = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bM {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bM + 1
	if bM == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bM
	if bM != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	at = Fn5990(m, ar, b+52, -2147483647)
	a = m.M
	hm = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hm {
		goto a1
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hn
	if hn != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
a1:
	ho = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ho {
		goto a2
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hp
	if hp != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
a2:
	if at == 0 {
		av = 91
		aw = 0
		goto o
	}
	ny = *(*int32)(unsafe.Add(a, uint32(e)+4))
	nz = m.G9
	nA = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[96])))
	if ny != nz {
		goto b2
	}
	nB = m.Env.PyDict_SetItem(m, e, hq, at)
	a = m.M
	hr = nB
b3:
	hs = 0
	if hs <= hr {
		goto b4
	}
	aE = 91
	aF = hs
	aG = at
	goto k
b2:
	nC = m.Env.PyObject_SetItem(m, e, hq, at)
	a = m.M
	hr = nC
	goto b3
b4:
	ht = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ht {
		goto a3
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hu
	if hu != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
a3:
	ai = m.Env.PyDict_New(m)
	a = m.M
	if ai == 0 {
		av = 100
		aw = 0
		goto o
	}
	hv = 0
	hw = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[85])))
	nE = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[97])))
	nF = m.Env.PyDict_SetItem(m, ai, nD, nE)
	a = m.M
	if nF < hv {
		goto al
	}
	bN = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[98])))
	nH = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[78])))
	nI = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[28])))
	nJ = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[99])))
	L = Fn5989(m, bN+818048, nG, nH, nI, nJ)
	a = m.M
	if L == 0 {
		goto al
	}
	nK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+76)) = ai
	bO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bO {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bO + 1
	if bO == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bO
	if bO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
H:
	nL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	nM = m.G9
	nN = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[100])))
	if nL != nM {
		goto b5
	}
	nO = m.Env.PyDict_SetItem(m, e, hx, L)
	a = m.M
	hy = nO
b6:
	hz = 0
	if hz <= hy {
		goto b7
	}
	br = 100
	bs = h
	bt = 0
	bu = e
	bv = g
	bw = hz
	bx = L
	goto n
b5:
	nP = m.Env.PyObject_SetItem(m, e, hx, L)
	a = m.M
	hy = nP
	goto b6
b7:
	hA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hA {
		goto a4
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hB
	if hB != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
a4:
	N = m.Env.PyDict_New(m)
	a = m.M
	if N == 0 {
		av = 103
		aw = 0
		goto o
	}
	hC = 0
	hD = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[101])))
	nR = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[102])))
	nS = m.Env.PyDict_SetItem(m, N, nQ, nR)
	a = m.M
	if nS < hC {
		dy = hC
		goto C
	}
	dh = 0
	hE = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[85])))
	nU = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[60])))
	nV = m.Env.PyDict_SetItem(m, N, nT, nU)
	a = m.M
	if nV < dh {
		dy = dh
		goto C
	}
	bP = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[103])))
	nX = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[78])))
	nY = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[28])))
	nZ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[104])))
	O = Fn5989(m, bP+818064, nW, nX, nY, nZ)
	a = m.M
	if O == 0 {
		dy = dh
		goto C
	}
	n0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+76)) = N
	bQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bQ {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bQ + 1
	if bQ == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bQ
	if bQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
I:
	n1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n2 = m.G9
	n3 = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[105])))
	if n1 != n2 {
		goto b8
	}
	n4 = m.Env.PyDict_SetItem(m, e, hF, O)
	a = m.M
	hG = n4
b9:
	hH = 0
	if hH <= hG {
		goto ca
	}
	aE = 103
	aF = hH
	aG = O
	goto k
b8:
	n5 = m.Env.PyObject_SetItem(m, e, hF, O)
	a = m.M
	hG = n5
	goto b9
ca:
	hI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hI {
		goto a5
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hJ
	if hJ != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a5:
	P = m.Env.PyDict_New(m)
	a = m.M
	if P == 0 {
		av = 106
		aw = 0
		goto o
	}
	hK = 0
	hL = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[101])))
	n7 = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[106])))
	n8 = m.Env.PyDict_SetItem(m, P, n6, n7)
	a = m.M
	if n8 < hK {
		dx = hK
		goto D
	}
	di = 0
	hM = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[85])))
	oa = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[107])))
	ob = m.Env.PyDict_SetItem(m, P, n9, oa)
	a = m.M
	if ob < di {
		dx = di
		goto D
	}
	bR = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[108])))
	od = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[78])))
	oe = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[28])))
	of = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[109])))
	Q = Fn5989(m, bR+818080, oc, od, oe, of)
	a = m.M
	if Q == 0 {
		dx = di
		goto D
	}
	og = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+76)) = P
	bS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bS {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bS + 1
	if bS == 1073741823 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bS
	if bS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
J:
	oh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	oi = m.G9
	oj = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[110])))
	if oh != oi {
		goto cb
	}
	ok = m.Env.PyDict_SetItem(m, e, hN, Q)
	a = m.M
	hO = ok
cc:
	hP = 0
	if hP <= hO {
		goto cd
	}
	br = 106
	bs = h
	bt = 0
	bu = e
	bv = g
	bw = hP
	bx = Q
	goto n
cb:
	ol = m.Env.PyObject_SetItem(m, e, hN, Q)
	a = m.M
	hO = ol
	goto cc
cd:
	hQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hQ {
		goto a6
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hR
	if hR != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a6:
	aj = m.Env.PyDict_New(m)
	a = m.M
	if aj == 0 {
		av = 109
		aw = 0
		goto o
	}
	hS = 0
	hT = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[85])))
	on = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[111])))
	oo = m.Env.PyDict_SetItem(m, aj, om, on)
	a = m.M
	if oo < hS {
		goto am
	}
	bT = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[112])))
	oq = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[78])))
	or = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[28])))
	os = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[113])))
	R = Fn5989(m, bT+818096, op, oq, or, os)
	a = m.M
	if R == 0 {
		goto am
	}
	ot = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+76)) = aj
	bU = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bU {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bU + 1
	if bU == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bU
	if bU != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
K:
	ou = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ov = m.G9
	ow = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[114])))
	if ou != ov {
		goto ce
	}
	ox = m.Env.PyDict_SetItem(m, e, hU, R)
	a = m.M
	hV = ox
cf:
	hW = 0
	if hW <= hV {
		goto cg
	}
	aE = 109
	aF = hW
	aG = R
	goto k
ce:
	oy = m.Env.PyObject_SetItem(m, e, hU, R)
	a = m.M
	hV = oy
	goto cf
cg:
	hX = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hX {
		goto a7
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hY
	if hY != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a7:
	oz = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[80])))
	au = Fn5988(m, h, oA, g, e)
	a = m.M
	if au != 0 {
		goto bQ
	}
	av = co
	aw = 0
	goto o
bR:
	h9 = 0
	ia = m.G1
	oF = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[84])))
	oG = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[115])))
	oH = m.Env.PyDict_SetItem(m, y, oF, oG)
	a = m.M
	if oH < h9 {
		cq = h9
		goto r
	}
	ib = 0
	ic = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[116])))
	oJ = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[117])))
	oK = m.Env.PyDict_SetItem(m, y, oI, oJ)
	a = m.M
	if oK < ib {
		cq = ib
		goto r
	}
	dp = 0
	id = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[85])))
	oM = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[77])))
	oN = m.Env.PyDict_SetItem(m, y, oL, oM)
	a = m.M
	if oN < dp {
		cq = dp
		goto r
	}
	bV = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[118])))
	oP = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[78])))
	oQ = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[28])))
	oR = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[119])))
	S = Fn5989(m, bV+818112, oO, oP, oQ, oR)
	a = m.M
	if S == 0 {
		cq = dp
		goto r
	}
	oS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	oT = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(S)+64)) = dq
	ie = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < ie {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = ie + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(S)+76)) = y
	bW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bW {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bW + 1
	if bW == 1073741823 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bW
	if bW != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
L:
	ig = 0
	ih = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[28])))
	oV = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[118])))
	oW = m.Env.PyDict_SetItem(m, oU, oV, S)
	a = m.M
	if !(ig <= oW) {
		E = 113
		F = S
		G = ig
		goto f
	}
	ii = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ii {
		goto a8
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ij
	if ij != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a8:
	ik = 0
	cp = m.G1
	oX = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[31])))
	il = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[121])))
	oY = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[78])))
	oZ = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[122])))
	f = Fn5987(m, ik, oX, il, il, oY, oZ)
	a = m.M
	if f == 0 {
		c = 1
		d = 150
		goto a
	}
	bl = 230
	s = m.Env.PyDict_New(m)
	a = m.M
	if s == 0 {
		aH = bl
		aI = f
		aJ = ik
		goto j
	}
	im = 0
	in = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[123])))
	o1 = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[124])))
	o2 = m.Env.PyDict_SetItem(m, s, o0, o1)
	a = m.M
	if o2 < im {
		bn = bl
		bo = f
		bp = s
		bq = im
		goto l
	}
	io = 0
	ip = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[116])))
	o4 = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[117])))
	o5 = m.Env.PyDict_SetItem(m, s, o3, o4)
	a = m.M
	if o5 < io {
		bn = bl
		bo = f
		bp = s
		bq = io
		goto l
	}
	dr = 0
	iq = m.G1
	o6 = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[85])))
	o7 = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[90])))
	o8 = m.Env.PyDict_SetItem(m, s, o6, o7)
	a = m.M
	if o8 < dr {
		bn = bl
		bo = f
		bp = s
		bq = dr
		goto l
	}
	bX = m.G1
	o9 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[125])))
	pa = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[78])))
	pb = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[28])))
	pc = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[126])))
	z = Fn5989(m, bX+818128, o9, pa, pb, pc)
	a = m.M
	if z == 0 {
		bn = bl
		bo = f
		bp = s
		bq = dr
		goto l
	}
	pd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	pe = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(z)+64)) = ds
	ir = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < ir {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = ir + 1
ci:
	*(*int32)(unsafe.Add(a, uint32(z)+76)) = s
	bY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bY {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bY + 1
	if bY == 1073741823 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bY
	if bY != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
M:
	pf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	pg = m.G9
	ph = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[93])))
	if pf != pg {
		goto cj
	}
	pi = m.Env.PyDict_SetItem(m, f, is, z)
	a = m.M
	it = pi
ck:
	iu = 0
	if it < iu {
		b5 = bl
		b6 = f
		b7 = z
		b8 = iu
		goto p
	}
	iv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iv {
		goto a9
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = iw
	if iw != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a9:
	dt = 0
	bZ = 239
	pk = m.G1
	pl = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[56])))
	ax = Fn5983(m, pl)
	a = m.M
	if ax == dt {
		aH = bZ
		aI = f
		aJ = dt
		goto j
	}
	ak = m.Env.PyDict_New(m)
	a = m.M
	if ak != 0 {
		goto cl
	}
	ix = 0
	dP = bZ
	dQ = f
	dR = ix
	dS = dt
	dT = ix
	dU = ax
	goto X
cj:
	pj = m.Env.PyObject_SetItem(m, f, is, z)
	a = m.M
	it = pj
	goto ck
cl:
	iy = 0
	iz = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[85])))
	pn = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[77])))
	po = m.Env.PyDict_SetItem(m, ak, pm, pn)
	a = m.M
	if po < iy {
		goto ba
	}
	b0 = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[128])))
	pq = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[78])))
	pr = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[28])))
	ps = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[129])))
	ay = Fn5989(m, b0+818144, pp, pq, pr, ps)
	a = m.M
	if ay == 0 {
		goto ba
	}
	pt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+76)) = ak
	b1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < b1 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = b1 + 1
	if b1 == 1073741823 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = b1
	if b1 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ay
	az = Fn5990(m, ax, b+52, -2147483647)
	a = m.M
	iA = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < iA {
		goto bb
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = iB
	if iB != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bb:
	iC = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < iC {
		goto bc
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = iD
	if iD != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bc:
	if az == 0 {
		t = bZ
		u = f
		goto b
	}
	pu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	pv = m.G9
	pw = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[130])))
	if pu != pv {
		goto cm
	}
	px = m.Env.PyDict_SetItem(m, f, iE, az)
	a = m.M
	iF = px
cn:
	iG = 0
	if iF < iG {
		b5 = bZ
		b6 = f
		b7 = az
		b8 = iG
		goto p
	}
	iH = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < iH {
		goto bd
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = iI
	if iI != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bd:
	du = 0
	b2 = 290
	pz = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[69])))
	aA = Fn5983(m, pA)
	a = m.M
	if aA == du {
		aH = b2
		aI = f
		aJ = du
		goto j
	}
	T = m.Env.PyDict_New(m)
	a = m.M
	if T != 0 {
		goto co
	}
	dL = b2
	dM = f
	dN = aA
	dO = du
	goto W
ba:
	dP = bZ
	dQ = f
	dR = 0
	dS = iy
	dT = ak
	dU = ax
	goto X
cm:
	py = m.Env.PyObject_SetItem(m, f, iE, az)
	a = m.M
	iF = py
	goto cn
co:
	iJ = 0
	iK = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[131])))
	pC = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[132])))
	pD = m.Env.PyDict_SetItem(m, T, pB, pC)
	a = m.M
	if pD < iJ {
		dw = iJ
		goto O
	}
	dv = 0
	iL = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[85])))
	pF = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[133])))
	pG = m.Env.PyDict_SetItem(m, T, pE, pF)
	a = m.M
	if pG < dv {
		dw = dv
		goto O
	}
	b3 = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[134])))
	pI = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[78])))
	pJ = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[28])))
	pK = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[135])))
	aB = Fn5989(m, b3+818160, pH, pI, pJ, pK)
	a = m.M
	if aB == 0 {
		dw = dv
		goto O
	}
	pL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+76)) = T
	b4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b4 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = b4 + 1
	if b4 == 1073741823 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = b4
	if b4 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB
	aC = Fn5990(m, aA, b+52, -2147483647)
	a = m.M
	iM = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < iM {
		goto be
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = iN
	if iN != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
be:
	iO = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < iO {
		goto bf
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = iP
	if iP != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bf:
	if aC == 0 {
		t = b2
		u = f
		goto b
	}
	pM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	pN = m.G9
	pO = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[136])))
	if pM != pN {
		goto cp
	}
	pP = m.Env.PyDict_SetItem(m, f, iQ, aC)
	a = m.M
	iR = pP
cq:
	iS = 0
	if iR < iS {
		b5 = b2
		b6 = f
		b7 = aC
		b8 = iS
		goto p
	}
	iT = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < iT {
		goto bg
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = iU
	if iU != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bg:
	iV = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[31])))
	pS = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[121])))
	iW = 150
	pT = m.G8
	aD = Fn5988(m, pT, pS, pR, f)
	a = m.M
	if aD == 0 {
		t = iW
		u = f
		goto b
	}
	pU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	iX = 0
	iY = m.G1
	pV = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[28])))
	pW = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[121])))
	pX = m.Env.PyDict_SetItem(m, pV, pW, aD)
	a = m.M
	if pX < iX {
		b5 = iW
		b6 = f
		b7 = aD
		b8 = iX
		goto p
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iZ {
		goto bh
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = i0
	if i0 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bh:
	i1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < i1 {
		goto bi
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = i2
	if i2 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bi:
	bm = m.Env.PyDict_New(m)
	a = m.M
	if bm == 0 {
		goto d
	}
	i3 = 0
	i4 = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[28])))
	pZ = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[137])))
	p0 = m.Env.PyDict_SetItem(m, pY, pZ, bm)
	a = m.M
	if i3 <= p0 {
		goto cr
	}
	E = 1
	F = bm
	G = i3
	goto f
O:
	dG = b2
	dH = f
	dI = aA
	dJ = T
	dK = dw
	goto z
cp:
	pQ = m.Env.PyObject_SetItem(m, f, iQ, aC)
	a = m.M
	iR = pQ
	goto cq
cr:
	i5 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < i5 {
		goto g
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = i6
	if i6 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	goto g
bn:
	p8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if p8 != 0 {
		goto g
	}
	p9 = m.G1
	qa = m.G3
	qb = *(*int32)(unsafe.Add(a, uint32(qa)))
	m.Env.PyErr_SetString(m, qb, p9+20327)
	a = m.M
	goto g
bp:
	j1 = 0
	goto bq
}
func Fn8867(m *base.Module) int32 {
	a := m.M
	var c8, b, bd, c, aA, c9, da, db, dc, be, J, dd, de, df, dg, dh int32
	var di, bf, aB, dj, dk, dl, dm, bg, K, dn, do, dp, dq, dr, ds, bh int32
	var L, dt, du, dv, dw, dx, dy, bi, aC, dz, dA, dB, bj, aD, dC, dD int32
	var dE, dF, bk, l, dG, dH, dI, dJ, dK, dL, dM, dN, dO, bl, aE, dP int32
	var dQ, dR, dS, bm, j, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, bn int32
	var N, d3, d4, d5, d6, d7, d8, bo, g, d9, ea, eb, ec, ed, ee, ef int32
	var eg, eh, ei, ej, bp, O, ek, el, em, en, eo, ep, bq, P, eq, er int32
	var es, et, eu, ev, br, s, ew, ex, ey, ez, eA, eB, eC, bs, ab, eD int32
	var eE, eF, eG, eH, bt, t, eI, eJ, eK, eL, eM, eN, eO, bu, Q, eP int32
	var eQ, eR, eS, eT, eU, bv, aF, eV, eW, eX, eY, bw, aG, eZ, e0, e1 int32
	var e2, bx, e, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, by int32
	var u, ff, fg, fh, fi, fj, fk, fl, bz, v, fm, fn, fo, fp, fq, fr int32
	var fs, bA, aH, ft, fu, fv, fw, bB, n, fx, fy, fz, fA, fB, fC, fD int32
	var fE, bC, w, fF, fG, fH, fI, fJ, fK, fL, bD, ac, fM, fN, fO, fP int32
	var fQ, bE, ad, fR, fS, fT, fU, fV, bF, ae, fW, fX, fY, fZ, f0, bG int32
	var af, f1, f2, f3, f4, f5, bH, aI, f6, f7, f8, f9, bI, ag, ga, gb int32
	var gc, gd, ge, bJ, R, gf, gg, gh, gi, gj, gk, bK, aJ, gl, gm, gn int32
	var gp, bL, aK, gq, gr, gs, gt, bM, ah, gu, gv, gw, gx, gy, bN, ai int32
	var gz, gA, gB, gC, gD, bO, aL, gE, gF, gG, gH, bP, aj, gI, gJ, gK int32
	var gL, gM, bQ, aM, gN, gO, gP, gQ, bR, aN, gR, gS, gT, gU, bS, aO int32
	var gV, gW, gX, gY, bT, aP, gZ, g0, g1, g2, bU, ak, g3, g4, g5, g6 int32
	var g7, bV, aQ, g8, g9, ha, hb, bW, f, hc, hd, he, hf, hg, hh, hi int32
	var hj, bX, hk, hl, hm, bY, aR, hn, ho, hp, hq, bZ, al, hr, hs, ht int32
	var hu, hv, b0, o, hw, hx, hy, b1, b2, hz, hA, hB, b3, aS, hC, hD int32
	var hE, hF, b4, aT, hG, hH, hI, hJ, b5, am, hK, hL, hM, hN, hO, b6 int32
	var aU, hP, hQ, hR, hS, b7, aV, hT, hU, hV, hW, b8, aW, hX, hY, hZ int32
	var h0, b9, an, h1, h2, h3, h4, h5, ca, aX, h6, h7, h8, h9, cb, aY int32
	var ia, ib, ic, id, cc, ao, ie, ig, ih, ii, ij, cd, S, ik, il, im int32
	var in, io, ip, ce, T, iq, ir, is, it, iu, iv, cf, ap, iw, ix, iy int32
	var iz, iA, cg, aq, iB, iC, iD, iE, iF, ch, h, iG, iH, iI, iJ, iK int32
	var iL, iM, iN, iO, iP, iQ, ci, x, iR, iS, iT, iU, iV, iW, iX, cj int32
	var U, iY, iZ, i0, i1, i2, i3, ck, k, i4, i5, i6, i7, i8, i9, ja int32
	var jb, jc, jd, cl, i, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo int32
	var cm, ar, jp, jq, jr, js, cn, V, jt, ju, jv, jw, jx, jy, co, y int32
	var jz, jA, jB, jC, jD, jE, jF, cp, aZ, jG, jH, jI, jJ, cq, z, jK int32
	var jL, jM, jN, jO, jP, jQ, cr, a0, jR, jS, jT, jU, cs, p, jV, jW int32
	var jX, jY, jZ, j0, j1, j2, ct, A, j3, j4, j5, j6, j7, j8, j9, cu int32
	var a1, ka, kb, kc, kd, cv, B, ke, kf, kg, kh, ki, kj, kk, cw, a2 int32
	var kl, km, kn, ko, cx, C, kp, kq, kr, ks, kt, ku, kv, cy, a3, kw int32
	var kx, ky, kz, cz, D, kA, kB, kC, kD, kE, kF, kG, cA, a4, kH, kI int32
	var kJ, kK, cB, as, kL, kM, kN, kO, kP, cC, at, kQ, kR, kS, kT, kU int32
	var cD, a5, kV, kW, kX, kY, cE, W, kZ, k0, k1, k2, k3, k4, cF, au int32
	var k5, k6, k7, k8, k9, cG, a6, la, lb, lc, ld, cH, X, le, lf, lg int32
	var lh, li, lj, cI, av, lk, ll, lm, ln, lo, cJ, a7, lp, lq, lr, ls int32
	var cK, E, lt, lu, lv, lw, lx, ly, lz, cL, F, lA, lB, lC, lD, lE int32
	var lF, lG, cM, Y, lH, lI, lJ, lK, lL, lM, cN, aw, lN, lO, lP, lQ int32
	var lR, cO, a8, lS, lT, lU, lV, cP, G, lW, lX, lY, lZ, l0, l1, l2 int32
	var cQ, H, l3, l4, l5, l6, l7, l8, l9, cR, Z, ma, mb, mc, md, me int32
	var mf, cS, ax, mg, mh, mi, mj, mk, cT, a9, ml, mm, mn, mo, cU, ay int32
	var mp, mq, mr, ms, mt, cV, q, mu, mv, mw, mx, my, mz, mA, mB, cW int32
	var r, mC, mD, mE, mF, mG, mH, mI, mJ, cX, d, mK, mL, mM, mN, cY int32
	var mO, mP, mQ, mR, mS, mT, mU, mV, mW, mX, mY, cZ, az, mZ, m0, m1 int32
	var m2, m3, c0, I, m4, m5, m6, m7, m8, m9, na, c1, aa, nb, nc, nd int32
	var ne, nf, ng, c2, c3, c4, bb, c5, bc, c6, c7, ba int32
	var nh, ni, nj, nk, nl, nm, nn, no, np, nq, nr, ns, nt, nu, nv, nw int64
	var nx, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ, nK, nL, nM int64
	var nN, nO, nP, nQ, nR, nS, nT, nU, nV, nW, nX, nY, nZ, n0, n1, n2 int64
	var n3, n4, n5, n6, n7, n8, n9, oa, ob, oc, od, oe, of, og, oh, oi int64
	var oj, ok, ol, om, on, oo, op, oq, or, os, ot, ou, ov, ow, ox, oy int64
	var oz, oA, oB, oC, oD, oE, oF, oG, oH, oI, oJ, oK, oL, oM, oN, oO int64
	var oP, oQ, oR, oS, oT, oU, oV, oW, oX, oY, oZ, o0, o1, o2, o3, o4 int64
	c8 = m.G0
	b = c8 - 944
	m.G0 = b
	bd = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		ba = bd
		goto b
	}
	aA = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = c9
	nh = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = nh
	da = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[140])))
	db = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[141])))
	dc = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[142])))
	be = Fn8891(m, b+872, b+880, da, db, dc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[143]))) = be
	if be == 0 {
		goto a
	}
	J = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = de
	df = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = df
	ni = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ni
	dg = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[140])))
	dh = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[148])))
	di = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[149])))
	bf = Fn8891(m, b+864, b+880, dg, dh, di, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[150]))) = bf
	if bf == 0 {
		goto a
	}
	aB = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = dj
	nj = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = nj
	dk = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[140])))
	dl = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[153])))
	dm = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[154])))
	bg = Fn8891(m, b+856, b+880, dk, dl, dm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[155]))) = bg
	if bg == 0 {
		goto a
	}
	K = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = dp
	nk = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = nk
	dq = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[140])))
	dr = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[159])))
	ds = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[160])))
	bh = Fn8891(m, b+848, b+880, dq, dr, ds, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[161]))) = bh
	if bh == 0 {
		goto a
	}
	L = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = dv
	nl = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = nl
	dw = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[140])))
	dx = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[165])))
	dy = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[166])))
	bi = Fn8891(m, b+840, b+880, dw, dx, dy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[167]))) = bi
	if bi == 0 {
		goto a
	}
	aC = m.G1
	nm = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = nn
	dz = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[140])))
	dA = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[170])))
	dB = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[171])))
	bj = Fn8891(m, b+832, b+880, dz, dA, dB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[172]))) = bj
	if bj == 0 {
		goto a
	}
	aD = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = dC
	no = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = no
	dD = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[140])))
	dE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[174])))
	dF = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[175])))
	bk = Fn8891(m, b+824, b+880, dD, dE, dF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[176]))) = bk
	if bk == 0 {
		goto a
	}
	l = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = dL
	np = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = np
	dM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[140])))
	dN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[183])))
	dO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[184])))
	bl = Fn8891(m, b+816, b+880, dM, dN, dO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[185]))) = bl
	if bl == 0 {
		goto a
	}
	aE = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = dP
	nq = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = nq
	dQ = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[140])))
	dR = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[174])))
	dS = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[175])))
	bm = Fn8891(m, b+808, b+880, dQ, dR, dS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[187]))) = bm
	if bm == 0 {
		goto a
	}
	j = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[140])))
	d1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[189])))
	d2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[190])))
	nr = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = nr
	bn = Fn8891(m, b+800, b+880, d0, d1, d2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[192]))) = bn
	if bn == 0 {
		goto a
	}
	N = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = d5
	ns = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ns
	d6 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[140])))
	d7 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[196])))
	d8 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[197])))
	bo = Fn8891(m, b+792, b+880, d6, d7, d8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[198]))) = bo
	if bo == 0 {
		goto a
	}
	g = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[140])))
	ei = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[204])))
	ej = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[205])))
	nt = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = nt
	bp = Fn8891(m, b+784, b+880, eh, ei, ej, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[207]))) = bp
	if bp == 0 {
		goto a
	}
	O = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = el
	em = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = em
	nu = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = nu
	en = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[140])))
	eo = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[210])))
	ep = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[211])))
	bq = Fn8891(m, b+776, b+880, en, eo, ep, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[212]))) = bq
	if bq == 0 {
		goto a
	}
	P = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = er
	es = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = es
	nv = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = nv
	et = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[140])))
	eu = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[214])))
	ev = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[215])))
	br = Fn8891(m, b+768, b+880, et, eu, ev, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[216]))) = br
	if br == 0 {
		goto a
	}
	s = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = ez
	nw = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = nw
	eA = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[140])))
	eB = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[219])))
	eC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[220])))
	bs = Fn8891(m, b+760, b+880, eA, eB, eC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[221]))) = bs
	if bs == 0 {
		goto a
	}
	ab = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = eE
	nx = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = nx
	eF = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[140])))
	eG = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[225])))
	eH = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[226])))
	bt = Fn8891(m, b+752, b+880, eF, eG, eH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[227]))) = bt
	if bt == 0 {
		goto a
	}
	t = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = eL
	ny = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ny
	eM = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[140])))
	eN = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[231])))
	eO = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[232])))
	bu = Fn8891(m, b+744, b+880, eM, eN, eO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[233]))) = bu
	if bu == 0 {
		goto a
	}
	Q = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = eR
	nz = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = nz
	eS = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[140])))
	eT = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[236])))
	eU = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[237])))
	bv = Fn8891(m, b+736, b+880, eS, eT, eU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[238]))) = bv
	if bv == 0 {
		goto a
	}
	aF = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = eV
	nA = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[240])))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = nA
	eW = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[140])))
	eX = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[241])))
	eY = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[242])))
	bw = Fn8891(m, b+728, b+880, eW, eX, eY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[243]))) = bw
	if bw == 0 {
		goto a
	}
	aG = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = eZ
	nB = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = nB
	e0 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[140])))
	e1 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[245])))
	e2 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[246])))
	bx = Fn8891(m, b+720, b+880, e0, e1, e2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[247]))) = bx
	if bx == 0 {
		goto a
	}
	e = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+912)) = fb
	nC = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = nC
	fc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[140])))
	fd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[251])))
	fe = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[252])))
	by = Fn8891(m, b+712, b+880, fc, fd, fe, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[253]))) = by
	if by == 0 {
		goto a
	}
	u = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = fi
	nD = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = nD
	fj = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[140])))
	fk = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[236])))
	fl = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[257])))
	bz = Fn8891(m, b+704, b+880, fj, fk, fl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[258]))) = bz
	if bz == 0 {
		goto a
	}
	v = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = fp
	nE = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = nE
	fq = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[140])))
	fr = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[231])))
	fs = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[260])))
	bA = Fn8891(m, b+696, b+880, fq, fr, fs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[261]))) = bA
	if bA == 0 {
		goto a
	}
	aH = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = ft
	nF = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = nF
	fu = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[140])))
	fv = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[174])))
	fw = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[175])))
	bB = Fn8891(m, b+688, b+880, fu, fv, fw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[263]))) = bB
	if bB == 0 {
		goto a
	}
	n = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = fB
	nG = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = nG
	fC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[140])))
	fD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[236])))
	fE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[266])))
	bC = Fn8891(m, b+680, b+880, fC, fD, fE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[267]))) = bC
	if bC == 0 {
		goto a
	}
	w = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = fI
	nH = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = nH
	fJ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[140])))
	fK = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[231])))
	fL = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[270])))
	bD = Fn8891(m, b+672, b+880, fJ, fK, fL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[271]))) = bD
	if bD == 0 {
		goto a
	}
	ac = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = fN
	nI = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = nI
	fO = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[140])))
	fP = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[275])))
	fQ = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[276])))
	bE = Fn8891(m, b+664, b+880, fO, fP, fQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[277]))) = bE
	if bE == 0 {
		goto a
	}
	ad = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = fS
	nJ = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = nJ
	fT = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[140])))
	fU = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[279])))
	fV = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[280])))
	bF = Fn8891(m, b+656, b+880, fT, fU, fV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[281]))) = bF
	if bF == 0 {
		goto a
	}
	ae = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = fX
	nK = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = nK
	fY = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[140])))
	fZ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[283])))
	f0 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[284])))
	bG = Fn8891(m, b+648, b+880, fY, fZ, f0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[285]))) = bG
	if bG == 0 {
		goto a
	}
	af = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = f2
	nL = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = nL
	f3 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[140])))
	f4 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[287])))
	f5 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[288])))
	bH = Fn8891(m, b+640, b+880, f3, f4, f5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[289]))) = bH
	if bH == 0 {
		goto a
	}
	aI = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = f6
	nM = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[290])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = nM
	f7 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[140])))
	f8 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[174])))
	f9 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[175])))
	bI = Fn8891(m, b+632, b+880, f7, f8, f9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[291]))) = bI
	if bI == 0 {
		goto a
	}
	ag = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = gb
	nN = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = nN
	gc = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[140])))
	gd = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[225])))
	ge = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[226])))
	bJ = Fn8891(m, b+624, b+880, gc, gd, ge, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[293]))) = bJ
	if bJ == 0 {
		goto a
	}
	R = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = gh
	nO = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = nO
	gi = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[140])))
	gj = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[231])))
	gk = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[295])))
	bK = Fn8891(m, b+616, b+880, gi, gj, gk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[296]))) = bK
	if bK == 0 {
		goto a
	}
	aJ = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = gl
	nP = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = nP
	gm = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[140])))
	gn = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[245])))
	gp = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[246])))
	bL = Fn8891(m, b+608, b+880, gm, gn, gp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[298]))) = bL
	if bL == 0 {
		goto a
	}
	aK = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = gq
	nQ = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[299])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = nQ
	gr = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[140])))
	gs = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[174])))
	gt = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[300])))
	bM = Fn8891(m, b+600, b+880, gr, gs, gt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[301]))) = bM
	if bM == 0 {
		goto a
	}
	ah = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = gv
	nR = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[303])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = nR
	gw = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[140])))
	gx = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[304])))
	gy = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[305])))
	bN = Fn8891(m, b+592, b+880, gw, gx, gy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[306]))) = bN
	if bN == 0 {
		goto a
	}
	ai = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = gA
	nS = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = nS
	gB = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[140])))
	gC = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[309])))
	gD = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[310])))
	bO = Fn8891(m, b+584, b+880, gB, gC, gD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[311]))) = bO
	if bO == 0 {
		goto a
	}
	aL = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = gE
	nT = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = nT
	gF = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[140])))
	gG = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[313])))
	gH = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[314])))
	bP = Fn8891(m, b+576, b+880, gF, gG, gH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[315]))) = bP
	if bP == 0 {
		goto a
	}
	aj = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = gJ
	nU = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = nU
	gK = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[140])))
	gL = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[304])))
	gM = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[317])))
	bQ = Fn8891(m, b+568, b+880, gK, gL, gM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[318]))) = bQ
	if bQ == 0 {
		goto a
	}
	aM = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = gN
	nV = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = nV
	gO = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[140])))
	gP = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[174])))
	gQ = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[320])))
	bR = Fn8891(m, b+560, b+880, gO, gP, gQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[321]))) = bR
	if bR == 0 {
		goto a
	}
	aN = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = gR
	nW = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = nW
	gS = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[140])))
	gT = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[323])))
	gU = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[324])))
	bS = Fn8891(m, b+552, b+880, gS, gT, gU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[325]))) = bS
	if bS == 0 {
		goto a
	}
	aO = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = gV
	nX = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[326])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = nX
	gW = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[140])))
	gX = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[245])))
	gY = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[327])))
	bT = Fn8891(m, b+544, b+880, gW, gX, gY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[328]))) = bT
	if bT == 0 {
		goto a
	}
	aP = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = gZ
	nY = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = nY
	g0 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[140])))
	g1 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[330])))
	g2 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[331])))
	bU = Fn8891(m, b+536, b+880, g0, g1, g2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[332]))) = bU
	if bU == 0 {
		goto a
	}
	ak = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = g4
	nZ = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = nZ
	g5 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[140])))
	g6 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[335])))
	g7 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[336])))
	bV = Fn8891(m, b+528, b+880, g5, g6, g7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[337]))) = bV
	if bV == 0 {
		goto a
	}
	aQ = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = g8
	n0 = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = n0
	g9 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[140])))
	ha = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[330])))
	hb = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[339])))
	bW = Fn8891(m, b+520, b+880, g9, ha, hb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[340]))) = bW
	if bW == 0 {
		goto a
	}
	f = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = hj
	bX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+916)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+912)) = bX
	n1 = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = n1
	hk = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[140])))
	hl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[231])))
	hm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[346])))
	bY = Fn8891(m, b+512, b+880, hk, hl, hm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[347]))) = bY
	if bY == 0 {
		goto a
	}
	aR = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = hn
	n2 = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[348])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = n2
	ho = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[140])))
	hp = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[349])))
	hq = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[350])))
	bZ = Fn8891(m, b+504, b+880, ho, hp, hq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[351]))) = bZ
	if bZ == 0 {
		goto a
	}
	al = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = hs
	n3 = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = n3
	ht = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[140])))
	hu = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[353])))
	hv = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[354])))
	b0 = Fn8891(m, b+496, b+880, ht, hu, hv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[355]))) = b0
	if b0 == 0 {
		goto a
	}
	o = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = hy
	b1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = b2
	n4 = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[356])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = n4
	hz = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[140])))
	hA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[231])))
	hB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[357])))
	b3 = Fn8891(m, b+488, b+880, hz, hA, hB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[358]))) = b3
	if b3 == 0 {
		goto a
	}
	aS = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = hC
	n5 = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[359])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = n5
	hD = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[140])))
	hE = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[360])))
	hF = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[361])))
	b4 = Fn8891(m, b+480, b+880, hD, hE, hF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[362]))) = b4
	if b4 == 0 {
		goto a
	}
	aT = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = hG
	n6 = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[363])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = n6
	hH = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[140])))
	hI = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[174])))
	hJ = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[320])))
	b5 = Fn8891(m, b+472, b+880, hH, hI, hJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[364]))) = b5
	if b5 == 0 {
		goto a
	}
	am = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = hL
	n7 = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[365])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = n7
	hM = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[140])))
	hN = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[304])))
	hO = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[366])))
	b6 = Fn8891(m, b+464, b+880, hM, hN, hO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[367]))) = b6
	if b6 == 0 {
		goto a
	}
	aU = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = hP
	n8 = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[368])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = n8
	hQ = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[140])))
	hR = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[330])))
	hS = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[369])))
	b7 = Fn8891(m, b+456, b+880, hQ, hR, hS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[370]))) = b7
	if b7 == 0 {
		goto a
	}
	aV = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = hT
	n9 = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[371])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = n9
	hU = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[140])))
	hV = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[360])))
	hW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[361])))
	b8 = Fn8891(m, b+448, b+880, hU, hV, hW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[372]))) = b8
	if b8 == 0 {
		goto a
	}
	aW = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = hX
	oa = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[373])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = oa
	hY = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[140])))
	hZ = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[174])))
	h0 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[320])))
	b9 = Fn8891(m, b+440, b+880, hY, hZ, h0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[374]))) = b9
	if b9 == 0 {
		goto a
	}
	an = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = h2
	ob = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[375])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ob
	h3 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[140])))
	h4 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[304])))
	h5 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[376])))
	ca = Fn8891(m, b+432, b+880, h3, h4, h5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[377]))) = ca
	if ca == 0 {
		goto a
	}
	aX = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = h6
	oc = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[378])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = oc
	h7 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[140])))
	h8 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[330])))
	h9 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[379])))
	cb = Fn8891(m, b+424, b+880, h7, h8, h9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[380]))) = cb
	if cb == 0 {
		goto a
	}
	aY = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = ia
	od = *(*int64)(unsafe.Add(a, uint32(aY)+uint32(_consts[381])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = od
	ib = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[140])))
	ic = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[323])))
	id = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[382])))
	cc = Fn8891(m, b+416, b+880, ib, ic, id, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[383]))) = cc
	if cc == 0 {
		goto a
	}
	ao = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = ig
	oe = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[385])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = oe
	ih = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[140])))
	ii = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[309])))
	ij = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[386])))
	cd = Fn8891(m, b+408, b+880, ih, ii, ij, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[387]))) = cd
	if cd == 0 {
		goto a
	}
	S = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = il
	im = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = im
	of = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[388])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = of
	in = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[140])))
	io = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[231])))
	ip = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[389])))
	ce = Fn8891(m, b+400, b+880, in, io, ip, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[390]))) = ce
	if ce == 0 {
		goto a
	}
	T = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = ir
	is = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = is
	og = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = og
	it = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[140])))
	iu = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[393])))
	iv = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[394])))
	cf = Fn8891(m, b+392, b+880, it, iu, iv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[395]))) = cf
	if cf == 0 {
		goto a
	}
	ap = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = ix
	oh = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[397])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = oh
	iy = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[140])))
	iz = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[398])))
	iA = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[399])))
	cg = Fn8891(m, b+384, b+880, iy, iz, iA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[400]))) = cg
	if cg == 0 {
		goto a
	}
	aq = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = iC
	oi = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[401])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = oi
	iD = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[140])))
	iE = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[402])))
	iF = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[403])))
	ch = Fn8891(m, b+376, b+880, iD, iE, iF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[404]))) = ch
	if ch == 0 {
		goto a
	}
	h = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = iH
	iI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = iI
	iJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = iJ
	iK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[408])))
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[140])))
	iP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[411])))
	iQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[412])))
	oj = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[413])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = oj
	ci = Fn8891(m, b+368, b+880, iO, iP, iQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[414]))) = ci
	if ci == 0 {
		goto a
	}
	x = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = iR
	iS = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = iU
	ok = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[417])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ok
	iV = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[140])))
	iW = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[418])))
	iX = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[419])))
	cj = Fn8891(m, b+360, b+880, iV, iW, iX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[420]))) = cj
	if cj == 0 {
		goto a
	}
	U = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = iY
	iZ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = iZ
	i0 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = i0
	ol = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[421])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ol
	i1 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[140])))
	i2 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[231])))
	i3 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[422])))
	ck = Fn8891(m, b+352, b+880, i1, i2, i3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[423]))) = ck
	if ck == 0 {
		goto a
	}
	k = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = i4
	i5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = i5
	i6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[424])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[425])))
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = i8
	i9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = i9
	ja = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[427])))
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = ja
	jb = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[140])))
	jc = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[428])))
	jd = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[429])))
	om = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[430])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = om
	cl = Fn8891(m, b+344, b+880, jb, jc, jd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[431]))) = cl
	if cl == 0 {
		goto a
	}
	i = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = je
	jf = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = jf
	jg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[433])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = jg
	jh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[434])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[436])))
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = jj
	jk = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = jk
	jl = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = jl
	jm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[140])))
	jn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[438])))
	jo = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[439])))
	on = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[440])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = on
	cm = Fn8891(m, b+336, b+880, jm, jn, jo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[441]))) = cm
	if cm == 0 {
		goto a
	}
	ar = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = jp
	oo = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[426])))
	*(*int64)(unsafe.Add(a, uint32(b)+884)) = oo
	op = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[442])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = op
	jq = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[140])))
	jr = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[443])))
	js = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[444])))
	cn = Fn8891(m, b+328, b+880, jq, jr, js, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[445]))) = cn
	if cn == 0 {
		goto a
	}
	V = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[446])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = jt
	ju = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[447])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = ju
	jv = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = jv
	oq = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[449])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = oq
	jw = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[140])))
	jx = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[450])))
	jy = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[451])))
	co = Fn8891(m, b+320, b+880, jw, jx, jy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[452]))) = co
	if co == 0 {
		goto a
	}
	y = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = jz
	jA = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = jA
	jB = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = jB
	jC = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = jC
	or = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[453])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = or
	jD = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[140])))
	jE = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[231])))
	jF = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[454])))
	cp = Fn8891(m, b+312, b+880, jD, jE, jF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[455]))) = cp
	if cp == 0 {
		goto a
	}
	aZ = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = jG
	os = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[456])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = os
	jH = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[140])))
	jI = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[245])))
	jJ = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[246])))
	cq = Fn8891(m, b+304, b+880, jH, jI, jJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[457]))) = cq
	if cq == 0 {
		goto a
	}
	z = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = jK
	jL = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = jN
	ot = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[458])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ot
	jO = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[140])))
	jP = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[231])))
	jQ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[454])))
	cr = Fn8891(m, b+296, b+880, jO, jP, jQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[459]))) = cr
	if cr == 0 {
		goto a
	}
	a0 = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = jR
	ou = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[460])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ou
	jS = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[140])))
	jT = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[245])))
	jU = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[246])))
	cs = Fn8891(m, b+288, b+880, jS, jT, jU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[461]))) = cs
	if cs == 0 {
		goto a
	}
	p = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = jV
	jW = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = jW
	jX = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = jY
	jZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = jZ
	ov = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[462])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ov
	j0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[140])))
	j1 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[463])))
	j2 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[464])))
	ct = Fn8891(m, b+280, b+880, j0, j1, j2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[465]))) = ct
	if ct == 0 {
		goto a
	}
	A = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = j3
	j4 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = j4
	j5 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = j6
	ow = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[466])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ow
	j7 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[140])))
	j8 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[231])))
	j9 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[467])))
	cu = Fn8891(m, b+272, b+880, j7, j8, j9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[468]))) = cu
	if cu == 0 {
		goto a
	}
	a1 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = ka
	ox = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[469])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ox
	kb = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[140])))
	kc = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[245])))
	kd = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[246])))
	cv = Fn8891(m, b+264, b+880, kb, kc, kd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[470]))) = cv
	if cv == 0 {
		goto a
	}
	B = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = ke
	kf = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = kf
	kg = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = kg
	kh = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = kh
	oy = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[471])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = oy
	ki = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[140])))
	kj = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[231])))
	kk = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[467])))
	cw = Fn8891(m, b+256, b+880, ki, kj, kk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[472]))) = cw
	if cw == 0 {
		goto a
	}
	a2 = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = kl
	oz = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[473])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = oz
	km = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[140])))
	kn = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[245])))
	ko = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[246])))
	cx = Fn8891(m, b+248, b+880, km, kn, ko, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[474]))) = cx
	if cx == 0 {
		goto a
	}
	C = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = kp
	kq = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = kq
	kr = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = kr
	ks = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = ks
	oA = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[475])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = oA
	kt = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[140])))
	ku = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[231])))
	kv = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[476])))
	cy = Fn8891(m, b+240, b+880, kt, ku, kv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[477]))) = cy
	if cy == 0 {
		goto a
	}
	a3 = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = kw
	oB = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[478])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = oB
	kx = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[140])))
	ky = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[245])))
	kz = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[246])))
	cz = Fn8891(m, b+232, b+880, kx, ky, kz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[479]))) = cz
	if cz == 0 {
		goto a
	}
	D = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = kA
	kB = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = kB
	kC = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = kC
	kD = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = kD
	oC = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[480])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = oC
	kE = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[140])))
	kF = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[231])))
	kG = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[476])))
	cA = Fn8891(m, b+224, b+880, kE, kF, kG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[481]))) = cA
	if cA == 0 {
		goto a
	}
	a4 = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = kH
	oD = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[482])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = oD
	kI = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[140])))
	kJ = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[245])))
	kK = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[246])))
	cB = Fn8891(m, b+216, b+880, kI, kJ, kK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[483]))) = cB
	if cB == 0 {
		goto a
	}
	as = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = kL
	kM = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[484])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = kM
	oE = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[485])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = oE
	kN = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[140])))
	kO = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[486])))
	kP = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[487])))
	cC = Fn8891(m, b+208, b+880, kN, kO, kP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[488]))) = cC
	if cC == 0 {
		goto a
	}
	at = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = kQ
	kR = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = kR
	oF = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[489])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = oF
	kS = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[140])))
	kT = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[490])))
	kU = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[491])))
	cD = Fn8891(m, b+200, b+880, kS, kT, kU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[492]))) = cD
	if cD == 0 {
		goto a
	}
	a5 = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = kV
	oG = *(*int64)(unsafe.Add(a, uint32(a5)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = oG
	kW = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[140])))
	kX = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[494])))
	kY = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[495])))
	cE = Fn8891(m, b+192, b+880, kW, kX, kY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[496]))) = cE
	if cE == 0 {
		goto a
	}
	W = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = kZ
	k0 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[484])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = k0
	k1 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[497])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = k1
	oH = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = oH
	k2 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[140])))
	k3 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[486])))
	k4 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[499])))
	cF = Fn8891(m, b+184, b+880, k2, k3, k4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[500]))) = cF
	if cF == 0 {
		goto a
	}
	au = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = k5
	k6 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = k6
	oI = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[501])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = oI
	k7 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[140])))
	k8 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[490])))
	k9 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[502])))
	cG = Fn8891(m, b+176, b+880, k7, k8, k9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[503]))) = cG
	if cG == 0 {
		goto a
	}
	a6 = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = la
	oJ = *(*int64)(unsafe.Add(a, uint32(a6)+uint32(_consts[504])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = oJ
	lb = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[140])))
	lc = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[494])))
	ld = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[505])))
	cH = Fn8891(m, b+168, b+880, lb, lc, ld, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[506]))) = cH
	if cH == 0 {
		goto a
	}
	X = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = le
	lf = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[484])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = lf
	lg = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[497])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = lg
	oK = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[507])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = oK
	lh = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[140])))
	li = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[486])))
	lj = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[508])))
	cI = Fn8891(m, b+160, b+880, lh, li, lj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[509]))) = cI
	if cI == 0 {
		goto a
	}
	av = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = lk
	ll = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = ll
	oL = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[510])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = oL
	lm = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[140])))
	ln = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[490])))
	lo = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[511])))
	cJ = Fn8891(m, b+152, b+880, lm, ln, lo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[512]))) = cJ
	if cJ == 0 {
		goto a
	}
	a7 = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = lp
	oM = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[513])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = oM
	lq = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[140])))
	lr = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[494])))
	ls = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[505])))
	cK = Fn8891(m, b+144, b+880, lq, lr, ls, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[514]))) = cK
	if cK == 0 {
		goto a
	}
	E = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = lt
	lu = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = lu
	lv = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = lv
	lw = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = lw
	oN = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[515])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = oN
	lx = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[140])))
	ly = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[236])))
	lz = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[516])))
	cL = Fn8891(m, b+136, b+880, lx, ly, lz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[517]))) = cL
	if cL == 0 {
		goto a
	}
	F = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = lA
	lB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = lB
	lC = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = lC
	lD = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = lD
	oO = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[518])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = oO
	lE = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[140])))
	lF = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[231])))
	lG = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[519])))
	cM = Fn8891(m, b+128, b+880, lE, lF, lG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[520]))) = cM
	if cM == 0 {
		goto a
	}
	Y = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = lH
	lI = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[484])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = lI
	lJ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = lJ
	oP = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[521])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = oP
	lK = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[140])))
	lL = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[486])))
	lM = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[522])))
	cN = Fn8891(m, b+120, b+880, lK, lL, lM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[523]))) = cN
	if cN == 0 {
		goto a
	}
	aw = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = lN
	lO = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = lO
	oQ = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[524])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = oQ
	lP = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[140])))
	lQ = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[490])))
	lR = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[525])))
	cO = Fn8891(m, b+112, b+880, lP, lQ, lR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[526]))) = cO
	if cO == 0 {
		goto a
	}
	a8 = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = lS
	oR = *(*int64)(unsafe.Add(a, uint32(a8)+uint32(_consts[527])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = oR
	lT = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[140])))
	lU = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[174])))
	lV = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[175])))
	cP = Fn8891(m, b+104, b+880, lT, lU, lV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[528]))) = cP
	if cP == 0 {
		goto a
	}
	G = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = lW
	lX = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = lX
	lY = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = lY
	lZ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = lZ
	oS = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[529])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = oS
	l0 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[140])))
	l1 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[236])))
	l2 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[516])))
	cQ = Fn8891(m, b+96, b+880, l0, l1, l2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[530]))) = cQ
	if cQ == 0 {
		goto a
	}
	H = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = l3
	l4 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = l4
	l5 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = l5
	l6 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = l6
	oT = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[531])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = oT
	l7 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[140])))
	l8 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[231])))
	l9 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[532])))
	cR = Fn8891(m, b+88, b+880, l7, l8, l9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[533]))) = cR
	if cR == 0 {
		goto a
	}
	Z = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = ma
	mb = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[484])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = mb
	mc = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = mc
	oU = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[534])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = oU
	md = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[140])))
	me = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[535])))
	mf = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[536])))
	cS = Fn8891(m, b+80, b+880, md, me, mf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[537]))) = cS
	if cS == 0 {
		goto a
	}
	ax = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = mg
	mh = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = mh
	oV = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[538])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = oV
	mi = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[140])))
	mj = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[539])))
	mk = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[540])))
	cT = Fn8891(m, b+72, b+880, mi, mj, mk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[541]))) = cT
	if cT == 0 {
		goto a
	}
	a9 = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = ml
	oW = *(*int64)(unsafe.Add(a, uint32(a9)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = oW
	mm = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[140])))
	mn = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[174])))
	mo = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[175])))
	cU = Fn8891(m, b+64, b+880, mm, mn, mo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[543]))) = cU
	if cU == 0 {
		goto a
	}
	ay = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = mp
	mq = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = mq
	oX = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[544])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = oX
	mr = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[140])))
	ms = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[545])))
	mt = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[546])))
	cV = Fn8891(m, b+56, b+880, mr, ms, mt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[547]))) = cV
	if cV == 0 {
		goto a
	}
	q = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = mu
	mv = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[548])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = mv
	mw = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = mw
	mx = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = mx
	my = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[549])))
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = my
	oY = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[550])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = oY
	mz = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[140])))
	mA = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[231])))
	mB = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[551])))
	cW = Fn8891(m, b+48, b+880, mz, mA, mB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[552]))) = cW
	if cW == 0 {
		goto a
	}
	r = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = mC
	mD = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[548])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = mD
	mE = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = mE
	mF = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[553])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = mF
	mG = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[554])))
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = mG
	oZ = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[555])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = oZ
	mH = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[140])))
	mI = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[231])))
	mJ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[556])))
	cX = Fn8891(m, b+40, b+880, mH, mI, mJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[557]))) = cX
	if cX == 0 {
		goto a
	}
	d = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = mK
	mL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[554])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = mL
	mM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = mM
	mN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[558])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = mN
	cY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = cY
	mO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[559])))
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = mO
	mP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[560])))
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = mP
	mQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[561])))
	*(*int32)(unsafe.Add(a, uint32(b)+912)) = mQ
	mR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[562])))
	*(*int32)(unsafe.Add(a, uint32(b)+916)) = mR
	mS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[563])))
	*(*int32)(unsafe.Add(a, uint32(b)+920)) = mS
	mT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[549])))
	*(*int32)(unsafe.Add(a, uint32(b)+924)) = mT
	mU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[564])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = mU
	mV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[565])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = mV
	o0 = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[566])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o0
	o1 = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[567])))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = base.I64_rotl(o1, int64(32))
	mW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[140])))
	mX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[568])))
	mY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[569])))
	cZ = Fn8891(m, b+32, b+880, mW, mX, mY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[570]))) = cZ
	if cZ == 0 {
		goto a
	}
	az = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = mZ
	m0 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[571])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = m0
	o2 = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[572])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o2
	m1 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[140])))
	m2 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[573])))
	m3 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[574])))
	c0 = Fn8891(m, b+24, b+880, m1, m2, m3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[575]))) = c0
	if c0 == 0 {
		goto a
	}
	I = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = m4
	m5 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[548])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = m5
	m6 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = m6
	m7 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[576])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = m7
	o3 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[577])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o3
	m8 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[140])))
	m9 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[231])))
	na = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[578])))
	c1 = Fn8891(m, b+16, b+880, m8, m9, na, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[579]))) = c1
	if c1 == 0 {
		goto a
	}
	aa = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = nb
	nc = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[548])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = nc
	nd = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = nd
	o4 = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[580])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o4
	ne = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[140])))
	nf = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[231])))
	ng = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[581])))
	c2 = Fn8891(m, b+8, b+880, ne, nf, ng, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[582]))) = c2
	if c2 == 0 {
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c3 {
		ba = 0
		goto b
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c4
	bb = 0
	if c4 == bb {
		c7 = bb
		goto c
	}
	ba = bb
b:
	m.G0 = b + 944
	return ba
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ba = c7
	goto b
a:
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c5 {
		ba = bd
		goto b
	}
	bc = -1
	c6 = c5 + bc
	*(*int32)(unsafe.Add(a, uint32(c))) = c6
	if c6 != 0 {
		ba = bc
		goto b
	}
	c7 = bc
	goto c
}
func Fn10977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var oq, c, gF, gG, or, eC, os, b2, gH, gI, ot, ou, ov, gJ, G, ow int32
	var ox, eD, eE, gK, gL, gM, gN, b3, aY, gO, gP, gQ, D, gR, gS, gT int32
	var gU, dg, oy, oz, oA, oB, gV, gW, E, gX, gY, gZ, oC, g0, oD, g1 int32
	var oE, oF, Z, g2, oG, eF, oH, b4, g3, g4, oI, oJ, oK, g5, az, g6 int32
	var g7, H, g8, g9, ha, hb, hc, oL, eG, oM, b5, hd, he, oN, oO, oP int32
	var hf, I, oQ, hg, oR, hh, oS, oT, J, hi, hj, oU, oV, eH, eI, hk int32
	var hl, hm, hn, b6, ho, aZ, hp, eJ, hq, hr, hs, ht, hu, oW, hv, oX int32
	var hw, oY, oZ, t, hx, o0, eK, o1, b7, hy, hz, o2, o3, o4, hA, aA int32
	var hB, eL, hC, hD, hE, hF, o5, eM, o6, b8, hG, hH, o7, o8, o9, hI int32
	var aB, hJ, hK, hL, hM, hN, hO, pa, hP, pb, hQ, pc, hR, hS, hT, pd int32
	var eN, pe, b9, hU, hV, pf, pg, ph, hW, K, pi, hX, pj, hY, pk, pl int32
	var L, hZ, h0, pm, pn, eO, eP, h1, h2, h3, h4, ca, h5, a0, h6, eQ int32
	var h7, h8, h9, ia, ib, po, aa, pp, pq, a1, ic, id, ie, ig, ih, ii int32
	var ij, pr, ps, ab, pt, ik, pu, il, pv, pw, N, B, im, in, px, py int32
	var eR, eS, io, ip, iq, ir, cb, is, eT, it, iu, iv, iw, ix, pz, iy int32
	var pA, iz, pB, pC, ac, pD, pE, a2, iA, iB, ad, iC, iD, iE, iF, pF int32
	var pG, s, pH, iG, pI, iH, pJ, pK, O, P, iI, iJ, pL, pM, eU, eV int32
	var iK, iL, iM, iN, cc, iO, eW, iP, iQ, iR, iS, iT, pN, iU, pO, iV int32
	var pP, pQ, Q, iW, iX, pR, pS, eX, eY, iY, iZ, i0, i1, cd, i2, eZ int32
	var i3, i4, i5, i6, i7, ae, i8, pT, e0, pU, ce, i9, ja, pV, pW, pX int32
	var jb, R, pY, pZ, e1, e2, jc, jd, je, jf, cf, a3, jg, jh, ji, e3 int32
	var jj, jk, jl, jm, dh, jn, af, p0, p1, jo, jp, e4, jq, p2, jr, e5 int32
	var js, i, b, e, p3, e6, jt, p4, p5, di, ju, p6, p7, jv, jw, jx int32
	var dj, S, p8, jy, aC, jz, T, n, e7, dk, jA, cg, d, aD, U, aE int32
	var f, aF, g, aG, j, aH, k, aI, l, aJ, p9, qa, jB, qb, e8, jC int32
	var e9, jD, jE, fa, fb, jF, jG, qc, qd, qe, jH, jI, jJ, jK, qf, dl int32
	var jL, jM, jN, qg, jO, qh, jP, qi, qj, ag, jQ, qk, fc, ql, ch, jR int32
	var jS, qm, qn, qo, jT, aK, jU, jV, jW, jX, jY, jZ, dm, j0, j1, qp int32
	var j2, qq, j3, qr, qs, ah, j4, qt, qu, a4, j5, j6, j7, j8, j9, ka int32
	var qv, qw, kb, kc, kd, qx, fd, dn, ke, qy, kf, qz, kg, qA, qB, ai int32
	var qC, qD, a5, kh, ki, kj, kk, kl, km, do, kn, ko, qE, kp, qF, kq int32
	var qG, qH, aj, kr, qI, qJ, a6, ks, kt, ku, kv, kw, kx, qK, qL, V int32
	var qM, qN, qO, a7, qP, qQ, fe, ff, ky, kz, kA, kB, a8, kC, dp, kD int32
	var qR, aL, kE, dq, kF, kG, kH, kI, kJ, kK, fg, kL, kM, kN, kO, kP int32
	var qS, kQ, qT, kR, qU, qV, ak, qW, qX, a9, kS, kT, kU, kV, kW, kX int32
	var fh, qY, dr, kY, kZ, qZ, q0, q1, ds, k0, k1, q2, q3, ba, k2, k3 int32
	var k4, k5, dt, k6, k7, q4, q5, bb, k8, k9, la, q6, q7, W, q8, q9 int32
	var ra, bc, ci, rb, rc, fi, fj, lb, lc, ld, le, lf, du, bd, lg, rd int32
	var aM, lh, dv, li, lj, lk, ll, lm, ln, fk, lo, lp, lq, fl, lr, ls int32
	var al, h, dw, lt, re, lu, rf, rg, fm, fn, fo, dx, dy, dz, dA, lv int32
	var lw, fp, fq, fr, lx, o, p, ly, dB, u, lz, lA, lB, lC, lD, lE int32
	var rh, ri, be, fs, lF, lG, lH, rj, rk, rl, rm, rn, ro, rp, rq, lI int32
	var lJ, rr, bf, lK, lL, lM, lN, ft, y, lO, lP, lQ, dC, C, rs, fu int32
	var lR, rt, lS, ru, lT, F, lU, lV, lW, lX, lY, rv, rw, q, lZ, l5 int32
	var dD, l6, rx, ry, l7, l8, dE, l9, rz, ma, fv, mb, mc, cj, rA, rB int32
	var rC, rD, fw, md, me, mf, rE, rF, rG, dF, mg, fx, mh, fy, mi, mj int32
	var ck, cl, mk, ml, z, mm, mn, mo, rH, fz, aN, cm, mp, rI, rJ, mq int32
	var mr, ms, mt, mu, mv, r, A, mw, mx, my, mz, rK, rL, rM, rN, mA int32
	var mB, mC, mD, dG, mE, rO, rP, mF, dH, mG, rQ, rR, fA, fB, mH, mI int32
	var mJ, mK, rS, mL, mM, rT, rU, rV, mN, fC, fD, mO, mP, mQ, mR, mS int32
	var mT, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, bg int32
	var dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, mU, mV, mW, am, d6, d7 int32
	var X, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS int32
	var fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, mX, f3, f4, f5, f6, mY int32
	var mZ, m0, m1, m2, m3, Y, m4, m5, m6, m7, m8, m9, na, aO, nb, nc int32
	var nd, ne, nf, ng, nh, ni, nj, nk, nl, nm, nn, no, np, nq, nr, ns int32
	var nt, nu, nv, nw, nx, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, nI int32
	var nJ, nK, nL, nM, nN, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br int32
	var bs, bt, bu, bv, nO, f7, f8, cn, f9, ga, gb, gc, gd, ge, gf, gg int32
	var gh, gi, gj, gk, gl, gm, nP, nQ, gn, gp, gq, gr, gs, gt, gu, gv int32
	var gw, gx, gy, gz, gA, gB, gC, gD, co, cp, cq, cr, cs, ct, cu, cv int32
	var cw, cx, cy, cz, cA, cB, cC, cD, nR, nS, bw, bx, by, bz, bA, bB int32
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, d8, d9, ea, eb, ec, ed int32
	var ee, ef, eg, eh, ei, ej, ek, el, em, en, nT, nU, bM, bN, bO, bP int32
	var bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, cE, cF, cG, cH, cI int32
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, nV, nW, cT, cU, cV, cW int32
	var aP, eo, cX, cY, cZ, c0, c1, c2, c3, aQ, nX, nY, nZ, n0, n1, gE int32
	var c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, n2, n3, n4, v int32
	var w, x, n5, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, ep int32
	var eq, er, es, et, eu, ev, ew, ex, ey, ez, n6, n7, b1, eA, eB, aR int32
	var aS, aT, aU, aV, aW, aX, n8, n9, oa, ob, oc, od, oe, of, og, oh int32
	var oi, oj, ok, ol, om, on int32
	var rW, rX, oo, op int64
	var rY float64
	_, _, _ = rD, rG, rV
	oq = m.G0
	c = oq - 80
	m.G0 = c
	gF = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < gF {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = gF + 1
bN:
	gG = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[583])))
	eC = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[584])))
	os = *(*int32)(unsafe.Add(a, uint32(eC)+12))
	b2 = m.Env.X_PyDict_GetItem_KnownHash(m, or, eC, os)
	a = m.M
	if b2 == 0 {
		goto bO
	}
	gH = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < gH {
		G = b2
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = gH + 1
	G = b2
ab:
	ow = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ox = m.G27
	if ow == ox {
		goto bP
	}
	b3 = G
	aY = 0
	gO = c + 52
	gP = -2147483647
bQ:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aY
	gQ = 0
	D = Fn10758(m, b3, gO, gP, gQ)
	a = m.M
	if aY == gQ {
		goto q
	}
	gR = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gR {
		goto q
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = gS
	if gS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
q:
	gT = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < gT {
		goto ac
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = gU
	if gU != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
ac:
	dg = 0
	if D == dg {
		n4 = dg
		goto ad
	}
	oy = m.G22
	if D == oy {
		goto ae
	}
	oz = m.G21
	if D == oz {
		goto ae
	}
	oA = m.G5
	if D != oA {
		goto bR
	}
ae:
	oB = m.G22
	gX = base.B2i32(D == oB)
bS:
	gY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gY {
		goto af
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gZ
	if gZ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
af:
	if gX != 0 {
		goto bT
	}
	oC = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[585])))
	oD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(oD)+72))
	if g1 == 0 {
		goto bU
	}
	oE = m.T0[g1].(func(*base.Module, int32, int32) int32)(m, l0, g0)
	a = m.M
	Z = oE
bV:
	if Z != 0 {
		goto bW
	}
	v = l3
	w = 908
	x = dg
c:
	n5 = m.G1
	Fn10771(m, n5+64903, w, n5+2309)
	a = m.M
	an = 0
	ao = v
	ap = c
	aq = an
	ar = x
	as = an
	at = an
	au = an
	av = an
	aw = an
	ax = an
	ay = an
e:
	if ar == 0 {
		b1 = ao
		eA = ap
		eB = aq
		aR = as
		aS = at
		aT = au
		aU = av
		aV = aw
		aW = ax
		aX = ay
		goto r
	}
	ep = ao
	eq = ap
	er = aq
	es = ar
	et = as
	eu = at
	ev = au
	ew = av
	ex = aw
	ey = ax
	ez = ay
bX:
	n6 = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < n6 {
		b1 = ep
		eA = eq
		eB = er
		aR = et
		aS = eu
		aT = ev
		aU = ew
		aV = ex
		aW = ey
		aX = ez
		goto r
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = n7
	if n7 != 0 {
		b1 = ep
		eA = eq
		eB = er
		aR = et
		aS = eu
		aT = ev
		aU = ew
		aV = ex
		aW = ey
		aX = ez
		goto r
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
	b1 = ep
	eA = eq
	eB = er
	aR = et
	aS = eu
	aT = ev
	aU = ew
	aV = ex
	aW = ey
	aX = ez
r:
	if aX == 0 {
		goto s
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < n8 {
		goto s
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = n9
	if n9 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
s:
	if aW == 0 {
		goto t
	}
	oa = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < oa {
		goto t
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ob
	if ob != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
t:
	if aV == 0 {
		goto u
	}
	oc = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < oc {
		goto u
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = od
	if od != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
u:
	if aU == 0 {
		goto v
	}
	oe = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < oe {
		goto v
	}
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = of
	if of != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
v:
	if aT == 0 {
		goto w
	}
	og = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < og {
		goto w
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = oh
	if oh != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
w:
	if aS == 0 {
		goto x
	}
	oi = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < oi {
		goto x
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = oj
	if oj != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
x:
	if aR == 0 {
		goto y
	}
	ok = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ok {
		goto y
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ol
	if ol != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
y:
	om = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < om {
		goto ag
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = on
	if on != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
ag:
	m.G0 = eA + 80
	return eB
ad:
	v = l3
	w = 906
	x = n4
	goto c
ah:
	n4 = 0
	goto ad
bO:
	gI = m.Env.PyErr_Occurred(m)
	a = m.M
	if gI == 0 {
		goto bY
	}
	ot = m.G13
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	ov = m.Env.PyErr_GivenExceptionMatches(m, gI, ou)
	a = m.M
	if ov == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bY:
	gJ = Fn10774(m, eC)
	a = m.M
	if gJ == 0 {
		goto ah
	}
	G = gJ
	goto ab
bP:
	eD = *(*int32)(unsafe.Add(a, uint32(G)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(G)+12))
	gK = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < gK {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(eE))) = gK + 1
bZ:
	gL = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < gL {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(eD))) = gL + 1
b0:
	gM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gM {
		goto ai
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gN
	if gN != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ai:
	b3 = eD
	aY = eE
	gO = c + 48
	gP = 2
	goto bQ
z:
	n2 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < n2 {
		ao = c4
		ap = c5
		aq = c6
		ar = c8
		as = c9
		at = da
		au = db
		av = dc
		aw = dd
		ax = de
		ay = df
		goto e
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = n3
	if n3 != 0 {
		ao = c4
		ap = c5
		aq = c6
		ar = c8
		as = c9
		at = da
		au = db
		av = dc
		aw = dd
		ax = de
		ay = df
		goto e
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
	ao = c4
	ap = c5
	aq = c6
	ar = c8
	as = c9
	at = da
	au = db
	av = dc
	aw = dd
	ax = de
	ay = df
	goto e
k:
	if aP == 0 {
		goto A
	}
	nX = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < nX {
		goto A
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = nY
	if nY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
A:
	if aQ == 0 {
		goto B
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < nZ {
		goto B
	}
	n0 = nZ + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = n0
	if n0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
B:
	n1 = m.G1
	Fn10771(m, n1+64903, eo, n1+2309)
	a = m.M
	gE = 0
	if cV == gE {
		ao = cT
		ap = cU
		aq = gE
		ar = cW
		as = cX
		at = cY
		au = cZ
		av = c0
		aw = c1
		ax = c2
		ay = c3
		goto e
	}
	c4 = cT
	c5 = cU
	c6 = gE
	c7 = cV
	c8 = cW
	c9 = cX
	da = cY
	db = cZ
	dc = c0
	dd = c1
	de = c2
	df = c3
	goto z
C:
	nV = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < nV {
		cT = cE
		cU = cF
		cV = cG
		cW = cI
		aP = cJ
		eo = cK
		cX = cL
		cY = cM
		cZ = cN
		c0 = cO
		c1 = cP
		c2 = cQ
		c3 = cR
		aQ = cS
		goto k
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = nW
	if nW != 0 {
		cT = cE
		cU = cF
		cV = cG
		cW = cI
		aP = cJ
		eo = cK
		cX = cL
		cY = cM
		cZ = cN
		c0 = cO
		c1 = cP
		c2 = cQ
		c3 = cR
		aQ = cS
		goto k
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
	cT = cE
	cU = cF
	cV = cG
	cW = cI
	aP = cJ
	eo = cK
	cX = cL
	cY = cM
	cZ = cN
	c0 = cO
	c1 = cP
	c2 = cQ
	c3 = cR
	aQ = cS
	goto k
g:
	if bP == 0 {
		cT = bM
		cU = bN
		cV = bO
		cW = bQ
		aP = bR
		eo = bS
		cX = bT
		cY = bU
		cZ = bV
		c0 = bW
		c1 = bX
		c2 = bY
		c3 = bZ
		aQ = b0
		goto k
	}
	cE = bM
	cF = bN
	cG = bO
	cH = bP
	cI = bQ
	cJ = bR
	cK = bS
	cL = bT
	cM = bU
	cN = bV
	cO = bW
	cP = bX
	cQ = bY
	cR = bZ
	cS = b0
	goto C
aj:
	nT = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < nT {
		bM = d8
		bN = d9
		bO = eb
		bP = ec
		bQ = ed
		bR = ee
		bS = ef
		bT = eg
		bU = eh
		bV = ei
		bW = ej
		bX = ek
		bY = el
		bZ = em
		b0 = en
		goto g
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = nU
	if nU != 0 {
		bM = d8
		bN = d9
		bO = eb
		bP = ec
		bQ = ed
		bR = ee
		bS = ef
		bT = eg
		bU = eh
		bV = ei
		bW = ej
		bX = ek
		bY = el
		bZ = em
		b0 = en
		goto g
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
	bM = d8
	bN = d9
	bO = eb
	bP = ec
	bQ = ed
	bR = ee
	bS = ef
	bT = eg
	bU = eh
	bV = ei
	bW = ej
	bX = ek
	bY = el
	bZ = em
	b0 = en
	goto g
h:
	if by == 0 {
		bM = bw
		bN = bx
		bO = bz
		bP = bA
		bQ = bB
		bR = bC
		bS = bD
		bT = bE
		bU = bF
		bV = bG
		bW = bH
		bX = bI
		bY = bJ
		bZ = bK
		b0 = bL
		goto g
	}
	d8 = bw
	d9 = bx
	ea = by
	eb = bz
	ec = bA
	ed = bB
	ee = bC
	ef = bD
	eg = bE
	eh = bF
	ei = bG
	ej = bH
	ek = bI
	el = bJ
	em = bK
	en = bL
	goto aj
D:
	nR = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < nR {
		bw = co
		bx = c
		by = cp
		bz = cq
		bA = cr
		bB = cs
		bC = ct
		bD = cu
		bE = cv
		bF = cw
		bG = cx
		bH = cy
		bI = cz
		bJ = cA
		bK = cB
		bL = cC
		goto h
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = nS
	if nS != 0 {
		bw = co
		bx = c
		by = cp
		bz = cq
		bA = cr
		bB = cs
		bC = ct
		bD = cu
		bE = cv
		bF = cw
		bG = cx
		bH = cy
		bI = cz
		bJ = cA
		bK = cB
		bL = cC
		goto h
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
	bw = co
	bx = c
	by = cp
	bz = cq
	bA = cr
	bB = cs
	bC = ct
	bD = cu
	bE = cv
	bF = cw
	bG = cx
	bH = cy
	bI = cz
	bJ = cA
	bK = cB
	bL = cC
	goto h
ak:
	if gD == 0 {
		bw = gn
		bx = c
		by = gp
		bz = gq
		bA = gr
		bB = gs
		bC = gt
		bD = gu
		bE = gv
		bF = gw
		bG = gx
		bH = gy
		bI = gz
		bJ = gA
		bK = gB
		bL = gC
		goto h
	}
	co = gn
	cp = gp
	cq = gq
	cr = gr
	cs = gs
	ct = gt
	cu = gu
	cv = gv
	cw = gw
	cx = gx
	cy = gy
	cz = gz
	cA = gA
	cB = gB
	cC = gC
	cD = gD
	goto D
E:
	nP = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < nP {
		goto al
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = nQ
	if nQ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
al:
	gn = f7
	gp = f8
	gq = gk
	gr = f9
	gs = ga
	gt = gb
	gu = gc
	gv = gd
	gw = ge
	gx = gf
	gy = gg
	gz = gh
	gA = gi
	gB = gj
	gC = gm
	gD = gl
	goto ak
f:
	nO = 0
	f7 = bh
	f8 = bi
	cn = bj
	f9 = bk
	ga = bl
	gb = nO
	gc = bm
	gd = bn
	ge = bo
	gf = bp
	gg = bq
	gh = br
	gi = bs
	gj = bt
	gk = bu
	gl = bv
	gm = nO
	goto E
am:
	bh = nA
	bi = nB
	bj = nC
	bk = 0
	bl = nD
	bm = nE
	bn = nF
	bo = nG
	bp = nH
	bq = nI
	br = nJ
	bs = nK
	bt = nL
	bu = nM
	bv = nN
	goto f
an:
	nA = nn
	nB = 0
	nC = no
	nD = np
	nE = nq
	nF = nr
	nG = ns
	nH = nt
	nI = nu
	nJ = nv
	nK = nw
	nL = nx
	nM = ny
	nN = nz
	goto am
ao:
	nn = nb
	no = nc
	np = nd
	nq = ne
	nr = nf
	ns = ng
	nt = nh
	nu = ni
	nv = nj
	nw = nk
	nx = nl
	ny = nm
	nz = 0
	goto an
ap:
	aO = 0
	nb = l3
	nc = m7
	nd = m8
	ne = m9
	nf = aO
	ng = aO
	nh = aO
	ni = aO
	nj = aO
	nk = aO
	nl = aO
	nm = na
	goto ao
aq:
	m6 = 0
	m7 = m4
	m8 = m6
	m9 = m5
	na = m6
	goto ap
ar:
	m4 = Z
	m5 = 908
	goto aq
F:
	v = l3
	w = 909
	x = 0
	goto c
as:
	Y = 0
	co = l3
	cp = mY
	cq = Y
	cr = mZ
	cs = Y
	ct = m0
	cu = m1
	cv = Y
	cw = Y
	cx = Y
	cy = Y
	cz = Y
	cA = Y
	cB = Y
	cC = m2
	cD = m3
	goto D
G:
	f6 = 0
	mY = f6
	mZ = f6
	m0 = f6
	m1 = f3
	m2 = f4
	m3 = f5
	goto as
H:
	mX = 0
	d8 = fQ
	d9 = c
	ea = fR
	eb = fS
	ec = fT
	ed = fU
	ee = mX
	ef = fV
	eg = fW
	eh = fX
	ei = fY
	ej = fZ
	ek = f0
	el = f1
	em = f2
	en = mX
	goto aj
I:
	fQ = fE
	fR = fF
	fS = fG
	fT = 0
	fU = fH
	fV = fI
	fW = fJ
	fX = fK
	fY = fL
	fZ = fM
	f0 = fN
	f1 = fO
	f2 = fP
	goto H
l:
	X = 0
	fE = l3
	fF = d6
	fG = X
	fH = X
	fI = d7
	fJ = X
	fK = X
	fL = X
	fM = X
	fN = X
	fO = X
	fP = X
	goto I
at:
	d6 = t
	d7 = 910
	goto l
au:
	am = 0
	fQ = l3
	fR = t
	fS = mV
	fT = mW
	fU = am
	fV = eL
	fW = am
	fX = am
	fY = am
	fZ = am
	f0 = am
	f1 = am
	f2 = am
	goto H
J:
	v = l3
	w = 911
	x = 0
	goto c
av:
	v = l3
	w = 913
	x = 0
	goto c
aw:
	v = l3
	w = 915
	x = 0
	goto c
ax:
	v = l3
	w = 917
	x = 0
	goto c
m:
	mU = 0
	bh = i
	bi = mU
	bj = dW
	bk = dX
	bl = b
	bm = dY
	bn = dZ
	bo = d0
	bp = d1
	bq = d2
	br = d3
	bs = d4
	bt = e
	bu = d5
	bv = mU
	goto f
ay:
	dW = n
	dX = y
	dY = lQ
	dZ = 0
	d0 = f
	d1 = g
	d2 = j
	d3 = u
	d4 = d
	d5 = dC
	goto m
K:
	bg = 0
	if dK == bg {
		bw = dI
		bx = c
		by = dJ
		bz = bg
		bA = dL
		bB = dM
		bC = dN
		bD = dO
		bE = dP
		bF = dQ
		bG = dR
		bH = dS
		bI = dT
		bJ = dU
		bK = dV
		bL = bg
		goto h
	}
	f7 = dI
	f8 = dJ
	cn = dK
	f9 = dL
	ga = dM
	gb = dN
	gc = dO
	gd = dP
	ge = dQ
	gf = dR
	gg = dS
	gh = dT
	gi = dU
	gj = dV
	gk = bg
	gl = bg
	gm = bg
	goto E
bR:
	gV = 0
	gW = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if gV <= gW {
		gX = gW
		goto bS
	}
	E = 0
	dI = l3
	dJ = E
	dK = D
	dL = E
	dM = E
	dN = gV
	dO = 906
	dP = E
	dQ = E
	dR = E
	dS = E
	dT = E
	dU = E
	dV = E
	goto K
L:
	jA = c + 52
	cg = 0
	aD = di
	aE = e7
	aF = cg
	aG = cg
	aH = cg
	aI = cg
	aJ = cg
	d = aD
	U = aE
	f = aF
	g = aG
	j = aH
	k = aI
	l = aJ
M:
	if dk != 0 {
		goto b1
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	qa = m.G28
	jB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if p9 != qa {
		goto b2
	}
	if jB <= U {
		goto n
	}
	qb = *(*int32)(unsafe.Add(a, uint32(n)+12))
	e8 = *(*int32)(unsafe.Add(a, uint32(qb+U<<2)))
	jC = *(*int32)(unsafe.Add(a, uint32(e8)))
	if jC < 1073741824 {
		jE = jC
		fa = e8
		goto az
	}
	fb = e8
aA:
	dB = U + 1
	u = fb
b3:
	if k == 0 {
		goto N
	}
	lz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < lz {
		goto N
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = lA
	if lA != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
N:
	lB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < lB {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = lB + 1
b4:
	if l == 0 {
		goto O
	}
	lC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < lC {
		goto O
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = lD
	if lD != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
O:
	lE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	rh = m.G24
	ri = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[586])))
	if lE != rh {
		goto b5
	}
	fs = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fs&1 == 0 {
		goto b6
	}
	lF = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < lF {
		y = be
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = lF + 1
	y = be
aB:
	lO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < lO {
		goto aC
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = lP
	if lP != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aC:
	lQ = 924
	dC = 0
	C = m.Env.PySequence_List(m, i)
	a = m.M
	if C == dC {
		goto ay
	}
	rs = *(*int32)(unsafe.Add(a, uint32(C)+16))
	fu = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if rs <= fu {
		goto b7
	}
	lR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < lR {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = lR + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = fu + 1
	rt = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(rt+fu<<2))) = d
b9:
	F = m.Env.PyList_AsTuple(m, C)
	a = m.M
	lU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < lU {
		goto aD
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = lV
	if lV != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aD:
	if F == 0 {
		goto ay
	}
	if j == 0 {
		goto P
	}
	lW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < lW {
		goto P
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = lX
	if lX != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	lY = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < lY {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = lY + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = u
	rv = m.G1
	rw = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[587])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l0
	q = m.Env.PyObject_VectorcallMethod(m, rw, c+48, int32(-2147483643), int32(0))
	a = m.M
	lZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < lZ {
		goto aE
	}
	l5 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = l5
	if l5 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aE:
	dD = 925
	if q != 0 {
		goto cb
	}
	dW = n
	dX = y
	dY = dD
	dZ = 0
	d0 = f
	d1 = g
	d2 = F
	d3 = u
	d4 = d
	d5 = dC
	goto m
Q:
	jz = m.G1
	Fn10771(m, jz+64903, 918, jz+2309)
	a = m.M
	T = 0
	c4 = l3
	c5 = c
	c6 = T
	c7 = ae
	c8 = T
	c9 = T
	da = T
	db = T
	dc = T
	dd = T
	de = T
	df = T
	goto z
bT:
	p0 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	p1 = int32(*(*uint8)(unsafe.Add(a, uint32(p0)+87)))
	if p1&4 == 0 {
		goto cc
	}
	jo = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < jo {
		i = l3
		goto cd
	}
	jp = jo + 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = jp
	jr = l3
	e5 = jp
ce:
	if 1073741823 < e5 {
		goto aF
	}
	js = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = js
	if js != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
aF:
	i = jr
cd:
	b = m.Env.PyList_New(m, int32(0))
	a = m.M
	if b != 0 {
		goto cf
	}
	v = i
	w = 921
	x = 0
	goto c
bU:
	oF = m.Env.PyObject_GetAttr(m, l0, g0)
	a = m.M
	Z = oF
	goto bV
bW:
	g2 = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[583])))
	eF = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[588])))
	oH = *(*int32)(unsafe.Add(a, uint32(eF)+12))
	b4 = m.Env.X_PyDict_GetItem_KnownHash(m, oG, eF, oH)
	a = m.M
	if b4 == 0 {
		goto cg
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < g3 {
		az = b4
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = g3 + 1
	az = b4
aG:
	g6 = 0
	g7 = Fn10956(m, Z, az)
	a = m.M
	if g6 <= g7 {
		goto ch
	}
	H = 0
	nA = l3
	nB = az
	nC = Z
	nD = H
	nE = 908
	nF = H
	nG = H
	nH = H
	nI = H
	nJ = H
	nK = H
	nL = H
	nM = g6
	nN = H
	goto am
cg:
	g4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g4 == 0 {
		goto ci
	}
	oI = m.G13
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	oK = m.Env.PyErr_GivenExceptionMatches(m, g4, oJ)
	a = m.M
	if oK == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ci:
	g5 = Fn10774(m, eF)
	a = m.M
	if g5 == 0 {
		goto ar
	}
	az = g5
	goto aG
ch:
	g8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < g8 {
		goto aH
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = g9
	if g9 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aH:
	ha = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ha {
		goto aI
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hb
	if hb != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aI:
	if g7 == 0 {
		goto cj
	}
	hc = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[583])))
	eG = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[589])))
	oM = *(*int32)(unsafe.Add(a, uint32(eG)+12))
	b5 = m.Env.X_PyDict_GetItem_KnownHash(m, oL, eG, oM)
	a = m.M
	if b5 == 0 {
		goto ck
	}
	hd = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < hd {
		I = b5
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = hd + 1
	I = b5
aJ:
	oQ = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[590])))
	oR = *(*int32)(unsafe.Add(a, uint32(I)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(oR)+72))
	if hh == 0 {
		goto cl
	}
	oS = m.T0[hh].(func(*base.Module, int32, int32) int32)(m, I, hg)
	a = m.M
	J = oS
cm:
	if J != 0 {
		goto cn
	}
	f3 = 909
	f4 = 0
	f5 = I
	goto G
i:
	i8 = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[583])))
	e0 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[591])))
	pU = *(*int32)(unsafe.Add(a, uint32(e0)+12))
	ce = m.Env.X_PyDict_GetItem_KnownHash(m, pT, e0, pU)
	a = m.M
	if ce == 0 {
		goto co
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < i9 {
		R = ce
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = i9 + 1
	R = ce
aK:
	pY = *(*int32)(unsafe.Add(a, uint32(R)+4))
	pZ = m.G27
	if pY == pZ {
		goto cp
	}
	cf = R
	a3 = 0
	jg = c + 52
	jh = -2147483646
cq:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a3
	ji = 0
	e3 = Fn10758(m, cf, jg, jh, ji)
	a = m.M
	if a3 == ji {
		goto R
	}
	jj = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < jj {
		goto R
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = jk
	if jk != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
R:
	jl = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < jl {
		goto aL
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = jm
	if jm != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
aL:
	if e3 == 0 {
		goto Q
	}
	dh = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if dh != 0 {
		goto cr
	}
	m7 = e3
	m8 = 0
	m9 = 918
	na = ae
	goto ap
cj:
	oW = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[585])))
	oX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(oX)+72))
	if hw == 0 {
		goto cs
	}
	oY = m.T0[hw].(func(*base.Module, int32, int32) int32)(m, l0, hv)
	a = m.M
	t = oY
ct:
	if t != 0 {
		goto cu
	}
	v = l3
	w = 910
	x = 0
	goto c
ck:
	he = m.Env.PyErr_Occurred(m)
	a = m.M
	if he == 0 {
		goto cv
	}
	oN = m.G13
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	oP = m.Env.PyErr_GivenExceptionMatches(m, he, oO)
	a = m.M
	if oP == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cv:
	hf = Fn10774(m, eG)
	a = m.M
	if hf == 0 {
		goto F
	}
	I = hf
	goto aJ
cl:
	oT = m.Env.PyObject_GetAttr(m, I, hg)
	a = m.M
	J = oT
	goto cm
cn:
	hi = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hi {
		goto aM
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hj
	if hj != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aM:
	oU = *(*int32)(unsafe.Add(a, uint32(J)+4))
	oV = m.G27
	if oU == oV {
		goto cw
	}
	b6 = J
	ho = c + 52
	aZ = 0
	hp = -2147483648
cx:
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = eJ
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aZ
	hq = Fn10758(m, b6, ho, hp, eJ)
	a = m.M
	if aZ == eJ {
		goto S
	}
	hr = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hr {
		goto S
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hs
	if hs != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
S:
	ht = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < ht {
		goto aN
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = hu
	if hu != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
aN:
	if hq == 0 {
		goto F
	}
	ae = hq
	goto i
cw:
	eH = *(*int32)(unsafe.Add(a, uint32(J)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(J)+12))
	hk = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < hk {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(eI))) = hk + 1
cy:
	hl = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < hl {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(eH))) = hl + 1
cz:
	hm = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hm {
		goto aO
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hn
	if hn != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aO:
	b6 = eH
	ho = c + 48
	aZ = eI
	hp = 1
	goto cx
cs:
	oZ = m.Env.PyObject_GetAttr(m, l0, hv)
	a = m.M
	t = oZ
	goto ct
cu:
	hx = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[583])))
	eK = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[592])))
	o1 = *(*int32)(unsafe.Add(a, uint32(eK)+12))
	b7 = m.Env.X_PyDict_GetItem_KnownHash(m, o0, eK, o1)
	a = m.M
	if b7 == 0 {
		goto cA
	}
	hy = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < hy {
		aA = b7
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = hy + 1
	aA = b7
aP:
	hB = 0
	eL = 910
	hC = Fn10956(m, t, aA)
	a = m.M
	if hC < hB {
		mV = hB
		mW = aA
		goto au
	}
	hD = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hD {
		goto aQ
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hE
	if hE != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aQ:
	if hC != 0 {
		goto cB
	}
	hF = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[583])))
	eM = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[593])))
	o6 = *(*int32)(unsafe.Add(a, uint32(eM)+12))
	b8 = m.Env.X_PyDict_GetItem_KnownHash(m, o5, eM, o6)
	a = m.M
	if b8 == 0 {
		goto cC
	}
	hG = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < hG {
		aB = b8
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = hG + 1
	aB = b8
aR:
	hJ = 0
	hK = Fn10956(m, t, aB)
	a = m.M
	if hK < hJ {
		mV = hJ
		mW = aB
		goto au
	}
	hL = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < hL {
		goto aS
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = hM
	if hM != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aS:
	hN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hN {
		goto aT
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hO
	if hO != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aT:
	if hK != 0 {
		goto o
	}
	pa = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[585])))
	pb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(pb)+72))
	if hQ == 0 {
		goto cD
	}
	pc = m.T0[hQ].(func(*base.Module, int32, int32) int32)(m, l0, hP)
	a = m.M
	aa = pc
cE:
	if aa != 0 {
		goto cF
	}
	v = l3
	w = 912
	x = 0
	goto c
cA:
	hz = m.Env.PyErr_Occurred(m)
	a = m.M
	if hz == 0 {
		goto cG
	}
	o2 = m.G13
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	o4 = m.Env.PyErr_GivenExceptionMatches(m, hz, o3)
	a = m.M
	if o4 == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cG:
	hA = Fn10774(m, eK)
	a = m.M
	if hA == 0 {
		goto at
	}
	aA = hA
	goto aP
cD:
	po = m.Env.PyObject_GetAttr(m, l0, hP)
	a = m.M
	aa = po
	goto cE
o:
	hT = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[583])))
	eN = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[589])))
	pe = *(*int32)(unsafe.Add(a, uint32(eN)+12))
	b9 = m.Env.X_PyDict_GetItem_KnownHash(m, pd, eN, pe)
	a = m.M
	if b9 == 0 {
		goto cH
	}
	hU = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < hU {
		K = b9
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = hU + 1
	K = b9
aU:
	pi = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[594])))
	pj = *(*int32)(unsafe.Add(a, uint32(K)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(pj)+72))
	if hY == 0 {
		goto cI
	}
	pk = m.T0[hY].(func(*base.Module, int32, int32) int32)(m, K, hX)
	a = m.M
	L = pk
cJ:
	if L != 0 {
		goto cK
	}
	m4 = K
	m5 = 911
	goto aq
cB:
	hR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hR {
		goto o
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hS
	if hS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto o
cC:
	hH = m.Env.PyErr_Occurred(m)
	a = m.M
	if hH == 0 {
		goto cL
	}
	o7 = m.G13
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)))
	o9 = m.Env.PyErr_GivenExceptionMatches(m, hH, o8)
	a = m.M
	if o9 == 0 {
		d6 = t
		d7 = eL
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cL:
	hI = Fn10774(m, eM)
	a = m.M
	if hI == 0 {
		d6 = t
		d7 = eL
		goto l
	}
	aB = hI
	goto aR
cH:
	hV = m.Env.PyErr_Occurred(m)
	a = m.M
	if hV == 0 {
		goto cM
	}
	pf = m.G13
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	ph = m.Env.PyErr_GivenExceptionMatches(m, hV, pg)
	a = m.M
	if ph == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cM:
	hW = Fn10774(m, eN)
	a = m.M
	if hW == 0 {
		goto J
	}
	K = hW
	goto aU
cI:
	pl = m.Env.PyObject_GetAttr(m, K, hX)
	a = m.M
	L = pl
	goto cJ
cK:
	hZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hZ {
		goto aV
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = h0
	if h0 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aV:
	pm = *(*int32)(unsafe.Add(a, uint32(L)+4))
	pn = m.G27
	if pm == pn {
		goto cN
	}
	ca = L
	h5 = c + 52
	a0 = 0
	h6 = -2147483648
cO:
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = eQ
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a0
	h7 = Fn10758(m, ca, h5, h6, eQ)
	a = m.M
	if a0 == eQ {
		goto T
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < h8 {
		goto T
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = h9
	if h9 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
T:
	ia = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ia {
		goto aW
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = ib
	if ib != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
aW:
	if h7 == 0 {
		goto J
	}
	ae = h7
	goto i
cN:
	eO = *(*int32)(unsafe.Add(a, uint32(L)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(L)+12))
	h1 = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < h1 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(eP))) = h1 + 1
cP:
	h2 = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < h2 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(eO))) = h2 + 1
cQ:
	h3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < h3 {
		goto aX
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = h4
	if h4 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aX:
	ca = eO
	h5 = c + 48
	a0 = eP
	h6 = 1
	goto cO
cF:
	pp = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[595])))
	a1 = Fn10757(m, pq)
	a = m.M
	if a1 == 0 {
		d6 = aa
		d7 = 912
		goto l
	}
	ic = 0
	id = Fn10956(m, aa, a1)
	a = m.M
	if !(ic <= id) {
		ie = 0
		mY = aa
		mZ = ie
		m0 = ie
		m1 = 912
		m2 = ic
		m3 = a1
		goto as
	}
	ig = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ig {
		goto aY
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ih
	if ih != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aY:
	ii = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ii {
		goto aZ
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ij
	if ij != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aZ:
	if id == 0 {
		goto cR
	}
	pr = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[589])))
	ab = Fn10757(m, ps)
	a = m.M
	if ab == 0 {
		goto av
	}
	pt = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[596])))
	pu = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	il = *(*int32)(unsafe.Add(a, uint32(pu)+72))
	if il == 0 {
		goto cS
	}
	pv = m.T0[il].(func(*base.Module, int32, int32) int32)(m, ab, ik)
	a = m.M
	N = pv
cT:
	if N != 0 {
		goto cU
	}
	B = 0
	cE = l3
	cF = c
	cG = B
	cH = ab
	cI = B
	cJ = B
	cK = 913
	cL = B
	cM = B
	cN = B
	cO = B
	cP = B
	cQ = B
	cR = B
	cS = B
	goto C
cR:
	pz = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[585])))
	pA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iz = *(*int32)(unsafe.Add(a, uint32(pA)+72))
	if iz == 0 {
		goto cV
	}
	pB = m.T0[iz].(func(*base.Module, int32, int32) int32)(m, l0, iy)
	a = m.M
	ac = pB
cW:
	if ac != 0 {
		goto cX
	}
	v = l3
	w = 914
	x = 0
	goto c
cS:
	pw = m.Env.PyObject_GetAttr(m, ab, ik)
	a = m.M
	N = pw
	goto cT
cU:
	im = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < im {
		goto a0
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = in
	if in != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
a0:
	px = *(*int32)(unsafe.Add(a, uint32(N)+4))
	py = m.G27
	if px == py {
		goto cY
	}
	cb = N
	is = c + 52
	eT = 0
	it = -2147483648
cZ:
	iu = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = iu
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = eT
	iv = Fn10758(m, cb, is, it, iu)
	a = m.M
	Fn10740(m, eT)
	a = m.M
	iw = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < iw {
		goto a1
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = ix
	if ix != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
a1:
	if iv == 0 {
		goto av
	}
	ae = iv
	goto i
cY:
	eR = *(*int32)(unsafe.Add(a, uint32(N)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(N)+12))
	io = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < io {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = io + 1
c0:
	ip = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < ip {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(eR))) = ip + 1
c1:
	iq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < iq {
		goto a2
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ir
	if ir != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
a2:
	cb = eR
	is = c + 48
	eT = eS
	it = 1
	goto cZ
cV:
	pC = m.Env.PyObject_GetAttr(m, l0, iy)
	a = m.M
	ac = pC
	goto cW
cX:
	pD = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[597])))
	a2 = Fn10757(m, pE)
	a = m.M
	if a2 == 0 {
		f3 = 914
		f4 = 0
		f5 = ac
		goto G
	}
	iA = 0
	iB = Fn10956(m, ac, a2)
	a = m.M
	if !(iA <= iB) {
		ad = 0
		nn = l3
		no = a2
		np = ad
		nq = 914
		nr = ad
		ns = ad
		nt = ad
		nu = ad
		nv = ad
		nw = ad
		nx = ad
		ny = iA
		nz = ac
		goto an
	}
	iC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iC {
		goto a3
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = iD
	if iD != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a3:
	iE = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < iE {
		goto a4
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = iF
	if iF != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
a4:
	pF = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[589])))
	s = Fn10757(m, pG)
	a = m.M
	if iB == 0 {
		goto c2
	}
	if s == 0 {
		goto aw
	}
	pH = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[598])))
	pI = *(*int32)(unsafe.Add(a, uint32(s)+4))
	iH = *(*int32)(unsafe.Add(a, uint32(pI)+72))
	if iH == 0 {
		goto c3
	}
	pJ = m.T0[iH].(func(*base.Module, int32, int32) int32)(m, s, iG)
	a = m.M
	O = pJ
c4:
	if O != 0 {
		goto c5
	}
	P = 0
	fE = l3
	fF = s
	fG = P
	fH = P
	fI = 915
	fJ = P
	fK = P
	fL = P
	fM = P
	fN = P
	fO = P
	fP = P
	goto I
c2:
	if s == 0 {
		goto ax
	}
	pN = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[599])))
	pO = *(*int32)(unsafe.Add(a, uint32(s)+4))
	iV = *(*int32)(unsafe.Add(a, uint32(pO)+72))
	if iV == 0 {
		goto c6
	}
	pP = m.T0[iV].(func(*base.Module, int32, int32) int32)(m, s, iU)
	a = m.M
	Q = pP
c7:
	if Q != 0 {
		goto c8
	}
	f3 = 917
	f4 = 0
	f5 = s
	goto G
c3:
	pK = m.Env.PyObject_GetAttr(m, s, iG)
	a = m.M
	O = pK
	goto c4
c5:
	iI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < iI {
		goto a5
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = iJ
	if iJ != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a5:
	pL = *(*int32)(unsafe.Add(a, uint32(O)+4))
	pM = m.G27
	if pL == pM {
		goto c9
	}
	cc = O
	iO = c + 52
	eW = 0
	iP = -2147483648
da:
	iQ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = iQ
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = eW
	iR = Fn10758(m, cc, iO, iP, iQ)
	a = m.M
	Fn10740(m, eW)
	a = m.M
	iS = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < iS {
		goto a6
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = iT
	if iT != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
a6:
	if iR == 0 {
		goto aw
	}
	ae = iR
	goto i
c9:
	eU = *(*int32)(unsafe.Add(a, uint32(O)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(O)+12))
	iK = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < iK {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(eV))) = iK + 1
db:
	iL = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < iL {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(eU))) = iL + 1
dc:
	iM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < iM {
		goto a7
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = iN
	if iN != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a7:
	cc = eU
	iO = c + 48
	eW = eV
	iP = 1
	goto da
c6:
	pQ = m.Env.PyObject_GetAttr(m, s, iU)
	a = m.M
	Q = pQ
	goto c7
c8:
	iW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < iW {
		goto a8
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = iX
	if iX != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a8:
	pR = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	pS = m.G27
	if pR == pS {
		goto dd
	}
	cd = Q
	i2 = c + 52
	eZ = 0
	i3 = -2147483648
de:
	i4 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = i4
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = eZ
	i5 = Fn10758(m, cd, i2, i3, i4)
	a = m.M
	Fn10740(m, eZ)
	a = m.M
	i6 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < i6 {
		goto a9
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = i7
	if i7 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
a9:
	if i5 == 0 {
		goto ax
	}
	ae = i5
	goto i
dd:
	eX = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	eY = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	iY = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < iY {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(eY))) = iY + 1
df:
	iZ = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < iZ {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(eX))) = iZ + 1
dg:
	i0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < i0 {
		goto ba
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = i1
	if i1 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ba:
	cd = eX
	i2 = c + 48
	eZ = eY
	i3 = 1
	goto de
co:
	ja = m.Env.PyErr_Occurred(m)
	a = m.M
	if ja == 0 {
		goto dh
	}
	pV = m.G13
	pW = *(*int32)(unsafe.Add(a, uint32(pV)))
	pX = m.Env.PyErr_GivenExceptionMatches(m, ja, pW)
	a = m.M
	if pX == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dh:
	jb = Fn10774(m, e0)
	a = m.M
	if jb == 0 {
		goto Q
	}
	R = jb
	goto aK
cp:
	e1 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	jc = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < jc {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(e2))) = jc + 1
di:
	jd = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < jd {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(e1))) = jd + 1
dj:
	je = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < je {
		goto bb
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = jf
	if jf != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bb:
	cf = e1
	a3 = e2
	jg = c + 48
	jh = 3
	goto cq
cr:
	jn = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < jn {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = jn + 1
dk:
	*(*int32)(unsafe.Add(a, uint32(dh)+20)) = e3
	*(*int32)(unsafe.Add(a, uint32(dh)+16)) = l1
	af = 0
	c4 = l3
	c5 = c
	c6 = dh
	c7 = ae
	c8 = af
	c9 = af
	da = af
	db = af
	dc = af
	dd = af
	de = af
	df = af
	goto z
cc:
	e4 = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if e4 == 0 {
		v = l3
		w = 920
		x = dg
		goto c
	}
	jq = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < jq {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = jq + 1
dl:
	*(*int32)(unsafe.Add(a, uint32(e4)+16)) = l3
	p2 = *(*int32)(unsafe.Add(a, uint32(l3)))
	jr = e4
	e5 = p2
	goto ce
cf:
	e = m.Env.PyList_New(m, int32(0))
	a = m.M
	if e == 0 {
		v = i
		w = 922
		x = b
		goto c
	}
	p3 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[600])))
	jt = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < jt {
		di = e6
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(e6))) = jt + 1
	p4 = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[600])))
	di = p5
dm:
	ju = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p6 = m.G28
	if ju == p6 {
		goto dn
	}
	p7 = m.G29
	if ju != p7 {
		goto do
	}
dn:
	jv = 0
	jw = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < jw {
		n = l1
		e7 = jv
		dk = jv
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = jw + 1
	jx = 0
	n = l1
	e7 = jx
	dk = jx
	goto L
do:
	dj = m.Env.PyObject_GetIter(m, l1)
	a = m.M
	if dj == 0 {
		S = 0
		bM = i
		bN = c
		bO = S
		bP = di
		bQ = b
		bR = S
		bS = 923
		bT = S
		bU = S
		bV = S
		bW = S
		bX = S
		bY = S
		bZ = e
		b0 = S
		goto g
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	jy = *(*int32)(unsafe.Add(a, uint32(p8)+112))
	if jy != 0 {
		n = dj
		e7 = -1
		dk = jy
		goto L
	}
	aC = 0
	dW = dj
	dX = di
	dY = 923
	dZ = aC
	d0 = aC
	d1 = aC
	d2 = aC
	d3 = aC
	d4 = aC
	d5 = aC
	goto m
bc:
	dI = i
	dJ = mO
	dK = n
	dL = y
	dM = b
	dN = mP
	dO = mQ
	dP = mR
	dQ = mS
	dR = mT
	dS = F
	dT = u
	dU = d
	dV = e
	goto K
U:
	mO = q
	mP = fC
	mQ = fD
	mR = 0
	mS = f
	mT = g
	goto bc
dp:
	mJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < mJ {
		goto bd
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = mK
	if mK != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bd:
	rS = Fn10910(m)
	a = m.M
	if rS != 0 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = mI
	mL = m.G1
	if aN != 0 {
		goto dr
	}
	mM = 27185
ds:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = mL + mM
	rT = m.G17
	rU = *(*int32)(unsafe.Add(a, uint32(rT)))
	rV = m.Env.PyErr_Format(m, rU, mL+52540, c+32)
	a = m.M
dq:
	mN = 0
	bh = i
	bi = mN
	bj = n
	bk = y
	bl = b
	bm = dD
	bn = mN
	bo = f
	bp = g
	bq = F
	br = u
	bs = d
	bt = e
	bu = 0
	bv = aN
	goto f
be:
	ft = 0
	bh = i
	bi = ft
	bj = n
	bk = d
	bl = b
	bm = lK
	bn = ft
	bo = f
	bp = g
	bq = j
	br = lL
	bs = lM
	bt = e
	bu = lN
	bv = ft
	goto f
n:
	jH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jH {
		goto bf
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jI
	if jI != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bf:
	jJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jJ {
		goto bg
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jK
	if jK != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bg:
	qf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if qf == 0 {
		goto dt
	}
	dl = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if dl != 0 {
		goto du
	}
	o = 932
	p = 0
b:
	ly = m.G1
	Fn10771(m, ly+64903, o, ly+2309)
	a = m.M
	ao = i
	ap = c
	aq = 0
	ar = b
	as = p
	at = f
	au = g
	av = j
	aw = k
	ax = l
	ay = e
	goto e
b1:
	jF = m.T0[dk].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if jF != 0 {
		dB = U
		u = jF
		goto b3
	}
	jG = m.Env.PyErr_Occurred(m)
	a = m.M
	if jG == 0 {
		goto n
	}
	qc = m.G18
	qd = *(*int32)(unsafe.Add(a, uint32(qc)))
	qe = Fn10795(m, jG, qd)
	a = m.M
	if qe != 0 {
		goto dv
	}
	lK = 923
	lL = k
	lM = l
	lN = 0
	goto be
az:
	*(*int32)(unsafe.Add(a, uint32(fa))) = jE + 1
	fb = fa
	goto aA
b2:
	if jB <= U {
		goto n
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(n+16+U<<2)))
	jD = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < jD {
		fb = e9
		goto aA
	}
	jE = jD
	fa = e9
	goto az
dv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
dt:
	jN = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < jN {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = jN + 1
dw:
	qg = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[585])))
	qh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jP = *(*int32)(unsafe.Add(a, uint32(qh)+72))
	if jP == 0 {
		goto dx
	}
	qi = m.T0[jP].(func(*base.Module, int32, int32) int32)(m, l0, jO)
	a = m.M
	ag = qi
dy:
	if ag != 0 {
		goto dz
	}
	o = 936
	p = b
	goto b
du:
	jL = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < jL {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = jL + 1
dA:
	*(*int32)(unsafe.Add(a, uint32(dl)+16)) = l1
	jM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < jM {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = jM + 1
dB:
	*(*int32)(unsafe.Add(a, uint32(dl)+20)) = e
	ao = i
	ap = c
	aq = dl
	ar = b
	as = 0
	at = f
	au = g
	av = j
	aw = k
	ax = l
	ay = e
	goto e
dx:
	qj = m.Env.PyObject_GetAttr(m, l0, jO)
	a = m.M
	ag = qj
	goto dy
dz:
	jQ = m.G1
	qk = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[583])))
	fc = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[595])))
	ql = *(*int32)(unsafe.Add(a, uint32(fc)+12))
	ch = m.Env.X_PyDict_GetItem_KnownHash(m, qk, fc, ql)
	a = m.M
	if ch == 0 {
		goto dC
	}
	jR = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < jR {
		aK = ch
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = jR + 1
	aK = ch
bh:
	jU = 0
	jV = Fn10956(m, ag, aK)
	a = m.M
	if jU <= jV {
		goto dD
	}
	dx = aK
	dy = ag
	dz = 936
	dA = jU
V:
	dW = dx
	dX = dy
	dY = dz
	dZ = b
	d0 = f
	d1 = g
	d2 = j
	d3 = k
	d4 = l
	d5 = dA
	goto m
W:
	lx = 0
	cE = i
	cF = c
	cG = lx
	cH = fp
	cI = b
	cJ = lx
	cK = fq
	cL = b
	cM = f
	cN = g
	cO = j
	cP = k
	cQ = l
	cR = e
	cS = fr
	goto C
bi:
	fp = ag
	fq = 936
	fr = 0
	goto W
dC:
	jS = m.Env.PyErr_Occurred(m)
	a = m.M
	if jS == 0 {
		goto dE
	}
	qm = m.G13
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	qo = m.Env.PyErr_GivenExceptionMatches(m, jS, qn)
	a = m.M
	if qo == 0 {
		goto bi
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dE:
	jT = Fn10774(m, fc)
	a = m.M
	if jT == 0 {
		goto bi
	}
	aK = jT
	goto bh
bj:
	nb = i
	nc = lv
	nd = b
	ne = lw
	nf = b
	ng = f
	nh = g
	ni = j
	nj = k
	nk = l
	nl = e
	nm = 0
	goto ao
dD:
	jW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < jW {
		goto bk
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = jX
	if jX != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bk:
	jY = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < jY {
		goto bl
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = jZ
	if jZ != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bl:
	if jV == 0 {
		goto dF
	}
	dm = m.Env.PySet_New(m, b)
	a = m.M
	if dm != 0 {
		goto dG
	}
	o = 937
	p = b
	goto b
X:
	fE = i
	fF = fm
	fG = fn
	fH = b
	fI = fo
	fJ = b
	fK = f
	fL = g
	fM = j
	fN = k
	fO = l
	fP = e
	goto I
a:
	dw = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if dw != 0 {
		goto dH
	}
	o = 953
	p = h
	goto b
d:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	h = al
	goto a
dF:
	qp = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[585])))
	qq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j3 = *(*int32)(unsafe.Add(a, uint32(qq)+72))
	if j3 == 0 {
		goto dI
	}
	qr = m.T0[j3].(func(*base.Module, int32, int32) int32)(m, l0, j2)
	a = m.M
	ah = qr
dJ:
	if ah != 0 {
		goto dK
	}
	o = 938
	p = b
	goto b
dG:
	j0 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j0 {
		h = dm
		goto a
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j1
	if j1 == 0 {
		al = dm
		goto d
	}
	h = dm
	goto a
dI:
	qs = m.Env.PyObject_GetAttr(m, l0, j2)
	a = m.M
	ah = qs
	goto dJ
dK:
	j4 = 938
	qt = m.G1
	qu = *(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[597])))
	a4 = Fn10757(m, qu)
	a = m.M
	if a4 == 0 {
		lv = ah
		lw = j4
		goto bj
	}
	j5 = 0
	j6 = Fn10956(m, ah, a4)
	a = m.M
	if j6 < j5 {
		dx = ah
		dy = a4
		dz = j4
		dA = j5
		goto V
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < j7 {
		goto bm
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = j8
	if j8 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bm:
	j9 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < j9 {
		goto bn
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ka
	if ka != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bn:
	if j6 == 0 {
		goto dL
	}
	qv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qw = m.G40
	if qv != qw {
		goto dM
	}
	kb = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < kb {
		h = b
		goto a
	}
	kc = kb + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = kc
	fd = kc
	dn = b
dN:
	if 1073741823 < fd {
		h = dn
		goto a
	}
	ke = fd + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ke
	if ke == 0 {
		al = dn
		goto d
	}
	h = dn
	goto a
dL:
	qy = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[585])))
	qz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kg = *(*int32)(unsafe.Add(a, uint32(qz)+72))
	if kg == 0 {
		goto dO
	}
	qA = m.T0[kg].(func(*base.Module, int32, int32) int32)(m, l0, kf)
	a = m.M
	ai = qA
dP:
	if ai != 0 {
		goto dQ
	}
	o = 940
	p = b
	goto b
dM:
	kd = m.Env.PyFrozenSet_New(m, b)
	a = m.M
	if kd == 0 {
		o = 939
		p = b
		goto b
	}
	qx = *(*int32)(unsafe.Add(a, uint32(b)))
	fd = qx
	dn = kd
	goto dN
dO:
	qB = m.Env.PyObject_GetAttr(m, l0, kf)
	a = m.M
	ai = qB
	goto dP
dQ:
	qC = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[593])))
	a5 = Fn10757(m, qD)
	a = m.M
	if a5 == 0 {
		fp = ai
		fq = 940
		fr = 0
		goto W
	}
	kh = 0
	ki = Fn10956(m, ai, a5)
	a = m.M
	if !(kh <= ki) {
		dx = a5
		dy = ai
		dz = 940
		dA = kh
		goto V
	}
	kj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < kj {
		goto bo
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = kk
	if kk != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bo:
	kl = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < kl {
		goto bp
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = km
	if km != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bp:
	if ki == 0 {
		goto dR
	}
	do = m.Env.PyList_AsTuple(m, b)
	a = m.M
	if do != 0 {
		goto dS
	}
	o = 941
	p = b
	goto b
dR:
	qE = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(qE)+uint32(_consts[585])))
	qF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kq = *(*int32)(unsafe.Add(a, uint32(qF)+72))
	if kq == 0 {
		goto dT
	}
	qG = m.T0[kq].(func(*base.Module, int32, int32) int32)(m, l0, kp)
	a = m.M
	aj = qG
dU:
	if aj != 0 {
		goto dV
	}
	o = 942
	p = b
	goto b
dS:
	kn = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < kn {
		h = do
		goto a
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ko
	if ko == 0 {
		al = do
		goto d
	}
	h = do
	goto a
dT:
	qH = m.Env.PyObject_GetAttr(m, l0, kp)
	a = m.M
	aj = qH
	goto dU
dV:
	kr = 942
	qI = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[601])))
	a6 = Fn10757(m, qJ)
	a = m.M
	if a6 == 0 {
		lv = aj
		lw = kr
		goto bj
	}
	ks = 0
	kt = Fn10956(m, aj, a6)
	a = m.M
	if kt < ks {
		dx = aj
		dy = a6
		dz = kr
		dA = ks
		goto V
	}
	ku = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ku {
		goto bq
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = kv
	if kv != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bq:
	kw = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < kw {
		goto br
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = kx
	if kx != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
br:
	if kt == 0 {
		goto dW
	}
	qK = m.G1
	qL = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[602])))
	V = Fn10757(m, qL)
	a = m.M
	if V != 0 {
		goto dX
	}
	o = 943
	p = b
	goto b
dW:
	qS = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[585])))
	qT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kR = *(*int32)(unsafe.Add(a, uint32(qT)+72))
	if kR == 0 {
		goto dY
	}
	qU = m.T0[kR].(func(*base.Module, int32, int32) int32)(m, l0, kQ)
	a = m.M
	ak = qU
dZ:
	if ak != 0 {
		goto d0
	}
	o = 944
	p = b
	goto b
dX:
	qM = m.G1
	qN = *(*int32)(unsafe.Add(a, uint32(qM)+uint32(_consts[603])))
	qO = m.G5
	a7 = Fn10955(m, l1, qN, qO)
	a = m.M
	if a7 == 0 {
		fm = V
		fn = 0
		fo = 943
		goto X
	}
	qP = *(*int32)(unsafe.Add(a, uint32(V)+4))
	qQ = m.G27
	if qP == qQ {
		goto d1
	}
	a8 = V
	kC = -2147483647
	dp = 0
	kD = jA
d2:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = a7
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dp
	qR = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[604])))
	if aL == 0 {
		kL = a8
		kM = dp
		kN = a7
		goto d3
	}
	kE = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < kE {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = kE + 1
d4:
	dq = m.Env.PyObject_Vectorcall(m, a8, kD, kC, aL)
	a = m.M
	Fn10740(m, dp)
	a = m.M
	kF = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < kF {
		goto bs
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = kG
	if kG != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bs:
	kH = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < kH {
		goto bt
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = kI
	if kI != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bt:
	kJ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < kJ {
		goto bu
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = kK
	if kK != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bu:
	if dq != 0 {
		goto d5
	}
	fg = 0
	kL = fg
	kM = fg
	kN = fg
d3:
	dI = i
	dJ = kL
	dK = kM
	dL = 0
	dM = b
	dN = kN
	dO = 943
	dP = b
	dQ = f
	dR = g
	dS = j
	dT = k
	dU = l
	dV = e
	goto K
d1:
	fe = *(*int32)(unsafe.Add(a, uint32(V)+8))
	ff = *(*int32)(unsafe.Add(a, uint32(V)+12))
	ky = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < ky {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(ff))) = ky + 1
d6:
	kz = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < kz {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(fe))) = kz + 1
d7:
	kA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < kA {
		goto bv
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = kB
	if kB != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bv:
	a8 = fe
	kC = 2
	dp = ff
	kD = c + 48
	goto d2
d5:
	kO = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < kO {
		h = dq
		goto a
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = kP
	if kP == 0 {
		al = dq
		goto d
	}
	h = dq
	goto a
dY:
	qV = m.Env.PyObject_GetAttr(m, l0, kQ)
	a = m.M
	ak = qV
	goto dZ
d0:
	qW = m.G1
	qX = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[605])))
	a9 = Fn10757(m, qX)
	a = m.M
	if a9 == 0 {
		fp = ak
		fq = 944
		fr = 0
		goto W
	}
	kS = 0
	kT = Fn10956(m, ak, a9)
	a = m.M
	if !(kS <= kT) {
		fQ = i
		fR = a9
		fS = kS
		fT = ak
		fU = b
		fV = 944
		fW = b
		fX = f
		fY = g
		fZ = j
		f0 = k
		f1 = l
		f2 = e
		goto H
	}
	kU = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < kU {
		goto bw
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = kV
	if kV != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bw:
	kW = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < kW {
		goto bx
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = kX
	if kX != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bx:
	if kT == 0 {
		h = b
		goto a
	}
	fh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	qY = int32(*(*uint8)(unsafe.Add(a, uint32(fh)+87)))
	if qY&4 == 0 {
		goto d8
	}
	dr = m.Env.PyList_AsTuple(m, b)
	a = m.M
	if dr != 0 {
		goto d9
	}
	o = 946
	p = b
	goto b
d8:
	qZ = m.G53
	if fh == qZ {
		goto ea
	}
	q0 = m.G53
	q1 = m.Env.PyType_IsSubtype(m, fh, q0)
	a = m.M
	if q1 == 0 {
		goto eb
	}
ea:
	ds = m.Env.PySet_New(m, b)
	a = m.M
	if ds != 0 {
		goto ec
	}
	o = 948
	p = b
	goto b
d9:
	kY = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < kY {
		h = dr
		goto a
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = kZ
	if kZ == 0 {
		al = dr
		goto d
	}
	h = dr
	goto a
eb:
	q2 = m.G1
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[606])))
	ba = Fn10757(m, q3)
	a = m.M
	if ba != 0 {
		goto ed
	}
	o = 949
	p = b
	goto b
ec:
	k0 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k0 {
		h = ds
		goto a
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k1
	if k1 == 0 {
		al = ds
		goto d
	}
	h = ds
	goto a
ed:
	k2 = 0
	k3 = m.Env.PyObject_IsInstance(m, l1, ba)
	a = m.M
	if k3 == -1 {
		fm = ba
		fn = k2
		fo = 949
		goto X
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < k4 {
		goto by
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = k5
	if k5 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
by:
	if k3 == 0 {
		goto ee
	}
	dt = m.Env.PyObject_GetIter(m, b)
	a = m.M
	if dt != 0 {
		goto ef
	}
	o = 950
	p = b
	goto b
ee:
	q4 = m.G1
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)+uint32(_consts[602])))
	bb = Fn10757(m, q5)
	a = m.M
	if bb != 0 {
		goto eg
	}
	o = 951
	p = b
	goto b
ef:
	k6 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k6 {
		h = dt
		goto a
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k7
	if k7 == 0 {
		al = dt
		goto d
	}
	h = dt
	goto a
eg:
	k8 = m.Env.PyObject_IsInstance(m, l1, bb)
	a = m.M
	if k8 == -1 {
		fm = bb
		fn = k2
		fo = 951
		goto X
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < k9 {
		goto bz
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = la
	if la != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bz:
	if k8 == 0 {
		h = b
		goto a
	}
	q6 = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[602])))
	W = Fn10757(m, q7)
	a = m.M
	if W == 0 {
		o = 952
		p = b
		goto b
	}
	q8 = m.G1
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)+uint32(_consts[603])))
	ra = m.G5
	bc = Fn10955(m, l1, q9, ra)
	a = m.M
	if bc == 0 {
		ci = 0
		co = i
		cp = ci
		cq = ci
		cr = ci
		cs = b
		ct = ci
		cu = 952
		cv = b
		cw = f
		cx = g
		cy = j
		cz = k
		cA = l
		cB = e
		cC = ci
		cD = W
		goto D
	}
	rb = *(*int32)(unsafe.Add(a, uint32(W)+4))
	rc = m.G27
	if rb == rc {
		goto eh
	}
	lf = -2147483647
	du = 0
	bd = W
	lg = jA
ei:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bc
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = du
	rd = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[604])))
	if aM == 0 {
		lo = du
		lp = bc
		lq = bd
		goto ej
	}
	lh = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < lh {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = lh + 1
ek:
	dv = m.Env.PyObject_Vectorcall(m, bd, lg, lf, aM)
	a = m.M
	Fn10740(m, du)
	a = m.M
	li = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < li {
		goto bA
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = lj
	if lj != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bA:
	lk = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < lk {
		goto bB
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ll
	if ll != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bB:
	lm = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < lm {
		goto bC
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ln
	if ln != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bC:
	if dv != 0 {
		goto el
	}
	fk = 0
	lo = fk
	lp = fk
	lq = fk
ej:
	fl = 0
	gn = i
	gp = fl
	gq = fl
	gr = lo
	gs = b
	gt = lp
	gu = 952
	gv = b
	gw = f
	gx = g
	gy = j
	gz = k
	gA = l
	gB = e
	gC = fl
	gD = lq
	goto ak
eh:
	fi = *(*int32)(unsafe.Add(a, uint32(W)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(W)+12))
	lb = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < lb {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(fj))) = lb + 1
em:
	lc = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < lc {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(fi))) = lc + 1
en:
	ld = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ld {
		goto bD
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = le
	if le != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bD:
	lf = 2
	du = fj
	bd = fi
	lg = c + 48
	goto ei
el:
	lr = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < lr {
		h = dv
		goto a
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ls
	if ls != 0 {
		h = dv
		goto a
	}
	al = dv
	goto d
dH:
	lt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < lt {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = lt + 1
eo:
	*(*int32)(unsafe.Add(a, uint32(dw)+16)) = h
	re = m.G5
	lu = *(*int32)(unsafe.Add(a, uint32(re)))
	if 1073741823 < lu {
		goto ep
	}
	rf = m.G5
	*(*int32)(unsafe.Add(a, uint32(rf))) = lu + 1
ep:
	rg = m.G5
	*(*int32)(unsafe.Add(a, uint32(dw)+20)) = rg
	ep = i
	eq = c
	er = dw
	es = b
	et = h
	eu = f
	ev = g
	ew = j
	ex = k
	ey = l
	ez = e
	goto bX
j:
	if bf != 0 {
		y = bf
		goto aB
	}
	lK = 923
	lL = u
	lM = d
	lN = 0
	goto be
eq:
	lI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if lG != 0 {
		goto er
	}
	lJ = lI
es:
	rr = m.Env.PyLong_FromLong(m, lJ+1)
	a = m.M
	bf = rr
	goto j
b5:
	ro = m.G25
	if lE != ro {
		goto et
	}
	rY = *(*float64)(unsafe.Add(a, uint32(d)+8))
	rp = m.Env.PyFloat_FromDouble(m, base.F64_add(rY, float64(1)))
	a = m.M
	bf = rp
	goto j
b6:
	lG = fs & 2
	lH = int32(uint32(fs) >> 3)
	if lH == 1 {
		goto eq
	}
	if lH != 2 {
		goto eu
	}
	rW = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	rX = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	oo = rW<<30 | rX
	if lG != 0 {
		goto ev
	}
	op = oo
ew:
	rj = m.Env.PyLong_FromLongLong(m, op+1)
	a = m.M
	bf = rj
	goto j
eu:
	rk = m.G24
	rl = *(*int32)(unsafe.Add(a, uint32(rk)+48))
	rm = *(*int32)(unsafe.Add(a, uint32(rl)))
	rn = m.T0[rm].(func(*base.Module, int32, int32) int32)(m, d, be)
	a = m.M
	bf = rn
	goto j
ev:
	op = 0 - oo
	goto ew
et:
	rq = m.Env.PyNumber_Add(m, d, be)
	a = m.M
	bf = rq
	goto j
er:
	lJ = 0 - lI
	goto es
b7:
	lS = 0
	ru = m.Env.PyList_Append(m, C, d)
	a = m.M
	if lS <= ru {
		goto b9
	}
	lT = 0
	bh = i
	bi = C
	bj = n
	bk = y
	bl = b
	bm = lQ
	bn = lS
	bo = f
	bp = g
	bq = j
	br = u
	bs = d
	bt = e
	bu = lT
	bv = lT
	goto f
cb:
	l6 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	rx = m.G29
	if l6 == rx {
		goto ex
	}
	ry = m.G28
	if l6 != ry {
		goto ey
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if l7 != 2 {
		cj = l7
		goto bE
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(l8)))
	l9 = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < l9 {
		ma = l8
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = l9 + 1
	rz = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ma = rz
ez:
	fv = *(*int32)(unsafe.Add(a, uint32(ma)+4))
	mb = *(*int32)(unsafe.Add(a, uint32(fv)))
	if mb <= 1073741823 {
		fy = fv
		mi = mb
		mj = dE
		goto bF
	}
	ck = fv
	cl = dE
bG:
	mk = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < mk {
		r = ck
		A = cl
		goto p
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ml
	if ml == 0 {
		mt = q
		mu = ck
		mv = cl
		goto bH
	}
	r = ck
	A = cl
p:
	if g == 0 {
		goto Y
	}
	mw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < mw {
		goto Y
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = mx
	if mx != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	if f == 0 {
		goto Z
	}
	my = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < my {
		goto Z
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = mz
	if mz != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Z:
	rK = m.G22
	if r == rK {
		goto bI
	}
	rL = m.G21
	if r == rL {
		goto bI
	}
	rM = m.G5
	if r != rM {
		goto eA
	}
bI:
	rN = m.G22
	mC = base.B2i32(r == rN)
eB:
	if mC == 0 {
		goto eC
	}
	mD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if mD <= dG {
		goto bJ
	}
	if dG <= mD>>1 {
		goto bJ
	}
	mE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < mE {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = mE + 1
eD:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dG + 1
	rO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(rO+dG<<2))) = r
eE:
	aD = y
	aE = dB
	aF = r
	aG = A
	aH = F
	aI = u
	aJ = d
	d = aD
	U = aE
	f = aF
	g = aG
	j = aH
	k = aI
	l = aJ
	goto M
bK:
	goto dp
bH:
	m.Env.X_Py_Dealloc(m, mt)
	a = m.M
	r = mu
	A = mv
	goto p
ey:
	z = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if z != 0 {
		goto eF
	}
	mm = 0
	bh = i
	bi = q
	bj = n
	bk = y
	bl = b
	bm = dD
	bn = mm
	bo = f
	bp = g
	bq = F
	br = u
	bs = d
	bt = e
	bu = dC
	bv = mm
	goto f
bF:
	*(*int32)(unsafe.Add(a, uint32(fy))) = mi + 1
	ck = fy
	cl = mj
	goto bG
eG:
	dF = *(*int32)(unsafe.Add(a, uint32(q)+16))
	mg = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < mg {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = mg + 1
eH:
	fx = *(*int32)(unsafe.Add(a, uint32(q)+20))
	mh = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741824 <= mh {
		ck = fx
		cl = dF
		goto bG
	}
	fy = fx
	mi = mh
	mj = dF
	goto bF
bE:
	if cj < 3 {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 2
	rA = m.G1
	rB = m.G17
	rC = *(*int32)(unsafe.Add(a, uint32(rB)))
	rD = m.Env.PyErr_Format(m, rC, rA+122329, c)
	a = m.M
	fC = 0
	fD = 925
	goto U
ex:
	mc = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if mc == 2 {
		goto eG
	}
	cj = mc
	goto bE
eI:
	fw = 0
	md = 925
	if cj < fw {
		fC = fw
		fD = md
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cj
	me = m.G1
	if cj == 1 {
		goto eJ
	}
	mf = 27185
eK:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = me + mf
	rE = m.G17
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	rG = m.Env.PyErr_Format(m, rF, me+52540, c+16)
	a = m.M
	fC = fw
	fD = md
	goto U
eJ:
	mf = 122704
	goto eK
eF:
	mn = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < mn {
		goto bL
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = mo
	if mo != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bL:
	rH = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(rH)+112))
	aN = m.T0[fz].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if aN == 0 {
		mI = 0
		goto bK
	}
	cm = m.T0[fz].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if cm == 0 {
		mI = 1
		goto bK
	}
	mp = 0
	rI = m.T0[fz].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	rJ = Fn10908(m, rI)
	a = m.M
	if !(mp <= rJ) {
		mq = 0
		f7 = i
		f8 = mq
		cn = n
		f9 = y
		ga = b
		gb = cm
		gc = dD
		gd = mq
		ge = f
		gf = g
		gg = F
		gh = u
		gi = d
		gj = e
		gk = mp
		gl = aN
		gm = z
		goto E
	}
	mr = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < mr {
		r = cm
		A = aN
		goto p
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ms
	if ms != 0 {
		r = cm
		A = aN
		goto p
	}
	mt = z
	mu = cm
	mv = aN
	goto bH
aa:
	mH = 0
	mO = mH
	mP = fA
	mQ = fB
	mR = mH
	mS = r
	mT = A
	goto bc
eA:
	mA = 0
	mB = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if mA <= mB {
		mC = mB
		goto eB
	}
	fA = mA
	fB = 926
	goto aa
eC:
	mF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if mF <= dH {
		goto bM
	}
	if dH <= mF>>1 {
		goto bM
	}
	mG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < mG {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = mG + 1
eL:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dH + 1
	rQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(rQ+dH<<2))) = A
	goto eE
bJ:
	rP = m.Env.PyList_Append(m, e, r)
	a = m.M
	if rP != -1 {
		aD = y
		aE = dB
		aF = r
		aG = A
		aH = F
		aI = u
		aJ = d
		d = aD
		U = aE
		f = aF
		g = aG
		j = aH
		k = aI
		l = aJ
		goto M
	}
	fA = 0
	fB = 927
	goto aa
bM:
	rR = m.Env.PyList_Append(m, b, A)
	a = m.M
	if rR != -1 {
		aD = y
		aE = dB
		aF = r
		aG = A
		aH = F
		aI = u
		aJ = d
		d = aD
		U = aE
		f = aF
		g = aG
		j = aH
		k = aI
		l = aJ
		goto M
	}
	fA = 0
	fB = 929
	goto aa
dr:
	mM = 122704
	goto ds
}
func Fn10982(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d9, lb, b, cs, bo, ea, ct, eb, cu, ec, cv, ed, cw, ee, cx, ef int32
	var cy, lc, ld, cz, eg, cA, eh, cB, ei, cC, ej, cD, ek, bp, le, lf int32
	var lg, cE, lh, li, el, cF, em, cG, lj, en, eo, cH, aE, aF, lk, ll int32
	var lm, ln, ep, bq, br, bs, g, c, cI, lo, eq, lp, er, lq, lr, C int32
	var es, ls, lt, lu, lv, D, et, eu, ev, ew, ex, lw, ey, lx, ez, ly int32
	var lz, an, eA, eB, lA, eC, lB, lC, eD, cJ, eE, eF, bt, d, lD, eG int32
	var lE, eH, lF, lG, V, ae, lH, eI, lI, eJ, lJ, lK, E, eK, eL, lL int32
	var lM, lN, lO, eM, eN, eO, eP, eQ, aU, eR, eS, lP, cK, lQ, bu, eT int32
	var eU, lR, lS, lT, eV, eW, eX, lU, eY, lV, eZ, lW, lX, ao, e0, aV int32
	var lY, lZ, cL, e1, e2, e3, e4, w, e5, l4, cM, l5, aW, e6, e7, l6 int32
	var l7, l8, e8, N, l9, e9, ma, fa, mb, mc, aG, cN, md, me, cO, cP int32
	var fb, fc, fd, fe, ff, aH, fg, aX, fh, aY, fi, fj, fk, fl, fm, fn int32
	var ap, mf, mg, mh, bv, bw, fo, fp, fq, fr, fs, aI, aZ, ft, fu, O int32
	var fv, fw, fx, fy, fz, fA, cQ, mi, mj, mk, ml, fB, fC, fD, fE, fF int32
	var a0, mm, fG, mn, fH, mo, mp, s, bx, by, fI, mq, mr, fJ, fK, fL int32
	var bz, ms, fM, mt, cR, bA, bB, bC, fN, bD, af, a1, fO, fP, aq, ar int32
	var mu, mv, fQ, mw, cS, fR, cT, fS, fT, cU, cV, fU, cW, fV, mx, my int32
	var mz, cX, fW, fX, mA, fY, mB, fZ, mC, mD, x, bE, bF, f0, mE, mF int32
	var f1, f2, f3, bG, mG, f4, bH, mH, bI, cY, bJ, bK, f5, f, bL, a2 int32
	var cZ, t, W, X, F, mI, mJ, f6, mK, c0, f7, c1, f8, f9, c2, bM int32
	var c3, ga, mL, mM, mN, gb, gc, e, aJ, gd, ge, ag, mO, c4, as, mP int32
	var gf, c5, gg, c6, gh, mQ, P, u, v, mR, gi, mS, gj, mT, mU, ah int32
	var gk, gl, gm, gn, a3, gp, mV, gq, mW, mX, gr, gs, gt, bN, gu, gv int32
	var gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, c7, mY, aK, mZ int32
	var m0, m1, m2, c8, m3, G, m4, m5, Y, m6, gI, m7, gJ, m8, m9, aL int32
	var na, nb, c9, da, gK, gL, gM, gN, gO, a4, db, gP, a5, gQ, gR, gS int32
	var gT, nc, nd, dc, dd, gU, gV, gW, gX, de, gY, gZ, a6, Q, g0, g1 int32
	var g2, g3, g4, ne, nf, ng, nh, g5, g6, g7, g8, g9, ha, ni, at, hb int32
	var nj, nk, h, hc, hd, he, hf, hg, hh, hi, hj, df, dg, dh, di, hk int32
	var hl, nl, nm, hm, hn, bO, ho, nn, hp, dj, hq, hr, a7, no, np, nq int32
	var nr, dk, hs, ht, hu, ns, nt, nu, bP, hv, dl, hw, dm, hx, hy, a8 int32
	var a9, hz, hA, y, hB, hC, nv, dn, au, ba, hD, nw, nx, hE, hF, hG int32
	var hH, hI, z, R, ny, nz, nA, nB, hJ, hK, hL, hM, hN, nC, do, nD int32
	var nE, bQ, hO, nF, hP, nG, nH, dp, hQ, hR, dq, hS, hT, dr, hU, hV int32
	var hW, hX, hY, hZ, bR, h0, h1, h2, nI, h3, h4, nJ, nK, nL, ds, dt int32
	var h5, h6, h7, h8, h9, du, dv, dw, ia, ib, ic, id, ie, ig, dx, dy int32
	var dz, dA, dB, dC, dD, dE, bb, ih, ii, ij, ik, il, im, in, io, av int32
	var ip, iq, ir, nM, is, nN, it, nO, nP, aw, nQ, iu, nR, iv, nS, nT int32
	var aM, iw, ix, iy, iz, iA, bS, iB, nU, iC, nV, nW, dF, iD, iE, dG int32
	var iF, iG, ax, ai, aj, ak, nX, iH, nY, iI, nZ, n0, j, bT, bU, iJ int32
	var n1, n2, iK, iL, iM, bV, n3, iN, n4, bW, dH, bX, bY, iO, bZ, b0 int32
	var bc, Z, al, ay, aa, ab, n5, n6, iP, n7, dI, iQ, dJ, iR, iS, dK int32
	var dL, iT, iU, n8, n9, oa, iV, iW, bd, iX, iY, ac, iZ, i0, i1, i2 int32
	var ob, aN, oc, am, i3, od, oe, i, i4, i5, i6, i7, i8, of, og, i9 int32
	var ja, b1, jb, oh, jc, dM, jd, je, be, oi, oj, ok, ol, dN, jf, jg int32
	var jh, om, on, oo, bf, ji, dO, jj, bg, jk, jl, A, jm, jn, op, dP int32
	var aO, jo, jp, oq, or, jq, jr, js, jt, ju, S, jv, jw, jx, B, jy int32
	var jz, os, ot, ou, ov, jA, jB, jC, jD, b2, jE, ow, ox, b3, jF, oy int32
	var jG, oz, oA, dQ, jH, jI, dR, dS, bh, oB, jJ, jK, jL, jM, oC, jN int32
	var jO, oD, oE, oF, dT, dU, jP, jQ, jR, jS, jT, jU, dV, dW, b4, jV int32
	var jW, jX, jY, jZ, j0, j1, dX, dY, dZ, d0, d1, d2, b5, d3, d4, d5 int32
	var d6, d7, bi, j2, j3, j4, j5, j6, j7, j8, j9, ka, kb, T, U, d8 int32
	var kc, kd, ke, kf, kg, bj, b6, b7, bk, kh, ki, kj, kk, kl, km, kn int32
	var b8, k, H, I, J, K, L, l, n, o, p, q, b9, ko, kp, ca int32
	var kq, kr, cb, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD, kE int32
	var kF, kG, aP, aQ, aR, aS, aT, cc, cd, ce, cf, cg, kH, kI, az, aA int32
	var aB, aC, aD, kJ, kK, kL, kM, kN, kO, r, ad, ch, kP, kQ, ci, kR int32
	var kS, cj, kT, kU, ck, kV, kW, cl, kX, kY, bl, cm, oG, oH, oI, cn int32
	var kZ, k0, co, k1, k2, cp, k3, k4, cq, k5, k6, cr, k7, k8, k9, bm int32
	var bn int32
	var la, oJ, oK, oL int64
	_, _, _, _, _, _, _, _ = lg, nr, nu, nL, ol, oo, oF, oI
	d9 = 0
	lb = m.G0
	b = lb - 240
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d9
	la = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = la
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = la
	cs = m.G1
	oJ = *(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[607])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[608])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = oK
	oL = *(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[609])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = oL
	if l3 == d9 {
		goto ai
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bo < 0 {
		goto g
	}
	if bo == 0 {
		goto ai
	}
	ea = l1 + l2<<2
	switch l2 {
	case 0:
		goto bI
	case 1:
		goto aj
	case 2:
		goto ak
	case 3:
		goto al
	case 4:
		goto am
	case 5:
		goto bJ
	default:
	}
bK:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 5
	bp = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bp + 46791
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bp + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp + 27185
	le = m.G10
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	lg = m.Env.PyErr_Format(m, lf, bp+122245, b+96)
	a = m.M
h:
	co = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if co == 0 {
		goto r
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < k1 {
		goto r
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = k2
	if k2 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
r:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cp == 0 {
		goto s
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < k3 {
		goto s
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = k4
	if k4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
s:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if cq == 0 {
		goto t
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < k5 {
		goto t
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = k6
	if k6 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
t:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if cr == 0 {
		goto u
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < k7 {
		goto u
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = k8
	if k8 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
u:
	k9 = m.G1
	Fn10771(m, k9+46761, 1053, k9+2309)
	a = m.M
	bm = b
	bn = 0
i:
	m.G0 = bm + 240
	return bn
g:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if cn == 0 {
		goto h
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < kZ {
		goto h
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = k0
	if k0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(b+144))) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 5
	cm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cm + 46791
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cm + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cm + 27185
	oG = m.G10
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	oI = m.Env.PyErr_Format(m, oH, cm+122245, b+128)
	a = m.M
	goto g
bL:
	bl = aF + 2
	goto c
bM:
	bl = aF + 3
	goto c
j:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+176))
	br = *(*int32)(unsafe.Add(a, uint32(b)+172))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+168))
	g = *(*int32)(unsafe.Add(a, uint32(b)+164))
	c = *(*int32)(unsafe.Add(a, uint32(b)+160))
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cI
	lo = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[610])))
	lp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	er = *(*int32)(unsafe.Add(a, uint32(lp)+72))
	if er == cI {
		goto bN
	}
	lq = m.T0[er].(func(*base.Module, int32, int32) int32)(m, c, eq)
	a = m.M
	C = lq
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = C
	es = 1056
	if C != 0 {
		goto bP
	}
	b6 = es
	b7 = 0
v:
	bk = 0
	kh = bk
	ki = b6
	kj = b7
	kk = bk
	kl = bk
	km = bk
	kn = bk
bQ:
	b8 = 0
	k = kh
	H = b8
	I = b8
	J = b8
	K = b8
	L = ki
	l = kj
	n = kk
	o = kl
	p = km
	q = kn
a:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if b9 == 0 {
		goto w
	}
	ko = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < ko {
		goto w
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = kp
	if kp != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
w:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if ca == 0 {
		goto x
	}
	kq = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < kq {
		goto x
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = kr
	if kr != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
x:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if cb == 0 {
		goto y
	}
	ks = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ks {
		goto y
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = kt
	if kt != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
y:
	if k == 0 {
		goto z
	}
	ku = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ku {
		goto z
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = kv
	if kv != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	if q == 0 {
		goto A
	}
	kw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < kw {
		goto A
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = kx
	if kx != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	if p == 0 {
		goto B
	}
	ky = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ky {
		goto B
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = kz
	if kz != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
B:
	if o == 0 {
		goto C
	}
	kA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < kA {
		goto C
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = kB
	if kB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	if n == 0 {
		goto D
	}
	kC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < kC {
		goto D
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = kD
	if kD != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	if l == 0 {
		goto E
	}
	kE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < kE {
		goto E
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = kF
	if kF != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	kG = m.G1
	Fn10771(m, kG+46761, L, kG+2309)
	a = m.M
	aP = H
	aQ = I
	aR = J
	aS = K
	aT = 0
k:
	if aR == 0 {
		az = aP
		aA = b
		aB = aQ
		aC = aS
		aD = aT
		goto F
	}
	cc = aP
	cd = aQ
	ce = aR
	cf = aS
	cg = aT
bR:
	kH = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < kH {
		az = cc
		aA = b
		aB = cd
		aC = cf
		aD = cg
		goto F
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = kI
	if kI != 0 {
		az = cc
		aA = b
		aB = cd
		aC = cf
		aD = cg
		goto F
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
	az = cc
	aA = b
	aB = cd
	aC = cf
	aD = cg
F:
	if aB == 0 {
		goto G
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < kJ {
		goto G
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = kK
	if kK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
G:
	if aC == 0 {
		goto H
	}
	kL = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < kL {
		goto H
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = kM
	if kM != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
H:
	if az == 0 {
		r = aA
		ad = aD
		goto d
	}
	kN = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < kN {
		r = aA
		ad = aD
		goto d
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = kO
	if kO != 0 {
		r = aA
		ad = aD
		goto d
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	r = aA
	ad = aD
d:
	ch = *(*int32)(unsafe.Add(a, uint32(r)+160))
	if ch == 0 {
		goto I
	}
	kP = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < kP {
		goto I
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = kQ
	if kQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
I:
	ci = *(*int32)(unsafe.Add(a, uint32(r)+164))
	if ci == 0 {
		goto J
	}
	kR = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < kR {
		goto J
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = kS
	if kS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
J:
	cj = *(*int32)(unsafe.Add(a, uint32(r)+168))
	if cj == 0 {
		goto K
	}
	kT = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < kT {
		goto K
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = kU
	if kU != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
K:
	ck = *(*int32)(unsafe.Add(a, uint32(r)+172))
	if ck == 0 {
		goto L
	}
	kV = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < kV {
		goto L
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = kW
	if kW != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
L:
	cl = *(*int32)(unsafe.Add(a, uint32(r)+176))
	if cl == 0 {
		bm = r
		bn = ad
		goto i
	}
	kX = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < kX {
		bm = r
		bn = ad
		goto i
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = kY
	if kY != 0 {
		bm = r
		bn = ad
		goto i
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
	bm = r
	bn = ad
	goto i
an:
	el = (1 - l2) & 3
	if el == 0 {
		cH = l2
		goto bS
	}
	cF = b + 160 + l2<<2
	em = el
	cG = l2
bT:
	lj = *(*int32)(unsafe.Add(a, uint32(cF)))
	if lj == 0 {
		bl = cG
		goto c
	}
	en = cG + 1
	eo = em + -1
	if eo != 0 {
		cF = cF + 4
		em = eo
		cG = en
		goto bT
	}
	cH = en
bS:
	if uint32(l2+-2) < 3 {
		goto j
	}
	aE = b + 160 + cH<<2
	aF = cH
bU:
	lk = *(*int32)(unsafe.Add(a, uint32(aE)))
	if lk == 0 {
		bl = aF
		goto c
	}
	ll = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	if ll != 0 {
		goto bV
	}
	bl = aF + 1
	goto c
bI:
	cE = 0
	lh = m.G1
	li = Fn10889(m, l3, ea, b+192, cE, b+160, l2, bo, lh+46791, cE)
	a = m.M
	if li < cE {
		goto g
	}
	goto an
ai:
	if l2 != 5 {
		goto bK
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l1)))
	eg = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < eg {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = eg + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < eh {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = eh + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < ei {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = ei + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ej = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < ej {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = ej + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ek = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < ek {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = ek + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cD
	goto j
aj:
	cx = *(*int32)(unsafe.Add(a, uint32(l1)))
	ef = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < ef {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = ef + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cx
	cy = 0
	lc = m.G1
	ld = Fn10889(m, l3, ea, b+192, cy, b+160, l2, bo, lc+46791, cy)
	a = m.M
	if ld < cy {
		goto g
	}
	if 4 < uint32(l2) {
		goto j
	}
	goto an
ak:
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < ee {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = ee + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cw
	goto aj
al:
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < ed {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = ed + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cv
	goto ak
am:
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < ec {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = ec + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cu
	goto al
bJ:
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	eb = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < eb {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = eb + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ct
	goto am
bV:
	lm = *(*int32)(unsafe.Add(a, uint32(aE+8)))
	if lm == 0 {
		goto bL
	}
	ln = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	if ln == 0 {
		goto bM
	}
	ep = aF + 4
	if ep != 5 {
		aE = aE + 16
		aF = ep
		goto bU
	}
	goto j
bN:
	lr = m.Env.PyObject_GetAttr(m, c, eq)
	a = m.M
	C = lr
	goto bO
bP:
	ls = m.G22
	if C == ls {
		goto ao
	}
	lt = m.G21
	if C == lt {
		goto ao
	}
	lu = m.G5
	if C != lu {
		goto b6
	}
ao:
	lv = m.G22
	eu = base.B2i32(C == lv)
b7:
	ev = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ev {
		goto ap
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ew
	if ew != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ap:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ex
	if eu == ex {
		goto b8
	}
	lw = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[611])))
	lx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(lx)+72))
	if ez == 0 {
		goto b9
	}
	ly = m.T0[ez].(func(*base.Module, int32, int32) int32)(m, c, ey)
	a = m.M
	an = ly
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = an
	if an != 0 {
		goto cb
	}
	b6 = 1057
	b7 = 0
	goto v
b6:
	D = 0
	et = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if et < D {
		k = D
		H = D
		I = D
		J = D
		K = D
		L = es
		l = D
		n = D
		o = D
		p = D
		q = D
		goto a
	}
	eu = et
	goto b7
aq:
	bj = 0
	k = bj
	H = bj
	I = bj
	J = d
	K = bj
	L = kc
	l = kd
	n = ke
	o = kf
	p = kg
	q = bj
	goto a
b:
	d8 = 0
	kc = T
	kd = U
	ke = d8
	kf = d8
	kg = d8
	goto aq
l:
	T = ae
	U = 0
	goto b
ar:
	k = j2
	H = ka
	I = j3
	J = d
	K = kb
	L = j4
	l = j5
	n = j6
	o = j7
	p = j8
	q = j9
	goto a
M:
	bi = 0
	j2 = bi
	j3 = d3
	j4 = d4
	j5 = d5
	j6 = bi
	j7 = bi
	j8 = bi
	j9 = bi
	ka = d6
	kb = d7
	goto ar
N:
	b5 = 0
	j2 = dX
	j3 = dY
	j4 = dZ
	j5 = d0
	j6 = b5
	j7 = b5
	j8 = b5
	j9 = b5
	ka = d1
	kb = d2
	goto ar
e:
	nX = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[610])))
	nY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iI = *(*int32)(unsafe.Add(a, uint32(nY)+72))
	if iI == 0 {
		goto cc
	}
	nZ = m.T0[iI].(func(*base.Module, int32, int32) int32)(m, c, iH)
	a = m.M
	j = nZ
cd:
	bT = 0
	bU = 1090
	if j == bT {
		d3 = ai
		d4 = bU
		d5 = bT
		d6 = aj
		d7 = ak
		goto M
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	n1 = m.G28
	if iJ == n1 {
		goto ce
	}
	n2 = m.G29
	if iJ != n2 {
		goto cf
	}
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = j
	iK = *(*int32)(unsafe.Add(a, uint32(j)))
	if iK <= 1073741823 {
		goto cg
	}
	bZ = j
	b0 = 0
	bc = 0
O:
	Z = bZ
	al = ai
	ay = b0
	aa = aj
	ab = ak
ch:
	if bc != 0 {
		goto ci
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	n6 = m.G28
	iP = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if n5 != n6 {
		goto cj
	}
	if iP <= ay {
		goto m
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(n7+ay<<2)))
	iQ = *(*int32)(unsafe.Add(a, uint32(dI)))
	if iQ < 1073741824 {
		iS = iQ
		dK = dI
		goto as
	}
	dL = dI
at:
	ac = dL
	iZ = ay + 1
ck:
	if al == 0 {
		goto P
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < i0 {
		goto P
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = i1
	if i1 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ac
	i2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < i2 {
		aN = ac
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = i2 + 1
	ob = *(*int32)(unsafe.Add(a, uint32(b)+232))
	aN = ob
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aN
	oc = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[612])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = am
	if am == 0 {
		goto cm
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < i3 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = i3 + 1
cn:
	od = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[613])))
	i = m.Env.PyObject_VectorcallMethod(m, oe, b+192, int32(-2147483645), am)
	a = m.M
	if aN == 0 {
		goto Q
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < i4 {
		goto Q
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = i5
	if i5 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	i6 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < i6 {
		goto au
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = i7
	if i7 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 0
	if i != 0 {
		goto co
	}
cm:
	dT = 0
av:
	dU = 0
	jP = 1091
	jQ = dT
	jR = dU
	jS = dU
	jT = dU
cp:
	jU = 0
	jV = jU
	jW = jP
	jX = jQ
	jY = jR
	jZ = jS
	j0 = jT
	j1 = jU
cq:
	k = jV
	H = aa
	I = ac
	J = d
	K = ab
	L = jW
	l = jX
	n = jY
	o = jZ
	p = j0
	q = j1
	goto a
aw:
	e5 = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[583])))
	cM = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[614])))
	l5 = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, l4, cM, l5)
	a = m.M
	if aW == 0 {
		goto cr
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < e6 {
		N = aW
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = e6 + 1
	N = aW
ax:
	l9 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[615])))
	ma = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(ma)+72))
	if fa == 0 {
		goto cs
	}
	mb = m.T0[fa].(func(*base.Module, int32, int32) int32)(m, c, e9)
	a = m.M
	aG = mb
ct:
	if aG != 0 {
		goto cu
	}
	cN = 0
	kc = ae
	kd = cN
	ke = cN
	kf = cN
	kg = N
	goto aq
b8:
	eX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eX {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eX + 1
cv:
	lU = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[616])))
	lV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(lV)+72))
	if eZ == 0 {
		goto cw
	}
	lW = m.T0[eZ].(func(*base.Module, int32, int32) int32)(m, c, eY)
	a = m.M
	ao = lW
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ao
	e0 = 1098
	if ao != 0 {
		goto cy
	}
	aV = 0
	kh = c
	ki = e0
	kj = aV
	kk = aV
	kl = aV
	km = aV
	kn = aV
	goto bQ
b9:
	lz = m.Env.PyObject_GetAttr(m, c, ey)
	a = m.M
	an = lz
	goto ca
cb:
	eA = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eA {
		goto ay
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eB
	if eB != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ay:
	lA = m.G5
	if an == lA {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = c
	eC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eC {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eC + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = g
	lB = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[617])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c
	eD = 0
	cJ = m.Env.PyObject_VectorcallMethod(m, lC, b+192, int32(-2147483643), eD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cJ
	eE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eE {
		goto az
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eF
	if eF != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	if cJ != 0 {
		r = b
		ad = cJ
		goto d
	}
	b6 = 1058
	b7 = eD
	goto v
cz:
	bt = 0
	d = m.Env.PyList_New(m, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = d
	if d == 0 {
		b6 = 1060
		b7 = bt
		goto v
	}
	lD = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[618])))
	lE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(lE)+72))
	if eH == 0 {
		goto cB
	}
	lF = m.T0[eH].(func(*base.Module, int32, int32) int32)(m, c, eG)
	a = m.M
	V = lF
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = V
	ae = 1062
	if V == 0 {
		T = ae
		U = bt
		goto b
	}
	lH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[619])))
	lI = *(*int32)(unsafe.Add(a, uint32(V)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(lI)+72))
	if eJ == 0 {
		goto cD
	}
	lJ = m.T0[eJ].(func(*base.Module, int32, int32) int32)(m, V, eI)
	a = m.M
	E = lJ
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = E
	if E == 0 {
		T = ae
		U = bt
		goto b
	}
	eK = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eK {
		goto aA
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eL
	if eL != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	lL = m.G22
	if E == lL {
		goto aB
	}
	lM = m.G21
	if E == lM {
		goto aB
	}
	lN = m.G5
	if E != lN {
		goto cF
	}
aB:
	lO = m.G22
	eO = base.B2i32(E == lO)
cG:
	eP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eP {
		goto aC
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eQ
	if eQ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aC:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aU
	if eO == aU {
		ai = aU
		aj = aU
		ak = aU
		goto e
	}
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = eR
	eS = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[583])))
	cK = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[620])))
	lQ = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	bu = m.Env.X_PyDict_GetItem_KnownHash(m, lP, cK, lQ)
	a = m.M
	if bu == eR {
		goto cH
	}
	eT = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < eT {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = eT + 1
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bu
	goto aw
cB:
	lG = m.Env.PyObject_GetAttr(m, c, eG)
	a = m.M
	V = lG
	goto cC
cD:
	lK = m.Env.PyObject_GetAttr(m, V, eI)
	a = m.M
	E = lK
	goto cE
cF:
	eM = 0
	eN = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if eN < eM {
		T = ae
		U = eM
		goto b
	}
	eO = eN
	goto cG
cH:
	eU = m.Env.PyErr_Occurred(m)
	a = m.M
	if eU == 0 {
		goto aD
	}
	lR = m.G13
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	lT = m.Env.PyErr_GivenExceptionMatches(m, eU, lS)
	a = m.M
	if lT != 0 {
		goto cJ
	}
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eV
	T = ae
	U = eV
	goto b
aD:
	eW = Fn10774(m, cK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eW
	if eW != 0 {
		goto aw
	}
	goto l
cJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
cw:
	lX = m.Env.PyObject_GetAttr(m, c, eY)
	a = m.M
	ao = lX
	goto cx
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = g
	lY = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[621])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c
	cL = m.Env.PyObject_VectorcallMethod(m, lZ, b+192, int32(-2147483642), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cL
	e1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e1 {
		goto aE
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e2
	if e2 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aE:
	e3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < e3 {
		goto aF
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = e4
	if e4 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aF:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = w
	if cL == w {
		k = w
		H = w
		I = w
		J = w
		K = w
		L = e0
		l = w
		n = w
		o = w
		p = w
		q = w
		goto a
	}
	r = b
	ad = cL
	goto d
cr:
	e7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e7 == 0 {
		goto cK
	}
	l6 = m.G13
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	l8 = m.Env.PyErr_GivenExceptionMatches(m, e7, l7)
	a = m.M
	if l8 == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cK:
	e8 = Fn10774(m, cM)
	a = m.M
	if e8 == 0 {
		goto l
	}
	N = e8
	goto ax
cs:
	mc = m.Env.PyObject_GetAttr(m, c, e9)
	a = m.M
	aG = mc
	goto ct
cu:
	md = *(*int32)(unsafe.Add(a, uint32(N)+4))
	me = m.G27
	if md == me {
		goto cL
	}
	ff = b + 196
	aH = 0
	fg = -2147483647
	aX = N
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aH
	fh = 0
	aY = Fn10758(m, aX, ff, fg, fh)
	a = m.M
	if aH == fh {
		goto R
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fi {
		goto R
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fj
	if fj != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
R:
	fk = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fk {
		goto aG
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fl
	if fl != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aG:
	fm = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fm {
		goto aH
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fn
	if fn != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aH:
	if aY == 0 {
		goto l
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+228))
	mf = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	mg = m.G27
	if mf == mg {
		goto cN
	}
	mh = *(*int32)(unsafe.Add(a, uint32(b)+236))
	fs = b + 196
	aI = mh
	aZ = ap
	ft = -2147483647
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aI
	fu = 0
	O = Fn10758(m, aZ, fs, ft, fu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = O
	if aI == fu {
		goto S
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fv {
		goto S
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fw
	if fw != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	fx = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fx {
		goto aI
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fy
	if fy != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aI:
	fz = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fz {
		goto aJ
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fA
	if fA != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aJ:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cQ
	if O == cQ {
		T = ae
		U = cQ
		goto b
	}
	mi = m.G22
	if O == mi {
		goto aK
	}
	mj = m.G21
	if O == mj {
		goto aK
	}
	mk = m.G5
	if O != mk {
		goto cP
	}
aK:
	ml = m.G22
	fD = base.B2i32(O == ml)
cQ:
	fE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fE {
		goto aL
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fF
	if fF != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aL:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = a0
	if fD == a0 {
		ai = a0
		aj = a0
		ak = a0
		goto e
	}
	mm = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[610])))
	mn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(mn)+72))
	if fH == 0 {
		goto cR
	}
	mo = m.T0[fH].(func(*base.Module, int32, int32) int32)(m, c, fG)
	a = m.M
	s = mo
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = s
	bx = 0
	by = 1065
	if s == bx {
		T = by
		U = bx
		goto b
	}
	fI = *(*int32)(unsafe.Add(a, uint32(s)+4))
	mq = m.G28
	if fI == mq {
		goto cT
	}
	mr = m.G29
	if fI != mr {
		goto cU
	}
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = s
	fJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if fJ <= 1073741823 {
		goto cV
	}
	bD = 0
	af = s
	a1 = 0
T:
	fO = b + 196
	fP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fP
	aq = fP
	ar = bD
cW:
	if a1 != 0 {
		goto cX
	}
	mu = *(*int32)(unsafe.Add(a, uint32(af)+4))
	mv = m.G28
	fQ = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if mu != mv {
		goto cY
	}
	if fQ <= ar {
		goto aM
	}
	mw = *(*int32)(unsafe.Add(a, uint32(af)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(mw+ar<<2)))
	fR = *(*int32)(unsafe.Add(a, uint32(cS)))
	if fR < 1073741824 {
		fT = fR
		cU = cS
		goto aN
	}
	cV = cS
aO:
	av = cV
	ip = ar + 1
cZ:
	if aq == 0 {
		goto U
	}
	iq = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < iq {
		goto U
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ir
	if ir != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
U:
	nM = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[622])))
	nN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	it = *(*int32)(unsafe.Add(a, uint32(nN)+72))
	if it == 0 {
		goto c0
	}
	nO = m.T0[it].(func(*base.Module, int32, int32) int32)(m, g, is)
	a = m.M
	aw = nO
c1:
	if aw == 0 {
		goto aP
	}
	nQ = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[623])))
	nR = *(*int32)(unsafe.Add(a, uint32(av)+4))
	iv = *(*int32)(unsafe.Add(a, uint32(nR)+72))
	if iv == 0 {
		goto c2
	}
	nS = m.T0[iv].(func(*base.Module, int32, int32) int32)(m, av, iu)
	a = m.M
	aM = nS
c3:
	if aM == 0 {
		goto aP
	}
	iw = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < iw {
		goto aQ
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ix
	if ix != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aQ:
	iy = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < iy {
		goto aR
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = iz
	if iz != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aR:
	if aw != aM {
		aq = av
		ar = ip
		goto cW
	}
	iA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = iA
	bS = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bS != 0 {
		goto c4
	}
	iF = 1067
	iG = iA
c5:
	ax = 0
	k = ax
	H = ax
	I = av
	J = d
	K = ax
	L = iF
	l = iG
	n = ax
	o = ax
	p = ax
	q = ax
	goto a
cL:
	cO = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(N)+12))
	fb = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < fb {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = fb + 1
c6:
	fc = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < fc {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = fc + 1
c7:
	fd = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fd {
		goto aS
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fe
	if fe != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aS:
	ff = b + 192
	aH = cP
	fg = 2
	aX = cO
	goto cM
cN:
	bv = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	fo = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fo {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = fo + 1
c8:
	fp = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fp {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = fp + 1
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bw
	fq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fq {
		goto aT
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fr
	if fr != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aT:
	fs = b + 192
	aI = bv
	aZ = bw
	ft = 2
	goto cO
cP:
	fB = 0
	fC = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	if fC < fB {
		T = ae
		U = fB
		goto b
	}
	fD = fC
	goto cQ
cR:
	mp = m.Env.PyObject_GetAttr(m, c, fG)
	a = m.M
	s = mp
	goto cS
aU:
	if 1073741823 < cR {
		bD = bA
		af = bB
		a1 = bC
		goto T
	}
	fN = cR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fN
	if fN != 0 {
		bD = bA
		af = bB
		a1 = bC
		goto T
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	bD = bA
	af = bB
	a1 = bC
	goto T
cU:
	bz = m.Env.PyObject_GetIter(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bz
	if bz == 0 {
		T = by
		U = bx
		goto b
	}
	ms = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(ms)+112))
	if fM == 0 {
		T = by
		U = bx
		goto b
	}
	mt = *(*int32)(unsafe.Add(a, uint32(s)))
	cR = mt
	bA = -1
	bB = bz
	bC = fM
	goto aU
cV:
	fK = fJ + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = fK
	fL = 0
	cR = fK
	bA = fL
	bB = s
	bC = fL
	goto aU
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aw
	iF = 1066
	iG = 0
	goto c5
aV:
	io = 0
	k = ih
	H = io
	I = aq
	J = d
	K = io
	L = ii
	l = ij
	n = ik
	o = il
	p = im
	q = in
	goto a
V:
	bb = 0
	ih = bb
	ii = dD
	ij = dE
	ik = bb
	il = bb
	im = bb
	in = bb
	goto aV
W:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+228))
	fW = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < fW {
		goto aW
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = fX
	if fX != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
aW:
	mA = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[610])))
	mB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(mB)+72))
	if fZ == 0 {
		goto da
	}
	mC = m.T0[fZ].(func(*base.Module, int32, int32) int32)(m, c, fY)
	a = m.M
	x = mC
db:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = x
	bE = 0
	bF = 1070
	if x == bE {
		dD = bF
		dE = bE
		goto V
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	mE = m.G28
	if f0 == mE {
		goto dc
	}
	mF = m.G29
	if f0 != mF {
		goto dd
	}
dc:
	f1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if f1 <= 1073741823 {
		goto de
	}
	f = x
	bL = 0
	a2 = 0
X:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cZ
	t = aq
	W = cZ
	X = cZ
	F = bL
f:
	if a2 != 0 {
		goto df
	}
	mI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mJ = m.G28
	f6 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if mI != mJ {
		goto dg
	}
	if f6 <= F {
		goto n
	}
	mK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(mK+F<<2)))
	f7 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if f7 < 1073741824 {
		f9 = f7
		c2 = c0
		goto aX
	}
	bM = c0
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bM
	e = bM
	aJ = F + 1
dh:
	if t == 0 {
		goto Y
	}
	gd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gd {
		goto Y
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ge
	if ge != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 0
	ag = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	mO = *(*int32)(unsafe.Add(a, uint32(ag)+92))
	c4 = mO
di:
	as = *(*int32)(unsafe.Add(a, uint32(c4)))
	if as == 0 {
		goto dj
	}
	mP = m.G5
	if as != mP {
		goto dk
	}
dj:
	gf = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	if gf != 0 {
		c4 = gf
		goto di
	}
	c5 = 0
	P = c5
	u = c5
	v = c5
dl:
	mR = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[623])))
	mS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(mS)+72))
	if gj == 0 {
		goto dm
	}
	mT = m.T0[gj].(func(*base.Module, int32, int32) int32)(m, e, gi)
	a = m.M
	ah = mT
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ah
	if ah != 0 {
		goto do
	}
	gG = 0
dp:
	gH = gG
	c7 = 1079
dq:
	mY = *(*int32)(unsafe.Add(a, uint32(b)+236))
	Fn10740(m, mY)
	a = m.M
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aK
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+232))
	Fn10740(m, mZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aK
	Fn10740(m, gH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = aK
	m0 = m.G10
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	m2 = Fn10924(m, ag, m1)
	a = m.M
	if m2 != 0 {
		goto dr
	}
	h9 = c7
ds:
	du = h9
	dv = 0
	dw = aK
aZ:
	ia = 0
	ib = du
	ic = dv
	id = dw
	ie = ia
	ig = ia
dt:
	dx = ib
	dy = ic
	dz = id
	dA = ie
	dB = ig
	dC = 0
a0:
	Fn10925(m, ag, u, P, v)
	a = m.M
	k = f
	H = W
	I = e
	J = d
	K = X
	L = dx
	l = dy
	n = dz
	o = dA
	p = dB
	q = dC
	goto a
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	goto W
cX:
	fU = m.T0[a1].(func(*base.Module, int32) int32)(m, af)
	a = m.M
	if fU != 0 {
		av = fU
		ip = ar
		goto cZ
	}
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cW
	fV = m.Env.PyErr_Occurred(m)
	a = m.M
	if fV == cW {
		goto W
	}
	mx = m.G18
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	mz = Fn10795(m, fV, my)
	a = m.M
	if mz == 0 {
		dD = by
		dE = cW
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
aN:
	*(*int32)(unsafe.Add(a, uint32(cU))) = fT + 1
	cV = cU
	goto aO
cY:
	if fQ <= ar {
		goto aM
	}
	cT = *(*int32)(unsafe.Add(a, uint32(af+16+ar<<2)))
	fS = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < fS {
		cV = cT
		goto aO
	}
	fT = fS
	cU = cT
	goto aN
da:
	mD = m.Env.PyObject_GetAttr(m, c, fY)
	a = m.M
	x = mD
	goto db
a1:
	if 1073741823 < cY {
		f = bI
		bL = bJ
		a2 = bK
		goto X
	}
	f5 = cY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = f5
	if f5 != 0 {
		f = bI
		bL = bJ
		a2 = bK
		goto X
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	f = bI
	bL = bJ
	a2 = bK
	goto X
dd:
	bG = m.Env.PyObject_GetIter(m, x)
	a = m.M
	if bG == 0 {
		dD = bF
		dE = bE
		goto V
	}
	mG = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(mG)+112))
	if f4 != 0 {
		goto du
	}
	bH = 0
	ih = bG
	ii = bF
	ij = bE
	ik = bH
	il = bH
	im = bH
	in = bH
	goto aV
de:
	f2 = f1 + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = f2
	f3 = 0
	bI = x
	cY = f2
	bJ = f3
	bK = f3
	goto a1
du:
	mH = *(*int32)(unsafe.Add(a, uint32(x)))
	bI = bG
	cY = mH
	bJ = -1
	bK = f4
	goto a1
a2:
	ib = h5
	ic = h6
	id = h7
	ie = 0
	ig = h8
	goto dt
Z:
	h5 = ds
	h6 = dt
	h7 = 0
	h8 = h
	goto a2
a3:
	h1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < h1 {
		goto a4
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = h2
	if h2 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a4:
	nI = Fn10910(m)
	a = m.M
	if nI != 0 {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h0
	h3 = m.G1
	if au != 0 {
		goto dw
	}
	h4 = 27185
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h3 + h4
	nJ = m.G17
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	nL = m.Env.PyErr_Format(m, nK, h3+52540, b+80)
	a = m.M
dv:
	du = 1084
	dv = 0
	dw = au
	goto aZ
a5:
	bR = 0
	Fn10925(m, ag, u, P, v)
	a = m.M
	k = f
	H = z
	I = e
	J = d
	K = R
	L = hY
	l = hZ
	n = bR
	o = bR
	p = bR
	q = bR
	goto a
dy:
	bQ = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bQ != 0 {
		goto dz
	}
	hY = 1086
	hZ = 0
	goto a5
n:
	gb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gb {
		ai = t
		aj = W
		ak = X
		goto e
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gc
	if gc != 0 {
		ai = t
		aj = W
		ak = X
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ai = t
	aj = W
	ak = X
	goto e
df:
	c3 = m.T0[a2].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c3
	if c3 != 0 {
		e = c3
		aJ = F
		goto dh
	}
	ga = m.Env.PyErr_Occurred(m)
	a = m.M
	if ga == 0 {
		goto n
	}
	mL = m.G18
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	mN = Fn10795(m, ga, mM)
	a = m.M
	if mN != 0 {
		goto dA
	}
	dX = f
	dY = t
	dZ = bF
	d0 = 0
	d1 = W
	d2 = X
	goto N
aX:
	*(*int32)(unsafe.Add(a, uint32(c2))) = f9 + 1
	bM = c2
	goto aY
dg:
	if f6 <= F {
		goto n
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(f+16+F<<2)))
	f8 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < f8 {
		bM = c1
		goto aY
	}
	f9 = f8
	c2 = c1
	goto aX
dA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
dk:
	gg = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gg {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = gg + 1
dB:
	c6 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < gh {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = gh + 1
dC:
	mQ = m.Env.PyException_GetTraceback(m, as)
	a = m.M
	P = as
	u = c6
	v = mQ
	goto dl
dm:
	mU = m.Env.PyObject_GetAttr(m, e, gi)
	a = m.M
	ah = mU
	goto dn
do:
	gk = m.Env.PyObject_IsInstance(m, g, ah)
	a = m.M
	if gk == -1 {
		gG = ah
		goto dp
	}
	gl = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gl {
		goto a6
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gm
	if gm != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a6:
	gn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = gn
	if gk == gn {
		goto dD
	}
	a3 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = a3
	if a3 != 0 {
		goto dE
	}
	gH = 0
	c7 = 1080
	goto dq
o:
	aP = W
	aQ = e
	aR = d
	aS = X
	aT = a3
	goto k
dD:
	if u == 0 {
		goto aa
	}
	gA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gA {
		goto aa
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gB
	if gB != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aa:
	if P == 0 {
		goto ab
	}
	gC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gC {
		goto ab
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gD
	if gD != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ab:
	if v == 0 {
		t = e
		F = aJ
		goto f
	}
	gE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gE {
		t = e
		F = aJ
		goto f
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gF
	if gF != 0 {
		t = e
		F = aJ
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	t = e
	F = aJ
	goto f
dE:
	gp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gp {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = gp + 1
dF:
	*(*int32)(unsafe.Add(a, uint32(a3)+16)) = g
	mV = m.G5
	gq = *(*int32)(unsafe.Add(a, uint32(mV)))
	if 1073741823 < gq {
		goto dG
	}
	mW = m.G5
	*(*int32)(unsafe.Add(a, uint32(mW))) = gq + 1
dG:
	mX = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3)+20)) = mX
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 0
	gr = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gr {
		goto a7
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gs
	if gs != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a7:
	gt = *(*int32)(unsafe.Add(a, uint32(ag)+92))
	bN = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = P
	if bN == 0 {
		goto ac
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < gu {
		goto ac
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = gv
	if gv != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
ac:
	if u == 0 {
		goto ad
	}
	gw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gw {
		goto ad
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gx
	if gx != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ad:
	if v == 0 {
		goto o
	}
	gy = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gy {
		goto o
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gz
	if gz != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto o
dr:
	c8 = m.G1
	Fn10771(m, c8+46761, c7, c8+2309)
	a = m.M
	Fn10917(m, ag, b+228, b+232, b+236)
	a = m.M
	m3 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[624])))
	G = Fn10757(m, m3)
	a = m.M
	if G == 0 {
		h9 = 1083
		goto ds
	}
	m4 = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[614])))
	Y = Fn10757(m, m5)
	a = m.M
	if Y != 0 {
		goto dH
	}
	df = 1083
	dg = 0
	dh = aK
	di = G
a8:
	hk = 0
	dx = df
	dy = dg
	dz = dh
	dA = hk
	dB = hk
	dC = di
	goto a0
a9:
	nC = *(*int32)(unsafe.Add(a, uint32(b)+228))
	Fn10740(m, nC)
	a = m.M
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = do
	nD = *(*int32)(unsafe.Add(a, uint32(b)+232))
	Fn10740(m, nD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = do
	nE = *(*int32)(unsafe.Add(a, uint32(b)+236))
	Fn10740(m, nE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = do
	Fn10925(m, ag, u, P, v)
	a = m.M
	t = e
	W = hM
	X = hN
	F = aJ
	goto f
dI:
	hl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	nl = m.G29
	if hl == nl {
		goto dJ
	}
	nm = m.G28
	if hl != nm {
		goto dK
	}
	hm = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if hm != 2 {
		a7 = hm
		goto ba
	}
	hn = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(hn)))
	ho = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ho {
		hp = hn
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = ho + 1
	nn = *(*int32)(unsafe.Add(a, uint32(h)+12))
	hp = nn
dL:
	dj = *(*int32)(unsafe.Add(a, uint32(hp)+4))
	hq = *(*int32)(unsafe.Add(a, uint32(dj)))
	if hq <= 1073741823 {
		dm = dj
		hx = bO
		hy = hq
		goto bb
	}
	a8 = dj
	a9 = bO
bc:
	hz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hz {
		z = a8
		R = a9
		goto p
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hA
	if hA == 0 {
		hG = a8
		hH = a9
		hI = h
		goto bd
	}
	z = a8
	R = a9
p:
	Fn10740(m, X)
	a = m.M
	Fn10740(m, W)
	a = m.M
	ny = m.G22
	if z == ny {
		goto be
	}
	nz = m.G21
	if z == nz {
		goto be
	}
	nA = m.G5
	if z != nA {
		goto dM
	}
be:
	nB = m.G22
	hL = base.B2i32(z == nB)
dN:
	if hL == 0 {
		goto dy
	}
	hM = z
	hN = R
	goto a9
dH:
	m6 = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[623])))
	m7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(m7)+72))
	if gJ == 0 {
		goto dO
	}
	m8 = m.T0[gJ].(func(*base.Module, int32, int32) int32)(m, e, gI)
	a = m.M
	aL = m8
dP:
	if aL != 0 {
		goto dQ
	}
	df = 1083
	dg = Y
	dh = aK
	di = G
	goto a8
dO:
	m9 = m.Env.PyObject_GetAttr(m, e, gI)
	a = m.M
	aL = m9
	goto dP
dQ:
	na = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	nb = m.G27
	if na == nb {
		goto dR
	}
	gO = -2147483647
	a4 = Y
	db = 0
	gP = fO
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = db
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aL
	a5 = Fn10758(m, a4, gP, gO, 0)
	a = m.M
	Fn10740(m, db)
	a = m.M
	gQ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gQ {
		goto bf
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gR
	if gR != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bf:
	gS = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gS {
		goto bg
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gT
	if gT != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bg:
	if a5 != 0 {
		goto dT
	}
	hh = 1083
	hi = 0
	hj = G
dU:
	df = hh
	dg = hi
	dh = 0
	di = hj
	goto a8
dR:
	c9 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	da = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	gK = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < gK {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = gK + 1
dV:
	gL = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < gL {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = gL + 1
dW:
	gM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gM {
		goto bh
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gN
	if gN != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bh:
	gO = 2
	a4 = c9
	db = da
	gP = b + 192
	goto dS
dT:
	nc = *(*int32)(unsafe.Add(a, uint32(G)+4))
	nd = m.G27
	if nc == nd {
		goto dX
	}
	de = 0
	gY = fO
	gZ = -2147483646
	a6 = G
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = de
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = a5
	Q = Fn10758(m, a6, gY, gZ, 0)
	a = m.M
	Fn10740(m, de)
	a = m.M
	g0 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < g0 {
		goto bi
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = g1
	if g1 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bi:
	g2 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < g2 {
		goto bj
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = g3
	if g3 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bj:
	g4 = 0
	if Q != 0 {
		goto dZ
	}
	du = 1083
	dv = g4
	dw = 0
	goto aZ
dX:
	dc = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(G)+12))
	gU = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < gU {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = gU + 1
d0:
	gV = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < gV {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = gV + 1
d1:
	gW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gW {
		goto bk
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gX
	if gX != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bk:
	de = dd
	gY = b + 192
	gZ = 3
	a6 = dc
	goto dY
dZ:
	ne = m.G22
	if Q == ne {
		goto bl
	}
	nf = m.G21
	if Q == nf {
		goto bl
	}
	ng = m.G5
	if Q != ng {
		goto d2
	}
bl:
	nh = m.G22
	g7 = base.B2i32(Q == nh)
d3:
	g8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < g8 {
		goto bm
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = g9
	if g9 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bm:
	if g7 == 0 {
		hM = W
		hN = X
		goto a9
	}
	ha = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ha {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ha + 1
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = e
	ni = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[612])))
	if at != 0 {
		goto d5
	}
	hg = e
d6:
	hh = 1084
	hi = g4
	hj = hg
	goto dU
d2:
	g5 = 0
	g6 = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	if g5 <= g6 {
		g7 = g6
		goto d3
	}
	h5 = 1083
	h6 = 0
	h7 = g5
	h8 = Q
	goto a2
d5:
	hb = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hb {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = hb + 1
d7:
	nj = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[613])))
	h = m.Env.PyObject_VectorcallMethod(m, nk, b+192, int32(-2147483645), at)
	a = m.M
	hc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hc {
		goto bn
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hd
	if hd != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bn:
	he = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < he {
		goto bo
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hf
	if hf != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bo:
	if h != 0 {
		goto dI
	}
	hg = 0
	goto d6
bd:
	m.Env.X_Py_Dealloc(m, hI)
	a = m.M
	z = hG
	R = hH
	goto p
d8:
	hB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hB {
		goto bp
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hC
	if hC != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bp:
	nv = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(nv)+112))
	au = m.T0[dn].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if au != 0 {
		goto d9
	}
	h0 = 0
	goto a3
bq:
	ds = 1084
	dt = 0
	goto Z
dK:
	y = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if y != 0 {
		goto d8
	}
	goto bq
bb:
	*(*int32)(unsafe.Add(a, uint32(dm))) = hy + 1
	a8 = dm
	a9 = hx
	goto bc
ea:
	bP = *(*int32)(unsafe.Add(a, uint32(h)+16))
	hv = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hv {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = hv + 1
eb:
	dl = *(*int32)(unsafe.Add(a, uint32(h)+20))
	hw = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741824 <= hw {
		a8 = dl
		a9 = bP
		goto bc
	}
	dm = dl
	hx = bP
	hy = hw
	goto bb
ba:
	if a7 < 3 {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	no = m.G1
	np = m.G17
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	nr = m.Env.PyErr_Format(m, nq, no+122329, b+48)
	a = m.M
	goto bq
dJ:
	hr = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if hr == 2 {
		goto ea
	}
	a7 = hr
	goto ba
ec:
	dk = 0
	hs = 1084
	if a7 < dk {
		ds = hs
		dt = dk
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a7
	ht = m.G1
	if a7 == 1 {
		goto ed
	}
	hu = 27185
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ht + hu
	ns = m.G17
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	nu = m.Env.PyErr_Format(m, nt, ht+52540, b+64)
	a = m.M
	ds = hs
	dt = dk
	goto Z
ed:
	hu = 122704
	goto ee
d9:
	ba = m.T0[dn].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if ba == 0 {
		h0 = 1
		goto a3
	}
	hD = 0
	nw = m.T0[dn].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	nx = Fn10908(m, nw)
	a = m.M
	if !(hD <= nx) {
		dx = 1084
		dy = hD
		dz = au
		dA = y
		dB = 0
		dC = ba
		goto a0
	}
	hE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hE {
		z = ba
		R = au
		goto p
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hF
	if hF != 0 {
		z = ba
		R = au
		goto p
	}
	hG = ba
	hH = au
	hI = y
	goto bd
dM:
	hJ = 0
	hK = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if hJ <= hK {
		hL = hK
		goto dN
	}
	hY = 1085
	hZ = hJ
	goto a5
dz:
	hO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hO {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = hO + 1
ef:
	*(*int32)(unsafe.Add(a, uint32(bQ)+16)) = R
	nF = m.G5
	hP = *(*int32)(unsafe.Add(a, uint32(nF)))
	if 1073741823 < hP {
		goto eg
	}
	nG = m.G5
	*(*int32)(unsafe.Add(a, uint32(nG))) = hP + 1
eg:
	nH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bQ)+20)) = nH
	dp = *(*int32)(unsafe.Add(a, uint32(b)+236))
	hQ = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < hQ {
		goto br
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = hR
	if hR != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
br:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	dq = *(*int32)(unsafe.Add(a, uint32(b)+232))
	hS = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < hS {
		goto bs
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = hT
	if hT != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	dr = *(*int32)(unsafe.Add(a, uint32(b)+228))
	hU = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < hU {
		goto bt
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = hV
	if hV != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 0
	hW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hW {
		goto bu
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hX
	if hX != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bu:
	Fn10925(m, ag, u, P, v)
	a = m.M
	aP = z
	aQ = e
	aR = d
	aS = R
	aT = bQ
	goto k
dw:
	h4 = 122704
	goto dx
c0:
	nP = m.Env.PyObject_GetAttr(m, g, is)
	a = m.M
	aw = nP
	goto c1
c2:
	nT = m.Env.PyObject_GetAttr(m, av, iu)
	a = m.M
	aM = nT
	goto c3
c4:
	iB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < iB {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = iB + 1
eh:
	*(*int32)(unsafe.Add(a, uint32(bS)+16)) = g
	nU = m.G5
	iC = *(*int32)(unsafe.Add(a, uint32(nU)))
	if 1073741823 < iC {
		goto ei
	}
	nV = m.G5
	*(*int32)(unsafe.Add(a, uint32(nV))) = iC + 1
ei:
	nW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS)+20)) = nW
	dF = *(*int32)(unsafe.Add(a, uint32(b)+228))
	iD = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < iD {
		goto bv
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = iE
	if iE != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
bv:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dG
	aP = dG
	aQ = av
	aR = d
	aS = dG
	aT = bS
	goto k
cc:
	n0 = m.Env.PyObject_GetAttr(m, c, iH)
	a = m.M
	j = n0
	goto cd
bw:
	if 1073741823 < dH {
		bZ = bW
		b0 = bX
		bc = bY
		goto O
	}
	iO = dH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = iO
	if iO != 0 {
		bZ = bW
		b0 = bX
		bc = bY
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	bZ = bW
	b0 = bX
	bc = bY
	goto O
cf:
	bV = m.Env.PyObject_GetIter(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bV
	if bV == 0 {
		dX = j
		dY = ai
		dZ = bU
		d0 = bT
		d1 = aj
		d2 = ak
		goto N
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(n3)+112))
	if iN == 0 {
		dX = j
		dY = ai
		dZ = bU
		d0 = bT
		d1 = aj
		d2 = ak
		goto N
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(j)))
	bW = bV
	dH = n4
	bX = -1
	bY = iN
	goto bw
cg:
	iL = iK + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = iL
	iM = 0
	bW = j
	dH = iL
	bX = iM
	bY = iM
	goto bw
ae:
	b4 = 0
	jV = i
	jW = dV
	jX = dW
	jY = b4
	jZ = b4
	j0 = b4
	j1 = b4
	goto cq
ej:
	jK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jK {
		goto bx
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jL
	if jL != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bx:
	jM = 0
	oC = Fn10910(m)
	a = m.M
	if oC != 0 {
		dT = jM
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jJ
	jN = m.G1
	if aO != 0 {
		goto ek
	}
	jO = 27185
el:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jN + jO
	oD = m.G17
	oE = *(*int32)(unsafe.Add(a, uint32(oD)))
	oF = m.Env.PyErr_Format(m, oE, jN+52540, b+32)
	a = m.M
	dT = jM
	goto av
m:
	iV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < iV {
		goto by
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = iW
	if iW != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
by:
	bd = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bd
	if bd != 0 {
		goto em
	}
	d3 = al
	d4 = 1096
	d5 = 0
	d6 = aa
	d7 = ab
	goto M
ci:
	iT = m.T0[bc].(func(*base.Module, int32) int32)(m, Z)
	a = m.M
	if iT != 0 {
		ac = iT
		iZ = ay
		goto ck
	}
	iU = m.Env.PyErr_Occurred(m)
	a = m.M
	if iU == 0 {
		goto m
	}
	n8 = m.G18
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	oa = Fn10795(m, iU, n9)
	a = m.M
	if oa != 0 {
		goto en
	}
	d3 = al
	d4 = bU
	d5 = 0
	d6 = aa
	d7 = ab
	goto M
as:
	*(*int32)(unsafe.Add(a, uint32(dK))) = iS + 1
	dL = dK
	goto at
cj:
	if iP <= ay {
		goto m
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(Z+ay<<2+16)))
	iR = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < iR {
		dL = dJ
		goto at
	}
	iS = iR
	dK = dJ
	goto as
en:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
em:
	iX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < iX {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = iX + 1
eo:
	*(*int32)(unsafe.Add(a, uint32(bd)+16)) = g
	iY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iY {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = iY + 1
ep:
	*(*int32)(unsafe.Add(a, uint32(bd)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	cc = aa
	cd = al
	ce = d
	cf = ab
	cg = bd
	goto bR
co:
	i8 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	of = m.G29
	if i8 == of {
		goto eq
	}
	og = m.G28
	if i8 != og {
		goto er
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if i9 != 2 {
		be = i9
		goto bz
	}
	ja = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(ja)))
	jb = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < jb {
		jc = ja
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = jb + 1
	oh = *(*int32)(unsafe.Add(a, uint32(i)+12))
	jc = oh
es:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = b1
	dM = *(*int32)(unsafe.Add(a, uint32(jc)+4))
	jd = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < jd {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = jd + 1
et:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dM
	bg = b1
bA:
	jk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jk {
		S = bg
		goto q
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = jl
	if jl == 0 {
		jt = i
		ju = bg
		goto bB
	}
	S = bg
q:
	if ab == 0 {
		goto af
	}
	jv = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < jv {
		goto af
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = jw
	if jw != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
af:
	jx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = jx
	B = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if aa == jx {
		goto ag
	}
	jy = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < jy {
		goto ag
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = jz
	if jz != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	os = m.G22
	if B == os {
		goto bC
	}
	ot = m.G21
	if B == ot {
		goto bC
	}
	ou = m.G5
	if B != ou {
		goto eu
	}
bC:
	ov = m.G22
	jC = base.B2i32(B == ov)
ev:
	if jC == 0 {
		goto ew
	}
	jD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if jD <= b2 {
		goto bD
	}
	if b2 <= jD>>1 {
		goto bD
	}
	jE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < jE {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = jE + 1
ex:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b2 + 1
	ow = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ow+b2<<2))) = B
ey:
	oB = *(*int32)(unsafe.Add(a, uint32(b)+236))
	Z = oB
	al = ac
	ay = iZ
	aa = B
	ab = S
	goto ch
bE:
	goto ej
bB:
	m.Env.X_Py_Dealloc(m, jt)
	a = m.M
	S = ju
	goto q
ez:
	jm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jm {
		goto bF
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = jn
	if jn != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bF:
	op = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(op)+112))
	aO = m.T0[dP].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = aO
	if aO != 0 {
		goto eA
	}
	jJ = 0
	goto bE
bG:
	dV = 1091
	dW = 0
	goto ae
er:
	A = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if A != 0 {
		goto ez
	}
	goto bG
eB:
	bf = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bf
	ji = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ji {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = ji + 1
eC:
	dO = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dO
	jj = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < jj {
		bg = bf
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = jj + 1
	bg = bf
	goto bA
bz:
	if be < 3 {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	oi = m.G1
	oj = m.G17
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	ol = m.Env.PyErr_Format(m, ok, oi+122329, b)
	a = m.M
	goto bG
eq:
	je = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if je == 2 {
		goto eB
	}
	be = je
	goto bz
eD:
	dN = 0
	jf = 1091
	if be < dN {
		dV = jf
		dW = dN
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = be
	jg = m.G1
	if be == 1 {
		goto eE
	}
	jh = 27185
eF:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jg + jh
	om = m.G17
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	oo = m.Env.PyErr_Format(m, on, jg+52540, b+16)
	a = m.M
	dV = jf
	dW = dN
	goto ae
eE:
	jh = 122704
	goto eF
eA:
	jo = m.T0[dP].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = jo
	if jo == 0 {
		jJ = 1
		goto bE
	}
	jp = 0
	oq = m.T0[dP].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	or = Fn10908(m, oq)
	a = m.M
	if !(jp <= or) {
		jq = 0
		jP = 1091
		jQ = jp
		jR = jq
		jS = jq
		jT = A
		goto cp
	}
	jr = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jr {
		S = aO
		goto q
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = js
	if js != 0 {
		S = aO
		goto q
	}
	jt = A
	ju = aO
	goto bB
ah:
	bh = 0
	k = bh
	H = B
	I = ac
	J = d
	K = S
	L = dR
	l = dS
	n = bh
	o = bh
	p = bh
	q = bh
	goto a
eu:
	jA = 0
	jB = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if jA <= jB {
		jC = jB
		goto ev
	}
	dR = 1092
	dS = jA
	goto ah
ew:
	b3 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if b3 != 0 {
		goto eG
	}
	dR = 1095
	dS = 0
	goto ah
bD:
	ox = m.Env.PyList_Append(m, d, B)
	a = m.M
	if ox != -1 {
		goto ey
	}
	dR = 1093
	dS = 0
	goto ah
eG:
	jF = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jF {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = jF + 1
eH:
	*(*int32)(unsafe.Add(a, uint32(b3)+16)) = S
	oy = m.G5
	jG = *(*int32)(unsafe.Add(a, uint32(oy)))
	if 1073741823 < jG {
		goto eI
	}
	oz = m.G5
	*(*int32)(unsafe.Add(a, uint32(oz))) = jG + 1
eI:
	oA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b3)+20)) = oA
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+236))
	jH = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < jH {
		goto bH
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = jI
	if jI != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	aP = B
	aQ = ac
	aR = d
	aS = S
	aT = b3
	goto k
ek:
	jO = 122704
	goto el
}
